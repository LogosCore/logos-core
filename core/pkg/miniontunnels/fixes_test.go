package miniontunnels

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// unitRig is a service holding one tunnel the minion has, with n open
// streams (1 to n): no port, no goroutines.
func unitRig(t testing.TB, n int) (*Service, *tunnel) {
	t.Helper()
	s := New(DefaultConfig(), &fakePorts{recs: map[uuid.UUID]*models.OperationalPort{}}, &fakeTasks{tasks: map[uuid.UUID]models.MinionTask{}},
		nil, zap.NewNop())
	tn := newTunnel(&models.OperationalPort{TaskID: uuid.New(), SessionID: uuid.New(), MaxStreams: 1 << 16}, nil, true)
	for i := 1; i <= n; i++ {
		unitStream(tn, uint64(i))
	}
	s.tunnels[tn.task] = tn
	return s, tn
}

func unitStream(t *tunnel, id uint64) *stream {
	st := &stream{t: t, id: id, opened: true, window: downWindow, done: make(chan struct{}), upSignal: make(chan struct{}, 1),
		downSignal: make(chan struct{}, 1), replied: make(chan protocol.TunnelReplyItem, 1), upLimit: protocol.DefaultTunnelRoom,
		ackedEnd: downWindow, heardAt: time.Now()}
	t.addStream(st)
	return st
}

// fillAll is the session's next message of room bytes: its items, and the
// poll it says.
func fillAll(s *Service, session uuid.UUID, room int) ([]cbor.RawMessage, time.Duration) {
	var items []cbor.RawMessage
	_, poll, _ := s.Fill(context.Background(), session, room, protocol.MaxMinionMessageItems, func(it cbor.RawMessage) bool {
		items = append(items, it)
		return true
	})
	return items, poll
}

func dataBytes(items []cbor.RawMessage) int {
	n := 0
	for _, it := range items {
		var d protocol.TunnelDataItem
		if protocol.ItemType(it) == protocol.ItemTunnelData && protocol.UnmarshalCBOR(it, &d) == nil {
			n += len(d.Data)
		}
	}
	return n
}

// A connection whose messages leave less than minPiece for a stream's bytes
// (max_message 1 KiB, the least a channel may say) still carries them, a
// piece a message; and a message that carried nothing never has a minion
// that polls come straight back for ever.
func TestSmallConnectionCarriesStreams(t *testing.T) {
	for _, maxMessage := range []int{protocol.MinConnectionMessage, 1100, 1500} {
		s, tn := unitRig(t, 1)
		st := tn.streams[1]
		st.up = bytes.Repeat([]byte{'x'}, 2000)
		room := maxMessage - 64 // what the outbox leaves an empty message
		for i := 0; i < 10 && st.upSent < 2000; i++ {
			items, poll := fillAll(s, tn.session, room)
			if len(items) == 0 && poll == 0 {
				t.Fatalf("max_message %d: nothing went, and the minion is to come back at once", maxMessage)
			}
		}
		if st.upSent != 2000 {
			t.Errorf("max_message %d: %d of 2000 bytes went", maxMessage, st.upSent)
		}
	}
	// A message whose answers left no room: what waits goes soon, not at
	// once (a polling minion would loop on empty check-ins).
	s, tn := unitRig(t, 1)
	tn.streams[1].up = []byte("waiting")
	if items, poll := fillAll(s, tn.session, 10); len(items) != 0 || poll == 0 {
		t.Fatalf("no room: %d items, poll %v", len(items), poll)
	}
}

