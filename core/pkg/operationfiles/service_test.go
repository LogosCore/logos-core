package operationfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// memStore is a bucket in memory; deleteErr fails its deletes.
type memStore struct {
	mu        sync.Mutex
	objects   map[string][]byte
	types     map[string]string
	deleteErr error
}

func newMemStore() *memStore {
	return &memStore{objects: map[string][]byte{}, types: map[string]string{}}
}

func (m *memStore) PutStream(_ context.Context, key string, body io.Reader, ct string) (int64, error) {
	b, err := io.ReadAll(body)
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = b
	m.types[key] = ct
	return int64(len(b)), nil
}

func (m *memStore) Get(_ context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objects[key]
	if !ok {
		return nil, blob.ObjectInfo{}, errors.New("no such key")
	}
	return io.NopCloser(bytes.NewReader(b)), blob.ObjectInfo{ContentLength: int64(len(b))}, nil
}

func (m *memStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.objects, key)
	return nil
}

func (m *memStore) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.objects)
}

// memFiles is the file repository in memory; insertErr fails its inserts.
type memFiles struct {
	repository.IOperationFileRepository
	mu        sync.Mutex
	files     map[uuid.UUID]models.OperationFile
	insertErr error
}

func newMemFiles() *memFiles { return &memFiles{files: map[uuid.UUID]models.OperationFile{}} }

func (m *memFiles) Insert(_ context.Context, f *models.OperationFile) error {
	if m.insertErr != nil {
		return m.insertErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	f.CreateAt = time.Now().UTC()
	m.files[f.FileID] = *f
	return nil
}

func (m *memFiles) FindByFileID(_ context.Context, id uuid.UUID) (*models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &f, nil
}

func (m *memFiles) Rename(_ context.Context, id uuid.UUID, name string) (*models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	f.Name = name
	m.files[id] = f
	return &f, nil
}

func (m *memFiles) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.files[id]
	delete(m.files, id)
	return ok, nil
}

func (m *memFiles) FileIDsByOperation(_ context.Context, op uuid.UUID) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []uuid.UUID
	for id, f := range m.files {
		if f.OperationID == op {
			ids = append(ids, id)
		}
	}
	return ids, nil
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

func (m *memFiles) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.files)
}

// busLog keeps what was published.
type busLog struct {
	eventbus.IEventBus
	mu     sync.Mutex
	events []eventbus.OperationFileEventPayload
}

func (b *busLog) Publish(e eventbus.Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if e.Topic == eventbus.TopicOperationFileChanged {
		b.events = append(b.events, e.Payload.(eventbus.OperationFileEventPayload))
	}
}

func (b *busLog) last() eventbus.OperationFileEventPayload {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.events) == 0 {
		return eventbus.OperationFileEventPayload{}
	}
	return b.events[len(b.events)-1]
}

func newTestService(maxSize int64) (*Service, *memStore, *memFiles, *busLog) {
	store, files, bus := newMemStore(), newMemFiles(), &busLog{}
	return NewService(files, store, bus, Config{MaxSize: maxSize}, zap.NewNop()), store, files, bus
}

var alice = models.ModuleActor{Type: "user", ID: "u-1", Name: "alice"}

