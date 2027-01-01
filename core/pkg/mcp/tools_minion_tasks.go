package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/textenc"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Minion commands and their results: a session's tasks as its console shows
// them, their results read as the result views read them, the commands its
// minion takes, and, for a key that allows commands, giving and stopping one
// (commandTool: requireCommands).

const (
	// outputWindow is how much of a task's output one read shows.
	outputWindow = 16 * 1024
	// dataWindow is how much of a task's data, as JSON, one read shows
	// whole; a list larger than it is paged.
	dataWindow = 24 * 1024
	// maxWait is the longest a call waits for a task to end.
	maxWait = 60 * time.Second
	// waitPoll is how often a wait looks again.
	waitPoll = 750 * time.Millisecond
	// taskLineMax is how much of a task's line a list shows: an encoded
	// script is many KB, and a page of them would not fit its budget
	// (get_minion_task shows it whole).
	taskLineMax = 240
)

type findSessionTasksArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session id; omit for the one the operator has open."`
	Search    string `json:"search,omitempty"     jsonschema:"Matches a task's line as the console shows it: 'shell whoami', '--timeout=30s'; quoted for whole words."`
	Important bool   `json:"important,omitempty"  jsonschema:"Only the tasks an operator starred."`
	Limit     int    `json:"limit,omitempty"      jsonschema:"Page size, max 50."`
	Cursor    string `json:"cursor,omitempty"     jsonschema:"nextCursor from the previous page: older tasks."`
}

type getMinionTaskArgs struct {
	TaskID       string `json:"task_id,omitempty"       jsonschema:"Task id; omit for the one the operator has open in a console."`
	WaitSeconds  int    `json:"wait_seconds,omitempty"  jsonschema:"Wait up to this long (max 60) for a task that has not ended to end."`
	OutputFrom   *int   `json:"output_from,omitempty"   jsonschema:"Show the output from this character on; omitted: its last 16 KB."`
	OutputSearch string `json:"output_search,omitempty" jsonschema:"Show only the output's lines holding this text, any case."`
	ResultSearch string `json:"result_search,omitempty" jsonschema:"Search a process list's, a table's or an event sequence's rows."`
	ResultLimit  int    `json:"result_limit,omitempty"  jsonschema:"Rows of the result a read shows, max 50."`
	ResultCursor string `json:"result_cursor,omitempty" jsonschema:"resultNextCursor from the previous read."`
}

type listSessionCommandsArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session id; omit for the one the operator has open."`
}

type setTaskImportantArgs struct {
	IdempotencyKey
	TaskID    string `json:"task_id"   jsonschema:"Task id."`
	Important bool   `json:"important" jsonschema:"true stars it for the team; false takes the star off."`
}

type addMinionTaskCommentArgs struct {
	IdempotencyKey
	TaskID string `json:"task_id" jsonschema:"Task id."`
	Text   string `json:"text"    jsonschema:"Plain-text comment to leave on the task (intent, observation, or handoff note)."`
}

type queueMinionTaskArgs struct {
	IdempotencyKey
	SessionID   string         `json:"session_id"             jsonschema:"The session whose minion runs it."`
	Command     string         `json:"command"                jsonschema:"A command id from list_session_commands."`
	Args        map[string]any `json:"args,omitempty"         jsonschema:"Its params' values by key, as list_session_commands gives them."`
	Comment     string         `json:"comment,omitempty"      jsonschema:"Short plain-text note for operators explaining what this command/script does and why (include on scripts, opaque args, or when approval is required)."`
	At          string         `json:"at,omitempty"           jsonschema:"Run it at this time (RFC 3339, after now) instead of at the next check-in."`
	StopAt      string         `json:"stop_at,omitempty"      jsonschema:"Automatically stop it at this time (RFC 3339, after now and after at). Mutually exclusive with run_for."`
	RunFor      string         `json:"run_for,omitempty"      jsonschema:"Automatically stop it after it has run this long (duration like 30s, 15m, 2h). Mutually exclusive with stop_at."`
	WaitSeconds int            `json:"wait_seconds,omitempty" jsonschema:"Wait up to this long (max 60) for it to end, and answer with its result."`
}

type cancelMinionTaskArgs struct {
	IdempotencyKey
	TaskID string `json:"task_id" jsonschema:"Task id."`
}

type setMinionTaskStopArgs struct {
	IdempotencyKey
	TaskID string `json:"task_id"           jsonschema:"Task id."`
	StopAt string `json:"stop_at,omitempty" jsonschema:"Stop at this time (RFC 3339, after now). Omit both stop_at and run_for to clear."`
	RunFor string `json:"run_for,omitempty" jsonschema:"Stop after running this long (duration like 30s, 15m, 2h; counted from now if already running). Omit both to clear."`
}

func registerMinionTaskTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "find_session_tasks",
		Description: "A minion session's tasks (the commands given to it), newest first, as its console lists them.",
	}, readTool, handleFindSessionTasks)

	register(s, &mcp.Tool{
		Name: "get_minion_task",
		Description: "One task: its state and end, a window of its output, and its result as its view reads it " +
			"(a process list's, a table's, an event sequence's rows; other data as JSON). Can wait for it to end.",
	}, readTool, handleGetMinionTask)

	register(s, &mcp.Tool{
		Name:        "list_session_commands",
		Description: "The commands a session's minion takes, with their params, and whether this key may give each.",
	}, readTool, handleListSessionCommands)

	register(s, &mcp.Tool{
		Name:        "set_task_important",
		Description: "Star a task for the team (or take the star off): a result that matters, e.g. the command that got admin.",
	}, writeTool, handleSetTaskImportant)

	register(s, &mcp.Tool{
		Name:        "add_minion_task_comment",
		Description: "Append a plain-text comment to a task: explain what a command or script did, what its output showed, or leave context for operators.",
	}, writeTool, handleAddMinionTaskComment)

	register(s, &mcp.Tool{
		Name: "queue_minion_task",
		Description: "Give a session's minion a command: it runs at the minion's next check-in, or, when this key needs " +
			"approval, once an operator approves it. Needs a key that allows commands. Recorded as yours, on behalf of the operator.",
	}, commandTool, handleQueueMinionTask)

	register(s, &mcp.Tool{
		Name:        "cancel_minion_task",
		Description: "Stop a task: one not sent yet is cancelled at once, one running is asked to stop. Only a task this key could give.",
	}, commandTool, handleCancelMinionTask)

	register(s, &mcp.Tool{
		Name: "set_minion_task_stop",
		Description: "Set, change, or clear a scheduled stop on an open task (stop_at RFC 3339 or run_for duration, or neither to clear). " +
			"Only a task this key could stop.",
	}, commandTool, handleSetMinionTaskStop)
}

// taskRowView is a task as a session's task list shows it.
type taskRowView struct {
	ID            string `json:"id"`
	Line          string `json:"line"`
	State         string `json:"state"`
	OK            *bool  `json:"ok,omitempty"`
	Exit          *int   `json:"exit,omitempty"`
	IssuedBy      string `json:"issuedBy,omitempty"`
	QueuedAt      string `json:"queuedAt"`
	StopAt        string `json:"stopAt,omitempty"`
	RunFor        string `json:"runFor,omitempty"`
	DoneAt        string `json:"doneAt,omitempty"`
	Output        int    `json:"outputBytes,omitempty"`
	Result        string `json:"result,omitempty"`
	Important     bool   `json:"important,omitempty"`
	CommentCount  int    `json:"commentCount,omitempty"`
	LatestComment string `json:"latestComment,omitempty"`
	ParentID      string `json:"parentId,omitempty"`
}

