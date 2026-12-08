package minionsync

import (
	"context"
	"sync"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
)

// What a message carries counts once it got across, not as the outbox puts
// it in (docs: contracts/minion-messages/, Mechanics by connection kind): a
// reack asked, a try of an operator's max_tasks or rehello, a cancel sent.
// A message its codec wrote only part of, a push that failed, a call that
// did not go, leaves the rest as it was, to go in the next message.
//
// The outbox registers what to do once an item went (commits.on); whoever
// sends the message runs it for the items that went (commits.went). A
// context carries the registry from the one to the other.

// commits are what the items of one message do once they went, by item.
type commits struct {
	mu sync.Mutex
	on map[*byte][]func(context.Context)
}

type commitsKey struct{}

// withCommits is ctx carrying a registry for the message about to be made.
func withCommits(ctx context.Context) (context.Context, *commits) {
	c := &commits{on: map[*byte][]func(context.Context){}}
	return context.WithValue(ctx, commitsKey{}, c), c
}

// commitOn registers f to run once item went, in ctx's registry; without
// one (a message whose sender keeps no registry), f runs now.
func commitOn(ctx context.Context, item cbor.RawMessage, f func(context.Context)) {
	c, _ := ctx.Value(commitsKey{}).(*commits)
	if c == nil || len(item) == 0 {
		f(ctx)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.on[&item[0]] = append(c.on[&item[0]], f)
}

// went runs what the items that went registered; the rest is dropped.
func (c *commits) went(ctx context.Context, items []cbor.RawMessage) {
	if c == nil {
		return
	}
	c.mu.Lock()
	var run []func(context.Context)
	for _, it := range items {
		if len(it) > 0 {
			run = append(run, c.on[&it[0]]...)
		}
	}
	c.on = map[*byte][]func(context.Context){}
	c.mu.Unlock()
	for _, f := range run {
		f(ctx)
	}
}

// tries count the tries of what core sends a minion until it answers (an
// operator's max_tasks or rehello, a cancel): one a round trip, a message of
// the minion's between them, so pushes that follow each other before it
// answers count once.
type tries struct {
	mu      sync.Mutex
	heard   map[uuid.UUID]time.Time
	counted map[tryKey]time.Time
	swept   time.Time
}

type tryKey struct {
	session uuid.UUID
	what    string
}

// tryForget is how long tries keeps a session it heard nothing of.
const tryForget = time.Hour

func newTries() *tries {
	return &tries{heard: map[uuid.UUID]time.Time{}, counted: map[tryKey]time.Time{}}
}

// heardFrom records a message of the session's minion at now.
func (t *tries) heardFrom(session uuid.UUID, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.heard[session] = now
}

// count reports whether a try of what, going to the session at now, counts:
// the first, or the first since the minion last spoke.
func (t *tries) count(session uuid.UUID, what string, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if now.Sub(t.swept) > tryForget {
		for k, at := range t.counted {
			if now.Sub(at) > tryForget {
				delete(t.counted, k)
			}
		}
		for k, at := range t.heard {
			if now.Sub(at) > tryForget {
				delete(t.heard, k)
			}
		}
		t.swept = now
	}
	k := tryKey{session: session, what: what}
	last, ok := t.counted[k]
	if ok && !t.heard[session].After(last) {
		return false
	}
	t.counted[k] = now
	return true
}
