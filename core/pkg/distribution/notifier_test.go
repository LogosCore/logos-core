package distribution

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

type fakeRegistry struct {
	mu   sync.Mutex
	mods map[string]models.Module
}

func (f *fakeRegistry) FindByInstance(_ context.Context, instance string) (models.Module, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.mods[instance]
	if !ok {
		return models.Module{}, repository.ErrNotFound
	}
	return m, nil
}

func (f *fakeRegistry) Distributors(_ context.Context, registeredOnly bool) ([]models.Module, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.Module
	for _, m := range f.mods {
		if m.Distribution != nil && (!registeredOnly || m.Status == models.ModuleStatusRegistered) {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeRegistry) set(m models.Module) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mods[m.Instance] = m
}

type fakeStrategies struct {
	mu   sync.Mutex
	list map[uuid.UUID]models.DistributionStrategy
}

func (f *fakeStrategies) ListByChannel(_ context.Context, channel string) ([]models.DistributionStrategy, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, d := range f.list {
		if d.Channel == channel {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeStrategies) FindByIDs(_ context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []models.DistributionStrategy{}
	for _, id := range ids {
		if d, ok := f.list[id]; ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeStrategies) set(d models.DistributionStrategy) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.list[d.StrategyID] = d
}

func (f *fakeStrategies) drop(id uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.list, id)
}

type fakeFiles struct {
	mu    sync.Mutex
	files map[uuid.UUID]models.OperationFile
}

func (f *fakeFiles) FindByFileIDs(_ context.Context, ids []uuid.UUID) ([]models.OperationFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []models.OperationFile{}
	for _, id := range ids {
		if file, ok := f.files[id]; ok {
			out = append(out, file)
		}
	}
	return out, nil
}

func (f *fakeFiles) put(file models.OperationFile) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[file.FileID] = file
}

// markDeleted marks a file deleted, as a delete does before its record goes.
func (f *fakeFiles) markDeleted(id uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	file := f.files[id]
	at := time.Now()
	file.DeletedAt = &at
	f.files[id] = file
}

// call is one call core made: its payload as sent, and read.
type call struct {
	queue, typ string
	raw        string
	sync       protocol.DistributionSyncRequest
	update     protocol.DistributionUpdateRequest
}

// fakeRPC records calls. hold, when set, blocks each call until it is
// received from; fail answers a call with an error when it returns one.
type fakeRPC struct {
	mu    sync.Mutex
	calls []call
	hold  chan struct{}
	fail  func(n int) error
	seen  chan struct{}
}

func (f *fakeRPC) Call(ctx context.Context, queue, opType string, payload any, _ time.Duration) (messaging.ReplyEnvelope, error) {
	raw, _ := json.Marshal(payload)
	c := call{queue: queue, typ: opType, raw: string(raw)}
	switch opType {
	case protocol.TypeDistributionSync:
		_ = json.Unmarshal(raw, &c.sync)
	case protocol.TypeDistributionUpdate:
		_ = json.Unmarshal(raw, &c.update)
	}
	f.mu.Lock()
	f.calls = append(f.calls, c)
	n := len(f.calls)
	hold, fail := f.hold, f.fail
	f.mu.Unlock()
	f.seen <- struct{}{}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			return messaging.ReplyEnvelope{}, ctx.Err()
		}
	}
	if fail != nil {
		if err := fail(n); err != nil {
			return messaging.ReplyEnvelope{}, err
		}
	}
	return messaging.ReplyEnvelope{Status: messaging.StatusOK}, nil
}

func (f *fakeRPC) setHold(hold chan struct{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hold = hold
}

func (f *fakeRPC) setFail(fail func(n int) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = fail
}

func (f *fakeRPC) all() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]call(nil), f.calls...)
}

// next waits for the next call, and returns it.
func (f *fakeRPC) next(t *testing.T) call {
	t.Helper()
	select {
	case <-f.seen:
	case <-time.After(5 * time.Second):
		t.Fatal("no call")
	}
	calls := f.all()
	return calls[len(calls)-1]
}

// none checks no call comes within a while.
func (f *fakeRPC) none(t *testing.T) {
	t.Helper()
	select {
	case <-f.seen:
		t.Fatalf("an unexpected call: %+v", f.all()[len(f.all())-1])
	case <-time.After(150 * time.Millisecond):
	}
}