type taskCommentView struct {
	Author    string `json:"author,omitempty"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

func toTaskRowView(t *model.MinionTask) taskRowView {
	v := taskRowView{ID: t.ID, Line: t.Line, State: t.State, OK: t.Ok, Exit: t.Exit, IssuedBy: issuerOf(t),
		QueuedAt: t.QueuedAt, StopAt: deref(t.StopAt), RunFor: deref(t.RunFor), DoneAt: deref(t.DoneAt),
		Output: t.OutputSize, Result: deref(t.Result),
		Important: t.ImportantAt != nil, ParentID: deref(t.ParentID)}
	if n := len(t.Comments); n > 0 {
		v.CommentCount = n
		latest := t.Comments[n-1].Text
		if r := []rune(latest); len(r) > 160 {
			latest = string(r[:160]) + "…"
		}
		v.LatestComment = latest
	}
	return v
}

func commentAuthorOf(c *model.MinionTaskComment) string {
	who := deref(c.AuthorName)
	if c.AuthorAgent != nil {
		if who == "" {
			return *c.AuthorAgent
		}
		return *c.AuthorAgent + " (via " + who + ")"
	}
	return who
}

// issuerOf is who gave a task: "alice", or "Claude (via alice)".
func issuerOf(t *model.MinionTask) string {
	who := deref(t.IssuedByName)
	if t.IssuedByAgent != nil {
		if who == "" {
			return *t.IssuedByAgent
		}
		return *t.IssuedByAgent + " (via " + who + ")"
	}
	return who
}

func handleFindSessionTasks(ctx context.Context, s *Server, args findSessionTasksArgs) (toolResult, error) {
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(sess.OperationID)
	limit := clampPageSize(args.Limit)
	var important *bool
	if args.Important {
		important = &args.Important
	}
	page, err := s.deps.MinionTasks.MinionTasks(ctx, sess.ID, &limit, optionalString(args.Cursor), optionalString(args.Search), important, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list the session's tasks", err)
	}
	// Each line kept short: a page the budget cut would lose its cut rows,
	// as its cursor goes on from the last row the resolver read.
	views := make([]taskRowView, 0, len(page.Nodes))
	for _, t := range page.Nodes {
		v := toTaskRowView(t)
		if line := []rune(v.Line); len(line) > taskLineMax {
			v.Line = string(line[:taskLineMax]) + "…"
		}
		views = append(views, v)
	}
	older := ""
	if page.PageInfo != nil && page.PageInfo.HasPreviousPage && page.PageInfo.StartCursor != nil {
		older = *page.PageInfo.StartCursor
	}
	result, err := newPage(views, older)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed %d tasks of session #%d", len(views), sess.Number),
	}, nil
}

// loadMinionTask reads a task for an agent: the one named, else the one the
// operator has open in a console.
func (s *Server) loadMinionTask(ctx context.Context, id string) (*model.MinionTask, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		current, ok := focus.Read(ctx, s.deps.Cache, gqlctx.AuthFromContext(ctx).UserID)
		if !ok || current.MinionTaskID == "" {
			return nil, refuse("give task_id: the operator has no task open (find_session_tasks lists them)")
		}
		id = current.MinionTaskID
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, refuse("task_id is not a task id: find_session_tasks lists them")
	}
	t, err := s.deps.MinionTasks.MinionTask(ctx, id)
	if err != nil || t == nil {
		return nil, fmt.Errorf("task not found")
	}
	opID, err := uuid.Parse(t.OperationID)
	if err != nil {
		return nil, fmt.Errorf("task not found")
	}
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	return t, nil
}

// taskHeld reports whether a task waits in core for an operator's approval
// or for its time: nothing of it goes anywhere before then.
func taskHeld(t *model.MinionTask) bool {
	return t.State == models.MinionTaskAwaitingApproval || t.State == models.MinionTaskScheduled
}

// taskEnded reports whether a task has ended: done, failed or cancelled.
func taskEnded(t *model.MinionTask) bool {
	switch t.State {
	case "DONE", "FAILED", "CANCELLED":
		return true
	}
	return false
}

// waitForTask reads the task again until it ends or the wait is over; the
// task as last read, and whether the wait ran out.
func (s *Server) waitForTask(ctx context.Context, t *model.MinionTask, seconds int) (*model.MinionTask, bool) {
	if seconds <= 0 || taskEnded(t) {
		return t, false
	}
	wait := time.Duration(seconds) * time.Second
	if wait > maxWait {
		wait = maxWait
	}
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(waitPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return t, true
		case <-deadline.C:
			return t, true
		case <-tick.C:
			again, err := s.deps.MinionTasks.MinionTask(ctx, t.ID)
			if err != nil || again == nil {
				continue
			}
			t = again
			if taskEnded(t) {
				return t, false
			}
		}
	}
}

// minionTaskView is one task in full.
type minionTaskView struct {
	taskRowView
	SessionID  string            `json:"sessionId"`
	Args       any               `json:"args,omitempty"`
	As         string            `json:"ranAs,omitempty"`
	Err        string            `json:"err,omitempty"`
	SentAt     string            `json:"sentAt,omitempty"`
	StartedAt  string            `json:"startedAt,omitempty"`
	ScheduleAt string            `json:"scheduledAt,omitempty"`
	CancelAt   string            `json:"cancelRequestedAt,omitempty"`
	Cancel     string            `json:"cancelReason,omitempty"`
	Comments   []taskCommentView `json:"comments,omitempty"`
	Feedback   []sessionFeedback `json:"feedback,omitempty"`
	Output     *outputWindowView `json:"output,omitempty"`
	ResultView *resultView       `json:"resultView,omitempty"`
	Data       any               `json:"data,omitempty"`
	Files      []taskFileView    `json:"files,omitempty"`
	Notes      []string          `json:"notes,omitempty"`
}

type outputWindowView struct {
	// Bytes is the whole output's size; From and To the characters shown.
	Bytes     int    `json:"bytes"`
	From      int    `json:"from"`
	To        int    `json:"to"`
	Of        int    `json:"of"`
	Text      string `json:"text"`
	Truncated bool   `json:"keptInPart,omitempty"`
	// tail: the window is the output's end, and a cut keeps its end too.
	tail bool
}

type taskFileView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind,omitempty"`
	Size        int    `json:"size"`
	State       string `json:"state"`
	ContentType string `json:"contentType,omitempty"`
}

