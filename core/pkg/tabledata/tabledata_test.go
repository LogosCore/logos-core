package tabledata

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func part(t *testing.T, seq uint64, tb protocol.Table) models.MinionTaskPart {
	t.Helper()
	data, err := protocol.ResultData(tb)
	if err != nil {
		t.Fatal(err)
	}
	return models.MinionTaskPart{Seq: seq, DataCBOR: data}
}

var columns = []protocol.TableColumn{
	{Key: "name", Label: "Name", Type: protocol.FieldString},
	{Key: "size", Type: protocol.FieldBytes},
	{Key: "admin", Type: protocol.FieldBool},
	{Key: "seen", Label: "Last seen", Type: protocol.FieldDatetime},
}

// The first part's title and columns, every part's rows appended in seq
// order, each padded to the columns; a part with no data is skipped.
func TestRead(t *testing.T) {
	tb, err := Read([]models.MinionTaskPart{
		part(t, 0, protocol.Table{Title: "Accounts", Columns: columns, Rows: [][]any{{"ann", uint64(300), true, int64(1793347920)}}}),
		{Seq: 1, Out: []byte("progress")},
		part(t, 2, protocol.Table{Rows: [][]any{{"Bob", uint64(20)}, {"carl", nil, false, int64(1793000000)}}}),
	})
	if err != nil || tb.Title != "Accounts" || len(tb.Columns) != 4 || len(tb.Rows) != 3 {
		t.Fatalf("read %+v %v", tb, err)
	}
	if r := tb.Rows[1]; len(r) != 4 || r[0] != "Bob" || r[2] != nil || r[3] != nil {
		t.Fatalf("a short row padded: %v", r)
	}
	if _, err := Read([]models.MinionTaskPart{part(t, 1, protocol.Table{Rows: [][]any{{"x"}}})}); !errors.Is(err, ErrNoTable) {
		t.Fatalf("no first part: %v", err)
	}
	// A later part's row that does not fit the first part's columns.
	_, err = Read([]models.MinionTaskPart{part(t, 0, protocol.Table{Columns: columns}), part(t, 1, protocol.Table{Rows: [][]any{{"x", "big"}}})})
	if err == nil || !strings.Contains(err.Error(), "part 1") || !strings.Contains(err.Error(), `column "size"`) {
		t.Fatalf("a row that does not fit: %v", err)
	}
}

func table() *Table {
	return &Table{Columns: columns, Rows: [][]any{
		{"ann", uint64(300), true, int64(1793347920)},
		{"Bob", uint64(20), nil, nil},
		{"carl", nil, false, int64(1793000000)},
		{"dave", uint64(4000), false, int64(1794000000)},
	}}
}

func names(p Page) string {
	var out []string
	for _, r := range p.Rows {
		out = append(out, r.Cells[0].(string))
	}
	return strings.Join(out, " ")
}

// Sorted by a column as its type orders (sizes by size, text case aside,
// false before true), empty cells last either way; searched by every word
// in one cell or another; a page at a time.
func TestList(t *testing.T) {
	tb := table()
	for _, c := range []struct {
		q    Query
		want string
	}{
		{Query{First: 10}, "ann Bob carl dave"},
		{Query{Sort: "size", First: 10}, "Bob ann dave carl"},
		{Query{Sort: "size", Desc: true, First: 10}, "dave ann Bob carl"},
		{Query{Sort: "name", Desc: true, First: 10}, "dave carl Bob ann"},
		{Query{Sort: "admin", First: 10}, "carl dave ann Bob"},
		{Query{Sort: "seen", Desc: true, First: 10}, "dave ann carl Bob"},
		{Query{Search: "BOB", First: 10}, "Bob"},
		{Query{Search: "4000 da", First: 10}, "dave"},
		{Query{Search: "true ann", First: 10}, "ann"},
		{Query{Search: "2026-10", First: 10}, "ann carl"},
		{Query{Search: "ann bob", First: 10}, ""},
	} {
		p, err := List(tb, c.q)
		if err != nil || names(p) != c.want {
			t.Errorf("%+v: %q %v, want %q", c.q, names(p), err, c.want)
		}
	}
	first, _ := List(tb, Query{Sort: "size", First: 2})
	if names(first) != "Bob ann" || !first.More || first.Total != 4 || first.Rows[0].Index != 1 {
		t.Fatalf("first page: %+v", first)
	}
	next, _ := List(tb, Query{Sort: "size", First: 2, After: first.Cursor(1)})
	if names(next) != "dave carl" || next.More {
		t.Fatalf("next page: %+v", next)
	}
	if _, err := List(tb, Query{Sort: "nope"}); !errors.Is(err, ErrNoColumn) {
		t.Fatalf("a column it has not: %v", err)
	}
	if _, err := List(tb, Query{After: "x"}); !errors.Is(err, ErrBadCursor) {
		t.Fatalf("a bad cursor: %v", err)
	}
}

// CSV: the labels, then each cell's value (a datetime as RFC 3339, an empty
// cell empty); text a spreadsheet would run starts with a '.
func TestWriteCSV(t *testing.T) {
	tb := table()
	tb.Rows = append(tb.Rows, []any{"=HYPERLINK(\"http://x\")", uint64(1), true, nil}, []any{"-2+3", nil, nil, nil})
	var b bytes.Buffer
	if err := WriteCSV(&b, tb); err != nil {
		t.Fatal(err)
	}
	want := "Name,size,admin,Last seen\n" +
		"ann,300,true,2026-10-30T08:12:00Z\n" +
		"Bob,20,,\n" +
		"carl,,false,2026-10-26T07:33:20Z\n" +
		"dave,4000,false,2026-11-06T21:20:00Z\n" +
		"\"'=HYPERLINK(\"\"http://x\"\")\",1,true,\n" +
		"'-2+3,,,\n"
	if b.String() != want {
		t.Fatalf("csv:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestWriteTSV(t *testing.T) {
	tb := table()
	tb.Rows = append(tb.Rows,
		[]any{"=HYPERLINK(\"http://x\")", uint64(1), true, nil},
		[]any{"col\twith\ttabs", uint64(2), false, nil},
	)
	var b bytes.Buffer
	if err := WriteTSV(&b, tb); err != nil {
		t.Fatal(err)
	}
	want := "Name\tsize\tadmin\tLast seen\n" +
		"ann\t300\ttrue\t2026-10-30T08:12:00Z\n" +
		"Bob\t20\t\t\n" +
		"carl\t\tfalse\t2026-10-26T07:33:20Z\n" +
		"dave\t4000\tfalse\t2026-11-06T21:20:00Z\n" +
		"\"'=HYPERLINK(\"\"http://x\"\")\"\t1\ttrue\t\n" +
		"\"col\twith\ttabs\"\t2\tfalse\t\n"
	if b.String() != want {
		t.Fatalf("tsv:\n%s\nwant:\n%s", b.String(), want)
	}
}
