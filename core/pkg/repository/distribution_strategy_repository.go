package repository

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Distribution strategies: the ways a group's operation files are handed
// out (models.DistributionStrategy), a group's few, each holding some of its
// files; read and written by it, and read by the channel instance each names
// (what core tells it, the downloads it takes).

const distributionStrategyCollection = "distribution_strategies"

// IDistributionStrategyRepository stores distribution strategies.
type IDistributionStrategyRepository interface {
	Insert(ctx context.Context, d *models.DistributionStrategy) error
	// FindByID returns one strategy; IsNotFound on a miss.
	FindByID(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error)
	// ListByGroup returns a group's strategies, oldest first.
	ListByGroup(ctx context.Context, groupID uuid.UUID) ([]models.DistributionStrategy, error)
	CountByGroup(ctx context.Context, groupID uuid.UUID) (int64, error)
	// ListByFile returns the strategies that hold a file.
	ListByFile(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error)
	// Update sets what an operator sets on a strategy (its files whole,
	// each with its grants), in one write that holds only while its
	// revision is still revision, and returns it; false when it moved since,
	// or there is no such strategy.
	Update(ctx context.Context, strategyID uuid.UUID, revision int64, set StrategySet) (*models.DistributionStrategy, bool, error)
	// TakeDownload takes one download off a strategy naming channel for its
	// file at index file of Files, in one write that holds only while it is
	// on, before its end (at now), has a download left and its revision is
	// still revision (the strategy the file was picked from); it returns the
	// strategy as it is after, or false when that did not hold (or there is
	// no such strategy).
	TakeDownload(ctx context.Context, strategyID uuid.UUID, channel string, now time.Time, revision int64, file int) (*models.DistributionStrategy, bool, error)
	// RemoveFile takes a file out of every strategy that holds it.
	RemoveFile(ctx context.Context, fileID uuid.UUID) error
	// ListByChannel returns every strategy naming a channel instance, by id.
	ListByChannel(ctx context.Context, channel string) ([]models.DistributionStrategy, error)
	// FindByIDs returns the strategies of ids that are there.
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error)
	// Delete removes one strategy; false when there was none.
	Delete(ctx context.Context, strategyID uuid.UUID) (bool, error)
	DeleteByGroupID(ctx context.Context, groupID uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
	// GroupIDs and FileIDs list the groups that have strategies and the
	// files strategies hold: what a repair checks for groups and files gone.
	GroupIDs(ctx context.Context) ([]uuid.UUID, error)
	FileIDs(ctx context.Context) ([]uuid.UUID, error)
	// DeleteGroupless removes the strategies of no group (kept before
	// strategies had groups, each of one file), and says how many.
	DeleteGroupless(ctx context.Context) (int64, error)
}

// StrategySet is what an operator sets on a strategy.
type StrategySet struct {
	Files              []models.StrategyFile
	Rolling            models.DistributionRolling
	PerFile            int64
	Rules              []models.DistributionRule
	RulesMatch         models.DistributionRulesMatch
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
		// A group's, oldest first.
		{Key: []string{"group_id", "createAt"}},
		// The strategies holding a file: its delete, its move.
		{Key: []string{"files.file_id"}},
		// The operation's delete.
		{Key: []string{"operation_id"}},
		// What core tells a channel instance: the strategies naming it.
		{Key: []string{"channel", "strategy_id"}},
	})
	return &distributionStrategyRepository{coll: db.Collection(distributionStrategyCollection)}
}

func (r *distributionStrategyRepository) Insert(ctx context.Context, d *models.DistributionStrategy) error {
	if d.Files == nil {
		d.Files = []models.StrategyFile{}
	}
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

func (r *distributionStrategyRepository) ListByGroup(ctx context.Context, groupID uuid.UUID) ([]models.DistributionStrategy, error) {
	out := []models.DistributionStrategy{}
	err := r.coll.Find(ctx, bson.M{"group_id": groupID}).Sort("createAt", "_id").All(&out)
	return out, err
}

func (r *distributionStrategyRepository) CountByGroup(ctx context.Context, groupID uuid.UUID) (int64, error) {
	return r.coll.Count(ctx, bson.M{"group_id": groupID})
}

func (r *distributionStrategyRepository) ListByFile(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error) {
	out := []models.DistributionStrategy{}
	err := r.coll.Find(ctx, bson.M{"files.file_id": fileID}).Sort("strategy_id").All(&out)
	return out, err
}

func (r *distributionStrategyRepository) Update(ctx context.Context, strategyID uuid.UUID, revision int64, set StrategySet) (*models.DistributionStrategy, bool, error) {
	params := set.Params
	if params == nil {
		params = models.JSONMap{}
	}
	files := set.Files
	if files == nil {
		files = []models.StrategyFile{}
	}
	var d models.DistributionStrategy
	err := r.coll.Find(ctx, bson.M{"strategy_id": strategyID, "revision": revision}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": bson.M{"files": files, "rolling": set.Rolling, "per_file": set.PerFile, "rules": set.Rules, "rules_match": set.RulesMatch,
				"channel": set.Channel, "params": params,
				"available_downloads": set.AvailableDownloads, "active": set.Active, "active_until": set.ActiveUntil, "updateAt": time.Now().UTC()},
			"$inc": bson.M{"revision": 1},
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

func (r *distributionStrategyRepository) TakeDownload(ctx context.Context, strategyID uuid.UUID, channel string, now time.Time, revision int64, file int) (*models.DistributionStrategy, bool, error) {
	filter := takeDownloadFilter(strategyID, channel, now)
	// The revision read: its files are where they were, the picked one at
	// its index.
	filter["revision"] = revision
	var d models.DistributionStrategy
	err := r.coll.Find(ctx, filter).Apply(qmgo.Change{
		Update: bson.M{
			"$inc": bson.M{"available_downloads": -1, "granted": 1, "files." + strconv.Itoa(file) + ".grants": 1, "revision": 1},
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

func (r *distributionStrategyRepository) RemoveFile(ctx context.Context, fileID uuid.UUID) error {
	_, err := r.coll.UpdateAll(ctx, bson.M{"files.file_id": fileID}, bson.M{
		"$pull": bson.M{"files": bson.M{"file_id": fileID}},
		"$inc":  bson.M{"revision": 1},
		"$set":  bson.M{"updateAt": time.Now().UTC()},
	})
	return err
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

func (r *distributionStrategyRepository) DeleteByGroupID(ctx context.Context, groupID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"group_id": groupID})
	return err
}

func (r *distributionStrategyRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *distributionStrategyRepository) GroupIDs(ctx context.Context) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	// Those with one: a distinct of a field some lack says null for them.
	err := r.coll.Find(ctx, bson.M{"group_id": bson.M{"$exists": true}}).Distinct("group_id", &ids)
	return ids, err
}

func (r *distributionStrategyRepository) FileIDs(ctx context.Context) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	// Those holding one: a distinct says null for one with no files.
	err := r.coll.Find(ctx, bson.M{"files.file_id": bson.M{"$exists": true}}).Distinct("files.file_id", &ids)
	return ids, err
}

func (r *distributionStrategyRepository) DeleteGroupless(ctx context.Context) (int64, error) {
	res, err := r.coll.RemoveAll(ctx, bson.M{"group_id": bson.M{"$exists": false}})
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}
