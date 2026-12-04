package models

import (
	"encoding/json"
	"os"
	"testing"
)

// The cases of testdata/attr-pairs.json, which the web app's attrPairs and
// pairsText are tested against too (frontend components/structured/
// attrs.test.ts): the search matches what the page shows.
func TestAttrPairsText(t *testing.T) {
	raw, err := os.ReadFile("testdata/attr-pairs.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Why   string         `json:"why"`
		Attrs map[string]any `json:"attrs"`
		Text  string         `json:"text"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 5 {
		t.Fatalf("%d cases", len(cases))
	}
	for _, c := range cases {
		if got := AttrPairsText(c.Attrs); got != c.Text {
			t.Errorf("%s:\n got %s\nwant %s", c.Why, got, c.Text)
		}
	}
}

// A record's search text: its outcome, reason, file, channel, kind,
// address and fields, lowercased, nothing for what it has not.
func TestDistributionSearchText(t *testing.T) {
	r := &DistributionRecord{Outcome: DistributionRefused, Reason: RefusedUsedUp, FileName: "Setup.EXE", Channel: "http-1", ChannelKind: "http",
		Details: JSONMap{"headers": map[string]any{"user-agent": "Curl/8"}}}
	if got := DistributionSearchText(r); got != "refused used_up setup.exe http-1 http headers.user-agent=curl/8" {
		t.Fatalf("search text: %q", got)
	}
}
