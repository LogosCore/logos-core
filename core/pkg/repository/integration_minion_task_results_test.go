package repository

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
)

// Two parts of one task taken at once, its done part and one before: the
// task ends as its done part says, never opened again by the other.
func TestIntegrationResultPartsAtOnce(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session, at := uuid.New(), time.Now().UTC()
	ok := true
	for range 30 {
		id := uuid.New()
		if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, SessionID: session, Command: "shell", State: models.MinionTaskSent,
			QueuedAt: at}); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _, _ = repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 0, Out: []byte("a"), At: at})
		}()
		go func() {
			defer wg.Done()
			_, _, _ = repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 1, Done: true, OK: &ok, Out: []byte("b"), At: at})
		}()
		wg.Wait()
		task, err := repo.FindByTaskID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if task.State != models.MinionTaskDone {
			t.Fatalf("a part taken with the done part left the task %s", task.State)
		}
	}
}

// A part kept whose task update failed (pending) is taken when it comes
// again, once.
func TestIntegrationResultPartPending(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db).(*minionTaskRepository)
	session, id, at := uuid.New(), uuid.New(), time.Now().UTC()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, SessionID: session, Command: "shell", State: models.MinionTaskSent,
		QueuedAt: at}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.parts.InsertOne(ctx, &models.MinionTaskPart{TaskID: id, Seq: 0, Out: []byte("hi"), At: at, Pending: true}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 0, Out: []byte("hi"), At: at}); err != nil {
			t.Fatal(err)
		}
	}
	task, _ := repo.FindByTaskID(ctx, id)
	if task.State != models.MinionTaskRunning || task.OutSize != 2 || task.Parts != 1 {
		t.Fatalf("the pending part again: %s, %d bytes, %d parts", task.State, task.OutSize, task.Parts)
	}
	var part models.MinionTaskPart
	if err := repo.parts.Find(ctx, bson.M{"task_id": id, "seq": uint64(0)}).One(&part); err != nil || part.Pending {
		t.Fatalf("the part still pending: %v", err)
	}
}

// A task core ended on its own word (its minion said it does not have it)
// still takes the done part the minion sends after.
func TestIntegrationDonePartAfterCoresEnd(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db)
	session, id, at := uuid.New(), uuid.New(), time.Now().UTC()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, SessionID: session, Command: "shell", State: models.MinionTaskRunning,
		QueuedAt: at}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.EndUnknown(ctx, session, id, "the minion does not have the task", at); err != nil {
		t.Fatal(err)
	}
	ok := true
	task, fresh, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 0, Done: true, OK: &ok, Out: []byte("root\n"), At: at})
	if err != nil || !fresh {
		t.Fatalf("the done part: %v", err)
	}
	if task.State != models.MinionTaskDone || task.OutSize != 5 || task.EndedByCore {
		t.Fatalf("after the done part: %s, %d bytes, ended by core %v", task.State, task.OutSize, task.EndedByCore)
	}
}

// A result that says itself whole in every part keeps the newest whole one
// when the budget cuts a later part's data; parts that keep nothing past
// the budget are not kept.
func TestIntegrationResultBudget(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionTaskRepository(db).(*minionTaskRepository)
	session, id, at := uuid.New(), uuid.New(), time.Now().UTC()
	if err := repo.Insert(ctx, &models.MinionTask{TaskID: id, SessionID: session, Command: "walk", State: models.MinionTaskSent,
		QueuedAt: at}); err != nil {
		t.Fatal(err)
	}
	latest := func(string) bool { return true }
	if _, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 0, Data: []byte{0xa1, 0x01, 0x01}, Latest: latest, At: at}); err != nil {
		t.Fatal(err)
	}
	big := []byte(strings.Repeat("x", models.MaxMinionTaskOutput))
	if _, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 1, Out: big, At: at}); err != nil {
		t.Fatal(err)
	}
	huge := append([]byte{0xa1, 0x01, 0x5a, 0x00, 0x10, 0x00, 0x00}, make([]byte, 1<<20)...)
	if _, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: 2, Data: huge, Latest: latest, At: at}); err != nil {
		t.Fatal(err)
	}
	for seq := uint64(3); seq < 13; seq++ {
		if _, _, err := repo.AddResult(ctx, session, id, MinionTaskResult{Seq: seq, Out: []byte("more"), At: at}); err != nil {
			t.Fatal(err)
		}
	}
	task, _ := repo.FindByTaskID(ctx, id)
	if len(task.LatestData) != 3 || !task.DataTruncated || !task.OutTruncated {
		t.Fatalf("latest %d bytes, truncated data %v out %v", len(task.LatestData), task.DataTruncated, task.OutTruncated)
	}
	n, err := repo.parts.Find(ctx, bson.M{"task_id": id}).Count()
	if err != nil || n > 3 {
		t.Fatalf("%d parts kept past the budget: %v", n, err)
	}
}

// A check-in racing its session's close leaves the closed session's purge.
func TestIntegrationCheckInAfterClose(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewMinionSessionRepository(db)
	id, at := uuid.New(), time.Now().UTC()
	if err := repo.Insert(ctx, &models.MinionSession{SessionID: id, OperationID: uuid.New(), CreatedAt: at}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Close(ctx, id, "deleted", at); err != nil {
		t.Fatal(err)
	}
	if err := repo.CheckIn(ctx, id, MinionSessionCheckIn{At: at, Peer: "10.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	s, _ := repo.FindBySessionID(ctx, id)
	if s.PurgeAt == nil {
		t.Fatal("a check-in took the closed session's purge away")
	}
}
