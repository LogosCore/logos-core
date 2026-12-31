// Package transfertest holds in-memory doubles for the wiki transfer
// pipeline's dependencies. Shared by the tests of wikitransfer and its
// subpackages, which cannot share _test files.
//
// The fakes model exactly what the pipeline needs — a document store, an
// attachment store, an ingestor, a sidecar — and nothing else. The fake
// sidecar treats a body as text and rewrites the UUIDs it finds, which is
// enough to prove ids flow through the pipeline without running Node.
package transfertest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/wiki"
)

// ErrNotFound is what every fake returns for an unknown id.
var ErrNotFound = errors.New("not found")

// ---------------------------------------------------------------------------
// Documents
// ---------------------------------------------------------------------------

// DocRepo is an in-memory IWikiDocumentRepository covering the methods the
// pipeline uses. Unused methods panic via the embedded nil interface, so a
// widening of the pipeline's surface is noticed.
type DocRepo struct {
	repository.IWikiDocumentRepository
	mu   sync.Mutex
	Docs []models.WikiDocument
	// FailCreateTitle makes Create fail for a page with this title.
	FailCreateTitle string
}

func NewDocRepo(docs ...models.WikiDocument) *DocRepo {
	return &DocRepo{Docs: append([]models.WikiDocument(nil), docs...)}
}

func (f *DocRepo) Create(_ context.Context, doc *models.WikiDocument) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailCreateTitle != "" && doc.Title == f.FailCreateTitle {
		return errors.New("simulated create failure")
	}
	if doc.PathIDs == nil {
		doc.PathIDs = []uuid.UUID{}
		if doc.ParentDocumentID != nil {
			for _, d := range f.Docs {
				if d.DocumentID == *doc.ParentDocumentID {
					doc.PathIDs = repository.ComposePathIDs(d.PathIDs, d.DocumentID)
				}
			}
		}
	}
	doc.CreateAt = time.Now().UTC()
	f.Docs = append(f.Docs, *doc)
	return nil
}

func (f *DocRepo) FindByID(_ context.Context, id uuid.UUID) (models.WikiDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.Docs {
		if d.DocumentID == id {
			return d, nil
		}
	}
	return models.WikiDocument{}, ErrNotFound
}

func (f *DocRepo) FindAllByOperationID(_ context.Context, opID uuid.UUID) ([]models.WikiDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.WikiDocument
	for _, d := range f.Docs {
		if d.OperationID == opID {
			out = append(out, d)
		}
	}
	return out, nil
}

// FindSummariesByOperationID mirrors the repository's projection: active
// documents only, with content and content_state stripped, so a caller that
// starts reading the body from a summary fails here as it would in Mongo.
func (f *DocRepo) FindSummariesByOperationID(_ context.Context, opID uuid.UUID, templatesOnly bool) ([]models.WikiDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.WikiDocument
	for _, d := range f.Docs {
		if d.OperationID != opID || d.DeletedAt != nil || (templatesOnly && !d.IsTemplate) {
			continue
		}
		d.Content, d.ContentState = "", nil
		out = append(out, d)
	}
	return out, nil
}

func (f *DocRepo) FindDescendants(_ context.Context, opID, docID uuid.UUID) ([]models.WikiDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.WikiDocument
	for _, d := range f.Docs {
		if d.OperationID != opID {
			continue
		}
		for _, p := range d.PathIDs {
			if p == docID {
				out = append(out, d)
				break
			}
		}
	}
	return out, nil
}

// FindSummaryDescendants mirrors the repository's projection, like
// FindSummariesByOperationID: a caller that reads a body off one of these
// rows gets nothing here, exactly as it would from Mongo.
func (f *DocRepo) FindSummaryDescendants(ctx context.Context, opID, docID uuid.UUID) ([]models.WikiDocument, error) {
	docs, err := f.FindDescendants(ctx, opID, docID)
	if err != nil {
		return nil, err
	}
	out := make([]models.WikiDocument, 0, len(docs))
	for _, d := range docs {
		d.Content, d.ContentState = "", nil
		out = append(out, d)
	}
	return out, nil
}

func (f *DocRepo) FindContentState(_ context.Context, id uuid.UUID) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.Docs {
		if d.DocumentID == id {
			return d.ContentState, nil
		}
	}
	return nil, nil
}

