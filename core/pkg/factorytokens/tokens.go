// Package factorytokens mints and verifies short-lived per-task bearer tokens
// (lgf_...) handed to factories when a command declares api_scopes (docs:
// contracts/factory-api.md).
package factorytokens

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Operations reads an operation to check the queuing user's live membership.
type Operations interface {
	FindByID(ctx context.Context, id uuid.UUID) (models.Operation, error)
}

// AgentKeys reads an agent key to check its live settings for agent-queued tasks.
type AgentKeys interface {
	FindByAgentKeyID(ctx context.Context, userID, agentKeyID uuid.UUID) (models.AgentKey, error)
}

// Claims are the signed payload of an lgf_ factory task token.
type Claims struct {
	TaskID      string   `json:"task_id"`
	OperationID string   `json:"operation_id"`
	SessionID   string   `json:"session_id"`
	BuildID     string   `json:"build_id"`
	Module      string   `json:"module"`
	Command     string   `json:"command"`
	Username    string   `json:"username,omitempty"`
	AgentKeyID  string   `json:"agent_key_id,omitempty"`
	AgentName   string   `json:"agent_name,omitempty"`
	Scopes      []string `json:"scopes"`
	jwt.RegisteredClaims
}

// MintInput describes the task and caller for whom an lgf_ token is minted.
type MintInput struct {
	TaskID      uuid.UUID
	OperationID uuid.UUID
	SessionID   uuid.UUID
	BuildID     uuid.UUID
	Module      string
	Command     string
	ActorUserID uuid.UUID
	ActorAgent  *models.TaskAgent
	Declared    []string
	Username    string
}

// Service mints and verifies lgf_ tokens.
type Service struct {
	secret []byte
	ops    Operations
	agents AgentKeys
	now    func() time.Time
}

// New creates a factorytokens Service using the HMAC secret.
func New(secret []byte, ops Operations, agents AgentKeys) *Service {
	return &Service{secret: secret, ops: ops, agents: agents, now: time.Now}
}

// Mint computes effective_scopes = expand(Declared) ∩ caller_authority and
// signs a bearer token valid for ttl. Returns ("", nil, nil) when no scope
// is granted.
func (s *Service) Mint(ctx context.Context, in MintInput, ttl time.Duration) (string, []string, error) {
	if s == nil || len(s.secret) == 0 || len(in.Declared) == 0 {
		return "", nil, nil
	}
	scopes, err := s.effectiveScopes(ctx, in)
	if err != nil {
		return "", nil, err
	}
	if len(scopes) == 0 {
		return "", nil, nil
	}
	now := s.now().UTC()
	claims := Claims{
		TaskID:      in.TaskID.String(),
		OperationID: in.OperationID.String(),
		SessionID:   in.SessionID.String(),
		BuildID:     in.BuildID.String(),
		Module:      in.Module,
		Command:     in.Command,
		Username:    in.Username,
		Scopes:      scopes,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   in.ActorUserID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	if in.ActorAgent != nil && in.ActorAgent.KeyID != uuid.Nil {
		claims.AgentKeyID = in.ActorAgent.KeyID.String()
		claims.AgentName = in.ActorAgent.Name
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.secret)
	if err != nil {
		return "", nil, fmt.Errorf("sign factory task token: %w", err)
	}
	return protocol.FactoryTaskTokenPrefix + signed, scopes, nil
}

// Verify parses and validates an lgf_ token.
func (s *Service) Verify(raw string) (*Claims, error) {
	if s == nil || len(s.secret) == 0 {
		return nil, errors.New("factory task tokens are not configured")
	}
	if !strings.HasPrefix(raw, protocol.FactoryTaskTokenPrefix) {
		return nil, errors.New("missing lgf_ prefix")
	}
	tokStr := strings.TrimPrefix(raw, protocol.FactoryTaskTokenPrefix)
	var claims Claims
	tok, err := jwt.ParseWithClaims(tokStr, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return s.secret, nil
	}, jwt.WithTimeFunc(s.now))
	if err != nil || !tok.Valid {
		return nil, errors.New("invalid or expired factory task token")
	}
	if err := protocol.ValidateAPIScopes(claims.Scopes); err != nil || len(claims.Scopes) == 0 {
		return nil, errors.New("invalid factory task token scopes")
	}
	return &claims, nil
}

