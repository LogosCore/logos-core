package minionsync

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
)

func (f *fakeTasks) FindByUploadXfer(_ context.Context, sid uuid.UUID, xfer []byte) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.rows {
		if t := &f.rows[i]; t.SessionID == sid && t.Upload != nil && bytes.Equal(t.Upload.Xfer, xfer) {
			c := *t
			return &c, nil
		}
	}
	return nil, qmgo.ErrNoSuchDocuments
}

func (f *fakeTasks) UploadAcked(_ context.Context, id uuid.UUID, next int64, at time.Time) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.find(id)
	t.Upload.Acked, t.Upload.LastAckAt = next, &at
	if t.Upload.FirstAckAt == nil {
		t.Upload.FirstAckAt = &at
	}
	return t, nil
}

func (f *fakeTasks) UploadCtx(_ context.Context, id uuid.UUID, c []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t := f.find(id); t != nil && t.Upload != nil {
		t.Upload.Ctx = c
	}
	return nil
}

func (f *fakeTasks) UploadPace(_ context.Context, id uuid.UUID, fullAt *time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t := f.find(id); t != nil && t.Upload != nil {
		t.Upload.PaceFullAt = fullAt
	}
	return nil
}

func (f *fakeTasks) PacedUploads(_ context.Context, sid uuid.UUID) ([]models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.MinionTask
	for i := range f.rows {
		if t := &f.rows[i]; t.SessionID == sid && (t.State == models.MinionTaskSent || t.State == models.MinionTaskRunning) &&
			t.MaxRate > 0 && t.Upload != nil && !t.Upload.Stream {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (f *fakeTasks) SetDataProblem(_ context.Context, id uuid.UUID, problem string) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.find(id)
	if t.DataProblem == "" {
		t.DataProblem = problem
	}
	return t, nil
}

func (f *fakeTasks) AddFeedback(_ context.Context, sid, id uuid.UUID, errs, warns, infos, ignored int) (*models.MinionTask, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.find(id)
	if t == nil || t.SessionID != sid {
		return nil, qmgo.ErrNoSuchDocuments
	}
	t.FeedbackErrors += errs
	t.FeedbackWarnings += warns
	t.FeedbackInfos += infos
	t.FeedbackIgnored += ignored
	return t, nil
}

// fakeFiles holds task files in memory, and takes screenshots' data,
// answering each with shotProblem.
type fakeFiles struct {
	bodies          map[uuid.UUID][]byte
	released        []uuid.UUID
	shots           []protocol.Screenshot
	shotProblem     string
	downloads       []protocol.FileDownload
	downloadProblem string
}

func (f *fakeFiles) TakeScreenshot(_ context.Context, _ uuid.UUID, shot protocol.Screenshot) (string, error) {
	f.shots = append(f.shots, shot)
	return f.shotProblem, nil
}

func (f *fakeFiles) CheckDownload(_ context.Context, _ uuid.UUID, dl protocol.FileDownload) (string, error) {
	f.downloads = append(f.downloads, dl)
	return f.downloadProblem, nil
}

func (f *fakeFiles) TakeChunk(context.Context, *models.MinionSession, protocol.ChunkItem, bool) (minionfiles.Reply, error) {
	return minionfiles.Reply{}, nil
}

// No capped file: nothing owed.
func (f *fakeFiles) PacedAcks(context.Context, *models.MinionSession, time.Time) ([]minionfiles.Owed, time.Duration, error) {
	return nil, 0, nil
}

func (f *fakeFiles) AckWent(context.Context, uuid.UUID) error { return nil }

func (f *fakeFiles) AbortTask(context.Context, uuid.UUID, string) error { return nil }

func (f *fakeFiles) ReadChunk(_ context.Context, id uuid.UUID, off int64, n int) ([]byte, error) {
	b := f.bodies[id]
	return b[off:min(off+int64(n), int64(len(b)))], nil
}

func (f *fakeFiles) ReleaseTaskFile(_ context.Context, id uuid.UUID) error {
	f.released = append(f.released, id)
	return nil
}

// A minion pulls a task's file: each ack asks for the chunk from its next,
// the first saying the total and task, the last the SHA-256; core records
// how far it has it. Its data is checked against the file at the end, and
// the file let go.
func TestUploadPull(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	body := make([]byte, protocol.MaxChunkData+1000)
	_, _ = rand.Read(body)
	sum := sha256.Sum256(body)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}}
	r.svc.WithFiles(files)
	fileID, taskID, xfer := uuid.New(), uuid.New(), bytes.Repeat([]byte{7}, 16)
	files.bodies[fileID] = body
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "upload", Result: protocol.ResultFileUpload, State: models.MinionTaskRunning,
		Upload: &models.MinionTaskUpload{FileID: fileID, Name: "a.bin", Size: int64(len(body)), SHA256: sum[:], Xfer: xfer}})
	send := func(items ...any) protocol.CoreMessage {
		t.Helper()
		reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), items...)
		if err != nil {
			t.Fatal(err)
		}
		if reply == nil {
			return protocol.CoreMessage{}
		}
		return r.openUnder(t, sid, r.keys, reply)
	}
	pull := func(next uint64, x []byte) protocol.CoreMessage {
		return send(protocol.AckItem{T: protocol.ItemAck, Xfer: x, Next: &next})
	}
	chunk := func(msg protocol.CoreMessage) protocol.ChunkItem {
		t.Helper()
		got := itemsOf(msg, protocol.ItemChunk)
		var c protocol.ChunkItem
		if len(got) != 1 || protocol.UnmarshalCBOR(got[0], &c) != nil {
			t.Fatalf("no chunk in %d items", len(msg.Items))
		}
		return c
	}

	first := chunk(pull(0, xfer))
	if first.Off != 0 || len(first.Data) != protocol.MaxChunkData || first.Total == nil || *first.Total != uint64(len(body)) ||
		!bytes.Equal(first.Task, taskID[:]) || first.SHA256 != nil {
		t.Fatalf("first: off %d, %d bytes", first.Off, len(first.Data))
	}
	if up := tasks.find(taskID).Upload; up.FirstAckAt == nil || up.Acked != 0 {
		t.Fatalf("after the first ask: %+v", up)
	}
	// An ask with a ctx gets it back on its chunk: a page that keeps
	// nothing finds there where the file goes.
	next := uint64(len(first.Data))
	withCtx := chunk(send(protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &next, Ctx: []byte("dest=/var/www/a.bin")}))
	if string(withCtx.Ctx) != "dest=/var/www/a.bin" || first.Ctx != nil {
		t.Fatalf("ctx: first %q, then %q", first.Ctx, withCtx.Ctx)
	}
	last := chunk(pull(uint64(len(first.Data)), xfer))
	if !bytes.Equal(append(first.Data, last.Data...), body) || !bytes.Equal(last.SHA256, sum[:]) || last.Total != nil {
		t.Fatalf("last: off %d, %d bytes", last.Off, len(last.Data))
	}
	errCode := func(msg protocol.CoreMessage) int {
		var e protocol.ErrItem
		got := itemsOf(msg, protocol.ItemErr)
		if len(got) != 1 || protocol.UnmarshalCBOR(got[0], &e) != nil {
			return 0
		}
		return e.Code
	}
	if c := errCode(pull(uint64(len(body))+1, xfer)); c != protocol.ErrItemBadMessage {
		t.Fatalf("past the end: %d", c)
	}
	if c := errCode(pull(0, bytes.Repeat([]byte{8}, 16))); c != protocol.ErrItemUnknownTask {
		t.Fatalf("another transfer: %d", c)
	}

	// Its end, with the last ack saying the minion has it all: taken, no
	// chunk, no err. Data of another SHA-256 is a problem; the file let go.
	data, _ := protocol.WireResultData(protocol.FileUpload{Xfer: xfer, Path: "/tmp/a.bin", Size: uint64(len(body)), SHA256: make([]byte, 32)})
	ok := true
	all := uint64(len(body))
	msg := send(protocol.ResultItem{T: protocol.ItemResult, Task: taskID[:], Seq: 0, Done: true, OK: &ok, Data: data},
		protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &all})
	if len(msg.Items) != 0 || tasks.find(taskID).Upload.Acked != int64(len(body)) {
		t.Fatalf("the end: %d items, acked %d", len(msg.Items), tasks.find(taskID).Upload.Acked)
	}
	if p := tasks.find(taskID).DataProblem; p != "the minion's SHA-256 is not the file's" {
		t.Fatalf("problem: %q", p)
	}
	if len(files.released) != 1 || files.released[0] != fileID {
		t.Fatalf("released %v", files.released)
	}
	// A task ended takes no more asks.
	if c := errCode(pull(0, xfer)); c != protocol.ErrItemUnknownTask {
		t.Fatalf("after its end: %d", c)
	}
}

