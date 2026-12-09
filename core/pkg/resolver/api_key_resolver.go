package resolver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/auth/permissions"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// ErrAPIKeyAlreadyExists is returned by CreateMyAPIKey when the caller
// already has a key. The frontend uses this to decide whether to prompt
// "regenerate" instead of "create".
var ErrAPIKeyAlreadyExists = errors.New("api key already exists for this user")

// IAPIKeyResolver defines the business logic for the APIKey GraphQL type.
type IAPIKeyResolver interface {
	// Queries
	MyAPIKey(ctx context.Context) (*models.APIKey, error)

	// Mutations
	CreateMyAPIKey(ctx context.Context, input *model.APIKeyInput) (*model.APIKeyWithSecret, error)
	RegenerateMyAPIKey(ctx context.Context, input *model.APIKeyInput) (*model.APIKeyWithSecret, error)
	SetMyAPIKeyEnabled(ctx context.Context, enabled bool) (*models.APIKey, error)
	DeleteMyAPIKey(ctx context.Context) (bool, error)
	AdminSetAPIKeyEnabled(ctx context.Context, userID string, enabled bool) (*models.APIKey, error)
	AdminDeleteAPIKey(ctx context.Context, userID string) (bool, error)

	// UserAPIKey is User.apiKey: the user's own, or any user's for one
	// with user:read; nil otherwise.
	UserAPIKey(ctx context.Context, user *models.User) (*models.APIKey, error)

	// Field resolvers
	ID(ctx context.Context, obj *models.APIKey) (string, error)
	LastUsedAt(ctx context.Context, obj *models.APIKey) (*string, error)
	ExpiresAt(ctx context.Context, obj *models.APIKey) (*string, error)
	CreatedAt(ctx context.Context, obj *models.APIKey) (string, error)
	UpdatedAt(ctx context.Context, obj *models.APIKey) (string, error)
}

type apiKeyResolver struct {
	repo repository.IAPIKeyRepository
}

// NewAPIKeyResolver wires the repo into the resolver. No event bus argument
// because API key lifecycle (create / rotate / disable / delete) doesn't
// publish to the timeline today — add the parameter back when it does.
func NewAPIKeyResolver(repo repository.IAPIKeyRepository) IAPIKeyResolver {
	return &apiKeyResolver{repo: repo}
}

// MyAPIKey returns the caller's key or nil if none exists. A nil return is
// the normal "user hasn't generated one yet" state — not an error.
func (r *apiKeyResolver) MyAPIKey(ctx context.Context) (*models.APIKey, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	key, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, nil // no key generated yet — the common path
		}
		return nil, fmt.Errorf("failed to load API key: %w", err)
	}
	return &key, nil
}

// CreateMyAPIKey mints a fresh key. Returns ErrAPIKeyAlreadyExists if the
// user already has one — they should use RegenerateMyAPIKey to rotate.
func (r *apiKeyResolver) CreateMyAPIKey(ctx context.Context, input *model.APIKeyInput) (*model.APIKeyWithSecret, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	readOnly, expiresAt, err := keySettings(input, time.Now())
	if err != nil {
		return nil, err
	}

	if _, err := r.repo.FindByUserID(ctx, uid); err == nil {
		return nil, ErrAPIKeyAlreadyExists
	}

	raw, keyID, secretHash, err := auth.GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate api key: %w", err)
	}

	key := &models.APIKey{
		KeyID:      keyID,
		UserID:     uid,
		SecretHash: secretHash,
		Enabled:    true,
		ReadOnly:   readOnly,
		ExpiresAt:  expiresAt,
		Version:    1,
	}
	if err := r.repo.Create(ctx, key); err != nil {
		return nil, fmt.Errorf("failed to create api key: %w", err)
	}

	// Re-fetch so the qmgo-populated _id and timestamps are present in the
	// returned object.
	created, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to load created api key: %w", err)
	}

	return &model.APIKeyWithSecret{
		APIKey: &created,
		Token:  raw,
	}, nil
}

// RegenerateMyAPIKey overwrites the existing key's secret in place. The
// new token immediately invalidates the old one — any script still using
// the old token gets 401 on its next request.
func (r *apiKeyResolver) RegenerateMyAPIKey(ctx context.Context, input *model.APIKeyInput) (*model.APIKeyWithSecret, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		// No existing key — fall through to create one. Saves the frontend
		// from having to call both endpoints.
		return r.CreateMyAPIKey(ctx, input)
	}
	readOnly, expiresAt, err := keySettings(input, time.Now())
	if err != nil {
		return nil, err
	}

	raw, keyID, secretHash, err := auth.GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate api key: %w", err)
	}

	nextVersion := existing.Version + 1
	if err := r.repo.UpdateSecret(ctx, uid, keyID, secretHash, nextVersion, readOnly, expiresAt); err != nil {
		return nil, fmt.Errorf("failed to rotate api key: %w", err)
	}

	updated, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to load rotated api key: %w", err)
	}

	return &model.APIKeyWithSecret{
		APIKey: &updated,
		Token:  raw,
	}, nil
}