func (s *Service) effectiveScopes(ctx context.Context, in MintInput) ([]string, error) {
	expanded := protocol.ExpandAPIScopes(in.Declared)
	if len(expanded) == 0 {
		return nil, nil
	}
	// Core-initiated action tasks (no user actor) may only read session/build.
	if in.ActorUserID == uuid.Nil {
		var out []string
		for _, sc := range expanded {
			if sc == protocol.ScopeSessionRead || sc == protocol.ScopeBuildRead {
				out = append(out, sc)
			}
		}
		return out, nil
	}

	role := models.OperationRoleOperator
	if !models.IsPublicOperation(in.OperationID) && s.ops != nil {
		op, err := s.ops.FindByID(ctx, in.OperationID)
		if err != nil {
			if repository.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		memberRole, ok := memberRoleIn(&op, in.ActorUserID)
		if !ok {
			return nil, nil
		}
		role = models.CapRole(memberRole, models.OperationRoleOperator)
	}

	readOnly := role == models.OperationRoleViewer

	if in.ActorAgent != nil && in.ActorAgent.KeyID != uuid.Nil && s.agents != nil {
		ak, err := s.agents.FindByAgentKeyID(ctx, in.ActorUserID, in.ActorAgent.KeyID)
		if err != nil {
			if repository.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		if !ak.Enabled {
			return nil, nil
		}
		if !models.IsPublicOperation(in.OperationID) && len(ak.OperationScopes) > 0 {
			allowed := false
			for _, id := range ak.OperationScopes {
				if id == in.OperationID {
					allowed = true
					break
				}
			}
			if !allowed {
				return nil, nil
			}
		}
		capped := models.CapRole(role, ak.MaxRole)
		if capped == models.OperationRoleViewer || !ak.AllowWrites {
			readOnly = true
		}
	}

	if readOnly {
		return protocol.ReadOnlyAPIScopes(expanded), nil
	}
	return expanded, nil
}

func memberRoleIn(op *models.Operation, uid uuid.UUID) (models.OperationRole, bool) {
	for _, m := range op.Members {
		if m.UserID == uid {
			return m.Role, true
		}
	}
	return "", false
}

// Actor builds a protocol.Actor for a task, including Agent provenance when
// queued through an MCP agent key.
func Actor(t *models.MinionTask, username string) *protocol.Actor {
	if t == nil || t.IssuedBy == uuid.Nil {
		return nil
	}
	a := &protocol.Actor{Type: "user", ID: t.IssuedBy.String(), Name: username}
	if t.IssuedByAgent != nil && t.IssuedByAgent.KeyID != uuid.Nil {
		a.Agent = &protocol.ActorAgent{ID: t.IssuedByAgent.KeyID.String(), Name: t.IssuedByAgent.Name}
	}
	return a
}

// MintForTask mints an lgf_ token for a task call when svc != nil and declared
// is non-empty, returning ("", nil) when no scope is granted or on error.
func MintForTask(ctx context.Context, svc *Service, t *models.MinionTask, sess *models.MinionSession,
	module string, declared []string, username string, ttl time.Duration) (string, []string) {
	if svc == nil || t == nil || sess == nil || len(declared) == 0 {
		return "", nil
	}
	tok, scopes, err := svc.Mint(ctx, MintInput{
		TaskID:      t.TaskID,
		OperationID: t.OperationID,
		SessionID:   t.SessionID,
		BuildID:     sess.BuildID,
		Module:      module,
		Command:     t.Command,
		ActorUserID: t.IssuedBy,
		ActorAgent:  t.IssuedByAgent,
		Declared:    declared,
		Username:    username,
	}, ttl)
	if err != nil {
		return "", nil
	}
	return tok, scopes
}

// MintForHello mints an lgf_ token for a factory.hello hook call, delegating
// authority from the build creator (creator), narrowed to declared api_scopes.
// Returns ("", nil) when no scope is granted or on error.
func MintForHello(ctx context.Context, svc *Service, callID, operationID, sessionID, buildID uuid.UUID,
	module string, declared []string, creator models.ModuleActor, ttl time.Duration) (string, []string) {
	if svc == nil || len(declared) == 0 {
		return "", nil
	}
	var actorUserID uuid.UUID
	if creator.ID != "" {
		if parsed, err := uuid.Parse(creator.ID); err == nil {
			actorUserID = parsed
		}
	}
	tok, scopes, err := svc.Mint(ctx, MintInput{
		TaskID:      callID,
		OperationID: operationID,
		SessionID:   sessionID,
		BuildID:     buildID,
		Module:      module,
		Command:     "hello",
		ActorUserID: actorUserID,
		Declared:    declared,
		Username:    creator.Name,
	}, ttl)
	if err != nil {
		return "", nil
	}
	return tok, scopes
}
