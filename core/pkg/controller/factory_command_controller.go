package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/factorycommands"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// FactoryCommandTransfers is what the factory reaches of a factory command's
// task through the links its call carries, beyond the files it shares with
// composite tasks (factorycommands.Service): its session's build's artifact
// and files.
type FactoryCommandTransfers interface {
	CheckLink(path, expires, sig string) error
	Artifact(ctx context.Context, task uuid.UUID) (io.ReadCloser, *models.BuildArtifact, error)
	BuildFile(ctx context.Context, task, file uuid.UUID) (io.ReadCloser, *models.BuildFile, error)
	Session(ctx context.Context, task uuid.UUID) (protocol.SessionRecord, error)
	Build(ctx context.Context, task uuid.UUID) (protocol.BuildRecord, error)
	SessionByID(ctx context.Context, session uuid.UUID) (protocol.SessionRecord, error)
	BuildBySession(ctx context.Context, session, build uuid.UUID) (protocol.BuildRecord, error)
	SessionArtifact(ctx context.Context, build uuid.UUID) (io.ReadCloser, *models.BuildArtifact, error)
	SessionBuildFile(ctx context.Context, build, file uuid.UUID) (io.ReadCloser, *models.BuildFile, error)
}

// FactoryCommandController serves the links of a factory command's call
// (docs: contracts/factory-commands, factory.command) that only such a task
// has: its session's build's artifact and files, to the factory that runs it.
// The link is the credential, as a build's are; it is good while the task
// runs.
type FactoryCommandController struct {
	transfers FactoryCommandTransfers
	logger    *zap.Logger
}

func NewFactoryCommandController(transfers FactoryCommandTransfers, logger *zap.Logger) *FactoryCommandController {
	return &FactoryCommandController{transfers: transfers, logger: logger}
}

// Artifact handles GET /api/factory/tasks/{task}/artifact: the task's
// session's build's artifact, whole.
//
//	@Summary		A session's build's artifact, for a factory command's factory
//	@Tags			Factories
//	@Produce		octet-stream
//	@Param			task	path	string	true	"Task ID"
//	@Param			expires	query	int		true	"The link's expiry, Unix seconds"
//	@Param			sig		query	string	true	"The link's signature"
//	@Success		200
//	@Failure		403	{object}	responses.ErrorResponse	"not a link of core's, or expired"
//	@Failure		404	{object}	responses.ErrorResponse
//	@Failure		409	{object}	responses.ErrorResponse	"the task does not run"
//	@Router			/factory/tasks/{task}/artifact [get]
func (fc *FactoryCommandController) Artifact(c *gin.Context) {
	task, ok := fc.task(c, factorycommands.ArtifactPath)
	if !ok {
		return
	}
	r, a, err := fc.transfers.Artifact(c.Request.Context(), task)
	if !fc.transferOK(c, task, err) {
		return
	}
	contentType := a.MediaType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	fc.stream(c, task, r, contentType, a.Size)
}

