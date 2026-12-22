package builds

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// RecipeNodeRunInput carries run-time bindings for one node of a recipe run.
type RecipeNodeRunInput struct {
	Values              map[string]any
	Platform            string
	Commands            []string
	Connections         []ConnectionInput
	PersistedSession    *uuid.UUID
	NewPersistedSession bool
	Instance            string
	// Input binds an external build or uploaded file to an "input" root node.
	Input *InputItem
}

// RunRecipeInput starts an execution of a saved or ad-hoc recipe in an operation.
type RunRecipeInput struct {
	Description   string
	RecipeID      *uuid.UUID
	Nodes         []models.BuildRecipeNode
	Edges         []models.BuildRecipeEdge
	NodeInputs    map[string]RecipeNodeRunInput
	EdgeFileNames map[string]string
	Actor         models.ModuleActor
}

// RunRecipeResult returns the single sink bundle Build and any root minion Builds created.
type RunRecipeResult struct {
	BundleBuild  *models.Build
	MinionBuilds []*models.Build
}

const (
	recipeVirtualInstance = "recipe"
	recipeLeaseDuration   = 30 * time.Second
)

type recipeNodeStatus int

const (
	recipeNodePending recipeNodeStatus = iota
	recipeNodeRunning
	recipeNodeDone
)

type resolvedNodeArtifact struct {
	source    string // protocol.BuildInputSourceBuild or BuildInputSourceFile
	buildID   uuid.UUID
	fileID    uuid.UUID
	factory   string
	target    string
	filename  string
	size      int64
	sha256    string
	mediaType string
	format    string
	platform  string
	traits    []string
	metadata  map[string]any
	objectKey string
	isRoot    bool
}

type recipeBundleNodePlan struct {
	node           models.BuildRecipeNode
	schema         *protocol.BuildSchema
	planStepID     string
	stepIndex      int // 1-based among bundle/minion steps
	totalSteps     int
	label          string
	platform       string
	values         map[string]any
	fileIDs        []uuid.UUID
	credIDs        []uuid.UUID
	credRevs       map[string]int64
	pinnedInstance string
	pinnedDev      bool
	isSink         bool
}

type recipeStepExec struct {
	run            *recipeRun
	nodeID         string
	stepBuildID    uuid.UUID
	plan           recipeBundleNodePlan
	edgeInputIDs   map[string]uuid.UUID // edge.ID -> stable virtual input UUID
	inputs         map[uuid.UUID]string // virtual input UUID -> objectKey in store
	outputKey      string
	instance       string
	factoryVersion string
	schemaID       string
	requestJSON    string
	deadline       time.Time
	maxSize        int64

	mu           sync.Mutex
	state        string // QUEUED, BUILDING, VERIFYING, DONE, CANCELLED
	offering     bool
	seenLogSeqs  map[int64]bool
	headerLogged bool
	result       *protocol.BuildResult
}

type stepCancelTarget struct {
	stepBuildID uuid.UUID
	instance    string
}

type recipeRun struct {
	opID          uuid.UUID
	sinkBuildID   uuid.UUID
	actor         models.ModuleActor
	graph         *ValidatedRecipeGraph
	edgeFileNames map[string]string

	mu                 sync.Mutex
	finished           bool
	nodeState          map[string]recipeNodeStatus
	artifacts          map[string]resolvedNodeArtifact
	minionNodes        map[string]uuid.UUID // minion nodeID -> BuildID
	minionPlanStep     map[string]string    // minion nodeID -> planStepID
	bundlePlans        map[string]recipeBundleNodePlan
	activeBundleSteps  map[string]*recipeStepExec // bundle nodeID -> active step
	stagingKeys        map[string]string          // intermediate nodeID -> store key
	remainingConsumers map[string]int             // intermediate nodeID -> remaining downstream count
	warnings           []string
	logSeq             atomic.Int64
}

func recipeStagingKey(sinkBuildID uuid.UUID, nodeID string) string {
	return path.Join("staging", "recipes", sinkBuildID.String(), nodeID)
}

func (s *Service) cleanRecipeSnapshotBlobs(ctx context.Context, b *models.Build) {
	if b == nil || b.RecipeSnapshot == nil {
		return
	}
	for _, n := range b.RecipeSnapshot.Nodes {
		if n.Kind == models.RecipeNodeKindBundle {
			_ = s.store.Delete(ctx, recipeStagingKey(b.BuildID, n.ID))
		}
	}
}

func recipeNodeDisplayLabel(n models.BuildRecipeNode, sc *protocol.BuildSchema) string {
	if n.Label != "" {
		return n.Label
	}
	if sc != nil {
		if t, ok := sc.Target(n.Target); ok && t.Label != "" {
			return n.ModuleName + " · " + t.Label
		}
	}
	if n.ModuleName != "" && n.Target != "" {
		return n.ModuleName + " · " + n.Target
	}
	return n.ID
}

