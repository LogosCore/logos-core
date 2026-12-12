package operationfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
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

func (m *memFiles) FindByFileIDs(_ context.Context, ids []uuid.UUID) ([]models.OperationFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.OperationFile{}
	for _, id := range ids {
		if f, ok := m.files[id]; ok {
			out = append(out, f)
		}
	}
	return out, nil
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

func (m *memGroups) SetKeep(_ context.Context, id uuid.UUID, keep bool) (*models.OperationFileGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || g.DeletingAt != nil {
		return nil, repository.ErrNotFound
	}
	g.Keep = keep
	m.groups[id] = g
	return &g, nil
}

func (m *memGroups) SetIdleSince(_ context.Context, id uuid.UUID, since *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.groups[id]
	if !ok || g.DeletingAt != nil {
		return nil
	}
	if since == nil {
		g.IdleSince = nil
	} else {
		t := *since
		g.IdleSince = &t
	}
	m.groups[id] = g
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
	// beforeWrite, when set, runs (once, under the lock) before the next
	// Update or TakeDownload: another write landing between a read and it.
	beforeWrite func()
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
			d = clone(d)
			return &d, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memStrategies) ListByGroup(_ context.Context, group uuid.UUID) ([]models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range m.list {
		if d.GroupID == group {
			out = append(out, clone(d))
		}
	}
	return out, nil
}

func (m *memStrategies) CountByGroup(ctx context.Context, group uuid.UUID) (int64, error) {
	l, _ := m.ListByGroup(ctx, group)
	return int64(len(l)), nil
}

func (m *memStrategies) ListByFile(_ context.Context, file uuid.UUID) ([]models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range m.list {
		if slices.Contains(d.FileIDs(), file) {
			out = append(out, clone(d))
		}
	}
	return out, nil
}

// clone is d with its own files: what a read returns.
func clone(d models.DistributionStrategy) models.DistributionStrategy {
	d.Files = slices.Clone(d.Files)
	return d
}

// Update holds the real one's revision: it moves with every write.
func (m *memStrategies) Update(_ context.Context, id uuid.UUID, revision int64, set repository.StrategySet) (*models.DistributionStrategy, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.beforeWrite != nil {
		m.beforeWrite()
		m.beforeWrite = nil
	}
	for i := range m.list {
		d := &m.list[i]
		if d.StrategyID != id || d.Revision != revision {
			continue
		}
		d.Files, d.Rolling, d.PerFile, d.Rules, d.RulesMatch = slices.Clone(set.Files), set.Rolling, set.PerFile, set.Rules, set.RulesMatch
		d.Channel, d.Params, d.AvailableDownloads, d.Active, d.ActiveUntil = set.Channel, set.Params, set.AvailableDownloads, set.Active, set.ActiveUntil
		d.Revision++
		out := clone(*d)
		return &out, true, nil
	}
	return nil, false, nil
}

// TakeDownload holds the real one's conditions: its channel's, on, before
// its end, a download left, its revision the one read.
func (m *memStrategies) TakeDownload(_ context.Context, id uuid.UUID, channel string, now time.Time, revision int64, file int) (*models.DistributionStrategy, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.beforeWrite != nil {
		m.beforeWrite()
		m.beforeWrite = nil
	}
	for i := range m.list {
		d := &m.list[i]
		if d.StrategyID != id {
			continue
		}
		if d.Channel != channel || !d.Active || d.AvailableDownloads <= 0 || (d.ActiveUntil != nil && !now.Before(*d.ActiveUntil)) ||
			d.Revision != revision {
			return nil, false, nil
		}
		d.AvailableDownloads--
		d.Granted++
		d.Files[file].Grants++
		d.Revision++
		out := clone(*d)
		return &out, true, nil
	}
	return nil, false, nil
}

func (m *memStrategies) RemoveFile(_ context.Context, file uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		d := &m.list[i]
		if slices.Contains(d.FileIDs(), file) {
			d.Files = slices.DeleteFunc(slices.Clone(d.Files), func(f models.StrategyFile) bool { return f.FileID == file })
			d.Revision++
		}
	}
	return nil
}

func (m *memStrategies) ListByChannel(_ context.Context, channel string) ([]models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range m.list {
		if d.Channel == channel {
			out = append(out, d)
		}
	}
	return out, nil
}

func (m *memStrategies) FindByIDs(_ context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range m.list {
		for _, id := range ids {
			if d.StrategyID == id {
				out = append(out, d)
			}
		}
	}
	return out, nil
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

func (m *memStrategies) DeleteByGroupID(_ context.Context, group uuid.UUID) error {
	m.removeWhere(func(d models.DistributionStrategy) bool { return d.GroupID == group })
	return nil
}

func (m *memStrategies) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	m.removeWhere(func(d models.DistributionStrategy) bool { return d.OperationID == op })
	return nil
}

func (m *memStrategies) DeleteGroupless(_ context.Context) (int64, error) {
	n := m.len()
	m.removeWhere(func(d models.DistributionStrategy) bool { return d.GroupID == uuid.Nil })
	return int64(n - m.len()), nil
}

func (m *memStrategies) GroupIDs(_ context.Context) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []uuid.UUID
	for _, d := range m.list {
		if !slices.Contains(ids, d.GroupID) {
			ids = append(ids, d.GroupID)
		}
	}
	return ids, nil
}

