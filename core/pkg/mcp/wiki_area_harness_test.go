package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"go.uber.org/zap"
)

// A small world for the wiki and attachment tools: two operations the key's
// owner belongs to (A as operator, B as viewer), one the owner is not in (C),
// pages in each, and fakes for the resolver, the repositories and the sidecar
// that record what reached them. The fakes do no authorization of their own,
// so what a test sees refused was refused by this package.

type wikiWorld struct {
	t      *testing.T
	owner  uuid.UUID
	opA    uuid.UUID // owner is operator
	opB    uuid.UUID // owner is viewer
	opC    uuid.UUID // owner is not a member
	docs   *worldWikiDocs
	repo   *worldWikiRepo
	files  *worldFileRepo
	car    *fakeSidecar
	server *Server
}

func newWikiWorld(t *testing.T) *wikiWorld {
	t.Helper()
	w := &wikiWorld{t: t, owner: uuid.New(), opA: uuid.New(), opB: uuid.New(), opC: uuid.New()}
	ops := worldOps{ops: map[uuid.UUID]models.Operation{
		w.opA: {OperationID: w.opA, Name: "A", Members: []models.OperationMember{{UserID: w.owner, Role: models.OperationRoleOperator}}},
		w.opB: {OperationID: w.opB, Name: "B", Members: []models.OperationMember{{UserID: w.owner, Role: models.OperationRoleViewer}}},
		w.opC: {OperationID: w.opC, Name: "C"},
	}}
	w.docs = &worldWikiDocs{docs: map[uuid.UUID]*models.WikiDocument{}}
	w.repo = &worldWikiRepo{docs: w.docs}
	w.files = &worldFileRepo{files: map[uuid.UUID]models.WikiFile{}}
	w.car = newFakeSidecar(t)
	w.server = &Server{deps: Deps{
		WikiDocs:      w.docs,
		WikiDocRepo:   w.repo,
		WikiFileRepo:  w.files,
		OperationRepo: ops,
		Hocuspocus:    wiki.NewHocuspocusClient(w.car.srv.URL, "secret", zap.NewNop()),
		Logger:        zap.NewNop(),
	}}
	return w
}

// ctx is a write-enabled operator key with no scope list.
func (w *wikiWorld) ctx() context.Context {
	return w.ctxFor(&gqlctx.AgentInfo{AgentKeyID: "key-1", MaxRole: models.OperationRoleOperator, AllowWrites: true})
}

// ctxScoped is ctx with the key scoped to the given operations.
func (w *wikiWorld) ctxScoped(ops ...uuid.UUID) context.Context {
	return w.ctxFor(&gqlctx.AgentInfo{AgentKeyID: "key-1", MaxRole: models.OperationRoleOperator, AllowWrites: true, OperationScopes: ops})
}

func (w *wikiWorld) ctxFor(agent *gqlctx.AgentInfo) context.Context {
	return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID: w.owner.String(), Username: "alice", Roles: []string{"user"}, Agent: agent,
	})
}

// page adds a prose page to an operation, under parent when one is given.
func (w *wikiWorld) page(op uuid.UUID, title string, parent *models.WikiDocument) *models.WikiDocument {
	d := &models.WikiDocument{DocumentID: uuid.New(), OperationID: op, Title: title, PathIDs: []uuid.UUID{}}
	if parent != nil {
		pid := parent.DocumentID
		d.ParentDocumentID = &pid
		d.PathIDs = append(append([]uuid.UUID{}, parent.PathIDs...), parent.DocumentID)
	}
	w.docs.put(d)
	return d
}

func (w *wikiWorld) drawing(op uuid.UUID, title string) *models.WikiDocument {
	d := w.page(op, title, nil)
	d.Kind = models.WikiDocumentKindDrawing
	return d
}

// --- Operations ---

// worldOps answers FindByID; the rest of the repository is not reached by
// these tools, and a call to it panics, which a test notices.
type worldOps struct {
	repository.IOperationRepository
	ops map[uuid.UUID]models.Operation
}

