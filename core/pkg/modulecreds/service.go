package modulecreds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

var (
	// ErrInvalidInput is returned for invalid module_type or instance.
	ErrInvalidInput = errors.New("invalid module credential input")
	// ErrNotFound is returned when no credential exists for the requested instance.
	ErrNotFound = errors.New("module credential not found")
	// ErrAlreadyExists is returned when creating a credential for an instance that already has one.
	ErrAlreadyExists = errors.New("module credential already exists")
)

// ModuleStatusLookup checks whether a module instance is currently blocked in
// the registry (optional; nil treats all instances as unblocked).
type ModuleStatusLookup interface {
	FindByInstance(ctx context.Context, instance string) (models.Module, error)
}

// Config configures the module credential service.
type Config struct {
	VHost          string
	CoreBrokerUser string
	AuthMode       string // models.ModuleBrokerAuthModeTransitional | Strict
}

// IssuedCredential is returned once on Create or Rotate. Password is never
// stored in plaintext and cannot be retrieved again.
type IssuedCredential struct {
	Credential models.ModuleCredential
	Password   string
	VHost      string
}

// ReconcileSummary reports the outcome of syncing MongoDB credentials to RabbitMQ.
type ReconcileSummary struct {
	Total  int
	Synced int
	Failed int
}

type cachedCred struct {
	cred      *models.ModuleCredential // nil means negative cache ("not found")
	expiresAt time.Time
}

const (
	authCacheTTL     = 30 * time.Second
	lastUsedThrottle = 5 * time.Minute
)

// Service manages per-module RabbitMQ credentials, synchronizes them to
// RabbitMQ via the Management HTTP API, and verifies AMQP user_id claims on
// logos.core.rpc.
type Service struct {
	repo    repository.IModuleCredentialRepository
	modules ModuleStatusLookup
	broker  BrokerAdmin
	cfg     Config
	logger  *zap.Logger
	now     func() time.Time

	cacheMu   sync.RWMutex
	byUser    map[string]cachedCred
	lastTouch map[string]time.Time
}

// NewService creates a module credential service.
func NewService(
	repo repository.IModuleCredentialRepository,
	modules ModuleStatusLookup,
	broker BrokerAdmin,
	cfg Config,
	logger *zap.Logger,
) *Service {
	if cfg.VHost == "" {
		cfg.VHost = "/"
	}
	if cfg.AuthMode == "" {
		cfg.AuthMode = models.ModuleBrokerAuthModeTransitional
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:      repo,
		modules:   modules,
		broker:    broker,
		cfg:       cfg,
		logger:    logger.With(zap.String("component", "module-credentials")),
		now:       func() time.Time { return time.Now().UTC() },
		byUser:    make(map[string]cachedCred),
		lastTouch: make(map[string]time.Time),
	}
}

// AuthMode returns the configured broker authentication mode ("transitional" or "strict").
func (s *Service) AuthMode() string { return s.cfg.AuthMode }

// IsStrict reports whether strict broker auth mode is active.
func (s *Service) IsStrict() bool { return s.cfg.AuthMode == models.ModuleBrokerAuthModeStrict }

// VHost returns the configured RabbitMQ vhost.
func (s *Service) VHost() string { return s.cfg.VHost }

// List returns provisioned module credentials, optionally narrowed by moduleType and search.
func (s *Service) List(ctx context.Context, moduleType, search string) ([]models.ModuleCredential, error) {
	if moduleType = strings.TrimSpace(moduleType); moduleType != "" {
		if err := ValidateModuleType(moduleType); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
	}
	return s.repo.List(ctx, moduleType, search)
}

// GetByInstance returns the credential for instance, or ErrNotFound.
func (s *Service) GetByInstance(ctx context.Context, instance string) (models.ModuleCredential, error) {
	cred, err := s.repo.FindByInstance(ctx, strings.TrimSpace(instance))
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return models.ModuleCredential{}, ErrNotFound
	}
	return cred, err
}

