package minionsync

import (
	"sync"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A tunnel's bytes packed where that pays (docs: contracts/minion-messages/
// wire-format.md, Compression). Most of what tunnels carry is encrypted
// already (a desktop's TLS, SSH) and never shrinks, and DEFLATE spends a
// millisecond on 64 KiB of it to learn that. So, a stream at a time: after
// tunnelPackMisses of its items in a row, of protocol.PackMinSize bytes or
// more, that packing did not shrink, its bytes go as they are for
// tunnelPackSkip bytes, and then packing is tried again. The minion does
// the same with what it sends.

const (
	tunnelPackMisses = 3
	tunnelPackSkip   = 1 << 20
	// chunkPackSkip is how many bytes of a file transfer go unpacked after
	// tunnelPackMisses non-shrinking chunks in a row (8 full 512 KiB chunks).
	chunkPackSkip = 4 << 20
	// tunnelPackIdle: what core keeps of a stream untouched that long (it
	// ended, or goes quiet) is let go, at most once a tunnelPackSweep.
	tunnelPackIdle  = 10 * time.Minute
	tunnelPackSweep = time.Minute
)

// tunnelPackKey is a stream of a session's tunnel, or a file transfer's xfer
// (chunk true).
type tunnelPackKey struct {
	session uuid.UUID
	task    [16]byte
	stream  uint64
	chunk   bool
}

// tunnelPackState is a stream whose bytes did not shrink lately: misses in
// a row, then skip bytes to send as they are.
type tunnelPackState struct {
	misses, skip int
	used         time.Time
}

// tunnelPacking is what core knows of its streams' packing.
type tunnelPacking struct {
	mu     sync.Mutex
	states map[tunnelPackKey]*tunnelPackState
	swept  time.Time
}

// packItem is item as core sends it to session's minion as the outbox adds
// it: a tunnel's bytes as their stream's packing goes, anything else as
// pack has it.
func (s *Service) packItem(session *models.MinionSession, item cbor.RawMessage) cbor.RawMessage {
	if session == nil || session.Compression == "" || protocol.ItemType(item) != protocol.ItemTunnelData {
		return pack(session, item)
	}
	if _, ok := sessionEnvelope(session); !ok {
		return item // a factory's envelope: it packs, core does not (packed)
	}
	key, ok := tunnelDataKey(session.SessionID, item)
	if !ok {
		return pack(session, item)
	}
	now := s.now()
	if s.tunnelPack.skipping(key, len(item), now) {
		return item
	}
	out := packed(session, item)
	if len(item) >= protocol.PackMinSize {
		s.tunnelPack.tried(key, protocol.ItemType(out) == protocol.ItemPacked, tunnelPackSkip, now)
	}
	return out
}

// packChunk packs an outbound chunk item unless its transfer has missed
// tunnelPackMisses times in a row, in which case it skips DEFLATE for
// chunkPackSkip bytes before sampling again.
func (s *Service) packChunk(session *models.MinionSession, item cbor.RawMessage) cbor.RawMessage {
	if session == nil || session.Compression == "" {
		return item
	}
	if _, ok := sessionEnvelope(session); !ok {
		return item
	}
	key, ok := chunkPackKey(session.SessionID, item)
	if !ok {
		return pack(session, item)
	}
	now := s.now()
	if s.tunnelPack.skipping(key, len(item), now) {
		return item
	}
	out := packed(session, item)
	if len(item) >= protocol.PackMinSize {
		s.tunnelPack.tried(key, protocol.ItemType(out) == protocol.ItemPacked, chunkPackSkip, now)
	}
	return out
}

// chunkPackKey reads a chunk item's 16-byte transfer id without decoding its
// up to 512 KiB payload when written by core's encoder.
func chunkPackKey(session uuid.UUID, item cbor.RawMessage) (tunnelPackKey, bool) {
	if xfer, ok := chunkXferHead(item); ok {
		key := tunnelPackKey{session: session, chunk: true}
		copy(key.task[:], xfer)
		return key, true
	}
	var head struct {
		Xfer []byte `cbor:"1,keyasint"`
	}
	if protocol.UnmarshalCBOR(item, &head) != nil || len(head.Xfer) != len(tunnelPackKey{}.task) {
		return tunnelPackKey{}, false
	}
	key := tunnelPackKey{session: session, chunk: true}
	copy(key.task[:], head.Xfer)
	return key, true
}

// chunkXferHead reads a chunk item's xfer from its header bytes: a CBOR map of
// up to 23 pairs starting with 0: 12 (ItemChunk) and 1: 16-byte bstr.
func chunkXferHead(item []byte) ([]byte, bool) {
	if len(item) < 21 || item[0]&0xe0 != 0xa0 || item[0]&0x1f > 23 ||
		item[1] != 0x00 || item[2] != protocol.ItemChunk || item[3] != 0x01 || item[4] != 0x50 {
		return nil, false
	}
	return item[5:21], true
}

// tunnelDataKey is the stream a tunnel_data item is of: read where core's
// encoder writes it (tunnelDataHead), without decoding the item, which
// carries up to 64 KiB; decoded when it is written otherwise.
func tunnelDataKey(session uuid.UUID, item cbor.RawMessage) (tunnelPackKey, bool) {
	if task, stream, ok := tunnelDataHead(item); ok {
		key := tunnelPackKey{session: session, stream: stream}
		copy(key.task[:], task)
		return key, true
	}
	var head struct {
		Task   []byte `cbor:"1,keyasint"`
		Stream uint64 `cbor:"2,keyasint"`
	}
	if protocol.UnmarshalCBOR(item, &head) != nil || len(head.Task) != len(tunnelPackKey{}.task) {
		return tunnelPackKey{}, false
	}
	key := tunnelPackKey{session: session, stream: head.Stream}
	copy(key.task[:], head.Task)
	return key, true
}

// tunnelDataHead reads a tunnel_data's task and stream from its first
// bytes, as core's encoder writes the item: a map whose first keys are 0
// (t, 23), 1 (the task, 16 bytes) and 2 (the stream, an unsigned
// integer). False when it is written any other way.
func tunnelDataHead(item []byte) (task []byte, stream uint64, ok bool) {
	// A map of up to 23 pairs, t: 23, task: a 16-byte string.
	if len(item) < 22 || item[0]&0xe0 != 0xa0 || item[0]&0x1f > 23 ||
		item[1] != 0x00 || item[2] != 0x17 || item[3] != 0x01 || item[4] != 0x50 {
		return nil, 0, false
	}
	task, rest := item[5:21], item[21:]
	if len(rest) < 2 || rest[0] != 0x02 || rest[1]>>5 != 0 {
		return nil, 0, false
	}
	info, rest := rest[1]&0x1f, rest[2:]
	if info < 24 {
		return task, uint64(info), true
	}
	if info > 27 {
		return nil, 0, false
	}
	// 24 to 27: the integer in the next 1, 2, 4 or 8 bytes.
	size := 1 << (info - 24)
	if len(rest) < size {
		return nil, 0, false
	}
	for _, b := range rest[:size] {
		stream = stream<<8 | uint64(b)
	}
	return task, stream, true
}

// skipping reports whether an item of size bytes of key's stream goes as it
// is, without trying: its skip lasts; size counts against it.
func (p *tunnelPacking) skipping(key tunnelPackKey, size int, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweepLocked(now)
	st := p.states[key]
	if st == nil || st.skip <= 0 {
		return false
	}
	st.skip -= size
	st.used = now
	return true
}

// tried notes how packing an item of key's stream went: one that shrank
// forgets the misses; tunnelPackMisses in a row start a skip.
func (p *tunnelPacking) tried(key tunnelPackKey, paid bool, skipBytes int, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if paid {
		delete(p.states, key)
		return
	}
	if p.states == nil {
		p.states = map[tunnelPackKey]*tunnelPackState{}
	}
	st := p.states[key]
	if st == nil {
		st = &tunnelPackState{}
		p.states[key] = st
	}
	st.misses++
	st.used = now
	if st.misses >= tunnelPackMisses {
		st.misses, st.skip = 0, skipBytes
	}
}

// sweepLocked lets go of the streams untouched for tunnelPackIdle.
func (p *tunnelPacking) sweepLocked(now time.Time) {
	if now.Sub(p.swept) < tunnelPackSweep {
		return
	}
	p.swept = now
	for key, st := range p.states {
		if now.Sub(st.used) > tunnelPackIdle {
			delete(p.states, key)
		}
	}
}