func (f *DocRepo) FindChildDocumentsWithCounts(_ context.Context, opID uuid.UUID, parentID *uuid.UUID) ([]models.WikiDocument, map[uuid.UUID]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.WikiDocument
	for _, d := range f.Docs {
		if d.OperationID != opID || d.DeletedAt != nil {
			continue
		}
		if (parentID == nil && d.ParentDocumentID == nil) || (parentID != nil && d.ParentDocumentID != nil && *d.ParentDocumentID == *parentID) {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].SortOrder < out[j].SortOrder })
	return out, map[uuid.UUID]int{}, nil
}

func (f *DocRepo) NestingDepth(ctx context.Context, parentID uuid.UUID) (int, error) {
	d, err := f.FindByID(ctx, parentID)
	if err != nil {
		return 0, err
	}
	return len(d.PathIDs) + 1, nil
}

// ByTitle returns the first document with the title, for assertions.
func (f *DocRepo) ByTitle(title string) (models.WikiDocument, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range f.Docs {
		if d.Title == title {
			return d, true
		}
	}
	return models.WikiDocument{}, false
}

// Children returns the live children of parent in sort order.
func (f *DocRepo) Children(opID uuid.UUID, parent *uuid.UUID) []models.WikiDocument {
	out, _, _ := f.FindChildDocumentsWithCounts(context.Background(), opID, parent)
	return out
}

// ---------------------------------------------------------------------------
// Attachments
// ---------------------------------------------------------------------------

// Store is an in-memory blob.ObjectStore.
type Store struct {
	mu    sync.Mutex
	Bytes map[string][]byte
	Types map[string]string
	// PutStreamErr makes PutStream fail, for the upload half of an export
	// that cannot finish: a bucket that has gone away mid-archive.
	PutStreamErr error
}

func NewStore() *Store {
	return &Store{Bytes: map[string][]byte{}, Types: map[string]string{}}
}

func (s *Store) Put(_ context.Context, key string, body io.Reader, _ int64, contentType string) error {
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Bytes[key] = b
	s.Types[key] = contentType
	return nil
}

// PutStream stores what it is given, like Put. The production store uploads
// in parts as the bytes arrive; there is nothing to simulate about that in
// memory, so the only difference kept here is the one callers depend on —
// the size comes back from the store, not from the caller.
func (s *Store) PutStream(_ context.Context, key string, body io.Reader, contentType string) (int64, error) {
	s.mu.Lock()
	failure := s.PutStreamErr
	s.mu.Unlock()
	if failure != nil {
		return 0, failure
	}
	b, err := io.ReadAll(body)
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Bytes[key] = b
	s.Types[key] = contentType
	return int64(len(b)), nil
}

func (s *Store) Get(_ context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.Bytes[key]
	if !ok {
		return nil, blob.ObjectInfo{}, ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), blob.ObjectInfo{ContentLength: int64(len(b)), ContentType: s.Types[key]}, nil
}

func (s *Store) Head(_ context.Context, key string) (blob.ObjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.Bytes[key]
	if !ok {
		return blob.ObjectInfo{}, ErrNotFound
	}
	return blob.ObjectInfo{ContentLength: int64(len(b)), ContentType: s.Types[key]}, nil
}

func (s *Store) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Bytes, key)
	delete(s.Types, key)
	return nil
}

// Keys returns the stored keys, sorted.
func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.Bytes))
	for k := range s.Bytes {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ImageRepo is an in-memory IWikiImageRepository.
type ImageRepo struct {
	mu     sync.Mutex
	Images map[uuid.UUID]models.WikiImage
}

func NewImageRepo(imgs ...models.WikiImage) *ImageRepo {
	r := &ImageRepo{Images: map[uuid.UUID]models.WikiImage{}}
	for _, i := range imgs {
		r.Images[i.ImageID] = i
	}
	return r
}

func (r *ImageRepo) Create(_ context.Context, img *models.WikiImage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Images[img.ImageID] = *img
	return nil
}

func (r *ImageRepo) FindByID(_ context.Context, id uuid.UUID) (models.WikiImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	img, ok := r.Images[id]
	if !ok {
		return models.WikiImage{}, ErrNotFound
	}
	return img, nil
}

func (r *ImageRepo) FindByIDs(_ context.Context, ids []uuid.UUID) ([]models.WikiImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiImage
	for _, id := range ids {
		if img, ok := r.Images[id]; ok {
			out = append(out, img)
		}
	}
	return out, nil
}

func (r *ImageRepo) FindByDocumentID(_ context.Context, docID uuid.UUID) ([]models.WikiImage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiImage
	for _, i := range r.Images {
		if i.DocumentID == docID {
			out = append(out, i)
		}
	}
	return out, nil
}

func (r *ImageRepo) FindCandidatesOlderThan(_ context.Context, _ time.Time, _ int64) ([]models.WikiImage, error) {
	return nil, nil
}

func (r *ImageRepo) HardDelete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Images, id)
	return nil
}

