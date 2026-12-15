package sessiontimeline

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

type memSpanRepo struct {
	mu      sync.Mutex
	spans   []models.MinionSessionSpan
	windows []models.CoreRuntimeWindow
	lastHB  time.Time
}

func (m *memSpanRepo) Insert(_ context.Context, spans ...*models.MinionSessionSpan) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range spans {
		m.spans = append(m.spans, *s)
	}
	return nil
}

func (m *memSpanRepo) FindOverlapping(_ context.Context, sessionID uuid.UUID, from, to time.Time) ([]models.MinionSessionSpan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionSessionSpan
	for _, s := range m.spans {
		if s.SessionID != sessionID || s.StartedAt.After(to) {
			continue
		}
		if s.Point {
			if !s.StartedAt.Before(from) {
				out = append(out, s)
			}
			continue
		}
		if s.EndedAt == nil || !s.EndedAt.Before(from) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memSpanRepo) FindOpenBySession(_ context.Context, sessionID uuid.UUID, lane string) ([]models.MinionSessionSpan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.MinionSessionSpan
	for _, s := range m.spans {
		if s.SessionID == sessionID && !s.Point && s.EndedAt == nil && (lane == "" || s.Lane == lane) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memSpanRepo) FindOpenByTaskID(_ context.Context, taskID uuid.UUID) (*models.MinionSessionSpan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.spans {
		if s.TaskID != nil && *s.TaskID == taskID && !s.Point && s.EndedAt == nil {
			cp := s
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memSpanRepo) FindOpenStandingBySessions(_ context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID][]models.MinionSessionSpan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[uuid.UUID]bool{}
	for _, id := range sessionIDs {
		want[id] = true
	}
	out := map[uuid.UUID][]models.MinionSessionSpan{}
	for _, s := range m.spans {
		if want[s.SessionID] && s.Lane == models.SpanLaneStanding && !s.Point && s.EndedAt == nil {
			out[s.SessionID] = append(out[s.SessionID], s)
		}
	}
	return out, nil
}

func (m *memSpanRepo) HasAnyForSession(_ context.Context, sessionID uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.spans {
		if s.SessionID == sessionID {
			return true, nil
		}
	}
	return false, nil
}

func (m *memSpanRepo) CloseOpen(_ context.Context, sessionID uuid.UUID, lane string, kinds []string, endedAt time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kindSet := map[string]bool{}
	for _, k := range kinds {
		kindSet[k] = true
	}
	var n int64
	for i := range m.spans {
		s := &m.spans[i]
		if s.SessionID == sessionID && !s.Point && s.EndedAt == nil &&
			(lane == "" || s.Lane == lane) &&
			(len(kindSet) == 0 || kindSet[s.Kind]) {
			t := endedAt
			s.EndedAt = &t
			n++
		}
	}
	return n, nil
}

func (m *memSpanRepo) CloseByTaskID(_ context.Context, taskID uuid.UUID, endedAt time.Time, meta repository.SpanTaskCloseMeta) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.TaskID != nil && *s.TaskID == taskID && !s.Point && s.EndedAt == nil {
			t := endedAt
			s.EndedAt = &t
			if meta.Reason != "" {
				s.Meta.Reason = meta.Reason
			}
			if meta.Streams != nil {
				s.Meta.Streams = *meta.Streams
			}
			if meta.Up != nil {
				s.Meta.Up = *meta.Up
			}
			if meta.Down != nil {
				s.Meta.Down = *meta.Down
			}
		}
	}
	return nil
}

func (m *memSpanRepo) CloseViaByDelegateTaskID(_ context.Context, taskID uuid.UUID, endedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.Lane == models.SpanLaneRoute && s.Kind == models.SpanKindVia && !s.Point && s.EndedAt == nil {
			for _, hop := range s.Meta.Via {
				if hop.TaskID == taskID {
					t := endedAt
					s.EndedAt = &t
					break
				}
			}
		}
	}
	return nil
}

