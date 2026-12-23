package controller

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
)

// transferBuilds is one building build with one file, behind real links.
type transferBuilds struct {
	links       *builds.Links
	build, file uuid.UUID
	ended       bool
	limit       int64
	artifact    []byte
	mediaType   string
}

func (f *transferBuilds) UploadFile(context.Context, uuid.UUID, string, string, io.Reader, int64, models.ModuleActor) (*models.BuildFile, error) {
	return nil, errors.New("not here")
}
func (f *transferBuilds) Build(context.Context, string) (*models.Build, error) {
	return nil, errors.New("not here")
}
func (f *transferBuilds) OpenArtifact(context.Context, string) (io.ReadCloser, *models.Build, error) {
	return nil, nil, errors.New("not here")
}

func (f *transferBuilds) CheckLink(path, expires, sig string) error {
	return f.links.Check(path, expires, sig, time.Now())
}

func (f *transferBuilds) FactoryFile(_ context.Context, build, file uuid.UUID) (io.ReadCloser, *models.BuildFile, error) {
	switch {
	case build != f.build || file != f.file:
		return nil, nil, builds.ErrTransferNotFound
	case f.ended:
		return nil, nil, builds.ErrBuildEnded
	}
	return io.NopCloser(strings.NewReader("png!")), &models.BuildFile{FileID: file, Size: 4, MediaType: "image/png"}, nil
}

func (f *transferBuilds) FactoryInput(_ context.Context, build, input uuid.UUID) (io.ReadCloser, *models.BuildArtifact, error) {
	switch {
	case build != f.build || input != f.file:
		return nil, nil, builds.ErrTransferNotFound
	case f.ended:
		return nil, nil, builds.ErrBuildEnded
	}
	return io.NopCloser(strings.NewReader("bin!")), &models.BuildArtifact{Filename: "in.bin", Size: 4, MediaType: "application/octet-stream"}, nil
}

func (f *transferBuilds) FactoryArtifact(_ context.Context, build uuid.UUID, body io.Reader, size int64, mediaType string) error {
	switch {
	case build != f.build:
		return builds.ErrTransferNotFound
	case f.ended:
		return builds.ErrBuildEnded
	case size < 0:
		return builds.ErrLengthRequired
	case size > f.limit:
		return &builds.ArtifactTooLargeError{Size: size, Limit: f.limit}
	}
	b, err := io.ReadAll(body)
	f.artifact, f.mediaType = b, mediaType
	return err
}

func (f *transferBuilds) OpenSidecar(_ context.Context, _, _ string) (io.ReadCloser, *models.Build, models.BuildSidecar, error) {
	return nil, nil, models.BuildSidecar{}, builds.ErrBuildNotFound
}

func (f *transferBuilds) FactoryPutSidecar(_ context.Context, _ uuid.UUID, _ string, _ io.Reader, _ int64, _ string) error {
	return nil
}

func (f *transferBuilds) FactoryGetSidecar(_ context.Context, _ uuid.UUID, _ string) (io.ReadCloser, models.BuildSidecar, error) {
	return nil, models.BuildSidecar{}, builds.ErrTransferNotFound
}

