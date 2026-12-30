// Package minionfiles keeps the files minions send core (docs:
// contracts/minion-messages.md, File transfers): a download_file task's file,
// or a screenshot task's picture (screenshots.go), comes in chunks, in
// order, each acked with how far core has it. Each chunk
// is kept as an object of its own (staging/<file>/<offset>), so any core pod
// takes the next one; the chunks of one transfer are taken one at a time
// (core is one instance: docs, One core instance), so a copy of a chunk sent
// twice at once, sized for another connection, never writes over the one
// kept. When the last comes, the chunks are joined into one object
// (files/<file>) in the background, a few files at a time, checked against
// the size and SHA-256 the minion said, and dropped. A transfer with no chunk
// for a day is given up. The files stay in the minion files bucket until
// their operation is deleted.
package minionfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"sync"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

// Store is the bucket the files and their chunks are kept in
// (blob.S3Store).
type Store interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	PutStream(ctx context.Context, key string, body io.Reader, contentType string) (int64, error)
	Get(ctx context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error)
	// GetRange reads n bytes from off (n < 0: to the end) in one request.
	GetRange(ctx context.Context, key string, off, n int64) (io.ReadCloser, error)
	Head(ctx context.Context, key string) (blob.ObjectInfo, error)
	// List is the objects under prefix, in key order, after startAfter.
	List(ctx context.Context, prefix, startAfter string, most int) ([]blob.ListedObject, error)
	Delete(ctx context.Context, key string) error
}

// Tasks reads the task a transfer says it is for, and which tasks name a
// task file; it records why a screenshot's picture is not one.
type Tasks interface {
	FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error)
	UploadFileUse(ctx context.Context, fileID uuid.UUID) (open, named bool, err error)
	SetDataProblem(ctx context.Context, taskID uuid.UUID, problem string) (*models.MinionTask, error)
}

type Config struct {
	// MaxSize is the largest file taken.
	MaxSize int64
	// IdleAfter gives up a transfer with no chunk for that long.
	IdleAfter time.Duration
	// SweepEvery is how often idle transfers, and joins a stopped core left,
	// are looked for.
	SweepEvery time.Duration
}

type Service struct {
	files  repository.IMinionFileRepository
	tasks  Tasks
	store  Store
	bus    eventbus.IEventBus
	cfg    Config
	logger *zap.Logger
	now    func() time.Time

	// joining are the files this core is joining now; joins holds a place
	// for each join under way (joinsAtOnce).
	joining sync.Map
	joins   chan struct{}
	// xfers takes a transfer's chunks one at a time.
	xfers keyedLocks
	// thumbs holds a place for each thumbnail being made (a picture is
	// decoded whole).
	thumbs chan struct{}
	// changes wakes the readers of files still coming (live.go); livePoll is
	// how often they look when no notice comes.
	changes  *changes
	livePoll time.Duration
	// onKept is called when a minion-sent file reaches MinionFileComplete.
	onKept func(context.Context, models.MinionFile)
	stop   chan struct{}
	wg     sync.WaitGroup
}

// OnFileKept registers a hook called when a minion-sent file reaches
// MinionFileComplete (used by filebrowser to index mass_file_download files
// as they finish).
func (s *Service) OnFileKept(fn func(context.Context, models.MinionFile)) *Service {
	s.onKept = fn
	return s
}

func (s *Service) notifyKept(f models.MinionFile) {
	if s.onKept == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.onKept(context.Background(), f)
	}()
}

func NewService(files repository.IMinionFileRepository, tasks Tasks, store Store, bus eventbus.IEventBus, cfg Config, logger *zap.Logger) *Service {
	return &Service{files: files, tasks: tasks, store: store, bus: bus, cfg: cfg, logger: logger.Named("minionfiles"),
		now: func() time.Time { return time.Now().UTC() }, thumbs: make(chan struct{}, thumbsAtOnce), joins: make(chan struct{}, joinsAtOnce),
		changes:  newChanges(),
		livePoll: livePoll, stop: make(chan struct{})}
}

func objectKey(fileID uuid.UUID) string { return "files/" + fileID.String() }

