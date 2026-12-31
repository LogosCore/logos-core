package graphql

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/complexity"
	"github.com/logoscore/logos-core/core/pkg/graphql/generated"
	gqlresolver "github.com/logoscore/logos-core/core/pkg/graphql/resolver"
	"github.com/vektah/gqlparser/v2"
)

// webAppDocuments are the web app's GraphQL sources, as its codegen lists
// them (frontend/src/graphql/gql/gql.ts): operations and fragments.
func webAppDocuments(t *testing.T) (ops []string, frags map[string]string) {
	t.Helper()
	b, err := os.ReadFile("../../../frontend/src/graphql/gql/gql.ts")
	if err != nil {
		t.Skipf("no web app beside core: %v", err)
	}
	src := string(b)
	src = src[strings.Index(src, "const documents"):]
	frags = map[string]string{}
	key := regexp.MustCompile(`(?m)^\s+("(?:[^"\\]|\\.)*"): types\.`)
	fragName := regexp.MustCompile(`^\s*fragment\s+(\w+)`)
	for _, m := range key.FindAllStringSubmatch(src, -1) {
		var text string
		if err := json.Unmarshal([]byte(m[1]), &text); err != nil {
			t.Fatal(err)
		}
		if f := fragName.FindStringSubmatch(text); f != nil {
			frags[f[1]] = text
		} else {
			ops = append(ops, text)
		}
	}
	return ops, frags
}

// withFragments is an operation's text with the fragments it spreads,
// those they spread too.
func withFragments(op string, frags map[string]string) string {
	spread := regexp.MustCompile(`\.\.\.\s*(\w+)`)
	have := map[string]bool{}
	out := op
	queue := []string{op}
	for len(queue) > 0 {
		text := queue[0]
		queue = queue[1:]
		for _, m := range spread.FindAllStringSubmatch(text, -1) {
			if f, ok := frags[m[1]]; ok && !have[m[1]] {
				have[m[1]] = true
				out += "\n" + f
				queue = append(queue, f)
			}
		}
	}
	return out
}

// Every query, mutation and subscription the web app sends is within the
// limits, at pages of 500 (the most a page holds), with room to spare.
func TestWebAppQueriesWithinLimits(t *testing.T) {
	ops, frags := webAppDocuments(t)
	if len(ops) < 100 {
		t.Fatalf("read %d operations: the codegen file changed its form", len(ops))
	}
	es := costedSchema{generated.NewExecutableSchema(generated.Config{Resolvers: &gqlresolver.Resolver{}})}
	worstCost, worstDepth, worstName := 0, 0, ""
	for _, op := range ops {
		doc, err := gqlparser.LoadQueryWithRules(es.Schema(), withFragments(op, frags), nil)
		if err != nil {
			t.Fatalf("%v\n%s", err, op)
		}
		for _, o := range doc.Operations {
			vars := map[string]any{}
			for _, v := range o.VariableDefinitions {
				switch v.Variable {
				case "first", "last", "limit":
					vars[v.Variable] = 500
				}
			}
			cost := complexity.Calculate(context.Background(), es, o, vars)
			depth := selectionDepth(o.SelectionSet, doc.Fragments, 0)
			if cost > worstCost {
				worstCost, worstName = cost, o.Name
			}
			worstDepth = max(worstDepth, depth)
			if cost > MaxComplexity/2 || depth > MaxDepth-3 {
				t.Errorf("%s: cost %d, depth %d: too near the limits (%d, %d)", o.Name, cost, depth, MaxComplexity, MaxDepth)
			}
		}
	}
	t.Logf("%d operations; the costliest %s at %d; the deepest %d fields", len(ops), worstName, worstCost, worstDepth)
}

// A page of a list is what it costs: a request for 500 rows of ten fields
// costs ten times one for 50.
func TestPageSizeCosts(t *testing.T) {
	es := costedSchema{generated.NewExecutableSchema(generated.Config{Resolvers: &gqlresolver.Resolver{}})}
	cost := func(n int) int {
		doc, err := gqlparser.LoadQueryWithRules(es.Schema(), `query($n: Int) { machines(operationId: "x", first: $n) { edges { node { id hostname os description } } } }`, nil)
		if err != nil {
			t.Fatal(err)
		}
		return complexity.Calculate(context.Background(), es, doc.Operations[0], map[string]any{"n": n})
	}
	if small, big := cost(50), cost(500); big < 9*small || big > 11*small {
		t.Fatalf("50 rows %d, 500 rows %d", small, big)
	}
	deep := `{ me { id } }`
	doc, _ := gqlparser.LoadQueryWithRules(es.Schema(), deep, nil)
	if d := selectionDepth(doc.Operations[0].SelectionSet, doc.Fragments, 0); d != 2 {
		t.Fatalf("depth of %s: %d", deep, d)
	}
}