// A screenshot task's last part hands its data to the files service (the
// picture's size in pixels and its screen); data that is not the picture
// core has is the task's data problem.
func TestScreenshotEnd(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}, shotProblem: "the data names another transfer"}
	r.svc.WithFiles(files)
	taskID, xfer := uuid.New(), bytes.Repeat([]byte{7}, 16)
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "screenshot", Result: protocol.ResultScreenshot, State: models.MinionTaskRunning})
	data, err := protocol.WireResultData(protocol.Screenshot{Xfer: xfer, Size: 9, SHA256: make([]byte, 32), Width: 1920, Height: 1080, Display: "HDMI-1"})
	if err != nil {
		t.Fatal(err)
	}
	ok := true
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(),
		protocol.ResultItem{T: protocol.ItemResult, Task: taskID[:], Seq: 0, Done: true, OK: &ok, Data: data}); err != nil {
		t.Fatal(err)
	}
	if len(files.shots) != 1 || files.shots[0].Width != 1920 || files.shots[0].Height != 1080 || files.shots[0].Display != "HDMI-1" ||
		!bytes.Equal(files.shots[0].Xfer, xfer) {
		t.Fatalf("shots: %+v", files.shots)
	}
	if p := tasks.find(taskID).DataProblem; p != "the data names another transfer" {
		t.Fatalf("problem: %q", p)
	}
}