func (m *memStrategies) FileIDs(_ context.Context) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []uuid.UUID
	for _, d := range m.list {
		for _, id := range d.FileIDs() {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

// fileIDs are a strategy's files as kept now.
func (m *memStrategies) fileIDs(id uuid.UUID) []uuid.UUID {
	d := m.get(id)
	return d.FileIDs()
}

// get is a strategy as kept now.
func (m *memStrategies) get(id uuid.UUID) models.DistributionStrategy {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range m.list {
		if d.StrategyID == id {
			return clone(d)
		}
	}
	return models.DistributionStrategy{}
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

// memRegistry is the module registry: instances by id.
type memRegistry struct {
	mu   sync.Mutex
	mods map[string]models.Module
}

func (m *memRegistry) FindByInstance(_ context.Context, instance string) (models.Module, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mod, ok := m.mods[instance]
	if !ok {
		return models.Module{}, repository.ErrNotFound
	}
	return mod, nil
}

func (m *memRegistry) set(mod models.Module) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mods[mod.Instance] = mod
}

// told is what the notifier was told: the ids changed, by instance, and the
// syncs of every instance asked for.
type told struct {
	mu      sync.Mutex
	changed map[string][]uuid.UUID
	all     int
}

func (t *told) Changed(instance string, ids ...uuid.UUID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.changed[instance] = append(t.changed[instance], ids...)
}

func (t *told) ResyncAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.all++
}

// take is what was told since the last take, and forgets it.
func (t *told) take() (map[string][]uuid.UUID, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, a := t.changed, t.all
	t.changed, t.all = map[string][]uuid.UUID{}, 0
	return c, a
}

// signer signs a link with its path and expiry, as builds.Links does in
// effect: a link signed for another path, or past its expiry, is refused.
type signer struct{}

func (signer) Sign(path string, expires time.Time) string {
	return path + "?expires=" + strconv.FormatInt(expires.Unix(), 10) + "&sig=" + sigOf(path, strconv.FormatInt(expires.Unix(), 10))
}

func (signer) Check(path, expires, sig string, now time.Time) error {
	exp, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || sig != sigOf(path, expires) {
		return errors.New("not signed for this")
	}
	if now.Unix() > exp {
		return errors.New("expired")
	}
	return nil
}

func sigOf(path, expires string) string {
	sum := sha256.Sum256([]byte(path + "\x00" + expires))
	return hex.EncodeToString(sum[:8])
}

// distSchema is what the rig's distributors declare: a path, required, and
// a name with a default.
var distSchema = protocol.DistributionSchema{Fields: []protocol.FieldSpec{
	{Key: "path", Num: 1, Type: protocol.FieldString, Required: true},
	{Key: "save_as", Num: 2, Type: protocol.FieldString, Default: "file.bin"},
}}

// distributor is a registered channel instance that distributes by distSchema.
func distributor(instance string) models.Module {
	return models.Module{Type: protocol.ServiceChannel, Name: "example", Instance: instance, Status: models.ModuleStatusRegistered,
		RPCQueue: "logos.channel.rpc." + instance, Distribution: &models.ModuleDistributionSchema{DistributionSchema: distSchema}}
}

type rig struct {
	svc        *Service
	store      *memStore
	files      *memFiles
	groups     *memGroups
	strategies *memStrategies
	bus        *busLog
	registry   *memRegistry
	told       *told
	records    *memRecords
}

// memRecords keeps distribution records in memory, in the order kept.
type memRecords struct {
	repository.IDistributionRecordRepository
	mu   sync.Mutex
	list []models.DistributionRecord
}

func (m *memRecords) Insert(_ context.Context, r *models.DistributionRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.list = append(m.list, *r)
	return nil
}

func (m *memRecords) MoveFile(_ context.Context, fileID, groupID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		if m.list[i].FileID == fileID {
			m.list[i].GroupID = groupID
		}
	}
	return nil
}

func (m *memRecords) remove(keep func(models.DistributionRecord) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.list = slices.DeleteFunc(m.list, func(r models.DistributionRecord) bool { return !keep(r) })
}

func (m *memRecords) DeleteByGroupID(_ context.Context, groupID uuid.UUID) error {
	m.remove(func(r models.DistributionRecord) bool { return r.GroupID != groupID })
	return nil
}

func (m *memRecords) DeleteByOperationID(_ context.Context, operationID uuid.UUID) error {
	m.remove(func(r models.DistributionRecord) bool { return r.OperationID != operationID })
	return nil
}

// all is what is kept, in order.
func (m *memRecords) all() []models.DistributionRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.list)
}

// newRig is a service whose strategies may name dist-1 and dist-2, two
// registered distributors.
func newRig(maxSize int64) *rig {
	r := &rig{store: newMemStore(), files: newMemFiles(), groups: newMemGroups(), strategies: &memStrategies{}, bus: &busLog{},
		registry: &memRegistry{mods: map[string]models.Module{}}, told: &told{changed: map[string][]uuid.UUID{}}, records: &memRecords{}}
	r.registry.set(distributor("dist-1"))
	r.registry.set(distributor("dist-2"))
	r.svc = NewService(r.files, r.groups, r.strategies, r.store, r.bus, Config{MaxSize: maxSize}, zap.NewNop()).
		WithDistribution(r.registry, r.told, signer{}).WithRecords(r.records)
	return r
}

// whole is a patch that sets all in sets: a change as the full input
// made it.
func whole(in StrategyInput) StrategyPatch {
	rolling, match, files, rules := in.Rolling, in.RulesMatch, in.Files, in.Rules
	params := in.Params
	if params == nil {
		params = map[string]any{}
	}
	return StrategyPatch{Files: &files, Rolling: &rolling, PerFile: &in.PerFile, Rules: &rules, RulesMatch: &match, Channel: &in.Channel,
		Params: &params, AvailableDownloads: &in.AvailableDownloads, Active: &in.Active, SetActiveUntil: true, ActiveUntil: in.ActiveUntil}
}

