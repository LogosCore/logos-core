package media

import (
	"context"
	"encoding/binary"
	"errors"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/recordings/recordingstest"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

type fakeTasks struct {
	mu        sync.Mutex
	tasks     map[uuid.UUID]*models.MinionTask
	parts     map[uuid.UUID][]models.MinionTaskPart
	cancelled []string
}

func (f *fakeTasks) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.tasks[id]; ok {
		c := *t
		return &c, nil
	}
	return nil, context.Canceled
}

func (f *fakeTasks) Parts(_ context.Context, id uuid.UUID) ([]models.MinionTaskPart, error) {
	return f.parts[id], nil
}

func (f *fakeTasks) RequestCancelWhy(_ context.Context, id uuid.UUID, _ time.Time, why string) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled = append(f.cancelled, why)
	return f.tasks[id], nil
}

type stoppedRec struct{ n int }

func (s *stoppedRec) TaskStopped(*models.MinionTask) { s.n++ }

var tracks = []protocol.MediaTrack{
	{ID: 1, Kind: protocol.MediaVideo, Codec: protocol.CodecMJPEG, Width: 640, Height: 480},
	{ID: 2, Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: 16000, Channels: 1},
}

// rig is a service with a running media task, its clock moved by hand.
type rig struct {
	t       *testing.T
	s       *Service
	tasks   *fakeTasks
	stopped *stoppedRec
	task    *models.MinionTask
	now     time.Time
}

func newRig(t *testing.T, args models.JSONMap) *rig {
	g := &rig{t: t, tasks: &fakeTasks{tasks: map[uuid.UUID]*models.MinionTask{}, parts: map[uuid.UUID][]models.MinionTaskPart{}},
		stopped: &stoppedRec{}, now: time.Unix(1_800_000_000, 0)}
	g.task = &models.MinionTask{TaskID: uuid.New(), SessionID: uuid.New(), OperationID: uuid.New(), Result: protocol.ResultMediaStream,
		State: models.MinionTaskRunning, Args: args}
	g.tasks.tasks[g.task.TaskID] = g.task
	head, err := protocol.ResultData(protocol.MediaStream{Title: "Webcam, mic", Tracks: tracks})
	if err != nil {
		t.Fatal(err)
	}
	g.tasks.parts[g.task.TaskID] = []models.MinionTaskPart{{TaskID: g.task.TaskID, Seq: 0, DataCBOR: head}}
	g.s = New(g.tasks, nil, g.stopped, Config{IdleEvery: time.Hour, ViewerQueue: 4}, zap.NewNop())
	g.s.now = func() time.Time { return g.now }
	return g
}

func (g *rig) start() {
	head, _ := protocol.ResultData(protocol.MediaStream{Title: "Webcam, mic", Tracks: tracks})
	g.s.Start(context.Background(), g.task, head)
}

func (g *rig) frame(track, ts uint64, key bool, n int) {
	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: g.task.TaskID[:], Track: track, TS: ts,
		Key: key, Payload: make([]byte, n)}, g.now)
}

// what a viewer has, each frame "track@ts".
func got(v *Viewer) []string {
	var out []string
	for {
		select {
		case m := <-v.Frames():
			out = append(out, string(rune('0'+binary.BigEndian.Uint32(m)))+"@"+itoa(binary.BigEndian.Uint64(m[4:])))
		default:
			return out
		}
	}
}

