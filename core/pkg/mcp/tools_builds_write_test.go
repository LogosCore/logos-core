package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"
)

// create_build gives the resolver what the app's form gives it: every
// parameter as it was sent.
func TestCreateBuild(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	session := uuid.NewString()
	res, err := handleCreateBuild(ctx, s, createBuildArgs{
		OperationID: w.opID.String(), Factory: "bob", Description: "FS01 service exe", Target: "exe", Platform: "windows-amd64",
		Values:   map[string]any{"sleep": 30, "icon": "f1"},
		Commands: []string{"shell"},
		Connections: []buildConnectionArg{{Channel: "http", Kind: "reverse-call", Name: "edge-eu", Description: "the EU front",
			Settings: map[string]any{"base_url": "https://edge.example.com"}, Values: map[string]any{"beacon": "30s"},
			Failover: &connectionFailoverArg{Auto: ptr(false), FailAfter: ptr(3)}}},
		PersistedSession: session, Failover: &buildFailoverArg{Enabled: ptr(false)}, MaxTasks: ptr(0), Compression: ptr(false),
		UniqueErrorCodes: ptr(false), Instance: "bob-dev",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := w.got
	if got.Description != "FS01 service exe" || got.ModuleName != "bob" || got.Target != "exe" || deref(got.Platform) != "windows-amd64" ||
		len(got.Commands) != 1 || got.Commands[0] != "shell" {
		t.Errorf("the build: %+v", got)
	}
	if v := valuesOf(got.Values); v["sleep"] != 30 || v["icon"] != "f1" {
		t.Errorf("values: %v", got.Values)
	}
	if len(got.Connections) != 1 {
		t.Fatalf("connections: %+v", got.Connections)
	}
	c := got.Connections[0]
	settings, values, fo := settingsOf(c)
	if c.ModuleName != "http" || c.Kind == nil || *c.Kind != "reverse-call" || c.Name == nil || *c.Name != "edge-eu" ||
		c.Description == nil || *c.Description != "the EU front" || settings["base_url"] != "https://edge.example.com" ||
		values["beacon"] != "30s" || fo.Auto == nil || *fo.Auto || fo.FailAfter != 3 {
		t.Errorf("the connection: %+v", c)
	}
	// What was left out of the policy takes its default: only the key sent goes.
	if f, ok := got.Failover.(map[string]any); !ok || len(f) != 1 || f["enabled"] != false {
		t.Errorf("failover: %#v", got.Failover)
	}
	if got.PersistedSession == nil || *got.PersistedSession != session || got.NewPersistedSession != nil ||
		got.MaxTasks == nil || *got.MaxTasks != 0 || got.Compression == nil || *got.Compression ||
		got.UniqueErrorCodes == nil || *got.UniqueErrorCodes || got.Instance == nil || *got.Instance != "bob-dev" {
		t.Errorf("the rest: %+v", got)
	}
	if out := mustJSON(t, res.Payload); !strings.Contains(out, `"state":"QUEUED"`) || !strings.Contains(out, "Queued.") || res.OperationID == nil {
		t.Errorf("the answer: %s (%v)", out, res.OperationID)
	}

	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), Factory: "bob", Target: "exe", Platform: "windows-amd64",
		Instance: "auto"}); err != nil {
		t.Fatal(err)
	}
	if w.got.Instance != nil {
		t.Errorf(`"auto" is any instance: %+v`, w.got.Instance)
	}

	for _, bad := range []createBuildArgs{
		{OperationID: w.opID.String()},
		{OperationID: w.opID.String(), Factory: "bob", Target: "exe", Platform: "windows-amd64", Connections: []buildConnectionArg{{Kind: "reverse-call"}}},
		{OperationID: w.opID.String(), Factory: "bob", Target: "exe", Platform: "windows-amd64", PersistedSession: "not-an-id"},
	} {
		if _, err := handleCreateBuild(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}

	// What does not fit the factory's schema comes back naming the place.
	w.createErr = &gqlerror.Error{Message: "the build does not fit the factory's build schema", Extensions: map[string]any{
		"code": apierr.CodeBadInput, "problems": []map[string]any{{"key": "values.icon", "message": "a file is required"},
			{"key": "connections[0].settings.base_url", "message": "not a URL"}}}}
	_, err = handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), Factory: "bob", Target: "exe", Platform: "windows-amd64", Description: "x"})
	refusals(t, err, "values.icon: a file is required; connections[0].settings.base_url: not a URL")
}

