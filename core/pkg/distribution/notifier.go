// Package distribution tells channel instances that distribute files which
// strategies naming them are active (docs: contracts/file-distribution),
// each by its id and params alone: all of them (distribution.sync) after an
// instance registers, when core starts, every SyncEvery and after a call
// failed; and what changes in that set (distribution.update) as it happens:
// the strategies that came to serve or whose params changed, and those that
// stopped. The strategies and their fetches are operationfiles'; this is the
// delivery.
//
// Core keeps what it last told each instance: the strategies it holds, their
// params and their ends. A change is weighed against that, so what leaves
// the set as it was sends nothing (a download that leaves some, an end moved
// but still ahead, params that come to the same). A timer stands at the
// nearest end among them and takes that strategy out when it comes, so the
// channel's clock plays no part. A failed call leaves what the instance
// holds unknown: a sync follows, after a backoff.
//
// One call at a time per instance, in order: what changes while one is out
// goes in the next, each strategy as it is by then (a set of ids, read at
// send time). What is pending, and what each instance was told, live in
// memory only: a core that stops loses them, and the sync every instance
// gets when core starts puts that right.
package distribution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Registry is the module registry as the notifier reads it
// (repository.IModuleRegistryRepository).
type Registry interface {
	FindByInstance(ctx context.Context, instance string) (models.Module, error)
	Distributors(ctx context.Context, registeredOnly bool) ([]models.Module, error)
}

// Strategies are the strategies' records (repository.IDistributionStrategyRepository).
type Strategies interface {
	ListByChannel(ctx context.Context, channel string) ([]models.DistributionStrategy, error)
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]models.DistributionStrategy, error)
}

// Files are the operation files' records (repository.IOperationFileRepository).
type Files interface {
	FindByFileIDs(ctx context.Context, ids []uuid.UUID) ([]models.OperationFile, error)
}

// Config tunes the delivery. Zero values take the defaults.
type Config struct {
	// CallTimeout bounds one call: 10 s.
	CallTimeout time.Duration
	// SyncEvery is how often every registered distributor gets its whole set
	// again, whatever happened: 10 minutes.
	SyncEvery time.Duration
	// RetryMin is the wait after a failed call, doubled after each failure
	// in a row up to RetryMax: 1 s and 5 minutes.
	RetryMin time.Duration
	RetryMax time.Duration
}

// Notifier delivers the active strategies to the instances they name.
// Changed, Resync and ResyncAll never block on a call.
type Notifier struct {
	registry   Registry
	strategies Strategies
	files      Files
	rpc        messaging.RPCCaller
	cfg        Config
	logger     *zap.Logger
	now        func() time.Time

	mu     sync.Mutex
	states map[string]*state
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	stop   chan struct{}
}

// state is what is pending for one instance, and what it holds.
type state struct {
	running bool
	// sync: the whole set is owed; dirty: these strategies changed.
	sync  bool
	dirty map[uuid.UUID]struct{}
	// failures in a row, and when the next call may go after them (zero:
	// at once).
	failures int
	retryAt  time.Time
	// held is what the instance holds, as core last told it; nil when that
	// is not known (no sync went yet, a call failed since, or the instance
	// is not a registered distributor): its next call is then a sync. A
	// sync replaces it whole, as a registration owes one. Only run sets it.
	held map[uuid.UUID]told
	// end fires at endAt, the nearest end among held's; nil when none of
	// them has one.
	end   *time.Timer
	endAt time.Time
}

// told is a strategy as an instance was told it: its params, encoded (what
// tells a change of them), and its end (nil: none).
type told struct {
	params string
	until  *time.Time
}

