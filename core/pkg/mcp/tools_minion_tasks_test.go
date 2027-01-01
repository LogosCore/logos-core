package mcp

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// taskWorld fakes the task resolver for one session's tasks.
type taskWorld struct {
	resolver.IMinionTaskResolver
	mu       sync.Mutex
	tasks    map[string]*model.MinionTask
	output   map[string][]byte
	data     map[string]any
	reads    int
	endAfter int // a RUNNING task reads DONE after this many reads
	queued   []string
	gotArgs  any
	commands []*model.BuildCommand
	held     bool // what it queues awaits approval
	queueErr error
	// processes, when set, is the process list a read answers.
	processes []*model.MinionProcess
	// file and files are a task's files; starred the tasks marked.
	file    *model.MinionFile
	files   []*model.MinionFile
	starred []string
}

func (w *taskWorld) MinionTasks(_ context.Context, _ string, _ *int, _, _ *string, _ *bool, _ *string) (*model.MinionTaskPage, error) {
	older := "older-cursor"
	var nodes []*model.MinionTask
	for _, t := range w.tasks {
		nodes = append(nodes, t)
	}
	return &model.MinionTaskPage{Nodes: nodes, PageInfo: &pagination.PageInfo{HasPreviousPage: true, StartCursor: &older}}, nil
}

func (w *taskWorld) MinionTask(_ context.Context, id string) (*model.MinionTask, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	t, ok := w.tasks[id]
	if !ok {
		return nil, nil
	}
	w.reads++
	if t.State == "RUNNING" && w.endAfter > 0 && w.reads > w.endAfter {
		done, ok := "2026-12-09T10:00:05Z", true
		t.State, t.Ok, t.DoneAt = "DONE", &ok, &done
	}
	c := *t
	return &c, nil
}

func (w *taskWorld) Output(_ context.Context, id string) ([]byte, error) { return w.output[id], nil }
func (w *taskWorld) OutputEncoding(context.Context, string) (string, error) {
	return "", nil
}
func (w *taskWorld) Data(_ context.Context, id string) (any, error) { return w.data[id], nil }
func (w *taskWorld) File(context.Context, string) (*model.MinionFile, error) {
	return w.file, nil
}
func (w *taskWorld) Files(context.Context, *model.MinionTask) ([]*model.MinionFile, error) {
	return w.files, nil
}

func (w *taskWorld) SetMinionTaskImportant(_ context.Context, id string, important bool) (*model.MinionTask, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.starred = append(w.starred, id)
	t := *w.tasks[id]
	if important {
		at := "2026-12-09T11:00:00Z"
		t.ImportantAt = &at
	}
	return &t, nil
}

func (w *taskWorld) AddMinionTaskComment(_ context.Context, id, text string) (*model.MinionTask, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	t := *w.tasks[id]
	t.Comments = append(slices.Clone(t.Comments), &model.MinionTaskComment{
		ID:          uuid.NewString(),
		AuthorID:    uuid.NewString(),
		AuthorName:  strPtr("alice"),
		AuthorAgent: strPtr("Claude"),
		Text:        strings.TrimSpace(text),
		CreatedAt:   "2026-12-09T11:05:00Z",
	})
	w.tasks[id] = &t
	return &t, nil
}

func (w *taskWorld) MinionTaskTable(_ context.Context, _ string, _, _ *string, _ *bool, _ *int, _ *string) (*model.MinionTaskTable, error) {
	return &model.MinionTaskTable{Title: strPtr("Interfaces"), Columns: []*model.MinionTableColumn{{Label: "Name"}, {Label: "Address"}},
		Edges:    []*model.MinionTableRowEdge{{Node: &model.MinionTableRow{Cells: []any{"eth0", "10.0.0.7"}}, Cursor: "r0"}},
		PageInfo: &pagination.PageInfo{}, TotalCount: 1}, nil
}

