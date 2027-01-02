package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	minionTaskCollection     = "minion_tasks"
	minionTaskPartCollection = "minion_task_parts"
)

// MinionTaskResult is what a result part brings to its task.
type MinionTaskResult struct {
	// As is the session's acting identity: the task's when this part acks
	// it and it has none of its own.
	As   *models.MinionIdentity
	Seq  uint64
	Done bool
	OK   *bool
	Exit *int64
	Err  string
	Out  []byte
	// Data is the part's data, the CBOR map as it came.
	Data []byte
	At   time.Time
	// Named turns Data, as it came, into its result's named shape
	// (protocol.NamedResultData), before anything else reads it; nil: kept
	// as it came.
	Named func(result string, data []byte) ([]byte, error)
	// Check checks Data against the task's result (taskdata.Check), first
	// reading the data of the task's first part when the check needs it;
	// nil: no check.
	Check func(result string, seq uint64, data []byte, first func() []byte) error
	// Compose is the part's data for a part without, made from what else
	// it carries for the task's result (a dir_listing from its listing:
	// taskdata.ListingData); nil, or nil data: none.
	Compose func(result string) []byte
	// Keep is what the part keeps of its data, named, for a result that
	// keeps some of it elsewhere (an event sequence's events: Taken gets
	// them); nil: all of it.
	Keep func(result string, data []byte) []byte
	// Taken is called with the part's data as it came, named, once the
	// part is kept: what Keep left out goes elsewhere (taskevents). Only a
	// part core had not had.
	Taken func(t *models.MinionTask, data []byte) error
	// Latest: the task's result has every part say its data whole
	// (taskdata.Latest): the newest is kept on the task, not on its part.
	Latest func(result string) bool
	// Ctx is a part's ctx (not done): where the minion stands with the task,
	// kept on it (ResumeCtx) when the part is the newest to say one.
	Ctx []byte
}

// ErrMinionTaskEnded is AddResult's answer to a part for a task that
// ended, other than one it lacks before its done part: ignored.
var ErrMinionTaskEnded = errors.New("the task ended")

// ErrTooManyTaskComments is AddComment's answer when a task already holds
// models.MaxMinionTaskComments comments.
var ErrTooManyTaskComments = errors.New("the task has reached the maximum number of comments")

// MinionTaskCursor is where a page of a session's tasks starts: before
// this one, newest first.
type MinionTaskCursor struct {
	QueuedAt time.Time
	TaskID   uuid.UUID
}

// MinionTaskFilter narrows a session's tasks (ListBySession): Search
// matches their line as the console shows it (search_text, in the query
// language of every list's search: searchPattern), Important keeps the
// ones marked important. The zero value keeps them all.
type MinionTaskFilter struct {
	Search    string
	Important bool
	// Composite keeps a composite command's task and its subtasks alone.
	Composite *uuid.UUID
}

