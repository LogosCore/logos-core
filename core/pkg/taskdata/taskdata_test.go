package taskdata

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func data(t *testing.T, v any) []byte {
	t.Helper()
	b, err := protocol.ResultData(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestValue(t *testing.T) {
	got := asJSON(t, Value(map[string]any{
		"bytes": []byte{1, 2, 3},
		"small": uint64(42), "big": uint64(1 << 60), "neg": int64(-(1 << 60)), "negSmall": int64(-7),
		"nan": math.NaN(), "inf": math.Inf(1), "ninf": float32(math.Inf(-1)), "half": 0.5,
		"list": []any{[]byte{0xff}, nil, true, "x"},
	}))
	want := `{"big":"1152921504606846976","bytes":{"$bytes":"AQID"},"half":0.5,"inf":"Infinity",` +
		`"list":[{"$bytes":"/w=="},null,true,"x"],"nan":"NaN","neg":"-1152921504606846976","negSmall":-7,` +
		`"ninf":"-Infinity","small":42}`
	if got != want {
		t.Errorf("mapped:\n%s\nwant\n%s", got, want)
	}
}

func TestJoin(t *testing.T) {
	size, mod := uint64(0), int64(1793438413)
	listing := models.MinionTask{Result: protocol.ResultDirListing}
	parts := []models.MinionTaskPart{
		{Seq: 0, DataCBOR: data(t, protocol.DirListing{Path: "/tmp", Sep: "/", Parent: "/", Entries: []protocol.DirEntry{
			{Name: "a", Type: protocol.DirEntryDir}}})},
		{Seq: 1, Out: []byte("no data here")},
		{Seq: 2, DataCBOR: data(t, protocol.DirListing{Entries: []protocol.DirEntry{
			{Name: "b", Type: protocol.DirEntryFile, Size: &size, Modified: &mod, Hidden: true, X: map[string]any{"ino": []byte{9}}}}})},
	}
	got, err := Join(listing, parts)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"entries":[{"name":"a","type":"dir"},{"hidden":true,"modified":1793438413,"name":"b","size":0,"type":"file",` +
		`"x":{"ino":{"$bytes":"CQ=="}}}],"parent":"/","path":"/tmp","sep":"/"}`
	if s := asJSON(t, got); s != want {
		t.Errorf("listing:\n%s\nwant\n%s", s, want)
	}

	// A listing that did not fit is joined as any data, to be shown raw.
	flagged := listing
	flagged.DataProblem = "part 2: ..."
	if got, err := Join(flagged, parts); err != nil || len(got.(map[string]any)["entries"].([]any)) != 2 {
		t.Fatalf("flagged: %v %v", got, err)
	}

	// No result: arrays appended, the rest the latest; parts kept before
	// CBOR read as they were.
	generic := []models.MinionTaskPart{
		{Seq: 0, Data: models.JSONMap{"rows": []any{"old"}, "n": 1.0}},
		{Seq: 1, DataCBOR: data(t, map[string]any{"rows": []any{"new"}, "n": 2, "raw": []byte{7}})},
	}
	if s := asJSON(t, must(Join(models.MinionTask{}, generic))); s != `{"n":2,"raw":{"$bytes":"Bw=="},"rows":["old","new"]}` {
		t.Errorf("generic: %s", s)
	}
	if got, _ := Join(models.MinionTask{}, []models.MinionTaskPart{{Seq: 0, Out: []byte("x")}}); got != nil {
		t.Errorf("no data: %v", got)
	}
}

func TestCheck(t *testing.T) {
	if Check(protocol.ResultDirListing, 1, data(t, protocol.DirListing{Path: "/x"}), nil) == nil {
		t.Error("a later part naming the directory passed")
	}
	if Check("", 0, data(t, map[string]any{"anything": 1}), nil) != nil || Check("registry_keys", 0, data(t, map[string]any{}), nil) != nil {
		t.Error("no result, or one core does not know, takes any data")
	}
	if Check(protocol.ResultProcessList, 0, data(t, protocol.ProcessList{Sep: "/", Processes: []protocol.Process{{PID: 1}}}), nil) == nil {
		t.Error("a process list whose process has no name passed")
	}
	if err := Check(protocol.ResultProcessList, 2, data(t, protocol.ProcessList{Sep: "/", Processes: []protocol.Process{{PID: 1, Name: "init"}}}), nil); err != nil {
		t.Errorf("a process list: %v", err)
	}
}

func TestSequence(t *testing.T) {
	a, b := data(t, map[string]any{"a": 1}), data(t, map[string]any{"b": []byte{1}})
	seq, err := Sequence([]models.MinionTaskPart{{Seq: 0, DataCBOR: a}, {Seq: 1}, {Seq: 2, DataCBOR: b}})
	if err != nil || !bytes.Equal(seq, append(append([]byte{}, a...), b...)) {
		t.Fatalf("sequence %x, %v", seq, err)
	}
}

func must(v any, err error) any {
	if err != nil {
		panic(err)
	}
	return v
}

// An ls's data is made from its first listing's pieces in the part: in
// order, the first naming the folder; other listings, and a folder not
// read, make none.
func TestListingData(t *testing.T) {
	size := uint64(1)
	e := func(n string) protocol.DirEntry {
		return protocol.DirEntry{Name: n, Type: protocol.DirEntryFile, Size: &size}
	}
	data := ListingData([]protocol.ListingPiece{
		{ID: 0, Part: 1, Last: true, Entries: []protocol.DirEntry{e("b")}},
		{ID: 1, Part: 0, Last: true, Path: "/other", Sep: "/", Entries: []protocol.DirEntry{e("x")}},
		{ID: 0, Part: 0, Path: "/home", Sep: "/", Parent: "/", Entries: []protocol.DirEntry{e("a")}},
	})
	l, err := protocol.ReadDirListing(0, data)
	if err != nil {
		t.Fatal(err)
	}
	if l.Path != "/home" || l.Parent != "/" || len(l.Entries) != 2 || l.Entries[0].Name != "a" || l.Entries[1].Name != "b" {
		t.Fatalf("listing %+v", l)
	}
	if ListingData([]protocol.ListingPiece{{ID: 1, Part: 0, Path: "/x", Sep: "/"}}) != nil {
		t.Fatal("another listing made data")
	}
	if ListingData([]protocol.ListingPiece{{ID: 0, Part: 0, Last: true, Path: "/root", Sep: "/", Err: "denied"}}) != nil {
		t.Fatal("a folder not read made data")
	}
	if ListingData(nil) != nil {
		t.Fatal("no pieces made data")
	}
}

// A walk's parts each say where it stands: checked, and joined to the
// latest.
func TestDirWalk(t *testing.T) {
	first := data(t, protocol.DirWalk{Root: "/home", Folders: 3, Current: "/home/u"})
	last := data(t, protocol.DirWalk{Root: "/home", Folders: 40, Entries: 900, Unread: 1})
	if Check(protocol.ResultDirWalk, 0, first, nil) != nil || Check(protocol.ResultDirWalk, 1, data(t, protocol.DirWalk{Folders: 1}), nil) == nil {
		t.Fatal("check")
	}
	joined, err := Join(models.MinionTask{Result: protocol.ResultDirWalk},
		[]models.MinionTaskPart{{Seq: 0, DataCBOR: first}, {Seq: 1, DataCBOR: last}})
	if err != nil {
		t.Fatal(err)
	}
	m := joined.(map[string]any)
	if m["root"] != "/home" || m["folders"] != Value(uint64(40)) || m["current"] != nil {
		t.Fatalf("joined %v", m)
	}
}

func TestMassFileDownload(t *testing.T) {
	first := data(t, protocol.MassFileDownload{Root: "/home", Matched: 3, Downloaded: 1, Bytes: 100, Current: "/home/b.txt"})
	last := data(t, protocol.MassFileDownload{Root: "/home", Matched: 5, Downloaded: 4, Bytes: 4096, Failed: 1})
	if !Latest(protocol.ResultMassFileDownload) {
		t.Fatal("mass_file_download should be Latest")
	}
	if Check(protocol.ResultMassFileDownload, 0, first, nil) != nil || Check(protocol.ResultMassFileDownload, 1, []byte{0x01}, nil) == nil {
		t.Fatal("check")
	}
	joined, err := Join(models.MinionTask{Result: protocol.ResultMassFileDownload},
		[]models.MinionTaskPart{{Seq: 0, DataCBOR: first}, {Seq: 1, DataCBOR: last}})
	if err != nil {
		t.Fatal(err)
	}
	m := joined.(map[string]any)
	if m["root"] != "/home" || m["downloaded"] != Value(uint64(4)) || m["bytes"] != Value(uint64(4096)) || m["current"] != nil {
		t.Fatalf("joined %v", m)
	}
}

// A volumes task's parts are checked, and their volumes joined in order:
// a minion sends them over several parts where its messages are small.
func TestVolumes(t *testing.T) {
	size := uint64(64 << 30)
	first := data(t, protocol.Volumes{Sep: `\`, Volumes: []protocol.Volume{{Path: `C:\`, Kind: protocol.VolumeFixed, FS: "NTFS", Size: &size}}})
	last := data(t, protocol.Volumes{Sep: `\`, Volumes: []protocol.Volume{{Path: `D:\`, Kind: protocol.VolumeOptical, NoMedia: true}}})
	bad := data(t, protocol.Volumes{Sep: `\`, Volumes: []protocol.Volume{{Path: "C:", Kind: protocol.VolumeFixed}}})
	if Check(protocol.ResultVolumes, 0, first, nil) != nil || Check(protocol.ResultVolumes, 1, bad, nil) == nil {
		t.Fatal("check")
	}
	joined, err := Join(models.MinionTask{Result: protocol.ResultVolumes},
		[]models.MinionTaskPart{{Seq: 0, DataCBOR: first}, {Seq: 1, DataCBOR: last}})
	if err != nil {
		t.Fatal(err)
	}
	m := joined.(map[string]any)
	vols, _ := m["volumes"].([]any)
	if m["sep"] != `\` || len(vols) != 2 || vols[0].(map[string]any)["path"] != `C:\` || vols[1].(map[string]any)["no_media"] != true {
		t.Fatalf("joined %v", m)
	}
}

// A table's first part is checked with its rows; a later one against the
// first part's columns when first gives them, alone otherwise.
func TestCheckTable(t *testing.T) {
	cols := []protocol.TableColumn{{Key: "name", Type: protocol.FieldString}, {Key: "size", Type: protocol.FieldBytes}}
	head := data(t, protocol.Table{Columns: cols, Rows: [][]any{{"a", uint64(1)}}})
	if err := Check(protocol.ResultTable, 0, head, nil); err != nil {
		t.Fatalf("a first part: %v", err)
	}
	if Check(protocol.ResultTable, 0, data(t, protocol.Table{Columns: cols, Rows: [][]any{{"a", "b"}}}), nil) == nil {
		t.Fatal("a first part whose rows do not fit")
	}
	later := data(t, protocol.Table{Rows: [][]any{{"b", "big"}}})
	first := func() []byte { return head }
	if err := Check(protocol.ResultTable, 1, later, first); err == nil || !strings.Contains(err.Error(), `column "size"`) {
		t.Fatalf("a later part against its columns: %v", err)
	}
	if err := Check(protocol.ResultTable, 1, later, nil); err != nil {
		t.Fatalf("a later part alone: %v", err)
	}
	if err := Check(protocol.ResultTable, 1, later, func() []byte { return nil }); err != nil {
		t.Fatalf("a later part before its first: %v", err)
	}
	if Check(protocol.ResultTable, 1, data(t, protocol.Table{Columns: cols}), first) == nil {
		t.Fatal("columns on a later part")
	}
}