func (w *taskWorld) MinionTaskProcesses(_ context.Context, _ string, search *string, _ *model.MinionProcessOrder, _ *bool, _ *int,
	_ *string, _ *model.MinionProcessFold, _ []int) (*model.MinionProcessConnection, error) {
	user := "CORP\\svc"
	ps := []*model.MinionProcess{{Pid: 4, Name: "System"}, {Pid: 600, Name: "lsass.exe", User: &user, Depth: 1}}
	if w.processes != nil {
		ps = w.processes
	}
	if search != nil {
		ps = ps[1:]
	}
	// Edges alone, as the resolver answers: nodes is a GraphQL field
	// resolver.
	conn := &model.MinionProcessConnection{TotalCount: len(ps), PageInfo: &pagination.PageInfo{}}
	for i, p := range ps {
		conn.Edges = append(conn.Edges, &model.MinionProcessEdge{Node: p, Cursor: fmt.Sprint("p", i)})
	}
	return conn, nil
}

func (w *taskWorld) MinionTaskEventSequence(context.Context, string) (*model.MinionTaskEventSequence, error) {
	return &model.MinionTaskEventSequence{Title: strPtr("Battery"), Types: []*model.MinionTaskEventType{{Key: "lvl", Label: "Level"}}}, nil
}

func (w *taskWorld) MinionTaskEvents(context.Context, string, *int, *int, *string, *bool, *int, *string) (*model.MinionTaskEventConnection, error) {
	return &model.MinionTaskEventConnection{TotalCount: 1, PageInfo: &pagination.PageInfo{},
		Edges: []*model.MinionTaskEventEdge{{Node: &model.MinionTaskEvent{Time: 1700000000000, Type: "lvl", Cells: []any{87}}, Cursor: "1:0"}}}, nil
}

func (w *taskWorld) MinionSessionCommands(context.Context, string) ([]*model.BuildCommand, error) {
	return w.commands, nil
}

func (w *taskWorld) QueueMinionTask(_ context.Context, _, command string, args any, _, _, _, comment *string) (*model.MinionTask, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.queueErr != nil {
		return nil, w.queueErr
	}
	w.queued, w.gotArgs = append(w.queued, command), args
	opID := uuid.NewString()
	for _, existing := range w.tasks {
		opID = existing.OperationID
		break
	}
	t := &model.MinionTask{ID: uuid.NewString(), OperationID: opID, Command: command, Line: command + " whoami", State: "RUNNING", OutputSize: 9,
		IssuedByName: strPtr("alice"), IssuedByAgent: strPtr("Claude"), Args: args}
	if comment != nil && strings.TrimSpace(*comment) != "" {
		t.Comments = []*model.MinionTaskComment{{
			ID:          uuid.NewString(),
			AuthorID:    uuid.NewString(),
			AuthorName:  strPtr("alice"),
			AuthorAgent: strPtr("Claude"),
			Text:        strings.TrimSpace(*comment),
			CreatedAt:   "2026-12-09T10:00:00Z",
		}}
	}
	if w.held {
		until := "2026-12-09T10:30:00Z"
		t.State, t.ApprovalUntil, t.OutputSize = "AWAITING_APPROVAL", &until, 0
	}
	w.tasks[t.ID], w.output[t.ID] = t, []byte("corp\\svc\n")
	return t, nil
}

func (w *taskWorld) CancelMinionTask(_ context.Context, id string) (*model.MinionTask, error) {
	t := *w.tasks[id]
	t.State = "CANCELLED"
	return &t, nil
}

func (w *taskWorld) SetMinionTaskStop(_ context.Context, id string, stopAt, runFor *string) (*model.MinionTask, error) {
	t := *w.tasks[id]
	t.StopAt = stopAt
	t.RunFor = runFor
	return &t, nil
}

