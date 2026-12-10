package mcp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"
)

// targetWorld fakes the target resolver: an operation's two targets of one
// build, and what its changes were asked for.
type targetWorld struct {
	resolver.IMinionTargetResolver
	opID    uuid.UUID
	targets map[string]*model.MinionTarget
	bind    []*model.BindConnection

	calls      []string
	got        model.MinionTargetInput
	gotBuild   string
	gotConn    int
	gotSession *string
	// outcome is the state a call leaves its target in; "" when none ends
	// within a wait. hang has a call wait for its context's end.
	outcome string
	hang    bool
	// pending is the target whose background call ends before it is read again.
	pending string
	err     error
}

func (w *targetWorld) MinionTargets(_ context.Context, _ string, search *string, buildID *string, states []string, first *int,
	_ *string, _ *int, _ *string) (*model.MinionTargetConnection, error) {
	var nodes []*model.MinionTarget
	for _, id := range []string{"t3", "t2", "t1"} { // newest first
		t := w.targets[id]
		if t == nil {
			continue
		}
		if search != nil && !strings.Contains(strings.ToLower(t.Name+" "+t.ModuleName+" "+t.State), strings.ToLower(*search)) {
			continue
		}
		// States match as Mongo's $in does: exactly.
		if buildID != nil && *buildID != t.BuildID || len(states) > 0 && !slices.Contains(states, t.State) {
			continue
		}
		nodes = append(nodes, t)
	}
	// Edges alone, as the resolver answers (Nodes is a GraphQL field resolver).
	edges := make([]*model.MinionTargetEdge, len(nodes))
	for i, n := range nodes {
		edges[i] = &model.MinionTargetEdge{Node: n, Cursor: "c-" + n.ID}
	}
	return &model.MinionTargetConnection{Edges: edges, TotalCount: len(nodes), PageInfo: &pagination.PageInfo{HasNextPage: len(nodes) > *first}}, nil
}

func (w *targetWorld) MinionTarget(_ context.Context, id string) (*model.MinionTarget, error) {
	t := w.targets[id]
	if t == nil {
		return nil, &gqlerror.Error{Message: "target not found", Extensions: map[string]any{"code": apierr.CodeNotFound}}
	}
	if w.pending == id && w.outcome != "" {
		// The call a change started in the background ended.
		t.State, t.StateAt = w.outcome, "2026-12-09T11:00:05Z"
		w.pending = ""
	}
	return t, nil
}

func (w *targetWorld) AddMinionTarget(_ context.Context, buildID string, conn int, input model.MinionTargetInput, session *string) (*model.MinionTarget, error) {
	w.calls, w.got, w.gotBuild, w.gotConn, w.gotSession = append(w.calls, "add"), input, buildID, conn, session
	if w.err != nil {
		return nil, w.err
	}
	t := &model.MinionTarget{ID: "t3", OperationID: w.opID.String(), BuildID: buildID, Conn: conn, ModuleName: "http", Kind: "bind-call",
		Values: input.Values, Retries: input.Retries == nil || *input.Retries, Policy: input.Policy,
		DelegateID: input.DelegateID, State: models.TargetNew, SessionID: session, CreatedBy: actor("alice"),
		StateAt: "2026-12-09T11:00:00Z", CreatedAt: "2026-12-09T11:00:00Z", UpdatedAt: "2026-12-09T11:00:00Z"}
	t.Name = "target"
	if url, ok := valuesOf(input.Values)["url"].(string); ok && url != "" {
		t.Name = url
	}
	w.targets["t3"] = t
	if input.Policy == nil || *input.Policy != models.PolicyManual {
		w.pending = "t3"
	}
	return t, nil
}

func (w *targetWorld) UpdateMinionTarget(_ context.Context, id string, input model.MinionTargetInput) (*model.MinionTarget, error) {
	w.calls, w.got = append(w.calls, "update"), input
	if w.err != nil {
		return nil, w.err
	}
	t := w.targets[id]
	t.Values, t.Retries, t.Policy, t.DelegateID = input.Values, input.Retries == nil || *input.Retries, input.Policy, input.DelegateID
	// One not connected is called again now; a manual one is not.
	if t.State != models.TargetConnected && (input.Policy == nil || *input.Policy != models.PolicyManual) {
		w.pending = id
	}
	return t, nil
}

func (w *targetWorld) reach(ctx context.Context, id, what string) (*model.MinionTarget, error) {
	w.calls = append(w.calls, what)
	if w.err != nil {
		return nil, w.err
	}
	if w.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	t := w.targets[id]
	t.State, t.StateAt = w.outcome, "2026-12-09T11:00:05Z"
	return t, nil
}

func (w *targetWorld) CheckMinionTarget(ctx context.Context, id string) (*model.MinionTarget, error) {
	return w.reach(ctx, id, "check")
}
func (w *targetWorld) ConnectMinionTarget(ctx context.Context, id string) (*model.MinionTarget, error) {
	return w.reach(ctx, id, "connect")
}
func (w *targetWorld) DisconnectMinionTarget(ctx context.Context, id string) (*model.MinionTarget, error) {
	return w.reach(ctx, id, "disconnect")
}

