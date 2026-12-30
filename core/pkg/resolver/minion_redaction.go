package resolver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

const maxDeletionReasonRunes = 500

type taskFilesPurger interface {
	PurgeTaskFiles(ctx context.Context, taskID uuid.UUID) ([]uuid.UUID, error)
}

var _ taskFilesPurger = (*minionfiles.Service)(nil)

func validateDeletionReason(ctx context.Context, reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return "", moduleGQLError(ctx, errCodeBadUserInput, "reason is required")
	}
	if utf8.RuneCountInString(trimmed) > maxDeletionReasonRunes {
		return "", moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("reason must be at most %d characters", maxDeletionReasonRunes))
	}
	return trimmed, nil
}

// requireHumanOperationAdmin verifies that the caller is a human user (never an
// AI agent key or factory task token) who holds either the Logos app-level
// "admin" role or the "admin" role in operationID.
func (r *minionTaskResolver) requireHumanOperationAdmin(ctx context.Context, operationID uuid.UUID) (uuid.UUID, error) {
	auth := gqlctx.AuthFromContext(ctx)
	if auth.Agent != nil || auth.FactoryTask != nil {
		return uuid.Nil, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil || callerUID == uuid.Nil {
		return uuid.Nil, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	var op models.Operation
	if models.IsPublicOperation(operationID) {
		op = models.Operation{OperationID: models.PublicOperationID}
	} else {
		op, err = gqlctx.LoadOperation(ctx, r.operationRepo, operationID)
		if err != nil {
			if repository.IsNotFound(err) {
				return uuid.Nil, moduleGQLError(ctx, errCodeNotFound, "operation not found")
			}
			return uuid.Nil, fmt.Errorf("operation not found: %w", err)
		}
	}
	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleAdmin); err != nil {
		return uuid.Nil, err
	}
	return callerUID, nil
}

// DeleteMinionTaskResult permanently deletes an ended task's result (its parts,
// inline data, event sequence rows, owned files/screenshots and recordings)
// while keeping the task record itself and recording who deleted the result,
// when and why, both on the task and on the operation timeline.
func (r *minionTaskResolver) DeleteMinionTaskResult(ctx context.Context, id, reason string) (*model.MinionTask, error) {
	tid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid task ID")
	}
	trimmedReason, err := validateDeletionReason(ctx, reason)
	if err != nil {
		return nil, err
	}
	t, err := r.tasks.FindByTaskID(ctx, tid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "task not found")
		}
		return nil, err
	}
	callerUID, err := r.requireHumanOperationAdmin(ctx, t.OperationID)
	if err != nil {
		return nil, err
	}
	if !t.Finished() {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "only an ended task's result can be deleted")
	}
	if t.ResultDeletedAt != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's result was already deleted")
	}

	var recs []models.Recording
	if r.recordings != nil {
		recs, err = r.recordings.List(ctx, tid, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("list task recordings: %w", err)
		}
		for _, rec := range recs {
			if rec.State == models.RecordingStateRecording {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, recordings.ErrRecording.Error())
			}
		}
	}

	deletedRecordings := 0
	for _, rec := range recs {
		if _, rerr := r.recordings.Delete(ctx, rec.RecordingID); rerr != nil && !repository.IsNotFound(rerr) {
			if errors.Is(rerr, recordings.ErrRecording) {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, rerr.Error())
			}
			return nil, fmt.Errorf("delete task recording: %w", rerr)
		} else if rerr == nil {
			deletedRecordings++
		}
	}

	now := time.Now().UTC()
	after, err := r.tasks.DeleteResult(ctx, tid, callerUID, trimmedReason, now)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's result cannot be deleted")
		}
		return nil, fmt.Errorf("delete task result: %w", err)
	}

	if r.taskEvents != nil {
		_, _ = r.taskEvents.DeleteByTaskID(ctx, tid)
	}

	deletedFiles := 0
	if purger, ok := r.files.(taskFilesPurger); ok {
		fileIDs, ferr := purger.PurgeTaskFiles(ctx, tid)
		if ferr != nil {
			return nil, fmt.Errorf("delete task files: %w", ferr)
		}
		deletedFiles = len(fileIDs)
		if len(fileIDs) > 0 && r.fileBrowser != nil {
			_ = r.fileBrowser.RemoveDownloadedFiles(ctx, after.OperationID, fileIDs)
		}
	}

	var sessionNumber int64
	var host string
	if r.sessions != nil {
		if s, serr := r.sessions.FindBySessionID(ctx, after.SessionID); serr == nil && s != nil {
			sessionNumber = s.Number
			host = s.Hello.Host
		}
	}

	r.publish(after)
	if r.bus != nil {
		r.bus.Publish(eventbus.NewMinionTaskResultDeletedEvent(
			eventbus.UserActor(callerUID.String()),
			eventbus.MinionTaskResultDeletedPayload{
				OperationID:       after.OperationID.String(),
				SessionID:         after.SessionID.String(),
				SessionNumber:     sessionNumber,
				Host:              host,
				TaskID:            after.TaskID.String(),
				Command:           after.Command,
				Line:              models.MinionTaskSearchText(after),
				Reason:            trimmedReason,
				DeletedFiles:      deletedFiles,
				DeletedRecordings: deletedRecordings,
			},
		))
	}

	return r.toModel(ctx, after, r.names(ctx, []models.MinionTask{*after}))
}

