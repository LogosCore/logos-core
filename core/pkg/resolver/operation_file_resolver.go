package resolver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Operation files over GraphQL (operation_files.graphql): the files operators
// keep in an operation, in groups, the Files page. Their bytes go up and down
// over REST (controller.OperationFileController); the logic is
// operationfiles.Service. This resolver authorizes by operation role
// (viewers read, operators write) and maps the results. A group's
// distribution strategies (distribution_strategies.graphql) are here too:
// they go with their group, each holding some of its files and naming the
// channel instance that distributes them (Distributors: the registry).
//
// An agent key reaches a write here through an MCP tool alone (GraphQL is
// closed to agent keys, router.go RequireHuman), with the key's allowWrites
// as builds and channel endpoints take it (refuseAgentWithoutWrites).

// OperationFiles is the files surface the resolver needs. Satisfied by
// *operationfiles.Service.
type OperationFiles interface {
	MaxSize() int64
	Put(ctx context.Context, operationID uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error)
	Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	Group(ctx context.Context, groupID uuid.UUID) (*models.OperationFileGroup, error)
	GroupFilter(ctx context.Context, operationID uuid.UUID, search string) (repository.OperationFileGroupFilter, error)
	ListGroups(ctx context.Context, operationID uuid.UUID, f repository.OperationFileGroupFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFileGroup, error)
	CountGroups(ctx context.Context, operationID uuid.UUID, f repository.OperationFileGroupFilter) (int64, error)
	SoleFiles(ctx context.Context, groups []models.OperationFileGroup) (map[uuid.UUID]*models.OperationFile, error)
	List(ctx context.Context, groupID uuid.UUID, f repository.OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error)
	Count(ctx context.Context, groupID uuid.UUID, f repository.OperationFileFilter) (int64, error)
	Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error)
	RenameGroup(ctx context.Context, groupID uuid.UUID, name string) (*models.OperationFileGroup, error)
	SetGroupKeep(ctx context.Context, groupID uuid.UUID, keep bool) (*models.OperationFileGroup, error)
	IdleRetention() time.Duration
	Move(ctx context.Context, fileID, groupID uuid.UUID) (*models.OperationFile, error)
	Delete(ctx context.Context, fileID uuid.UUID) error
	DeleteGroup(ctx context.Context, groupID uuid.UUID) error
	Strategies(ctx context.Context, groupID uuid.UUID) ([]models.DistributionStrategy, error)
	StrategyFiles(ctx context.Context, list []models.DistributionStrategy) (map[uuid.UUID]*models.OperationFile, error)
	Strategy(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error)
	CreateStrategy(ctx context.Context, groupID uuid.UUID, by models.ModuleActor, in operationfiles.StrategyInput) (*models.DistributionStrategy, error)
	UpdateStrategy(ctx context.Context, strategyID uuid.UUID, p operationfiles.StrategyPatch) (*models.DistributionStrategy, error)
	AddStrategyFiles(ctx context.Context, strategyID uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error)
	RemoveStrategyFiles(ctx context.Context, strategyID uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error)
	DeleteStrategy(ctx context.Context, strategyID uuid.UUID) error
	ListRecords(ctx context.Context, groupID uuid.UUID, f repository.DistributionRecordFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.DistributionRecord, error)
	CountRecords(ctx context.Context, groupID uuid.UUID, f repository.DistributionRecordFilter) (int64, error)
	RecordFacets(ctx context.Context, groupID uuid.UUID) (repository.DistributionRecordFacets, error)
}

// IOperationFileResolver is the business logic behind operation_files.graphql.
type IOperationFileResolver interface {
	OperationFileGroups(ctx context.Context, operationID string, search *string, includeEphemeral *bool, first *int, after *string, last *int, before *string) (*model.OperationFileGroupConnection, error)
	OperationFileGroup(ctx context.Context, id string) (*model.OperationFileGroup, error)
	OperationFiles(ctx context.Context, groupID string, search *string, first *int, after *string, last *int, before *string) (*model.OperationFileConnection, error)
	SendBuildArtifactsToDistribution(ctx context.Context, operationID string, items []*model.SendBuildArtifactInput, groupID *string, groupName *string) ([]*model.OperationFile, error)
	RenameOperationFileGroup(ctx context.Context, id string, name string) (*model.OperationFileGroup, error)
	SetOperationFileGroupKeep(ctx context.Context, id string, keep bool) (*model.OperationFileGroup, error)
	DeleteOperationFileGroup(ctx context.Context, id string) (bool, error)
	RenameOperationFile(ctx context.Context, id string, name string) (*model.OperationFile, error)
	MoveOperationFile(ctx context.Context, id string, groupID string) (*model.OperationFile, error)
	DeleteOperationFile(ctx context.Context, id string) (bool, error)
	DistributionStrategies(ctx context.Context, groupID string) ([]*model.DistributionStrategy, error)
	CreateDistributionStrategy(ctx context.Context, groupID string, input model.DistributionStrategyInput) (*model.DistributionStrategy, error)
	UpdateDistributionStrategy(ctx context.Context, id string, input model.DistributionStrategyPatch) (*model.DistributionStrategy, error)
	AddDistributionStrategyFiles(ctx context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error)
	RemoveDistributionStrategyFiles(ctx context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error)
	DeleteDistributionStrategy(ctx context.Context, id string) (bool, error)
	DistributionChannels(ctx context.Context) ([]*model.DistributionChannel, error)
	DistributionRecords(ctx context.Context, groupID string, outcome *model.DistributionOutcome, fileIDs []string, channels []string, search *string, first *int, after *string, last *int, before *string) (*model.DistributionRecordConnection, error)
	DistributionRecordFacets(ctx context.Context, groupID string) (*model.DistributionRecordFacets, error)
}

