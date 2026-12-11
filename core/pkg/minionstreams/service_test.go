package minionstreams

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// memBuf is the buffer in memory.
type memBuf struct {
	mu sync.Mutex
	m  map[string]string
}

func (b *memBuf) IsEnabled() bool { return true }
func (b *memBuf) Get(_ context.Context, k string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.m[k], nil
}
func (b *memBuf) Set(_ context.Context, k string, v interface{}, _ time.Duration) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch x := v.(type) {
	case []byte:
		b.m[k] = string(x)
	case string:
		b.m[k] = x
	}
	return nil
}
func (b *memBuf) Del(_ context.Context, keys ...string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, k := range keys {
		delete(b.m, k)
	}
	return nil
}

// memTasks keeps one task, by the repository's rules as far as the
// service uses them (the real ones: TestIntegrationMinionStreams).
type memTasks struct {
	mu sync.Mutex
	t  models.MinionTask
}

func (m *memTasks) get() models.MinionTask {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.t
	if c.Stream != nil {
		st := *c.Stream
		c.Stream = &st
	}
	if c.Upload != nil {
		up := *c.Upload
		c.Upload = &up
	}
	return c
}

func (m *memTasks) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	if id != m.t.TaskID {
		return nil, repository.ErrNotFound
	}
	t := m.get()
	return &t, nil
}

func (m *memTasks) StreamAnnounce(_ context.Context, sid, id uuid.UUID, st models.MinionTaskStream) (*models.MinionTask, error) {
	m.mu.Lock()
	if m.t.Stream == nil && m.t.SessionID == sid && id == m.t.TaskID {
		m.t.Stream = &st
	}
	m.mu.Unlock()
	t := m.get()
	return &t, nil
}

func (m *memTasks) FindByStreamXfer(_ context.Context, sid uuid.UUID, xfer []byte) (*models.MinionTask, error) {
	t := m.get()
	if t.Stream == nil || t.SessionID != sid || !bytes.Equal(t.Stream.Xfer, xfer) {
		return nil, repository.ErrNotFound
	}
	return &t, nil
}

func (m *memTasks) StreamAttach(_ context.Context, _ uuid.UUID, reader string, from int64, at time.Time) (*models.MinionTask, error) {
	m.mu.Lock()
	st := m.t.Stream
	st.Gen++
	st.Reader, st.ReaderAt, st.Want, st.Delivered, st.Ran, st.IdleSince = reader, &at, from, from, true, nil
	m.mu.Unlock()
	t := m.get()
	return &t, nil
}

func (m *memTasks) StreamDelivered(ctx context.Context, _ uuid.UUID, gen, delivered int64, at time.Time) (bool, error) {
	// As Mongo: a cancelled context writes nothing.
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Stream.Gen != gen {
		return false, nil
	}
	m.t.Stream.Delivered, m.t.Stream.ReaderAt = delivered, &at
	return true, nil
}

func (m *memTasks) StreamDetach(_ context.Context, _ uuid.UUID, gen int64, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Stream.Gen == gen {
		m.t.Stream.Reader, m.t.Stream.IdleSince = "", &at
	}
	return nil
}

func (m *memTasks) StreamTook(_ context.Context, _ uuid.UUID, gen, off, n int64, sum, chunkCtx []byte) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Stream.Gen != gen || m.t.Stream.Want != off {
		return false, nil
	}
	m.t.Stream.Want += n
	if sum != nil {
		m.t.Stream.SHA256 = sum
	}
	if len(chunkCtx) > 0 {
		m.t.Stream.Ctx = chunkCtx
	}
	return true, nil
}
func (m *memTasks) StreamPace(_ context.Context, _ uuid.UUID, fullAt, dueAt *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Stream != nil {
		m.t.Stream.PaceFullAt, m.t.Stream.PaceDueAt = fullAt, dueAt
	}
	return nil
}
func (m *memTasks) StreamAckWent(_ context.Context, _ uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Stream != nil {
		m.t.Stream.PaceDueAt = nil
	}
	return nil
}

func (m *memTasks) ActiveStreams(_ context.Context, sid uuid.UUID) ([]models.MinionTask, error) {
	t := m.get()
	if (t.Stream == nil && (t.Upload == nil || !t.Upload.Stream)) || t.Finished() || t.SessionID != sid {
		return nil, nil
	}
	return []models.MinionTask{t}, nil
}

