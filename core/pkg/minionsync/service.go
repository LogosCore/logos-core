// Package minionsync opens what a minion sends through a channel and answers
// it (docs: contracts/minion-messages.md). Built so far: staging and the
// session. A minion's first message, sealed with its build's keys and sent
// under its build id, carries a stage: its RSA public key and a correlation
// id. Core answers with a temporary id and new keys for the build's suite,
// encrypted to that key. The minion's hello, under the temporary id and
// sealed with those keys, opens a session with them (a hello straight under
// the build id opens one with the build's own keys), and every message after
// is sent under the session id. Under a session core records the check-in,
// takes a hello again (a rehello), and runs the tasks operators gave it
// (tasks.go): get_tasks, acks, results and cancels; files move in chunks
// (files.go, uploads.go, streams.go). What core sends a minion comes from
// one place whatever the connection's kind (outbox.go).
package minionsync

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/payloadcrypto"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// ErrReplayed means the message's id was seen before: a captured message
// sent again. The sync call answers 409, and the channel what any failure
// gets, so whoever sent it learns nothing.
var ErrReplayed = errors.New("the message was seen before")

// ErrUnopened means the message did not open: no keys for its id, or a
// frame that fails its checks. The sync call answers 422, and nothing more:
// core cannot tell who sent it.
var ErrUnopened = errors.New("the message does not open")

// replayWindow is how long core remembers a minion message's id.
const replayWindow = 24 * time.Hour

const replayKeyPrefix = "minion:msg:"

// A message seen again within replyKeep gets the reply it got the first
// time, when that was at most replyKeepMax (a request whose reply was lost
// on the way, sent again): nothing runs twice, and the reply is sealed for
// the minion. A larger one, or one seen again later, is refused as a
// replay.
const (
	replyKeep    = 10 * time.Minute
	replyKeepMax = 64 << 10
	// replyKeepTunnels is how long a reply carrying a tunnel's bytes is
	// kept (keepFor).
	replyKeepTunnels = 30 * time.Second
	replyKeyPrefix   = "minion:reply:"
	// unwrittenKeyPrefix keeps a reply core made but did not write
	// (keepUnwritten).
	unwrittenKeyPrefix = "minion:unwritten:"
	// replyNone is kept for a message core had nothing to say to.
	replyNone = "-"
)

// stagingAnswerFor is how long a temporary id answers a hello again with
// the session its first hello opened (that reply lost on the way).
const stagingAnswerFor = 10 * time.Minute

// Builds is what the service reads of builds.
type Builds interface {
	FindByBuildID(ctx context.Context, buildID uuid.UUID) (*models.Build, error)
}

// sender is who a message's id names, with the keys it is sealed with: a
// session, a staging (a temporary id) or a build. A staging comes with its
// build.
type sender struct {
	build   *models.Build
	staging *models.MinionStaging
	session *models.MinionSession
	crypto  protocol.BuildCrypto
	keys    protocol.AES256CBCHMACSHA256Material
	// replaced: the message opened with keys a claim replaced; keys (or
	// material) are those.
	replaced bool
	// codec is the build's suite and envelope (codecs.go); factory the
	// module that translates the layers that are its own, decl what it
	// declared of them, buildID the build the factory's calls name.
	codec   protocol.Codec
	factory string
	decl    *protocol.BuildCodec
	buildID uuid.UUID
	// material is the key material of a factory's own suite, which the
	// factory seals and opens with.
	material []byte
	// place is the build connection a hello came through when a target's
	// call or connection brought it (0: the hello says): a minion a
	// channel acts as knows no build, and says none.
	place int
	// carrier and module are the kind of connection the message came
	// through and the channel module that brought it: what a hello with
	// connections of its own that names none is matched by.
	carrier, module string
}

// seal is a message core sends under id, sealed with the sender's keys.
func (f *sender) seal(id uuid.UUID, plain []byte) ([]byte, error) {
	return protocol.SealFrame(f.keys, id, protocol.FrameCoreToMinion, plain)
}

// open is a message the minion sent under id, opened with the sender's
// keys.
func (f *sender) open(id uuid.UUID, frame []byte) ([]byte, error) {
	return protocol.OpenFrame(f.keys, id, protocol.FrameMinionToCore, frame)
}

// linkKeys are the sender's keys as a call or an open gives them to a
// channel that acts as the minion (protocol.LinkKeys).
func (f *sender) linkKeys() *protocol.LinkKeys {
	return &protocol.LinkKeys{Suite: f.crypto.Suite, Material: f.keys}
}

// Service handles minion messages.
type Service struct {
	builds   Builds
	stagings repository.IMinionStagingRepository
	sessions repository.IMinionSessionRepository
	// reservations are the session ids reserved with builds, a first claim
	// opens.
	reservations repository.IMinionSessionReservationRepository
	// tasks are what operators queue for sessions (tasks.go); nil takes none.
	tasks repository.IMinionTaskRepository
	// files takes the chunks of files minions send (files.go); nil takes
	// none.
	files Files
	// feedback keeps minions' warnings and errors (feedback.go); nil drops
	// them.
	feedback repository.IMinionFeedbackRepository
	// identities keeps sessions' identity histories (identity.go).
	identities repository.IMinionIdentityRepository
	// streams relays the files minions stream (streams.go); nil relays
	// none.
	streams Streams
	// tunnels carries tunnel tasks' streams (tunnels.go); nil carries none.
	tunnels Tunnels
	// fileBrowser is told of tasks' ends (streams.go); nil: nothing is.
	fileBrowser FileBrowser
	// regBrowser keeps Windows registry snapshots (streams.go); nil: nothing is.
	regBrowser RegBrowser
	// events takes event sequence tasks' events (streams.go); nil: they
	// stay in the parts' data.
	events Events
	// media takes media streams' frames (streams.go); nil takes none.
	media Media
	cache cache.Cache
	bus   eventbus.IEventBus
	// checkIns tells check-ins' changes, a session's at most once a second
	// (checkin_events.go).
	checkIns *checkInEvents
	logger   *zap.Logger
	now      func() time.Time
	// tunnelPack is how packing goes for each tunnel stream (tunnelpack.go).
	tunnelPack tunnelPacking
	// conns are the persistent connections open, by session
	// (connections.go).
	conns *connections
	// targets are bind minions' targets, and link reaches their channels
	// (bind.go); nil calls none.
	targets repository.IMinionTargetRepository
	link    Linker
	binds   *binds
	// persist are bind-persistent targets' opens and connections
	// (bind_persistent.go).
	persist *persistent
	// reacks are the tasks core asks minions about (reacks.go).
	reacks *reacks
	// answers are the pushes core waits for the minions' answers to
	// (connections.go).
	answers *answers
	// channels are the channels' connection schemas: which kinds are
	// agentless.
	channels ChannelSchemas
	// targetChecker checks a target's values before each call, and
	// problemsText says its problems in its state detail; nil calls every
	// target.
	targetChecker TargetChecker
	problemsText  func(map[string]string) string
	// creds resolves the credentials calls carry, and learns from their
	// logins (bind.go); nil, a call naming one is refused.
	creds Credentials
	// dlg are the delegates' tasks and what goes through them, and
	// delegateSchemas what their commands serve (delegates.go); nil
	// schemas carry none.
	dlg             *delegates
	delegateSchemas DelegateSchemas
	// factories translate the layers of their builds' codecs that are their
	// own (codecs.go); nil: such a build's messages do not open.
	factories FactoryLinks
	// helloHookRPC / helloHookReg / helloHookTokens dispatch factory.hello
	// when a target declares hello_hook (hello_hook.go).
	helloHookRPC    HelloHookCaller
	helloHookReg    HelloHookRegistry
	helloHookTokens *factorytokens.Service
	helloHookLinks  *builds.Links
	// composites runs composite commands' tasks; nil: no reply waits for a
	// factory's decision.
	composites Composites
	// processing runs factory.preprocess and factory.postprocess hooks.
	processing TaskProcessing
	// exchanges serialize what core does for one id (locks.go): the
	// messages sent under it and the pushes to its session, one at a time,
	// so two messages of one minion never take one task's parts, acks or
	// outbox at once.
	exchanges *keyLocks
	// tries count what core sends until the minion answers once a round
	// trip (commits.go).
	tries *tries
	// noTarget are sessions Nudge found no bind target for (outbox.go).
	noTarget *noTargets
	// checkInWrites are the sessions' check-ins written lately
	// (checkin_writes.go).
	checkInWrites *checkInWrites
	// timeline records historical session spans (standing, route, tunnels,
	// delegations); nil records none.
	timeline TimelineRecorder
	// machines ensures each session's machine has a Findings -> Machines row.
	machines MachineEnsurer
}

// TimelineRecorder is what minionsync tells of session, route, and
// delegation lifecycle transitions for the session timeline.
type TimelineRecorder interface {
	OnSessionOpened(ctx context.Context, sess *models.MinionSession, channel string)
	OnSessionClaimed(ctx context.Context, prev *models.MinionSession, buildID uuid.UUID, hello protocol.HelloItem, sleep *models.MinionSessionSleep, conn models.MinionSessionConn, channel string, at time.Time)
	OnCheckIn(ctx context.Context, prev *models.MinionSession, c repository.MinionSessionCheckIn)
	OnConnChanged(ctx context.Context, sess *models.MinionSession, conn models.MinionSessionConn, channel string, change *models.MinionSessionConnChange, at time.Time)
	OnConnectedChanged(ctx context.Context, sess *models.MinionSession, connected bool, at time.Time)
	OnBindTargetState(ctx context.Context, t *models.MinionTarget, at time.Time)
	OnCodecDown(ctx context.Context, operationID, sessionID uuid.UUID, since *time.Time, now time.Time)
	OnDelegateStarted(ctx context.Context, operationID, sessionID, taskID uuid.UUID, kind, command string, serves []string, at time.Time)
	OnDelegateTraffic(ctx context.Context, taskID, downstreamSessionID uuid.UUID, downstreamNumber int64)
	OnDelegateStopped(ctx context.Context, taskID uuid.UUID, reason string, at time.Time)
}

// WithTimeline gives the service a session timeline recorder.
func (s *Service) WithTimeline(tl TimelineRecorder) *Service {
	s.timeline = tl
	return s
}

// Composites is what a reply asks of the composite commands' tasks
// (composites.Service): their factory's decisions about the ends a
// message brought, and whether one is being decided.
type Composites interface {
	// Hold has the factory decide about tasks now, and says whether it did
	// within d.
	Hold(ctx context.Context, tasks []uuid.UUID, d time.Duration) bool
	// Deciding: a call about one of the session's tasks is out.
	Deciding(session uuid.UUID) bool
}

// WithComposites gives the service the composite commands' tasks.
func (s *Service) WithComposites(c Composites) *Service {
	s.composites = c
	return s
}

// TaskProcessing is what minionsync asks of taskprocessing.Service: nudging a
// task that just entered POSTPROCESSING, and checking whether a preprocess
// call is in flight for a session.
type TaskProcessing interface {
	Nudge(task uuid.UUID)
	Deciding(session uuid.UUID) bool
}

