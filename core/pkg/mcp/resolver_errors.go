package mcp

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Builds and endpoints are validated against a factory's or a channel's
// schema, and a value that does not fit comes back as a coded GraphQL error
// whose extensions.problems say where, by place ("values.url",
// "connections[0].settings.host"). Left in that shape the model reads "failed
// to create build: the build does not fit the factory's build schema" and has
// to guess which of twenty keys was wrong; these turn it into a refusal that
// lists them.

// codedRefusal turns a resolver's coded error into a refusal the model can
// act on, and says whether the error was one: what is not coded is a fault,
// and stays an error.
func codedRefusal(err error) (error, bool) {
	var gErr *gqlerror.Error
	if !errors.As(err, &gErr) {
		return nil, false
	}
	code, _ := gErr.Extensions["code"].(string)
	problems := problemLines(gErr.Extensions["problems"])
	switch code {
	case apierr.CodeBadInput:
		if len(problems) > 0 {
			return refuse("%s: %s", gErr.Message, strings.Join(problems, "; ")), true
		}
		return refuse("%s", gErr.Message), true
	case apierr.CodeNotFound:
		return refuseNotFound("not found: %s", gErr.Message), true
	case apierr.CodeConflict:
		// What the caller read is stale: the way forward is to read again.
		return refuse("%s; read it again and retry", gErr.Message), true
	case apierr.CodeForbidden:
		return refuse("forbidden: %s", gErr.Message), true
	}
	return nil, false
}

// toolError is how a tool reports a resolver's failure: a coded one as the
// refusal it is, anything else as a fault named for what was being done.
func toolError(what string, err error) error {
	if refusal, ok := codedRefusal(err); ok {
		return refusal
	}
	return fmt.Errorf("%s: %w", what, err)
}

// problemLines renders extensions.problems, the way the resolvers build it
// (resolver.problemList): a message, with the place it is about in front. A
// strategy's params come as a message by key instead (operation_file_resolver).
func problemLines(v any) []string {
	if byKey, ok := v.(map[string]string); ok {
		out := make([]string, 0, len(byKey))
		for _, k := range slices.Sorted(maps.Keys(byKey)) {
			out = append(out, k+": "+byKey[k])
		}
		return out
	}
	items, ok := v.([]map[string]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		message, _ := item["message"].(string)
		if key, _ := item["key"].(string); key != "" {
			message = key + ": " + message
		}
		if message != "" {
			out = append(out, message)
		}
	}
	return out
}

// buildStates are the states a build can be in, as find_builds and
// delete_build take them.
var buildStates = []string{"QUEUED", "BUILDING", "SUCCEEDED", "FAILED", "CANCELLED"}

// checkBuildStates refuses a state the list does not know, naming the ones it
// does: a filter typed from memory ("done") would otherwise match nothing,
// and read as "there are none".
func checkBuildStates(states []string) error {
	for _, s := range states {
		if !containsFold(buildStates, s) {
			return refuse("%q is not a build state; one of: %s", s, strings.Join(buildStates, ", "))
		}
	}
	return nil
}

func containsFold(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(s, v) {
			return true
		}
	}
	return false
}

// listFilter is a filter argument as the resolver takes it: nil for none,
// since GraphQL's empty list and null can mean different things to a filter.
func listFilter(v []string) []string {
	if len(v) == 0 {
		return nil
	}
	return v
}

// valuesOf reads a record's free-form values (a JSON object in the model).
func valuesOf(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

// actorName is who made a record as a line shows them: their name, their id
// when the record kept none.
func actorName(a *model.ModuleActor) string {
	if a == nil {
		return ""
	}
	if name := deref(a.Name); name != "" {
		return name
	}
	return a.ID
}
