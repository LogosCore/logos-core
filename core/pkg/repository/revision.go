package repository

import (
	"context"
	"time"

	"github.com/logoscore/logos-core/core/pkg/apierr"
	"go.mongodb.org/mongo-driver/bson"
)

// revised is an update (operators, not a pipeline) that also counts the
// row's rev and stamps its updateAt: the rows a client keeps live (hosts,
// hashes, credentials, tasks) carry both, so of two copies of a row the
// client keeps the one with the higher rev, whichever comes last (a
// mutation's answer after the live updates it raced).
func revised(update bson.M) bson.M {
	out := make(bson.M, len(update)+2)
	for k, v := range update {
		out[k] = v
	}
	set := bson.M{"updateAt": time.Now().UTC()}
	if have, ok := update["$set"].(bson.M); ok {
		for k, v := range have {
			set[k] = v
		}
	}
	out["$set"] = set
	inc := bson.M{"rev": 1}
	if have, ok := update["$inc"].(bson.M); ok {
		for k, v := range have {
			inc[k] = v
		}
	}
	out["$inc"] = inc
	return out
}

// Expected revisions: an update that names the rev it read (the API's
// expectedRev) writes only a row still at that rev, else is a CONFLICT,
// rather than overwriting what another client wrote meanwhile.

type expectedRevKey struct{}

// WithExpectedRev makes the revised updates of ctx (hosts, credentials,
// hashes, tasks) write only a row at rev.
func WithExpectedRev(ctx context.Context, rev int64) context.Context {
	return context.WithValue(ctx, expectedRevKey{}, rev)
}

// revFilter is filter with the expected rev of ctx, when it has one (a row
// written before revs counts as 0).
func revFilter(ctx context.Context, filter bson.M) bson.M {
	rev, ok := ctx.Value(expectedRevKey{}).(int64)
	if !ok {
		return filter
	}
	out := make(bson.M, len(filter)+1)
	for k, v := range filter {
		out[k] = v
	}
	if rev == 0 {
		out["$or"] = bson.A{bson.M{"rev": 0}, bson.M{"rev": bson.M{"$exists": false}}}
	} else {
		out["rev"] = rev
	}
	return out
}

// revMiss is err, or a CONFLICT when ctx expected a rev and no row at it
// matched.
func revMiss(ctx context.Context, err error) error {
	if rev, ok := ctx.Value(expectedRevKey{}).(int64); ok && IsNotFound(err) {
		return apierr.Conflict("it changed since rev %d: read it again", rev)
	}
	return err
}