// WithProcessing gives the service the task processing hooks service.
func (s *Service) WithProcessing(p TaskProcessing) *Service {
	s.processing = p
	return s
}

func NewService(builds Builds, stagings repository.IMinionStagingRepository, sessions repository.IMinionSessionRepository,
	reservations repository.IMinionSessionReservationRepository, c cache.Cache, bus eventbus.IEventBus, logger *zap.Logger) *Service {
	s := &Service{builds: builds, stagings: stagings, sessions: sessions, reservations: reservations, cache: c, bus: bus,
		logger: logger.Named("minionsync"), now: func() time.Time { return time.Now().UTC() },
		conns: newConnections(), binds: newBinds(), persist: newPersistent(), reacks: newReacks(), answers: newAnswers(),
		dlg: newDelegates(), exchanges: newKeyLocks(), tries: newTries(), noTarget: newNoTargets(), checkInWrites: newCheckInWrites()}
	// Through the service's bus as it is then: a test may give it another.
	s.checkIns = newCheckInEvents(func(e eventbus.Event) { s.bus.Publish(e) }, checkInEvery)
	return s
}

// Handle opens a minion's sealed frame sent under id from peer (the IP
// address its channel got it from, "" for unknown) and returns core's sealed
// answer: nil when there is nothing to say (the sync call's 204).
func (s *Service) Handle(ctx context.Context, id, peer string, frame []byte) ([]byte, error) {
	return s.Exchange(ctx, nil, id, peer, frame)
}

// Exchange is Handle for a message that came over via, a persistent
// connection (nil: the sync call). Over one, a request always gets a reply,
// empty when core has nothing to say, so the minion knows it arrived; and a
// message may also answer one core sent there (re): its items are taken,
// what core has to say back goes as a message of its own, and it gets no
// reply.
func (s *Service) Exchange(ctx context.Context, via *Conn, id, peer string, frame []byte) ([]byte, error) {
	// failed: handling the message failed before its items were taken.
	var failed bool
	if via != nil {
		via.touch(s.now())
	}
	sentUnder, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrUnopened
	}
	// One message of an id at a time, and none while core pushes to its
	// session: the session is read after the one before is written. A
	// delegate's message carrying one under an id it holds already (a loop,
	// refused below) does not wait for itself.
	ctx, release, err := s.exchanges.lockIn(ctx, sentUnder)
	if err != nil {
		s.logger.Info("minion message: its id stayed held by other work", zap.String("id", id), zap.Error(err))
		return nil, ErrUnopened
	}
	defer release()
	// What the reply's items do once it went (commits.go).
	ctx, commits := withCommits(ctx)
	from, err := s.sender(ctx, sentUnder)
	if err != nil {
		return nil, err
	}
	if why := delegatedRefusal(ctx, from); why != "" {
		// A delegate carries its own operation's minions, and none on its
		// own way.
		s.logger.Info("delegates: a delegated message not taken", zap.String("id", id), zap.String("why", why))
		return nil, ErrUnopened
	}
	if via != nil {
		// A connection carries one minion's messages: its session's, once
		// one spoke over it, until that session closes or another process
		// takes it.
		if !via.carries(from) {
			s.logger.Info("minion connection: a message of another minion than its own, not taken", zap.String("conn", via.ID),
				zap.String("id", id), zap.String("owner", via.ownerOf().String()))
			return nil, ErrUnopened
		}
		from.place = via.placeOf()
	}
	from.carrier, from.module = carrierKind(via), ChannelOf(ctx)
	if from.place == 0 && from.build != nil {
		// A hello that names no connection came through the one that
		// carried it, when only one of the build's fits.
		from.place = carrierPlace(from.build, nil, from.carrier, from.module)
	}
	plain, err := s.readMessage(ctx, from, sentUnder, frame)
	if err != nil {
		s.logger.Info("minion message does not open", zap.String("id", id), zap.Error(err))
		return nil, ErrUnopened
	}
	var msg protocol.MinionMessage
	if err := protocol.UnmarshalCBOR(plain, &msg); err != nil {
		s.logger.Info("minion message is not CBOR", zap.String("id", id), zap.Error(err))
		return nil, ErrUnopened
	}
	if err := protocol.ValidateMessageHead(msg.V, msg.ID, msg.Re, len(msg.Items)); err != nil {
		s.logger.Info("minion message head", zap.String("id", id), zap.Error(err))
		return nil, ErrUnopened
	}
	// An answer is fresh when it answers a message core pushed to the
	// session and still waits for, over any of its sockets (the minion may
	// have connected again): a replayed one answers nothing.
	answer := msg.Re != nil
	if answer {
		if via == nil || from.session == nil || !s.answers.take(from.session.SessionID, msg.Re, s.now()) {
			s.logger.Info("minion answer to nothing core waits for", zap.String("id", id))
			return nil, ErrUnopened
		}
	} else {
		key := replayKeyPrefix + hex.EncodeToString(msg.ID)
		fresh, err := s.cache.SetNX(ctx, key, "1", replayWindow)
		switch {
		case err != nil:
			s.logger.Warn("minion replay check failed, handling the message anyway", zap.Error(err))
		case !fresh:
			// Sent again: the reply it got, while core keeps it (its reply
			// was lost on the way); a replay otherwise. A copy that came
			// while the first was handled waited for it (exchanges).
			if reply, kept, err := s.keptReply(ctx, from, sentUnder, msg.ID); kept {
				s.logger.Info("minion message sent again: the reply it got", zap.String("id", id), zap.Error(err))
				return reply, err
			}
			s.logger.Info("minion message replayed, refused", zap.String("id", id))
			return nil, ErrReplayed
		default:
			// Handled from here: a failure of core's own before its items are
			// taken leaves the id free, and the same message sent again is
			// handled (docs: Wire Format, Freshness and replay).
			defer func() {
				if failed {
					s.forgetID(ctx, key)
				}
			}()
		}
	}

	// Packed items in their places (packing.go): one that does not unpack
	// stays, and is answered.
	unpackItems(from, msg.Items)
	if via != nil {
		// What the minion acks, or has results of, is no longer on its way
		// over via (flights.go); a tunnel task's ack seeds its session's
		// round trip before its streams measure one.
		for _, d := range via.landed(msg.Items, s.now()) {
			if s.tunnels != nil && from.session != nil {
				s.tunnels.SeedRTT(from.session.SessionID, d)
			}
		}
	}
	if via != nil && via.target != uuid.Nil {
		// Over a bind-persistent target's connection only its minion
		// speaks: one of another build reached at its address is not it,
		// and the connection closes.
		if !via.ofTarget(from) {
			s.logger.Info("targets: a minion of another build spoke over a target's connection", zap.String("target_id", via.target.String()),
				zap.String("id", id))
			via.refuse("a minion of another build spoke over the connection")
			return nil, ErrUnopened
		}
		via.hear(s.now())
		via.carry(msg.Items)
	}
	var items []cbor.RawMessage
	switch {
	case from.replaced:
		s.logger.Info("minion message from a replaced holder", zap.String("session_id", id))
		items, err = errMessage(protocol.ErrItemSessionReplaced, "")
		if via != nil {
			// Its socket is no longer the session's: the process starts
			// over, and its new session is the socket's.
			s.conns.drop(from.session.SessionID, via)
			via.disown(from.session.SessionID)
		}
	case from.session != nil && from.session.Closed(s.now()):
		// A tombstone: the one thing to tell its minion.
		s.logger.Info("minion message under a closed session", zap.String("session_id", id))
		items, err = errMessage(protocol.ErrItemSessionClosed, "")
		if via != nil {
			s.conns.drop(from.session.SessionID, via)
			via.disown(from.session.SessionID)
		}
	case from.session != nil:
		p := pathSync
		if via != nil {
			s.seenOn(ctx, via, from.session)
			p = pathSocket
		}
		items, err = s.underSession(ctx, from.session, peer, msg, via, p)
	case from.staging != nil:
		items, err = s.underStaging(ctx, from, peer, msg)
	default:
		items, err = s.underBuild(ctx, from, peer, msg)
	}
	if err != nil {
		failed = true
		return nil, err
	}
	if via != nil && from.session == nil {
		// A hello over a persistent connection opened a session: the
		// connection serves it from now on (pushes can go at once), and a
		// bind-persistent target's is linked to it.
		s.seenOnHello(ctx, via, items)
	}
	if via != nil {
		via.carry(items)
	}
	if answer {
		// An answer gets no reply: what core has to say back goes as a
		// message of its own, and what of it does not get across goes
		// again by itself.
		if len(items) == 0 {
			return nil, nil
		}
		sent, err := s.push(ctx, via, from, items)
		if err == nil {
			commits.went(ctx, items[:sent])
		} else {
			sent = 0
		}
		if sent < len(items) {
			// The tunnels' items that did not go go again (tunnels.go).
			s.tunnelsUnsent(from.session, items[sent:])
			s.retryPush(from.session.SessionID, false)
		}
		return nil, err
	}
	// Through a call, nothing to say is the sync call's 204. Over a
	// connection socket a request always gets its reply, empty or not, so
	// the minion knows its message arrived.
	if len(items) == 0 && via == nil {
		s.keepReply(ctx, msg.ID, nil, replyKeep)
		return nil, nil
	}
	reply := protocol.CoreMessage{V: protocol.MinionMessageV3, Re: msg.ID, Items: items}
	sealed, sent, err := s.writeMessage(ctx, from, sentUnder, reply)
	if err == nil && sent < len(items) && via == nil && sent > 0 {
		// Through a call, the rest waits for the minion's next message: a
		// poll brings it at once rather than on its schedule.
		if poll, pErr := pollItem(0); pErr == nil {
			withPoll := protocol.CoreMessage{V: protocol.MinionMessageV3, Re: msg.ID, Items: append(slices.Clip(items[:sent]), poll)}
			if again, n, wErr := s.writeMessage(ctx, from, sentUnder, withPoll); wErr == nil && n == len(withPoll.Items) {
				sealed = again
			}
		}
	}
	if err != nil {
		// Its items were taken: the reply is kept as core made it, and the
		// same message sent again gets it written then (a factory that did
		// not answer may by then).
		s.keepUnwritten(ctx, reply)
		sent = 0
	}
	if sent < len(items) {
		// The tunnels' items that did not go go again by themselves.
		s.tunnelsUnsent(from.session, items[sent:])
	}
	if via != nil && from.session != nil {
		// Over a socket, the tasks the reply does not carry are not on
		// their way over it (flights.go): the minion sends again when none
		// of it was written, and the rest of a part goes by itself.
		switch {
		case err != nil:
			via.unfly(from.session, items)
		case sent < len(items):
			via.unfly(from.session, items[sent:])
			s.retryPush(from.session.SessionID, false)
		}
	}
	if errors.Is(err, ErrCodec) {
		// Its factory did not write it: the exchange fails as an unopened
		// message does, and the minion sends again.
		s.logger.Info("minion reply not written", zap.String("id", id), zap.Error(err))
		return nil, ErrUnopened
	}
	if err == nil {
		commits.went(ctx, items[:sent])
		s.keepReply(ctx, msg.ID, sealed, keepFor(items[:sent]))
	}
	return sealed, err
}

