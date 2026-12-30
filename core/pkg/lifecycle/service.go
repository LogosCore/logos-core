// Package lifecycle implements the module-lifecycle control-plane business
// logic: the register/heartbeat/deregister RPC handlers and the liveness reaper.
// It is transport-agnostic — handlers match messaging.OpHandler and depend only
// on the registry repository and an event emitter, so they unit-test without a
// broker or Mongo.
package lifecycle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/modulegate"
	"github.com/logoscore/logos-core/core/pkg/payloadcrypto"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Operation type names selected by the envelope `type` field.
const (
	OpRegister   = "module.register"
	OpHeartbeat  = "module.heartbeat"
	OpDeregister = "module.deregister"
)

// Lifecycle audit event names, emitted on the logos.events topic exchange.
const (
	EventRegistered   = "registered"
	EventDeregistered = "deregistered"
	EventDeclaredDead = "declared_dead"
	EventBlocked      = "blocked"
	EventUnblocked    = "unblocked"
	EventDeleted      = "deleted"
	eventEnvelopeType = "module." // type becomes "module.<event>"
	eventVersion      = "1.0"
)

// EventEmitter publishes lifecycle audit events. Satisfied by
// messaging.EventPublisher; faked in tests.
type EventEmitter interface {
	Publish(ctx context.Context, routingKey string, env messaging.Envelope) error
}

// RegistrationInvalidator drops a cached "registered" marker for an instance so
// the data-plane registration gate stops accepting it immediately on
// deregister/death. Satisfied by *modulegate.Gate; nil-safe (skipped) in tests.
type RegistrationInvalidator interface {
	Invalidate(ctx context.Context, instance string)
}

// ModuleEventPublisher publishes module lifecycle changes onto the in-process
// event bus so GraphQL subscribers (the Modules admin page) update in real
// time. Distinct from the AMQP EventEmitter audit stream: this is the in-core
// fan-out to live SPA clients. Satisfied by eventbus.IEventBus; nil-safe
// (skipped) in tests.
type ModuleEventPublisher interface {
	Publish(event eventbus.Event)
}

// ManagementHooks connects the lifecycle handlers to module management.
// Satisfied by *modulemgmt.Service; nil-safe (management is then inert: a
// declared manifest is still validated and stored, and the register reply
// carries an empty revision-0 config).
type ManagementHooks interface {
	// ManagementConfigFor is the config for a registering instance, given the
	// revision the process reports applied (the implementation raises the
	// desired revision past it when the store is behind).
	ManagementConfigFor(ctx context.Context, moduleName, instance string, manifest *protocol.ManagementManifest, appliedRevision int64) (protocol.ManagementConfig, error)
	// HeartbeatApplied reports the revision an instance says it applied; the
	// implementation pushes asynchronously when that differs from the desired
	// revision.
	HeartbeatApplied(instance string, appliedRevision int64)
}

// DistributionHooks connects the lifecycle handlers to file distribution
// (distribution.Notifier); nil-safe: a declaration is still validated and
// stored.
type DistributionHooks interface {
	// Registered says instance registered declaring distribution: a new
	// process, owed its whole set of strategies.
	Registered(instance string)
}

// CredentialHooks connects operator block/unblock actions to per-module
// RabbitMQ credentials (modulecreds.Service); nil-safe when omitted in tests.
type CredentialHooks interface {
	DisableForBlock(ctx context.Context, instance string) error
	EnableForUnblock(ctx context.Context, instance string) error
}

// Config carries the bootstrap values handed back to a module on register and
// the liveness parameters used by the reaper.
type Config struct {
	HeartbeatInterval    time.Duration
	HeartbeatGraceMisses int
	Policy               map[string]any
	FeatureFlags         map[string]any
}

// Service handles the three lifecycle RPC operations.
type Service struct {
	repo        repository.IModuleRegistryRepository
	emitter     EventEmitter
	invalidator RegistrationInvalidator
	publisher   ModuleEventPublisher
	mgmt        ManagementHooks
	dist        DistributionHooks
	creds       CredentialHooks
	logger      *zap.Logger
	cfg         Config
	now         func() time.Time
}

