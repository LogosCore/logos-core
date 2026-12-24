package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A video recording's preview strip: up to previewMaxFrames 16:9 tiles
// (previewTileW × previewTileH) laid side by side in one JPEG, sampled
// evenly across the recording so the web app's Recordings table can rotate
// through them without decoding the full MP4 in the browser.

const (
	previewTileW     = 240
	previewTileH     = 135
	previewMaxFrames = 8
	previewQuality   = 78
)

var errNoPreviewFrames = errors.New("the video has no frames")

// frameReader decodes up to previewMaxFrames RGB24 tiles (previewTileW ×
// previewTileH) from path's first video stream; wait finishes the process.
type frameReader func(ctx context.Context, ffmpeg, path string, durationMs int64) (out io.ReadCloser, wait func() error, err error)

func previewFilter(durationMs int64) (filter string, maxFrames int) {
	const scalePad = "scale=240:135:force_original_aspect_ratio=decrease,pad=240:135:(ow-iw)/2:(oh-ih)/2"
	switch {
	case durationMs > 0 && durationMs < 1200:
		return scalePad, 2
	case durationMs >= 1200:
		want := min(previewMaxFrames, max(2, int(durationMs/600)))
		spanS := max(0.5, float64(durationMs)/1000.0*0.95)
		return fmt.Sprintf("fps=%.6f,%s", float64(want)/spanS, scalePad), want
	default:
		return "fps=1," + scalePad, previewMaxFrames
	}
}

func readPreviewFrames(ctx context.Context, ffmpeg, path string, durationMs int64) (io.ReadCloser, func() error, error) {
	vf, maxFrames := previewFilter(durationMs)
	cmd := exec.CommandContext(ctx, ffmpeg,
		"-hide_banner", "-loglevel", "error",
		"-i", path,
		"-map", "0:v:0",
		"-vf", vf,
		"-frames:v", strconv.Itoa(maxFrames),
		"-f", "rawvideo", "-pix_fmt", "rgb24", "-",
	)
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

// buildVideoPreview reads up to previewMaxFrames RGB24 tiles (previewTileW ×
// previewTileH) from r and encodes them side by side as a single JPEG strip.
func buildVideoPreview(r io.Reader) ([]byte, int, error) {
	const frameBytes = previewTileW * previewTileH * 3
	var frames [][]byte
	for len(frames) < previewMaxFrames {
		buf := make([]byte, frameBytes)
		_, err := io.ReadFull(r, buf)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return nil, 0, err
		}
		frames = append(frames, buf)
	}
	_, _ = io.Copy(io.Discard, r)
	if len(frames) == 0 {
		return nil, 0, errNoPreviewFrames
	}
	img := image.NewRGBA(image.Rect(0, 0, len(frames)*previewTileW, previewTileH))
	for i, f := range frames {
		xOff := i * previewTileW
		src := 0
		for y := range previewTileH {
			dst := y*img.Stride + xOff*4
			for range previewTileW {
				img.Pix[dst] = f[src]
				img.Pix[dst+1] = f[src+1]
				img.Pix[dst+2] = f[src+2]
				img.Pix[dst+3] = 0xff
				dst += 4
				src += 3
			}
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: previewQuality}); err != nil {
		return nil, 0, err
	}
	return out.Bytes(), len(frames), nil
}

// videoPreview takes an encoded MP4 recording as the body (?duration_ms=
// optional nominal duration) and answers with its horizontal JPEG preview
// strip: 200 image/jpeg; 400 for an invalid duration_ms; 422 when ffmpeg
// fails or the file holds no video frames; 503 while another preview runs.
func (h *handler) videoPreview(w http.ResponseWriter, r *http.Request) {
	var durationMs int64
	if raw := r.URL.Query().Get("duration_ms"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 {
			http.Error(w, "duration_ms must be a non-negative integer", http.StatusBadRequest)
			return
		}
		durationMs = n
	}
	if !h.previewing.TryLock() {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "another recording preview is being made", http.StatusServiceUnavailable)
		return
	}
	defer h.previewing.Unlock()

	dir, err := os.MkdirTemp(h.cfg.TempDir, "preview-")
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
	jpg, count, werr, err := h.extractPreview(r.Context(), in, durationMs)
	if werr != nil {
		failed(w, "ffmpeg", nil, werr)
		return
	}
	if errors.Is(err, errNoPreviewFrames) && durationMs != 500 {
		// Fallback without fps sampling so a 1-frame VFR stream still yields its frame.
		jpg, count, werr, err = h.extractPreview(r.Context(), in, 500)
		if werr != nil {
			failed(w, "ffmpeg", nil, werr)
			return
		}
	}
	if err != nil {
		failed(w, "reading its frames", nil, err)
		return
	}
	slog.Info("built a recording's video preview", "frames", count, "bytes", len(jpg),
		"took", time.Since(started).Round(time.Millisecond))
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(jpg)))
	_, _ = w.Write(jpg)
}

func (h *handler) extractPreview(ctx context.Context, in string, durationMs int64) (jpg []byte, count int, waitErr, buildErr error) {
	raw, wait, err := h.frames(ctx, h.cfg.FFmpeg, in, durationMs)
	if err != nil {
		return nil, 0, err, nil
	}
	jpg, count, buildErr = buildVideoPreview(raw)
	_ = raw.Close()
	waitErr = wait()
	return jpg, count, waitErr, buildErr
}
