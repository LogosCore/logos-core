package mcp

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// A task, a session, a file or a recording named by id is reached only
// through its operation's check: one of an operation the key's owner is not
// in is not read, stopped, starred or listed, whichever tool names it.
func TestMinionRecordsOfAnotherOperation(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) { a.AllowCommands = true })
	other := &model.MinionTask{ID: uuid.NewString(), SessionID: uuid.NewString(), OperationID: uuid.NewString(), Line: "shell whoami",
		State: "RUNNING", QueuedAt: "2026-12-09T09:00:00Z"}
	tw.tasks[other.ID] = other
	tunnels := &tunnelWorld{taskWorld: tw}
	s.deps.MinionTasks = tunnels
	checks := map[string]func() error{
		"get_minion_task": func() error { _, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: other.ID}); return err },
		"cancel_minion_task": func() error {
			_, err := handleCancelMinionTask(ctx, s, cancelMinionTaskArgs{TaskID: other.ID})
			return err
		},
		"set_task_important": func() error {
			_, err := handleSetTaskImportant(ctx, s, setTaskImportantArgs{TaskID: other.ID, Important: true})
			return err
		},
		"get_tunnel_streams": func() error {
			_, err := handleGetTunnelStreams(ctx, s, getTunnelStreamsArgs{TaskID: other.ID})
			return err
		},
		"get_session": func() error {
			_, err := handleGetSession(ctx, s, getSessionArgs{SessionID: other.SessionID})
			return err
		},
		"find_session_tasks": func() error {
			_, err := handleFindSessionTasks(ctx, s, findSessionTasksArgs{SessionID: other.SessionID})
			return err
		},
		"queue_minion_task": func() error {
			_, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: other.SessionID, Command: "shell"})
			return err
		},
	}
	for name, call := range checks {
		if err := call(); err == nil {
			t.Errorf("%s: another operation's record was reached", name)
		}
	}
	if len(tw.starred) != 0 || len(tw.queued) != 0 || other.State != "RUNNING" {
		t.Fatalf("changed: starred %v, queued %v, %s", tw.starred, tw.queued, other.State)
	}
	if _, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: "not-an-id"}); err == nil || !isRefusal(err) {
		t.Errorf("a task id that is not one: %v", err)
	}
	if _, err := handleGetSession(ctx, s, getSessionArgs{SessionID: "12"}); err == nil || !isRefusal(err) {
		t.Errorf("a session id that is not one: %v", err)
	}

	// A session that is there, in another operation: the tools that name a
	// session reach it only through its operation's check.
	alien := *sw
	alien.session.OperationID = uuid.NewString()
	s.deps.MinionSessions = &alien
	gqlctx.AuthFromContext(ctx).Agent.AllowTunnels = true
	id := alien.session.ID
	for name, call := range map[string]func() error{
		"get_session": func() error { _, err := handleGetSession(ctx, s, getSessionArgs{SessionID: id}); return err },
		"find_session_tasks": func() error {
			_, err := handleFindSessionTasks(ctx, s, findSessionTasksArgs{SessionID: id})
			return err
		},
		"list_session_commands": func() error {
			_, err := handleListSessionCommands(ctx, s, listSessionCommandsArgs{SessionID: id})
			return err
		},
		"queue_minion_task": func() error {
			_, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: id, Command: "shell"})
			return err
		},
		"set_session_description": func() error {
			_, err := handleSetSessionDescription(ctx, s, setSessionDescriptionArgs{SessionID: id, Description: "x"})
			return err
		},
		"browse_files": func() error { _, err := handleBrowseFiles(ctx, s, browseFilesArgs{SessionID: id}); return err },
		"search_files": func() error {
			_, err := handleSearchFiles(ctx, s, searchFilesArgs{SessionID: id, Query: "x"})
			return err
		},
		"open_proxy": func() error { _, err := handleOpenProxy(ctx, s, openProxyArgs{SessionID: id}); return err },
		"run_file_action": func() error {
			_, err := handleRunFileAction(ctx, s, runFileActionArgs{SessionID: id, Action: "volumes"})
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s: another operation's session was reached", name)
		}
	}
	if len(tw.queued) != 0 || alien.described != "" {
		t.Fatalf("changed: queued %v, described %q", tw.queued, alien.described)
	}
}

// A star is an annotation, a write: an operator's key that allows writes
// gives or takes it off; a viewer's is refused before the resolver is asked.
func TestSetTaskImportant(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, nil)
	task := firstTask(tw)
	res, err := handleSetTaskImportant(ctx, s, setTaskImportantArgs{TaskID: task.ID, Important: true})
	if err != nil || !res.Payload.(taskRowView).Important || !strings.HasPrefix(res.Summary, "starred") {
		t.Fatalf("%v %+v", err, res)
	}
	res, err = handleSetTaskImportant(ctx, s, setTaskImportantArgs{TaskID: task.ID})
	if err != nil || res.Payload.(taskRowView).Important || !strings.HasPrefix(res.Summary, "unstarred") {
		t.Fatalf("%v %+v", err, res)
	}
	if _, err := handleSetTaskImportant(ctx, s, setTaskImportantArgs{}); err == nil || !isRefusal(err) {
		t.Fatalf("no task: %v", err)
	}
	viewer, vw, _, vctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	if _, err := handleSetTaskImportant(vctx, viewer, setTaskImportantArgs{TaskID: firstTask(vw).ID, Important: true}); err == nil || len(vw.starred) != 0 {
		t.Fatalf("a viewer key: %v %v", err, vw.starred)
	}
}

// A viewer's key stops nothing, even one that allows commands: stopping is
// an operator's.
func TestCancelMinionTaskNeedsOperator(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, func(a *gqlctx.AgentInfo) { a.AllowCommands = true })
	task := firstTask(tw)
	task.State = "RUNNING"
	if _, err := handleCancelMinionTask(ctx, s, cancelMinionTaskArgs{TaskID: task.ID}); err == nil {
		t.Fatal("a viewer key stopped a task")
	}
	if _, err := handleCancelMinionTask(ctx, s, cancelMinionTaskArgs{}); err == nil || !isRefusal(err) {
		t.Fatalf("no task: %v", err)
	}
}

// A table's rows read with its columns' labels; a task's files are listed
// with it, for read_minion_file.
func TestGetMinionTaskTableAndFiles(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize = strPtr("table"), 0
	tw.file = &model.MinionFile{ID: "f1", Name: "shot.png", Size: 9, State: "COMPLETE", ContentType: strPtr("image/png")}
	tw.files = []*model.MinionFile{{ID: "f2", Name: "dump.bin", Size: 4, State: "RECEIVING"}}
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"kind":"table","title":"Interfaces","columns":["Name","Address"],"rows":[["eth0","10.0.0.7"]]`,
		`"files":[{"id":"f1","name":"shot.png","size":9,"state":"COMPLETE","contentType":"image/png"},{"id":"f2"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}
