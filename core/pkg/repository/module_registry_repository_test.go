package repository

import (
	"strings"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.mongodb.org/mongo-driver/bson"
)

func TestRegisteredInstanceFilter_ScopesToRegistered(t *testing.T) {
	f := registeredInstanceFilter("http-1")
	if f["instance"] != "http-1" {
		t.Errorf("instance = %v, want http-1", f["instance"])
	}
	if f["status"] != models.ModuleStatusRegistered {
		t.Errorf("status = %v, want %q", f["status"], models.ModuleStatusRegistered)
	}
}

func TestHeartbeatUpdate_OmitsEmptyStatusAndNilMetrics(t *testing.T) {
	at := time.Unix(1000, 0).UTC()

	full := heartbeatUpdate("healthy", map[string]any{"x": 1}, nil, at)
	set := full["$set"].(bson.M)
	if set["last_heartbeat_at"] != at {
		t.Errorf("last_heartbeat_at = %v, want %v", set["last_heartbeat_at"], at)
	}
	if set["last_status"] != "healthy" {
		t.Errorf("last_status = %v, want healthy", set["last_status"])
	}
	if _, ok := set["last_metrics"]; !ok {
		t.Error("expected last_metrics to be set")
	}

	bare := heartbeatUpdate("", nil, nil, at)["$set"].(bson.M)
	if _, ok := bare["last_status"]; ok {
		t.Error("empty status should not be written")
	}
	if _, ok := bare["last_metrics"]; ok {
		t.Error("nil metrics should not be written")
	}
	if bare["last_heartbeat_at"] != at {
		t.Error("last_heartbeat_at must always be written")
	}
}

func TestDeregisterUpdate_Shape(t *testing.T) {
	at := time.Unix(2000, 0).UTC()
	set := deregisterUpdate("shutdown", at)["$set"].(bson.M)
	if set["status"] != models.ModuleStatusDeregistered {
		t.Errorf("status = %v, want deregistered", set["status"])
	}
	if set["deregister_reason"] != "shutdown" {
		t.Errorf("reason = %v, want shutdown", set["deregister_reason"])
	}
	if set["deregistered_at"] != at {
		t.Errorf("deregistered_at = %v, want %v", set["deregistered_at"], at)
	}
}

func TestMarkDeadUpdate_Shape(t *testing.T) {
	at := time.Unix(3000, 0).UTC()
	set := markDeadUpdate(at)["$set"].(bson.M)
	if set["status"] != models.ModuleStatusDead {
		t.Errorf("status = %v, want dead", set["status"])
	}
	if set["declared_dead_at"] != at {
		t.Errorf("declared_dead_at = %v, want %v", set["declared_dead_at"], at)
	}
}

func TestTakeoverUpdate_RevivesByUnsettingEndState(t *testing.T) {
	reg := &models.Module{
		Type:         "channel",
		Name:         "http",
		Instance:     "http-1",
		Version:      "1.2.0",
		RPCQueue:     "logos.channel.rpc.http-1",
		RegisteredAt: time.Unix(4000, 0).UTC(),
	}
	u := takeoverUpdate(reg)

	set := u["$set"].(bson.M)
	if set["status"] != models.ModuleStatusRegistered {
		t.Errorf("status = %v, want registered", set["status"])
	}
	if set["rpc_queue"] != "logos.channel.rpc.http-1" {
		t.Errorf("rpc_queue = %v", set["rpc_queue"])
	}
	if set["module_name"] != "http" {
		t.Errorf("module_name = %v, want http", set["module_name"])
	}

	unset := u["$unset"].(bson.M)
	for _, k := range []string{"deregistered_at", "deregister_reason", "declared_dead_at", "last_heartbeat_at", "last_status", "last_metrics"} {
		if _, ok := unset[k]; !ok {
			t.Errorf("expected %q to be unset on takeover", k)
		}
	}
}

