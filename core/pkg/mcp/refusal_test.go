package mcp

import (
	"errors"
	"fmt"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/apierr"
)

// A refusal of operation access is a refusal wherever it is wrapped. Tools
// wrap what a resolver returns ("failed to update host: forbidden: …"), and
// the prefix match alone filed those as faults, in the audit row and the
// HTTP status.
func TestIsRefusal_Wrapped(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"a tool's refusal", refuse("no"), true},
		{"authorization's", apierr.Forbidden("not a member of this operation"), true},
		{"authorization's, wrapped", fmt.Errorf("failed to update host: %w", apierr.Forbidden("not a member")), true},
		{"a coded forbidden", fmt.Errorf("x: %w", apierr.New(apierr.CodeForbidden, "no")), true},
		{"a coded bad input, wrapped", fmt.Errorf("failed: %w", apierr.New(apierr.CodeBadInput, "name is required")), true},
		{"a coded not found", apierr.New(apierr.CodeNotFound, "no such build"), true},
		{"a fault", errors.New("connection refused"), false},
		{"a coded fault", apierr.Internal("broke", errors.New("db")), false},
	}
	for _, c := range cases {
		if got := isRefusal(c.err); got != c.want {
			t.Errorf("%s: isRefusal = %v, want %v", c.name, got, c.want)
		}
	}
}
