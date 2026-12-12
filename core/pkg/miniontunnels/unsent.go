package miniontunnels

import (
	"slices"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// What did not get across, and what never comes back (docs:
// contracts/minion-messages/tunnels.md, Sent twice, safely). Fill marks
// what it hands a message as sent: a close and a reply leave their
// queues, bytes, opens and controls wait for an ack before they go again.
// A message that does not reach the minion (its push or call failed, its
// codec wrote part of it) gives its items back through Unsent, so nothing
// is lost and nothing waits a round trip for it. And a stream whose minion
// says nothing of it for cfg.GiveUp while core waits on it is reset
// (giveUp), as TCP gives up a connection.

// Unsent takes back the session's tunnel items a message did not get
// across: its closes and replies go again in the next message, and the
// opens, bytes, acks and controls it carried go again at once rather than
// after the wait for an ack. A datagram is not sent again, as UDP is. A
// packed item is read in its place (core's CBOR envelope; minionsync
// unpacks under the session's own before). Items of other kinds are
// passed over.
func (s *Service) Unsent(session uuid.UUID, items []cbor.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	again := false
	for _, raw := range items {
		if protocol.ItemType(raw) == protocol.ItemPacked {
			inner, err := protocol.Unpack(raw, protocol.MaxMinionMessageSize)
			if err != nil {
				continue
			}
			raw = inner
		}
		if s.unsent(session, raw) {
			again = true
		}
	}
	if again {
		s.wake(session)
	}
}

// unsent takes back one item; true when something is to go again. Under
// s.mu.
func (s *Service) unsent(session uuid.UUID, raw cbor.RawMessage) bool {
	switch protocol.ItemType(raw) {
	case protocol.ItemTunnelClose:
		var c protocol.TunnelCloseItem
		t := s.tunnelOf(session, raw, &c, func() []byte { return c.Task })
		if t == nil || slices.ContainsFunc(t.closes, func(o protocol.TunnelCloseItem) bool { return o.Stream == c.Stream }) {
			return false
		}
		t.closes = append(t.closes, c)
		return true
	case protocol.ItemTunnelReply:
		var r protocol.TunnelReplyItem
		t := s.tunnelOf(session, raw, &r, func() []byte { return r.Task })
		if t == nil || slices.ContainsFunc(t.replies, func(o protocol.TunnelReplyItem) bool { return o.Stream == r.Stream }) {
			return false
		}
		t.replies = append(t.replies, r)
		return true
	case protocol.ItemTunnel:
		var it protocol.TunnelItem
		st := s.streamOf(session, raw, &it, func() ([]byte, uint64) { return it.Task, it.Stream })
		if st == nil || st.opened || st.rec.Result != nil || st.t.reverse {
			return false
		}
		// Due at once; a client that leaves meanwhile sends no close for an
		// open the minion never had (abort).
		st.openSent = time.Time{}
		return true
	case protocol.ItemTunnelData:
		var d protocol.TunnelDataItem
		st := s.streamOf(session, raw, &d, func() ([]byte, uint64) { return d.Task, d.Stream })
		if st == nil || st.upDone {
			return false
		}
		if from := max(d.Off, st.upBase); from < st.upSent {
			st.upSent = from
		}
		if !st.rttAt.IsZero() && st.rttEnd > d.Off {
			// A round trip of bytes that never went measures nothing.
			st.rttAt = time.Time{}
		}
		if st.t.cap > 0 {
			st.t.out.tokens = min(st.t.out.tokens+float64(len(d.Data)), float64(max(st.t.cap, capBurst)))
		}
		return true
	case protocol.ItemTunnelAck:
		var a protocol.TunnelAckItem
		st := s.streamOf(session, raw, &a, func() ([]byte, uint64) { return a.Task, a.Stream })
		if st == nil || !st.opened {
			return false
		}
		if a.Room != nil {
			st.roomSaidOK = false
		}
		st.ackDue = true
		return true
	case protocol.ItemTunnelCtl:
		var c protocol.TunnelCtlItem
		st := s.streamOf(session, raw, &c, func() ([]byte, uint64) { return c.Task, c.Stream })
		if st == nil || c.Seq < st.ctlBase || c.Seq >= st.ctlSent {
			return false
		}
		st.ctlSent = c.Seq
		return true
	}
	return false
}

// tunnelOf reads raw into v and is the session's tunnel of the task it
// names (task, once read); nil when it does not read or core has none.
func (s *Service) tunnelOf(session uuid.UUID, raw cbor.RawMessage, v any, task func() []byte) *tunnel {
	if protocol.UnmarshalCBOR(raw, v) != nil {
		return nil
	}
	id, err := uuid.FromBytes(task())
	if err != nil {
		return nil
	}
	if t := s.tunnels[id]; t != nil && t.session == session && !t.closing {
		return t
	}
	return nil
}

// streamOf is tunnelOf for the stream raw names.
func (s *Service) streamOf(session uuid.UUID, raw cbor.RawMessage, v any, which func() ([]byte, uint64)) *stream {
	t := s.tunnelOf(session, raw, v, func() []byte { task, _ := which(); return task })
	if t == nil {
		return nil
	}
	_, id := which()
	return t.streams[id]
}

// giveUp resets the streams core has waited on for cfg.GiveUp with nothing
// of them heard from the minion: bytes it does not ack, an open it does
// not answer, controls. Their clients' connections are reset and the
// minion is told, should it come back; a tunnel whose minion went no
// longer holds its streams (nor its stop_idle) for ever. Each sweep.
func (s *Service) giveUp() {
	if s.cfg.GiveUp <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, t := range s.tunnels {
		resend := s.resendAfter(t.session)
		// Cloned: a stream reset leaves the list.
		for _, st := range slices.Clone(t.sorted()) {
			if st.udp != nil || st.dueAt(resend).IsZero() || now.Sub(st.heardAt) < s.cfg.GiveUp {
				continue
			}
			s.logger.Info("tunnels: a stream the minion said nothing of, given up", zap.String("task_id", t.task.String()),
				zap.Uint64("stream", st.id), zap.Duration("after", now.Sub(st.heardAt)))
			s.abort(st, models.TunnelEndNoReply)
		}
	}
}