// via is a strategy's input of files naming dist-1, with a path.
func via(downloads int64, active bool, files ...*models.OperationFile) StrategyInput {
	in := StrategyInput{Channel: "dist-1", Params: map[string]any{"path": "/x"}, AvailableDownloads: downloads, Active: active}
	for _, f := range files {
		in.Files = append(in.Files, f.FileID)
	}
	return in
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

// A group's distribution strategies: made of some of its files, listed
// oldest first, changed (a file kept keeps its grants) and deleted, each
// change heard by the group and told to the instance it names; input
// refused, a group gone, a strategy gone, and one past the most a group has.
func TestStrategies(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	f := r.put(t, op, "tools", "implant.exe", "MZ")
	g := r.putInto(t, op, f.GroupID, "loader.exe", "MZ2")
	other := r.put(t, op, "other", "notes.txt", "n")
	until := time.Now().Add(24 * time.Hour).In(time.FixedZone("EET", 2*3600))

	in := via(3, true, f, g)
	in.ActiveUntil = &until
	in.Params = map[string]any{"path": "/x", "save_as": "", "other": nil}
	first, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, in)
	if err != nil {
		t.Fatal(err)
	}
	if first.GroupID != f.GroupID || first.OperationID != op || first.AvailableDownloads != 3 || !first.Active || first.CreatedBy != alice ||
		first.ActiveUntil == nil || !first.ActiveUntil.Equal(until.Truncate(time.Millisecond)) || first.ActiveUntil.Location() != time.UTC {
		t.Fatalf("made: %+v", first)
	}
	if !reflect.DeepEqual(first.Files, []models.StrategyFile{{FileID: f.FileID}, {FileID: g.FileID}}) || first.Rolling != models.RollingInTurn || first.PerFile != 0 {
		t.Fatalf("made's files and rolling: %+v", first)
	}
	// What is left unset is not kept.
	if first.Channel != "dist-1" || !reflect.DeepEqual(map[string]any(first.Params), map[string]any{"path": "/x"}) {
		t.Fatalf("made's channel and params: %+v", first)
	}
	if e := r.bus.last(); e.FileID != "" || e.GroupID != f.GroupID.String() || e.Deleted || e.Change != eventbus.OperationFileChangeStrategies {
		t.Fatalf("event: %+v", e)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {first.StrategyID}}) {
		t.Fatalf("told: %v", c)
	}
	second, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(0, false, f))
	if err != nil || second.ActiveUntil != nil || second.Active {
		t.Fatalf("no end, off: %+v %v", second, err)
	}
	list, err := r.svc.Strategies(context.Background(), f.GroupID)
	if err != nil || len(list) != 2 || list[0].StrategyID != first.StrategyID {
		t.Fatalf("listed: %v %v", list, err)
	}
	if list, err := r.svc.Strategies(context.Background(), other.GroupID); err != nil || len(list) != 0 {
		t.Fatalf("another group's: %v %v", list, err)
	}
	if _, err := r.svc.Fetch(context.Background(), "dist-1", first.StrategyID, nil); err != nil {
		t.Fatal(err)
	}
	r.told.take()

	// Moved to another instance, its files reordered and its rolling
	// changed: both are told; the file kept keeps what it was granted.
	moved := via(10, false, g, f)
	moved.Channel, moved.Rolling, moved.PerFile = "dist-2", models.RollingSequential, 2
	updated, err := r.svc.UpdateStrategy(context.Background(), first.StrategyID, whole(moved))
	if err != nil || updated.AvailableDownloads != 10 || updated.Active || updated.ActiveUntil != nil || updated.Channel != "dist-2" {
		t.Fatalf("changed: %+v %v", updated, err)
	}
	if !reflect.DeepEqual(updated.Files, []models.StrategyFile{{FileID: g.FileID}, {FileID: f.FileID, Grants: 1}}) ||
		updated.Rolling != models.RollingSequential || updated.PerFile != 2 || updated.Granted != 1 {
		t.Fatalf("changed files and rolling: %+v", updated)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {first.StrategyID}, "dist-2": {first.StrategyID}}) {
		t.Fatalf("told of the move: %v", c)
	}
	// Another rolling: no share kept.
	back := via(10, false, g, f)
	back.PerFile = 5
	if updated, err := r.svc.UpdateStrategy(context.Background(), first.StrategyID, whole(back)); err != nil || updated.PerFile != 0 || updated.Rolling != models.RollingInTurn {
		t.Fatalf("in turn again: %+v %v", updated, err)
	}
	r.told.take()

	var bad *StrategyError
	refused := func(name string, in StrategyInput, want string) {
		t.Helper()
		if _, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, in); !errors.As(err, &bad) || !strings.Contains(bad.Reason, want) {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := r.svc.UpdateStrategy(context.Background(), first.StrategyID, whole(in)); !errors.As(err, &bad) || !strings.Contains(bad.Reason, want) {
			t.Errorf("%s, changed to: %v", name, err)
		}
	}
	withFile := func(in StrategyInput) StrategyInput {
		in.Files = []uuid.UUID{f.FileID}
		return in
	}
	refused("fewer than none", via(-1, true, f), "0 or more")
	refused("no files", via(1, true), "one file at least")
	refused("a file twice", via(1, true, f, g, f), "comes twice")
	refused("a file of another group", via(1, true, f, other), "not one of the group's")
	refused("a file not there", StrategyInput{Channel: "dist-1", Params: map[string]any{"path": "/x"}, Files: []uuid.UUID{f.FileID, uuid.New()}},
		"not one of the group's")
	norolling := via(1, true, f)
	norolling.Rolling = "SOMETIMES"
	refused("a rolling not known", norolling, `no rolling "SOMETIMES"`)
	noshare := via(1, true, f)
	noshare.Rolling = models.RollingSequential
	refused("a sequence of no share", noshare, "1 download or more")
	refused("no channel", withFile(StrategyInput{Params: map[string]any{"path": "/x"}}), "names the channel instance")
	gone := via(1, true, f)
	gone.Channel = "dist-9"
	refused("an instance not there", gone, `no channel instance "dist-9"`)
	r.registry.set(models.Module{Type: protocol.ServiceChannel, Instance: "plain-1", Status: models.ModuleStatusRegistered})
	plain := via(1, true, f)
	plain.Channel = "plain-1"
	refused("a channel that does not distribute", plain, "plain-1 does not distribute")
	r.registry.set(models.Module{Type: protocol.ServiceFactory, Instance: "factory-1", Distribution: &models.ModuleDistributionSchema{}})
	factory := via(1, true, f)
	factory.Channel = "factory-1"
	refused("a factory", factory, "does not distribute")
	refused("no path", withFile(StrategyInput{Channel: "dist-1", Params: map[string]any{"path": ""}}), "path: value is required")
	refused("a param it does not declare", withFile(StrategyInput{Channel: "dist-1", Params: map[string]any{"path": "/x", "speed": 3}}), "speed: not a param")
	if _, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, withFile(StrategyInput{Channel: "dist-1", Params: map[string]any{"path": 3}})); !errors.As(err, &bad) || bad.Problems["path"] == "" {
		t.Errorf("a path that is no string: %v, problems %v", err, bad)
	}
	if c, all := r.told.take(); len(c) != 0 || all != 0 {
		t.Fatalf("refused input told: %v %d", c, all)
	}

	if _, err := r.svc.UpdateStrategy(context.Background(), uuid.New(), whole(via(1, true, f))); !errors.Is(err, ErrStrategyGone) {
		t.Fatalf("a strategy gone: %v", err)
	}
	if _, err := r.svc.CreateStrategy(context.Background(), uuid.New(), alice, via(1, true, f)); !errors.Is(err, ErrGroupGone) {
		t.Fatalf("for a group gone: %v", err)
	}

	if err := r.svc.DeleteStrategy(context.Background(), second.StrategyID); err != nil {
		t.Fatal(err)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {second.StrategyID}}) {
		t.Fatalf("told of the delete: %v", c)
	}
	if err := r.svc.DeleteStrategy(context.Background(), second.StrategyID); !errors.Is(err, ErrStrategyGone) {
		t.Fatalf("deleted again: %v", err)
	}
	if list, _ := r.svc.Strategies(context.Background(), f.GroupID); len(list) != 1 {
		t.Fatalf("after the delete: %v", list)
	}

	for i := r.strategies.len(); i < MaxStrategiesPerGroup; i++ {
		if _, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(1, true, f)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(1, true, f)); !errors.As(err, &bad) {
		t.Fatalf("one past the most: %v", err)
	}
	// Another group has its own.
	if _, err := r.svc.CreateStrategy(context.Background(), other.GroupID, alice, via(1, true, other)); err != nil {
		t.Fatalf("another group's first: %v", err)
	}
}

// A change of a strategy that a grant moved under it is tried again on the
// strategy as it is then: the grants that landed are kept.
func TestUpdateStrategyRetries(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "tools", "a.exe", "a")
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(5, true, f))
	if err != nil {
		t.Fatal(err)
	}
	r.strategies.beforeWrite = func() {
		// A grant lands between the read and the write.
		s := &r.strategies.list[0]
		s.Files[0].Grants++
		s.Granted++
		s.Revision++
	}
	updated, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, whole(via(9, true, f)))
	if err != nil || updated.AvailableDownloads != 9 || updated.Files[0].Grants != 1 || updated.Granted != 1 {
		t.Fatalf("changed: %+v %v", updated, err)
	}
}

