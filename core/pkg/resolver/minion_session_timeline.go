package resolver

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/sessiontimeline"
)

// WithSessionTimeline attaches the session timeline service to the session
// resolver.
func WithSessionTimeline(r IMinionSessionResolver, tl *sessiontimeline.Service) IMinionSessionResolver {
	if s, ok := r.(*minionSessionResolver); ok {
		s.timeline = tl
	}
	return r
}

func (r *minionSessionResolver) MinionSessionTimeline(ctx context.Context, sessionID string, from, to *string) (*model.MinionSessionTimeline, error) {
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
	var fromAt, toAt *time.Time
	if from != nil && *from != "" {
		parsed, pErr := time.Parse(time.RFC3339Nano, *from)
		if pErr != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid from timestamp")
		}
		fromAt = &parsed
	}
	if to != nil && *to != "" {
		parsed, pErr := time.Parse(time.RFC3339Nano, *to)
		if pErr != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid to timestamp")
		}
		toAt = &parsed
	}
	if r.timeline == nil {
		now := time.Now().UTC()
		return &model.MinionSessionTimeline{
			SessionID:        s.SessionID.String(),
			SessionCreatedAt: s.CreatedAt.UTC().Format(time.RFC3339Nano),
			SessionClosedAt:  timeNanoPtr(s.ClosedAt),
			ServerNow:        now.Format(time.RFC3339Nano),
			Spans:            []*model.MinionSessionSpan{},
		}, nil
	}
	res, err := r.timeline.Timeline(ctx, s, fromAt, toAt)
	if err != nil {
		return nil, err
	}
	spans := make([]*model.MinionSessionSpan, 0, len(res.Spans))
	for i := range res.Spans {
		spans = append(spans, toSpanModel(&res.Spans[i]))
	}
	return &model.MinionSessionTimeline{
		SessionID:        res.SessionID.String(),
		SessionCreatedAt: res.SessionCreatedAt.UTC().Format(time.RFC3339Nano),
		SessionClosedAt:  timeNanoPtr(res.SessionClosedAt),
		ServerNow:        res.ServerNow.UTC().Format(time.RFC3339Nano),
		Spans:            spans,
	}, nil
}

func toSpanModel(sp *models.MinionSessionSpan) *model.MinionSessionSpan {
	lane := model.MinionSessionSpanLaneStanding
	switch sp.Lane {
	case models.SpanLaneRoute:
		lane = model.MinionSessionSpanLaneRoute
	case models.SpanLaneTunnel:
		lane = model.MinionSessionSpanLaneTunnel
	case models.SpanLaneDelegation:
		lane = model.MinionSessionSpanLaneDelegation
	case models.SpanLaneActivity:
		lane = model.MinionSessionSpanLaneActivity
	}
	via := make([]*model.MinionSessionVia, 0, len(sp.Meta.Via))
	for _, v := range sp.Meta.Via {
		via = append(via, &model.MinionSessionVia{
			SessionID: v.SessionID.String(),
			Number:    int(v.Number),
			TaskID:    v.TaskID.String(),
		})
	}
	downstream := make([]*model.MinionSessionSpanPeer, 0, len(sp.Meta.Downstream))
	for _, p := range sp.Meta.Downstream {
		downstream = append(downstream, &model.MinionSessionSpanPeer{
			SessionID: p.SessionID.String(),
			Number:    int(p.Number),
		})
	}
	routes := sp.Meta.Routes
	if routes == nil {
		routes = []string{}
	}
	serves := sp.Meta.Serves
	if serves == nil {
		serves = []string{}
	}
	return &model.MinionSessionSpan{
		ID:           sp.SpanID.String(),
		Lane:         lane,
		Kind:         sp.Kind,
		Point:        sp.Point,
		StartedAt:    sp.StartedAt.UTC().Format(time.RFC3339Nano),
		EndedAt:      timeNanoPtr(sp.EndedAt),
		TaskID:       idPtr(sp.TaskID),
		IntervalMs:   int64PtrIfNonZero(sp.Meta.IntervalMs),
		Jitter:       int64PtrIfNonZero(sp.Meta.Jitter),
		Pid:          uint64PtrIfNonZero(sp.Meta.PID),
		Host:         strPtr(sp.Meta.Host),
		BuildID:      idPtr(sp.Meta.BuildID),
		Reason:       strPtr(sp.Meta.Reason),
		ConnPlace:    intPtrIfNonZero(sp.Meta.ConnPlace),
		FromPlace:    intPtrIfNonZero(sp.Meta.FromPlace),
		Channel:      strPtr(sp.Meta.Channel),
		ConnKind:     strPtr(sp.Meta.ConnKind),
		Via:          via,
		Command:      strPtr(sp.Meta.Command),
		Port:         intPtrIfNonZero(sp.Meta.Port),
		Bind:         strPtr(sp.Meta.Bind),
		Bound:        strPtr(sp.Meta.Bound),
		Target:       strPtr(sp.Meta.Target),
		Routes:       routes,
		UDP:          sp.Meta.UDP,
		TLS:          sp.Meta.TLS,
		OpenedByName: strPtr(sp.Meta.OpenedByName),
		Streams:      uint64PtrIfNonZero(sp.Meta.Streams),
		Up:           int64PtrIfNonZero(sp.Meta.Up),
		Down:         int64PtrIfNonZero(sp.Meta.Down),
		Serves:       serves,
		Downstream:   downstream,
	}
}

func intPtrIfNonZero(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

func int64PtrIfNonZero(v int64) *int {
	if v == 0 {
		return nil
	}
	n := int(v)
	return &n
}

func uint64PtrIfNonZero(v uint64) *int {
	if v == 0 {
		return nil
	}
	n := int(v) //nolint:gosec // bounded counts/PIDs
	return &n
}

func timeNanoPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339Nano)
	return &s
}
