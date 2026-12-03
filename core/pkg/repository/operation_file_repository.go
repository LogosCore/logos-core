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

// Operation files: the files operators keep in an operation, in groups (the
// Files page; models/operation_file.go). The bytes are in the operation
// files bucket. A deleted file is marked (deleted_at) before its bytes and
// its record go: every read here but FindByFileID and Marked leaves the
// marked out.

const operationFileCollection = "operation_files"

// IOperationFileRepository stores operation files' records.
type IOperationFileRepository interface {
	Insert(ctx context.Context, f *models.OperationFile) error
	// FindByFileID returns one file, marked deleted or not; IsNotFound on a
	// miss.
	FindByFileID(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	// FindByFileIDs returns the records of ids that are there, marked ones
	// too.
	FindByFileIDs(ctx context.Context, ids []uuid.UUID) ([]models.OperationFile, error)
	// List returns a page of a group's files, newest first: limit of them
	// from cursor (nil: the first), in display order either way.
	List(ctx context.Context, groupID uuid.UUID, f OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error)
	Count(ctx context.Context, groupID uuid.UUID, f OperationFileFilter) (int64, error)
	// GroupIDsMatching lists the groups of an operation that hold a file
	// search matches (OperationFileFilter's fields): the groups list's
	// search.
	GroupIDsMatching(ctx context.Context, operationID uuid.UUID, search string) ([]uuid.UUID, error)
	// FilesOfGroups returns the files of those groups, at most limit.
	FilesOfGroups(ctx context.Context, groupIDs []uuid.UUID, limit int64) ([]models.OperationFile, error)
	// Rename gives a file another name and returns it renamed; IsNotFound
	// on a miss.
	Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error)
	// Move moves a file from group from into group to; false when it is not
	// in from (any more), or is gone.
	Move(ctx context.Context, fileID, from, to uuid.UUID) (bool, error)
	// Mark marks a file deleted and returns it as it was; false when it is
	// gone, or marked already.
	Mark(ctx context.Context, fileID uuid.UUID, at time.Time) (*models.OperationFile, bool, error)
	// MarkGroup marks every file of a group deleted; how many it marked.
	MarkGroup(ctx context.Context, groupID uuid.UUID, at time.Time) (int64, error)
	// Marked returns up to limit files marked deleted, whose bytes and
	// records are still to remove.
	Marked(ctx context.Context, limit int64) ([]models.OperationFile, error)
	// Records counts a group's records, marked or not.
	Records(ctx context.Context, groupID uuid.UUID) (int64, error)
	// Delete removes one file's record; false when there was none.
	Delete(ctx context.Context, fileID uuid.UUID) (bool, error)
	// Counts is what every group holds, by its id: what a repair checks
	// the groups' counts against.
	Counts(ctx context.Context) (map[uuid.UUID]OperationFileCount, error)
	// Ungrouped returns the files of no group, or of one of groupIDs (ids
	// no group has): what a repair gives groups.
	Ungrouped(ctx context.Context, groupIDs []uuid.UUID) ([]models.OperationFile, error)
	// SetGroup puts a file in a group, as a repair does.
	SetGroup(ctx context.Context, fileID, groupID uuid.UUID) error
	// FileIDsByOperation lists an operation's files' ids: what an
	// operation's delete removes from the bucket.
	FileIDsByOperation(ctx context.Context, operationID uuid.UUID) ([]uuid.UUID, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// OperationFileFilter narrows a group's files list. Search is the app's
// search (searchPattern) over a file's name, type, SHA-256 and who uploaded
// it.
type OperationFileFilter struct {
	Search string
}

// OperationFileCount is what a group holds: its files and their bytes.
type OperationFileCount struct {
	Files int64 `bson:"files"`
	Size  int64 `bson:"size"`
}

type operationFileRepository struct{ coll database.Collection }

func NewOperationFileRepository(db database.Database) IOperationFileRepository {
	db.EnsureIndexes(context.Background(), operationFileCollection, []opts.IndexModel{
		{Key: []string{"file_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// A group's files, newest first (createAt, then _id).
		{Key: []string{"group_id", "-createAt", "-_id"}},
		// An operation's: the groups list's search, the operation's delete.
		{Key: []string{"operation_id", "-createAt", "-_id"}},
		// The deletes to finish.
		{Key: []string{"deleted_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
	})
	return &operationFileRepository{coll: db.Collection(operationFileCollection)}
}

// operationFileListSort orders a group's files list: newest first.
var operationFileListSort = pagination.SortKey{Field: "createAt"}

// OperationFileCursor is a file's position in a group's files list.
func OperationFileCursor(f *models.OperationFile) string {
	return pagination.EncodeCursor(f.CreateAt, f.Id)
}

// live is the deleted_at of files not marked deleted.
func live() bson.M { return bson.M{"$exists": false} }

// fileSearch is the $or a search matches a file by.
func fileSearch(search string) bson.A {
	rx := bson.M{"$regex": searchPattern(search), "$options": "i"}
	or := bson.A{}
	for _, field := range []string{"name", "content_type", "sha256", "uploaded_by.name"} {
		or = append(or, bson.M{field: rx})
	}
	return or
}

func operationFileListFilter(groupID uuid.UUID, f OperationFileFilter) bson.M {
	q := bson.M{"group_id": groupID, "deleted_at": live()}
	if f.Search != "" {
		q["$or"] = fileSearch(f.Search)
	}
	return q
}

func (r *operationFileRepository) Insert(ctx context.Context, f *models.OperationFile) error {
	_, err := r.coll.InsertOne(ctx, f)
	return err
}

func (r *operationFileRepository) FindByFileID(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error) {
	var f models.OperationFile
	if err := r.coll.Find(ctx, bson.M{"file_id": fileID}).One(&f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *operationFileRepository) FindByFileIDs(ctx context.Context, ids []uuid.UUID) ([]models.OperationFile, error) {
	out := []models.OperationFile{}
	if len(ids) == 0 {
		return out, nil
	}
	err := r.coll.Find(ctx, bson.M{"file_id": bson.M{"$in": ids}}).All(&out)
	return out, err
}

func (r *operationFileRepository) List(ctx context.Context, groupID uuid.UUID, f OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error) {
	if err := operationFileListSort.ValidateCursor(cursor); err != nil {
		return nil, err
	}
	out := []models.OperationFile{}
	err := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(operationFileListFilter(groupID, f), cursor, forward, operationFileListSort)).
		Sort(pagination.SortFieldsKey(forward, operationFileListSort)...).
		Limit(limit).
		All(&out)
	if !forward {
		slices.Reverse(out)
	}
	return out, err
}

func (r *operationFileRepository) Count(ctx context.Context, groupID uuid.UUID, f OperationFileFilter) (int64, error) {
	return r.coll.Count(ctx, operationFileListFilter(groupID, f))
}

func (r *operationFileRepository) GroupIDsMatching(ctx context.Context, operationID uuid.UUID, search string) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID, "deleted_at": live(), "$or": fileSearch(search)}).Distinct("group_id", &ids)
	return ids, err
}

func (r *operationFileRepository) FilesOfGroups(ctx context.Context, groupIDs []uuid.UUID, limit int64) ([]models.OperationFile, error) {
	out := []models.OperationFile{}
	if len(groupIDs) == 0 {
		return out, nil
	}
	err := r.coll.Find(ctx, bson.M{"group_id": bson.M{"$in": groupIDs}, "deleted_at": live()}).Limit(limit).All(&out)
	return out, err
}

func (r *operationFileRepository) Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error) {
	var f models.OperationFile
	err := r.coll.Find(ctx, bson.M{"file_id": fileID, "deleted_at": live()}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"name": name, "updateAt": time.Now().UTC()}},
		ReturnNew: true,
	}, &f)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *operationFileRepository) Move(ctx context.Context, fileID, from, to uuid.UUID) (bool, error) {
	err := r.coll.UpdateOne(ctx, bson.M{"file_id": fileID, "group_id": from, "deleted_at": live()},
		bson.M{"$set": bson.M{"group_id": to, "updateAt": time.Now().UTC()}})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (r *operationFileRepository) Mark(ctx context.Context, fileID uuid.UUID, at time.Time) (*models.OperationFile, bool, error) {
	var f models.OperationFile
	err := r.coll.Find(ctx, bson.M{"file_id": fileID, "deleted_at": live()}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"deleted_at": at}},
	}, &f)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &f, true, nil
}