// Distributors is the module registry, as strategies read it: the channel
// instances that distribute files (repository.IModuleRegistryRepository).
type Distributors interface {
	FindByInstance(ctx context.Context, instance string) (models.Module, error)
	Distributors(ctx context.Context, registeredOnly bool) ([]models.Module, error)
}

// BuildArtifacts is the builds surface needed to copy build artifacts into
// distribution groups. Satisfied by *builds.Service.
type BuildArtifacts interface {
	Build(ctx context.Context, id string) (*models.Build, error)
	OpenArtifact(ctx context.Context, id string) (io.ReadCloser, *models.Build, error)
}

type operationFileResolver struct {
	files         OperationFiles
	operationRepo repository.IOperationRepository
	distributors  Distributors
	builds        BuildArtifacts
}

// NewOperationFileResolver serves operation_files.graphql and
// distribution_strategies.graphql; distributors may be nil (no strategy then
// shows its channel).
func NewOperationFileResolver(files OperationFiles, operationRepo repository.IOperationRepository, distributors Distributors) IOperationFileResolver {
	return &operationFileResolver{files: files, operationRepo: operationRepo, distributors: distributors}
}

// WithOperationFileBuildArtifacts wires build artifact access so operators can
// copy build/bundle artifacts directly into distribution groups.
func WithOperationFileBuildArtifacts(r IOperationFileResolver, b BuildArtifacts) IOperationFileResolver {
	if ofr, ok := r.(*operationFileResolver); ok {
		ofr.builds = b
	}
	return r
}

// authorize enforces a minimum operation role; writes need an agent key's
// allowWrites.
func (r *operationFileResolver) authorize(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole, write bool) error {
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

// file is a file to change, its operator's: NOT_FOUND when it is gone.
func (r *operationFileResolver) file(ctx context.Context, id string) (*models.OperationFile, error) {
	fid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid file ID")
	}
	f, err := r.files.Get(ctx, fid)
	if errors.Is(err, operationfiles.ErrNotFound) {
		return nil, moduleGQLError(ctx, errCodeNotFound, "the file is gone")
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, f.OperationID, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	return f, nil
}

// group is a group, for minRole and up (a write: an agent key's
// allowWrites too); NOT_FOUND when it is gone.
func (r *operationFileResolver) group(ctx context.Context, id string, minRole models.OperationRole, write bool) (*models.OperationFileGroup, error) {
	gid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid group ID")
	}
	g, err := r.files.Group(ctx, gid)
	if errors.Is(err, operationfiles.ErrGroupGone) {
		return nil, moduleGQLError(ctx, errCodeNotFound, "the group is gone")
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, g.OperationID, minRole, write); err != nil {
		return nil, err
	}
	return g, nil
}

// writeErr maps the service's errors for a write.
func (r *operationFileResolver) writeErr(ctx context.Context, err error) error {
	var bad *operationfiles.NameError
	var refused *operationfiles.StrategyError
	switch {
	case errors.As(err, &bad):
		return moduleGQLError(ctx, errCodeBadUserInput, bad.Reason)
	case errors.As(err, &refused) && refused.Problems != nil:
		// The form shows each under its param.
		e := moduleGQLError(ctx, errCodeBadUserInput, refused.Reason).(*gqlerror.Error)
		e.Extensions["problems"] = refused.Problems
		return e
	case errors.As(err, &refused):
		return moduleGQLError(ctx, errCodeBadUserInput, refused.Reason)
	case errors.Is(err, operationfiles.ErrTooLarge):
		return moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	case errors.Is(err, operationfiles.ErrStrategyGone):
		return moduleGQLError(ctx, errCodeNotFound, "the distribution strategy is gone")
	case errors.Is(err, operationfiles.ErrNotFound):
		return moduleGQLError(ctx, errCodeNotFound, "the file is gone")
	case errors.Is(err, operationfiles.ErrGroupGone):
		return moduleGQLError(ctx, errCodeNotFound, "the group is gone")
	}
	return err
}

