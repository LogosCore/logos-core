package builds

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/minio/minio-go/v7"
	"github.com/qiniu/qmgo"
)

// In-memory stand-ins with the repositories' compare-and-set semantics.

type fakeFiles struct {
	mu   sync.Mutex
	rows map[uuid.UUID]models.BuildFile
}

func (f *fakeFiles) Insert(_ context.Context, file *models.BuildFile) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows[file.FileID] = *file
	return nil
}

func (f *fakeFiles) FindByFileID(_ context.Context, id uuid.UUID) (*models.BuildFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	file, ok := f.rows[id]
	if !ok {
		return nil, qmgo.ErrNoSuchDocuments
	}
	return &file, nil
}

func (f *fakeFiles) List(_ context.Context, op uuid.UUID) ([]models.BuildFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.BuildFile
	for _, file := range f.rows {
		if file.OperationID == op {
			out = append(out, file)
		}
	}
	return out, nil
}

func (f *fakeFiles) ListCreatedBefore(_ context.Context, cutoff time.Time, _ int64) ([]models.BuildFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.BuildFile
	for _, file := range f.rows {
		if file.CreatedAt.Before(cutoff) {
			out = append(out, file)
		}
	}
	return out, nil
}

func (f *fakeFiles) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.rows[id]
	delete(f.rows, id)
	return ok, nil
}

func (f *fakeFiles) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, file := range f.rows {
		if file.OperationID == op {
			delete(f.rows, id)
		}
	}
	return nil
}

type fakeBuilds struct {
	mu   sync.Mutex
	rows map[uuid.UUID]*models.Build
}

func (f *fakeBuilds) SetDescription(_ context.Context, id uuid.UUID, description string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok {
		b.Description = description
	}
	return nil
}

func (f *fakeBuilds) SetNewSessionsDisabled(_ context.Context, id uuid.UUID, disabled bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok {
		b.NewSessionsDisabled = disabled
	}
	return nil
}

func (f *fakeBuilds) SetCredentialRevs(_ context.Context, id uuid.UUID, revs map[string]int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok && len(revs) > 0 {
		b.CredentialRevs = revs
	}
	return nil
}

func (f *fakeBuilds) SetCrypto(_ context.Context, id uuid.UUID, crypto protocol.BuildCrypto) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.Crypto != nil {
		return false, nil
	}
	b.Crypto = &crypto
	return true, nil
}

func (f *fakeBuilds) CountByCredentialID(_ context.Context, id uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var n int64
	for _, b := range f.rows {
		for _, c := range b.CredentialIDs {
			if c == id {
				n++
			}
		}
	}
	return n, nil
}

func (f *fakeBuilds) Insert(_ context.Context, b *models.Build) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *b
	f.rows[b.BuildID] = &cp
	return nil
}

func (f *fakeBuilds) FindByBuildID(_ context.Context, id uuid.UUID) (*models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok {
		return nil, qmgo.ErrNoSuchDocuments
	}
	cp := *b
	return &cp, nil
}

func (f *fakeBuilds) FindOtherByPersistedSessionID(_ context.Context, op, sessionID, excludeBuildID uuid.UUID) (*models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, b := range f.rows {
		if b.OperationID == op && b.BuildID != excludeBuildID && b.PersistedSessionID != nil && *b.PersistedSessionID == sessionID {
			cp := *b
			return &cp, nil
		}
	}
	return nil, qmgo.ErrNoSuchDocuments
}

