package resolver

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Scheduled tasks (docs: contracts/minion-messages/tasks-and-results,
// Scheduled tasks): a task queued with a time waits SCHEDULED, nothing of it
// gone anywhere, and goes on at that time (pkg/scheduledtasks calls
// StartScheduled) or at once (Run now) as one queued then.

// scheduleOf reads an operator's time for a task (queueMinionTask's at): an
// RFC 3339 date and time, after now. None, or a blank one: the task goes on
// at once.
func scheduleOf(ctx context.Context, at *string, now time.Time) (*time.Time, error) {
	if at == nil || strings.TrimSpace(*at) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(*at))
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "at: a date and time, RFC 3339 (2026-11-24T10:00:00Z)")
	}
	if !t.After(now) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("at: %s has passed", t.UTC().Format(time.RFC3339)))
	}
	u := t.UTC()
	return &u, nil
}

func runForString(ms int64) *string {
	if ms <= 0 {
		return nil
	}
	s := (time.Duration(ms) * time.Millisecond).String()
	return &s
}

// StartScheduled takes t, SCHEDULED, on at its time (scheduledtasks.Starter):
// as queued then, its time kept. One not SCHEDULED any more is left alone.
func (r *minionTaskResolver) StartScheduled(ctx context.Context, t *models.MinionTask) error {
	_, err := r.startScheduled(ctx, t, false)
	return err
}

// startScheduled takes t, SCHEDULED, on in its StartState, its time dropped
// when drop (Run now), and does what queueing does once a task is kept: a
// composite command's factory's code called, a factory command offered to
// its factory, and the task published, so a minion's goes out where its
// minion keeps a connection. One not SCHEDULED any more comes back nil.
func (r *minionTaskResolver) startScheduled(ctx context.Context, t *models.MinionTask, drop bool) (*models.MinionTask, error) {
	after, err := r.tasks.StartScheduled(ctx, t.TaskID, t.StartState(), drop)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("take the scheduled task on: %w", err)
	}
	if protocol.IsTunnelAction(after.Action) {
		if err := r.openScheduledTunnel(ctx, after); err != nil {
			if failed, fErr := r.tasks.FailScheduled(ctx, after.TaskID, err.Error(), time.Now().UTC()); fErr == nil {
				r.publish(failed)
			}
			return nil, err
		}
	}
	r.started(after)
	return after, nil
}

func (r *minionTaskResolver) openScheduledTunnel(ctx context.Context, after *models.MinionTask) error {
	s, err := r.sessions.FindBySessionID(ctx, after.SessionID)
	if err != nil {
		return err
	}
	_, commands, err := r.commandsOf(ctx, s)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(commands, func(c protocol.BuildCommand) bool { return c.ID == after.Command })
	if i < 0 {
		return fmt.Errorf("the session's minion has no %q command", after.Command)
	}
	wire, problems := protocol.TaskArgs(commands[i].Params, after.Args)
	if problems != nil {
		return fmt.Errorf("%s", problemsText(problems))
	}
	o, _, err := r.prepareTunnel(ctx, s, after.IssuedBy, after.TaskID, commands[i], wire)
	if err != nil {
		return err
	}
	port, err := r.activateTunnel(ctx, commands[i], o, wire)
	if err != nil {
		return err
	}
	if port > 0 && commands[i].Action != protocol.ActionReverseTunnel && o.Purpose != models.OperationalPurposeVPN {
		if after.Args == nil {
			after.Args = map[string]any{}
		}
		after.Args[protocol.ParamPort] = port
		_ = r.tasks.SetArg(ctx, after.TaskID, protocol.ParamPort, port)
	}
	return nil
}

// started does what queueing does once a held task goes on: a composite
// command's factory's code called, a factory command offered to its
// factory, and the task published, so a minion's goes out where its minion
// keeps a connection.
func (r *minionTaskResolver) started(after *models.MinionTask) {
	switch {
	case after.Composite != nil && r.composites != nil:
		r.composites.Started(after)
	case after.Preprocessing() && r.processing != nil:
		r.processing.Started(after)
	case after.Factory != nil && r.factory != nil:
		r.factory.Queued(after)
	}
	r.publish(after)
}

