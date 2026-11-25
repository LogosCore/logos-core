package resolver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// Operation files over GraphQL (operation_files.graphql): the files operators
// keep in an operation, the Files page. Their bytes go up and down over REST
// (controller.OperationFileController); the logic is operationfiles.Service.
// This resolver authorizes by operation role (viewers read, operators write)
// and maps the results.

// OperationFiles is the files surface the resolver needs. Satisfied by
// *operationfiles.Service.
type OperationFiles interface {
	MaxSize() int64
	Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	List(ctx context.Context, operationID uuid.UUID, f repository.OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error)
	Count(ctx context.Context, operationID uuid.UUID, f repository.OperationFileFilter) (int64, error)
	Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error)
	Delete(ctx context.Context, fileID uuid.UUID) error
}

// IOperationFileResolver is the business logic behind operation_files.graphql.
type IOperationFileResolver interface {
	OperationFiles(ctx context.Context, operationID string, search *string, first *int, after *string, last *int, before *string) (*model.OperationFileConnection, error)
	RenameOperationFile(ctx context.Context, id string, name string) (*model.OperationFile, error)
	DeleteOperationFile(ctx context.Context, id string) (bool, error)
	// Load is one file for an event, nil when it is gone or unreadable.
	Load(ctx context.Context, id string) *model.OperationFile
}

type operationFileResolver struct {
	files         OperationFiles
	operationRepo repository.IOperationRepository
}

func NewOperationFileResolver(files OperationFiles, operationRepo repository.IOperationRepository) IOperationFileResolver {
	return &operationFileResolver{files: files, operationRepo: operationRepo}
}

// authorize enforces a minimum operation role; writes refuse an agent key.
func (r *operationFileResolver) authorize(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole, write bool) error {
	if write && gqlctx.AuthFromContext(ctx).Agent != nil {
		return moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	op, err := gqlctx.LoadOperation(ctx, r.operationRepo, operationID)
	if err != nil {
		return fmt.Errorf("operation not found: %w", err)
	}
	return authorization.AuthorizeOperationRole(ctx, &op, minRole)
}

// file is a file to write to, its operator's: NOT_FOUND when it is gone.
func (r *operationFileResolver) file(ctx context.Context, id string) (*models.OperationFile, error) {
	fid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid file ID")
	}
	f, err := r.files.Get(ctx, fid)
	if errors.Is(err, operationfiles.ErrNotFound) {
		return nil, moduleGQLError(ctx, errCodeNotFound, "the file is gone")
	}
	if err != nil {
		return nil, err
	}
	if err := r.authorize(ctx, f.OperationID, models.OperationRoleOperator, true); err != nil {
		return nil, err
	}
	return f, nil
}

func (r *operationFileResolver) OperationFiles(ctx context.Context, operationID string, search *string, first *int, after *string, last *int, before *string) (*model.OperationFileConnection, error) {
	op, err := uuid.Parse(operationID)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	if err := r.authorize(ctx, op, models.OperationRoleViewer, false); err != nil {
		return nil, err
	}
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	filter := repository.OperationFileFilter{Search: strings.TrimSpace(deref(search))}
	total, err := r.files.Count(ctx, op, filter)
	if err != nil {
		return nil, fmt.Errorf("count files: %w", err)
	}
	files, err := r.files.List(ctx, op, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	edges, pageInfo := pagination.BuildEdges(files, args, repository.OperationFileCursor,
		func(f *models.OperationFile, cursor string) *model.OperationFileEdge {
			return &model.OperationFileEdge{Node: toOperationFileModel(f), Cursor: cursor}
		})
	return &model.OperationFileConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total), MaxSize: int(r.files.MaxSize())}, nil
}

func (r *operationFileResolver) RenameOperationFile(ctx context.Context, id string, name string) (*model.OperationFile, error) {
	f, err := r.file(ctx, id)
	if err != nil {
		return nil, err
	}
	renamed, err := r.files.Rename(ctx, f.FileID, name)
	var bad *operationfiles.NameError
	switch {
	case errors.As(err, &bad):
		return nil, moduleGQLError(ctx, errCodeBadUserInput, bad.Reason)
	case errors.Is(err, operationfiles.ErrNotFound):
		return nil, moduleGQLError(ctx, errCodeNotFound, "the file is gone")
	case err != nil:
		return nil, err
	}
	return toOperationFileModel(renamed), nil
}

func (r *operationFileResolver) DeleteOperationFile(ctx context.Context, id string) (bool, error) {
	f, err := r.file(ctx, id)
	if err != nil {
		return false, err
	}
	err = r.files.Delete(ctx, f.FileID)
	if errors.Is(err, operationfiles.ErrNotFound) {
		return false, moduleGQLError(ctx, errCodeNotFound, "the file is gone")
	}
	return err == nil, err
}

func (r *operationFileResolver) Load(ctx context.Context, id string) *model.OperationFile {
	fid, err := uuid.Parse(id)
	if err != nil {
		return nil
	}
	f, err := r.files.Get(ctx, fid)
	if err != nil {
		return nil
	}
	return toOperationFileModel(f)
}

func toOperationFileModel(f *models.OperationFile) *model.OperationFile {
	return &model.OperationFile{
		ID: f.FileID.String(), OperationID: f.OperationID.String(), Name: f.Name, Size: int(f.Size), Sha256: f.SHA256,
		ContentType: f.ContentType, UploadedBy: toActorModel(f.UploadedBy), CreatedAt: f.CreateAt.UTC().Format(time.RFC3339),
	}
}
