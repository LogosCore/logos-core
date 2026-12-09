package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// APIKeyAuthCacheKey names the cache entry the auth middleware keeps for one
// personal API key: the key row and its owner, resolved once and reused
// for a short while (two Mongo reads a request otherwise, and a script
// makes many). Declared here, beside the writes that must evict it.
func APIKeyAuthCacheKey(keyID string) string { return "apikeyauth:" + keyID }

// APIKeyAuthEntry is what the middleware caches: the key and its owner, as
// they were when resolved. SecretHash travels apart, as models.APIKey hides
// it from JSON.
type APIKeyAuthEntry struct {
	Key        models.APIKey `json:"key"`
	SecretHash string        `json:"secretHash"`
	User       models.User   `json:"user"`
}

// NewAPIKeyAuthEntry builds an entry that survives the JSON round trip.
func NewAPIKeyAuthEntry(key models.APIKey, user models.User) APIKeyAuthEntry {
	return APIKeyAuthEntry{Key: key, SecretHash: key.SecretHash, User: user}
}

// Restore puts the secret hash back on the key after decoding.
func (e *APIKeyAuthEntry) Restore() { e.Key.SecretHash = e.SecretHash }

// apiKeyAuthCacheEvictor drops a key's cached entry on every change to it:
// a rotated, disabled or deleted key stops working at once, not when the
// entry would have expired.
type apiKeyAuthCacheEvictor struct {
	IAPIKeyRepository
	cache cache.Cache
}

// NewAPIKeyRepositoryWithAuthCache wraps the repository so its writes evict
// the middleware's entries. Nil or disabled cache: the repository as is.
func NewAPIKeyRepositoryWithAuthCache(inner IAPIKeyRepository, c cache.Cache) IAPIKeyRepository {
	if c == nil || !c.IsEnabled() {
		return inner
	}
	return &apiKeyAuthCacheEvictor{IAPIKeyRepository: inner, cache: c}
}

// evictUser drops the entry of user's key (read first: the cache is keyed
// by the public key id).
func evictAPIKeyOf(ctx context.Context, keys IAPIKeyRepository, c cache.Cache, userID uuid.UUID) {
	if key, err := keys.FindByUserID(ctx, userID); err == nil {
		_ = c.Del(ctx, APIKeyAuthCacheKey(key.KeyID))
	}
}

func (r *apiKeyAuthCacheEvictor) UpdateSecret(ctx context.Context, userID uuid.UUID, keyID, secretHash string, version int, readOnly bool, expiresAt *time.Time) error {
	evictAPIKeyOf(ctx, r.IAPIKeyRepository, r.cache, userID)
	if err := r.IAPIKeyRepository.UpdateSecret(ctx, userID, keyID, secretHash, version, readOnly, expiresAt); err != nil {
		return err
	}
	_ = r.cache.Del(ctx, APIKeyAuthCacheKey(keyID))
	return nil
}

func (r *apiKeyAuthCacheEvictor) SetEnabled(ctx context.Context, userID uuid.UUID, enabled bool) error {
	if err := r.IAPIKeyRepository.SetEnabled(ctx, userID, enabled); err != nil {
		return err
	}
	evictAPIKeyOf(ctx, r.IAPIKeyRepository, r.cache, userID)
	return nil
}

func (r *apiKeyAuthCacheEvictor) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	evictAPIKeyOf(ctx, r.IAPIKeyRepository, r.cache, userID)
	return r.IAPIKeyRepository.DeleteByUserID(ctx, userID)
}

// userAPIKeyEvictor drops a user's key entry on every change to the user
// (deactivated, roles changed, deleted): the key acts as its owner now,
// never as the owner was.
type userAPIKeyEvictor struct {
	IUserRepository
	keys  IAPIKeyRepository
	cache cache.Cache
}

// NewUserRepositoryEvictingAPIKeys wraps the user repository so its writes
// evict the user's API key entry. Nil or disabled cache: as is.
func NewUserRepositoryEvictingAPIKeys(inner IUserRepository, keys IAPIKeyRepository, c cache.Cache) IUserRepository {
	if c == nil || !c.IsEnabled() {
		return inner
	}
	return &userAPIKeyEvictor{IUserRepository: inner, keys: keys, cache: c}
}

func (r *userAPIKeyEvictor) Update(ctx context.Context, user *models.User, updates map[string]interface{}) error {
	if err := r.IUserRepository.Update(ctx, user, updates); err != nil {
		return err
	}
	evictAPIKeyOf(ctx, r.keys, r.cache, user.UserID)
	return nil
}

func (r *userAPIKeyEvictor) Delete(ctx context.Context, user *models.User) error {
	evictAPIKeyOf(ctx, r.keys, r.cache, user.UserID)
	return r.IUserRepository.Delete(ctx, user)
}
