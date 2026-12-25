package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// TranscriberConfig configures an external OpenAI-compatible STT server
// (e.g. logos-transcriber / Speaches at http://logos-transcriber:8000).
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
	whisperTargetRate      = 16000 // Whisper and Silero VAD native sample rate (16 kHz mono PCM16LE).
	transcribeQueueFrames  = 256
	transcribeHistoryLimit = 200
	transcribeHTTPTimeout  = 30 * time.Second
	transcribeFlushTimeout = 8 * time.Second
	maxPromptBytes         = 180

	// Dead-mic digital silence gate: max absolute int16 sample below ~ -55 dBFS
	// is skipped locally without calling the GPU. Any real room audio (even low
	// SNR speech in loud ambient noise) is sent with vad_filter=true so Silero
	// VAD on the server decides.
	digitalSilencePeak = 60
)

type chunkTimings struct {
	minSamples     int // Minimum buffered samples before flushing on a natural pause (3.5s = 56000).
	maxSamples     int // Hard ceiling before forcing a valley split (10s = 160000).
	tailMinSamples int // Minimum buffered samples to flush when stream ends (0.5s = 8000).
	pauseSamples   int // Quiet valley duration that triggers a clean pause flush (0.3s = 4800).
	overlapSamples int // Pre-roll kept when forced to split at maxSamples mid-speech (0.25s = 4000).
}

func defaultChunkTimings() chunkTimings {
	return chunkTimings{
		minSamples:     whisperTargetRate * 3500 / 1000,
		maxSamples:     whisperTargetRate * 10000 / 1000,
		tailMinSamples: whisperTargetRate * 500 / 1000,
		pauseSamples:   whisperTargetRate * 300 / 1000,
		overlapSamples: whisperTargetRate * 250 / 1000,
	}
}

type pcmFrame struct {
	ts      uint64
	payload []byte
}

// liveTranscriber buffers one audio track's frames as anti-aliased 16 kHz mono
// PCM16LE, splits on natural pauses (3.5s–10s windows), and posts WAV chunks
// to POST /v1/audio/transcriptions (verbose_json + vad_filter=true).
type liveTranscriber struct {
	cfg     TranscriberConfig
	timings chunkTimings
	url     string
	track   protocol.MediaTrack
	emit    func(TranscriptEvent)
	logger  *zap.Logger
	client  *http.Client

	frames    chan pcmFrame
	stopInput chan struct{}
	cancel    context.CancelFunc
	done      chan struct{}
	stopOnce  sync.Once
	abortOnce sync.Once
}

func startLiveTranscriber(cfg TranscriberConfig, track protocol.MediaTrack, emit func(TranscriptEvent), logger *zap.Logger) *liveTranscriber {
	return startLiveTranscriberWithTimings(cfg, defaultChunkTimings(), track, emit, logger)
}

func startLiveTranscriberWithTimings(cfg TranscriberConfig, timings chunkTimings, track protocol.MediaTrack, emit func(TranscriptEvent), logger *zap.Logger) *liveTranscriber {
	endpoint, err := transcriptionsHTTPURL(cfg.URL)
	if err != nil {
		logger.Warn("Invalid transcriber URL; live transcription disabled", zap.String("url", cfg.URL), zap.Error(err))
		return nil
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = "Systran/faster-whisper-small"
	}
	ctx, cancel := context.WithCancel(context.Background())
	lt := &liveTranscriber{
		cfg:       cfg,
		timings:   timings,
		url:       endpoint,
		track:     track,
		emit:      emit,
		logger:    logger.Named("transcribe"),
		client:    &http.Client{Timeout: transcribeHTTPTimeout},
		frames:    make(chan pcmFrame, transcribeQueueFrames),
		stopInput: make(chan struct{}),
		cancel:    cancel,
		done:      make(chan struct{}),
	}
	go lt.run(ctx)
	return lt
}

