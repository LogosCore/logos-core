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

// An agent key gives a minion a command only when it allows commands; any
// other change of a task (a tunnel's cap) stays refused.
func TestQueueTaskTakesACommandingAgent(t *testing.T) {
	r := &minionTaskResolver{sessions: noSessions{}}
	id := uuid.NewString()
	agentCtx := func(a *gqlctx.AgentInfo) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: uuid.NewString(), Agent: a})
	}
	if _, err := r.QueueMinionTask(agentCtx(&gqlctx.AgentInfo{AllowWrites: true}), id, "shell", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("writes alone: %v", err)
	}
	if _, err := r.QueueMinionTask(agentCtx(&gqlctx.AgentInfo{AllowCommands: true}), id, "shell", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "not found") {
		t.Fatalf("commands allowed: %v", err)
	}
	if _, err := r.session(agentCtx(&gqlctx.AgentInfo{AllowCommands: true}), id, models.OperationRoleOperator); err == nil ||
		!strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("another change: %v", err)
	}
	if v := issuedVia(agentCtx(&gqlctx.AgentInfo{AgentKeyID: uuid.NewString(), Name: "Claude"})); v == nil || v.Name != "Claude" {
		t.Fatalf("issued via %+v", v)
	}
	if issuedVia(context.Background()) != nil {
		t.Fatal("a person gives it themselves")
	}
}

func TestValidateAgentCommands(t *testing.T) {
	got, err := validateAgentCommands([]string{" shell ", "", "shell", "screenshot"})
	if err != nil || strings.Join(got, ",") != "shell,screenshot" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := validateAgentCommands([]string{"rm -rf"}); err == nil {
		t.Fatal("a space in an id")
	}
}
