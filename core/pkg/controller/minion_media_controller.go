package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	gws "github.com/gorilla/websocket"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/media"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// MediaStreams is what the media controller needs (media.Service).
type MediaStreams interface {
	Watch(ctx context.Context, taskID uuid.UUID) (protocol.MediaStream, *media.Viewer, error)
}

// MinionMediaController serves the web app's player of a media stream
// (docs: contracts/task-results-and-actions.md, media_stream): a WebSocket
// for each viewer.
type MinionMediaController struct {
	streams  MediaStreams
	tasks    TerminalTasks
	opRepo   gqlctx.OperationFinder
	upgrader gws.Upgrader
	logger   *zap.Logger
}

// NewMinionMediaController takes checkOrigin from the GraphQL socket's, as
// the terminal's does: a cookie authenticates the upgrade.
func NewMinionMediaController(streams MediaStreams, tasks TerminalTasks, opRepo gqlctx.OperationFinder,
	checkOrigin func(*http.Request) bool, logger *zap.Logger) *MinionMediaController {
	return &MinionMediaController{streams: streams, tasks: tasks, opRepo: opRepo, logger: logger,
		upgrader: gws.Upgrader{ReadBufferSize: 1 << 10, WriteBufferSize: 64 << 10, CheckOrigin: checkOrigin}}
}

// mediaCloseNoStream closes a socket of a task with no stream to watch.
const mediaCloseNoStream = 4000

const (
	mediaWriteWait = 10 * time.Second
	mediaStatsEach = time.Second
	mediaPing      = 30 * time.Second
)

// mediaHead is core's first text frame: the stream's tracks and title.
type mediaHead struct {
	Title        string                `json:"title,omitempty"`
	Tracks       []protocol.MediaTrack `json:"tracks"`
	Transcribing bool                  `json:"transcribing,omitempty"`
}

// mediaStatus is a text frame of core's after the head: the stream's
// stats, each second, live transcript updates, or how it ended, last.
type mediaStatus struct {
	Stats      *media.Stats           `json:"stats,omitempty"`
	Transcript *media.TranscriptEvent `json:"transcript,omitempty"`
	End        string                 `json:"end,omitempty"`
}

// Media handles GET /api/v1/minion-tasks/{id}/media.
//
// A WebSocket for a viewer of a media stream task, a member of its
// operation: core's text frames are JSON, the head first
// ({"title","tracks"}), then {"stats"} each second, and {"end"} as the
// stream ends; its binary frames are the tracks' frames, each a track (4
// bytes, big-endian), a time (8, ms from the stream's start), a flags
// byte (1: key) and the payload, each track's from its next key frame on.
// A task with no stream to watch closes with 4000.
//
//	@Summary		Watch a media stream task
//	@Tags			Minion tasks
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Task ID"
//	@Router			/minion-tasks/{id}/media [get]
func (mc *MinionMediaController) Media(c *gin.Context) {
	ctx := c.Request.Context()
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
		return
	}
	t, err := mc.tasks.FindByTaskID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
			return
		}
		mc.logger.Error("Failed to load a minion task", zap.String("task_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	if !callerHasOperationRole(c, mc.opRepo, t.OperationID, models.OperationRoleViewer) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
		return
	}
	conn, err := mc.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	head, v, err := mc.streams.Watch(context.WithoutCancel(ctx), id)
	if err != nil {
		reason := "no stream to watch"
		if !errors.Is(err, media.ErrNoStream) {
			reason = err.Error()
		}
		_ = conn.WriteControl(gws.CloseMessage, gws.FormatCloseMessage(mediaCloseNoStream, closeReason(reason)), time.Now().Add(mediaWriteWait))
		return
	}
	defer v.Leave()
	mc.run(conn, head, v)
}

// run carries the stream to the viewer until either ends.
func (mc *MinionMediaController) run(conn *gws.Conn, head protocol.MediaStream, v *media.Viewer) {
	var wmu sync.Mutex
	write := func(kind int, b []byte) error {
		wmu.Lock()
		defer wmu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(mediaWriteWait))
		return conn.WriteMessage(kind, b)
	}
	writeJSON := func(v any) error {
		b, _ := json.Marshal(v)
		return write(gws.TextMessage, b)
	}
	tracks := head.Tracks
	if tracks == nil {
		tracks = []protocol.MediaTrack{}
	}
	if writeJSON(mediaHead{Title: head.Title, Tracks: tracks, Transcribing: v.Transcribing()}) != nil {
		return
	}
	// The viewer sends nothing: its reads take its pongs and its close.
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	stats := time.NewTicker(mediaStatsEach)
	defer stats.Stop()
	ping := time.NewTicker(mediaPing)
	defer ping.Stop()
	for {
		select {
		case <-gone:
			return
		case msg := <-v.Frames():
			if write(gws.BinaryMessage, msg) != nil {
				return
			}
		case tr := <-v.Transcripts():
			if writeJSON(mediaStatus{Transcript: &tr}) != nil {
				return
			}
		case <-stats.C:
			if s, ok := v.Stats(); ok {
				if writeJSON(mediaStatus{Stats: &s}) != nil {
					return
				}
			}
		case <-ping.C:
			wmu.Lock()
			err := conn.WriteControl(gws.PingMessage, nil, time.Now().Add(mediaWriteWait))
			wmu.Unlock()
			if err != nil {
				return
			}
		case <-v.Ended():
			// What came before the end goes first.
			for {
				select {
				case msg := <-v.Frames():
					if write(gws.BinaryMessage, msg) != nil {
						return
					}
					continue
				default:
				}
				break
			}
			_ = writeJSON(mediaStatus{End: v.How()})
			wmu.Lock()
			_ = conn.WriteControl(gws.CloseMessage, gws.FormatCloseMessage(gws.CloseNormalClosure, ""), time.Now().Add(mediaWriteWait))
			wmu.Unlock()
			return
		}
	}
}