// IMinionTaskRepository keeps the tasks operators give sessions
// (models.MinionTask) and their output parts.
type IMinionTaskRepository interface {
	Insert(ctx context.Context, t *models.MinionTask) error
	// CountByCredentialID counts the tasks that carried a credential.
	CountByCredentialID(ctx context.Context, credentialID uuid.UUID) (int64, error)
	CountByCredentialIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error)
	FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error)
	// Document is a task's document as stored, in its key order: for
	// debugging. IsNotFound for an unknown task.
	Document(ctx context.Context, taskID uuid.UUID) (bson.D, error)
	// ForDelivery returns what a minion's get_tasks gets, at most limit:
	// tasks sent before and not yet acked first, then queued ones, oldest
	// first; none an operator asked to cancel.
	ForDelivery(ctx context.Context, sessionID uuid.UUID, limit int) ([]models.MinionTask, error)
	// CommandCtlsForDelivery returns the session's command_ctl tasks ready to
	// go to the minion (sent and unacked first, then queued), independent of
	// get_tasks / max_tasks.
	CommandCtlsForDelivery(ctx context.Context, sessionID uuid.UUID, limit int) ([]models.MinionTask, error)
	// OpenCommandCtls returns the session's unfinished command_ctl tasks.
	OpenCommandCtls(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error)
	// OpenOfCommands returns the session's unfinished tasks whose command is
	// in commands.
	OpenOfCommands(ctx context.Context, sessionID uuid.UUID, commands []string) ([]models.MinionTask, error)
	// ScheduledDue returns the SCHEDULED tasks whose time came by now, the
	// earliest first, at most limit.
	ScheduledDue(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error)
	// StartScheduled takes a SCHEDULED task on in state (its StartState),
	// its time dropped when drop (Run now). IsNotFound when it is not
	// SCHEDULED any more: stopped, or gone on already.
	StartScheduled(ctx context.Context, taskID uuid.UUID, state string, drop bool) (*models.MinionTask, error)
	// FailScheduled ends a QUEUED task failed with why when starting a
	// scheduled task (such as opening a scheduled tunnel) fails.
	FailScheduled(ctx context.Context, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error)
	// Approve takes an AWAITING_APPROVAL task on in state (its StartState,
	// its time dropped when drop, or SCHEDULED), saying who decided.
	// IsNotFound when it is not awaiting approval any more.
	Approve(ctx context.Context, taskID uuid.UUID, state string, drop bool, by uuid.UUID, at time.Time) (*models.MinionTask, error)
	// Reject cancels an AWAITING_APPROVAL task with why, saying who decided
	// (nil: nobody, its wait over), and optionally appends a decision comment.
	// IsNotFound when it is not awaiting approval any more.
	Reject(ctx context.Context, taskID uuid.UUID, by *uuid.UUID, at time.Time, why string, comment *models.MinionTaskComment) (*models.MinionTask, error)
	// ApprovalsExpired returns the AWAITING_APPROVAL tasks whose wait was
	// over by now, at most limit.
	ApprovalsExpired(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error)
	// CountAwaitingApproval counts the sessions' tasks awaiting approval, by
	// session (none: absent).
	CountAwaitingApproval(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID]int, error)
	// OpenWithAction returns the session's tasks of an action (a command's
	// action when queued) that have not ended.
	OpenWithAction(ctx context.Context, sessionID uuid.UUID, action string) ([]models.MinionTask, error)
	// OpenOfCommand returns the session's tasks of a command that have not
	// ended (core's own: a max_tasks waiting for the minion).
	OpenOfCommand(ctx context.Context, sessionID uuid.UUID, command string) ([]models.MinionTask, error)
	// NextDelegateEpoch counts one more load of a delegate task and returns
	// the count, from 1 (minion_task_repository_delegates.go).
	NextDelegateEpoch(ctx context.Context, taskID uuid.UUID) (uint64, error)
	// RunningDelegateTasks are the delegate tasks their minions have, not
	// ended nor asked to stop, of every session, at most limit.
	RunningDelegateTasks(ctx context.Context, limit int) ([]models.MinionTask, error)
	// CountRunning counts a session's tasks its minion has and has not
	// ended: acknowledged, or with a result, and not finished. Tasks sent
	// and not acknowledged are not counted: ForDelivery sends them again,
	// within its limit; nor are core's own commands, which core runs.
	CountRunning(ctx context.Context, sessionID uuid.UUID) (int, error)
	// CountSlots counts those of them that hold a place in the minion's
	// max_tasks: all but tunnels' and delegates' (protocol.HoldsNoSlot),
	// which hold none as long as they run. CountTunnels counts tunnels'.
	CountSlots(ctx context.Context, sessionID uuid.UUID) (int, error)
	CountTunnels(ctx context.Context, sessionID uuid.UUID) (int, error)
	// RunningIDs are the ids of the tasks CountRunning counts, oldest
	// first, limit at most.
	RunningIDs(ctx context.Context, sessionID uuid.UUID, limit int) ([]uuid.UUID, error)
	// MarkSent records that these tasks went out at at.
	MarkSent(ctx context.Context, taskIDs []uuid.UUID, at time.Time) error
	// Ack records that the minion got these tasks of the session.
	// Ack marks tasks acked at at; those without an identity of their own
	// take as (the session's acting one) when it is not nil.
	Ack(ctx context.Context, sessionID uuid.UUID, taskIDs []uuid.UUID, at time.Time, as *models.MinionIdentity) error
	// SetAs keeps who a task of the session ran as (its minion said so);
	// false when the session has no such task.
	SetAs(ctx context.Context, sessionID, taskID uuid.UUID, as models.MinionIdentity) (bool, error)
	// AddResult keeps a result part of a task of the session and brings the
	// task up to it. It returns the task after, and whether the part was
	// new: a part sent again changes nothing. IsNotFound for a task the
	// session does not have; ErrMinionTaskEnded for a part after the task
	// ended (a part it lacks before its done part is still kept, and
	// changes nothing but the output and data).
	AddResult(ctx context.Context, sessionID, taskID uuid.UUID, r MinionTaskResult) (*models.MinionTask, bool, error)
	// RequestCancel asks to stop a task: one never sent is cancelled at
	// once, one sent gets cancels until its last part comes. Nothing for a
	// finished one. It returns the task after.
	RequestCancel(ctx context.Context, taskID uuid.UUID, at time.Time) (*models.MinionTask, error)
	// RequestCancelWhy is RequestCancel for core's own stop, keeping why
	// (CancelReason) with the request.
	RequestCancelWhy(ctx context.Context, taskID uuid.UUID, at time.Time, why string) (*models.MinionTask, error)
	// SetTunnel keeps what a tunnel task's tunnel came to (Tunnel), as it
	// closes; TunnelOf reads it back: nil before. Neither counts as a
	// change of the task's (no Rev).
	SetTunnel(ctx context.Context, taskID uuid.UUID, totals models.MinionTaskTunnel) error
	// SetArg sets one of the task's args, changed while it runs (a VPN
	// tunnel's routes).
	SetArg(ctx context.Context, taskID uuid.UUID, key string, value any) error
	TunnelOf(ctx context.Context, taskID uuid.UUID) (*models.MinionTaskTunnel, error)
	// CancelsToSend returns the session's tasks an operator asked to stop
	// that are not over; one never acked that has had MinionCancelGiveUp
	// cancels sent (CancelsSent) is counted cancelled instead.
	CancelsToSend(ctx context.Context, sessionID uuid.UUID, at time.Time) (send, gaveUp []models.MinionTask, err error)
	// CancelsSent counts a cancel of each of the tasks as sent: one that
	// got across, once a round trip (minionsync), toward the give-up.
	CancelsSent(ctx context.Context, taskIDs []uuid.UUID) error
	// CountCancelling counts the session's tasks an operator asked to stop
	// that are not over: CancelsToSend's, read only.
	CountCancelling(ctx context.Context, sessionID uuid.UUID) (int, error)
	// EndUnknown ends a task of the session its minion says it does not
	// have (unknown_task): cancelled when an operator asked to stop it,
	// failed otherwise, with why. IsNotFound for one that is not sent and
	// unfinished (ended already, or never sent).
	EndUnknown(ctx context.Context, sessionID, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error)
	// FailUndelivered ends failed, with why, a task of the session its
	// minion never acknowledged (queued, or sent without an ack): one core
	// cannot deliver (its task item does not fit the connection's
	// messages). IsNotFound for one acknowledged or ended.
	FailUndelivered(ctx context.Context, sessionID, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error)
	// ListBySession returns a page of the session's tasks f keeps, newest
	// first.
	ListBySession(ctx context.Context, sessionID uuid.UUID, f MinionTaskFilter, before *MinionTaskCursor, limit int64) ([]models.MinionTask, error)
	// DaysBySession returns the calendar days (YYYY-MM-DD in timezone) on
	// which the session has tasks f keeps, oldest first.
	DaysBySession(ctx context.Context, sessionID uuid.UUID, f MinionTaskFilter, timezone string) ([]string, error)
	// CountImportant counts the session's tasks marked important.
	CountImportant(ctx context.Context, sessionID uuid.UUID) (int64, error)
	// SetImportant marks the task important, by by at at, or no longer
	// (important false), and returns it: false when it already was as
	// asked, the task as it is (one marked keeps who marked it first).
	// IsNotFound for no such task.
	SetImportant(ctx context.Context, taskID uuid.UUID, important bool, by uuid.UUID, at time.Time) (*models.MinionTask, bool, error)
	// AddComment appends a comment to the task (up to MaxMinionTaskComments)
	// and bumps its rev. IsNotFound for no such task; ErrTooManyTaskComments
	// when the task's comment cap is reached.
	AddComment(ctx context.Context, taskID uuid.UUID, comment models.MinionTaskComment) (*models.MinionTask, error)
	// BackfillSearchText gives the tasks stored without a search text one.
	BackfillSearchText(ctx context.Context) (int64, error)
	// DropLineNames takes the connection names off the tasks stored with
	// them, their search text made again without.
	DropLineNames(ctx context.Context) (int64, error)
	// Parts returns a task's output parts in seq order.
	Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	// OutParts are the parts with output, in seq order, their output only.
	OutParts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
	// StopsDue returns open, non-cancelling tasks whose StopAt <= now and
	// whose scheduled stop has not fired yet.
	StopsDue(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error)
	// ClaimScheduledStop atomically marks StopFired on an open,
	// non-cancelling task whose StopAt <= now.
	ClaimScheduledStop(ctx context.Context, taskID uuid.UUID, now time.Time) (*models.MinionTask, error)
	// SetStopSchedule sets or clears StopAt and RunForMs on an open,
	// non-cancelling task.
	SetStopSchedule(ctx context.Context, taskID uuid.UUID, stopAt *time.Time, runForMs int64) (*models.MinionTask, error)
	// StampCancelReason sets cancel_reason on a task when empty.
	StampCancelReason(ctx context.Context, taskID uuid.UUID, reason string) (*models.MinionTask, error)
	// FindByUploadXfer is the session's task whose file goes in transfer
	// xfer.
	FindByUploadXfer(ctx context.Context, sessionID uuid.UUID, xfer []byte) (*models.MinionTask, error)
	// UploadAcked records how far the minion has its task's file.
	UploadAcked(ctx context.Context, taskID uuid.UUID, next int64, at time.Time) (*models.MinionTask, error)
	// UploadCtx records the ctx of the minion's latest ask for a stream's
	// chunk or a capped upload's: the acks core sends it unasked carry it.
	UploadCtx(ctx context.Context, taskID uuid.UUID, c []byte) error
	// UploadPace records when the bucket of a capped upload is full again
	// (models.Pace); nil, that it has none to keep (its last chunk went).
	UploadPace(ctx context.Context, taskID uuid.UUID, fullAt *time.Time) error
	// PacedUploads are a session's uploads (including streams) with a
	// max_rate whose tasks have not ended: the ones a call may tell to
	// ask again.
	PacedUploads(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error)
	// UploadFileUse says whether a task file is named by a task that has not
	// ended (open), and by any task at all (named): as its upload, or as one
	// a factory command's args name (Factory.Files).
	UploadFileUse(ctx context.Context, fileID uuid.UUID) (open, named bool, err error)
	// SetDataProblem records why the task's data does not fit, unless one is
	// recorded.
	SetDataProblem(ctx context.Context, taskID uuid.UUID, problem string) (*models.MinionTask, error)
	// AddFeedback counts new feedback about one of the session's tasks, by
	// level, and those its session ignores apart (whatever their level);
	// negative counts take some back (an ignore rule added or removed):
	// the task after; IsNotFound when it is not the session's.
	AddFeedback(ctx context.Context, sessionID, taskID uuid.UUID, errors, warnings, infos, ignored int) (*models.MinionTask, error)
	// AddRecording counts a desktop task's recordings (pkg/recordings): kept
	// by kept (1 for a new one, -1 for one deleted), made by made, its rev
	// bumped (a recording's own change: 0 and 0). It returns the task
	// after.
	AddRecording(ctx context.Context, taskID uuid.UUID, kept, made int) (*models.MinionTask, error)

	// Streams (minionstreams). StreamAnnounce records a stream_file
	// task's announcement, once: IsNotFound for a task that is not the
	// session's, not a file_stream one, or over; the task as it is when
	// announced already.
	StreamAnnounce(ctx context.Context, sessionID, taskID uuid.UUID, s models.MinionTaskStream) (*models.MinionTask, error)
	// FindByStreamXfer is the session's task streaming in transfer xfer.
	FindByStreamXfer(ctx context.Context, sessionID uuid.UUID, xfer []byte) (*models.MinionTask, error)
	// StreamAttach gives the stream to a downloader from offset from: a new
	// generation. It returns the task after.
	StreamAttach(ctx context.Context, taskID uuid.UUID, reader string, from int64, at time.Time) (*models.MinionTask, error)
	// StreamDelivered records how far generation gen's downloader has the
	// file; false when another took the stream.
	StreamDelivered(ctx context.Context, taskID uuid.UUID, gen, delivered int64, at time.Time) (bool, error)
	// StreamDetach lets go of generation gen's downloader.
	StreamDetach(ctx context.Context, taskID uuid.UUID, gen int64, at time.Time) error
	// StreamTook moves want past a chunk kept for generation gen, when want
	// is its offset; false when it was not (a chunk from elsewhere, or
	// another downloader's). sha256, when given, is the whole's; chunkCtx,
	// when not empty, updates the stream's latest ctx.
	StreamTook(ctx context.Context, taskID uuid.UUID, gen, off, n int64, sha256, chunkCtx []byte) (bool, error)
	// StreamPace records when a capped stream's bucket is full again and
	// when core owes its bind-call page the next ack (nil to clear).
	StreamPace(ctx context.Context, taskID uuid.UUID, fullAt, dueAt *time.Time) error
	// StreamAckWent clears a stream's owed ack after it was sent.
	StreamAckWent(ctx context.Context, taskID uuid.UUID) error
	// ActiveStreams are a session's streams whose tasks have not ended.
	ActiveStreams(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error)
	// Resumable are a session's tasks under way whose newest part said a
	// ctx, but those an operator asked to stop: what core resumes.
	Resumable(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error)
	// IdleStreams are streams whose tasks have not ended with no
	// downloader (or uploader) since before, or one that stopped saying it
	// is there.
	IdleStreams(ctx context.Context, before time.Time) ([]models.MinionTask, error)

	// Streams core sends a minion (minionstreams, upstream.go).
	// UploadAttach gives the stream to an uploader: a new generation.
	UploadAttach(ctx context.Context, taskID uuid.UUID, uploader string, at time.Time) (*models.MinionTask, error)
	// UploadSize records the size the uploader says, once.
	UploadSize(ctx context.Context, taskID uuid.UUID, size int64) (*models.MinionTask, error)
	// UploadReceived moves received past n bytes taken from generation
	// gen's uploader at off, with the hash's state after them (and the
	// whole's SHA-256 when they are the last); false when off is not where
	// the stream is, or another uploader took it.
	UploadReceived(ctx context.Context, taskID uuid.UUID, gen, off, n int64, hashState, sha256 []byte, at time.Time) (bool, error)
	// UploadDetach lets go of generation gen's uploader.
	UploadDetach(ctx context.Context, taskID uuid.UUID, gen int64, at time.Time) error

	// DeleteResult permanently purges an ended task's result parts and inline
	// result data while recording who deleted it, when and why. Returns
	// IsNotFound when the task does not exist, has not ended, or already had
	// its result deleted.
	DeleteResult(ctx context.Context, taskID, by uuid.UUID, reason string, at time.Time) (*models.MinionTask, error)

	IMinionCompositeRepository
	IMinionFactoryRepository
	IMinionTaskProcessingRepository
}

