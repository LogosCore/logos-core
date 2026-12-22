package builds

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func pureBundleSchema() protocol.BuildSchema {
	return protocol.BuildSchema{
		SchemaVersion: protocol.BuildSchemaV3,
		Version:       1,
		Targets: []protocol.BuildTarget{
			{
				ID:             "pic-to-exe",
				Kind:           protocol.BuildKindBundle,
				Label:          "PIC to EXE",
				Format:         protocol.FormatEXE,
				Platforms:      []string{"windows/amd64", "windows/386"},
				PlatformFrom:   "payload",
				OptionalTraits: []string{protocol.TraitGUI},
				Inputs: []protocol.BuildInput{{
					Key:         "payload",
					Required:    true,
					AllowFiles:  true,
					AcceptFiles: []string{".bin", "application/octet-stream"},
					Accepts: &protocol.ArtifactAccepts{
						Formats:   []string{protocol.FormatBin},
						Platforms: []string{"windows/amd64", "windows/386"},
						Traits:    []string{protocol.TraitPIC},
						Metadata:  []string{protocol.MetadataEntryOffset},
					},
					FileMetadata: []protocol.FieldSpec{{
						Key:      protocol.MetadataEntryOffset,
						Type:     protocol.FieldInt,
						Label:    "Entry offset",
						Min:      0,
						Required: true,
					}},
				}},
				Fields: []protocol.FieldSpec{{
					Key: "subsystem", Type: protocol.FieldEnum, Default: "gui",
					Options: []protocol.EnumOption{{Value: "gui"}, {Value: "console"}},
				}},
			},
			{
				ID:        "zip-archive",
				Kind:      protocol.BuildKindBundle,
				Format:    protocol.FormatZip,
				Platforms: []string{"any/any"},
				Inputs: []protocol.BuildInput{{
					Key:      "items",
					Required: true,
					Multiple: true,
					MaxItems: 8,
				}},
			},
		},
	}
}

