package resolver

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// Minion feedback over GraphQL (minion_sessions.graphql): a session's
// warnings and errors from its minion, a page at a time; marked read for
// everyone of the operation at once; kinds of it ignored in the session,
// for everyone too; a task's own on the task.

func (r *minionSessionResolver) MinionFeedback(ctx context.Context, sessionID string, level, search, after *string, first *int) (*model.MinionFeedbackPage, error) {
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, err
	}
	if _, err := r.viewer(ctx, s.OperationID.String()); err != nil {
		return nil, err
	}
	q := repository.FeedbackQuery{Level: deref(level), Search: deref(search), After: deref(after)}
	if q.Level != "" && q.Level != models.FeedbackWarning && q.Level != models.FeedbackError && q.Level != models.FeedbackInfo {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "level is warning, error or info")
	}
	if first != nil {
		q.First = int64(*first)
	}
	out := &model.MinionFeedbackPage{Nodes: []*model.MinionFeedback{}, PageInfo: forwardPage("", deref(after))}
	if r.feedback == nil {
		return out, nil
	}
	entries, next, err := r.feedback.List(ctx, s.SessionID, q)
	if err != nil {
		if strings.Contains(err.Error(), "bad cursor") {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		return nil, err
	}
	for _, e := range entries {
		out.Nodes = append(out.Nodes, toFeedbackModel(e, s.FeedbackReadAt))
	}
	out.PageInfo = forwardPage(next, deref(after))
	return out, nil
}

func (r *minionSessionResolver) MarkMinionFeedbackRead(ctx context.Context, id string) (*model.MinionSession, error) {
	s, err := r.operatorSession(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if err := r.sessions.MarkFeedbackRead(ctx, s.SessionID, now); err != nil {
		return nil, err
	}
	s.FeedbackErrors, s.FeedbackWarnings, s.FeedbackReadAt = 0, 0, &now
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: s.SessionID.String(), OperationID: s.OperationID.String(),
	}))
	return r.withMark(ctx, s), nil
}

// SetMinionFeedbackIgnored ignores the kind of the entry id in its session
// (models.FeedbackKey: its code, else its message), or stops ignoring it:
// the rule added or taken away, the session's entries of the kind marked,
// and what they counted counted again (applyIgnore).
func (r *minionSessionResolver) SetMinionFeedbackIgnored(ctx context.Context, id string, ignored bool) (*model.MinionSession, error) {
	fid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid feedback ID")
	}
	if r.feedback == nil {
		return nil, moduleGQLError(ctx, errCodeNotFound, "feedback not found")
	}
	e, err := r.feedback.Get(ctx, fid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "feedback not found")
		}
		return nil, err
	}
	s, err := r.operatorSession(ctx, e.SessionID.String())
	if err != nil {
		return nil, err
	}
	code, msg := models.FeedbackKey(e.Code, e.Msg)
	now := time.Now().UTC()
	if ignored {
		auth := gqlctx.AuthFromContext(ctx)
		by, _ := uuid.Parse(auth.UserID)
		rule := models.FeedbackIgnore{ID: uuid.New(), Code: code, Msg: msg, By: by, ByName: auth.Username, At: now}
		added, err := r.sessions.AddFeedbackIgnore(ctx, s.SessionID, rule)
		if err != nil {
			return nil, err
		}
		// Not added: one of its kind is there (its entries are marked all
		// the same, which changes nothing), or the session has as many as
		// it holds.
		if !added && !models.FeedbackIgnored(s.FeedbackIgnores, code, msg) && len(s.FeedbackIgnores) >= models.MaxFeedbackIgnores {
			return nil, moduleGQLError(ctx, errCodeBadUserInput,
				fmt.Sprintf("a session holds %d ignore rules at most: remove one first", models.MaxFeedbackIgnores))
		}
	} else {
		for _, rule := range s.FeedbackIgnores {
			if rule.Matches(code, msg) {
				if _, err := r.sessions.RemoveFeedbackIgnore(ctx, s.SessionID, rule.ID, now); err != nil {
					return nil, err
				}
			}
		}
	}
	return r.applyIgnore(ctx, s, code, msg, ignored)
}

// RemoveMinionFeedbackIgnore takes the session's rule of ruleID away, its
// entries counted again.
func (r *minionSessionResolver) RemoveMinionFeedbackIgnore(ctx context.Context, sessionID, ruleID string) (*model.MinionSession, error) {
	rid, err := uuid.Parse(ruleID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid rule ID")
	}
	s, err := r.operatorSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(s.FeedbackIgnores, func(rule models.FeedbackIgnore) bool { return rule.ID == rid })
	if i < 0 {
		return nil, moduleGQLError(ctx, errCodeNotFound, "ignore rule not found")
	}
	rule := s.FeedbackIgnores[i]
	if _, err := r.sessions.RemoveFeedbackIgnore(ctx, s.SessionID, rid, time.Now().UTC()); err != nil {
		return nil, err
	}
	return r.applyIgnore(ctx, s, rule.Code, rule.Msg, false)
}