func (r *operationFileResolver) OperationFileGroups(ctx context.Context, operationID string, search *string, includeEphemeral *bool, first *int, after *string, last *int, before *string) (*model.OperationFileGroupConnection, error) {
	op, err := uuid.Parse(operationID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	if err := r.authorize(ctx, op, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter, err := r.files.GroupFilter(ctx, op, strings.TrimSpace(deref(search)))
	if err != nil {
		return nil, fmt.Errorf("search files: %w", err)
	}
	filter.IncludeEphemeral = includeEphemeral != nil && *includeEphemeral
	total, err := countIfSelected(ctx, func() (int64, error) { return r.files.CountGroups(ctx, op, filter) })
	if err != nil {
		return nil, fmt.Errorf("count groups: %w", err)
	}
	groups, err := r.files.ListGroups(ctx, op, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	sole, err := r.files.SoleFiles(ctx, groups)
	if err != nil {
		return nil, fmt.Errorf("the groups' files: %w", err)
	}
	edges, pageInfo := pagination.BuildEdges(groups, args, repository.OperationFileGroupCursor,
		func(g *models.OperationFileGroup, cursor string) *model.OperationFileGroupEdge {
			return &model.OperationFileGroupEdge{Node: r.toGroupModel(g, sole[g.GroupID]), Cursor: cursor}
		})
	return &model.OperationFileGroupConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total), MaxSize: int(r.files.MaxSize())}, nil
}

func (r *operationFileResolver) OperationFileGroup(ctx context.Context, id string) (*model.OperationFileGroup, error) {
	gid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid group ID")
	}
	g, err := r.files.Group(ctx, gid)
	if errors.Is(err, operationfiles.ErrGroupGone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, g.OperationID, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	sole, err := r.files.SoleFiles(ctx, []models.OperationFileGroup{*g})
	if err != nil {
		return nil, fmt.Errorf("the group's file: %w", err)
	}
	return r.toGroupModel(g, sole[g.GroupID]), nil
}

func (r *operationFileResolver) OperationFiles(ctx context.Context, groupID string, search *string, first *int, after *string, last *int, before *string) (*model.OperationFileConnection, error) {
	g, err := r.group(ctx, groupID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter := repository.OperationFileFilter{Search: strings.TrimSpace(deref(search))}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.files.Count(ctx, g.GroupID, filter) })
	if err != nil {
		return nil, fmt.Errorf("count files: %w", err)
	}
	files, err := r.files.List(ctx, g.GroupID, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	edges, pageInfo := pagination.BuildEdges(files, args, repository.OperationFileCursor,
		func(f *models.OperationFile, cursor string) *model.OperationFileEdge {
			return &model.OperationFileEdge{Node: toOperationFileModel(f), Cursor: cursor}
		})
	return &model.OperationFileConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total), MaxSize: int(r.files.MaxSize())}, nil
}

func (r *operationFileResolver) RenameOperationFileGroup(ctx context.Context, id string, name string) (*model.OperationFileGroup, error) {
	g, err := r.group(ctx, id, models.OperationRoleOperator, true)
	if err != nil {
		return nil, err
	}
	renamed, err := r.files.RenameGroup(ctx, g.GroupID, name)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	sole, err := r.files.SoleFiles(ctx, []models.OperationFileGroup{*renamed})
	if err != nil {
		return nil, fmt.Errorf("the group's file: %w", err)
	}
	return r.toGroupModel(renamed, sole[renamed.GroupID]), nil
}

func (r *operationFileResolver) SetOperationFileGroupKeep(ctx context.Context, id string, keep bool) (*model.OperationFileGroup, error) {
	g, err := r.group(ctx, id, models.OperationRoleOperator, true)
	if err != nil {
		return nil, err
	}
	updated, err := r.files.SetGroupKeep(ctx, g.GroupID, keep)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	sole, err := r.files.SoleFiles(ctx, []models.OperationFileGroup{*updated})
	if err != nil {
		return nil, fmt.Errorf("the group's file: %w", err)
	}
	return r.toGroupModel(updated, sole[updated.GroupID]), nil
}

