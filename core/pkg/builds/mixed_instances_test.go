package builds

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Instances of one factory kind declaring different schemas under one
// version: bob-a an older release (no "screen" command), bob-b a newer one.
// The kind's schema is bob-b's.

const (
	bobAQueue = "logos.factory.rpc.bob-a"
	bobBQueue = "logos.factory.rpc.bob-b"
)

func newerBob() protocol.BuildSchema {
	sc := bobSchema()
	sc.Commands = append(sc.Commands, protocol.BuildCommand{ID: "screen", Op: 7})
	return sc
}

// mixedRig is a rig with bob-a (older) and bob-b (newer) registered.
func mixedRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.reg.schemas["bob"] = &models.ModuleBuildSchema{BuildSchema: newerBob()}
	r.reg.own = map[string]bool{"bob-a": true}
	r.reg.setActive(bobInstance("bob-a", 1), bobInstance("bob-b", 1))
	return r
}

func withScreen(in *BuildInput) { in.Commands = []string{"hello", "screen"} }

// A build with a command only bob-b declares goes to bob-b alone, whichever
// instance the offers start at, and keeps bob-b's schema.
func TestMixedInstancesNewCommandGoesToTheNewer(t *testing.T) {
	r := mixedRig(t)
	for i := range 4 {
		b := r.queue(t, withScreen)
		r.svc.Tick(context.Background())
		got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
		if got.Instance != "bob-b" {
			t.Fatalf("build %d on %q", i, got.Instance)
		}
		if got.SchemaID != "v1-7-commands" {
			t.Fatalf("build %d keeps schema %q", i, got.SchemaID)
		}
	}
	for _, c := range r.rpc.recorded() {
		if c.op == protocol.TypeFactoryBuild && c.queue != bobBQueue {
			t.Fatalf("offered to %s", c.queue)
		}
	}
}

// A build of commands both declare goes to either, and keeps the schema of
// the one that took it.
func TestMixedInstancesOldCommandsGoToEither(t *testing.T) {
	r := mixedRig(t)
	on := map[string]string{}
	for range 4 {
		b := r.queue(t, nil)
		r.svc.Tick(context.Background())
		got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
		on[got.Instance] = got.SchemaID
	}
	if on["bob-a"] != "v1-6-commands" || on["bob-b"] != "v1-7-commands" {
		t.Fatalf("instances and their schemas: %v", on)
	}
}

// With only the older instance running, a build with the new command is
// refused as it is made; one queued before waits for an instance that can
// build it, and says why if none comes.
func TestMixedInstancesNewCommandWithOnlyTheOlder(t *testing.T) {
	r := mixedRig(t)
	b := r.queue(t, withScreen)
	r.reg.setActive(bobInstance("bob-a", 1))

	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(withScreen))
	var v *ValidationError
	if !errors.As(err, &v) || !strings.Contains(v.Problems["instances"], `bob-a: commands`) {
		t.Fatalf("got %v %v", err, problemsOf(err))
	}

	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateQueued)
	if n := len(r.rpc.recorded()); n != 0 {
		t.Fatalf("offered %d times", n)
	}
	r.clock = r.clock.Add(31 * time.Minute)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorTimeout || !strings.Contains(got.Error.Message, "bob-a: commands") {
		t.Fatalf("error %+v", got.Error)
	}
}

// One instance refusing a build passes it on: another takes it.
func TestMixedInstancesRefusalPassesItOn(t *testing.T) {
	r := mixedRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		if c.queue == bobAQueue {
			return refuse(c, protocol.CodeValidationFailed, "out of punches"), nil
		}
		return accept(c), nil
	}
	for range 4 {
		b := r.queue(t, nil)
		r.svc.Tick(context.Background())
		if got := r.get(t, b.BuildID.String(), models.BuildStateBuilding); got.Instance != "bob-b" || got.Error != nil {
			t.Fatalf("on %q, error %+v", got.Instance, got.Error)
		}
	}
}

