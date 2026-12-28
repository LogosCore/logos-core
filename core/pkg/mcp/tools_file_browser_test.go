package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// browserWorld adds the file browser to taskWorld's tasks.
type browserWorld struct {
	*taskWorld
	gotPath  *string
	gotQuery string
}

func (b *browserWorld) FileBrowser(context.Context, string) (*model.FsMachine, error) {
	return &model.FsMachine{Sessions: []*model.FsMachineSession{{ID: "s1", Number: 12, User: strPtr("root"), State: "OPEN"},
		{ID: "s2", Number: 9, User: strPtr("www-data"), State: "CLOSED"}}}, nil
}

func (b *browserWorld) FileBrowserEntries(_ context.Context, _ string, path, _ *string, _ *int, _, _ *string, _, _, _ *bool) (*model.FsEntryPage, error) {
	b.gotPath = path
	size, mod, fid := 2048, 1765270800, "file-1"
	listed := "2026-12-09T08:00:00Z"
	return &model.FsEntryPage{
		Folder: &model.FsEntry{Path: "/etc", Type: "dir", ListedAt: &listed, ListedBy: &model.FsTaskRef{Number: 12, User: strPtr("root")}},
		Nodes: []*model.FsEntry{{Path: "/etc/shadow", Type: "file", Size: &size, Modified: &mod, Mode: strPtr("-rw-r-----"),
			Downloaded: []*model.FsTransfer{{FileID: &fid}}}},
		PageInfo: &pagination.PageInfo{}}, nil
}

func (b *browserWorld) FileBrowserSearch(_ context.Context, _, query string, _, _ *string, _ *int, _ *bool) (*model.FsEntryPage, error) {
	b.gotQuery = query
	return &model.FsEntryPage{Nodes: []*model.FsEntry{{Path: "/home/alice/.ssh/id_rsa", Type: "file"}}, PageInfo: &pagination.PageInfo{}}, nil
}

func newBrowserWorld(t *testing.T, commands bool) (*Server, *browserWorld, *sessWorld, context.Context, *memCache) {
	t.Helper()
	s, tw, sw, ctx, c := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) { a.AllowCommands = commands })
	// The file actions' commands declare max_rate, as the protocol has them;
	// bare is one stored without it (a build of before).
	capped := []*model.ModuleField{{Key: "path", Type: "string"}, {Key: protocol.ParamMaxRate, Type: "bytes"}}
	tw.commands = append(tw.commands,
		&model.BuildCommand{ID: "ls_old", Action: strPtr("list_dir"), Legacy: true},
		&model.BuildCommand{ID: "ls", Action: strPtr("list_dir")},
		&model.BuildCommand{ID: "get", Action: strPtr("download_file"), Params: capped},
		&model.BuildCommand{ID: "put", Action: strPtr("upload_file"), Params: capped},
		&model.BuildCommand{ID: "rm", Action: strPtr("delete_path")},
		&model.BuildCommand{ID: "bare", Action: strPtr("download_file")})
	bw := &browserWorld{taskWorld: tw}
	s.deps.MinionTasks = bw
	return s, bw, sw, ctx, c
}