func (r *operationFileResolver) DeleteOperationFileGroup(ctx context.Context, id string) (bool, error) {
	g, err := r.group(ctx, id, models.OperationRoleOperator, true)
	if err != nil {
		return false, err
	}
	if ft := gqlctx.AuthFromContext(ctx).FactoryTask; ft != nil {
		if !g.Ephemeral || g.OwnerTaskID == nil || *g.OwnerTaskID != ft.TaskID {
			return false, moduleGQLError(ctx, errCodeForbidden, "factory task token may only delete its own ephemeral group")
		}
	}
	if err := r.files.DeleteGroup(ctx, g.GroupID); err != nil {
		return false, r.writeErr(ctx, err)
	}
	return true, nil
}

func (r *operationFileResolver) RenameOperationFile(ctx context.Context, id string, name string) (*model.OperationFile, error) {
	f, err := r.file(ctx, id)
	if err != nil {
		return nil, err
	}
	renamed, err := r.files.Rename(ctx, f.FileID, name)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return toOperationFileModel(renamed), nil
}

func (r *operationFileResolver) MoveOperationFile(ctx context.Context, id string, groupID string) (*model.OperationFile, error) {
	f, err := r.file(ctx, id)
	if err != nil {
		return nil, err
	}
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid group ID")
	}
	moved, err := r.files.Move(ctx, f.FileID, gid)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return toOperationFileModel(moved), nil
}

func (r *operationFileResolver) DeleteOperationFile(ctx context.Context, id string) (bool, error) {
	f, err := r.file(ctx, id)
	if err != nil {
		return false, err
	}
	if err := r.files.Delete(ctx, f.FileID); err != nil {
		return false, r.writeErr(ctx, err)
	}
	return true, nil
}

const maxSendBuildArtifacts = 100

func (r *operationFileResolver) SendBuildArtifactsToDistribution(ctx context.Context, operationID string, items []*model.SendBuildArtifactInput, groupID *string, groupName *string) ([]*model.OperationFile, error) {
	if r.builds == nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "sending build artifacts to distribution is not configured")
	}
	op, err := uuid.Parse(operationID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	if err := r.authorize(ctx, op, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "pick at least one build artifact to send")
	}
	if len(items) > maxSendBuildArtifacts {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("at most %d build artifacts may be sent at once", maxSendBuildArtifacts))
	}

	rawGID := strings.TrimSpace(deref(groupID))
	rawGName := strings.TrimSpace(deref(groupName))
	if (rawGID == "") == (rawGName == "") {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "provide either an existing group or a new group name")
	}

	var target operationfiles.Target
	if rawGID != "" {
		gid, err := uuid.Parse(rawGID)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid group ID")
		}
		g, err := r.files.Group(ctx, gid)
		if errors.Is(err, operationfiles.ErrGroupGone) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "the group is gone")
		}
		if err != nil {
			return nil, err
		}
		if g.OperationID != op {
			return nil, moduleGQLError(ctx, errCodeNotFound, "the group is gone")
		}
		target = operationfiles.Target{GroupID: g.GroupID}
	} else {
		cleanGroup, err := operationfiles.CleanGroupName(rawGName)
		if err != nil {
			return nil, r.writeErr(ctx, err)
		}
		target = operationfiles.Target{GroupName: cleanGroup}
	}

	type validatedItem struct {
		buildID string
		name    string
	}
	plan := make([]validatedItem, 0, len(items))
	maxSize := r.files.MaxSize()
	for _, it := range items {
		if it == nil || strings.TrimSpace(it.BuildID) == "" {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "build ID is required")
		}
		b, err := r.builds.Build(ctx, it.BuildID)
		if err != nil {
			if errors.Is(err, builds.ErrBuildNotFound) {
				return nil, moduleGQLError(ctx, errCodeNotFound, "build not found")
			}
			return nil, err
		}
		if b.OperationID != op {
			return nil, moduleGQLError(ctx, errCodeNotFound, "build not found")
		}
		if b.State != models.BuildStateSucceeded || b.Artifact == nil || b.Artifact.Deleted {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "the build has no artifact to send")
		}
		if maxSize > 0 && b.Artifact.Size > maxSize {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, operationfiles.ErrTooLarge.Error())
		}
		name := strings.TrimSpace(deref(it.FileName))
		if name == "" {
			name = b.Artifact.Filename
		}
		cleanName, err := operationfiles.CleanName(name)
		if err != nil {
			return nil, r.writeErr(ctx, err)
		}
		plan = append(plan, validatedItem{buildID: b.BuildID.String(), name: cleanName})
	}

	actor := managementActor(gqlctx.AuthFromContext(ctx))
	out := make([]*model.OperationFile, 0, len(plan))
	for _, it := range plan {
		created, err := r.copyBuildArtifact(ctx, op, target, actor, it.buildID, it.name)
		if err != nil {
			return nil, r.writeErr(ctx, err)
		}
		// When creating a new group, place subsequent items in the same group.
		if target.GroupID == uuid.Nil {
			target = operationfiles.Target{GroupID: created.GroupID}
		}
		out = append(out, toOperationFileModel(created))
	}
	return out, nil
}

