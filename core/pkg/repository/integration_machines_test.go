package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
)

func TestIntegrationMachineEnsureAndBackfill(t *testing.T) {
	db := integrationDB(t)
	machines := NewMachineRepository(db)
	sessions := NewMinionSessionRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("index setup failed: %v", err)
	}

	ctx := context.Background()
	op := uuid.New()

	// Multiple manual recon entries omit MachineKey without colliding on the partial unique index.
	for _, name := range []string{"recon-dc01", "recon-sql01"} {
		if err := machines.Create(ctx, &models.Machine{
			MachineID:   uuid.New(),
			OperationID: op,
			Hostname:    name,
			Interfaces:  []models.Interface{},
			Routes:      []models.Route{},
			Logins:      []models.Login{},
		}); err != nil {
			t.Fatalf("create manual machine %s: %v", name, err)
		}
	}

	// EnsureFromSession inserts once per (operation_id, machine_key) and preserves operator edits.
	s1 := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op,
		Number:      1,
		CreatedAt:   time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC),
		Hello:       models.MinionHello{Host: "WS-01", OS: "windows", MachineID: "win-machine-guid:aaaa"},
	}
	m1, created, err := machines.EnsureFromSession(ctx, s1)
	if err != nil || !created {
		t.Fatalf("first EnsureFromSession: created=%v err=%v", created, err)
	}
	if m1.Hostname != "WS-01" || m1.OS != "windows" || m1.MachineKey != "win-machine-guid:aaaa" {
		t.Fatalf("unexpected seeded machine: %+v", m1)
	}

	// Operator refines OS and description.
	if err := machines.Update(ctx, m1, map[string]interface{}{
		"os":          "Windows 11 23H2",
		"description": "Finance workstation",
	}); err != nil {
		t.Fatalf("update machine: %v", err)
	}

	// Second session on same machine_id finds existing row and leaves operator edits intact.
	s2 := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op,
		Number:      2,
		CreatedAt:   time.Date(2026, 5, 1, 11, 0, 0, 0, time.UTC),
		Hello:       models.MinionHello{Host: "WS-01-NEW", OS: "windows", MachineID: "win-machine-guid:aaaa"},
	}
	m2, created, err := machines.EnsureFromSession(ctx, s2)
	if err != nil || created {
		t.Fatalf("second EnsureFromSession: created=%v err=%v", created, err)
	}
	if m2.MachineID != m1.MachineID || m2.OS != "Windows 11 23H2" || m2.Description != "Finance workstation" {
		t.Fatalf("operator edits overwritten or wrong machine returned: %+v", m2)
	}

	// Seed minion_sessions directly and run BackfillFromSessions.
	s3 := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op,
		Number:      3,
		CreatedAt:   time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC),
		Hello:       models.MinionHello{Host: "SRV-LINUX", OS: "linux", MachineID: "linux-machine-id:bbbb"},
	}
	s4 := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: op,
		Number:      4,
		CreatedAt:   time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC),
		Hello:       models.MinionHello{Host: "EPHEM-BOX", OS: "linux", MachineID: "ephemeral:1234"},
	}
	deletedOpSess := models.MinionSession{
		SessionID:   uuid.New(),
		OperationID: uuid.New(),
		Number:      1,
		CreatedAt:   time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC),
		CloseReason: models.MinionSessionClosedOperationDeleted,
		Hello:       models.MinionHello{Host: "DEAD-OP", OS: "linux", MachineID: "linux-machine-id:dead"},
	}
	for _, sess := range []models.MinionSession{s1, s2, s3, s4, deletedOpSess} {
		sc := sess
		if err := sessions.Insert(ctx, &sc); err != nil {
			t.Fatalf("insert session: %v", err)
		}
	}

	backfilled, err := machines.BackfillFromSessions(ctx)
	if err != nil {
		t.Fatalf("BackfillFromSessions: %v", err)
	}
	if backfilled != 2 { // s3 + s4 (s1/s2 already ensured, deletedOpSess skipped)
		t.Fatalf("backfilled = %d, want 2", backfilled)
	}

	// Second backfill pass is a no-op.
	if again, err := machines.BackfillFromSessions(ctx); err != nil || again != 0 {
		t.Fatalf("second BackfillFromSessions = %d, %v, want 0, nil", again, err)
	}

	// DropLegacyHosts drops legacy "hosts" collection cleanly and is idempotent.
	if _, err := db.Collection("hosts").InsertOne(ctx, bson.M{"hostname": "legacy"}); err != nil {
		t.Fatalf("insert legacy host: %v", err)
	}
	if err := machines.DropLegacyHosts(ctx); err != nil {
		t.Fatalf("DropLegacyHosts: %v", err)
	}
	if n, err := db.Collection("hosts").Count(ctx, bson.M{}); err != nil || n != 0 {
		t.Fatalf("legacy hosts count after drop = %d, %v", n, err)
	}
	if err := machines.DropLegacyHosts(ctx); err != nil {
		t.Fatalf("second DropLegacyHosts (already gone): %v", err)
	}
}
