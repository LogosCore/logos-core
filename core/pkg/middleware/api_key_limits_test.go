package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// keyRouter serves every method on a few paths behind AuthN, with one key
// of the given settings: its raw token.
func keyRouter(t *testing.T, key models.APIKey) (*gin.Engine, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	uid := uuid.New()
	raw, keyID, hash, err := auth.GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	key.KeyID, key.UserID, key.SecretHash, key.Enabled = keyID, uid, hash, true
	apiRepo := newFakeAPIKeyRepo()
	apiRepo.put(key)
	users := newFakeUserRepo()
	users.put(models.User{UserID: uid, Username: "alice", Roles: []string{"user"}, Active: true})
	r := gin.New()
	r.Use(AuthN(stubJWTProvider{}, apiRepo, newFakeAgentKeyRepo(), users, nil, 0))
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	for _, p := range []string{"/api/v1/graphql", "/api/v1/minion-files", "/api/v1/minion-tasks/x/terminal",
		"/api/v1/minion-tasks/x/desktop", "/api/v1/minion-tasks/x/media", "/api/v1/minion-files/x"} {
		r.Any(p, ok)
	}
	return r, raw
}

func status(r *gin.Engine, raw, method, path string) int {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

// A key past its expiresAt is refused; one before it, and one without, are
// taken.
func TestAPIKeyExpiry(t *testing.T) {
	past, future := time.Now().Add(-time.Minute), time.Now().Add(time.Hour)
	for name, c := range map[string]struct {
		at   *time.Time
		want int
	}{"expired": {&past, http.StatusUnauthorized}, "not yet": {&future, http.StatusOK}, "never": {nil, http.StatusOK}} {
		r, raw := keyRouter(t, models.APIKey{ExpiresAt: c.at})
		if got := status(r, raw, http.MethodGet, "/api/v1/minion-files/x"); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}

// A read-only key reads (GET, HEAD, GraphQL's POST, whose mutations the
// GraphQL handler refuses), and writes nothing over REST, nor opens a
// terminal or a desktop; a key that is not read-only does all of it.
func TestAPIKeyReadOnly(t *testing.T) {
	ro, raw := keyRouter(t, models.APIKey{ReadOnly: true})
	rw, rawRW := keyRouter(t, models.APIKey{})
	for _, c := range []struct {
		method, path string
		ro           int
	}{
		{http.MethodGet, "/api/v1/minion-files/x", http.StatusOK},
		{http.MethodHead, "/api/v1/minion-files/x", http.StatusOK},
		{http.MethodPost, "/api/v1/graphql", http.StatusOK},
		{http.MethodGet, "/api/v1/minion-tasks/x/media", http.StatusOK},
		{http.MethodPost, "/api/v1/minion-files", http.StatusForbidden},
		{http.MethodPut, "/api/v1/minion-files/x", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/minion-files/x", http.StatusForbidden},
		{http.MethodGet, "/api/v1/minion-tasks/x/terminal", http.StatusForbidden},
		{http.MethodGet, "/api/v1/minion-tasks/x/desktop", http.StatusForbidden},
	} {
		if got := status(ro, raw, c.method, c.path); got != c.ro {
			t.Errorf("read-only %s %s: %d, want %d", c.method, c.path, got, c.ro)
		}
		if got := status(rw, rawRW, c.method, c.path); got != http.StatusOK {
			t.Errorf("read-write %s %s: %d", c.method, c.path, got)
		}
	}
}

// A key past its requests a minute gets 429, RATE_LIMITED, with Retry-After;
// another key is counted apart.
func TestAPIKeyRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c := newMemCache()
	apiRepo, users := newFakeAPIKeyRepo(), newFakeUserRepo()
	var raws []string
	for range 2 {
		uid := uuid.New()
		raw, keyID, hash, _ := auth.GenerateAPIKey()
		apiRepo.put(models.APIKey{KeyID: keyID, UserID: uid, SecretHash: hash, Enabled: true})
		users.put(models.User{UserID: uid, Roles: []string{"user"}, Active: true})
		raws = append(raws, raw)
	}
	r := gin.New()
	r.Use(AuthN(stubJWTProvider{}, apiRepo, newFakeAgentKeyRepo(), users, c, 3))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	for i := range 3 {
		if got := status(r, raws[0], http.MethodGet, "/x"); got != http.StatusOK {
			t.Fatalf("request %d: %d", i, got)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+raws[0])
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), `"code":"RATE_LIMITED"`) {
		t.Fatalf("the fourth: %d %q %s", w.Code, w.Header().Get("Retry-After"), w.Body.String())
	}
	if got := status(r, raws[1], http.MethodGet, "/x"); got != http.StatusOK {
		t.Fatalf("the other key: %d", got)
	}
}