// A file is kept as it came, under its operation: its record says its size,
// SHA-256, the type its first bytes say and who uploaded it, the object has
// that type, and the operation's lists hear of it.
func TestPutKeepsTheFile(t *testing.T) {
	svc, store, files, bus := newTestService(1 << 20)
	op := uuid.New()
	body := []byte("%PDF-1.7\n" + strings.Repeat("a page of the report\n", 500))
	f, err := svc.Put(context.Background(), op, alice, "  report.pdf ", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if f.Name != "report.pdf" || f.Size != int64(len(body)) || f.SHA256 != hex.EncodeToString(sum[:]) ||
		f.ContentType != "application/pdf" || f.UploadedBy != alice || f.OperationID != op {
		t.Fatalf("record: %+v", f)
	}
	key := op.String() + "/" + f.FileID.String()
	if !bytes.Equal(store.objects[key], body) || store.types[key] != "application/pdf" {
		t.Fatalf("object %q: %d bytes, %q", key, len(store.objects[key]), store.types[key])
	}
	if files.len() != 1 {
		t.Fatalf("%d records", files.len())
	}
	if e := bus.last(); e.FileID != f.FileID.String() || e.OperationID != op.String() || e.Deleted {
		t.Fatalf("event: %+v", e)
	}
	body2, err := svc.Open(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(body2)
	if !bytes.Equal(got, body) {
		t.Fatal("opened bytes differ")
	}
}

// A file shorter than the sniffed head, and an empty one, are kept too.
func TestPutSmallAndEmpty(t *testing.T) {
	svc, store, _, _ := newTestService(1 << 20)
	f, err := svc.Put(context.Background(), uuid.New(), alice, "notes.txt", strings.NewReader("hello"))
	if err != nil || f.Size != 5 || !strings.HasPrefix(f.ContentType, "text/plain") {
		t.Fatalf("small: %+v %v", f, err)
	}
	f, err = svc.Put(context.Background(), uuid.New(), alice, "empty", strings.NewReader(""))
	empty := sha256.Sum256(nil)
	if err != nil || f.Size != 0 || f.SHA256 != hex.EncodeToString(empty[:]) {
		t.Fatalf("empty: %+v %v", f, err)
	}
	if store.len() != 2 {
		t.Fatalf("%d objects", store.len())
	}
}

// The max is the largest kept: one byte past it keeps nothing.
func TestPutRefusesOverTheMax(t *testing.T) {
	svc, store, files, bus := newTestService(10)
	if _, err := svc.Put(context.Background(), uuid.New(), alice, "ten", strings.NewReader("0123456789")); err != nil {
		t.Fatalf("at the max: %v", err)
	}
	_, err := svc.Put(context.Background(), uuid.New(), alice, "eleven", strings.NewReader("0123456789a"))
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("over the max: %v", err)
	}
	if store.len() != 1 || files.len() != 1 || len(bus.events) != 1 {
		t.Fatalf("kept over the max: %d objects, %d records, %d events", store.len(), files.len(), len(bus.events))
	}
}

// A name it does not take is refused before a byte is read.
func TestPutRefusesABadName(t *testing.T) {
	svc, store, _, _ := newTestService(1 << 20)
	body := &countingReader{r: strings.NewReader("data")}
	_, err := svc.Put(context.Background(), uuid.New(), alice, "../etc/passwd", body)
	var bad *NameError
	if !errors.As(err, &bad) || body.n != 0 || store.len() != 0 {
		t.Fatalf("err %v, %d bytes read, %d objects", err, body.n, store.len())
	}
}

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// An upload that fails on the way, or whose record is not kept, leaves no
// object behind.
func TestPutLeavesNothingOnFailure(t *testing.T) {
	svc, store, files, _ := newTestService(1 << 20)
	broken := io.MultiReader(strings.NewReader(strings.Repeat("x", 5000)), errReader{})
	if _, err := svc.Put(context.Background(), uuid.New(), alice, "cut.bin", broken); err == nil {
		t.Fatal("a body that failed was kept")
	}
	files.insertErr = errors.New("mongo is down")
	if _, err := svc.Put(context.Background(), uuid.New(), alice, "a.bin", strings.NewReader("data")); err == nil {
		t.Fatal("kept without a record")
	}
	if store.len() != 0 || files.len() != 0 {
		t.Fatalf("left %d objects, %d records", store.len(), files.len())
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("the client went away") }

func TestRename(t *testing.T) {
	svc, _, _, bus := newTestService(1 << 20)
	f, _ := svc.Put(context.Background(), uuid.New(), alice, "a.txt", strings.NewReader("a"))
	r, err := svc.Rename(context.Background(), f.FileID, " b.txt ")
	if err != nil || r.Name != "b.txt" || bus.last().Deleted || len(bus.events) != 2 {
		t.Fatalf("renamed: %+v %v %d events", r, err, len(bus.events))
	}
	var bad *NameError
	if _, err := svc.Rename(context.Background(), f.FileID, "a/b"); !errors.As(err, &bad) {
		t.Fatalf("a path: %v", err)
	}
	if _, err := svc.Rename(context.Background(), uuid.New(), "c.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a file that is gone: %v", err)
	}
}

// A delete takes the bytes, then the record: a store that fails leaves the
// file whole, to delete again.
func TestDelete(t *testing.T) {
	svc, store, files, bus := newTestService(1 << 20)
	f, _ := svc.Put(context.Background(), uuid.New(), alice, "a.txt", strings.NewReader("a"))
	store.deleteErr = errors.New("seaweedfs is down")
	if err := svc.Delete(context.Background(), f.FileID); err == nil || files.len() != 1 || store.len() != 1 {
		t.Fatalf("store failed: %v, %d records, %d objects", err, files.len(), store.len())
	}
	store.deleteErr = nil
	if err := svc.Delete(context.Background(), f.FileID); err != nil || files.len() != 0 || store.len() != 0 {
		t.Fatalf("deleted: %v, %d records, %d objects", err, files.len(), store.len())
	}
	if e := bus.last(); !e.Deleted || e.FileID != f.FileID.String() {
		t.Fatalf("event: %+v", e)
	}
	if err := svc.Delete(context.Background(), f.FileID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("again: %v", err)
	}
}

// An operation's delete takes its files, and only its.
func TestDeleteByOperation(t *testing.T) {
	svc, store, files, _ := newTestService(1 << 20)
	gone, kept := uuid.New(), uuid.New()
	for _, op := range []uuid.UUID{gone, gone, kept} {
		if _, err := svc.Put(context.Background(), op, alice, "f", strings.NewReader("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.DeleteByOperation(context.Background(), gone); err != nil {
		t.Fatal(err)
	}
	if files.len() != 1 || store.len() != 1 {
		t.Fatalf("%d records, %d objects", files.len(), store.len())
	}
	for k := range store.objects {
		if !strings.HasPrefix(k, kept.String()+"/") {
			t.Fatalf("kept %q", k)
		}
	}
}

func TestCleanName(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{
		{"report.pdf", "report.pdf", true},
		{"  spaced name.txt  ", "spaced name.txt", true},
		{"Звіт 2026.docx", "Звіт 2026.docx", true},
		{".bashrc", ".bashrc", true},
		{"", "", false},
		{"   ", "", false},
		{".", "", false},
		{"..", "", false},
		{"a/b", "", false},
		{`a\b`, "", false},
		{"tab\there", "", false},
		{"bad\xffutf8", "", false},
		{strings.Repeat("a", MaxNameLen), strings.Repeat("a", MaxNameLen), true},
		{strings.Repeat("a", MaxNameLen+1), "", false},
	} {
		got, err := CleanName(tc.in)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("CleanName(%q) = %q, %v", tc.in, got, err)
		}
		var bad *NameError
		if err != nil && !errors.As(err, &bad) {
			t.Errorf("CleanName(%q): %T, not a *NameError", tc.in, err)
		}
	}
}
