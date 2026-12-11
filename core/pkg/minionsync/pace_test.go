package minionsync

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func chunkOf(t *testing.T, msg protocol.CoreMessage) protocol.ChunkItem {
	t.Helper()
	got := itemsOf(msg, protocol.ItemChunk)
	var c protocol.ChunkItem
	if len(got) != 1 || protocol.UnmarshalCBOR(got[0], &c) != nil {
		t.Fatalf("no chunk in %d items", len(msg.Items))
	}
	return c
}

func ackOf(t *testing.T, msg protocol.CoreMessage) protocol.AckItem {
	t.Helper()
	got := itemsOf(msg, protocol.ItemAck)
	var a protocol.AckItem
	if len(got) != 1 || protocol.UnmarshalCBOR(got[0], &a) != nil {
		t.Fatalf("no ack in %d items", len(msg.Items))
	}
	return a
}

func pullItem(next uint64, x, ctx []byte) protocol.AckItem {
	return protocol.AckItem{T: protocol.ItemAck, Xfer: x, Next: &next, Ctx: ctx}
}

// addUpload is a running task of sid whose file goes to its minion in
// transfer xfer, in files, with a cap of rate (0 for none): the task and
// the file's bytes.
func addUpload(t *testing.T, r *rig, tasks *fakeTasks, sid uuid.UUID, rate int64, size int) (*models.MinionTask, []byte) {
	t.Helper()
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}}
	if r.svc.files != nil {
		files = r.svc.files.(*fakeFiles)
	}
	body := make([]byte, size)
	_, _ = rand.Read(body)
	fileID, xfer := uuid.New(), bytes.Repeat([]byte{byte(len(tasks.rows) + 7)}, 16)
	files.bodies[fileID] = body
	sum := sha256.Sum256(body)
	task := &models.MinionTask{TaskID: uuid.New(), SessionID: sid, OperationID: r.build.OperationID,
		Command: "upload", Result: protocol.ResultFileUpload, State: models.MinionTaskRunning, MaxRate: rate,
		Upload: &models.MinionTaskUpload{FileID: fileID, Name: "a.bin", Size: int64(size), SHA256: sum[:], Xfer: xfer}}
	tasks.rows = append(tasks.rows, *task)
	r.svc.WithFiles(files)
	return task, body
}

// A capped upload goes in chunks of a second's worth of its cap, 4 KiB at
// least and a full one at most. Where a minion waits in its exchange it
// keeps the cap itself: every pull is answered at once, as fast as it asks.
func TestUploadPullCapped(t *testing.T) {
	for _, tc := range []struct {
		rate  int64
		chunk int
	}{
		{1 << 16, 1 << 16}, {1000, models.MinChunk}, {1 << 40, protocol.MaxChunkData},
	} {
		r := newRig(t)
		sid, tasks := openSession(t, r)
		const size = 5*protocol.MaxChunkData + 333
		task, body := addUpload(t, r, tasks, sid, tc.rate, size)
		var got []byte
		for next := uint64(0); next < size; {
			reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), pullItem(next, task.Upload.Xfer, nil))
			if err != nil {
				t.Fatal(err)
			}
			c := chunkOf(t, r.openUnder(t, sid, r.keys, reply))
			if want := min(tc.chunk, size-int(next)); c.Off != next || len(c.Data) != want {
				t.Fatalf("rate %d: a chunk of %d bytes at %d, want %d", tc.rate, len(c.Data), c.Off, want)
			}
			got, next = append(got, c.Data...), next+uint64(len(c.Data))
		}
		if !bytes.Equal(got, body) {
			t.Fatalf("rate %d: not the file", tc.rate)
		}
	}
}

