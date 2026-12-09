package middleware

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/apierr"
)

// ErrorCodes gives every REST error body a code: a JSON object with an
// "error" message and no "code", answered with a status of 400 or more,
// gets the code of its status (apierr.ForStatus), so a script branches on
// the same codes as GraphQL's extensions.code wherever a handler wrote its
// error. Bodies of other kinds (GraphQL's own, files, sockets) pass as
// they are.
func ErrorCodes() gin.HandlerFunc {
	return func(c *gin.Context) {
		w := &codeWriter{ResponseWriter: c.Writer}
		c.Writer = w
		c.Next()
		w.flush()
	}
}

// codeWriter holds back a JSON error body to add its code.
type codeWriter struct {
	gin.ResponseWriter
	decided bool
	held    *bytes.Buffer
}

func (w *codeWriter) holding() bool {
	if !w.decided {
		w.decided = true
		if w.Status() >= 400 && strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			w.held = &bytes.Buffer{}
		}
	}
	return w.held != nil
}

func (w *codeWriter) Write(b []byte) (int, error) {
	if w.holding() {
		return w.held.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *codeWriter) WriteString(s string) (int, error) {
	if w.holding() {
		return w.held.WriteString(s)
	}
	return w.ResponseWriter.WriteString(s)
}

func (w *codeWriter) flush() {
	if w.held == nil {
		return
	}
	body := w.held.Bytes()
	var obj map[string]any
	if json.Unmarshal(body, &obj) == nil {
		if _, ok := obj["error"].(string); ok {
			if _, has := obj["code"]; !has {
				obj["code"] = apierr.ForStatus(w.Status())
				if coded, err := json.Marshal(obj); err == nil {
					body = coded
				}
			}
		}
	}
	w.Header().Del("Content-Length")
	_, _ = w.ResponseWriter.Write(body)
}