// A patch sets what it sets and nothing else: a download granted since it
// was read stays taken, params the channel no longer declares stay unless
// it sets the channel or params, and an end is set or taken off.
func TestUpdateStrategyPatch(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "tools", "a.exe", "a")
	in := via(5, true, f)
	in.Rules = []models.DistributionRule{{Path: "method", Op: models.RuleEquals, Value: "GET"}}
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, in)
	if err != nil {
		t.Fatal(err)
	}
	// Two downloads after a client read it (5 left then).
	for range 2 {
		if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, &protocol.DistributionRecipient{Details: map[string]any{"method": "GET"}}); err != nil {
			t.Fatal(err)
		}
	}
	off := false
	got, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Active: &off})
	if err != nil || got.Active || got.AvailableDownloads != 3 || got.Granted != 2 || len(got.Rules) != 1 || got.Params["path"] != "/x" || got.Channel != "dist-1" {
		t.Fatalf("turned off: %+v %v", got, err)
	}
	until := time.Now().Add(time.Hour)
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{SetActiveUntil: true, ActiveUntil: &until}); err != nil || got.ActiveUntil == nil {
		t.Fatalf("an end set: %+v %v", got, err)
	}
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{SetActiveUntil: true}); err != nil || got.ActiveUntil != nil || got.Active {
		t.Fatalf("its end taken off: %+v %v", got, err)
	}
	seq, two := models.RollingSequential, int64(2)
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Rolling: &seq, PerFile: &two}); err != nil || got.PerFile != 2 {
		t.Fatalf("sequential: %+v %v", got, err)
	}
	inTurn := models.RollingInTurn
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Rolling: &inTurn}); err != nil || got.PerFile != 0 {
		t.Fatalf("in turn: no share kept: %+v %v", got, err)
	}
	none := []models.DistributionRule{}
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Rules: &none}); err != nil || got.Rules != nil || got.RulesMatch != "" {
		t.Fatalf("rules taken off: %+v %v", got, err)
	}

	// The channel declares other params since: a change of its downloads
	// alone goes through; one of its params is checked.
	changed := distributor("dist-1")
	changed.Distribution.Fields = []protocol.FieldSpec{{Key: "route", Num: 1, Type: protocol.FieldString, Required: true}}
	r.registry.set(changed)
	nine := int64(9)
	if got, err = r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{AvailableDownloads: &nine}); err != nil || got.AvailableDownloads != 9 {
		t.Fatalf("downloads alone: %+v %v", got, err)
	}
	var bad *StrategyError
	params := map[string]any{"path": "/y"}
	if _, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Params: &params}); !errors.As(err, &bad) || bad.Problems["route"] == "" {
		t.Fatalf("params checked: %v", err)
	}
	minus := int64(-1)
	if _, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{AvailableDownloads: &minus}); !errors.As(err, &bad) {
		t.Fatalf("fewer than none: %v", err)
	}
	if _, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, StrategyPatch{Rolling: &seq, PerFile: new0()}); !errors.As(err, &bad) {
		t.Fatalf("a sequence of no share: %v", err)
	}
}

func new0() *int64 { var n int64; return &n }

// Files added after those a strategy holds (once each, the group's alone)
// and taken out (one kept at least); grants of those kept stay, nothing to
// change writes nothing, and the instance is told.
func TestAddRemoveStrategyFiles(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "set", "a.bin", "a")
	b := r.putInto(t, op, a.GroupID, "b.bin", "b")
	c := r.putInto(t, op, a.GroupID, "c.bin", "c")
	other := r.put(t, op, "other", "o.bin", "o")
	d, err := r.svc.CreateStrategy(context.Background(), a.GroupID, alice, via(5, true, a))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, nil); err != nil {
		t.Fatal(err)
	}
	r.told.take()
	got, err := r.svc.AddStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{b.FileID, a.FileID, c.FileID, b.FileID})
	if err != nil || !reflect.DeepEqual(got.Files, []models.StrategyFile{{FileID: a.FileID, Grants: 1}, {FileID: b.FileID}, {FileID: c.FileID}}) ||
		got.AvailableDownloads != 4 {
		t.Fatalf("added: %+v %v", got, err)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {d.StrategyID}}) {
		t.Fatalf("told: %v", c)
	}
	rev := got.Revision
	if again, err := r.svc.AddStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{c.FileID}); err != nil || again.Revision != rev {
		t.Fatalf("nothing new: %+v %v", again, err)
	}
	var bad *StrategyError
	if _, err := r.svc.AddStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{other.FileID}); !errors.As(err, &bad) {
		t.Fatalf("another group's: %v", err)
	}
	got, err = r.svc.RemoveStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{b.FileID, other.FileID})
	if err != nil || !reflect.DeepEqual(got.FileIDs(), []uuid.UUID{a.FileID, c.FileID}) || got.Files[0].Grants != 1 {
		t.Fatalf("taken out: %+v %v", got, err)
	}
	if again, err := r.svc.RemoveStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{b.FileID}); err != nil || again.Revision != got.Revision {
		t.Fatalf("nothing to take out: %+v %v", again, err)
	}
	if _, err := r.svc.RemoveStrategyFiles(context.Background(), d.StrategyID, []uuid.UUID{a.FileID, c.FileID}); !errors.As(err, &bad) || !strings.Contains(bad.Reason, "delete it") {
		t.Fatalf("all taken out: %v", err)
	}
	if _, err := r.svc.AddStrategyFiles(context.Background(), uuid.New(), []uuid.UUID{a.FileID}); !errors.Is(err, ErrStrategyGone) {
		t.Fatalf("a strategy gone: %v", err)
	}
}

// What keeps a strategy from being distributed as it is.
func TestStrategyProblems(t *testing.T) {
	mod := distributor("dist-1")
	d := &models.DistributionStrategy{Channel: "dist-1", Params: models.JSONMap{"path": "/x"}}
	if p := StrategyProblems(d, &mod, 1); len(p) != 0 {
		t.Fatalf("a strategy that fits: %v", p)
	}
	for name, c := range map[string]struct {
		d     *models.DistributionStrategy
		mod   *models.Module
		files int
		want  []StrategyProblem
	}{
		"no files":         {d, &mod, 0, []StrategyProblem{{Message: "it has no files: add some of the group's"}}},
		"no channel":       {&models.DistributionStrategy{}, &mod, 1, []StrategyProblem{{Message: "it names no channel instance: pick the one that distributes the files"}}},
		"an instance gone": {d, nil, 2, []StrategyProblem{{Message: "the channel instance dist-1 is gone"}}},
		"no distribution":  {d, &models.Module{Type: protocol.ServiceChannel, Instance: "dist-1"}, 1, []StrategyProblem{{Message: "dist-1 does not distribute files (any more)"}}},
		"a param it no longer declares": {&models.DistributionStrategy{Channel: "dist-1", Params: models.JSONMap{"path": "/x", "old": 1}}, &mod, 1,
			[]StrategyProblem{{Key: "old", Message: "not a param of this channel's distribution"}}},
		"no files, an instance gone": {d, nil, 0, []StrategyProblem{{Message: "it has no files: add some of the group's"}, {Message: "the channel instance dist-1 is gone"}}},
	} {
		if p := StrategyProblems(c.d, c.mod, c.files); !reflect.DeepEqual(p, c.want) {
			t.Errorf("%s: %v", name, p)
		}
	}
}

