package resolver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func (r *buildResolver) BuildRecipes(ctx context.Context, search *string) ([]*model.BuildRecipe, error) {
	q := ""
	if search != nil {
		q = strings.TrimSpace(*search)
	}
	recs, err := r.builds.Recipes(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]*model.BuildRecipe, len(recs))
	for i := range recs {
		out[i] = toBuildRecipeModel(&recs[i])
	}
	return out, nil
}

func (r *buildResolver) BuildRecipe(ctx context.Context, id string) (*model.BuildRecipe, error) {
	rec, err := r.builds.Recipe(ctx, id)
	if errors.Is(err, builds.ErrRecipeNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toBuildRecipeModel(rec), nil
}

func (r *buildResolver) CreateBuildRecipe(ctx context.Context, input model.BuildRecipeInput) (*model.BuildRecipe, error) {
	if err := refuseAgentWithoutWrites(ctx); err != nil {
		return nil, err
	}
	callerID, callerUsername, err := r.authorizeRecipeCreate(ctx)
	if err != nil {
		return nil, err
	}
	in, err := fromBuildRecipeInput(ctx, input, callerID, callerUsername)
	if err != nil {
		return nil, err
	}
	rec, err := r.builds.CreateRecipe(ctx, in)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	return toBuildRecipeModel(rec), nil
}

func (r *buildResolver) UpdateBuildRecipe(ctx context.Context, id string, input model.BuildRecipeInput) (*model.BuildRecipe, error) {
	if err := refuseAgentWithoutWrites(ctx); err != nil {
		return nil, err
	}
	existing, err := r.builds.Recipe(ctx, id)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	if err := authorizeRecipeModify(ctx, existing); err != nil {
		return nil, err
	}
	in, err := fromBuildRecipeInput(ctx, input, existing.OwnerUserID, existing.OwnerUsername)
	if err != nil {
		return nil, err
	}
	rec, err := r.builds.UpdateRecipe(ctx, id, in)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	return toBuildRecipeModel(rec), nil
}

func (r *buildResolver) DeleteBuildRecipe(ctx context.Context, id string) (bool, error) {
	if err := refuseAgentWithoutWrites(ctx); err != nil {
		return false, err
	}
	existing, err := r.builds.Recipe(ctx, id)
	if err != nil {
		return false, mapBuildError(ctx, err)
	}
	if err := authorizeRecipeModify(ctx, existing); err != nil {
		return false, err
	}
	if err := r.builds.DeleteRecipe(ctx, id); err != nil {
		return false, mapBuildError(ctx, err)
	}
	return true, nil
}

func (r *buildResolver) RunBuildRecipe(ctx context.Context, operationID string, input model.RunBuildRecipeInput) (*model.BuildRecipeRunResult, error) {
	op, err := r.authorizeID(ctx, operationID, models.OperationRoleOperator, true)
	if err != nil {
		return nil, err
	}

	runIn := builds.RunRecipeInput{
		Description:   input.Description,
		NodeInputs:    map[string]builds.RecipeNodeRunInput{},
		EdgeFileNames: map[string]string{},
		Actor:         managementActor(gqlctx.AuthFromContext(ctx)),
	}
	if input.RecipeID != nil && strings.TrimSpace(*input.RecipeID) != "" {
		rid, perr := uuid.Parse(strings.TrimSpace(*input.RecipeID))
		if perr != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid recipeId")
		}
		runIn.RecipeID = &rid
	}
	if len(input.Nodes) > 0 {
		nodes, nerr := fromBuildRecipeNodeInputs(ctx, input.Nodes)
		if nerr != nil {
			return nil, nerr
		}
		runIn.Nodes = nodes
	}
	if len(input.Edges) > 0 {
		runIn.Edges = fromBuildRecipeEdgeInputs(input.Edges)
	}
	for _, ni := range input.NodeInputs {
		if ni == nil {
			continue
		}
		vals, ok := optionalObject(ni.Values)
		if !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("nodeInputs.%s.values must be an object", ni.NodeID))
		}
		conns, cerr := connectionInputs(ctx, ni.Connections)
		if cerr != nil {
			return nil, cerr
		}
		nri := builds.RecipeNodeRunInput{
			Values:              vals,
			Commands:            ni.Commands,
			Connections:         conns,
			NewPersistedSession: ni.NewPersistedSession != nil && *ni.NewPersistedSession,
		}
		if ni.Platform != nil {
			nri.Platform = *ni.Platform
		}
		if ni.Instance != nil {
			nri.Instance = *ni.Instance
		}
		if ni.PersistedSession != nil && strings.TrimSpace(*ni.PersistedSession) != "" {
			sid, serr := uuid.Parse(strings.TrimSpace(*ni.PersistedSession))
			if serr != nil {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("nodeInputs.%s.persistedSession: invalid session ID", ni.NodeID))
			}
			nri.PersistedSession = &sid
		}
		if ni.Input != nil {
			meta, ok := optionalObject(ni.Input.Metadata)
			if !ok {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("nodeInputs.%s.input.metadata must be an object", ni.NodeID))
			}
			ext := &builds.InputItem{
				Metadata: meta,
			}
			if ni.Input.BuildID != nil {
				ext.BuildID = strings.TrimSpace(*ni.Input.BuildID)
			}
			if ni.Input.FileID != nil {
				ext.FileID = strings.TrimSpace(*ni.Input.FileID)
			}
			if ni.Input.Filename != nil {
				ext.Filename = strings.TrimSpace(*ni.Input.Filename)
			}
			if ni.Input.Platform != nil {
				ext.Platform = strings.TrimSpace(*ni.Input.Platform)
			}
			nri.Input = ext
		}
		runIn.NodeInputs[strings.TrimSpace(ni.NodeID)] = nri
	}
	for _, ef := range input.EdgeFileNames {
		if ef != nil {
			runIn.EdgeFileNames[strings.TrimSpace(ef.EdgeID)] = ef.FileName
		}
	}

	res, err := r.builds.RunRecipe(ctx, op, runIn)
	if err != nil {
		return nil, mapBuildError(ctx, err)
	}
	minions := make([]*model.Build, len(res.MinionBuilds))
	for i, mb := range res.MinionBuilds {
		minions[i] = r.buildModel(ctx, mb)
	}
	return &model.BuildRecipeRunResult{
		BundleBuild:  r.buildModel(ctx, res.BundleBuild),
		MinionBuilds: minions,
	}, nil
}

