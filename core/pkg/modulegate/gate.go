// Package modulegate decides whether a module instance is currently
// registered, and whether it carries minions, for the data plane: core takes
// sync calls, connection sockets and control links only from a registered
// channel that declared a minion connection schema (not from one that only
// distributes files), and factory links from a registered factory. It is a
// read-through cache over the module registry: positive results are cached in
// Redis so the hot per-message path avoids a Mongo round-trip, and the
// lifecycle handlers bust the cache on register, deregister and death so a
// change reaches the gate promptly rather than after the TTL.
package modulegate

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// cacheKeyPrefix namespaces per-instance registration entries in the shared
// cache. A key's value is the instance's module name after a mark:
// carrierMark for a channel that carries minions, otherMark for any other
// module. Presence means "registered"; absence, or a value in no such form,
// means "consult the registry".
const (
	cacheKeyPrefix = "module:gate:"
	carrierMark    = "c:"
	otherMark      = "m:"
)

// Registration is a registered instance as the data plane sees it.
type Registration struct {
	// Module is its module's name.
	Module string
	// Carrier is true for a channel that declared a minion connection
	// schema: the only instances whose sync calls, connection sockets and
	// control link core takes. A channel that only distributes files is not
	// one.
	Carrier bool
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
	if v, err := g.cache.Get(ctx, key); err == nil {
		if name, ok := strings.CutPrefix(v, carrierMark); ok {
			return Registration{Module: name, Carrier: true}, true, nil
		}
		if name, ok := strings.CutPrefix(v, otherMark); ok {
			return Registration{Module: name}, true, nil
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

	out := Registration{Module: reg.Name, Carrier: reg.Type == protocol.ServiceChannel && reg.Connection != nil}
	value := otherMark + reg.Name
	if out.Carrier {
		value = carrierMark + reg.Name
	}
	// Best-effort positive cache; a failure here only costs a future Mongo
	// read.
	if err := g.cache.Set(ctx, key, value, g.ttl); err != nil {
		g.log.Debug("cache set failed", zap.String("instance", instance), zap.Error(err))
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
