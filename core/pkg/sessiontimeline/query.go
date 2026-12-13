package sessiontimeline

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// TimelineResult is the session timeline returned for a requested [from, to]
// window, combining persisted spans, global core-offline windows, live overdue
// projections, and Day-1 synthesis for pre-existing sessions.
type TimelineResult struct {
	SessionID        uuid.UUID
	SessionCreatedAt time.Time
	SessionClosedAt  *time.Time
	ServerNow        time.Time
	Spans            []models.MinionSessionSpan
}

// Timeline loads a session's timeline overlapping [from, to].
func (s *Service) Timeline(ctx context.Context, sess *models.MinionSession, from, to *time.Time) (*TimelineResult, error) {
	now := s.now()
	endBound := now
	if sess.ClosedAt != nil && sess.ClosedAt.Before(endBound) {
		endBound = *sess.ClosedAt
	}
	qFrom := sess.CreatedAt
	if from != nil && from.After(qFrom) {
		qFrom = *from
	}
	qTo := endBound
	if to != nil && to.Before(qTo) {
		qTo = *to
	}
	if qTo.Before(qFrom) {
		qTo = qFrom
	}

	var spans []models.MinionSessionSpan
	var hasAny bool
	if s.spans != nil {
		var err error
		hasAny, err = s.spans.HasAnyForSession(ctx, sess.SessionID)
		if err != nil {
			return nil, err
		}
		if hasAny {
			spans, err = s.spans.FindOverlapping(ctx, sess.SessionID, qFrom, qTo)
			if err != nil {
				return nil, err
			}
		}
	}

	if !hasAny {
		spans = s.synthesizePreFeatureTimeline(ctx, sess, qFrom, qTo, endBound)
	} else if !s.inRecoveryGrace(sess, now) {
		spans = projectLiveOverdue(sess, spans, now)
	}

	// Project streaming, monitoring (event_sequence, media_stream, stream_file)
	// and long-running tasks (>= 1m) directly from MinionTask records.
	if actSpans := s.activitySpansFromTasks(ctx, sess, qFrom, qTo, endBound); len(actSpans) > 0 {
		spans = append(spans, actSpans...)
	}

	if s.spans != nil {
		winFrom := qFrom
		if sess.CreatedAt.After(winFrom) {
			winFrom = sess.CreatedAt
		}
		winTo := qTo
		if endBound.Before(winTo) {
			winTo = endBound
		}
		if !winTo.Before(winFrom) {
			windows, err := s.spans.FindOfflineWindows(ctx, winFrom, winTo)
			if err != nil {
				return nil, err
			}
			for _, w := range windows {
				end := w.EndedAt
				spans = append(spans, *newSpan(
					sess.OperationID, sess.SessionID,
					models.SpanLaneStanding, models.SpanKindCoreOffline,
					w.StartedAt, &end, nil, models.MinionSessionSpanMeta{},
				))
			}
		}
	}

	slices.SortStableFunc(spans, func(a, b models.MinionSessionSpan) int {
		if a.StartedAt.Before(b.StartedAt) {
			return -1
		}
		if a.StartedAt.After(b.StartedAt) {
			return 1
		}
		if a.Point != b.Point {
			if a.Point {
				return -1
			}
			return 1
		}
		return 0
	})

	return &TimelineResult{
		SessionID:        sess.SessionID,
		SessionCreatedAt: sess.CreatedAt,
		SessionClosedAt:  sess.ClosedAt,
		ServerNow:        now,
		Spans:            spans,
	}, nil
}

