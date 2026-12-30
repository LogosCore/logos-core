package models

import (
	"time"

	"github.com/qiniu/qmgo/field"
)

// Module broker authentication modes (MODULE_BROKER_AUTH_MODE).
const (
	// ModuleBrokerAuthModeTransitional permits legacy shared-account modules
	// and un-updated SDKs (empty AMQP user_id) while allowing per-module
	// credentials to be rolled out incrementally.
	ModuleBrokerAuthModeTransitional = "transitional"
	// ModuleBrokerAuthModeStrict requires every module to authenticate with a
	// dedicated per-instance RabbitMQ credential, sets tight queue-only
	// configure ACLs, and rejects empty or shared AMQP user_id on logos.core.rpc.
	ModuleBrokerAuthModeStrict = "strict"
)

// ModuleBrokerAuthState describes how a registered module last authenticated
// over AMQP, surfaced on the Modules page so operators can track readiness
// before switching to strict mode.
const (
	ModuleBrokerAuthVerified   = "verified"   // dedicated credential + broker-validated AMQP user_id
	ModuleBrokerAuthUnverified = "unverified" // empty AMQP user_id (older module-core SDK)
	ModuleBrokerAuthShared     = "shared"     // authenticated as core's shared broker user
)

// ModuleCredentialStatus is the lifecycle state of a provisioned RabbitMQ credential.
const (
	ModuleCredentialStatusActive   = "active"
	ModuleCredentialStatusDisabled = "disabled"
)

// ModuleCredential stores the metadata and RabbitMQ salted SHA-256 password hash
// for one module instance's dedicated broker account. Plaintext passwords are
// shown once at creation or rotation and never stored.
type ModuleCredential struct {
	field.DefaultField `bson:",inline"`

	Instance     string `bson:"instance" json:"instance"`
	ModuleType   string `bson:"module_type" json:"module_type"` // channel | factory
	Username     string `bson:"username" json:"username"`       // logos.<module_type>.<instance>
	PasswordHash string `bson:"password_hash" json:"-"`         // rabbit_password_hashing_sha256
	Status       string `bson:"status" json:"status"`           // active | disabled

	CreatedBy     *ModuleActor `bson:"created_by,omitempty" json:"created_by,omitempty"`
	RotatedAt     *time.Time   `bson:"rotated_at,omitempty" json:"rotated_at,omitempty"`
	RotatedBy     *ModuleActor `bson:"rotated_by,omitempty" json:"rotated_by,omitempty"`
	LastUsedAt    *time.Time   `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
	LastSyncedAt  *time.Time   `bson:"last_synced_at,omitempty" json:"last_synced_at,omitempty"`
	LastSyncError string       `bson:"last_sync_error,omitempty" json:"last_sync_error,omitempty"`
}
