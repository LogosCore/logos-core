package recordings

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// mediaEncoder answers /encode and /media as guacenc-worker would,
// keeping what it was sent.
type mediaEncoder struct {
	fakeEncoder
	mkv            []byte
	videos, audios int
}

func (e *mediaEncoder) EncodeMedia(_ context.Context, videos, audios, _ int, recording io.Reader) ([]byte, error) {
	b, err := io.ReadAll(recording)
	if err != nil {
		return nil, err
	}
	e.mkv, e.videos, e.audios = b, videos, audios
	return []byte("MP4"), nil
}

// A media stream's recording keeps its frames as they come, with its
// tracks and how long it plays; once it ends it becomes a video, its
// frames muxed as Matroska on the way to the encoder, its parts gone. An
// encoder that makes no media videos refuses it.
func TestMediaRecording(t *testing.T) {
	g := newRig(testConfig())
	enc := &mediaEncoder{}
	g.svc.WithEncoder(enc)
	ctx := context.Background()
	tracks := []protocol.MediaTrack{
		{ID: 1, Kind: protocol.MediaVideo, Codec: protocol.CodecMJPEG, Width: 320, Height: 240},
		{ID: 2, Kind: protocol.MediaAudio, Codec: protocol.CodecOpus, Channels: 1},
	}
	r := g.svc.Begin(ctx, Beginning{TaskID: g.task.TaskID, Front: models.RecordingFrontMedia, Tracks: tracks})
	if r == nil {
		t.Fatal("not recorded")
	}
	for i := range 5 {
		r.Frame(1, uint64(i*200), true, []byte("jpeg"))
		r.Frame(2, uint64(i*200), true, []byte("opus"))
	}
	r.End(models.RecordingEndTaskEnded)
	rec := g.rec(t, r.ID())
	if rec.Format != models.RecordingFormatMedia || rec.Front != models.RecordingFrontMedia || len(rec.Tracks) != 2 ||
		rec.Tracks[1].Codec != protocol.CodecOpus || rec.DurationMs != 800 || rec.Parts == 0 || rec.State != models.RecordingStateSaved {
		t.Fatalf("recorded: %+v", rec)
	}
	if err := g.svc.ConvertNext(ctx); err != nil {
		t.Fatal(err)
	}
	if enc.videos != 1 || enc.audios != 1 || !bytes.HasPrefix(enc.mkv, []byte{0x1A, 0x45, 0xDF, 0xA3}) ||
		bytes.Count(enc.mkv, []byte("jpeg")) != 5 || bytes.Count(enc.mkv, []byte("opus")) != 5 || !bytes.Contains(enc.mkv, []byte("A_OPUS")) {
		t.Fatalf("the encoder got %d video, %d audio, %d bytes", enc.videos, enc.audios, len(enc.mkv))
	}
	if rec = g.rec(t, r.ID()); rec.Video != models.RecordingVideoConverted || rec.Parts != 0 {
		t.Fatalf("converted: %+v", rec)
	}

	// An encoder of desktops alone: refused, tried again later.
	g2 := newRig(testConfig())
	g2.svc.WithEncoder(&fakeEncoder{})
	r2 := g2.svc.Begin(ctx, Beginning{TaskID: g2.task.TaskID, Front: models.RecordingFrontMedia, Tracks: tracks})
	r2.Frame(1, 0, true, []byte("jpeg"))
	r2.End(models.RecordingEndTaskEnded)
	if err := g2.svc.ConvertNext(ctx); err != nil {
		t.Fatal(err)
	}
	if rec := g2.rec(t, r2.ID()); rec.VideoTries != 1 || !strings.Contains(rec.VideoError, "no video of a media stream") {
		t.Fatalf("refused: %+v", rec)
	}
}

// The sound's bit rate by its tracks: a voice's 16 kHz small, a stereo
// 48 kHz's the most, the channels and rate the largest of any track.
func TestAudioBitrate(t *testing.T) {
	audio := func(rate, channels uint64) protocol.MediaTrack {
		return protocol.MediaTrack{Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: rate, Channels: channels}
	}
	for _, c := range []struct {
		tracks []protocol.MediaTrack
		want   int
	}{
		{[]protocol.MediaTrack{audio(16000, 1)}, 24_000},
		{[]protocol.MediaTrack{audio(16000, 2)}, 48_000},
		{[]protocol.MediaTrack{audio(24000, 1)}, 32_000},
		{[]protocol.MediaTrack{audio(8000, 1), audio(48000, 2)}, 128_000},
		{[]protocol.MediaTrack{{Kind: protocol.MediaAudio, Codec: protocol.CodecOpus}}, 64_000},
		{[]protocol.MediaTrack{{Kind: protocol.MediaVideo, Codec: protocol.CodecH264}, audio(44100, 1)}, 64_000},
	} {
		if got := AudioBitrate(c.tracks); got != c.want {
			t.Errorf("%+v: %d, want %d", c.tracks, got, c.want)
		}
	}
}
