package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// Span lanes for a session's historical timeline.
const (
	SpanLaneStanding   = "standing"
	SpanLaneRoute      = "route"
	SpanLaneTunnel     = "tunnel"
	SpanLaneDelegation = "delegation"
	SpanLaneActivity   = "activity"
)

// Span kinds within each lane.
const (
	// Standing continuous states.
	SpanKindLive        = "live"
	SpanKindConnected   = "connected"
	SpanKindIdle        = "idle"
	SpanKindLate        = "late"
	SpanKindLost        = "lost"
	SpanKindUnreachable = "unreachable"
	SpanKindCodecDown   = "codec_down"
	SpanKindCoreOffline = "core_offline"

	// Standing point markers (Point == true, EndedAt == nil).
	SpanKindHello    = "hello"
	SpanKindRestart  = "restart"
	SpanKindSleep    = "sleep"
	SpanKindArchived = "archived"
	SpanKindRestored = "restored"
	SpanKindClosed   = "closed"

	// Route spans.
	SpanKindConn = "conn"
	SpanKindVia  = "via"

	// Tunnel spans.
	SpanKindSOCKS          = "socks"
	SpanKindHTTP           = "http"
	SpanKindForward        = "forward"
	SpanKindTerminal       = "terminal"
	SpanKindRDP            = "rdp"
	SpanKindVNC            = "vnc"
	SpanKindSSH            = "ssh"
	SpanKindTelnet         = "telnet"
	SpanKindReverseForward = "reverse_forward"
	SpanKindVPN            = "vpn"

	// Delegation spans.
	SpanKindDelegate        = "delegate"
	SpanKindReverseDelegate = "reverse_delegate"

	// Activity spans (streaming, monitoring, and long-running tasks).
	SpanKindEventSequence = "event_sequence"
	SpanKindMediaStream   = "media_stream"
	SpanKindFileStream    = "file_stream"
	SpanKindFileTransfer  = "file_transfer"
	SpanKindWalk          = "walk"
	SpanKindTask          = "task"
)

// MinionSessionSpanPeer identifies a downstream session that passed traffic
// through a delegation span.
type MinionSessionSpanPeer struct {
	SessionID uuid.UUID `bson:"session_id" json:"session_id"`
	Number    int64     `bson:"number" json:"number"`
}

// MinionSessionSpanMeta holds kind-specific metadata for a timeline span.
type MinionSessionSpanMeta struct {
	// Standing / markers.
	IntervalMs int64      `bson:"interval_ms,omitempty" json:"interval_ms,omitempty"`
	Jitter     int64      `bson:"jitter,omitempty" json:"jitter,omitempty"`
	PID        uint64     `bson:"pid,omitempty" json:"pid,omitempty"`
	Host       string     `bson:"host,omitempty" json:"host,omitempty"`
	BuildID    *uuid.UUID `bson:"build_id,omitempty" json:"build_id,omitempty"`
	Reason     string     `bson:"reason,omitempty" json:"reason,omitempty"`

	// Route (conn & via).
	ConnPlace int                `bson:"conn_place,omitempty" json:"conn_place,omitempty"`
	FromPlace int                `bson:"from_place,omitempty" json:"from_place,omitempty"`
	Channel   string             `bson:"channel,omitempty" json:"channel,omitempty"`
	ConnKind  string             `bson:"conn_kind,omitempty" json:"conn_kind,omitempty"`
	Via       []MinionSessionVia `bson:"via,omitempty" json:"via,omitempty"`

	// Tunnel / listener / VPN.
	Command      string     `bson:"command,omitempty" json:"command,omitempty"`
	Port         int        `bson:"port,omitempty" json:"port,omitempty"`
	Bind         string     `bson:"bind,omitempty" json:"bind,omitempty"`
	Bound        string     `bson:"bound,omitempty" json:"bound,omitempty"`
	Target       string     `bson:"target,omitempty" json:"target,omitempty"`
	Routes       []string   `bson:"routes,omitempty" json:"routes,omitempty"`
	UDP          bool       `bson:"udp,omitempty" json:"udp,omitempty"`
	TLS          bool       `bson:"tls,omitempty" json:"tls,omitempty"`
	OpenedBy     *uuid.UUID `bson:"opened_by,omitempty" json:"opened_by,omitempty"`
	OpenedByName string     `bson:"opened_by_name,omitempty" json:"opened_by_name,omitempty"`
	Streams      uint64     `bson:"streams,omitempty" json:"streams,omitempty"`
	Up           int64      `bson:"up,omitempty" json:"up,omitempty"`
	Down         int64      `bson:"down,omitempty" json:"down,omitempty"`

	// Delegation.
	Serves     []string                `bson:"serves,omitempty" json:"serves,omitempty"`
	Downstream []MinionSessionSpanPeer `bson:"downstream,omitempty" json:"downstream,omitempty"`
}

// MinionSessionSpan is one historical span or point marker on a session's
// timeline (standing, route, tunnel, or delegation).
type MinionSessionSpan struct {
	field.DefaultField `bson:",inline"`

	SpanID      uuid.UUID             `bson:"span_id" json:"span_id"`
	OperationID uuid.UUID             `bson:"operation_id" json:"operation_id"`
	SessionID   uuid.UUID             `bson:"session_id" json:"session_id"`
	Lane        string                `bson:"lane" json:"lane"`
	Kind        string                `bson:"kind" json:"kind"`
	Point       bool                  `bson:"point,omitempty" json:"point,omitempty"`
	StartedAt   time.Time             `bson:"started_at" json:"started_at"`
	EndedAt     *time.Time            `bson:"ended_at,omitempty" json:"ended_at,omitempty"`
	TaskID      *uuid.UUID            `bson:"task_id,omitempty" json:"task_id,omitempty"`
	Meta        MinionSessionSpanMeta `bson:"meta,omitempty" json:"meta,omitempty"`
}

// CoreRuntimeWindow records an interval during which core itself was not
// running, detected from its persistent heartbeat gap on startup.
type CoreRuntimeWindow struct {
	field.DefaultField `bson:",inline"`

	WindowID  uuid.UUID `bson:"window_id" json:"window_id"`
	StartedAt time.Time `bson:"started_at" json:"started_at"`
	EndedAt   time.Time `bson:"ended_at" json:"ended_at"`
}
