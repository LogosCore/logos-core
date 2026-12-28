package minionfiles

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func newXfer() []byte {
	x := make([]byte, 16)
	_, _ = rand.Read(x)
	return x
}

func receiving(files *memFiles, taskID uuid.UUID) int {
	files.mu.Lock()
	defer files.mu.Unlock()
	n := 0
	for _, f := range files.files {
		if f.TaskID == taskID && f.State == models.MinionFileReceiving {
			n++
		}
	}
	return n
}

// A first chunk for a task that ended starts nothing: its end ended its
// transfers, and a new one would never end.
func TestTransferForEndedTaskRefused(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	s.tasks.(tasks)[taskID].State = models.MinionTaskCancelled
	body := []byte("late bytes")
	sum := sha256.Sum256(body)
	total := uint64(len(body))
	r, err := s.TakeChunk(context.Background(), session, protocol.ChunkItem{Xfer: newXfer(), Data: body, Total: &total,
		Task: taskID[:], Name: "/late", SHA256: sum[:]}, false)
	if err != nil || r.Code != protocol.ErrItemUnknownTask || r.Pass {
		t.Fatalf("a chunk for an ended task: %+v %v", r, err)
	}
	if len(files.files) != 0 || store.keys("") != 0 {
		t.Fatalf("kept: %d files, %d objects", len(files.files), store.keys(""))
	}
}

// A task has one file coming: a transfer the minion starts over ends the
// one before, chunks and all; the task's end ends every one still coming.
func TestTransfersOfOneTask(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	ctx := context.Background()
	total := uint64(100)
	for i := range 5 {
		if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: newXfer(), Data: make([]byte, 60), Total: &total,
			Task: taskID[:], Name: "/x"}, false); err != nil || r.Code != 0 {
			t.Fatalf("transfer %d: %+v %v", i, r, err)
		}
		time.Sleep(time.Millisecond)
	}
	if n := receiving(files, taskID); n != 1 || store.keys("staging/") != 1 {
		t.Fatalf("after 5 starts: %d coming, %d chunks kept", n, store.keys("staging/"))
	}
	// Ended while one comes (the repository's rows of an earlier
	// transfer, made by a core before this rule, ended too).
	files.mu.Lock()
	for _, f := range files.files {
		f.State = models.MinionFileReceiving
	}
	files.mu.Unlock()
	if err := s.AbortTask(ctx, taskID, "stopped"); err != nil {
		t.Fatal(err)
	}
	if n := receiving(files, taskID); n != 0 || store.keys("staging/") != 0 {
		t.Fatalf("after the task's end: %d coming, %d chunks kept", n, store.keys("staging/"))
	}
}

// gateStore holds the first Put of a 10-byte chunk at 0 until released.
type gateStore struct {
	*memStore
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

func (g *gateStore) Put(ctx context.Context, key string, body io.Reader, size int64, ct string) error {
	if size == 10 && strings.HasSuffix(key, "/00000000000000000000") {
		hold := false
		g.once.Do(func() { hold = true })
		if hold {
			close(g.entered)
			<-g.release
		}
	}
	return g.memStore.Put(ctx, key, body, size, ct)
}

// The same chunk sent twice at once, sized for two connections: the copy
// that comes second never writes over the one kept, and the file joins.
func TestChunkSentTwiceAtOnce(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	g := &gateStore{memStore: store, entered: make(chan struct{}), release: make(chan struct{})}
	s.store = g
	ctx := context.Background()
	body := []byte("0123456789abcdefghij")
	sum := sha256.Sum256(body)
	total := uint64(len(body))
	xfer := bytes.Repeat([]byte{9}, 16)
	first := protocol.ChunkItem{Xfer: xfer, Data: body[:10], Total: &total, Task: taskID[:], Name: "/x"}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = s.TakeChunk(ctx, session, first, false) }()
	<-g.entered
	go func() {
		defer wg.Done()
		smaller := first
		smaller.Data = body[:5]
		_, _ = s.TakeChunk(ctx, session, smaller, false)
	}()
	time.Sleep(50 * time.Millisecond)
	close(g.release)
	wg.Wait()
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	if _, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: uint64(f.Received), Data: body[f.Received:], SHA256: sum[:]}, false); err != nil {
		t.Fatal(err)
	}
	if got := waitAny(files, f.FileID); got.State != models.MinionFileComplete {
		t.Fatalf("the file: %s %s", got.State, got.Err)
	}
}

func waitAny(files *memFiles, id uuid.UUID) *models.MinionFile {
	for range 400 {
		f, _ := files.FindByID(context.Background(), id)
		if f != nil && f.State != models.MinionFileReceiving && f.State != models.MinionFileJoining {
			return f
		}
		time.Sleep(5 * time.Millisecond)
	}
	f, _ := files.FindByID(context.Background(), id)
	return f
}

// sizedStore records how files are put, and how many at once.
type sizedStore struct {
	*memStore
	mu        sync.Mutex
	sizes     map[string]int64
	streams   int
	now, most int
	slow      time.Duration
}

