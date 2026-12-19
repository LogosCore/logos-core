package minionsync

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// fakeFeedback keeps entries, one per session and minion id.
type fakeFeedback struct {
	repository.IMinionFeedbackRepository
	rows    []models.MinionFeedback
	trimmed int
}

func (f *fakeFeedback) Add(_ context.Context, e *models.MinionFeedback) (bool, error) {
	for _, r := range f.rows {
		if r.SessionID == e.SessionID && bytes.Equal(r.MinionID, e.MinionID) {
			return false, nil
		}
	}
	f.rows = append(f.rows, *e)
	return true, nil
}

func (f *fakeFeedback) Trim(context.Context, uuid.UUID, int) error { f.trimmed++; return nil }

func (f *fakeSessions) AddFeedback(_ context.Context, id uuid.UUID, errs, warns, infos int, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.rows {
		if f.rows[i].SessionID == id {
			r := &f.rows[i]
			r.FeedbackErrors += errs
			r.FeedbackWarnings += warns
			r.FeedbackInfos += infos
			r.FeedbackAt = &at
		}
	}
	return nil
}

func (f *fakeSessions) FeedbackIgnores(_ context.Context, id uuid.UUID) ([]models.FeedbackIgnore, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.SessionID == id {
			return r.FeedbackIgnores, nil
		}
	}
	return nil, nil
}

// A minion's feedback is kept with its session, counted unread; the message sent again adds nothing; one that does not
// read is refused; the task it names is kept, and counted on that task
// when it is the session's.
func TestFeedback(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)
	sid, row := helloWith(t, r, nil)
	task := uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{{TaskID: task, SessionID: sid}}}
	r.svc.WithTasks(tasks)
	warn := protocol.FeedbackItem{T: protocol.ItemFeedback, ID: bytes.Repeat([]byte{1}, 8), Level: protocol.FeedbackWarning,
		Msg: "3 check-ins failed", Code: "checkin_failed", At: 1_800_000_000, Count: 3}
	fail := protocol.FeedbackItem{T: protocol.ItemFeedback, ID: bytes.Repeat([]byte{2}, 8), Level: protocol.FeedbackError,
		Msg: "the task panicked", Code: "task_panic", Task: task[:]}
	checkIn := checkInOf(t, r, sid)
	id := protocol.NewMessageID()
	send := func(items ...any) {
		t.Helper()
		if _, err := r.sendUnder(t, sid, r.keys, id, items...); err != nil {
			t.Fatal(err)
		}
	}
	send(warn, fail)
	// Both kept, both unread.
	if len(feedback.rows) != 2 || row.FeedbackErrors != 1 || row.FeedbackWarnings != 1 || row.FeedbackAt == nil {
		t.Fatalf("kept %d; session %d errors, %d warnings", len(feedback.rows), row.FeedbackErrors, row.FeedbackWarnings)
	}
	if e := feedback.rows[1]; e.Level != models.FeedbackError || e.Task == nil || *e.Task != task || e.Code != "task_panic" || e.Count != 1 {
		t.Fatalf("the error: %+v", e)
	}
	if e := feedback.rows[0]; e.At == nil || e.At.Unix() != 1_800_000_000 || e.Count != 3 {
		t.Fatalf("the warning: %+v", e)
	}
	if tt := tasks.find(task); tt.FeedbackErrors != 1 || tt.FeedbackWarnings != 0 {
		t.Fatalf("the task counts %d errors, %d warnings", tt.FeedbackErrors, tt.FeedbackWarnings)
	}
	// The same message again (its reply lost): nothing new.
	id = protocol.NewMessageID()
	send(warn, fail)
	if len(feedback.rows) != 2 || row.FeedbackErrors != 1 || row.FeedbackWarnings != 1 || tasks.find(task).FeedbackErrors != 1 {
		t.Fatalf("sent again: %d kept, %d errors, task %d errors", len(feedback.rows), row.FeedbackErrors, tasks.find(task).FeedbackErrors)
	}
	// About a task not the session's: kept, counted on no task.
	other := fail
	other.ID = bytes.Repeat([]byte{3}, 8)
	stranger := uuid.New()
	other.Task = stranger[:]
	id = protocol.NewMessageID()
	send(other)
	if len(feedback.rows) != 3 || row.FeedbackErrors != 2 {
		t.Fatalf("about a stranger: %d kept, session %d errors", len(feedback.rows), row.FeedbackErrors)
	}
	bad := warn
	bad.ID = []byte{1}
	errs := 0
	for _, it := range checkIn(bad) {
		if protocol.ItemType(it) == protocol.ItemErr {
			errs++
		}
	}
	if errs != 1 {
		t.Fatalf("%d errs for feedback that does not read", errs)
	}
}

