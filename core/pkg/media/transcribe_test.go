package media

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

func TestTranscriptionsHTTPURL(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"http://logos-transcriber:8000", "http://logos-transcriber:8000/v1/audio/transcriptions"},
		{"https://stt.internal:8443/v1", "https://stt.internal:8443/v1/audio/transcriptions"},
		{"ws://127.0.0.1:8099/v1/audio/transcriptions", "http://127.0.0.1:8099/v1/audio/transcriptions"},
	}
	for _, c := range cases {
		got, err := transcriptionsHTTPURL(c.in)
		if err != nil {
			t.Fatalf("transcriptionsHTTPURL(%q): %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("transcriptionsHTTPURL(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPCM16kResamplerAndSmartStereoDownmix(t *testing.T) {
	// 1. 48 kHz mono -> 16 kHz mono (exact 3:1 boxcar anti-aliased decimation).
	in48 := make([]byte, 4800*2)
	for i := 0; i < 4800; i++ {
		binary.LittleEndian.PutUint16(in48[i*2:], uint16(int16(3000)))
	}
	var r pcm16kResampler
	out16 := r.to16kMono(in48, 48000, 1)
	if len(out16) != 1600*2 {
		t.Fatalf("48k->16k len = %d, want %d", len(out16), 1600*2)
	}
	if got := int16(binary.LittleEndian.Uint16(out16[100:102])); got != 3000 {
		t.Fatalf("48k->16k sample = %d, want 3000", got)
	}

	// 2. Stereo with silent Right channel -> keeps Left at 100% unity gain (no -6 dB loss).
	singleSide := make([]byte, 800*4)
	for i := 0; i < 800; i++ {
		binary.LittleEndian.PutUint16(singleSide[i*4:], uint16(int16(4000)))
		binary.LittleEndian.PutUint16(singleSide[i*4+2:], 0)
	}
	var r2 pcm16kResampler
	outSingle := r2.to16kMono(singleSide, 16000, 2)
	if got := int16(binary.LittleEndian.Uint16(outSingle[0:2])); got != 4000 {
		t.Fatalf("single-sided stereo sample = %d, want 4000", got)
	}

	// 3. Phase-inverted stereo array (R = -L) -> does NOT cancel out to zero!
	inverted := make([]byte, 800*4)
	for i := 0; i < 800; i++ {
		s := int16(5000 * math.Sin(2*math.Pi*float64(i)/32))
		binary.LittleEndian.PutUint16(inverted[i*4:], uint16(s))
		binary.LittleEndian.PutUint16(inverted[i*4+2:], uint16(-s))
	}
	var r3 pcm16kResampler
	outInv := r3.to16kMono(inverted, 16000, 2)
	if isDigitalSilence(outInv) {
		t.Fatal("inverted-phase stereo cancelled to silence")
	}
}

func TestHallucinationAndOverlapFilters(t *testing.T) {
	if !isLikelyHallucination("RAS RAS RAS", -0.5, 0.1, 3.1) {
		t.Fatal("expected high compression_ratio repetition loop to be filtered")
	}
	if !isLikelyHallucination("Дякую за перегляд", -1.1, 0.88, 1.2) {
		t.Fatal("expected high no_speech_prob + low logprob hallucination to be filtered")
	}
	if isLikelyHallucination("Привіт, один два три.", -0.32, 0.05, 1.1) {
		t.Fatal("valid speech should not be filtered")
	}
	if got := deduplicateOverlapPrefix("перевірка зв'язку один два", "один два три чотири"); got != "три чотири" {
		t.Fatalf("deduplicateOverlapPrefix = %q, want %q", got, "три чотири")
	}
}

func TestLiveTranscriptionChunkedHTTPEndToEnd(t *testing.T) {
	var calls atomic.Int32
	gotAuth := make(chan string, 2)
	gotPrompt := make(chan string, 2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.FormValue("vad_filter") != "true" || r.FormValue("response_format") != "verbose_json" {
			http.Error(w, "missing vad_filter or verbose_json", http.StatusBadRequest)
			return
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wav, _ := io.ReadAll(f)
		_ = f.Close()
		if len(wav) < 44 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
			http.Error(w, "invalid WAV header", http.StatusBadRequest)
			return
		}

		n := calls.Add(1)
		select {
		case gotAuth <- r.Header.Get("Authorization"):
		default:
		}
		if p := r.FormValue("prompt"); p != "" {
			select {
			case gotPrompt <- p:
			default:
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = w.Write([]byte(`{
				"language": "uk",
				"segments": [
					{"start": 0.20, "end": 1.40, "text": " Привіт, перевірка. ", "avg_logprob": -0.25, "no_speech_prob": 0.02, "compression_ratio": 1.1},
					{"start": 1.50, "end": 2.00, "text": " Субтитры ", "avg_logprob": -1.20, "no_speech_prob": 0.92, "compression_ratio": 1.0}
				]
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"language": "uk",
			"segments": [
				{"start": 0.10, "end": 1.00, "text": " Друга фраза. ", "avg_logprob": -0.30, "no_speech_prob": 0.03, "compression_ratio": 1.1}
			]
		}`))
	}))
	defer srv.Close()

	svc := New(nil, nil, nil, DefaultConfig(), zap.NewNop())
	defer svc.Stop()

	taskID := uuid.New()
	sessionID := uuid.New()
	track := protocol.MediaTrack{ID: 1, Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: 16000, Channels: 1}
	headBytes, err := protocol.ResultData(protocol.MediaStream{Title: "Microphone", Tracks: []protocol.MediaTrack{track}})
	if err != nil {
		t.Fatal(err)
	}
	svc.Start(context.Background(), &models.MinionTask{
		TaskID:    taskID,
		SessionID: sessionID,
		Result:    protocol.ResultMediaStream,
	}, headBytes)

	// Attach a fast-timing liveTranscriber for deterministic unit-test speed.
	fastTimings := chunkTimings{
		minSamples:     1600, // 100 ms
		maxSamples:     8000, // 500 ms
		tailMinSamples: 800,  // 50 ms
		pauseSamples:   800,  // 50 ms
		overlapSamples: 400,
	}
	lt := startLiveTranscriberWithTimings(TranscriberConfig{
		URL:    srv.URL,
		APIKey: "secret-key",
		Model:  "Systran/faster-whisper-large-v3",
	}, fastTimings, track, func(ev TranscriptEvent) {
		svc.emitTranscript(taskID, ev)
	}, zap.NewNop())
	svc.mu.Lock()
	svc.streams[taskID].transcribers = map[uint64]*liveTranscriber{1: lt}
	svc.mu.Unlock()

	_, viewer, err := svc.Watch(context.Background(), taskID)
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Leave()

	makeToneFrame := func(amp int16, samples int) []byte {
		b := make([]byte, samples*2)
		for i := 0; i < samples; i++ {
			v := int16(float64(amp) * math.Sin(2*math.Pi*440*float64(i)/16000))
			binary.LittleEndian.PutUint16(b[i*2:], uint16(v))
		}
		return b
	}

	// Utterance 1: 100 ms loud tone + 50 ms quiet pause -> triggers pause flush!
	svc.Frame(context.Background(), sessionID, protocol.MediaItem{
		Task: taskID[:], Track: 1, TS: 1000, Key: true, Payload: makeToneFrame(6000, 1600),
	}, time.Now())
	svc.Frame(context.Background(), sessionID, protocol.MediaItem{
		Task: taskID[:], Track: 1, TS: 1100, Key: true, Payload: makeToneFrame(80, 800),
	}, time.Now())

	var first string
	deadline1 := time.After(3 * time.Second)
	for first == "" {
		select {
		case ev := <-viewer.Transcripts():
			if ev.Text != "" {
				first = ev.Text
			}
		case <-deadline1:
			t.Fatal("timed out waiting for first utterance transcript")
		}
	}
	if first != "Привіт, перевірка." {
		t.Fatalf("first utterance = %q, want %q", first, "Привіт, перевірка.")
	}

	// Utterance 2: another 100 ms tone + 50 ms pause -> triggers second flush with prompt!
	svc.Frame(context.Background(), sessionID, protocol.MediaItem{
		Task: taskID[:], Track: 1, TS: 2000, Key: true, Payload: makeToneFrame(6000, 1600),
	}, time.Now())
	svc.Frame(context.Background(), sessionID, protocol.MediaItem{
		Task: taskID[:], Track: 1, TS: 2100, Key: true, Payload: makeToneFrame(80, 800),
	}, time.Now())

	var second string
	deadline2 := time.After(3 * time.Second)
	for second == "" {
		select {
		case ev := <-viewer.Transcripts():
			if ev.Text != "" {
				second = ev.Text
			}
		case <-deadline2:
			t.Fatal("timed out waiting for second utterance transcript")
		}
	}
	if second != "Друга фраза." {
		t.Fatalf("second utterance = %q, want %q", second, "Друга фраза.")
	}

	select {
	case auth := <-gotAuth:
		if auth != "Bearer secret-key" {
			t.Fatalf("Authorization = %q, want Bearer secret-key", auth)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Authorization header")
	}

	select {
	case p := <-gotPrompt:
		if p != "Привіт, перевірка." {
			t.Fatalf("second chunk prompt = %q, want %q", p, "Привіт, перевірка.")
		}
	case <-time.After(time.Second):
		t.Fatal("expected high-confidence first line to be passed as prompt to second chunk")
	}

	// Late-joining viewer receives history immediately.
	_, lateViewer, err := svc.Watch(context.Background(), taskID)
	if err != nil {
		t.Fatal(err)
	}
	defer lateViewer.Leave()
	ev1 := <-lateViewer.Transcripts()
	ev2 := <-lateViewer.Transcripts()
	if ev1.Text != "Привіт, перевірка." || ev2.Text != "Друга фраза." {
		t.Fatalf("late viewer history = [%q, %q]", ev1.Text, ev2.Text)
	}
}
