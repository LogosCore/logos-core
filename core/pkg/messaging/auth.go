package messaging

import "context"

// CodeUnauthorized is returned on logos.core.rpc when a request fails broker
// identity verification (e.g. missing/shared AMQP user_id in strict mode, or
// an AMQP user attempting to speak for another module instance).
const CodeUnauthorized = "unauthorized"

// CallerAuth describes how the caller of an RPC on logos.core.rpc
// authenticated to RabbitMQ.
type CallerAuth struct {
	// State is "verified", "shared", or "unverified" (see models.ModuleBrokerAuth*).
	State string
	// User is the broker-validated AMQP user_id property, or "" when absent.
	User string
}

// RPCAuthorizer checks an inbound logos.core.rpc delivery before any handler
// runs. Returning an *RPCError sends a structured error reply to the caller.
type RPCAuthorizer interface {
	Authorize(ctx context.Context, amqpUserID string, req Envelope) (CallerAuth, error)
}

type callerAuthCtxKey struct{}

// ContextWithCallerAuth attaches CallerAuth to ctx for downstream handlers.
func ContextWithCallerAuth(ctx context.Context, auth CallerAuth) context.Context {
	return context.WithValue(ctx, callerAuthCtxKey{}, auth)
}

// CallerAuthFromContext reads the CallerAuth stamped by RPCServer, if any.
func CallerAuthFromContext(ctx context.Context) (CallerAuth, bool) {
	v, ok := ctx.Value(callerAuthCtxKey{}).(CallerAuth)
	return v, ok
}
