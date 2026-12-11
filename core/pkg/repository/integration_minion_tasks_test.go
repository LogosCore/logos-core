package repository

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func cborData(t *testing.T, v any) []byte {
	t.Helper()
	b, err := protocol.ResultData(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A session's tasks through their life: delivered oldest first, sent again
// until acked, output kept once per part and in order, done, failed or
// cancelled; listed newest first.
func TestIntegrationMinionTasks(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("task indexes: %v", err)
	}
	op, session, user := uuid.New(), uuid.New(), uuid.New()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	ids := make([]uuid.UUID, 4)
	for i := range ids {
		ids[i] = uuid.New()
		if err := repo.Insert(ctx, &models.MinionTask{TaskID: ids[i], OperationID: op, SessionID: session, Command: "shell",
			IssuedBy: user, State: models.MinionTaskQueued, QueuedAt: t0.Add(time.Duration(i) * time.Second)}); err != nil {
			t.Fatal(err)
		}
	}
	taskIDs := func(ts []models.MinionTask) []uuid.UUID {
		out := make([]uuid.UUID, len(ts))
		for i, x := range ts {
			out[i] = x.TaskID
		}
		return out
	}

	// The wire args come back as they went in: a duration's milliseconds an
	// unsigned integer, not a document's float.
	wire, _ := protocol.MarshalCBOR(map[string]any{"interval": uint64(2000)})
	argued := uuid.New()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: argued, OperationID: op, SessionID: uuid.New(), Command: "sleep",
		WireArgs: wire, State: models.MinionTaskQueued, QueuedAt: t0}); err != nil {
		t.Fatal(err)
	}
	stored, _ := repo.FindByTaskID(ctx, argued)
	var args map[string]any
	if err := protocol.UnmarshalCBOR(stored.WireArgs, &args); err != nil || args["interval"] != uint64(2000) {
		t.Fatalf("wire args back: %#v %v", args, err)
	}

	// Every write counts the task's rev: a client keeps the higher copy.
	rev := func(id uuid.UUID) int64 {
		t.Helper()
		x, err := repo.FindByTaskID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return x.Rev
	}
	if r := rev(ids[0]); r != 1 {
		t.Fatalf("a new task's rev: %d", r)
	}

	// Oldest first, at most the limit; sent ones not yet acked come first next time.
	got, _ := repo.ForDelivery(ctx, session, 2)
	if g := taskIDs(got); len(g) != 2 || g[0] != ids[0] || g[1] != ids[1] {
		t.Fatalf("first delivery %v", g)
	}
	if err := repo.MarkSent(ctx, taskIDs(got), t0); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.ForDelivery(ctx, session, 3)
	if g := taskIDs(got); len(g) != 3 || g[0] != ids[0] || g[1] != ids[1] || g[2] != ids[2] {
		t.Fatalf("resend first: %v, want %v", g, ids[:3])
	}
	sentRev := rev(ids[0])
	if sentRev <= 1 {
		t.Fatalf("rev after sending: %d", sentRev)
	}
	if err := repo.Ack(ctx, session, []uuid.UUID{ids[0]}, t0, nil); err != nil {
		t.Fatal(err)
	}
	if r := rev(ids[0]); r <= sentRev {
		t.Fatalf("rev after the ack: %d, was %d", r, sentRev)
	}
	// Acked, it runs, though nothing came of it yet (a tunnel prints
	// nothing while it runs).
	if acked, _ := repo.FindByTaskID(ctx, ids[0]); acked.State != models.MinionTaskRunning || acked.AckedAt == nil || acked.StartedAt != nil {
		t.Fatalf("acked: %s %v %v", acked.State, acked.AckedAt, acked.StartedAt)
	}
	if g, _ := repo.ForDelivery(ctx, session, 10); len(g) != 3 || g[0].TaskID != ids[1] {
		t.Fatalf("after the ack: %v", taskIDs(g))
	}

	// Parts: kept once each, in seq order; the last says how it went.
	ok, exit := true, int64(0)
	if _, isNew, err := repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 1, Out: []byte("world"), At: t0}); err != nil || !isNew {
		t.Fatalf("part 1: %v %v", isNew, err)
	}
	if _, isNew, _ := repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 1, Out: []byte("again"), At: t0}); isNew {
		t.Fatal("a part sent again was kept")
	}
	task, _, err := repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 0, Out: []byte("hello "), Done: false,
		Data: cborData(t, map[string]any{"entries": []any{"a"}}), At: t0})
	if err != nil || task.State != models.MinionTaskRunning || task.AckedAt == nil || task.StartedAt == nil {
		t.Fatalf("running: %+v %v", task, err)
	}
	task, _, _ = repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 2, Done: true, OK: &ok, Exit: &exit,
		Data: cborData(t, map[string]any{"entries": []any{"b"}}), At: t0})
	if task.State != models.MinionTaskDone || task.Exit == nil || *task.Exit != 0 || task.Parts != 3 || task.OutSize != 11 ||
		task.DoneSeq == nil || *task.DoneSeq != 2 || task.MissingParts() != 0 || task.DataSize == 0 {
		t.Fatalf("done: %+v", task)
	}
	// The done part is the last: a later part, or another done part, changes nothing.
	failedToo := false
	if _, _, err := repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 3, Out: []byte("late"), At: t0}); !errors.Is(err, ErrMinionTaskEnded) {
		t.Fatalf("a part after the end: %v", err)
	}
	if _, _, err := repo.AddResult(ctx, session, ids[1], MinionTaskResult{Seq: 7, Done: true, OK: &failedToo, At: t0}); !errors.Is(err, ErrMinionTaskEnded) {
		t.Fatalf("a second done part: %v", err)
	}
	if after, _ := repo.FindByTaskID(ctx, ids[1]); after.State != models.MinionTaskDone || after.Parts != 3 {
		t.Fatalf("after the late parts: %+v", after)
	}
	parts, _ := repo.Parts(ctx, ids[1])
	if len(parts) != 3 || string(parts[0].Out)+string(parts[1].Out) != "hello world" {
		t.Fatalf("parts %+v", parts)
	}
	// The data stays the CBOR it came in, and joins as the contract says.
	if len(parts[0].DataCBOR) == 0 || parts[0].Data != nil {
		t.Fatalf("part 0 data kept as %+v", parts[0])
	}
	if d, err := taskdata.Join(*task, parts); err != nil || len(d.(map[string]any)["entries"].([]any)) != 2 {
		t.Fatalf("joined data %v %v", d, err)
	}
	if _, _, err := repo.AddResult(ctx, uuid.New(), ids[1], MinionTaskResult{Seq: 9, At: t0}); !IsNotFound(err) {
		t.Fatalf("another session's result: %v", err)
	}

	// Output past the cap is dropped, and data past it too: they share it.
	big := make([]byte, models.MaxMinionTaskOutput+10)
	task, _, _ = repo.AddResult(ctx, session, ids[0], MinionTaskResult{Seq: 0, Out: big, At: t0})
	if task.OutSize != models.MaxMinionTaskOutput || !task.OutTruncated {
		t.Fatalf("capped: size %d truncated %v", task.OutSize, task.OutTruncated)
	}
	// A part that keeps nothing past the budget is not kept: its marks
	// alone go on the task.
	task, _, _ = repo.AddResult(ctx, session, ids[0], MinionTaskResult{Seq: 1, Data: cborData(t, map[string]any{"n": 1}), At: t0})
	if task.DataSize != 0 || !task.DataTruncated || task.Parts != 1 {
		t.Fatalf("data past the cap: %+v", task)
	}

	// Cancel: never sent, at once; sent, by cancels until its end, which
	// counts as cancelled when it did not succeed.
	task, _ = repo.RequestCancel(ctx, ids[3], t0)
	if task.State != models.MinionTaskCancelled {
		t.Fatalf("queued, cancelled: %s", task.State)
	}
	task, _ = repo.RequestCancel(ctx, ids[0], t0)
	if task.State != models.MinionTaskRunning || task.CancelRequestedAt == nil {
		t.Fatalf("running, asked: %+v", task)
	}
	send, gaveUp, _ := repo.CancelsToSend(ctx, session, t0)
	if len(send) != 1 || send[0].TaskID != ids[0] || len(gaveUp) != 0 {
		t.Fatalf("cancels %v, gave up %v", taskIDs(send), taskIDs(gaveUp))
	}
	failed := false
	task, _, _ = repo.AddResult(ctx, session, ids[0], MinionTaskResult{Seq: 2, Done: true, OK: &failed, Err: "cancelled", At: t0})
	if task.State != models.MinionTaskCancelled {
		t.Fatalf("stopped: %s", task.State)
	}
	if again, _ := repo.RequestCancel(ctx, ids[1], t0); again.State != models.MinionTaskDone {
		t.Fatalf("a finished task asked to cancel: %s", again.State)
	}
	// Sent, never acked: after MinionCancelGiveUp cancels, counted cancelled.
	if err := repo.MarkSent(ctx, ids[2:3], t0); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RequestCancel(ctx, ids[2], t0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < models.MinionCancelGiveUp; i++ {
		s, g, _ := repo.CancelsToSend(ctx, session, t0)
		if len(s) != 1 || len(g) != 0 {
			t.Fatalf("round %d: send %d gave up %d", i, len(s), len(g))
		}
		// Counted once the cancel went (minionsync).
		if err := repo.CancelsSent(ctx, []uuid.UUID{s[0].TaskID}); err != nil {
			t.Fatal(err)
		}
	}
	if s, g, _ := repo.CancelsToSend(ctx, session, t0); len(s) != 0 || len(g) != 1 || g[0].TaskID != ids[2] {
		t.Fatalf("gave up: send %d gave up %d", len(s), len(g))
	}
	if g, _ := repo.ForDelivery(ctx, session, 10); len(g) != 0 {
		t.Fatalf("nothing left to deliver: %v", taskIDs(g))
	}

	// Newest first, a page at a time.
	page, _ := repo.ListBySession(ctx, session, MinionTaskFilter{}, nil, 3)
	if len(page) != 3 || page[0].TaskID != ids[3] {
		t.Fatalf("first page %v", taskIDs(page))
	}
	last := page[2]
	rest, _ := repo.ListBySession(ctx, session, MinionTaskFilter{}, &MinionTaskCursor{QueuedAt: last.QueuedAt, TaskID: last.TaskID}, 3)
	if len(rest) != 1 || rest[0].TaskID != ids[0] {
		t.Fatalf("second page %v", taskIDs(rest))
	}

	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if left, _ := repo.ListBySession(ctx, session, MinionTaskFilter{}, nil, 10); len(left) != 0 {
		t.Fatal("tasks outlived their operation")
	}
	if left, _ := repo.Parts(ctx, ids[1]); len(left) != 0 {
		t.Fatal("parts outlived their operation")
	}
}

