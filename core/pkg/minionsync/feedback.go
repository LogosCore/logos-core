package minionsync

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Feedback (docs: contracts/minion-messages/sessions, Feedback): a minion's
// warnings, errors and information, kept with its session
// (models.MinionFeedback), counted unread on the session but those the
// session's ignore rules match (marked ignored as they come), which are
// counted on their task alone, and move the session's FeedbackAt as the
// rest do, so the views read them. Nothing answers it: the message that
// carried it went, and one sent again adds nothing (one entry per the
// minion's id). Core says things of a session itself the same way
// (coreFeedback: a restart).

// WithFeedback keeps minions' feedback; without it a feedback item is
// taken and dropped.
func (s *Service) WithFeedback(feedback repository.IMinionFeedbackRepository) *Service {
	s.feedback = feedback
	return s
}

// readFeedback reads and checks a feedback item.
func readFeedback(raw cbor.RawMessage) (protocol.FeedbackItem, error) {
	var f protocol.FeedbackItem
	if err := protocol.UnmarshalCBOR(raw, &f); err != nil {
		return f, errors.New("the feedback does not read")
	}
	return f, f.Validate()
}

// coreFeedback keeps what core says of a session itself
// (models.FeedbackFromCore) as a minion's feedback is kept: counted unread,
// ignored by the session's rules. key names the event ("restart:3"): said
// again, it adds nothing. A failure is logged: what it is about goes on.
func (s *Service) coreFeedback(ctx context.Context, session *models.MinionSession, level int, code, msg, key string) {
	item := protocol.FeedbackItem{T: protocol.ItemFeedback, ID: []byte("core:" + key), Level: level, Code: code, Msg: msg}
	if _, err := s.takeFeedback(ctx, session, []protocol.FeedbackItem{item}, models.FeedbackFromCore); err != nil {
		s.logger.Warn("core's feedback on a session", zap.String("session_id", session.SessionID.String()), zap.String("code", code),
			zap.Error(err))
	}
}

// takeFeedback keeps a message's feedback under its session (source: ""
// for the minion's, models.FeedbackFromCore for core's own): the entries
// new to it counted unread, the session's oldest beyond MaxSessionFeedback
// let go. It reports whether any was new.
func (s *Service) takeFeedback(ctx context.Context, session *models.MinionSession, items []protocol.FeedbackItem, source string) (bool, error) {
	if s.feedback == nil || len(items) == 0 {
		return false, nil
	}
	now := s.now()
	// The session's ignore rules: the message's session was read without
	// them (FindForMessage).
	rules, err := s.sessions.FeedbackIgnores(ctx, session.SessionID)
	if err != nil {
		return false, fmt.Errorf("read the feedback's ignore rules: %w", err)
	}
	errs, warns, infos, ignored := 0, 0, 0, 0
	// The new ones about each task: counted on it too.
	type tally struct{ errs, warns, infos, ignored int }
	byTask := map[uuid.UUID]tally{}
	for _, f := range items {
		e := &models.MinionFeedback{FeedbackID: uuid.New(), OperationID: session.OperationID, SessionID: session.SessionID,
			MinionID: f.ID, Source: source, Level: protocol.FeedbackLevelName(f.Level), Msg: f.Msg, Code: f.Code,
			Count:      max(int(min(f.Count, 1<<31)), 1),
			ReceivedAt: now, Ignored: models.FeedbackIgnored(rules, f.Code, f.Msg)}
		if len(f.Task) == 16 {
			id, _ := uuid.FromBytes(f.Task)
			e.Task = &id
		}
		if f.At > 0 {
			at := time.Unix(int64(min(f.At, 1<<62)), 0).UTC()
			e.At = &at
		}
		added, err := s.feedback.Add(ctx, e)
		if err != nil {
			return false, fmt.Errorf("keep feedback: %w", err)
		}
		if !added {
			continue
		}
		var about tally
		switch {
		case e.Ignored:
			ignored++
			about.ignored++
		case e.Level == models.FeedbackError:
			errs++
			about.errs++
		case e.Level == models.FeedbackInfo:
			infos++
			about.infos++
		default:
			warns++
			about.warns++
		}
		if e.Task != nil {
			n := byTask[*e.Task]
			byTask[*e.Task] = tally{n.errs + about.errs, n.warns + about.warns, n.infos + about.infos, n.ignored + about.ignored}
		}
		s.logger.Info("minion feedback", zap.String("session_id", session.SessionID.String()), zap.String("level", e.Level),
			zap.String("code", e.Code), zap.String("msg", e.Msg), zap.Bool("ignored", e.Ignored), zap.String("source", e.Source))
	}
	if errs+warns+infos+ignored == 0 {
		return false, nil
	}
	// Ignored entries alone: no count moves, FeedbackAt does.
	if err := s.sessions.AddFeedback(ctx, session.SessionID, errs, warns, infos, now); err != nil {
		return false, fmt.Errorf("count feedback: %w", err)
	}
	session.FeedbackErrors += errs
	session.FeedbackWarnings += warns
	session.FeedbackInfos += infos
	session.FeedbackAt = &now
	if err := s.feedback.Trim(ctx, session.SessionID, models.MaxSessionFeedback); err != nil {
		s.logger.Warn("trim feedback", zap.String("session_id", session.SessionID.String()), zap.Error(err))
	}
	// Its tasks' counts, which their lists show: a task that is not the
	// session's has none, and one lost leaves the task unmarked, its
	// feedback kept (the minion's id makes a resend add nothing).
	for id, n := range byTask {
		if s.tasks == nil {
			break
		}
		task, err := s.tasks.AddFeedback(ctx, session.SessionID, id, n.errs, n.warns, n.infos, n.ignored)
		if repository.IsNotFound(err) {
			continue
		}
		if err != nil {
			s.logger.Warn("count a task's feedback", zap.String("task_id", id.String()), zap.Error(err))
			continue
		}
		s.publishTask(task)
	}
	return true, nil
}