// resultView is a page of a typed result's rows.
type resultView struct {
	Kind       string   `json:"kind"`
	Title      string   `json:"title,omitempty"`
	Columns    []string `json:"columns,omitempty"`
	Rows       []any    `json:"rows"`
	Total      int      `json:"total"`
	NextCursor string   `json:"resultNextCursor,omitempty"`
	// cursors are each row's own: a read from one goes on after it, which
	// is where the page goes on when the budget cuts it there.
	cursors []string
}

// add puts a row, and the cursor that reads on after it, on the page.
func (rv *resultView) add(row any, cursor string) {
	rv.Rows = append(rv.Rows, row)
	rv.cursors = append(rv.cursors, cursor)
}

func handleGetMinionTask(ctx context.Context, s *Server, args getMinionTaskArgs) (toolResult, error) {
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	t, waitedOut := s.waitForTask(ctx, t, args.WaitSeconds)
	v := s.taskFull(ctx, t, args)
	if waitedOut {
		v.Notes = append(v.Notes, fmt.Sprintf("it had not ended when the wait was over (%s): read it again later", t.State))
	}
	v.fitBudget()
	opID, _ := uuid.Parse(t.OperationID)
	return toolResult{
		Payload:     v,
		OperationID: &opID,
		Summary:     fmt.Sprintf("read task %s", t.Line),
	}, nil
}

// taskFull is a task as get_minion_task answers it: each part best-effort.
func (s *Server) taskFull(ctx context.Context, t *model.MinionTask, args getMinionTaskArgs) minionTaskView {
	v := minionTaskView{taskRowView: toTaskRowView(t), SessionID: t.SessionID, Args: t.Args, As: actingOf(t.As), Err: deref(t.Err),
		SentAt: deref(t.SentAt), StartedAt: deref(t.StartedAt), ScheduleAt: deref(t.ScheduledAt),
		CancelAt: deref(t.CancelRequestedAt), Cancel: deref(t.CancelReason)}
	for _, c := range t.Comments {
		v.Comments = append(v.Comments, taskCommentView{
			Author:    commentAuthorOf(c),
			Text:      c.Text,
			CreatedAt: c.CreatedAt,
		})
	}

	if t.FeedbackErrors+t.FeedbackWarnings+t.FeedbackInfos+t.FeedbackIgnored > 0 {
		if fb, err := s.deps.MinionTasks.Feedback(ctx, t); err == nil {
			for i, f := range fb {
				if i == sessionDetailItems {
					break
				}
				v.Feedback = append(v.Feedback, toSessionFeedback(f))
			}
		}
	}

	if t.OutputSize > 0 {
		if out, notes := s.outputWindow(ctx, t, args); out != nil {
			v.Output = out
			v.Notes = append(v.Notes, notes...)
		} else {
			v.Notes = append(v.Notes, notes...)
		}
	}

	switch deref(t.Result) {
	case "process_list", "table", "event_sequence":
		rv, err := s.resultRows(ctx, t, args)
		if err != nil {
			v.Notes = append(v.Notes, "its result could not be read: "+err.Error())
		} else {
			v.ResultView = rv
		}
	default:
		if t.DataSize > 0 {
			data, rv, note := s.dataWindow(ctx, t, args)
			v.Data, v.ResultView = data, rv
			if note != "" {
				v.Notes = append(v.Notes, note)
			}
		}
	}
	if deref(t.DataProblem) != "" {
		v.Notes = append(v.Notes, "its data does not fit its result: "+deref(t.DataProblem))
	}

	if f, err := s.deps.MinionTasks.File(ctx, t.ID); err == nil && f != nil {
		v.Files = append(v.Files, toTaskFileView(f))
	}
	if files, err := s.deps.MinionTasks.Files(ctx, t); err == nil {
		for _, f := range files {
			v.Files = append(v.Files, toTaskFileView(f))
		}
	}
	return v
}

