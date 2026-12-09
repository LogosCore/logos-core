package mcp

// The writes on targets: one added to a build's connection (a session's
// taken over), one edited, called now, its connection opened or closed, and
// one removed. The reads, the views and the list are in tools_targets.go.
//
// Each of the first four makes core reach the target: an add and an edit of
// a target not connected call it in the background, a check and a connect
// wait for the call or the open. The tools answer with what it came to,
// waiting as long as a task's wait, and say when the call outlasts that.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// noDelegate is update_minion_target's "none": the target's calls go through
// an instance of its channel again, as the app's picker offers.
const noDelegate = "none"

type addMinionTargetArgs struct {
	IdempotencyKey
	BuildID           string         `json:"build_id" jsonschema:"The build whose connection the target is of: a succeeded one (get_build's targetConnections)."`
	Conn              int            `json:"conn" jsonschema:"Its connection's place, from 1 (targetConnections' place)."`
	Values            map[string]any `json:"values" jsonschema:"Where the minion is, by the connection's target field keys (targetConnections' fields), e.g. url. null, \"\" and [] leave a field unset (its default applies)."`
	Retries           *bool          `json:"retries,omitempty" jsonschema:"Call an unreachable target again (1 minute, 5, 30, then hourly, for a day). On by default; off where every request in the server's log counts."`
	Policy            string         `json:"policy,omitempty" jsonschema:"A bind-persistent target's: who opens its connection. on-demand (core, when the session has something to send; the default), manual (connect_minion_target), always (core keeps it open)."`
	DelegateSessionID string         `json:"delegate_session_id,omitempty" jsonschema:"A session whose minion carries the target's calls and opens (find_sessions with delegates_for lists them): required where only delegates carry the kind (delegatedOnly). Omitted: an instance of the channel carries it."`
	SessionID         string         `json:"session_id,omitempty" jsonschema:"A session of this build whose target was removed: the new one takes it over, calling the minion under its id, and the session goes on with its history."`
	WaitSeconds       *int           `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for the call core makes now to end, and answer with what it came to. Omitted: 60."`
}

type updateMinionTargetArgs struct {
	IdempotencyKey
	TargetID          string         `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets); omit for the one of the session the operator has open."`
	Values            map[string]any `json:"values,omitempty" jsonschema:"Values by target field key: a key sent replaces that field (null clears it); keys left out stay."`
	Retries           *bool          `json:"retries,omitempty" jsonschema:"New: whether core calls an unreachable target again."`
	Policy            string         `json:"policy,omitempty" jsonschema:"A bind-persistent target's, new: who opens its connection (on-demand, manual, always). Omitted: it keeps its."`
	DelegateSessionID string         `json:"delegate_session_id,omitempty" jsonschema:"New: a session whose minion carries its calls (find_sessions with delegates_for). \"none\": an instance of its channel again. Omitted: it keeps its."`
	WaitSeconds       *int           `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for the call core makes now to end, and answer with what it came to. Omitted: 60."`
}

type checkMinionTargetArgs struct {
	IdempotencyKey
	TargetID    string `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets); omit for the one of the session the operator has open."`
	WaitSeconds *int   `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for the call to end. Omitted: 60."`
}

type connectMinionTargetArgs struct {
	IdempotencyKey
	TargetID    string `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets); omit for the one of the session the operator has open."`
	WaitSeconds *int   `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for the open to end. Omitted: 60."`
}

type disconnectMinionTargetArgs struct {
	IdempotencyKey
	TargetID string `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets); omit for the one of the session the operator has open."`
}

type removeMinionTargetArgs struct {
	IdempotencyKey
	TargetID string `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets); omit for the one of the session the operator has open."`
}

func registerTargetWriteTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "add_minion_target",
		Description: "Add a target to a build's connection: where the minion is (a page on a web server, a server an agentless " +
			"channel acts on). Core calls it at once, and the minion's hello opens its session. get_build's targetConnections " +
			"say the connection (conn) and the fields its values take.",
	}, writeTool, handleAddMinionTarget)

	register(s, &mcp.Tool{
		Name: "update_minion_target",
		Description: "Change a target: where the minion is (its values), whether core retries it, who opens its connection, " +
			"its delegate. One not connected is called again at once; what a call refused or a target needing editing waits for.",
	}, writeTool, handleUpdateMinionTarget)

	register(s, &mcp.Tool{
		Name:        "check_minion_target",
		Description: "Have core call a target now (Check now), and answer with what the call came to. A bind-persistent one opens its connection, unless open or manual.",
	}, writeTool, handleCheckMinionTarget)

	register(s, &mcp.Tool{
		Name:        "connect_minion_target",
		Description: "Open a bind-persistent target's connection now, whatever its policy; a manual one waits for this.",
	}, writeTool, handleConnectMinionTarget)

	register(s, &mcp.Tool{
		Name:        "disconnect_minion_target",
		Description: "Close a bind-persistent target's connection. One of policy always is opened again: make it manual to keep it closed.",
	}, writeTool, handleDisconnectMinionTarget)

	register(s, &mcp.Tool{
		Name: "remove_minion_target",
		Description: "Remove a target: core stops calling it. Its session stays, with its history, and a target added to it " +
			"later (add_minion_target's session_id) takes it over.",
	}, writeTool, handleRemoveMinionTarget)
}

// requireTargetCall is the gate for the changes that make core reach a
// target (add, update, check, connect): the key's commands, without asking
// first, as a call has no console to wait in for an approval. The dispatcher
// has asked its writes, as for every change. Closing a connection and
// removing a target only stop the calls: writes alone.
func requireTargetCall(ctx context.Context) error {
	agent, err := agentFromContext(ctx)
	if err != nil {
		return err
	}
	if !agent.AllowCommands {
		return refuse("this agent key may not run commands, and adding, editing, checking or connecting a target makes core call it; " +
			"ask the operator to allow commands on it (disconnect_minion_target and remove_minion_target need writes alone)")
	}
	if agent.ApproveCommands {
		return refuse("this agent key asks before each command, and a target's call cannot wait for an approval; " +
			"ask the operator to allow commands without asking, or to make the change in the app")
	}
	return nil
}

// targetWait is how long a change waits for the call it starts: the
// wait_seconds given, within a minute; the minute when none is.
func targetWait(seconds *int) time.Duration {
	if seconds == nil || *seconds <= 0 {
		return maxWait
	}
	return min(time.Duration(*seconds)*time.Second, maxWait)
}

// targetWaitNote is said when a call outlasts the wait.
const targetWaitNote = "the call goes on: get_minion_target shows what it comes to"

