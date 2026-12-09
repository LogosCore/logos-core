package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// An update that names the rev it read writes only a row still at that rev;
// a row another write moved past it is left as it is, a CONFLICT. An update
// without one writes whatever the rev (last writer wins, as before).
func TestIntegrationExpectedRev(t *testing.T) {
	db := integrationDB(t)
	hosts := NewHostRepository(db)
	ctx := context.Background()
	h := &models.Host{HostID: uuid.New(), OperationID: uuid.New(), Hostname: "web01"}
	if err := hosts.Create(ctx, h); err != nil {
		t.Fatal(err)
	}
	// Created at rev 1: expected 1 writes, moving it to 2.
	if err := hosts.Update(WithExpectedRev(ctx, 1), h, map[string]interface{}{"hostname": "web02"}); err != nil {
		t.Fatalf("at its rev: %v", err)
	}
	// Another client read it at 1 too: its write is refused.
	err := hosts.Update(WithExpectedRev(ctx, 1), h, map[string]interface{}{"hostname": "web03"})
	if code, _, _ := apierr.Classify(err); code != apierr.CodeConflict {
		t.Fatalf("past its rev: %v", err)
	}
	got, _ := hosts.FindByID(ctx, h.HostID)
	if got.Hostname != "web02" || got.Rev != 2 {
		t.Fatalf("after the refused write: %q rev %d", got.Hostname, got.Rev)
	}
	if err := hosts.Update(WithExpectedRev(ctx, 2), h, map[string]interface{}{"hostname": "web04"}); err != nil {
		t.Fatalf("at rev 2: %v", err)
	}
	if err := hosts.Update(ctx, h, map[string]interface{}{"hostname": "web05"}); err != nil {
		t.Fatalf("no rev named: %v", err)
	}
	got, _ = hosts.FindByID(ctx, h.HostID)
	if got.Hostname != "web05" || got.Rev != 4 {
		t.Fatalf("at the end: %q rev %d", got.Hostname, got.Rev)
	}
}