type minionTaskRepository struct {
	tasks database.Collection
	parts database.Collection
}

func NewMinionTaskRepository(db database.Database) IMinionTaskRepository {
	db.EnsureIndexes(context.Background(), minionTaskCollection, []opts.IndexModel{
		{Key: []string{"task_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// A session's page, newest first; and what waits for its minion.
		{Key: []string{"session_id", "-queued_at", "-task_id"}},
		// A session's page of the tasks marked important.
		{Key: []string{"session_id", "-queued_at", "-task_id"}, IndexOptions: new(options.IndexOptions).
			SetName("session_id_1_queued_at_-1_task_id_-1_important").
			SetPartialFilterExpression(bson.M{"important_at": bson.M{"$exists": true}})},
		{Key: []string{"session_id", "state", "queued_at"}},
		{Key: []string{"operation_id"}},
		// A transfer's task, and the tasks of a task file.
		{Key: []string{"session_id", "upload.xfer"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"upload.file_id"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"credential_ids"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"session_id", "stream.xfer"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		// A composite task's subtasks, in the order they were queued; the
		// composite tasks core looks at next.
		{Key: []string{"parent_id", "queued_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"composite.wake_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		// The factory commands' tasks whose offer is due, those under way on
		// an instance, and those that name a task file.
		{Key: []string{"factory.offer_at"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"factory.instance"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"factory.files"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		// The delegate tasks core loads to watch their stop_idle
		// (RunningDelegateTasks, every minute): tasks of an action alone.
		{Key: []string{"action", "state"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		// The scheduled tasks whose time came (ScheduledDue): the tasks ever
		// queued with a time alone.
		{Key: []string{"state", "scheduled_at"}, IndexOptions: new(options.IndexOptions).
			SetPartialFilterExpression(bson.M{"scheduled_at": bson.M{"$exists": true}})},
		{Key: []string{"stop_at"}, IndexOptions: new(options.IndexOptions).
			SetName("stop_at_1_scheduled").
			SetPartialFilterExpression(bson.M{"stop_at": bson.M{"$exists": true}})},
		// The tasks whose wait for approval is over (ApprovalsExpired): the
		// tasks ever held for approval alone.
		{Key: []string{"state", "approval_until"}, IndexOptions: new(options.IndexOptions).
			SetPartialFilterExpression(bson.M{"approval_until": bson.M{"$exists": true}})},
	})
	db.EnsureIndexes(context.Background(), minionTaskPartCollection, []opts.IndexModel{
		{Key: []string{"task_id", "seq"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// The parts with output, for reading it (OutParts).
		{Key: []string{"task_id", "seq"}, IndexOptions: new(options.IndexOptions).SetName("task_id_1_seq_1_out").
			SetPartialFilterExpression(bson.M{"out": bson.M{"$exists": true}})},
	})
	return &minionTaskRepository{tasks: db.Collection(minionTaskCollection), parts: db.Collection(minionTaskPartCollection)}
}

// bumpRev is in every write of a task (models.MinionTask.Rev).
var bumpRev = bson.M{"rev": 1}

func (r *minionTaskRepository) Insert(ctx context.Context, t *models.MinionTask) error {
	t.Rev = 1
	t.SearchText = models.MinionTaskSearchText(t)
	_, err := r.tasks.InsertOne(ctx, t)
	return err
}

func (r *minionTaskRepository) CountByCredentialID(ctx context.Context, credentialID uuid.UUID) (int64, error) {
	return r.tasks.Count(ctx, bson.M{"credential_ids": credentialID})
}

// CountByCredentialIDs: CountByCredentialID for many, in one aggregation.
func (r *minionTaskRepository) CountByCredentialIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	return countByCredentialIDs(ctx, r.tasks, ids)
}

func (r *minionTaskRepository) FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error) {
	var t models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).One(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *minionTaskRepository) SetTunnel(ctx context.Context, taskID uuid.UUID, totals models.MinionTaskTunnel) error {
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID}, bson.M{"$set": bson.M{"tunnel": totals}})
	if IsNotFound(err) {
		// A task never stored (its queueing failed): nothing to keep.
		return nil
	}
	return err
}

func (r *minionTaskRepository) SetArg(ctx context.Context, taskID uuid.UUID, key string, value any) error {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"args." + key: value}}, ReturnNew: true}, &after)
	if err != nil {
		return err
	}
	// Its line shows the value: the search reads the line again.
	return r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID}, bson.M{"$set": bson.M{"search_text": models.MinionTaskSearchText(&after)}})
}

func (r *minionTaskRepository) TunnelOf(ctx context.Context, taskID uuid.UUID) (*models.MinionTaskTunnel, error) {
	var t struct {
		Tunnel *models.MinionTaskTunnel `bson:"tunnel"`
	}
	if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).Select(bson.M{"tunnel": 1}).One(&t); err != nil {
		return nil, err
	}
	return t.Tunnel, nil
}

func (r *minionTaskRepository) Document(ctx context.Context, taskID uuid.UUID) (bson.D, error) {
	var d bson.D
	if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).One(&d); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *minionTaskRepository) OpenWithAction(ctx context.Context, sessionID uuid.UUID, action string) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "action": action,
		"state": bson.M{"$in": openStatesA()}}).All(&out)
	return out, err
}

func (r *minionTaskRepository) OpenOfCommand(ctx context.Context, sessionID uuid.UUID, command string) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "command": command,
		"state": bson.M{"$in": openStatesA()}}).Sort("queued_at").All(&out)
	return out, err
}

func (r *minionTaskRepository) OpenOfCommands(ctx context.Context, sessionID uuid.UUID, commands []string) ([]models.MinionTask, error) {
	if len(commands) == 0 {
		return nil, nil
	}
	in := make(bson.A, len(commands))
	for i, c := range commands {
		in[i] = c
	}
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "command": bson.M{"$in": in},
		"state": bson.M{"$in": openStatesA()}}).Sort("queued_at").All(&out)
	return out, err
}

func (r *minionTaskRepository) OpenCommandCtls(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "command_ctl": bson.M{"$exists": true},
		"state": bson.M{"$in": openStatesA()}}).Sort("queued_at").All(&out)
	return out, err
}

func (r *minionTaskRepository) ForDelivery(ctx context.Context, sessionID uuid.UUID, limit int) ([]models.MinionTask, error) {
	var resend, queued []models.MinionTask
	notCancelled := bson.M{"$exists": false}
	noCtl := bson.M{"$exists": false}
	if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": models.MinionTaskSent,
		"acked_at": bson.M{"$exists": false}, "cancel_requested_at": notCancelled, "command_ctl": noCtl}).
		Sort("queued_at").Limit(int64(limit)).All(&resend); err != nil {
		return nil, err
	}
	if left := limit - len(resend); left > 0 {
		if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": models.MinionTaskQueued,
			"cancel_requested_at": notCancelled, "command_ctl": noCtl}).
			Sort("queued_at").Limit(int64(left)).All(&queued); err != nil {
			return nil, err
		}
	}
	return append(resend, queued...), nil
}

func (r *minionTaskRepository) CommandCtlsForDelivery(ctx context.Context, sessionID uuid.UUID, limit int) ([]models.MinionTask, error) {
	var resend, queued []models.MinionTask
	notCancelled := bson.M{"$exists": false}
	hasCtl := bson.M{"$exists": true}
	if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": models.MinionTaskSent,
		"acked_at": bson.M{"$exists": false}, "cancel_requested_at": notCancelled, "command_ctl": hasCtl}).
		Sort("queued_at").Limit(int64(limit)).All(&resend); err != nil {
		return nil, err
	}
	if left := limit - len(resend); left > 0 {
		if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": models.MinionTaskQueued,
			"cancel_requested_at": notCancelled, "command_ctl": hasCtl}).
			Sort("queued_at").Limit(int64(left)).All(&queued); err != nil {
			return nil, err
		}
	}
	return append(resend, queued...), nil
}

func (r *minionTaskRepository) ScheduledDue(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"state": models.MinionTaskScheduled, "scheduled_at": bson.M{"$lte": now}}).
		Sort("scheduled_at").Limit(int64(limit)).All(&out)
	return out, err
}

