package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// updatedSince keeps the rows made or changed at or after its time: an
// update moves a row into the feed, the rest stay out.
func TestIntegrationUpdatedSince(t *testing.T) {
	db := integrationDB(t)
	machines := NewMachineRepository(db)
	ctx := context.Background()
	op := uuid.New()
	a := &models.Machine{MachineID: uuid.New(), OperationID: op, Hostname: "a"}
	b := &models.Machine{MachineID: uuid.New(), OperationID: op, Hostname: "b"}
	for _, m := range []*models.Machine{a, b} {
		if err := machines.Create(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(20 * time.Millisecond)
	since := time.Now().UTC()
	if err := machines.Update(ctx, b, map[string]interface{}{"hostname": "b2"}); err != nil {
		t.Fatal(err)
	}
	n, err := machines.CountByOperationID(ctx, op, MachineFilter{UpdatedSince: &since})
	if err != nil || n != 1 {
		t.Fatalf("changed since: %d %v", n, err)
	}
	if n, _ := machines.CountByOperationID(ctx, op, MachineFilter{}); n != 2 {
		t.Fatalf("without: %d", n)
	}
}
