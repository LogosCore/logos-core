package resolver

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

// heldTasks keeps tasks as the repository's approval methods would.
type heldTasks struct {
	repository.IMinionTaskRepository
	byID map[uuid.UUID]*models.MinionTask
}

func (h *heldTasks) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	t, ok := h.byID[id]
	if !ok {
		return nil, mongo.ErrNoDocuments
	}
	c := *t
	return &c, nil
}

func (h *heldTasks) DaysBySession(_ context.Context, sessionID uuid.UUID, f repository.MinionTaskFilter, tz string) ([]string, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, t := range h.byID {
		if t.SessionID != sessionID || (f.Important && t.ImportantAt == nil) {
			continue
		}
		seen[t.QueuedAt.In(loc).Format("2006-01-02")] = struct{}{}
	}
	days := make([]string, 0, len(seen))
	for d := range seen {
		days = append(days, d)
	}
	slices.Sort(days)
	return days, nil
}

func (h *heldTasks) Approve(_ context.Context, id uuid.UUID, state string, drop bool, by uuid.UUID, at time.Time) (*models.MinionTask, error) {
	t, ok := h.byID[id]
	if !ok || t.State != models.MinionTaskAwaitingApproval {
		return nil, mongo.ErrNoDocuments
	}
	t.State, t.DecidedBy, t.DecidedAt = state, &by, &at
	if drop {
		t.ScheduledAt = nil
	}
	c := *t
	return &c, nil
}

func (h *heldTasks) Reject(_ context.Context, id uuid.UUID, by *uuid.UUID, at time.Time, why string, comment *models.MinionTaskComment) (*models.MinionTask, error) {
	t, ok := h.byID[id]
	if !ok || t.State != models.MinionTaskAwaitingApproval {
		return nil, mongo.ErrNoDocuments
	}
	t.State, t.DecidedBy, t.DecidedAt, t.CancelReason, t.DoneAt = models.MinionTaskCancelled, by, &at, why, &at
	if comment != nil {
		t.Comments = append(t.Comments, *comment)
	}
	c := *t
	return &c, nil
}

func (h *heldTasks) AddComment(_ context.Context, id uuid.UUID, comment models.MinionTaskComment) (*models.MinionTask, error) {
	t, ok := h.byID[id]
	if !ok {
		return nil, mongo.ErrNoDocuments
	}
	if len(t.Comments) >= models.MaxMinionTaskComments {
		return nil, repository.ErrTooManyTaskComments
	}
	t.Comments = append(t.Comments, comment)
	t.Rev++
	c := *t
	return &c, nil
}

type heldSession struct {
	repository.IMinionSessionRepository
	s models.MinionSession
}

func (o heldSession) FindBySessionID(context.Context, uuid.UUID) (*models.MinionSession, error) {
	c := o.s
	return &c, nil
}

type anOperation struct {
	repository.IOperationRepository
	op models.Operation
}

func (a anOperation) FindByID(context.Context, uuid.UUID) (models.Operation, error) { return a.op, nil }

func approvalWorld(t *testing.T) (*minionTaskResolver, *heldTasks, context.Context, func(...func(*models.MinionTask)) uuid.UUID) {
	t.Helper()
	operator, opID, sid := uuid.New(), uuid.New(), uuid.New()
	h := &heldTasks{byID: map[uuid.UUID]*models.MinionTask{}}
	r := &minionTaskResolver{tasks: h, sessions: heldSession{s: models.MinionSession{SessionID: sid, OperationID: opID}},
		operationRepo: anOperation{op: models.Operation{OperationID: opID,
			Members: []models.OperationMember{{UserID: operator, Role: models.OperationRoleOperator}}}},
		bus: eventbus.NewEventBus(zap.NewNop())}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String()})
	add := func(with ...func(*models.MinionTask)) uuid.UUID {
		until := time.Now().UTC().Add(models.ApprovalWait)
		task := &models.MinionTask{TaskID: uuid.New(), SessionID: sid, OperationID: opID, Command: "shell",
			State: models.MinionTaskAwaitingApproval, ApprovalUntil: &until, QueuedAt: time.Now().UTC()}
		for _, f := range with {
			f(task)
		}
		h.byID[task.TaskID] = task
		return task.TaskID
	}
	return r, h, ctx, add
}

