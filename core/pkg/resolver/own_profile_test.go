package resolver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"golang.org/x/crypto/bcrypt"
)

func strp(s string) *string { return &s }

// A person changes their password or username only with the password the
// account has now; a new password follows the rules; roles and active are
// not theirs to change (the input has neither).
func TestUpdateOwnProfileNeedsCurrentPassword(t *testing.T) {
	auth.SetPasswordCostForTest(t, bcrypt.MinCost)
	uid := uuid.New()
	hash, err := auth.HashPassword("the old password")
	if err != nil {
		t.Fatal(err)
	}
	var updates map[string]interface{}
	repo := &mockUserRepo{
		findByIDFn: func(context.Context, uuid.UUID) (models.User, error) {
			return models.User{UserID: uid, Username: "alice", Password: hash, Active: true}, nil
		},
		updateFn: func(_ context.Context, _ *models.User, u map[string]interface{}) error { updates = u; return nil },
	}
	r := NewUserResolver(repo, eventbus.NewNopEventBus(), nil, nil)
	ctx := newCallerCtx(uid, "user")

	if _, err := r.UpdateOwnProfile(ctx, model.UpdateOwnProfileInput{Password: strp("a brand new password"), CurrentPassword: "wrong"}); err == nil || updates != nil {
		t.Fatalf("a wrong current password: %v %v", err, updates)
	}
	if _, err := r.UpdateOwnProfile(ctx, model.UpdateOwnProfileInput{Username: strp("alice2"), CurrentPassword: ""}); err == nil || updates != nil {
		t.Fatalf("a username without the password: %v", err)
	}
	_, err = r.UpdateOwnProfile(ctx, model.UpdateOwnProfileInput{Password: strp("short"), CurrentPassword: "the old password"})
	if err == nil || !strings.Contains(err.Error(), "12 characters") || updates != nil {
		t.Fatalf("a short password: %v", err)
	}
	if _, err := r.UpdateOwnProfile(ctx, model.UpdateOwnProfileInput{Password: strp("a brand new password"), CurrentPassword: "the old password"}); err != nil {
		t.Fatal(err)
	}
	if h, _ := updates["password"].(string); !auth.PasswordMatches(h, "a brand new password") || len(updates) != 1 {
		t.Fatalf("stored %v", updates)
	}
}

func TestCheckPassword(t *testing.T) {
	for pw, ok := range map[string]bool{
		"short":                 false,
		"elevenchars":           false,
		"twelve chars":          true,
		"пароль пароль":         true, // 13 characters, 25 bytes
		strings.Repeat("x", 72): true,
		strings.Repeat("x", 73): false,
		strings.Repeat("ж", 37): false, // 74 bytes
	} {
		if got := auth.CheckPassword(pw) == nil; got != ok {
			t.Errorf("%q: %v, want %v", pw, got, ok)
		}
	}
}

// A key's settings: read-only, and an expiry in the future (ISO 8601).
func TestKeySettings(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	yes := true
	ro, at, err := keySettings(&model.APIKeyInput{ReadOnly: &yes, ExpiresAt: strp("2027-01-01T00:00:00+03:00")}, now)
	if err != nil || !ro || at == nil || !at.Equal(time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC)) || at.Location() != time.UTC {
		t.Fatalf("%v %v %v", ro, at, err)
	}
	if ro, at, err := keySettings(nil, now); err != nil || ro || at != nil {
		t.Fatalf("none: %v %v %v", ro, at, err)
	}
	for _, bad := range []string{"tomorrow", "2026-12-09T11:00:00Z", "2026-12-09T12:00:00Z"} {
		if _, _, err := keySettings(&model.APIKeyInput{ExpiresAt: strp(bad)}, now); err == nil {
			t.Errorf("%q taken", bad)
		}
	}
}
