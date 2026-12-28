package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The file browser (docs: contracts/file-browser): what core's minions have
// seen of a machine's file system, from its sessions' tasks' results. Read as
// a folder or searched across the machine; refreshed and fetched through the
// session's commands for the file actions (run_file_action: commands
// allowed). Deleting and streams are left to queue_minion_task.

// fileActions are run_file_action's actions: the protocol's action each
// runs, and whether it takes a path.
var fileActions = map[string]struct {
	action string
	path   bool
}{
	"list":     {protocol.ActionListDir, true},
	"walk":     {protocol.ActionWalkDir, true},
	"volumes":  {protocol.ActionListVolumes, false},
	"download": {protocol.ActionDownloadFile, true},
	"upload":   {protocol.ActionUploadFile, true},
}

type browseFilesArgs struct {
	SessionID   string `json:"session_id,omitempty"   jsonschema:"Session id; omit for the one the operator has open (and the folder they have open in its file browser)."`
	Path        string `json:"path,omitempty"         jsonschema:"The folder; omitted: the machine's roots (or the operator's open folder)."`
	Search      string `json:"search,omitempty"       jsonschema:"Only the names in the folder holding it."`
	SortBy      string `json:"sort_by,omitempty"      jsonschema:"name (default), size or modified."`
	Desc        bool   `json:"desc,omitempty"         jsonschema:"The other way round: the largest or the newest first."`
	ShowDeleted bool   `json:"show_deleted,omitempty" jsonschema:"Also the entries gone since: deleted, or no longer listed."`
	FoldersOnly bool   `json:"folders_only,omitempty" jsonschema:"Only the folders."`
	Limit       int    `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type searchFilesArgs struct {
	SessionID   string `json:"session_id,omitempty"   jsonschema:"Session id; omit for the one the operator has open."`
	Query       string `json:"query"                  jsonschema:"A part of a name, or a glob (* and ?), any case: id_rsa, *.kdbx, web.config."`
	Host        string `json:"host,omitempty"         jsonschema:"Optional SMB server host (e.g. filesrv) to search that network share snapshot instead of the local machine."`
	ShowDeleted bool   `json:"show_deleted,omitempty" jsonschema:"Also the entries gone since."`
	Limit       int    `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type runFileActionArgs struct {
	IdempotencyKey
	SessionID   string `json:"session_id"             jsonschema:"The session whose minion does it."`
	Action      string `json:"action"                 jsonschema:"list (a folder), walk (a folder's tree), volumes (the drives), download (a file to core) or upload (a task file to the path)."`
	Path        string `json:"path,omitempty"         jsonschema:"The folder or the file; upload: where the file goes."`
	FileID      string `json:"file_id,omitempty"      jsonschema:"upload: the task file (create_task_file)."`
	Overwrite   bool   `json:"overwrite,omitempty"    jsonschema:"upload: replace a file already there."`
	MaxRate     *int64 `json:"max_rate,omitempty"     jsonschema:"download, upload: the most the file moves, bytes a second (1048576: 1 MiB a second); 0 for none. Omitted: the command's default."`
	Credential  string `json:"credential,omitempty"   jsonschema:"Optional operation credential ID for accessing an unmounted SMB network share (\\\\host\\share\\...)."`
	Command     string `json:"command,omitempty"      jsonschema:"The session's command to run it with; omitted: the first with the action (list_session_commands)."`
	WaitSeconds int    `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for it to end; a download then answers with its file id."`
}

func registerFileBrowserTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "browse_files",
		Description: "A folder of a session's machine as core's minions have seen it (no command runs): its entries, when " +
			"it was last listed and by whom, the files core keeps of each (file ids for read_minion_file).",
	}, readTool, handleBrowseFiles)

	register(s, &mcp.Tool{
		Name:        "search_files",
		Description: "Find files and folders anywhere on a session's machine by name or glob, among those core's minions have seen.",
	}, readTool, handleSearchFiles)

	register(s, &mcp.Tool{
		Name: "run_file_action",
		Description: "Have a session's minion list a folder, walk a tree, list its drives, download a file to core, or " +
			"upload a task file: the session's command for it, its args filled. Needs a key that allows commands.",
	}, commandTool, handleRunFileAction)
}