// A dir_listing task: each part's data is checked as it comes, the first
// that does not fit flags the task; a part lost before the done part shows
// as missing until it comes late, which only fills the gap.
func TestIntegrationMinionTaskParts(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session, t0 := uuid.New(), time.Now().UTC().Truncate(time.Millisecond)
	id := uuid.New()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, OperationID: uuid.New(), SessionID: session, Command: "ls",
		Result: protocol.ResultDirListing, State: models.MinionTaskSent, QueuedAt: t0}); err != nil {
		t.Fatal(err)
	}
	add := func(r MinionTaskResult) *models.MinionTask {
		t.Helper()
		r.At, r.Check = t0, taskdata.Check
		task, _, err := repo.AddResult(ctx, session, id, r)
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	task := add(MinionTaskResult{Seq: 0, Data: cborData(t, protocol.DirListing{Path: "/tmp", Sep: "/",
		Entries: []protocol.DirEntry{{Name: "a", Type: protocol.DirEntryFile}}})})
	if task.DataProblem != "" || task.Result != protocol.ResultDirListing {
		t.Fatalf("a fitting part: %+v", task)
	}
	// Part 1 is lost; part 2 names the directory again, which only the first may.
	ok := true
	task = add(MinionTaskResult{Seq: 2, Done: true, OK: &ok, Data: cborData(t, protocol.DirListing{Path: "/again"})})
	if !strings.HasPrefix(task.DataProblem, "part 2: dir_listing: only the first part") || task.MissingParts() != 1 {
		t.Fatalf("a misfit, a gap: problem %q, missing %d", task.DataProblem, task.MissingParts())
	}
	// Late, part 1 fills the gap and changes nothing else; the first problem stays.
	task = add(MinionTaskResult{Seq: 1, Data: cborData(t, map[string]any{"entries": "nope"})})
	if task.MissingParts() != 0 || task.State != models.MinionTaskDone || !strings.HasPrefix(task.DataProblem, "part 2:") {
		t.Fatalf("the gap filled: %+v", task)
	}
}

