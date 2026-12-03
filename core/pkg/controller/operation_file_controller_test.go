package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"go.uber.org/zap"
)

// keptFiles is the operation files service in memory: files and groups by
// id, each file read back seekable as the store's are.
type keptFiles struct {
	max    int64
	files  map[uuid.UUID]*models.OperationFile
	groups map[uuid.UUID]*models.OperationFileGroup
	bytes  map[uuid.UUID][]byte
	// read is how much of an upload's body was read.
	read int
}

func newKeptFiles(max int64) *keptFiles {
	return &keptFiles{max: max, files: map[uuid.UUID]*models.OperationFile{}, groups: map[uuid.UUID]*models.OperationFileGroup{},
		bytes: map[uuid.UUID][]byte{}}
}

func (k *keptFiles) MaxSize() int64 { return k.max }

func (k *keptFiles) Group(_ context.Context, id uuid.UUID) (*models.OperationFileGroup, error) {
	g, ok := k.groups[id]
	if !ok {
		return nil, operationfiles.ErrGroupGone
	}
	return g, nil
}

func (k *keptFiles) Put(_ context.Context, op uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error) {
	g, ok := k.groups[target.GroupID]
	if target.GroupID != uuid.Nil && (!ok || g.OperationID != op) {
		return nil, operationfiles.ErrGroupGone
	}
	b, err := io.ReadAll(io.LimitReader(body, k.max+1))
	k.read += len(b)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > k.max {
		return nil, operationfiles.ErrTooLarge
	}
	if target.GroupID == uuid.Nil {
		g = &models.OperationFileGroup{GroupID: uuid.New(), OperationID: op, Name: target.GroupName, CreatedBy: by}
		k.groups[g.GroupID] = g
	}
	g.Files++
	f := &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: g.GroupID, Name: name, Size: int64(len(b)), SHA256: "abc123",
		ContentType: "text/plain; charset=utf-8", UploadedBy: by}
	f.CreateAt = time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	k.files[f.FileID], k.bytes[f.FileID] = f, b
	return f, nil
}

func (k *keptFiles) Get(_ context.Context, id uuid.UUID) (*models.OperationFile, error) {
	f, ok := k.files[id]
	if !ok {
		return nil, operationfiles.ErrNotFound
	}
	return f, nil
}

// DistributedFileFor takes a link whose sig is "good" alone.
func (k *keptFiles) DistributedFileFor(ctx context.Context, _, fileID uuid.UUID, _, sig string) (*models.OperationFile, error) {
	if sig != "good" {
		return nil, operationfiles.ErrLinkRefused
	}
	return k.Get(ctx, fileID)
}

type seekCloser struct{ *bytes.Reader }

func (seekCloser) Close() error { return nil }

func (k *keptFiles) Open(_ context.Context, f *models.OperationFile) (io.ReadCloser, error) {
	b, ok := k.bytes[f.FileID]
	if !ok {
		return nil, errors.New("no such object")
	}
	return seekCloser{bytes.NewReader(b)}, nil
}

