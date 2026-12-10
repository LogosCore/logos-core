package mcp

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"
)

// endpointWorld fakes the endpoint resolver: one operation with two http
// endpoints, the http channel kind, and what its writes were given.
type endpointWorld struct {
	resolver.IChannelEndpointResolver
	opID      uuid.UUID
	endpoints map[string]*model.ChannelEndpoint
	kinds     []*model.ChannelKind
	// what the last create sent.
	gotModule string
	got       model.ChannelEndpointInput
	// what the last update sent.
	gotID     string
	gotRev    int
	createErr error
}

func (w *endpointWorld) ChannelKinds(context.Context) ([]*model.ChannelKind, error) {
	return w.kinds, nil
}

func (w *endpointWorld) ChannelEndpoints(_ context.Context, _ string, search *string, moduleNames, kinds []string, first *int,
	_ *string, _ *int, _ *string) (*model.ChannelEndpointConnection, error) {
	var nodes []*model.ChannelEndpoint
	for _, e := range w.endpoints {
		if search != nil && !strings.Contains(strings.ToLower(e.Name), strings.ToLower(*search)) {
			continue
		}
		if len(moduleNames) > 0 && !containsFold(moduleNames, e.ModuleName) || len(kinds) > 0 && !containsFold(kinds, e.Kind) {
			continue
		}
		nodes = append(nodes, e)
	}
	// Edges alone, as the resolver answers: Nodes is a GraphQL field
	// resolver, so a tool reading it in-process would list nothing.
	edges := make([]*model.ChannelEndpointEdge, len(nodes))
	for i, n := range nodes {
		edges[i] = &model.ChannelEndpointEdge{Node: n, Cursor: "c-" + n.ID}
	}
	return &model.ChannelEndpointConnection{Edges: edges, TotalCount: len(nodes), PageInfo: &pagination.PageInfo{HasNextPage: len(nodes) > *first}}, nil
}

func (w *endpointWorld) ChannelEndpoint(_ context.Context, id string) (*model.ChannelEndpoint, error) {
	return w.endpoints[id], nil
}

func (w *endpointWorld) CreateChannelEndpoint(_ context.Context, _ string, moduleName string, input model.ChannelEndpointInput) (*model.ChannelEndpoint, error) {
	w.gotModule, w.got = moduleName, input
	if w.createErr != nil {
		return nil, w.createErr
	}
	e := &model.ChannelEndpoint{ID: uuid.NewString(), OperationID: w.opID.String(), Name: input.Name, Slug: input.Name, ModuleName: moduleName,
		Kind: input.Kind, SchemaVersion: 2, Values: input.Values, Revision: 1, CreatedBy: actor("alice"), UpdatedBy: actor("alice"),
		CreatedAt: "2026-12-09T11:00:00Z", UpdatedAt: "2026-12-09T11:00:00Z"}
	w.endpoints[e.ID] = e
	return e, nil
}

func (w *endpointWorld) UpdateChannelEndpoint(_ context.Context, id string, input model.ChannelEndpointInput, expectedRevision int) (*model.ChannelEndpoint, error) {
	w.gotID, w.got, w.gotRev = id, input, expectedRevision
	e := *w.endpoints[id]
	e.Name, e.Kind, e.Values, e.Description = input.Name, input.Kind, input.Values, input.Description
	return &e, nil
}

func actor(name string) *model.ModuleActor {
	return &model.ModuleActor{Type: "user", ID: "u1", Name: strPtr(name)}
}

func httpChannelKind() *model.ChannelKind {
	return &model.ChannelKind{ModuleName: "http", Schema: &model.ModuleConnectionSchema{Version: 2, Kinds: []*model.ModuleConnectionKind{
		{Kind: "reverse-call", Summary: []string{"base_url", "method"}, Fields: []*model.ModuleField{
			{Key: "base_url", Type: "url", Label: "Base URL", Required: true},
			{Key: "method", Type: "enum", Label: "Method", Default: "GET", Options: []*model.ModuleEnumOption{{Value: "GET"}, {Value: "POST", Label: strPtr("the post one")}}},
			{Key: "password", Type: "secret", Label: "Password"},
		}},
		{Kind: "bind-persistent", Agentless: true, Target: []*model.ModuleField{{Key: "address", Type: "string", Label: "Address", Required: true}}},
	}}}
}

