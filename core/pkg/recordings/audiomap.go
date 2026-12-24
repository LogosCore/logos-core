package recordings

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// A media stream's recording's audio map (docs: media_stream, The
// recording): what the web app's player shows of the whole of its sound to
// go through it (peaks, a coarse spectrogram, the stretches louder than its
// noise), made by the encoder's /audio-map from its MP4, kept beside it
// (map/<id>.json) and deleted with it. Made as the recording is encoded,
// and otherwise (a recording encoded before maps were, one whose map
// failed) the first time it is asked for.

func mapKey(id uuid.UUID) string { return fmt.Sprintf("map/%s.json", id) }

// maxAudioMap bounds a map core takes: an hour's is about 1.5 MB.
const maxAudioMap = 64 << 20

// AudioMapper makes a recording's audio map: guacenc-worker's /audio-map.
type AudioMapper interface {
	AudioMap(ctx context.Context, recording io.Reader) ([]byte, error)
}

func (e *httpEncoder) AudioMap(ctx context.Context, recording io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url+"/audio-map", recording)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "video/mp4")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncoderAway, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		b, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioMap+1))
		if err != nil {
			return nil, fmt.Errorf("%w: its map did not arrive: %v", ErrEncoderAway, err)
		}
		if len(b) > maxAudioMap {
			return nil, &Refusal{Msg: "the map is past 64 MiB"}
		}
		return b, nil
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, &Refusal{Msg: string(bytes.TrimSpace(msg))}
	default:
		return nil, fmt.Errorf("%w: %s", ErrEncoderAway, resp.Status)
	}
}

// ErrNoSound: the recording has no sound to map (a desktop's, a terminal's,
// a stream of pictures alone).
var ErrNoSound = errors.New("it has no sound")

// ErrNoMapper: core has no encoder that makes audio maps.
var ErrNoMapper = errors.New("core has no encoder to map its sound")

// hasSound: rec is a media stream's with an audio track.
func hasSound(rec *models.Recording) bool {
	if rec.Front != models.RecordingFrontMedia {
		return false
	}
	for _, t := range rec.Tracks {
		if t.Kind == protocol.MediaAudio {
			return true
		}
	}
	return false
}

// AudioMap reads an encoded media recording's audio map (JSON): the one
// kept, else made now (one at a time; the next asking takes the one made).
func (s *Service) AudioMap(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	rec, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	switch {
	case rec.CleanedAt != nil:
		return nil, rec, ErrCleaned
	case !hasSound(rec):
		return nil, rec, ErrNoSound
	case rec.Video != models.RecordingVideoConverted:
		return nil, rec, ErrNotVideo
	}
	if body, _, err := s.store.Get(ctx, mapKey(id)); err == nil {
		return body, rec, nil
	}
	s.mapping.Lock()
	defer s.mapping.Unlock()
	if body, _, err := s.store.Get(ctx, mapKey(id)); err == nil {
		return body, rec, nil
	}
	video, _, err := s.store.Get(ctx, videoKey(id))
	if err != nil {
		return nil, rec, fmt.Errorf("its sound: %w", err)
	}
	defer func() { _ = video.Close() }()
	b, err := s.makeAudioMap(ctx, id, video)
	if err != nil {
		return nil, rec, err
	}
	return io.NopCloser(bytes.NewReader(b)), rec, nil
}

// makeAudioMap has the encoder map a recording's encoded sound, and keeps
// the map.
func (s *Service) makeAudioMap(ctx context.Context, id uuid.UUID, video io.Reader) ([]byte, error) {
	m, ok := s.encoder.(AudioMapper)
	if !ok || s.encoder == nil {
		return nil, ErrNoMapper
	}
	b, err := m.AudioMap(ctx, video)
	if err != nil {
		return nil, fmt.Errorf("map its sound: %w", err)
	}
	if err := s.store.Put(ctx, mapKey(id), bytes.NewReader(b), int64(len(b)), "application/json"); err != nil {
		s.logger.Warn("A recording's audio map is not kept", zap.String("recording_id", id.String()), zap.Error(err))
	}
	if summary, err := summarizeAudioMap(b); err == nil {
		if err := s.store.Put(ctx, audioPreviewKey(id), bytes.NewReader(summary), int64(len(summary)), "application/json"); err != nil {
			s.logger.Warn("A recording's audio preview is not kept", zap.String("recording_id", id.String()), zap.Error(err))
		}
	}
	return b, nil
}
