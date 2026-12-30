package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Minion builds (docs: contracts/minion-build): the factory kinds and what
// they build, an operation's builds with their logs, and, for a key that
// allows writes, builds queued ("Build again" included), cancelled, described
// and deleted, and their files. Bytes do not go through a tool result: a
// build file is posted and an artifact fetched over HTTP with the agent key
// (builds_transport.go); get_build and list_build_files say where.

type getBuildSchemaArgs struct {
	Factory  string `json:"factory,omitempty" jsonschema:"The factory kind (module name). Omitted: every kind, to choose from."`
	Instance string `json:"instance,omitempty" jsonschema:"With factory: this instance's schema, which a build pinned to it follows."`
	Target   string `json:"target,omitempty" jsonschema:"With factory: only this target, its fields and the commands its builds can have."`
}

type findBuildsArgs struct {
	OperationID string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string   `json:"search,omitempty" jsonschema:"Matches the factory, target, id, description, platform, state, instance, who started it, its steps, error, artifact name, values, commands and connections."`
	States      []string `json:"states,omitempty" jsonschema:"QUEUED, BUILDING, SUCCEEDED, FAILED or CANCELLED."`
	Factories   []string `json:"factories,omitempty" jsonschema:"Only these factory kinds (module names)."`
	Targets     []string `json:"targets,omitempty" jsonschema:"Only these build targets."`
	Platforms   []string `json:"platforms,omitempty" jsonschema:"Only these target platforms (os/arch)."`
	Kinds       []string `json:"kinds,omitempty" jsonschema:"Target kinds: minion or bundle."`
	Formats     []string `json:"formats,omitempty" jsonschema:"Artifact formats (exe, dll, elf, bin, zip, js, ...)."`
	Traits      []string `json:"traits,omitempty" jsonschema:"Required artifact traits (pic, export, signed, browser, ...)."`
	Limit       int      `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor      string   `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page."`
}

type getBuildArgs struct {
	BuildID  string `json:"build_id" jsonschema:"Build id (find_builds, create_build, or a session's build)."`
	LogAfter *int   `json:"log_after,omitempty" jsonschema:"Read the log on from this cursor (log.cursor of the page read); omitted: from its start."`
	Request  bool   `json:"request,omitempty" jsonschema:"Also the factory.build request as it went: all the factory got, the minion's keys and its credentials' secrets among them."`
}

// connectionFailoverArg is a connection's own failover settings; what is left
// out is the build's.
type connectionFailoverArg struct {
	Auto      *bool `json:"auto,omitempty" jsonschema:"Failover may move the minion to this connection; default true."`
	FailAfter *int  `json:"fail_after,omitempty" jsonschema:"Failures in a row before it moves off this connection; default: the build's."`
}

type buildConnectionArg struct {
	Channel     string                 `json:"channel" jsonschema:"The channel kind (module name), one the target connects through; get_build_schema says which."`
	Kind        string                 `json:"kind,omitempty" jsonschema:"The connection kind; omitted: the first the target and the channel both support."`
	Name        string                 `json:"name,omitempty" jsonschema:"What the minion calls it; omitted: <channel>-<position>."`
	Description string                 `json:"description,omitempty" jsonschema:"A note for the team on what it is for; never sent to the factory."`
	Settings    map[string]any         `json:"settings,omitempty" jsonschema:"The channel's connection settings by field key (list_channel_kinds); keys left out take their defaults."`
	Values      map[string]any         `json:"values,omitempty" jsonschema:"The factory's parameters for the connection by key (get_build_schema: channels); keys left out take their defaults."`
	Failover    *connectionFailoverArg `json:"failover,omitempty" jsonschema:"The connection's own failover settings."`
}

// buildFailoverArg is how the minion moves between its connections on its
// own; what is left out takes its default.
type buildFailoverArg struct {
	Enabled       *bool   `json:"enabled,omitempty" jsonschema:"It moves on its own; default true."`
	FailAfter     *int    `json:"fail_after,omitempty" jsonschema:"Exchanges failed in a row on a connection before it moves; default 5."`
	FailFor       *string `json:"fail_for,omitempty" jsonschema:"How long they must also have been failing, e.g. 30s; default 0s: the count alone decides."`
	Wrap          *bool   `json:"wrap,omitempty" jsonschema:"After the last connection, the first again; default true."`
	CyclePause    *string `json:"cycle_pause,omitempty" jsonschema:"How long it waits once every connection failed in a row; default 5m."`
	FailbackAfter *string `json:"failback_after,omitempty" jsonschema:"How long it stays away from the first connection before trying it again; default 1h."`
}