// fitBudget keeps a task's view within the response budget, which a single
// record is not fitted to elsewhere: a page of its result's rows (a process's
// command line, an event's cells: each as large as the minion made it) is
// cut first, its cursor moved back to the last row shown, then its output's
// window (a control character is six bytes as JSON), each cut said.
func (v *minionTaskView) fitBudget() {
	// Room for the notes the cuts add.
	limit := MaxResponseBytes - 512
	over := func() bool {
		b, err := encodeResult(v)
		return err == nil && len(b) > limit
	}
	if !over() {
		return
	}
	if rv := v.ResultView; rv != nil && len(rv.Rows) > 1 && len(rv.cursors) == len(rv.Rows) {
		rows, cursors, next := rv.Rows, rv.cursors, rv.NextCursor
		keep := func(n int) {
			rv.Rows, rv.NextCursor = rows[:n], cursors[n-1]
			if n == len(rows) {
				rv.NextCursor = next
			}
		}
		// The most rows that fit, one at least.
		lo, hi := 1, len(rows)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if keep(mid); over() {
				hi = mid - 1
			} else {
				lo = mid
			}
		}
		keep(lo)
		if lo < len(rows) {
			v.Notes = append(v.Notes, fmt.Sprintf("%d of the page's %d rows shown, to fit the response budget: result_cursor reads on", lo, len(rows)))
		}
	}
	if o := v.Output; o != nil && over() {
		text, from, to := []rune(o.Text), o.From, o.To
		// A window from a place moves its end; the lines a search found
		// keep the whole output as their range.
		window := to == from+len(text)
		keep := func(n int) {
			switch {
			case o.tail:
				o.Text, o.From = string(text[len(text)-n:]), to-n
			case window:
				o.Text, o.To = string(text[:n]), from+n
			default:
				o.Text = string(text[:n])
			}
		}
		lo, hi := 0, len(text)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if keep(mid); over() {
				hi = mid - 1
			} else {
				lo = mid
			}
		}
		keep(lo)
		v.Notes = append(v.Notes, fmt.Sprintf("the output's window was cut to %d characters to fit the response budget: output_from reads elsewhere", lo))
	}
}

func toTaskFileView(f *model.MinionFile) taskFileView {
	return taskFileView{ID: f.ID, Name: f.Name, Kind: deref(f.Kind), Size: f.Size, State: f.State, ContentType: deref(f.ContentType)}
}

// outputWindow is the part of a task's output a read shows, read as its
// session's encoding: the lines holding output_search, else from
// output_from, else the end.
func (s *Server) outputWindow(ctx context.Context, t *model.MinionTask, args getMinionTaskArgs) (*outputWindowView, []string) {
	raw, err := s.deps.MinionTasks.Output(ctx, t.ID)
	if err != nil {
		return nil, []string{"its output could not be read"}
	}
	enc, err := s.deps.MinionTasks.OutputEncoding(ctx, t.SessionID)
	if err != nil {
		enc = ""
	}
	text := []rune(textenc.Decode(enc, raw))
	out := &outputWindowView{Bytes: t.OutputSize, Of: len(text), Truncated: t.OutputTruncated}
	var notes []string
	if t.OutputTruncated {
		notes = append(notes, "core kept only the first 4 MiB of its output")
	}

	if q := strings.TrimSpace(args.OutputSearch); q != "" {
		lower := strings.ToLower(q)
		var kept []string
		size, shown, matched := 0, 0, 0
		for i, line := range strings.Split(string(text), "\n") {
			if !strings.Contains(strings.ToLower(line), lower) {
				continue
			}
			matched++
			entry := fmt.Sprintf("%d: %s", i+1, line)
			if size+len(entry) > outputWindow {
				continue
			}
			size += len(entry) + 1
			kept = append(kept, entry)
			shown++
		}
		out.Text = strings.Join(kept, "\n")
		out.From, out.To = 0, len(text)
		if matched > shown {
			notes = append(notes, fmt.Sprintf("%d of %d matching lines shown: narrow output_search", shown, matched))
		}
		if matched == 0 {
			notes = append(notes, "no line of the output holds output_search")
		}
		return out, notes
	}

	from := len(text) - outputWindow
	out.tail = args.OutputFrom == nil
	if args.OutputFrom != nil {
		from = *args.OutputFrom
	}
	from = max(0, min(from, len(text)))
	to := min(len(text), from+outputWindow)
	out.From, out.To, out.Text = from, to, string(text[from:to])
	if from > 0 || to < len(text) {
		notes = append(notes, fmt.Sprintf("output characters %d to %d of %d shown: output_from reads elsewhere, output_search finds lines",
			from, to, len(text)))
	}
	return out, notes
}

