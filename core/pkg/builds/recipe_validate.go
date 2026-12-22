package builds

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

var recipeIDSlug = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// RecipeInput is what an operator saves as a global BuildRecipe.
type RecipeInput struct {
	Name          string
	Description   string
	Nodes         []models.BuildRecipeNode
	Edges         []models.BuildRecipeEdge
	OwnerUserID   uuid.UUID
	OwnerUsername string
}

// ValidatedRecipeGraph holds the topological evaluation plan of a valid recipe DAG.
type ValidatedRecipeGraph struct {
	Nodes      map[string]models.BuildRecipeNode
	NodeOrder  []string // topological order ending with SinkNodeID
	SinkNodeID string
	Incoming   map[string][]models.BuildRecipeEdge // targetNodeID -> edges ordered by (slot, position)
	Outgoing   map[string][]models.BuildRecipeEdge // sourceNodeID -> edges
	Platforms  map[string]string                   // resolved static platform per node ("" when unresolved dynamic input)
	Schemas    map[string]*protocol.BuildSchema    // moduleName -> latest schema
}

// Recipes lists saved global recipes matching search (newest updated first).
func (s *Service) Recipes(ctx context.Context, search string) ([]models.BuildRecipe, error) {
	if s.repos.Recipes == nil {
		return []models.BuildRecipe{}, nil
	}
	return s.repos.Recipes.List(ctx, search)
}

// Recipe returns one saved recipe by ID, or ErrRecipeNotFound.
func (s *Service) Recipe(ctx context.Context, id string) (*models.BuildRecipe, error) {
	if s.repos.Recipes == nil {
		return nil, ErrRecipeNotFound
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrRecipeNotFound
	}
	rec, err := s.repos.Recipes.FindByRecipeID(ctx, uid)
	if repository.IsNotFound(err) {
		return nil, ErrRecipeNotFound
	}
	return rec, err
}

// CreateRecipe validates a recipe DAG against registered factory schemas and saves it.
func (s *Service) CreateRecipe(ctx context.Context, in RecipeInput) (*models.BuildRecipe, error) {
	if s.repos.Recipes == nil {
		return nil, invalid("build recipes are not configured")
	}
	rec, err := s.prepareRecipe(ctx, uuid.New(), in)
	if err != nil {
		return nil, err
	}
	if err := s.repos.Recipes.Insert(ctx, rec); err != nil {
		return nil, fmt.Errorf("store build recipe: %w", err)
	}
	s.logger.Info("build recipe created",
		zap.String("recipe_id", rec.RecipeID.String()),
		zap.String("name", rec.Name),
		zap.String("owner_id", rec.OwnerUserID.String()),
		zap.String("owner", rec.OwnerUsername))
	return rec, nil
}

// UpdateRecipe validates and updates an existing saved recipe.
func (s *Service) UpdateRecipe(ctx context.Context, id string, in RecipeInput) (*models.BuildRecipe, error) {
	existing, err := s.Recipe(ctx, id)
	if err != nil {
		return nil, err
	}
	rec, err := s.prepareRecipe(ctx, existing.RecipeID, in)
	if err != nil {
		return nil, err
	}
	rec.OwnerUserID = existing.OwnerUserID
	rec.OwnerUsername = existing.OwnerUsername
	rec.CreatedAt = existing.CreatedAt
	ok, err := s.repos.Recipes.Update(ctx, rec)
	if err != nil {
		return nil, fmt.Errorf("update build recipe: %w", err)
	}
	if !ok {
		return nil, ErrRecipeNotFound
	}
	s.logger.Info("build recipe updated",
		zap.String("recipe_id", rec.RecipeID.String()),
		zap.String("name", rec.Name))
	return rec, nil
}

