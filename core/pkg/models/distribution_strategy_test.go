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