// Information is kept and counted unread as the others are; the task it is
// about counts it apart (it marks no task in a list).
func TestFeedbackInfo(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)
	sid, row := helloWith(t, r, nil)
	task := uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{{TaskID: task, SessionID: sid}}}
	r.svc.WithTasks(tasks)
	info := protocol.FeedbackItem{T: protocol.ItemFeedback, ID: bytes.Repeat([]byte{4}, 8), Level: protocol.FeedbackInfo,
		Msg: "a fallback taken", Code: "fallback", Task: task[:]}
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), info); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 1 || feedback.rows[0].Level != models.FeedbackInfo {
		t.Fatalf("kept %+v", feedback.rows)
	}
	if row.FeedbackInfos != 1 || row.FeedbackErrors+row.FeedbackWarnings != 0 || row.FeedbackAt == nil {
		t.Fatalf("session: %d infos, %d errors, %d warnings, at %v", row.FeedbackInfos, row.FeedbackErrors, row.FeedbackWarnings, row.FeedbackAt)
	}
	if tt := tasks.find(task); tt.FeedbackInfos != 1 || tt.FeedbackErrors+tt.FeedbackWarnings != 0 {
		t.Fatalf("the task counts %d infos, %d errors, %d warnings", tt.FeedbackInfos, tt.FeedbackErrors, tt.FeedbackWarnings)
	}
}

// The session's ignore rules mark what they match ignored as it comes,
// whatever its level: a code's, and an exact message's for an entry with no
// code. Ignored entries count nowhere as unread; their task counts them
// apart; the session's FeedbackAt moves all the same. Another session has
// rules of its own.
func TestFeedbackIgnored(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)
	sid, row := helloWith(t, r, nil)
	task := uuid.New()
	tasks := &fakeTasks{rows: []models.MinionTask{{TaskID: task, SessionID: sid}}}
	r.svc.WithTasks(tasks)
	row.FeedbackIgnores = []models.FeedbackIgnore{{ID: uuid.New(), Code: "checkin_failed"}, {ID: uuid.New(), Msg: "disk is full"}}
	item := func(n byte, level int, code, msg string) protocol.FeedbackItem {
		return protocol.FeedbackItem{T: protocol.ItemFeedback, ID: bytes.Repeat([]byte{n}, 8), Level: level, Code: code, Msg: msg, Task: task[:]}
	}
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(),
		item(1, protocol.FeedbackWarning, "checkin_failed", "3 check-ins failed"),
		item(2, protocol.FeedbackError, "checkin_failed", "10 check-ins failed"),
		item(3, protocol.FeedbackError, "", "disk is full"),
		// A code's entry is matched by its code alone, not its message.
		item(4, protocol.FeedbackError, "disk", "disk is full"),
		item(5, protocol.FeedbackWarning, "", "disk is nearly full"),
	); err != nil {
		t.Fatal(err)
	}
	var ignored []string
	for _, e := range feedback.rows {
		if e.Ignored {
			ignored = append(ignored, e.Msg)
		}
	}
	if len(feedback.rows) != 5 || len(ignored) != 3 {
		t.Fatalf("kept %d, ignored %q", len(feedback.rows), ignored)
	}
	if row.FeedbackErrors != 1 || row.FeedbackWarnings != 1 || row.FeedbackInfos != 0 || row.FeedbackAt == nil {
		t.Fatalf("session: %d errors, %d warnings, %d infos", row.FeedbackErrors, row.FeedbackWarnings, row.FeedbackInfos)
	}
	if tt := tasks.find(task); tt.FeedbackErrors != 1 || tt.FeedbackWarnings != 1 || tt.FeedbackInfos != 0 || tt.FeedbackIgnored != 3 {
		t.Fatalf("the task: %d errors, %d warnings, %d infos, %d ignored", tt.FeedbackErrors, tt.FeedbackWarnings, tt.FeedbackInfos, tt.FeedbackIgnored)
	}
	// Ignored alone: nothing unread, FeedbackAt moves.
	before := *row.FeedbackAt
	later := before.Add(time.Minute)
	r.svc.now = func() time.Time { return later }
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), item(6, protocol.FeedbackError, "checkin_failed", "11 check-ins failed")); err != nil {
		t.Fatal(err)
	}
	if row.FeedbackErrors != 1 || row.FeedbackWarnings != 1 || !row.FeedbackAt.After(before) {
		t.Fatalf("ignored alone: %d errors, %d warnings, at %v (was %v)", row.FeedbackErrors, row.FeedbackWarnings, row.FeedbackAt, before)
	}
}

