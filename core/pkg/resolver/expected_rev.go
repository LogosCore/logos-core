package resolver

import (
	"context"
	"time"

	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// expectRev applies an update's expectedRev: none, nothing to check; a row
// already past it, a CONFLICT now; else ctx makes the update write only a
// row still at it (another write landing between the read and the write is
// a CONFLICT there).
func expectRev(ctx context.Context, expected *int, have int64) (context.Context, error) {
	if expected == nil {
		return ctx, nil
	}
	if int64(*expected) != have {
		return ctx, apierr.Conflict("it is at rev %d, not %d: read it again", have, *expected)
	}
	return repository.WithExpectedRev(ctx, have), nil
}

type updatedSinceKey struct{}

// WithUpdatedSince carries a list's updatedSince argument (ISO 8601) to the
// list resolver; one that does not read is a BAD_USER_INPUT.
func WithUpdatedSince(ctx context.Context, since *string) (context.Context, error) {
	if since == nil || *since == "" {
		return ctx, nil
	}
	t, err := time.Parse(time.RFC3339Nano, *since)
	if err != nil {
		return ctx, apierr.BadInput("updatedSince is not an ISO 8601 time")
	}
	t = t.UTC()
	return context.WithValue(ctx, updatedSinceKey{}, &t), nil
}

// updatedSince is the list's updatedSince, nil for none.
func updatedSince(ctx context.Context) *time.Time {
	t, _ := ctx.Value(updatedSinceKey{}).(*time.Time)
	return t
}

// UpdatedSince is the updatedSince WithUpdatedSince carried, nil for none:
// for callers outside the package (MCP's tests) that check it was passed.
func UpdatedSince(ctx context.Context) *time.Time { return updatedSince(ctx) }
