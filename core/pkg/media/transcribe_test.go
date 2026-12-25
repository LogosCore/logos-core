package media

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	gws "github.com/gorilla/websocket"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

func TestRealtimeWSURL(t *testing.T) {
	cases := []struct {
		url, model, want string
	}{
		{"http://logos-transcriber:8000", "Systran/faster-whisper-small", "ws://logos-transcriber:8000/v1/realtime?model=Systran%2Ffaster-whisper-small"},
		{"https://stt.internal:8443/v1", "large-v3-turbo", "wss://stt.internal:8443/v1/realtime?model=large-v3-turbo"},
		{"ws://127.0.0.1:8099/v1/realtime", "", "ws://127.0.0.1:8099/v1/realtime?model=Systran%2Ffaster-whisper-small"},
	}
	for _, c := range cases {
		got, err := realtimeWSURL(TranscriberConfig{URL: c.url, Model: c.model})
		if err != nil {
			t.Fatalf("realtimeWSURL(%q): %v", c.url, err)
		}
		if got != c.want {
			t.Fatalf("realtimeWSURL(%q) = %q, want %q", c.url, got, c.want)
		}
	}
}

func TestPCMResampler(t *testing.T) {
	// 100 ms of 16 kHz mono (1600 samples) -> ~2400 samples at 24 kHz (4800 bytes).
	in := make([]byte, 1600*2)
	for i := 0; i < 1600; i++ {
		binary.LittleEndian.PutUint16(in[i*2:], uint16(int16(1000)))
	}
	var r pcmResampler
	out := r.resampleTo24kMono(in, 16000, 1)
	if len(out) < 4790 || len(out) > 4810 {
		t.Fatalf("16k->24k len = %d bytes, want ~4800", len(out))
	}
	// Verify constant signal stays constant.
	mid := int16(binary.LittleEndian.Uint16(out[len(out)/2&^1:]))
	if mid < 995 || mid > 1005 {
		t.Fatalf("constant sample = %d, want 1000", mid)
	}

	// 100 ms of 48 kHz stereo (4800 frames) -> ~2400 mono samples at 24 kHz (4800 bytes).
	stereo := make([]byte, 4800*4)
	for i := 0; i < 4800; i++ {
		binary.LittleEndian.PutUint16(stereo[i*4:], uint16(int16(2000)))
		binary.LittleEndian.PutUint16(stereo[i*4+2:], uint16(int16(4000)))
	}
	var r2 pcmResampler
	out2 := r2.resampleTo24kMono(stereo, 48000, 2)
	if len(out2) < 4790 || len(out2) > 4810 {
		t.Fatalf("48k stereo->24k mono len = %d bytes, want ~4800", len(out2))
	}
	mid2 := int16(binary.LittleEndian.Uint16(out2[len(out2)/2&^1:]))
	if mid2 < 2995 || mid2 > 3005 {
		t.Fatalf("stereo average sample = %d, want 3000", mid2)
	}
}

func TestLiveTranscriptionEndToEnd(t *testing.T) {
	upgrader := gws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	gotAuth := make(chan string, 1)
	gotUpdate := make(chan map[string]any, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/realtime" {
			http.NotFound(w, r)
			return
		}
		gotAuth <- r.Header.Get("Authorization")
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var msg map[string]any
			if err := json.Unmarshal(raw, &msg); err != nil {
				continue
			}
			switch msg["type"] {
			case "session.update":
				select {
				case gotUpdate <- msg:
				default:
				}
			case "input_audio_buffer.append":
				_ = conn.WriteJSON(map[string]any{"type": "input_audio_buffer.speech_started"})
				_ = conn.WriteJSON(map[string]any{"type": "input_audio_buffer.speech_stopped"})
				_ = conn.WriteJSON(map[string]any{
					"type":       "conversation.item.input_audio_transcription.completed",
					"transcript": "  hello from live mic  ",
				})
				return
			}
		}
	}))
	defer srv.Close()

	svc := New(nil, nil, nil, DefaultConfig(), zap.NewNop()).WithTranscriber(TranscriberConfig{
		URL:    srv.URL,
		APIKey: "secret-key",
		Model:  "Systran/faster-whisper-small",
	})
	defer svc.Stop()

	taskID := uuid.New()
	sessionID := uuid.New()
	headBytes, err := protocol.ResultData(protocol.MediaStream{
		Title: "Microphone",
		Tracks: []protocol.MediaTrack{
			{ID: 1, Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: 16000, Channels: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.Start(context.Background(), &models.MinionTask{
		TaskID:    taskID,
		SessionID: sessionID,
		Result:    protocol.ResultMediaStream,
	}, headBytes)

	_, viewer, err := svc.Watch(context.Background(), taskID)
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Leave()
	if !viewer.Transcribing() {
		t.Fatalf("expected viewer.Transcribing() == true")
	}

	// Send 150 ms of 16 kHz mono PCM16LE (exceeds 100 ms flush threshold).
	pcm := make([]byte, 2400*2)
	svc.Frame(context.Background(), sessionID, protocol.MediaItem{
		Task:    taskID[:],
		Track:   1,
		TS:      1250,
		Key:     true,
		Payload: pcm,
	}, time.Now())

	select {
	case auth := <-gotAuth:
		if auth != "Bearer secret-key" {
			t.Fatalf("Authorization = %q, want Bearer secret-key", auth)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for realtime WS dial")
	}

	select {
	case upd := <-gotUpdate:
		raw, _ := json.Marshal(upd)
		if !strings.Contains(string(raw), `"create_response":false`) {
			t.Fatalf("session.update missing create_response:false: %s", raw)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for session.update")
	}

	deadline := time.After(3 * time.Second)
	var gotText string
	for gotText == "" {
		select {
		case ev := <-viewer.Transcripts():
			if ev.Text != "" {
				gotText = ev.Text
				if ev.Track != 1 || ev.TS != 1250 {
					t.Fatalf("unexpected transcript event metadata: %+v", ev)
				}
			}
		case <-deadline:
			t.Fatal("timed out waiting for transcript event on viewer")
		}
	}
	if gotText != "hello from live mic" {
		t.Fatalf("transcript = %q, want %q", gotText, "hello from live mic")
	}

	// A viewer joining mid-stream should immediately receive history.
	_, lateViewer, err := svc.Watch(context.Background(), taskID)
	if err != nil {
		t.Fatal(err)
	}
	defer lateViewer.Leave()
	select {
	case ev := <-lateViewer.Transcripts():
		if ev.Text != "hello from live mic" {
			t.Fatalf("late viewer history = %q, want %q", ev.Text, "hello from live mic")
		}
	case <-time.After(time.Second):
		t.Fatal("late viewer did not receive transcript history")
	}
}