// RunRecipe validates the entire recipe + run inputs, creates any root minion
// builds and the single sink bundle build, and starts step-by-step execution.
func (s *Service) RunRecipe(ctx context.Context, op uuid.UUID, in RunRecipeInput) (*RunRecipeResult, error) {
	if models.IsPublicOperation(op) {
		return nil, invalid("builds are not allowed in the public operation")
	}
	probs := problems{}
	description := strings.TrimSpace(in.Description)
	switch {
	case description == "":
		probs.add("description", "a description is required")
	case utf8.RuneCountInString(description) > MaxDescriptionLength:
		probs.add("description", "longer than %d characters", MaxDescriptionLength)
	}

	var (
		rawNodes   []models.BuildRecipeNode
		rawEdges   []models.BuildRecipeEdge
		recipeName string
		recipeID   *uuid.UUID
	)
	if in.RecipeID != nil {
		rec, err := s.Recipe(ctx, in.RecipeID.String())
		if err != nil {
			return nil, err
		}
		idCopy := rec.RecipeID
		recipeID = &idCopy
		recipeName = rec.Name
		if len(in.Nodes) > 0 {
			rawNodes, rawEdges = in.Nodes, in.Edges
		} else {
			rawNodes, rawEdges = rec.Nodes, rec.Edges
		}
	} else {
		rawNodes, rawEdges = in.Nodes, in.Edges
	}

	nodes, edges := cleanRecipeGraph(rawNodes, rawEdges)
	vg, err := s.validateRecipeGraph(ctx, nodes, edges, probs, false)
	if err != nil {
		return nil, err
	}
	if len(probs) > 0 || vg == nil {
		return nil, &ValidationError{Message: firstProblem(probs), Problems: probs}
	}

	// Merge edge filename overrides and reject unknown nodeInputs / edgeFileNames keys.
	validEdgeIDs := make(map[string]bool, len(edges))
	edgeFileNames := make(map[string]string, len(edges))
	for _, e := range edges {
		validEdgeIDs[e.ID] = true
		fn := e.FileName
		if ov, ok := in.EdgeFileNames[e.ID]; ok {
			fn = strings.TrimSpace(ov)
		}
		if fn != "" && !isValidPlainFilename(fn) {
			probs.add("edgeFileNames."+e.ID, "invalid filename %q", fn)
		}
		edgeFileNames[e.ID] = fn
	}
	for eid := range in.EdgeFileNames {
		if !validEdgeIDs[eid] {
			probs.add("edgeFileNames."+eid, "unknown recipe edge %q", eid)
		}
	}
	for nid := range in.NodeInputs {
		if _, ok := vg.Nodes[nid]; !ok {
			probs.add("nodeInputs."+nid, "unknown recipe node %q", nid)
		}
	}

	// Validate every node's run-time inputs in topological order before creating anything.
	resolvedPlatforms := maps.Clone(vg.Platforms)
	initialArtifacts := map[string]resolvedNodeArtifact{}
	minionBuildInputs := map[string]BuildInput{}
	preparedMinions := map[string]*models.Build{}
	seenPersistedSessions := map[uuid.UUID]string{}
	bundlePlans := map[string]recipeBundleNodePlan{}
	minionPlanSteps := map[string]string{}
	var planSteps []models.BuildPlanStep
	var allSinkFileIDs []uuid.UUID
	var allSinkCredIDs []uuid.UUID
	allSinkCredRevs := map[string]int64{}

	addUniqueUUID := func(dst *[]uuid.UUID, id uuid.UUID) {
		if id != uuid.Nil && !slices.Contains(*dst, id) {
			*dst = append(*dst, id)
		}
	}

	execStepCount := 0
	for _, id := range vg.NodeOrder {
		if vg.Nodes[id].Kind != models.RecipeNodeKindInput {
			execStepCount++
		}
	}
	stepIdx := 0

	for _, id := range vg.NodeOrder {
		n := vg.Nodes[id]
		runIn := in.NodeInputs[id]
		place := "nodeInputs." + id

		switch n.Kind {
		case models.RecipeNodeKindInput:
			if len(runIn.Values) > 0 || len(runIn.Commands) > 0 || len(runIn.Connections) > 0 ||
				runIn.PersistedSession != nil || runIn.NewPersistedSession || strings.TrimSpace(runIn.Instance) != "" {
				probs.add(place, "input node only accepts an input build or file")
			}
			if runIn.Input == nil || (strings.TrimSpace(runIn.Input.BuildID) == "" && strings.TrimSpace(runIn.Input.FileID) == "") {
				probs.add(place+".input", "select a build or file for input %q", cmp.Or(n.Label, n.ID))
				continue
			}
			resArt, err := s.validateRecipeExternalInput(ctx, op, n, *runIn.Input, vg, probs, place+".input")
			if err != nil {
				return nil, err
			}
			if resArt != nil {
				initialArtifacts[id] = *resArt
				resolvedPlatforms[id] = resArt.platform
				if resArt.fileID != uuid.Nil {
					addUniqueUUID(&allSinkFileIDs, resArt.fileID)
				}
			}

		case models.RecipeNodeKindMinion:
			stepIdx++
			planStepID := fmt.Sprintf("step_%d", stepIdx)
			sc := vg.Schemas[n.ModuleName]
			stepLabel := recipeNodeDisplayLabel(n, sc)
			planSteps = append(planSteps, models.BuildPlanStep{ID: planStepID, Label: stepLabel})
			minionPlanSteps[id] = planStepID

			if runIn.Input != nil {
				probs.add(place+".input", "minion node %q takes no external input binding", id)
			}
			if runIn.PersistedSession != nil {
				if prevNode, dup := seenPersistedSessions[*runIn.PersistedSession]; dup {
					probs.add(place+".persistedSession", "persisted session is already claimed by node %q in this recipe run", prevNode)
				} else {
					seenPersistedSessions[*runIn.PersistedSession] = id
				}
			}

			mergedVals := mergeNodeValues(n.Values, runIn.Values)
			plat := cmp.Or(strings.TrimSpace(runIn.Platform), n.Platform, resolvedPlatforms[id])
			cmds := n.Commands
			if n.AskCommands || runIn.Commands != nil {
				cmds = runIn.Commands
			}
			mDesc := description
			if execStepCount > 1 {
				mDesc = truncateRunes(fmt.Sprintf("%s · %s", description, stepLabel), MaxDescriptionLength)
			}
			bi := BuildInput{
				Description:         mDesc,
				ModuleName:          n.ModuleName,
				Target:              n.Target,
				Platform:            plat,
				Values:              mergedVals,
				Commands:            cmds,
				Connections:         runIn.Connections,
				PersistedSession:    runIn.PersistedSession,
				NewPersistedSession: runIn.NewPersistedSession,
				Instance:            strings.TrimSpace(runIn.Instance),
				CommandLoader:       n.CommandLoader,
				Compression:         n.Compression,
				UniqueErrorCodes:    n.UniqueErrorCodes,
				MaxTasks:            n.MaxTasks,
				Actor:               in.Actor,
			}
			if n.Failover != nil {
				fo := protocol.BuildFailover(*n.Failover)
				bi.Failover = &fo
			}
			mb, err := s.prepareBuild(ctx, op, bi)
			var verr *ValidationError
			switch {
			case errors.As(err, &verr):
				if len(verr.Problems) == 0 {
					probs.add(place, "%s", verr.Message)
				} else {
					for k, msg := range verr.Problems {
						if k == "" {
							probs.add(place, "%s", msg)
						} else {
							probs.add(place+"."+k, "%s", msg)
						}
					}
				}
			case err != nil:
				return nil, err
			default:
				resolvedPlatforms[id] = mb.Platform
				preparedMinions[id] = mb
			}
			minionBuildInputs[id] = bi

		case models.RecipeNodeKindBundle:
			stepIdx++
			planStepID := fmt.Sprintf("step_%d", stepIdx)
			sc := vg.Schemas[n.ModuleName]
			stepLabel := recipeNodeDisplayLabel(n, sc)
			planSteps = append(planSteps, models.BuildPlanStep{ID: planStepID, Label: stepLabel})

			if runIn.Input != nil || len(runIn.Commands) > 0 || len(runIn.Connections) > 0 ||
				runIn.PersistedSession != nil || runIn.NewPersistedSession {
				probs.add(place, "bundle node %q takes no minion connections, commands, or external input binding", id)
			}

			pinned := strings.TrimSpace(runIn.Instance)
			effSchema, pinnedDev, instErr := s.resolveRecipeBundleSchema(ctx, n.ModuleName, sc, pinned, probs, place)
			if instErr != nil {
				return nil, instErr
			}
			if effSchema == nil {
				continue
			}
			target, tok := effSchema.Target(n.Target)
			if !tok {
				probs.add(place+".target", "factory %q instance has no target %q", n.ModuleName, n.Target)
				continue
			}
			slotByKey := make(map[string]protocol.BuildInput, len(target.Inputs))
			for _, sl := range target.Inputs {
				slotByKey[sl.Key] = sl
			}
			for _, e := range vg.Incoming[id] {
				sl, ok := slotByKey[e.TargetSlot]
				if !ok || !sl.RequireBuildFilename {
					continue
				}
				src := vg.Nodes[e.SourceNodeID]
				if src.Kind != models.RecipeNodeKindInput {
					if edgeFileNames[e.ID] == "" {
						probs.add("edgeFileNames."+e.ID, "a filename is required for build inputs into %s.%s", n.Target, sl.Key)
					}
					continue
				}
				if art, ok := initialArtifacts[src.ID]; ok && art.source == protocol.BuildInputSourceBuild {
					srcIn := in.NodeInputs[src.ID]
					hasInputName := srcIn.Input != nil && strings.TrimSpace(srcIn.Input.Filename) != ""
					if !hasInputName && edgeFileNames[e.ID] == "" {
						probs.add("nodeInputs."+src.ID+".input.filename", "a filename is required for build inputs into %s.%s", n.Target, sl.Key)
					}
				}
			}
			explicitPlat := strings.TrimSpace(runIn.Platform)
			plat := cmp.Or(explicitPlat, n.Platform, resolvedPlatforms[id])
			if target.PlatformFrom != "" {
				for _, e := range vg.Incoming[id] {
					if e.TargetSlot == target.PlatformFrom {
						if up := resolvedPlatforms[e.SourceNodeID]; up != "" {
							if explicitPlat != "" && explicitPlat != up {
								probs.add(place+".platform", "must match upstream %q platform %q", target.PlatformFrom, up)
							}
							plat = up
						}
					}
				}
			}
			if plat == "" && len(target.Platforms) == 1 {
				plat = target.Platforms[0]
			}
			switch {
			case plat == "":
				probs.add(place+".platform", "a platform is required for %s", stepLabel)
			case !target.HasPlatform(plat):
				probs.add(place+".platform", "target %q does not support platform %q", n.Target, plat)
			}
			resolvedPlatforms[id] = plat

			mergedVals := mergeNodeValues(n.Values, runIn.Values)
			filledVals, fileIDs, credIDs, credRevs, err := s.preflightBundleNode(ctx, op, effSchema, target, plat, mergedVals, probs, place)
			if err != nil {
				return nil, err
			}
			for _, fid := range fileIDs {
				addUniqueUUID(&allSinkFileIDs, fid)
			}
			for _, cid := range credIDs {
				addUniqueUUID(&allSinkCredIDs, cid)
			}
			maps.Copy(allSinkCredRevs, credRevs)
			bundlePlans[id] = recipeBundleNodePlan{
				node:           n,
				schema:         effSchema,
				planStepID:     planStepID,
				stepIndex:      stepIdx,
				totalSteps:     execStepCount,
				label:          stepLabel,
				platform:       plat,
				values:         filledVals,
				fileIDs:        fileIDs,
				credIDs:        credIDs,
				credRevs:       credRevs,
				pinnedInstance: pinned,
				pinnedDev:      pinnedDev,
				isSink:         id == vg.SinkNodeID,
			}
		}
	}

	if len(probs) > 0 {
		return nil, &ValidationError{Message: firstProblem(probs), Problems: probs}
	}

	// All preflight checks passed! Now insert prepared root minion builds (if any).
	var minionBuilds []*models.Build
	minionNodeIDs := map[string]uuid.UUID{}
	rollbackMinions := func() {
		for _, prev := range minionBuilds {
			_ = s.DeleteBuild(context.WithoutCancel(ctx), prev.BuildID.String(), in.Actor)
		}
	}
	for _, id := range vg.NodeOrder {
		if vg.Nodes[id].Kind != models.RecipeNodeKindMinion {
			continue
		}
		mb := preparedMinions[id]
		if err := s.insertPreparedBuild(ctx, op, mb, minionBuildInputs[id].NewPersistedSession); err != nil {
			rollbackMinions()
			return nil, err
		}
		minionBuilds = append(minionBuilds, mb)
		minionNodeIDs[id] = mb.BuildID
	}

	// Create the single sink bundle Build record.
	now := s.now()
	leaseUntil := now.Add(recipeLeaseDuration)
	sinkBuildID := uuid.New()
	sinkPlan := bundlePlans[vg.SinkNodeID]
	sinkNode := vg.Nodes[vg.SinkNodeID]
	sinkSchema := sinkPlan.schema

	var rootInputs []models.BuildInputSnapshot
	var rootInputBuildIDs []uuid.UUID
	for _, id := range vg.NodeOrder {
		n := vg.Nodes[id]
		switch n.Kind {
		case models.RecipeNodeKindInput:
			art := initialArtifacts[id]
			if art.source == protocol.BuildInputSourceFile {
				fid := art.fileID
				rootInputs = append(rootInputs, models.BuildInputSnapshot{
					Key:       n.ID,
					Source:    protocol.BuildInputSourceFile,
					FileID:    &fid,
					Filename:  art.filename,
					Size:      art.size,
					SHA256:    art.sha256,
					MediaType: art.mediaType,
					Platform:  art.platform,
					Metadata:  models.JSONMap(maps.Clone(art.metadata)),
				})
			} else {
				rootInputs = append(rootInputs, models.BuildInputSnapshot{
					Key:        n.ID,
					Source:     protocol.BuildInputSourceBuild,
					BuildID:    art.buildID,
					ModuleName: art.factory,
					Target:     art.target,
					Filename:   art.filename,
					Size:       art.size,
					SHA256:     art.sha256,
					MediaType:  art.mediaType,
					Format:     art.format,
					Platform:   art.platform,
					Traits:     slices.Clone(art.traits),
				})
				addUniqueUUID(&rootInputBuildIDs, art.buildID)
			}
		case models.RecipeNodeKindMinion:
			mbID := minionNodeIDs[id]
			rootInputs = append(rootInputs, models.BuildInputSnapshot{
				Key:         n.ID,
				Source:      protocol.BuildInputSourceBuild,
				BuildID:     mbID,
				Description: description,
				ModuleName:  n.ModuleName,
				Target:      n.Target,
				Platform:    resolvedPlatforms[id],
			})
			addUniqueUUID(&rootInputBuildIDs, mbID)
		}
	}

	// Build non-secret snapshot of the recipe graph for Build again.
	snapNodes := make([]models.BuildRecipeNode, len(nodes))
	for i, n := range nodes {
		cp := n
		if sc := vg.Schemas[n.ModuleName]; sc != nil {
			if t, ok := sc.Target(n.Target); ok {
				cp.Values = stripSecretNodeValues(sc, t, resolvedPlatforms[n.ID], bundleOrMinionValues(n, bundlePlans, minionBuildInputs))
			}
		}
		snapNodes[i] = cp
	}
	snapEdges := make([]models.BuildRecipeEdge, len(edges))
	for i, e := range edges {
		cp := e
		if fn := edgeFileNames[e.ID]; fn != "" {
			cp.FileName = fn
		}
		snapEdges[i] = cp
	}

	stepReports := map[string]models.BuildStepReport{}
	for nodeID := range minionNodeIDs {
		stepReports[minionPlanSteps[nodeID]] = models.BuildStepReport{
			StartedAt: now,
			Message:   "Waiting for minion build",
		}
	}

	sinkBuild := &models.Build{
		BuildID:         sinkBuildID,
		OperationID:     op,
		ModuleName:      sinkNode.ModuleName,
		Description:     description,
		PinnedInstance:  sinkPlan.pinnedInstance,
		PinnedDev:       sinkPlan.pinnedDev,
		Target:          sinkNode.Target,
		Kind:            protocol.BuildKindBundle,
		Platform:        sinkPlan.platform,
		SchemaVersion:   sinkSchema.Version,
		Values:          models.JSONMap(maps.Clone(sinkPlan.values)),
		Inputs:          rootInputs,
		InputBuildIDs:   rootInputBuildIDs,
		FileIDs:         allSinkFileIDs,
		CredentialIDs:   allSinkCredIDs,
		CredentialRevs:  allSinkCredRevs,
		Connections:     models.BuildConnections{Items: []protocol.BuildConnection{}},
		RecipeManaged:   true,
		RecipeSnapshot:  &models.BuildRecipeSnapshot{RecipeID: recipeID, RecipeName: recipeName, Nodes: snapNodes, Edges: snapEdges},
		State:           models.BuildStateBuilding,
		Instance:        recipeVirtualInstance,
		LeaseUntil:      &leaseUntil,
		Deadline:        now.Add(s.cfg.Timeout * time.Duration(max(1, execStepCount))),
		ArtifactMaxSize: s.cfg.ArtifactMaxSize,
		Plan:            planSteps,
		StepReports:     stepReports,
		CreatedBy:       in.Actor,
		CreatedAt:       now,
		StartedAt:       &now,
	}
	sinkBuild.SearchText = models.BuildSearchText(sinkBuild)

	if err := s.repos.Builds.Insert(ctx, sinkBuild); err != nil {
		rollbackMinions()
		return nil, fmt.Errorf("store recipe bundle build: %w", err)
	}

	nodeStates := make(map[string]recipeNodeStatus, len(nodes))
	remaining := make(map[string]int, len(nodes))
	for _, id := range vg.NodeOrder {
		switch vg.Nodes[id].Kind {
		case models.RecipeNodeKindInput:
			nodeStates[id] = recipeNodeDone
		case models.RecipeNodeKindMinion:
			nodeStates[id] = recipeNodeRunning
		default:
			nodeStates[id] = recipeNodePending
			if id != vg.SinkNodeID {
				remaining[id] = len(vg.Outgoing[id])
			}
		}
	}

	run := &recipeRun{
		opID:               op,
		sinkBuildID:        sinkBuildID,
		actor:              in.Actor,
		graph:              vg,
		edgeFileNames:      edgeFileNames,
		nodeState:          nodeStates,
		artifacts:          initialArtifacts,
		minionNodes:        minionNodeIDs,
		minionPlanStep:     minionPlanSteps,
		bundlePlans:        bundlePlans,
		activeBundleSteps:  map[string]*recipeStepExec{},
		stagingKeys:        map[string]string{},
		remainingConsumers: remaining,
	}
	s.recipeRuns.Store(sinkBuildID, run)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		actx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.advanceRecipe(actx, run)
	}()
	s.wake()

	return &RunRecipeResult{
		BundleBuild:  sinkBuild,
		MinionBuilds: minionBuilds,
	}, nil
}

