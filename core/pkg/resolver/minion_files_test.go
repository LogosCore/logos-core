package resolver

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// fakeKindFiles are an operation's files in memory, listed as the
// repository's ListByKind lists them: newest first, after a cursor.
type fakeKindFiles struct {
	TaskFiles
	files []models.MinionFile
}

func (f *fakeKindFiles) Files(_ context.Context, op uuid.UUID, kind string, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error) {
	return f.list(op, nil, nil, kind, before, limit)
}

func (f *fakeKindFiles) SessionFiles(_ context.Context, op, session uuid.UUID, kind string, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error) {
	return f.list(op, nil, &session, kind, before, limit)
}

func (f *fakeKindFiles) MachineFiles(_ context.Context, op uuid.UUID, machine, kind string, session *uuid.UUID, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error) {
	return f.list(op, &machine, session, kind, before, limit)
}

func (f *fakeKindFiles) CountFiles(_ context.Context, op uuid.UUID, kind string, machine *string, session *uuid.UUID) (int64, error) {
	var n int64
	for _, x := range f.files {
		if x.OperationID == op && (machine == nil || x.Machine == *machine) && (session == nil || x.SessionID == *session) && x.Kind == kind {
			n++
		}
	}
	return n, nil
}

func (f *fakeKindFiles) FileByID(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	for _, file := range f.files {
		if file.FileID == id {
			out := file
			return &out, nil
		}
	}
	return nil, nil
}

func (f *fakeKindFiles) DeleteScreenshot(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	for i, file := range f.files {
		if file.FileID != id {
			continue
		}
		if file.Kind != models.MinionFileKindScreenshot || file.State != models.MinionFileComplete {
			return nil, minionfiles.ErrScreenshotDelete
		}
		f.files = append(f.files[:i], f.files[i+1:]...)
		return &file, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeKindFiles) list(op uuid.UUID, machine *string, session *uuid.UUID, kind string, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error) {
	var out []models.MinionFile
	for _, x := range f.files {
		after := before == nil || x.CreateAt.Before(before.CreateAt) ||
			(x.CreateAt.Equal(before.CreateAt) && x.FileID.String() < before.FileID.String())
		if x.OperationID == op && (machine == nil || x.Machine == *machine) && (session == nil || x.SessionID == *session) && x.Kind == kind && after {
			out = append(out, x)
		}
	}
	slices.SortFunc(out, func(a, b models.MinionFile) int {
		if c := b.CreateAt.Compare(a.CreateAt); c != 0 {
			return c
		}
		return -compareStrings(a.FileID.String(), b.FileID.String())
	})
	return out[:min(int64(len(out)), limit)], nil
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// An operation's screenshots, every session's, a page at a time, newest
// first, for a viewer of the operation: each with its task, session, size
// in pixels and thumbnail. Only the kinds core marks are asked for.
func TestMinionFiles(t *testing.T) {
	viewer := uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{{UserID: viewer, Role: models.OperationRoleViewer}}}
	at := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	files := &fakeKindFiles{}
	for i := range 3 {
		files.files = append(files.files, models.MinionFile{FileID: uuid.New(), OperationID: op.OperationID, SessionID: uuid.New(),
			TaskID: uuid.New(), Kind: models.MinionFileKindScreenshot, Name: "screen.png", Total: 1000, Received: 1000,
			State: models.MinionFileComplete, ContentType: "image/png", Width: 1920, Height: 1080, Thumb: i != 1})
		files.files[i].CreateAt = at.Add(time.Duration(i) * time.Minute)
		files.files[i].Machine = "linux-machine-id:machine-a"
		if i == 1 {
			files.files[i].Machine = "linux-machine-id:machine-b"
		}
	}
	// A download is no screenshot.
	files.files = append(files.files, models.MinionFile{FileID: uuid.New(), OperationID: op.OperationID, Name: "/etc/hosts"})
	r := &minionTaskResolver{files: files,
		operationRepo: &mockOpRepo{findByIDFn: func(context.Context, uuid.UUID) (models.Operation, error) { return op, nil }}}
	as := func(user uuid.UUID) context.Context {
		ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
		return gqlctx.WithOperationMemo(ctx)
	}

	two := 2
	page, err := r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, nil, nil, &two, nil)
	if err != nil || len(page.Nodes) != 2 || page.Nodes[0].ID != files.files[2].FileID.String() ||
		page.Nodes[1].ID != files.files[1].FileID.String() || page.PageInfo.StartCursor == nil {
		t.Fatalf("first page %+v %v", page, err)
	}
	got := page.Nodes[0]
	if got.Kind == nil || *got.Kind != "screenshot" || got.Width == nil || *got.Width != 1920 || *got.Height != 1080 ||
		!got.Thumb || page.Nodes[1].Thumb || got.TaskID == nil || *got.TaskID != files.files[2].TaskID.String() ||
		got.SessionID == nil || got.Machine == nil || *got.Machine != "linux-machine-id:machine-a" || got.Display != nil {
		t.Errorf("a screenshot %+v", got)
	}
	page, err = r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, nil, nil, &two, page.PageInfo.StartCursor)
	if err != nil || len(page.Nodes) != 1 || page.Nodes[0].ID != files.files[0].FileID.String() || page.PageInfo.StartCursor != nil {
		t.Fatalf("last page %+v %v", page, err)
	}

	bad := "x"
	session := files.files[2].SessionID.String()
	page, err = r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, nil, &session, &two, nil)
	if err != nil || len(page.Nodes) != 1 || page.Nodes[0].ID != files.files[2].FileID.String() {
		t.Fatalf("one session's files %+v %v", page, err)
	}
	machine := "linux-machine-id:machine-a"
	page, err = r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, &machine, nil, &two, nil)
	if err != nil || len(page.Nodes) != 2 || page.Nodes[0].ID != files.files[2].FileID.String() || page.Nodes[1].ID != files.files[0].FileID.String() {
		t.Fatalf("one machine's files %+v %v", page, err)
	}
	page, err = r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, &machine, &session, &two, nil)
	if err != nil || len(page.Nodes) != 1 || page.Nodes[0].ID != files.files[2].FileID.String() {
		t.Fatalf("one session of the machine's files %+v %v", page, err)
	}
	if _, err := r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, nil, &bad, nil, nil); err == nil {
		t.Error("a bad session ID")
	}

	if _, err := r.MinionFiles(as(viewer), op.OperationID.String(), models.MinionFileKindScreenshot, nil, nil, nil, &bad); err == nil {
		t.Error("a bad cursor")
	}
	if _, err := r.MinionFiles(as(viewer), op.OperationID.String(), "download", nil, nil, nil, nil); err == nil {
		t.Error("a kind core does not mark")
	}
	if _, err := r.MinionFiles(as(uuid.New()), op.OperationID.String(), models.MinionFileKindScreenshot, nil, nil, nil, nil); err == nil {
		t.Error("listed for one not in the operation")
	}
}

