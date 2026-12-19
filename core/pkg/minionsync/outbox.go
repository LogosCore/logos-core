package minionsync

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// What core has for a session, and how it reaches the minion (docs:
// contracts/minion-messages/, Mechanics by connection kind).
//
// Everything core starts sending a minion comes from one place, outbox:
// cancels, reacks, the operator's limit of tasks, resumes, the streams'
// acks and tasks. The paths a message takes
// differ only in what one message may carry (a delivery) and in when it
// goes (Nudge):
//
//   - the reply to a message the minion sent, through the sync call or
//     over a connection socket (underSession);
//   - a push over a persistent connection (Notify);
//   - a call core makes to a bind-call page (sessionCalls).
//
// A mechanic that gives core something new to send a minion adds it to
// outbox, and nudges the session when it has it: it then reaches minions on
// every kind of connection. What answers a minion's own items (an ack for a
// chunk, the chunk a pull asks for, a resume for a part) goes with the
// reply to them, before the outbox's items.

// path is how a message core sends goes.
type path int

const (
	// pathSync: the reply to a minion's message through the sync call
	// (reverse-call).
	pathSync path = iota
	// pathSocket: the reply to a minion's message over a connection
	// socket, or a push there (reverse-persistent, bind-persistent).
	pathSocket
	// pathCall: a call core makes to a bind-call page.
	pathCall
)

// delivery is what one message may carry of the outbox.
type delivery struct {
	// tasks is how many tasks at most; 0 none.
	tasks int
	// resumes: the resumes of tasks under way that said a ctx. A call
	// carries them every time: the page keeps nothing, and a call that
	// failed lost the one before. A minion that starts its exchanges sends
	// a part again until it is answered, and gets its resume then.
	resumes bool
	// streams: the session's streams' acks, but those in answered (whose
	// chunks the message answers already). A push carries them only when
	// a stream may go on (Nudge's streams): the minion holds then, so the
	// ack cannot cross a chunk of its.
	streams  bool
	answered map[string]bool
	// paced: a call core makes to a bind-call page, where core keeps the
	// cap of its capped transfers: the acks it owes, and those that have a
	// page ask again for an upload (pace.go).
	paced bool
	// room is how many bytes the outbox's items may take.
	room int
	// tunnelRoom, when not 0, is the most the tunnels' items take of it.
	tunnelRoom int
	// conn is the connection kept open the message goes over (a push, or
	// the reply over its socket): a task on its way over it does not go
	// again there until its wait is over (flights.go). nil for a request's
	// reply and a call, which carry it again.
	conn *Conn
	// count is how many items the message has besides the outbox's (and
	// those to come after them): the tunnels keep within
	// protocol.MaxMinionMessageItems.
	count int
}

// outcome is what the outbox gave one message.
type outcome struct {
	items []cbor.RawMessage
	// fresh: something the minion has not had (a cancel, a task never
	// sent, a resume): a call goes for it.
	fresh bool
	// going: a stream's ack says go on: a call goes for it.
	going bool
	// soon: a stream is held while its downloader or uploader is there: a
	// minion that starts its exchanges is told to come back soon (a poll).
	soon bool
	// tunnelPoll, with tunnelPolls: how soon a minion that polls should
	// come back for its tunnels.
	tunnelPoll  time.Duration
	tunnelPolls bool
	// delegatePolls: something waits for a delegate task of the session's
	// (a step, the rest of a frame, a frame): a minion that polls comes
	// back soon.
	delegatePolls bool
	// delegateMore: some of what waits for a delegate task did not fit
	// this message: a minion that polls comes back at once.
	delegateMore bool
	// composePolls: a factory decides about a composite task of the
	// session's: what its decision queues goes soon (docs: Task
	// Outsourcing, Mechanics by connection kind).
	composePolls bool
	// used is how many bytes the items took.
	used int
}

