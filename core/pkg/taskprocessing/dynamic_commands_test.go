package taskprocessing

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newDynamicCommandsFixture(
	t *testing.T,
	connMaxMessage int,
	rpcFn func(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error),
) (*Service, *fakeTasks, *fakeNudger, *fakeFiles, *models.MinionSession) {
	t.Helper()
	opID := uuid.New()
	buildID := uuid.New()
	sessID := uuid.New()
	userID := uuid.New()

	sc := &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			SchemaVersion: protocol.BuildSchemaV3,
			Version:       1,
			DynamicCommands: &protocol.BuildDynamicCommands{
				Add:           true,
				Remove:        true,
				RemovePrepare: true,
			},
			Targets: []protocol.BuildTarget{{ID: "linux", Label: "Linux", Platforms: []string{"linux/amd64"}}},
			Commands: []protocol.BuildCommand{
				{ID: "sleep", Op: 1, Required: true},
				{ID: "shell", Op: 11},
			},
		},
	}
	build := &models.Build{
		BuildID:       buildID,
		OperationID:   opID,
		ModuleName:    "bob",
		Target:        "linux",
		Platform:      "linux/amd64",
		Instance:      "bob-1",
		SchemaVersion: 1,
		CommandLoader: true,
		Commands:      []string{"sleep"},
	}
	now := time.Now().UTC()
	sess := &models.MinionSession{
		SessionID:      sessID,
		OperationID:    opID,
		BuildID:        buildID,
		ModuleName:     "bob",
		Target:         "linux",
		Platform:       "linux/amd64",
		SchemaVersion:  1,
		CommandLoader:  true,
		BuildCopied:    true,
		Commands:       []string{"sleep"},
		ConnMaxMessage: connMaxMessage,
		Number:         7,
		LastSeenAt:     &now,
		Hello:          models.MinionHello{OS: "linux", Arch: "amd64"},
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
	).WithQueuer(queuer).WithNudger(nudger)

	return svc, tasks, nudger, files, sess
}

func TestPrepareCommandsInlinePayload(t *testing.T) {
	var gotReq protocol.PrepareCommandsRequest
	blob := []byte("wasm-command-module-shell")
	svc, tasks, nudger, _, sess := newDynamicCommandsFixture(t, 0, func(_ context.Context, queue, opType string, payload any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		require.Equal(t, "logos.module.bob-1.rpc", queue)
		require.Equal(t, protocol.TypeFactoryCommandsPrepare, opType)
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotReq))

		reply, err := json.Marshal(protocol.PrepareCommandsReply{Payload: blob})
		require.NoError(t, err)
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	taskID := uuid.New()
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     protocol.CommandLoad,
		Args:        models.JSONMap{"commands": []string{"shell"}},
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
		CommandCtl: &models.MinionCommandCtl{
			Action:   protocol.CommandActionAdd,
			Commands: []string{"shell"},
			Ops:      []int{11},
			Prepare:  true,
		},
	})

	svc.step(context.Background(), taskID)

	require.Equal(t, protocol.PrepareActionAdd, gotReq.Action)
	require.Equal(t, []string{"shell"}, gotReq.Commands)
	require.Equal(t, []int{11}, gotReq.Ops)
	require.Equal(t, []string{"sleep"}, gotReq.CurrentCommands)
	require.Equal(t, []int{1}, gotReq.CurrentOps)
	require.Contains(t, gotReq.UploadURL, "/api/factory/tasks/"+taskID.String()+"/payload")

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskQueued, after.State)
	require.Equal(t, blob, after.CommandCtl.Payload)
	require.Nil(t, after.Upload)
	require.Equal(t, []uuid.UUID{sess.SessionID}, nudger.nudged)
}