func newTaskWorld(t *testing.T, role models.OperationRole, agent func(*gqlctx.AgentInfo)) (*Server, *taskWorld, *sessWorld, context.Context, *memCache) {
	t.Helper()
	s, sw, _, c := newSessWorld(t, role)
	tw := &taskWorld{tasks: map[string]*model.MinionTask{}, output: map[string][]byte{}, data: map[string]any{}}
	s.deps.MinionTasks = tw
	ok := true
	exit := 0
	run := &model.MinionTask{ID: uuid.NewString(), SessionID: sw.session.ID, OperationID: sw.opID, Command: "shell", Line: "shell ipconfig /all",
		State: "DONE", Ok: &ok, Exit: &exit, IssuedByName: strPtr("alice"), IssuedByAgent: strPtr("Claude"), QueuedAt: "2026-12-09T09:00:00Z"}
	run.OutputSize = 40000
	tw.tasks[run.ID] = run
	var out strings.Builder
	for i := 1; i <= 2000; i++ {
		out.WriteString("line ")
		out.WriteString(strings.Repeat("x", 14))
		if i == 1500 {
			out.WriteString(" IPv4 Address 10.0.0.7")
		}
		out.WriteString("\n")
	}
	tw.output[run.ID] = []byte(out.String())
	info := &gqlctx.AgentInfo{MaxRole: role, AllowWrites: true}
	if agent != nil {
		agent(info)
	}
	// newSessWorld's operation's one member, as the agent's owner.
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: memberOf(t, s, sw), Agent: info})
	tw.commands = []*model.BuildCommand{
		{ID: "shell", Label: "shell", Params: []*model.ModuleField{{Key: "cmd", Type: "string", Required: true}}},
		{ID: "list_processes", Label: "Processes", Result: strPtr("process_list")},
	}
	return s, tw, sw, ctx, c
}

// memberOf is newSessWorld's operation's one member.
func memberOf(t *testing.T, s *Server, sw *sessWorld) string {
	t.Helper()
	op, _ := s.deps.OperationRepo.FindByID(context.Background(), uuid.MustParse(sw.opID))
	return op.Members[0].UserID.String()
}

func firstTask(tw *taskWorld) *model.MinionTask {
	for _, t := range tw.tasks {
		return t
	}
	return nil
}

func TestFindSessionTasks(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	res, err := handleFindSessionTasks(ctx, s, findSessionTasksArgs{SessionID: sw.session.ID})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"line":"shell ipconfig /all"`, `"issuedBy":"Claude (via alice)"`, `"exit":0`, `"nextCursor":"older-cursor"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if len(tw.tasks) != 1 {
		t.Fatal("one task")
	}
}

// get_minion_task shows the output's end, a window from a place, or the lines
// holding a text, with where they are.
func TestGetMinionTaskOutputWindow(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	id := firstTask(tw).ID
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: id})
	if err != nil {
		t.Fatal(err)
	}
	v := res.Payload.(minionTaskView)
	if v.Output == nil || v.Output.To != v.Output.Of || len(v.Output.Text) != outputWindow {
		t.Fatalf("the end: %+v", v.Output)
	}
	from := 0
	res, _ = handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: id, OutputFrom: &from})
	if v := res.Payload.(minionTaskView); v.Output.From != 0 || !strings.HasPrefix(v.Output.Text, "line x") {
		t.Fatalf("from 0: %+v", v.Output.From)
	}
	res, _ = handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: id, OutputSearch: "ipv4"})
	if v := res.Payload.(minionTaskView); v.Output.Text != "1500: line xxxxxxxxxxxxxx IPv4 Address 10.0.0.7" {
		t.Fatalf("search: %q", v.Output.Text)
	}
}

// A process list's result reads as its view pages it, searched.
func TestGetMinionTaskProcessList(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize = strPtr("process_list"), 0
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID, ResultSearch: "lsass"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"rows":[[600,null,"lsass.exe","CORP\\svc","","",1]]`) || !strings.Contains(got, `"total":1`) {
		t.Fatalf("%s", got)
	}
}

// An event sequence's rows read with their type's label: from the
// connection's edges, the only part the resolver fills.
func TestGetMinionTaskEventSequence(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize = strPtr("event_sequence"), 0
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"kind":"event_sequence","title":"Battery"`) || !strings.Contains(got, `"rows":[[1700000000000,"Level",[87]]]`) {
		t.Fatalf("%s", got)
	}
}

// Data too big for one read is paged when it is a list.
func TestGetMinionTaskDataPaged(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize, task.DataSize = strPtr("dir_listing"), 0, 1
	var list []any
	for i := 0; i < 2000; i++ {
		list = append(list, map[string]any{"name": strings.Repeat("f", 30), "size": i})
	}
	tw.data[task.ID] = list
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID, ResultLimit: 10, ResultCursor: "20"})
	if err != nil {
		t.Fatal(err)
	}
	v := res.Payload.(minionTaskView)
	if v.ResultView == nil || len(v.ResultView.Rows) != 10 || v.ResultView.NextCursor != "30" || v.ResultView.Total != 2000 || v.Data != nil {
		t.Fatalf("%+v", v.ResultView)
	}
}

