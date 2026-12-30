package models

import (
	"time"

	"github.com/qiniu/qmgo/field"
)

// Module lifecycle status values (see contract module-lifecycle.md state machine).
const (
	ModuleStatusRegistered   = "registered"
	ModuleStatusDead         = "dead"
	ModuleStatusDeregistered = "deregistered"
	// ModuleStatusBlocked is set by an operator: core refuses the instance's
	// registrations, heartbeats and traffic until it is unblocked.
	ModuleStatusBlocked = "blocked"
)

// Module is one row per module instance in the durable registry —
// the system-of-record for "which module instances exist and their lifecycle
// state". Upserted on module.register (idempotent takeover). Instance is
// globally unique because heartbeat/deregister address an instance by id alone.
//
// Name vs Instance: Name is the module's hardcoded identity — its project/kind
// (e.g. "http", "telegram") baked into the implementation and shared by every
// running copy of that module. Instance is the unique id of one concrete
// deployment ("http-channel-1", "http-channel-2"). An operator may run many
// instances of the same Name; each carries its own unique Instance.
//
// Transposition *profiles* are NOT stored here — they remain channel-owned YAML
// on disk (ADR-0002). This collection holds only registration + liveness data.
type Module struct {
	field.DefaultField `bson:",inline"`

	Type        string `bson:"module_type" json:"module_type"` // channel | factory
	Name        string `bson:"module_name" json:"module_name"` // hardcoded module identity (http, telegram, ...); shared across all instances of that module
	Instance    string `bson:"instance" json:"instance"`       // self-assigned, unique per deployed instance
	Version     string `bson:"version" json:"version"`
	RPCQueue    string `bson:"rpc_queue" json:"rpc_queue"`                         // core→module callback queue
	Description string `bson:"description,omitempty" json:"description,omitempty"` // self-reported, human-facing
	// Icon is the module's own SVG icon from its latest registration, checked
	// with protocol.ValidateIcon; empty when it sent none (or an invalid one),
	// and the UI shows its type's default.
	Icon string `bson:"icon,omitempty" json:"icon,omitempty"`
	// IconLight is the icon the UI draws instead of Icon on light themes, from
	// the same registration and checked the same way; empty when it sent none,
	// and Icon serves every theme. Kept only with an Icon.
	IconLight string `bson:"icon_light,omitempty" json:"icon_light,omitempty"`
	// LinkSecretHashes are the hashes of the link secrets core gave the
	// instance, newest first, two at most (modulegate): what its requests
	// to core's module endpoints prove it is the instance with.
	LinkSecretHashes []string `bson:"link_secret_hashes,omitempty" json:"-"`

	Status          string         `bson:"status" json:"status"`
	RegisteredAt    time.Time      `bson:"registered_at" json:"registered_at"`
	LastHeartbeatAt *time.Time     `bson:"last_heartbeat_at,omitempty" json:"last_heartbeat_at,omitempty"`
	LastStatus      string         `bson:"last_status,omitempty" json:"last_status,omitempty"` // healthy|degraded
	LastMetrics     map[string]any `bson:"last_metrics,omitempty" json:"last_metrics,omitempty"`

	DeregisteredAt   *time.Time `bson:"deregistered_at,omitempty" json:"deregistered_at,omitempty"`
	DeregisterReason string     `bson:"deregister_reason,omitempty" json:"deregister_reason,omitempty"`
	DeclaredDeadAt   *time.Time `bson:"declared_dead_at,omitempty" json:"declared_dead_at,omitempty"`

	// --- Module management (see module_management.go) ---

	// Manifest is what the instance declared at its latest module.register;
	// nil when it declared none. Replaced (or cleared) by every register.
	Manifest     *ModuleManifest `bson:"manifest,omitempty" json:"manifest,omitempty"`
	ManifestHash string          `bson:"manifest_hash,omitempty" json:"manifest_hash,omitempty"`
	// AppliedRevision is the config revision the instance last reported it
	// processed (register, heartbeat, or a mgmt.config.apply reply).
	AppliedRevision int64 `bson:"applied_revision" json:"applied_revision"`
	// Rejected and RestartRequired come from the last mgmt.config.apply reply.
	Rejected        map[string]string `bson:"rejected,omitempty" json:"rejected,omitempty"`
	RestartRequired []string          `bson:"restart_required,omitempty" json:"restart_required,omitempty"`
	// LastApplyError is set when a push failed after all retries, and cleared
	// by the next successful apply.
	LastApplyError string     `bson:"last_apply_error,omitempty" json:"last_apply_error,omitempty"`
	LastApplyAt    *time.Time `bson:"last_apply_at,omitempty" json:"last_apply_at,omitempty"`

	// Connection is the minion connection schema the instance declared at its
	// latest module.register (channels only; see channel_endpoint.go); nil
	// when it declared none. Replaced (or cleared) by every register.
	Connection *ModuleConnectionSchema `bson:"connection,omitempty" json:"connection,omitempty"`

	// Build is the build schema the instance declared at its latest
	// module.register (factories only; see build.go); nil when it declared
	// none. Replaced (or cleared) by every register.
	Build *ModuleBuildSchema `bson:"build,omitempty" json:"build,omitempty"`
	// Dev says the instance registered as a development instance
	// (factories only, protocol.RegisterFieldDev): core gives it only the
	// builds pinned to it, and the factory work of their sessions
	// (FactoryWorkOn). Replaced by every register.
	Dev bool `bson:"dev,omitempty" json:"dev,omitempty"`

	// Distribution is what the instance declared at its latest
	// module.register to distribute files by distribution strategies
	// (channels only; docs: contracts/file-distribution): the params a
	// strategy naming it takes. Nil when it declared none: it does not
	// distribute. Replaced (or cleared) by every register.
	Distribution *ModuleDistributionSchema `bson:"distribution,omitempty" json:"distribution,omitempty"`

	// BlockedAt, BlockedBy and BlockReason say who blocked the instance, when
	// and why, while its status is blocked.
	BlockedAt   *time.Time   `bson:"blocked_at,omitempty" json:"blocked_at,omitempty"`
	BlockedBy   *ModuleActor `bson:"blocked_by,omitempty" json:"blocked_by,omitempty"`
	BlockReason string       `bson:"block_reason,omitempty" json:"block_reason,omitempty"`

	// BrokerAuth records how this instance authenticated over RabbitMQ on its
	// latest registration: "verified" (per-module credential + AMQP user_id),
	// "shared" (core's shared broker account), or "unverified" (empty user_id).
	BrokerAuth string `bson:"broker_auth,omitempty" json:"broker_auth,omitempty"`
	// BrokerUser is the broker-validated AMQP username from the latest
	// registration, empty when the module did not set AMQP user_id.
	BrokerUser string `bson:"broker_user,omitempty" json:"broker_user,omitempty"`
}

// ModuleIcon is a kind's icon as one registration sent it: the SVG, and the
// one for light themes (empty when it sent none).
type ModuleIcon struct {
	Icon      string
	IconLight string
}
