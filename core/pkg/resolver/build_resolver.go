package resolver

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Minion builds over GraphQL (builds.graphql): factory kinds, an operation's
// build files, builds and minions. The logic is builds.Service; this
// resolver authorizes by operation role (viewer reads, operator writes) and
// maps the results. An agent key reaches it through MCP alone (GraphQL is
// closed to agent keys, router.go RequireHuman), with a key that allows
// writes.

// BuildManager is the build surface the resolver needs. Satisfied by
// *builds.Service.
type BuildManager interface {
	Kinds(ctx context.Context) ([]builds.Kind, error)
	Files(ctx context.Context, op uuid.UUID) ([]models.BuildFile, error)
	File(ctx context.Context, id string) (*models.BuildFile, error)
	DeleteFile(ctx context.Context, id string) error
	Builds(ctx context.Context, op uuid.UUID, filter repository.BuildFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.Build, error)
	CountBuilds(ctx context.Context, op uuid.UUID, filter repository.BuildFilter) (int64, error)
	Build(ctx context.Context, id string) (*models.Build, error)
	Log(ctx context.Context, b *models.Build, after int64) (builds.LogPage, error)
	CreateBuild(ctx context.Context, op uuid.UUID, in builds.BuildInput) (*models.Build, error)
	CancelBuild(ctx context.Context, id string, actor models.ModuleActor) (*models.Build, error)
	DeleteArtifact(ctx context.Context, id string) (*models.Build, error)
	SetDescription(ctx context.Context, id, description string) (*models.Build, error)
	SetAllowNewSessions(ctx context.Context, id string, allow bool) (*models.Build, error)
	DeleteBuild(ctx context.Context, id string, actor models.ModuleActor) error
	DeleteBuilds(ctx context.Context, op uuid.UUID, ids []string, filter *repository.BuildFilter, actor models.ModuleActor) (int, error)
	Minions(ctx context.Context, op uuid.UUID) ([]models.Minion, error)
	Recipes(ctx context.Context, search string) ([]models.BuildRecipe, error)
	Recipe(ctx context.Context, id string) (*models.BuildRecipe, error)
	CreateRecipe(ctx context.Context, in builds.RecipeInput) (*models.BuildRecipe, error)
	UpdateRecipe(ctx context.Context, id string, in builds.RecipeInput) (*models.BuildRecipe, error)
	DeleteRecipe(ctx context.Context, id string) error
	RunRecipe(ctx context.Context, op uuid.UUID, in builds.RunRecipeInput) (*builds.RunRecipeResult, error)
}

// IBuildResolver is the business logic behind builds.graphql.
type IBuildResolver interface {
	ModuleBuild(ctx context.Context, obj *models.Module) (*model.BuildSchema, error)
	FactoryKinds(ctx context.Context) ([]*model.FactoryKind, error)
	BuildFiles(ctx context.Context, operationID string) ([]*model.BuildFile, error)
	// BuildFile reads one build file by its id. No GraphQL field asks for it
	// (an operation's list is BuildFiles); MCP's delete_build_file does, to
	// check the key's scope against the operation the file is in.
	BuildFile(ctx context.Context, id string) (*model.BuildFile, error)
	DeleteBuildFile(ctx context.Context, id string) (bool, error)
	Builds(ctx context.Context, operationID string, search *string, states []string, moduleNames []string, targets []string, platforms []string, kinds []string, formats []string, traits []string, first *int, after *string, last *int, before *string) (*model.BuildConnection, error)
	Build(ctx context.Context, id string) (*model.Build, error)
	BuildLog(ctx context.Context, id string, after *int) (*model.BuildLog, error)
	CreateBuild(ctx context.Context, operationID string, input model.BuildInput) (*model.Build, error)
	CancelBuild(ctx context.Context, id string) (*model.Build, error)
	DeleteBuild(ctx context.Context, id string) (bool, error)
	DeleteBuilds(ctx context.Context, operationID string, ids []string, matching *model.BuildMatchInput) (int, error)
	DeleteBuildArtifact(ctx context.Context, id string) (*model.Build, error)
	UpdateBuildDescription(ctx context.Context, id string, description string) (*model.Build, error)
	SetBuildAllowNewSessions(ctx context.Context, id string, allow bool) (*model.Build, error)
	Minions(ctx context.Context, operationID string) ([]*model.Minion, error)
	BuildRecipes(ctx context.Context, search *string) ([]*model.BuildRecipe, error)
	BuildRecipe(ctx context.Context, id string) (*model.BuildRecipe, error)
	CreateBuildRecipe(ctx context.Context, input model.BuildRecipeInput) (*model.BuildRecipe, error)
	UpdateBuildRecipe(ctx context.Context, id string, input model.BuildRecipeInput) (*model.BuildRecipe, error)
	DeleteBuildRecipe(ctx context.Context, id string) (bool, error)
	RunBuildRecipe(ctx context.Context, operationID string, input model.RunBuildRecipeInput) (*model.BuildRecipeRunResult, error)
}

type buildResolver struct {
	builds        BuildManager
	operationRepo repository.IOperationRepository
}

func NewBuildResolver(b BuildManager, operationRepo repository.IOperationRepository) IBuildResolver {
	return &buildResolver{builds: b, operationRepo: operationRepo}
}