func stagingKey(fileID uuid.UUID, off int64) string {
	return fmt.Sprintf("%s%020d", stagingPrefix(fileID), off)
}

func stagingPrefix(fileID uuid.UUID) string { return "staging/" + fileID.String() + "/" }

// joinsAtOnce is how many files are joined at once: each join's upload holds
// a part of the file in memory (up to the store's part size, 16 MiB, for a
// file of more).
const joinsAtOnce = 4

// Reply is core's answer to a chunk: how far it has the file, or a problem
// (an err item's code and message). Pass: the chunk is not a download's
// (a stream's, minionstreams): Code and Msg are the answer when no other
// service takes it either. Wait: the chunk is kept and its ack waits that
// long, for a capped file taken with hold (TakeChunk); nothing answers it
// now.
type Reply struct {
	Next int64
	Code int
	Msg  string
	Pass bool
	Wait time.Duration
}

func refuse(code int, msg string) Reply { return Reply{Code: code, Msg: msg} }

// Owed is an ack core owes a page for a chunk it took: of which file and
// transfer, and what it says.
type Owed struct {
	FileID uuid.UUID
	Xfer   []byte
	Ack    protocol.AckItem
}

// TakeChunk takes one chunk of a transfer under session. A chunk past where
// the file is (one sent again, or out of order) is not kept: the answer says
// where to go on from. A chunk of no download (a stream's) passes.
//
// A capped file's (models.Pace) chunk is answered at once, as any other,
// unless hold is set: then the ack waits until the bucket holds such a chunk
// again (Reply.Wait), and core owes it from then (PacedAcks). Hold is for a
// minion that can wait in no call (a bind-call page), where core keeps the
// cap; one that waits in its exchange keeps the cap itself, and needs no
// hold. The last chunk's ack never waits.
func (s *Service) TakeChunk(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem, hold bool) (Reply, error) {
	defer s.xfers.lock(session.SessionID.String() + string(c.Xfer))()
	f, err := s.files.FindByXfer(ctx, session.SessionID, c.Xfer)
	if repository.IsNotFound(err) {
		if c.Off != 0 {
			// A stream's (minionstreams: one core keeps no copy of), or a
			// transfer core does not have: unknown_task, as for any item
			// about a transfer the receiver does not have.
			return Reply{Pass: true, Code: protocol.ErrItemUnknownTask, Msg: "no such transfer: send it from 0"}, nil
		}
		var reply *Reply
		if f, reply, err = s.begin(ctx, session, c); err != nil || reply != nil {
			if reply != nil {
				return *reply, err
			}
			return Reply{}, err
		}
	} else if err != nil {
		return Reply{}, fmt.Errorf("load the transfer: %w", err)
	}

	switch f.State {
	case models.MinionFileComplete, models.MinionFileJoining:
		return Reply{Next: f.Received}, nil
	case models.MinionFileFailed, models.MinionFileCancelled, models.MinionFileDeleted:
		return refuse(protocol.ErrItemBadMessage, "the transfer ended: "+f.Err), nil
	}
	if c.Off > math.MaxInt64-uint64(len(c.Data)) {
		return refuse(protocol.ErrItemBadMessage, fmt.Sprintf("past the file's %d bytes", f.Total)), nil
	}
	off, n := int64(c.Off), int64(len(c.Data))
	if off != f.Received {
		return Reply{Next: f.Received}, nil
	}
	if off+n > f.Total {
		return refuse(protocol.ErrItemBadMessage, fmt.Sprintf("past the file's %d bytes", f.Total)), nil
	}
	last := off+n == f.Total
	if last && c.SHA256 == nil {
		return refuse(protocol.ErrItemBadMessage, "the last chunk says sha256"), nil
	}
	// A one-chunk file goes straight to its kept object, checked in memory,
	// without staging or a background join.
	if off == 0 && last {
		return s.keepWhole(ctx, f, c)
	}
	if n > 0 {
		if err := s.store.Put(ctx, stagingKey(f.FileID, off), bytes.NewReader(c.Data), n, "application/octet-stream"); err != nil {
			return Reply{}, fmt.Errorf("keep a chunk: %w", err)
		}
	}
	before := f.LastChunkAt
	// A capped transfer's bucket goes with the chunk, in one write: a core
	// that stopped between the two would owe an ack it forgot. What the first
	// bytes say the file is goes in the same write, so a live view has it.
	at := s.now()
	set, wait := paceSet(f, c, n, last, hold, at)
	if off == 0 && n > 0 {
		if set == nil {
			set = bson.M{}
		}
		set["content_type"] = mimetype.Detect(c.Data[:min(len(c.Data), sniffLen)]).String()
	}
	after, err := s.files.Advance(ctx, f.FileID, off, n, at, set)
	if repository.IsNotFound(err) {
		// Raced by the same chunk sent again: where it is now.
		now, err := s.files.FindByID(ctx, f.FileID)
		if err != nil {
			return Reply{}, err
		}
		return Reply{Next: now.Received}, nil
	}
	if err != nil {
		return Reply{}, fmt.Errorf("advance the transfer: %w", err)
	}
	if last {
		if after, err = s.files.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, models.MinionFileJoining,
			bson.M{"sha256": c.SHA256}); err != nil {
			return Reply{}, fmt.Errorf("finish the transfer: %w", err)
		}
		s.goJoin(*after)
		s.publish(after)
		return Reply{Next: after.Received}, nil
	}
	// Its readers hear of each chunk; its watchers of its first, then once
	// a second at most while it comes (progressDue).
	s.changes.notify(after.FileID)
	if off == 0 || progressDue(before, after.LastChunkAt) {
		s.publish(after)
	}
	return Reply{Next: after.Received, Wait: wait}, nil
}