func (r *minionTaskRepository) StartScheduled(ctx context.Context, taskID uuid.UUID, state string, drop bool) (*models.MinionTask, error) {
	update := bson.M{"$set": bson.M{"state": state}, "$inc": bumpRev}
	if drop {
		update["$unset"] = bson.M{"scheduled_at": ""}
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskScheduled}).
		Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err != nil {
		return nil, err
	}
	r.activateRunForOnComposing(ctx, &after, time.Now().UTC())
	return &after, nil
}

func (r *minionTaskRepository) FailScheduled(ctx context.Context, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskQueued}).
		Apply(qmgo.Change{
			Update:    bson.M{"$set": bson.M{"state": models.MinionTaskFailed, "err": why, "done_at": at}, "$inc": bumpRev},
			ReturnNew: true,
		}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) Approve(ctx context.Context, taskID uuid.UUID, state string, drop bool, by uuid.UUID, at time.Time) (*models.MinionTask, error) {
	update := bson.M{"$set": bson.M{"state": state, "decided_by": by, "decided_at": at}, "$inc": bumpRev}
	if drop {
		update["$unset"] = bson.M{"scheduled_at": ""}
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskAwaitingApproval}).
		Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err != nil {
		return nil, err
	}
	r.activateRunForOnComposing(ctx, &after, at)
	return &after, nil
}

func (r *minionTaskRepository) Reject(ctx context.Context, taskID uuid.UUID, by *uuid.UUID, at time.Time, why string, comment *models.MinionTaskComment) (*models.MinionTask, error) {
	set := bson.M{"state": models.MinionTaskCancelled, "done_at": at, "cancel_requested_at": at, "cancel_reason": why, "decided_at": at}
	if by != nil {
		set["decided_by"] = *by
	}
	update := bson.M{"$set": set, "$inc": bumpRev}
	if comment != nil {
		update["$push"] = bson.M{"comments": *comment}
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskAwaitingApproval}).
		Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) ApprovalsExpired(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"state": models.MinionTaskAwaitingApproval, "approval_until": bson.M{"$lte": now}}).
		Sort("approval_until").Limit(int64(limit)).All(&out)
	return out, err
}

func (r *minionTaskRepository) CountAwaitingApproval(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if len(sessionIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		SessionID uuid.UUID `bson:"_id"`
		N         int       `bson:"n"`
	}
	err := r.tasks.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"session_id": bson.M{"$in": uuidsIn(sessionIDs)}, "state": models.MinionTaskAwaitingApproval}}},
		{{Key: "$group", Value: bson.M{"_id": "$session_id", "n": bson.M{"$sum": 1}}}},
	}).All(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.SessionID] = row.N
	}
	return out, nil
}

func uuidsIn(ids []uuid.UUID) bson.A {
	in := make(bson.A, len(ids))
	for i, id := range ids {
		in[i] = id
	}
	return in
}

// runningFilter is the session's tasks its minion has and has not ended:
// acknowledged, or with a result (RUNNING), and not finished. Core's own
// commands (a connect waiting for its dial, a max_tasks for the minion's
// word) run in core: they take none of the minion's room.
func runningFilter(sessionID uuid.UUID) bson.M {
	core := bson.A{}
	for _, c := range models.CoreCommands() {
		core = append(core, c)
	}
	return bson.M{"session_id": sessionID, "command": bson.M{"$nin": core}, "state": models.MinionTaskRunning}
}

func (r *minionTaskRepository) CountRunning(ctx context.Context, sessionID uuid.UUID) (int, error) {
	n, err := r.tasks.Find(ctx, runningFilter(sessionID)).Count()
	return int(n), err
}

func (r *minionTaskRepository) CountSlots(ctx context.Context, sessionID uuid.UUID) (int, error) {
	q := runningFilter(sessionID)
	q["action"] = bson.M{"$nin": append(protocol.TunnelActions(), protocol.DelegateActions()...)}
	n, err := r.tasks.Find(ctx, q).Count()
	return int(n), err
}

func (r *minionTaskRepository) CountTunnels(ctx context.Context, sessionID uuid.UUID) (int, error) {
	q := runningFilter(sessionID)
	q["action"] = bson.M{"$in": protocol.TunnelActions()}
	n, err := r.tasks.Find(ctx, q).Count()
	return int(n), err
}

func (r *minionTaskRepository) RunningIDs(ctx context.Context, sessionID uuid.UUID, limit int) ([]uuid.UUID, error) {
	var rows []struct {
		TaskID uuid.UUID `bson:"task_id"`
	}
	if err := r.tasks.Find(ctx, runningFilter(sessionID)).Select(bson.M{"task_id": 1}).Sort("queued_at").
		Limit(int64(limit)).All(&rows); err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.TaskID
	}
	return ids, nil
}

func (r *minionTaskRepository) MarkSent(ctx context.Context, taskIDs []uuid.UUID, at time.Time) error {
	if len(taskIDs) == 0 {
		return nil
	}
	in := uuidsIn(taskIDs)
	if _, err := r.tasks.UpdateAll(ctx, bson.M{"task_id": bson.M{"$in": in}, "state": models.MinionTaskQueued},
		bson.M{"$set": bson.M{"state": models.MinionTaskSent, "sent_at": at}, "$inc": bumpRev}); err != nil {
		return err
	}
	_, err := r.tasks.UpdateAll(ctx, bson.M{"task_id": bson.M{"$in": in}}, bson.M{"$inc": bson.M{"send_count": 1, "rev": 1}})
	return err
}

func (r *minionTaskRepository) Ack(ctx context.Context, sessionID uuid.UUID, taskIDs []uuid.UUID, at time.Time, as *models.MinionIdentity) error {
	if len(taskIDs) == 0 {
		return nil
	}
	filter := bson.M{"session_id": sessionID, "task_id": bson.M{"$in": uuidsIn(taskIDs)}, "acked_at": bson.M{"$exists": false}}
	// The minion has them: running, sent or not output yet (a tunnel, a
	// delegate, prints nothing while it runs). Before acked_at is set, which
	// the filter reads.
	running := bson.M{"$and": bson.A{filter, bson.M{"state": models.MinionTaskSent}}}
	if _, err := r.tasks.UpdateAll(ctx, running, bson.M{"$set": bson.M{"state": models.MinionTaskRunning}}); err != nil {
		return err
	}
	if as != nil {
		// The tasks acked now without an identity of their own run as the
		// session does.
		stamped := bson.M{"$and": bson.A{filter, bson.M{"as": bson.M{"$exists": false}}}}
		if _, err := r.tasks.UpdateAll(ctx, stamped, bson.M{"$set": bson.M{"acked_at": at, "as": as}, "$inc": bumpRev}); err != nil {
			return err
		}
	}
	_, err := r.tasks.UpdateAll(ctx, filter, bson.M{"$set": bson.M{"acked_at": at}, "$inc": bumpRev})
	if err != nil {
		return err
	}
	_, err = r.tasks.UpdateAll(ctx,
		bson.M{"session_id": sessionID, "task_id": bson.M{"$in": uuidsIn(taskIDs)}, "run_for_ms": bson.M{"$gt": 0}, "stop_at": bson.M{"$exists": false}},
		bson.A{bson.M{"$set": bson.M{
			"stop_at": bson.M{"$add": bson.A{at, "$run_for_ms"}},
			"rev":     bson.M{"$add": bson.A{"$rev", 1}},
		}}},
	)
	return err
}

func (r *minionTaskRepository) SetAs(ctx context.Context, sessionID, taskID uuid.UUID, as models.MinionIdentity) (bool, error) {
	res, err := r.tasks.UpdateAll(ctx, bson.M{"session_id": sessionID, "task_id": taskID},
		bson.M{"$set": bson.M{"as": as}, "$inc": bumpRev})
	if err != nil {
		return false, err
	}
	return res.MatchedCount > 0, nil
}

