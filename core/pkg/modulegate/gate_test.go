package modulegate

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

// memCache is a minimal in-memory cache.Cache for asserting read-through and
// invalidation behavior. A missing key returns an error (mirrors redis.Nil).
type memCache struct {
	data map[string]string
}

func newMemCache() *memCache { return &memCache{data: map[string]string{}} }

func (m *memCache) Get(_ context.Context, key string) (string, error) {
	v, ok := m.data[key]
	if !ok {
		return "", errors.New("miss")
	}
	return v, nil
}
func (m *memCache) Set(_ context.Context, key string, value any, _ time.Duration) error {
	m.data[key] = value.(string)
	return nil
}
func (m *memCache) SetNX(_ context.Context, key string, value any, _ time.Duration) (bool, error) {
	if _, ok := m.data[key]; ok {
		return false, nil
	}
	m.data[key] = value.(string)
	return true, nil
}

// AppendAt is unused by this package; present to satisfy cache.Cache.
func (m *memCache) AppendAt(_ context.Context, _ string, _ int64, _ string, _ int64, _ time.Duration) (int64, error) {
	return 0, nil
}

// IncrWithTTL is unused by this package; present to satisfy cache.Cache.
func (m *memCache) IncrWithTTL(_ context.Context, _ string, _ time.Duration) (int64, error) {
	return 0, nil
}
func (m *memCache) SetWithTags(_ context.Context, key string, value any, _ []string, _ time.Duration) error {
	m.data[key] = value.(string)
	return nil
}
func (m *memCache) Del(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(m.data, k)
	}
	return nil
}
func (m *memCache) InvalidateCache(_ context.Context, _ string, _ string) error { return nil }
func (m *memCache) Close() error                                                { return nil }
func (m *memCache) IsEnabled() bool                                             { return true }

// fakeRepo implements repository.IModuleRegistryRepository; only FindByInstance
// is exercised by the gate. It counts calls so caching can be asserted.
type fakeRepo struct {
	row   *models.Module
	err   error
	calls int
}

func (f *fakeRepo) FindByInstance(_ context.Context, _ string) (models.Module, error) {
	f.calls++
	if f.err != nil {
		return models.Module{}, f.err
	}
	if f.row == nil {
		return models.Module{}, qmgo.ErrNoSuchDocuments
	}
	return *f.row, nil
}

func (f *fakeRepo) Upsert(context.Context, *models.Module) error { return nil }
func (f *fakeRepo) TouchHeartbeat(context.Context, string, string, map[string]any, *int64, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeRepo) RecordStatus(context.Context, string, map[string]any) error { return nil }
func (f *fakeRepo) MarkDeregistered(context.Context, string, string, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeRepo) FindStaleRegistered(context.Context, time.Time, int64) ([]models.Module, error) {
	return nil, nil
}
func (f *fakeRepo) MarkDead(context.Context, []string, time.Time) error { return nil }
func (f *fakeRepo) Block(context.Context, string, string, models.ModuleActor, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeRepo) Unblock(context.Context, string, time.Time) (bool, error) { return false, nil }
func (f *fakeRepo) Delete(context.Context, string) (bool, error)             { return false, nil }
func (f *fakeRepo) ListActive(context.Context) ([]models.Module, error)      { return nil, nil }
func (f *fakeRepo) FindWithCursor(context.Context, repository.ModuleFilter, *pagination.Cursor, int64, bool) ([]models.Module, error) {
	return nil, nil
}
func (f *fakeRepo) Count(context.Context, repository.ModuleFilter) (int64, error) { return 0, nil }

func newGate(repo *fakeRepo, c *memCache) *Gate {
	return New(repo, c, time.Minute, zap.NewNop())
}

func TestIsRegistered_RegisteredCachesPositive(t *testing.T) {
	repo := &fakeRepo{row: &models.Module{Instance: "http-1", Status: models.ModuleStatusRegistered}}
	c := newMemCache()
	g := newGate(repo, c)

	ok, err := g.IsRegistered(context.Background(), "http-1")
	if err != nil || !ok {
		t.Fatalf("first check: ok=%v err=%v, want true/nil", ok, err)
	}
	if repo.calls != 1 {
		t.Fatalf("repo calls = %d, want 1 (miss → registry)", repo.calls)
	}
	if _, cached := c.data[cacheKeyPrefix+"http-1"]; !cached {
		t.Fatal("positive result was not cached")
	}

	// Second check is served from cache — no further registry read.
	ok, err = g.IsRegistered(context.Background(), "http-1")
	if err != nil || !ok {
		t.Fatalf("second check: ok=%v err=%v", ok, err)
	}
	if repo.calls != 1 {
		t.Errorf("repo calls = %d, want still 1 (cache hit)", repo.calls)
	}
}