// keepWhole keeps a one-chunk file directly in its final object, checked
// against its SHA-256 in memory, with no staging object or join pass.
func (s *Service) keepWhole(ctx context.Context, f *models.MinionFile, c protocol.ChunkItem) (Reply, error) {
	n := int64(len(c.Data))
	at := s.now()
	sum := sha256.Sum256(c.Data)
	if !bytes.Equal(sum[:], c.SHA256) {
		const problem = "its SHA-256 is not the one the minion said"
		after, err := s.files.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, models.MinionFileFailed,
			bson.M{"received": n, "last_chunk_at": at, "err": problem, "done_at": at})
		if repository.IsNotFound(err) {
			now, ferr := s.files.FindByID(ctx, f.FileID)
			if ferr != nil {
				return Reply{}, ferr
			}
			return Reply{Next: now.Received}, nil
		}
		if err != nil {
			return Reply{}, fmt.Errorf("finish the transfer: %w", err)
		}
		s.logger.Warn("minion file did not check out", zap.String("file_id", f.FileID.String()), zap.String("problem", problem))
		s.publish(after)
		return Reply{Next: after.Received}, nil
	}
	if err := s.store.Put(ctx, objectKey(f.FileID), bytes.NewReader(c.Data), n, "application/octet-stream"); err != nil {
		return Reply{}, fmt.Errorf("keep the file: %w", err)
	}
	ct := mimetype.Detect(c.Data[:min(len(c.Data), sniffLen)]).String()
	after, err := s.files.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, models.MinionFileComplete,
		bson.M{"received": n, "last_chunk_at": at, "done_at": at, "content_type": ct, "sha256": sum[:]})
	if repository.IsNotFound(err) {
		now, ferr := s.files.FindByID(ctx, f.FileID)
		if ferr != nil {
			return Reply{}, ferr
		}
		return Reply{Next: now.Received}, nil
	}
	if err != nil {
		return Reply{}, fmt.Errorf("finish the transfer: %w", err)
	}
	s.logger.Info("minion file kept", zap.String("file_id", f.FileID.String()), zap.Int64("size", f.Total))
	s.publish(after)
	s.notifyKept(*after)
	if after.Kind == models.MinionFileKindScreenshot {
		raw := bytes.Clone(c.Data)
		shot := *after
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if updated := s.keptScreenshot(context.Background(), shot, raw); updated != nil {
				s.publish(updated)
			}
		}()
	}
	return Reply{Next: after.Received}, nil
}

