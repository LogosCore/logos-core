package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Channel endpoints (docs: contracts/minion-connection, Channel endpoints):
// an operation's ready-to-use minion connection settings. Any key reads them;
// one that allows writes keeps them. list_channel_kinds says what an
// endpoint's values are: the fields of its channel kind's connection kind.

type findEndpointsArgs struct {
	OperationID  string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search       string   `json:"search,omitempty" jsonschema:"Matches the name, slug, description, channel kind, connection kind and values."`
	ChannelKinds []string `json:"channel_kinds,omitempty" jsonschema:"Only these channel kinds (module names), e.g. http."`
	Kinds        []string `json:"kinds,omitempty" jsonschema:"Only these connection kinds, e.g. reverse-call."`
	Limit        int      `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor       string   `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page."`
}

type listChannelKindsArgs struct {
	ChannelKind string `json:"channel_kind,omitempty" jsonschema:"The channel kind (module name), e.g. http. Omitted: every kind, its connection kinds named."`
	Kind        string `json:"kind,omitempty" jsonschema:"With channel_kind: only this connection kind."`
}

type getEndpointArgs struct {
	EndpointID string `json:"endpoint_id" jsonschema:"Endpoint id (find_endpoints)."`
}

type createEndpointArgs struct {
	IdempotencyKey
	OperationID string         `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	ChannelKind string         `json:"channel_kind" jsonschema:"The channel kind (module name), e.g. http."`
	Kind        string         `json:"kind" jsonschema:"The connection kind, one the channel carries (list_channel_kinds), e.g. reverse-call."`
	Name        string         `json:"name" jsonschema:"What the team calls it, at most 120 characters."`
	Description string         `json:"description,omitempty" jsonschema:"What it is for."`
	Slug        string         `json:"slug,omitempty" jsonschema:"Its identifier, unique in the operation; omitted: made from the name."`
	Values      map[string]any `json:"values,omitempty" jsonschema:"Values by the connection kind's field key (list_channel_kinds). Keys left out take their defaults."`
}

type updateEndpointArgs struct {
	IdempotencyKey
	EndpointID       string         `json:"endpoint_id" jsonschema:"Endpoint id (find_endpoints)."`
	ExpectedRevision *int           `json:"expected_revision,omitempty" jsonschema:"The revision read (get_endpoint); a change in between is refused. Omitted: the current one."`
	Name             string         `json:"name,omitempty" jsonschema:"New name."`
	Description      *string        `json:"description,omitempty" jsonschema:"New description; \"\" clears it."`
	Kind             string         `json:"kind,omitempty" jsonschema:"New connection kind. Its fields are the ones values follow."`
	Slug             string         `json:"slug,omitempty" jsonschema:"New identifier."`
	Values           map[string]any `json:"values,omitempty" jsonschema:"REPLACES the values; send every key to keep. Keys left out take their defaults."`
}

func registerEndpointTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "find_endpoints",
		Description: "An operation's channel endpoints: ready-to-use connection settings a minion is built with. " +
			"Compact rows; get_endpoint has one in full.",
	}, readTool, handleFindEndpoints)

	register(s, &mcp.Tool{
		Name:        "get_endpoint",
		Description: "One channel endpoint in full: its values, whether it still fits its kind's schema, and the revision an update takes.",
	}, readTool, handleGetEndpoint)

	register(s, &mcp.Tool{
		Name: "list_channel_kinds",
		Description: "The channel kinds and the connection kinds each carries; with channel_kind, the fields an " +
			"endpoint's values follow.",
	}, readTool, handleListChannelKinds)

	register(s, &mcp.Tool{
		Name:        "create_endpoint",
		Description: "Save a channel endpoint for the operation, checked against its connection kind's fields.",
	}, writeTool, handleCreateEndpoint)

	register(s, &mcp.Tool{
		Name:        "update_endpoint",
		Description: "Change a channel endpoint. Send only what changes; values REPLACE, so send every key to keep.",
	}, writeTool, handleUpdateEndpoint)
}

// endpointView is an endpoint as its page lists it and its card shows it.
type endpointView struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Slug          string         `json:"slug"`
	Description   string         `json:"description,omitempty"`
	ChannelKind   string         `json:"channelKind"`
	Kind          string         `json:"kind"`
	SchemaVersion int            `json:"schemaVersion"`
	SchemaChanged bool           `json:"schemaChanged,omitempty"`
	Values        map[string]any `json:"values"`
	Problems      []string       `json:"problems,omitempty"`
	Revision      int            `json:"revision"`
	CreatedBy     string         `json:"createdBy"`
	UpdatedBy     string         `json:"updatedBy"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
}

