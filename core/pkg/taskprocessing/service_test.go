package taskprocessing

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// --- Fakes ---

type fakeTasks struct {
	mu      sync.Mutex
	tasks   map[uuid.UUID]*models.MinionTask
	parts   map[uuid.UUID][]models.MinionTaskPart
	applied map[uuid.UUID]repository.PostprocessApply
}

func newFakeTasks() *fakeTasks {
	return &fakeTasks{
		tasks:   map[uuid.UUID]*models.MinionTask{},
		parts:   map[uuid.UUID][]models.MinionTaskPart{},
		applied: map[uuid.UUID]repository.PostprocessApply{},
	}
}

func (f *fakeTasks) put(t *models.MinionTask) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *t
	if t.Processing != nil {
		p := *t.Processing
		cp.Processing = &p
	}
	f.tasks[t.TaskID] = &cp
}

func (f *fakeTasks) get(id uuid.UUID) *models.MinionTask {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[id]
	if t == nil {
		return nil
	}
	cp := *t
	if t.Processing != nil {
		p := *t.Processing
		cp.Processing = &p
	}
	return &cp
}

func (f *fakeTasks) FindByTaskID(_ context.Context, taskID uuid.UUID) (*models.MinionTask, error) {
	if t := f.get(taskID); t != nil {
		return t, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeTasks) Parts(_ context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]models.MinionTaskPart(nil), f.parts[taskID]...), nil
}

func (f *fakeTasks) OutParts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error) {
	return f.Parts(ctx, taskID)
}

func (f *fakeTasks) ProcessDue(_ context.Context, now time.Time, limit int64) ([]uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []uuid.UUID
	for id, t := range f.tasks {
		if !t.ProcessingHook() || t.Processing == nil {
			continue
		}
		if t.Processing.WakeAt != nil && t.Processing.WakeAt.After(now) {
			continue
		}
		out = append(out, id)
		if int64(len(out)) >= limit {
			break
		}
	}
	return out, nil
}

func (f *fakeTasks) ClaimProcess(_ context.Context, taskID uuid.UUID, by string, now, until time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || !t.ProcessingHook() || t.Processing == nil {
		return nil, repository.ErrNotFound
	}
	if t.Processing.WakeAt != nil && t.Processing.WakeAt.After(now) {
		return nil, repository.ErrNotFound
	}
	t.Processing.LeaseBy = by
	t.Processing.LeaseUntil = &until
	cp := *t
	p := *t.Processing
	cp.Processing = &p
	return &cp, nil
}

func (f *fakeTasks) ReleaseProcess(_ context.Context, taskID uuid.UUID, by string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t := f.tasks[taskID]; t != nil && t.Processing != nil && t.Processing.LeaseBy == by {
		t.Processing.LeaseBy = ""
		t.Processing.LeaseUntil = nil
	}
	return nil
}

func (f *fakeTasks) UpdateProcess(_ context.Context, taskID uuid.UUID, set map[string]any, unset []string) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || !t.ProcessingHook() || t.Processing == nil {
		return nil, repository.ErrNotFound
	}
	for k, v := range set {
		switch k {
		case "silent_since":
			switch tv := v.(type) {
			case time.Time:
				t.Processing.SilentSince = &tv
			case *time.Time:
				t.Processing.SilentSince = tv
			}
		case "wake_at":
			switch tv := v.(type) {
			case time.Time:
				t.Processing.WakeAt = &tv
			case *time.Time:
				t.Processing.WakeAt = tv
			}
		case "call_at":
			switch tv := v.(type) {
			case time.Time:
				t.Processing.CallAt = &tv
			case *time.Time:
				t.Processing.CallAt = tv
			}
		case "call_deadline":
			switch tv := v.(type) {
			case time.Time:
				t.Processing.CallDeadline = &tv
			case *time.Time:
				t.Processing.CallDeadline = tv
			}
		}
	}
	for _, k := range unset {
		switch k {
		case "silent_since":
			t.Processing.SilentSince = nil
		case "wake_at":
			t.Processing.WakeAt = nil
		case "call_at":
			t.Processing.CallAt = nil
		case "call_deadline":
			t.Processing.CallDeadline = nil
		}
	}
	t.Processing.LeaseBy = ""
	t.Processing.LeaseUntil = nil
	cp := *t
	p := *t.Processing
	cp.Processing = &p
	return &cp, nil
}

