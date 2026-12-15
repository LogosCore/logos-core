package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	minionSessionSpanCollection = "minion_session_spans"
	coreRuntimeWindowCollection = "core_runtime_windows"
	coreRuntimeHeartbeatDocID   = "heartbeat"
)

// SpanTaskCloseMeta holds the final fields written when a tunnel or delegation
// span closes.
type SpanTaskCloseMeta struct {
	Reason  string
	Streams *uint64
	Up      *int64
	Down    *int64
}

// IMinionSessionSpanRepository persists per-session timeline spans and core
// runtime offline windows.
type IMinionSessionSpanRepository interface {
	Insert(ctx context.Context, spans ...*models.MinionSessionSpan) error
	FindOverlapping(ctx context.Context, sessionID uuid.UUID, from, to time.Time) ([]models.MinionSessionSpan, error)
	FindOpenBySession(ctx context.Context, sessionID uuid.UUID, lane string) ([]models.MinionSessionSpan, error)
	FindOpenByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionSessionSpan, error)
	FindOpenStandingBySessions(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID][]models.MinionSessionSpan, error)
	HasAnyForSession(ctx context.Context, sessionID uuid.UUID) (bool, error)
	CloseOpen(ctx context.Context, sessionID uuid.UUID, lane string, kinds []string, endedAt time.Time) (int64, error)
	CloseByTaskID(ctx context.Context, taskID uuid.UUID, endedAt time.Time, meta SpanTaskCloseMeta) error
	CloseViaByDelegateTaskID(ctx context.Context, taskID uuid.UUID, endedAt time.Time) error
	AddDownstreamPeer(ctx context.Context, taskID uuid.UUID, peer models.MinionSessionSpanPeer) error
	UpdateBoundByTaskID(ctx context.Context, taskID uuid.UUID, bound string) error
	CloseAllBySession(ctx context.Context, sessionID uuid.UUID, endedAt time.Time) error
	CloseAllByOperationID(ctx context.Context, operationID uuid.UUID, endedAt time.Time) error
	CloseAllOpenConnected(ctx context.Context, endedAt time.Time) error
	TouchHeartbeat(ctx context.Context, now time.Time, gapThreshold time.Duration) (*models.CoreRuntimeWindow, error)
	FindOfflineWindows(ctx context.Context, from, to time.Time) ([]models.CoreRuntimeWindow, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type minionSessionSpanRepository struct {
	spans   database.Collection
	runtime database.Collection
}

// NewMinionSessionSpanRepository creates the span and core runtime repositories
// and ensures their MongoDB indexes.
func NewMinionSessionSpanRepository(db database.Database) IMinionSessionSpanRepository {
	db.EnsureIndexes(context.Background(), minionSessionSpanCollection, []opts.IndexModel{
		{Key: []string{"session_id", "started_at"}},
		{Key: []string{"session_id", "lane", "ended_at"}},
		{Key: []string{"task_id"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"operation_id"}},
	})
	db.EnsureIndexes(context.Background(), coreRuntimeWindowCollection, []opts.IndexModel{
		{Key: []string{"started_at", "ended_at"}},
	})
	return &minionSessionSpanRepository{
		spans:   db.Collection(minionSessionSpanCollection),
		runtime: db.Collection(coreRuntimeWindowCollection),
	}
}

func (r *minionSessionSpanRepository) Insert(ctx context.Context, spans ...*models.MinionSessionSpan) error {
	if len(spans) == 0 {
		return nil
	}
	docs := make([]any, len(spans))
	for i, s := range spans {
		docs[i] = s
	}
	_, err := r.spans.InsertMany(ctx, docs)
	return err
}

func (r *minionSessionSpanRepository) FindOverlapping(ctx context.Context, sessionID uuid.UUID, from, to time.Time) ([]models.MinionSessionSpan, error) {
	filter := bson.M{
		"session_id": sessionID,
		"started_at": bson.M{"$lte": to},
		"$or": bson.A{
			bson.M{"point": true, "started_at": bson.M{"$gte": from}},
			bson.M{"point": bson.M{"$ne": true}, "ended_at": nil},
			bson.M{"point": bson.M{"$ne": true}, "ended_at": bson.M{"$gte": from}},
		},
	}
	var out []models.MinionSessionSpan
	if err := r.spans.Find(ctx, filter).Sort("started_at").All(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *minionSessionSpanRepository) FindOpenBySession(ctx context.Context, sessionID uuid.UUID, lane string) ([]models.MinionSessionSpan, error) {
	filter := bson.M{
		"session_id": sessionID,
		"point":      bson.M{"$ne": true},
		"ended_at":   nil,
	}
	if lane != "" {
		filter["lane"] = lane
	}
	var out []models.MinionSessionSpan
	if err := r.spans.Find(ctx, filter).Sort("started_at").All(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *minionSessionSpanRepository) FindOpenByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionSessionSpan, error) {
	var out models.MinionSessionSpan
	err := r.spans.Find(ctx, bson.M{
		"task_id":  taskID,
		"point":    bson.M{"$ne": true},
		"ended_at": nil,
	}).One(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *minionSessionSpanRepository) FindOpenStandingBySessions(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID][]models.MinionSessionSpan, error) {
	out := make(map[uuid.UUID][]models.MinionSessionSpan, len(sessionIDs))
	if len(sessionIDs) == 0 {
		return out, nil
	}
	var rows []models.MinionSessionSpan
	err := r.spans.Find(ctx, bson.M{
		"session_id": bson.M{"$in": sessionIDs},
		"lane":       models.SpanLaneStanding,
		"point":      bson.M{"$ne": true},
		"ended_at":   nil,
	}).All(&rows)
	if err != nil {
		return nil, err
	}
	for _, s := range rows {
		out[s.SessionID] = append(out[s.SessionID], s)
	}
	return out, nil
}

func (r *minionSessionSpanRepository) HasAnyForSession(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	var row models.MinionSessionSpan
	err := r.spans.Find(ctx, bson.M{"session_id": sessionID}).Select(bson.M{"_id": 1}).One(&row)
	if err != nil {
		if IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *minionSessionSpanRepository) CloseOpen(ctx context.Context, sessionID uuid.UUID, lane string, kinds []string, endedAt time.Time) (int64, error) {
	filter := bson.M{
		"session_id": sessionID,
		"point":      bson.M{"$ne": true},
		"ended_at":   nil,
	}
	if lane != "" {
		filter["lane"] = lane
	}
	if len(kinds) > 0 {
		filter["kind"] = bson.M{"$in": kinds}
	}
	res, err := r.spans.UpdateAll(ctx, filter, bson.M{"$set": bson.M{"ended_at": endedAt}})
	if err != nil {
		return 0, err
	}
	if res == nil {
		return 0, nil
	}
	return res.ModifiedCount, nil
}

func (r *minionSessionSpanRepository) CloseByTaskID(ctx context.Context, taskID uuid.UUID, endedAt time.Time, meta SpanTaskCloseMeta) error {
	set := bson.M{"ended_at": endedAt}
	if meta.Reason != "" {
		set["meta.reason"] = meta.Reason
	}
	if meta.Streams != nil {
		set["meta.streams"] = *meta.Streams
	}
	if meta.Up != nil {
		set["meta.up"] = *meta.Up
	}
	if meta.Down != nil {
		set["meta.down"] = *meta.Down
	}
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"task_id":  taskID,
		"point":    bson.M{"$ne": true},
		"ended_at": nil,
	}, bson.M{"$set": set})
	return err
}

func (r *minionSessionSpanRepository) CloseViaByDelegateTaskID(ctx context.Context, taskID uuid.UUID, endedAt time.Time) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"lane":             models.SpanLaneRoute,
		"kind":             models.SpanKindVia,
		"point":            bson.M{"$ne": true},
		"ended_at":         nil,
		"meta.via.task_id": taskID,
	}, bson.M{"$set": bson.M{"ended_at": endedAt}})
	return err
}