// A restart (a new process claims the persisted session) is told the
// operators: core's own information on the session, unread, once for each
// restart, saying which process took over from which; ignored as a
// minion's is, by its code.
func TestRestartFeedback(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)
	sid, _ := openSession(t, r)
	b2, keys2 := r.persistedBuild(t, sid)
	if _, err := r.sendUnder(t, b2.BuildID, keys2, protocol.NewMessageID(), claimHello("web01-new", sid)); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 1 {
		t.Fatalf("kept %d", len(feedback.rows))
	}
	e := feedback.rows[0]
	if e.Source != models.FeedbackFromCore || e.Code != models.FeedbackCodeRestart || e.Level != models.FeedbackInfo ||
		string(e.MinionID) != "core:restart:1" || e.Ignored {
		t.Fatalf("the restart: %+v", e)
	}
	if want := "The minion restarted: process 777 on web01-new took over the session from process 4242 on web01."; e.Msg != want {
		t.Fatalf("said %q", e.Msg)
	}
	if got := restartMsg(models.MinionHello{PID: 1028, Host: "wsrv"}, protocol.HelloItem{PID: 1028, Host: "wsrv"}); got != "The minion re-staged and reclaimed the session (process 1028 on wsrv)." {
		t.Fatalf("same process reclaim said %q", got)
	}
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	if row.FeedbackInfos != 1 || row.FeedbackAt == nil {
		t.Fatalf("session: %d infos", row.FeedbackInfos)
	}
	// The next restart is another; ignored, it counts nowhere.
	r.sessions.mu.Lock()
	for i := range r.sessions.rows {
		if r.sessions.rows[i].SessionID == sid {
			r.sessions.rows[i].FeedbackIgnores = []models.FeedbackIgnore{{ID: uuid.New(), Code: models.FeedbackCodeRestart}}
		}
	}
	r.sessions.mu.Unlock()
	b3, keys3 := r.persistedBuild(t, sid)
	if _, err := r.sendUnder(t, b3.BuildID, keys3, protocol.NewMessageID(), claimHello("web01-3", sid)); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 2 || string(feedback.rows[1].MinionID) != "core:restart:2" || !feedback.rows[1].Ignored {
		t.Fatalf("the second restart: %+v", feedback.rows)
	}
	if row, _ = r.sessions.FindBySessionID(context.Background(), sid); row.FeedbackInfos != 1 {
		t.Fatalf("ignored, counted: %d infos", row.FeedbackInfos)
	}
}