// A message that did not get across gives its tunnel items back: a close
// and a reply go again in the next message, the bytes and the open at
// once, not after the wait for an ack.
func TestUnsentGoesAgain(t *testing.T) {
	s, tn := unitRig(t, 2)
	gone := tn.streams[1]
	gone.openSent = time.Now()
	s.mu.Lock()
	s.abort(gone, models.TunnelEndClientReset)
	s.mu.Unlock()
	busy := tn.streams[2]
	busy.up = bytes.Repeat([]byte{'u'}, 100<<10)
	lost, _ := fillAll(s, tn.session, 1<<20)
	if !hasType(lost, protocol.ItemTunnelClose) || dataBytes(lost) != 100<<10 {
		t.Fatalf("the first message: %v, %d bytes", types(lost), dataBytes(lost))
	}
	if again, _ := fillAll(s, tn.session, 1<<20); len(again) != 0 {
		t.Fatalf("again before anything was given back: %v", types(again))
	}
	s.Unsent(tn.session, lost)
	again, _ := fillAll(s, tn.session, 1<<20)
	if !hasType(again, protocol.ItemTunnelClose) || dataBytes(again) != 100<<10 {
		t.Fatalf("given back: %v, %d bytes", types(again), dataBytes(again))
	}
	// An open given back is due at once.
	waiting := unitStream(tn, 3)
	waiting.opened = false
	opens, _ := fillAll(s, tn.session, 1<<20)
	if !hasType(opens, protocol.ItemTunnel) {
		t.Fatalf("the open: %v", types(opens))
	}
	s.Unsent(tn.session, opens)
	if again, _ := fillAll(s, tn.session, 1<<20); !hasType(again, protocol.ItemTunnel) {
		t.Fatalf("the open given back: %v", types(again))
	}
	// One add does not take goes back as well.
	busy.up = append(busy.up, bytes.Repeat([]byte{'v'}, 10)...)
	n, _, _ := s.Fill(context.Background(), tn.session, 1<<20, 100, func(cbor.RawMessage) bool { return false })
	if n != 0 {
		t.Fatalf("added %d", n)
	}
	if again, _ := fillAll(s, tn.session, 1<<20); dataBytes(again) != 10 {
		t.Fatalf("not added, then: %v, %d bytes", types(again), dataBytes(again))
	}
}

// The items of a message are handed to add (which packs them) without the
// service's lock held: the other tunnels go on meanwhile.
func TestFillAddsWithoutTheLock(t *testing.T) {
	s, tn := unitRig(t, 1)
	tn.streams[1].up = bytes.Repeat([]byte{'u'}, 4096)
	locked := false
	s.Fill(context.Background(), tn.session, 1<<20, 100, func(cbor.RawMessage) bool {
		if s.mu.TryLock() {
			s.mu.Unlock()
		} else {
			locked = true
		}
		return true
	})
	if locked {
		t.Fatal("add called under s.mu")
	}
}

// A capped tunnel's acks share its bucket: the room they give together is
// what the cap allows, however many streams wait for it.
func TestCapSharedByAcks(t *testing.T) {
	s, tn := unitRig(t, 8)
	tn.cap = 64 << 10
	for _, st := range tn.streams {
		st.ackDue = true
	}
	items, _ := fillAll(s, tn.session, 1<<20)
	var sum uint64
	for _, it := range items {
		var a protocol.TunnelAckItem
		if protocol.ItemType(it) == protocol.ItemTunnelAck && protocol.UnmarshalCBOR(it, &a) == nil && a.Room != nil {
			sum += *a.Room
		}
	}
	if sum > 64<<10 {
		t.Fatalf("8 streams' acks gave %d bytes at a cap of %d", sum, tn.cap)
	}
	// Room granted and never used goes back as the stream goes.
	before := tn.in.tokens
	s.mu.Lock()
	s.drop(tn.streams[1], models.TunnelEndDone, false)
	s.mu.Unlock()
	if tn.in.tokens <= before {
		t.Errorf("a stream gone gave nothing back: %v then %v", before, tn.in.tokens)
	}
}

