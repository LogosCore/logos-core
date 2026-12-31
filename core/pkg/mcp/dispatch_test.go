package mcp

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

// A call that ends after Close — the HTTP server's shutdown gives up after
// five seconds and leaves a long download or upload running — still records
// itself. That record must be dropped, not sent on the closed queue: a send
// there panics, outside the recover that guards the tool.
func TestRecord_AfterCloseDoesNotPanic(t *testing.T) {
	s := New(Deps{Logger: zap.NewNop()})
	s.Close()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("record after Close panicked: %v", r)
		}
	}()
	ctx := agentCtx(&gqlctx.AgentInfo{AgentKeyID: "k1", Name: "agent"})
	s.record(ctx, auditEntry{tool: "find_machines", kind: readTool})
}

// idemProbeArgs is a write tool's args with a key, for the tests below.
type idemProbeArgs struct {
	IdempotencyKey
	N int `json:"n"`
}

// idemWorld is a server with one write tool, fronted by the real MCP
// handler, whose runs the test counts and can hold.
type idemWorld struct {
	router *gin.Engine
	runs   atomic.Int32
	hold   chan struct{} // the first run waits on it
	fail   atomic.Bool
}

func newIdemWorld(t *testing.T) *idemWorld {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := &idemWorld{hold: make(chan struct{})}
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache()})
	t.Cleanup(s.Close)
	register(s, &mcp.Tool{Name: "probe_write", Description: "test"}, writeTool,
		func(_ context.Context, _ *Server, a idemProbeArgs) (toolResult, error) {
			n := w.runs.Add(1)
			if n == 1 {
				<-w.hold
			}
			if w.fail.Load() {
				return toolResult{}, fmt.Errorf("it failed")
			}
			return toolResult{Payload: map[string]int32{"run": n}}, nil
		})
	key := testAgentKey(models.OperationRoleOperator, true)
	r := gin.New()
	r.POST("/mcp", func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}, s.Handler())
	w.router = r
	return w
}

func (w *idemWorld) call(t *testing.T, key string) string {
	t.Helper()
	return w.callN(t, key, 1)
}

func (w *idemWorld) callN(t *testing.T, key string, n int) string {
	t.Helper()
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"probe_write","arguments":{"idempotency_key":%q,"n":%d}}}`, key, n)
	return post(t, w.router, body).Body.String()
}

// A key reused for a different call is refused, not answered with the first
// call's result: before, the second call was never made and the agent was
// told it had been, with the first one's answer.
func TestIdempotency_KeyReusedForAnotherCallIsRefused(t *testing.T) {
	w := newIdemWorld(t)
	close(w.hold)
	if out := w.callN(t, "k-3", 1); !strings.Contains(out, `\"run\":1`) {
		t.Fatalf("first call: %s", out)
	}
	out := w.callN(t, "k-3", 2)
	if !strings.Contains(out, "used for a different call") || w.runs.Load() != 1 {
		t.Fatalf("a reused key with other arguments: %s (%d runs)", out, w.runs.Load())
	}
	// The same call again still replays.
	if out := w.callN(t, "k-3", 1); !strings.Contains(out, `\"run\":1`) || w.runs.Load() != 1 {
		t.Fatalf("the same call again did not replay: %s", out)
	}
}

// A retry that comes while the first call is still running — a client that
// timed out and sent again — must not run the write a second time. Before,
// the key was only looked at for a finished result, so both ran.
func TestIdempotency_RetryWhileRunningDoesNotRunTwice(t *testing.T) {
	w := newIdemWorld(t)

	first := make(chan string, 1)
	go func() { first <- w.call(t, "k-1") }()
	for w.runs.Load() == 0 {
		time.Sleep(time.Millisecond)
	}

	retry := w.call(t, "k-1")
	if got := w.runs.Load(); got != 1 {
		t.Fatalf("the retry ran the write again: %d runs", got)
	}
	if !strings.Contains(retry, "still running") {
		t.Fatalf("the retry was not told the first call is still running: %s", retry)
	}

	close(w.hold)
	if out := <-first; !strings.Contains(out, `\"run\":1`) {
		t.Fatalf("the first call did not finish: %s", out)
	}
	// Once it has, the same key replays its result.
	if out := w.call(t, "k-1"); !strings.Contains(out, `\"run\":1`) || w.runs.Load() != 1 {
		t.Fatalf("a retry after the first call ended did not replay it: %s (%d runs)", out, w.runs.Load())
	}
}

// A call that failed holds nothing: the retry runs.
func TestIdempotency_FailedCallLetsTheRetryRun(t *testing.T) {
	w := newIdemWorld(t)
	close(w.hold)
	w.fail.Store(true)
	if out := w.call(t, "k-2"); !strings.Contains(out, "it failed") {
		t.Fatalf("expected the failure: %s", out)
	}
	w.fail.Store(false)
	if out := w.call(t, "k-2"); !strings.Contains(out, `\"run\":2`) {
		t.Fatalf("the retry of a failed call did not run: %s", out)
	}
}

// The audit row's arguments are cut at a bound, never through a character.
func TestEncodeArgs_CutsOnACharacter(t *testing.T) {
	for pad := 0; pad < 4; pad++ {
		long := map[string]string{"text": strings.Repeat("a", pad) + strings.Repeat("я", models.MaxAuditArgumentBytes)}
		got := encodeArgs(long)
		if !utf8.ValidString(got) {
			t.Fatalf("pad %d: the cut left invalid UTF-8", pad)
		}
		if !strings.HasSuffix(got, "…(truncated)") {
			t.Fatalf("pad %d: not marked truncated", pad)
		}
	}
}
