package controller

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

const testFBMachine = "win-machine-guid:1234-5678"

type stubFBSessions struct {
	byID map[uuid.UUID]*models.MinionSession
}

func (s *stubFBSessions) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	sess, ok := s.byID[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return sess, nil
}

type stubFBOps struct {
	byID map[uuid.UUID]models.Operation
}

func (s *stubFBOps) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	op, ok := s.byID[id]
	if !ok {
		return models.Operation{}, repository.ErrNotFound
	}
	return op, nil
}

type stubFBEntries struct {
	repository.IFsEntryRepository
	entries []models.FsEntry
}

func (s *stubFBEntries) Downloaded(_ context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error) {
	var out []models.FsEntry
	for _, e := range s.entries {
		if e.OperationID == op && e.Machine == machine {
			out = append(out, e)
		}
	}
	return out, nil
}

func (s *stubFBEntries) DownloadedInOperation(_ context.Context, op uuid.UUID) ([]models.FsEntry, error) {
	var out []models.FsEntry
	for _, e := range s.entries {
		if e.OperationID == op {
			out = append(out, e)
		}
	}
	return out, nil
}

type stubFBFiles struct {
	files map[uuid.UUID]models.MinionFile
	blobs map[uuid.UUID][]byte
	opens int
}

type seekReadCloser struct {
	*bytes.Reader
}

func (seekReadCloser) Close() error { return nil }

func (s *stubFBFiles) Open(_ context.Context, fileID uuid.UUID) (io.ReadCloser, *models.MinionFile, error) {
	s.opens++
	f, ok := s.files[fileID]
	if !ok {
		return nil, nil, repository.ErrNotFound
	}
	return seekReadCloser{bytes.NewReader(s.blobs[fileID])}, &f, nil
}

func (s *stubFBFiles) File(_ context.Context, _ uuid.UUID) (*models.MinionFile, error) {
	return nil, nil
}

func (s *stubFBFiles) FilesByIDs(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]models.MinionFile, error) {
	out := make(map[uuid.UUID]models.MinionFile, len(ids))
	for _, id := range ids {
		if f, ok := s.files[id]; ok {
			out[id] = f
		}
	}
	return out, nil
}

