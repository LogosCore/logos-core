package resolver

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/miniontunnels"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// StartScheduled as the repository does it: a SCHEDULED task on in state,
// its time dropped when drop; IsNotFound for one not SCHEDULED.
func (f *compositeTasks) StartScheduled(_ context.Context, id uuid.UUID, state string, drop bool) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok || t.State != models.MinionTaskScheduled {
		return nil, repository.ErrNotFound
	}
	t.State = state
	if drop {
		t.ScheduledAt = nil
	}
	c := *t
	return &c, nil
}

// RequestCancel as the repository does it for a task nothing of which went
// out: cancelled now.
func (f *compositeTasks) RequestCancel(ctx context.Context, id uuid.UUID, at time.Time) (*models.MinionTask, error) {
	return f.RequestCancelWhy(ctx, id, at, "")
}

func (f *compositeTasks) RequestCancelWhy(_ context.Context, id uuid.UUID, at time.Time, reason string) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok || (t.State != models.MinionTaskScheduled && t.State != models.MinionTaskQueued) {
		return nil, repository.ErrNotFound
	}
	t.State, t.DoneAt, t.CancelRequestedAt, t.CancelReason = models.MinionTaskCancelled, &at, &at, reason
	c := *t
	return &c, nil
}

// CountOpenSubtasks: a composite task's model counts them; these have none.
func (f *compositeTasks) CountOpenSubtasks(context.Context, uuid.UUID) (int, error) { return 0, nil }

func (f *compositeTasks) ClaimScheduledStop(_ context.Context, id uuid.UUID, _ time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok || t.StopFired || t.StopAt == nil || t.Finished() {
		return nil, repository.ErrNotFound
	}
	t.StopFired = true
	c := *t
	return &c, nil
}

func (f *compositeTasks) SetStopSchedule(_ context.Context, id uuid.UUID, stopAt *time.Time, runForMs int64) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok || t.Finished() {
		return nil, repository.ErrNotFound
	}
	t.StopAt = stopAt
	t.RunForMs = runForMs
	t.StopFired = false
	c := *t
	return &c, nil
}

func (f *compositeTasks) StampCancelReason(_ context.Context, id uuid.UUID, reason string) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	t.CancelReason = reason
	c := *t
	return &c, nil
}

func (f *compositeTasks) SetArg(_ context.Context, id uuid.UUID, key string, value any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok {
		return repository.ErrNotFound
	}
	if t.Args == nil {
		t.Args = map[string]any{}
	}
	t.Args[key] = value
	return nil
}

func (f *compositeTasks) FailScheduled(_ context.Context, id uuid.UUID, why string, at time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.rows[id]
	if !ok || t.State != models.MinionTaskQueued {
		return nil, repository.ErrNotFound
	}
	t.State, t.Err, t.DoneAt = models.MinionTaskFailed, why, &at
	c := *t
	return &c, nil
}

// fakeComposites records the composite tasks started.
type fakeComposites struct{ started []uuid.UUID }

func (f *fakeComposites) Started(t *models.MinionTask) { f.started = append(f.started, t.TaskID) }

func (f *fakeComposites) StopTask(_ context.Context, t *models.MinionTask) (*models.MinionTask, error) {
	return t, nil
}

