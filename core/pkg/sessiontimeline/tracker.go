package sessiontimeline

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

var primaryStandingKinds = []string{
	models.SpanKindLive,
	models.SpanKindConnected,
	models.SpanKindIdle,
	models.SpanKindLate,
	models.SpanKindLost,
	models.SpanKindUnreachable,
}

func initialStandingKind(connKind string) string {
	if connKind == protocol.KindBindPersistent {
		return models.SpanKindIdle
	}
	return models.SpanKindLive
}

// OnSessionOpened records the initial hello marker, standing span, and initial
// connection / via route spans when a session is created.
func (s *Service) OnSessionOpened(ctx context.Context, sess *models.MinionSession, channel string) {
	if s == nil || s.spans == nil || sess == nil {
		return
	}
	at := sess.CreatedAt
	if at.IsZero() {
		at = s.now()
	}
	buildID := sess.BuildID
	spans := []*models.MinionSessionSpan{
		newPointMarker(sess.OperationID, sess.SessionID, models.SpanKindHello, at, models.MinionSessionSpanMeta{
			PID:     sess.Hello.PID,
			Host:    sess.Hello.Host,
			BuildID: &buildID,
		}),
		newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, initialStandingKind(sess.ConnKind), at, nil, nil, models.MinionSessionSpanMeta{}),
	}
	if sess.Sleep != nil {
		spans = append(spans, newPointMarker(sess.OperationID, sess.SessionID, models.SpanKindSleep, at, models.MinionSessionSpanMeta{
			IntervalMs: sess.Sleep.Interval,
			Jitter:     sess.Sleep.Jitter,
		}))
	}
	if sess.Conn > 0 {
		spans = append(spans, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindConn, at, nil, nil, models.MinionSessionSpanMeta{
			ConnPlace: sess.Conn,
			Channel:   channel,
			ConnKind:  sess.ConnKind,
		}))
	}
	if len(sess.Via) > 0 {
		spans = append(spans, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindVia, at, nil, nil, models.MinionSessionSpanMeta{
			Via: slices.Clone(sess.Via),
		}))
	}
	if err := s.spans.Insert(ctx, spans...); err != nil {
		s.logger.Warn("sessiontimeline: record session opened", zap.String("session_id", sess.SessionID.String()), zap.Error(err))
	}
}

// OnSessionClaimed records a persisted session claim (restart) and resets
// standing/connection state for the new process.
func (s *Service) OnSessionClaimed(ctx context.Context, prev *models.MinionSession, buildID uuid.UUID, hello protocol.HelloItem, sleep *models.MinionSessionSleep, conn models.MinionSessionConn, channel string, at time.Time) {
	if s == nil || s.spans == nil || prev == nil {
		return
	}
	if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneStanding, primaryStandingKinds, at); err != nil {
		s.logger.Warn("sessiontimeline: close standing on claim", zap.Error(err))
	}
	if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneRoute, []string{models.SpanKindConn}, at); err != nil {
		s.logger.Warn("sessiontimeline: close conn on claim", zap.Error(err))
	}
	bid := buildID
	spans := []*models.MinionSessionSpan{
		newPointMarker(prev.OperationID, prev.SessionID, models.SpanKindRestart, at, models.MinionSessionSpanMeta{
			PID:     hello.PID,
			Host:    hello.Host,
			BuildID: &bid,
		}),
		newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, initialStandingKind(conn.Kind), at, nil, nil, models.MinionSessionSpanMeta{}),
	}
	if sleep != nil {
		spans = append(spans, newPointMarker(prev.OperationID, prev.SessionID, models.SpanKindSleep, at, models.MinionSessionSpanMeta{
			IntervalMs: sleep.Interval,
			Jitter:     sleep.Jitter,
		}))
	}
	if conn.Place > 0 {
		spans = append(spans, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneRoute, models.SpanKindConn, at, nil, nil, models.MinionSessionSpanMeta{
			ConnPlace: conn.Place,
			FromPlace: prev.Conn,
			Channel:   channel,
			ConnKind:  conn.Kind,
		}))
	}
	if err := s.spans.Insert(ctx, spans...); err != nil {
		s.logger.Warn("sessiontimeline: record session claimed", zap.String("session_id", prev.SessionID.String()), zap.Error(err))
	}
}