func toEndpointView(e *model.ChannelEndpoint) endpointView {
	problems := make([]string, 0, len(e.Problems))
	for _, p := range e.Problems {
		if key := deref(p.Key); key != "" {
			problems = append(problems, key+": "+p.Message)
		} else {
			problems = append(problems, p.Message)
		}
	}
	return endpointView{
		ID: e.ID, Name: e.Name, Slug: e.Slug, Description: deref(e.Description), ChannelKind: e.ModuleName, Kind: e.Kind,
		SchemaVersion: e.SchemaVersion, SchemaChanged: e.SchemaChanged, Values: valuesOf(e.Values), Problems: problems,
		Revision: e.Revision, CreatedBy: actorName(e.CreatedBy), UpdatedBy: actorName(e.UpdatedBy),
		CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}

// loadEndpoint fetches an endpoint and applies the key's scope and role
// ceiling, as loadHost does: the resolver authorizes the owner against the
// endpoint's operation, but it knows nothing of the key's scope list.
func (s *Server) loadEndpoint(ctx context.Context, id string, minRole models.OperationRole) (*model.ChannelEndpoint, *uuid.UUID, error) {
	e, err := s.deps.Endpoints.ChannelEndpoint(ctx, id)
	if err != nil {
		return nil, nil, toolError("failed to read endpoint", err)
	}
	if e == nil {
		return nil, nil, refuseNotFound("endpoint not found: %s (find_endpoints lists them)", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, e.OperationID, minRole)
	if err != nil {
		return nil, nil, err
	}
	return e, opID, nil
}

// authorizeRecordOperation is the operation check for a record read by id: the
// operation is the one the record carries.
func (s *Server) authorizeRecordOperation(ctx context.Context, operationID string, minRole models.OperationRole) (*uuid.UUID, error) {
	opID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("the record's operation id %q is not a valid id", operationID)
	}
	if _, err := s.authorizeOperation(ctx, opID, minRole); err != nil {
		return nil, err
	}
	return &opID, nil
}

func handleFindEndpoints(ctx context.Context, s *Server, args findEndpointsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.Endpoints.ChannelEndpoints(ctx, opID.String(), optionalString(args.Search),
		listFilter(args.ChannelKinds), listFilter(args.Kinds), &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list endpoints", err)
	}
	// Edges, not Nodes: the resolver fills the edges alone (find_builds).
	items, cursors := make([]endpointView, 0, len(conn.Edges)), make([]string, 0, len(conn.Edges))
	for _, e := range conn.Edges {
		if e != nil && e.Node != nil {
			items, cursors = append(items, toEndpointView(e.Node)), append(cursors, e.Cursor)
		}
	}
	var notes []string
	if len(items) == 0 && conn.TotalCount == 0 {
		notes = append(notes, "no endpoint matches")
	}
	result, err := newPage(items, endCursor(conn.PageInfo), append(notes, totalNote(conn.TotalCount, len(items))...)...)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed endpoints (%d shown of %d)", len(items), conn.TotalCount),
	}, nil
}

func handleGetEndpoint(ctx context.Context, s *Server, args getEndpointArgs) (toolResult, error) {
	e, opID, err := s.loadEndpoint(ctx, args.EndpointID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     toEndpointView(e),
		OperationID: opID,
		Summary:     fmt.Sprintf("read endpoint %s", e.Name),
	}, nil
}