// authorize enforces a minimum operation role. Writes pass write=true and
// take a key that allows writes (refuseAgentWithoutWrites): a second line, as
// RequireHuman keeps agents out of GraphQL altogether.
func (r *buildResolver) authorize(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole, write bool) error {
	if models.IsPublicOperation(operationID) {
		return apierr.Forbidden("builds are not permitted in the public operation")
	}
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

func (r *buildResolver) authorizeID(ctx context.Context, operationID string, minRole models.OperationRole, write bool) (uuid.UUID, error) {
	op, err := uuid.Parse(operationID)
	if err != nil {
		return op, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	return op, r.authorize(ctx, op, minRole, write)
}

func (r *buildResolver) ModuleBuild(_ context.Context, obj *models.Module) (*model.BuildSchema, error) {
	if !obj.Build.Current() {
		return nil, nil
	}
	return toBuildSchemaModel(&obj.Build.BuildSchema), nil
}

func (r *buildResolver) FactoryKinds(ctx context.Context) ([]*model.FactoryKind, error) {
	kinds, err := r.builds.Kinds(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*model.FactoryKind, len(kinds))
	for i, k := range kinds {
		insts := make([]*model.FactoryInstance, len(k.Instances))
		for j, inst := range k.Instances {
			insts[j] = &model.FactoryInstance{Instance: inst.Instance, Version: inst.Version, Dev: inst.Dev, Schema: toBuildSchemaModel(&inst.Schema),
				SchemaVersion: inst.SchemaVersion, Current: inst.Current, Commands: inst.Commands}
		}
		out[i] = &model.FactoryKind{ModuleName: k.ModuleName, Schema: toBuildSchemaModel(&k.Schema), Instances: insts, Icon: k.Icon, IconLight: k.IconLight}
	}
	return out, nil
}

// --- files ---

func (r *buildResolver) BuildFiles(ctx context.Context, operationID string) ([]*model.BuildFile, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	files, err := r.builds.Files(ctx, op)
	if err != nil {
		return nil, err
	}
	out := make([]*model.BuildFile, len(files))
	for i := range files {
		out[i] = toBuildFileModel(&files[i])
	}
	return out, nil
}

func (r *buildResolver) BuildFile(ctx context.Context, id string) (*model.BuildFile, error) {
	f, err := r.builds.File(ctx, id)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	return toBuildFileModel(f), nil
}

func (r *buildResolver) DeleteBuildFile(ctx context.Context, id string) (bool, error) {
	f, err := r.builds.File(ctx, id)
	if err != nil {
		return false, mapBuildError(ctx, err)
	}
	if err := r.authorize(ctx, f.OperationID, models.OperationRoleOperator, true); err != nil {
		return false, err
	}
	if err := r.builds.DeleteFile(ctx, id); err != nil {
		return false, mapBuildError(ctx, err)
	}
	return true, nil
}

// --- builds ---

func (r *buildResolver) Builds(ctx context.Context, operationID string, search *string, states []string, moduleNames []string, targets []string, platforms []string, kinds []string, formats []string, traits []string, first *int, after *string, last *int, before *string) (*model.BuildConnection, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter := repository.BuildFilter{
		Search: strings.TrimSpace(deref(search)), States: states, ModuleNames: moduleNames,
		Targets: targets, Platforms: platforms, Kinds: kinds, Formats: formats, Traits: traits,
	}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.builds.CountBuilds(ctx, op, filter) })
	if err != nil {
		return nil, fmt.Errorf("count builds: %w", err)
	}
	bs, err := r.builds.Builds(ctx, op, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list builds: %w", err)
	}
	wantBundledInto := buildConnectionSelectsField(ctx, "bundledInto")
	edges, pageInfo := pagination.BuildEdges(bs, args, repository.BuildCursor,
		func(b *models.Build, cursor string) *model.BuildEdge {
			return &model.BuildEdge{Node: r.buildModelWithLineage(ctx, b, wantBundledInto), Cursor: cursor}
		})
	return &model.BuildConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total)}, nil
}

