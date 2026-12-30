package resolver

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

type captureBus struct {
	eventbus.IEventBus
	mu     sync.Mutex
	events []eventbus.Event
}

func (b *captureBus) Publish(e eventbus.Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, e)
}

func (b *captureBus) count(topic eventbus.Topic) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, e := range b.events {
		if e.Topic == topic {
			n++
		}
	}
	return n
}

type redactionTaskRepo struct {
	repository.IMinionTaskRepository
	tasks map[uuid.UUID]models.MinionTask
	parts map[uuid.UUID][]models.MinionTaskPart
}

func (r *redactionTaskRepo) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := t
	return &cp, nil
}

func (r *redactionTaskRepo) Parts(_ context.Context, id uuid.UUID) ([]models.MinionTaskPart, error) {
	return append([]models.MinionTaskPart(nil), r.parts[id]...), nil
}

func (r *redactionTaskRepo) OutParts(_ context.Context, id uuid.UUID) ([]models.MinionTaskPart, error) {
	return append([]models.MinionTaskPart(nil), r.parts[id]...), nil
}

func (r *redactionTaskRepo) DeleteResult(_ context.Context, id, by uuid.UUID, reason string, at time.Time) (*models.MinionTask, error) {
	t, ok := r.tasks[id]
	if !ok || !t.Finished() || t.ResultDeletedAt != nil {
		return nil, repository.ErrNotFound
	}
	t.Rev++
	t.ResultDeletedAt = &at
	t.ResultDeletedBy = &by
	t.ResultDeletedReason = reason
	t.Parts = 0
	t.OutSize = 0
	t.OutTruncated = false
	t.DataSize = 0
	t.DataTruncated = false
	t.DataParts = 0
	t.DataProblem = ""
	t.Recordings = 0
	t.LatestData = nil
	t.LatestDataSeq = nil
	t.Events = nil
	t.ResultOf = nil
	r.tasks[id] = t
	delete(r.parts, id)
	cp := t
	return &cp, nil
}

type redactionSessionRepo struct {
	repository.IMinionSessionRepository
	sessions map[uuid.UUID]models.MinionSession
}

func (r *redactionSessionRepo) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := s
	return &cp, nil
}

type redactionTaskEventRepo struct {
	repository.IMinionTaskEventRepository
	deleted []uuid.UUID
}

func (r *redactionTaskEventRepo) DeleteByTaskID(_ context.Context, id uuid.UUID) (int64, error) {
	r.deleted = append(r.deleted, id)
	return 3, nil
}

type redactionFiles struct {
	TaskFiles
	purged []uuid.UUID
	files  []uuid.UUID
}

func (f *redactionFiles) PurgeTaskFiles(_ context.Context, taskID uuid.UUID) ([]uuid.UUID, error) {
	f.purged = append(f.purged, taskID)
	return f.files, nil
}

type redactionRecordings struct {
	TaskRecordings
	recs    []models.Recording
	deleted []uuid.UUID
}

