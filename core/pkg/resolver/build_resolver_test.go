package resolver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func TestConnectionInputs(t *testing.T) {
	name, note := "edge", "EU front"
	got, err := connectionInputs(context.Background(), []*model.BuildConnectionInput{
		{ModuleName: "http", Name: &name, Description: &note, Settings: map[string]any{"base_url": "https://a.example.com"}, Values: map[string]any{"method": "GET"}},
		{ModuleName: "http"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c := got[0]; c.ModuleName != "http" || c.Name != "edge" || c.Description != "EU front" ||
		c.Settings["base_url"] != "https://a.example.com" || c.Values["method"] != "GET" {
		t.Errorf("connection = %+v", c)
	}
	if c := got[1]; c.ModuleName != "http" || c.Name != "" || c.Description != "" || c.Settings != nil || c.Values != nil {
		t.Errorf("bare connection = %+v", c)
	}
	for _, in := range []*model.BuildConnectionInput{{ModuleName: "http", Settings: "x"}, {ModuleName: "http", Values: []any{}}} {
		if _, err := connectionInputs(context.Background(), []*model.BuildConnectionInput{in}); err == nil {
			t.Errorf("%+v was taken", in)
		}
	}
}

func TestToBuildModelConnectionDescriptions(t *testing.T) {
	b := &models.Build{Connections: models.BuildConnections{Items: make([]protocol.BuildConnection, 3)}}
	if d := toBuildModel(b).ConnectionDescriptions; len(d) != 3 || d[0] != "" {
		t.Errorf("without notes: %q", d)
	}
	b.Description = "a dry run"
	if d := toBuildModel(b).Description; d != "a dry run" {
		t.Errorf("description %q", d)
	}
	b.ConnectionDescriptions = []string{"EU front", "", "fallback"}
	if d := toBuildModel(b).ConnectionDescriptions; len(d) != 3 || d[0] != "EU front" || d[2] != "fallback" {
		t.Errorf("notes: %q", d)
	}
}

func TestToBuildModelStages(t *testing.T) {
	started := time.Date(2026, 10, 27, 9, 0, 10, 250_000_000, time.UTC)
	b := &models.Build{
		State: models.BuildStateBuilding, CreatedAt: started.Add(-10 * time.Second), StartedAt: &started,
		Plan:        []models.BuildPlanStep{{ID: "render", Label: "Render"}, {ID: "upload", Label: "Upload"}},
		StepReports: map[string]models.BuildStepReport{"render": {StartedAt: started, Message: "1 of 3"}},
	}
	st := toBuildModel(b).Stages
	if len(st) != 4 || st[0].ID != "core.queue" || !st[0].Core || st[1].ID != "render" || st[1].Core ||
		st[1].State != "RUNNING" || *st[1].Message != "1 of 3" || *st[1].StartedAt != "2026-10-27T09:00:10.25Z" ||
		st[1].FinishedAt != nil || st[2].Message != nil || st[3].State != "PENDING" {
		t.Errorf("stages %+v %+v", st[1], st[3])
	}
}

func TestToBuildSchemaModelCommands(t *testing.T) {
	s := &protocol.BuildSchema{
		Targets: []protocol.BuildTarget{{ID: "exe"}, {ID: "shellcode"}},
		Commands: []protocol.BuildCommand{
			{ID: "sleep", Required: true, Params: []protocol.FieldSpec{{Key: "interval", Type: protocol.FieldDuration, Label: "Interval"}}},
			{ID: "screenshot", Label: "Screenshot", Default: true, Targets: []string{"exe"}},
		},
	}
	cs := toBuildSchemaModel(s).Commands
	if len(cs) != 2 {
		t.Fatalf("commands %+v", cs)
	}
	// A command without targets is every target's; the list names them.
	if c := cs[0]; c.ID != "sleep" || c.Label != "sleep" || !c.Required || c.Default ||
		len(c.Targets) != 2 || c.Targets[1] != "shellcode" || len(c.Params) != 1 || c.Params[0].Key != "interval" {
		t.Errorf("sleep = %+v", c)
	}
	if c := cs[1]; c.Label != "Screenshot" || !c.Default || len(c.Targets) != 1 || c.Targets[0] != "exe" ||
		c.Params == nil {
		t.Errorf("screenshot = %+v", c)
	}
	if got := toBuildSchemaModel(&protocol.BuildSchema{}).Commands; got == nil {
		t.Error("no commands: nil, want an empty list")
	}
}

func TestToBuildCommandModelRowActions(t *testing.T) {
	cmd := protocol.BuildCommand{
		ID:     "audio_inputs",
		Result: protocol.ResultTable,
		RowActions: []protocol.TableRowAction{
			{
				ID:      "listen",
				Label:   "Listen",
				Command: "microphone",
				Params: []protocol.TableRowParam{
					{Param: "device", Columns: []string{"name", "input"}},
					{Param: "rate", Column: "rate"},
				},
			},
		},
	}
	schema := protocol.BuildSchema{Targets: []protocol.BuildTarget{{ID: "exe"}}}
	got := toBuildCommandModel(schema, cmd)
	if len(got.RowActions) != 1 {
		t.Fatalf("rowActions = %+v", got.RowActions)
	}
	ra := got.RowActions[0]
	if ra.ID != "listen" || ra.Label != "Listen" || ra.Command != "microphone" || ra.Mode != protocol.RowActionPrefill {
		t.Errorf("rowAction = %+v", ra)
	}
	if len(ra.Params) != 2 || ra.Params[0].Param != "device" || len(ra.Params[0].Columns) != 2 ||
		ra.Params[0].Columns[0] != "name" || ra.Params[0].Columns[1] != "input" ||
		ra.Params[1].Param != "rate" || len(ra.Params[1].Columns) != 1 || ra.Params[1].Columns[0] != "rate" {
		t.Errorf("rowAction.Params = %+v", ra.Params)
	}
	empty := toBuildCommandModel(schema, protocol.BuildCommand{ID: "sleep"})
	if empty.RowActions == nil || len(empty.RowActions) != 0 {
		t.Errorf("empty rowActions = %#v, want empty non-nil slice", empty.RowActions)
	}
}

// A factory's error codes go out as declared, in its order; none is an
// empty list.
func TestToBuildSchemaModelErrorCodes(t *testing.T) {
	s := &protocol.BuildSchema{ErrorCodes: []protocol.ErrorCode{
		{Code: 5, Label: "No connection it can use", Description: "Build it with an http or tcp connection."},
		{Code: 3, Label: "Its config does not read"},
	}}
	got := toBuildSchemaModel(s).ErrorCodes
	if len(got) != 2 || got[0].Code != 5 || got[0].Label != "No connection it can use" || got[0].Description == nil ||
		*got[0].Description != "Build it with an http or tcp connection." || got[1].Code != 3 || got[1].Description != nil {
		t.Errorf("error codes %+v", got)
	}
	if got := toBuildSchemaModel(&protocol.BuildSchema{}).ErrorCodes; got == nil || len(got) != 0 {
		t.Errorf("no error codes: %#v, want an empty list", got)
	}
}

func TestToBuildModelCommands(t *testing.T) {
	if c := toBuildModel(&models.Build{}).Commands; c == nil || len(c) != 0 {
		t.Errorf("a build without commands: %#v, want an empty list", c)
	}
	if c := toBuildModel(&models.Build{Commands: []string{"sleep", "exit"}}).Commands; len(c) != 2 || c[1] != "exit" {
		t.Errorf("commands %v", c)
	}
}

// A read-only agent key queues no build; one that allows writes does, as the
// operator it acts for.
func TestBuildWritesTakeAKeyThatAllowsWrites(t *testing.T) {
	caller, opID := uuid.New(), uuid.New()
	queued := 0
	manager := &fakeBuildWrites{queue: func() { queued++ }}
	opRepo := &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		return memberOp(id, caller, models.OperationRoleOperator), nil
	}}
	r := NewBuildResolver(manager, opRepo)
	agentCtx := func(allowWrites bool) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
			UserID: caller.String(),
			Agent:  &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleOperator, AllowWrites: allowWrites, OperationScopes: []uuid.UUID{opID}},
		})
	}

	if _, err := r.CreateBuild(agentCtx(false), opID.String(), model.BuildInput{Values: map[string]any{}}); err == nil || queued != 0 {
		t.Errorf("a read-only agent key queued a build: %v (queued %d)", err, queued)
	}
	if _, err := r.CreateBuild(agentCtx(true), opID.String(), model.BuildInput{Values: map[string]any{}}); err != nil || queued != 1 {
		t.Errorf("agent key with writes: %v (queued %d)", err, queued)
	}
}