func (r *minionSessionSpanRepository) AddDownstreamPeer(ctx context.Context, taskID uuid.UUID, peer models.MinionSessionSpanPeer) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"task_id":  taskID,
		"lane":     models.SpanLaneDelegation,
		"point":    bson.M{"$ne": true},
		"ended_at": nil,
	}, bson.M{"$addToSet": bson.M{"meta.downstream": peer}})
	return err
}

func (r *minionSessionSpanRepository) UpdateBoundByTaskID(ctx context.Context, taskID uuid.UUID, bound string) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"task_id":  taskID,
		"lane":     models.SpanLaneTunnel,
		"point":    bson.M{"$ne": true},
		"ended_at": nil,
	}, bson.M{"$set": bson.M{"meta.bound": bound}})
	return err
}

func (r *minionSessionSpanRepository) CloseAllBySession(ctx context.Context, sessionID uuid.UUID, endedAt time.Time) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"session_id": sessionID,
		"point":      bson.M{"$ne": true},
		"ended_at":   nil,
	}, bson.M{"$set": bson.M{"ended_at": endedAt}})
	return err
}

func (r *minionSessionSpanRepository) CloseAllByOperationID(ctx context.Context, operationID uuid.UUID, endedAt time.Time) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"operation_id": operationID,
		"point":        bson.M{"$ne": true},
		"ended_at":     nil,
	}, bson.M{"$set": bson.M{"ended_at": endedAt}})
	return err
}