func (r *operationFileResolver) copyBuildArtifact(ctx context.Context, op uuid.UUID, target operationfiles.Target, actor models.ModuleActor, buildID, name string) (*models.OperationFile, error) {
	rc, _, err := r.builds.OpenArtifact(ctx, buildID)
	if err != nil {
		if errors.Is(err, builds.ErrBuildNotFound) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "build not found")
		}
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return r.files.Put(ctx, op, target, actor, name, rc)
}

func (r *operationFileResolver) DistributionStrategies(ctx context.Context, groupID string) ([]*model.DistributionStrategy, error) {
	g, err := r.group(ctx, groupID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	list, err := r.files.Strategies(ctx, g.GroupID)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return r.strategyModels(ctx, list)
}

// strategyModels maps strategies, with their files that are there and the
// registry's record of each instance they name (each read once: a group's
// strategies name a few).
func (r *operationFileResolver) strategyModels(ctx context.Context, list []models.DistributionStrategy) ([]*model.DistributionStrategy, error) {
	files, err := r.files.StrategyFiles(ctx, list)
	if err != nil {
		return nil, fmt.Errorf("the strategies' files: %w", err)
	}
	mods := map[string]*models.Module{}
	for _, d := range list {
		if _, seen := mods[d.Channel]; !seen {
			mods[d.Channel] = r.distributor(ctx, d.Channel)
		}
	}
	now := time.Now()
	out := make([]*model.DistributionStrategy, len(list))
	for i := range list {
		out[i] = toDistributionStrategyModel(&list[i], now, mods[list[i].Channel], files)
	}
	return out, nil
}

// strategyModel maps one strategy, as strategyModels does.
func (r *operationFileResolver) strategyModel(ctx context.Context, d *models.DistributionStrategy) (*model.DistributionStrategy, error) {
	out, err := r.strategyModels(ctx, []models.DistributionStrategy{*d})
	if err != nil {
		return nil, err
	}
	return out[0], nil
}

func (r *operationFileResolver) DistributionRecords(ctx context.Context, groupID string, outcome *model.DistributionOutcome, fileIDs []string, channels []string, search *string, first *int, after *string, last *int, before *string) (*model.DistributionRecordConnection, error) {
	g, err := r.group(ctx, groupID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter := repository.DistributionRecordFilter{Search: strings.TrimSpace(deref(search)), Channels: channels}
	if outcome != nil {
		filter.Outcome = models.DistributionOutcome(*outcome)
	}
	for _, id := range fileIDs {
		fileID, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("invalid file id %q", id)
		}
		filter.FileIDs = append(filter.FileIDs, fileID)
	}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.files.CountRecords(ctx, g.GroupID, filter) })
	if err != nil {
		return nil, fmt.Errorf("count distribution records: %w", err)
	}
	records, err := r.files.ListRecords(ctx, g.GroupID, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list distribution records: %w", err)
	}
	edges, pageInfo := pagination.BuildEdges(records, args, repository.DistributionRecordCursor,
		func(rec *models.DistributionRecord, cursor string) *model.DistributionRecordEdge {
			return &model.DistributionRecordEdge{Node: toDistributionRecordModel(rec), Cursor: cursor}
		})
	return &model.DistributionRecordConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total)}, nil
}

func (r *operationFileResolver) DistributionRecordFacets(ctx context.Context, groupID string) (*model.DistributionRecordFacets, error) {
	g, err := r.group(ctx, groupID, models.OperationRoleViewer, false)
	if err != nil {
		return nil, err
	}
	facets, err := r.files.RecordFacets(ctx, g.GroupID)
	if err != nil {
		return nil, fmt.Errorf("distribution record facets: %w", err)
	}
	out := &model.DistributionRecordFacets{
		Files:    make([]*model.DistributionRecordFileFacet, len(facets.Files)),
		Channels: make([]*model.DistributionRecordChannelFacet, len(facets.Channels)),
	}
	for i, f := range facets.Files {
		out.Files[i] = &model.DistributionRecordFileFacet{FileID: f.FileID.String(), FileName: f.FileName, Records: int(f.Records)}
	}
	for i, c := range facets.Channels {
		out.Channels[i] = &model.DistributionRecordChannelFacet{Channel: c.Channel, ChannelKind: c.ChannelKind, Records: int(c.Records)}
	}
	return out, nil
}