func (w *targetWorld) RemoveMinionTarget(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "remove")
	if w.err != nil {
		return false, w.err
	}
	delete(w.targets, id)
	return true, nil
}

func (w *targetWorld) BindConnections(context.Context, *model.Build) ([]*model.BindConnection, error) {
	return w.bind, nil
}

func (w *targetWorld) BindTarget(_ context.Context, s *model.MinionSession) (*model.MinionTarget, error) {
	for _, t := range w.targets {
		if t.SessionID != nil && *t.SessionID == s.ID {
			return t, nil
		}
	}
	return nil, nil
}

// newTargetWorld is the builds' world (one succeeded build of the http
// channel) with its two targets; the key acts through ctx with the switches
// given.
func newTargetWorld(t *testing.T, role models.OperationRole, key gqlctx.AgentInfo) (*Server, *targetWorld, context.Context) {
	t.Helper()
	s, bw, ctx := newBuildWorldOf(t, uuid.New(), role, key.AllowWrites)
	session := uuid.NewString()
	w := &targetWorld{opID: bw.opID, bind: []*model.BindConnection{{Place: 2, Name: "http-2", ModuleName: "http", Kind: "bind-call", Version: 2,
		Fields: []*model.ModuleField{{Key: "url", Type: "url", Label: "URL", Required: true}, {Key: "token", Type: "secret", Label: "Token"}}}}, targets: map[string]*model.MinionTarget{
		"t1": {ID: "t1", OperationID: bw.opID.String(), BuildID: "b1", BuildDescription: strPtr("FS01 service exe"), Conn: 2, ConnName: strPtr("http-2"),
			ModuleName: "http", Kind: "bind-call", Name: "https://app.example.com/x.php", Values: map[string]any{"url": "https://app.example.com/x.php", "token": "s3cret"},
			Retries: true, State: models.TargetUnreachable, StateDetail: strPtr("dial tcp: i/o timeout"), StateAt: "2026-12-09T10:59:00Z",
			SessionID: &session, Failures: 3, UnreachableSince: strPtr("2026-12-09T10:30:00Z"), NextCallAt: strPtr("2026-12-09T11:29:00Z"),
			LastOkAt: strPtr("2026-12-09T10:00:00Z"), Calls: 12, CreatedBy: actor("alice"), CreatedAt: "2026-12-09T09:30:00Z", UpdatedAt: "2026-12-09T10:59:00Z"},
		"t2": {ID: "t2", OperationID: bw.opID.String(), BuildID: "b1", Conn: 1, ModuleName: "http", Kind: "bind-persistent", Name: "10.0.0.5:443",
			Values: map[string]any{"host": "10.0.0.5"}, Retries: false, Policy: strPtr(models.PolicyManual), State: models.TargetNotConnected,
			StateAt: "2026-12-09T10:00:00Z", Problems: []*model.ChannelEndpointProblem{{Key: strPtr("host"), Message: "not a host"}},
			CreatedBy: actor("bob"), CreatedAt: "2026-12-09T09:40:00Z", UpdatedAt: "2026-12-09T10:00:00Z"},
	}}
	s.deps.MinionTargets = w
	auth := gqlctx.AuthFromContext(ctx)
	auth.Agent.AllowCommands, auth.Agent.ApproveCommands = key.AllowCommands, key.ApproveCommands
	return s, w, gqlctx.WithAuthInfo(context.Background(), auth)
}

// callingKey is a key that may make core call a target.
func callingKey() gqlctx.AgentInfo {
	return gqlctx.AgentInfo{AllowWrites: true, AllowCommands: true}
}

