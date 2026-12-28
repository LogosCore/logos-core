package controller

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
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

func (s *stubFBEntries) DownloadedForMachineTree(_ context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error) {
	var out []models.FsEntry
	for _, e := range s.entries {
		base, _ := filebrowser.BaseMachine(e.Machine)
		if e.OperationID == op && base == machine {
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

func (s *stubFBEntries) WalkFiles(_ context.Context, op uuid.UUID, machine, pathPrefix string, includeDeleted bool, fn func(models.FsEntry) error) error {
	var matched []models.FsEntry
	for _, e := range s.entries {
		if e.OperationID != op || e.Machine != machine || e.Type != "file" {
			continue
		}
		if !includeDeleted && e.GoneAt != nil {
			continue
		}
		pk := e.PathKey
		if pk == "" {
			if e.Sep == `\` {
				pk = strings.ToLower(e.Path)
			} else {
				pk = e.Path
			}
		}
		if pathPrefix != "" && !strings.HasPrefix(pk, pathPrefix) {
			continue
		}
		e.PathKey = pk
		matched = append(matched, e)
	}
	slices.SortFunc(matched, func(a, b models.FsEntry) int {
		return strings.Compare(a.PathKey, b.PathKey)
	})
	for _, e := range matched {
		if err := fn(e); err != nil {
			return err
		}
	}
	return nil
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

func (s *stubFBFiles) Files(_ context.Context, op uuid.UUID, kind string, _ *repository.MinionFileCursor, _ int64) ([]models.MinionFile, error) {
	var out []models.MinionFile
	for _, f := range s.files {
		if f.OperationID == op && f.Kind == kind {
			out = append(out, f)
		}
	}
	return out, nil
}

func (s *stubFBFiles) MachineFiles(_ context.Context, op uuid.UUID, machine, kind string, sessionID *uuid.UUID, _ *repository.MinionFileCursor, _ int64) ([]models.MinionFile, error) {
	var out []models.MinionFile
	for _, f := range s.files {
		if f.OperationID == op && f.Machine == machine && f.Kind == kind && (sessionID == nil || f.SessionID == *sessionID) {
			out = append(out, f)
		}
	}
	return out, nil
}

type stubFBRecordings struct {
	recs       []models.Recording
	blobs      map[uuid.UUID][]byte
	opens      int
	videoOpens int
}

func (s *stubFBRecordings) ListInOperation(_ context.Context, q repository.RecordingQuery, _ int64) ([]models.Recording, error) {
	var out []models.Recording
	for _, rec := range s.recs {
		if rec.OperationID == q.OperationID && (q.Machine == nil || rec.Machine == *q.Machine) {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (s *stubFBRecordings) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	s.opens++
	for _, rec := range s.recs {
		if rec.RecordingID == id {
			return seekReadCloser{bytes.NewReader(s.blobs[id])}, &rec, nil
		}
	}
	return nil, nil, repository.ErrNotFound
}

func (s *stubFBRecordings) Video(_ context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error) {
	s.videoOpens++
	for _, rec := range s.recs {
		if rec.RecordingID == id {
			return seekReadCloser{bytes.NewReader(s.blobs[id])}, &rec, nil
		}
	}
	return nil, nil, repository.ErrNotFound
}

func newTestFBFixture(t *testing.T) (
	*gin.Engine,
	uuid.UUID, // opID
	uuid.UUID, // sessionID
	uuid.UUID, // viewerUserID
	uuid.UUID, // outsiderUserID
	*stubFBFiles,
	*stubFBOps,
	*stubFBRecordings,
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
	screenshotID, incompleteID := uuid.New(), uuid.New()
	screenshotBody := []byte("screenshot-png-bytes")
	screenshotSum := sha256.Sum256(screenshotBody)
	files.files[screenshotID] = models.MinionFile{
		FileID: screenshotID, OperationID: opID, Machine: machine, SessionID: sessionID, TaskID: uuid.New(),
		Kind: models.MinionFileKindScreenshot, Name: "screen.png", Total: int64(len(screenshotBody)), SHA256: screenshotSum[:],
		ContentType: "image/png", State: models.MinionFileComplete, DoneAt: &mod,
	}
	files.blobs[screenshotID] = screenshotBody
	files.files[incompleteID] = models.MinionFile{
		FileID: incompleteID, OperationID: opID, Machine: machine, Kind: models.MinionFileKindScreenshot,
		Name: "incomplete.png", State: models.MinionFileReceiving,
	}
	rawRecordingID, videoRecordingID := uuid.New(), uuid.New()
	rawBody, videoBody := []byte("terminal-recording"), []byte("converted-mp4")
	ended := mod.Add(time.Hour)
	recordings := &stubFBRecordings{
		recs: []models.Recording{
			{RecordingID: rawRecordingID, OperationID: opID, Machine: machine, SessionID: sessionID, TaskID: uuid.New(), Number: 2,
				Front: "terminal", Format: models.RecordingFormatAsciicast, State: models.RecordingStateSaved, Size: int64(len(rawBody)), StartedAt: mod, EndedAt: &ended},
			{RecordingID: videoRecordingID, OperationID: opID, Machine: machine, SessionID: sessionID, TaskID: uuid.New(), Number: 1,
				Front: "rdp", State: models.RecordingStateSaved, Size: 10, Video: models.RecordingVideoConverted, VideoSize: int64(len(videoBody)), StartedAt: mod, EndedAt: &ended},
			{RecordingID: uuid.New(), OperationID: opID, Machine: machine, TaskID: uuid.New(), Front: "terminal", State: models.RecordingStateRecording, Size: 20},
			{RecordingID: uuid.New(), OperationID: opID, Machine: machine, TaskID: uuid.New(), Front: "terminal", State: models.RecordingStateSaved, Size: 20, CleanedAt: &ended},
			{RecordingID: uuid.New(), OperationID: opID, Machine: machine, TaskID: uuid.New(), Front: "terminal", State: models.RecordingStateFailed, Size: 20},
		},
		blobs: map[uuid.UUID][]byte{rawRecordingID: rawBody, videoRecordingID: videoBody},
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
	fb := filebrowser.NewService(entries, nil, nil, nil, files, nil, zap.NewNop()).WithMedia(recordings, files)
	ctrl := NewFileBrowserController(sessions, fb, files, recordings, ops, zap.NewNop())

	r := gin.New()
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User"); uid != "" {
			c.Set("userID", uid)
		}
		c.Next()
	})
	r.GET("/api/v1/sessions/:id/file-browser/export.zip", ctrl.ExportZip)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.zip", ctrl.ExportZip)
	r.GET("/api/v1/sessions/:id/file-browser/export.csv", ctrl.ExportList)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.csv", ctrl.ExportList)
	r.GET("/api/v1/sessions/:id/file-browser/export.tsv", ctrl.ExportList)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.tsv", ctrl.ExportList)
	for _, m := range []string{"OPTIONS", "PROPFIND", "GET", "HEAD", "PUT", "DELETE", "MKCOL"} {
		r.Handle(m, "/api/v1/sessions/:id/dav", ctrl.SessionDAV)
		r.Handle(m, "/api/v1/sessions/:id/dav/*path", ctrl.SessionDAV)
		r.Handle(m, "/api/v1/operations/:id/machines/:machine/dav", ctrl.MachineDAV)
		r.Handle(m, "/api/v1/operations/:id/machines/:machine/dav/*path", ctrl.MachineDAV)
		r.Handle(m, "/api/v1/operations/:id/dav", ctrl.OperationDAV)
		r.Handle(m, "/api/v1/operations/:id/dav/*path", ctrl.OperationDAV)
	}
	return r, opID, sessionID, viewerID, outsiderID, files, ops, recordings
}

func TestFileBrowserExportZip(t *testing.T) {
	r, _, sessionID, viewerID, outsiderID, _, _, _ := newTestFBFixture(t)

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
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "win-machine-guid_1234-5678-collected.zip") {
		t.Fatalf("expected machine-id zip filename in Content-Disposition, got %q", cd)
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
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "win-machine-guid_1234-5678-Users.zip") {
		t.Fatalf("expected machine-id subtree zip filename in Content-Disposition, got %q", cd)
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
	r, opID, sessionID, viewerID, outsiderID, _, ops, _ := newTestFBFixture(t)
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
	// <D:href> preserves the client's %3A encoding so strict WebDAV clients
	// (cadaver/libneon) match the returned collection href against their request URI.
	wantEncodedHref := requestRoot + "C/Users/Alice/vault.kdbx"
	if !strings.Contains(w.Body.String(), wantEncodedHref) {
		t.Fatalf("machine PROPFIND body missing %q: %s", wantEncodedHref, w.Body.String())
	}

	// Unescaped ':' requests also echo unescaped ':' in <D:href> (e.g. KIO/Dolphin).
	reqColon := httptest.NewRequest("PROPFIND", canonicalRoot, nil)
	reqColon.Header.Set("X-Test-User", viewerID.String())
	reqColon.Header.Set("Depth", "infinity")
	wColon := httptest.NewRecorder()
	r.ServeHTTP(wColon, reqColon)
	if wColon.Code != http.StatusMultiStatus || !strings.Contains(wColon.Body.String(), canonicalRoot+"C/Users/Alice/vault.kdbx") {
		t.Fatalf("unescaped machine PROPFIND status=%d body=%s", wColon.Code, wColon.Body.String())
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

func TestFileBrowserMediaWebDAV(t *testing.T) {
	r, opID, _, viewerID, _, files, _, recs := newTestFBFixture(t)
	root := "/api/v1/operations/" + opID.String() + "/machines/" + testFBMachine + "/dav/"
	var shot models.MinionFile
	for _, f := range files.files {
		if f.Kind == models.MinionFileKindScreenshot && f.State == models.MinionFileComplete {
			shot = f
		}
	}
	raw, video := recs.recs[0], recs.recs[1]
	shotPath := "logos-screenshots/" + shot.FileID.String() + "-screen.png"
	rawPath := fmt.Sprintf("logos-recordings/terminal-%s-%d-%s.cast", raw.TaskID.String()[:8], raw.Number, raw.RecordingID)
	videoPath := fmt.Sprintf("logos-recordings/desktop-rdp-%s-%d-%s.mp4", video.TaskID.String()[:8], video.Number, video.RecordingID)

	req := httptest.NewRequest("PROPFIND", root, nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Depth", "infinity")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMultiStatus {
		t.Fatalf("media PROPFIND status = %d: %s", w.Code, w.Body.String())
	}
	for _, path := range []string{shotPath, rawPath, videoPath} {
		if !strings.Contains(w.Body.String(), root+path) {
			t.Errorf("media PROPFIND missing %q: %s", root+path, w.Body.String())
		}
	}
	if strings.Contains(w.Body.String(), "incomplete.png") {
		t.Error("incomplete screenshot appeared in DAV")
	}

	get := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, root+path, nil)
		req.Header.Set("X-Test-User", viewerID.String())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	w = get(http.MethodGet, shotPath)
	if w.Code != http.StatusOK || w.Body.String() != "screenshot-png-bytes" || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("ETag") == "" {
		t.Fatalf("screenshot GET = (%d, %q, %q, ETag %q)", w.Code, w.Body.String(), w.Header().Get("Content-Type"), w.Header().Get("ETag"))
	}
	w = get(http.MethodGet, rawPath)
	if w.Code != http.StatusOK || w.Body.String() != "terminal-recording" || w.Header().Get("Content-Type") != "application/x-asciicast" || w.Header().Get("ETag") == "" {
		t.Fatalf("raw recording GET = (%d, %q, %q, ETag %q)", w.Code, w.Body.String(), w.Header().Get("Content-Type"), w.Header().Get("ETag"))
	}
	w = get(http.MethodHead, videoPath)
	if w.Code != http.StatusOK || w.Header().Get("Content-Length") != "13" || recs.videoOpens != 0 {
		t.Fatalf("converted video HEAD = (%d, len %q, opens %d)", w.Code, w.Header().Get("Content-Length"), recs.videoOpens)
	}
	w = get(http.MethodGet, videoPath)
	if w.Code != http.StatusOK || w.Body.String() != "converted-mp4" || w.Header().Get("Content-Type") != "video/mp4" || recs.videoOpens != 1 {
		t.Fatalf("converted video GET = (%d, %q, %q, opens %d)", w.Code, w.Body.String(), w.Header().Get("Content-Type"), recs.videoOpens)
	}

	req = httptest.NewRequest("PROPFIND", "/api/v1/operations/"+opID.String()+"/dav/", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	req.Header.Set("Depth", "infinity")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusMultiStatus || !strings.Contains(w.Body.String(), "win-machine-guid_1234-5678/logos-screenshots/") || !strings.Contains(w.Body.String(), "win-machine-guid_1234-5678/logos-recordings/") {
		t.Fatalf("operation DAV missing media folders (%d): %s", w.Code, w.Body.String())
	}
}

func TestFileBrowserWebDAVReadOnlyAndDelta(t *testing.T) {
	r, opID, sessionID, viewerID, outsiderID, files, _, _ := newTestFBFixture(t)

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

func TestFileBrowserExportList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	opID := uuid.New()
	sessionID := uuid.New()
	viewerID := uuid.New()
	outsiderID := uuid.New()

	sz1 := int64(1536)            // 1.5 KB
	sz2 := int64(2 * 1024 * 1024) // 2.0 MB
	sz3 := int64(512)             // 512 B
	mod1 := time.Date(2026, 4, 10, 12, 30, 0, 0, time.UTC).Unix()
	mod2 := time.Date(2026, 4, 11, 8, 0, 0, 0, time.UTC).Unix()
	goneAt := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	entries := &stubFBEntries{entries: []models.FsEntry{
		{OperationID: opID, Machine: testFBMachine, Path: `C:\Users`, Sep: `\`, Type: "dir"},
		{OperationID: opID, Machine: testFBMachine, Path: `C:\Users\Alice\notes.txt`, Sep: `\`, Type: "file", Size: &sz1, Modified: &mod1},
		{OperationID: opID, Machine: testFBMachine, Path: `C:\Users\Alice\deleted.txt`, Sep: `\`, Type: "file", Size: &sz3, GoneAt: &goneAt},
		{OperationID: opID, Machine: testFBMachine, Path: `D:\Archive\backup.tar`, Sep: `\`, Type: "file", Size: &sz2, Modified: &mod2},
		{OperationID: opID, Machine: filebrowser.SMBSnapshotKey(testFBMachine, "10.10.10.2"), Path: `\\10.10.10.2\Finance\q1.xlsx`, Sep: `\`, Type: "file", Size: &sz1, Modified: &mod1},
	}}
	sess := &models.MinionSession{
		SessionID:   sessionID,
		OperationID: opID,
		Hello:       models.MinionHello{MachineID: testFBMachine},
	}
	fb := filebrowser.NewService(entries, nil, nil, nil, nil, nil, zap.NewNop())
	ctrl := NewFileBrowserController(
		&stubFBSessions{byID: map[uuid.UUID]*models.MinionSession{sessionID: sess}},
		fb, nil, nil,
		&stubFBOps{byID: map[uuid.UUID]models.Operation{
			opID: {OperationID: opID, Members: []models.OperationMember{{UserID: viewerID, Role: models.OperationRoleViewer}}},
		}},
		zap.NewNop(),
	)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User"); uid != "" {
			c.Set("userID", uid)
		}
		c.Next()
	})
	r.GET("/api/v1/sessions/:id/file-browser/export.csv", ctrl.ExportList)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.csv", ctrl.ExportList)
	r.GET("/api/v1/sessions/:id/file-browser/export.tsv", ctrl.ExportList)
	r.HEAD("/api/v1/sessions/:id/file-browser/export.tsv", ctrl.ExportList)

	// 1. Outsider gets 404.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv", nil)
	req.Header.Set("X-Test-User", outsiderID.String())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("outsider GET got %d, want 404", w.Code)
	}

	// 2. Relative path gets 400.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv?path=Users/Alice", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("relative path got %d, want 400", w.Code)
	}

	// 3. Machine-wide CSV excludes directories and deleted files by default.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv", nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("machine CSV got %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Errorf("unexpected Content-Type %q", ct)
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d CSV rows, want 3 (header + 2 files): %v", len(rows), rows)
	}
	if rows[0][0] != "path" || rows[0][1] != "size" || rows[0][2] != "last_modified" {
		t.Errorf("unexpected header: %v", rows[0])
	}
	if rows[1][0] != `C:\Users\Alice\notes.txt` || rows[1][1] != "1.5 KB" || rows[1][2] != "2026-04-10T12:30:00Z" {
		t.Errorf("unexpected row 1: %v", rows[1])
	}
	if rows[2][0] != `D:\Archive\backup.tar` || rows[2][1] != "2.0 MB" || rows[2][2] != "2026-04-11T08:00:00Z" {
		t.Errorf("unexpected row 2: %v", rows[2])
	}

	// 4. Subtree TSV with include_deleted=true includes deleted file.
	q := url.Values{"path": {`C:\Users\Alice`}, "include_deleted": {"true"}}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.tsv?"+q.Encode(), nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "text/tab-separated-values") {
		t.Fatalf("subtree TSV got (%d, %q): %s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	tsvR := csv.NewReader(w.Body)
	tsvR.Comma = '\t'
	rows, err = tsvR.ReadAll()
	if err != nil {
		t.Fatalf("parse TSV: %v", err)
	}
	if len(rows) != 3 || rows[1][0] != `C:\Users\Alice\deleted.txt` || rows[1][1] != "512 B" || rows[1][2] != "" {
		t.Fatalf("unexpected TSV rows: %v", rows)
	}

	// 5. SMB share root resolves to machine-scoped SMB snapshot.
	q = url.Values{"path": {`\\10.10.10.2`}}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv?"+q.Encode(), nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("SMB CSV got %d: %s", w.Code, w.Body.String())
	}
	rows, err = csv.NewReader(w.Body).ReadAll()
	if err != nil || len(rows) != 2 || rows[1][0] != `\\10.10.10.2\Finance\q1.xlsx` {
		t.Fatalf("unexpected SMB CSV rows: %v (err=%v)", rows, err)
	}

	// 6. HEAD returns 200 when files exist, 404 when subtree has no files.
	req = httptest.NewRequest(http.MethodHead, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv?path="+url.QueryEscape(`C:\Users`), nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("HEAD existing got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodHead, "/api/v1/sessions/"+sessionID.String()+"/file-browser/export.csv?path="+url.QueryEscape(`C:\Empty`), nil)
	req.Header.Set("X-Test-User", viewerID.String())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("HEAD empty got %d, want 404", w.Code)
	}
}
