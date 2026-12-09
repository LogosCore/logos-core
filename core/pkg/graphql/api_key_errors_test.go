package graphql

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	gqlresolver "github.com/logoscore/logos-core/core/pkg/graphql/resolver"
	"github.com/qiniu/qmgo"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/mongo"
)

func opCtx(auth gqlctx.AuthInfo, op ast.Operation) context.Context {
	ctx := gqlctx.WithAuthInfo(context.Background(), auth)
	return graphql.WithOperationContext(ctx, &graphql.OperationContext{Operation: &ast.OperationDefinition{Operation: op}})
}

// A read-only key's mutation is refused, FORBIDDEN; its queries and
// subscriptions are not, nor a mutation with any other key or a session.
func TestReadOnlyKeyRunsNoMutation(t *testing.T) {
	ro := gqlctx.AuthInfo{UserID: "u", APIKey: &gqlctx.APIKeyInfo{ReadOnly: true}}
	rw := gqlctx.AuthInfo{UserID: "u", APIKey: &gqlctx.APIKeyInfo{}}
	session := gqlctx.AuthInfo{UserID: "u"}
	r := readOnlyRefusal(opCtx(ro, ast.Mutation))
	if r == nil || r.Errors[0].Extensions["code"] != apierr.CodeForbidden {
		t.Fatalf("a read-only key's mutation: %+v", r)
	}
	for name, ctx := range map[string]context.Context{
		"read-only query":        opCtx(ro, ast.Query),
		"read-only subscription": opCtx(ro, ast.Subscription),
		"key mutation":           opCtx(rw, ast.Mutation),
		"session mutation":       opCtx(session, ast.Mutation),
	} {
		if readOnlyRefusal(ctx) != nil {
			t.Errorf("%s refused", name)
		}
	}
}

// @sessionOnly refuses an API key, FORBIDDEN, and lets a session through.
func TestSessionOnly(t *testing.T) {
	called := false
	next := func(context.Context) (any, error) { called = true; return "ok", nil }
	key := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: "u", APIKey: &gqlctx.APIKeyInfo{}})
	_, err := gqlresolver.SessionOnly(key, nil, next)
	if err == nil || called || !errorsCode(err, apierr.CodeForbidden) {
		t.Fatalf("a key: %v, called %v", err, called)
	}
	session := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: "u"})
	if v, err := gqlresolver.SessionOnly(session, nil, next); err != nil || v != "ok" {
		t.Fatalf("a session: %v %v", v, err)
	}
}

func errorsCode(err error, code string) bool {
	gerr := presentError(context.Background(), err)
	return gerr.Extensions["code"] == code
}

// Every error a client gets has a code; a missing row's message loses the
// driver's words, a failure below the API shows none of its own.
func TestPresentErrorCodes(t *testing.T) {
	for _, c := range []struct {
		err       error
		code, msg string
	}{
		{apierr.BadInput("expiresAt is not in the future"), apierr.CodeBadInput, "expiresAt is not in the future"},
		{apierr.Conflict("stale"), apierr.CodeConflict, "stale"},
		{fmt.Errorf("host not found: %w", qmgo.ErrNoSuchDocuments), apierr.CodeNotFound, "host not found"},
		{fmt.Errorf("credential not found: %w", mongo.ErrNoDocuments), apierr.CodeNotFound, "credential not found"},
		{fmt.Errorf("forbidden: not a member of this operation"), apierr.CodeForbidden, "forbidden: not a member of this operation"},
		{apierr.Forbidden("the current password is not right"), apierr.CodeForbidden, "forbidden: the current password is not right"},
		{fmt.Errorf("username 'bob' already exists"), apierr.CodeBadInput, "username 'bob' already exists"},
		{fmt.Errorf("failed to update user: %w", errors.New("socket closed")), apierr.CodeInternal, "internal error ("},
		{fmt.Errorf("load: %w", context.DeadlineExceeded), apierr.CodeInternal, "internal error ("},
	} {
		g := presentError(context.Background(), c.err)
		if g.Extensions["code"] != c.code || len(g.Message) < len(c.msg) || g.Message[:len(c.msg)] != c.msg {
			t.Errorf("%v: %q %v, want %q %s", c.err, g.Message, g.Extensions["code"], c.msg, c.code)
		}
	}
	// One that has a code keeps it and its message.
	g := presentError(context.Background(), &gqlerrorWithCode)
	if g.Extensions["code"] != "GRAPHQL_VALIDATION_FAILED" || g.Message != "bad query" {
		t.Errorf("kept: %+v", g)
	}
}

var gqlerrorWithCode = gqlerror.Error{Message: "bad query", Extensions: map[string]any{"code": "GRAPHQL_VALIDATION_FAILED"}}