// Create provisions a new dedicated RabbitMQ user and ACLs for (moduleType, instance).
func (s *Service) Create(ctx context.Context, moduleType, instance string, by models.ModuleActor) (IssuedCredential, error) {
	moduleType = strings.TrimSpace(moduleType)
	instance = strings.TrimSpace(instance)

	if err := ValidateModuleType(moduleType); err != nil {
		return IssuedCredential{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	if err := ValidateInstance(instance); err != nil {
		return IssuedCredential{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	if _, err := s.repo.FindByInstance(ctx, instance); err == nil {
		return IssuedCredential{}, ErrAlreadyExists
	} else if !errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return IssuedCredential{}, fmt.Errorf("check existing credential: %w", err)
	}

	status := models.ModuleCredentialStatusActive
	if s.modules != nil {
		if mod, err := s.modules.FindByInstance(ctx, instance); err == nil {
			if mod.Type != "" && mod.Type != moduleType {
				return IssuedCredential{}, fmt.Errorf("%w: instance %q is already registered as type %q", ErrInvalidInput, instance, mod.Type)
			}
			if mod.Status == models.ModuleStatusBlocked {
				status = models.ModuleCredentialStatusDisabled
			}
		}
	}

	password, err := GeneratePassword()
	if err != nil {
		return IssuedCredential{}, err
	}
	hash, err := RabbitMQPasswordHash(password)
	if err != nil {
		return IssuedCredential{}, err
	}

	username := UsernameFor(moduleType, instance)
	if err := s.provisionBrokerUser(ctx, username, hash, moduleType, instance, status); err != nil {
		return IssuedCredential{}, fmt.Errorf("provision RabbitMQ user %q: %w", username, err)
	}

	now := s.now()
	actorCopy := by
	cred := &models.ModuleCredential{
		Instance:     instance,
		ModuleType:   moduleType,
		Username:     username,
		PasswordHash: hash,
		Status:       status,
		CreatedBy:    &actorCopy,
		LastSyncedAt: &now,
	}
	if err := s.repo.Create(ctx, cred); err != nil {
		// Best-effort rollback in RabbitMQ if the DB insert raced/failed.
		_ = s.broker.DeleteUser(ctx, username)
		if errors.Is(err, repository.ErrModuleCredentialExists) {
			return IssuedCredential{}, ErrAlreadyExists
		}
		return IssuedCredential{}, fmt.Errorf("store module credential: %w", err)
	}
	s.invalidateCache(username)

	s.logger.Info("module RabbitMQ credential created",
		zap.String("instance", instance),
		zap.String("module_type", moduleType),
		zap.String("username", username),
		zap.String("status", status),
		zap.String("by", by.ID),
	)

	saved, err := s.repo.FindByInstance(ctx, instance)
	if err != nil {
		saved = *cred
	}
	return IssuedCredential{Credential: saved, Password: password, VHost: s.cfg.VHost}, nil
}

// Rotate generates a fresh password for an existing module credential, updates
// RabbitMQ and MongoDB, and optionally force-closes active AMQP connections.
func (s *Service) Rotate(ctx context.Context, instance string, disconnect bool, by models.ModuleActor) (IssuedCredential, error) {
	instance = strings.TrimSpace(instance)
	existing, err := s.GetByInstance(ctx, instance)
	if err != nil {
		return IssuedCredential{}, err
	}

	password, err := GeneratePassword()
	if err != nil {
		return IssuedCredential{}, err
	}
	hash, err := RabbitMQPasswordHash(password)
	if err != nil {
		return IssuedCredential{}, err
	}

	if err := s.provisionBrokerUser(ctx, existing.Username, hash, existing.ModuleType, existing.Instance, existing.Status); err != nil {
		return IssuedCredential{}, fmt.Errorf("update RabbitMQ user %q: %w", existing.Username, err)
	}
	if disconnect {
		if err := s.broker.CloseUserConnections(ctx, existing.Username, "credentials rotated by operator"); err != nil {
			s.logger.Warn("failed to close connections after credential rotation",
				zap.String("instance", instance), zap.String("username", existing.Username), zap.Error(err))
		}
	}

	now := s.now()
	actorCopy := by
	updated, err := s.repo.UpdateRotation(ctx, instance, hash, &actorCopy, now)
	if err != nil {
		return IssuedCredential{}, fmt.Errorf("record credential rotation: %w", err)
	}
	_ = s.repo.RecordSync(ctx, instance, now, "")
	updated.LastSyncedAt = &now
	updated.LastSyncError = ""
	s.invalidateCache(existing.Username)

	s.logger.Info("module RabbitMQ credential rotated",
		zap.String("instance", instance),
		zap.String("username", existing.Username),
		zap.Bool("disconnect", disconnect),
		zap.String("by", by.ID),
	)

	return IssuedCredential{Credential: updated, Password: password, VHost: s.cfg.VHost}, nil
}

// Revoke deletes the RabbitMQ user, closes its active connections, and removes
// the credential record from MongoDB.
func (s *Service) Revoke(ctx context.Context, instance string) (bool, error) {
	instance = strings.TrimSpace(instance)
	existing, err := s.GetByInstance(ctx, instance)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if err := s.broker.CloseUserConnections(ctx, existing.Username, "credentials revoked by operator"); err != nil {
		s.logger.Warn("failed to close connections during credential revoke",
			zap.String("instance", instance), zap.String("username", existing.Username), zap.Error(err))
	}
	if err := s.broker.DeleteUser(ctx, existing.Username); err != nil {
		return false, fmt.Errorf("delete RabbitMQ user %q: %w", existing.Username, err)
	}

	ok, err := s.repo.Delete(ctx, instance)
	if err != nil {
		return false, fmt.Errorf("delete module credential: %w", err)
	}
	s.invalidateCache(existing.Username)

	s.logger.Info("module RabbitMQ credential revoked",
		zap.String("instance", instance),
		zap.String("username", existing.Username),
	)
	return ok, nil
}

// DisableForBlock disables the module's RabbitMQ account when an operator
// blocks the instance: strips vhost permissions and force-closes active AMQP
// connections. Missing credentials (legacy shared-account modules) are a no-op.
func (s *Service) DisableForBlock(ctx context.Context, instance string) error {
	existing, err := s.GetByInstance(ctx, instance)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := s.repo.UpdateStatus(ctx, existing.Instance, models.ModuleCredentialStatusDisabled); err != nil {
		return err
	}
	s.invalidateCache(existing.Username)

	now := s.now()
	var syncErr error
	if err := s.broker.ClearPermissions(ctx, s.cfg.VHost, existing.Username); err != nil {
		syncErr = err
	}
	if err := s.broker.CloseUserConnections(ctx, existing.Username, "module blocked by operator"); err != nil && syncErr == nil {
		syncErr = err
	}
	if syncErr != nil {
		_ = s.repo.RecordSync(ctx, existing.Instance, now, syncErr.Error())
		s.logger.Warn("failed to disable RabbitMQ user for blocked module",
			zap.String("instance", instance), zap.String("username", existing.Username), zap.Error(syncErr))
		return syncErr
	}
	_ = s.repo.RecordSync(ctx, existing.Instance, now, "")
	return nil
}

// EnableForUnblock restores the module's RabbitMQ permissions when an operator
// lifts a block. Missing credentials are a no-op.
func (s *Service) EnableForUnblock(ctx context.Context, instance string) error {
	existing, err := s.GetByInstance(ctx, instance)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := s.repo.UpdateStatus(ctx, existing.Instance, models.ModuleCredentialStatusActive); err != nil {
		return err
	}
	s.invalidateCache(existing.Username)

	now := s.now()
	if err := s.provisionBrokerUser(ctx, existing.Username, existing.PasswordHash, existing.ModuleType, existing.Instance, models.ModuleCredentialStatusActive); err != nil {
		_ = s.repo.RecordSync(ctx, existing.Instance, now, err.Error())
		s.logger.Warn("failed to restore RabbitMQ user for unblocked module",
			zap.String("instance", instance), zap.String("username", existing.Username), zap.Error(err))
		return err
	}
	_ = s.repo.RecordSync(ctx, existing.Instance, now, "")
	return nil
}

// ReconcileAll ensures every provisioned credential in MongoDB exists in
// RabbitMQ with the password hash and ACLs matching its current status and
// core's auth mode (transitional vs strict). Safe to run at startup and on
// demand after broker recreation or mode changes.
func (s *Service) ReconcileAll(ctx context.Context) (ReconcileSummary, error) {
	creds, err := s.repo.List(ctx, "", "")
	if err != nil {
		return ReconcileSummary{}, fmt.Errorf("list module credentials: %w", err)
	}
	summary := ReconcileSummary{Total: len(creds)}
	now := s.now()
	for _, cred := range creds {
		err := s.provisionBrokerUser(ctx, cred.Username, cred.PasswordHash, cred.ModuleType, cred.Instance, cred.Status)
		if err != nil {
			summary.Failed++
			_ = s.repo.RecordSync(ctx, cred.Instance, now, err.Error())
			s.logger.Warn("failed to reconcile module RabbitMQ credential",
				zap.String("instance", cred.Instance),
				zap.String("username", cred.Username),
				zap.Error(err),
			)
			continue
		}
		if cred.Status == models.ModuleCredentialStatusDisabled {
			_ = s.broker.CloseUserConnections(ctx, cred.Username, "module blocked")
		}
		summary.Synced++
		_ = s.repo.RecordSync(ctx, cred.Instance, now, "")
	}
	if summary.Total > 0 {
		s.logger.Info("reconciled module RabbitMQ credentials",
			zap.String("auth_mode", s.cfg.AuthMode),
			zap.Int("total", summary.Total),
			zap.Int("synced", summary.Synced),
			zap.Int("failed", summary.Failed),
		)
	}
	return summary, nil
}

func (s *Service) provisionBrokerUser(ctx context.Context, username, passwordHash, moduleType, instance, status string) error {
	if s.broker == nil {
		return fmt.Errorf("%w: broker management client not configured", ErrBrokerUnavailable)
	}
	if err := s.broker.PutUser(ctx, username, passwordHash); err != nil {
		return err
	}
	if status == models.ModuleCredentialStatusDisabled {
		return s.broker.ClearPermissions(ctx, s.cfg.VHost, username)
	}
	perms := PermissionsFor(moduleType, instance, s.IsStrict())
	return s.broker.SetPermissions(ctx, s.cfg.VHost, username, perms)
}

// Authorize implements messaging.RPCAuthorizer for logos.core.rpc deliveries.
//
// RabbitMQ validates amqpUserID whenever the publisher sets it, so a non-empty
// amqpUserID cryptographically identifies the authenticated broker account.
func (s *Service) Authorize(ctx context.Context, amqpUserID string, req messaging.Envelope) (messaging.CallerAuth, error) {
	if amqpUserID == "" {
		if s.IsStrict() {
			return messaging.CallerAuth{}, &messaging.RPCError{
				Code:    messaging.CodeUnauthorized,
				Message: "AMQP user_id is required in strict broker auth mode; upgrade the module SDK and use per-module credentials",
			}
		}
		return messaging.CallerAuth{State: models.ModuleBrokerAuthUnverified, User: ""}, nil
	}

	if s.cfg.CoreBrokerUser != "" && amqpUserID == s.cfg.CoreBrokerUser {
		if s.IsStrict() {
			return messaging.CallerAuth{}, &messaging.RPCError{
				Code:    messaging.CodeUnauthorized,
				Message: "shared core RabbitMQ credentials are not allowed in strict mode; provision per-module credentials",
			}
		}
		return messaging.CallerAuth{State: models.ModuleBrokerAuthShared, User: amqpUserID}, nil
	}

	cred, err := s.lookupByUsername(ctx, amqpUserID)
	if err != nil {
		return messaging.CallerAuth{}, fmt.Errorf("lookup broker credential %q: %w", amqpUserID, err)
	}
	if cred == nil {
		return messaging.CallerAuth{}, &messaging.RPCError{
			Code:    messaging.CodeUnauthorized,
			Message: fmt.Sprintf("unknown module broker credential %q", amqpUserID),
		}
	}
	if cred.Status != models.ModuleCredentialStatusActive {
		return messaging.CallerAuth{}, &messaging.RPCError{
			Code:    messaging.CodeInstanceBlocked,
			Message: fmt.Sprintf("module broker credential for %q is disabled", cred.Instance),
		}
	}

	if err := verifyEnvelopeIdentity(cred, req); err != nil {
		s.logger.Warn("rejected RPC with mismatched broker identity",
			zap.String("amqp_user", amqpUserID),
			zap.String("bound_type", cred.ModuleType),
			zap.String("bound_instance", cred.Instance),
			zap.String("op", req.Type),
			zap.String("source_service", req.Source.Service),
			zap.String("source_instance", req.Source.Instance),
			zap.Error(err),
		)
		return messaging.CallerAuth{}, &messaging.RPCError{
			Code:    messaging.CodeUnauthorized,
			Message: err.Error(),
		}
	}

	s.maybeTouchLastUsed(amqpUserID)
	return messaging.CallerAuth{State: models.ModuleBrokerAuthVerified, User: amqpUserID}, nil
}

// verifyEnvelopeIdentity checks that an RPC envelope's source, operation class,
// and payload identity fields match the credential's bound (module_type, instance).
func verifyEnvelopeIdentity(cred *models.ModuleCredential, req messaging.Envelope) error {
	if req.Source.Instance != "" && req.Source.Instance != cred.Instance {
		return fmt.Errorf("envelope source.instance %q does not match credential instance %q", req.Source.Instance, cred.Instance)
	}
	if req.Source.Service != "" && req.Source.Service != cred.ModuleType {
		return fmt.Errorf("envelope source.service %q does not match credential module_type %q", req.Source.Service, cred.ModuleType)
	}

	switch {
	case req.Type == "module.register":
		var p struct {
			ModuleType string `json:"module_type"`
			Instance   string `json:"instance"`
			RPCQueue   string `json:"rpc_queue"`
		}
		if err := json.Unmarshal(req.Payload, &p); err == nil {
			if p.ModuleType != "" && p.ModuleType != cred.ModuleType {
				return fmt.Errorf("register module_type %q does not match credential module_type %q", p.ModuleType, cred.ModuleType)
			}
			if p.Instance != "" && p.Instance != cred.Instance {
				return fmt.Errorf("register instance %q does not match credential instance %q", p.Instance, cred.Instance)
			}
			wantQueue := RPCQueueFor(cred.ModuleType, cred.Instance)
			if p.RPCQueue != "" && p.RPCQueue != wantQueue {
				return fmt.Errorf("register rpc_queue %q does not match credential queue %q", p.RPCQueue, wantQueue)
			}
		}
	case req.Type == "module.heartbeat" || req.Type == "module.deregister":
		var p struct {
			Instance string `json:"instance"`
		}
		if err := json.Unmarshal(req.Payload, &p); err == nil {
			if p.Instance != "" && p.Instance != cred.Instance {
				return fmt.Errorf("%s instance %q does not match credential instance %q", req.Type, p.Instance, cred.Instance)
			}
		}
	case strings.HasPrefix(req.Type, "factory."):
		if cred.ModuleType != protocol.ServiceFactory {
			return fmt.Errorf("operation %q requires a factory credential, got %q", req.Type, cred.ModuleType)
		}
		if req.Source.Instance != cred.Instance {
			return fmt.Errorf("operation %q requires source.instance %q", req.Type, cred.Instance)
		}
	case strings.HasPrefix(req.Type, "distribution."):
		if cred.ModuleType != protocol.ServiceChannel {
			return fmt.Errorf("operation %q requires a channel credential, got %q", req.Type, cred.ModuleType)
		}
		if req.Source.Instance != cred.Instance {
			return fmt.Errorf("operation %q requires source.instance %q", req.Type, cred.Instance)
		}
	}
	return nil
}

func (s *Service) lookupByUsername(ctx context.Context, username string) (*models.ModuleCredential, error) {
	now := s.now()
	s.cacheMu.RLock()
	entry, ok := s.byUser[username]
	s.cacheMu.RUnlock()
	if ok && now.Before(entry.expiresAt) {
		return entry.cred, nil
	}

	cred, err := s.repo.FindByUsername(ctx, username)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		s.cacheMu.Lock()
		s.byUser[username] = cachedCred{cred: nil, expiresAt: now.Add(authCacheTTL)}
		s.cacheMu.Unlock()
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	copyCred := cred
	s.cacheMu.Lock()
	s.byUser[username] = cachedCred{cred: &copyCred, expiresAt: now.Add(authCacheTTL)}
	s.cacheMu.Unlock()
	return &copyCred, nil
}

func (s *Service) invalidateCache(username string) {
	s.cacheMu.Lock()
	delete(s.byUser, username)
	s.cacheMu.Unlock()
}

func (s *Service) maybeTouchLastUsed(username string) {
	now := s.now()
	s.cacheMu.Lock()
	last := s.lastTouch[username]
	if now.Sub(last) < lastUsedThrottle {
		s.cacheMu.Unlock()
		return
	}
	s.lastTouch[username] = now
	s.cacheMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.repo.TouchLastUsed(ctx, username, now)
	}()
}
