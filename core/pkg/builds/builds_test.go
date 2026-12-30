package builds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

// --- fixtures ------------------------------------------------------------

var (
	opID  = uuid.MustParse("6b1e2f3a-4c5d-4e6f-8a9b-0c1d2e3f4a5b")
	alice = models.ModuleActor{Type: "user", ID: "u-alice", Name: "alice"}
)

const bobQueue = "logos.factory.rpc.bob-1"

// bobSchema is BOB's build schema.
func bobSchema() protocol.BuildSchema {
	return protocol.BuildSchema{
		SchemaVersion: protocol.BuildSchemaV3, Version: 1,
		Channels: []protocol.BuildChannel{{
			ModuleName: "http", Versions: []int{2},
			Kinds: []protocol.BuildKind{{Kind: protocol.KindReverseCall, Fields: []protocol.FieldSpec{
				{Key: "method", Type: protocol.FieldEnum, Default: "POST", Options: []protocol.EnumOption{{Value: "GET"}, {Value: "POST"}}},
				pathPrefix,
			}}},
		}},
		Fields: []protocol.FieldSpec{
			{Key: "greeting", Type: protocol.FieldString, Default: "hello from BOB"},
			{Key: "kill_date", Type: protocol.FieldDatetime},
			{Key: "punches", Type: protocol.FieldEnumList, Options: []protocol.EnumOption{{Value: "jab"}, {Value: "hook"}}},
			{Key: "badge", Type: protocol.FieldFile, Accept: []string{"image/*"}, MaxSize: 1024},
		},
		Targets: []protocol.BuildTarget{
			{ID: "dummy", Format: "json", Platforms: []string{"any/any"}},
			{ID: "dummy-lite", Format: "json", Platforms: []string{"any/any"}},
		},
		Commands: []protocol.BuildCommand{
			{ID: "sleep", Op: 1, Required: true},
			{ID: "exit", Op: 2, Required: true},
			{ID: "hello", Op: 3, Default: true},
			{ID: "ls", Op: 4, Default: true},
			{ID: "download", Op: 5},
			{ID: "shell", Op: 6, Targets: []string{"dummy"}},
		},
	}
}

func bobInstance(name string, version int) models.Module {
	sc := bobSchema()
	sc.Version = version
	return models.Module{Type: protocol.ServiceFactory, Name: "bob", Instance: name, Version: "dev",
		RPCQueue: "logos.factory.rpc." + name, Status: models.ModuleStatusRegistered, Build: &models.ModuleBuildSchema{BuildSchema: sc}}
}

var pathPrefix = protocol.FieldSpec{Key: "path_prefix", Type: protocol.FieldString, Default: "/", Pattern: `^/`}

// httpSchema is the HTTP channel's connection schema, which BOB's minions
// read: reverse-call only.
func httpSchema() *protocol.ConnectionSchema {
	return &protocol.ConnectionSchema{SchemaVersion: protocol.ConnectionSchemaV2, Version: 2, Kinds: map[string]protocol.ConnectionKind{
		protocol.KindReverseCall: {Fields: []protocol.FieldSpec{
			{Key: "base_url", Type: protocol.FieldURL, Required: true},
			{Key: "request_timeout", Type: protocol.FieldDuration, Default: "40s"},
		}},
	}}
}

type rig struct {
	svc      *Service
	reg      *fakeRegistry
	chs      *fakeChannels
	rpc      *fakeCaller
	store    *fakeStore
	files    *fakeFiles
	builds   *fakeBuilds
	minions  *fakeMinions
	sessions *fakeSessions
	reserved *fakeReservations
	logs     *fakeLogs
	clock    time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	sc := bobSchema()
	dns := &protocol.ConnectionSchema{SchemaVersion: protocol.ConnectionSchemaV2, Version: 1, Kinds: map[string]protocol.ConnectionKind{
		protocol.KindReverseCall: {Fields: []protocol.FieldSpec{{Key: "zone", Type: protocol.FieldString}}},
	}}
	r := &rig{
		reg: &fakeRegistry{schemas: map[string]*models.ModuleBuildSchema{"bob": {BuildSchema: sc}}},
		// BOB's minions do not speak dns.
		chs:     &fakeChannels{schemas: map[string]*protocol.ConnectionSchema{"http": httpSchema(), "dns": dns}},
		rpc:     &fakeCaller{},
		store:   &fakeStore{objects: map[string][]byte{}},
		files:   &fakeFiles{rows: map[uuid.UUID]models.BuildFile{}},
		builds:  &fakeBuilds{rows: map[uuid.UUID]*models.Build{}},
		logs:    &fakeLogs{},
		minions: &fakeMinions{rows: map[uuid.UUID]models.Minion{}},
		clock:   time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC),
	}
	r.reg.setActive(bobInstance("bob-1", 1))
	r.sessions = &fakeSessions{rows: map[uuid.UUID]*models.MinionSession{}}
	r.reserved = &fakeReservations{rows: map[uuid.UUID]models.MinionSessionReservation{}}
	r.svc = NewService(Repos{Files: r.files, Builds: r.builds, Logs: r.logs, Minions: r.minions, Sessions: r.sessions, Reservations: r.reserved},
		r.reg, r.chs, r.rpc, r.store, testLinks, Config{}, zap.NewNop())
	r.svc.now = func() time.Time { return r.clock }
	t.Cleanup(r.svc.Stop)
	return r
}

func (r *rig) input(mutate func(in *BuildInput)) BuildInput {
	in := BuildInput{
		Description: " A dummy for the EU front's dry run ",
		ModuleName:  "bob", Target: "dummy", Platform: "any/any",
		Values: map[string]any{"punches": []any{"jab"}},
		Connections: []ConnectionInput{{
			ModuleName: "http", Name: "edge", Description: " EU front, first stage ",
			Settings: map[string]any{"base_url": "https://edge.example.com"}, Values: map[string]any{"path_prefix": "/cdn/"},
		}},
		Actor: alice,
	}
	if mutate != nil {
		mutate(&in)
	}
	return in
}