func (r *minionTaskRepository) AddResult(ctx context.Context, sessionID, taskID uuid.UUID, res MinionTaskResult) (*models.MinionTask, bool, error) {
	var t models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "session_id": sessionID}).One(&t); err != nil {
		return nil, false, err
	}
	if t.ResultDeletedAt != nil {
		return &t, false, ErrMinionTaskEnded
	}
	// After its end a task takes only the parts it lacks before its done
	// part, late; the done part is the last. A composite task's parts are
	// its own op's: they end with it, and the task waits on in core.
	late := t.Finished() || t.OwnOpEnded()
	if t.Composite != nil && !late && !t.OwnOpOut() {
		// Its own op never went out: its minion has none of it.
		return &t, false, ErrMinionTaskEnded
	}
	// Core ended it on its own word (EndedByCore): the minion's parts still
	// come, and its done part says how it ended.
	provisional := late && t.EndedByCore && t.DoneSeq == nil && t.Composite == nil
	if provisional && res.Done {
		late = false
	}
	if late && !provisional && (t.DoneSeq == nil || res.Seq >= *t.DoneSeq) {
		return &t, false, ErrMinionTaskEnded
	}

	// Output and data share one budget: past it, output is cut and data
	// (whole or none: a CBOR map is not cut) dropped.
	// Each part kept costs PartCost besides its bytes: a minion's empty
	// parts do not pile up without end.
	room := max(int64(models.MaxMinionTaskOutput)-t.OutSize-t.DataSize-int64(t.Parts)*models.PartCost, 0)
	out, data := res.Out, res.Data
	var namedErr error
	if len(data) > 0 && res.Named != nil {
		if named, err := res.Named(t.Result, data); err != nil {
			namedErr = err
		} else {
			data = named
		}
	}
	if len(data) == 0 && res.Compose != nil {
		data = res.Compose(t.Result)
	}
	whole := data
	if len(data) > 0 && namedErr == nil && res.Keep != nil {
		data = res.Keep(t.Result, data)
	}
	// A result whose parts each say it whole keeps only the newest, on the
	// task: it takes the budget once, its size, not each part's.
	latest := len(data) > 0 && res.Latest != nil && res.Latest(t.Result)
	if latest {
		room += t.DataSize
	}
	outCut, dataCut := false, false
	if int64(len(out)) > room {
		out, outCut = out[:room], true
	}
	room -= int64(len(out))
	if int64(len(data)) > room {
		data, dataCut = nil, true
	}
	problem := ""
	if len(data) > 0 && t.DataProblem == "" && !t.HoldsRawParts() {
		switch {
		case namedErr != nil:
			problem = fmt.Sprintf("part %d: %v", res.Seq, namedErr)
		case res.Check != nil:
			first := func() []byte {
				var p models.MinionTaskPart
				if err := r.parts.Find(ctx, bson.M{"task_id": taskID, "seq": uint64(0)}).One(&p); err != nil {
					return nil
				}
				return p.DataCBOR
			}
			if err := res.Check(t.Result, res.Seq, data, first); err != nil {
				problem = fmt.Sprintf("part %d: %v", res.Seq, err)
			}
		}
	}

	// Past the budget, a part that keeps nothing (no done, no ctx to go on
	// from) is not kept as a document: its counts and marks alone go on
	// the task.
	keep := !(room == 0 && len(out) == 0 && len(data) == 0 && !res.Done && res.Ctx == nil)
	if keep {
		part := models.MinionTaskPart{TaskID: taskID, Seq: res.Seq, Out: out, DataCBOR: data, At: res.At, Pending: true}
		if latest {
			part.DataCBOR = nil
		}
		if _, err := r.parts.InsertOne(ctx, &part); err != nil {
			if !mongo.IsDuplicateKeyError(err) {
				return nil, false, err
			}
			// Kept already: taken, unless its task update failed then
			// (pending), which goes now; the task's applied seqs keep it
			// from going twice.
			var had models.MinionTaskPart
			found := r.parts.Find(ctx, bson.M{"task_id": taskID, "seq": res.Seq}).One(&had) == nil
			if !found || !had.Pending {
				return &t, false, nil
			}
		}
	}

	set := bson.M{}
	if outCut {
		set["out_truncated"] = true
	}
	if dataCut {
		set["data_truncated"] = true
	}
	if problem != "" {
		set["data_problem"] = problem
	}
	if !late {
		if t.AckedAt == nil {
			set["acked_at"] = res.At
			if t.As == nil && res.As != nil {
				set["as"] = res.As
			}
		}
		if t.StartedAt == nil {
			set["started_at"] = res.At
		}
		if t.RunForMs > 0 && t.StopAt == nil && !res.Done {
			set["stop_at"] = res.At.Add(time.Duration(t.RunForMs) * time.Millisecond)
		}
		set["state"] = models.MinionTaskRunning
	}
	if !res.Done && !late && res.Ctx != nil && (t.ResumeSeq == nil || res.Seq > *t.ResumeSeq) {
		set["resume_ctx"] = res.Ctx
		set["resume_seq"] = res.Seq
	}
	if res.Done && !late {
		set["done_at"] = res.At
		set["done_seq"] = res.Seq
		if res.OK != nil {
			set["ok"] = *res.OK
		}
		if res.Exit != nil {
			set["exit"] = *res.Exit
		}
		if res.Err != "" {
			set["err"] = res.Err
		}
		// What it ended as: stopped by an operator, or as it went.
		switch {
		case res.OK != nil && *res.OK:
			set["state"] = models.MinionTaskDone
		case t.CancelRequestedAt != nil:
			set["state"] = models.MinionTaskCancelled
		default:
			set["state"] = models.MinionTaskFailed
		}
	}
	inc := bson.M{"out_size": len(out), "data_size": len(data), "rev": 1}
	if keep {
		inc["parts"] = 1
	}
	if len(data) > 0 {
		inc["data_parts"] = 1
	}
	if latest {
		delete(inc, "data_size")
		// The newest by seq: a late part does not take an earlier one back,
		// and one whose data was cut leaves the last whole one.
		if !dataCut && (t.LatestDataSeq == nil || res.Seq > *t.LatestDataSeq) {
			set["latest_data"], set["latest_data_seq"], set["data_size"] = data, res.Seq, len(data)
		}
	}
	if provisional && res.Done {
		// The minion's own end replaces the one core gave it.
		set["ended_by_core"] = false
	}
	update := bson.M{"$inc": inc}
	if res.Done && !late && t.OwnOpOut() {
		// A composite task's own op ended, not the task: its factory hears
		// of it, and decides what follows (docs: contracts/task-outsourcing).
		state := protocol.EndDone
		if (res.OK == nil || !*res.OK) && t.CancelRequestedAt != nil {
			state = protocol.EndCancelled
		}
		seq := res.Seq
		end := models.MinionComposeOwnEnd{State: string(state), OK: res.OK != nil && *res.OK, Exit: res.Exit, Err: res.Err, At: res.At,
			Seq: &seq, Done: &res.At}
		ended := ownOpEnded(end, res.At, t.TaskID)
		for _, k := range []string{"done_at", "ok", "exit", "err"} {
			delete(set, k)
		}
		for k, v := range ended["$set"].(bson.M) {
			set[k] = v
		}
		update["$unset"], update["$push"] = ended["$unset"], ended["$push"]
	} else if res.Done && !late && t.NeedsPostprocess() && !(t.CancelRequestedAt != nil && (res.OK == nil || !*res.OK)) {
		// A postprocessed command's minion op ended cleanly (not cancelled):
		// hold the task in POSTPROCESSING so its factory can shape the result.
		ok := res.OK != nil && *res.OK
		for _, k := range []string{"done_at", "ok", "exit", "err"} {
			delete(set, k)
		}
		set["state"] = models.MinionTaskPostprocessing
		set["processing.minion_ok"] = ok
		if res.Err != "" {
			set["processing.minion_err"] = res.Err
		}
		if res.Exit != nil {
			set["processing.minion_exit"] = *res.Exit
		}
		set["processing.minion_at"] = res.At
		set["processing.wake_at"] = res.At
	}
	if len(set) > 0 {
		update["$set"] = set
	}
	// The part's seq among the newest applied: taken once (a part kept
	// whose task update failed comes again).
	push, _ := update["$push"].(bson.M)
	if push == nil {
		push = bson.M{}
	}
	push["applied"] = bson.M{"$each": bson.A{res.Seq}, "$slice": -models.AppliedParts}
	update["$push"] = push
	filter := bson.M{"task_id": taskID, "applied": bson.M{"$ne": res.Seq}}
	if !late {
		// Not ended by a part since it was read (two parts taken at once):
		// a part that is not done does not open it again.
		filter["done_seq"] = bson.M{"$exists": false}
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, filter).Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if IsNotFound(err) {
		if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).One(&after); err != nil {
			return nil, false, err
		}
		switch {
		case slices.Contains(after.Applied, res.Seq):
			// Applied already: its part's mark was what failed.
			r.partApplied(ctx, taskID, res.Seq, keep)
			return &after, false, nil
		case res.Done:
			// Another done part ended it meanwhile.
			return &after, false, ErrMinionTaskEnded
		}
		// Ended meanwhile: taken as a late part, its counts alone.
		for _, k := range []string{"state", "acked_at", "as", "started_at", "resume_ctx", "resume_seq"} {
			delete(set, k)
		}
		delete(filter, "done_seq")
		err = r.tasks.Find(ctx, filter).Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	}
	if err != nil {
		return nil, false, err
	}
	r.partApplied(ctx, taskID, res.Seq, keep)
	if res.Taken != nil && len(whole) > 0 && namedErr == nil {
		if err := res.Taken(&after, whole); err != nil {
			return nil, false, err
		}
		// What it took is on the task now.
		if err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).One(&after); err != nil {
			return nil, false, err
		}
	}
	return &after, true, nil
}

// partApplied marks a part kept (keep) as taken by its task: no longer
// pending.
func (r *minionTaskRepository) partApplied(ctx context.Context, taskID uuid.UUID, seq uint64, keep bool) {
	if !keep {
		return
	}
	_ = r.parts.UpdateOne(ctx, bson.M{"task_id": taskID, "seq": seq}, bson.M{"$unset": bson.M{"pending": ""}})
}

func (r *minionTaskRepository) RequestCancel(ctx context.Context, taskID uuid.UUID, at time.Time) (*models.MinionTask, error) {
	return r.RequestCancelWhy(ctx, taskID, at, "")
}