// A task's upload: found by its session and transfer, its progress taken
// with the first ask kept; a task file in use while one of its tasks is not
// over; a data problem recorded once.
func TestIntegrationMinionTaskUploads(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("task indexes: %v", err)
	}
	session, fileID, xfer := uuid.New(), uuid.New(), []byte("0123456789abcdef")
	task := &models.MinionTask{TaskID: uuid.New(), OperationID: uuid.New(), SessionID: session, Command: "upload",
		State: models.MinionTaskSent, QueuedAt: time.Now().UTC(),
		Upload: &models.MinionTaskUpload{FileID: fileID, Name: "a", Size: 10, SHA256: make([]byte, 32), Xfer: xfer}}
	if err := repo.Insert(ctx, task); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByUploadXfer(ctx, uuid.New(), xfer); !IsNotFound(err) {
		t.Fatalf("another session's: %v", err)
	}
	if got, err := repo.FindByUploadXfer(ctx, session, xfer); err != nil || got.TaskID != task.TaskID {
		t.Fatalf("by its transfer: %v", err)
	}
	t1 := time.Now().UTC().Truncate(time.Millisecond)
	if _, err := repo.UploadAcked(ctx, task.TaskID, 0, t1); err != nil {
		t.Fatal(err)
	}
	after, err := repo.UploadAcked(ctx, task.TaskID, 6, t1.Add(time.Second))
	if err != nil || after.Upload.Acked != 6 || !after.Upload.FirstAckAt.Equal(t1) || !after.Upload.LastAckAt.Equal(t1.Add(time.Second)) ||
		after.Rev != 3 {
		t.Fatalf("acked: %+v %v", after.Upload, err)
	}

	if open, named, err := repo.UploadFileUse(ctx, fileID); err != nil || !open || !named {
		t.Fatalf("in use: %v %v %v", open, named, err)
	}
	if open, named, _ := repo.UploadFileUse(ctx, uuid.New()); open || named {
		t.Fatal("a file no task names: in use")
	}
	if _, _, err := repo.AddResult(ctx, session, task.TaskID, MinionTaskResult{Seq: 0, Done: true, At: t1}); err != nil {
		t.Fatal(err)
	}
	if open, named, _ := repo.UploadFileUse(ctx, fileID); open || !named {
		t.Fatalf("its task over: open %v, named %v", open, named)
	}

	if got, _ := repo.SetDataProblem(ctx, task.TaskID, "first"); got.DataProblem != "first" {
		t.Fatalf("problem: %q", got.DataProblem)
	}
	if got, _ := repo.SetDataProblem(ctx, task.TaskID, "second"); got.DataProblem != "first" {
		t.Fatalf("a second problem: %q", got.DataProblem)
	}

	// Feedback about it: counted, its rev bumped; not about another session's.
	before, _ := repo.FindByTaskID(ctx, task.TaskID)
	got, err := repo.AddFeedback(ctx, session, task.TaskID, 1, 2, 0, 0)
	if err != nil || got.FeedbackErrors != 1 || got.FeedbackWarnings != 2 || got.Rev != before.Rev+1 {
		t.Fatalf("feedback: %+v %v", got, err)
	}
	if got, _ = repo.AddFeedback(ctx, session, task.TaskID, 0, 1, 0, 0); got.FeedbackErrors != 1 || got.FeedbackWarnings != 3 {
		t.Fatalf("more feedback: %d errors, %d warnings", got.FeedbackErrors, got.FeedbackWarnings)
	}
	// Information: counted apart.
	if got, _ = repo.AddFeedback(ctx, session, task.TaskID, 0, 0, 2, 0); got.FeedbackInfos != 2 || got.FeedbackErrors != 1 || got.FeedbackWarnings != 3 {
		t.Fatalf("information: %d infos, %d errors, %d warnings", got.FeedbackInfos, got.FeedbackErrors, got.FeedbackWarnings)
	}
	// A rule ignores two of its warnings: moved from warnings to ignored.
	if got, _ = repo.AddFeedback(ctx, session, task.TaskID, 0, -2, 0, 2); got.FeedbackWarnings != 1 || got.FeedbackIgnored != 2 {
		t.Fatalf("ignored: %d warnings, %d ignored", got.FeedbackWarnings, got.FeedbackIgnored)
	}
	if _, err := repo.AddFeedback(ctx, uuid.New(), task.TaskID, 1, 0, 0, 0); !IsNotFound(err) {
		t.Fatalf("another session's: %v", err)
	}
}