// sortedIDs is ids in order: what instances were told, as a set.
func sortedIDs(told map[string][]uuid.UUID) map[string][]uuid.UUID {
	for k, ids := range told {
		told[k] = slices.SortedFunc(slices.Values(ids), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	}
	return told
}

// A group's strategies let a file go when it is deleted or moved out, told
// to their channels (one left with no file there stays, serving nothing),
// and go with the group and the operation; a repair removes those a group
// gone (or none) left, and takes a file gone out. A rename is not told: a
// channel knows a strategy by its id and params, and a grant carries the
// name.
func TestStrategiesLetTheirFilesGo(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "set", "a.txt", "a")
	b := r.putInto(t, op, a.GroupID, "b.txt", "b")
	c := r.putInto(t, op, a.GroupID, "c.txt", "c")
	other := r.put(t, uuid.New(), "elsewhere", "o.txt", "o")
	on := func(f *models.OperationFile, files ...*models.OperationFile) *models.DistributionStrategy {
		d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(5, true, files...))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	both := on(a, a, b)
	onlyA := on(a, a)
	on(c, c)
	on(other, other)
	r.told.take()

	if _, err := r.svc.Rename(context.Background(), b.FileID, "b2.txt"); err != nil {
		t.Fatal(err)
	}
	if c, all := r.told.take(); len(c) != 0 || all != 0 {
		t.Fatalf("a rename told: %v %d", c, all)
	}
	if err := r.svc.Delete(context.Background(), a.FileID); err != nil {
		t.Fatal(err)
	}
	if got := r.strategies.fileIDs(both.StrategyID); !reflect.DeepEqual(got, []uuid.UUID{b.FileID}) {
		t.Fatalf("a deleted file stayed: %v", got)
	}
	if left, err := r.svc.Strategy(context.Background(), onlyA.StrategyID); err != nil || len(left.Files) != 0 {
		t.Fatalf("one left with no files: %+v %v", left, err)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(sortedIDs(c), sortedIDs(map[string][]uuid.UUID{"dist-1": {both.StrategyID, onlyA.StrategyID}})) {
		t.Fatalf("told of a file's delete: %v", c)
	}
	var refused *FetchRefusal
	if _, err := r.svc.Fetch(context.Background(), "dist-1", onlyA.StrategyID, nil); !errors.As(err, &refused) || refused.Code != protocol.CodeNotFound {
		t.Fatalf("a fetch of one with no files: %v", err)
	}
	if last := r.records.all()[len(r.records.all())-1]; last.Reason != models.RefusedNoFiles || last.FileID != uuid.Nil || last.FileName != "" {
		t.Fatalf("recorded as %+v", last)
	}

	// b moves out: it leaves both.
	there := r.put(t, op, "there", "t.txt", "t")
	if _, err := r.svc.Move(context.Background(), b.FileID, there.GroupID); err != nil {
		t.Fatal(err)
	}
	if got := r.strategies.get(both.StrategyID).Files; len(got) != 0 {
		t.Fatalf("a file moved out stayed: %v", got)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {both.StrategyID}}) {
		t.Fatalf("told of a file's move: %v", c)
	}

	if err := r.svc.DeleteGroup(context.Background(), a.GroupID); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(context.Background())
	if r.strategies.len() != 1 {
		t.Fatalf("after the group's delete: %d left", r.strategies.len())
	}
	if _, all := r.told.take(); all != 1 {
		t.Fatalf("a group's delete asked for %d syncs of every instance", all)
	}
	if err := r.svc.DeleteByOperation(context.Background(), other.OperationID); err != nil {
		t.Fatal(err)
	}
	if r.strategies.len() != 0 {
		t.Fatalf("after the operation's delete: %d left", r.strategies.len())
	}
	if _, all := r.told.take(); all != 1 {
		t.Fatalf("an operation's delete asked for %d syncs of every instance", all)
	}

	// What a core stopped between two writes left.
	k := r.put(t, op, "kept", "k.txt", "k")
	k2 := r.putInto(t, op, k.GroupID, "k2.txt", "k2")
	kept := on(k, k, k2)
	_ = r.strategies.Insert(context.Background(), &models.DistributionStrategy{StrategyID: uuid.New(), GroupID: uuid.New(), OperationID: op})
	_ = r.strategies.Insert(context.Background(), &models.DistributionStrategy{StrategyID: uuid.New(), OperationID: op})
	if _, err := r.files.Delete(context.Background(), k2.FileID); err != nil {
		t.Fatal(err)
	}
	r.svc.Repair(context.Background())
	if r.strategies.len() != 1 {
		t.Fatalf("a gone group's strategy, or one of none, stayed (or a kept one went): %d", r.strategies.len())
	}
	if got := r.strategies.fileIDs(kept.StrategyID); !reflect.DeepEqual(got, []uuid.UUID{k.FileID}) {
		t.Fatalf("a gone file stayed: %v", got)
	}
}

