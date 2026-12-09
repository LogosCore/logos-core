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
	hosts := NewHostRepository(db)
	ctx := context.Background()
	op := uuid.New()
	a := &models.Host{HostID: uuid.New(), OperationID: op, Hostname: "a"}
	b := &models.Host{HostID: uuid.New(), OperationID: op, Hostname: "b"}
	for _, h := range []*models.Host{a, b} {
		if err := hosts.Create(ctx, h); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(20 * time.Millisecond)
	since := time.Now().UTC()
	if err := hosts.Update(ctx, b, map[string]interface{}{"hostname": "b2"}); err != nil {
		t.Fatal(err)
	}
	n, err := hosts.CountByOperationID(ctx, op, HostFilter{UpdatedSince: &since})
	if err != nil || n != 1 {
		t.Fatalf("changed since: %d %v", n, err)
	}
	if n, _ := hosts.CountByOperationID(ctx, op, HostFilter{}); n != 2 {
		t.Fatalf("without: %d", n)
	}
}
