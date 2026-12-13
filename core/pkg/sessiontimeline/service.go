package sessiontimeline

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

const (
	// sweepInterval is how often the background sweep updates core's
	// heartbeat and materializes late/lost standing transitions.
	sweepInterval = 30 * time.Second
	// heartbeatGapThreshold is the minimum downtime between heartbeats that
	// records a core_offline window on startup.
	heartbeatGapThreshold = time.Minute
)

// Service records and queries per-session historical timeline spans.
type Service struct {
	spans    repository.IMinionSessionSpanRepository
	sessions repository.IMinionSessionRepository
	tasks    repository.IMinionTaskRepository
	logger   *zap.Logger
	now      func() time.Time

	mu                 sync.Mutex
	recoveryGraceUntil *time.Time
	cancel             context.CancelFunc
	done               sync.WaitGroup
}

// New creates a session timeline service.
func New(
	spans repository.IMinionSessionSpanRepository,
	sessions repository.IMinionSessionRepository,
	tasks repository.IMinionTaskRepository,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		spans:    spans,
		sessions: sessions,
		tasks:    tasks,
		logger:   logger,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// WithNow overrides the clock for deterministic testing.
func (s *Service) WithNow(now func() time.Time) *Service {
	if now != nil {
		s.now = now
	}
	return s
}

// Start runs the initial core-offline heartbeat check and starts the periodic
// standing sweep goroutine.
func (s *Service) Start(ctx context.Context) {
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.mu.Unlock()

	s.initHeartbeat(runCtx)

	s.done.Add(1)
	go func() {
		defer s.done.Done()
		ticker := time.NewTicker(sweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				s.sweep(runCtx)
			}
		}
	}()
}

// Stop halts the background sweep and waits for it to exit.
func (s *Service) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.done.Wait()
}

func (s *Service) initHeartbeat(ctx context.Context) {
	if s.spans == nil {
		return
	}
	now := s.now()
	win, err := s.spans.TouchHeartbeat(ctx, now, heartbeatGapThreshold)
	if err != nil {
		s.logger.Warn("sessiontimeline: touch initial heartbeat", zap.Error(err))
		return
	}
	if win != nil {
		s.mu.Lock()
		ended := win.EndedAt
		s.recoveryGraceUntil = &ended
		s.mu.Unlock()
		// Persistent sockets do not survive a core restart; close any that were
		// left open at the last heartbeat so they do not look continuously
		// connected across the outage.
		if err := s.spans.CloseAllOpenConnected(ctx, win.StartedAt); err != nil {
			s.logger.Warn("sessiontimeline: close stale connected spans", zap.Error(err))
		}
		s.logger.Info("sessiontimeline: recorded core offline window",
			zap.Time("started_at", win.StartedAt), zap.Time("ended_at", win.EndedAt))
	}
}

func (s *Service) sweep(ctx context.Context) {
	if s.spans == nil {
		return
	}
	now := s.now()
	if _, err := s.spans.TouchHeartbeat(ctx, now, heartbeatGapThreshold); err != nil {
		s.logger.Warn("sessiontimeline: touch heartbeat", zap.Error(err))
	}
	if s.sessions == nil {
		return
	}
	overdue, err := s.sessions.FindOverdueScheduled(ctx, now)
	if err != nil {
		s.logger.Warn("sessiontimeline: find overdue sessions", zap.Error(err))
		return
	}
	if len(overdue) == 0 {
		return
	}
	ids := make([]uuid.UUID, len(overdue))
	for i := range overdue {
		ids[i] = overdue[i].SessionID
	}
	openBySession, err := s.spans.FindOpenStandingBySessions(ctx, ids)
	if err != nil {
		s.logger.Warn("sessiontimeline: load open standing spans", zap.Error(err))
		return
	}

	for i := range overdue {
		sess := &overdue[i]
		if sess.LateAt == nil || s.inRecoveryGrace(sess, now) {
			continue
		}
		s.reconcileOverdueSession(ctx, sess, openBySession[sess.SessionID], now)
	}
}

