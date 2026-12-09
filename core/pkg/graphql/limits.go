package graphql

import (
	"context"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// What one GraphQL operation may cost.
//
// A field costs one plus what is selected under it; a field that takes a
// page size (first, last or limit, its default when the query names none)
// costs one plus that many times what is selected under it, so a page of
// 500 rows of 30 fields is about 15,000 (the web app's costliest, the file
// browser's page of 500 entries, about 75,000). MaxComplexity stops a query
// that would fetch whole lists many levels deep; MaxDepth one nested past
// any real use. Both sit well above what the web app sends
// (TestWebAppQueriesWithinLimits measures every one of its documents at
// pages of 500, and keeps them within half).
const (
	MaxComplexity = 200_000
	MaxDepth      = 15
	// MaxBodyBytes is the most a GraphQL request's body may be.
	MaxBodyBytes = 32 << 20
)

// costedSchema is the executable schema with page-size-aware costs.
type costedSchema struct {
	graphql.ExecutableSchema
}

func (s costedSchema) Complexity(ctx context.Context, typeName, field string, child int, args map[string]any) (int, bool) {
	if c, ok := s.ExecutableSchema.Complexity(ctx, typeName, field, child, args); ok {
		return c, ok
	}
	if n := pageSize(args); n > 0 {
		return 1 + n*max(child, 1), true
	}
	return 0, false
}

// pageSize is the page size a field's arguments ask for, 0 for none.
func pageSize(args map[string]any) int {
	for _, k := range []string{"first", "last", "limit"} {
		switch v := args[k].(type) {
		case int:
			return min(max(v, 0), 1<<20)
		case int64:
			return int(min(max(v, 0), 1<<20))
		case *int:
			if v != nil {
				return min(max(*v, 0), 1<<20)
			}
		}
	}
	return 0
}

// depthLimit refuses an operation nested deeper than max fields.
type depthLimit struct{ max int }

var _ interface {
	graphql.HandlerExtension
	graphql.OperationContextMutator
} = depthLimit{}

func (depthLimit) ExtensionName() string                   { return "DepthLimit" }
func (depthLimit) Validate(graphql.ExecutableSchema) error { return nil }
func (d depthLimit) MutateOperationContext(_ context.Context, rc *graphql.OperationContext) *gqlerror.Error {
	if rc.Operation == nil {
		return nil
	}
	if depth := selectionDepth(rc.Operation.SelectionSet, rc.Doc.Fragments, 0); depth > d.max {
		return &gqlerror.Error{
			Message:    "the operation is nested too deep: " + strconv.Itoa(depth) + " fields, " + strconv.Itoa(d.max) + " at most",
			Extensions: map[string]any{"code": apierr.CodeBadInput},
		}
	}
	return nil
}

// selectionDepth is how many fields deep a selection set goes, fragments
// followed (a fragment that spreads itself again counts once).
func selectionDepth(set ast.SelectionSet, frags ast.FragmentDefinitionList, seen int) int {
	if seen > 64 {
		return seen
	}
	deepest := 0
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			deepest = max(deepest, 1+selectionDepth(s.SelectionSet, frags, seen+1))
		case *ast.InlineFragment:
			deepest = max(deepest, selectionDepth(s.SelectionSet, frags, seen+1))
		case *ast.FragmentSpread:
			if f := frags.ForName(s.Name); f != nil {
				deepest = max(deepest, selectionDepth(f.SelectionSet, frags, seen+1))
			}
		}
	}
	return deepest
}