func (r *redactionRecordings) List(_ context.Context, taskID uuid.UUID, _, _ int64) ([]models.Recording, error) {
	var out []models.Recording
	for _, rec := range r.recs {
		if rec.TaskID == taskID {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (r *redactionRecordings) Delete(_ context.Context, id uuid.UUID) (*models.Recording, error) {
	for i, rec := range r.recs {
		if rec.RecordingID == id {
			if rec.State == models.RecordingStateRecording {
				return &rec, recordings.ErrRecording
			}
			r.recs = append(r.recs[:i], r.recs[i+1:]...)
			r.deleted = append(r.deleted, id)
			return &rec, nil
		}
	}
	return nil, repository.ErrNotFound
}

type redactionFB struct {
	TaskFileBrowser
	removedFiles []uuid.UUID
	lastPath     string
	lastReason   string
	lastBy       uuid.UUID
}

func (f *redactionFB) RemoveDownloadedFiles(_ context.Context, _ uuid.UUID, ids []uuid.UUID) error {
	f.removedFiles = append(f.removedFiles, ids...)
	return nil
}

func (f *redactionFB) DeleteTree(_ context.Context, _ uuid.UUID, baseMachine, rawPath string, by uuid.UUID, reason string, _ time.Time) (string, string, int64, int, error) {
	if !strings.HasPrefix(rawPath, "/") && !strings.HasPrefix(rawPath, `\\`) && !(len(rawPath) >= 3 && rawPath[1] == ':') {
		return "", "", 0, 0, filebrowser.ErrInvalidPath
	}
	f.lastPath = rawPath
	f.lastReason = reason
	f.lastBy = by
	return baseMachine, rawPath, 14, 2, nil
}

type redactionRB struct {
	TaskRegBrowser
	resolvedCalls int
	deletedScope  string
	deletedPath   string
}

func (r *redactionRB) ResolveHKCUScope(_ context.Context, _ uuid.UUID, _, _ string) (string, error) {
	r.resolvedCalls++
	return "user:alice", nil
}

func (r *redactionRB) DeleteTree(_ context.Context, _ uuid.UUID, _, requestedScope, rawPath string) (string, string, int64, int64, error) {
	norm, _, err := protocol.NormalizeRegPath(rawPath)
	if err != nil {
		return "", "", 0, 0, err
	}
	r.deletedScope = requestedScope
	r.deletedPath = norm
	return requestedScope, norm, 5, 9, nil
}

func TestDeleteMinionTaskResult_AuthAndRedaction(t *testing.T) {
	viewerID := uuid.New()
	operatorID := uuid.New()
	opAdminID := uuid.New()
	appAdminID := uuid.New()

	op := models.Operation{
		OperationID: uuid.New(),
		Members: []models.OperationMember{
			{UserID: viewerID, Role: models.OperationRoleViewer},
			{UserID: operatorID, Role: models.OperationRoleOperator},
			{UserID: opAdminID, Role: models.OperationRoleAdmin},
		},
	}
	sess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op.OperationID,
		Number:      3,
		Hello:       models.MinionHello{MachineID: "win:abc", Host: "DC01"},
	}
	doneAt := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	doneSeq := uint64(0)
	endedTask := models.MinionTask{
		Rev:         2,
		TaskID:      uuid.New(),
		OperationID: op.OperationID,
		SessionID:   sess.SessionID,
		Command:     "download",
		IssuedBy:    operatorID,
		State:       models.MinionTaskDone,
		QueuedAt:    doneAt.Add(-time.Minute),
		DoneAt:      &doneAt,
		DoneSeq:     &doneSeq,
		Parts:       1,
		OutSize:     12,
		DataSize:    20,
		DataParts:   1,
		Recordings:  1,
	}
	runningTask := models.MinionTask{
		Rev:         1,
		TaskID:      uuid.New(),
		OperationID: op.OperationID,
		SessionID:   sess.SessionID,
		Command:     "shell",
		IssuedBy:    operatorID,
		State:       models.MinionTaskRunning,
		QueuedAt:    doneAt,
	}
	publicTask := models.MinionTask{
		Rev:         1,
		TaskID:      uuid.New(),
		OperationID: models.PublicOperationID,
		SessionID:   sess.SessionID,
		Command:     "whoami",
		IssuedBy:    operatorID,
		State:       models.MinionTaskDone,
		QueuedAt:    doneAt,
		DoneAt:      &doneAt,
	}

	taskRepo := &redactionTaskRepo{
		tasks: map[uuid.UUID]models.MinionTask{
			endedTask.TaskID:   endedTask,
			runningTask.TaskID: runningTask,
			publicTask.TaskID:  publicTask,
		},
		parts: map[uuid.UUID][]models.MinionTaskPart{
			endedTask.TaskID: {{TaskID: endedTask.TaskID, Seq: 0, Out: []byte("secret output")}},
		},
	}
	fileID := uuid.New()
	files := &redactionFiles{files: []uuid.UUID{fileID}}
	recID := uuid.New()
	recs := &redactionRecordings{recs: []models.Recording{{RecordingID: recID, TaskID: endedTask.TaskID, State: models.RecordingStateSaved}}}
	fb := &redactionFB{}
	evRepo := &redactionTaskEventRepo{}
	bus := &captureBus{}

	r := &minionTaskResolver{
		tasks:         taskRepo,
		sessions:      &redactionSessionRepo{sessions: map[uuid.UUID]models.MinionSession{sess.SessionID: sess}},
		operationRepo: &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) { return op, nil }},
		users: &mockUserRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.User, error) {
			if id == opAdminID {
				return models.User{UserID: opAdminID, Username: "alice-admin"}, nil
			}
			if id == appAdminID {
				return models.User{UserID: appAdminID, Username: "root"}, nil
			}
			return models.User{}, repository.ErrNotFound
		}},
		files:       files,
		recordings:  recs,
		fileBrowser: fb,
		taskEvents:  evRepo,
		bus:         bus,
	}

	asUser := func(id uuid.UUID, roles ...string) context.Context {
		if len(roles) == 0 {
			roles = []string{"user"}
		}
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: id.String(), Roles: roles})
	}
	asAgent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID: opAdminID.String(),
		Roles:  []string{"user"},
		Agent:  &gqlctx.AgentInfo{AgentKeyID: uuid.NewString(), Name: "Agent", MaxRole: models.OperationRoleAdmin, AllowWrites: true, AllowCommands: true},
	})
	asFactory := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID:      opAdminID.String(),
		FactoryTask: &gqlctx.FactoryTaskInfo{TaskID: uuid.New(), OperationID: op.OperationID},
	})

	// Unauthorized callers: viewer, operator, agent key (even admin-capped), factory token.
	for name, ctx := range map[string]context.Context{
		"viewer":   asUser(viewerID),
		"operator": asUser(operatorID),
		"agent":    asAgent,
		"factory":  asFactory,
	} {
		if _, err := r.DeleteMinionTaskResult(ctx, endedTask.TaskID.String(), "cleanup"); err == nil {
			t.Fatalf("%s unexpectedly allowed to delete task result", name)
		}
	}

	// Required reason validation.
	if _, err := r.DeleteMinionTaskResult(asUser(opAdminID), endedTask.TaskID.String(), "   "); err == nil {
		t.Fatalf("expected empty reason to be rejected")
	}
	if _, err := r.DeleteMinionTaskResult(asUser(opAdminID), endedTask.TaskID.String(), strings.Repeat("x", 501)); err == nil {
		t.Fatalf("expected overlong reason to be rejected")
	}

	// Running task cannot have its result deleted.
	if _, err := r.DeleteMinionTaskResult(asUser(opAdminID), runningTask.TaskID.String(), "stop leak"); err == nil {
		t.Fatalf("expected running task result deletion to be rejected")
	}

	// Operation admin succeeds on ended task.
	res, err := r.DeleteMinionTaskResult(asUser(opAdminID), endedTask.TaskID.String(), "  captured out-of-scope credentials  ")
	if err != nil {
		t.Fatalf("DeleteMinionTaskResult(opAdmin): %v", err)
	}
	if res.ResultDeletedAt == nil || res.ResultDeletedBy == nil || *res.ResultDeletedBy != opAdminID.String() {
		t.Fatalf("missing resultDeleted metadata: %+v", res)
	}
	if res.ResultDeletedByName == nil || *res.ResultDeletedByName != "alice-admin" {
		t.Fatalf("expected resultDeletedByName=alice-admin, got %v", res.ResultDeletedByName)
	}
	if res.ResultDeletedReason == nil || *res.ResultDeletedReason != "captured out-of-scope credentials" {
		t.Fatalf("unexpected resultDeletedReason: %v", res.ResultDeletedReason)
	}
	if res.OutputSize != 0 || res.DataSize != 0 || res.Parts != 0 || res.MissingParts != 0 || res.Recordings != 0 {
		t.Fatalf("expected output/data/parts/missing/recordings reset to 0, got %+v", res)
	}
	if len(evRepo.deleted) != 1 || evRepo.deleted[0] != endedTask.TaskID {
		t.Fatalf("expected task events deleted, got %v", evRepo.deleted)
	}
	if len(files.purged) != 1 || len(fb.removedFiles) != 1 || fb.removedFiles[0] != fileID {
		t.Fatalf("expected task files purged and unlinked from fs_entries: purged=%v removed=%v", files.purged, fb.removedFiles)
	}
	if len(recs.deleted) != 1 || recs.deleted[0] != recID {
		t.Fatalf("expected task recording deleted: %v", recs.deleted)
	}
	if out, err := r.Output(asUser(viewerID), endedTask.TaskID.String()); err != nil || len(out) != 0 {
		t.Fatalf("expected empty output after deletion, got %q err=%v", out, err)
	}
	if data, err := r.Data(asUser(viewerID), endedTask.TaskID.String()); err != nil || data != nil {
		t.Fatalf("expected nil data after deletion, got %v err=%v", data, err)
	}
	if bus.count(eventbus.TopicMinionTaskResultDeleted) != 1 || bus.count(eventbus.TopicMinionTaskChanged) != 1 {
		t.Fatalf("expected audit + live task events published, got %+v", bus.events)
	}

	// Deleting again fails instead of overwriting original audit attribution.
	if _, err := r.DeleteMinionTaskResult(asUser(appAdminID, "admin"), endedTask.TaskID.String(), "second try"); err == nil {
		t.Fatalf("expected second deletion of already-deleted task result to fail")
	}

	// Public operation: regular user/opAdmin rejected, Logos app admin allowed.
	if _, err := r.DeleteMinionTaskResult(asUser(opAdminID), publicTask.TaskID.String(), "public cleanup"); err == nil {
		t.Fatalf("expected non-app-admin rejected on Public operation")
	}
	if _, err := r.DeleteMinionTaskResult(asUser(appAdminID, "admin"), publicTask.TaskID.String(), "public cleanup"); err != nil {
		t.Fatalf("expected Logos app admin allowed on Public operation: %v", err)
	}
}

