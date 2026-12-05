package resolver

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/tabledata"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A table task's table as its view pages it (docs:
// contracts/task-results-and-actions.md, table): joined from the task's
// parts, searched, sorted and paged by core (pkg/tabledata).

const (
	defaultTablePage = 50
	maxTablePage     = 2000
)

// MinionTaskTable is a page of a table task's rows, with its title and
// columns, for a viewer of its session's operation.
func (r *minionTaskResolver) MinionTaskTable(ctx context.Context, taskID string, search, sort *string, desc *bool, first *int,
	after *string) (*model.MinionTaskTable, error) {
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
	if t.Result != protocol.ResultTable {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's result is not a table")
	}
	if t.DataProblem != "" {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's data does not fit table: "+t.DataProblem)
	}
	q := tabledata.Query{First: defaultTablePage}
	if first != nil {
		if *first <= 0 {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "'first' must be positive")
		}
		q.First = min(*first, maxTablePage)
	}
	if search != nil {
		q.Search = *search
	}
	if sort != nil {
		q.Sort = *sort
	}
	if desc != nil {
		q.Desc = *desc
	}
	if after != nil {
		q.After = *after
	}
	parts, err := r.parts(ctx, taskID)
	if err != nil {
		return nil, err
	}
	tb, err := tabledata.Read(parts)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the task's data does not fit table: "+err.Error())
	}
	page, err := tabledata.List(tb, q)
	switch {
	case errors.Is(err, tabledata.ErrBadCursor):
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid cursor")
	case errors.Is(err, tabledata.ErrNoColumn):
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the table has no column "+q.Sort)
	case err != nil:
		return nil, err
	}
	out := &model.MinionTaskTable{Columns: make([]*model.MinionTableColumn, len(tb.Columns)), Edges: []*model.MinionTableRowEdge{},
		TotalCount: page.Total, Whole: !t.DataTruncated && t.MissingParts() == 0,
		PageInfo: &pagination.PageInfo{HasNextPage: page.More, HasPreviousPage: q.After != ""}}
	if tb.Title != "" {
		out.Title = &tb.Title
	}
	for i, c := range tb.Columns {
		col := &model.MinionTableColumn{Key: c.Key, Label: tabledata.Label(c), Type: string(c.Type)}
		if c.Unit != "" {
			unit := c.Unit
			col.Unit = &unit
		}
		out.Columns[i] = col
	}
	for i, row := range page.Rows {
		cells := make([]any, len(row.Cells))
		for j, cell := range row.Cells {
			cells[j] = taskdata.Value(cell)
		}
		out.Edges = append(out.Edges, &model.MinionTableRowEdge{Node: &model.MinionTableRow{Index: row.Index, Cells: cells}, Cursor: page.Cursor(i)})
	}
	if n := len(out.Edges); n > 0 {
		out.PageInfo.StartCursor, out.PageInfo.EndCursor = &out.Edges[0].Cursor, &out.Edges[n-1].Cursor
	}
	return out, nil
}