func (r *buildResolver) Build(ctx context.Context, id string) (*model.Build, error) {
	b, err := r.builds.Build(ctx, id)
	if errors.Is(err, builds.ErrBuildNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, b.OperationID, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	return r.buildModel(ctx, b), nil
}

func (r *buildResolver) BuildLog(ctx context.Context, id string, after *int) (*model.BuildLog, error) {
	b, err := r.builds.Build(ctx, id)
	if errors.Is(err, builds.ErrBuildNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, b.OperationID, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	from := int64(0)
	if after != nil {
		from = int64(*after)
	}
	page, err := r.builds.Log(ctx, b, from)
	if err != nil {
		return nil, err
	}
	out := &model.BuildLog{Live: page.Live, Cursor: int(page.Cursor), More: page.More, Trimmed: int(page.Trimmed),
		Lines: make([]*model.BuildLogLine, len(page.Lines))}
	for i, l := range page.Lines {
		line := &model.BuildLogLine{Step: strPtr(l.Step), At: stageTime(l.At), Text: l.Text}
		if l.Missing != nil {
			n := int(*l.Missing)
			line.Missing = &n
		}
		out.Lines[i] = line
	}
	return out, nil
}

func (r *buildResolver) CreateBuild(ctx context.Context, operationID string, input model.BuildInput) (*model.Build, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleOperator, true)
	if err != nil {
		return nil, err
	}
	values, ok := input.Values.(map[string]any)
	if !ok {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "values must be an object")
	}
	conns, err := connectionInputs(ctx, input.Connections)
	if err != nil {
		return nil, err
	}
	inputs, err := parseBuildInputsJSON(ctx, input.Inputs)
	if err != nil {
		return nil, err
	}
	in := builds.BuildInput{
		Description: input.Description, ModuleName: input.ModuleName, Target: input.Target, Platform: deref(input.Platform),
		Values: values, Inputs: inputs, Commands: input.Commands, Connections: conns, Actor: managementActor(gqlctx.AuthFromContext(ctx)),
	}
	if input.Failover != nil {
		// Over the defaults: keys left out keep theirs.
		f := protocol.DefaultBuildFailover()
		if err := decodeStrict(input.Failover, &f); err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "failover: "+err.Error())
		}
		in.Failover = &f
	}
	in.MaxTasks = input.MaxTasks
	in.Compression = input.Compression
	in.UniqueErrorCodes = input.UniqueErrorCodes
	in.CommandLoader = input.CommandLoader
	in.NewPersistedSession = input.NewPersistedSession != nil && *input.NewPersistedSession
	if input.Instance != nil {
		in.Instance = *input.Instance
	}
	if input.PersistedSession != nil {
		sid, err := uuid.Parse(*input.PersistedSession)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
		}
		in.PersistedSession = &sid
	}
	b, err := r.builds.CreateBuild(ctx, op, in)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	return r.buildModel(ctx, b), nil
}

// changeBuild authorizes an operator on a build's operation and applies fn.
func (r *buildResolver) changeBuild(ctx context.Context, id string, fn func() (*models.Build, error)) (*model.Build, error) {
	b, err := r.builds.Build(ctx, id)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	if err := r.authorize(ctx, b.OperationID, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	if b, err = fn(); err != nil {
		return nil, mapBuildError(ctx, err)
	}
	return r.buildModel(ctx, b), nil
}

func (r *buildResolver) CancelBuild(ctx context.Context, id string) (*model.Build, error) {
	return r.changeBuild(ctx, id, func() (*models.Build, error) {
		return r.builds.CancelBuild(ctx, id, managementActor(gqlctx.AuthFromContext(ctx)))
	})
}

func (r *buildResolver) DeleteBuildArtifact(ctx context.Context, id string) (*model.Build, error) {
	return r.changeBuild(ctx, id, func() (*models.Build, error) { return r.builds.DeleteArtifact(ctx, id) })
}

func (r *buildResolver) UpdateBuildDescription(ctx context.Context, id string, description string) (*model.Build, error) {
	return r.changeBuild(ctx, id, func() (*models.Build, error) { return r.builds.SetDescription(ctx, id, description) })
}

func (r *buildResolver) SetBuildAllowNewSessions(ctx context.Context, id string, allow bool) (*model.Build, error) {
	return r.changeBuild(ctx, id, func() (*models.Build, error) { return r.builds.SetAllowNewSessions(ctx, id, allow) })
}

func (r *buildResolver) DeleteBuild(ctx context.Context, id string) (bool, error) {
	b, err := r.builds.Build(ctx, id)
	if err != nil {
		return false, mapBuildError(ctx, err)
	}
	if err := r.authorize(ctx, b.OperationID, models.OperationRoleOperator, true); err != nil {
		return false, err
	}
	if err := r.builds.DeleteBuild(ctx, id, managementActor(gqlctx.AuthFromContext(ctx))); err != nil {
		return false, mapBuildError(ctx, err)
	}
	return true, nil
}

func (r *buildResolver) DeleteBuilds(ctx context.Context, operationID string, ids []string, matching *model.BuildMatchInput) (int, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleOperator, true)
	if err != nil {
		return 0, err
	}
	if (ids == nil) == (matching == nil) {
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "give ids or matching, one of the two")
	}
	var filter *repository.BuildFilter
	if matching != nil {
		filter = &repository.BuildFilter{
			Search: strings.TrimSpace(deref(matching.Search)), States: matching.States, ModuleNames: matching.ModuleNames,
			Targets: matching.Targets, Platforms: matching.Platforms, Kinds: matching.Kinds, Formats: matching.Formats, Traits: matching.Traits,
		}
	}
	n, err := r.builds.DeleteBuilds(ctx, op, ids, filter, managementActor(gqlctx.AuthFromContext(ctx)))
	if err != nil {
		return n, mapBuildError(ctx, err)
	}
	return n, nil
}

func (r *buildResolver) Minions(ctx context.Context, operationID string) ([]*model.Minion, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	ms, err := r.builds.Minions(ctx, op)
	if err != nil {
		return nil, err
	}
	out := make([]*model.Minion, len(ms))
	for i, m := range ms {
		out[i] = &model.Minion{
			ID: m.BuildID.String(), OperationID: m.OperationID.String(), ModuleName: m.ModuleName,
			Target: m.Target, Platform: m.Platform, Commands: orEmpty(m.Commands),
			CreatedBy: toActorModel(m.CreatedBy), CreatedAt: m.CreatedAt.Format(time.RFC3339),
		}
	}
	return out, nil
}