func itoa(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func eq(a []string, b ...string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A viewer gets each track from its next key frame; one too far behind
// drops and waits for key frames again; the stream's stats count it all.
func TestViewer(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	g.frame(1, 0, true, 10) // before anyone watches: recorded alone
	head, v, err := g.s.Watch(context.Background(), g.task.TaskID)
	if err != nil || head.Title != "Webcam, mic" || len(head.Tracks) != 2 {
		t.Fatalf("watch: %+v %v", head, err)
	}
	g.frame(1, 100, false, 10) // waits for a key frame
	g.frame(2, 100, true, 10)
	g.frame(1, 200, true, 10)
	g.frame(1, 300, false, 10)
	if f := got(v); !eq(f, "2@100", "1@200", "1@300") {
		t.Fatalf("frames %v", f)
	}
	// Behind: the queue (4) fills, the fifth is dropped, and then each
	// track starts again at its next key frame.
	for ts := uint64(400); ts < 900; ts += 100 {
		g.frame(1, ts, false, 10)
	}
	if f := got(v); !eq(f, "1@400", "1@500", "1@600", "1@700") {
		t.Fatalf("behind: %v", f)
	}
	// Caught up: from the next key frame on.
	g.frame(1, 900, false, 10)
	g.frame(1, 1000, true, 10)
	if f := got(v); !eq(f, "1@1000") {
		t.Fatalf("caught up: %v", f)
	}
	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{Task: g.task.TaskID[:], Track: 9, Payload: []byte{1}}, g.now)
	g.s.Frame(context.Background(), uuid.New(), protocol.MediaItem{Task: g.task.TaskID[:], Track: 1, Key: true, Payload: []byte{1}}, g.now)
	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{Task: g.task.TaskID[:], Track: 2, Key: true, Payload: []byte{1}, Dropped: 3}, g.now)
	st, ok := v.Stats()
	if !ok || st.Frames != 13 || st.DroppedByCore != 1 || st.DroppedByMinion != 3 || st.Bytes != 121 {
		t.Fatalf("stats %+v", st)
	}
	// The task ends: the viewer hears how, after its frames.
	g.s.End(g.task.TaskID, models.MinionTaskCancelled)
	select {
	case <-v.Ended():
	default:
		t.Fatal("not ended")
	}
	if v.How() != models.MinionTaskCancelled {
		t.Fatalf("how %q", v.How())
	}
	if _, _, err := g.s.Watch(context.Background(), g.task.TaskID); err == nil {
		g.tasks.tasks[g.task.TaskID].State = models.MinionTaskCancelled
	}
}

// How late the newest frame is, by the earliest the stream's clock
// allows; bytes a second over the last whole second.
func TestLagAndRate(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	g.frame(1, 1000, true, 100)
	g.now = g.now.Add(500 * time.Millisecond)
	g.frame(1, 1500, true, 100) // on time
	g.now = g.now.Add(1500 * time.Millisecond)
	g.frame(1, 1600, true, 100) // a second and a half late
	st, _ := v.Stats()
	if st.LagMs != 1400 {
		t.Fatalf("lag %d", st.LagMs)
	}
	if st.BytesPerSecond != 100 {
		t.Fatalf("rate %d", st.BytesPerSecond)
	}
}

// A clock that jumps (the host slept: its stream time stopped, core's did
// not): late at first, on time again once anchorSpan or two went by.
func TestLagAfterAClockJump(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	ts := uint64(0)
	for range 40 {
		g.frame(2, ts, true, 10)
		g.now, ts = g.now.Add(time.Second), ts+1000
	}
	g.now = g.now.Add(2 * time.Hour)
	g.frame(2, ts, true, 10)
	if st, _ := v.Stats(); st.LagMs < int64(2*time.Hour/time.Millisecond) {
		t.Fatalf("just after the jump: lag %d", st.LagMs)
	}
	for range 2 * int(anchorSpan/time.Second) {
		g.now, ts = g.now.Add(time.Second), ts+1000
		g.frame(2, ts, true, 10)
	}
	if st, _ := v.Stats(); st.LagMs != 0 {
		t.Fatalf("after %s: lag %d", 2*anchorSpan, st.LagMs)
	}
}

// Past its cap, core drops a track's frames to its next key frame.
func TestCap(t *testing.T) {
	g := newRig(t, models.JSONMap{protocol.ParamCap: float64(1000)})
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	g.frame(1, 0, true, 600)
	g.frame(1, 100, false, 600) // past the second's 1000
	g.frame(1, 200, false, 10)  // waits for a key frame
	g.now = g.now.Add(time.Second)
	g.frame(1, 1000, false, 10) // still: not a key frame
	g.frame(1, 1100, true, 600)
	if f := got(v); !eq(f, "1@0", "1@1100") {
		t.Fatalf("frames %v", f)
	}
	if st, _ := v.Stats(); st.DroppedByCore != 3 {
		t.Fatalf("stats %+v", st)
	}
}

