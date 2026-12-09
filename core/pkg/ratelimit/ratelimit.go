// Package ratelimit counts requests in fixed windows kept in Redis: one
// round trip a check, the same scheme as the MCP endpoint's limits. A
// counter that cannot be reached allows the request: a Redis outage must
// not become an API outage.
package ratelimit

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/logoscore/logos-core/core/pkg/cache"
)

// Window is a counter of what happens in each window of a length.
type Window struct {
	Cache  cache.Cache
	Prefix string
	Length time.Duration
}

func (w Window) key(id string, now time.Time) string {
	return fmt.Sprintf("rl:%s:%s:%d", w.Prefix, id, now.UTC().Truncate(w.Length).Unix())
}

func (w Window) ready() bool {
	return w.Cache != nil && w.Cache.IsEnabled() && w.Length > 0
}

// RetryIn is how long until the window that holds now ends.
func (w Window) RetryIn(now time.Time) time.Duration {
	return now.UTC().Truncate(w.Length).Add(w.Length).Sub(now.UTC())
}

// Take counts one for id and says whether it is within limit (limit <= 0:
// no limit, counted all the same).
func (w Window) Take(ctx context.Context, id string, limit int, now time.Time) bool {
	if !w.ready() {
		return true
	}
	n, err := w.Cache.IncrWithTTL(ctx, w.key(id, now), w.Length)
	return err != nil || limit <= 0 || n <= int64(limit)
}

// Count is what id counted in the window that holds now (0 when unknown).
func (w Window) Count(ctx context.Context, id string, now time.Time) int {
	if !w.ready() {
		return 0
	}
	v, err := w.Cache.Get(ctx, w.key(id, now))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(v)
	return n
}

// Reset forgets id's count in the window that holds now.
func (w Window) Reset(ctx context.Context, id string, now time.Time) {
	if w.ready() {
		_ = w.Cache.Del(ctx, w.key(id, now))
	}
}
