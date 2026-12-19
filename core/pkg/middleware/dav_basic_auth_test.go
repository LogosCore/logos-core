package middleware

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/responses"
)

func TestDAVBasicAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/dav/*path", DAVBasicAuth(), func(c *gin.Context) {
		authz := c.GetHeader("Authorization")
		if authz == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		c.String(http.StatusOK, authz)
	})

	// 1. Unauthenticated request receives 401 with WWW-Authenticate: Basic.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dav/", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); got != `Basic realm="Logos"` {
		t.Errorf("WWW-Authenticate = %q, want Basic realm", got)
	}

	// 2. Basic auth carrying a personal lgs_ key rewrites to Bearer lgs_...
	req := httptest.NewRequest(http.MethodGet, "/dav/", nil)
	req.SetBasicAuth("logos", "lgs_0123456789ab_secretkey")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "Bearer lgs_0123456789ab_secretkey" {
		t.Fatalf("valid lgs_ Basic got (%d, %q)", w.Code, w.Body.String())
	}

	// 3. Basic auth carrying an agent key (lga_) or arbitrary password fails closed with 401.
	for _, bad := range []string{"lga_0123456789ab_agent", "plain-password", ""} {
		req := httptest.NewRequest(http.MethodGet, "/dav/", nil)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("user:"+bad)))
		req.AddCookie(&http.Cookie{Name: "access_token", Value: "should-not-fallback"})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Basic with %q got %d, want 401", bad, w.Code)
		}
		if got := w.Header().Get("WWW-Authenticate"); got != `Basic realm="Logos"` {
			t.Errorf("WWW-Authenticate on rejected Basic = %q", got)
		}
	}
}
