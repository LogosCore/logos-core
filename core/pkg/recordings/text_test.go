package recordings

import (
	"strings"
	"testing"
)

// A terminal reads as its screen showed it (codes out, a redrawn line
// redrawn) and as what was typed, a line each Enter.
func TestReadTerminalText(t *testing.T) {
	cast := strings.Join([]string{
		`{"version": 2, "width": 80, "height": 24}`,
		`[0.1, "o", "\u001b[1;32malice@fs01\u001b[0m:~$ "]`,
		`[1.0, "i", "whoamj"]`,
		`[1.2, "i", "\u007fi"]`,
		`[1.5, "i", "\r"]`,
		`[1.6, "o", "whoami\r\nalice\r\n"]`,
		`[2.0, "o", "progress 10%\rprogress 100%\r\n"]`,
		`[3.0, "i", "\u001b[A\r"]`,
		`[4.0, "i", "sudo -l"]`,
		`[4.1, "o", "\u001b]0;title\u0007done\u001b[K\r\n"]`,
		``,
	}, "\n")
	got, err := ReadTerminalText(strings.NewReader(cast))
	if err != nil {
		t.Fatal(err)
	}
	want := "alice@fs01:~$ whoami\nalice\nprogress 100%\ndone"
	if got.Screen != want {
		t.Fatalf("screen %q", got.Screen)
	}
	if len(got.Typed) != 3 || got.Typed[0].Text != "whoami" || got.Typed[0].At != 1.0 || !got.Typed[0].Ended ||
		got.Typed[1].Text != "⟨up⟩" || got.Typed[2].Text != "sudo -l" || got.Typed[2].Ended {
		t.Fatalf("typed %+v", got.Typed)
	}
	if got.FullScreen {
		t.Fatal("not a full screen")
	}
	full, _ := ReadTerminalText(strings.NewReader("{}\n" + `[0.1, "o", "\u001b[?1049h"]` + "\n"))
	if !full.FullScreen {
		t.Fatal("an alternate screen")
	}
}

// A desktop's keys read as what they typed: shift's capitals as sent,
// BackSpace taking back, Enter ending a line, a shortcut marked.
func TestDesktopTyped(t *testing.T) {
	key := func(sym, pressed, at string) [3]string { return [3]string{sym, pressed, at} }
	keys := RecordingKeys{Start: "1000", Keys: [][3]string{
		key("65505", "1", "2000"), key("80", "1", "2000"), key("80", "0", "2010"), key("65505", "0", "2020"),
		key("97", "1", "2100"), key("120", "1", "2200"), key("65288", "1", "2300"), key("115", "1", "2400"),
		key("115", "1", "2500"), key("33", "1", "2600"), key("65293", "1", "2700"),
		key("65507", "1", "5000"), key("99", "1", "5100"), key("99", "0", "5150"), key("65507", "0", "5200"),
		key("16778176", "1", "6000"),
	}}
	got := DesktopTyped(keys)
	if len(got) != 2 || got[0].Text != "Pass!" || got[0].At != 1.0 || !got[0].Ended || got[1].Text != "⟨ctrl⟩cπ" || got[1].At != 4.0 {
		t.Fatalf("%+v", got)
	}
}