// push enqueues a PCM16LE frame without blocking media.Service.Frame.
func (lt *liveTranscriber) push(ts uint64, payload []byte) {
	if lt == nil || len(payload) == 0 {
		return
	}
	select {
	case <-lt.stopInput:
		return
	default:
	}
	cp := make([]byte, len(payload))
	copy(cp, payload)
	select {
	case lt.frames <- pcmFrame{ts: ts, payload: cp}:
	default:
	}
}

// finish signals that the stream ended normally: flushes any remaining speech
// tail asynchronously.
func (lt *liveTranscriber) finish() {
	if lt == nil {
		return
	}
	lt.stopOnce.Do(func() {
		close(lt.stopInput)
	})
}

// close aborts immediately (used when core itself is shutting down).
func (lt *liveTranscriber) close() {
	if lt == nil {
		return
	}
	lt.finish()
	lt.abortOnce.Do(func() {
		lt.cancel()
	})
}

func transcriptionsHTTPURL(rawURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	case "ws":
		u.Scheme = "http"
	case "wss":
		u.Scheme = "https"
	default:
		return "", fmt.Errorf("unsupported transcriber scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("transcriber URL missing host")
	}
	p := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(p, "/v1/audio/transcriptions"):
	case strings.HasSuffix(p, "/v1"):
		p += "/audio/transcriptions"
	default:
		p += "/v1/audio/transcriptions"
	}
	u.Path = p
	u.RawQuery = ""
	return u.String(), nil
}

type chunkJob struct {
	startTS uint64
	pcm     []byte // 16 kHz mono PCM16LE
}

func (lt *liveTranscriber) run(ctx context.Context) {
	defer close(lt.done)

	srcRate := int(lt.track.Rate)
	if srcRate <= 0 {
		srcRate = whisperTargetRate
	}
	channels := int(lt.track.Channels)
	if channels <= 0 {
		channels = 1
	}

	// Single worker processes WAV chunks sequentially so `prompt` carries
	// context from one utterance to the next and GPU concurrency stays bounded.
	jobs := make(chan chunkJob, 4)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		lt.worker(ctx, jobs)
	}()

	var (
		resampler   pcm16kResampler
		buf         []byte // 16 kHz mono PCM16LE (2 bytes per sample)
		bufStartTS  uint64
		bufHasStart bool
		lastTS      uint64

		// Cosmetic UI activity & pause-valley tracking (never drops audio).
		floorDB      = -50.0
		peakDB       = -50.0
		quietSamples int
		uiSpeaking   bool
		uiHold       int
	)

	setUISpeaking := func(active bool, ts uint64) {
		if uiSpeaking == active {
			return
		}
		uiSpeaking = active
		v := active
		lt.emit(TranscriptEvent{Track: lt.track.ID, TS: ts, Speech: &v})
	}

	enqueue := func(pcm []byte, startTS uint64) {
		if len(pcm) == 0 || isDigitalSilence(pcm) {
			return
		}
		cp := make([]byte, len(pcm))
		copy(cp, pcm)
		select {
		case jobs <- chunkJob{startTS: startTS, pcm: cp}:
		case <-ctx.Done():
		default:
			// Remote transcriber is backed up (>4 chunks queued); drop oldest
			// queued chunk so live transcription catches up to real time.
			select {
			case <-jobs:
			default:
			}
			select {
			case jobs <- chunkJob{startTS: startTS, pcm: cp}:
			default:
			}
		}
	}

	handleFrame := func(f pcmFrame) {
		lastTS = f.ts
		pcm := resampler.to16kMono(f.payload, srcRate, channels)
		if len(pcm) == 0 {
			return
		}
		samples := len(pcm) / 2
		if !bufHasStart {
			bufStartTS = f.ts
			bufHasStart = true
			peakDB = -60.0
		}
		buf = append(buf, pcm...)

		db := rmsDBFS(pcm)
		if db < floorDB {
			floorDB = floorDB*0.8 + db*0.2
		} else {
			floorDB = floorDB*0.995 + db*0.005
		}
		if db > peakDB {
			peakDB = db
		} else {
			peakDB = max(floorDB, peakDB-0.15)
		}

		// UI speaking badge: active when energy rises noticeably above local floor.
		if db >= max(-48.0, floorDB+6.0) {
			uiHold = whisperTargetRate * 600 / 1000
			setUISpeaking(true, f.ts)
		} else if uiSpeaking {
			uiHold -= samples
			if uiHold <= 0 {
				setUISpeaking(false, f.ts)
			}
		}

		// Pause-valley detection: relative dip below recent peak or near floor.
		valleyThresh := max(floorDB+3.5, peakDB-12.0)
		if db <= valleyThresh {
			quietSamples += samples
		} else {
			quietSamples = 0
		}

		bufferedSamples := len(buf) / 2
		if bufferedSamples >= lt.timings.minSamples && quietSamples >= lt.timings.pauseSamples {
			enqueue(buf, bufStartTS)
			buf = buf[:0]
			bufHasStart = false
			quietSamples = 0
			return
		}

		if bufferedSamples >= lt.timings.maxSamples {
			splitSample := findQuietestValleySample(buf, bufferedSamples)
			cutBytes := splitSample * 2
			enqueue(buf[:cutBytes], bufStartTS)

			// Keep a short overlap pre-roll into the next chunk so a word near
			// the forced cut isn't clipped.
			keepFromSample := max(0, splitSample-lt.timings.overlapSamples)
			keepFromBytes := keepFromSample * 2
			rem := make([]byte, len(buf)-keepFromBytes)
			copy(rem, buf[keepFromBytes:])
			buf = rem
			bufStartTS += uint64(keepFromSample * 1000 / whisperTargetRate)
			bufHasStart = len(buf) > 0
			quietSamples = 0
			peakDB = floorDB + 6.0
		}
	}

	for {
		select {
		case <-ctx.Done():
			setUISpeaking(false, lastTS)
			close(jobs)
			<-workerDone
			return
		case f := <-lt.frames:
			handleFrame(f)
		case <-lt.stopInput:
			// Drain remaining queued frames and flush final tail.
			for {
				select {
				case f := <-lt.frames:
					handleFrame(f)
					continue
				default:
				}
				break
			}
			setUISpeaking(false, lastTS)
			if len(buf)/2 >= lt.timings.tailMinSamples {
				enqueue(buf, bufStartTS)
			}
			close(jobs)
			select {
			case <-workerDone:
			case <-ctx.Done():
			case <-time.After(transcribeFlushTimeout):
				lt.cancel()
				<-workerDone
			}
			return
		}
	}
}