// pollWithin is how soon a minion that polls is told to come back, if at
// all: the sooner of its streams' and its tunnels'.
func (o outcome) pollWithin() (time.Duration, bool) {
	switch {
	case o.delegateMore:
		return 0, true
	case (o.delegatePolls || o.composePolls) && o.tunnelPolls:
		return min(pollSoon, o.tunnelPoll), true
	case o.delegatePolls || o.composePolls:
		return pollSoon, true
	case o.soon && o.tunnelPolls:
		return min(pollSoon, o.tunnelPoll), true
	case o.soon:
		return pollSoon, true
	case o.tunnelPolls:
		return o.tunnelPoll, true
	}
	return 0, false
}

const (
	// messageOverhead is what a message takes besides its items: v, id or
	// re, at, the items' array (generously).
	messageOverhead = 64
	// itemOverhead is what each item adds to the items' array.
	itemOverhead = 8
	// pollSoon is how soon a minion with a stream about to go on is told
	// to come back.
	pollSoon = time.Second
)

// itemsSize is how much items take in a message.
func itemsSize(items []cbor.RawMessage) int {
	n := 0
	for _, it := range items {
		n += len(it) + itemOverhead
	}
	return n
}

// roomFor is the room a message of the session's connection leaves for
// items once answers are in.
func roomFor(limit int, answers []cbor.RawMessage) int {
	return max(limit-messageOverhead-itemsSize(answers), 0)
}