func (r *rig) upload(t *testing.T, name, mediaType, content string) *models.BuildFile {
	t.Helper()
	f, err := r.svc.UploadFile(context.Background(), opID, name, mediaType, strings.NewReader(content), int64(len(content)), alice)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (r *rig) queue(t *testing.T, mutate func(in *BuildInput)) *models.Build {
	t.Helper()
	b, err := r.svc.CreateBuild(context.Background(), opID, r.input(mutate))
	if err != nil {
		t.Fatalf("CreateBuild: %v %v", err, problemsOf(err))
	}
	return b
}

// started queues a build and lets bob-1 take it.
func (r *rig) started(t *testing.T) *models.Build {
	t.Helper()
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	return r.get(t, b.BuildID.String(), models.BuildStateBuilding)
}

func (r *rig) get(t *testing.T, id, wantState string) *models.Build {
	t.Helper()
	b, err := r.svc.Build(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if wantState != "" && b.State != wantState {
		t.Fatalf("state %s, want %s (error %+v)", b.State, wantState, b.Error)
	}
	return b
}

// envelope is a factory's call to core from instance.
func envelope(t *testing.T, instance, op string, payload any) messaging.Envelope {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return messaging.Envelope{Type: op, Version: protocol.EnvelopeVersionV1,
		Source: protocol.Source{Service: protocol.ServiceFactory, Instance: instance}, Payload: raw}
}

func problemsOf(err error) map[string]string {
	var v *ValidationError
	if errors.As(err, &v) {
		return v.Problems
	}
	return nil
}

func rpcCode(err error) string {
	var e *messaging.RPCError
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// --- creating builds -----------------------------------------------------

func TestCreateBuildQueues(t *testing.T) {
	r := newRig(t)
	badge := r.upload(t, "badge.png", "image/png", "png!")
	b := r.queue(t, func(in *BuildInput) { in.Values["badge"] = badge.FileID.String() })

	if b.State != models.BuildStateQueued || b.SchemaVersion != 1 || b.Deadline != r.clock.Add(30*time.Minute) ||
		b.CreatedBy != alice || b.BuildID.Version() != 4 {
		t.Fatalf("build %+v", b)
	}
	// Defaults filled in, as a factory gets them.
	if b.Values["greeting"] != "hello from BOB" || b.Values["badge"] != badge.FileID.String() {
		t.Fatalf("values %v", b.Values)
	}
	if len(b.FileIDs) != 1 || b.FileIDs[0] != badge.FileID {
		t.Fatalf("file ids %v", b.FileIDs)
	}
	// Each connection's settings as an endpoint export, defaults filled in.
	conn := b.Connections.Items[0]
	if conn.Endpoint.Format != protocol.ChannelEndpointExportV2 || conn.Endpoint.Name != "edge" || conn.Endpoint.Kind != protocol.KindReverseCall ||
		conn.Endpoint.Channel != (protocol.ExportChannel{ModuleName: "http", SchemaVersion: 2}) ||
		conn.Endpoint.Params["base_url"] != "https://edge.example.com" || conn.Endpoint.Params["request_timeout"] != "40s" ||
		conn.Values["method"] != "POST" || conn.Values["path_prefix"] != "/cdn/" {
		t.Fatalf("connection %+v", conn)
	}
	// The notes stay core's.
	if len(b.ConnectionDescriptions) != 1 || b.ConnectionDescriptions[0] != "EU front, first stage" {
		t.Fatalf("descriptions %q", b.ConnectionDescriptions)
	}
	if b.Description != "A dummy for the EU front's dry run" {
		t.Fatalf("description %q", b.Description)
	}
	// None picked: the target's default and required ones.
	if got := strings.Join(b.Commands, " "); got != "sleep exit hello ls" {
		t.Fatalf("commands %s", got)
	}
}

func TestCreateBuildCommands(t *testing.T) {
	r := newRig(t)
	for _, c := range []struct {
		target string
		picked []string
		want   string
	}{
		// The required ones are added, and all of them sorted as the
		// factory lists them.
		{"dummy", []string{"shell", "hello"}, "sleep exit hello shell"},
		{"dummy", []string{"exit", "download"}, "sleep exit download"},
		// An empty pick is no commands but the required ones; none named
		// is the defaults.
		{"dummy", []string{}, "sleep exit"},
		{"dummy-lite", nil, "sleep exit hello ls"},
	} {
		b := r.queue(t, func(in *BuildInput) { in.Target, in.Commands = c.target, c.picked })
		if got := strings.Join(b.Commands, " "); got != c.want {
			t.Errorf("%s %v: commands %s, want %s", c.target, c.picked, got, c.want)
		}
	}
}

func TestCreateBuildConnectionDescriptions(t *testing.T) {
	r := newRig(t)
	if b := r.queue(t, func(in *BuildInput) { in.Connections[0].Description = " " }); b.ConnectionDescriptions != nil {
		t.Fatalf("no notes kept as %q", b.ConnectionDescriptions)
	}
	// Characters, not bytes, are counted.
	long := strings.Repeat("é", MaxDescriptionLength)
	if b := r.queue(t, func(in *BuildInput) { in.Connections[0].Description = long }); b.ConnectionDescriptions[0] != long {
		t.Fatal("a note of the longest length was cut")
	}
	if b := r.queue(t, func(in *BuildInput) { in.Description = long }); b.Description != long {
		t.Fatal("a build description of the longest length was cut")
	}
}

func TestCreateBuildConnectionNames(t *testing.T) {
	r := newRig(t)
	b := r.queue(t, func(in *BuildInput) {
		in.Connections[0].Name = " "
		in.Connections = append(in.Connections, ConnectionInput{ModuleName: " http ", Name: " backup ",
			Settings: map[string]any{"base_url": "https://backup.example.com", "request_timeout": ""}})
	})
	var names []string
	for _, c := range b.Connections.Items {
		names = append(names, c.Endpoint.Name+"@"+c.Endpoint.Channel.ModuleName)
	}
	if strings.Join(names, " ") != "http-1@http backup@http" {
		t.Fatalf("connections named %v", names)
	}
	if d := b.ConnectionDescriptions; len(d) != 2 || d[0] == "" || d[1] != "" {
		t.Fatalf("descriptions by position %q", d)
	}
	// An emptied setting takes its default.
	if p := b.Connections.Items[1].Endpoint.Params; p["request_timeout"] != "40s" {
		t.Fatalf("params %v", p)
	}
}

// A channel's setting that applies only by another (When: a proxy's address,
// only with route proxy) is checked as an endpoint's: refused, or required,
// by the route it goes with; left out of the request where it does not
// apply (docs: Minion Connection Schema, Fields that depend on another).
func TestCreateBuildConnectionConditions(t *testing.T) {
	r := newRig(t)
	k := r.chs.schemas["http"].Kinds[protocol.KindReverseCall]
	k.Fields = append(k.Fields,
		protocol.FieldSpec{Key: "route", Type: protocol.FieldEnum, Default: "direct",
			Options: []protocol.EnumOption{{Value: "direct"}, {Value: "proxy"}}},
		protocol.FieldSpec{Key: "proxy_url", Type: protocol.FieldURL, Required: true,
			When: &protocol.FieldCondition{Key: "route", Values: []string{"proxy"}}})
	r.chs.schemas["http"].Kinds[protocol.KindReverseCall] = k
	settings := func(s map[string]any) func(in *BuildInput) {
		return func(in *BuildInput) { in.Connections[0].Settings = s }
	}
	const edge, proxy = "https://edge.example.com", "http://10.0.0.2:3128"
	for name, c := range map[string]struct {
		settings map[string]any
		want     string
	}{
		"an address without the proxy":  {map[string]any{"base_url": edge, "proxy_url": proxy}, "only when route is proxy"},
		"the proxy without its address": {map[string]any{"base_url": edge, "route": "proxy"}, "value is required"},
	} {
		_, err := r.svc.CreateBuild(context.Background(), opID, r.input(settings(c.settings)))
		if p := problemsOf(err); p["connections[0].settings.proxy_url"] != c.want {
			t.Errorf("%s: %v (%v)", name, p, err)
		}
	}
	direct := r.queue(t, settings(map[string]any{"base_url": edge}))
	if p := direct.Connections.Items[0].Endpoint.Params; p["route"] != "direct" || p["proxy_url"] != nil {
		t.Errorf("direct: %v", p)
	}
	through := r.queue(t, settings(map[string]any{"base_url": edge, "route": "proxy", "proxy_url": proxy}))
	if p := through.Connections.Items[0].Endpoint.Params; p["proxy_url"] != proxy {
		t.Errorf("through the proxy: %v", p)
	}
}

func TestCreateBuildProblems(t *testing.T) {
	r := newRig(t)
	text := r.upload(t, "notes.txt", "text/plain", "hi")
	for _, c := range []struct {
		key    string
		mutate func(in *BuildInput)
	}{
		{"description", func(in *BuildInput) { in.Description = " " }},
		{"description", func(in *BuildInput) { in.Description = strings.Repeat("é", MaxDescriptionLength+1) }},
		{"target", func(in *BuildInput) { in.Target = "windows-exe" }},
		{"platform", func(in *BuildInput) { in.Platform = "" }},
		{"platform", func(in *BuildInput) { in.Platform = "linux/amd64" }},
		{"values.punches", func(in *BuildInput) { in.Values["punches"] = []any{"uppercut"} }},
		{"values.kill_date", func(in *BuildInput) { in.Values["kill_date"] = "tomorrow" }},
		{"values.color", func(in *BuildInput) { in.Values["color"] = "red" }},
		{"values.badge", func(in *BuildInput) { in.Values["badge"] = uuid.NewString() }},
		{"values.badge", func(in *BuildInput) { in.Values["badge"] = text.FileID.String() }}, // not an image
		{"commands[1]", func(in *BuildInput) { in.Commands = []string{"hello", "keylog"} }},
		{"commands[1]", func(in *BuildInput) { in.Commands = []string{"hello", "hello"} }},
		{"commands[0]", func(in *BuildInput) { in.Target, in.Commands = "dummy-lite", []string{"shell"} }}, // the dummy's only
		{"connections", func(in *BuildInput) { in.Connections = nil }},
		{"connections[0]", func(in *BuildInput) { in.Connections[0].ModuleName = "" }},
		{"connections[0]", func(in *BuildInput) { in.Connections[0].ModuleName = "smtp" }}, // no such channel
		{"connections[0]", func(in *BuildInput) { in.Connections[0].ModuleName = "dns" }},  // not BOB's
		{"connections[0].name", func(in *BuildInput) { in.Connections[0].Name = "Edge Node" }},
		{"connections[0].description", func(in *BuildInput) {
			in.Connections[0].Description = strings.Repeat("é", MaxDescriptionLength+1)
		}},
		{"connections[1].name", func(in *BuildInput) { in.Connections = append(in.Connections, in.Connections[0]) }},
		{"connections[1].name", func(in *BuildInput) { // the second one's default name
			in.Connections[0].Name = "http-2"
			in.Connections = append(in.Connections, ConnectionInput{ModuleName: "http", Settings: in.Connections[0].Settings})
		}},
		{"connections[0].settings.base_url", func(in *BuildInput) { delete(in.Connections[0].Settings, "base_url") }},
		{"connections[0].settings.base_url", func(in *BuildInput) { in.Connections[0].Settings["base_url"] = "edge" }},
		{"connections[0].settings.color", func(in *BuildInput) { in.Connections[0].Settings["color"] = "red" }},
		{"connections[0].values.method", func(in *BuildInput) { in.Connections[0].Values["method"] = "PUT" }},
		{"connections[0].values.color", func(in *BuildInput) { in.Connections[0].Values["color"] = "red" }},
	} {
		_, err := r.svc.CreateBuild(context.Background(), opID, r.input(c.mutate))
		if p := problemsOf(err); p[c.key] == "" {
			t.Errorf("want a problem under %q, got %v (%v)", c.key, p, err)
		}
	}
	if len(r.builds.rows) != 0 {
		t.Fatalf("refused builds were stored: %d", len(r.builds.rows))
	}
}

func TestCreateBuildRefusals(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(r *rig)
		in    func(in *BuildInput)
		want  string
	}{
		"unknown factory": {in: func(in *BuildInput) { in.ModuleName = "alice" }, want: `no "alice" factory`},
		"no instance":     {setup: func(r *rig) { r.reg.setActive() }, want: "no running"},
		"old instances only": {setup: func(r *rig) {
			r.reg.schemas["bob"].Version = 2
			r.reg.setActive(bobInstance("bob-1", 1))
		}, want: "schema version 2"},
		"crypto": {setup: func(r *rig) { r.reg.schemas["bob"].Crypto = "x25519-xchacha20poly1305" }, want: "does not fit"},
		// BOB's minions read version 2 of the HTTP channel's settings.
		"channel version": {setup: func(r *rig) { r.chs.schemas["http"].Version = 3 }, want: "does not fit"},
	} {
		r := newRig(t)
		if c.setup != nil {
			c.setup(r)
		}
		_, err := r.svc.CreateBuild(context.Background(), opID, r.input(c.in))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// --- offering builds -----------------------------------------------------

func TestOfferAccepted(t *testing.T) {
	r := newRig(t)
	badge := r.upload(t, "badge.png", "image/png", "png!")
	b := r.queue(t, func(in *BuildInput) { in.Values["badge"] = badge.FileID.String() })
	r.svc.Tick(context.Background())

	got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
	if got.Instance != "bob-1" || got.FactoryVersion != "dev" || got.StartedAt == nil || got.Deadline != r.clock.Add(30*time.Minute) {
		t.Fatalf("build %+v", got)
	}
	calls := r.rpc.recorded()
	if len(calls) != 1 || calls[0].queue != bobQueue || calls[0].op != protocol.TypeFactoryBuild {
		t.Fatalf("calls %+v", calls)
	}
	// The build keeps the request as it went, byte for byte: its JSON tab
	// shows what the factory got.
	if got.Request == "" || got.Request != string(calls[0].raw) {
		t.Fatalf("the build keeps %s\nthe factory got %s", got.Request, calls[0].raw)
	}
	req := calls[0].payload.(protocol.BuildRequest)
	if p := protocol.ValidateBuildRequest(bobSchema(), req); p != nil {
		t.Fatalf("the request a factory gets does not pass its check: %v", p)
	}
	if got := strings.Join(req.Commands, " "); got != "sleep exit hello ls" {
		t.Fatalf("the factory got commands %s", got)
	}
	// The operators' notes never reach a factory, nor so an artifact.
	if raw := string(calls[0].raw); strings.Contains(raw, "first stage") || strings.Contains(raw, "dry run") {
		t.Fatalf("a description went to the factory: %s", raw)
	}
	// Its links are core's own, good until a minute past the deadline.
	expires := req.Deadline.Add(time.Minute)
	if req.Artifact.UploadURL != testLinks.Sign(ArtifactPath(b.BuildID), expires) || req.Artifact.MaxSize != 256<<20 ||
		req.Files[badge.FileID.String()].URL != testLinks.Sign(FilePath(b.BuildID, badge.FileID), expires) ||
		req.Files[badge.FileID.String()].SHA256 != sha("png!") || req.Actor.ID != "u-alice" {
		t.Fatalf("request %+v", req)
	}
}

// A build's failover policy: the defaults when the operator gives none,
// theirs otherwise, with a connection's own overrides; the factory gets
// them; a policy that does not hold is refused, by key.
func TestBuildFailover(t *testing.T) {
	r := newRig(t)
	b := r.queue(t, nil)
	if got := b.FailoverPolicy(); got != protocol.DefaultBuildFailover() || b.Connections.Items[0].Failover != nil {
		t.Fatalf("defaults: %+v", got)
	}
	off := false
	custom := protocol.BuildFailover{Enabled: true, FailAfter: 10, FailFor: "2m", Wrap: false, CyclePause: "1m", FailbackAfter: "0s"}
	r.queue(t, func(in *BuildInput) {
		in.Failover = &custom
		in.Connections[0].Failover = &protocol.ConnectionFailover{Auto: &off, FailAfter: 3}
	})
	r.svc.Tick(context.Background())
	var req *protocol.BuildRequest
	for _, c := range r.rpc.recorded() {
		if q, ok := c.payload.(protocol.BuildRequest); ok && q.Failover != nil && q.Failover.FailAfter == 10 {
			req = &q
		}
	}
	if req == nil || *req.Failover != custom || req.Connections[0].Failover == nil || req.Connections[0].Failover.FailAfter != 3 ||
		req.Connections[0].FailoverAuto() {
		t.Fatalf("the factory got %+v", req)
	}
	// Overrides that override nothing are none.
	b = r.queue(t, func(in *BuildInput) { in.Connections[0].Failover = &protocol.ConnectionFailover{} })
	if b.Connections.Items[0].Failover != nil {
		t.Fatalf("an empty override kept: %+v", b.Connections.Items[0].Failover)
	}
	bad := custom
	bad.FailFor = "a while"
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.Failover = &bad }))
	var v *ValidationError
	if !errors.As(err, &v) || v.Problems["failover.fail_for"] == "" {
		t.Fatalf("a bad policy: %v", err)
	}
}

// A factory whose minions take a limit of tasks gets one, the operator's or
// protocol.DefaultMaxTasks; one whose minions take none gets none, and a
// limit asked of it is refused, as one past protocol.MaxTasksLimit.
func TestBuildMaxTasks(t *testing.T) {
	r := newRig(t)
	if b := r.queue(t, nil); b.MaxTasks != nil {
		t.Fatalf("a limit for a factory without max tasks: %d", *b.MaxTasks)
	}
	three := 3
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.MaxTasks = &three }))
	var v *ValidationError
	if !errors.As(err, &v) || v.Problems["maxTasks"] == "" {
		t.Fatalf("a limit the factory takes none of: %v", err)
	}
	r.reg.schemas["bob"].MaxTasks = true
	if b := r.queue(t, nil); b.MaxTasks == nil || *b.MaxTasks != protocol.DefaultMaxTasks {
		t.Fatalf("the default: %v", b.MaxTasks)
	}
	b := r.queue(t, func(in *BuildInput) { in.MaxTasks = &three })
	r.svc.Tick(context.Background())
	var req *protocol.BuildRequest
	for _, c := range r.rpc.recorded() {
		if q, ok := c.payload.(protocol.BuildRequest); ok && q.BuildID == b.BuildID.String() {
			req = &q
		}
	}
	if req == nil || req.MaxTasks == nil || *req.MaxTasks != 3 {
		t.Fatalf("the factory got %+v", req)
	}
	over := protocol.MaxTasksLimit + 1
	if _, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.MaxTasks = &over })); !errors.As(err, &v) ||
		v.Problems["maxTasks"] == "" {
		t.Fatalf("a limit past the most: %v", err)
	}
}

