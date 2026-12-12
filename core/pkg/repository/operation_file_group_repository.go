package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Operation file groups: the groups an operation's files are kept in (the
// Files page; models.OperationFileGroup). Their counts change one write at
// a time ($inc), which is what operationfiles.Service keeps "a group holds
// files" true by.

const operationFileGroupCollection = "operation_file_groups"

// IOperationFileGroupRepository stores operation file groups.
type IOperationFileGroupRepository interface {
	Insert(ctx context.Context, g *models.OperationFileGroup) error
	// FindByGroupID returns one group, deleting or not; IsNotFound on a
	// miss.
	FindByGroupID(ctx context.Context, groupID uuid.UUID) (*models.OperationFileGroup, error)
	// List returns a page of an operation's groups that hold files and are
	// not deleting, newest first: limit of them from cursor (nil: the
	// first), in display order either way.
	List(ctx context.Context, operationID uuid.UUID, f OperationFileGroupFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFileGroup, error)
	Count(ctx context.Context, operationID uuid.UUID, f OperationFileGroupFilter) (int64, error)
	// Rename gives a group not deleting another name and returns it
	// renamed; IsNotFound on a miss.
	Rename(ctx context.Context, groupID uuid.UUID, name string) (*models.OperationFileGroup, error)
	// Add counts files and their bytes into a group (files > 0: only one
	// not deleting) or out of it (files < 0), and returns it as it is
	// after; false when there is no such group (or, counting in, it is
	// deleting).
	Add(ctx context.Context, groupID uuid.UUID, files, size int64) (*models.OperationFileGroup, bool, error)
	// DeleteIfEmpty removes a group that counts no files; false when it
	// counts some, or is gone.
	DeleteIfEmpty(ctx context.Context, groupID uuid.UUID) (bool, error)
	// Delete removes a group's record, whatever it counts.
	Delete(ctx context.Context, groupID uuid.UUID) error
	// SetKeep sets or clears Keep on a group not deleting and returns it;
	// IsNotFound on a miss.
	SetKeep(ctx context.Context, groupID uuid.UUID, keep bool) (*models.OperationFileGroup, error)
	// SetIdleSince records or clears IdleSince on a group not deleting.
	SetIdleSince(ctx context.Context, groupID uuid.UUID, since *time.Time) error
	// MarkDeleting marks a group deleted and returns it marked; false when
	// it is gone, or deleting already.
	MarkDeleting(ctx context.Context, groupID uuid.UUID, at time.Time) (*models.OperationFileGroup, bool, error)
	// Deleting returns the groups being deleted.
	Deleting(ctx context.Context) ([]models.OperationFileGroup, error)
	// All returns every group: what a repair checks.
	All(ctx context.Context) ([]models.OperationFileGroup, error)
	// SetCounts sets what a group counts, as a repair does.
	SetCounts(ctx context.Context, groupID uuid.UUID, files, size int64) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// OperationFileGroupFilter narrows an operation's groups list. Search is the
// app's search (searchPattern) over a group's name; a group in Holding (the
// groups whose files it matched, IOperationFileRepository.GroupIDsMatching)
// matches too.
type OperationFileGroupFilter struct {
	Search           string
	Holding          []uuid.UUID
	IncludeEphemeral bool
}

type operationFileGroupRepository struct{ coll database.Collection }

func NewOperationFileGroupRepository(db database.Database) IOperationFileGroupRepository {
	db.EnsureIndexes(context.Background(), operationFileGroupCollection, []opts.IndexModel{
		{Key: []string{"group_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// The list: an operation's, newest first (createAt, then _id).
		{Key: []string{"operation_id", "-createAt", "-_id"}},
		// The deletes to finish.
		{Key: []string{"deleting_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		// Idle groups eligible for retention cleanup.
		{Key: []string{"idle_since"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
	})
	return &operationFileGroupRepository{coll: db.Collection(operationFileGroupCollection)}
}

// operationFileGroupListSort orders the groups list: newest first.
var operationFileGroupListSort = pagination.SortKey{Field: "createAt"}

// OperationFileGroupCursor is a group's position in the groups list.
func OperationFileGroupCursor(g *models.OperationFileGroup) string {
	return pagination.EncodeCursor(g.CreateAt, g.Id)
}

func operationFileGroupListFilter(operationID uuid.UUID, f OperationFileGroupFilter) bson.M {
	q := bson.M{"operation_id": operationID, "deleting_at": bson.M{"$exists": false}, "files": bson.M{"$gt": 0}}
	if !f.IncludeEphemeral {
		q["ephemeral"] = bson.M{"$ne": true}
	}
	if f.Search != "" {
		or := bson.A{bson.M{"name": bson.M{"$regex": searchPattern(f.Search), "$options": "i"}}}
		if len(f.Holding) > 0 {
			or = append(or, bson.M{"group_id": bson.M{"$in": f.Holding}})
		}
		q["$or"] = or
	}
	return q
}

func (r *operationFileGroupRepository) Insert(ctx context.Context, g *models.OperationFileGroup) error {
	_, err := r.coll.InsertOne(ctx, g)
	return err
}

func (r *operationFileGroupRepository) FindByGroupID(ctx context.Context, groupID uuid.UUID) (*models.OperationFileGroup, error) {
	var g models.OperationFileGroup
	if err := r.coll.Find(ctx, bson.M{"group_id": groupID}).One(&g); err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *operationFileGroupRepository) List(ctx context.Context, operationID uuid.UUID, f OperationFileGroupFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFileGroup, error) {
	if err := operationFileGroupListSort.ValidateCursor(cursor); err != nil {
		return nil, err
	}
	out := []models.OperationFileGroup{}
	err := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(operationFileGroupListFilter(operationID, f), cursor, forward, operationFileGroupListSort)).
		Sort(pagination.SortFieldsKey(forward, operationFileGroupListSort)...).
		Limit(limit).
		All(&out)
	if !forward {
		slices.Reverse(out)
	}
	return out, err
}

func (r *operationFileGroupRepository) Count(ctx context.Context, operationID uuid.UUID, f OperationFileGroupFilter) (int64, error) {
	return r.coll.Count(ctx, operationFileGroupListFilter(operationID, f))
}

func (r *operationFileGroupRepository) Rename(ctx context.Context, groupID uuid.UUID, name string) (*models.OperationFileGroup, error) {
	var g models.OperationFileGroup
	err := r.coll.Find(ctx, bson.M{"group_id": groupID, "deleting_at": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"name": name, "updateAt": time.Now().UTC()}},
		ReturnNew: true,
	}, &g)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *operationFileGroupRepository) Add(ctx context.Context, groupID uuid.UUID, files, size int64) (*models.OperationFileGroup, bool, error) {
	filter := bson.M{"group_id": groupID}
	update := bson.M{"$inc": bson.M{"files": files, "size": size}}
	if files > 0 {
		filter["deleting_at"] = bson.M{"$exists": false}
		update["$set"] = bson.M{"updateAt": time.Now().UTC()}
	}
	var g models.OperationFileGroup
	err := r.coll.Find(ctx, filter).Apply(qmgo.Change{Update: update, ReturnNew: true}, &g)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &g, true, nil
}

func (r *operationFileGroupRepository) DeleteIfEmpty(ctx context.Context, groupID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"group_id": groupID, "files": bson.M{"$lte": 0}})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (r *operationFileGroupRepository) Delete(ctx context.Context, groupID uuid.UUID) error {
	err := r.coll.Remove(ctx, bson.M{"group_id": groupID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil
	}
	return err
}

func (r *operationFileGroupRepository) MarkDeleting(ctx context.Context, groupID uuid.UUID, at time.Time) (*models.OperationFileGroup, bool, error) {
	var g models.OperationFileGroup
	err := r.coll.Find(ctx, bson.M{"group_id": groupID, "deleting_at": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"deleting_at": at}},
		ReturnNew: true,
	}, &g)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &g, true, nil
}

func (r *operationFileGroupRepository) Deleting(ctx context.Context) ([]models.OperationFileGroup, error) {
	out := []models.OperationFileGroup{}
	err := r.coll.Find(ctx, bson.M{"deleting_at": bson.M{"$exists": true}}).All(&out)
	return out, err
}

func (r *operationFileGroupRepository) All(ctx context.Context) ([]models.OperationFileGroup, error) {
	out := []models.OperationFileGroup{}
	err := r.coll.Find(ctx, bson.M{}).All(&out)
	return out, err
}

func (r *operationFileGroupRepository) SetCounts(ctx context.Context, groupID uuid.UUID, files, size int64) error {
	return r.coll.UpdateOne(ctx, bson.M{"group_id": groupID}, bson.M{"$set": bson.M{"files": files, "size": size}})
}

func (r *operationFileGroupRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *operationFileGroupRepository) SetKeep(ctx context.Context, groupID uuid.UUID, keep bool) (*models.OperationFileGroup, error) {
	var g models.OperationFileGroup
	err := r.coll.Find(ctx, bson.M{"group_id": groupID, "deleting_at": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"keep": keep}},
		ReturnNew: true,
	}, &g)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *operationFileGroupRepository) SetIdleSince(ctx context.Context, groupID uuid.UUID, since *time.Time) error {
	update := bson.M{"$unset": bson.M{"idle_since": ""}}
	if since != nil {
		update = bson.M{"$set": bson.M{"idle_since": *since}}
	}
	err := r.coll.UpdateOne(ctx, bson.M{"group_id": groupID, "deleting_at": bson.M{"$exists": false}}, update)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil
	}
	return err
}
