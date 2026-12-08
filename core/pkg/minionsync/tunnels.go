package minionsync

import (
	"context"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Tunnels (docs: contracts/minion-messages/tunnels.md): the streams of
// tunnel tasks, whose items go in the session's messages after its tasks
// (the outbox), and the minion's tunnel items, taken in its messages.

// Tunnels carries tunnel tasks' streams (miniontunnels.Service).
type Tunnels interface {
	// Fill adds the session's tunnel items through add, within room bytes
	// and most items: how many it added, and how soon a minion that polls
	// should come back (polls false: no tunnel of the session's runs).
	Fill(ctx context.Context, session uuid.UUID, room, most int, add func(cbor.RawMessage) bool) (added int, poll time.Duration, polls bool)
	// Take takes one of the minion's tunnel items: what goes back at once;
	// bad when it does not read.
	Take(ctx context.Context, session uuid.UUID, raw cbor.RawMessage) (answers []cbor.RawMessage, bad error)
	// SeedRTT says a round trip of the session's link, a tunnel task's push
	// to its ack, for its tunnels to wait for an ack by before their
	// streams measure one.
	SeedRTT(session uuid.UUID, d time.Duration)
	// Unsent gives back the session's tunnel items a message did not get
	// across (its push or call failed, its codec wrote part of it), as
	// Fill handed them out, unpacked: what they carried goes again in the
	// next message, at once.
	Unsent(session uuid.UUID, items []cbor.RawMessage)
}

// tunnelDelay is how long a push of tunnel items waits for more: a burst of
// a client's reads goes as one message.
const tunnelDelay = 5 * time.Millisecond

// WithTunnels gives the service the tunnels; without them, a minion's
// tunnel item is one core does not know.
func (s *Service) WithTunnels(t Tunnels) *Service {
	s.tunnels = t
	return s
}

// WakeTunnels: the session's tunnels have items to go (the tunnels'
// Waker). A persistent connection gets them at once, a bind-call page with
// a call; a minion that polls with its next message.
func (s *Service) WakeTunnels(session uuid.UUID) { s.wake(session) }

// tunnelsUnsent gives the tunnels back their items among items, a message
// for session's minion that did not get across (a push or a call that
// failed, the part of a message its codec did not write): unpacked as the
// session's envelope packed them, the rest passed over. Every path that
// sends the outbox's items calls it with what did not go.
func (s *Service) tunnelsUnsent(session *models.MinionSession, items []cbor.RawMessage) {
	if s.tunnels == nil || session == nil || len(items) == 0 {
		return
	}
	env := unpackEnvelope(session)
	var back []cbor.RawMessage
	for _, it := range items {
		if protocol.ItemType(it) == protocol.ItemPacked {
			inner, err := protocol.UnpackIn(env, it, protocol.MaxMinionMessageSize)
			if err != nil {
				continue
			}
			it = inner
		}
		if protocol.ItemType(it) >= protocol.ItemTunnel && protocol.ItemType(it) <= protocol.ItemTunnelCtl {
			back = append(back, it)
		}
	}
	if len(back) > 0 {
		s.tunnels.Unsent(session.SessionID, back)
	}
}

// takeTunnel takes one of the minion's tunnel items.
func (s *Service) takeTunnel(ctx context.Context, session *models.MinionSession, raw cbor.RawMessage, i int) ([]cbor.RawMessage, error) {
	if s.tunnels == nil {
		return errItem(protocol.ErrItemUnknownItem, "core carries no tunnels", i)
	}
	out, bad := s.tunnels.Take(ctx, session.SessionID, raw)
	if bad != nil {
		return errItem(protocol.ErrItemBadMessage, bad.Error(), i)
	}
	return out, nil
}