// --- inputs and errors ---

func connectionInputs(ctx context.Context, in []*model.BuildConnectionInput) ([]builds.ConnectionInput, error) {
	out := make([]builds.ConnectionInput, len(in))
	for i, c := range in {
		out[i].ModuleName = c.ModuleName
		if c.Kind != nil {
			out[i].Kind = *c.Kind
		}
		if c.Name != nil {
			out[i].Name = *c.Name
		}
		if c.Description != nil {
			out[i].Description = *c.Description
		}
		var ok bool
		if out[i].Settings, ok = optionalObject(c.Settings); !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "connection settings must be an object")
		}
		if out[i].Values, ok = optionalObject(c.Values); !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "connection values must be an object")
		}
		if c.Failover != nil {
			var f protocol.ConnectionFailover
			if err := decodeStrict(c.Failover, &f); err != nil {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("connection %d failover: %v", i+1, err))
			}
			out[i].Failover = &f
		}
	}
	return out, nil
}

// decodeStrict reads a JSON input into out (its JSON keys), refusing keys
// out does not have.
func decodeStrict(v any, out any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

// optionalObject is a JSON input that may be null or an object.
func optionalObject(v any) (map[string]any, bool) {
	if v == nil {
		return nil, true
	}
	m, ok := v.(map[string]any)
	return m, ok
}

func parseBuildInputsJSON(ctx context.Context, v any) (map[string][]builds.InputItem, error) {
	if v == nil {
		return nil, nil
	}
	if typed, ok := v.(map[string][]builds.InputItem); ok {
		return typed, nil
	}
	if typed, ok := v.(map[string][]string); ok {
		out := make(map[string][]builds.InputItem, len(typed))
		for k, ids := range typed {
			for _, id := range ids {
				if s := strings.TrimSpace(id); s != "" {
					out[k] = append(out[k], builds.InputItem{BuildID: s})
				}
			}
		}
		return out, nil
	}
	raw, ok := v.(map[string]any)
	if !ok {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "inputs must be an object mapping input keys to build or file items")
	}
	out := make(map[string][]builds.InputItem, len(raw))
	for k, item := range raw {
		switch x := item.(type) {
		case nil:
			continue
		case string:
			if s := strings.TrimSpace(x); s != "" {
				out[k] = []builds.InputItem{{BuildID: s}}
			}
		case map[string]any:
			parsed, err := parseBuildInputItem(ctx, k, x)
			if err != nil {
				return nil, err
			}
			if parsed != nil {
				out[k] = []builds.InputItem{*parsed}
			}
		case []string:
			var list []builds.InputItem
			for _, s := range x {
				if t := strings.TrimSpace(s); t != "" {
					list = append(list, builds.InputItem{BuildID: t})
				}
			}
			if len(list) > 0 {
				out[k] = list
			}
		case []any:
			var list []builds.InputItem
			for _, elem := range x {
				switch e := elem.(type) {
				case nil:
					continue
				case string:
					if t := strings.TrimSpace(e); t != "" {
						list = append(list, builds.InputItem{BuildID: t})
					}
				case map[string]any:
					parsed, err := parseBuildInputItem(ctx, k, e)
					if err != nil {
						return nil, err
					}
					if parsed != nil {
						list = append(list, *parsed)
					}
				default:
					return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s items must be build ID strings or {build_id|file_id} objects", k))
				}
			}
			if len(list) > 0 {
				out[k] = list
			}
		default:
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s must be a build ID, input object, or list of them", k))
		}
	}
	return out, nil
}

func parseBuildInputItem(ctx context.Context, slotKey string, m map[string]any) (*builds.InputItem, error) {
	var item builds.InputItem
	for k, val := range m {
		switch k {
		case "build_id", "buildId":
			if val == nil {
				continue
			}
			s, ok := val.(string)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s.build_id must be a string", slotKey))
			}
			item.BuildID = strings.TrimSpace(s)
		case "file_id", "fileId":
			if val == nil {
				continue
			}
			s, ok := val.(string)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s.file_id must be a string", slotKey))
			}
			item.FileID = strings.TrimSpace(s)
		case "filename":
			if val == nil {
				continue
			}
			s, ok := val.(string)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s.filename must be a string", slotKey))
			}
			item.Filename = strings.TrimSpace(s)
		case "platform":
			if val == nil {
				continue
			}
			s, ok := val.(string)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s.platform must be a string", slotKey))
			}
			item.Platform = strings.TrimSpace(s)
		case "metadata":
			if val == nil {
				continue
			}
			meta, ok := val.(map[string]any)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s.metadata must be an object", slotKey))
			}
			item.Metadata = meta
		default:
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("inputs.%s: unknown key %q", slotKey, k))
		}
	}
	if item.BuildID == "" && item.FileID == "" {
		return nil, nil
	}
	return &item, nil
}

// mapBuildError turns service errors into coded GraphQL errors. Problems
// travel in extensions.problems as {key, message} pairs.
func mapBuildError(ctx context.Context, err error) error {
	var invalid *builds.ValidationError
	switch {
	case errors.As(err, &invalid):
		ext := map[string]any{"code": errCodeBadUserInput}
		if len(invalid.Problems) > 0 {
			ext["problems"] = problemList(invalid.Problems)
		}
		return &gqlerror.Error{Message: invalid.Message, Path: graphql.GetPath(ctx), Extensions: ext}
	case errors.Is(err, builds.ErrBuildNotFound), errors.Is(err, builds.ErrFileNotFound), errors.Is(err, builds.ErrRecipeNotFound):
		return moduleGQLError(ctx, errCodeNotFound, err.Error())
	}
	return err
}