// DeleteFileBrowserTree permanently deletes path and all descendants under it
// from the session's machine's file system snapshot, along with any kept
// downloaded files under that tree, logging the deletion on the operation
// timeline.
func (r *minionTaskResolver) DeleteFileBrowserTree(ctx context.Context, sessionID, path, reason string) (*model.DeleteFsSnapshotTreeResult, error) {
	if r.fileBrowser == nil {
		return nil, fmt.Errorf("the file browser is not running")
	}
	trimmedReason, err := validateDeletionReason(ctx, reason)
	if err != nil {
		return nil, err
	}
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, err
	}
	callerUID, err := r.requireHumanOperationAdmin(ctx, s.OperationID)
	if err != nil {
		return nil, err
	}
	baseMachine := models.FsMachineKey(*s)
	now := time.Now().UTC()
	machine, cleanedPath, deletedEntries, deletedFiles, err := r.fileBrowser.DeleteTree(ctx, s.OperationID, baseMachine, path, callerUID, trimmedReason, now)
	if err != nil {
		if errors.Is(err, filebrowser.ErrInvalidPath) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		return nil, fmt.Errorf("delete file browser tree: %w", err)
	}
	if r.bus != nil {
		r.bus.Publish(eventbus.NewFileBrowserTreeDeletedEvent(
			eventbus.UserActor(callerUID.String()),
			eventbus.FileBrowserTreeDeletedPayload{
				OperationID:    s.OperationID.String(),
				SessionID:      s.SessionID.String(),
				SessionNumber:  s.Number,
				Machine:        machine,
				Host:           s.Hello.Host,
				Path:           cleanedPath,
				Reason:         trimmedReason,
				DeletedEntries: deletedEntries,
				DeletedFiles:   deletedFiles,
			},
		))
	}
	return &model.DeleteFsSnapshotTreeResult{
		DeletedEntries: int(deletedEntries),
		DeletedFiles:   deletedFiles,
	}, nil
}

// DeleteRegistryBrowserTree permanently deletes a registry key and all subkeys
// and values under it from the session's machine's registry snapshot, logging
// the deletion on the operation timeline.
func (r *minionTaskResolver) DeleteRegistryBrowserTree(ctx context.Context, sessionID, path string, hkcuScope *string, reason string) (*model.DeleteRegSnapshotTreeResult, error) {
	if r.regBrowser == nil || r.fileBrowser == nil {
		return nil, fmt.Errorf("the registry browser is not running")
	}
	trimmedReason, err := validateDeletionReason(ctx, reason)
	if err != nil {
		return nil, err
	}
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, err
	}
	callerUID, err := r.requireHumanOperationAdmin(ctx, s.OperationID)
	if err != nil {
		return nil, err
	}
	machine := models.FsMachineKey(*s)
	scope := strings.TrimSpace(deref(hkcuScope))
	upperPath := strings.ToUpper(strings.TrimSpace(path))
	if scope == "" && (strings.HasPrefix(upperPath, "HKCU") || strings.HasPrefix(upperPath, "HKEY_CURRENT_USER")) {
		if resolved, serr := r.resolveRegScope(ctx, s, machine, ""); serr == nil {
			scope = resolved
		}
	}
	scopeKey, normPath, deletedKeys, deletedValues, err := r.regBrowser.DeleteTree(ctx, s.OperationID, machine, scope, path)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	if r.bus != nil {
		r.bus.Publish(eventbus.NewRegBrowserTreeDeletedEvent(
			eventbus.UserActor(callerUID.String()),
			eventbus.RegBrowserTreeDeletedPayload{
				OperationID:   s.OperationID.String(),
				SessionID:     s.SessionID.String(),
				SessionNumber: s.Number,
				Machine:       machine,
				Host:          s.Hello.Host,
				ScopeKey:      scopeKey,
				Path:          normPath,
				Reason:        trimmedReason,
				DeletedKeys:   deletedKeys,
				DeletedValues: deletedValues,
			},
		))
	}
	return &model.DeleteRegSnapshotTreeResult{
		DeletedKeys:   int(deletedKeys),
		DeletedValues: int(deletedValues),
	}, nil
}
