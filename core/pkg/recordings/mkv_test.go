package recordings

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A frame log reads back as written; one cut inside a frame ends there.
func TestFrameLog(t *testing.T) {
	var b []byte
	in := []frame{{1, 0, true, []byte("a")}, {2, 20, false, bytes.Repeat([]byte{7}, 300)}, {1, 1 << 40, true, []byte("c")}}
	for _, f := range in {
		b = appendFrame(b, f)
	}
	var out []frame
	collect := func(f frame) error { out = append(out, f); return nil }
	if err := readFrames(bytes.NewReader(b), collect); err != nil || len(out) != 3 {
		t.Fatalf("%d frames, %v", len(out), err)
	}
	for i := range in {
		if out[i].track != in[i].track || out[i].ts != in[i].ts || out[i].key != in[i].key || !bytes.Equal(out[i].payload, in[i].payload) {
			t.Fatalf("frame %d: %+v", i, out[i])
		}
	}
	out = nil
	if err := readFrames(bytes.NewReader(b[:len(b)-1]), collect); err != nil || len(out) != 2 {
		t.Fatalf("a cut log: %d frames, %v", len(out), err)
	}
}

// Variable-length sizes, in the fewest bytes.
func TestMatroskaSize(t *testing.T) {
	for n, want := range map[uint64][]byte{0: {0x80}, 126: {0xFE}, 127: {0x40, 0x7F}, 16382: {0x7F, 0xFE}, 16383: {0x20, 0x3F, 0xFF}} {
		if got := size(n); !bytes.Equal(got, want) {
			t.Errorf("size(%d) = %x, want %x", n, got, want)
		}
	}
}

// A recording of every codec, muxed and read by ffmpeg, then made an MP4
// as the encoder makes one (guacenc-worker's /media): each track there,
// at its length. Skipped without ffmpeg on the host.
func TestMatroskaWithFFmpeg(t *testing.T) {
	ffmpeg, err1 := exec.LookPath("ffmpeg")
	ffprobe, err2 := exec.LookPath("ffprobe")
	if err1 != nil || err2 != nil {
		t.Skip("no ffmpeg or ffprobe on this host")
	}
	dir := t.TempDir()
	run := func(name string, args ...string) []byte {
		t.Helper()
		out, err := exec.Command(name, args...).CombinedOutput() //nolint:gosec // the test's own commands
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return out
	}
	tracks := []protocol.MediaTrack{
		{ID: 1, Kind: protocol.MediaVideo, Codec: protocol.CodecMJPEG, Width: 160, Height: 120, FPS: 5, Label: "Screen"},
		{ID: 2, Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: 16000, Channels: 1, Label: "Microphone"},
		{ID: 3, Kind: protocol.MediaVideo, Codec: protocol.CodecH264, Width: 160, Height: 120},
		{ID: 4, Kind: protocol.MediaVideo, Codec: protocol.CodecVP8, Width: 160, Height: 120},
		{ID: 5, Kind: protocol.MediaAudio, Codec: protocol.CodecOpus, Channels: 1},
	}
	var log []byte
	// Two seconds of each: JPEGs and PCM made here, H.264, VP8 and Opus by
	// ffmpeg.
	for i := range 10 {
		img := image.NewRGBA(image.Rect(0, 0, 160, 120))
		for p := range img.Pix {
			img.Pix[p] = byte(i * 25)
		}
		img.Set(i, i, color.White)
		var jb bytes.Buffer
		if err := jpeg.Encode(&jb, img, nil); err != nil {
			t.Fatal(err)
		}
		log = appendFrame(log, frame{1, uint64(i * 200), true, jb.Bytes()})
	}
	for i := range 20 {
		pcm := make([]byte, 0, 3200)
		for s := range 1600 {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(8000*math.Sin(float64(i*1600+s)*2*math.Pi*440/16000))))
		}
		log = appendFrame(log, frame{2, uint64(i * 100), true, pcm})
	}
	h264 := filepath.Join(dir, "v.h264")
	run(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10", "-t", "2",
		"-c:v", "libx264", "-g", "10", "-x264-params", "aud=1", "-bsf:v", "h264_mp4toannexb", "-f", "h264", h264)
	hb, _ := os.ReadFile(h264)
	for i, au := range splitAUD(hb) {
		key := bytes.Contains(au, []byte{0, 0, 1, 0x65}) || bytes.Contains(au, []byte{0, 0, 1, 0x67})
		log = appendFrame(log, frame{3, uint64(i * 100), key, au})
	}
	ivf := filepath.Join(dir, "v.ivf")
	run(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10", "-t", "2",
		"-c:v", "libvpx", "-g", "10", "-f", "ivf", ivf)
	vb, _ := os.ReadFile(ivf)
	for i, f := range ivfFrames(vb) {
		log = appendFrame(log, frame{4, uint64(i * 100), f[0]&1 == 0, f})
	}
	ogg := filepath.Join(dir, "a.ogg")
	run(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=330:sample_rate=48000", "-t", "2",
		"-c:a", "libopus", "-ac", "1", "-frame_duration", "20", "-f", "ogg", ogg)
	ob, _ := os.ReadFile(ogg)
	for i, p := range oggPackets(ob)[2:] {
		log = appendFrame(log, frame{5, uint64(i * 20), true, p})
	}

	var mkv bytes.Buffer
	n, err := WriteMatroska(&mkv, tracks, bytes.NewReader(log))
	if err != nil || n < 50 {
		t.Fatalf("%d frames, %v", n, err)
	}
	in := filepath.Join(dir, "recording.mkv")
	if err := os.WriteFile(in, mkv.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	probe := string(run(ffprobe, "-v", "error", "-show_entries", "stream=index,codec_name,codec_type,sample_rate,channels",
		"-of", "csv=p=0", in))
	for _, want := range []string{"mjpeg,video", "pcm_s16le,audio,16000,1", "h264,video", "vp8,video", "opus,audio,48000,1"} {
		if !strings.Contains(probe, want) {
			t.Errorf("ffprobe has no %q:\n%s", want, probe)
		}
	}
	// Each video track decodes whole (its frames, at their times).
	for _, s := range []string{"0", "2", "3"} {
		out := string(run(ffprobe, "-v", "error", "-select_streams", s, "-count_frames", "-show_entries", "stream=nb_read_frames",
			"-of", "csv=p=0", in))
		if strings.TrimSpace(out) == "0" || strings.TrimSpace(out) == "" {
			t.Errorf("video stream %s: %q frames", s, out)
		}
	}
	// As the encoder makes the MP4: the first video, the audio mixed.
	mp4 := filepath.Join(dir, "recording.mp4")
	run(ffmpeg, mediaArgs(in, mp4, 3, 2)...)
	probe = string(run(ffprobe, "-v", "error", "-show_entries", "stream=codec_name:format=duration", "-of", "csv=p=0", mp4))
	if !strings.Contains(probe, "h264") || !strings.Contains(probe, "aac") {
		t.Fatalf("the MP4: %s", probe)
	}
	t.Logf("mkv %d bytes, %d frames; mp4: %s", mkv.Len(), n, strings.ReplaceAll(strings.TrimSpace(probe), "\n", " | "))
}

