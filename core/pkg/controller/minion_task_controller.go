package controller

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-core/core/pkg/tabledata"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// MinionTaskController serves a task's output and data as the minion sent
// them, bytes and all. Everything else about tasks is GraphQL
// (minion_tasks.graphql), where the output is text and the data JSON.
type MinionTaskController struct {
	tasks  repository.IMinionTaskRepository
	files  MinionFiles
	opRepo repository.IOperationRepository
	logger *zap.Logger
}

// MinionFiles opens the files minions sent, and keeps the task files
// operators upload (minionfiles.Service).
type MinionFiles interface {
	Open(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, *models.MinionFile, error)
	// OpenThumb is a screenshot's thumbnail, a JPEG, and its size.
	OpenThumb(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, int64, *models.MinionFile, error)
	// ReadFrom reads a file still coming from off: what has come, or with
	// follow the rest too as it comes.
	ReadFrom(ctx context.Context, fileID uuid.UUID, off int64, follow bool) io.ReadCloser
	PutTaskFile(ctx context.Context, operationID, by uuid.UUID, name string, body io.Reader) (*models.MinionFile, error)
}

// TaskFileResponse is the JSON body POST /minion-files answers with.
type TaskFileResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	ContentType string `json:"contentType"`
}

// UploadFile handles POST /api/v1/minion-files (multipart/form-data).
//
// A task file: one an operator uploads for a command's file param, which
// core sends the minion with the task (docs:
// contracts/task-results-and-actions.md, Task files). Streamed into the
// minion files bucket as it comes, never held whole, so operationId must
// come before file. It is kept while a task that names it has not ended;
// one no task names is dropped after a day.
//
//	@Summary		Upload a file to send a minion
//	@Tags			Minion tasks
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		BearerAuth
//	@Param			operationId	formData	string	true	"Operation ID (UUID), before file"
//	@Param			file		formData	file	true	"File bytes (at most MINION_FILE_MAX_SIZE, 2 GiB by default)"
//	@Success		201			{object}	TaskFileResponse
//	@Failure		400			{object}	responses.ErrorResponse
//	@Failure		403			{object}	responses.ErrorResponse
//	@Failure		413			{object}	responses.ErrorResponse
//	@Router			/minion-files [post]
func (mc *MinionTaskController) UploadFile(c *gin.Context) {
	mr, err := c.Request.MultipartReader()
	if err != nil {
		c.JSON(http.StatusBadRequest, responses.NewErrorResponse("a multipart/form-data body"))
		return
	}
	uid, err := uuid.Parse(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusForbidden, responses.ErrForbidden)
		return
	}
	var opID uuid.UUID
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("the body does not read: %s", err.Error()))
			return
		}
		switch part.FormName() {
		case "operationId":
			raw, _ := io.ReadAll(io.LimitReader(part, 64))
			if opID, err = uuid.Parse(strings.TrimSpace(string(raw))); err != nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("invalid operationId"))
				return
			}
			if !callerHasOperationRole(c, mc.opRepo, opID, models.OperationRoleOperator) {
				c.JSON(http.StatusForbidden, responses.ErrForbidden)
				return
			}
		case "file":
			if opID == uuid.Nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("operationId comes before file"))
				return
			}
			name := SanitizeUploadFilename(part.FileName())
			if name == "" {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("filename is required"))
				return
			}
			f, err := mc.files.PutTaskFile(c.Request.Context(), opID, uid, name, part)
			switch {
			case errors.Is(err, minionfiles.ErrTooLarge):
				c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is over the largest taken"))
				return
			case err != nil:
				mc.logger.Error("Failed to keep a task file", zap.Error(err))
				c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
				return
			}
			c.JSON(http.StatusCreated, TaskFileResponse{ID: f.FileID.String(), Name: f.Name, Size: f.Total,
				SHA256: hex.EncodeToString(f.SHA256), ContentType: f.ContentType})
			return
		}
	}
	c.JSON(http.StatusBadRequest, responses.NewErrorResponse("file is required"))
}

func NewMinionTaskController(tasks repository.IMinionTaskRepository, files MinionFiles, opRepo repository.IOperationRepository, logger *zap.Logger) *MinionTaskController {
	return &MinionTaskController{tasks: tasks, files: files, opRepo: opRepo, logger: logger}
}

