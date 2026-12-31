package graphql

import (
	"context"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2/ast"
)

func factoryFieldCtx(ft *gqlctx.FactoryTaskInfo, parent, field string, args map[string]any) context.Context {
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID:      uuid.NewString(),
		FactoryTask: ft,
	})
	fc := &graphql.FieldContext{
		Object: parent,
		Args:   args,
		Field: graphql.CollectedField{
			Field: &ast.Field{
				Name: field,
				ObjectDefinition: &ast.Definition{
					Name: parent,
				},
			},
		},
	}
	return graphql.WithFieldContext(ctx, fc)
}

func TestCheckFactoryTaskField(t *testing.T) {
	sessID := uuid.New()
	buildID := uuid.New()
	ft := &gqlctx.FactoryTaskInfo{
		TaskID:      uuid.New(),
		OperationID: uuid.New(),
		SessionID:   sessID,
		BuildID:     buildID,
		Scopes:      []string{protocol.ScopeMachinesRead, protocol.ScopeSessionRead, protocol.ScopeBuildRead},
	}

	// Allowed query with matching scope.
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ft, "Query", "machines", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ft, "Query", "sessionMachine", map[string]any{"sessionId": sessID.String()})))
	err := checkFactoryTaskField(factoryFieldCtx(ft, "Query", "sessionMachine", map[string]any{"sessionId": uuid.New().String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "confined to the task's own session")
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Query", "machineSessions", map[string]any{"machineId": uuid.New().String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "may not access Query.machineSessions")

	// Unlisted query / mutation denied.
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Query", "users", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "may not access Query.users")

	err = checkFactoryTaskField(factoryFieldCtx(ft, "Mutation", "queueMinionTask", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "may not access Mutation.queueMinionTask")

	err = checkFactoryTaskField(factoryFieldCtx(ft, "Mutation", "deleteMachine", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "may not access Mutation.deleteMachine")

	// Listed mutation missing required scope.
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Mutation", "createMachine", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "lacks machines:write")

	err = checkFactoryTaskField(factoryFieldCtx(ft, "Mutation", "enrichSessionMachine", map[string]any{"sessionId": sessID.String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "lacks machines:write")

	ftMachinesWrite := &gqlctx.FactoryTaskInfo{
		TaskID:      uuid.New(),
		OperationID: uuid.New(),
		SessionID:   sessID,
		BuildID:     buildID,
		Scopes:      []string{protocol.ScopeMachinesRead, protocol.ScopeMachinesWrite},
	}
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftMachinesWrite, "Mutation", "enrichSessionMachine", map[string]any{"sessionId": sessID.String()})))
	err = checkFactoryTaskField(factoryFieldCtx(ftMachinesWrite, "Mutation", "enrichSessionMachine", map[string]any{"sessionId": uuid.New().String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "confined to the task's own session")

	// session:read and build:read confined to token's own IDs.
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ft, "Query", "minionSession", map[string]any{"id": sessID.String()})))
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Query", "minionSession", map[string]any{"id": uuid.New().String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "confined to the task's own session")

	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ft, "Query", "build", map[string]any{"id": buildID.String()})))
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Query", "build", map[string]any{"id": uuid.New().String()}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "confined to the session's own build")

	// Distribution scopes: denied without scope, allowed when granted.
	err = checkFactoryTaskField(factoryFieldCtx(ft, "Query", "distributionChannels", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "lacks distribution:read")

	err = checkFactoryTaskField(factoryFieldCtx(ft, "Mutation", "createDistributionStrategy", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "lacks distribution:write")

	ftDist := &gqlctx.FactoryTaskInfo{
		TaskID:      uuid.New(),
		OperationID: uuid.New(),
		SessionID:   sessID,
		BuildID:     buildID,
		Scopes:      []string{protocol.ScopeFilesRead, protocol.ScopeFilesWrite, protocol.ScopeDistributionRead, protocol.ScopeDistributionWrite},
	}
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Query", "distributionChannels", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Query", "distributionStrategies", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Mutation", "createDistributionStrategy", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Mutation", "deleteDistributionStrategy", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Mutation", "renameOperationFileGroup", nil)))
	require.NoError(t, checkFactoryTaskField(factoryFieldCtx(ftDist, "Mutation", "deleteOperationFileGroup", nil)))
	// Deleting operation files remains forbidden even with files:write.
	err = checkFactoryTaskField(factoryFieldCtx(ftDist, "Mutation", "deleteOperationFile", nil))
	require.Error(t, err)
	require.Contains(t, err.Error(), "may not access Mutation.deleteOperationFile")
}