func (f *fakeTasks) FinishPreprocess(_ context.Context, taskID uuid.UUID, op int, wireArgs []byte, upload *models.MinionTaskUpload,
	credentialIDs []uuid.UUID, savedWireArgs models.JSONMap, ctxBytes []byte, _ time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || t.State != models.MinionTaskPreprocessing {
		return nil, repository.ErrNotFound
	}
	t.State = models.MinionTaskQueued
	t.Op = op
	t.WireArgs = wireArgs
	t.Upload = upload
	t.CredentialIDs = credentialIDs
	if t.Processing != nil {
		t.Processing.WireArgs = savedWireArgs
		t.Processing.Ctx = ctxBytes
		t.Processing.LeaseBy = ""
		t.Processing.LeaseUntil = nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTasks) SetCommandCtlUploadedFile(_ context.Context, taskID, fileID uuid.UUID) (*uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || t.CommandCtl == nil || t.State != models.MinionTaskPreprocessing {
		return nil, repository.ErrNotFound
	}
	var prev *uuid.UUID
	if t.CommandCtl.UploadedFileID != nil && *t.CommandCtl.UploadedFileID != fileID {
		id := *t.CommandCtl.UploadedFileID
		prev = &id
	}
	id := fileID
	t.CommandCtl.UploadedFileID = &id
	return prev, nil
}

func (f *fakeTasks) FinishCommandCtlPrepare(_ context.Context, taskID uuid.UUID, payload []byte, upload *models.MinionTaskUpload) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || t.CommandCtl == nil || t.State != models.MinionTaskPreprocessing {
		return nil, repository.ErrNotFound
	}
	t.State = models.MinionTaskQueued
	t.CommandCtl.Payload = append([]byte(nil), payload...)
	t.CommandCtl.UploadedFileID = nil
	t.Upload = upload
	if t.Processing != nil {
		t.Processing.LeaseBy = ""
		t.Processing.LeaseUntil = nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTasks) FinishPostprocess(_ context.Context, taskID uuid.UUID, apply repository.PostprocessApply) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || t.State != models.MinionTaskPostprocessing {
		return nil, repository.ErrNotFound
	}
	f.applied[taskID] = apply
	if apply.OK {
		t.State = models.MinionTaskDone
	} else {
		t.State = models.MinionTaskFailed
	}
	ok := apply.OK
	t.OK = &ok
	t.Err = apply.Err
	t.Exit = apply.Exit
	at := apply.At
	t.DoneAt = &at
	if t.Processing != nil {
		t.Processing.LeaseBy = ""
		t.Processing.LeaseUntil = nil
	}
	cp := *t
	return &cp, nil
}

func (f *fakeTasks) EndProcess(_ context.Context, taskID uuid.UUID, state string, ok *bool, errMsg string, now time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tasks[taskID]
	if t == nil || !t.ProcessingHook() {
		return nil, repository.ErrNotFound
	}
	t.State = state
	t.OK = ok
	t.Err = errMsg
	t.DoneAt = &now
	if t.Processing != nil {
		t.Processing.LeaseBy = ""
		t.Processing.LeaseUntil = nil
	}
	cp := *t
	return &cp, nil
}

type fakeSessions struct{ s *models.MinionSession }

func (f fakeSessions) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	if f.s != nil && f.s.SessionID == id {
		return f.s, nil
	}
	return nil, repository.ErrNotFound
}

type fakeBuilds struct{ b *models.Build }

func (f fakeBuilds) FindByBuildID(_ context.Context, id uuid.UUID) (*models.Build, error) {
	if f.b != nil && f.b.BuildID == id {
		return f.b, nil
	}
	return nil, repository.ErrNotFound
}

type fakeSchemas struct{ sc *models.ModuleBuildSchema }

func (f fakeSchemas) SessionSchemaOf(_ context.Context, _ *models.Build) (*models.ModuleBuildSchema, error) {
	return f.sc, nil
}

type fakeModules struct{ mods []models.Module }

func (f fakeModules) ListActive(_ context.Context) ([]models.Module, error) {
	return f.mods, nil
}

type fakeUsers struct{ u models.User }

func (f fakeUsers) FindByIDs(_ context.Context, _ []uuid.UUID) ([]models.User, error) {
	return []models.User{f.u}, nil
}

type fakeCreds struct {
	resolved map[string]protocol.Credential
}

func (f fakeCreds) Resolve(_ context.Context, _ uuid.UUID, _ []uuid.UUID) (map[string]protocol.Credential, map[string]int64, error) {
	return f.resolved, nil, nil
}

type fakeLinks struct{}

func (fakeLinks) Sign(path string, _ time.Time) string {
	return "http://core.local" + path + "?sig=test"
}

type fakeFiles struct {
	mu      sync.Mutex
	files   map[uuid.UUID]*models.MinionFile
	bodies  map[uuid.UUID][]byte
	adopted []uuid.UUID
}