// A task queued with a time waits SCHEDULED, nothing of it started: a
// minion's, a composite's (its factory's code not called) and a factory
// command's (offered to none). At its time each goes on in the state it
// would have been queued in, and then starts (docs: Tasks and Results,
// Scheduled tasks).
func TestScheduledTasks(t *testing.T) {
	g, runner := newFactoryRig(t)
	composites := &fakeComposites{}
	g.r.composites = composites
	ctx, session := factoryAdminCtx(), g.session.SessionID.String()
	at := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	when := at.Format(time.RFC3339)

	queued := map[string]*models.MinionTask{}
	for command, args := range map[string]map[string]any{
		"ls":      {"path": "/tmp"},
		"bundle":  {"path": "/x"},
		"whois":   {"address": "203.0.113.7"},
		"archive": {"path": "/x"},
	} {
		m, err := g.r.QueueMinionTask(ctx, session, command, args, &when, nil, nil, nil)
		if err != nil {
			t.Fatalf("%s: %v", command, err)
		}
		task := g.tasks.rows[uuid.MustParse(m.ID)]
		if task.State != models.MinionTaskScheduled || task.ScheduledAt == nil || !task.ScheduledAt.Equal(at) ||
			m.ScheduledAt == nil || *m.ScheduledAt != when {
			t.Fatalf("%s: %s at %v (%v)", command, task.State, task.ScheduledAt, m.ScheduledAt)
		}
		queued[command] = task
	}
	if len(composites.started) != 0 || len(runner.queued) != 0 {
		t.Fatalf("started before their time: composites %v, factory %v", composites.started, runner.queued)
	}

	for command, want := range map[string]string{
		"ls": models.MinionTaskQueued, "bundle": models.MinionTaskComposing, "whois": models.MinionTaskFactory,
	} {
		if err := g.r.StartScheduled(context.Background(), queued[command]); err != nil {
			t.Fatal(err)
		}
		task := g.tasks.rows[queued[command].TaskID]
		if task.State != want || task.ScheduledAt == nil {
			t.Errorf("%s at its time: %s, at %v", command, task.State, task.ScheduledAt)
		}
	}
	if !slices.Equal(composites.started, []uuid.UUID{queued["bundle"].TaskID}) ||
		!slices.Equal(runner.queued, []uuid.UUID{queued["whois"].TaskID}) {
		t.Fatalf("started: composites %v, factory %v", composites.started, runner.queued)
	}
	// Taken on once: a second look leaves it alone.
	if err := g.r.StartScheduled(context.Background(), queued["bundle"]); err != nil || len(composites.started) != 1 {
		t.Fatalf("again: %v, %v", err, composites.started)
	}

	// Run now drops its time; one gone on is not scheduled.
	m, err := g.r.RunMinionTaskNow(ctx, queued["archive"].TaskID.String())
	if err != nil || m.State != models.MinionTaskComposing || m.ScheduledAt != nil {
		t.Fatalf("run now: %+v %v", m, err)
	}
	if _, err := g.r.RunMinionTaskNow(ctx, queued["ls"].TaskID.String()); err == nil || !strings.Contains(err.Error(), "not scheduled") {
		t.Fatalf("run now, gone on: %v", err)
	}
}