func TestDeleteSnapshotTrees_FileAndRegistry(t *testing.T) {
	operatorID := uuid.New()
	opAdminID := uuid.New()
	appAdminID := uuid.New()

	op := models.Operation{
		OperationID: uuid.New(),
		Members: []models.OperationMember{
			{UserID: operatorID, Role: models.OperationRoleOperator},
			{UserID: opAdminID, Role: models.OperationRoleAdmin},
		},
	}
	sess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op.OperationID,
		Number:      5,
		Hello:       models.MinionHello{MachineID: "win:xyz", Host: "FILESRV", OS: "windows", User: "alice"},
	}
	fb := &redactionFB{}
	rb := &redactionRB{}
	bus := &captureBus{}

	r := &minionTaskResolver{
		sessions:      &redactionSessionRepo{sessions: map[uuid.UUID]models.MinionSession{sess.SessionID: sess}},
		operationRepo: &mockOpRepo{findByIDFn: func(_ context.Context, _ uuid.UUID) (models.Operation, error) { return op, nil }},
		fileBrowser:   fb,
		regBrowser:    rb,
		bus:           bus,
	}

	asOperator := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operatorID.String(), Roles: []string{"user"}})
	asOpAdmin := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: opAdminID.String(), Roles: []string{"user"}})
	asAppAdmin := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: appAdminID.String(), Roles: []string{"admin"}})

	// Operator forbidden for both snapshot tree deletions.
	if _, err := r.DeleteFileBrowserTree(asOperator, sess.SessionID.String(), `C:\Secrets`, "cleanup"); err == nil {
		t.Fatalf("operator unexpectedly allowed to delete FS snapshot tree")
	}
	if _, err := r.DeleteRegistryBrowserTree(asOperator, sess.SessionID.String(), `HKLM\SAM`, nil, "cleanup"); err == nil {
		t.Fatalf("operator unexpectedly allowed to delete Registry snapshot tree")
	}

	// Reason required & path validated.
	if _, err := r.DeleteFileBrowserTree(asOpAdmin, sess.SessionID.String(), `C:\Secrets`, ""); err == nil {
		t.Fatalf("expected empty reason rejected for FS tree deletion")
	}
	if _, err := r.DeleteFileBrowserTree(asOpAdmin, sess.SessionID.String(), `relative\path`, "bad walk"); err == nil {
		t.Fatalf("expected relative path rejected for FS tree deletion")
	}

	// FS snapshot tree deletion by operation admin.
	fsRes, err := r.DeleteFileBrowserTree(asOpAdmin, sess.SessionID.String(), `C:\Secrets`, "out of scope folder")
	if err != nil {
		t.Fatalf("DeleteFileBrowserTree: %v", err)
	}
	if fsRes.DeletedEntries != 14 || fsRes.DeletedFiles != 2 || fb.lastBy != opAdminID || fb.lastReason != "out of scope folder" {
		t.Fatalf("unexpected FS delete result: %+v fb=%+v", fsRes, fb)
	}
	if bus.count(eventbus.TopicFileBrowserTreeDeleted) != 1 {
		t.Fatalf("expected TopicFileBrowserTreeDeleted published")
	}

	// Registry snapshot tree deletion on HKLM must NOT call ResolveHKCUScope.
	regRes, err := r.DeleteRegistryBrowserTree(asAppAdmin, sess.SessionID.String(), `HKEY_LOCAL_MACHINE\SAM\SAM`, nil, "sensitive hive")
	if err != nil {
		t.Fatalf("DeleteRegistryBrowserTree(HKLM): %v", err)
	}
	if regRes.DeletedKeys != 5 || regRes.DeletedValues != 9 || rb.resolvedCalls != 0 || rb.deletedPath != `HKLM\SAM\SAM` {
		t.Fatalf("unexpected HKLM delete result: res=%+v rb=%+v", regRes, rb)
	}

	// Registry snapshot tree deletion on HKCU without explicit scope resolves scope.
	if _, err := r.DeleteRegistryBrowserTree(asOpAdmin, sess.SessionID.String(), `HKCU\Software\Corp`, nil, "wrong user"); err != nil {
		t.Fatalf("DeleteRegistryBrowserTree(HKCU): %v", err)
	}
	if rb.resolvedCalls != 1 || rb.deletedScope != "user:alice" {
		t.Fatalf("expected HKCU scope resolved once, got calls=%d scope=%q", rb.resolvedCalls, rb.deletedScope)
	}
	if bus.count(eventbus.TopicRegBrowserTreeDeleted) != 2 {
		t.Fatalf("expected 2 TopicRegBrowserTreeDeleted events, got %d", bus.count(eventbus.TopicRegBrowserTreeDeleted))
	}
}
