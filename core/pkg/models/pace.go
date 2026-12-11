package models

import (
	"math"
	"time"

	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A capped transfer (docs: contracts/minion-messages/file-transfers, A capped
// transfer): a download_file or upload_file task's max_rate is the most its
// file moves, bytes a second. Its bytes come from a bucket that fills at the
// cap and holds one chunk of it (PaceChunk): a chunk goes when the bucket
// holds one, and takes its bytes from it. The minion keeps the cap. Where a
// minion can wait in no call (a bind-call page), core keeps it for it, and
// the bucket is kept on the transfer's record (MinionFile.PaceFullAt,
// MinionTaskUpload.PaceFullAt), so any core instance and a restart go on
// from there.

// MinChunk is the least one chunk of a capped transfer takes.
const MinChunk = 4 << 10

// PaceChunk is the most one chunk of a transfer capped at rate bytes a
// second takes: a second's worth of the cap, MinChunk at least and a full
// chunk at most. One uncapped takes a full one.
func PaceChunk(rate int64) int {
	switch {
	case rate <= 0, rate > protocol.MaxChunkData:
		return protocol.MaxChunkData
	case rate < MinChunk:
		return MinChunk
	}
	return int(rate)
}

// Pace is a capped transfer's bucket: it holds PaceChunk(Rate) bytes at most
// and fills at Rate bytes a second. FullAt is when it is full again; the
// zero time, it was full long ago (as a transfer's is before its first
// chunk).
type Pace struct {
	Rate   int64
	FullAt time.Time
}

// Wait is how long until the bucket holds n bytes: none for a transfer
// without a cap. A chunk past what the bucket holds (a page sizes its own)
// goes once the bucket is full, and leaves it owing the rest.
func (p Pace) Wait(n int64, now time.Time) time.Duration {
	if p.Rate <= 0 {
		return 0
	}
	if lack := min(n, int64(PaceChunk(p.Rate))) - p.level(now); lack > 0 {
		return p.lasts(lack)
	}
	return 0
}

// Took is the bucket after n bytes went at now.
func (p Pace) Took(n int64, now time.Time) Pace {
	if n <= 0 || p.Rate <= 0 {
		return p
	}
	full := p.FullAt
	if full.Before(now) {
		full = now
	}
	return Pace{Rate: p.Rate, FullAt: full.Add(p.lasts(n))}
}

// level is what the bucket holds at now, which a chunk past what it had
// left below nothing.
func (p Pace) level(now time.Time) int64 {
	if !p.FullAt.After(now) {
		return int64(PaceChunk(p.Rate))
	}
	return int64(PaceChunk(p.Rate)) - int64(float64(p.Rate)*p.FullAt.Sub(now).Seconds())
}

// lasts is how long n bytes take at the rate.
func (p Pace) lasts(n int64) time.Duration {
	return time.Duration(math.Ceil(float64(n) / float64(p.Rate) * float64(time.Second)))
}

// PaceOf is the bucket a transfer's record kept (its PaceFullAt): full
// before its first chunk. An upload's cap is its task's (MinionTask.MaxRate).
func PaceOf(rate int64, fullAt *time.Time) Pace {
	if fullAt == nil {
		return Pace{Rate: rate}
	}
	return Pace{Rate: rate, FullAt: *fullAt}
}

// Pace is the bucket of a file still coming, by the cap it began with.
func (f MinionFile) Pace() Pace { return PaceOf(f.MaxRate, f.PaceFullAt) }
