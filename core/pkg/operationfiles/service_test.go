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

// memFiles is the file repository in memory, as the real one reads and
// writes: a file marked deleted is left out of all but FindByFileID and
// Marked. uuid.Nil stands for a file of no group. insertErr fails inserts.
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
	if f.CreateAt.IsZero() {
		f.CreateAt = time.Now().UTC()
	}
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

func (m *memFiles) GroupIDsMatching(_ context.Context, op uuid.UUID, search string) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, f := range m.files {
		if f.OperationID == op && f.DeletedAt == nil && strings.Contains(strings.ToLower(f.Name), strings.ToLower(search)) && !seen[f.GroupID] {
			seen[f.GroupID] = true
			ids = append(ids, f.GroupID)
		}
	}
	return ids, nil
}

func (m *memFiles) FilesOfGroups(_ context.Context, ids []uuid.UUID, limit int64) ([]models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.OperationFile
	for _, f := range m.files {
		for _, id := range ids {
			if f.GroupID == id && f.DeletedAt == nil && int64(len(out)) < limit {
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func (m *memFiles) Rename(_ context.Context, id uuid.UUID, name string) (*models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[id]
	if !ok || f.DeletedAt != nil {
		return nil, repository.ErrNotFound
	}
	f.Name = name
	m.files[id] = f
	return &f, nil
}

func (m *memFiles) Move(_ context.Context, id, from, to uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[id]
	if !ok || f.DeletedAt != nil || f.GroupID != from {
		return false, nil
	}
	f.GroupID = to
	m.files[id] = f
	return true, nil
}

func (m *memFiles) Mark(_ context.Context, id uuid.UUID, at time.Time) (*models.OperationFile, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[id]
	if !ok || f.DeletedAt != nil {
		return nil, false, nil
	}
	was := f
	f.DeletedAt = &at
	m.files[id] = f
	return &was, true, nil
}

func (m *memFiles) MarkGroup(_ context.Context, group uuid.UUID, at time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for id, f := range m.files {
		if f.GroupID == group && f.DeletedAt == nil {
			f.DeletedAt = &at
			m.files[id] = f
			n++
		}
	}
	return n, nil
}

func (m *memFiles) Marked(_ context.Context, limit int64) ([]models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.OperationFile
	for _, f := range m.files {
		if f.DeletedAt != nil && int64(len(out)) < limit {
			out = append(out, f)
		}
	}
	return out, nil
}

func (m *memFiles) Records(_ context.Context, group uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, f := range m.files {
		if f.GroupID == group {
			n++
		}
	}
	return n, nil
}

func (m *memFiles) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.files[id]
	delete(m.files, id)
	return ok, nil
}

func (m *memFiles) Counts(_ context.Context) (map[uuid.UUID]repository.OperationFileCount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[uuid.UUID]repository.OperationFileCount{}
	for _, f := range m.files {
		if f.DeletedAt != nil || f.GroupID == uuid.Nil {
			continue
		}
		c := out[f.GroupID]
		c.Files++
		c.Size += f.Size
		out[f.GroupID] = c
	}
	return out, nil
}

func (m *memFiles) Ungrouped(_ context.Context, ids []uuid.UUID) ([]models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.OperationFile
	for _, f := range m.files {
		if f.DeletedAt != nil {
			continue
		}
		lost := f.GroupID == uuid.Nil
		for _, id := range ids {
			lost = lost || f.GroupID == id
		}
		if lost {
			out = append(out, f)
		}
	}
	return out, nil
}

func (m *memFiles) SetGroup(_ context.Context, id, group uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	f.GroupID = group
	m.files[id] = f
	return nil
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

func (m *memFiles) get(id uuid.UUID) models.OperationFile {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.files[id]
}

// memGroups is the group repository in memory, its writes as conditional
// as the real one's.
type memGroups struct {
	repository.IOperationFileGroupRepository
	mu     sync.Mutex
	groups map[uuid.UUID]models.OperationFileGroup
}

func newMemGroups() *memGroups { return &memGroups{groups: map[uuid.UUID]models.OperationFileGroup{}} }

func (m *memGroups) Insert(_ context.Context, g *models.OperationFileGroup) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g.CreateAt.IsZero() {
		g.CreateAt = time.Now().UTC()
	}
	m.groups[g.GroupID] = *g
	return nil
}

func (m *memGroups) FindByGroupID(_ context.Context, id uuid.UUID) (*models.OperationFileGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &g, nil
}

func (m *memGroups) Rename(_ context.Context, id uuid.UUID, name string) (*models.OperationFileGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || g.DeletingAt != nil {
		return nil, repository.ErrNotFound
	}
	g.Name = name
	m.groups[id] = g
	return &g, nil
}

func (m *memGroups) Add(_ context.Context, id uuid.UUID, files, size int64) (*models.OperationFileGroup, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || (files > 0 && g.DeletingAt != nil) {
		return nil, false, nil
	}
	g.Files += files
	g.Size += size
	m.groups[id] = g
	return &g, true, nil
}

func (m *memGroups) DeleteIfEmpty(_ context.Context, id uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || g.Files > 0 {
		return false, nil
	}
	delete(m.groups, id)
	return true, nil
}

func (m *memGroups) Delete(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.groups, id)
	return nil
}

func (m *memGroups) MarkDeleting(_ context.Context, id uuid.UUID, at time.Time) (*models.OperationFileGroup, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || g.DeletingAt != nil {
		return nil, false, nil
	}
	g.DeletingAt = &at
	m.groups[id] = g
	return &g, true, nil
}

func (m *memGroups) Deleting(_ context.Context) ([]models.OperationFileGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.OperationFileGroup
	for _, g := range m.groups {
		if g.DeletingAt != nil {
			out = append(out, g)
		}
	}
	return out, nil
}

func (m *memGroups) All(_ context.Context) ([]models.OperationFileGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.OperationFileGroup
	for _, g := range m.groups {
		out = append(out, g)
	}
	return out, nil
}

func (m *memGroups) SetCounts(_ context.Context, id uuid.UUID, files, size int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.groups[id]
	g.Files, g.Size = files, size
	m.groups[id] = g
	return nil
}

func (m *memGroups) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, g := range m.groups {
		if g.OperationID == op {
			delete(m.groups, id)
		}
	}
	return nil
}

func (m *memGroups) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.groups)
}