// outbox is what goes to the session's minion in one message, as d allows,
// most urgent first: cancels, a reack (core asks which tasks the minion
// still has), the operator's limit of tasks (a max_tasks,
// in every message until the minion says it has it: whatever it runs, as a
// cancel goes), an operator's rehello (the same way, until a hello comes),
// resumes, the streams' acks, then tasks (those sent and not
// acknowledged first), then the tunnels' items. A delegate's items go
// before its tasks. What does not fit waits
// for the next message; a task too large for any message of the
// connection ends failed, saying so.
func (s *Service) outbox(ctx context.Context, session *models.MinionSession, d delivery) (outcome, error) {
	var o outcome
	if s.tasks == nil {
		return o, nil
	}
	room := d.room
	add := func(item cbor.RawMessage) bool {
		// Packed as it goes in, where the build packs (packing.go): a
		// connection that carries little takes more. A tunnel's bytes as
		// their stream's packing goes (tunnelpack.go).
		item = s.packItem(session, item)
		n := len(item) + itemOverhead
		if n > room {
			return false
		}
		room -= n
		o.items = append(o.items, item)
		return true
	}
	sid := session.SessionID
	// What an item does once its message went (commits.go): the outbox only
	// puts it in.
	last := func() cbor.RawMessage { return o.items[len(o.items)-1] }
	cancels, cancelIDs, err := s.cancels(ctx, session)
	if err != nil {
		return o, err
	}
	var cancelled []uuid.UUID
	for i, c := range cancels {
		if !add(c) {
			break
		}
		o.fresh = true
		cancelled = append(cancelled, cancelIDs[i])
	}
	if len(cancelled) > 0 {
		commitOn(ctx, last(), func(ctx context.Context) { s.cancelsWent(ctx, sid, cancelled) })
	}
	// Which of the tasks core thinks it runs the minion still has, when
	// core asks (reacks.go): those it lost end, and take no more of its
	// room. Asked once a message carrying it went.
	reack, asked, err := s.reackItem(sid, room)
	if err != nil {
		return o, err
	}
	if reack != nil && add(reack) {
		commitOn(ctx, last(), func(context.Context) { s.reacked(sid, asked) })
		o.fresh = true
	}
	// A limit sent with MaxTasksTries messages and never answered: the
	// minion does not take it, and the max_tasks commands for it end so.
	if session.MaxTasksNotTaken() != nil {
		s.endMaxTasksCommands(ctx, session)
	}
	if due := session.MaxTasksDue(); due != nil {
		item, err := protocol.MarshalCBOR(protocol.MaxTasksItem{T: protocol.ItemMaxTasks, Max: uint64(max(*due, 0))})
		if err != nil {
			return o, err
		}
		if add(item) {
			o.fresh = true
			// Counted once it went, once a round trip: a minion that does
			// not take it is not sent it for ever (models.MaxTasksTries).
			commitOn(ctx, last(), func(ctx context.Context) {
				if !s.tries.count(sid, "max_tasks", s.now()) {
					return
				}
				if err := s.sessions.MaxTasksSent(ctx, sid); err != nil {
					s.logger.Warn("minion: count a max_tasks", zap.String("session_id", sid.String()), zap.Error(err))
					return
				}
				session.MaxTasksSends++
			})
		}
	}
	// An operator's ask for the minion's hello (rehello.go): in every
	// message until one comes, RehelloTries at most.
	if session.RehelloUnanswered() {
		s.rehelloUnanswered(ctx, session)
	}
	if session.RehelloDue() {
		item, err := protocol.MarshalCBOR(protocol.RehelloItem{T: protocol.ItemRehello})
		if err != nil {
			return o, err
		}
		if add(item) {
			o.fresh = true
			commitOn(ctx, last(), func(ctx context.Context) {
				if !s.tries.count(sid, "rehello", s.now()) {
					return
				}
				if err := s.sessions.RehelloSent(ctx, sid); err != nil {
					s.logger.Warn("minion: count a rehello", zap.String("session_id", sid.String()), zap.Error(err))
					return
				}
				session.RehelloSends++
			})
		}
	}
	if d.resumes {
		resumes, err := s.resumes(ctx, session)
		if err != nil {
			return o, err
		}
		for _, r := range resumes {
			if !add(r) {
				break
			}
			o.fresh = true
		}
	}
	if s.streams != nil {
		acks, soon, err := s.streams.Acks(ctx, session, d.answered)
		if err != nil {
			return o, fmt.Errorf("streams' acks: %w", err)
		}
		o.soon = soon
		if d.streams {
			for _, a := range acks {
				item, err := protocol.MarshalCBOR(a)
				if err != nil {
					return o, err
				}
				if !add(item) {
					break
				}
				o.going = o.going || !a.Hold
				if !a.Hold {
					if d.answered == nil {
						d.answered = make(map[string]bool)
					}
					d.answered[string(a.Xfer)] = true
				}
			}
		}
	}
	if d.paced {
		if err := s.pacedAcks(ctx, session, d.answered, add, &o); err != nil {
			return o, err
		}
	}
	// Dynamic command loader control items (load/unload) go out unconditionally,
	// without waiting for get_tasks or counting against max_tasks.
	{
		fresh, err := s.commandCtlItems(ctx, session, d.conn, add)
		if err != nil {
			return o, err
		}
		o.fresh = o.fresh || fresh
	}
	// What the session's delegate tasks carry for the minions they serve,
	// before its own tasks (delegates.go).
	if s.delegateSchemas != nil {
		most := protocol.MaxMinionMessageItems - d.count - len(o.items)
		added, polls, more := s.delegateItems(session.SessionID, max(most, 0), add)
		o.fresh = o.fresh || added > 0
		o.delegatePolls, o.delegateMore = polls, more
	}
	if d.tasks > 0 {
		fresh, err := s.taskItems(ctx, session, d.tasks, d.conn, add)
		if err != nil {
			return o, err
		}
		o.fresh = o.fresh || fresh
	}
	if s.tunnels != nil {
		most := protocol.MaxMinionMessageItems - d.count - len(o.items)
		tunnelRoom := room
		if d.tunnelRoom > 0 {
			tunnelRoom = min(room, d.tunnelRoom)
		}
		added, poll, polls := s.tunnels.Fill(ctx, session.SessionID, tunnelRoom, max(most, 0), add)
		o.fresh = o.fresh || added > 0
		o.tunnelPoll, o.tunnelPolls = poll, polls
	}
	o.used = d.room - room
	return o, nil
}