// Stop cancels a scheduled task at once, whatever its command.
func TestStopScheduledTask(t *testing.T) {
	g, runner := newFactoryRig(t)
	when := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	m, err := g.r.QueueMinionTask(factoryAdminCtx(), g.session.SessionID.String(), "whois", map[string]any{"address": "x"}, &when, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m, err = g.r.CancelMinionTask(factoryAdminCtx(), m.ID); err != nil || m.State != models.MinionTaskCancelled {
		t.Fatalf("stopped: %+v %v", m, err)
	}
	if len(runner.queued) != 0 {
		t.Fatalf("offered: %v", runner.queued)
	}
}

// A time is a date and time after now; core's own commands take none.
func TestScheduleRefused(t *testing.T) {
	g, _ := newFactoryRig(t)
	ctx, session := factoryAdminCtx(), g.session.SessionID.String()
	past := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	later := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	for _, c := range []struct {
		command, at, want string
	}{
		{"ls", past, "has passed"},
		{"ls", "tomorrow at ten", "RFC 3339"},
		{"help", later, "core runs help itself, at once"},
	} {
		if _, err := g.r.QueueMinionTask(ctx, session, c.command, map[string]any{}, &c.at, nil, nil, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s at %q: %v, want %q", c.command, c.at, err, c.want)
		}
	}
	blank := " "
	m, err := g.r.QueueMinionTask(ctx, session, "ls", map[string]any{"path": "/"}, &blank, nil, nil, nil)
	if err != nil || m.State != models.MinionTaskQueued || m.ScheduledAt != nil {
		t.Fatalf("a blank time is none: %+v %v", m, err)
	}
}

func TestScheduledStopValidationAndEdit(t *testing.T) {
	g, _ := newFactoryRig(t)
	ctx, session := factoryAdminCtx(), g.session.SessionID.String()
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	stopAfter := start.Add(30 * time.Minute).Format(time.RFC3339)
	stopBefore := start.Add(-10 * time.Minute).Format(time.RFC3339)
	past := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	startStr := start.Format(time.RFC3339)
	runFor := "30m"
	zero := "0s"
	bad := "forever"

	for _, c := range []struct {
		cmd            string
		at, stop, rfor *string
		want           string
	}{
		{"ls", nil, &stopAfter, &runFor, "give stopAt or runFor, not both"},
		{"ls", nil, &past, nil, "has passed"},
		{"ls", &startStr, &stopBefore, nil, "after the scheduled start"},
		{"ls", nil, nil, &zero, "from 1s to 8760h"},
		{"ls", nil, nil, &bad, "duration"},
		{"help", nil, &stopAfter, nil, "core runs help itself"},
		{"help", nil, nil, &runFor, "core runs help itself"},
	} {
		if _, err := g.r.QueueMinionTask(ctx, session, c.cmd, map[string]any{"path": "/"}, c.at, c.stop, c.rfor, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s at=%v stop=%v runFor=%v: got %v, want %q", c.cmd, c.at, c.stop, c.rfor, err, c.want)
		}
	}

	m, err := g.r.QueueMinionTask(ctx, session, "ls", map[string]any{"path": "/"}, &startStr, nil, &runFor, nil)
	if err != nil || m.RunFor == nil || *m.RunFor != "30m0s" {
		t.Fatalf("queue with runFor: %+v %v", m, err)
	}

	// Edit to stopAt, then clear both.
	m, err = g.r.SetMinionTaskStop(ctx, m.ID, &stopAfter, nil)
	if err != nil || m.StopAt == nil || *m.StopAt != stopAfter || m.RunFor != nil {
		t.Fatalf("set stopAt: %+v %v", m, err)
	}
	m, err = g.r.SetMinionTaskStop(ctx, m.ID, nil, nil)
	if err != nil || m.StopAt != nil || m.RunFor != nil {
		t.Fatalf("clear stop: %+v %v", m, err)
	}

	// StopScheduled claims and cancels once with CancelReasonScheduledStop.
	m, err = g.r.SetMinionTaskStop(ctx, m.ID, &stopAfter, nil)
	if err != nil {
		t.Fatal(err)
	}
	task := g.tasks.rows[uuid.MustParse(m.ID)]
	if err := g.r.StopScheduled(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if task.State != models.MinionTaskCancelled || task.CancelReason != models.CancelReasonScheduledStop {
		t.Fatalf("after StopScheduled: state=%s reason=%q", task.State, task.CancelReason)
	}
	if err := g.r.StopScheduled(context.Background(), task); err != nil {
		t.Fatalf("second StopScheduled should be a no-op: %v", err)
	}
}

func TestScheduledTunnel(t *testing.T) {
	g := newCompositeRig(t, "socks")
	sc := compositeSchema()
	sc.Commands = append(sc.Commands, protocol.BuildCommand{
		ID:     "socks",
		Label:  "SOCKS",
		Action: protocol.ActionTunnel,
		Opens:  []string{protocol.OpenTCP},
	})
	g.r.schemas = compositeSchemas{sc: sc}
	g.r.operationRepo = factoryOps{op: models.Operation{OperationID: g.session.OperationID}}
	tunnels := &fakeTaskTunnels{}
	g.r.tunnels = tunnels

	ctx, session := factoryAdminCtx(), g.session.SessionID.String()
	when := time.Now().UTC().Add(time.Hour).Truncate(time.Second).Format(time.RFC3339)

	m, err := g.r.QueueMinionTask(ctx, session, "socks", map[string]any{}, &when, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m.State != models.MinionTaskScheduled || len(tunnels.opened) != 0 {
		t.Fatalf("expected SCHEDULED with no open port yet: state=%s opened=%d", m.State, len(tunnels.opened))
	}

	task := g.tasks.rows[uuid.MustParse(m.ID)]
	if err := g.r.StartScheduled(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if task.State != models.MinionTaskQueued || len(tunnels.opened) != 1 || task.Args[protocol.ParamPort] != 41000 {
		t.Fatalf("after StartScheduled: state=%s opened=%d args=%v", task.State, len(tunnels.opened), task.Args)
	}

	// If opening fails at start time, the task ends FAILED.
	m2, err := g.r.QueueMinionTask(ctx, session, "socks", map[string]any{}, &when, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	tunnels.err = miniontunnels.ErrNoPort
	task2 := g.tasks.rows[uuid.MustParse(m2.ID)]
	if err := g.r.StartScheduled(context.Background(), task2); err == nil {
		t.Fatal("expected StartScheduled error when ErrNoPort")
	}
	if task2.State != models.MinionTaskFailed || !strings.Contains(task2.Err, miniontunnels.ErrNoPort.Error()) {
		t.Fatalf("expected FAILED with ErrNoPort: state=%s err=%q", task2.State, task2.Err)
	}
}
