package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

func idemRouter(t *testing.T, status *int) (*gin.Engine, *atomic.Int64) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var runs atomic.Int64
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("userID", c.GetHeader("X-User")); c.Next() })
	r.POST("/graphql", Idempotency(newMemCache()), func(c *gin.Context) {
		n := runs.Add(1)
		c.JSON(*status, gin.H{"run": n})
	})
	return r, &runs
}

func post(r *gin.Engine, user, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req.Header.Set("X-User", user)
	if key != "" {
		req.Header.Set(IdempotencyHeader, key)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// A request with a key runs once: its retry gets the first response,
// marked replayed; the same key with another body is a CONFLICT; another
// caller's same key is theirs; no key, no keeping.
func TestIdempotency(t *testing.T) {
	status := http.StatusOK
	r, runs := idemRouter(t, &status)
	first := post(r, "alice", "k1", `{"query":"mutation{a}"}`)
	again := post(r, "alice", "k1", `{"query":"mutation{a}"}`)
	if runs.Load() != 1 || again.Body.String() != first.Body.String() || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("runs %d, first %s, again %s", runs.Load(), first.Body, again.Body)
	}
	if w := post(r, "alice", "k1", `{"query":"mutation{b}"}`); w.Code != http.StatusConflict || runs.Load() != 1 {
		t.Fatalf("another body: %d", w.Code)
	}
	if post(r, "bob", "k1", `{"query":"mutation{a}"}`); runs.Load() != 2 {
		t.Fatalf("another caller's key ran %d", runs.Load())
	}
	post(r, "alice", "", `{"query":"mutation{a}"}`)
	post(r, "alice", "", `{"query":"mutation{a}"}`)
	if runs.Load() != 4 {
		t.Fatalf("without keys: %d runs", runs.Load())
	}
	// A failure below the API is not kept: its retry runs.
	status = http.StatusInternalServerError
	post(r, "alice", "k2", `{}`)
	status = http.StatusOK
	if w := post(r, "alice", "k2", `{}`); w.Code != http.StatusOK || runs.Load() != 6 {
		t.Fatalf("after a 500: %d, %d runs", w.Code, runs.Load())
	}
}