// DeleteRecipe deletes a saved recipe by ID.
func (s *Service) DeleteRecipe(ctx context.Context, id string) error {
	existing, err := s.Recipe(ctx, id)
	if err != nil {
		return err
	}
	ok, err := s.repos.Recipes.Delete(ctx, existing.RecipeID)
	if err != nil {
		return fmt.Errorf("delete build recipe: %w", err)
	}
	if !ok {
		return ErrRecipeNotFound
	}
	s.logger.Info("build recipe deleted",
		zap.String("recipe_id", existing.RecipeID.String()),
		zap.String("name", existing.Name))
	return nil
}

func (s *Service) prepareRecipe(ctx context.Context, id uuid.UUID, in RecipeInput) (*models.BuildRecipe, error) {
	probs := problems{}
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "":
		probs.add("name", "a recipe name is required")
	case utf8.RuneCountInString(name) > models.MaxRecipeNameLength:
		probs.add("name", "longer than %d characters", models.MaxRecipeNameLength)
	}
	desc := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(desc) > models.MaxRecipeDescriptionLength {
		probs.add("description", "longer than %d characters", models.MaxRecipeDescriptionLength)
	}

	nodes, edges := cleanRecipeGraph(in.Nodes, in.Edges)
	vg, err := s.validateRecipeGraph(ctx, nodes, edges, probs, true)
	if err != nil {
		return nil, err
	}
	if len(probs) > 0 {
		return nil, &ValidationError{Message: firstProblem(probs), Problems: probs}
	}
	// Stamp latest schemaVersion on factory nodes when saving.
	for i := range nodes {
		if sc := vg.Schemas[nodes[i].ModuleName]; sc != nil && (nodes[i].Kind == models.RecipeNodeKindMinion || nodes[i].Kind == models.RecipeNodeKindBundle) {
			nodes[i].SchemaVersion = sc.Version
		}
		if p := vg.Platforms[nodes[i].ID]; p != "" && nodes[i].Platform == "" && nodes[i].Kind != models.RecipeNodeKindInput {
			if sc := vg.Schemas[nodes[i].ModuleName]; sc != nil {
				if t, ok := sc.Target(nodes[i].Target); ok && t.PlatformFrom == "" {
					nodes[i].Platform = p
				}
			}
		}
	}
	now := s.now()
	return &models.BuildRecipe{
		RecipeID:      id,
		Name:          name,
		Description:   desc,
		Nodes:         nodes,
		Edges:         edges,
		OwnerUserID:   in.OwnerUserID,
		OwnerUsername: in.OwnerUsername,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func cleanRecipeGraph(inNodes []models.BuildRecipeNode, inEdges []models.BuildRecipeEdge) ([]models.BuildRecipeNode, []models.BuildRecipeEdge) {
	nodes := make([]models.BuildRecipeNode, len(inNodes))
	for i, n := range inNodes {
		cp := n
		cp.ID = strings.TrimSpace(cp.ID)
		cp.Kind = strings.TrimSpace(cp.Kind)
		cp.Label = strings.TrimSpace(cp.Label)
		cp.ModuleName = strings.TrimSpace(cp.ModuleName)
		cp.Target = strings.TrimSpace(cp.Target)
		cp.Platform = strings.TrimSpace(cp.Platform)
		if len(cp.Values) > 0 {
			cp.Values = models.JSONMap(compact(map[string]any(cp.Values)))
		}
		if len(cp.AskFields) > 0 {
			var ask []string
			for _, k := range cp.AskFields {
				k = strings.TrimSpace(k)
				if k != "" && !slices.Contains(ask, k) {
					ask = append(ask, k)
				}
			}
			cp.AskFields = ask
		}
		if cp.Commands != nil {
			cmds := make([]string, 0, len(cp.Commands))
			for _, cmd := range cp.Commands {
				cmd = strings.TrimSpace(cmd)
				if cmd != "" && !slices.Contains(cmds, cmd) {
					cmds = append(cmds, cmd)
				}
			}
			cp.Commands = cmds
		}
		nodes[i] = cp
	}
	edges := make([]models.BuildRecipeEdge, len(inEdges))
	for i, e := range inEdges {
		cp := e
		cp.ID = strings.TrimSpace(cp.ID)
		if cp.ID == "" {
			cp.ID = fmt.Sprintf("e_%d", i+1)
		}
		cp.SourceNodeID = strings.TrimSpace(cp.SourceNodeID)
		cp.TargetNodeID = strings.TrimSpace(cp.TargetNodeID)
		cp.TargetSlot = strings.TrimSpace(cp.TargetSlot)
		cp.FileName = strings.TrimSpace(cp.FileName)
		edges[i] = cp
	}
	return nodes, edges
}

// validateRecipeGraph enforces all DAG structural invariants and Pass 1 static
// compatibility against registered factory schemas. When checkFixedValues is
// true (saving a recipe), fixed node values are also checked to ensure no
// operation-scoped fields (credential/file) are hardcoded in the template.
func (s *Service) validateRecipeGraph(
	ctx context.Context,
	nodes []models.BuildRecipeNode,
	edges []models.BuildRecipeEdge,
	probs problems,
	checkFixedValues bool,
) (*ValidatedRecipeGraph, error) {
	switch {
	case len(nodes) == 0:
		probs.add("nodes", "a recipe needs at least one bundle node")
		return nil, nil
	case len(nodes) > models.MaxRecipeNodes:
		probs.add("nodes", "at most %d nodes", models.MaxRecipeNodes)
		return nil, nil
	}
	if len(edges) > models.MaxRecipeEdges {
		probs.add("edges", "at most %d edges", models.MaxRecipeEdges)
		return nil, nil
	}

	byID := make(map[string]models.BuildRecipeNode, len(nodes))
	hasBundle := false
	for i, n := range nodes {
		place := fmt.Sprintf("nodes[%d]", i)
		if !recipeIDSlug.MatchString(n.ID) {
			probs.add(place+".id", "invalid node id %q", n.ID)
			continue
		}
		if _, dup := byID[n.ID]; dup {
			probs.add(place+".id", "duplicate node id %q", n.ID)
			continue
		}
		if utf8.RuneCountInString(n.Label) > models.MaxRecipeNodeLabelLength {
			probs.add(place+".label", "longer than %d characters", models.MaxRecipeNodeLabelLength)
		}
		switch n.Kind {
		case models.RecipeNodeKindMinion, models.RecipeNodeKindInput, models.RecipeNodeKindBundle:
			if n.Kind == models.RecipeNodeKindBundle {
				hasBundle = true
			}
		default:
			probs.add(place+".kind", "must be minion, input, or bundle")
			continue
		}
		byID[n.ID] = n
	}
	if !hasBundle {
		probs.add("nodes", "a recipe must contain at least one bundle node")
	}
	if len(probs) > 0 {
		return nil, nil
	}

	incoming := make(map[string][]models.BuildRecipeEdge, len(nodes))
	outgoing := make(map[string][]models.BuildRecipeEdge, len(nodes))
	inDegree := make(map[string]int, len(nodes))
	edgeIDs := make(map[string]bool, len(edges))
	for id := range byID {
		inDegree[id] = 0
	}
	for i, e := range edges {
		place := fmt.Sprintf("edges[%d]", i)
		if !recipeIDSlug.MatchString(e.ID) {
			probs.add(place+".id", "invalid edge id %q", e.ID)
		} else if edgeIDs[e.ID] {
			probs.add(place+".id", "duplicate edge id %q", e.ID)
		} else {
			edgeIDs[e.ID] = true
		}
		if _, ok := byID[e.SourceNodeID]; !ok {
			probs.add(place+".sourceNodeId", "unknown source node %q", e.SourceNodeID)
			continue
		}
		dst, ok := byID[e.TargetNodeID]
		if !ok {
			probs.add(place+".targetNodeId", "unknown target node %q", e.TargetNodeID)
			continue
		}
		if e.SourceNodeID == e.TargetNodeID {
			probs.add(place, "a node cannot connect to itself")
			continue
		}
		if dst.Kind != models.RecipeNodeKindBundle {
			probs.add(place+".targetNodeId", "only bundle nodes take incoming edges in a recipe")
			continue
		}
		if e.TargetSlot == "" {
			probs.add(place+".targetSlot", "target input slot is required")
			continue
		}
		if e.FileName != "" && !isValidPlainFilename(e.FileName) {
			probs.add(place+".fileName", "invalid filename override %q", e.FileName)
		}
		incoming[e.TargetNodeID] = append(incoming[e.TargetNodeID], e)
		outgoing[e.SourceNodeID] = append(outgoing[e.SourceNodeID], e)
		inDegree[e.TargetNodeID]++
	}
	if len(probs) > 0 {
		return nil, nil
	}

	// Sort incoming edges deterministically per node by (TargetSlot, Position, ID).
	for id := range incoming {
		slices.SortFunc(incoming[id], func(a, b models.BuildRecipeEdge) int {
			if c := cmp.Compare(a.TargetSlot, b.TargetSlot); c != 0 {
				return c
			}
			if c := cmp.Compare(a.Position, b.Position); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		})
	}

	// Topological sort (Kahn's algorithm) + cycle detection.
	var queue []string
	for _, n := range nodes {
		if inDegree[n.ID] == 0 {
			queue = append(queue, n.ID)
		}
	}
	var order []string
	deg := maps.Clone(inDegree)
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		order = append(order, curr)
		for _, e := range outgoing[curr] {
			deg[e.TargetNodeID]--
			if deg[e.TargetNodeID] == 0 {
				queue = append(queue, e.TargetNodeID)
			}
		}
	}
	if len(order) != len(nodes) {
		probs.add("edges", "the recipe graph contains a cycle")
		return nil, nil
	}

	// Single sink check: exactly one node has 0 outgoing edges, and it must be a bundle node.
	var sinks []string
	for _, id := range order {
		if len(outgoing[id]) == 0 {
			sinks = append(sinks, id)
		}
	}
	if len(sinks) != 1 {
		probs.add("nodes", "a recipe must have exactly one final output node (found %d)", len(sinks))
		return nil, nil
	}
	sinkID := sinks[0]
	if byID[sinkID].Kind != models.RecipeNodeKindBundle {
		probs.add("nodes", "the final output node must be a bundle node")
		return nil, nil
	}

	// Verify every node has a directed path to sinkID (connectedness).
	reachesSink := map[string]bool{sinkID: true}
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		for _, e := range outgoing[id] {
			if reachesSink[e.TargetNodeID] {
				reachesSink[id] = true
				break
			}
		}
	}
	for _, id := range order {
		if !reachesSink[id] {
			probs.add("nodes", "node %q is not connected to the final output", id)
		}
	}
	if len(probs) > 0 {
		return nil, nil
	}

	// Load latest schemas for referenced factories and run Pass 1 static checks in topological order.
	rawSchemas, err := s.registry.LatestBuildSchemas(ctx)
	if err != nil {
		return nil, err
	}
	schemas := make(map[string]*protocol.BuildSchema, len(rawSchemas))
	for name, ms := range rawSchemas {
		if ms != nil {
			cp := ms.BuildSchema
			schemas[name] = &cp
		}
	}

	platforms := make(map[string]string, len(nodes))
	for _, id := range order {
		n := byID[id]
		if n.Kind == models.RecipeNodeKindInput {
			if len(outgoing[id]) == 0 {
				probs.add("nodes."+id, "input node must connect to at least one bundle slot")
			}
			if n.ModuleName != "" || n.Target != "" || len(n.Values) > 0 || len(n.AskFields) > 0 ||
				n.Commands != nil || n.AskCommands || n.CommandLoader != nil || n.Compression != nil || n.UniqueErrorCodes != nil || n.MaxTasks != nil || n.Failover != nil {
				probs.add("nodes."+id, "input node takes no factory or minion settings")
			}
			if acc := n.Accepts.Protocol(); acc != nil {
				if len(acc.Platforms) == 1 && !strings.Contains(acc.Platforms[0], "any") {
					platforms[id] = acc.Platforms[0]
				}
			}
			continue
		}

		sc := schemas[n.ModuleName]
		if sc == nil {
			probs.add("nodes."+id+".moduleName", "no %q factory has declared a build schema", n.ModuleName)
			continue
		}
		target, ok := sc.Target(n.Target)
		if !ok {
			probs.add("nodes."+id+".target", "factory %q has no target %q", n.ModuleName, n.Target)
			continue
		}
		if n.Kind == models.RecipeNodeKindMinion && target.IsBundle() {
			probs.add("nodes."+id+".target", "target %q is a bundle target, not a minion target", n.Target)
			continue
		}
		if n.Kind == models.RecipeNodeKindBundle && !target.IsBundle() {
			probs.add("nodes."+id+".target", "target %q is a minion target, not a bundle target", n.Target)
			continue
		}

		if len(incoming[id]) > protocol.MaxBuildTotalInputs {
			probs.add("nodes."+id+".inputs", "at most %d total inputs on bundle node %q", protocol.MaxBuildTotalInputs, id)
		}
		// Group incoming edges by slot and validate slot declarations & arity.
		bySlot := map[string][]models.BuildRecipeEdge{}
		for _, e := range incoming[id] {
			bySlot[e.TargetSlot] = append(bySlot[e.TargetSlot], e)
		}
		declaredSlots := map[string]protocol.BuildInput{}
		for _, slot := range target.Inputs {
			declaredSlots[slot.Key] = slot
		}
		for slotKey, slotEdges := range bySlot {
			slot, ok := declaredSlots[slotKey]
			if !ok {
				probs.add("nodes."+id+".inputs."+slotKey, "target %q has no input slot %q", n.Target, slotKey)
				continue
			}
			if !slot.Multiple && len(slotEdges) > 1 {
				probs.add("nodes."+id+".inputs."+slotKey, "slot %q takes at most one input", slotKey)
			}
			if slot.Multiple && len(slotEdges) > slot.EffectiveMaxItems() {
				probs.add("nodes."+id+".inputs."+slotKey, "slot %q takes at most %d inputs", slotKey, slot.EffectiveMaxItems())
			}
			// Check static duplicate static filenames within a multi-input slot.
			seenNames := map[string]bool{}
			for _, e := range slotEdges {
				if e.FileName != "" && !e.AskFileName {
					if seenNames[e.FileName] {
						probs.add("nodes."+id+".inputs."+slotKey, "duplicate filename override %q in slot %q", e.FileName, slotKey)
					}
					seenNames[e.FileName] = true
				}
			}
		}
		totalWired := 0
		for _, slot := range target.Inputs {
			cnt := len(bySlot[slot.Key])
			totalWired += cnt
			if slot.Required && cnt == 0 {
				probs.add("nodes."+id+".inputs."+slot.Key, "required input slot %q is not connected", slot.Key)
			}
		}
		if target.IsBundle() && totalWired == 0 {
			probs.add("nodes."+id+".inputs", "bundle node %q needs at least one incoming input", id)
		}

		// Resolve static platform (explicit, single-platform target, or platform_from).
		plat := n.Platform
		if target.PlatformFrom != "" {
			if pfEdges := bySlot[target.PlatformFrom]; len(pfEdges) == 1 {
				upPlat := platforms[pfEdges[0].SourceNodeID]
				if upPlat != "" {
					if plat != "" && plat != upPlat {
						probs.add("nodes."+id+".platform", "must match upstream %q platform %q", target.PlatformFrom, upPlat)
					}
					plat = upPlat
				}
			}
		}
		if plat == "" && len(target.Platforms) == 1 {
			plat = target.Platforms[0]
		}
		if plat != "" && !target.HasPlatform(plat) {
			probs.add("nodes."+id+".platform", "target %q does not support platform %q", n.Target, plat)
		}
		platforms[id] = plat

		// Pass 1 static compatibility check on each incoming edge!
		for slotKey, slotEdges := range bySlot {
			slot, ok := declaredSlots[slotKey]
			if !ok {
				continue
			}
			for _, e := range slotEdges {
				src := byID[e.SourceNodeID]
				checkStaticEdgeCompatibility(src, platforms[src.ID], schemas[src.ModuleName], n, slot, probs)
				if checkFixedValues && slot.RequireBuildFilename && src.Kind != models.RecipeNodeKindInput && e.FileName == "" && !e.AskFileName {
					probs.add("edges."+e.ID+".fileName", "a filename override is required for build inputs into %s.%s (or mark Ask on run)", n.Target, slot.Key)
				}
			}
		}

		// When saving a recipe template, validate node settings, reject minion-only
		// settings on bundle nodes, and ensure secret / operation-scoped fields
		// (secret, file, credential, credential_list) across ALL platforms of the
		// target are never saved in the globally readable recipe template.
		if checkFixedValues {
			if n.Kind == models.RecipeNodeKindBundle {
				if n.Commands != nil || n.AskCommands || n.CommandLoader != nil || n.Compression != nil || n.UniqueErrorCodes != nil || n.MaxTasks != nil || n.Failover != nil {
					probs.add("nodes."+id, "a bundle node takes no minion settings")
				}
			} else if n.Kind == models.RecipeNodeKindMinion {
				if n.CommandLoader != nil && *n.CommandLoader && !sc.TargetHasCommandLoader(target) {
					probs.add("nodes."+id+".commandLoader", "target %q supports no dynamic commands", target.ID)
				}
				if n.MaxTasks != nil {
					if !sc.MaxTasks {
						probs.add("nodes."+id+".maxTasks", "this factory's minions take no max tasks")
					} else if *n.MaxTasks < 0 || *n.MaxTasks > protocol.MaxTasksLimit {
						probs.add("nodes."+id+".maxTasks", "0 to %d", protocol.MaxTasksLimit)
					}
				}
				if n.Compression != nil && *n.Compression && len(sc.Compression) == 0 {
					probs.add("nodes."+id+".compression", "this factory's minions inflate nothing")
				}
				if n.UniqueErrorCodes != nil && *n.UniqueErrorCodes && !sc.ErrorCodesPerBuild {
					probs.add("nodes."+id+".uniqueErrorCodes", "this factory's minions take no error codes per build")
				}
				if n.Failover != nil && !sc.Failover {
					probs.add("nodes."+id+".failover", "this factory's minions take no failover settings")
				}
			}

			allFields := sc.TargetFields(target)
			allByKey := make(map[string]protocol.FieldSpec, len(allFields))
			for _, f := range allFields {
				allByKey[f.Key] = f
			}
			for _, ak := range n.AskFields {
				if _, exists := allByKey[ak]; !exists {
					probs.add("nodes."+id+".askFields", "unknown field %q on target %q", ak, n.Target)
				}
			}
			for k, v := range n.Values {
				f, exists := allByKey[k]
				if !exists {
					probs.add("nodes."+id+".values."+k, "unknown field %q on target %q", k, n.Target)
					continue
				}
				switch f.Type {
				case protocol.FieldFile, protocol.FieldCredential, protocol.FieldCredentialList, protocol.FieldSecret:
					probs.add("nodes."+id+".values."+k, "%s field %q must be supplied at run time, not saved in a shared recipe", f.Type, k)
					continue
				}
				if plat != "" && !f.OnPlatform(plat) {
					probs.add("nodes."+id+".values."+k, "field %q does not apply to platform %q", k, plat)
					continue
				}
				if verr := protocol.ValidateValue(f, v); verr != nil {
					probs.add("nodes."+id+".values."+k, "%s", verr.Error())
				}
			}
		}
	}

	if len(probs) > 0 {
		return nil, nil
	}
	return &ValidatedRecipeGraph{
		Nodes:      byID,
		NodeOrder:  order,
		SinkNodeID: sinkID,
		Incoming:   incoming,
		Outgoing:   outgoing,
		Platforms:  platforms,
		Schemas:    schemas,
	}, nil
}