// keepReply keeps the reply to the minion's message id (nil: none) for
// keep, when it is small enough: the message sent again gets it.
func (s *Service) keepReply(ctx context.Context, id, sealed []byte, keep time.Duration) {
	if len(sealed) > replyKeepMax {
		return
	}
	value := replyNone
	if sealed != nil {
		value = string(sealed)
	}
	if err := s.cache.Set(ctx, replyKeyPrefix+hex.EncodeToString(id), value, keep); err != nil {
		s.logger.Debug("minion message: keep its reply", zap.Error(err))
	}
}

// keepFor is how long the reply carrying items is kept: replyKeep, but
// replyKeepTunnels for one that carries a tunnel's bytes, which its
// offsets send again anyway: a busy tunnel's replies are not held ten
// minutes over. Sent again later, its message is a replay, as one whose
// reply was too large to keep.
func keepFor(items []cbor.RawMessage) time.Duration {
	for _, it := range items {
		if protocol.ItemType(it) == protocol.ItemTunnelData {
			return replyKeepTunnels
		}
	}
	return replyKeep
}

// keepUnwritten keeps the reply core made for a message whose reply it
// could not write (its factory's codec did not answer, or the reply did not
// fit): the message sent again gets it written then, rather than its items
// taken again (a hello under its build id would open a second session).
func (s *Service) keepUnwritten(ctx context.Context, reply protocol.CoreMessage) {
	plain, err := protocol.MarshalCBOR(reply)
	if err != nil || len(plain) > replyKeepMax {
		return
	}
	if err := s.cache.Set(ctx, unwrittenKeyPrefix+hex.EncodeToString(reply.Re), string(plain), replyKeep); err != nil {
		s.logger.Debug("minion message: keep its unwritten reply", zap.Error(err))
	}
}

// keptReply is the reply core gave the minion's message id, while it keeps
// it: kept false when it does not. One core made but could not write is
// written now, for from under id.
func (s *Service) keptReply(ctx context.Context, from *sender, id uuid.UUID, msgID []byte) ([]byte, bool, error) {
	// A miss reads as "": nothing kept.
	switch v, _ := s.cache.Get(ctx, replyKeyPrefix+hex.EncodeToString(msgID)); v {
	case "":
	case replyNone:
		return nil, true, nil
	default:
		return []byte(v), true, nil
	}
	unwritten, _ := s.cache.Get(ctx, unwrittenKeyPrefix+hex.EncodeToString(msgID))
	var reply protocol.CoreMessage
	if kept := unwritten != "" && protocol.UnmarshalCBOR([]byte(unwritten), &reply) == nil; !kept {
		return nil, false, nil
	}
	sealed, sent, err := s.writeMessage(ctx, from, id, reply)
	if err != nil {
		if errors.Is(err, ErrCodec) {
			err = ErrUnopened
		}
		return nil, true, err
	}
	s.keepReply(ctx, msgID, sealed, keepFor(reply.Items[:sent]))
	return sealed, true, nil
}

// forgetID lets go of a message id core took but failed to handle: the
// same message sent again is handled.
func (s *Service) forgetID(ctx context.Context, key string) {
	dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.cache.Del(dctx, key); err != nil {
		s.logger.Warn("minion message: let go of a message id it failed to handle", zap.Error(err))
	}
}

// seenOnHello records that via serves the session a hello_response among
// items names.
func (s *Service) seenOnHello(ctx context.Context, via *Conn, items []cbor.RawMessage) {
	for _, raw := range items {
		if protocol.ItemType(raw) != protocol.ItemHelloResponse {
			continue
		}
		var r protocol.HelloResponseItem
		if protocol.UnmarshalCBOR(raw, &r) != nil {
			return
		}
		sid, err := uuid.FromBytes(r.SID)
		if err != nil {
			return
		}
		session, err := s.sessions.FindBySessionID(ctx, sid)
		if err != nil {
			return
		}
		if old := via.ownerOf(); old != uuid.Nil && old != sid {
			// Its minion staged again over it: the connection is the new
			// session's, and no longer the one before's.
			s.conns.drop(old, via)
			via.disown(old)
			s.setConnected(ctx, old)
			s.publishSession(ctx, old)
		}
		s.seenOn(ctx, via, session)
		return
	}
}

// underBuild answers a message sent under a build id: one stage, or one
// hello that opens a session with the build's own keys.
func (s *Service) underBuild(ctx context.Context, from *sender, peer string, msg protocol.MinionMessage) ([]cbor.RawMessage, error) {
	if err := protocol.ValidateBuildMessage(msg.Items); err != nil {
		// Said: a minion that sends more is told only in an err item, which
		// it may not read for what it is.
		s.logger.Info("minion message under its build id refused", zap.String("build_id", from.build.BuildID.String()),
			zap.Int("items", len(msg.Items)), zap.Error(err))
		return errItem(protocol.ErrItemBadMessage, err.Error(), 0)
	}
	if protocol.ItemType(msg.Items[0]) == protocol.ItemHello {
		return s.openSession(ctx, from, peer, msg.Items[0])
	}
	b := from.build
	if !s.canStageForBuild(ctx, b) {
		s.logger.Info("minion stage refused: new sessions from build are turned off", zap.String("build_id", b.BuildID.String()))
		return nil, ErrUnopened
	}
	var stage protocol.StageItem
	if err := protocol.UnmarshalCBOR(msg.Items[0], &stage); err != nil {
		return errItem(protocol.ErrItemBadMessage, "the stage does not read", 0)
	}
	if len(stage.Corr) != 16 {
		return errItem(protocol.ErrItemBadMessage, "corr is 16 bytes", 0)
	}
	var fresh *protocol.BuildCrypto
	var sealed []byte
	if from.suiteIsFactorys() {
		// The stage's key is the suite's: its factory makes the keys and
		// wraps them for it (codecs.go). One that does not answer leaves
		// the stage unanswered; the minion stages again.
		crypto, wrapped, refused, err := s.stageKeys(ctx, from, stage.Key)
		switch {
		case refused:
			return errItem(protocol.ErrItemBadMessage, "the build's suite does not stage: say hello under the build id", 0)
		case err != nil:
			s.logger.Info("minion stage: no keys from its factory", zap.String("build_id", b.BuildID.String()), zap.Error(err))
			return nil, ErrUnopened
		}
		fresh, sealed = &crypto, wrapped
	} else {
		pub, err := protocol.ParseStageKey(stage.Key)
		if err != nil {
			return errItem(protocol.ErrItemBadMessage, err.Error(), 0)
		}
		if fresh, err = payloadcrypto.NewKeys(b.Crypto.Suite); err != nil {
			return nil, err
		}
		var material protocol.AES256CBCHMACSHA256Material
		if err := json.Unmarshal(fresh.Material, &material); err != nil {
			return nil, err
		}
		asCBOR, err := protocol.MarshalCBOR(material)
		if err != nil {
			return nil, err
		}
		if sealed, err = protocol.EncryptStageKeys(pub, asCBOR); err != nil {
			return nil, fmt.Errorf("encrypt the stage keys: %w", err)
		}
	}
	staging := &models.MinionStaging{
		TempID: uuid.New(), BuildID: b.BuildID, OperationID: b.OperationID, Crypto: *fresh, CreatedAt: s.now(),
	}
	if err := s.stagings.Insert(ctx, staging); err != nil {
		return nil, fmt.Errorf("store the staging: %w", err)
	}
	s.logger.Info("minion staged", zap.String("build_id", b.BuildID.String()),
		zap.String("temp_id", staging.TempID.String()), zap.String("operation_id", b.OperationID.String()))

	item, err := protocol.MarshalCBOR(protocol.StageResponseItem{
		T: protocol.ItemStageResponse, TID: staging.TempID[:], Keys: sealed, Corr: stage.Corr,
	})
	if err != nil {
		return nil, err
	}
	return []cbor.RawMessage{item}, nil
}

// underStaging answers a message sent under a temporary id: one hello,
// which opens a session with the keys the stage got.
func (s *Service) underStaging(ctx context.Context, from *sender, peer string, msg protocol.MinionMessage) ([]cbor.RawMessage, error) {
	if len(msg.Items) != 1 || protocol.ItemType(msg.Items[0]) != protocol.ItemHello {
		return errItem(protocol.ErrItemBadMessage, "under a temporary id the only item taken is one hello", 0)
	}
	return s.openSession(ctx, from, peer, msg.Items[0])
}

// openSession reads a hello and opens a session for it with the keys of the
// id it came under. A temporary id serves one hello: the first to begin
// opens a session, and for stagingAnswerFor after it a hello again under
// that id (its reply lost on the way) gets the same hello_response.
func (s *Service) openSession(ctx context.Context, from *sender, peer string, raw cbor.RawMessage) ([]cbor.RawMessage, error) {
	hello, err := readHello(raw)
	if err == nil {
		err = s.checkConns(ctx, "hello", hello.Connections)
	}
	if err != nil {
		return errItem(protocol.ErrItemBadMessage, err.Error(), 0)
	}
	if from.staging != nil {
		first, served, servedData, err := s.stagings.BeginHello(ctx, from.staging.TempID, s.now())
		switch {
		case repository.IsNotFound(err):
			return errItem(protocol.ErrItemBadMessage, "the temporary id is gone: stage again", 0)
		case err != nil:
			return nil, fmt.Errorf("begin the staging's hello: %w", err)
		case !first && served != nil:
			s.logger.Info("minion hello again under its temporary id: the session it opened",
				zap.String("temp_id", from.staging.TempID.String()), zap.String("session_id", served.String()))
			return helloResponse(*served, servedData)
		case !first:
			return errItem(protocol.ErrItemBadMessage, "the temporary id's hello is under way: say it again", 0)
		}
	}
	items, err := s.helloSession(ctx, from, peer, hello)
	if err != nil && from.staging != nil {
		// No session came of it: the hello sent again begins anew, rather
		// than being told for ten minutes that one is under way.
		if rErr := s.stagings.HelloFailed(context.WithoutCancel(ctx), from.staging.TempID); rErr != nil {
			s.logger.Warn("minion staging: let go of a failed hello", zap.String("temp_id", from.staging.TempID.String()), zap.Error(rErr))
		}
	}
	if err == nil && from.staging != nil {
		if sid, data, ok := helloResponseMeta(items); ok {
			if err := s.stagings.Served(ctx, from.staging.TempID, sid, data); err != nil {
				s.logger.Warn("minion staging: record the session its hello opened", zap.String("temp_id", from.staging.TempID.String()),
					zap.Error(err))
			}
		}
	}
	return items, err
}

// helloSession opens the session a hello asks for: the one it claims, when
// honoured, else a new one.
func (s *Service) helloSession(ctx context.Context, from *sender, peer string, hello protocol.HelloItem) ([]cbor.RawMessage, error) {
	if hello.SID != nil {
		items, claimed, err := s.claim(ctx, from, peer, hello)
		if err != nil || claimed {
			return items, err
		}
		// Not honoured: a new session, as without a claim.
	}
	return s.newSession(ctx, from, peer, hello, uuid.New(), false)
}

