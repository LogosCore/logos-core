package minionsync

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// What core sends a delegate, and what it holds of one, in the cases a
// review found wanting: steps in pieces, a task ending while items come,
// step numbers over a restart, a delegate's close of a step, idle tasks
// core does not hold, connections that never open, closes never answered,
// the poll while items wait, and items about tasks a session does not run.

// fromBRaw is B's message of items through the sync call: core's reply
// opened, nil for none.
func (d *delegateRig) fromBRaw(t *testing.T, items ...any) *protocol.CoreMessage {
	t.Helper()
	reply, err := d.svc.Handle(context.Background(), d.bSession.String(), "203.0.113.9", sealedMinionMessage(t, d.bKeys, d.bSession, nil, items...))
	if err != nil {
		t.Fatalf("B's message: %v", err)
	}
	if reply == nil {
		return nil
	}
	m := openCore(t, d.bKeys, d.bSession, reply)
	return &m
}

// bTask is B's delegate task id, as core holds it.
func (d *delegateRig) bTask(t *testing.T, id uuid.UUID) *delegateTask {
	t.Helper()
	b, err := d.sessions.FindBySessionID(context.Background(), d.bSession)
	if err != nil {
		t.Fatal(err)
	}
	dt, err := d.svc.delegateTaskOf(context.Background(), b, id)
	if err != nil || dt == nil {
		t.Fatalf("the delegate task %v: %v", dt, err)
	}
	return dt
}

// A call whose frame takes two of B's messages goes whole, piece after
// piece, and the frames queued behind it go too.
func TestDelegateStepInPieces(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindBindCall, "dumbo"), 4096)
	ctx := context.Background()
	dt := d.bTask(t, d.bind)
	frame := make([]byte, 6000)
	_, _ = rand.Read(frame)
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	done := make(chan protocol.DelegateItem, 1)
	go func() {
		done <- d.svc.ask(cctx, dt, protocol.DelegateItem{T: protocol.ItemDelegate, Task: dt.id[:], Step: protocol.DelegateCall, Serve: 2,
			ID: d.build.BuildID[:], Frame: frame, Deadline: 60000}, time.Minute, "")
	}()
	waitFor(t, "the call queued", func() bool {
		d.svc.dlg.mu.Lock()
		defer d.svc.dlg.mu.Unlock()
		return len(dt.steps) == 1
	})
	d.svc.delegateQueue(dt, protocol.DelegateItem{T: protocol.ItemDelegate, Task: dt.id[:], Step: protocol.DelegateFrame, N: 99,
		ID: d.build.BuildID[:], Frame: []byte{1, 2, 3}})
	var j protocol.DelegateJoiner
	var call []byte
	var callN uint64
	frames := 0
	for i := 0; i < 6 && (call == nil || frames == 0); i++ {
		items, _ := d.fromB(t)
		for _, it := range items {
			switch it.Step {
			case protocol.DelegateCall:
				if got, whole, _ := j.Add(it, time.Now()); whole {
					call, callN = got, it.N
				}
			case protocol.DelegateFrame:
				frames++
			}
		}
	}
	if !bytes.Equal(call, frame) {
		t.Fatalf("the call's frame never came whole (%d bytes of %d)", len(call), len(frame))
	}
	if frames == 0 {
		t.Fatal("the frame queued behind the call never went")
	}
	answer := item(d.bind, protocol.DelegateAnswer, callN)
	answer.Failure = &protocol.LinkFailure{Kind: protocol.LinkFailUnreachable, Msg: "no page"}
	d.fromB(t, answer)
	if a := <-done; a.Failure == nil || a.Failure.Msg != "no page" {
		t.Fatalf("the call's answer %+v", a)
	}
}

