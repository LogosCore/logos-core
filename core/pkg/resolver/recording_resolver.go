package resolver

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// The recordings as the web app lists them (docs:
// contracts/tunnel-fronts.md, Recordings): a desktop or terminal
// task's, a page at a time, the latest first; one deleted by an operator. Their
// files: GET /api/v1/recordings/{id} (controller).

const (
	defaultRecordingPage = 50
	maxRecordingPage     = 200
)

// TaskRecordings reads and deletes the recordings
// (recordings.Service).
type TaskRecordings interface {
	List(ctx context.Context, taskID uuid.UUID, before, limit int64) ([]models.Recording, error)
	Count(ctx context.Context, taskID uuid.UUID) (int64, error)
	ListInOperation(ctx context.Context, q repository.RecordingQuery, limit int64) ([]models.Recording, error)
	CountInOperation(ctx context.Context, q repository.RecordingQuery) (int64, error)
	Recording(ctx context.Context, id uuid.UUID) (*models.Recording, error)
	Delete(ctx context.Context, id uuid.UUID) (*models.Recording, error)
}

// Recordings is a page of a desktop or terminal task's recordings, the latest
// first, for a viewer of its session's operation.
func (r *minionTaskResolver) Recordings(ctx context.Context, taskID string, last *int, before *string) (*model.RecordingPage, error) {
	tid, err := uuid.Parse(taskID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return nil, err
	}
	if _, err := r.session(ctx, t.SessionID.String(), models.OperationRoleViewer); err != nil {
		return nil, err
	}
	page := &model.RecordingPage{Nodes: []*model.Recording{}, PageInfo: backwardPage(nil)}
	if r.recordings == nil {
		return page, nil
	}
	limit := defaultRecordingPage
	if last != nil {
		limit = min(max(*last, 1), maxRecordingPage)
	}
	var from int64
	if before != nil && *before != "" {
		if from, err = strconv.ParseInt(*before, 10, 64); err != nil || from <= 0 {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid cursor")
		}
	}
	total, err := r.recordings.Count(ctx, tid)
	if err != nil {
		return nil, fmt.Errorf("count the task's recordings: %w", err)
	}
	page.TotalCount = int(total)
	recs, err := r.recordings.List(ctx, tid, from, int64(limit)+1)
	if err != nil {
		return nil, fmt.Errorf("the task's recordings: %w", err)
	}
	if len(recs) > limit {
		recs = recs[:limit]
		next := strconv.FormatInt(recs[len(recs)-1].Number, 10)
		page.PageInfo = backwardPage(&next)
	}
	for i := range recs {
		page.Nodes = append(page.Nodes, recordingModel(&recs[i]))
	}
	return page, nil
}

// DeleteRecording deletes a recording that ended, its file with it,
// for an operator of its session's operation.
func (r *minionTaskResolver) DeleteRecording(ctx context.Context, id string) (bool, error) {
	rid, err := uuid.Parse(id)
	if err != nil {
		return false, moduleGQLError(ctx, errCodeBadUserInput, "invalid recording ID")
	}
	if r.recordings == nil {
		return false, moduleGQLError(ctx, errCodeNotFound, "recording not found")
	}
	rec, err := r.recordings.Recording(ctx, rid)
	if err != nil {
		if repository.IsNotFound(err) {
			return false, moduleGQLError(ctx, errCodeNotFound, "recording not found")
		}
		return false, err
	}
	if _, err := r.session(ctx, rec.SessionID.String(), models.OperationRoleOperator); err != nil {
		return false, err
	}
	if _, err := r.recordings.Delete(ctx, rid); err != nil {
		switch {
		case errors.Is(err, recordings.ErrRecording):
			return false, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		case repository.IsNotFound(err):
			return false, moduleGQLError(ctx, errCodeNotFound, "recording not found")
		}
		return false, fmt.Errorf("delete the recording: %w", err)
	}
	return true, nil
}