// Each rolling picks the file of each grant: in turn, random, the least
// downloaded, and a sequence of shares, used up (and told) after the last.
// A grant that another write moved the strategy under is picked again.
func TestRolling(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "set", "a.bin", "a")
	b := r.putInto(t, op, a.GroupID, "b.bin", "b")
	c := r.putInto(t, op, a.GroupID, "c.bin", "c")
	make := func(rolling models.DistributionRolling, perFile int64, files ...*models.OperationFile) uuid.UUID {
		t.Helper()
		in := via(100, true, files...)
		in.Rolling, in.PerFile = rolling, perFile
		d, err := r.svc.CreateStrategy(context.Background(), a.GroupID, alice, in)
		if err != nil {
			t.Fatal(err)
		}
		return d.StrategyID
	}
	given := func(id uuid.UUID, n int) string {
		t.Helper()
		var names []string
		for range n {
			g, err := r.svc.Fetch(context.Background(), "dist-1", id, nil)
			if err != nil {
				t.Fatal(err)
			}
			names = append(names, strings.TrimSuffix(g.File.Name, ".bin"))
		}
		return strings.Join(names, " ")
	}

	inTurn := make(models.RollingInTurn, 0, a, b, c)
	if got := given(inTurn, 7); got != "a b c a b c a" {
		t.Errorf("in turn: %s", got)
	}
	random := make(models.RollingRandom, 0, a, b, c)
	r.svc.rnd = func(n int) int { return n - 1 }
	if got := given(random, 2); got != "c c" {
		t.Errorf("random: %s", got)
	}
	least := make(models.RollingLeastDownloaded, 0, a, b)
	if got := given(least, 3); got != "a b a" {
		t.Errorf("least downloaded: %s", got)
	}
	// A file added has granted none: it comes first, then the least.
	add := via(100, true, a, b, c)
	add.Rolling = models.RollingLeastDownloaded
	if _, err := r.svc.UpdateStrategy(context.Background(), least, whole(add)); err != nil {
		t.Fatal(err)
	}
	if got := given(least, 3); got != "c b c" {
		t.Errorf("least downloaded, a file added: %s", got)
	}

	seq := make(models.RollingSequential, 2, a, b)
	r.told.take()
	if got := given(seq, 3); got != "a a b" {
		t.Errorf("sequential: %s", got)
	}
	if c, _ := r.told.take(); len(c) != 0 {
		t.Fatalf("a share left, told %v", c)
	}
	if got := given(seq, 1); got != "b" {
		t.Errorf("sequential, the last share: %s", got)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {seq}}) {
		t.Fatalf("the last share told %v", c)
	}
	var refused *FetchRefusal
	if _, err := r.svc.Fetch(context.Background(), "dist-1", seq, nil); !errors.As(err, &refused) || refused.Code != protocol.CodeNotFound {
		t.Fatalf("a sequence done: %v", err)
	}
	all := r.records.all()
	if last := all[len(all)-1]; last.Reason != models.RefusedUsedUp {
		t.Fatalf("a sequence done recorded as %+v", last)
	}
	if d := r.strategies.get(seq); d.StateAt(time.Now()) != models.DistributionStrategyUsedUp || d.AvailableDownloads != 96 {
		t.Fatalf("a sequence done: %+v", d)
	}

	// Another grant lands between the read and the take: the take is
	// picked again, from the strategy as it is.
	raced := make(models.RollingInTurn, 0, a, b, c)
	r.strategies.beforeWrite = func() {
		for i := range r.strategies.list {
			if s := &r.strategies.list[i]; s.StrategyID == raced {
				s.Files[0].Grants++
				s.Granted++
				s.AvailableDownloads--
				s.Revision++
			}
		}
	}
	if got := given(raced, 1); got != "b" {
		t.Errorf("a grant raced: %s", got)
	}
	if d := r.strategies.get(raced); d.Granted != 2 || d.AvailableDownloads != 98 || d.Files[1].Grants != 1 {
		t.Fatalf("after the race: %+v", d)
	}
}