// New makes a Notifier; Start starts its syncs.
func New(registry Registry, strategies Strategies, files Files, rpc messaging.RPCCaller, cfg Config, logger *zap.Logger) *Notifier {
	if cfg.CallTimeout <= 0 {
		cfg.CallTimeout = 10 * time.Second
	}
	if cfg.SyncEvery <= 0 {
		cfg.SyncEvery = 10 * time.Minute
	}
	if cfg.RetryMin <= 0 {
		cfg.RetryMin = time.Second
	}
	if cfg.RetryMax <= 0 {
		cfg.RetryMax = 5 * time.Minute
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Notifier{registry: registry, strategies: strategies, files: files, rpc: rpc, cfg: cfg, logger: logger,
		now: func() time.Time { return time.Now().UTC() }, states: map[string]*state{}, ctx: ctx, cancel: cancel, stop: make(chan struct{})}
}

// Start syncs every registered distributor now, then every SyncEvery.
func (n *Notifier) Start() {
	n.ResyncAll()
	n.wg.Add(1)
	go func() {
		defer n.wg.Done()
		every := time.NewTicker(n.cfg.SyncEvery)
		defer every.Stop()
		for {
			select {
			case <-n.stop:
				return
			case <-every.C:
				n.ResyncAll()
			}
		}
	}()
}

// Stop ends the calls under way and waits for them; the ends' timers stop.
func (n *Notifier) Stop() {
	n.mu.Lock()
	select {
	case <-n.stop:
	default:
		close(n.stop)
	}
	for _, st := range n.states {
		st.disarm()
	}
	n.mu.Unlock()
	n.cancel()
	n.wg.Wait()
}

// stopped reports whether Stop was called.
func (n *Notifier) stopped() bool {
	select {
	case <-n.stop:
		return true
	default:
		return false
	}
}

// Changed: strategies ids of instance changed, or no longer name it. Its
// next call tells it what that changes in its set, each as it is then.
func (n *Notifier) Changed(instance string, ids ...uuid.UUID) {
	if instance == "" || len(ids) == 0 {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.state(instance)
	for _, id := range ids {
		st.dirty[id] = struct{}{}
	}
	n.kick(instance, st)
}

// Resync owes instance its whole set: an instance that registered, or one
// whose calls failed.
func (n *Notifier) Resync(instance string) {
	if instance == "" {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.state(instance)
	st.sync = true
	n.kick(instance, st)
}

// Registered is the lifecycle's word that instance registered declaring
// distribution: a new process, which holds nothing yet. Its wait after
// failures is over, and its whole set follows.
func (n *Notifier) Registered(instance string) {
	n.mu.Lock()
	st := n.state(instance)
	st.failures, st.retryAt = 0, time.Time{}
	n.mu.Unlock()
	n.Resync(instance)
}

// ResyncAll owes every registered distributor its whole set, looked up in
// the background.
func (n *Notifier) ResyncAll() {
	n.mu.Lock()
	if n.stopped() {
		n.mu.Unlock()
		return
	}
	n.wg.Add(1)
	n.mu.Unlock()
	go func() {
		defer n.wg.Done()
		mods, err := n.registry.Distributors(n.ctx, true)
		if err != nil {
			if n.ctx.Err() == nil {
				n.logger.Warn("distribution: the distributors to sync", zap.Error(err))
			}
			return
		}
		for _, m := range mods {
			n.Resync(m.Instance)
		}
	}()
}

func (n *Notifier) state(instance string) *state {
	st, ok := n.states[instance]
	if !ok {
		st = &state{dirty: map[uuid.UUID]struct{}{}}
		n.states[instance] = st
	}
	return st
}

// kick starts instance's calls, unless they run, or wait out a failure
// (retry starts them then). n.mu is held.
func (n *Notifier) kick(instance string, st *state) {
	if st.running || (!st.retryAt.IsZero() && n.now().Before(st.retryAt)) || n.stopped() {
		return
	}
	st.running, st.retryAt = true, time.Time{}
	n.wg.Add(1)
	go n.run(instance)
}

// retry starts instance's calls once its wait after a failure is over:
// whatever is owed by then (a sync at least), unless something started
// them meanwhile (a registration).
func (n *Notifier) retry(instance string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.state(instance)
	if st.running || (!st.sync && len(st.dirty) == 0) {
		return
	}
	st.retryAt = time.Time{}
	n.kick(instance, st)
}

// run sends instance what is owed, one call at a time, until nothing is.
func (n *Notifier) run(instance string) {
	defer n.wg.Done()
	for {
		n.mu.Lock()
		st := n.state(instance)
		sync, dirty, held := st.sync, st.dirty, st.held
		if !sync && len(dirty) == 0 {
			st.running = false
			n.mu.Unlock()
			return
		}
		st.sync, st.dirty = false, map[uuid.UUID]struct{}{}
		n.mu.Unlock()

		// What the instance holds, not known, is said by the whole set alone.
		next, err := n.send(instance, sync || held == nil, held, slices.Collect(maps.Keys(dirty)))

		n.mu.Lock()
		if err != nil {
			// The instance may hold the failed call's change or not: a sync
			// carries it, and what it holds is not known till then.
			st.held = nil
			n.arm(instance, st)
			st.sync = true
			st.failures++
			wait := min(n.cfg.RetryMin<<min(st.failures-1, 20), n.cfg.RetryMax)
			st.retryAt = n.now().Add(wait)
			st.running = false
			failures := st.failures
			n.mu.Unlock()
			time.AfterFunc(wait, func() { n.retry(instance) })
			if n.ctx.Err() == nil {
				n.logger.Warn("distribution: a call to a channel failed; a sync follows", zap.String("instance", instance),
					zap.Int("failures", failures), zap.Duration("in", wait), zap.Error(err))
			}
			return
		}
		st.failures = 0
		st.held = next
		n.arm(instance, st)
		n.mu.Unlock()
	}
}

// arm sets instance's timer at the nearest end among the strategies it
// holds: none when none of them ends, or core stops. n.mu is held.
func (n *Notifier) arm(instance string, st *state) {
	var at time.Time
	for _, t := range st.held {
		if t.until != nil && (at.IsZero() || t.until.Before(at)) {
			at = *t.until
		}
	}
	if at.IsZero() || n.stopped() {
		st.disarm()
		return
	}
	if st.end != nil && st.endAt.Equal(at) {
		return
	}
	st.disarm()
	st.endAt = at
	st.end = time.AfterFunc(at.Sub(n.now()), func() { n.ended(instance, at) })
}

// disarm stops the timer at the nearest end.
func (st *state) disarm() {
	if st.end != nil {
		st.end.Stop()
	}
	st.end, st.endAt = nil, time.Time{}
}

// ended is instance's timer, set for at: the strategies it holds whose end
// has come go in its next update, which takes them out.
func (n *Notifier) ended(instance string, at time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	st := n.state(instance)
	if st.end == nil || !st.endAt.Equal(at) {
		// Set for another end, or stopped, meanwhile.
		return
	}
	st.end, st.endAt = nil, time.Time{}
	now := n.now()
	due := false
	for id, t := range st.held {
		if t.until != nil && !now.Before(*t.until) {
			st.dirty[id] = struct{}{}
			due = true
		}
	}
	if !due {
		// Early by core's clock: set again.
		n.arm(instance, st)
		return
	}
	n.kick(instance, st)
}

// send makes instance's next call: its whole set (sync), or what changed in
// it among the strategies ids, weighed against what it holds (held). It
// returns what the instance holds after; nil when that is not known: the
// instance is not a registered distributor, gets nothing, and gets a sync
// when it registers. An update that would change nothing is not sent.
func (n *Notifier) send(instance string, sync bool, held map[uuid.UUID]told, ids []uuid.UUID) (map[uuid.UUID]told, error) {
	ctx := n.ctx
	mod, err := n.registry.FindByInstance(ctx, instance)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("the instance: %w", err)
	}
	if mod.Status != models.ModuleStatusRegistered || mod.Type != protocol.ServiceChannel || mod.Distribution == nil || mod.RPCQueue == "" {
		return nil, nil
	}
	var list []models.DistributionStrategy
	if sync {
		list, err = n.strategies.ListByChannel(ctx, instance)
	} else {
		list, err = n.strategies.FindByIDs(ctx, ids)
	}
	if err != nil {
		return nil, fmt.Errorf("the strategies: %w", err)
	}
	serving, err := n.serving(ctx, instance, mod.Distribution.DistributionSchema, list)
	if err != nil {
		return nil, err
	}

	next := make(map[uuid.UUID]told, len(held)+len(serving))
	var typ string
	var payload interface{ Validate() error }
	if sync {
		req := protocol.DistributionSyncRequest{Strategies: make([]protocol.DistributionStrategy, 0, len(serving))}
		for _, s := range serving {
			req.Strategies = append(req.Strategies, s.wire)
			next[s.id] = s.told
		}
		typ, payload = protocol.TypeDistributionSync, req
	} else {
		maps.Copy(next, held)
		byID := make(map[uuid.UUID]strategy, len(serving))
		for _, s := range serving {
			byID[s.id] = s
		}
		var req protocol.DistributionUpdateRequest
		slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
		for _, id := range ids {
			s, serves := byID[id]
			was, had := next[id]
			switch {
			case serves && (!had || was.params != s.told.params):
				req.Strategies = append(req.Strategies, s.wire)
				next[id] = s.told
			case serves:
				// The same to the instance; its end may have moved.
				next[id] = s.told
			case had:
				req.Removed = append(req.Removed, id.String())
				delete(next, id)
			}
		}
		if len(req.Strategies) == 0 && len(req.Removed) == 0 {
			return next, nil
		}
		typ, payload = protocol.TypeDistributionUpdate, req
	}
	if err := payload.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", typ, err)
	}
	reply, err := n.rpc.Call(ctx, mod.RPCQueue, typ, payload, n.cfg.CallTimeout)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", typ, err)
	}
	if reply.Status != messaging.StatusOK {
		msg := "status " + reply.Status
		if reply.Error != nil {
			msg = reply.Error.Code + ": " + reply.Error.Message
		}
		return nil, fmt.Errorf("%s refused: %s", typ, msg)
	}
	n.logger.Debug("distribution: told a channel", zap.String("instance", instance), zap.String("type", typ), zap.Int("holds", len(next)))
	return next, nil
}