func newTestFBFixture(t *testing.T) (
	*gin.Engine,
	uuid.UUID, // opID
	uuid.UUID, // sessionID
	uuid.UUID, // viewerUserID
	uuid.UUID, // outsiderUserID
	*stubFBFiles,
	*stubFBOps,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	opID := uuid.New()
	sessionID := uuid.New()
	viewerID := uuid.New()
	outsiderID := uuid.New()
	machine := testFBMachine

	f1ID := uuid.New()
	f2ID := uuid.New()
	b1 := []byte("keepass-database-bytes")
	b2 := []byte("ssh-config-bytes")
	h1 := sha256.Sum256(b1)
	h2 := sha256.Sum256(b2)
	mod := time.Date(2026, 12, 19, 15, 4, 5, 0, time.UTC)
	modUnix := mod.Unix()
	goneAt := mod.Add(time.Hour)

	files := &stubFBFiles{
		files: map[uuid.UUID]models.MinionFile{
			f1ID: {
				FileID:      f1ID,
				OperationID: opID,
				Total:       int64(len(b1)),
				SHA256:      h1[:],
				ContentType: "application/octet-stream",
				State:       models.MinionFileComplete,
			},
			f2ID: {
				FileID:      f2ID,
				OperationID: opID,
				Total:       int64(len(b2)),
				SHA256:      h2[:],
				ContentType: "text/plain; charset=utf-8",
				State:       models.MinionFileComplete,
			},
		},
		blobs: map[uuid.UUID][]byte{
			f1ID: b1,
			f2ID: b2,
		},
	}

	entries := &stubFBEntries{
		entries: []models.FsEntry{
			{
				OperationID: opID,
				Machine:     machine,
				Path:        `C:\Users\Alice\vault.kdbx`,
				Sep:         `\`,
				Type:        "file",
				Modified:    &modUnix,
				GoneAt:      &goneAt, // deleted on target after download: still exported!
				Downloaded:  []models.FsTransfer{{TaskID: uuid.New(), FileID: &f1ID, Size: int64(len(b1)), SHA256: h1[:], At: mod}},
			},
			{
				OperationID: opID,
				Machine:     machine,
				Path:        `C:\ProgramData\ssh\sshd_config`,
				Sep:         `\`,
				Type:        "file",
				Modified:    &modUnix,
				Downloaded:  []models.FsTransfer{{TaskID: uuid.New(), FileID: &f2ID, Size: int64(len(b2)), SHA256: h2[:], At: mod}},
			},
		},
	}

	sessions := &stubFBSessions{
		byID: map[uuid.UUID]*models.MinionSession{
			sessionID: {
				SessionID:   sessionID,
				OperationID: opID,
				Number:      7,
				Hello:       models.MinionHello{Host: "DC01", MachineID: machine},
			},
		},
	}
	ops := &stubFBOps{
		byID: map[uuid.UUID]models.Operation{
			opID: {
				OperationID: opID,
				Members: []models.OperationMember{
					{UserID: viewerID, Role: models.OperationRoleViewer},
				},
			},
		},
	}
	fb := filebrowser.NewService(entries, nil, nil, nil, files, nil, zap.NewNop())
	ctrl := NewFileBrowserController(sessions, fb, files, ops, zap.NewNop())

	r := gin.New()
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User"); uid != "" {
			c.Set("userID", uid)
		}
		c.Next()
	})
	r.GET("/api/v1/sessions/:id/file-browser/export.zip", ctrl.ExportZip)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.zip", ctrl.ExportZip)
	for _, m := range []string{"OPTIONS", "PROPFIND", "GET", "HEAD", "PUT", "DELETE", "MKCOL"} {
		r.Handle(m, "/api/v1/sessions/:id/dav", ctrl.SessionDAV)
		r.Handle(m, "/api/v1/sessions/:id/dav/*path", ctrl.SessionDAV)
		r.Handle(m, "/api/v1/operations/:id/machines/:machine/dav", ctrl.MachineDAV)
		r.Handle(m, "/api/v1/operations/:id/machines/:machine/dav/*path", ctrl.MachineDAV)
		r.Handle(m, "/api/v1/operations/:id/dav", ctrl.OperationDAV)
		r.Handle(m, "/api/v1/operations/:id/dav/*path", ctrl.OperationDAV)
	}
	return r, opID, sessionID, viewerID, outsiderID, files, ops
}

func TestFileBrowserExportZip(t *testing.T) {
	r, _, sessionID, viewerID, outsiderID, _, _ := newTestFBFixture(t)

	// Outsider gets 404.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.zip", nil)
	req.Header.Set("X-Test-User", outsiderID.String())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("outsider status = %d, want 404", w.Code)
	}

	// Whole machine export contains both files (including gone_at entry).
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.zip", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("whole zip status = %d: %s", w.Code, w.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		got[f.Name] = string(data)
	}
	if len(got) != 2 || got["C/Users/Alice/vault.kdbx"] != "keepass-database-bytes" || got["C/ProgramData/ssh/sshd_config"] != "ssh-config-bytes" {
		t.Fatalf("unexpected zip entries: %#v", got)
	}

	// Subtree export ?path=C:\Users narrows to relative paths under C:\Users.
	req = httptest.NewRequest(http.MethodGet, `/api/v1/sessions/`+sessionID.String()+`/file-browser/export.zip?path=C:%5CUsers`, nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("subtree zip status = %d", w.Code)
	}
	zr, err = zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatalf("subtree zip.NewReader: %v", err)
	}
	if len(zr.File) != 1 || zr.File[0].Name != "Alice/vault.kdbx" {
		t.Fatalf("expected 1 subtree entry Alice/vault.kdbx, got %+v", zr.File)
	}
}

func TestFileBrowserMachineWebDAV(t *testing.T) {
	r, opID, sessionID, viewerID, outsiderID, _, ops := newTestFBFixture(t)
	requestRoot := "/api/v1/operations/" + opID.String() + "/machines/win-machine-guid%3A1234-5678/dav/"
	canonicalRoot := "/api/v1/operations/" + opID.String() + "/machines/" + testFBMachine + "/dav/"

	req := httptest.NewRequest("PROPFIND", requestRoot, nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Depth", "infinity")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMultiStatus {
		t.Fatalf("machine PROPFIND status = %d: %s", w.Code, w.Body.String())
	}
	wantFileHref := canonicalRoot + "C/Users/Alice/vault.kdbx"
	if !strings.Contains(w.Body.String(), wantFileHref) {
		t.Fatalf("machine PROPFIND body missing %q: %s", wantFileHref, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, requestRoot+"C/Users/Alice/vault.kdbx", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "keepass-database-bytes" {
		t.Fatalf("machine GET got (%d, %q)", w.Code, w.Body.String())
	}

	// The old session URL remains an alias for the same collected file.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/dav/C/Users/Alice/vault.kdbx", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Body.String() != "keepass-database-bytes" {
		t.Fatalf("legacy session GET got (%d, %q)", w.Code, w.Body.String())
	}

	for _, uid := range []uuid.UUID{viewerID, outsiderID} {
		req = httptest.NewRequest(http.MethodPut, requestRoot+"C/new", nil)
		req.Header.Set("X-Test-User", uid.String())
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		want := http.StatusMethodNotAllowed
		if uid == outsiderID {
			want = http.StatusNotFound
		}
		if w.Code != want {
			t.Errorf("machine PUT by %s got %d, want %d", uid, w.Code, want)
		}
	}

	// The same minion-provided machine id in another operation is a distinct
	// snapshot, even for a user who can view both operations.
	otherOpID := uuid.New()
	ops.byID[otherOpID] = models.Operation{
		OperationID: otherOpID,
		Members:     []models.OperationMember{{UserID: viewerID, Role: models.OperationRoleViewer}},
	}
	req = httptest.NewRequest("PROPFIND", "/api/v1/operations/"+otherOpID.String()+"/machines/"+testFBMachine+"/dav/", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Depth", "infinity")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMultiStatus || strings.Contains(w.Body.String(), "vault.kdbx") {
		t.Fatalf("other operation PROPFIND leaked the first operation's files (%d): %s", w.Code, w.Body.String())
	}
}

func TestFileBrowserWebDAVReadOnlyAndDelta(t *testing.T) {
	r, opID, sessionID, viewerID, outsiderID, files, _ := newTestFBFixture(t)

	// 1. OPTIONS reports WebDAV class 1 and read-only methods (with or without trailing slash).
	for _, suffix := range []string{"/dav", "/dav/"} {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/sessions/"+sessionID.String()+suffix, nil)
		req.Header.Set("X-Test-User", viewerID.String())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Header().Get("DAV") != "1" || !strings.Contains(w.Header().Get("Allow"), "PROPFIND") {
			t.Fatalf("OPTIONS %s got (%d, DAV=%q, Allow=%q)", suffix, w.Code, w.Header().Get("DAV"), w.Header().Get("Allow"))
		}
	}

	// 2. Write verbs return 405 for members, 404 for non-members.
	for _, verb := range []string{http.MethodPut, http.MethodDelete, "MKCOL"} {
		req := httptest.NewRequest(verb, "/api/v1/sessions/"+sessionID.String()+"/dav/C/new", nil)
		req.Header.Set("X-Test-User", viewerID.String())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s by member got %d, want 405", verb, w.Code)
		}

		req2 := httptest.NewRequest(verb, "/api/v1/sessions/"+sessionID.String()+"/dav/C/new", nil)
		req2.Header.Set("X-Test-User", outsiderID.String())
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusNotFound {
			t.Errorf("%s by outsider got %d, want 404", verb, w2.Code)
		}
	}

	// 3. Operation-wide PROPFIND Depth: infinity lists machine dir and files.
	req := httptest.NewRequest("PROPFIND", "/api/v1/operations/"+opID.String()+"/dav/", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Depth", "infinity")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMultiStatus {
		t.Fatalf("PROPFIND status = %d: %s", w.Code, w.Body.String())
	}
	var ms struct {
		Responses []struct {
			Href string `xml:"href"`
		} `xml:"response"`
	}
	if err := xml.Unmarshal(w.Body.Bytes(), &ms); err != nil {
		t.Fatalf("unmarshal multistatus XML: %v", err)
	}
	var hrefs []string
	for _, resp := range ms.Responses {
		hrefs = append(hrefs, resp.Href)
	}
	wantFileHref := "/api/v1/operations/" + opID.String() + "/dav/win-machine-guid_1234-5678/C/Users/Alice/vault.kdbx"
	found := false
	for _, h := range hrefs {
		if h == wantFileHref {
			found = true
		}
	}
	if !found {
		t.Fatalf("PROPFIND hrefs %v missing %q", hrefs, wantFileHref)
	}

	// 4. HEAD returns ETag and Content-Length without opening S3.
	beforeOpens := files.opens
	req = httptest.NewRequest(http.MethodHead, "/api/v1/sessions/"+sessionID.String()+"/dav/C/Users/Alice/vault.kdbx", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Header().Get("Content-Length") != "22" || w.Header().Get("ETag") == "" {
		t.Fatalf("HEAD got (%d, len=%q, etag=%q)", w.Code, w.Header().Get("Content-Length"), w.Header().Get("ETag"))
	}
	if files.opens != beforeOpens {
		t.Errorf("HEAD opened blob store (%d -> %d)", beforeOpens, files.opens)
	}
	etag := w.Header().Get("ETag")

	// 5. GET with matching If-None-Match returns 304 Not Modified without opening S3.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/dav/C/Users/Alice/vault.kdbx", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("If-None-Match", etag)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotModified || files.opens != beforeOpens {
		t.Fatalf("conditional GET got %d (opens=%d), want 304", w.Code, files.opens)
	}

	// 6. GET with Range returns 206 Partial Content and strict sandbox CSP.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/dav/C/Users/Alice/vault.kdbx", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Range", "bytes=0-6")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusPartialContent || w.Body.String() != "keepass" {
		t.Fatalf("range GET got (%d, %q), want (206, keepass)", w.Code, w.Body.String())
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
		t.Errorf("expected sandbox CSP on WebDAV file response, got %q", csp)
	}

	// 7. Browser GET (Accept: text/html) renders clickable HTML directory index.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/dav/C/Users/Alice/", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(w.Body.String(), `vault.kdbx</a>`) {
		t.Fatalf("HTML dir index got (%d, %q): %s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}
