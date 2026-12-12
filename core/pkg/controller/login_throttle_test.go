package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// countCache is the cache the throttle counts in. It counts every window of
// an id as one (windowless): the throttle's windows are the clock's 15
// minutes (ratelimit.Window), and a run that straddles one's end (ten bcrypt
// checks under -race took over two minutes in CI) would start the count over
// halfway and fail on the clock, not the code.
type countCache struct {
	cache.Cache
	mu   sync.Mutex
	data map[string]string
}

// windowless is key without its window's start (ratelimit's key ends with it).
func windowless(key string) string {
	if i := strings.LastIndexByte(key, ':'); i >= 0 {
		return key[:i]
	}
	return key
}

func (m *countCache) IsEnabled() bool { return true }
func (m *countCache) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data[windowless(key)], nil
}
func (m *countCache) IncrWithTTL(_ context.Context, key string, _ time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key = windowless(key)
	n, _ := strconv.ParseInt(m.data[key], 10, 64)
	n++
	m.data[key] = strconv.FormatInt(n, 10)
	return n, nil
}
func (m *countCache) Del(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range keys {
		delete(m.data, windowless(k))
	}
	return nil
}

func login(r *gin.Engine, user, pw, addr string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"username": user, "password": pw})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = addr + ":1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Ten failed logins for a username, or thirty from an address, in a window:
// the next is 429 before any password is checked, even a right one; other
// usernames from another address are not held.
func TestLoginThrottle(t *testing.T) {
	auth.SetPasswordCostForTest(t, bcrypt.MinCost)
	gin.SetMode(gin.TestMode)
	users := newMemUserRepo()
	hash, err := auth.HashPassword("the right password")
	if err != nil {
		t.Fatal(err)
	}
	users.put(models.User{UserID: uuid.New(), Username: "bob", Password: hash, Active: true, Roles: []string{"user"}})
	ctrl := NewAuthController(users, &memSessionRepo{}, auth.NewAuthProvider("s", time.Minute), newMemTokenStore(), &memBus{},
		zap.NewNop(), AuthControllerConfig{IsDev: true, LocalLoginEnabled: true, Throttle: &countCache{data: map[string]string{}}})
	r := gin.New()
	r.POST("/login", ctrl.Login)

	for i := range loginFailsPerUser {
		if w := login(r, "bob", "wrong", "10.0.0.1"); w.Code != http.StatusBadRequest {
			t.Fatalf("failure %d: %d", i, w.Code)
		}
	}
	if w := login(r, "BOB", "the right password", "10.0.0.2"); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("past the username's failures: %d", w.Code)
	}
	// An address: thirty failures over many usernames.
	for i := range loginFailsPerAddress {
		login(r, "nobody"+strconv.Itoa(i), "x", "10.0.0.9")
	}
	if w := login(r, "carol", "x", "10.0.0.9"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("past the address's failures: %d", w.Code)
	}
	if w := login(r, "carol", "x", "10.0.0.8"); w.Code != http.StatusBadRequest {
		t.Fatalf("another address: %d", w.Code)
	}
}