func TestBundleBuildLifecycleLineageAndTransfers(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	op := uuid.New()

	// Register a pure-bundle factory alongside bob.
	bundleSchema := pureBundleSchema()
	r.reg.setActive(bobInstance("bob-1", 1), models.Module{
		Instance: "bundler-1",
		Type:     protocol.ServiceFactory,
		Name:     "bundler",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.bundler-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: bundleSchema},
	})
	r.reg.schemas["bundler"] = &models.ModuleBuildSchema{BuildSchema: bundleSchema}

	// Seed a succeeded PIC shellcode build in the operation.
	picID := uuid.New()
	picBody := "raw-pic-shellcode"
	picKey := artifactKey(op, picID)
	r.store.objects[picKey] = []byte(picBody)
	r.builds.rows[picID] = &models.Build{
		BuildID:     picID,
		OperationID: op,
		ModuleName:  "bob",
		Description: "Stage-0 PIC",
		Target:      "shellcode",
		Kind:        protocol.BuildKindMinion,
		Platform:    "windows/amd64",
		State:       models.BuildStateSucceeded,
		Artifact: &models.BuildArtifact{
			Filename:  "minion.bin",
			Size:      int64(len(picBody)),
			SHA256:    sha(picBody),
			Format:    protocol.FormatBin,
			Platform:  "windows/amd64",
			Traits:    []string{protocol.TraitPIC},
			Metadata:  models.JSONMap{protocol.MetadataEntryOffset: 0, "stager_secret": "s3cr3t"},
			ObjectKey: picKey,
		},
		CreatedAt: r.clock,
	}

	// Reject mismatched platform when platform_from is set.
	if _, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Wrong arch loader",
		ModuleName:  "bundler",
		Target:      "pic-to-exe",
		Platform:    "windows/386",
		Inputs:      map[string][]InputItem{"payload": {{BuildID: picID.String()}}},
		Actor:       alice,
	}); err == nil || !strings.Contains(err.Error(), "the build does not fit") {
		t.Fatalf("expected platform_from mismatch error, got %v", err)
	}

	// Queue a bundle build with platform omitted (derived automatically via platform_from).
	bundle, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Loader EXE around PIC",
		ModuleName:  "bundler",
		Target:      "pic-to-exe",
		Inputs:      map[string][]InputItem{"payload": {{BuildID: picID.String()}}},
		Actor:       alice,
	})
	if err != nil {
		t.Fatalf("CreateBuild bundle: %v", err)
	}
	if !bundle.IsBundle() || bundle.Platform != "windows/amd64" || bundle.Crypto != nil || len(bundle.Connections.Items) != 0 {
		t.Fatalf("unexpected bundle build record: %+v", bundle)
	}
	if bundle.AllowNewSessions() {
		t.Fatalf("bundle build must not report AllowNewSessions")
	}
	if _, err := r.svc.SetAllowNewSessions(ctx, bundle.BuildID.String(), true); err == nil {
		t.Fatalf("SetAllowNewSessions must reject bundle build")
	}
	if len(bundle.Inputs) != 1 || bundle.Inputs[0].BuildID != picID || bundle.Inputs[0].Format != protocol.FormatBin {
		t.Fatalf("unexpected bundle input snapshot: %+v", bundle.Inputs)
	}

	// BundledInto reverse lookup finds the bundle on the PIC build.
	downstream, err := r.svc.BundledInto(ctx, op, picID)
	if err != nil || len(downstream) != 1 || downstream[0].BuildID != bundle.BuildID {
		t.Fatalf("BundledInto = %+v, %v", downstream, err)
	}

	// Offer the queued bundle to bundler-1 and inspect the sent factory.build request.
	r.svc.Tick(ctx)
	calls := r.rpc.recorded()
	if len(calls) != 1 {
		t.Fatalf("expected 1 RPC offer, got %d", len(calls))
	}
	offeredReq := calls[0].payload.(protocol.BuildRequest)

	inArt, ok := offeredReq.InputArtifacts[picID.String()]
	if !ok || inArt.Format != protocol.FormatBin || inArt.Metadata["stager_secret"] != "s3cr3t" || inArt.URL == "" {
		t.Fatalf("unexpected offered InputArtifacts: %+v", offeredReq.InputArtifacts)
	}
	if offeredReq.Crypto != nil || len(offeredReq.Connections) != 0 || len(offeredReq.MinionConfig) != 0 || offeredReq.Failover != nil {
		t.Fatalf("bundle factory.build leaked minion fields: %+v", offeredReq)
	}

	// Factory streams input bytes via FactoryInput while building; unbound IDs get ErrTransferNotFound.
	rc, artMeta, err := r.svc.FactoryInput(ctx, bundle.BuildID, picID)
	if err != nil {
		t.Fatalf("FactoryInput: %v", err)
	}
	gotBytes, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(gotBytes) != picBody || artMeta.Filename != "minion.bin" {
		t.Fatalf("FactoryInput returned %q (%+v)", gotBytes, artMeta)
	}
	if _, _, err := r.svc.FactoryInput(ctx, bundle.BuildID, uuid.New()); !errors.Is(err, ErrTransferNotFound) {
		t.Fatalf("unbound input err = %v, want ErrTransferNotFound", err)
	}

	// Factory uploads wrapped EXE artifact and reports result; verify succeeds WITHOUT creating a Minion record!
	exeBody := "MZ-wrapped-loader"
	if err := r.svc.FactoryArtifact(ctx, bundle.BuildID, strings.NewReader(exeBody), int64(len(exeBody)), "application/vnd.microsoft.portable-executable"); err != nil {
		t.Fatalf("FactoryArtifact: %v", err)
	}
	resPayload, _ := json.Marshal(protocol.BuildResult{
		BuildID: bundle.BuildID.String(),
		Status:  protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{
			Filename: "loader.exe",
			Size:     int64(len(exeBody)),
			SHA256:   sha(exeBody),
			Traits:   []string{protocol.TraitGUI},
		},
	})
	if _, err := r.svc.HandleResult(ctx, messaging.Envelope{
		Source:  messaging.Source{Instance: "bundler-1"},
		Payload: resPayload,
	}); err != nil {
		t.Fatalf("HandleResult: %v", err)
	}
	r.svc.verify(ctx, bundle.BuildID)

	finished, err := r.svc.Build(ctx, bundle.BuildID.String())
	if err != nil || finished.State != models.BuildStateSucceeded {
		t.Fatalf("bundle did not succeed: %+v (%v)", finished, err)
	}
	if _, _, err := r.svc.FactoryInput(ctx, bundle.BuildID, picID); !errors.Is(err, ErrBuildEnded) {
		t.Fatalf("FactoryInput after finish = %v, want ErrBuildEnded", err)
	}
	minions, _ := r.svc.Minions(ctx, op)
	for _, m := range minions {
		if m.BuildID == bundle.BuildID {
			t.Fatalf("bundle build must not create a Minion record: %+v", m)
		}
	}

	// Chaining: bundle the output EXE into a ZIP archive, then delete the EXE before offer -> fails with BuildErrorInputs!
	chained, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Archive loader EXE",
		ModuleName:  "bundler",
		Target:      "zip-archive",
		Platform:    "any/any",
		Inputs:      map[string][]InputItem{"items": {{BuildID: bundle.BuildID.String()}}},
		Actor:       alice,
	})
	if err != nil {
		t.Fatalf("CreateBuild chained zip: %v", err)
	}
	if _, err := r.svc.DeleteArtifact(ctx, bundle.BuildID.String()); err != nil {
		t.Fatalf("DeleteArtifact: %v", err)
	}
	r.svc.Tick(ctx)
	failedChain, _ := r.svc.Build(ctx, chained.BuildID.String())
	if failedChain.State != models.BuildStateFailed || failedChain.Error == nil || failedChain.Error.Code != models.BuildErrorInputs {
		t.Fatalf("expected BuildErrorInputs when input deleted while queued, got %+v", failedChain)
	}

	// User-provided BuildFile input with FileMetadata and explicit platform on a platform_from slot.
	customFile, err := r.svc.UploadFile(ctx, op, "custom_pic.bin", "application/octet-stream", strings.NewReader("custom-pic-bytes"), 16, alice)
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	// Missing required FileMetadata entry_offset is rejected.
	if _, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Missing offset",
		ModuleName:  "bundler",
		Target:      "pic-to-exe",
		Platform:    "windows/amd64",
		Inputs:      map[string][]InputItem{"payload": {{FileID: customFile.FileID.String()}}},
		Actor:       alice,
	}); err == nil {
		t.Fatalf("expected validation error when required file_metadata is omitted")
	}
	fileBundle, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Loader EXE around uploaded PIC",
		ModuleName:  "bundler",
		Target:      "pic-to-exe",
		Platform:    "windows/amd64",
		Inputs: map[string][]InputItem{"payload": {{
			FileID:   customFile.FileID.String(),
			Metadata: map[string]any{protocol.MetadataEntryOffset: 64},
		}}},
		Actor: alice,
	})
	if err != nil {
		t.Fatalf("CreateBuild with file input: %v", err)
	}
	if len(fileBundle.Inputs) != 1 || !fileBundle.Inputs[0].IsFile() || fileBundle.Inputs[0].FileID == nil || *fileBundle.Inputs[0].FileID != customFile.FileID {
		t.Fatalf("unexpected file input snapshot: %+v", fileBundle.Inputs)
	}
	if fileBundle.Inputs[0].Platform != "windows/amd64" || fileBundle.Inputs[0].Metadata[protocol.MetadataEntryOffset] != 64 {
		t.Fatalf("unexpected file input platform/metadata: %+v", fileBundle.Inputs[0])
	}
	// File cannot be deleted while referenced by the bundle build.
	if err := r.svc.DeleteFile(ctx, customFile.FileID.String()); err == nil {
		t.Fatalf("expected DeleteFile to fail while referenced by bundle input")
	}
	r.svc.Tick(ctx)
	callsAfter := r.rpc.recorded()
	if len(callsAfter) != 2 {
		t.Fatalf("expected 2 RPC offers total, got %d", len(callsAfter))
	}
	fileReq := callsAfter[1].payload.(protocol.BuildRequest)
	fileArt, ok := fileReq.InputArtifacts[customFile.FileID.String()]
	if !ok || !fileArt.IsFile() || fileArt.Platform != "windows/amd64" || fileArt.Metadata[protocol.MetadataEntryOffset] != float64(64) || !strings.Contains(fileArt.URL, "/files/") {
		t.Fatalf("unexpected offered file InputArtifact: %+v", fileReq.InputArtifacts)
	}

	// Slot with RequireBuildFilename: build inputs require Filename, while file inputs may keep their uploaded name.
	reqNameSchema := protocol.BuildSchema{
		SchemaVersion: protocol.BuildSchemaV3,
		Version:       1,
		Targets: []protocol.BuildTarget{{
			ID:        "named-zip",
			Kind:      protocol.BuildKindBundle,
			Label:     "Named ZIP",
			Format:    protocol.FormatZip,
			Platforms: []string{"any/any"},
			Inputs: []protocol.BuildInput{{
				Key:                  "items",
				Label:                "Items",
				Required:             true,
				Multiple:             true,
				AllowFiles:           true,
				RequireBuildFilename: true,
			}},
		}},
	}
	r.reg.setActive(models.Module{
		Instance: "crate-1",
		Type:     protocol.ServiceFactory,
		Name:     "crate",
		Version:  "v1.0.0",
		Status:   models.ModuleStatusRegistered,
		RPCQueue: "logos.factory.rpc.crate-1",
		Build:    &models.ModuleBuildSchema{BuildSchema: reqNameSchema},
	})
	r.reg.schemas["crate"] = &models.ModuleBuildSchema{BuildSchema: reqNameSchema}

	var verr *ValidationError
	if _, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Missing build filename",
		ModuleName:  "crate",
		Target:      "named-zip",
		Platform:    "any/any",
		Inputs:      map[string][]InputItem{"items": {{BuildID: picID.String()}}},
		Actor:       alice,
	}); !errors.As(err, &verr) || !strings.Contains(verr.Problems["inputs.items[0].filename"], "filename") {
		t.Fatalf("expected inputs.items[0].filename validation error for build input, got %v (problems: %+v)", err, verr)
	}

	decoyFile, err := r.svc.UploadFile(ctx, op, "Report.pdf", "application/pdf", strings.NewReader("%PDF-1.4"), 8, alice)
	if err != nil {
		t.Fatalf("UploadFile decoy: %v", err)
	}
	namedBundle, err := r.svc.CreateBuild(ctx, op, BuildInput{
		Description: "Named build + uploaded decoy",
		ModuleName:  "crate",
		Target:      "named-zip",
		Platform:    "any/any",
		Inputs: map[string][]InputItem{"items": {
			{BuildID: picID.String(), Filename: "updater.exe"},
			{FileID: decoyFile.FileID.String()},
		}},
		Actor: alice,
	})
	if err != nil {
		t.Fatalf("CreateBuild with named build + unrenamed file: %v", err)
	}
	if len(namedBundle.Inputs) != 2 || namedBundle.Inputs[0].Filename != "updater.exe" || namedBundle.Inputs[1].Filename != "Report.pdf" {
		t.Fatalf("unexpected inputs on namedBundle: %+v", namedBundle.Inputs)
	}
}
