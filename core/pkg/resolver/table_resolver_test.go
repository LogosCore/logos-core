package resolver

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A table task's table, a page at a time, for a viewer of its operation:
// its title and columns (a label, else the key), rows by the JSON mapping
// (a big integer as its digits), sorted and searched; not whole once its
// data was cut; refused for one not in the operation, a task of another
// result or with a data problem, a column it has not, a page of none.
func TestMinionTaskTable(t *testing.T) {
	viewer := uuid.New()
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{{UserID: viewer, Role: models.OperationRoleViewer}}}
	session := models.MinionSession{SessionID: uuid.New(), OperationID: op.OperationID}
	task := models.MinionTask{TaskID: uuid.New(), SessionID: session.SessionID, OperationID: op.OperationID, Result: protocol.ResultTable}
	head, err := protocol.ResultData(protocol.Table{Title: "Accounts", Columns: []protocol.TableColumn{
		{Key: "name", Label: "Name", Type: protocol.FieldString}, {Key: "size", Type: protocol.FieldBytes, Unit: "B"}},
		Rows: [][]any{{"ann", uint64(1) << 60}, {"bob", uint64(2)}}})
	if err != nil {
		t.Fatal(err)
	}
	more, err := protocol.ResultData(protocol.Table{Rows: [][]any{{"carl"}}})
	if err != nil {
		t.Fatal(err)
	}
	tasks := &taskParts{oneTask: oneTask{task: task}, parts: []models.MinionTaskPart{{Seq: 0, DataCBOR: head}, {Seq: 1, DataCBOR: more}}}
	r := &minionTaskResolver{tasks: tasks, sessions: oneSession{session: session},
		operationRepo: &mockOpRepo{findByIDFn: func(context.Context, uuid.UUID) (models.Operation, error) { return op, nil }}}
	as := func(user uuid.UUID) context.Context {
		return gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: user.String(), Roles: []string{"user"}})
	}
	id := task.TaskID.String()
	two := 2
	page, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, &two, nil)
	if err != nil || *page.Title != "Accounts" || page.TotalCount != 3 || len(page.Edges) != 2 || !page.PageInfo.HasNextPage || !page.Whole {
		t.Fatalf("first page %+v %v", page, err)
	}
	if c := page.Columns; len(c) != 2 || c[0].Label != "Name" || c[1].Label != "size" || c[1].Type != "bytes" || *c[1].Unit != "B" || c[0].Unit != nil {
		t.Fatalf("columns %+v %+v", c[0], c[1])
	}
	if row := page.Edges[0].Node; row.Index != 0 || row.Cells[0] != "ann" || row.Cells[1] != "1152921504606846976" {
		t.Fatalf("a big size by its digits: %+v", row)
	}
	rest, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, &two, page.PageInfo.EndCursor)
	if err != nil || len(rest.Edges) != 1 || rest.Edges[0].Node.Cells[0] != "carl" || rest.Edges[0].Node.Cells[1] != nil {
		t.Fatalf("the page after %+v %v", rest, err)
	}
	size, desc, search := "size", true, "B"
	sorted, err := r.MinionTaskTable(as(viewer), id, nil, &size, &desc, nil, nil)
	if err != nil || sorted.Edges[0].Node.Cells[0] != "ann" || sorted.Edges[2].Node.Cells[0] != "carl" {
		t.Fatalf("sorted by size %+v %v", sorted, err)
	}
	if found, err := r.MinionTaskTable(as(viewer), id, &search, nil, nil, nil, nil); err != nil || found.TotalCount != 1 || found.Edges[0].Node.Index != 1 {
		t.Fatalf("searched %+v %v", found, err)
	}

	bad := func(name, want string, call func() error) {
		t.Helper()
		if err := call(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	nope, zero := "nope", 0
	bad("another's", "", func() error { _, err := r.MinionTaskTable(as(uuid.New()), id, nil, nil, nil, nil, nil); return err })
	bad("a column it has not", "no column nope", func() error { _, err := r.MinionTaskTable(as(viewer), id, nil, &nope, nil, nil, nil); return err })
	bad("a page of none", "must be positive", func() error { _, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, &zero, nil); return err })
	tasks.task.DataTruncated = true
	if cut, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, nil, nil); err != nil || cut.Whole {
		t.Fatalf("cut: %+v %v", cut, err)
	}
	tasks.task.DataProblem = "part 1: table: row 0"
	bad("a data problem", "does not fit table", func() error { _, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, nil, nil); return err })
	tasks.task.DataProblem, tasks.task.Result = "", protocol.ResultProcessList
	bad("another result", "not a table", func() error { _, err := r.MinionTaskTable(as(viewer), id, nil, nil, nil, nil, nil); return err })
}