// A read-only key queues nothing (the dispatcher's gate, as for every write
// tool), and a viewer-capped one is refused the operator's write.
func TestCreateBuild_Gates(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, false)
	args := createBuildArgs{OperationID: w.opID.String(), Factory: "bob", Target: "exe", Platform: "windows-amd64", Description: "x"}
	if _, err := invoke(ctx, s, "create_build", writeTool, args, handleCreateBuild); err == nil || !isRefusal(err) || !strings.Contains(err.Error(), "read-only") {
		t.Errorf("a read-only key: %v", err)
	}
	for _, c := range w.calls {
		if c == "create" {
			t.Error("the resolver was asked to queue a build for a read-only key")
		}
	}

	viewer, wv, vCtx := newBuildWorld(t, models.OperationRoleViewer, true)
	_, err := handleCreateBuild(vCtx, viewer, createBuildArgs{OperationID: wv.opID.String(), Factory: "bob", Target: "exe",
		Platform: "windows-amd64", Description: "x"})
	refusals(t, err, "forbidden")
}

// from_build is the app's "Build again": an earlier build's settings, with
// what is sent in place of them.
func TestCreateBuildAgain(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b1", Description: "again", Platform: "windows-386",
		Failover: &buildFailoverArg{FailAfter: ptr(20)}, NewPersistedSession: ptr(false), Instance: "auto"}); err != nil {
		t.Fatal(err)
	}
	got := w.got
	if got.Description != "again" || got.ModuleName != "bob" || got.Target != "exe" || deref(got.Platform) != "windows-386" ||
		strings.Join(got.Commands, ",") != "persist,shell,screenshot" {
		t.Errorf("the build: %+v", got)
	}
	if v := valuesOf(got.Values); v["sleep"] != 60 || v["icon"] != "f1" {
		t.Errorf("the earlier values: %v", got.Values)
	}
	if len(got.Connections) != 2 {
		t.Fatalf("connections: %+v", got.Connections)
	}
	c, d := got.Connections[0], got.Connections[1]
	settings, values, fo := settingsOf(c)
	if c.ModuleName != "http" || *c.Kind != "reverse-call" || *c.Name != "edge-eu" || *c.Description != "the EU front" ||
		settings["base_url"] != "https://edge.example.com" || values["beacon"] != "30s" || fo.FailAfter != 3 {
		t.Errorf("the first connection: %+v", c)
	}
	// A name the server gave is made again; no note is an empty one.
	_, empty, none := settingsOf(d)
	if d.Kind == nil || *d.Kind != "reverse-persistent" || d.Name != nil || d.Description != nil || d.Values == nil || len(empty) != 0 || d.Failover != nil || none.FailAfter != 0 {
		t.Errorf("the second connection: %+v", d)
	}
	if f, ok := got.Failover.(map[string]any); !ok || f["fail_after"] != 20 || f["enabled"] != true || f["wrap"] != true {
		t.Errorf("the policy, with what was sent over it: %#v", got.Failover)
	}
	if got.MaxTasks == nil || *got.MaxTasks != 8 || got.Compression == nil || !*got.Compression || got.UniqueErrorCodes == nil || !*got.UniqueErrorCodes ||
		got.Instance != nil || got.NewPersistedSession != nil || got.PersistedSession != nil {
		t.Errorf("the rest: %+v", got)
	}

	// A build that persisted a session is made again with a new one.
	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b1", Description: "again"}); err != nil {
		t.Fatal(err)
	}
	if w.got.NewPersistedSession == nil || !*w.got.NewPersistedSession || w.got.Instance == nil || *w.got.Instance != "bob-1" {
		t.Errorf("a new persisted session, and the instance it was pinned to: %+v", w.got)
	}

	// What is sent replaces the earlier lists outright.
	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b1", Description: "bare",
		Values: map[string]any{"sleep": 5}, Connections: []buildConnectionArg{}, Commands: []string{},
		PersistedSession: uuid.NewString()}); err != nil {
		t.Fatal(err)
	}
	if v := valuesOf(w.got.Values); len(v) != 1 || v["sleep"] != 5 || len(w.got.Connections) != 0 || len(w.got.Commands) != 0 ||
		w.got.NewPersistedSession != nil || w.got.PersistedSession == nil {
		t.Errorf("replaced: %+v", w.got)
	}

	refusals(t, func() error {
		_, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "nope", Description: "x"})
		return err
	}(),
		"build not found")

	// An earlier build of another operation names credentials and files that
	// are not this one's: it is not a source, though the key may read it.
	other := uuid.New()
	s.deps.OperationRepo.(memberOps).byID[other] = models.Operation{OperationID: other,
		Members: []models.OperationMember{{UserID: ownerOf(ctx), Role: models.OperationRoleOperator}}}
	w.builds["b9"] = &model.Build{ID: "b9", OperationID: other.String()}
	queued := strings.Count(strings.Join(w.calls, ","), "create")
	_, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b9", Description: "x"})
	refusals(t, err, "of another operation")
	if strings.Count(strings.Join(w.calls, ","), "create") != queued {
		t.Errorf("nothing is queued for a build of another operation: %v", w.calls)
	}
}

