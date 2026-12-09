package mcp

import (
	"context"
	"encoding/json"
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
}

func (r *recStore) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec := r.recs[id]
	if rec == nil {
		return nil, nil, nil
	}
	if rec.CleanedAt != nil {
		return nil, rec, recordings.ErrCleaned
	}
	return io.NopCloser(strings.NewReader(r.files[id])), rec, nil
}

func (r *recStore) Video(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec := r.recs[id]
	if rec.Video != models.RecordingVideoConverted {
		return nil, rec, recordings.ErrNotVideo
	}
	return io.NopCloser(strings.NewReader(r.video[id])), rec, nil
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

func (rt *recTasks) OperationRecordings(_ context.Context, _ string, _, front, since *string, _ *int, _ *string) (*model.RecordingPage, error) {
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