// helloResponseMeta returns the session id and optional data from a
// hello_response among items.
func helloResponseMeta(items []cbor.RawMessage) (uuid.UUID, []byte, bool) {
	for _, raw := range items {
		if protocol.ItemType(raw) != protocol.ItemHelloResponse {
			continue
		}
		var r protocol.HelloResponseItem
		if protocol.UnmarshalCBOR(raw, &r) != nil {
			return uuid.Nil, nil, false
		}
		sid, err := uuid.FromBytes(r.SID)
		return sid, r.Data, err == nil
	}
	return uuid.Nil, nil, false
}

// canStageForBuild reports whether b may stage or be dialed without an open
// session: true when b allows new sessions, or when b persists a session that
// is currently open in b's operation (so a rebooted holder can stage fresh
// keys and re-claim that existing session).
func (s *Service) canStageForBuild(ctx context.Context, b *models.Build) bool {
	if b.AllowNewSessions() {
		return true
	}
	if b.PersistedSessionID == nil {
		return false
	}
	sess, err := s.sessions.FindBySessionID(ctx, *b.PersistedSessionID)
	return err == nil && sess.OperationID == b.OperationID && !sess.Closed(s.now())
}

// newSession opens a session with id for a hello: a new one, or one its
// build reserved (persisted).
func (s *Service) newSession(ctx context.Context, from *sender, peer string, hello protocol.HelloItem, id uuid.UUID, persisted bool) ([]cbor.RawMessage, error) {
	b, now := from.build, s.now()
	if !b.AllowNewSessions() {
		s.logger.Info("minion session refused: new sessions from build are turned off", zap.String("build_id", b.BuildID.String()))
		return nil, ErrUnopened
	}
	// Until its first check-in a session is purged after the day's wait and
	// its tombstone's time.
	purge := now.Add(models.MinionSessionCheckInWindow + models.MinionSessionTombstone)
	session := &models.MinionSession{
		SessionID: id, OperationID: b.OperationID, BuildID: b.BuildID, BuildDescription: b.Description, Persisted: persisted,
		Description: b.Description, DescriptionSet: true,
		ModuleName: b.ModuleName, Target: b.Target, Platform: b.Platform, Staged: from.staging != nil,
		Crypto: from.crypto, Hello: models.MinionHelloFrom(hello), Address: models.DefaultAddress(hello.AddrStrings()),
		MaxTasks: models.MaxTasksOf(hello), MaxTasksSettable: b.MaxTasks != nil, CreatedAt: now, PurgeAt: &purge,
	}
	session.CopyBuild(b)
	if hello.Ops != nil {
		ops, cmds := s.resolveOps(ctx, session, b, *hello.Ops)
		session.MinionOps, session.MinionCommands, session.CommandsAt = ops, cmds, &now
	}
	if len(b.DefaultFeedbackIgnores) > 0 {
		session.FeedbackIgnores = make([]models.FeedbackIgnore, 0, len(b.DefaultFeedbackIgnores))
		for _, code := range b.DefaultFeedbackIgnores {
			session.FeedbackIgnores = append(session.FeedbackIgnores, models.FeedbackIgnore{
				ID:     uuid.New(),
				Code:   code,
				ByName: b.ModuleName + " (default)",
				At:     now,
			})
		}
		session.FeedbackIgnoresAt = &now
	}
	// The minion's own connections when its hello says them, else the
	// build's.
	own := s.ownConns(ctx, hello.Connections)
	place := helloPlace(hello, from, own)
	conn := connOf(b, own, place)
	session.Connections = own
	if own != nil {
		session.ConnectionsAt = &now
	}
	session.Conn, session.ConnKind, session.ConnCount = conn.Place, conn.Kind, len(connsOf(b, own))
	session.ConnMaxMessage = conn.MaxMessage
	session.Compression, session.Envelope, session.Codec = b.Compression, b.Envelope, b.Codec
	if peer != "" {
		session.PeerAddress = peer
		session.Peers = []models.MinionSessionPeer{{Address: peer, FirstSeen: now, LastSeen: now, Count: 1}}
	}
	if via, _ := s.pathOf(ctx, nil); len(via) > 0 {
		session.Via, session.ViaSince = via, &now
	}
	if hello.Sleep != nil {
		session.Sleep = models.SleepFrom(*hello.Sleep)
		if models.LateBySchedule(session.ConnKind) {
			late, lost := session.Sleep.LateAtFrom(now), session.Sleep.LostAtFrom(now)
			session.LateAt, session.LostAt = &late, &lost
		}
	}
	hookData, hookWarn, hookErr := s.runHelloHook(ctx, helloHookContext{
		event:       protocol.HelloHookEventOpen,
		operationID: b.OperationID,
		sessionID:   session.SessionID,
		buildID:     b.BuildID,
		moduleName:  b.ModuleName,
		target:      b.Target,
		platform:    b.Platform,
		staged:      session.Staged,
		peer:        peer,
		conn: protocol.FactoryHelloConn{
			Place:      conn.Place,
			Channel:    connChannelOf(b, own, conn.Place),
			Kind:       conn.Kind,
			MaxMessage: conn.MaxMessage,
		},
		envelope:   b.Envelope,
		codec:      b.Codec,
		hello:      hello,
		buildSnap:  factoryHelloBuildFromBuild(b),
		sidecars:   b.Sidecars,
		creator:    b.CreatedBy,
		pinnedInst: b.PinnedInstance,
		pinnedDev:  b.PinnedDev,
	})
	if hookErr != nil {
		return nil, fmt.Errorf("hello_hook: %w", hookErr)
	}
	var err error
	if session.Number, err = s.sessions.NextNumber(ctx, b.OperationID); err != nil {
		return nil, fmt.Errorf("number the session: %w", err)
	}
	if err := s.sessions.Insert(ctx, session); err != nil {
		return nil, fmt.Errorf("store the session: %w", err)
	}
	if hookWarn != "" {
		s.coreFeedback(ctx, session, protocol.FeedbackWarning, models.FeedbackCodeHelloHookFailed, hookWarn,
			"hello_hook_failed:open")
	}
	s.logger.Info("minion session opened", zap.Int64("number", session.Number), zap.String("session_id", session.SessionID.String()),
		zap.String("build_id", b.BuildID.String()), zap.Bool("staged", session.Staged),
		zap.String("host", hello.Host), zap.Uint64("pid", hello.PID))
	s.processIdentity(ctx, session, nil)
	s.ensureMachine(ctx, session)
	if s.timeline != nil {
		s.timeline.OnSessionOpened(ctx, session, connChannelOf(b, own, conn.Place))
		for _, hop := range session.Via {
			s.noteDelegateTraffic(ctx, hop.TaskID, session.SessionID, session.Number)
		}
	}
	s.bus.Publish(eventbus.NewMinionSessionCreatedEvent(sessionPayload(session)))
	return helloResponse(session.SessionID, hookData)
}