// FileRepo is an in-memory IWikiFileRepository.
type FileRepo struct {
	mu    sync.Mutex
	Files map[uuid.UUID]models.WikiFile
}

func NewFileRepo(files ...models.WikiFile) *FileRepo {
	r := &FileRepo{Files: map[uuid.UUID]models.WikiFile{}}
	for _, f := range files {
		r.Files[f.FileID] = f
	}
	return r
}

func (r *FileRepo) Create(_ context.Context, f *models.WikiFile) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Files[f.FileID] = *f
	return nil
}

func (r *FileRepo) FindByID(_ context.Context, id uuid.UUID) (models.WikiFile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, ok := r.Files[id]
	if !ok {
		return models.WikiFile{}, ErrNotFound
	}
	return f, nil
}

func (r *FileRepo) FindByDocumentID(_ context.Context, docID uuid.UUID) ([]models.WikiFile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiFile
	for _, f := range r.Files {
		if f.DocumentID == docID {
			out = append(out, f)
		}
	}
	return out, nil
}

func (r *FileRepo) FindCandidatesOlderThan(_ context.Context, _ time.Time, _ int64) ([]models.WikiFile, error) {
	return nil, nil
}

func (r *FileRepo) HardDelete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Files, id)
	return nil
}

// Ingestor is an in-memory wikitransfer.Ingestor that records every blob
// under the id it was asked to use.
type Ingestor struct {
	mu        sync.Mutex
	Images    map[uuid.UUID][]byte
	Files     map[uuid.UUID][]byte
	Filenames map[uuid.UUID]string
	Owners    map[uuid.UUID]uuid.UUID
	Discarded []uuid.UUID
	// FailImages makes every image ingest fail.
	FailImages bool
}

func NewIngestor() *Ingestor {
	return &Ingestor{
		Images: map[uuid.UUID][]byte{}, Files: map[uuid.UUID][]byte{},
		Filenames: map[uuid.UUID]string{}, Owners: map[uuid.UUID]uuid.UUID{},
	}
}

func (i *Ingestor) IngestImageWithID(_ context.Context, doc *models.WikiDocument, uploader uuid.UUID, body io.Reader, imageID uuid.UUID) (*models.WikiImage, *wiki.IngestError) {
	if i.FailImages {
		return nil, &wiki.IngestError{Status: 500, Message: "simulated image failure"}
	}
	b, _ := io.ReadAll(body)
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Images[imageID] = b
	i.Owners[imageID] = doc.DocumentID
	return &models.WikiImage{ImageID: imageID, DocumentID: doc.DocumentID, OperationID: doc.OperationID, UploadedByID: uploader, SizeBytes: int64(len(b))}, nil
}

func (i *Ingestor) IngestFileWithID(_ context.Context, doc *models.WikiDocument, uploader uuid.UUID, body io.Reader, filename, contentType string, fileID uuid.UUID) (*models.WikiFile, *wiki.IngestError) {
	b, _ := io.ReadAll(body)
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Files[fileID] = b
	i.Filenames[fileID] = filename
	i.Owners[fileID] = doc.DocumentID
	return &models.WikiFile{FileID: fileID, DocumentID: doc.DocumentID, OperationID: doc.OperationID, UploadedByID: uploader, Filename: filename, ContentType: contentType, SizeBytes: int64(len(b))}, nil
}

func (i *Ingestor) DiscardImage(_ context.Context, id uuid.UUID) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.Images, id)
	i.Discarded = append(i.Discarded, id)
	return nil
}

func (i *Ingestor) DiscardFile(_ context.Context, id uuid.UUID) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.Files, id)
	i.Discarded = append(i.Discarded, id)
	return nil
}

// ---------------------------------------------------------------------------
// Sidecar
// ---------------------------------------------------------------------------

var uuidRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// Rebaser is a text-level stand-in for the sidecar's rebase-document
// route. Bodies are plain text in which references are written as
// `doc:<uuid>`, `host:<uuid>`, `hash:<uuid>`, `cred:<uuid>`,
// `/api/v1/wiki/images/<uuid>` and `/api/v1/wiki/files/<uuid>`. Ids in the
// map are rewritten; dropped ids become the literal `[dropped]`; the
// projection lists what remains.
type Rebaser struct {
	mu    sync.Mutex
	Calls []wiki.RebaseRequest
	// DrawingCalls records the scene rebases a run performed, so a test can
	// assert a drawing took the scene route rather than the prose one.
	DrawingCalls []wiki.RebaseDrawingRequest
	// FailBodyContaining makes the call fail when the body contains this.
	FailBodyContaining string
}

func (r *Rebaser) RebaseDocument(_ context.Context, req wiki.RebaseRequest) (wiki.RebaseResult, error) {
	r.mu.Lock()
	r.Calls = append(r.Calls, req)
	r.mu.Unlock()

	body := req.Markdown
	if len(req.ContentState) > 0 {
		body = string(req.ContentState)
	}
	if r.FailBodyContaining != "" && strings.Contains(body, r.FailBodyContaining) {
		return wiki.RebaseResult{}, errors.New("simulated rebase failure")
	}

	drop := map[string]struct{}{}
	for _, id := range req.Drop {
		drop[strings.ToLower(id)] = struct{}{}
	}
	dropKinds := map[wiki.ChipKind]struct{}{}
	for _, k := range req.DropUnmappedKinds {
		dropKinds[k] = struct{}{}
	}
	res := wiki.RebaseResult{SchemaVersion: 1}
	seen := map[string]struct{}{}

	kindOf := func(prefix string) wiki.ChipKind {
		switch prefix {
		case "doc:":
			return wiki.ChipDoc
		case "machine:":
			return wiki.ChipMachine
		case "hash:":
			return wiki.ChipHash
		case "cred:":
			return wiki.ChipCredential
		}
		return ""
	}

	tokenRe := regexp.MustCompile(`(doc:|machine:|hash:|cred:|/api/v1/wiki/images/|/api/v1/wiki/files/)(` + uuidRe.String() + `)`)
	out := tokenRe.ReplaceAllStringFunc(body, func(m string) string {
		sub := tokenRe.FindStringSubmatch(m)
		prefix, id := sub[1], strings.ToLower(sub[2])
		mapped, ok := req.IDMap[id]
		if !ok {
			for k, v := range req.IDMap {
				if strings.EqualFold(k, id) {
					mapped, ok = v, true
				}
			}
		}
		kind := kindOf(prefix)
		if ok {
			id = strings.ToLower(mapped)
			res.Remapped++
		} else if kind != "" {
			if _, d := drop[id]; d {
				res.Dropped++
				return "[dropped]"
			}
			if _, d := dropKinds[kind]; d {
				res.Dropped++
				return "[dropped]"
			}
			res.Unmapped = append(res.Unmapped, id)
		} else {
			res.Unmapped = append(res.Unmapped, id)
		}
		if _, dup := seen[prefix+id]; !dup {
			seen[prefix+id] = struct{}{}
			switch prefix {
			case "doc:":
				res.References = append(res.References, id)
			case "machine:":
				res.MachineReferences = append(res.MachineReferences, id)
			case "hash:":
				res.HashReferences = append(res.HashReferences, id)
			case "cred:":
				res.CredentialReferences = append(res.CredentialReferences, id)
			case "/api/v1/wiki/images/":
				res.ImageReferences = append(res.ImageReferences, id)
			case "/api/v1/wiki/files/":
				res.FileReferences = append(res.FileReferences, id)
			}
		}
		return prefix + id
	})
	res.ContentState = []byte(out)
	res.Content = out
	if strings.Contains(out, "checklist") {
		res.Checklist = wiki.ChecklistCoverage{Total: 1, Required: 1, Answered: 1}
	}
	return res, nil
}

// Renderer turns fake content_state (plain text) back into "markdown" by
// returning it verbatim, so the exported .md copies and the reference
// collectors see the same ids the fake sidecar would.
type Renderer struct{}

func (Renderer) YjsToMarkdown(_ context.Context, state []byte) (string, error) {
	return string(state), nil
}

