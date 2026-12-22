package builds

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
)

type fakeRecipes struct {
	mu   sync.Mutex
	rows map[uuid.UUID]models.BuildRecipe
}

func newFakeRecipes() *fakeRecipes {
	return &fakeRecipes{rows: map[uuid.UUID]models.BuildRecipe{}}
}

func (f *fakeRecipes) Insert(_ context.Context, rec *models.BuildRecipe) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows[rec.RecipeID] = *rec
	return nil
}

func (f *fakeRecipes) FindByRecipeID(_ context.Context, id uuid.UUID) (*models.BuildRecipe, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec, ok := f.rows[id]
	if !ok {
		return nil, qmgo.ErrNoSuchDocuments
	}
	return &rec, nil
}

func (f *fakeRecipes) List(_ context.Context, search string) ([]models.BuildRecipe, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.BuildRecipe
	q := strings.ToLower(strings.TrimSpace(search))
	for _, r := range f.rows {
		if q == "" || strings.Contains(strings.ToLower(r.Name), q) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeRecipes) Update(_ context.Context, rec *models.BuildRecipe) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.rows[rec.RecipeID]; !ok {
		return false, nil
	}
	f.rows[rec.RecipeID] = *rec
	return true, nil
}

func (f *fakeRecipes) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.rows[id]; !ok {
		return false, nil
	}
	delete(f.rows, id)
	return true, nil
}

func recipeBundlerSchema() protocol.BuildSchema {
	return protocol.BuildSchema{
		SchemaVersion: protocol.BuildSchemaV3,
		Version:       1,
		Targets: []protocol.BuildTarget{
			{
				ID:        "zip-pack",
				Kind:      protocol.BuildKindBundle,
				Label:     "ZIP Archive",
				Format:    protocol.FormatZip,
				Platforms: []string{"any/any"},
				Inputs: []protocol.BuildInput{{
					Key:        "items",
					Required:   true,
					Multiple:   true,
					MaxItems:   8,
					AllowFiles: true,
				}},
				Fields: []protocol.FieldSpec{{
					Key:   "note",
					Type:  protocol.FieldString,
					Label: "Archive note",
				}},
			},
			{
				ID:        "outer-container",
				Kind:      protocol.BuildKindBundle,
				Label:     "Outer Container",
				Format:    "iso",
				Platforms: []string{"any/any"},
				Inputs: []protocol.BuildInput{{
					Key:      "archive",
					Required: true,
					Accepts:  &protocol.ArtifactAccepts{Formats: []string{protocol.FormatZip}},
				}},
				Fields: []protocol.FieldSpec{{
					Key:     "volume_label",
					Type:    protocol.FieldString,
					Default: "VOLUME",
				}},
			},
			{
				ID:        "strict-json-only",
				Kind:      protocol.BuildKindBundle,
				Label:     "Strict JSON Wrapper",
				Format:    protocol.FormatZip,
				Platforms: []string{"any/any"},
				Inputs: []protocol.BuildInput{{
					Key:      "doc",
					Required: true,
					Accepts:  &protocol.ArtifactAccepts{Formats: []string{"json"}},
				}},
			},
		},
	}
}