// A stream: announced once, for a file_stream task of the session; a
// downloader takes it (a new generation each), says how far it is, lets
// go; want moves past a chunk only from where it is, for the generation
// now; idle streams are found.
func TestIntegrationMinionStreams(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("task indexes: %v", err)
	}
	session, xfer := uuid.New(), []byte("0123456789abcdef")
	task := &models.MinionTask{TaskID: uuid.New(), OperationID: uuid.New(), SessionID: session, Command: "stream_download",
		Result: protocol.ResultFileStream, State: models.MinionTaskRunning, QueuedAt: time.Now().UTC()}
	if err := repo.Insert(ctx, task); err != nil {
		t.Fatal(err)
	}
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	st := models.MinionTaskStream{Xfer: xfer, Name: "/a", Size: 100, AnnouncedAt: t0, IdleSince: &t0}
	if _, err := repo.StreamAnnounce(ctx, uuid.New(), task.TaskID, st); !IsNotFound(err) {
		t.Fatalf("another session's: %v", err)
	}
	got, err := repo.StreamAnnounce(ctx, session, task.TaskID, st)
	if err != nil || got.Stream == nil || got.Stream.Size != 100 {
		t.Fatalf("announce: %+v %v", got, err)
	}
	st2 := st
	st2.Size = 5
	if again, err := repo.StreamAnnounce(ctx, session, task.TaskID, st2); err != nil || again.Stream.Size != 100 {
		t.Fatalf("again: %v", err)
	}
	if f, err := repo.FindByStreamXfer(ctx, session, xfer); err != nil || f.TaskID != task.TaskID {
		t.Fatalf("by xfer: %v", err)
	}

	a, err := repo.StreamAttach(ctx, task.TaskID, "r1", 10, t0)
	if err != nil || a.Stream.Gen != 1 || a.Stream.Want != 10 || a.Stream.Delivered != 10 || a.Stream.IdleSince != nil || !a.Stream.Ran {
		t.Fatalf("attach: %+v %v", a.Stream, err)
	}
	if took, _ := repo.StreamTook(ctx, task.TaskID, 1, 0, 5, nil, nil); took {
		t.Fatal("took a chunk from elsewhere")
	}
	if took, _ := repo.StreamTook(ctx, task.TaskID, 1, 10, 5, []byte{1}, []byte("ctx-2")); !took {
		t.Fatal("did not take a chunk from want")
	}
	if ok, _ := repo.StreamDelivered(ctx, task.TaskID, 1, 15, t0); !ok {
		t.Fatal("delivered: not ours")
	}
	b, _ := repo.StreamAttach(ctx, task.TaskID, "r2", 0, t0)
	if b.Stream.Gen != 2 || b.Stream.Want != 0 || len(b.Stream.SHA256) != 1 {
		t.Fatalf("second: %+v", b.Stream)
	}
	if ok, _ := repo.StreamDelivered(ctx, task.TaskID, 1, 20, t0); ok {
		t.Fatal("the first downloader still counts")
	}
	if err := repo.StreamDetach(ctx, task.TaskID, 2, t0); err != nil {
		t.Fatal(err)
	}
	active, _ := repo.ActiveStreams(ctx, session)
	idle, _ := repo.IdleStreams(ctx, t0.Add(time.Second))
	if len(active) != 1 || len(idle) != 1 || active[0].Stream.Reader != "" {
		t.Fatalf("active %d, idle %d", len(active), len(idle))
	}
}