func newEndpointWorld(t *testing.T, role models.OperationRole, allowWrites bool) (*Server, *endpointWorld, context.Context) {
	t.Helper()
	owner, opID := uuid.New(), uuid.New()
	w := &endpointWorld{opID: opID, kinds: []*model.ChannelKind{httpChannelKind()}, endpoints: map[string]*model.ChannelEndpoint{
		"e1": {ID: "e1", OperationID: opID.String(), Name: "Edge EU", Slug: "edge-eu", Description: strPtr("the EU front"), ModuleName: "http",
			Kind: "reverse-call", SchemaVersion: 1, SchemaChanged: true, Values: map[string]any{"base_url": "https://edge.example.com"}, Problems: []*model.ChannelEndpointProblem{
				{Key: strPtr("base_url"), Message: "not a URL"}}, Revision: 3, CreatedBy: actor("alice"), UpdatedBy: actor("bob"),
			CreatedAt: "2026-12-09T09:00:00Z", UpdatedAt: "2026-12-09T10:00:00Z"},
		"e2": {ID: "e2", OperationID: opID.String(), Name: "Edge US", Slug: "edge-us", ModuleName: "http", Kind: "reverse-persistent",
			SchemaVersion: 2, Values: map[string]any{"base_url": "https://us.example.com"}, Revision: 1, CreatedBy: actor("alice"), UpdatedBy: actor("alice")},
	}}
	op := models.Operation{OperationID: opID, Members: []models.OperationMember{{UserID: owner, Role: models.OperationRoleOperator}}}
	s := &Server{deps: Deps{Endpoints: w, OperationRepo: memberOps{byID: map[uuid.UUID]models.Operation{opID: op}}, Logger: zap.NewNop()}}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(), Username: "alice",
		Agent: &gqlctx.AgentInfo{MaxRole: role, AllowWrites: allowWrites}})
	return s, w, ctx
}

// memberOps answers the operations it holds, whoever asks for them, so a
// key outside its owner's membership is refused by the role check and not by
// a missing record.
type memberOps struct {
	repository.IOperationRepository
	byID map[uuid.UUID]models.Operation
}

func (m memberOps) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if op, ok := m.byID[id]; ok {
		return op, nil
	}
	return models.Operation{}, errors.New("operation not found")
}