func (f *fakeBuilds) sorted(keep func(*models.Build) bool) []models.Build {
	var out []models.Build
	for _, b := range f.rows {
		if keep(b) {
			out = append(out, *b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// List is newest first, at most limit (0: all), as the repository's.
func (f *fakeBuilds) IDsWithCommands(context.Context, uuid.UUID, string, []string) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeBuilds) List(_ context.Context, op uuid.UUID, limit int64) ([]models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sorted(func(b *models.Build) bool { return b.OperationID == op })
	slices.Reverse(out)
	if limit > 0 && int64(len(out)) > limit {
		out = out[:limit]
	}
	return out, nil
}

// FindByOperationIDWithCursor pages newest first; only the state and module
// filters are faked (search is the repository's, tested against Mongo).
func (f *fakeBuilds) FindByOperationIDWithCursor(_ context.Context, op uuid.UUID, filter repository.BuildFilter, _ *pagination.Cursor, limit int64, _ bool) ([]models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sorted(func(b *models.Build) bool {
		if b.OperationID != op {
			return false
		}
		if len(filter.States) > 0 && !slices.Contains(filter.States, b.State) {
			return false
		}
		if len(filter.ModuleNames) > 0 && !slices.Contains(filter.ModuleNames, b.ModuleName) {
			return false
		}
		if len(filter.Targets) > 0 && !slices.Contains(filter.Targets, b.Target) {
			return false
		}
		if len(filter.Platforms) > 0 && !slices.Contains(filter.Platforms, b.Platform) {
			return false
		}
		if len(filter.Kinds) > 0 && !slices.Contains(filter.Kinds, b.EffectiveKind()) {
			return false
		}
		if len(filter.Formats) > 0 && (b.Artifact == nil || !slices.Contains(filter.Formats, b.Artifact.Format)) {
			return false
		}
		for _, tr := range filter.Traits {
			if b.Artifact == nil || !slices.Contains(b.Artifact.Traits, tr) {
				return false
			}
		}
		return true
	})
	slices.Reverse(out)
	if limit > 0 && int64(len(out)) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeBuilds) ListByInputBuildID(_ context.Context, op, inputBuildID uuid.UUID) ([]models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sorted(func(b *models.Build) bool {
		return b.OperationID == op && slices.Contains(b.InputBuildIDs, inputBuildID)
	})
	slices.Reverse(out)
	return out, nil
}

func (f *fakeBuilds) ExistingBuildIDs(_ context.Context, op uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if b, ok := f.rows[id]; ok && b.OperationID == op {
			out[id] = true
		}
	}
	return out, nil
}

func (f *fakeBuilds) CountByOperationID(ctx context.Context, op uuid.UUID, filter repository.BuildFilter) (int64, error) {
	bs, err := f.FindByOperationIDWithCursor(ctx, op, filter, nil, 0, true)
	return int64(len(bs)), err
}

func (f *fakeBuilds) BackfillSearchText(context.Context) (int64, error) { return 0, nil }

func (f *fakeBuilds) ListUnfinished(context.Context) ([]models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sorted(func(b *models.Build) bool { return !b.Finished() }), nil
}

func (f *fakeBuilds) ClaimQueued(_ context.Context, now, until time.Time) (*models.Build, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	queued := f.sorted(func(b *models.Build) bool {
		return b.State == models.BuildStateQueued && !b.RecipeManaged && (b.LeaseUntil == nil || b.LeaseUntil.Before(now))
	})
	if len(queued) == 0 {
		return nil, nil
	}
	b := f.rows[queued[0].BuildID]
	b.LeaseUntil = &until
	cp := *b
	return &cp, nil
}

func (f *fakeBuilds) ReleaseClaim(_ context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok && b.State == models.BuildStateQueued {
		b.LeaseUntil = nil
	}
	return nil
}

func (f *fakeBuilds) RenewLease(_ context.Context, id uuid.UUID, until time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding {
		return false, nil
	}
	b.LeaseUntil = &until
	return true, nil
}

func (f *fakeBuilds) MarkBuilding(_ context.Context, id uuid.UUID, instance, version, schemaID string, deadline time.Time, maxSize int64, request string, at time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateQueued {
		return false, nil
	}
	b.State, b.Instance, b.FactoryVersion, b.Deadline, b.StartedAt, b.LeaseUntil = models.BuildStateBuilding, instance, version, deadline, &at, nil
	b.ArtifactMaxSize, b.Request, b.SchemaID = maxSize, request, schemaID
	return true, nil
}

func (f *fakeBuilds) Unoffer(_ context.Context, id uuid.UUID, instance string, queueDeadline, until time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding || b.Instance != instance || b.ResultReceived {
		return false, nil
	}
	b.State, b.Deadline, b.LeaseUntil, b.Instance, b.FactoryVersion, b.StartedAt = models.BuildStateQueued, queueDeadline, &until, "", "", nil
	b.ArtifactMaxSize, b.Request, b.Plan, b.StepReports, b.SchemaID = 0, "", nil, nil, ""
	return true, nil
}

func (f *fakeBuilds) SetPlan(_ context.Context, id uuid.UUID, instance string, plan []models.BuildPlanStep) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding || b.Instance != instance {
		return false, nil
	}
	b.Plan = plan
	return true, nil
}

// ReportStep keeps a step's first time and its latest message, as the
// repository's $min and $set do.
func (f *fakeBuilds) ReportStep(_ context.Context, id uuid.UUID, instance, step, message string, at time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding || b.Instance != instance {
		return false, nil
	}
	if b.StepReports == nil {
		b.StepReports = map[string]models.BuildStepReport{}
	}
	r, seen := b.StepReports[step]
	if !seen || at.Before(r.StartedAt) {
		r.StartedAt = at
	}
	r.Message = message
	b.StepReports[step] = r
	return true, nil
}

func (f *fakeBuilds) AddUploadedSidecarKey(_ context.Context, id uuid.UUID, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok {
		return qmgo.ErrNoSuchDocuments
	}
	if !slices.Contains(b.UploadedSidecarKeys, key) {
		b.UploadedSidecarKeys = append(b.UploadedSidecarKeys, key)
	}
	return nil
}

func (f *fakeBuilds) RecordResult(_ context.Context, id uuid.UUID, instance string, art models.BuildArtifact, sidecars []models.BuildSidecar, warnings []string, log, searchText string, at time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding || b.Instance != instance || b.ResultReceived {
		return false, nil
	}
	b.ResultReceived, b.ResultAt, b.Artifact, b.Sidecars, b.Warnings, b.Log = true, &at, &art, slices.Clone(sidecars), warnings, log
	if searchText != "" {
		b.SearchText = searchText
	}
	return true, nil
}

func (f *fakeBuilds) Finish(_ context.Context, id uuid.UUID, from []string, out repository.BuildOutcome) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok {
		return false, nil
	}
	match := false
	for _, s := range from {
		match = match || b.State == s
	}
	if !match {
		return false, nil
	}
	b.State, b.FinishedAt, b.LeaseUntil = out.State, &out.At, nil
	if out.Error != nil {
		b.Error = out.Error
	}
	if out.Artifact != nil {
		b.Artifact = out.Artifact
	}
	if out.Warnings != nil {
		b.Warnings = out.Warnings
	}
	if out.Log != "" {
		b.Log = out.Log
	}
	if out.CancelledBy != nil {
		b.CancelledBy = out.CancelledBy
	}
	if out.Instance != "" {
		b.Instance = out.Instance
	}
	if out.FactoryVersion != "" {
		b.FactoryVersion = out.FactoryVersion
	}
	if out.SchemaID != "" {
		b.SchemaID = out.SchemaID
	}
	if out.Request != "" {
		b.Request = out.Request
	}
	if len(out.Inputs) > 0 {
		b.Inputs = out.Inputs
	}
	if len(out.InputBuildIDs) > 0 {
		b.InputBuildIDs = out.InputBuildIDs
	}
	if out.ResultReceived {
		b.ResultReceived = true
	}
	if out.ResultAt != nil {
		b.ResultAt = out.ResultAt
	}
	if out.SearchText != "" {
		b.SearchText = out.SearchText
	}
	return true, nil
}