// A stream core sends: an uploader takes it (a new generation, from where
// it is), the size is said once, bytes are taken only from where it is and
// for the generation now, and an uploader gone is idle.
func TestIntegrationMinionUploadStreams(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("task indexes: %v", err)
	}
	session := uuid.New()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	task := &models.MinionTask{TaskID: uuid.New(), OperationID: uuid.New(), SessionID: session, Command: "stream_upload",
		Result: protocol.ResultFileUpload, State: models.MinionTaskSent, QueuedAt: t0,
		Upload: &models.MinionTaskUpload{Name: "big.iso", Xfer: []byte("0123456789abcdef"), Stream: true, IdleSince: &t0}}
	if err := repo.Insert(ctx, task); err != nil {
		t.Fatal(err)
	}
	a, err := repo.UploadAttach(ctx, task.TaskID, "u1", t0)
	if err != nil || a.Upload.Gen != 1 || a.Upload.Uploader != "u1" || a.Upload.IdleSince != nil || a.Upload.From != 0 {
		t.Fatalf("attach: %+v %v", a.Upload, err)
	}
	s1, _ := repo.UploadSize(ctx, task.TaskID, 100)
	s2, _ := repo.UploadSize(ctx, task.TaskID, 5)
	if !s1.Upload.Sized || s2.Upload.Size != 100 {
		t.Fatalf("size: %+v", s2.Upload)
	}
	if ok, _ := repo.UploadReceived(ctx, task.TaskID, 1, 10, 5, []byte{1}, nil, t0); ok {
		t.Fatal("took bytes from elsewhere")
	}
	if ok, err := repo.UploadReceived(ctx, task.TaskID, 1, 0, 40, []byte{1}, nil, t0); !ok || err != nil {
		t.Fatalf("did not take bytes from 0: %v", err)
	}
	b, _ := repo.UploadAttach(ctx, task.TaskID, "u2", t0)
	if b.Upload.Gen != 2 || b.Upload.From != 40 {
		t.Fatalf("second: %+v", b.Upload)
	}
	if ok, _ := repo.UploadReceived(ctx, task.TaskID, 1, 40, 5, nil, nil, t0); ok {
		t.Fatal("the first uploader still counts")
	}
	if ok, _ := repo.UploadReceived(ctx, task.TaskID, 2, 40, 60, []byte{2}, []byte{9}, t0); !ok {
		t.Fatal("the second uploader's bytes")
	}
	if err := repo.UploadDetach(ctx, task.TaskID, 2, t0); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindByTaskID(ctx, task.TaskID)
	if got.Upload.Received != 100 || len(got.Upload.SHA256) != 1 || got.Upload.Uploader != "" {
		t.Fatalf("after: %+v", got.Upload)
	}
	active, _ := repo.ActiveStreams(ctx, session)
	idle, _ := repo.IdleStreams(ctx, t0.Add(time.Second))
	if len(active) != 1 || len(idle) != 1 {
		t.Fatalf("active %d, idle %d", len(active), len(idle))
	}
}

