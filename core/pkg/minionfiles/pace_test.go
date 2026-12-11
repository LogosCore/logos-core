package minionfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// A capped download where core keeps the cap (hold: a bind-call page): a
// chunk's ack waits until its bucket holds one again, and core owes it from
// then, with the chunk's ctx, until it says it went. A chunk the bucket
// holds is acked at once, and the last chunk's always is.
func TestCappedDownloadHoldsItsAck(t *testing.T) {
	// A service of its own: setup's takes 100 bytes at most, under the
	// least chunk of a capped transfer.
	store := &memStore{objects: map[string][]byte{}}
	files := &memFiles{files: map[uuid.UUID]*models.MinionFile{}}
	session := &models.MinionSession{SessionID: uuid.New(), OperationID: uuid.New()}
	taskID := uuid.New()
	ts := tasks{taskID: {TaskID: taskID, SessionID: session.SessionID, OperationID: session.OperationID, Result: protocol.ResultFileDownload}}
	s := NewService(files, ts, store, nil, Config{MaxSize: 1 << 20, IdleAfter: time.Hour, SweepEvery: time.Hour}, zap.NewNop())
	ctx := context.Background()
	start := time.Now().UTC()
	now := start
	s.now = func() time.Time { return now }
	ts[taskID].MaxRate = 1 << 16 // 64 KiB a second
	xfer, chunkCtx := newXfer(), []byte("path=/var/www/big.bin")
	const chunk = 1 << 16
	total := uint64(3*chunk + 4096)
	sum := sha256.Sum256(make([]byte, total)) // of the file: zeros, as its chunks are
	take := func(off uint64, n int) Reply {
		t.Helper()
		c := protocol.ChunkItem{Xfer: xfer, Off: off, Data: make([]byte, n), Ctx: chunkCtx}
		if off == 0 {
			c.Total, c.Task, c.Name = &total, taskID[:], "/var/www/big.bin"
		}
		if off+uint64(n) == total {
			c.SHA256 = sum[:]
		}
		r, err := s.TakeChunk(ctx, session, c, true)
		if err != nil || r.Code != 0 {
			t.Fatalf("chunk at %d: %+v %v", off, r, err)
		}
		return r
	}
	owed := func() ([]Owed, time.Duration) {
		t.Helper()
		out, wait, err := s.PacedAcks(ctx, session, now)
		if err != nil {
			t.Fatal(err)
		}
		return out, wait
	}

	// The first chunk goes unasked, from a full bucket, which it empties:
	// its ack waits a second, and is owed from then. The file began with its
	// task's cap, and keeps its bucket.
	if r := take(0, chunk); r.Next != chunk || r.Wait != time.Second {
		t.Fatalf("the first chunk: %+v", r)
	}
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	if f.MaxRate != 1<<16 || f.PaceFullAt == nil || !f.PaceFullAt.Equal(start.Add(time.Second)) ||
		f.PaceDueAt == nil || !f.PaceDueAt.Equal(start.Add(time.Second)) || !bytes.Equal(f.Ctx, chunkCtx) {
		t.Fatalf("after the first chunk: rate %d, full %v, due %v", f.MaxRate, f.PaceFullAt, f.PaceDueAt)
	}
	if out, wait := owed(); len(out) != 0 || wait != time.Second {
		t.Fatalf("owed %v in %s", out, wait)
	}

	// A chunk that comes before the bucket holds one (a page that did not
	// wait): kept, the file moves on, and its ack waits until the bucket is
	// full again, owing what the chunk took besides.
	now = start.Add(100 * time.Millisecond)
	r := take(chunk, chunk)
	if r.Next != 2*chunk || r.Wait < 1899*time.Millisecond || r.Wait > 1901*time.Millisecond {
		t.Fatalf("too soon: %+v", r)
	}
	if out, wait := owed(); len(out) != 0 || wait < 1899*time.Millisecond || wait > 1901*time.Millisecond {
		t.Fatalf("before it is due: %v owed, %s", out, wait)
	}
	// Due: the ack says where to go on from, with the chunk's ctx. Owed
	// until it went; then not, though the file still comes.
	now = now.Add(r.Wait)
	out, wait := owed()
	if len(out) != 1 || wait != 0 || !bytes.Equal(out[0].Xfer, xfer) || out[0].FileID != f.FileID || out[0].Ack.Hold ||
		out[0].Ack.Next == nil || *out[0].Ack.Next != 2*chunk || !bytes.Equal(out[0].Ack.Ctx, chunkCtx) {
		t.Fatalf("due: %+v, in %s", out, wait)
	}
	if err := s.AckWent(ctx, out[0].FileID); err != nil {
		t.Fatal(err)
	}
	if out, wait = owed(); len(out) != 0 || wait != 0 {
		t.Fatalf("after the ack went: %v owed, in %s", out, wait)
	}

	// The bucket is full: a small chunk leaves it holding another, whose
	// ack goes at once, though nothing is owed. The last chunk's ack never
	// waits, though the bucket is short.
	if r := take(2*chunk, 4096); r.Next != 2*chunk+4096 || r.Wait != 0 {
		t.Fatalf("a small chunk from a full bucket: %+v", r)
	}
	if out, _ := owed(); len(out) != 0 {
		t.Fatalf("a chunk acked at once is owed: %v", out)
	}
	if r := take(2*chunk+4096, chunk); r.Next != int64(total) || r.Wait != 0 {
		t.Fatalf("the last chunk: %+v", r)
	}
	if out, _ := owed(); len(out) != 0 {
		t.Fatalf("the last chunk's ack owed: %v", out)
	}
	if f := waitState(t, files, f.FileID, models.MinionFileComplete); f.Received != int64(total) {
		t.Fatalf("kept %+v", f)
	}
}

// A file without a cap is answered at once with hold too, and nothing is
// ever owed for it: hold is for a capped transfer alone.
func TestUncappedDownloadIsNeverHeld(t *testing.T) {
	s, _, files, session, taskID := setup(t)
	ctx := context.Background()
	body := []byte("a small file")
	sum := sha256.Sum256(body)
	total := uint64(len(body))
	r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: newXfer(), Data: body, Total: &total, Task: taskID[:],
		Name: "/a", SHA256: sum[:], Ctx: []byte("where")}, true)
	if err != nil || r.Next != int64(total) || r.Wait != 0 {
		t.Fatalf("an uncapped file's chunk with hold: %+v %v", r, err)
	}
	// One that is not the last, so that it could wait.
	total = uint64(len(body) + 10)
	r, err = s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: newXfer(), Data: body, Total: &total, Task: taskID[:], Name: "/b"}, true)
	if err != nil || r.Next != int64(len(body)) || r.Wait != 0 {
		t.Fatalf("an uncapped file's first chunk with hold: %+v %v", r, err)
	}
	if capped, err := files.CappedReceiving(ctx, session.SessionID); err != nil || len(capped) != 0 {
		t.Fatalf("capped: %v %v", capped, err)
	}
	if out, wait, err := s.PacedAcks(ctx, session, time.Now()); err != nil || len(out) != 0 || wait != 0 {
		t.Fatalf("owed: %v, %s, %v", out, wait, err)
	}
}