func (r *buildResolver) authorizeRecipeCreate(ctx context.Context) (uuid.UUID, string, error) {
	if err := refuseAgentWithoutWrites(ctx); err != nil {
		return uuid.Nil, "", err
	}
	auth := gqlctx.AuthFromContext(ctx)
	if auth.FactoryTask != nil {
		return uuid.Nil, "", apierr.Forbidden("factory tasks cannot create build recipes")
	}
	callerID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return uuid.Nil, "", apierr.Forbidden("invalid caller ID")
	}
	if isHumanAppAdmin(auth) {
		return callerID, auth.Username, nil
	}
	if r.operationRepo != nil {
		ops, err := r.operationRepo.FindByMemberID(ctx, callerID)
		if err != nil {
			return uuid.Nil, "", fmt.Errorf("check operation membership: %w", err)
		}
		for i := range ops {
			if authorizationCheckMember(&ops[i], callerID, auth, models.OperationRoleOperator) {
				return callerID, auth.Username, nil
			}
		}
	}
	return uuid.Nil, "", apierr.Forbidden("creating a build recipe requires operator or admin role in an operation")
}

func authorizationCheckMember(op *models.Operation, callerID uuid.UUID, auth gqlctx.AuthInfo, minRole models.OperationRole) bool {
	if op == nil || models.IsPublicOperation(op.OperationID) || auth.FactoryTask != nil {
		return false
	}
	if auth.Agent != nil {
		if !auth.Agent.AllowWrites || !auth.Agent.AllowsOperation(op.OperationID) || !auth.Agent.MaxRole.HasAtLeast(minRole) {
			return false
		}
	}
	for _, m := range op.Members {
		if m.UserID == callerID && m.Role.HasAtLeast(minRole) {
			return true
		}
	}
	return false
}

