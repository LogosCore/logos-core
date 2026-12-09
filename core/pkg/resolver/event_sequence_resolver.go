package resolver

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/tabledata"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-core/core/pkg/taskevents"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// An event sequence task's events as its view reads them (docs:
// contracts/task-results-and-actions.md, event_sequence): kept apart from
// its data (pkg/taskevents), paged and filtered by core.

const (
	defaultEventPage = 50
	maxEventPage     = 2000
)

// WithTaskEvents gives the task resolver the event sequence tasks' events.
func WithTaskEvents(r IMinionTaskResolver, events repository.IMinionTaskEventRepository) IMinionTaskResolver {
	if tr, ok := r.(*minionTaskResolver); ok {
		tr.taskEvents = events
	}
	return r
}

// eventTask is an event sequence task, for a viewer of its session's
// operation.
func (r *minionTaskResolver) eventTask(ctx context.Context, taskID string) (*models.MinionTask, error) {
	tid, err := uuid.Parse(taskID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return nil, err
	}
	if _, err := r.session(ctx, t.SessionID.String(), models.OperationRoleViewer); err != nil {
		return nil, err
	}
	if t.Result != protocol.ResultEventSequence {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's result is not an event sequence")
	}
	if r.taskEvents == nil {
		return nil, fmt.Errorf("no events repository")
	}
	return t, nil
}

// MinionTaskEventSequence is an event sequence task's title, types, counts
// and problem.
func (r *minionTaskResolver) MinionTaskEventSequence(ctx context.Context, taskID string) (*model.MinionTaskEventSequence, error) {
	t, err := r.eventTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	ev := t.Events
	if ev == nil {
		ev = &models.MinionTaskEvents{}
	}
	out := &model.MinionTaskEventSequence{Types: []*model.MinionTaskEventType{}, Total: int(ev.Kept),
		DroppedByCore: int(ev.DroppedByCore), DroppedByMinion: int(ev.DroppedByMinion), Whole: t.MissingParts() == 0,
		Title: strPtr(ev.Title), Problem: strPtr(ev.Problem)}
	for _, et := range ev.Types {
		out.Types = append(out.Types, &model.MinionTaskEventType{Key: et.Key, Label: models.EventTypeLabel(et),
			Fields: columnsOf(et.Fields)})
	}
	return out, nil
}

// columnsOf are fields as the view's columns.
func columnsOf(fields []protocol.TableColumn) []*model.MinionTableColumn {
	out := make([]*model.MinionTableColumn, len(fields))
	for i, c := range fields {
		out[i] = &model.MinionTableColumn{Key: c.Key, Label: tabledata.Label(c), Type: string(c.Type), Unit: strPtr(c.Unit)}
	}
	return out
}

// eventFilter is the filter a query's arguments make.
func eventFilter(from, to *int, search *string) repository.MinionTaskEventFilter {
	var f repository.MinionTaskEventFilter
	if from != nil {
		v := int64(*from)
		f.From = &v
	}
	if to != nil {
		v := int64(*to)
		f.To = &v
	}
	if search != nil {
		f.Search = strings.TrimSpace(*search)
	}
	return f
}

// MinionTaskEvents is a page of an event sequence task's events.
func (r *minionTaskResolver) MinionTaskEvents(ctx context.Context, taskID string, from, to *int, search *string,
	oldestFirst *bool, first *int, after *string) (*model.MinionTaskEventConnection, error) {
	t, err := r.eventTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	limit := defaultEventPage
	if first != nil {
		if *first <= 0 {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "'first' must be positive")
		}
		limit = min(*first, maxEventPage)
	}
	var cursor *repository.MinionTaskEventCursor
	if after != nil && *after != "" {
		c, ok := readEventCursor(*after)
		if !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid cursor")
		}
		cursor = &c
	}
	f := eventFilter(from, to, search)
	asc := oldestFirst != nil && *oldestFirst
	page, err := r.taskEvents.List(ctx, t.TaskID, f, asc, cursor, limit+1)
	if err != nil {
		return nil, err
	}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.taskEvents.Count(ctx, t.TaskID, f) })
	if err != nil {
		return nil, err
	}
	more := len(page) > limit
	if more {
		page = page[:limit]
	}
	out := &model.MinionTaskEventConnection{Edges: make([]*model.MinionTaskEventEdge, len(page)), TotalCount: int(total),
		PageInfo: &pagination.PageInfo{HasNextPage: more, HasPreviousPage: cursor != nil}}
	ended := t.Finished()
	for i, ev := range page {
		out.Edges[i] = &model.MinionTaskEventEdge{Node: eventNode(t.Events, ev, ended), Cursor: eventCursor(ev)}
	}
	if n := len(out.Edges); n > 0 {
		out.PageInfo.StartCursor, out.PageInfo.EndCursor = &out.Edges[0].Cursor, &out.Edges[n-1].Cursor
	}
	return out, nil
}

// eventNode is an event as the view shows it: its cells as JSON, as many as
// its type's fields (as they came for one that does not fit, or whose type
// has not come).
func eventNode(types *models.MinionTaskEvents, ev models.MinionTaskEvent, ended bool) *model.MinionTaskEvent {
	fields := 0
	if t := types.Type(ev.Type); t != nil && ev.Problem == "" && !ev.Pending {
		fields = len(t.Fields)
	}
	cells := taskevents.Cells(ev, fields)
	values := make([]any, len(cells))
	for i, c := range cells {
		values[i] = taskdata.Value(c)
	}
	return &model.MinionTaskEvent{Seq: int(ev.Seq), Index: ev.N, Time: int(ev.Time), Received: ev.Received.UTC().Format(time.RFC3339Nano),
		Type: ev.Type, Cells: values, Problem: strPtr(taskevents.Problem(ev, ended))}
}

// eventCursor is an event's place, as a page's cursor: "seq:n".
func eventCursor(ev models.MinionTaskEvent) string {
	return strconv.FormatUint(ev.Seq, 10) + ":" + strconv.Itoa(ev.N)
}

func readEventCursor(s string) (repository.MinionTaskEventCursor, bool) {
	seq, n, ok := strings.Cut(s, ":")
	if !ok {
		return repository.MinionTaskEventCursor{}, false
	}
	a, err1 := strconv.ParseUint(seq, 10, 64)
	b, err2 := strconv.Atoi(n)
	if err1 != nil || err2 != nil || b < 0 {
		return repository.MinionTaskEventCursor{}, false
	}
	return repository.MinionTaskEventCursor{Seq: a, N: b}, true
}
