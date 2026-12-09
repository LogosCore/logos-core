package resolver

import (
	"context"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

// fieldCtx is ctx inside the root field of query, as gqlgen runs it.
func fieldCtx(t *testing.T, query string) context.Context {
	t.Helper()
	schema := gqlparser.MustLoadSchema(&ast.Source{Input: `
		type Query { hosts: HostConnection! }
		type HostConnection { edges: [String!]! totalCount: Int! }`})
	doc, errs := gqlparser.LoadQueryWithRules(schema, query, nil)
	if errs != nil {
		t.Fatal(errs)
	}
	oc := &graphql.OperationContext{Doc: doc, Operation: doc.Operations[0], Variables: map[string]any{}}
	ctx := graphql.WithOperationContext(context.Background(), oc)
	root := doc.Operations[0].SelectionSet[0].(*ast.Field)
	return graphql.WithFieldContext(ctx, &graphql.FieldContext{Field: graphql.CollectedField{Field: root, Selections: root.SelectionSet}})
}

func TestCountIfSelected(t *testing.T) {
	counted := 0
	count := func() (int64, error) { counted++; return 7, nil }
	if n, _ := countIfSelected(fieldCtx(t, `{ hosts { edges } }`), count); n != 0 || counted != 0 {
		t.Fatalf("not selected: %d, counted %d", n, counted)
	}
	if n, _ := countIfSelected(fieldCtx(t, `{ hosts { edges totalCount } }`), count); n != 7 || counted != 1 {
		t.Fatalf("selected: %d", n)
	}
	if n, _ := countIfSelected(fieldCtx(t, `query { hosts { ...F } } fragment F on HostConnection { totalCount }`), count); n != 7 {
		t.Fatalf("in a fragment: %d", n)
	}
	if n, _ := countIfSelected(context.Background(), count); n != 7 {
		t.Fatalf("outside GraphQL (MCP): %d", n)
	}
}