// Build again keeps an earlier build's compression turned off, as the app's
// form does (compression: build.compression != null): left out, the service
// would turn it on.
func TestCreateBuildAgainKeepsCompressionOff(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	w.builds["b1"].Compression = nil
	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b1", Description: "again"}); err != nil {
		t.Fatal(err)
	}
	if w.got.Compression == nil || *w.got.Compression {
		t.Errorf("compression off stays off: %v", w.got.Compression)
	}
	// What is sent replaces it.
	if _, err := handleCreateBuild(ctx, s, createBuildArgs{OperationID: w.opID.String(), FromBuild: "b1", Description: "again", Compression: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if w.got.Compression == nil || !*w.got.Compression {
		t.Errorf("compression sent: %v", w.got.Compression)
	}
}

// A search of spaces alone is no filter (the resolver trims it): it is
// refused, rather than deleting every build of the operation.
func TestDeleteBuildBlankSearch(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	before := len(w.calls)
	_, err := handleDeleteBuild(ctx, s, deleteBuildArgs{OperationID: w.opID.String(), Search: "   "})
	refusals(t, err, "give one of")
	if len(w.calls) != before {
		t.Errorf("nothing is deleted: %v", w.calls[before:])
	}
	// A search with words is a filter, as given.
	if _, err := handleDeleteBuild(ctx, s, deleteBuildArgs{OperationID: w.opID.String(), Search: " FS02 "}); err != nil || w.deletedMatching == nil {
		t.Errorf("a search: %v %+v", err, w.deletedMatching)
	}
	// A state in any case is the one the filter matches exactly.
	if _, err := handleDeleteBuild(ctx, s, deleteBuildArgs{OperationID: w.opID.String(), States: []string{"failed"}}); err != nil ||
		w.deletedMatching == nil || strings.Join(w.deletedMatching.States, ",") != "FAILED" {
		t.Errorf("a state: %v %+v", err, w.deletedMatching)
	}
}

// An operation's build files are listed in the budget: the newest that fit,
// the rest counted.
func TestListBuildFilesInBudget(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleViewer, false)
	for i := 0; i < 400; i++ {
		id := fmt.Sprintf("many-%03d", i)
		w.files[id] = &model.BuildFile{ID: id, OperationID: w.opID.String(), Name: fmt.Sprintf("%03d-%s.bin", i, strings.Repeat("n", 120)),
			Size: 1, Sha256: strings.Repeat("0", 64), UploadedBy: actor("alice"), CreatedAt: "2026-12-09T08:00:00Z"}
	}
	res, err := handleListBuildFiles(ctx, s, listBuildFilesArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(got) > MaxResponseBytes || !strings.Contains(got, fmt.Sprintf("of the %d build files are shown", len(w.files))) {
		t.Errorf("%d bytes, over the %d budget, or the cut unsaid: %.200s", len(got), MaxResponseBytes, got[max(0, len(got)-300):])
	}
}

// settingsOf reads a connection input's free-form parts as createBuild's
// resolver does.
func settingsOf(c *model.BuildConnectionInput) (map[string]any, map[string]any, protocol.ConnectionFailover) {
	fo, _ := c.Failover.(protocol.ConnectionFailover)
	return valuesOf(c.Settings), valuesOf(c.Values), fo
}

// ownerOf is the user an agent context acts for.
func ownerOf(ctx context.Context) uuid.UUID {
	return uuid.MustParse(gqlctx.AuthFromContext(ctx).UserID)
}

func TestCancelAndUpdateBuild(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	res, err := handleCancelBuild(ctx, s, cancelBuildArgs{BuildID: "b3"})
	if err != nil || w.calls[len(w.calls)-1] != "cancel" || res.OperationID == nil || *res.OperationID != w.opID {
		t.Fatalf("cancel: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"id":"b3"`) || !strings.Contains(got, `"state":"CANCELLED"`) {
		t.Errorf("%s", got)
	}
	res, err = handleUpdateBuild(ctx, s, updateBuildArgs{BuildID: "b1", Description: ptr("the service exe")})
	if err != nil || w.calls[len(w.calls)-1] != "describe" {
		t.Fatalf("update: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"description":"the service exe"`) {
		t.Errorf("%s", got)
	}
	res, err = handleUpdateBuild(ctx, s, updateBuildArgs{BuildID: "b1", AllowNewSessions: ptr(false)})
	if err != nil || w.calls[len(w.calls)-1] != "allowNewSessions" {
		t.Fatalf("disable new sessions: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"newSessionsDisabled":true`) {
		t.Errorf("%s", got)
	}
	res, err = handleUpdateBuild(ctx, s, updateBuildArgs{BuildID: "b1", AllowNewSessions: ptr(true)})
	if err != nil || w.calls[len(w.calls)-1] != "allowNewSessions" {
		t.Fatalf("re-enable new sessions: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); strings.Contains(got, `"newSessionsDisabled"`) {
		t.Errorf("expected newSessionsDisabled omitted when enabled: %s", got)
	}
	if _, err := handleUpdateBuild(ctx, s, updateBuildArgs{BuildID: "b1"}); err == nil || !isRefusal(err) {
		t.Errorf("empty update should be refused: %v", err)
	}
	_, err = handleCancelBuild(ctx, s, cancelBuildArgs{BuildID: "nope"})
	var missing httpNotFound
	if err == nil || !isRefusal(err) || !errors.As(err, &missing) {
		t.Errorf("a missing build: %v", err)
	}
	viewer, _, vCtx := newBuildWorld(t, models.OperationRoleViewer, true)
	_, err = handleCancelBuild(vCtx, viewer, cancelBuildArgs{BuildID: "b3"})
	refusals(t, err, "forbidden")
}

// delete_build takes one build, many, or a filter, and one of the three
// alone.
func TestDeleteBuild(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	opID := w.opID.String()

	res, err := handleDeleteBuild(ctx, s, deleteBuildArgs{BuildID: "b1"})
	if err != nil || w.calls[len(w.calls)-1] != "delete" || res.OperationID == nil {
		t.Fatalf("one: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"id":"b1"`) || !strings.Contains(got, "open sessions keep running") {
		t.Errorf("%s", got)
	}
	res, err = handleDeleteBuild(ctx, s, deleteBuildArgs{BuildID: "b1", ArtifactOnly: true})
	if err != nil || w.calls[len(w.calls)-1] != "deleteArtifact" {
		t.Fatalf("the artifact alone: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"artifact":{"filename":"bob.exe","size":204800,"sha256":"ABCDEF0123","deleted":true}`) || strings.Contains(got, "downloadUrl") {
		t.Errorf("%s", got)
	}

	if _, err := handleDeleteBuild(ctx, s, deleteBuildArgs{OperationID: opID, BuildIDs: []string{"b1", "b2"}}); err != nil ||
		strings.Join(w.deletedIDs, ",") != "b1,b2" || w.deletedMatching != nil {
		t.Errorf("many: %v %v %v", err, w.deletedIDs, w.deletedMatching)
	}
	res, err = handleDeleteBuild(ctx, s, deleteBuildArgs{OperationID: opID, States: []string{"FAILED"}, Factories: []string{"bob"}})
	if err != nil || w.deletedIDs != nil || w.deletedMatching == nil || strings.Join(w.deletedMatching.States, ",") != "FAILED" ||
		strings.Join(w.deletedMatching.ModuleNames, ",") != "bob" || w.deletedMatching.Search != nil {
		t.Errorf("a filter: %v %+v", err, w.deletedMatching)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"deleted":2`) || res.OperationID == nil {
		t.Errorf("%s", got)
	}

	many := make([]string, 501)
	for i := range many {
		many[i] = "b"
	}
	for _, bad := range []deleteBuildArgs{
		{},
		{BuildID: "b1", BuildIDs: []string{"b2"}},
		{BuildID: "b1", Search: "FS"},
		{BuildIDs: []string{"b1"}, States: []string{"FAILED"}},
		{ArtifactOnly: true},
		{BuildIDs: many},
		{OperationID: opID, States: []string{"done"}},
	} {
		if _, err := handleDeleteBuild(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	before := len(w.calls)
	_, err = handleDeleteBuild(ctx, s, deleteBuildArgs{BuildID: "nope", ArtifactOnly: true})
	if err == nil || !isRefusal(err) || len(w.calls) != before {
		t.Errorf("a missing build: %v (calls %v)", err, w.calls[before:])
	}
}

func TestBuildFiles(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	res, err := handleListBuildFiles(ctx, s, listBuildFilesArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"files":[{"id":"f1","name":"icon.ico","size":1024,"sha256":"00ff","mediaType":"image/vnd.microsoft.icon","uploadedBy":"alice","createdAt":"2026-12-09T08:00:00Z"}]`) {
		t.Errorf("%s", got)
	}
	w.files = map[string]*model.BuildFile{}
	res, err = handleListBuildFiles(ctx, s, listBuildFilesArgs{OperationID: w.opID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "POST /api/v1/mcp/build-files") {
		t.Errorf("none: %s", got)
	}

	w.files["f1"] = &model.BuildFile{ID: "f1", OperationID: w.opID.String(), Name: "icon.ico"}
	res, err = handleDeleteBuildFile(ctx, s, deleteBuildFileArgs{FileID: "f1"})
	if err != nil || w.calls[len(w.calls)-1] != "deleteFile" || res.OperationID == nil {
		t.Fatalf("delete: %v %v", err, w.calls)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"deleted":true,"fileId":"f1"`) {
		t.Errorf("%s", got)
	}
	_, err = handleDeleteBuildFile(ctx, s, deleteBuildFileArgs{FileID: "nope"})
	var missing httpNotFound
	if err == nil || !isRefusal(err) || !errors.As(err, &missing) {
		t.Errorf("a missing file: %v", err)
	}
	_, _, viewer := newBuildWorld(t, models.OperationRoleViewer, true)
	if _, err := handleDeleteBuildFile(viewer, s, deleteBuildFileArgs{FileID: "f1"}); err == nil || !isRefusal(err) {
		t.Errorf("a viewer-capped key: %v", err)
	}
}

// Through the transport, as an agent calls it: the SDK decodes the nested
// arguments into what the resolver takes (free-form objects, a connection's
// own settings, what is left out staying nil), and a build that does not fit
// the schema comes back as an error carrying its problems.
func TestHandler_CreateBuildDecodesItsArguments(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	base, w, _ := newBuildWorldOf(t, key.UserID, models.OperationRoleOperator, true)
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: base.deps.OperationRepo, Builds: w})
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

	// The tool's answer is JSON inside the protocol's JSON: its quotes are
	// escaped, so the escapes go before the answer is read.
	call := func(args string) string {
		return strings.ReplaceAll(post(t, r, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"create_build","arguments":`+
			args+`}}`).Body.String(), "\\", "")
	}
	out := call(`{"operation_id":"` + w.opID.String() + `","factory":"bob","description":"FS01 service exe","target":"exe","platform":"windows-amd64",
		"values":{"sleep":30},"commands":["shell"],"max_tasks":0,"compression":false,"instance":"bob-dev",
		"connections":[{"channel":"http","kind":"reverse-call","name":"edge-eu","settings":{"base_url":"https://edge.example.com"},
			"failover":{"auto":false}}]}`)
	if !strings.Contains(out, `"state":"QUEUED"`) || strings.Contains(out, `"isError":true`) {
		t.Fatalf("%s", out)
	}
	got := w.got
	settings, values, fo := settingsOf(got.Connections[0])
	if v := valuesOf(got.Values); v["sleep"] != float64(30) || len(got.Commands) != 1 || len(got.Connections) != 1 ||
		got.Connections[0].ModuleName != "http" || *got.Connections[0].Name != "edge-eu" || settings["base_url"] != "https://edge.example.com" ||
		len(values) != 0 || fo.Auto == nil || *fo.Auto || got.Failover != nil || *got.MaxTasks != 0 || *got.Compression == true ||
		*got.Instance != "bob-dev" || got.PersistedSession != nil || got.NewPersistedSession != nil {
		t.Errorf("what the resolver was given: %+v (%+v)", got, got.Connections[0])
	}

	w.createErr = &gqlerror.Error{Message: "the build does not fit the factory's build schema", Extensions: map[string]any{
		"code": apierr.CodeBadInput, "problems": []map[string]any{{"key": "platform", "message": "not one of the target's"}}}}
	out = call(`{"operation_id":"` + w.opID.String() + `","from_build":"b1","platform":"linux-arm64"}`)
	if !strings.Contains(out, `"isError":true`) || !strings.Contains(out, "platform: not one of the target's") {
		t.Errorf("a build that does not fit: %s", out)
	}
	if got := w.got; got.ModuleName != "bob" || got.Target != "exe" || deref(got.Platform) != "linux-arm64" || got.Description != "FS01 service exe" ||
		len(got.Connections) != 2 || *got.NewPersistedSession != true {
		t.Errorf("build again from the transport: %+v", got)
	}
}

func TestBundleInputFromBuildPreservesFilenamesAndRefusesRecipes(t *testing.T) {
	s, w, ctx := newBuildWorld(t, models.OperationRoleOperator, true)
	srcBuildID := "11111111-1111-4111-8111-111111111111"
	srcFileID := "22222222-2222-4222-8222-222222222222"

	w.builds["bundle-1"] = &model.Build{
		ID:          "bundle-1",
		OperationID: w.opID.String(),
		Description: "Wrapped archive",
		ModuleName:  "crate",
		Target:      "zip",
		Kind:        protocol.BuildKindBundle,
		Platform:    "any/any",
		State:       "SUCCEEDED",
		Values:      map[string]any{"archive_name": "drop"},
		Inputs: []*model.BuildInputRef{
			{Key: "items", Source: protocol.BuildInputSourceBuild, BuildID: &srcBuildID, Filename: "CustomApp.exe", Platform: "windows/amd64"},
			{Key: "items", Source: protocol.BuildInputSourceFile, FileID: &srcFileID, Filename: "ReadmeRenamed.txt", Platform: "any/any"},
		},
	}

	in, err := s.buildInput(ctx, w.opID, createBuildArgs{FromBuild: "bundle-1"})
	if err != nil {
		t.Fatalf("buildInput(from_build=bundle-1): %v", err)
	}
	rawInputs, _ := in.Inputs.(map[string]any)
	items, _ := rawInputs["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 items in inputs.items, got %+v", rawInputs)
	}
	bEntry, _ := items[0].(map[string]any)
	fEntry, _ := items[1].(map[string]any)
	if bEntry["build_id"] != srcBuildID || bEntry["filename"] != "CustomApp.exe" {
		t.Fatalf("expected build input with filename override, got %+v", bEntry)
	}
	if fEntry["file_id"] != srcFileID || fEntry["filename"] != "ReadmeRenamed.txt" {
		t.Fatalf("expected file input with filename override, got %+v", fEntry)
	}

	// Recipe-produced builds refuse single-step from_build cleanly.
	w.builds["recipe-bundle"] = &model.Build{
		ID:             "recipe-bundle",
		OperationID:    w.opID.String(),
		Description:    "Multi-step output",
		ModuleName:     "crate",
		Target:         "iso",
		Kind:           protocol.BuildKindBundle,
		Platform:       "any/any",
		State:          "SUCCEEDED",
		RecipeSnapshot: &model.BuildRecipeSnapshot{RecipeName: "EXE -> ZIP -> ISO"},
	}
	_, err = s.buildInput(ctx, w.opID, createBuildArgs{FromBuild: "recipe-bundle"})
	refusals(t, err, "multi-step build recipe")
}