// fsEntryView is an entry as an agent reads it.
type fsEntryView struct {
	Path     string `json:"path"`
	Type     string `json:"type"`
	Size     *int   `json:"size,omitempty"`
	Modified string `json:"modified,omitempty"`
	Mode     string `json:"mode,omitempty"`
	Owner    string `json:"owner,omitempty"`
	Target   string `json:"target,omitempty"`
	Hidden   bool   `json:"hidden,omitempty"`
	// Gone: how it went (deleted, not_listed).
	Gone string `json:"gone,omitempty"`
	// A folder: when it was last listed, by which session as whom; or why
	// it could not be.
	Listed  string `json:"listed,omitempty"`
	ListErr string `json:"listError,omitempty"`
	// Files core keeps of it: read them with read_minion_file.
	FileIDs  []string `json:"fileIds,omitempty"`
	Uploaded int      `json:"uploads,omitempty"`
	Volume   string   `json:"volume,omitempty"`
}

func toFsEntryView(e *model.FsEntry) fsEntryView {
	v := fsEntryView{Path: e.Path, Type: e.Type, Size: e.Size, Mode: deref(e.Mode), Owner: deref(e.Owner), Target: deref(e.Target),
		Hidden: e.Hidden, Gone: deref(e.GoneHow), Uploaded: len(e.Uploaded)}
	if e.Modified != nil {
		v.Modified = time.Unix(int64(*e.Modified), 0).UTC().Format(time.RFC3339)
	}
	if e.ListedAt != nil {
		v.Listed = *e.ListedAt + byWhom(e.ListedBy)
	}
	if e.ListErr != nil {
		v.ListErr = *e.ListErr + byWhom(e.ListErrBy)
	}
	for _, d := range e.Downloaded {
		if d.FileID != nil {
			v.FileIDs = append(v.FileIDs, *d.FileID)
		}
	}
	if vol := e.Volume; vol != nil {
		parts := []string{vol.Kind}
		for _, p := range []*string{vol.Label, vol.Fs, vol.Device} {
			if deref(p) != "" {
				parts = append(parts, *p)
			}
		}
		if vol.Size != nil && vol.Free != nil {
			parts = append(parts, fmt.Sprintf("%d of %d bytes free", *vol.Free, *vol.Size))
		}
		if vol.ReadOnly {
			parts = append(parts, "read-only")
		}
		if vol.NoMedia {
			parts = append(parts, "no media")
		}
		v.Volume = strings.Join(parts, ", ")
	}
	return v
}

// byWhom is " by #12 (alice)": the session that said it, as whom.
func byWhom(ref *model.FsTaskRef) string {
	if ref == nil {
		return ""
	}
	out := fmt.Sprintf(" by #%d", ref.Number)
	if deref(ref.User) != "" {
		out += " (" + *ref.User + ")"
	}
	return out
}

// machineView is the sessions that see a session's machine.
type machineView struct {
	Sessions []string `json:"sessions"`
}

func toMachineView(m *model.FsMachine) *machineView {
	if m == nil {
		return nil
	}
	v := &machineView{}
	for _, s := range m.Sessions {
		line := fmt.Sprintf("#%d %s", s.Number, s.ID)
		if deref(s.User) != "" {
			line += " as " + *s.User
		}
		if s.State != "OPEN" {
			line += " (" + strings.ToLower(s.State) + ")"
		}
		v.Sessions = append(v.Sessions, line)
	}
	return v
}