// SetManagement attaches module management. Separate from NewService because
// management depends on the RPC client, which is built after the service.
func (s *Service) SetManagement(m ManagementHooks) { s.mgmt = m }

// SetDistribution attaches file distribution, built after the RPC client as
// management is.
func (s *Service) SetDistribution(d DistributionHooks) { s.dist = d }

// SetCredentials attaches per-module RabbitMQ credential lifecycle hooks so
// blocking/unblocking an instance immediately revokes/restores broker access.
func (s *Service) SetCredentials(c CredentialHooks) { s.creds = c }

// NewService builds the lifecycle service. emitter may be nil (AMQP audit
// events are then skipped) so core can run with the broker present but events
// unused in tests. invalidator may be nil (gate cache busting is then skipped).
// publisher may be nil (in-process bus fan-out is then skipped).
func NewService(repo repository.IModuleRegistryRepository, emitter EventEmitter, invalidator RegistrationInvalidator, publisher ModuleEventPublisher, cfg Config, logger *zap.Logger) *Service {
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = 30 * time.Second
	}
	if cfg.HeartbeatGraceMisses <= 0 {
		cfg.HeartbeatGraceMisses = 3
	}
	return &Service{
		repo:        repo,
		emitter:     emitter,
		invalidator: invalidator,
		publisher:   publisher,
		logger:      logger.With(zap.String("component", "lifecycle")),
		cfg:         cfg,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// --- request/reply payload shapes (contract module-lifecycle.md) ---

type registerRequest struct {
	ModuleType  string `json:"module_type"`
	ModuleName  string `json:"module_name"`
	Instance    string `json:"instance"`
	Version     string `json:"version"`
	RPCQueue    string `json:"rpc_queue"`
	Description string `json:"description"`
	// Icon is the module's optional SVG icon.
	Icon string `json:"icon"`
	// IconLight is its optional icon for light themes, sent with an Icon.
	IconLight string `json:"icon_light"`
	// Management is the optional management manifest.
	Management *protocol.ManagementManifest `json:"management"`
	// AppliedRevision is the config revision the process has applied (0 for
	// a fresh process that has not received any).
	AppliedRevision int64 `json:"applied_revision"`
	// Connection is the optional minion connection schema (channels).
	Connection *protocol.ConnectionSchema `json:"connection"`
	// Build is the optional build schema (factories).
	Build *protocol.BuildSchema `json:"build"`
	// Dev registers a development instance (factories,
	// protocol.RegisterFieldDev).
	Dev bool `json:"dev"`
	// Distribution is the optional distribution declaration (channels that
	// distribute files).
	Distribution *protocol.DistributionSchema `json:"distribution"`
}

type registerReply struct {
	Instance                 string         `json:"instance"`
	Registered               bool           `json:"registered"`
	HeartbeatIntervalSeconds int            `json:"heartbeat_interval_seconds"`
	HeartbeatGraceMisses     int            `json:"heartbeat_grace_misses"`
	Config                   registerConfig `json:"config"`
	// LinkSecret is what the instance's requests to core's module
	// endpoints carry from now on (docs: contracts/module-lifecycle, The
	// link secret): new at every registration.
	LinkSecret string `json:"link_secret"`
}

type registerConfig struct {
	Policy       map[string]any `json:"policy"`
	FeatureFlags map[string]any `json:"feature_flags"`
	// Management is the instance's effective config; present only when the
	// module declared a manifest.
	Management *protocol.ManagementConfig `json:"management,omitempty"`
}

type heartbeatRequest struct {
	Instance string         `json:"instance"`
	Status   string         `json:"status"`
	Metrics  map[string]any `json:"metrics"`
	// AppliedRevision is the config revision the module has processed. A
	// pointer so a module that does not send it leaves the stored value alone.
	AppliedRevision *int64 `json:"applied_revision"`
}

type heartbeatReply struct {
	Instance      string `json:"instance"`
	Ack           bool   `json:"ack"`
	ConfigChanged bool   `json:"config_changed"`
}

type deregisterRequest struct {
	Instance string `json:"instance"`
	Reason   string `json:"reason"`
}

type deregisterReply struct {
	Instance     string `json:"instance"`
	Deregistered bool   `json:"deregistered"`
}

// HandleRegister implements the module.register operation.
func (s *Service) HandleRegister(ctx context.Context, req messaging.Envelope) (any, error) {
	var p registerRequest
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, validationErr("malformed register payload")
	}
	if p.ModuleType == "" || p.ModuleName == "" || p.Instance == "" || p.RPCQueue == "" {
		return nil, validationErr("module_type, module_name, instance and rpc_queue are required")
	}

	reg := &models.Module{
		Type:            p.ModuleType,
		Name:            p.ModuleName,
		Instance:        p.Instance,
		Version:         p.Version,
		RPCQueue:        p.RPCQueue,
		Description:     p.Description,
		RegisteredAt:    s.now(),
		AppliedRevision: p.AppliedRevision,
	}
	if callerAuth, ok := messaging.CallerAuthFromContext(ctx); ok {
		reg.BrokerAuth = callerAuth.State
		reg.BrokerUser = callerAuth.User
	}
	if p.Management != nil {
		if err := protocol.ValidateManifest(*p.Management); err != nil {
			return nil, validationErr("invalid management manifest: " + err.Error())
		}
		hash, err := manifestHash(*p.Management)
		if err != nil {
			return nil, validationErr("invalid management manifest: " + err.Error())
		}
		reg.Manifest = &models.ModuleManifest{ManagementManifest: *p.Management}
		reg.ManifestHash = hash
	}
	if p.Connection != nil {
		if err := protocol.ValidateConnectionSchema(*p.Connection); err != nil {
			return nil, validationErr("invalid connection schema: " + err.Error())
		}
		reg.Connection = &models.ModuleConnectionSchema{ConnectionSchema: *p.Connection}
	}
	if p.Dev {
		if p.ModuleType != protocol.ServiceFactory {
			return nil, validationErr("only factories register development instances")
		}
		reg.Dev = true
	}
	if p.Build != nil {
		if p.ModuleType != protocol.ServiceFactory {
			return nil, validationErr("only factories declare a build schema")
		}
		if err := protocol.ValidateBuildSchema(*p.Build); err != nil {
			return nil, validationErr("invalid build schema: " + err.Error())
		}
		// Suites without a dot are core's, and core must implement them; a
		// factory's own names carry its module_name (docs: Codecs).
		suites := []string{p.Build.Crypto}
		for _, t := range p.Build.Targets {
			suites = append(suites, t.Crypto)
		}
		for _, c := range suites {
			if c != "" && !protocol.IsFactoryCodec(c) && !payloadcrypto.Supported(c) {
				return nil, validationErr(fmt.Sprintf("unsupported crypto suite %q: core implements %s",
					c, strings.Join(payloadcrypto.Suites(), ", ")))
			}
		}
		if err := protocol.ValidateCodecOwner(*p.Build, p.ModuleName); err != nil {
			return nil, validationErr("invalid build schema: " + err.Error())
		}
		reg.Build = &models.ModuleBuildSchema{BuildSchema: *p.Build}
	}
	if p.Distribution != nil {
		if p.ModuleType != protocol.ServiceChannel {
			return nil, validationErr("only channels declare a distribution")
		}
		if err := protocol.ValidateDistributionSchema(*p.Distribution); err != nil {
			return nil, validationErr("invalid distribution: " + err.Error())
		}
		reg.Distribution = &models.ModuleDistributionSchema{DistributionSchema: *p.Distribution}
	}
	if p.Icon != "" {
		// An icon is cosmetic: a module with a broken one still registers,
		// and the UI shows its type's default.
		if err := protocol.ValidateIcon(p.Icon); err != nil {
			s.logger.Warn("module icon refused", zap.String("instance", p.Instance), zap.Error(err))
		} else {
			reg.Icon = p.Icon
		}
	}
	if p.IconLight != "" {
		// Only with an icon: alone it would leave dark themes on the default.
		if reg.Icon == "" {
			s.logger.Warn("module light icon ignored without an icon", zap.String("instance", p.Instance))
		} else if err := protocol.ValidateIcon(p.IconLight); err != nil {
			s.logger.Warn("module light icon refused", zap.String("instance", p.Instance), zap.Error(err))
		} else {
			reg.IconLight = p.IconLight
		}
	}
	// A new link secret, and the one before kept a while: a link the module
	// opens as it registers again may carry the earlier one.
	secret, hash, err := modulegate.NewLinkSecret()
	if err != nil {
		return nil, fmt.Errorf("make a link secret: %w", err)
	}
	reg.LinkSecretHashes = []string{hash}
	if before, err := s.repo.FindByInstance(ctx, p.Instance); err == nil && len(before.LinkSecretHashes) > 0 {
		reg.LinkSecretHashes = append(reg.LinkSecretHashes, before.LinkSecretHashes[0])
	}
	if err := s.repo.Upsert(ctx, reg); err != nil {
		if errors.Is(err, repository.ErrInstanceBlocked) {
			s.logger.Info("registration refused: the instance is blocked", zap.String("instance", p.Instance))
			return nil, &messaging.RPCError{
				Code:    messaging.CodeInstanceBlocked,
				Message: fmt.Sprintf("an operator blocked instance %q; core refuses it until it is unblocked", p.Instance),
			}
		}
		return nil, fmt.Errorf("persist registration: %w", err)
	}
	// The data plane's gate re-reads what the instance is now: a channel that
	// registered without its connection schema carries no minions from here
	// on, not after the gate's cache expires.
	if s.invalidator != nil {
		s.invalidator.Invalidate(ctx, p.Instance)
	}

	var mgmtCfg *protocol.ManagementConfig
	if p.Management != nil {
		cfg := protocol.ManagementConfig{Revision: 0, Values: map[string]any{}}
		if s.mgmt != nil {
			var err error
			cfg, err = s.mgmt.ManagementConfigFor(ctx, p.ModuleName, p.Instance, p.Management, p.AppliedRevision)
			if err != nil {
				return nil, fmt.Errorf("load management config: %w", err)
			}
		}
		mgmtCfg = &cfg
	}

	if s.dist != nil && reg.Distribution != nil {
		// A new process holds no strategies: its whole set follows, once the
		// reply is on its way.
		s.dist.Registered(p.Instance)
	}

	s.emit(ctx, p.ModuleType, p.Instance, EventRegistered)
	s.publishBus(eventbus.NewModuleRegisteredEvent(
		eventbus.ServiceActor(p.Instance),
		eventbus.ModuleEventPayload{Instance: p.Instance, Type: p.ModuleType, Status: models.ModuleStatusRegistered},
	))
	s.logger.Info("module registered",
		zap.String("module_type", p.ModuleType),
		zap.String("module_name", p.ModuleName),
		zap.String("instance", p.Instance),
		zap.String("version", p.Version))

	return registerReply{
		Instance:                 p.Instance,
		Registered:               true,
		HeartbeatIntervalSeconds: int(s.cfg.HeartbeatInterval.Seconds()),
		HeartbeatGraceMisses:     s.cfg.HeartbeatGraceMisses,
		LinkSecret:               secret,
		Config: registerConfig{
			Policy:       orEmptyMap(s.cfg.Policy),
			FeatureFlags: orEmptyMap(s.cfg.FeatureFlags),
			Management:   mgmtCfg,
		},
	}, nil
}

