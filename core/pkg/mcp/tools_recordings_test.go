package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/resolver"
)

// recStore fakes the recordings' files.
type recStore struct {
	recs  map[uuid.UUID]*models.Recording
	files map[uuid.UUID]string
	keys  map[uuid.UUID]string
	video map[uuid.UUID]string
	// read counts the bytes read of the recordings' own files and of their
	// videos.
	read, videoRead int
}

// counted counts what is read of r into n.
type counted struct {
	r io.Reader
	n *int
}

func (c counted) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	*c.n += n
	return n, err
}

func (r *recStore) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec := r.recs[id]
	if rec == nil {
		return nil, nil, nil
	}
	if rec.CleanedAt != nil {
		return nil, rec, recordings.ErrCleaned
	}
	return io.NopCloser(counted{strings.NewReader(r.files[id]), &r.read}), rec, nil
}

func (r *recStore) Video(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec := r.recs[id]
	if rec.Video != models.RecordingVideoConverted {
		return nil, rec, recordings.ErrNotVideo
	}
	return io.NopCloser(counted{strings.NewReader(r.video[id]), &r.videoRead}), rec, nil
}

func (r *recStore) Keys(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec := r.recs[id]
	if rec.Video != models.RecordingVideoConverted {
		return nil, rec, recordings.ErrNotVideo
	}
	return io.NopCloser(strings.NewReader(r.keys[id])), rec, nil
}

type recTasks struct {
	resolver.IMinionTaskResolver
	gotFront, gotSince *string
}

func (rt *recTasks) OperationRecordings(_ context.Context, _ string, _, _, front, since *string, _ *int, _ *string) (*model.RecordingPage, error) {
	rt.gotFront, rt.gotSince = front, since
	older := "c1"
	return &model.RecordingPage{Nodes: []*model.Recording{{ID: "r1", Front: "terminal", Client: "web: alice", State: "SAVED",
		End: strPtr("process"), Msg: strPtr("exit 0")}}, PageInfo: &pagination.PageInfo{HasPreviousPage: true, StartCursor: &older}}, nil
}

const castFile = `{"version": 2, "width": 80, "height": 24}
[0.5, "o", "alice@fs01:~$ "]
[1.0, "i", "id\r"]
[1.1, "o", "id\r\nuid=1000(alice)\r\n"]
[2.0, "i", "cat /etc/shadow\r"]
[2.1, "o", "cat: /etc/shadow: Permission denied\r\n"]
`

func newRecWorld(t *testing.T) (*fileWorld, *recStore, *recTasks) {
	t.Helper()
	w := newFileWorld(t, false)
	store := &recStore{recs: map[uuid.UUID]*models.Recording{}, files: map[uuid.UUID]string{}, keys: map[uuid.UUID]string{}, video: map[uuid.UUID]string{}}
	rt := &recTasks{}
	w.s.deps.Recordings, w.s.deps.MinionTasks = store, rt
	return w, store, rt
}

func (r *recStore) add(op uuid.UUID, front, file string, with ...func(*models.Recording)) uuid.UUID {
	rec := &models.Recording{RecordingID: uuid.New(), OperationID: op, TaskID: uuid.New(), Number: 1, Front: front, Client: "web: alice",
		State: models.RecordingStateSaved, StartedAt: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), Keys: true}
	for _, f := range with {
		f(rec)
	}
	r.recs[rec.RecordingID], r.files[rec.RecordingID] = rec, file
	return rec.RecordingID
}

