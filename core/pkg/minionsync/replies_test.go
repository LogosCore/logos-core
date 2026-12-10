package minionsync

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A check-in sent again (its reply lost on the way) gets the reply it got:
// the task it carried is not sent a second time. One core had nothing to
// say to gets nothing again (the sync call's 204), and one whose reply was
// too large to keep is a replay.
func TestReplyKeptForAMessageSentAgain(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	task := uuid.New()
	tasks.rows = append(tasks.rows, models.MinionTask{TaskID: task, SessionID: sid, OperationID: r.build.OperationID,
		Command: "shell", Op: 11, State: models.MinionTaskQueued})
	one := uint64(1)
	id := protocol.NewMessageID()
	first, err := r.sendUnder(t, sid, r.keys, id, protocol.GetTasksItem{T: protocol.ItemGetTasks, Max: &one})
	if err != nil || len(taskIDsIn(t, r.openUnder(t, sid, r.keys, first))) != 1 {
		t.Fatalf("the check-in: %v", err)
	}
	again, err := r.sendUnder(t, sid, r.keys, id, protocol.GetTasksItem{T: protocol.ItemGetTasks, Max: &one})
	if err != nil || !bytes.Equal(again, first) {
		t.Fatalf("sent again: %v, the same reply %v", err, bytes.Equal(again, first))
	}
	if n := tasks.find(task).SendCount; n != 1 {
		t.Fatalf("the task sent %d times", n)
	}

	// Nothing to say: nothing again.
	quiet := protocol.NewMessageID()
	if reply, err := r.sendUnder(t, sid, r.keys, quiet); err != nil || reply != nil {
		t.Fatalf("a check-in with nothing back: %x %v", reply, err)
	}
	if reply, err := r.sendUnder(t, sid, r.keys, quiet); err != nil || reply != nil {
		t.Fatalf("sent again: %x %v", reply, err)
	}

	// A reply too large to keep: the message again is a replay.
	r.svc.keepReply(context.Background(), []byte("too-large-message"), make([]byte, replyKeepMax+1), replyKeep)
	if _, kept, _ := r.svc.keptReply(context.Background(), nil, sid, []byte("too-large-message")); kept {
		t.Fatal("a reply over replyKeepMax kept")
	}
}

// failingCheckIns fails the session's next fail check-ins, as a store that
// hiccups does; hold, when set, holds each check-in until it is closed.
type failingCheckIns struct {
	*fakeSessions
	mu   sync.Mutex
	fail int
	// entered, a channel of one slot: the first check-in to find it empty
	// signals it and waits for hold; later ones, the slot taken, go on. A
	// slot, not an unbuffered channel: a check-in that came before the test
	// waited on it found no receiver and went on, and the test then waited
	// forever (CI, under -race).
	entered chan struct{}
	hold    chan struct{}
}

func (f *failingCheckIns) CheckIn(ctx context.Context, id uuid.UUID, c repository.MinionSessionCheckIn) error {
	f.mu.Lock()
	failing := f.fail > 0
	if failing {
		f.fail--
	}
	entered, hold := f.entered, f.hold
	f.mu.Unlock()
	if entered != nil {
		select {
		case entered <- struct{}{}:
			<-hold
		default:
		}
	}
	if failing {
		return errors.New("mongo: connection reset")
	}
	return f.fakeSessions.CheckIn(ctx, id, c)
}

// A failure of core's own while it handles a message leaves its id free:
// the same message sent again, as a minion does after a failed exchange, is
// handled, not refused as a replay.
func TestFailedMessageSentAgainIsHandled(t *testing.T) {
	r := newRig(t)
	sid, _ := openSession(t, r)
	r.svc.sessions = &failingCheckIns{fakeSessions: r.sessions, fail: 1}
	id := protocol.NewMessageID()
	if _, err := r.sendUnder(t, sid, r.keys, id, protocol.GetTasksItem{T: protocol.ItemGetTasks}); err == nil || errors.Is(err, ErrReplayed) {
		t.Fatalf("the first try: %v", err)
	}
	if _, err := r.sendUnder(t, sid, r.keys, id, protocol.GetTasksItem{T: protocol.ItemGetTasks}); err != nil {
		t.Fatalf("the same message again: %v", err)
	}
}

