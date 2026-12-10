package mcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/logoscore/logos-core/core/pkg/apierr"
)

// A refusal is a policy decision: the agent asked for something it is not
// allowed to have. It is not a failure, and the two must stay distinguishable.
//
// A run full of refusals means the key is scoped tighter than the work being
// asked of it — a configuration answer. A run full of errors means something
// is broken. Conflating them sends an operator debugging a permission
// decision, or ignoring a real fault as "just permissions".
//
// Typed rather than matched on message text. The first version of this
// compared error strings against a list of phrases, which is guesswork: it
// classified the rate limiter correctly because that phrasing was on the list,
// and misfiled genuine refusals whose wording had not been anticipated. A list
// like that is wrong by default for every message nobody remembered to add.
type refusal struct{ err error }

func (r refusal) Error() string { return r.err.Error() }
func (r refusal) Unwrap() error { return r.err }

// refuse builds a policy refusal.
func refuse(format string, args ...any) error {
	return refusal{err: fmt.Errorf(format, args...)}
}

// forbiddenPrefix is how package authorization reports every denial. That is a
// stable contract across all of its paths, so prefix-matching it is reliable
// in a way that guessing at domain wording is not.
const forbiddenPrefix = "forbidden"

// isRefusal reports whether an error is a policy decision rather than a fault.
//
// Domain refusals raised deep inside a resolver with their own wording — "this
// document is not in the task's operation" — are NOT caught here and land as
// errors. That is the honest outcome: this layer cannot tell them apart from
// a fault without the resolver saying so, and guessing is what produced the
// wrong answers before.
//
// Authorization's refusals are matched however they are wrapped: a tool
// that adds its own words ("failed to update host: forbidden: …") still
// passes on a refusal, and the prefix alone filed those as faults.
func isRefusal(err error) bool {
	var r refusal
	if errors.As(err, &r) || errors.Is(err, apierr.ErrForbidden) {
		return true
	}
	// A coded error the agent caused (bad input, a missing record, a
	// conflict, a size) is the same answer codedRefusal gives a resolver's
	// GraphQL error: something to act on, not a fault.
	var coded *apierr.Error
	if errors.As(err, &coded) {
		switch coded.Code {
		case apierr.CodeForbidden, apierr.CodeBadInput, apierr.CodeNotFound, apierr.CodeConflict, apierr.CodeTooLarge:
			return true
		}
	}
	return strings.HasPrefix(err.Error(), forbiddenPrefix)
}