func TestDownloadEndAndDataProblemPropagatedToFileBrowser(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}, downloadProblem: "the data's SHA-256 is not the file's"}
	fbDone := make(chan models.MinionTask, 1)
	fb := &notifyingFB{ch: fbDone}
	r.svc.WithFiles(files).WithFileBrowser(fb)
	taskID, xfer := uuid.New(), bytes.Repeat([]byte{4}, 16)
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "download", Result: protocol.ResultFileDownload, State: models.MinionTaskRunning})
	data, err := protocol.WireResultData(protocol.FileDownload{Xfer: xfer, Path: "/etc/hosts", Size: 42, SHA256: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	ok := true
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(),
		protocol.ResultItem{T: protocol.ItemResult, Task: taskID[:], Seq: 0, Done: true, OK: &ok, Data: data}); err != nil {
		t.Fatal(err)
	}
	if p := tasks.find(taskID).DataProblem; p != "the data's SHA-256 is not the file's" {
		t.Fatalf("DataProblem = %q", p)
	}
	select {
	case ended := <-fbDone:
		if ended.DataProblem != "the data's SHA-256 is not the file's" {
			t.Fatalf("fileBrowser saw DataProblem = %q, want propagated problem", ended.DataProblem)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for fileBrowser.TaskEnded")
	}
}

type notifyingFB struct {
	ch chan models.MinionTask
}

func (n *notifyingFB) TaskEnded(_ context.Context, t *models.MinionTask) {
	n.ch <- *t
}

func (n *notifyingFB) Listings(context.Context, *models.MinionTask, *models.MinionSession, []protocol.ListingPiece, time.Time) {
}

func TestUploadPaceDeferredUntilCommit(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	body := make([]byte, 128<<10)
	sum := sha256.Sum256(body)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}}
	r.svc.WithFiles(files)
	fileID, taskID, xfer := uuid.New(), uuid.New(), bytes.Repeat([]byte{0x22}, 16)
	files.bodies[fileID] = body
	tasks.rows = append(tasks.rows, models.MinionTask{
		TaskID: taskID, SessionID: sid, OperationID: r.build.OperationID,
		Command: "upload", Result: protocol.ResultFileUpload, State: models.MinionTaskRunning,
		MaxRate: 64 << 10,
		Upload:  &models.MinionTaskUpload{FileID: fileID, Name: "cap.bin", Size: int64(len(body)), SHA256: sum[:], Xfer: xfer},
	})
	session := &models.MinionSession{SessionID: sid, OperationID: r.build.OperationID}
	ctx, c := withCommits(context.Background())
	items, err := r.svc.serveUpload(ctx, session, pull{xfer: xfer, next: 0, i: 0}, protocol.MaxChunkData, models.MinChunk, true)
	if err != nil || len(items) != 1 {
		t.Fatalf("serveUpload: %d items, err=%v", len(items), err)
	}
	// Before commit (e.g., if delivery fails or trims the chunk), PaceFullAt is not charged.
	if tasks.find(taskID).Upload.PaceFullAt != nil {
		t.Fatal("PaceFullAt charged before item committed")
	}
	c.went(ctx, items)
	if tasks.find(taskID).Upload.PaceFullAt == nil {
		t.Fatal("PaceFullAt not charged after commit")
	}
}

func TestStreamProblemAllowsOmittedOptionalSHA256(t *testing.T) {
	xfer := bytes.Repeat([]byte{0x33}, 16)
	sum := sha256.Sum256([]byte("payload"))
	st := &models.MinionTaskStream{Xfer: xfer, Size: 7, SHA256: sum[:]}

	// Resumed from the middle on a second generation: minion omits optional SHA256.
	omitted, err := protocol.WireResultData(protocol.FileStream{Xfer: xfer, Path: "/var/a.bin", Size: 7})
	if err != nil {
		t.Fatal(err)
	}
	if p := streamProblem(st, protocol.ResultItem{Seq: 0, Data: omitted}); p != "" {
		t.Fatalf("omitted optional SHA256 flagged problem: %q", p)
	}

	// Present but wrong SHA256 is still flagged.
	wrong, err := protocol.WireResultData(protocol.FileStream{Xfer: xfer, Path: "/var/a.bin", Size: 7, SHA256: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	if p := streamProblem(st, protocol.ResultItem{Seq: 0, Data: wrong}); p == "" {
		t.Fatal("expected mismatching SHA256 to be flagged")
	}
}