// SetMyAPIKeyEnabled toggles the key without destroying it. Disabled keys
// return 401 in the middleware; re-enabling restores access without a
// regeneration.
func (r *apiKeyResolver) SetMyAPIKeyEnabled(ctx context.Context, enabled bool) (*models.APIKey, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.repo.SetEnabled(ctx, uid, enabled); err != nil {
		return nil, fmt.Errorf("failed to update api key: %w", err)
	}
	updated, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to load api key: %w", err)
	}
	return &updated, nil
}

// DeleteMyAPIKey removes the key entirely.
func (r *apiKeyResolver) DeleteMyAPIKey(ctx context.Context) (bool, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return false, err
	}
	if err := r.repo.DeleteByUserID(ctx, uid); err != nil {
		return false, fmt.Errorf("failed to delete api key: %w", err)
	}
	return true, nil
}

// AdminSetAPIKeyEnabled turns a user's key off or on (an admin's, the
// directive having checked user:update).
func (r *apiKeyResolver) AdminSetAPIKeyEnabled(ctx context.Context, userID string, enabled bool) (*models.APIKey, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, apierr.BadInput("invalid user id")
	}
	if _, err := r.repo.FindByUserID(ctx, uid); err != nil {
		if repository.IsNotFound(err) {
			return nil, apierr.NotFound("the user has no API key")
		}
		return nil, fmt.Errorf("failed to load api key: %w", err)
	}
	if err := r.repo.SetEnabled(ctx, uid, enabled); err != nil {
		return nil, fmt.Errorf("failed to update api key: %w", err)
	}
	updated, err := r.repo.FindByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to load api key: %w", err)
	}
	return &updated, nil
}

// AdminDeleteAPIKey deletes a user's key; false when the user has none.
func (r *apiKeyResolver) AdminDeleteAPIKey(ctx context.Context, userID string) (bool, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false, apierr.BadInput("invalid user id")
	}
	if _, err := r.repo.FindByUserID(ctx, uid); err != nil {
		if repository.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to load api key: %w", err)
	}
	if err := r.repo.DeleteByUserID(ctx, uid); err != nil {
		return false, fmt.Errorf("failed to delete api key: %w", err)
	}
	return true, nil
}

func (r *apiKeyResolver) UserAPIKey(ctx context.Context, user *models.User) (*models.APIKey, error) {
	info := gqlctx.AuthFromContext(ctx)
	if info.UserID != user.UserID.String() && !permissions.HasPermissionForRoles(info.Roles, permissions.UserReadPermission) {
		return nil, nil
	}
	key, err := r.repo.FindByUserID(ctx, user.UserID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to load api key: %w", err)
	}
	return &key, nil
}

// keySettings reads a key's settings from its input: read-only, and when it
// expires (in the future; nil never).
func keySettings(input *model.APIKeyInput, now time.Time) (bool, *time.Time, error) {
	if input == nil {
		return false, nil, nil
	}
	readOnly := input.ReadOnly != nil && *input.ReadOnly
	if input.ExpiresAt == nil || *input.ExpiresAt == "" {
		return readOnly, nil, nil
	}
	at, err := time.Parse(time.RFC3339, *input.ExpiresAt)
	if err != nil {
		return false, nil, apierr.BadInput("expiresAt is not an ISO 8601 time")
	}
	if !at.After(now) {
		return false, nil, apierr.BadInput("expiresAt is not in the future")
	}
	at = at.UTC()
	return readOnly, &at, nil
}

// --- Field resolvers ---

// ID surfaces the public key_id prefix as the GraphQL id. There's no separate
// row UUID worth exposing — key_id is unique and stable across regenerations.
func (r *apiKeyResolver) ID(_ context.Context, obj *models.APIKey) (string, error) {
	return obj.APIKeyID.String(), nil
}

func (r *apiKeyResolver) LastUsedAt(_ context.Context, obj *models.APIKey) (*string, error) {
	if obj.LastUsedAt == nil {
		return nil, nil
	}
	s := obj.LastUsedAt.UTC().Format(time.RFC3339)
	return &s, nil
}

func (r *apiKeyResolver) ExpiresAt(_ context.Context, obj *models.APIKey) (*string, error) {
	if obj.ExpiresAt == nil {
		return nil, nil
	}
	s := obj.ExpiresAt.UTC().Format(time.RFC3339)
	return &s, nil
}

func (r *apiKeyResolver) CreatedAt(_ context.Context, obj *models.APIKey) (string, error) {
	return obj.CreateAt.UTC().Format(time.RFC3339), nil
}

func (r *apiKeyResolver) UpdatedAt(_ context.Context, obj *models.APIKey) (string, error) {
	return obj.UpdateAt.UTC().Format(time.RFC3339), nil
}

// callerUserID extracts and parses the user id from the GraphQL auth context.
// Returns a clear error if the context is missing or malformed — should be
// unreachable behind @hasPermission(permission: "*"), but defensive guards
// here keep the resolver honest if it's ever called from a test that skips
// the directive.
func callerUserID(ctx context.Context) (uuid.UUID, error) {
	info := gqlctx.AuthFromContext(ctx)
	if info.UserID == "" {
		return uuid.Nil, fmt.Errorf("unauthorized")
	}
	uid, err := uuid.Parse(info.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID in token: %w", err)
	}
	return uid, nil
}
