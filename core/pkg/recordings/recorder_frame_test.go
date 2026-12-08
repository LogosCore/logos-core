package recordings

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// A media frame goes into what the recording holds with its payload copied
// once: no frame of its own made first.
func TestRecorderFrameCopiesOnce(t *testing.T) {
	r := &Recorder{s: &Service{cfg: Config{MaxHeld: 1 << 30, PartMax: 1 << 30}}, full: make(chan struct{}, 1),
		buf: make([]byte, 0, 1<<20)}
	payload := make([]byte, 100)
	ts := uint64(0)
	allocs := testing.AllocsPerRun(100, func() {
		ts += 20
		r.Frame(1, ts, true, payload)
	})
	if allocs != 0 {
		t.Fatalf("%v allocations a frame", allocs)
	}
	var got []frame
	_ = readFrames(bytes.NewReader(r.buf), func(f frame) error { got = append(got, f); return nil })
	if len(got) != 101 || len(got[100].payload) != 100 || got[100].ts != 2000 {
		t.Fatalf("%d frames read back", len(got))
	}
}

func TestUvarintLen(t *testing.T) {
	for _, v := range []uint64{0, 1, 127, 128, 16383, 16384, 1 << 40, 1<<64 - 1} {
		if got, want := uvarintLen(v), len(binary.AppendUvarint(nil, v)); got != want {
			t.Fatalf("%d: %d, not %d", v, got, want)
		}
	}
}
