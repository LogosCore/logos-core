package mcp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

// The two things an agent does with a kept file's bytes over plain HTTP
// rather than as a read: an upload, as raw bytes (a tool argument holds a
// megabyte, and a kept file may be two gigabytes), and a download of any
// size. Both are gated and audited as the tools are: the upload as
// upload_operation_file, which also takes a text file in the call; the
// download as a read.
const (
	uploadOperationFileToolName   = "upload_operation_file"
	downloadOperationFileToolName = "download_operation_file"

	// operationFilePath is where an agent's own tools fetch a kept file: the
	// agent-key form of GET /api/v1/operation-files/{id}. get_operation_file
	// hands the path out with the file's id in place of :id.
	operationFilePath = "/api/v1/mcp/operation-files/:id"
)

type uploadOperationFileArgs struct {
	IdempotencyKey
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	// With neither, the file makes a group of its own, named after it.
	GroupID   string `json:"group_id,omitempty" jsonschema:"The group it goes into (find_file_groups). Omitted: a new group, named group_name or after the file."`
	GroupName string `json:"group_name,omitempty" jsonschema:"A new group's name, when group_id is omitted."`
	Name      string `json:"name" jsonschema:"The file's name, with its extension: notes.txt, report.md."`
	Content   string `json:"content" jsonschema:"The file's text, whole. Other bytes, or more than a call holds: POST /api/v1/mcp/operation-files."`
}

// auditArgs keeps the file's text out of the audit row: its size is recorded.
func (a uploadOperationFileArgs) auditArgs() any {
	return operationFileUploadArgs{OperationID: a.OperationID, GroupID: a.GroupID, GroupName: a.GroupName, Name: a.Name, SizeBytes: int64(len(a.Content))}
}

// operationFileUploadArgs is what the audit row records of an upload's HTTP
// form: the request's shape, never its bytes.
type operationFileUploadArgs struct {
	OperationID string `json:"operation_id,omitempty"`
	GroupID     string `json:"group_id,omitempty"`
	GroupName   string `json:"group_name,omitempty"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes,omitempty"`
}

func handleUploadOperationFile(ctx context.Context, s *Server, args uploadOperationFileArgs) (toolResult, error) {
	if strings.TrimSpace(args.Name) == "" {
		return toolResult{}, refuse("name is required: the file's name, with its extension")
	}
	return s.putOperationFile(ctx, args.OperationID, args.GroupID, args.GroupName, args.Name, strings.NewReader(args.Content))
}

// uploadedOperationFileView is what an upload answers: the file, the group
// it went into, and where its id goes.
type uploadedOperationFileView struct {
	operationFileView
	GroupName string `json:"groupName"`
	Note      string `json:"note"`
}

// putOperationFile keeps a file in the operation as the app's upload does:
// into group_id's group, or a new one (named group_name, else after the file).
// The caller's role is checked here; the service then refuses a group that is
// gone or another operation's.
func (s *Server) putOperationFile(ctx context.Context, operationID, groupID, groupName, name string, body io.Reader) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, operationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	target := operationfiles.Target{GroupName: strings.TrimSpace(groupName)}
	if id := strings.TrimSpace(groupID); id != "" {
		gid, err := uuid.Parse(id)
		if err != nil {
			return toolResult{}, refuse("group_id %q is not a group id: find_file_groups lists them", id)
		}
		if target.GroupName != "" {
			return toolResult{}, refuse("group_id or group_name, one of the two")
		}
		target = operationfiles.Target{GroupID: gid}
	} else if target.GroupName == "" {
		// A new group no name was given is named after its file, as the app
		// offers.
		target.GroupName = strings.TrimSpace(path.Base(name))
	}
	f, err := s.deps.OperationFileBytes.Put(ctx, opID, target, recordActor(ctx), name, body)
	if err != nil {
		return toolResult{}, fileServiceError("failed to keep the file", err)
	}
	v := uploadedOperationFileView{operationFileView: keptFileView(f), GroupName: target.GroupName}
	if g, _, err := s.loadFileGroup(ctx, f.GroupID.String(), models.OperationRoleViewer); err == nil {
		v.GroupName = g.Name
	}
	v.Note = "create_distribution_strategy hands it out by a channel; read_operation_file reads it back, " +
		"GET " + strings.Replace(operationFilePath, ":id", f.FileID.String(), 1) + " downloads it"
	return toolResult{
		Payload:     v,
		OperationID: &opID,
		Summary:     fmt.Sprintf("uploaded the file %s to %s", f.Name, v.GroupName),
	}, nil
}