// strategy is one that serves: as its instance gets it, and as it is told.
type strategy struct {
	id   uuid.UUID
	wire protocol.DistributionStrategy
	told told
}

// serving are the strategies of list that serve through instance now: they
// name it, are active, and their rolling has a file there to give (one not
// deleted, of the strategy's group). Each is as the instance gets it (params
// over its schema's defaults), by id: never its files.
func (n *Notifier) serving(ctx context.Context, instance string, schema protocol.DistributionSchema, list []models.DistributionStrategy) ([]strategy, error) {
	now := n.now()
	active := make([]models.DistributionStrategy, 0, len(list))
	fileIDs := []uuid.UUID{}
	for _, d := range list {
		if d.Channel == instance && d.StateAt(now) == models.DistributionStrategyActive {
			active = append(active, d)
			fileIDs = append(fileIDs, d.FileIDs()...)
		}
	}
	if len(active) == 0 {
		return nil, nil
	}
	files, err := n.files.FindByFileIDs(ctx, fileIDs)
	if err != nil {
		return nil, fmt.Errorf("the strategies' files: %w", err)
	}
	// Each live file's group: a file moved out of a strategy's group is
	// none of its own, until the strategy lets it go.
	liveIn := make(map[uuid.UUID]uuid.UUID, len(files))
	for _, f := range files {
		if f.DeletedAt == nil {
			liveIn[f.FileID] = f.GroupID
		}
	}
	out := make([]strategy, 0, len(active))
	for _, d := range active {
		live := make([]int, 0, len(d.Files))
		for i, f := range d.Files {
			if g, ok := liveIn[f.FileID]; ok && g == d.GroupID {
				live = append(live, i)
			}
		}
		// Whether it has a file to give; which one is the fetch's.
		if _, ok := d.Pick(live, func(int) int { return 0 }); !ok {
			continue
		}
		params := protocol.ResolveDistributionParams(schema, d.Params)
		if params == nil {
			params = map[string]any{}
		}
		encoded, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("strategy %s's params: %w", d.StrategyID, err)
		}
		out = append(out, strategy{id: d.StrategyID, wire: protocol.DistributionStrategy{StrategyID: d.StrategyID.String(), Params: params},
			told: told{params: string(encoded), until: d.ActiveUntil}})
	}
	slices.SortFunc(out, func(a, b strategy) int { return bytes.Compare(a.id[:], b.id[:]) })
	return out, nil
}
