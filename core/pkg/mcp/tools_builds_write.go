package mcp

// The writes on builds, and their files: a build queued ("Build again"
// included), cancelled, described and deleted, and a build file removed. The
// reads, the views and the arguments are in tools_builds.go.

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// --- writing ---

func handleCreateBuild(ctx context.Context, s *Server, args createBuildArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	input, err := s.buildInput(ctx, opID, args)
	if err != nil {
		return toolResult{}, err
	}
	b, err := s.deps.Builds.CreateBuild(ctx, opID.String(), input)
	if err != nil {
		return toolResult{}, toolError("failed to queue build", err)
	}
	return toolResult{
		Payload: buildResultView{buildRowView: toBuildRowView(b), Notes: []string{
			"Queued. get_build follows it (stages, log) until SUCCEEDED, when its artifact has a downloadUrl, or FAILED.",
			"cancel_build stops it while it is queued or running."}},
		OperationID: &opID,
		Summary:     fmt.Sprintf("queued a build (%s %s)", b.ModuleName, b.Platform),
	}, nil
}

// buildInput is what createBuild takes: from an earlier build ("Build
// again", as the app's button fills its form from one), with what the caller
// sent in its place; or from what the caller sent alone.
func (s *Server) buildInput(ctx context.Context, opID uuid.UUID, args createBuildArgs) (model.BuildInput, error) {
	input := model.BuildInput{Values: valuesOf(args.Values), Connections: []*model.BuildConnectionInput{}}
	if from := strings.TrimSpace(args.FromBuild); from != "" {
		source, _, err := s.loadBuild(ctx, from, models.OperationRoleViewer)
		if err != nil {
			return input, err
		}
		if source.OperationID != opID.String() {
			return input, refuse("build %s is of another operation: build again from one of this operation's (find_builds)", from)
		}
		if source.RecipeSnapshot != nil {
			return input, refuse("build %s was produced by a multi-step build recipe (%s): single-step create_build(from_build) cannot replay a multi-step recipe",
				from, cmp.Or(source.RecipeSnapshot.RecipeName, "ad-hoc recipe"))
		}
		input = inputFromBuild(source)
	} else if args.Factory == "" || args.Target == "" {
		return input, refuse("factory and target are required (get_build_schema lists them), or from_build to build again from an earlier build")
	}
	if args.Factory != "" {
		input.ModuleName = args.Factory
	}
	if args.Description != "" {
		input.Description = args.Description
	}
	if args.Target != "" {
		input.Target = args.Target
	}
	if args.Platform != "" {
		input.Platform = &args.Platform
	}
	if args.Values != nil {
		input.Values = args.Values
	}
	if args.Inputs != nil {
		input.Inputs = args.Inputs
	}
	if args.Commands != nil {
		input.Commands = args.Commands
	}
	if args.Connections != nil {
		conns, err := connectionInputs(args.Connections)
		if err != nil {
			return input, err
		}
		input.Connections = conns
	}
	if args.PersistedSession != "" {
		if _, err := parseUUIDArg(args.PersistedSession, "persisted_session"); err != nil {
			return input, refuse("persisted_session %q is not a valid id: a session's id, as get_session gives it", args.PersistedSession)
		}
		input.PersistedSession, input.NewPersistedSession = &args.PersistedSession, nil
	}
	if args.NewPersistedSession != nil {
		if *args.NewPersistedSession {
			input.PersistedSession = nil
			input.NewPersistedSession = ptr(true)
		} else {
			input.NewPersistedSession = nil
		}
	}
	if args.Failover != nil {
		failover := map[string]any{}
		if f, ok := input.Failover.(map[string]any); ok {
			failover = f
		}
		input.Failover = args.Failover.over(failover)
	}
	if args.MaxTasks != nil {
		input.MaxTasks = args.MaxTasks
	}
	if args.Compression != nil {
		input.Compression = args.Compression
	}
	if args.UniqueErrorCodes != nil {
		input.UniqueErrorCodes = args.UniqueErrorCodes
	}
	if args.CommandLoader != nil {
		input.CommandLoader = args.CommandLoader
	}
	switch strings.ToLower(strings.TrimSpace(args.Instance)) {
	case "":
	case "auto":
		input.Instance = nil
	default:
		instance := strings.TrimSpace(args.Instance)
		input.Instance = &instance
	}
	return input, nil
}