// fakeBuildWrites is the BuildManager the agent-write test needs: it counts
// the builds queued and answers nothing else.
type fakeBuildWrites struct {
	BuildManager
	queue func()
}

func (f *fakeBuildWrites) CreateBuild(context.Context, uuid.UUID, builds.BuildInput) (*models.Build, error) {
	f.queue()
	return &models.Build{}, nil
}

type fakeRecipeManager struct {
	BuildManager
	recipes map[uuid.UUID]*models.BuildRecipe
	ran     int
}

func (f *fakeRecipeManager) Recipes(_ context.Context, _ string) ([]models.BuildRecipe, error) {
	var out []models.BuildRecipe
	for _, rec := range f.recipes {
		out = append(out, *rec)
	}
	return out, nil
}

func (f *fakeRecipeManager) Recipe(_ context.Context, id string) (*models.BuildRecipe, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, builds.ErrRecipeNotFound
	}
	rec, ok := f.recipes[uid]
	if !ok {
		return nil, builds.ErrRecipeNotFound
	}
	return rec, nil
}

func (f *fakeRecipeManager) CreateRecipe(_ context.Context, in builds.RecipeInput) (*models.BuildRecipe, error) {
	id := uuid.New()
	now := time.Now().UTC()
	rec := &models.BuildRecipe{
		RecipeID:      id,
		Name:          in.Name,
		Description:   in.Description,
		Nodes:         in.Nodes,
		Edges:         in.Edges,
		OwnerUserID:   in.OwnerUserID,
		OwnerUsername: in.OwnerUsername,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	f.recipes[id] = rec
	return rec, nil
}

func (f *fakeRecipeManager) UpdateRecipe(_ context.Context, id string, in builds.RecipeInput) (*models.BuildRecipe, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, builds.ErrRecipeNotFound
	}
	rec, ok := f.recipes[uid]
	if !ok {
		return nil, builds.ErrRecipeNotFound
	}
	rec.Name = in.Name
	rec.Description = in.Description
	rec.Nodes = in.Nodes
	rec.Edges = in.Edges
	rec.UpdatedAt = time.Now().UTC()
	return rec, nil
}

