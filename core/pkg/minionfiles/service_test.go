package minionfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

// memStore is a bucket in memory.
type memStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	// gets and ranges count the reads: whole (with a Stat) and ranged.
	gets, ranges int
}

func (m *memStore) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	b, err := io.ReadAll(body)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = b
	return err
}

func (m *memStore) PutStream(ctx context.Context, key string, body io.Reader, ct string) (int64, error) {
	b, err := io.ReadAll(body)
	if err != nil {
		return 0, err
	}
	return int64(len(b)), m.Put(ctx, key, bytes.NewReader(b), int64(len(b)), ct)
}

func (m *memStore) Get(_ context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gets++
	b, ok := m.objects[key]
	if !ok {
		return nil, blob.ObjectInfo{}, io.ErrUnexpectedEOF
	}
	return io.NopCloser(bytes.NewReader(b)), blob.ObjectInfo{ContentLength: int64(len(b))}, nil
}

func (m *memStore) GetRange(_ context.Context, key string, off, n int64) (io.ReadCloser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ranges++
	b, ok := m.objects[key]
	if !ok {
		// As a ranged read: the object's absence fails the first Read.
		return io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)), nil
	}
	off = min(off, int64(len(b)))
	end := int64(len(b))
	if n >= 0 {
		end = min(end, off+n)
	}
	return io.NopCloser(bytes.NewReader(b[off:end])), nil
}

func (m *memStore) List(_ context.Context, prefix, after string, most int) ([]blob.ListedObject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []blob.ListedObject
	for k, b := range m.objects {
		if strings.HasPrefix(k, prefix) && k > after {
			out = append(out, blob.ListedObject{Key: k, Size: int64(len(b))})
		}
	}
	slices.SortFunc(out, func(a, b blob.ListedObject) int { return strings.Compare(a.Key, b.Key) })
	if most > 0 && len(out) > most {
		out = out[:most]
	}
	return out, nil
}

func (m *memStore) Head(_ context.Context, key string) (blob.ObjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objects[key]
	if !ok {
		return blob.ObjectInfo{}, io.ErrUnexpectedEOF
	}
	return blob.ObjectInfo{ContentLength: int64(len(b))}, nil
}

func (m *memStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, key)
	return nil
}

func (m *memStore) keys(prefix string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for k := range m.objects {
		if strings.HasPrefix(k, prefix) {
			n++
		}
	}
	return n
}

// memFiles is the file repository in memory.
type memFiles struct {
	repository.IMinionFileRepository
	mu    sync.Mutex
	files map[uuid.UUID]*models.MinionFile
}

func (m *memFiles) Insert(_ context.Context, f *models.MinionFile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f.CreateAt.IsZero() {
		f.CreateAt = time.Now().UTC()
	}
	c := *f
	m.files[f.FileID] = &c
	return nil
}

