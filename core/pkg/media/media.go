// Package media is what core does with media streams (docs:
// contracts/task-results-and-actions.md, media_stream;
// contracts/minion-messages/media.md): a stream a running task's, opened
// as its first result part says its tracks, its frames (media items)
// passed to whoever watches and recorded as they come, its cap kept, and
// the task stopped once no one has watched it for its stop_idle. Streams
// live in memory: a core that restarts opens one again at its next frame,
// from the task's first part.
package media

import (
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Tasks finds a stream's task and its first part, and stops it
// (repository.IMinionTaskRepository).
type Tasks interface {
	FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error)
	Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	RequestCancelWhy(ctx context.Context, taskID uuid.UUID, at time.Time, why string) (*models.MinionTask, error)
}

// Recordings begins a stream's recording (recordings.Service); nil
// records none.
type Recordings interface {
	Begin(ctx context.Context, b recordings.Beginning) *recordings.Recorder
}

// Stopped hears of a task core asked to stop: its minion is told (a
// nudge), and its watchers (the task changed).
type Stopped interface {
	TaskStopped(t *models.MinionTask)
}

// Config are the service's timings.
type Config struct {
	// IdleEvery is how often streams are looked at for their stop_idle.
	IdleEvery time.Duration
	// ViewerQueue is how many frames a viewer may be behind: past it, its
	// frames wait for each track's next key frame.
	ViewerQueue int
}

// DefaultConfig: streams looked at every 10 seconds, a viewer 256 frames
// behind at most.
func DefaultConfig() Config { return Config{IdleEvery: 10 * time.Second, ViewerQueue: 256} }

// Service holds the streams of the tasks under way.
type Service struct {
	tasks   Tasks
	rec     Recordings
	stopped Stopped
	cfg     Config
	logger  *zap.Logger
	now     func() time.Time

	mu      sync.Mutex
	streams map[uuid.UUID]*stream
	// cutting: one recording cut at a time.
	cutting sync.Mutex
	stop    chan struct{}
	wg      sync.WaitGroup
}

func New(tasks Tasks, rec Recordings, stopped Stopped, cfg Config, logger *zap.Logger) *Service {
	return &Service{tasks: tasks, rec: rec, stopped: stopped, cfg: cfg, logger: logger.Named("media"), now: time.Now,
		streams: map[uuid.UUID]*stream{}, stop: make(chan struct{})}
}

// stream is a task's media stream while it runs.
type stream struct {
	task    models.MinionTask
	head    protocol.MediaStream
	rec     *recordings.Recorder
	cap     int64
	idle    time.Duration
	viewers map[*Viewer]struct{}
	// watched is when it last had a viewer (its start, before any came);
	// stopping: core asked its task to stop.
	watched  time.Time
	stopping bool
	// tokens are the bytes the cap allows now, refilled since filled;
	// skip: a track whose frames core drops until its next key frame.
	tokens float64
	filled time.Time
	skip   map[uint64]bool
	stats  Stats
	// The earliest arrival less a frame's time, of the anchorSpan running
	// (anchor, from anchorFrom) and of the one before (lastAnchor): where
	// the stream's clock started, as core saw it lately. Lately: a clock
	// that jumps (a host that slept: the minion's stream time stops, core's
	// wall clock does not) is not taken for frames late for good.
	anchor, lastAnchor, anchorFrom time.Time
	anchored, lastAnchored         bool
	// window counts the bytes of the second running, for BytesPerSecond.
	window      int64
	windowStart time.Time
	// last is when its last frame came (its start, before any).
	last time.Time
	// partials are the frames whose parts came only in part, the oldest
	// first; partialBytes their sizes'.
	partials     []*partial
	partialBytes int
}

// partial is a frame whose parts are coming: its bytes as they came, by
// offset.
type partial struct {
	track, ts uint64
	key       bool
	buf       []byte
	// got are the bytes in; seen the offsets of the parts in (a part comes
	// once: one again adds nothing).
	got   int
	seen  map[uint64]bool
	first time.Time
}

// partialWait is how long a frame waits for its other parts; partialMax
// how many bytes of a stream's frames in parts wait at most.
const (
	partialWait = 10 * time.Second
	partialMax  = 16 << 20
)

// anchorSpan is how long a stream's clock is looked at for where it
// started (LagMs): over the last one to two of them.
const anchorSpan = 15 * time.Second

// silentFor is how long a stream goes without a frame before core looks
// whether its task ended some other way (its session closed, the task
// lost): its stream ends with it.
const silentFor = 2 * time.Minute