func handleBrowseFiles(ctx context.Context, s *Server, args browseFilesArgs) (toolResult, error) {
	path := strings.TrimSpace(args.Path)
	if path == "" && strings.TrimSpace(args.SessionID) == "" {
		// Following the operator: the folder they have open, if any.
		if current, ok := focus.Read(ctx, s.deps.Cache, gqlctx.AuthFromContext(ctx).UserID); ok {
			path = current.FileBrowserPath
		}
	}
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	sortBy := strings.ToLower(strings.TrimSpace(args.SortBy))
	switch sortBy {
	case "", "name", "size", "modified":
	default:
		return toolResult{}, refuse("sort_by is name, size or modified, not %q", args.SortBy)
	}
	limit := clampPageSize(args.Limit)
	var desc, deleted, foldersOnly *bool
	if args.Desc {
		desc = &args.Desc
	}
	if args.ShowDeleted {
		deleted = &args.ShowDeleted
	}
	if args.FoldersOnly {
		foldersOnly = &args.FoldersOnly
	}
	page, err := s.deps.MinionTasks.FileBrowserEntries(ctx, sess.ID, optionalString(path), optionalString(args.Cursor), &limit,
		optionalString(args.Search), optionalString(sortBy), desc, deleted, foldersOnly)
	if err != nil {
		return toolResult{}, toolError("failed to read the folder", err)
	}
	entries := make([]fsEntryView, 0, len(page.Nodes))
	for _, e := range page.Nodes {
		entries = append(entries, toFsEntryView(e))
	}
	var notes []string
	var folder *fsEntryView
	switch {
	case page.Folder != nil:
		f := toFsEntryView(page.Folder)
		folder = &f
		if f.Listed == "" && f.ListErr == "" {
			notes = append(notes, "no task listed this folder: these are what other listings showed of it; run_file_action list lists it")
		}
	case path != "":
		notes = append(notes, "core has seen nothing of this folder: run_file_action list lists it")
	}
	var machine *machineView
	if path == "" && args.Cursor == "" {
		if m, err := s.deps.MinionTasks.FileBrowser(ctx, sess.ID); err == nil {
			machine = toMachineView(m)
		}
	}
	next := endCursor(page.PageInfo)
	if next != "" {
		notes = append(notes, "more entries follow: cursor reads on")
	}
	opID := parseOp(sess.OperationID)
	return toolResult{
		Payload: struct {
			Machine    *machineView  `json:"machine,omitempty"`
			Folder     *fsEntryView  `json:"folder,omitempty"`
			Entries    []fsEntryView `json:"entries"`
			NextCursor string        `json:"nextCursor,omitempty"`
			Notes      []string      `json:"notes,omitempty"`
		}{machine, folder, entries, next, notes},
		OperationID: opID,
		Summary:     fmt.Sprintf("browsed %s on #%d", orRoots(path), sess.Number),
	}, nil
}

func orRoots(path string) string {
	if path == "" {
		return "the roots"
	}
	return path
}

func handleSearchFiles(ctx context.Context, s *Server, args searchFilesArgs) (toolResult, error) {
	query := strings.TrimSpace(args.Query)
	if query == "" {
		return toolResult{}, refuse("give query: a part of a name, or a glob such as *.kdbx")
	}
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	var deleted *bool
	if args.ShowDeleted {
		deleted = &args.ShowDeleted
	}
	page, err := s.deps.MinionTasks.FileBrowserSearch(ctx, sess.ID, query, optionalString(args.Host), optionalString(args.Cursor), &limit, deleted)
	if err != nil {
		return toolResult{}, toolError("failed to search the machine", err)
	}
	entries := make([]fsEntryView, 0, len(page.Nodes))
	for _, e := range page.Nodes {
		entries = append(entries, toFsEntryView(e))
	}
	var notes []string
	if len(entries) == 0 {
		notes = append(notes, "nothing core's minions have seen matches: what was never listed is not here (run_file_action walk lists a tree)")
	}
	result, err := newPage(entries, endCursor(page.PageInfo), notes...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: parseOp(sess.OperationID),
		Summary:     fmt.Sprintf("searched #%d's files for %s", sess.Number, query),
	}, nil
}

