package mcp

import (
	"context"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type getUserFocusArgs struct{}

type userFocusResult struct {
	// Present is false when the operator has not published a location
	// recently — they closed the tab, or went to do something else.
	Present bool         `json:"present"`
	Focus   *focus.Focus `json:"focus,omitempty"`
	// Summary is the focused operation in numbers, when there is one this
	// key may read. Orienting used to be two calls — focus, then summary —
	// each a full round trip through the dispatcher; now it is one.
	Summary *operationCounts `json:"summary,omitempty"`
	Notes   []string         `json:"notes,omitempty"`
}

func registerFocusTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "get_user_focus",
		Description: "What the operator is looking at: operation, page, record. Other tools default to this operation.",
	}, readTool, handleGetUserFocus)
}

func handleGetUserFocus(ctx context.Context, s *Server, _ getUserFocusArgs) (toolResult, error) {
	auth := gqlctx.AuthFromContext(ctx)

	// Only ever the key owner's focus. An agent follows the person who
	// delegated to it, not whoever else happens to be online.
	current, ok := focus.Read(ctx, s.deps.Cache, auth.UserID)
	if !ok {
		return toolResult{
			Payload: userFocusResult{
				Present: false,
				Notes:   []string{"The operator is not currently active in the app. Pass operation_id explicitly."},
			},
			Summary: "checked operator focus (away)",
		}, nil
	}

	visible, opID, withheld := s.scopedFocus(ctx, current)
	result := userFocusResult{Present: true, Focus: &visible}
	switch {
	case withheld:
		result.Notes = append(result.Notes,
			"The operator's current operation is outside this key's scope; call list_operations.")
	case opID != nil:
		counts, notes := s.countOperation(ctx, *opID)
		result.Summary = &counts
		result.Notes = notes
	}

	return toolResult{
		Payload:     result,
		OperationID: opID,
		Summary:     "checked operator focus",
	}, nil
}

// scopedFocus is the operator's focus as far as this key may read it, with
// the operation it names when the key may read that.
//
// The beacon is the owner's location, and the owner reaches further than the
// key: operations outside its scope list, or ones it is capped out of. The
// focus names records there — a session, the minion task in its console, the
// folder open on a target, the search typed, the page in the route — so when
// it is in such an operation all of it is withheld but that the operator is
// present. Withheld, not reported as away: the agent should know they are
// busy elsewhere rather than wait for them. A wiki in another operation than
// the scoped one (Public, usually) is checked on its own, and only its part
// withheld when the key may not read it.
func (s *Server) scopedFocus(ctx context.Context, f focus.Focus) (visible focus.Focus, opID *uuid.UUID, withheld bool) {
	readable := func(raw string) (uuid.UUID, bool) {
		id, err := uuid.Parse(raw)
		if err != nil {
			return uuid.Nil, false
		}
		_, err = s.authorizeOperation(ctx, id, models.OperationRoleViewer)
		return id, err == nil
	}
	if f.OperationID != "" {
		id, ok := readable(f.OperationID)
		if !ok {
			return focus.Focus{UpdatedAt: f.UpdatedAt}, nil, true
		}
		opID = &id
	}
	if f.WikiOperationID != "" && f.WikiOperationID != f.OperationID {
		if _, ok := readable(f.WikiOperationID); !ok {
			// The route names the page too (/wiki/<id>).
			f.WikiOperationID, f.WikiDocumentID, f.Route = "", "", ""
		}
	}
	return f, opID, false
}
