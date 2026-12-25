package recordings

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPTranscriber(t *testing.T) {
	var gotAuth, gotModel, gotFormat, gotVAD, gotLang string
	var gotFile []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		gotModel = r.FormValue("model")
		gotFormat = r.FormValue("response_format")
		gotVAD = r.FormValue("vad_filter")
		gotLang = r.FormValue("language")
		f, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer func() { _ = f.Close() }()
		gotFile, _ = io.ReadAll(f)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"language": "uk",
			"duration": 12.5,
			"text": "  Привіт. Субтитры Здравствуйте. ",
			"segments": [
				{"id": 1, "start": 1.25, "end": 3.5, "text": " Привіт. ", "avg_logprob": -0.25, "no_speech_prob": 0.02, "compression_ratio": 1.1},
				{"id": 2, "start": 3.5, "end": 4.0, "text": "   "},
				{"id": 3, "start": 4.0, "end": 4.8, "text": " Субтитры ", "avg_logprob": -1.10, "no_speech_prob": 0.90, "compression_ratio": 1.0},
				{"id": 4, "start": 5.0, "end": 7.25, "text": " Здравствуйте. ", "avg_logprob": -0.30, "no_speech_prob": 0.04, "compression_ratio": 1.1}
			]
		}`))
	}))
	defer srv.Close()

	tr := NewHTTPTranscriber(srv.URL, "dev-key", "Systran/faster-whisper-small", "")
	out, err := tr.Transcribe(context.Background(), bytes.NewReader([]byte("fake-mp4-bytes")))
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if gotAuth != "Bearer dev-key" || gotModel != "Systran/faster-whisper-small" || gotFormat != "verbose_json" || gotVAD != "true" || gotLang != "" {
		t.Fatalf("unexpected form fields: auth=%q model=%q format=%q vad=%q lang=%q", gotAuth, gotModel, gotFormat, gotVAD, gotLang)
	}
	if string(gotFile) != "fake-mp4-bytes" {
		t.Fatalf("uploaded file = %q, want fake-mp4-bytes", gotFile)
	}

	var parsed Transcript
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unmarshal normalized transcript: %v", err)
	}
	if parsed.Version != 1 || parsed.Language != "uk" || parsed.DurationMs != 12500 || parsed.SpeechMs != 4500 {
		t.Fatalf("unexpected transcript header: %+v", parsed)
	}
	if len(parsed.Segments) != 2 || parsed.Segments[0].StartMs != 1250 || parsed.Segments[0].Text != "Привіт." || parsed.Segments[1].Text != "Здравствуйте." {
		t.Fatalf("unexpected segments: %+v", parsed.Segments)
	}
}