// projectLiveOverdue projects an in-flight late/lost transition in memory if
// the session is already past LateAt/LostAt and the 30s background sweep has
// not yet materialized it.
func projectLiveOverdue(sess *models.MinionSession, spans []models.MinionSessionSpan, now time.Time) []models.MinionSessionSpan {
	if sess.ClosedAt != nil || !models.LateBySchedule(sess.ConnKind) || sess.LateAt == nil || now.Before(*sess.LateAt) {
		return spans
	}
	lateAt := *sess.LateAt
	lostDue := sess.LostAt != nil && !now.Before(*sess.LostAt)

	var hasOpenLost, hasOpenLate bool
	for i := range spans {
		sp := &spans[i]
		if sp.Lane != models.SpanLaneStanding || sp.Point || sp.EndedAt != nil {
			continue
		}
		switch sp.Kind {
		case models.SpanKindLost:
			hasOpenLost = true
		case models.SpanKindLate:
			hasOpenLate = true
			if lostDue && !(*sess.LostAt).Before(sp.StartedAt) {
				lostAt := *sess.LostAt
				sp.EndedAt = &lostAt
			}
		case models.SpanKindLive, models.SpanKindIdle:
			if !lateAt.Before(sp.StartedAt) {
				end := lateAt
				sp.EndedAt = &end
			}
		}
	}

	if lostDue && !hasOpenLost {
		lostAt := *sess.LostAt
		if !hasOpenLate && lostAt.After(lateAt) {
			spans = append(spans, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, &lostAt, nil, models.MinionSessionSpanMeta{}))
		}
		spans = append(spans, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLost, lostAt, nil, nil, models.MinionSessionSpanMeta{}))
		return spans
	}
	if !lostDue && !hasOpenLate && !hasOpenLost {
		spans = append(spans, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, nil, nil, models.MinionSessionSpanMeta{}))
	}
	return spans
}

// synthesizePreFeatureTimeline builds best-effort history for sessions created
// before timeline spans were recorded, from fields already stored on
// MinionSession and MinionTask.
func (s *Service) synthesizePreFeatureTimeline(ctx context.Context, sess *models.MinionSession, from, to, endBound time.Time) []models.MinionSessionSpan {
	var all []models.MinionSessionSpan
	buildID := sess.BuildID
	all = append(all, *newPointMarker(sess.OperationID, sess.SessionID, models.SpanKindHello, sess.CreatedAt, models.MinionSessionSpanMeta{
		PID:     sess.Hello.PID,
		Host:    sess.Hello.Host,
		BuildID: &buildID,
	}))

	for _, r := range sess.Restarts {
		rb := r.BuildID
		all = append(all, *newPointMarker(sess.OperationID, sess.SessionID, models.SpanKindRestart, r.At, models.MinionSessionSpanMeta{
			PID:     r.PID,
			Host:    r.Host,
			BuildID: &rb,
		}))
	}

	// Standing span from creation to endBound (with current late/lost if open).
	standingKind := initialStandingKind(sess.ConnKind)
	if sess.Connected {
		standingKind = models.SpanKindConnected
	}
	var standingEnd *time.Time
	if sess.ClosedAt != nil {
		standingEnd = sess.ClosedAt
	}
	all = append(all, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, standingKind, sess.CreatedAt, standingEnd, nil, models.MinionSessionSpanMeta{}))
	if !s.inRecoveryGrace(sess, endBound) {
		all = projectLiveOverdue(sess, all, endBound)
	}

	if sess.ClosedAt != nil {
		all = append(all, *newPointMarker(sess.OperationID, sess.SessionID, models.SpanKindClosed, *sess.ClosedAt, models.MinionSessionSpanMeta{
			Reason: sess.CloseReason,
		}))
	}

	// Connection spans from ConnChanges (newest first in session.ConnChanges).
	if len(sess.ConnChanges) > 0 {
		changes := slices.Clone(sess.ConnChanges)
		slices.SortFunc(changes, func(a, b models.MinionSessionConnChange) int {
			return a.At.Compare(b.At)
		})
		if changes[0].From > 0 && changes[0].At.After(sess.CreatedAt) {
			end := changes[0].At
			all = append(all, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindConn, sess.CreatedAt, &end, nil, models.MinionSessionSpanMeta{
				ConnPlace: changes[0].From,
			}))
		}
		for i, ch := range changes {
			var end *time.Time
			if i+1 < len(changes) {
				t := changes[i+1].At
				end = &t
			} else if sess.ClosedAt != nil {
				end = sess.ClosedAt
			}
			all = append(all, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindConn, ch.At, end, nil, models.MinionSessionSpanMeta{
				ConnPlace: ch.To,
				FromPlace: ch.From,
				Reason:    ch.Reason,
			}))
		}
	} else if sess.Conn > 0 {
		var end *time.Time
		if sess.ClosedAt != nil {
			end = sess.ClosedAt
		}
		all = append(all, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindConn, sess.CreatedAt, end, nil, models.MinionSessionSpanMeta{
			ConnPlace: sess.Conn,
			ConnKind:  sess.ConnKind,
		}))
	}

	if len(sess.Via) > 0 {
		viaStart := sess.CreatedAt
		if sess.ViaSince != nil {
			viaStart = *sess.ViaSince
		}
		var end *time.Time
		if sess.ClosedAt != nil {
			end = sess.ClosedAt
		}
		all = append(all, *newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindVia, viaStart, end, nil, models.MinionSessionSpanMeta{
			Via: slices.Clone(sess.Via),
		}))
	}

	// Historical tunnel and delegation tasks.
	if s.tasks != nil {
		if tasks, err := s.tasks.ListBySession(ctx, sess.SessionID, repository.MinionTaskFilter{}, nil, 500); err == nil {
			for i := range tasks {
				t := &tasks[i]
				if sp, ok := synthesizeTaskSpan(t); ok {
					all = append(all, sp)
				}
			}
		}
	}

	// Filter to [from, to].
	out := make([]models.MinionSessionSpan, 0, len(all))
	for _, sp := range all {
		if sp.StartedAt.After(to) {
			continue
		}
		if sp.Point {
			if !sp.StartedAt.Before(from) {
				out = append(out, sp)
			}
			continue
		}
		if sp.EndedAt != nil && sp.EndedAt.Before(from) {
			continue
		}
		out = append(out, sp)
	}
	return out
}