func toDistributionRecordModel(rec *models.DistributionRecord) *model.DistributionRecord {
	m := &model.DistributionRecord{
		ID: rec.RecordID.String(), FileName: rec.FileName, StrategyID: rec.StrategyID.String(),
		Channel: rec.Channel, ChannelKind: rec.ChannelKind, Outcome: model.DistributionOutcome(rec.Outcome), Address: rec.Address,
		Details: map[string]any{}, CreatedAt: rec.CreateAt.UTC().Format(time.RFC3339),
	}
	if rec.FileID != uuid.Nil {
		id := rec.FileID.String()
		m.FileID = &id
	}
	if rec.Details != nil {
		m.Details = map[string]any(rec.Details)
	}
	if rec.Reason != "" {
		why := model.DistributionRefusal(rec.Reason)
		m.Reason = &why
	}
	if rec.ReasonDetail != "" {
		detail := rec.ReasonDetail
		m.ReasonDetail = &detail
	}
	if rec.DownloadsLeft != nil {
		left := int(*rec.DownloadsLeft)
		m.DownloadsLeft = &left
	}
	return m
}

// distributor is the registry's record of a strategy's channel instance;
// nil when there is none (or no registry, or it cannot be read now: the
// strategy shows it gone).
func (r *operationFileResolver) distributor(ctx context.Context, instance string) *models.Module {
	if r.distributors == nil || instance == "" {
		return nil
	}
	m, err := r.distributors.FindByInstance(ctx, instance)
	if err != nil {
		return nil
	}
	return &m
}

func (r *operationFileResolver) DistributionChannels(ctx context.Context) ([]*model.DistributionChannel, error) {
	if r.distributors == nil {
		return []*model.DistributionChannel{}, nil
	}
	mods, err := r.distributors.Distributors(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]*model.DistributionChannel, 0, len(mods))
	for i := range mods {
		if c := toDistributionChannelModel(&mods[i]); c != nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *operationFileResolver) CreateDistributionStrategy(ctx context.Context, groupID string, input model.DistributionStrategyInput) (*model.DistributionStrategy, error) {
	g, err := r.group(ctx, groupID, models.OperationRoleOperator, true)
	if err != nil {
		return nil, err
	}
	in, err := strategyInput(ctx, input)
	if err != nil {
		return nil, err
	}
	d, err := r.files.CreateStrategy(ctx, g.GroupID, managementActor(gqlctx.AuthFromContext(ctx)), in)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return r.strategyModel(ctx, d)
}

func (r *operationFileResolver) UpdateDistributionStrategy(ctx context.Context, id string, input model.DistributionStrategyPatch) (*model.DistributionStrategy, error) {
	d, err := r.strategy(ctx, id)
	if err != nil {
		return nil, err
	}
	p, err := strategyPatch(ctx, input)
	if err != nil {
		return nil, err
	}
	updated, err := r.files.UpdateStrategy(ctx, d.StrategyID, p)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return r.strategyModel(ctx, updated)
}

func (r *operationFileResolver) AddDistributionStrategyFiles(ctx context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error) {
	return r.changeStrategyFiles(ctx, id, fileIDs, r.files.AddStrategyFiles)
}

func (r *operationFileResolver) RemoveDistributionStrategyFiles(ctx context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error) {
	return r.changeStrategyFiles(ctx, id, fileIDs, r.files.RemoveStrategyFiles)
}

// changeStrategyFiles adds or takes out (change) some of a strategy's files.
func (r *operationFileResolver) changeStrategyFiles(ctx context.Context, id string, fileIDs []string,
	change func(context.Context, uuid.UUID, []uuid.UUID) (*models.DistributionStrategy, error)) (*model.DistributionStrategy, error) {
	d, err := r.strategy(ctx, id)
	if err != nil {
		return nil, err
	}
	ids, err := fileIDsOf(ctx, fileIDs)
	if err != nil {
		return nil, err
	}
	changed, err := change(ctx, d.StrategyID, ids)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	return r.strategyModel(ctx, changed)
}

// fileIDsOf parses file ids, BAD_USER_INPUT naming one that is none.
func fileIDsOf(ctx context.Context, raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("invalid file ID %q", s))
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// rulesOf are rule inputs as a strategy keeps them, paths trimmed.
func rulesOf(in []*model.DistributionRuleInput) []models.DistributionRule {
	out := make([]models.DistributionRule, 0, len(in))
	for _, r := range in {
		value := ""
		if r.Value != nil {
			value = *r.Value
		}
		out = append(out, models.DistributionRule{Path: strings.TrimSpace(r.Path), Op: models.DistributionRuleOp(r.Op), Value: value})
	}
	return out
}

