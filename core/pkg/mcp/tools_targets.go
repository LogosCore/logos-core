package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Minion targets (docs: contracts/channel-core-connections, bind-call
// minions: targets and sessions): where the minions core calls are reached,
// as a build's Targets tab and a session's Connections card show them. Any
// key reads them, and a build says which of its connections take one
// (get_build's targetConnections). A key that allows writes and an
// operator's role closes a target's connection or removes it; one that
// allows commands too, without asking, adds, edits, checks and connects
// targets, since each makes core reach the target (tools_targets_write.go).

// targetStates are the states a target can be in, as find_minion_targets
// takes them.
var targetStates = []string{models.TargetNew, models.TargetConnected, models.TargetConnecting, models.TargetUnreachable,
	models.TargetRefused, models.TargetNotTheMinion, models.TargetStopped, models.TargetNoChannel, models.TargetNotConnected,
	models.TargetNeedsEditing}

type findMinionTargetsArgs struct {
	OperationID string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string   `json:"search,omitempty"       jsonschema:"Matches the target's name (its URL or host), its channel and its state."`
	BuildID     string   `json:"build_id,omitempty"     jsonschema:"Only one build's targets."`
	States      []string `json:"states,omitempty"      jsonschema:"Only targets in these states, e.g. unreachable, needs_editing, not_connected."`
	Limit       int      `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string   `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type getMinionTargetArgs struct {
	TargetID string `json:"target_id,omitempty" jsonschema:"Target id (find_minion_targets lists them); omit for the one of the session the operator has open."`
}

func registerTargetTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "find_minion_targets",
		Description: "The operation's targets (where core reaches the minions it calls: a page on a web server, a server an agentless " +
			"channel acts on), newest first: each one's address, state, session and calls. Filter by build or state to find what is not reachable.",
	}, readTool, handleFindMinionTargets)

	register(s, &mcp.Tool{
		Name: "get_minion_target",
		Description: "One target in full: its values (where the minion is), its state and why, whether its values still fit the channel's " +
			"fields, its session, and when core calls next. With no target_id, the one of the session the operator has open.",
	}, readTool, handleGetMinionTarget)

	registerTargetWriteTools(s)
}

// --- views ---

// targetView is a target as its list shows it: where the minion is, what
// the latest call came to, its session and its calls.
type targetView struct {
	ID          string `json:"id"`
	OperationID string `json:"operationId"`
	Name        string `json:"name"`
	// State is as the app shows it: needs_editing as soon as its values no
	// longer fit the channel's fields.
	State            string         `json:"state"`
	StateDetail      string         `json:"stateDetail,omitempty"`
	Problems         []string       `json:"problems,omitempty"`
	BuildID          string         `json:"buildId"`
	Build            string         `json:"buildDescription,omitempty"`
	Conn             int            `json:"conn"`
	ConnName         string         `json:"connName,omitempty"`
	Channel          string         `json:"channel"`
	Kind             string         `json:"kind"`
	Policy           string         `json:"policy,omitempty"`
	Retries          bool           `json:"retries"`
	Values           map[string]any `json:"values"`
	SessionID        string         `json:"sessionId,omitempty"`
	DelegateID       string         `json:"delegateId,omitempty"`
	Failures         int            `json:"failures"`
	UnreachableSince string         `json:"unreachableSince,omitempty"`
	NextCallAt       string         `json:"nextCallAt,omitempty"`
	LastCallAt       string         `json:"lastCallAt,omitempty"`
	LastOkAt         string         `json:"lastOkAt,omitempty"`
	Calls            int            `json:"calls"`
	CreatedBy        string         `json:"createdBy"`
	CreatedAt        string         `json:"createdAt"`
	UpdatedAt        string         `json:"updatedAt"`
	// Note says what to do about its state; get_minion_target and the
	// changes give one.
	Note string `json:"note,omitempty"`
}

func toTargetView(t *model.MinionTarget) targetView {
	v := targetView{ID: t.ID, OperationID: t.OperationID, Name: t.Name, State: t.State, StateDetail: deref(t.StateDetail),
		BuildID: t.BuildID, Build: deref(t.BuildDescription), Conn: t.Conn, ConnName: deref(t.ConnName), Channel: t.ModuleName, Kind: t.Kind,
		Policy: deref(t.Policy), Retries: t.Retries, Values: valuesOf(t.Values), SessionID: deref(t.SessionID), DelegateID: deref(t.DelegateID),
		Failures: t.Failures, UnreachableSince: deref(t.UnreachableSince), NextCallAt: deref(t.NextCallAt), LastCallAt: deref(t.LastCallAt),
		LastOkAt: deref(t.LastOkAt), Calls: t.Calls, CreatedBy: actorName(t.CreatedBy), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}
	if len(t.Problems) > 0 {
		v.State, v.Problems = models.TargetNeedsEditing, targetProblems(t.Problems)
	}
	return v
}

