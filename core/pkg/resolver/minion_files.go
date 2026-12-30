package resolver

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// An operation's minion files of a kind, every session's or one session's,
// as GraphQL lists them (docs: contracts/task-results-and-actions.md,
// screenshot): its
// screenshots' pictures, or the files its operators uploaded for tasks, a
// page at a time, newest first. Their bytes: GET /api/v1/minion-files/{id}
// (controller), a screenshot's thumbnail with ?thumb=1.

const (
	defaultMinionFilePage = 50
	maxMinionFilePage     = 200
)

// minionFileKinds are the kinds an operation's files are listed by.
var minionFileKinds = map[string]bool{models.MinionFileKindScreenshot: true, models.MinionFileKindTask: true}

// MinionFiles is a page of an operation's files of a kind, optionally one
// machine's or one session's, newest first, for a viewer of the operation.
func (r *minionTaskResolver) MinionFiles(ctx context.Context, operationID, kind string, machine, sessionID *string, last *int, before *string) (*model.MinionFilePage, error) {
	opID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	if !minionFileKinds[kind] {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "kind is screenshot or task")
	}
	var sid *uuid.UUID
	if sessionID != nil && *sessionID != "" {
		id, err := uuid.Parse(*sessionID)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
		}
		sid = &id
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, opID)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}
	if err := authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	page := &model.MinionFilePage{Nodes: []*model.MinionFile{}, PageInfo: backwardPage(nil)}
	if r.files == nil {
		return page, nil
	}
	limit := defaultMinionFilePage
	if last != nil {
		limit = min(max(*last, 1), maxMinionFilePage)
	}
	var cursor *repository.MinionFileCursor
	if before != nil && *before != "" {
		at, id, err := decodeTimeIDCursor(*before)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid cursor")
		}
		cursor = &repository.MinionFileCursor{CreateAt: at, FileID: id}
	}
	machineKey := optional(deref(machine))
	total, err := r.files.CountFiles(ctx, opID, kind, machineKey, sid)
	if err != nil {
		return nil, fmt.Errorf("count the operation's files: %w", err)
	}
	page.TotalCount = int(total)
	var files []models.MinionFile
	if machineKey != nil {
		files, err = r.files.MachineFiles(ctx, opID, *machineKey, kind, sid, cursor, int64(limit)+1)
	} else if sid != nil {
		files, err = r.files.SessionFiles(ctx, opID, *sid, kind, cursor, int64(limit)+1)
	} else {
		files, err = r.files.Files(ctx, opID, kind, cursor, int64(limit)+1)
	}
	if err != nil {
		return nil, fmt.Errorf("the operation's files: %w", err)
	}
	if len(files) > limit {
		files = files[:limit]
		next := encodeTimeIDCursor(files[len(files)-1].CreateAt, files[len(files)-1].FileID)
		page.PageInfo = backwardPage(&next)
	}
	for i := range files {
		page.Nodes = append(page.Nodes, minionFileModel(&files[i]))
	}
	return page, nil
}

// DeleteScreenshot drops a complete screenshot for an operator of its operation.
func (r *minionTaskResolver) DeleteScreenshot(ctx context.Context, id string) (bool, error) {
	if _, err := refuseAgent(ctx); err != nil {
		return false, err
	}
	fileID, err := uuid.Parse(id)
	if err != nil {
		return false, moduleGQLError(ctx, errCodeBadUserInput, "invalid file ID")
	}
	if r.files == nil {
		return false, moduleGQLError(ctx, errCodeNotFound, "screenshot not found")
	}
	f, err := r.files.FileByID(ctx, fileID)
	if err != nil {
		return false, err
	}
	if f == nil {
		return false, moduleGQLError(ctx, errCodeNotFound, "screenshot not found")
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, f.OperationID)
	if err != nil {
		return false, moduleGQLError(ctx, errCodeNotFound, "operation not found")
	}
	if err := authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleOperator); err != nil {
		return false, err
	}
	if _, err := r.files.DeleteScreenshot(ctx, fileID); err != nil {
		switch {
		case errors.Is(err, minionfiles.ErrScreenshotDelete):
			return false, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		case repository.IsNotFound(err):
			return false, moduleGQLError(ctx, errCodeNotFound, "screenshot not found")
		default:
			return false, fmt.Errorf("delete the screenshot: %w", err)
		}
	}
	return true, nil
}

// minionFileModel is a minion file as GraphQL gives it.
func minionFileModel(f *models.MinionFile) *model.MinionFile {
	out := &model.MinionFile{ID: f.FileID.String(), Name: f.Name, Kind: strPtr(f.Kind), Machine: optional(f.Machine), Thumb: f.Thumb,
		Size: int(f.Total), Received: int(f.Received), State: f.State, Err: strPtr(f.Err), ContentType: strPtr(f.ContentType),
		Display: strPtr(f.Display), CreatedAt: f.CreateAt.UTC().Format(time.RFC3339Nano), DoneAt: taskTime(f.DoneAt),
		DeletedAt: taskTime(f.DeletedAt), DeletedReason: strPtr(f.DeletedReason)}
	if f.DeletedBy != nil && *f.DeletedBy != uuid.Nil {
		by := f.DeletedBy.String()
		out.DeletedBy = &by
	}
	if f.TaskID != uuid.Nil {
		id := f.TaskID.String()
		out.TaskID = &id
	}
	if f.SessionID != uuid.Nil {
		id := f.SessionID.String()
		out.SessionID = &id
	}
	if f.Width > 0 && f.Height > 0 {
		w, h := int(f.Width), int(f.Height)
		out.Width, out.Height = &w, &h
	}
	if len(f.SHA256) > 0 {
		h := hex.EncodeToString(f.SHA256)
		out.Sha256 = &h
	}
	return out
}

func (r *minionTaskResolver) populateFileDeletedByNames(ctx context.Context, files []*model.MinionFile) {
	if len(files) == 0 || r.users == nil {
		return
	}
	var ids []uuid.UUID
	seen := make(map[uuid.UUID]struct{})
	for _, f := range files {
		if f.DeletedBy == nil {
			continue
		}
		if uid, err := uuid.Parse(*f.DeletedBy); err == nil && uid != uuid.Nil {
			if _, ok := seen[uid]; !ok {
				seen[uid] = struct{}{}
				ids = append(ids, uid)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	users, err := r.users.FindByIDs(ctx, ids)
	if err != nil {
		return
	}
	byID := make(map[string]string, len(users))
	for _, u := range users {
		byID[u.UserID.String()] = u.Username
	}
	for _, f := range files {
		if f.DeletedBy != nil {
			if name, ok := byID[*f.DeletedBy]; ok {
				n := name
				f.DeletedByName = &n
			}
		}
	}
}