// A factory whose minions inflate gets compression on by default, off when
// the operator says so; one whose minions inflate nothing gets none, and
// compression asked of it is refused. The factory learns it in the request.
func TestBuildCompression(t *testing.T) {
	r := newRig(t)
	if b := r.queue(t, nil); b.Compression != "" {
		t.Fatalf("compression for a factory without it: %q", b.Compression)
	}
	on, off := true, false
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.Compression = &on }))
	var v *ValidationError
	if !errors.As(err, &v) || v.Problems["compression"] == "" {
		t.Fatalf("compression the factory's minions do not inflate: %v", err)
	}
	if b := r.queue(t, func(in *BuildInput) { in.Compression = &off }); b.Compression != "" {
		t.Fatalf("off for a factory without it: %q", b.Compression)
	}
	r.reg.schemas["bob"].Compression = []string{protocol.CompressionDeflate}
	if b := r.queue(t, func(in *BuildInput) { in.Compression = &off }); b.Compression != "" {
		t.Fatalf("turned off: %q", b.Compression)
	}
	b := r.queue(t, nil)
	if b.Compression != protocol.CompressionDeflate {
		t.Fatalf("the default: %q", b.Compression)
	}
	r.svc.Tick(context.Background())
	var req *protocol.BuildRequest
	for _, c := range r.rpc.recorded() {
		if q, ok := c.payload.(protocol.BuildRequest); ok && q.BuildID == b.BuildID.String() {
			req = &q
		}
	}
	if req == nil || req.Compression != protocol.CompressionDeflate {
		t.Fatalf("the factory got %+v", req)
	}
}

