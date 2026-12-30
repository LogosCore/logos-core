// Package modulecreds provisions and enforces per-module RabbitMQ credentials.
//
// Each module instance receives a deterministic broker username
// (logos.<module_type>.<instance>), a CSPRNG password shown once to the
// operator, and vhost ACLs scoped to its own RPC queue and the shared core
// exchanges. Core stores only RabbitMQ's salted SHA-256 password hash in
// MongoDB so it can reconcile users back into RabbitMQ on startup without
// persisting plaintext secrets.
package modulecreds

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/logoscore/logos-golang-protocol/protocol"
)

const (
	// passwordBytes is the entropy of each generated RabbitMQ module password
	// (256 bits, encoded as 43 URL-safe base64 characters).
	passwordBytes = 32
	// rabbitSaltBytes is the 4-byte salt prefix required by RabbitMQ's
	// rabbit_password_hashing_sha256 algorithm.
	rabbitSaltBytes = 4
	// rabbitHashAlgorithm names the hashing algorithm sent to the RabbitMQ
	// Management HTTP API when creating/updating a user with password_hash.
	rabbitHashAlgorithm = "rabbit_password_hashing_sha256"
)

var instancePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// BrokerPermissions is the triple of RabbitMQ vhost permission regexes
// (configure, write, read).
type BrokerPermissions struct {
	Configure string `json:"configure"`
	Write     string `json:"write"`
	Read      string `json:"read"`
}

// ValidateModuleType checks that moduleType is a supported module type
// ("channel" or "factory").
func ValidateModuleType(moduleType string) error {
	switch moduleType {
	case protocol.ServiceChannel, protocol.ServiceFactory:
		return nil
	default:
		return fmt.Errorf("module_type must be %q or %q", protocol.ServiceChannel, protocol.ServiceFactory)
	}
}

// ValidateInstance checks that instance is a safe, unambiguous module instance
// id suitable for deterministic RabbitMQ usernames and queue ACL regexes.
func ValidateInstance(instance string) error {
	if !instancePattern.MatchString(instance) {
		return errors.New("instance must be 1–64 lowercase characters (a–z, 0–9, '.', '_' or '-'), starting with a letter or digit")
	}
	return nil
}

// UsernameFor returns the deterministic RabbitMQ username for a module
// instance: logos.<module_type>.<instance>.
func UsernameFor(moduleType, instance string) string {
	return "logos." + moduleType + "." + instance
}

// RPCQueueFor returns the module's conventional AMQP RPC queue name:
// logos.<module_type>.rpc.<instance>.
func RPCQueueFor(moduleType, instance string) string {
	return "logos." + moduleType + ".rpc." + instance
}

// PermissionsFor returns the RabbitMQ vhost permissions for one module
// instance.
//
// In strict mode, configure is restricted strictly to the instance's own
// exclusive RPC queue so a module cannot create or delete any shared exchange
// or core's RPC queue.
//
// In transitional mode, configure temporarily also permits active
// ExchangeDeclare on the three shared exchanges (logos.core.rpc,
// logos.<module_type>.rpc, logos.module.logs) so un-rebuilt modules running an
// older logos-golang-module-core can adopt per-module credentials immediately.
func PermissionsFor(moduleType, instance string, strict bool) BrokerPermissions {
	queue := regexp.QuoteMeta(RPCQueueFor(moduleType, instance))
	typeExchange := regexp.QuoteMeta("logos." + moduleType + ".rpc")
	coreExchange := regexp.QuoteMeta("logos.core.rpc")
	logsExchange := regexp.QuoteMeta(protocol.LogsExchange)

	configure := "^" + queue + "$"
	if !strict {
		configure = "^(" + strings.Join([]string{queue, coreExchange, typeExchange, logsExchange}, "|") + ")$"
	}

	write := "^(" + strings.Join([]string{
		coreExchange,
		logsExchange,
		`amq\.default`,
		`amq\.rabbitmq\.reply-to(\..*)?`,
		queue,
	}, "|") + ")$"

	read := "^(" + strings.Join([]string{
		queue,
		typeExchange,
		`amq\.rabbitmq\.reply-to(\..*)?`,
	}, "|") + ")$"

	return BrokerPermissions{
		Configure: configure,
		Write:     write,
		Read:      read,
	}
}

// GeneratePassword returns a fresh 256-bit URL-safe password.
func GeneratePassword() (string, error) {
	raw := make([]byte, passwordBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// RabbitMQPasswordHash encodes password in RabbitMQ's
// rabbit_password_hashing_sha256 format: base64(4-byte-salt || sha256(salt || password)).
func RabbitMQPasswordHash(password string) (string, error) {
	salt := make([]byte, rabbitSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	return rabbitMQPasswordHashWithSalt(salt, password), nil
}

func rabbitMQPasswordHashWithSalt(salt []byte, password string) string {
	buf := make([]byte, 0, len(salt)+len(password))
	buf = append(buf, salt...)
	buf = append(buf, password...)
	sum := sha256.Sum256(buf)

	out := make([]byte, 0, len(salt)+len(sum))
	out = append(out, salt...)
	out = append(out, sum[:]...)
	return base64.StdEncoding.EncodeToString(out)
}
