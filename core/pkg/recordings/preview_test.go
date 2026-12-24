package recordings

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

type previewEncoder struct {
	mediaEncoder
	previews int
	maps     int
	failPrev bool
}

func (e *previewEncoder) VideoPreview(_ context.Context, durationMs int64, recording io.Reader) ([]byte, error) {
	e.previews++
	if e.failPrev {
		return nil, fmt.Errorf("%w: down", ErrEncoderAway)
	}
	b, _ := io.ReadAll(recording)
	return []byte(fmt.Sprintf("JPG:%d:%s", durationMs, b)), nil
}

func (e *previewEncoder) AudioMap(_ context.Context, _ io.Reader) ([]byte, error) {
	e.maps++
	peaks := base64.StdEncoding.EncodeToString([]byte{0xf0, 0x40, 0xe0, 0x60})
	spec := base64.StdEncoding.EncodeToString(make([]byte, 48*4))
	return []byte(fmt.Sprintf(`{"version":1,"duration_ms":2000,"noise_db":-50.5,"peaks":{"per_s":50,"data":%q},"spectrogram":{"cols_per_s":4,"bands":48,"data":%q},"segments":[[200,800,-12,-18,22]]}`, peaks, spec)), nil
}

func TestVideoAndAudioPreviews(t *testing.T) {
	ctx := context.Background()
	g := newRig(testConfig())
	enc := &previewEncoder{}
	g.svc.WithEncoder(enc)

	// Media video recording: preview built at encode time, served from cache, deleted with recording.
	vTracks := []protocol.MediaTrack{{ID: 1, Kind: protocol.MediaVideo, Codec: protocol.CodecMJPEG, Width: 320, Height: 240}}
	r := g.svc.Begin(ctx, Beginning{TaskID: g.task.TaskID, Front: models.RecordingFrontMedia, Tracks: vTracks})
	r.Frame(1, 0, true, []byte("f0"))
	r.Frame(1, 500, true, []byte("f1"))
	r.End(models.RecordingEndTaskEnded)
	vidID := r.ID()

	if _, _, err := g.svc.VideoPreview(ctx, vidID); !errors.Is(err, ErrNotVideo) {
		t.Fatalf("before conversion: %v", err)
	}
	if err := g.svc.ConvertNext(ctx); err != nil {
		t.Fatal(err)
	}
	if enc.previews != 1 {
		t.Fatalf("expected 1 eager preview, got %d", enc.previews)
	}
	body, _, err := g.svc.VideoPreview(ctx, vidID)
	if err != nil {
		t.Fatal(err)
	}
	jpg, _ := io.ReadAll(body)
	_ = body.Close()
	if string(jpg) != "JPG:500:MP4" || enc.previews != 1 {
		t.Fatalf("served %q, previews=%d", jpg, enc.previews)
	}
	if _, _, err := g.svc.AudioPreview(ctx, vidID); !errors.Is(err, ErrNoSound) {
		t.Fatalf("video-only audio preview: %v", err)
	}

	// Audio-only recording: audio preview summarized and cached; no video preview.
	aTracks := []protocol.MediaTrack{{ID: 1, Kind: protocol.MediaAudio, Codec: protocol.CodecPCMS16LE, Rate: 16000, Channels: 1}}
	ar := g.svc.Begin(ctx, Beginning{TaskID: g.task.TaskID, Front: models.RecordingFrontMedia, Tracks: aTracks})
	ar.Frame(1, 0, true, make([]byte, 320))
	ar.Frame(1, 1000, true, make([]byte, 320))
	ar.End(models.RecordingEndTaskEnded)
	audID := ar.ID()
	if err := g.svc.ConvertNext(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := g.svc.VideoPreview(ctx, audID); !errors.Is(err, ErrNoPicture) {
		t.Fatalf("audio-only video preview: %v", err)
	}
	abody, _, err := g.svc.AudioPreview(ctx, audID)
	if err != nil {
		t.Fatal(err)
	}
	rawSummary, _ := io.ReadAll(abody)
	_ = abody.Close()
	var summary AudioPreviewSummary
	if err := json.Unmarshal(rawSummary, &summary); err != nil {
		t.Fatalf("unmarshal audio summary: %v", err)
	}
	if summary.Version != 2 || summary.Cols != audioPreviewCols ||
		summary.LoudCount != 1 || len(summary.Segments) != 1 || summary.Segments[0] != [2]int64{200, 800} {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	// Deleting removes preview objects too.
	for _, id := range []uuid.UUID{vidID, audID} {
		if _, err := g.svc.Delete(ctx, id); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(g.store.Keys(), previewKey(id)) || slices.Contains(g.store.Keys(), audioPreviewKey(id)) {
			t.Fatalf("preview keys remained after delete: %v", g.store.Keys())
		}
	}

	// Lazy fallback when preview failed at encode time.
	g2 := newRig(testConfig())
	enc2 := &previewEncoder{failPrev: true}
	g2.svc.WithEncoder(enc2)
	dr := g2.svc.Begin(ctx, Beginning{TaskID: g2.task.TaskID, Front: "rdp", Width: 800, Height: 600})
	dr.FromGuacd([]byte("4.sync,1.0;"))
	dr.End(models.RecordingEndClosed)
	if err := g2.svc.ConvertNext(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := g2.svc.VideoPreview(ctx, dr.ID()); !errors.Is(err, ErrEncoderAway) {
		t.Fatalf("expected ErrEncoderAway, got %v", err)
	}
	enc2.failPrev = false
	if b2, _, err := g2.svc.VideoPreview(ctx, dr.ID()); err != nil {
		t.Fatal(err)
	} else {
		_ = b2.Close()
	}
	if !slices.Contains(g2.store.Keys(), previewKey(dr.ID())) {
		t.Fatal("lazy desktop preview was not stored")
	}
}