// claim gives a persisted session to the process whose hello claims it,
// when its build names that session and the session is open: the session
// takes the claim's keys, build and host, the earlier holder's keys are kept
// to tell it session_replaced, and the restart is recorded. claimed is false
// for a claim not honoured, which opens a new session instead.
func (s *Service) claim(ctx context.Context, from *sender, peer string, hello protocol.HelloItem) (items []cbor.RawMessage, claimed bool, err error) {
	b, now := from.build, s.now()
	sid := uuid.UUID(hello.SID)
	refuse := func(why string) ([]cbor.RawMessage, bool, error) {
		s.logger.Info("minion claim not honoured, a new session instead", zap.String("session_id", sid.String()),
			zap.String("build_id", b.BuildID.String()), zap.String("why", why))
		return nil, false, nil
	}
	if b.PersistedSessionID == nil || *b.PersistedSessionID != sid {
		return refuse("the build does not persist this session")
	}
	sess, err := s.sessions.FindBySessionID(ctx, sid)
	switch {
	case repository.IsNotFound(err):
		// Not a session yet: maybe reserved with a build, for this first
		// claim to open.
		return s.claimReserved(ctx, from, peer, hello, sid, refuse)
	case err != nil:
		return nil, false, fmt.Errorf("load the claimed session: %w", err)
	case sess.OperationID != b.OperationID:
		return refuse("the session is another operation's")
	case sess.Closed(now):
		return refuse("the session is closed")
	}
	// An operator's pick of address stays while the host still has it.
	address, picked := models.DefaultAddress(hello.AddrStrings()), false
	if sess.AddressPicked && slices.Contains(hello.AddrStrings(), sess.Address) {
		address, picked = sess.Address, true
	}
	// The new process's connections: the ones its hello says, else its
	// build's (docs: Sessions, Connections); the earlier process's go.
	own := s.ownConns(ctx, hello.Connections)
	count := len(connsOf(b, own))
	var hasMinionCmds bool
	var minionOps []int
	var minionCmds []string
	if hello.Ops != nil {
		hasMinionCmds = true
		minionOps, minionCmds = s.resolveOps(ctx, sess, b, *hello.Ops)
	}
	claimPlace := helloPlace(hello, from, own)
	var preClaimConn models.MinionSessionConn
	if claimPlace > 0 || sess.Conn > count {
		preClaimConn = connOf(b, own, claimPlace)
	} else {
		preClaimConn = models.MinionSessionConn{Place: sess.Conn, Kind: sess.ConnKind, MaxMessage: sess.ConnMaxMessage}
	}
	hookData, hookWarn, hookErr := s.runHelloHook(ctx, helloHookContext{
		event:       protocol.HelloHookEventClaim,
		operationID: b.OperationID,
		sessionID:   sid,
		buildID:     b.BuildID,
		moduleName:  b.ModuleName,
		target:      b.Target,
		platform:    b.Platform,
		staged:      from.staging != nil,
		peer:        peer,
		conn: protocol.FactoryHelloConn{
			Place:      preClaimConn.Place,
			Channel:    connChannelOf(b, own, preClaimConn.Place),
			Kind:       preClaimConn.Kind,
			MaxMessage: preClaimConn.MaxMessage,
		},
		envelope:   b.Envelope,
		codec:      b.Codec,
		hello:      hello,
		buildSnap:  factoryHelloBuildFromBuild(b),
		sidecars:   b.Sidecars,
		creator:    b.CreatedBy,
		pinnedInst: b.PinnedInstance,
		pinnedDev:  b.PinnedDev,
	})
	if hookErr != nil {
		return nil, false, fmt.Errorf("hello_hook: %w", hookErr)
	}
	err = s.sessions.Claim(ctx, sid, repository.MinionSessionClaim{
		At: now, BuildID: b.BuildID, BuildDescription: b.Description, ModuleName: b.ModuleName, Target: b.Target,
		Platform: b.Platform, Staged: from.staging != nil, Crypto: from.crypto, Hello: models.MinionHelloFrom(hello).KeepingRoundtrip(sess.Hello),
		Address: address, AddressPicked: picked, Sleep: sleepOf(hello), MaxTasks: models.MaxTasksOf(hello),
		MaxTasksSettable: b.MaxTasks != nil, Compression: b.Compression, Envelope: b.Envelope, Codec: b.Codec,
		Connections: own, ConnCount: count,
		SchemaID: b.SchemaID, SchemaVersion: b.SchemaVersion, FactoryVersion: b.FactoryVersion,
		Commands: slices.Clone(b.Commands), CommandLoader: b.CommandLoader,
		BuildValues: cloneBuildValues(b), ArtifactMetadata: claimArtifactMeta(b),
		BuildSidecars:  slices.Clone(b.Sidecars),
		PinnedInstance: b.PinnedInstance, PinnedDev: b.PinnedDev, BuildCreatedBy: b.CreatedBy,
		BuildConnections:  models.BuildConnections{Items: slices.Clone(b.Connections.Items)},
		HasMinionCommands: hasMinionCmds, MinionOps: minionOps, MinionCommands: minionCmds,
	})
	if repository.IsNotFound(err) {
		return refuse("the session closed meanwhile")
	}
	if err != nil {
		return nil, false, fmt.Errorf("claim the session: %w", err)
	}
	// The earlier holder's sockets no longer serve the session: what core
	// pushes goes to the new process (its keys), a reack first, and the
	// earlier one, speaking again, is told session_replaced.
	s.dropSessionConns(ctx, sid)
	// The connection the claim came through: the one it names, else the
	// one that carried it when only one fits; a place past the new
	// connections (the earlier process's) goes.
	c := helloPlace(hello, from, own)
	var claimedConn models.MinionSessionConn
	if c > 0 || sess.Conn > count {
		claimedConn = connOf(b, own, c)
		if err := s.sessions.SetConn(ctx, sid, claimedConn, nil); err != nil {
			return nil, false, fmt.Errorf("claim the session: %w", err)
		}
		sess.ConnKind = claimedConn.Kind
	} else {
		claimedConn = models.MinionSessionConn{Place: sess.Conn, Kind: sess.ConnKind, MaxMessage: sess.ConnMaxMessage}
	}
	// The claim's own message is the session's check-in, from where it came.
	claimCheckIn := s.withPath(ctx, checkIn(now, peer, sleepOf(hello), sleepOf(hello), sess.ConnKind), sess)
	if err := s.sessions.CheckIn(ctx, sid, claimCheckIn); err != nil {
		return nil, false, fmt.Errorf("check in: %w", err)
	}
	if s.timeline != nil {
		s.timeline.OnSessionClaimed(ctx, sess, b.BuildID, hello, sleepOf(hello), claimedConn, connChannelOf(b, own, claimedConn.Place), now)
		s.timeline.OnCheckIn(ctx, sess, claimCheckIn)
		for _, hop := range claimCheckIn.Via {
			s.noteDelegateTraffic(ctx, hop.TaskID, sess.SessionID, sess.Number)
		}
	}
	s.logger.Info("minion claimed its persisted session", zap.Int64("number", sess.Number), zap.String("session_id", sid.String()),
		zap.String("build_id", b.BuildID.String()), zap.String("host", hello.Host), zap.Uint64("pid", hello.PID))
	// The restart, told the operators: information on the session, once
	// for each (its number), before the update below carries its count.
	s.coreFeedback(ctx, sess, protocol.FeedbackInfo, models.FeedbackCodeRestart, restartMsg(sess.Hello, hello),
		fmt.Sprintf("restart:%d", sess.RestartCount+1))
	if machineIDChanged(sess.Hello, hello) {
		s.logger.Warn("minion claimed persisted session with different machine id",
			zap.Int64("number", sess.Number), zap.String("session_id", sid.String()),
			zap.String("was_machine_id", sess.Hello.MachineID), zap.String("now_machine_id", hello.MachineID()))
		s.coreFeedback(ctx, sess, protocol.FeedbackWarning, models.FeedbackCodeMachineIDChanged,
			machineIDChangedMsg(sess.Hello, hello, true),
			fmt.Sprintf("machine_id_changed:restart:%d", sess.RestartCount+1))
	}
	sess.CopyBuild(b)
	if hasMinionCmds {
		sess.MinionOps, sess.MinionCommands, sess.CommandsAt = minionOps, minionCmds, &now
	} else {
		sess.MinionOps, sess.MinionCommands, sess.CommandsAt = nil, nil, nil
	}
	s.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(sessionPayload(sess)))
	// A new process (or a re-stage after backstop): the tasks the earlier
	// runner held may be gone with it. Not a bind-call minion's: core holds
	// where its tasks stand, and its calls carry them on (resume).
	if sess.ConnKind != protocol.KindBindCall {
		reason := "a new process claimed its session"
		if sameProcess(sess.Hello, hello) {
			reason = "the minion re-staged and reclaimed its session"
		}
		s.askTasks(ctx, sid, reason)
	}
	// Its hello answers an operator's rehello (the claim forgot the ask).
	was := sess.Hello
	sess.Hello, sess.RehelloAt = models.MinionHelloFrom(hello).KeepingRoundtrip(was), nil
	s.ensureMachine(ctx, sess)
	s.rehelloAnswered(ctx, sess, was, true)
	if hookWarn != "" {
		s.coreFeedback(ctx, sess, protocol.FeedbackWarning, models.FeedbackCodeHelloHookFailed, hookWarn,
			fmt.Sprintf("hello_hook_failed:restart:%d", sess.RestartCount+1))
	}
	items, err = helloResponse(sid, hookData)
	return items, err == nil, err
}

// claimReserved opens the session a build reserved (a new persisted
// session), with the reserved id, at its minion's first claim. The
// reservation goes first, so of two claims racing on it one opens it.
func (s *Service) claimReserved(ctx context.Context, from *sender, peer string, hello protocol.HelloItem, sid uuid.UUID,
	refuse func(string) ([]cbor.RawMessage, bool, error)) ([]cbor.RawMessage, bool, error) {
	if s.reservations == nil {
		return refuse("no such session")
	}
	res, err := s.reservations.FindBySessionID(ctx, sid)
	switch {
	case repository.IsNotFound(err):
		return refuse("no such session")
	case err != nil:
		return nil, false, fmt.Errorf("load the reservation: %w", err)
	case res.OperationID != from.build.OperationID:
		return refuse("the session is another operation's")
	}
	if !from.build.AllowNewSessions() {
		s.logger.Info("minion session refused: new sessions from build are turned off", zap.String("build_id", from.build.BuildID.String()))
		return nil, false, ErrUnopened
	}
	if err := s.reservations.Delete(ctx, sid); err != nil {
		if repository.IsNotFound(err) {
			return refuse("another claim opened the session first")
		}
		return nil, false, fmt.Errorf("take the reservation: %w", err)
	}
	items, err := s.newSession(ctx, from, peer, hello, sid, true)
	if err != nil {
		// Opening failed (for example a required hello_hook failed): restore
		// the reservation if no session was stored, so the minion's retry can
		// still claim its reserved persisted session.
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, fErr := s.sessions.FindBySessionID(dctx, sid); repository.IsNotFound(fErr) {
			if rErr := s.reservations.Insert(dctx, res); rErr != nil {
				s.logger.Warn("minion reservation: restore after failed open", zap.String("session_id", sid.String()), zap.Error(rErr))
			}
		}
		return nil, false, err
	}
	return items, true, nil
}

