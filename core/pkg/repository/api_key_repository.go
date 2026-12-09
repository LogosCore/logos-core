package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const apiKeyCollection = "api_keys"

// IAPIKeyRepository defines persistence for user-owned API keys.
// One row per user (unique on user_id); KeyID is unique-indexed for O(1)
// middleware lookup by the public prefix carried in the raw token.
type IAPIKeyRepository interface {
	FindByKeyID(ctx context.Context, keyID string) (models.APIKey, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (models.APIKey, error)
	Create(ctx context.Context, key *models.APIKey) error
	// UpdateSecret rotates the key in place, with the new key's settings.
	UpdateSecret(ctx context.Context, userID uuid.UUID, keyID, secretHash string, version int, readOnly bool, expiresAt *time.Time) error
	// FindByUserIDs: the keys of some users, by user id.
	FindByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]models.APIKey, error)
	SetEnabled(ctx context.Context, userID uuid.UUID, enabled bool) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
	TouchLastUsed(ctx context.Context, keyID string, at time.Time) error
	// BackfillAPIKeyIDs gives the keys created before they had ids one.
	BackfillAPIKeyIDs(ctx context.Context) (int64, error)
}

type apiKeyRepository struct {
	coll database.Collection
}

func NewAPIKeyRepository(db database.Database) IAPIKeyRepository {
	coll := db.Collection(apiKeyCollection)

	db.EnsureIndexes(context.Background(), apiKeyCollection, []opts.IndexModel{
		{Key: []string{"key_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"user_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		uniqueIDIndex("api_key_id"),
	})

	return &apiKeyRepository{coll: coll}
}

func (r *apiKeyRepository) FindByKeyID(ctx context.Context, keyID string) (models.APIKey, error) {
	var key models.APIKey
	err := r.coll.FindOne(ctx, bson.M{"key_id": keyID}).One(&key)
	return key, err
}

func (r *apiKeyRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (models.APIKey, error) {
	var key models.APIKey
	err := r.coll.FindOne(ctx, bson.M{"user_id": userID}).One(&key)
	if err == nil && key.APIKeyID == uuid.Nil {
		key.APIKeyID, err = fillID(ctx, r.coll, key.Id, "api_key_id")
	}
	return key, err
}

func (r *apiKeyRepository) Create(ctx context.Context, key *models.APIKey) error {
	if key.APIKeyID == uuid.Nil {
		key.APIKeyID = uuid.New()
	}
	_, err := r.coll.InsertOne(ctx, key)
	return err
}

func (r *apiKeyRepository) UpdateSecret(ctx context.Context, userID uuid.UUID, keyID, secretHash string, version int, readOnly bool, expiresAt *time.Time) error {
	return r.coll.UpdateOne(ctx,
		bson.M{"user_id": userID},
		bson.M{"$set": bson.M{
			"key_id":      keyID,
			"secret_hash": secretHash,
			"version":     version,
			"enabled":     true,
			"read_only":   readOnly,
			"expires_at":  expiresAt,
			// Clear last_used_at on regenerate — the old secret is dead, so
			// any previously-recorded use no longer corresponds to the live
			// credential.
			"last_used_at": nil,
		}},
	)
}

func (r *apiKeyRepository) FindByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]models.APIKey, error) {
	out := make(map[uuid.UUID]models.APIKey, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	var keys []models.APIKey
	if err := r.coll.Find(ctx, bson.M{"user_id": bson.M{"$in": userIDs}}).All(&keys); err != nil {
		return nil, err
	}
	for _, k := range keys {
		out[k.UserID] = k
	}
	return out, nil
}

func (r *apiKeyRepository) SetEnabled(ctx context.Context, userID uuid.UUID, enabled bool) error {
	return r.coll.UpdateOne(ctx,
		bson.M{"user_id": userID},
		bson.M{"$set": bson.M{"enabled": enabled}},
	)
}

func (r *apiKeyRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.coll.Remove(ctx, bson.M{"user_id": userID})
}

func (r *apiKeyRepository) TouchLastUsed(ctx context.Context, keyID string, at time.Time) error {
	return r.coll.UpdateOne(ctx,
		bson.M{"key_id": keyID},
		bson.M{"$set": bson.M{"last_used_at": at}},
	)
}

func (r *apiKeyRepository) BackfillAPIKeyIDs(ctx context.Context) (int64, error) {
	return backfillIDs(ctx, r.coll, "api_key_id")
}