// An operator approves a held task: it goes on as queued now, or waits
// SCHEDULED for a time that has not come; who decided is kept.
func TestApproveMinionTask(t *testing.T) {
	r, h, ctx, add := approvalWorld(t)
	id := add()
	m, err := r.ApproveMinionTask(ctx, id.String())
	if err != nil || m.State != models.MinionTaskQueued || m.DecidedBy == nil || m.DecidedAt == nil {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err := r.ApproveMinionTask(ctx, id.String()); err == nil || !strings.Contains(err.Error(), "decided already") {
		t.Fatalf("twice: %v", err)
	}
	later := time.Now().UTC().Add(time.Hour)
	id = add(func(t *models.MinionTask) { t.ScheduledAt = &later })
	if m, err := r.ApproveMinionTask(ctx, id.String()); err != nil || m.State != models.MinionTaskScheduled || h.byID[id].ScheduledAt == nil {
		t.Fatalf("a time to come: %v %v", m, err)
	}
	past := time.Now().UTC().Add(-time.Second)
	id = add(func(t *models.MinionTask) { t.ApprovalUntil = &past })
	if _, err := r.ApproveMinionTask(ctx, id.String()); err == nil || !strings.Contains(err.Error(), "over") {
		t.Fatalf("a wait over: %v", err)
	}
	// An agent approves nothing, whatever its key allows.
	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: gqlctx.AuthFromContext(ctx).UserID,
		Agent: &gqlctx.AgentInfo{AllowCommands: true, AllowWrites: true, MaxRole: models.OperationRoleOperator}})
	if _, err := r.ApproveMinionTask(agent, add().String()); err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("an agent: %v", err)
	}
}

func TestRejectAndExpireMinionTask(t *testing.T) {
	r, h, ctx, add := approvalWorld(t)
	id := add()
	reason := "avoid PowerShell on this box"
	if m, err := r.RejectMinionTask(ctx, id.String(), &reason); err != nil || m.State != models.MinionTaskCancelled ||
		!strings.HasPrefix(*m.CancelReason, "rejected") || m.DecidedBy == nil || len(m.Comments) != 1 || m.Comments[0].Text != reason {
		t.Fatalf("%v %v", m, err)
	}
	if m, err := r.AddMinionTaskComment(ctx, id.String(), "  use native BOFs instead  "); err != nil || len(m.Comments) != 2 ||
		m.Comments[1].Text != "use native BOFs instead" {
		t.Fatalf("add comment: %+v %v", m, err)
	}
	if _, err := r.AddMinionTaskComment(ctx, id.String(), "   "); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty comment: %v", err)
	}
	id = add()
	if err := r.ExpireApproval(ctx, h.byID[id]); err != nil || h.byID[id].State != models.MinionTaskCancelled ||
		h.byID[id].CancelReason != "not approved within 30 minutes" || h.byID[id].DecidedBy != nil {
		t.Fatalf("%v %+v", err, h.byID[id])
	}
	if err := r.ExpireApproval(ctx, h.byID[id]); err != nil {
		t.Fatalf("decided meanwhile: %v", err)
	}
}

// A key that needs approval holds what it queues, its time kept; any other
// caller's goes on.
func TestHoldForApproval(t *testing.T) {
	at := time.Now().UTC().Add(time.Hour)
	held := &models.MinionTask{State: models.MinionTaskScheduled, ScheduledAt: &at}
	holdForApproval(gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{Agent: &gqlctx.AgentInfo{ApproveCommands: true}}), held)
	if held.State != models.MinionTaskAwaitingApproval || held.ScheduledAt == nil || held.ApprovalUntil == nil ||
		time.Until(*held.ApprovalUntil) < 29*time.Minute {
		t.Fatalf("%+v", held)
	}
	free := &models.MinionTask{State: models.MinionTaskQueued}
	holdForApproval(gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{Agent: &gqlctx.AgentInfo{AllowCommands: true}}), free)
	holdForApproval(context.Background(), free)
	if free.State != models.MinionTaskQueued || free.ApprovalUntil != nil {
		t.Fatalf("%+v", free)
	}
}

func TestMinionTaskDays(t *testing.T) {
	r, h, ctx, add := approvalWorld(t)
	id1 := add(func(task *models.MinionTask) {
		task.QueuedAt = time.Date(2026, 12, 31, 22, 30, 0, 0, time.UTC)
	})
	add(func(task *models.MinionTask) {
		at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
		task.QueuedAt, task.ImportantAt = at, &at
	})
	sid := h.byID[id1].SessionID.String()

	// 22:30 UTC on Dec 31 is Jan 1 in UTC+2 (Europe/Kyiv).
	days, err := r.MinionTaskDays(ctx, sid, "Europe/Kyiv", nil, nil, nil)
	if err != nil || !slices.Equal(days, []string{"2026-12-20", "2027-01-01"}) {
		t.Fatalf("Europe/Kyiv: %v %v", days, err)
	}
	days, err = r.MinionTaskDays(ctx, sid, "", nil, nil, nil)
	if err != nil || !slices.Equal(days, []string{"2026-12-20", "2026-12-31"}) {
		t.Fatalf("blank tz -> UTC: %v %v", days, err)
	}
	imp := true
	days, err = r.MinionTaskDays(ctx, sid, "UTC", nil, &imp, nil)
	if err != nil || !slices.Equal(days, []string{"2026-12-20"}) {
		t.Fatalf("important only: %v %v", days, err)
	}
	if _, err := r.MinionTaskDays(ctx, sid, "Mars/Olympus", nil, nil, nil); err == nil || !strings.Contains(err.Error(), "invalid timezone") {
		t.Fatalf("bad timezone: %v", err)
	}
	bad := "not-a-uuid"
	if _, err := r.MinionTaskDays(ctx, sid, "UTC", nil, nil, &bad); err == nil {
		t.Fatal("expected invalid composite ID error")
	}
}