// While items wait that did not fit, a polling delegate is told to come
// back at once.
func TestDelegatePollsAtOnceWhileItemsWait(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindBindPersistent, "tcp"), 4096)
	dt := d.bTask(t, d.bind)
	big := make([]byte, 15000)
	d.svc.delegateQueue(dt, protocol.DelegateItem{T: protocol.ItemDelegate, Task: dt.id[:], Step: protocol.DelegateFrame, N: 1,
		ID: d.build.BuildID[:], Frame: big})
	m := d.fromBRaw(t)
	if m == nil {
		t.Fatal("no reply")
	}
	var poll *protocol.PollItem
	for _, raw := range m.Items {
		if protocol.ItemType(raw) == protocol.ItemPoll {
			var p protocol.PollItem
			if err := protocol.UnmarshalCBOR(raw, &p); err != nil {
				t.Fatal(err)
			}
			poll = &p
		}
	}
	if poll == nil || poll.Within != 0 {
		t.Fatalf("the poll while pieces wait %+v, want within 0", poll)
	}
}

// fillConns gives dt count connections from n on, of no minion's.
func (d *delegateRig) fillConns(dt *delegateTask, n uint64, count int) {
	now := time.Now()
	d.svc.dlg.mu.Lock()
	defer d.svc.dlg.mu.Unlock()
	for i := 0; i < count; i++ {
		c := NewConn(fmt.Sprintf("filler:%d", n), protocol.KindReversePersistent, delegateInstance(dt.id), "",
			func(context.Context, protocol.ConnFrame) error { return nil }, nil)
		dt.conns[n] = &delegateConn{conn: c, module: "http", kind: protocol.KindReversePersistent, openedAt: now, keptAt: now}
		n++
	}
}

// aThroughB is A's session, its hello carried by B's frame 1.
func (d *delegateRig) aThroughB(t *testing.T) uuid.UUID {
	t.Helper()
	first := framed(item(d.rev, protocol.DelegateFrame, 1), d.build.BuildID, sealedMinionMessage(t, d.keys, d.build.BuildID, nil, hello("a")))
	first.Serve = 1
	items, _ := d.fromB(t, first)
	return sessionID(t, openCore(t, d.keys, d.build.BuildID, step(t, items, protocol.DelegateFrame).Frame))
}

// A delegate task that ends while B's items open connections through it
// neither breaks core nor keeps a connection: what comes after the end
// gets a close, and A is not left connected.
func TestDelegateEndWhileItemsCome(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindReversePersistent, "http"), 0)
	ctx := context.Background()
	a := d.aThroughB(t)
	d.fillConns(d.bTask(t, d.rev), 2, 2000)
	opens := func(from, to uint64) []any {
		var out []any
		for n := from; n < to; n++ {
			f := framed(item(d.rev, protocol.DelegateFrame, n), a, sealedMinionMessage(t, d.keys, a, nil))
			f.Serve = 1
			out = append(out, f)
		}
		return out
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := uint64(3000); n < 3200; n += 20 {
			if _, err := d.svc.Handle(ctx, d.bSession.String(), "", sealedMinionMessage(t, d.bKeys, d.bSession, nil, opens(n, n+20)...)); err != nil {
				t.Error(err)
			}
		}
	}()
	d.svc.endDelegateTask(ctx, d.rev, "the test ended it")
	wg.Wait()
	d.tasks.set(d.rev, func(t *models.MinionTask) { t.State = models.MinionTaskDone })
	if _, ok := d.svc.Delegate(d.rev); ok {
		t.Fatal("an ended task still held")
	}
	waitFor(t, "A no longer connected", func() bool { return !d.svc.Connected(a) })
}

// A core that starts again never numbers a step of a running task as one
// before.
func TestDelegateStepNumbersOverARestart(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindBindPersistent, "tcp"), 0)
	dt := d.bTask(t, d.bind)
	before := []uint64{d.svc.nextStep(dt), d.svc.nextStep(dt)}
	d.svc.dlg = newDelegates() // core started again: its memory is gone
	again := d.bTask(t, d.bind)
	if n := d.svc.nextStep(again); n <= before[1] {
		t.Fatalf("after a restart step %d, before %v", n, before)
	}
}

