package controller

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

const davAllowHeader = "OPTIONS, PROPFIND, GET, HEAD"

// FileBrowserSessionFinder loads a session by id for export and legacy WebDAV routes.
type FileBrowserSessionFinder interface {
	FindBySessionID(ctx context.Context, sessionID uuid.UUID) (*models.MinionSession, error)
}

// FileBrowserCollectedSource builds the collected file lists and virtual trees
// of machines and operations (satisfied by *filebrowser.Service).
type FileBrowserCollectedSource interface {
	CollectedForMachine(ctx context.Context, op uuid.UUID, machine, folderPath string) ([]filebrowser.CollectedFile, error)
	CollectedTreeForMachine(ctx context.Context, op uuid.UUID, machine string) (*filebrowser.CollectedNode, error)
	CollectedTreeForOperation(ctx context.Context, op uuid.UUID) (*filebrowser.CollectedNode, error)
	WalkSnapshotFiles(ctx context.Context, op uuid.UUID, machine, folderPath string, includeDeleted bool, fn func(models.FsEntry) error) error
}

// FileBrowserFileOpener opens a kept MinionFile's stream by id (satisfied by
// *minionfiles.Service).
type FileBrowserFileOpener interface {
	Open(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, *models.MinionFile, error)
}

// FileBrowserRecordingOpener opens a raw or converted recording
// (satisfied by *recordings.Service).
type FileBrowserRecordingOpener interface {
	Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error)
	Video(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error)
}

// FileBrowserController serves .zip exports of host downloads and read-only
// WebDAV trees of those downloads and the machine's screenshots and recordings
// (docs: contracts/file-browser.md, Exporting and syncing downloaded files).
type FileBrowserController struct {
	sessions   FileBrowserSessionFinder
	fb         FileBrowserCollectedSource
	files      FileBrowserFileOpener
	recordings FileBrowserRecordingOpener
	opRepo     gqlctx.OperationFinder
	logger     *zap.Logger
}

func NewFileBrowserController(
	sessions FileBrowserSessionFinder,
	fb FileBrowserCollectedSource,
	files FileBrowserFileOpener,
	recordings FileBrowserRecordingOpener,
	opRepo gqlctx.OperationFinder,
	logger *zap.Logger,
) *FileBrowserController {
	return &FileBrowserController{
		sessions:   sessions,
		fb:         fb,
		files:      files,
		recordings: recordings,
		opRepo:     opRepo,
		logger:     logger,
	}
}

