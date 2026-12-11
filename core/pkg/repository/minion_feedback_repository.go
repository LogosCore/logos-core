package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const minionFeedbackCollection = "minion_feedback"

// IMinionFeedbackRepository keeps minions' feedback (models.MinionFeedback),
// per session.
type IMinionFeedbackRepository interface {
	// Add keeps an entry; false when the session has one of its minion id
	// already (a message sent again), which changes nothing.
	Add(ctx context.Context, f *models.MinionFeedback) (bool, error)
	// Trim keeps a session's newest max entries.
	Trim(ctx context.Context, sessionID uuid.UUID, max int) error
	// List is a session's entries, newest first, a page at a time
	// (FeedbackQuery); next is the cursor of the next page, "" on the last.
	List(ctx context.Context, sessionID uuid.UUID, q FeedbackQuery) ([]models.MinionFeedback, string, error)
	// ForTask is the entries about a task, newest first, at most limit.
	ForTask(ctx context.Context, taskID uuid.UUID, limit int64) ([]models.MinionFeedback, error)
	// Get is an entry by core's id.
	Get(ctx context.Context, feedbackID uuid.UUID) (*models.MinionFeedback, error)
	// SetIgnored marks the session's entries of a kind (models.FeedbackKey:
	// code, else msg) ignored or not: those it changed, as they were
	// before, with their task, level and when they came.
	SetIgnored(ctx context.Context, sessionID uuid.UUID, code, msg string, ignored bool) ([]models.MinionFeedback, error)
	// Unread counts the session's errors, warnings and information that
	// came after readAt (nil: all of them), but those ignored.
	Unread(ctx context.Context, sessionID uuid.UUID, readAt *time.Time) (errors, warnings, infos int, err error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// FeedbackQuery is how a session's feedback is asked for.
type FeedbackQuery struct {
	// Level keeps one level's ("warning", "error", "info"); "" keeps them all.
	Level string
	// Search keeps the entries whose message or code holds it, any case.
	Search string
	After  string
	First  int64
}

type minionFeedbackRepository struct {
	coll database.Collection
}

func NewMinionFeedbackRepository(db database.Database) IMinionFeedbackRepository {
	db.EnsureIndexes(context.Background(), minionFeedbackCollection, []opts.IndexModel{
		{Key: []string{"session_id", "minion_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// A session's page, newest first; and a task's.
		{Key: []string{"session_id", "-received_at", "-feedback_id"}},
		{Key: []string{"task_id", "-received_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"operation_id"}},
		// An entry by core's id (Get: an operator ignores its kind).
		{Key: []string{"feedback_id"}},
	})
	return &minionFeedbackRepository{coll: db.Collection(minionFeedbackCollection)}
}

func (r *minionFeedbackRepository) Add(ctx context.Context, f *models.MinionFeedback) (bool, error) {
	if _, err := r.coll.InsertOne(ctx, f); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *minionFeedbackRepository) Trim(ctx context.Context, sessionID uuid.UUID, max int) error {
	// The oldest one kept: those older go.
	var kept []models.MinionFeedback
	if err := r.coll.Find(ctx, bson.M{"session_id": sessionID}).Sort("-received_at", "-feedback_id").Skip(int64(max - 1)).Limit(1).
		Select(bson.M{"received_at": 1, "feedback_id": 1}).All(&kept); err != nil || len(kept) == 0 {
		return err
	}
	last := kept[0]
	_, err := r.coll.RemoveAll(ctx, bson.M{"session_id": sessionID, "$or": bson.A{
		bson.M{"received_at": bson.M{"$lt": last.ReceivedAt}},
		bson.M{"received_at": last.ReceivedAt, "feedback_id": bson.M{"$lt": last.FeedbackID}},
	}})
	return err
}

// feedbackCursor is where a page ends: its last entry's time and id.
type feedbackCursor struct {
	ReceivedAt time.Time `json:"t"`
	FeedbackID uuid.UUID `json:"id"`
}

func (r *minionFeedbackRepository) List(ctx context.Context, sessionID uuid.UUID, q FeedbackQuery) ([]models.MinionFeedback, string, error) {
	filter := bson.M{"session_id": sessionID}
	if q.Level != "" {
		filter["level"] = q.Level
	}
	var and bson.A
	if s := strings.TrimSpace(q.Search); s != "" {
		re := bson.M{"$regex": regexp.QuoteMeta(s), "$options": "i"}
		and = append(and, bson.M{"$or": bson.A{bson.M{"msg": re}, bson.M{"code": re}}})
	}
	if q.After != "" {
		c, err := decodeFeedbackCursor(q.After)
		if err != nil {
			return nil, "", err
		}
		and = append(and, bson.M{"$or": bson.A{
			bson.M{"received_at": bson.M{"$lt": c.ReceivedAt}},
			bson.M{"received_at": c.ReceivedAt, "feedback_id": bson.M{"$lt": c.FeedbackID}},
		}})
	}
	if len(and) > 0 {
		filter["$and"] = and
	}
	first := q.First
	if first <= 0 || first > 500 {
		first = 200
	}
	var out []models.MinionFeedback
	if err := r.coll.Find(ctx, filter).Sort("-received_at", "-feedback_id").Limit(first + 1).All(&out); err != nil {
		return nil, "", err
	}
	next := ""
	if int64(len(out)) > first {
		out = out[:first]
		last := out[len(out)-1]
		b, err := json.Marshal(feedbackCursor{ReceivedAt: last.ReceivedAt, FeedbackID: last.FeedbackID})
		if err != nil {
			return nil, "", err
		}
		next = base64.RawURLEncoding.EncodeToString(b)
	}
	return out, next, nil
}

func decodeFeedbackCursor(s string) (feedbackCursor, error) {
	var c feedbackCursor
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil || c.FeedbackID == uuid.Nil {
		return c, errors.New("a bad cursor")
	}
	return c, nil
}

func (r *minionFeedbackRepository) ForTask(ctx context.Context, taskID uuid.UUID, limit int64) ([]models.MinionFeedback, error) {
	var out []models.MinionFeedback
	err := r.coll.Find(ctx, bson.M{"task_id": taskID}).Sort("-received_at").Limit(limit).All(&out)
	return out, err
}

func (r *minionFeedbackRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *minionFeedbackRepository) Get(ctx context.Context, feedbackID uuid.UUID) (*models.MinionFeedback, error) {
	var f models.MinionFeedback
	if err := r.coll.Find(ctx, bson.M{"feedback_id": feedbackID}).One(&f); err != nil {
		return nil, err
	}
	return &f, nil
}

// kindFilter is the session's entries of a kind (models.FeedbackKey): of a
// code, or with none and of a message.
func kindFilter(sessionID uuid.UUID, code, msg string) bson.M {
	code, msg = models.FeedbackKey(code, msg)
	if code != "" {
		return bson.M{"session_id": sessionID, "code": code}
	}
	return bson.M{"session_id": sessionID, "code": bson.M{"$in": bson.A{nil, ""}}, "msg": msg}
}

func (r *minionFeedbackRepository) SetIgnored(ctx context.Context, sessionID uuid.UUID, code, msg string, ignored bool) ([]models.MinionFeedback, error) {
	filter := kindFilter(sessionID, code, msg)
	// Those not so yet ("ignored" is left out when false).
	filter["ignored"] = bson.M{"$ne": true}
	set := bson.M{"$set": bson.M{"ignored": true}}
	if !ignored {
		filter["ignored"] = true
		set = bson.M{"$unset": bson.M{"ignored": ""}}
	}
	var changed []models.MinionFeedback
	if err := r.coll.Find(ctx, filter).Select(bson.M{"feedback_id": 1, "task_id": 1, "level": 1, "received_at": 1}).All(&changed); err != nil {
		return nil, err
	}
	if len(changed) == 0 {
		return nil, nil
	}
	ids := make(bson.A, len(changed))
	for i, f := range changed {
		ids[i] = f.FeedbackID
	}
	// The ones read, still as they were: the caller counts what changed
	// from them, so an entry another write changed meanwhile is not
	// counted twice.
	filter["feedback_id"] = bson.M{"$in": ids}
	res, err := r.coll.UpdateAll(ctx, filter, set)
	if err != nil {
		return nil, err
	}
	if res.ModifiedCount != int64(len(changed)) {
		// Some changed under it: those that did here are those still so.
		var still []models.MinionFeedback
		after := bson.M{"feedback_id": bson.M{"$in": ids}, "ignored": bson.M{"$ne": true}}
		if ignored {
			after["ignored"] = true
		}
		if err := r.coll.Find(ctx, after).Select(bson.M{"feedback_id": 1, "task_id": 1, "level": 1, "received_at": 1}).All(&still); err != nil {
			return nil, err
		}
		changed = still
	}
	return changed, nil
}

func (r *minionFeedbackRepository) Unread(ctx context.Context, sessionID uuid.UUID, readAt *time.Time) (int, int, int, error) {
	match := bson.M{"session_id": sessionID, "ignored": bson.M{"$ne": true}}
	if readAt != nil {
		match["received_at"] = bson.M{"$gt": *readAt}
	}
	var rows []struct {
		Level string `bson:"_id"`
		N     int    `bson:"n"`
	}
	if err := r.coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.M{"_id": "$level", "n": bson.M{"$sum": 1}}}},
	}).All(&rows); err != nil {
		return 0, 0, 0, err
	}
	errs, warns, infos := 0, 0, 0
	for _, row := range rows {
		switch row.Level {
		case models.FeedbackError:
			errs += row.N
		case models.FeedbackInfo:
			infos += row.N
		default:
			warns += row.N
		}
	}
	return errs, warns, infos, nil
}
