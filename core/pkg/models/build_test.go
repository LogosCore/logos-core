package models

import "testing"

// The factory's work for a build's sessions: a build pinned to a
// development instance there alone; any other on every instance but a
// development one.
func TestFactoryWorkOn(t *testing.T) {
	prod, dev, other := Module{Instance: "bob-1"}, Module{Instance: "bob-dev", Dev: true}, Module{Instance: "bob-dev2", Dev: true}
	auto, pinned := &Build{}, &Build{PinnedInstance: "bob-dev", PinnedDev: true}
	pinnedProd := &Build{PinnedInstance: "bob-1"}
	for _, c := range []struct {
		b    *Build
		m    Module
		want bool
	}{
		{auto, prod, true}, {auto, dev, false},
		{pinned, dev, true}, {pinned, prod, false}, {pinned, other, false},
		{pinnedProd, prod, true}, {pinnedProd, dev, false},
	} {
		if got := FactoryWorkOn(c.b, c.m); got != c.want {
			t.Errorf("%+v on %s: %v", c.b, c.m.Instance, got)
		}
	}
}