func (m *memSpanRepo) AddDownstreamPeer(_ context.Context, taskID uuid.UUID, peer models.MinionSessionSpanPeer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.TaskID != nil && *s.TaskID == taskID && s.Lane == models.SpanLaneDelegation && !s.Point && s.EndedAt == nil {
			for _, existing := range s.Meta.Downstream {
				if existing.SessionID == peer.SessionID {
					return nil
				}
			}
			s.Meta.Downstream = append(s.Meta.Downstream, peer)
		}
	}
	return nil
}

func (m *memSpanRepo) UpdateBoundByTaskID(_ context.Context, taskID uuid.UUID, bound string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.TaskID != nil && *s.TaskID == taskID && s.Lane == models.SpanLaneTunnel && !s.Point && s.EndedAt == nil {
			s.Meta.Bound = bound
		}
	}
	return nil
}

func (m *memSpanRepo) CloseAllBySession(_ context.Context, sessionID uuid.UUID, endedAt time.Time) error {
	_, err := m.CloseOpen(context.Background(), sessionID, "", nil, endedAt)
	return err
}

func (m *memSpanRepo) CloseAllByOperationID(_ context.Context, operationID uuid.UUID, endedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.OperationID == operationID && !s.Point && s.EndedAt == nil {
			t := endedAt
			s.EndedAt = &t
		}
	}
	return nil
}

func (m *memSpanRepo) CloseAllOpenConnected(_ context.Context, endedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.spans {
		s := &m.spans[i]
		if s.Lane == models.SpanLaneStanding && s.Kind == models.SpanKindConnected && !s.Point && s.EndedAt == nil {
			t := endedAt
			s.EndedAt = &t
		}
	}
	return nil
}

func (m *memSpanRepo) TouchHeartbeat(_ context.Context, now time.Time, gapThreshold time.Duration) (*models.CoreRuntimeWindow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.lastHB
	m.lastHB = now
	if !prev.IsZero() && now.Sub(prev) > gapThreshold {
		w := models.CoreRuntimeWindow{WindowID: uuid.New(), StartedAt: prev, EndedAt: now}
		m.windows = append(m.windows, w)
		return &w, nil
	}
	return nil, nil
}

func (m *memSpanRepo) FindOfflineWindows(_ context.Context, from, to time.Time) ([]models.CoreRuntimeWindow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.CoreRuntimeWindow
	for _, w := range m.windows {
		if !w.StartedAt.After(to) && !w.EndedAt.Before(from) {
			out = append(out, w)
		}
	}
	return out, nil
}

func (m *memSpanRepo) DeleteByOperationID(_ context.Context, operationID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.spans[:0]
	for _, s := range m.spans {
		if s.OperationID != operationID {
			kept = append(kept, s)
		}
	}
	m.spans = kept
	return nil
}

type memSessionRepo struct {
	repository.IMinionSessionRepository
	rows []models.MinionSession
}

func (m *memSessionRepo) FindOverdueScheduled(_ context.Context, now time.Time) ([]models.MinionSession, error) {
	var out []models.MinionSession
	for _, s := range m.rows {
		if s.ClosedAt == nil && s.ConnKind != protocol.KindBindPersistent && s.LateAt != nil && !s.LateAt.After(now) {
			out = append(out, s)
		}
	}
	return out, nil
}