func synthesizeTaskSpan(t *models.MinionTask) (models.MinionSessionSpan, bool) {
	start := t.QueuedAt
	if t.StartedAt != nil {
		start = *t.StartedAt
	} else if t.AckedAt != nil {
		start = *t.AckedAt
	}
	end := t.DoneAt
	tid := t.TaskID

	switch t.Action {
	case protocol.ActionTunnel:
		front, _ := t.Args["front"].(string)
		kind := TunnelKindForFront(front)
		if front == protocol.FrontVPN {
			kind = models.SpanKindVPN
		}
		meta := models.MinionSessionSpanMeta{Command: t.Command}
		if t.Tunnel != nil {
			meta.Streams = t.Tunnel.Streams
			meta.Up = t.Tunnel.Up
			meta.Down = t.Tunnel.Down
		}
		return *newSpan(t.OperationID, t.SessionID, models.SpanLaneTunnel, kind, start, end, &tid, meta), true
	case protocol.ActionReverseTunnel:
		meta := models.MinionSessionSpanMeta{Command: t.Command}
		if t.Tunnel != nil {
			meta.Streams = t.Tunnel.Streams
			meta.Up = t.Tunnel.Up
			meta.Down = t.Tunnel.Down
		}
		return *newSpan(t.OperationID, t.SessionID, models.SpanLaneTunnel, models.SpanKindReverseForward, start, end, &tid, meta), true
	case protocol.ActionDelegate:
		return *newSpan(t.OperationID, t.SessionID, models.SpanLaneDelegation, models.SpanKindDelegate, start, end, &tid, models.MinionSessionSpanMeta{Command: t.Command}), true
	case protocol.ActionReverseDelegate:
		return *newSpan(t.OperationID, t.SessionID, models.SpanLaneDelegation, models.SpanKindReverseDelegate, start, end, &tid, models.MinionSessionSpanMeta{Command: t.Command}), true
	default:
		return models.MinionSessionSpan{}, false
	}
}