// manifestHash fingerprints a manifest (sha256 of its JSON encoding), so a
// changed declaration is visible without diffing documents.
func manifestHash(m protocol.ManagementManifest) (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// HandleHeartbeat implements the module.heartbeat operation.
func (s *Service) HandleHeartbeat(ctx context.Context, req messaging.Envelope) (any, error) {
	var p heartbeatRequest
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, validationErr("malformed heartbeat payload")
	}
	if p.Instance == "" {
		return nil, validationErr("instance is required")
	}

	found, err := s.repo.TouchHeartbeat(ctx, p.Instance, p.Status, p.Metrics, p.AppliedRevision, s.now())
	if err != nil {
		return nil, fmt.Errorf("touch heartbeat: %w", err)
	}
	if !found {
		return nil, &messaging.RPCError{
			Code:    messaging.CodeUnknownInstance,
			Message: fmt.Sprintf("no active registration for instance %q", p.Instance),
		}
	}

	// Live UI: last heartbeat, health and status values just changed. The
	// subscription refetches the row, so the payload only needs the instance;
	// TouchHeartbeat matched, so the row is registered.
	s.publishBus(eventbus.NewModuleUpdatedEvent(eventbus.ServiceActor(p.Instance), eventbus.ModuleEventPayload{
		Instance: p.Instance, Status: models.ModuleStatusRegistered, Heartbeat: true,
	}))

	// Drift repair: if the module's applied revision differs from the desired
	// config revision, push in the background. config_changed stays false — core pushes, the
	// module does not pull.
	if s.mgmt != nil && p.AppliedRevision != nil {
		s.mgmt.HeartbeatApplied(p.Instance, *p.AppliedRevision)
	}

	return heartbeatReply{Instance: p.Instance, Ack: true, ConfigChanged: false}, nil
}

