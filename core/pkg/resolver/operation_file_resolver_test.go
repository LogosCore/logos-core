package resolver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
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
	records    []models.DistributionRecord
	// recordFilter is the last records list's filter.
	recordFilter repository.DistributionRecordFilter
	search       string
	writes       int
	// by is who made the last strategy.
	by models.ModuleActor
	// patch is the last change of a strategy.
	patch operationfiles.StrategyPatch
	// blobs keeps bytes written by Put, keyed by FileID.
	blobs map[uuid.UUID][]byte
}

func (f *fakeOperationFiles) Put(ctx context.Context, operationID uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	gid := target.GroupID
	if gid == uuid.Nil {
		gid = uuid.New()
		f.groups = append(f.groups, models.OperationFileGroup{
			GroupID:     gid,
			OperationID: operationID,
			Name:        target.GroupName,
			CreatedBy:   by,
		})
	} else if _, err := f.Group(ctx, gid); err != nil {
		return nil, err
	}
	fid := uuid.New()
	file := models.OperationFile{
		FileID:      fid,
		OperationID: operationID,
		GroupID:     gid,
		Name:        name,
		Size:        int64(len(data)),
		SHA256:      "deadbeef",
		ContentType: "application/octet-stream",
		UploadedBy:  by,
	}
	f.files = append(f.files, file)
	if f.blobs == nil {
		f.blobs = map[uuid.UUID][]byte{}
	}
	f.blobs[fid] = data
	f.writes++
	return &file, nil
}