// A delegate's close of a step that waits fails it; reason 3 (it runs no
// such task) ends the task, and core asks the minion to stop it.
func TestDelegateCloseOfAStep(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindBindPersistent, "tcp"), 0)
	ctx := context.Background()
	dt := d.bTask(t, d.bind)
	ask := func(n uint64) chan protocol.DelegateItem {
		done := make(chan protocol.DelegateItem, 1)
		go func() {
			done <- d.svc.ask(ctx, dt, protocol.DelegateItem{T: protocol.ItemDelegate, Task: dt.id[:], Step: protocol.DelegateOpen, N: n, Serve: 1,
				Values: map[string]any{"host": "x"}, Under: make([]byte, 16), Deadline: 10000}, 10*time.Second, "tcp")
		}()
		return done
	}
	answered := func(done chan protocol.DelegateItem) protocol.DelegateItem {
		select {
		case a := <-done:
			return a
		case <-time.After(2 * time.Second):
			t.Fatal("the open still waits after the delegate's close")
		}
		return protocol.DelegateItem{}
	}
	one := ask(d.svc.nextStep(dt))
	open := d.waitStep(t, protocol.DelegateOpen)
	c := item(d.bind, protocol.DelegateClose, open.N)
	c.Reason, c.Msg = protocol.DelegateClosed, "does not read"
	d.fromB(t, c)
	if a := answered(one); a.Failure == nil {
		t.Fatalf("the open closed by the delegate %+v", a)
	}
	if _, ok := d.svc.Delegate(d.bind); !ok {
		t.Fatal("reason 1 ended the task")
	}
	two := ask(d.svc.nextStep(dt))
	open = d.waitStep(t, protocol.DelegateOpen)
	c = item(d.bind, protocol.DelegateClose, open.N)
	c.Reason = protocol.DelegateTaskEnded
	d.fromB(t, c)
	if a := answered(two); a.Failure == nil {
		t.Fatalf("the open of a task the delegate does not run %+v", a)
	}
	if _, ok := d.svc.Delegate(d.bind); ok {
		t.Fatal("a task the delegate does not run still held")
	}
	d.tasks.mu.Lock()
	cancelled := append([]uuid.UUID(nil), d.tasks.cancelled...)
	d.tasks.mu.Unlock()
	if len(cancelled) != 1 || cancelled[0] != d.bind {
		t.Fatalf("cancelled %v", cancelled)
	}
}

// A delegate task that runs and that nothing went through since core
// started is held, so its stop_idle stops it.
func TestDelegateIdleNeverUsed(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindBindPersistent, "tcp"), 0)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.tasks.set(d.bind, func(t *models.MinionTask) { t.Args = map[string]any{protocol.ParamStopIdle: "1ms"} })
	go d.svc.RunDelegates(ctx)
	waitFor(t, "the idle task held", func() bool { _, ok := d.svc.Delegate(d.bind); return ok })
	time.Sleep(5 * time.Millisecond)
	d.svc.lookAtDelegates(context.Background())
	d.tasks.mu.Lock()
	defer d.tasks.mu.Unlock()
	if len(d.tasks.cancelled) != 1 || d.tasks.cancelled[0] != d.bind {
		t.Fatalf("cancelled %v", d.tasks.cancelled)
	}
}

