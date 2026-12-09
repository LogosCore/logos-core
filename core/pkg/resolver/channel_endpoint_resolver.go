package resolver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/channelendpoints"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Channel endpoints over GraphQL (channel_endpoints.graphql): an operation's
// ready-to-use minion connection settings. The logic is
// channelendpoints.Service; this resolver authorizes by operation role
// (viewer reads, operator writes) and maps the results. An agent key reaches
// it through MCP alone (GraphQL is closed to agent keys, router.go
// RequireHuman), with a key that allows writes.

// ChannelEndpointManager is the endpoint surface the resolver needs.
// Satisfied by *channelendpoints.Service.
type ChannelEndpointManager interface {
	Kinds(ctx context.Context) ([]channelendpoints.Kind, error)
	List(ctx context.Context, operationID uuid.UUID, filter repository.ChannelEndpointFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]channelendpoints.View, error)
	Count(ctx context.Context, operationID uuid.UUID, filter repository.ChannelEndpointFilter) (int64, error)
	FreeSlug(ctx context.Context, operationID uuid.UUID, text, tag string) (string, error)
	Get(ctx context.Context, id string) (channelendpoints.View, error)
	Create(ctx context.Context, operationID uuid.UUID, moduleName string, in channelendpoints.Input) (channelendpoints.View, error)
	Update(ctx context.Context, id string, expectedRevision int64, in channelendpoints.Input) (channelendpoints.View, error)
	Delete(ctx context.Context, id string) error
	Export(ctx context.Context, id string) (protocol.ChannelEndpointExport, error)
}

// IChannelEndpointResolver is the business logic behind
// channel_endpoints.graphql.
type IChannelEndpointResolver interface {
	ChannelKinds(ctx context.Context) ([]*model.ChannelKind, error)
	ChannelEndpoints(ctx context.Context, operationID string, search *string, moduleNames []string, kinds []string, first *int, after *string, last *int, before *string) (*model.ChannelEndpointConnection, error)
	FreeChannelEndpointSlug(ctx context.Context, operationID string, text string, tag *string) (string, error)
	ChannelEndpoint(ctx context.Context, id string) (*model.ChannelEndpoint, error)
	ChannelEndpointExport(ctx context.Context, id string) (any, error)
	CreateChannelEndpoint(ctx context.Context, operationID string, moduleName string, input model.ChannelEndpointInput) (*model.ChannelEndpoint, error)
	UpdateChannelEndpoint(ctx context.Context, id string, input model.ChannelEndpointInput, expectedRevision int) (*model.ChannelEndpoint, error)
	DeleteChannelEndpoint(ctx context.Context, id string) (bool, error)
}

type channelEndpointResolver struct {
	endpoints     ChannelEndpointManager
	operationRepo repository.IOperationRepository
}

func NewChannelEndpointResolver(endpoints ChannelEndpointManager, operationRepo repository.IOperationRepository) IChannelEndpointResolver {
	return &channelEndpointResolver{endpoints: endpoints, operationRepo: operationRepo}
}

// authorize enforces a minimum operation role. Writes pass write=true and
// take a key that allows writes (refuseAgentWithoutWrites).
func (r *channelEndpointResolver) authorize(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole, write bool) error {
	if write {
		if err := refuseAgentWithoutWrites(ctx); err != nil {
			return err
		}
	}
	op, err := gqlctx.LoadOperation(ctx, r.operationRepo, operationID)
	if err != nil {
		return fmt.Errorf("operation not found: %w", err)
	}
	return authorization.AuthorizeOperationRole(ctx, &op, minRole)
}

// authorizeEndpoint loads an endpoint and authorizes on its operation.
func (r *channelEndpointResolver) authorizeEndpoint(ctx context.Context, id string, minRole models.OperationRole, write bool) (channelendpoints.View, error) {
	v, err := r.endpoints.Get(ctx, id)
	if err != nil {
		return v, mapEndpointError(ctx, err)
	}
	return v, r.authorize(ctx, v.OperationID, minRole, write)
}