// The module's name, and whether the instance carries minions, come with the
// registration, from the registry and then from the cache. Only a channel
// that declared a minion connection schema carries them: not one that only
// distributes files, nor a factory.
func TestRegistration_NameAndCarrier(t *testing.T) {
	schema := &models.ModuleConnectionSchema{}
	for _, tc := range []struct {
		name string
		row  models.Module
		want Registration
	}{
		{"a channel with a connection schema", models.Module{Type: protocol.ServiceChannel, Name: "http", Connection: schema}, Registration{Module: "http", Carrier: true}},
		{"a channel that only distributes", models.Module{Type: protocol.ServiceChannel, Name: "shelf", Distribution: &models.ModuleDistributionSchema{}}, Registration{Module: "shelf"}},
		{"a factory", models.Module{Type: protocol.ServiceFactory, Name: "bob"}, Registration{Module: "bob"}},
		{"a factory with a connection schema", models.Module{Type: protocol.ServiceFactory, Name: "odd", Connection: schema}, Registration{Module: "odd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := tc.row
			row.Instance, row.Status = "x-1", models.ModuleStatusRegistered
			repo := &fakeRepo{row: &row}
			g := newGate(repo, newMemCache())
			for i := range 2 {
				reg, ok, err := g.Registration(context.Background(), "x-1")
				if err != nil || !ok || !reflect.DeepEqual(reg, tc.want) {
					t.Fatalf("check %d: %+v %v %v, want %+v", i+1, reg, ok, err, tc.want)
				}
			}
			if repo.calls != 1 {
				t.Fatalf("repo calls = %d, want 1 (the second from the cache)", repo.calls)
			}
		})
	}
}

// A cached value in no form the gate writes (an older core's) is a miss: the
// registry decides, and its answer replaces the value.
func TestRegistration_UnknownCachedValueReadsTheRegistry(t *testing.T) {
	repo := &fakeRepo{row: &models.Module{Type: protocol.ServiceChannel, Name: "shelf", Instance: "shelf-1", Status: models.ModuleStatusRegistered}}
	c := newMemCache()
	c.data[cacheKeyPrefix+"shelf-1"] = "shelf"
	g := newGate(repo, c)
	reg, ok, err := g.Registration(context.Background(), "shelf-1")
	if err != nil || !ok || !reflect.DeepEqual(reg, Registration{Module: "shelf"}) {
		t.Fatalf("%+v %v %v", reg, ok, err)
	}
	if repo.calls != 1 || c.data[cacheKeyPrefix+"shelf-1"] != cachedMark+`{"m":"shelf"}` {
		t.Fatalf("repo calls %d, cached %q", repo.calls, c.data[cacheKeyPrefix+"shelf-1"])
	}
	// An entry an earlier core wrote, without the link secret: a miss too.
	c.data[cacheKeyPrefix+"shelf-1"] = "m:shelf"
	if _, ok, _ := g.Registration(context.Background(), "shelf-1"); !ok || repo.calls != 2 {
		t.Fatalf("an earlier core's entry was taken: calls %d", repo.calls)
	}
}

// A registration admits a request with one of the instance's link secrets
// (its latest, or the one before), from the registry and from the cache,
// and none without one.
func TestRegistration_AdmitsItsLinkSecrets(t *testing.T) {
	newer, newerHash, _ := NewLinkSecret()
	older, olderHash, _ := NewLinkSecret()
	repo := &fakeRepo{row: &models.Module{Type: protocol.ServiceChannel, Name: "http", Instance: "http-1",
		Status: models.ModuleStatusRegistered, Connection: &models.ModuleConnectionSchema{}, LinkSecretHashes: []string{newerHash, olderHash}}}
	g := newGate(repo, newMemCache())
	for i := range 2 {
		reg, ok, err := g.Registration(context.Background(), "http-1")
		if err != nil || !ok {
			t.Fatal(err)
		}
		if !reg.Admits(newer) || !reg.Admits(older) {
			t.Fatalf("check %d: its secrets refused", i+1)
		}
		if reg.Admits("") || reg.Admits("guessed") || reg.Admits(newerHash) {
			t.Fatalf("check %d: another secret admitted", i+1)
		}
	}
	if repo.calls != 1 {
		t.Fatalf("repo calls %d, want 1 (the second from the cache)", repo.calls)
	}
	if (Registration{}).Admits("") {
		t.Fatal("a registration without secrets admits an empty one")
	}
}