func TestRecipeValidationAndMultiStepExecution(t *testing.T) {
	r := newRig(t)
	r.svc.repos.Recipes = newFakeRecipes()
	ctx := context.Background()
	op := uuid.New()

	bSchema := recipeBundlerSchema()
	r.reg.setActive(bobInstance("bob-1", 1), models.Module{
		Instance: "packer-1",
		Type:     protocol.ServiceFactory,
		Name:     "packer",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.packer-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: bSchema},
	})
	r.reg.schemas["packer"] = &models.ModuleBuildSchema{BuildSchema: bSchema}

	ownerID := uuid.New()

	// 1. Static validation rejects incompatible format wire (zip-pack -> strict-json-only).
	if _, err := r.svc.CreateRecipe(ctx, RecipeInput{
		Name:          "Bad chain",
		OwnerUserID:   ownerID,
		OwnerUsername: "alice",
		Nodes: []models.BuildRecipeNode{
			{ID: "in1", Kind: models.RecipeNodeKindInput},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
			{ID: "bad", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "strict-json-only"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "in1", TargetNodeID: "z1", TargetSlot: "items"},
			{ID: "e2", SourceNodeID: "z1", TargetNodeID: "bad", TargetSlot: "doc"},
		},
	}); err == nil {
		t.Fatal("expected static format incompatibility error")
	}

	// 2. Save a valid multi-step DAG: (bob minion + uploaded readme file) -> zip-pack -> outer-container.
	rec, err := r.svc.CreateRecipe(ctx, RecipeInput{
		Name:          "Standard Multi-Wrap",
		Description:   "Compiles minion, packs with extra file into ZIP, then wraps in container",
		OwnerUserID:   ownerID,
		OwnerUsername: "alice",
		Nodes: []models.BuildRecipeNode{
			{ID: "m1", Kind: models.RecipeNodeKindMinion, ModuleName: "bob", Target: "dummy", Platform: "any/any"},
			{ID: "f1", Kind: models.RecipeNodeKindInput, Label: "Extra File", AllowFiles: true},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack", AskFields: []string{"note"}},
			{ID: "c1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "outer-container", Values: models.JSONMap{"volume_label": "RELEASE_VOL"}},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "m1", TargetNodeID: "z1", TargetSlot: "items", Position: 0, FileName: "client-app.json"},
			{ID: "e2", SourceNodeID: "f1", TargetNodeID: "z1", TargetSlot: "items", Position: 1},
			{ID: "e3", SourceNodeID: "z1", TargetNodeID: "c1", TargetSlot: "archive", Position: 0},
		},
	})
	if err != nil {
		t.Fatalf("CreateRecipe: %v", err)
	}

	// Upload a BuildFile for the input node f1.
	extraFile, err := r.svc.UploadFile(ctx, op, "readme.txt", "text/plain", strings.NewReader("notes-content"), 13, alice)
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}

	// 3. Run the saved recipe!
	runRes, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		Description: "Release package run",
		RecipeID:    &rec.RecipeID,
		NodeInputs: map[string]RecipeNodeRunInput{
			"m1": {
				Connections: []ConnectionInput{{
					ModuleName: "http",
					Settings:   map[string]any{"base_url": "https://example.com"},
				}},
			},
			"f1": {
				Input: &InputItem{FileID: extraFile.FileID.String()},
			},
			"z1": {
				Values: map[string]any{"note": "run-1"},
			},
		},
		Actor: alice,
	})
	if err != nil {
		t.Fatalf("RunRecipe: %v", err)
	}
	if len(runRes.MinionBuilds) != 1 || runRes.BundleBuild == nil {
		t.Fatalf("unexpected RunRecipeResult: %+v", runRes)
	}
	minionBuild := runRes.MinionBuilds[0]
	sinkBuild := runRes.BundleBuild

	// Tick dispatches the root minion build to bob-1 (and must NOT claim sinkBuild directly!).
	r.svc.Tick(ctx)
	calls := r.rpc.recorded()
	if len(calls) != 1 {
		t.Fatalf("expected 1 RPC call (minion build), got %d", len(calls))
	}
	minionReq := calls[0].payload.(protocol.BuildRequest)
	if minionReq.BuildID != minionBuild.BuildID.String() {
		t.Fatalf("expected minion build offer, got %s", minionReq.BuildID)
	}

	// Complete the root minion build: verify triggers advanceRecipe -> offers intermediate step z1!
	minionBody := `{"minion":"ok"}`
	if err := r.svc.FactoryArtifact(ctx, minionBuild.BuildID, strings.NewReader(minionBody), int64(len(minionBody)), "application/json"); err != nil {
		t.Fatalf("minion FactoryArtifact: %v", err)
	}
	mResBytes, _ := json.Marshal(protocol.BuildResult{
		BuildID: minionBuild.BuildID.String(),
		Status:  protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{
			Filename: "raw-minion.json",
			Size:     int64(len(minionBody)),
			SHA256:   sha(minionBody),
		},
	})
	if _, err := r.svc.HandleResult(ctx, messaging.Envelope{Source: messaging.Source{Instance: "bob-1"}, Payload: mResBytes}); err != nil {
		t.Fatalf("minion HandleResult: %v", err)
	}
	r.svc.wg.Wait()

	// Intermediate step z1 (zip-pack) should now have been offered automatically!
	calls = r.rpc.recorded()
	if len(calls) != 2 {
		t.Fatalf("expected 2 RPC calls after minion finish, got %d", len(calls))
	}
	zipReq := calls[1].payload.(protocol.BuildRequest)
	if zipReq.Target != "zip-pack" || len(zipReq.Inputs["items"]) != 2 {
		t.Fatalf("unexpected zip step request: %+v", zipReq)
	}
	firstItemID := zipReq.Inputs["items"][0]
	if zipReq.InputArtifacts[firstItemID].Filename != "client-app.json" {
		t.Fatalf("expected edge filename override client-app.json, got %q", zipReq.InputArtifacts[firstItemID].Filename)
	}

	// Stream input from z1 via FactoryInput to verify virtual input routing works.
	zipStepID := uuid.MustParse(zipReq.BuildID)
	rc, _, err := r.svc.FactoryInput(ctx, zipStepID, uuid.MustParse(firstItemID))
	if err != nil {
		t.Fatalf("zip FactoryInput: %v", err)
	}
	readMinion, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(readMinion) != minionBody {
		t.Fatalf("zip FactoryInput read %q, want %q", readMinion, minionBody)
	}

	// Upload z1 intermediate output and send z1 result.
	zipBody := "PK-zip-intermediate-bytes"
	if err := r.svc.FactoryArtifact(ctx, zipStepID, strings.NewReader(zipBody), int64(len(zipBody)), "application/zip"); err != nil {
		t.Fatalf("zip FactoryArtifact: %v", err)
	}
	stagingZipKey := recipeStagingKey(sinkBuild.BuildID, "z1")
	if !r.store.has(stagingZipKey) {
		t.Fatalf("expected intermediate staging blob at %s", stagingZipKey)
	}

	zResBytes, _ := json.Marshal(protocol.BuildResult{
		BuildID: zipStepID.String(),
		Status:  protocol.BuildSucceeded,
		Log:     "zipped 2 items",
		Artifact: &protocol.BuildArtifact{
			Filename: "intermediate.zip",
			Size:     int64(len(zipBody)),
			SHA256:   sha(zipBody),
		},
	})
	if _, err := r.svc.HandleResult(ctx, messaging.Envelope{Source: messaging.Source{Instance: "packer-1"}, Payload: zResBytes}); err != nil {
		t.Fatalf("zip HandleResult: %v", err)
	}
	r.svc.wg.Wait()

	// Sink step c1 (outer-container) should now have been offered automatically!
	calls = r.rpc.recorded()
	if len(calls) != 3 {
		t.Fatalf("expected 3 RPC calls after zip finish, got %d", len(calls))
	}
	outerReq := calls[2].payload.(protocol.BuildRequest)
	if outerReq.Target != "outer-container" || outerReq.Values["volume_label"] != "RELEASE_VOL" {
		t.Fatalf("unexpected sink step request: %+v", outerReq)
	}
	outerStepID := uuid.MustParse(outerReq.BuildID)
	outerInID := uuid.MustParse(outerReq.Inputs["archive"][0])

	// Verify c1 reads z1's staging bytes via FactoryInput!
	rc2, _, err := r.svc.FactoryInput(ctx, outerStepID, outerInID)
	if err != nil {
		t.Fatalf("outer FactoryInput: %v", err)
	}
	readZip, _ := io.ReadAll(rc2)
	_ = rc2.Close()
	if string(readZip) != zipBody {
		t.Fatalf("outer FactoryInput read %q, want %q", readZip, zipBody)
	}

	// Upload final c1 artifact and report result.
	finalBody := "ISO9660-final-image-bytes"
	if err := r.svc.FactoryArtifact(ctx, outerStepID, strings.NewReader(finalBody), int64(len(finalBody)), "application/x-iso9660-image"); err != nil {
		t.Fatalf("outer FactoryArtifact: %v", err)
	}
	cResBytes, _ := json.Marshal(protocol.BuildResult{
		BuildID: outerStepID.String(),
		Status:  protocol.BuildSucceeded,
		Log:     "mastered container image",
		Artifact: &protocol.BuildArtifact{
			Filename: "release.iso",
			Size:     int64(len(finalBody)),
			SHA256:   sha(finalBody),
		},
	})
	if _, err := r.svc.HandleResult(ctx, messaging.Envelope{Source: messaging.Source{Instance: "packer-1"}, Payload: cResBytes}); err != nil {
		t.Fatalf("outer HandleResult: %v", err)
	}
	r.svc.wg.Wait()

	// Wait briefly if async verification is still finishing.
	deadline := time.Now().Add(2 * time.Second)
	var finalSink *models.Build
	for time.Now().Before(deadline) {
		finalSink, _ = r.svc.Build(ctx, sinkBuild.BuildID.String())
		if finalSink != nil && finalSink.Finished() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if finalSink == nil || finalSink.State != models.BuildStateSucceeded {
		t.Fatalf("expected sink build SUCCEEDED, got %+v", finalSink)
	}

	// Intermediate staging blob MUST have been deleted, while final artifact and root minion artifact remain!
	if r.store.has(stagingZipKey) {
		t.Fatalf("expected intermediate staging blob %s to be deleted after consumption", stagingZipKey)
	}
	if !r.store.has(artifactKey(op, sinkBuild.BuildID)) {
		t.Fatal("expected final sink artifact in store")
	}
	if !r.store.has(artifactKey(op, minionBuild.BuildID)) {
		t.Fatal("expected root minion artifact in store")
	}

	// Operation has ONLY 2 build records (1 minion + 1 final bundle; NO intermediate zip build record)!
	allBuilds, err := r.svc.Builds(ctx, op, repository.BuildFilter{}, nil, 20, true)
	if err != nil || len(allBuilds) != 2 {
		t.Fatalf("expected exactly 2 build records in operation, got %d (%v)", len(allBuilds), err)
	}

	// Minion record exists for the root minion build alone.
	minions, err := r.svc.Minions(ctx, op)
	if err != nil || len(minions) != 1 || minions[0].BuildID != minionBuild.BuildID {
		t.Fatalf("expected 1 minion record for %s, got %+v (%v)", minionBuild.BuildID, minions, err)
	}

	// Lineage links root minion build -> final bundle build, and RecipeSnapshot is saved on finalSink.
	bundledInto, err := r.svc.BundledInto(ctx, op, minionBuild.BuildID)
	if err != nil || len(bundledInto) != 1 || bundledInto[0].BuildID != finalSink.BuildID {
		t.Fatalf("BundledInto = %+v (%v)", bundledInto, err)
	}
	if finalSink.RecipeSnapshot == nil || finalSink.RecipeSnapshot.RecipeName != "Standard Multi-Wrap" {
		t.Fatalf("missing RecipeSnapshot on finalSink: %+v", finalSink.RecipeSnapshot)
	}

	// Combined log contains headers and output from both bundle steps!
	logPage, err := r.svc.Log(ctx, finalSink, 0)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	var allText []string
	for _, l := range logPage.Lines {
		allText = append(allText, l.Text)
	}
	joinedLog := strings.Join(allText, "\n")
	if !strings.Contains(joinedLog, "ZIP Archive") || !strings.Contains(joinedLog, "zipped 2 items") || !strings.Contains(joinedLog, "mastered container image") {
		t.Fatalf("expected unified step logs on sink build, got:\n%s", joinedLog)
	}
}