func (lt *liveTranscriber) worker(ctx context.Context, jobs <-chan chunkJob) {
	var (
		lastPrompt  string
		lastEmitted string
	)
	for job := range jobs {
		if ctx.Err() != nil {
			return
		}
		segs, promptCandidate, err := lt.transcribeWAVChunk(ctx, job.pcm, lastPrompt)
		if err != nil {
			if ctx.Err() == nil {
				lt.logger.Warn("Live audio chunk transcription failed",
					zap.Uint64("track", lt.track.ID),
					zap.Error(err))
			}
			continue
		}
		if promptCandidate != "" {
			lastPrompt = trimPromptTail(lastPrompt + " " + promptCandidate)
		}
		for _, seg := range segs {
			text := deduplicateOverlapPrefix(lastEmitted, seg.text)
			if text == "" {
				continue
			}
			lastEmitted = text
			ts := job.startTS + uint64(max(0, seg.startMs))
			lt.emit(TranscriptEvent{
				Track: lt.track.ID,
				TS:    ts,
				Text:  text,
			})
		}
	}
}

type liveSegment struct {
	startMs int64
	text    string
}

type verboseWhisperResponse struct {
	Language string `json:"language"`
	Text     string `json:"text"`
	Segments []struct {
		Start            float64 `json:"start"`
		End              float64 `json:"end"`
		Text             string  `json:"text"`
		AvgLogprob       float64 `json:"avg_logprob"`
		NoSpeechProb     float64 `json:"no_speech_prob"`
		CompressionRatio float64 `json:"compression_ratio"`
	} `json:"segments"`
}