func (r *operationFileRepository) MarkGroup(ctx context.Context, groupID uuid.UUID, at time.Time) (int64, error) {
	res, err := r.coll.UpdateAll(ctx, bson.M{"group_id": groupID, "deleted_at": live()}, bson.M{"$set": bson.M{"deleted_at": at}})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

func (r *operationFileRepository) Marked(ctx context.Context, limit int64) ([]models.OperationFile, error) {
	out := []models.OperationFile{}
	err := r.coll.Find(ctx, bson.M{"deleted_at": bson.M{"$exists": true}}).Limit(limit).All(&out)
	return out, err
}

func (r *operationFileRepository) Records(ctx context.Context, groupID uuid.UUID) (int64, error) {
	return r.coll.Count(ctx, bson.M{"group_id": groupID})
}

func (r *operationFileRepository) Delete(ctx context.Context, fileID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"file_id": fileID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (r *operationFileRepository) Counts(ctx context.Context) (map[uuid.UUID]OperationFileCount, error) {
	var rows []struct {
		GroupID            uuid.UUID `bson:"_id"`
		OperationFileCount `bson:",inline"`
	}
	err := r.coll.Aggregate(ctx, bson.A{
		bson.M{"$match": bson.M{"deleted_at": live(), "group_id": bson.M{"$exists": true}}},
		bson.M{"$group": bson.M{"_id": "$group_id", "files": bson.M{"$sum": 1}, "size": bson.M{"$sum": "$size"}}},
	}).All(&rows)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]OperationFileCount, len(rows))
	for _, row := range rows {
		out[row.GroupID] = row.OperationFileCount
	}
	return out, nil
}

func (r *operationFileRepository) Ungrouped(ctx context.Context, groupIDs []uuid.UUID) ([]models.OperationFile, error) {
	or := bson.A{bson.M{"group_id": bson.M{"$exists": false}}}
	if len(groupIDs) > 0 {
		or = append(or, bson.M{"group_id": bson.M{"$in": groupIDs}})
	}
	out := []models.OperationFile{}
	err := r.coll.Find(ctx, bson.M{"deleted_at": live(), "$or": or}).All(&out)
	return out, err
}

func (r *operationFileRepository) SetGroup(ctx context.Context, fileID, groupID uuid.UUID) error {
	return r.coll.UpdateOne(ctx, bson.M{"file_id": fileID}, bson.M{"$set": bson.M{"group_id": groupID}})
}

func (r *operationFileRepository) FileIDsByOperation(ctx context.Context, operationID uuid.UUID) ([]uuid.UUID, error) {
	var rows []struct {
		FileID uuid.UUID `bson:"file_id"`
	}
	if err := r.coll.Find(ctx, bson.M{"operation_id": operationID}).Select(bson.M{"file_id": 1}).All(&rows); err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.FileID
	}
	return ids, nil
}

func (r *operationFileRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
