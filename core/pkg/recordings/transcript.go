package recordings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
)

// A media stream's recording's transcript: speech-to-text made by an external
// OpenAI-compatible /v1/audio/transcriptions server from its encoded MP4, kept
// beside it (transcript/<id>.json) and deleted with it. Made as the recording
// is encoded, and otherwise (a recording encoded before transcription was
// enabled, or one whose transcription failed) the first time it is asked for.

func transcriptKey(id uuid.UUID) string { return fmt.Sprintf("transcript/%s.json", id) }

const (
	maxTranscript      = 16 << 20
	transcriberTimeout = 10 * time.Minute
)

// ErrNoTranscriber: core has no transcriber configured.
var ErrNoTranscriber = errors.New("core has no transcriber configured")

// ErrTranscriberAway: the remote transcriber could not be reached or failed transiently.
var ErrTranscriberAway = errors.New("the transcriber is away")

// Transcriber transcribes an encoded MP4 recording into a normalized
// Transcript JSON payload.
type Transcriber interface {
	Transcribe(ctx context.Context, recording io.Reader) ([]byte, error)
}

// Transcript is the normalized JSON stored at transcript/<id>.json and served
// by GET /api/v1/recordings/:id/transcript.
type Transcript struct {
	Version    int                 `json:"version"`
	Language   string              `json:"language,omitempty"`
	DurationMs int64               `json:"duration_ms"`
	SpeechMs   int64               `json:"speech_ms"`
	Text       string              `json:"text"`
	Segments   []TranscriptSegment `json:"segments"`
}