func (lt *liveTranscriber) transcribeWAVChunk(ctx context.Context, pcm16kMono []byte, prompt string) ([]liveSegment, string, error) {
	wav := encodeWAV16kMono(pcm16kMono)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "chunk.wav")
	if err != nil {
		return nil, "", err
	}
	if _, err := fw.Write(wav); err != nil {
		return nil, "", err
	}
	_ = mw.WriteField("model", lt.cfg.Model)
	_ = mw.WriteField("response_format", "verbose_json")
	_ = mw.WriteField("vad_filter", "true")
	_ = mw.WriteField("temperature", "0")
	if lt.cfg.Language != "" {
		_ = mw.WriteField("language", lt.cfg.Language)
	}
	if prompt != "" {
		_ = mw.WriteField("prompt", prompt)
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, lt.url, &body)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if lt.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+lt.cfg.APIKey)
	}

	resp, err := lt.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, "", fmt.Errorf("%s: %s", resp.Status, bytes.TrimSpace(msg))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "", err
	}
	var parsed verboseWhisperResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, "", err
	}

	if len(parsed.Segments) == 0 {
		text := strings.TrimSpace(parsed.Text)
		if text == "" {
			return nil, "", nil
		}
		return []liveSegment{{startMs: 0, text: text}}, "", nil
	}

	var (
		out        []liveSegment
		goodPrompt []string
	)
	for _, s := range parsed.Segments {
		text := strings.TrimSpace(s.Text)
		if isLikelyHallucination(text, s.AvgLogprob, s.NoSpeechProb, s.CompressionRatio) {
			continue
		}
		out = append(out, liveSegment{
			startMs: int64(math.Round(max(0, s.Start) * 1000)),
			text:    text,
		})
		// Only feed high-confidence speech into the rolling prompt to prevent
		// Whisper prompt-poisoning feedback loops.
		if s.AvgLogprob > -0.75 && s.NoSpeechProb < 0.50 && (s.CompressionRatio == 0 || s.CompressionRatio < 2.2) {
			goodPrompt = append(goodPrompt, text)
		}
	}
	return out, strings.Join(goodPrompt, " "), nil
}

// isLikelyHallucination filters low-confidence noise hallucinations and token
// repetition loops returned by Whisper verbose_json.
func isLikelyHallucination(text string, avgLogprob, noSpeechProb, compressionRatio float64) bool {
	if text == "" {
		return true
	}
	if compressionRatio > 2.6 {
		return true
	}
	if avgLogprob != 0 && avgLogprob < -1.35 {
		return true
	}
	if noSpeechProb > 0.80 && avgLogprob < -0.85 {
		return true
	}
	if noSpeechProb > 0.60 && len([]rune(strings.Trim(text, " .,!?…-—"))) <= 1 {
		return true
	}
	return false
}

func trimPromptTail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxPromptBytes {
		return s
	}
	s = s[len(s)-maxPromptBytes:]
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	if idx := strings.IndexByte(s, ' '); idx >= 0 && idx+1 < len(s) {
		s = s[idx+1:]
	}
	return strings.TrimSpace(s)
}

// deduplicateOverlapPrefix trims an exact 1–4 word overlap when a forced 10s
// cut repeated the trailing words of the previous chunk.
func deduplicateOverlapPrefix(prev, curr string) string {
	curr = strings.TrimSpace(curr)
	if prev == "" || curr == "" {
		return curr
	}
	if strings.EqualFold(prev, curr) {
		return ""
	}
	prevWords := strings.Fields(prev)
	currWords := strings.Fields(curr)
	maxK := min(4, min(len(prevWords), len(currWords)))
	for k := maxK; k >= 2; k-- {
		match := true
		for i := 0; i < k; i++ {
			pw := strings.Trim(prevWords[len(prevWords)-k+i], ".,!?")
			cw := strings.Trim(currWords[i], ".,!?")
			if !strings.EqualFold(pw, cw) {
				match = false
				break
			}
		}
		if match {
			return strings.TrimSpace(strings.Join(currWords[k:], " "))
		}
	}
	return curr
}