// HandleDeregister implements the module.deregister operation (module-initiated
// over RPC). The shared deregister transition lives in Deregister so the
// GraphQL admin "remove" path behaves identically.
func (s *Service) HandleDeregister(ctx context.Context, req messaging.Envelope) (any, error) {
	var p deregisterRequest
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, validationErr("malformed deregister payload")
	}
	if p.Instance == "" {
		return nil, validationErr("instance is required")
	}

	// The module deregistered itself → attribute the event to the instance.
	found, err := s.Deregister(ctx, p.Instance, p.Reason, eventbus.ServiceActor(p.Instance))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, &messaging.RPCError{
			Code:    messaging.CodeUnknownInstance,
			Message: fmt.Sprintf("no active registration for instance %q", p.Instance),
		}
	}

	return deregisterReply{Instance: p.Instance, Deregistered: true}, nil
}

// Deregister transitions a registered instance to deregistered and fans the
// change out to every observer: it busts the data-plane registration-gate
// cache, emits the AMQP audit event, and publishes a module.deregistered event
// on the in-process bus. Called by the module.deregister RPC handler: a module
// leaving on a clean shutdown. Returns false (with a nil error) when the
// instance has no active registration, which the handler answers with
// unknown_instance.
func (s *Service) Deregister(ctx context.Context, instance, reason string, actor eventbus.Actor) (bool, error) {
	// Look up first so the audit event can carry the module_type.
	existing, err := s.repo.FindByInstance(ctx, instance)
	moduleType := ""
	if err == nil {
		moduleType = existing.Type
	}

	found, err := s.repo.MarkDeregistered(ctx, instance, reason, s.now())
	if err != nil {
		return false, fmt.Errorf("mark deregistered: %w", err)
	}
	if !found {
		return false, nil
	}

	if s.invalidator != nil {
		s.invalidator.Invalidate(ctx, instance)
	}
	s.emit(ctx, moduleType, instance, EventDeregistered)
	s.publishBus(eventbus.NewModuleDeregisteredEvent(
		actor,
		eventbus.ModuleEventPayload{Instance: instance, Type: moduleType, Status: models.ModuleStatusDeregistered},
	))
	s.logger.Info("module deregistered",
		zap.String("instance", instance),
		zap.String("reason", reason))

	return found, nil
}