func TestListFilter_EmptyMatchesAll(t *testing.T) {
	if f := listFilter(ModuleFilter{}); len(f) != 0 {
		t.Errorf("no filter → %v, want empty filter (all rows)", f)
	}
	if f := listFilter(ModuleFilter{Statuses: []string{}, Types: []string{}}); len(f) != 0 {
		t.Errorf("empty statuses and types → %v, want empty filter (all rows)", f)
	}
}

func TestListFilter_ScopesToStatuses(t *testing.T) {
	f := listFilter(ModuleFilter{Statuses: []string{models.ModuleStatusRegistered, models.ModuleStatusDead}})
	cond, ok := f["status"].(bson.M)
	if !ok {
		t.Fatalf("status condition = %T, want bson.M", f["status"])
	}
	in, ok := cond["$in"].([]string)
	if !ok || len(in) != 2 {
		t.Fatalf("$in = %v, want 2-element string slice", cond["$in"])
	}
	if in[0] != models.ModuleStatusRegistered || in[1] != models.ModuleStatusDead {
		t.Errorf("$in = %v, want [registered dead]", in)
	}
}

func TestStaleRegisteredFilter_UsesIfNullFallback(t *testing.T) {
	cutoff := time.Unix(5000, 0).UTC()
	f := staleRegisteredFilter(cutoff)

	if f["status"] != models.ModuleStatusRegistered {
		t.Errorf("status = %v, want registered", f["status"])
	}
	expr, ok := f["$expr"].(bson.M)
	if !ok {
		t.Fatalf("$expr missing or wrong type: %T", f["$expr"])
	}
	lt, ok := expr["$lt"].(bson.A)
	if !ok || len(lt) != 2 {
		t.Fatalf("$lt = %v, want 2-element array", expr["$lt"])
	}
	ifNull, ok := lt[0].(bson.M)
	if !ok {
		t.Fatalf("expected $ifNull operand, got %T", lt[0])
	}
	args, ok := ifNull["$ifNull"].(bson.A)
	if !ok || args[0] != "$last_heartbeat_at" || args[1] != "$registered_at" {
		t.Errorf("$ifNull args = %v, want [$last_heartbeat_at $registered_at]", ifNull["$ifNull"])
	}
	if lt[1] != cutoff {
		t.Errorf("cutoff operand = %v, want %v", lt[1], cutoff)
	}
}

func TestTakeoverUpdate_ManagementFields(t *testing.T) {
	withManifest := &models.Module{
		Instance: "http-1", AppliedRevision: 4,
		Manifest:     &models.ModuleManifest{ManagementManifest: protocol.ManagementManifest{SchemaVersion: "1"}},
		ManifestHash: "abc",
	}
	u := takeoverUpdate(withManifest)
	set, unset := u["$set"].(bson.M), u["$unset"].(bson.M)
	if set["manifest"] != withManifest.Manifest || set["manifest_hash"] != "abc" || set["applied_revision"] != int64(4) {
		t.Errorf("$set = %v", set)
	}
	for _, k := range []string{"rejected", "restart_required", "last_apply_error"} {
		if _, ok := unset[k]; !ok {
			t.Errorf("%q should be cleared on register", k)
		}
	}
	if _, ok := unset["manifest"]; ok {
		t.Error("manifest must not be unset when declared")
	}

	// A registration that declares none removes the old manifest.
	u = takeoverUpdate(&models.Module{Instance: "http-1"})
	set, unset = u["$set"].(bson.M), u["$unset"].(bson.M)
	if _, ok := set["manifest"]; ok {
		t.Error("manifest set without a declaration")
	}
	if _, ok := unset["manifest"]; !ok {
		t.Error("manifest should be unset when not declared")
	}
	if _, ok := unset["manifest_hash"]; !ok {
		t.Error("manifest_hash should be unset when not declared")
	}
	if _, ok := unset["connection"]; !ok {
		t.Error("connection should be unset when not declared")
	}

	if _, ok := unset["icon"]; !ok {
		t.Error("icon should be unset when not sent")
	}
	if u := takeoverUpdate(&models.Module{Instance: "http-1", Icon: "<svg/>"}); u["$set"].(bson.M)["icon"] != "<svg/>" {
		t.Error("icon not set when sent")
	}

	conn := &models.ModuleConnectionSchema{ConnectionSchema: protocol.ConnectionSchema{SchemaVersion: "1", Version: 1}}
	u = takeoverUpdate(&models.Module{Instance: "http-1", Connection: conn})
	if u["$set"].(bson.M)["connection"] != conn {
		t.Error("connection not set when declared")
	}
	if _, ok := u["$unset"].(bson.M)["build"]; !ok {
		t.Error("build should be unset when not declared")
	}

	build := &models.ModuleBuildSchema{BuildSchema: protocol.BuildSchema{SchemaVersion: "1", Version: 1}}
	u = takeoverUpdate(&models.Module{Instance: "bob-1", Build: build})
	if u["$set"].(bson.M)["build"] != build {
		t.Error("build not set when declared")
	}
}

