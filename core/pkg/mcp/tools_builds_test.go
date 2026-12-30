package mcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// buildWorld fakes the build resolver: one operation, the factory kind bob,
// four builds of it and a build file, and what its writes were given.
type buildWorld struct {
	resolver.IBuildResolver
	opID   uuid.UUID
	kinds  []*model.FactoryKind
	builds map[string]*model.Build
	files  map[string]*model.BuildFile
	logs   map[string]*model.BuildLog

	got             model.BuildInput
	calls           []string
	deletedIDs      []string
	deletedMatching *model.BuildMatchInput
	createErr       error
}

func (w *buildWorld) FactoryKinds(context.Context) ([]*model.FactoryKind, error) { return w.kinds, nil }

func (w *buildWorld) Build(_ context.Context, id string) (*model.Build, error) {
	return w.builds[id], nil
}

func (w *buildWorld) Builds(_ context.Context, _ string, search *string, states, moduleNames, targets, platforms, kinds, formats, traits []string, first *int,
	_ *string, _ *int, _ *string) (*model.BuildConnection, error) {
	var nodes []*model.Build
	for _, id := range []string{"b3", "b2", "b1"} { // newest first
		b := w.builds[id]
		if search != nil && !strings.Contains(strings.ToLower(b.Description+" "+b.Target+" "+b.ID), strings.ToLower(*search)) {
			continue
		}
		// States match as Mongo's $in does: exactly.
		if len(states) > 0 && !slices.Contains(states, b.State) || len(moduleNames) > 0 && !containsFold(moduleNames, b.ModuleName) {
			continue
		}
		if len(targets) > 0 && !containsFold(targets, b.Target) || len(platforms) > 0 && !containsFold(platforms, b.Platform) {
			continue
		}
		if len(kinds) > 0 && !containsFold(kinds, b.Kind) {
			continue
		}
		if len(formats) > 0 && (b.Artifact == nil || !containsFold(formats, b.Artifact.Format)) {
			continue
		}
		for _, tr := range traits {
			if b.Artifact == nil || !containsFold(b.Artifact.Traits, tr) {
				continue
			}
		}
		nodes = append(nodes, b)
	}
	// Edges alone, as the resolver answers (Nodes is a GraphQL field resolver).
	edges := make([]*model.BuildEdge, len(nodes))
	for i, n := range nodes {
		edges[i] = &model.BuildEdge{Node: n, Cursor: "c-" + n.ID}
	}
	return &model.BuildConnection{Edges: edges, TotalCount: len(nodes), PageInfo: &pagination.PageInfo{HasNextPage: len(nodes) > *first}}, nil
}

func (w *buildWorld) BuildLog(_ context.Context, id string, _ *int) (*model.BuildLog, error) {
	w.calls = append(w.calls, "log")
	return w.logs[id], nil
}

func (w *buildWorld) CreateBuild(_ context.Context, _ string, input model.BuildInput) (*model.Build, error) {
	w.calls, w.got = append(w.calls, "create"), input
	if w.createErr != nil {
		return nil, w.createErr
	}
	b := &model.Build{ID: "b4", OperationID: w.opID.String(), Description: input.Description, ModuleName: input.ModuleName,
		Target: input.Target, Platform: deref(input.Platform), State: models.BuildStateQueued, AllowNewSessions: true, CreatedBy: actor("alice")}
	w.builds[b.ID] = b
	return b, nil
}

func (w *buildWorld) CancelBuild(_ context.Context, id string) (*model.Build, error) {
	w.calls = append(w.calls, "cancel")
	b := *w.builds[id]
	b.State = models.BuildStateCancelled
	return &b, nil
}

func (w *buildWorld) UpdateBuildDescription(_ context.Context, id, description string) (*model.Build, error) {
	w.calls = append(w.calls, "describe")
	b := *w.builds[id]
	b.Description = description
	w.builds[id] = &b
	return &b, nil
}