// fileTestRouter serves the two routes as who, a user of the app.
func fileTestRouter(files *keptFiles, ops operationsByID, who *uuid.UUID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	oc := NewOperationFileController(files, opsRepo{ops: ops}, zap.NewNop())
	r := gin.New()
	as := func(c *gin.Context) {
		c.Set("userID", who.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
	}
	r.POST("/operation-files", as, oc.Upload)
	r.GET("/operation-files/:id", as, oc.Download)
	// A channel's, outside the users' routes: the link is the credential.
	r.GET("/channel/distribution/:strategy/:file", oc.DistributionFile)
	return r
}

// multipartBody is a form with its fields in order: name=value pairs, and
// the file part where its name is "file".
func multipartBody(t *testing.T, fields [][2]string, fileName string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range fields {
		if f[0] == "file" {
			part, err := w.CreateFormFile("file", fileName)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write(content)
			continue
		}
		_ = w.WriteField(f[0], f[1])
	}
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

// An operator's upload is kept under the operation and its name, by who sent
// it, in a new group named as it says or in the group it names; a viewer's
// is refused before the file is read, as is one whose operation or group
// comes after its file, whose group is gone or another operation's, or that
// is over the largest taken.
func TestOperationFileUpload(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	opID := uuid.New()
	ops := operationsByID{opID: {OperationID: opID, Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}}
	files := newKeptFiles(100)
	who := operator
	r := fileTestRouter(files, ops, &who)
	post := func(fields [][2]string, name string, content []byte) *httptest.ResponseRecorder {
		body, ct := multipartBody(t, fields, name, content)
		req := httptest.NewRequest(http.MethodPost, "/operation-files", body)
		req.Header.Set("Content-Type", ct)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	inOrder := [][2]string{{"operationId", opID.String()}, {"groupName", "Loot / host-a"}, {"file", ""}}

	w := post(inOrder, `C:\Users\me\loot.txt`, []byte("secrets"))
	var got OperationFileResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != http.StatusCreated || got.Name != "loot.txt" || got.Size != 7 || got.CreatedAt != "2026-11-25T10:00:00Z" || got.GroupID == "" {
		t.Fatalf("operator: %d %s", w.Code, w.Body.String())
	}
	f := files.files[uuid.MustParse(got.ID)]
	if f.OperationID != opID || f.UploadedBy != (models.ModuleActor{Type: "user", ID: operator.String(), Name: "alice"}) ||
		f.GroupID.String() != got.GroupID || files.groups[f.GroupID].Name != "Loot / host-a" {
		t.Fatalf("kept: %+v", f)
	}

	// Into the group the first made.
	intoGroup := [][2]string{{"operationId", opID.String()}, {"groupId", got.GroupID}, {"file", ""}}
	w = post(intoGroup, "more.txt", []byte("more"))
	var more OperationFileResponse
	_ = json.Unmarshal(w.Body.Bytes(), &more)
	if w.Code != http.StatusCreated || more.GroupID != got.GroupID || files.groups[f.GroupID].Files != 2 {
		t.Fatalf("into a group: %d %s", w.Code, w.Body.String())
	}
	elsewhere := &models.OperationFileGroup{GroupID: uuid.New(), OperationID: uuid.New(), Name: "elsewhere"}
	files.groups[elsewhere.GroupID] = elsewhere
	for _, tc := range []struct {
		why    string
		fields [][2]string
		code   int
		says   string
	}{
		{"a group gone", [][2]string{{"operationId", opID.String()}, {"groupId", uuid.NewString()}, {"file", ""}}, http.StatusNotFound, "the group is gone"},
		{"another operation's group", [][2]string{{"operationId", opID.String()}, {"groupId", elsewhere.GroupID.String()}, {"file", ""}}, http.StatusNotFound, "the group is gone"},
		{"a group before the operation", [][2]string{{"groupId", got.GroupID}, {"operationId", opID.String()}, {"file", ""}}, http.StatusBadRequest, "operationId comes before groupId"},
		{"a group id that is none", [][2]string{{"operationId", opID.String()}, {"groupId", "nope"}, {"file", ""}}, http.StatusBadRequest, "invalid groupId"},
		{"no group", [][2]string{{"operationId", opID.String()}, {"file", ""}}, http.StatusBadRequest, "groupId or groupName"},
		{"both", [][2]string{{"operationId", opID.String()}, {"groupId", got.GroupID}, {"groupName", "x"}, {"file", ""}}, http.StatusBadRequest, "groupId or groupName"},
		{"a group name it does not take", [][2]string{{"operationId", opID.String()}, {"groupName", "new\nline"}, {"file", ""}}, http.StatusBadRequest, "control characters"},
		{"a group after the file", [][2]string{{"operationId", opID.String()}, {"file", ""}, {"groupName", "late"}}, http.StatusBadRequest, "groupId or groupName"},
	} {
		files.read = 0
		if w := post(tc.fields, "a.txt", []byte("data")); w.Code != tc.code || !strings.Contains(w.Body.String(), tc.says) || files.read != 0 {
			t.Errorf("%s: %d %s, %d bytes read", tc.why, w.Code, w.Body.String(), files.read)
		}
	}

	who, files.read = viewer, 0
	if w := post(inOrder, "a.txt", []byte("data")); w.Code != http.StatusForbidden || files.read != 0 {
		t.Fatalf("viewer: %d, %d bytes read", w.Code, files.read)
	}
	who = uuid.New()
	if w := post(inOrder, "a.txt", []byte("data")); w.Code != http.StatusForbidden {
		t.Fatalf("not a member: %d", w.Code)
	}
	who = operator
	if w := post([][2]string{{"file", ""}, {"operationId", opID.String()}, {"groupName", "g"}}, "a.txt", []byte("data")); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "operationId comes before file") {
		t.Fatalf("file first: %d %s", w.Code, w.Body.String())
	}
	if w := post([][2]string{{"operationId", opID.String()}}, "", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("no file: %d", w.Code)
	}
	if w := post(inOrder, "big.bin", bytes.Repeat([]byte("x"), 101)); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("over the max: %d %s", w.Code, w.Body.String())
	}

	// A body that says it is far over the max is refused unread.
	files.read = 0
	body, ct := multipartBody(t, inOrder, "huge.bin", bytes.Repeat([]byte("x"), 100+multipartSlack+1))
	req := httptest.NewRequest(http.MethodPost, "/operation-files", body)
	req.Header.Set("Content-Type", ct)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge || files.read != 0 {
		t.Fatalf("a body over the max: %d, %d bytes read", w.Code, files.read)
	}
}

// A viewer downloads a file as it was uploaded, under the name it has now,
// revalidated by its SHA-256, in ranges, inline only for a type shown so; to
// anyone outside the operation it is not there.
func TestOperationFileDownload(t *testing.T) {
	viewer := uuid.New()
	opID := uuid.New()
	ops := operationsByID{opID: {OperationID: opID, Members: []models.OperationMember{{UserID: viewer, Role: models.OperationRoleViewer}}}}
	files := newKeptFiles(1 << 20)
	f, _ := files.Put(context.Background(), opID, operationfiles.Target{GroupName: "notes"}, models.ModuleActor{}, "notes.txt", strings.NewReader("hello, operation files"))
	who := viewer
	r := fileTestRouter(files, ops, &who)
	get := func(path string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	url := "/operation-files/" + f.FileID.String()

	w := get(url)
	if w.Code != http.StatusOK || w.Body.String() != "hello, operation files" || w.Header().Get("ETag") != `"abc123"` ||
		w.Header().Get("Cache-Control") != "private, no-cache" || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.HasPrefix(w.Header().Get("Content-Disposition"), `attachment; filename="notes.txt"`) {
		t.Fatalf("download: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	if w := get(url+"?preview=1", "Range", "bytes=7-15"); w.Code != http.StatusPartialContent || w.Body.String() != "operation" ||
		!strings.HasPrefix(w.Header().Get("Content-Disposition"), "inline") {
		t.Fatalf("a range, inline: %d %q %v", w.Code, w.Body.String(), w.Header())
	}

	// Renamed: a revalidation says the new name.
	f.Name = "renamed.txt"
	if w := get(url, "If-None-Match", `"abc123"`); w.Code != http.StatusNotModified ||
		!strings.Contains(w.Header().Get("Content-Disposition"), "renamed.txt") {
		t.Fatalf("revalidated: %d %v", w.Code, w.Header())
	}

	f.ContentType = "text/html; charset=utf-8"
	if w := get(url + "?preview=1"); !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") ||
		!strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("a type not shown inline: %v", w.Header())
	}

	who = uuid.New()
	if w := get(url); w.Code != http.StatusNotFound {
		t.Fatalf("not a member: %d", w.Code)
	}
	who = viewer
	if w := get("/operation-files/" + uuid.NewString()); w.Code != http.StatusNotFound {
		t.Fatalf("no such file: %d", w.Code)
	}
	if w := get("/operation-files/not-an-id"); w.Code != http.StatusNotFound {
		t.Fatalf("not an id: %d", w.Code)
	}
}

// A channel's granted fetch: the file by its link alone, as it was uploaded,
// in ranges; a link core did not sign (or that expired) is refused, and a
// file deleted since is not there.
func TestOperationFileDistributionFile(t *testing.T) {
	files := newKeptFiles(1 << 20)
	f, _ := files.Put(context.Background(), uuid.New(), operationfiles.Target{GroupName: "tools"}, models.ModuleActor{}, "setup.exe", strings.NewReader("the file's bytes"))
	nobody := uuid.Nil
	r := fileTestRouter(files, operationsByID{}, &nobody)
	get := func(path string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	url := "/channel/distribution/" + uuid.NewString() + "/" + f.FileID.String()

	w := get(url + "?expires=1&sig=good")
	if w.Code != http.StatusOK || w.Body.String() != "the file's bytes" || w.Header().Get("ETag") != `"abc123"` ||
		w.Header().Get("Cache-Control") != "private, no-store" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), `attachment; filename="setup.exe"`) {
		t.Fatalf("the file: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	if w := get(url+"?expires=1&sig=good", "Range", "bytes=4-7"); w.Code != http.StatusPartialContent || w.Body.String() != "file" {
		t.Fatalf("a range: %d %q", w.Code, w.Body.String())
	}
	if w := get(url + "?expires=1&sig=other"); w.Code != http.StatusForbidden {
		t.Fatalf("a link not core's: %d", w.Code)
	}
	if w := get("/channel/distribution/" + uuid.NewString() + "/" + uuid.NewString() + "?sig=good"); w.Code != http.StatusNotFound {
		t.Fatalf("a file deleted since: %d", w.Code)
	}
	if w := get("/channel/distribution/x/" + f.FileID.String() + "?sig=good"); w.Code != http.StatusNotFound {
		t.Fatalf("not an id: %d", w.Code)
	}
}
