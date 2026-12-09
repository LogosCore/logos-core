package controller

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func sizedForm(t *testing.T, size int) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("documentId", "x")
	f, _ := w.CreateFormFile("file", "a.bin")
	_, _ = f.Write(bytes.Repeat([]byte{1}, size))
	_ = w.Close()
	return &b, w.FormDataContentType()
}

// A body past the limit is refused 413 (TOO_LARGE), by its length unread
// or where its reading passes it; one within is parsed; a body that is no
// form is 400.
func TestParseUploadForm(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/u", func(c *gin.Context) {
		if !parseUploadForm(c, 2<<20) {
			return
		}
		c.String(http.StatusOK, c.PostForm("documentId"))
	})
	send := func(size int, chunked bool) *httptest.ResponseRecorder {
		body, ct := sizedForm(t, size)
		req := httptest.NewRequest(http.MethodPost, "/u", body)
		req.Header.Set("Content-Type", ct)
		if chunked {
			req.ContentLength = -1
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := send(1<<20, false); w.Code != http.StatusOK || w.Body.String() != "x" {
		t.Fatalf("within: %d %s", w.Code, w.Body)
	}
	for _, chunked := range []bool{false, true} {
		if w := send(4<<20, chunked); w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), "TOO_LARGE") {
			t.Fatalf("past it (chunked %v): %d %s", chunked, w.Code, w.Body)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/u", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("not a form: %d", w.Code)
	}
}