func checkStaticEdgeCompatibility(
	src models.BuildRecipeNode,
	srcPlatform string,
	srcSchema *protocol.BuildSchema,
	dst models.BuildRecipeNode,
	slot protocol.BuildInput,
	probs problems,
) {
	if slot.Accepts == nil {
		return
	}
	acc := slot.Accepts
	place := fmt.Sprintf("nodes.%s.inputs.%s", dst.ID, slot.Key)

	if src.Kind == models.RecipeNodeKindInput {
		// Input root node: if src.Accepts narrows formats, ensure non-empty intersection with slot.Accepts.Formats.
		srcAcc := src.Accepts.Protocol()
		if srcAcc != nil && len(srcAcc.Formats) > 0 && len(acc.Formats) > 0 {
			overlap := false
			for _, f := range srcAcc.Formats {
				if slices.Contains(acc.Formats, f) {
					overlap = true
					break
				}
			}
			if !overlap {
				probs.add(place, "input node %q formats do not overlap with slot %q", src.ID, slot.Key)
			}
		}
		return
	}

	if srcSchema == nil {
		return
	}
	srcTarget, ok := srcSchema.Target(src.Target)
	if !ok {
		return
	}

	// 1. Format check.
	if len(acc.Formats) > 0 && !slices.Contains(acc.Formats, srcTarget.Format) {
		probs.add(place, "slot %q accepts formats %v, but %s:%s outputs %q", slot.Key, acc.Formats, src.ModuleName, src.Target, srcTarget.Format)
		return
	}

	// 2. Platform check.
	if len(acc.Platforms) > 0 {
		platAcc := &protocol.ArtifactAccepts{Platforms: acc.Platforms}
		if srcPlatform != "" {
			if err := platAcc.Matches(protocol.BuildArtifact{Platform: srcPlatform}); err != nil {
				probs.add(place, "slot %q does not accept platform %q from %s:%s", slot.Key, srcPlatform, src.ModuleName, src.Target)
				return
			}
		} else {
			// Check at least one candidate platform of srcTarget can match acc.Platforms.
			anyMatch := false
			for _, cand := range srcTarget.Platforms {
				if platAcc.Matches(protocol.BuildArtifact{Platform: cand}) == nil {
					anyMatch = true
					break
				}
			}
			if !anyMatch {
				probs.add(place, "no platform of %s:%s matches slot %q (%v)", src.ModuleName, src.Target, slot.Key, acc.Platforms)
				return
			}
		}
	}

	// 3. Required traits must exist in static Traits U OptionalTraits.
	for _, reqTrait := range acc.Traits {
		if !slices.Contains(srcTarget.Traits, reqTrait) && !slices.Contains(srcTarget.OptionalTraits, reqTrait) {
			probs.add(place, "slot %q requires trait %q, which %s:%s never emits", slot.Key, reqTrait, src.ModuleName, src.Target)
			return
		}
	}

	// 4. Excluded traits must not be guaranteed in static Traits.
	for _, exTrait := range acc.ExcludeTraits {
		if slices.Contains(srcTarget.Traits, exTrait) {
			probs.add(place, "slot %q excludes trait %q, which %s:%s always emits", slot.Key, exTrait, src.ModuleName, src.Target)
			return
		}
	}

	// 5. Required metadata keys must be declared on srcTarget's output metadata.
	if len(acc.Metadata) > 0 {
		declaredMeta := map[string]bool{}
		for _, mf := range srcSchema.TargetMetadata(srcTarget) {
			declaredMeta[mf.Key] = true
		}
		for _, reqMeta := range acc.Metadata {
			if !declaredMeta[reqMeta] {
				probs.add(place, "slot %q requires metadata %q, which %s:%s never emits", slot.Key, reqMeta, src.ModuleName, src.Target)
				return
			}
		}
	}
}

func firstProblem(p problems) string {
	keys := slices.Sorted(maps.Keys(p))
	if len(keys) == 0 {
		return "validation failed"
	}
	if keys[0] == "" {
		return p[""]
	}
	return keys[0] + ": " + p[keys[0]]
}