type createBuildArgs struct {
	IdempotencyKey
	OperationID         string               `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Factory             string               `json:"factory,omitempty" jsonschema:"The factory kind (module name); omitted with from_build."`
	Description         string               `json:"description,omitempty" jsonschema:"What the build is for, 1 to 500 characters: the team's note. With from_build, omitted: the earlier build's."`
	Target              string               `json:"target,omitempty" jsonschema:"What to build (get_build_schema: targets)."`
	Platform            string               `json:"platform,omitempty" jsonschema:"The target's platform, os/arch (get_build_schema: platforms); optional when the target declares platformFrom."`
	Values              map[string]any       `json:"values,omitempty" jsonschema:"Values by field key (get_build_schema: fields); keys left out take their defaults. A file field takes a build file's id, a credential field a credential's."`
	Inputs              map[string]any       `json:"inputs,omitempty" jsonschema:"Artifact input bindings by slot key (get_build_schema: inputs): build ID string, {build_id, filename}, {file_id, filename, platform, metadata}, or a list of them."`
	Commands            []string             `json:"commands,omitempty" jsonschema:"What the minion can do, by command id; the target's required ones are added. Omitted: the target's defaults (omitted on bundle targets)."`
	Connections         []buildConnectionArg `json:"connections,omitempty" jsonschema:"How the minion reaches core, in the order it tries them."`
	PersistedSession    string               `json:"persisted_session,omitempty" jsonschema:"The open session the minion claims when it starts, for a factory with persistedSessions; not with new_persisted_session."`
	NewPersistedSession *bool                `json:"new_persisted_session,omitempty" jsonschema:"Reserve a new session with the build for its minion to claim. With from_build: false builds a minion that opens new sessions."`
	Failover            *buildFailoverArg    `json:"failover,omitempty" jsonschema:"How the minion moves between its connections on its own."`
	MaxTasks            *int                 `json:"max_tasks,omitempty" jsonschema:"How many tasks the minion runs at once as it starts, 0 to 64; default 5."`
	Compression         *bool                `json:"compression,omitempty" jsonschema:"It packs its messages; default on where the factory's minions inflate."`
	UniqueErrorCodes    *bool                `json:"unique_error_codes,omitempty" jsonschema:"Core draws the build's own exit codes; default on where the factory takes them."`
	CommandLoader       *bool                `json:"command_loader,omitempty" jsonschema:"Include the runtime dynamic command loader; default on where the target supports dynamic commands."`
	Instance            string               `json:"instance,omitempty" jsonschema:"The factory instance to build it; \"auto\" or omitted: any that is not a development one."`
	FromBuild           string               `json:"from_build,omitempty" jsonschema:"Build again: an earlier build of this operation whose settings this one starts from. What you send replaces its."`
}

type cancelBuildArgs struct {
	IdempotencyKey
	BuildID string `json:"build_id" jsonschema:"Build id."`
}

type updateBuildArgs struct {
	IdempotencyKey
	BuildID          string  `json:"build_id" jsonschema:"Build id."`
	Description      *string `json:"description,omitempty" jsonschema:"What the build is for, 1 to 500 characters: the team's note."`
	AllowNewSessions *bool   `json:"allow_new_sessions,omitempty" jsonschema:"Whether minions of this build may open new sessions; open sessions keep running when false."`
}

type deleteBuildArgs struct {
	IdempotencyKey
	BuildID      string   `json:"build_id,omitempty" jsonschema:"One build: delete it, with the minion it made and its artifact."`
	BuildIDs     []string `json:"build_ids,omitempty" jsonschema:"Many builds of operation_id, at most 500."`
	OperationID  string   `json:"operation_id,omitempty" jsonschema:"With build_ids or a filter; omit for the operator's current one."`
	Search       string   `json:"search,omitempty" jsonschema:"A filter, as find_builds takes it: delete every build of operation_id it matches."`
	States       []string `json:"states,omitempty" jsonschema:"QUEUED, BUILDING, SUCCEEDED, FAILED or CANCELLED."`
	Factories    []string `json:"factories,omitempty" jsonschema:"Factory kinds (module names)."`
	Targets      []string `json:"targets,omitempty" jsonschema:"Build targets."`
	Platforms    []string `json:"platforms,omitempty" jsonschema:"Target platforms (os/arch)."`
	Kinds        []string `json:"kinds,omitempty" jsonschema:"Target kinds: minion or bundle."`
	Formats      []string `json:"formats,omitempty" jsonschema:"Artifact formats."`
	Traits       []string `json:"traits,omitempty" jsonschema:"Required artifact traits."`
	ArtifactOnly bool     `json:"artifact_only,omitempty" jsonschema:"With build_id: remove a finished build's artifact bytes, and keep its record and minion."`
}

type listBuildFilesArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
}

type deleteBuildFileArgs struct {
	IdempotencyKey
	FileID string `json:"file_id" jsonschema:"Build file id (list_build_files)."`
}

func registerBuildTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "get_build_schema",
		Description: "What can be built: the factory kinds, their targets and instances; with factory, the fields, commands and " +
			"connection parameters a build of it takes.",
	}, readTool, handleGetBuildSchema)

	register(s, &mcp.Tool{
		Name:        "find_builds",
		Description: "An operation's minion and bundle builds, newest first. Compact rows; get_build has one in full, with its log.",
	}, readTool, handleFindBuilds)

	register(s, &mcp.Tool{
		Name: "get_build",
		Description: "One build in full: its stages, log, values, inputs, connections and error; a succeeded one says where its artifact " +
			"is fetched (GET with your agent key). Read it again to follow a queued or running build.",
	}, readTool, handleGetBuild)

	register(s, &mcp.Tool{
		Name: "create_build",
		Description: "Queue a minion or bundle build: a factory builds the target with the fields, inputs, commands and connections given, or an " +
			"earlier single-step build's (from_build). get_build follows it; a succeeded one has an artifact to fetch.",
	}, writeTool, handleCreateBuild)

	register(s, &mcp.Tool{
		Name:        "cancel_build",
		Description: "Stop a queued or running build.",
	}, writeTool, handleCancelBuild)

	register(s, &mcp.Tool{
		Name:        "update_build",
		Description: "Change a build's description or whether it allows new sessions, whatever its state.",
	}, writeTool, handleUpdateBuild)

	register(s, &mcp.Tool{
		Name: "delete_build",
		Description: "Delete builds: one, many, or every one a filter matches. A minion of a deleted build can no longer check in; " +
			"artifact_only keeps the build and removes its artifact.",
	}, writeTool, handleDeleteBuild)

	register(s, &mcp.Tool{
		Name:        "list_build_files",
		Description: "The operation's uploaded build files, for file fields or bundle input slots with allowFiles; each is an id create_build takes.",
	}, readTool, handleListBuildFiles)

	register(s, &mcp.Tool{
		Name:        "delete_build_file",
		Description: "Remove a build file no build refers to.",
	}, writeTool, handleDeleteBuildFile)
}

// --- views ---

// artifactView is a build's artifact: what its factory made, and where an
// agent's own tools fetch it.
type artifactView struct {
	Filename    string         `json:"filename"`
	Size        int64          `json:"size"`
	SHA256      string         `json:"sha256"`
	MediaType   string         `json:"mediaType,omitempty"`
	Format      string         `json:"format,omitempty"`
	Platform    string         `json:"platform,omitempty"`
	Traits      []string       `json:"traits,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Deleted     bool           `json:"deleted,omitempty"`
	DownloadURL string         `json:"downloadUrl,omitempty"`
}