// paceSet is what the chunk of a capped file sets on it: its bucket after
// the chunk, and, with hold, when core owes the chunk's ack: when the bucket
// holds such a chunk again, the size the page sends next, as best core
// knows. None, and no wait, for a file without a cap and for the last chunk.
func paceSet(f *models.MinionFile, c protocol.ChunkItem, n int64, last, hold bool, now time.Time) (bson.M, time.Duration) {
	if f.MaxRate <= 0 || last {
		return nil, 0
	}
	b := f.Pace().Took(n, now)
	set := bson.M{"pace_full_at": b.FullAt}
	if !hold {
		return set, 0
	}
	wait := b.Wait(n, now)
	if wait > 0 {
		set["pace_due_at"], set["ctx"] = now.Add(wait), c.Ctx
	} else {
		set["pace_due_at"] = nil
	}
	return set, wait
}

// PacedAcks are the acks core owes the capped files of a session still
// coming, those due at now; and how long until the next of them is. A page
// core calls is told to go on with them (minionsync).
func (s *Service) PacedAcks(ctx context.Context, session *models.MinionSession, now time.Time) ([]Owed, time.Duration, error) {
	files, err := s.files.CappedReceiving(ctx, session.SessionID)
	if err != nil {
		return nil, 0, err
	}
	var out []Owed
	var wait time.Duration
	for _, f := range files {
		if f.PaceDueAt == nil {
			continue
		}
		if f.PaceDueAt.After(now) {
			if w := f.PaceDueAt.Sub(now); wait == 0 || w < wait {
				wait = w
			}
			continue
		}
		next := uint64(f.Received)
		out = append(out, Owed{FileID: f.FileID, Xfer: f.Xfer, Ack: protocol.AckItem{T: protocol.ItemAck, Xfer: f.Xfer, Next: &next, Ctx: f.Ctx}})
	}
	return out, wait, nil
}

// AckWent says the ack core owed a file went (PacedAcks): it owes none until
// a chunk of it waits again.
func (s *Service) AckWent(ctx context.Context, fileID uuid.UUID) error {
	return s.files.AckWent(ctx, fileID)
}

// progressDue says whether a transfer's progress, last told at the chunk of
// before, is news again at the chunk of now: once in each second it moves
// in. A state change is always news.
func progressDue(before, now time.Time) bool {
	return before.Unix() != now.Unix()
}

