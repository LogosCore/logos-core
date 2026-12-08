package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

type RedisConfig struct {
	Host         string
	Port         string
	Password     string
	CacheEnabled bool
	Logger       *zap.Logger
}

type redisCache struct {
	client       *redis.Client
	cacheEnabled bool
	logger       *zap.Logger
}

func NewRedisCache(ctx context.Context, cfg RedisConfig) (Cache, error) {
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Password,
		DB:       0,
	})

	var err error
	for i := 1; i <= 3; i++ {
		err = client.Ping(ctx).Err()
		if err == nil {
			break
		}
		cfg.Logger.Warn("Failed to connect to Redis",
			zap.Int("attempt", i),
			zap.Error(err),
		)
		if i < 3 {
			time.Sleep(3 * time.Second)
		}
	}

	if err != nil {
		_ = client.Close() // already returning an error; nothing to add
		return nil, fmt.Errorf("failed to connect to Redis after 3 attempts: %w", err)
	}

	cfg.Logger.Info("Redis connection established")

	return &redisCache{
		client:       client,
		cacheEnabled: cfg.CacheEnabled,
		logger:       cfg.Logger,
	}, nil
}

func (r *redisCache) IsEnabled() bool {
	return r.cacheEnabled
}

// GetRange is the bytes start to end (both in) of the string at key: ""
// for a key that is not there, or a range past its end.
func (r *redisCache) GetRange(ctx context.Context, key string, start, end int64) (string, error) {
	return r.client.GetRange(ctx, key, start, end).Result()
}

func (r *redisCache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *redisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *redisCache) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return r.client.SetNX(ctx, key, value, expiration).Result()
}

// incrWithTTLScript increments a counter and sets its TTL only on the first
// increment.
//
// Lua rather than INCR-then-EXPIRE for two reasons. Expiring unconditionally
// would push the deadline forward on every call, so a continuously busy
// counter would never reset and the limit would become permanent. Doing it in
// two round trips instead leaves a window where a crash between them leaves a
// counter with no TTL at all — which, for a rate limiter, means locking a key
// out forever.
var incrWithTTLScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return n
`)

func (r *redisCache) IncrWithTTL(ctx context.Context, key string, expiration time.Duration) (int64, error) {
	return incrWithTTLScript.Run(ctx, r.client, []string{key}, expiration.Milliseconds()).Int64()
}

// appendAtScript appends ARGV[2] to KEYS[1] when its length is ARGV[1].
//
// Lua so the length check and the append are one step: checked from Go, two
// retries of the same chunk racing each other would both see the old length
// and both append. A retry of the chunk that already landed (it ends exactly
// at the current length and the bytes match) succeeds without appending, so
// a client that lost the first reply can resend safely.
//
// Returns {status, length}: status 1 appended or already there, 0 offset
// mismatch, -1 over the cap ARGV[3]. ARGV[4] is the TTL in milliseconds.
var appendAtScript = redis.NewScript(`
local cur = redis.call('STRLEN', KEYS[1])
local off = tonumber(ARGV[1])
local chunk = ARGV[2]
local len = string.len(chunk)
if off ~= cur then
  if len > 0 and off < cur and off + len == cur and redis.call('GETRANGE', KEYS[1], off, cur - 1) == chunk then
    redis.call('PEXPIRE', KEYS[1], ARGV[4])
    return {1, cur}
  end
  return {0, cur}
end
if cur + len > tonumber(ARGV[3]) then
  return {-1, cur}
end
local n = cur
if len > 0 then
  n = redis.call('APPEND', KEYS[1], chunk)
end
if n > 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[4])
end
return {1, n}
`)

func (r *redisCache) AppendAt(ctx context.Context, key string, offset int64, chunk string, maxBytes int64, expiration time.Duration) (int64, error) {
	res, err := appendAtScript.Run(ctx, r.client, []string{key},
		offset, chunk, maxBytes, expiration.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, err
	}
	if len(res) != 2 {
		return 0, fmt.Errorf("append: unexpected reply %v", res)
	}
	switch res[0] {
	case 1:
		return res[1], nil
	case 0:
		return 0, &OffsetMismatchError{Have: res[1]}
	default:
		return 0, ErrTooLarge
	}
}

func (r *redisCache) SetWithTags(ctx context.Context, key string, value interface{}, tags []string, expiration time.Duration) error {
	if err := r.client.Set(ctx, key, value, expiration).Err(); err != nil {
		return err
	}
	for _, tag := range tags {
		tagKey := "tag:" + tag
		if err := r.client.SAdd(ctx, tagKey, key).Err(); err != nil {
			return err
		}
		if err := r.client.Expire(ctx, tagKey, expiration+time.Minute).Err(); err != nil {
			return err
		}
	}
	return nil
}

func (r *redisCache) Del(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

func (r *redisCache) Close() error {
	return r.client.Close()
}

func (r *redisCache) InvalidateCache(ctx context.Context, entityName string, entityID string) error {
	if !r.cacheEnabled {
		return nil
	}

	tags := getTagsForInvalidation(entityName, entityID)
	if len(tags) == 0 {
		return nil
	}
	return r.invalidateByTags(ctx, tags)
}

func (r *redisCache) invalidateByTag(ctx context.Context, tag string) error {
	tagKey := "tag:" + tag
	keys, err := r.client.SMembers(ctx, tagKey).Result()
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		return nil
	}

	keysToDelete := append(keys, tagKey)
	return r.client.Del(ctx, keysToDelete...).Err()
}

func (r *redisCache) invalidateByTags(ctx context.Context, tags []string) error {
	for _, tag := range tags {
		if err := r.invalidateByTag(ctx, tag); err != nil {
			return err
		}
	}
	return nil
}

func getTagsForInvalidation(entityName, entityID string) []string {
	tags := []string{entityName}
	if entityID != "" {
		tags = append(tags, entityName+":"+entityID)
	}
	return tags
}

// GetCachedData retrieves and unmarshals cached data. Returns (true, nil) on hit,
// (false, nil) on miss, (false, error) on corrupted data.
func GetCachedData[T any](c Cache, ctx context.Context, cacheKey string, output *T) (bool, error) {
	if !c.IsEnabled() {
		return false, nil
	}

	cachedData, err := c.Get(ctx, cacheKey)
	if err != nil {
		// A cache that cannot be read is a cache miss: the caller recomputes
		// from the source of truth, which is always correct, just slower.
		// Redis being down must not fail requests that merely hoped for a
		// cached answer.
		return false, nil //nolint:nilerr // unreachable cache == miss, by design
	}

	if err := json.Unmarshal([]byte(cachedData), output); err != nil {
		_ = c.Del(ctx, cacheKey)
		return false, fmt.Errorf("cache unmarshal error for key %s: %w", cacheKey, err)
	}
	return true, nil
}

// SetCachedData marshals and stores data with auto-detected TTL and tags.
func SetCachedData[T any](c Cache, ctx context.Context, cacheKey string, data T) error {
	if !c.IsEnabled() {
		return nil
	}

	serializedData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("cache marshal error for key %s: %w", cacheKey, err)
	}

	ttl := GetTTLForKey(cacheKey)
	tags := GetTagsForKey(cacheKey)
	return c.SetWithTags(ctx, cacheKey, serializedData, tags, ttl)
}

// GetTagsForKey extracts tags from the cache key by convention.
// The first colon-separated segment is used as the entity tag.
func GetTagsForKey(cacheKey string) []string {
	parts := strings.SplitN(cacheKey, ":", 2)
	if len(parts) > 0 && parts[0] != "" {
		return []string{parts[0]}
	}
	return nil
}