// A factory's error codes are kept with each build, as they were when it
// was queued. One whose minions take their codes per build gets each
// build's own drawn (the fixed ones kept), on by default and off when the
// operator says so, and learns them in the request; asked of a factory
// whose minions take none per build, they are refused.
func TestBuildErrorCodes(t *testing.T) {
	r := newRig(t)
	r.reg.schemas["bob"].ErrorCodes = []protocol.ErrorCode{{Code: 3, Label: "Its config does not read"}}
	b := r.queue(t, nil)
	if b.UniqueErrorCodes || len(b.ErrorCodes) != 1 || b.ErrorCodes[0] != (models.BuildErrorCode{Code: 3, ExitCode: 3, Label: "Its config does not read"}) {
		t.Fatalf("the declared codes: %+v (drawn %v)", b.ErrorCodes, b.UniqueErrorCodes)
	}
	on, off := true, false
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.UniqueErrorCodes = &on }))
	var v *ValidationError
	if !errors.As(err, &v) || v.Problems["uniqueErrorCodes"] == "" {
		t.Fatalf("codes drawn for a factory without them: %v", err)
	}

	r.reg.schemas["bob"].ErrorCodesPerBuild = true
	r.reg.schemas["bob"].ErrorCodes = []protocol.ErrorCode{
		{Code: 1, Label: "Could not start", Fixed: true},
		{Code: 3, Label: "Its config does not read", Description: "Build it again."},
		{Code: 4, Label: "No connection"},
	}
	if b := r.queue(t, func(in *BuildInput) { in.UniqueErrorCodes = &off }); b.UniqueErrorCodes || len(b.ErrorCodes) != 3 ||
		b.ErrorCodes[1].ExitCode != 3 || b.ErrorCodes[2].ExitCode != 4 {
		t.Fatalf("turned off: %+v", b.ErrorCodes)
	}
	b = r.queue(t, nil)
	if !b.UniqueErrorCodes || len(b.ErrorCodes) != 3 || b.ErrorCodes[0] != (models.BuildErrorCode{Code: 1, ExitCode: 1, Label: "Could not start", Fixed: true}) ||
		b.ErrorCodes[1].Description != "Build it again." {
		t.Fatalf("the default: %+v (drawn %v)", b.ErrorCodes, b.UniqueErrorCodes)
	}
	drawn := []protocol.BuildErrorCode{{Code: 3, ExitCode: b.ErrorCodes[1].ExitCode}, {Code: 4, ExitCode: b.ErrorCodes[2].ExitCode}}
	for _, d := range drawn {
		if d.ExitCode < protocol.ErrorCodePoolMin || d.ExitCode > protocol.MaxErrorCode {
			t.Fatalf("drawn out of the pool: %+v", drawn)
		}
	}
	if drawn[0].ExitCode == drawn[1].ExitCode {
		t.Fatalf("one exit code twice: %+v", drawn)
	}
	r.svc.Tick(context.Background())
	var req *protocol.BuildRequest
	for _, c := range r.rpc.recorded() {
		if q, ok := c.payload.(protocol.BuildRequest); ok && q.BuildID == b.BuildID.String() {
			req = &q
		}
	}
	if req == nil || !reflect.DeepEqual(req.ErrorCodes, drawn) {
		t.Fatalf("the factory got %+v, want %+v", req, drawn)
	}
	if stored := r.get(t, b.BuildID.String(), models.BuildStateBuilding); !reflect.DeepEqual(stored.ErrorCodes, b.ErrorCodes) {
		t.Fatalf("stored %+v, queued %+v", stored.ErrorCodes, b.ErrorCodes)
	}
}

func TestOfferWithCrypto(t *testing.T) {
	r := newRig(t)
	r.reg.schemas["bob"].Crypto = protocol.CryptoAES256CBCHMACSHA256
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())

	stored := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
	req := r.rpc.recorded()[0].payload.(protocol.BuildRequest)
	if req.Crypto == nil || req.Crypto.Suite != protocol.CryptoAES256CBCHMACSHA256 ||
		stored.Crypto == nil || string(req.Crypto.Material) != string(stored.Crypto.Material) {
		t.Fatalf("request crypto %+v, stored %+v", req.Crypto, stored.Crypto)
	}
	var m protocol.AES256CBCHMACSHA256Material
	if err := json.Unmarshal(req.Crypto.Material, &m); err != nil || len(m.EncKey) != 32 || len(m.MACKey) != 32 {
		t.Fatalf("material %s: %v", req.Crypto.Material, err)
	}
	// The keys never leave core but to the factory.
	if raw, _ := json.Marshal(stored); strings.Contains(string(raw), "enc_key") {
		t.Fatalf("keys in the build's JSON: %s", raw)
	}
}

func TestOfferPassesBusyAndUnreachable(t *testing.T) {
	r := newRig(t)
	r.reg.setActive(bobInstance("bob-1", 1), bobInstance("bob-2", 1), bobInstance("bob-3", 1))
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		switch c.queue {
		case "logos.factory.rpc.bob-1":
			return refuse(c, protocol.CodeBusy, "4 of 4 builds running"), nil
		case "logos.factory.rpc.bob-2":
			return protocol.ReplyEnvelope{}, errors.New("rpc timeout")
		}
		return accept(c), nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
	if got.Instance != "bob-3" {
		t.Fatalf("built on %s", got.Instance)
	}
	// Each instance offered it got the same request; the build keeps it, for
	// the one that took it.
	calls := r.rpc.recorded()
	if len(calls) < 2 || got.Request == "" {
		t.Fatalf("calls %d, request %q", len(calls), got.Request)
	}
	for _, c := range calls {
		if string(c.raw) != got.Request {
			t.Errorf("%s got %s\nthe build keeps %s", c.queue, c.raw, got.Request)
		}
	}
}

func TestOfferWhenNoneTakesIt(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) { return refuse(c, protocol.CodeBusy, "busy"), nil }
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateQueued); got.LeaseUntil != nil || got.Instance != "" || got.StartedAt != nil || got.Request != "" {
		t.Fatalf("not put back in the queue: %+v", got)
	}

	// Later, the instance has room.
	r.rpc.answer = nil
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateBuilding)
}

// An offer turned down puts the build back with its queue deadline: busy
// instances cannot keep a build queued past the build timeout.
func TestBusyOffersKeepTheQueueDeadline(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) { return refuse(c, protocol.CodeBusy, "busy"), nil }
	b := r.queue(t, nil)

	r.clock = r.clock.Add(20 * time.Minute)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateQueued); !got.Deadline.Equal(b.Deadline) || got.ArtifactMaxSize != 0 {
		t.Fatalf("after a busy offer: deadline %s (queued with %s), artifact limit %d", got.Deadline, b.Deadline, got.ArtifactMaxSize)
	}

	r.clock = r.clock.Add(11 * time.Minute)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateFailed); got.Error.Code != models.BuildErrorTimeout {
		t.Fatalf("error %+v", got.Error)
	}
}

// A factory starts, and reports, as soon as it accepts: its first progress
// can reach core before its acceptance does.
func TestReportBeforeAcceptance(t *testing.T) {
	r := newRig(t)
	var progress error
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		req := c.payload.(protocol.BuildRequest)
		p := protocol.BuildProgress{BuildID: req.BuildID, Step: "badge"}
		_, progress = r.svc.HandleProgress(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildProgress, p))
		return accept(c), nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	if progress != nil {
		t.Fatalf("progress sent right after accepting: %v", progress)
	}
	// The report came before the plan: both are kept.
	if got := r.get(t, b.BuildID.String(), models.BuildStateBuilding); len(got.StepReports) != 1 || len(got.Plan) != len(bobPlan) {
		t.Fatalf("reports %+v, plan %+v", got.StepReports, got.Plan)
	}
}

func TestOfferWithoutAValidPlan(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		req := c.payload.(protocol.BuildRequest)
		rep, _ := protocol.NewReply(protocol.Envelope{Type: c.op, Version: protocol.EnvelopeVersionV1}, protocol.Source{Service: "factory"},
			protocol.BuildReply{BuildID: req.BuildID, Accepted: true, Steps: []protocol.BuildStep{{ID: "Bad Id", Label: "x"}}})
		return rep, nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	// Built all the same, shown as one step.
	got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
	if got.Plan != nil {
		t.Fatalf("plan %+v", got.Plan)
	}
	if st := Pipeline(got); len(st) != 3 || st[1].ID != "build" || st[1].State != StageRunning {
		t.Fatalf("pipeline %+v", st)
	}
}

// The acceptance is lost, but the factory built it and reported: the result
// stands, the build is not offered again.
func TestResultBeforeLostAcceptance(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		req := c.payload.(protocol.BuildRequest)
		res := protocol.BuildResult{BuildID: req.BuildID, Status: protocol.BuildFailed, Error: &protocol.BuildError{Code: "compile_failed", Message: "x"}}
		if _, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res)); err != nil {
			t.Errorf("result: %v", err)
		}
		return protocol.ReplyEnvelope{}, errors.New("rpc timeout")
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateFailed); got.Error.Code != "compile_failed" {
		t.Fatalf("error %+v", got.Error)
	}
	if n := len(r.rpc.recorded()); n != 1 {
		t.Fatalf("offered %d times", n)
	}
}

func TestOfferRefused(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) {
		return refuse(c, protocol.CodeValidationFailed, "invalid build request: values.greeting: too loud"), nil
	}
	b := r.queue(t, nil)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorRefused || !strings.Contains(got.Error.Message, "too loud") {
		t.Fatalf("error %+v", got.Error)
	}
	// What was refused stays to be seen.
	if calls := r.rpc.recorded(); got.Request == "" || got.Request != string(calls[0].raw) {
		t.Fatalf("the build keeps %q", got.Request)
	}
}