// A wait reads the task again until it ends.
func TestGetMinionTaskWaits(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.State, task.Ok, task.DoneAt = "RUNNING", nil, nil
	tw.endAfter = 2
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID, WaitSeconds: 5})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(minionTaskView); v.State != "DONE" || len(v.Notes) > 0 && strings.Contains(strings.Join(v.Notes, " "), "had not ended") {
		t.Fatalf("%s %v", v.State, v.Notes)
	}
}

// With no id, get_minion_task reads the task the operator has open.
func TestGetMinionTaskFromFocus(t *testing.T) {
	s, tw, sw, ctx, c := newTaskWorld(t, models.OperationRoleViewer, nil)
	if _, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{}); err == nil || !isRefusal(err) {
		t.Fatalf("none open: %v", err)
	}
	task := firstTask(tw)
	_ = focus.Publish(ctx, c, gqlctx.AuthFromContext(ctx).UserID, focus.Focus{Route: "/sessions", OperationID: sw.opID, MinionTaskID: task.ID})
	if res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{}); err != nil || res.Payload.(minionTaskView).ID != task.ID {
		t.Fatalf("%v", err)
	}
}

// list_session_commands says which commands this key may give.
func TestListSessionCommands(t *testing.T) {
	s, _, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands, a.Commands = true, []string{"list_processes"}
	})
	res, err := handleListSessionCommands(ctx, s, listSessionCommandsArgs{SessionID: sw.session.ID})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"id":"shell","params":[{"key":"cmd","type":"string","required":true}],"allowed":false`,
		`"id":"list_processes","label":"Processes","result":"process_list","allowed":true`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// queue_minion_task names its session, gives only the commands the key
// lists, and with a wait answers with the result.
func TestQueueMinionTask(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands, a.Commands = true, []string{"shell"}
	})
	if _, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{Command: "shell"}); err == nil || !isRefusal(err) {
		t.Fatalf("no session: %v", err)
	}
	if _, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "list_processes"}); err == nil ||
		!strings.Contains(err.Error(), "may not run list_processes") || len(tw.queued) != 0 {
		t.Fatalf("a command the key does not list: %v", err)
	}
	tw.endAfter = 1
	res, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "shell",
		Args: map[string]any{"cmd": "whoami"}, WaitSeconds: 5})
	if err != nil {
		t.Fatal(err)
	}
	v, ok := res.Payload.(minionTaskView)
	if !ok || v.State != "DONE" || v.IssuedBy != "Claude (via alice)" || v.Output == nil || v.Output.Text != "corp\\svc\n" {
		t.Fatalf("%+v", res.Payload)
	}
	if m, _ := tw.gotArgs.(map[string]any); m["cmd"] != "whoami" {
		t.Fatalf("args %v", tw.gotArgs)
	}
	closed := *sw
	closed.session.State = "CLOSED"
	s.deps.MinionSessions = &closed
	if _, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "shell"}); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("a closed session: %v", err)
	}
}

func TestCancelMinionTask(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) { a.AllowCommands = true })
	task := firstTask(tw)
	if _, err := handleCancelMinionTask(ctx, s, cancelMinionTaskArgs{TaskID: task.ID}); err == nil || !isRefusal(err) {
		t.Fatalf("an ended task: %v", err)
	}
	task.State = "RUNNING"
	res, err := handleCancelMinionTask(ctx, s, cancelMinionTaskArgs{TaskID: task.ID})
	if err != nil || res.Payload.(taskRowView).State != "CANCELLED" {
		t.Fatalf("%v", err)
	}
}

// Command tools need allowCommands, apart from writes; MayRun reads the
// key's list.
func TestRequireCommands(t *testing.T) {
	ctx := agentCtx(&gqlctx.AgentInfo{AllowWrites: true})
	if err := requireCommands(ctx); err == nil || !strings.Contains(err.Error(), "may not run commands") {
		t.Fatalf("writes alone: %v", err)
	}
	if err := requireCommands(agentCtx(&gqlctx.AgentInfo{AllowCommands: true})); err != nil {
		t.Fatal(err)
	}
	a := &gqlctx.AgentInfo{AllowCommands: true}
	if !a.MayRun("shell") {
		t.Error("no list: any command")
	}
	a.Commands = []string{"screenshot"}
	if a.MayRun("shell") || !a.MayRun("screenshot") {
		t.Error("a list: its commands alone")
	}
	if !commandTool.writes() || readTool.writes() {
		t.Error("a command tool counts as a write")
	}
}

// A key that needs approval: the agent is told its command waits, and why
// nothing ran.
func TestQueueMinionTaskAwaitsApproval(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands, a.ApproveCommands = true, true
	})
	tw.held = true
	res, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "shell",
		Args: map[string]any{"cmd": "whoami"}, Comment: "Check service identity before pivot"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"state":"AWAITING_APPROVAL"`) || !strings.Contains(got, "awaits an operator's approval, until 2026-12-09T10:30:00Z") ||
		!strings.Contains(got, `"commentCount":1`) || !strings.Contains(got, `"latestComment":"Check service identity before pivot"`) {
		t.Fatalf("%s", got)
	}
	taskID := res.Payload.(queuedView).ID
	if _, err := handleAddMinionTaskComment(ctx, s, addMinionTaskCommentArgs{TaskID: taskID, Text: "   "}); err == nil || !isRefusal(err) {
		t.Fatalf("blank comment: %v", err)
	}
	if cRes, err := handleAddMinionTaskComment(ctx, s, addMinionTaskCommentArgs{TaskID: taskID, Text: "Read-only check"}); err != nil ||
		cRes.Payload.(taskRowView).CommentCount != 2 {
		t.Fatalf("add comment: %+v %v", cRes, err)
	}
	if gRes, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: taskID}); err != nil || len(gRes.Payload.(minionTaskView).Comments) != 2 {
		t.Fatalf("get comments: %+v %v", gRes, err)
	}
	res, err = handleListSessionCommands(ctx, s, listSessionCommandsArgs{SessionID: sw.session.ID})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), "waits for an operator's approval, 30 minutes at most") {
		t.Fatalf("%v", err)
	}
}

