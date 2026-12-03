package resolver

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// fakeOperationFiles is operationfiles.Service in memory, newest last.
type fakeOperationFiles struct {
	groups     []models.OperationFileGroup
	files      []models.OperationFile
	strategies []models.DistributionStrategy
	search     string
	writes     int
	// by is who made the last strategy.
	by models.ModuleActor
}

func (f *fakeOperationFiles) Strategies(ctx context.Context, file uuid.UUID) ([]models.DistributionStrategy, error) {
	if _, err := f.Get(ctx, file); err != nil {
		return nil, err
	}
	var out []models.DistributionStrategy
	for _, d := range f.strategies {
		if d.FileID == file {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) Strategy(_ context.Context, id uuid.UUID) (*models.DistributionStrategy, error) {
	for i := range f.strategies {
		if f.strategies[i].StrategyID == id {
			c := f.strategies[i]
			return &c, nil
		}
	}
	return nil, operationfiles.ErrStrategyGone
}

func (f *fakeOperationFiles) CreateStrategy(ctx context.Context, file uuid.UUID, by models.ModuleActor, in operationfiles.StrategyInput) (*models.DistributionStrategy, error) {
	if in.AvailableDownloads < 0 {
		return nil, &operationfiles.StrategyError{Reason: "the available downloads are 0 or more"}
	}
	if _, ok := in.Params["bad"]; ok {
		return nil, &operationfiles.StrategyError{Reason: "bad: not a param", Problems: map[string]string{"bad": "not a param"}}
	}
	got, err := f.Get(ctx, file)
	if err != nil {
		return nil, err
	}
	f.writes++
	f.by = by
	d := models.DistributionStrategy{StrategyID: uuid.New(), FileID: file, OperationID: got.OperationID, Channel: in.Channel,
		Params: models.JSONMap(in.Params), AvailableDownloads: in.AvailableDownloads, Active: in.Active, ActiveUntil: in.ActiveUntil, CreatedBy: by}
	f.strategies = append(f.strategies, d)
	return &d, nil
}

func (f *fakeOperationFiles) UpdateStrategy(_ context.Context, id uuid.UUID, in operationfiles.StrategyInput) (*models.DistributionStrategy, error) {
	f.writes++
	for i := range f.strategies {
		if f.strategies[i].StrategyID == id {
			f.strategies[i].AvailableDownloads, f.strategies[i].Active, f.strategies[i].ActiveUntil = in.AvailableDownloads, in.Active, in.ActiveUntil
			f.strategies[i].Channel, f.strategies[i].Params = in.Channel, models.JSONMap(in.Params)
			c := f.strategies[i]
			return &c, nil
		}
	}
	return nil, operationfiles.ErrStrategyGone
}

func (f *fakeOperationFiles) DeleteStrategy(_ context.Context, id uuid.UUID) error {
	f.writes++
	for i := range f.strategies {
		if f.strategies[i].StrategyID == id {
			f.strategies = append(f.strategies[:i], f.strategies[i+1:]...)
			return nil
		}
	}
	return operationfiles.ErrStrategyGone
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
	}}, nil)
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

