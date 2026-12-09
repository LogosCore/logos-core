// Package scalars holds the GraphQL schema's custom scalars.
package scalars

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/99designs/gqlgen/graphql"
)

// DateTime is a point in time, written RFC 3339 in UTC ("Z"), to the
// precision it was kept with (a cursor read back from one matches).
// Resolvers keep producing strings; the scalar normalizes them on the way
// out, and refuses an input that is no RFC 3339 time.

// MarshalDateTime writes s as RFC 3339 UTC; a value that does not read as
// a time goes as it is (an old row's text is shown, not dropped).
func MarshalDateTime(s string) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		_, _ = io.WriteString(w, strconv.Quote(Normalize(s)))
	})
}

// UnmarshalDateTime reads an input DateTime: an RFC 3339 time (any offset),
// given back in UTC; "" is none (what clears a time where one can be).
func UnmarshalDateTime(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("a DateTime is an RFC 3339 string")
	}
	if s == "" {
		return "", nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", fmt.Errorf("%q is not an RFC 3339 time (2026-12-09T14:30:00Z)", s)
	}
	return t.UTC().Format(time.RFC3339Nano), nil
}

// Normalize is s in UTC when it reads as an RFC 3339 time, else s.
func Normalize(s string) string {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return s
	}
	return t.UTC().Format(time.RFC3339Nano)
}