func TestSweepAndCheckInReconciliation(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	now := t0
	spans := &memSpanRepo{}
	sessions := &memSessionRepo{}
	svc := New(spans, sessions, nil, zap.NewNop()).WithNow(func() time.Time { return now })

	sleep := &models.MinionSessionSleep{Interval: 60_000} // 1m
	lateAt := sleep.LateAtFrom(t0)                        // t0 + 90s
	lostAt := sleep.LostAtFrom(t0)                        // t0 + 210s
	sess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: uuid.New(),
		BuildID:     uuid.New(),
		Number:      1,
		Conn:        1,
		ConnKind:    protocol.KindReverseCall,
		Sleep:       sleep,
		LateAt:      &lateAt,
		LostAt:      &lostAt,
		CreatedAt:   t0,
	}
	sessions.rows = []models.MinionSession{sess}

	svc.OnSessionOpened(ctx, &sess, "http")

	// Advance past LateAt and sweep.
	now = lateAt.Add(5 * time.Second)
	svc.sweep(ctx)

	// Advance past LostAt and sweep (with intermediate heartbeats so no core_offline gap).
	for step := lateAt.Add(30 * time.Second); !step.After(lostAt.Add(3 * time.Minute)); step = step.Add(30 * time.Second) {
		now = step
		svc.sweep(ctx)
	}

	// Minion checks back in: Lost closes at recovery and Live opens.
	recoverAt := now
	svc.OnCheckIn(ctx, &sess, repository.MinionSessionCheckIn{At: recoverAt})
	nextLate, nextLost := sleep.LateAtFrom(recoverAt), sleep.LostAtFrom(recoverAt)
	sess.LateAt, sess.LostAt = &nextLate, &nextLost

	res, err := svc.Timeline(ctx, &sess, nil, nil)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}

	var kinds []string
	for _, sp := range res.Spans {
		if sp.Lane == models.SpanLaneStanding && !sp.Point {
			kinds = append(kinds, sp.Kind)
		}
	}
	want := []string{models.SpanKindLive, models.SpanKindLate, models.SpanKindLost, models.SpanKindLive}
	if len(kinds) != len(want) {
		t.Fatalf("standing kinds = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("standing[%d] = %s, want %s (all: %v)", i, kinds[i], want[i], kinds)
		}
	}
}

func TestBetweenSweepRecoveryReconcilesExactBoundaries(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	now := t0
	spans := &memSpanRepo{}
	svc := New(spans, nil, nil, zap.NewNop()).WithNow(func() time.Time { return now })

	sleep := &models.MinionSessionSleep{Interval: 60_000}
	lateAt := sleep.LateAtFrom(t0)
	lostAt := sleep.LostAtFrom(t0)
	sess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: uuid.New(),
		BuildID:     uuid.New(),
		Conn:        1,
		ConnKind:    protocol.KindReverseCall,
		Sleep:       sleep,
		LateAt:      &lateAt,
		LostAt:      &lostAt,
		CreatedAt:   t0,
	}
	svc.OnSessionOpened(ctx, &sess, "http")

	// No sweep ran, yet the session checks in 2 hours late.
	now = t0.Add(2 * time.Hour)
	svc.OnCheckIn(ctx, &sess, repository.MinionSessionCheckIn{At: now})
	nextLate, nextLost := sleep.LateAtFrom(now), sleep.LostAtFrom(now)
	sess.LateAt, sess.LostAt = &nextLate, &nextLost

	res, err := svc.Timeline(ctx, &sess, nil, nil)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	var standing []models.MinionSessionSpan
	for _, sp := range res.Spans {
		if sp.Lane == models.SpanLaneStanding && !sp.Point {
			standing = append(standing, sp)
		}
	}
	if len(standing) != 4 {
		t.Fatalf("got %d standing spans, want 4: %+v", len(standing), standing)
	}
	if standing[1].Kind != models.SpanKindLate || !standing[1].StartedAt.Equal(lateAt) || !standing[1].EndedAt.Equal(lostAt) {
		t.Fatalf("unexpected late span: %+v", standing[1])
	}
	if standing[2].Kind != models.SpanKindLost || !standing[2].StartedAt.Equal(lostAt) || !standing[2].EndedAt.Equal(now) {
		t.Fatalf("unexpected lost span: %+v", standing[2])
	}
}