// underSession answers a message sent under a session id, which came by p
// (via, the connection socket it came over). Any message is a check-in; a
// hello replaces what the session recorded (a rehello) and gets the same
// session id back; acks and results are taken; and the reply carries, after
// the answers to the message's items, what the outbox has for the minion: a
// get_tasks gets the tasks waiting (outbox.go).
func (s *Service) underSession(ctx context.Context, session *models.MinionSession, peer string, msg protocol.MinionMessage, via *Conn, p path) ([]cbor.RawMessage, error) {
	// A round trip: what core sends until the minion answers counts a try
	// again (commits.go).
	s.tries.heardFrom(session.SessionID, s.now())
	// A schedule the message says (a sleep_update, or a rehello's) takes
	// effect with this check-in: the last one that reads.
	var said *models.MinionSessionSleep
	for _, raw := range msg.Items {
		switch protocol.ItemType(raw) {
		case protocol.ItemSleepUpdate:
			if u, err := readSleepUpdate(raw); err == nil {
				said = models.SleepFrom(u.Sleep())
			}
		case protocol.ItemHello:
			if h, err := readHello(raw); err == nil && h.Sleep != nil {
				said = models.SleepFrom(*h.Sleep)
			}
		}
	}
	schedule := said
	if schedule == nil {
		schedule = session.Sleep
	}
	// Written at once when it changes anything but the time; a busy
	// session's every few seconds (checkin_writes.go).
	if c := s.withPath(ctx, checkIn(s.now(), peer, said, schedule, session.ConnKind), session); s.checkInWrites.due(session, &c) {
		if err := s.sessions.CheckIn(ctx, session.SessionID, c); err != nil {
			s.checkInWrites.forget(session.SessionID)
			return nil, fmt.Errorf("check in: %w", err)
		}
		if s.timeline != nil {
			s.timeline.OnCheckIn(ctx, session, c)
			for _, hop := range c.Via {
				s.noteDelegateTraffic(ctx, hop.TaskID, session.SessionID, session.Number)
			}
		}
	}
	var items []cbor.RawMessage
	var wantTasks bool
	var wantMax *uint64
	var pulls []pull
	var feedback []protocol.FeedbackItem
	// The streams whose chunks this reply answers (streams.go).
	answered := map[string]bool{}
	// The composite tasks a result in it ended a subtask, or the own op, of.
	var composed []uuid.UUID
	// What packed items that did not unpack are answered (packing.go):
	// the rooms counted once a message.
	var perr *packedErrs
	for i, raw := range msg.Items {
		var out []cbor.RawMessage
		var err error
		switch protocol.ItemType(raw) {
		case protocol.ItemHello:
			var hello protocol.HelloItem
			if hello, err = readHello(raw); err == nil {
				err = s.checkConns(ctx, "hello", hello.Connections)
			}
			if err != nil {
				out, err = errItem(protocol.ErrItemBadMessage, err.Error(), i)
				break
			}
			// Connections it says replace the ones the session kept; a
			// rehello without keeps them.
			replaced := false
			if len(hello.Connections) > 0 {
				own := s.ownConns(ctx, hello.Connections)
				if err = s.sessions.SetConnections(ctx, session.SessionID, own); err != nil {
					return nil, fmt.Errorf("rehello: %w", err)
				}
				session.Connections, session.ConnCount, replaced = own, len(own), true
			}
			if hello.Ops != nil {
				at := s.now()
				ops, cmds := s.resolveOps(ctx, session, nil, *hello.Ops)
				if err = s.sessions.SetCommands(ctx, session.SessionID, ops, cmds, at); err != nil {
					return nil, fmt.Errorf("rehello: %w", err)
				}
				session.MinionOps, session.MinionCommands, session.CommandsAt = ops, cmds, &at
				if s.bus != nil {
					s.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(sessionPayload(session)))
				}
			}
			// An operator's pick stays while the host still has it.
			address, picked := models.DefaultAddress(hello.AddrStrings()), false
			if session.AddressPicked && slices.Contains(hello.AddrStrings(), session.Address) {
				address, picked = session.Address, true
			}
			// A round trip it does not say keeps the last one said.
			was, kept := session.Hello, models.MinionHelloFrom(hello).KeepingRoundtrip(session.Hello)
			if err = s.sessions.SetHello(ctx, session.SessionID, kept, address, picked); err != nil {
				return nil, fmt.Errorf("rehello: %w", err)
			}
			session.Hello = kept
			if machineIDChanged(was, hello) {
				s.logger.Warn("minion reported different machine id on hello",
					zap.Int64("number", session.Number), zap.String("session_id", session.SessionID.String()),
					zap.String("was_machine_id", was.MachineID), zap.String("now_machine_id", hello.MachineID()))
				s.coreFeedback(ctx, session, protocol.FeedbackWarning, models.FeedbackCodeMachineIDChanged,
					machineIDChangedMsg(was, hello, false),
					fmt.Sprintf("machine_id_changed:msg:%x", msg.ID))
			}
			s.processIdentity(ctx, session, &was)
			s.ensureMachine(ctx, session)
			// The limit of tasks it says now (the operator's goes again
			// while it says another: the outbox).
			session.MaxTasks, session.MaxTasksSends = models.MaxTasksOf(hello), 0
			if err = s.sessions.SetMaxTasks(ctx, session.SessionID, session.MaxTasks); err != nil {
				return nil, fmt.Errorf("rehello: %w", err)
			}
			s.endMaxTasksCommands(ctx, session)
			// An operator's rehello, answered: the commands waiting end with
			// what it says.
			s.rehelloAnswered(ctx, session, was, false)
			// The connection it says hello through: the one it names, else
			// the one that carried it when only one of the build's fits (a
			// call's answer is its target's).
			c := connPlace(hello.Conn)
			if c == 0 && p != pathCall {
				c = s.carrierPlaceOf(ctx, session, via)
			}
			// A place past connections it says now is no longer one: not
			// said, until it says one.
			stale := replaced && c == 0 && session.Conn > len(session.Connections)
			if (c > 0 && (c != session.Conn || replaced)) || stale {
				conn := s.sessionConn(ctx, session, c)
				if err = s.sessions.SetConn(ctx, session.SessionID, conn, nil); err != nil {
					return nil, fmt.Errorf("rehello: %w", err)
				}
				if s.timeline != nil {
					s.timeline.OnConnChanged(ctx, session, conn, s.sessionConnChannel(ctx, session, c), nil, s.now())
				}
				session.Conn, session.ConnKind, session.ConnMaxMessage = c, conn.Kind, conn.MaxMessage
			}
			hookData, hookWarn, hookErr := s.runHelloHook(ctx, helloHookContext{
				event:       protocol.HelloHookEventRehello,
				operationID: session.OperationID,
				sessionID:   session.SessionID,
				buildID:     session.BuildID,
				moduleName:  session.ModuleName,
				target:      session.Target,
				platform:    session.Platform,
				staged:      session.Staged,
				peer:        peer,
				conn: protocol.FactoryHelloConn{
					Place:      session.Conn,
					Channel:    s.sessionConnChannel(ctx, session, session.Conn),
					Kind:       session.ConnKind,
					MaxMessage: session.ConnMaxMessage,
				},
				envelope:   session.Envelope,
				codec:      session.Codec,
				hello:      hello,
				buildSnap:  factoryHelloBuildFromSession(session),
				sidecars:   session.BuildSidecars,
				creator:    session.BuildCreatedBy,
				pinnedInst: session.PinnedInstance,
				pinnedDev:  session.PinnedDev,
			})
			if hookErr != nil {
				return nil, fmt.Errorf("rehello hello_hook: %w", hookErr)
			}
			if hookWarn != "" {
				s.coreFeedback(ctx, session, protocol.FeedbackWarning, models.FeedbackCodeHelloHookFailed, hookWarn,
					fmt.Sprintf("hello_hook_failed:msg:%x", msg.ID))
			}
			s.logger.Info("minion rehello", zap.String("session_id", session.SessionID.String()))
			out, err = helloResponse(session.SessionID, hookData)
		case protocol.ItemIdentity:
			out, err = s.takeIdentity(ctx, session, raw, i)
		case protocol.ItemSleepUpdate:
			// Taken with the check-in above; nothing to answer.
			if _, rErr := readSleepUpdate(raw); rErr != nil {
				out, err = errItem(protocol.ErrItemBadMessage, rErr.Error(), i)
			}
		case protocol.ItemConnectionUpdate:
			// The minion's connections again: they replace the session's;
			// the connection in use keeps its place. Nothing to answer.
			out, err = s.takeConnectionUpdate(ctx, session, raw, i)
		case protocol.ItemCommandUpdate:
			out, err = s.takeCommandUpdate(ctx, session, raw, i)
		case protocol.ItemConnUpdate:
			// Recorded; nothing to answer.
			u, rErr := readConnUpdate(raw)
			if rErr != nil {
				out, err = errItem(protocol.ErrItemBadMessage, rErr.Error(), i)
				break
			}
			to := connPlace(u.Conn)
			// A place past the minion's connections (its own, else the
			// build's) is refused: nothing is recorded.
			if session.ConnCount > 0 && to > session.ConnCount {
				out, err = errItem(protocol.ErrItemBadMessage, fmt.Sprintf("conn_update: conn %d is past the minion's %d connections", to, session.ConnCount), i)
				break
			}
			change := &models.MinionSessionConnChange{At: s.now(), From: session.Conn, To: to, Reason: u.Reason}
			conn := s.sessionConn(ctx, session, to)
			if err = s.sessions.SetConn(ctx, session.SessionID, conn, change); err != nil {
				return nil, fmt.Errorf("record a conn_update: %w", err)
			}
			if s.timeline != nil {
				s.timeline.OnConnChanged(ctx, session, conn, s.sessionConnChannel(ctx, session, to), change, change.At)
			}
			s.logger.Info("minion moved to another connection", zap.String("session_id", session.SessionID.String()),
				zap.Int("from", session.Conn), zap.Int("to", to), zap.String("reason", u.Reason))
			session.Conn, session.ConnKind, session.ConnMaxMessage = to, conn.Kind, conn.MaxMessage
		case protocol.ItemFeedback:
			// Kept after the loop, all of the message's at once.
			f, rErr := readFeedback(raw)
			if rErr != nil {
				out, err = errItem(protocol.ErrItemBadMessage, rErr.Error(), i)
				break
			}
			feedback = append(feedback, f)
		case protocol.ItemMaxTasks:
			// The minion's limit of tasks at once, in answer to core's or
			// its own: recorded, nothing to answer. Its get_tasks follow it.
			m, rErr := readMaxTasks(raw)
			if rErr != nil {
				out, err = errItem(protocol.ErrItemBadMessage, rErr.Error(), i)
				break
			}
			n := int(m.Max)
			if session.MaxTasks == nil || *session.MaxTasks != n {
				s.logger.Info("minion's max tasks", zap.String("session_id", session.SessionID.String()), zap.Int("max", n))
			}
			if err = s.sessions.SetMaxTasks(ctx, session.SessionID, &n); err != nil {
				return nil, fmt.Errorf("record a max_tasks: %w", err)
			}
			session.MaxTasks, session.MaxTasksSends = &n, 0
			s.endMaxTasksCommands(ctx, session)
		case protocol.ItemGetTasks:
			// Answered after the other items (tasks.go): an ack or a result
			// in the same message first stops those tasks being sent again.
			get, gErr := readGetTasks(raw)
			switch {
			case gErr != nil:
				out, err = errItem(protocol.ErrItemBadMessage, gErr.Error(), i)
			case wantTasks:
				out, err = errItem(protocol.ErrItemBadMessage, "one get_tasks per message", i)
			default:
				wantTasks, wantMax = true, get.Max
			}
		case protocol.ItemAck:
			if s.tasks == nil {
				out, err = errItem(protocol.ErrItemUnknownItem, "no tasks are taken", i)
				break
			}
			var pl *pull
			out, pl, err = s.takeAck(ctx, session, raw, i)
			if pl != nil {
				pulls = append(pulls, *pl)
				// Its answer is a chunk, or a stream's ack: no other ack.
				answered[string(pl.xfer)] = true
			}
		case protocol.ItemChunk:
			out, err = s.takeChunk(ctx, session, raw, i, answered, p == pathCall)
		case protocol.ItemResult:
			if s.tasks == nil {
				out, err = errItem(protocol.ErrItemUnknownItem, "no tasks are taken", i)
				break
			}
			// A call carries every resume the outbox has: the part's own
			// goes with it there.
			out, err = s.takeResult(ctx, session, raw, i, p != pathCall, &composed)
		case protocol.ItemErr:
			// The minion's word on an earlier item of core's (a cancel for a
			// task it no longer has): noted, not answered.
			var e protocol.ErrItem
			if protocol.UnmarshalCBOR(raw, &e) == nil {
				s.logger.Info("minion err", zap.String("session_id", session.SessionID.String()), zap.String("code", protocol.ErrCodeName(e.Code)), zap.String("msg", e.Msg))
				if e.Code == protocol.ErrItemUnknownTask && len(e.Task) == 16 {
					err = s.endUnknown(ctx, session, e)
				}
			}
		case protocol.ItemTunnel, protocol.ItemTunnelReply, protocol.ItemTunnelData, protocol.ItemTunnelAck, protocol.ItemTunnelClose,
			protocol.ItemTunnelDatagram, protocol.ItemTunnelListen, protocol.ItemTunnelCtl:
			// A tunnel from the minion opens a reverse port forward's
			// stream; miniontunnels closes one for any other task. A
			// tunnel_ctl carries a process's exit or an accept's caller.
			out, err = s.takeTunnel(ctx, session, raw, i)
		case protocol.ItemDelegate:
			// What a delegate carries for the minions it serves
			// (delegates.go).
			out, err = s.takeDelegate(ctx, session, raw, i)
		case protocol.ItemMedia:
			// A frame of a media stream: to its viewers and its recording.
			if s.media == nil {
				out, err = errItem(protocol.ErrItemUnknownItem, "no media streams are taken", i)
				break
			}
			out, err = s.takeMedia(ctx, session, raw, i)
		case protocol.ItemPacked:
			// One that did not unpack (Exchange took the rest in place).
			if perr == nil {
				perr = newPackedErrs(unpackEnvelope(session), msg.Items)
			}
			out, err = perr.at(i)
		default:
			out, err = errItem(protocol.ErrItemUnknownItem, "not taken under a session yet", i)
		}
		if err != nil {
			return nil, err
		}
		// An err about an item that said a ctx carries it back: a minion
		// that keeps nothing finds there what to end or clean up. Read only
		// when an err answers it: a chunk's whole data is not copied for it.
		items = append(items, echoCtxOf(out, i, func() []byte { return protocol.ItemCtx(raw) })...)
	}
	// The message's feedback: kept, its counts on the session, which the
	// update published below carries to the Sessions table.
	if _, err := s.takeFeedback(ctx, session, feedback, ""); err != nil {
		return nil, err
	}
	// A reverse-call message that brings ends of composite tasks' subtasks
	// and asks for tasks waits a moment for their factory's decisions: what
	// they queue goes in this reply, as a minion that sends a result takes
	// its next task in one round trip (docs: Task Outsourcing, Mechanics by
	// connection kind). Past the wait, the reply says come back soon.
	composePoll := false
	if _, delegated := delegatedOf(ctx); p == pathSync && wantTasks && len(composed) > 0 && s.composites != nil && !delegated {
		composePoll = !s.composites.Hold(ctx, composed, protocol.ComposeReplyHold)
	}
	if s.tasks != nil {
		// After the answers, what the outbox has (cancels whenever core has
		// them, tasks only when asked), in the room the answers leave.
		// The items the message has, and the chunks and poll to come.
		d := delivery{streams: true, answered: answered, room: roomFor(planLimit(session), items), count: len(items) + len(pulls) + 1}
		if p == pathSocket {
			// Over a socket: a task on its way over it does not go again in
			// the reply (flights.go).
			d.conn = via
		}
		if len(pulls) > 0 {
			// Tunnels leave uploads half the message.
			d.tunnelRoom = d.room / 2
		}
		if wantTasks {
			// Through a request (the sync call, a call's answer) get_tasks's
			// max bounds this message; over a socket it is a standing
			// allowance (Notify).
			d.tasks = models.MaxMinionTasksPerReply
			if wantMax != nil && *wantMax < uint64(d.tasks) {
				d.tasks = int(*wantMax)
			}
			if via != nil {
				via.setAllowance(session.SessionID, wantMax)
				var err error
				if d.tasks, err = s.room(ctx, session, wantMax); err != nil {
					return nil, err
				}
			}
		}
		// A call carries the resumes of every task under way: the page
		// keeps nothing, and core keeps its capped transfers' cap.
		d.resumes, d.paced = p == pathCall, p == pathCall
		o, err := s.outbox(ctx, session, d)
		if err != nil {
			return nil, err
		}
		o.composePolls = composePoll || (p == pathSync && ((s.composites != nil && s.composites.Deciding(session.SessionID)) ||
			(s.processing != nil && s.processing.Deciding(session.SessionID))))
		items = append(items, o.items...)
		left := d.room - o.used
		if within, ok := o.pollWithin(); p == pathSync && ok {
			// A stream of its may go on any moment, or a tunnel's: a
			// minion that polls comes back soon rather than on its
			// schedule.
			poll, err := pollItem(within)
			if err != nil {
				return nil, err
			}
			items = append(items, poll)
			left -= len(poll) + itemOverhead
		}
		// Chunks last: in the room the rest leaves.
		if len(pulls) > 0 {
			chunks, err := s.serveUploads(ctx, session, pulls, left, p == pathCall)
			if err != nil {
				return nil, err
			}
			items = append(items, chunks...)
		}
	}
	s.checkIns.tell(sessionPayload(session))
	return items, nil
}