func (s *Service) inRecoveryGrace(sess *models.MinionSession, now time.Time) bool {
	s.mu.Lock()
	graceAnchor := s.recoveryGraceUntil
	s.mu.Unlock()
	if graceAnchor == nil || sess.Sleep == nil || sess.LateAt == nil {
		return false
	}
	// Give sessions one full stretched check-in interval + grace after
	// core came back online before flagging them as late/lost.
	graceUntil := sess.Sleep.LateAtFrom(*graceAnchor)
	return now.Before(graceUntil) && !sess.LateAt.After(*graceAnchor)
}

func (s *Service) reconcileOverdueSession(ctx context.Context, sess *models.MinionSession, open []models.MinionSessionSpan, now time.Time) {
	if sess.LateAt == nil || now.Before(*sess.LateAt) {
		return
	}
	lateAt := *sess.LateAt
	lostDue := sess.LostAt != nil && !now.Before(*sess.LostAt)

	var hasLate, hasLost bool
	for _, sp := range open {
		switch sp.Kind {
		case models.SpanKindLate:
			hasLate = true
		case models.SpanKindLost:
			hasLost = true
		}
	}

	if lostDue {
		if hasLost {
			return
		}
		lostAt := *sess.LostAt
		if hasLate {
			if _, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneStanding, []string{models.SpanKindLate}, lostAt); err != nil {
				s.logger.Warn("sessiontimeline: close late span", zap.Error(err))
			}
		} else {
			if _, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneStanding, primaryStandingKinds, lateAt); err != nil {
				s.logger.Warn("sessiontimeline: close live span", zap.Error(err))
			}
			if !lostAt.Before(lateAt) && lostAt.After(lateAt) {
				if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, &lostAt, nil, models.MinionSessionSpanMeta{})); err != nil {
					s.logger.Warn("sessiontimeline: insert late span", zap.Error(err))
				}
			}
		}
		if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLost, lostAt, nil, nil, models.MinionSessionSpanMeta{})); err != nil {
			s.logger.Warn("sessiontimeline: insert lost span", zap.Error(err))
		}
		return
	}

	if hasLate || hasLost {
		return
	}
	if _, err := s.spans.CloseOpen(ctx, sess.SessionID, models.SpanLaneStanding, primaryStandingKinds, lateAt); err != nil {
		s.logger.Warn("sessiontimeline: close live span for late", zap.Error(err))
	}
	if err := s.spans.Insert(ctx, newSpan(sess.OperationID, sess.SessionID, models.SpanLaneStanding, models.SpanKindLate, lateAt, nil, nil, models.MinionSessionSpanMeta{})); err != nil {
		s.logger.Warn("sessiontimeline: insert late span", zap.Error(err))
	}
}

func newSpan(
	operationID, sessionID uuid.UUID,
	lane, kind string,
	startedAt time.Time,
	endedAt *time.Time,
	taskID *uuid.UUID,
	meta models.MinionSessionSpanMeta,
) *models.MinionSessionSpan {
	return &models.MinionSessionSpan{
		SpanID:      uuid.New(),
		OperationID: operationID,
		SessionID:   sessionID,
		Lane:        lane,
		Kind:        kind,
		StartedAt:   startedAt,
		EndedAt:     endedAt,
		TaskID:      taskID,
		Meta:        meta,
	}
}

func newPointMarker(
	operationID, sessionID uuid.UUID,
	kind string,
	at time.Time,
	meta models.MinionSessionSpanMeta,
) *models.MinionSessionSpan {
	return &models.MinionSessionSpan{
		SpanID:      uuid.New(),
		OperationID: operationID,
		SessionID:   sessionID,
		Lane:        models.SpanLaneStanding,
		Kind:        kind,
		Point:       true,
		StartedAt:   at,
		Meta:        meta,
	}
}
