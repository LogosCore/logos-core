package resolver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Approval (docs: Agents and MCP, Agent keys): a command an agent gives
// through a key that needs approval waits AWAITING_APPROVAL, nothing of it
// gone anywhere, as a scheduled one does. Any operator of its operation
// approves it (it goes on as one queued then, or waits SCHEDULED for a time
// that has not come) or rejects it (CANCELLED, with who did); nobody within
// ApprovalWait, and it is cancelled (pkg/scheduledtasks calls
// ExpireApproval). An agent approves nothing.

// needsApproval reports whether what the caller queues waits for an
// operator: an agent key's that says so.
func needsApproval(ctx context.Context) bool {
	agent := gqlctx.AuthFromContext(ctx).Agent
	return agent != nil && agent.ApproveCommands
}

// holdForApproval makes t, about to be kept, wait for an operator when the
// caller's key needs approval; its time, if it has one, kept for after.
func holdForApproval(ctx context.Context, t *models.MinionTask) {
	if !needsApproval(ctx) {
		return
	}
	until := time.Now().UTC().Add(models.ApprovalWait)
	t.State, t.ApprovalUntil = models.MinionTaskAwaitingApproval, &until
}

// publishSession tells the session's watchers it changed: how many of its
// tasks await approval (MinionSession.awaitingApproval) did.
func (r *minionTaskResolver) publishSession(t *models.MinionTask) {
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: t.SessionID.String(), OperationID: t.OperationID.String(),
	}))
}

// publishHeld is publishSession for a task just kept awaiting approval.
func (r *minionTaskResolver) publishHeld(t *models.MinionTask) {
	if t.State == models.MinionTaskAwaitingApproval {
		r.publishSession(t)
	}
}

// awaitingTask loads a task awaiting approval for an operator's decision
// (no agent key: agents approve nothing).
func (r *minionTaskResolver) awaitingTask(ctx context.Context, id string) (*models.MinionTask, error) {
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
	if t.State != models.MinionTaskAwaitingApproval {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task is not awaiting approval: it was decided already")
	}
	return t, nil
}

// ApproveMinionTask lets a task awaiting approval go on: as one queued now,
// or SCHEDULED until its time when that has not come.
func (r *minionTaskResolver) ApproveMinionTask(ctx context.Context, id string) (*model.MinionTask, error) {
	t, err := r.awaitingTask(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if t.ApprovalUntil != nil && !now.Before(*t.ApprovalUntil) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "its wait for approval is over: it is cancelled")
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	state, drop := t.StartState(), true
	if t.ScheduledAt != nil && t.ScheduledAt.After(now) {
		state, drop = models.MinionTaskScheduled, false
	}
	after, err := r.tasks.Approve(ctx, t.TaskID, state, drop, uid, now)
	if repository.IsNotFound(err) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task is not awaiting approval: it was decided already")
	}
	if err != nil {
		return nil, fmt.Errorf("approve the task: %w", err)
	}
	if !after.Held() {
		r.started(after)
	} else {
		r.publish(after)
	}
	r.publishSession(after)
	return r.toModel(ctx, after, r.names(ctx, []models.MinionTask{*after}))
}

// RejectMinionTask cancels a task awaiting approval, saying who did, and
// optionally appends a comment explaining why.
func (r *minionTaskResolver) RejectMinionTask(ctx context.Context, id string, comment *string) (*model.MinionTask, error) {
	commentText, err := validateOptionalTaskComment(ctx, comment)
	if err != nil {
		return nil, err
	}
	t, err := r.awaitingTask(ctx, id)
	if err != nil {
		return nil, err
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	why := "rejected"
	if name := r.names(ctx, []models.MinionTask{{IssuedBy: uid}})[uid]; name != "" {
		why = "rejected by " + name
	}
	now := time.Now().UTC()
	var decisionComment *models.MinionTaskComment
	if commentText != "" {
		c := makeTaskComment(ctx, uid, commentText, now)
		decisionComment = &c
	}
	after, err := r.tasks.Reject(ctx, t.TaskID, &uid, now, why, decisionComment)
	if repository.IsNotFound(err) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task is not awaiting approval: it was decided already")
	}
	if err != nil {
		return nil, fmt.Errorf("reject the task: %w", err)
	}
	r.publish(after)
	r.publishSession(after)
	return r.toModel(ctx, after, r.names(ctx, []models.MinionTask{*after}))
}

// ExpireApproval cancels t, awaiting approval past its wait
// (scheduledtasks.Starter). One decided meanwhile is left alone.
func (r *minionTaskResolver) ExpireApproval(ctx context.Context, t *models.MinionTask) error {
	why := fmt.Sprintf("not approved within %d minutes", int(models.ApprovalWait.Minutes()))
	after, err := r.tasks.Reject(ctx, t.TaskID, nil, time.Now().UTC(), why, nil)
	if repository.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cancel the task: %w", err)
	}
	r.publish(after)
	r.publishSession(after)
	return nil
}

// opensTunnelUnallowed reports whether the caller is an agent key that may
// not open tunnels and cmd opens one (a tunnel or a delegate).
func opensTunnelUnallowed(ctx context.Context, cmd protocol.BuildCommand) bool {
	agent := gqlctx.AuthFromContext(ctx).Agent
	return agent != nil && !agent.AllowTunnels && (protocol.IsTunnelAction(cmd.Action) || protocol.IsDelegateAction(cmd.Action))
}

// agentMayStop refuses an agent key a stop of what it could not have started:
// a command off its list, or a tunnel's or a delegate's when it may not open
// tunnels (the task's action as queued). With commands allowed alone, a key
// stopped any task in the operation: an operator's desktop from a key that
// may not open one, a shell from a key limited to screenshots. A stop is
// never held for approval: it is the safe direction.
func agentMayStop(ctx context.Context, t *models.MinionTask) error {
	agent := gqlctx.AuthFromContext(ctx).Agent
	if agent == nil {
		return nil
	}
	if !agent.MayRun(t.Command) {
		return moduleGQLError(ctx, errCodeForbidden, fmt.Sprintf("this agent key may not stop %s: it may give only %s, and stops what it may give",
			t.Command, strings.Join(agent.Commands, ", ")))
	}
	if !agent.AllowTunnels && (protocol.IsTunnelAction(t.Action) || protocol.IsDelegateAction(t.Action)) {
		return moduleGQLError(ctx, errCodeForbidden, fmt.Sprintf("%s holds a tunnel open: this agent key may not open tunnels, nor stop them", t.Command))
	}
	return nil
}