func TestCoreOfflineWindowAndRecoveryGrace(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	now := t0
	spans := &memSpanRepo{lastHB: t0}
	sessions := &memSessionRepo{}
	svc := New(spans, sessions, nil, zap.NewNop()).WithNow(func() time.Time { return now })

	sleep := &models.MinionSessionSleep{Interval: 60_000}
	lateAt := sleep.LateAtFrom(t0)
	lostAt := sleep.LostAtFrom(t0)
	sess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: uuid.New(),
		BuildID:     uuid.New(),
		Conn:        1,
		ConnKind:    protocol.KindReverseCall,
		Sleep:       sleep,
		LateAt:      &lateAt,
		LostAt:      &lostAt,
		CreatedAt:   t0,
	}
	sessions.rows = []models.MinionSession{sess}
	svc.OnSessionOpened(ctx, &sess, "http")

	// Core restarts 2 hours later.
	now = t0.Add(2 * time.Hour)
	svc.initHeartbeat(ctx)
	// Immediate sweep should NOT mark the session late/lost during recovery grace.
	svc.sweep(ctx)

	res, err := svc.Timeline(ctx, &sess, nil, nil)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	var hasCoreOffline, hasLost bool
	for _, sp := range res.Spans {
		if sp.Kind == models.SpanKindCoreOffline {
			hasCoreOffline = true
		}
		if sp.Kind == models.SpanKindLost {
			hasLost = true
		}
	}
	if !hasCoreOffline {
		t.Fatal("expected core_offline span")
	}
	if hasLost {
		t.Fatal("expected recovery grace to suppress false lost span right after core restart")
	}
}

func TestTunnelAndDelegationSpans(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	now := t0
	spans := &memSpanRepo{}
	svc := New(spans, nil, nil, zap.NewNop()).WithNow(func() time.Time { return now })

	opID, sessID, taskID := uuid.New(), uuid.New(), uuid.New()
	sess := models.MinionSession{SessionID: sessID, OperationID: opID, BuildID: uuid.New(), CreatedAt: t0}

	svc.OnTunnelOpened(ctx, &models.OperationalPort{
		TaskID: taskID, OperationID: opID, SessionID: sessID,
		Purpose: models.OperationalPurposeSOCKS, Port: 1080, OpenedAt: t0, OpenedByName: "alice",
	}, "socks")
	svc.OnTunnelClosed(ctx, taskID, models.MinionTaskTunnel{Streams: 4, Up: 1024, Down: 4096}, "operator", t0.Add(5*time.Minute))

	dlgTask := uuid.New()
	childID := uuid.New()
	svc.OnDelegateStarted(ctx, opID, sessID, dlgTask, models.SpanKindDelegate, "delegate", []string{"tcp"}, t0.Add(time.Minute))
	svc.OnDelegateTraffic(ctx, dlgTask, childID, 18)
	svc.OnDelegateTraffic(ctx, dlgTask, childID, 18) // duplicate ignored
	// Record an open downstream Via span routed through dlgTask; stopping the
	// delegate must close it so it does not stretch across subsequent outages.
	if err := spans.Insert(ctx, newSpan(opID, childID, models.SpanLaneRoute, models.SpanKindVia, t0.Add(2*time.Minute), nil, nil, models.MinionSessionSpanMeta{
		Via: []models.MinionSessionVia{{SessionID: sessID, Number: 19, TaskID: dlgTask}},
	})); err != nil {
		t.Fatalf("insert via: %v", err)
	}
	stoppedAt := t0.Add(10 * time.Minute)
	svc.OnDelegateStopped(ctx, dlgTask, "idle", stoppedAt)

	now = t0.Add(15 * time.Minute)
	res, err := svc.Timeline(ctx, &sess, nil, nil)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(res.Spans) != 2 {
		t.Fatalf("got %d spans, want 2: %+v", len(res.Spans), res.Spans)
	}
	if res.Spans[0].Kind != models.SpanKindSOCKS || res.Spans[0].Meta.Port != 1080 || res.Spans[0].Meta.Down != 4096 {
		t.Fatalf("unexpected tunnel span: %+v", res.Spans[0])
	}
	if res.Spans[1].Kind != models.SpanKindDelegate || len(res.Spans[1].Meta.Downstream) != 1 || res.Spans[1].Meta.Downstream[0].Number != 18 {
		t.Fatalf("unexpected delegation span: %+v", res.Spans[1])
	}
	childOpen, err := spans.FindOpenBySession(ctx, childID, models.SpanLaneRoute)
	if err != nil || len(childOpen) != 0 {
		t.Fatalf("expected downstream via span closed, got open=%+v err=%v", childOpen, err)
	}
}