func (f *fakeRecipeManager) DeleteRecipe(_ context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return builds.ErrRecipeNotFound
	}
	if _, ok := f.recipes[uid]; !ok {
		return builds.ErrRecipeNotFound
	}
	delete(f.recipes, uid)
	return nil
}

func (f *fakeRecipeManager) RunRecipe(_ context.Context, op uuid.UUID, in builds.RunRecipeInput) (*builds.RunRecipeResult, error) {
	f.ran++
	now := time.Now().UTC()
	bundle := &models.Build{
		BuildID:     uuid.New(),
		OperationID: op,
		Description: in.Description,
		ModuleName:  "crate",
		Target:      "zip",
		Kind:        protocol.BuildKindBundle,
		Platform:    "any/any",
		State:       models.BuildStateBuilding,
		RecipeSnapshot: &models.BuildRecipeSnapshot{
			RecipeID:   in.RecipeID,
			RecipeName: "Saved Recipe",
			Nodes:      in.Nodes,
			Edges:      in.Edges,
		},
		CreatedAt: now,
		Deadline:  now.Add(time.Minute),
	}
	return &builds.RunRecipeResult{BundleBuild: bundle}, nil
}

func TestBuildRecipePermissionsAndRun(t *testing.T) {
	viewerID, operatorID, otherOperatorID, adminID, opID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	mgr := &fakeRecipeManager{recipes: map[uuid.UUID]*models.BuildRecipe{}}
	opRepo := &mockOpRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			return models.Operation{
				OperationID: id,
				Members: []models.OperationMember{
					{UserID: viewerID, Role: models.OperationRoleViewer},
					{UserID: operatorID, Role: models.OperationRoleOperator},
					{UserID: otherOperatorID, Role: models.OperationRoleOperator},
				},
			}, nil
		},
		findByMemberIDFn: func(_ context.Context, userID uuid.UUID) ([]models.Operation, error) {
			switch userID {
			case viewerID:
				return []models.Operation{memberOp(opID, viewerID, models.OperationRoleViewer)}, nil
			case operatorID:
				return []models.Operation{memberOp(opID, operatorID, models.OperationRoleOperator)}, nil
			case otherOperatorID:
				return []models.Operation{memberOp(opID, otherOperatorID, models.OperationRoleOperator)}, nil
			default:
				return nil, nil
			}
		},
	}
	r := NewBuildResolver(mgr, opRepo)

	ctxFor := func(uid uuid.UUID, name string, roles ...string) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
			UserID:   uid.String(),
			Username: name,
			Roles:    roles,
		})
	}
	sampleInput := model.BuildRecipeInput{
		Name:  "Zip then Container",
		Nodes: []*model.BuildRecipeNodeInput{{ID: "b1", Kind: models.RecipeNodeKindBundle}},
		Edges: []*model.BuildRecipeEdgeInput{},
	}

	// Viewer cannot create a recipe.
	if _, err := r.CreateBuildRecipe(ctxFor(viewerID, "viewer", "user"), sampleInput); err == nil {
		t.Fatal("expected viewer CreateBuildRecipe to be forbidden")
	}

	// Operator can create a recipe.
	created, err := r.CreateBuildRecipe(ctxFor(operatorID, "alice", "user"), sampleInput)
	if err != nil {
		t.Fatalf("operator CreateBuildRecipe: %v", err)
	}
	if created.OwnerUsername != "alice" || created.Name != "Zip then Container" {
		t.Fatalf("unexpected created recipe: %+v", created)
	}

	// Another operator cannot edit or delete alice's recipe.
	if _, err := r.UpdateBuildRecipe(ctxFor(otherOperatorID, "bob", "user"), created.ID, sampleInput); err == nil {
		t.Fatal("expected non-owner UpdateBuildRecipe to be forbidden")
	}
	if _, err := r.DeleteBuildRecipe(ctxFor(otherOperatorID, "bob", "user"), created.ID); err == nil {
		t.Fatal("expected non-owner DeleteBuildRecipe to be forbidden")
	}

	// Owner can update, and viewer can read.
	updatedInput := sampleInput
	updatedInput.Name = "Renamed Recipe"
	if _, err := r.UpdateBuildRecipe(ctxFor(operatorID, "alice", "user"), created.ID, updatedInput); err != nil {
		t.Fatalf("owner UpdateBuildRecipe: %v", err)
	}
	listed, err := r.BuildRecipes(ctxFor(viewerID, "viewer", "user"), nil)
	if err != nil || len(listed) != 1 || listed[0].Name != "Renamed Recipe" {
		t.Fatalf("viewer BuildRecipes: %v, %+v", err, listed)
	}

	// Viewer cannot run recipe in operation; operator can.
	runIn := model.RunBuildRecipeInput{Description: "Run 1", RecipeID: &created.ID}
	if _, err := r.RunBuildRecipe(ctxFor(viewerID, "viewer", "user"), opID.String(), runIn); err == nil {
		t.Fatal("expected viewer RunBuildRecipe to be forbidden")
	}
	runRes, err := r.RunBuildRecipe(ctxFor(operatorID, "alice", "user"), opID.String(), runIn)
	if err != nil || runRes.BundleBuild == nil || runRes.BundleBuild.RecipeSnapshot == nil {
		t.Fatalf("operator RunBuildRecipe: %v, %+v", err, runRes)
	}

	// App admin can delete alice's recipe.
	deleted, err := r.DeleteBuildRecipe(ctxFor(adminID, "root", "admin"), created.ID)
	if err != nil || !deleted {
		t.Fatalf("admin DeleteBuildRecipe: %v, %v", err, deleted)
	}
}