func TestDeleteScreenshot(t *testing.T) {
	operator, viewer := uuid.New(), uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{
		{UserID: operator, Role: models.OperationRoleOperator},
		{UserID: viewer, Role: models.OperationRoleViewer},
	}}
	completeID, incompleteID, downloadID := uuid.New(), uuid.New(), uuid.New()
	files := &fakeKindFiles{files: []models.MinionFile{
		{FileID: completeID, OperationID: op.OperationID, Kind: models.MinionFileKindScreenshot, State: models.MinionFileComplete},
		{FileID: incompleteID, OperationID: op.OperationID, Kind: models.MinionFileKindScreenshot, State: models.MinionFileReceiving},
		{FileID: downloadID, OperationID: op.OperationID, State: models.MinionFileComplete},
	}}
	r := &minionTaskResolver{files: files,
		operationRepo: &mockOpRepo{findByIDFn: func(context.Context, uuid.UUID) (models.Operation, error) { return op, nil }}}
	as := func(user uuid.UUID) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
	}
	agent := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: operator.String(),
		Agent: &gqlctx.AgentInfo{AgentKeyID: "a-1", MaxRole: models.OperationRoleAdmin, OperationScopes: []uuid.UUID{op.OperationID}}})

	if _, err := r.DeleteScreenshot(as(viewer), completeID.String()); err == nil {
		t.Fatal("a viewer deleted a screenshot")
	}
	if _, err := r.DeleteScreenshot(agent, completeID.String()); err == nil {
		t.Fatal("an agent key deleted a screenshot")
	}
	if _, err := r.DeleteScreenshot(as(operator), incompleteID.String()); err == nil {
		t.Fatal("deleted an incomplete screenshot")
	}
	if _, err := r.DeleteScreenshot(as(operator), downloadID.String()); err == nil {
		t.Fatal("deleted a host download through the screenshot mutation")
	}
	if ok, err := r.DeleteScreenshot(as(operator), completeID.String()); !ok || err != nil {
		t.Fatalf("operator delete: %v, %v", ok, err)
	}
	if _, err := r.DeleteScreenshot(as(operator), completeID.String()); err == nil {
		t.Fatal("deleted the same screenshot twice")
	}
}