// DownloadFile handles GET /api/v1/minion-files/{id}.
//
// A file a minion sent core, as it came: for anyone who can see its
// operation, as a task's output. Its type is what its first bytes say;
// it is an attachment unless ?preview=1 asks for it inline and it is a
// type the browser shows without running anything (as a wiki file's:
// previewAllowedContentTypes). It never changes, so it is cached by its
// SHA-256, and byte ranges are answered: the console's hex view reads it a
// piece at a time, a player seeks. ?thumb=1 gives a screenshot's thumbnail
// instead: a JPEG, inline. A file still coming answers too
// (downloadComing): a range of the bytes that have come, or with
// ?follow=1 the rest as it comes.
//
//	@Summary		Download a file a minion sent
//	@Tags			Minion tasks
//	@Produce		application/octet-stream
//	@Security		BearerAuth
//	@Param			id		path	string	true	"File ID"
//	@Param			preview	query	bool	false	"Inline, for a type the browser shows safely"
//	@Param			thumb	query	bool	false	"A screenshot's thumbnail (a JPEG, inline) instead"
//	@Param			follow	query	bool	false	"For a file still coming: its bytes as they come, to its end"
//	@Router			/minion-files/{id} [get]
//
// minionFileFinder is an optional metadata lookup on MinionFiles
// (satisfied by *minionfiles.Service) so auth, live-transfer routing, and
// 304 Not Modified checks happen before opening the object in S3.
type minionFileFinder interface {
	FileByID(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error)
}

type minionTaskFilesLister interface {
	FilesOfTask(ctx context.Context, taskID uuid.UUID) ([]models.MinionFile, error)
}