// Block blocks an instance whatever its state, recording by and reason: core
// refuses its registrations (instance_blocked), heartbeats (unknown_instance,
// which only leads it to ask to register again) and traffic. A running
// instance is cut off at once: the registration-gate cache is busted. Returns
// false when there is no such instance or it is blocked already.
func (s *Service) Block(ctx context.Context, instance, reason string, by models.ModuleActor, actor eventbus.Actor) (bool, error) {
	existing, _ := s.repo.FindByInstance(ctx, instance)
	ok, err := s.repo.Block(ctx, instance, reason, by, s.now())
	if err != nil {
		return false, fmt.Errorf("block: %w", err)
	}
	if !ok {
		return false, nil
	}
	if s.invalidator != nil {
		s.invalidator.Invalidate(ctx, instance)
	}
	if s.creds != nil {
		if err := s.creds.DisableForBlock(ctx, instance); err != nil {
			s.logger.Warn("failed to disable RabbitMQ credential on block",
				zap.String("instance", instance), zap.Error(err))
		}
	}
	s.emit(ctx, existing.Type, instance, EventBlocked)
	s.publishBus(eventbus.NewModuleBlockedEvent(actor,
		eventbus.ModuleEventPayload{Instance: instance, Type: existing.Type, Status: models.ModuleStatusBlocked}))
	s.logger.Info("module blocked", zap.String("instance", instance), zap.String("by", by.ID), zap.String("reason", reason))
	return true, nil
}

