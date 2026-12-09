package mcp

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/responses"
)

// taskFileToolName is how the raw upload appears in the audit trail: the
// same action as create_task_file, because it is.
const taskFileToolName = "create_task_file"

// taskFileUploadArgs is what the audit row records of a raw task file: the
// request's shape, never its bytes.
type taskFileUploadArgs struct {
	OperationID string `json:"operation_id,omitempty"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
}

// TaskFileHandler is POST /api/v1/mcp/minion-files: create_task_file for
// binary files, as raw bytes (multipart: operationId, optional, and file),
// for an agent that hands a minion a tool. The same gates as the tool: an
// agent key, its rate limit, commands allowed, an operator's role; the same
// audit row. It answers the file's id, for upload_file's file param.
func (s *Server) TaskFileHandler() gin.HandlerFunc {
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
		args := taskFileUploadArgs{OperationID: c.PostForm("operationId"), Name: header.Filename, SizeBytes: header.Size}
		started := time.Now()
		result, err := invoke(ctx, s, taskFileToolName, commandTool, args, func(ctx context.Context, s *Server, a taskFileUploadArgs) (toolResult, error) {
			opID, err := s.scopedOperation(ctx, a.OperationID, models.OperationRoleOperator)
			if err != nil {
				return toolResult{}, err
			}
			body, err := header.Open()
			if err != nil {
				return toolResult{}, refuse("could not read file: %s", err.Error())
			}
			defer func() { _ = body.Close() }()
			return s.keepTaskFile(ctx, opID, a.Name, body)
		})
		s.record(ctx, auditEntry{tool: taskFileToolName, kind: commandTool, args: args, result: result, err: err, duration: time.Since(started)})
		if err != nil {
			status := http.StatusInternalServerError
			if isRefusal(err) {
				status = http.StatusUnprocessableEntity
			}
			c.JSON(status, responses.NewErrorResponse("%s", err.Error()))
			return
		}
		c.JSON(http.StatusCreated, result.Payload)
	}
}
