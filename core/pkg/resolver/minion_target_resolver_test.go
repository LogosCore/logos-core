package resolver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/miniontargets"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// fakeTargets fakes the targets service: one target of a build, counting the
// changes it is asked for.
type fakeTargets struct {
	opID, targetID uuid.UUID
	calls          map[string]int
}

func (f *fakeTargets) changed(what string) *models.MinionTarget {
	f.calls[what]++
	return &models.MinionTarget{TargetID: f.targetID, OperationID: f.opID}
}

func (f *fakeTargets) Get(_ context.Context, id uuid.UUID) (*models.MinionTarget, error) {
	if id != f.targetID {
		return nil, miniontargets.ErrNotFound
	}
	return &models.MinionTarget{TargetID: f.targetID, OperationID: f.opID}, nil
}

func (f *fakeTargets) Add(context.Context, *models.Build, int, *uuid.UUID, miniontargets.Input) (*models.MinionTarget, error) {
	return f.changed("add"), nil
}
func (f *fakeTargets) Update(context.Context, uuid.UUID, miniontargets.Input) (*models.MinionTarget, error) {
	return f.changed("update"), nil
}
func (f *fakeTargets) Check(context.Context, uuid.UUID) (*models.MinionTarget, error) {
	return f.changed("check"), nil
}
func (f *fakeTargets) Connect(context.Context, uuid.UUID) (*models.MinionTarget, error) {
	return f.changed("connect"), nil
}
func (f *fakeTargets) Disconnect(context.Context, uuid.UUID) (*models.MinionTarget, error) {
	return f.changed("disconnect"), nil
}
func (f *fakeTargets) Remove(context.Context, uuid.UUID) error {
	f.changed("remove")
	return nil
}
func (f *fakeTargets) BindConnections(context.Context, *models.Build) ([]miniontargets.BindConnection, error) {
	return nil, nil
}
func (f *fakeTargets) OfSession(context.Context, uuid.UUID) (*models.MinionTarget, error) {
	return nil, nil
}
func (f *fakeTargets) List(context.Context, uuid.UUID, repository.MinionTargetFilter, *pagination.Cursor, int64, bool) ([]models.MinionTarget, error) {
	return nil, nil
}
func (f *fakeTargets) Count(context.Context, uuid.UUID, repository.MinionTargetFilter) (int64, error) {
	return 0, nil
}
func (f *fakeTargets) Problems(context.Context, *models.MinionTarget) (map[string]string, error) {
	return nil, nil
}

// targetBuilds fakes the builds repository: one succeeded build, the target's.
type targetBuilds struct {
	repository.IBuildRepository
	b *models.Build
}

func (f targetBuilds) FindByBuildID(_ context.Context, id uuid.UUID) (*models.Build, error) {
	if id != f.b.BuildID {
		return nil, repository.ErrNotFound
	}
	return f.b, nil
}