func TestPrepareCommandsSmallConnectionSpillsInlineToUpload(t *testing.T) {
	blob := bytes.Repeat([]byte{0x42}, 2048)
	sum := sha256.Sum256(blob)
	svc, tasks, _, files, sess := newDynamicCommandsFixture(t, 1024, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		reply, err := json.Marshal(protocol.PrepareCommandsReply{Payload: blob})
		require.NoError(t, err)
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	taskID := uuid.New()
	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     protocol.CommandLoad,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
		CommandCtl: &models.MinionCommandCtl{
			Action:   protocol.CommandActionAdd,
			Commands: []string{"shell"},
			Ops:      []int{11},
			Prepare:  true,
		},
	})

	svc.step(context.Background(), taskID)

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskQueued, after.State)
	require.Empty(t, after.CommandCtl.Payload)
	require.NotNil(t, after.Upload)
	require.Equal(t, int64(len(blob)), after.Upload.Size)
	require.Equal(t, sum[:], after.Upload.SHA256)
	require.Equal(t, blob, files.bodies[after.Upload.FileID])
	require.Contains(t, files.files, after.Upload.FileID)
}

func TestPrepareCommandsUploadedPayloadAndValidationFailure(t *testing.T) {
	uploaded := bytes.Repeat([]byte{0x7f}, 20*1024)
	sum := sha256.Sum256(uploaded)
	fileID := uuid.New()

	svc, tasks, _, files, sess := newDynamicCommandsFixture(t, 0, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		reply, err := json.Marshal(protocol.PrepareCommandsReply{PayloadUploaded: true})
		require.NoError(t, err)
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: reply}, nil
	})

	taskID := uuid.New()
	files.files[fileID] = &models.MinionFile{
		FileID:      fileID,
		Kind:        models.MinionFileKindTask,
		OperationID: sess.OperationID,
		ForTask:     taskID,
		Name:        "command-payload.bin",
		Total:       int64(len(uploaded)),
		Received:    int64(len(uploaded)),
		SHA256:      sum[:],
		State:       models.MinionFileComplete,
	}
	files.bodies[fileID] = uploaded

	tasks.put(&models.MinionTask{
		TaskID:      taskID,
		OperationID: sess.OperationID,
		SessionID:   sess.SessionID,
		Command:     protocol.CommandLoad,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
		CommandCtl: &models.MinionCommandCtl{
			Action:         protocol.CommandActionAdd,
			Commands:       []string{"shell"},
			Ops:            []int{11},
			Prepare:        true,
			UploadedFileID: &fileID,
		},
	})

	svc.step(context.Background(), taskID)

	after := tasks.get(taskID)
	require.Equal(t, models.MinionTaskQueued, after.State)
	require.Empty(t, after.CommandCtl.Payload)
	require.Nil(t, after.CommandCtl.UploadedFileID)
	require.NotNil(t, after.Upload)
	require.Equal(t, fileID, after.Upload.FileID)
	require.Equal(t, int64(len(uploaded)), after.Upload.Size)
	require.Equal(t, sum[:], after.Upload.SHA256)

	// Factory validation error fails the command_ctl task cleanly.
	svcFail, tasksFail, _, _, sessFail := newDynamicCommandsFixture(t, 0, func(_ context.Context, _, _ string, _ any, _ time.Duration) (protocol.ReplyEnvelope, error) {
		return protocol.ReplyEnvelope{
			Status: protocol.StatusError,
			Error:  &protocol.EnvelopeError{Code: protocol.CodeValidationFailed, Message: "unsupported ABI on minion"},
		}, nil
	})
	failID := uuid.New()
	tasksFail.put(&models.MinionTask{
		TaskID:      failID,
		OperationID: sessFail.OperationID,
		SessionID:   sessFail.SessionID,
		Command:     protocol.CommandLoad,
		State:       models.MinionTaskPreprocessing,
		Processing:  &models.MinionTaskProcessing{Preprocess: true},
		CommandCtl: &models.MinionCommandCtl{
			Action:   protocol.CommandActionAdd,
			Commands: []string{"shell"},
			Ops:      []int{11},
			Prepare:  true,
		},
	})
	svcFail.step(context.Background(), failID)
	failed := tasksFail.get(failID)
	require.Equal(t, models.MinionTaskFailed, failed.State)
	require.Contains(t, failed.Err, "unsupported ABI on minion")
}