// OperationFileUploadHandler is POST /api/v1/mcp/operation-files: a file kept
// in the operation, as raw bytes (multipart: operationId, optional; groupId
// or groupName, optional; and file). The same gates as upload_operation_file:
// an agent key, its rate limit, writes allowed, an operator's role; the same
// audit row. It answers the file, with the group it went into.
func (s *Server) OperationFileUploadHandler() gin.HandlerFunc {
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
		if err := c.Request.ParseMultipartForm(uploadMultipartMemory); err != nil {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("expected a multipart/form-data body: %s", err.Error()))
			return
		}
		header, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("file is required"))
			return
		}
		// Said before the bytes are read; the service would refuse the file
		// too (ErrTooLarge).
		if limit := s.deps.OperationFileBytes.MaxSize(); limit > 0 && header.Size > limit {
			c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is %d bytes; the limit is %d", header.Size, limit))
			return
		}
		name := controller.SanitizeUploadFilename(header.Filename)
		if name == "" {
			c.JSON(http.StatusBadRequest, responses.NewErrorResponse("filename is required"))
			return
		}
		args := operationFileUploadArgs{OperationID: c.PostForm("operationId"), GroupID: c.PostForm("groupId"), GroupName: c.PostForm("groupName"),
			Name: name, SizeBytes: header.Size}

		started := time.Now()
		result, err := invoke(ctx, s, uploadOperationFileToolName, writeTool, args, func(ctx context.Context, s *Server, a operationFileUploadArgs) (toolResult, error) {
			body, err := header.Open()
			if err != nil {
				return toolResult{}, refuse("could not read file: %s", err.Error())
			}
			defer func() { _ = body.Close() }()
			return s.putOperationFile(ctx, a.OperationID, a.GroupID, a.GroupName, a.Name, body)
		})
		s.record(ctx, auditEntry{tool: uploadOperationFileToolName, kind: writeTool, args: args, result: result, err: err, duration: time.Since(started)})
		if err != nil {
			s.writeAgentError(c, "operation file upload", err)
			return
		}
		c.JSON(http.StatusCreated, result.Payload)
	}
}

type downloadOperationFileArgs struct {
	FileID string `json:"file_id"`
}

// OperationFileDownloadHandler is GET /api/v1/mcp/operation-files/:id: a
// kept file's bytes, for an agent's own tools. A GET rather than a tool
// because the response is a binary, as a build's artifact is. For anyone who
// may see the file's operation, as the human route serves it. Recorded as a
// read, so the operator sees which files their agent took.
func (s *Server) OperationFileDownloadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, _, ok := s.agentContext(c)
		if !ok {
			return
		}
		args := downloadOperationFileArgs{FileID: c.Param("id")}

		var (
			body io.ReadCloser
			file *models.OperationFile
		)
		started := time.Now()
		result, err := invoke(ctx, s, downloadOperationFileToolName, readTool, args,
			func(ctx context.Context, s *Server, a downloadOperationFileArgs) (toolResult, error) {
				// Authorized on the file's record before a byte is opened.
				f, opID, err := s.loadOperationFile(ctx, a.FileID, models.OperationRoleViewer)
				if err != nil {
					return toolResult{}, err
				}
				r, err := s.deps.OperationFileBytes.Open(ctx, f)
				if err != nil {
					return toolResult{}, fmt.Errorf("failed to open the file: %w", err)
				}
				body, file = r, f
				return toolResult{OperationID: opID,
					Summary: fmt.Sprintf("downloaded the file %s (%d bytes)", f.Name, f.Size)}, nil
			})
		s.record(ctx, auditEntry{tool: downloadOperationFileToolName, kind: readTool, args: args, result: result, err: err, duration: time.Since(started)})
		if err != nil {
			s.writeAgentError(c, "operation file download", err)
			return
		}
		defer func() { _ = body.Close() }()

		// Always an attachment, never rendered: as the build artifact is served.
		c.Header("Content-Type", "application/octet-stream")
		c.Header("Content-Disposition", `attachment; filename="`+headerFilename(file.Name)+`"`)
		c.Header("Content-Length", strconv.FormatInt(file.Size, 10))
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
		c.Header("ETag", `"`+strings.ToLower(file.SHA256)+`"`)
		c.Status(http.StatusOK)
		if _, err := io.Copy(c.Writer, body); err != nil {
			s.deps.Logger.Debug("operation file download aborted", zap.String("file_id", file.FileID.String()), zap.Error(err))
		}
	}
}
