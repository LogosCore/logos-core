package apierr

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/mongo"
)

// ErrNotFound is what a lookup that matched nothing returns (the
// repositories' ErrNotFound is this one).
var ErrNotFound = errors.New("not found")

// IsNotFound: err means "no row matched", as opposed to a failure to find
// out (the repositories' and the drivers' sentinels).
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound) ||
		errors.Is(err, qmgo.ErrNoSuchDocuments) ||
		errors.Is(err, mongo.ErrNoDocuments)
}

// Classify gives an error its code and the message a client may see.
//
//   - an *Error: its own;
//   - no row matched: NOT_FOUND, the message without the driver's words;
//   - ErrForbidden, or a message that starts "forbidden": FORBIDDEN;
//   - a message that starts "unauthorized": UNAUTHENTICATED;
//   - a failure below the API (the database, the network, a deadline, or a
//     message that starts "failed to", which this code base writes for one):
//     INTERNAL, its message generic (internal says so: log the error);
//   - anything else, a message a resolver wrote itself: BAD_USER_INPUT.
func Classify(err error) (code, msg string, internal bool) {
	var e *Error
	if errors.As(err, &e) {
		if e.Code == CodeInternal {
			return CodeInternal, e.Message, true
		}
		return e.Code, e.Message, false
	}
	text := err.Error()
	lower := strings.ToLower(text)
	switch {
	case IsNotFound(err):
		return CodeNotFound, notFoundText(err), false
	case errors.Is(err, ErrForbidden) || strings.HasPrefix(lower, "forbidden"):
		return CodeForbidden, text, false
	case strings.HasPrefix(lower, "unauthorized"):
		return CodeUnauthenticated, text, false
	case below(err) || strings.HasPrefix(lower, "failed to"):
		return CodeInternal, "internal error", true
	}
	return CodeBadInput, text, false
}

// below: a failure of what the API stands on, not of the request.
func below(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	if mongo.IsTimeout(err) || mongo.IsNetworkError(err) {
		return true
	}
	var (
		cmd mongo.CommandError
		wr  mongo.WriteException
		bw  mongo.BulkWriteException
		ne  net.Error
	)
	return errors.As(err, &cmd) || errors.As(err, &wr) || errors.As(err, &bw) || errors.As(err, &ne)
}

// notFoundText is a not-found error's message without the driver's words
// ("host not found: mongo: no documents in result" reads "host not found").
func notFoundText(err error) string {
	text := err.Error()
	for _, inner := range []error{qmgo.ErrNoSuchDocuments, mongo.ErrNoDocuments} {
		if errors.Is(err, inner) {
			text = strings.TrimSuffix(text, ": "+inner.Error())
			if text == inner.Error() {
				return "not found"
			}
		}
	}
	return text
}

// ForStatus is the code of an HTTP error status (a REST error that names
// none).
func ForStatus(status int) string {
	switch {
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		return CodeBadInput
	case status == http.StatusUnauthorized:
		return CodeUnauthenticated
	case status == http.StatusForbidden:
		return CodeForbidden
	case status == http.StatusNotFound || status == http.StatusGone:
		return CodeNotFound
	case status == http.StatusConflict || status == http.StatusPreconditionFailed:
		return CodeConflict
	case status == http.StatusRequestEntityTooLarge:
		return CodeTooLarge
	case status == http.StatusTooManyRequests:
		return CodeRateLimited
	case status >= 500:
		return CodeInternal
	}
	return CodeBadInput
}
