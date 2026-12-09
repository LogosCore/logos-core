package scalars

import (
	"bytes"
	"testing"
)

func TestDateTime(t *testing.T) {
	for in, want := range map[string]string{
		"2026-12-09T17:30:00+03:00":      `"2026-12-09T14:30:00Z"`,
		"2026-12-09T14:30:00.120000Z":    `"2026-12-09T14:30:00.12Z"`,
		"2026-12-09T14:30:00.123456789Z": `"2026-12-09T14:30:00.123456789Z"`,
		"yesterday":                      `"yesterday"`,
	} {
		var b bytes.Buffer
		MarshalDateTime(in).MarshalGQL(&b)
		if b.String() != want {
			t.Errorf("%s: %s, want %s", in, b.String(), want)
		}
	}
	if s, err := UnmarshalDateTime("2026-12-09T17:30:00+03:00"); err != nil || s != "2026-12-09T14:30:00Z" {
		t.Errorf("in: %q %v", s, err)
	}
	if s, err := UnmarshalDateTime(""); err != nil || s != "" {
		t.Errorf("empty (none): %q %v", s, err)
	}
	for _, bad := range []any{"2026-12-09", "tomorrow", 1765290600} {
		if _, err := UnmarshalDateTime(bad); err == nil {
			t.Errorf("%v taken", bad)
		}
	}
}
