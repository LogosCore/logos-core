package minionsync

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// buildConns are n reverse-call connections of one channel.
func buildConns(n int) []protocol.BuildConnection {
	var out []protocol.BuildConnection
	for i := range n {
		out = append(out, protocol.BuildConnection{Endpoint: protocol.ChannelEndpointExport{Name: "c" + string(rune('1'+i)),
			Kind: protocol.KindReverseCall, Channel: protocol.ExportChannel{ModuleName: "http"}}})
	}
	return out
}

// A claim takes the session from the earlier holder's sockets: they no
// longer serve it (core's pushes would go there sealed with keys the
// earlier process does not have), and the claimer's first message under the
// session gets the reack.
func TestClaimTakesTheSessionFromItsSockets(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	old := connected(t, r, sid, "old")
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: uuid.New(), SessionID: sid, OperationID: r.build.OperationID,
		Command: "shell", Op: 11, State: models.MinionTaskRunning})
	b2, keys2 := r.persistedBuild(t, sid)
	if _, err := r.sendUnder(t, b2.BuildID, keys2, protocol.NewMessageID(), claimHello("web01-new", sid)); err != nil {
		t.Fatal(err)
	}
	if r.svc.Connected(sid) || len(r.svc.conns.of(sid)) != 0 {
		t.Fatalf("after the claim: connected %v, %d connections", r.svc.Connected(sid), len(r.svc.conns.of(sid)))
	}
	r.svc.Notify(context.Background(), sid)
	if n := len(old.pushes(t)); n != 0 {
		t.Fatalf("%d pushes went to the earlier holder", n)
	}
	reply, err := r.sendUnder(t, sid, keys2, protocol.NewMessageID())
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil || len(itemsOf(r.openUnder(t, sid, keys2, reply), protocol.ItemReack)) != 1 {
		t.Fatal("the claimer's first reply carries no reack")
	}
}

// A claim's connections are the new process's (its build's here): a place
// past them is refused, not kept with no kind.
func TestClaimConnectionsAreTheNewBuilds(t *testing.T) {
	r := newRig(t)
	r.build.Connections.Items = buildConns(3)
	h := hello("web01")
	h.Conn = 3
	reply, _ := r.send(t, protocol.NewMessageID(), h)
	sid := sessionID(t, r.open(t, reply))
	b2, keys2 := r.persistedBuild(t, sid)
	b2.Connections.Items = buildConns(1)
	if _, err := r.sendUnder(t, b2.BuildID, keys2, protocol.NewMessageID(), claimHello("web01", sid)); err != nil {
		t.Fatal(err)
	}
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	if row.ConnCount != 1 || row.Conn > 1 {
		t.Fatalf("after the claim: %d connections, conn %d", row.ConnCount, row.Conn)
	}
	reply, err := r.sendUnder(t, sid, keys2, protocol.NewMessageID(), protocol.ConnUpdateItem{T: protocol.ItemConnUpdate, Conn: 3})
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil || len(itemsOf(r.openUnder(t, sid, keys2, reply), protocol.ItemErr)) != 1 {
		t.Fatal("a move past the new build's connections was taken")
	}
}

// A rehello whose connections are fewer than the place in use leaves no
// place said, not one past them with its kind and size.
func TestRehelloShorterListLeavesNoPlace(t *testing.T) {
	r := newRig(t)
	h := hello("web01")
	h.Conn = 3
	h.Connections = []protocol.HelloConnection{{Channel: "tcp", Kind: protocol.KindReversePersistent},
		{Channel: "dns", Kind: protocol.KindReverseCall}, {Channel: "smb", Kind: protocol.KindBindPersistent, MaxMessage: 4096}}
	reply, _ := r.send(t, protocol.NewMessageID(), h)
	sid := sessionID(t, r.open(t, reply))
	re := hello("web01")
	re.Connections = []protocol.HelloConnection{{Channel: "http", Kind: protocol.KindReverseCall}, {Channel: "http2", Kind: protocol.KindReverseCall}}
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), re); err != nil {
		t.Fatal(err)
	}
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	if row.Conn != 0 || row.ConnKind != "" || row.ConnMaxMessage != 0 {
		t.Fatalf("conn %d kind %q max %d past 2 connections", row.Conn, row.ConnKind, row.ConnMaxMessage)
	}
}

