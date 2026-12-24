// guacenc-worker makes a video of a desktop's recording for core (docs:
// Core Infrastructure, guacenc): core sends it a recording in Guacamole's
// format and gets back H.264 in MP4. guacenc, guacamole-server's own,
// draws the recording (as MPEG-4 Part 2, which browsers do not play), and
// ffmpeg encodes that again for them. It runs from logos-guacd's image,
// beside guacd, so both are the same guacamole-server. A media stream's
// recording (docs: Task Results and Actions, media_stream) comes as
// Matroska, which ffmpeg encodes alone (/media). One recording at a time:
// another while one encodes is answered 503, and core asks again.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Settings, from the environment.
type config struct {
	// Listen is where it serves (GUACENC_LISTEN).
	Listen string
	// Guacenc and FFmpeg are the programs it runs.
	Guacenc string
	FFmpeg  string
	// TempDir holds a recording and its videos while it encodes.
	TempDir string
	// CRF is x264's quality, lower is better (GUACENC_CRF); Preset its
	// speed (GUACENC_PRESET).
	CRF    string
	Preset string
}

func configFromEnv() config {
	return config{
		Listen:  env("GUACENC_LISTEN", ":4823"),
		Guacenc: env("GUACENC_BIN", "/opt/guacamole/bin/guacenc"),
		FFmpeg:  env("FFMPEG_BIN", "ffmpeg"),
		TempDir: env("GUACENC_TMP", os.TempDir()),
		CRF:     env("GUACENC_CRF", "28"),
		Preset:  env("GUACENC_PRESET", "veryfast"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	cfg := configFromEnv()
	srv := &http.Server{Addr: cfg.Listen, Handler: newHandler(cfg, run), ReadHeaderTimeout: 30 * time.Second}
	slog.Info("guacenc-worker listening", "addr", cfg.Listen)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("guacenc-worker stopped", "err", err)
		os.Exit(1)
	}
}

// runner runs a program to its end, its output (both streams) for the
// error it fails with.
type runner func(ctx context.Context, name string, args ...string) ([]byte, error)

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

// pcmReader decodes a file's first audio track to s16le mono at mapRate as
// it reads; wait ends it, its error what failed (its output said).
type pcmReader func(ctx context.Context, ffmpeg, path string) (out io.ReadCloser, wait func() error, err error)

func readPCM(ctx context.Context, ffmpeg, path string) (io.ReadCloser, func() error, error) {
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error", "-i", path, "-map", "0:a:0", "-ac", "1",
		"-ar", strconv.Itoa(mapRate), "-f", "s16le", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	return out, func() error {
		if err := cmd.Wait(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return nil
	}, nil
}

// handler serves /encode, /media, /audio-map, /video-preview and /healthz.
type handler struct {
	cfg    config
	run    runner
	pcm    pcmReader
	frames frameReader
	busy   sync.Mutex
	// mapping: one audio map at a time, beside an encoding (a map takes a
	// few seconds an hour).
	mapping sync.Mutex
	// previewing: one video preview strip at a time.
	previewing sync.Mutex
}

func newHandler(cfg config, r runner) http.Handler {
	return newHandlerWith(cfg, r, readPCM)
}

func newHandlerWith(cfg config, r runner, pcm pcmReader) http.Handler {
	return newHandlerFull(cfg, r, pcm, readPreviewFrames)
}

func newHandlerFull(cfg config, r runner, pcm pcmReader, frames frameReader) http.Handler {
	h := &handler{cfg: cfg, run: r, pcm: pcm, frames: frames}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("POST /encode", h.encode)
	mux.HandleFunc("POST /media", h.media)
	mux.HandleFunc("POST /audio-map", h.audioMap)
	mux.HandleFunc("POST /video-preview", h.videoPreview)
	return mux
}

// maxSide bounds a desktop's width and height: guacenc's, and x264's sane.
const maxSide = 8192

// encode takes a recording as the body (?width=&height=: the desktop's
// size in pixels) and answers with its video: 200 video/mp4; 400 for a
// size it cannot take; 422 when guacenc or ffmpeg fails on it (their
// output, the end of it, as the text); 503 while another encodes.
func (h *handler) encode(w http.ResponseWriter, r *http.Request) {
	width, werr := strconv.Atoi(r.URL.Query().Get("width"))
	height, herr := strconv.Atoi(r.URL.Query().Get("height"))
	if werr != nil || herr != nil || width < 2 || height < 2 || width > maxSide || height > maxSide {
		http.Error(w, fmt.Sprintf("width and height are 2 to %d pixels", maxSide), http.StatusBadRequest)
		return
	}
	if !h.busy.TryLock() {
		w.Header().Set("Retry-After", "30")
		http.Error(w, "another recording is encoding", http.StatusServiceUnavailable)
		return
	}
	defer h.busy.Unlock()

	dir, err := os.MkdirTemp(h.cfg.TempDir, "guacenc-")
	if err != nil {
		http.Error(w, "no room to work: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := filepath.Join(dir, "recording.guac")
	if err := save(in, r.Body); err != nil {
		http.Error(w, "the recording did not arrive: "+err.Error(), http.StatusBadRequest)
		return
	}
	started := time.Now()
	ctx := r.Context()
	// guacenc writes <input>.m4v, at the size asked; its bit rate high, as
	// ffmpeg encodes it again.
	size := fmt.Sprintf("%dx%d", width, height)
	if out, err := h.run(ctx, h.cfg.Guacenc, "-s", size, "-r", "20000000", "-f", in); err != nil {
		failed(w, "guacenc", out, err)
		return
	}
	mp4 := filepath.Join(dir, "recording.mp4")
	args := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", in + ".m4v",
		"-an", "-c:v", "libx264", "-preset", h.cfg.Preset, "-crf", h.cfg.CRF, "-pix_fmt", "yuv420p",
		// yuv420p needs an even width and height.
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
		// Its index first, so the browser plays it before it all came.
		"-movflags", "+faststart", mp4}
	if out, err := h.run(ctx, h.cfg.FFmpeg, args...); err != nil {
		failed(w, "ffmpeg", out, err)
		return
	}
	h.answer(w, mp4, "encoded a recording", "size", size, "took", time.Since(started).Round(time.Millisecond))
}

// maxTracks bounds a media recording's tracks of a kind.
const maxTracks = 8

// The AAC bit rate a media recording's sound takes, bits a second: what
// ?audio_bitrate= says (core's pick for its tracks' rate and channels), the
// default without it.
const (
	defaultAudioBitrate = 128_000
	minAudioBitrate     = 8_000
	maxAudioBitrate     = 512_000
)

// media takes a media stream's recording as the body, Matroska (?video=
// and ?audio=: how many tracks of each it has; ?audio_bitrate=, the AAC's
// bits a second, defaultAudioBitrate unless said), and answers with its
// video: H.264 of its first video track, AAC of its audio tracks mixed, in
// MP4; 200 video/mp4; 400 for counts or a bit rate it cannot take; 422
// when ffmpeg fails on it; 503 while another encodes.
func (h *handler) media(w http.ResponseWriter, r *http.Request) {
	videos, verr := strconv.Atoi(r.URL.Query().Get("video"))
	audios, aerr := strconv.Atoi(r.URL.Query().Get("audio"))
	if verr != nil || aerr != nil || videos < 0 || audios < 0 || videos > maxTracks || audios > maxTracks || videos+audios == 0 {
		http.Error(w, fmt.Sprintf("video and audio are 0 to %d tracks, one at least", maxTracks), http.StatusBadRequest)
		return
	}
	bitrate := defaultAudioBitrate
	if v := r.URL.Query().Get("audio_bitrate"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < minAudioBitrate || n > maxAudioBitrate {
			http.Error(w, fmt.Sprintf("audio_bitrate is %d to %d bits a second", minAudioBitrate, maxAudioBitrate), http.StatusBadRequest)
			return
		}
		bitrate = n
	}
	if !h.busy.TryLock() {
		w.Header().Set("Retry-After", "30")
		http.Error(w, "another recording is encoding", http.StatusServiceUnavailable)
		return
	}
	defer h.busy.Unlock()

	dir, err := os.MkdirTemp(h.cfg.TempDir, "media-")
	if err != nil {
		http.Error(w, "no room to work: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := filepath.Join(dir, "recording.mkv")
	if err := save(in, r.Body); err != nil {
		http.Error(w, "the recording did not arrive: "+err.Error(), http.StatusBadRequest)
		return
	}
	started := time.Now()
	mp4 := filepath.Join(dir, "recording.mp4")
	if out, err := h.run(r.Context(), h.cfg.FFmpeg, mediaArgs(in, mp4, videos, audios, bitrate, h.cfg.Preset, h.cfg.CRF)...); err != nil {
		failed(w, "ffmpeg", out, err)
		return
	}
	h.answer(w, mp4, "encoded a media recording", "tracks", fmt.Sprintf("%dv%da", videos, audios), "took",
		time.Since(started).Round(time.Millisecond))
}

// mediaArgs are ffmpeg's args for a media recording: its first video
// track, as H.264 at its own times (variable frame rate), and its audio
// tracks mixed (amix: a microphone and the host's sound) as AAC at bitrate
// bits a second. Each audio track keeps its frames' times (aresample's
// async): where frames are missing (the minion or core dropped them, the
// link stalled), silence fills their time, else the sound after them would
// come early, against the picture and the recording's clock, and players
// would differ on it.
func mediaArgs(in, out string, videos, audios, bitrate int, preset, crf string) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", in}
	if audios > 0 {
		var graph strings.Builder
		for i := range audios {
			fmt.Fprintf(&graph, "[0:a:%d]aresample=async=1:first_pts=0[a%d];", i, i)
		}
		if audios > 1 {
			for i := range audios {
				fmt.Fprintf(&graph, "[a%d]", i)
			}
			fmt.Fprintf(&graph, "amix=inputs=%d:normalize=0[a]", audios)
		} else {
			graph.WriteString("[a0]anull[a]")
		}
		args = append(args, "-filter_complex", graph.String(), "-map", "[a]")
	}
	if videos > 0 {
		args = append(args, "-map", "0:v:0", "-c:v", "libx264", "-preset", preset, "-crf", crf, "-pix_fmt", "yuv420p",
			// yuv420p needs an even width and height.
			"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-fps_mode", "vfr")
	}
	if audios > 0 {
		args = append(args, "-c:a", "aac", "-b:a", strconv.Itoa(bitrate))
	}
	// Its index first, so the browser plays it before it all came.
	return append(args, "-movflags", "+faststart", out)
}

// audioMap takes a media stream's encoded recording (its MP4) as the body,
// and answers with its sound's map (audiomap.go): 200 application/json;
// 422 when ffmpeg cannot read its sound; 503 while another is mapped.
func (h *handler) audioMap(w http.ResponseWriter, r *http.Request) {
	if !h.mapping.TryLock() {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "another recording is being mapped", http.StatusServiceUnavailable)
		return
	}
	defer h.mapping.Unlock()
	dir, err := os.MkdirTemp(h.cfg.TempDir, "map-")
	if err != nil {
		http.Error(w, "no room to work: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := filepath.Join(dir, "recording.mp4")
	if err := save(in, r.Body); err != nil {
		http.Error(w, "the recording did not arrive: "+err.Error(), http.StatusBadRequest)
		return
	}
	started := time.Now()
	pcm, wait, err := h.pcm(r.Context(), h.cfg.FFmpeg, in)
	if err != nil {
		failed(w, "ffmpeg", nil, err)
		return
	}
	m, err := buildAudioMap(pcm)
	_ = pcm.Close()
	if werr := wait(); werr != nil {
		failed(w, "ffmpeg", nil, werr)
		return
	}
	if err != nil {
		failed(w, "reading its sound", nil, err)
		return
	}
	b, err := json.Marshal(m)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slog.Info("mapped a recording's sound", "duration_ms", m.DurationMs, "segments", len(m.Segments), "bytes", len(b),
		"took", time.Since(started).Round(time.Millisecond))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	_, _ = w.Write(b)
}

// answer sends the video at path, and logs what with its size.
func (h *handler) answer(w http.ResponseWriter, path, what string, attrs ...any) {
	f, err := os.Open(path) //nolint:gosec // its own temporary file
	if err != nil {
		http.Error(w, "the video is not there: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slog.Info(what, append(attrs, "video_bytes", st.Size())...)
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	_, _ = io.Copy(w, f)
}

// save writes body to path.
func save(path string, body io.Reader) error {
	f, err := os.Create(path) //nolint:gosec // its own temporary file
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, body); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// failed answers 422 with what a program said, its last 2 KiB.
func failed(w http.ResponseWriter, what string, out []byte, err error) {
	msg := strings.TrimSpace(string(out))
	if len(msg) > 2048 {
		msg = "…" + msg[len(msg)-2048:]
	}
	slog.Warn("encoding failed", "step", what, "err", err, "output", msg)
	http.Error(w, fmt.Sprintf("%s failed (%v): %s", what, err, msg), http.StatusUnprocessableEntity)
}