// Stats are what a stream's viewers are told of it.
type Stats struct {
	// Frames and Bytes core took; DroppedByMinion the frames its minion
	// said it dropped; DroppedByCore those core dropped (its cap, a track
	// it does not have, a frame whose parts did not all come).
	Frames          int64 `json:"frames"`
	Bytes           int64 `json:"bytes"`
	DroppedByMinion int64 `json:"droppedByMinion"`
	DroppedByCore   int64 `json:"droppedByCore"`
	// BytesPerSecond is the last whole second's; LagMs how late the newest
	// frame came, past the earliest the stream's clock allows.
	BytesPerSecond int64 `json:"bytesPerSecond"`
	LagMs          int64 `json:"lagMs"`
	// Recording is the number of the recording it records now (0: none),
	// RecordingMs how long its sound is (the stream's time it holds: a
	// host that slept adds none).
	Recording   int64 `json:"recording"`
	RecordingMs int64 `json:"recordingMs"`
}

// Start opens a task's stream as its first part comes: data is the part's
// data, named. A stream open already, or data that does not fit, opens
// none.
func (s *Service) Start(ctx context.Context, t *models.MinionTask, data []byte) {
	head, err := protocol.ReadMediaStream(0, data)
	if err != nil {
		return
	}
	s.open(ctx, t, *head)
}

func (s *Service) open(ctx context.Context, t *models.MinionTask, head protocol.MediaStream) *stream {
	s.mu.Lock()
	if st, ok := s.streams[t.TaskID]; ok {
		s.mu.Unlock()
		return st
	}
	now := s.now()
	st := &stream{task: *t, head: head, viewers: map[*Viewer]struct{}{}, watched: now, skip: map[uint64]bool{}, filled: now,
		windowStart: now, idle: time.Hour, last: now}
	if d, ok := argDuration(t.Args[protocol.ParamStopIdle]); ok {
		st.idle = d
	}
	if c, ok := argInt(t.Args[protocol.ParamCap]); ok && c > 0 {
		st.cap, st.tokens = c, float64(c)
	}
	s.streams[t.TaskID] = st
	s.mu.Unlock()
	if s.rec != nil {
		r := s.rec.Begin(context.WithoutCancel(ctx), recordings.Beginning{TaskID: t.TaskID, Front: models.RecordingFrontMedia,
			Tracks: head.Tracks})
		s.mu.Lock()
		st.rec = r
		s.mu.Unlock()
	}
	s.logger.Info("A media stream opened", zap.String("task_id", t.TaskID.String()), zap.Int("tracks", len(head.Tracks)),
		zap.Duration("stop_idle", st.idle), zap.Int64("cap", st.cap))
	return st
}

// argDuration is a duration arg as a task keeps it: text ("1h"), or
// milliseconds.
func argDuration(v any) (time.Duration, bool) {
	if str, ok := v.(string); ok {
		d, err := time.ParseDuration(str)
		return d, err == nil && d >= 0
	}
	ms, ok := argInt(v)
	return time.Duration(ms) * time.Millisecond, ok && ms >= 0
}

// argInt is an integer arg as a task keeps it (JSON: a float too).
func argInt(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case int32:
		return int64(x), true
	case uint64:
		return int64(min(x, 1<<62)), true
	case float64:
		return int64(x), true
	}
	return 0, false
}

// resume opens the stream of a running task core holds none of (it
// restarted): from its first part. nil for a task of another session,
// not a media stream, ended, or with no first part.
func (s *Service) resume(ctx context.Context, session, taskID uuid.UUID) *stream {
	t, err := s.tasks.FindByTaskID(ctx, taskID)
	if err != nil || (session != uuid.Nil && t.SessionID != session) || t.Result != protocol.ResultMediaStream || t.Finished() ||
		t.DataProblem != "" {
		return nil
	}
	parts, err := s.tasks.Parts(ctx, taskID)
	if err != nil {
		return nil
	}
	for _, p := range parts {
		if p.Seq == 0 && len(p.DataCBOR) > 0 {
			head, err := protocol.ReadMediaStream(0, p.DataCBOR)
			if err != nil {
				return nil
			}
			return s.open(ctx, t, *head)
		}
	}
	return nil
}

