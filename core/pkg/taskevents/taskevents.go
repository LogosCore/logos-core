// Package taskevents is what core does with an event sequence task's
// events (docs: contracts/task-results-and-actions.md, event_sequence):
// takes them from each part as it comes, apart from the task's data, checks
// each against its type (one that does not fit is kept and marked), holds
// one whose type has not come, and bounds them to a cap a task.
package taskevents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/tabledata"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// DefaultMax is how many events a task keeps by default: past it, the
// oldest are dropped.
const DefaultMax = 1_000_000

// Split is an event sequence part's data without its events, as the part
// keeps it: its title, types, dropped and x (nil when it has none of them).
// Data that does not fit the shape is kept whole, events and all: the check
// flags the task, its data shown raw, and nothing is taken from it.
func Split(seq uint64, data []byte) []byte {
	var m map[string]cbor.RawMessage
	if len(data) == 0 || readPart(seq, data) == nil || protocol.UnmarshalCBOR(data, &m) != nil {
		return data
	}
	if _, ok := m["events"]; !ok {
		return data
	}
	delete(m, "events")
	if len(m) == 0 {
		return nil
	}
	head, err := protocol.MarshalCBOR(m)
	if err != nil {
		return data
	}
	return head
}

// Service takes and reads event sequence tasks' events.
type Service struct {
	repo repository.IMinionTaskEventRepository
	max  int64
}

// New takes events into repo, max a task (DefaultMax when 0 or less).
func New(repo repository.IMinionTaskEventRepository, max int64) *Service {
	if max <= 0 {
		max = DefaultMax
	}
	return &Service{repo: repo, max: max}
}

// Take keeps an event sequence part's events, from its data as it came
// (named, events and all), taken by core at: its types first (each key once
// a task; one again is the task's problem, the first stands), its events a
// record each, checked against their types, and those that waited for a
// type it brought checked now. Past the cap, the oldest are dropped. Data
// that does not fit the shape keeps nothing: the part's check flags it.
func (s *Service) Take(ctx context.Context, task *models.MinionTask, seq uint64, data []byte, at time.Time) error {
	if len(data) == 0 {
		return nil
	}
	part := readPart(seq, data)
	if part == nil {
		return nil
	}
	var title *string
	if seq == 0 {
		title = &part.Title
	}
	again, types, err := s.repo.AddTypes(ctx, task.TaskID, title, part.Types, int64(min(part.Dropped, 1<<62)))
	if err != nil {
		return fmt.Errorf("event types: %w", err)
	}
	problem := ""
	if len(again) > 0 {
		problem = fmt.Sprintf("part %d: type %q came again: the first stands", seq, again[0])
	}
	events := make([]models.MinionTaskEvent, len(part.Events))
	for i, e := range part.Events {
		ev := Event(types, e)
		ev.TaskID, ev.OperationID, ev.Seq, ev.N, ev.Received = task.TaskID, task.OperationID, seq, i, at
		if ev.Problem != "" && problem == "" {
			problem = fmt.Sprintf("part %d, event %d: %s", seq, i, ev.Problem)
		}
		events[i] = ev
	}
	kept, err := s.repo.Insert(ctx, events)
	if err != nil {
		return fmt.Errorf("events: %w", err)
	}
	// Events that waited for a type this part brought.
	if fresh := freshKeys(part.Types, again); len(fresh) > 0 {
		pending, err := s.repo.Pending(ctx, task.TaskID, fresh)
		if err != nil {
			return fmt.Errorf("pending events: %w", err)
		}
		for _, p := range pending {
			var cells []any
			if len(p.Cells) > 0 {
				_ = protocol.UnmarshalCBOR(p.Cells, &cells)
			}
			t := types.Type(p.Type)
			why, text := check(*t, cells)
			if why != "" && problem == "" {
				problem = fmt.Sprintf("part %d, event %d: %s", p.Seq, p.N, why)
			}
			if err := s.repo.Checked(ctx, task.TaskID, p.Seq, p.N, why, text); err != nil {
				return fmt.Errorf("pending event: %w", err)
			}
		}
	}
	if err := s.repo.Counted(ctx, task.TaskID, int64(kept), problem); err != nil {
		return fmt.Errorf("count events: %w", err)
	}
	if _, err := s.repo.Trim(ctx, task.TaskID, s.max); err != nil {
		return fmt.Errorf("trim events: %w", err)
	}
	return nil
}

// readPart is an event sequence part's data, nil when it does not fit the
// shape: the part's own check flags the task, and none of it is taken.
func readPart(seq uint64, data []byte) *protocol.EventSequence {
	part, err := protocol.ReadEventSequence(seq, data)
	if err != nil {
		return nil
	}
	return part
}

// freshKeys are the keys of types not among again: those the part added.
func freshKeys(types []protocol.EventType, again []string) []string {
	var out []string
	for _, t := range types {
		dup := false
		for _, a := range again {
			dup = dup || a == t.Key
		}
		if !dup {
			out = append(out, t.Key)
		}
	}
	return out
}

// Event is an event as core keeps it, read and checked against the task's
// types: its time, type and cells; marked with its problem when it does not
// fit, pending when its type has not come.
func Event(types *models.MinionTaskEvents, e []any) models.MinionTaskEvent {
	ms, typ, cells, err := protocol.ReadEvent(e)
	ev := models.MinionTaskEvent{Type: typ, Time: ms}
	if len(cells) > 0 {
		if raw, merr := protocol.MarshalCBOR(cells); merr == nil {
			ev.Cells = raw
		}
	}
	t := types.Type(typ)
	switch {
	case err != nil:
		ev.Problem = err.Error()
		if t != nil {
			ev.SearchText = searchText(*t, cells)
		}
	case t == nil:
		ev.Pending = true
	default:
		ev.Problem, ev.SearchText = check(*t, cells)
	}
	return ev
}

// check checks an event's cells against its type: why they do not fit
// ("" when they do), and its search text.
func check(t protocol.EventType, cells []any) (string, string) {
	why := ""
	if err := t.CheckCells(cells); err != nil {
		why = err.Error()
	}
	return why, searchText(t, cells)
}

// searchText is what a search matches of an event: its type's label, then
// each cell as text (tabledata.Text: a datetime as RFC 3339), a line each.
func searchText(t protocol.EventType, cells []any) string {
	lines := []string{models.EventTypeLabel(t)}
	for i, c := range cells {
		typ := protocol.FieldString
		if i < len(t.Fields) {
			typ = t.Fields[i].Type
		}
		if s := tabledata.Text(typ, c); s != "" {
			lines = append(lines, s)
		}
	}
	return strings.Join(lines, "\n")
}

// Cells are an event's cells as kept, as many as its type's fields (a cell
// it left out empty); nil when they do not read.
func Cells(ev models.MinionTaskEvent, fields int) []any {
	var cells []any
	if len(ev.Cells) > 0 && protocol.UnmarshalCBOR(ev.Cells, &cells) != nil {
		return nil
	}
	if len(cells) < fields {
		cells = append(cells, make([]any, fields-len(cells))...)
	}
	return cells
}

// Problem is an event's problem as the view shows it: its own, or, for one
// still pending, that its type has not come (yet, or ever: the task ended).
func Problem(ev models.MinionTaskEvent, ended bool) string {
	switch {
	case !ev.Pending:
		return ev.Problem
	case ended:
		return fmt.Sprintf("its type %q never came", ev.Type)
	}
	return fmt.Sprintf("waiting for its type %q", ev.Type)
}