// begin starts a transfer from its first chunk: for a file_download or a
// screenshot task of the session, of a size taken.
func (s *Service) begin(ctx context.Context, session *models.MinionSession, c protocol.ChunkItem) (*models.MinionFile, *Reply, error) {
	// 16 bytes: the chunk's Validate checked it.
	taskID, _ := uuid.FromBytes(c.Task)
	t, err := s.tasks.FindByTaskID(ctx, taskID)
	if repository.IsNotFound(err) {
		t, err = nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("load the task: %w", err)
	}
	// A task the minion names that is not its session's: told, not an error.
	if t == nil || t.SessionID != session.SessionID {
		r := refuse(protocol.ErrItemUnknownTask, "no such task under this session")
		return nil, &r, nil
	}
	if t.Result == protocol.ResultFileStream {
		// A stream's chunk from 0 (minionstreams).
		r := refuse(protocol.ErrItemBadMessage, "no such stream under this session")
		r.Pass = true
		return nil, &r, nil
	}
	if !sendsFile(t.Result) {
		r := refuse(protocol.ErrItemBadMessage, "the task's command does not send a file (result file_download, screenshot, or mass_file_download)")
		return nil, &r, nil
	}
	if t.Finished() {
		// Its end ended its transfers (AbortTask): a new one would never be.
		r := refuse(protocol.ErrItemUnknownTask, "the task ended")
		return nil, &r, nil
	}
	if *c.Total > math.MaxInt64 || *c.Total > uint64(max(s.cfg.MaxSize, 0)) {
		r := refuse(protocol.ErrItemTooLarge, fmt.Sprintf("a file of %d bytes is over core's %d", *c.Total, s.cfg.MaxSize))
		return nil, &r, nil
	}
	// Single-file results (file_download, screenshot) have one file coming:
	// a new transfer ends any earlier receiving transfer on the task.
	// mass_file_download may send many files; only an in-flight receiving
	// transfer for the same path (task, name) is superseded on restart.
	if t.Result == protocol.ResultMassFileDownload {
		if c.Name != "" {
			if err := s.endTaskFilesNamed(ctx, taskID, c.Name, models.MinionFileCancelled, "the minion started the file over"); err != nil {
				return nil, nil, fmt.Errorf("end the task's earlier transfer: %w", err)
			}
		}
	} else if err := s.endTaskFiles(ctx, taskID, models.MinionFileCancelled, "the minion started the file over"); err != nil {
		return nil, nil, fmt.Errorf("end the task's earlier transfer: %w", err)
	}
	f := &models.MinionFile{FileID: uuid.New(), Kind: kindOf(t.Result), OperationID: t.OperationID, SessionID: session.SessionID,
		TaskID: taskID, Xfer: c.Xfer, Name: c.Name, Total: int64(*c.Total), State: models.MinionFileReceiving, LastChunkAt: s.now(),
		MaxRate: t.MaxRate}
	if f.Kind == models.MinionFileKindScreenshot {
		f.Machine = models.FsMachineKey(*session)
	}
	if err := s.files.Insert(ctx, f); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			f, err = s.files.FindByXfer(ctx, session.SessionID, c.Xfer)
			return f, nil, err
		}
		return nil, nil, fmt.Errorf("start the transfer: %w", err)
	}
	s.logger.Info("minion file transfer started", zap.String("file_id", f.FileID.String()), zap.String("name", f.Name),
		zap.Int64("total", f.Total), zap.String("task_id", taskID.String()))
	return f, nil, nil
}

func (s *Service) goJoin(f models.MinionFile) {
	if _, busy := s.joining.LoadOrStore(f.FileID, true); busy {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.joining.Delete(f.FileID)
		s.joins <- struct{}{}
		defer func() { <-s.joins }()
		s.join(context.Background(), f)
	}()
}

// errPastSize: the chunks hold more than the size the minion said.
var errPastSize = errors.New("the chunks hold more than the size said")

// join makes the file's object from its chunks, in order, checks it, and
// drops the chunks. What its first bytes say it is becomes its content type.
// The object is put with its size known: one upload for a small file, parts
// of a few MiB for a large one, rather than the store's buffer for an object
// of unknown size.
func (s *Service) join(ctx context.Context, f models.MinionFile) {
	pr, pw := io.Pipe()
	sum := sha256.New()
	head := &prefix{max: sniffLen}
	read := make(chan error, 1)
	go func() {
		var off int64
		for off < f.Total {
			body, err := s.store.GetRange(ctx, stagingKey(f.FileID, off), 0, -1)
			if err != nil {
				err = fmt.Errorf("chunk at %d: %w", off, err)
				read <- err
				pw.CloseWithError(err)
				return
			}
			// One byte past the size tells chunks that hold more.
			n, err := io.Copy(io.MultiWriter(pw, sum, head), io.LimitReader(body, f.Total-off+1))
			_ = body.Close()
			switch {
			case err == nil && n == 0:
				err = errors.New("empty")
			case err == nil && off+n > f.Total:
				err = errPastSize
			}
			if err != nil {
				err = fmt.Errorf("chunk at %d: %w", off, err)
				read <- err
				pw.CloseWithError(err)
				return
			}
			off += n
		}
		read <- nil
		_ = pw.Close()
	}()
	err := s.store.Put(ctx, objectKey(f.FileID), pr, f.Total, "application/octet-stream")
	// A store that took its bytes and stopped reading leaves the rest unread:
	// the reading ends on the closed pipe.
	_ = pr.CloseWithError(errPastSize)
	rerr := <-read
	var problem string
	switch {
	case err != nil:
		problem = "could not join its chunks: " + err.Error()
	case rerr != nil:
		problem = "could not join its chunks: " + rerr.Error()
	case f.SHA256 != nil && !bytes.Equal(sum.Sum(nil), f.SHA256):
		problem = "its SHA-256 is not the one the minion said"
	}
	now := s.now()
	var after *models.MinionFile
	if problem != "" {
		_ = s.store.Delete(ctx, objectKey(f.FileID))
		after, err = s.files.Move(ctx, f.FileID, []string{models.MinionFileJoining}, models.MinionFileFailed,
			bson.M{"err": problem, "done_at": now})
		s.logger.Warn("minion file did not check out", zap.String("file_id", f.FileID.String()), zap.String("problem", problem))
	} else {
		// A stream resumed from the middle ends without the minion's SHA-256
		// (streams.go): the copy's own is kept.
		after, err = s.files.Move(ctx, f.FileID, []string{models.MinionFileJoining}, models.MinionFileComplete,
			bson.M{"done_at": now, "content_type": mimetype.Detect(head.b).String(), "sha256": sum.Sum(nil)})
		s.logger.Info("minion file kept", zap.String("file_id", f.FileID.String()), zap.Int64("size", f.Total))
	}
	if err != nil {
		s.logger.Error("minion file: record the end", zap.String("file_id", f.FileID.String()), zap.Error(err))
		return
	}
	s.dropStaging(ctx, *after)
	// A screenshot's picture: checked to be one, and its thumbnail made.
	if after.Kind == models.MinionFileKindScreenshot && after.State == models.MinionFileComplete {
		if shot := s.keptScreenshot(ctx, *after, nil); shot != nil {
			after = shot
		}
	}
	s.publish(after)
	if after.State == models.MinionFileComplete {
		s.notifyKept(*after)
	}
}

