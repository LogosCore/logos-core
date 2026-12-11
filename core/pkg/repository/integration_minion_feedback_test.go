package repository

import (
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// A session's feedback: one entry per minion id, newest first in pages,
// by level and by a word of its message or code; a task's; the newest kept
// past a cap; gone with the operation. The session counts it unread until
// marked read.
func TestIntegrationMinionFeedback(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFeedbackRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("feedback indexes: %v", err)
	}
	op, session, task := uuid.New(), uuid.New(), uuid.New()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	add := func(i int, level, msg, code string, onTask bool) bool {
		t.Helper()
		e := &models.MinionFeedback{FeedbackID: uuid.New(), OperationID: op, SessionID: session, MinionID: []byte{byte(i), 0, 0, 0, 0, 0, 0, 1},
			Level: level, Msg: msg, Code: code, Count: 1, ReceivedAt: t0.Add(time.Duration(i) * time.Second)}
		if onTask {
			e.Task = &task
		}
		added, err := repo.Add(ctx, e)
		if err != nil {
			t.Fatal(err)
		}
		return added
	}
	for i := range 5 {
		level := models.FeedbackWarning
		if i%2 == 1 {
			level = models.FeedbackError
		}
		if !add(i, level, "check-ins failed", "checkin_failed", i == 3) {
			t.Fatalf("entry %d not added", i)
		}
	}
	if add(2, models.FeedbackError, "again", "x", false) {
		t.Fatal("the same minion id twice")
	}
	if !add(5, models.FeedbackError, "The DISK is full", "disk_full", false) {
		t.Fatal("entry 5")
	}

	page, next, err := repo.List(ctx, session, FeedbackQuery{First: 4})
	if err != nil || len(page) != 4 || next == "" || page[0].Msg != "The DISK is full" {
		t.Fatalf("first page: %d %q %v", len(page), next, err)
	}
	rest, next, err := repo.List(ctx, session, FeedbackQuery{First: 4, After: next})
	if err != nil || len(rest) != 2 || next != "" || rest[1].MinionID[0] != 0 {
		t.Fatalf("second page: %d %q %v", len(rest), next, err)
	}
	errs, _, _ := repo.List(ctx, session, FeedbackQuery{Level: models.FeedbackError})
	disk, _, _ := repo.List(ctx, session, FeedbackQuery{Search: "disk"})
	byCode, _, _ := repo.List(ctx, session, FeedbackQuery{Search: "checkin_"})
	if len(errs) != 3 || len(disk) != 1 || len(byCode) != 5 {
		t.Fatalf("errors %d, disk %d, by code %d", len(errs), len(disk), len(byCode))
	}
	if _, _, err := repo.List(ctx, session, FeedbackQuery{After: "nonsense"}); err == nil {
		t.Fatal("a bad cursor passed")
	}
	if onTask, err := repo.ForTask(ctx, task, 20); err != nil || len(onTask) != 1 {
		t.Fatalf("the task's: %d %v", len(onTask), err)
	}

	if err := repo.Trim(ctx, session, 3); err != nil {
		t.Fatal(err)
	}
	kept, _, _ := repo.List(ctx, session, FeedbackQuery{})
	if len(kept) != 3 || kept[2].MinionID[0] != 3 {
		t.Fatalf("after the trim: %d", len(kept))
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if left, _, _ := repo.List(ctx, session, FeedbackQuery{}); len(left) != 0 {
		t.Fatalf("%d left with the operation gone", len(left))
	}

	// The session's counts.
	sessions := NewMinionSessionRepository(db)
	sid := uuid.New()
	if err := sessions.Insert(ctx, &models.MinionSession{SessionID: sid, OperationID: op, CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	if err := sessions.AddFeedback(ctx, sid, 1, 2, 3, t0); err != nil {
		t.Fatal(err)
	}
	// Ignored entries alone: no count, the time moves.
	if err := sessions.AddFeedback(ctx, sid, 0, 0, 0, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	s, err := sessions.FindBySessionID(ctx, sid)
	if err != nil || s.FeedbackErrors != 1 || s.FeedbackWarnings != 2 || s.FeedbackInfos != 3 || !s.FeedbackAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("counts: %+v %v", s, err)
	}
	if err := sessions.MarkFeedbackRead(ctx, sid, t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if s, _ = sessions.FindBySessionID(ctx, sid); s.FeedbackErrors != 0 || s.FeedbackWarnings != 0 || s.FeedbackInfos != 0 || s.FeedbackReadAt == nil {
		t.Fatalf("after read: %+v", s)
	}
	if err := sessions.SetFeedbackUnread(ctx, sid, 3, 4, 5); err != nil {
		t.Fatal(err)
	}
	if s, _ = sessions.FindBySessionID(ctx, sid); s.FeedbackErrors != 3 || s.FeedbackWarnings != 4 || s.FeedbackInfos != 5 {
		t.Fatalf("counted again: %+v", s)
	}
}

// A session's ignore rules: one of a kind, MaxFeedbackIgnores at most,
// taken away by id; read apart, and not with a message's session. Its
// entries of a kind marked ignored and back, each change answered once;
// the unread counted from the entries, ignored ones not.
func TestIntegrationMinionFeedbackIgnore(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFeedbackRepository(db)
	sessions := NewMinionSessionRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("indexes: %v", err)
	}
	op, sid, other, task := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	for i, id := range []uuid.UUID{sid, other} {
		if err := sessions.Insert(ctx, &models.MinionSession{SessionID: id, OperationID: op, Number: int64(i + 1), CreatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	add := func(session uuid.UUID, level, code, msg string, at time.Time) *models.MinionFeedback {
		t.Helper()
		n++
		e := &models.MinionFeedback{FeedbackID: uuid.New(), OperationID: op, SessionID: session, MinionID: []byte{byte(n), 0, 0, 0, 0, 0, 0, 2},
			Level: level, Code: code, Msg: msg, Count: 1, ReceivedAt: at, Task: &task}
		if _, err := repo.Add(ctx, e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := add(sid, models.FeedbackWarning, "checkin_failed", "3 failed", t0)
	add(sid, models.FeedbackError, "checkin_failed", "10 failed", t0.Add(2*time.Second))
	add(sid, models.FeedbackError, "", "disk is full", t0.Add(3*time.Second))
	add(sid, models.FeedbackInfo, "", "a fallback", t0.Add(4*time.Second))
	add(other, models.FeedbackWarning, "checkin_failed", "3 failed", t0)

	if got, err := repo.Get(ctx, first.FeedbackID); err != nil || got.Msg != "3 failed" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := repo.Get(ctx, uuid.New()); !IsNotFound(err) {
		t.Fatalf("get a stranger: %v", err)
	}
	if e, w, i, err := repo.Unread(ctx, sid, nil); err != nil || e != 2 || w != 1 || i != 1 {
		t.Fatalf("unread: %d %d %d %v", e, w, i, err)
	}
	readAt := t0.Add(time.Second)
	if e, w, i, _ := repo.Unread(ctx, sid, &readAt); e != 2 || w != 0 || i != 1 {
		t.Fatalf("unread since %v: %d %d %d", readAt, e, w, i)
	}

	// By code: this session's two, not the other's.
	changed, err := repo.SetIgnored(ctx, sid, "checkin_failed", "", true)
	if err != nil || len(changed) != 2 || changed[0].Task == nil || *changed[0].Task != task {
		t.Fatalf("ignored: %+v %v", changed, err)
	}
	if again, _ := repo.SetIgnored(ctx, sid, "checkin_failed", "", true); len(again) != 0 {
		t.Fatalf("ignored again: %d", len(again))
	}
	if e, w, i, _ := repo.Unread(ctx, sid, nil); e != 1 || w != 0 || i != 1 {
		t.Fatalf("unread, ignored left out: %d %d %d", e, w, i)
	}
	if theirs, _, _ := repo.List(ctx, other, FeedbackQuery{}); len(theirs) != 1 || theirs[0].Ignored {
		t.Fatalf("the other session's: %+v", theirs)
	}
	// By message, for one with no code.
	if changed, _ := repo.SetIgnored(ctx, sid, "", "disk is full", true); len(changed) != 1 || changed[0].Level != models.FeedbackError {
		t.Fatalf("by message: %+v", changed)
	}
	if e, w, i, _ := repo.Unread(ctx, sid, nil); e != 0 || w != 0 || i != 1 {
		t.Fatalf("all but the information ignored: %d %d %d", e, w, i)
	}
	if back, _ := repo.SetIgnored(ctx, sid, "checkin_failed", "", false); len(back) != 2 {
		t.Fatalf("back: %d", len(back))
	}
	if e, w, i, _ := repo.Unread(ctx, sid, nil); e != 1 || w != 1 || i != 1 {
		t.Fatalf("unread again: %d %d %d", e, w, i)
	}

	// The rules.
	rule := models.FeedbackIgnore{ID: uuid.New(), Code: "checkin_failed", By: uuid.New(), ByName: "op", At: t0}
	if added, err := sessions.AddFeedbackIgnore(ctx, sid, rule); err != nil || !added {
		t.Fatalf("add: %v %v", added, err)
	}
	same := rule
	same.ID = uuid.New()
	if added, _ := sessions.AddFeedbackIgnore(ctx, sid, same); added {
		t.Fatal("one of its kind twice")
	}
	byMsg := models.FeedbackIgnore{ID: uuid.New(), Msg: "disk is full", At: t0}
	if added, _ := sessions.AddFeedbackIgnore(ctx, sid, byMsg); !added {
		t.Fatal("a message's")
	}
	rules, err := sessions.FeedbackIgnores(ctx, sid)
	if err != nil || len(rules) != 2 || rules[0].ID != rule.ID || rules[0].ByName != "op" || rules[1].Msg != "disk is full" {
		t.Fatalf("rules: %+v %v", rules, err)
	}
	if s, _ := sessions.(*minionSessionRepository).FindForMessage(ctx, sid); len(s.FeedbackIgnores) != 0 || s.FeedbackIgnoresAt == nil {
		t.Fatalf("a message's session: %+v", s.FeedbackIgnores)
	}
	if gone, _ := sessions.RemoveFeedbackIgnore(ctx, sid, rule.ID, t0.Add(time.Minute)); !gone {
		t.Fatal("not removed")
	}
	if gone, _ := sessions.RemoveFeedbackIgnore(ctx, sid, rule.ID, t0.Add(time.Minute)); gone {
		t.Fatal("removed twice")
	}
	if s, _ := sessions.FindBySessionID(ctx, sid); len(s.FeedbackIgnores) != 1 || !s.FeedbackIgnoresAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("after removal: %+v at %v", s.FeedbackIgnores, s.FeedbackIgnoresAt)
	}
	// Full: no more.
	for i := 1; i < models.MaxFeedbackIgnores; i++ {
		if added, err := sessions.AddFeedbackIgnore(ctx, other, models.FeedbackIgnore{ID: uuid.New(), Code: "c" + strconv.Itoa(i), At: t0}); err != nil || !added {
			t.Fatalf("rule %d: %v %v", i, added, err)
		}
	}
	if added, _ := sessions.AddFeedbackIgnore(ctx, other, models.FeedbackIgnore{ID: uuid.New(), Code: "last", At: t0}); !added {
		t.Fatal("the last that fits")
	}
	if added, _ := sessions.AddFeedbackIgnore(ctx, other, models.FeedbackIgnore{ID: uuid.New(), Code: "past", At: t0}); added {
		t.Fatal("past the most a session holds")
	}
}