// A walk's progress, whose every part says it whole, is kept on the task:
// the newest by seq (a late part does not take it back), out of the parts
// and the budget; parts with listings alone count, but not as data. Output
// is read from the parts that have it.
func TestIntegrationMinionTaskLatestData(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session, t0 := uuid.New(), time.Now().UTC().Truncate(time.Millisecond)
	id := uuid.New()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, OperationID: uuid.New(), SessionID: session, Command: "walk",
		Result: protocol.ResultDirWalk, State: models.MinionTaskSent, QueuedAt: t0}); err != nil {
		t.Fatal(err)
	}
	add := func(r MinionTaskResult) *models.MinionTask {
		t.Helper()
		r.At, r.Check, r.Latest = t0, taskdata.Check, taskdata.Latest
		task, _, err := repo.AddResult(ctx, session, id, r)
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	walk := func(folders uint64) []byte { return cborData(t, protocol.DirWalk{Root: "/home", Folders: folders}) }

	add(MinionTaskResult{Seq: 0, Out: []byte("walking\n")}) // output only
	add(MinionTaskResult{Seq: 1})                           // listings alone
	add(MinionTaskResult{Seq: 3, Data: walk(30)})
	task := add(MinionTaskResult{Seq: 2, Data: walk(20)}) // late: older
	if task.Parts != 4 || task.DataParts != 2 || task.LatestDataSeq == nil || *task.LatestDataSeq != 3 {
		t.Fatalf("parts %d, data parts %d, latest seq %v", task.Parts, task.DataParts, task.LatestDataSeq)
	}
	if task.DataSize != int64(len(walk(30))) {
		t.Fatalf("data size %d, want the newest's %d", task.DataSize, len(walk(30)))
	}
	joined, err := taskdata.Join(*task, nil)
	if err != nil || joined.(map[string]any)["folders"] != taskdata.Value(uint64(30)) {
		t.Fatalf("the data: %v %v", joined, err)
	}
	parts, err := repo.Parts(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range parts {
		if len(p.DataCBOR) > 0 {
			t.Fatalf("part %d kept its data", p.Seq)
		}
	}
	out, err := repo.OutParts(ctx, id)
	if err != nil || len(out) != 1 || out[0].Seq != 0 || string(out[0].Out) != "walking\n" {
		t.Fatalf("output parts: %+v %v", out, err)
	}
}

// Core's own commands (a connect waiting for its dial, a max_tasks for the
// minion's word) run in core: they take none of the minion's room; the
// open ones of a command are found by it.
func TestIntegrationMinionTasksCoreCommands(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session := uuid.New()
	now := time.Now().UTC().Truncate(time.Millisecond)
	insert := func(command, state string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, OperationID: uuid.New(), SessionID: session, Command: command,
			IssuedBy: uuid.New(), State: state, QueuedAt: now, AckedAt: &now, StartedAt: &now}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	insert("shell", models.MinionTaskRunning)
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: uuid.New(), OperationID: uuid.New(), SessionID: session, Command: "tunnel",
		Action: protocol.ActionTunnel, IssuedBy: uuid.New(), State: models.MinionTaskRunning, QueuedAt: now, AckedAt: &now, StartedAt: &now}); err != nil {
		t.Fatal(err)
	}
	open := insert(protocol.CommandMaxTasks, models.MinionTaskRunning)
	insert(protocol.CommandConnect, models.MinionTaskRunning)
	insert(protocol.CommandMaxTasks, models.MinionTaskDone)
	if n, err := repo.CountRunning(ctx, session); err != nil || n != 2 {
		t.Fatalf("running: %d %v", n, err)
	}
	// A tunnel holds no place in max_tasks.
	if n, err := repo.CountSlots(ctx, session); err != nil || n != 1 {
		t.Fatalf("holding a place: %d %v", n, err)
	}
	if n, err := repo.CountTunnels(ctx, session); err != nil || n != 1 {
		t.Fatalf("tunnels: %d %v", n, err)
	}
	if got, err := repo.OpenOfCommand(ctx, session, protocol.CommandMaxTasks); err != nil || len(got) != 1 || got[0].TaskID != open {
		t.Fatalf("open max_tasks: %+v %v", got, err)
	}
}