// Every instance refusing it fails it, with each one's reason, on the last
// that refused it, with the request it refused.
func TestMixedInstancesAllRefuse(t *testing.T) {
	r := mixedRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		return refuse(c, protocol.CodeValidationFailed, "out of punches at "+c.queue), nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorRefused || !strings.Contains(got.Error.Message, bobAQueue) || !strings.Contains(got.Error.Message, bobBQueue) {
		t.Fatalf("error %+v", got.Error)
	}
	calls := r.rpc.recorded()
	last := calls[len(calls)-1]
	if got.Request != string(last.raw) || got.Instance != strings.TrimPrefix(last.queue, "logos.factory.rpc.") {
		t.Fatalf("kept the request %q on %q", got.Request, got.Instance)
	}
}

// One busy, the other refusing: it waits for the busy one.
func TestMixedInstancesBusyAndRefusing(t *testing.T) {
	r := mixedRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		if c.queue == bobAQueue {
			return refuse(c, protocol.CodeBusy, "4 builds under way"), nil
		}
		return refuse(c, protocol.CodeValidationFailed, "out of punches"), nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateQueued)
}

func pinned(instance string, more ...func(in *BuildInput)) func(in *BuildInput) {
	return func(in *BuildInput) {
		in.Instance = instance
		for _, m := range more {
			m(in)
		}
	}
}

// A build pinned to an instance goes there alone.
func TestPinnedBuildGoesThere(t *testing.T) {
	r := mixedRig(t)
	for range 4 {
		b := r.queue(t, pinned("bob-a"))
		if b.PinnedInstance != "bob-a" {
			t.Fatalf("pinned to %q", b.PinnedInstance)
		}
		r.svc.Tick(context.Background())
		if got := r.get(t, b.BuildID.String(), models.BuildStateBuilding); got.Instance != "bob-a" {
			t.Fatalf("on %q", got.Instance)
		}
	}
	for _, c := range r.rpc.recorded() {
		if c.op == protocol.TypeFactoryBuild && c.queue != bobAQueue {
			t.Fatalf("offered to %s", c.queue)
		}
	}
}

// A pin to an instance that cannot build it, or that does not run, is
// refused as the build is made.
func TestPinnedBuildRefused(t *testing.T) {
	r := mixedRig(t)
	for name, c := range map[string]struct {
		in        func(in *BuildInput)
		key, want string
	}{
		// Checked against the instance's own schema.
		"lacks a command": {pinned("bob-a", withScreen), "commands[1]", `"screen" is not a command`},
		"not running":     {pinned("bob-z"), "instance", `no "bob" instance bob-z runs`},
	} {
		_, err := r.svc.CreateBuild(context.Background(), opID, r.input(c.in))
		var v *ValidationError
		if !errors.As(err, &v) || !strings.Contains(v.Problems[c.key], c.want) {
			t.Errorf("%s: %v %v", name, err, problemsOf(err))
		}
	}
}

// A pinned build waits while its instance does not run, and says so if it
// times out; one whose instance now declares another schema version fails.
func TestPinnedBuildWaits(t *testing.T) {
	r := mixedRig(t)
	b := r.queue(t, pinned("bob-a"))
	r.reg.setActive(bobInstance("bob-b", 1))
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateQueued)
	if n := len(r.rpc.recorded()); n != 0 {
		t.Fatalf("offered %d times", n)
	}
	r.clock = r.clock.Add(31 * time.Minute)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorTimeout || !strings.Contains(got.Error.Message, "bob-a, is not running") {
		t.Fatalf("error %+v", got.Error)
	}

	r = mixedRig(t)
	b = r.queue(t, pinned("bob-a"))
	r.reg.setActive(bobInstance("bob-a", 2), bobInstance("bob-b", 1))
	r.svc.Tick(context.Background())
	got = r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorSchemaChanged || !strings.Contains(got.Error.Message, "bob-a now declares build schema version 2") {
		t.Fatalf("error %+v", got.Error)
	}
}