func (f *fakeOperationFiles) Strategies(ctx context.Context, group uuid.UUID) ([]models.DistributionStrategy, error) {
	if _, err := f.Group(ctx, group); err != nil {
		return nil, err
	}
	var out []models.DistributionStrategy
	for _, d := range f.strategies {
		if d.GroupID == group {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) StrategyFiles(ctx context.Context, list []models.DistributionStrategy) (map[uuid.UUID]*models.OperationFile, error) {
	out := map[uuid.UUID]*models.OperationFile{}
	for _, d := range list {
		for _, sf := range d.Files {
			if file, err := f.Get(ctx, sf.FileID); err == nil {
				out[sf.FileID] = file
			}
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

func (f *fakeOperationFiles) CreateStrategy(ctx context.Context, group uuid.UUID, by models.ModuleActor, in operationfiles.StrategyInput) (*models.DistributionStrategy, error) {
	if in.AvailableDownloads < 0 {
		return nil, &operationfiles.StrategyError{Reason: "the available downloads are 0 or more"}
	}
	if _, ok := in.Params["bad"]; ok {
		return nil, &operationfiles.StrategyError{Reason: "bad: not a param", Problems: map[string]string{"bad": "not a param"}}
	}
	got, err := f.Group(ctx, group)
	if err != nil {
		return nil, err
	}
	f.writes++
	f.by = by
	d := models.DistributionStrategy{StrategyID: uuid.New(), GroupID: group, OperationID: got.OperationID, Channel: in.Channel,
		Rolling: in.Rolling, PerFile: in.PerFile, Rules: in.Rules, RulesMatch: in.RulesMatch, Params: models.JSONMap(in.Params), AvailableDownloads: in.AvailableDownloads, Active: in.Active,
		ActiveUntil: in.ActiveUntil, CreatedBy: by}
	for _, id := range in.Files {
		d.Files = append(d.Files, models.StrategyFile{FileID: id})
	}
	f.strategies = append(f.strategies, d)
	return &d, nil
}

func (f *fakeOperationFiles) UpdateStrategy(_ context.Context, id uuid.UUID, p operationfiles.StrategyPatch) (*models.DistributionStrategy, error) {
	f.writes++
	f.patch = p
	for i := range f.strategies {
		d := &f.strategies[i]
		if d.StrategyID != id {
			continue
		}
		if p.Files != nil {
			d.Files = nil
			for _, id := range *p.Files {
				d.Files = append(d.Files, models.StrategyFile{FileID: id})
			}
		}
		if p.Rolling != nil {
			d.Rolling = *p.Rolling
		}
		if d.Rolling != models.RollingSequential {
			d.PerFile = 0
		}
		if p.AvailableDownloads != nil {
			d.AvailableDownloads = *p.AvailableDownloads
		}
		if p.Active != nil {
			d.Active = *p.Active
		}
		if p.SetActiveUntil {
			d.ActiveUntil = p.ActiveUntil
		}
		c := *d
		return &c, nil
	}
	return nil, operationfiles.ErrStrategyGone
}

func (f *fakeOperationFiles) AddStrategyFiles(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error) {
	d, err := f.Strategy(ctx, id)
	if err != nil {
		return nil, err
	}
	files := append(d.FileIDs(), ids...)
	return f.UpdateStrategy(ctx, id, operationfiles.StrategyPatch{Files: &files})
}

func (f *fakeOperationFiles) RemoveStrategyFiles(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error) {
	d, err := f.Strategy(ctx, id)
	if err != nil {
		return nil, err
	}
	files := slices.DeleteFunc(d.FileIDs(), func(x uuid.UUID) bool { return slices.Contains(ids, x) })
	return f.UpdateStrategy(ctx, id, operationfiles.StrategyPatch{Files: &files})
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

func (f *fakeOperationFiles) ListRecords(_ context.Context, group uuid.UUID, filter repository.DistributionRecordFilter, _ *pagination.Cursor, limit int64, _ bool) ([]models.DistributionRecord, error) {
	f.recordFilter = filter
	var out []models.DistributionRecord
	for i := len(f.records) - 1; i >= 0 && int64(len(out)) < limit; i-- {
		rec := f.records[i]
		if rec.GroupID == group && (filter.Outcome == "" || rec.Outcome == filter.Outcome) &&
			(len(filter.FileIDs) == 0 || slices.Contains(filter.FileIDs, rec.FileID)) && (len(filter.Channels) == 0 || slices.Contains(filter.Channels, rec.Channel)) {
			out = append(out, f.records[i])
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) RecordFacets(_ context.Context, group uuid.UUID) (repository.DistributionRecordFacets, error) {
	out := repository.DistributionRecordFacets{}
	for i := len(f.records) - 1; i >= 0; i-- {
		rec := f.records[i]
		if rec.GroupID != group {
			continue
		}
		if j := slices.IndexFunc(out.Files, func(x repository.DistributionRecordFileFacet) bool { return x.FileID == rec.FileID }); j >= 0 {
			out.Files[j].Records++
		} else {
			out.Files = append(out.Files, repository.DistributionRecordFileFacet{FileID: rec.FileID, FileName: rec.FileName, Records: 1})
		}
		if j := slices.IndexFunc(out.Channels, func(x repository.DistributionRecordChannelFacet) bool { return x.Channel == rec.Channel }); j >= 0 {
			out.Channels[j].Records++
		} else {
			out.Channels = append(out.Channels, repository.DistributionRecordChannelFacet{Channel: rec.Channel, ChannelKind: rec.ChannelKind, Records: 1})
		}
	}
	return out, nil
}

func (f *fakeOperationFiles) CountRecords(ctx context.Context, group uuid.UUID, filter repository.DistributionRecordFilter) (int64, error) {
	list, err := f.ListRecords(ctx, group, filter, nil, 1<<30, true)
	return int64(len(list)), err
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

func (f *fakeOperationFiles) IdleRetention() time.Duration { return 7 * 24 * time.Hour }

func (f *fakeOperationFiles) SetGroupKeep(ctx context.Context, id uuid.UUID, keep bool) (*models.OperationFileGroup, error) {
	f.writes++
	for i := range f.groups {
		if f.groups[i].GroupID == id {
			f.groups[i].Keep = keep
			return f.Group(ctx, id)
		}
	}
	return nil, operationfiles.ErrGroupGone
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
// viewers, outsiders and agent keys without writes do not; a bad name, a
// file or a group gone say so, and a group gone reads as null.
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
	page, err := r.OperationFileGroups(as(viewer), op.OperationID.String(), &search, nil, nil, nil, nil, nil)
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
	if _, err := r.OperationFileGroups(as(uuid.New()), op.OperationID.String(), nil, nil, nil, nil, nil, nil); err == nil {
		t.Error("listed for one not in the operation")
	}
	if _, err := r.OperationFileGroups(as(viewer), "not-an-id", nil, nil, nil, nil, nil, nil); gqlCode(err) != errCodeBadUserInput {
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
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, OperationScopes: []uuid.UUID{op.OperationID}}})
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

// A group's distribution strategies: viewers read them, with their files
// (one gone null) and state as read; operators make, change and delete them,
// viewers, outsiders and agent keys without writes do not; an end that is no
// time, a file id that is none, downloads fewer than none, a group or a
// strategy gone say so.
func TestDistributionStrategies(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator}, {UserID: viewer, Role: models.OperationRoleViewer}}}
	group := models.OperationFileGroup{GroupID: uuid.New(), OperationID: op.OperationID, Name: "tools", Files: 1}
	file := models.OperationFile{FileID: uuid.New(), OperationID: op.OperationID, GroupID: group.GroupID, Name: "implant.exe"}
	files := &fakeOperationFiles{groups: []models.OperationFileGroup{group}, files: []models.OperationFile{file}}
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
	gone := uuid.New()
	two := 2
	input := model.DistributionStrategyInput{FileIds: []string{file.FileID.String(), gone.String()}, Rolling: model.DistributionRollingSequential,
		PerFile: &two, Channel: " dist-1 ", Params: map[string]any{"path": "/x"}, AvailableDownloads: 3, Active: true, ActiveUntil: &until}
	gid := group.GroupID.String()
	ff := "Firefox"
	anyOf := model.DistributionRulesMatchAny
	input.Rules = []*model.DistributionRuleInput{{Path: " headers.user-agent ", Op: model.DistributionRuleOpContains, Value: &ff},
		{Path: "headers.referer", Op: model.DistributionRuleOpMissing}}
	input.RulesMatch = &anyOf

	made, err := r.CreateDistributionStrategy(as(operator, "alice"), gid, input)
	if err != nil || made.AvailableDownloads != 3 || !made.Active || made.ActiveUntil == nil || *made.ActiveUntil != "2026-12-01T16:30:00Z" ||
		made.GroupID != gid || made.OperationID != op.OperationID.String() || files.by != (models.ModuleActor{Type: "user", ID: operator.String(), Name: "alice"}) {
		t.Fatalf("made: %+v %v (by %+v)", made, err, files.by)
	}
	if len(made.Files) != 2 || made.Files[0].FileID != file.FileID.String() || made.Files[0].File == nil || made.Files[0].File.Name != "implant.exe" ||
		made.Files[1].FileID != gone.String() || made.Files[1].File != nil || made.Rolling != model.DistributionRollingSequential ||
		made.PerFile == nil || *made.PerFile != 2 {
		t.Fatalf("made's files and rolling: %+v", made)
	}
	if len(made.Rules) != 2 || *made.Rules[0] != (model.DistributionRule{Path: "headers.user-agent", Op: model.DistributionRuleOpContains, Value: "Firefox"}) ||
		*made.Rules[1] != (model.DistributionRule{Path: "headers.referer", Op: model.DistributionRuleOpMissing}) || made.RulesMatch != model.DistributionRulesMatchAny {
		t.Fatalf("made's rules: %+v %s", made.Rules, made.RulesMatch)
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
		d, err := r.CreateDistributionStrategy(as(operator, "alice"), gid, elsewhere)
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
	_, err = r.CreateDistributionStrategy(as(operator, "alice"), gid, refused)
	var gqlErr *gqlerror.Error
	if !errors.As(err, &gqlErr) || gqlCode(err) != errCodeBadUserInput || !reflect.DeepEqual(gqlErr.Extensions["problems"], map[string]string{"bad": "not a param"}) {
		t.Fatalf("a param refused: %v", err)
	}
	notAnObject := input
	notAnObject.Params = []any{"x"}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), gid, notAnObject); gqlCode(err) != errCodeBadUserInput {
		t.Fatalf("params that are no object: %v", err)
	}
	notAnID := input
	notAnID.FileIds = []string{"nope"}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), gid, notAnID); gqlCode(err) != errCodeBadUserInput {
		t.Fatalf("a file id that is none: %v", err)
	}
	channels, err := r.DistributionChannels(as(viewer, "vic"))
	if err != nil || len(channels) != 2 || channels[0].Instance != "dist-1" || channels[1].Instance != "dist-old" || channels[1].Status != models.ModuleStatusDead {
		t.Fatalf("the distributors: %+v %v", channels, err)
	}
	list, err := r.DistributionStrategies(as(viewer, "vic"), gid)
	if err != nil || len(list) != 1 || list[0].ID != made.ID {
		t.Fatalf("a viewer's list: %v %v", list, err)
	}
	if list[0].State != model.DistributionStrategyStateActive && list[0].State != model.DistributionStrategyStateExpired {
		t.Errorf("state: %s", list[0].State)
	}

	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String(),
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, OperationScopes: []uuid.UUID{op.OperationID}}})
	writes := files.writes
	on := true
	for _, who := range []context.Context{as(viewer, "vic"), as(uuid.New(), "eve"), agent} {
		if _, err := r.CreateDistributionStrategy(who, gid, input); err == nil {
			t.Error("made a strategy")
		}
		if _, err := r.UpdateDistributionStrategy(who, made.ID, model.DistributionStrategyPatch{Active: &on}); err == nil {
			t.Error("changed a strategy")
		}
		if _, err := r.AddDistributionStrategyFiles(who, made.ID, []string{file.FileID.String()}); err == nil {
			t.Error("added a file")
		}
		if _, err := r.RemoveDistributionStrategyFiles(who, made.ID, []string{file.FileID.String()}); err == nil {
			t.Error("took a file out")
		}
		if _, err := r.DeleteDistributionStrategy(who, made.ID); err == nil {
			t.Error("deleted a strategy")
		}
	}
	if _, err := r.DistributionStrategies(as(uuid.New(), "eve"), gid); err == nil {
		t.Error("listed for one not in the operation")
	}
	if files.writes != writes {
		t.Fatalf("%d writes by those who may not", files.writes-writes)
	}

	// Its files all gone: a problem says so. What the patch leaves out is
	// left out of the service's patch too; an end of "" is none.
	inTurn, zero, off, noEnd := model.DistributionRollingInTurn, 0, false, ""
	patch := model.DistributionStrategyPatch{FileIds: []string{gone.String()}, Rolling: &inTurn, AvailableDownloads: &zero, Active: &off, ActiveUntil: &noEnd}
	updated, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, patch)
	if err != nil || updated.Active || updated.ActiveUntil != nil || updated.State != model.DistributionStrategyStateInactive || updated.PerFile != nil ||
		len(updated.Problems) != 1 || updated.Problems[0].Message != "it has no files: add some of the group's" {
		t.Fatalf("changed: %+v %v", updated, err)
	}
	if p := files.patch; !p.SetActiveUntil || p.ActiveUntil != nil || p.Params != nil || p.Channel != nil || p.Rules != nil || p.PerFile != nil {
		t.Fatalf("the service's patch: %+v", p)
	}
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, model.DistributionStrategyPatch{Active: &on}); err != nil || files.patch.SetActiveUntil || files.patch.Files != nil {
		t.Fatalf("on alone: %+v %v", files.patch, err)
	}
	notATime := "tomorrow"
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, model.DistributionStrategyPatch{ActiveUntil: &notATime}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("an end that is no time: %v", err)
	}
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), made.ID, model.DistributionStrategyPatch{Params: []any{"x"}}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("params that are no object: %v", err)
	}
	added, err := r.AddDistributionStrategyFiles(as(operator, "alice"), made.ID, []string{file.FileID.String()})
	if err != nil || len(added.Files) != 2 || added.Files[1].FileID != file.FileID.String() {
		t.Fatalf("a file added: %+v %v", added, err)
	}
	if removed, err := r.RemoveDistributionStrategyFiles(as(operator, "alice"), made.ID, []string{gone.String()}); err != nil || len(removed.Files) != 1 {
		t.Fatalf("a file taken out: %+v %v", removed, err)
	}
	if _, err := r.AddDistributionStrategyFiles(as(operator, "alice"), made.ID, []string{"nope"}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a file id that is none: %v", err)
	}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), gid, model.DistributionStrategyInput{AvailableDownloads: -1}); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("fewer than none: %v", err)
	}
	if _, err := r.CreateDistributionStrategy(as(operator, "alice"), uuid.NewString(), input); gqlCode(err) != errCodeNotFound {
		t.Errorf("for a group gone: %v", err)
	}
	if _, err := r.DistributionStrategies(as(viewer, "vic"), uuid.NewString()); gqlCode(err) != errCodeNotFound {
		t.Errorf("a gone group's list: %v", err)
	}
	if ok, err := r.DeleteDistributionStrategy(as(operator, "alice"), made.ID); !ok || err != nil {
		t.Fatalf("deleted: %v %v", ok, err)
	}
	if _, err := r.DeleteDistributionStrategy(as(operator, "alice"), made.ID); gqlCode(err) != errCodeNotFound {
		t.Errorf("deleted again: %v", err)
	}
	if _, err := r.UpdateDistributionStrategy(as(operator, "alice"), "nope", patch); gqlCode(err) != errCodeBadUserInput {
		t.Errorf("a bad id: %v", err)
	}
}

