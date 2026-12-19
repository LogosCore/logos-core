package resolver

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

type dynTaskRepo struct {
	repository.IMinionTaskRepository
	mu   sync.Mutex
	byID map[uuid.UUID]*models.MinionTask
}

func (d *dynTaskRepo) Insert(_ context.Context, t *models.MinionTask) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := *t
	if t.CommandCtl != nil {
		ctl := *t.CommandCtl
		cp.CommandCtl = &ctl
	}
	if t.Processing != nil {
		p := *t.Processing
		cp.Processing = &p
	}
	d.byID[t.TaskID] = &cp
	return nil
}

func (d *dynTaskRepo) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	t, ok := d.byID[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (d *dynTaskRepo) OpenCommandCtls(_ context.Context, sid uuid.UUID) ([]models.MinionTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []models.MinionTask
	for _, t := range d.byID {
		if t.SessionID == sid && t.CommandCtl != nil && !t.Finished() {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (d *dynTaskRepo) OpenOfCommands(_ context.Context, sid uuid.UUID, commands []string) ([]models.MinionTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []models.MinionTask
	for _, t := range d.byID {
		if t.SessionID == sid && slices.Contains(commands, t.Command) && !t.Finished() {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (d *dynTaskRepo) RequestCancel(ctx context.Context, id uuid.UUID, at time.Time) (*models.MinionTask, error) {
	return d.RequestCancelWhy(ctx, id, at, "")
}

func (d *dynTaskRepo) RequestCancelWhy(_ context.Context, id uuid.UUID, at time.Time, reason string) (*models.MinionTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	t, ok := d.byID[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if t.State == models.MinionTaskQueued || t.State == models.MinionTaskPreprocessing || t.Held() {
		t.State = models.MinionTaskCancelled
		t.DoneAt = &at
	}
	t.CancelRequestedAt = &at
	t.CancelReason = reason
	cp := *t
	return &cp, nil
}

type fakeTaskProcessing struct {
	mu      sync.Mutex
	started []uuid.UUID
	stopped []uuid.UUID
	tasks   *dynTaskRepo
}

func (f *fakeTaskProcessing) Started(t *models.MinionTask) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = append(f.started, t.TaskID)
}

func (f *fakeTaskProcessing) Ended(_ context.Context, _ *models.MinionTask) {}

func (f *fakeTaskProcessing) StopTask(ctx context.Context, t *models.MinionTask) (*models.MinionTask, error) {
	f.mu.Lock()
	f.stopped = append(f.stopped, t.TaskID)
	f.mu.Unlock()
	return f.tasks.RequestCancelWhy(ctx, t.TaskID, time.Now().UTC(), "")
}

func TestDynamicLoadUnloadCatalogAndCancel(t *testing.T) {
	tr := true
	sc := protocol.BuildSchema{
		SchemaVersion:   protocol.BuildSchemaV3,
		Version:         1,
		DynamicCommands: &protocol.BuildDynamicCommands{Add: true, Remove: true, RemovePrepare: false},
		Targets:         []protocol.BuildTarget{{ID: "linux", Format: "elf", Platforms: []string{"linux/amd64"}}},
		Commands: []protocol.BuildCommand{
			{ID: "sleep", Op: 1, Label: "Sleep", Required: true},
			{ID: "ls", Op: 2, Label: "List"},
			{ID: "put", Op: 3, Label: "Upload"},
			{ID: "cleanup_agent", Op: 4, Label: "Cleanup", DynamicCommands: &protocol.DynamicCommandsOverride{RemovePrepare: &tr}},
			{ID: "deploy", Composite: true, Uses: []string{"ls", "put"}, Label: "Deploy bundle"},
		},
	}

	operator, opID, sid, bid := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()
	sess := &models.MinionSession{
		SessionID:      sid,
		OperationID:    opID,
		BuildID:        bid,
		ModuleName:     "bob",
		Target:         "linux",
		Platform:       "linux/amd64",
		CommandLoader:  true,
		BuildCopied:    true,
		Commands:       []string{"sleep", "ls", "cleanup_agent"},
		MinionOps:      []int{1, 2, 4},
		MinionCommands: []string{"sleep", "ls", "cleanup_agent"},
		CommandsAt:     &now,
		CreatedAt:      now,
		LastSeenAt:     &now,
	}
	build := &models.Build{
		BuildID:       bid,
		OperationID:   opID,
		ModuleName:    "bob",
		Target:        "linux",
		Platform:      "linux/amd64",
		CommandLoader: true,
		Commands:      []string{"sleep", "ls", "cleanup_agent"},
	}

	repo := &dynTaskRepo{byID: map[uuid.UUID]*models.MinionTask{}}
	proc := &fakeTaskProcessing{tasks: repo}
	r := &minionTaskResolver{
		tasks:      repo,
		sessions:   compositeSessions{s: sess},
		builds:     compositeBuilds{b: build},
		schemas:    compositeSchemas{sc: sc},
		processing: proc,
		operationRepo: anOperation{op: models.Operation{
			OperationID: opID,
			Members:     []models.OperationMember{{UserID: operator, Role: models.OperationRoleOperator}},
		}},
		bus: eventbus.NewEventBus(zap.NewNop()),
	}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String()})

	// 1. Session console commands include active commands + load + unload + help (not unloaded put or deploy).
	cmds, err := r.MinionSessionCommands(ctx, sid.String())
	if err != nil {
		t.Fatal(err)
	}
	var gotIDs []string
	for _, c := range cmds {
		gotIDs = append(gotIDs, c.ID)
	}
	for _, want := range []string{"sleep", "ls", "cleanup_agent", "load", "unload", "help"} {
		if !slices.Contains(gotIDs, want) {
			t.Fatalf("MinionSessionCommands = %v, missing %q", gotIDs, want)
		}
	}
	if slices.Contains(gotIDs, "put") || slices.Contains(gotIDs, "deploy") {
		t.Fatalf("MinionSessionCommands = %v, unexpectedly included unloaded command", gotIDs)
	}

	// 2. Loading composite "deploy" auto-includes its missing dependency "put" (op 3) and starts PREPROCESSING.
	loadTask, err := r.LoadMinionSessionCommands(ctx, sid.String(), []string{"deploy"})
	if err != nil {
		t.Fatal(err)
	}
	if loadTask.State != models.MinionTaskPreprocessing {
		t.Fatalf("load state = %s, want PREPROCESSING", loadTask.State)
	}
	storedLoad := repo.byID[uuid.MustParse(loadTask.ID)]
	if !slices.Equal(storedLoad.CommandCtl.Commands, []string{"put"}) || !slices.Equal(storedLoad.CommandCtl.Ops, []int{3}) {
		t.Fatalf("expanded load ctl = %+v, want commands=[put] ops=[3]", storedLoad.CommandCtl)
	}
	if len(proc.started) != 1 {
		t.Fatalf("processing.Started count = %d, want 1", len(proc.started))
	}

	// 3. CancelMinionTask cancels an open load task (unlike non-cancellable core commands like help).
	cancelled, err := r.CancelMinionTask(ctx, loadTask.ID)
	if err != nil || cancelled.State != models.MinionTaskCancelled {
		t.Fatalf("CancelMinionTask(load) = %+v, err=%v", cancelled, err)
	}

	// 4. Busy command (or a sub-command used by a running composite task) cannot be unloaded.
	busyID := uuid.New()
	repo.byID[busyID] = &models.MinionTask{
		TaskID:      busyID,
		SessionID:   sid,
		OperationID: opID,
		Command:     "deploy",
		State:       models.MinionTaskComposing,
	}
	if _, err := r.UnloadMinionSessionCommands(ctx, sid.String(), []string{"ls"}); err == nil || !strings.Contains(err.Error(), "unfinished task") {
		t.Fatalf("expected busy refusal when deploy (using ls) is running, got %v", err)
	}

	// Catalog reflects busy reason on "ls".
	cat, err := r.MinionSessionCommandCatalog(ctx, sid.String())
	if err != nil {
		t.Fatal(err)
	}
	var lsEntry *string
	for _, entry := range cat.Commands {
		if entry.ID == "ls" {
			lsEntry = entry.UnloadBlockedReason
		}
	}
	if lsEntry == nil || *lsEntry != "busy" {
		t.Fatalf("catalog ls unloadBlockedReason = %v, want busy", lsEntry)
	}
	delete(repo.byID, busyID)

	// 5. Unload without remove_prepare ("ls") queues directly as QUEUED (no factory prepare needed).
	unloadDirect, err := r.UnloadMinionSessionCommands(ctx, sid.String(), []string{"ls"})
	if err != nil {
		t.Fatal(err)
	}
	if unloadDirect.State != models.MinionTaskQueued {
		t.Fatalf("unload(ls) state = %s, want QUEUED", unloadDirect.State)
	}

	// 6. Unload with remove_prepare: true ("cleanup_agent") enters PREPROCESSING.
	unloadPrep, err := r.UnloadMinionSessionCommands(ctx, sid.String(), []string{"cleanup_agent"})
	if err != nil {
		t.Fatal(err)
	}
	if unloadPrep.State != models.MinionTaskPreprocessing {
		t.Fatalf("unload(cleanup_agent) state = %s, want PREPROCESSING", unloadPrep.State)
	}
}