func authorizeRecipeModify(ctx context.Context, rec *models.BuildRecipe) error {
	if err := refuseAgentWithoutWrites(ctx); err != nil {
		return err
	}
	auth := gqlctx.AuthFromContext(ctx)
	if auth.FactoryTask != nil || auth.Agent != nil {
		return apierr.Forbidden("global build recipes can only be modified by their human creator or an administrator")
	}
	if isHumanAppAdmin(auth) {
		return nil
	}
	callerID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return apierr.Forbidden("invalid caller ID")
	}
	if rec.OwnerUserID != callerID {
		return apierr.Forbidden("only the recipe creator or an administrator can modify this recipe")
	}
	return nil
}

func isHumanAppAdmin(auth gqlctx.AuthInfo) bool {
	return auth.Agent == nil && auth.FactoryTask == nil && slices.Contains(auth.Roles, "admin")
}

func fromBuildRecipeInput(ctx context.Context, in model.BuildRecipeInput, ownerID uuid.UUID, ownerUsername string) (builds.RecipeInput, error) {
	nodes, err := fromBuildRecipeNodeInputs(ctx, in.Nodes)
	if err != nil {
		return builds.RecipeInput{}, err
	}
	desc := ""
	if in.Description != nil {
		desc = *in.Description
	}
	return builds.RecipeInput{
		Name:          in.Name,
		Description:   desc,
		Nodes:         nodes,
		Edges:         fromBuildRecipeEdgeInputs(in.Edges),
		OwnerUserID:   ownerID,
		OwnerUsername: ownerUsername,
	}, nil
}

func fromBuildRecipeNodeInputs(ctx context.Context, in []*model.BuildRecipeNodeInput) ([]models.BuildRecipeNode, error) {
	out := make([]models.BuildRecipeNode, 0, len(in))
	for i, n := range in {
		if n == nil {
			continue
		}
		vals, ok := optionalObject(n.Values)
		if !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("nodes[%d].values must be an object", i))
		}
		node := models.BuildRecipeNode{
			ID:               n.ID,
			Kind:             n.Kind,
			Values:           models.JSONMap(vals),
			AskFields:        slices.Clone(n.AskFields),
			Commands:         n.Commands,
			Compression:      n.Compression,
			UniqueErrorCodes: n.UniqueErrorCodes,
			CommandLoader:    n.CommandLoader,
			MaxTasks:         n.MaxTasks,
		}
		if n.Label != nil {
			node.Label = *n.Label
		}
		if n.PositionX != nil {
			node.PositionX = *n.PositionX
		}
		if n.PositionY != nil {
			node.PositionY = *n.PositionY
		}
		if n.ModuleName != nil {
			node.ModuleName = *n.ModuleName
		}
		if n.Target != nil {
			node.Target = *n.Target
		}
		if n.SchemaVersion != nil {
			node.SchemaVersion = *n.SchemaVersion
		}
		if n.Platform != nil {
			node.Platform = *n.Platform
		}
		if n.AskCommands != nil {
			node.AskCommands = *n.AskCommands
		}
		if n.AllowFiles != nil {
			node.AllowFiles = *n.AllowFiles
		}
		if n.Failover != nil {
			f := protocol.DefaultBuildFailover()
			if err := decodeStrict(n.Failover, &f); err != nil {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("nodes[%d].failover: %v", i, err))
			}
			mf := models.BuildFailover(f)
			node.Failover = &mf
		}
		if n.Accepts != nil {
			node.Accepts = models.NewRecipeArtifactAccepts(&protocol.ArtifactAccepts{
				Formats:       slices.Clone(n.Accepts.Formats),
				Platforms:     slices.Clone(n.Accepts.Platforms),
				Traits:        slices.Clone(n.Accepts.Traits),
				ExcludeTraits: slices.Clone(n.Accepts.ExcludeTraits),
				Metadata:      slices.Clone(n.Accepts.Metadata),
			})
		}
		out = append(out, node)
	}
	return out, nil
}

