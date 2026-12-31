package mcp

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/cache"
	"go.uber.org/zap"
)

// memCache is a minimal in-memory cache.Cache for exercising the replay path
// without Redis.
// memCache is goroutine-safe like the Redis client it stands in for: the
// rate limiter bumps two counters concurrently.
type memCache struct {
	mu       sync.Mutex
	data     map[string]string
	counters map[string]int64
}

func newMemCache() *memCache {
	return &memCache{data: map[string]string{}, counters: map[string]int64{}}
}

func (m *memCache) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data[key], nil
}

func (m *memCache) Set(_ context.Context, key string, value any, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value.(string)
	return nil
}

func (m *memCache) SetNX(_ context.Context, key string, value any, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.data[key]; exists {
		return false, nil
	}
	m.data[key] = value.(string)
	return true, nil
}

func (m *memCache) IncrWithTTL(_ context.Context, key string, _ time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.counters[key] + 1
	m.counters[key] = n
	return n, nil
}

// AppendAt mirrors the Redis script's rules, so the staging tests exercise
// the same offset and retry semantics production has.
func (m *memCache) AppendAt(_ context.Context, key string, offset int64, chunk string, maxBytes int64, _ time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.data[key]
	have := int64(len(cur))
	if offset != have {
		end := offset + int64(len(chunk))
		if len(chunk) > 0 && offset < have && end == have && cur[offset:] == chunk {
			return have, nil
		}
		return 0, &cache.OffsetMismatchError{Have: have}
	}
	if have+int64(len(chunk)) > maxBytes {
		return 0, cache.ErrTooLarge
	}
	m.data[key] = cur + chunk
	return int64(len(m.data[key])), nil
}

func (m *memCache) SetWithTags(context.Context, string, any, []string, time.Duration) error {
	return nil
}
func (m *memCache) Del(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range keys {
		delete(m.data, k)
	}
	return nil
}
func (m *memCache) InvalidateCache(context.Context, string, string) error { return nil }
func (m *memCache) Close() error                                          { return nil }
func (m *memCache) IsEnabled() bool                                       { return true }

var _ cache.Cache = (*memCache)(nil)

func idemServer() (*Server, *memCache) {
	c := newMemCache()
	return &Server{deps: Deps{Cache: c, Logger: zap.NewNop()}}, c
}

// The point of the feature: a retried write replays instead of repeating.
func TestIdempotency_ReplaysARecordedResult(t *testing.T) {
	s, _ := idemServer()
	ctx := context.Background()

	if _, outcome := s.claim(ctx, "key-1", "create_task", "abc", "fp"); outcome != claimRun {
		t.Fatal("did not run a call that never ran")
	}

	s.remember(ctx, "key-1", "create_task", "abc", "fp", `{"id":"task-1"}`)

	got, outcome := s.claim(ctx, "key-1", "create_task", "abc", "fp")
	if outcome != claimReplay {
		t.Fatal("a recorded result was not replayed; a retry would duplicate the write")
	}
	if got != `{"id":"task-1"}` {
		t.Fatalf("replayed the wrong result: %s", got)
	}
}

// The cache key has to separate agents, tools and keys, or a retry could
// replay somebody else's result.
func TestIdempotency_ScopeSeparation(t *testing.T) {
	s, _ := idemServer()
	ctx := context.Background()

	s.remember(ctx, "key-1", "create_task", "abc", "fp", `{"id":"task-1"}`)

	cases := []struct {
		name             string
		agent, tool, key string
	}{
		{"a different agent key", "key-2", "create_task", "abc"},
		{"a different tool", "key-1", "create_machine", "abc"},
		{"a different idempotency key", "key-1", "create_task", "xyz"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, outcome := s.claim(ctx, tc.agent, tc.tool, tc.key, "fp"); outcome != claimRun {
				t.Fatal("replayed across a scope boundary")
			}
		})
	}
}

// No key means no replay: an agent that does not opt in gets ordinary
// at-least-once behaviour rather than silent deduplication it did not ask for.
func TestIdempotency_EmptyKeyIsInert(t *testing.T) {
	s, c := idemServer()
	ctx := context.Background()

	s.remember(ctx, "key-1", "create_task", "", "fp", `{"id":"task-1"}`)
	if _, outcome := s.claim(ctx, "key-1", "create_task", "", "fp"); outcome != claimRun {
		t.Fatal("replayed or held an empty key")
	}
	if len(c.data) != 0 {
		t.Fatalf("recorded or held something under an empty key: %v", c.data)
	}
}

// Without a cache the feature degrades to at-least-once rather than failing.
func TestIdempotency_NoCacheDegradesQuietly(t *testing.T) {
	s := &Server{deps: Deps{Logger: zap.NewNop()}}
	ctx := context.Background()

	s.remember(ctx, "key-1", "create_task", "abc", "fp", `{"id":"task-1"}`)
	if _, outcome := s.claim(ctx, "key-1", "create_task", "abc", "fp"); outcome != claimRun {
		t.Fatal("replayed or refused with no cache configured")
	}
}

// Every write tool must accept a key. A write that cannot be retried safely is
// the failure this guards. Read from the registry, so a tool added later is
// held to it too: the hand-kept list this replaced named 19 of 63.
func TestIdempotency_EveryWriteToolAcceptsAKey(t *testing.T) {
	s := New(Deps{Logger: zap.NewNop()})
	defer s.Close()
	writes := 0
	for _, d := range s.tools {
		if !d.Write {
			continue
		}
		writes++
		if !d.Idempotent {
			t.Errorf("%s changes something but its args do not embed IdempotencyKey; retrying it would repeat the write", d.Name)
		}
	}
	if writes == 0 {
		t.Fatal("no write tools registered; the check above checked nothing")
	}
}