// Frame takes a media item of a session's task, as it came at: a frame
// recorded, then passed to the task's viewers; a part kept until its frame
// is whole, which then goes as one; a count alone added to the stream's.
// A frame of a task with no stream, of a track the stream does not have,
// or past its cap is dropped.
func (s *Service) Frame(ctx context.Context, session uuid.UUID, m protocol.MediaItem, at time.Time) {
	taskID, err := uuid.FromBytes(m.Task)
	if err != nil {
		return
	}
	s.mu.Lock()
	st, ok := s.streams[taskID]
	s.mu.Unlock()
	if !ok {
		if st = s.resume(ctx, session, taskID); st == nil {
			s.logger.Debug("A media frame of no stream, dropped", zap.String("task_id", taskID.String()))
			return
		}
	}
	if st.task.SessionID != session {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st.last = at
	st.stats.DroppedByMinion += int64(min(m.Dropped, 1<<40))
	if len(m.Payload) == 0 {
		// A count alone.
		return
	}
	st.expire(at)
	if st.head.Track(m.Track) == nil {
		st.stats.DroppedByCore++
		return
	}
	if !m.Whole() {
		whole, ok := st.assemble(m, at)
		if !ok {
			return
		}
		m = whole
	}
	// The track's frames in parts from before it will not be shown.
	st.dropPartials(func(p *partial) bool { return p.track == m.Track && p.ts < m.TS })
	if !st.allow(m, at) {
		st.stats.DroppedByCore++
		return
	}
	st.stats.Frames++
	st.stats.Bytes += int64(len(m.Payload))
	if sec := at.Sub(st.windowStart); sec >= time.Second {
		st.stats.BytesPerSecond = st.window * int64(time.Second) / int64(sec)
		st.window, st.windowStart = 0, at
	}
	st.window += int64(len(m.Payload))
	ts := time.Duration(min(m.TS, 1<<40)) * time.Millisecond
	start := at.Add(-ts)
	switch {
	case !st.anchored || at.Sub(st.anchorFrom) >= anchorSpan:
		st.lastAnchor, st.lastAnchored = st.anchor, st.anchored
		st.anchor, st.anchorFrom, st.anchored = start, at, true
	case start.Before(st.anchor):
		st.anchor = start
	}
	anchor := st.anchor
	if st.lastAnchored && st.lastAnchor.Before(anchor) {
		anchor = st.lastAnchor
	}
	st.stats.LagMs = at.Sub(anchor.Add(ts)).Milliseconds()
	st.rec.Frame(m.Track, m.TS, m.Key, m.Payload)
	if len(st.viewers) > 0 {
		msg := frameMessage(m)
		for v := range st.viewers {
			v.send(m.Track, m.Key, msg)
		}
	}
}

// assemble puts a part in its frame: the frame, whole, once its last part
// came; false until then. Called with s.mu held.
func (st *stream) assemble(m protocol.MediaItem, at time.Time) (protocol.MediaItem, bool) {
	var p *partial
	for _, q := range st.partials {
		if q.track == m.Track && q.ts == m.TS && uint64(len(q.buf)) == m.Size {
			p = q
			break
		}
	}
	if p == nil {
		// Room for it: the oldest waiting go.
		for len(st.partials) > 0 && st.partialBytes+int(m.Size) > partialMax {
			oldest := st.partials[0]
			st.dropPartials(func(q *partial) bool { return q == oldest })
		}
		p = &partial{track: m.Track, ts: m.TS, key: m.Key, buf: make([]byte, m.Size), seen: map[uint64]bool{}, first: at}
		st.partials = append(st.partials, p)
		st.partialBytes += len(p.buf)
	}
	if p.seen[m.Offset] {
		return protocol.MediaItem{}, false
	}
	p.seen[m.Offset] = true
	p.got += copy(p.buf[m.Offset:], m.Payload)
	if p.got < len(p.buf) {
		return protocol.MediaItem{}, false
	}
	st.partials = slices.DeleteFunc(st.partials, func(q *partial) bool { return q == p })
	st.partialBytes -= len(p.buf)
	return protocol.MediaItem{T: protocol.ItemMedia, Task: m.Task, Track: p.track, TS: p.ts, Key: p.key, Payload: p.buf}, true
}

// dropPartials drops the frames in parts drop says, counting each as
// dropped by core. Called with s.mu held.
func (st *stream) dropPartials(drop func(*partial) bool) {
	st.partials = slices.DeleteFunc(st.partials, func(p *partial) bool {
		if !drop(p) {
			return false
		}
		st.partialBytes -= len(p.buf)
		st.stats.DroppedByCore++
		return true
	})
}

// expire drops the frames whose parts waited partialWait. Called with
// s.mu held.
func (st *stream) expire(at time.Time) {
	st.dropPartials(func(p *partial) bool { return at.Sub(p.first) >= partialWait })
}

// allow keeps the stream's cap: false drops the frame, and its track's
// frames to its next key frame. Called with s.mu held.
func (st *stream) allow(m protocol.MediaItem, at time.Time) bool {
	if st.cap <= 0 {
		return true
	}
	st.tokens = min(st.tokens+at.Sub(st.filled).Seconds()*float64(st.cap), float64(st.cap))
	st.filled = at
	if st.skip[m.Track] && !m.Key {
		return false
	}
	if st.tokens < float64(len(m.Payload)) {
		st.skip[m.Track] = true
		return false
	}
	st.tokens -= float64(len(m.Payload))
	st.skip[m.Track] = false
	return true
}

// frameMessage is a frame as a viewer gets it: a binary message, its
// track (4 bytes), its time (8), a flags byte (1: key), then the payload.
func frameMessage(m protocol.MediaItem) []byte {
	b := make([]byte, 0, 13+len(m.Payload))
	b = binary.BigEndian.AppendUint32(b, uint32(m.Track))
	b = binary.BigEndian.AppendUint64(b, m.TS)
	flags := byte(0)
	if m.Key {
		flags = 1
	}
	b = append(b, flags)
	return append(b, m.Payload...)
}

// End ends a task's stream as the task ended: its viewers told, its
// recording ended.
func (s *Service) End(taskID uuid.UUID, how string) {
	s.mu.Lock()
	st, ok := s.streams[taskID]
	if ok {
		delete(s.streams, taskID)
		for v := range st.viewers {
			v.end(how)
		}
		st.viewers = nil
	}
	s.mu.Unlock()
	if ok {
		end := models.RecordingEndTaskEnded
		go st.rec.End(end)
		s.logger.Info("A media stream ended", zap.String("task_id", taskID.String()), zap.Int64("frames", st.stats.Frames),
			zap.Int64("bytes", st.stats.Bytes), zap.Int64("dropped_by_core", st.stats.DroppedByCore))
	}
}

// ErrNoStream: the task has no stream to watch (not a media stream, not
// running, or its tracks not come yet).
var ErrNoStream = errors.New("the task has no stream to watch")

// ErrNotRecorded: core keeps no recordings (or this stream's could not
// begin), so there is none to cut.
var ErrNotRecorded = errors.New("the stream is not recorded")

// Cut ends what a stream's recording holds so far, a recording of its own
// (encoded as any, docs: media_stream, The recording), and records on in
// the next: its number. One cut at a time.
func (s *Service) Cut(ctx context.Context, taskID uuid.UUID) (int64, error) {
	s.cutting.Lock()
	defer s.cutting.Unlock()
	s.mu.Lock()
	st, ok := s.streams[taskID]
	var tracks []protocol.MediaTrack
	if ok {
		tracks = st.head.Tracks
	}
	s.mu.Unlock()
	if !ok {
		return 0, ErrNoStream
	}
	if s.rec == nil {
		return 0, ErrNotRecorded
	}
	next := s.rec.Begin(context.WithoutCancel(ctx), recordings.Beginning{TaskID: taskID, Front: models.RecordingFrontMedia, Tracks: tracks})
	if next == nil {
		return 0, ErrNotRecorded
	}
	s.mu.Lock()
	if s.streams[taskID] != st {
		// It ended meanwhile: the next holds nothing.
		s.mu.Unlock()
		next.End(models.RecordingEndTaskEnded)
		return 0, ErrNoStream
	}
	cut := st.rec
	st.rec = next
	s.mu.Unlock()
	go cut.End(models.RecordingEndCut)
	s.logger.Info("A media stream's recording cut", zap.String("task_id", taskID.String()), zap.String("cut", cut.ID().String()),
		zap.Int64("next", next.Number()))
	return next.Number(), nil
}

// Viewer is one viewer of a stream: its frames, each track's from its
// next key frame on, and how the stream ended.
type Viewer struct {
	s    *Service
	task uuid.UUID
	// Frames are binary messages (frameMessage); closed as it ends.
	frames chan []byte
	// started: a track whose frames it gets (from a key frame).
	started map[uint64]bool
	ended   chan struct{}
	how     string
	once    sync.Once
}

// Watch adds a viewer to a task's stream: its head (tracks, title), and
// the viewer, which Leave takes away.
func (s *Service) Watch(ctx context.Context, taskID uuid.UUID) (protocol.MediaStream, *Viewer, error) {
	s.mu.Lock()
	st, ok := s.streams[taskID]
	s.mu.Unlock()
	if !ok {
		if st = s.resume(ctx, uuid.Nil, taskID); st == nil {
			return protocol.MediaStream{}, nil, ErrNoStream
		}
	}
	v := &Viewer{s: s, task: taskID, frames: make(chan []byte, s.cfg.ViewerQueue), started: map[uint64]bool{}, ended: make(chan struct{})}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streams[taskID] != st {
		return protocol.MediaStream{}, nil, ErrNoStream
	}
	st.viewers[v] = struct{}{}
	return st.head, v, nil
}

// send queues a frame for the viewer: a track's first from a key frame; a
// viewer too far behind drops it, and waits for each track's next key
// frame. Called with s.mu held.
func (v *Viewer) send(track uint64, key bool, msg []byte) {
	if !v.started[track] {
		if !key {
			return
		}
		v.started[track] = true
	}
	select {
	case v.frames <- msg:
	default:
		clear(v.started)
	}
}

func (v *Viewer) end(how string) {
	v.once.Do(func() {
		v.how = how
		close(v.ended)
	})
}

// Frames are the viewer's frames, as they come.
func (v *Viewer) Frames() <-chan []byte { return v.frames }

// Ended is closed as the stream ends; How then says how.
func (v *Viewer) Ended() <-chan struct{} { return v.ended }
func (v *Viewer) How() string            { return v.how }

// Stats are the stream's now; false once it ended.
func (v *Viewer) Stats() (Stats, bool) {
	v.s.mu.Lock()
	defer v.s.mu.Unlock()
	st, ok := v.s.streams[v.task]
	if !ok {
		return Stats{}, false
	}
	out := st.stats
	if st.rec != nil {
		out.Recording, out.RecordingMs = st.rec.Number(), st.rec.Length()
	}
	return out, true
}

// Leave takes the viewer away: the stream is watched until now.
func (v *Viewer) Leave() {
	v.s.mu.Lock()
	defer v.s.mu.Unlock()
	if st, ok := v.s.streams[v.task]; ok {
		if _, in := st.viewers[v]; in {
			delete(st.viewers, v)
			st.watched = v.s.now()
		}
	}
	v.end("left")
}

// Start runs the idle loop: each stream whose stop_idle passed with no
// viewer has its task stopped.
func (s *Service) Run() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		tick := time.NewTicker(s.cfg.IdleEvery)
		defer tick.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-tick.C:
				s.stopIdle(context.Background())
			}
		}
	}()
}