type buildErrorView struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// buildRowView is one build as the list shows it.
type buildRowView struct {
	ID                  string          `json:"id"`
	Description         string          `json:"description"`
	Factory             string          `json:"factory"`
	Target              string          `json:"target"`
	Kind                string          `json:"kind,omitempty"`
	Platform            string          `json:"platform"`
	State               string          `json:"state"`
	NewSessionsDisabled bool            `json:"newSessionsDisabled,omitempty"`
	Instance            string          `json:"instance,omitempty"`
	Error               *buildErrorView `json:"error,omitempty"`
	Artifact            *artifactView   `json:"artifact,omitempty"`
	CreatedBy           string          `json:"createdBy"`
	CreatedAt           string          `json:"createdAt"`
	StartedAt           string          `json:"startedAt,omitempty"`
	FinishedAt          string          `json:"finishedAt,omitempty"`
}

type buildStageView struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	State      string `json:"state"`
	Message    string `json:"message,omitempty"`
	StartedAt  string `json:"startedAt,omitempty"`
	FinishedAt string `json:"finishedAt,omitempty"`
}

// buildConnectionView is one connection as the factory got it: the channel's
// settings, and the factory's parameters for it.
type buildConnectionView struct {
	Channel     string         `json:"channel"`
	Kind        string         `json:"kind"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Settings    map[string]any `json:"settings"`
	Values      map[string]any `json:"values,omitempty"`
	Failover    map[string]any `json:"failover,omitempty"`
}

type buildFailoverView struct {
	Enabled       bool   `json:"enabled"`
	FailAfter     int    `json:"failAfter"`
	FailFor       string `json:"failFor"`
	Wrap          bool   `json:"wrap"`
	CyclePause    string `json:"cyclePause"`
	FailbackAfter string `json:"failbackAfter"`
}

type buildExitCodeView struct {
	ExitCode    int    `json:"exitCode"`
	Code        int    `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// buildLogView is a page of a build's log as text. A page is larger than the
// room it has here when a factory sends big chunks: what does not fit is left
// out from the page's start (its end is where a failure says why), and said.
type buildLogView struct {
	Live    bool   `json:"live"`
	Text    string `json:"text"`
	Cursor  int    `json:"cursor"`
	More    bool   `json:"more,omitempty"`
	Trimmed int    `json:"trimmed,omitempty"`
	LeftOut int    `json:"linesLeftOut,omitempty"`
}

type buildInputRefView struct {
	Key          string         `json:"key"`
	Source       string         `json:"source,omitempty"`
	BuildID      string         `json:"buildId,omitempty"`
	FileID       string         `json:"fileId,omitempty"`
	Description  string         `json:"description,omitempty"`
	Factory      string         `json:"factory,omitempty"`
	Target       string         `json:"target,omitempty"`
	Filename     string         `json:"filename"`
	Size         int            `json:"size"`
	SHA256       string         `json:"sha256"`
	Format       string         `json:"format,omitempty"`
	Platform     string         `json:"platform"`
	Traits       []string       `json:"traits,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	BuildDeleted bool           `json:"buildDeleted,omitempty"`
}

type buildSummaryView struct {
	ID          string `json:"id"`
	Description string `json:"description,omitempty"`
	Factory     string `json:"factory"`
	Target      string `json:"target"`
	Kind        string `json:"kind,omitempty"`
	Platform    string `json:"platform"`
	State       string `json:"state"`
	Format      string `json:"format,omitempty"`
	Filename    string `json:"filename,omitempty"`
	CreatedAt   string `json:"createdAt"`
}

type buildRecipeSummaryView struct {
	RecipeID   string `json:"recipeId,omitempty"`
	RecipeName string `json:"recipeName,omitempty"`
	StepCount  int    `json:"stepCount"`
}

// buildDetailView is one build in full: the row, and what its page shows
// beside it.
type buildDetailView struct {
	buildRowView
	SchemaVersion int                     `json:"schemaVersion"`
	CurrentStage  string                  `json:"currentStage,omitempty"`
	Stages        []buildStageView        `json:"stages,omitempty"`
	Commands      []string                `json:"commands,omitempty"`
	Values        map[string]any          `json:"values,omitempty"`
	Inputs        []buildInputRefView     `json:"inputs,omitempty"`
	BundledInto   []buildSummaryView      `json:"bundledInto,omitempty"`
	Recipe        *buildRecipeSummaryView `json:"recipe,omitempty"`
	Connections   []buildConnectionView   `json:"connections,omitempty"`
	// TargetConnections are its connections a target can be added to (a bind
	// kind): what add_minion_target's conn and values take.
	TargetConnections []bindConnectionView `json:"targetConnections,omitempty"`
	Failover          *buildFailoverView   `json:"failover,omitempty"`
	MaxTasks          *int                 `json:"maxTasks,omitempty"`
	Compression       string               `json:"compression,omitempty"`
	UniqueErrorCodes  bool                 `json:"uniqueErrorCodes,omitempty"`
	CommandLoader     bool                 `json:"commandLoader,omitempty"`
	ErrorCodes        []buildExitCodeView  `json:"errorCodes,omitempty"`
	PersistedSession  string               `json:"persistedSession,omitempty"`
	PinnedInstance    string               `json:"pinnedInstance,omitempty"`
	FactoryVersion    string               `json:"factoryVersion,omitempty"`
	Deadline          string               `json:"deadline"`
	Warnings          []string             `json:"warnings,omitempty"`
	CancelledBy       string               `json:"cancelledBy,omitempty"`
	Log               *buildLogView        `json:"log,omitempty"`
	// Request is the factory.build payload as it went, when asked for.
	Request string   `json:"request,omitempty"`
	Notes   []string `json:"notes,omitempty"`
}

// buildResultView is what a write on a build answers: the build as it is
// now, and what to do next where there is a next.
type buildResultView struct {
	buildRowView
	Notes []string `json:"notes,omitempty"`
}

func toArtifactView(buildID string, a *model.BuildArtifact) *artifactView {
	v := &artifactView{
		Filename:    a.Filename,
		Size:        int64(a.Size),
		SHA256:      a.Sha256,
		MediaType:   deref(a.MediaType),
		Format:      a.Format,
		Platform:    a.Platform,
		Deleted:     a.Deleted,
		DownloadURL: strings.ReplaceAll(buildArtifactPath, ":id", buildID),
	}
	if len(a.Traits) > 0 {
		v.Traits = a.Traits
	}
	if m, ok := a.Metadata.(map[string]any); ok && len(m) > 0 {
		v.Metadata = m
	}
	return v
}

func toBuildRowView(b *model.Build) buildRowView {
	isBundle := b.Kind == protocol.BuildKindBundle
	v := buildRowView{ID: b.ID, Description: b.Description, Factory: b.ModuleName, Target: b.Target, Kind: b.Kind, Platform: b.Platform, State: b.State,
		NewSessionsDisabled: !isBundle && !b.AllowNewSessions,
		// The instance that built it, or the one it is pinned to while queued.
		Instance: firstOf(b.Instance, b.PinnedInstance), CreatedBy: actorName(b.CreatedBy), CreatedAt: b.CreatedAt,
		StartedAt: deref(b.StartedAt), FinishedAt: deref(b.FinishedAt)}
	if b.Error != nil {
		v.Error = &buildErrorView{Code: b.Error.Code, Message: b.Error.Message}
	}
	if a := b.Artifact; a != nil && !a.Deleted {
		v.Artifact = toArtifactView(b.ID, a)
	}
	return v
}

func toBuildDetailRow(b *model.Build) *buildDetailView {
	v := &buildDetailView{buildRowView: toBuildRowView(b), SchemaVersion: b.SchemaVersion, CurrentStage: currentStage(b.Stages),
		Commands: b.Commands, Values: valuesOf(b.Values), MaxTasks: b.MaxTasks, Compression: deref(b.Compression),
		UniqueErrorCodes: b.UniqueErrorCodes, CommandLoader: b.CommandLoader, PersistedSession: deref(b.PersistedSession), PinnedInstance: deref(b.PinnedInstance),
		FactoryVersion: deref(b.FactoryVersion), Deadline: b.Deadline, Warnings: b.Warnings, CancelledBy: actorName(b.CancelledBy)}
	if b.Artifact != nil && b.Artifact.Deleted {
		v.Artifact = toArtifactView(b.ID, b.Artifact)
	}
	for _, st := range b.Stages {
		v.Stages = append(v.Stages, buildStageView{ID: st.ID, Label: st.Label, State: st.State, Message: deref(st.Message),
			StartedAt: deref(st.StartedAt), FinishedAt: deref(st.FinishedAt)})
	}
	v.Connections = connectionViews(b)
	if f, ok := b.Failover.(protocol.BuildFailover); ok {
		v.Failover = &buildFailoverView{Enabled: f.Enabled, FailAfter: f.FailAfter, FailFor: f.FailFor, Wrap: f.Wrap,
			CyclePause: f.CyclePause, FailbackAfter: f.FailbackAfter}
	}
	for _, e := range b.ErrorCodes {
		v.ErrorCodes = append(v.ErrorCodes, buildExitCodeView{ExitCode: e.ExitCode, Code: e.Code, Label: e.Label, Description: deref(e.Description)})
	}
	for _, in := range b.Inputs {
		ir := buildInputRefView{
			Key: in.Key, Source: in.Source, BuildID: deref(in.BuildID), FileID: deref(in.FileID),
			Description: in.Description, Factory: in.ModuleName, Target: in.Target,
			Filename: in.Filename, Size: in.Size, SHA256: in.Sha256, Format: in.Format, Platform: in.Platform,
			Traits: in.Traits, BuildDeleted: in.BuildDeleted,
		}
		if m, ok := in.Metadata.(map[string]any); ok && len(m) > 0 {
			ir.Metadata = m
		}
		v.Inputs = append(v.Inputs, ir)
	}
	for _, d := range b.BundledInto {
		v.BundledInto = append(v.BundledInto, buildSummaryView{
			ID: d.ID, Description: d.Description, Factory: d.ModuleName, Target: d.Target, Kind: d.Kind,
			Platform: d.Platform, State: d.State, Format: deref(d.Format), Filename: deref(d.Filename), CreatedAt: d.CreatedAt,
		})
	}
	if b.RecipeSnapshot != nil {
		steps := 0
		for _, n := range b.RecipeSnapshot.Nodes {
			if n.Kind != models.RecipeNodeKindInput {
				steps++
			}
		}
		v.Recipe = &buildRecipeSummaryView{
			RecipeID:   deref(b.RecipeSnapshot.RecipeID),
			RecipeName: b.RecipeSnapshot.RecipeName,
			StepCount:  steps,
		}
	}
	return v
}

// currentStage is the stage a running build is on: the first not done, or
// the last.
func currentStage(stages []*model.BuildStage) string {
	for i, st := range stages {
		if st.State == "RUNNING" || st.State == "PENDING" {
			return st.Label
		}
		if i == len(stages)-1 {
			return st.Label
		}
	}
	return ""
}

// connectionViews reads a build's connections as the resolver maps them
// ([]protocol.BuildConnection, what the factory got) with the operators' notes
// beside them.
func connectionViews(b *model.Build) []buildConnectionView {
	items, _ := b.Connections.([]protocol.BuildConnection)
	out := make([]buildConnectionView, 0, len(items))
	for i, c := range items {
		v := buildConnectionView{Channel: c.Endpoint.Channel.ModuleName, Kind: c.Endpoint.Kind, Name: c.Endpoint.Name,
			Settings: valuesOf(c.Endpoint.Params)}
		// The factory's parameters as it got them; none is no key, not {}.
		if c.Values != nil {
			v.Values = valuesOf(c.Values)
		}
		if i < len(b.ConnectionDescriptions) {
			v.Description = b.ConnectionDescriptions[i]
		}
		if c.Failover != nil {
			m := map[string]any{"fail_after": c.Failover.FailAfter}
			if c.Failover.Auto != nil {
				m["auto"] = *c.Failover.Auto
			}
			v.Failover = m
		}
		out = append(out, v)
	}
	return out
}

// --- reading ---

// factoryKindView is a factory kind as the list of them shows it: what it
// builds and on which instances.
type factoryKindView struct {
	Factory           string                `json:"factory"`
	Version           int                   `json:"version"`
	PersistedSessions bool                  `json:"persistedSessions,omitempty"`
	Failover          bool                  `json:"failover,omitempty"`
	MaxTasks          bool                  `json:"maxTasks,omitempty"`
	Compression       []string              `json:"compression,omitempty"`
	Targets           []factoryTargetView   `json:"targets"`
	Instances         []factoryInstanceView `json:"instances,omitempty"`
}

type factoryTargetView struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind,omitempty"`
	Label     string   `json:"label"`
	Format    string   `json:"format,omitempty"`
	Platforms []string `json:"platforms"`
	Channels  []string `json:"channels,omitempty"`
}

type factoryInstanceView struct {
	Instance string `json:"instance"`
	Version  string `json:"version"`
	Dev      bool   `json:"dev,omitempty"`
	Current  bool   `json:"current"`
}

func toFactoryKindView(k *model.FactoryKind) factoryKindView {
	v := factoryKindView{Factory: k.ModuleName}
	if s := k.Schema; s != nil {
		v.Version, v.PersistedSessions, v.Failover, v.MaxTasks, v.Compression = s.Version, s.PersistedSessions, s.Failover, s.MaxTasks, s.Compression
		for _, t := range s.Targets {
			tv := factoryTargetView{ID: t.ID, Kind: t.Kind, Label: t.Label, Format: t.Format, Platforms: t.Platforms}
			for _, c := range t.Channels {
				tv.Channels = append(tv.Channels, c.ModuleName)
			}
			v.Targets = append(v.Targets, tv)
		}
	}
	for _, i := range k.Instances {
		v.Instances = append(v.Instances, factoryInstanceView{Instance: i.Instance, Version: i.Version, Dev: i.Dev, Current: i.Current})
	}
	return v
}

// buildSchemaView is one factory's build schema as a build follows it: what
// create_build takes for it.
type buildSchemaView struct {
	Factory            string               `json:"factory"`
	Instance           string               `json:"instance,omitempty"`
	Version            int                  `json:"version"`
	PersistedSessions  bool                 `json:"persistedSessions,omitempty"`
	Failover           bool                 `json:"failover,omitempty"`
	MaxTasks           bool                 `json:"maxTasks,omitempty"`
	Compression        []string             `json:"compression,omitempty"`
	ErrorCodesPerBuild bool                 `json:"errorCodesPerBuild,omitempty"`
	Fields             []fieldView          `json:"fields,omitempty"`
	Metadata           []fieldView          `json:"metadata,omitempty"`
	Targets            []buildTargetView    `json:"targets"`
	Commands           []buildCommandView   `json:"commands,omitempty"`
	ErrorCodes         []buildErrorCodeView `json:"errorCodes,omitempty"`
	Channels           []buildChannelView   `json:"channels,omitempty"`
	Notes              []string             `json:"notes,omitempty"`
}

// buildErrorCodeView is a factory's error code as its schema declares it: a
// build's minion exits with it (buildExitCodeView is the one a build drew).
type buildErrorCodeView struct {
	Code        int    `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Fixed       bool   `json:"fixed,omitempty"`
}

type buildArtifactAcceptsView struct {
	Formats       []string `json:"formats,omitempty"`
	Platforms     []string `json:"platforms,omitempty"`
	Traits        []string `json:"traits,omitempty"`
	ExcludeTraits []string `json:"excludeTraits,omitempty"`
	Metadata      []string `json:"metadata,omitempty"`
}

type buildTargetInputView struct {
	Key                  string                    `json:"key"`
	Label                string                    `json:"label"`
	Description          string                    `json:"description,omitempty"`
	Required             bool                      `json:"required,omitempty"`
	Multiple             bool                      `json:"multiple,omitempty"`
	MaxItems             int                       `json:"maxItems,omitempty"`
	Accepts              *buildArtifactAcceptsView `json:"accepts,omitempty"`
	AllowFiles           bool                      `json:"allowFiles,omitempty"`
	RequireBuildFilename bool                      `json:"requireBuildFilename,omitempty"`
	AcceptFiles          []string                  `json:"acceptFiles,omitempty"`
	MaxFileSize          int                       `json:"maxFileSize,omitempty"`
	FileMetadata         []fieldView               `json:"fileMetadata,omitempty"`
}

type buildTargetView struct {
	ID             string                   `json:"id"`
	Kind           string                   `json:"kind,omitempty"`
	Label          string                   `json:"label"`
	Description    string                   `json:"description,omitempty"`
	Format         string                   `json:"format,omitempty"`
	Platforms      []string                 `json:"platforms"`
	PlatformFrom   string                   `json:"platformFrom,omitempty"`
	Traits         []string                 `json:"traits,omitempty"`
	OptionalTraits []string                 `json:"optionalTraits,omitempty"`
	Inputs         []buildTargetInputView   `json:"inputs,omitempty"`
	Fields         []fieldView              `json:"fields,omitempty"`
	Metadata       []fieldView              `json:"metadata,omitempty"`
	Channels       []buildTargetChannelView `json:"channels,omitempty"`
}

type buildTargetChannelView struct {
	Channel  string   `json:"channel"`
	Versions []int    `json:"versions,omitempty"`
	Kinds    []string `json:"kinds"`
}

// buildCommandView is a command as a build picks it; its params are what
// queue_minion_task takes, not what a build does.
type buildCommandView struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Default     bool     `json:"default,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Legacy      bool     `json:"legacy,omitempty"`
	Composite   bool     `json:"composite,omitempty"`
	Uses        []string `json:"uses,omitempty"`
	// Platforms when the command is on some alone; empty: every one.
	Platforms []string `json:"platforms,omitempty"`
}

// buildChannelView is a channel as a factory's build takes its parameters:
// by connection kind.
type buildChannelView struct {
	Channel  string                 `json:"channel"`
	Versions []int                  `json:"versions,omitempty"`
	Kinds    []buildChannelKindView `json:"kinds"`
}

type buildChannelKindView struct {
	Kind   string      `json:"kind"`
	Fields []fieldView `json:"fields"`
}

// Without factory the kinds are listed, to choose from; with it, the schema a
// build follows: the kind's, or an instance's (a build pinned to it follows
// that one), for one target when one is named.
func handleGetBuildSchema(ctx context.Context, s *Server, args getBuildSchemaArgs) (toolResult, error) {
	kinds, err := s.deps.Builds.FactoryKinds(ctx)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to read factory kinds: %w", err)
	}
	if args.Factory == "" {
		out := make([]factoryKindView, 0, len(kinds))
		for _, k := range kinds {
			out = append(out, toFactoryKindView(k))
		}
		notes := []string(nil)
		if len(out) == 0 {
			notes = append(notes, "no factory declared a build schema")
		} else {
			notes = append(notes, "Call with factory for a kind's fields, commands and connection parameters.")
		}
		return toolResult{
			Payload: struct {
				Factories []factoryKindView `json:"factories"`
				Notes     []string          `json:"notes,omitempty"`
			}{out, notes},
			Summary: fmt.Sprintf("listed %d factory kinds", len(out)),
		}, nil
	}

	k, err := findFactoryKind(kinds, args.Factory)
	if err != nil {
		return toolResult{}, err
	}
	schema := k.Schema
	if inst := strings.TrimSpace(args.Instance); inst != "" {
		found := false
		for _, i := range k.Instances {
			if strings.EqualFold(i.Instance, inst) {
				schema, found = i.Schema, true
			}
		}
		if !found {
			return toolResult{}, refuse("factory %s has no instance %q; get_build_schema with factory %s lists them", k.ModuleName, inst, k.ModuleName)
		}
	}
	view, err := toBuildSchemaView(k.ModuleName, args.Instance, schema, args.Target)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload: view,
		Summary: fmt.Sprintf("read the build schema of %s", k.ModuleName),
	}, nil
}

