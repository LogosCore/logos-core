package factorytokens

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
)

type fakeOps struct {
	op *models.Operation
}

func (f fakeOps) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if f.op != nil && f.op.OperationID == id {
		return *f.op, nil
	}
	return models.Operation{}, repository.ErrNotFound
}

type fakeAgents struct {
	ak *models.AgentKey
}

func (f fakeAgents) FindByAgentKeyID(_ context.Context, _, id uuid.UUID) (models.AgentKey, error) {
	if f.ak != nil && f.ak.AgentKeyID == id {
		return *f.ak, nil
	}
	return models.AgentKey{}, repository.ErrNotFound
}

func TestMintAndVerifyScopes(t *testing.T) {
	opID := uuid.New()
	userID := uuid.New()
	agentID := uuid.New()

	op := &models.Operation{
		OperationID: opID,
		Members:     []models.OperationMember{{UserID: userID, Role: models.OperationRoleAdmin}},
	}
	ak := &models.AgentKey{
		AgentKeyID:  agentID,
		Enabled:     true,
		MaxRole:     models.OperationRoleOperator,
		AllowWrites: true,
	}

	svc := New([]byte("0123456789abcdef0123456789abcdef"), fakeOps{op: op}, fakeAgents{ak: ak})

	// Operator gets expanded read+write scopes.
	tok, scopes, err := svc.Mint(context.Background(), MintInput{
		TaskID:      uuid.New(),
		OperationID: opID,
		SessionID:   uuid.New(),
		BuildID:     uuid.New(),
		Module:      "bob",
		Command:     "secretsdump",
		ActorUserID: userID,
		Declared:    []string{protocol.ScopeCredentialsWrite, protocol.ScopeWikiWrite},
		Username:    "alice",
	}, time.Minute)
	require.NoError(t, err)
	require.Contains(t, tok, protocol.FactoryTaskTokenPrefix)
	require.Equal(t, []string{protocol.ScopeCredentialsRead, protocol.ScopeCredentialsWrite, protocol.ScopeWikiRead, protocol.ScopeWikiWrite}, scopes)

	claims, err := svc.Verify(tok)
	require.NoError(t, err)
	require.Equal(t, "alice", claims.Username)
	require.Equal(t, scopes, claims.Scopes)

	// Agent key with AllowWrites=false strips *:write scopes.
	ak.AllowWrites = false
	_, roScopes, err := svc.Mint(context.Background(), MintInput{
		TaskID:      uuid.New(),
		OperationID: opID,
		SessionID:   uuid.New(),
		BuildID:     uuid.New(),
		Module:      "bob",
		Command:     "secretsdump",
		ActorUserID: userID,
		ActorAgent:  &models.TaskAgent{KeyID: agentID, Name: "Claude"},
		Declared:    []string{protocol.ScopeCredentialsWrite, protocol.ScopeSessionRead},
	}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, []string{protocol.ScopeSessionRead, protocol.ScopeCredentialsRead}, roScopes)

	// Core-initiated task (zero UserID) only keeps session:read / build:read.
	_, coreScopes, err := svc.Mint(context.Background(), MintInput{
		TaskID:      uuid.New(),
		OperationID: opID,
		SessionID:   uuid.New(),
		BuildID:     uuid.New(),
		Module:      "bob",
		Command:     "ls",
		Declared:    []string{protocol.ScopeSessionRead, protocol.ScopeMachinesWrite},
	}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, []string{protocol.ScopeSessionRead}, coreScopes)
}