// The same message come again while core still handles the first (a
// channel that stopped waiting, and sends it again) waits for it, and gets
// its reply.
func TestMessageSentAgainWhileHandled(t *testing.T) {
	r := newRig(t)
	sid, _ := openSession(t, r)
	slow := &failingCheckIns{fakeSessions: r.sessions, entered: make(chan struct{}, 1), hold: make(chan struct{})}
	r.svc.sessions = slow
	id := protocol.NewMessageID()
	item := protocol.MaxTasksItem{T: protocol.ItemMaxTasks, Max: 2}
	first := make(chan error, 1)
	go func() {
		_, err := r.sendUnder(t, sid, r.keys, id, item)
		first <- err
	}()
	<-slow.entered
	again := make(chan error, 1)
	go func() {
		_, err := r.sendUnder(t, sid, r.keys, id, item)
		again <- err
	}()
	select {
	case err := <-again:
		t.Fatalf("the copy did not wait for the first: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(slow.hold)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if err := <-again; err != nil {
		t.Fatalf("the copy: %v", err)
	}
}

// A reply core made but could not write (a factory that did not answer) is
// kept as made: the message sent again gets it written, its items not taken
// again.
func TestUnwrittenReplyWrittenWhenSentAgain(t *testing.T) {
	r := newRig(t)
	sid, _ := openSession(t, r)
	ctx := context.Background()
	msgID := protocol.NewMessageID()
	item, _ := protocol.MarshalCBOR(protocol.PollItem{T: protocol.ItemPoll, Within: 1000})
	r.svc.keepUnwritten(ctx, protocol.CoreMessage{V: protocol.MinionMessageV3, Re: msgID, Items: []cbor.RawMessage{item}})
	from, err := r.svc.sender(ctx, sid)
	if err != nil {
		t.Fatal(err)
	}
	sealed, kept, err := r.svc.keptReply(ctx, from, sid, msgID)
	if err != nil || !kept {
		t.Fatalf("kept %v: %v", kept, err)
	}
	msg := r.openUnder(t, sid, r.keys, sealed)
	if !bytes.Equal(msg.Re, msgID) || len(msg.Items) != 1 || protocol.ItemType(msg.Items[0]) != protocol.ItemPoll {
		t.Fatalf("the reply written: %+v", msg)
	}
	// Written now, it is kept sealed: the same bytes again.
	if again, _, _ := r.svc.keptReply(ctx, from, sid, msgID); !bytes.Equal(again, sealed) {
		t.Fatal("the written reply was not kept")
	}
}

// A reply carrying a tunnel's bytes is kept briefly: its offsets send them
// again anyway.
func TestTunnelRepliesKeptBriefly(t *testing.T) {
	data, _ := protocol.MarshalCBOR(protocol.TunnelDataItem{T: protocol.ItemTunnelData, Task: make([]byte, 16), Stream: 1, Data: []byte("x")})
	poll, _ := protocol.MarshalCBOR(protocol.PollItem{T: protocol.ItemPoll, Within: 1000})
	if d := keepFor([]cbor.RawMessage{poll, data}); d != replyKeepTunnels {
		t.Fatalf("with a tunnel's bytes: %v", d)
	}
	if d := keepFor([]cbor.RawMessage{poll}); d != replyKeep {
		t.Fatalf("without: %v", d)
	}
}

// Over a connection socket too, a request sent again gets its reply.
func TestReplyKeptOverASocket(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	_, c := newSock("ws")
	sid := r.helloOver(t, ctx, c, hello("ws01"))
	// One message, sent twice.
	frame := sealedMinionMessage(t, r.keys, sid, nil, protocol.GetTasksItem{T: protocol.ItemGetTasks})
	a, errA := r.svc.Exchange(ctx, c, sid.String(), "10.0.0.9", frame)
	b, errB := r.svc.Exchange(ctx, c, sid.String(), "10.0.0.9", frame)
	if errA != nil || errB != nil || !bytes.Equal(a, b) {
		t.Fatalf("sent again over the socket: %v %v, the same reply %v", errA, errB, bytes.Equal(a, b))
	}
	r.forgetReplies()
	if _, err := r.svc.Exchange(ctx, c, sid.String(), "10.0.0.9", frame); !errors.Is(err, ErrReplayed) {
		t.Fatalf("a replay: %v", err)
	}
}

// A minion that says no schedule is taken to keep a day's where its
// check-ins say whether it is there; a page that says none is never late,
// and a bind-persistent connection says it itself.
func TestCheckInWithoutASchedule(t *testing.T) {
	now := time.Now()
	for _, kind := range []string{protocol.KindReverseCall, protocol.KindReversePersistent, ""} {
		c := checkIn(now, "", nil, nil, kind)
		if c.LateAt == nil || c.LostAt == nil || !c.LateAt.Equal(now.Add(24*time.Hour+models.SessionLateGrace)) ||
			!c.LostAt.Equal(now.Add(3*24*time.Hour+models.SessionLateGrace)) {
			t.Errorf("%q: late %v, lost %v", kind, c.LateAt, c.LostAt)
		}
	}
	if c := checkIn(now, "", nil, nil, protocol.KindBindCall); c.LateAt != nil || c.Untimed {
		t.Errorf("a page without a schedule: %+v", c)
	}
	if c := checkIn(now, "", nil, nil, protocol.KindBindPersistent); !c.Untimed {
		t.Errorf("bind-persistent: %+v", c)
	}
}