// A stream no one watched for its stop_idle stops its task, once; one
// with a viewer, or stop_idle 0, does not.
func TestStopIdle(t *testing.T) {
	g := newRig(t, models.JSONMap{protocol.ParamStopIdle: "10m"})
	g.start()
	g.now = g.now.Add(9 * time.Minute)
	g.frame(1, 0, true, 1)
	g.s.stopIdle(context.Background())
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	g.now = g.now.Add(30 * time.Minute)
	g.frame(1, 1, true, 1)
	g.s.stopIdle(context.Background())
	if len(g.tasks.cancelled) != 0 {
		t.Fatalf("stopped while watched or early: %v", g.tasks.cancelled)
	}
	v.Leave()
	g.now = g.now.Add(10 * time.Minute)
	g.frame(1, 2, true, 1)
	g.s.stopIdle(context.Background())
	g.s.stopIdle(context.Background())
	if len(g.tasks.cancelled) != 1 || g.tasks.cancelled[0] != "no one watched it for 10m0s" || g.stopped.n != 1 {
		t.Fatalf("cancelled %v, told %d", g.tasks.cancelled, g.stopped.n)
	}

	never := newRig(t, models.JSONMap{protocol.ParamStopIdle: "0s"})
	never.start()
	never.now = never.now.Add(48 * time.Hour)
	never.frame(1, 0, true, 1)
	never.s.stopIdle(context.Background())
	if len(never.tasks.cancelled) != 0 {
		t.Fatal("stop_idle 0 stopped it")
	}
}

