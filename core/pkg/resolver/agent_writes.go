package resolver

import (
	"context"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
)

// refuseAgentWithoutWrites is the second line behind MCP's write gate for the
// records an agent keeps with a key that allows writes: builds, build files
// and channel endpoints.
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