func (o worldOps) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if models.IsPublicOperation(id) {
		return models.SynthesizePublicOperation(), nil
	}
	op, ok := o.ops[id]
	if !ok {
		return models.Operation{}, fmt.Errorf("not found")
	}
	return op, nil
}

// --- Wiki resolver ---

type worldWikiDocs struct {
	resolver.IWikiDocumentResolver
	mu        sync.Mutex
	docs      map[uuid.UUID]*models.WikiDocument
	updates   []model.UpdateWikiDocumentInput
	deleted   []string
	created   []model.CreateWikiDocumentInput
	treeCalls int
	templated []string
	flagged   map[string]bool
}

func (f *worldWikiDocs) put(d *models.WikiDocument) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.docs[d.DocumentID] = d
}

func (f *worldWikiDocs) get(id string) (*models.WikiDocument, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.docs[uid]
	if !ok {
		return nil, fmt.Errorf("document not found")
	}
	cp := *d
	return &cp, nil
}

func (f *worldWikiDocs) WikiDocument(_ context.Context, id string) (*models.WikiDocument, error) {
	return f.get(id)
}

func (f *worldWikiDocs) UpdateWikiDocument(_ context.Context, id string, input model.UpdateWikiDocumentInput) (*models.WikiDocument, error) {
	d, err := f.get(id)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.updates = append(f.updates, input)
	stored := f.docs[d.DocumentID]
	if input.Title != nil {
		stored.Title = *input.Title
	}
	if input.Tags != nil {
		stored.Tags = input.Tags
	}
	if input.PageType != nil {
		stored.PageType = *input.PageType
	}
	if input.Status != nil {
		stored.Status = models.WikiDocumentStatus(strings.ToLower(string(*input.Status)))
	}
	if input.ParentDocumentID != nil {
		if *input.ParentDocumentID == "" {
			stored.ParentDocumentID = nil
		} else {
			pid := uuid.MustParse(*input.ParentDocumentID)
			stored.ParentDocumentID = &pid
		}
	}
	f.mu.Unlock()
	return f.get(id)
}

func (f *worldWikiDocs) DeleteWikiDocument(_ context.Context, id string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, id)
	return true, nil
}

func (f *worldWikiDocs) CreateWikiDocument(_ context.Context, opID string, input model.CreateWikiDocumentInput) (*models.WikiDocument, error) {
	f.mu.Lock()
	f.created = append(f.created, input)
	f.mu.Unlock()
	d := &models.WikiDocument{DocumentID: uuid.New(), OperationID: uuid.MustParse(opID), Title: input.Title, Kind: input.Kind.Or()}
	f.put(d)
	return f.get(d.DocumentID.String())
}

func (f *worldWikiDocs) InstantiateTemplate(_ context.Context, templateID, targetOperationID string, _ *string, title *string, _, _, _ *string) (*models.WikiDocument, error) {
	f.mu.Lock()
	f.templated = append(f.templated, templateID)
	f.mu.Unlock()
	t := "From template"
	if title != nil {
		t = *title
	}
	d := &models.WikiDocument{DocumentID: uuid.New(), OperationID: uuid.MustParse(targetOperationID), Title: t}
	f.put(d)
	return f.get(d.DocumentID.String())
}

func (f *worldWikiDocs) SetWikiDocumentTemplate(_ context.Context, id string, isTemplate bool) (*models.WikiDocument, error) {
	f.mu.Lock()
	if f.flagged == nil {
		f.flagged = map[string]bool{}
	}
	f.flagged[id] = isTemplate
	if d, ok := f.docs[uuid.MustParse(id)]; ok {
		d.IsTemplate = isTemplate
	}
	f.mu.Unlock()
	return f.get(id)
}

// live lists an operation's pages that are not in the trash, the way the
// resolver's tree and the repository's summaries do.
func (f *worldWikiDocs) live(opID uuid.UUID, templatesOnly bool) []models.WikiDocument {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.WikiDocument
	for _, d := range f.docs {
		if d.OperationID != opID || d.DeletedAt != nil || (templatesOnly && !d.IsTemplate) {
			continue
		}
		out = append(out, *d)
	}
	return out
}