// Unblock lifts a block: the instance is deregistered, free to register again
// (a running one does when it next asks). Returns false when it is not
// blocked.
func (s *Service) Unblock(ctx context.Context, instance string, actor eventbus.Actor) (bool, error) {
	existing, _ := s.repo.FindByInstance(ctx, instance)
	ok, err := s.repo.Unblock(ctx, instance, s.now())
	if err != nil {
		return false, fmt.Errorf("unblock: %w", err)
	}
	if !ok {
		return false, nil
	}
	if s.creds != nil {
		if err := s.creds.EnableForUnblock(ctx, instance); err != nil {
			s.logger.Warn("failed to re-enable RabbitMQ credential on unblock",
				zap.String("instance", instance), zap.Error(err))
		}
	}
	s.emit(ctx, existing.Type, instance, EventUnblocked)
	s.publishBus(eventbus.NewModuleUnblockedEvent(actor,
		eventbus.ModuleEventPayload{Instance: instance, Type: existing.Type, Status: models.ModuleStatusDeregistered}))
	s.logger.Info("module unblocked", zap.String("instance", instance))
	return true, nil
}

// Delete removes the row of an instance that is gone (deregistered or dead).
// Its stored configuration and history are not touched. Returns false for any
// other state.
func (s *Service) Delete(ctx context.Context, instance string, actor eventbus.Actor) (bool, error) {
	existing, _ := s.repo.FindByInstance(ctx, instance)
	ok, err := s.repo.Delete(ctx, instance)
	if err != nil {
		return false, fmt.Errorf("delete: %w", err)
	}
	if !ok {
		return false, nil
	}
	if s.invalidator != nil {
		s.invalidator.Invalidate(ctx, instance)
	}
	s.emit(ctx, existing.Type, instance, EventDeleted)
	s.publishBus(eventbus.NewModuleDeletedEvent(actor, eventbus.ModuleEventPayload{Instance: instance, Type: existing.Type}))
	s.logger.Info("module deleted", zap.String("instance", instance))
	return true, nil
}

// publishBus fans a module lifecycle change out to the in-process event bus for
// live SPA subscribers. Non-blocking and nil-safe; skipped when no publisher is
// wired (tests, or a build without subscriptions).
func (s *Service) publishBus(ev eventbus.Event) {
	if s.publisher == nil {
		return
	}
	s.publisher.Publish(ev)
}

// emit publishes a lifecycle audit event. Failures are logged, never fatal —
// the registration state change has already been persisted.
func (s *Service) emit(ctx context.Context, moduleType, instance, event string) {
	if s.emitter == nil {
		return
	}
	env, err := messaging.NewEvent(eventEnvelopeType+event, eventVersion, map[string]any{
		"module_type": moduleType,
		"instance":    instance,
		"event":       event,
	})
	if err != nil {
		s.logger.Warn("failed to build lifecycle event", zap.Error(err))
		return
	}
	routingKey := EventRoutingKey(moduleType, instance, event)
	if err := s.emitter.Publish(ctx, routingKey, env); err != nil {
		s.logger.Warn("failed to publish lifecycle event",
			zap.String("routing_key", routingKey), zap.Error(err))
	}
}

// EventRoutingKey builds the <module-type>.<instance>.<event> topic routing key.
func EventRoutingKey(moduleType, instance, event string) string {
	mt := moduleType
	if mt == "" {
		mt = "module"
	}
	return strings.Join([]string{mt, instance, event}, ".")
}

func validationErr(msg string) *messaging.RPCError {
	return &messaging.RPCError{Code: messaging.CodeValidationFailed, Message: msg}
}

func orEmptyMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