// strategyPatch is a patch input as the service takes it: what it leaves
// null stays nil; an end of "" is none.
func strategyPatch(ctx context.Context, input model.DistributionStrategyPatch) (operationfiles.StrategyPatch, error) {
	var p operationfiles.StrategyPatch
	if input.FileIds != nil {
		ids, err := fileIDsOf(ctx, input.FileIds)
		if err != nil {
			return p, err
		}
		p.Files = &ids
	}
	if input.Rolling != nil {
		rolling := models.DistributionRolling(*input.Rolling)
		p.Rolling = &rolling
	}
	if input.PerFile != nil {
		n := int64(*input.PerFile)
		p.PerFile = &n
	}
	if input.Rules != nil {
		rules := rulesOf(input.Rules)
		p.Rules = &rules
	}
	if input.RulesMatch != nil {
		match := models.DistributionRulesMatch(*input.RulesMatch)
		p.RulesMatch = &match
	}
	if input.Channel != nil {
		channel := strings.TrimSpace(*input.Channel)
		p.Channel = &channel
	}
	switch v := input.Params.(type) {
	case nil:
	case map[string]any:
		p.Params = &v
	default:
		return p, moduleGQLError(ctx, errCodeBadUserInput, "params is an object of the channel's params by key")
	}
	if input.AvailableDownloads != nil {
		n := int64(*input.AvailableDownloads)
		p.AvailableDownloads = &n
	}
	p.Active = input.Active
	if input.ActiveUntil != nil {
		p.SetActiveUntil = true
		if v := strings.TrimSpace(*input.ActiveUntil); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return p, moduleGQLError(ctx, errCodeBadUserInput, "activeUntil is an RFC 3339 time, or \"\" for no end")
			}
			p.ActiveUntil = &t
		}
	}
	return p, nil
}

func (r *operationFileResolver) DeleteDistributionStrategy(ctx context.Context, id string) (bool, error) {
	d, err := r.strategy(ctx, id)
	if err != nil {
		return false, err
	}
	if err := r.files.DeleteStrategy(ctx, d.StrategyID); err != nil {
		return false, r.writeErr(ctx, err)
	}
	return true, nil
}

// strategy is a strategy to change, its operator's: NOT_FOUND when it, or
// its group, is gone.
func (r *operationFileResolver) strategy(ctx context.Context, id string) (*models.DistributionStrategy, error) {
	sid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid distribution strategy ID")
	}
	d, err := r.files.Strategy(ctx, sid)
	if err != nil {
		return nil, r.writeErr(ctx, err)
	}
	if err := r.authorize(ctx, d.OperationID, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	return d, nil
}

// strategyInput is a strategy's input as the service takes it: its params
// an object (or none), its end an RFC 3339 time, or none (null or "").
func strategyInput(ctx context.Context, input model.DistributionStrategyInput) (operationfiles.StrategyInput, error) {
	in := operationfiles.StrategyInput{Channel: strings.TrimSpace(input.Channel), AvailableDownloads: int64(input.AvailableDownloads),
		Active: input.Active, Rolling: models.DistributionRolling(input.Rolling)}
	files, err := fileIDsOf(ctx, input.FileIds)
	if err != nil {
		return in, err
	}
	in.Files = files
	if input.PerFile != nil {
		in.PerFile = int64(*input.PerFile)
	}
	if len(input.Rules) > 0 {
		in.Rules = rulesOf(input.Rules)
	}
	if input.RulesMatch != nil {
		in.RulesMatch = models.DistributionRulesMatch(*input.RulesMatch)
	}
	switch p := input.Params.(type) {
	case nil:
	case map[string]any:
		in.Params = p
	default:
		return in, moduleGQLError(ctx, errCodeBadUserInput, "params is an object of the channel's params by key")
	}
	if input.ActiveUntil != nil && strings.TrimSpace(*input.ActiveUntil) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(*input.ActiveUntil))
		if err != nil {
			return in, moduleGQLError(ctx, errCodeBadUserInput, "activeUntil is an RFC 3339 time")
		}
		in.ActiveUntil = &t
	}
	return in, nil
}