func (m *memGroups) get(id uuid.UUID) (models.OperationFileGroup, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	return g, ok
}

// memStrategies is the distribution strategy repository in memory.
type memStrategies struct {
	repository.IDistributionStrategyRepository
	mu   sync.Mutex
	list []models.DistributionStrategy
}

func (m *memStrategies) Insert(_ context.Context, d *models.DistributionStrategy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d.CreateAt.IsZero() {
		d.CreateAt = time.Now().UTC()
	}
	m.list = append(m.list, *d)
	return nil
}

func (m *memStrategies) FindByID(_ context.Context, id uuid.UUID) (*models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range m.list {
		if d.StrategyID == id {
			return &d, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memStrategies) ListByFile(_ context.Context, file uuid.UUID) ([]models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range m.list {
		if d.FileID == file {
			out = append(out, d)
		}
	}
	return out, nil
}

func (m *memStrategies) CountByFile(ctx context.Context, file uuid.UUID) (int64, error) {
	l, _ := m.ListByFile(ctx, file)
	return int64(len(l)), nil
}

func (m *memStrategies) Update(_ context.Context, id uuid.UUID, downloads int64, active bool, until *time.Time) (*models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		if m.list[i].StrategyID == id {
			m.list[i].AvailableDownloads, m.list[i].Active, m.list[i].ActiveUntil = downloads, active, until
			d := m.list[i]
			return &d, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memStrategies) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		if m.list[i].StrategyID == id {
			m.list = append(m.list[:i], m.list[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *memStrategies) removeWhere(gone func(models.DistributionStrategy) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.list[:0]
	for _, d := range m.list {
		if !gone(d) {
			kept = append(kept, d)
		}
	}
	m.list = kept
}

func (m *memStrategies) DeleteByFileID(_ context.Context, file uuid.UUID) error {
	m.removeWhere(func(d models.DistributionStrategy) bool { return d.FileID == file })
	return nil
}

func (m *memStrategies) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	m.removeWhere(func(d models.DistributionStrategy) bool { return d.OperationID == op })
	return nil
}

func (m *memStrategies) FileIDs(_ context.Context) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, d := range m.list {
		if !seen[d.FileID] {
			seen[d.FileID] = true
			ids = append(ids, d.FileID)
		}
	}
	return ids, nil
}

func (m *memStrategies) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.list)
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

func (b *busLog) len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.events)
}

type rig struct {
	svc        *Service
	store      *memStore
	files      *memFiles
	groups     *memGroups
	strategies *memStrategies
	bus        *busLog
}

func newRig(maxSize int64) *rig {
	r := &rig{store: newMemStore(), files: newMemFiles(), groups: newMemGroups(), strategies: &memStrategies{}, bus: &busLog{}}
	r.svc = NewService(r.files, r.groups, r.strategies, r.store, r.bus, Config{MaxSize: maxSize}, zap.NewNop())
	return r
}

var alice = models.ModuleActor{Type: "user", ID: "u-1", Name: "alice"}

