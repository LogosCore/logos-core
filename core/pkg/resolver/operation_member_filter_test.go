package resolver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// operations(member: true) lists only the caller's operations, an app
// admin's included: the agent form offers what a key can reach, and an
// agent never takes its owner's admin rights. Without it an admin is still
// shown every operation, and a member alone theirs whatever it says.
func TestOperationsMemberFilter(t *testing.T) {
	var seen []*uuid.UUID
	repo := &mockOpRepo{
		findWithCursorFn: func(_ context.Context, _ string, _ repository.OperationSort, _ *pagination.Cursor, _ int64, _ bool, memberID *uuid.UUID) ([]models.Operation, error) {
			seen = append(seen, memberID)
			return nil, nil
		},
		countFn: func(context.Context, string, *uuid.UUID) (int64, error) { return 0, nil },
	}
	r := NewOperationResolver(repo, nil)
	admin, user := uuid.New(), uuid.New()
	ctxOf := func(id uuid.UUID, roles ...string) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: id.String(), Roles: roles})
	}
	yes, no := true, false

	cases := []struct {
		name   string
		ctx    context.Context
		member *bool
		want   *uuid.UUID
	}{
		{"an admin, every operation", ctxOf(admin, "admin"), nil, nil},
		{"an admin, member: false", ctxOf(admin, "admin"), &no, nil},
		{"an admin, member: true", ctxOf(admin, "admin"), &yes, &admin},
		{"a user, theirs", ctxOf(user, "user"), nil, &user},
		{"a user, member: true", ctxOf(user, "user"), &yes, &user},
	}
	for _, c := range cases {
		seen = nil
		if _, err := r.Operations(c.ctx, nil, nil, nil, nil, nil, nil, nil, c.member); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(seen) != 1 {
			t.Fatalf("%s: %d reads", c.name, len(seen))
		}
		got := seen[0]
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: filtered by %v, want %v", c.name, got, c.want)
		}
	}
}