// Who may change a target: a viewer may not, an operator may. An agent key
// (through MCP) reads, and changes as its switches allow: writes for what
// only stops a target (disconnect, remove); commands without asking for what
// makes core call it (add, update, check, connect).
func TestMinionTargetRoles(t *testing.T) {
	caller, opID, targetID, buildID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	build := &models.Build{OperationID: opID, BuildID: buildID, State: models.BuildStateSucceeded}
	newResolver := func(role models.OperationRole) (IMinionTargetResolver, *fakeTargets) {
		f := &fakeTargets{opID: opID, targetID: targetID, calls: map[string]int{}}
		opRepo := &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			return memberOp(id, caller, role), nil
		}}
		return NewMinionTargetResolver(f, targetBuilds{b: build}, opRepo), f
	}
	agentCtx := func(a gqlctx.AgentInfo) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: caller.String(),
			Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleOperator, OperationScopes: []uuid.UUID{opID},
				AllowWrites: a.AllowWrites, AllowCommands: a.AllowCommands, ApproveCommands: a.ApproveCommands}})
	}
	// changes runs the six changes and says how many the service was asked for.
	changes := func(ctx context.Context) int {
		r, f := newResolver(models.OperationRoleOperator)
		input := model.MinionTargetInput{Values: map[string]any{}}
		id, bid := targetID.String(), buildID.String()
		_, _ = r.AddMinionTarget(ctx, bid, 1, input, nil)
		_, _ = r.UpdateMinionTarget(ctx, id, input)
		_, _ = r.CheckMinionTarget(ctx, id)
		_, _ = r.ConnectMinionTarget(ctx, id)
		_, _ = r.DisconnectMinionTarget(ctx, id)
		_, _ = r.RemoveMinionTarget(ctx, id)
		return len(f.calls)
	}

	if got := changes(newCallerCtx(caller)); got != 6 {
		t.Errorf("an operator changed %d of 6", got)
	}
	viewer, f := newResolver(models.OperationRoleViewer)
	if _, err := viewer.AddMinionTarget(newCallerCtx(caller), buildID.String(), 1, model.MinionTargetInput{Values: map[string]any{}}, nil); err == nil || len(f.calls) != 0 {
		t.Errorf("a viewer added a target: %v (%v)", err, f.calls)
	}
	// An agent key reads, whatever its switches.
	readonly := agentCtx(gqlctx.AgentInfo{})
	if _, err := viewer.MinionTargets(readonly, opID.String(), nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Errorf("agent list: %v", err)
	}
	if _, err := viewer.MinionTarget(readonly, targetID.String()); err != nil {
		t.Errorf("agent read: %v", err)
	}

	for _, c := range []struct {
		name string
		a    gqlctx.AgentInfo
		want int
	}{
		{"a read-only key", gqlctx.AgentInfo{}, 0},
		{"a key that allows commands alone", gqlctx.AgentInfo{AllowCommands: true}, 0},
		{"a key that allows writes", gqlctx.AgentInfo{AllowWrites: true}, 2},
		{"a key that allows writes and commands, asking first", gqlctx.AgentInfo{AllowWrites: true, AllowCommands: true, ApproveCommands: true}, 2},
		{"a key that allows writes and commands", gqlctx.AgentInfo{AllowWrites: true, AllowCommands: true}, 6},
	} {
		if got := changes(agentCtx(c.a)); got != c.want {
			t.Errorf("%s changed %d of 6, wanted %d", c.name, got, c.want)
		}
	}
}

// A key that allows writes alone stops a target, and is refused the changes
// that make core call it, one by one.
func TestMinionTargetWritesAloneStopOnly(t *testing.T) {
	caller, opID, targetID, buildID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	f := &fakeTargets{opID: opID, targetID: targetID, calls: map[string]int{}}
	r := NewMinionTargetResolver(f, targetBuilds{b: &models.Build{OperationID: opID, BuildID: buildID, State: models.BuildStateSucceeded}},
		&mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			return memberOp(id, caller, models.OperationRoleOperator), nil
		}})
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: caller.String(),
		Agent: &gqlctx.AgentInfo{MaxRole: models.OperationRoleOperator, AllowWrites: true}})
	input, id := model.MinionTargetInput{Values: map[string]any{}}, targetID.String()

	if _, err := r.DisconnectMinionTarget(ctx, id); err != nil {
		t.Errorf("disconnect: %v", err)
	}
	if _, err := r.RemoveMinionTarget(ctx, id); err != nil {
		t.Errorf("remove: %v", err)
	}
	for name, change := range map[string]func() error{
		"add":     func() error { _, err := r.AddMinionTarget(ctx, buildID.String(), 1, input, nil); return err },
		"update":  func() error { _, err := r.UpdateMinionTarget(ctx, id, input); return err },
		"check":   func() error { _, err := r.CheckMinionTarget(ctx, id); return err },
		"connect": func() error { _, err := r.ConnectMinionTarget(ctx, id); return err },
	} {
		if err := change(); err == nil || f.calls[name] != 0 {
			t.Errorf("%s: %v (the service was asked %d times)", name, err, f.calls[name])
		}
	}
}