func (r *minionTaskRepository) RequestCancelWhy(ctx context.Context, taskID uuid.UUID, at time.Time, why string) (*models.MinionTask, error) {
	var after models.MinionTask
	asked := bson.M{"cancel_requested_at": at}
	if why != "" {
		asked["cancel_reason"] = why
	}
	// Never sent: cancelled now.
	cancelled := bson.M{"state": models.MinionTaskCancelled, "done_at": at}
	for k, v := range asked {
		cancelled[k] = v
	}
	// Scheduled, or queued for the minion (a composite task's own op aside),
	// nothing of it gone out: cancelled now, whatever its command.
	notOut := bson.M{"task_id": taskID, "$or": bson.A{
		bson.M{"state": models.MinionTaskScheduled},
		bson.M{"state": models.MinionTaskAwaitingApproval},
		bson.M{"state": models.MinionTaskQueued, "composite": bson.M{"$exists": false}},
	}}
	err := r.tasks.Find(ctx, notOut).Apply(qmgo.Change{
		Update:    bson.M{"$set": cancelled, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err == nil {
		return &after, nil
	}
	if !IsNotFound(err) {
		return nil, err
	}
	// A composite task's own op never sent: the op ends, not the task.
	if t, err := r.EndOwnOp(ctx, taskID, models.MinionComposeOwnEnd{State: string(protocol.EndCancelled), At: at}); err == nil {
		return t, nil
	} else if !IsNotFound(err) {
		return nil, err
	}
	// Sent and not over: the minion is told.
	err = r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": bson.M{"$in": bson.A{models.MinionTaskSent, models.MinionTaskRunning}},
		"cancel_requested_at": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update:    bson.M{"$set": asked, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err == nil {
		return &after, nil
	}
	if !IsNotFound(err) {
		return nil, err
	}
	// Over, or asked already: as it is.
	return r.FindByTaskID(ctx, taskID)
}

// cancellingFilter is the session's tasks an operator asked to stop that
// are not over.
func cancellingFilter(sessionID uuid.UUID) bson.M {
	return bson.M{"session_id": sessionID, "cancel_requested_at": bson.M{"$exists": true},
		"state": bson.M{"$in": bson.A{models.MinionTaskSent, models.MinionTaskRunning}}}
}

func (r *minionTaskRepository) CountCancelling(ctx context.Context, sessionID uuid.UUID) (int, error) {
	n, err := r.tasks.Find(ctx, cancellingFilter(sessionID)).Count()
	return int(n), err
}

func (r *minionTaskRepository) CancelsToSend(ctx context.Context, sessionID uuid.UUID, at time.Time) ([]models.MinionTask, []models.MinionTask, error) {
	var asked []models.MinionTask
	if err := r.tasks.Find(ctx, cancellingFilter(sessionID)).All(&asked); err != nil {
		return nil, nil, err
	}
	var send, gaveUp []models.MinionTask
	for _, t := range asked {
		if t.AckedAt == nil && t.CancelSends >= models.MinionCancelGiveUp {
			// Never acked, cancelled again and again: it most likely never
			// reached the minion.
			filter := bson.M{"task_id": t.TaskID, "state": models.MinionTaskSent, "acked_at": bson.M{"$exists": false}}
			update := bson.M{"$set": bson.M{"state": models.MinionTaskCancelled, "done_at": at, "ended_by_core": true}, "$inc": bumpRev}
			if t.OwnOpOut() {
				// A composite task's own op: the op ends, not the task.
				update = ownOpEnded(models.MinionComposeOwnEnd{State: string(protocol.EndCancelled), At: at}, at, t.TaskID)
			}
			var after models.MinionTask
			err := r.tasks.Find(ctx, filter).Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
			if err != nil && !IsNotFound(err) {
				return nil, nil, err
			}
			if err == nil {
				gaveUp = append(gaveUp, after)
			}
			continue
		}
		send = append(send, t)
	}
	return send, gaveUp, nil
}

func (r *minionTaskRepository) CancelsSent(ctx context.Context, taskIDs []uuid.UUID) error {
	if len(taskIDs) == 0 {
		return nil
	}
	_, err := r.tasks.UpdateAll(ctx, bson.M{"task_id": bson.M{"$in": uuidsIn(taskIDs)}}, bson.M{"$inc": bson.M{"cancel_sends": 1, "rev": 1}})
	return err
}

func (r *minionTaskRepository) EndUnknown(ctx context.Context, sessionID, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	// A composite task's own op: the op ends, not the task.
	var t models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "session_id": sessionID, "state": bson.M{"$in": openStates},
		"composite.own_op": string(protocol.OwnOpOut)}).One(&t)
	switch {
	case err == nil:
		state := protocol.EndFailed
		if t.CancelRequestedAt != nil {
			state = protocol.EndCancelled
		}
		err = r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": t.State, "composite.own_op": string(protocol.OwnOpOut)}).Apply(qmgo.Change{
			Update: ownOpEnded(models.MinionComposeOwnEnd{State: string(state), Err: why, At: at}, at, taskID), ReturnNew: true}, &after)
		if err != nil {
			return nil, err
		}
		return &after, nil
	case !IsNotFound(err):
		return nil, err
	}
	err = r.tasks.Find(ctx, bson.M{"task_id": taskID, "session_id": sessionID, "state": bson.M{"$in": openStates}}).Apply(qmgo.Change{
		Update: []bson.M{{"$set": bson.M{
			"state": bson.M{"$cond": bson.A{bson.M{"$gt": bson.A{"$cancel_requested_at", nil}},
				models.MinionTaskCancelled, models.MinionTaskFailed}},
			"done_at": at, "ok": false, "err": why, "ended_by_core": true,
			"rev": bson.M{"$add": bson.A{"$rev", 1}},
		}}},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) FailUndelivered(ctx context.Context, sessionID, taskID uuid.UUID, why string, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	filter := bson.M{"task_id": taskID, "session_id": sessionID, "acked_at": nil,
		"state": bson.M{"$in": bson.A{models.MinionTaskQueued, models.MinionTaskSent}}, "composite": bson.M{"$exists": false}}
	err := r.tasks.Find(ctx, filter).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"state": models.MinionTaskFailed, "done_at": at, "ok": false, "err": why}, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if IsNotFound(err) {
		// A composite task's own op: the op ends, not the task.
		delete(filter, "composite")
		filter["composite.own_op"] = string(protocol.OwnOpOut)
		err = r.tasks.Find(ctx, filter).Apply(qmgo.Change{
			Update:    ownOpEnded(models.MinionComposeOwnEnd{State: string(protocol.EndFailed), Err: why, At: at}, at, taskID),
			ReturnNew: true,
		}, &after)
	}
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func taskListFilter(sessionID uuid.UUID, f MinionTaskFilter, before *MinionTaskCursor) bson.M {
	filter := bson.M{"session_id": sessionID}
	if f.Important {
		// As the partial index has it, so the page is read from it.
		filter["important_at"] = bson.M{"$exists": true}
	}
	var and bson.A
	if search := strings.TrimSpace(f.Search); search != "" {
		pat := bson.M{"$regex": searchPattern(search), "$options": "i"}
		and = append(and, bson.M{"$or": bson.A{
			bson.M{"search_text": pat},
			bson.M{"comments.text": pat},
		}})
	}
	if f.Composite != nil {
		// A composite task and its subtasks.
		and = append(and, bson.M{"$or": bson.A{bson.M{"task_id": *f.Composite}, bson.M{"parent_id": *f.Composite}}})
	}
	if before != nil {
		and = append(and, bson.M{"$or": bson.A{
			bson.M{"queued_at": bson.M{"$lt": before.QueuedAt}},
			bson.M{"queued_at": before.QueuedAt, "task_id": bson.M{"$lt": before.TaskID}},
		}})
	}
	if len(and) > 0 {
		filter["$and"] = and
	}
	return filter
}

func (r *minionTaskRepository) ListBySession(ctx context.Context, sessionID uuid.UUID, f MinionTaskFilter, before *MinionTaskCursor, limit int64) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, taskListFilter(sessionID, f, before)).Sort("-queued_at", "-task_id").Limit(limit).All(&out)
	return out, err
}

func (r *minionTaskRepository) DaysBySession(ctx context.Context, sessionID uuid.UUID, f MinionTaskFilter, timezone string) ([]string, error) {
	pipeline := bson.A{
		bson.M{"$match": taskListFilter(sessionID, f, nil)},
		bson.M{"$group": bson.M{
			"_id": bson.M{"$dateToString": bson.M{
				"format":   "%Y-%m-%d",
				"date":     "$queued_at",
				"timezone": timezone,
			}},
		}},
		bson.M{"$sort": bson.M{"_id": 1}},
	}
	var rows []struct {
		Day string `bson:"_id"`
	}
	if err := r.tasks.Aggregate(ctx, pipeline).All(&rows); err != nil {
		return nil, err
	}
	days := make([]string, len(rows))
	for i, row := range rows {
		days[i] = row.Day
	}
	return days, nil
}

func (r *minionTaskRepository) CountImportant(ctx context.Context, sessionID uuid.UUID) (int64, error) {
	return r.tasks.Find(ctx, bson.M{"session_id": sessionID, "important_at": bson.M{"$exists": true}}).Count()
}

func (r *minionTaskRepository) SetImportant(ctx context.Context, taskID uuid.UUID, important bool, by uuid.UUID, at time.Time) (*models.MinionTask, bool, error) {
	update := bson.M{"$inc": bumpRev}
	if important {
		update["$set"] = bson.M{"important_at": at, "important_by": by}
	} else {
		update["$unset"] = bson.M{"important_at": "", "important_by": ""}
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "important_at": bson.M{"$exists": !important}}).
		Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err == nil {
		return &after, true, nil
	}
	if !IsNotFound(err) {
		return nil, false, err
	}
	// As asked already, or no such task.
	t, err := r.FindByTaskID(ctx, taskID)
	return t, false, err
}