// targetProblems are a target's problems as lines: a field's with its key in
// front, the target's own as it is.
func targetProblems(problems []*model.ChannelEndpointProblem) []string {
	out := make([]string, 0, len(problems))
	for _, p := range problems {
		if key := deref(p.Key); key != "" {
			out = append(out, key+": "+p.Message)
		} else {
			out = append(out, p.Message)
		}
	}
	return out
}

// targetNote is what a target's state asks for, as the app's tooltips say it.
func targetNote(t *model.MinionTarget) string {
	switch {
	case len(t.Problems) > 0:
		return "core does not call it until update_minion_target makes its values fit the channel's fields"
	case t.State == models.TargetNotConnected && t.Policy != nil && *t.Policy == models.PolicyManual:
		return "its policy is manual: connect_minion_target opens its connection"
	case t.State == models.TargetNew || t.State == models.TargetConnecting:
		return "core is calling it; read it again"
	case t.State == models.TargetStopped || t.State == models.TargetNotTheMinion || t.State == models.TargetRefused:
		return "core does not call it again by itself: check_minion_target (a bind-persistent one: connect_minion_target) calls it now"
	case t.State == models.TargetUnreachable || t.State == models.TargetNoChannel:
		return "core calls it again at nextCallAt; check_minion_target calls it now"
	}
	return ""
}

// bindConnectionView is a connection a target can be added to: what
// add_minion_target's conn and values are for it.
type bindConnectionView struct {
	Place         int         `json:"place"`
	Name          string      `json:"name"`
	Channel       string      `json:"channel"`
	Kind          string      `json:"kind"`
	Fields        []fieldView `json:"fields,omitempty"`
	Version       int         `json:"version,omitempty"`
	DelegatedOnly bool        `json:"delegatedOnly,omitempty"`
	Agentless     bool        `json:"agentless,omitempty"`
	// Problem says why no target can be added to it now.
	Problem string `json:"problem,omitempty"`
}

func bindConnectionViews(conns []*model.BindConnection) []bindConnectionView {
	out := make([]bindConnectionView, 0, len(conns))
	for _, c := range conns {
		out = append(out, bindConnectionView{Place: c.Place, Name: c.Name, Channel: c.ModuleName, Kind: c.Kind, Fields: fieldViews(c.Fields),
			Version: c.Version, DelegatedOnly: c.DelegatedOnly, Agentless: c.Agentless, Problem: deref(c.Problem)})
	}
	return out
}

// sessionTargetView is a session's target, as its Connections card shows it:
// where the minion is and what the latest call came to.
type sessionTargetView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Conn int    `json:"conn"`
	Kind string `json:"kind"`
	// State is as the app shows it.
	State       string   `json:"state"`
	StateDetail string   `json:"stateDetail,omitempty"`
	Problems    []string `json:"problems,omitempty"`
	Policy      string   `json:"policy,omitempty"`
	DelegateID  string   `json:"delegateId,omitempty"`
}

func toSessionTargetView(t *model.MinionTarget) *sessionTargetView {
	v := &sessionTargetView{ID: t.ID, Name: t.Name, Conn: t.Conn, Kind: t.Kind, State: t.State, StateDetail: deref(t.StateDetail),
		Policy: deref(t.Policy), DelegateID: deref(t.DelegateID)}
	if len(t.Problems) > 0 {
		v.State, v.Problems = models.TargetNeedsEditing, targetProblems(t.Problems)
	}
	return v
}

// waitingOnTarget is the app's reason for a bind session's tasks waiting: it
// has no target, or its target's latest call did not reach the minion.
func waitingOnTarget(t *model.MinionTarget) string {
	switch {
	case t == nil:
		return "no target: core cannot reach this minion until add_minion_target adds one to the session"
	case len(t.Problems) > 0:
		return "the target needs editing: update_minion_target makes its values fit the channel's fields"
	case t.State == models.TargetConnected || t.State == models.TargetNew:
		return ""
	}
	if t.Kind == protocol.KindBindPersistent {
		switch t.State {
		case models.TargetConnecting:
			return "the target's connection is opening"
		case models.TargetNotConnected:
			if t.Policy != nil && *t.Policy == models.PolicyManual {
				return "no connection open: connect_minion_target opens it (the target's policy is manual)"
			}
			return "no connection open: core opens it now"
		}
	}
	if t.NextCallAt != nil {
		return "the target is " + t.State + ": core calls it again at " + *t.NextCallAt
	}
	return "the target is " + t.State + ": check_minion_target calls it again"
}

