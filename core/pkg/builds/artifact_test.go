package builds

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

func TestHandleResultArtifactDescriptorMetadataAndSearch(t *testing.T) {
	sc := protocol.BuildSchema{
		SchemaVersion: protocol.BuildSchemaV3,
		Version:       1,
		Channels: []protocol.BuildChannel{{
			ModuleName: "http", Num: 1, Versions: []int{3},
			Kinds: []protocol.BuildKind{{Kind: protocol.KindReverseCall}},
		}},
		Metadata: []protocol.FieldSpec{
			{Key: "mutex", Type: protocol.FieldString},
			{Key: "stager_key", Type: protocol.FieldSecret},
		},
		Targets: []protocol.BuildTarget{{
			ID:             "windows-dll",
			Format:         protocol.FormatDLL,
			Platforms:      []string{"windows/amd64"},
			Traits:         []string{protocol.TraitExport, protocol.TraitStatic},
			OptionalTraits: []string{protocol.TraitSigned},
			Metadata: []protocol.FieldSpec{
				{Key: protocol.MetadataExports, Type: protocol.FieldStringList, Required: true},
				{Key: protocol.MetadataSigner, Type: protocol.FieldString},
			},
		}},
	}
	reg := &fakeRegistry{schemas: map[string]*models.ModuleBuildSchema{"example": {BuildSchema: sc}}}
	repo := &fakeBuilds{rows: map[uuid.UUID]*models.Build{}}
	st := &fakeStore{objects: map[string][]byte{}}
	svc := NewService(Repos{Builds: repo, Minions: &fakeMinions{rows: map[uuid.UUID]models.Minion{}}}, reg, nil, nil, st, testLinks, Config{}, zap.NewNop())
	t.Cleanup(svc.Stop)

	opID := uuid.New()
	buildID := uuid.New()
	now := time.Now().UTC()
	body := "dll-bytes"
	st.objects[artifactKey(opID, buildID)] = []byte(body)
	repo.rows[buildID] = &models.Build{
		BuildID:     buildID,
		OperationID: opID,
		ModuleName:  "example",
		Target:      "windows-dll",
		Platform:    "windows/amd64",
		State:       models.BuildStateBuilding,
		Instance:    "example-1",
		Deadline:    now.Add(time.Minute),
	}

	call := func(art protocol.BuildArtifact) (any, error) {
		payload, _ := json.Marshal(protocol.BuildResult{
			BuildID:  buildID.String(),
			Status:   protocol.BuildSucceeded,
			Artifact: &art,
		})
		return svc.HandleResult(context.Background(), messaging.Envelope{
			Source:  messaging.Source{Instance: "example-1"},
			Payload: payload,
		})
	}

	t.Run("rejects invalid metadata or undeclared trait", func(t *testing.T) {
		if _, err := call(protocol.BuildArtifact{
			Filename: "a.dll", Size: int64(len(body)), SHA256: sha(body),
			Traits: []string{"bogus"},
		}); err == nil || !strings.Contains(err.Error(), "not declared") {
			t.Fatalf("HandleResult undeclared trait = %v, want validation error", err)
		}
		if _, err := call(protocol.BuildArtifact{
			Filename: "a.dll", Size: int64(len(body)), SHA256: sha(body),
		}); err == nil || !strings.Contains(err.Error(), "metadata.exports") {
			t.Fatalf("HandleResult missing required metadata = %v, want validation error", err)
		}
	})

	t.Run("records descriptor, metadata, and non-secret search text", func(t *testing.T) {
		if _, err := call(protocol.BuildArtifact{
			Filename: "WinTelemetry.dll", Size: int64(len(body)), SHA256: sha(body),
			Traits: []string{protocol.TraitSigned},
			Metadata: map[string]any{
				"exports":    []string{"StartTelemetry"},
				"mutex":      `Global\mtx_unique_99`,
				"stager_key": "top-secret-key-never-indexed",
				"signer":     "CN=Example Corp",
			},
		}); err != nil {
			t.Fatalf("HandleResult: %v", err)
		}

		b := repo.rows[buildID]
		if b.Artifact == nil {
			t.Fatalf("artifact not recorded")
		}
		if b.Artifact.Format != protocol.FormatDLL || b.Artifact.Platform != "windows/amd64" {
			t.Errorf("format/platform = %q/%q, want dll/windows/amd64", b.Artifact.Format, b.Artifact.Platform)
		}
		wantTraits := []string{protocol.TraitExport, protocol.TraitStatic, protocol.TraitSigned}
		if !slices.Equal(b.Artifact.Traits, wantTraits) {
			t.Errorf("traits = %v, want %v", b.Artifact.Traits, wantTraits)
		}
		if b.Artifact.Metadata["mutex"] != `Global\mtx_unique_99` || b.Artifact.Metadata["stager_key"] != "top-secret-key-never-indexed" {
			t.Errorf("metadata = %#v", b.Artifact.Metadata)
		}
		if !strings.Contains(b.SearchText, "WinTelemetry.dll") ||
			!strings.Contains(b.SearchText, "StartTelemetry") ||
			!strings.Contains(b.SearchText, `Global\mtx_unique_99`) ||
			!strings.Contains(b.SearchText, protocol.TraitSigned) {
			t.Errorf("SearchText missing expected artifact fields: %q", b.SearchText)
		}
		if strings.Contains(b.SearchText, "top-secret-key-never-indexed") {
			t.Errorf("SearchText leaked secret metadata value: %q", b.SearchText)
		}
	})
}
