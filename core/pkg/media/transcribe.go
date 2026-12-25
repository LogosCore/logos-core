package media

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// TranscriberConfig configures an external OpenAI-compatible Realtime STT
// server (e.g. Speaches at http://logos-transcriber:8000).
type TranscriberConfig struct {
	URL      string
	APIKey   string
	Model    string
	Language string
}

// TranscriptEvent is a live transcription update pushed to a stream's viewers.
type TranscriptEvent struct {
	Track  uint64 `json:"track"`
	TS     uint64 `json:"ts"`
	Text   string `json:"text,omitempty"`
	Speech *bool  `json:"speech,omitempty"`
	Error  string `json:"error,omitempty"`
}

const (
	realtimeTargetRate     = 24000 // OpenAI/Speaches /v1/realtime expects 24 kHz mono PCM16LE.
	realtimeChunkSamples   = 2400  // 100 ms at 24 kHz (4800 bytes).
	transcribeQueueFrames  = 128
	transcribeHistoryLimit = 200
	transcribeDialTimeout  = 10 * time.Second
	transcribeWriteWait    = 10 * time.Second
	transcribeReconnectMin = 2 * time.Second
	transcribeReconnectMax = 15 * time.Second
)

type pcmFrame struct {
	ts      uint64
	payload []byte
}

// liveTranscriber streams one audio track's PCM16LE frames to a remote
// /v1/realtime WebSocket server and emits TranscriptEvents back to the stream.
type liveTranscriber struct {
	cfg      TranscriberConfig
	track    protocol.MediaTrack
	emit     func(TranscriptEvent)
	logger   *zap.Logger
	frames   chan pcmFrame
	cancel   context.CancelFunc
	done     chan struct{}
	closeOne sync.Once

	tsMu       sync.Mutex
	lastTS     uint64
	speechTS   uint64
	hasSpeechT bool
	speaking   bool
}

func startLiveTranscriber(cfg TranscriberConfig, track protocol.MediaTrack, emit func(TranscriptEvent), logger *zap.Logger) *liveTranscriber {
	ctx, cancel := context.WithCancel(context.Background())
	lt := &liveTranscriber{
		cfg:    cfg,
		track:  track,
		emit:   emit,
		logger: logger.Named("transcribe"),
		frames: make(chan pcmFrame, transcribeQueueFrames),
		cancel: cancel,
		done:   make(chan struct{}),
	}
	go lt.run(ctx)
	return lt
}

// push enqueues a PCM16LE frame without blocking media.Service.Frame.
func (lt *liveTranscriber) push(ts uint64, payload []byte) {
	if len(payload) == 0 {
		return
	}
	cp := make([]byte, len(payload))
	copy(cp, payload)
	select {
	case lt.frames <- pcmFrame{ts: ts, payload: cp}:
	default:
		// Drop oldest/newest if the remote GPU server is temporarily backed up.
	}
}

func (lt *liveTranscriber) close() {
	lt.closeOne.Do(func() {
		lt.cancel()
	})
}

func (lt *liveTranscriber) setLastTS(ts uint64) {
	lt.tsMu.Lock()
	lt.lastTS = ts
	lt.tsMu.Unlock()
}

func (lt *liveTranscriber) markSpeechStart() uint64 {
	lt.tsMu.Lock()
	defer lt.tsMu.Unlock()
	lt.speechTS = lt.lastTS
	lt.hasSpeechT = true
	lt.speaking = true
	return lt.speechTS
}

func (lt *liveTranscriber) clearSpeaking() bool {
	lt.tsMu.Lock()
	defer lt.tsMu.Unlock()
	was := lt.speaking
	lt.speaking = false
	return was
}

func (lt *liveTranscriber) consumeSpeechTS() uint64 {
	lt.tsMu.Lock()
	defer lt.tsMu.Unlock()
	if lt.hasSpeechT {
		lt.hasSpeechT = false
		return lt.speechTS
	}
	return lt.lastTS
}