type memTaskRepo struct {
	repository.IMinionTaskRepository
	tasks []models.MinionTask
}

func (m *memTaskRepo) ListBySession(_ context.Context, sessionID uuid.UUID, _ repository.MinionTaskFilter, _ *repository.MinionTaskCursor, _ int64) ([]models.MinionTask, error) {
	var out []models.MinionTask
	for _, t := range m.tasks {
		if t.SessionID == sessionID {
			out = append(out, t)
		}
	}
	return out, nil
}

func TestActivitySpansFromTasks(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	now := t0.Add(30 * time.Minute)
	opID, sessID := uuid.New(), uuid.New()
	sess := models.MinionSession{SessionID: sessID, OperationID: opID, BuildID: uuid.New(), CreatedAt: t0}

	shortStart := t0.Add(time.Minute)
	shortDone := shortStart.Add(5 * time.Second)
	evStart := t0.Add(2 * time.Minute)
	evDone := evStart.Add(20 * time.Second) // short event_sequence still included
	longStart := t0.Add(5 * time.Minute)
	longDone := longStart.Add(3 * time.Minute)
	tunStart := t0.Add(6 * time.Minute)

	tasks := &memTaskRepo{tasks: []models.MinionTask{
		{TaskID: uuid.New(), OperationID: opID, SessionID: sessID, Command: "whoami", QueuedAt: shortStart, StartedAt: &shortStart, DoneAt: &shortDone},
		{TaskID: uuid.New(), OperationID: opID, SessionID: sessID, Command: "keylog", Result: protocol.ResultEventSequence, QueuedAt: evStart, StartedAt: &evStart, DoneAt: &evDone, Events: &models.MinionTaskEvents{Title: "Keystrokes"}},
		{TaskID: uuid.New(), OperationID: opID, SessionID: sessID, Command: "walk_dir", Action: protocol.ActionWalkDir, Args: models.JSONMap{"path": "C:\\Users"}, QueuedAt: longStart, StartedAt: &longStart, DoneAt: &longDone},
		{TaskID: uuid.New(), OperationID: opID, SessionID: sessID, Command: "socks", Action: protocol.ActionTunnel, QueuedAt: tunStart, StartedAt: &tunStart},
	}}
	spans := &memSpanRepo{}
	svc := New(spans, nil, tasks, zap.NewNop()).WithNow(func() time.Time { return now })
	svc.OnSessionOpened(ctx, &sess, "http")

	res, err := svc.Timeline(ctx, &sess, nil, nil)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	var acts []models.MinionSessionSpan
	for _, sp := range res.Spans {
		if sp.Lane == models.SpanLaneActivity {
			acts = append(acts, sp)
		}
	}
	if len(acts) != 2 {
		t.Fatalf("got %d activity spans, want 2: %+v", len(acts), acts)
	}
	if acts[0].Kind != models.SpanKindEventSequence || acts[0].Meta.Target != "Keystrokes" {
		t.Fatalf("unexpected event_sequence span: %+v", acts[0])
	}
	if acts[1].Kind != models.SpanKindWalk || acts[1].Meta.Target != "C:\\Users" {
		t.Fatalf("unexpected walk span: %+v", acts[1])
	}
}