func TestIsRegistered_UnknownNotCached(t *testing.T) {
	repo := &fakeRepo{row: nil} // ErrNoSuchDocuments
	c := newMemCache()
	g := newGate(repo, c)

	ok, err := g.IsRegistered(context.Background(), "ghost")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v, want false/nil", ok, err)
	}
	if len(c.data) != 0 {
		t.Errorf("negative result must not be cached, cache = %v", c.data)
	}
}

func TestIsRegistered_DeadNotCached(t *testing.T) {
	repo := &fakeRepo{row: &models.Module{Instance: "http-1", Status: models.ModuleStatusDead}}
	c := newMemCache()
	g := newGate(repo, c)

	ok, err := g.IsRegistered(context.Background(), "http-1")
	if err != nil || ok {
		t.Fatalf("dead instance: ok=%v err=%v, want false/nil", ok, err)
	}
	if len(c.data) != 0 {
		t.Errorf("dead instance must not be cached, cache = %v", c.data)
	}
}

func TestIsRegistered_RepoErrorPropagates(t *testing.T) {
	repo := &fakeRepo{err: errors.New("mongo down")}
	g := newGate(repo, newMemCache())

	ok, err := g.IsRegistered(context.Background(), "http-1")
	if err == nil {
		t.Fatal("expected error to propagate (fail closed)")
	}
	if ok {
		t.Error("ok must be false on error")
	}
}

func TestInvalidate_RemovesCacheEntry(t *testing.T) {
	repo := &fakeRepo{row: &models.Module{Instance: "http-1", Status: models.ModuleStatusRegistered}}
	c := newMemCache()
	g := newGate(repo, c)

	// Prime the positive cache.
	if _, err := g.IsRegistered(context.Background(), "http-1"); err != nil {
		t.Fatalf("prime: %v", err)
	}
	g.Invalidate(context.Background(), "http-1")
	if _, cached := c.data[cacheKeyPrefix+"http-1"]; cached {
		t.Fatal("cache entry should be gone after Invalidate")
	}

	// Next check re-reads the registry.
	if _, err := g.IsRegistered(context.Background(), "http-1"); err != nil {
		t.Fatalf("post-invalidate: %v", err)
	}
	if repo.calls != 2 {
		t.Errorf("repo calls = %d, want 2 (prime + post-invalidate)", repo.calls)
	}
}

func (f *fakeRepo) RecordApplyResult(context.Context, string, protocol.ConfigApplyReply, time.Time) error {
	return nil
}
func (f *fakeRepo) RecordApplyError(context.Context, string, string, time.Time) error { return nil }

func (f *fakeRepo) LatestConnectionSchema(context.Context, string) (*models.ModuleConnectionSchema, error) {
	return nil, nil
}

func (f *fakeRepo) LatestConnectionSchemas(context.Context) (map[string]*models.ModuleConnectionSchema, error) {
	return nil, nil
}

func (f *fakeRepo) LatestBuildSchema(context.Context, string) (*models.ModuleBuildSchema, error) {
	return nil, nil
}

func (f *fakeRepo) LatestIcons(context.Context, string) (map[string]models.ModuleIcon, error) {
	return nil, nil
}
func (f *fakeRepo) Distributors(context.Context, bool) ([]models.Module, error) { return nil, nil }

func (f *fakeRepo) LatestBuildSchemas(context.Context) (map[string]*models.ModuleBuildSchema, error) {
	return nil, nil
}

func (f *fakeRepo) KeepBuildSchema(context.Context, string, protocol.BuildSchema) (string, error) {
	return "", nil
}

func (f *fakeRepo) SessionSchemaOf(context.Context, *models.Build) (*models.ModuleBuildSchema, error) {
	return nil, nil
}