// put uploads content as name into a new group named group.
func (r *rig) put(t *testing.T, op uuid.UUID, group, name, content string) *models.OperationFile {
	t.Helper()
	f, err := r.svc.Put(context.Background(), op, Target{GroupName: group}, alice, name, strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// putInto uploads content as name into the group id.
func (r *rig) putInto(t *testing.T, op, id uuid.UUID, name, content string) *models.OperationFile {
	t.Helper()
	f, err := r.svc.Put(context.Background(), op, Target{GroupID: id}, alice, name, strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (r *rig) group(t *testing.T, id uuid.UUID) models.OperationFileGroup {
	t.Helper()
	g, ok := r.groups.get(id)
	if !ok {
		t.Fatalf("group %s is gone", id)
	}
	return g
}

// A file is kept as it came, under its operation, in a new group named as
// the upload said: the record says its size, SHA-256, the type its first
// bytes say and who uploaded it, the object has that type, the group counts
// it, and the operation's lists hear of it.
func TestPutKeepsTheFile(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	body := []byte("%PDF-1.7\n" + strings.Repeat("a page of the report\n", 500))
	f, err := r.svc.Put(context.Background(), op, Target{GroupName: "  Q4 report "}, alice, "  report.pdf ", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if f.Name != "report.pdf" || f.Size != int64(len(body)) || f.SHA256 != hex.EncodeToString(sum[:]) ||
		f.ContentType != "application/pdf" || f.UploadedBy != alice || f.OperationID != op || f.GroupID == uuid.Nil {
		t.Fatalf("record: %+v", f)
	}
	g := r.group(t, f.GroupID)
	if g.Name != "Q4 report" || g.Files != 1 || g.Size != int64(len(body)) || g.OperationID != op || g.CreatedBy != alice {
		t.Fatalf("group: %+v", g)
	}
	key := op.String() + "/" + f.FileID.String()
	if !bytes.Equal(r.store.objects[key], body) || r.store.types[key] != "application/pdf" {
		t.Fatalf("object %q: %d bytes, %q", key, len(r.store.objects[key]), r.store.types[key])
	}
	if e := r.bus.last(); e.FileID != f.FileID.String() || e.GroupID != f.GroupID.String() || e.OperationID != op.String() || e.Deleted {
		t.Fatalf("event: %+v", e)
	}
	opened, err := r.svc.Open(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(opened)
	if !bytes.Equal(got, body) {
		t.Fatal("opened bytes differ")
	}
}

// A file uploaded into a group is counted in it; a group of another
// operation, or one deleted, is refused before a byte is read.
func TestPutIntoAGroup(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	first := r.put(t, op, "tools", "a.txt", "aaaa")
	second := r.putInto(t, op, first.GroupID, "b.txt", "bb")
	if second.GroupID != first.GroupID {
		t.Fatalf("not in the group: %+v", second)
	}
	if g := r.group(t, first.GroupID); g.Files != 2 || g.Size != 6 || g.Name != "tools" {
		t.Fatalf("group: %+v", g)
	}
	body := &countingReader{r: strings.NewReader("data")}
	if _, err := r.svc.Put(context.Background(), uuid.New(), Target{GroupID: first.GroupID}, alice, "c.txt", body); !errors.Is(err, ErrGroupGone) || body.n != 0 {
		t.Fatalf("another operation's group: %v, %d bytes read", err, body.n)
	}
	if _, err := r.svc.Put(context.Background(), op, Target{GroupID: uuid.New()}, alice, "c.txt", strings.NewReader("x")); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("no such group: %v", err)
	}
	if err := r.svc.DeleteGroup(context.Background(), first.GroupID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Put(context.Background(), op, Target{GroupID: first.GroupID}, alice, "c.txt", strings.NewReader("x")); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("a deleted group: %v", err)
	}
}

// onRead runs do on the first read: something happening while an upload
// streams.
type onRead struct {
	r    io.Reader
	do   func()
	done bool
}

func (o *onRead) Read(p []byte) (int, error) {
	if !o.done {
		o.done = true
		o.do()
	}
	return o.r.Read(p)
}

// A group deleted while a file streams into it refuses it at the end: the
// object is dropped, no record kept, and the group's delete finishes.
func TestPutIntoAGroupDeletedMeanwhile(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	first := r.put(t, op, "loot", "a.txt", "a")
	body := &onRead{r: strings.NewReader("late"), do: func() {
		if err := r.svc.DeleteGroup(context.Background(), first.GroupID); err != nil {
			t.Error(err)
		}
	}}
	if _, err := r.svc.Put(context.Background(), op, Target{GroupID: first.GroupID}, alice, "b.txt", body); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("into a group deleted meanwhile: %v", err)
	}
	r.svc.Sweep(context.Background())
	if r.store.len() != 0 || r.files.len() != 0 || r.groups.len() != 0 {
		t.Fatalf("left %d objects, %d records, %d groups", r.store.len(), r.files.len(), r.groups.len())
	}
}

// A file shorter than the sniffed head, and an empty one, are kept too.
func TestPutSmallAndEmpty(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "notes", "notes.txt", "hello")
	if f.Size != 5 || !strings.HasPrefix(f.ContentType, "text/plain") {
		t.Fatalf("small: %+v", f)
	}
	f = r.put(t, uuid.New(), "empty", "empty", "")
	empty := sha256.Sum256(nil)
	if f.Size != 0 || f.SHA256 != hex.EncodeToString(empty[:]) || r.group(t, f.GroupID).Files != 1 {
		t.Fatalf("empty: %+v", f)
	}
	if r.store.len() != 2 {
		t.Fatalf("%d objects", r.store.len())
	}
}

// The max is the largest kept: one byte past it keeps nothing, no group
// either.
func TestPutRefusesOverTheMax(t *testing.T) {
	r := newRig(10)
	r.put(t, uuid.New(), "ten", "ten", "0123456789")
	_, err := r.svc.Put(context.Background(), uuid.New(), Target{GroupName: "eleven"}, alice, "eleven", strings.NewReader("0123456789a"))
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("over the max: %v", err)
	}
	if r.store.len() != 1 || r.files.len() != 1 || r.groups.len() != 1 || r.bus.len() != 1 {
		t.Fatalf("kept over the max: %d objects, %d records, %d groups, %d events", r.store.len(), r.files.len(), r.groups.len(), r.bus.len())
	}
}

// A file's name, or a new group's, it does not take is refused before a
// byte is read.
func TestPutRefusesABadName(t *testing.T) {
	r := newRig(1 << 20)
	for _, tc := range []struct{ group, name string }{
		{"loot", "../etc/passwd"},
		{"   ", "a.txt"},
		{"tab\there", "a.txt"},
	} {
		body := &countingReader{r: strings.NewReader("data")}
		_, err := r.svc.Put(context.Background(), uuid.New(), Target{GroupName: tc.group}, alice, tc.name, body)
		var bad *NameError
		if !errors.As(err, &bad) || body.n != 0 || r.store.len() != 0 || r.groups.len() != 0 {
			t.Fatalf("%q in %q: err %v, %d bytes read, %d objects, %d groups", tc.name, tc.group, err, body.n, r.store.len(), r.groups.len())
		}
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
// object, no new group, and an existing group counting what it held.
func TestPutLeavesNothingOnFailure(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	broken := io.MultiReader(strings.NewReader(strings.Repeat("x", 5000)), errReader{})
	if _, err := r.svc.Put(context.Background(), op, Target{GroupName: "cut"}, alice, "cut.bin", broken); err == nil {
		t.Fatal("a body that failed was kept")
	}
	kept := r.put(t, op, "kept", "kept.txt", "kept")
	r.files.insertErr = errors.New("mongo is down")
	if _, err := r.svc.Put(context.Background(), op, Target{GroupName: "new"}, alice, "a.bin", strings.NewReader("data")); err == nil {
		t.Fatal("kept without a record, in a new group")
	}
	if _, err := r.svc.Put(context.Background(), op, Target{GroupID: kept.GroupID}, alice, "b.bin", strings.NewReader("data")); err == nil {
		t.Fatal("kept without a record, in a group")
	}
	if r.store.len() != 1 || r.files.len() != 1 || r.groups.len() != 1 {
		t.Fatalf("left %d objects, %d records, %d groups", r.store.len(), r.files.len(), r.groups.len())
	}
	if g := r.group(t, kept.GroupID); g.Files != 1 || g.Size != 4 {
		t.Fatalf("the group's counts: %+v", g)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("the client went away") }

// A file's name and its group's are their own: renaming one leaves the
// other.
func TestRename(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "a.txt", "a.txt", "a")
	renamed, err := r.svc.Rename(context.Background(), f.FileID, " b.txt ")
	if err != nil || renamed.Name != "b.txt" || r.group(t, f.GroupID).Name != "a.txt" || r.bus.last().Deleted {
		t.Fatalf("renamed the file: %+v %v, group %q", renamed, err, r.group(t, f.GroupID).Name)
	}
	var bad *NameError
	if _, err := r.svc.Rename(context.Background(), f.FileID, "a/b"); !errors.As(err, &bad) {
		t.Fatalf("a path: %v", err)
	}
	if _, err := r.svc.Rename(context.Background(), uuid.New(), "c.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a file that is gone: %v", err)
	}

	g, err := r.svc.RenameGroup(context.Background(), f.GroupID, " Loot / host-a ")
	if err != nil || g.Name != "Loot / host-a" || r.files.get(f.FileID).Name != "b.txt" {
		t.Fatalf("renamed the group: %+v %v", g, err)
	}
	if e := r.bus.last(); e.GroupID != f.GroupID.String() || e.FileID != "" || e.Deleted {
		t.Fatalf("event: %+v", e)
	}
	if _, err := r.svc.RenameGroup(context.Background(), f.GroupID, ""); !errors.As(err, &bad) {
		t.Fatalf("no name: %v", err)
	}
	if _, err := r.svc.RenameGroup(context.Background(), uuid.New(), "x"); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("a group that is gone: %v", err)
	}
}

// A delete takes a file out of its group at once, its bytes and record
// after: a store that fails leaves the bytes for the sweep, the file gone
// from view meanwhile. The group's last file takes the group with it.
func TestDelete(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "pair", "a.txt", "aaa")
	b := r.putInto(t, op, a.GroupID, "b.txt", "b")

	r.store.deleteErr = errors.New("seaweedfs is down")
	if err := r.svc.Delete(context.Background(), a.FileID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Get(context.Background(), a.FileID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a deleted file read: %v", err)
	}
	if g := r.group(t, a.GroupID); g.Files != 1 || g.Size != 1 {
		t.Fatalf("the group's counts: %+v", g)
	}
	if r.files.len() != 2 || r.store.len() != 2 {
		t.Fatalf("the store failed: %d records, %d objects", r.files.len(), r.store.len())
	}
	if e := r.bus.last(); !e.Deleted || e.FileID != a.FileID.String() {
		t.Fatalf("event: %+v", e)
	}
	r.store.deleteErr = nil
	r.svc.Sweep(context.Background())
	if r.files.len() != 1 || r.store.len() != 1 {
		t.Fatalf("swept: %d records, %d objects", r.files.len(), r.store.len())
	}
	if err := r.svc.Delete(context.Background(), a.FileID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("again: %v", err)
	}

	if err := r.svc.Delete(context.Background(), b.FileID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Group(context.Background(), a.GroupID); !errors.Is(err, ErrGroupGone) || r.groups.len() != 0 {
		t.Fatalf("the last file's group: %v, %d groups", err, r.groups.len())
	}
	if r.files.len() != 0 || r.store.len() != 0 {
		t.Fatalf("left %d records, %d objects", r.files.len(), r.store.len())
	}
}

// A file moves to another group of its operation, counted out of one and
// into the other; the group it leaves goes when that was its last file. A
// group gone, or another operation's, is refused and nothing moves.
func TestMove(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a1 := r.put(t, op, "A", "a1.txt", "11")
	a2 := r.putInto(t, op, a1.GroupID, "a2.txt", "2")
	b := r.put(t, op, "B", "b.txt", "bbbb")

	moved, err := r.svc.Move(context.Background(), a1.FileID, b.GroupID)
	if err != nil || moved.GroupID != b.GroupID || r.files.get(a1.FileID).GroupID != b.GroupID {
		t.Fatalf("moved: %+v %v", moved, err)
	}
	if ga, gb := r.group(t, a1.GroupID), r.group(t, b.GroupID); ga.Files != 1 || ga.Size != 1 || gb.Files != 2 || gb.Size != 6 {
		t.Fatalf("counts: A %+v, B %+v", ga, gb)
	}
	if same, err := r.svc.Move(context.Background(), a1.FileID, b.GroupID); err != nil || same.GroupID != b.GroupID || r.group(t, b.GroupID).Files != 2 {
		t.Fatalf("to its own group: %+v %v", same, err)
	}

	other := r.put(t, uuid.New(), "elsewhere", "x.txt", "x")
	if _, err := r.svc.Move(context.Background(), a2.FileID, other.GroupID); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("to another operation's group: %v", err)
	}
	if _, err := r.svc.Move(context.Background(), a2.FileID, uuid.New()); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("to no group: %v", err)
	}
	if _, err := r.svc.Move(context.Background(), uuid.New(), b.GroupID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a file that is gone: %v", err)
	}
	if g := r.group(t, a1.GroupID); g.Files != 1 || r.files.get(a2.FileID).GroupID != a1.GroupID {
		t.Fatalf("a refused move moved: %+v", g)
	}

	// The last file of A: A goes.
	if _, err := r.svc.Move(context.Background(), a2.FileID, b.GroupID); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.groups.get(a1.GroupID); ok {
		t.Fatal("a group left with no file stayed")
	}
	if g := r.group(t, b.GroupID); g.Files != 3 || g.Size != 7 {
		t.Fatalf("B: %+v", g)
	}
}

// A group's delete takes it and its files out of view at once; the sweep
// removes their bytes and records, then the group's.
func TestDeleteGroup(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "three", "a.txt", "a")
	b := r.putInto(t, op, a.GroupID, "b.txt", "b")
	r.putInto(t, op, a.GroupID, "c.txt", "c")
	kept := r.put(t, op, "kept", "k.txt", "k")

	if err := r.svc.DeleteGroup(context.Background(), a.GroupID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Group(context.Background(), a.GroupID); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("a deleted group read: %v", err)
	}
	if _, err := r.svc.Get(context.Background(), b.FileID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a deleted group's file read: %v", err)
	}
	if e := r.bus.last(); !e.Deleted || e.GroupID != a.GroupID.String() || e.FileID != "" {
		t.Fatalf("event: %+v", e)
	}
	if err := r.svc.DeleteGroup(context.Background(), a.GroupID); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("again: %v", err)
	}
	r.svc.Sweep(context.Background())
	if r.groups.len() != 1 || r.files.len() != 1 || r.store.len() != 1 || r.group(t, kept.GroupID).Files != 1 {
		t.Fatalf("swept: %d groups, %d records, %d objects", r.groups.len(), r.files.len(), r.store.len())
	}
}