func (r *channelEndpointResolver) ChannelKinds(ctx context.Context) ([]*model.ChannelKind, error) {
	kinds, err := r.endpoints.Kinds(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*model.ChannelKind, len(kinds))
	for i, k := range kinds {
		out[i] = &model.ChannelKind{ModuleName: k.ModuleName, Schema: toConnectionModel(&k.Schema), Icon: k.Icon, IconLight: k.IconLight}
	}
	return out, nil
}

func (r *channelEndpointResolver) ChannelEndpoints(ctx context.Context, operationID string, search *string, moduleNames []string, kinds []string, first *int, after *string, last *int, before *string) (*model.ChannelEndpointConnection, error) {
	opID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorize(ctx, opID, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter := repository.ChannelEndpointFilter{ModuleNames: moduleNames, Kinds: kinds}
	if search != nil {
		filter.Search = strings.TrimSpace(*search)
	}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.endpoints.Count(ctx, opID, filter) })
	if err != nil {
		return nil, err
	}
	views, err := r.endpoints.List(ctx, opID, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, err
	}
	edges, pageInfo := pagination.BuildEdges(views, args,
		func(v *channelendpoints.View) string { return repository.ChannelEndpointCursor(&v.ChannelEndpoint) },
		func(v *channelendpoints.View, cursor string) *model.ChannelEndpointEdge {
			return &model.ChannelEndpointEdge{Node: toEndpointModel(*v), Cursor: cursor}
		})
	return &model.ChannelEndpointConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total)}, nil
}

