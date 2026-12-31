package factorycommands

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
)

type stubOpsForTokens struct{ op *models.Operation }

func (s stubOpsForTokens) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if s.op != nil && s.op.OperationID == id {
		return *s.op, nil
	}
	return models.Operation{}, repository.ErrNotFound
}

func TestSlimCommandRequestAndTokenRefresh(t *testing.T) {
	g := newRig(t)
	userID := uuid.New()
	op := &models.Operation{
		OperationID: g.session.OperationID,
		Members:     []models.OperationMember{{UserID: userID, Role: models.OperationRoleOperator}},
	}
	tokSvc := factorytokens.New([]byte("0123456789abcdef0123456789abcdef"), stubOpsForTokens{op: op}, nil)
	g.s.WithTokens(tokSvc)

	fc := protocol.FactoryCommand{
		ID:        "whois",
		Label:     "Who holds the address",
		APIScopes: []string{protocol.ScopeMachinesWrite, protocol.ScopeSessionRead},
	}
	g.mods.mods = []models.Module{factoryModule("example-1", fc)}

	task := g.running("example-1")
	task.IssuedBy = userID
	g.tasks.put(task)

	// 1. Slim request omits Session/Build and includes unified header + token.
	req, err := g.s.request(context.Background(), task, g.session, g.build, fc.APIScopes)
	require.NoError(t, err)
	require.Empty(t, req.Session.SessionID)
	require.Empty(t, req.Build.BuildID)
	require.Equal(t, g.session.OperationID.String(), req.OperationID)
	require.Equal(t, g.session.SessionID.String(), req.SessionID)
	require.Equal(t, g.build.BuildID.String(), req.BuildID)
	require.Equal(t, g.build.Target, req.Target)
	require.Equal(t, g.build.Platform, req.Platform)
	require.Equal(t, g.session.Hello.OS, req.OS)
	require.Equal(t, g.session.Hello.Arch, req.Arch)
	require.Contains(t, req.APIToken, protocol.FactoryTaskTokenPrefix)
	require.Equal(t, []string{protocol.ScopeSessionRead, protocol.ScopeMachinesRead, protocol.ScopeMachinesWrite}, req.APIScopes)

	// 2. HandleOutput refreshes APIToken on heartbeat.
	payload, err := json.Marshal(protocol.FactoryCommandOutput{
		TaskID: task.TaskID.String(),
		Seq:    1,
		Out:    []byte("ok\n"),
	})
	require.NoError(t, err)
	rawReply, err := g.s.HandleOutput(context.Background(), messaging.Envelope{
		Source:  protocol.Source{Service: protocol.ServiceFactory, Instance: "example-1"},
		Payload: payload,
	})
	require.NoError(t, err)
	reply, ok := rawReply.(protocol.FactoryCommandOutputReply)
	require.True(t, ok)
	require.True(t, reply.Ack)
	require.Contains(t, reply.APIToken, protocol.FactoryTaskTokenPrefix)

	claims, err := tokSvc.Verify(reply.APIToken)
	require.NoError(t, err)
	require.Equal(t, task.TaskID.String(), claims.TaskID)
	require.Equal(t, req.APIScopes, claims.Scopes)
	require.True(t, claims.ExpiresAt.After(time.Now()))

	// 3. Session() and Build() return full records for active task.
	sessRec, err := g.s.Session(context.Background(), task.TaskID)
	require.NoError(t, err)
	require.Equal(t, g.session.SessionID.String(), sessRec.SessionID)
	require.Equal(t, g.session.Hello.OS, sessRec.Hello.OS)

	buildRec, err := g.s.Build(context.Background(), task.TaskID)
	require.NoError(t, err)
	require.Equal(t, g.build.BuildID.String(), buildRec.BuildID)
	require.False(t, buildRec.BuildDeleted)
}

func TestServiceBuildDeletedSnapshotFallback(t *testing.T) {
	g := newRig(t)
	// Remove build from fakeBuilds while session keeps its build snapshot fields.
	delete(g.s.builds.(fakeBuilds).b, g.build.BuildID)
	g.session.BuildCopied = true
	g.session.Target = "linux-elf"
	g.session.Platform = "linux/amd64"
	g.session.Commands = []string{"ls"}

	task := g.running("example-1")
	buildRec, err := g.s.Build(context.Background(), task.TaskID)
	require.NoError(t, err)
	require.True(t, buildRec.BuildDeleted)
	require.Equal(t, "linux-elf", buildRec.Target)
	require.Equal(t, "linux/amd64", buildRec.Platform)
	require.Equal(t, []string{"ls"}, buildRec.Commands)
}
