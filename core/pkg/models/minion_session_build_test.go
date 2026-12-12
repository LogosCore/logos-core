package models

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func TestMinionSessionCopyAndAsBuild(t *testing.T) {
	var empty MinionSession
	if empty.AsBuild() != nil {
		t.Fatal("AsBuild on pre-snapshot session should be nil")
	}

	b := &Build{
		BuildID:        uuid.New(),
		OperationID:    uuid.New(),
		ModuleName:     "bob",
		Description:    "workstation",
		Target:         "windows-exe",
		Platform:       "windows/amd64",
		SchemaID:       "schema-1",
		Commands:       []string{"hello", "ls"},
		PinnedInstance: "bob-dev",
		PinnedDev:      true,
		Connections: BuildConnections{Items: []protocol.BuildConnection{
			{Endpoint: protocol.ChannelEndpointExport{Name: "edge", Channel: protocol.ExportChannel{ModuleName: "http", SchemaVersion: 4}, Kind: protocol.KindReverseCall}},
		}},
	}

	s := &MinionSession{
		BuildID:          b.BuildID,
		OperationID:      b.OperationID,
		ModuleName:       b.ModuleName,
		BuildDescription: b.Description,
		Target:           b.Target,
		Platform:         b.Platform,
	}
	s.CopyBuild(b)

	// Mutating the original build must not affect the session's snapshot.
	b.Commands[0] = "mutated"
	b.Connections.Items[0].Endpoint.Name = "mutated"

	got := s.AsBuild()
	if got == nil {
		t.Fatal("AsBuild returned nil after CopyBuild")
	}
	if got.SchemaID != "schema-1" || got.PinnedInstance != "bob-dev" || !got.PinnedDev {
		t.Fatalf("unexpected metadata: %+v", got)
	}
	if !slices.Equal(got.Commands, []string{"hello", "ls"}) {
		t.Fatalf("commands = %v, want [hello ls]", got.Commands)
	}
	if len(got.Connections.Items) != 1 || got.Connections.Items[0].Endpoint.Name != "edge" {
		t.Fatalf("connections = %+v", got.Connections.Items)
	}
}

func TestOrphanFallbackBuild(t *testing.T) {
	sc := &ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			Targets: []protocol.BuildTarget{
				{ID: "windows-exe", Platforms: []string{"windows/amd64"}},
			},
			Commands: []protocol.BuildCommand{
				{ID: "hello", Op: 1, Targets: []string{"windows-exe"}},
				{ID: "shell", Op: 2, Targets: []string{"windows-exe"}, Platforms: []string{"windows/any"}},
				{ID: "bundle", Composite: true, Uses: []string{"hello", "shell"}, Targets: []string{"windows-exe"}},
			},
		},
	}
	s := &MinionSession{
		BuildID:    uuid.New(),
		ModuleName: "bob",
		Target:     "windows-exe",
		Platform:   "windows/amd64",
	}
	got := OrphanFallbackBuild(s, sc)
	if got == nil {
		t.Fatal("OrphanFallbackBuild returned nil")
	}
	if !slices.Equal(got.Commands, []string{"hello", "shell"}) {
		t.Fatalf("fallback commands = %v, want [hello shell]", got.Commands)
	}
}