func (w *buildWorld) SetBuildAllowNewSessions(_ context.Context, id string, allow bool) (*model.Build, error) {
	w.calls = append(w.calls, "allowNewSessions")
	b := *w.builds[id]
	b.AllowNewSessions = allow
	w.builds[id] = &b
	return &b, nil
}

func (w *buildWorld) DeleteBuild(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "delete")
	return true, nil
}

func (w *buildWorld) DeleteBuilds(_ context.Context, _ string, ids []string, matching *model.BuildMatchInput) (int, error) {
	w.calls, w.deletedIDs, w.deletedMatching = append(w.calls, "deleteMany"), ids, matching
	return 2, nil
}

func (w *buildWorld) DeleteBuildArtifact(_ context.Context, id string) (*model.Build, error) {
	w.calls = append(w.calls, "deleteArtifact")
	b := *w.builds[id]
	b.Artifact = &model.BuildArtifact{Filename: "bob.exe", Size: 204800, Sha256: "ABCDEF0123", Deleted: true}
	return &b, nil
}

func (w *buildWorld) BuildFiles(_ context.Context, _ string) ([]*model.BuildFile, error) {
	out := []*model.BuildFile{}
	for _, f := range w.files {
		out = append(out, f)
	}
	return out, nil
}

func (w *buildWorld) BuildFile(_ context.Context, id string) (*model.BuildFile, error) {
	return w.files[id], nil
}

func (w *buildWorld) DeleteBuildFile(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "deleteFile")
	return true, nil
}

// bobKind is a factory kind as the resolver maps it: two targets, four
// commands, http for a connection, every feature on.
func bobKind() *model.FactoryKind {
	schema := &model.BuildSchema{Version: 3, PersistedSessions: true, Failover: true, MaxTasks: true, Compression: []string{"deflate"},
		ErrorCodesPerBuild: true,
		Fields:             []*model.ModuleField{{Key: "sleep", Type: "int", Label: "Sleep", Default: 60, Min: 1, Max: 3600}},
		Channels: []*model.BuildChannel{{ModuleName: "http", Versions: []int{2}, Kinds: []*model.BuildChannelKind{
			{Kind: "reverse-call", Fields: []*model.ModuleField{{Key: "beacon", Type: "duration", Label: "Beacon", Default: "60s"}}}}}},
		Targets: []*model.BuildTarget{
			{ID: "exe", Label: "Executable", Format: "exe", Platforms: []string{"windows-amd64", "windows-386"},
				Fields: []*model.ModuleField{{Key: "icon", Type: "file", Label: "Icon", Accept: []string{".ico"}, MaxSize: int64(1 << 20)}}},
			{ID: "dll", Label: "Library", Format: "dll", Platforms: []string{"windows-amd64"}},
		},
		Commands: []*model.BuildCommand{
			{ID: "shell", Label: "Shell", Default: true, Targets: []string{"exe", "dll"}},
			{ID: "screenshot", Label: "Screenshot", Default: true, Targets: []string{"exe"}, Platforms: []string{"windows-amd64"}},
			{ID: "persist", Label: "Persist", Required: true, Targets: []string{"exe"}},
			{ID: "migrate", Label: "Migrate", Composite: true, Uses: []string{"shell"}, Targets: []string{"exe"}},
		},
		ErrorCodes: []*model.BuildErrorCode{{Code: 7, Label: "No server", Description: strPtr("It reached none of its connections"), Fixed: false}},
	}
	channels := func() []*model.BuildChannelVersions {
		return []*model.BuildChannelVersions{{ModuleName: "http", Versions: []int{2}, Kinds: []string{"reverse-call", "reverse-persistent"}}}
	}
	schema.Targets[0].Channels, schema.Targets[1].Channels = channels(), channels()
	dev := *schema
	dev.Version = 4
	return &model.FactoryKind{ModuleName: "bob", Schema: schema, Instances: []*model.FactoryInstance{
		{Instance: "bob-1", Version: "v1.0.0", Current: true, Schema: schema, SchemaVersion: 3},
		{Instance: "bob-dev", Version: "dev", Dev: true, Schema: &dev, SchemaVersion: 4},
	}}
}

