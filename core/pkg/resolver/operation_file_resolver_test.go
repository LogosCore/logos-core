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
	groups []models.OperationFileGroup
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

func (f *fakeOperationFiles) Group(_ context.Context, id uuid.UUID) (*models.OperationFileGroup, error) {
	for i := range f.groups {
		if f.groups[i].GroupID == id {
			c := f.groups[i]
			return &c, nil
		}
	}
	return nil, operationfiles.ErrGroupGone
}

func (f *fakeOperationFiles) GroupFilter(_ context.Context, _ uuid.UUID, search string) (repository.OperationFileGroupFilter, error) {
	f.search = search
	return repository.OperationFileGroupFilter{Search: search}, nil
}

func (f *fakeOperationFiles) ListGroups(_ context.Context, op uuid.UUID, _ repository.OperationFileGroupFilter, _ *pagination.Cursor, limit int64, _ bool) ([]models.OperationFileGroup, error) {
	var out []models.OperationFileGroup
	for i := len(f.groups) - 1; i >= 0 && int64(len(out)) < limit; i-- {
		if f.groups[i].OperationID == op {
			out = append(out, f.groups[i])
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) CountGroups(_ context.Context, op uuid.UUID, _ repository.OperationFileGroupFilter) (int64, error) {
	var n int64
	for _, g := range f.groups {
		if g.OperationID == op {
			n++
		}
	}
	return n, nil
}

func (f *fakeOperationFiles) SoleFiles(_ context.Context, groups []models.OperationFileGroup) (map[uuid.UUID]*models.OperationFile, error) {
	out := map[uuid.UUID]*models.OperationFile{}
	for _, g := range groups {
		if g.Files != 1 {
			continue
		}
		for i := range f.files {
			if f.files[i].GroupID == g.GroupID {
				c := f.files[i]
				out[g.GroupID] = &c
			}
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) List(_ context.Context, group uuid.UUID, filter repository.OperationFileFilter, _ *pagination.Cursor, limit int64, _ bool) ([]models.OperationFile, error) {
	f.search = filter.Search
	var out []models.OperationFile
	for i := len(f.files) - 1; i >= 0 && int64(len(out)) < limit; i-- {
		if f.files[i].GroupID == group {
			out = append(out, f.files[i])
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) Count(_ context.Context, group uuid.UUID, _ repository.OperationFileFilter) (int64, error) {
	var n int64
	for _, file := range f.files {
		if file.GroupID == group {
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

func (f *fakeOperationFiles) RenameGroup(ctx context.Context, id uuid.UUID, name string) (*models.OperationFileGroup, error) {
	name, err := operationfiles.CleanGroupName(name)
	if err != nil {
		return nil, err
	}
	f.writes++
	for i := range f.groups {
		if f.groups[i].GroupID == id {
			f.groups[i].Name = name
			return f.Group(ctx, id)
		}
	}
	return nil, operationfiles.ErrGroupGone
}

func (f *fakeOperationFiles) Move(ctx context.Context, id, group uuid.UUID) (*models.OperationFile, error) {
	if _, err := f.Group(ctx, group); err != nil {
		return nil, err
	}
	f.writes++
	for i := range f.files {
		if f.files[i].FileID == id {
			f.files[i].GroupID = group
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

func (f *fakeOperationFiles) DeleteGroup(_ context.Context, id uuid.UUID) error {
	f.writes++
	for i := range f.groups {
		if f.groups[i].GroupID == id {
			f.groups = append(f.groups[:i], f.groups[i+1:]...)
			return nil
		}
	}
	return operationfiles.ErrGroupGone
}

// Viewers list an operation's groups, newest first, a group of one file
// showing it, and a group's files; operators rename, move and delete them,
// viewers, outsiders and agent keys do not; a bad name, a file or a group
// gone say so, and a group gone reads as null.
func TestOperationFiles(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}
	elsewhere := uuid.New()
	alice := models.ModuleActor{Type: "user", ID: operator.String(), Name: "alice"}
	files := &fakeOperationFiles{}
	group := func(name string, n int64, opID uuid.UUID, minute int) models.OperationFileGroup {
		g := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: name, Files: n, Size: 10 * n, CreatedBy: alice}
		g.CreateAt = time.Date(2026, 11, 26, 10, minute, 0, 0, time.UTC)
		g.UpdateAt = g.CreateAt.Add(time.Minute)
		files.groups = append(files.groups, g)
		return g
	}
	file := func(g models.OperationFileGroup, name string) models.OperationFile {
		f := models.OperationFile{FileID: uuid.New(), OperationID: g.OperationID, GroupID: g.GroupID, Name: name, Size: 10, SHA256: "ff",
			ContentType: "text/plain", UploadedBy: alice}
		f.CreateAt = g.CreateAt
		files.files = append(files.files, f)
		return f
	}
	tools := group("tools", 2, op.OperationID, 0)
	file(tools, "a.exe")
	file(tools, "b.exe")
	notes := group("notes", 1, op.OperationID, 1)
	note := file(notes, "notes.txt")
	other := group("other", 1, elsewhere, 2)
	file(other, "x.txt")
	r := NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		if id == op.OperationID {
			return op, nil
		}
		return models.Operation{}, repository.ErrNotFound
	}})
	as := func(user uuid.UUID) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
	}

	search := "  note  "
	page, err := r.OperationFileGroups(as(viewer), op.OperationID.String(), &search, nil, nil, nil, nil)
	if err != nil || page.TotalCount != 2 || len(page.Edges) != 2 || page.MaxSize != 2<<30 || files.search != "note" {
		t.Fatalf("viewer's groups: %+v %v (search %q)", page, err, files.search)
	}
	newest := page.Edges[0].Node
	if newest.Name != "notes" || newest.Files != 1 || newest.Size != 10 || newest.SoleFile == nil || newest.SoleFile.Name != "notes.txt" ||
		newest.SoleFile.GroupID != notes.GroupID.String() || newest.CreatedAt != "2026-11-26T10:01:00Z" || newest.UpdatedAt != "2026-11-26T10:02:00Z" ||
		newest.CreatedBy.Name == nil || *newest.CreatedBy.Name != "alice" || page.Edges[0].Cursor == "" {
		t.Errorf("newest: %+v", newest)
	}
	if g := page.Edges[1].Node; g.Name != "tools" || g.Files != 2 || g.SoleFile != nil {
		t.Errorf("a group of two: %+v", g)
	}
	if _, err := r.OperationFileGroups(as(uuid.New()), op.OperationID.String(), nil, nil, nil, nil, nil); err == nil {
		t.Error("listed for one not in the operation")
	}
	if _, err := r.OperationFileGroups(as(viewer), "not-an-id", nil, nil, nil, nil, nil); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad operation id: %v", err)
	}

	if g, err := r.OperationFileGroup(as(viewer), notes.GroupID.String()); err != nil || g == nil || g.SoleFile == nil {
		t.Fatalf("one group: %+v %v", g, err)
	}
	if g, err := r.OperationFileGroup(as(viewer), uuid.NewString()); err != nil || g != nil {
		t.Fatalf("a group gone: %+v %v", g, err)
	}
	if _, err := r.OperationFileGroup(as(viewer), other.GroupID.String()); err == nil {
		t.Error("another operation's group read")
	}
	list, err := r.OperationFiles(as(viewer), tools.GroupID.String(), nil, nil, nil, nil, nil)
	if err != nil || list.TotalCount != 2 || len(list.Edges) != 2 || list.Edges[0].Node.Name != "b.exe" || list.MaxSize != 2<<30 {
		t.Fatalf("a group's files: %+v %v", list, err)
	}
	if _, err := r.OperationFiles(as(viewer), uuid.NewString(), nil, nil, nil, nil, nil); gqlCode(err) != errCodeNotFound {
		t.Errorf("a gone group's files: %v", err)
	}
	if _, err := r.OperationFiles(as(uuid.New()), tools.GroupID.String(), nil, nil, nil, nil, nil); err == nil {
		t.Error("a group's files listed for one not in the operation")
	}

	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String(),
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, AllowWrites: true, OperationScopes: []uuid.UUID{op.OperationID}}})
	for _, who := range []context.Context{as(viewer), as(uuid.New()), agent} {
		if _, err := r.RenameOperationFile(who, note.FileID.String(), "mine.txt"); err == nil {
			t.Error("renamed a file")
		}
		if _, err := r.MoveOperationFile(who, note.FileID.String(), tools.GroupID.String()); err == nil {
			t.Error("moved a file")
		}
		if _, err := r.DeleteOperationFile(who, note.FileID.String()); err == nil {
			t.Error("deleted a file")
		}
		if _, err := r.RenameOperationFileGroup(who, tools.GroupID.String(), "mine"); err == nil {
			t.Error("renamed a group")
		}
		if _, err := r.DeleteOperationFileGroup(who, tools.GroupID.String()); err == nil {
			t.Error("deleted a group")
		}
	}
	if _, err := r.DeleteOperationFile(agent, note.FileID.String()); gqlCode(err) != errCodeForbidden {
		t.Errorf("an agent key: %v", err)
	}
	if files.writes != 0 {
		t.Fatalf("%d writes by those who may not", files.writes)
	}

	renamed, err := r.RenameOperationFile(as(operator), note.FileID.String(), " report.txt ")
	if err != nil || renamed.Name != "report.txt" {
		t.Fatalf("renamed: %+v %v", renamed, err)
	}
	if _, err := r.RenameOperationFile(as(operator), note.FileID.String(), "a/b"); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a path for a name: %v", err)
	}
	if _, err := r.RenameOperationFile(as(operator), "not-an-id", "x"); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad file id: %v", err)
	}
	g, err := r.RenameOperationFileGroup(as(operator), tools.GroupID.String(), " Tools / x64 ")
	if err != nil || g.Name != "Tools / x64" || g.SoleFile != nil {
		t.Fatalf("renamed a group: %+v %v", g, err)
	}
	if _, err := r.RenameOperationFileGroup(as(operator), tools.GroupID.String(), " "); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("no name for a group: %v", err)
	}
	moved, err := r.MoveOperationFile(as(operator), note.FileID.String(), tools.GroupID.String())
	if err != nil || moved.GroupID != tools.GroupID.String() {
		t.Fatalf("moved: %+v %v", moved, err)
	}
	if _, err := r.MoveOperationFile(as(operator), note.FileID.String(), uuid.NewString()); gqlCode(err) != errCodeNotFound {
		t.Errorf("moved to a group gone: %v", err)
	}
	if _, err := r.MoveOperationFile(as(operator), note.FileID.String(), "nope"); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad group id: %v", err)
	}
	if ok, err := r.DeleteOperationFile(as(operator), note.FileID.String()); !ok || err != nil {
		t.Fatalf("deleted: %v %v", ok, err)
	}
	if _, err := r.DeleteOperationFile(as(operator), note.FileID.String()); gqlCode(err) != errCodeNotFound {
		t.Errorf("deleted again: %v", err)
	}
	if ok, err := r.DeleteOperationFileGroup(as(operator), tools.GroupID.String()); !ok || err != nil {
		t.Fatalf("deleted a group: %v %v", ok, err)
	}
	if _, err := r.DeleteOperationFileGroup(as(operator), tools.GroupID.String()); gqlCode(err) != errCodeNotFound {
		t.Errorf("deleted a group again: %v", err)
	}
}