func findFactoryKind(kinds []*model.FactoryKind, name string) (*model.FactoryKind, error) {
	for _, k := range kinds {
		if strings.EqualFold(k.ModuleName, strings.TrimSpace(name)) {
			return k, nil
		}
	}
	return nil, refuse("no factory kind %q declared a build schema; have: %s", name, strings.Join(kindNames(kinds), ", "))
}

func kindNames(kinds []*model.FactoryKind) []string {
	names := make([]string, 0, len(kinds))
	for _, k := range kinds {
		names = append(names, k.ModuleName)
	}
	return names
}

func toBuildSchemaView(factory, instance string, schema *model.BuildSchema, target string) (*buildSchemaView, error) {
	if schema == nil {
		return nil, refuse("factory %s declares no build schema now", factory)
	}
	v := &buildSchemaView{Factory: factory, Instance: instance, Version: schema.Version, PersistedSessions: schema.PersistedSessions,
		Failover: schema.Failover, MaxTasks: schema.MaxTasks, Compression: schema.Compression, ErrorCodesPerBuild: schema.ErrorCodesPerBuild,
		Fields: fieldViews(schema.Fields), Metadata: fieldViews(schema.Metadata), Targets: []buildTargetView{}, Commands: []buildCommandView{}}
	var ids []string
	for _, t := range schema.Targets {
		ids = append(ids, t.ID)
		if target != "" && !strings.EqualFold(t.ID, target) {
			continue
		}
		tv := buildTargetView{ID: t.ID, Kind: t.Kind, Label: t.Label, Description: deref(t.Description), Format: t.Format, Platforms: t.Platforms,
			PlatformFrom: deref(t.PlatformFrom), Traits: t.Traits, OptionalTraits: t.OptionalTraits,
			Fields: fieldViews(t.Fields), Metadata: fieldViews(t.Metadata)}
		for _, in := range t.Inputs {
			iv := buildTargetInputView{
				Key: in.Key, Label: in.Label, Description: deref(in.Description), Required: in.Required,
				Multiple: in.Multiple, MaxItems: in.MaxItems,
				AllowFiles: in.AllowFiles, RequireBuildFilename: in.RequireBuildFilename,
				AcceptFiles: in.AcceptFiles, MaxFileSize: in.MaxFileSize,
				FileMetadata: fieldViews(in.FileMetadata),
			}
			if in.Accepts != nil {
				iv.Accepts = &buildArtifactAcceptsView{
					Formats: in.Accepts.Formats, Platforms: in.Accepts.Platforms,
					Traits: in.Accepts.Traits, ExcludeTraits: in.Accepts.ExcludeTraits, Metadata: in.Accepts.Metadata,
				}
			}
			tv.Inputs = append(tv.Inputs, iv)
		}
		for _, c := range t.Channels {
			tv.Channels = append(tv.Channels, buildTargetChannelView{Channel: c.ModuleName, Versions: c.Versions, Kinds: c.Kinds})
		}
		v.Targets = append(v.Targets, tv)
	}
	if target != "" && len(v.Targets) == 0 {
		return nil, refuse("factory %s builds no target %q; have: %s", factory, target, strings.Join(ids, ", "))
	}
	for _, c := range schema.Commands {
		if !forTarget(c, target) {
			continue
		}
		v.Commands = append(v.Commands, buildCommandView{ID: c.ID, Label: c.Label, Description: deref(c.Description), Default: c.Default,
			Required: c.Required, Legacy: c.Legacy, Composite: c.Composite, Uses: c.Uses, Platforms: listFilter(c.Platforms)})
	}
	for _, e := range schema.ErrorCodes {
		v.ErrorCodes = append(v.ErrorCodes, buildErrorCodeView{Code: e.Code, Label: e.Label, Description: deref(e.Description), Fixed: e.Fixed})
	}
	// The factory's parameters for a connection, by the connection kind: the
	// target's channels alone when one is named.
	for _, ch := range schema.Channels {
		if target != "" && !targetHasChannel(v.Targets, ch.ModuleName) {
			continue
		}
		cv := buildChannelView{Channel: ch.ModuleName, Versions: ch.Versions, Kinds: []buildChannelKindView{}}
		for _, kind := range ch.Kinds {
			cv.Kinds = append(cv.Kinds, buildChannelKindView{Kind: kind.Kind, Fields: fieldViews(kind.Fields)})
		}
		v.Channels = append(v.Channels, cv)
	}
	v.Notes = fieldNotes(schema)
	return v, nil
}