func TestMachineIDChanged(t *testing.T) {
	stableA := protocol.MachineID(protocol.MachineLinuxMachineID, "aaa")
	ephemA := protocol.MachineID(protocol.MachineEphemeral, "e1")

	cases := []struct {
		name      string
		was       string
		nowSource int
		nowValue  string
		want      bool
	}{
		{"different stable ids", stableA, protocol.MachineLinuxMachineID, "bbb", true},
		{"same stable id", stableA, protocol.MachineLinuxMachineID, "aaa", false},
		{"empty was", "", protocol.MachineLinuxMachineID, "bbb", false},
		{"empty now", stableA, 0, "", false},
		{"ephemeral was", ephemA, protocol.MachineLinuxMachineID, "bbb", false},
		{"ephemeral now", stableA, protocol.MachineEphemeral, "e2", false},
		{"both ephemeral", ephemA, protocol.MachineEphemeral, "e2", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := machineIDChanged(models.MinionHello{MachineID: tc.was}, protocol.HelloItem{MachineSource: tc.nowSource, MachineValue: tc.nowValue})
			if got != tc.want {
				t.Fatalf("machineIDChanged(%q, %d:%q) = %v, want %v", tc.was, tc.nowSource, tc.nowValue, got, tc.want)
			}
		})
	}
}

func TestMachineIDChangedFeedback(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)

	// Open a session with stable machine ID A.
	h := hello("web01")
	h.MachineSource, h.MachineValue = protocol.MachineLinuxMachineID, "machine-aaa"
	reply, err := r.send(t, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatal(err)
	}
	sid := sessionID(t, r.open(t, reply))
	row, _ := r.sessions.FindBySessionID(context.Background(), sid)
	if row.Hello.MachineID != "linux-machine-id:machine-aaa" {
		t.Fatalf("initial machine id: %q", row.Hello.MachineID)
	}

	// Ignore core.restart on this session to verify core.machine_id_changed still alerts.
	r.sessions.mu.Lock()
	for i := range r.sessions.rows {
		if r.sessions.rows[i].SessionID == sid {
			r.sessions.rows[i].FeedbackIgnores = []models.FeedbackIgnore{{ID: uuid.New(), Code: models.FeedbackCodeRestart}}
		}
	}
	r.sessions.mu.Unlock()

	// Claim persisted session from a different stable machine ID B.
	b2, keys2 := r.persistedBuild(t, sid)
	claim := claimHello("web02", sid)
	claim.MachineSource, claim.MachineValue = protocol.MachineLinuxMachineID, "machine-bbb"
	if _, err := r.sendUnder(t, b2.BuildID, keys2, protocol.NewMessageID(), claim); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 2 {
		t.Fatalf("expected restart + machine_id_changed feedback, got %+v", feedback.rows)
	}
	warn := feedback.rows[1]
	if warn.Source != models.FeedbackFromCore || warn.Code != models.FeedbackCodeMachineIDChanged ||
		warn.Level != models.FeedbackWarning || string(warn.MinionID) != "core:machine_id_changed:restart:1" || warn.Ignored {
		t.Fatalf("unexpected claim warning: %+v", warn)
	}
	row, _ = r.sessions.FindBySessionID(context.Background(), sid)
	if row.FeedbackWarnings != 1 || row.FeedbackInfos != 0 {
		t.Fatalf("session counts: warnings=%d infos=%d", row.FeedbackWarnings, row.FeedbackInfos)
	}
	if len(row.Restarts) != 1 || row.Restarts[0].MachineID != "linux-machine-id:machine-bbb" {
		t.Fatalf("restart record missing machine_id: %+v", row.Restarts)
	}

	// Unsolicited rehello on the active session with a third stable machine ID C.
	rehello := hello("web02")
	rehello.PID = 777
	rehello.MachineSource, rehello.MachineValue = protocol.MachineLinuxMachineID, "machine-ccc"
	if _, err := r.sendUnder(t, sid, keys2, protocol.NewMessageID(), rehello); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 3 {
		t.Fatalf("expected 3 feedback rows after rehello, got %+v", feedback.rows)
	}
	rehelloWarn := feedback.rows[2]
	if rehelloWarn.Source != models.FeedbackFromCore || rehelloWarn.Code != models.FeedbackCodeMachineIDChanged ||
		rehelloWarn.Level != models.FeedbackWarning || rehelloWarn.Ignored {
		t.Fatalf("unexpected rehello warning: %+v", rehelloWarn)
	}
	row, _ = r.sessions.FindBySessionID(context.Background(), sid)
	if row.FeedbackWarnings != 2 {
		t.Fatalf("session warnings after rehello: %d", row.FeedbackWarnings)
	}

	// Rehello with an ephemeral machine ID should not emit a warning.
	ephemRehello := hello("web02")
	ephemRehello.PID = 777
	ephemRehello.MachineSource, ephemRehello.MachineValue = protocol.MachineEphemeral, "tmp-123"
	if _, err := r.sendUnder(t, sid, keys2, protocol.NewMessageID(), ephemRehello); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 3 {
		t.Fatalf("ephemeral machine_id should not emit warning, got %+v", feedback.rows)
	}
}