// sniffLen is how much of a file its type is read from: mimetype's own
// default.
const sniffLen = 3072

// prefix keeps the first max bytes written to it.
type prefix struct {
	b   []byte
	max int
}

func (p *prefix) Write(b []byte) (int, error) {
	if room := p.max - len(p.b); room > 0 {
		p.b = append(p.b, b[:min(room, len(b))]...)
	}
	return len(b), nil
}

// dropStaging deletes a file's chunks: every one under its prefix, listed
// (a thousand to a request), whatever their sizes.
func (s *Service) dropStaging(ctx context.Context, f models.MinionFile) {
	objs, err := s.store.List(ctx, stagingPrefix(f.FileID), "", 0)
	if err != nil {
		s.logger.Warn("minion file: list its chunks", zap.String("file_id", f.FileID.String()), zap.Error(err))
		return
	}
	for _, o := range objs {
		_ = s.store.Delete(ctx, o.Key)
	}
}

// AbortTask ends the files of a task that ended without them (stopped, or
// failed on the way): cancelled, their chunks dropped. Nothing for a file
// that ended already, or a task without one.
func (s *Service) AbortTask(ctx context.Context, taskID uuid.UUID, reason string) error {
	return s.endTaskFiles(ctx, taskID, models.MinionFileCancelled, reason)
}

// endTaskFiles ends every file of the task still coming, its chunks
// dropped.
func (s *Service) endTaskFiles(ctx context.Context, taskID uuid.UUID, state, reason string) error {
	files, err := s.files.ListByTask(ctx, taskID, 0)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.TaskID != taskID || f.State != models.MinionFileReceiving {
			continue
		}
		if err := s.end(ctx, f, state, reason); err != nil {
			return err
		}
	}
	return nil
}

// endTaskFilesNamed ends any receiving transfer of the task with the given
// path/name, leaving completed files and other paths intact.
func (s *Service) endTaskFilesNamed(ctx context.Context, taskID uuid.UUID, name, state, reason string) error {
	files, err := s.files.ListByTask(ctx, taskID, 0)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.TaskID != taskID || f.State != models.MinionFileReceiving || f.Name != name {
			continue
		}
		if err := s.end(ctx, f, state, reason); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) end(ctx context.Context, f models.MinionFile, state, reason string) error {
	after, err := s.files.Move(ctx, f.FileID, []string{models.MinionFileReceiving}, state, bson.M{"err": reason, "done_at": s.now()})
	if repository.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	s.dropStaging(ctx, *after)
	s.publish(after)
	return nil
}