func TestOfferWithoutInstances(t *testing.T) {
	r := newRig(t)
	b := r.queue(t, nil)

	// Restarting: same schema, no instance for now. The build waits.
	r.reg.setActive()
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateQueued)

	// The factory came back with a new schema version: the values no longer
	// follow what it declares.
	r.reg.schemas["bob"].Version = 2
	r.reg.setActive(bobInstance("bob-1", 2))
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateFailed); got.Error.Code != models.BuildErrorSchemaChanged {
		t.Fatalf("error %+v", got.Error)
	}
}

// --- progress and results ------------------------------------------------

func TestProgress(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	report := func(step, message string) {
		t.Helper()
		p := protocol.BuildProgress{BuildID: b.BuildID.String(), Step: step, Message: message}
		rep, err := r.svc.HandleProgress(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildProgress, p))
		if err != nil || !rep.(protocol.BuildProgressReply).Ack {
			t.Fatalf("progress %s: %v", step, err)
		}
	}
	first := r.clock
	report("render", "1 of 3")
	r.clock = r.clock.Add(time.Second)
	report("render", "2 of 3") // a step's time is its first report's; its message the latest
	report("upload", "")
	got := r.get(t, b.BuildID.String(), "")
	if rr := got.StepReports["render"]; !rr.StartedAt.Equal(first) || rr.Message != "2 of 3" || len(got.StepReports) != 2 {
		t.Fatalf("reports %+v", got.StepReports)
	}
	// The plan's first step was never reported: it is done all the same.
	st := Pipeline(got)
	if st[1].ID != "badge" || st[1].State != StageSucceeded || st[2].State != StageSucceeded || st[3].State != StageRunning {
		t.Fatalf("pipeline %+v", st)
	}

	p := protocol.BuildProgress{BuildID: b.BuildID.String(), Step: "render"}
	if _, err := r.svc.HandleProgress(context.Background(), envelope(t, "bob-2", protocol.TypeFactoryBuildProgress, p)); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("another instance's progress: %v", err)
	}
	if _, err := r.svc.CancelBuild(context.Background(), b.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.HandleProgress(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildProgress, p)); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("progress of a cancelled build: %v", err)
	}
	bad := protocol.BuildProgress{BuildID: b.BuildID.String(), Step: "Not A Step"}
	if _, err := r.svc.HandleProgress(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildProgress, bad)); rpcCode(err) != protocol.CodeValidationFailed {
		t.Errorf("malformed progress: %v", err)
	}
}

// succeed has bob-1 upload body and report it as the artifact.
func (r *rig) succeed(t *testing.T, b *models.Build, body string, reported string) (any, error) {
	t.Helper()
	r.store.objects[artifactKey(opID, b.BuildID)] = []byte(body)
	res := protocol.BuildResult{BuildID: b.BuildID.String(), Status: protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{Filename: "bob.json", Size: int64(len(reported)), SHA256: sha(reported), MediaType: "application/json"},
		Warnings: []string{"a dummy"}, Log: "built"}
	return r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res))
}

// settle waits for background artifact checks and cancels.
func (r *rig) settle() { r.svc.wg.Wait() }

func TestSucceededBuild(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	rep, err := r.succeed(t, b, `{"minion":1}`, `{"minion":1}`)
	if err != nil || !rep.(protocol.BuildResultReply).Recorded {
		t.Fatalf("result: %v", err)
	}
	r.settle()
	got := r.get(t, b.BuildID.String(), models.BuildStateSucceeded)
	if got.Artifact.Size != 12 || got.Log != "built" || len(got.Warnings) != 1 || got.FinishedAt == nil {
		t.Fatalf("build %+v", got)
	}
	// The minion can do what its build picked.
	minions, _ := r.svc.Minions(context.Background(), opID)
	if len(minions) != 1 || minions[0].BuildID != b.BuildID || strings.Join(minions[0].Commands, " ") != "sleep exit hello ls" {
		t.Fatalf("minions %+v", minions)
	}

	// The factory missed the reply and sends the result again.
	if rep, err := r.succeed(t, b, `{"minion":1}`, `{"minion":1}`); err != nil || !rep.(protocol.BuildResultReply).Recorded {
		t.Fatalf("repeated result: %v", err)
	}
	rc, _, err := r.svc.OpenArtifact(context.Background(), b.BuildID.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = rc.Close()

	if _, err := r.svc.DeleteArtifact(context.Background(), b.BuildID.String()); err != nil || r.store.has(got.Artifact.ObjectKey) {
		t.Fatalf("delete artifact: %v", err)
	}
	if _, _, err := r.svc.OpenArtifact(context.Background(), b.BuildID.String()); err == nil {
		t.Fatal("a deleted artifact opened")
	}
}

func TestArtifactChecks(t *testing.T) {
	for name, c := range map[string]struct {
		upload, report string
		uploaded       bool
	}{
		"mismatch":     {upload: "tampered", report: "original", uploaded: true},
		"larger":       {upload: "original, and more", report: "original", uploaded: true},
		"not uploaded": {report: "original"},
	} {
		r := newRig(t)
		b := r.started(t)
		var err error
		if c.uploaded {
			_, err = r.succeed(t, b, c.upload, c.report)
		} else {
			res := protocol.BuildResult{BuildID: b.BuildID.String(), Status: protocol.BuildSucceeded,
				Artifact: &protocol.BuildArtifact{Filename: "bob.json", Size: int64(len(c.report)), SHA256: sha(c.report)}}
			_, err = r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res))
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		r.settle()
		got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
		if got.Error.Code != models.BuildErrorArtifactMismatch || r.store.has(artifactKey(opID, b.BuildID)) {
			t.Fatalf("%s: error %+v", name, got.Error)
		}
		if minions, _ := r.svc.Minions(context.Background(), opID); len(minions) != 0 {
			t.Fatalf("%s: a minion was created", name)
		}
	}
}

// A presigned upload cannot be capped: a result reporting an artifact over the
// max_size its instance was given fails the build, and the upload is deleted.
func TestArtifactOverItsLimit(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	if got := r.get(t, b.BuildID.String(), ""); got.ArtifactMaxSize != 256<<20 {
		t.Fatalf("the limit the instance was given is not kept: %d", got.ArtifactMaxSize)
	}
	r.builds.rows[b.BuildID].ArtifactMaxSize = 4 // the setting when it was offered

	if rep, err := r.succeed(t, b, "too big", "too big"); err != nil || !rep.(protocol.BuildResultReply).Recorded {
		t.Fatalf("result: %v", err)
	}
	res := protocol.BuildResult{BuildID: b.BuildID.String(), Status: protocol.BuildSucceeded,
		Artifact: &protocol.BuildArtifact{Filename: "bob.json", Size: 7, SHA256: sha("too big")}}
	if rep, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res)); err != nil ||
		!rep.(protocol.BuildResultReply).Recorded {
		t.Fatalf("repeated result: %v", err)
	}
	r.settle()
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != models.BuildErrorArtifactTooLarge || got.Artifact != nil || got.Log != "built" ||
		r.store.has(artifactKey(opID, b.BuildID)) {
		t.Fatalf("build %+v, error %+v", got, got.Error)
	}
	if minions, _ := r.svc.Minions(context.Background(), opID); len(minions) != 0 {
		t.Fatal("a minion was created")
	}

	// A build offered before core kept the limit is held to the setting.
	old := r.started(t)
	r.builds.rows[old.BuildID].ArtifactMaxSize = 0
	if _, err := r.succeed(t, old, "small", "small"); err != nil {
		t.Fatal(err)
	}
	r.settle()
	r.get(t, old.BuildID.String(), models.BuildStateSucceeded)
}

func TestFailedBuild(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	res := protocol.BuildResult{BuildID: b.BuildID.String(), Status: protocol.BuildFailed,
		Error: &protocol.BuildError{Code: "compile_failed", Message: "go build exited with status 1"}, Log: "undefined: x"}
	for range 2 { // the second is a repeat
		rep, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res))
		if err != nil || !rep.(protocol.BuildResultReply).Recorded {
			t.Fatalf("result: %v", err)
		}
	}
	got := r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if got.Error.Code != "compile_failed" || got.Log != "undefined: x" {
		t.Fatalf("build %+v", got)
	}
}

func TestLateAndForeignResults(t *testing.T) {
	r := newRig(t)
	b := r.started(t)
	res := protocol.BuildResult{BuildID: b.BuildID.String(), Status: protocol.BuildFailed, Error: &protocol.BuildError{Code: "x", Message: "y"}}
	if _, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-2", protocol.TypeFactoryBuildResult, res)); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("another instance's result: %v", err)
	}
	r.clock = r.clock.Add(31 * time.Minute)
	r.svc.Tick(context.Background())
	r.get(t, b.BuildID.String(), models.BuildStateFailed)
	if _, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, res)); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("a result after the deadline: %v", err)
	}
	unknown := res
	unknown.BuildID = protocol.NewID()
	if _, err := r.svc.HandleResult(context.Background(), envelope(t, "bob-1", protocol.TypeFactoryBuildResult, unknown)); rpcCode(err) != protocol.CodeNotFound {
		t.Errorf("an unknown build's result: %v", err)
	}
}