// OnCheckIn reconciles any missed late/lost window before this check-in,
// records sleep schedule updates, and tracks via route changes.
func (s *Service) OnCheckIn(ctx context.Context, prev *models.MinionSession, c repository.MinionSessionCheckIn) {
	if s == nil || s.spans == nil || prev == nil {
		return
	}
	at := c.At
	if at.IsZero() {
		at = s.now()
	}

	// Reconcile any scheduled late/lost transition that happened between sweeps.
	if models.LateBySchedule(prev.ConnKind) && prev.LateAt != nil && !at.Before(*prev.LateAt) {
		s.reconcileRecovery(ctx, prev, at)
	}

	var toInsert []*models.MinionSessionSpan
	if c.Sleep != nil && (prev.Sleep == nil || *c.Sleep != *prev.Sleep) {
		toInsert = append(toInsert, newPointMarker(prev.OperationID, prev.SessionID, models.SpanKindSleep, at, models.MinionSessionSpanMeta{
			IntervalMs: c.Sleep.Interval,
			Jitter:     c.Sleep.Jitter,
		}))
	}
	if c.Path && !models.SameVia(prev.Via, c.Via) {
		if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneRoute, []string{models.SpanKindVia}, at); err != nil {
			s.logger.Warn("sessiontimeline: close via span", zap.Error(err))
		}
		if len(c.Via) > 0 {
			toInsert = append(toInsert, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneRoute, models.SpanKindVia, at, nil, nil, models.MinionSessionSpanMeta{
				Via: slices.Clone(c.Via),
			}))
		}
	}
	if len(toInsert) > 0 {
		if err := s.spans.Insert(ctx, toInsert...); err != nil {
			s.logger.Warn("sessiontimeline: insert check-in spans", zap.Error(err))
		}
	}
}

func (s *Service) reconcileRecovery(ctx context.Context, prev *models.MinionSession, at time.Time) {
	openStanding, err := s.spans.FindOpenBySession(ctx, prev.SessionID, models.SpanLaneStanding)
	if err != nil {
		s.logger.Warn("sessiontimeline: find open standing on checkin", zap.Error(err))
		return
	}
	var openPrimary *models.MinionSessionSpan
	for i := range openStanding {
		if slices.Contains(primaryStandingKinds, openStanding[i].Kind) {
			openPrimary = &openStanding[i]
			break
		}
	}

	lateAt := *prev.LateAt
	var inserts []*models.MinionSessionSpan

	switch {
	case openPrimary == nil || openPrimary.Kind == models.SpanKindLive || openPrimary.Kind == models.SpanKindIdle:
		if openPrimary != nil {
			if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneStanding, primaryStandingKinds, lateAt); err != nil {
				s.logger.Warn("sessiontimeline: close live on recovery", zap.Error(err))
			}
		}
		if prev.LostAt != nil && !at.Before(*prev.LostAt) {
			lostAt := *prev.LostAt
			if lostAt.After(lateAt) {
				inserts = append(inserts, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, &lostAt, nil, models.MinionSessionSpanMeta{}))
			}
			if at.After(lostAt) {
				inserts = append(inserts, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, models.SpanKindLost, lostAt, &at, nil, models.MinionSessionSpanMeta{}))
			}
		} else if at.After(lateAt) {
			inserts = append(inserts, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, &at, nil, models.MinionSessionSpanMeta{}))
		}
	case openPrimary.Kind == models.SpanKindLate:
		if prev.LostAt != nil && !at.Before(*prev.LostAt) {
			lostAt := *prev.LostAt
			if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneStanding, []string{models.SpanKindLate}, lostAt); err != nil {
				s.logger.Warn("sessiontimeline: close late on lost recovery", zap.Error(err))
			}
			if at.After(lostAt) {
				inserts = append(inserts, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, models.SpanKindLost, lostAt, &at, nil, models.MinionSessionSpanMeta{}))
			}
		} else {
			if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneStanding, []string{models.SpanKindLate}, at); err != nil {
				s.logger.Warn("sessiontimeline: close late on recovery", zap.Error(err))
			}
		}
	case openPrimary.Kind == models.SpanKindLost || openPrimary.Kind == models.SpanKindUnreachable:
		if _, err := s.spans.CloseOpen(ctx, prev.SessionID, models.SpanLaneStanding, []string{models.SpanKindLost, models.SpanKindUnreachable}, at); err != nil {
			s.logger.Warn("sessiontimeline: close lost on recovery", zap.Error(err))
		}
	}

	if openPrimary == nil || openPrimary.Kind != models.SpanKindConnected {
		inserts = append(inserts, newSpan(prev.OperationID, prev.SessionID, models.SpanLaneStanding, models.SpanKindLive, at, nil, nil, models.MinionSessionSpanMeta{}))
	}
	if len(inserts) > 0 {
		if err := s.spans.Insert(ctx, inserts...); err != nil {
			s.logger.Warn("sessiontimeline: insert recovery spans", zap.Error(err))
		}
	}
}