// find_endpoints lists compact rows with what tells an endpoint it can no
// longer be used: its problems.
func TestFindEndpoints(t *testing.T) {
	s, w, ctx := newEndpointWorld(t, models.OperationRoleViewer, false)
	res, err := handleFindEndpoints(ctx, s, findEndpointsArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"name":"Edge EU","slug":"edge-eu","description":"the EU front","channelKind":"http","kind":"reverse-call","schemaVersion":1,"schemaChanged":true`,
		`"values":{"base_url":"https://edge.example.com"},"problems":["base_url: not a URL"],"revision":3,"createdBy":"alice","updatedBy":"bob"`,
		`"name":"Edge US"`, `"returned":2`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	res, err = handleFindEndpoints(ctx, s, findEndpointsArgs{OperationID: w.opID.String(), Search: "us", Kinds: []string{"reverse-persistent"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"name":"Edge US"`) || strings.Contains(got, "Edge EU") {
		t.Errorf("filtered: %s", got)
	}
	res, err = handleFindEndpoints(ctx, s, findEndpointsArgs{OperationID: w.opID.String(), Search: "nowhere"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"notes":["no endpoint matches"]`) {
		t.Errorf("nothing matches: %s", got)
	}
}

// A page cut to the budget goes on after the last row shown: the resolver's
// cursor is after the rows it read, and here (its last page) there is none.
func TestFindEndpointsCutPageCursor(t *testing.T) {
	s, w, ctx := newEndpointWorld(t, models.OperationRoleViewer, false)
	for i := 0; i < 40; i++ {
		id := "big-" + strings.Repeat("0", 2-len(strconv.Itoa(i))) + strconv.Itoa(i)
		w.endpoints[id] = &model.ChannelEndpoint{ID: id, OperationID: w.opID.String(), Name: id, Slug: id, ModuleName: "http", Kind: "reverse-call",
			Values: map[string]any{"headers": strings.Repeat("h", 3000)}, CreatedBy: actor("alice"), UpdatedBy: actor("alice")}
	}
	res, err := handleFindEndpoints(ctx, s, findEndpointsArgs{OperationID: w.opID.String(), Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	p := res.Payload.(page[endpointView])
	if p.Returned == 0 || p.Returned >= len(w.endpoints) || p.NextCursor != "c-"+p.Items[p.Returned-1].ID {
		t.Errorf("%d of %d shown, next from %q", p.Returned, len(w.endpoints), p.NextCursor)
	}
}

// cursorAfter keeps the resolver's cursor for a whole page, and passes a
// first row too large to show alone.
func TestCursorAfter(t *testing.T) {
	cursors := []string{"a", "b", "c"}
	for _, c := range []struct {
		kept       int
		next, want string
	}{{3, "z", "z"}, {3, "", ""}, {2, "z", "b"}, {1, "", "a"}, {0, "z", "a"}} {
		if got := cursorAfter(cursors, c.kept, c.next); got != c.want {
			t.Errorf("%d kept, next %q: %q, want %q", c.kept, c.next, got, c.want)
		}
	}
	if got := cursorAfter(nil, 0, "z"); got != "z" {
		t.Errorf("no rows: %q", got)
	}
}

// get_endpoint reads one in the same shape, and says of a missing one that
// it is missing (a 404 over HTTP, a refusal over MCP).
func TestGetEndpoint(t *testing.T) {
	s, w, ctx := newEndpointWorld(t, models.OperationRoleViewer, false)
	res, err := handleGetEndpoint(ctx, s, getEndpointArgs{EndpointID: "e1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"id":"e1","name":"Edge EU"`) || res.OperationID == nil || *res.OperationID != w.opID {
		t.Fatalf("%s %v", got, res.OperationID)
	}
	_, err = handleGetEndpoint(ctx, s, getEndpointArgs{EndpointID: "nope"})
	var missing httpNotFound
	if err == nil || !isRefusal(err) || !errors.As(err, &missing) {
		t.Fatalf("a missing endpoint: %v", err)
	}
}

// list_channel_kinds names the kinds to choose from, and with one gives the
// fields its values follow.
func TestListChannelKinds(t *testing.T) {
	s, _, ctx := newEndpointWorld(t, models.OperationRoleViewer, false)
	res, err := handleListChannelKinds(ctx, s, listChannelKindsArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"channelKinds":[{"channel":"http","version":2,"kinds":[{"kind":"reverse-call","summary":["base_url","method"]},{"kind":"bind-persistent","agentless":true}]}]`) {
		t.Errorf("the list names the kinds and no fields: %s", got)
	}

	res, err = handleListChannelKinds(ctx, s, listChannelKindsArgs{ChannelKind: "HTTP"})
	if err != nil {
		t.Fatal(err)
	}
	got = mustJSON(t, res.Payload)
	for _, want := range []string{`"kind":"reverse-call","summary":["base_url","method"],"fields":[{"key":"base_url","label":"Base URL","type":"url","required":true}`,
		`{"key":"method","label":"Method","type":"enum","default":"GET","options":["GET","POST (the post one)"]},{"key":"password","label":"Password","type":"secret"}`,
		`"kind":"bind-persistent","agentless":true,"targetFields":[{"key":"address","label":"Address","type":"string","required":true}]`,
		"create_endpoint and update_endpoint take values by these keys"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	res, err = handleListChannelKinds(ctx, s, listChannelKindsArgs{ChannelKind: "http", Kind: "bind-persistent"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); strings.Contains(got, "reverse-call") || !strings.Contains(got, `"address"`) {
		t.Errorf("one connection kind: %s", got)
	}
	for _, bad := range []listChannelKindsArgs{{ChannelKind: "tcp"}, {ChannelKind: "http", Kind: "bind-call"}} {
		if _, err := handleListChannelKinds(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

func TestCreateEndpoint(t *testing.T) {
	s, w, ctx := newEndpointWorld(t, models.OperationRoleOperator, true)
	res, err := handleCreateEndpoint(ctx, s, createEndpointArgs{OperationID: w.opID.String(), ChannelKind: "http", Kind: "reverse-call", Name: "Edge APAC",
		Description: "the APAC front", Values: map[string]any{"base_url": "https://apac.example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if w.gotModule != "http" || w.got.Name != "Edge APAC" || *w.got.Description != "the APAC front" || w.got.Slug != nil ||
		valuesOf(w.got.Values)["base_url"] != "https://apac.example.com" {
		t.Errorf("the resolver was given %+v", w.got)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"name":"Edge APAC"`) || !strings.Contains(got, `"revision":1`) {
		t.Errorf("%s", got)
	}

	if _, err := handleCreateEndpoint(ctx, s, createEndpointArgs{OperationID: w.opID.String(), ChannelKind: "http", Kind: "reverse-call"}); err == nil || !isRefusal(err) {
		t.Errorf("no name: %v", err)
	}

	// What does not fit the kind's schema comes back naming the field.
	w.createErr = &gqlerror.Error{Message: "the endpoint does not fit the channel's connection schema",
		Extensions: map[string]any{"code": apierr.CodeBadInput, "problems": []map[string]any{{"key": "base_url", "message": "not a URL"}, {"message": "and one more"}}}}
	_, err = handleCreateEndpoint(ctx, s, createEndpointArgs{OperationID: w.opID.String(), ChannelKind: "http", Kind: "reverse-call", Name: "Broken"})
	if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), "base_url: not a URL; and one more") {
		t.Errorf("problems: %v", err)
	}
}

