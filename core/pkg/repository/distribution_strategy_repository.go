package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Distribution strategies: the ways an operation file may be handed out
// (models.DistributionStrategy), a file's few, read and written by it.

const distributionStrategyCollection = "distribution_strategies"

// IDistributionStrategyRepository stores distribution strategies.
type IDistributionStrategyRepository interface {
	Insert(ctx context.Context, d *models.DistributionStrategy) error
	// FindByID returns one strategy; IsNotFound on a miss.
	FindByID(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error)
	// ListByFile returns a file's strategies, oldest first.
	ListByFile(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error)
	CountByFile(ctx context.Context, fileID uuid.UUID) (int64, error)
	// Update sets what an operator sets on a strategy and returns it;
	// IsNotFound on a miss.
	Update(ctx context.Context, strategyID uuid.UUID, availableDownloads int64, active bool, activeUntil *time.Time) (*models.DistributionStrategy, error)
	// Delete removes one strategy; false when there was none.
	Delete(ctx context.Context, strategyID uuid.UUID) (bool, error)
	DeleteByFileID(ctx context.Context, fileID uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
	// FileIDs lists the files that have strategies: what a repair checks
	// for files gone.
	FileIDs(ctx context.Context) ([]uuid.UUID, error)
}

type distributionStrategyRepository struct{ coll database.Collection }

func NewDistributionStrategyRepository(db database.Database) IDistributionStrategyRepository {
	db.EnsureIndexes(context.Background(), distributionStrategyCollection, []opts.IndexModel{
		{Key: []string{"strategy_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// A file's, oldest first.
		{Key: []string{"file_id", "createAt"}},
		// The operation's delete.
		{Key: []string{"operation_id"}},
	})
	return &distributionStrategyRepository{coll: db.Collection(distributionStrategyCollection)}
}

func (r *distributionStrategyRepository) Insert(ctx context.Context, d *models.DistributionStrategy) error {
	_, err := r.coll.InsertOne(ctx, d)
	return err
}

func (r *distributionStrategyRepository) FindByID(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error) {
	var d models.DistributionStrategy
	if err := r.coll.Find(ctx, bson.M{"strategy_id": strategyID}).One(&d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *distributionStrategyRepository) ListByFile(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error) {
	out := []models.DistributionStrategy{}
	err := r.coll.Find(ctx, bson.M{"file_id": fileID}).Sort("createAt", "_id").All(&out)
	return out, err
}

func (r *distributionStrategyRepository) CountByFile(ctx context.Context, fileID uuid.UUID) (int64, error) {
	return r.coll.Count(ctx, bson.M{"file_id": fileID})
}

func (r *distributionStrategyRepository) Update(ctx context.Context, strategyID uuid.UUID, availableDownloads int64, active bool, activeUntil *time.Time) (*models.DistributionStrategy, error) {
	var d models.DistributionStrategy
	err := r.coll.Find(ctx, bson.M{"strategy_id": strategyID}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"available_downloads": availableDownloads, "active": active, "active_until": activeUntil,
			"updateAt": time.Now().UTC()}},
		ReturnNew: true,
	}, &d)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *distributionStrategyRepository) Delete(ctx context.Context, strategyID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"strategy_id": strategyID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (r *distributionStrategyRepository) DeleteByFileID(ctx context.Context, fileID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"file_id": fileID})
	return err
}

func (r *distributionStrategyRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *distributionStrategyRepository) FileIDs(ctx context.Context) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	err := r.coll.Find(ctx, bson.M{}).Distinct("file_id", &ids)
	return ids, err
}
