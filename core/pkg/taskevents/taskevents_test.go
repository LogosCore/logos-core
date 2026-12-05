package taskevents

import (
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A part keeps its data without its events; one with nothing else keeps
// none, and data that does not read stays whole for the check.
func TestSplit(t *testing.T) {
	data, err := protocol.ResultData(protocol.EventSequence{Title: "t", Types: []protocol.EventType{{Key: "a"}}, Events: [][]any{{uint64(1), "a"}}})
	if err != nil {
		t.Fatal(err)
	}
	head := Split(0, data)
	s, err := protocol.ReadEventSequence(0, head)
	if err != nil || s.Title != "t" || len(s.Types) != 1 || len(s.Events) != 0 {
		t.Fatalf("head %+v %v", s, err)
	}
	only, _ := protocol.ResultData(protocol.EventSequence{Events: [][]any{{uint64(1), "a"}}})
	if Split(3, only) != nil {
		t.Fatal("a part of events alone keeps data")
	}
	none, _ := protocol.ResultData(protocol.EventSequence{Title: "t"})
	if string(Split(0, none)) != string(none) {
		t.Fatal("a part without events changed")
	}
	// A title past the first part: kept whole, for the check to flag.
	late, _ := protocol.ResultData(protocol.EventSequence{Title: "t", Events: [][]any{{uint64(1), "a"}}})
	if string(Split(2, late)) != string(late) {
		t.Fatal("a part that does not fit lost its events")
	}
	bad := []byte{0x83, 1, 2, 3}
	if string(Split(0, bad)) != string(bad) {
		t.Fatal("data that is no map changed")
	}
}

// An event read against the task's types: kept and marked when it does not
// fit, pending when its type has not come, its search text its label and
// cells.
func TestEvent(t *testing.T) {
	types := &models.MinionTaskEvents{Types: []protocol.EventType{{Key: "level", Label: "Battery level",
		Fields: []protocol.TableColumn{{Key: "pct", Type: protocol.FieldInt}, {Key: "at", Type: protocol.FieldDatetime}}}}}
	good := Event(types, []any{uint64(5), "level", uint64(80), int64(0)})
	if good.Problem != "" || good.Pending || good.Time != 5 || good.SearchText != "Battery level\n80\n1970-01-01T00:00:00Z" {
		t.Fatalf("good %+v", good)
	}
	if cells := Cells(good, 3); len(cells) != 3 || cells[2] != nil {
		t.Fatalf("cells padded: %v", cells)
	}
	if bad := Event(types, []any{uint64(5), "level", "eighty"}); !strings.Contains(bad.Problem, `field "pct"`) || bad.SearchText == "" {
		t.Fatalf("bad %+v", bad)
	}
	if late := Event(types, []any{uint64(5), "usb", "a"}); !late.Pending || late.Problem != "" {
		t.Fatalf("pending %+v", late)
	}
	if odd := Event(types, []any{"now", "level"}); !strings.Contains(odd.Problem, "milliseconds") || odd.Type != "level" {
		t.Fatalf("a time that does not read %+v", odd)
	}
	if Problem(models.MinionTaskEvent{Type: "usb", Pending: true}, true) != `its type "usb" never came` {
		t.Fatal("pending after the end")
	}
}
