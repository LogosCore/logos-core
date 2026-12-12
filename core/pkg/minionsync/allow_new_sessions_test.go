package minionsync

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func TestAllowNewSessionsGate_StageAndHello(t *testing.T) {
	r := newRig(t)

	// Open one session while allowed.
	openSID, _ := openSession(t, r)

	// Turn off new sessions on the build.
	r.build.NewSessionsDisabled = true

	// 1. Existing open session keeps checking in normally.
	if _, err := r.sendUnder(t, openSID, r.keys, protocol.NewMessageID(), protocol.PollItem{T: protocol.ItemPoll}); err != nil {
		t.Fatalf("open session poll failed while new sessions disabled: %v", err)
	}

	// 2. Unstaged hello under build id is refused with ErrUnopened.
	if _, err := r.send(t, protocol.NewMessageID(), hello("intruder")); !errors.Is(err, ErrUnopened) {
		t.Fatalf("unstaged hello err = %v, want ErrUnopened", err)
	}

	// 3. Stage under build id is refused early with ErrUnopened and stores no staging.
	if _, err := r.send(t, protocol.NewMessageID(), r.stage(t)); !errors.Is(err, ErrUnopened) {
		t.Fatalf("stage err = %v, want ErrUnopened", err)
	}
	if len(r.stagings.rows) != 0 {
		t.Fatalf("stagings stored = %d, want 0", len(r.stagings.rows))
	}

	// 4. Re-enable: new sessions work again.
	r.build.NewSessionsDisabled = false
	reply, err := r.send(t, protocol.NewMessageID(), hello("recovered"))
	if err != nil {
		t.Fatalf("hello after re-enable failed: %v", err)
	}
	if got := protocol.ItemType(r.open(t, reply).Items[0]); got != protocol.ItemHelloResponse {
		t.Fatalf("item type = %d, want ItemHelloResponse", got)
	}
}

func TestAllowNewSessionsGate_InFlightStagingRefusedThenRecovered(t *testing.T) {
	r := newRig(t)

	// Stage while allowed.
	reply, err := r.send(t, protocol.NewMessageID(), r.stage(t))
	if err != nil {
		t.Fatalf("stage failed: %v", err)
	}
	var sr protocol.StageResponseItem
	if err := protocol.UnmarshalCBOR(r.open(t, reply).Items[0], &sr); err != nil {
		t.Fatal(err)
	}
	tid, _ := uuid.FromBytes(sr.TID)
	rawKeys, err := protocol.DecryptStageKeys(r.priv, sr.Keys)
	if err != nil {
		t.Fatal(err)
	}
	var stagedKeys protocol.AES256CBCHMACSHA256Material
	if err := protocol.UnmarshalCBOR(rawKeys, &stagedKeys); err != nil {
		t.Fatal(err)
	}

	// Now turn off new sessions before the staged hello arrives.
	r.build.NewSessionsDisabled = true

	if _, err := r.sendUnder(t, tid, stagedKeys, protocol.NewMessageID(), hello("in-flight")); !errors.Is(err, ErrUnopened) {
		t.Fatalf("in-flight staged hello err = %v, want ErrUnopened", err)
	}

	// Turn back on: HelloFailed released the temporary id, so a retry opens the session.
	r.build.NewSessionsDisabled = false
	reply, err = r.sendUnder(t, tid, stagedKeys, protocol.NewMessageID(), hello("in-flight"))
	if err != nil {
		t.Fatalf("retry after re-enable failed: %v", err)
	}
	if got := protocol.ItemType(r.openUnder(t, tid, stagedKeys, reply).Items[0]); got != protocol.ItemHelloResponse {
		t.Fatalf("item type = %d, want ItemHelloResponse", got)
	}
}

func TestAllowNewSessionsGate_OpenPersistedSessionCanReclaim(t *testing.T) {
	r := newRig(t)

	// Open a session and mark it as the build's persisted session.
	sid, _ := openSession(t, r)
	r.build.PersistedSessionID = &sid

	// Turn off new sessions on the build.
	r.build.NewSessionsDisabled = true

	// Staging is permitted so the already-open persisted session can re-key on reboot.
	if _, err := r.send(t, protocol.NewMessageID(), r.stage(t)); err != nil {
		t.Fatalf("stage for open persisted session failed: %v", err)
	}

	// Re-claiming the open persisted session succeeds with the same sid.
	h := hello("rebooted-host")
	h.SID = sid[:]
	reply, err := r.send(t, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatalf("persisted re-claim failed: %v", err)
	}
	var hr protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r.open(t, reply).Items[0], &hr); err != nil {
		t.Fatal(err)
	}
	gotSID, _ := uuid.FromBytes(hr.SID)
	if gotSID != sid {
		t.Fatalf("re-claimed sid = %s, want %s", gotSID, sid)
	}

	// A rogue hello without SID still cannot spawn a new session.
	if _, err := r.send(t, protocol.NewMessageID(), hello("rogue")); !errors.Is(err, ErrUnopened) {
		t.Fatalf("rogue hello err = %v, want ErrUnopened", err)
	}

	// Once the persisted session is closed, even staging is refused.
	now := time.Now()
	r.sessions.mu.Lock()
	r.sessions.rows[0].ClosedAt = &now
	r.sessions.mu.Unlock()
	if _, err := r.send(t, protocol.NewMessageID(), r.stage(t)); !errors.Is(err, ErrUnopened) {
		t.Fatalf("stage after persisted session closed err = %v, want ErrUnopened", err)
	}
}