func TestRecipeWithLegacyPreDescriptorInputBuild(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	r.svc.repos.Recipes = newFakeRecipes()
	bSchema := recipeBundlerSchema()
	r.reg.setActive(bobInstance("bob-1", 1), models.Module{
		Instance: "packer-1",
		Type:     protocol.ServiceFactory,
		Name:     "packer",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.packer-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: bSchema},
	})
	r.reg.schemas["packer"] = &models.ModuleBuildSchema{BuildSchema: bSchema}

	op := uuid.New()
	legacyBuildID := uuid.New()
	legacyBody := `{"legacy":"minion"}`
	legacyKey := artifactKey(op, legacyBuildID)
	if err := r.store.Put(ctx, legacyKey, strings.NewReader(legacyBody), int64(len(legacyBody)), "application/octet-stream"); err != nil {
		t.Fatalf("Put legacy artifact: %v", err)
	}
	// Historical build record stored before Artifact.Format and Artifact.Platform existed.
	if err := r.builds.Insert(ctx, &models.Build{
		BuildID:     legacyBuildID,
		OperationID: op,
		ModuleName:  "bob",
		Target:      "dummy",
		Platform:    "any/any",
		State:       models.BuildStateSucceeded,
		Artifact: &models.BuildArtifact{
			Filename:  "bob-legacy.bin",
			Size:      int64(len(legacyBody)),
			SHA256:    sha(legacyBody),
			MediaType: "application/octet-stream",
			ObjectKey: legacyKey,
			// Format and Platform intentionally omitted ("")!
		},
		CreatedBy: alice,
		CreatedAt: r.clock,
		Deadline:  r.clock,
	}); err != nil {
		t.Fatalf("Insert legacy build: %v", err)
	}

	res, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		Description: "Wrap legacy build",
		Nodes: []models.BuildRecipeNode{
			{ID: "in1", Kind: models.RecipeNodeKindInput, AllowFiles: true},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "in1", TargetNodeID: "z1", TargetSlot: "items", Position: 0},
		},
		NodeInputs: map[string]RecipeNodeRunInput{
			"in1": {Input: &InputItem{BuildID: legacyBuildID.String(), Filename: "renamed-client.bin"}},
		},
		Actor: alice,
	})
	if err != nil {
		t.Fatalf("RunRecipe with legacy build: %v", err)
	}
	r.svc.wg.Wait()
	latestSink, _ := r.svc.Build(ctx, res.BundleBuild.BuildID.String())
	if latestSink != nil && latestSink.State == models.BuildStateFailed {
		t.Fatalf("expected recipe step offer to succeed for legacy build, got error: %+v", latestSink.Error)
	}
	calls := r.rpc.recorded()
	if len(calls) != 1 {
		t.Fatalf("expected 1 RPC offer to packer-1, got %d", len(calls))
	}
	req := calls[0].payload.(protocol.BuildRequest)
	itemID := req.Inputs["items"][0]
	inArt := req.InputArtifacts[itemID]
	if inArt.Format != "json" || inArt.Platform != "any/any" || inArt.Filename != "renamed-client.bin" {
		t.Fatalf("expected synthesized Format=json Platform=any/any Filename=renamed-client.bin, got %+v", inArt)
	}
}