func TestDefaultFeedbackIgnoresSeededOnSessionOpen(t *testing.T) {
	r := newRig(t)
	feedback := &fakeFeedback{}
	r.svc.WithFeedback(feedback)
	r.build.ModuleName = "bob"
	r.build.DefaultFeedbackIgnores = []string{models.FeedbackCodeRestart, "noisy_retry"}

	sid, row := helloWith(t, r, nil)
	if row.FeedbackIgnoresAt == nil {
		t.Fatal("expected FeedbackIgnoresAt to be set when defaults are seeded")
	}
	if len(row.FeedbackIgnores) != 2 {
		t.Fatalf("expected 2 seeded ignore rules, got %+v", row.FeedbackIgnores)
	}
	if row.FeedbackIgnores[0].Code != models.FeedbackCodeRestart || row.FeedbackIgnores[0].By != uuid.Nil || row.FeedbackIgnores[0].ByName != "bob (default)" {
		t.Fatalf("unexpected seeded rule[0]: %+v", row.FeedbackIgnores[0])
	}
	if row.FeedbackIgnores[1].Code != "noisy_retry" || row.FeedbackIgnores[1].By != uuid.Nil || row.FeedbackIgnores[1].ByName != "bob (default)" {
		t.Fatalf("unexpected seeded rule[1]: %+v", row.FeedbackIgnores[1])
	}

	// Matching feedback is marked ignored immediately; non-matching increments unread.
	item := func(n byte, level int, code, msg string) protocol.FeedbackItem {
		return protocol.FeedbackItem{T: protocol.ItemFeedback, ID: bytes.Repeat([]byte{n}, 8), Level: level, Code: code, Msg: msg}
	}
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(),
		item(1, protocol.FeedbackWarning, "noisy_retry", "retrying"),
		item(2, protocol.FeedbackError, "real_error", "boom"),
	); err != nil {
		t.Fatal(err)
	}
	if len(feedback.rows) != 2 {
		t.Fatalf("expected 2 feedback rows, got %d", len(feedback.rows))
	}
	if !feedback.rows[0].Ignored || feedback.rows[1].Ignored {
		t.Fatalf("unexpected ignored flags: %+v", feedback.rows)
	}
	if row.FeedbackErrors != 1 || row.FeedbackWarnings != 0 || row.FeedbackInfos != 0 {
		t.Fatalf("session counts: errors=%d warnings=%d infos=%d", row.FeedbackErrors, row.FeedbackWarnings, row.FeedbackInfos)
	}
}
