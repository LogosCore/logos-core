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

func (f *fakeSessions) AddFeedback(_ context.Context, id uuid.UUID, errs, warns int, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.rows {
		if f.rows[i].SessionID == id {
			r := &f.rows[i]
			r.FeedbackErrors += errs
			r.FeedbackWarnings += warns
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

// A minion's feedback is kept with its session, its errors and warnings
// counted unread; the message sent again adds nothing; one that does not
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

// Information is kept as the others are and counted nowhere as unread: the
// session's FeedbackAt moves (its views read it again), its counts do not;
// the task it is about counts it apart.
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
	if row.FeedbackErrors+row.FeedbackWarnings != 0 || row.FeedbackAt == nil {
		t.Fatalf("session: %d errors, %d warnings, at %v", row.FeedbackErrors, row.FeedbackWarnings, row.FeedbackAt)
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
	if row.FeedbackErrors != 1 || row.FeedbackWarnings != 1 || row.FeedbackAt == nil {
		t.Fatalf("session: %d errors, %d warnings", row.FeedbackErrors, row.FeedbackWarnings)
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
