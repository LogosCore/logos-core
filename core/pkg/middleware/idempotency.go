package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

// Idempotency keys, for POST /graphql: a request that carries
// Idempotency-Key runs once, for its caller, whatever the retries. Its
// response is kept IdempotencyTTL, and a request with the same key and the
// same body gets it again (Idempotent-Replayed: true) without running;
// the same key with another body, or while the first still runs, is a 409
// CONFLICT. A response of 500 or more is not kept: a retry runs again.
// Without Redis the header is ignored (a warning logged).
const (
	IdempotencyHeader = "Idempotency-Key"
	IdempotencyTTL    = 24 * time.Hour
	// idempotencyMaxBody is the most of a response kept (past it, a retry
	// is told so, not answered with half).
	idempotencyMaxBody = 1 << 20
	idempotencyMaxKey  = 200
	// idempotencyMaxRequest is the most of a request body hashed: the
	// GraphQL handler's own cap.
	idempotencyMaxRequest = 32 << 20
)

type idemRecord struct {
	State       string `json:"state"` // running, done
	Hash        string `json:"hash"`
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Body        string `json:"body,omitempty"`
	TooLarge    bool   `json:"tooLarge,omitempty"`
}

// Idempotency runs a POST once per Idempotency-Key and caller (after AuthN).
func Idempotency(c cache.Cache) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		key := ctx.GetHeader(IdempotencyHeader)
		user := ctx.GetString("userID")
		if key == "" || user == "" || ctx.Request.Method != http.MethodPost ||
			strings.Contains(ctx.GetHeader("Accept"), "text/event-stream") {
			ctx.Next()
			return
		}
		if len(key) > idempotencyMaxKey {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, responses.ErrorResponse{
				Error: "an Idempotency-Key is 200 characters at most", Code: apierr.CodeBadInput})
			return
		}
		if c == nil || !c.IsEnabled() {
			logger.From(ctx.Request.Context()).Warn("idempotency: no cache, the key is ignored")
			ctx.Next()
			return
		}
		body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, idempotencyMaxRequest+1))
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, responses.ErrorResponse{Error: "the body does not read", Code: apierr.CodeBadInput})
			return
		}
		ctx.Request.Body = io.NopCloser(bytes.NewReader(body))
		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:])
		idKey := sha256.Sum256([]byte(key))
		redisKey := "idem:" + user + ":" + hex.EncodeToString(idKey[:16])
		rc := ctx.Request.Context()

		running, _ := json.Marshal(idemRecord{State: "running", Hash: hash})
		fresh, err := c.SetNX(rc, redisKey, string(running), IdempotencyTTL)
		if err != nil {
			logger.From(rc).Warn("idempotency: cache failed, the key is ignored", zap.Error(err))
			ctx.Next()
			return
		}
		if !fresh {
			replay(ctx, c, redisKey, hash)
			return
		}

		w := &teeWriter{ResponseWriter: ctx.Writer}
		ctx.Writer = w
		ctx.Next()
		status := w.Status()
		if status >= 500 {
			_ = c.Del(rc, redisKey)
			return
		}
		rec := idemRecord{State: "done", Hash: hash, Status: status, ContentType: w.Header().Get("Content-Type")}
		if w.over {
			rec.TooLarge = true
		} else {
			rec.Body = w.buf.String()
		}
		done, _ := json.Marshal(rec)
		if err := c.Set(rc, redisKey, string(done), IdempotencyTTL); err != nil {
			logger.From(rc).Warn("idempotency: the response was not kept", zap.Error(err))
		}
	}
}

// replay answers a key seen before: its response, or why there is none.
func replay(ctx *gin.Context, c cache.Cache, redisKey, hash string) {
	raw, err := c.Get(ctx.Request.Context(), redisKey)
	var rec idemRecord
	if err != nil || json.Unmarshal([]byte(raw), &rec) != nil {
		ctx.AbortWithStatusJSON(http.StatusConflict, responses.ErrorResponse{
			Error: "this Idempotency-Key's request could not be read back: retry with a new key once you know whether it ran", Code: apierr.CodeConflict})
		return
	}
	switch {
	case rec.Hash != hash:
		ctx.AbortWithStatusJSON(http.StatusConflict, responses.ErrorResponse{
			Error: "this Idempotency-Key was used for another request", Code: apierr.CodeConflict})
	case rec.State != "done":
		ctx.Header("Retry-After", "1")
		ctx.AbortWithStatusJSON(http.StatusConflict, responses.ErrorResponse{
			Error: "the request with this Idempotency-Key is still running", Code: apierr.CodeConflict})
	case rec.TooLarge:
		ctx.AbortWithStatusJSON(http.StatusConflict, responses.ErrorResponse{
			Error: "the request with this Idempotency-Key ran; its response was too large to keep: read what it made", Code: apierr.CodeConflict})
	default:
		ctx.Header("Idempotent-Replayed", "true")
		ctx.Data(rec.Status, rec.ContentType, []byte(rec.Body))
		ctx.Abort()
	}
}

// teeWriter keeps a copy of the response, up to idempotencyMaxBody.
type teeWriter struct {
	gin.ResponseWriter
	buf  bytes.Buffer
	over bool
}

func (w *teeWriter) keep(b []byte) {
	if w.over {
		return
	}
	if w.buf.Len()+len(b) > idempotencyMaxBody {
		w.over = true
		w.buf.Reset()
		return
	}
	w.buf.Write(b)
}

func (w *teeWriter) Write(b []byte) (int, error) {
	w.keep(b)
	return w.ResponseWriter.Write(b)
}

func (w *teeWriter) WriteString(s string) (int, error) {
	w.keep([]byte(s))
	return w.ResponseWriter.WriteString(s)
}