// Open is a kept file's bytes.
func (s *Service) Open(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, *models.MinionFile, error) {
	f, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}
	if f.State != models.MinionFileComplete {
		return nil, f, fmt.Errorf("the file is %s", f.State)
	}
	body, _, err := s.store.Get(ctx, objectKey(f.FileID))
	return body, f, err
}

// File is a task's file, nil for none.
func (s *Service) File(ctx context.Context, taskID uuid.UUID) (*models.MinionFile, error) {
	f, err := s.files.FindByTask(ctx, taskID)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	return f, err
}

// FilesOfTask are a task's files, oldest first: a factory command's (those
// its result named, AdoptFactoryFiles) or a mass_file_download task's files.
func (s *Service) FilesOfTask(ctx context.Context, taskID uuid.UUID) ([]models.MinionFile, error) {
	return s.files.ListByTask(ctx, taskID, 0)
}

// FileByID is a file by its id, nil for none.
func (s *Service) FileByID(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error) {
	f, err := s.files.FindByID(ctx, fileID)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	return f, err
}

// FilesByIDs loads several files by id in one query, keyed by FileID.
func (s *Service) FilesByIDs(ctx context.Context, fileIDs []uuid.UUID) (map[uuid.UUID]models.MinionFile, error) {
	list, err := s.files.FindByIDs(ctx, fileIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]models.MinionFile, len(list))
	for _, f := range list {
		out[f.FileID] = f
	}
	return out, nil
}

// ErrScreenshotDelete is a delete of a download, task file, or incomplete
// screenshot rather than a complete screenshot.
var ErrScreenshotDelete = errors.New("only a complete screenshot can be deleted")

// DeleteScreenshot drops a complete screenshot's picture, thumbnail, staging
// chunks and record. Its task stays.
func (s *Service) DeleteScreenshot(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error) {
	f, err := s.files.FindByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if f.Kind != models.MinionFileKindScreenshot || f.State != models.MinionFileComplete {
		return f, ErrScreenshotDelete
	}
	if err := s.store.Delete(ctx, objectKey(f.FileID)); err != nil {
		return f, err
	}
	if f.Thumb {
		if err := s.store.Delete(ctx, thumbKey(f.FileID)); err != nil {
			return f, err
		}
	}
	s.dropStaging(ctx, *f)
	if err := s.files.Delete(ctx, f.FileID); err != nil {
		return f, err
	}
	s.publish(f)
	return f, nil
}

// PurgeTaskFiles permanently deletes the files owned by taskID (their bytes,
// thumbnails, staging chunks and records) and unlinks taskID from any files it
// only borrowed via AlsoTasks (such as a composite parent borrowing a subtask's
// file). Returns the IDs of files that were deleted.
func (s *Service) PurgeTaskFiles(ctx context.Context, taskID uuid.UUID) ([]uuid.UUID, error) {
	files, err := s.files.ListByTask(ctx, taskID, 0)
	if err != nil {
		return nil, err
	}
	var deleted []uuid.UUID
	for _, f := range files {
		if f.TaskID != taskID {
			if err := s.files.RemoveAlsoTask(ctx, f.FileID, taskID); err != nil {
				return deleted, err
			}
			continue
		}
		_ = s.store.Delete(ctx, objectKey(f.FileID))
		if f.Thumb || f.Kind == models.MinionFileKindScreenshot {
			_ = s.store.Delete(ctx, thumbKey(f.FileID))
		}
		s.dropStaging(ctx, f)
		if err := s.files.Delete(ctx, f.FileID); err != nil {
			return deleted, err
		}
		deleted = append(deleted, f.FileID)
		s.changes.notify(f.FileID)
		if s.bus != nil {
			for _, also := range f.AlsoTasks {
				if also != taskID {
					s.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{
						TaskID: also.String(), SessionID: f.SessionID.String(), OperationID: f.OperationID.String(),
					}))
				}
			}
		}
	}
	return deleted, nil
}