func (m *memTasks) IdleStreams(_ context.Context, before time.Time) ([]models.MinionTask, error) {
	t := m.get()
	if t.Stream != nil && !t.Finished() && t.Stream.IdleSince != nil && t.Stream.IdleSince.Before(before) {
		return []models.MinionTask{t}, nil
	}
	return nil, nil
}

func (m *memTasks) RequestCancel(_ context.Context, _ uuid.UUID, at time.Time) (*models.MinionTask, error) {
	m.mu.Lock()
	m.t.CancelRequestedAt = &at
	m.mu.Unlock()
	t := m.get()
	return &t, nil
}

func setup(t *testing.T, size int) (*Service, *memTasks, *models.MinionSession, []byte, []byte) {
	t.Helper()
	session := &models.MinionSession{SessionID: uuid.New()}
	tasks := &memTasks{t: models.MinionTask{TaskID: uuid.New(), SessionID: session.SessionID, Result: protocol.ResultFileStream,
		State: models.MinionTaskRunning}}
	cfg := DefaultConfig()
	cfg.Window, cfg.Poll = 2*protocol.MaxChunkData, 2*time.Millisecond
	s := NewService(tasks, &memBuf{m: map[string]string{}}, nil, []byte("key"), cfg, zap.NewNop())
	body := make([]byte, size)
	_, _ = rand.Read(body)
	return s, tasks, session, body, bytes.Repeat([]byte{3}, 16)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 500; i++ {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no %s", what)
}

// minion plays a minion: it sends from where each ack says while it may,
// as many exchanges as it takes, and reports the last ack.
func minion(t *testing.T, s *Service, session *models.MinionSession, body, xfer []byte, a protocol.AckItem, exchanges int) protocol.AckItem {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < exchanges; i++ {
		if a.Hold || *a.Next >= uint64(len(body)) {
			acks, _, err := s.Acks(ctx, session, map[string]bool{})
			if err != nil || len(acks) != 1 {
				t.Fatalf("acks: %v %v", acks, err)
			}
			a = acks[0]
			time.Sleep(5 * time.Millisecond)
			continue
		}
		off := *a.Next
		end := min(off+protocol.MaxChunkData, uint64(len(body)))
		r, handled, err := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: off, Data: body[off:end]})
		if err != nil || !handled || r.Ack == nil {
			t.Fatalf("chunk at %d: %+v %v %v", off, r, handled, err)
		}
		a = *r.Ack
	}
	return a
}

func announce(t *testing.T, s *Service, tasks *memTasks, session *models.MinionSession, body, xfer []byte) protocol.AckItem {
	t.Helper()
	total := uint64(len(body))
	r, handled, err := s.TakeChunk(context.Background(), session, protocol.ChunkItem{Xfer: xfer, Total: &total,
		Task: tasks.t.TaskID[:], Name: "/var/big.iso", Data: []byte{}, Ctx: []byte("path=/var/big.iso")})
	if err != nil || !handled || r.Ack == nil || !r.Ack.Hold || *r.Ack.Next != 0 {
		t.Fatalf("announce: %+v %v %v", r, handled, err)
	}
	// The announcement's ctx is the stream's: its acks carry it.
	if string(r.Ack.Ctx) != "path=/var/big.iso" {
		t.Fatalf("announce's ack ctx %q", r.Ack.Ctx)
	}
	return *r.Ack
}

// Announced, a stream holds until a downloader comes; then the downloader
// gets the file, the minion paced by it, and the last ack, once it has
// every byte, is the whole without hold.
// wakes counts the sessions a Waker was told of.
type wakes struct {
	mu sync.Mutex
	of []uuid.UUID
}

func (w *wakes) WakeStreams(id uuid.UUID) { w.mu.Lock(); w.of = append(w.of, id); w.mu.Unlock() }

func (w *wakes) count() int { w.mu.Lock(); defer w.mu.Unlock(); return len(w.of) }

