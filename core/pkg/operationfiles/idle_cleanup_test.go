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
	// 2. Group with USED_UP strategy (AvailableDownloads=0) becomes idle and is deleted after 7 days.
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

	// Immediately after CreateStrategy, both turned-off and used-up groups already have IdleSince set.
	if g := r.group(t, offFile.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("turned-off group IdleSince = %v, want %v", g.IdleSince, now)
	}
	if g := r.group(t, usedUpFile.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("used-up group IdleSince = %v, want %v", g.IdleSince, now)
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
	// - expFile (Keep=true) stays
	// - usedUpFile (USED_UP for >7d) is auto-deleted!
	// - offFile (INACTIVE for >7d) is auto-deleted!
	now = now.Add(8 * 24 * time.Hour)
	r.svc.Sweep(ctx)

	if _, err := r.svc.Group(ctx, noStrat.GroupID); err != nil {
		t.Fatalf("no-strategy group should stay: %v", err)
	}
	if _, err := r.svc.Group(ctx, usedUpFile.GroupID); err == nil {
		t.Fatal("used-up group should have been auto-deleted")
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

	// USED_UP strategy on ephemeral group triggers idle cleanup just like a regular group.
	if _, err := r.svc.CreateStrategy(ctx, eph.GroupID, alice, via(0, true, eph)); err != nil {
		t.Fatal(err)
	}
	if g := r.group(t, eph.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("ephemeral used-up group IdleSince = %v, want %v", g.IdleSince, now)
	}
	now = now.Add(8 * 24 * time.Hour)
	r.svc.Sweep(ctx)
	if _, err := r.svc.Group(ctx, eph.GroupID); err == nil {
		t.Fatal("ephemeral group with USED_UP strategy should have been auto-deleted")
	}
}

func TestIdleRetentionPreviewAndManualCleanup(t *testing.T) {
	r := newRig(1 << 20)
	r.svc.cfg.IdleRetention = 7 * 24 * time.Hour

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	r.svc.now = func() time.Time { return now }

	ctx := context.Background()
	op1 := uuid.New()
	op2 := uuid.New()

	f1, err := r.svc.Put(ctx, op1, Target{GroupName: "g1"}, alice, "a.bin", strings.NewReader("aaaa"))
	if err != nil {
		t.Fatal(err)
	}
	f2, err := r.svc.Put(ctx, op2, Target{GroupName: "g2"}, alice, "b.bin", strings.NewReader("bbbbbbbb"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.CreateStrategy(ctx, f1.GroupID, alice, via(0, false, f1)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.CreateStrategy(ctx, f2.GroupID, alice, via(0, false, f2)); err != nil {
		t.Fatal(err)
	}

	// Reconcile idle timestamp, then advance 5 days.
	r.svc.Sweep(ctx)
	now = now.Add(5 * 24 * time.Hour)

	// At 7 days: nothing eligible yet.
	p7, err := r.svc.PreviewIdleCleanup(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if p7.Groups != 0 || p7.Bytes != 0 {
		t.Fatalf("expected 0 eligible at 7 days, got %+v", p7)
	}

	// At 5 days: both eligible, op2 (8 bytes) sorted before op1 (4 bytes).
	p5, err := r.svc.PreviewIdleCleanup(ctx, 5)
	if err != nil {
		t.Fatal(err)
	}
	if p5.Groups != 2 || p5.Bytes != 12 || len(p5.Operations) != 2 || p5.Operations[0].OperationID != op2 {
		t.Fatalf("unexpected 5-day preview: %+v", p5)
	}

	// Clean up only op1.
	dg, db, err := r.svc.CleanUpIdle(ctx, 5, &op1)
	if err != nil {
		t.Fatal(err)
	}
	if dg != 1 || db != 4 {
		t.Fatalf("expected 1 group / 4 bytes deleted, got %d / %d", dg, db)
	}
	if _, err := r.svc.Group(ctx, f1.GroupID); err == nil {
		t.Fatal("expected op1 group to be deleted")
	}
	if _, err := r.svc.Group(ctx, f2.GroupID); err != nil {
		t.Fatalf("expected op2 group to remain: %v", err)
	}

	// Policy can be toggled off via SetRetention.
	if _, err := r.svc.SetRetention(ctx, alice, false, 14); err != nil {
		t.Fatal(err)
	}
	if d := r.svc.IdleRetention(); d != 0 {
		t.Fatalf("expected IdleRetention=0 when disabled, got %v", d)
	}
}

func TestUsedUpByFetchStartsIdleClock(t *testing.T) {
	r := newRig(1 << 20)
	r.svc.cfg.IdleRetention = 7 * 24 * time.Hour

	now := time.Date(2026, 12, 11, 12, 38, 32, 0, time.UTC)
	r.svc.now = func() time.Time { return now }

	ctx := context.Background()
	op := uuid.New()
	f := r.put(t, op, "one-shot", "payload.bin", "data")
	strat, err := r.svc.CreateStrategy(ctx, f.GroupID, alice, via(1, true, f))
	if err != nil {
		t.Fatal(err)
	}
	if g := r.group(t, f.GroupID); g.IdleSince != nil {
		t.Fatalf("active group should not have IdleSince, got %v", g.IdleSince)
	}

	// Consuming the final download uses up the strategy and immediately starts the idle clock.
	if _, err := r.svc.Fetch(ctx, "dist-1", strat.StrategyID, nil); err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	if g := r.group(t, f.GroupID); g.IdleSince == nil || !g.IdleSince.Equal(now) {
		t.Fatalf("used-up group IdleSince = %v, want %v", g.IdleSince, now)
	}

	// After 7 days, Sweep auto-deletes the group.
	now = now.Add(7 * 24 * time.Hour)
	r.svc.Sweep(ctx)
	if _, err := r.svc.Group(ctx, f.GroupID); err == nil {
		t.Fatal("used-up group should have been auto-deleted after 7 days")
	}
}
