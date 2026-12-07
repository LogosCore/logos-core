package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
)

// TestIntegrationModuleRegistryRecordStatus pins how status read outside a
// heartbeat (after an action) is stored: it replaces last_metrics, not merges
// into it, leaves liveness alone, and never touches an instance that is no
// longer registered.
func TestIntegrationModuleRegistryRecordStatus(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewModuleRegistryRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup: %v", err)
	}
	if err := repo.Upsert(ctx, &models.Module{Type: "channel", Name: "http", Instance: "http-1", RPCQueue: "q.http-1", Version: "dev"}); err != nil {
		t.Fatal(err)
	}
	beat := time.Now().UTC().Truncate(time.Millisecond)
	if ok, err := repo.TouchHeartbeat(ctx, "http-1", "healthy", map[string]any{"draining": false, "open": 3}, nil, beat); !ok || err != nil {
		t.Fatalf("heartbeat: %v %v", ok, err)
	}

	if err := repo.RecordStatus(ctx, "http-1", map[string]any{"draining": true}); err != nil {
		t.Fatalf("RecordStatus: %v", err)
	}
	got, err := repo.FindByInstance(ctx, "http-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.LastMetrics) != 1 || got.LastMetrics["draining"] != true {
		t.Errorf("last_metrics = %v, want only the status read", got.LastMetrics)
	}
	if got.LastHeartbeatAt == nil || !got.LastHeartbeatAt.Equal(beat) || got.LastStatus != "healthy" {
		t.Errorf("liveness changed: %v %q", got.LastHeartbeatAt, got.LastStatus)
	}

	// Not registered any more, or never: nothing written, no error.
	if ok, err := repo.MarkDeregistered(ctx, "http-1", "shutdown", time.Now()); !ok || err != nil {
		t.Fatalf("deregister: %v %v", ok, err)
	}
	for _, instance := range []string{"http-1", "nobody"} {
		if err := repo.RecordStatus(ctx, instance, map[string]any{"draining": false}); err != nil {
			t.Errorf("RecordStatus(%s): %v", instance, err)
		}
	}
	if got, _ := repo.FindByInstance(ctx, "http-1"); got.LastMetrics["draining"] != true {
		t.Errorf("a deregistered instance's status changed: %v", got.LastMetrics)
	}
}

