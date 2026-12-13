package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	mopts "go.mongodb.org/mongo-driver/mongo/options"
)

const regListingCollection = "reg_listings"

// IRegListingRepository keeps where each task's registry listings stand as
// their pieces come, so a listing's pieces share its time and what a whole
// one no longer has is marked gone once all pieces are applied.
type IRegListingRepository interface {
	Piece(ctx context.Context, taskID uuid.UUID, p protocol.RegPiece, now time.Time) (*models.RegListing, error)
	Stash(ctx context.Context, taskID uuid.UUID, p protocol.RegPiece) error
	TakePending(ctx context.Context, taskID uuid.UUID, id uint64) ([]models.RegPendingPiece, error)
	Applied(ctx context.Context, taskID uuid.UUID, id uint64, parts []uint64) (*models.RegListing, error)
	ClaimWhole(ctx context.Context, taskID uuid.UUID, id uint64) (bool, error)
}

type regListingRepository struct {
	coll database.Collection
}

func NewRegListingRepository(db database.Database) IRegListingRepository {
	db.EnsureIndexes(context.Background(), regListingCollection, []opts.IndexModel{
		{Key: []string{"task_id", "id"}, IndexOptions: new(mopts.IndexOptions).SetUnique(true)},
		{Key: []string{"created_at"}, IndexOptions: new(mopts.IndexOptions).SetExpireAfterSeconds(FsListingTTL)},
	})
	return &regListingRepository{coll: db.Collection(regListingCollection)}
}

func (r *regListingRepository) update(ctx context.Context, filter, update bson.M, upsert bool) (*models.RegListing, error) {
	c, err := r.coll.RawCollection()
	if err != nil {
		return nil, err
	}
	o := mopts.FindOneAndUpdate().SetReturnDocument(mopts.After).SetUpsert(upsert)
	var l models.RegListing
	if err := c.FindOneAndUpdate(ctx, filter, update, o).Decode(&l); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *regListingRepository) Piece(ctx context.Context, taskID uuid.UUID, p protocol.RegPiece, now time.Time) (*models.RegListing, error) {
	set := bson.M{}
	if p.Part == 0 {
		set["path"] = p.Path
		if p.Modified != nil {
			set["modified"] = *p.Modified
		}
		if p.SID != "" {
			set["sid"] = p.SID
		}
		if p.User != "" {
			set["user"] = p.User
		}
		if p.Err != "" {
			set["err"] = p.Err
		}
	}
	if p.Last {
		set["last"] = p.Part
	}
	if p.Partial {
		set["partial"] = true
	}
	update := bson.M{"$setOnInsert": bson.M{"at": now, "created_at": now}}
	if len(set) > 0 {
		update["$set"] = set
	}
	l, err := r.update(ctx, listingKey(taskID, p.ID), update, true)
	if mongo.IsDuplicateKeyError(err) {
		return r.update(ctx, listingKey(taskID, p.ID), update, true)
	}
	return l, err
}

func (r *regListingRepository) Stash(ctx context.Context, taskID uuid.UUID, p protocol.RegPiece) error {
	_, err := r.update(ctx, listingKey(taskID, p.ID),
		bson.M{"$push": bson.M{"pending": models.RegPendingPiece{Part: p.Part, Subkeys: p.Subkeys, Values: p.Values}}}, false)
	return err
}

func (r *regListingRepository) TakePending(ctx context.Context, taskID uuid.UUID, id uint64) ([]models.RegPendingPiece, error) {
	c, err := r.coll.RawCollection()
	if err != nil {
		return nil, err
	}
	var l models.RegListing
	err = c.FindOneAndUpdate(ctx, bson.M{"task_id": taskID, "id": id, "pending.0": bson.M{"$exists": true}},
		bson.M{"$unset": bson.M{"pending": ""}}, mopts.FindOneAndUpdate().SetReturnDocument(mopts.Before)).Decode(&l)
	if IsNotFound(err) {
		return nil, nil
	}
	return l.Pending, err
}

func (r *regListingRepository) Applied(ctx context.Context, taskID uuid.UUID, id uint64, parts []uint64) (*models.RegListing, error) {
	return r.update(ctx, listingKey(taskID, id), bson.M{"$addToSet": bson.M{"applied": bson.M{"$each": parts}}}, false)
}

func (r *regListingRepository) ClaimWhole(ctx context.Context, taskID uuid.UUID, id uint64) (bool, error) {
	c, err := r.coll.RawCollection()
	if err != nil {
		return false, err
	}
	res, err := c.UpdateOne(ctx, bson.M{"task_id": taskID, "id": id, "whole": bson.M{"$ne": true}},
		bson.M{"$set": bson.M{"whole": true}})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount > 0, nil
}