// YjsToExcalidraw stands in for the sidecar's scene reader. A fake drawing's
// content_state is either the scene JSON itself — which comes back verbatim,
// so a test can pin exactly what an exporter does with a given scene — or
// plain text, which becomes a one-element scene carrying it.
func (Renderer) YjsToExcalidraw(_ context.Context, state []byte) (wiki.ExcalidrawScene, error) {
	var scene wiki.ExcalidrawScene
	if trimmed := bytes.TrimSpace(state); len(trimmed) > 0 && trimmed[0] == '{' && json.Valid(trimmed) {
		if err := json.Unmarshal(trimmed, &scene); err != nil {
			return wiki.ExcalidrawScene{}, err
		}
		return scene, nil
	}
	element, err := json.Marshal(map[string]any{"id": "text-1", "type": "text", "text": string(state)})
	if err != nil {
		return wiki.ExcalidrawScene{}, err
	}
	return wiki.ExcalidrawScene{
		Elements: []json.RawMessage{element},
		AppState: map[string]any{"viewBackgroundColor": "#ffffff"},
	}, nil
}

// NewDrawingRenderer builds the real wiki.DrawingFileRenderer over the fake
// sidecar and the given attachment fakes, so a test exercises the same file
// builder the bundle, the markdown export and the editor all use.
func NewDrawingRenderer(images repository.IWikiImageRepository, store blob.ObjectStore) *wiki.DrawingFileRenderer {
	return wiki.NewDrawingFileRenderer(Renderer{}, images, store)
}

// ---------------------------------------------------------------------------
// Credentials, hosts, hashes, operations
// ---------------------------------------------------------------------------

// CredentialRepo is an in-memory ICredentialRepository for FindByID/Create.
type CredentialRepo struct {
	repository.ICredentialRepository
	mu    sync.Mutex
	Creds map[uuid.UUID]models.Credential
}

func NewCredentialRepo(creds ...models.Credential) *CredentialRepo {
	r := &CredentialRepo{Creds: map[uuid.UUID]models.Credential{}}
	for _, c := range creds {
		r.Creds[c.CredentialID] = c
	}
	return r
}

func (r *CredentialRepo) Create(_ context.Context, c *models.Credential) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Creds[c.CredentialID] = *c
	return nil
}

func (r *CredentialRepo) FindByID(_ context.Context, id uuid.UUID) (models.Credential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.Creds[id]
	if !ok {
		return models.Credential{}, ErrNotFound
	}
	return c, nil
}

// MachineRepo answers FindByID from a map.
type MachineRepo struct {
	repository.IMachineRepository
	Machines map[uuid.UUID]models.Machine
}

func (r *MachineRepo) FindByID(_ context.Context, id uuid.UUID) (models.Machine, error) {
	m, ok := r.Machines[id]
	if !ok {
		return models.Machine{}, ErrNotFound
	}
	return m, nil
}

// HashRepo answers FindByID from a map.
type HashRepo struct {
	repository.IHashRepository
	Hashes map[uuid.UUID]models.Hash
}

func (r *HashRepo) FindByID(_ context.Context, id uuid.UUID) (models.Hash, error) {
	h, ok := r.Hashes[id]
	if !ok {
		return models.Hash{}, ErrNotFound
	}
	return h, nil
}

// OperationRepo answers FindByID from a map.
type OperationRepo struct {
	repository.IOperationRepository
	Ops map[uuid.UUID]models.Operation
}

func (r *OperationRepo) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	op, ok := r.Ops[id]
	if !ok {
		return models.Operation{}, ErrNotFound
	}
	return op, nil
}

// ---------------------------------------------------------------------------
// Jobs
// ---------------------------------------------------------------------------

// JobRepo is an in-memory IWikiTransferJobRepository.
type JobRepo struct {
	mu   sync.Mutex
	Jobs map[uuid.UUID]*models.WikiTransferJob
	seq  int
	// order preserves insertion order for Claim.
	order []uuid.UUID
}

func NewJobRepo() *JobRepo {
	return &JobRepo{Jobs: map[uuid.UUID]*models.WikiTransferJob{}}
}

func (r *JobRepo) Create(_ context.Context, job *models.WikiTransferJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	job.CreateAt = time.Now().UTC().Add(time.Duration(r.seq) * time.Millisecond)
	cp := *job
	r.Jobs[job.JobID] = &cp
	r.order = append(r.order, job.JobID)
	return nil
}

func (r *JobRepo) FindByID(_ context.Context, id uuid.UUID) (models.WikiTransferJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.Jobs[id]
	if !ok {
		return models.WikiTransferJob{}, ErrNotFound
	}
	return *j, nil
}