// A file an upload counted in just before its group was deleted lands
// after the delete: the group waits for it, a sweep takes it with the
// others. One that never lands (a core stopped between the two writes) is
// waited for a minute.
func TestDeleteGroupWaitsForALandingFile(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "busy", "a.txt", "a")
	// An upload counted in, its record not yet kept.
	if _, ok, _ := r.groups.Add(context.Background(), a.GroupID, 1, 4); !ok {
		t.Fatal("not counted in")
	}
	if err := r.svc.DeleteGroup(context.Background(), a.GroupID); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(context.Background())
	if _, ok := r.groups.get(a.GroupID); !ok {
		t.Fatal("the group went before its landing file")
	}
	late := &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: a.GroupID, Name: "late.txt", Size: 4}
	if err := r.files.Insert(context.Background(), late); err != nil {
		t.Fatal(err)
	}
	r.store.objects[op.String()+"/"+late.FileID.String()] = []byte("late")
	r.svc.Sweep(context.Background())
	if r.groups.len() != 0 || r.files.len() != 0 || r.store.len() != 0 {
		t.Fatalf("after it landed: %d groups, %d records, %d objects", r.groups.len(), r.files.len(), r.store.len())
	}

	b := r.put(t, op, "stuck", "b.txt", "b")
	_, _, _ = r.groups.Add(context.Background(), b.GroupID, 1, 4) // never lands
	if err := r.svc.DeleteGroup(context.Background(), b.GroupID); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(context.Background())
	if _, ok := r.groups.get(b.GroupID); !ok {
		t.Fatal("not waited for")
	}
	r.svc.now = func() time.Time { return time.Now().UTC().Add(landingWait + time.Second) }
	r.svc.Sweep(context.Background())
	if r.groups.len() != 0 {
		t.Fatal("waited past a minute")
	}
}