// inputFromBuild is an earlier build as createBuild's input: what its form
// is filled with for "Build again". The record holds every default filled
// in, and sending them again is the same as leaving them out. A build that
// persisted a session is made again with a new one: a session is one
// build's.
func inputFromBuild(b *model.Build) model.BuildInput {
	platform := b.Platform
	isBundle := b.Kind == protocol.BuildKindBundle
	input := model.BuildInput{Description: b.Description, ModuleName: b.ModuleName, Target: b.Target, Platform: &platform,
		Values: valuesOf(b.Values)}
	if len(b.Inputs) > 0 {
		inputs := map[string][]any{}
		for _, in := range b.Inputs {
			if in.Source == protocol.BuildInputSourceFile && in.FileID != nil {
				entry := map[string]any{"file_id": *in.FileID}
				if in.Filename != "" {
					entry["filename"] = in.Filename
				}
				if in.Platform != "" && in.Platform != "any/any" {
					entry["platform"] = in.Platform
				}
				if m, ok := in.Metadata.(map[string]any); ok && len(m) > 0 {
					entry["metadata"] = m
				}
				inputs[in.Key] = append(inputs[in.Key], entry)
			} else if in.BuildID != nil {
				if in.Filename != "" {
					inputs[in.Key] = append(inputs[in.Key], map[string]any{"build_id": *in.BuildID, "filename": in.Filename})
				} else {
					inputs[in.Key] = append(inputs[in.Key], *in.BuildID)
				}
			}
		}
		out := make(map[string]any, len(inputs))
		for k, list := range inputs {
			out[k] = list
		}
		input.Inputs = out
	}
	if isBundle {
		if p := b.PinnedInstance; p != nil && *p != "" {
			input.Instance = p
		}
		return input
	}
	input.Commands = b.Commands
	input.MaxTasks = b.MaxTasks
	input.UniqueErrorCodes = ptr(b.UniqueErrorCodes)
	input.CommandLoader = ptr(b.CommandLoader)
	if f, ok := b.Failover.(protocol.BuildFailover); ok {
		input.Failover = map[string]any{"enabled": f.Enabled, "fail_after": f.FailAfter, "fail_for": f.FailFor, "wrap": f.Wrap,
			"cycle_pause": f.CyclePause, "failback_after": f.FailbackAfter}
	}
	// Off is said, not left out: left out is on where the factory's minions
	// inflate, and the build had it off (the app's form sends false too).
	input.Compression = ptr(b.Compression != nil && *b.Compression != "")
	if p := b.PinnedInstance; p != nil && *p != "" {
		input.Instance = p
	}
	if b.PersistedSession != nil {
		input.NewPersistedSession = ptr(true)
	}
	items, _ := b.Connections.([]protocol.BuildConnection)
	for i, c := range items {
		conn := model.BuildConnectionInput{ModuleName: c.Endpoint.Channel.ModuleName, Settings: valuesOf(c.Endpoint.Params), Values: valuesOf(c.Values)}
		kind, name := c.Endpoint.Kind, c.Endpoint.Name
		conn.Kind = &kind
		// A name the server gave needs none: it is made the same way again.
		if name != "" && name != fmt.Sprintf("%s-%d", conn.ModuleName, i+1) {
			conn.Name = &name
		}
		if i < len(b.ConnectionDescriptions) && b.ConnectionDescriptions[i] != "" {
			description := b.ConnectionDescriptions[i]
			conn.Description = &description
		}
		if c.Failover != nil {
			conn.Failover = *c.Failover
		}
		if c.Values == nil {
			conn.Values = map[string]any{}
		}
		input.Connections = append(input.Connections, &conn)
	}
	if input.Connections == nil {
		input.Connections = []*model.BuildConnectionInput{}
	}
	return input
}