func handleRunFileAction(ctx context.Context, s *Server, args runFileActionArgs) (toolResult, error) {
	what, ok := fileActions[strings.ToLower(strings.TrimSpace(args.Action))]
	if !ok {
		return toolResult{}, refuse("action is list, walk, volumes, download or upload, not %q (delete and streams: queue_minion_task)", args.Action)
	}
	if strings.TrimSpace(args.SessionID) == "" {
		return toolResult{}, refuse("give session_id: an action runs on the session named, never on a guess")
	}
	path := strings.TrimSpace(args.Path)
	if what.path && path == "" {
		return toolResult{}, refuse("give path: the folder or the file")
	}
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	commands, err := s.deps.MinionTasks.MinionSessionCommands(ctx, sess.ID)
	if err != nil {
		return toolResult{}, toolError("failed to read the session's commands", err)
	}
	cmd := pickActionCommand(gqlctx.AuthFromContext(ctx).Agent, commands, what.action, strings.TrimSpace(args.Command))
	if cmd == nil {
		if args.Command != "" {
			return toolResult{}, refuse("the session has no command %q for %s", args.Command, what.action)
		}
		return toolResult{}, refuse("session #%d's minion has no command for %s", sess.Number, what.action)
	}
	values := map[string]any{}
	if what.path {
		values[protocol.ParamPath] = path
	}
	if what.action == protocol.ActionUploadFile {
		if strings.TrimSpace(args.FileID) == "" {
			return toolResult{}, refuse("give file_id: the task file to send (create_task_file)")
		}
		values["file"], values["overwrite"] = strings.TrimSpace(args.FileID), args.Overwrite
	}
	if args.MaxRate != nil {
		// Given, it goes as any param, 0 for none; omitted, the command's
		// default applies. A cap asked of a command that declares none is
		// said here, in words, rather than as a field the command lacks.
		if *args.MaxRate < 0 {
			return toolResult{}, refuse("max_rate is bytes a second, 0 for none: not %d", *args.MaxRate)
		}
		if !declares(cmd, protocol.ParamMaxRate) {
			return toolResult{}, refuse("%s takes no max_rate: its file moves as fast as the connection carries", cmd.ID)
		}
		values[protocol.ParamMaxRate] = *args.MaxRate
	}
	if cred := strings.TrimSpace(args.Credential); cred != "" {
		if !declares(cmd, protocol.ParamCredential) {
			return toolResult{}, refuse("%s takes no credential: use a session whose file commands support network share credentials", cmd.ID)
		}
		values[protocol.ParamCredential] = cred
	}
	queued, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sess.ID, Command: cmd.ID, Args: values,
		WaitSeconds: args.WaitSeconds})
	if err != nil {
		return toolResult{}, err
	}
	if what.action == protocol.ActionDownloadFile {
		if full, ok := queued.Payload.(minionTaskView); ok && len(full.Files) > 0 && full.State == models.MinionTaskDone {
			full.Notes = append(full.Notes, "read it with read_minion_file: file id "+full.Files[0].ID)
			full.fitBudget()
			queued.Payload = full
		}
	}
	queued.Summary = fmt.Sprintf("%s on #%d: %s", args.Action, sess.Number, orRoots(path))
	return queued, nil
}

// pickActionCommand is the command a file action runs: the one named, when
// it has the action, else the session's first with it (the factory's
// preference) that the key may give; never a legacy one. One named that the
// key may not give is picked, for queue_minion_task to refuse by name.
func pickActionCommand(agent *gqlctx.AgentInfo, commands []*model.BuildCommand, action, named string) *model.BuildCommand {
	var first *model.BuildCommand
	for _, c := range commands {
		if deref(c.Action) != action || c.Legacy {
			continue
		}
		if named != "" {
			if c.ID == named {
				return c
			}
			continue
		}
		if agent.MayRun(c.ID) {
			return c
		}
		if first == nil {
			first = c
		}
	}
	// None the key may give: the first, whose refusal names the key's list.
	return first
}

// declares reports whether the command declares a param of that key.
func declares(cmd *model.BuildCommand, key string) bool {
	for _, p := range cmd.Params {
		if p != nil && p.Key == key {
			return true
		}
	}
	return false
}

// parseOp is an operation id for attribution; nil when it does not parse.
func parseOp(id string) *uuid.UUID {
	op, err := uuid.Parse(id)
	if err != nil {
		return nil
	}
	return &op
}
