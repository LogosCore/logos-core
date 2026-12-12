package operationfiles

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

func TestIdleGroupRetentionSweep(t *testing.T) {
	r := newRig(1 << 20)
	r.svc.cfg.IdleRetention = 7 * 24 * time.Hour

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	r.svc.now = func() time.Time { return now }

	op := uuid.New()
	ctx := context.Background()

	// 1. Group with no strategies stays permanent.
	noStrat := r.put(t, op, "toolbox", "tool.exe", "bin")
	// 2. Group with USED_UP strategy (AvailableDownloads=0) is NOT counted as idle.
	usedUpFile := r.put(t, op, "used-up", "a.bin", "aaa")
	usedUpInput := via(0, true, usedUpFile)
	if _, err := r.svc.CreateStrategy(ctx, usedUpFile.GroupID, alice, usedUpInput); err != nil {
		t.Fatal(err)
	}
	// 3. Group whose strategy is turned OFF (INACTIVE) becomes idle and is deleted after 7 days.
	offFile := r.put(t, op, "turned-off", "b.bin", "bbb")
	offStrat, err := r.svc.CreateStrategy(ctx, offFile.GroupID, alice, via(5, false, offFile))
	if err != nil {
		t.Fatal(err)
	}
	// 4. Group whose strategy is EXPIRED becomes idle; Keep=true exempts it.
	expFile := r.put(t, op, "expired-kept", "c.bin", "ccc")
	expUntil := now.Add(time.Hour)
	expInput := via(5, true, expFile)
	expInput.ActiveUntil = &expUntil
	if _, err := r.svc.CreateStrategy(ctx, expFile.GroupID, alice, expInput); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.SetGroupKeep(ctx, expFile.GroupID, true); err != nil {
		t.Fatal(err)
	}

	// Immediately after CreateStrategy, turned-off group already has IdleSince set.
	if g := r.group(t, offFile.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("turned-off group IdleSince = %v, want %v", g.IdleSince, now)
	}
	if g := r.group(t, usedUpFile.GroupID); g.IdleSince != nil {
		t.Fatalf("used-up group should not have IdleSince, got %v", g.IdleSince)
	}

	// Advance 2 hours: expired-kept strategy expires and gets IdleSince on Sweep.
	now = now.Add(2 * time.Hour)
	r.svc.Sweep(ctx)
	if g := r.group(t, expFile.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("expired-kept group IdleSince = %v, want %v", g.IdleSince, now)
	}

	// Advance 6 days (not yet 7 days for either): nothing deleted.
	now = now.Add(6 * 24 * time.Hour)
	r.svc.Sweep(ctx)
	if _, err := r.svc.Group(ctx, offFile.GroupID); err != nil {
		t.Fatalf("turned-off group deleted too early: %v", err)
	}

	// Re-activating turned-off strategy clears IdleSince.
	active := true
	if _, err := r.svc.UpdateStrategy(ctx, offStrat.StrategyID, StrategyPatch{Active: &active}); err != nil {
		t.Fatal(err)
	}
	if g := r.group(t, offFile.GroupID); g.IdleSince != nil {
		t.Fatalf("re-activated group IdleSince = %v, want nil", g.IdleSince)
	}
	// Turn it off again to restart the 7-day idle clock at `now`.
	inactive := false
	if _, err := r.svc.UpdateStrategy(ctx, offStrat.StrategyID, StrategyPatch{Active: &inactive}); err != nil {
		t.Fatal(err)
	}

	// Advance 8 days:
	// - noStrat (no strategies) stays
	// - usedUpFile (USED_UP) stays
	// - expFile (Keep=true) stays
	// - offFile (INACTIVE for >7d) is auto-deleted!
	now = now.Add(8 * 24 * time.Hour)
	r.svc.Sweep(ctx)

	if _, err := r.svc.Group(ctx, noStrat.GroupID); err != nil {
		t.Fatalf("no-strategy group should stay: %v", err)
	}
	if _, err := r.svc.Group(ctx, usedUpFile.GroupID); err != nil {
		t.Fatalf("used-up group should stay: %v", err)
	}
	if _, err := r.svc.Group(ctx, expFile.GroupID); err != nil {
		t.Fatalf("kept group should stay: %v", err)
	}
	if _, err := r.svc.Group(ctx, offFile.GroupID); err == nil {
		t.Fatal("turned-off group should have been auto-deleted")
	}

	// Unkeeping expFile allows the next Sweep to delete it.
	if _, err := r.svc.SetGroupKeep(ctx, expFile.GroupID, false); err != nil {
		t.Fatal(err)
	}
	r.svc.Sweep(ctx)
	if _, err := r.svc.Group(ctx, expFile.GroupID); err == nil {
		t.Fatal("unkept expired group should have been auto-deleted")
	}
	_ = models.DistributionStrategyActive
}

func TestEphemeralGroupIdleRetentionMatchesRegular(t *testing.T) {
	r := newRig(1 << 20)
	r.svc.cfg.IdleRetention = 7 * 24 * time.Hour

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	r.svc.now = func() time.Time { return now }

	op := uuid.New()
	ctx := context.Background()
	taskID := uuid.New()

	eph, err := r.svc.Put(ctx, op, Target{
		GroupName:   "stager",
		Ephemeral:   true,
		OwnerTaskID: &taskID,
	}, alice, "payload.exe", strings.NewReader("mz"))
	if err != nil {
		t.Fatal(err)
	}
	if g := r.group(t, eph.GroupID); !g.Ephemeral || g.OwnerTaskID == nil || *g.OwnerTaskID != taskID {
		t.Fatalf("ephemeral metadata not stamped: %+v", g)
	}

	// USED_UP strategy on ephemeral group does NOT trigger idle cleanup.
	if _, err := r.svc.CreateStrategy(ctx, eph.GroupID, alice, via(0, true, eph)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(8 * 24 * time.Hour)
	r.svc.Sweep(ctx)
	if _, err := r.svc.Group(ctx, eph.GroupID); err != nil {
		t.Fatalf("ephemeral group with USED_UP strategy should stay: %v", err)
	}
}