// connectionInputs is the connections as createBuild takes them.
func connectionInputs(conns []buildConnectionArg) ([]*model.BuildConnectionInput, error) {
	out := make([]*model.BuildConnectionInput, 0, len(conns))
	for i, c := range conns {
		channel := strings.TrimSpace(c.Channel)
		if channel == "" {
			return nil, refuse("connections[%d].channel is required: the channel kind (module name), one the target connects through", i)
		}
		conn := &model.BuildConnectionInput{ModuleName: channel, Settings: valuesOf(c.Settings), Values: valuesOf(c.Values)}
		if v := strings.TrimSpace(c.Kind); v != "" {
			conn.Kind = &v
		}
		if v := strings.TrimSpace(c.Name); v != "" {
			conn.Name = &v
		}
		if v := strings.TrimSpace(c.Description); v != "" {
			conn.Description = &v
		}
		if c.Failover != nil {
			conn.Failover = protocol.ConnectionFailover{Auto: c.Failover.Auto, FailAfter: derefInt(c.Failover.FailAfter)}
		}
		out = append(out, conn)
	}
	return out, nil
}

// over sets what the caller sent on the policy it starts from.
func (a *buildFailoverArg) over(on map[string]any) map[string]any {
	if a.Enabled != nil {
		on["enabled"] = *a.Enabled
	}
	if a.FailAfter != nil {
		on["fail_after"] = *a.FailAfter
	}
	if a.FailFor != nil {
		on["fail_for"] = *a.FailFor
	}
	if a.Wrap != nil {
		on["wrap"] = *a.Wrap
	}
	if a.CyclePause != nil {
		on["cycle_pause"] = *a.CyclePause
	}
	if a.FailbackAfter != nil {
		on["failback_after"] = *a.FailbackAfter
	}
	return on
}

func ptr[T any](v T) *T { return &v }