var schema = protocol.DistributionSchema{Fields: []protocol.FieldSpec{
	{Key: "path", Num: 1, Type: protocol.FieldString, Required: true},
	{Key: "save_as", Num: 2, Type: protocol.FieldString, Default: "file.bin"},
}}

func distributor(instance string) models.Module {
	return models.Module{Type: protocol.ServiceChannel, Name: "example", Instance: instance, Status: models.ModuleStatusRegistered,
		RPCQueue: "logos.channel.rpc." + instance, Distribution: &models.ModuleDistributionSchema{DistributionSchema: schema}}
}

type rig struct {
	n          *Notifier
	registry   *fakeRegistry
	strategies *fakeStrategies
	files      *fakeFiles
	rpc        *fakeRPC
	file       models.OperationFile
	// op and group are the rig's files' operation and group.
	op, group uuid.UUID
}

func newRig(t *testing.T) *rig {
	r := &rig{registry: &fakeRegistry{mods: map[string]models.Module{}}, strategies: &fakeStrategies{list: map[uuid.UUID]models.DistributionStrategy{}},
		files: &fakeFiles{files: map[uuid.UUID]models.OperationFile{}}, rpc: &fakeRPC{seen: make(chan struct{}, 100)},
		op: uuid.New(), group: uuid.New()}
	r.file = r.newFile()
	r.registry.set(distributor("dist-1"))
	r.n = New(r.registry, r.strategies, r.files, r.rpc, Config{RetryMin: 20 * time.Millisecond}, zap.NewNop())
	t.Cleanup(r.n.Stop)
	return r
}

