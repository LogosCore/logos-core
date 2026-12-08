package lifecycle

import (
	"context"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/modulegate"
)

// Every registration gives the instance a new link secret, which core keeps
// only as a hash, with the one before: a link the module opens as it
// registers again may carry that one.
func TestHandleRegister_LinkSecret(t *testing.T) {
	svc, repo, _ := newTestService()
	register := func() string {
		t.Helper()
		out, err := svc.HandleRegister(context.Background(), envFor(t, OpRegister, registerRequest{
			ModuleType: "channel", ModuleName: "http", Instance: "http-1", Version: "1", RPCQueue: "logos.channel.rpc.http-1",
		}))
		if err != nil {
			t.Fatal(err)
		}
		return out.(registerReply).LinkSecret
	}
	first := register()
	row := repo.rows["http-1"]
	if len(first) < 40 || len(row.LinkSecretHashes) != 1 || row.LinkSecretHashes[0] != modulegate.HashLinkSecret(first) {
		t.Fatalf("first: secret %q, hashes %v", first, row.LinkSecretHashes)
	}
	second := register()
	row = repo.rows["http-1"]
	if second == first || len(row.LinkSecretHashes) != 2 ||
		row.LinkSecretHashes[0] != modulegate.HashLinkSecret(second) || row.LinkSecretHashes[1] != modulegate.HashLinkSecret(first) {
		t.Fatalf("second: hashes %v", row.LinkSecretHashes)
	}
	third := register()
	row = repo.rows["http-1"]
	reg := modulegate.Registration{SecretHashes: row.LinkSecretHashes}
	if !reg.Admits(third) || !reg.Admits(second) || reg.Admits(first) {
		t.Fatalf("after three registrations: hashes %v", row.LinkSecretHashes)
	}
}