// A core that restarted opens a running task's stream at its next frame,
// from its first part; a frame of a task ended, or of another result,
// opens none. A stream silent while its task ended some other way ends.
func TestResumeAndSilent(t *testing.T) {
	g := newRig(t, nil)
	g.frame(1, 5000, true, 1)
	_, v, err := g.s.Watch(context.Background(), g.task.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	g.frame(1, 5100, true, 1)
	if f := got(v); !eq(f, "1@5100") {
		t.Fatalf("frames %v", f)
	}
	g.tasks.tasks[g.task.TaskID].State = models.MinionTaskFailed
	g.now = g.now.Add(3 * time.Minute)
	g.s.stopIdle(context.Background())
	select {
	case <-v.Ended():
	default:
		t.Fatal("a silent stream of an ended task did not end")
	}
	g.frame(1, 9000, true, 1)
	if _, _, err := g.s.Watch(context.Background(), g.task.TaskID); err != ErrNoStream {
		t.Fatalf("an ended task's stream: %v", err)
	}
}

// Cut: the stream's recording ends ("cut"), the next records on from
// there, numbered after it; its stats say which; no stream, none to cut.
func TestCut(t *testing.T) {
	g := newRig(t, models.JSONMap{})
	recs := recordingstest.NewRepo()
	svc := recordings.NewService(recs, recordingstest.NewTasks(*g.task), recordingstest.Sessions{}, recordingstest.NewStore(), nil, recordings.DefaultConfig(), zap.NewNop())
	g.s = New(g.tasks, svc, g.stopped, Config{IdleEvery: time.Hour, ViewerQueue: 4}, zap.NewNop())
	g.s.now = func() time.Time { return g.now }
	ctx := context.Background()
	if _, err := g.s.Cut(ctx, g.task.TaskID); !errors.Is(err, ErrNoStream) {
		t.Fatalf("no stream: %v", err)
	}
	g.start()
	for ts := uint64(0); ts <= 1000; ts += 100 {
		g.frame(2, ts, true, 10)
	}
	n, err := g.s.Cut(ctx, g.task.TaskID)
	if err != nil || n != 2 {
		t.Fatalf("cut: %d %v", n, err)
	}
	for ts := uint64(1100); ts <= 3100; ts += 100 {
		g.frame(2, ts, true, 10)
	}
	_, v, err := g.s.Watch(ctx, g.task.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := v.Stats(); s.Recording != 2 {
		t.Fatalf("recording %d", s.Recording)
	}
	v.Leave()
	g.s.End(g.task.TaskID, "done")
	deadline := time.Now().Add(3 * time.Second)
	for {
		list, _ := recs.ListByTask(ctx, g.task.TaskID, 0, 10)
		ended := 0
		for _, r := range list {
			if r.State != models.RecordingStateRecording {
				ended++
			}
		}
		if ended == 2 {
			byNumber := map[int64]models.Recording{}
			for _, r := range list {
				byNumber[r.Number] = r
			}
			if byNumber[1].End != models.RecordingEndCut || byNumber[1].DurationMs != 1000 || byNumber[2].End != models.RecordingEndTaskEnded ||
				byNumber[2].DurationMs != 2000 {
				t.Fatalf("recordings: %+v", list)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d of %d ended", ended, len(list))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// part sends bytes [off, off+n) of a frame of size bytes, each byte its
// offset's low byte.
func (g *rig) part(track, ts uint64, size, off, n int) {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(off + i)
	}
	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: g.task.TaskID[:], Track: track, TS: ts,
		Key: true, Payload: b, Offset: uint64(off), Size: uint64(size)}, g.now)
}

// A frame in parts goes on once whole, its parts in any order, one sent
// again adding nothing; a frame whose parts did not all come is dropped
// once a later frame of its track is whole, or after partialWait; a count
// alone adds to what the minion dropped.
func TestFramesInParts(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	g.part(1, 100, 10, 5, 5)
	g.part(1, 100, 10, 5, 5) // again: not the other half
	if f := got(v); len(f) != 0 {
		t.Fatalf("half a frame: %v", f)
	}
	g.part(1, 100, 10, 0, 5)
	frames := drain(v)
	if len(frames) != 1 || binary.BigEndian.Uint64(frames[0][4:]) != 100 {
		t.Fatalf("frames %d", len(frames))
	}
	for i, b := range frames[0][13:] {
		if int(b) != i {
			t.Fatalf("payload %v", frames[0][13:])
		}
	}
	if st, _ := v.Stats(); st.Frames != 1 || st.Bytes != 10 || st.DroppedByCore != 0 {
		t.Fatalf("stats %+v", st)
	}

	// 200 never whole: dropped as 300 is; the other track's keep theirs.
	g.part(1, 200, 10, 0, 5)
	g.part(2, 150, 4, 0, 2)
	g.part(1, 300, 4, 0, 2)
	g.part(1, 300, 4, 2, 2)
	g.part(2, 150, 4, 2, 2)
	if f := got(v); !eq(f, "1@300", "2@150") {
		t.Fatalf("frames %v", f)
	}
	if st, _ := v.Stats(); st.Frames != 3 || st.DroppedByCore != 1 {
		t.Fatalf("stats %+v", st)
	}

	// Waited too long.
	g.part(1, 400, 10, 0, 5)
	g.now = g.now.Add(partialWait)
	g.part(1, 400, 10, 5, 5)
	if f := got(v); len(f) != 0 {
		t.Fatalf("frames %v", f)
	}
	if st, _ := v.Stats(); st.DroppedByCore != 2 {
		t.Fatalf("stats %+v", st)
	}

	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: g.task.TaskID[:], Track: 1, TS: 500,
		Dropped: 7}, g.now)
	if st, _ := v.Stats(); st.DroppedByMinion != 7 || st.Frames != 3 {
		t.Fatalf("stats %+v", st)
	}
}

// Past partialsMost frames waiting for parts, or partialMax of what they
// hold, the oldest go: a part counts its own bytes, not its frame's size.
func TestFramesInPartsBounded(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	for ts := range uint64(partialsMost + 1) {
		g.part(1, ts, 4<<20, 0, 1)
	}
	waiting := func() (int, int) {
		g.s.mu.Lock()
		defer g.s.mu.Unlock()
		st := g.s.streams[g.task.TaskID]
		return len(st.partials), st.partialBytes
	}
	if n, b := waiting(); n != partialsMost || b != partialsMost*(partialOverhead+1+partOverhead) {
		t.Fatalf("%d waiting, %d bytes", n, b)
	}
	if st, _ := v.Stats(); st.DroppedByCore != 1 {
		t.Fatalf("stats %+v", st)
	}

	// Parts of 3 MiB each: the sixth goes past 16 MiB, and the oldest go.
	g = newRig(t, nil)
	g.start()
	_, v, _ = g.s.Watch(context.Background(), g.task.TaskID)
	for ts := range uint64(6) {
		g.part(1, ts, 4<<20, 0, 3<<20)
	}
	if n, b := waiting(); n != 5 || b > partialMax {
		t.Fatalf("%d waiting, %d bytes", n, b)
	}
	if st, _ := v.Stats(); st.DroppedByCore != 1 {
		t.Fatalf("stats %+v", st)
	}
}

// Parts that overlap: the one that overlaps adds nothing, and the frame
// goes on only once its bytes are all in, never with a gap.
func TestFramesInPartsOverlap(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	_, v, _ := g.s.Watch(context.Background(), g.task.TaskID)
	g.part(1, 100, 200, 0, 150)
	g.part(1, 100, 200, 10, 50)
	if f := got(v); len(f) != 0 {
		t.Fatalf("a frame with a gap went on: %v", f)
	}
	g.part(1, 100, 200, 120, 80) // overlaps the first
	if f := got(v); len(f) != 0 {
		t.Fatalf("an overlapping part made it whole: %v", f)
	}
	g.part(1, 100, 200, 150, 50)
	frames := drain(v)
	if len(frames) != 1 {
		t.Fatalf("%d frames", len(frames))
	}
	for i, b := range frames[0][13:] {
		if b != byte(i) {
			t.Fatalf("byte %d is %d", i, b)
		}
	}
	// In reverse order and in the middle first: whole all the same.
	g.part(1, 300, 30, 20, 10)
	g.part(1, 300, 30, 0, 10)
	g.part(1, 300, 30, 10, 10)
	if f := got(v); !eq(f, "1@300") {
		t.Fatalf("frames %v", f)
	}
}

// A flood of parts of tiny frames is bounded by their number, and each
// part is found without a scan: the lock is held briefly however many came.
func TestFramesInPartsFlood(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	start := time.Now()
	for i := range 40000 {
		g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: g.task.TaskID[:], Track: 1,
			TS: uint64(i), Payload: []byte{1}, Size: 2}, g.now)
	}
	took := time.Since(start)
	g.s.mu.Lock()
	n := len(g.s.streams[g.task.TaskID].partials)
	g.s.mu.Unlock()
	if n != partialsMost || took > 2*time.Second {
		t.Fatalf("%d waiting after %s", n, took)
	}
}

