package mcp

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/responses"
)

// uploadFormSlack is what a multipart body carries besides its file: the
// other fields, the part headers, the boundaries.
const uploadFormSlack = 1 << 20

// parseAgentUpload reads the multipart body of one of the agent upload routes
// (POST /api/v1/mcp/upload, minion-files, build-files, operation-files,
// skills/upload), for a file of limit bytes at most. False: answered.
//
// Each of them parsed the form before anything else, with no cap: the whole
// body went to a temporary file on core's disk, then the key's gate and the
// size were looked at. A read-only key could have core write gigabytes it was
// always going to refuse, and a body of any size was taken whole before a
// size was refused. So, in this order, before a byte is read:
//
//   - the key's gate for the kind of call (writes or commands), refused and
//     audited as the tool would be;
//   - a body that says it is larger than the file and its form is refused
//     unread (413);
//   - one that runs past that stops there (413), whatever it said.
//
// A zero or negative limit leaves the size to the service the file goes to,
// as before.
func (s *Server) parseAgentUpload(ctx context.Context, c *gin.Context, tool string, kind toolKind, limit int64) bool {
	var gateErr error
	switch kind {
	case writeTool:
		gateErr = requireWrites(ctx)
	case commandTool:
		gateErr = requireCommands(ctx)
	}
	if gateErr != nil {
		s.record(ctx, auditEntry{tool: tool, kind: kind, err: gateErr})
		c.JSON(http.StatusUnprocessableEntity, responses.NewErrorResponse("%s", gateErr.Error()))
		return false
	}

	tooLarge := func() {
		c.JSON(http.StatusRequestEntityTooLarge, responses.NewErrorResponse("the file is %d bytes at most", limit))
	}
	if limit > 0 {
		if c.Request.ContentLength > limit+uploadFormSlack {
			tooLarge()
			return false
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+uploadFormSlack)
	}
	if err := c.Request.ParseMultipartForm(uploadMultipartMemory); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			tooLarge()
			return false
		}
		c.JSON(http.StatusBadRequest, responses.NewErrorResponse("expected a multipart/form-data body: %s", err.Error()))
		return false
	}
	return true
}
