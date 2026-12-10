package mcp

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// untouchedBody fails the test if anything reads it.
type untouchedBody struct{ t *testing.T }

func (b untouchedBody) Read([]byte) (int, error) {
	b.t.Error("the body was read")
	return 0, io.EOF
}

func uploadKey(allowWrites bool) *models.AgentKey {
	return &models.AgentKey{AgentKeyID: uuid.New(), KeyID: "lga_test", UserID: uuid.New(), Name: "bot",
		MaxRole: models.OperationRoleOperator, AllowWrites: allowWrites}
}

// A body that says it is larger than the file the route takes is refused
// before a byte of it is read. Before, the whole of it went to a temporary
// file on core's disk first.
func TestParseAgentUpload_RefusesASaidSizeUnread(t *testing.T) {
	r := uploadRouter(t, uploadKey(true))
	req := httptest.NewRequest(http.MethodPost, "/mcp/upload", untouchedBody{t})
	req.ContentLength = maxAttachmentBytes + uploadFormSlack + 1
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d: %s", w.Code, w.Body.String())
	}
}

// A body of no said size stops being read once it passes the cap.
func TestParseAgentUpload_StopsAnUnsaidSizeAtTheCap(t *testing.T) {
	r := uploadRouter(t, uploadKey(true))
	body, ct := multipartBody(t, map[string]string{"documentId": uuid.New().String()}, "big.bin",
		bytes.Repeat([]byte("a"), maxAttachmentBytes+uploadFormSlack+1))
	req := httptest.NewRequest(http.MethodPost, "/mcp/upload", io.NopCloser(body))
	req.ContentLength = -1
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d: %s", w.Code, w.Body.String())
	}
}

// A key that may not write is refused before its body is read, with the
// refusal the tool gives.
func TestParseAgentUpload_GateComesBeforeTheBody(t *testing.T) {
	r := uploadRouter(t, uploadKey(false))
	req := httptest.NewRequest(http.MethodPost, "/mcp/upload", untouchedBody{t})
	req.ContentLength = 1 << 30
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "read-only") {
		t.Fatalf("expected the read-only refusal, got %d: %s", w.Code, w.Body.String())
	}
}
