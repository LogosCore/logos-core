// Package modulegate decides whether a module instance is currently
// registered, and whether it carries minions, for the data plane: core takes
// sync calls, connection sockets and control links only from a registered
// channel that declared a minion connection schema (not from one that only
// distributes files), and factory links from a registered factory; each only
// with the link secret core gave the instance as it registered
// (Registration.Admits). It is a
// read-through cache over the module registry: positive results are cached in
// Redis so the hot per-message path avoids a Mongo round-trip, and the
// lifecycle handlers bust the cache on register, deregister and death so a
// change reaches the gate promptly rather than after the TTL.
package modulegate

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// cacheKeyPrefix namespaces per-instance registration entries in the shared
// cache. A key's value is cachedMark and the Registration as JSON. Presence
// means "registered"; absence, or a value in no such form (an entry written
// before the link secret), means "consult the registry".
const (
	cacheKeyPrefix = "module:gate:"
	cachedMark     = "r2:"
)

// Registration is a registered instance as the data plane sees it.
type Registration struct {
	// Module is its module's name.
	Module string `json:"m"`
	// Carrier is true for a channel that declared a minion connection
	// schema: the only instances whose sync calls, connection sockets and
	// control link core takes. A channel that only distributes files is not
	// one.
	Carrier bool `json:"c,omitempty"`
	// SecretHashes are the hashes (HashLinkSecret) of the link secrets core
	// gave the instance, newest first: its latest registration's, and the
	// one before, for a link a module opened as it registered again.
	SecretHashes []string `json:"h,omitempty"`
}

// Admits reports whether secret, what a request to core's module
// endpoints carried (protocol.HeaderLinkSecret), is one core gave the
// instance (docs: contracts/module-lifecycle, The link secret). Compared in
// constant time.
func (r Registration) Admits(secret string) bool {
	if secret == "" {
		return false
	}
	h := []byte(HashLinkSecret(secret))
	ok := 0
	for _, want := range r.SecretHashes {
		ok |= subtle.ConstantTimeCompare(h, []byte(want))
	}
	return ok == 1
}

// NewLinkSecret is a new link secret for an instance that registers (32
// bytes from a CSPRNG, base64url) and its hash, which core keeps.
func NewLinkSecret() (secret, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	secret = base64.RawURLEncoding.EncodeToString(b)
	return secret, HashLinkSecret(secret), nil
}

// HashLinkSecret is the hash core keeps of a link secret: SHA-256, hex.
func HashLinkSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// Gate answers "is this instance registered, and does it carry minions?"
// backed by the module registry and a positive-only Redis cache.
type Gate struct {
	repo  repository.IModuleRegistryRepository
	cache cache.Cache
	ttl   time.Duration
	log   *zap.Logger
}

// New builds a Gate. ttl bounds how long a positive result is trusted without
// re-reading Mongo (use the heartbeat interval — a registration cannot silently
// lapse faster than the reaper would notice).
func New(repo repository.IModuleRegistryRepository, c cache.Cache, ttl time.Duration, log *zap.Logger) *Gate {
	return &Gate{
		repo:  repo,
		cache: c,
		ttl:   ttl,
		log:   log.With(zap.String("component", "modulegate")),
	}
}

// IsRegistered reports whether instance currently has a registered row.
func (g *Gate) IsRegistered(ctx context.Context, instance string) (bool, error) {
	_, ok, err := g.Registration(ctx, instance)
	return ok, err
}

// Registration reports whether instance currently has a registered row, and
// what it is: its module's name (a minion message it carries came through a
// connection of that channel) and whether it carries minions.
//
// Only positive results are cached: a negative (not found, or
// dead/deregistered) is never cached so a freshly-registered instance is
// accepted without waiting out a TTL. A registry read error is propagated so
// the caller can fail closed — a cache miss (including a disabled cache) is
// not an error, only a fall-through to the registry.
func (g *Gate) Registration(ctx context.Context, instance string) (Registration, bool, error) {
	key := cacheKeyPrefix + instance
	if v, err := g.cache.Get(ctx, key); err == nil && len(v) > len(cachedMark) && v[:len(cachedMark)] == cachedMark {
		var out Registration
		if json.Unmarshal([]byte(v[len(cachedMark):]), &out) == nil {
			return out, true, nil
		}
	}

	reg, err := g.repo.FindByInstance(ctx, instance)
	if err != nil {
		if repository.IsNotFound(err) {
			return Registration{}, false, nil // never registered — do not cache
		}
		return Registration{}, false, fmt.Errorf("registry lookup for instance %q: %w", instance, err)
	}
	if reg.Status != models.ModuleStatusRegistered {
		return Registration{}, false, nil // dead/deregistered — do not cache
	}

	out := Registration{Module: reg.Name, Carrier: reg.Type == protocol.ServiceChannel && reg.Connection != nil,
		SecretHashes: reg.LinkSecretHashes}
	// Best-effort positive cache; a failure here only costs a future Mongo
	// read.
	if b, err := json.Marshal(out); err == nil {
		if err := g.cache.Set(ctx, key, cachedMark+string(b), g.ttl); err != nil {
			g.log.Debug("cache set failed", zap.String("instance", instance), zap.Error(err))
		}
	}
	return out, true, nil
}

// Invalidate drops the positive cache entry for instance so the next check
// re-reads the registry. Called when an instance registers (what it declares
// may have changed), is deregistered, blocked, deleted or reaped.
// Best-effort: a failure is
// logged, never returned — the registry remains the source of truth and the
// entry expires on its own.
func (g *Gate) Invalidate(ctx context.Context, instance string) {
	if err := g.cache.Del(ctx, cacheKeyPrefix+instance); err != nil {
		g.log.Debug("cache invalidation failed", zap.String("instance", instance), zap.Error(err))
	}
}