func TestHeartbeatUpdate_AppliedRevision(t *testing.T) {
	rev := int64(7)
	set := heartbeatUpdate("healthy", nil, &rev, time.Unix(1, 0))["$set"].(bson.M)
	if set["applied_revision"] != int64(7) {
		t.Errorf("applied_revision = %v", set["applied_revision"])
	}
	if _, ok := heartbeatUpdate("healthy", nil, nil, time.Unix(1, 0))["$set"].(bson.M)["applied_revision"]; ok {
		t.Error("absent applied_revision must not be written")
	}
}

func TestApplyResultUpdate(t *testing.T) {
	at := time.Unix(9, 0).UTC()
	u := applyResultUpdate(protocol.ConfigApplyReply{AppliedRevision: 3, Rejected: map[string]string{"k": "no"}, RestartRequired: []string{"m"}}, at)
	set, unset := u["$set"].(bson.M), u["$unset"].(bson.M)
	if set["applied_revision"] != int64(3) || set["last_apply_at"] != at || set["rejected"] == nil || set["restart_required"] == nil {
		t.Errorf("$set = %v", set)
	}
	if _, ok := unset["last_apply_error"]; !ok {
		t.Error("a successful apply must clear last_apply_error")
	}
	u = applyResultUpdate(protocol.ConfigApplyReply{AppliedRevision: 3}, at)
	unset = u["$unset"].(bson.M)
	if _, ok := unset["rejected"]; !ok {
		t.Error("no rejections → rejected unset")
	}
	if _, ok := unset["restart_required"]; !ok {
		t.Error("nothing to restart → restart_required unset")
	}
}

func TestLatestPerKind(t *testing.T) {
	v := func(n int) *models.ModuleConnectionSchema {
		return &models.ModuleConnectionSchema{ConnectionSchema: protocol.ConnectionSchema{Version: n}}
	}
	// Sorted as the query sorts: by name, newest first within a name.
	got := latestPerKind([]models.Module{
		{Name: "dns", Connection: v(1)},
		{Name: "http", Connection: v(3)},
		{Name: "http", Connection: v(2)},
	})
	if len(got) != 2 || got["http"].Version != 3 || got["dns"].Version != 1 {
		t.Errorf("latest = %v", got)
	}
}

func TestLatestIconPerKind(t *testing.T) {
	// Sorted as the query sorts them: by name, newest first.
	got := latestIconPerKind([]models.Module{
		{Name: "bob", Icon: "<svg new/>"},
		{Name: "bob", Icon: "<svg old/>", IconLight: "<svg old light/>"},
		{Name: "http", Icon: ""},
		{Name: "http", Icon: "<svg http/>", IconLight: "<svg http light/>"},
	})
	// bob's newest sent no light icon: the older one's does not come along.
	bob, http := models.ModuleIcon{Icon: "<svg new/>"}, models.ModuleIcon{Icon: "<svg http/>", IconLight: "<svg http light/>"}
	if len(got) != 2 || got["bob"] != bob || got["http"] != http {
		t.Errorf("icons = %v", got)
	}
}