// An item ahead of next sent again is kept once: it takes the window
// once, and a later one ahead still fits.
func TestAheadKeptOnce(t *testing.T) {
	s, tn := unitRig(t, 1)
	st := tn.streams[1]
	piece := bytes.Repeat([]byte{'a'}, 64<<10)
	send := func(off uint64) {
		raw, _ := protocol.MarshalCBOR(protocol.TunnelDataItem{T: protocol.ItemTunnelData, Task: tn.task[:], Stream: 1, Off: off, Data: piece})
		if _, err := s.Take(context.Background(), tn.session, raw); err != nil {
			t.Fatal(err)
		}
	}
	for range 4 {
		send(64 << 10)
	}
	send(128 << 10)
	send(0)
	if st.downNext != 192<<10 {
		t.Fatalf("next %d, want %d: an item ahead was dropped", st.downNext, 192<<10)
	}
}

// A stream core waits on (bytes the minion does not ack) with nothing of it
// heard for GiveUp is reset, the minion told; a quiet one with nothing
// waiting is not.
func TestStreamGivenUp(t *testing.T) {
	s, tn := unitRig(t, 2)
	waiting, quiet := tn.streams[1], tn.streams[2]
	waiting.up = []byte("hello")
	fillAll(s, tn.session, 1<<20)
	long := time.Now().Add(-StreamGiveUp - time.Second)
	waiting.heardAt, quiet.heardAt = long, long
	waiting.upSentAt = long
	s.giveUp()
	if !waiting.gone || waiting.rec.End != models.TunnelEndNoReply {
		t.Fatalf("waited on: gone %v, end %q", waiting.gone, waiting.rec.End)
	}
	if quiet.gone {
		t.Fatal("a quiet stream given up")
	}
	if len(tn.closes) != 0 {
		return // an open never sent: no close
	}
}

// A reverse port forward's stream takes the minion's bytes while core
// connects it, and acks them once it is open.
func TestReverseBytesBeforeConnect(t *testing.T) {
	s, tn := unitRig(t, 0)
	tn.reverse = true
	st := unitStream(tn, 1)
	st.opened = false
	raw, _ := protocol.MarshalCBOR(protocol.TunnelDataItem{T: protocol.ItemTunnelData, Task: tn.task[:], Stream: 1, Data: []byte("GET / HTTP/1.0\r\n\r\n")})
	if _, err := s.Take(context.Background(), tn.session, raw); err != nil {
		t.Fatal(err)
	}
	if st.downNext != 18 || string(st.down) != "GET / HTTP/1.0\r\n\r\n" {
		t.Fatalf("while connecting: next %d, %q", st.downNext, st.down)
	}
	if items, _ := fillAll(s, tn.session, 1<<20); hasType(items, protocol.ItemTunnelAck) {
		t.Fatal("acked before it is open")
	}
	st.opened = true
	if items, _ := fillAll(s, tn.session, 1<<20); !hasType(items, protocol.ItemTunnelAck) {
		t.Fatal("not acked once open")
	}
}

// A minion that polls comes back within IdlePoll while bytes go, then
// slower the longer none do, to IdlePollMax; at once fast again.
func TestIdlePollBacksOff(t *testing.T) {
	s, tn := unitRig(t, 1)
	now := time.Now()
	s.now = func() time.Time { return now }
	tn.active = now
	if _, poll := fillAll(s, tn.session, 1<<20); poll != s.cfg.IdlePoll {
		t.Fatalf("busy: %v", poll)
	}
	tn.active = now.Add(-s.cfg.IdleQuiet)
	if _, poll := fillAll(s, tn.session, 1<<20); poll != 2*s.cfg.IdlePoll {
		t.Fatalf("quiet %v: %v", s.cfg.IdleQuiet, poll)
	}
	tn.active = now.Add(-time.Hour)
	if _, poll := fillAll(s, tn.session, 1<<20); poll != s.cfg.IdlePollMax {
		t.Fatalf("quiet an hour: %v", poll)
	}
	raw, _ := protocol.MarshalCBOR(protocol.TunnelDataItem{T: protocol.ItemTunnelData, Task: tn.task[:], Stream: 1, Data: []byte("k")})
	if _, err := s.Take(context.Background(), tn.session, raw); err != nil {
		t.Fatal(err)
	}
	fillAll(s, tn.session, 1<<20) // its ack
	if _, poll := fillAll(s, tn.session, 1<<20); poll != s.cfg.IdlePoll {
		t.Fatalf("bytes again: %v", poll)
	}
}