// RunMinionTaskNow takes a SCHEDULED task on at once, its time dropped
// (docs: Scheduled tasks, Run now).
func (r *minionTaskResolver) RunMinionTaskNow(ctx context.Context, id string) (*model.MinionTask, error) {
	tid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return nil, err
	}
	if _, err := r.session(ctx, t.SessionID.String(), models.OperationRoleOperator); err != nil {
		return nil, err
	}
	notScheduled := moduleGQLError(ctx, errCodeBadUserInput, "the task is not scheduled: it went on already")
	if t.State != models.MinionTaskScheduled {
		return nil, notScheduled
	}
	after, err := r.startScheduled(ctx, t, true)
	if err != nil {
		return nil, err
	}
	if after == nil {
		return nil, notScheduled
	}
	return r.toModel(ctx, after, r.names(ctx, []models.MinionTask{*after}))
}

// stopScheduleOf validates optional stopAt (RFC 3339, > now and > startAt)
// or runFor (Go duration 1s..8760h), which are mutually exclusive.
func stopScheduleOf(ctx context.Context, stopAt, runFor *string, startAt *time.Time, now time.Time) (*time.Time, int64, error) {
	hasAt := stopAt != nil && strings.TrimSpace(*stopAt) != ""
	hasFor := runFor != nil && strings.TrimSpace(*runFor) != ""
	if hasAt && hasFor {
		return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, "give stopAt or runFor, not both")
	}
	if hasAt {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(*stopAt))
		if err != nil {
			return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, "stopAt: a date and time, RFC 3339 (2026-11-24T10:00:00Z)")
		}
		if !t.After(now) {
			return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("stopAt: %s has passed", t.UTC().Format(time.RFC3339)))
		}
		if startAt != nil && !t.After(*startAt) {
			return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, "stopAt must be after the scheduled start time")
		}
		u := t.UTC()
		return &u, 0, nil
	}
	if hasFor {
		d, err := time.ParseDuration(strings.TrimSpace(*runFor))
		if err != nil {
			return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, "runFor: a duration like 30s, 15m or 2h")
		}
		if d < time.Second || d > 365*24*time.Hour {
			return nil, 0, moduleGQLError(ctx, errCodeBadUserInput, "runFor: a duration from 1s to 8760h")
		}
		return nil, d.Milliseconds(), nil
	}
	return nil, 0, nil
}

// StopScheduled atomically claims a due scheduled stop and stops the task
// using the same path as CancelMinionTask, stamped with "scheduled stop".
func (r *minionTaskResolver) StopScheduled(ctx context.Context, t *models.MinionTask) error {
	now := time.Now().UTC()
	claimed, err := r.tasks.ClaimScheduledStop(ctx, t.TaskID, now)
	if repository.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("claim scheduled stop: %w", err)
	}
	_, err = r.stopTask(ctx, claimed, models.CancelReasonScheduledStop, now)
	return err
}

// SetMinionTaskStop sets, updates, or clears the scheduled stop on an open task.
func (r *minionTaskResolver) SetMinionTaskStop(ctx context.Context, id string, stopAt, runFor *string) (*model.MinionTask, error) {
	tid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return nil, err
	}
	if _, err := r.agentSession(ctx, t.SessionID.String(), models.OperationRoleOperator, mayCommand); err != nil {
		return nil, err
	}
	if err := agentMayStop(ctx, t); err != nil {
		return nil, err
	}
	if models.IsCoreCommand(t.Command) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("core runs %s itself: it takes no scheduled stop", t.Command))
	}
	if t.ParentID != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "a composite subtask takes no scheduled stop")
	}
	if t.Finished() || t.CancelRequestedAt != nil || (t.Composite != nil && t.Composite.StoppedAt != nil) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task is already finished or stopping")
	}
	now := time.Now().UTC()
	var startAt *time.Time
	if t.State == models.MinionTaskScheduled && t.ScheduledAt != nil {
		startAt = t.ScheduledAt
	}
	parsedStop, runForMs, err := stopScheduleOf(ctx, stopAt, runFor, startAt, now)
	if err != nil {
		return nil, err
	}
	if runForMs > 0 && t.ExecutionStarted() {
		computed := now.Add(time.Duration(runForMs) * time.Millisecond)
		parsedStop = &computed
	}
	after, err := r.tasks.SetStopSchedule(ctx, tid, parsedStop, runForMs)
	if repository.IsNotFound(err) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task is already finished or stopping")
	}
	if err != nil {
		return nil, fmt.Errorf("set scheduled stop: %w", err)
	}
	r.publish(after)
	return r.toModel(ctx, after, r.names(ctx, []models.MinionTask{*after}))
}
