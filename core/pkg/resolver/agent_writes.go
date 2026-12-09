package resolver

import (
	"context"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
)

// refuseAgentWithoutWrites is the second line behind MCP's write gate for the
// records an agent keeps with a key that allows writes: builds, build files,
// channel endpoints, minion targets, operation files and the distribution
// strategies that hand them out.
//
// GraphQL is closed to agent keys altogether (router.go, RequireHuman), so
// one reaching a write here comes through an MCP tool, and the dispatcher has
// already asked the key's allowWrites. Asked again here, a tool registered as
// a read by mistake still changes nothing for a read-only key. Commands and
// tunnels keep their own gates (minionTaskResolver: mayCommand, tunnels),
// since a key's writes say nothing about them.
func refuseAgentWithoutWrites(ctx context.Context) error {
	if agent := gqlctx.AuthFromContext(ctx).Agent; agent != nil && !agent.AllowWrites {
		return moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	return nil
}

// refuseAgentWithoutCommands is the second line, for an agent key, behind
// the target changes that make core reach a target (minionTargetResolver:
// add, update, check and connect): a call acts toward a machine, which is
// what a key's commands allow, not its writes. A key that asks first is
// refused: a target's call has no console to wait in for an approval, as a
// minion's task has. Targets follow writes too (refuseAgentWithoutWrites).
func refuseAgentWithoutCommands(ctx context.Context) error {
	if agent := gqlctx.AuthFromContext(ctx).Agent; agent != nil && (!agent.AllowCommands || agent.ApproveCommands) {
		return moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	return nil
}