func (m *memFiles) find(match func(*models.MinionFile) bool) (*models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, f := range m.files {
		if match(f) {
			c := *f
			return &c, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memFiles) FindByID(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	return m.find(func(f *models.MinionFile) bool { return f.FileID == id })
}

func (m *memFiles) FindByXfer(_ context.Context, s uuid.UUID, x []byte) (*models.MinionFile, error) {
	return m.find(func(f *models.MinionFile) bool { return f.SessionID == s && bytes.Equal(f.Xfer, x) })
}

// FindByTask is the task's newest file, as the repository's.
func (m *memFiles) FindByTask(ctx context.Context, t uuid.UUID) (*models.MinionFile, error) {
	all, _ := m.ListByTask(ctx, t, 1000)
	if len(all) == 0 {
		return nil, repository.ErrNotFound
	}
	return &all[len(all)-1], nil
}

// ListByTask is the task's files, oldest first.
func (m *memFiles) ListByTask(_ context.Context, t uuid.UUID, limit int64) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.TaskID == t || slices.Contains(f.AlsoTasks, t) {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, func(a, b models.MinionFile) int { return a.CreateAt.Compare(b.CreateAt) })
	if limit > 0 && int64(len(out)) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *memFiles) RemoveAlsoTask(_ context.Context, fileID, taskID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f := m.files[fileID]; f != nil {
		f.AlsoTasks = slices.DeleteFunc(f.AlsoTasks, func(id uuid.UUID) bool { return id == taskID })
	}
	return nil
}

func (m *memFiles) MarkDeleted(_ context.Context, fileID, by uuid.UUID, reason string, at time.Time) (*models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[fileID]
	if f == nil || f.State == models.MinionFileDeleted {
		return nil, repository.ErrNotFound
	}
	f.State = models.MinionFileDeleted
	f.Thumb = false
	f.DeletedAt = &at
	f.DeletedBy = &by
	f.DeletedReason = reason
	f.SHA256 = nil
	cp := *f
	return &cp, nil
}

func (m *memFiles) Advance(_ context.Context, id uuid.UUID, off, n int64, at time.Time, set bson.M) (*models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || f.State != models.MinionFileReceiving || f.Received != off {
		return nil, repository.ErrNotFound
	}
	f.Received += n
	f.LastChunkAt = at
	if v, ok := set["pace_full_at"].(time.Time); ok {
		f.PaceFullAt = &v
	}
	if v, ok := set["pace_due_at"]; ok {
		// A time: owed from then; nil: not.
		f.PaceDueAt = nil
		if due, ok := v.(time.Time); ok {
			f.PaceDueAt = &due
		}
	}
	if v, ok := set["ctx"]; ok {
		f.Ctx, _ = v.([]byte)
	}
	if v, ok := set["content_type"].(string); ok {
		f.ContentType = v
	}
	c := *f
	return &c, nil
}

func (m *memFiles) CappedReceiving(_ context.Context, s uuid.UUID) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.SessionID == s && f.State == models.MinionFileReceiving && f.MaxRate > 0 {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (m *memFiles) AckWent(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f := m.files[id]; f != nil {
		f.PaceDueAt, f.Ctx = nil, nil
	}
	return nil
}

func (m *memFiles) Move(_ context.Context, id uuid.UUID, from []string, state string, set bson.M) (*models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	ok := false
	for _, s := range from {
		ok = ok || (f != nil && f.State == s)
	}
	if !ok {
		return nil, repository.ErrNotFound
	}
	f.State = state
	if v, ok := set["sha256"].([]byte); ok {
		f.SHA256 = v
	}
	if v, ok := set["err"].(string); ok {
		f.Err = v
	}
	if v, ok := set["content_type"].(string); ok {
		f.ContentType = v
	}
	if v, ok := set["received"].(int64); ok {
		f.Received = v
	}
	if v, ok := set["last_chunk_at"].(time.Time); ok {
		f.LastChunkAt = v
	}
	if v, ok := set["done_at"].(time.Time); ok {
		f.DoneAt = &v
	}
	c := *f
	return &c, nil
}

func (m *memFiles) Idle(_ context.Context, before time.Time) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.State == models.MinionFileReceiving && f.LastChunkAt.Before(before) {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (m *memFiles) TaskFiles(_ context.Context, before time.Time) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.Kind == models.MinionFileKindTask && f.CreateAt.Before(before) {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (m *memFiles) Update(_ context.Context, id uuid.UUID, set bson.M) (*models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil {
		return nil, repository.ErrNotFound
	}
	if v, ok := set["thumb"].(bool); ok {
		f.Thumb = v
	}
	if v, ok := set["width"].(int64); ok {
		f.Width = v
	}
	if v, ok := set["height"].(int64); ok {
		f.Height = v
	}
	if v, ok := set["display"].(string); ok {
		f.Display = v
	}
	if v, ok := set["content_type"].(string); ok {
		f.ContentType = v
	}
	if v, ok := set["received"].(int64); ok {
		f.Received = v
	}
	if v, ok := set["last_chunk_at"].(time.Time); ok {
		f.LastChunkAt = v
	}
	if v, ok := set["done_at"].(time.Time); ok {
		f.DoneAt = &v
	}
	c := *f
	return &c, nil
}

func (m *memFiles) ListByOperation(_ context.Context, op uuid.UUID) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.OperationID == op {
			out = append(out, *f)
		}
	}
	return out, nil
}

func (m *memFiles) ListByKind(_ context.Context, op uuid.UUID, kind string, _ *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionFile
	for _, f := range m.files {
		if f.OperationID == op && f.Kind == kind {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, func(a, b models.MinionFile) int { return b.CreateAt.Compare(a.CreateAt) })
	return out[:min(int64(len(out)), limit)], nil
}

func (m *memFiles) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, f := range m.files {
		if f.OperationID == op {
			delete(m.files, id)
		}
	}
	return nil
}

func (m *memFiles) Delete(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, id)
	return nil
}

type tasks map[uuid.UUID]*models.MinionTask

func (t tasks) UploadFileUse(_ context.Context, fileID uuid.UUID) (bool, bool, error) {
	open, named := false, false
	for _, x := range t {
		if x.Upload != nil && x.Upload.FileID == fileID {
			named = true
			open = open || !x.Finished()
		}
	}
	return open, named, nil
}

// problemsMu guards the data problems a join records, in its goroutine,
// from the test reading them.
var problemsMu sync.Mutex

func (t tasks) SetDataProblem(_ context.Context, id uuid.UUID, problem string) (*models.MinionTask, error) {
	problemsMu.Lock()
	defer problemsMu.Unlock()
	x, ok := t[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if x.DataProblem == "" {
		x.DataProblem = problem
	}
	c := *x
	return &c, nil
}

func problemOf(t tasks, id uuid.UUID) string {
	problemsMu.Lock()
	defer problemsMu.Unlock()
	return t[id].DataProblem
}

func (t tasks) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	if x, ok := t[id]; ok {
		return x, nil
	}
	return nil, repository.ErrNotFound
}

func setup(t *testing.T) (*Service, *memStore, *memFiles, *models.MinionSession, uuid.UUID) {
	t.Helper()
	store := &memStore{objects: map[string][]byte{}}
	files := &memFiles{files: map[uuid.UUID]*models.MinionFile{}}
	session := &models.MinionSession{SessionID: uuid.New(), OperationID: uuid.New()}
	taskID := uuid.New()
	ts := tasks{taskID: {TaskID: taskID, SessionID: session.SessionID, OperationID: session.OperationID, Result: protocol.ResultFileDownload}}
	s := NewService(files, ts, store, nil, Config{MaxSize: 100, IdleAfter: time.Hour, SweepEvery: time.Hour}, zap.NewNop())
	return s, store, files, session, taskID
}

func waitState(t *testing.T, files *memFiles, id uuid.UUID, state string) *models.MinionFile {
	t.Helper()
	for i := 0; i < 200; i++ {
		f, _ := files.FindByID(context.Background(), id)
		if f != nil && f.State == state {
			return f
		}
		time.Sleep(5 * time.Millisecond)
	}
	f, _ := files.FindByID(context.Background(), id)
	t.Fatalf("file is %+v, want %s", f, state)
	return nil
}

func TestTransfer(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	ctx := context.Background()
	body := []byte("hello, world: a file in three chunks")
	sum := sha256.Sum256(body)
	xfer := bytes.Repeat([]byte{7}, 16)
	total := uint64(len(body))

	first := protocol.ChunkItem{Xfer: xfer, Off: 0, Data: body[:10], Total: &total, Task: taskID[:], Name: "/etc/hello"}
	if r, err := s.TakeChunk(ctx, session, first, false); err != nil || r.Code != 0 || r.Next != 10 {
		t.Fatalf("first: %+v %v", r, err)
	}
	// Sent again: not kept twice; where to go on from.
	if r, _ := s.TakeChunk(ctx, session, first, false); r.Next != 10 {
		t.Fatalf("again: %+v", r)
	}
	// Out of order: not kept.
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 20, Data: body[20:]}, false); r.Next != 10 {
		t.Fatalf("ahead: %+v", r)
	}
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 10, Data: body[10:20]}, false); r.Next != 20 {
		t.Fatalf("second: %+v", r)
	}
	// The last says the SHA-256.
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 20, Data: body[20:]}, false); r.Code != protocol.ErrItemBadMessage {
		t.Fatalf("last without sha256: %+v", r)
	}
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 20, Data: body[20:], SHA256: sum[:]}, false); r.Next != int64(total) {
		t.Fatalf("last: %+v", r)
	}
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	f = waitState(t, files, f.FileID, models.MinionFileComplete)
	rc, _, err := s.Open(ctx, f.FileID)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, body) || store.keys("staging/") != 0 {
		t.Fatalf("kept %q, %d chunks left", got, store.keys("staging/"))
	}
	if f.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("its type: %q", f.ContentType)
	}
}