func (r *minionTaskRepository) AddComment(ctx context.Context, taskID uuid.UUID, comment models.MinionTaskComment) (*models.MinionTask, error) {
	capField := fmt.Sprintf("comments.%d", models.MaxMinionTaskComments-1)
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, capField: bson.M{"$exists": false}}).
		Apply(qmgo.Change{
			Update:    bson.M{"$push": bson.M{"comments": comment}, "$inc": bumpRev},
			ReturnNew: true,
		}, &after)
	if err == nil {
		return &after, nil
	}
	if !IsNotFound(err) {
		return nil, err
	}
	if _, findErr := r.FindByTaskID(ctx, taskID); findErr != nil {
		return nil, findErr
	}
	return nil, ErrTooManyTaskComments
}

// BackfillSearchText gives the tasks stored before tasks had a search text
// one. What their line showed first is not known (LineRest): every value
// goes as an option. Idempotent: it only reads tasks without one.
func (r *minionTaskRepository) BackfillSearchText(ctx context.Context) (int64, error) {
	var ts []models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"search_text": bson.M{"$exists": false}}).
		Select(bson.M{"task_id": 1, "command": 1, "args": 1, "line_rest": 1}).All(&ts); err != nil {
		return 0, fmt.Errorf("find tasks without a search text: %w", err)
	}
	var n int64
	for i := range ts {
		ok, err := matched(r.tasks.UpdateOne(ctx, bson.M{"task_id": ts[i].TaskID, "search_text": bson.M{"$exists": false}},
			bson.M{"$set": bson.M{"search_text": models.MinionTaskSearchText(&ts[i])}}))
		if err != nil {
			return n, fmt.Errorf("backfill task %s: %w", ts[i].TaskID, err)
		}
		if ok {
			n++
		}
	}
	return n, nil
}

// DropLineNames takes the line names off the tasks stored with them: their
// lines once showed a connection param by its connection's name, and a
// session's connections have none now. Each one's search text is made again
// (models.MinionTaskSearchText: the place). Idempotent.
func (r *minionTaskRepository) DropLineNames(ctx context.Context) (int64, error) {
	var ts []models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"line_names": bson.M{"$exists": true}}).
		Select(bson.M{"task_id": 1, "command": 1, "args": 1, "line_rest": 1, "line_json": 1}).All(&ts); err != nil {
		return 0, fmt.Errorf("find tasks with line names: %w", err)
	}
	var n int64
	for i := range ts {
		ok, err := matched(r.tasks.UpdateOne(ctx, bson.M{"task_id": ts[i].TaskID, "line_names": bson.M{"$exists": true}},
			bson.M{"$set": bson.M{"search_text": models.MinionTaskSearchText(&ts[i])}, "$unset": bson.M{"line_names": ""}}))
		if err != nil {
			return n, fmt.Errorf("drop task %s's line names: %w", ts[i].TaskID, err)
		}
		if ok {
			n++
		}
	}
	return n, nil
}

func (r *minionTaskRepository) Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error) {
	var out []models.MinionTaskPart
	err := r.parts.Find(ctx, bson.M{"task_id": taskID}).Sort("seq").All(&out)
	return out, err
}

func (r *minionTaskRepository) OutParts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error) {
	var out []models.MinionTaskPart
	// The partial index of the parts with output: a walk's thousands of
	// parts without are not read.
	err := r.parts.Find(ctx, bson.M{"task_id": taskID, "out": bson.M{"$exists": true}}).Sort("seq").
		Select(bson.M{"seq": 1, "out": 1}).All(&out)
	return out, err
}

func (r *minionTaskRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	var ids []struct {
		TaskID uuid.UUID `bson:"task_id"`
	}
	if err := r.tasks.Find(ctx, bson.M{"operation_id": operationID}).Select(bson.M{"task_id": 1}).All(&ids); err != nil {
		return err
	}
	if len(ids) > 0 {
		in := make(bson.A, len(ids))
		for i, t := range ids {
			in[i] = t.TaskID
		}
		if _, err := r.parts.RemoveAll(ctx, bson.M{"task_id": bson.M{"$in": in}}); err != nil {
			return err
		}
	}
	_, err := r.tasks.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *minionTaskRepository) FindByUploadXfer(ctx context.Context, sessionID uuid.UUID, xfer []byte) (*models.MinionTask, error) {
	var t models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "upload.xfer": xfer}).One(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *minionTaskRepository) UploadAcked(ctx context.Context, taskID uuid.UUID, next int64, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "upload": bson.M{"$exists": true}}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": bson.M{"upload.last_ack_at": at},
			// How far the minion has the file never goes back, whatever
			// order two asks are taken in.
			"$max": bson.M{"upload.acked": next},
			// The first ask sets it; later ones are later.
			"$min": bson.M{"upload.first_ack_at": at},
			"$inc": bumpRev,
		},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) UploadCtx(ctx context.Context, taskID uuid.UUID, c []byte) error {
	return r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "upload": bson.M{"$exists": true}},
		bson.M{"$set": bson.M{"upload.ctx": c}})
}

func (r *minionTaskRepository) UploadPace(ctx context.Context, taskID uuid.UUID, fullAt *time.Time) error {
	return r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "upload": bson.M{"$exists": true}},
		bson.M{"$set": bson.M{"upload.pace_full_at": fullAt}})
}

func (r *minionTaskRepository) PacedUploads(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": bson.M{"$in": openStates}, "max_rate": bson.M{"$gt": 0},
		"upload": bson.M{"$exists": true}}).All(&out)
	return out, err
}

func (r *minionTaskRepository) UploadFileUse(ctx context.Context, fileID uuid.UUID) (bool, bool, error) {
	names := bson.A{
		bson.M{"upload.file_id": fileID},
		bson.M{"factory.files": fileID},
		bson.M{"processing.files": fileID},
		bson.M{"command_ctl.uploaded_file_id": fileID},
	}
	named, err := r.tasks.Find(ctx, bson.M{"$or": names}).Count()
	if err != nil || named == 0 {
		return false, false, err
	}
	open, err := r.tasks.Find(ctx, bson.M{"$or": names, "state": bson.M{"$in": openStatesA()}}).Count()
	return open > 0, true, err
}

func (r *minionTaskRepository) SetDataProblem(ctx context.Context, taskID uuid.UUID, problem string) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "data_problem": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"data_problem": problem}, "$inc": bumpRev}, ReturnNew: true,
	}, &after)
	if IsNotFound(err) {
		return r.FindByTaskID(ctx, taskID)
	}
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) AddFeedback(ctx context.Context, sessionID, taskID uuid.UUID, errors, warnings, infos, ignored int) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "session_id": sessionID}).Apply(qmgo.Change{
		Update: bson.M{"$inc": bson.M{"feedback_errors": errors, "feedback_warnings": warnings, "feedback_infos": infos,
			"feedback_ignored": ignored, "rev": 1}},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) AddRecording(ctx context.Context, taskID uuid.UUID, kept, made int) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).Apply(qmgo.Change{
		Update:    bson.M{"$inc": bson.M{"recordings": kept, "recordings_made": made, "rev": 1}},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

// openStates are the states of a task that has not ended and was sent.
var openStates = bson.A{models.MinionTaskSent, models.MinionTaskRunning}

func (r *minionTaskRepository) StreamAnnounce(ctx context.Context, sessionID, taskID uuid.UUID, st models.MinionTaskStream) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "session_id": sessionID, "result": protocol.ResultFileStream,
		"state":  bson.M{"$in": openStatesA()},
		"stream": bson.M{"$exists": false}}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"stream": st}, "$inc": bumpRev}, ReturnNew: true,
	}, &after)
	if IsNotFound(err) {
		t, ferr := r.FindByTaskID(ctx, taskID)
		if ferr != nil || t.SessionID != sessionID || t.Stream == nil || t.Finished() {
			return nil, qmgo.ErrNoSuchDocuments
		}
		return t, nil
	}
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) FindByStreamXfer(ctx context.Context, sessionID uuid.UUID, xfer []byte) (*models.MinionTask, error) {
	var t models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "stream.xfer": xfer}).One(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *minionTaskRepository) StreamAttach(ctx context.Context, taskID uuid.UUID, reader string, from int64, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "stream": bson.M{"$exists": true}}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": bson.M{"stream.reader": reader, "stream.reader_at": at, "stream.want": from, "stream.delivered": from, "stream.ran": true,
				"stream.from": from, "stream.attached_at": at},
			"$unset": bson.M{"stream.idle_since": ""},
			"$inc":   bson.M{"stream.gen": 1, "rev": 1},
		},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) StreamDelivered(ctx context.Context, taskID uuid.UUID, gen, delivered int64, at time.Time) (bool, error) {
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "stream.gen": gen},
		bson.M{"$set": bson.M{"stream.delivered": delivered, "stream.reader_at": at}, "$inc": bumpRev})
	if IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *minionTaskRepository) StreamDetach(ctx context.Context, taskID uuid.UUID, gen int64, at time.Time) error {
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "stream.gen": gen},
		bson.M{"$set": bson.M{"stream.reader": "", "stream.idle_since": at}, "$inc": bumpRev})
	if IsNotFound(err) {
		return nil
	}
	return err
}