// TestIntegrationModuleRegistryLatestIcons pins a kind's icon: the one its
// most recent registration that sent an icon carried, whatever the instance's
// state, and only kinds of the type asked for. Its light-theme icon is that
// same registration's, never an older one's.
func TestIntegrationModuleRegistryLatestIcons(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewModuleRegistryRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup: %v", err)
	}
	at := time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC)
	register := func(typ, name, instance, icon string, minutes int, light ...string) {
		t.Helper()
		m := &models.Module{Type: typ, Name: name, Instance: instance, RPCQueue: "q." + instance, Icon: icon,
			RegisteredAt: at.Add(time.Duration(minutes) * time.Minute)}
		if len(light) > 0 {
			m.IconLight = light[0]
		}
		if err := repo.Upsert(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	register("channel", "http", "http-1", "<svg old/>", 0, "<svg old light/>")
	register("channel", "http", "http-2", "<svg new/>", 5)
	register("channel", "http", "http-3", "", 9) // a newer instance without one keeps the kind's icon
	register("channel", "dns", "dns-1", "", 1)
	register("factory", "bob", "bob-1", "<svg bob/>", 2, "<svg bob light/>")
	if ok, err := repo.MarkDeregistered(ctx, "http-2", "shutdown", at.Add(10*time.Minute)); !ok || err != nil {
		t.Fatalf("deregister: %v %v", ok, err)
	}

	got, err := repo.LatestIcons(ctx, "channel")
	if err != nil {
		t.Fatal(err)
	}
	// http-2 sent no light icon: http-1's older one must not come with it.
	if len(got) != 1 || got["http"] != (models.ModuleIcon{Icon: "<svg new/>"}) {
		t.Errorf("channel icons = %v, want only http's newest", got)
	}
	want := models.ModuleIcon{Icon: "<svg bob/>", IconLight: "<svg bob light/>"}
	if got, err := repo.LatestIcons(ctx, "factory"); err != nil || len(got) != 1 || got["bob"] != want {
		t.Errorf("factory icons = %v (%v)", got, err)
	}

	// Registering again without a light icon drops the stored one.
	register("factory", "bob", "bob-1", "<svg bob/>", 3)
	if m, err := repo.FindByInstance(ctx, "bob-1"); err != nil || m.IconLight != "" {
		t.Errorf("bob-1 after re-registering without a light icon: %+v (%v)", m, err)
	}
}

// TestIntegrationModuleRegistryBlock pins what a block does on a real server:
// a registration of a blocked instance is refused with ErrInstanceBlocked and
// changes nothing, unblocking leaves it deregistered and free to register, and
// only a gone instance's row can be deleted.
func TestIntegrationModuleRegistryBlock(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewModuleRegistryRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup: %v", err)
	}
	at := time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC)
	reg := func() error {
		return repo.Upsert(ctx, &models.Module{Type: "channel", Name: "http", Instance: "http-1", RPCQueue: "q.http-1", RegisteredAt: at})
	}
	if err := reg(); err != nil {
		t.Fatal(err)
	}
	by := models.ModuleActor{Type: "user", ID: "u-1", Name: "ana"}
	if ok, err := repo.Block(ctx, "http-1", "not ours", by, at); !ok || err != nil {
		t.Fatalf("Block: %v %v", ok, err)
	}
	if ok, err := repo.Block(ctx, "http-1", "again", by, at); ok || err != nil {
		t.Fatalf("a second Block: %v %v", ok, err)
	}
	if err := reg(); !errors.Is(err, ErrInstanceBlocked) {
		t.Fatalf("registering a blocked instance: %v", err)
	}
	got, err := repo.FindByInstance(ctx, "http-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != models.ModuleStatusBlocked || got.BlockReason != "not ours" || got.BlockedBy == nil || got.BlockedBy.Name != "ana" ||
		got.BlockedAt == nil || !got.BlockedAt.Equal(at) {
		t.Fatalf("row = %+v", got)
	}
	if ok, err := repo.Delete(ctx, "http-1"); ok || err != nil {
		t.Fatalf("deleting a blocked row: %v %v", ok, err)
	}

	if ok, err := repo.Unblock(ctx, "http-1", at); !ok || err != nil {
		t.Fatalf("Unblock: %v %v", ok, err)
	}
	if got, _ := repo.FindByInstance(ctx, "http-1"); got.Status != models.ModuleStatusDeregistered || got.BlockedBy != nil || got.BlockReason != "" {
		t.Fatalf("row after unblock = %+v", got)
	}
	if err := reg(); err != nil {
		t.Fatalf("registering after unblock: %v", err)
	}
	if ok, err := repo.Delete(ctx, "http-1"); ok || err != nil {
		t.Fatalf("deleting a registered row: %v %v", ok, err)
	}
	if ok, err := repo.MarkDeregistered(ctx, "http-1", "shutdown", at); !ok || err != nil {
		t.Fatalf("deregister: %v %v", ok, err)
	}
	if ok, err := repo.Delete(ctx, "http-1"); !ok || err != nil {
		t.Fatalf("deleting a gone row: %v %v", ok, err)
	}
	if _, err := repo.FindByInstance(ctx, "http-1"); !errors.Is(err, qmgo.ErrNoSuchDocuments) {
		t.Fatalf("row still there: %v", err)
	}
	if ok, err := repo.Unblock(ctx, "nobody", at); ok || err != nil {
		t.Fatalf("unblocking nobody: %v %v", ok, err)
	}
}

// TestIntegrationModuleRegistryDistribution pins a channel's distribution
// declaration: kept as it came (a param's default as JSON reads it, an empty
// one kept as one), cleared by a registration without it, and the
// distributors listed by instance, every state or registered ones alone.
func TestIntegrationModuleRegistryDistribution(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewModuleRegistryRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup: %v", err)
	}
	schema := protocol.DistributionSchema{Fields: []protocol.FieldSpec{
		{Key: "path", Num: 1, Type: protocol.FieldString, Required: true},
		{Key: "limit", Num: 2, Type: protocol.FieldInt, Min: 1, Default: 3},
	}, Summary: []string{"path"}}
	register := func(instance, moduleType string, d *protocol.DistributionSchema) {
		t.Helper()
		mod := &models.Module{Type: moduleType, Name: "example", Instance: instance, RPCQueue: "q." + instance, RegisteredAt: time.Now().UTC()}
		if d != nil {
			mod.Distribution = &models.ModuleDistributionSchema{DistributionSchema: *d}
		}
		if err := repo.Upsert(ctx, mod); err != nil {
			t.Fatal(err)
		}
	}
	register("dist-2", "channel", &protocol.DistributionSchema{})
	register("dist-1", "channel", &schema)
	register("plain-1", "channel", nil)
	register("factory-1", "factory", nil)

	got, err := repo.FindByInstance(ctx, "dist-1")
	if err != nil || got.Distribution == nil || len(got.Distribution.Fields) != 2 || got.Distribution.Summary[0] != "path" {
		t.Fatalf("dist-1's: %+v %v", got.Distribution, err)
	}
	if err := protocol.ValidateDistributionSchema(got.Distribution.DistributionSchema); err != nil {
		t.Fatalf("read back, it does not validate: %v", err)
	}
	if p := protocol.ValidateDistributionParams(got.Distribution.DistributionSchema, map[string]any{"path": "/x", "limit": float64(2)}); p != nil {
		t.Fatalf("params against it: %v", p)
	}
	if got, _ := repo.FindByInstance(ctx, "dist-2"); got.Distribution == nil || len(got.Distribution.Fields) != 0 {
		t.Fatalf("an empty declaration: %+v", got.Distribution)
	}
	names := func(registeredOnly bool) []string {
		t.Helper()
		mods, err := repo.Distributors(ctx, registeredOnly)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, m := range mods {
			out = append(out, m.Instance)
		}
		return out
	}
	if got := names(false); len(got) != 2 || got[0] != "dist-1" || got[1] != "dist-2" {
		t.Fatalf("distributors: %v", got)
	}
	if ok, err := repo.MarkDeregistered(ctx, "dist-2", "shutdown", time.Now().UTC()); !ok || err != nil {
		t.Fatalf("deregister: %v %v", ok, err)
	}
	if got := names(true); len(got) != 1 || got[0] != "dist-1" {
		t.Fatalf("registered distributors: %v", got)
	}
	if got := names(false); len(got) != 2 {
		t.Fatalf("every distributor: %v", got)
	}
	register("dist-1", "channel", nil)
	if got, _ := repo.FindByInstance(ctx, "dist-1"); got.Distribution != nil {
		t.Fatalf("a registration without it kept it: %+v", got.Distribution)
	}
	if got := names(false); len(got) != 1 || got[0] != "dist-2" {
		t.Fatalf("after dist-1 stopped distributing: %v", got)
	}
}

