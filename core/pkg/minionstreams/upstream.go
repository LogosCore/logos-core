package minionstreams

import (
	"context"
	"crypto/sha256"
	"encoding"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Streams core sends a minion (docs: contracts/minion-messages.md,
// Streaming a file to a minion): an upload_stream task's uploader PUTs the
// file (Write), core takes it in order into the same kind of buffer, at
// most a window ahead of the minion, and the minion's asks take it out
// (Pull). The uploader sets nothing of the pace but its own: core reads its
// body as the minion takes the chunks. Core hashes the bytes as they come,
// once each and in order, so the last chunk says the whole's SHA-256.
//
// The buffer is in slots of upSlot bytes on a grid from the file's start
// (the slot of offset o starts at o - o%upSlot), whatever parts the uploader
// sends: an uploader's part that ends inside a slot leaves it short, and the
// next part fills it up. So the bytes from any offset are found in one slot,
// and a chunk is cut from it to the room a reply has: a connection that
// carries less than a slot, or a reply tunnels share, still gets them.

// upSlot is a slot of the buffer: a chunk's most.
const upSlot = int64(protocol.MaxChunkData)

func slotOf(off int64) int64 { return off - off%upSlot }

func upKey(taskID uuid.UUID, slot int64) string {
	return fmt.Sprintf("mupload:%s:%d", taskID, slot)
}

// upAtKey holds how far the uploader's bytes are in the buffer, for a
// minion's ask waiting for them to look at without reading a slot.
func upAtKey(taskID uuid.UUID) string {
	return fmt.Sprintf("mupload:%s:at", taskID)
}

// GoneError: the minion asks for bytes core no longer has (it asked for
// them before, and asks again from before them: restarted, or its file
// shorter than it said; or they waited in the buffer past its time).
type GoneError struct{ From int64 }

func (e *GoneError) Error() string {
	return fmt.Sprintf("core no longer has the bytes from %d", e.From)
}

// OffsetError: the uploader sent a part from elsewhere than where the
// stream is (At).
type OffsetError struct{ At int64 }

func (e *OffsetError) Error() string { return fmt.Sprintf("the stream is at %d", e.At) }

// ErrSize: the uploader says a size other than the one it said, or sends
// past it.
var ErrSize = errors.New("not the stream's size")

// ErrNoSize: the uploader says no size, and none is known.
var ErrNoSize = errors.New("the stream's size is not known: say it (Content-Length, or Content-Range's total)")

// Upstream is a task's stream core sends, for an uploader; ErrGone when it
// is not one, or its task ended.
func (s *Service) Upstream(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error) {
	t, err := s.tasks.FindByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if t.Upload == nil || !t.Upload.Stream || t.Finished() {
		return t, ErrGone
	}
	return t, nil
}

// Write takes the uploader's bytes from start, the stream's size total (-1
// when this part does not say it), as the minion takes them: it returns
// how far the stream is when body ends, the task ends, or another uploader
// takes the stream.
func (s *Service) Write(ctx context.Context, taskID uuid.UUID, start, total int64, body io.Reader) (int64, error) {
	if !s.buf.IsEnabled() {
		return 0, errors.New("streams need core's Redis cache")
	}
	up := s.tasks
	t, err := s.Upstream(ctx, taskID)
	if err != nil {
		return 0, err
	}
	u := t.Upload
	switch {
	case start != u.Received:
		return u.Received, &OffsetError{At: u.Received}
	case u.Sized && total >= 0 && total != u.Size:
		return u.Received, ErrSize
	case !u.Sized && total < 0:
		return u.Received, ErrNoSize
	}
	if !u.Sized {
		if _, err = up.UploadSize(ctx, taskID, total); err != nil {
			return start, err
		}
	}
	uploader := uuid.NewString()
	t, err = up.UploadAttach(ctx, taskID, uploader, s.now())
	if err != nil {
		return start, err
	}
	u = t.Upload
	gen, size := u.Gen, u.Size
	s.logger.Info("minion stream uploader attached", zap.String("task_id", taskID.String()), zap.Int64("from", u.Received), zap.Int64("gen", gen))
	s.publish(t)
	// What the stream records does not hang on the uploader's connection.
	wctx := context.WithoutCancel(ctx)
	pos := u.Received
	// A part that ends as it should (its body all taken) keeps its
	// uploader: the next part comes in a moment, and an uploader that
	// sends none counts gone after ReaderGone. One cut short lets go now.
	clean := false
	defer func() {
		if clean {
			if after, err := up.FindByTaskID(wctx, taskID); err == nil {
				s.publish(after)
			}
			return
		}
		_ = up.UploadDetach(wctx, taskID, gen, s.now())
		if after, err := up.FindByTaskID(wctx, taskID); err == nil {
			s.publish(after)
		}
		s.logger.Info("minion stream uploader gone", zap.String("task_id", taskID.String()), zap.Int64("at", pos), zap.Int64("gen", gen))
	}()
	h := sha256.New()
	if len(u.HashState) > 0 {
		if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(u.HashState); err != nil {
			return pos, fmt.Errorf("the stream's hash: %w", err)
		}
	}

	buf := make([]byte, upSlot)
	if size == 0 {
		if n, _ := body.Read(buf[:1]); n > 0 {
			return pos, ErrSize
		}
		state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil {
			return pos, err
		}
		empty := sha256.Sum256(nil)
		ours, err := up.UploadReceived(wctx, taskID, gen, 0, 0, state, empty[:], s.now())
		if err != nil || !ours {
			return pos, err
		}
		_ = s.buf.Set(wctx, upAtKey(taskID), "0", s.cfg.ChunkTTL)
		s.wake(t)
		clean = true
		return 0, nil
	}
	lastPublish := s.now()
	for pos < size {
		// Room in the window: the minion is not too far behind.
		cur, err := up.FindByTaskID(wctx, taskID)
		if err != nil {
			return pos, err
		}
		if cur.Finished() || cur.Upload.Gen != gen {
			return pos, nil
		}
		if pos-cur.Upload.Acked >= s.cfg.Window {
			select {
			case <-ctx.Done():
				return pos, ctx.Err()
			case <-time.After(s.cfg.Poll):
			}
			continue
		}
		// The minion has all core had: it holds, and these bytes are news.
		held := pos <= cur.Upload.Acked
		// To the end of pos's slot: a slot a part left short is filled up.
		slot := slotOf(pos)
		n, rerr := io.ReadFull(body, buf[:min(slot+upSlot, size)-pos])
		if n > 0 {
			value := buf[:n]
			if pos > slot {
				var err error
				if value, err = s.fillSlot(wctx, taskID, slot, pos, cur.Upload.Acked, buf[:n]); err != nil {
					return pos, err
				}
			}
			if err := s.buf.Set(wctx, upKey(taskID, slot), value, s.cfg.ChunkTTL); err != nil {
				return pos, fmt.Errorf("buffer a chunk: %w", err)
			}
			h.Write(buf[:n])
			state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
			if err != nil {
				return pos, err
			}
			var sum []byte
			if pos+int64(n) == size {
				sum = h.Sum(nil)
			}
			ours, err := up.UploadReceived(wctx, taskID, gen, pos, int64(n), state, sum, s.now())
			if err != nil || !ours {
				return pos, err
			}
			pos += int64(n)
			// For the minion's asks that wait for these bytes (awaitChunk).
			_ = s.buf.Set(wctx, upAtKey(taskID), strconv.FormatInt(pos, 10), s.cfg.ChunkTTL)
			if held {
				s.wake(cur)
			}
			if s.now().Sub(lastPublish) >= time.Second || pos == size {
				if after, err := up.FindByTaskID(wctx, taskID); err == nil {
					s.publish(after)
				}
				lastPublish = s.now()
			}
		}
		if errors.Is(rerr, io.EOF) || errors.Is(rerr, io.ErrUnexpectedEOF) {
			// This part is over; the uploader may send the next.
			clean = true
			return pos, nil
		}
		if rerr != nil {
			return pos, rerr
		}
	}
	// All of it: anything more is past the size.
	if n, _ := body.Read(buf[:1]); n > 0 {
		return pos, ErrSize
	}
	clean = true
	return pos, nil
}

// fillSlot is slot's bytes with b put at pos: the slot as a part before
// left it, to pos, then b. A slot gone from the buffer (past its time) is
// filled with zeros to pos when the minion has those bytes already (acked
// past them: never read again); else the stream cannot go on.
func (s *Service) fillSlot(ctx context.Context, taskID uuid.UUID, slot, pos, acked int64, b []byte) ([]byte, error) {
	have, err := s.buf.Get(ctx, upKey(taskID, slot))
	if err != nil {
		return nil, err
	}
	prefix := pos - slot
	if int64(len(have)) < prefix && acked < pos {
		return nil, &GoneError{From: slot + int64(len(have))}
	}
	out := make([]byte, prefix+int64(len(b)))
	copy(out, have[:min(int64(len(have)), prefix)])
	copy(out[prefix:], b)
	return out, nil
}

// Pull answers a minion asking for its stream's chunk from next: as much
// from next as its slot has, the room allows and the uploader recorded (the
// slots before let go), or hold when the uploader has sent nothing from
// next yet. A chunk not come yet while an uploader is there is waited for,
// PullWait at most: the minion is faster than the upload, and a hold would
// idle it a check-in (a second) each time it catches up. Room is what the
// reply leaves for the chunk's data and its first's name: nothing when it
// is none. Bytes core no longer has are a GoneError.
func (s *Service) Pull(ctx context.Context, t *models.MinionTask, next int64, room int) (*protocol.ChunkItem, *protocol.AckItem, error) {
	u := t.Upload
	// The minion has the bytes before next: the slots it is past go, and
	// the last too once it has the whole.
	if next > u.Acked {
		end := slotOf(next)
		if u.Sized && next >= u.Size {
			end += upSlot
		}
		for slot := slotOf(u.Acked); slot < end; slot += upSlot {
			_ = s.buf.Del(ctx, upKey(t.TaskID, slot))
		}
	}
	if u.Sized && u.Size == 0 && next == 0 && u.SHA256 != nil {
		if room <= len(u.Name) {
			return nil, nil, nil
		}
		var zero uint64
		return &protocol.ChunkItem{T: protocol.ItemChunk, Xfer: u.Xfer, Off: 0, Data: []byte{},
			Total: &zero, Task: t.TaskID[:], Name: u.Name, SHA256: u.SHA256}, nil, nil
	}
	if u.Sized && u.Size > 0 && next >= u.Size {
		return nil, nil, nil
	}
	if next >= u.Received && s.uploaderAlive(u) {
		if after, ok := s.awaitChunk(ctx, t.TaskID, next); ok {
			t, u = after, after.Upload
			if u.Sized && u.Size == 0 && next == 0 && u.SHA256 != nil {
				if room <= len(u.Name) {
					return nil, nil, nil
				}
				var zero uint64
				return &protocol.ChunkItem{T: protocol.ItemChunk, Xfer: u.Xfer, Off: 0, Data: []byte{},
					Total: &zero, Task: t.TaskID[:], Name: u.Name, SHA256: u.SHA256}, nil, nil
			}
		}
	}
	if next >= u.Received {
		a := s.upAck(u, next)
		return nil, &a, nil
	}
	slot := slotOf(next)
	if next == 0 {
		room -= len(u.Name)
	}
	want := min(u.Received-next, int64(max(room, 0)))
	if want <= 0 {
		// No room in this reply: the minion asks again.
		return nil, nil, nil
	}
	var piece string
	if rb, ok := s.buf.(rangeBuffer); ok {
		// The bytes this chunk carries alone, not the slot's 512 KiB.
		got, err := rb.GetRange(ctx, upKey(t.TaskID, slot), next-slot, next-slot+want-1)
		if err != nil {
			return nil, nil, err
		}
		piece = got
	} else {
		data, err := s.buf.Get(ctx, upKey(t.TaskID, slot))
		if err != nil {
			return nil, nil, err
		}
		if slot+int64(len(data)) > next {
			piece = data[next-slot : min(int64(len(data)), next-slot+want)]
		}
	}
	if piece == "" {
		return nil, nil, &GoneError{From: next}
	}
	c := &protocol.ChunkItem{T: protocol.ItemChunk, Xfer: u.Xfer, Off: uint64(next), Data: []byte(piece)}
	n := int64(len(piece))
	if next == 0 {
		total := uint64(u.Size)
		c.Total, c.Task, c.Name = &total, t.TaskID[:], u.Name
	}
	if next+n == u.Size {
		c.SHA256 = u.SHA256
	}
	return c, nil, nil
}

// rangeBuffer is a Buffer that reads part of a value (Redis GETRANGE): a
// chunk cut to a small reply reads its own bytes alone.
type rangeBuffer interface {
	GetRange(ctx context.Context, key string, start, end int64) (string, error)
}

// upAck is what the minion pulling a stream, which has it to at, is told:
// hold while core has nothing past that.
func (s *Service) upAck(u *models.MinionTaskUpload, at int64) protocol.AckItem {
	next := uint64(at)
	ready := u.Sized && ((u.Size > 0 && at >= u.Size) || (u.Size == 0 && u.SHA256 != nil))
	return protocol.AckItem{T: protocol.ItemAck, Xfer: u.Xfer, Next: &next, Hold: u.Received <= at && !ready, Ctx: u.Ctx}
}

// uploaderAlive: the stream has an uploader that sent lately.
func (s *Service) uploaderAlive(u *models.MinionTaskUpload) bool {
	return u.Uploader != "" && u.UploaderAt != nil && u.UploaderAt.After(s.now().Add(-s.cfg.ReaderGone))
}

// awaitChunk waits, PullWait at most, for the bytes from next to come in
// the buffer: the task as it is then, ok when they came. It looks at how
// far the uploader is (upAtKey), not at the slots.
func (s *Service) awaitChunk(ctx context.Context, taskID uuid.UUID, next int64) (*models.MinionTask, bool) {
	deadline := time.Now().Add(s.cfg.PullWait)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil, false
		case <-time.After(s.cfg.PullPoll):
		}
		at, err := s.buf.Get(ctx, upAtKey(taskID))
		if n, perr := strconv.ParseInt(at, 10, 64); err != nil || perr != nil || n < next || (n == next && next > 0) {
			continue
		}
		// Come: the task as it is now (its size, and the SHA-256 when the
		// chunk is the last), once the uploader recorded it, a moment after
		// it buffered it.
		t, err := s.tasks.FindByTaskID(ctx, taskID)
		if err != nil || t.Upload == nil {
			return nil, false
		}
		if t.Upload.Received > next || (next == 0 && t.Upload.Sized && t.Upload.Size == 0 && t.Upload.SHA256 != nil) {
			return t, true
		}
	}
	return nil, false
}