func bobBuilds(opID uuid.UUID) map[string]*model.Build {
	http := func(name, kind string, params map[string]any) protocol.ChannelEndpointExport {
		return protocol.ChannelEndpointExport{Name: name, Channel: protocol.ExportChannel{ModuleName: "http", SchemaVersion: 2}, Kind: kind, Params: params}
	}
	return map[string]*model.Build{
		"b1": {ID: "b1", OperationID: opID.String(), Description: "FS01 service exe", ModuleName: "bob", Target: "exe", Platform: "windows-amd64",
			SchemaVersion: 3, Values: map[string]any{"sleep": 60, "icon": "f1"}, Commands: []string{"persist", "shell", "screenshot"},
			Connections: []protocol.BuildConnection{
				{Endpoint: http("edge-eu", "reverse-call", map[string]any{"base_url": "https://edge.example.com", "method": "GET"}),
					Values: map[string]any{"beacon": "30s"}, Failover: &protocol.ConnectionFailover{FailAfter: 3}},
				{Endpoint: http("http-2", "reverse-persistent", map[string]any{"base_url": "https://us.example.com"})},
			},
			ConnectionDescriptions: []string{"the EU front", ""},
			Failover:               protocol.BuildFailover{Enabled: true, FailAfter: 10, FailFor: "0s", Wrap: true, CyclePause: "5m", FailbackAfter: "1h"},
			MaxTasks:               ptr(8), Compression: strPtr("deflate"), UniqueErrorCodes: true,
			ErrorCodes:       []*model.BuildExitCode{{ExitCode: 212, Code: 7, Label: "No server", Description: strPtr("It reached none of its connections")}},
			PersistedSession: strPtr("s1"), PinnedInstance: strPtr("bob-1"), FactoryVersion: strPtr("v1.0.0"),
			State: models.BuildStateSucceeded, AllowNewSessions: true,
			Stages: []*model.BuildStage{
				{ID: "core.queue", Label: "Queue", Core: true, State: "SUCCEEDED"},
				{ID: "build", Label: "Build", State: "SUCCEEDED", Message: strPtr("linked")},
				{ID: "core.check", Label: "Check", Core: true, State: "SUCCEEDED"}},
			Artifact: &model.BuildArtifact{Filename: "bob.exe", Size: 204800, Sha256: "ABCDEF0123"}, Warnings: []string{"the icon is large"},
			Request:   strPtr(`{"build_id":"b1","config":{` + strings.Repeat(`"k":"v",`, 6000) + `"end":true}}`),
			CreatedBy: actor("alice"), CreatedAt: "2026-12-09T09:00:00Z", StartedAt: strPtr("2026-12-09T09:00:02Z"),
			FinishedAt: strPtr("2026-12-09T09:00:40Z"), Deadline: "2026-12-09T09:30:00Z"},
		"b2": {ID: "b2", OperationID: opID.String(), Description: "FS02 library", ModuleName: "bob", Target: "dll", Platform: "windows-amd64",
			State: models.BuildStateFailed, AllowNewSessions: true, Error: &model.BuildError{Code: "refused", Message: "the factory would not take it"},
			Stages:    []*model.BuildStage{{ID: "core.queue", Label: "Queue", Core: true, State: "SUCCEEDED"}, {ID: "build", Label: "Build", State: "FAILED"}},
			CreatedBy: actor("bob"), CreatedAt: "2026-12-09T10:00:00Z", FinishedAt: strPtr("2026-12-09T10:00:03Z"), Deadline: "2026-12-09T10:30:00Z"},
		"b3": {ID: "b3", OperationID: opID.String(), Description: "FS03 service exe", ModuleName: "bob", Target: "exe", Platform: "windows-386",
			State: models.BuildStateQueued, AllowNewSessions: true, CreatedBy: actor("alice"), CreatedAt: "2026-12-09T11:00:00Z", Deadline: "2026-12-09T11:30:00Z"},
	}
}

func newBuildWorld(t *testing.T, role models.OperationRole, allowWrites bool) (*Server, *buildWorld, context.Context) {
	t.Helper()
	return newBuildWorldOf(t, uuid.New(), role, allowWrites)
}