// --- mapping ---

func toDynamicCommandsPolicyModel(d protocol.BuildDynamicCommands) *model.DynamicCommandsPolicy {
	return &model.DynamicCommandsPolicy{
		Add:           d.Add,
		Remove:        d.Remove,
		RemovePrepare: d.RemovePrepare,
	}
}

func toBuildHelloHookModel(h *protocol.BuildHelloHook) *model.BuildHelloHook {
	if h == nil || !h.IsEnabled() {
		return nil
	}
	timeout := h.Timeout
	if timeout == "" {
		timeout = protocol.DefaultHelloHookTimeout.String()
	}
	return &model.BuildHelloHook{
		Required:  h.Required,
		Rehello:   h.Rehello,
		Timeout:   timeout,
		APIScopes: orEmpty(h.APIScopes),
	}
}

func toBuildSchemaModel(s *protocol.BuildSchema) *model.BuildSchema {
	var schemaDyn protocol.BuildDynamicCommands
	if s.DynamicCommands != nil {
		schemaDyn = *s.DynamicCommands
	}
	out := &model.BuildSchema{Version: s.Version, Crypto: strPtr(s.Crypto), Fields: toBuildFieldModels(s.Fields),
		Metadata:          toBuildFieldModels(s.Metadata),
		PersistedSessions: s.PersistedSessions, Failover: s.Failover, MaxTasks: s.MaxTasks, Compression: orEmpty(s.Compression),
		ErrorCodesPerBuild: s.ErrorCodesPerBuild,
		DynamicCommands:    toDynamicCommandsPolicyModel(schemaDyn),
		HelloHook:          toBuildHelloHookModel(s.HelloHook)}
	for _, c := range s.Channels {
		ch := &model.BuildChannel{ModuleName: c.ModuleName, Num: positive(c.Num), Versions: c.Versions, Kinds: []*model.BuildChannelKind{}}
		for _, k := range c.Kinds {
			ch.Kinds = append(ch.Kinds, &model.BuildChannelKind{Kind: k.Kind, Fields: toBuildFieldModels(k.Fields)})
		}
		out.Channels = append(out.Channels, ch)
	}
	for _, t := range s.Targets {
		mt := &model.BuildTarget{
			ID: t.ID, Kind: t.EffectiveKind(), Label: orKey(t.Label, t.ID), Description: strPtr(t.Description), Format: t.Format,
			Platforms: t.Platforms, PlatformFrom: strPtr(t.PlatformFrom),
			Traits: orEmpty(t.Traits), OptionalTraits: orEmpty(t.OptionalTraits),
			Inputs: toBuildTargetInputModels(t.Inputs),
			Fields: toBuildFieldModels(t.Fields), Metadata: toBuildFieldModels(t.Metadata),
		}
		codec := s.TargetCodec(t)
		mt.Crypto, mt.Envelope = strPtr(codec.Suite), codec.Envelope
		mt.HasCommandLoader = s.TargetHasCommandLoader(t)
		mt.DynamicCommands = toDynamicCommandsPolicyModel(s.TargetDynamicCommands(t))
		mt.HelloHook = toBuildHelloHookModel(s.TargetHelloHook(t))
		for _, c := range s.TargetChannels(t) {
			mt.Channels = append(mt.Channels, &model.BuildChannelVersions{ModuleName: c.ModuleName, Versions: c.Versions,
				Kinds: s.TargetKinds(t, c.ModuleName)})
		}
		out.Targets = append(out.Targets, mt)
	}
	out.Commands = make([]*model.BuildCommand, len(s.Commands))
	for i, c := range s.Commands {
		out.Commands[i] = toBuildCommandModel(*s, c)
	}
	out.FactoryCommands = make([]*model.BuildCommand, len(s.FactoryCommands))
	for i, fc := range s.FactoryCommands {
		out.FactoryCommands[i] = toFactoryCommandModel(*s, fc)
	}
	out.ErrorCodes = make([]*model.BuildErrorCode, len(s.ErrorCodes))
	for i, e := range s.ErrorCodes {
		out.ErrorCodes[i] = &model.BuildErrorCode{Code: e.Code, Label: e.Label, Description: strPtr(e.Description), Fixed: e.Fixed}
	}
	return out
}