func TestFindRecordings(t *testing.T) {
	w, _, rt := newRecWorld(t)
	res, err := handleFindRecordings(w.ctx, w.s, findRecordingsArgs{OperationID: w.op.String(), Front: "Terminal", Since: "2026-12-09T00:00:00Z"})
	if err != nil || *rt.gotFront != "terminal" || *rt.gotSince != "2026-12-09T00:00:00Z" {
		t.Fatalf("%v", err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"end":"process: exit 0"`) || !strings.Contains(got, `"nextCursor":"c1"`) {
		t.Fatalf("%s", got)
	}
	if _, err := handleFindRecordings(w.ctx, w.s, findRecordingsArgs{OperationID: w.op.String(), Since: "today"}); err == nil || !isRefusal(err) {
		t.Fatal("a time that does not read")
	}
}

// A terminal reads as its screen or as what was typed, with times; one
// still recording says so; a cleaned one has nothing left.
func TestReadTerminalRecording(t *testing.T) {
	w, store, _ := newRecWorld(t)
	id := store.add(w.op, "terminal", castFile, func(r *models.Recording) { r.State = models.RecordingStateRecording })
	res, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: id.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `alice@fs01:~$ id\nuid=1000(alice)\ncat: /etc/shadow: Permission denied`) || !strings.Contains(got, "still recording") {
		t.Fatalf("%s", got)
	}
	res, _ = handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: id.String(), View: "typed", Search: "shadow"})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"typed":["2026-12-09T10:00:02Z  cat /etc/shadow"]`) {
		t.Fatalf("%s", got)
	}
	gone := store.add(w.op, "terminal", "", func(r *models.Recording) { now := time.Now(); r.CleanedAt = &now })
	if _, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: gone.String()}); err == nil || !isRefusal(err) {
		t.Fatalf("cleaned: %v", err)
	}
	other := store.add(uuid.New(), "terminal", castFile)
	if _, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: other.String()}); err == nil || err.Error() != "recording not found" {
		t.Fatalf("another operation's: %v", err)
	}
}

// A desktop's keys read from its video's keys, or from its recording when
// it is not a video.
func TestReadDesktopKeys(t *testing.T) {
	w, store, _ := newRecWorld(t)
	keys, _ := json.Marshal(recordings.RecordingKeys{Start: "0", Keys: [][3]string{{"104", "1", "1000"}, {"105", "1", "1100"}, {"65293", "1", "1200"}}})
	id := store.add(w.op, "rdp", "", func(r *models.Recording) { r.Video = models.RecordingVideoConverted })
	store.keys[id] = string(keys)
	res, err := handleReadDesktopKeys(w.ctx, w.s, readDesktopKeysArgs{RecordingID: id.String()})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"typed":["2026-12-09T10:00:01Z  hi"]`) {
		t.Fatalf("%v %v", err, res.Payload)
	}
	raw := store.add(w.op, "vnc", "4.sync,4.1000;3.key,3.111,1.1,4.1500;3.key,3.107,1.1,4.1600;")
	res, err = handleReadDesktopKeys(w.ctx, w.s, readDesktopKeysArgs{RecordingID: raw.String()})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `  ok  (not entered)"`) {
		t.Fatalf("%v %v", err, res.Payload)
	}
	term := store.add(w.op, "terminal", castFile)
	if _, err := handleReadDesktopKeys(w.ctx, w.s, readDesktopKeysArgs{RecordingID: term.String()}); err == nil || !isRefusal(err) {
		t.Fatal("a terminal's")
	}
}

// A terminal goes on a page as its text; a desktop as its video, once made.
func TestAttachRecording(t *testing.T) {
	w, store, _ := newRecWorld(t)
	ingest := &fakeIngest{}
	w.s.deps.Files = ingest
	w.s.deps.WikiDocs = onePage{doc: models.WikiDocument{DocumentID: uuid.New(), OperationID: w.op, Title: "FS01"}}
	term := store.add(w.op, "terminal", castFile)
	if _, err := handleAttachRecording(w.ctx, w.s, attachRecordingArgs{RecordingID: term.String(), DocumentID: uuid.NewString(), Place: "none"}); err != nil {
		t.Fatal(err)
	}
	if g := ingest.got[0]; !strings.HasSuffix(g.name, "-1.txt") || !strings.Contains(g.body, "== Typed ==\n2026-12-09T10:00:01Z  id") ||
		!strings.Contains(g.body, "Permission denied") {
		t.Fatalf("%+v", g)
	}
	desk := store.add(w.op, "rdp", "guac", func(r *models.Recording) { r.Video = models.RecordingVideoConverted })
	store.video[desk] = "MP4"
	if _, err := handleAttachRecording(w.ctx, w.s, attachRecordingArgs{RecordingID: desk.String(), DocumentID: uuid.NewString(), Place: "none"}); err != nil ||
		ingest.got[1].body != "MP4" || !strings.HasSuffix(ingest.got[1].name, ".mp4") {
		t.Fatalf("%v %+v", err, ingest.got)
	}
	raw := store.add(w.op, "rdp", "guac")
	if _, err := handleAttachRecording(w.ctx, w.s, attachRecordingArgs{RecordingID: raw.String(), DocumentID: uuid.NewString()}); err == nil || !isRefusal(err) {
		t.Fatalf("not a video: %v", err)
	}
}