// countingListeners counts the writes of the minion's stream numbers, each
// taking a moment as a database's does.
type countingListeners struct {
	*fakeListeners
	writes atomic.Int64
}

func (c *countingListeners) SeenStream(ctx context.Context, task uuid.UUID, n uint64) error {
	c.writes.Add(1)
	time.Sleep(2 * time.Millisecond)
	return c.fakeListeners.SeenStream(ctx, task, n)
}

// A burst of a reverse port forward's streams keeps their numbers in a
// write or a few, not one each, and the highest is kept.
func TestReverseNumbersKeptTogether(t *testing.T) {
	r := newReverseRig(t, "127.0.0.1:9", 1)
	counting := &countingListeners{fakeListeners: r.listeners}
	r.svc.mu.Lock()
	r.svc.listeners = counting
	r.svc.mu.Unlock()
	r.take(t, r.open(1)) // takes its one place
	for n := uint64(2); n <= 101; n++ {
		r.take(t, r.open(n)) // refused: max_streams
	}
	eventually(t, "the highest kept", func() bool {
		l, _ := r.listeners.get(r.task)
		return l.Streams == 101
	})
	if w := counting.writes.Load(); w > 10 {
		t.Fatalf("%d writes for 101 streams", w)
	}
}

// Fill walks a tunnel's streams without sorting them each message: a
// message for a tunnel of many quiet streams allocates no more than one
// of one stream does, about.
func TestFillDoesNotSortEachMessage(t *testing.T) {
	s, tn := unitRig(t, 256)
	allocs := testing.AllocsPerRun(20, func() { fillAll(s, tn.session, 1<<20) })
	s1, tn1 := unitRig(t, 1)
	one := testing.AllocsPerRun(20, func() { fillAll(s1, tn1.session, 1<<20) })
	if allocs > one+2 {
		t.Fatalf("256 quiet streams: %v allocations a message, one stream %v", allocs, one)
	}
}

func hasType(items []cbor.RawMessage, typ int) bool {
	for _, it := range items {
		if protocol.ItemType(it) == typ {
			return true
		}
	}
	return false
}

func types(items []cbor.RawMessage) []int {
	var out []int
	for _, it := range items {
		out = append(out, protocol.ItemType(it))
	}
	return out
}

// An ack says its room only when it changed, or once a resend wait went by
// (the one that said it may have been lost): an ack without one leaves the
// minion's room as it was.
func TestAckSaysRoomWhenItChanged(t *testing.T) {
	now := time.Now()
	tn := &tunnel{}
	st := &stream{t: tn, window: downWindow}
	a, room := st.ackItem(now, time.Second)
	if a.Room == nil || *a.Room != room {
		t.Fatal("the first ack says no room")
	}
	st.acked(room, true, now)
	st.downNext += 100
	if a, r := st.ackItem(now.Add(10*time.Millisecond), time.Second); a.Room != nil || r != room {
		t.Fatalf("an ack with the room unchanged says it: %v", a.Room)
	} else {
		st.acked(r, false, now.Add(10*time.Millisecond))
	}
	if a, _ := st.ackItem(now.Add(2*time.Second), time.Second); a.Room == nil {
		t.Fatal("past a resend wait, the room is not said again")
	}
	st.down = make([]byte, 4096)
	if a, r := st.ackItem(now.Add(20*time.Millisecond), time.Second); a.Room == nil || *a.Room != r || r == room {
		t.Fatalf("a changed room not said: %v %d", a.Room, r)
	}
}