// find_minion_targets lists what tells a target apart and what came of its
// latest call, newest first, by the app's search and filters. A target whose
// values no longer fit shows as needing editing.
func TestFindMinionTargets(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	res, err := handleFindMinionTargets(ctx, s, findMinionTargetsArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"returned":2`,
		`"id":"t2","operationId":"` + w.opID.String() + `","name":"10.0.0.5:443","state":"needs_editing","problems":["host: not a host"],"buildId":"b1",` +
			`"conn":1,"channel":"http","kind":"bind-persistent","policy":"manual","retries":false,"values":{"host":"10.0.0.5"}`,
		`"id":"t1","operationId":"` + w.opID.String() + `","name":"https://app.example.com/x.php","state":"unreachable","stateDetail":"dial tcp: i/o timeout",` +
			`"buildId":"b1","buildDescription":"FS01 service exe","conn":2,"connName":"http-2","channel":"http","kind":"bind-call","retries":true,` +
			`"values":{"token":"s3cret","url":"https://app.example.com/x.php"},"sessionId":"` + deref(w.targets["t1"].SessionID) + `","failures":3,` +
			`"unreachableSince":"2026-12-09T10:30:00Z","nextCallAt":"2026-12-09T11:29:00Z","lastOkAt":"2026-12-09T10:00:00Z","calls":12,"createdBy":"alice"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Index(got, `"id":"t2"`) > strings.Index(got, `"id":"t1"`) {
		t.Error("newest first")
	}
	if res.OperationID == nil || *res.OperationID != w.opID || !strings.Contains(res.Summary, "2 shown of 2") {
		t.Errorf("attributed to %v: %q", res.OperationID, res.Summary)
	}

	// A build's targets, by an id as the app's are.
	buildID := uuid.NewString()
	w.targets["t1"].BuildID, w.targets["t2"].BuildID = buildID, "b1"
	for _, c := range []struct {
		args findMinionTargetsArgs
		// want: an id the page must hold, and must not hold the other; "" when nothing may.
		want string
	}{
		{findMinionTargetsArgs{OperationID: w.opID.String(), Search: "https"}, `"id":"t1"`},
		{findMinionTargetsArgs{OperationID: w.opID.String(), Search: "HTTP"}, ``},
		{findMinionTargetsArgs{OperationID: w.opID.String(), States: []string{"NOT_CONNECTED"}}, `"id":"t2"`},
		{findMinionTargetsArgs{OperationID: w.opID.String(), BuildID: buildID}, `"id":"t1"`},
		{findMinionTargetsArgs{OperationID: w.opID.String(), BuildID: uuid.NewString()}, ``},
	} {
		res, err := handleFindMinionTargets(ctx, s, c.args)
		if err != nil {
			t.Fatal(err)
		}
		got := mustJSON(t, res.Payload)
		other := map[string]string{`"id":"t1"`: `"id":"t2"`, `"id":"t2"`: `"id":"t1"`}[c.want]
		one := c.want == "" && strings.Contains(got, `"returned":0,"notes":["no target matches"]`) && !strings.Contains(got, `"id":"`)
		if !one && (!strings.Contains(got, c.want) || other != "" && strings.Contains(got, other)) {
			t.Errorf("%+v: wanted %s, got %s", c.args, c.want, got)
		}
	}
	for _, bad := range []findMinionTargetsArgs{
		{OperationID: w.opID.String(), States: []string{"gone"}}, {OperationID: w.opID.String(), BuildID: "build-1"},
	} {
		if _, err := handleFindMinionTargets(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

// get_minion_target reads one in full and says what its state asks for.
func TestGetMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	res, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{TargetID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"note":"core calls it again at nextCallAt; check_minion_target calls it now"`) ||
		!strings.Contains(got, `"unreachableSince":"2026-12-09T10:30:00Z"`) || res.OperationID == nil || *res.OperationID != w.opID ||
		!strings.Contains(res.Summary, "read target https://app.example.com/x.php (unreachable)") {
		t.Errorf("%s (%v) %q", got, res.OperationID, res.Summary)
	}
	res, err = handleGetMinionTarget(ctx, s, getMinionTargetArgs{TargetID: "t2"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"note":"core does not call it until update_minion_target makes its values fit the channel's fields"`) ||
		!strings.Contains(res.Summary, "read target 10.0.0.5:443 (needs_editing)") {
		t.Errorf("%s %q", got, res.Summary)
	}
	// Its values fit again: it shows the state core keeps, and what a manual one waits for.
	w.targets["t2"].Problems = nil
	res, err = handleGetMinionTarget(ctx, s, getMinionTargetArgs{TargetID: "t2"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"state":"not_connected"`) || !strings.Contains(got, "its policy is manual: connect_minion_target opens its connection") {
		t.Errorf("%s", got)
	}

	_, err = handleGetMinionTarget(ctx, s, getMinionTargetArgs{TargetID: "nope"})
	var missing httpNotFound
	if err == nil || !errors.As(err, &missing) {
		t.Errorf("a missing target: %v", err)
	}
	if _, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{}); err == nil || !strings.Contains(err.Error(), "give target_id") {
		t.Errorf("no id and no session open: %v", err)
	}
	// Another operation's target is not the key's to read.
	other := uuid.New()
	s.deps.OperationRepo = memberOps{byID: map[uuid.UUID]models.Operation{
		other: {OperationID: other, Members: []models.OperationMember{{UserID: uuid.New(), Role: models.OperationRoleOperator}}}}}
	s.deps.MinionTargets = &targetWorld{targets: map[string]*model.MinionTarget{"x": {ID: "x", OperationID: other.String()}}}
	if _, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{TargetID: "x"}); err == nil || !isRefusal(err) {
		t.Errorf("a target of an operation the owner is not in: %v", err)
	}
}

// With no id, a target is the one of the session the operator has open; a
// session that is no target's says so.
func TestMinionTargetOfOpenSession(t *testing.T) {
	s, w, ctx, c := newSessWorld(t, models.OperationRoleOperator)
	auth := gqlctx.AuthFromContext(ctx)
	auth.Agent.AllowCommands = true
	ctx = gqlctx.WithAuthInfo(context.Background(), auth)
	opened := w.session.ID
	tw := &targetWorld{targets: map[string]*model.MinionTarget{"t1": {ID: "t1", OperationID: w.opID, SessionID: &opened,
		Name: "https://a.example/x.php", State: models.TargetConnected, Values: map[string]any{"url": "https://a.example/x.php"}}}}
	s.deps.MinionTargets = tw
	owner := gqlctx.AuthFromContext(ctx).UserID
	if _, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{}); err == nil || !strings.Contains(err.Error(), "give target_id") {
		t.Fatalf("no session open: %v", err)
	}
	publish := func(session string) {
		t.Helper()
		if err := focus.Publish(ctx, c, owner, focus.Focus{Route: "/sessions", OperationID: w.opID, SessionID: session}); err != nil {
			t.Fatal(err)
		}
	}
	publish(w.session.ID)
	res, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"id":"t1","operationId":"`+w.opID+`","name":"https://a.example/x.php"`) ||
		res.OperationID == nil || res.OperationID.String() != w.opID {
		t.Errorf("%s (%v)", got, res.OperationID)
	}
	// A change too: its role is asked of the session's operation.
	if _, err := handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{Retries: ptr(true)}); err != nil || !containsFold(tw.calls, "update") {
		t.Errorf("a change on the open session's target: %v (%v)", err, tw.calls)
	}

	// The operator moved to a session that is no target's.
	w.session.ID = uuid.NewString()
	publish(w.session.ID)
	if _, err := handleGetMinionTarget(ctx, s, getMinionTargetArgs{}); err == nil || !strings.Contains(err.Error(), "session #12 has no target") {
		t.Errorf("a session without a target: %v", err)
	}
}

// get_build says which of a build's connections take a target and the fields
// one fills in; without any it says nothing of targets.
func TestGetBuildShowsTargetConnections(t *testing.T) {
	s, bw, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	read := func() string {
		t.Helper()
		res, err := handleGetBuild(ctx, s, getBuildArgs{BuildID: "b1"})
		if err != nil {
			t.Fatal(err)
		}
		return mustJSON(t, res.Payload)
	}
	if got := read(); strings.Contains(got, "targetConnections") || strings.Contains(got, "add_minion_target") {
		t.Errorf("no bind connection, nothing of targets: %s", got)
	}
	w := &targetWorld{opID: bw.opID, bind: []*model.BindConnection{
		{Place: 2, Name: "http-2", ModuleName: "http", Kind: "bind-call", Version: 3, Agentless: true,
			Fields: []*model.ModuleField{{Key: "url", Type: "url", Label: "URL", Required: true}}},
		{Place: 3, Name: "old", ModuleName: "dumbo", Kind: "bind-call", DelegatedOnly: true, Problem: strPtr("no dumbo channel declares bind-call connections now")},
	}}
	s.deps.MinionTargets = w
	got := read()
	for _, want := range []string{`"targetConnections":[{"place":2,"name":"http-2","channel":"http","kind":"bind-call","fields":[{"key":"url","label":"URL","type":"url","required":true}],"version":3,"agentless":true},` +
		`{"place":3,"name":"old","channel":"dumbo","kind":"bind-call","delegatedOnly":true,"problem":"no dumbo channel declares bind-call connections now"}]`,
		"a target is added to one of targetConnections with add_minion_target"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// get_session shows where core reaches a session it calls, and why its tasks
// wait when it cannot; a session whose minion comes for its tasks says
// neither.
func TestGetSessionShowsItsTarget(t *testing.T) {
	s, w, ctx, _ := newSessWorld(t, models.OperationRoleViewer)
	tw := &targetWorld{targets: map[string]*model.MinionTarget{}}
	s.deps.MinionTargets = tw
	read := func() string {
		t.Helper()
		res, err := handleGetSession(ctx, s, getSessionArgs{SessionID: w.session.ID})
		if err != nil {
			t.Fatal(err)
		}
		return mustJSON(t, res.Payload)
	}
	// A session whose minion comes for its tasks: no connection kind said, no target.
	if got := read(); strings.Contains(got, `"target":{`) || strings.Contains(got, `"waiting"`) || strings.Contains(got, `"connectionKind"`) {
		t.Errorf("a session no target opened: %s", got)
	}
	w.session.ConnKind = strPtr("reverse-call")
	tw.targets["t1"] = &model.MinionTarget{ID: "t1", OperationID: w.opID, SessionID: &w.session.ID, Name: "https://a.example/x.php",
		Conn: 1, Kind: "bind-call", State: models.TargetStopped, Values: map[string]any{}}
	// Its target shows; why tasks wait is not asked, for a minion that comes for them.
	if got := read(); !strings.Contains(got, `"connectionKind":"reverse-call","target":{"id":"t1"`) || strings.Contains(got, `"waiting"`) {
		t.Errorf("a session that comes for its tasks: %s", got)
	}

	w.session.ConnKind = strPtr("bind-call")
	got := read()
	for _, want := range []string{`"connectionKind":"bind-call"`, `"target":{"id":"t1","name":"https://a.example/x.php","conn":1,"kind":"bind-call","state":"stopped"},` +
		`"waiting":"the target is stopped: check_minion_target calls it again"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	tw.targets["t1"].State, tw.targets["t1"].NextCallAt = models.TargetUnreachable, strPtr("2026-12-09T11:29:00Z")
	if got := read(); !strings.Contains(got, `"waiting":"the target is unreachable: core calls it again at 2026-12-09T11:29:00Z"`) {
		t.Errorf("%s", got)
	}
	tw.targets["t1"].State = models.TargetConnected
	if got := read(); strings.Contains(got, `"waiting"`) {
		t.Errorf("a connected target holds nothing up: %s", got)
	}
	delete(tw.targets, "t1")
	if got := read(); !strings.Contains(got, `"waiting":"no target: core cannot reach this minion until add_minion_target adds one to the session"`) ||
		strings.Contains(got, `"target":{`) {
		t.Errorf("no target: %s", got)
	}
	// A connection kept open, one core cannot open until its values fit again, then one kept for connect_minion_target.
	w.session.ConnKind = strPtr("bind-persistent")
	tw.targets["t2"] = &model.MinionTarget{ID: "t2", SessionID: &w.session.ID, Kind: "bind-persistent", State: models.TargetNotConnected,
		Policy: strPtr(models.PolicyManual), Problems: []*model.ChannelEndpointProblem{{Key: strPtr("host"), Message: "not a host"}}}
	if got := read(); !strings.Contains(got, `"target":{"id":"t2","name":"","conn":0,"kind":"bind-persistent","state":"needs_editing","problems":["host: not a host"],"policy":"manual"},`+
		`"waiting":"the target needs editing: update_minion_target makes its values fit the channel's fields"`) {
		t.Errorf("%s", got)
	}
	tw.targets["t2"].Problems = nil
	if got := read(); !strings.Contains(got, `"waiting":"no connection open: connect_minion_target opens it (the target's policy is manual)"`) {
		t.Errorf("%s", got)
	}
}

// find_sessions lists the sessions that can carry a target, as the app's
// delegate picker asks for them.
func TestFindSessionsDelegatesFor(t *testing.T) {
	s, w, ctx, _ := newSessWorld(t, models.OperationRoleViewer)
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, DelegatesFor: &delegatesForArg{ModuleName: "http", Kind: "bind-persistent", Version: 2}}); err != nil {
		t.Fatal(err)
	}
	if d := w.gotDelegates; d == nil || *d != (model.MinionDelegatesForInput{ModuleName: "http", Kind: "bind-persistent", Version: 2}) {
		t.Errorf("the filter the resolver was given: %+v", d)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, DelegatesFor: &delegatesForArg{ModuleName: "http"}}); err == nil || !isRefusal(err) {
		t.Errorf("half a filter: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID}); err != nil || w.gotDelegates != nil {
		t.Errorf("no filter: %v (%+v)", err, w.gotDelegates)
	}
}

// Who may change a target, as for every write: a read-only key nothing; one
// that allows writes alone only what stops a target (disconnect, remove);
// the changes that make core call it need commands too, without asking
// first; and every change needs an operator's role.
func TestMinionTargetWriteGates(t *testing.T) {
	one := ptr(1)
	// callsTarget says which changes make core reach the target.
	changes := []struct {
		name, verb  string
		callsTarget bool
		call        func(ctx context.Context, s *Server) (toolResult, error)
	}{
		{"add_minion_target", "add", true, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "add_minion_target", writeTool, addMinionTargetArgs{BuildID: "b1", Conn: 2, Values: map[string]any{"url": "https://new.example/x.php"}, WaitSeconds: one}, handleAddMinionTarget)
		}},
		{"update_minion_target", "update", true, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "update_minion_target", writeTool, updateMinionTargetArgs{TargetID: "t1", Retries: ptr(false), WaitSeconds: one}, handleUpdateMinionTarget)
		}},
		{"check_minion_target", "check", true, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "check_minion_target", writeTool, checkMinionTargetArgs{TargetID: "t1", WaitSeconds: one}, handleCheckMinionTarget)
		}},
		{"connect_minion_target", "connect", true, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "connect_minion_target", writeTool, connectMinionTargetArgs{TargetID: "t2", WaitSeconds: one}, handleConnectMinionTarget)
		}},
		{"disconnect_minion_target", "disconnect", false, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "disconnect_minion_target", writeTool, disconnectMinionTargetArgs{TargetID: "t2"}, handleDisconnectMinionTarget)
		}},
		{"remove_minion_target", "remove", false, func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "remove_minion_target", writeTool, removeMinionTargetArgs{TargetID: "t1"}, handleRemoveMinionTarget)
		}},
	}
	// A refusal's words; "" when the change passes.
	for _, c := range []struct {
		name                         string
		key                          gqlctx.AgentInfo
		role                         models.OperationRole
		calling, stopping, anyChange string
	}{
		{"a read-only key", gqlctx.AgentInfo{}, models.OperationRoleOperator, "", "", "read-only"},
		{"a viewer's key, switches or not", callingKey(), models.OperationRoleViewer, "", "", "role"},
		{"a key that allows writes alone", gqlctx.AgentInfo{AllowWrites: true}, models.OperationRoleOperator, "makes core call it", "", ""},
		{"a key that asks before each command", gqlctx.AgentInfo{AllowWrites: true, AllowCommands: true, ApproveCommands: true}, models.OperationRoleOperator, "asks before each command", "", ""},
		{"a key that allows commands alone", gqlctx.AgentInfo{AllowCommands: true}, models.OperationRoleOperator, "", "", "read-only"},
	} {
		for _, ch := range changes {
			s, _, ctx := newTargetWorld(t, c.role, c.key)
			_, err := ch.call(ctx, s)
			want := c.stopping
			if ch.callsTarget {
				want = c.calling
			}
			if c.anyChange != "" {
				want = c.anyChange
			}
			switch {
			case want == "" && err != nil:
				t.Errorf("%s: %s: %v", c.name, ch.name, err)
			case want != "" && err == nil:
				t.Errorf("%s: %s was let through", c.name, ch.name)
			case want != "" && !isRefusal(err):
				t.Errorf("%s: %s failed as something other than a refusal: %v", c.name, ch.name, err)
			case want != "" && want != "role" && !strings.Contains(err.Error(), want):
				t.Errorf("%s: %s: %v", c.name, ch.name, err)
			}
		}
	}
	// A key with everything it takes makes every change, and each reaches the resolver.
	for _, ch := range changes {
		s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, callingKey())
		if _, err := ch.call(ctx, s); err != nil || !containsFold(w.calls, ch.verb) {
			t.Errorf("%s: %v (%v)", ch.name, err, w.calls)
		}
	}
}

// add_minion_target gives the resolver what it was given, and answers with
// what the call it started came to.
func TestAddMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, callingKey())
	w.outcome = models.TargetConnected
	res, err := handleAddMinionTarget(ctx, s, addMinionTargetArgs{BuildID: "b1", Conn: 2, Values: map[string]any{"url": "https://new.example/x.php"},
		Policy: " On-Demand ", DelegateSessionID: "11111111-1111-1111-1111-111111111111", SessionID: "22222222-2222-2222-2222-222222222222", WaitSeconds: ptr(2)})
	if err != nil {
		t.Fatal(err)
	}
	got := w.got
	if w.gotBuild != "b1" || w.gotConn != 2 || valuesOf(got.Values)["url"] != "https://new.example/x.php" || got.Retries != nil ||
		got.Policy == nil || *got.Policy != "on-demand" || got.DelegateID == nil || *got.DelegateID != "11111111-1111-1111-1111-111111111111" ||
		w.gotSession == nil || *w.gotSession != "22222222-2222-2222-2222-222222222222" {
		t.Errorf("the resolver was given %+v (build %s, conn %d, session %v)", got, w.gotBuild, w.gotConn, w.gotSession)
	}
	out := mustJSON(t, res.Payload)
	for _, want := range []string{`"id":"t3","operationId":"` + w.opID.String() + `","name":"https://new.example/x.php","state":"connected","buildId":"b1","conn":2,` +
		`"channel":"http","kind":"bind-call","policy":"on-demand","retries":true,"values":{"url":"https://new.example/x.php"},` +
		`"sessionId":"22222222-2222-2222-2222-222222222222","delegateId":"11111111-1111-1111-1111-111111111111",`,
		`"notes":["it takes its session over: core calls the minion under the session's id"]`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	if strings.Contains(out, `"note"`) || !strings.Contains(res.Summary, "added target https://new.example/x.php (connected)") || res.OperationID == nil {
		t.Errorf("%s %q", out, res.Summary)
	}

	// A call that does not end within the wait: the target as it is, and that the call goes on.
	w.outcome = ""
	res, err = handleAddMinionTarget(ctx, s, addMinionTargetArgs{BuildID: "b1", Conn: 2, Values: map[string]any{}, WaitSeconds: ptr(1)})
	if out := mustJSON(t, res.Payload); err != nil || !strings.Contains(out, `"state":"new"`) || !strings.Contains(out, targetWaitNote) {
		t.Errorf("a call still going on: %v %s", err, out)
	}
	// A manual target is not called: it waits for connect_minion_target.
	res, err = handleAddMinionTarget(ctx, s, addMinionTargetArgs{BuildID: "b1", Conn: 1, Values: map[string]any{}, Policy: "manual", Retries: ptr(false)})
	out = mustJSON(t, res.Payload)
	if err != nil || !strings.Contains(out, "its policy is manual: connect_minion_target opens its connection") || !strings.Contains(out, `"retries":false`) ||
		w.got.Retries == nil || *w.got.Retries {
		t.Errorf("a manual target: %v %s", err, out)
	}

	for _, bad := range []addMinionTargetArgs{
		{BuildID: "b1"},
		{BuildID: "b1", Conn: 2, Policy: "sometimes"},
		{BuildID: "b1", Conn: 2, DelegateSessionID: "not-an-id"},
		{BuildID: "b1", Conn: 2, SessionID: "nope"},
	} {
		if _, err := handleAddMinionTarget(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	// What does not fit the connection's target fields comes back naming the field.
	w.err = &gqlerror.Error{Message: "the target's values do not fit the channel's target fields", Extensions: map[string]any{
		"code": apierr.CodeBadInput, "problems": []map[string]any{{"key": "url", "message": "required"}}}}
	if _, err := handleAddMinionTarget(ctx, s, addMinionTargetArgs{BuildID: "b1", Conn: 2, Values: map[string]any{}}); err == nil ||
		!strings.Contains(err.Error(), "url: required") {
		t.Errorf("problems: %v", err)
	}
	// A fault is not a refusal: it stays an error.
	w.err = errors.New("mongo is down")
	if _, err := handleAddMinionTarget(ctx, s, addMinionTargetArgs{BuildID: "b1", Conn: 2, Values: map[string]any{}}); err == nil || isRefusal(err) ||
		!strings.Contains(err.Error(), "failed to add target") {
		t.Errorf("a fault stays an error: %v", err)
	}
}

// update_minion_target sends what was sent over what the target holds: the
// resolver's update replaces its values, its retries and its delegate.
func TestUpdateMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, callingKey())
	before := *w.targets["t1"]
	before.DelegateID, before.Retries = strPtr("11111111-1111-1111-1111-111111111111"), false
	w.targets["t1"] = &before
	w.outcome = models.TargetRefused
	if _, err := handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{TargetID: "t1"}); err == nil || !isRefusal(err) {
		t.Fatalf("nothing to change: %v", err)
	}
	res, err := handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{TargetID: "t1", Values: map[string]any{"url": "https://moved.example/x.php", "token": nil}, WaitSeconds: ptr(2)})
	if err != nil {
		t.Fatal(err)
	}
	got := w.got
	v := valuesOf(got.Values)
	if v["url"] != "https://moved.example/x.php" || len(v) != 2 || v["token"] != nil || got.Retries == nil || *got.Retries ||
		got.DelegateID == nil || *got.DelegateID != "11111111-1111-1111-1111-111111111111" || got.Policy != nil {
		t.Errorf("what was sent over what it holds: %+v", got)
	}
	out := mustJSON(t, res.Payload)
	for _, want := range []string{`"state":"refused"`, `"url":"https://moved.example/x.php"`, `"retries":false`, `"delegateId":"11111111-1111-1111-1111-111111111111"`,
		"core does not call it again by itself: check_minion_target"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}

	// Retries on again, the delegate dropped for an instance of the channel.
	w.outcome = ""
	if _, err := handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{TargetID: "t1", Retries: ptr(true), DelegateSessionID: "none", WaitSeconds: ptr(1)}); err != nil {
		t.Fatal(err)
	}
	if got := w.got; got.Retries == nil || !*got.Retries || got.DelegateID != nil || valuesOf(got.Values)["url"] != "https://moved.example/x.php" {
		t.Errorf("retries and the delegate: %+v", got)
	}
	// A policy is passed on: whether the kind takes one is the resolver's rule.
	if _, err := handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{TargetID: "t1", Policy: "always", WaitSeconds: ptr(1)}); err != nil || w.got.Policy == nil || *w.got.Policy != "always" {
		t.Errorf("a policy sent: %v %+v", err, w.got)
	}
	// A connected target is not called again: no wait for a call.
	w.targets["t1"].State, w.pending = models.TargetConnected, ""
	started := time.Now()
	res, err = handleUpdateMinionTarget(ctx, s, updateMinionTargetArgs{TargetID: "t1", Retries: ptr(false)})
	if out := mustJSON(t, res.Payload); err != nil || time.Since(started) > 500*time.Millisecond || !strings.Contains(out, `"state":"connected"`) || strings.Contains(out, `"note"`) {
		t.Errorf("a connected target: %v %s", err, out)
	}
}

// check_minion_target answers with what the call came to; one that outlasts
// the wait goes on, and the target is answered as last read.
func TestCheckMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, callingKey())
	w.outcome = models.TargetNotTheMinion
	res, err := handleCheckMinionTarget(ctx, s, checkMinionTargetArgs{TargetID: "t1"})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"state":"not_the_minion"`) ||
		!strings.Contains(res.Summary, "checked target https://app.example.com/x.php (not_the_minion)") {
		t.Fatalf("%v %+v", err, res)
	}
	w.hang, w.outcome = true, ""
	res, err = handleCheckMinionTarget(ctx, s, checkMinionTargetArgs{TargetID: "t1", WaitSeconds: ptr(1)})
	out := mustJSON(t, res.Payload)
	if err != nil || !strings.Contains(out, `"state":"not_the_minion"`) || !strings.Contains(out, targetWaitNote) {
		t.Errorf("a call that outlasts the wait: %v %s", err, out)
	}
	w.hang, w.err = false, &gqlerror.Error{Message: "a bind-persistent target has no connection to open", Extensions: map[string]any{"code": apierr.CodeBadInput}}
	if _, err := handleCheckMinionTarget(ctx, s, checkMinionTargetArgs{TargetID: "t1"}); err == nil || !strings.Contains(err.Error(), "has no connection to open") {
		t.Errorf("what the resolver refuses: %v", err)
	}
}

func TestConnectMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, callingKey())
	w.outcome, w.targets["t2"].Problems = models.TargetConnected, nil
	res, err := handleConnectMinionTarget(ctx, s, connectMinionTargetArgs{TargetID: "t2"})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"state":"connected"`) || !strings.Contains(res.Summary, "connected target 10.0.0.5:443") {
		t.Fatalf("%v %+v", err, res)
	}
	w.hang, w.outcome = true, ""
	res, err = handleConnectMinionTarget(ctx, s, connectMinionTargetArgs{TargetID: "t2", WaitSeconds: ptr(1)})
	if out := mustJSON(t, res.Payload); err != nil || !strings.Contains(out, targetWaitNote) {
		t.Errorf("an open that outlasts the wait: %v %s", err, out)
	}
}

// disconnect_minion_target says when core will open the connection again.
func TestDisconnectMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	w.outcome = models.TargetNotConnected
	res, err := handleDisconnectMinionTarget(ctx, s, disconnectMinionTargetArgs{TargetID: "t2"})
	if err != nil || strings.Contains(mustJSON(t, res.Payload), "opens it again") || !strings.Contains(res.Summary, "disconnected target 10.0.0.5:443") {
		t.Fatalf("%v %s", err, mustJSON(t, res.Payload))
	}
	w.targets["t2"].Policy = strPtr(models.PolicyAlways)
	res, err = handleDisconnectMinionTarget(ctx, s, disconnectMinionTargetArgs{TargetID: "t2"})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), "core opens it again (its policy is always): update_minion_target with policy manual keeps it closed") {
		t.Errorf("policy always: %v %s", err, mustJSON(t, res.Payload))
	}
}

// remove_minion_target answers the target, and says of its session that it
// stays and waits for a target.
func TestRemoveMinionTarget(t *testing.T) {
	s, w, ctx := newTargetWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	session := deref(w.targets["t1"].SessionID)
	res, err := handleRemoveMinionTarget(ctx, s, removeMinionTargetArgs{TargetID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"id":"t1","name":"https://app.example.com/x.php","removed":true,"sessionId":"`+session+`",`+
		`"notes":["its session stays, with its history, showing no target: tasks queued for it wait until add_minion_target with its session_id adds one to it"]`) {
		t.Errorf("%s", got)
	}
	if w.targets["t1"] != nil || res.OperationID == nil || !strings.Contains(res.Summary, "removed target") {
		t.Errorf("still there (%v), or misattributed: %q", w.targets["t1"], res.Summary)
	}
	res, err = handleRemoveMinionTarget(ctx, s, removeMinionTargetArgs{TargetID: "t2"})
	if got := mustJSON(t, res.Payload); err != nil || strings.Contains(got, "sessionId") || strings.Contains(got, "notes") {
		t.Errorf("a target with no session: %v %s", err, got)
	}
	if _, err := handleRemoveMinionTarget(ctx, s, removeMinionTargetArgs{TargetID: "t1"}); err == nil || !isRefusal(err) {
		t.Errorf("gone already: %v", err)
	}
}

// Through the transport, as an agent calls it: the SDK decodes the arguments
// (values as a free-form object, what is left out staying nil), the key's
// switches gate the call, and the refusal to call comes back as an error the
// model can act on.
func TestHandler_AddMinionTargetDecodesItsArguments(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	base, w, _ := newBuildWorldOf(t, key.UserID, models.OperationRoleOperator, true)
	tw := &targetWorld{opID: w.opID, outcome: models.TargetUnreachable, targets: map[string]*model.MinionTarget{}}
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: base.deps.OperationRepo, Builds: w, MinionTargets: tw})
	t.Cleanup(s.Close)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/mcp", func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}, s.Handler())
	post(t, r, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},`+
		`"clientInfo":{"name":"test","version":"1"}}}`)
	call := func(args string) string {
		return strings.ReplaceAll(post(t, r, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"add_minion_target","arguments":`+
			args+`}}`).Body.String(), "\\", "")
	}
	args := `{"build_id":"b1","conn":2,"values":{"url":"https://app.example.com/x.php","host_header":""},"wait_seconds":1}`

	// A key that may write but not run commands cannot make core call a target.
	out := call(args)
	if !strings.Contains(out, `"isError":true`) || !strings.Contains(out, "makes core call it") || len(tw.calls) != 0 {
		t.Fatalf("a key without commands: %s (%v)", out, tw.calls)
	}

	key.AllowCommands = true
	out = call(args)
	if strings.Contains(out, `"isError":true`) || !strings.Contains(out, `"state":"unreachable"`) || !strings.Contains(out, `"note":"core calls it again at nextCallAt`) {
		t.Fatalf("%s", out)
	}
	if got := tw.got; valuesOf(got.Values)["url"] != "https://app.example.com/x.php" || valuesOf(got.Values)["host_header"] != "" ||
		got.Retries != nil || got.Policy != nil || got.DelegateID != nil || tw.gotSession != nil {
		t.Errorf("what the resolver was given: %+v", got)
	}
}
