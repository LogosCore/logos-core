package resolver

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

type missingBuilds struct {
	repository.IBuildRepository
}

func (missingBuilds) FindByBuildID(context.Context, uuid.UUID) (*models.Build, error) {
	return nil, repository.ErrNotFound
}

type latestSchemas struct {
	sc protocol.BuildSchema
}

func (l latestSchemas) SessionSchemaOf(context.Context, *models.Build) (*models.ModuleBuildSchema, error) {
	return &models.ModuleBuildSchema{BuildSchema: l.sc}, nil
}

func (l latestSchemas) LatestBuildSchema(context.Context, string) (*models.ModuleBuildSchema, error) {
	return &models.ModuleBuildSchema{BuildSchema: l.sc}, nil
}

func (l latestSchemas) LatestBuildSchemas(context.Context) (map[string]*models.ModuleBuildSchema, error) {
	return map[string]*models.ModuleBuildSchema{"acme": {BuildSchema: l.sc}}, nil
}

func TestSessionCommandsSurviveBuildDeletion(t *testing.T) {
	g, _ := newFactoryRig(t)
	b, err := g.r.builds.FindByBuildID(context.Background(), g.session.BuildID)
	if err != nil {
		t.Fatalf("FindByBuildID: %v", err)
	}
	g.session.ModuleName = b.ModuleName
	g.session.Target = b.Target
	g.session.CopyBuild(b)
	g.r.builds = missingBuilds{}
	g.r.schemas = latestSchemas{sc: factorySchema()}

	sc, cs, err := g.r.commandsOf(context.Background(), g.session)
	if err != nil {
		t.Fatalf("commandsOf failed after build deletion: %v", err)
	}
	// Minion and composite commands stay; factory command ("whois") is omitted
	// because factory.command requires the deleted build's request.
	if got := strings.Join(commandIDs(cs), ","); got != "ls,put,feed,archive,bundle,help" {
		t.Fatalf("commands = %s, want ls,put,feed,archive,bundle,help", got)
	}
	if ids := factoryIDs(sc, cs); len(ids) != 0 {
		t.Fatalf("factory commands should be omitted when build is gone, got %v", ids)
	}
}

func TestOrphanLegacySessionFallsBackToLatestSchema(t *testing.T) {
	g, _ := newFactoryRig(t)
	// Simulate a pre-snapshot session (BuildCopied == false) whose build is already gone.
	g.session.ModuleName = "acme"
	g.session.Target = "t"
	g.session.BuildCopied = false
	g.r.builds = missingBuilds{}
	g.r.schemas = latestSchemas{sc: factorySchema()}

	_, cs, err := g.r.commandsOf(context.Background(), g.session)
	if err != nil {
		t.Fatalf("commandsOf failed for orphan legacy session: %v", err)
	}
	ids := commandIDs(cs)
	for _, want := range []string{"ls", "put", "feed", "archive", "bundle", "help"} {
		if !slices.Contains(ids, want) {
			t.Fatalf("orphan fallback missing %q in %v", want, ids)
		}
	}
	if slices.Contains(ids, "whois") {
		t.Fatalf("factory command whois should not be listed for orphan session: %v", ids)
	}
}

func TestSessionConnectionsSurviveBuildDeletion(t *testing.T) {
	bid := uuid.New()
	sid := uuid.New()
	b := &models.Build{
		BuildID:    bid,
		ModuleName: "bob",
		Target:     "windows-exe",
		Platform:   "windows/amd64",
		Connections: models.BuildConnections{Items: []protocol.BuildConnection{
			{
				Endpoint: protocol.ChannelEndpointExport{
					Name:    "edge-1",
					Channel: protocol.ExportChannel{ModuleName: "http", SchemaVersion: 4},
					Kind:    protocol.KindReverseCall,
					Params:  map[string]any{"base_url": "https://edge.example"},
				},
				Values: map[string]any{"method": "POST"},
			},
		}},
	}
	sess := &models.MinionSession{
		SessionID:  sid,
		BuildID:    bid,
		ModuleName: "bob",
		Target:     "windows-exe",
		Platform:   "windows/amd64",
	}
	sess.CopyBuild(b)

	r := &minionSessionResolver{
		sessions: &fakeSessionByID{sess: sess},
		builds:   missingBuilds{},
	}
	conns, err := r.Connections(context.Background(), &model.MinionSession{ID: sid.String(), BuildID: bid.String()})
	if err != nil {
		t.Fatalf("Connections failed after build deletion: %v", err)
	}
	if len(conns) != 1 || conns[0].ModuleName != "http" || conns[0].Kind != protocol.KindReverseCall {
		t.Fatalf("unexpected connections: %+v", conns)
	}
}

type fakeSessionByID struct {
	repository.IMinionSessionRepository
	sess *models.MinionSession
}

func (f *fakeSessionByID) FindBySessionID(context.Context, uuid.UUID) (*models.MinionSession, error) {
	return f.sess, nil
}
