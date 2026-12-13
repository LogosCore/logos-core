package resolver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// stoppableTasks lets a held task be stopped, as the repository does.
type stoppableTasks struct{ *heldTasks }

func (s stoppableTasks) RequestCancel(ctx context.Context, id uuid.UUID, at time.Time) (*models.MinionTask, error) {
	return s.RequestCancelWhy(ctx, id, at, "")
}

func (s stoppableTasks) RequestCancelWhy(_ context.Context, id uuid.UUID, at time.Time, reason string) (*models.MinionTask, error) {
	t := s.byID[id]
	t.State, t.CancelRequestedAt, t.DoneAt, t.CancelReason = models.MinionTaskCancelled, &at, &at, reason
	c := *t
	return &c, nil
}

// An agent key stops only what it could have started: a command on its list,
// and a tunnel's or a delegate's only when it allows tunnels. It used to
// stop any task in the operation with commands allowed alone: an operator's
// desktop from a key that may not open tunnels, a shell from a key limited
// to screenshots. A stop goes at once, ask-first key or not: stopping is
// the safe direction.
func TestAgentStopsOnlyWhatItCouldStart(t *testing.T) {
	r, h, operator, add := approvalWorld(t)
	r.tasks = stoppableTasks{h}
	agentCtx := func(a gqlctx.AgentInfo) context.Context {
		a.AllowCommands = true
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: gqlctx.AuthFromContext(operator).UserID,
			Agent: &gqlctx.AgentInfo{AllowCommands: a.AllowCommands, Commands: a.Commands, AllowTunnels: a.AllowTunnels,
				ApproveCommands: a.ApproveCommands, MaxRole: models.OperationRoleOperator}})
	}
	shell := func() uuid.UUID { return add() }
	desktop := func() uuid.UUID {
		return add(func(t *models.MinionTask) { t.Command, t.Action = "rdp", protocol.ActionTunnel })
	}
	delegate := func() uuid.UUID {
		return add(func(t *models.MinionTask) { t.Command, t.Action = "delegate", protocol.ActionDelegate })
	}

	refused := []struct {
		name string
		key  gqlctx.AgentInfo
		task uuid.UUID
		says string
	}{
		{"a command off the key's list", gqlctx.AgentInfo{Commands: []string{"screenshot"}}, shell(), "may not stop shell"},
		{"a tunnel, tunnels off", gqlctx.AgentInfo{}, desktop(), "may not open tunnels"},
		{"a delegate, tunnels off", gqlctx.AgentInfo{}, delegate(), "may not open tunnels"},
	}
	for _, c := range refused {
		if _, err := r.CancelMinionTask(agentCtx(c.key), c.task.String()); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want a refusal saying %q", c.name, err, c.says)
		}
		if h.byID[c.task].State == models.MinionTaskCancelled {
			t.Errorf("%s: stopped all the same", c.name)
		}
	}

	allowed := []struct {
		name string
		key  gqlctx.AgentInfo
		task uuid.UUID
	}{
		{"a command on the list", gqlctx.AgentInfo{Commands: []string{"shell"}}, shell()},
		{"a tunnel, tunnels on, asking first", gqlctx.AgentInfo{AllowTunnels: true, ApproveCommands: true}, desktop()},
		{"any command, no list", gqlctx.AgentInfo{}, shell()},
	}
	for _, c := range allowed {
		if m, err := r.CancelMinionTask(agentCtx(c.key), c.task.String()); err != nil || m.State != models.MinionTaskCancelled {
			t.Errorf("%s: %v %v, want it stopped at once", c.name, m, err)
		}
	}
}