// readConnUpdate reads and checks a conn_update.
func readMaxTasks(raw cbor.RawMessage) (protocol.MaxTasksItem, error) {
	var m protocol.MaxTasksItem
	if err := protocol.UnmarshalCBOR(raw, &m); err != nil {
		return m, errors.New("the max_tasks does not read")
	}
	return m, m.Validate()
}

// takeConnectionUpdate replaces session's connections with a
// connection_update's: refused (bad_message, nothing kept) when the list
// does not pass or is too short for the connection in use; the one in use
// takes its new details, and no move is recorded.
func (s *Service) takeConnectionUpdate(ctx context.Context, session *models.MinionSession, raw cbor.RawMessage, i int) ([]cbor.RawMessage, error) {
	var u protocol.ConnectionUpdateItem
	if err := protocol.UnmarshalCBOR(raw, &u); err != nil {
		return errItem(protocol.ErrItemBadMessage, "the connection_update does not read", i)
	}
	err := u.Validate()
	if err == nil && len(u.Connections) > helloConnsMax {
		err = fmt.Errorf("connection_update: %d connections at most", helloConnsMax)
	}
	if err == nil {
		err = s.checkConns(ctx, "connection_update", u.Connections)
	}
	// A connection taken out (removed, its place before): the place in use,
	// after it, is one less: the same connection, no move.
	place := session.Conn
	if err == nil && u.Removed > 0 {
		r := int(u.Removed) //nolint:gosec // within the list before (Validate)
		if r == session.Conn {
			err = fmt.Errorf("connection_update: removed %d is the connection in use: switch first", r)
		}
		if place > r {
			place--
		}
	}
	if err == nil && place > len(u.Connections) {
		err = fmt.Errorf("connection_update: the connection in use, %d, is past its %d connections: say the move first",
			place, len(u.Connections))
	}
	if err != nil {
		return errItem(protocol.ErrItemBadMessage, err.Error(), i)
	}
	own := s.ownConns(ctx, u.Connections)
	if err := s.sessions.SetConnections(ctx, session.SessionID, own); err != nil {
		return nil, fmt.Errorf("record a connection_update: %w", err)
	}
	session.Connections, session.ConnCount = own, len(own)
	if place > 0 {
		conn := connOf(nil, own, place)
		if err := s.sessions.SetConn(ctx, session.SessionID, conn, nil); err != nil {
			return nil, fmt.Errorf("record a connection_update: %w", err)
		}
		session.Conn, session.ConnKind, session.ConnMaxMessage = place, conn.Kind, conn.MaxMessage
	}
	s.logger.Info("minion connections refreshed", zap.String("session_id", session.SessionID.String()), zap.Int("connections", len(own)))
	return nil, nil
}

func readConnUpdate(raw cbor.RawMessage) (protocol.ConnUpdateItem, error) {
	var u protocol.ConnUpdateItem
	if err := protocol.UnmarshalCBOR(raw, &u); err != nil {
		return u, errors.New("the conn_update does not read")
	}
	return u, u.Validate()
}

// connEntry is one of a minion's connections as core matches messages to
// it: a build's, or one its hello said.
type connEntry struct {
	kind, module string
	maxMessage   int
}

// connsOf are a minion's connections: own, the ones its hello said, when
// there are any, else b's (nil: the build is gone, none).
func connsOf(b *models.Build, own []models.MinionSessionConnSpec) []connEntry {
	if own != nil {
		out := make([]connEntry, len(own))
		for i, c := range own {
			out[i] = connEntry{kind: c.Kind, module: c.Channel, maxMessage: c.MaxMessage}
		}
		return out
	}
	if b == nil {
		return nil
	}
	out := make([]connEntry, len(b.Connections.Items))
	for i := range b.Connections.Items {
		bc := &b.Connections.Items[i]
		out[i] = connEntry{kind: bc.ConnectionKind(), module: bc.Endpoint.Channel.ModuleName, maxMessage: bc.MaxMessage}
	}
	return out
}

// connOf is the connection at place in the minion's connections (connsOf):
// its kind, empty when there is no such one.
func connOf(b *models.Build, own []models.MinionSessionConnSpec, place int) models.MinionSessionConn {
	c := models.MinionSessionConn{Place: place}
	if conns := connsOf(b, own); place >= 1 && place <= len(conns) {
		e := conns[place-1]
		c.Kind, c.MaxMessage = e.kind, e.maxMessage
	}
	return c
}

func connChannelOf(b *models.Build, own []models.MinionSessionConnSpec, place int) string {
	if conns := connsOf(b, own); place >= 1 && place <= len(conns) {
		return conns[place-1].module
	}
	return ""
}

func (s *Service) sessionConnChannel(ctx context.Context, session *models.MinionSession, place int) string {
	if place < 1 {
		return ""
	}
	if session.Connections != nil {
		return connChannelOf(nil, session.Connections, place)
	}
	if b := session.AsBuild(); b != nil {
		return connChannelOf(b, nil, place)
	}
	b, err := s.builds.FindByBuildID(ctx, session.BuildID)
	if err != nil || b == nil {
		return ""
	}
	return connChannelOf(b, nil, place)
}

// helloPlace is the connection a hello came through: the one it names,
// else, with connections of its own, the one of them the carrier fits,
// else the build's from found (from.place).
func helloPlace(hello protocol.HelloItem, from *sender, own []models.MinionSessionConnSpec) int {
	if c := connPlace(hello.Conn); c > 0 {
		return c
	}
	if own != nil {
		return carrierPlace(nil, own, from.carrier, from.module)
	}
	return from.place
}

// ownConns are a minion's own connections (a hello's or a
// connection_update's) as core keeps them, their params named by the
// channel's fields (a param its schema does not number keeps its number);
// nil for none.
func (s *Service) ownConns(ctx context.Context, conns []protocol.HelloConnection) []models.MinionSessionConnSpec {
	own := models.ConnSpecsOf(conns)
	if s.channels == nil {
		return own
	}
	for i := range own {
		schema, err := s.channels.Schema(ctx, own[i].Channel)
		if err != nil || schema == nil || len(own[i].Params) == 0 {
			continue
		}
		keys := map[string]string{}
		for _, f := range schema.Kinds[own[i].Kind].Fields {
			if f.Num != 0 {
				keys[strconv.Itoa(f.Num)] = f.Key
			}
		}
		named := make(map[string]any, len(own[i].Params))
		for k, v := range own[i].Params {
			if key, ok := keys[k]; ok {
				k = key
			}
			named[k] = v
		}
		own[i].Params = named
	}
	return own
}

// checkConns refuses a minion's own connections (what: "hello" or
// "connection_update") that name a channel core does not know, or a kind
// that channel does not carry. Without the channels' schemas only their
// shape is checked (Validate).
func (s *Service) checkConns(ctx context.Context, what string, conns []protocol.HelloConnection) error {
	if s.channels == nil {
		return nil
	}
	for i, c := range conns {
		schema, err := s.channels.Schema(ctx, c.Channel)
		if err != nil || schema == nil {
			return fmt.Errorf("%s: connection %d: channel %q is not one core knows", what, i+1, c.Channel)
		}
		if _, ok := schema.Kinds[c.Kind]; !ok {
			return fmt.Errorf("%s: connection %d: channel %q does not carry %s", what, i+1, c.Channel, c.Kind)
		}
	}
	return nil
}

// sessionConn is the session's connection at place, from its own connections,
// its snapshotted build connections, or its build; a build that cannot be read
// leaves its kind and name empty.
func (s *Service) sessionConn(ctx context.Context, session *models.MinionSession, place int) models.MinionSessionConn {
	if session.Connections != nil {
		return connOf(nil, session.Connections, place)
	}
	if b := session.AsBuild(); b != nil {
		return connOf(b, nil, place)
	}
	b, err := s.builds.FindByBuildID(ctx, session.BuildID)
	if err != nil {
		if !repository.IsNotFound(err) {
			s.logger.Warn("read the session's build for its connection", zap.String("session_id", session.SessionID.String()), zap.Error(err))
		}
		return connOf(nil, nil, place)
	}
	return connOf(b, nil, place)
}

