package minionsync

import (
	"context"
	"fmt"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Files a minion sends (docs: contracts/minion-messages.md, File
// transfers): its chunks go to the files service, and each is answered with
// an ack saying how far core has the file, or why it does not take it.

// Files takes the chunks of the files minions send.
type Files interface {
	// TakeChunk takes one chunk. With hold, the ack of a capped file may
	// wait for its cap (Reply.Wait): core owes it then, as PacedAcks says.
	// Hold is for a call core makes to a bind-call page (takeChunk).
	TakeChunk(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem, hold bool) (minionfiles.Reply, error)
	// PacedAcks are the acks core owes the capped files of the session still
	// coming, due at now, and how long until the next is (minionfiles).
	PacedAcks(ctx context.Context, session *models.MinionSession, now time.Time) ([]minionfiles.Owed, time.Duration, error)
	// AckWent says the ack core owed a file went.
	AckWent(ctx context.Context, fileID uuid.UUID) error
	// AbortTask ends a task's file still coming, for a task that ended.
	AbortTask(ctx context.Context, taskID uuid.UUID, reason string) error
	// ReadChunk is n bytes of a kept file from off, for a minion pulling a
	// task file; ReleaseTaskFile drops one once no task needs it.
	ReadChunk(ctx context.Context, fileID uuid.UUID, off int64, n int) ([]byte, error)
	ReleaseTaskFile(ctx context.Context, fileID uuid.UUID) error
	// TakeScreenshot copies a screenshot task's data onto its picture, and
	// says why the data is not the picture core has ("" when it is).
	TakeScreenshot(ctx context.Context, taskID uuid.UUID, shot protocol.Screenshot) (string, error)
	// CheckDownload says why a file_download task's data is not the file core
	// received for it ("" when it is).
	CheckDownload(ctx context.Context, taskID uuid.UUID, dl protocol.FileDownload) (string, error)
}

// WithFiles gives the service the files minions send. Without it, a chunk
// is answered as an item not taken.
func (s *Service) WithFiles(files Files) *Service {
	s.files = files
	return s
}

// takeChunk takes one chunk of a file the minion sends: a stream's
// (streams.go), answered[xfer] then set, or a download's. The ack that
// answers it echoes its ctx (protocol.MaxTransferCtx): a minion that keeps
// nothing between messages (a bind-call page) finds there what it needs to
// send the next chunk. A download's chunk goes to the files service alone;
// the streams service has a stream's announcement, the chunks of a stream
// it knows, and those the files service passes on (a stream's it did not
// know: core restarted).
//
// hold is for a call core makes to a bind-call page, which can wait in no
// call: there core keeps a capped file's cap (models.Pace), and the ack of a
// chunk that came too soon waits (Reply.Wait): nothing answers it now, the
// outbox owes it (pace.go). A minion that waits in its exchange keeps the
// cap itself, and every chunk is answered at once.
func (s *Service) takeChunk(ctx context.Context, session *models.MinionSession, raw cbor.RawMessage, i int, answered map[string]bool, hold bool) ([]cbor.RawMessage, error) {
	var c protocol.ChunkItem
	if protocol.UnmarshalCBOR(raw, &c) != nil {
		return errItem(protocol.ErrItemBadMessage, "the chunk does not read", i)
	}
	if err := c.Validate(); err != nil {
		return errItem(protocol.ErrItemBadMessage, err.Error(), i)
	}
	announce := c.Off == 0 && len(c.Data) == 0 && c.Total != nil && c.Task != nil
	if announce || s.knownStream(session, c.Xfer) {
		if out, handled, err := s.streamChunk(ctx, session, c, i, answered, hold); handled || err != nil {
			return out, err
		}
	}
	if s.files == nil {
		if out, handled, err := s.streamChunk(ctx, session, c, i, answered, hold); handled || err != nil {
			return out, err
		}
		return errItem(protocol.ErrItemUnknownItem, "no files are taken", i)
	}
	reply, err := s.files.TakeChunk(ctx, session, c, hold)
	if err != nil {
		return nil, fmt.Errorf("take a chunk: %w", err)
	}
	if reply.Pass {
		if out, handled, err := s.streamChunk(ctx, session, c, i, answered, hold); handled || err != nil {
			return out, err
		}
	}
	if reply.Code != 0 {
		return errItem(reply.Code, reply.Msg, i)
	}
	if reply.Wait > 0 {
		// Kept, its ack owed: the page is called again when it is due.
		paceNoteOf(ctx).soon(reply.Wait, s.now())
		return nil, nil
	}
	next := uint64(reply.Next)
	data, err := protocol.MarshalCBOR(protocol.AckItem{T: protocol.ItemAck, Xfer: c.Xfer, Next: &next, Ctx: c.Ctx})
	if err != nil {
		return nil, err
	}
	return []cbor.RawMessage{data}, nil
}

// endFile ends the file of a task that ended before all of it came.
func (s *Service) endFile(ctx context.Context, task *models.MinionTask) {
	// A stream's copy too (minionfiles, streams.go): one the stream did not
	// pass through whole; a screenshot's picture; and any in-flight transfers
	// of a mass_file_download task (completed files stay kept).
	if s.files == nil || (task.Result != protocol.ResultFileDownload && task.Result != protocol.ResultFileStream &&
		task.Result != protocol.ResultScreenshot && task.Result != protocol.ResultMassFileDownload) {
		return
	}
	reason := "the task ended before all of its file came"
	if task.State != models.MinionTaskDone {
		reason = "the task " + map[string]string{models.MinionTaskCancelled: "was stopped", models.MinionTaskFailed: "failed"}[task.State]
		if task.Err != "" {
			reason += ": " + task.Err
		}
	}
	_ = s.files.AbortTask(ctx, task.TaskID, reason)
}

// endScreenshot takes a screenshot task's data, from its last part: the
// picture's size in pixels and its screen go onto its file, and data that is
// not the picture core has is the task's data problem.
func (s *Service) endScreenshot(ctx context.Context, task *models.MinionTask, res protocol.ResultItem) {
	if s.files == nil || task.Result != protocol.ResultScreenshot || len(res.Data) == 0 {
		return
	}
	data, err := protocol.NamedResultData(protocol.ResultScreenshot, res.Data)
	if err != nil {
		return // taskdata's check says it
	}
	shot, err := protocol.ReadScreenshot(res.Seq, data)
	if err != nil {
		return // taskdata's check says it
	}
	problem, err := s.files.TakeScreenshot(ctx, task.TaskID, *shot)
	if err != nil {
		s.logger.Error("minion screenshot: take its data", zap.String("task_id", task.TaskID.String()), zap.Error(err))
		return
	}
	if problem != "" {
		if after, err := s.tasks.SetDataProblem(ctx, task.TaskID, problem); err == nil {
			task.DataProblem = after.DataProblem
			s.publishTask(after)
		}
	}
}

// endDownload checks a completed file_download task's data against the file
// core received for it, recording a data problem on mismatch.
func (s *Service) endDownload(ctx context.Context, task *models.MinionTask, res protocol.ResultItem) {
	if s.files == nil || task.Result != protocol.ResultFileDownload || task.State != models.MinionTaskDone || len(res.Data) == 0 {
		return
	}
	data, err := protocol.NamedResultData(protocol.ResultFileDownload, res.Data)
	if err != nil {
		return // taskdata's check says it
	}
	dl, err := protocol.ReadFileDownload(res.Seq, data)
	if err != nil {
		return // taskdata's check says it
	}
	problem, err := s.files.CheckDownload(ctx, task.TaskID, *dl)
	if err != nil {
		s.logger.Error("minion download: check its data", zap.String("task_id", task.TaskID.String()), zap.Error(err))
		return
	}
	if problem != "" {
		if after, err := s.tasks.SetDataProblem(ctx, task.TaskID, problem); err == nil {
			task.DataProblem = after.DataProblem
			s.publishTask(after)
		}
	}
}