func fromBuildRecipeEdgeInputs(in []*model.BuildRecipeEdgeInput) []models.BuildRecipeEdge {
	out := make([]models.BuildRecipeEdge, 0, len(in))
	for _, e := range in {
		if e == nil {
			continue
		}
		edge := models.BuildRecipeEdge{
			ID:           e.ID,
			SourceNodeID: e.SourceNodeID,
			TargetNodeID: e.TargetNodeID,
			TargetSlot:   e.TargetSlot,
		}
		if e.Position != nil {
			edge.Position = *e.Position
		}
		if e.FileName != nil {
			edge.FileName = *e.FileName
		}
		if e.AskFileName != nil {
			edge.AskFileName = *e.AskFileName
		}
		out = append(out, edge)
	}
	return out
}

func toBuildRecipeModel(rec *models.BuildRecipe) *model.BuildRecipe {
	return &model.BuildRecipe{
		ID:            rec.RecipeID.String(),
		Name:          rec.Name,
		Description:   rec.Description,
		Nodes:         toBuildRecipeNodeModels(rec.Nodes),
		Edges:         toBuildRecipeEdgeModels(rec.Edges),
		OwnerUserID:   rec.OwnerUserID.String(),
		OwnerUsername: rec.OwnerUsername,
		CreatedAt:     rec.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     rec.UpdatedAt.Format(time.RFC3339),
	}
}

func toBuildRecipeSnapshotModel(snap *models.BuildRecipeSnapshot) *model.BuildRecipeSnapshot {
	if snap == nil {
		return nil
	}
	var rid *string
	if snap.RecipeID != nil && *snap.RecipeID != uuid.Nil {
		s := snap.RecipeID.String()
		rid = &s
	}
	return &model.BuildRecipeSnapshot{
		RecipeID:   rid,
		RecipeName: snap.RecipeName,
		Nodes:      toBuildRecipeNodeModels(snap.Nodes),
		Edges:      toBuildRecipeEdgeModels(snap.Edges),
	}
}

func toBuildRecipeNodeModels(nodes []models.BuildRecipeNode) []*model.BuildRecipeNode {
	out := make([]*model.BuildRecipeNode, len(nodes))
	for i, n := range nodes {
		var failover any
		if n.Failover != nil {
			failover = protocol.BuildFailover(*n.Failover)
		}
		var accepts *model.BuildArtifactAccepts
		if n.Accepts != nil {
			accepts = &model.BuildArtifactAccepts{
				Formats:       orEmpty(n.Accepts.Formats),
				Platforms:     orEmpty(n.Accepts.Platforms),
				Traits:        orEmpty(n.Accepts.Traits),
				ExcludeTraits: orEmpty(n.Accepts.ExcludeTraits),
				Metadata:      orEmpty(n.Accepts.Metadata),
			}
		}
		var cmds []string
		if n.Commands != nil {
			cmds = append([]string{}, n.Commands...)
		}
		out[i] = &model.BuildRecipeNode{
			ID:               n.ID,
			Kind:             n.Kind,
			Label:            n.Label,
			PositionX:        n.PositionX,
			PositionY:        n.PositionY,
			ModuleName:       n.ModuleName,
			Target:           n.Target,
			SchemaVersion:    n.SchemaVersion,
			Platform:         n.Platform,
			Values:           copyMap(n.Values),
			AskFields:        orEmpty(n.AskFields),
			Commands:         cmds,
			AskCommands:      n.AskCommands,
			Compression:      n.Compression,
			UniqueErrorCodes: n.UniqueErrorCodes,
			CommandLoader:    n.CommandLoader,
			MaxTasks:         n.MaxTasks,
			Failover:         failover,
			AllowFiles:       n.AllowFiles,
			Accepts:          accepts,
		}
	}
	return out
}

func toBuildRecipeEdgeModels(edges []models.BuildRecipeEdge) []*model.BuildRecipeEdge {
	out := make([]*model.BuildRecipeEdge, len(edges))
	for i, e := range edges {
		out[i] = &model.BuildRecipeEdge{
			ID:           e.ID,
			SourceNodeID: e.SourceNodeID,
			TargetNodeID: e.TargetNodeID,
			TargetSlot:   e.TargetSlot,
			Position:     e.Position,
			FileName:     e.FileName,
			AskFileName:  e.AskFileName,
		}
	}
	return out
}