// mediaArgs are guacenc-worker's ffmpeg args for a media recording, kept in
// step with deploy/guacd/guacenc-worker (mediaArgs there).
func mediaArgs(in, out string, videos, audios int) []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", in}
	switch {
	case audios > 1:
		args = append(args, "-filter_complex", "amix=inputs="+itoa(audios)+":normalize=0[a]", "-map", "[a]")
	case audios == 1:
		args = append(args, "-map", "0:a:0")
	}
	if videos > 0 {
		args = append(args, "-map", "0:v:0", "-c:v", "libx264", "-preset", "veryfast", "-crf", "28", "-pix_fmt", "yuv420p",
			"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-fps_mode", "vfr")
	}
	if audios > 0 {
		args = append(args, "-c:a", "aac", "-b:a", "128k")
	}
	return append(args, "-movflags", "+faststart", out)
}

func itoa(n int) string { return string(rune('0' + n)) }

// splitAUD splits an Annex B stream at its access unit delimiters.
func splitAUD(b []byte) [][]byte {
	aud := []byte{0, 0, 0, 1, 0x09}
	var out [][]byte
	for len(b) > 0 {
		i := bytes.Index(b[1:], aud)
		if i < 0 {
			return append(out, b)
		}
		out, b = append(out, b[:i+1]), b[i+1:]
	}
	return out
}

// ivfFrames are an IVF file's frames.
func ivfFrames(b []byte) [][]byte {
	var out [][]byte
	for p := 32; p+12 <= len(b); {
		n := int(binary.LittleEndian.Uint32(b[p:]))
		p += 12
		if p+n > len(b) {
			break
		}
		out, p = append(out, b[p:p+n]), p+n
	}
	return out
}

// oggPackets are an Ogg stream's packets, its segments joined.
func oggPackets(b []byte) [][]byte {
	var out [][]byte
	var cur []byte
	for p := 0; p+27 <= len(b) && string(b[p:p+4]) == "OggS"; {
		segs := int(b[p+26])
		table := b[p+27 : p+27+segs]
		p += 27 + segs
		for _, l := range table {
			cur = append(cur, b[p:p+int(l)]...)
			p += int(l)
			if l < 255 {
				out, cur = append(out, cur), nil
			}
		}
	}
	return out
}