func (mc *MinionTaskController) DownloadFile(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if c.Query("thumb") == "1" || c.Query("thumb") == "true" {
		mc.downloadThumb(c, id)
		return
	}
	if finder, ok := mc.files.(minionFileFinder); ok {
		f, err := finder.FileByID(c.Request.Context(), id)
		if err != nil {
			mc.logger.Error("Failed to load a minion file", zap.String("file_id", id.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
			return
		}
		if f == nil || !callerHasOperationRole(c, mc.opRepo, f.OperationID, models.OperationRoleViewer) {
			c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
			return
		}
		if f.State == models.MinionFileReceiving || f.State == models.MinionFileJoining {
			mc.downloadComing(c, f)
			return
		}
		if f.State == models.MinionFileDeleted {
			c.JSON(http.StatusGone, responses.NewErrorResponse("the file was deleted"))
			return
		}
		if f.State != models.MinionFileComplete {
			c.JSON(http.StatusConflict, responses.NewErrorResponse("the file is %s", f.State))
			return
		}
		etag := fileETagFor(hex.EncodeToString(f.SHA256))
		if match := c.GetHeader("If-None-Match"); match != "" && match == etag &&
			(c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead) {
			c.Header("ETag", etag)
			c.Header("Cache-Control", "private, max-age=31536000, immutable")
			c.Status(http.StatusNotModified)
			return
		}
	}
	body, f, err := mc.files.Open(c.Request.Context(), id)
	if f == nil {
		if err != nil && !repository.IsNotFound(err) {
			mc.logger.Error("Failed to load a minion file", zap.String("file_id", id.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
			return
		}
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if !callerHasOperationRole(c, mc.opRepo, f.OperationID, models.OperationRoleViewer) {
		if body != nil {
			_ = body.Close()
		}
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if err != nil {
		if body == nil && (f.State == models.MinionFileReceiving || f.State == models.MinionFileJoining) {
			mc.downloadComing(c, f)
			return
		}
		if f.State == models.MinionFileDeleted {
			c.JSON(http.StatusGone, responses.NewErrorResponse("the file was deleted"))
			return
		}
		c.JSON(http.StatusConflict, responses.NewErrorResponse("%s", err.Error()))
		return
	}
	defer body.Close()
	name := downloadName(f.Name, "file-"+id.String()[:8])
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	preview := c.Query("preview") == "1" || c.Query("preview") == "true"
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", contentDispositionFor(name, contentType, preview))
	c.Header("ETag", fileETagFor(hex.EncodeToString(f.SHA256)))
	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", fileCSPFor(contentType))
	if err := writeFileBody(c.Writer, c.Request, body, f.Total); err != nil {
		mc.logger.Debug("Minion file download aborted", zap.Error(err))
	}
}

// downloadComing answers for a file still coming: a range of the bytes that
// have come (the hex view's), or with ?follow=1 the bytes from where the
// range starts to its end as they come (a picture drawn as it comes, text
// that grows, a download that starts at once). Its size is the minion's, so
// the response says its length; one whose transfer fails is cut short.
// Nothing in it is checked yet: no ETag, nothing cached. Its type is what
// its first chunk says, inline (?preview=1) as a kept file's would be.
func (mc *MinionTaskController) downloadComing(c *gin.Context, f *models.MinionFile) {
	follow := c.Query("follow") == "1" || c.Query("follow") == "true"
	size := f.Total
	start, end := int64(0), size
	ranged := false
	if r := c.GetHeader("Range"); r != "" {
		var ok bool
		start, end, ok = parseByteRange(r, size)
		if !ok {
			c.Header("Content-Range", "bytes */"+strconv.FormatInt(size, 10))
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		ranged = true
	}
	if !follow && end > f.Received {
		c.JSON(http.StatusConflict, responses.NewErrorResponse("%d of the file's %d bytes have come: ?follow=1 waits for the rest", f.Received, size))
		return
	}
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	preview := c.Query("preview") == "1" || c.Query("preview") == "true"
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", contentDispositionFor(downloadName(f.Name, "file-"+f.FileID.String()[:8]), contentType, preview))
	c.Header("Content-Length", strconv.FormatInt(end-start, 10))
	c.Header("Accept-Ranges", "bytes")
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", fileCSPFor(contentType))
	// nginx: pass the bytes on as they come.
	c.Header("X-Accel-Buffering", "no")
	status := http.StatusOK
	if ranged {
		status = http.StatusPartialContent
		c.Header("Content-Range", "bytes "+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end-1, 10)+"/"+strconv.FormatInt(size, 10))
	}
	c.Status(status)
	c.Writer.Flush()
	body := mc.files.ReadFrom(c.Request.Context(), f.FileID, start, follow)
	defer func() { _ = body.Close() }()
	buf := make([]byte, 64<<10)
	for left := end - start; left > 0; {
		n, err := body.Read(buf[:min(int64(len(buf)), left)])
		if n > 0 {
			if _, werr := c.Writer.Write(buf[:n]); werr != nil {
				return
			}
			c.Writer.Flush()
			left -= int64(n)
		}
		if err != nil {
			if left > 0 {
				mc.logger.Debug("Minion file read as it comes, cut short", zap.String("file_id", f.FileID.String()), zap.Error(err))
			}
			return
		}
	}
}

// downloadThumb answers a screenshot's thumbnail, a JPEG, inline: for
// anyone who can see its operation, as the picture. It never changes.
func (mc *MinionTaskController) downloadThumb(c *gin.Context, id uuid.UUID) {
	body, size, f, err := mc.files.OpenThumb(c.Request.Context(), id)
	if f == nil {
		if err != nil && !repository.IsNotFound(err) {
			mc.logger.Error("Failed to load a minion file", zap.String("file_id", id.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
			return
		}
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if !callerHasOperationRole(c, mc.opRepo, f.OperationID, models.OperationRoleViewer) {
		if body != nil {
			_ = body.Close()
		}
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", err.Error()))
		return
	}
	defer body.Close()
	name := downloadName(f.Name, "screenshot-"+id.String()[:8])
	name = strings.TrimSuffix(name, path.Ext(name)) + "-thumb.jpg"
	c.Header("Content-Type", "image/jpeg")
	c.Header("Content-Disposition", contentDispositionFor(name, "image/jpeg", true))
	c.Header("ETag", fileETagFor(hex.EncodeToString(f.SHA256)+"-thumb"))
	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", fileCSPFor("image/jpeg"))
	if err := writeFileBody(c.Writer, c.Request, body, size); err != nil {
		mc.logger.Debug("Minion file thumbnail aborted", zap.Error(err))
	}
}

// baseName is a path's last part, by either separator: the minion's host
// may be either kind.
func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// downloadName is what a minion's file is saved as: the last part of its
// path on the host, as it is (Cyrillic, spaces and all), its control
// characters dropped; fallback when nothing is left. The name is the host's
// and untrusted: the path goes, and contentDispositionFor encodes the rest
// (an ASCII fallback, and the UTF-8 name percent-encoded in filename*), so
// nothing in it reaches the header raw. The web app's savedName follows it.
func downloadName(p, fallback string) string {
	name := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, baseName(p))
	if name == "" || name == "." || name == ".." {
		return fallback
	}
	return name
}

// unsafeFilename is what a name made of the app's own words (a command)
// keeps out of a download's name.
var unsafeFilename = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// DownloadOutput handles GET /api/v1/minion-tasks/{id}/output.
//
// Anyone who can see the operation can read its tasks' output, as in the
// console. It is always an attachment: what a command printed is never
// rendered.
//
//	@Summary		Download a minion task's raw output
//	@Tags			Minion tasks
//	@Produce		application/octet-stream
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Task ID"
//	@Router			/minion-tasks/{id}/output [get]
func (mc *MinionTaskController) DownloadOutput(c *gin.Context) {
	t, parts, ok := mc.taskParts(c)
	if !ok {
		return
	}
	var out []byte
	for _, p := range parts {
		out = append(out, p.Out...)
	}
	mc.attach(c, t, ".out", "application/octet-stream", out)
}

// DownloadData handles GET /api/v1/minion-tasks/{id}/data.
//
// The parts' data exactly as the minion sent them: a CBOR sequence
// (RFC 8742), one item per part with data, in seq order. As the output,
// for anyone who can see the operation, and always an attachment.
//
//	@Summary		Download a minion task's data as CBOR
//	@Tags			Minion tasks
//	@Produce		application/cbor-seq
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Task ID"
//	@Router			/minion-tasks/{id}/data [get]
func (mc *MinionTaskController) DownloadData(c *gin.Context) {
	t, parts, ok := mc.taskParts(c)
	if !ok {
		return
	}
	// A result kept whole on the task (a walk's progress): its newest.
	if len(t.LatestData) > 0 {
		parts = []models.MinionTaskPart{{Seq: 0, DataCBOR: t.LatestData}}
	}
	data, err := taskdata.Sequence(parts)
	if err != nil {
		mc.logger.Error("Failed to encode a minion task's data", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	mc.attach(c, t, ".cbor", "application/cbor-seq", data)
}

// DownloadTable handles GET /api/v1/minion-tasks/{id}/table.csv and
// GET /api/v1/minion-tasks/{id}/table.tsv.
//
// A table task's table as CSV or TSV (docs: Task Results and Actions, table): a
// header of its columns' labels, then its rows, each cell's value (a
// datetime as RFC 3339, an empty cell empty); text a spreadsheet would run
// as a formula starts with a '. As the data, for anyone who can see the
// operation, and always an attachment.
//
//	@Summary		Download a table task's table as CSV or TSV
//	@Tags			Minion tasks
//	@Produce		text/csv,text/tab-separated-values
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Task ID"
//	@Failure		404	{object}	responses.ErrorResponse	"no such task, or its result is not a table"
//	@Failure		422	{object}	responses.ErrorResponse	"its data does not fit table"
//	@Router			/minion-tasks/{id}/table.csv [get]
//	@Router			/minion-tasks/{id}/table.tsv [get]
func (mc *MinionTaskController) DownloadTable(c *gin.Context) {
	t, parts, ok := mc.taskParts(c)
	if !ok {
		return
	}
	if t.Result != protocol.ResultTable {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("the task's result is not a table"))
		return
	}
	if t.DataProblem != "" {
		c.JSON(http.StatusUnprocessableEntity, responses.NewErrorResponse("the task's data does not fit table: %s", t.DataProblem))
		return
	}
	tb, err := tabledata.Read(parts)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, responses.NewErrorResponse("the task's data does not fit table: %s", err.Error()))
		return
	}
	isTSV := strings.HasSuffix(strings.ToLower(c.Request.URL.Path), ".tsv")
	var b bytes.Buffer
	writeFn := tabledata.WriteCSV
	ext := ".csv"
	contentType := "text/csv; charset=utf-8"
	if isTSV {
		writeFn = tabledata.WriteTSV
		ext = ".tsv"
		contentType = "text/tab-separated-values; charset=utf-8"
	}
	if err := writeFn(&b, tb); err != nil {
		mc.logger.Error("Failed to write a table task's export", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	mc.attach(c, t, ext, contentType, b.Bytes())
}

// DownloadProgress handles GET /api/v1/minion-tasks/{id}/progress.txt.
//
// Plain-text list (one remote path per line) of every file successfully
// downloaded and kept by a mass_file_download task. Intended to be fed back
// into a subsequent mass_download task's progress_file parameter to resume an
// interrupted collection without re-downloading already-fetched files.
//
//	@Summary		Download a mass_file_download task's completed file paths
//	@Tags			Minion tasks
//	@Produce		text/plain
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Task ID"
//	@Failure		404	{object}	responses.ErrorResponse	"no such task, or its result is not mass_file_download"
//	@Router			/minion-tasks/{id}/progress.txt [get]
func (mc *MinionTaskController) DownloadProgress(c *gin.Context) {
	t, ok := mc.viewableTask(c)
	if !ok {
		return
	}
	if t.ResultDeletedAt != nil {
		c.JSON(http.StatusGone, responses.NewErrorResponse("the task's result was deleted"))
		return
	}
	if t.Result != protocol.ResultMassFileDownload {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("the task's result is not mass_file_download"))
		return
	}
	lister, ok := mc.files.(minionTaskFilesLister)
	if !ok {
		mc.logger.Error("MinionFiles implementation does not support FilesOfTask")
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	files, err := lister.FilesOfTask(c.Request.Context(), t.TaskID)
	if err != nil {
		mc.logger.Error("Failed to list a mass_file_download task's files", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	var b bytes.Buffer
	seen := make(map[string]bool, len(files))
	for _, f := range files {
		if f.State != models.MinionFileComplete || f.Kind != "" {
			continue
		}
		name := strings.TrimSpace(f.Name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		b.WriteString(name)
		b.WriteByte('\n')
	}
	mc.attach(c, t, "-progress.txt", "text/plain; charset=utf-8", b.Bytes())
}

// taskParts is the task the request names, and its parts in seq order,
// for a caller who can see its operation; ok false when it answered.
// viewableTask is the request's task, for a viewer of its operation: false
// once the answer is written.
func (mc *MinionTaskController) viewableTask(c *gin.Context) (*models.MinionTask, bool) {
	ctx := c.Request.Context()
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
		return nil, false
	}
	t, err := mc.tasks.FindByTaskID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
			return nil, false
		}
		mc.logger.Error("Failed to load a minion task", zap.String("task_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return nil, false
	}
	if !callerHasOperationRole(c, mc.opRepo, t.OperationID, models.OperationRoleViewer) {
		// Not found rather than forbidden: a task id says nothing to someone
		// outside its operation.
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("task not found"))
		return nil, false
	}
	return t, true
}

func (mc *MinionTaskController) taskParts(c *gin.Context) (*models.MinionTask, []models.MinionTaskPart, bool) {
	ctx := c.Request.Context()
	t, ok := mc.viewableTask(c)
	if !ok {
		return nil, nil, false
	}
	if t.ResultDeletedAt != nil {
		c.JSON(http.StatusGone, responses.NewErrorResponse("the task's result was deleted"))
		return nil, nil, false
	}
	id := t.TaskID
	parts, err := mc.tasks.Parts(ctx, id)
	if err != nil {
		mc.logger.Error("Failed to load a minion task's parts", zap.String("task_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return nil, nil, false
	}
	return t, parts, true
}

// attach answers with body as an attachment named for the task.
func (mc *MinionTaskController) attach(c *gin.Context, t *models.MinionTask, ext, contentType string, body []byte) {
	name := unsafeFilename.ReplaceAllString(t.Command, "_") + "-" + t.TaskID.String()[:8] + ext
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", contentDispositionFor(name, contentType, false))
	c.Header("Content-Length", strconv.Itoa(len(body)))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Status(http.StatusOK)
	if _, err := c.Writer.Write(body); err != nil {
		mc.logger.Debug("Task download aborted", zap.Error(err))
	}
}
