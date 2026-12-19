package mcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

// The two build actions an agent performs over plain HTTP rather than as
// tool calls, because both move bytes: a build file up, an artifact down.
// They are named as tools all the same, so they appear in the audit trail and
// on the activity rail in the vocabulary of the rest (as the skill registry's
// do, skills_transport.go).
const (
	uploadBuildFileToolName       = "upload_build_file"
	downloadBuildArtifactToolName = "download_build_artifact"

	// buildArtifactPath is where an agent's own tools fetch an artifact: the
	// agent-key form of GET /api/v1/builds/{id}/artifact. get_build hands the
	// path out with the build's id in place of :id.
	buildArtifactPath = "/api/v1/mcp/builds/:id/artifact"
)

// buildFileUploadArgs is what the audit row records of a build file: the
// request's shape, never its bytes.
type buildFileUploadArgs struct {
	OperationID string `json:"operation_id,omitempty"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
}

// uploadedBuildFileView is what an upload answers: the file, and where its
// id goes.
type uploadedBuildFileView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	MediaType string `json:"mediaType,omitempty"`
	Note      string `json:"note"`
}

// BuildFileHandler is POST /api/v1/mcp/build-files: a file for a build's
// file fields, as raw bytes (multipart: operationId, required, and file) —
// a tool argument holds a megabyte, and a build file may be far larger. The
// same gates as the write tools: an agent key, its rate limit, writes
// allowed, an operator's role; the same audit row. It answers the file's id,
// which is what create_build takes for a file field.
func (s *Server) BuildFileHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasAgentAuth(c) {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		auth, err := authInfoFromGin(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		ctx := gqlctx.WithOperationMemo(gqlctx.WithAuthInfo(c.Request.Context(), auth))
		if !s.parseAgentUpload(ctx, c, uploadBuildFileToolName, writeTool, s.deps.BuildFileMaxSize) {
			return
		}
		if c.PostForm("operationId") == "" {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("operationId is required: the operation the file is for"))
			return
		}
		header, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("file is required"))
			return
		}
		// Said before the bytes are read; the builds service would refuse the
		// file too, as a 422.
		if limit := s.deps.BuildFileMaxSize; limit > 0 && header.Size > limit {
			c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is %d bytes; the limit is %d", header.Size, limit))
			return
		}
		name := controller.SanitizeUploadFilename(header.Filename)
		if name == "" {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("filename is required"))
			return
		}
		args := buildFileUploadArgs{OperationID: c.PostForm("operationId"), Name: name, SizeBytes: header.Size}

		started := time.Now()
		result, err := invoke(ctx, s, uploadBuildFileToolName, writeTool, args, func(ctx context.Context, s *Server, a buildFileUploadArgs) (toolResult, error) {
			opID, err := s.scopedOperation(ctx, a.OperationID, models.OperationRoleOperator)
			if err != nil {
				return toolResult{}, err
			}
			if models.IsPublicOperation(opID) {
				return toolResult{}, refuse("builds are not permitted in the public operation")
			}
			body, err := header.Open()
			if err != nil {
				return toolResult{}, refuse("could not read file: %s", err.Error())
			}
			defer func() { _ = body.Close() }()
			f, err := s.deps.BuildBytes.UploadFile(ctx, opID, a.Name, mediaTypeOf(header), body, a.SizeBytes, recordActor(ctx))
			if err != nil {
				return toolResult{}, buildServiceError("failed to store build file", err)
			}
			return toolResult{
				Payload: uploadedBuildFileView{ID: f.FileID.String(), Name: f.Name, Size: f.Size, SHA256: f.SHA256, MediaType: f.MediaType,
					Note: "Give the id as the value of a file field in create_build. An allowFiles input slot takes it as file_id."},
				OperationID: &opID,
				Summary:     "uploaded the build file " + f.Name,
			}, nil
		})
		s.record(ctx, auditEntry{tool: uploadBuildFileToolName, kind: writeTool, args: args, result: result, err: err, duration: time.Since(started)})
		if err != nil {
			s.writeAgentError(c, "build file upload", err)
			return
		}
		c.JSON(http.StatusCreated, result.Payload)
	}
}

// mediaTypeOf is an upload's content type as a file keeps it: the MIME
// identifier alone, in lower case.
func mediaTypeOf(header *multipart.FileHeader) string {
	mediaType, _, err := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if err != nil {
		return "application/octet-stream"
	}
	return strings.ToLower(mediaType)
}

// recordActor is who a record says made it: the key's owner, as every change
// an agent makes is theirs (the agent action row says which agent, by which
// key).
func recordActor(ctx context.Context) models.ModuleActor {
	auth := gqlctx.AuthFromContext(ctx)
	return models.ModuleActor{Type: "user", ID: auth.UserID, Name: auth.Username}
}

type buildArtifactArgs struct {
	BuildID string `json:"build_id"`
}

// BuildArtifactHandler is GET /api/v1/mcp/builds/:id/artifact: a succeeded
// build's artifact, for an agent's own tools. A GET rather than a tool
// because the response is a binary, as the skill registry's download is.
//
// The human route's rule holds: an artifact holds the minion's keys, so it
// takes an operator of the build's operation, and the key's scope and role
// ceiling apply on top. Recorded as a read, so the operator sees which
// artifacts their agent took.
func (s *Server) BuildArtifactHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, _, ok := s.agentContext(c)
		if !ok {
			return
		}
		args := buildArtifactArgs{BuildID: c.Param("id")}

		var (
			body     io.ReadCloser
			artifact *models.BuildArtifact
		)
		started := time.Now()
		result, err := invoke(ctx, s, downloadBuildArtifactToolName, readTool, args,
			func(ctx context.Context, s *Server, a buildArtifactArgs) (toolResult, error) {
				// Authorized on the build's record before a byte is opened.
				b, opID, err := s.loadBuild(ctx, a.BuildID, models.OperationRoleOperator)
				if err != nil {
					return toolResult{}, err
				}
				if b.State != models.BuildStateSucceeded || b.Artifact == nil || b.Artifact.Deleted {
					return toolResult{}, refuse("build %s has no artifact to download: it is %s", shortID(b.ID), b.State)
				}
				r, opened, err := s.deps.BuildBytes.OpenArtifact(ctx, a.BuildID)
				if err != nil {
					return toolResult{}, buildServiceError("failed to open the artifact", err)
				}
				if opened == nil || opened.Artifact == nil {
					_ = r.Close()
					return toolResult{}, refuse("build %s has no artifact to download", shortID(b.ID))
				}
				body, artifact = r, opened.Artifact
				return toolResult{OperationID: opID,
					Summary: fmt.Sprintf("downloaded the artifact of build %s (%s)", shortID(b.ID), artifact.Filename)}, nil
			})
		s.record(ctx, auditEntry{tool: downloadBuildArtifactToolName, kind: readTool, args: args, result: result, err: err, duration: time.Since(started)})
		if err != nil {
			s.writeAgentError(c, "artifact download", err)
			return
		}
		defer func() { _ = body.Close() }()

		// As the human route serves it: always an attachment, never rendered.
		c.Header("Content-Type", "application/octet-stream")
		c.Header("Content-Disposition", `attachment; filename="`+headerFilename(artifact.Filename)+`"`)
		c.Header("Content-Length", strconv.FormatInt(artifact.Size, 10))
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
		c.Header("ETag", `"`+strings.ToLower(artifact.SHA256)+`"`)
		c.Status(http.StatusOK)
		if _, err := io.Copy(c.Writer, body); err != nil {
			s.deps.Logger.Debug("artifact stream aborted", zap.Error(err))
		}
	}
}

// headerFilename is a file's name as a quoted header value can carry it:
// printable ASCII, with neither of the two a quoted string cannot hold.
func headerFilename(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r > 0x7e || r == '"' || r == '\\':
			return '_'
		default:
			return r
		}
	}, name)
}

// httpNotFound is a refusal for something that is not there. Over HTTP it is
// a 404, where every other refusal is a 422: there is nothing for the caller
// to correct.
type httpNotFound struct{ error }

func (e httpNotFound) Unwrap() error { return e.error }

// refuseNotFound is refuse for a record that does not exist (or is not the
// caller's to see: the two are not told apart, scope.go).
func refuseNotFound(format string, args ...any) error {
	return httpNotFound{refuse(format, args...)}
}

// buildServiceError is how the builds service's failures are reported: its
// verdicts on what it was given as refusals, anything else as a fault.
func buildServiceError(what string, err error) error {
	var invalid *builds.ValidationError
	if errors.As(err, &invalid) {
		return refuse("%s", invalid.Message)
	}
	if refusal, ok := codedRefusal(err); ok {
		return refusal
	}
	return fmt.Errorf("%s: %w", what, err)
}

// writeAgentError gives an agent the distinction over HTTP that it gets over
// MCP: something it can act on is a 4xx, anything else a fault. A fault an
// agent hit is a fault nobody is watching for, so it is logged with what was
// being done.
func (s *Server) writeAgentError(c *gin.Context, what string, err error) {
	var missing httpNotFound
	status := http.StatusInternalServerError
	switch {
	case errors.As(err, &missing):
		status = http.StatusNotFound
	case isRefusal(err):
		status = http.StatusUnprocessableEntity
	}
	if status >= 500 && s.deps.Logger != nil {
		s.deps.Logger.Error("mcp: agent request failed", zap.String("path", c.FullPath()), zap.String("doing", what), zap.Error(err))
	}
	c.JSON(status, responses.NewErrorResponse("%s", err.Error()))
}