// --- reading ---

func handleFindMinionTargets(ctx context.Context, s *Server, args findMinionTargetsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	if err := checkTargetStates(args.States); err != nil {
		return toolResult{}, err
	}
	buildID := optionalString(args.BuildID)
	if buildID != nil {
		if _, err := uuid.Parse(*buildID); err != nil {
			return toolResult{}, refuse("build_id is not a build id: find_builds lists them")
		}
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.MinionTargets.MinionTargets(ctx, opID.String(), optionalString(args.Search), buildID, spelledAs(args.States, targetStates), &limit,
		optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list targets", err)
	}
	// Edges, not Nodes: the resolver fills the edges alone (find_builds).
	items, cursors := make([]targetView, 0, len(conn.Edges)), make([]string, 0, len(conn.Edges))
	for _, e := range conn.Edges {
		if e != nil && e.Node != nil {
			items, cursors = append(items, toTargetView(e.Node)), append(cursors, e.Cursor)
		}
	}
	var notes []string
	if len(items) == 0 && conn.TotalCount == 0 {
		notes = append(notes, "no target matches")
	}
	result, err := newPage(items, endCursor(conn.PageInfo), append(notes, totalNote(conn.TotalCount, len(items))...)...)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed targets (%d shown of %d)", len(items), conn.TotalCount),
	}, nil
}

// checkTargetStates refuses a state the list does not know, naming the ones
// it does, as checkBuildStates does.
func checkTargetStates(states []string) error {
	for _, s := range states {
		if !containsFold(targetStates, s) {
			return refuse("%q is not a target state; one of: %s", s, strings.Join(targetStates, ", "))
		}
	}
	return nil
}

func handleGetMinionTarget(ctx context.Context, s *Server, args getMinionTargetArgs) (toolResult, error) {
	t, opID, err := s.loadTarget(ctx, args.TargetID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	v := toTargetView(t)
	v.Note = targetNote(t)
	return toolResult{
		Payload:     v,
		OperationID: opID,
		Summary:     fmt.Sprintf("read target %s (%s)", t.Name, v.State),
	}, nil
}

// loadTarget fetches a target and applies the key's scope and role ceiling,
// as loadBuild does: the resolver authorizes the owner against the target's
// operation, but it knows nothing of the key's scope list. With no id, it is
// the target of the session the operator has open.
func (s *Server) loadTarget(ctx context.Context, id string, minRole models.OperationRole) (*model.MinionTarget, *uuid.UUID, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		current, ok := focus.Read(ctx, s.deps.Cache, gqlctx.AuthFromContext(ctx).UserID)
		if !ok || current.SessionID == "" {
			return nil, nil, refuse("give target_id: the operator has no session open (find_minion_targets lists them)")
		}
		n, err := s.loadSession(ctx, current.SessionID)
		if err != nil {
			return nil, nil, err
		}
		t, err := s.sessionTarget(ctx, n)
		if err != nil {
			return nil, nil, err
		}
		if t == nil {
			return nil, nil, refuse("session #%d has no target: add_minion_target with its session_id adds one", n.Number)
		}
		opID, _ := uuid.Parse(n.OperationID)
		if _, err := s.authorizeOperation(ctx, opID, minRole); err != nil {
			return nil, nil, err
		}
		return t, &opID, nil
	}
	t, err := s.deps.MinionTargets.MinionTarget(ctx, id)
	if err != nil {
		return nil, nil, toolError("failed to read target", err)
	}
	if t == nil {
		return nil, nil, refuseNotFound("target not found: %s (find_minion_targets lists them)", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, t.OperationID, minRole)
	if err != nil {
		return nil, nil, err
	}
	return t, opID, nil
}

// sessionTarget is the target a session's minion is, nil for a session none
// opened.
func (s *Server) sessionTarget(ctx context.Context, n *model.MinionSession) (*model.MinionTarget, error) {
	if s.deps.MinionTargets == nil {
		return nil, nil
	}
	t, err := s.deps.MinionTargets.BindTarget(ctx, n)
	if err != nil {
		return nil, fmt.Errorf("failed to read the session's target: %w", err)
	}
	return t, nil
}
