package models

import (
	"testing"
	"time"

	"github.com/logoscore/logos-golang-protocol/protocol"
)

// One chunk of a capped transfer is a second's worth of the cap, 4 KiB at
// least and a full chunk at most; one uncapped takes a full one.
func TestPaceChunk(t *testing.T) {
	for rate, want := range map[int64]int{
		0: protocol.MaxChunkData, -1: protocol.MaxChunkData,
		1: MinChunk, 4095: MinChunk, 4096: MinChunk,
		16384: 16384, 65536: 65536, 1 << 20: protocol.MaxChunkData, 1 << 40: protocol.MaxChunkData,
	} {
		if got := PaceChunk(rate); got != want {
			t.Errorf("a cap of %d: a chunk of %d, want %d", rate, got, want)
		}
	}
}

// A capped transfer's bucket holds one chunk and fills at the cap: a chunk
// goes when the bucket holds one, and takes its bytes from it.
func TestPaceBucket(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0)
	// 64 KiB a second: the first chunk goes at once, the next a second
	// later, and one a second from then.
	b := Pace{Rate: 65536}
	if b.Wait(65536, t0) != 0 {
		t.Fatal("a full bucket makes a chunk wait")
	}
	b = b.Took(65536, t0)
	if w := b.Wait(65536, t0); w != time.Second {
		t.Fatalf("the next chunk waits %s, want a second", w)
	}
	if w := b.Wait(65536, t0.Add(time.Second)); w != 0 {
		t.Fatalf("a second later it waits %s", w)
	}
	// Small chunks: a second's worth goes at once, then one as the cap
	// allows: four of 16 KiB at t0, one every 250 ms from then.
	small, now, went := Pace{Rate: 65536}, t0, []time.Duration{}
	for range 8 {
		now = now.Add(small.Wait(16384, now))
		went, small = append(went, now.Sub(t0)), small.Took(16384, now)
	}
	for i, want := range []time.Duration{0, 0, 0, 0, 250 * time.Millisecond, 500 * time.Millisecond, 750 * time.Millisecond, time.Second} {
		if went[i] != want {
			t.Fatalf("chunk %d at %s after the first, want %s (all: %v)", i+1, went[i], want, went)
		}
	}
	// A chunk past what the bucket holds goes too (the page sizes its own):
	// the next such waits for a whole one's worth, at the cap.
	big := Pace{Rate: 65536}.Took(512<<10, t0)
	if w := big.Wait(512<<10, t0); w != 8*time.Second {
		t.Fatalf("after 512 KiB the next waits %s, want 8s", w)
	}
	if w := big.Wait(512<<10, t0.Add(8*time.Second)); w != 0 {
		t.Fatalf("8s later it waits %s", w)
	}
	// One that came before the bucket held it leaves the bucket owing: the
	// next waits for what it took besides, a full second here.
	early := Pace{Rate: 65536}.Took(65536, t0).Took(65536, t0.Add(100*time.Millisecond))
	if w := early.Wait(65536, t0.Add(100*time.Millisecond)); w < 1899*time.Millisecond || w > 1900*time.Millisecond {
		t.Fatalf("a chunk 100 ms early: the next waits %s, want 1.9s", w)
	}
	// No catching up: idle past full, one chunk goes, then the cap again.
	b = b.Took(65536, t0.Add(time.Second)).Took(65536, t0.Add(time.Hour))
	if w := b.Wait(65536, t0.Add(time.Hour)); w != time.Second {
		t.Fatalf("an hour idle: the next chunk waits %s, want a second", w)
	}
	// Past a full chunk's worth in a second: a full chunk every half.
	fast := Pace{Rate: 1 << 20}.Took(512<<10, t0)
	if w := fast.Wait(512<<10, t0); w != 500*time.Millisecond {
		t.Fatalf("at 1 MiB a second a full chunk waits %s, want half a second", w)
	}
	// A cap under the least chunk: 4 KiB every four seconds at 1 KiB a
	// second.
	slow := Pace{Rate: 1024}.Took(4096, t0)
	if w := slow.Wait(4096, t0); w != 4*time.Second {
		t.Fatalf("at 1 KiB a second the next chunk waits %s, want 4s", w)
	}
	// Without a cap nothing waits, and a record that kept none is full.
	if (Pace{}).Wait(1<<20, t0) != 0 || (Pace{}).Took(1<<20, t0) != (Pace{}) {
		t.Fatal("an uncapped transfer waits")
	}
	if (MinionFile{MaxRate: 65536}).Pace() != (Pace{Rate: 65536}) || PaceOf(65536, &t0) != (Pace{Rate: 65536, FullAt: t0}) {
		t.Fatal("the bucket a record kept")
	}
}