func TestStream(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 3*protocol.MaxChunkData+77)
	w := &wakes{}
	s.WithWaker(w)
	a := announce(t, s, tasks, session, body, xfer)
	// A chunk with no downloader: not kept, held.
	if r, _, _ := s.TakeChunk(context.Background(), session, protocol.ChunkItem{Xfer: xfer, Off: 0, Data: body[:10]}); !r.Ack.Hold {
		t.Fatal("no downloader: not held")
	}

	var got bytes.Buffer
	done := make(chan int64)
	go func() {
		n, _ := s.Read(context.Background(), tasks.t.TaskID, 0, int64(len(body)), func(b []byte) error {
			got.Write(b)
			return nil
		})
		done <- n
	}()
	waitFor(t, "downloader", func() bool { st := tasks.get().Stream; return st.Reader != "" })
	// The minion, holding the stream, is woken to send it.
	waitFor(t, "a wake", func() bool { return w.count() == 1 })
	if w.of[0] != session.SessionID {
		t.Fatalf("woke %v, not the stream's session", w.of)
	}
	a = minion(t, s, session, body, xfer, a, 40)
	if n := <-done; n != int64(len(body)) || !bytes.Equal(got.Bytes(), body) {
		t.Fatalf("read %d, equal %v", n, bytes.Equal(got.Bytes(), body))
	}
	acks, _, _ := s.Acks(context.Background(), session, map[string]bool{})
	if len(acks) != 1 || acks[0].Hold || *acks[0].Next != uint64(len(body)) || string(acks[0].Ctx) != "path=/var/big.iso" {
		t.Fatalf("the end: %+v (last %+v)", acks, a)
	}
	// The minion, holding once it sent all of it, is woken when the
	// downloader has every byte: that ack ends its task.
	if w.count() < 2 {
		t.Fatalf("%d wakes: none once the downloader had it all", w.count())
	}
}

// A newer downloader takes the stream from its own offset (a resume): the
// one before is cut, and the minion is told to send from there.
func TestStreamResumeNewestWins(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 4*protocol.MaxChunkData)
	a := announce(t, s, tasks, session, body, xfer)

	first := make(chan int64)
	block := make(chan struct{})
	go func() {
		n, _ := s.Read(context.Background(), tasks.t.TaskID, 0, int64(len(body)), func([]byte) error { <-block; return nil })
		first <- n
	}()
	waitFor(t, "first downloader", func() bool { return tasks.get().Stream.Reader != "" })
	minion(t, s, session, body, xfer, a, 1)

	from := int64(protocol.MaxChunkData + 5)
	var got bytes.Buffer
	second := make(chan int64)
	go func() {
		n, _ := s.Read(context.Background(), tasks.t.TaskID, from, int64(len(body)), func(b []byte) error { got.Write(b); return nil })
		second <- n
	}()
	waitFor(t, "second downloader", func() bool { return tasks.get().Stream.Gen == 2 })
	close(block)
	<-first
	acks, _, _ := s.Acks(context.Background(), session, map[string]bool{})
	if len(acks) != 1 || *acks[0].Next != uint64(from) || acks[0].Hold {
		t.Fatalf("resume: %+v", acks)
	}
	minion(t, s, session, body, xfer, acks[0], 40)
	if n := <-second; n != int64(len(body)) || !bytes.Equal(got.Bytes(), body[from:]) {
		t.Fatalf("second read %d", n)
	}
}

// A slow downloader holds the minion once it is a window ahead.
func TestStreamWindow(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 8*protocol.MaxChunkData)
	w := &wakes{}
	s.WithWaker(w)
	a := announce(t, s, tasks, session, body, xfer)
	release := make(chan struct{})
	go func() {
		_, _ = s.Read(context.Background(), tasks.t.TaskID, 0, int64(len(body)), func([]byte) error { <-release; return nil })
	}()
	waitFor(t, "downloader", func() bool { return tasks.get().Stream.Reader != "" })
	attached := w.count()
	a = minion(t, s, session, body, xfer, a, 6)
	if st := tasks.get().Stream; !a.Hold || st.Want-st.Delivered > s.cfg.Window {
		t.Fatalf("not held a window ahead: %+v, want %d delivered %d", a, st.Want, st.Delivered)
	}
	// Held while its downloader is there: soon, so a polling minion comes
	// back quickly.
	if _, soon, _ := s.Acks(context.Background(), session, map[string]bool{}); !soon {
		t.Fatal("a held stream with its downloader there is not soon")
	}
	if w.count() != attached {
		t.Fatalf("%d wakes before the downloader took anything", w.count()-attached)
	}
	// The downloader takes a chunk from the full window: the minion, told to
	// hold, is woken.
	close(release)
	waitFor(t, "a wake for room", func() bool { return w.count() > attached })
}

