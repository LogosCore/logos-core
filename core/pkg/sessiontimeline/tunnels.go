package sessiontimeline

import (
	"context"
	"net"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// TunnelKindForFront maps an operational port purpose or desktop front to its
// timeline span kind.
func TunnelKindForFront(front string) string {
	switch front {
	case models.OperationalPurposeSOCKS:
		return models.SpanKindSOCKS
	case models.OperationalPurposeHTTP:
		return models.SpanKindHTTP
	case models.OperationalPurposeForward:
		return models.SpanKindForward
	case models.OperationalPurposeTerminal:
		return models.SpanKindTerminal
	case models.OperationalPurposeReverse:
		return models.SpanKindReverseForward
	case protocol.FrontRDP:
		return models.SpanKindRDP
	case protocol.FrontVNC:
		return models.SpanKindVNC
	case protocol.FrontSSH:
		return models.SpanKindSSH
	case protocol.FrontTelnet:
		return models.SpanKindTelnet
	default:
		if front != "" {
			return front
		}
		return models.SpanKindForward
	}
}

// OnTunnelOpened records a new operational port tunnel span.
func (s *Service) OnTunnelOpened(ctx context.Context, rec *models.OperationalPort, command string) {
	if s == nil || s.spans == nil || rec == nil {
		return
	}
	taskID := rec.TaskID
	openedBy := rec.OpenedBy
	target := models.OperationalPortTarget(rec)
	if err := s.spans.Insert(ctx, newSpan(
		rec.OperationID, rec.SessionID,
		models.SpanLaneTunnel, TunnelKindForFront(rec.Purpose),
		rec.OpenedAt, nil, &taskID,
		models.MinionSessionSpanMeta{
			Command:      command,
			Port:         rec.Port,
			Target:       target,
			UDP:          rec.UDP,
			TLS:          rec.TLS,
			OpenedBy:     &openedBy,
			OpenedByName: rec.OpenedByName,
		},
	)); err != nil {
		s.logger.Warn("sessiontimeline: record tunnel opened", zap.String("task_id", rec.TaskID.String()), zap.Error(err))
	}
}

// OnReverseOpened records a new reverse port-forward listener span.
func (s *Service) OnReverseOpened(ctx context.Context, rec *models.MinionListener, command string) {
	if s == nil || s.spans == nil || rec == nil {
		return
	}
	taskID := rec.TaskID
	openedBy := rec.OpenedBy
	target := ""
	if rec.Host != "" {
		target = net.JoinHostPort(rec.Host, strconv.Itoa(rec.HostPort))
	}
	if err := s.spans.Insert(ctx, newSpan(
		rec.OperationID, rec.SessionID,
		models.SpanLaneTunnel, models.SpanKindReverseForward,
		rec.OpenedAt, nil, &taskID,
		models.MinionSessionSpanMeta{
			Command:      command,
			Port:         rec.Listen,
			Bind:         rec.Bind,
			Bound:        rec.Bound,
			Target:       target,
			UDP:          rec.UDP,
			OpenedBy:     &openedBy,
			OpenedByName: rec.OpenedByName,
		},
	)); err != nil {
		s.logger.Warn("sessiontimeline: record reverse tunnel opened", zap.String("task_id", rec.TaskID.String()), zap.Error(err))
	}
}

// OnVPNOpened records a new VPN tunnel span.
func (s *Service) OnVPNOpened(ctx context.Context, rec *models.VPNTunnel, command string) {
	if s == nil || s.spans == nil || rec == nil {
		return
	}
	taskID := rec.TaskID
	openedBy := rec.OpenedBy
	if err := s.spans.Insert(ctx, newSpan(
		rec.OperationID, rec.SessionID,
		models.SpanLaneTunnel, models.SpanKindVPN,
		rec.OpenedAt, nil, &taskID,
		models.MinionSessionSpanMeta{
			Command:      command,
			Routes:       append([]string(nil), rec.Routes...),
			UDP:          rec.UDP,
			OpenedBy:     &openedBy,
			OpenedByName: rec.OpenedByName,
		},
	)); err != nil {
		s.logger.Warn("sessiontimeline: record vpn tunnel opened", zap.String("task_id", rec.TaskID.String()), zap.Error(err))
	}
}

// OnReverseBound records the actual bind address reported by a reverse listener.
func (s *Service) OnReverseBound(ctx context.Context, taskID uuid.UUID, bound string) {
	if s == nil || s.spans == nil || bound == "" {
		return
	}
	if err := s.spans.UpdateBoundByTaskID(ctx, taskID, bound); err != nil {
		s.logger.Warn("sessiontimeline: update reverse bound", zap.String("task_id", taskID.String()), zap.Error(err))
	}
}

// OnTunnelClosed closes a tunnel, reverse listener, or VPN span with its final
// stream and byte totals.
func (s *Service) OnTunnelClosed(ctx context.Context, taskID uuid.UUID, totals models.MinionTaskTunnel, reason string, at time.Time) {
	if s == nil || s.spans == nil {
		return
	}
	streams := totals.Streams
	up := totals.Up
	down := totals.Down
	if err := s.spans.CloseByTaskID(ctx, taskID, at, repository.SpanTaskCloseMeta{
		Reason:  reason,
		Streams: &streams,
		Up:      &up,
		Down:    &down,
	}); err != nil {
		s.logger.Warn("sessiontimeline: close tunnel span", zap.String("task_id", taskID.String()), zap.Error(err))
	}
}