func (z *sizedStore) Put(ctx context.Context, key string, body io.Reader, size int64, ct string) error {
	if !strings.HasPrefix(key, "files/") {
		return z.memStore.Put(ctx, key, body, size, ct)
	}
	z.mu.Lock()
	z.sizes[key] = size
	z.now++
	z.most = max(z.most, z.now)
	z.mu.Unlock()
	time.Sleep(z.slow)
	err := z.memStore.Put(ctx, key, body, size, ct)
	z.mu.Lock()
	z.now--
	z.mu.Unlock()
	return err
}

func (z *sizedStore) PutStream(ctx context.Context, key string, body io.Reader, ct string) (int64, error) {
	z.mu.Lock()
	z.streams++
	z.mu.Unlock()
	return z.memStore.PutStream(ctx, key, body, ct)
}

// A join puts the file with its size known (one upload for a small file,
// never the buffer of an upload of unknown size), a few at once.
func TestJoinPutsWithSize(t *testing.T) {
	s, store, files, session, _ := setup(t)
	z := &sizedStore{memStore: store, sizes: map[string]int64{}, slow: 30 * time.Millisecond}
	s.store = z
	ctx := context.Background()
	ts := s.tasks.(tasks)
	var ids []uuid.UUID
	for range 2 * joinsAtOnce {
		id := uuid.New()
		ts[id] = &models.MinionTask{TaskID: id, SessionID: session.SessionID, OperationID: session.OperationID, Result: protocol.ResultFileDownload}
		body := []byte("a file of 21 bytes...")
		sum := sha256.Sum256(body)
		total := uint64(len(body))
		if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: newXfer(), Data: body, Total: &total, Task: id[:], Name: "/f",
			SHA256: sum[:]}, false); err != nil || r.Code != 0 {
			t.Fatalf("%+v %v", r, err)
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		f, _ := files.FindByTask(ctx, id)
		if got := waitAny(files, f.FileID); got.State != models.MinionFileComplete {
			t.Fatalf("%s %s", got.State, got.Err)
		}
		z.mu.Lock()
		size := z.sizes[objectKey(f.FileID)]
		z.mu.Unlock()
		if size != 21 {
			t.Fatalf("put with size %d", size)
		}
	}
	z.mu.Lock()
	streams, most := z.streams, z.most
	z.mu.Unlock()
	if streams != 0 || most > joinsAtOnce {
		t.Fatalf("%d puts of unknown size, %d joins at once", streams, most)
	}
	// The chunks were read by ranged reads alone: no Stat before each.
	store.mu.Lock()
	gets := store.gets
	store.mu.Unlock()
	if gets != 0 {
		t.Fatalf("%d whole reads", gets)
	}
}

// A chunk core sends a minion is one ranged read of it.
func TestReadChunkRanged(t *testing.T) {
	s, store, _, _, _ := setup(t)
	store.objects[objectKey(uuid.Nil)] = []byte("0123456789")
	got, err := s.ReadChunk(context.Background(), uuid.Nil, 3, 4)
	if err != nil || string(got) != "3456" || store.gets != 0 || store.ranges != 1 {
		t.Fatalf("%q %v: %d whole reads, %d ranged", got, err, store.gets, store.ranges)
	}
}

// countBus counts the task events published.
type countBus struct {
	eventbus.IEventBus
	n atomic.Int32
}

func (b *countBus) Publish(eventbus.Event) { b.n.Add(1) }

// A file's progress is news once a second at most while it comes: its
// first chunk, then a chunk in a new second, and its end always.
func TestProgressThrottled(t *testing.T) {
	s, _, _, session, taskID := setup(t)
	bus := &countBus{}
	s.bus = bus
	clock := time.Unix(1_800_000_000, 0)
	s.now = func() time.Time { return clock }
	ctx := context.Background()
	total := uint64(100)
	xfer := newXfer()
	for off := 0; off < 50; off += 5 {
		c := protocol.ChunkItem{Xfer: xfer, Off: uint64(off), Data: make([]byte, 5)}
		if off == 0 {
			c.Total, c.Task, c.Name = &total, taskID[:], "/x"
		}
		if r, err := s.TakeChunk(ctx, session, c, false); err != nil || r.Code != 0 {
			t.Fatalf("%+v %v", r, err)
		}
	}
	if n := bus.n.Load(); n != 1 {
		t.Fatalf("10 chunks in one second: %d events", n)
	}
	clock = clock.Add(time.Second)
	if _, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 50, Data: make([]byte, 5)}, false); err != nil {
		t.Fatal(err)
	}
	if n := bus.n.Load(); n != 2 {
		t.Fatalf("a chunk in the next second: %d events", n)
	}
}

// joinedStore joins the file the first time a reader opens one of its
// chunks: the chunk is gone by the time the reader reads it (a ranged read
// fails only then).
type joinedStore struct {
	*memStore
	files *memFiles
	once  sync.Once
}