// RemoveDownloadedFile deletes a downloaded file's bytes, thumbnail and
// staging chunks while marking its MinionFile row DELETED so its task shows
// who removed the file, when and why. Returns true when a non-deleted file
// was transitioned to DELETED.
func (s *Service) RemoveDownloadedFile(ctx context.Context, fileID, by uuid.UUID, reason string, at time.Time) (bool, error) {
	f, err := s.files.FindByID(ctx, fileID)
	if repository.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if f.State == models.MinionFileDeleted {
		return false, nil
	}
	_ = s.store.Delete(ctx, objectKey(f.FileID))
	if f.Thumb || f.Kind == models.MinionFileKindScreenshot {
		_ = s.store.Delete(ctx, thumbKey(f.FileID))
	}
	s.dropStaging(ctx, *f)
	after, err := s.files.MarkDeleted(ctx, f.FileID, by, reason, at)
	if repository.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	s.publish(after)
	if s.bus != nil {
		for _, also := range after.AlsoTasks {
			if also != after.TaskID {
				s.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{
					TaskID: also.String(), SessionID: after.SessionID.String(), OperationID: after.OperationID.String(),
				}))
			}
		}
	}
	return true, nil
}

// DeleteByOperation drops an operation's files, bytes and all.
func (s *Service) DeleteByOperation(ctx context.Context, operationID uuid.UUID) error {
	files, err := s.files.ListByOperation(ctx, operationID)
	if err != nil {
		return err
	}
	for _, f := range files {
		_ = s.store.Delete(ctx, objectKey(f.FileID))
		if f.Kind == models.MinionFileKindScreenshot {
			_ = s.store.Delete(ctx, thumbKey(f.FileID))
		}
		s.dropStaging(ctx, f)
	}
	return s.files.DeleteByOperationID(ctx, operationID)
}

// Start sweeps now and every SweepEvery: idle transfers are given up,
// joins a stopped core left are taken up again.
func (s *Service) Start() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		tick := time.NewTicker(s.cfg.SweepEvery)
		defer tick.Stop()
		for {
			s.Sweep(context.Background())
			select {
			case <-s.stop:
				return
			case <-tick.C:
			}
		}
	}()
}

func (s *Service) Stop() {
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	s.wg.Wait()
}

// Sweep gives up transfers idle for IdleAfter, joins anew the files left
// joining for a while (a core stopped on the way), and drops the task files
// no task needs any more.
func (s *Service) Sweep(ctx context.Context) {
	s.sweepTaskFiles(ctx)
	files, err := s.files.Idle(ctx, s.now().Add(-s.cfg.IdleAfter))
	if err != nil {
		s.logger.Error("minion files: sweep", zap.Error(err))
		return
	}
	for _, f := range files {
		switch f.State {
		case models.MinionFileReceiving:
			if err := s.end(ctx, f, models.MinionFileFailed, "no chunk came for "+s.cfg.IdleAfter.String()); err != nil {
				s.logger.Error("minion files: give up", zap.String("file_id", f.FileID.String()), zap.Error(err))
			}
		case models.MinionFileJoining:
			s.goJoin(f)
		}
	}
}

func (s *Service) publish(f *models.MinionFile) {
	s.changes.notify(f.FileID)
	if s.bus == nil {
		return
	}
	s.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{
		TaskID: f.TaskID.String(), SessionID: f.SessionID.String(), OperationID: f.OperationID.String(),
	}))
}

// keyedLocks are mutexes by key, each kept while someone holds or waits
// for it.
type keyedLocks struct {
	mu sync.Mutex
	m  map[string]*keyedLock
}

type keyedLock struct {
	sync.Mutex
	users int
}

// lock takes key's mutex; the func returned lets it go.
func (k *keyedLocks) lock(key string) func() {
	k.mu.Lock()
	if k.m == nil {
		k.m = map[string]*keyedLock{}
	}
	l := k.m[key]
	if l == nil {
		l = &keyedLock{}
		k.m[key] = l
	}
	l.users++
	k.mu.Unlock()
	l.Lock()
	return func() {
		l.Unlock()
		k.mu.Lock()
		if l.users--; l.users == 0 {
			delete(k.m, key)
		}
		k.mu.Unlock()
	}
}
