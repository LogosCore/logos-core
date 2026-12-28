package filebrowser

import (
	"regexp"
	"testing"
)

func TestEntryAt(t *testing.T) {
	for _, tc := range []struct{ path, sep, parent, name, key string }{
		{"/", "/", "", "/", "/"},
		{"/home", "/", "/", "home", "/home"},
		{"/home/user/", "/", "/home", "user", "/home/user"},
		{`C:\`, `\`, "", `C:\`, `c:\`},
		{`C:`, `\`, "", `C:\`, `c:\`},
		{`C:\Users`, `\`, `C:\`, "Users", `c:\users`},
		{`C:\Users\Bob\`, `\`, `C:\Users`, "Bob", `c:\users\bob`},
		{`\\srv`, `\`, "", `\\srv`, `\\srv`},
		{`\\srv\`, `\`, "", `\\srv`, `\\srv`},
		{`\\srv\share\`, `\`, `\\srv`, `share`, `\\srv\share`},
		{`\\srv\share\docs`, `\`, `\\srv\share`, "docs", `\\srv\share\docs`},
		// A Windows path typed with /: the same entry as with \.
		{`C:/Users/Bob/`, `\`, `C:\Users`, "Bob", `c:\users\bob`},
		{`c:/`, `\`, "", `c:\`, `c:\`},
	} {
		e := entryAt(tc.path, tc.sep)
		if e.Parent != tc.parent || e.Name != tc.name || e.PathKey != tc.key {
			t.Errorf("%q: parent %q name %q key %q", tc.path, e.Parent, e.Name, e.PathKey)
		}
	}
	got := ancestors(entryAt(`C:\Users\Bob\x.txt`, `\`))
	if len(got) != 3 || got[0].Path != `C:\` || got[2].Path != `C:\Users\Bob` {
		t.Fatalf("ancestors: %+v", got)
	}
	if c := child(entryAt("/", "/"), "etc"); c.Path != "/etc" || c.Parent != "/" {
		t.Fatalf("child of the root: %+v", c)
	}
}

func TestSepAndAbsolute(t *testing.T) {
	if sepOf(`C:\x`) != `\` || sepOf(`\\s\h\x`) != `\` || sepOf("/x") != "/" {
		t.Fatal("sepOf")
	}
	if !absolute("/x") || !absolute(`C:\x`) || !absolute("C:/x") || absolute("x/y") || absolute(`C:x`) {
		t.Fatal("absolute")
	}
	if sepOf("C:/Users") != `\` || entryAt("C:/Users", sepOf("C:/Users")).PathKey != entryAt(`C:\Users`, `\`).PathKey {
		t.Fatal("C:/Users is not C:\\Users")
	}
	if h, ok := SMBHost(`\\FileSrv\Finance\Q4`); !ok || h != "filesrv" {
		t.Fatalf("SMBHost = (%q, %v)", h, ok)
	}
	if h, ok := SMBHost(`\\10.0.0.5`); !ok || h != "10.0.0.5" {
		t.Fatalf("SMBHost bare = (%q, %v)", h, ok)
	}
	if _, ok := SMBHost(`\\?\C:\Windows`); ok {
		t.Fatal("Win32 device prefix matched SMBHost")
	}
	anc := ancestors(entryAt(`\\filesrv\Finance\Q4\report.xlsx`, `\`))
	if len(anc) != 3 || anc[0].Path != `\\filesrv` || anc[1].Path != `\\filesrv\Finance` || anc[2].Path != `\\filesrv\Finance\Q4` {
		t.Fatalf("SMB ancestors: %+v", anc)
	}
	if got := SMBSnapshotKey("win-guid:1", "FileSrv"); got != "win-guid:1/smb:filesrv" {
		t.Fatalf("SMBSnapshotKey = %q", got)
	}
	if base, host := BaseMachine("win-guid:1/smb:10.10.10.2"); base != "win-guid:1" || host != "10.10.10.2" {
		t.Fatalf("BaseMachine(smb) = (%q, %q)", base, host)
	}
	if base, host := BaseMachine("win-guid:1"); base != "win-guid:1" || host != "" {
		t.Fatalf("BaseMachine(local) = (%q, %q)", base, host)
	}
	if host, key, canon, ok := SMBScope(`\\FileSrv\Finance\Q4\a.csv`); !ok || host != "filesrv" || key != `\\filesrv\finance` || canon != `\\FileSrv\Finance` {
		t.Fatalf("SMBScope = (%q, %q, %q, %v)", host, key, canon, ok)
	}
}

func TestPattern(t *testing.T) {
	for q, names := range map[string][2][]string{
		"id_rsa":  {{"id_rsa", "id_rsa.pub", "my_id_rsa"}, {"rsa"}},
		"*.KDBX":  {{"db.kdbx", ".kdbx"}, {"db.kdbx.bak"}},
		"id_rsa*": {{"id_rsa", "id_rsa.pub"}, {"my_id_rsa"}},
		"a?c":     {{"abc"}, {"ac", "abbc"}},
	} {
		re := regexp.MustCompile(pattern(q))
		for _, n := range names[0] {
			if !re.MatchString(n) {
				t.Errorf("%q should match %q", q, n)
			}
		}
		for _, n := range names[1] {
			if re.MatchString(n) {
				t.Errorf("%q should not match %q", q, n)
			}
		}
	}
}