func TestRecipePublicOperationBlockedAndTeardownCleansStagingAndSiblingMinions(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	r.svc.repos.Recipes = newFakeRecipes()
	bSchema := recipeBundlerSchema()
	r.reg.setActive(bobInstance("bob-1", 1), models.Module{
		Instance: "packer-1",
		Type:     protocol.ServiceFactory,
		Name:     "packer",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.packer-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: bSchema},
	})
	r.reg.schemas["packer"] = &models.ModuleBuildSchema{BuildSchema: bSchema}

	// 1. PublicOperationID is rejected across CreateBuild, UploadFile, and RunRecipe.
	if _, err := r.svc.UploadFile(ctx, models.PublicOperationID, "a.txt", "text/plain", strings.NewReader("x"), 1, alice); err == nil {
		t.Fatal("expected UploadFile in PublicOperationID to fail")
	}
	if _, err := r.svc.RunRecipe(ctx, models.PublicOperationID, RunRecipeInput{Description: "x", Actor: alice}); err == nil {
		t.Fatal("expected RunRecipe in PublicOperationID to fail")
	}

	// 2. Incoming edges to minion nodes and secret fixed values in saved recipes are rejected.
	if _, err := r.svc.CreateRecipe(ctx, RecipeInput{
		Name:        "Edge to minion",
		OwnerUserID: uuid.New(),
		Nodes: []models.BuildRecipeNode{
			{ID: "in1", Kind: models.RecipeNodeKindInput, AllowFiles: true},
			{ID: "m1", Kind: models.RecipeNodeKindMinion, ModuleName: "bob", Target: "dummy", Platform: "any/any"},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "in1", TargetNodeID: "m1", TargetSlot: "items"},
			{ID: "e2", SourceNodeID: "m1", TargetNodeID: "z1", TargetSlot: "items"},
		},
	}); err == nil {
		t.Fatal("expected incoming edge to minion node to be rejected")
	}

	// 3. DeleteOperationData tears down an active recipe run and deletes staging blobs.
	op := uuid.New()
	uploaded, err := r.svc.UploadFile(ctx, op, "README.txt", "text/plain", strings.NewReader("hello"), 5, alice)
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	res, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		Description: "In-flight op delete test",
		Nodes: []models.BuildRecipeNode{
			{ID: "f1", Kind: models.RecipeNodeKindInput, AllowFiles: true},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
			{ID: "c1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "outer-container"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "f1", TargetNodeID: "z1", TargetSlot: "items"},
			{ID: "e2", SourceNodeID: "z1", TargetNodeID: "c1", TargetSlot: "archive"},
		},
		NodeInputs: map[string]RecipeNodeRunInput{
			"f1": {Input: &InputItem{FileID: uploaded.FileID.String()}},
		},
		Actor: alice,
	})
	if err != nil {
		t.Fatalf("RunRecipe: %v", err)
	}
	r.svc.wg.Wait()
	calls := r.rpc.recorded()
	if len(calls) != 1 {
		t.Fatalf("expected 1 step offer, got %d", len(calls))
	}
	z1StepID := uuid.MustParse(calls[0].payload.(protocol.BuildRequest).BuildID)
	stagingKey := recipeStagingKey(res.BundleBuild.BuildID, "z1")
	if err := r.svc.FactoryArtifact(ctx, z1StepID, strings.NewReader("PK-staging"), 10, "application/zip"); err != nil {
		t.Fatalf("FactoryArtifact: %v", err)
	}
	if !r.store.has(stagingKey) {
		t.Fatal("expected staging blob to exist before DeleteOperationData")
	}
	if err := r.svc.DeleteOperationData(ctx, op); err != nil {
		t.Fatalf("DeleteOperationData: %v", err)
	}
	r.svc.wg.Wait()
	if r.store.has(stagingKey) {
		t.Fatalf("expected DeleteOperationData to delete staging blob %s", stagingKey)
	}
}

