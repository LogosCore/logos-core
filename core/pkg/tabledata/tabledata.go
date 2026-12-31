// Package tabledata is a table task's table as the web app reads it (docs:
// contracts/task-results-and-actions.md, table): joined from the task's
// parts (the first part's title and columns, every part's rows in seq
// order), searched, sorted by a column as its type orders, a page at a time,
// and written as CSV. Core orders the whole table for each page, as it does
// a process list.
package tabledata

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Table is a task's table, joined: every row as long as the columns, a cell
// nil when empty.
type Table struct {
	Title   string
	Columns []protocol.TableColumn
	Rows    [][]any
}

// ErrNoTable is a task whose parts have no first part with the columns.
var ErrNoTable = errors.New("the task's data has no first part with the columns")

// Read is a table task's table, from its parts in seq order: the first
// part's (seq 0) title and columns, the rows of every part appended, each
// checked against the columns and padded to them.
func Read(parts []models.MinionTaskPart) (*Table, error) {
	var t *Table
	for _, part := range parts {
		if len(part.DataCBOR) == 0 {
			continue
		}
		p, err := protocol.ReadTable(part.Seq, part.DataCBOR)
		if err != nil {
			return nil, fmt.Errorf("part %d: %w", part.Seq, err)
		}
		if part.Seq == 0 {
			t = &Table{Title: p.Title, Columns: p.Columns}
		}
		if t == nil {
			return nil, ErrNoTable
		}
		head := protocol.Table{Columns: t.Columns}
		if err := head.CheckRows(p.Rows); err != nil {
			return nil, fmt.Errorf("part %d: table: %w", part.Seq, err)
		}
		for _, row := range p.Rows {
			full := make([]any, len(t.Columns))
			copy(full, row)
			t.Rows = append(t.Rows, full)
		}
	}
	if t == nil {
		return nil, ErrNoTable
	}
	return t, nil
}

// Label is a column's header: its label, else its key.
func Label(c protocol.TableColumn) string {
	if c.Label != "" {
		return c.Label
	}
	return c.Key
}

// Query is what a page asks: a search (every word in one cell or another,
// case aside), the key of the column it is sorted by (none: the data's
// order) and its way, the cursor it follows (none: the first page), and how
// many rows.
type Query struct {
	Search string
	Sort   string
	Desc   bool
	After  string
	First  int
}

// Row is a row as a page shows it: its place in the table's rows, and its
// cells.
type Row struct {
	Index int
	Cells []any
}

// Page is a page of rows: Total is how many rows match, More whether rows
// follow the page.
type Page struct {
	Rows  []Row
	Total int
	More  bool
	start int
}

// Cursor is the cursor after the page's i-th row.
func (p Page) Cursor(i int) string { return strconv.Itoa(p.start + i + 1) }

// ErrBadCursor is a cursor that does not read; ErrNoColumn, a sort by a key
// the table has no column of.
var (
	ErrBadCursor = errors.New("invalid cursor")
	ErrNoColumn  = errors.New("no such column")
)

// List keeps the rows q's search matches, sorts them as q says (empty cells
// last either way; rows that sort alike in the data's order), and gives the
// page after q's cursor.
func List(t *Table, q Query) (Page, error) {
	from := 0
	if q.After != "" {
		n, err := strconv.Atoi(q.After)
		if err != nil || n < 0 {
			return Page{}, ErrBadCursor
		}
		from = n
	}
	col := -1
	if q.Sort != "" {
		col = slices.IndexFunc(t.Columns, func(c protocol.TableColumn) bool { return c.Key == q.Sort })
		if col < 0 {
			return Page{}, ErrNoColumn
		}
	}
	words := strings.Fields(strings.ToLower(q.Search))
	rows := make([]Row, 0, len(t.Rows))
	for i, cells := range t.Rows {
		if matches(t, cells, words) {
			rows = append(rows, Row{Index: i, Cells: cells})
		}
	}
	if col >= 0 {
		typ := t.Columns[col].Type
		slices.SortStableFunc(rows, func(a, b Row) int {
			x, y := a.Cells[col], b.Cells[col]
			switch {
			case x == nil && y == nil:
				return 0
			case x == nil:
				return 1
			case y == nil:
				return -1
			}
			c := compare(typ, x, y)
			if q.Desc {
				c = -c
			}
			return c
		})
	}
	page := Page{Total: len(rows), start: min(from, len(rows))}
	end := min(page.start+max(q.First, 0), len(rows))
	page.Rows, page.More = rows[page.start:end], end < len(rows)
	return page, nil
}