func TestStreamLinkAndSweep(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 10)
	id := tasks.t.TaskID
	path, _ := s.Link(id)
	if path == "" {
		t.Fatal("no link")
	}
	q := path[len("/minion-streams/"+id.String()+"?"):]
	var exp, sig string
	for _, kv := range bytes.Split([]byte(q), []byte("&")) {
		k, v, _ := bytes.Cut(kv, []byte("="))
		if string(k) == "exp" {
			exp = string(v)
		} else {
			sig = string(v)
		}
	}
	if !s.Verify(id, exp, sig) || s.Verify(uuid.New(), exp, sig) || s.Verify(id, exp, sig[:10]) {
		t.Fatal("verify")
	}

	announce(t, s, tasks, session, body, xfer)
	s.Sweep(context.Background())
	if tasks.get().CancelRequestedAt != nil {
		t.Fatal("a fresh stream stopped")
	}
	s.now = func() time.Time { return time.Now().UTC().Add(2 * time.Hour) }
	s.Sweep(context.Background())
	if tasks.get().CancelRequestedAt == nil {
		t.Fatal("an hour idle: not stopped")
	}
}

// A downloader that closes its connection the moment it has the last byte
// (curl) has still had every byte delivered: the stream ends, not pauses.
func TestStreamLastChunkCounts(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, protocol.MaxChunkData+100)
	a := announce(t, s, tasks, session, body, xfer)
	ctx, cancel := context.WithCancel(context.Background())
	var got int64
	done := make(chan struct{})
	go func() {
		_, _ = s.Read(ctx, tasks.t.TaskID, 0, int64(len(body)), func(b []byte) error {
			if got += int64(len(b)); got == int64(len(body)) {
				cancel()
			}
			return nil
		})
		close(done)
	}()
	waitFor(t, "downloader", func() bool { return tasks.get().Stream.Reader != "" })
	minion(t, s, session, body, xfer, a, 10)
	<-done
	if st := tasks.get().Stream; st.Delivered != int64(len(body)) {
		t.Fatalf("delivered %d of %d", st.Delivered, len(body))
	}
	acks, _, _ := s.Acks(context.Background(), session, map[string]bool{})
	if len(acks) != 1 || acks[0].Hold || *acks[0].Next != uint64(len(body)) {
		t.Fatalf("the end: %+v", acks)
	}
}

func (m *memTasks) UploadAttach(_ context.Context, _ uuid.UUID, uploader string, at time.Time) (*models.MinionTask, error) {
	m.mu.Lock()
	u := m.t.Upload
	u.Gen++
	u.Uploader, u.UploaderAt, u.AttachedAt, u.From, u.IdleSince = uploader, &at, &at, u.Received, nil
	m.mu.Unlock()
	t := m.get()
	return &t, nil
}

func (m *memTasks) UploadSize(_ context.Context, _ uuid.UUID, size int64) (*models.MinionTask, error) {
	m.mu.Lock()
	if !m.t.Upload.Sized {
		m.t.Upload.Size, m.t.Upload.Sized = size, true
	}
	m.mu.Unlock()
	t := m.get()
	return &t, nil
}

func (m *memTasks) UploadReceived(ctx context.Context, _ uuid.UUID, gen, off, n int64, state, sum []byte, at time.Time) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u := m.t.Upload
	if u.Gen != gen || u.Received != off {
		return false, nil
	}
	u.Received, u.HashState, u.UploaderAt = off+n, state, &at
	if sum != nil {
		u.SHA256 = sum
	}
	return true, nil
}

func (m *memTasks) UploadDetach(_ context.Context, _ uuid.UUID, gen int64, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t.Upload.Gen == gen {
		m.t.Upload.Uploader, m.t.Upload.IdleSince = "", &at
	}
	return nil
}

// keeps records what a Keeper was given.
type keeps struct {
	mu        sync.Mutex
	announced int
	offs      []uint64
	n         int
}

func (k *keeps) KeepStream(context.Context, *models.MinionSession, *models.MinionTask, protocol.ChunkItem) {
	k.mu.Lock()
	k.announced++
	k.mu.Unlock()
}