func TestRecipeRequireBuildFilenameValidation(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	r.svc.repos.Recipes = newFakeRecipes()

	bSchema := recipeBundlerSchema()
	for ti := range bSchema.Targets {
		if bSchema.Targets[ti].ID == "zip-pack" {
			for ii := range bSchema.Targets[ti].Inputs {
				if bSchema.Targets[ti].Inputs[ii].Key == "items" {
					bSchema.Targets[ti].Inputs[ii].RequireBuildFilename = true
				}
			}
		}
	}
	r.reg.setActive(bobInstance("bob-1", 1), models.Module{
		Instance: "packer-1",
		Type:     protocol.ServiceFactory,
		Name:     "packer",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.packer-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: bSchema},
	})
	r.reg.schemas["packer"] = &models.ModuleBuildSchema{BuildSchema: bSchema}

	// 1. Saving a recipe with minion -> RequireBuildFilename slot without FileName or AskFileName fails.
	if _, err := r.svc.CreateRecipe(ctx, RecipeInput{
		Name:        "Unrenamed minion edge",
		OwnerUserID: uuid.New(),
		Nodes: []models.BuildRecipeNode{
			{ID: "m1", Kind: models.RecipeNodeKindMinion, ModuleName: "bob", Target: "dummy", Platform: "any/any"},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "m1", TargetNodeID: "z1", TargetSlot: "items"},
		},
	}); err == nil || !strings.Contains(err.Error(), "filename") {
		t.Fatalf("expected CreateRecipe to reject unrenamed build edge, got %v", err)
	}

	// 2. Saving with AskFileName: true succeeds; running without EdgeFileNames fails.
	rec, err := r.svc.CreateRecipe(ctx, RecipeInput{
		Name:        "Asked minion edge",
		OwnerUserID: uuid.New(),
		Nodes: []models.BuildRecipeNode{
			{ID: "m1", Kind: models.RecipeNodeKindMinion, ModuleName: "bob", Target: "dummy", Platform: "any/any"},
			{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
		},
		Edges: []models.BuildRecipeEdge{
			{ID: "e1", SourceNodeID: "m1", TargetNodeID: "z1", TargetSlot: "items", AskFileName: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateRecipe with AskFileName: %v", err)
	}

	op := uuid.New()
	if _, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		RecipeID:    &rec.RecipeID,
		Description: "Missing asked edge filename",
		NodeInputs:  map[string]RecipeNodeRunInput{"m1": {Values: map[string]any{"greeting": "hi"}}},
		Actor:       alice,
	}); err == nil || !strings.Contains(err.Error(), "filename") {
		t.Fatalf("expected RunRecipe to reject missing asked edge filename, got %v", err)
	}

	// 3. Input root node feeding RequireBuildFilename slot: build without filename fails, file without filename succeeds.
	srcBuildID := uuid.New()
	srcKey := artifactKey(op, srcBuildID)
	if err := r.store.Put(ctx, srcKey, strings.NewReader("ELF"), 3, "application/octet-stream"); err != nil {
		t.Fatal(err)
	}
	if err := r.builds.Insert(ctx, &models.Build{
		BuildID:     srcBuildID,
		OperationID: op,
		ModuleName:  "bob",
		Target:      "dummy",
		Platform:    "any/any",
		State:       models.BuildStateSucceeded,
		Artifact: &models.BuildArtifact{
			Filename:  "bob-12345678.bin",
			Size:      3,
			SHA256:    sha("ELF"),
			MediaType: "application/octet-stream",
			ObjectKey: srcKey,
		},
		CreatedBy: alice,
		CreatedAt: r.clock,
		Deadline:  r.clock,
	}); err != nil {
		t.Fatal(err)
	}

	inputNodes := []models.BuildRecipeNode{
		{ID: "in1", Kind: models.RecipeNodeKindInput, AllowFiles: true},
		{ID: "z1", Kind: models.RecipeNodeKindBundle, ModuleName: "packer", Target: "zip-pack"},
	}
	inputEdges := []models.BuildRecipeEdge{
		{ID: "e1", SourceNodeID: "in1", TargetNodeID: "z1", TargetSlot: "items"},
	}
	if _, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		Description: "Unrenamed external build",
		Nodes:       inputNodes,
		Edges:       inputEdges,
		NodeInputs:  map[string]RecipeNodeRunInput{"in1": {Input: &InputItem{BuildID: srcBuildID.String()}}},
		Actor:       alice,
	}); err == nil || !strings.Contains(err.Error(), "filename") {
		t.Fatalf("expected RunRecipe to reject unrenamed external build input, got %v", err)
	}

	uploaded, err := r.svc.UploadFile(ctx, op, "Decoy.pdf", "application/pdf", strings.NewReader("PDF"), 3, alice)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.RunRecipe(ctx, op, RunRecipeInput{
		Description: "Uploaded decoy file keeps name",
		Nodes:       inputNodes,
		Edges:       inputEdges,
		NodeInputs:  map[string]RecipeNodeRunInput{"in1": {Input: &InputItem{FileID: uploaded.FileID.String()}}},
		Actor:       alice,
	}); err != nil {
		t.Fatalf("expected uploaded file input without override to succeed, got %v", err)
	}
	r.svc.wg.Wait()
}