// ExportZip handles GET /api/v1/sessions/:id/file-browser/export.zip.
func (fc *FileBrowserController) ExportZip(c *gin.Context) {
	session, ok := fc.viewableSession(c)
	if !ok {
		return
	}
	folderPath := strings.TrimSpace(c.Query("path"))
	if folderPath != "" && !filebrowser.IsAbsolutePath(folderPath) {
		c.JSON(http.StatusBadRequest, responses.NewErrorResponse("path must be an absolute host path"))
		return
	}
	ctx := c.Request.Context()
	machine := filebrowser.SnapshotKey(*session, folderPath)
	collected, err := fc.fb.CollectedForMachine(ctx, session.OperationID, machine, folderPath)
	if err != nil {
		fc.logger.Error("Failed to query collected files for zip export",
			zap.String("session_id", session.SessionID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	collected = dedupeZipRelPaths(collected)
	if len(collected) == 0 {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("no downloaded files under this path"))
		return
	}

	if c.Request.Method == http.MethodHead {
		archiveName := exportZipFilename(session, folderPath)
		c.Header("Content-Type", "application/zip")
		c.Header("Content-Disposition", contentDispositionFor(archiveName, "application/zip", false))
		c.Header("Cache-Control", "private, no-store")
		c.Status(http.StatusOK)
		return
	}

	firstBody, _, err := fc.files.Open(ctx, collected[0].FileID)
	if err != nil {
		fc.logger.Error("Failed to open first collected file for zip export",
			zap.String("file_id", collected[0].FileID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}

	archiveName := exportZipFilename(session, folderPath)
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", contentDispositionFor(archiveName, "application/zip", false))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	zw := zip.NewWriter(c.Writer)
	for i, cf := range collected {
		var body io.ReadCloser
		if i == 0 {
			body = firstBody
		} else {
			body, _, err = fc.files.Open(ctx, cf.FileID)
			if err != nil {
				fc.logger.Warn("Skipping unreadable file during zip export",
					zap.String("file_id", cf.FileID.String()), zap.Error(err))
				continue
			}
		}
		fh := &zip.FileHeader{
			Name:     cf.RelPath,
			Method:   zipMethodFor(cf.ContentType),
			Modified: cf.ModTime,
		}
		fh.Flags |= 0x800 // UTF-8 filename
		entryW, wErr := zw.CreateHeader(fh)
		if wErr != nil {
			_ = body.Close()
			fc.logger.Debug("Zip export aborted while creating entry", zap.Error(wErr))
			return
		}
		_, cErr := io.Copy(entryW, body)
		_ = body.Close()
		if cErr != nil {
			fc.logger.Debug("Zip export aborted while streaming entry", zap.Error(cErr))
			return
		}
	}
	if err := zw.Close(); err != nil {
		fc.logger.Debug("Zip export close failed", zap.Error(err))
	}
}

func dedupeZipRelPaths(files []filebrowser.CollectedFile) []filebrowser.CollectedFile {
	if len(files) <= 1 {
		return files
	}
	out := make([]filebrowser.CollectedFile, 0, len(files))
	byKey := make(map[string]int, len(files))
	for _, f := range files {
		k := f.RelPath
		if f.Sep == `\` {
			k = strings.ToLower(k)
		}
		if idx, exists := byKey[k]; exists {
			if !f.ModTime.Before(out[idx].ModTime) {
				out[idx] = f
			}
			continue
		}
		byKey[k] = len(out)
		out = append(out, f)
	}
	return out
}

func zipMethodFor(contentType string) uint16 {
	ct := strings.ToLower(contentType)
	for _, prefix := range []string{
		"application/zip", "application/gzip", "application/x-gzip", "application/x-7z-compressed",
		"application/x-rar", "application/zstd", "image/png", "image/jpeg", "image/webp",
		"video/", "audio/",
	} {
		if strings.HasPrefix(ct, prefix) {
			return zip.Store
		}
	}
	return zip.Deflate
}

func exportZipFilename(session *models.MinionSession, folderPath string) string {
	return exportBrowserFilename(session, folderPath, "collected", "zip")
}

func exportBrowserFilename(session *models.MinionSession, folderPath, defaultSuffix, ext string) string {
	machine := models.FsMachineKey(*session)
	base := strings.Trim(unsafeFilename.ReplaceAllString(machine, "_"), "_.")
	if base == "" {
		base = "machine"
	}
	suffix := defaultSuffix
	if segs, ok := filebrowser.ExportSegments(folderPath, ""); ok && len(segs) > 0 {
		if last := strings.Trim(unsafeFilename.ReplaceAllString(segs[len(segs)-1], "_"), "_."); last != "" {
			suffix = last
		}
	}
	return base + "-" + suffix + "." + ext
}

var errExportStopWalk = errors.New("stop walk")

// ExportList handles GET/HEAD /api/v1/sessions/:id/file-browser/export.csv
// and /api/v1/sessions/:id/file-browser/export.tsv.
// Streams a flat list of files from the session's file browser snapshot
// (optionally rooted at ?path=...) with columns: path, size, last_modified.
func (fc *FileBrowserController) ExportList(c *gin.Context) {
	session, ok := fc.viewableSession(c)
	if !ok {
		return
	}
	folderPath := strings.TrimSpace(c.Query("path"))
	if folderPath != "" && !filebrowser.IsAbsolutePath(folderPath) {
		c.JSON(http.StatusBadRequest, responses.NewErrorResponse("path must be an absolute host path"))
		return
	}
	isTSV := strings.HasSuffix(strings.ToLower(c.Request.URL.Path), ".tsv") ||
		strings.EqualFold(strings.TrimSpace(c.Query("format")), "tsv")
	ext := "csv"
	contentType := "text/csv; charset=utf-8"
	if isTSV {
		ext = "tsv"
		contentType = "text/tab-separated-values; charset=utf-8"
	}
	incRaw := strings.TrimSpace(c.Query("include_deleted"))
	includeDeleted := strings.EqualFold(incRaw, "true") || incRaw == "1"

	ctx := c.Request.Context()
	machine := filebrowser.SnapshotKey(*session, folderPath)
	filename := exportBrowserFilename(session, folderPath, "files", ext)

	if c.Request.Method == http.MethodHead {
		found := false
		err := fc.fb.WalkSnapshotFiles(ctx, session.OperationID, machine, folderPath, includeDeleted, func(models.FsEntry) error {
			found = true
			return errExportStopWalk
		})
		if err != nil && !errors.Is(err, errExportStopWalk) {
			fc.logger.Error("Failed to check snapshot files for list export",
				zap.String("session_id", session.SessionID.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
			return
		}
		if !found {
			c.JSON(http.StatusNotFound, responses.NewErrorResponse("no files in snapshot under this path"))
			return
		}
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", contentDispositionFor(filename, contentType, false))
		c.Header("Cache-Control", "private, no-store")
		c.Status(http.StatusOK)
		return
	}

	var w *csv.Writer
	started := false
	err := fc.fb.WalkSnapshotFiles(ctx, session.OperationID, machine, folderPath, includeDeleted, func(e models.FsEntry) error {
		if !started {
			started = true
			c.Header("Content-Type", contentType)
			c.Header("Content-Disposition", contentDispositionFor(filename, contentType, false))
			c.Header("Cache-Control", "private, no-store")
			c.Header("X-Content-Type-Options", "nosniff")
			c.Header("X-Accel-Buffering", "no")
			c.Status(http.StatusOK)
			w = csv.NewWriter(c.Writer)
			if isTSV {
				w.Comma = '\t'
			}
			if err := w.Write([]string{"path", "size", "last_modified"}); err != nil {
				return err
			}
		}
		return w.Write([]string{e.Path, formatHumanBytes(e.Size), formatUnixUTC(e.Modified)})
	})
	if err != nil {
		if !started {
			fc.logger.Error("Failed to query snapshot files for list export",
				zap.String("session_id", session.SessionID.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
			return
		}
		fc.logger.Debug("Snapshot file list export aborted while streaming", zap.Error(err))
		return
	}
	if !started {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("no files in snapshot under this path"))
		return
	}
	w.Flush()
	if err := w.Error(); err != nil {
		fc.logger.Debug("Snapshot file list export flush failed", zap.Error(err))
	}
}

var humanByteUnits = [...]string{"B", "KB", "MB", "GB", "TB"}

func formatHumanBytes(size *int64) string {
	if size == nil {
		return ""
	}
	b := *size
	if b <= 0 {
		return "0 B"
	}
	val := float64(b)
	exp := 0
	for val >= 1024 && exp < len(humanByteUnits)-1 {
		val /= 1024
		exp++
	}
	if exp == 0 || val >= 10 {
		return fmt.Sprintf("%.0f %s", val, humanByteUnits[exp])
	}
	return fmt.Sprintf("%.1f %s", val, humanByteUnits[exp])
}

func formatUnixUTC(ts *int64) string {
	if ts == nil {
		return ""
	}
	return time.Unix(*ts, 0).UTC().Format(time.RFC3339)
}

// SessionDAV is the legacy session-addressed alias for MachineDAV.
func (fc *FileBrowserController) SessionDAV(c *gin.Context) {
	session, ok := fc.viewableSession(c)
	if !ok {
		return
	}
	baseHref := "/api/v1/sessions/" + session.SessionID.String() + "/dav"
	fc.serveDAV(c, baseHref, func(ctx context.Context) (*filebrowser.CollectedNode, error) {
		return fc.fb.CollectedTreeForMachine(ctx, session.OperationID, models.FsMachineKey(*session))
	})
}

// MachineDAV serves read-only WebDAV for one machine of an operation at
// /api/v1/operations/:id/machines/:machine/dav/*path. The machine parameter is
// the snapshot key: its minion-provided machine id, or session:<uuid> when no
// lasting machine id exists.
func (fc *FileBrowserController) MachineDAV(c *gin.Context) {
	opID, err := uuid.Parse(c.Param("id"))
	if err != nil || !callerHasOperationRole(c, fc.opRepo, opID, models.OperationRoleViewer) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("operation not found"))
		return
	}
	machine := c.Param("machine")
	baseHref := "/api/v1/operations/" + opID.String() + "/machines/" + url.PathEscape(machine) + "/dav"
	// Echo the client's raw percent-encoding for the :machine segment (e.g.
	// %3A vs literal ':') so strict WebDAV clients like cadaver/libneon match
	// <D:href> byte-for-byte against the request URI they sent.
	if escaped := c.Request.URL.EscapedPath(); escaped != "" {
		prefix := "/api/v1/operations/" + opID.String() + "/machines/"
		if after, ok := strings.CutPrefix(escaped, prefix); ok {
			if rawMachine, _, ok := strings.Cut(after, "/dav"); ok && rawMachine != "" && !strings.Contains(rawMachine, "/") {
				baseHref = prefix + rawMachine + "/dav"
			}
		}
	}
	fc.serveDAV(c, baseHref, func(ctx context.Context) (*filebrowser.CollectedNode, error) {
		return fc.fb.CollectedTreeForMachine(ctx, opID, machine)
	})
}

// OperationDAV serves read-only WebDAV across all machines of an operation at
// /api/v1/operations/:id/dav/*path.
func (fc *FileBrowserController) OperationDAV(c *gin.Context) {
	opID, err := uuid.Parse(c.Param("id"))
	if err != nil || !callerHasOperationRole(c, fc.opRepo, opID, models.OperationRoleViewer) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("operation not found"))
		return
	}
	baseHref := "/api/v1/operations/" + opID.String() + "/dav"
	fc.serveDAV(c, baseHref, func(ctx context.Context) (*filebrowser.CollectedNode, error) {
		return fc.fb.CollectedTreeForOperation(ctx, opID)
	})
}

func (fc *FileBrowserController) viewableSession(c *gin.Context) (*models.MinionSession, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil || fc.sessions == nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("session not found"))
		return nil, false
	}
	session, err := fc.sessions.FindBySessionID(c.Request.Context(), id)
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, responses.NewErrorResponse("session not found"))
			return nil, false
		}
		fc.logger.Error("Failed to load minion session", zap.String("session_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return nil, false
	}
	if session == nil || !callerHasOperationRole(c, fc.opRepo, session.OperationID, models.OperationRoleViewer) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("session not found"))
		return nil, false
	}
	return session, true
}

func (fc *FileBrowserController) serveDAV(
	c *gin.Context,
	baseHref string,
	loadTree func(ctx context.Context) (*filebrowser.CollectedNode, error),
) {
	c.Header("DAV", "1")
	c.Header("MS-Author-Via", "DAV")

	switch c.Request.Method {
	case http.MethodOptions:
		c.Header("Allow", davAllowHeader)
		c.Header("Content-Length", "0")
		c.Status(http.StatusOK)
		return
	case "PROPFIND", http.MethodGet, http.MethodHead:
	default:
		c.Header("Allow", davAllowHeader)
		c.JSON(http.StatusMethodNotAllowed, responses.NewErrorResponse("WebDAV view is read-only"))
		return
	}

	subPath := c.Param("path")
	if hasDotDotSegment(subPath) {
		c.Status(http.StatusNotFound)
		return
	}

	var maxDepth int
	if c.Request.Method == "PROPFIND" {
		var ok bool
		maxDepth, ok = parseDAVDepth(c.GetHeader("Depth"))
		if !ok {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("Depth must be 0, 1, or infinity"))
			return
		}
		if c.Request.Body != nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(c.Request.Body, 64<<10))
		}
	}

	tree, err := loadTree(c.Request.Context())
	if err != nil {
		fc.logger.Error("Failed to build WebDAV collected tree", zap.String("base", baseHref), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	node := tree.Lookup(subPath)
	if node == nil {
		c.Status(http.StatusNotFound)
		return
	}

	switch c.Request.Method {
	case "PROPFIND":
		fc.servePropfind(c, baseHref, node, maxDepth)
	case http.MethodGet, http.MethodHead:
		fc.serveDAVRead(c, baseHref, node)
	}
}

func hasDotDotSegment(p string) bool {
	for _, seg := range strings.Split(strings.ReplaceAll(p, `\`, "/"), "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func parseDAVDepth(raw string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "infinity":
		return -1, true
	case "0":
		return 0, true
	case "1":
		return 1, true
	default:
		return 0, false
	}
}

type davMultistatus struct {
	XMLName   xml.Name      `xml:"D:multistatus"`
	XmlnsD    string        `xml:"xmlns:D,attr"`
	Responses []davResponse `xml:"D:response"`
}

type davResponse struct {
	Href     string      `xml:"D:href"`
	Propstat davPropstat `xml:"D:propstat"`
}

type davPropstat struct {
	Prop   davProp `xml:"D:prop"`
	Status string  `xml:"D:status"`
}

type davProp struct {
	DisplayName      string          `xml:"D:displayname"`
	ResourceType     davResourceType `xml:"D:resourcetype"`
	GetLastModified  string          `xml:"D:getlastmodified,omitempty"`
	GetContentLength *int64          `xml:"D:getcontentlength,omitempty"`
	GetContentType   string          `xml:"D:getcontenttype,omitempty"`
	GetETag          string          `xml:"D:getetag,omitempty"`
}

type davResourceType struct {
	Collection *struct{} `xml:"D:collection,omitempty"`
}

func (fc *FileBrowserController) servePropfind(c *gin.Context, baseHref string, node *filebrowser.CollectedNode, maxDepth int) {
	var list []davResponse
	var walk func(n *filebrowser.CollectedNode, depth int)
	walk = func(n *filebrowser.CollectedNode, depth int) {
		list = append(list, buildDAVResponse(baseHref, n))
		if !n.IsDir || (maxDepth >= 0 && depth >= maxDepth) {
			return
		}
		for _, ch := range n.Children {
			walk(ch, depth+1)
		}
	}
	walk(node, 0)

	doc := davMultistatus{
		XmlnsD:    "DAV:",
		Responses: list,
	}
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	if err := enc.Encode(doc); err != nil {
		fc.logger.Error("Failed to encode WebDAV multistatus XML", zap.Error(err))
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.Header("Content-Length", strconv.Itoa(buf.Len()))
	c.Status(http.StatusMultiStatus)
	_, _ = c.Writer.Write(buf.Bytes())
}

func buildDAVResponse(baseHref string, n *filebrowser.CollectedNode) davResponse {
	href := davHrefFor(baseHref, n.Path, n.IsDir)
	name := n.Name
	if name == "" {
		name = "/"
	}
	prop := davProp{
		DisplayName: name,
	}
	if !n.ModTime.IsZero() {
		prop.GetLastModified = n.ModTime.UTC().Format(http.TimeFormat)
	}
	if n.IsDir {
		prop.ResourceType.Collection = &struct{}{}
	} else if n.File != nil {
		size := n.File.Size
		prop.GetContentLength = &size
		prop.GetContentType = n.File.ContentType
		if len(n.File.SHA256) > 0 {
			prop.GetETag = fileETagFor(hex.EncodeToString(n.File.SHA256))
		}
	}
	return davResponse{
		Href: href,
		Propstat: davPropstat{
			Prop:   prop,
			Status: "HTTP/1.1 200 OK",
		},
	}
}

func davHrefFor(baseHref, relPath string, isDir bool) string {
	base := strings.TrimRight(baseHref, "/")
	if relPath == "" {
		return base + "/"
	}
	segs := strings.Split(relPath, "/")
	escaped := make([]string, len(segs))
	for i, s := range segs {
		escaped[i] = url.PathEscape(s)
	}
	out := base + "/" + strings.Join(escaped, "/")
	if isDir {
		out += "/"
	}
	return out
}

func (fc *FileBrowserController) serveDAVRead(c *gin.Context, baseHref string, node *filebrowser.CollectedNode) {
	if node.IsDir {
		if strings.Contains(c.GetHeader("Accept"), "text/html") {
			body := renderDAVDirectoryHTML(baseHref, node)
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.Header("Content-Length", strconv.Itoa(len(body)))
			c.Header("Cache-Control", "private, no-store")
			c.Header("X-Content-Type-Options", "nosniff")
			c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
			c.Status(http.StatusOK)
			if c.Request.Method == http.MethodGet {
				_, _ = c.Writer.WriteString(body)
			}
			return
		}
		var b strings.Builder
		for _, ch := range node.Children {
			b.WriteString(ch.Name)
			if ch.IsDir {
				b.WriteByte('/')
			}
			b.WriteByte('\n')
		}
		body := b.String()
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Length", strconv.Itoa(len(body)))
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Status(http.StatusOK)
		if c.Request.Method == http.MethodGet {
			_, _ = c.Writer.WriteString(body)
		}
		return
	}
	if node.File == nil {
		c.Status(http.StatusNotFound)
		return
	}

	cf := node.File
	etag := ""
	if len(cf.SHA256) > 0 {
		etag = fileETagFor(hex.EncodeToString(cf.SHA256))
	} else if cf.Version != "" {
		etag = fileETagFor(cf.Version)
	}
	if etag != "" {
		c.Header("ETag", etag)
	}
	if !cf.ModTime.IsZero() {
		c.Header("Last-Modified", cf.ModTime.UTC().Format(http.TimeFormat))
	}
	c.Header("Content-Type", cf.ContentType)
	c.Header("Content-Disposition", contentDispositionFor(node.Name, cf.ContentType, false))
	c.Header("Accept-Ranges", "bytes")
	c.Header("Cache-Control", "private, no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")

	if etag != "" {
		if match := c.GetHeader("If-None-Match"); match != "" && match == etag {
			c.Status(http.StatusNotModified)
			return
		}
	}
	if c.Request.Method == http.MethodHead {
		c.Header("Content-Length", strconv.FormatInt(cf.Size, 10))
		c.Status(http.StatusOK)
		return
	}

	body, err := fc.openCollected(c.Request.Context(), cf)
	if err != nil {
		if repository.IsNotFound(err) {
			c.Status(http.StatusNotFound)
			return
		}
		fc.logger.Error("Failed to open collected file for WebDAV",
			zap.String("file_id", cf.FileID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	defer body.Close()

	if err := writeFileBody(c.Writer, c.Request, body, cf.Size); err != nil {
		fc.logger.Debug("WebDAV file download aborted", zap.Error(err))
	}
}

func (fc *FileBrowserController) openCollected(ctx context.Context, cf *filebrowser.CollectedFile) (io.ReadCloser, error) {
	if cf.Recording {
		if cf.ContentType == "video/mp4" {
			body, _, err := fc.recordings.Video(ctx, cf.FileID)
			return body, err
		}
		body, _, err := fc.recordings.Open(ctx, cf.FileID)
		return body, err
	}
	body, _, err := fc.files.Open(ctx, cf.FileID)
	return body, err
}

func renderDAVDirectoryHTML(baseHref string, node *filebrowser.CollectedNode) string {
	title := "/" + node.Path
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>Index of `)
	b.WriteString(html.EscapeString(title))
	b.WriteString(`</title><style>body{font-family:ui-monospace,monospace;background:#0a0a0a;color:#e5e5e5;padding:24px;margin:0}a{color:#38bdf8;text-decoration:none}a:hover{text-decoration:underline}table{border-collapse:collapse;width:100%;max-width:960px}th,td{text-align:left;padding:6px 12px;border-bottom:1px solid #262626;font-size:13px}th{color:#a3a3a3}.r{text-align:right;color:#a3a3a3;white-space:nowrap}</style></head><body><h3>Index of `)
	b.WriteString(html.EscapeString(title))
	b.WriteString(`</h3><table><thead><tr><th>Name</th><th class="r">Size</th><th class="r">Modified (UTC)</th></tr></thead><tbody>`)
	if node.Path != "" {
		parentPath := ""
		if idx := strings.LastIndex(node.Path, "/"); idx >= 0 {
			parentPath = node.Path[:idx]
		}
		parentHref := davHrefFor(baseHref, parentPath, true)
		b.WriteString(`<tr><td><a href="`)
		b.WriteString(html.EscapeString(parentHref))
		b.WriteString(`">../</a></td><td class="r">-</td><td class="r">-</td></tr>`)
	}
	for _, ch := range node.Children {
		href := davHrefFor(baseHref, ch.Path, ch.IsDir)
		label := ch.Name
		sizeStr := "-"
		if ch.IsDir {
			label += "/"
		} else if ch.File != nil {
			sizeStr = strconv.FormatInt(ch.File.Size, 10) + " B"
		}
		modStr := "-"
		if !ch.ModTime.IsZero() {
			modStr = ch.ModTime.UTC().Format("2006-01-02 15:04:05")
		}
		b.WriteString(`<tr><td><a href="`)
		b.WriteString(html.EscapeString(href))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(label))
		b.WriteString(`</a></td><td class="r">`)
		b.WriteString(html.EscapeString(sizeStr))
		b.WriteString(`</td><td class="r">`)
		b.WriteString(html.EscapeString(modStr))
		b.WriteString(`</td></tr>`)
	}
	if len(node.Children) == 0 {
		b.WriteString(`<tr><td colspan="3" style="color:#a3a3a3">No downloaded files yet.</td></tr>`)
	}
	b.WriteString(`</tbody></table></body></html>`)
	return b.String()
}