// A repair counts each group anew, removes a group that holds nothing, and
// gives a file of no group, or of a group that is gone, a group of its own
// named as it, made when it was uploaded.
func TestRepair(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	off := r.put(t, op, "off", "a.txt", "aaa")
	r.putInto(t, op, off.GroupID, "b.txt", "bb")
	_ = r.groups.SetCounts(context.Background(), off.GroupID, 7, 70)
	empty := &models.OperationFileGroup{GroupID: uuid.New(), OperationID: op, Name: "empty", Files: 1, Size: 1}
	_ = r.groups.Insert(context.Background(), empty)
	uploaded := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	before := &models.OperationFile{FileID: uuid.New(), OperationID: op, Name: "from before groups.txt", Size: 9, UploadedBy: alice}
	before.CreateAt = uploaded
	_ = r.files.Insert(context.Background(), before)
	lost := &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: uuid.New(), Name: "lost.bin", Size: 5}
	_ = r.files.Insert(context.Background(), lost)

	r.svc.Repair(context.Background())
	if g := r.group(t, off.GroupID); g.Files != 2 || g.Size != 5 {
		t.Fatalf("recounted: %+v", g)
	}
	if _, ok := r.groups.get(empty.GroupID); ok {
		t.Fatal("a group holding nothing stayed")
	}
	for _, f := range []*models.OperationFile{before, lost} {
		got := r.files.get(f.FileID)
		g, ok := r.groups.get(got.GroupID)
		if !ok || got.GroupID == f.GroupID || g.Name != f.Name || g.Files != 1 || g.Size != f.Size || g.OperationID != op {
			t.Fatalf("%s: in %+v (%v)", f.Name, g, ok)
		}
	}
	if g, _ := r.groups.get(r.files.get(before.FileID).GroupID); !g.CreateAt.Equal(uploaded) || g.CreatedBy != alice {
		t.Fatalf("made when uploaded, by its uploader: %+v", g)
	}
	if r.groups.len() != 3 {
		t.Fatalf("%d groups", r.groups.len())
	}
}