// toBuildCommandModel is one of a schema's commands, with the targets
// whose builds can have it.
func toBuildCommandModel(s protocol.BuildSchema, c protocol.BuildCommand) *model.BuildCommand {
	mc := &model.BuildCommand{
		ID: c.ID, Op: c.Op, Label: orKey(c.Label, c.ID), Description: strPtr(c.Description),
		Targets: []string{}, Platforms: append([]string{}, c.Platforms...), Default: c.Default, Required: c.Required, Legacy: c.Legacy,
		Params: toBuildFieldModels(c.Params),
		Result: strPtr(c.Result), Action: strPtr(c.Action), Kinds: append([]string{}, c.Kinds...),
		Serves: []*model.BuildServe{}, Composite: c.Composite, Uses: append([]string{}, c.Uses...),
		Preprocess: c.Preprocess, Postprocess: c.Postprocess, WireParams: toBuildFieldModels(c.WireParams),
		APIScopes: orEmpty(c.APIScopes), Schedulable: schedulable(c),
		Stoppable:            !models.IsCoreCommand(c.ID) || c.ID == protocol.CommandLoad || c.ID == protocol.CommandUnload,
		DynamicAddTargets:    []string{},
		DynamicRemoveTargets: []string{},
		RowActions:           toTableRowActionModels(c.RowActions),
	}
	for _, sv := range c.Serves {
		mc.Serves = append(mc.Serves, &model.BuildServe{ModuleName: sv.ModuleName, Versions: append([]int{}, sv.Versions...),
			Kinds: append([]string{}, sv.Kinds...)})
	}
	for _, t := range s.Targets {
		if !t.IsBundle() && c.For(t.ID) {
			mc.Targets = append(mc.Targets, t.ID)
			if !c.Legacy {
				if c.Composite && !c.HasOp() {
					canAddAll := len(c.Uses) > 0
					for _, u := range c.Uses {
						uc, ok := s.Command(u)
						if !ok || (!uc.Required && !s.CommandDynamicCommands(t, uc).Add) {
							canAddAll = false
							break
						}
					}
					if canAddAll {
						mc.DynamicAddTargets = append(mc.DynamicAddTargets, t.ID)
					}
				} else if c.HasOp() {
					eff := s.CommandDynamicCommands(t, c)
					if eff.Add {
						mc.DynamicAddTargets = append(mc.DynamicAddTargets, t.ID)
					}
					if eff.Remove && !c.Required {
						mc.DynamicRemoveTargets = append(mc.DynamicRemoveTargets, t.ID)
					}
				}
			}
		}
	}
	return mc
}

func toTableRowActionModels(actions []protocol.TableRowAction) []*model.TableRowAction {
	out := make([]*model.TableRowAction, len(actions))
	for i, a := range actions {
		params := make([]*model.TableRowParam, len(a.Params))
		for j, p := range a.Params {
			params[j] = &model.TableRowParam{
				Param:   p.Param,
				Columns: orEmpty(p.ColumnKeys()),
			}
		}
		out[i] = &model.TableRowAction{
			ID:      a.ID,
			Label:   a.Label,
			Command: a.Command,
			Mode:    a.EffectiveMode(),
			Params:  params,
		}
	}
	return out
}

func toBuildTargetInputModels(inputs []protocol.BuildInput) []*model.BuildTargetInput {
	out := make([]*model.BuildTargetInput, len(inputs))
	for i, in := range inputs {
		var accepts *model.BuildArtifactAccepts
		if in.Accepts != nil {
			accepts = &model.BuildArtifactAccepts{
				Formats:       orEmpty(in.Accepts.Formats),
				Platforms:     orEmpty(in.Accepts.Platforms),
				Traits:        orEmpty(in.Accepts.Traits),
				ExcludeTraits: orEmpty(in.Accepts.ExcludeTraits),
				Metadata:      orEmpty(in.Accepts.Metadata),
			}
		}
		out[i] = &model.BuildTargetInput{
			Key:                  in.Key,
			Label:                orKey(in.Label, in.Key),
			Description:          strPtr(in.Description),
			Required:             in.Required,
			Multiple:             in.Multiple,
			MaxItems:             in.EffectiveMaxItems(),
			Accepts:              accepts,
			AllowFiles:           in.AllowFiles,
			RequireBuildFilename: in.RequireBuildFilename,
			AcceptFiles:          orEmpty(in.AcceptFiles),
			MaxFileSize:          int(in.MaxFileSize),
			FileMetadata:         toBuildFieldModels(in.FileMetadata),
		}
	}
	return out
}

// toBuildFieldModels maps build fields. Build values are operation data
// shown in clear, so a secret field's default is too.
func toBuildFieldModels(fields []protocol.FieldSpec) []*model.ModuleField {
	out := make([]*model.ModuleField, len(fields))
	for i, f := range fields {
		out[i] = toFieldModel(f)
		if f.Type == protocol.FieldSecret {
			out[i].Default = f.Default
		}
	}
	return out
}

func toBuildFileModel(f *models.BuildFile) *model.BuildFile {
	return &model.BuildFile{
		ID: f.FileID.String(), OperationID: f.OperationID.String(), Name: f.Name, Size: int(f.Size),
		Sha256: f.SHA256, MediaType: strPtr(f.MediaType), UploadedBy: toActorModel(f.UploadedBy),
		CreatedAt: f.CreatedAt.Format(time.RFC3339),
	}
}

