package builds

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
)

type sidecarTestSessions struct {
	repository.IMinionSessionRepository
	rows map[uuid.UUID]*models.MinionSession
}

func (f *sidecarTestSessions) FindOneByBuildID(_ context.Context, buildID uuid.UUID) (*models.MinionSession, error) {
	for _, s := range f.rows {
		if s.BuildID == buildID && s.ClosedAt == nil {
			cp := *s
			return &cp, nil
		}
	}
	return nil, qmgo.ErrNoSuchDocuments
}

func TestBuildSidecarsLifecycleAndRetention(t *testing.T) {
	r := newRig(t)
	sessRepo := &sidecarTestSessions{rows: map[uuid.UUID]*models.MinionSession{}}
	r.svc.repos.Sessions = sessRepo

	b := r.started(t)
	ctx := context.Background()

	// Upload two sidecars: link.map (will be reported) and scratch.tmp (unreported, must be cleaned up).
	mapBody := "0x1000 main\n0x1040 init\n"
	if err := r.svc.FactoryPutSidecar(ctx, b.BuildID, "link.map", strings.NewReader(mapBody), int64(len(mapBody)), "text/plain"); err != nil {
		t.Fatalf("FactoryPutSidecar link.map: %v", err)
	}
	if err := r.svc.FactoryPutSidecar(ctx, b.BuildID, "scratch.tmp", strings.NewReader("temp"), 4, "text/plain"); err != nil {
		t.Fatalf("FactoryPutSidecar scratch.tmp: %v", err)
	}

	// Report artifact + link.map only.
	artBody := `{"minion":1}`
	r.store.objects[artifactKey(opID, b.BuildID)] = []byte(artBody)
	res := protocol.BuildResult{
		BuildID: b.BuildID.String(),
		Status:  protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{
			Filename: "bob.json", Size: int64(len(artBody)), SHA256: sha(artBody), MediaType: "application/json",
		},
		Sidecars: map[string]protocol.BuildSidecar{
			"link.map": {
				Filename: "bob.map", Size: int64(len(mapBody)), SHA256: sha(mapBody), MediaType: "text/plain",
			},
		},
	}
	if _, err := r.svc.HandleResult(ctx, envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res)); err != nil {
		t.Fatalf("HandleResult: %v", err)
	}
	r.settle()

	got := r.get(t, b.BuildID.String(), models.BuildStateSucceeded)
	if len(got.Sidecars) != 1 || got.Sidecars[0].Key != "link.map" || got.Sidecars[0].Filename != "bob.map" {
		t.Fatalf("unexpected sidecars: %+v", got.Sidecars)
	}
	if _, exists := r.store.objects[sidecarKey(opID, b.BuildID, "scratch.tmp")]; exists {
		t.Fatal("expected unreported scratch.tmp sidecar to be deleted after verify")
	}

	// Operator download + factory signed download both stream link.map.
	rc, _, sc, err := r.svc.OpenSidecar(ctx, b.BuildID.String(), "link.map")
	if err != nil {
		t.Fatalf("OpenSidecar: %v", err)
	}
	data, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(data) != mapBody || sc.Filename != "bob.map" {
		t.Fatalf("OpenSidecar got %q (%+v)", string(data), sc)
	}

	// Deleting the main artifact must NOT delete sidecars.
	if _, err := r.svc.DeleteArtifact(ctx, b.BuildID.String()); err != nil {
		t.Fatalf("DeleteArtifact: %v", err)
	}
	rc2, sc2, err := r.svc.FactoryGetSidecar(ctx, b.BuildID, "link.map")
	if err != nil {
		t.Fatalf("FactoryGetSidecar after DeleteArtifact: %v", err)
	}
	data2, _ := io.ReadAll(rc2)
	_ = rc2.Close()
	if string(data2) != mapBody || sc2.SHA256 != sha(mapBody) {
		t.Fatalf("FactoryGetSidecar got %q", string(data2))
	}

	// Snapshot build onto an open session, then delete the build record:
	// sidecar blob stays in storage and FactoryGetSidecar falls back to the session snapshot.
	sess := &models.MinionSession{SessionID: uuid.New(), OperationID: opID, BuildID: b.BuildID}
	sess.CopyBuild(got)
	sessRepo.rows[sess.SessionID] = sess

	if err := r.svc.DeleteBuild(ctx, b.BuildID.String(), models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}); err != nil {
		t.Fatalf("DeleteBuild with open session: %v", err)
	}
	rc3, _, err := r.svc.FactoryGetSidecar(ctx, b.BuildID, "link.map")
	if err != nil {
		t.Fatalf("FactoryGetSidecar after DeleteBuild with open session: %v", err)
	}
	data3, _ := io.ReadAll(rc3)
	_ = rc3.Close()
	if string(data3) != mapBody {
		t.Fatalf("FactoryGetSidecar fallback got %q", string(data3))
	}
}

func TestBuildSidecarMismatchFailsBuild(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	ctx := context.Background()

	artBody := `{"minion":1}`
	r.store.objects[artifactKey(opID, b.BuildID)] = []byte(artBody)
	if err := r.svc.FactoryPutSidecar(ctx, b.BuildID, "link.map", bytes.NewReader([]byte("actual")), 6, "text/plain"); err != nil {
		t.Fatalf("FactoryPutSidecar: %v", err)
	}
	res := protocol.BuildResult{
		BuildID: b.BuildID.String(),
		Status:  protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{
			Filename: "bob.json", Size: int64(len(artBody)), SHA256: sha(artBody), MediaType: "application/json",
		},
		Sidecars: map[string]protocol.BuildSidecar{
			"link.map": {
				Filename: "bob.map", Size: 6, SHA256: sha("wrong!"), MediaType: "text/plain",
			},
		},
	}
	if _, err := r.svc.HandleResult(ctx, envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res)); err != nil {
		t.Fatalf("HandleResult: %v", err)
	}
	r.settle()

	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error == nil || got.Error.Code != models.BuildErrorSidecarMismatch {
		t.Fatalf("expected %s, got %+v", models.BuildErrorSidecarMismatch, got.Error)
	}
	if _, exists := r.store.objects[sidecarKey(opID, b.BuildID, "link.map")]; exists {
		t.Fatal("expected mismatched sidecar to be deleted on failure")
	}
}