// An agent key with a key that allows writes changes the files, the groups
// and the strategies of an operation it is scoped to, as an operator does,
// each change recorded as the key's owner; a key without writes reads them
// and changes nothing, nor does one whose ceiling is viewer, or whose scope
// holds another operation.
func TestOperationFileChangesAsAgentKey(t *testing.T) {
	owner, opID := uuid.New(), uuid.New()
	group := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "tools", Files: 3}
	file := func(name string) models.OperationFile {
		return models.OperationFile{FileID: uuid.New(), OperationID: opID, GroupID: group.GroupID, Name: name}
	}
	a, b, c := file("a.exe"), file("b.exe"), file("c.exe")
	other := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "other"}
	newResolver := func() (IOperationFileResolver, *fakeOperationFiles) {
		f := &fakeOperationFiles{groups: []models.OperationFileGroup{group, other}, files: []models.OperationFile{a, b, c}}
		r := NewOperationFileResolver(f, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			if id == opID {
				return memberOp(id, owner, models.OperationRoleOperator), nil
			}
			return models.Operation{}, repository.ErrNotFound
		}}, distributors{"dist-1": {Type: "channel", Name: "example", Instance: "dist-1", Status: models.ModuleStatusRegistered,
			Distribution: &distDecl}})
		return r, f
	}
	agentCtx := func(a gqlctx.AgentInfo) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(), Username: "alice", Agent: &a})
	}
	scoped := func(a gqlctx.AgentInfo) gqlctx.AgentInfo {
		a.MaxRole, a.OperationScopes = models.OperationRoleOperator, []uuid.UUID{opID}
		return a
	}

	// changes runs the ten changes, as far as they go, and says what the
	// service was asked for.
	changes := func(ctx context.Context) *fakeOperationFiles {
		r, f := newResolver()
		gid, aid, bid, cid := group.GroupID.String(), a.FileID.String(), b.FileID.String(), c.FileID.String()
		made, err := r.CreateDistributionStrategy(ctx, gid, model.DistributionStrategyInput{FileIds: []string{aid}, Channel: "dist-1", AvailableDownloads: 5, Active: true})
		if err != nil {
			return f
		}
		if _, err := r.AddDistributionStrategyFiles(ctx, made.ID, []string{bid}); err != nil {
			return f
		}
		off := false
		if _, err := r.UpdateDistributionStrategy(ctx, made.ID, model.DistributionStrategyPatch{Active: &off}); err != nil {
			return f
		}
		if _, err := r.RemoveDistributionStrategyFiles(ctx, made.ID, []string{bid}); err != nil {
			return f
		}
		if _, err := r.DeleteDistributionStrategy(ctx, made.ID); err != nil {
			return f
		}
		if _, err := r.RenameOperationFile(ctx, aid, "renamed.exe"); err != nil {
			return f
		}
		if _, err := r.MoveOperationFile(ctx, bid, other.GroupID.String()); err != nil {
			return f
		}
		if _, err := r.RenameOperationFileGroup(ctx, other.GroupID.String(), "moved"); err != nil {
			return f
		}
		if _, err := r.DeleteOperationFile(ctx, cid); err != nil {
			return f
		}
		_, _ = r.DeleteOperationFileGroup(ctx, gid)
		return f
	}

	if f := changes(agentCtx(scoped(gqlctx.AgentInfo{AllowWrites: true}))); f.writes != 10 ||
		f.by != (models.ModuleActor{Type: "user", ID: owner.String(), Name: "alice"}) {
		t.Errorf("a key that allows writes made %d of 10 changes, the strategy by %+v", f.writes, f.by)
	}
	for name, key := range map[string]gqlctx.AgentInfo{
		"a read-only key":                   {},
		"a key that allows commands alone":  {AllowCommands: true},
		"a key that allows tunnels alone":   {AllowTunnels: true},
		"a key capped at viewer":            {AllowWrites: true, MaxRole: models.OperationRoleViewer},
		"a key scoped to another operation": {AllowWrites: true, OperationScopes: []uuid.UUID{uuid.New()}},
	} {
		if f := changes(agentCtx(key)); f.writes != 0 {
			t.Errorf("%s made %d changes", name, f.writes)
		}
	}

	// A read-only key reads.
	r, _ := newResolver()
	readonly := agentCtx(scoped(gqlctx.AgentInfo{}))
	gid := group.GroupID.String()
	if _, err := r.OperationFileGroups(readonly, opID.String(), nil, nil, nil, nil, nil, nil); err != nil {
		t.Errorf("agent groups: %v", err)
	}
	if _, err := r.OperationFiles(readonly, gid, nil, nil, nil, nil, nil); err != nil {
		t.Errorf("agent files: %v", err)
	}
	if _, err := r.DistributionStrategies(readonly, gid); err != nil {
		t.Errorf("agent strategies: %v", err)
	}
	if _, err := r.DistributionRecords(readonly, gid, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Errorf("agent records: %v", err)
	}
	if _, err := r.DistributionRecordFacets(readonly, gid); err != nil {
		t.Errorf("agent facets: %v", err)
	}
	if _, err := r.DistributionChannels(readonly); err != nil {
		t.Errorf("agent channels: %v", err)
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

// A group's distribution records, for a viewer: newest first, of one
// outcome or both, searched; another operation's are not theirs.
func TestDistributionRecords(t *testing.T) {
	viewer := uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{{UserID: viewer, Role: models.OperationRoleViewer}}}
	g := models.OperationFileGroup{GroupID: uuid.New(), OperationID: op.OperationID, Name: "tools", Files: 1}
	other := models.OperationFileGroup{GroupID: uuid.New(), OperationID: uuid.New(), Name: "theirs", Files: 1}
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	left := int64(4)
	granted := models.DistributionRecord{RecordID: uuid.New(), OperationID: op.OperationID, GroupID: g.GroupID, FileID: uuid.New(), FileName: "setup.exe",
		StrategyID: uuid.New(), Channel: "http-1", Address: "203.0.113.7", ChannelKind: "http", Details: models.JSONMap{"method": "GET", "headers": map[string]any{"accept": "*/*"}},
		Outcome: models.DistributionGranted, DownloadsLeft: &left}
	granted.CreateAt = at
	refused := models.DistributionRecord{RecordID: uuid.New(), OperationID: op.OperationID, GroupID: g.GroupID, FileID: granted.FileID, FileName: "setup.exe",
		StrategyID: granted.StrategyID, Channel: "http-1", Outcome: models.DistributionRefused, Reason: models.RefusedUsedUp}
	refused.CreateAt = at.Add(time.Minute)
	files := &fakeOperationFiles{groups: []models.OperationFileGroup{g, other}, records: []models.DistributionRecord{granted, refused,
		{RecordID: uuid.New(), OperationID: other.OperationID, GroupID: other.GroupID, Outcome: models.DistributionGranted}}}
	r := NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		if id == op.OperationID {
			return op, nil
		}
		return models.Operation{}, repository.ErrNotFound
	}}, nil)
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: viewer.String(), Roles: []string{"user"}})

	page, err := r.DistributionRecords(ctx, g.GroupID.String(), nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil || page.TotalCount != 2 || len(page.Edges) != 2 {
		t.Fatalf("records: %+v, %v", page, err)
	}
	first, second := page.Edges[0].Node, page.Edges[1].Node
	if first.ID != refused.RecordID.String() || first.Outcome != model.DistributionOutcomeRefused || first.Reason == nil ||
		*first.Reason != model.DistributionRefusalUsedUp || first.DownloadsLeft != nil || first.Address != "" || !reflect.DeepEqual(first.Details, map[string]any{}) || first.ChannelKind != "" {
		t.Fatalf("the refusal: %+v", first)
	}
	if second.Outcome != model.DistributionOutcomeGranted || second.Reason != nil || second.DownloadsLeft == nil || *second.DownloadsLeft != 4 ||
		second.Address != "203.0.113.7" || second.ChannelKind != "http" ||
		!reflect.DeepEqual(second.Details, map[string]any{"method": "GET", "headers": map[string]any{"accept": "*/*"}}) || second.FileName != "setup.exe" ||
		second.Channel != "http-1" || second.CreatedAt != "2026-12-04T10:00:00Z" || second.StrategyID != granted.StrategyID.String() {
		t.Fatalf("the grant: %+v", second)
	}

	outcome, search := model.DistributionOutcomeGranted, "  203.0  "
	page, err = r.DistributionRecords(ctx, g.GroupID.String(), &outcome, nil, nil, &search, nil, nil, nil, nil)
	if err != nil || page.TotalCount != 1 || !reflect.DeepEqual(files.recordFilter, repository.DistributionRecordFilter{Outcome: models.DistributionGranted, Search: "203.0"}) {
		t.Fatalf("granted, searched: %+v, %+v, %v", page, files.recordFilter, err)
	}
	page, err = r.DistributionRecords(ctx, g.GroupID.String(), nil, []string{granted.FileID.String()}, []string{"http-1"}, nil, nil, nil, nil, nil)
	if err != nil || page.TotalCount != 2 ||
		!reflect.DeepEqual(files.recordFilter, repository.DistributionRecordFilter{FileIDs: []uuid.UUID{granted.FileID}, Channels: []string{"http-1"}}) {
		t.Fatalf("a file, a channel: %+v, %+v, %v", page, files.recordFilter, err)
	}
	if page, _ := r.DistributionRecords(ctx, g.GroupID.String(), nil, []string{uuid.NewString()}, nil, nil, nil, nil, nil, nil); page.TotalCount != 0 {
		t.Fatalf("another file's: %+v", page)
	}
	if _, err := r.DistributionRecords(ctx, g.GroupID.String(), nil, []string{"nope"}, nil, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("a file id that is not one")
	}
	if _, err := r.DistributionRecords(ctx, other.GroupID.String(), nil, nil, nil, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("another operation's records listed")
	}

	facets, err := r.DistributionRecordFacets(ctx, g.GroupID.String())
	if err != nil || len(facets.Files) != 1 || *facets.Files[0] != (model.DistributionRecordFileFacet{FileID: granted.FileID.String(), FileName: "setup.exe", Records: 2}) ||
		len(facets.Channels) != 1 || *facets.Channels[0] != (model.DistributionRecordChannelFacet{Channel: "http-1", ChannelKind: "", Records: 2}) {
		t.Fatalf("facets: %+v, %v", facets, err)
	}
	if _, err := r.DistributionRecordFacets(ctx, other.GroupID.String()); err == nil {
		t.Fatal("another operation's facets")
	}
}

