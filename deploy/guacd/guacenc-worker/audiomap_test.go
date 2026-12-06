package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// pcmOf is s16le mono at mapRate: hiss at noise (amplitude), a 1 kHz tone
// at tone over each [from, to) s of loud.
func pcmOf(seconds, noise, tone float64, loud ...[2]float64) []byte {
	rng := rand.New(rand.NewPCG(1, 2))
	n := int(seconds * mapRate)
	out := make([]byte, 0, n*2)
	for i := range n {
		t := float64(i) / mapRate
		v := noise * (rng.Float64()*2 - 1)
		for _, l := range loud {
			if t >= l[0] && t < l[1] {
				v += tone * math.Sin(2*math.Pi*1000*t)
			}
		}
		out = binary.LittleEndian.AppendUint16(out, uint16(int16(max(-1, min(1, v))*32767)))
	}
	return out
}

// The map of 30 s of hiss (-50 dB) with a tone (-10 dB) over 5-7 s and
// 15-15.5 s, and a 0.1 s click at 25 s: two segments (the click too short),
// padded; the noise said; peaks a pair each 20 ms; a column each 250 ms,
// the tone in the band of 1 kHz.
func TestBuildAudioMap(t *testing.T) {
	m, err := buildAudioMap(bytes.NewReader(pcmOf(30, 0.003, 0.3, [2]float64{5, 7}, [2]float64{15, 15.5}, [2]float64{25, 25.1})))
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != 1 || m.DurationMs != 30000 {
		t.Fatalf("map %+v", m)
	}
	if len(m.Segments) != 2 {
		t.Fatalf("segments %v", m.Segments)
	}
	for i, want := range [][2]float64{{4850, 7150}, {14850, 15650}} {
		s := m.Segments[i]
		// The tone's level about -13.5 dB, the hiss's about -55: some 40 dB over it.
		if math.Abs(s[0]-want[0]) > 60 || math.Abs(s[1]-want[1]) > 60 || s[2] < -12 || s[2] > -5 || s[3] < -16 || s[3] > -10 || s[4] < 35 || s[4] > 48 {
			t.Errorf("segment %d: %v, want about %v", i, s, want)
		}
	}
	if m.NoiseDB > -50 || m.NoiseDB < -60 {
		t.Errorf("noise %v", m.NoiseDB)
	}
	peaks, _ := base64.StdEncoding.DecodeString(m.Peaks.Data)
	if m.Peaks.PerS != 50 || len(peaks) != 30*50*2 {
		t.Errorf("peaks: %d per s, %d bytes", m.Peaks.PerS, len(peaks))
	}
	if hi := int8(peaks[6*50*2+1]); hi < 35 {
		t.Errorf("the tone's peak at 6 s: %d", hi)
	}
	spec, _ := base64.StdEncoding.DecodeString(m.Spectrogram.Data)
	if len(spec) != 30*mapColsPerS*mapBands {
		t.Fatalf("spectrogram: %d bytes", len(spec))
	}
	// At 6 s, the band of 1 kHz is the loudest.
	col := spec[(6*mapColsPerS-1)*mapBands : 6*mapColsPerS*mapBands]
	loudest := 0
	for b := range col {
		if col[b] > col[loudest] {
			loudest = b
		}
	}
	lo := mapMinHz * math.Pow(float64(mapMaxHz)/mapMinHz, float64(loudest)/mapBands)
	hi := mapMinHz * math.Pow(float64(mapMaxHz)/mapMinHz, float64(loudest+1)/mapBands)
	if lo > 1050 || hi < 950 {
		t.Errorf("the loudest band at 6 s: %d (%.0f-%.0f Hz)", loudest, lo, hi)
	}
}

// Silence, and nothing: no segments, no failure.
func TestBuildAudioMapQuiet(t *testing.T) {
	m, err := buildAudioMap(bytes.NewReader(pcmOf(3, 0, 0)))
	if err != nil || len(m.Segments) != 0 || m.DurationMs != 3000 {
		t.Fatalf("silence: %+v %v", m, err)
	}
	m, err = buildAudioMap(bytes.NewReader(nil))
	if err != nil || len(m.Segments) != 0 || m.DurationMs != 0 {
		t.Fatalf("nothing: %+v %v", m, err)
	}
}

// /audio-map: the body's sound decoded (here: a fake), its map as JSON;
// ffmpeg failing, 422.
func TestAudioMapHandler(t *testing.T) {
	pcm := pcmOf(2, 0.003, 0.3, [2]float64{0.5, 1.5})
	var got string
	fake := func(_ context.Context, ffmpeg, path string) (io.ReadCloser, func() error, error) {
		got = ffmpeg + " " + path
		return io.NopCloser(bytes.NewReader(pcm)), func() error { return nil }, nil
	}
	srv := httptest.NewServer(newHandlerWith(config{FFmpeg: "ffmpeg", TempDir: t.TempDir()}, nil, fake))
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/audio-map", "video/mp4", strings.NewReader("mp4"))
	if err != nil {
		t.Fatal(err)
	}
	var m audioMap
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil || resp.StatusCode != http.StatusOK || m.DurationMs != 2000 || len(m.Segments) != 1 {
		t.Fatalf("%d %+v %v", resp.StatusCode, m, err)
	}
	_ = resp.Body.Close()
	if !strings.HasPrefix(got, "ffmpeg ") || !strings.HasSuffix(got, "recording.mp4") {
		t.Fatalf("decoded %q", got)
	}

	broken := func(context.Context, string, string) (io.ReadCloser, func() error, error) {
		return io.NopCloser(bytes.NewReader(nil)), func() error { return errors.New("exit status 1: no audio") }, nil
	}
	srv2 := httptest.NewServer(newHandlerWith(config{FFmpeg: "ffmpeg", TempDir: t.TempDir()}, nil, broken))
	defer srv2.Close()
	resp, err = http.Post(srv2.URL+"/audio-map", "video/mp4", strings.NewReader("mp4"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(b), "no audio") {
		t.Fatalf("ffmpeg failing: %d %s", resp.StatusCode, b)
	}
}
