package resolver

import (
	"context"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// isCaller: the user is the one asking. A user's own preferences (hidden
// identities, guides done, the skill they downloaded) are theirs alone:
// anyone else reading the user (a member list, an assignee, a creator)
// gets them empty.
func isCaller(ctx context.Context, u *models.User) bool {
	return gqlctx.AuthFromContext(ctx).UserID == u.UserID.String()
}