func (r *minionTaskRepository) StreamTook(ctx context.Context, taskID uuid.UUID, gen, off, n int64, sha256, chunkCtx []byte) (bool, error) {
	update := bson.M{"$inc": bson.M{"stream.want": n, "rev": 1}}
	set := bson.M{}
	if sha256 != nil {
		set["stream.sha256"] = sha256
	}
	if len(chunkCtx) > 0 {
		set["stream.ctx"] = chunkCtx
	}
	if len(set) > 0 {
		update["$set"] = set
	}
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "stream.gen": gen, "stream.want": off}, update)
	if IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *minionTaskRepository) StreamPace(ctx context.Context, taskID uuid.UUID, fullAt, dueAt *time.Time) error {
	set := bson.M{"stream.pace_full_at": fullAt}
	if dueAt != nil {
		set["stream.pace_due_at"] = dueAt
	}
	upd := bson.M{"$set": set}
	if dueAt == nil {
		upd["$unset"] = bson.M{"stream.pace_due_at": ""}
	}
	return r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "stream": bson.M{"$exists": true}}, upd)
}

func (r *minionTaskRepository) StreamAckWent(ctx context.Context, taskID uuid.UUID) error {
	return r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "stream": bson.M{"$exists": true}},
		bson.M{"$unset": bson.M{"stream.pace_due_at": ""}})
}

func (r *minionTaskRepository) ActiveStreams(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": bson.M{"$in": openStates},
		"$or": bson.A{bson.M{"stream": bson.M{"$exists": true}}, bson.M{"upload.stream": true}}}).All(&out)
	return out, err
}

func (r *minionTaskRepository) Resumable(ctx context.Context, sessionID uuid.UUID) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"session_id": sessionID, "state": bson.M{"$in": openStates},
		"resume_ctx": bson.M{"$exists": true}, "cancel_requested_at": nil}).All(&out)
	return out, err
}

func (r *minionTaskRepository) IdleStreams(ctx context.Context, before time.Time) ([]models.MinionTask, error) {
	var out []models.MinionTask
	// One asked to stop already is not stopped again (its cancel goes with
	// every message until it ends).
	err := r.tasks.Find(ctx, bson.M{"state": bson.M{"$in": openStates}, "cancel_requested_at": bson.M{"$exists": false},
		"$or": bson.A{
			bson.M{"stream": bson.M{"$exists": true}, "stream.idle_since": bson.M{"$lt": before}},
			bson.M{"stream": bson.M{"$exists": true}, "stream.reader": bson.M{"$ne": ""}, "stream.reader_at": bson.M{"$lt": before}},
			bson.M{"upload.stream": true, "upload.idle_since": bson.M{"$lt": before}},
			bson.M{"upload.stream": true, "upload.uploader": bson.M{"$nin": bson.A{"", nil}}, "upload.uploader_at": bson.M{"$lt": before}},
		}}).All(&out)
	return out, err
}

func (r *minionTaskRepository) UploadAttach(ctx context.Context, taskID uuid.UUID, uploader string, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "upload.stream": true}).Apply(qmgo.Change{
		Update: []bson.M{{"$set": bson.M{
			"upload.uploader": uploader, "upload.uploader_at": at, "upload.attached_at": at,
			"upload.from":       bson.M{"$ifNull": bson.A{"$upload.received", 0}},
			"upload.gen":        bson.M{"$add": bson.A{bson.M{"$ifNull": bson.A{"$upload.gen", 0}}, 1}},
			"upload.idle_since": "$$REMOVE",
			"rev":               bson.M{"$add": bson.A{"$rev", 1}},
		}}},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) UploadSize(ctx context.Context, taskID uuid.UUID, size int64) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "upload.stream": true, "upload.sized": bson.M{"$ne": true}}).Apply(qmgo.Change{
		Update: bson.M{"$set": bson.M{"upload.size": size, "upload.sized": true}, "$inc": bumpRev}, ReturnNew: true,
	}, &after)
	if IsNotFound(err) {
		return r.FindByTaskID(ctx, taskID)
	}
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) UploadReceived(ctx context.Context, taskID uuid.UUID, gen, off, n int64, hashState, sum []byte, at time.Time) (bool, error) {
	set := bson.M{"upload.hash_state": hashState, "upload.uploader_at": at}
	if sum != nil {
		set["upload.sha256"] = sum
	}
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "upload.gen": gen, "upload.received": off},
		bson.M{"$set": set, "$inc": bson.M{"upload.received": n, "rev": 1}})
	if IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *minionTaskRepository) UploadDetach(ctx context.Context, taskID uuid.UUID, gen int64, at time.Time) error {
	err := r.tasks.UpdateOne(ctx, bson.M{"task_id": taskID, "upload.gen": gen},
		bson.M{"$set": bson.M{"upload.uploader": "", "upload.idle_since": at}, "$inc": bumpRev})
	if IsNotFound(err) {
		return nil
	}
	return err
}

func (r *minionTaskRepository) StopsDue(ctx context.Context, now time.Time, limit int) ([]models.MinionTask, error) {
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"state":               bson.M{"$in": openStatesA()},
		"stop_at":             bson.M{"$lte": now},
		"stop_fired":          bson.M{"$ne": true},
		"cancel_requested_at": bson.M{"$exists": false},
	}).Sort("stop_at").Limit(int64(limit)).All(&out)
	return out, err
}

func (r *minionTaskRepository) ClaimScheduledStop(ctx context.Context, taskID uuid.UUID, now time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id":             taskID,
		"state":               bson.M{"$in": openStatesA()},
		"stop_at":             bson.M{"$lte": now},
		"stop_fired":          bson.M{"$ne": true},
		"cancel_requested_at": bson.M{"$exists": false},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"stop_fired": true}, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) SetStopSchedule(ctx context.Context, taskID uuid.UUID, stopAt *time.Time, runForMs int64) (*models.MinionTask, error) {
	set := bson.M{}
	unset := bson.M{"stop_fired": ""}
	if stopAt != nil {
		set["stop_at"] = *stopAt
	} else {
		unset["stop_at"] = ""
	}
	if runForMs > 0 {
		set["run_for_ms"] = runForMs
	} else {
		unset["run_for_ms"] = ""
	}
	update := bson.M{"$unset": unset, "$inc": bumpRev}
	if len(set) > 0 {
		update["$set"] = set
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id":              taskID,
		"state":                bson.M{"$in": openStatesA()},
		"cancel_requested_at":  bson.M{"$exists": false},
		"composite.stopped_at": bson.M{"$exists": false},
	}).Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) StampCancelReason(ctx context.Context, taskID uuid.UUID, reason string) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id": taskID,
		"$or":     bson.A{bson.M{"cancel_reason": bson.M{"$exists": false}}, bson.M{"cancel_reason": ""}},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"cancel_reason": reason}, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) activateRunForOnComposing(ctx context.Context, t *models.MinionTask, at time.Time) {
	if t == nil || t.State != models.MinionTaskComposing || t.RunForMs <= 0 || t.StopAt != nil {
		return
	}
	stop := at.Add(time.Duration(t.RunForMs) * time.Millisecond)
	var after models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{
		"task_id": t.TaskID,
		"state":   models.MinionTaskComposing,
		"stop_at": bson.M{"$exists": false},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"stop_at": stop}, "$inc": bumpRev},
		ReturnNew: true,
	}, &after); err == nil {
		*t = after
	}
}

func (r *minionTaskRepository) activateRunForOnFactory(ctx context.Context, t *models.MinionTask, at time.Time) {
	if t == nil || t.RunForMs <= 0 || t.StopAt != nil {
		return
	}
	anchor := at
	if t.Factory != nil && t.Factory.AcceptedAt != nil {
		anchor = *t.Factory.AcceptedAt
	}
	stop := anchor.Add(time.Duration(t.RunForMs) * time.Millisecond)
	var after models.MinionTask
	if err := r.tasks.Find(ctx, bson.M{
		"task_id": t.TaskID,
		"state":   models.MinionTaskFactory,
		"stop_at": bson.M{"$exists": false},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"stop_at": stop}, "$inc": bumpRev},
		ReturnNew: true,
	}, &after); err == nil {
		*t = after
	}
}

func (r *minionTaskRepository) DeleteResult(ctx context.Context, taskID, by uuid.UUID, reason string, at time.Time) (*models.MinionTask, error) {
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id":           taskID,
		"state":             bson.M{"$in": bson.A{models.MinionTaskDone, models.MinionTaskFailed, models.MinionTaskCancelled}},
		"result_deleted_at": bson.M{"$exists": false},
	}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": bson.M{
				"result_deleted_at":     at,
				"result_deleted_by":     by,
				"result_deleted_reason": reason,
				"parts":                 0,
				"out_size":              int64(0),
				"out_truncated":         false,
				"data_size":             int64(0),
				"data_truncated":        false,
				"data_parts":            0,
				"recordings":            0,
			},
			"$unset": bson.M{
				"latest_data":     "",
				"latest_data_seq": "",
				"events":          "",
				"data_problem":    "",
				"result_of":       "",
			},
			"$inc": bumpRev,
		},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	if _, err := r.parts.RemoveAll(ctx, bson.M{"task_id": taskID}); err != nil {
		return &after, err
	}
	return &after, nil
}