func (f *fakeFiles) File(_ context.Context, _ uuid.UUID) (*models.MinionFile, error) { return nil, nil }
func (f *fakeFiles) FileByID(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if mf := f.files[id]; mf != nil {
		return mf, nil
	}
	return nil, repository.ErrNotFound
}
func (f *fakeFiles) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.MinionFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	mf := f.files[id]
	if mf == nil {
		return nil, nil, repository.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(f.bodies[id])), mf, nil
}
func (f *fakeFiles) DropTaskFile(_ context.Context, _ uuid.UUID) error    { return nil }
func (f *fakeFiles) ReleaseTaskFile(_ context.Context, _ uuid.UUID) error { return nil }
func (f *fakeFiles) PutFactoryFileSized(_ context.Context, op, forTask, by uuid.UUID, name string, body io.Reader, size int64) (*models.MinionFile, error) {
	data, err := io.ReadAll(io.LimitReader(body, size))
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.files == nil {
		f.files = map[uuid.UUID]*models.MinionFile{}
	}
	if f.bodies == nil {
		f.bodies = map[uuid.UUID][]byte{}
	}
	id := uuid.New()
	sum := sha256.Sum256(data)
	mf := &models.MinionFile{
		FileID:      id,
		Kind:        models.MinionFileKindTask,
		OperationID: op,
		ForTask:     forTask,
		UploadedBy:  by,
		Name:        name,
		Total:       int64(len(data)),
		Received:    int64(len(data)),
		SHA256:      sum[:],
		State:       models.MinionFileComplete,
	}
	f.files[id] = mf
	f.bodies[id] = data
	return mf, nil
}
func (f *fakeFiles) AdoptFactoryFiles(_ context.Context, _ *models.MinionTask, ids []uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.adopted = append(f.adopted, ids...)
	return nil
}

type fakeRPC struct {
	fn func(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error)
}

func (f fakeRPC) Call(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error) {
	return f.fn(ctx, queue, opType, payload, timeout)
}

type fakeQueuer struct {
	tasks *fakeTasks
	mu    sync.Mutex
	args  map[string]any
	ctx   []byte
	err   error
}

func (q *fakeQueuer) DispatchPreprocessed(ctx context.Context, t *models.MinionTask, wireArgs map[string]any, ctxBytes []byte) (*models.MinionTask, error) {
	q.mu.Lock()
	q.args = wireArgs
	q.ctx = append([]byte(nil), ctxBytes...)
	err := q.err
	q.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return q.tasks.FinishPreprocess(ctx, t.TaskID, 7, []byte{0xa0}, nil, nil, wireArgs, ctxBytes, time.Now().UTC())
}

type fakeNudger struct {
	mu     sync.Mutex
	nudged []uuid.UUID
}

func (n *fakeNudger) Nudge(session uuid.UUID, _ bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.nudged = append(n.nudged, session)
}

type fakeFileBrowser struct {
	mu    sync.Mutex
	ended []uuid.UUID
}

func (fb *fakeFileBrowser) TaskEnded(_ context.Context, task *models.MinionTask) {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	fb.ended = append(fb.ended, task.TaskID)
}

func (fb *fakeFileBrowser) getEnded() []uuid.UUID {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	return append([]uuid.UUID(nil), fb.ended...)
}

func newTestFixture(t *testing.T, cmd protocol.BuildCommand, rpcFn func(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error)) (*Service, *fakeTasks, *fakeQueuer, *fakeNudger, *fakeFileBrowser, *fakeFiles, *models.MinionSession, *models.Build) {
	t.Helper()
	opID := uuid.New()
	buildID := uuid.New()
	sessID := uuid.New()
	userID := uuid.New()

	build := &models.Build{
		BuildID:     buildID,
		OperationID: opID,
		ModuleName:  "bob",
		Target:      "linux",
		Platform:    "linux/amd64",
		Instance:    "bob-1",
		Commands:    []string{cmd.ID},
	}
	now := time.Now().UTC()
	sess := &models.MinionSession{
		SessionID:   sessID,
		OperationID: opID,
		BuildID:     buildID,
		ModuleName:  "bob",
		Number:      42,
		LastSeenAt:  &now,
		Hello:       models.MinionHello{OS: "linux", Arch: "amd64"},
	}
	sc := &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			SchemaVersion: protocol.BuildSchemaV3,
			Version:       1,
			Targets:       []protocol.BuildTarget{{ID: "linux", Label: "Linux"}},
			Commands:      []protocol.BuildCommand{cmd},
		},
	}
	mod := models.Module{
		Name:     "bob",
		Instance: "bob-1",
		Type:     protocol.ServiceFactory,
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.module.bob-1.rpc",
		Build:    sc,
	}

	tasks := newFakeTasks()
	queuer := &fakeQueuer{tasks: tasks}
	nudger := &fakeNudger{}
	fb := &fakeFileBrowser{}
	files := &fakeFiles{files: map[uuid.UUID]*models.MinionFile{}, bodies: map[uuid.UUID][]byte{}}

	user := models.User{UserID: userID, Username: "alice"}

	svc := New(
		Config{CallTimeout: 2 * time.Second, Tick: time.Hour, Workers: 1, Retry: 5 * time.Millisecond},
		tasks,
		fakeSessions{s: sess},
		fakeBuilds{b: build},
		fakeSchemas{sc: sc},
		fakeModules{mods: []models.Module{mod}},
		fakeUsers{u: user},
		fakeCreds{},
		fakeRPC{fn: rpcFn},
		fakeLinks{},
		files,
		nil,
		zap.NewNop(),
	).WithQueuer(queuer).WithNudger(nudger).WithFileBrowser(fb)

	return svc, tasks, queuer, nudger, fb, files, sess, build
}

