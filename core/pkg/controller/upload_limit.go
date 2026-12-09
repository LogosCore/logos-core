package controller

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/responses"
)

// formSlack is what a multipart body carries besides its file: the other
// fields, the part headers, the boundaries.
const formSlack = 1 << 20

// formMemory is how much of a multipart form is held in memory (the rest
// spills to temporary files), gin's default.
const formMemory = 32 << 20

// parseUploadForm reads a multipart upload of a file of limit bytes at most,
// before anything else reads the body: a body that says a larger length is
// refused unread, one that runs past it stops there, both 413 (TOO_LARGE);
// a body that is no multipart form is 400. False: answered.
func parseUploadForm(c *gin.Context, limit int64) bool {
	tooLarge := func() {
		c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, responses.ErrorResponse{
			Error: fmt.Sprintf("the file is %d bytes at most", limit), Code: apierr.CodeTooLarge})
	}
	if limit > 0 && c.Request.ContentLength > limit+formSlack {
		tooLarge()
		return false
	}
	if limit > 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+formSlack)
	}
	if err := c.Request.ParseMultipartForm(formMemory); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			tooLarge()
			return false
		}
		c.AbortWithStatusJSON(http.StatusBadRequest, responses.ErrorResponse{
			Error: "the body is not a multipart form", Code: apierr.CodeBadInput})
		return false
	}
	return true
}