// The one file of each group that holds one, for the list; a group whose
// count says one but holds two shows as a group.
func TestSoleFiles(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	one := r.put(t, op, "one", "one.txt", "1")
	two := r.put(t, op, "two", "a.txt", "a")
	r.putInto(t, op, two.GroupID, "b.txt", "b")
	off := r.put(t, op, "off", "c.txt", "c")
	_ = r.files.Insert(context.Background(), &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: off.GroupID, Name: "d.txt"})

	groups := []models.OperationFileGroup{r.group(t, one.GroupID), r.group(t, two.GroupID), r.group(t, off.GroupID)}
	sole, err := r.svc.SoleFiles(context.Background(), groups)
	if err != nil || len(sole) != 1 || sole[one.GroupID] == nil || sole[one.GroupID].FileID != one.FileID {
		t.Fatalf("sole files: %v %v", sole, err)
	}
}

// A search of the groups list matches a group by its files too.
func TestGroupFilter(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	tools := r.put(t, op, "tools", "Implant.exe", "MZ")
	r.put(t, op, "notes", "notes.txt", "n")
	if f, err := r.svc.GroupFilter(context.Background(), op, ""); err != nil || f.Search != "" || f.Holding != nil {
		t.Fatalf("no search: %+v %v", f, err)
	}
	f, err := r.svc.GroupFilter(context.Background(), op, "implant")
	if err != nil || f.Search != "implant" || len(f.Holding) != 1 || f.Holding[0] != tools.GroupID {
		t.Fatalf("a file's name: %+v %v", f, err)
	}
}

