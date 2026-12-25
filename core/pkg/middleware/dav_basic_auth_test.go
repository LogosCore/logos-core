package middleware

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"golang.org/x/crypto/bcrypt"
)

type stubDAVUserRepo struct {
	repository.IUserRepository
	byName map[string]models.User
}

func (r *stubDAVUserRepo) FindByUsername(_ context.Context, username string) (models.User, error) {
	u, ok := r.byName[username]
	if !ok {
		return models.User{}, repository.ErrNotFound
	}
	return u, nil
}

func TestDAVBasicAuthBothAPIKeyAndPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)

	hash1, err := bcrypt.GenerateFromPassword([]byte("CorrectHorseBatteryStaple"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	hash2, err := bcrypt.GenerateFromPassword([]byte("RotatedPassword99!"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt2: %v", err)
	}

	aliceID := uuid.New()
	users := &stubDAVUserRepo{
		byName: map[string]models.User{
			"alice": {
				UserID:   aliceID,
				Username: "alice",
				Password: string(hash1),
				Active:   true,
				Roles:    []string{"user"},
			},
			"sso-bob": {
				UserID:     uuid.New(),
				Username:   "sso-bob",
				Active:     true,
				AuthSource: models.AuthSourceOIDC,
			},
		},
	}
	mc := newMemCache()

	r := gin.New()
	r.Handle("PROPFIND", "/dav/*path", DAVBasicAuth(users, mc, true), func(c *gin.Context) {
		if HasDAVBasicUserAuth(c) {
			c.String(http.StatusOK, "user:"+c.GetString("username")+":"+c.GetString("userID"))
			return
		}
		authz := c.GetHeader("Authorization")
		if authz == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		c.String(http.StatusOK, authz)
	})

	// 1. Unauthenticated request receives 401 with WWW-Authenticate: Basic.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("PROPFIND", "/dav/", nil))
	if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != `Basic realm="Logos"` {
		t.Fatalf("unauthenticated got (%d, %q)", w.Code, w.Header().Get("WWW-Authenticate"))
	}

	// 2. Basic auth carrying a personal lgs_ key rewrites to Bearer lgs_...
	req := httptest.NewRequest("PROPFIND", "/dav/", nil)
	req.SetBasicAuth("anything", "lgs_0123456789ab_secretkey")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "Bearer lgs_0123456789ab_secretkey" {
		t.Fatalf("valid lgs_ Basic got (%d, %q)", w.Code, w.Body.String())
	}

	// 3. Read-only API keys allow PROPFIND.
	if !readOnlyAllows(httptest.NewRequest("PROPFIND", "/api/v1/operations/x/machines/linux-machine-id:y/dav/", nil)) {
		t.Errorf("readOnlyAllows should permit PROPFIND")
	}

	// 4. Valid local username + password succeeds (and hits cache on repeat).
	for range 2 {
		req = httptest.NewRequest("PROPFIND", "/dav/", nil)
		req.SetBasicAuth("alice", "CorrectHorseBatteryStaple")
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != "user:alice:"+aliceID.String() {
			t.Fatalf("password auth got (%d, %q)", w.Code, w.Body.String())
		}
	}

	// 5. Rotating user's password invalidates the cached bcrypt match immediately.
	u := users.byName["alice"]
	u.Password = string(hash2)
	users.byName["alice"] = u

	req = httptest.NewRequest("PROPFIND", "/dav/", nil)
	req.SetBasicAuth("alice", "CorrectHorseBatteryStaple")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("old password after rotation got %d, want 401", w.Code)
	}

	req = httptest.NewRequest("PROPFIND", "/dav/", nil)
	req.SetBasicAuth("alice", "RotatedPassword99!")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("new password after rotation got %d, want 200", w.Code)
	}

	// 6. Agent keys (lga_), SSO accounts, and empty passwords fail closed with 401.
	for _, pair := range [][2]string{
		{"alice", "lga_0123456789ab_agent"},
		{"sso-bob", "anything"},
		{"alice", ""},
	} {
		req = httptest.NewRequest("PROPFIND", "/dav/", nil)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(pair[0]+":"+pair[1])))
		req.AddCookie(&http.Cookie{Name: "access_token", Value: "no-fallback"})
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Basic (%q, %q) got %d, want 401", pair[0], pair[1], w.Code)
		}
	}

	// 7. Repeated bad passwords trip the brute-force throttle (429 after 10 fails).
	for i := range davLoginFailsPerUser {
		req = httptest.NewRequest("PROPFIND", "/dav/", nil)
		req.SetBasicAuth("alice", "wrong-password")
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d got %d, want 401", i+1, w.Code)
		}
	}
	req = httptest.NewRequest("PROPFIND", "/dav/", nil)
	req.SetBasicAuth("alice", "RotatedPassword99!")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("throttled attempt got %d, want 429", w.Code)
	}
}