func (r *JobRepo) FindByOperationID(_ context.Context, opID uuid.UUID, _ int64) ([]models.WikiTransferJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiTransferJob
	for i := len(r.order) - 1; i >= 0; i-- {
		if j := r.Jobs[r.order[i]]; j != nil && j.OperationID == opID {
			out = append(out, *j)
		}
	}
	return out, nil
}

func (r *JobRepo) Claim(_ context.Context, now time.Time) (models.WikiTransferJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.order {
		j := r.Jobs[id]
		if j != nil && j.Status == models.WikiTransferQueued {
			j.Status = models.WikiTransferRunning
			t := now
			j.StartedAt = &t
			return *j, nil
		}
	}
	return models.WikiTransferJob{}, repository.ErrNoQueuedJob
}

func (r *JobRepo) CountRunningForOperation(_ context.Context, opID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var n int64
	for _, j := range r.Jobs {
		if j.OperationID == opID && (j.Status == models.WikiTransferQueued || j.Status == models.WikiTransferRunning) {
			n++
		}
	}
	return n, nil
}

// Update applies the subset of fields the runner writes.
func (r *JobRepo) Update(_ context.Context, id uuid.UUID, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.Jobs[id]
	if !ok {
		return ErrNotFound
	}
	for k, v := range updates {
		switch k {
		case "status":
			j.Status = v.(models.WikiTransferStatus)
		case "error":
			j.Error = v.(string)
		case "report":
			j.Report = v.([]byte)
		case "artifact_key":
			j.ArtifactKey = v.(string)
		case "artifact_name":
			j.ArtifactName = v.(string)
		case "artifact_size":
			j.ArtifactSize = v.(int64)
		case "progress":
			j.Progress = v.(models.WikiTransferProgress)
		case "format":
			j.Format = v.(models.WikiTransferFormat)
		case "finished_at":
			t := v.(time.Time)
			j.FinishedAt = &t
		case "expires_at":
			j.ExpiresAt = v.(time.Time)
		}
	}
	return nil
}

func (r *JobRepo) FindExpired(_ context.Context, now time.Time, _ int64) ([]models.WikiTransferJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiTransferJob
	for _, j := range r.Jobs {
		if j.IsTerminal() && j.ExpiresAt.Before(now) {
			out = append(out, *j)
		}
	}
	return out, nil
}

func (r *JobRepo) FindStale(_ context.Context, cutoff time.Time, _ int64) ([]models.WikiTransferJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.WikiTransferJob
	for _, j := range r.Jobs {
		if j.Status == models.WikiTransferRunning && j.StartedAt != nil && j.StartedAt.Before(cutoff) {
			out = append(out, *j)
		}
	}
	return out, nil
}

func (r *JobRepo) Delete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Jobs, id)
	return nil
}

// RebaseDrawing is the scene counterpart of RebaseDocument.
//
// The fake treats ContentState as an opaque string, exactly as the prose fake
// does, and rewrites any wiki image id it finds using the same IDMap. That is
// enough to test what the materialiser is responsible for — that a drawing
// goes through this call, that the mapping reaches it, and that unmapped
// images are reported — without reimplementing Y.js here.
func (r *Rebaser) RebaseDrawing(_ context.Context, req wiki.RebaseDrawingRequest) (wiki.RebaseDrawingResult, error) {
	r.mu.Lock()
	r.DrawingCalls = append(r.DrawingCalls, req)
	r.mu.Unlock()

	body := string(req.ContentState)
	if r.FailBodyContaining != "" && strings.Contains(body, r.FailBodyContaining) {
		return wiki.RebaseDrawingResult{}, errors.New("simulated drawing rebase failure")
	}

	res := wiki.RebaseDrawingResult{}
	seen := map[string]struct{}{}

	out := uuidRe.ReplaceAllStringFunc(body, func(id string) string {
		lower := strings.ToLower(id)
		mapped, ok := req.IDMap[lower]
		if !ok {
			for k, v := range req.IDMap {
				if strings.EqualFold(k, lower) {
					mapped, ok = v, true
				}
			}
		}
		if ok {
			lower = strings.ToLower(mapped)
			res.Remapped++
		} else {
			res.Unmapped = append(res.Unmapped, lower)
			return lower
		}
		if _, dup := seen[lower]; !dup {
			seen[lower] = struct{}{}
			res.ImageReferences = append(res.ImageReferences, lower)
		}
		return lower
	})

	res.ContentState = []byte(out)
	res.Content = out
	res.ElementCount = strings.Count(out, "element") + 1
	res.VersionSum = res.ElementCount
	return res, nil
}