// forTarget says whether a command is among a target's builds' commands: the
// resolver computed that (Targets); with no target named, every command is.
func forTarget(c *model.BuildCommand, target string) bool {
	if target == "" {
		return true
	}
	return containsFold(c.Targets, target)
}

func targetHasChannel(targets []buildTargetView, channel string) bool {
	for _, t := range targets {
		for _, c := range t.Channels {
			if strings.EqualFold(c.Channel, channel) {
				return true
			}
		}
	}
	return false
}

// fieldNotes say what the values of special fields are, once each: a file
// field's a build file's id, a credential field's a credential's.
func fieldNotes(s *model.BuildSchema) []string {
	is := func(want protocol.FieldType) bool {
		fields := append([]*model.ModuleField{}, s.Fields...)
		for _, t := range s.Targets {
			fields = append(fields, t.Fields...)
		}
		for _, f := range fields {
			if f != nil && f.Type == string(want) {
				return true
			}
		}
		return false
	}
	hasAllowFilesInput := false
	for _, t := range s.Targets {
		for _, in := range t.Inputs {
			if in != nil && in.AllowFiles {
				hasAllowFilesInput = true
				break
			}
		}
	}
	var notes []string
	if is(protocol.FieldFile) {
		notes = append(notes, "a file field takes a build file's id: POST /api/v1/mcp/build-files answers it, list_build_files lists the operation's")
	}
	if hasAllowFilesInput {
		notes = append(notes, "an allowFiles input slot takes {\"file_id\": \"...\", \"filename\": \"...\"}: POST /api/v1/mcp/build-files answers it, list_build_files lists the operation's")
	}
	if is(protocol.FieldCredential) || is(protocol.FieldCredentialList) {
		notes = append(notes, "a credential field takes a credential's id")
	}
	return notes
}