// newBuildWorldOf is the world for one owner: the operation they are an
// operator of, and a context an agent key of theirs acts through.
func newBuildWorldOf(t *testing.T, owner uuid.UUID, role models.OperationRole, allowWrites bool) (*Server, *buildWorld, context.Context) {
	t.Helper()
	opID := uuid.New()
	lines := make([]*model.BuildLogLine, 400)
	for i := range lines {
		lines[i] = &model.BuildLogLine{Step: strPtr("build"), Text: fmt.Sprintf("%03d %s", i, strings.Repeat("x", 90))}
	}
	w := &buildWorld{opID: opID, kinds: []*model.FactoryKind{bobKind()}, builds: bobBuilds(opID),
		files: map[string]*model.BuildFile{"f1": {ID: "f1", OperationID: opID.String(), Name: "icon.ico", Size: 1024, Sha256: "00ff",
			MediaType: strPtr("image/vnd.microsoft.icon"), UploadedBy: actor("alice"), CreatedAt: "2026-12-09T08:00:00Z"}},
		logs: map[string]*model.BuildLog{"b2": {Live: true, Lines: lines, Cursor: 40, More: true}}}
	op := models.Operation{OperationID: opID, Members: []models.OperationMember{{UserID: owner, Role: models.OperationRoleOperator}}}
	s := &Server{deps: Deps{Builds: w, OperationRepo: memberOps{byID: map[uuid.UUID]models.Operation{opID: op}}, Cache: newMemCache(), Logger: zap.NewNop()}}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(), Username: "alice",
		Agent: &gqlctx.AgentInfo{MaxRole: role, AllowWrites: allowWrites}})
	return s, w, ctx
}

func refusals(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), want) {
		t.Errorf("wanted a refusal with %q, got %v", want, err)
	}
}