func TestPreprocessSuccessAndHandoff(t *testing.T) {
	cmd := protocol.BuildCommand{
		ID:          "exec_script",
		Op:          7,
		Preprocess:  true,
		Postprocess: true,
		Params: []protocol.FieldSpec{
			{Key: "source", Type: protocol.FieldString, Required: true},
			{Key: "script", Type: protocol.FieldFile},
		},
		WireParams: []protocol.FieldSpec{
			{Key: "blob", Type: protocol.FieldString, Num: 1, Required: true},
		},
	}

	var gotReq protocol.PreprocessRequest
	var decidingDuringCall bool
	var svc *Service
	var sess *models.MinionSession
	var tasks *fakeTasks
	var queuer *fakeQueuer
	var nudger *fakeNudger
	var files *fakeFiles
	svc, tasks, queuer, nudger, _, files, sess, _ = newTestFixture(t, cmd, func(_ context.Context, queue, opType string, payload any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		decidingDuringCall = svc.Deciding(sess.SessionID)
		require.Equal(t, "logos.module.bob-1.rpc", queue)
		require.Equal(t, protocol.TypeFactoryPreprocess, opType)
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotReq))

		reply, err := json.Marshal(protocol.PreprocessReply{
			Args: map[string]any{"blob": "AQID"},
			Ctx:  []byte("compiled-v1"),
		})
		require.NoError(t, err)
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	inputFileID := uuid.New()
	files.files[inputFileID] = &models.MinionFile{
		FileID:      inputFileID,
		OperationID: sess.OperationID,
		Name:        "payload.py",
		Total:       12,
		SHA256:      bytes.Repeat([]byte{0xab}, 32),
		ContentType: "text/plain",
		State:       models.MinionFileComplete,
	}

	taskID := uuid.New()
	task := &models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		Args:        models.JSONMap{"source": "print(1)", "script": inputFileID.String()},
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true, Postprocess: true, Files: []uuid.UUID{inputFileID}},
	}
	tasks.put(task)

	svc.step(context.Background(), taskID)

	require.True(t, decidingDuringCall)
	require.Equal(t, taskID.String(), gotReq.TaskID)
	require.Equal(t, "exec_script", gotReq.Command)
	require.Equal(t, "print(1)", gotReq.Args["source"])
	require.Len(t, gotReq.Files, 1)
	gotFile, ok := gotReq.Files[inputFileID.String()]
	require.True(t, ok)
	require.Equal(t, inputFileID.String(), gotFile.ID)
	require.Contains(t, gotFile.URL, inputFileID.String())

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskQueued, after.State)
	require.Equal(t, []byte("compiled-v1"), queuer.ctx)
	require.Equal(t, map[string]any{"blob": "AQID"}, queuer.args)
	require.Len(t, nudger.nudged, 1)
	require.Equal(t, sess.SessionID, nudger.nudged[0])
	require.False(t, svc.Deciding(sess.SessionID))
}

func TestPreprocessErrorFailsTask(t *testing.T) {
	cmd := protocol.BuildCommand{ID: "exec_script", Op: 7, Preprocess: true}
	svc, tasks, _, _, _, _, sess, _ := newTestFixture(t, cmd, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		return protocol.ReplyEnvelope{Status: protocol.StatusError, Error: &protocol.EnvelopeError{Code: "PREPROCESS_FAILED", Message: "syntax error at line 3"}}, nil
	})

	taskID := uuid.New()
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
	})

	svc.step(context.Background(), taskID)

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskFailed, after.State)
	require.NotNil(t, after.OK)
	require.False(t, *after.OK)
	require.Equal(t, "preprocess failed: syntax error at line 3", after.Err)
}