// Build schemas: the kind's from its registered instances (not the most
// recent registration), each kept once by a hash of it, and a build's the
// one kept for it, else the kind's.
func TestIntegrationModuleRegistryBuildSchemas(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewModuleRegistryRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup: %v", err)
	}
	at := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	schema := func(commands ...string) protocol.BuildSchema {
		sc := protocol.BuildSchema{SchemaVersion: protocol.BuildSchemaV3, Version: 6}
		for i, c := range commands {
			sc.Commands = append(sc.Commands, protocol.BuildCommand{ID: c, Op: i + 1})
		}
		return sc
	}
	older, newer := schema("sleep", "exit"), schema("sleep", "exit", "screen_stream")
	register := func(instance, version string, sc protocol.BuildSchema, minutes int) {
		t.Helper()
		m := &models.Module{Type: protocol.ServiceFactory, Name: "bob", Instance: instance, Version: version, RPCQueue: "q." + instance,
			Build: &models.ModuleBuildSchema{BuildSchema: sc}, RegisteredAt: at.Add(time.Duration(minutes) * time.Minute)}
		if err := repo.Upsert(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	register("bob-b", "v0.57.0", newer, 0)
	register("bob-a", "v0.56.0", older, 5) // registered last, an older release
	got, err := repo.LatestBuildSchema(ctx, "bob")
	if err != nil || got == nil || len(got.Commands) != 3 {
		t.Fatalf("latest %+v %v", got, err)
	}
	all, err := repo.LatestBuildSchemas(ctx)
	if err != nil || len(all["bob"].Commands) != 3 {
		t.Fatalf("latest of every kind %+v %v", all, err)
	}
	// The newer one stopped: the running one's.
	if ok, err := repo.MarkDeregistered(ctx, "bob-b", "shutdown", at.Add(10*time.Minute)); !ok || err != nil {
		t.Fatalf("deregister: %v %v", ok, err)
	}
	if got, _ := repo.LatestBuildSchema(ctx, "bob"); got == nil || len(got.Commands) != 2 {
		t.Fatalf("with bob-b stopped: %+v", got)
	}

	id, err := repo.KeepBuildSchema(ctx, "bob", newer)
	if err != nil || len(id) != 64 {
		t.Fatalf("keep: %q %v", id, err)
	}
	if again, err := repo.KeepBuildSchema(ctx, "bob", newer); err != nil || again != id {
		t.Fatalf("kept again: %q %v", again, err)
	}
	if n, _ := db.Collection(buildSchemasCollection).Count(ctx, bson.M{}); n != 1 {
		t.Fatalf("%d kept", n)
	}
	// Read by a fresh repository (nothing remembered): the build's own,
	// though the kind's is now the older one.
	fresh := NewModuleRegistryRepository(db)
	b := &models.Build{ModuleName: "bob", SchemaID: id}
	if got, err := fresh.SessionSchemaOf(ctx, b); err != nil || got == nil || len(got.Commands) != 3 || got.Commands[2].ID != "screen_stream" {
		t.Fatalf("the build's: %+v %v", got, err)
	}
	// One that names none, or one no longer kept: the kind's.
	for _, b := range []*models.Build{{ModuleName: "bob"}, {ModuleName: "bob", SchemaID: "gone"}} {
		if got, err := fresh.SessionSchemaOf(ctx, b); err != nil || got == nil || len(got.Commands) != 2 {
			t.Fatalf("%q: %+v %v", b.SchemaID, got, err)
		}
	}
}
