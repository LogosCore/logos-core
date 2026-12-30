package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const minionTaskEventCollection = "minion_task_events"

// MinionTaskEventFilter narrows a task's events: their own time From and
// To (unix ms, both ends in), and a Search over their type's label and
// cells (search_text, in the query language of
// every list's search: searchPattern).
type MinionTaskEventFilter struct {
	From   *int64
	To     *int64
	Search string
}

// MinionTaskEventCursor is an event's place in its sequence: a page goes
// on past it.
type MinionTaskEventCursor struct {
	Seq uint64
	N   int
}

// IMinionTaskEventRepository keeps event sequence tasks' events
// (models.MinionTaskEvent), and what their tasks keep of their sequence
// beside them (models.MinionTask.Events).
type IMinionTaskEventRepository interface {
	// AddTypes adds an event sequence part's types to its task's, each whose
	// key the task does not have yet; again are the keys it had (the first
	// stands). It sets the title when title is not nil, adds dropped to the
	// minion's drops, and returns what the task keeps then.
	AddTypes(ctx context.Context, taskID uuid.UUID, title *string, types []protocol.EventType, dropped int64) (
		again []string, events *models.MinionTaskEvents, err error)
	// Insert keeps events, skipping those it has (the same task, seq and
	// n): how many it kept.
	Insert(ctx context.Context, events []models.MinionTaskEvent) (int, error)
	// Pending are the task's events waiting for a type among keys.
	Pending(ctx context.Context, taskID uuid.UUID, keys []string) ([]models.MinionTaskEvent, error)
	// Checked marks a pending event checked: its problem (none: it fits)
	// and its search text.
	Checked(ctx context.Context, taskID uuid.UUID, seq uint64, n int, problem, searchText string) error
	// Counted adds kept to the task's events kept, and sets its problem
	// when it has none yet.
	Counted(ctx context.Context, taskID uuid.UUID, kept int64, problem string) error
	// Trim drops the task's oldest events (by their place) past max, and
	// counts them as dropped by core: how many it dropped.
	Trim(ctx context.Context, taskID uuid.UUID, max int64) (int64, error)
	// List is a page of the task's events f keeps, by their place, the
	// latest first (or the oldest), after the cursor: at most limit.
	List(ctx context.Context, taskID uuid.UUID, f MinionTaskEventFilter, oldestFirst bool, after *MinionTaskEventCursor,
		limit int) ([]models.MinionTaskEvent, error)
	// Count counts the task's events f keeps.
	Count(ctx context.Context, taskID uuid.UUID, f MinionTaskEventFilter) (int64, error)
	// DeleteByTaskID deletes a task's event rows when its result is purged.
	DeleteByTaskID(ctx context.Context, taskID uuid.UUID) (int64, error)
	// DeleteByOperationID deletes an operation's events, with its tasks.
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type minionTaskEventRepository struct {
	events database.Collection
	tasks  database.Collection
}

// NewMinionTaskEventRepository keeps events in minion_task_events, and
// their tasks' sequence (title, types, counts) on minion_tasks.
func NewMinionTaskEventRepository(db database.Database) IMinionTaskEventRepository {
	db.EnsureIndexes(context.Background(), minionTaskEventCollection, []opts.IndexModel{
		// One an event; the sequence's order, both ways.
		{Key: []string{"task_id", "seq", "n"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// By their own time, in a range.
		{Key: []string{"task_id", "time"}},
		{Key: []string{"task_id", "pending", "type"}, IndexOptions: new(options.IndexOptions).SetName("task_id_1_pending_1_type_1_pending").
			SetPartialFilterExpression(bson.M{"pending": true})},
		{Key: []string{"operation_id"}},
	})
	return &minionTaskEventRepository{events: db.Collection(minionTaskEventCollection), tasks: db.Collection(minionTaskCollection)}
}

func (r *minionTaskEventRepository) AddTypes(ctx context.Context, taskID uuid.UUID, title *string, types []protocol.EventType,
	dropped int64) ([]string, *models.MinionTaskEvents, error) {
	var again []string
	for _, t := range types {
		err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "events.types.key": bson.M{"$ne": t.Key}},
			bson.M{"$push": bson.M{"events.types": t}})
		switch {
		case IsNotFound(err):
			again = append(again, t.Key)
		case err != nil:
			return nil, nil, err
		}
	}
	update := bson.M{}
	if title != nil && *title != "" {
		update["$set"] = bson.M{"events.title": *title}
	}
	if dropped > 0 {
		update["$inc"] = bson.M{"events.dropped_by_minion": dropped}
	}
	var t models.MinionTask
	q := r.tasks.Find(ctx, bson.M{"task_id": taskID})
	var err error
	if len(update) > 0 {
		err = q.Apply(qmgo.Change{Update: update, ReturnNew: true}, &t)
	} else {
		err = q.Select(bson.M{"events": 1}).One(&t)
	}
	if err != nil {
		return nil, nil, err
	}
	if t.Events == nil {
		t.Events = &models.MinionTaskEvents{}
	}
	return again, t.Events, nil
}

func (r *minionTaskEventRepository) Insert(ctx context.Context, events []models.MinionTaskEvent) (int, error) {
	if len(events) == 0 {
		return 0, nil
	}
	docs := make([]any, len(events))
	for i := range events {
		docs[i] = events[i]
	}
	if _, err := r.events.InsertMany(ctx, docs); err == nil {
		return len(docs), nil
	} else if !mongo.IsDuplicateKeyError(err) {
		return 0, err
	}
	// Some were kept before (an insert that failed part way): one by one,
	// past those.
	kept := 0
	for _, d := range docs {
		_, err := r.events.InsertOne(ctx, d)
		switch {
		case err == nil:
			kept++
		case !mongo.IsDuplicateKeyError(err):
			return kept, err
		}
	}
	return kept, nil
}

func (r *minionTaskEventRepository) Pending(ctx context.Context, taskID uuid.UUID, keys []string) ([]models.MinionTaskEvent, error) {
	var out []models.MinionTaskEvent
	err := r.events.Find(ctx, bson.M{"task_id": taskID, "pending": true, "type": bson.M{"$in": keys}}).All(&out)
	return out, err
}

func (r *minionTaskEventRepository) Checked(ctx context.Context, taskID uuid.UUID, seq uint64, n int, problem, searchText string) error {
	set := bson.M{"search_text": searchText}
	if problem != "" {
		set["problem"] = problem
	}
	return r.events.UpdateOne(ctx, bson.M{"task_id": taskID, "seq": seq, "n": n},
		bson.M{"$set": set, "$unset": bson.M{"pending": ""}})
}

func (r *minionTaskEventRepository) Counted(ctx context.Context, taskID uuid.UUID, kept int64, problem string) error {
	if kept != 0 {
		if err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID}, bson.M{"$inc": bson.M{"events.kept": kept}}); err != nil {
			return err
		}
	}
	if problem == "" {
		return nil
	}
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "events.problem": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"events.problem": problem}})
	if IsNotFound(err) {
		return nil
	}
	return err
}