func (j *joinedStore) GetRange(ctx context.Context, key string, off, n int64) (io.ReadCloser, error) {
	if strings.HasPrefix(key, "staging/") {
		j.once.Do(func() {
			j.files.mu.Lock()
			for _, f := range j.files.files {
				j.memStore.mu.Lock()
				j.memStore.objects[objectKey(f.FileID)] = []byte("hello, world")
				for k := range j.memStore.objects {
					if strings.HasPrefix(k, "staging/") {
						delete(j.memStore.objects, k)
					}
				}
				j.memStore.mu.Unlock()
				f.State = models.MinionFileComplete
			}
			j.files.mu.Unlock()
		})
	}
	return j.memStore.GetRange(ctx, key, off, n)
}

// A file joined between a reader's look at its chunk and its read: the
// reader opens the kept file instead.
func TestReadFromJoinedMeanwhile(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	s.store = &joinedStore{memStore: store, files: files}
	ctx := context.Background()
	total := uint64(12)
	xfer := newXfer()
	if _, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Data: []byte("hello, "), Total: &total, Task: taskID[:]}, false); err != nil {
		t.Fatal(err)
	}
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	r := s.ReadFrom(ctx, f.FileID, 2, true)
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "llo, world" {
		t.Fatalf("%q %v", got, err)
	}
}

// A mass_file_download task may send many files: completed files stay kept
// when later transfers start or when the task is aborted; restarting an
// in-flight path cancels only that path's receiving transfer.
func TestMassFileDownloadMultiFile(t *testing.T) {
	s, _, files, session, _ := setup(t)
	ctx := context.Background()
	taskID := uuid.New()
	s.tasks.(tasks)[taskID] = &models.MinionTask{
		TaskID: taskID, SessionID: session.SessionID, OperationID: session.OperationID,
		Result: protocol.ResultMassFileDownload,
	}
	var keptMu sync.Mutex
	kept := map[string]int{}
	s.OnFileKept(func(_ context.Context, f models.MinionFile) {
		keptMu.Lock()
		kept[f.Name]++
		keptMu.Unlock()
	})

	// File 1: single-chunk complete.
	b1 := []byte("first file")
	sum1 := sha256.Sum256(b1)
	tot1 := uint64(len(b1))
	x1 := newXfer()
	if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: x1, Data: b1, Total: &tot1, Task: taskID[:], Name: "/a/1.txt", SHA256: sum1[:]}, false); err != nil || r.Code != 0 {
		t.Fatalf("file 1: %+v %v", r, err)
	}

	// File 2: two-chunk complete.
	b2 := []byte("second file body")
	sum2 := sha256.Sum256(b2)
	tot2 := uint64(len(b2))
	x2 := newXfer()
	if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: x2, Data: b2[:6], Total: &tot2, Task: taskID[:], Name: "/a/2.txt"}, false); err != nil || r.Code != 0 {
		t.Fatalf("file 2 chunk 0: %+v %v", r, err)
	}
	if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: x2, Off: 6, Data: b2[6:], SHA256: sum2[:]}, false); err != nil || r.Code != 0 {
		t.Fatalf("file 2 chunk 1: %+v %v", r, err)
	}
	f2, _ := files.FindByXfer(ctx, session.SessionID, x2)
	if got := waitAny(files, f2.FileID); got.State != models.MinionFileComplete {
		t.Fatalf("file 2 state: %s %s", got.State, got.Err)
	}

	// File 3: started, then restarted with a new xfer for the same path.
	tot3 := uint64(20)
	x3old := newXfer()
	if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: x3old, Data: []byte("part"), Total: &tot3, Task: taskID[:], Name: "/a/3.txt"}, false); err != nil || r.Code != 0 {
		t.Fatalf("file 3 old: %+v %v", r, err)
	}
	x3new := newXfer()
	if r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: x3new, Data: []byte("part"), Total: &tot3, Task: taskID[:], Name: "/a/3.txt"}, false); err != nil || r.Code != 0 {
		t.Fatalf("file 3 new: %+v %v", r, err)
	}
	old3, _ := files.FindByXfer(ctx, session.SessionID, x3old)
	if old3.State != models.MinionFileCancelled {
		t.Fatalf("restarted path did not cancel stale receiving transfer: %s", old3.State)
	}

	// Aborting the task cancels only the still-receiving transfer (x3new) and preserves complete files (x1, x2).
	if err := s.AbortTask(ctx, taskID, "stopped"); err != nil {
		t.Fatal(err)
	}
	f1, _ := files.FindByXfer(ctx, session.SessionID, x1)
	f2After, _ := files.FindByXfer(ctx, session.SessionID, x2)
	new3, _ := files.FindByXfer(ctx, session.SessionID, x3new)
	if f1.State != models.MinionFileComplete || f2After.State != models.MinionFileComplete || new3.State != models.MinionFileCancelled {
		t.Fatalf("states after abort: f1=%s f2=%s f3=%s", f1.State, f2After.State, new3.State)
	}
	s.Stop()
	keptMu.Lock()
	defer keptMu.Unlock()
	if kept["/a/1.txt"] != 1 || kept["/a/2.txt"] != 1 || kept["/a/3.txt"] != 0 {
		t.Fatalf("OnFileKept calls: %v", kept)
	}
}