func TestBlockUpdates(t *testing.T) {
	at := time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC)
	by := models.ModuleActor{Type: "user", ID: "u-1", Name: "ana"}
	u := blockUpdate("not ours", by, at)
	set, unset := u["$set"].(bson.M), u["$unset"].(bson.M)
	if set["status"] != models.ModuleStatusBlocked || set["blocked_at"] != at || set["blocked_by"] != by || set["block_reason"] != "not ours" {
		t.Errorf("$set = %v", set)
	}
	if _, ok := unset["last_metrics"]; !ok {
		t.Error("a blocked instance keeps its status values")
	}
	if u := blockUpdate("", by, at); u["$unset"].(bson.M)["block_reason"] == nil {
		t.Error("an old reason survives a block without one")
	}
	u = unblockUpdate(at)
	if s := u["$set"].(bson.M); s["status"] != models.ModuleStatusDeregistered || s["deregistered_at"] != at {
		t.Errorf("unblock $set = %v", s)
	}
	for _, k := range []string{"blocked_at", "blocked_by", "block_reason"} {
		if _, ok := u["$unset"].(bson.M)[k]; !ok {
			t.Errorf("unblock keeps %s", k)
		}
		if _, ok := takeoverUpdate(&models.Module{Instance: "http-1"})["$unset"].(bson.M)[k]; !ok {
			t.Errorf("a registration keeps %s", k)
		}
	}
	if f := notBlockedFilter("http-1"); f["status"].(bson.M)["$ne"] != models.ModuleStatusBlocked {
		t.Errorf("filter = %v", f)
	}
}