// OnConnChanged records a session switching to another connection.
func (s *Service) OnConnChanged(ctx context.Context, sess *models.MinionSession, conn models.MinionSessionConn, channel string, change *models.MinionSessionConnChange, at time.Time) {
	if s == nil || s.spans == nil || sess == nil {
		return
	}
	if _, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneRoute, []string{models.SpanKindConn}, at); err != nil {
		s.logger.Warn("sessiontimeline: close conn span", zap.Error(err))
	}
	if conn.Place <= 0 {
		return
	}
	fromPlace := sess.Conn
	reason := ""
	if change != nil {
		fromPlace = change.From
		reason = change.Reason
	}
	if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneRoute, models.SpanKindConn, at, nil, nil, models.MinionSessionSpanMeta{
		ConnPlace: conn.Place,
		FromPlace: fromPlace,
		Channel:   channel,
		ConnKind:  conn.Kind,
		Reason:    reason,
	})); err != nil {
		s.logger.Warn("sessiontimeline: insert conn span", zap.Error(err))
	}
}

// OnConnectedChanged transitions a session's standing between connected and
// idle/live when a persistent connection opens or closes.
func (s *Service) OnConnectedChanged(ctx context.Context, sess *models.MinionSession, connected bool, at time.Time) {
	if s == nil || s.spans == nil || sess == nil {
		return
	}
	if connected {
		if _, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneStanding, primaryStandingKinds, at); err != nil {
			s.logger.Warn("sessiontimeline: close standing for connected", zap.Error(err))
		}
		if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindConnected, at, nil, nil, models.MinionSessionSpanMeta{})); err != nil {
			s.logger.Warn("sessiontimeline: insert connected span", zap.Error(err))
		}
		return
	}
	n, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneStanding, []string{models.SpanKindConnected}, at)
	if err != nil {
		s.logger.Warn("sessiontimeline: close connected span", zap.Error(err))
		return
	}
	if n == 0 {
		return
	}
	if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, initialStandingKind(sess.ConnKind), at, nil, nil, models.MinionSessionSpanMeta{})); err != nil {
		s.logger.Warn("sessiontimeline: insert post-connected standing", zap.Error(err))
	}
}

