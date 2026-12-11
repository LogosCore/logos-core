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
	"github.com/logoscore/logos-core/core/pkg/minionstreams"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// countStreams counts the chunks the streams service is asked about,
// handling them when handle says, and answers a stream's pulls with pull.
type countStreams struct {
	fakeStreams
	mu     sync.Mutex
	chunks int
	handle bool
	pull   func(next int64, room int) (*protocol.ChunkItem, *protocol.AckItem, error)
}

func (f *countStreams) TakeChunk(_ context.Context, _ *models.MinionSession, c protocol.ChunkItem) (minionstreams.Reply, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks++
	if !f.handle {
		return minionstreams.Reply{}, false, nil
	}
	next := c.Off + uint64(len(c.Data))
	return minionstreams.Reply{Ack: &protocol.AckItem{T: protocol.ItemAck, Xfer: c.Xfer, Next: &next}}, true, nil
}

func (f *countStreams) Pull(_ context.Context, _ *models.MinionTask, next int64, room int) (*protocol.ChunkItem, *protocol.AckItem, error) {
	return f.pull(next, room)
}

// passFiles passes every chunk on (a stream's), refusing it unknown_task
// if no one takes it.
type passFiles struct{ fakeFiles }

func (f *passFiles) TakeChunk(context.Context, *models.MinionSession, protocol.ChunkItem, bool) (minionfiles.Reply, error) {
	return minionfiles.Reply{Pass: true, Code: protocol.ErrItemUnknownTask, Msg: "no such transfer: send it from 0"}, nil
}

func errOf(t *testing.T, msg protocol.CoreMessage) protocol.ErrItem {
	t.Helper()
	var e protocol.ErrItem
	got := itemsOf(msg, protocol.ItemErr)
	if len(got) != 1 || protocol.UnmarshalCBOR(got[0], &e) != nil {
		t.Fatalf("no err in %d items", len(msg.Items))
	}
	return e
}

// A download's chunks go to the files service alone: no look for a stream
// first. One the files service passes on (a stream's) goes to the streams
// service; one no one takes is unknown_task.
func TestChunkRouting(t *testing.T) {
	r := newRig(t)
	sid, _ := openSession(t, r)
	files := &chunkFiles{}
	streams := &countStreams{}
	r.svc.WithFiles(files).WithStreams(streams)
	send := func(items ...any) protocol.CoreMessage {
		t.Helper()
		reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), items...)
		if err != nil || reply == nil {
			t.Fatalf("%v", err)
		}
		return r.openUnder(t, sid, r.keys, reply)
	}
	total, task, xfer := uint64(20), uuid.New(), bytes.Repeat([]byte{5}, 16)
	send(protocol.ChunkItem{T: protocol.ItemChunk, Xfer: xfer, Data: make([]byte, 10), Total: &total, Task: task[:]})
	send(protocol.ChunkItem{T: protocol.ItemChunk, Xfer: xfer, Off: 10, Data: make([]byte, 10)})
	if files.next != 20 || streams.chunks != 0 {
		t.Fatalf("a download: files at %d, the streams asked %d times", files.next, streams.chunks)
	}

	r.svc.WithFiles(&passFiles{})
	if e := errOf(t, send(protocol.ChunkItem{T: protocol.ItemChunk, Xfer: xfer, Off: 10, Data: make([]byte, 10)})); e.Code != protocol.ErrItemUnknownTask ||
		streams.chunks != 1 {
		t.Fatalf("no one's: %+v, the streams asked %d times", e, streams.chunks)
	}
	streams.handle = true
	msg := send(protocol.ChunkItem{T: protocol.ItemChunk, Xfer: xfer, Off: 10, Data: make([]byte, 10)})
	acks := itemsOf(msg, protocol.ItemAck)
	var a protocol.AckItem
	if len(acks) != 1 || protocol.UnmarshalCBOR(acks[0], &a) != nil || *a.Next != 20 || len(itemsOf(msg, protocol.ItemErr)) != 0 {
		t.Fatalf("a stream's: %d acks, %d items", len(acks), len(msg.Items))
	}
}

// A minion streamed a file to asks from before what core still has: an err
// saying so, and how far it had the file stays where it was.
func TestUploadStreamAskFromGone(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	streams := &countStreams{pull: func(next int64, _ int) (*protocol.ChunkItem, *protocol.AckItem, error) {
		return nil, nil, &minionstreams.GoneError{From: next}
	}}
	r.svc.WithFiles(&fakeFiles{}).WithStreams(streams)
	taskID, xfer := uuid.New(), bytes.Repeat([]byte{7}, 16)
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "upload", Result: protocol.ResultFileUpload, State: models.MinionTaskRunning,
		Upload: &models.MinionTaskUpload{Name: "big.iso", Xfer: xfer, Stream: true, Sized: true, Size: 4 << 20, Received: 2 << 20,
			Acked: 1 << 20, FirstAckAt: ptrNow()}})
	next := uint64(0)
	reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &next})
	if err != nil {
		t.Fatal(err)
	}
	e := errOf(t, r.openUnder(t, sid, r.keys, reply))
	if e.Code != protocol.ErrItemBadMessage || e.Msg != "core no longer has the bytes from 0" {
		t.Fatalf("err %+v", e)
	}
	if acked := tasks.find(taskID).Upload.Acked; acked != 1<<20 {
		t.Fatalf("acked moved back to %d", acked)
	}
}

// Over a connection whose messages carry less than the least worth sending
// elsewhere, a task file still goes: in chunks of what its messages have.
func TestUploadSmallConnection(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	r.sessionRow(t, sid).ConnMaxMessage = 2048
	body := make([]byte, 10_000)
	_, _ = rand.Read(body)
	sum := sha256.Sum256(body)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}}
	r.svc.WithFiles(files)
	fileID, taskID, xfer := uuid.New(), uuid.New(), bytes.Repeat([]byte{7}, 16)
	files.bodies[fileID] = body
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "upload", Result: protocol.ResultFileUpload, State: models.MinionTaskRunning,
		Upload: &models.MinionTaskUpload{FileID: fileID, Name: "a.bin", Size: int64(len(body)), SHA256: sum[:], Xfer: xfer}})
	var got []byte
	for i := 0; len(got) < len(body); i++ {
		if i > 100 {
			t.Fatalf("stuck at %d", len(got))
		}
		next := uint64(len(got))
		reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &next})
		if err != nil || reply == nil {
			t.Fatalf("ask at %d: %v", next, err)
		}
		chunks := itemsOf(r.openUnder(t, sid, r.keys, reply), protocol.ItemChunk)
		var c protocol.ChunkItem
		if len(chunks) != 1 || protocol.UnmarshalCBOR(chunks[0], &c) != nil || c.Off != next {
			t.Fatalf("ask at %d: %d chunks", next, len(chunks))
		}
		got = append(got, c.Data...)
	}
	if !bytes.Equal(got, body) {
		t.Fatal("not the file")
	}
}

func ptrNow() *time.Time {
	now := time.Now().UTC()
	return &now
}