// carrierKind is the kind of connection a message came through: a socket's,
// else the sync call's.
func carrierKind(via *Conn) string {
	if via != nil {
		return via.Kind
	}
	return protocol.KindReverseCall
}

// carrierPlace is the connection a message of b's minion came through,
// among its connections (connsOf: own, else b's), as far as core can tell
// without the minion saying: its only connection, else its only one of
// kind through the channel module ("": any); 0 when none or more fit, and
// the minion has to say.
func carrierPlace(b *models.Build, own []models.MinionSessionConnSpec, kind, module string) int {
	items := connsOf(b, own)
	if len(items) == 1 {
		return 1
	}
	place := 0
	for i, c := range items {
		if c.kind != kind || (module != "" && c.module != module) {
			continue
		}
		if place != 0 {
			return 0
		}
		place = i + 1
	}
	return place
}

// carrierPlaceOf is carrierPlace for a message of session's minion that
// came over via, or through the sync call.
func (s *Service) carrierPlaceOf(ctx context.Context, session *models.MinionSession, via *Conn) int {
	if session.Connections != nil {
		return carrierPlace(nil, session.Connections, carrierKind(via), ChannelOf(ctx))
	}
	if via != nil && via.placeOf() > 0 {
		return via.placeOf()
	}
	if b := session.AsBuild(); b != nil {
		return carrierPlace(b, nil, carrierKind(via), ChannelOf(ctx))
	}
	b, err := s.builds.FindByBuildID(ctx, session.BuildID)
	if err != nil {
		return 0
	}
	return carrierPlace(b, nil, carrierKind(via), ChannelOf(ctx))
}

// connPlace is a connection's place as core keeps it: 0 (not said) for one
// past any build's connections.
func connPlace(n uint64) int {
	if n > math.MaxInt32 {
		return 0
	}
	return int(n)
}

// readSleepUpdate reads and checks a sleep_update.
func readSleepUpdate(raw cbor.RawMessage) (protocol.SleepUpdateItem, error) {
	var u protocol.SleepUpdateItem
	if err := protocol.UnmarshalCBOR(raw, &u); err != nil {
		return u, errors.New("the sleep_update does not read")
	}
	return u, u.Sleep().Validate()
}

// sleepOf is the schedule a hello says; nil for none.
func sleepOf(h protocol.HelloItem) *models.MinionSessionSleep {
	if h.Sleep == nil {
		return nil
	}
	return models.SleepFrom(*h.Sleep)
}

// checkIn is a check-in at now from peer: said is a schedule the message
// says (nil for none), schedule the one in force, from which the session
// turns late, kind the kind of the connection the minion uses: on one that
// says whether the minion is there (bind-persistent) it is never late by a
// schedule (models.LateBySchedule).
func checkIn(now time.Time, peer string, said, schedule *models.MinionSessionSleep, kind string) repository.MinionSessionCheckIn {
	c := repository.MinionSessionCheckIn{At: now, Peer: peer, Sleep: said}
	switch {
	case !models.LateBySchedule(kind):
		c.Untimed = true
	case schedule == nil && kind == protocol.KindBindCall:
		// A page that says no schedule is called when there is something
		// for it: its silence says nothing.
	case schedule == nil:
		// A minion that says no schedule is taken to keep a day's.
		late, lost := models.DefaultSessionSleep.LateAtFrom(now), models.DefaultSessionSleep.LostAtFrom(now)
		c.LateAt, c.LostAt = &late, &lost
	default:
		late, lost := schedule.LateAtFrom(now), schedule.LostAtFrom(now)
		c.LateAt, c.LostAt = &late, &lost
	}
	return c
}

// echoCtx gives each err in out about item i the ctx that item said, when
// it said one and the err has none.
func echoCtx(out []cbor.RawMessage, i int, ctx []byte) []cbor.RawMessage {
	return echoCtxOf(out, i, func() []byte { return ctx })
}

// echoCtxOf is echoCtx with the item's ctx read by itemCtx, once, only when
// an err about the item is there.
func echoCtxOf(out []cbor.RawMessage, i int, itemCtx func() []byte) []cbor.RawMessage {
	var ctx []byte
	read := false
	for j, raw := range out {
		if protocol.ItemType(raw) != protocol.ItemErr {
			continue
		}
		var e protocol.ErrItem
		if protocol.UnmarshalCBOR(raw, &e) != nil || e.Item == nil || *e.Item != i || e.Ctx != nil {
			continue
		}
		if !read {
			ctx, read = itemCtx(), true
		}
		if ctx == nil {
			return out
		}
		e.Ctx = ctx
		if b, err := protocol.MarshalCBOR(e); err == nil {
			out[j] = b
		}
	}
	return out
}

// Limits of a hello core keeps (docs: Sessions, Hello): what it says is
// kept on the session, read with every message of its minion. Far past
// any host's, they keep a minion from making that read large.
const (
	helloTextMax  = 4 << 10
	helloXMax     = 64 << 10
	helloAddrsMax = 1024
	helloConnsMax = 256
)

// readHello reads and checks a hello.
func readHello(raw cbor.RawMessage) (protocol.HelloItem, error) {
	var hello protocol.HelloItem
	if err := protocol.UnmarshalCBOR(raw, &hello); err != nil {
		return hello, errors.New("the hello does not read")
	}
	if err := hello.Validate(); err != nil {
		return hello, err
	}
	for name, v := range map[string]string{"host": hello.Host, "user": hello.User, "domain": hello.Domain, "proc": hello.Proc,
		"version": hello.Version, "os": hello.OS, "arch": hello.Arch, "machine id": hello.MachineValue} {
		if len(v) > helloTextMax {
			return hello, fmt.Errorf("hello: %s is %d bytes at most", name, helloTextMax)
		}
	}
	switch {
	case len(hello.Addrs) > helloAddrsMax:
		return hello, fmt.Errorf("hello: %d addresses at most", helloAddrsMax)
	case len(hello.Connections) > helloConnsMax:
		return hello, fmt.Errorf("hello: %d connections at most", helloConnsMax)
	}
	if len(hello.X) > 0 {
		if x, err := protocol.MarshalCBOR(hello.X); err != nil || len(x) > helloXMax {
			return hello, fmt.Errorf("hello: x is %d bytes at most", helloXMax)
		}
	}
	return hello, nil
}

func helloResponse(sid uuid.UUID, data []byte) ([]cbor.RawMessage, error) {
	item, err := protocol.MarshalCBOR(protocol.HelloResponseItem{T: protocol.ItemHelloResponse, SID: sid[:], Data: data})
	if err != nil {
		return nil, err
	}
	return []cbor.RawMessage{item}, nil
}

func sessionPayload(s *models.MinionSession) eventbus.MinionSessionEventPayload {
	return eventbus.MinionSessionEventPayload{SessionID: s.SessionID.String(), OperationID: s.OperationID.String()}
}

// sender finds who id names: a session, a staging or a build, with a suite
// core implements, or ErrUnopened. A staging whose build was deleted does
// not open: a deleted build's minions open no new sessions.
func (s *Service) sender(ctx context.Context, id uuid.UUID) (*sender, error) {
	from := &sender{}
	find := s.sessions.FindBySessionID
	if m, ok := s.sessions.(sessionsForMessages); ok {
		find = m.FindForMessage
	}
	session, err := find(ctx, id)
	switch {
	case err == nil:
		from.session, from.crypto = session, session.Crypto
		from.setCodec(session.Envelope, session.ModuleName, session.Codec, session.BuildID)
		return from, from.readKeys()
	case !repository.IsNotFound(err):
		return nil, fmt.Errorf("load session: %w", err)
	}
	staging, err := s.stagings.FindByTempID(ctx, id)
	switch {
	case err == nil && staging.HelloAt != nil && s.now().Sub(*staging.HelloAt) > stagingAnswerFor:
		// Its hello came and went: the temporary id no longer opens.
	case err == nil:
		from.staging, from.crypto = staging, staging.Crypto
		id = staging.BuildID
	case !repository.IsNotFound(err):
		return nil, fmt.Errorf("load staging: %w", err)
	}
	b, err := s.builds.FindByBuildID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			s.logger.Info("minion message under an unknown id", zap.String("id", id.String()))
			return nil, ErrUnopened
		}
		return nil, fmt.Errorf("load build: %w", err)
	}
	from.build = b
	if from.staging == nil {
		if b.Crypto == nil {
			return nil, ErrUnopened
		}
		from.crypto = *b.Crypto
	}
	from.setCodec(b.Envelope, b.ModuleName, b.Codec, b.BuildID)
	return from, from.readKeys()
}

// sessionsForMessages is a session repository that reads a session without
// what handling a message never reads (repository FindForMessage).
type sessionsForMessages interface {
	FindForMessage(ctx context.Context, sessionID uuid.UUID) (*models.MinionSession, error)
}

// openReplaced opens a frame under a session with the keys earlier holders
// had (not older than a tombstone), and makes those the sender's keys.
func (s *Service) openReplaced(from *sender, id uuid.UUID, frame []byte) ([]byte, error) {
	for _, rk := range from.session.ReplacedKeys {
		if s.now().Sub(rk.At) > models.MinionSessionTombstone || rk.Crypto.Suite != protocol.CryptoAES256CBCHMACSHA256 {
			continue
		}
		var keys protocol.AES256CBCHMACSHA256Material
		if json.Unmarshal(rk.Crypto.Material, &keys) != nil {
			continue
		}
		if plain, err := protocol.OpenFrame(keys, id, protocol.FrameMinionToCore, frame); err == nil {
			from.keys, from.replaced = keys, true
			return plain, nil
		}
	}
	return nil, protocol.ErrFrame
}

// readKeys reads the sender's key material: a factory's own suite's, as
// bytes the factory takes; else core's, and a suite core does not
// implement does not open.
func (f *sender) readKeys() error {
	if f.suiteIsFactorys() {
		m, err := factoryMaterial(f.crypto)
		if err != nil {
			return ErrUnopened
		}
		f.material = m
		return nil
	}
	if f.crypto.Suite != protocol.CryptoAES256CBCHMACSHA256 {
		return ErrUnopened
	}
	if err := json.Unmarshal(f.crypto.Material, &f.keys); err != nil {
		return fmt.Errorf("read the keys: %w", err)
	}
	return nil
}

// errMessage is a reply's one err item about the whole message. The
// session's ends (session_closed, session_replaced) say their code alone:
// a minion acts on it, and nobody reads the text on its way.
func errMessage(code int, msg string) ([]cbor.RawMessage, error) {
	data, err := protocol.MarshalCBOR(protocol.ErrItem{T: protocol.ItemErr, Code: code, Msg: msg})
	if err != nil {
		return nil, err
	}
	return []cbor.RawMessage{data}, nil
}

// errItem is a reply's one err item.
func errItem(code int, msg string, item int) ([]cbor.RawMessage, error) {
	data, err := protocol.MarshalCBOR(protocol.ErrItem{T: protocol.ItemErr, Code: code, Msg: msg, Item: &item})
	if err != nil {
		return nil, err
	}
	return []cbor.RawMessage{data}, nil
}