// taskItems adds up to limit of the tasks waiting for the session through
// add, those sent and not acknowledged first, and marks those added sent;
// fresh when one was never sent. Over conn, a connection kept open, a task
// on its way over it waits for its ack (flights.go). A task whose item no
// message of the session's connection could carry ends failed.
func (s *Service) taskItems(ctx context.Context, session *models.MinionSession, limit int, conn *Conn, add func(cbor.RawMessage) bool) (fresh bool, err error) {
	waiting, err := s.tasks.ForDelivery(ctx, session.SessionID, limit)
	if err != nil {
		return false, fmt.Errorf("tasks to deliver: %w", err)
	}
	most := roomFor(planLimit(session), nil)
	var sent []uuid.UUID
	var went []*models.MinionTask
	for i := range waiting {
		t := &waiting[i]
		item, err := taskItem(t)
		if err != nil {
			return false, err
		}
		// Packed unless it carries a credential (packing.go); add leaves
		// a task as it is.
		item = packTask(session, t, item)
		if len(item)+itemOverhead > most {
			if err := s.tooLarge(ctx, session, t, len(item)); err != nil {
				return false, err
			}
			continue
		}
		// As the session's envelope writes it: JSON grows some args past
		// any estimate (a control character six times over), and cannot
		// write some at all. Such a task would fail every message it went
		// in; it ends instead.
		if why := s.unwritable(session, item); why != "" {
			if err := s.failUnsendable(ctx, session, t, why); err != nil {
				return false, err
			}
			continue
		}
		var undo func()
		if conn != nil {
			// A tunnel task going out the first time: its ack's round
			// trip seeds its session's (flights.go).
			seed := t.SendCount == 0 && protocol.IsTunnelAction(t.Action)
			var ok bool
			if ok, undo = conn.fly(t.TaskID, s.now(), seed); !ok {
				continue
			}
		}
		if !add(item) {
			if undo != nil {
				undo()
			}
			break
		}
		fresh = fresh || t.State == models.MinionTaskQueued
		sent, went = append(sent, t.TaskID), append(went, t)
	}
	if len(sent) == 0 {
		return fresh, nil
	}
	if err := s.tasks.MarkSent(ctx, sent, s.now()); err != nil {
		return false, fmt.Errorf("mark tasks sent: %w", err)
	}
	for _, t := range went {
		s.publishSent(t)
	}
	return fresh, nil
}

// taskItem is the task item of t: its command and args by number.
func taskItem(t *models.MinionTask) (cbor.RawMessage, error) {
	var args protocol.Args
	if len(t.WireArgs) > 0 {
		if err := protocol.UnmarshalCBOR(t.WireArgs, &args); err != nil {
			return nil, fmt.Errorf("the args of task %s: %w", t.TaskID, err)
		}
	}
	item, err := protocol.MarshalCBOR(protocol.TaskItem{T: protocol.ItemTask, Task: t.TaskID[:], Cmd: uint64(t.Op), Args: args})
	if err != nil {
		return nil, fmt.Errorf("a task item: %w", err)
	}
	return item, nil
}

// unwritable says why session's envelope cannot carry item in any message
// of its connection: "" when it can. Only core's envelopes other than CBOR
// are measured here (CBOR is what planLimit counts, and a factory's own
// envelope is its to write).
func (s *Service) unwritable(session *models.MinionSession, item cbor.RawMessage) string {
	env, core := sessionEnvelope(session)
	if !core || env.Name() == protocol.CBOREnvelope.Name() {
		return ""
	}
	written, err := env.WriteItem(item)
	if err != nil {
		return fmt.Sprintf("its %s envelope cannot carry it: %v", env.Name(), err)
	}
	if most := writtenLimit(session) - messageOverhead; len(written)+itemOverhead > most {
		return fmt.Sprintf("too large for the connection: the task is %d bytes as %s, its messages carry %d", len(written), env.Name(), most)
	}
	return ""
}

// writtenLimit is the largest message as the session's envelope writes it:
// the connection's limit, less what its factory's suite may add (n × growth
// / 100 + overhead).
func writtenLimit(session *models.MinionSession) int {
	limit := session.MessageLimit()
	if c := session.Codec; c != nil && c.Growth > 0 {
		limit = (limit - c.Overhead) * 100 / c.Growth
	}
	return max(limit, 0)
}