func (r *minionTaskEventRepository) Trim(ctx context.Context, taskID uuid.UUID, max int64) (int64, error) {
	var t models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).Select(bson.M{"events": 1}).One(&t); err != nil {
		return 0, err
	}
	if t.Events == nil || t.Events.Kept <= max {
		return 0, nil
	}
	// The last of the oldest to drop: the rest stay.
	var last models.MinionTaskEvent
	err := r.events.Find(ctx, bson.M{"task_id": taskID}).Sort("seq", "n").Skip(t.Events.Kept - max - 1).Limit(1).
		Select(bson.M{"seq": 1, "n": 1}).One(&last)
	if IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	res, err := r.events.RemoveAll(ctx, bson.M{"task_id": taskID, "$or": bson.A{
		bson.M{"seq": bson.M{"$lt": last.Seq}},
		bson.M{"seq": last.Seq, "n": bson.M{"$lte": last.N}},
	}})
	if err != nil {
		return 0, err
	}
	n := res.DeletedCount
	if n > 0 {
		err = r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID}, bson.M{"$inc": bson.M{"events.kept": -n, "events.dropped_by_core": n}})
	}
	return n, err
}

// eventFilter is the query f makes of a task's events.
func eventFilter(taskID uuid.UUID, f MinionTaskEventFilter) bson.M {
	q := bson.M{"task_id": taskID}
	if f.From != nil || f.To != nil {
		at := bson.M{}
		if f.From != nil {
			at["$gte"] = *f.From
		}
		if f.To != nil {
			at["$lte"] = *f.To
		}
		q["time"] = at
	}
	if f.Search != "" {
		q["search_text"] = bson.M{"$regex": searchPattern(f.Search), "$options": "i"}
	}
	return q
}

func (r *minionTaskEventRepository) List(ctx context.Context, taskID uuid.UUID, f MinionTaskEventFilter, oldestFirst bool,
	after *MinionTaskEventCursor, limit int) ([]models.MinionTaskEvent, error) {
	q := eventFilter(taskID, f)
	sort := []string{"-seq", "-n"}
	past := "$lt"
	if oldestFirst {
		sort, past = []string{"seq", "n"}, "$gt"
	}
	if after != nil {
		q["$or"] = bson.A{bson.M{"seq": bson.M{past: after.Seq}}, bson.M{"seq": after.Seq, "n": bson.M{past: after.N}}}
	}
	out := []models.MinionTaskEvent{}
	err := r.events.Find(ctx, q).Sort(sort...).Limit(int64(limit)).All(&out)
	return out, err
}

func (r *minionTaskEventRepository) Count(ctx context.Context, taskID uuid.UUID, f MinionTaskEventFilter) (int64, error) {
	return r.events.Find(ctx, eventFilter(taskID, f)).Count()
}

func (r *minionTaskEventRepository) DeleteByTaskID(ctx context.Context, taskID uuid.UUID) (int64, error) {
	res, err := r.events.RemoveAll(ctx, bson.M{"task_id": taskID})
	if err != nil || res == nil {
		return 0, err
	}
	return res.DeletedCount, nil
}

func (r *minionTaskEventRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.events.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