func (k *keeps) StreamChunk(_ context.Context, _ *models.MinionSession, c protocol.ChunkItem) {
	k.mu.Lock()
	k.offs = append(k.offs, c.Off)
	k.n += len(c.Data)
	k.mu.Unlock()
}

// The keeper hears of the announce, and of each chunk core takes for the
// downloader: not one held while nobody downloads.
func TestStreamKeeper(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 2*protocol.MaxChunkData+10)
	k := &keeps{}
	s.WithKeeper(k)
	a := announce(t, s, tasks, session, body, xfer)
	if _, _, err := s.TakeChunk(context.Background(), session, protocol.ChunkItem{Xfer: xfer, Off: 0, Data: body[:10]}); err != nil {
		t.Fatal(err)
	}
	if k.announced != 1 || len(k.offs) != 0 {
		t.Fatalf("before a downloader: %d announces, chunks at %v", k.announced, k.offs)
	}
	done := make(chan int64)
	go func() {
		n, _ := s.Read(context.Background(), tasks.t.TaskID, 0, int64(len(body)), func([]byte) error { return nil })
		done <- n
	}()
	waitFor(t, "downloader", func() bool { return tasks.get().Stream.Reader != "" })
	minion(t, s, session, body, xfer, a, 40)
	<-done
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.n != len(body) || len(k.offs) != 3 || k.offs[0] != 0 || k.offs[1] != protocol.MaxChunkData {
		t.Fatalf("kept %d of %d bytes, chunks at %v", k.n, len(body), k.offs)
	}
}

// A downloader that goes leaves none of its generation's chunks in the
// buffer: the next one reads a generation of its own.
func TestStreamDetachDropsChunks(t *testing.T) {
	s, tasks, session, body, xfer := setup(t, 4*protocol.MaxChunkData)
	a := announce(t, s, tasks, session, body, xfer)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_, _ = s.Read(ctx, tasks.t.TaskID, 0, int64(len(body)), func([]byte) error { <-ctx.Done(); return ctx.Err() })
		close(done)
	}()
	waitFor(t, "downloader", func() bool { return tasks.get().Stream.Reader != "" })
	minion(t, s, session, body, xfer, a, 2)
	cancel()
	<-done
	buf := s.buf.(*memBuf)
	buf.mu.Lock()
	n := len(buf.m)
	buf.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d chunks left in the buffer", n)
	}
}

func TestStreamPaceBindCall(t *testing.T) {
	const rate = 64 * 1024
	s, tasks, session, body, xfer := setup(t, rate*2)
	tasks.mu.Lock()
	tasks.t.MaxRate = rate
	tasks.mu.Unlock()
	now := time.Unix(1000, 0)
	s.now = func() time.Time { return now }

	_ = announce(t, s, tasks, session, body, xfer)
	_, err := tasks.StreamAttach(context.Background(), tasks.t.TaskID, "reader-1", 0, now)
	if err != nil {
		t.Fatal(err)
	}

	// First chunk takes a full second's worth of rate, so bind-call owes the ack 1s later.
	r, handled, err := s.TakeChunkPaced(context.Background(), session, protocol.ChunkItem{Xfer: xfer, Off: 0, Data: body[:rate]}, true)
	if err != nil || !handled || r.Ack != nil || r.Wait != time.Second {
		t.Fatalf("first chunk: handled=%v ack=%v wait=%v err=%v", handled, r.Ack, r.Wait, err)
	}

	// Before 1s, PacedAcks returns nothing and reports the remaining wait.
	owed, wait, err := s.PacedAcks(context.Background(), session, nil, now.Add(400*time.Millisecond))
	if err != nil || len(owed) != 0 || wait != 600*time.Millisecond {
		t.Fatalf("early PacedAcks: owed=%v wait=%v err=%v", owed, wait, err)
	}

	// At 1s, PacedAcks returns the owed ack; AckWent clears PaceDueAt.
	owed, wait, err = s.PacedAcks(context.Background(), session, nil, now.Add(time.Second))
	if err != nil || len(owed) != 1 || wait != 0 || *owed[0].Ack.Next != rate {
		t.Fatalf("due PacedAcks: owed=%v wait=%v err=%v", owed, wait, err)
	}
	if err := s.AckWent(context.Background(), owed[0].TaskID); err != nil {
		t.Fatal(err)
	}
	if tasks.get().Stream.PaceDueAt != nil {
		t.Fatal("PaceDueAt not cleared")
	}
}

