package repository

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
)

// Distribution records: every fetch of a distribution strategy's file core
// decided, granted or refused (models.DistributionRecord), kept with the
// file's group (docs: contracts/file-distribution, What core records).

const distributionRecordCollection = "distribution_records"

// IDistributionRecordRepository stores distribution records.
type IDistributionRecordRepository interface {
	Insert(ctx context.Context, r *models.DistributionRecord) error
	// List returns a page of a group's records, newest first: limit of them
	// from cursor (nil: the first), in display order either way.
	List(ctx context.Context, groupID uuid.UUID, f DistributionRecordFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.DistributionRecord, error)
	Count(ctx context.Context, groupID uuid.UUID, f DistributionRecordFilter) (int64, error)
	// Facets returns the files and channel instances a group's records name,
	// each with how many records, for the page's filters.
	Facets(ctx context.Context, groupID uuid.UUID) (DistributionRecordFacets, error)
	// MoveFile puts a file's records in the group it moved to.
	MoveFile(ctx context.Context, fileID, groupID uuid.UUID) error
	DeleteByGroupID(ctx context.Context, groupID uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// DistributionRecordFilter narrows a group's records. Outcome is one
// outcome, or any when empty; FileIDs and Channels are files and channel
// instances a record must name one of, any when empty; Search is words that
// must each be in a record's search text (models.DistributionSearchText: its
// outcome, file, channel, address and its details as path=value), case
// aside, as the Logs tab's filter matches a line.
type DistributionRecordFilter struct {
	Outcome  models.DistributionOutcome
	FileIDs  []uuid.UUID
	Channels []string
	Search   string
}

// DistributionRecordFacets are the files and channel instances a group's
// records name: the files by their newest record's name (a file renamed or
// deleted since is still there), most records first, then by name.
type DistributionRecordFacets struct {
	Files    []DistributionRecordFileFacet
	Channels []DistributionRecordChannelFacet
}

type DistributionRecordFileFacet struct {
	FileID   uuid.UUID `bson:"_id"`
	FileName string    `bson:"file_name"`
	Records  int64     `bson:"records"`
}

type DistributionRecordChannelFacet struct {
	Channel string `bson:"_id"`
	// The instance's module's name in its newest record.
	ChannelKind string `bson:"channel_kind"`
	Records     int64  `bson:"records"`
}

type distributionRecordRepository struct{ coll database.Collection }

func NewDistributionRecordRepository(db database.Database) IDistributionRecordRepository {
	db.EnsureIndexes(context.Background(), distributionRecordCollection, []opts.IndexModel{
		// A group's records, newest first (createAt, then _id).
		{Key: []string{"group_id", "-createAt", "-_id"}},
		// A file's, which follow it to another group.
		{Key: []string{"file_id"}},
		// An operation's, for its delete.
		{Key: []string{"operation_id"}},
	})
	return &distributionRecordRepository{coll: db.Collection(distributionRecordCollection)}
}

// distributionRecordListSort orders a group's records: newest first.
var distributionRecordListSort = pagination.SortKey{Field: "createAt"}

// DistributionRecordCursor is a record's position in its group's list.
func DistributionRecordCursor(r *models.DistributionRecord) string {
	return pagination.EncodeCursor(r.CreateAt, r.Id)
}

func distributionRecordListFilter(groupID uuid.UUID, f DistributionRecordFilter) bson.M {
	q := bson.M{"group_id": groupID}
	if f.Outcome != "" {
		q["outcome"] = f.Outcome
	}
	if len(f.FileIDs) > 0 {
		q["file_id"] = bson.M{"$in": f.FileIDs}
	}
	if len(f.Channels) > 0 {
		q["channel"] = bson.M{"$in": f.Channels}
	}
	if words := strings.Fields(strings.ToLower(f.Search)); len(words) > 0 {
		and := bson.A{}
		for _, w := range words {
			and = append(and, bson.M{"search_text": bson.M{"$regex": regexp.QuoteMeta(w)}})
		}
		q["$and"] = and
	}
	return q
}

// Insert keeps rec, its search text made from it.
func (r *distributionRecordRepository) Insert(ctx context.Context, rec *models.DistributionRecord) error {
	rec.SearchText = models.DistributionSearchText(rec)
	_, err := r.coll.InsertOne(ctx, rec)
	return err
}

func (r *distributionRecordRepository) List(ctx context.Context, groupID uuid.UUID, f DistributionRecordFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.DistributionRecord, error) {
	if err := distributionRecordListSort.ValidateCursor(cursor); err != nil {
		return nil, err
	}
	out := []models.DistributionRecord{}
	err := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(distributionRecordListFilter(groupID, f), cursor, forward, distributionRecordListSort)).
		Sort(pagination.SortFieldsKey(forward, distributionRecordListSort)...).
		Limit(limit).
		All(&out)
	if !forward {
		slices.Reverse(out)
	}
	return out, err
}

func (r *distributionRecordRepository) Count(ctx context.Context, groupID uuid.UUID, f DistributionRecordFilter) (int64, error) {
	return r.coll.Count(ctx, distributionRecordListFilter(groupID, f))
}

func (r *distributionRecordRepository) Facets(ctx context.Context, groupID uuid.UUID) (DistributionRecordFacets, error) {
	var rows []struct {
		Files    []DistributionRecordFileFacet    `bson:"files"`
		Channels []DistributionRecordChannelFacet `bson:"channels"`
	}
	// Newest first, so $first is each one's newest record (the group's index).
	err := r.coll.Aggregate(ctx, bson.A{
		bson.M{"$match": bson.M{"group_id": groupID}},
		bson.M{"$sort": bson.D{{Key: "createAt", Value: -1}, {Key: "_id", Value: -1}}},
		bson.M{"$facet": bson.M{
			"files": bson.A{
				// A refusal names no file (uuid.Nil): nothing to filter by.
				bson.M{"$match": bson.M{"file_id": bson.M{"$ne": uuid.Nil}}},
				bson.M{"$group": bson.M{"_id": "$file_id", "file_name": bson.M{"$first": "$file_name"}, "records": bson.M{"$sum": 1}}},
				bson.M{"$sort": bson.D{{Key: "records", Value: -1}, {Key: "file_name", Value: 1}, {Key: "_id", Value: 1}}},
			},
			"channels": bson.A{
				bson.M{"$group": bson.M{"_id": "$channel", "channel_kind": bson.M{"$first": "$channel_kind"}, "records": bson.M{"$sum": 1}}},
				bson.M{"$sort": bson.D{{Key: "records", Value: -1}, {Key: "_id", Value: 1}}},
			},
		}},
	}).All(&rows)
	out := DistributionRecordFacets{Files: []DistributionRecordFileFacet{}, Channels: []DistributionRecordChannelFacet{}}
	if err != nil || len(rows) == 0 {
		return out, err
	}
	if rows[0].Files != nil {
		out.Files = rows[0].Files
	}
	if rows[0].Channels != nil {
		out.Channels = rows[0].Channels
	}
	return out, nil
}

func (r *distributionRecordRepository) MoveFile(ctx context.Context, fileID, groupID uuid.UUID) error {
	_, err := r.coll.UpdateAll(ctx, bson.M{"file_id": fileID}, bson.M{"$set": bson.M{"group_id": groupID}})
	return err
}

func (r *distributionRecordRepository) DeleteByGroupID(ctx context.Context, groupID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"group_id": groupID})
	return err
}

func (r *distributionRecordRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