// A folder reads with when it was listed and by whom, its files' kept
// copies by id; the roots name the sessions that see the machine; with no
// session, the operator's open folder.
func TestBrowseFiles(t *testing.T) {
	s, bw, sw, ctx, c := newBrowserWorld(t, false)
	res, err := handleBrowseFiles(ctx, s, browseFilesArgs{SessionID: sw.session.ID, Path: "/etc"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"listed":"2026-12-09T08:00:00Z by #12 (root)"`, `"fileIds":["file-1"]`, `"modified":"2025-12-09T09:00:00Z"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `"machine"`) {
		t.Error("the machine's sessions belong to the roots")
	}
	res, _ = handleBrowseFiles(ctx, s, browseFilesArgs{SessionID: sw.session.ID})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"sessions":["#12 s1 as root","#9 s2 as www-data (closed)"]`) || bw.gotPath != nil {
		t.Fatalf("%s", got)
	}
	_ = focus.Publish(ctx, c, gqlctx.AuthFromContext(ctx).UserID, focus.Focus{Route: "/sessions", OperationID: sw.opID,
		SessionID: sw.session.ID, SessionView: "files", FileBrowserPath: `C:\Users`})
	if _, err := handleBrowseFiles(ctx, s, browseFilesArgs{}); err != nil || bw.gotPath == nil || *bw.gotPath != `C:\Users` {
		t.Fatalf("the open folder: %v %v", err, bw.gotPath)
	}
	if _, err := handleBrowseFiles(ctx, s, browseFilesArgs{SessionID: sw.session.ID, SortBy: "owner"}); err == nil || !isRefusal(err) {
		t.Fatal("an unknown sort")
	}
}

func TestSearchFiles(t *testing.T) {
	s, bw, sw, ctx, _ := newBrowserWorld(t, false)
	res, err := handleSearchFiles(ctx, s, searchFilesArgs{SessionID: sw.session.ID, Query: "id_rsa"})
	if err != nil || bw.gotQuery != "id_rsa" || !strings.Contains(mustJSON(t, res.Payload), "/home/alice/.ssh/id_rsa") {
		t.Fatalf("%v", err)
	}
	if _, err := handleSearchFiles(ctx, s, searchFilesArgs{SessionID: sw.session.ID}); err == nil || !isRefusal(err) {
		t.Fatal("no query")
	}
}

// A file action runs the session's first command with the action (never a
// legacy one, or the one named), its params filled; delete is not one.
func TestRunFileAction(t *testing.T) {
	s, bw, sw, ctx, _ := newBrowserWorld(t, true)
	if _, err := handleRunFileAction(ctx, s, runFileActionArgs{SessionID: sw.session.ID, Action: "list", Path: "/etc"}); err != nil {
		t.Fatal(err)
	}
	if last := bw.queued[len(bw.queued)-1]; last != "ls" || bw.gotArgs.(map[string]any)["path"] != "/etc" {
		t.Fatalf("%s %v", last, bw.gotArgs)
	}
	if _, err := handleRunFileAction(ctx, s, runFileActionArgs{SessionID: sw.session.ID, Action: "upload", Path: "/tmp/x", FileID: "tf-1", Overwrite: true}); err != nil {
		t.Fatal(err)
	}
	if a := bw.gotArgs.(map[string]any); bw.queued[len(bw.queued)-1] != "put" || a["file"] != "tf-1" || a["overwrite"] != true {
		t.Fatalf("%v", a)
	}
	for _, bad := range []runFileActionArgs{
		{SessionID: sw.session.ID, Action: "delete", Path: "/etc/passwd"},
		{SessionID: sw.session.ID, Action: "list"},
		{Action: "list", Path: "/"},
		{SessionID: sw.session.ID, Action: "upload", Path: "/tmp/x"},
		{SessionID: sw.session.ID, Action: "volumes"},
		{SessionID: sw.session.ID, Action: "list", Path: "/", Command: "get"},
	} {
		if _, err := handleRunFileAction(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

// run_file_action takes max_rate for a download or an upload (docs:
// contracts/task-results-and-actions, Max speed): given, it is passed, 0 for
// none; omitted, the command's default applies. A cap asked of a command
// that declares none is refused in words, as any other of the action's
// commands declares it now.
func TestRunFileActionMaxRate(t *testing.T) {
	s, bw, sw, ctx, _ := newBrowserWorld(t, true)
	rate := func(n int64) *int64 { return &n }
	for name, tc := range map[string]struct {
		action string
		rate   *int64
		want   any
	}{
		"given":     {"download", rate(1 << 16), int64(1 << 16)},
		"none said": {"download", rate(0), int64(0)},
		"omitted":   {"download", nil, nil},
		"an upload": {"upload", rate(2048), int64(2048)},
	} {
		args := runFileActionArgs{SessionID: sw.session.ID, Action: tc.action, Path: "/etc/hosts", MaxRate: tc.rate}
		if tc.action == "upload" {
			args.FileID = "tf-1"
		}
		if _, err := handleRunFileAction(ctx, s, args); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := bw.gotArgs.(map[string]any)[protocol.ParamMaxRate]; got != tc.want {
			t.Errorf("%s: max_rate %v (%T), want %v", name, got, got, tc.want)
		}
	}
	for name, bad := range map[string]runFileActionArgs{
		"a listing":        {SessionID: sw.session.ID, Action: "list", Path: "/etc", MaxRate: rate(1)},
		"a bare download":  {SessionID: sw.session.ID, Action: "download", Path: "/etc/hosts", MaxRate: rate(1), Command: "bare"},
		"a negative cap":   {SessionID: sw.session.ID, Action: "download", Path: "/etc/hosts", MaxRate: rate(-1)},
		"no command named": {SessionID: sw.session.ID, Action: "download", Path: "/etc/hosts", MaxRate: rate(1), Command: "nope"},
	} {
		_, err := handleRunFileAction(ctx, s, bad)
		if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), "max_rate") && name != "no command named" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// With no command named, a file action runs the first with its action that
// the key may give: the first one alone was refused when the key's list
// named another.
func TestRunFileActionPicksAllowedCommand(t *testing.T) {
	s, bw, sw, ctx, _ := newBrowserWorld(t, true)
	bw.commands = append(bw.commands, &model.BuildCommand{ID: "dir", Action: strPtr("list_dir")})
	gqlctx.AuthFromContext(ctx).Agent.Commands = []string{"dir"}
	if _, err := handleRunFileAction(ctx, s, runFileActionArgs{SessionID: sw.session.ID, Action: "list", Path: "/etc"}); err != nil {
		t.Fatal(err)
	}
	if last := bw.queued[len(bw.queued)-1]; last != "dir" {
		t.Fatalf("ran %s", last)
	}
	if _, err := handleRunFileAction(ctx, s, runFileActionArgs{SessionID: sw.session.ID, Action: "list", Path: "/etc", Command: "ls"}); err == nil ||
		!strings.Contains(err.Error(), "may not run ls") {
		t.Fatalf("a command named that the key may not give: %v", err)
	}
}