// get_build_schema lists the kinds to choose from, and gives one's: its
// fields, the commands a target's builds may pick, and the factory's
// connection parameters.
func TestGetBuildSchema(t *testing.T) {
	s, _, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	res, err := handleGetBuildSchema(ctx, s, getBuildSchemaArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"factories":[{"factory":"bob","version":3,"persistedSessions":true,"failover":true,"maxTasks":true,"compression":["deflate"]`,
		`"targets":[{"id":"exe","label":"Executable","format":"exe","platforms":["windows-amd64","windows-386"],"channels":["http"]},{"id":"dll"`,
		`"instances":[{"instance":"bob-1","version":"v1.0.0","current":true},{"instance":"bob-dev","version":"dev","dev":true,"current":false}]`,
		"Call with factory"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	res, err = handleGetBuildSchema(ctx, s, getBuildSchemaArgs{Factory: "bob", Target: "exe"})
	if err != nil {
		t.Fatal(err)
	}
	got = mustJSON(t, res.Payload)
	for _, want := range []string{`"factory":"bob","version":3`,
		`"fields":[{"key":"sleep","label":"Sleep","type":"int","default":60,"min":1,"max":3600}]`,
		`"commands":[{"id":"shell","label":"Shell","default":true},{"id":"screenshot","label":"Screenshot","default":true,"platforms":["windows-amd64"]},` +
			`{"id":"persist","label":"Persist","required":true},{"id":"migrate","label":"Migrate","composite":true,"uses":["shell"]}]`,
		`"errorCodes":[{"code":7,"label":"No server","description":"It reached none of its connections"}]`,
		`"channels":[{"channel":"http","versions":[2],"kinds":[{"kind":"reverse-call","fields":[{"key":"beacon","label":"Beacon","type":"duration","default":"60s"}]}]}]`,
		`"icon"`, "a file field takes a build file's id"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	// Another target has its own commands: shell, and not the exe's.
	res, _ = handleGetBuildSchema(ctx, s, getBuildSchemaArgs{Factory: "bob", Target: "dll"})
	if got := mustJSON(t, res.Payload); strings.Count(got, `"id":"`) != 2 { // shell, and error code 7
		t.Errorf("the dll target's commands: %s", got)
	}
	// An instance's schema, which a build pinned to it follows.
	res, _ = handleGetBuildSchema(ctx, s, getBuildSchemaArgs{Factory: "bob", Instance: "bob-dev"})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"instance":"bob-dev","version":4`) {
		t.Errorf("the dev instance's schema: %s", got)
	}
	for _, bad := range []getBuildSchemaArgs{{Factory: "alice"}, {Factory: "bob", Target: "service"}, {Factory: "bob", Instance: "bob-9"}} {
		if _, err := handleGetBuildSchema(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

// find_builds lists compact rows; a succeeded one says where its artifact is
// fetched.
func TestFindBuilds(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	res, err := handleFindBuilds(ctx, s, findBuildsArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"id":"b3","description":"FS03 service exe","factory":"bob","target":"exe","platform":"windows-386","state":"QUEUED","createdBy":"alice"`,
		`"id":"b2","description":"FS02 library","factory":"bob","target":"dll","platform":"windows-amd64","state":"FAILED","error":{"code":"refused","message":"the factory would not take it"}`,
		`"id":"b1","description":"FS01 service exe","factory":"bob","target":"exe","platform":"windows-amd64","state":"SUCCEEDED","instance":"bob-1",` +
			`"artifact":{"filename":"bob.exe","size":204800,"sha256":"ABCDEF0123","downloadUrl":"/api/v1/mcp/builds/b1/artifact"}`,
		`"returned":3`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	res, err = handleFindBuilds(ctx, s, findBuildsArgs{OperationID: w.opID.String(), States: []string{"failed"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"id":"b2"`) {
		t.Errorf("by state: %s", got)
	}
	_, err = handleFindBuilds(ctx, s, findBuildsArgs{OperationID: w.opID.String(), States: []string{"done"}})
	refusals(t, err, `"done" is not a build state`)
	res, err = handleFindBuilds(ctx, s, findBuildsArgs{OperationID: w.opID.String(), Search: "nowhere"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"notes":["no build matches"]`) {
		t.Errorf("nothing matches: %s", got)
	}
}

// get_build is one build in full, its log kept to the result's budget.
func TestGetBuild(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	res, err := handleGetBuild(ctx, s, getBuildArgs{BuildID: "b1"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"finishedAt":"2026-12-09T09:00:40Z","schemaVersion":3,"currentStage":"Check"`,
		`"stages":[{"id":"core.queue","label":"Queue","state":"SUCCEEDED"},{"id":"build","label":"Build","state":"SUCCEEDED","message":"linked"},{"id":"core.check","label":"Check","state":"SUCCEEDED"}]`,
		`"commands":["persist","shell","screenshot"],"values":{"icon":"f1","sleep":60}`,
		`"connections":[{"channel":"http","kind":"reverse-call","name":"edge-eu","description":"the EU front","settings":{"base_url":"https://edge.example.com","method":"GET"},"values":{"beacon":"30s"},"failover":{"fail_after":3}},` +
			`{"channel":"http","kind":"reverse-persistent","name":"http-2","settings":{"base_url":"https://us.example.com"}}]`,
		`"failover":{"enabled":true,"failAfter":10,"failFor":"0s","wrap":true,"cyclePause":"5m","failbackAfter":"1h"},"maxTasks":8,"compression":"deflate","uniqueErrorCodes":true`,
		`"errorCodes":[{"exitCode":212,"code":7,"label":"No server","description":"It reached none of its connections"}],"persistedSession":"s1","pinnedInstance":"bob-1","factoryVersion":"v1.0.0"`,
		`"warnings":["the icon is large"]`,
		`"artifact":{"filename":"bob.exe","size":204800,"sha256":"ABCDEF0123","downloadUrl":"/api/v1/mcp/builds/b1/artifact"}`,
		"artifact.downloadUrl"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `"request"`) || strings.Contains(got, `"log"`) {
		t.Errorf("a succeeded build's log and request are not read unasked: %s", got)
	}

	// A failed build: its log, the end of it, and no artifact.
	res, err = handleGetBuild(ctx, s, getBuildArgs{BuildID: "b2"})
	if err != nil {
		t.Fatal(err)
	}
	view, ok := res.Payload.(*buildDetailView)
	if !ok || view.Log == nil {
		t.Fatalf("the log: %T", res.Payload)
	}
	if len(view.Log.Text) > maxBuildLogBytes || view.Log.LeftOut == 0 || !strings.HasSuffix(view.Log.Text, "399 "+strings.Repeat("x", 90)) ||
		view.Log.Cursor != 40 || !view.Log.More || !view.Log.Live {
		t.Errorf("the log's last lines within the budget: %d bytes, %d left out, cursor %d", len(view.Log.Text), view.Log.LeftOut, view.Log.Cursor)
	}
	if view.Artifact != nil || view.Error == nil || view.Error.Code != "refused" {
		t.Errorf("a failed build: %+v", view)
	}

	// The request only when asked, and its first part when it is long.
	res, err = handleGetBuild(ctx, s, getBuildArgs{BuildID: "b1", Request: true})
	if err != nil {
		t.Fatal(err)
	}
	view = res.Payload.(*buildDetailView)
	if len(view.Request) != maxBuildRequestBytes || !strings.Contains(strings.Join(view.Notes, " "), "build's JSON tab") {
		t.Errorf("the request: %d bytes, notes %v", len(view.Request), view.Notes)
	}
	if len(mustJSON(t, view)) > MaxResponseBytes {
		t.Errorf("get_build answered %d bytes, over the budget", len(mustJSON(t, view)))
	}

	// A queued build has no log to read.
	before := len(w.calls)
	if _, err := handleGetBuild(ctx, s, getBuildArgs{BuildID: "b3"}); err != nil {
		t.Fatal(err)
	}
	if reads := w.calls[before:]; len(reads) != 0 {
		t.Errorf("a queued build's log was read: %v", reads)
	}

	_, err = handleGetBuild(ctx, s, getBuildArgs{BuildID: "nope"})
	var missing httpNotFound
	if err == nil || !isRefusal(err) || !errors.As(err, &missing) {
		t.Fatalf("a missing build: %v", err)
	}
}

// A large record leaves less room for the log and the request: get_build
// stays in the budget as encoded, a request's escaped quotes included, and
// says the request was cut however far it was.
func TestGetBuildLargeRecordStaysInBudget(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	b := w.builds["b2"]
	// A record of 40 KB, and a request that is JSON text: each quote in it is
	// two bytes in the answer.
	b.Values = map[string]any{"blob": strings.Repeat("v", 40<<10)}
	b.Request = strPtr(`{"config":{` + strings.Repeat(`"k":"v",`, 2500) + `"end":true}}`)
	res, err := handleGetBuild(ctx, s, getBuildArgs{BuildID: "b2", Request: true})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(*buildDetailView)
	if n := len(mustJSON(t, view)); n > MaxResponseBytes {
		t.Errorf("get_build answered %d bytes, over the %d budget", n, MaxResponseBytes)
	}
	if len(view.Request) >= len(*b.Request) || !strings.Contains(strings.Join(view.Notes, " "), fmt.Sprintf("its first %d are shown", len(view.Request))) {
		t.Errorf("the request cut to %d of %d bytes, notes %v", len(view.Request), len(*b.Request), view.Notes)
	}
	if view.Log == nil || view.Log.LeftOut == 0 {
		t.Errorf("the log gives up its first lines: %+v", view.Log)
	}

	// A request that fits whole is shown whole, and not said to be cut.
	b.Values, b.Request = map[string]any{}, strPtr(`{"config":{"end":true}}`)
	res, err = handleGetBuild(ctx, s, getBuildArgs{BuildID: "b2", Request: true})
	if err != nil {
		t.Fatal(err)
	}
	view = res.Payload.(*buildDetailView)
	if view.Request != *b.Request || strings.Contains(strings.Join(view.Notes, " "), "are shown") {
		t.Errorf("a small request: %q, notes %v", view.Request, view.Notes)
	}
}