func (r *channelEndpointResolver) FreeChannelEndpointSlug(ctx context.Context, operationID string, text string, tag *string) (string, error) {
	opID, err := uuid.Parse(operationID)
	if err != nil {
		return "", fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorize(ctx, opID, models.OperationRoleViewer, false); err != nil {
		return "", err
	}
	free, err := r.endpoints.FreeSlug(ctx, opID, text, deref(tag))
	if err != nil {
		return "", mapEndpointError(ctx, err)
	}
	return free, nil
}

func (r *channelEndpointResolver) ChannelEndpoint(ctx context.Context, id string) (*model.ChannelEndpoint, error) {
	v, err := r.endpoints.Get(ctx, id)
	if errors.Is(err, channelendpoints.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, v.OperationID, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	return toEndpointModel(v), nil
}

func (r *channelEndpointResolver) ChannelEndpointExport(ctx context.Context, id string) (any, error) {
	if _, err := r.authorizeEndpoint(ctx, id, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	doc, err := r.endpoints.Export(ctx, id)
	if err != nil {
		return nil, mapEndpointError(ctx, err)
	}
	return doc, nil
}

func (r *channelEndpointResolver) CreateChannelEndpoint(ctx context.Context, operationID string, moduleName string, input model.ChannelEndpointInput) (*model.ChannelEndpoint, error) {
	opID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorize(ctx, opID, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	in, err := endpointInput(ctx, input)
	if err != nil {
		return nil, err
	}
	v, err := r.endpoints.Create(ctx, opID, moduleName, in)
	if err != nil {
		return nil, mapEndpointError(ctx, err)
	}
	return toEndpointModel(v), nil
}

func (r *channelEndpointResolver) UpdateChannelEndpoint(ctx context.Context, id string, input model.ChannelEndpointInput, expectedRevision int) (*model.ChannelEndpoint, error) {
	if _, err := r.authorizeEndpoint(ctx, id, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	in, err := endpointInput(ctx, input)
	if err != nil {
		return nil, err
	}
	v, err := r.endpoints.Update(ctx, id, int64(expectedRevision), in)
	if err != nil {
		return nil, mapEndpointError(ctx, err)
	}
	return toEndpointModel(v), nil
}

func (r *channelEndpointResolver) DeleteChannelEndpoint(ctx context.Context, id string) (bool, error) {
	if _, err := r.authorizeEndpoint(ctx, id, models.OperationRoleOperator, true); err != nil {
		return false, err
	}
	if err := r.endpoints.Delete(ctx, id); err != nil {
		return false, mapEndpointError(ctx, err)
	}
	return true, nil
}

// endpointInput decodes the input; the caller is an operator (a person, or
// an agent key that allows writes).
func endpointInput(ctx context.Context, input model.ChannelEndpointInput) (channelendpoints.Input, error) {
	values, ok := input.Values.(map[string]any)
	if !ok {
		return channelendpoints.Input{}, moduleGQLError(ctx, errCodeBadUserInput, "values must be an object")
	}
	in := channelendpoints.Input{
		Name:   input.Name,
		Slug:   deref(input.Slug),
		Kind:   input.Kind,
		Values: values,
		Actor:  managementActor(gqlctx.AuthFromContext(ctx)),
	}
	if input.Description != nil {
		in.Description = strings.TrimSpace(*input.Description)
	}
	return in, nil
}

// mapEndpointError turns service errors into coded GraphQL errors. Field
// problems travel in extensions.problems as {key, message} pairs.
func mapEndpointError(ctx context.Context, err error) error {
	var conflict *channelendpoints.ConflictError
	var invalid *channelendpoints.ValidationError
	switch {
	case errors.As(err, &conflict):
		return moduleGQLError(ctx, errCodeConflict, conflict.Error())
	case errors.As(err, &invalid):
		ext := map[string]any{"code": errCodeBadUserInput}
		if len(invalid.Problems) > 0 {
			ext["problems"] = problemList(invalid.Problems)
		}
		return &gqlerror.Error{Message: invalid.Message, Path: graphql.GetPath(ctx), Extensions: ext}
	case errors.Is(err, channelendpoints.ErrNotFound):
		return moduleGQLError(ctx, errCodeNotFound, "channel endpoint not found")
	}
	return err
}

func problemList(problems map[string]string) []map[string]any {
	out := make([]map[string]any, 0, len(problems))
	for _, k := range protocol.SortedProblemKeys(problems) {
		item := map[string]any{"message": problems[k]}
		if k != "" {
			item["key"] = k
		}
		out = append(out, item)
	}
	return out
}

func toConnectionModel(s *protocol.ConnectionSchema) *model.ModuleConnectionSchema {
	if s == nil {
		return nil
	}
	out := &model.ModuleConnectionSchema{Version: s.Version, Kinds: []*model.ModuleConnectionKind{}}
	for _, kind := range s.SupportedKinds() {
		k := s.Kinds[kind]
		fields := make([]*model.ModuleField, len(k.Fields))
		for i, f := range k.Fields {
			fields[i] = toFieldModel(f)
			// Endpoint values are operation data shown in clear, so a secret
			// field's default is too.
			if f.Type == protocol.FieldSecret {
				fields[i].Default = f.Default
			}
		}
		out.Kinds = append(out.Kinds, &model.ModuleConnectionKind{Kind: kind, Fields: fields, Target: fieldModels(k.Target), Agentless: k.Agentless,
			Summary: append([]string{}, k.Summary...)})
	}
	return out
}

// fieldModels are specs as GraphQL fields; a secret's default shows, as
// target values are operation data shown in clear.
func fieldModels(specs []protocol.FieldSpec) []*model.ModuleField {
	out := make([]*model.ModuleField, len(specs))
	for i, f := range specs {
		out[i] = toFieldModel(f)
		if f.Type == protocol.FieldSecret {
			out[i].Default = f.Default
		}
	}
	return out
}

func toEndpointModel(v channelendpoints.View) *model.ChannelEndpoint {
	values := map[string]any{}
	for k, val := range v.Values {
		values[k] = val
	}
	problems := make([]*model.ChannelEndpointProblem, 0, len(v.Problems))
	for _, k := range protocol.SortedProblemKeys(v.Problems) {
		problems = append(problems, &model.ChannelEndpointProblem{Key: strPtr(k), Message: v.Problems[k]})
	}
	return &model.ChannelEndpoint{
		ID:            v.EndpointID.String(),
		OperationID:   v.OperationID.String(),
		Name:          v.Name,
		Slug:          v.Slug,
		Description:   strPtr(v.Description),
		ModuleName:    v.ModuleName,
		Kind:          v.Kind,
		SchemaVersion: v.SchemaVersion,
		SchemaChanged: v.SchemaChanged(),
		Values:        values,
		Problems:      problems,
		Revision:      int(v.Revision),
		CreatedBy:     toActorModel(v.CreatedBy),
		UpdatedBy:     toActorModel(v.UpdatedBy),
		CreatedAt:     v.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     v.UpdatedAt.Format(time.RFC3339),
	}
}
