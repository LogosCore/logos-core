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

// Operation files: the files operators keep in an operation (the Files page;
// models/operation_file.go). The bytes are in the operation files bucket.

const operationFileCollection = "operation_files"

// IOperationFileRepository stores operation files' records.
type IOperationFileRepository interface {
	Insert(ctx context.Context, f *models.OperationFile) error
	// FindByFileID returns one file; IsNotFound on a miss.
	FindByFileID(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	// List returns a page of an operation's files, newest first: limit of
	// them from cursor (nil: the first), in display order either way.
	List(ctx context.Context, operationID uuid.UUID, f OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error)
	Count(ctx context.Context, operationID uuid.UUID, f OperationFileFilter) (int64, error)
	// Rename gives a file another name and returns it renamed; IsNotFound
	// on a miss.
	Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error)
	// Delete removes one file's record; false when there was none.
	Delete(ctx context.Context, fileID uuid.UUID) (bool, error)
	// FileIDsByOperation lists an operation's files' ids: what an
	// operation's delete removes from the bucket.
	FileIDsByOperation(ctx context.Context, operationID uuid.UUID) ([]uuid.UUID, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// OperationFileFilter narrows an operation's files list. Search is the app's
// search (searchPattern) over a file's name, type, SHA-256 and who uploaded
// it.
type OperationFileFilter struct {
	Search string
}

type operationFileRepository struct{ coll database.Collection }

func NewOperationFileRepository(db database.Database) IOperationFileRepository {
	db.EnsureIndexes(context.Background(), operationFileCollection, []opts.IndexModel{
		{Key: []string{"file_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// The list: an operation's, newest first (createAt, then _id).
		{Key: []string{"operation_id", "-createAt", "-_id"}},
	})
	return &operationFileRepository{coll: db.Collection(operationFileCollection)}
}

// operationFileListSort orders the files list: newest first.
var operationFileListSort = pagination.SortKey{Field: "createAt"}

// OperationFileCursor is a file's position in the files list.
func OperationFileCursor(f *models.OperationFile) string {
	return pagination.EncodeCursor(f.CreateAt, f.Id)
}

func operationFileListFilter(operationID uuid.UUID, f OperationFileFilter) bson.M {
	q := bson.M{"operation_id": operationID}
	if f.Search != "" {
		rx := bson.M{"$regex": searchPattern(f.Search), "$options": "i"}
		or := bson.A{}
		for _, field := range []string{"name", "content_type", "sha256", "uploaded_by.name"} {
			or = append(or, bson.M{field: rx})
		}
		q["$or"] = or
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

func (r *operationFileRepository) List(ctx context.Context, operationID uuid.UUID, f OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error) {
	if err := operationFileListSort.ValidateCursor(cursor); err != nil {
		return nil, err
	}
	out := []models.OperationFile{}
	err := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(operationFileListFilter(operationID, f), cursor, forward, operationFileListSort)).
		Sort(pagination.SortFieldsKey(forward, operationFileListSort)...).
		Limit(limit).
		All(&out)
	if !forward {
		slices.Reverse(out)
	}
	return out, err
}

func (r *operationFileRepository) Count(ctx context.Context, operationID uuid.UUID, f OperationFileFilter) (int64, error) {
	return r.coll.Count(ctx, operationFileListFilter(operationID, f))
}

func (r *operationFileRepository) Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error) {
	var f models.OperationFile
	err := r.coll.Find(ctx, bson.M{"file_id": fileID}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"name": name, "updateAt": time.Now().UTC()}},
		ReturnNew: true,
	}, &f)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *operationFileRepository) Delete(ctx context.Context, fileID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"file_id": fileID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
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