func handleAddMinionTarget(ctx context.Context, s *Server, args addMinionTargetArgs) (toolResult, error) {
	if err := requireTargetCall(ctx); err != nil {
		return toolResult{}, err
	}
	b, opID, err := s.loadBuild(ctx, args.BuildID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if args.Conn < 1 {
		return toolResult{}, refuse("conn is the connection's place, from 1 (get_build's targetConnections)")
	}
	if args.Values == nil {
		args.Values = map[string]any{}
	}
	input := model.MinionTargetInput{Values: args.Values, Retries: args.Retries}
	policy, err := targetPolicyArg(args.Policy)
	if err != nil {
		return toolResult{}, err
	}
	input.Policy = policy
	if input.DelegateID, err = targetDelegateArg(args.DelegateSessionID); err != nil {
		return toolResult{}, err
	}
	var session *string
	if strings.TrimSpace(args.SessionID) != "" {
		if _, err := parseUUIDArg(args.SessionID, "session_id"); err != nil {
			return toolResult{}, refuse("session_id %q is not a valid id: a session's id, as get_session gives it", args.SessionID)
		}
		session = &args.SessionID
	}
	t, err := s.deps.MinionTargets.AddMinionTarget(ctx, b.ID, args.Conn, input, session)
	if err != nil {
		return toolResult{}, toolError("failed to add target", err)
	}

	var notes []string
	if session != nil {
		notes = append(notes, "it takes its session over: core calls the minion under the session's id")
	}
	// A manual target waits for connect_minion_target; any other is called now.
	ended := true
	if policy == nil || *policy != models.PolicyManual {
		t, ended = s.awaitTargetCall(ctx, t, targetWait(args.WaitSeconds))
	}
	res := targetResult(t, ended, notes...)
	if policy != nil && *policy == models.PolicyManual {
		res.Note = "its policy is manual: connect_minion_target opens its connection"
	}
	return toolResult{Payload: res, OperationID: opID, Summary: fmt.Sprintf("added target %s (%s)", t.Name, t.State)}, nil
}

// targetPolicyArg is the policy a change names, as the input takes it: nil
// for none.
func targetPolicyArg(sent string) (*string, error) {
	policy := strings.ToLower(strings.TrimSpace(sent))
	if policy == "" {
		return nil, nil
	}
	if !containsFold([]string{models.PolicyOnDemand, models.PolicyManual, models.PolicyAlways}, policy) {
		return nil, refuse("policy is on-demand, manual or always (a bind-persistent target's), not %q", sent)
	}
	return &policy, nil
}

// targetDelegateArg is the delegate a change names, as the input takes it:
// nil for none, or for update_minion_target's "none".
func targetDelegateArg(sent string) (*string, error) {
	sent = strings.TrimSpace(sent)
	if sent == "" || strings.EqualFold(sent, noDelegate) {
		return nil, nil
	}
	if _, err := parseUUIDArg(sent, "delegate_session_id"); err != nil {
		return nil, refuse("delegate_session_id %q is not a valid id: a session's id, as find_sessions with delegates_for lists them", sent)
	}
	return &sent, nil
}

// update_minion_target sends what was sent over what the target holds: the
// resolver's update replaces its values, its retries and its delegate.
func handleUpdateMinionTarget(ctx context.Context, s *Server, args updateMinionTargetArgs) (toolResult, error) {
	if err := requireTargetCall(ctx); err != nil {
		return toolResult{}, err
	}
	if args.Values == nil && args.Retries == nil && strings.TrimSpace(args.Policy) == "" && strings.TrimSpace(args.DelegateSessionID) == "" {
		return toolResult{}, refuse("nothing to change: send values, retries, policy or delegate_session_id (check_minion_target calls a target as it is)")
	}
	before, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	// What the resolver takes as given, it replaces: what was left out is
	// the target's own (retries as it is, its policy, its delegate).
	input := model.MinionTargetInput{Values: mergedValues(valuesOf(before.Values), args.Values), Retries: ptr(before.Retries), Policy: before.Policy}
	if args.Retries != nil {
		input.Retries = args.Retries
	}
	if policy, err := targetPolicyArg(args.Policy); err != nil {
		return toolResult{}, err
	} else if policy != nil {
		input.Policy = policy
	}
	if input.DelegateID, err = targetDelegateArg(args.DelegateSessionID); err != nil {
		return toolResult{}, err
	}
	if input.DelegateID == nil && !strings.EqualFold(strings.TrimSpace(args.DelegateSessionID), noDelegate) {
		input.DelegateID = before.DelegateID
	}
	t, err := s.deps.MinionTargets.UpdateMinionTarget(ctx, before.ID, input)
	if err != nil {
		return toolResult{}, toolError("failed to update target", err)
	}

	// One not connected is called again now; a manual one waits.
	ended := true
	if t.State != models.TargetConnected && (input.Policy == nil || *input.Policy != models.PolicyManual) {
		t, ended = s.awaitTargetCall(ctx, t, targetWait(args.WaitSeconds))
	}
	return toolResult{Payload: targetResult(t, ended), OperationID: opID,
		Summary: fmt.Sprintf("updated target %s (%s)", t.Name, t.State)}, nil
}

// mergedValues is a record's values with what an update sent over them, by
// key: a key sent replaces its field (null clears it), one left out stays.
func mergedValues(held, sent map[string]any) map[string]any {
	out := make(map[string]any, len(held)+len(sent))
	for k, v := range held {
		out[k] = v
	}
	for k, v := range sent {
		out[k] = v
	}
	return out
}

func handleCheckMinionTarget(ctx context.Context, s *Server, args checkMinionTargetArgs) (toolResult, error) {
	if err := requireTargetCall(ctx); err != nil {
		return toolResult{}, err
	}
	before, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	t, ended, err := s.reachTarget(ctx, before.ID, targetWait(args.WaitSeconds), "failed to call target", s.deps.MinionTargets.CheckMinionTarget)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: targetResult(t, ended), OperationID: opID,
		Summary: fmt.Sprintf("checked target %s (%s)", t.Name, t.State)}, nil
}

func handleConnectMinionTarget(ctx context.Context, s *Server, args connectMinionTargetArgs) (toolResult, error) {
	if err := requireTargetCall(ctx); err != nil {
		return toolResult{}, err
	}
	before, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	t, ended, err := s.reachTarget(ctx, before.ID, targetWait(args.WaitSeconds), "failed to connect target", s.deps.MinionTargets.ConnectMinionTarget)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: targetResult(t, ended), OperationID: opID,
		Summary: fmt.Sprintf("connected target %s (%s)", t.Name, t.State)}, nil
}