func TestTransferRefused(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	ctx := context.Background()
	big, small := uint64(101), uint64(4)
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: make([]byte, 16), Total: &big, Task: taskID[:]}, false); r.Code != protocol.ErrItemTooLarge {
		t.Fatalf("over the max: %+v", r)
	}
	other := uuid.New()
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: make([]byte, 16), Total: &small, Task: other[:]}, false); r.Code != protocol.ErrItemUnknownTask {
		t.Fatalf("another task: %+v", r)
	}
	// A chunk from past 0 of no transfer: passed on (a stream's, maybe), and
	// unknown_task when no one takes it, as the wire format says of an item
	// about a transfer the receiver does not have.
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: make([]byte, 16), Off: 4, Data: []byte("x")}, false); r.Code != protocol.ErrItemUnknownTask || !r.Pass {
		t.Fatalf("no transfer: %+v", r)
	}

	// A file that does not check out is failed, its chunks dropped.
	xfer := bytes.Repeat([]byte{9}, 16)
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Data: []byte("abcd"), Total: &small, Task: taskID[:],
		SHA256: make([]byte, 32)}, false); r.Next != 4 {
		t.Fatalf("one chunk: %+v", r)
	}
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	f = waitState(t, files, f.FileID, models.MinionFileFailed)
	if !strings.Contains(f.Err, "SHA-256") || store.keys("") != 0 {
		t.Fatalf("failed: %q, %d objects left", f.Err, store.keys(""))
	}
	// A transfer that ended takes no more.
	if r, _ := s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Off: 4}, false); r.Code != protocol.ErrItemBadMessage {
		t.Fatalf("after its end: %+v", r)
	}
}