// update_endpoint sends what changes over what the record holds: the
// resolver's update takes the whole endpoint, values included.
func TestUpdateEndpoint(t *testing.T) {
	s, w, ctx := newEndpointWorld(t, models.OperationRoleOperator, true)

	if _, err := handleUpdateEndpoint(ctx, s, updateEndpointArgs{EndpointID: "e1"}); err == nil || !isRefusal(err) {
		t.Fatalf("nothing to change: %v", err)
	}
	if _, err := handleUpdateEndpoint(ctx, s, updateEndpointArgs{EndpointID: "e1", Description: strPtr("primary")}); err != nil {
		t.Fatal(err)
	}
	if w.gotID != "e1" || w.got.Name != "Edge EU" || w.got.Kind != "reverse-call" || *w.got.Description != "primary" ||
		valuesOf(w.got.Values)["base_url"] != "https://edge.example.com" || w.gotRev != 3 {
		t.Errorf("a description alone: %+v (revision %d)", w.got, w.gotRev)
	}

	if _, err := handleUpdateEndpoint(ctx, s, updateEndpointArgs{EndpointID: "e1", Kind: "reverse-persistent", Values: map[string]any{"base_url": "https://new.example.com"},
		ExpectedRevision: ptr(2), Slug: "edge"}); err != nil {
		t.Fatal(err)
	}
	if newValues := valuesOf(w.got.Values); w.got.Kind != "reverse-persistent" || len(newValues) != 1 || newValues["base_url"] != "https://new.example.com" ||
		w.gotRev != 2 || *w.got.Slug != "edge" {
		t.Errorf("what was sent replaced the record's: %+v (revision %d)", w.got, w.gotRev)
	}

	// "" clears the description.
	if _, err := handleUpdateEndpoint(ctx, s, updateEndpointArgs{EndpointID: "e2", Description: strPtr("")}); err != nil || w.got.Description == nil || *w.got.Description != "" {
		t.Errorf("an empty description clears it: %v %+v", err, w.got)
	}

	// A read-only key changes nothing: the dispatcher's gate, as for every write tool.
	readOnly, _, roCtx := newEndpointWorld(t, models.OperationRoleOperator, false)
	_, err := invoke(roCtx, readOnly, "update_endpoint", writeTool, updateEndpointArgs{EndpointID: "e1", Name: "Nope"}, handleUpdateEndpoint)
	if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), "read-only") {
		t.Errorf("a read-only key: %v", err)
	}

	// Another operation's endpoint is not the key's to change: the owner is
	// no member there.
	other := uuid.New()
	s.deps.OperationRepo = memberOps{byID: map[uuid.UUID]models.Operation{
		other: {OperationID: other, Members: []models.OperationMember{{UserID: uuid.New(), Role: models.OperationRoleOperator}}}}}
	s.deps.Endpoints = &endpointWorld{endpoints: map[string]*model.ChannelEndpoint{"x": {ID: "x", OperationID: other.String()}}}
	if _, err := handleUpdateEndpoint(ctx, s, updateEndpointArgs{EndpointID: "x", Name: "Nope"}); err == nil || !isRefusal(err) {
		t.Errorf("an endpoint of an operation the owner is not in: %v", err)
	}
}