// An operation's delete takes its files and groups, and only its.
func TestDeleteByOperation(t *testing.T) {
	r := newRig(1 << 20)
	gone, kept := uuid.New(), uuid.New()
	g := r.put(t, gone, "g", "f", "x")
	r.putInto(t, gone, g.GroupID, "f2", "x")
	r.put(t, kept, "k", "f", "x")
	if err := r.svc.DeleteByOperation(context.Background(), gone); err != nil {
		t.Fatal(err)
	}
	if r.files.len() != 1 || r.store.len() != 1 || r.groups.len() != 1 {
		t.Fatalf("%d records, %d objects, %d groups", r.files.len(), r.store.len(), r.groups.len())
	}
	for k := range r.store.objects {
		if !strings.HasPrefix(k, kept.String()+"/") {
			t.Fatalf("kept %q", k)
		}
	}
}

// Start repairs, then sweeps when kicked: a group's delete finishes in the
// background.
func TestStartSweepsWhenKicked(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "g", "a.txt", "a")
	r.svc.Start()
	defer r.svc.Stop()
	if err := r.svc.DeleteGroup(context.Background(), f.GroupID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for r.groups.len() != 0 || r.files.len() != 0 || r.store.len() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("not swept: %d groups, %d records, %d objects", r.groups.len(), r.files.len(), r.store.len())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A file's distribution strategies: made, listed oldest first, changed and
// deleted, each change heard by the file's group; input refused, a file
// gone, a strategy gone, and one past the most a file has.
func TestStrategies(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	f := r.put(t, op, "tools", "implant.exe", "MZ")
	until := time.Date(2026, 12, 1, 18, 30, 0, 123456789, time.FixedZone("EET", 2*3600))

	first, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: 3, Active: true, ActiveUntil: &until})
	if err != nil {
		t.Fatal(err)
	}
	if first.FileID != f.FileID || first.OperationID != op || first.AvailableDownloads != 3 || !first.Active || first.CreatedBy != alice ||
		first.ActiveUntil == nil || !first.ActiveUntil.Equal(until.Truncate(time.Millisecond)) || first.ActiveUntil.Location() != time.UTC {
		t.Fatalf("made: %+v", first)
	}
	if e := r.bus.last(); e.FileID != f.FileID.String() || e.GroupID != f.GroupID.String() || e.Deleted {
		t.Fatalf("event: %+v", e)
	}
	second, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: 0})
	if err != nil || second.ActiveUntil != nil || second.Active {
		t.Fatalf("no end, off: %+v %v", second, err)
	}
	list, err := r.svc.Strategies(context.Background(), f.FileID)
	if err != nil || len(list) != 2 || list[0].StrategyID != first.StrategyID {
		t.Fatalf("listed: %v %v", list, err)
	}

	updated, err := r.svc.UpdateStrategy(context.Background(), first.StrategyID, StrategyInput{AvailableDownloads: 10, Active: false})
	if err != nil || updated.AvailableDownloads != 10 || updated.Active || updated.ActiveUntil != nil {
		t.Fatalf("changed: %+v %v", updated, err)
	}
	var bad *StrategyError
	if _, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: -1}); !errors.As(err, &bad) {
		t.Fatalf("fewer than none: %v", err)
	}
	if _, err := r.svc.UpdateStrategy(context.Background(), first.StrategyID, StrategyInput{AvailableDownloads: -1}); !errors.As(err, &bad) {
		t.Fatalf("changed to fewer than none: %v", err)
	}
	if _, err := r.svc.UpdateStrategy(context.Background(), uuid.New(), StrategyInput{}); !errors.Is(err, ErrStrategyGone) {
		t.Fatalf("a strategy gone: %v", err)
	}
	if _, err := r.svc.CreateStrategy(context.Background(), uuid.New(), alice, StrategyInput{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("for a file gone: %v", err)
	}

	if err := r.svc.DeleteStrategy(context.Background(), second.StrategyID); err != nil {
		t.Fatal(err)
	}
	if err := r.svc.DeleteStrategy(context.Background(), second.StrategyID); !errors.Is(err, ErrStrategyGone) {
		t.Fatalf("deleted again: %v", err)
	}
	if list, _ := r.svc.Strategies(context.Background(), f.FileID); len(list) != 1 {
		t.Fatalf("after the delete: %v", list)
	}

	for i := r.strategies.len(); i < MaxStrategiesPerFile; i++ {
		if _, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: 1}); !errors.As(err, &bad) {
		t.Fatalf("one past the most: %v", err)
	}
}

