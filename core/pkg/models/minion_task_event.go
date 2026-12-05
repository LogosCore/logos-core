package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// MinionTaskEvent is one event of an event sequence task (docs:
// contracts/task-results-and-actions.md, event_sequence), kept apart from
// the task's data: a record each, so a monitor's events are read a page at
// a time, filtered and charted, and bounded by their own cap
// (MinionTaskEvents.Kept).
type MinionTaskEvent struct {
	TaskID      uuid.UUID `bson:"task_id"`
	OperationID uuid.UUID `bson:"operation_id"`
	// Seq and N are its place in the sequence: its part's seq, then its
	// place in the part's events.
	Seq uint64 `bson:"seq"`
	N   int    `bson:"n"`
	// Type is its type's key; "" for an event that does not say one.
	Type string `bson:"type"`
	// Time is when it happened, unix milliseconds by the minion's clock;
	// 0 for an event whose time does not read (Problem says so).
	Time int64 `bson:"time"`
	// Received is when core took it, by core's clock.
	Received time.Time `bson:"received"`
	// Cells are its fields' values, a CBOR array as the minion sent them.
	Cells []byte `bson:"cells,omitempty"`
	// Problem says why it does not fit its type; Pending: its type has not
	// come, so it is not checked yet.
	Problem string `bson:"problem,omitempty"`
	Pending bool   `bson:"pending,omitempty"`
	// SearchText is what a search matches: its type's label and its cells
	// as text, a line each.
	SearchText string `bson:"search_text,omitempty"`
}

// MinionTaskEvents is what an event sequence task keeps of its sequence
// beside its events: its title and types, from its parts' data, and its
// counts.
type MinionTaskEvents struct {
	Title string               `bson:"title,omitempty"`
	Types []protocol.EventType `bson:"types,omitempty"`
	// Kept counts the events kept; DroppedByCore those core dropped past
	// its cap, the oldest; DroppedByMinion those its minion said it
	// dropped, unsent (the parts' dropped, added up).
	Kept            int64 `bson:"kept,omitempty"`
	DroppedByCore   int64 `bson:"dropped_by_core,omitempty"`
	DroppedByMinion int64 `bson:"dropped_by_minion,omitempty"`
	// Problem is the first event that did not fit its type, or the first
	// type declared again, and why: the view shows it, and the rest of the
	// sequence as ever.
	Problem string `bson:"problem,omitempty"`
}

// Type is the task's event type of key, nil when it has not come.
func (e *MinionTaskEvents) Type(key string) *protocol.EventType {
	if e == nil {
		return nil
	}
	for i := range e.Types {
		if e.Types[i].Key == key {
			return &e.Types[i]
		}
	}
	return nil
}

// EventTypeLabel is an event type's name: its label, else its key.
func EventTypeLabel(t protocol.EventType) string {
	if t.Label != "" {
		return t.Label
	}
	return t.Key
}
