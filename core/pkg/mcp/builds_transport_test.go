package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
)

// memBuildBytes is the byte side of builds, in memory: what was uploaded and
// who by, and the one artifact every succeeded build has here.
type memBuildBytes struct {
	files map[string][]byte
	names map[string]string
	actor *models.ModuleActor
	op    uuid.UUID
	// artifact is nil when there is none to open (it was removed since the
	// build was read).
	artifact []byte
	opened   int
}

func (m *memBuildBytes) UploadFile(_ context.Context, op uuid.UUID, name, mediaType string, body io.Reader, size int64, actor models.ModuleActor) (*models.BuildFile, error) {
	raw, _ := io.ReadAll(body)
	if int64(len(raw)) != size {
		return nil, &builds.ValidationError{Message: "the upload ended early"}
	}
	sum := sha256.Sum256(raw)
	f := &models.BuildFile{FileID: uuid.New(), OperationID: op, Name: name, Size: size, MediaType: mediaType, SHA256: hex.EncodeToString(sum[:])}
	m.files, m.names, m.actor, m.op = map[string][]byte{}, map[string]string{}, &actor, op
	m.files[f.FileID.String()], m.names[f.FileID.String()] = raw, name
	return f, nil
}

func (m *memBuildBytes) OpenArtifact(_ context.Context, _ string) (io.ReadCloser, *models.Build, error) {
	m.opened++
	if m.artifact == nil {
		return nil, &models.Build{}, &builds.ValidationError{Message: "the build has no artifact to download"}
	}
	return io.NopCloser(bytes.NewReader(m.artifact)), &models.Build{Artifact: &models.BuildArtifact{Filename: "bob.exe", Size: int64(len(m.artifact)),
		SHA256: "ABCDEF0123"}}, nil
}

// buildBytesRouter fronts the two byte handlers as /api/v1/mcp does: behind
// an agent key, and (the /anon paths) with none.
func buildBytesRouter(s *Server, key *models.AgentKey) *gin.Engine {
	gin.SetMode(gin.TestMode)
	agent := func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}
	r := gin.New()
	r.POST("/mcp/build-files", agent, s.BuildFileHandler())
	r.GET("/mcp/builds/:id/artifact", agent, s.BuildArtifactHandler())
	r.POST("/anon/build-files", s.BuildFileHandler())
	r.GET("/anon/builds/:id/artifact", s.BuildArtifactHandler())
	return r
}

// newBuildBytesServer is a server built as the app builds it, for one agent
// key: the build world of the key's owner, and the byte store behind it.
func newBuildBytesServer(t *testing.T, key *models.AgentKey) (*Server, *memBuildBytes, *buildWorld) {
	t.Helper()
	base, w, _ := newBuildWorldOf(t, key.UserID, models.OperationRoleOperator, key.AllowWrites)
	store := &memBuildBytes{artifact: []byte("MZ\x00\x01 the minion's keys")}
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: base.deps.OperationRepo, Builds: w,
		BuildBytes: store, BuildFileMaxSize: 16})
	t.Cleanup(s.Close)
	return s, store, w
}

func uploadBody(operationID, filename string, content []byte) (*bytes.Buffer, string) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if operationID != "" {
		_ = mw.WriteField("operationId", operationID)
	}
	if filename != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
		h.Set("Content-Type", "image/vnd.microsoft.icon; charset=binary")
		part, _ := mw.CreatePart(h)
		_, _ = part.Write(content)
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