// --- cancel, timeouts, lost factories ------------------------------------

func TestCancel(t *testing.T) {
	r := newRig(t)
	queued := r.queue(t, nil)
	if got, err := r.svc.CancelBuild(context.Background(), queued.BuildID.String(), alice); err != nil || got.State != models.BuildStateCancelled || got.CancelledBy.ID != "u-alice" {
		t.Fatalf("cancel a queued build: %v %+v", err, got)
	}

	running := r.started(t)
	if _, err := r.svc.CancelBuild(context.Background(), running.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	r.settle()
	calls := r.rpc.recorded()
	last := calls[len(calls)-1]
	if last.op != protocol.TypeFactoryBuildCancel || last.queue != bobQueue || last.payload.(protocol.BuildCancelRequest).BuildID != running.BuildID.String() {
		t.Fatalf("cancel call %+v", last)
	}
	if _, err := r.svc.CancelBuild(context.Background(), running.BuildID.String(), alice); err == nil {
		t.Fatal("a finished build was cancelled again")
	}
}

// A build of any state can be deleted: its record, its minion and its
// artifact go, a running one is cancelled on its factory first, and the
// operation's files stay.
func TestDeleteBuild(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.upload(t, "badge.png", "image/png", "png!")
	done := r.started(t)
	if _, err := r.succeed(t, done, "x", "x"); err != nil {
		t.Fatal(err)
	}
	r.settle()
	if len(r.minions.rows) != 1 || !r.store.has(artifactKey(opID, done.BuildID)) {
		t.Fatal("no minion or artifact to delete")
	}
	if err := r.svc.DeleteBuild(ctx, done.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.builds.rows[done.BuildID]; ok || len(r.minions.rows) != 0 || r.store.has(artifactKey(opID, done.BuildID)) {
		t.Fatal("a succeeded build left something behind")
	}

	running := r.started(t)
	if err := r.svc.DeleteBuild(ctx, running.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	r.settle()
	calls := r.rpc.recorded()
	if last := calls[len(calls)-1]; last.op != protocol.TypeFactoryBuildCancel || last.payload.(protocol.BuildCancelRequest).BuildID != running.BuildID.String() {
		t.Fatalf("the running build was not cancelled on its factory: %+v", last)
	}
	queued := r.queue(t, nil)
	if err := r.svc.DeleteBuild(ctx, queued.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	if len(r.builds.rows) != 0 {
		t.Fatalf("builds left: %d", len(r.builds.rows))
	}
	if _, err := r.svc.File(ctx, f.FileID.String()); err != nil || !r.store.has(f.ObjectKey) {
		t.Fatal("deleting builds deleted an operation's file")
	}
	if err := r.svc.DeleteBuild(ctx, queued.BuildID.String(), alice); !errors.Is(err, ErrBuildNotFound) {
		t.Fatalf("deleting a deleted build: %v", err)
	}
}

// Many builds go in one call: by id (one of another operation, or gone,
// skipped; at most MaxBulkBuilds), or every one a filter lets through.
func TestDeleteBuilds(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	a, b, c := r.queue(t, nil), r.queue(t, nil), r.queue(t, nil)
	n, err := r.svc.DeleteBuilds(ctx, opID, []string{a.BuildID.String(), uuid.NewString(), b.BuildID.String()}, nil, alice)
	if err != nil || n != 2 || len(r.builds.rows) != 1 {
		t.Fatalf("by id: %d (%v), %d left", n, err, len(r.builds.rows))
	}
	if n, err := r.svc.DeleteBuilds(ctx, uuid.New(), []string{c.BuildID.String()}, nil, alice); err != nil || n != 0 || len(r.builds.rows) != 1 {
		t.Fatalf("another operation's build: %d (%v)", n, err)
	}
	if _, err := r.svc.DeleteBuilds(ctx, opID, make([]string, MaxBulkBuilds+1), nil, alice); err == nil {
		t.Fatal("more than MaxBulkBuilds by id")
	}
	// Matching: only the filter's go, past one page.
	for range 150 {
		r.queue(t, nil)
	}
	n, err = r.svc.DeleteBuilds(ctx, opID, nil, &repository.BuildFilter{States: []string{models.BuildStateSucceeded}}, alice)
	if err != nil || n != 0 || len(r.builds.rows) != 151 {
		t.Fatalf("a filter none passes: %d (%v)", n, err)
	}
	n, err = r.svc.DeleteBuilds(ctx, opID, nil, &repository.BuildFilter{}, alice)
	if err != nil || n != 151 || len(r.builds.rows) != 0 {
		t.Fatalf("every build: %d (%v), %d left", n, err, len(r.builds.rows))
	}
}

func TestTimeoutsAndLostFactories(t *testing.T) {
	r := newRig(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) { return refuse(c, protocol.CodeBusy, "busy"), nil }
	queued := r.queue(t, nil)
	r.rpc.answer = nil
	running := r.started(t)
	r.rpc.answer = func(c call) (protocol.ReplyEnvelope, error) { return refuse(c, protocol.CodeBusy, "busy"), nil }

	r.clock = r.clock.Add(31 * time.Minute)
	r.svc.Tick(context.Background())
	for _, id := range []string{queued.BuildID.String(), running.BuildID.String()} {
		if got := r.get(t, id, models.BuildStateFailed); got.Error.Code != models.BuildErrorTimeout {
			t.Fatalf("%s: %+v", id, got.Error)
		}
	}

	r.rpc.answer = nil
	lost := r.started(t)
	r.reg.setActive() // the instance died
	r.svc.Tick(context.Background())
	if got := r.get(t, lost.BuildID.String(), models.BuildStateFailed); got.Error.Code != models.BuildErrorFactoryLost {
		t.Fatalf("lost factory: %+v", got.Error)
	}
}

// --- files ---------------------------------------------------------------

func TestFiles(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.upload(t, "badge.png", "image/png", "png!")
	if f.Size != 4 || f.SHA256 != sha("png!") || !r.store.has(f.ObjectKey) {
		t.Fatalf("file %+v", f)
	}
	if _, err := r.svc.UploadFile(ctx, opID, "short.png", "image/png", strings.NewReader("png"), 4, alice); err == nil {
		t.Fatal("an upload shorter than declared was kept")
	}
	if _, err := r.svc.UploadFile(ctx, opID, "big.bin", "", strings.NewReader("x"), 65<<20, alice); err == nil {
		t.Fatal("an upload over the limit was taken")
	}

	// A build refers to it: it stays, through deletes and sweeps.
	r.queue(t, func(in *BuildInput) { in.Values["badge"] = f.FileID.String() })
	if err := r.svc.DeleteFile(ctx, f.FileID.String()); err == nil {
		t.Fatal("a file in use was deleted")
	}
	unused := r.upload(t, "old.png", "image/png", "old!")
	recent := r.upload(t, "new.png", "image/png", "new!")
	r.files.rows[unused.FileID] = withCreated(r.files.rows[unused.FileID], r.clock.Add(-25*time.Hour))
	r.files.rows[f.FileID] = withCreated(r.files.rows[f.FileID], r.clock.Add(-25*time.Hour))
	r.svc.sweepFiles(ctx)
	if _, err := r.svc.File(ctx, unused.FileID.String()); !errors.Is(err, ErrFileNotFound) || r.store.has(unused.ObjectKey) {
		t.Fatal("an old unused upload was kept")
	}
	for _, kept := range []*models.BuildFile{f, recent} {
		if _, err := r.svc.File(ctx, kept.FileID.String()); err != nil {
			t.Fatalf("%s was swept: %v", kept.Name, err)
		}
	}
}

func withCreated(f models.BuildFile, at time.Time) models.BuildFile {
	f.CreatedAt = at
	return f
}

// --- operation cleanup ---------------------------------------------------

func TestDeleteOperationData(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	f := r.upload(t, "badge.png", "image/png", "png!")
	done := r.started(t)
	if _, err := r.succeed(t, done, "x", "x"); err != nil {
		t.Fatal(err)
	}
	r.settle()
	running := r.started(t)
	if err := r.svc.DeleteOperationData(ctx, opID); err != nil {
		t.Fatal(err)
	}
	r.settle()
	if len(r.builds.rows)+len(r.files.rows)+len(r.minions.rows) != 0 || r.store.has(f.ObjectKey) || r.store.has(artifactKey(opID, done.BuildID)) {
		t.Fatal("operation data left behind")
	}
	calls := r.rpc.recorded()
	if last := calls[len(calls)-1]; last.op != protocol.TypeFactoryBuildCancel || last.payload.(protocol.BuildCancelRequest).BuildID != running.BuildID.String() {
		t.Fatalf("the running build was not cancelled on its factory: %+v", last)
	}
}

func TestKinds(t *testing.T) {
	r := newRig(t)
	r.reg.mu.Lock()
	r.reg.icons = map[string]models.ModuleIcon{"bob": {Icon: "<svg bob/>", IconLight: "<svg bob light/>"}}
	r.reg.mu.Unlock()
	kinds, err := r.svc.Kinds(context.Background())
	if err != nil || len(kinds) != 1 {
		t.Fatalf("kinds = %+v (%v)", kinds, err)
	}
	if k := kinds[0]; k.ModuleName != "bob" || k.Running() != 1 || k.Instances[0].Instance != "bob-1" || k.Icon != "<svg bob/>" || k.IconLight != "<svg bob light/>" || k.Schema.Version != 1 {
		t.Errorf("kind = %+v", k)
	}
}

// TestBuildByID pins how a build is named: by its build id, nothing else.
func TestBuildByID(t *testing.T) {
	r := newRig(t)
	b := r.queue(t, nil)
	for _, id := range []string{b.BuildID.String(), " " + b.BuildID.String() + " "} {
		if got, err := r.svc.Build(context.Background(), id); err != nil || got.BuildID != b.BuildID {
			t.Fatalf("%q: %v %+v", id, err, got)
		}
	}
	for _, id := range []string{uuid.NewString(), "01M6A3Q9X7J0B5KQZC2V1RS8TN", ""} {
		if _, err := r.svc.Build(context.Background(), id); !errors.Is(err, ErrBuildNotFound) {
			t.Errorf("%q: %v, want not found", id, err)
		}
	}
}

// fakeSessions holds sessions for persisted-session builds; the rest of the
// repository is not used here.
type fakeSessions struct {
	repository.IMinionSessionRepository
	rows map[uuid.UUID]*models.MinionSession
}

func (f *fakeSessions) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	if s, ok := f.rows[id]; ok {
		return s, nil
	}
	return nil, qmgo.ErrNoSuchDocuments
}

func (f *fakeSessions) SetPersisted(_ context.Context, id uuid.UUID) error {
	s, ok := f.rows[id]
	if !ok {
		return qmgo.ErrNoSuchDocuments // as UpdateOne answers a miss
	}
	s.Persisted = true
	return nil
}

// A build may persist an open session of its operation, for a factory whose
// minions claim one; the factory gets the session id.
func TestCreateBuildPersistedSession(t *testing.T) {
	r := newRig(t)
	sid, other, closed := uuid.New(), uuid.New(), uuid.New()
	seen := r.clock
	gone := r.clock
	r.sessions.rows[sid] = &models.MinionSession{SessionID: sid, OperationID: opID, CreatedAt: r.clock, LastSeenAt: &seen}
	r.sessions.rows[other] = &models.MinionSession{SessionID: other, OperationID: uuid.New(), CreatedAt: r.clock, LastSeenAt: &seen}
	r.sessions.rows[closed] = &models.MinionSession{SessionID: closed, OperationID: opID, CreatedAt: r.clock, ClosedAt: &gone}
	persist := func(id uuid.UUID) func(in *BuildInput) { return func(in *BuildInput) { in.PersistedSession = &id } }

	// BOB's schema in this rig does not declare persisted sessions.
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(persist(sid)))
	if problemsOf(err)["persistedSession"] == "" {
		t.Fatalf("a factory without persisted sessions: %v %v", err, problemsOf(err))
	}
	r.reg.schemas["bob"].BuildSchema.PersistedSessions = true
	for name, id := range map[string]uuid.UUID{"unknown": uuid.New(), "another operation's": other, "closed": closed} {
		_, err := r.svc.CreateBuild(context.Background(), opID, r.input(persist(id)))
		if problemsOf(err)["persistedSession"] == "" {
			t.Errorf("%s session: %v %v", name, err, problemsOf(err))
		}
	}

	b := r.queue(t, persist(sid))
	if b.PersistedSessionID == nil || *b.PersistedSessionID != sid || !r.sessions.rows[sid].Persisted {
		t.Fatalf("build %+v, session persisted=%v", b.PersistedSessionID, r.sessions.rows[sid].Persisted)
	}
	req, _, err := r.svc.request(context.Background(), b, b.Deadline, nil)
	if err != nil || req.SessionID != sid.String() {
		t.Fatalf("the factory's request: %q %v", req.SessionID, err)
	}
}

// fakeReservations keeps reserved session ids.
type fakeReservations struct {
	repository.IMinionSessionReservationRepository
	rows map[uuid.UUID]models.MinionSessionReservation
}

func (f *fakeReservations) Insert(_ context.Context, r *models.MinionSessionReservation) error {
	f.rows[r.SessionID] = *r
	return nil
}

func (f *fakeReservations) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSessionReservation, error) {
	if r, ok := f.rows[id]; ok {
		return &r, nil
	}
	return nil, qmgo.ErrNoSuchDocuments
}

func (f *fakeReservations) DeleteByBuildID(_ context.Context, id uuid.UUID) error {
	for sid, r := range f.rows {
		if r.BuildID == id {
			delete(f.rows, sid)
		}
	}
	return nil
}

func (f *fakeReservations) ReassignBuild(_ context.Context, fromBuildID, toBuildID uuid.UUID) error {
	for sid, r := range f.rows {
		if r.BuildID == fromBuildID {
			r.BuildID = toBuildID
			f.rows[sid] = r
		}
	}
	return nil
}

func (f *fakeReservations) DeleteByOperationID(_ context.Context, op uuid.UUID) error {
	for sid, r := range f.rows {
		if r.OperationID == op {
			delete(f.rows, sid)
		}
	}
	return nil
}

// A new persisted session is reserved with its build, and goes with it;
// another build may persist it while it is unclaimed.
func TestCreateBuildNewPersistedSession(t *testing.T) {
	r := newRig(t)
	r.reg.schemas["bob"].BuildSchema.PersistedSessions = true
	b := r.queue(t, func(in *BuildInput) { in.NewPersistedSession = true })
	if b.PersistedSessionID == nil {
		t.Fatal("no session reserved")
	}
	res, ok := r.reserved.rows[*b.PersistedSessionID]
	if !ok || res.BuildID != b.BuildID || res.OperationID != opID {
		t.Fatalf("reservation %+v %v", res, ok)
	}
	req, _, _ := r.svc.request(context.Background(), b, b.Deadline, nil)
	if req.SessionID != b.PersistedSessionID.String() {
		t.Fatalf("the factory's session id %q", req.SessionID)
	}

	// Build again, keeping it.
	again := r.queue(t, func(in *BuildInput) { in.PersistedSession = b.PersistedSessionID })
	if *again.PersistedSessionID != *b.PersistedSessionID {
		t.Fatal("the reserved session was not kept")
	}

	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) {
		in.NewPersistedSession, in.PersistedSession = true, b.PersistedSessionID
	}))
	if problemsOf(err)["persistedSession"] == "" {
		t.Fatalf("both kinds at once: %v", err)
	}

	// Deleting the original build while another build still references the
	// reserved session transfers the reservation instead of deleting it.
	if err := r.svc.DeleteBuild(context.Background(), b.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	res, ok = r.reserved.rows[*again.PersistedSessionID]
	if !ok || res.BuildID != again.BuildID {
		t.Fatalf("reservation after deleting first build = %+v (ok=%v), want reassigned to %s", res, ok, again.BuildID)
	}

	// Deleting the last build referencing the unclaimed reservation removes it.
	if err := r.svc.DeleteBuild(context.Background(), again.BuildID.String(), alice); err != nil {
		t.Fatal(err)
	}
	if len(r.reserved.rows) != 0 {
		t.Fatal("the reservation outlived its last build")
	}
}