// newFile is a file kept, there.
func (r *rig) newFile() models.OperationFile {
	f := models.OperationFile{FileID: uuid.New(), OperationID: r.op, GroupID: r.group, Name: "setup.exe", Size: 2,
		SHA256: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", ContentType: "application/x-msdownload"}
	r.files.put(f)
	return f
}

// of are a strategy's files.
func of(ids ...uuid.UUID) []models.StrategyFile {
	out := make([]models.StrategyFile, len(ids))
	for i, id := range ids {
		out[i] = models.StrategyFile{FileID: id}
	}
	return out
}

// strategy is an active one naming channel, of the rig's file, at /x.
func (r *rig) strategy(channel string, downloads int64) models.DistributionStrategy {
	d := models.DistributionStrategy{StrategyID: uuid.New(), GroupID: r.group, OperationID: r.op, Files: of(r.file.FileID), Channel: channel,
		Params: models.JSONMap{"path": "/x"}, Active: true, AvailableDownloads: downloads}
	r.strategies.set(d)
	return d
}

// change sets d as changed, and tells the notifier of it.
func (r *rig) change(d models.DistributionStrategy) {
	r.strategies.set(d)
	r.n.Changed(d.Channel, d.StrategyID)
}

func ids(ss []protocol.DistributionStrategy) []string {
	out := []string{}
	for _, s := range ss {
		out = append(out, s.StrategyID)
	}
	return out
}

func sortedIDs(ds ...models.DistributionStrategy) []string {
	out := []string{}
	for _, d := range ds {
		out = append(out, d.StrategyID.String())
	}
	slices.Sort(out)
	return out
}

// Start syncs every registered distributor with its active strategies
// alone, each by its id and params (over its defaults), nothing more.
func TestStartSyncsTheActive(t *testing.T) {
	r := newRig(t)
	mine := r.strategy("dist-1", 3)
	r.strategy("dist-2", 1)
	off := r.strategy("dist-1", 3)
	off.Active = false
	r.strategies.set(off)
	r.strategy("dist-1", 0) // used up
	ended := r.strategy("dist-1", 3)
	past := time.Now().Add(-time.Minute)
	ended.ActiveUntil = &past
	r.strategies.set(ended)
	gone := r.strategy("dist-1", 1)
	gone.Files = of(uuid.New()) // its file's record gone
	r.strategies.set(gone)
	marked := r.newFile()
	onMarked := r.strategy("dist-1", 1)
	onMarked.Files = of(marked.FileID)
	r.strategies.set(onMarked)
	r.files.markDeleted(marked.FileID)
	// One of its files marked, another there: it serves.
	some := r.strategy("dist-1", 1)
	some.Files = of(marked.FileID, r.file.FileID)
	r.strategies.set(some)
	// Its file moved to another group.
	away := r.newFile()
	away.GroupID = uuid.New()
	r.files.put(away)
	moved := r.strategy("dist-1", 1)
	moved.Files = of(away.FileID)
	r.strategies.set(moved)
	none := r.strategy("dist-1", 1)
	none.Files = nil
	r.strategies.set(none)
	// A sequence each file had its share of.
	done := r.strategy("dist-1", 5)
	done.Rolling, done.PerFile, done.Files = models.RollingSequential, 1, []models.StrategyFile{{FileID: r.file.FileID, Grants: 1}}
	r.strategies.set(done)
	down := distributor("dist-3")
	down.Status = models.ModuleStatusDead
	r.registry.set(down)
	r.strategy("dist-3", 1)

	r.n.Start()
	c := r.rpc.next(t)
	r.rpc.none(t)
	if c.typ != protocol.TypeDistributionSync || c.queue != "logos.channel.rpc.dist-1" {
		t.Fatalf("the call: %+v", c)
	}
	served := []string{mine.StrategyID.String(), some.StrategyID.String()}
	slices.Sort(served)
	want := `{"strategies":[`
	for i, id := range served {
		if i > 0 {
			want += ","
		}
		want += `{"strategy_id":"` + id + `","params":{"path":"/x","save_as":"file.bin"}}`
	}
	want += `]}`
	if c.raw != want {
		t.Fatalf("synced %s\nwant %s", c.raw, want)
	}
}

// An update carries what changed in the set: the strategies that came to
// serve or whose params changed, whole, and the ids of those that stopped.
// What leaves the set as it was sends nothing.
func TestUpdatesCarryWhatChanged(t *testing.T) {
	r := newRig(t)
	a, b := r.strategy("dist-1", 3), r.strategy("dist-1", 1)
	r.n.Resync("dist-1")
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionSync || !reflect.DeepEqual(ids(c.sync.Strategies), sortedIDs(a, b)) {
		t.Fatalf("the sync: %+v", c)
	}
	update := func(what string) protocol.DistributionUpdateRequest {
		t.Helper()
		c := r.rpc.next(t)
		if c.typ != protocol.TypeDistributionUpdate {
			t.Fatalf("%s: %+v", what, c)
		}
		return c.update
	}

	// A download that leaves some, an end moved but still ahead, params that
	// come to the same over the defaults: nothing.
	a.AvailableDownloads = 2
	r.change(a)
	r.rpc.none(t)
	later := time.Now().Add(time.Hour)
	a.ActiveUntil = &later
	r.change(a)
	r.rpc.none(t)
	a.Params = models.JSONMap{"path": "/x", "save_as": "file.bin"}
	r.change(a)
	r.rpc.none(t)

	// Its params change: it comes whole.
	a.Params = models.JSONMap{"path": "/y"}
	r.change(a)
	if u := update("params"); len(u.Removed) != 0 || len(u.Strategies) != 1 || u.Strategies[0].StrategyID != a.StrategyID.String() ||
		!reflect.DeepEqual(u.Strategies[0].Params, map[string]any{"path": "/y", "save_as": "file.bin"}) {
		t.Fatalf("a's params: %+v", u)
	}
	// Turned off: removed; changed while off: nothing; on: it comes.
	b.Active = false
	r.change(b)
	if u := update("off"); len(u.Strategies) != 0 || !reflect.DeepEqual(u.Removed, sortedIDs(b)) {
		t.Fatalf("b off: %+v", u)
	}
	b.AvailableDownloads = 5
	r.change(b)
	r.rpc.none(t)
	b.Active = true
	r.change(b)
	if u := update("on"); len(u.Removed) != 0 || !reflect.DeepEqual(ids(u.Strategies), sortedIDs(b)) {
		t.Fatalf("b on: %+v", u)
	}
	// Used up, its end come or moved into the past: removed.
	b.AvailableDownloads = 0
	r.change(b)
	if u := update("used up"); !reflect.DeepEqual(u.Removed, sortedIDs(b)) {
		t.Fatalf("b used up: %+v", u)
	}
	past := time.Now().Add(-time.Second)
	a.ActiveUntil = &past
	r.change(a)
	if u := update("ended"); !reflect.DeepEqual(u.Removed, sortedIDs(a)) {
		t.Fatalf("a ended: %+v", u)
	}

	// Made; moved to another instance; its file deleted; deleted.
	c := r.strategy("dist-1", 1)
	r.n.Changed("dist-1", c.StrategyID)
	if u := update("made"); !reflect.DeepEqual(ids(u.Strategies), sortedIDs(c)) {
		t.Fatalf("c made: %+v", u)
	}
	c.Channel = "dist-2"
	r.strategies.set(c)
	r.n.Changed("dist-1", c.StrategyID)
	if u := update("moved"); !reflect.DeepEqual(u.Removed, sortedIDs(c)) {
		t.Fatalf("c moved: %+v", u)
	}
	own := r.newFile()
	d := r.strategy("dist-1", 1)
	d.Files = of(own.FileID)
	r.change(d)
	update("d made")
	r.files.markDeleted(own.FileID)
	r.n.Changed("dist-1", d.StrategyID)
	if u := update("its file deleted"); !reflect.DeepEqual(u.Removed, sortedIDs(d)) {
		t.Fatalf("d's file deleted: %+v", u)
	}
	e := r.strategy("dist-1", 1)
	r.n.Changed("dist-1", e.StrategyID)
	update("e made")
	r.strategies.drop(e.StrategyID)
	r.n.Changed("dist-1", e.StrategyID)
	if u := update("deleted"); !reflect.DeepEqual(u.Removed, sortedIDs(e)) {
		t.Fatalf("e deleted: %+v", u)
	}
	// One never told that stops: nothing.
	f := r.strategy("dist-1", 0)
	r.n.Changed("dist-1", f.StrategyID)
	r.rpc.none(t)
}

// One call at a time: what changes while one is out goes in the next, each
// strategy as it is by then.
func TestOneCallAtATime(t *testing.T) {
	r := newRig(t)
	a, b, c := r.strategy("dist-1", 3), r.strategy("dist-1", 1), r.strategy("dist-1", 1)
	r.n.Resync("dist-1")
	r.rpc.next(t)
	hold := make(chan struct{})
	r.rpc.setHold(hold)

	a.Params = models.JSONMap{"path": "/a2"}
	r.change(a)
	if first := r.rpc.next(t); !reflect.DeepEqual(ids(first.update.Strategies), sortedIDs(a)) {
		t.Fatalf("the first update: %+v", first)
	}
	// While it is out: b's params change twice, c goes to another instance,
	// a is deleted.
	b.Params = models.JSONMap{"path": "/b2"}
	r.change(b)
	b.Params = models.JSONMap{"path": "/b3"}
	r.change(b)
	c.Channel = "dist-2"
	r.strategies.set(c)
	r.n.Changed("dist-1", c.StrategyID)
	r.strategies.drop(a.StrategyID)
	r.n.Changed("dist-1", a.StrategyID)
	r.rpc.none(t)
	hold <- struct{}{}
	second := r.rpc.next(t)
	hold <- struct{}{}
	r.rpc.none(t)

	if second.typ != protocol.TypeDistributionUpdate || !reflect.DeepEqual(ids(second.update.Strategies), sortedIDs(b)) ||
		second.update.Strategies[0].Params["path"] != "/b3" {
		t.Fatalf("the second's strategies: %+v", second.update.Strategies)
	}
	if !reflect.DeepEqual(second.update.Removed, sortedIDs(a, c)) {
		t.Fatalf("the second's removed: %v, want %v", second.update.Removed, sortedIDs(a, c))
	}
}

// Core watches the ends: a strategy whose end comes is removed with nothing
// changed, and an end moved but still ahead moves the timer, sending
// nothing.
func TestEndsAreWatched(t *testing.T) {
	r := newRig(t)
	soon := time.Now().Add(300 * time.Millisecond)
	a := r.strategy("dist-1", 1)
	a.ActiveUntil = &soon
	r.strategies.set(a)
	b := r.strategy("dist-1", 1)
	r.n.Resync("dist-1")
	if c := r.rpc.next(t); !reflect.DeepEqual(ids(c.sync.Strategies), sortedIDs(a, b)) {
		t.Fatalf("the sync: %+v", c)
	}
	c := r.rpc.next(t)
	if c.typ != protocol.TypeDistributionUpdate || !reflect.DeepEqual(c.update.Removed, sortedIDs(a)) || len(c.update.Strategies) != 0 {
		t.Fatalf("at a's end: %+v", c)
	}
	if time.Now().Before(soon) {
		t.Fatalf("removed before its end")
	}

	later := time.Now().Add(300 * time.Millisecond)
	b.ActiveUntil = &later
	r.change(b)
	r.rpc.none(t)
	latest := later.Add(300 * time.Millisecond)
	b.ActiveUntil = &latest
	r.change(b)
	r.rpc.none(t)
	c = r.rpc.next(t)
	if !reflect.DeepEqual(c.update.Removed, sortedIDs(b)) || time.Now().Before(latest) {
		t.Fatalf("at b's end, moved: %+v, %v before it", c, time.Until(latest))
	}
	r.rpc.none(t)
}

// A failed call is followed by a sync once its wait is over, after which
// updates go again; an instance registering again is synced at once; one
// that is not a registered distributor gets nothing, and a sync when it is
// one again.
func TestFailuresAndRegistrations(t *testing.T) {
	r := newRig(t)
	d := r.strategy("dist-1", 1)
	r.rpc.setFail(func(n int) error {
		if n == 2 {
			return errors.New("timed out")
		}
		return nil
	})
	r.n.Resync("dist-1")
	r.rpc.next(t)
	d.Params = models.JSONMap{"path": "/z"}
	r.change(d)
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionUpdate {
		t.Fatalf("the update: %+v", c)
	}
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionSync || c.sync.Strategies[0].Params["path"] != "/z" {
		t.Fatalf("after a failure: %+v", c)
	}
	d.Params = models.JSONMap{"path": "/w"}
	r.change(d)
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionUpdate {
		t.Fatalf("after the sync: %+v", c)
	}

	// A refusal counts as a failure too; its wait passed over by a
	// registration.
	r.n.mu.Lock()
	r.n.cfg.RetryMin = time.Hour
	r.n.mu.Unlock()
	r.rpc.setFail(func(n int) error {
		if n == 5 {
			return errors.New("validation_failed")
		}
		return nil
	})
	d.Params = models.JSONMap{"path": "/v"}
	r.change(d)
	r.rpc.next(t)
	r.rpc.none(t) // waiting an hour
	r.n.Changed("dist-1", d.StrategyID)
	r.rpc.none(t)
	r.n.Registered("dist-1")
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionSync {
		t.Fatalf("after registering: %+v", c)
	}

	down := distributor("dist-1")
	down.Status = models.ModuleStatusDeregistered
	r.registry.set(down)
	r.n.Changed("dist-1", d.StrategyID)
	r.n.Resync("dist-1")
	r.rpc.none(t)
	plain := distributor("dist-1")
	plain.Distribution = nil
	r.registry.set(plain)
	r.n.Changed("dist-1", d.StrategyID)
	r.rpc.none(t)
	r.n.Changed("", d.StrategyID)
	r.n.Changed("dist-9", d.StrategyID)
	r.rpc.none(t)
	// Back, though no registration was heard: what it holds is not known,
	// so a change brings the whole set.
	r.registry.set(distributor("dist-1"))
	r.n.Changed("dist-1", d.StrategyID)
	if c := r.rpc.next(t); c.typ != protocol.TypeDistributionSync || !reflect.DeepEqual(ids(c.sync.Strategies), sortedIDs(d)) {
		t.Fatalf("a change after it was away: %+v", c)
	}
}

// After Stop, nothing goes: no change, no sync, no end.
func TestStop(t *testing.T) {
	r := newRig(t)
	soon := time.Now().Add(200 * time.Millisecond)
	d := r.strategy("dist-1", 1)
	d.ActiveUntil = &soon
	r.strategies.set(d)
	r.n.Resync("dist-1")
	r.rpc.next(t)
	r.n.Stop()
	r.n.Changed("dist-1", d.StrategyID)
	r.n.ResyncAll()
	time.Sleep(time.Until(soon))
	r.rpc.none(t)
}