func TestAbortAndSweep(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	ctx := context.Background()
	total := uint64(8)
	xfer := bytes.Repeat([]byte{3}, 16)
	_, _ = s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer, Data: []byte("abcd"), Total: &total, Task: taskID[:]}, false)
	if err := s.AbortTask(ctx, taskID, "stopped"); err != nil {
		t.Fatal(err)
	}
	f, _ := files.FindByXfer(ctx, session.SessionID, xfer)
	if f.State != models.MinionFileCancelled || store.keys("staging/") != 0 {
		t.Fatalf("aborted: %+v, %d chunks", f, store.keys("staging/"))
	}

	// Idle for longer than IdleAfter: given up.
	xfer2 := bytes.Repeat([]byte{4}, 16)
	_, _ = s.TakeChunk(ctx, session, protocol.ChunkItem{Xfer: xfer2, Data: []byte("abcd"), Total: &total, Task: taskID[:]}, false)
	s.now = func() time.Time { return time.Now().UTC().Add(2 * time.Hour) }
	s.Sweep(ctx)
	f2, _ := files.FindByXfer(ctx, session.SessionID, xfer2)
	if f2.State != models.MinionFileFailed || !strings.Contains(f2.Err, "no chunk came") {
		t.Fatalf("swept: %+v", f2)
	}
}

func TestSingleChunkFastPathAndStringsRanged(t *testing.T) {
	s, store, files, session, taskID := setup(t)
	ctx := context.Background()
	body := []byte("hello single-chunk world\x00FINDME_TOKEN\x00tail")
	sum := sha256.Sum256(body)
	xfer := bytes.Repeat([]byte{0x11}, 16)
	total := uint64(len(body))

	r, err := s.TakeChunk(ctx, session, protocol.ChunkItem{
		Xfer: xfer, Off: 0, Data: body, Total: &total, Task: taskID[:], Name: "/tmp/one.bin", SHA256: sum[:],
	}, false)
	if err != nil || r.Code != 0 || r.Next != int64(total) {
		t.Fatalf("TakeChunk: %+v %v", r, err)
	}
	f, err := files.FindByXfer(ctx, session.SessionID, xfer)
	if err != nil || f.State != models.MinionFileComplete || f.Received != int64(total) {
		t.Fatalf("expected immediate COMPLETE without background join: %+v %v", f, err)
	}
	// Single-chunk fast path writes directly to files/<id> with 0 staging objects and 0 store reads.
	if store.keys("staging/") != 0 || store.keys("files/") != 1 || store.gets != 0 || store.ranges != 0 {
		t.Fatalf("unexpected store activity: staging=%d files=%d gets=%d ranges=%d",
			store.keys("staging/"), store.keys("files/"), store.gets, store.ranges)
	}

	// Strings on a complete file uses a ranged read from After rather than a whole Get + skip.
	page, err := s.Strings(ctx, *f, StringsQuery{After: 25, First: 10, MinLength: 4, Search: "findme"})
	if err != nil || len(page.Strings) != 1 || page.Strings[0].Text != "FINDME_TOKEN" {
		t.Fatalf("Strings: %+v %v", page, err)
	}
	if store.gets != 0 || store.ranges != 1 {
		t.Fatalf("Strings used gets=%d ranges=%d, want 0 gets and 1 range", store.gets, store.ranges)
	}

	// CheckDownload validates result data against the kept file.
	if p, err := s.CheckDownload(ctx, taskID, protocol.FileDownload{
		Xfer: xfer, Path: "/tmp/one.bin", Size: total, SHA256: sum[:],
	}); err != nil || p != "" {
		t.Fatalf("CheckDownload valid: %q %v", p, err)
	}
	if p, _ := s.CheckDownload(ctx, taskID, protocol.FileDownload{
		Xfer: xfer, Path: "/tmp/one.bin", Size: total + 1, SHA256: sum[:],
	}); !strings.Contains(p, "bytes") {
		t.Fatalf("CheckDownload wrong size: %q", p)
	}
}