// A kind's build schema: a registered instance's first, then the highest
// version, the newest factory version (semver, with or without its "v"; one
// that is not semver last), the first instance id. Never the most recent
// registration's for that alone.
func TestPickBuildSchema(t *testing.T) {
	row := func(instance, status, version string, schemaVersion int) models.Module {
		return models.Module{Instance: instance, Status: status, Version: version,
			Build: &models.ModuleBuildSchema{BuildSchema: protocol.BuildSchema{Version: schemaVersion}}}
	}
	reg, gone := models.ModuleStatusRegistered, models.ModuleStatusDeregistered
	dev := func(m models.Module) models.Module { m.Dev = true; return m }
	for name, c := range map[string]struct {
		rows []models.Module
		want string
	}{
		"newer factory version":       {[]models.Module{row("bob-a", reg, "v0.55.0", 6), row("bob-b", reg, "v0.56.0", 6)}, "bob-b"},
		"without its v":               {[]models.Module{row("bob-a", reg, "0.56.1", 6), row("bob-b", reg, "v0.56.0", 6)}, "bob-a"},
		"a numbered one before dev":   {[]models.Module{row("bob-a", reg, "dev", 6), row("bob-b", reg, "v0.1.0", 6)}, "bob-b"},
		"higher schema version first": {[]models.Module{row("bob-a", reg, "v0.40.0", 7), row("bob-b", reg, "v0.56.0", 6)}, "bob-a"},
		"registered over stopped":     {[]models.Module{row("bob-a", gone, "v0.60.0", 9), row("bob-b", reg, "v0.56.0", 6)}, "bob-b"},
		"stopped when none runs":      {[]models.Module{row("bob-a", gone, "v0.55.0", 6), row("bob-b", "dead", "v0.56.0", 6)}, "bob-b"},
		"a tie: the first id":         {[]models.Module{row("bob-b", reg, "dev", 6), row("bob-a", reg, "dev", 6)}, "bob-a"},
		"not a development instance":  {[]models.Module{dev(row("bob-dev", reg, "dev", 7)), row("bob-a", reg, "v0.56.0", 6)}, "bob-a"},
		"a development one alone":     {[]models.Module{dev(row("bob-dev", reg, "dev", 7)), row("bob-a", gone, "v0.56.0", 6)}, "bob-dev"},
	} {
		if got := pickBuildSchema(c.rows).Instance; got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

// A session's schema: existing minion commands (with an op) keep their built
// params/ops while refreshing dynamic_commands flags from latest; the factory's
// own (factory commands, op-less composites) and new non-colliding op-bearing
// commands come from the kind's latest so dynamic command loading can load them.
func TestSessionSchema(t *testing.T) {
	built := &models.ModuleBuildSchema{BuildSchema: protocol.BuildSchema{
		Commands: []protocol.BuildCommand{
			{ID: "ls", Op: 4, Params: []protocol.FieldSpec{{Key: "path", Num: 1}}},
			{ID: "audio_inputs", Op: 36, Result: protocol.ResultTable},
			{ID: "old_plan", Composite: true, Uses: []string{"ls"}},
			{ID: "grab", Op: 9, Composite: true, Uses: []string{"ls"}},
		},
		FactoryCommands: []protocol.FactoryCommand{{ID: "build_info"}},
	}}
	latest := &models.ModuleBuildSchema{BuildSchema: protocol.BuildSchema{
		DynamicCommands: &protocol.BuildDynamicCommands{Add: true, Remove: true},
		Commands: []protocol.BuildCommand{
			{ID: "ls", Op: 4, Postprocess: true, Params: []protocol.FieldSpec{{Key: "dir", Num: 1}}, DynamicCommands: &protocol.DynamicCommandsOverride{Remove: protocol.Bool(false)}},
			{ID: "audio_inputs", Op: 36, Result: protocol.ResultTable, RowActions: []protocol.TableRowAction{{ID: "listen", Label: "Listen", Command: "microphone"}}},
			{ID: "screen", Op: 39},
			{ID: "sweep", Composite: true, Uses: []string{"ls"}},
		},
		FactoryCommands: []protocol.FactoryCommand{{ID: "build_info"}, {ID: "session_info"}},
	}}
	got := sessionSchema(built, latest)
	var ids []string
	for _, c := range got.Commands {
		ids = append(ids, c.ID)
	}
	if strings.Join(ids, " ") != "ls audio_inputs grab screen sweep" {
		t.Errorf("commands %v", ids)
	}
	if len(got.Commands[1].RowActions) != 1 || got.Commands[1].RowActions[0].ID != "listen" {
		t.Errorf("audio_inputs row actions not refreshed: %+v", got.Commands[1].RowActions)
	}
	if got.Commands[0].Params[0].Key != "path" {
		t.Errorf("ls is not the minion's: %+v", got.Commands[0])
	}
	if !got.Commands[0].Postprocess {
		t.Errorf("ls postprocess not refreshed from latest: %+v", got.Commands[0])
	}
	if got.DynamicCommands == nil || !got.DynamicCommands.Add {
		t.Errorf("dynamic commands not refreshed: %+v", got.DynamicCommands)
	}
	if got.Commands[0].DynamicCommands == nil || got.Commands[0].DynamicCommands.Remove == nil || *got.Commands[0].DynamicCommands.Remove {
		t.Errorf("ls dynamic command override not refreshed: %+v", got.Commands[0].DynamicCommands)
	}
	if len(got.FactoryCommands) != 2 || got.FactoryCommands[1].ID != "session_info" {
		t.Errorf("factory commands %+v", got.FactoryCommands)
	}
	if len(built.Commands) != 4 || len(built.Commands[1].RowActions) != 0 {
		t.Errorf("built changed: %+v", built.Commands)
	}
	if sessionSchema(built, nil) != built {
		t.Error("without a latest schema: not the built one")
	}
}