// A connection's kind is one both the target and the channel support: the
// first of them in the factory's order when the build names none. Its
// settings and values follow that kind's fields, the channel's and the
// factory's.
func TestConnectionKinds(t *testing.T) {
	r := newRig(t)
	b := r.queue(t, nil)
	if k := b.Connections.Items[0].ConnectionKind(); k != protocol.KindReverseCall {
		t.Fatalf("kind %q", k)
	}
	// BOB lists WebSockets first, the channel carries both.
	inst := bobInstance("bob-1", 1)
	inst.Build.Channels[0].Kinds = append([]protocol.BuildKind{
		{Kind: protocol.KindReversePersistent, Fields: []protocol.FieldSpec{pathPrefix}},
	}, inst.Build.Channels[0].Kinds...)
	r.reg.setActive(inst)
	r.reg.mu.Lock()
	r.reg.schemas["bob"] = inst.Build
	r.reg.mu.Unlock()
	hs := httpSchema()
	hs.Kinds[protocol.KindReversePersistent] = protocol.ConnectionKind{Fields: []protocol.FieldSpec{
		{Key: "base_url", Type: protocol.FieldURL, Required: true},
		{Key: "ws_reconnect_backoff", Type: protocol.FieldDuration, Default: "1m"},
	}}
	r.chs.schemas["http"] = hs
	b = r.queue(t, nil)
	conn := b.Connections.Items[0]
	if conn.ConnectionKind() != protocol.KindReversePersistent || conn.Endpoint.Params["ws_reconnect_backoff"] != "1m" ||
		conn.Endpoint.Params["request_timeout"] != nil || conn.Values["method"] != nil || conn.Values["path_prefix"] != "/cdn/" {
		t.Fatalf("default kind: %+v", conn)
	}
	b = r.queue(t, func(in *BuildInput) { in.Connections[0].Kind = protocol.KindReverseCall })
	if conn := b.Connections.Items[0]; conn.ConnectionKind() != protocol.KindReverseCall || conn.Values["method"] != "POST" ||
		conn.Endpoint.Params["ws_reconnect_backoff"] != nil {
		t.Fatalf("picked kind: %+v", conn)
	}
	// Another kind's fields are not this one's.
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) {
		in.Connections[0].Values["method"] = "GET"
		in.Connections[0].Settings["request_timeout"] = "10s"
	}))
	if p := problemsOf(err); p["connections[0].values.method"] == "" || p["connections[0].settings.request_timeout"] == "" {
		t.Fatalf("reverse-call fields on a reverse-persistent connection: %v %v", err, p)
	}
	_, err = r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.Connections[0].Kind = protocol.KindBindCall }))
	if p := problemsOf(err); !strings.Contains(p["connections[0].kind"], "is not a kind") {
		t.Fatalf("a kind neither supports: %v %v", err, p)
	}
	// The channel carries reverse-call only again: WebSockets are not usable.
	r.chs.schemas["http"] = httpSchema()
	_, err = r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.Connections[0].Kind = protocol.KindReversePersistent }))
	if p := problemsOf(err); !strings.Contains(p["connections[0].kind"], "reverse-call") {
		t.Fatalf("a kind the channel lacks: %v %v", err, p)
	}
}

