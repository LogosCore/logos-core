package responses

import "fmt"

// ErrorResponse is every REST error's body: its message, and its code
// (apierr's set; filled in from the status where a handler names none).
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

var (
	ErrInvalidCredentials = ErrorResponse{Error: "invalid credentials"}
	ErrInvalidInput       = ErrorResponse{Error: "invalid input"}
	ErrUnauthorized       = ErrorResponse{Error: "unauthorized"}
	ErrForbidden          = ErrorResponse{Error: "forbidden"}
	ErrInternalError      = ErrorResponse{Error: "internal server error"}

	// Channel data-plane (registration gate).
	ErrChannelNotRegistered = ErrorResponse{Error: "channel not registered"}
	// ErrChannelCarriesNoMinions refuses a registered instance that is not
	// a channel with a minion connection schema: one that only distributes
	// files, or another module type.
	ErrChannelCarriesNoMinions = ErrorResponse{Error: "channel carries no minions: it declared no minion connection schema"}
	ErrFactoryNotRegistered    = ErrorResponse{Error: "factory not registered"}
	ErrRegistryUnavailable     = ErrorResponse{Error: "registry unavailable"}
)

func NewErrorResponse(format string, args ...interface{}) ErrorResponse {
	return ErrorResponse{Error: fmt.Sprintf(format, args...)}
}