// spelledAs is each of sent as known spells it. The checks take a state in
// any case, and the lists' filters match it exactly ($in): "failed" passed
// the check and matched no build.
func spelledAs(sent, known []string) []string {
	if len(sent) == 0 {
		return nil
	}
	out := make([]string, 0, len(sent))
	for _, s := range sent {
		for _, k := range known {
			if strings.EqualFold(s, k) {
				s = k
				break
			}
		}
		out = append(out, s)
	}
	return out
}

func boolCount(values ...bool) int {
	n := 0
	for _, v := range values {
		if v {
			n++
		}
	}
	return n
}

func handleFindBuilds(ctx context.Context, s *Server, args findBuildsArgs) (toolResult, error) {
	if err := checkBuildStates(args.States); err != nil {
		return toolResult{}, err
	}
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.Builds.Builds(ctx, opID.String(), optionalString(args.Search), spelledAs(args.States, buildStates), listFilter(args.Factories),
		listFilter(args.Targets), listFilter(args.Platforms), listFilter(args.Kinds), listFilter(args.Formats), listFilter(args.Traits),
		&limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list builds", err)
	}
	// Edges, not Nodes: the resolver fills the edges alone, and nodes is a
	// GraphQL field resolver that copies them, which a call in-process never
	// reaches.
	items, cursors := make([]buildRowView, 0, len(conn.Edges)), make([]string, 0, len(conn.Edges))
	for _, e := range conn.Edges {
		if e != nil && e.Node != nil {
			items, cursors = append(items, toBuildRowView(e.Node)), append(cursors, e.Cursor)
		}
	}
	var notes []string
	if len(items) == 0 && conn.TotalCount == 0 {
		notes = append(notes, "no build matches")
	}
	result, err := newPage(items, endCursor(conn.PageInfo), append(notes, totalNote(conn.TotalCount, len(items))...)...)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed builds (%d shown of %d)", len(items), conn.TotalCount),
	}, nil
}