// toDistributionStrategyModel maps a strategy, with the registry's record of
// the instance it names (mod; nil when there is none) and its files that are
// there (files, by id: those of other strategies too).
func toDistributionStrategyModel(d *models.DistributionStrategy, now time.Time, mod *models.Module, files map[uuid.UUID]*models.OperationFile) *model.DistributionStrategy {
	params := map[string]any{}
	for k, v := range d.Params {
		params[k] = v
	}
	m := &model.DistributionStrategy{
		ID: d.StrategyID.String(), GroupID: d.GroupID.String(), OperationID: d.OperationID.String(), Channel: d.Channel,
		Files: make([]*model.DistributionStrategyFile, len(d.Files)), Rolling: model.DistributionRolling(d.Rolling), Granted: int(d.Granted),
		Distributor: toDistributionChannelModel(mod), Params: params,
		AvailableDownloads: int(d.AvailableDownloads), Active: d.Active, State: model.DistributionStrategyState(d.StateAt(now)),
		CreatedBy: toActorModel(d.CreatedBy), CreatedAt: d.CreateAt.UTC().Format(time.RFC3339), UpdatedAt: d.UpdateAt.UTC().Format(time.RFC3339),
		Problems: []*model.DistributionStrategyProblem{},
	}
	if d.ActiveUntil != nil {
		until := d.ActiveUntil.UTC().Format(time.RFC3339)
		m.ActiveUntil = &until
	}
	if d.Rolling == models.RollingSequential {
		perFile := int(d.PerFile)
		m.PerFile = &perFile
	}
	m.Rules = make([]*model.DistributionRule, len(d.Rules))
	for i, r := range d.Rules {
		m.Rules[i] = &model.DistributionRule{Path: r.Path, Op: model.DistributionRuleOp(r.Op), Value: r.Value}
	}
	m.RulesMatch = model.DistributionRulesMatchAll
	if d.RulesMatch == models.RulesMatchAny {
		m.RulesMatch = model.DistributionRulesMatchAny
	}
	there := 0
	for i, f := range d.Files {
		m.Files[i] = &model.DistributionStrategyFile{FileID: f.FileID.String(), Grants: int(f.Grants)}
		if file := files[f.FileID]; file != nil {
			m.Files[i].File = toOperationFileModel(file)
			there++
		}
	}
	for _, p := range operationfiles.StrategyProblems(d, mod, there) {
		problem := &model.DistributionStrategyProblem{Message: p.Message}
		if p.Key != "" {
			key := p.Key
			problem.Key = &key
		}
		m.Problems = append(m.Problems, problem)
	}
	return m
}

// toDistributionChannelModel maps a channel instance that distributes
// files; nil for none, or one that does not.
func toDistributionChannelModel(mod *models.Module) *model.DistributionChannel {
	if mod == nil || mod.Type != protocol.ServiceChannel || mod.Distribution == nil {
		return nil
	}
	fields := make([]*model.ModuleField, 0, len(mod.Distribution.Fields))
	for _, f := range mod.Distribution.Fields {
		fields = append(fields, toFieldModel(f))
	}
	summary := mod.Distribution.Summary
	if summary == nil {
		summary = []string{}
	}
	return &model.DistributionChannel{Instance: mod.Instance, ModuleName: mod.Name, Icon: mod.Icon, IconLight: mod.IconLight,
		Status: mod.Status, Fields: fields, Summary: summary}
}

func toOperationFileModel(f *models.OperationFile) *model.OperationFile {
	return &model.OperationFile{
		ID: f.FileID.String(), OperationID: f.OperationID.String(), GroupID: f.GroupID.String(), Name: f.Name, Size: int(f.Size),
		Sha256: f.SHA256, ContentType: f.ContentType, UploadedBy: toActorModel(f.UploadedBy), CreatedAt: f.CreateAt.UTC().Format(time.RFC3339),
	}
}

func (r *operationFileResolver) toGroupModel(g *models.OperationFileGroup, sole *models.OperationFile) *model.OperationFileGroup {
	return toOperationFileGroupModel(g, sole, r.files.IdleRetention())
}

// toOperationFileGroupModel maps a group, with its one file when sole is it.
func toOperationFileGroupModel(g *models.OperationFileGroup, sole *models.OperationFile, idleRetention time.Duration) *model.OperationFileGroup {
	m := &model.OperationFileGroup{
		ID: g.GroupID.String(), OperationID: g.OperationID.String(), Name: g.Name, Files: int(g.Files), Size: int(g.Size),
		Ephemeral: g.Ephemeral, Keep: g.Keep, CreatedBy: toActorModel(g.CreatedBy), CreatedAt: g.CreateAt.UTC().Format(time.RFC3339), UpdatedAt: g.UpdateAt.UTC().Format(time.RFC3339),
	}
	if g.IdleSince != nil {
		idleSince := g.IdleSince.UTC().Format(time.RFC3339)
		m.IdleSince = &idleSince
		if !g.Keep && idleRetention > 0 {
			autoDel := g.IdleSince.Add(idleRetention).UTC().Format(time.RFC3339)
			m.AutoDeletesAt = &autoDel
		}
	}
	if sole != nil {
		m.SoleFile = toOperationFileModel(sole)
	}
	return m
}