func toBuildModel(b *models.Build) *model.Build {
	out := &model.Build{
		ID: b.BuildID.String(), OperationID: b.OperationID.String(), Description: b.Description, ModuleName: b.ModuleName, Target: b.Target,
		Kind: b.EffectiveKind(), Platform: b.Platform, SchemaVersion: b.SchemaVersion, Values: copyMap(b.Values),
		Inputs: []*model.BuildInputRef{}, BundledInto: []*model.BuildSummary{},
		Connections: b.Connections.Items, State: b.State, AllowNewSessions: b.AllowNewSessions(),
		PinnedInstance: strPtr(b.PinnedInstance), Instance: strPtr(b.Instance), FactoryVersion: strPtr(b.FactoryVersion), Request: strPtr(b.Request),
		Commands: orEmpty(b.Commands), Stages: []*model.BuildStage{}, Warnings: orEmpty(b.Warnings),
		Log: strPtr(b.Log), CreatedBy: toActorModel(b.CreatedBy),
		CreatedAt: b.CreatedAt.Format(time.RFC3339), StartedAt: timePtr(b.StartedAt), FinishedAt: timePtr(b.FinishedAt),
		Deadline: b.Deadline.Format(time.RFC3339),
	}
	for _, in := range b.Inputs {
		var buildID, fileID *string
		if in.IsFile() {
			if in.FileID != nil {
				s := in.FileID.String()
				fileID = &s
			}
		} else if in.BuildID != uuid.Nil {
			s := in.BuildID.String()
			buildID = &s
		}
		out.Inputs = append(out.Inputs, &model.BuildInputRef{
			Key:            in.Key,
			Source:         in.EffectiveSource(),
			BuildID:        buildID,
			FileID:         fileID,
			Description:    in.Description,
			ModuleName:     in.ModuleName,
			Target:         in.Target,
			Filename:       in.Filename,
			Size:           int(in.Size),
			Sha256:         in.SHA256,
			MediaType:      strPtr(in.MediaType),
			Format:         in.Format,
			Platform:       in.Platform,
			Traits:         orEmpty(in.Traits),
			Metadata:       copyMap(in.Metadata),
			MetadataFields: []*model.ModuleField{},
		})
	}
	if b.Crypto != nil {
		out.Crypto = b.Crypto
	}
	if b.PersistedSessionID != nil {
		sid := b.PersistedSessionID.String()
		out.PersistedSession = &sid
	}
	if out.Connections == nil {
		out.Connections = []protocol.BuildConnection{}
	}
	if b.IsBundle() {
		out.Failover = map[string]any{}
		out.Envelope = ""
	} else {
		out.Failover = b.FailoverPolicy()
		out.Envelope = cmp.Or(b.Envelope, protocol.EnvelopeCBOR)
	}
	out.MaxTasks = b.MaxTasks
	out.Compression = strPtr(b.Compression)
	out.ErrorCodes = make([]*model.BuildExitCode, len(b.ErrorCodes))
	for i, e := range b.ErrorCodes {
		out.ErrorCodes[i] = &model.BuildExitCode{ExitCode: e.ExitCode, Code: e.Code, Label: e.Label, Description: strPtr(e.Description), Fixed: e.Fixed}
	}
	out.UniqueErrorCodes = b.UniqueErrorCodes
	out.CommandLoader = b.CommandLoader
	if b.Codec != nil {
		out.Codec = b.Codec
	}
	out.ConnectionDescriptions = make([]string, len(b.Connections.Items))
	copy(out.ConnectionDescriptions, b.ConnectionDescriptions)
	for _, st := range builds.Pipeline(b) {
		out.Stages = append(out.Stages, &model.BuildStage{
			ID: st.ID, Label: st.Label, Core: st.Core, State: st.State, Message: strPtr(st.Message),
			StartedAt: stageTime(st.StartedAt), FinishedAt: stageTime(st.FinishedAt),
		})
	}
	if a := b.Artifact; a != nil && (b.State == models.BuildStateSucceeded || a.Deleted) {
		out.Artifact = &model.BuildArtifact{
			Filename:       a.Filename,
			Size:           int(a.Size),
			Sha256:         a.SHA256,
			MediaType:      strPtr(a.MediaType),
			Format:         a.Format,
			Platform:       cmp.Or(a.Platform, b.Platform),
			Traits:         orEmpty(a.Traits),
			Metadata:       copyMap(a.Metadata),
			MetadataFields: []*model.ModuleField{},
			Deleted:        a.Deleted,
		}
	}
	out.Sidecars = make([]*model.BuildSidecar, 0, len(b.Sidecars))
	if b.State == models.BuildStateSucceeded {
		for _, sc := range b.Sidecars {
			out.Sidecars = append(out.Sidecars, &model.BuildSidecar{
				Key:       sc.Key,
				Filename:  sc.Filename,
				Size:      int(sc.Size),
				Sha256:    sc.SHA256,
				MediaType: strPtr(sc.MediaType),
			})
		}
	}
	if b.Error != nil {
		out.Error = &model.BuildError{Code: b.Error.Code, Message: b.Error.Message}
	}
	if b.CancelledBy != nil {
		out.CancelledBy = toActorModel(*b.CancelledBy)
	}
	if b.RecipeSnapshot != nil {
		out.RecipeSnapshot = toBuildRecipeSnapshotModel(b.RecipeSnapshot)
	}
	return out
}

type buildSchemaLookup interface {
	BuildSchema(ctx context.Context, b *models.Build) (*models.ModuleBuildSchema, error)
}

type buildLineageLookup interface {
	BundledInto(ctx context.Context, op, buildID uuid.UUID) ([]models.Build, error)
	ExistingBuildIDs(ctx context.Context, op uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error)
}

