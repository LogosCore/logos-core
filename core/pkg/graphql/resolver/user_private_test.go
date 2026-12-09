package resolver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// A user's preferences reach that user alone: another reader, an admin
// too, gets them empty.
func TestUserPrivateFields(t *testing.T) {
	u := &models.User{UserID: uuid.New(), HiddenIdentities: []string{"root"}, CompletedGuides: []string{"intro"},
		SkillUpdateSnoozedVersion: 3, SkillDownload: &models.SkillDownload{Version: 2}}
	r := &userResolver{&Resolver{}}
	self := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: u.UserID.String()})
	admin := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: uuid.NewString(), Roles: []string{"admin"}})
	if h, _ := r.HiddenIdentities(self, u); len(h) != 1 {
		t.Fatal("own hidden identities")
	}
	if g, _ := r.CompletedGuides(self, u); len(g) != 1 {
		t.Fatal("own guides")
	}
	h, _ := r.HiddenIdentities(admin, u)
	g, _ := r.CompletedGuides(admin, u)
	v, _ := r.SkillDownloadedVersion(admin, u)
	s, _ := r.SkillUpdateSnoozedVersion(admin, u)
	if len(h) != 0 || len(g) != 0 || v != nil || s != nil {
		t.Fatalf("another reader sees %v %v %v %v", h, g, v, s)
	}
}
