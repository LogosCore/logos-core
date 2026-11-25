package resolver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// fakeOperationFiles is operationfiles.Service in memory, newest last.
type fakeOperationFiles struct {
	files  []models.OperationFile
	search string
	writes int
}

func (f *fakeOperationFiles) MaxSize() int64 { return 2 << 30 }

func (f *fakeOperationFiles) Get(_ context.Context, id uuid.UUID) (*models.OperationFile, error) {
	for i := range f.files {
		if f.files[i].FileID == id {
			c := f.files[i]
			return &c, nil
		}
	}
	return nil, operationfiles.ErrNotFound
}

func (f *fakeOperationFiles) List(_ context.Context, op uuid.UUID, filter repository.OperationFileFilter, _ *pagination.Cursor, limit int64, _ bool) ([]models.OperationFile, error) {
	f.search = filter.Search
	var out []models.OperationFile
	for i := len(f.files) - 1; i >= 0 && int64(len(out)) < limit; i-- {
		if f.files[i].OperationID == op {
			out = append(out, f.files[i])
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) Count(_ context.Context, op uuid.UUID, _ repository.OperationFileFilter) (int64, error) {
	var n int64
	for _, file := range f.files {
		if file.OperationID == op {
			n++
		}
	}
	return n, nil
}

func (f *fakeOperationFiles) Rename(ctx context.Context, id uuid.UUID, name string) (*models.OperationFile, error) {
	name, err := operationfiles.CleanName(name)
	if err != nil {
		return nil, err
	}
	f.writes++
	for i := range f.files {
		if f.files[i].FileID == id {
			f.files[i].Name = name
			return f.Get(ctx, id)
		}
	}
	return nil, operationfiles.ErrNotFound
}

func (f *fakeOperationFiles) Delete(_ context.Context, id uuid.UUID) error {
	f.writes++
	for i := range f.files {
		if f.files[i].FileID == id {
			f.files = append(f.files[:i], f.files[i+1:]...)
			return nil
		}
	}
	return operationfiles.ErrNotFound
}

// Viewers list an operation's files, newest first, with the largest upload
// taken; operators rename and delete them, viewers, outsiders and agent keys
// do not; a bad name and a file gone say so.
func TestOperationFiles(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}
	other := uuid.New()
	files := &fakeOperationFiles{}
	for i, name := range []string{"first.txt", "second.bin", "elsewhere.txt"} {
		f := models.OperationFile{FileID: uuid.New(), OperationID: op.OperationID, Name: name, Size: int64(10 * (i + 1)), SHA256: "ff",
			ContentType: "text/plain", UploadedBy: models.ModuleActor{Type: "user", ID: operator.String(), Name: "alice"}}
		f.CreateAt = time.Date(2026, 11, 25, 10, i, 0, 0, time.UTC)
		if name == "elsewhere.txt" {
			f.OperationID = other
		}
		files.files = append(files.files, f)
	}
	r := NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		if id == op.OperationID {
			return op, nil
		}
		return models.Operation{}, repository.ErrNotFound
	}})
	as := func(user uuid.UUID) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
	}

	search := "  first  "
	page, err := r.OperationFiles(as(viewer), op.OperationID.String(), &search, nil, nil, nil, nil)
	if err != nil || page.TotalCount != 2 || len(page.Edges) != 2 || page.MaxSize != 2<<30 || files.search != "first" {
		t.Fatalf("viewer's list: %+v %v (search %q)", page, err, files.search)
	}
	if got := page.Edges[0].Node; got.Name != "second.bin" || got.Size != 20 || got.CreatedAt != "2026-11-25T10:01:00Z" ||
		got.UploadedBy.Name == nil || *got.UploadedBy.Name != "alice" || page.Edges[0].Cursor == "" {
		t.Errorf("newest: %+v", got)
	}
	if _, err := r.OperationFiles(as(uuid.New()), op.OperationID.String(), nil, nil, nil, nil, nil); err == nil {
		t.Error("listed for one not in the operation")
	}
	if _, err := r.OperationFiles(as(viewer), "not-an-id", nil, nil, nil, nil, nil); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad operation id: %v", err)
	}

	first := files.files[0].FileID.String()
	if _, err := r.RenameOperationFile(as(viewer), first, "mine.txt"); err == nil || files.writes != 0 {
		t.Fatalf("a viewer renamed: %v", err)
	}
	if _, err := r.DeleteOperationFile(as(viewer), first); err == nil || files.writes != 0 {
		t.Fatalf("a viewer deleted: %v", err)
	}
	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String(),
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, AllowWrites: true, OperationScopes: []uuid.UUID{op.OperationID}}})
	if _, err := r.DeleteOperationFile(agent, first); gqlCode(err) != errCodeForbidden || files.writes != 0 {
		t.Fatalf("an agent key deleted: %v", err)
	}

	renamed, err := r.RenameOperationFile(as(operator), first, " report.txt ")
	if err != nil || renamed.Name != "report.txt" {
		t.Fatalf("renamed: %+v %v", renamed, err)
	}
	if _, err := r.RenameOperationFile(as(operator), first, "a/b"); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a path for a name: %v", err)
	}
	if ok, err := r.DeleteOperationFile(as(operator), first); !ok || err != nil {
		t.Fatalf("deleted: %v %v", ok, err)
	}
	if _, err := r.DeleteOperationFile(as(operator), first); gqlCode(err) != errCodeNotFound {
		t.Errorf("deleted again: %v", err)
	}
	if _, err := r.RenameOperationFile(as(operator), "not-an-id", "x"); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad file id: %v", err)
	}
	if got := r.Load(context.Background(), files.files[0].FileID.String()); got == nil || got.Name != "second.bin" {
		t.Errorf("an event's file: %+v", got)
	}
	if got := r.Load(context.Background(), first); got != nil {
		t.Errorf("a deleted file's event carries it: %+v", got)
	}
}