// resultRows is a page of a typed result's rows, as its view pages them.
func (s *Server) resultRows(ctx context.Context, t *model.MinionTask, args getMinionTaskArgs) (*resultView, error) {
	limit := clampPageSize(args.ResultLimit)
	search, after := optionalString(args.ResultSearch), optionalString(args.ResultCursor)
	switch deref(t.Result) {
	case "process_list":
		conn, err := s.deps.MinionTasks.MinionTaskProcesses(ctx, t.ID, search, nil, nil, &limit, after, nil, nil)
		if err != nil {
			return nil, err
		}
		rv := &resultView{Kind: "process_list", Total: conn.TotalCount, NextCursor: endCursor(conn.PageInfo),
			Columns: []string{"pid", "ppid", "name", "user", "path", "cmdline", "depth"}}
		// The edges, as the resolver fills them (nodes is a GraphQL field
		// resolver, never run in process).
		for _, e := range conn.Edges {
			p := e.Node
			rv.add([]any{p.Pid, p.Ppid, p.Name, deref(p.User), deref(p.Path), deref(p.Cmdline), p.Depth}, e.Cursor)
		}
		return rv, nil
	case "table":
		tbl, err := s.deps.MinionTasks.MinionTaskTable(ctx, t.ID, search, nil, nil, &limit, after)
		if err != nil {
			return nil, err
		}
		rv := &resultView{Kind: "table", Title: deref(tbl.Title), Total: tbl.TotalCount, NextCursor: endCursor(tbl.PageInfo)}
		for _, c := range tbl.Columns {
			rv.Columns = append(rv.Columns, c.Label)
		}
		for _, e := range tbl.Edges {
			rv.add(e.Node.Cells, e.Cursor)
		}
		return rv, nil
	default:
		seq, err := s.deps.MinionTasks.MinionTaskEventSequence(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		events, err := s.deps.MinionTasks.MinionTaskEvents(ctx, t.ID, nil, nil, search, nil, &limit, after)
		if err != nil {
			return nil, err
		}
		labels := map[string]string{}
		for _, ty := range seq.Types {
			labels[ty.Key] = ty.Label
		}
		rv := &resultView{Kind: "event_sequence", Title: deref(seq.Title), Total: events.TotalCount, NextCursor: endCursor(events.PageInfo),
			Columns: []string{"time (unix ms)", "type", "cells"}}
		for _, edge := range events.Edges {
			e := edge.Node
			label := labels[e.Type]
			if label == "" {
				label = e.Type
			}
			rv.add([]any{e.Time, label, e.Cells}, edge.Cursor)
		}
		return rv, nil
	}
}

// dataWindow is a task's data as one read shows it: whole when it is small,
// a list paged by result_cursor (an index) when it is not.
func (s *Server) dataWindow(ctx context.Context, t *model.MinionTask, args getMinionTaskArgs) (any, *resultView, string) {
	data, err := s.deps.MinionTasks.Data(ctx, t.ID)
	if err != nil {
		return nil, nil, "its data could not be read"
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, nil, "its data could not be read"
	}
	if len(encoded) <= dataWindow {
		return data, nil, ""
	}
	list, ok := data.([]any)
	if !ok {
		return nil, nil, fmt.Sprintf("its data is %d bytes of JSON, too much for one read: the operator's console shows it", len(encoded))
	}
	from := 0
	if args.ResultCursor != "" {
		if _, err := fmt.Sscan(args.ResultCursor, &from); err != nil || from < 0 {
			from = 0
		}
	}
	limit := clampPageSize(args.ResultLimit)
	rv := &resultView{Kind: deref(t.Result), Total: len(list)}
	if rv.Kind == "" {
		rv.Kind = "data"
	}
	size := 0
	i := from
	for ; i < len(list) && i < from+limit; i++ {
		b, _ := json.Marshal(list[i])
		var row any = list[i]
		if len(b) > dataWindow {
			// One item past a read alone is named, not shown: shown, it
			// went out whole, whatever its size.
			row = fmt.Sprintf("(item %d is %d bytes of JSON, too much for one read: the operator's console shows it)", i, len(b))
			b, _ = json.Marshal(row)
		}
		if size+len(b) > dataWindow && i > from {
			break
		}
		size += len(b)
		rv.add(row, fmt.Sprint(i+1))
	}
	if i < len(list) {
		rv.NextCursor = fmt.Sprint(i)
	}
	return nil, rv, fmt.Sprintf("its data is a list of %d: items %d to %d shown", len(list), from, i)
}

// commandView is a command as an agent reads it before giving it.
type commandView struct {
	ID          string      `json:"id"`
	Label       string      `json:"label,omitempty"`
	Description string      `json:"description,omitempty"`
	Params      []paramView `json:"params,omitempty"`
	Result      string      `json:"result,omitempty"`
	Action      string      `json:"action,omitempty"`
	Platforms   []string    `json:"platforms,omitempty"`
	Schedulable bool        `json:"schedulable,omitempty"`
	ByFactory   bool        `json:"byFactory,omitempty"`
	// Allowed says whether this key may give it.
	Allowed bool `json:"allowed"`
}

type paramView struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Default     any      `json:"default,omitempty"`
	Description string   `json:"description,omitempty"`
	Options     []string `json:"options,omitempty"`
}

