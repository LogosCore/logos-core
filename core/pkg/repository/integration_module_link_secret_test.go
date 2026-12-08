package repository

import (
	"reflect"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
)

// A registration's link secret hashes are kept, a registration again
// replacing them (a takeover updates in place).
func TestIntegrationModuleLinkSecretHashes(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewModuleRegistryRepository(db)
	reg := func(hashes ...string) *models.Module {
		return &models.Module{Type: "channel", Name: "http", Instance: "http-1", Version: "1", RPCQueue: "q", LinkSecretHashes: hashes}
	}
	if err := repo.Upsert(ctx, reg("a")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Upsert(ctx, reg("b", "a")); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindByInstance(ctx, "http-1")
	if err != nil || !reflect.DeepEqual(got.LinkSecretHashes, []string{"b", "a"}) {
		t.Fatalf("hashes %v: %v", got.LinkSecretHashes, err)
	}
}