// Stop ends the idle loop, and every stream's recording (core stopping).
func (s *Service) Stop() {
	select {
	case <-s.stop:
		return
	default:
	}
	close(s.stop)
	s.wg.Wait()
	s.mu.Lock()
	all := s.streams
	s.streams = map[uuid.UUID]*stream{}
	s.mu.Unlock()
	for _, st := range all {
		for v := range st.viewers {
			v.end("core_stopped")
		}
		st.rec.End(models.RecordingEndCoreStopped)
	}
}

// stopIdle stops the tasks of streams no one watched for their stop_idle
// (0: never).
func (s *Service) stopIdle(ctx context.Context) {
	now := s.now()
	var idle, silent []*stream
	s.mu.Lock()
	for _, st := range s.streams {
		if st.idle > 0 && !st.stopping && len(st.viewers) == 0 && now.Sub(st.watched) >= st.idle {
			st.stopping = true
			idle = append(idle, st)
		}
		if now.Sub(st.last) >= silentFor {
			silent = append(silent, st)
		}
	}
	s.mu.Unlock()
	for _, st := range silent {
		if t, err := s.tasks.FindByTaskID(ctx, st.task.TaskID); err == nil && t.Finished() {
			s.End(t.TaskID, t.State)
		}
	}
	for _, st := range idle {
		why := "no one watched it for " + st.idle.String()
		t, err := s.tasks.RequestCancelWhy(ctx, st.task.TaskID, now.UTC(), why)
		if err != nil {
			s.logger.Warn("A media stream unwatched: stop its task", zap.String("task_id", st.task.TaskID.String()), zap.Error(err))
			continue
		}
		s.logger.Info("A media stream unwatched: its task stops", zap.String("task_id", st.task.TaskID.String()), zap.String("why", why))
		if s.stopped != nil {
			s.stopped.TaskStopped(t)
		}
	}
}