func handleCancelBuild(ctx context.Context, s *Server, args cancelBuildArgs) (toolResult, error) {
	_, opID, err := s.loadBuild(ctx, args.BuildID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	b, err := s.deps.Builds.CancelBuild(ctx, args.BuildID)
	if err != nil {
		return toolResult{}, toolError("failed to cancel build", err)
	}
	return toolResult{Payload: toBuildRowView(b), OperationID: opID, Summary: fmt.Sprintf("cancelled build %s", shortID(b.ID))}, nil
}

func handleUpdateBuild(ctx context.Context, s *Server, args updateBuildArgs) (toolResult, error) {
	if args.Description == nil && args.AllowNewSessions == nil {
		return toolResult{}, refuse("pass description, allow_new_sessions, or both")
	}
	_, opID, err := s.loadBuild(ctx, args.BuildID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	var b *model.Build
	var changes []string
	if args.Description != nil {
		b, err = s.deps.Builds.UpdateBuildDescription(ctx, args.BuildID, *args.Description)
		if err != nil {
			return toolResult{}, toolError("failed to update build", err)
		}
		changes = append(changes, "description")
	}
	if args.AllowNewSessions != nil {
		b, err = s.deps.Builds.SetBuildAllowNewSessions(ctx, args.BuildID, *args.AllowNewSessions)
		if err != nil {
			return toolResult{}, toolError("failed to update build", err)
		}
		if *args.AllowNewSessions {
			changes = append(changes, "allowed new sessions")
		} else {
			changes = append(changes, "disabled new sessions")
		}
	}
	return toolResult{Payload: toBuildRowView(b), OperationID: opID, Summary: fmt.Sprintf("updated build %s (%s)", shortID(b.ID), strings.Join(changes, ", "))}, nil
}

// One build, many, or every one a filter matches: the three the list page
// deletes, and one of the three alone. "The build I just made" (build_id)
// and "every build" (a filter) differ by one argument, so a call that names
// more than one, or none, is refused before anything is read.
func handleDeleteBuild(ctx context.Context, s *Server, args deleteBuildArgs) (toolResult, error) {
	if err := checkBuildStates(args.States); err != nil {
		return toolResult{}, err
	}
	one, many := strings.TrimSpace(args.BuildID) != "", len(args.BuildIDs) > 0
	// A search of spaces is none (the resolver trims it): taken for a
	// filter, it matched every build of the operation.
	filter := strings.TrimSpace(args.Search) != "" || len(args.States) > 0 || len(args.Factories) > 0 ||
		len(args.Targets) > 0 || len(args.Platforms) > 0 || len(args.Kinds) > 0 || len(args.Formats) > 0 || len(args.Traits) > 0
	if modes := boolCount(one, many, filter); modes != 1 {
		return toolResult{}, refuse("give one of: build_id; build_ids with operation_id; or a filter (search, states, factories, targets, platforms, kinds, formats, traits) with operation_id")
	}
	if !one && args.ArtifactOnly {
		return toolResult{}, refuse("artifact_only takes build_id alone")
	}
	if many && len(args.BuildIDs) > 500 {
		return toolResult{}, refuse("build_ids takes at most 500; a filter deletes more")
	}

	if one {
		b, opID, err := s.loadBuild(ctx, args.BuildID, models.OperationRoleOperator)
		if err != nil {
			return toolResult{}, err
		}
		if args.ArtifactOnly {
			kept, err := s.deps.Builds.DeleteBuildArtifact(ctx, args.BuildID)
			if err != nil {
				return toolResult{}, toolError("failed to delete artifact", err)
			}
			row := toBuildRowView(kept)
			if a := kept.Artifact; a != nil {
				av := &artifactView{
					Filename: a.Filename, Size: int64(a.Size), SHA256: a.Sha256,
					Format: a.Format, Platform: a.Platform, Deleted: true,
				}
				if len(a.Traits) > 0 {
					av.Traits = a.Traits
				}
				if m, ok := a.Metadata.(map[string]any); ok && len(m) > 0 {
					av.Metadata = m
				}
				row.Artifact = av
			}
			note := "the artifact's bytes are gone; the build and the minion it made stay"
			if kept.Kind == protocol.BuildKindBundle {
				note = "the bundle artifact's bytes are gone; the build record stays"
			}
			return toolResult{Payload: buildResultView{buildRowView: row, Notes: []string{note}},
				OperationID: opID, Summary: fmt.Sprintf("deleted the artifact of build %s", shortID(kept.ID))}, nil
		}
		if _, err := s.deps.Builds.DeleteBuild(ctx, args.BuildID); err != nil {
			return toolResult{}, toolError("failed to delete build", err)
		}
		delNote := "the build is gone, with its artifact and the minion it made: open sessions keep running; a minion of it that has not opened a session can no longer open one"
		if b.Kind == protocol.BuildKindBundle {
			delNote = "the bundle build and its artifact are gone; source builds and uploaded build files it referenced stay"
		}
		return toolResult{Payload: buildResultView{buildRowView: toBuildRowView(b),
			Notes: []string{delNote}},
			OperationID: opID, Summary: fmt.Sprintf("deleted build %s", shortID(b.ID))}, nil
	}

	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	ids, matching := args.BuildIDs, (*model.BuildMatchInput)(nil)
	if filter {
		matching = &model.BuildMatchInput{
			Search: optionalString(args.Search), States: spelledAs(args.States, buildStates), ModuleNames: listFilter(args.Factories),
			Targets: listFilter(args.Targets), Platforms: listFilter(args.Platforms),
			Kinds: listFilter(args.Kinds), Formats: listFilter(args.Formats), Traits: listFilter(args.Traits),
		}
	}
	n, err := s.deps.Builds.DeleteBuilds(ctx, opID.String(), ids, matching)
	if err != nil {
		return toolResult{}, toolError("failed to delete builds", err)
	}
	return toolResult{Payload: struct {
		Deleted int `json:"deleted"`
	}{n}, OperationID: &opID, Summary: fmt.Sprintf("deleted %d builds", n)}, nil
}

// buildFileView is a build file as the form's picker lists it.
type buildFileView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	SHA256     string `json:"sha256"`
	MediaType  string `json:"mediaType,omitempty"`
	UploadedBy string `json:"uploadedBy"`
	CreatedAt  string `json:"createdAt"`
}

func toBuildFileView(f *model.BuildFile) buildFileView {
	return buildFileView{ID: f.ID, Name: f.Name, Size: int64(f.Size), SHA256: f.Sha256, MediaType: deref(f.MediaType),
		UploadedBy: actorName(f.UploadedBy), CreatedAt: f.CreatedAt}
}

func handleListBuildFiles(ctx context.Context, s *Server, args listBuildFilesArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	files, err := s.deps.Builds.BuildFiles(ctx, opID.String())
	if err != nil {
		return toolResult{}, toolError("failed to list build files", err)
	}
	items := make([]buildFileView, 0, len(files))
	for _, f := range files {
		items = append(items, toBuildFileView(f))
	}
	notes := []string(nil)
	if len(items) == 0 {
		notes = append(notes, "The operation has no build file. One is posted with the agent key: POST /api/v1/mcp/build-files (multipart: operationId, file).")
	}
	type filesView struct {
		Files []buildFileView `json:"files"`
		Notes []string        `json:"notes,omitempty"`
	}
	// The resolver lists every file, newest first, and pages none: the
	// newest that fit the budget are shown, and the cut said.
	fits := func(n int) bool {
		encoded, err := encodeResult(filesView{items[:n], append(notes, buildFilesCutNote(n, len(items)))})
		return err == nil && len(encoded) <= MaxResponseBytes
	}
	shown := len(items)
	if !fits(shown) {
		lo, hi := 0, shown // lo fits, hi does not
		for hi-lo > 1 {
			if mid := (lo + hi) / 2; fits(mid) {
				lo = mid
			} else {
				hi = mid
			}
		}
		shown, notes = lo, append(notes, buildFilesCutNote(lo, len(items)))
	}
	return toolResult{
		Payload:     filesView{items[:shown], notes},
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed %d build files", shown),
	}, nil
}

// buildFilesCutNote says how many of an operation's build files a list shows.
func buildFilesCutNote(shown, total int) string {
	return fmt.Sprintf("The newest %d of the %d build files are shown, to fit the response budget: delete_build_file removes those no build needs.", shown, total)
}

// loadBuildFile fetches a build file and applies the key's scope and role
// ceiling, as loadBuild does.
func (s *Server) loadBuildFile(ctx context.Context, id string, minRole models.OperationRole) (*model.BuildFile, *uuid.UUID, error) {
	f, err := s.deps.Builds.BuildFile(ctx, id)
	if err != nil {
		return nil, nil, toolError("failed to read build file", err)
	}
	if f == nil {
		return nil, nil, refuseNotFound("build file not found: %s (list_build_files lists the operation's)", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, f.OperationID, minRole)
	if err != nil {
		return nil, nil, err
	}
	return f, opID, nil
}

func handleDeleteBuildFile(ctx context.Context, s *Server, args deleteBuildFileArgs) (toolResult, error) {
	f, opID, err := s.loadBuildFile(ctx, args.FileID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if _, err := s.deps.Builds.DeleteBuildFile(ctx, args.FileID); err != nil {
		return toolResult{}, toolError("failed to delete build file", err)
	}
	return toolResult{Payload: struct {
		Deleted bool   `json:"deleted"`
		FileID  string `json:"fileId"`
	}{true, f.ID}, OperationID: opID, Summary: fmt.Sprintf("deleted build file %s", f.Name)}, nil
}