func (f *worldWikiDocs) WikiDocumentTree(_ context.Context, operationID string) ([]*models.WikiDocument, error) {
	f.mu.Lock()
	f.treeCalls++
	f.mu.Unlock()
	docs := f.live(uuid.MustParse(operationID), false)
	out := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		out[i] = &docs[i]
	}
	return out, nil
}

func (f *worldWikiDocs) WikiTemplates(_ context.Context, operationID string) ([]*models.WikiDocument, error) {
	docs := f.live(uuid.MustParse(operationID), true)
	out := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		out[i] = &docs[i]
	}
	return out, nil
}

// --- Wiki repository ---

type worldWikiRepo struct {
	repository.IWikiDocumentRepository
	docs      *worldWikiDocs
	tags      []repository.TagCount
	pageTypes []repository.PageTypeCount
	summaries int
}

func (r *worldWikiRepo) FindSummariesByOperationID(_ context.Context, opID uuid.UUID, templatesOnly bool) ([]models.WikiDocument, error) {
	r.summaries++
	return r.docs.live(opID, templatesOnly), nil
}

func (r *worldWikiRepo) AggregateTagCounts(context.Context, uuid.UUID) ([]repository.TagCount, error) {
	return r.tags, nil
}

func (r *worldWikiRepo) AggregatePageTypeCounts(context.Context, uuid.UUID) ([]repository.PageTypeCount, error) {
	return r.pageTypes, nil
}

// --- Attachments ---

type worldFileRepo struct {
	repository.IWikiFileRepository
	files map[uuid.UUID]models.WikiFile
}

func (r *worldFileRepo) FindByID(_ context.Context, id uuid.UUID) (models.WikiFile, error) {
	f, ok := r.files[id]
	if !ok {
		return models.WikiFile{}, fmt.Errorf("not found")
	}
	return f, nil
}

func (r *worldFileRepo) FindByDocumentID(_ context.Context, docID uuid.UUID) ([]models.WikiFile, error) {
	var out []models.WikiFile
	for _, f := range r.files {
		if f.DocumentID == docID {
			out = append(out, f)
		}
	}
	return out, nil
}

// --- Sidecar ---

// fakeSidecar answers the collaboration service's internal routes with what
// a test set, and counts what reached it.
type fakeSidecar struct {
	srv     *httptest.Server
	mu      sync.Mutex
	calls   map[string]int
	bodies  map[string][]byte
	replies map[string]any
	status  map[string]int
}

func newFakeSidecar(t *testing.T) *fakeSidecar {
	t.Helper()
	f := &fakeSidecar{calls: map[string]int{}, bodies: map[string][]byte{}, replies: map[string]any{}, status: map[string]int{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.calls[r.URL.Path]++
		f.bodies[r.URL.Path] = body
		reply, status := f.replies[r.URL.Path], f.status[r.URL.Path]
		f.mu.Unlock()
		if status == 0 {
			status = http.StatusOK
		}
		if reply == nil {
			reply = map[string]any{}
		}
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(status)
		_ = json.NewEncoder(rw).Encode(reply)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeSidecar) reply(path string, v any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[path] = v
}

// answer sets a reply with its status, for the routes whose refusals are
// carried by the status code.
func (f *fakeSidecar) answer(path string, status int, v any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[path] = v
	f.status[path] = status
}

// sent decodes the last body that reached path.
func (f *fakeSidecar) sent(path string, into any) {
	f.mu.Lock()
	body := f.bodies[path]
	f.mu.Unlock()
	_ = json.Unmarshal(body, into)
}

func (f *fakeSidecar) count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[path]
}

// total is every call that reached the sidecar, on any route.
func (f *fakeSidecar) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		n += c
	}
	return n
}

// mustRefuse fails unless err is a refusal mentioning every want.
func mustRefuse(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("the call succeeded, want a refusal")
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("error %q does not mention %q", err, w)
		}
	}
}

// encodedSize is what a payload costs on the wire, measured the way the
// dispatcher encodes it.
func encodedSize(t *testing.T, v any) int {
	t.Helper()
	b, err := encodeResult(v)
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}