// recordingModel is a recording as GraphQL.
func recordingModel(rec *models.Recording) *model.Recording {
	m := &model.Recording{ID: rec.RecordingID.String(), TaskID: rec.TaskID.String(), SessionID: rec.SessionID.String(), Machine: optional(rec.Machine), Number: int(rec.Number), Front: rec.Front,
		Format: rec.FileFormat(), Username: rec.Username, Client: rec.Client, Stream: int(rec.Stream), Width: rec.Width, Height: rec.Height, Keys: rec.Keys, State: rec.State,
		StartedAt: rec.StartedAt.UTC().Format(time.RFC3339Nano), EndedAt: taskTime(rec.EndedAt), DurationMs: int(rec.DurationMs),
		Size: int(rec.Size), Lost: int(rec.Lost), End: strPtr(rec.End), Msg: strPtr(rec.Msg),
		Video: strPtr(rec.Video), VideoError: strPtr(rec.VideoError), CleanedAt: taskTime(rec.CleanedAt),
		Path: "/recordings/" + rec.RecordingID.String()}
	if rec.VideoSize > 0 {
		n := int(rec.VideoSize)
		m.VideoSize = &n
	}
	if rec.UserID != uuid.Nil {
		id := rec.UserID.String()
		m.UserID = &id
	}
	if m.Client == "" && rec.Username != "" {
		// A desktop's recorded before recordings said their client.
		m.Client = "web: " + rec.Username
	}
	if len(rec.Settings) > 0 {
		m.Settings = map[string]any(rec.Settings)
	}
	m.Tracks = make([]*model.RecordingTrack, 0, len(rec.Tracks))
	for _, t := range rec.Tracks {
		m.Tracks = append(m.Tracks, &model.RecordingTrack{ID: int(min(t.ID, 1<<31)), Kind: t.Kind, Codec: t.Codec, Label: t.Label,
			Width: int(min(t.Width, 1<<31)), Height: int(min(t.Height, 1<<31)), Rate: int(min(t.Rate, 1<<31)), Channels: int(min(t.Channels, 1<<31))})
	}
	return m
}

// OperationRecordings is a page of an operation's recordings, the latest
// first, for a viewer of it: a machine's, a session's, a front's, those
// started at or after since. Its cursor is the page's last: its start and id.
func (r *minionTaskResolver) OperationRecordings(ctx context.Context, operationID string, machine, sessionID, front, since *string,
	last *int, before *string) (*model.RecordingPage, error) {
	op, err := uuid.Parse(operationID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, op)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeNotFound, "operation not found")
	}
	if err := authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	page := &model.RecordingPage{Nodes: []*model.Recording{}, PageInfo: backwardPage(nil)}
	if r.recordings == nil {
		return page, nil
	}
	q := repository.RecordingQuery{OperationID: op, Machine: optional(strings.TrimSpace(deref(machine))), Front: strings.TrimSpace(deref(front))}
	if sessionID != nil && *sessionID != "" {
		sid, err := uuid.Parse(*sessionID)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
		}
		q.SessionID = &sid
	}
	if since != nil && *since != "" {
		t, err := time.Parse(time.RFC3339Nano, *since)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "since: a date and time, RFC 3339")
		}
		t = t.UTC()
		q.Since = &t
	}
	if before != nil && *before != "" {
		at, id, ok := strings.Cut(*before, "_")
		nanos, err := strconv.ParseInt(at, 10, 64)
		rid, idErr := uuid.Parse(id)
		if !ok || err != nil || idErr != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid cursor")
		}
		t := time.Unix(0, nanos).UTC()
		q.AfterAt, q.AfterID = &t, rid
	}
	limit := defaultRecordingPage
	if last != nil {
		limit = min(max(*last, 1), maxRecordingPage)
	}
	total, err := r.recordings.CountInOperation(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("count the operation's recordings: %w", err)
	}
	page.TotalCount = int(total)
	recs, err := r.recordings.ListInOperation(ctx, q, int64(limit)+1)
	if err != nil {
		return nil, fmt.Errorf("the operation's recordings: %w", err)
	}
	if len(recs) > limit {
		recs = recs[:limit]
		end := recs[len(recs)-1]
		next := strconv.FormatInt(end.StartedAt.UnixNano(), 10) + "_" + end.RecordingID.String()
		page.PageInfo = backwardPage(&next)
	}
	for i := range recs {
		page.Nodes = append(page.Nodes, recordingModel(&recs[i]))
	}
	return page, nil
}
