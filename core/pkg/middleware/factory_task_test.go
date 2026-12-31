package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
)

type stubOpsRepo struct{ op *models.Operation }

func (s stubOpsRepo) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if s.op != nil && s.op.OperationID == id {
		return *s.op, nil
	}
	return models.Operation{}, repository.ErrNotFound
}

type stubAgentRepo struct {
	repository.IAgentKeyRepository
	ak *models.AgentKey
}

func (s stubAgentRepo) FindByAgentKeyID(_ context.Context, _, id uuid.UUID) (models.AgentKey, error) {
	if s.ak != nil && s.ak.AgentKeyID == id {
		return *s.ak, nil
	}
	return models.AgentKey{}, repository.ErrNotFound
}

func TestFactoryTaskAuthNAndRESTGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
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
	tokSvc := factorytokens.New([]byte("0123456789abcdef0123456789abcdef"), stubOpsRepo{op: op}, stubAgentRepo{ak: ak})

	tok, _, err := tokSvc.Mint(context.Background(), factorytokens.MintInput{
		TaskID:      uuid.New(),
		OperationID: opID,
		SessionID:   uuid.New(),
		BuildID:     uuid.New(),
		Module:      "bob",
		Command:     "run_script",
		ActorUserID: userID,
		ActorAgent:  &models.TaskAgent{KeyID: agentID, Name: "Claude"},
		Declared:    []string{protocol.ScopeCredentialsWrite, protocol.ScopeMachinesRead},
		Username:    "alice",
	}, time.Minute)
	require.NoError(t, err)

	r := gin.New()
	r.Use(FactoryTaskAuthN(tokSvc, nil, stubAgentRepo{ak: ak}))
	r.Use(FactoryTaskRESTGate())
	r.POST("/api/v1/graphql", func(c *gin.Context) {
		ft := FactoryTaskInfoFromContext(c)
		c.JSON(http.StatusOK, gin.H{"scopes": ft.Scopes, "has": HasFactoryTaskAuth(c)})
	})
	r.GET("/api/v1/exports/credentials.csv", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/api/v1/operations", func(c *gin.Context) { c.Status(http.StatusOK) })

	// 1. Valid lgf_ token reaches POST /api/v1/graphql.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/graphql", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), protocol.ScopeCredentialsWrite)

	// 2. Permitted REST route with matching scope succeeds.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/exports/credentials.csv", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// 3. Unlisted REST route is blocked (403).
	req = httptest.NewRequest(http.MethodGet, "/api/v1/operations", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	// 4. Live agent key downgrade (AllowWrites=false) strips write scopes at verification time.
	ak.AllowWrites = false
	req = httptest.NewRequest(http.MethodPost, "/api/v1/graphql", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NotContains(t, w.Body.String(), protocol.ScopeCredentialsWrite)
	require.Contains(t, w.Body.String(), protocol.ScopeCredentialsRead)

	// 5. Tampered lgf_ token fails closed with 401.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/graphql", nil)
	req.Header.Set("Authorization", "Bearer "+tok+"x")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
