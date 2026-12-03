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

// Distribution strategies: the ways an operation file is handed out
// (models.DistributionStrategy), a file's few, read and written by it, and
// read by the channel instance each names (what core tells it, the
// downloads it takes).

const distributionStrategyCollection = "distribution_strategies"

// IDistributionStrategyRepository stores distribution strategies.
type IDistributionStrategyRepository interface {
	Insert(ctx context.Context, d *models.DistributionStrategy) error
	// FindByID returns one strategy; IsNotFound on a miss.
	FindByID(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error)
	// ListByFile returns a file's strategies, oldest first.
	ListByFile(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error)
	CountByFile(ctx context.Context, fileID uuid.UUID) (int64, error)
	// Update sets what an operator sets on a strategy, and returns it;
	// IsNotFound on a miss.
	Update(ctx context.Context, strategyID uuid.UUID, set StrategySet) (*models.DistributionStrategy, error)
	// TakeDownload takes one download off a strategy naming channel, in one
	// write that holds only while it is on, before its end (at now) and has a
	// download left; it returns the strategy as it is after, or false when
	// that did not hold (or there is no such strategy).
	TakeDownload(ctx context.Context, strategyID uuid.UUID, channel string, now time.Time) (*models.DistributionStrategy, bool, error)
	// ListByChannel returns every strategy naming a channel instance, by id.
	ListByChannel(ctx context.Context, channel string) ([]models.DistributionStrategy, error)
	// FindByIDs returns the strategies of ids that are there.
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error)
	// Delete removes one strategy; false when there was none.
	Delete(ctx context.Context, strategyID uuid.UUID) (bool, error)
	DeleteByFileID(ctx context.Context, fileID uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
	// FileIDs lists the files that have strategies: what a repair checks
	// for files gone.
	FileIDs(ctx context.Context) ([]uuid.UUID, error)
}

// StrategySet is what an operator sets on a strategy.
type StrategySet struct {
	Channel            string
	Params             models.JSONMap
	AvailableDownloads int64
	Active             bool
	ActiveUntil        *time.Time
}

type distributionStrategyRepository struct{ coll database.Collection }

func NewDistributionStrategyRepository(db database.Database) IDistributionStrategyRepository {
	db.EnsureIndexes(context.Background(), distributionStrategyCollection, []opts.IndexModel{
		{Key: []string{"strategy_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// A file's, oldest first.
		{Key: []string{"file_id", "createAt"}},
		// The operation's delete.
		{Key: []string{"operation_id"}},
		// What core tells a channel instance: the strategies naming it.
		{Key: []string{"channel", "strategy_id"}},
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

func (r *distributionStrategyRepository) Update(ctx context.Context, strategyID uuid.UUID, set StrategySet) (*models.DistributionStrategy, error) {
	params := set.Params
	if params == nil {
		params = models.JSONMap{}
	}
	var d models.DistributionStrategy
	err := r.coll.Find(ctx, bson.M{"strategy_id": strategyID}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": bson.M{"channel": set.Channel, "params": params, "available_downloads": set.AvailableDownloads,
				"active": set.Active, "active_until": set.ActiveUntil, "updateAt": time.Now().UTC()},
		},
		ReturnNew: true,
	}, &d)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// takeDownloadFilter matches a strategy of channel a fetch at now may take a
// download of: on, with none or a later end, and a download left. A strategy
// kept with no end has none (omitted), one set to none since has null:
// {active_until: null} matches both.
func takeDownloadFilter(strategyID uuid.UUID, channel string, now time.Time) bson.M {
	return bson.M{
		"strategy_id":         strategyID,
		"channel":             channel,
		"active":              true,
		"available_downloads": bson.M{"$gt": 0},
		"$or":                 bson.A{bson.M{"active_until": nil}, bson.M{"active_until": bson.M{"$gt": now}}},
	}
}

func (r *distributionStrategyRepository) TakeDownload(ctx context.Context, strategyID uuid.UUID, channel string, now time.Time) (*models.DistributionStrategy, bool, error) {
	var d models.DistributionStrategy
	err := r.coll.Find(ctx, takeDownloadFilter(strategyID, channel, now)).Apply(qmgo.Change{
		Update: bson.M{
			"$inc": bson.M{"available_downloads": -1},
			"$set": bson.M{"updateAt": now},
		},
		ReturnNew: true,
	}, &d)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &d, true, nil
}

func (r *distributionStrategyRepository) ListByChannel(ctx context.Context, channel string) ([]models.DistributionStrategy, error) {
	out := []models.DistributionStrategy{}
	err := r.coll.Find(ctx, bson.M{"channel": channel}).Sort("strategy_id").All(&out)
	return out, err
}

func (r *distributionStrategyRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error) {
	out := []models.DistributionStrategy{}
	if len(ids) == 0 {
		return out, nil
	}
	err := r.coll.Find(ctx, bson.M{"strategy_id": bson.M{"$in": ids}}).All(&out)
	return out, err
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
