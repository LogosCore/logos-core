package taskdata

import (
	"testing"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func TestRegKeyDataAndJoin(t *testing.T) {
	sz := uint64(4)
	pieces := []protocol.RegPiece{
		{
			ID:      0,
			Part:    0,
			Path:    `HKLM\SOFTWARE\Test`,
			Subkeys: []protocol.RegSubkey{{Name: "A"}},
			Values:  []protocol.RegValue{{Name: "", Type: "sz", Size: &sz, Data: "hi"}},
		},
		{
			ID:      0,
			Part:    1,
			Last:    true,
			Subkeys: []protocol.RegSubkey{{Name: "B"}},
		},
		{
			ID:      1,
			Part:    0,
			Last:    true,
			Path:    `HKLM\SOFTWARE\Other`,
			Subkeys: []protocol.RegSubkey{{Name: "Z"}},
		},
	}
	raw := RegKeyData(pieces)
	if len(raw) == 0 {
		t.Fatal("RegKeyData returned nil")
	}
	if err := Check(protocol.ResultRegKey, 0, raw, nil); err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined, err := Join(models.MinionTask{Result: protocol.ResultRegKey}, []models.MinionTaskPart{{Seq: 0, DataCBOR: raw}})
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	m := joined.(map[string]any)
	if m["path"] != `HKLM\SOFTWARE\Test` {
		t.Fatalf("path: %v", m["path"])
	}
	if len(m["subkeys"].([]any)) != 2 || len(m["values"].([]any)) != 1 {
		t.Fatalf("joined: %#v", m)
	}
}

func TestRegWalkLatest(t *testing.T) {
	if !Latest(protocol.ResultRegWalk) {
		t.Fatal("ResultRegWalk should use Latest")
	}
	w, err := protocol.ResultData(protocol.RegWalk{Root: `HKLM\SOFTWARE`, Keys: 10, Values: 20, Matches: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(protocol.ResultRegWalk, 0, w, nil); err != nil {
		t.Fatalf("Check reg_walk: %v", err)
	}
}