func (f *fakeBuilds) MarkArtifactDeleted(_ context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok && b.Artifact != nil {
		b.Artifact.Deleted = true
	}
	return nil
}

func (f *fakeBuilds) CountFileReferences(_ context.Context, id uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var n int64
	for _, b := range f.rows {
		for _, fid := range b.FileIDs {
			if fid == id {
				n++
			}
		}
	}
	return n, nil
}

func (f *fakeBuilds) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.rows[id]
	delete(f.rows, id)
	return ok, nil
}

func (f *fakeBuilds) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, b := range f.rows {
		if b.OperationID == op {
			delete(f.rows, id)
		}
	}
	return nil
}

type fakeMinions struct {
	mu   sync.Mutex
	rows map[uuid.UUID]models.Minion
}

func (f *fakeMinions) Insert(_ context.Context, m *models.Minion) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.rows[m.BuildID]; !ok {
		f.rows[m.BuildID] = *m
	}
	return nil
}

func (f *fakeMinions) List(_ context.Context, op uuid.UUID) ([]models.Minion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.Minion
	for _, m := range f.rows {
		if m.OperationID == op {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeMinions) DeleteByBuildID(_ context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.rows, id)
	return nil
}

func (f *fakeMinions) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, m := range f.rows {
		if m.OperationID == op {
			delete(f.rows, id)
		}
	}
	return nil
}

// --- collaborators ---

type fakeRegistry struct {
	mu      sync.Mutex
	schemas map[string]*models.ModuleBuildSchema
	// kept are the schemas KeepBuildSchema kept, by id (their Version and
	// command count: enough to tell them apart here).
	kept map[string]protocol.BuildSchema
	// own are the instances whose schema is their own, not the kind\'s.
	own    map[string]bool
	active []models.Module
	icons  map[string]models.ModuleIcon // by module name, factories only
}