func (r *minionSessionSpanRepository) CloseAllOpenConnected(ctx context.Context, endedAt time.Time) error {
	_, err := r.spans.UpdateAll(ctx, bson.M{
		"lane":     models.SpanLaneStanding,
		"kind":     models.SpanKindConnected,
		"point":    bson.M{"$ne": true},
		"ended_at": nil,
	}, bson.M{"$set": bson.M{"ended_at": endedAt}})
	return err
}

type coreHeartbeatDoc struct {
	ID          string    `bson:"_id"`
	HeartbeatAt time.Time `bson:"heartbeat_at"`
}

func (r *minionSessionSpanRepository) TouchHeartbeat(ctx context.Context, now time.Time, gapThreshold time.Duration) (*models.CoreRuntimeWindow, error) {
	raw, err := r.runtime.RawCollection()
	if err != nil {
		return nil, err
	}
	var prev coreHeartbeatDoc
	err = raw.FindOneAndUpdate(
		ctx,
		bson.M{"_id": coreRuntimeHeartbeatDocID},
		bson.M{"$set": bson.M{"heartbeat_at": now}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.Before),
	).Decode(&prev)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	if !prev.HeartbeatAt.IsZero() && now.Sub(prev.HeartbeatAt) > gapThreshold {
		w := &models.CoreRuntimeWindow{
			WindowID:  uuid.New(),
			StartedAt: prev.HeartbeatAt,
			EndedAt:   now,
		}
		if _, insErr := r.runtime.InsertOne(ctx, w); insErr != nil {
			return nil, insErr
		}
		return w, nil
	}
	return nil, nil
}

func (r *minionSessionSpanRepository) FindOfflineWindows(ctx context.Context, from, to time.Time) ([]models.CoreRuntimeWindow, error) {
	var out []models.CoreRuntimeWindow
	err := r.runtime.Find(ctx, bson.M{
		"_id":        bson.M{"$ne": coreRuntimeHeartbeatDocID},
		"started_at": bson.M{"$lte": to},
		"ended_at":   bson.M{"$gte": from},
	}).Sort("started_at").All(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *minionSessionSpanRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.spans.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
