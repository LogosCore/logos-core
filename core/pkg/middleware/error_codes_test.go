package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/responses"
)

// A JSON error without a code gets its status's; one with a code, a
// success, and a body of another kind are left as they are.
func TestErrorCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorCodes())
	r.GET("/404", func(c *gin.Context) { c.JSON(http.StatusNotFound, responses.ErrorResponse{Error: "no such file"}) })
	r.GET("/abort", func(c *gin.Context) { c.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized) })
	r.GET("/coded", func(c *gin.Context) {
		c.JSON(http.StatusForbidden, responses.ErrorResponse{Error: "x", Code: "RATE_LIMITED"})
	})
	r.GET("/ok", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"error": "not one"}) })
	r.GET("/text", func(c *gin.Context) { c.String(http.StatusBadRequest, "plain") })
	r.GET("/gql", func(c *gin.Context) { c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": []string{"x"}}) })
	for path, want := range map[string]string{
		"/404":   `{"code":"NOT_FOUND","error":"no such file"}`,
		"/abort": `{"code":"UNAUTHENTICATED","error":"unauthorized"}`,
		"/coded": `{"error":"x","code":"RATE_LIMITED"}`,
		"/ok":    `{"error":"not one"}`,
		"/text":  `plain`,
		"/gql":   `{"errors":["x"]}`,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Body.String() != want {
			t.Errorf("%s: %s, want %s", path, w.Body.String(), want)
		}
	}
}
