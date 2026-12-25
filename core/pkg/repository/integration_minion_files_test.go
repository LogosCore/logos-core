package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// A file a minion sends: one per (session, xfer); taken in order, a chunk
// raced or sent again not advancing it; idle ones found; a task's latest.
func TestIntegrationMinionFiles(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	session, task, op := uuid.New(), uuid.New(), uuid.New()
	xfer := []byte("0123456789abcdef")
	f := &models.MinionFile{FileID: uuid.New(), OperationID: op, SessionID: session, TaskID: task, Xfer: xfer,
		Name: "/etc/hosts", Total: 10, State: models.MinionFileReceiving, LastChunkAt: t0}
	if err := repo.Insert(ctx, f); err != nil {
		t.Fatal(err)
	}
	again := *f
	again.FileID = uuid.New()
	if err := repo.Insert(ctx, &again); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("a second transfer with the xfer: %v", err)
	}
	if got, err := repo.FindByXfer(ctx, session, xfer); err != nil || got.FileID != f.FileID {
		t.Fatalf("by xfer: %v %v", got, err)
	}

	after, err := repo.Advance(ctx, f.FileID, 0, 4, t0, nil)
	if err != nil || after.Received != 4 {
		t.Fatalf("advance: %+v %v", after, err)
	}
	if _, err := repo.Advance(ctx, f.FileID, 0, 4, t0, nil); !IsNotFound(err) {
		t.Fatalf("the same chunk again: %v", err)
	}

	// Idle: no chunk since before.
	if idle, _ := repo.Idle(ctx, t0.Add(time.Minute)); len(idle) != 1 {
		t.Fatalf("idle: %d", len(idle))
	}
	if idle, _ := repo.Idle(ctx, t0.Add(-time.Minute)); len(idle) != 0 {
		t.Fatalf("not idle yet: %d", len(idle))
	}

	moved, err := repo.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, models.MinionFileJoining, bson.M{"sha256": make([]byte, 32)})
	if err != nil || moved.State != models.MinionFileJoining || len(moved.SHA256) != 32 {
		t.Fatalf("move: %+v %v", moved, err)
	}
	if _, err := repo.Advance(ctx, f.FileID, 4, 6, t0, nil); !IsNotFound(err) {
		t.Fatalf("a chunk once joining: %v", err)
	}
	if _, err := repo.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, models.MinionFileFailed, nil); !IsNotFound(err) {
		t.Fatalf("a move from a state it is not in: %v", err)
	}
	if got, err := repo.FindByTask(ctx, task); err != nil || got.FileID != f.FileID {
		t.Fatalf("by task: %v %v", got, err)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, f.FileID); !IsNotFound(err) {
		t.Fatalf("after delete: %v", err)
	}
}