func encodeWAV16kMono(pcm []byte) []byte {
	dataLen := uint32(len(pcm))
	out := make([]byte, 44+len(pcm))
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], 36+dataLen)
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16) // PCM fmt chunk size
	binary.LittleEndian.PutUint16(out[20:22], 1)  // AudioFormat = PCM
	binary.LittleEndian.PutUint16(out[22:24], 1)  // NumChannels = 1
	binary.LittleEndian.PutUint32(out[24:28], whisperTargetRate)
	binary.LittleEndian.PutUint32(out[28:32], whisperTargetRate*2) // ByteRate
	binary.LittleEndian.PutUint16(out[32:34], 2)                   // BlockAlign
	binary.LittleEndian.PutUint16(out[34:36], 16)                  // BitsPerSample
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], dataLen)
	copy(out[44:], pcm)
	return out
}

func isDigitalSilence(pcm []byte) bool {
	for i := 0; i+1 < len(pcm); i += 2 {
		v := int(int16(binary.LittleEndian.Uint16(pcm[i:])))
		if v < 0 {
			v = -v
		}
		if v >= digitalSilencePeak {
			return false
		}
	}
	return true
}

func rmsDBFS(pcm []byte) float64 {
	n := len(pcm) / 2
	if n == 0 {
		return -96.0
	}
	var sum float64
	for i := 0; i < n; i++ {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i*2:]))) / 32768.0
		sum += v * v
	}
	rms := math.Sqrt(sum / float64(n))
	if rms <= 1e-5 {
		return -96.0
	}
	return 20 * math.Log10(rms)
}

// findQuietestValleySample finds the quietest 100 ms window inside the last
// 1.5s of buf so forced 10s cuts land in the lowest-energy gap.
func findQuietestValleySample(buf []byte, totalSamples int) int {
	win := whisperTargetRate / 10 // 100 ms = 1600 samples
	searchSpan := whisperTargetRate * 1500 / 1000
	if totalSamples <= win*2 {
		return totalSamples
	}
	start := max(totalSamples-searchSpan, totalSamples/2)
	bestSample := totalSamples
	bestEnergy := math.MaxFloat64
	step := max(1, win/4)
	for s := start; s+win <= totalSamples; s += step {
		var e float64
		for i := s; i < s+win; i++ {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i*2:])))
			e += v * v
		}
		if e < bestEnergy {
			bestEnergy = e
			bestSample = s + win/2
		}
	}
	return bestSample
}

// pcm16kResampler converts interleaved PCM16LE (any sample rate & channel
// count) to 16 kHz mono PCM16LE, with energy/phase-aware stereo downmixing and
// box-integrated anti-aliased downsampling.
type pcm16kResampler struct {
	// Box-integration state for srcRate > 16000.
	accSum    float64
	accWeight float64

	// Linear-interpolation state for srcRate < 16000.
	frac       float64
	lastSample float64
	hasLast    bool
}

