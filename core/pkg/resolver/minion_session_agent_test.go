package resolver

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.mongodb.org/mongo-driver/mongo"
)

type noSessions struct {
	repository.IMinionSessionRepository
}

func (noSessions) FindBySessionID(context.Context, uuid.UUID) (*models.MinionSession, error) {
	return nil, mongo.ErrNoDocuments
}

// An agent key (MCP's set_session_description) passes the description's
// agent check; every other change of a session still refuses it.
func TestSessionDescriptionAloneTakesAnAgent(t *testing.T) {
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: uuid.NewString(), Agent: &gqlctx.AgentInfo{}})
	r := &minionSessionResolver{sessions: noSessions{}}
	id := uuid.NewString()
	if _, err := r.SetMinionSessionDescription(ctx, id, "x"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("the description: %v", err)
	}
	if _, err := r.SetMinionSessionAddress(ctx, id, nil); err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("the address: %v", err)
	}
}
