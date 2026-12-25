package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// An operation's recordings page the latest first, ties on the start by id,
// without a row twice or one missed, narrowed by session, front and since.
func TestIntegrationRecordingsInOperation(t *testing.T) {
	db := integrationDB(t)
	repo := NewRecordingRepository(db)
	ctx := context.Background()
	op, other, sess := uuid.New(), uuid.New(), uuid.New()
	base := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	var all []uuid.UUID
	for i := range 7 {
		r := &models.Recording{RecordingID: uuid.New(), OperationID: op, Machine: "linux-machine-id:machine-a", SessionID: uuid.New(), Front: "rdp",
			StartedAt: base.Add(time.Duration(i/2) * time.Minute), State: models.RecordingStateSaved}
		if i == 1 {
			r.Machine = "linux-machine-id:machine-b"
		}
		if i%3 == 0 {
			r.SessionID, r.Front = sess, "terminal"
		}
		if err := repo.Insert(ctx, r); err != nil {
			t.Fatal(err)
		}
		all = append(all, r.RecordingID)
	}
	if err := repo.Insert(ctx, &models.Recording{RecordingID: uuid.New(), OperationID: other, StartedAt: base}); err != nil {
		t.Fatal(err)
	}

	seen := map[uuid.UUID]bool{}
	q := RecordingQuery{OperationID: op}
	var last time.Time
	for page := 0; page < 10; page++ {
		recs, err := repo.ListInOperation(ctx, q, 3)
		if err != nil {
			t.Fatal(err)
		}
		if len(recs) == 0 {
			break
		}
		for _, r := range recs {
			if seen[r.RecordingID] {
				t.Fatalf("%s twice", r.RecordingID)
			}
			if !last.IsZero() && r.StartedAt.After(last) {
				t.Fatalf("not the latest first: %s after %s", r.StartedAt, last)
			}
			seen[r.RecordingID], last = true, r.StartedAt
		}
		end := recs[len(recs)-1]
		at := end.StartedAt
		q.AfterAt, q.AfterID = &at, end.RecordingID
	}
	if len(seen) != len(all) {
		t.Fatalf("saw %d of %d", len(seen), len(all))
	}

	recs, err := repo.ListInOperation(ctx, RecordingQuery{OperationID: op, SessionID: &sess, Front: "terminal"}, 10)
	if err != nil || len(recs) != 3 {
		t.Fatalf("a session's terminals: %d %v", len(recs), err)
	}
	machine := "linux-machine-id:machine-a"
	recs, err = repo.ListInOperation(ctx, RecordingQuery{OperationID: op, Machine: &machine}, 10)
	if err != nil || len(recs) != 6 {
		t.Fatalf("a machine's recordings: %d %v", len(recs), err)
	}
	recs, err = repo.ListInOperation(ctx, RecordingQuery{OperationID: op, Machine: &machine, SessionID: &sess}, 10)
	if err != nil || len(recs) != 3 {
		t.Fatalf("a session of the machine's recordings: %d %v", len(recs), err)
	}
	since := base.Add(2 * time.Minute)
	recs, err = repo.ListInOperation(ctx, RecordingQuery{OperationID: op, Since: &since}, 10)
	if err != nil || len(recs) != 3 {
		t.Fatalf("since: %d %v", len(recs), err)
	}
}

func TestIntegrationRecordingMachineBackfill(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	repo := NewRecordingRepository(db)
	sessions := NewMinionSessionRepository(db)
	op, stableID, missingID := uuid.New(), uuid.New(), uuid.New()
	stable := &models.MinionSession{SessionID: stableID, OperationID: op, Hello: models.MinionHello{MachineID: "linux-machine-id:machine-a"}}
	if err := sessions.Insert(ctx, stable); err != nil {
		t.Fatal(err)
	}
	for _, sessionID := range []uuid.UUID{stableID, missingID} {
		if err := repo.Insert(ctx, &models.Recording{RecordingID: uuid.New(), OperationID: op, SessionID: sessionID, StartedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := repo.BackfillMachines(ctx, sessions)
	if err != nil || n != 2 {
		t.Fatalf("backfilled %d recordings, %v", n, err)
	}
	if n, err = repo.BackfillMachines(ctx, sessions); err != nil || n != 0 {
		t.Fatalf("second backfill = %d, %v", n, err)
	}
	for sessionID, want := range map[uuid.UUID]string{
		stableID:  "linux-machine-id:machine-a",
		missingID: "session:" + missingID.String(),
	} {
		machine := want
		recs, err := repo.ListInOperation(ctx, RecordingQuery{OperationID: op, Machine: &machine}, 10)
		if err != nil || len(recs) != 1 || recs[0].SessionID != sessionID || recs[0].Machine != want {
			t.Fatalf("backfilled recording for %s: %+v, %v", sessionID, recs, err)
		}
	}
}
