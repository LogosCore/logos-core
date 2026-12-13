package scheduledtasks

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
)

type fakeTasks struct {
	rows []models.MinionTask
	err  error
	at   time.Time
}

func (f *fakeTasks) ScheduledDue(_ context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	f.at = now
	if f.err != nil {
		return nil, f.err
	}
	var out []models.MinionTask
	for _, t := range f.rows {
		if t.State == models.MinionTaskScheduled && !t.ScheduledAt.After(now) && len(out) < limit {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTasks) ApprovalsExpired(_ context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	var out []models.MinionTask
	for _, t := range f.rows {
		if t.State == models.MinionTaskAwaitingApproval && !t.ApprovalUntil.After(now) && len(out) < limit {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTasks) StopsDue(_ context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	var out []models.MinionTask
	for _, t := range f.rows {
		if !t.Finished() && t.StopAt != nil && !t.StopAt.After(now) && !t.StopFired && t.CancelRequestedAt == nil && len(out) < limit {
			out = append(out, t)
		}
	}
	return out, nil
}

type fakeStarter struct {
	started []uuid.UUID
	expired []uuid.UUID
	stopped []uuid.UUID
	fail    uuid.UUID
}

func (f *fakeStarter) StopScheduled(_ context.Context, t *models.MinionTask) error {
	f.stopped = append(f.stopped, t.TaskID)
	return nil
}

func (f *fakeStarter) ExpireApproval(_ context.Context, t *models.MinionTask) error {
	f.expired = append(f.expired, t.TaskID)
	return nil
}

func (f *fakeStarter) StartScheduled(_ context.Context, t *models.MinionTask) error {
	if t.TaskID == f.fail {
		return errors.New("gone")
	}
	f.started = append(f.started, t.TaskID)
	return nil
}

// A look takes on the tasks whose time came, each once a look, and goes on
// past one that fails; with nothing to take them on, it looks at none.
func TestLook(t *testing.T) {
	now := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { x := now.Add(d); return &x }
	due, later, failing := uuid.New(), uuid.New(), uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{
		{TaskID: due, State: models.MinionTaskScheduled, ScheduledAt: at(-time.Second)},
		{TaskID: failing, State: models.MinionTaskScheduled, ScheduledAt: at(0)},
		{TaskID: later, State: models.MinionTaskScheduled, ScheduledAt: at(time.Minute)},
	}}
	s := New(tasks, zap.NewNop())
	s.now = func() time.Time { return now }
	s.Look(context.Background())
	if !tasks.at.IsZero() {
		t.Fatal("looked with nothing to take the tasks on")
	}
	starter := &fakeStarter{fail: failing}
	s.WithStarter(starter).Look(context.Background())
	if !slices.Equal(starter.started, []uuid.UUID{due}) || !tasks.at.Equal(now) {
		t.Fatalf("started %v at %v", starter.started, tasks.at)
	}
	tasks.err = errors.New("down")
	s.Look(context.Background())
	if len(starter.started) != 1 {
		t.Fatalf("started %v with the store down", starter.started)
	}
}

// A look cancels the tasks whose wait for approval is over, and no other.
func TestLookExpiresApprovals(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { x := now.Add(d); return &x }
	over, waiting := uuid.New(), uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{
		{TaskID: over, State: models.MinionTaskAwaitingApproval, ApprovalUntil: at(-time.Second)},
		{TaskID: waiting, State: models.MinionTaskAwaitingApproval, ApprovalUntil: at(time.Minute)},
	}}
	starter := &fakeStarter{}
	s := New(tasks, zap.NewNop()).WithStarter(starter)
	s.now = func() time.Time { return now }
	s.Look(context.Background())
	if !slices.Equal(starter.expired, []uuid.UUID{over}) || len(starter.started) != 0 {
		t.Fatalf("expired %v started %v", starter.expired, starter.started)
	}
}

// Start looks at once and once a Tick; Stop ends it.
func TestStartStop(t *testing.T) {
	now := time.Now().UTC()
	id := uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{{TaskID: id, State: models.MinionTaskScheduled, ScheduledAt: &now}}}
	starter := &fakeStarter{}
	s := New(tasks, zap.NewNop()).WithStarter(starter)
	s.Start()
	s.Stop()
	if len(starter.started) == 0 || starter.started[0] != id {
		t.Fatalf("started %v", starter.started)
	}
	s.Stop() // a second Stop is none
}

func TestLookStopsDue(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { x := now.Add(d); return &x }
	due, fired, later, done := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{
		{TaskID: due, State: models.MinionTaskRunning, StopAt: at(-time.Second)},
		{TaskID: fired, State: models.MinionTaskComposing, StopAt: at(-time.Second), StopFired: true},
		{TaskID: later, State: models.MinionTaskRunning, StopAt: at(time.Minute)},
		{TaskID: done, State: models.MinionTaskDone, StopAt: at(-time.Second)},
	}}
	starter := &fakeStarter{}
	s := New(tasks, zap.NewNop()).WithStarter(starter)
	s.now = func() time.Time { return now }
	s.Look(context.Background())
	if !slices.Equal(starter.stopped, []uuid.UUID{due}) {
		t.Fatalf("stopped = %v, want [%s]", starter.stopped, due)
	}
}