// failingNumbers fails numbering a session once: a store that hiccups as a
// hello opens one.
type failingNumbers struct {
	*fakeSessions
	fail int
}

func (f *failingNumbers) NextNumber(ctx context.Context, op uuid.UUID) (int64, error) {
	if f.fail > 0 {
		f.fail--
		return 0, errors.New("mongo: connection reset")
	}
	return f.fakeSessions.NextNumber(ctx, op)
}

// A staged hello core failed leaves its temporary id free: the hello again
// opens the session, rather than being told one is under way.
func TestStagedHelloFailureFreesTheTempID(t *testing.T) {
	r := newRig(t)
	tempID, keys := r.staged(t)
	r.svc.sessions = &failingNumbers{fakeSessions: r.sessions, fail: 1}
	if _, err := r.sendUnder(t, tempID, keys, protocol.NewMessageID(), hello("web01")); err == nil {
		t.Fatal("the first hello did not fail")
	}
	reply, err := r.sendUnder(t, tempID, keys, protocol.NewMessageID(), hello("web01"))
	if err != nil {
		t.Fatal(err)
	}
	sessionID(t, r.openUnder(t, tempID, keys, reply))
}

// An allowance over a reply's cap leaves room past what runs: 64 with 40
// running has room for 24.
func TestAllowanceOverAReplysCap(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	for range 40 {
		tasks.rows = append(tasks.rows, models.MinionTask{TaskID: uuid.New(), SessionID: sid, Command: "shell", Op: 11,
			State: models.MinionTaskRunning})
	}
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	max := uint64(64)
	if n, err := r.svc.room(context.Background(), row, &max); err != nil || n != 24 {
		t.Fatalf("room %d: %v", n, err)
	}
}

// Tries count once a round trip: pushes before the minion speaks again
// count one.
func TestTriesOnceARoundTrip(t *testing.T) {
	tr := newTries()
	s, now := uuid.New(), time.Now()
	if !tr.count(s, "max_tasks", now) {
		t.Fatal("the first try did not count")
	}
	for i := range 5 {
		if tr.count(s, "max_tasks", now.Add(time.Duration(i+1)*time.Millisecond)) {
			t.Fatal("a push before the minion spoke counted")
		}
	}
	tr.heardFrom(s, now.Add(10*time.Millisecond))
	if !tr.count(s, "max_tasks", now.Add(20*time.Millisecond)) {
		t.Fatal("a try after the minion spoke did not count")
	}
}

// What an item does once its message went runs for the items that went
// alone: a reack cut from a message is asked again.
func TestCommitsRunForWhatWent(t *testing.T) {
	ctx, c := withCommits(context.Background())
	a, b := []byte{1}, []byte{2}
	var ran []string
	commitOn(ctx, a, func(context.Context) { ran = append(ran, "a") })
	commitOn(ctx, b, func(context.Context) { ran = append(ran, "b") })
	c.went(ctx, []cbor.RawMessage{a})
	if strings.Join(ran, ",") != "a" {
		t.Fatalf("ran %v", ran)
	}
	// Without a registry, at once.
	commitOn(context.Background(), b, func(context.Context) { ran = append(ran, "now") })
	if ran[len(ran)-1] != "now" {
		t.Fatal("not run at once without a registry")
	}
}

// A reack whose message did not go is still asked.
func TestReackKeptUntilItGoes(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: uuid.New(), SessionID: sid, Command: "shell", Op: 11,
		State: models.MinionTaskRunning})
	r.svc.askTasks(context.Background(), sid, "test")
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	ctx, _ := withCommits(context.Background())
	o, err := r.svc.outbox(ctx, row, delivery{room: 4096})
	if err != nil || len(o.items) != 1 || protocol.ItemType(o.items[0]) != protocol.ItemReack {
		t.Fatalf("outbox %d items: %v", len(o.items), err)
	}
	// Never went: asked again.
	if item, _, _ := r.svc.reackItem(sid, 4096); item == nil {
		t.Fatal("a reack whose message did not go is no longer asked")
	}
	ctx, c := withCommits(context.Background())
	o, _ = r.svc.outbox(ctx, row, delivery{room: 4096})
	c.went(ctx, o.items)
	if item, _, _ := r.svc.reackItem(sid, 4096); item != nil {
		t.Fatal("a reack that went is asked again")
	}
}

