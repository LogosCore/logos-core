package minionsync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionstreams"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Files a minion streams (docs: contracts/minion-messages.md, Streaming a
// file): its chunks go to the streams service, answered by an ack that
// says where to send from, and whether to hold; every reply also carries
// the acks of the session's other streams (outbox), so a minion that holds
// hears when its downloader comes, catches up, or goes.

// Streams relays the files minions stream (minionstreams.Service).
type Streams interface {
	TakeChunk(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem) (minionstreams.Reply, bool, error)
	// Acks are the session's streams' acks, but those in answered; soon: a
	// stream is held while its downloader or uploader is there.
	Acks(ctx context.Context, session *models.MinionSession, answered map[string]bool) (acks []protocol.AckItem, soon bool, err error)
	// Pull answers a minion asking for a stream's chunk (uploads.go).
	Pull(ctx context.Context, t *models.MinionTask, next int64, room int) (*protocol.ChunkItem, *protocol.AckItem, error)
}

// FileBrowser keeps the snapshots of machines' file systems, from tasks'
// results (filebrowser.Service).
type FileBrowser interface {
	TaskEnded(ctx context.Context, t *models.MinionTask)
	Listings(ctx context.Context, t *models.MinionTask, session *models.MinionSession, pieces []protocol.ListingPiece, now time.Time)
}

// WithFileBrowser gives the service the file browser, told of each task's
// end; without it, nothing is.
// Media takes media streams' frames (media.Service): a stream opens with
// its task's first part, and ends with its done part.
type Media interface {
	Start(ctx context.Context, t *models.MinionTask, data []byte)
	Frame(ctx context.Context, session uuid.UUID, m protocol.MediaItem, at time.Time)
	End(taskID uuid.UUID, how string)
}

// WithMedia gives the service the media streams. Without it, a media item
// is answered unknown.
func (s *Service) WithMedia(m Media) *Service {
	s.media = m
	return s
}

// takeMedia takes a frame of a media stream: never answered, but an item
// that does not read.
func (s *Service) takeMedia(ctx context.Context, session *models.MinionSession, raw cbor.RawMessage, i int) ([]cbor.RawMessage, error) {
	var m protocol.MediaItem
	if protocol.UnmarshalCBOR(raw, &m) != nil {
		return errItem(protocol.ErrItemBadMessage, "the media item does not read", i)
	}
	if err := m.Validate(); err != nil {
		return errItem(protocol.ErrItemBadMessage, err.Error(), i)
	}
	// An item may carry its track's next frames beside its own: each goes
	// as a frame of its own, in order.
	now := s.now()
	for _, f := range m.Frames() {
		s.media.Frame(ctx, session.SessionID, f, now)
	}
	return nil, nil
}

// Events takes event sequence tasks' events, apart from their data
// (taskevents.Service).
type Events interface {
	Take(ctx context.Context, task *models.MinionTask, seq uint64, data []byte, at time.Time) error
}

// WithEvents gives the service the events. Without it, an event sequence
// part's events stay in its data.
func (s *Service) WithEvents(ev Events) *Service {
	s.events = ev
	return s
}

func (s *Service) WithFileBrowser(fb FileBrowser) *Service {
	s.fileBrowser = fb
	return s
}

// RegBrowser keeps Windows machines' registry snapshots (regbrowser.Service).
type RegBrowser interface {
	Listings(ctx context.Context, task *models.MinionTask, session *models.MinionSession, pieces []protocol.RegPiece, now time.Time)
	TaskEnded(ctx context.Context, task *models.MinionTask)
}

func (s *Service) WithRegBrowser(rb RegBrowser) *Service {
	s.regBrowser = rb
	return s
}

// WithStreams gives the service the streams. Without it, a stream's chunks
// go where a download's do, and fail there.
func (s *Service) WithStreams(streams Streams) *Service {
	s.streams = streams
	return s
}

// StreamKnower is a Streams that knows, without a look at the tasks, the
// transfers of the streams it took lately (minionstreams.Service.Knows):
// their chunks go to it first.
type StreamKnower interface {
	Knows(session uuid.UUID, xfer []byte) bool
}

// knownStream: xfer is a stream's the streams service knows.
func (s *Service) knownStream(session *models.MinionSession, xfer []byte) bool {
	k, ok := s.streams.(StreamKnower)
	return ok && k.Knows(session.SessionID, xfer)
}

type streamPacer interface {
	TakeChunkPaced(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem, hold bool) (minionstreams.Reply, bool, error)
}

// streamChunk takes a chunk of a stream; handled false for another's.
func (s *Service) streamChunk(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem, i int, answered map[string]bool, hold bool) ([]cbor.RawMessage, bool, error) {
	if s.streams == nil {
		return nil, false, nil
	}
	var (
		reply   minionstreams.Reply
		handled bool
		err     error
	)
	if p, ok := s.streams.(streamPacer); ok {
		reply, handled, err = p.TakeChunkPaced(ctx, session, c, hold)
	} else {
		reply, handled, err = s.streams.TakeChunk(ctx, session, c)
	}
	if err != nil {
		return nil, true, fmt.Errorf("take a stream's chunk: %w", err)
	}
	if !handled {
		return nil, false, nil
	}
	if reply.Code != 0 {
		out, err := errItem(reply.Code, reply.Msg, i)
		return out, true, err
	}
	answered[string(c.Xfer)] = true
	if reply.Wait > 0 {
		paceNoteOf(ctx).soon(reply.Wait, s.now())
		return nil, true, nil
	}
	// The minion's ctx goes back on the ack that answers its chunk.
	ack := *reply.Ack
	ack.Ctx = c.Ctx
	item, err := protocol.MarshalCBOR(ack)
	if err != nil {
		return nil, true, err
	}
	return []cbor.RawMessage{item}, true, nil
}

// endStream checks a completed file_stream task's result data against the
// stream core relayed for it, recording a data problem on mismatch.
func (s *Service) endStream(ctx context.Context, task *models.MinionTask, res protocol.ResultItem) {
	if s.streams == nil || task.Result != protocol.ResultFileStream || task.State != models.MinionTaskDone || len(res.Data) == 0 {
		return
	}
	if problem := streamProblem(task.Stream, res); problem != "" {
		if after, err := s.tasks.SetDataProblem(ctx, task.TaskID, problem); err == nil {
			task.DataProblem = after.DataProblem
			s.publishTask(after)
		}
	}
}

func streamProblem(st *models.MinionTaskStream, res protocol.ResultItem) string {
	data, err := protocol.NamedResultData(protocol.ResultFileStream, res.Data)
	if err != nil {
		return "" // taskdata's check says it
	}
	f, err := protocol.ReadFileStream(res.Seq, data)
	switch {
	case err != nil:
		return "" // taskdata's check says it
	case st == nil:
		return "no stream was announced for it"
	case !bytes.Equal(f.Xfer, st.Xfer):
		return "the data names another transfer"
	case f.Size != uint64(st.Size):
		return fmt.Sprintf("the data says %d bytes, the stream announced %d", f.Size, st.Size)
	case len(f.SHA256) > 0 && len(st.SHA256) > 0 && !bytes.Equal(f.SHA256, st.SHA256):
		return "the data's SHA-256 is not the stream's"
	case len(f.SHA256) > 0 && st.Size == 0:
		empty := sha256.Sum256(nil)
		if !bytes.Equal(f.SHA256, empty[:]) {
			return "the data's SHA-256 is not the stream's"
		}
	}
	return ""
}