// A file's strategies go with it: its delete, its group's, its operation's.
// A strategy of a file deleted is gone at once; a repair removes those a
// file gone left.
func TestStrategiesGoWithTheirFile(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "pair", "a.txt", "a")
	b := r.putInto(t, op, a.GroupID, "b.txt", "b")
	other := r.put(t, uuid.New(), "elsewhere", "c.txt", "c")
	on := func(f *models.OperationFile) *models.DistributionStrategy {
		d, err := r.svc.CreateStrategy(context.Background(), f.FileID, alice, StrategyInput{AvailableDownloads: 1, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	ofA := on(a)
	on(b)
	on(other)

	if err := r.svc.Delete(context.Background(), a.FileID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Strategy(context.Background(), ofA.StrategyID); !errors.Is(err, ErrStrategyGone) || r.strategies.len() != 2 {
		t.Fatalf("a deleted file's strategy: %v, %d left", err, r.strategies.len())
	}
	if err := r.svc.DeleteGroup(context.Background(), b.GroupID); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(context.Background())
	if r.strategies.len() != 1 {
		t.Fatalf("after the group's delete: %d left", r.strategies.len())
	}
	if err := r.svc.DeleteByOperation(context.Background(), other.OperationID); err != nil {
		t.Fatal(err)
	}
	if r.strategies.len() != 0 {
		t.Fatalf("after the operation's delete: %d left", r.strategies.len())
	}

	kept := r.put(t, op, "kept", "k.txt", "k")
	on(kept)
	_ = r.strategies.Insert(context.Background(), &models.DistributionStrategy{StrategyID: uuid.New(), FileID: uuid.New(), OperationID: op})
	r.svc.Repair(context.Background())
	if r.strategies.len() != 1 {
		t.Fatalf("a gone file's strategy stayed, or a kept one went: %d", r.strategies.len())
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

// A group's name is only shown: a slash, a dot are fine.
func TestCleanGroupName(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{
		{"Loot / host-a", "Loot / host-a", true},
		{"  tools  ", "tools", true},
		{"..", "..", true},
		{"Звіти", "Звіти", true},
		{"", "", false},
		{"  ", "", false},
		{"new\nline", "", false},
		{"bad\xffutf8", "", false},
		{strings.Repeat("g", MaxNameLen), strings.Repeat("g", MaxNameLen), true},
		{strings.Repeat("g", MaxNameLen+1), "", false},
	} {
		got, err := CleanGroupName(tc.in)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("CleanGroupName(%q) = %q, %v", tc.in, got, err)
		}
		var bad *NameError
		if err != nil && !errors.As(err, &bad) {
			t.Errorf("CleanGroupName(%q): %T, not a *NameError", tc.in, err)
		}
	}
}