// channelKindView is a channel kind: its connection kinds, and with them (the
// detail form) the fields an endpoint's values follow.
type channelKindView struct {
	Channel string               `json:"channel"`
	Version int                  `json:"version,omitempty"`
	Kinds   []connectionKindView `json:"kinds"`
}

type connectionKindView struct {
	Kind         string      `json:"kind"`
	Agentless    bool        `json:"agentless,omitempty"`
	Summary      []string    `json:"summary,omitempty"`
	Fields       []fieldView `json:"fields,omitempty"`
	TargetFields []fieldView `json:"targetFields,omitempty"`
}

// Without channel_kind the kinds are listed, to choose from; with it, the
// fields of its connection kinds (of kind alone) are shown, to fill in.
func handleListChannelKinds(ctx context.Context, s *Server, args listChannelKindsArgs) (toolResult, error) {
	kinds, err := s.deps.Endpoints.ChannelKinds(ctx)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to read channel kinds: %w", err)
	}
	names := make([]string, 0, len(kinds))
	for _, k := range kinds {
		names = append(names, k.ModuleName)
	}

	want := strings.TrimSpace(args.ChannelKind)
	out := make([]channelKindView, 0, len(kinds))
	for _, k := range kinds {
		if want != "" && !strings.EqualFold(k.ModuleName, want) {
			continue
		}
		v := channelKindView{Channel: k.ModuleName}
		if k.Schema != nil {
			v.Version = k.Schema.Version
		}
		var have []string
		for _, kind := range connectionKinds(k) {
			have = append(have, kind.Kind)
			if only := strings.TrimSpace(args.Kind); want != "" && only != "" && !strings.EqualFold(kind.Kind, only) {
				continue
			}
			ck := connectionKindView{Kind: kind.Kind, Agentless: kind.Agentless, Summary: kind.Summary}
			if want != "" {
				ck.Fields, ck.TargetFields = fieldViews(kind.Fields), fieldViews(kind.Target)
			}
			v.Kinds = append(v.Kinds, ck)
		}
		if only := strings.TrimSpace(args.Kind); want != "" && only != "" && len(v.Kinds) == 0 {
			return toolResult{}, refuse("channel kind %s carries no connection kind %q; have: %s", k.ModuleName, only, strings.Join(have, ", "))
		}
		out = append(out, v)
	}

	if want != "" && len(out) == 0 {
		return toolResult{}, refuse("no channel kind %q declared a connection schema; have: %s", want, strings.Join(names, ", "))
	}
	notes := []string(nil)
	if want != "" {
		notes = append(notes, "create_endpoint and update_endpoint take values by these keys; null, \"\" and [] leave a field unset (its default applies).")
	} else if len(out) == 0 {
		notes = append(notes, "no channel kind declared a connection schema")
	}
	return toolResult{
		Payload: struct {
			ChannelKinds []channelKindView `json:"channelKinds"`
			Notes        []string          `json:"notes,omitempty"`
		}{out, notes},
		Summary: fmt.Sprintf("listed %d channel kinds", len(out)),
	}, nil
}

// connectionKinds are a channel kind's connection kinds, none when no
// instance of it declared a schema now.
func connectionKinds(k *model.ChannelKind) []*model.ModuleConnectionKind {
	if k.Schema == nil {
		return nil
	}
	return k.Schema.Kinds
}

// fieldView is a schema field as a caller fills it in: what to send, not how
// a form draws it. Shared by the endpoint and build schemas.
type fieldView struct {
	Key         string   `json:"key"`
	Label       string   `json:"label,omitempty"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Default     any      `json:"default,omitempty"`
	Options     []string `json:"options,omitempty"`
	Description string   `json:"description,omitempty"`
	Accept      []string `json:"accept,omitempty"`
	MaxSize     int64    `json:"maxSize,omitempty"`
	Min         any      `json:"min,omitempty"`
	Max         any      `json:"max,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	MaxLength   int      `json:"maxLength,omitempty"`
	Unit        string   `json:"unit,omitempty"`
}