// A factory follows its build's links: the file and the upload go through
// with a link of core's, and nothing goes without one (no signature,
// another build's, expired); the service's refusals keep their statuses.
func TestFactoryTransferRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	links, err := builds.NewLinks("secret")
	if err != nil {
		t.Fatal(err)
	}
	f := &transferBuilds{links: links, build: uuid.New(), file: uuid.New(), limit: 8}
	bc := NewBuildController(f, nil, zap.NewNop(), 1<<20)
	r := gin.New()
	r.GET("/api/factory/builds/:build/files/:file", bc.FactoryFile)
	r.PUT("/api/factory/builds/:build/artifact", bc.FactoryArtifact)
	srv := httptest.NewServer(r)
	defer srv.Close()
	soon := time.Now().Add(time.Hour)
	fileLink := srv.URL + links.Sign(builds.FilePath(f.build, f.file), soon)
	artifactLink := srv.URL + links.Sign(builds.ArtifactPath(f.build), soon)

	do := func(method, url string, body []byte) (int, string, http.Header) {
		t.Helper()
		var rd io.Reader
		if body != nil {
			rd = bytes.NewReader(body)
		}
		req, err := http.NewRequest(method, url, rd)
		if err != nil {
			t.Fatal(err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "Application/Octet-Stream; x=1")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		got, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(got), resp.Header
	}

	if code, body, h := do(http.MethodGet, fileLink, nil); code != http.StatusOK || body != "png!" ||
		h.Get("Content-Type") != "image/png" || h.Get("Content-Length") != "4" {
		t.Fatalf("file: %d %q %v", code, body, h)
	}
	if code, body, _ := do(http.MethodPut, artifactLink, []byte("mz")); code != http.StatusNoContent ||
		string(f.artifact) != "mz" || f.mediaType != "application/octet-stream" {
		t.Fatalf("artifact: %d %q, stored %q as %q", code, body, f.artifact, f.mediaType)
	}

	other := uuid.New()
	refused := map[string][2]string{
		"no signature":       {http.MethodGet, srv.URL + builds.FilePath(f.build, f.file)},
		"another file":       {http.MethodGet, strings.Replace(fileLink, f.file.String(), other.String(), 1)},
		"another build":      {http.MethodPut, strings.Replace(artifactLink, f.build.String(), other.String(), 1)},
		"the file's link":    {http.MethodPut, srv.URL + builds.ArtifactPath(f.build) + fileLink[strings.Index(fileLink, "?"):]},
		"expired":            {http.MethodGet, srv.URL + links.Sign(builds.FilePath(f.build, f.file), time.Now().Add(-time.Minute))},
		"a changed expiry":   {http.MethodGet, strings.Replace(fileLink, "expires=", "expires=9", 1)},
		"a changed artifact": {http.MethodPut, strings.Replace(artifactLink, "sig=", "sig=0", 1)},
	}
	for name, c := range refused {
		f.artifact = nil
		if code, body, _ := do(c[0], c[1], []byte("mz")); code != http.StatusForbidden || f.artifact != nil {
			t.Errorf("%s: %d %q", name, code, body)
		}
	}
	if code, _, _ := do(http.MethodGet, srv.URL+"/api/factory/builds/x/files/y", nil); code != http.StatusNotFound {
		t.Errorf("a path naming no build: %d", code)
	}

	// The service's refusals, each with its status.
	if code, _, _ := do(http.MethodPut, artifactLink, []byte("123456789")); code != http.StatusRequestEntityTooLarge {
		t.Errorf("over the limit: %d", code)
	}
	req, _ := http.NewRequest(http.MethodPut, artifactLink, io.MultiReader(strings.NewReader("mz"))) // no length: chunked
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != http.StatusLengthRequired {
		t.Errorf("no length: %v %v", resp, err)
	} else {
		_ = resp.Body.Close()
	}
	f.ended = true
	if code, _, _ := do(http.MethodGet, fileLink, nil); code != http.StatusConflict {
		t.Errorf("file of an ended build: %d", code)
	}
	if code, _, _ := do(http.MethodPut, artifactLink, []byte("mz")); code != http.StatusConflict {
		t.Errorf("artifact of an ended build: %d", code)
	}
}

type sidecarStubBuilds struct {
	transferBuilds
	record    *models.Build
	payload   []byte
	openCalls int
}

func (s *sidecarStubBuilds) Build(_ context.Context, id string) (*models.Build, error) {
	if s.record == nil || id != s.record.BuildID.String() {
		return nil, builds.ErrBuildNotFound
	}
	return s.record, nil
}

func (s *sidecarStubBuilds) OpenSidecar(_ context.Context, id, key string) (io.ReadCloser, *models.Build, models.BuildSidecar, error) {
	if s.record == nil || id != s.record.BuildID.String() {
		return nil, nil, models.BuildSidecar{}, builds.ErrBuildNotFound
	}
	sc, ok := models.SidecarByKey(s.record.Sidecars, key)
	if !ok {
		return nil, s.record, models.BuildSidecar{}, &builds.ValidationError{Message: "sidecar not found"}
	}
	s.openCalls++
	return seekReadCloser{bytes.NewReader(s.payload)}, s.record, sc, nil
}