// loadBuild fetches a build and applies the key's scope and role ceiling, as
// loadHost does: the resolver authorizes the owner against the build's
// operation, but it knows nothing of the key's scope list.
func (s *Server) loadBuild(ctx context.Context, id string, minRole models.OperationRole) (*model.Build, *uuid.UUID, error) {
	b, err := s.deps.Builds.Build(ctx, id)
	if err != nil {
		return nil, nil, toolError("failed to read build", err)
	}
	if b == nil {
		return nil, nil, refuseNotFound("build not found: %s (find_builds lists the operation's)", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, b.OperationID, minRole)
	if err != nil {
		return nil, nil, err
	}
	return b, opID, nil
}

func handleGetBuild(ctx context.Context, s *Server, args getBuildArgs) (toolResult, error) {
	b, opID, err := s.loadBuild(ctx, args.BuildID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	view, err := s.buildDetail(ctx, b, args.LogAfter, args.Request)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     view,
		OperationID: opID,
		Summary:     fmt.Sprintf("read build %s (%s, %s)", shortID(b.ID), b.State, b.Target),
	}, nil
}

// buildDetail is one build in full: the record as its page shows it, a page
// of its log, and when asked the request its factory got.
func (s *Server) buildDetail(ctx context.Context, b *model.Build, logAfter *int, request bool) (*buildDetailView, error) {
	v := toBuildDetailRow(b)
	if b.State != models.BuildStateQueued {
		log, err := s.deps.Builds.BuildLog(ctx, b.ID, logAfter)
		if err != nil {
			return nil, fmt.Errorf("failed to read the build log: %w", err)
		}
		if log != nil {
			v.Log = logViewOf(log, maxBuildLogBytes)
		}
	}
	// The note that a request was cut is written before the fit with the
	// request's whole length, and rewritten after it with the length shown:
	// never longer, so the rewrite keeps the answer in the budget.
	cutNote := -1
	if request && b.Request != nil {
		v.Request = string(trimPartialRune([]byte((*b.Request)[:min(len(*b.Request), maxBuildRequestBytes)])))
		cutNote = len(v.Notes)
		v.Notes = append(v.Notes, requestCutNote(len(*b.Request), len(*b.Request)))
	}
	if s.deps.MinionTargets != nil {
		if conns, err := s.deps.MinionTargets.BindConnections(ctx, b); err != nil {
			v.Notes = append(v.Notes, "its target connections could not be read")
		} else if len(conns) > 0 {
			v.TargetConnections = bindConnectionViews(conns)
			v.Notes = append(v.Notes, "a target is added to one of targetConnections with add_minion_target")
		}
	}
	if a := v.Artifact; a != nil && a.DownloadURL != "" {
		v.Notes = append(v.Notes, "the artifact is fetched from artifact.downloadUrl with your agent key (Authorization: Bearer)")
	}
	shrinkToFit(v)
	if cutNote >= 0 {
		if len(v.Request) < len(*b.Request) {
			v.Notes[cutNote] = requestCutNote(len(*b.Request), len(v.Request))
		} else {
			v.Notes = append(v.Notes[:cutNote], v.Notes[cutNote+1:]...)
		}
	}
	return v, nil
}

// requestCutNote says how much of a build's request is shown.
func requestCutNote(size, shown int) string {
	return fmt.Sprintf("The request is %d bytes; its first %d are shown, and all of it is on the build's JSON tab", size, shown)
}

// Room a get_build gives its two texts. The log is read a page at a time, so
// what is left out here is kept short; the request is shown whole when it
// fits, and its end is on the build's JSON tab when it does not.
const (
	maxBuildLogBytes     = 16 << 10
	maxBuildRequestBytes = 28 << 10
)

// logViewOf renders a page of a build's log as text, its last lines within
// maxBytes; the rest of the page is left out and counted.
func logViewOf(page *model.BuildLog, maxBytes int) *buildLogView {
	lines := make([]string, 0, len(page.Lines))
	for _, l := range page.Lines {
		switch {
		case l.Missing != nil && *l.Missing > 0:
			lines = append(lines, fmt.Sprintf("-- %d lines missing --", *l.Missing))
		case l.Missing != nil:
			lines = append(lines, "-- lines missing --")
		case deref(l.Step) != "":
			lines = append(lines, "["+*l.Step+"] "+l.Text)
		default:
			lines = append(lines, l.Text)
		}
	}
	v := &buildLogView{Live: page.Live, Cursor: page.Cursor, More: page.More, Trimmed: page.Trimmed}
	v.Text, v.LeftOut = lastLines(lines, maxBytes)
	return v
}

// lastLines is the end of lines that fits in maxBytes, and how many of them
// went before it.
func lastLines(lines []string, maxBytes int) (string, int) {
	total, first := 0, len(lines)
	for first > 0 && total+len(lines[first-1])+1 <= maxBytes {
		first--
		total += len(lines[first]) + 1
	}
	return strings.Join(lines[first:], "\n"), first
}

// shrinkToFit keeps a build in the tool result's budget when its record is a
// large one: the log gives up its first lines (a page is read again with
// log_after), then the request its end. Both are measured as the answer
// encodes them: a request is JSON text, and each quote in it takes two
// bytes there. It used to weigh the record alone, so a large record with a
// request went out over the budget. A record that is over the budget alone
// goes as it is, as any other tool's would, without its log's text or its
// request.
func shrinkToFit(v *buildDetailView) {
	over := func() int {
		encoded, err := encodeResult(v)
		if err != nil {
			return 0
		}
		return len(encoded) - MaxResponseBytes
	}
	// Each pass cuts at least what is over, as raw text: escaping only adds
	// to it, so a pass or two fits.
	for n := over(); n > 0 && v.Log != nil && v.Log.Text != ""; n = over() {
		text, leftOut := lastLines(strings.Split(v.Log.Text, "\n"), max(0, len(v.Log.Text)-n))
		v.Log.Text, v.Log.LeftOut = text, v.Log.LeftOut+leftOut
	}
	for n := over(); n > 0 && v.Request != ""; n = over() {
		v.Request = string(trimPartialRune([]byte(v.Request[:max(0, len(v.Request)-n)])))
	}
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