// OnBindTargetState records unreachable/idle/connected transitions for a bind
// target linked to a session.
func (s *Service) OnBindTargetState(ctx context.Context, t *models.MinionTarget, at time.Time) {
	if s == nil || s.spans == nil || t == nil || t.SessionID == nil {
		return
	}
	var nextKind, reason string
	switch t.State {
	case models.TargetUnreachable, models.TargetStopped, models.TargetNoChannel, models.TargetNotTheMinion, models.TargetRefused, models.TargetNeedsEditing:
		nextKind = models.SpanKindUnreachable
		reason = t.State
		if t.StateDetail != "" {
			reason += ": " + t.StateDetail
		}
	case models.TargetNotConnected:
		nextKind = models.SpanKindIdle
	case models.TargetConnected:
		nextKind = models.SpanKindLive
		if t.Kind == protocol.KindBindPersistent {
			nextKind = models.SpanKindConnected
		}
	default:
		return
	}

	open, err := s.spans.FindOpenBySession(ctx, *t.SessionID, models.SpanLaneStanding)
	if err != nil {
		s.logger.Warn("sessiontimeline: find open standing for bind target", zap.Error(err))
		return
	}
	for _, sp := range open {
		if sp.Kind == nextKind && sp.Meta.Reason == reason {
			return
		}
	}
	if _, err := s.spans.CloseOpen(ctx, *t.SessionID, models.SpanLaneStanding, primaryStandingKinds, at); err != nil {
		s.logger.Warn("sessiontimeline: close standing for bind target", zap.Error(err))
	}
	if err := s.spans.Insert(ctx, newSpan(t.OperationID, *t.SessionID, models.SpanLaneStanding, nextKind, at, nil, nil, models.MinionSessionSpanMeta{
		Reason: reason,
	})); err != nil {
		s.logger.Warn("sessiontimeline: insert bind target standing", zap.Error(err))
	}
}

// OnCodecDown opens or closes a codec_down standing span.
func (s *Service) OnCodecDown(ctx context.Context, operationID, sessionID uuid.UUID, since *time.Time, now time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	if since == nil {
		if _, err := s.spans.CloseOpen(ctx, sessionID, models.SpanLaneStanding, []string{models.SpanKindCodecDown}, now); err != nil {
			s.logger.Warn("sessiontimeline: close codec_down span", zap.Error(err))
		}
		return
	}
	open, err := s.spans.FindOpenBySession(ctx, sessionID, models.SpanLaneStanding)
	if err == nil {
		for _, sp := range open {
			if sp.Kind == models.SpanKindCodecDown {
				return
			}
		}
	}
	if err := s.spans.Insert(ctx, newSpan(operationID, sessionID, models.SpanLaneStanding, models.SpanKindCodecDown, *since, nil, nil, models.MinionSessionSpanMeta{})); err != nil {
		s.logger.Warn("sessiontimeline: insert codec_down span", zap.Error(err))
	}
}

// OnArchived records an archived or restored point marker.
func (s *Service) OnArchived(ctx context.Context, operationID, sessionID uuid.UUID, archived bool, at time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	kind := models.SpanKindRestored
	if archived {
		kind = models.SpanKindArchived
	}
	if err := s.spans.Insert(ctx, newPointMarker(operationID, sessionID, kind, at, models.MinionSessionSpanMeta{})); err != nil {
		s.logger.Warn("sessiontimeline: record archive marker", zap.Error(err))
	}
}

// OnSessionClosed closes all open spans for a session and inserts a closed marker.
func (s *Service) OnSessionClosed(ctx context.Context, operationID, sessionID uuid.UUID, reason string, at time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	if err := s.spans.CloseAllBySession(ctx, sessionID, at); err != nil {
		s.logger.Warn("sessiontimeline: close all spans for session", zap.Error(err))
	}
	if err := s.spans.Insert(ctx, newPointMarker(operationID, sessionID, models.SpanKindClosed, at, models.MinionSessionSpanMeta{
		Reason: reason,
	})); err != nil {
		s.logger.Warn("sessiontimeline: insert closed marker", zap.Error(err))
	}
}

// OnOperationClosed closes all open spans across an operation.
func (s *Service) OnOperationClosed(ctx context.Context, operationID uuid.UUID, at time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	if err := s.spans.CloseAllByOperationID(ctx, operationID, at); err != nil {
		s.logger.Warn("sessiontimeline: close all spans for operation", zap.Error(err))
	}
}
