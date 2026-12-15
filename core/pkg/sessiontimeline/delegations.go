package sessiontimeline

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// OnDelegateStarted records an active delegation span for a delegate or
// reverse_delegate task, idempotently across core restarts.
func (s *Service) OnDelegateStarted(
	ctx context.Context,
	operationID, sessionID, taskID uuid.UUID,
	kind, command string,
	serves []string,
	at time.Time,
) {
	if s == nil || s.spans == nil {
		return
	}
	if existing, err := s.spans.FindOpenByTaskID(ctx, taskID); err == nil && existing != nil {
		return
	}
	if kind != models.SpanKindReverseDelegate {
		kind = models.SpanKindDelegate
	}
	tid := taskID
	if err := s.spans.Insert(ctx, newSpan(
		operationID, sessionID,
		models.SpanLaneDelegation, kind,
		at, nil, &tid,
		models.MinionSessionSpanMeta{
			Command: command,
			Serves:  append([]string(nil), serves...),
		},
	)); err != nil {
		s.logger.Warn("sessiontimeline: record delegate started", zap.String("task_id", taskID.String()), zap.Error(err))
	}
}

// OnDelegateTraffic records a downstream session routed through a delegation
// task span.
func (s *Service) OnDelegateTraffic(ctx context.Context, taskID, downstreamSessionID uuid.UUID, downstreamNumber int64) {
	if s == nil || s.spans == nil || downstreamSessionID == uuid.Nil {
		return
	}
	if err := s.spans.AddDownstreamPeer(ctx, taskID, models.MinionSessionSpanPeer{
		SessionID: downstreamSessionID,
		Number:    downstreamNumber,
	}); err != nil {
		s.logger.Warn("sessiontimeline: add delegate downstream peer", zap.String("task_id", taskID.String()), zap.Error(err))
	}
}

// OnDelegateStopped closes a delegation task span and any downstream Via route
// spans routed through that delegate task.
func (s *Service) OnDelegateStopped(ctx context.Context, taskID uuid.UUID, reason string, at time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	if err := s.spans.CloseByTaskID(ctx, taskID, at, repository.SpanTaskCloseMeta{
		Reason: reason,
	}); err != nil {
		s.logger.Warn("sessiontimeline: close delegate span", zap.String("task_id", taskID.String()), zap.Error(err))
	}
	if err := s.spans.CloseViaByDelegateTaskID(ctx, taskID, at); err != nil {
		s.logger.Warn("sessiontimeline: close downstream via spans", zap.String("task_id", taskID.String()), zap.Error(err))
	}
}
