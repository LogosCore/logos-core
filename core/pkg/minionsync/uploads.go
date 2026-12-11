package minionsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/logoscore/logos-core/core/pkg/minionstreams"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Files core sends a minion (docs: contracts/minion-messages.md, Core
// sending a file): a task's file param names a task file, which the minion
// pulls. Its ack {xfer, next} says how far it has the file and asks for the
// chunk from there; the reply brings it, in what room the reply has left
// once its other items are in. An ack the reply has no room for is answered
// by none: the minion asks again.
//
// A capped upload (the task's max_rate: docs, A capped transfer) goes in
// chunks of a second's worth of the cap (models.PaceChunk), on every kind of
// connection: the minion keeps the cap where it waits in its exchange, and
// core keeps it on a call it makes to a bind-call page, which can wait in no
// call: a pull that comes too soon is told to hold, and called again when
// the cap allows (pace.go).

// pull is an ack asking for a chunk: item i of the message. Its ctx goes
// back on what answers it (the chunk, or a stream's hold), so a minion that
// keeps nothing between messages finds there where the file goes.
type pull struct {
	xfer []byte
	next uint64
	ctx  []byte
	i    int
}

// chunkOverhead is room a chunk item takes besides its data: its keys, the
// ids, total and sha256 (and the message's own framing, generously).
const chunkOverhead = 512

// minChunk is the least worth sending: less room than that, and the ack
// is answered in the next reply. A connection whose messages have less
// room than that for a chunk sends what they have (least). It is the least
// one chunk of a capped transfer takes too (models.PaceChunk).
const minChunk = models.MinChunk

// serveUploads answers the pulls with chunks, in room bytes: what the
// reply's other items leave of its connection's messages. call: the reply
// goes in a call core makes to a bind-call page.
func (s *Service) serveUploads(ctx context.Context, session *models.MinionSession, pulls []pull, room int, call bool) ([]cbor.RawMessage, error) {
	var out []cbor.RawMessage
	for _, p := range pulls {
		// The chunk carries the pull's ctx back: its room too.
		least := max(min(minChunk, roomFor(planLimit(session), nil)-chunkOverhead-len(p.ctx)), 1)
		item, err := s.serveUpload(ctx, session, p, room-chunkOverhead-len(p.ctx), least, call)
		if err != nil {
			return nil, err
		}
		// An err about the pull carries its ctx back, as any err does.
		item = echoCtx(item, p.i, p.ctx)
		room -= itemsSize(item)
		out = append(out, item...)
	}
	return out, nil
}

