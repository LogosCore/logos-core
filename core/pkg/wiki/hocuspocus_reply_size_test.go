package wiki

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

// A write's success reply lists the page's stray file links, which the
// sidecar does not cap. It was decoded through a 4 KB window: on a page with
// some sixty plain file links every write was made, then reported failed
// ("unexpected EOF"), and an agent retrying an append duplicated it.
func TestWriteRepliesPastFourKilobytesRead(t *testing.T) {
	links := make([]StrayFileLink, 200)
	for i := range links {
		links[i] = StrayFileLink{FileID: fmt.Sprintf("00000000-0000-0000-0000-%012d", i), Label: fmt.Sprintf("capture-%d.pcap", i)}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"nodes": 1, "watchers": 0, "applied": true, "replacements": 1,
			"attachmentCards": 0, "strayFileLinks": links})
	}))
	defer srv.Close()
	c := NewHocuspocusClient(srv.URL, "secret", zap.NewNop())

	res, err := c.ApplyMarkdown(context.Background(), "doc-1", "more", ApplyAppend, "user-1")
	if err != nil {
		t.Fatalf("apply: the write was made, and reported failed: %v", err)
	}
	if len(res.StrayFileLinks) != len(links) {
		t.Fatalf("apply: %d stray links read, want %d", len(res.StrayFileLinks), len(links))
	}
	if _, err := c.EditMarkdown(context.Background(), "doc-1", "a", "b", false, "user-1"); err != nil {
		t.Fatalf("edit: the write was made, and reported failed: %v", err)
	}
}