// A file's distribution strategies: viewers read them, with their state as
// read; operators make, change and delete them, viewers, outsiders and agent
// keys do not; an end that is no time, downloads fewer than none, a file or
// a strategy gone say so.
func TestDistributionStrategies(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}
	file := models.OperationFile{FileID: uuid.New(), OperationID: op.OperationID, GroupID: uuid.New(), Name: "implant.exe"}
	files := &fakeOperationFiles{files: []models.OperationFile{file}}
	r := NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		if id == op.OperationID {
			return op, nil
		}
		return models.Operation{}, repository.ErrNotFound
	}}, distributors{
		"dist-1":   {Type: "channel", Name: "example", Instance: "dist-1", Status: models.ModuleStatusRegistered, Distribution: &distDecl},
		"dist-old": {Type: "channel", Name: "example", Instance: "dist-old", Status: models.ModuleStatusDead, Distribution: &distDecl},
		"plain-1":  {Type: "channel", Name: "example", Instance: "plain-1", Status: models.ModuleStatusRegistered},
	})
	as := func(user uuid.UUID, name string) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Username: name, Roles: []string{"user"}})
	}
	until := "2026-12-01T18:30:00+02:00"
	input := model.DistributionStrategyInput{Channel: " dist-1 ", Params: map[string]any{"path": "/x"}, AvailableDownloads: 3, Active: true, ActiveUntil: &until}

	made, err := r.CreateDistributionStrategy(as(operator, "alice"), file.FileID.String(), input)
	if err != nil || made.AvailableDownloads != 3 || !made.Active || made.ActiveUntil == nil || *made.ActiveUntil != "2026-12-01T16:30:00Z" ||
		made.FileID != file.FileID.String() || made.OperationID != op.OperationID.String() || files.by != (models.ModuleActor{Type: "user", ID: operator.String(), Name: "alice"}) {
		t.Fatalf("made: %+v %v (by %+v)", made, err, files.by)
	}
	if made.Channel != "dist-1" || made.Distributor == nil || made.Distributor.Instance != "dist-1" ||
		made.Distributor.ModuleName != "example" || len(made.Distributor.Fields) != 1 || made.Distributor.Fields[0].Key != "path" ||
		!reflect.DeepEqual(made.Params, map[string]any{"path": "/x"}) || len(made.Problems) != 0 {
		t.Fatalf("made's channel: %+v %+v", made, made.Distributor)
	}
	// Its channel gone, or one that does not distribute: no distributor, a
	// problem saying so.
	for instance, want := range map[string]string{"dist-9": "the channel instance dist-9 is gone", "plain-1": "plain-1 does not distribute files (any more)"} {
		elsewhere := input
		elsewhere.Channel = instance
		d, err := r.CreateDistributionStrategy(as(operator, "alice"), file.FileID.String(), elsewhere)
		if err != nil || d.Distributor != nil || len(d.Problems) != 1 || d.Problems[0].Key != nil || d.Problems[0].Message != want {
			t.Fatalf("one naming %s: %+v %v", instance, d, err)
		}
		if _, err := r.DeleteDistributionStrategy(as(operator, "alice"), d.ID); err != nil {
			t.Fatal(err)
		}
	}
	// A param refused: each problem under its key.
	refused := input
	refused.Params = map[string]any{"bad": 1}
	_, err = r.CreateDistributionStrategy(as(operator, "alice"), file.FileID.String(), refused)
	var gqlErr *gqlerror.Error
	if !errors.As(err, &gqlErr) || gqlCode(err) != errCodeBadUserInput || !reflect.DeepEqual(gqlErr.Extensions["problems"], map[string]string{"bad": "not a param"}) {
		t.Fatalf("a param refused: %v", err)
	}
	notAnObject := input
	notAnObject.Params = []any{"x"}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), file.FileID.String(), notAnObject); gqlCode(err) != errCodeBadUserInput {
		t.Fatalf("params that are no object: %v", err)
	}
	channels, err := r.DistributionChannels(as(viewer, "vic"))
	if err != nil || len(channels) != 2 || channels[0].Instance != "dist-1" || channels[1].Instance != "dist-old" || channels[1].Status != models.ModuleStatusDead {
		t.Fatalf("the distributors: %+v %v", channels, err)
	}
	list, err := r.DistributionStrategies(as(viewer, "vic"), file.FileID.String())
	if err != nil || len(list) != 1 || list[0].ID != made.ID {
		t.Fatalf("a viewer's list: %v %v", list, err)
	}
	if list[0].State != model.DistributionStrategyStateActive && list[0].State != model.DistributionStrategyStateExpired {
		t.Errorf("state: %s", list[0].State)
	}

	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String(),
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, AllowWrites: true, OperationScopes: []uuid.UUID{op.OperationID}}})
	writes := files.writes
	for _, who := range []context.Context{as(viewer, "vic"), as(uuid.New(), "eve"), agent} {
		if _, err := r.CreateDistributionStrategy(who, file.FileID.String(), input); err == nil {
			t.Error("made a strategy")
		}
		if _, err := r.UpdateDistributionStrategy(who, made.ID, input); err == nil {
			t.Error("changed a strategy")
		}
		if _, err := r.DeleteDistributionStrategy(who, made.ID); err == nil {
			t.Error("deleted a strategy")
		}
	}
	if _, err := r.DistributionStrategies(as(uuid.New(), "eve"), file.FileID.String()); err == nil {
		t.Error("listed for one not in the operation")
	}
	if files.writes != writes {
		t.Fatalf("%d writes by those who may not", files.writes-writes)
	}

	off := model.DistributionStrategyInput{Channel: "dist-1", AvailableDownloads: 0, Active: false}
	updated, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, off)
	if err != nil || updated.Active || updated.ActiveUntil != nil || updated.State != model.DistributionStrategyStateInactive {
		t.Fatalf("changed: %+v %v", updated, err)
	}
	notATime := "tomorrow"
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, model.DistributionStrategyInput{ActiveUntil: &notATime}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("an end that is no time: %v", err)
	}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), file.FileID.String(), model.DistributionStrategyInput{AvailableDownloads: -1}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("fewer than none: %v", err)
	}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), uuid.NewString(), input); gqlCode(err) != errCodeNotFound {
		t.Errorf("for a file gone: %v", err)
	}
	if _, err := r.DistributionStrategies(as(viewer, "vic"), uuid.NewString()); gqlCode(err) != errCodeNotFound {
		t.Errorf("a gone file's list: %v", err)
	}
	if ok, err := r.DeleteDistributionStrategy(as(operator, "alice"), made.ID); !ok || err != nil {
		t.Fatalf("deleted: %v %v", ok, err)
	}
	if _, err := r.DeleteDistributionStrategy(as(operator, "alice"), made.ID); gqlCode(err) != errCodeNotFound {
		t.Errorf("deleted again: %v", err)
	}
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), "nope", off); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad id: %v", err)
	}
}

// distDecl is what the test's distributors declare.
var distDecl = models.ModuleDistributionSchema{DistributionSchema: protocol.DistributionSchema{
	Fields: []protocol.FieldSpec{{Key: "path", Num: 1, Type: protocol.FieldString, Required: true}}, Summary: []string{"path"}}}

// distributors is the registry, as strategies read it: instances by id.
type distributors map[string]models.Module

func (d distributors) FindByInstance(_ context.Context, instance string) (models.Module, error) {
	m, ok := d[instance]
	if !ok {
		return models.Module{}, repository.ErrNotFound
	}
	return m, nil
}

func (d distributors) Distributors(_ context.Context, registeredOnly bool) ([]models.Module, error) {
	var out []models.Module
	for _, id := range slices.Sorted(maps.Keys(d)) {
		if m := d[id]; m.Distribution != nil && (!registeredOnly || m.Status == models.ModuleStatusRegistered) {
			out = append(out, m)
		}
	}
	return out, nil
}