func (f *fakeRegistry) LatestBuildSchema(_ context.Context, name string) (*models.ModuleBuildSchema, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.schemas[name], nil
}

func (f *fakeRegistry) Distributors(context.Context, bool) ([]models.Module, error) { return nil, nil }

func (f *fakeRegistry) KeepBuildSchema(_ context.Context, _ string, schema protocol.BuildSchema) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.kept == nil {
		f.kept = map[string]protocol.BuildSchema{}
	}
	id := fmt.Sprintf("v%d-%d-commands", schema.Version, len(schema.Commands))
	f.kept[id] = schema
	return id, nil
}

func (f *fakeRegistry) SessionSchemaOf(_ context.Context, b *models.Build) (*models.ModuleBuildSchema, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b.SchemaID != "" {
		if sc, ok := f.kept[b.SchemaID]; ok {
			return &models.ModuleBuildSchema{BuildSchema: sc}, nil
		}
	}
	return f.schemas[b.ModuleName], nil
}

func (f *fakeRegistry) LatestBuildSchemas(context.Context) (map[string]*models.ModuleBuildSchema, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.schemas, nil
}

func (f *fakeRegistry) LatestIcons(_ context.Context, moduleType string) (map[string]models.ModuleIcon, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if moduleType != protocol.ServiceFactory {
		return nil, nil
	}
	return f.icons, nil
}

// ListActive lists the registered instances. One at its kind's version
// declares the kind's schema as the test made it, unless it is one of own:
// an instance declaring a schema of its own (another release of the
// factory).
func (f *fakeRegistry) ListActive(context.Context) ([]models.Module, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := append([]models.Module(nil), f.active...)
	for i, m := range out {
		if kind := f.schemas[m.Name]; kind != nil && m.Build != nil && m.Build.Version == kind.Version && !f.own[m.Instance] {
			out[i].Build = kind
		}
	}
	return out, nil
}

func (f *fakeRegistry) FindByInstance(_ context.Context, instance string) (models.Module, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range f.active {
		if m.Instance == instance {
			return m, nil
		}
	}
	return models.Module{}, qmgo.ErrNoSuchDocuments
}

func (f *fakeRegistry) setActive(mods ...models.Module) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.active = mods
}

// fakeChannels holds channel kinds' connection schemas by name.
type fakeChannels struct {
	schemas map[string]*protocol.ConnectionSchema
}

func (f *fakeChannels) Schema(_ context.Context, moduleName string) (*protocol.ConnectionSchema, error) {
	return f.schemas[moduleName], nil
}

// call is one call to a factory's rpc_queue. A factory.build goes as the
// bytes the build keeps (raw); its payload is them read as a factory reads
// them.
type call struct {
	queue, op string
	payload   any
	raw       json.RawMessage
}

// fakeCaller answers factory calls with answer, recording them.
type fakeCaller struct {
	mu     sync.Mutex
	calls  []call
	answer func(c call) (protocol.ReplyEnvelope, error)
}

func (f *fakeCaller) Call(_ context.Context, queue, op string, payload any, _ time.Duration) (protocol.ReplyEnvelope, error) {
	c := call{queue: queue, op: op, payload: payload}
	if op == protocol.TypeFactoryBuild {
		raw, ok := payload.(json.RawMessage)
		if !ok {
			return protocol.ReplyEnvelope{}, fmt.Errorf("fake factory: a build request goes encoded, as the build keeps it; got %T", payload)
		}
		var req protocol.BuildRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return protocol.ReplyEnvelope{}, fmt.Errorf("fake factory: %w", err)
		}
		c.payload, c.raw = req, raw
	}
	f.mu.Lock()
	f.calls = append(f.calls, c)
	answer := f.answer
	f.mu.Unlock()
	if answer == nil {
		return accept(c), nil
	}
	return answer(c)
}

func (f *fakeCaller) recorded() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]call(nil), f.calls...)
}

// bobPlan is the plan bob-1 accepts builds with.
var bobPlan = []protocol.BuildStep{{ID: "badge", Label: "Check the badge"}, {ID: "render", Label: "Describe the minion"}, {ID: "upload", Label: "Upload"}}