// fakeFactoryKeys makes a factory suite's keys, or none while down.
type fakeFactoryKeys struct {
	down  bool
	calls int
}

func (f *fakeFactoryKeys) BuildKeys(_ context.Context, module string, build uuid.UUID, timeout time.Duration) ([]byte, error) {
	f.calls++
	if f.down || module != "bob" || timeout != 2*time.Second {
		return nil, errors.New("no link")
	}
	return append([]byte("key of "), build[:4]...), nil
}

// A target's codec (docs: Codecs): the build keeps its envelope and the
// factory's declaration; a factory's suite gets its keys from the factory
// as the build is offered (queued until then), and the request carries
// both; an agentless kind refuses a codec it cannot speak.
func TestBuildCodec(t *testing.T) {
	r := newRig(t)
	sc := r.reg.schemas["bob"]
	sc.Crypto, sc.Codec = "bob.xor", &protocol.BuildCodec{Growth: 200, Timeout: "2s"}
	sc.Targets[1].Envelope = protocol.EnvelopeJSON
	sc.Targets[1].Crypto = protocol.CryptoAES256CBCHMACSHA256

	b := r.queue(t, nil)
	if b.Crypto != nil || b.Codec == nil || b.Codec.Growth != 200 || b.Envelope != "" {
		t.Fatalf("a build of the factory's suite: crypto %+v, codec %+v, envelope %q", b.Crypto, b.Codec, b.Envelope)
	}
	keys := &fakeFactoryKeys{down: true}
	r.svc.WithFactoryKeys(keys)
	r.svc.Tick(context.Background())
	if got := r.get(t, b.BuildID.String(), models.BuildStateQueued); got.Crypto != nil || keys.calls != 1 || len(r.rpc.recorded()) != 0 {
		t.Fatalf("offered without the factory's keys: %+v, %d calls", got, keys.calls)
	}
	// Asked again once its lease runs out, not before.
	keys.down = false
	r.clock = r.clock.Add(time.Minute)
	r.svc.Tick(context.Background())
	if keys.calls != 1 {
		t.Fatalf("asked again within the lease: %d calls", keys.calls)
	}
	r.clock = r.clock.Add(2 * time.Minute)
	r.svc.Tick(context.Background())
	got := r.get(t, b.BuildID.String(), models.BuildStateBuilding)
	var material []byte
	if got.Crypto == nil || got.Crypto.Suite != "bob.xor" || json.Unmarshal(got.Crypto.Material, &material) != nil ||
		!bytes.HasPrefix(material, []byte("key of ")) {
		t.Fatalf("the factory's keys: %+v", got.Crypto)
	}
	var req *protocol.BuildRequest
	for _, c := range r.rpc.recorded() {
		if q, ok := c.payload.(protocol.BuildRequest); ok && q.BuildID == b.BuildID.String() {
			req = &q
		}
	}
	if req == nil || req.Crypto == nil || req.Crypto.Suite != "bob.xor" || req.Envelope != "" {
		t.Fatalf("the request: %+v", req)
	}

	lite := r.queue(t, func(in *BuildInput) { in.Target = "dummy-lite" })
	if lite.Envelope != protocol.EnvelopeJSON || lite.Codec != nil || lite.Crypto == nil || lite.Crypto.Suite != protocol.CryptoAES256CBCHMACSHA256 {
		t.Fatalf("a JSON target with core's suite: %+v", lite)
	}

	// Its channel's kind agentless: the JSON target refused there.
	k := r.chs.schemas["http"].Kinds[protocol.KindReverseCall]
	k.Agentless = true
	r.chs.schemas["http"].Kinds[protocol.KindReverseCall] = k
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) { in.Target = "dummy-lite" }))
	var v *ValidationError
	if !errors.As(err, &v) || !strings.Contains(v.Problems["connections[0].kind"], "agentless") {
		t.Fatalf("JSON through an agentless kind: %v", err)
	}
}

// A field for some platforms (FieldSpec.Platforms) takes a value, and its
// default, only in a build for one of them.
func TestBuildPlatformFields(t *testing.T) {
	r := newRig(t)
	sc := &r.reg.schemas["bob"].BuildSchema
	sc.Targets = append(sc.Targets, protocol.BuildTarget{
		ID: "linux-elf", Format: "elf", Platforms: []string{"linux/amd64", "linux/arm"},
		Fields: []protocol.FieldSpec{{
			Key: "goarm", Type: protocol.FieldEnum, Default: "7", Platforms: []string{"linux/arm"},
			Options: []protocol.EnumOption{{Value: "7"}, {Value: "6"}, {Value: "5"}},
		}},
	})
	elf := func(platform string, values map[string]any) func(in *BuildInput) {
		return func(in *BuildInput) { in.Target, in.Platform, in.Values = "linux-elf", platform, values }
	}

	if b := r.queue(t, elf("linux/arm", nil)); b.Values["goarm"] != "7" {
		t.Fatalf("linux/arm without goarm: %v", b.Values)
	}
	if b := r.queue(t, elf("linux/arm", map[string]any{"goarm": "5"})); b.Values["goarm"] != "5" {
		t.Fatalf("linux/arm with goarm 5: %v", b.Values)
	}
	if b := r.queue(t, elf("linux/amd64", nil)); b.Values["goarm"] != nil {
		t.Fatalf("linux/amd64 has goarm: %v", b.Values)
	}
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(elf("linux/amd64", map[string]any{"goarm": "6"})))
	var v *ValidationError
	if !errors.As(err, &v) || v.Problems["values.goarm"] != "only for linux/arm" {
		t.Fatalf("goarm on linux/amd64: %v %v", err, problemsOf(err))
	}
}

// A command for some platforms (protocol.BuildCommand.Platforms) is on
// builds for those alone: refused on another, and a build that names none
// gets the defaults and required ones of its platform (docs: Minion Build,
// Commands for some platforms).
func TestCreateBuildCommandsForSomePlatforms(t *testing.T) {
	r := newRig(t)
	sc := &r.reg.schemas["bob"].BuildSchema
	sc.Targets[0].Platforms = []string{"linux/amd64", "windows/amd64"}
	for i := range sc.Commands {
		switch sc.Commands[i].ID {
		case "shell":
			sc.Commands[i].Platforms = []string{"windows/any"}
		case "ls":
			sc.Commands[i].Platforms = []string{"linux/any"}
		}
	}
	_, err := r.svc.CreateBuild(context.Background(), opID, r.input(func(in *BuildInput) {
		in.Platform, in.Commands = "linux/amd64", []string{"shell"}
	}))
	if p := problemsOf(err); p["commands[0]"] != `"shell" is only for windows/any` {
		t.Errorf("shell on linux: %v (%v)", p, err)
	}
	if b := r.queue(t, func(in *BuildInput) { in.Platform = "windows/amd64" }); !slices.Equal(b.Commands, []string{"sleep", "exit", "hello"}) {
		t.Errorf("windows' defaults: %v", b.Commands)
	}
	if b := r.queue(t, func(in *BuildInput) { in.Platform = "linux/amd64" }); !slices.Equal(b.Commands, []string{"sleep", "exit", "hello", "ls"}) {
		t.Errorf("linux's defaults: %v", b.Commands)
	}
	b := r.queue(t, func(in *BuildInput) { in.Platform, in.Commands = "windows/amd64", []string{"shell"} })
	if !slices.Equal(b.Commands, []string{"sleep", "exit", "shell"}) {
		t.Errorf("shell on windows: %v", b.Commands)
	}
}