// tooLarge ends a task no message of the session's connection can carry.
func (s *Service) tooLarge(ctx context.Context, session *models.MinionSession, t *models.MinionTask, size int) error {
	why := fmt.Sprintf("too large for the connection: the task is %d bytes, its messages carry %d", size, planLimit(session))
	return s.failUnsendable(ctx, session, t, why)
}

// failUnsendable ends a task no message of the session can carry, saying
// why.
func (s *Service) failUnsendable(ctx context.Context, session *models.MinionSession, t *models.MinionTask, why string) error {
	after, err := s.tasks.FailUndelivered(ctx, session.SessionID, t.TaskID, why, s.now())
	if err != nil {
		if repository.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("fail a task too large to send: %w", err)
	}
	s.logger.Info("minion task its session's connection cannot carry", zap.String("task_id", t.TaskID.String()), zap.String("why", why))
	s.publishTask(after)
	return nil
}

// Nudge says core has something new for the session's minion: what changed
// (a task queued, cancelled, a part taken), or, with streams, that a stream
// it holds may go on. It goes the way the minion's connection allows: a
// push over a persistent connection serving the session, a call to its
// bind-call page, an open of its bind-persistent target as the target's
// policy says; nothing for a minion that starts its exchanges, which hears
// it in the reply to its next one. It returns at once, and coalesces what
// comes within a moment.
func (s *Service) Nudge(session uuid.UUID, streams bool) {
	if s.reachable(session) {
		s.pushSoon(session, streams)
		return
	}
	if s.targets == nil || s.noTarget.has(session, s.now()) {
		return
	}
	t, err := s.targets.FindBySessionID(context.Background(), session)
	if err != nil {
		if repository.IsNotFound(err) {
			// A minion that starts its exchanges has no target: its nudges
			// (a tunnel's, many a second) look it up once a while.
			s.noTarget.add(session, s.now())
		}
		return
	}
	if streams {
		s.callSoon(t.TargetID, bindWake, bindWakeDelay)
	} else {
		s.callSoon(t.TargetID, bindNews, bindCoalesce)
	}
}

// noTargets are sessions found to have no bind target, for a moment
// (noTargetFor): Nudge does not look them up again meanwhile. A session a
// target links to leaves it at once (forget).
type noTargets struct {
	mu    sync.Mutex
	at    map[uuid.UUID]time.Time
	swept time.Time
}

// noTargetFor is how long a session found with no target is taken to have
// none.
const noTargetFor = 10 * time.Second

func newNoTargets() *noTargets { return &noTargets{at: map[uuid.UUID]time.Time{}} }

func (n *noTargets) has(session uuid.UUID, now time.Time) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	at, ok := n.at[session]
	return ok && now.Sub(at) < noTargetFor
}

func (n *noTargets) add(session uuid.UUID, now time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if now.Sub(n.swept) > noTargetFor {
		for k, at := range n.at {
			if now.Sub(at) >= noTargetFor {
				delete(n.at, k)
			}
		}
		n.swept = now
	}
	n.at[session] = now
}

func (n *noTargets) forget(session uuid.UUID) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.at, session)
}

// WakeStreams: a stream the session's minion holds may go on (a downloader
// came, made room or has it all; an uploader's bytes came). The streams
// service's Waker.
func (s *Service) WakeStreams(session uuid.UUID) { s.Nudge(session, true) }

// unixNow is t as a core message's at: unix seconds.
func unixNow(t time.Time) uint64 { return uint64(max(t.Unix(), 0)) }

// pollItem is the poll a reply carries to a minion that starts its
// exchanges, when something of its may go on soon: within that long.
func pollItem(within time.Duration) (cbor.RawMessage, error) {
	return protocol.MarshalCBOR(protocol.PollItem{T: protocol.ItemPoll, Within: uint64(max(within.Milliseconds(), 0))})
}