func TestEphemeralGroupFactoryDeleteGuard(t *testing.T) {
	opID := uuid.New()
	operatorID := uuid.New()
	taskID := uuid.New()
	otherTaskID := uuid.New()

	op := models.Operation{
		OperationID: opID,
		Members:     []models.OperationMember{{UserID: operatorID, Role: models.OperationRoleOperator}},
	}
	normalG := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "normal", Files: 1}
	otherEphG := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "other-eph", Files: 1, Ephemeral: true, OwnerTaskID: &otherTaskID}
	ownEphG := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "own-eph", Files: 1, Ephemeral: true, OwnerTaskID: &taskID}

	files := &fakeOperationFiles{groups: []models.OperationFileGroup{normalG, otherEphG, ownEphG}}
	r := NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
		if id == opID {
			return op, nil
		}
		return models.Operation{}, repository.ErrNotFound
	}}, nil)

	ftCtx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID: operatorID.String(),
		Roles:  []string{"user"},
		FactoryTask: &gqlctx.FactoryTaskInfo{
			TaskID:      taskID,
			OperationID: opID,
			Scopes:      []string{"files:read", "files:write"},
		},
	})

	// Non-ephemeral and another task's ephemeral group are rejected.
	if _, err := r.DeleteOperationFileGroup(ftCtx, normalG.GroupID.String()); err == nil {
		t.Fatal("expected forbidden deleting non-ephemeral group")
	}
	if _, err := r.DeleteOperationFileGroup(ftCtx, otherEphG.GroupID.String()); err == nil {
		t.Fatal("expected forbidden deleting another task's ephemeral group")
	}
	// Own ephemeral group is allowed.
	ok, err := r.DeleteOperationFileGroup(ftCtx, ownEphG.GroupID.String())
	if err != nil || !ok {
		t.Fatalf("expected own ephemeral group delete to succeed, got ok=%v err=%v", ok, err)
	}
}