func handleListSessionCommands(ctx context.Context, s *Server, args listSessionCommandsArgs) (toolResult, error) {
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(sess.OperationID)
	commands, err := s.deps.MinionTasks.MinionSessionCommands(ctx, sess.ID)
	if err != nil {
		return toolResult{}, toolError("failed to read the session's commands", err)
	}
	agent := gqlctx.AuthFromContext(ctx).Agent
	views := make([]commandView, 0, len(commands))
	for _, c := range commands {
		v := commandView{ID: c.ID, Label: c.Label, Description: deref(c.Description), Result: deref(c.Result), Action: deref(c.Action),
			Platforms: c.Platforms, Schedulable: c.Schedulable, ByFactory: c.Factory, Allowed: mayGive(agent, c)}
		if v.Label == v.ID {
			v.Label = ""
		}
		for _, p := range c.Params {
			pv := paramView{Key: p.Key, Type: p.Type, Required: p.Required, Default: p.Default, Description: deref(p.Description)}
			for _, o := range p.Options {
				pv.Options = append(pv.Options, o.Value)
			}
			v.Params = append(v.Params, pv)
		}
		views = append(views, v)
	}
	var notes []string
	switch {
	case agent == nil || !agent.AllowCommands:
		notes = append(notes, "this key may not run commands: these are what the minion takes, for reading its tasks")
	case agent.ApproveCommands:
		notes = append(notes, fmt.Sprintf("each command this key gives waits for an operator's approval, %d minutes at most",
			int(models.ApprovalWait.Minutes())))
	}
	payload := struct {
		Commands []commandView `json:"commands"`
		Notes    []string      `json:"notes,omitempty"`
	}{views, notes}
	return toolResult{
		Payload:     payload,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed the commands of session #%d", sess.Number),
	}, nil
}

