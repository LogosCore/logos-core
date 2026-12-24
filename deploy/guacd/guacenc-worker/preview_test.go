package main

import (
	"bytes"
	"context"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuildVideoPreviewAndEndpoint(t *testing.T) {
	const frameBytes = previewTileW * previewTileH * 3
	raw := make([]byte, frameBytes*3)
	for i := range 3 {
		fill := byte(40 + i*80)
		for p := i * frameBytes; p < (i+1)*frameBytes; p++ {
			raw[p] = fill
		}
	}
	jpg, count, err := buildVideoPreview(bytes.NewReader(raw))
	if err != nil || count != 3 {
		t.Fatalf("buildVideoPreview: count=%d err=%v", count, err)
	}
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		t.Fatalf("decode jpeg: %v", err)
	}
	if img.Bounds().Dx() != 3*previewTileW || img.Bounds().Dy() != previewTileH {
		t.Fatalf("unexpected bounds: %v", img.Bounds())
	}

	cfg := config{FFmpeg: "ffmpeg", TempDir: t.TempDir()}
	calls := 0
	frames := func(_ context.Context, _, _ string, durationMs int64) (io.ReadCloser, func() error, error) {
		calls++
		if calls == 1 && durationMs == 9000 {
			// Simulate fps overshooting on a 1-frame VFR stream so fallback triggers.
			return io.NopCloser(bytes.NewReader(nil)), func() error { return nil }, nil
		}
		return io.NopCloser(bytes.NewReader(raw[:frameBytes])), func() error { return nil }, nil
	}
	srv := httptest.NewServer(newHandlerFull(cfg, run, readPCM, frames))
	t.Cleanup(srv.Close)

	resp, err := http.Post(srv.URL+"/video-preview?duration_ms=9000", "video/mp4", bytes.NewReader([]byte("mp4")))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" || calls != 2 {
		t.Fatalf("fallback preview: status=%d type=%q calls=%d", resp.StatusCode, resp.Header.Get("Content-Type"), calls)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(body))
	if err != nil || decoded.Bounds().Dx() != previewTileW || decoded.Bounds().Dy() != previewTileH {
		t.Fatalf("decoded fallback: %v err=%v", decoded, err)
	}

	badResp, err := http.Post(srv.URL+"/video-preview?duration_ms=-5", "video/mp4", bytes.NewReader([]byte("mp4")))
	if err != nil {
		t.Fatal(err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("negative duration: %d", badResp.StatusCode)
	}
}

func TestVideoPreviewRealFFmpeg(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	mp4 := filepath.Join(dir, "sample.mp4")
	out, err := exec.Command(ffmpegPath,
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=320x200:rate=5:duration=3",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", mp4,
	).CombinedOutput()
	if err != nil {
		t.Fatalf("generate sample mp4: %v (%s)", err, out)
	}
	data, err := os.ReadFile(mp4)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newHandler(config{FFmpeg: ffmpegPath, TempDir: dir}, run))
	t.Cleanup(srv.Close)

	resp, err := http.Post(srv.URL+"/video-preview?duration_ms=3000", "video/mp4", bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	jpg, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d: %s", resp.StatusCode, jpg)
	}
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		t.Fatalf("decode jpeg: %v", err)
	}
	frames := img.Bounds().Dx() / previewTileW
	if img.Bounds().Dy() != previewTileH || img.Bounds().Dx()%previewTileW != 0 || frames < 4 || frames > previewMaxFrames {
		t.Fatalf("unexpected strip bounds %v (%d frames)", img.Bounds(), frames)
	}
}