// A reverse connection whose first frame does not open is closed at once:
// frames that never open keep nothing.
func TestDelegateUnopenedConnectionCloses(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindReversePersistent, "http"), 0)
	// B hears that each closed, in the replies to its messages.
	closed := map[uint64]bool{}
	heard := func(items []protocol.DelegateItem) {
		for _, it := range items {
			if it.Step == protocol.DelegateClose {
				closed[it.N] = true
			}
		}
	}
	for start := uint64(1); start <= 401; start += 200 {
		var items []any
		for n := start; n < start+200; n++ {
			f := framed(item(d.rev, protocol.DelegateFrame, n), uuid.New(), []byte{1})
			f.Serve = 1
			items = append(items, f)
		}
		got, _ := d.fromB(t, items...)
		heard(got)
	}
	waitFor(t, "no connection held", func() bool {
		sum, ok := d.svc.Delegate(d.rev)
		return ok && len(sum.Connections) == 0
	})
	for i := 0; i < 4; i++ {
		got, _ := d.fromB(t)
		heard(got)
	}
	if len(closed) != 600 {
		t.Fatalf("%d closes for 600 connections that never opened", len(closed))
	}
}

// A delegate task carries delegateConnsMost connections at most: one more
// gets a close.
func TestDelegateConnectionsCapped(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindReversePersistent, "http"), 0)
	a := d.aThroughB(t)
	d.fillConns(d.bTask(t, d.rev), 2, delegateConnsMost-1)
	more := framed(item(d.rev, protocol.DelegateFrame, 5000), a, sealedMinionMessage(t, d.keys, a, nil))
	more.Serve = 1
	items, _ := d.fromB(t, more)
	if sum, _ := d.svc.Delegate(d.rev); len(sum.Connections) != delegateConnsMost {
		t.Fatalf("%d connections held, %d at most", len(sum.Connections), delegateConnsMost)
	}
	if c := step(t, items, protocol.DelegateClose); c.N != 5000 || c.Reason != protocol.DelegateClosed {
		t.Fatalf("the close of the connection past the most %+v", c)
	}
}

// A close core sent that the delegate never answers goes again for a
// while, then no more.
func TestDelegateCloseExpires(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindReversePersistent, "http"), 0)
	var ahead atomic.Int64
	d.svc.now = func() time.Time { return time.Now().UTC().Add(time.Duration(ahead.Load())) }
	first := framed(item(d.rev, protocol.DelegateFrame, 1), d.build.BuildID, sealedMinionMessage(t, d.keys, d.build.BuildID, nil, hello("a")))
	first.Serve = 1
	d.fromB(t, first)
	d.svc.dlg.mu.Lock()
	dc := d.svc.dlg.tasks[d.rev].conns[1]
	d.svc.dlg.mu.Unlock()
	dc.conn.closeBecause("the test closes it")
	if c := d.waitStep(t, protocol.DelegateClose); c.N != 1 {
		t.Fatalf("core's close %+v", c)
	}
	ahead.Store(int64(10 * time.Second))
	if c := d.waitStep(t, protocol.DelegateClose); c.N != 1 {
		t.Fatalf("core's close again %+v", c)
	}
	ahead.Store(int64(5 * time.Minute))
	d.svc.lookAtDelegates(context.Background())
	items, _ := d.fromB(t)
	for _, it := range items {
		if it.Step == protocol.DelegateClose {
			t.Fatalf("a close never answered still goes: %+v", it)
		}
	}
}

// Items about a task the session does not run get their close; core reads
// the task once, not for each item.
func TestDelegateUnknownTaskRemembered(t *testing.T) {
	d := newDelegateRig(t, endpoint(protocol.KindReversePersistent, "http"), 0)
	gone := uuid.New()
	d.tasks.mu.Lock()
	before := d.tasks.finds
	d.tasks.mu.Unlock()
	for i := uint64(1); i <= 3; i++ {
		items, _ := d.fromB(t, framed(item(gone, protocol.DelegateFrame, i), d.build.BuildID, []byte{1}))
		if c := step(t, items, protocol.DelegateClose); c.Reason != protocol.DelegateTaskEnded {
			t.Fatalf("the close %+v", c)
		}
	}
	d.tasks.mu.Lock()
	reads := d.tasks.finds - before
	d.tasks.mu.Unlock()
	if reads != 1 {
		t.Fatalf("%d reads of a task the session does not run, for 3 items", reads)
	}
}
