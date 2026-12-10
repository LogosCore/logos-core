package mcp

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// What the resolver refuses (a tunnel a key may not open, args that do not
// fit) reaches the agent as a refusal, as its own checks do: the audit row
// says refused, not error.
func TestQueueMinionTaskResolverRefusal(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) { a.AllowCommands = true })
	tw.queueErr = &gqlerror.Error{Message: "socks opens a tunnel: this agent key may not open tunnels",
		Extensions: map[string]any{"code": apierr.CodeForbidden}}
	_, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "shell"})
	if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), "may not open tunnels") {
		t.Fatalf("%v", err)
	}
}

// A task held for an operator's approval runs nothing before one decides:
// a wait for it to end would only hold the call for its whole length.
func TestQueueMinionTaskHeldDoesNotWait(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands, a.ApproveCommands = true, true
	})
	tw.held = true
	started := time.Now()
	res, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sw.session.ID, Command: "shell",
		Args: map[string]any{"cmd": "whoami"}, WaitSeconds: 3})
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > time.Second {
		t.Fatalf("waited %s for a task awaiting approval", took)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "awaits an operator's approval") || strings.Contains(got, "had not ended") {
		t.Fatalf("%s", got)
	}
}

// A process list whose rows are large is cut to the response budget, and
// its cursor goes back to the last row shown, so the next read starts at the
// first row cut rather than past them all.
func TestGetMinionTaskRowsFitBudget(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize = strPtr("process_list"), 0
	cmdline := "java -cp " + strings.Repeat("/opt/app/lib/x.jar:", 200)
	for i := 0; i < 50; i++ {
		tw.processes = append(tw.processes, &model.MinionProcess{Pid: 1000 + i, Name: "java", Cmdline: &cmdline})
	}
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID, ResultLimit: 50})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := encodeResult(res.Payload)
	if len(encoded) > MaxResponseBytes {
		t.Fatalf("%d bytes, past the %d budget", len(encoded), MaxResponseBytes)
	}
	v := res.Payload.(minionTaskView)
	kept := len(v.ResultView.Rows)
	if kept == 0 || kept == 50 {
		t.Fatalf("%d rows kept", kept)
	}
	if want := fmt.Sprint("p", kept-1); v.ResultView.NextCursor != want {
		t.Fatalf("cursor %q, want %q: the row after the last one shown", v.ResultView.NextCursor, want)
	}
	if !strings.Contains(strings.Join(v.Notes, " "), "result_cursor reads on") {
		t.Fatalf("the cut is not said: %v", v.Notes)
	}
}

// An output of control characters (an escape each, six bytes as JSON) is
// cut to the budget, its end kept, and the window says where it is.
func TestGetMinionTaskOutputFitsBudget(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	out := strings.Repeat("\x1b\x07", 10000) + "THE END"
	tw.output[task.ID], task.OutputSize = []byte(out), len(out)
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := encodeResult(res.Payload)
	if len(encoded) > MaxResponseBytes {
		t.Fatalf("%d bytes, past the %d budget", len(encoded), MaxResponseBytes)
	}
	o := res.Payload.(minionTaskView).Output
	if !strings.HasSuffix(o.Text, "THE END") || o.To != o.Of || o.To-o.From != len([]rune(o.Text)) {
		t.Fatalf("window %d..%d of %d, %d characters", o.From, o.To, o.Of, len([]rune(o.Text)))
	}
	// From a place: its start kept, its end where the cut is.
	from := 100
	res, err = handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID, OutputFrom: &from})
	if err != nil {
		t.Fatal(err)
	}
	if encoded, _ = encodeResult(res.Payload); len(encoded) > MaxResponseBytes {
		t.Fatalf("%d bytes, past the %d budget", len(encoded), MaxResponseBytes)
	}
	o = res.Payload.(minionTaskView).Output
	if o.From != from || o.To-o.From != len([]rune(o.Text)) {
		t.Fatalf("window %d..%d, %d characters", o.From, o.To, len([]rune(o.Text)))
	}
}

// One item of a data list too large for a read alone is named, not shown:
// it went out whole before, whatever its size.
func TestGetMinionTaskDataItemTooLarge(t *testing.T) {
	s, tw, _, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	task := firstTask(tw)
	task.Result, task.OutputSize, task.DataSize = strPtr("dir_listing"), 0, 1
	tw.data[task.ID] = []any{map[string]any{"blob": strings.Repeat("A", 200*1024)}, map[string]any{"name": "b"}}
	res, err := handleGetMinionTask(ctx, s, getMinionTaskArgs{TaskID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := encodeResult(res.Payload)
	if len(encoded) > MaxResponseBytes {
		t.Fatalf("%d bytes, past the %d budget", len(encoded), MaxResponseBytes)
	}
	if got := string(encoded); !strings.Contains(got, "item 0 is") || !strings.Contains(got, `{"name":"b"}`) {
		t.Fatalf("%s", got[:min(len(got), 600)])
	}
}

// A session's task list keeps a long line short (an encoded script is many
// KB), so a page of 50 fits whole: a page the budget cut lost its cut rows,
// as its cursor goes on from the last row the resolver read.
func TestFindSessionTasksLongLines(t *testing.T) {
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleViewer, nil)
	line := "shell powershell -enc " + strings.Repeat("SQBFAFgA", 500)
	for i := 0; i < 49; i++ {
		id := uuid.NewString()
		tw.tasks[id] = &model.MinionTask{ID: id, SessionID: sw.session.ID, OperationID: sw.opID, Line: line, State: "DONE",
			QueuedAt: "2026-12-09T09:00:00Z"}
	}
	res, err := handleFindSessionTasks(ctx, s, findSessionTasksArgs{SessionID: sw.session.ID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	p := res.Payload.(page[taskRowView])
	if p.Returned != 50 || len(p.Notes) > 0 {
		t.Fatalf("%d returned, notes %v", p.Returned, p.Notes)
	}
	for _, r := range p.Items {
		if len([]rune(r.Line)) > taskLineMax+1 {
			t.Fatalf("a line of %d characters", len([]rune(r.Line)))
		}
	}
}