func (lt *liveTranscriber) run(ctx context.Context) {
	defer close(lt.done)
	backoff := transcribeReconnectMin
	for {
		if ctx.Err() != nil {
			return
		}
		connectedAt := time.Now()
		err := lt.session(ctx)
		if lt.clearSpeaking() {
			speaking := false
			lt.emit(TranscriptEvent{Track: lt.track.ID, TS: lt.lastTSValue(), Speech: &speaking})
		}
		if ctx.Err() != nil {
			return
		}
		if time.Since(connectedAt) > 30*time.Second {
			backoff = transcribeReconnectMin
		}
		if err != nil {
			lt.logger.Warn("Realtime transcription session ended; reconnecting",
				zap.Uint64("track", lt.track.ID),
				zap.Duration("backoff", backoff),
				zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		lt.drainStaleFrames()
		backoff = min(backoff*2, transcribeReconnectMax)
	}
}

func realtimeWSURL(cfg TranscriberConfig) (string, error) {
	u, err := url.Parse(strings.TrimSpace(cfg.URL))
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported transcriber scheme %q", u.Scheme)
	}
	p := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(p, "/v1/realtime"):
	case strings.HasSuffix(p, "/v1"):
		p += "/realtime"
	default:
		p += "/v1/realtime"
	}
	u.Path = p
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = "Systran/faster-whisper-small"
	}
	q := u.Query()
	q.Set("model", model)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (lt *liveTranscriber) session(ctx context.Context) error {
	wsURL, err := realtimeWSURL(lt.cfg)
	if err != nil {
		return err
	}
	hdr := http.Header{}
	if lt.cfg.APIKey != "" {
		hdr.Set("Authorization", "Bearer "+lt.cfg.APIKey)
	}
	dialer := gws.Dialer{HandshakeTimeout: transcribeDialTimeout}
	conn, resp, err := dialer.DialContext(ctx, wsURL, hdr)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	// Configure transcription-only mode: disable LLM response generation and
	// point input_audio_transcription at the configured Whisper model.
	model := strings.TrimSpace(lt.cfg.Model)
	if model == "" {
		model = "Systran/faster-whisper-small"
	}
	// Always pass "language" (even "" for auto-detect): Speaches initializes
	// realtime sessions with language="en" and keeps it if the field is omitted.
	transcriptionCfg := map[string]any{
		"model":    model,
		"language": lt.cfg.Language,
	}
	sessionUpdate := map[string]any{
		"type": "session.update",
		"session": map[string]any{
			"input_audio_transcription": transcriptionCfg,
			"turn_detection": map[string]any{
				"type":                "server_vad",
				"threshold":           0.5,
				"silence_duration_ms": 600,
				"create_response":     false,
			},
		},
	}
	_ = conn.SetWriteDeadline(time.Now().Add(transcribeWriteWait))
	if err := conn.WriteJSON(sessionUpdate); err != nil {
		return fmt.Errorf("session.update: %w", err)
	}

	readErr := make(chan error, 1)
	go func() {
		readErr <- lt.readLoop(conn)
	}()

	srcRate := int(lt.track.Rate)
	if srcRate <= 0 {
		srcRate = 16000
	}
	channels := int(lt.track.Channels)
	if channels <= 0 {
		channels = 1
	}

	var (
		resampler pcmResampler
		pending   []byte
	)
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		ev := map[string]string{
			"type":  "input_audio_buffer.append",
			"audio": base64.StdEncoding.EncodeToString(pending),
		}
		pending = pending[:0]
		_ = conn.SetWriteDeadline(time.Now().Add(transcribeWriteWait))
		return conn.WriteJSON(ev)
	}

	const chunkBytes = realtimeChunkSamples * 2
	for {
		select {
		case <-ctx.Done():
			_ = conn.WriteControl(gws.CloseMessage, gws.FormatCloseMessage(gws.CloseNormalClosure, ""), time.Now().Add(time.Second))
			return ctx.Err()
		case err := <-readErr:
			return err
		case f := <-lt.frames:
			lt.setLastTS(f.ts)
			pcm24 := resampler.resampleTo24kMono(f.payload, srcRate, channels)
			if len(pcm24) == 0 {
				continue
			}
			pending = append(pending, pcm24...)
			if len(pending) >= chunkBytes {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
}

type realtimeServerEvent struct {
	Type       string `json:"type"`
	Transcript string `json:"transcript"`
	Error      *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (lt *liveTranscriber) readLoop(conn *gws.Conn) error {
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var ev realtimeServerEvent
		if err := json.Unmarshal(raw, &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "input_audio_buffer.speech_started":
			speaking := true
			ts := lt.markSpeechStart()
			lt.emit(TranscriptEvent{Track: lt.track.ID, TS: ts, Speech: &speaking})
		case "input_audio_buffer.speech_stopped":
			lt.clearSpeaking()
			speaking := false
			lt.emit(TranscriptEvent{Track: lt.track.ID, TS: lt.lastTSValue(), Speech: &speaking})
		case "conversation.item.input_audio_transcription.completed":
			text := strings.TrimSpace(ev.Transcript)
			ts := lt.consumeSpeechTS()
			if text != "" {
				lt.emit(TranscriptEvent{Track: lt.track.ID, TS: ts, Text: text})
			}
		case "error":
			if ev.Error != nil && ev.Error.Message != "" {
				lt.logger.Warn("Realtime transcriber error event", zap.Uint64("track", lt.track.ID), zap.String("message", ev.Error.Message))
			}
		}
	}
}

func (lt *liveTranscriber) drainStaleFrames() {
	for {
		select {
		case <-lt.frames:
		default:
			return
		}
	}
}

func (lt *liveTranscriber) lastTSValue() uint64 {
	lt.tsMu.Lock()
	defer lt.tsMu.Unlock()
	return lt.lastTS
}

// pcmResampler converts interleaved signed 16-bit LE PCM (any sample rate &
// channel count) to mono 24 kHz signed 16-bit LE PCM using linear interpolation.
type pcmResampler struct {
	frac       float64
	lastSample float64
	hasLast    bool
}

func (r *pcmResampler) resampleTo24kMono(in []byte, srcRate, channels int) []byte {
	if srcRate <= 0 || channels <= 0 {
		return nil
	}
	frameBytes := channels * 2
	n := len(in) / frameBytes
	if n == 0 {
		return nil
	}
	mono := make([]float64, n)
	for i := 0; i < n; i++ {
		var sum int32
		off := i * frameBytes
		for c := 0; c < channels; c++ {
			sum += int32(int16(binary.LittleEndian.Uint16(in[off+c*2:])))
		}
		mono[i] = float64(sum) / float64(channels)
	}

	// Fast path when already 24 kHz.
	if srcRate == realtimeTargetRate {
		out := make([]byte, n*2)
		for i, s := range mono {
			binary.LittleEndian.PutUint16(out[i*2:], uint16(clampInt16(s)))
		}
		r.lastSample = mono[n-1]
		r.hasLast = true
		r.frac = 0
		return out
	}

	step := float64(srcRate) / float64(realtimeTargetRate)
	pos := r.frac
	est := int(float64(n)/step) + 4
	out := make([]byte, 0, est*2)
	for pos < float64(n) {
		idx := int(pos)
		t := pos - float64(idx)
		var s0, s1 float64
		if idx == 0 && !r.hasLast {
			s0 = mono[0]
			s1 = mono[0]
		} else if idx == 0 {
			s0 = r.lastSample
			s1 = mono[0]
		} else {
			s0 = mono[idx-1]
			s1 = mono[idx]
		}
		sample := s0 + (s1-s0)*t
		out = binary.LittleEndian.AppendUint16(out, uint16(clampInt16(sample)))
		pos += step
	}
	r.frac = pos - float64(n)
	r.lastSample = mono[n-1]
	r.hasLast = true
	return out
}

func clampInt16(v float64) int16 {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return int16(v)
}