// applyIgnore marks the session's entries of a kind ignored or not, moves
// what they counted on their tasks between their level and ignored, counts
// the session's unread again, and says the session and the tasks changed.
// What it counts is what it changed: an entry that came meanwhile, as the
// rules were before, is counted as it was marked.
func (r *minionSessionResolver) applyIgnore(ctx context.Context, s *models.MinionSession, code, msg string, ignored bool) (*model.MinionSession, error) {
	if r.feedback == nil {
		return r.reread(ctx, s)
	}
	changed, err := r.feedback.SetIgnored(ctx, s.SessionID, code, msg, ignored)
	if err != nil {
		return nil, err
	}
	// Ignored: out of its level, into ignored; and back.
	sign := 1
	if ignored {
		sign = -1
	}
	type tally struct{ errs, warns, infos, ignored int }
	byTask := map[uuid.UUID]tally{}
	for _, e := range changed {
		if e.Task == nil {
			continue
		}
		n := byTask[*e.Task]
		switch e.Level {
		case models.FeedbackError:
			n.errs += sign
		case models.FeedbackInfo:
			n.infos += sign
		default:
			n.warns += sign
		}
		n.ignored -= sign
		byTask[*e.Task] = n
	}
	for id, n := range byTask {
		if r.tasks == nil {
			break
		}
		t, err := r.tasks.AddFeedback(ctx, s.SessionID, id, n.errs, n.warns, n.infos, n.ignored)
		if repository.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("count a task's feedback: %w", err)
		}
		r.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{
			TaskID: t.TaskID.String(), SessionID: t.SessionID.String(), OperationID: t.OperationID.String(),
		}))
	}
	// The session's unread, counted from its entries: read again, so a
	// read meanwhile counts.
	fresh, err := r.sessions.FindBySessionID(ctx, s.SessionID)
	if err != nil {
		return nil, err
	}
	errs, warns, err := r.feedback.Unread(ctx, s.SessionID, fresh.FeedbackReadAt)
	if err != nil {
		return nil, err
	}
	if err := r.sessions.SetFeedbackUnread(ctx, s.SessionID, errs, warns); err != nil {
		return nil, err
	}
	return r.reread(ctx, s)
}

// reread reads the session again after a change, and says it changed.
func (r *minionSessionResolver) reread(ctx context.Context, s *models.MinionSession) (*model.MinionSession, error) {
	after, err := r.sessions.FindBySessionID(ctx, s.SessionID)
	if err != nil {
		return nil, err
	}
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: after.SessionID.String(), OperationID: after.OperationID.String(),
	}))
	return r.withMark(ctx, after), nil
}

// FeedbackIgnores is MinionSession.feedbackIgnores: its rules, read apart.
func (r *minionSessionResolver) FeedbackIgnores(ctx context.Context, s *model.MinionSession) ([]*model.MinionFeedbackIgnore, error) {
	sid, err := uuid.Parse(s.ID)
	if err != nil {
		return nil, fmt.Errorf("session id %q: %w", s.ID, err)
	}
	rules, err := r.sessions.FeedbackIgnores(ctx, sid)
	if err != nil {
		return nil, err
	}
	out := make([]*model.MinionFeedbackIgnore, len(rules))
	for i, rule := range rules {
		out[i] = &model.MinionFeedbackIgnore{ID: rule.ID.String(), Code: strPtr(rule.Code), Msg: strPtr(rule.Msg),
			By: rule.By.String(), ByName: strPtr(rule.ByName), At: rule.At.UTC().Format(time.RFC3339Nano)}
	}
	return out, nil
}

// Feedback is MinionTask.feedback: what its minion said of it, newest first.
func (r *minionTaskResolver) Feedback(ctx context.Context, t *model.MinionTask) ([]*model.MinionFeedback, error) {
	out := []*model.MinionFeedback{}
	if r.feedback == nil {
		return out, nil
	}
	id, err := uuid.Parse(t.ID)
	if err != nil {
		return nil, fmt.Errorf("task id %q: %w", t.ID, err)
	}
	entries, err := r.feedback.ForTask(ctx, id, 20)
	if err != nil || len(entries) == 0 {
		return out, err
	}
	var readAt *time.Time
	if sid, err := uuid.Parse(t.SessionID); err == nil {
		if s, err := r.sessions.FindBySessionID(ctx, sid); err == nil {
			readAt = s.FeedbackReadAt
		}
	}
	for _, e := range entries {
		out = append(out, toFeedbackModel(e, readAt))
	}
	return out, nil
}

// toFeedbackModel is an entry as GraphQL has it: unread when it is an error
// or a warning, not ignored, that came after the session's feedback was
// last marked read (information is never unread: it is counted nowhere).
func toFeedbackModel(e models.MinionFeedback, readAt *time.Time) *model.MinionFeedback {
	unread := e.Level != models.FeedbackInfo && !e.Ignored && (readAt == nil || e.ReceivedAt.After(*readAt))
	m := &model.MinionFeedback{ID: e.FeedbackID.String(), Level: e.Level, Msg: e.Msg, Code: strPtr(e.Code), Count: max(e.Count, 1),
		ReceivedAt: e.ReceivedAt.UTC().Format(time.RFC3339Nano), Unread: unread, Ignored: e.Ignored}
	if e.Task != nil {
		id := e.Task.String()
		m.TaskID = &id
	}
	if e.At != nil {
		at := e.At.UTC().Format(time.RFC3339)
		m.At = &at
	}
	return m
}
