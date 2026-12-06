package media

import (
	"context"
	"encoding/binary"
	"sync"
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