// A capped upload to a page core calls, which can wait in no call: there
// core keeps the cap. The first pull is answered; one that comes before the
// bucket holds a chunk again gets a hold, as a stream's pull does; once it
// holds one, a call carries an ack without hold, which has the page ask
// again. No such ack before the page's first pull, in a message that answers
// the pull itself, or for an upload without a cap.
func TestCallHoldsACappedUpload(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	session, err := r.sessions.FindBySessionID(context.Background(), sid)
	if err != nil {
		t.Fatal(err)
	}
	const rate = 1 << 16
	capped, _ := addUpload(t, r, tasks, sid, rate, 4*rate+100)
	xfer := capped.Upload.Xfer
	plain, _ := addUpload(t, r, tasks, sid, 0, protocol.MaxChunkData+100)
	addUpload(t, r, tasks, sid, rate, 4*rate) // one its page never pulled
	start := time.Now().UTC()
	now := start
	r.svc.now = func() time.Time { return now }

	// call is one message of the page's, answered as a call answers it.
	call := func(items ...any) protocol.CoreMessage {
		t.Helper()
		msg := protocol.MinionMessage{V: protocol.MinionMessageV3, ID: protocol.NewMessageID()}
		for _, it := range items {
			raw, err := protocol.MarshalCBOR(it)
			if err != nil {
				t.Fatal(err)
			}
			msg.Items = append(msg.Items, raw)
		}
		reply, err := r.svc.underSession(context.Background(), session, r.peer, msg, nil, pathCall)
		if err != nil {
			t.Fatal(err)
		}
		return protocol.CoreMessage{Items: reply}
	}
	// carries is what a call core starts has for the session's transfers
	// (bindItems, without its tasks).
	carries := func(answered map[string]bool) ([]protocol.AckItem, bool) {
		t.Helper()
		o, err := r.svc.outbox(context.Background(), session, delivery{paced: true, answered: answered, room: roomFor(planLimit(session), nil)})
		if err != nil {
			t.Fatal(err)
		}
		var acks []protocol.AckItem
		for _, raw := range o.items {
			if protocol.ItemType(raw) != protocol.ItemAck {
				continue
			}
			var a protocol.AckItem
			if protocol.UnmarshalCBOR(raw, &a) != nil {
				t.Fatalf("an ack that does not read: %x", raw)
			}
			acks = append(acks, a)
		}
		return acks, o.going
	}
	// has is the capped upload's record, as the service left it.
	has := func() *models.MinionTaskUpload {
		for i := range tasks.rows {
			if u := tasks.rows[i].Upload; u != nil && bytes.Equal(u.Xfer, xfer) {
				return u
			}
		}
		t.Fatal("no such upload")
		return nil
	}

	// The first pull, from a full bucket: a chunk of a second's worth.
	first := chunkOf(t, call(pullItem(0, xfer, nil)))
	if up := has(); first.Off != 0 || len(first.Data) != rate || up.PaceFullAt == nil || !up.PaceFullAt.Equal(start.Add(time.Second)) {
		t.Fatalf("first: off %d, %d bytes, full at %v", first.Off, len(first.Data), up.PaceFullAt)
	}
	// The next at once: a hold that says where to go on from, with the pull's
	// ctx back; nothing is sent. The pull is the minion's progress all the
	// same, and its ctx is kept for the ack to come.
	if a := ackOf(t, call(pullItem(rate, xfer, []byte("dest=/var/www/a.bin")))); !a.Hold || *a.Next != rate || string(a.Ctx) != "dest=/var/www/a.bin" {
		t.Fatalf("too soon: %+v", a)
	}
	if up := has(); up.Acked != rate || string(up.Ctx) != "dest=/var/www/a.bin" {
		t.Fatalf("after the held pull: acked %d, ctx %q", up.Acked, up.Ctx)
	}
	// Before the bucket holds a chunk, a call carries nothing that has the
	// page ask again...
	if acks, going := carries(nil); len(acks) != 0 || going {
		t.Fatalf("before it is due: %+v, going %v", acks, going)
	}
	// ...and a second later an ack without hold, with the pull's ctx: the
	// page asks again.
	now = start.Add(time.Second)
	acks, going := carries(nil)
	if len(acks) != 1 || acks[0].Hold || !bytes.Equal(acks[0].Xfer, xfer) || *acks[0].Next != rate || string(acks[0].Ctx) != "dest=/var/www/a.bin" || !going {
		t.Fatalf("due: %+v, going %v", acks, going)
	}
	// But not in a message that answers the pull itself.
	if acks, _ := carries(map[string]bool{string(xfer): true}); len(acks) != 0 {
		t.Fatalf("answered in the message: %+v", acks)
	}
	// Asked, it goes: the next chunk. The pull after it is held again.
	if c := chunkOf(t, call(pullItem(rate, xfer, nil))); c.Off != rate || len(c.Data) != rate {
		t.Fatalf("second: off %d, %d bytes", c.Off, len(c.Data))
	}
	if a := ackOf(t, call(pullItem(2*rate, xfer, nil))); !a.Hold || *a.Next != 2*rate {
		t.Fatalf("the pull after it: %+v", a)
	}
	// A second later, this transfer's ack alone: never for an upload its
	// page has not pulled yet...
	now = now.Add(time.Second)
	if acks, _ := carries(nil); len(acks) != 1 || !bytes.Equal(acks[0].Xfer, xfer) || *acks[0].Next != 2*rate {
		t.Fatalf("due again: %+v", acks)
	}
	// ...nor for one without a cap, which goes in full chunks on a call too.
	if c := chunkOf(t, call(pullItem(0, plain.Upload.Xfer, nil))); c.Off != 0 || len(c.Data) != protocol.MaxChunkData {
		t.Fatalf("uncapped: off %d, %d bytes", c.Off, len(c.Data))
	}
	if acks, _ := carries(nil); len(acks) != 1 || !bytes.Equal(acks[0].Xfer, xfer) {
		t.Fatalf("an ack for an uncapped upload: %+v", acks)
	}
}