type fakeBuildArtifacts struct {
	builds map[string]models.Build
	bytes  map[string][]byte
}

func (f *fakeBuildArtifacts) Build(_ context.Context, id string) (*models.Build, error) {
	b, ok := f.builds[id]
	if !ok {
		return nil, builds.ErrBuildNotFound
	}
	return &b, nil
}

func (f *fakeBuildArtifacts) OpenArtifact(_ context.Context, id string) (io.ReadCloser, *models.Build, error) {
	b, ok := f.builds[id]
	if !ok {
		return nil, nil, builds.ErrBuildNotFound
	}
	return io.NopCloser(bytes.NewReader(f.bytes[id])), &b, nil
}

func TestSendBuildArtifactsToDistribution(t *testing.T) {
	opID := uuid.New()
	otherOpID := uuid.New()
	operatorID := uuid.New()
	viewerID := uuid.New()

	op := models.Operation{
		OperationID: opID,
		Members: []models.OperationMember{
			{UserID: operatorID, Role: models.OperationRoleOperator},
			{UserID: viewerID, Role: models.OperationRoleViewer},
		},
	}
	existingGroup := models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: "dropzone", Files: 1}
	otherGroup := models.OperationFileGroup{GroupID: uuid.New(), OperationID: otherOpID, Name: "other", Files: 1}

	b1 := models.Build{
		BuildID:     uuid.New(),
		OperationID: opID,
		State:       models.BuildStateSucceeded,
		Artifact:    &models.BuildArtifact{Filename: "payload.zip", Size: 5, ObjectKey: "k1"},
	}
	b2 := models.Build{
		BuildID:     uuid.New(),
		OperationID: opID,
		State:       models.BuildStateSucceeded,
		Artifact:    &models.BuildArtifact{Filename: "loader.exe", Size: 6, ObjectKey: "k2"},
	}
	deletedArt := models.Build{
		BuildID:     uuid.New(),
		OperationID: opID,
		State:       models.BuildStateSucceeded,
		Artifact:    &models.BuildArtifact{Filename: "gone.zip", Size: 3, Deleted: true},
	}
	otherBuild := models.Build{
		BuildID:     uuid.New(),
		OperationID: otherOpID,
		State:       models.BuildStateSucceeded,
		Artifact:    &models.BuildArtifact{Filename: "secret.zip", Size: 3},
	}

	files := &fakeOperationFiles{groups: []models.OperationFileGroup{existingGroup, otherGroup}}
	art := &fakeBuildArtifacts{
		builds: map[string]models.Build{
			b1.BuildID.String():         b1,
			b2.BuildID.String():         b2,
			deletedArt.BuildID.String(): deletedArt,
			otherBuild.BuildID.String(): otherBuild,
		},
		bytes: map[string][]byte{
			b1.BuildID.String(): []byte("hello"),
			b2.BuildID.String(): []byte("world!"),
		},
	}
	r := WithOperationFileBuildArtifacts(
		NewOperationFileResolver(files, &mockOpRepo{findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			if id == opID {
				return op, nil
			}
			return models.Operation{}, repository.ErrNotFound
		}}, nil),
		art,
	)

	opCtx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operatorID.String(), Username: "alice", Roles: []string{"user"}})
	viewCtx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: viewerID.String(), Username: "bob", Roles: []string{"user"}})

	strPtr := func(s string) *string { return &s }

	// Bulk send into a new group: both files land in the same newly created group, with optional rename.
	out, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{
		{BuildID: b1.BuildID.String(), FileName: strPtr("invoice.zip")},
		{BuildID: b2.BuildID.String()},
	}, nil, strPtr("Q4 campaign"))
	if err != nil {
		t.Fatalf("bulk send to new group: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 files, got %d", len(out))
	}
	if out[0].GroupID != out[1].GroupID {
		t.Fatalf("expected both files in same new group, got %s vs %s", out[0].GroupID, out[1].GroupID)
	}
	if out[0].Name != "invoice.zip" || out[1].Name != "loader.exe" {
		t.Fatalf("unexpected names: %q, %q", out[0].Name, out[1].Name)
	}
	if got := string(files.blobs[uuid.MustParse(out[0].ID)]); got != "hello" {
		t.Fatalf("blob 0: got %q, want %q", got, "hello")
	}
	if got := string(files.blobs[uuid.MustParse(out[1].ID)]); got != "world!" {
		t.Fatalf("blob 1: got %q, want %q", got, "world!")
	}

	// Send into an existing group.
	out2, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{
		{BuildID: b1.BuildID.String()},
	}, strPtr(existingGroup.GroupID.String()), nil)
	if err != nil || len(out2) != 1 || out2[0].GroupID != existingGroup.GroupID.String() {
		t.Fatalf("existing group send: out=%+v err=%v", out2, err)
	}

	// Viewer cannot send.
	if _, err := r.SendBuildArtifactsToDistribution(viewCtx, opID.String(), []*model.SendBuildArtifactInput{{BuildID: b1.BuildID.String()}}, strPtr(existingGroup.GroupID.String()), nil); err == nil {
		t.Fatal("expected viewer to be forbidden")
	}
	// Deleted artifact rejected.
	if _, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{{BuildID: deletedArt.BuildID.String()}}, strPtr(existingGroup.GroupID.String()), nil); err == nil {
		t.Fatal("expected deleted artifact to be rejected")
	}
	// Cross-operation build rejected.
	if _, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{{BuildID: otherBuild.BuildID.String()}}, strPtr(existingGroup.GroupID.String()), nil); err == nil {
		t.Fatal("expected cross-operation build to be rejected")
	}
	// Cross-operation group rejected.
	if _, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{{BuildID: b1.BuildID.String()}}, strPtr(otherGroup.GroupID.String()), nil); err == nil {
		t.Fatal("expected cross-operation group to be rejected")
	}
	// Providing both groupId and groupName rejected.
	if _, err := r.SendBuildArtifactsToDistribution(opCtx, opID.String(), []*model.SendBuildArtifactInput{{BuildID: b1.BuildID.String()}}, strPtr(existingGroup.GroupID.String()), strPtr("both")); err == nil {
		t.Fatal("expected both groupId and groupName to be rejected")
	}
}
