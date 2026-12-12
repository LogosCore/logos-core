package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

// OperationFileController serves the bytes of the files operators keep in an
// operation, in groups (the Files page; docs: Core Infrastructure, operation
// files): their upload and their download. Listing, renaming, moving and
// deleting them and their groups is GraphQL (operation_files.graphql).
type OperationFileController struct {
	files  OperationFiles
	opRepo repository.IOperationRepository
	logger *zap.Logger
}

// OperationFiles keeps the operations' files (operationfiles.Service).
type OperationFiles interface {
	MaxSize() int64
	Group(ctx context.Context, groupID uuid.UUID) (*models.OperationFileGroup, error)
	Put(ctx context.Context, operationID uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error)
	Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	Open(ctx context.Context, f *models.OperationFile) (io.ReadCloser, error)
	DistributedFileFor(ctx context.Context, strategyID, fileID uuid.UUID, expires, sig string) (*models.OperationFile, error)
}

func NewOperationFileController(files OperationFiles, opRepo repository.IOperationRepository, logger *zap.Logger) *OperationFileController {
	return &OperationFileController{files: files, opRepo: opRepo, logger: logger}
}

// OperationFileResponse is the JSON body POST /operation-files answers with.
type OperationFileResponse struct {
	ID string `json:"id"`
	// GroupID is the group it went into: the new one, for a groupName.
	GroupID     string `json:"groupId"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	ContentType string `json:"contentType"`
	CreatedAt   string `json:"createdAt"`
}

// multipartSlack is what a multipart body carries past its file: the
// boundaries, the part headers, the operation's id and the group's.
const multipartSlack = 64 << 10

// Upload handles POST /api/v1/operation-files (multipart/form-data).
//
// A file an operator keeps in an operation, in one of its groups: an
// existing group's (groupId), or a new one the upload makes (groupName).
// Streamed into the operation files bucket as it comes, never held whole,
// so operationId and the group must come before file. It is kept until
// someone deletes it, its group, or the operation. A body that says it is
// larger than the largest file taken is refused before any of it is read.
//
//	@Summary		Upload a file to keep in an operation
//	@Tags			Operation files
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		BearerAuth
//	@Param			operationId	formData	string	true	"Operation ID (UUID), first"
//	@Param			groupId		formData	string	false	"The group it goes into (UUID), before file; or groupName"
//	@Param			groupName	formData	string	false	"A new group's name, before file; or groupId"
//	@Param			file		formData	file	true	"File bytes (at most OPERATION_FILE_MAX_SIZE, 2 GiB by default)"
//	@Success		201			{object}	OperationFileResponse
//	@Failure		400			{object}	responses.ErrorResponse
//	@Failure		403			{object}	responses.ErrorResponse
//	@Failure		404			{object}	responses.ErrorResponse	"the group is gone"
//	@Failure		413			{object}	responses.ErrorResponse
//	@Router			/operation-files [post]
func (oc *OperationFileController) Upload(c *gin.Context) {
	if c.Request.ContentLength > oc.files.MaxSize()+multipartSlack {
		c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is over the largest an upload takes (%d bytes)", oc.files.MaxSize()))
		return
	}
	mr, err := c.Request.MultipartReader()
	if err != nil {
		c.JSON(http.StatusBadRequest, responses.NewErrorResponse("a multipart/form-data body"))
		return
	}
	if _, err := uuid.Parse(c.GetString("userID")); err != nil {
		c.JSON(http.StatusForbidden, responses.ErrForbidden)
		return
	}
	var opID, groupID uuid.UUID
	var groupName string
	ephemeral := middleware.HasFactoryTaskAuth(c)
	if rawEph := strings.TrimSpace(c.Query("ephemeral")); rawEph != "" {
		v, err := strconv.ParseBool(rawEph)
		if err != nil {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("invalid ephemeral value"))
			return
		}
		ephemeral = v
	}
	var ownerTaskID *uuid.UUID
	if ft := middleware.FactoryTaskInfoFromContext(c); ft != nil {
		id := ft.TaskID
		ownerTaskID = &id
	}
	groupGone := func() { c.JSON(http.StatusNotFound, responses.NewErrorResponse("the group is gone")) }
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
			if ft := middleware.FactoryTaskInfoFromContext(c); ft != nil && opID != ft.OperationID {
				c.JSON(http.StatusForbidden, responses.ErrForbidden)
				return
			}
			if !callerHasOperationRole(c, oc.opRepo, opID, models.OperationRoleOperator) {
				c.JSON(http.StatusForbidden, responses.ErrForbidden)
				return
			}
		case "groupId":
			if opID == uuid.Nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("operationId comes before groupId"))
				return
			}
			raw, _ := io.ReadAll(io.LimitReader(part, 64))
			if groupID, err = uuid.Parse(strings.TrimSpace(string(raw))); err != nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("invalid groupId"))
				return
			}
			// Refused before the file is read: a group gone, or another
			// operation's.
			g, err := oc.files.Group(c.Request.Context(), groupID)
			if errors.Is(err, operationfiles.ErrGroupGone) || (err == nil && g.OperationID != opID) {
				groupGone()
				return
			}
			if err != nil {
				oc.logger.Error("Failed to load an operation file group", zap.Error(err))
				c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
				return
			}
		case "groupName":
			raw, _ := io.ReadAll(io.LimitReader(part, 4*operationfiles.MaxNameLen))
			groupName = string(raw)
			if _, err := operationfiles.CleanGroupName(groupName); err != nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("%s", err.Error()))
				return
			}
		case "ephemeral":
			raw, _ := io.ReadAll(io.LimitReader(part, 32))
			v, err := strconv.ParseBool(strings.TrimSpace(string(raw)))
			if err != nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("invalid ephemeral value"))
				return
			}
			ephemeral = v
		case "file":
			if opID == uuid.Nil {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("operationId comes before file"))
				return
			}
			if (groupID == uuid.Nil) == (groupName == "") {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("groupId or groupName, one of the two, comes before file"))
				return
			}
			name := SanitizeUploadFilename(part.FileName())
			if name == "" {
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("filename is required"))
				return
			}
			by := models.ModuleActor{Type: "user", ID: c.GetString("userID"), Name: c.GetString("username")}
			f, err := oc.files.Put(c.Request.Context(), opID, operationfiles.Target{
				GroupID:     groupID,
				GroupName:   groupName,
				Ephemeral:   ephemeral,
				OwnerTaskID: ownerTaskID,
			}, by, name, part)
			var bad *operationfiles.NameError
			switch {
			case errors.Is(err, operationfiles.ErrGroupGone):
				groupGone()
				return
			case errors.Is(err, operationfiles.ErrTooLarge):
				c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is over the largest an upload takes (%d bytes)", oc.files.MaxSize()))
				return
			case errors.As(err, &bad):
				c.JSON(http.StatusBadRequest, responses.NewErrorResponse("%s", bad.Reason))
				return
			case err != nil && c.Request.Context().Err() != nil:
				// The client went away mid-upload: nothing was kept, and no one
				// is there to answer.
				oc.logger.Info("An operation file upload stopped by its client", zap.String("operation_id", opID.String()), zap.String("name", name))
				return
			case err != nil:
				oc.logger.Error("Failed to keep an operation file", zap.Error(err))
				c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
				return
			}
			c.JSON(http.StatusCreated, OperationFileResponse{ID: f.FileID.String(), GroupID: f.GroupID.String(), Name: f.Name, Size: f.Size,
				SHA256: f.SHA256, ContentType: f.ContentType, CreatedAt: f.CreateAt.UTC().Format(time.RFC3339)})
			return
		}
	}
	c.JSON(http.StatusBadRequest, responses.NewErrorResponse("file is required"))
}

// Download handles GET /api/v1/operation-files/{id}.
//
// A file kept in an operation, as it was uploaded: for anyone who can see
// the operation (one who cannot is told there is no such file). Its type is
// what its first bytes say; it is an attachment unless ?preview=1 asks for it
// inline and it is a type the browser shows without running anything (as a
// wiki file's: previewAllowedContentTypes). Byte ranges are answered: a
// player seeks, the hex view reads it a piece at a time. Its bytes never
// change but its name can, so it is revalidated (its ETag is its SHA-256)
// rather than cached as it is.
//
//	@Summary		Download a file kept in an operation
//	@Tags			Operation files
//	@Produce		application/octet-stream
//	@Security		BearerAuth
//	@Param			id		path	string	true	"File ID"
//	@Param			preview	query	bool	false	"Inline, for a type the browser shows safely"
//	@Router			/operation-files/{id} [get]
func (oc *OperationFileController) Download(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	f, err := oc.files.Get(c.Request.Context(), id)
	if errors.Is(err, operationfiles.ErrNotFound) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	if err != nil {
		oc.logger.Error("Failed to load an operation file", zap.String("file_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	if !callerHasOperationRole(c, oc.opRepo, f.OperationID, models.OperationRoleViewer) {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	body, err := oc.files.Open(c.Request.Context(), f)
	if err != nil {
		oc.logger.Error("Failed to open an operation file", zap.String("file_id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	defer body.Close()
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	preview := c.Query("preview") == "1" || c.Query("preview") == "true"
	c.Header("Content-Type", contentType)
	// Set before the body, so a 304 says the name the file has now.
	c.Header("Content-Disposition", contentDispositionFor(f.Name, contentType, preview))
	c.Header("ETag", fileETagFor(f.SHA256))
	c.Header("Cache-Control", "private, no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", fileCSPFor(contentType))
	if err := writeFileBody(c.Writer, c.Request, body, f.Size); err != nil {
		oc.logger.Debug("Operation file download aborted", zap.Error(err))
	}
}

// DistributionFile handles GET /api/channel/distribution/{strategy}/{file}:
// the file of a fetch core granted a channel (docs: contracts/file-
// distribution), from the link its grant carries. The link is the
// credential, signed for the strategy and the file for
// operationfiles.DistributionLinkTTL; the channel follows it from wherever it
// reaches core, as often as it needs within that time. Ranges are answered,
// the file's SHA-256 its ETag.
//
//	@Summary		A distributed file, for the channel granted it
//	@Tags			Channels
//	@Produce		octet-stream
//	@Param			strategy	path	string	true	"Distribution strategy ID"
//	@Param			file		path	string	true	"File ID"
//	@Param			expires		query	int		true	"The link's expiry, Unix seconds"
//	@Param			sig			query	string	true	"The link's signature"
//	@Success		200
//	@Failure		403	{object}	responses.ErrorResponse	"not a link of core's, or expired"
//	@Failure		404	{object}	responses.ErrorResponse	"the file is deleted"
//	@Router			/channel/distribution/{strategy}/{file} [get]
func (oc *OperationFileController) DistributionFile(c *gin.Context) {
	strategyID, err := uuid.Parse(c.Param("strategy"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	fileID, err := uuid.Parse(c.Param("file"))
	if err != nil {
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	}
	f, err := oc.files.DistributedFileFor(c.Request.Context(), strategyID, fileID, c.Query("expires"), c.Query("sig"))
	switch {
	case errors.Is(err, operationfiles.ErrLinkRefused):
		c.JSON(http.StatusForbidden, responses.NewErrorResponse("%s", err.Error()))
		return
	case errors.Is(err, operationfiles.ErrNotFound):
		c.JSON(http.StatusNotFound, responses.NewErrorResponse("file not found"))
		return
	case err != nil:
		oc.logger.Error("Failed to load a distributed file", zap.String("file_id", fileID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	body, err := oc.files.Open(c.Request.Context(), f)
	if err != nil {
		oc.logger.Error("Failed to open a distributed file", zap.String("file_id", fileID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, responses.ErrInternalError)
		return
	}
	defer body.Close()
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", contentDispositionFor(f.Name, contentType, false))
	c.Header("ETag", fileETagFor(f.SHA256))
	// The link expires: nothing keeps it.
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	if err := writeFileBody(c.Writer, c.Request, body, f.Size); err != nil {
		oc.logger.Debug("Distributed file download aborted", zap.Error(err))
	}
}