// BuildFile handles GET /api/factory/tasks/{task}/build-files/{file}: one of
// the task's session's build's files, whole.
//
//	@Summary		A session's build's file, for a factory command's factory
//	@Tags			Factories
//	@Produce		octet-stream
//	@Param			task	path	string	true	"Task ID"
//	@Param			file	path	string	true	"Build file ID"
//	@Param			expires	query	int		true	"The link's expiry, Unix seconds"
//	@Param			sig		query	string	true	"The link's signature"
//	@Success		200
//	@Failure		403	{object}	responses.ErrorResponse	"not a link of core's, or expired"
//	@Failure		404	{object}	responses.ErrorResponse
//	@Failure		409	{object}	responses.ErrorResponse	"the task does not run"
//	@Router			/factory/tasks/{task}/build-files/{file} [get]
func (fc *FactoryCommandController) BuildFile(c *gin.Context) {
	file, err := uuid.Parse(c.Param("file"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", factorycommands.ErrNotFound.Error()))
		return
	}
	task, ok := fc.task(c, func(task uuid.UUID) string { return factorycommands.BuildFilePath(task, file) })
	if !ok {
		return
	}
	r, f, err := fc.transfers.BuildFile(c.Request.Context(), task, file)
	if !fc.transferOK(c, task, err) {
		return
	}
	fc.stream(c, task, r, "application/octet-stream", f.Size)
}

// Session handles GET /api/factory/tasks/{task}/session for an lgf_ token
// with session:read.
func (fc *FactoryCommandController) Session(c *gin.Context) {
	task, ok := fc.taskToken(c, protocol.ScopeSessionRead)
	if !ok {
		return
	}
	rec, err := fc.transfers.Session(c.Request.Context(), task)
	if !fc.transferOK(c, task, err) {
		return
	}
	c.JSON(http.StatusOK, rec)
}

// Build handles GET /api/factory/tasks/{task}/build for an lgf_ token with
// build:read.
func (fc *FactoryCommandController) Build(c *gin.Context) {
	task, ok := fc.taskToken(c, protocol.ScopeBuildRead)
	if !ok {
		return
	}
	rec, err := fc.transfers.Build(c.Request.Context(), task)
	if !fc.transferOK(c, task, err) {
		return
	}
	c.JSON(http.StatusOK, rec)
}

// SessionByID handles GET /api/factory/sessions/{session} for an lgf_ token
// with session:read (factory.hello on claim / rehello).
func (fc *FactoryCommandController) SessionByID(c *gin.Context) {
	sessID, _, ok := fc.sessionToken(c, protocol.ScopeSessionRead)
	if !ok {
		return
	}
	rec, err := fc.transfers.SessionByID(c.Request.Context(), sessID)
	if !fc.transferOK(c, sessID, err) {
		return
	}
	c.JSON(http.StatusOK, rec)
}

// BuildBySession handles GET /api/factory/sessions/{session}/build for an
// lgf_ token with build:read (factory.hello).
func (fc *FactoryCommandController) BuildBySession(c *gin.Context) {
	sessID, buildID, ok := fc.sessionToken(c, protocol.ScopeBuildRead)
	if !ok {
		return
	}
	rec, err := fc.transfers.BuildBySession(c.Request.Context(), sessID, buildID)
	if !fc.transferOK(c, sessID, err) {
		return
	}
	c.JSON(http.StatusOK, rec)
}

// SessionArtifact handles GET /api/factory/sessions/{session}/artifact for an
// lgf_ token with build:read (factory.hello).
func (fc *FactoryCommandController) SessionArtifact(c *gin.Context) {
	sessID, buildID, ok := fc.sessionToken(c, protocol.ScopeBuildRead)
	if !ok {
		return
	}
	r, a, err := fc.transfers.SessionArtifact(c.Request.Context(), buildID)
	if !fc.transferOK(c, sessID, err) {
		return
	}
	contentType := a.MediaType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	fc.stream(c, sessID, r, contentType, a.Size)
}

// SessionBuildFile handles GET /api/factory/sessions/{session}/build-files/{file}
// for an lgf_ token with build:read (factory.hello).
func (fc *FactoryCommandController) SessionBuildFile(c *gin.Context) {
	sessID, buildID, ok := fc.sessionToken(c, protocol.ScopeBuildRead)
	if !ok {
		return
	}
	file, err := uuid.Parse(c.Param("file"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", factorycommands.ErrNotFound.Error()))
		return
	}
	r, f, err := fc.transfers.SessionBuildFile(c.Request.Context(), buildID, file)
	if !fc.transferOK(c, sessID, err) {
		return
	}
	fc.stream(c, sessID, r, "application/octet-stream", f.Size)
}

func (fc *FactoryCommandController) sessionToken(c *gin.Context, scope string) (uuid.UUID, uuid.UUID, bool) {
	ft := middleware.FactoryTaskInfoFromContext(c)
	if ft == nil {
		c.JSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return uuid.Nil, uuid.Nil, false
	}
	sessID, err := uuid.Parse(c.Param("session"))
	if err != nil || fc.transfers == nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", factorycommands.ErrNotFound.Error()))
		return uuid.Nil, uuid.Nil, false
	}
	if ft.SessionID != sessID || !ft.HasScope(scope) {
		c.JSON(http.StatusForbidden, responses.ErrForbidden)
		return uuid.Nil, uuid.Nil, false
	}
	return sessID, ft.BuildID, true
}

func (fc *FactoryCommandController) taskToken(c *gin.Context, scope string) (uuid.UUID, bool) {
	ft := middleware.FactoryTaskInfoFromContext(c)
	if ft == nil {
		c.JSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return uuid.Nil, false
	}
	task, err := uuid.Parse(c.Param("task"))
	if err != nil || fc.transfers == nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", factorycommands.ErrNotFound.Error()))
		return uuid.Nil, false
	}
	if ft.TaskID != task || !ft.HasScope(scope) {
		c.JSON(http.StatusForbidden, responses.ErrForbidden)
		return uuid.Nil, false
	}
	return task, true
}

// stream writes r whole, of size bytes, and closes it.
func (fc *FactoryCommandController) stream(c *gin.Context, task uuid.UUID, r io.ReadCloser, contentType string, size int64) {
	defer func() { _ = r.Close() }()
	c.Header("Content-Type", contentType)
	c.Header("Content-Length", strconv.FormatInt(size, 10))
	c.Header("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, r); err != nil {
		fc.logger.Debug("Factory command transfer aborted", zap.String("task_id", task.String()), zap.Error(err))
	}
}

// task reads the path's task and checks the link followed to it: false
// once it has answered.
func (fc *FactoryCommandController) task(c *gin.Context, path func(uuid.UUID) string) (uuid.UUID, bool) {
	task, err := uuid.Parse(c.Param("task"))
	if err != nil || fc.transfers == nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", factorycommands.ErrNotFound.Error()))
		return uuid.Nil, false
	}
	if err := fc.transfers.CheckLink(path(task), c.Query("expires"), c.Query("sig")); err != nil {
		c.JSON(http.StatusForbidden, responses.NewErrorResponse("%s", err.Error()))
		return uuid.Nil, false
	}
	return task, true
}

// transferOK answers a transfer's error: false once it has.
func (fc *FactoryCommandController) transferOK(c *gin.Context, task uuid.UUID, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, factorycommands.ErrNotFound):
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("%s", err.Error()))
	case errors.Is(err, factorycommands.ErrTaskEnded):
		c.JSON(http.StatusConflict, responses.NewErrorResponse("%s", err.Error()))
	default:
		fc.logger.Error("Factory command transfer failed", zap.String("task_id", task.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
	}
	return false
}