// serveUpload answers one pull: a chunk of at most room bytes (least at
// least, or the rest of what there is), an err, or nothing when there is no
// room. On a call, a capped upload whose bucket is empty answers a hold.
func (s *Service) serveUpload(ctx context.Context, session *models.MinionSession, p pull, room, least int, call bool) ([]cbor.RawMessage, error) {
	t, err := s.tasks.FindByUploadXfer(ctx, session.SessionID, p.xfer)
	if repository.IsNotFound(err) {
		return errItem(protocol.ErrItemUnknownTask, "no task of this session sends a file in that transfer", p.i)
	}
	if err != nil {
		return nil, fmt.Errorf("load the transfer's task: %w", err)
	}
	up := t.Upload
	// The minion's last ack says it has all of the file; its task's end
	// may come in the same message, before it is read.
	if t.Finished() && (p.next != uint64(up.Size) || up.Acked == up.Size) {
		if p.next == uint64(up.Size) {
			return nil, nil
		}
		return errItem(protocol.ErrItemUnknownTask, "the transfer's task ended", p.i)
	}
	if (!up.Stream || up.Sized) && p.next > uint64(up.Size) {
		return errItem(protocol.ErrItemBadMessage, fmt.Sprintf("next is past the file's %d bytes", up.Size), p.i)
	}
	if up.Stream && p.next > uint64(up.Received) {
		return errItem(protocol.ErrItemBadMessage, fmt.Sprintf("next is past the %d bytes core sent", up.Received), p.i)
	}
	if (up.Stream && s.streams == nil) || (!up.Stream && s.files == nil) {
		return errItem(protocol.ErrItemUnknownItem, "no files are sent", p.i)
	}
	next := int64(p.next)
	now := s.now()
	// How far the minion has the file: never back (a minion that asks from
	// before is served, if core still has the bytes, or refused).
	if next > up.Acked || up.FirstAckAt == nil {
		after, err := s.tasks.UploadAcked(ctx, t.TaskID, next, now)
		if err != nil {
			return nil, fmt.Errorf("record the upload's progress: %w", err)
		}
		// News: its first ask, its last, and once a second at most between.
		if up.FirstAckAt == nil || (up.Size > 0 && next >= up.Size) || up.LastAckAt == nil || up.LastAckAt.Unix() != now.Unix() {
			s.publishProgress(after)
		}
	}
	// Capped: the task's max_rate (for both upload_file and upload_stream).
	capped := t.MaxRate > 0
	if (up.Stream || capped) && p.ctx != nil && !bytes.Equal(p.ctx, up.Ctx) {
		// Kept for the acks core sends it unasked, which carry it: a
		// stream's, its uploader's bytes came; a capped upload's, the cap
		// allows a chunk.
		if err := s.tasks.UploadCtx(ctx, t.TaskID, p.ctx); err != nil {
			return nil, fmt.Errorf("record the pull's ctx: %w", err)
		}
		up.Ctx = p.ctx
	}
	if up.Stream {
		most, bucket := room, models.Pace{}
		if capped {
			most = min(room, models.PaceChunk(t.MaxRate))
			bucket = models.PaceOf(t.MaxRate, up.PaceFullAt)
			if call {
				rem := int64(most)
				if up.Sized {
					rem = min(rem, up.Size-next)
				}
				if wait := bucket.Wait(rem, now); wait > 0 {
					paceNoteOf(ctx).soon(wait, now)
					asked := p.next
					item, err := protocol.MarshalCBOR(protocol.AckItem{T: protocol.ItemAck, Xfer: p.xfer, Next: &asked, Hold: true, Ctx: p.ctx})
					if err != nil {
						return nil, err
					}
					return []cbor.RawMessage{item}, nil
				}
			}
		}
		// From the uploader's buffer: the chunk, or hold (minionstreams).
		c, a, err := s.streams.Pull(ctx, t, next, most)
		var gone *minionstreams.GoneError
		if errors.As(err, &gone) {
			return errItem(protocol.ErrItemBadMessage, gone.Error(), p.i)
		}
		if err != nil {
			return nil, fmt.Errorf("a stream's chunk: %w", err)
		}
		if c != nil && len(c.Data) < least && len(c.Data)+len(c.Name) >= room {
			// Cut short by the room: it goes whole enough in the next reply.
			c = nil
		}
		var item []byte
		switch {
		case c != nil:
			c.Ctx = p.ctx
			item, err = protocol.MarshalCBOR(*c)
			if err == nil && capped {
				after := bucket.Took(int64(len(c.Data)), now)
				var fullAt *time.Time
				var wait time.Duration
				if !up.Sized || next+int64(len(c.Data)) < up.Size {
					rem := int64(most)
					if up.Sized {
						rem = min(rem, up.Size-next-int64(len(c.Data)))
					}
					wait = after.Wait(rem, now)
					full := after.FullAt
					fullAt = &full
				}
				commitOn(ctx, item, func(ctx context.Context) {
					if perr := s.tasks.UploadPace(ctx, t.TaskID, fullAt); perr != nil {
						s.logger.Warn("minion upload: record the stream's pace", zap.String("task_id", t.TaskID.String()), zap.Error(perr))
					}
					if call && fullAt != nil {
						paceNoteOf(ctx).soon(wait, now)
					}
				})
			}
		case a != nil:
			a.Ctx = p.ctx
			item, err = protocol.MarshalCBOR(*a)
		default:
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return []cbor.RawMessage{item}, nil
	}
	// A capped upload's chunk is a second's worth of the cap at most. On a
	// call one goes when its bucket holds it (models.Pace): before that the
	// page is told to hold, as a stream's is, and the call ends; core calls
	// again when the cap allows (pace.go).
	most, bucket := protocol.MaxChunkData, models.Pace{}
	if capped {
		most = models.PaceChunk(t.MaxRate)
		bucket = models.PaceOf(t.MaxRate, up.PaceFullAt)
		if call {
			if wait := bucket.Wait(min(int64(most), up.Size-next), now); wait > 0 {
				paceNoteOf(ctx).soon(wait, now)
				asked := p.next
				item, err := protocol.MarshalCBOR(protocol.AckItem{T: protocol.ItemAck, Xfer: p.xfer, Next: &asked, Hold: true, Ctx: p.ctx})
				if err != nil {
					return nil, err
				}
				return []cbor.RawMessage{item}, nil
			}
		}
	}
	n := min(most, room, int(up.Size-next))
	if next == up.Size || n < min(least, int(up.Size-next)) {
		// All there (the minion checks it and ends the task), or no room.
		return nil, nil
	}
	data, err := s.files.ReadChunk(ctx, up.FileID, next, n)
	if err != nil {
		s.logger.Warn("minion upload: the task file does not read", zap.String("task_id", t.TaskID.String()),
			zap.String("file_id", up.FileID.String()), zap.Error(err))
		return errItem(protocol.ErrItemBadMessage, "the file is gone from core", p.i)
	}
	c := protocol.ChunkItem{T: protocol.ItemChunk, Xfer: p.xfer, Off: p.next, Data: data, Ctx: p.ctx}
	if next == 0 {
		total := uint64(up.Size)
		c.Total, c.Task = &total, t.TaskID[:]
	}
	if next+int64(len(data)) == up.Size {
		c.SHA256 = up.SHA256
	}
	item, err := protocol.MarshalCBOR(c)
	if err != nil {
		return nil, err
	}
	if capped {
		// Charged once the chunk went: a call that fails or trims the chunk
		// leaves the bucket untouched. None kept once the file is whole.
		after, left := bucket.Took(int64(len(data)), now), up.Size-next-int64(len(data))
		var fullAt *time.Time
		var wait time.Duration
		if left > 0 {
			wait = after.Wait(min(int64(most), left), now)
			full := after.FullAt
			fullAt = &full
		}
		commitOn(ctx, item, func(ctx context.Context) {
			if perr := s.tasks.UploadPace(ctx, t.TaskID, fullAt); perr != nil {
				s.logger.Warn("minion upload: record the pace", zap.String("task_id", t.TaskID.String()), zap.Error(perr))
			}
			if call && fullAt != nil {
				paceNoteOf(ctx).soon(wait, now)
			}
		})
	}
	return []cbor.RawMessage{item}, nil
}

// endUpload checks a file_upload task's data against the file sent, and
// lets the task file go once no task needs it.
func (s *Service) endUpload(ctx context.Context, task *models.MinionTask, res protocol.ResultItem) {
	up := task.Upload
	if up == nil {
		return
	}
	if task.Result == protocol.ResultFileUpload && len(res.Data) > 0 {
		if problem := uploadProblem(*up, res); problem != "" {
			if after, err := s.tasks.SetDataProblem(ctx, task.TaskID, problem); err == nil {
				task.DataProblem = after.DataProblem
				s.publishTask(after)
			}
		}
	}
	if s.files != nil {
		if err := s.files.ReleaseTaskFile(ctx, up.FileID); err != nil {
			s.logger.Error("minion upload: release the task file", zap.String("file_id", up.FileID.String()), zap.Error(err))
		}
	}
}

// uploadProblem is why a file_upload's data, as the minion sent it, is not
// the file core sent; "" when it is.
func uploadProblem(up models.MinionTaskUpload, res protocol.ResultItem) string {
	data, err := protocol.NamedResultData(protocol.ResultFileUpload, res.Data)
	if err != nil {
		return "" // taskdata's check says it
	}
	f, err := protocol.ReadFileUpload(res.Seq, data)
	switch {
	case err != nil:
		return "" // taskdata's check says it
	case !bytes.Equal(f.Xfer, up.Xfer):
		return "the data names another transfer"
	case f.Size != uint64(up.Size):
		return fmt.Sprintf("the minion wrote %d bytes, not the file's %d", f.Size, up.Size)
	case !bytes.Equal(f.SHA256, up.SHA256):
		return "the minion's SHA-256 is not the file's"
	}
	return ""
}