func postBuildFile(t *testing.T, r *gin.Engine, path, operationID, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := uploadBody(operationID, filename, content)
	req := httptest.NewRequest(http.MethodPost, path, body)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func getArtifact(t *testing.T, r *gin.Engine, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

// A build file goes up as raw bytes, gated as a write tool: an agent key
// that allows writes and an operator's role. It answers the id create_build
// takes for a file field.
func TestBuildFileUpload(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	s, store, w := newBuildBytesServer(t, key)
	r := buildBytesRouter(s, key)
	opID := w.opID.String()

	if res := postBuildFile(t, r, "/anon/build-files", opID, "icon.ico", []byte("icon")); res.Code != http.StatusForbidden {
		t.Errorf("no agent key: %d %s", res.Code, res.Body)
	}
	for _, bad := range []struct{ op, file string }{{"", "icon.ico"}, {opID, ""}} {
		if res := postBuildFile(t, r, "/mcp/build-files", bad.op, bad.file, []byte("icon")); res.Code != http.StatusBadRequest {
			t.Errorf("%+v: %d %s", bad, res.Code, res.Body)
		}
	}
	// Said before the bytes are read.
	if res := postBuildFile(t, r, "/mcp/build-files", opID, "big.ico", []byte(strings.Repeat("x", 17))); res.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("over the limit: %d %s", res.Code, res.Body)
	}

	res := postBuildFile(t, r, "/mcp/build-files", opID, `C:\icons\..\icon.ico`, []byte("icon"))
	if res.Code != http.StatusCreated {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
	sum := sha256.Sum256([]byte("icon"))
	for _, want := range []string{`"name":"icon.ico"`, `"size":4`, `"sha256":"` + hex.EncodeToString(sum[:]) + `"`, `"mediaType":"image/vnd.microsoft.icon"`,
		"Give the id as the value of a file field in create_build."} {
		if !strings.Contains(res.Body.String(), want) {
			t.Errorf("missing %s in %s", want, res.Body)
		}
	}
	id := storeFileID(t, res)
	if len(store.files) != 1 || store.names[id] != "icon.ico" || string(store.files[id]) != "icon" ||
		store.op != w.opID || store.actor == nil || store.actor.Type != "user" || store.actor.ID != key.UserID.String() || store.actor.Name != "alice" {
		t.Errorf("what was stored: %+v (actor %+v)", store.names, store.actor)
	}

	// The gates every write tool has.
	readOnly := testAgentKey(models.OperationRoleOperator, false)
	s2, store2, w2 := newBuildBytesServer(t, readOnly)
	if res := postBuildFile(t, buildBytesRouter(s2, readOnly), "/mcp/build-files", w2.opID.String(), "icon.ico", []byte("icon")); res.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(res.Body.String(), "read-only") || len(store2.files) != 0 {
		t.Errorf("a read-only key: %d %s", res.Code, res.Body)
	}
	viewer := testAgentKey(models.OperationRoleViewer, true)
	s3, store3, w3 := newBuildBytesServer(t, viewer)
	if res := postBuildFile(t, buildBytesRouter(s3, viewer), "/mcp/build-files", w3.opID.String(), "icon.ico", []byte("icon")); res.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(res.Body.String(), "forbidden") || len(store3.files) != 0 {
		t.Errorf("a viewer-capped key: %d %s", res.Code, res.Body)
	}
}

func storeFileID(t *testing.T, res *httptest.ResponseRecorder) string {
	t.Helper()
	start := strings.Index(res.Body.String(), `"id":"`)
	if start < 0 {
		t.Fatalf("no id in %s", res.Body)
	}
	return strings.Split(res.Body.String()[start+6:], `"`)[0]
}

// An artifact comes down as a file, for an operator's key: the human route's
// rule. What is not there is a 404; what the key may not have is a 422.
func TestBuildArtifactDownload(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	s, store, _ := newBuildBytesServer(t, key)
	r := buildBytesRouter(s, key)

	if res := getArtifact(t, r, "/anon/builds/b1/artifact"); res.Code != http.StatusForbidden {
		t.Errorf("no agent key: %d %s", res.Code, res.Body)
	}
	for path, want := range map[string]int{"/mcp/builds/nope/artifact": http.StatusNotFound, "/mcp/builds/b3/artifact": http.StatusUnprocessableEntity,
		"/mcp/builds/b2/artifact": http.StatusUnprocessableEntity} {
		if res := getArtifact(t, r, path); res.Code != want || store.opened != 0 {
			t.Errorf("%s: %d, want %d (%s); opened %d", path, res.Code, want, res.Body, store.opened)
		}
	}

	res := getArtifact(t, r, "/mcp/builds/b1/artifact")
	if res.Code != http.StatusOK || res.Body.String() != string(store.artifact) {
		t.Fatalf("%d %q", res.Code, res.Body)
	}
	for header, want := range map[string]string{
		"Content-Type":            "application/octet-stream",
		"Content-Disposition":     `attachment; filename="bob.exe"`,
		"Content-Length":          fmt.Sprint(len(store.artifact)),
		"Etag":                    `"abcdef0123"`,
		"Cache-Control":           "private, no-store",
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "default-src 'none'; sandbox",
	} {
		if got := res.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}

	// The artifact is an operator's: a viewer-capped key is refused, before a byte is opened.
	viewer := testAgentKey(models.OperationRoleViewer, true)
	s2, store2, _ := newBuildBytesServer(t, viewer)
	if res := getArtifact(t, buildBytesRouter(s2, viewer), "/mcp/builds/b1/artifact"); res.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(res.Body.String(), "forbidden") || store2.opened != 0 {
		t.Errorf("a viewer-capped key: %d %s", res.Code, res.Body)
	}

	// Removed between the read and the open: a refusal, and no half answer.
	store.artifact = nil
	if res := getArtifact(t, r, "/mcp/builds/b1/artifact"); res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "no artifact") {
		t.Errorf("gone since it was read: %d %s", res.Code, res.Body)
	}
}

// headerFilename keeps a quoted header value quotable, whatever a factory
// named the file.
func TestHeaderFilename(t *testing.T) {
	if got := headerFilename(`ev"il\name` + "\r\n" + "x.exe"); got != `ev_il_name__x.exe` {
		t.Errorf("%q", got)
	}
}