// A capped file's chunk sets its bucket and the ack core owes with it; the
// session's capped files still coming are found; an ack that went is owed
// no more.
func TestIntegrationMinionFilePace(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	op, session := uuid.New(), uuid.New()
	f := &models.MinionFile{FileID: uuid.New(), OperationID: op, SessionID: session, TaskID: uuid.New(), Xfer: []byte("a-capped-xfer-01"),
		Name: "/a", Total: 10, State: models.MinionFileReceiving, LastChunkAt: t0, MaxRate: 1024}
	if err := repo.Insert(ctx, f); err != nil {
		t.Fatal(err)
	}
	full, due := t0.Add(4*time.Second), t0.Add(time.Second)
	after, err := repo.Advance(ctx, f.FileID, 0, 4, t0, bson.M{"pace_full_at": full, "pace_due_at": due, "ctx": []byte("where it is")})
	if err != nil || after.Received != 4 || after.PaceFullAt == nil || !after.PaceFullAt.Equal(full) ||
		after.PaceDueAt == nil || !after.PaceDueAt.Equal(due) || string(after.Ctx) != "where it is" {
		t.Fatalf("advance: %+v %v", after, err)
	}
	// A chunk that sets nothing of it leaves what is there.
	if after, err = repo.Advance(ctx, f.FileID, 4, 2, t0, nil); err != nil || after.PaceDueAt == nil || !after.PaceDueAt.Equal(due) {
		t.Fatalf("a plain advance: %+v %v", after, err)
	}
	capped, err := repo.CappedReceiving(ctx, session)
	if err != nil || len(capped) != 1 || capped[0].FileID != f.FileID {
		t.Fatalf("the session's capped: %v %v", capped, err)
	}
	if err := repo.AckWent(ctx, f.FileID); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.FindByID(ctx, f.FileID); err != nil || got.PaceDueAt != nil || got.Ctx != nil || got.PaceFullAt == nil {
		t.Fatalf("after the ack went: %+v %v", got, err)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
}

// An operation's files of a kind, a page at a time, newest first: the
// cursor's own second shared by two files splits them by id; another kind
// and another operation's are not on the page. Update sets a file's fields
// whatever its state.
func TestIntegrationMinionFilesByKind(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	op := uuid.New()
	insert := func(op uuid.UUID, kind string, at time.Time) *models.MinionFile {
		t.Helper()
		f := &models.MinionFile{FileID: uuid.New(), Kind: kind, OperationID: op, SessionID: uuid.New(), TaskID: uuid.New(),
			Xfer: []byte(uuid.NewString()[:16]), Name: "screen.png", Total: 10, State: models.MinionFileComplete, LastChunkAt: at}
		f.CreateAt = at
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	oldest := insert(op, models.MinionFileKindScreenshot, t0)
	a := insert(op, models.MinionFileKindScreenshot, t0.Add(time.Second))
	b := insert(op, models.MinionFileKindScreenshot, t0.Add(time.Second))
	insert(op, "", t0.Add(time.Hour))                                      // a download
	insert(uuid.New(), models.MinionFileKindScreenshot, t0.Add(time.Hour)) // another operation's
	newer, older := a, b
	if a.FileID.String() < b.FileID.String() {
		newer, older = b, a
	}

	page, err := repo.ListByKind(ctx, op, models.MinionFileKindScreenshot, nil, 2)
	if err != nil || len(page) != 2 || page[0].FileID != newer.FileID || page[1].FileID != older.FileID {
		t.Fatalf("first page: %v %v", page, err)
	}
	cursor := &MinionFileCursor{CreateAt: page[1].CreateAt, FileID: page[1].FileID}
	rest, err := repo.ListByKind(ctx, op, models.MinionFileKindScreenshot, cursor, 2)
	if err != nil || len(rest) != 1 || rest[0].FileID != oldest.FileID {
		t.Fatalf("after the cursor: %v %v", rest, err)
	}

	after, err := repo.Update(ctx, oldest.FileID, bson.M{"width": int64(1920), "height": int64(1080), "thumb": true})
	if err != nil || after.Width != 1920 || after.Height != 1080 || !after.Thumb || after.State != models.MinionFileComplete {
		t.Fatalf("update: %+v %v", after, err)
	}
	if _, err := repo.Update(ctx, uuid.New(), bson.M{"thumb": true}); !IsNotFound(err) {
		t.Fatalf("update of no file: %v", err)
	}
}

// A session's files of a kind within its operation, newest first, with the
// same cursor ordering as the operation-wide list.
func TestIntegrationMinionFilesBySessionKind(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	op, session := uuid.New(), uuid.New()
	insert := func(op, session uuid.UUID, kind string, at time.Time) *models.MinionFile {
		t.Helper()
		f := &models.MinionFile{FileID: uuid.New(), Kind: kind, OperationID: op, SessionID: session, TaskID: uuid.New(),
			Xfer: []byte(uuid.NewString()[:16]), Name: "screen.png", Total: 10, State: models.MinionFileComplete, LastChunkAt: at}
		f.CreateAt = at
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	oldest := insert(op, session, models.MinionFileKindScreenshot, t0)
	a := insert(op, session, models.MinionFileKindScreenshot, t0.Add(time.Second))
	b := insert(op, session, models.MinionFileKindScreenshot, t0.Add(time.Second))
	insert(op, uuid.New(), models.MinionFileKindScreenshot, t0.Add(time.Hour))
	insert(op, session, models.MinionFileKindTask, t0.Add(time.Hour))
	insert(uuid.New(), session, models.MinionFileKindScreenshot, t0.Add(time.Hour))
	newer, older := a, b
	if a.FileID.String() < b.FileID.String() {
		newer, older = b, a
	}

	page, err := repo.ListBySessionKind(ctx, op, session, models.MinionFileKindScreenshot, nil, 2)
	if err != nil || len(page) != 2 || page[0].FileID != newer.FileID || page[1].FileID != older.FileID {
		t.Fatalf("first session page: %v %v", page, err)
	}
	cursor := &MinionFileCursor{CreateAt: page[1].CreateAt, FileID: page[1].FileID}
	rest, err := repo.ListBySessionKind(ctx, op, session, models.MinionFileKindScreenshot, cursor, 2)
	if err != nil || len(rest) != 1 || rest[0].FileID != oldest.FileID {
		t.Fatalf("after the session cursor: %v %v", rest, err)
	}
}

func TestIntegrationMinionFilesByMachineAndBackfill(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionFileRepository(db)
	sessions := NewMinionSessionRepository(db)
	op, firstID, secondID, missingID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for i, sessionID := range []uuid.UUID{firstID, secondID} {
		if err := sessions.Insert(ctx, &models.MinionSession{SessionID: sessionID, OperationID: op, Number: int64(i + 1),
			Hello: models.MinionHello{MachineID: "linux-machine-id:machine-a"}}); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(operationID, sessionID uuid.UUID, machine string) {
		t.Helper()
		file := &models.MinionFile{FileID: uuid.New(), OperationID: operationID, SessionID: sessionID, TaskID: uuid.New(),
			Kind: models.MinionFileKindScreenshot, Machine: machine, Xfer: []byte(uuid.NewString()[:16]), Name: "screen.png",
			Total: 10, State: models.MinionFileComplete, LastChunkAt: time.Now().UTC()}
		file.CreateAt = time.Now().UTC()
		if err := repo.Insert(ctx, file); err != nil {
			t.Fatal(err)
		}
	}
	insert(op, firstID, "")
	insert(op, secondID, "")
	insert(op, missingID, "")
	insert(uuid.New(), missingID, "linux-machine-id:machine-a")

	n, err := repo.BackfillScreenshotMachines(ctx, sessions)
	if err != nil || n != 3 {
		t.Fatalf("backfilled %d screenshots, %v", n, err)
	}
	if n, err = repo.BackfillScreenshotMachines(ctx, sessions); err != nil || n != 0 {
		t.Fatalf("second backfill = %d, %v", n, err)
	}
	machine := "linux-machine-id:machine-a"
	files, err := repo.ListByMachineKind(ctx, op, machine, models.MinionFileKindScreenshot, nil, nil, 10)
	if err != nil || len(files) != 2 {
		t.Fatalf("machine screenshots: %d, %v", len(files), err)
	}
	files, err = repo.ListByMachineKind(ctx, op, machine, models.MinionFileKindScreenshot, &secondID, nil, 10)
	if err != nil || len(files) != 1 || files[0].SessionID != secondID {
		t.Fatalf("session of machine screenshots: %+v, %v", files, err)
	}
	fallback := "session:" + missingID.String()
	files, err = repo.ListByMachineKind(ctx, op, fallback, models.MinionFileKindScreenshot, nil, nil, 10)
	if err != nil || len(files) != 1 || files[0].Machine != fallback {
		t.Fatalf("legacy private-machine screenshots: %+v, %v", files, err)
	}
}
