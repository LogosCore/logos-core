package repository

import (
	"context"

	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const storageRetentionCollection = "storage_retention"

// StorageRetentionKeyRecordings and StorageRetentionKeyOperationFiles identify
// each retention policy document in storage_retention.
const (
	StorageRetentionKeyRecordings     = "recordings"
	StorageRetentionKeyOperationFiles = "operation_files"
)

// IStorageRetentionRepository keeps the retention policies
// (models.StorageRetention): one per target key (recordings, operation_files).
type IStorageRetentionRepository interface {
	// Get is the recordings policy: off, at models.DefaultRetentionDays, before
	// an admin set it.
	Get(ctx context.Context) (models.StorageRetention, error)
	Set(ctx context.Context, p models.StorageRetention) error
	// GetFor reads the policy for key, returning fallback when no document exists yet.
	GetFor(ctx context.Context, key string, fallback models.StorageRetention) (models.StorageRetention, error)
	SetFor(ctx context.Context, key string, p models.StorageRetention) error
}

type storageRetentionRepository struct{ coll database.Collection }

func NewStorageRetentionRepository(db database.Database) IStorageRetentionRepository {
	db.EnsureIndexes(context.Background(), storageRetentionCollection, []opts.IndexModel{
		{Key: []string{"key"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
	})
	return &storageRetentionRepository{coll: db.Collection(storageRetentionCollection)}
}

// storageRetentionDoc is the policy as it is kept.
type storageRetentionDoc struct {
	Key                     string `bson:"key"`
	models.StorageRetention `bson:",inline"`
}

func (r *storageRetentionRepository) Get(ctx context.Context) (models.StorageRetention, error) {
	return r.GetFor(ctx, StorageRetentionKeyRecordings, models.StorageRetention{OlderThanDays: models.DefaultRetentionDays})
}

func (r *storageRetentionRepository) Set(ctx context.Context, p models.StorageRetention) error {
	return r.SetFor(ctx, StorageRetentionKeyRecordings, p)
}

func (r *storageRetentionRepository) GetFor(ctx context.Context, key string, fallback models.StorageRetention) (models.StorageRetention, error) {
	var doc storageRetentionDoc
	err := r.coll.Find(ctx, bson.M{"key": key}).One(&doc)
	if IsNotFound(err) {
		return fallback, nil
	}
	if err != nil {
		return models.StorageRetention{}, err
	}
	return doc.StorageRetention, nil
}

func (r *storageRetentionRepository) SetFor(ctx context.Context, key string, p models.StorageRetention) error {
	_, err := r.coll.Upsert(ctx, bson.M{"key": key}, storageRetentionDoc{Key: key, StorageRetention: p})
	return err
}