func (r *pcm16kResampler) to16kMono(in []byte, srcRate, channels int) []byte {
	if srcRate <= 0 || channels <= 0 {
		return nil
	}
	frameBytes := channels * 2
	n := len(in) / frameBytes
	if n == 0 {
		return nil
	}

	// Fast bit-exact path: already 16 kHz mono PCM16LE.
	if srcRate == whisperTargetRate && channels == 1 {
		out := make([]byte, n*2)
		copy(out, in[:n*2])
		return out
	}

	mono := downmixMono(in, n, channels)

	if srcRate == whisperTargetRate {
		out := make([]byte, n*2)
		for i, s := range mono {
			binary.LittleEndian.PutUint16(out[i*2:], uint16(clampInt16(s)))
		}
		return out
	}

	// Downsample with boxcar area integration (anti-aliasing low-pass filter).
	if srcRate > whisperTargetRate {
		step := float64(srcRate) / float64(whisperTargetRate)
		est := int(float64(n)/step) + 2
		out := make([]byte, 0, est*2)
		for _, s := range mono {
			rem := 1.0
			for rem > 1e-9 {
				need := step - r.accWeight
				take := min(rem, need)
				r.accSum += s * take
				r.accWeight += take
				rem -= take
				if r.accWeight >= step-1e-9 {
					out = binary.LittleEndian.AppendUint16(out, uint16(clampInt16(r.accSum/step)))
					r.accSum = 0
					r.accWeight = 0
				}
			}
		}
		return out
	}

	// Upsample (e.g. 8 kHz -> 16 kHz) via continuous linear interpolation.
	step := float64(srcRate) / float64(whisperTargetRate)
	pos := r.frac
	est := int(float64(n)/step) + 4
	out := make([]byte, 0, est*2)
	for pos < float64(n) {
		idx := int(pos)
		t := pos - float64(idx)
		var s0, s1 float64
		switch {
		case idx == 0 && !r.hasLast:
			s0, s1 = mono[0], mono[0]
		case idx == 0:
			s0, s1 = r.lastSample, mono[0]
		default:
			s0, s1 = mono[idx-1], mono[idx]
		}
		out = binary.LittleEndian.AppendUint16(out, uint16(clampInt16(s0+(s1-s0)*t)))
		pos += step
	}
	r.frac = pos - float64(n)
	r.lastSample = mono[n-1]
	r.hasLast = true
	return out
}

// downmixMono converts interleaved PCM16LE frames to mono without losing 6 dB
// on single-channel stereo inputs or phase-cancelling inverted dual-mic arrays.
func downmixMono(in []byte, n, channels int) []float64 {
	mono := make([]float64, n)
	if channels == 1 {
		for i := 0; i < n; i++ {
			mono[i] = float64(int16(binary.LittleEndian.Uint16(in[i*2:])))
		}
		return mono
	}
	if channels == 2 {
		var eL, eR, dot float64
		for i := 0; i < n; i++ {
			l := float64(int16(binary.LittleEndian.Uint16(in[i*4:])))
			rv := float64(int16(binary.LittleEndian.Uint16(in[i*4+2:])))
			eL += l * l
			eR += rv * rv
			dot += l * rv
		}
		switch {
		case eL > 0 && eR < eL*0.01:
			// Right channel is silent/unconnected: keep Left at unity gain.
			for i := 0; i < n; i++ {
				mono[i] = float64(int16(binary.LittleEndian.Uint16(in[i*4:])))
			}
			return mono
		case eR > 0 && eL < eR*0.01:
			// Left channel is silent/unconnected: keep Right at unity gain.
			for i := 0; i < n; i++ {
				mono[i] = float64(int16(binary.LittleEndian.Uint16(in[i*4+2:])))
			}
			return mono
		case eL > 0 && eR > 0 && dot < -0.5*math.Sqrt(eL*eR):
			// Inverted-phase stereo array (R ≈ -L): take stronger channel
			// instead of summing to near-zero cancellation.
			pick := 0
			if eR > eL {
				pick = 2
			}
			for i := 0; i < n; i++ {
				mono[i] = float64(int16(binary.LittleEndian.Uint16(in[i*4+pick:])))
			}
			return mono
		default:
			for i := 0; i < n; i++ {
				l := float64(int16(binary.LittleEndian.Uint16(in[i*4:])))
				rv := float64(int16(binary.LittleEndian.Uint16(in[i*4+2:])))
				mono[i] = (l + rv) * 0.5
			}
			return mono
		}
	}
	frameBytes := channels * 2
	inv := 1.0 / float64(channels)
	for i := 0; i < n; i++ {
		var sum float64
		off := i * frameBytes
		for c := 0; c < channels; c++ {
			sum += float64(int16(binary.LittleEndian.Uint16(in[off+c*2:])))
		}
		mono[i] = sum * inv
	}
	return mono
}

func clampInt16(v float64) int16 {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return int16(math.Round(v))
}
