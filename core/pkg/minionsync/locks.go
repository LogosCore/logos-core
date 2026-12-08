package minionsync

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

// keyLocks serialize work by id: what one id's holder does, the next of the
// same id waits for, while other ids go on. An id's lock lives while someone
// holds or waits for it, so ids seen once leave nothing behind (a map of
// one mutex per session kept them all). Work carried inside other work
// takes its id through lockIn, which knows what the chain holds.
type keyLocks struct {
	mu    sync.Mutex
	locks map[uuid.UUID]*keyLock
}

type keyLock struct {
	// slot holds a token while the id is held.
	slot chan struct{}
	refs int
}

// nestedWait is the longest work carried inside another id's (a
// delegate's message carrying another minion's) waits for its own id: two
// delegates carrying each other's messages at once would otherwise wait
// for each other for ever. Past it the carried message fails, and is sent
// again.
const nestedWait = 10 * time.Second

// errLockWait: the id stayed held past nestedWait.
var errLockWait = errors.New("the id is held by other work")

func newKeyLocks() *keyLocks { return &keyLocks{locks: map[uuid.UUID]*keyLock{}} }

// lock takes id's lock, and returns its release.
func (k *keyLocks) lock(id uuid.UUID) func() {
	release, _ := k.lockWithin(context.Background(), id, 0)
	return release
}

// lockWithin takes id's lock, waiting within at most (0: as long as it
// takes, or ctx lasts).
func (k *keyLocks) lockWithin(ctx context.Context, id uuid.UUID, within time.Duration) (func(), error) {
	k.mu.Lock()
	l := k.locks[id]
	if l == nil {
		l = &keyLock{slot: make(chan struct{}, 1)}
		k.locks[id] = l
	}
	l.refs++
	k.mu.Unlock()
	leave := func() {
		k.mu.Lock()
		if l.refs--; l.refs == 0 {
			delete(k.locks, id)
		}
		k.mu.Unlock()
	}
	var timeout <-chan time.Time
	if within > 0 {
		t := time.NewTimer(within)
		defer t.Stop()
		timeout = t.C
	}
	select {
	case l.slot <- struct{}{}:
	case <-timeout:
		leave()
		return nil, errLockWait
	case <-ctx.Done():
		leave()
		return nil, ctx.Err()
	}
	return func() {
		<-l.slot
		leave()
	}, nil
}

// heldKey keys, in a context, the ids its call chain holds (lockIn).
type heldKey struct{}

// lockIn is lock for work done in ctx, and ctx saying it holds id: work
// it calls in turn (a delegate's message carrying another minion's) that
// would take an id ctx holds already goes on without waiting for itself,
// and waits nestedWait at most for one another chain holds.
func (k *keyLocks) lockIn(ctx context.Context, id uuid.UUID) (context.Context, func(), error) {
	held, _ := ctx.Value(heldKey{}).([]uuid.UUID)
	if slices.Contains(held, id) {
		return ctx, func() {}, nil
	}
	var within time.Duration
	if len(held) > 0 {
		within = nestedWait
	}
	release, err := k.lockWithin(ctx, id, within)
	if err != nil {
		return ctx, nil, err
	}
	return context.WithValue(ctx, heldKey{}, append(slices.Clip(held), id)), release, nil
}

// held is how many ids have a holder or a waiter (tests).
func (k *keyLocks) held() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return len(k.locks)
}
