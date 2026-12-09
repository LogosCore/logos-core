package resolver

import (
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/apierr"
)

// The API's form of a parse: the command, its lines' segments, what it
// took; output past 1 MiB is TOO_LARGE.
func TestParseHostImport(t *testing.T) {
	r, err := ParseHostImport("ip ro\ndefault via 10.0.5.1 dev eth0 proto dhcp metric 100\n10.0.8.0/24 via 10.0.5.1 dev eth0")
	if err != nil {
		t.Fatal(err)
	}
	if r.Command == nil || *r.Command != "ip-route" || len(r.Routes) != 2 || r.Routes[1].Gateway != "10.0.5.1" || r.CommandError != nil {
		t.Fatalf("%+v", r)
	}
	for _, l := range r.Lines {
		var whole strings.Builder
		for _, s := range l.Segments {
			whole.WriteString(s.Text)
		}
		if whole.String() != l.Raw {
			t.Fatalf("segments %q of %q", whole.String(), l.Raw)
		}
	}
	none, _ := ParseHostImport("hello")
	if none.Command != nil || none.CommandError == nil {
		t.Fatalf("no command: %+v", none)
	}
	if _, err := ParseHostImport(strings.Repeat("a", maxHostImport+1)); err == nil {
		t.Fatal("past 1 MiB taken")
	} else if code, _, _ := apierr.Classify(err); code != apierr.CodeTooLarge {
		t.Fatalf("%v", err)
	}
}
