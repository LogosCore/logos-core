package minionsync

import (
	"errors"

	"github.com/fxamacker/cbor/v2"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Compression (docs: contracts/minion-messages/wire-format/, Compression).
// Core packs the items it sends a minion whose build packs
// (models.MinionSession.Compression) where that pays (protocol.Pack), each
// in a context of its own: as the outbox adds them, so a connection that
// carries little takes more, and the rest (answers, chunks) as the message
// is sealed; a tunnel's bytes a stream at a time, not where they did not
// shrink lately (tunnelpack.go). It takes what any minion sends packed in
// its place (protocol.UnpackItems), whatever its build.

// packable reports whether core may pack item as it seals a message: never
// a task (its args may carry a credential: the outbox packs a task itself,
// packTask), nor a delegate's item (a call or an open carries a target's
// values and credentials; its frames are sealed, and do not shrink).
func packable(item cbor.RawMessage) bool {
	switch protocol.ItemType(item) {
	case protocol.ItemTask, protocol.ItemDelegate, protocol.ItemPacked:
		return false
	}
	return true
}

// pack is item as core sends it to session's minion: packed when its
// build packs, the item may go packed, and packing pays.
func pack(session *models.MinionSession, item cbor.RawMessage) cbor.RawMessage {
	if session == nil || session.Compression == "" || !packable(item) {
		return item
	}
	return packed(session, item)
}

// packTask is task t's item as core sends it to session's minion: packed
// as pack would, unless its args carry a credential.
func packTask(session *models.MinionSession, t *models.MinionTask, item cbor.RawMessage) cbor.RawMessage {
	if session == nil || session.Compression == "" || len(t.CredentialIDs) > 0 {
		return item
	}
	return packed(session, item)
}

// packed is item packed when that pays, as session's envelope writes it
// (protocol.PackIn), else item. Under a factory's envelope core packs
// nothing: the factory packs in its own format (docs: Codecs, Packing goes
// with the envelope).
func packed(session *models.MinionSession, item cbor.RawMessage) cbor.RawMessage {
	env, ok := sessionEnvelope(session)
	if !ok {
		return item
	}
	if out, _, err := protocol.PackIn(env, item); err == nil {
		return out
	}
	return item
}

// packMessage is items as core seals them for session's minion: each that
// may go packed, packed when that pays. A copy: what the caller keeps of
// what it sent (a call's items, to read its answer) stays as it was.
func packMessage(session *models.MinionSession, items []cbor.RawMessage) []cbor.RawMessage {
	if session == nil || session.Compression == "" || len(items) == 0 {
		return items
	}
	out := make([]cbor.RawMessage, len(items))
	for i, it := range items {
		if protocol.ItemType(it) == protocol.ItemTunnelData {
			// The outbox packed it, or found that packing does not pay
			// (tunnelpack.go): not tried again.
			out[i] = it
			continue
		}
		out[i] = pack(session, it)
	}
	return out
}

// packMessage seals items with adaptive per-transfer skip on chunk items.
func (s *Service) packMessage(session *models.MinionSession, items []cbor.RawMessage) []cbor.RawMessage {
	if session == nil || session.Compression == "" || len(items) == 0 {
		return items
	}
	out := make([]cbor.RawMessage, len(items))
	for i, it := range items {
		switch protocol.ItemType(it) {
		case protocol.ItemTunnelData:
			out[i] = it
		case protocol.ItemChunk:
			out[i] = s.packChunk(session, it)
		default:
			out[i] = pack(session, it)
		}
	}
	return out
}

// packedErr answers item i of items, a packed item the minion sent that
// did not unpack in env (protocol.UnpackItemsIn left it): too_large past
// the room its message had left, bad_message otherwise. A message's items
// are answered with packedErrs, which counts the rooms once.
func packedErr(env protocol.MessageEnvelope, items []cbor.RawMessage, i int) ([]cbor.RawMessage, error) {
	return packedErrIn(env, items[i], protocol.UnpackRoomIn(env, items, i), i)
}

// packedErrIn answers item, the message's item i, a packed item that did
// not unpack in env within room (packedErr).
func packedErrIn(env protocol.MessageEnvelope, item cbor.RawMessage, room, i int) ([]cbor.RawMessage, error) {
	_, err := protocol.UnpackIn(env, item, room)
	if errors.Is(err, protocol.ErrPackedTooLarge) {
		return errItem(protocol.ErrItemTooLarge, err.Error(), i)
	}
	msg := protocol.ErrPackedBad.Error()
	if err != nil {
		msg = err.Error()
	}
	return errItem(protocol.ErrItemBadMessage, msg, i)
}

// packedErrs answers the packed items of one message that did not unpack
// (packedErr), each in the room the items before it left, those rooms
// counted once for the message, the first time one is answered: counting
// them for each anew (protocol.UnpackRoomIn) writes every item before it
// in the envelope again, which under JSON is a conversion of each.
type packedErrs struct {
	env   protocol.MessageEnvelope
	items []cbor.RawMessage
	rooms []int
}

func newPackedErrs(env protocol.MessageEnvelope, items []cbor.RawMessage) *packedErrs {
	return &packedErrs{env: env, items: items}
}

// at answers item i.
func (p *packedErrs) at(i int) ([]cbor.RawMessage, error) {
	if p.rooms == nil {
		p.rooms = make([]int, len(p.items))
		room := protocol.MaxMinionMessageSize
		for j, it := range p.items {
			p.rooms[j] = room
			// As the protocol counts an item: as the envelope writes it,
			// else its CBOR.
			if w, err := p.env.WriteItem(it); err == nil {
				room -= len(w)
			} else {
				room -= len(it)
			}
		}
	}
	return packedErrIn(p.env, p.items[i], p.rooms[i], i)
}
