package resolver

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// oneTask is the task repository with one task.
type oneTask struct {
	repository.IMinionTaskRepository
	task models.MinionTask
}

func (o oneTask) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	if id != o.task.TaskID {
		return nil, repository.ErrNotFound
	}
	t := o.task
	return &t, nil
}

// oneSession is the session repository with one session.
type oneSession struct {
	repository.IMinionSessionRepository
	session models.MinionSession
}

func (o oneSession) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	if id != o.session.SessionID {
		return nil, repository.ErrNotFound
	}
	s := o.session
	return &s, nil
}

// fakeRecordings are a task's recordings, in memory.
type fakeRecordings struct {
	recs    map[uuid.UUID]models.Recording
	deleted []uuid.UUID
}

func (f *fakeRecordings) ListInOperation(context.Context, repository.RecordingQuery, int64) ([]models.Recording, error) {
	return nil, nil
}

func (f *fakeRecordings) CountInOperation(context.Context, repository.RecordingQuery) (int64, error) {
	return 0, nil
}

func (f *fakeRecordings) Count(_ context.Context, taskID uuid.UUID) (int64, error) {
	var n int64
	for _, r := range f.recs {
		if r.TaskID == taskID {
			n++
		}
	}
	return n, nil
}

func (f *fakeRecordings) List(_ context.Context, taskID uuid.UUID, before, limit int64) ([]models.Recording, error) {
	var out []models.Recording
	for _, r := range f.recs {
		if r.TaskID == taskID && (before == 0 || r.Number < before) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number > out[j].Number })
	return out[:min(int64(len(out)), limit)], nil
}

func (f *fakeRecordings) Recording(_ context.Context, id uuid.UUID) (*models.Recording, error) {
	r, ok := f.recs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &r, nil
}

func (f *fakeRecordings) Delete(_ context.Context, id uuid.UUID) (*models.Recording, error) {
	r := f.recs[id]
	if r.State == models.RecordingStateRecording {
		return &r, recordings.ErrRecording
	}
	delete(f.recs, id)
	f.deleted = append(f.deleted, id)
	return &r, nil
}

// A desktop task's recordings, a page at a time, the latest first, for a
// viewer; deleted by an operator alone, and one recording not at all.
func TestRecordings(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}
	session := models.MinionSession{SessionID: uuid.New(), OperationID: op.OperationID}
	task := models.MinionTask{TaskID: uuid.New(), SessionID: session.SessionID, OperationID: op.OperationID}
	recs := &fakeRecordings{recs: map[uuid.UUID]models.Recording{}}
	ids := make([]uuid.UUID, 4)
	started := time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC)
	for n := 1; n <= 3; n++ {
		id := uuid.New()
		ids[n] = id
		rec := models.Recording{RecordingID: id, TaskID: task.TaskID, SessionID: session.SessionID, OperationID: op.OperationID, Machine: "linux-machine-id:machine-a",
			Number: int64(n), Front: "rdp", Username: "ann", State: models.RecordingStateSaved, StartedAt: started, Size: 100,
			End: models.RecordingEndClosed, Settings: models.JSONMap{"quality": "best"}}
		if n == 3 {
			rec.State, rec.End = models.RecordingStateRecording, ""
		}
		recs.recs[id] = rec
	}
	r := &minionTaskResolver{tasks: oneTask{task: task}, sessions: oneSession{session: session},
		operationRepo: &mockOpRepo{findByIDFn: func(context.Context, uuid.UUID) (models.Operation, error) { return op, nil }},
		recordings:    recs}
	as := func(user uuid.UUID) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
	}

	two := 2
	page, err := r.Recordings(as(viewer), task.TaskID.String(), &two, nil)
	if err != nil || len(page.Nodes) != 2 || page.Nodes[0].Number != 3 || page.Nodes[1].Number != 2 ||
		page.PageInfo.StartCursor == nil || *page.PageInfo.StartCursor != "2" {
		t.Fatalf("first page %+v %v", page, err)
	}
	if got := page.Nodes[1]; got.Path != "/recordings/"+ids[2].String() || got.End == nil || *got.End != "closed" ||
		got.StartedAt != "2026-11-15T09:00:00Z" || got.Machine == nil || *got.Machine != "linux-machine-id:machine-a" || got.Settings.(map[string]any)["quality"] != "best" || page.Nodes[0].End != nil {
		t.Errorf("recording %+v", got)
	}
	page, err = r.Recordings(as(viewer), task.TaskID.String(), &two, page.PageInfo.StartCursor)
	if err != nil || len(page.Nodes) != 1 || page.Nodes[0].Number != 1 || page.PageInfo.StartCursor != nil {
		t.Fatalf("last page %+v %v", page, err)
	}
	bad := "x"
	if _, err := r.Recordings(as(viewer), task.TaskID.String(), nil, &bad); err == nil {
		t.Error("a bad cursor")
	}
	if _, err := r.Recordings(as(uuid.New()), task.TaskID.String(), nil, nil); err == nil {
		t.Error("listed for one not in the operation")
	}

	if _, err := r.DeleteRecording(as(viewer), ids[1].String()); err == nil {
		t.Error("a viewer deleted one")
	}
	if _, err := r.DeleteRecording(as(operator), ids[3].String()); err == nil || !strings.Contains(err.Error(), "still recording") {
		t.Errorf("deleted one recording: %v", err)
	}
	if ok, err := r.DeleteRecording(as(operator), ids[1].String()); !ok || err != nil || len(recs.deleted) != 1 || recs.deleted[0] != ids[1] {
		t.Errorf("delete: %v %v %v", ok, err, recs.deleted)
	}
	if _, err := r.DeleteRecording(as(operator), ids[1].String()); err == nil {
		t.Error("deleted twice")
	}
}

// A recording as GraphQL: its format (a desktop's from before formats,
// guac), who (a desktop's from before clients, web: <user>), a raw
// terminal's with no user, and its stream.
func TestRecordingModel(t *testing.T) {
	ann := uuid.New()
	old := recordingModel(&models.Recording{RecordingID: uuid.New(), Front: "rdp", UserID: ann, Username: "ann"})
	if old.Format != models.RecordingFormatGuac || old.Client != "web: ann" || old.UserID == nil || *old.UserID != ann.String() {
		t.Errorf("a desktop's from before: %+v", old)
	}
	raw := recordingModel(&models.Recording{RecordingID: uuid.New(), Front: "terminal", Format: models.RecordingFormatAsciicast,
		Client: "10.0.0.5:41022", Stream: 4, Width: 80, Height: 24, Keys: true})
	if raw.Format != models.RecordingFormatAsciicast || raw.Client != "10.0.0.5:41022" || raw.UserID != nil || raw.Username != "" ||
		raw.Stream != 4 || raw.Width != 80 || raw.Height != 24 {
		t.Errorf("a raw terminal's: %+v", raw)
	}
}
