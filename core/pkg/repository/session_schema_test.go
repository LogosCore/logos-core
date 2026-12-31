package repository

import (
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/stretchr/testify/require"
)

func TestSessionSchemaInheritsPostprocessAndAPIScopes(t *testing.T) {
	built := &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			Commands: []protocol.BuildCommand{
				{ID: "ifaces", Op: 28, Result: protocol.ResultTable},
				{ID: "plain", Op: 29, Result: protocol.ResultTable},
			},
		},
	}
	latest := &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			Commands: []protocol.BuildCommand{
				{
					ID:          "ifaces",
					Op:          28,
					Result:      protocol.ResultTable,
					Postprocess: true,
					APIScopes:   []string{protocol.ScopeMachinesWrite},
				},
				{
					ID:        "plain",
					Op:        29,
					Result:    protocol.ResultTable,
					APIScopes: []string{protocol.ScopeMachinesWrite},
				},
			},
		},
	}

	got := sessionSchema(built, latest)
	ifaces, ok := got.Command("ifaces")
	require.True(t, ok)
	require.True(t, ifaces.Postprocess)
	require.Equal(t, []string{protocol.ScopeMachinesWrite}, ifaces.APIScopes)

	plain, ok := got.Command("plain")
	require.True(t, ok)
	require.False(t, plain.Postprocess)
	require.Empty(t, plain.APIScopes)
}
