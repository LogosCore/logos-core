package regbrowser

import (
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
)

func TestKeyAndAncestors(t *testing.T) {
	entry, chain, err := keyAndAncestors(`HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Windows`)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Hive != "HKLM" || entry.Path != `HKLM\SOFTWARE\Microsoft\Windows` || entry.Parent != `HKLM\SOFTWARE\Microsoft` {
		t.Fatalf("entry: %+v", entry)
	}
	if len(chain) != 3 || chain[0].Path != "HKLM" || chain[1].Path != `HKLM\SOFTWARE` || chain[2].Path != `HKLM\SOFTWARE\Microsoft` {
		t.Fatalf("chain: %+v", chain)
	}
}

func TestEffectiveUser(t *testing.T) {
	s := &models.MinionSession{Hello: models.MinionHello{User: `CORP\alice`}}
	if got := EffectiveUser(nil, s); got != `CORP\alice` {
		t.Fatalf("hello user: %q", got)
	}
	s.Acting = &models.MinionIdentity{User: `NT AUTHORITY\SYSTEM`}
	if got := EffectiveUser(nil, s); got != `NT AUTHORITY\SYSTEM` {
		t.Fatalf("acting user: %q", got)
	}
	task := &models.MinionTask{As: &models.MinionIdentity{User: `CORP\bob`}}
	if got := EffectiveUser(task, s); got != `CORP\bob` {
		t.Fatalf("task.As user: %q", got)
	}
}
