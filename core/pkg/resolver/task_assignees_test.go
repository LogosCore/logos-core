package resolver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// A page of tasks resolves its assignees from the user memo the list
// warmed: no query per row. Order is the task's; a deleted user is left
// out; without a memo (a subscription) one query serves a task.
func TestAssigneesFromTheMemo(t *testing.T) {
	alice, bob, gone := uuid.New(), uuid.New(), uuid.New()
	finds := 0
	users := &mockUserRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.User, error) {
		finds++
		if id == gone {
			return models.User{}, repository.ErrNotFound
		}
		return models.User{UserID: id, Username: id.String()[:4]}, nil
	}}
	r := &taskResolver{userRepo: users}
	ctx := gqlctx.WithUserMemo(context.Background())
	tasks := []models.Task{{AssigneeIDs: []uuid.UUID{bob, alice}}, {AssigneeIDs: []uuid.UUID{alice, gone}}, {AssigneeIDs: []uuid.UUID{bob}}}
	if err := gqlctx.PreloadUsers(ctx, users, taskUserIDs(tasks)); err != nil {
		t.Fatal(err)
	}
	warmed := finds
	got, err := r.Assignees(ctx, &tasks[0])
	if err != nil || len(got) != 2 || got[0].UserID != bob || got[1].UserID != alice {
		t.Fatalf("first: %v %v", got, err)
	}
	if got, _ := r.Assignees(ctx, &tasks[2]); len(got) != 1 {
		t.Fatalf("third: %v", got)
	}
	if finds != warmed {
		t.Fatalf("%d lookups after the list warmed the memo", finds-warmed)
	}
	if got, err := r.Assignees(ctx, &tasks[1]); err != nil || len(got) != 1 || got[0].UserID != alice {
		t.Fatalf("with a deleted user: %v %v", got, err)
	}
	if got, err := r.Assignees(context.Background(), &tasks[0]); err != nil || len(got) != 2 {
		t.Fatalf("without a memo: %v %v", got, err)
	}
}