// mayGive says what the resolver will do. A delegate goes to the minion at
// its next check-in, so an ask-first key's waits for approval as any
// command's does; a tunnel opens its port as it is queued and cannot wait.
// The list said a delegate was not allowed to an ask-first key while
// queue_minion_task took it and held it for an operator.
func TestMayGiveMatchesTheResolver(t *testing.T) {
	tunnel := &model.BuildCommand{ID: "socks", Action: ptr(protocol.ActionTunnel)}
	delegate := &model.BuildCommand{ID: "delegate", Action: ptr(protocol.ActionDelegate)}
	cases := []struct {
		name                 string
		tunnels, askFirst    bool
		wantTunnel, wantDele bool
	}{
		{"tunnels off", false, false, false, false},
		{"tunnels on, without asking", true, false, true, true},
		{"tunnels on, ask first", true, true, false, true},
		{"tunnels off, ask first", false, true, false, false},
	}
	for _, c := range cases {
		agent := &gqlctx.AgentInfo{AllowCommands: true, AllowTunnels: c.tunnels, ApproveCommands: c.askFirst}
		if got := mayGive(agent, tunnel); got != c.wantTunnel {
			t.Errorf("%s: tunnel allowed = %v, want %v", c.name, got, c.wantTunnel)
		}
		if got := mayGive(agent, delegate); got != c.wantDele {
			t.Errorf("%s: delegate allowed = %v, want %v", c.name, got, c.wantDele)
		}
	}
}

func TestSetMinionTaskStop(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands = true
	})
	task := firstTask(tw)
	task.State = "RUNNING"
	res, err := handleSetMinionTaskStop(ctx, s, setMinionTaskStopArgs{TaskID: task.ID, RunFor: "15m"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"runFor":"15m"`) {
		t.Fatalf("expected runFor in payload: %s", got)
	}
}