func fieldViews(fields []*model.ModuleField) []fieldView {
	if len(fields) == 0 {
		return nil
	}
	out := make([]fieldView, 0, len(fields))
	for _, f := range fields {
		if f == nil {
			continue
		}
		v := fieldView{Key: f.Key, Label: f.Label, Type: f.Type, Required: f.Required, Default: f.Default,
			Description: deref(f.Description), Accept: f.Accept, Min: f.Min, Max: f.Max, Pattern: deref(f.Pattern),
			MaxLength: derefInt(f.MaxLength), Unit: deref(f.Unit)}
		if size, ok := f.MaxSize.(int64); ok {
			v.MaxSize = size
		} else if size, ok := f.MaxSize.(int); ok {
			v.MaxSize = int64(size)
		} else if size, ok := f.MaxSize.(float64); ok {
			v.MaxSize = int64(size)
		}
		for _, o := range f.Options {
			if o == nil {
				continue
			}
			// An option whose label says more than its value does.
			if label := deref(o.Label); label != "" && label != o.Value {
				v.Options = append(v.Options, o.Value+" ("+label+")")
			} else {
				v.Options = append(v.Options, o.Value)
			}
		}
		out = append(out, v)
	}
	return out
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func handleCreateEndpoint(ctx context.Context, s *Server, args createEndpointArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if args.ChannelKind == "" || args.Kind == "" || strings.TrimSpace(args.Name) == "" {
		return toolResult{}, refuse("channel_kind, kind and name are required; list_channel_kinds gives the first two")
	}
	e, err := s.deps.Endpoints.CreateChannelEndpoint(ctx, opID.String(), args.ChannelKind, model.ChannelEndpointInput{
		Name: args.Name, Slug: optionalString(args.Slug), Description: optionalString(args.Description), Kind: args.Kind,
		Values: valuesOf(args.Values),
	})
	if err != nil {
		return toolResult{}, toolError("failed to create endpoint", err)
	}
	return toolResult{
		Payload:     toEndpointView(e),
		OperationID: &opID,
		Summary:     fmt.Sprintf("created endpoint %s", e.Name),
	}, nil
}

// An update sends what changes. The resolver's update takes the whole
// endpoint (values replace), so what was left out is read from the record
// first: the revision it was read at is the one sent unless the caller names
// another.
func handleUpdateEndpoint(ctx context.Context, s *Server, args updateEndpointArgs) (toolResult, error) {
	e, opID, err := s.loadEndpoint(ctx, args.EndpointID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	input := model.ChannelEndpointInput{Name: e.Name, Description: e.Description, Kind: e.Kind, Values: valuesOf(e.Values)}
	changed := false
	if name := strings.TrimSpace(args.Name); name != "" {
		input.Name, changed = name, true
	}
	if args.Description != nil {
		input.Description, changed = args.Description, true
	}
	if args.Kind != "" {
		input.Kind, changed = args.Kind, true
	}
	if args.Slug != "" {
		input.Slug, changed = optionalString(args.Slug), true
	}
	if args.Values != nil {
		input.Values, changed = args.Values, true
	}
	if !changed {
		return toolResult{}, refuse("nothing to change: send name, description, kind, slug or values")
	}
	revision := e.Revision
	if args.ExpectedRevision != nil {
		revision = *args.ExpectedRevision
	}
	updated, err := s.deps.Endpoints.UpdateChannelEndpoint(ctx, args.EndpointID, input, revision)
	if err != nil {
		return toolResult{}, toolError("failed to update endpoint", err)
	}
	return toolResult{
		Payload:     toEndpointView(updated),
		OperationID: opID,
		Summary:     fmt.Sprintf("updated endpoint %s", updated.Name),
	}, nil
}