func TestPreprocessBusyRetriesThenSucceeds(t *testing.T) {
	cmd := protocol.BuildCommand{ID: "exec_script", Op: 7, Preprocess: true}
	attempts := 0
	svc, tasks, _, _, _, _, sess, _ := newTestFixture(t, cmd, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		attempts++
		if attempts == 1 {
			return protocol.ReplyEnvelope{Status: protocol.StatusError, Error: &protocol.EnvelopeError{Code: protocol.CodeBusy, Message: "overloaded"}}, nil
		}
		reply, _ := json.Marshal(protocol.PreprocessReply{Args: map[string]any{}})
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	now := time.Now().UTC()
	svc.now = func() time.Time { return now }

	taskID := uuid.New()
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
	})

	svc.step(context.Background(), taskID)
	mid := tasks.get(taskID)
	require.Equal(t, models.MinionTaskPreprocessing, mid.State)
	require.NotNil(t, mid.Processing.SilentSince)
	require.NotNil(t, mid.Processing.WakeAt)

	now = now.Add(time.Minute)
	svc.step(context.Background(), taskID)
	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskQueued, after.State)
	require.Equal(t, 2, attempts)
}

func TestPostprocessSuccess(t *testing.T) {
	cmd := protocol.BuildCommand{ID: "dump", Op: 8, Postprocess: true}
	var gotReq protocol.PostprocessRequest
	svc, tasks, _, _, fb, _, sess, _ := newTestFixture(t, cmd, func(_ context.Context, _, opType string, payload any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		require.Equal(t, protocol.TypeFactoryPostprocess, opType)
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotReq))

		reply, err := json.Marshal(protocol.PostprocessReply{
			OK:   true,
			Out:  []byte("3 entries decoded"),
			Data: json.RawMessage(`{"count":3}`),
		})
		require.NoError(t, err)
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	taskID := uuid.New()
	ok := true
	exit := int64(0)
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		State:       models.MinionTaskPostprocessing,
		Processing: &models.MinionTaskProcessing{
			Postprocess: true,
			Ctx:         []byte("session-key-1"),
			MinionOK:    &ok,
			MinionExit:  &exit,
		},
	})
	tasks.parts[taskID] = []models.MinionTaskPart{{TaskID: taskID, Seq: 1, Out: []byte("raw-binary-blob")}}

	svc.step(context.Background(), taskID)

	require.Equal(t, []byte("session-key-1"), gotReq.Ctx)
	require.True(t, gotReq.Result.OK)
	require.Equal(t, []byte("raw-binary-blob"), gotReq.Result.Out)

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskDone, after.State)
	require.NotNil(t, after.OK)
	require.True(t, *after.OK)

	applied := tasks.applied[taskID]
	require.True(t, applied.ReplaceOut)
	require.Equal(t, []byte("3 entries decoded"), applied.Out)
	require.True(t, applied.ReplaceData)
	require.NotEmpty(t, applied.Data)
	require.Eventually(t, func() bool {
		return len(fb.getEnded()) == 1 && fb.getEnded()[0] == taskID
	}, time.Second, 5*time.Millisecond)
}

func TestPostprocessErrorFailsTask(t *testing.T) {
	cmd := protocol.BuildCommand{ID: "dump", Op: 8, Postprocess: true}
	svc, tasks, _, _, _, _, sess, _ := newTestFixture(t, cmd, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		reply, _ := json.Marshal(protocol.PostprocessReply{OK: false, Err: "corrupt header"})
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	taskID := uuid.New()
	ok := true
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		State:       models.MinionTaskPostprocessing,
		Processing:  &models.MinionTaskProcessing{Postprocess: true, MinionOK: &ok},
	})

	svc.step(context.Background(), taskID)

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskFailed, after.State)
	require.Equal(t, "corrupt header", after.Err)
}

func TestStopTaskCancels(t *testing.T) {
	cmd := protocol.BuildCommand{ID: "exec_script", Op: 7, Preprocess: true}
	svc, tasks, _, _, _, _, sess, _ := newTestFixture(t, cmd, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		return protocol.ReplyEnvelope{}, errors.New("should not be called")
	})

	taskID := uuid.New()
	task := &models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     cmd.ID,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
	}
	tasks.put(task)

	stopped, err := svc.StopTask(context.Background(), task)
	require.NoError(t, err)
	require.Equal(t, models.MinionTaskCancelled, stopped.State)
}