// matches reports whether every word is in one of the row's cells, as text,
// case aside.
func matches(t *Table, cells []any, words []string) bool {
	if len(words) == 0 {
		return true
	}
	texts := make([]string, len(cells))
	for i, c := range cells {
		texts[i] = strings.ToLower(Text(t.Columns[i].Type, c))
	}
	for _, w := range words {
		if !slices.ContainsFunc(texts, func(s string) bool { return strings.Contains(s, w) }) {
			return false
		}
	}
	return true
}

// compare orders two cells of a column of typ, neither empty: numbers by
// value, booleans false first, text case aside.
func compare(typ protocol.FieldType, x, y any) int {
	switch typ {
	case protocol.FieldInt, protocol.FieldNumber, protocol.FieldBytes, protocol.FieldDuration, protocol.FieldDatetime:
		a, aok := protocol.CellNumber(x)
		b, bok := protocol.CellNumber(y)
		if aok && bok {
			return cmp.Compare(a, b)
		}
	case protocol.FieldBool:
		a, _ := x.(bool)
		b, _ := y.(bool)
		switch {
		case a == b:
			return 0
		case !a:
			return -1
		}
		return 1
	}
	return cmp.Compare(strings.ToLower(Text(typ, x)), strings.ToLower(Text(typ, y)))
}

// Text is a cell's value as text: "" for an empty one, a datetime as RFC
// 3339 (UTC), any other as it is (an integer's digits, a float's shortest
// form, true or false).
func Text(typ protocol.FieldType, cell any) string {
	switch c := cell.(type) {
	case nil:
		return ""
	case string:
		return c
	case bool:
		return strconv.FormatBool(c)
	case float64:
		return strconv.FormatFloat(c, 'g', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(c), 'g', -1, 32)
	case uint64:
		if typ == protocol.FieldDatetime {
			if n, ok := protocol.CellInt(c); ok {
				return time.Unix(n, 0).UTC().Format(time.RFC3339)
			}
		}
		return strconv.FormatUint(c, 10)
	}
	if n, ok := protocol.CellInt(cell); ok {
		if typ == protocol.FieldDatetime {
			return time.Unix(n, 0).UTC().Format(time.RFC3339)
		}
		return strconv.FormatInt(n, 10)
	}
	return fmt.Sprint(cell)
}

// CSVText is a cell as a CSV of the host's values writes it: as Text
// does, a text cell a spreadsheet would take as a formula (one that starts
// with =, +, -, @, a tab or a carriage return) starting with a ' instead.
func CSVText(typ protocol.FieldType, cell any) string {
	s := Text(typ, cell)
	if _, text := cell.(string); text && s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		s = "'" + s
	}
	return s
}

// WriteCSV writes the table as CSV: a header of the columns' labels, then
// each row's cells as Text writes them. A text cell that a spreadsheet would
// take as a formula (it starts with =, +, -, @, a tab or a carriage return)
// starts with a ' instead: the table's values are the host's, which nobody
// here controls.
func WriteCSV(w io.Writer, t *Table) error {
	return writeDelimited(w, t, ',')
}

// WriteTSV writes the table as tab-separated values (TSV) with the same header,
// cell formatting, quoting, and spreadsheet formula escaping as WriteCSV.
func WriteTSV(w io.Writer, t *Table) error {
	return writeDelimited(w, t, '\t')
}

func writeDelimited(w io.Writer, t *Table, comma rune) error {
	out := csv.NewWriter(w)
	out.Comma = comma
	header := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		header[i] = Label(c)
	}
	if err := out.Write(header); err != nil {
		return err
	}
	record := make([]string, len(t.Columns))
	for _, row := range t.Rows {
		for i, cell := range row {
			record[i] = CSVText(t.Columns[i].Type, cell)
		}
		if err := out.Write(record); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}
