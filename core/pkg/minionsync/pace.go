package minionsync

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionstreams"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Core keeps a capped transfer's cap for a bind-call page (docs:
// contracts/minion-messages/, A capped transfer): the page can wait in no
// call, so it sends and asks as fast as core answers. There, in the calls
// core makes, a chunk of the page's is not acked before the cap allows it
// (minionfiles owes the ack: Reply.Wait), a pull that comes too soon is
// answered with a hold (uploads.go), and what the page may go on with goes
// in a call (pacedAcks):
//
//   - an ack core owes a download, once it is due;
//   - for an upload whose bucket holds a chunk, an ack without hold, as a
//     stream's when its uploader's bytes came: it has the page ask again.
//
// Every call hears how soon the next of them is due (paceNote, in the
// call's context), and calls again then (bindPace). A minion on any other
// kind of connection keeps the cap itself: it is answered at once.

// bindPaceDelay is the least a call for a capped transfer waits: what is due
// now went in the call just made.
const bindPaceDelay = 50 * time.Millisecond

type paceNoteKey struct{}

// paceNote is what a call under way heard of the session's capped
// transfers: when the next that is not due yet is due, and whether one that
// is due is in what the call has to carry.
type paceNote struct {
	mu      sync.Mutex
	due     time.Time
	carried bool
}

// withPaceNote is ctx carrying a call's note: the one it has, or a new one.
func withPaceNote(ctx context.Context) (context.Context, *paceNote) {
	if n, ok := ctx.Value(paceNoteKey{}).(*paceNote); ok {
		return ctx, n
	}
	n := &paceNote{}
	return context.WithValue(ctx, paceNoteKey{}, n), n
}

// paceNoteOf is the note of the call ctx is in; nil when it is in none (a
// minion's own exchange), where nothing is noted.
func paceNoteOf(ctx context.Context) *paceNote {
	n, _ := ctx.Value(paceNoteKey{}).(*paceNote)
	return n
}

// soon notes a transfer that may go on wait from now: the earliest is kept.
func (n *paceNote) soon(wait time.Duration, now time.Time) {
	if n == nil || wait <= 0 {
		return
	}
	n.mu.Lock()
	if n.due.IsZero() || now.Add(wait).Before(n.due) {
		n.due = now.Add(wait)
	}
	n.mu.Unlock()
}

// markCarried notes that the call has a due ack to carry; hasCarried says
// whether it has.
func (n *paceNote) markCarried() {
	if n == nil {
		return
	}
	n.mu.Lock()
	n.carried = true
	n.mu.Unlock()
}

func (n *paceNote) hasCarried() bool {
	if n == nil {
		return false
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.carried
}

// paceLater has t called again for the capped transfer the note of ctx says
// is due later. A call that found nothing due yet ends here, to be made then.
func (s *Service) paceLater(ctx context.Context, t *models.MinionTarget) {
	n := paceNoteOf(ctx)
	if n == nil {
		return
	}
	n.mu.Lock()
	due := n.due
	n.mu.Unlock()
	if due.After(s.now()) {
		s.callSoon(t.TargetID, bindPace, max(due.Sub(s.now()), bindPaceDelay))
	}
}

type streamAckPacer interface {
	PacedAcks(ctx context.Context, session *models.MinionSession, answered map[string]bool, now time.Time) ([]minionstreams.Owed, time.Duration, error)
	AckWent(ctx context.Context, taskID uuid.UUID) error
}

// pacedAcks is what a call carries for the session's capped transfers
// (above): the acks core owes its pages, and those that have one ask again
// for an upload. Those in answered are left out: their pull is answered by
// this message (a chunk, a hold). What is not due yet is noted.
func (s *Service) pacedAcks(ctx context.Context, session *models.MinionSession, answered map[string]bool, add func(cbor.RawMessage) bool, o *outcome) error {
	now, note := s.now(), paceNoteOf(ctx)
	if s.files != nil {
		owed, wait, err := s.files.PacedAcks(ctx, session, now)
		if err != nil {
			return fmt.Errorf("the acks owed: %w", err)
		}
		note.soon(wait, now)
		for _, w := range owed {
			item, err := protocol.MarshalCBOR(w.Ack)
			if err != nil {
				return err
			}
			if !add(item) {
				break
			}
			// Owed until the ack went: a call that failed carries it again.
			commitOn(ctx, o.items[len(o.items)-1], func(ctx context.Context) {
				if err := s.files.AckWent(ctx, w.FileID); err != nil {
					s.logger.Warn("minion file: the ack that went", zap.String("file_id", w.FileID.String()), zap.Error(err))
				}
			})
			o.going = true
			note.markCarried()
		}
	}
	if sp, ok := s.streams.(streamAckPacer); ok {
		owed, wait, err := sp.PacedAcks(ctx, session, answered, now)
		if err != nil {
			return fmt.Errorf("the stream acks owed: %w", err)
		}
		note.soon(wait, now)
		for _, w := range owed {
			item, err := protocol.MarshalCBOR(w.Ack)
			if err != nil {
				return err
			}
			if !add(item) {
				break
			}
			commitOn(ctx, o.items[len(o.items)-1], func(ctx context.Context) {
				if err := sp.AckWent(ctx, w.TaskID); err != nil {
					s.logger.Warn("minion stream: the ack that went", zap.String("task_id", w.TaskID.String()), zap.Error(err))
				}
			})
			o.going = o.going || !w.Ack.Hold
			note.markCarried()
		}
	}
	if s.tasks == nil {
		return nil
	}
	ups, err := s.tasks.PacedUploads(ctx, session.SessionID)
	if err != nil {
		return fmt.Errorf("the uploads with a cap: %w", err)
	}
	for i := range ups {
		t := &ups[i]
		up := t.Upload
		// One its page asked for at least once (it knows to ask again), not
		// whole, and not this message's.
		if up == nil || t.MaxRate <= 0 || up.FirstAckAt == nil || (up.Sized && up.Acked >= up.Size) || answered[string(up.Xfer)] {
			continue
		}
		if up.Stream && up.Received <= up.Acked {
			continue
		}
		chunk := int64(models.PaceChunk(t.MaxRate))
		if up.Sized {
			chunk = min(chunk, up.Size-up.Acked)
		}
		if wait := models.PaceOf(t.MaxRate, up.PaceFullAt).Wait(chunk, now); wait > 0 {
			note.soon(wait, now)
			continue
		}
		next := uint64(up.Acked)
		item, err := protocol.MarshalCBOR(protocol.AckItem{T: protocol.ItemAck, Xfer: up.Xfer, Next: &next, Ctx: up.Ctx})
		if err != nil {
			return err
		}
		if !add(item) {
			break
		}
		o.going = true
		note.markCarried()
	}
	return nil
}
