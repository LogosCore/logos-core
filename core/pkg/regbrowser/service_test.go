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

func TestResolveTargetUser(t *testing.T) {
	taskWithArg := &models.MinionTask{Args: map[string]any{"user": `CORP\alice`}}
	if u, sid := resolveTargetUser(taskWithArg, `NT AUTHORITY\SYSTEM`, `CORP\bob`, "S-1-5-21-1002"); u != `CORP\bob` || sid != "S-1-5-21-1002" {
		t.Fatalf("piece user+sid should win: got (%q, %q)", u, sid)
	}
	if u, sid := resolveTargetUser(taskWithArg, `NT AUTHORITY\SYSTEM`, "", ""); u != `CORP\alice` || sid != "" {
		t.Fatalf("task.Args.user should win over fallback: got (%q, %q)", u, sid)
	}
	if u, sid := resolveTargetUser(&models.MinionTask{}, `NT AUTHORITY\SYSTEM`, "", ""); u != `NT AUTHORITY\SYSTEM` || sid != "" {
		t.Fatalf("fallback user expected: got (%q, %q)", u, sid)
	}
}