func TestStreamCtxUpdatesAcrossChunks(t *testing.T) {
	const rate = 64 * 1024
	s, tasks, session, body, xfer := setup(t, rate*2)
	tasks.mu.Lock()
	tasks.t.MaxRate = rate
	tasks.mu.Unlock()
	now := time.Unix(2000, 0)
	s.now = func() time.Time { return now }

	_ = announce(t, s, tasks, session, body, xfer)
	if _, err := tasks.StreamAttach(context.Background(), tasks.t.TaskID, "reader-1", 0, now); err != nil {
		t.Fatal(err)
	}
	// Stateless bind-call chunk updates Ctx (e.g., running SHA-256 progress).
	nextCtx := []byte("path=/var/big.iso;hashed=65536")
	r, handled, err := s.TakeChunkPaced(context.Background(), session, protocol.ChunkItem{
		Xfer: xfer, Off: 0, Data: body[:rate], Ctx: nextCtx,
	}, true)
	if err != nil || !handled || r.Wait != time.Second {
		t.Fatalf("chunk: %+v %v %v", r, handled, err)
	}
	owed, _, err := s.PacedAcks(context.Background(), session, nil, now.Add(time.Second))
	if err != nil || len(owed) != 1 || !bytes.Equal(owed[0].Ack.Ctx, nextCtx) {
		t.Fatalf("paced acks = %+v, want ctx %q (err=%v)", owed, nextCtx, err)
	}
}

func TestZeroByteUploadStream(t *testing.T) {
	session := &models.MinionSession{SessionID: uuid.New()}
	xfer := bytes.Repeat([]byte{9}, 16)
	taskID := uuid.New()
	tasks := &memTasks{t: models.MinionTask{
		TaskID:    taskID,
		SessionID: session.SessionID,
		Result:    protocol.ResultFileUpload,
		State:     models.MinionTaskRunning,
		Upload:    &models.MinionTaskUpload{Xfer: xfer, Name: "empty.bin", Stream: true, Ctx: []byte("tmp=/tmp/.empty.part")},
	}}
	cfg := DefaultConfig()
	cfg.Poll, cfg.PullPoll, cfg.PullWait = 2*time.Millisecond, 2*time.Millisecond, 100*time.Millisecond
	s := NewService(tasks, &memBuf{m: map[string]string{}}, nil, []byte("key"), cfg, zap.NewNop())
	w := &wakes{}
	s.WithWaker(w)
	ctx := context.Background()

	// Before the uploader arrives, the minion's pull at 0 is told to hold.
	c, a, err := s.Pull(ctx, &tasks.t, 0, protocol.MaxChunkData)
	if err != nil || c != nil || a == nil || !a.Hold {
		t.Fatalf("before uploader: chunk=%+v ack=%+v err=%v", c, a, err)
	}

	// Uploader PUTs 0 bytes: wakes the held minion and un-holds Acks.
	n, err := s.Write(ctx, taskID, 0, 0, bytes.NewReader(nil))
	if err != nil || n != 0 {
		t.Fatalf("write 0 bytes: n=%d err=%v", n, err)
	}
	if w.count() != 1 {
		t.Fatalf("wakes = %d, want 1", w.count())
	}
	acks, _, err := s.Acks(ctx, session, nil)
	if err != nil || len(acks) != 1 || acks[0].Hold || *acks[0].Next != 0 {
		t.Fatalf("acks after 0-byte write: %+v %v", acks, err)
	}

	// Minion pulls from 0 and receives the 0-byte chunk with Total=0 and SHA-256("").
	cur := tasks.get()
	c, a, err = s.Pull(ctx, &cur, 0, protocol.MaxChunkData)
	empty := sha256.Sum256(nil)
	if err != nil || a != nil || c == nil || c.Off != 0 || len(c.Data) != 0 ||
		c.Total == nil || *c.Total != 0 || c.Name != "empty.bin" || !bytes.Equal(c.SHA256, empty[:]) {
		t.Fatalf("0-byte pull: chunk=%+v ack=%+v err=%v", c, a, err)
	}
}
