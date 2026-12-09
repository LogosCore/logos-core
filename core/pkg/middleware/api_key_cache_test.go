package middleware

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

type countingAPIKeys struct {
	repository.IAPIKeyRepository
	mu    sync.Mutex
	finds int
}

func (c *countingAPIKeys) FindByKeyID(ctx context.Context, keyID string) (models.APIKey, error) {
	c.mu.Lock()
	c.finds++
	c.mu.Unlock()
	return c.IAPIKeyRepository.FindByKeyID(ctx, keyID)
}

// userUpdates lets a test change a user through the repository interface.
type userUpdates struct{ *fakeUserRepo }

func (u userUpdates) Update(_ context.Context, user *models.User, updates map[string]interface{}) error {
	cur := u.users[user.UserID]
	if v, ok := updates["active"].(bool); ok {
		cur.Active = v
	}
	u.users[user.UserID] = cur
	return nil
}

// A key's (key, owner) is read once and then served from the cache; a
// change to the key (disabled) or to its owner (deactivated) evicts it, so
// the next request is refused at once, not after the TTL.
func TestAPIKeyAuthCache(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c := newMemCache()
	uid := uuid.New()
	raw, keyID, hash, _ := auth.GenerateAPIKey()
	inner := newFakeAPIKeyRepo()
	inner.put(models.APIKey{KeyID: keyID, UserID: uid, SecretHash: hash, Enabled: true})
	counting := &countingAPIKeys{IAPIKeyRepository: inner}
	keys := repository.NewAPIKeyRepositoryWithAuthCache(counting, c)
	userRepo := newFakeUserRepo()
	userRepo.put(models.User{UserID: uid, Username: "alice", Roles: []string{"user"}, Active: true})
	users := repository.NewUserRepositoryEvictingAPIKeys(userUpdates{userRepo}, keys, c)

	r := gin.New()
	r.Use(AuthN(stubJWTProvider{}, keys, newFakeAgentKeyRepo(), users, c, 0))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	for range 5 {
		if got := status(r, raw, http.MethodGet, "/x"); got != http.StatusOK {
			t.Fatalf("%d", got)
		}
	}
	if counting.finds != 1 {
		t.Fatalf("%d key lookups for 5 requests", counting.finds)
	}
	if got := status(r, raw[:len(raw)-1]+"x", http.MethodGet, "/x"); got != http.StatusUnauthorized {
		t.Fatalf("a wrong secret, cached key: %d", got)
	}
	if err := keys.SetEnabled(context.Background(), uid, false); err != nil {
		t.Fatal(err)
	}
	if got := status(r, raw, http.MethodGet, "/x"); got != http.StatusUnauthorized {
		t.Fatalf("disabled: %d", got)
	}
	_ = keys.SetEnabled(context.Background(), uid, true)
	if got := status(r, raw, http.MethodGet, "/x"); got != http.StatusOK {
		t.Fatalf("enabled again: %d", got)
	}
	u, _ := users.FindByID(context.Background(), uid)
	if err := users.Update(context.Background(), &u, map[string]interface{}{"active": false}); err != nil {
		t.Fatal(err)
	}
	if got := status(r, raw, http.MethodGet, "/x"); got != http.StatusUnauthorized {
		t.Fatalf("owner deactivated: %d", got)
	}
}
