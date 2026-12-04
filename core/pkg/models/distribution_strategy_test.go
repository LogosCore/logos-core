package models

import (
	"testing"
	"time"
)

// Off before all, then ended (at its end exactly too), then used up.
func TestDistributionStrategyStateAt(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Minute), now.Add(time.Minute)
	for _, tc := range []struct {
		why       string
		active    bool
		downloads int64
		until     *time.Time
		want      DistributionStrategyState
	}{
		{"on, no end", true, 3, nil, DistributionStrategyActive},
		{"on, before its end", true, 1, &future, DistributionStrategyActive},
		{"off", false, 3, &future, DistributionStrategyInactive},
		{"off and ended", false, 3, &past, DistributionStrategyInactive},
		{"ended", true, 3, &past, DistributionStrategyExpired},
		{"at its end", true, 3, &now, DistributionStrategyExpired},
		{"ended and used up", true, 0, &past, DistributionStrategyExpired},
		{"used up", true, 0, nil, DistributionStrategyUsedUp},
	} {
		d := DistributionStrategy{Active: tc.active, AvailableDownloads: tc.downloads, ActiveUntil: tc.until}
		if got := d.StateAt(now); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.why, got, tc.want)
		}
	}
}

// A sequence that gave each of its files its share is used up; one with no
// files is not (that is a problem, not a state).
func TestDistributionStrategySequenceUsedUp(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	d := DistributionStrategy{Active: true, AvailableDownloads: 9, Rolling: RollingSequential, PerFile: 2,
		Files: []StrategyFile{{Grants: 2}, {Grants: 1}}}
	if got := d.StateAt(now); got != DistributionStrategyActive {
		t.Fatalf("a share left: %s", got)
	}
	d.Files[1].Grants = 2
	if got := d.StateAt(now); got != DistributionStrategyUsedUp {
		t.Fatalf("each file had its share: %s", got)
	}
	d.Rolling = RollingInTurn
	if got := d.StateAt(now); got != DistributionStrategyActive {
		t.Fatalf("in turn knows no shares: %s", got)
	}
	d.Rolling, d.Files = RollingSequential, nil
	if got := d.StateAt(now); got != DistributionStrategyActive {
		t.Fatalf("no files: %s", got)
	}
}

// Each rolling's pick among the files there (live: indexes in Files).
func TestDistributionStrategyPick(t *testing.T) {
	files := func(grants ...int64) []StrategyFile {
		out := make([]StrategyFile, len(grants))
		for i, g := range grants {
			out[i] = StrategyFile{Grants: g}
		}
		return out
	}
	never := func(int) int { t.Fatal("rnd called"); return 0 }
	for _, tc := range []struct {
		why  string
		d    DistributionStrategy
		live []int
		rnd  func(int) int
		want int
		ok   bool
	}{
		{"none there", DistributionStrategy{Files: files(0, 0)}, nil, never, 0, false},
		{"in turn: the first", DistributionStrategy{Rolling: RollingInTurn, Files: files(0, 0, 0)}, []int{0, 1, 2}, never, 0, true},
		{"in turn: the next", DistributionStrategy{Rolling: RollingInTurn, Granted: 4, Files: files(2, 1, 1)}, []int{0, 1, 2}, never, 1, true},
		{"in turn: among those there", DistributionStrategy{Rolling: RollingInTurn, Granted: 3, Files: files(0, 0, 0)}, []int{0, 2}, never, 2, true},
		{"random", DistributionStrategy{Rolling: RollingRandom, Files: files(0, 0, 0)}, []int{0, 2}, func(n int) int { return n - 1 }, 2, true},
		{"least downloaded", DistributionStrategy{Rolling: RollingLeastDownloaded, Files: files(3, 1, 2)}, []int{0, 1, 2}, never, 1, true},
		{"least downloaded: the first of the least", DistributionStrategy{Rolling: RollingLeastDownloaded, Files: files(3, 1, 1)}, []int{0, 1, 2}, never, 1, true},
		{"least downloaded: of those there", DistributionStrategy{Rolling: RollingLeastDownloaded, Files: files(3, 0, 2)}, []int{0, 2}, never, 2, true},
		{"sequential: the first with a share left", DistributionStrategy{Rolling: RollingSequential, PerFile: 2, Files: files(2, 1, 0)}, []int{0, 1, 2}, never, 1, true},
		{"sequential: past one not there", DistributionStrategy{Rolling: RollingSequential, PerFile: 2, Files: files(2, 1, 0)}, []int{0, 2}, never, 2, true},
		{"sequential: done", DistributionStrategy{Rolling: RollingSequential, PerFile: 1, Files: files(1, 1)}, []int{0, 1}, never, 0, false},
	} {
		got, ok := tc.d.Pick(tc.live, tc.rnd)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: %d %v, want %d %v", tc.why, got, ok, tc.want, tc.ok)
		}
	}
}
