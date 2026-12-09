package resolver

import (
	"context"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"go.uber.org/zap"
)

// What one bulk call takes at most (bulk.graphql).
const (
	maxBulkItems = 500
	maxBulkQueue = 200
)

// bulkDo runs do for each of n items, in order, past the ones that fail:
// what they made, and each failure by its index and code. More than max
// items fails the call.
func bulkDo[T any](ctx context.Context, n, most int, do func(i int) (T, error)) ([]T, []*model.BulkError, error) {
	if n > most {
		return nil, nil, apierr.BadInput("%d items at most a call, not %d", most, n)
	}
	out := make([]T, 0, n)
	errs := []*model.BulkError{}
	for i := range n {
		v, err := do(i)
		if err != nil {
			errs = append(errs, bulkError(ctx, i, err))
			continue
		}
		out = append(out, v)
	}
	return out, errs, nil
}

// bulkError is an item's failure as the API says it: its code, and its
// message (a failure below the API logged, its message generic).
func bulkError(ctx context.Context, i int, err error) *model.BulkError {
	code, msg, internal := apierr.Classify(err)
	if internal {
		id := uuid.NewString()[:8]
		logger.From(ctx).Error("bulk: internal error", zap.String("error_id", id), zap.Int("index", i), zap.Error(err))
		msg = fmt.Sprintf("%s (%s)", msg, id)
	}
	return &model.BulkError{Index: i, Code: code, Message: msg}
}

// bulkDelete deletes each id as deleteOne would: how many went.
func bulkDelete(ctx context.Context, ids []string, deleteOne func(context.Context, string) (bool, error)) (*model.BulkDeleted, error) {
	done, errs, err := bulkDo(ctx, len(ids), maxBulkItems, func(i int) (bool, error) {
		ok, err := deleteOne(ctx, ids[i])
		if err == nil && !ok {
			err = apierr.NotFound("no such record")
		}
		return ok, err
	})
	if err != nil {
		return nil, err
	}
	return &model.BulkDeleted{Deleted: len(done), Errors: errs}, nil
}

// offsetCursor reads an after that is an offset (a list paged by offset
// behind its cursor: wiki search, a page's history, a file's strings).
func offsetCursor(after *string) (*int, error) {
	if after == nil || *after == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(*after)
	if err != nil || n < 0 {
		return nil, apierr.BadInput("invalid cursor")
	}
	return &n, nil
}

// descending reads a sortDirection as the lists that take a desc flag do.
func descending(d *model.SortDirection) *bool {
	desc := d != nil && *d == model.SortDirectionDesc
	return &desc
}