// A kind lists its instances, each with its versions, whether a build can
// go to it, and its commands.
func TestKindInstances(t *testing.T) {
	r := mixedRig(t)
	r.reg.setActive(bobInstance("bob-b", 1), bobInstance("bob-a", 1), bobInstance("bob-c", 2))
	kinds, err := r.svc.Kinds(context.Background())
	if err != nil || len(kinds) != 1 {
		t.Fatalf("%v %v", kinds, err)
	}
	k := kinds[0]
	if k.Running() != 2 || len(k.Instances) != 3 {
		t.Fatalf("instances %+v", k.Instances)
	}
	a, b, c := k.Instances[0], k.Instances[1], k.Instances[2]
	if a.Instance != "bob-a" || !a.Current || slices.Contains(a.Commands, "screen") || a.Version != "dev" ||
		b.Instance != "bob-b" || !slices.Contains(b.Commands, "screen") ||
		c.Instance != "bob-c" || c.Current || c.SchemaVersion != 2 {
		t.Fatalf("instances %+v", k.Instances)
	}
}

// devRig has bob-a (an older release) and bob-dev, a development instance
// whose schema, version 2, has the "screen" command.
func devRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.reg.schemas["bob"] = &models.ModuleBuildSchema{BuildSchema: bobSchema()}
	dev := bobInstance("bob-dev", 2)
	dev.Dev = true
	dev.Build.Commands = append(dev.Build.Commands, protocol.BuildCommand{ID: "screen", Op: 7})
	r.reg.own = map[string]bool{"bob-dev": true}
	r.reg.setActive(bobInstance("bob-a", 1), dev)
	return r
}

// An Auto build never goes to a development instance; one pinned to it
// follows its own schema, its new command and version among it, and goes
// there.
func TestDevInstance(t *testing.T) {
	r := devRig(t)
	for range 4 {
		b := r.queue(t, nil)
		r.svc.Tick(context.Background())
		if got := r.get(t, b.BuildID.String(), models.BuildStateBuilding); got.Instance != "bob-a" {
			t.Fatalf("an Auto build on %q", got.Instance)
		}
	}
	b := r.queue(t, pinned("bob-dev", withScreen))
	if b.SchemaVersion != 2 || !b.PinnedDev || !slices.Contains(b.Commands, "screen") {
		t.Fatalf("pinned: version %d, dev %v, commands %v", b.SchemaVersion, b.PinnedDev, b.Commands)
	}
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateBuilding); got.Instance != "bob-dev" || got.SchemaID != "v2-7-commands" {
		t.Fatalf("pinned build on %q, schema %q", got.Instance, got.SchemaID)
	}
}

// With development instances alone, an Auto build is refused as it is
// made, and one queued before waits, saying why if it times out.
func TestDevInstancesAlone(t *testing.T) {
	r := devRig(t)
	b := r.queue(t, nil)
	r.reg.schemas["bob"] = r.reg.active[1].Build
	r.reg.setActive(r.reg.active[1])
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(nil))
	var v *ValidationError
	if !errors.As(err, &v) || !strings.Contains(v.Problems["instance"], "only development instances") {
		t.Fatalf("got %v %v", err, problemsOf(err))
	}
	// b was made for version 1; the dev instance declares 2: no instance
	// of its version, and the kind's is another. It fails.
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateFailed); got.Error.Code != models.BuildErrorSchemaChanged {
		t.Fatalf("error %+v", got.Error)
	}

	// A dev instance of the build's version: it waits.
	r = devRig(t)
	b = r.queue(t, nil)
	r.reg.active[1].Build.Version = 1
	r.reg.setActive(r.reg.active[1])
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateQueued)
	r.clock = r.clock.Add(31 * time.Minute)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateFailed); !strings.Contains(got.Error.Message, "only development instances run") {
		t.Fatalf("error %+v", got.Error)
	}
}