// A table's later part is checked against its first part's columns as it
// comes, the first part read from the store; one that comes before the
// first part is checked alone.
func TestIntegrationMinionTaskTable(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session, t0 := uuid.New(), time.Now().UTC().Truncate(time.Millisecond)
	cols := []protocol.TableColumn{{Key: "name", Type: protocol.FieldString}, {Key: "size", Type: protocol.FieldBytes}}
	task := func() uuid.UUID {
		id := uuid.New()
		if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, OperationID: uuid.New(), SessionID: session, Command: "accounts",
			Result: protocol.ResultTable, State: models.MinionTaskSent, QueuedAt: t0}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	add := func(id uuid.UUID, seq uint64, tb protocol.Table) *models.MinionTask {
		t.Helper()
		after, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: seq, At: t0, Check: taskdata.Check, Data: cborData(t, tb)})
		if err != nil {
			t.Fatal(err)
		}
		return after
	}

	id := task()
	add(id, 0, protocol.Table{Columns: cols, Rows: [][]any{{"ann", uint64(1)}}})
	if after := add(id, 1, protocol.Table{Rows: [][]any{{"bob", uint64(2)}}}); after.DataProblem != "" {
		t.Fatalf("a part that fits: %q", after.DataProblem)
	}
	after := add(id, 2, protocol.Table{Rows: [][]any{{"carl", "big"}}})
	if !strings.Contains(after.DataProblem, "part 2") || !strings.Contains(after.DataProblem, `column "size"`) {
		t.Fatalf("a part that does not fit its columns: %q", after.DataProblem)
	}

	// Its first part not come yet: checked alone, then the first part.
	early := task()
	if after := add(early, 1, protocol.Table{Rows: [][]any{{"x", "y"}}}); after.DataProblem != "" {
		t.Fatalf("a part before the first: %q", after.DataProblem)
	}
	if after := add(early, 0, protocol.Table{Columns: cols}); after.DataProblem != "" {
		t.Fatalf("the first part, late: %q", after.DataProblem)
	}
}