// TranscriptSegment is one timestamped utterance in a recording's transcript.
type TranscriptSegment struct {
	ID      int    `json:"id"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
	Text    string `json:"text"`
}

// HTTPTranscriber calls an OpenAI-compatible POST /v1/audio/transcriptions
// endpoint (e.g. Speaches).
type HTTPTranscriber struct {
	url      string
	apiKey   string
	model    string
	language string
	client   *http.Client
}

// NewHTTPTranscriber builds a client targeting baseURL (e.g. http://logos-transcriber:8000).
func NewHTTPTranscriber(baseURL, apiKey, model, language string) *HTTPTranscriber {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	switch {
	case strings.HasSuffix(base, "/v1/audio/transcriptions"):
	case strings.HasSuffix(base, "/v1"):
		base += "/audio/transcriptions"
	default:
		base += "/v1/audio/transcriptions"
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = "Systran/faster-whisper-small"
	}
	return &HTTPTranscriber{
		url:      base,
		apiKey:   strings.TrimSpace(apiKey),
		model:    model,
		language: strings.TrimSpace(language),
		client:   &http.Client{Timeout: transcriberTimeout},
	}
}

type openAIVerboseTranscript struct {
	Language string  `json:"language"`
	Duration float64 `json:"duration"`
	Text     string  `json:"text"`
	Segments []struct {
		ID               int     `json:"id"`
		Start            float64 `json:"start"`
		End              float64 `json:"end"`
		Text             string  `json:"text"`
		AvgLogprob       float64 `json:"avg_logprob"`
		NoSpeechProb     float64 `json:"no_speech_prob"`
		CompressionRatio float64 `json:"compression_ratio"`
	} `json:"segments"`
}

func (t *HTTPTranscriber) Transcribe(ctx context.Context, recording io.Reader) ([]byte, error) {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		err := func() error {
			fw, err := mw.CreateFormFile("file", "recording.mp4")
			if err != nil {
				return err
			}
			if _, err := io.Copy(fw, recording); err != nil {
				return err
			}
			if err := mw.WriteField("model", t.model); err != nil {
				return err
			}
			if err := mw.WriteField("response_format", "verbose_json"); err != nil {
				return err
			}
			if err := mw.WriteField("vad_filter", "true"); err != nil {
				return err
			}
			if err := mw.WriteField("temperature", "0"); err != nil {
				return err
			}
			if t.language != "" {
				if err := mw.WriteField("language", t.language); err != nil {
					return err
				}
			}
			return mw.Close()
		}()
		_ = pw.CloseWithError(err)
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, pr)
	if err != nil {
		_ = pr.Close()
		return nil, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if t.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTranscriberAway, err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
		raw, err := io.ReadAll(io.LimitReader(resp.Body, maxTranscript+1))
		if err != nil {
			return nil, fmt.Errorf("%w: its transcript did not arrive: %v", ErrTranscriberAway, err)
		}
		if len(raw) > maxTranscript {
			return nil, &Refusal{Msg: "the transcript is past 16 MiB"}
		}
		return normalizeVerboseTranscript(raw)
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, &Refusal{Msg: string(bytes.TrimSpace(msg))}
	default:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("%w: %s %s", ErrTranscriberAway, resp.Status, bytes.TrimSpace(msg))
	}
}

func normalizeVerboseTranscript(raw []byte) ([]byte, error) {
	var wire openAIVerboseTranscript
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, fmt.Errorf("parse transcript response: %w", err)
	}
	out := Transcript{
		Version:    1,
		Language:   strings.TrimSpace(wire.Language),
		DurationMs: int64(math.Round(max(0, wire.Duration) * 1000)),
		Text:       strings.TrimSpace(wire.Text),
		Segments:   make([]TranscriptSegment, 0, len(wire.Segments)),
	}
	var (
		speechMs  int64
		keptTexts []string
	)
	for i, seg := range wire.Segments {
		text := strings.TrimSpace(seg.Text)
		if isRecordingHallucination(text, seg.AvgLogprob, seg.NoSpeechProb, seg.CompressionRatio) {
			continue
		}
		startMs := int64(math.Round(max(0, seg.Start) * 1000))
		endMs := int64(math.Round(max(0, seg.End) * 1000))
		if endMs > startMs {
			speechMs += endMs - startMs
		}
		id := seg.ID
		if id <= 0 {
			id = i + 1
		}
		out.Segments = append(out.Segments, TranscriptSegment{
			ID:      id,
			StartMs: startMs,
			EndMs:   endMs,
			Text:    text,
		})
		keptTexts = append(keptTexts, text)
	}
	if len(wire.Segments) > 0 {
		out.Text = strings.Join(keptTexts, " ")
	}
	out.SpeechMs = speechMs
	return json.Marshal(out)
}

func isRecordingHallucination(text string, avgLogprob, noSpeechProb, compressionRatio float64) bool {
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

// Transcript reads an encoded media recording's transcript (JSON): the one
// kept, else made now (one at a time; the next asking takes the one made).
func (s *Service) Transcript(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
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
	if body, _, err := s.store.Get(ctx, transcriptKey(id)); err == nil {
		return body, rec, nil
	}
	if s.transcriber == nil {
		return nil, rec, ErrNoTranscriber
	}
	s.transcribing.Lock()
	defer s.transcribing.Unlock()
	if body, _, err := s.store.Get(ctx, transcriptKey(id)); err == nil {
		return body, rec, nil
	}
	video, _, err := s.store.Get(ctx, videoKey(id))
	if err != nil {
		return nil, rec, fmt.Errorf("its sound: %w", err)
	}
	defer func() { _ = video.Close() }()
	b, err := s.makeTranscript(ctx, id, video)
	if err != nil {
		return nil, rec, err
	}
	return io.NopCloser(bytes.NewReader(b)), rec, nil
}

// makeTranscript has the transcriber transcribe a recording's encoded sound
// and keeps the result in the store.
func (s *Service) makeTranscript(ctx context.Context, id uuid.UUID, video io.Reader) ([]byte, error) {
	if s.transcriber == nil {
		return nil, ErrNoTranscriber
	}
	b, err := s.transcriber.Transcribe(ctx, video)
	if err != nil {
		return nil, fmt.Errorf("transcribe its sound: %w", err)
	}
	if err := s.store.Put(ctx, transcriptKey(id), bytes.NewReader(b), int64(len(b)), "application/json"); err != nil {
		s.logger.Warn("A recording's transcript is not kept", zap.String("recording_id", id.String()), zap.Error(err))
	}
	return b, nil
}
