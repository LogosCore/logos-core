package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A factory's link opens only with the link secret core gave the instance:
// its id alone, or another secret, is refused as an unknown instance is.
func TestFactoryLinkNeedsTheLinkSecret(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := &recordingHub{done: make(chan struct{})}
	instances := func(context.Context, string) (string, error) { return "raven", nil }
	r := gin.New()
	r.GET("/factory/link", NewFactoryLinkController(fakeGate{registered: true, module: "raven"}, instances, hub).Link)
	for name, secret := range map[string]string{"no secret": "", "another secret": "guessed"} {
		req := httptest.NewRequest(http.MethodGet, "/factory/link", nil)
		req.Header.Set(protocol.HeaderFactoryInstance, "raven-1")
		if secret != "" {
			req.Header.Set(protocol.HeaderLinkSecret, secret)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	srv := httptest.NewServer(r)
	defer srv.Close()
	h := http.Header{}
	h.Set(protocol.HeaderFactoryInstance, "raven-1")
	h.Set(protocol.HeaderLinkSecret, testLinkSecret)
	ws, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/factory/link", h)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ws.Close() }()
	_ = resp.Body.Close()
	select {
	case <-hub.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the hub was not handed the link")
	}
}