// A desktop goes on a page as its video alone: its own recording (up to
// 64 MB of it) is not read on the way, and a video past an attachment's size
// is refused by its recorded size, before any of its bytes are read.
func TestAttachDesktopRecordingReads(t *testing.T) {
	w, store, _ := newRecWorld(t)
	w.s.deps.Files = &fakeIngest{}
	w.s.deps.WikiDocs = onePage{doc: models.WikiDocument{DocumentID: uuid.New(), OperationID: w.op, Title: "FS01"}}
	desk := store.add(w.op, "rdp", strings.Repeat("guac", 1000), func(r *models.Recording) {
		r.Video, r.VideoSize = models.RecordingVideoConverted, 3
	})
	store.video[desk] = "MP4"
	if _, err := handleAttachRecording(w.ctx, w.s, attachRecordingArgs{RecordingID: desk.String(), DocumentID: uuid.NewString(), Place: "none"}); err != nil {
		t.Fatal(err)
	}
	if store.read != 0 {
		t.Fatalf("%d bytes of its own recording read for its video", store.read)
	}
	big := store.add(w.op, "vnc", "", func(r *models.Recording) {
		r.Video, r.VideoSize = models.RecordingVideoConverted, maxAttachmentBytes+1
	})
	store.video[big], store.videoRead = strings.Repeat("v", 1024), 0
	if _, err := handleAttachRecording(w.ctx, w.s, attachRecordingArgs{RecordingID: big.String(), DocumentID: uuid.NewString()}); err == nil ||
		!isRefusal(err) || store.videoRead != 0 {
		t.Fatalf("%v, %d bytes read", err, store.videoRead)
	}
}

// Typed lines are as long as what was typed or pasted: a page stops at the
// response budget, its cursor at the first line it did not show.
func TestRecordingTypedFitsBudget(t *testing.T) {
	w, store, _ := newRecWorld(t)
	var cast strings.Builder
	cast.WriteString(`{"version": 2, "width": 80, "height": 24}` + "\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&cast, "[%d.0, \"i\", \"%s\\r\"]\n", i+1, strings.Repeat("A", 4096))
	}
	id := store.add(w.op, "terminal", cast.String())
	res, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: id.String(), View: "typed"})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := encodeResult(res.Payload)
	if len(encoded) > MaxResponseBytes {
		t.Fatalf("%d bytes, past the %d budget", len(encoded), MaxResponseBytes)
	}
	var v struct {
		Typed      []string
		NextCursor string
	}
	if err := json.Unmarshal(encoded, &v); err != nil || len(v.Typed) == 0 || v.NextCursor != fmt.Sprint(len(v.Typed)) {
		t.Fatalf("%v: %d lines, next %q", err, len(v.Typed), v.NextCursor)
	}
	// One line past the budget alone (a paste) is cut, and the next follows.
	paste := store.add(w.op, "terminal", `{"version": 2, "width": 80, "height": 24}`+"\n"+
		fmt.Sprintf("[1.0, \"i\", \"%s\\r\"]\n[2.0, \"i\", \"id\\r\"]\n", strings.Repeat("B", 100*1024)))
	res, err = handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: paste.String(), View: "typed"})
	if err != nil {
		t.Fatal(err)
	}
	if encoded, _ = encodeResult(res.Payload); len(encoded) > MaxResponseBytes || !strings.Contains(string(encoded), "(cut: too long for one read)") ||
		!strings.Contains(string(encoded), `"2026-12-09T10:00:02Z  id"`) {
		t.Fatalf("%d bytes: %s", len(encoded), encoded[len(encoded)-200:])
	}
}

// A cursor that is not one a read gave is refused, not read as a place: a
// negative one indexed the lines before their start, and the call panicked.
func TestRecordingTypedCursor(t *testing.T) {
	w, store, _ := newRecWorld(t)
	id := store.add(w.op, "terminal", castFile)
	for _, cursor := range []string{"-3", "x"} {
		if _, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: id.String(), View: "typed", Cursor: cursor}); err == nil || !isRefusal(err) {
			t.Errorf("cursor %q: %v", cursor, err)
		}
	}
	res, err := handleReadTerminalRecording(w.ctx, w.s, readTerminalRecordingArgs{RecordingID: id.String(), View: "typed", Cursor: "1", Limit: 1})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"typed":["2026-12-09T10:00:02Z  cat /etc/shadow"]`) {
		t.Fatalf("%v %v", err, res.Payload)
	}
}
