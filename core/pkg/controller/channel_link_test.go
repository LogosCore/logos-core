package controller

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// recordingHub records the control links it is handed, and closes them.
type recordingHub struct {
	mu     sync.Mutex
	served []string // instance/module
	done   chan struct{}
}

func (h *recordingHub) Serve(ws *websocket.Conn, instance, module string) {
	h.mu.Lock()
	h.served = append(h.served, instance+"/"+module)
	h.mu.Unlock()
	_ = ws.Close()
	close(h.done)
}

// dataPlaneRequest is a request to one of the channels' data-plane
// endpoints, from instance (none when "").
func dataPlaneRequest(r http.Handler, method, path, instance string, h http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range h {
		req.Header[k] = v
	}
	if instance != "" {
		req.Header.Set(protocol.HeaderChannelInstance, instance)
		if req.Header.Get(protocol.HeaderLinkSecret) == "" {
			req.Header.Set(protocol.HeaderLinkSecret, testLinkSecret)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Only a registered channel that carries minions opens a control link or a
// connection socket: an unregistered instance, and one that carries none (a
// channel that only distributes files), are refused before any upgrade, with
// what is wrong; a registry that cannot be read fails closed.
func TestDataPlaneSocketsRefuse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	socket := http.Header{}
	socket.Set(protocol.HeaderConnectionKind, protocol.KindReversePersistent)
	for _, tc := range []struct {
		name string
		gate fakeGate
		code int
		says string
	}{
		{"unregistered", fakeGate{}, http.StatusForbidden, "not registered"},
		{"carries no minions", fakeGate{registered: true, module: "shelf"}, http.StatusForbidden, "carries no minions"},
		{"registry down", fakeGate{err: errors.New("mongo down")}, http.StatusServiceUnavailable, "registry unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/channel/link", NewChannelLinkController(tc.gate, &recordingHub{done: make(chan struct{})}).Link)
			r.GET("/channel/connection", NewChannelController(tc.gate, &fakeMinions{}, zap.NewNop(), 1<<20).Connection)
			for path, h := range map[string]http.Header{"/channel/link": nil, "/channel/connection": socket} {
				w := dataPlaneRequest(r, http.MethodGet, path, "shelf-1", h)
				if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.says) {
					t.Errorf("%s: %d %s, want %d saying %q", path, w.Code, w.Body.String(), tc.code, tc.says)
				}
			}
		})
	}
	r := gin.New()
	r.GET("/channel/link", NewChannelLinkController(registeredGate(), &recordingHub{done: make(chan struct{})}).Link)
	r.GET("/channel/connection", NewChannelController(registeredGate(), &fakeMinions{}, zap.NewNop(), 1<<20).Connection)
	if w := dataPlaneRequest(r, http.MethodGet, "/channel/link", "", nil); w.Code != http.StatusBadRequest {
		t.Errorf("no instance: %d, want 400", w.Code)
	}
	// A registered instance's id without its link secret: refused as an
	// unknown instance, before any upgrade.
	wrong := http.Header{}
	wrong.Set(protocol.HeaderLinkSecret, "guessed")
	wrong.Set(protocol.HeaderConnectionKind, protocol.KindReversePersistent)
	for _, path := range []string{"/channel/link", "/channel/connection"} {
		if w := dataPlaneRequest(r, http.MethodGet, path, "http-1", wrong); w.Code != http.StatusForbidden ||
			!strings.Contains(w.Body.String(), "not registered") {
			t.Errorf("%s with another secret: %d %s", path, w.Code, w.Body.String())
		}
	}
}

// A channel that carries minions gets its control link, under the module
// name the gate gave.
func TestChannelLinkServesCarrier(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := &recordingHub{done: make(chan struct{})}
	r := gin.New()
	r.GET("/channel/link", NewChannelLinkController(fakeGate{registered: true, carrier: true, module: "http"}, hub).Link)
	srv := httptest.NewServer(r)
	defer srv.Close()

	h := http.Header{}
	h.Set(protocol.HeaderChannelInstance, "http-1")
	h.Set(protocol.HeaderLinkSecret, testLinkSecret)
	ws, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/channel/link", h)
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
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if len(hub.served) != 1 || hub.served[0] != "http-1/http" {
		t.Fatalf("served %v, want [http-1/http]", hub.served)
	}
}
