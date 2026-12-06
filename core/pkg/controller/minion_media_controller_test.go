package controller

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	gws "github.com/gorilla/websocket"
	"github.com/logoscore/logos-core/core/pkg/media"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// mediaTasks are media.Tasks over tasksByID: no parts, nothing stopped.
type mediaTasks struct{ tasksByID }

func (mediaTasks) Parts(context.Context, uuid.UUID) ([]models.MinionTaskPart, error) { return nil, nil }
func (mediaTasks) RequestCancelWhy(context.Context, uuid.UUID, time.Time, string) (*models.MinionTask, error) {
	return nil, nil
}

// A media stream's socket, a member's: the head first, then each track's
// frames from a key frame on, stats each second, and the end, last; a task
// with no stream closes with 4000; someone outside the operation is told
// the task is not found.
func TestMediaSocket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	viewer, stranger := uuid.New(), uuid.New()
	opID, task, session := uuid.New(), uuid.New(), uuid.New()
	ops := operationsByID{opID: {OperationID: opID, Members: []models.OperationMember{{UserID: viewer, Role: models.OperationRoleViewer}}}}
	tasks := mediaTasks{tasksByID{task: {TaskID: task, SessionID: session, OperationID: opID, Result: protocol.ResultMediaStream,
		State: models.MinionTaskRunning}}}
	svc := media.New(tasks, nil, nil, media.DefaultConfig(), zap.NewNop())
	mc := NewMinionMediaController(svc, tasks, ops, func(*http.Request) bool { return true }, zap.NewNop())
	var who uuid.UUID
	r := gin.New()
	r.GET("/minion-tasks/:id/media", func(c *gin.Context) {
		c.Set("userID", who.String())
		c.Set("roles", []string{"user"})
	}, mc.Media)
	srv := httptest.NewServer(r)
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/minion-tasks/" + task.String() + "/media"
	dial := func() *gws.Conn {
		t.Helper()
		conn, resp, err := gws.DefaultDialer.Dial(url, nil)
		if resp != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		return conn
	}

	who = stranger
	_, resp, err := gws.DefaultDialer.Dial(url, nil)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("a stranger: %v %v", resp, err)
	}
	who = viewer
	// No stream yet (its first part has not come).
	conn := dial()
	_, _, err = conn.ReadMessage()
	if ce, ok := err.(*gws.CloseError); !ok || ce.Code != mediaCloseNoStream {
		t.Fatalf("no stream: %v", err)
	}
	_ = conn.Close()

	head, _ := protocol.ResultData(protocol.MediaStream{Title: "Webcam", Tracks: []protocol.MediaTrack{
		{ID: 7, Kind: protocol.MediaVideo, Codec: protocol.CodecMJPEG, Width: 64, Height: 48}}})
	svc.Start(context.Background(), &models.MinionTask{TaskID: task, SessionID: session, OperationID: opID, Result: protocol.ResultMediaStream}, head)
	conn = dial()
	defer func() { _ = conn.Close() }()
	kind, b, err := conn.ReadMessage()
	var h mediaHead
	if err != nil || kind != gws.TextMessage || json.Unmarshal(b, &h) != nil || h.Title != "Webcam" || len(h.Tracks) != 1 ||
		h.Tracks[0].Codec != protocol.CodecMJPEG || h.Tracks[0].Width != 64 {
		t.Fatalf("head %d %s %v", kind, b, err)
	}
	frame := func(ts uint64, key bool) {
		svc.Frame(context.Background(), session, protocol.MediaItem{Task: task[:], Track: 7, TS: ts, Key: key, Payload: []byte("jpeg")}, time.Now())
	}
	// The socket's viewer is added as it opens: wait for a frame to come.
	deadline := time.Now().Add(5 * time.Second)
	var got []byte
	for got == nil && time.Now().Before(deadline) {
		frame(1, true)
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		for {
			kind, b, err := conn.ReadMessage()
			if err != nil {
				break
			}
			if kind == gws.BinaryMessage {
				got = b
				break
			}
		}
	}
	if len(got) != 13+4 || binary.BigEndian.Uint32(got) != 7 || binary.BigEndian.Uint64(got[4:]) != 1 || got[12] != 1 || string(got[13:]) != "jpeg" {
		t.Fatalf("a frame: %x", got)
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var stats mediaStatus
	for stats.Stats == nil {
		kind, b, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if kind == gws.TextMessage {
			_ = json.Unmarshal(b, &stats)
		}
	}
	if stats.Stats.Frames < 1 {
		t.Fatalf("stats %+v", stats.Stats)
	}
	svc.End(task, models.MinionTaskCancelled)
	var end mediaStatus
	for end.End == "" {
		kind, b, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("before its end: %v", err)
		}
		if kind == gws.TextMessage {
			_ = json.Unmarshal(b, &end)
		}
	}
	if end.End != models.MinionTaskCancelled {
		t.Fatalf("end %+v", end)
	}
	if _, _, err := conn.ReadMessage(); !gws.IsCloseError(err, gws.CloseNormalClosure) {
		t.Fatalf("closed %v", err)
	}
}