// A part that says a large frame holds its own bytes, not the frame's.
func TestFramesInPartsLazy(t *testing.T) {
	g := newRig(t, nil)
	g.start()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := range 500 {
		g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: g.task.TaskID[:], Track: 1,
			TS: uint64(i), Payload: []byte{1}, Size: protocol.MaxMediaPayload}, g.now)
	}
	runtime.ReadMemStats(&after)
	if mib := (after.TotalAlloc - before.TotalAlloc) >> 20; mib > 64 {
		t.Fatalf("500 one-byte parts allocated %d MiB", mib)
	}
}

func drain(v *Viewer) [][]byte {
	var out [][]byte
	for {
		select {
		case m := <-v.Frames():
			out = append(out, m)
		default:
			return out
		}
	}
}

// countTasks counts the task reads.
type countTasks struct {
	*fakeTasks
	finds atomic.Int64
}

func (c *countTasks) FindByTaskID(ctx context.Context, id uuid.UUID) (*models.MinionTask, error) {
	c.finds.Add(1)
	return c.fakeTasks.FindByTaskID(ctx, id)
}

// Frames of no open stream (its task ended, or none at all) are dropped
// with a look at the tasks now and then, not one for each.
func TestFramesOfNoStream(t *testing.T) {
	g := newRig(t, nil)
	ct := &countTasks{fakeTasks: g.tasks}
	g.s.tasks = ct
	g.start()
	g.s.End(g.task.TaskID, models.MinionTaskDone)
	g.tasks.mu.Lock()
	g.tasks.tasks[g.task.TaskID].State = models.MinionTaskDone
	g.tasks.mu.Unlock()
	bogus := uuid.New()
	for i := range 1000 {
		g.frame(1, uint64(i), true, 100)
		g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: bogus[:], Track: 1, TS: uint64(i),
			Payload: []byte{1}}, g.now)
	}
	if n := ct.finds.Load(); n != 2 {
		t.Fatalf("2000 frames of no stream: %d task reads", n)
	}
	// Later, they are looked at again; a stream opened meanwhile takes its
	// frames at once.
	g.now = g.now.Add(noneFor)
	g.frame(1, 1000, true, 100)
	if n := ct.finds.Load(); n != 3 {
		t.Fatalf("after %s: %d task reads", noneFor, n)
	}
	other := &models.MinionTask{TaskID: bogus, SessionID: g.task.SessionID, Result: protocol.ResultMediaStream, State: models.MinionTaskRunning}
	head, _ := protocol.ResultData(protocol.MediaStream{Tracks: tracks})
	g.s.Start(context.Background(), other, head)
	_, v, err := g.s.Watch(context.Background(), bogus)
	if err != nil {
		t.Fatal(err)
	}
	g.s.Frame(context.Background(), g.task.SessionID, protocol.MediaItem{T: protocol.ItemMedia, Task: bogus[:], Track: 1, TS: 5,
		Key: true, Payload: []byte{1}}, g.now)
	if f := got(v); len(f) != 1 {
		t.Fatalf("the opened stream's frame: %v", f)
	}
}