// A fetch: granted to the instance a strategy names while it is active,
// each grant a download, with a link to its file that DistributedFileFor
// takes; the last one told, as the strategy stops. Refused otherwise: a
// strategy that does not serve the instance is not_found, whatever it is.
func TestFetch(t *testing.T) {
	r := newRig(1 << 20)
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	r.svc.now = func() time.Time { return now }
	f := r.put(t, uuid.New(), "tools", "setup.exe", "MZ-bytes")
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(2, true, f))
	if err != nil {
		t.Fatal(err)
	}
	r.told.take()
	before := r.bus.len()

	to := &protocol.DistributionRecipient{Address: "203.0.113.7", Details: map[string]any{"method": "GET", "headers": map[string]any{"user-agent": "curl/8"}}}
	g, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, to)
	if err != nil {
		t.Fatal(err)
	}
	if g.Strategy.AvailableDownloads != 1 || g.File.FileID != f.FileID || !g.ExpiresAt.Equal(now.Add(DistributionLinkTTL)) {
		t.Fatalf("the grant: %+v", g)
	}
	// One left: nothing the instance serves changed.
	if c, _ := r.told.take(); len(c) != 0 || r.bus.len() != before+1 {
		t.Fatalf("a grant that leaves some told %v, %d events", c, r.bus.len()-before)
	}
	path, query, _ := strings.Cut(g.URL, "?")
	if path != DistributionPath(d.StrategyID, f.FileID) {
		t.Fatalf("the link: %s", g.URL)
	}
	q := strings.Split(query, "&")
	expires, sig := strings.TrimPrefix(q[0], "expires="), strings.TrimPrefix(q[1], "sig=")
	if got, err := r.svc.DistributedFileFor(context.Background(), d.StrategyID, f.FileID, expires, sig); err != nil || got.FileID != f.FileID {
		t.Fatalf("the link's file: %v %v", got, err)
	}
	if _, err := r.svc.DistributedFileFor(context.Background(), uuid.New(), f.FileID, expires, sig); !errors.Is(err, ErrLinkRefused) {
		t.Fatalf("a link for another strategy: %v", err)
	}
	now = now.Add(DistributionLinkTTL + time.Second)
	if _, err := r.svc.DistributedFileFor(context.Background(), d.StrategyID, f.FileID, expires, sig); !errors.Is(err, ErrLinkRefused) {
		t.Fatalf("an expired link: %v", err)
	}
	now = now.Add(-DistributionLinkTTL - time.Second)

	code := func(instance string, id uuid.UUID) string {
		t.Helper()
		_, err := r.svc.Fetch(context.Background(), instance, id, nil)
		var refused *FetchRefusal
		if !errors.As(err, &refused) {
			t.Fatalf("not refused: %v", err)
		}
		return refused.Code
	}
	if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, nil); err != nil {
		t.Fatal(err)
	}
	if c, _ := r.told.take(); !reflect.DeepEqual(c, map[string][]uuid.UUID{"dist-1": {d.StrategyID}}) {
		t.Fatalf("the last download told %v", c)
	}
	if c := code("dist-1", d.StrategyID); c != protocol.CodeNotFound {
		t.Errorf("used up: %s", c)
	}
	if c := code("dist-2", d.StrategyID); c != protocol.CodeNotFound {
		t.Errorf("another instance's: %s", c)
	}
	if c := code("dist-1", uuid.New()); c != protocol.CodeNotFound {
		t.Errorf("no such strategy: %s", c)
	}
	if c := code("dist-9", d.StrategyID); c != protocol.CodeUnknownInstance {
		t.Errorf("an instance not there: %s", c)
	}
	dead := distributor("dist-1")
	dead.Status = models.ModuleStatusDead
	r.registry.set(dead)
	if c := code("dist-1", d.StrategyID); c != protocol.CodeUnknownInstance {
		t.Errorf("an instance that is dead: %s", c)
	}
	plain := distributor("dist-1")
	plain.Distribution = nil
	r.registry.set(plain)
	if c := code("dist-1", d.StrategyID); c != protocol.CodeValidationFailed {
		t.Errorf("an instance that no longer distributes: %s", c)
	}
	r.registry.set(distributor("dist-1"))

	set := func(in StrategyInput) {
		t.Helper()
		if _, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, whole(in)); err != nil {
			t.Fatal(err)
		}
	}
	set(via(5, false, f))
	if c := code("dist-1", d.StrategyID); c != protocol.CodeNotFound {
		t.Errorf("off: %s", c)
	}
	ended := via(5, true, f)
	ended.ActiveUntil = &now
	set(ended)
	if c := code("dist-1", d.StrategyID); c != protocol.CodeNotFound {
		t.Errorf("at its end: %s", c)
	}
	set(via(5, true, f))

	// Each decision recorded, with the reason the channel is not told; none
	// for a strategy core does not have.
	type seen struct {
		channel string
		outcome models.DistributionOutcome
		why     models.DistributionRefusal
		left    int64
	}
	var got []seen
	for _, rec := range r.records.all() {
		left := int64(-1)
		if rec.DownloadsLeft != nil {
			left = *rec.DownloadsLeft
		}
		// A grant names the file given; a refusal none.
		file, name := uuid.Nil, ""
		if rec.Outcome == models.DistributionGranted {
			file, name = f.FileID, "setup.exe"
		}
		if rec.GroupID != f.GroupID || rec.FileID != file || rec.FileName != name || rec.StrategyID != d.StrategyID ||
			rec.OperationID != f.OperationID || !rec.CreateAt.Equal(now) {
			t.Errorf("a record of another: %+v", rec)
		}
		got = append(got, seen{rec.Channel, rec.Outcome, rec.Reason, left})
	}
	want := []seen{
		{"dist-1", models.DistributionGranted, "", 1},
		{"dist-1", models.DistributionGranted, "", 0},
		{"dist-1", models.DistributionRefused, models.RefusedUsedUp, -1},
		{"dist-2", models.DistributionRefused, models.RefusedOtherChannel, -1},
		{"dist-9", models.DistributionRefused, models.RefusedChannelNotRegistered, -1},
		{"dist-1", models.DistributionRefused, models.RefusedChannelNotRegistered, -1},
		{"dist-1", models.DistributionRefused, models.RefusedNoDistribution, -1},
		{"dist-1", models.DistributionRefused, models.RefusedInactive, -1},
		{"dist-1", models.DistributionRefused, models.RefusedExpired, -1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("records:\n got %v\nwant %v", got, want)
	}
	first := r.records.all()[0]
	if first.Address != "203.0.113.7" || first.ChannelKind != "example" ||
		!reflect.DeepEqual(first.Details, models.JSONMap{"method": "GET", "headers": map[string]any{"user-agent": "curl/8"}}) {
		t.Fatalf("the recipient recorded: %q %q %v", first.Address, first.ChannelKind, first.Details)
	}
	if rest := r.records.all()[1]; rest.Address != "" || rest.Details != nil {
		t.Fatalf("no recipient recorded as %q %v", rest.Address, rest.Details)
	}

	// Its file deleted (marked; its bytes and record not gone yet, as the
	// store fails), its group kept by another file: it has none there.
	readme := r.putInto(t, f.OperationID, f.GroupID, "readme.txt", "r")
	r.store.deleteErr = errors.New("the store is down")
	if err := r.svc.Delete(context.Background(), f.FileID); err != nil {
		t.Fatal(err)
	}
	if c := code("dist-1", d.StrategyID); c != protocol.CodeNotFound {
		t.Errorf("its file deleted: %s", c)
	}
	all := r.records.all()
	if last := all[len(all)-1]; len(all) != len(want)+1 || last.Reason != models.RefusedNoFiles || last.GroupID != f.GroupID {
		t.Fatalf("a deleted file's fetch recorded as %+v (%d records)", last, len(all))
	}
	// Its group gone (with its last file): nothing more is recorded.
	r.store.deleteErr = nil
	if err := r.svc.Delete(context.Background(), readme.FileID); err != nil {
		t.Fatal(err)
	}
	if n := len(r.records.all()); n != 0 {
		t.Fatalf("%d records outlived their group", n)
	}
	r.store.deleteErr = errors.New("the store is down")
	if c := code("dist-1", d.StrategyID); c != protocol.CodeNotFound || len(r.records.all()) != 0 {
		t.Errorf("a fetch after its group went: %s, %d records", c, len(r.records.all()))
	}
}

// What each change tells the group's pages changed: its files (an upload,
// a rename, a move, a delete), its strategies, or a fetch decided.
func TestChangeEvents(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	f := r.put(t, op, "tools", "a.exe", "a")
	files, strategies, records := eventbus.OperationFileChangeFiles, eventbus.OperationFileChangeStrategies, eventbus.OperationFileChangeRecords
	expect := func(what, change string, deleted bool) {
		t.Helper()
		if e := r.bus.last(); e.Change != change || e.Deleted != deleted || e.GroupID != f.GroupID.String() {
			t.Fatalf("%s: %+v", what, e)
		}
	}
	expect("an upload", files, false)
	if _, err := r.svc.Rename(context.Background(), f.FileID, "b.exe"); err != nil {
		t.Fatal(err)
	}
	expect("a rename", files, false)
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(5, true, f))
	if err != nil {
		t.Fatal(err)
	}
	expect("a strategy made", strategies, false)
	if _, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, whole(via(4, true, f))); err != nil {
		t.Fatal(err)
	}
	expect("a strategy changed", strategies, false)
	if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, nil); err != nil {
		t.Fatal(err)
	}
	expect("a grant", records, false)
	if _, err := r.svc.Fetch(context.Background(), "dist-2", d.StrategyID, nil); err == nil {
		t.Fatal("another's fetch granted")
	}
	expect("a refusal", records, false)
	if err := r.svc.DeleteStrategy(context.Background(), d.StrategyID); err != nil {
		t.Fatal(err)
	}
	expect("a strategy deleted", strategies, false)
	r.putInto(t, op, f.GroupID, "c.exe", "c")
	if err := r.svc.Delete(context.Background(), f.FileID); err != nil {
		t.Fatal(err)
	}
	expect("a delete", files, true)
}

