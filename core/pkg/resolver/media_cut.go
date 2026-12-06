package resolver

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/media"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// MediaCutter cuts a media stream's recording (media.Service).
type MediaCutter interface {
	Cut(ctx context.Context, taskID uuid.UUID) (int64, error)
}

// WithTaskMedia has the task resolver cut media streams' recordings.
func WithTaskMedia(r IMinionTaskResolver, cutter MediaCutter) IMinionTaskResolver {
	if tr, ok := r.(*minionTaskResolver); ok {
		tr.media = cutter
	}
	return r
}

// CutMediaRecording cuts a running media stream task's recording (docs:
// media_stream, The recording): the number of the one it records on in.
// For an operator of its session's operation.
func (r *minionTaskResolver) CutMediaRecording(ctx context.Context, taskID string) (int, error) {
	tid, err := uuid.Parse(taskID)
	if err != nil {
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return 0, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return 0, err
	}
	if _, err := r.session(ctx, t.SessionID.String(), models.OperationRoleOperator); err != nil {
		return 0, err
	}
	if r.media == nil {
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "core records no media streams")
	}
	n, err := r.media.Cut(ctx, tid)
	switch {
	case errors.Is(err, media.ErrNoStream):
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "the task streams nothing now: it is not a media stream, or not running")
	case errors.Is(err, media.ErrNotRecorded):
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "the stream is not recorded")
	case err != nil:
		return 0, err
	}
	return int(n), nil
}