func handleSetTaskImportant(ctx context.Context, s *Server, args setTaskImportantArgs) (toolResult, error) {
	if strings.TrimSpace(args.TaskID) == "" {
		return toolResult{}, refuse("give task_id")
	}
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(t.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	t, err = s.deps.MinionTasks.SetMinionTaskImportant(ctx, t.ID, args.Important)
	if err != nil {
		return toolResult{}, toolError("failed to mark the task", err)
	}
	verb := "starred"
	if !args.Important {
		verb = "unstarred"
	}
	return toolResult{
		Payload:     toTaskRowView(t),
		OperationID: &opID,
		Summary:     fmt.Sprintf("%s task %s", verb, t.Line),
	}, nil
}

func handleAddMinionTaskComment(ctx context.Context, s *Server, args addMinionTaskCommentArgs) (toolResult, error) {
	if strings.TrimSpace(args.TaskID) == "" {
		return toolResult{}, refuse("give task_id")
	}
	if strings.TrimSpace(args.Text) == "" {
		return toolResult{}, refuse("give text: a comment cannot be empty")
	}
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(t.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	t, err = s.deps.MinionTasks.AddMinionTaskComment(ctx, t.ID, args.Text)
	if err != nil {
		return toolResult{}, toolError("failed to comment on the task", err)
	}
	return toolResult{
		Payload:     toTaskRowView(t),
		OperationID: &opID,
		Summary:     fmt.Sprintf("commented on task %s", t.Line),
	}, nil
}

func handleQueueMinionTask(ctx context.Context, s *Server, args queueMinionTaskArgs) (toolResult, error) {
	if strings.TrimSpace(args.SessionID) == "" {
		return toolResult{}, refuse("give session_id: a command runs on the session named, never on a guess")
	}
	command := strings.TrimSpace(args.Command)
	if command == "" {
		return toolResult{}, refuse("give command: list_session_commands lists them")
	}
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	if sess.State != "OPEN" {
		return toolResult{}, refuse("session #%d is %s: its minion takes no tasks", sess.Number, strings.ToLower(sess.State))
	}
	opID, _ := uuid.Parse(sess.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	if agent := gqlctx.AuthFromContext(ctx).Agent; !agent.MayRun(command) {
		return toolResult{}, refuse("this agent key may not run %s; its commands are %s", command, strings.Join(agent.Commands, ", "))
	}
	var argsValue any
	if args.Args != nil {
		argsValue = args.Args
	}
	t, err := s.deps.MinionTasks.QueueMinionTask(ctx, sess.ID, command, argsValue, optionalString(args.At), optionalString(args.StopAt), optionalString(args.RunFor), optionalString(args.Comment))
	if err != nil {
		// What the resolver refuses (a tunnel the key may not open, args
		// that do not fit the command) is a refusal, as the checks above.
		return toolResult{}, toolError(fmt.Sprintf("failed to queue %s", command), err)
	}
	// A task held for an approval or its time runs nothing before then: a
	// wait would only hold the call for its whole length.
	waitedOut := false
	if !taskHeld(t) {
		t, waitedOut = s.waitForTask(ctx, t, args.WaitSeconds)
	}
	var notes []string
	switch {
	case t.State == models.MinionTaskAwaitingApproval:
		notes = append(notes, fmt.Sprintf("it awaits an operator's approval, until %s: nothing runs before one approves it "+
			"in the session's console; say why you need it. A rejection, or nobody deciding, cancels it.", deref(t.ApprovalUntil)))
	case t.State == models.MinionTaskScheduled:
		notes = append(notes, fmt.Sprintf("it waits for its time, %s: nothing of it goes to the minion before then", deref(t.ScheduledAt)))
	case waitedOut:
		notes = append(notes, fmt.Sprintf("it had not ended when the wait was over (%s): get_minion_task with wait_seconds reads it later", t.State))
	}
	var payload any = queuedView{toTaskRowView(t), notes}
	if args.WaitSeconds > 0 {
		full := s.taskFull(ctx, t, getMinionTaskArgs{})
		full.Notes = append(full.Notes, notes...)
		full.fitBudget()
		payload = full
	}
	return toolResult{
		Payload:     payload,
		OperationID: &opID,
		Summary:     fmt.Sprintf("gave session #%d: %s", sess.Number, t.Line),
	}, nil
}

// queuedView is a task just queued, without a wait: its row and what to
// know of it.
type queuedView struct {
	taskRowView
	Notes []string `json:"notes,omitempty"`
}

func handleCancelMinionTask(ctx context.Context, s *Server, args cancelMinionTaskArgs) (toolResult, error) {
	if strings.TrimSpace(args.TaskID) == "" {
		return toolResult{}, refuse("give task_id")
	}
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(t.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	if taskEnded(t) {
		return toolResult{}, refuse("the task already ended (%s)", t.State)
	}
	t, err = s.deps.MinionTasks.CancelMinionTask(ctx, t.ID)
	if err != nil {
		return toolResult{}, toolError("failed to stop the task", err)
	}
	return toolResult{
		Payload:     toTaskRowView(t),
		OperationID: &opID,
		Summary:     fmt.Sprintf("stopped task %s", t.Line),
	}, nil
}

func handleSetMinionTaskStop(ctx context.Context, s *Server, args setMinionTaskStopArgs) (toolResult, error) {
	if strings.TrimSpace(args.TaskID) == "" {
		return toolResult{}, refuse("give task_id")
	}
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(t.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	if taskEnded(t) {
		return toolResult{}, refuse("the task already ended (%s)", t.State)
	}
	t, err = s.deps.MinionTasks.SetMinionTaskStop(ctx, t.ID, optionalString(args.StopAt), optionalString(args.RunFor))
	if err != nil {
		return toolResult{}, toolError("failed to update scheduled stop", err)
	}
	summary := fmt.Sprintf("cleared scheduled stop on %s", t.Line)
	if t.StopAt != nil {
		summary = fmt.Sprintf("scheduled stop for %s at %s", t.Line, *t.StopAt)
	} else if t.RunFor != nil {
		summary = fmt.Sprintf("scheduled stop for %s after %s", t.Line, *t.RunFor)
	}
	return toolResult{
		Payload:     toTaskRowView(t),
		OperationID: &opID,
		Summary:     summary,
	}, nil
}

// mayGive reports whether the key may give a command, as the resolver decides
// it (QueueMinionTask): one it may run; a tunnel's or a delegate's only when it
// allows tunnels; a tunnel's only without approval, as it opens its port as it
// is queued and cannot wait. A delegate goes at the minion's next check-in, so
// an ask-first key's waits for an operator as any command does.
func mayGive(agent *gqlctx.AgentInfo, c *model.BuildCommand) bool {
	if !agent.MayRun(c.ID) {
		return false
	}
	action := deref(c.Action)
	switch {
	case protocol.IsTunnelAction(action):
		return agent.AllowTunnels && !agent.ApproveCommands
	case protocol.IsDelegateAction(action):
		return agent.AllowTunnels
	}
	return true
}