// A strategy's rules decide each fetch by its recipient: one that does not
// meet them is refused (not_found, no download taken), recorded with the
// rule that did not hold; one that does is granted. Rules refused when
// saved, and kept by a change.
func TestFetchRules(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "tools", "setup.exe", "MZ")
	in := via(5, true, f)
	in.Rules = []models.DistributionRule{
		{Path: "headers.user-agent", Op: models.RuleContains, Value: "Firefox"},
		{Path: "address", Op: models.RuleNotInNetwork, Value: "10.0.0.0/8"},
	}
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, in)
	if err != nil || len(d.Rules) != 2 || d.RulesMatch != models.RulesMatchAll {
		t.Fatalf("made: %+v %v", d, err)
	}
	firefox := func(addr string) *protocol.DistributionRecipient {
		return &protocol.DistributionRecipient{Address: addr, Details: map[string]any{"headers": map[string]any{"user-agent": "Mozilla/5.0 Firefox/133.0"}}}
	}
	if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, firefox("203.0.113.7")); err != nil {
		t.Fatalf("one that meets them: %v", err)
	}
	var refused *FetchRefusal
	for name, to := range map[string]*protocol.DistributionRecipient{
		"curl":        {Address: "203.0.113.7", Details: map[string]any{"headers": map[string]any{"user-agent": "curl/8"}}},
		"from inside": firefox("10.1.2.3"),
		"no one said": nil,
	} {
		_, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, to)
		if !errors.As(err, &refused) || refused.Code != protocol.CodeNotFound {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := r.strategies.get(d.StrategyID); got.AvailableDownloads != 4 {
		t.Fatalf("a refusal took a download: %d left", got.AvailableDownloads)
	}
	var reasons []string
	for _, rec := range r.records.all() {
		reasons = append(reasons, string(rec.Reason)+":"+rec.ReasonDetail)
	}
	slices.Sort(reasons)
	want := []string{":", `RULES:address is not in "10.0.0.0/8"`, `RULES:headers.user-agent contains "Firefox"`, `RULES:headers.user-agent contains "Firefox"`}
	if !slices.Equal(reasons, want) {
		t.Fatalf("records %q, want %q", reasons, want)
	}

	// Any: one is enough.
	anyOf := in
	anyOf.RulesMatch = models.RulesMatchAny
	updated, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, whole(anyOf))
	if err != nil || updated.RulesMatch != models.RulesMatchAny || len(updated.Rules) != 2 {
		t.Fatalf("changed: %+v %v", updated, err)
	}
	if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, firefox("10.1.2.3")); err != nil {
		t.Fatalf("one rule of any held: %v", err)
	}
	// None: anyone, and no match kept.
	none := via(5, true, f)
	if updated, err := r.svc.UpdateStrategy(context.Background(), d.StrategyID, whole(none)); err != nil || updated.Rules != nil || updated.RulesMatch != "" {
		t.Fatalf("rules taken off: %+v %v", updated, err)
	}

	var bad *StrategyError
	broken := via(5, true, f)
	broken.Rules = []models.DistributionRule{{Path: "headers.user-agent", Op: models.RuleMatches, Value: "(Firefox"}}
	if _, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, broken); !errors.As(err, &bad) || !strings.HasPrefix(bad.Reason, "rule 1: not a regular expression") {
		t.Fatalf("a broken regexp: %v", err)
	}
}

// A file's distribution records follow it to another group, and go with
// the group or the operation.
func TestDistributionRecordsFollow(t *testing.T) {
	r := newRig(1 << 20)
	op := uuid.New()
	a := r.put(t, op, "one", "a.txt", "a")
	b := r.putInto(t, op, a.GroupID, "b.txt", "b")
	other := r.put(t, op, "two", "c.txt", "c")
	fetch := func(f *models.OperationFile) {
		t.Helper()
		d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(5, true, f))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.svc.Fetch(context.Background(), "dist-1", d.StrategyID, nil); err != nil {
			t.Fatal(err)
		}
	}
	fetch(a)
	fetch(b)
	fetch(other)
	in := func(group uuid.UUID) (names []string) {
		for _, rec := range r.records.all() {
			if rec.GroupID == group {
				names = append(names, rec.FileName)
			}
		}
		return names
	}
	if _, err := r.svc.Move(context.Background(), b.FileID, other.GroupID); err != nil {
		t.Fatal(err)
	}
	if got := in(other.GroupID); !reflect.DeepEqual(got, []string{"b.txt", "c.txt"}) {
		t.Fatalf("after the move, group two holds %v", got)
	}
	// Renamed since: a record keeps the name the file had.
	if _, err := r.svc.Rename(context.Background(), a.FileID, "a2.txt"); err != nil {
		t.Fatal(err)
	}
	if got := in(a.GroupID); !reflect.DeepEqual(got, []string{"a.txt"}) {
		t.Fatalf("group one holds %v", got)
	}
	if err := r.svc.DeleteGroup(context.Background(), a.GroupID); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(context.Background())
	if got := in(a.GroupID); got != nil {
		t.Fatalf("a deleted group's records stayed: %v", got)
	}
	if err := r.svc.DeleteByOperation(context.Background(), op); err != nil {
		t.Fatal(err)
	}
	if n := len(r.records.all()); n != 0 {
		t.Fatalf("%d records outlived their operation", n)
	}
}

// distribution.fetch as the RPC server serves it: the asking instance is
// the envelope's source, a refusal an RPC error with its code.
func TestHandleFetch(t *testing.T) {
	r := newRig(1 << 20)
	f := r.put(t, uuid.New(), "tools", "setup.exe", "MZ-bytes")
	d, err := r.svc.CreateStrategy(context.Background(), f.GroupID, alice, via(1, true, f))
	if err != nil {
		t.Fatal(err)
	}
	call := func(instance string, payload string) (any, error) {
		return r.svc.HandleFetch(context.Background(), messaging.Envelope{Type: protocol.TypeDistributionFetch,
			Source: messaging.Source{Service: protocol.ServiceChannel, Instance: instance}, Payload: json.RawMessage(payload)})
	}
	rpcCode := func(err error) string {
		var e *messaging.RPCError
		if !errors.As(err, &e) {
			return "not an RPC error: " + fmt.Sprint(err)
		}
		return e.Code
	}
	payload := `{"strategy_id":"` + d.StrategyID.String() + `"}`
	if _, err := call("dist-2", payload); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("another instance asks: %v", err)
	}
	got, err := call("dist-1", payload)
	if err != nil {
		t.Fatal(err)
	}
	reply, ok := got.(protocol.DistributionFetchReply)
	if !ok || reply.Validate() != nil || reply.File.Name != "setup.exe" || reply.File.Size != f.Size || reply.File.SHA256 != f.SHA256 ||
		!strings.HasPrefix(reply.URL, DistributionPath(d.StrategyID, f.FileID)+"?") {
		t.Fatalf("the reply: %+v (%v)", got, reply.Validate())
	}
	// Used up, or another instance's: the same refusal, saying no more.
	_, usedUp := call("dist-1", payload)
	_, others := call("dist-2", payload)
	var a, b *messaging.RPCError
	if !errors.As(usedUp, &a) || !errors.As(others, &b) || a.Code != protocol.CodeNotFound ||
		a.Message != "dist-1 has no active strategy "+d.StrategyID.String() || b.Message != "dist-2 has no active strategy "+d.StrategyID.String() {
		t.Errorf("asked again: %v; another's: %v", usedUp, others)
	}
	for _, bad := range []string{`{`, `{}`, `{"strategy_id":"x"}`} {
		if _, err := call("dist-1", bad); rpcCode(err) != protocol.CodeValidationFailed {
			t.Errorf("payload %s: %v", bad, err)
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