// pacedFiles is a capped download as the files service keeps it where core
// keeps the cap (minionfiles, hold): a chunk taken with hold is kept, and
// its ack is owed wait later, until it says it went.
type pacedFiles struct {
	fakeFiles
	mu    sync.Mutex
	xfer  []byte
	wait  time.Duration
	total uint64
	next  uint64
	due   *time.Time
	took  []time.Time
}

func (f *pacedFiles) TakeChunk(_ context.Context, _ *models.MinionSession, c protocol.ChunkItem, hold bool) (minionfiles.Reply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.took = append(f.took, time.Now())
	if c.Off != f.next {
		return minionfiles.Reply{Next: int64(f.next)}, nil
	}
	f.next += uint64(len(c.Data))
	if !hold || f.next >= f.total {
		f.due = nil
		return minionfiles.Reply{Next: int64(f.next)}, nil
	}
	due := time.Now().Add(f.wait)
	f.due = &due
	return minionfiles.Reply{Next: int64(f.next), Wait: f.wait}, nil
}

func (f *pacedFiles) PacedAcks(_ context.Context, _ *models.MinionSession, now time.Time) ([]minionfiles.Owed, time.Duration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.due == nil {
		return nil, 0, nil
	}
	if f.due.After(now) {
		return nil, f.due.Sub(now), nil
	}
	next := f.next
	fileID := uuid.New()
	return []minionfiles.Owed{{FileID: fileID, Xfer: f.xfer,
		Ack: protocol.AckItem{T: protocol.ItemAck, Xfer: f.xfer, Next: &next, Ctx: []byte("path=/var/www/big.bin")}}}, 0, nil
}

func (f *pacedFiles) AckWent(context.Context, uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.due = nil
	return nil
}

func (f *pacedFiles) taken() (uint64, []time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.next, append([]time.Time(nil), f.took...)
}

// A capped download from a page core calls, which can wait in no call:
// core keeps the cap. A chunk is kept, and its ack waits; core calls the
// page again when the ack is due, and the page sends its next chunk then,
// with the chunk's ctx back: no chunk comes sooner than the cap allows.
func TestBindCappedDownloadIsPaced(t *testing.T) {
	b := newBindRig(t, true)
	if _, err := b.svc.CheckTarget(context.Background(), b.target); err != nil {
		t.Fatal(err)
	}
	const total = 8
	xfer, task := bytes.Repeat([]byte{7}, 16), bytes.Repeat([]byte{8}, 16)
	files := &pacedFiles{wait: 20 * time.Millisecond, total: total, xfer: xfer}
	b.svc.WithFiles(files)
	var badCtx []string
	b.page.more = func(msg protocol.CoreMessage) []any {
		next := uint64(0)
		started := false
		for _, raw := range itemsOfCore(msg, protocol.ItemAck) {
			var a protocol.AckItem
			_ = protocol.UnmarshalCBOR(raw, &a)
			if !bytes.Equal(a.Xfer, xfer) {
				continue
			}
			started, next = true, *a.Next
			if string(a.Ctx) != "path=/var/www/big.bin" {
				badCtx = append(badCtx, string(a.Ctx))
			}
		}
		if started && next >= total {
			return nil // all there: the page would end its task
		}
		c := protocol.ChunkItem{T: protocol.ItemChunk, Xfer: xfer, Off: next, Data: []byte{byte(next)}, Ctx: []byte("path=/var/www/big.bin")}
		if next == 0 {
			sz := uint64(total)
			c.Total, c.Task, c.Name = &sz, task, "/var/www/big.bin"
		}
		return []any{c}
	}
	before := b.page.callCount()
	if _, err := b.svc.CheckTarget(context.Background(), b.target); err != nil {
		t.Fatal(err)
	}
	// The calls go on for as long as the file takes, on their own.
	deadline := time.Now().Add(5 * time.Second)
	for got, _ := files.taken(); got < total && time.Now().Before(deadline); got, _ = files.taken() {
		time.Sleep(10 * time.Millisecond)
	}
	got, took := files.taken()
	if got != total {
		t.Fatalf("core has %d of %d bytes", got, total)
	}
	// A chunk a call, none sooner than the cap allows after the one before.
	for i := 1; i < len(took); i++ {
		if gap := took[i].Sub(took[i-1]); gap < 15*time.Millisecond {
			t.Fatalf("chunk %d came %s after the one before (of %d chunks)", i+1, gap, len(took))
		}
	}
	if n := b.page.callCount() - before; n != total+1 {
		t.Fatalf("%d calls for %d chunks", n, total)
	}
	if len(badCtx) > 0 {
		t.Fatalf("acks without the chunk's ctx: %q", badCtx)
	}
	// All there: nothing is due, and no call comes.
	n := b.page.callCount()
	time.Sleep(4 * bindPaceDelay)
	if b.page.callCount() != n {
		t.Fatalf("%d calls after the file", b.page.callCount()-n)
	}
}