// An ack carrying a changed room that fails to send clears roomSaidOK on
// Unsent so the replacement ack advertises the new room instead of nil; and
// an unsent data item's token refund never pushes the outbound bucket past
// its burst.
func TestUnsentAckPreservesRoomAndClampsBucket(t *testing.T) {
	s, tn := unitRig(t, 1)
	st := tn.streams[1]
	// The minion previously heard room = 0 (a capped or full window).
	st.roomSaid, st.roomSaidAt, st.roomSaidOK = 0, s.now(), true
	st.ackDue = true

	// The message carrying the reopening ack fails to fit/send.
	s.Fill(context.Background(), tn.session, 1<<20, protocol.MaxMinionMessageItems, func(cbor.RawMessage) bool {
		return false
	})
	items, _ := fillAll(s, tn.session, 1<<20)
	var got protocol.TunnelAckItem
	found := false
	for _, it := range items {
		if protocol.ItemType(it) == protocol.ItemTunnelAck && protocol.UnmarshalCBOR(it, &got) == nil {
			found = true
			break
		}
	}
	if !found || got.Room == nil || *got.Room != downWindow {
		t.Fatalf("replacement ack omitted changed room: %+v", got)
	}

	// Token bucket clamp on late Unsent after refill.
	tn.cap = 100 << 10
	tn.out.fill(s.now(), tn.cap) // full at burst (100 KiB)
	rawData, err := protocol.MarshalCBOR(protocol.TunnelDataItem{
		T: protocol.ItemTunnelData, Task: tn.task[:], Stream: 1, Data: make([]byte, 32<<10),
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Unsent(tn.session, []cbor.RawMessage{rawData})
	if tn.out.tokens > float64(tn.cap) {
		t.Fatalf("bucket exceeded burst: %v > %d", tn.out.tokens, tn.cap)
	}
}

// A control or pipelined bytes queued before the minion's TunnelOpen reply
// wakes the session as soon as TunnelOpen arrives.
func TestTakeReplyWakesQueuedCtlAndData(t *testing.T) {
	s, tn := unitRig(t, 0)
	var wakes atomic.Int32
	s.WithWaker(wakerFunc(func(uuid.UUID) { wakes.Add(1) }))
	st := &stream{t: tn, id: 1, opened: false, window: downWindow, done: make(chan struct{}),
		upSignal: make(chan struct{}, 1), downSignal: make(chan struct{}, 1),
		replied: make(chan protocol.TunnelReplyItem, 1), up: []byte("CLIENT_HELLO")}
	tn.addStream(st)
	if err := s.queueCtl(st, protocol.TunnelCtlItem{Rows: 40, Cols: 120}); err != nil {
		t.Fatal(err)
	}
	// Clear the wake from queueCtl before TunnelOpen arrives.
	time.Sleep(10 * time.Millisecond)
	wakes.Store(0)

	reply, err := protocol.MarshalCBOR(protocol.TunnelReplyItem{T: protocol.ItemTunnelReply, Task: tn.task[:], Stream: 1, Result: protocol.TunnelOpen})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Take(context.Background(), tn.session, reply); err != nil {
		t.Fatal(err)
	}
	eventually(t, "takeReply wakes session for queued ctl and bytes", func() bool { return wakes.Load() > 0 })
	items, _ := fillAll(s, tn.session, 1<<20)
	if !hasType(items, protocol.ItemTunnelCtl) || dataBytes(items) != len("CLIENT_HELLO") {
		t.Fatalf("expected ctl and pipelined bytes after TunnelOpen, got types %v (%d data bytes)", types(items), dataBytes(items))
	}
}

type wakerFunc func(uuid.UUID)

func (f wakerFunc) WakeTunnels(id uuid.UUID) { f(id) }

// Draining an oversized stream buffer releases its backing array instead of
// pinning megabytes on an idle stream, while steady-state small buffers reuse
// capacity without reallocating.
func TestStreamBufferCompactionAndRelease(t *testing.T) {
	s, tn := unitRig(t, 1)
	st := tn.streams[1]
	st.window = maxDownWindow
	st.upLimit = 4 << 20
	big := make([]byte, 512<<10)
	st.up = append(st.up, big...)
	st.down = append(st.down, big...)
	st.downNext = uint64(len(big))

	room := uint64(maxDownWindow)
	ack, _ := protocol.MarshalCBOR(protocol.TunnelAckItem{
		T: protocol.ItemTunnelAck, Task: tn.task[:], Stream: 1, Next: uint64(len(big)), Room: &room,
	})
	if _, err := s.Take(context.Background(), tn.session, ack); err != nil {
		t.Fatal(err)
	}
	st.down = consumeBytes(st.down, len(big), protocol.MaxTunnelData)
	if cap(st.up) != 0 || cap(st.down) != 0 {
		t.Fatalf("idle stream kept oversized buffers: up cap %d, down cap %d", cap(st.up), cap(st.down))
	}
}

// When a VPN link fails mid-write after popping closes/replies or advertising
// a reopened window, reconnecting resends the explicit Room and restores the
// unsent closes and replies.
func TestVPNReconnectResendsRoomAndRestoresControlItems(t *testing.T) {
	s := New(DefaultConfig(), nil, nil, nil, zap.NewNop())
	tid := uuid.New()
	tn := &tunnel{task: tid, session: uuid.New(), vpn: &vpnTunnel{text: []string{"10.0.0.0/24"}, clients: map[string]*VPNClient{}}}
	s.tunnels[tid] = tn
	c := &VPNClient{s: s, t: tn, legs: map[uint64]*vpnLeg{}, answers: map[uint64]protocol.TunnelReplyItem{}}
	tn.vpn.clients["inst"] = c

	g := &vpnLeg{c: c, id: 1, open: true, outLimit: vpnWindow, roomSaid: 0, roomSaidOK: true, ackDue: true,
		done: make(chan struct{}), inSignal: make(chan struct{}, 1), outSignal: make(chan struct{}, 1)}
	c.addLeg(g)
	c.closeLeg(2, protocol.TunnelCloseDone)

	// Link 1 fails on its first binary frame write.
	l1 := &failingVPNLink{failWrite: true, unblockRead: make(chan struct{})}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.Serve(l1)
	}()
	eventually(t, "link 1 fails write", func() bool { return l1.writes.Load() > 0 })
	close(l1.unblockRead)
	wg.Wait()

	// Link 2 reconnects and receives the restored close(2) and ack(1) with Room != nil.
	l2 := &failingVPNLink{frames: make(chan []byte, 4), unblockRead: make(chan struct{})}
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.Serve(l2)
	}()
	var frame []byte
	select {
	case frame = <-l2.frames:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for reconnect frame")
	}
	close(l2.unblockRead)
	wg.Wait()

	items, err := protocol.ReadVPNFrame(frame)
	if err != nil {
		t.Fatal(err)
	}
	sawClose2, sawRoom := false, false
	for _, raw := range items {
		switch protocol.ItemType(raw) {
		case protocol.ItemTunnelClose:
			var cl protocol.TunnelCloseItem
			if protocol.UnmarshalCBOR(raw, &cl) == nil && cl.Stream == 2 {
				sawClose2 = true
			}
		case protocol.ItemTunnelAck:
			var a protocol.TunnelAckItem
			if protocol.UnmarshalCBOR(raw, &a) == nil && a.Stream == 1 && a.Room != nil && *a.Room == vpnWindow {
				sawRoom = true
			}
		}
	}
	if !sawClose2 || !sawRoom {
		t.Fatalf("reconnect frame missing close2 (%v) or explicit room (%v)", sawClose2, sawRoom)
	}
}

type failingVPNLink struct {
	failWrite   bool
	writes      atomic.Int32
	frames      chan []byte
	unblockRead chan struct{}
}

func (l *failingVPNLink) Read() (bool, []byte, error) {
	<-l.unblockRead
	return false, nil, errors.New("eof")
}

func (l *failingVPNLink) Write(text bool, b []byte) error {
	l.writes.Add(1)
	if l.failWrite {
		return errors.New("broken pipe")
	}
	if !text && l.frames != nil {
		l.frames <- bytes.Clone(b)
	}
	return nil
}

func (l *failingVPNLink) Close(int, string) {
	select {
	case <-l.unblockRead:
	default:
	}
}