func TestPurgeTaskFilesAndRemoveDownloadedFile(t *testing.T) {
	s, store, files, session, subtaskID := setup(t)
	ctx := context.Background()
	parentTaskID := uuid.New()
	ownTaskID := uuid.New()

	// 1. Subtask file borrowed by composite parent via AlsoTasks.
	subBody := []byte("subtask-loot")
	subSum := sha256.Sum256(subBody)
	subTotal := uint64(len(subBody))
	if _, err := s.TakeChunk(ctx, session, protocol.ChunkItem{
		Xfer: bytes.Repeat([]byte{0x22}, 16), Off: 0, Data: subBody, Total: &subTotal, Task: subtaskID[:], Name: "/tmp/sub.bin", SHA256: subSum[:],
	}, false); err != nil {
		t.Fatalf("TakeChunk(subtask): %v", err)
	}
	subFile, err := files.FindByTask(ctx, subtaskID)
	if err != nil {
		t.Fatalf("FindByTask(subtask): %v", err)
	}
	files.mu.Lock()
	files.files[subFile.FileID].AlsoTasks = []uuid.UUID{parentTaskID}
	files.mu.Unlock()

	// Purging ONLY the composite parent unlinks AlsoTasks without deleting subtask's file or bytes.
	deletedIDs, err := s.PurgeTaskFiles(ctx, parentTaskID)
	if err != nil || len(deletedIDs) != 0 {
		t.Fatalf("PurgeTaskFiles(parent): ids=%v err=%v", deletedIDs, err)
	}
	if store.keys("files/") != 1 {
		t.Fatalf("expected subtask blob preserved, got files=%d", store.keys("files/"))
	}
	if afterSub, err := files.FindByID(ctx, subFile.FileID); err != nil || len(afterSub.AlsoTasks) != 0 {
		t.Fatalf("expected parent unlinked from AlsoTasks: %+v err=%v", afterSub, err)
	}

	// 2. RemoveDownloadedFile (FS snapshot tree delete) removes bytes but keeps row as DELETED with attribution.
	adminID := uuid.New()
	removedAt := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	removed, err := s.RemoveDownloadedFile(ctx, subFile.FileID, adminID, "out of scope tree", removedAt)
	if err != nil || !removed {
		t.Fatalf("RemoveDownloadedFile: removed=%v err=%v", removed, err)
	}
	if store.keys("files/") != 0 {
		t.Fatalf("expected blob deleted from store, got files=%d", store.keys("files/"))
	}
	tombstone, err := files.FindByID(ctx, subFile.FileID)
	if err != nil || tombstone.State != models.MinionFileDeleted || tombstone.DeletedBy == nil || *tombstone.DeletedBy != adminID || tombstone.DeletedReason != "out of scope tree" {
		t.Fatalf("expected DELETED tombstone with attribution, got %+v err=%v", tombstone, err)
	}

	// 3. PurgeTaskFiles on the owning task hard-deletes both bytes and row.
	ownFileID := uuid.New()
	_ = files.Insert(ctx, &models.MinionFile{
		FileID: ownFileID, OperationID: session.OperationID, SessionID: session.SessionID,
		TaskID: ownTaskID, Name: "/tmp/own.bin", Total: 4, Received: 4, State: models.MinionFileComplete, Thumb: true,
	})
	_ = store.Put(ctx, objectKey(ownFileID), bytes.NewReader([]byte("abcd")), 4, "application/octet-stream")
	_ = store.Put(ctx, thumbKey(ownFileID), bytes.NewReader([]byte("jpeg")), 4, "image/jpeg")

	deletedIDs, err = s.PurgeTaskFiles(ctx, ownTaskID)
	if err != nil || len(deletedIDs) != 1 || deletedIDs[0] != ownFileID {
		t.Fatalf("PurgeTaskFiles(own): ids=%v err=%v", deletedIDs, err)
	}
	if store.keys("files/") != 0 || store.keys("thumbs/") != 0 {
		t.Fatalf("expected own file and thumb deleted from store: files=%d thumbs=%d", store.keys("files/"), store.keys("thumbs/"))
	}
	if _, err := files.FindByID(ctx, ownFileID); !repository.IsNotFound(err) {
		t.Fatalf("expected own file row deleted, err=%v", err)
	}
}