// sameProcess reports whether a claiming hello comes from the same host
// process that already held the session (e.g. after a 24h backstop re-stage).
func sameProcess(was models.MinionHello, now protocol.HelloItem) bool {
	if now.PID == 0 || now.PID != was.PID || now.Host != was.Host {
		return false
	}
	if nowMid := now.MachineID(); was.MachineID != "" && nowMid != "" && was.MachineID != nowMid {
		return false
	}
	return true
}

// restartMsg says a restart: the process that claimed the session, and the
// one it took over from (or a re-stage when the same process reclaimed it).
func restartMsg(was models.MinionHello, now protocol.HelloItem) string {
	process := func(pid uint64, host string) string {
		if host == "" {
			return fmt.Sprintf("process %d", pid)
		}
		return fmt.Sprintf("process %d on %s", pid, host)
	}
	if sameProcess(was, now) {
		return fmt.Sprintf("The minion re-staged and reclaimed the session (%s).", process(now.PID, now.Host))
	}
	return fmt.Sprintf("The minion restarted: %s took over the session from %s.", process(now.PID, now.Host), process(was.PID, was.Host))
}

var ephemeralMachinePrefix = protocol.MachineSourceName(protocol.MachineEphemeral) + ":"

// machineIDChanged reports whether a minion's reported machine_id changed
// between two stable (non-empty, non-ephemeral) machine IDs.
func machineIDChanged(was models.MinionHello, now protocol.HelloItem) bool {
	nowMid := now.MachineID()
	if was.MachineID == "" || nowMid == "" || was.MachineID == nowMid {
		return false
	}
	if strings.HasPrefix(was.MachineID, ephemeralMachinePrefix) || strings.HasPrefix(nowMid, ephemeralMachinePrefix) {
		return false
	}
	return true
}

// machineIDChangedMsg explains a session whose reported machine_id changed
// between hellos (e.g. session persisted state copied to another machine, or
// VM cloned / machine ID regenerated).
func machineIDChangedMsg(was models.MinionHello, now protocol.HelloItem, onClaim bool) string {
	nowMid := now.MachineID()
	if onClaim {
		return fmt.Sprintf("Machine ID changed on session claim: %s -> %s (possible copied session state or cloned host).", was.MachineID, nowMid)
	}
	return fmt.Sprintf("Machine ID changed on hello: %s -> %s (possible cloned host or machine ID regeneration).", was.MachineID, nowMid)
}
