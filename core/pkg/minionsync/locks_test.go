package minionsync

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// An id's lock is let go once nobody holds or waits for it: a session seen
// once leaves nothing behind.
func TestKeyLocksLeaveNothing(t *testing.T) {
	k := newKeyLocks()
	for range 50 {
		k.lock(uuid.New())()
	}
	if n := k.held(); n != 0 {
		t.Fatalf("%d locks left", n)
	}
}

// Work carried inside work that holds an id (a delegate's message carrying
// its own, a loop) does not wait for itself; inside other work it waits a
// bounded time for an id another chain holds.
func TestKeyLocksInAChain(t *testing.T) {
	k := newKeyLocks()
	a, b := uuid.New(), uuid.New()
	ctx, releaseA, err := k.lockIn(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if _, again, err := k.lockIn(ctx, a); err != nil {
		t.Fatalf("the chain's own id: %v", err)
	} else {
		again()
	}
	releaseB := k.lock(b)
	start := time.Now()
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	if _, _, err := k.lockIn(short, b); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > nestedWait {
		t.Fatalf("an id held elsewhere: %v after %v", err, time.Since(start))
	}
	releaseB()
	releaseA()
	if n := k.held(); n != 0 {
		t.Fatalf("%d locks left", n)
	}
}