func TestDownloadSidecar_ETagAndRange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	payload := []byte("00401000 .text main\n00401040 .text helper\n")
	sha := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	buildID := uuid.New()
	opID := uuid.New()
	svc := &sidecarStubBuilds{
		payload: payload,
		record: &models.Build{
			BuildID:     buildID,
			OperationID: opID,
			State:       models.BuildStateSucceeded,
			Sidecars: []models.BuildSidecar{{
				Key:       "link.map",
				Filename:  "mammoth.link.map",
				Size:      int64(len(payload)),
				SHA256:    strings.ToUpper(sha),
				MediaType: "text/plain; charset=utf-8",
			}},
		},
	}
	bc := NewBuildController(svc, nil, zap.NewNop(), 1<<20)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", uuid.NewString())
		c.Set("roles", []string{"admin"})
		c.Next()
	})
	r.GET("/api/v1/builds/:id/sidecars/:key", bc.DownloadSidecar)

	path := "/api/v1/builds/" + buildID.String() + "/sidecars/link.map"
	wantETag := `"` + sha + `"`

	t.Run("full body sets ETag and Accept-Ranges", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != string(payload) {
			t.Fatalf("got %d %q", w.Code, w.Body.String())
		}
		if got := w.Header().Get("ETag"); got != wantETag {
			t.Fatalf("ETag = %q, want %q", got, wantETag)
		}
		if got := w.Header().Get("Accept-Ranges"); got != "bytes" {
			t.Fatalf("Accept-Ranges = %q, want bytes", got)
		}
		if got := w.Header().Get("Cache-Control"); got != "private, no-cache" {
			t.Fatalf("Cache-Control = %q", got)
		}
	})

	t.Run("matching If-None-Match returns 304 without opening store", func(t *testing.T) {
		before := svc.openCalls
		for _, hdr := range []string{wantETag, `W/` + wantETag, `"other", ` + wantETag} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("If-None-Match", hdr)
			r.ServeHTTP(w, req)
			if w.Code != http.StatusNotModified {
				t.Fatalf("If-None-Match %s: code = %d, want 304", hdr, w.Code)
			}
			if w.Body.Len() != 0 {
				t.Fatalf("If-None-Match %s: unexpected body %q", hdr, w.Body.String())
			}
			if got := w.Header().Get("ETag"); got != wantETag {
				t.Fatalf("If-None-Match %s: ETag = %q", hdr, got)
			}
		}
		if svc.openCalls != before {
			t.Fatalf("OpenSidecar called %d times on 304, want 0", svc.openCalls-before)
		}
	})

	t.Run("Range header returns 206 Partial Content", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Range", "bytes=0-7")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusPartialContent || w.Body.String() != "00401000" {
			t.Fatalf("got %d %q, want 206 %q", w.Code, w.Body.String(), "00401000")
		}
		if got := w.Header().Get("Content-Range"); !strings.HasPrefix(got, "bytes 0-7/") {
			t.Fatalf("Content-Range = %q", got)
		}
	})

	t.Run("preview=1 serves allowlisted types inline and keeps dangerous types as attachment", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path+"?preview=1", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("preview text/plain: code = %d", w.Code)
		}
		if got := w.Header().Get("Content-Type"); got != "text/plain" {
			t.Fatalf("preview Content-Type = %q, want text/plain", got)
		}
		if got := w.Header().Get("Content-Disposition"); !strings.HasPrefix(got, "inline;") {
			t.Fatalf("preview Content-Disposition = %q, want inline", got)
		}

		svc.record.Sidecars = append(svc.record.Sidecars, models.BuildSidecar{
			Key:       "report.html",
			Filename:  "report.html",
			Size:      int64(len(payload)),
			SHA256:    sha,
			MediaType: "text/html",
		})
		w2 := httptest.NewRecorder()
		req2 := httptest.NewRequest(http.MethodGet, "/api/v1/builds/"+buildID.String()+"/sidecars/report.html?preview=1", nil)
		r.ServeHTTP(w2, req2)
		if got := w2.Header().Get("Content-Type"); got != "application/octet-stream" {
			t.Fatalf("dangerous preview Content-Type = %q, want application/octet-stream", got)
		}
		if got := w2.Header().Get("Content-Disposition"); !strings.HasPrefix(got, "attachment;") {
			t.Fatalf("dangerous preview Content-Disposition = %q, want attachment", got)
		}
	})
}