// accept is a factory's yes to a build or a cancel.
func accept(c call) protocol.ReplyEnvelope {
	req := protocol.Envelope{Type: c.op, Version: protocol.EnvelopeVersionV1}
	var payload any = struct{}{}
	switch p := c.payload.(type) {
	case protocol.BuildRequest:
		payload = protocol.BuildReply{BuildID: p.BuildID, Accepted: true, Steps: bobPlan}
	case protocol.BuildCancelRequest:
		payload = protocol.BuildCancelReply{BuildID: p.BuildID, Cancelled: true}
	}
	rep, _ := protocol.NewReply(req, protocol.Source{Service: "factory"}, payload)
	return rep
}

func refuse(c call, code, msg string) protocol.ReplyEnvelope {
	return protocol.NewErrorReply(protocol.Envelope{Type: c.op, Version: protocol.EnvelopeVersionV1}, protocol.Source{Service: "factory"}, code, msg)
}

type fakeStore struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func (f *fakeStore) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objects[key] = b
	return nil
}

func (f *fakeStore) Get(_ context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.objects[key]
	if !ok {
		return nil, blob.ObjectInfo{}, minio.ErrorResponse{Code: "NoSuchKey", StatusCode: 404}
	}
	return io.NopCloser(bytes.NewReader(b)), blob.ObjectInfo{ContentLength: int64(len(b))}, nil
}

func (f *fakeStore) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	return nil
}

func (f *fakeStore) has(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.objects[key]
	return ok
}

// testLinks signs the builds tests' links.
var testLinks = func() *Links {
	l, err := NewLinks("builds test secret")
	if err != nil {
		panic(err)
	}
	return l
}()

// setBuild changes a stored build, as another core's write would.
func (f *fakeBuilds) setBuild(id uuid.UUID, change func(b *models.Build)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f.rows[id])
}

func (f *fakeBuilds) AddLog(_ context.Context, id uuid.UUID, instance string, bytes int64) (int64, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.rows[id]
	if !ok || b.State != models.BuildStateBuilding || b.Instance != instance {
		return 0, false, nil
	}
	b.LogStreamed, b.LogBytes = true, b.LogBytes+bytes
	return b.LogBytes, true, nil
}

func (f *fakeBuilds) TrimmedLog(_ context.Context, id uuid.UUID, bytes, lines int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.rows[id]; ok {
		b.LogBytes, b.LogTrimmed = b.LogBytes-bytes, b.LogTrimmed+lines
	}
	return nil
}

// fakeLogs keeps builds' live log chunks in order of arrival.
type fakeLogs struct {
	mu     sync.Mutex
	chunks []models.BuildLogChunk
}

func (f *fakeLogs) Append(_ context.Context, c *models.BuildLogChunk) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.chunks {
		if o.BuildID == c.BuildID && o.Seq == c.Seq {
			return false, nil
		}
	}
	f.chunks = append(f.chunks, *c)
	return true, nil
}

func (f *fakeLogs) of(id uuid.UUID) []models.BuildLogChunk {
	var out []models.BuildLogChunk
	for _, c := range f.chunks {
		if c.BuildID == id {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b models.BuildLogChunk) int { return int(a.Seq - b.Seq) })
	return out
}

func (f *fakeLogs) Page(_ context.Context, id uuid.UUID, after, limit int64) ([]models.BuildLogChunk, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.BuildLogChunk
	for _, c := range f.of(id) {
		if c.Seq > after && int64(len(out)) < limit {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeLogs) TrimStart(_ context.Context, id uuid.UUID, bytes int64) (int64, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var b, l int64
	drop := map[int64]bool{}
	for _, c := range f.of(id) {
		if b >= bytes {
			break
		}
		b, l = b+c.Bytes, l+int64(len(c.Lines))
		drop[c.Seq] = true
	}
	f.chunks = slices.DeleteFunc(f.chunks, func(c models.BuildLogChunk) bool { return c.BuildID == id && drop[c.Seq] })
	return b, l, nil
}

func (f *fakeLogs) DeleteByBuildID(_ context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks = slices.DeleteFunc(f.chunks, func(c models.BuildLogChunk) bool { return c.BuildID == id })
	return nil
}

func (f *fakeLogs) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks = slices.DeleteFunc(f.chunks, func(c models.BuildLogChunk) bool { return c.OperationID == op })
	return nil
}

func (*fakeBuilds) CountByCredentialIDs(context.Context, []uuid.UUID) (map[uuid.UUID]int64, error) {
	return map[uuid.UUID]int64{}, nil
}
