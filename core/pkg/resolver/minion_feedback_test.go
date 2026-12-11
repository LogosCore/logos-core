package resolver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// An entry is unread when it is not ignored and came after the session's
// feedback was last marked read, whatever its level.
func TestFeedbackUnread(t *testing.T) {
	readAt := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	before, after := readAt.Add(-time.Minute), readAt.Add(time.Minute)
	for _, c := range []struct {
		level    string
		received time.Time
		readAt   *time.Time
		ignored  bool
		want     bool
	}{
		{models.FeedbackError, after, &readAt, false, true},
		{models.FeedbackWarning, after, &readAt, false, true},
		{models.FeedbackWarning, after, nil, false, true},
		{models.FeedbackWarning, before, &readAt, false, false},
		{models.FeedbackError, before, &readAt, false, false},
		{models.FeedbackError, after, nil, false, true},
		{models.FeedbackInfo, after, &readAt, false, true},
		{models.FeedbackInfo, after, nil, false, true},
		{models.FeedbackInfo, before, &readAt, false, false},
		{models.FeedbackInfo, after, nil, true, false},
		{models.FeedbackError, after, &readAt, true, false},
		{models.FeedbackWarning, after, nil, true, false},
	} {
		e := models.MinionFeedback{FeedbackID: uuid.New(), Level: c.level, Msg: "m", Count: 1, ReceivedAt: c.received, Ignored: c.ignored}
		m := toFeedbackModel(e, c.readAt)
		if m.Unread != c.want || m.Ignored != c.ignored {
			t.Errorf("%s received %v, read at %v, ignored %v: unread %v, want %v", c.level, c.received, c.readAt, c.ignored, m.Unread, c.want)
		}
	}
}

// A kind is a code; an entry with none, its exact message.
func TestFeedbackIgnoreMatches(t *testing.T) {
	code := models.FeedbackIgnore{Code: "checkin_failed"}
	msg := models.FeedbackIgnore{Msg: "disk is full"}
	for _, c := range []struct {
		rule      models.FeedbackIgnore
		code, msg string
		want      bool
	}{
		{code, "checkin_failed", "3 check-ins failed", true},
		{code, "checkin_failed", "", true},
		{code, "", "checkin_failed", false},
		{msg, "", "disk is full", true},
		{msg, "disk", "disk is full", false},
		{msg, "", "disk is full!", false},
	} {
		if got := c.rule.Matches(c.code, c.msg); got != c.want {
			t.Errorf("%+v matches %q %q: %v, want %v", c.rule, c.code, c.msg, got, c.want)
		}
	}
}

type ignoreSessions struct {
	repository.IMinionSessionRepository
	s      *models.MinionSession
	unread [3]int
}

func (f *ignoreSessions) FindBySessionID(context.Context, uuid.UUID) (*models.MinionSession, error) {
	c := *f.s
	return &c, nil
}

func (f *ignoreSessions) SetFeedbackUnread(_ context.Context, _ uuid.UUID, errs, warns, infos int) error {
	f.unread = [3]int{errs, warns, infos}
	f.s.FeedbackErrors, f.s.FeedbackWarnings, f.s.FeedbackInfos = errs, warns, infos
	return nil
}

type ignoreFeedback struct {
	repository.IMinionFeedbackRepository
	changed []models.MinionFeedback
	set     *bool
	readAt  *time.Time
}

func (f *ignoreFeedback) SetIgnored(_ context.Context, _ uuid.UUID, _, _ string, ignored bool) ([]models.MinionFeedback, error) {
	f.set = &ignored
	return f.changed, nil
}

func (f *ignoreFeedback) Unread(_ context.Context, _ uuid.UUID, readAt *time.Time) (int, int, int, error) {
	f.readAt = readAt
	return 2, 1, 3, nil
}

type ignoreTasks struct {
	SessionTasks
	got map[uuid.UUID][4]int
}

func (f *ignoreTasks) AddFeedback(_ context.Context, sid, id uuid.UUID, errs, warns, infos, ignored int) (*models.MinionTask, error) {
	if f.got == nil {
		f.got = map[uuid.UUID][4]int{}
	}
	f.got[id] = [4]int{errs, warns, infos, ignored}
	return &models.MinionTask{TaskID: id, SessionID: sid}, nil
}

func (f *ignoreTasks) CountAwaitingApproval(context.Context, []uuid.UUID) (map[uuid.UUID]int, error) {
	return nil, nil
}

// A rule added moves what its entries counted on their tasks from their
// level to ignored, and back as it goes; the session's unread is counted
// again from its entries, as read at the session's FeedbackReadAt read
// afresh.
func TestApplyIgnore(t *testing.T) {
	readAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	sid, a, b := uuid.New(), uuid.New(), uuid.New()
	sess := &models.MinionSession{SessionID: sid, OperationID: uuid.New(), FeedbackErrors: 5, FeedbackReadAt: &readAt}
	changed := []models.MinionFeedback{
		{Level: models.FeedbackError, Task: &a},
		{Level: models.FeedbackError, Task: &a},
		{Level: models.FeedbackWarning, Task: &a},
		{Level: models.FeedbackInfo, Task: &b},
		{Level: models.FeedbackWarning},
	}
	for _, ignored := range []bool{true, false} {
		sessions := &ignoreSessions{s: sess}
		feedback := &ignoreFeedback{changed: changed}
		tasks := &ignoreTasks{}
		r := &minionSessionResolver{sessions: sessions, feedback: feedback, tasks: tasks, bus: eventbus.NewEventBus(zap.NewNop())}
		out, err := r.applyIgnore(context.Background(), sess, "checkin_failed", "", ignored)
		if err != nil {
			t.Fatal(err)
		}
		if feedback.set == nil || *feedback.set != ignored {
			t.Fatalf("ignored %v: marked %v", ignored, feedback.set)
		}
		s := 1
		if ignored {
			s = -1
		}
		if got, want := tasks.got[a], [4]int{2 * s, s, 0, -3 * s}; got != want {
			t.Errorf("ignored %v: task a %v, want %v", ignored, got, want)
		}
		if got, want := tasks.got[b], [4]int{0, 0, s, -s}; got != want {
			t.Errorf("ignored %v: task b %v, want %v", ignored, got, want)
		}
		if len(tasks.got) != 2 {
			t.Errorf("ignored %v: %d tasks counted", ignored, len(tasks.got))
		}
		if feedback.readAt == nil || !feedback.readAt.Equal(readAt) || sessions.unread != [3]int{2, 1, 3} {
			t.Errorf("ignored %v: counted from %v: %v", ignored, feedback.readAt, sessions.unread)
		}
		if out.FeedbackErrors != 2 || out.FeedbackWarnings != 1 || out.FeedbackInfos != 3 {
			t.Errorf("ignored %v: answered %d errors, %d warnings, %d infos", ignored, out.FeedbackErrors, out.FeedbackWarnings, out.FeedbackInfos)
		}
	}
}