// A capped upload to a page core calls: core keeps the cap. A pull that
// comes before the bucket holds a chunk gets a hold; when it does, the page
// is called again with an ack that has it ask, and the chunk follows: none
// comes sooner than the cap allows.
func TestBindCappedUploadIsPaced(t *testing.T) {
	b := newBindRig(t, true)
	tg, err := b.svc.CheckTarget(context.Background(), b.target)
	if err != nil || tg.SessionID == nil {
		t.Fatalf("%+v %v", tg, err)
	}
	// Past a full chunk in a quarter second: full chunks, 250 ms apart at
	// the cap.
	const rate, chunks = 2 << 20, 3
	task, _ := addUpload(t, b.rig, b.tasks, *tg.SessionID, rate, chunks*protocol.MaxChunkData)
	xfer, size := task.Upload.Xfer, uint64(task.Upload.Size)
	ask := func(next uint64) []any {
		return []any{protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &next, Ctx: []byte("dest=/var/www/a.bin")}}
	}
	// The page: it pulls when a call finds it with the file to take, again
	// at once after each chunk (the last ask says it has it all), and when
	// an ack without hold says it may. A hold it waits out.
	started, asks, holds := false, 0, 0
	var came []time.Time
	b.page.more = func(msg protocol.CoreMessage) []any {
		for _, raw := range itemsOfCore(msg, protocol.ItemChunk) {
			var c protocol.ChunkItem
			if protocol.UnmarshalCBOR(raw, &c) == nil && bytes.Equal(c.Xfer, xfer) {
				came, asks = append(came, time.Now()), asks+1
				return ask(c.Off + uint64(len(c.Data)))
			}
		}
		for _, raw := range itemsOfCore(msg, protocol.ItemAck) {
			var a protocol.AckItem
			if protocol.UnmarshalCBOR(raw, &a) != nil || !bytes.Equal(a.Xfer, xfer) {
				continue
			}
			if a.Hold {
				holds++
				return nil // waits to be told
			}
			if *a.Next >= size {
				return nil // it has it all
			}
			asks++
			return ask(*a.Next)
		}
		if started {
			return nil
		}
		started, asks = true, asks+1
		return ask(0)
	}
	before := b.page.callCount()
	if _, err := b.svc.CheckTarget(context.Background(), b.target); err != nil {
		t.Fatal(err)
	}
	// The calls go on for as long as the file takes, on their own.
	acked := func() int64 {
		b.tasks.mu.Lock()
		defer b.tasks.mu.Unlock()
		return b.tasks.find(task.TaskID).Upload.Acked
	}
	deadline := time.Now().Add(5 * time.Second)
	for acked() < int64(size) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := acked(); got != int64(size) {
		t.Fatalf("the page has %d of %d bytes after %d calls", got, size, b.page.callCount()-before)
	}
	// Full chunks, none sooner than the cap allows; held between them,
	// then told to ask.
	b.page.mu.Lock()
	spaced, cameCount := len(came) == chunks, len(came)
	for i := 1; i < len(came) && spaced; i++ {
		spaced = came[i].Sub(came[i-1]) >= 150*time.Millisecond
	}
	nAsks, nHolds := asks, holds
	b.page.mu.Unlock()
	if !spaced {
		t.Fatalf("%d chunks came %v apart", cameCount, came)
	}
	if nAsks <= chunks || nHolds == 0 {
		t.Fatalf("%d asks, %d holds", nAsks, nHolds)
	}
	// It has it all: nothing is due, and no call comes.
	n := b.page.callCount()
	time.Sleep(4 * bindPaceDelay)
	if b.page.callCount() != n {
		t.Fatalf("%d calls after the file", b.page.callCount()-n)
	}
}