func handleDisconnectMinionTarget(ctx context.Context, s *Server, args disconnectMinionTargetArgs) (toolResult, error) {
	before, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	t, err := s.deps.MinionTargets.DisconnectMinionTarget(ctx, before.ID)
	if err != nil {
		return toolResult{}, toolError("failed to disconnect target", err)
	}
	var notes []string
	if t.Policy != nil && *t.Policy == models.PolicyAlways {
		notes = append(notes, "core opens it again (its policy is always): update_minion_target with policy manual keeps it closed")
	}
	return toolResult{Payload: targetResult(t, true, notes...), OperationID: opID,
		Summary: fmt.Sprintf("disconnected target %s (%s)", t.Name, t.State)}, nil
}

func handleRemoveMinionTarget(ctx context.Context, s *Server, args removeMinionTargetArgs) (toolResult, error) {
	before, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if _, err := s.deps.MinionTargets.RemoveMinionTarget(ctx, before.ID); err != nil {
		return toolResult{}, toolError("failed to remove target", err)
	}
	v := struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Removed   bool   `json:"removed"`
		SessionID string `json:"sessionId,omitempty"`
	}{ID: before.ID, Name: before.Name, Removed: true, SessionID: deref(before.SessionID)}
	var notes []string
	if v.SessionID != "" {
		notes = append(notes, "its session stays, with its history, showing no target: tasks queued for it wait until "+
			"add_minion_target with its session_id adds one to it")
	}
	return toolResult{Payload: targetRemovedView{ID: before.ID, Name: before.Name, Removed: true, SessionID: deref(before.SessionID), Notes: notes},
		OperationID: opID, Summary: fmt.Sprintf("removed target %s", before.Name)}, nil
}

// targetRemovedView is what removing a target answers.
type targetRemovedView struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Removed   bool     `json:"removed"`
	SessionID string   `json:"sessionId,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

// targetResultView is what a change on a target answers: the target as it is
// now, what its state asks for (its note), and what else there is to say.
type targetResultView struct {
	targetView
	Notes []string `json:"notes,omitempty"`
}

// targetResult is the answer of a change, with the target as the call it
// started left it; when that outlasted the wait, with the target as last
// read, saying the call goes on.
func targetResult(t *model.MinionTarget, callEnded bool, notes ...string) targetResultView {
	v := toTargetView(t)
	v.Note = targetNote(t)
	if !callEnded {
		v.Note = targetWaitNote
	}
	return targetResultView{targetView: v, Notes: notes}
}

// awaitTargetCall waits for the call a change started in the background (an
// add's, an edit's) to be recorded: the target as it is then, and whether
// that was within the wait.
func (s *Server) awaitTargetCall(ctx context.Context, added *model.MinionTarget, wait time.Duration) (*model.MinionTarget, bool) {
	// A copy of its fields: a resolver may answer with the record itself.
	was := *added
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(waitPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return added, false
		case <-deadline.C:
			return added, false
		case <-tick.C:
			t, err := s.deps.MinionTargets.MinionTarget(ctx, was.ID)
			if err != nil || t == nil {
				continue
			}
			if targetCalledSince(t, &was) {
				return t, true
			}
		}
	}
}

// targetCalledSince says whether a call to t was recorded since before (what
// a change answered): its state, a call's outcome or the session moved.
func targetCalledSince(t, before *model.MinionTarget) bool {
	return t.State != before.State || deref(t.StateDetail) != deref(before.StateDetail) || t.StateAt != before.StateAt ||
		t.Failures != before.Failures || t.Calls != before.Calls || deref(t.LastCallAt) != deref(before.LastCallAt) ||
		deref(t.LastOkAt) != deref(before.LastOkAt) ||
		deref(t.NextCallAt) != deref(before.NextCallAt) || deref(t.SessionID) != deref(before.SessionID) ||
		deref(t.UnreachableSince) != deref(before.UnreachableSince) || len(t.Problems) != len(before.Problems)
}

// reachTarget makes the change that has core reach a target now (a check, a
// connect) within wait, and answers with the target as it left it; a call
// that outlasts the wait goes on, and the target is answered as last read.
func (s *Server) reachTarget(ctx context.Context, id string, wait time.Duration, what string,
	change func(context.Context, string) (*model.MinionTarget, error)) (*model.MinionTarget, bool, error) {
	bounded, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	t, err := change(bounded, id)
	if err == nil {
		return t, true, nil
	}
	if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		if again, err := s.deps.MinionTargets.MinionTarget(ctx, id); err == nil {
			return again, false, nil
		}
	}
	return nil, false, toolError(what, err)
}