// What only a task's console shows (an ack, a part that does not end it, a
// file's bytes) is no news for the minion's connections: no push for it.
func TestProgressIsNoNews(t *testing.T) {
	if newsForMinion(eventbus.MinionTaskEventPayload{Progress: true}) || newsForMinion(eventbus.MinionTaskEventPayload{Sent: true}) {
		t.Fatal("progress or a task going out is news")
	}
	if !newsForMinion(eventbus.MinionTaskEventPayload{}) {
		t.Fatal("a change is no news")
	}
}

// countingTargets counts FindBySessionID: Nudge's look-up of a session's
// target.
type countingTargets struct {
	*fakeTargets
	mu    sync.Mutex
	finds int
}

func (c *countingTargets) FindBySessionID(ctx context.Context, sid uuid.UUID) (*models.MinionTarget, error) {
	c.mu.Lock()
	c.finds++
	c.mu.Unlock()
	return c.fakeTargets.FindBySessionID(ctx, sid)
}

func (c *countingTargets) n() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.finds
}

// A session found with no target is not looked up again for a while: a
// tunnel's nudges, many a second, cost one read.
func TestNudgeRemembersNoTarget(t *testing.T) {
	r := newRig(t)
	targets := &countingTargets{fakeTargets: &fakeTargets{rows: map[uuid.UUID]models.MinionTarget{}}}
	r.svc.targets = targets
	sid := uuid.New()
	for range 100 {
		r.svc.Nudge(sid, true)
	}
	if n := targets.n(); n != 1 {
		t.Fatalf("%d look-ups for 100 nudges", n)
	}
	r.svc.noTarget.forget(sid)
	r.svc.Nudge(sid, true)
	if n := targets.n(); n != 2 {
		t.Fatalf("a forgotten session was not looked up: %d", n)
	}
}

// countingCheckIns counts the check-ins written, and the messages each
// says.
type countingCheckIns struct {
	*fakeSessions
	mu     sync.Mutex
	writes []int
}

func (c *countingCheckIns) CheckIn(ctx context.Context, id uuid.UUID, ci repository.MinionSessionCheckIn) error {
	c.mu.Lock()
	c.writes = append(c.writes, ci.Count)
	c.mu.Unlock()
	return c.fakeSessions.CheckIn(ctx, id, ci)
}

// A busy session's check-ins are written every few seconds, the next one
// written counting those left out; another address is written at once.
func TestCheckInsOfABusySession(t *testing.T) {
	r := newRig(t)
	sid, _ := openSession(t, r)
	counting := &countingCheckIns{fakeSessions: r.sessions}
	r.svc.sessions = counting
	now := time.Now()
	r.svc.now = func() time.Time { return now }
	r.peer = "10.0.0.1"
	for range 10 {
		if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID()); err != nil {
			t.Fatal(err)
		}
	}
	if len(counting.writes) != 1 {
		t.Fatalf("%d writes for 10 messages within %s", len(counting.writes), checkInWriteEvery)
	}
	now = now.Add(checkInWriteEvery)
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID()); err != nil {
		t.Fatal(err)
	}
	if len(counting.writes) != 2 || counting.writes[1] != 10 {
		t.Fatalf("writes %v: the second counts the 9 left out and itself", counting.writes)
	}
	r.peer = "10.0.0.2"
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID()); err != nil {
		t.Fatal(err)
	}
	if len(counting.writes) != 3 {
		t.Fatalf("another address not written at once: %v", counting.writes)
	}
}

// A hello past core's limits is refused.
func TestHelloLimits(t *testing.T) {
	r := newRig(t)
	h := hello(strings.Repeat("h", helloTextMax+1))
	reply, err := r.send(t, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatal(err)
	}
	if len(itemsOf(r.open(t, reply), protocol.ItemErr)) != 1 || len(r.sessions.rows) != 0 {
		t.Fatal("a hello past the limits opened a session")
	}
	h = hello("web01")
	h.X = map[string]any{"blob": strings.Repeat("x", helloXMax)}
	reply, _ = r.send(t, protocol.NewMessageID(), h)
	if len(itemsOf(r.open(t, reply), protocol.ItemErr)) != 1 {
		t.Fatal("an x past the limit was taken")
	}
}