func bundleOrMinionValues(n models.BuildRecipeNode, bPlans map[string]recipeBundleNodePlan, mInputs map[string]BuildInput) map[string]any {
	if bp, ok := bPlans[n.ID]; ok {
		return bp.values
	}
	if mi, ok := mInputs[n.ID]; ok {
		return mi.Values
	}
	return map[string]any(n.Values)
}

func stripSecretNodeValues(sc *protocol.BuildSchema, t protocol.BuildTarget, plat string, vals map[string]any) models.JSONMap {
	if len(vals) == 0 {
		return nil
	}
	fields := sc.PlatformFields(t, plat)
	drop := map[string]bool{}
	for _, f := range fields {
		switch f.Type {
		case protocol.FieldSecret, protocol.FieldFile, protocol.FieldCredential, protocol.FieldCredentialList:
			drop[f.Key] = true
		}
	}
	out := models.JSONMap{}
	for k, v := range vals {
		if !drop[k] {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func mergeNodeValues(fixed models.JSONMap, runVals map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range fixed {
		out[k] = v
	}
	for k, v := range compact(runVals) {
		out[k] = v
	}
	return compact(out)
}

func truncateRunes(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes])
}

func (s *Service) validateRecipeExternalInput(
	ctx context.Context,
	op uuid.UUID,
	n models.BuildRecipeNode,
	item InputItem,
	vg *ValidatedRecipeGraph,
	probs problems,
	place string,
) (*resolvedNodeArtifact, error) {
	bidStr := strings.TrimSpace(item.BuildID)
	fidStr := strings.TrimSpace(item.FileID)
	overrideName := strings.TrimSpace(item.Filename)
	if (bidStr == "") == (fidStr == "") {
		probs.add(place, "provide either a build ID or a file ID")
		return nil, nil
	}
	if overrideName != "" && !isValidPlainFilename(overrideName) {
		probs.add(place+".filename", "must be a plain filename without path separators")
		return nil, nil
	}

	if fidStr != "" {
		if !n.AllowFiles {
			probs.add(place, "input slot %q only accepts Logos builds, not raw uploaded files", cmp.Or(n.Label, n.ID))
			return nil, nil
		}
		fid, ferr := uuid.Parse(fidStr)
		if ferr != nil {
			probs.add(place, "invalid file ID %q", fidStr)
			return nil, nil //nolint:nilerr // validation problem recorded in probs
		}
		f, err := s.file(ctx, op, fid)
		if errors.Is(err, ErrFileNotFound) {
			probs.add(place, "uploaded build file %s not found", fidStr)
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		plat := cmp.Or(strings.TrimSpace(item.Platform), "any/any")
		effectiveName := cmp.Or(overrideName, f.Name)
		rawMeta := compact(item.Metadata)
		resolvedMeta := maps.Clone(rawMeta)
		if resolvedMeta == nil {
			resolvedMeta = map[string]any{}
		}
		if nodeAcc := n.Accepts.Protocol(); nodeAcc != nil && len(nodeAcc.Platforms) > 0 {
			pa := &protocol.ArtifactAccepts{Platforms: nodeAcc.Platforms}
			if err := pa.Matches(protocol.BuildArtifact{Platform: plat}); err != nil {
				probs.add(place+".platform", "platform %q not accepted by input slot %q", plat, cmp.Or(n.Label, n.ID))
			}
		}

		// Validate against every downstream slot wired from this input node.
		for _, e := range vg.Outgoing[n.ID] {
			dst := vg.Nodes[e.TargetNodeID]
			sc := vg.Schemas[dst.ModuleName]
			if sc == nil {
				continue
			}
			t, ok := sc.Target(dst.Target)
			if !ok {
				continue
			}
			for _, slot := range t.Inputs {
				if slot.Key != e.TargetSlot {
					continue
				}
				if !slot.AllowFiles {
					probs.add(place, "downstream slot %s.%s does not accept raw uploaded files", dst.Target, slot.Key)
					continue
				}
				slotName := effectiveName
				if ov := strings.TrimSpace(e.FileName); ov != "" && !e.AskFileName {
					slotName = ov
				}
				if verr := protocol.ValidateFile(protocol.FieldSpec{
					Key:     slot.Key,
					Type:    protocol.FieldFile,
					Accept:  slot.AcceptFiles,
					MaxSize: slot.MaxFileSize,
				}, protocol.BuildFile{Name: slotName, Size: f.Size, MediaType: f.MediaType}); verr != nil {
					probs.add(place, "%s.%s: %s", dst.Target, slot.Key, verr.Error())
				}
				if len(slot.FileMetadata) > 0 {
					slotMeta := maps.Clone(rawMeta)
					metaProbs := protocol.ValidateFieldValues(slot.FileMetadata, slotMeta)
					for mk, msg := range metaProbs {
						probs.add(place+".metadata."+mk, "%s", msg)
					}
					if len(metaProbs) == 0 {
						maps.Copy(resolvedMeta, protocol.ResolveFieldValues(slot.FileMetadata, slotMeta))
					}
				}
				if slot.Accepts != nil && len(slot.Accepts.Platforms) > 0 {
					pa := &protocol.ArtifactAccepts{Platforms: slot.Accepts.Platforms}
					if err := pa.Matches(protocol.BuildArtifact{Platform: plat}); err != nil {
						probs.add(place+".platform", "platform %q not accepted by %s.%s", plat, dst.Target, slot.Key)
					}
				}
			}
		}
		return &resolvedNodeArtifact{
			source:    protocol.BuildInputSourceFile,
			fileID:    f.FileID,
			filename:  effectiveName,
			size:      f.Size,
			sha256:    f.SHA256,
			mediaType: f.MediaType,
			platform:  plat,
			metadata:  resolvedMeta,
			objectKey: f.ObjectKey,
			isRoot:    true,
		}, nil
	}

	bid, berr := uuid.Parse(bidStr)
	if berr != nil {
		probs.add(place, "invalid build ID %q", bidStr)
		return nil, nil //nolint:nilerr // validation problem recorded in probs
	}
	src, err := s.repos.Builds.FindByBuildID(ctx, bid)
	if repository.IsNotFound(err) || (err == nil && src.OperationID != op) {
		probs.add(place, "no such build in this operation")
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if src.State != models.BuildStateSucceeded || src.Artifact == nil || src.Artifact.Deleted {
		probs.add(place, "input build %s has no available artifact", bidStr)
		return nil, nil
	}
	protoArt := s.artifactDescriptorOf(ctx, src)
	if nodeAcc := n.Accepts.Protocol(); nodeAcc != nil {
		if err := nodeAcc.Matches(protoArt); err != nil {
			probs.add(place, "build %s not accepted by input slot %q: %s", bidStr, cmp.Or(n.Label, n.ID), err.Error())
		}
	}
	for _, e := range vg.Outgoing[n.ID] {
		dst := vg.Nodes[e.TargetNodeID]
		sc := vg.Schemas[dst.ModuleName]
		if sc == nil {
			continue
		}
		t, ok := sc.Target(dst.Target)
		if !ok {
			continue
		}
		for _, slot := range t.Inputs {
			if slot.Key == e.TargetSlot && slot.Accepts != nil {
				if err := slot.Accepts.Matches(protoArt); err != nil {
					probs.add(place, "build %s not accepted by %s.%s: %s", bidStr, dst.Target, slot.Key, err.Error())
				}
			}
		}
	}
	return &resolvedNodeArtifact{
		source:    protocol.BuildInputSourceBuild,
		buildID:   src.BuildID,
		factory:   src.ModuleName,
		target:    src.Target,
		filename:  cmp.Or(overrideName, protoArt.Filename),
		size:      protoArt.Size,
		sha256:    protoArt.SHA256,
		mediaType: protoArt.MediaType,
		format:    protoArt.Format,
		platform:  protoArt.Platform,
		traits:    slices.Clone(protoArt.Traits),
		metadata:  maps.Clone(protoArt.Metadata),
		objectKey: src.Artifact.ObjectKey,
		isRoot:    true,
	}, nil
}

func (s *Service) resolveRecipeBundleSchema(
	ctx context.Context,
	moduleName string,
	defaultSchema *protocol.BuildSchema,
	pinned string,
	probs problems,
	place string,
) (*protocol.BuildSchema, bool, error) {
	if pinned != "" {
		inst, err := s.runningInstance(ctx, moduleName, pinned)
		if err != nil {
			return nil, false, err
		}
		if inst == nil {
			probs.add(place+".instance", "no %q instance %s runs", moduleName, pinned)
			return nil, false, nil
		}
		cp := inst.Build.BuildSchema
		return &cp, inst.Dev, nil
	}
	if defaultSchema == nil {
		probs.add(place+".moduleName", "no %q factory has declared a build schema", moduleName)
		return nil, false, nil
	}
	all, err := s.instances(ctx, moduleName, defaultSchema.Version)
	if err != nil {
		return nil, false, err
	}
	if len(auto(all)) == 0 {
		probs.add(place+".moduleName", "no running %q factory instance is available", moduleName)
		return nil, false, nil
	}
	return defaultSchema, false, nil
}

func (s *Service) preflightBundleNode(
	ctx context.Context,
	op uuid.UUID,
	sc *protocol.BuildSchema,
	target protocol.BuildTarget,
	platform string,
	values map[string]any,
	probs problems,
	place string,
) (map[string]any, []uuid.UUID, []uuid.UUID, map[string]int64, error) {
	if platform == "" || !target.HasPlatform(platform) {
		return values, nil, nil, nil, nil
	}
	for k, reason := range sc.OffPlatformValues(target, platform, values) {
		probs.add(place+".values."+k, "%s", reason)
	}
	fields := sc.PlatformFields(target, platform)
	files := map[uuid.UUID]bool{}
	creds := map[uuid.UUID]bool{}
	if err := s.checkValues(ctx, op, place+".values.", fields, values, probs, files, creds); err != nil {
		return nil, nil, nil, nil, err
	}
	filled := protocol.ResolveFieldValues(fields, values)
	fileIDs := slices.SortedFunc(maps.Keys(files), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	credIDs := slices.SortedFunc(maps.Keys(creds), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	var credRevs map[string]int64
	if len(credIDs) > 0 && s.creds != nil {
		_, revs, cerr := s.creds.Resolve(ctx, op, credIDs)
		if cerr != nil {
			probs.add(place+".values", "%s", cerr.Error())
		} else {
			credRevs = revs
		}
	}
	return filled, fileIDs, credIDs, credRevs, nil
}

// advanceRecipe checks root minion completions and dispatches any bundle nodes
// whose upstream dependencies have all completed.
func (s *Service) advanceRecipe(ctx context.Context, run *recipeRun) {
	run.mu.Lock()
	if run.finished {
		run.mu.Unlock()
		return
	}

	// 1. Poll any running root minion builds.
	var failedCode, failedMsg string
	for nodeID, mbID := range run.minionNodes {
		if run.nodeState[nodeID] != recipeNodeRunning {
			continue
		}
		mb, err := s.repos.Builds.FindByBuildID(ctx, mbID)
		if err != nil {
			if repository.IsNotFound(err) {
				failedCode, failedMsg = models.BuildErrorInputs, fmt.Sprintf("minion build %s was deleted during recipe run", mbID)
				break
			}
			continue
		}
		switch mb.State {
		case models.BuildStateFailed:
			code, msg := "minion_failed", "minion build failed"
			if mb.Error != nil {
				code, msg = mb.Error.Code, mb.Error.Message
			}
			failedCode, failedMsg = code, fmt.Sprintf("minion step %q failed: %s", nodeID, msg)
		case models.BuildStateCancelled:
			failedCode, failedMsg = "cancelled", fmt.Sprintf("minion step %q was cancelled", nodeID)
		case models.BuildStateSucceeded:
			if mb.Artifact == nil || mb.Artifact.Deleted {
				failedCode, failedMsg = models.BuildErrorInputs, fmt.Sprintf("minion step %q produced no artifact", nodeID)
				break
			}
			desc := s.artifactDescriptorOf(ctx, mb)
			run.artifacts[nodeID] = resolvedNodeArtifact{
				source:    protocol.BuildInputSourceBuild,
				buildID:   mb.BuildID,
				factory:   mb.ModuleName,
				target:    mb.Target,
				filename:  desc.Filename,
				size:      desc.Size,
				sha256:    desc.SHA256,
				mediaType: desc.MediaType,
				format:    desc.Format,
				platform:  desc.Platform,
				traits:    slices.Clone(desc.Traits),
				metadata:  maps.Clone(desc.Metadata),
				objectKey: mb.Artifact.ObjectKey,
				isRoot:    true,
			}
			run.nodeState[nodeID] = recipeNodeDone
			if len(mb.Warnings) > 0 {
				run.warnings = append(run.warnings, mb.Warnings...)
			}
			if stepID := run.minionPlanStep[nodeID]; stepID != "" {
				_, _ = s.repos.Builds.ReportStep(ctx, run.sinkBuildID, recipeVirtualInstance, stepID, "Minion build completed", s.now())
			}
		}
		if failedCode != "" {
			break
		}
	}

	if failedCode != "" {
		run.mu.Unlock()
		s.failRecipeRun(ctx, run, failedCode, failedMsg)
		return
	}

	// 2. Find bundle nodes whose upstream dependencies are all done and not yet started.
	var readyPlans []recipeBundleNodePlan
	for _, id := range run.graph.NodeOrder {
		if run.graph.Nodes[id].Kind != models.RecipeNodeKindBundle || run.nodeState[id] != recipeNodePending {
			continue
		}
		allUpDone := true
		for _, e := range run.graph.Incoming[id] {
			if run.nodeState[e.SourceNodeID] != recipeNodeDone {
				allUpDone = false
				break
			}
		}
		if !allUpDone {
			continue
		}
		readyPlans = append(readyPlans, run.bundlePlans[id])
	}
	run.mu.Unlock()

	for _, bp := range readyPlans {
		s.dispatchRecipeBundleStep(ctx, run, bp)
	}
}

func (s *Service) dispatchRecipeBundleStep(ctx context.Context, run *recipeRun, bp recipeBundleNodePlan) {
	run.mu.Lock()
	if run.finished || run.nodeState[bp.node.ID] != recipeNodePending {
		run.mu.Unlock()
		return
	}

	// Pass 2: Dynamic runtime compatibility check against actual upstream emitted artifacts!
	sc := bp.schema
	if sc == nil {
		sc = run.graph.Schemas[bp.node.ModuleName]
	}
	target, ok := sc.Target(bp.node.Target)
	if !ok {
		run.mu.Unlock()
		s.failRecipeRun(ctx, run, models.BuildErrorSchemaChanged, fmt.Sprintf("target %q is no longer declared on %q", bp.node.Target, bp.node.ModuleName))
		return
	}
	slotSpecs := map[string]protocol.BuildInput{}
	for _, sl := range target.Inputs {
		slotSpecs[sl.Key] = sl
	}

	stepBuildID := uuid.New()
	now := s.now()
	deadline := now.Add(s.cfg.Timeout)
	expires := deadline.Add(time.Minute)

	reqInputs := map[string][]string{}
	reqInputArtifacts := map[string]protocol.BuildInputArtifact{}
	stepInputsMap := map[uuid.UUID]string{}
	edgeInputIDs := map[string]uuid.UUID{}
	slotFilenames := map[string]map[string]bool{}

	for _, e := range run.graph.Incoming[bp.node.ID] {
		slot, exists := slotSpecs[e.TargetSlot]
		if !exists {
			run.mu.Unlock()
			s.failRecipeRun(ctx, run, models.BuildErrorInputs, fmt.Sprintf("%s: unknown slot %q", bp.label, e.TargetSlot))
			return
		}
		upArt := run.artifacts[e.SourceNodeID]
		if upArt.source == protocol.BuildInputSourceBuild && slot.Accepts != nil {
			checkArt := protocol.BuildArtifact{
				Filename:  upArt.filename,
				Size:      upArt.size,
				SHA256:    upArt.sha256,
				MediaType: upArt.mediaType,
				Format:    upArt.format,
				Platform:  upArt.platform,
				Traits:    upArt.traits,
				Metadata:  upArt.metadata,
			}
			if err := slot.Accepts.Matches(checkArt); err != nil {
				run.mu.Unlock()
				s.failRecipeRun(ctx, run, models.BuildErrorInputs, fmt.Sprintf("%s slot %q rejected upstream artifact: %s", bp.label, slot.Key, err.Error()))
				return
			}
		}

		finalFilename := upArt.filename
		if ov := run.edgeFileNames[e.ID]; ov != "" {
			finalFilename = ov
		}
		if slotFilenames[slot.Key] == nil {
			slotFilenames[slot.Key] = map[string]bool{}
		}
		if slotFilenames[slot.Key][finalFilename] {
			run.mu.Unlock()
			s.failRecipeRun(ctx, run, models.BuildErrorInputs, fmt.Sprintf("%s slot %q received duplicate filename %q", bp.label, slot.Key, finalFilename))
			return
		}
		slotFilenames[slot.Key][finalFilename] = true

		virtualInputID := uuid.New()
		vStr := virtualInputID.String()
		edgeInputIDs[e.ID] = virtualInputID
		stepInputsMap[virtualInputID] = upArt.objectKey
		reqInputs[slot.Key] = append(reqInputs[slot.Key], vStr)

		inArt := protocol.BuildInputArtifact{
			Filename:  finalFilename,
			Size:      upArt.size,
			SHA256:    upArt.sha256,
			MediaType: upArt.mediaType,
			Format:    upArt.format,
			Platform:  upArt.platform,
			Traits:    slices.Clone(upArt.traits),
			Metadata:  maps.Clone(upArt.metadata),
			URL:       s.links.Sign(InputPath(stepBuildID, virtualInputID), expires),
		}
		if upArt.source == protocol.BuildInputSourceFile {
			inArt.Source = protocol.BuildInputSourceFile
			inArt.FileID = vStr
		} else {
			inArt.Source = protocol.BuildInputSourceBuild
			inArt.BuildID = vStr
			inArt.Factory = cmp.Or(upArt.factory, bp.node.ModuleName)
			inArt.Target = cmp.Or(upArt.target, "step")
		}
		reqInputArtifacts[vStr] = inArt
	}

	outKey := recipeStagingKey(run.sinkBuildID, bp.node.ID)
	if bp.isSink {
		outKey = artifactKey(run.opID, run.sinkBuildID)
	} else {
		run.stagingKeys[bp.node.ID] = outKey
	}

	stepExec := &recipeStepExec{
		run:          run,
		nodeID:       bp.node.ID,
		stepBuildID:  stepBuildID,
		plan:         bp,
		edgeInputIDs: edgeInputIDs,
		inputs:       stepInputsMap,
		outputKey:    outKey,
		deadline:     deadline,
		maxSize:      s.cfg.ArtifactMaxSize,
		state:        models.BuildStateQueued,
		offering:     true,
		seenLogSeqs:  map[int64]bool{},
	}
	run.activeBundleSteps[bp.node.ID] = stepExec
	run.nodeState[bp.node.ID] = recipeNodeRunning
	run.mu.Unlock()

	_, _ = s.repos.Builds.ReportStep(ctx, run.sinkBuildID, recipeVirtualInstance, bp.planStepID, "Waiting for factory", now)
	s.recipeSteps.Store(stepBuildID, stepExec)
	s.tryOfferRecipeStep(ctx, stepExec, reqInputs, reqInputArtifacts, expires)
}

func (s *Service) tryOfferRecipeStep(
	ctx context.Context,
	step *recipeStepExec,
	reqInputs map[string][]string,
	reqInputArtifacts map[string]protocol.BuildInputArtifact,
	expires time.Time,
) {
	defer func() {
		step.mu.Lock()
		step.offering = false
		step.mu.Unlock()
	}()
	run := step.run
	bp := step.plan

	sc := bp.schema
	if sc == nil {
		sc = run.graph.Schemas[bp.node.ModuleName]
	}
	targetSchemaVer := bp.node.SchemaVersion
	if sc != nil && sc.Version > 0 {
		targetSchemaVer = sc.Version
	}

	var insts []models.Module
	if bp.pinnedInstance != "" {
		inst, err := s.runningInstance(ctx, bp.node.ModuleName, bp.pinnedInstance)
		if err != nil {
			s.logger.Warn("lookup pinned instance for recipe step", zap.String("module", bp.node.ModuleName), zap.Error(err))
			return
		}
		if inst != nil {
			insts = []models.Module{*inst}
			targetSchemaVer = inst.Build.Version
		}
	} else {
		all, err := s.instances(ctx, bp.node.ModuleName, targetSchemaVer)
		if err != nil {
			s.logger.Warn("list instances for recipe step", zap.String("module", bp.node.ModuleName), zap.Error(err))
			return
		}
		insts = auto(all)
	}
	if len(insts) == 0 {
		schema, serr := s.schema(ctx, bp.node.ModuleName)
		if serr == nil && bp.pinnedInstance == "" && schema != nil && targetSchemaVer > 0 && schema.Version != targetSchemaVer {
			s.failRecipeRun(ctx, run, models.BuildErrorSchemaChanged, fmt.Sprintf("factory %q changed schema version during recipe run", bp.node.ModuleName))
		}
		// Otherwise stay QUEUED in step.state so tickRecipes retries on next Tick.
		return
	}

	req := protocol.BuildRequest{
		BuildID:        step.stepBuildID.String(),
		SchemaVersion:  targetSchemaVer,
		Target:         bp.node.Target,
		Platform:       bp.platform,
		Values:         maps.Clone(bp.values),
		Inputs:         reqInputs,
		InputArtifacts: reqInputArtifacts,
		Artifact: protocol.ArtifactUpload{
			UploadURL: s.links.Sign(ArtifactPath(step.stepBuildID), expires),
			MaxSize:   s.cfg.ArtifactMaxSize,
		},
		Deadline: step.deadline,
		Actor:    run.actor.Protocol(),
	}
	if len(bp.fileIDs) > 0 {
		req.Files = make(map[string]protocol.BuildFile, len(bp.fileIDs))
		for _, fid := range bp.fileIDs {
			f, ferr := s.file(ctx, run.opID, fid)
			if ferr != nil {
				s.failRecipeRun(ctx, run, models.BuildErrorInputs, fmt.Sprintf("%s: build file %s unavailable", bp.label, fid))
				return
			}
			pf := f.Protocol()
			pf.URL = s.links.Sign(FilePath(step.stepBuildID, f.FileID), expires)
			req.Files[pf.ID] = pf
		}
	}
	if len(bp.credIDs) > 0 {
		if s.creds == nil {
			s.failRecipeRun(ctx, run, models.BuildErrorCredentials, "core resolves no credentials here")
			return
		}
		creds, revs, cerr := s.creds.Resolve(ctx, run.opID, bp.credIDs)
		if cerr != nil {
			s.failRecipeRun(ctx, run, models.BuildErrorCredentials, cerr.Error())
			return
		}
		req.Credentials = creds
		if len(revs) > 0 {
			_ = s.repos.Builds.SetCredentialRevs(ctx, run.sinkBuildID, revs)
		}
	}

	var why []string
	missed := false
	start := int(s.next.Add(1))
	for i := range insts {
		inst := insts[(start+i)%len(insts)]
		instSchema := inst.Build.BuildSchema
		fitted, reason, ferr := s.fitRequest(ctx, req, instSchema)
		if ferr != nil {
			why = append(why, inst.Instance+": "+ferr.Error())
			continue
		}
		if reason != "" {
			why = append(why, inst.Instance+": "+reason)
			continue
		}
		schemaID, kerr := s.registry.KeepBuildSchema(ctx, bp.node.ModuleName, instSchema)
		if kerr != nil {
			missed = true
			continue
		}
		payload, merr := json.Marshal(fitted)
		if merr != nil {
			continue
		}

		step.mu.Lock()
		if step.state != models.BuildStateQueued {
			step.mu.Unlock()
			return
		}
		step.state = models.BuildStateBuilding
		step.instance = inst.Instance
		step.factoryVersion = inst.Version
		step.schemaID = schemaID
		step.requestJSON = string(payload)
		step.mu.Unlock()

		rep, rerr := s.rpc.Call(ctx, inst.RPCQueue, protocol.TypeFactoryBuild, json.RawMessage(payload), s.cfg.CallTimeout)
		if rerr != nil {
			step.mu.Lock()
			if step.state == models.BuildStateBuilding && step.result == nil {
				step.state = models.BuildStateQueued
				step.instance = ""
			}
			step.mu.Unlock()
			missed = true
			continue
		}
		if rep.Status != protocol.StatusOK {
			code, msg := protocol.CodeInternalError, "no reason given"
			if rep.Error != nil {
				code, msg = rep.Error.Code, rep.Error.Message
			}
			step.mu.Lock()
			if step.state == models.BuildStateBuilding && step.result == nil {
				step.state = models.BuildStateQueued
				step.instance = ""
			}
			step.mu.Unlock()
			if code == protocol.CodeBusy {
				missed = true
				continue
			}
			why = append(why, fmt.Sprintf("%s refused it: %s: %s", inst.Instance, code, msg))
			continue
		}
		var accepted protocol.BuildReply
		if json.Unmarshal(rep.Payload, &accepted) != nil || !accepted.Accepted || accepted.BuildID != step.stepBuildID.String() {
			step.mu.Lock()
			if step.state == models.BuildStateBuilding && step.result == nil {
				step.state = models.BuildStateQueued
				step.instance = ""
			}
			step.mu.Unlock()
			missed = true
			continue
		}

		_, _ = s.repos.Builds.ReportStep(ctx, run.sinkBuildID, recipeVirtualInstance, bp.planStepID, "", s.now())
		s.appendRecipeHeaderLog(ctx, step)
		return
	}

	if len(why) > 0 && !missed {
		s.failRecipeRun(ctx, run, models.BuildErrorRefused, fmt.Sprintf("%s refused: %s", bp.label, strings.Join(why, "; ")))
	}
}

func (s *Service) appendRecipeHeaderLog(ctx context.Context, step *recipeStepExec) {
	step.mu.Lock()
	if step.headerLogged {
		step.mu.Unlock()
		return
	}
	step.headerLogged = true
	step.mu.Unlock()

	header := fmt.Sprintf("=== [%d/%d] %s ===", step.plan.stepIndex, step.plan.totalSteps, step.plan.label)
	now := s.now()
	seq := step.run.logSeq.Add(1)
	chunk := &models.BuildLogChunk{
		BuildID:     step.run.sinkBuildID,
		OperationID: step.run.opID,
		Seq:         seq,
		ReceivedAt:  now,
		Bytes:       int64(len(header)),
		Lines: []models.BuildLogLine{
			{Step: step.plan.planStepID, At: now, Text: header},
		},
	}
	s.appendAndTrimLogChunk(ctx, chunk, recipeVirtualInstance)
}

func (s *Service) recipeStep(buildID uuid.UUID) *recipeStepExec {
	v, ok := s.recipeSteps.Load(buildID)
	if !ok {
		return nil
	}
	step, _ := v.(*recipeStepExec)
	if step == nil {
		return nil
	}
	step.run.mu.Lock()
	done := step.run.finished
	step.run.mu.Unlock()
	if done {
		return nil
	}
	return step
}

// --- Transfer & RPC callbacks for active recipe steps ------------------------

func (s *Service) recipeFactoryFile(ctx context.Context, step *recipeStepExec, file uuid.UUID) (io.ReadCloser, *models.BuildFile, error) {
	if !slices.Contains(step.plan.fileIDs, file) {
		return nil, nil, ErrTransferNotFound
	}
	f, err := s.file(ctx, step.run.opID, file)
	if errors.Is(err, ErrFileNotFound) {
		return nil, nil, ErrTransferNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	r, _, err := s.store.Get(ctx, f.ObjectKey)
	if err != nil {
		return nil, nil, fmt.Errorf("open recipe step file: %w", err)
	}
	return r, f, nil
}

func (s *Service) recipeFactoryInput(ctx context.Context, step *recipeStepExec, inputID uuid.UUID) (io.ReadCloser, *models.BuildArtifact, error) {
	step.mu.Lock()
	key, ok := step.inputs[inputID]
	state := step.state
	step.mu.Unlock()
	if state == models.BuildStateCancelled {
		return nil, nil, ErrBuildEnded
	}
	if !ok || key == "" {
		return nil, nil, ErrTransferNotFound
	}
	r, info, err := s.store.Get(ctx, key)
	if err != nil {
		if blob.IsNotFound(err) {
			return nil, nil, ErrTransferNotFound
		}
		return nil, nil, fmt.Errorf("open recipe step input: %w", err)
	}
	return r, &models.BuildArtifact{Size: info.ContentLength}, nil
}

func (s *Service) recipeFactoryArtifact(ctx context.Context, step *recipeStepExec, body io.Reader, size int64, contentType string) error {
	if size < 0 {
		return ErrLengthRequired
	}
	if size > step.maxSize {
		return &ArtifactTooLargeError{Size: size, Limit: step.maxSize}
	}
	if err := s.store.Put(ctx, step.outputKey, body, size, contentType); err != nil {
		return fmt.Errorf("store recipe step artifact: %w", err)
	}
	step.run.mu.Lock()
	done := step.run.finished
	step.run.mu.Unlock()
	if done {
		_ = s.store.Delete(context.WithoutCancel(ctx), step.outputKey)
		return ErrBuildEnded
	}
	return nil
}

func (s *Service) handleRecipeProgress(ctx context.Context, step *recipeStepExec, instance string, p protocol.BuildProgress) (any, error) {
	step.mu.Lock()
	ok := step.state == models.BuildStateBuilding && step.instance == instance
	step.mu.Unlock()
	if !ok {
		return nil, notWaiting(p.BuildID, instance)
	}
	msg := p.Message
	if msg == "" {
		msg = p.Step
	}
	_, _ = s.repos.Builds.ReportStep(ctx, step.run.sinkBuildID, recipeVirtualInstance, step.plan.planStepID, msg, s.now())
	return protocol.BuildProgressReply{BuildID: p.BuildID, Ack: true}, nil
}

func (s *Service) handleRecipeLog(ctx context.Context, step *recipeStepExec, instance string, c protocol.BuildLogChunk) (any, error) {
	step.mu.Lock()
	if step.state != models.BuildStateBuilding || step.instance != instance {
		step.mu.Unlock()
		return nil, notWaiting(c.BuildID, instance)
	}
	if step.seenLogSeqs[c.Seq] {
		step.mu.Unlock()
		return protocol.BuildLogReply{BuildID: c.BuildID, Seq: c.Seq, Ack: true}, nil
	}
	step.seenLogSeqs[c.Seq] = true
	step.mu.Unlock()

	s.appendRecipeHeaderLog(ctx, step)
	seq := step.run.logSeq.Add(1)
	chunk := &models.BuildLogChunk{
		BuildID:     step.run.sinkBuildID,
		OperationID: step.run.opID,
		Seq:         seq,
		Dropped:     c.Dropped,
		ReceivedAt:  s.now(),
		Lines:       make([]models.BuildLogLine, len(c.Lines)),
	}
	for i, l := range c.Lines {
		chunk.Lines[i] = models.BuildLogLine{Step: step.plan.planStepID, At: l.At, Text: l.Text}
		chunk.Bytes += int64(len(l.Text))
	}
	s.appendAndTrimLogChunk(ctx, chunk, recipeVirtualInstance)
	return protocol.BuildLogReply{BuildID: c.BuildID, Seq: c.Seq, Ack: true}, nil
}

func (s *Service) handleRecipeResult(ctx context.Context, step *recipeStepExec, instance string, r protocol.BuildResult) (any, error) {
	recorded := protocol.BuildResultReply{BuildID: r.BuildID, Recorded: true}
	step.mu.Lock()
	if step.instance != instance {
		step.mu.Unlock()
		return nil, notWaiting(r.BuildID, instance)
	}
	if step.result != nil {
		step.mu.Unlock()
		return recorded, nil
	}
	if step.state != models.BuildStateBuilding {
		step.mu.Unlock()
		return nil, notWaiting(r.BuildID, instance)
	}

	if r.Status == protocol.BuildFailed {
		rCopy := r
		step.result = &rCopy
		step.state = "DONE"
		step.mu.Unlock()

		s.appendNonStreamedStepLog(ctx, step, r.Log)
		code, msg := "build_failed", "step failed"
		if r.Error != nil {
			code, msg = r.Error.Code, r.Error.Message
		}
		s.failRecipeRun(ctx, step.run, code, fmt.Sprintf("%s: %s", step.plan.label, msg))
		return recorded, nil
	}

	if r.Artifact.Size > step.maxSize {
		rCopy := r
		step.result = &rCopy
		step.state = "DONE"
		step.mu.Unlock()
		_ = s.store.Delete(ctx, step.outputKey)
		s.failRecipeRun(ctx, step.run, models.BuildErrorArtifactTooLarge,
			fmt.Sprintf("%s reported a %d-byte artifact (limit %d)", step.plan.label, r.Artifact.Size, step.maxSize))
		return recorded, nil
	}

	sc := step.plan.schema
	if sc == nil {
		sc = step.run.graph.Schemas[step.plan.node.ModuleName]
	}
	if sc != nil {
		if verr := protocol.ValidateBuildArtifact(*sc, step.plan.node.Target, step.plan.platform, *r.Artifact); verr != nil {
			step.mu.Unlock()
			_ = s.store.Delete(ctx, step.outputKey)
			return nil, &messaging.RPCError{Code: protocol.CodeValidationFailed, Message: verr.Error()}
		}
	}

	rCopy := r
	step.result = &rCopy
	step.state = "VERIFYING"
	step.mu.Unlock()

	s.appendNonStreamedStepLog(ctx, step, r.Log)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		vctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		s.verifyRecipeStep(vctx, step, rCopy)
	}()
	return recorded, nil
}

func (s *Service) appendNonStreamedStepLog(ctx context.Context, step *recipeStepExec, text string) {
	step.mu.Lock()
	hasStreamed := len(step.seenLogSeqs) > 0
	step.mu.Unlock()
	if hasStreamed || strings.TrimSpace(text) == "" {
		return
	}
	s.appendRecipeHeaderLog(ctx, step)
	now := s.now()
	rawLines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	lines := make([]models.BuildLogLine, 0, len(rawLines))
	var totalBytes int64
	for _, l := range rawLines {
		clean := strings.TrimSuffix(l, "\r")
		lines = append(lines, models.BuildLogLine{Step: step.plan.planStepID, At: now, Text: clean})
		totalBytes += int64(len(clean))
	}
	seq := step.run.logSeq.Add(1)
	chunk := &models.BuildLogChunk{
		BuildID:     step.run.sinkBuildID,
		OperationID: step.run.opID,
		Seq:         seq,
		ReceivedAt:  now,
		Bytes:       totalBytes,
		Lines:       lines,
	}
	s.appendAndTrimLogChunk(ctx, chunk, recipeVirtualInstance)
}

func (s *Service) verifyRecipeStep(ctx context.Context, step *recipeStepExec, r protocol.BuildResult) {
	run := step.run
	size, sum, err := s.digest(ctx, step.outputKey, r.Artifact.Size)
	switch {
	case err != nil:
		_ = s.store.Delete(ctx, step.outputKey)
		s.failRecipeRun(ctx, run, models.BuildErrorArtifactMismatch, fmt.Sprintf("%s: uploaded artifact missing or unreadable", step.plan.label))
		return
	case size != r.Artifact.Size:
		_ = s.store.Delete(ctx, step.outputKey)
		s.failRecipeRun(ctx, run, models.BuildErrorArtifactMismatch, fmt.Sprintf("%s: stored artifact is %d B, factory reported %d B", step.plan.label, size, r.Artifact.Size))
		return
	case sum != r.Artifact.SHA256:
		_ = s.store.Delete(ctx, step.outputKey)
		s.failRecipeRun(ctx, run, models.BuildErrorArtifactMismatch, fmt.Sprintf("%s: stored artifact SHA-256 mismatch", step.plan.label))
		return
	}

	// Build resolved artifact descriptor from target schema + factory result.
	sc := step.plan.schema
	if sc == nil {
		sc = run.graph.Schemas[step.plan.node.ModuleName]
	}
	format := r.Artifact.Format
	plat := cmp.Or(r.Artifact.Platform, step.plan.platform)
	var traits []string
	var secretKeys []string
	if sc != nil {
		if t, ok := sc.Target(step.plan.node.Target); ok {
			format = t.Format
			plat = step.plan.platform
			traits = sc.ResolveArtifactTraits(t, r.Artifact.Traits)
			for _, f := range sc.PlatformMetadata(t, plat) {
				if f.Type == protocol.FieldSecret {
					secretKeys = append(secretKeys, f.Key)
				}
			}
		}
	} else if len(r.Artifact.Traits) > 0 {
		traits = slices.Clone(r.Artifact.Traits)
	}

	step.mu.Lock()
	step.state = "DONE"
	step.mu.Unlock()
	s.recipeSteps.Delete(step.stepBuildID)

	var keysToDelete []string
	run.mu.Lock()
	if run.finished {
		run.mu.Unlock()
		_ = s.store.Delete(context.WithoutCancel(ctx), step.outputKey)
		return
	}
	delete(run.activeBundleSteps, step.nodeID)
	run.nodeState[step.nodeID] = recipeNodeDone
	run.artifacts[step.nodeID] = resolvedNodeArtifact{
		source:    protocol.BuildInputSourceBuild,
		factory:   step.plan.node.ModuleName,
		target:    step.plan.node.Target,
		filename:  r.Artifact.Filename,
		size:      r.Artifact.Size,
		sha256:    r.Artifact.SHA256,
		mediaType: r.Artifact.MediaType,
		format:    format,
		platform:  plat,
		traits:    traits,
		metadata:  maps.Clone(r.Artifact.Metadata),
		objectKey: step.outputKey,
	}
	if len(r.Warnings) > 0 {
		run.warnings = append(run.warnings, r.Warnings...)
	}
	// Release any upstream intermediate staging blobs whose last consumer just finished!
	for _, e := range run.graph.Incoming[step.nodeID] {
		if rem, tracked := run.remainingConsumers[e.SourceNodeID]; tracked {
			rem--
			run.remainingConsumers[e.SourceNodeID] = rem
			if rem <= 0 {
				if key, hasKey := run.stagingKeys[e.SourceNodeID]; hasKey {
					keysToDelete = append(keysToDelete, key)
					delete(run.stagingKeys, e.SourceNodeID)
				}
			}
		}
	}
	isSink := step.plan.isSink
	allWarnings := slices.Clone(run.warnings)
	run.mu.Unlock()

	for _, k := range keysToDelete {
		_ = s.store.Delete(ctx, k)
	}

	if !isSink {
		s.advanceRecipe(ctx, run)
		return
	}

	// Final sink node succeeded — finalize the single sink bundle Build record!
	s.finishRecipeSink(ctx, run, step, r, format, plat, traits, secretKeys, allWarnings)
}

func (s *Service) finishRecipeSink(
	ctx context.Context,
	run *recipeRun,
	sinkStep *recipeStepExec,
	r protocol.BuildResult,
	format, plat string,
	traits, secretKeys, warnings []string,
) {
	run.mu.Lock()
	if run.finished {
		run.mu.Unlock()
		return
	}
	run.finished = true
	var leftoverKeys []string
	for k, key := range run.stagingKeys {
		leftoverKeys = append(leftoverKeys, key)
		delete(run.stagingKeys, k)
	}

	// Refresh root input snapshots so newly-built root minion artifacts show full filename/size/format/traits!
	var rootInputs []models.BuildInputSnapshot
	var rootBuildIDs []uuid.UUID
	for _, id := range run.graph.NodeOrder {
		n := run.graph.Nodes[id]
		switch n.Kind {
		case models.RecipeNodeKindInput, models.RecipeNodeKindMinion:
			art, ok := run.artifacts[id]
			if !ok {
				continue
			}
			if art.source == protocol.BuildInputSourceFile {
				fid := art.fileID
				rootInputs = append(rootInputs, models.BuildInputSnapshot{
					Key:       n.ID,
					Source:    protocol.BuildInputSourceFile,
					FileID:    &fid,
					Filename:  art.filename,
					Size:      art.size,
					SHA256:    art.sha256,
					MediaType: art.mediaType,
					Platform:  art.platform,
					Metadata:  models.JSONMap(maps.Clone(art.metadata)),
				})
			} else {
				rootInputs = append(rootInputs, models.BuildInputSnapshot{
					Key:        n.ID,
					Source:     protocol.BuildInputSourceBuild,
					BuildID:    art.buildID,
					ModuleName: art.factory,
					Target:     art.target,
					Filename:   art.filename,
					Size:       art.size,
					SHA256:     art.sha256,
					MediaType:  art.mediaType,
					Format:     art.format,
					Platform:   art.platform,
					Traits:     slices.Clone(art.traits),
				})
				if art.buildID != uuid.Nil && !slices.Contains(rootBuildIDs, art.buildID) {
					rootBuildIDs = append(rootBuildIDs, art.buildID)
				}
			}
		}
	}
	run.mu.Unlock()

	s.recipeRuns.Delete(run.sinkBuildID)
	for _, k := range leftoverKeys {
		_ = s.store.Delete(ctx, k)
	}

	now := s.now()
	art := &models.BuildArtifact{
		Filename:   r.Artifact.Filename,
		Size:       r.Artifact.Size,
		SHA256:     r.Artifact.SHA256,
		MediaType:  r.Artifact.MediaType,
		Format:     format,
		Platform:   plat,
		Traits:     traits,
		SecretKeys: secretKeys,
		ObjectKey:  sinkStep.outputKey,
	}
	if len(r.Artifact.Metadata) > 0 {
		art.Metadata = models.JSONMap(maps.Clone(r.Artifact.Metadata))
	}

	var searchText string
	if cur, err := s.repos.Builds.FindByBuildID(ctx, run.sinkBuildID); err == nil && cur != nil {
		cur.Artifact = art
		cur.Inputs = rootInputs
		searchText = models.BuildSearchText(cur)
	}

	_, err := s.repos.Builds.Finish(ctx, run.sinkBuildID, []string{models.BuildStateQueued, models.BuildStateBuilding}, repository.BuildOutcome{
		State:          models.BuildStateSucceeded,
		Artifact:       art,
		Warnings:       warnings,
		Instance:       sinkStep.instance,
		FactoryVersion: sinkStep.factoryVersion,
		SchemaID:       sinkStep.schemaID,
		Request:        sinkStep.requestJSON,
		Inputs:         rootInputs,
		InputBuildIDs:  rootBuildIDs,
		ResultReceived: true,
		ResultAt:       &now,
		SearchText:     searchText,
		At:             now,
	})
	if err != nil {
		s.logger.Error("finish recipe sink build", zap.String("build_id", run.sinkBuildID.String()), zap.Error(err))
	}
}

func (s *Service) failRecipeRun(ctx context.Context, run *recipeRun, code, msg string) {
	stepsToCancel, minionsToCancel, stagingToDelete, ok := s.teardownRecipeRun(run)
	if !ok {
		return
	}
	for _, st := range stepsToCancel {
		if st.instance != "" {
			s.cancelOn(st.stepBuildID, st.instance)
		}
	}
	for _, mbID := range minionsToCancel {
		if mb, err := s.repos.Builds.FindByBuildID(ctx, mbID); err == nil && mb != nil && !mb.Finished() {
			_, _ = s.CancelBuild(ctx, mbID.String(), run.actor)
		}
	}
	for _, key := range stagingToDelete {
		_ = s.store.Delete(ctx, key)
	}
	_ = s.store.Delete(ctx, artifactKey(run.opID, run.sinkBuildID))
	_, _ = s.repos.Builds.Finish(ctx, run.sinkBuildID, []string{models.BuildStateQueued, models.BuildStateBuilding}, repository.BuildOutcome{
		State: models.BuildStateFailed,
		Error: &models.BuildError{Code: code, Message: msg},
		At:    s.now(),
	})
}

func (s *Service) cancelRecipeRun(ctx context.Context, sinkBuildID uuid.UUID, actor models.ModuleActor) bool {
	v, ok := s.recipeRuns.Load(sinkBuildID)
	if !ok {
		return false
	}
	run, _ := v.(*recipeRun)
	if run == nil {
		return false
	}
	stepsToCancel, minionsToCancel, stagingToDelete, claimed := s.teardownRecipeRun(run)
	if !claimed {
		return false
	}
	for _, st := range stepsToCancel {
		if st.instance != "" {
			s.cancelOn(st.stepBuildID, st.instance)
		}
	}
	for _, mbID := range minionsToCancel {
		if mb, err := s.repos.Builds.FindByBuildID(ctx, mbID); err == nil && mb != nil && !mb.Finished() {
			_, _ = s.CancelBuild(ctx, mbID.String(), actor)
		}
	}
	for _, key := range stagingToDelete {
		_ = s.store.Delete(ctx, key)
	}
	_ = s.store.Delete(ctx, artifactKey(run.opID, run.sinkBuildID))
	return true
}

func (s *Service) teardownRecipeRun(run *recipeRun) ([]stepCancelTarget, []uuid.UUID, []string, bool) {
	run.mu.Lock()
	if run.finished {
		run.mu.Unlock()
		return nil, nil, nil, false
	}
	run.finished = true
	var steps []*recipeStepExec
	for k, st := range run.activeBundleSteps {
		steps = append(steps, st)
		delete(run.activeBundleSteps, k)
	}
	var minions []uuid.UUID
	for _, mbID := range run.minionNodes {
		minions = append(minions, mbID)
	}
	var keys []string
	for k, key := range run.stagingKeys {
		keys = append(keys, key)
		delete(run.stagingKeys, k)
	}
	run.mu.Unlock()

	s.recipeRuns.Delete(run.sinkBuildID)
	targets := make([]stepCancelTarget, 0, len(steps))
	for _, st := range steps {
		st.mu.Lock()
		inst := st.instance
		st.state = models.BuildStateCancelled
		st.mu.Unlock()
		s.recipeSteps.Delete(st.stepBuildID)
		targets = append(targets, stepCancelTarget{stepBuildID: st.stepBuildID, instance: inst})
	}
	return targets, minions, keys, true
}

// onBuildFinished wakes any active recipe run waiting on a root minion build.
func (s *Service) onBuildFinished(buildID uuid.UUID) {
	s.recipeRuns.Range(func(_, value any) bool {
		run, ok := value.(*recipeRun)
		if !ok || run == nil {
			return true
		}
		run.mu.Lock()
		waiting := false
		if !run.finished {
			for _, mbID := range run.minionNodes {
				if mbID == buildID {
					waiting = true
					break
				}
			}
		}
		run.mu.Unlock()
		if waiting {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			s.advanceRecipe(ctx, run)
			cancel()
		}
		return true
	})
}

// tickRecipes retries queued recipe bundle steps, checks per-step timeouts and
// live factories, renews multi-pod ownership leases, and cleans up orphaned
// RecipeManaged builds after a restart once their lease expires.
func (s *Service) tickRecipes(ctx context.Context, unfinished []models.Build, live map[string]bool) {
	now := s.now()
	for i := range unfinished {
		b := &unfinished[i]
		if !b.RecipeManaged {
			continue
		}
		if _, active := s.recipeRuns.Load(b.BuildID); !active {
			if b.LeaseUntil != nil && now.Before(*b.LeaseUntil) {
				// Owned by another live core replica.
				continue
			}
			// Orphaned across a core restart: clean up staging + partial sink blobs,
			// cancel any still-unfinished recipe-spawned minion builds, and fail cleanly.
			s.cleanRecipeSnapshotBlobs(ctx, b)
			_ = s.store.Delete(ctx, artifactKey(b.OperationID, b.BuildID))
			if b.RecipeSnapshot != nil {
				minionKeys := map[string]bool{}
				for _, n := range b.RecipeSnapshot.Nodes {
					if n.Kind == models.RecipeNodeKindMinion {
						minionKeys[n.ID] = true
					}
				}
				for _, ref := range b.Inputs {
					if minionKeys[ref.Key] && ref.BuildID != uuid.Nil {
						if mb, merr := s.repos.Builds.FindByBuildID(ctx, ref.BuildID); merr == nil && mb != nil && !mb.Finished() {
							_, _ = s.CancelBuild(ctx, ref.BuildID.String(), models.ModuleActor{})
						}
					}
				}
			}
			s.fail(ctx, b, models.BuildErrorFactoryLost, "core restarted while the recipe was running")
		}
	}

	s.recipeRuns.Range(func(_, value any) bool {
		run, ok := value.(*recipeRun)
		if !ok || run == nil {
			return true
		}
		// Renew lease and verify sinkBuild wasn't cancelled or deleted externally.
		stillBuilding, lerr := s.repos.Builds.RenewLease(ctx, run.sinkBuildID, now.Add(recipeLeaseDuration))
		if lerr == nil && !stillBuilding {
			s.cancelRecipeRun(ctx, run.sinkBuildID, models.ModuleActor{})
			return true
		}

		s.advanceRecipe(ctx, run)

		run.mu.Lock()
		if run.finished {
			run.mu.Unlock()
			return true
		}
		var steps []*recipeStepExec
		for _, st := range run.activeBundleSteps {
			steps = append(steps, st)
		}
		run.mu.Unlock()

		for _, st := range steps {
			st.mu.Lock()
			state := st.state
			offering := st.offering
			inst := st.instance
			dl := st.deadline
			st.mu.Unlock()

			if now.After(dl) {
				s.failRecipeRun(ctx, run, models.BuildErrorTimeout, fmt.Sprintf("%s ran out of time", st.plan.label))
				break
			}
			if state == models.BuildStateBuilding && inst != "" && !live[inst] {
				s.failRecipeRun(ctx, run, models.BuildErrorFactoryLost, fmt.Sprintf("%s lost factory instance %s", st.plan.label, inst))
				break
			}
			if state == models.BuildStateQueued && !offering {
				// Re-sign links using the step's stable virtual input IDs and retry offering.
				s.retryQueuedRecipeStep(ctx, st)
			}
		}
		return true
	})
}

func (s *Service) retryQueuedRecipeStep(ctx context.Context, step *recipeStepExec) {
	step.mu.Lock()
	if step.state != models.BuildStateQueued || step.offering {
		step.mu.Unlock()
		return
	}
	step.offering = true
	step.mu.Unlock()

	run := step.run
	bp := step.plan
	expires := step.deadline.Add(time.Minute)

	run.mu.Lock()
	if run.finished {
		run.mu.Unlock()
		step.mu.Lock()
		step.offering = false
		step.mu.Unlock()
		return
	}
	reqInputs := map[string][]string{}
	reqInputArtifacts := map[string]protocol.BuildInputArtifact{}
	for _, e := range run.graph.Incoming[bp.node.ID] {
		upArt := run.artifacts[e.SourceNodeID]
		finalFilename := upArt.filename
		if ov := run.edgeFileNames[e.ID]; ov != "" {
			finalFilename = ov
		}
		vID := step.edgeInputIDs[e.ID]
		vStr := vID.String()
		reqInputs[e.TargetSlot] = append(reqInputs[e.TargetSlot], vStr)
		inArt := protocol.BuildInputArtifact{
			Filename:  finalFilename,
			Size:      upArt.size,
			SHA256:    upArt.sha256,
			MediaType: upArt.mediaType,
			Format:    upArt.format,
			Platform:  upArt.platform,
			Traits:    slices.Clone(upArt.traits),
			Metadata:  maps.Clone(upArt.metadata),
			URL:       s.links.Sign(InputPath(step.stepBuildID, vID), expires),
		}
		if upArt.source == protocol.BuildInputSourceFile {
			inArt.Source = protocol.BuildInputSourceFile
			inArt.FileID = vStr
		} else {
			inArt.Source = protocol.BuildInputSourceBuild
			inArt.BuildID = vStr
			inArt.Factory = cmp.Or(upArt.factory, bp.node.ModuleName)
			inArt.Target = cmp.Or(upArt.target, "step")
		}
		reqInputArtifacts[vStr] = inArt
	}
	run.mu.Unlock()

	s.tryOfferRecipeStep(ctx, step, reqInputs, reqInputArtifacts, expires)
}