func (r *buildResolver) buildModel(ctx context.Context, b *models.Build) *model.Build {
	return r.buildModelWithLineage(ctx, b, true)
}

func (r *buildResolver) buildModelWithLineage(ctx context.Context, b *models.Build, includeBundledInto bool) *model.Build {
	out := toBuildModel(b)
	if lineage, ok := r.builds.(buildLineageLookup); ok {
		if len(b.InputBuildIDs) > 0 {
			if existing, err := lineage.ExistingBuildIDs(ctx, b.OperationID, b.InputBuildIDs); err == nil {
				for _, ref := range out.Inputs {
					if ref.BuildID != nil {
						if uid, perr := uuid.Parse(*ref.BuildID); perr == nil && !existing[uid] {
							ref.BuildDeleted = true
						}
					}
				}
			}
		}
		if includeBundledInto {
			if downstream, err := lineage.BundledInto(ctx, b.OperationID, b.BuildID); err == nil {
				for i := range downstream {
					d := &downstream[i]
					var format, filename *string
					if d.Artifact != nil {
						format = strPtr(d.Artifact.Format)
						filename = strPtr(d.Artifact.Filename)
					}
					out.BundledInto = append(out.BundledInto, &model.BuildSummary{
						ID:          d.BuildID.String(),
						Description: d.Description,
						ModuleName:  d.ModuleName,
						Target:      d.Target,
						Kind:        d.EffectiveKind(),
						Platform:    d.Platform,
						State:       d.State,
						Format:      format,
						Filename:    filename,
						CreatedAt:   d.CreatedAt.Format(time.RFC3339),
					})
				}
			}
		}
	}
	hasFileInputs := false
	for _, ref := range out.Inputs {
		if ref.Source == protocol.BuildInputSourceFile {
			hasFileInputs = true
			break
		}
	}
	if out.Artifact == nil && !hasFileInputs {
		return out
	}
	lookup, ok := r.builds.(buildSchemaLookup)
	if !ok {
		return out
	}
	sc, err := lookup.BuildSchema(ctx, b)
	if err != nil || sc == nil {
		return out
	}
	if t, ok := sc.Target(b.Target); ok {
		if out.Artifact != nil {
			if out.Artifact.Format == "" {
				out.Artifact.Format = t.Format
			}
			out.Artifact.MetadataFields = toBuildFieldModels(sc.PlatformMetadata(t, b.Platform))
		}
		if hasFileInputs {
			for _, ref := range out.Inputs {
				if ref.Source != protocol.BuildInputSourceFile {
					continue
				}
				if slot, ok := t.Input(ref.Key); ok {
					ref.MetadataFields = toBuildFieldModels(slot.FileMetadata)
				} else if b.RecipeSnapshot != nil {
					ref.MetadataFields = resolveRecipeInputMetadataFields(ctx, lookup, b.RecipeSnapshot, ref.Key)
				}
			}
		}
	}
	return out
}

func resolveRecipeInputMetadataFields(ctx context.Context, lookup buildSchemaLookup, snap *models.BuildRecipeSnapshot, nodeID string) []*model.ModuleField {
	byID := make(map[string]models.BuildRecipeNode, len(snap.Nodes))
	for _, n := range snap.Nodes {
		byID[n.ID] = n
	}
	seenKeys := map[string]bool{}
	var fields []protocol.FieldSpec
	for _, e := range snap.Edges {
		if e.SourceNodeID != nodeID {
			continue
		}
		dst, ok := byID[e.TargetNodeID]
		if !ok || dst.ModuleName == "" {
			continue
		}
		dsc, err := lookup.BuildSchema(ctx, &models.Build{ModuleName: dst.ModuleName, SchemaVersion: dst.SchemaVersion})
		if err != nil || dsc == nil {
			continue
		}
		dt, ok := dsc.Target(dst.Target)
		if !ok {
			continue
		}
		if slot, ok := dt.Input(e.TargetSlot); ok {
			for _, fm := range slot.FileMetadata {
				if !seenKeys[fm.Key] {
					seenKeys[fm.Key] = true
					fields = append(fields, fm)
				}
			}
		}
	}
	return toBuildFieldModels(fields)
}

func buildConnectionSelectsField(ctx context.Context, name string) bool {
	opCtx := graphql.GetOperationContext(ctx)
	fc := graphql.GetFieldContext(ctx)
	if opCtx == nil || fc == nil {
		return false
	}
	for _, f := range graphql.CollectFields(opCtx, fc.Field.Selections, nil) {
		if f.Name == "nodes" {
			for _, nf := range graphql.CollectFields(opCtx, f.Selections, nil) {
				if nf.Name == name {
					return true
				}
			}
		}
		if f.Name == "edges" {
			for _, ef := range graphql.CollectFields(opCtx, f.Selections, nil) {
				if ef.Name == "node" {
					for _, nf := range graphql.CollectFields(opCtx, ef.Selections, nil) {
						if nf.Name == name {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// stageTime keeps a stage's time to the millisecond core stores: a step can
// take less than a second.
func stageTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339Nano)
	return &s
}

func timePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

// schedulable reports whether a task of c can be queued with a time (docs:
// Tasks and Results, Scheduled tasks): anything except core's own commands,
// which run at once.
func schedulable(c protocol.BuildCommand) bool {
	return !models.IsCoreCommand(c.ID)
}
