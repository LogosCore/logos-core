package resolver

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
)

// countIfSelected runs a list's count only when the query selects its
// connection's totalCount: a count is a scan of everything the filter
// matches (a search's regex too), on every page a client reads. Outside a
// GraphQL field (MCP calls resolvers directly) it always counts.
func countIfSelected[T int | int64](ctx context.Context, count func() (T, error)) (T, error) {
	if skipCounts, _ := ctx.Value(noCountsKey{}).(bool); skipCounts {
		return 0, nil
	}
	if graphql.GetFieldContext(ctx) == nil || !graphql.HasOperationContext(ctx) {
		return count()
	}
	for _, f := range graphql.CollectFieldsCtx(ctx, nil) {
		if f.Name == "totalCount" {
			return count()
		}
	}
	return 0, nil
}

// selectsAny: the current field's selection names one of names (outside a
// GraphQL field, as for MCP: yes).
func selectsAny(ctx context.Context, names ...string) bool {
	if graphql.GetFieldContext(ctx) == nil || !graphql.HasOperationContext(ctx) {
		return true
	}
	for _, f := range graphql.CollectFieldsCtx(ctx, nil) {
		for _, n := range names {
			if f.Name == n {
				return true
			}
		}
	}
	return false
}

type noCountsKey struct{}

// WithoutCounts makes the lists read with ctx skip their totalCount (an
// export pages through a list and reads no total).
func WithoutCounts(ctx context.Context) context.Context {
	return context.WithValue(ctx, noCountsKey{}, true)
}