// LongRunningTaskThreshold is the minimum execution duration for a general
// task (other than streaming/monitoring tasks, which are always shown) to
// appear on the Activity lane.
const LongRunningTaskThreshold = time.Minute

func (s *Service) activitySpansFromTasks(ctx context.Context, sess *models.MinionSession, from, to, endBound time.Time) []models.MinionSessionSpan {
	if s.tasks == nil {
		return nil
	}
	tasks, err := s.tasks.ListBySession(ctx, sess.SessionID, repository.MinionTaskFilter{}, nil, 500)
	if err != nil {
		return nil
	}
	var out []models.MinionSessionSpan
	for i := range tasks {
		sp, ok := activitySpanOf(&tasks[i], endBound)
		if !ok {
			continue
		}
		if sp.StartedAt.After(to) {
			continue
		}
		if sp.EndedAt != nil && sp.EndedAt.Before(from) {
			continue
		}
		out = append(out, sp)
	}
	return out
}

func activitySpanOf(t *models.MinionTask, endBound time.Time) (models.MinionSessionSpan, bool) {
	// Tunnels and delegations already have dedicated lanes; subtasks are covered
	// by their parent composite task.
	if t.ParentID != nil {
		return models.MinionSessionSpan{}, false
	}
	switch t.Action {
	case protocol.ActionTunnel, protocol.ActionReverseTunnel, protocol.ActionDelegate, protocol.ActionReverseDelegate:
		return models.MinionSessionSpan{}, false
	}
	// Only include tasks that actually started executing.
	if t.StartedAt == nil && t.AckedAt == nil && t.State != models.MinionTaskRunning && t.DoneAt == nil {
		return models.MinionSessionSpan{}, false
	}
	start := t.QueuedAt
	if t.StartedAt != nil {
		start = *t.StartedAt
	} else if t.AckedAt != nil {
		start = *t.AckedAt
	}
	end := t.DoneAt
	effectiveEnd := endBound
	if end != nil {
		effectiveEnd = *end
	}
	dur := effectiveEnd.Sub(start)

	var kind string
	var alwaysInclude bool
	switch {
	case t.Result == protocol.ResultEventSequence:
		kind = models.SpanKindEventSequence
		alwaysInclude = true
	case t.Result == protocol.ResultMediaStream:
		kind = models.SpanKindMediaStream
		alwaysInclude = true
	case t.Action == protocol.ActionStreamFile:
		kind = models.SpanKindFileStream
		alwaysInclude = true
	case t.Action == protocol.ActionDownloadFile || t.Action == protocol.ActionUploadFile:
		kind = models.SpanKindFileTransfer
	case t.Action == protocol.ActionWalkDir || t.Action == protocol.ActionWalkReg || t.Action == protocol.ActionSearchReg:
		kind = models.SpanKindWalk
	default:
		kind = models.SpanKindTask
	}
	if !alwaysInclude && dur < LongRunningTaskThreshold {
		return models.MinionSessionSpan{}, false
	}

	target := ""
	switch {
	case t.Events != nil && t.Events.Title != "":
		target = t.Events.Title
	case t.Stream != nil && t.Stream.Name != "":
		target = t.Stream.Name
	default:
		if p, ok := t.Args["path"].(string); ok {
			target = p
		}
	}
	reason := t.CancelReason
	if reason == "" {
		reason = t.Err
	}
	tid := t.TaskID
	return models.MinionSessionSpan{
		SpanID:      t.TaskID,
		OperationID: t.OperationID,
		SessionID:   t.SessionID,
		Lane:        models.SpanLaneActivity,
		Kind:        kind,
		StartedAt:   start,
		EndedAt:     end,
		TaskID:      &tid,
		Meta: models.MinionSessionSpanMeta{
			Command: t.Command,
			Target:  target,
			Reason:  reason,
		},
	}, true
}
