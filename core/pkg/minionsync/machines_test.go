package minionsync

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

type fakeMachines struct {
	mu      sync.Mutex
	byKey   map[string]*models.Machine
	failErr error
}

func (f *fakeMachines) EnsureFromSession(_ context.Context, s models.MinionSession) (*models.Machine, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failErr != nil {
		return nil, false, f.failErr
	}
	if f.byKey == nil {
		f.byKey = make(map[string]*models.Machine)
	}
	key := s.OperationID.String() + "|" + models.FsMachineKey(s)
	if existing, ok := f.byKey[key]; ok {
		return existing, false, nil
	}
	m := &models.Machine{
		MachineID:   uuid.New(),
		OperationID: s.OperationID,
		MachineKey:  models.FsMachineKey(s),
		Hostname:    models.MachineHostnameFromSession(s),
		OS:          s.Hello.OS,
	}
	f.byKey[key] = m
	return m, true, nil
}

func countMachineCreatedEvents(events []eventbus.Event) int {
	n := 0
	for _, e := range events {
		if e.Topic == eventbus.TopicMachineCreated {
			n++
		}
	}
	return n
}

func TestMachineAutoCreatedOnOpenClaimAndRehello(t *testing.T) {
	r := newRig(t)
	machines := &fakeMachines{}
	r.svc.WithMachines(machines)

	// 1. Open session with stable machine ID A -> creates 1 machine + 1 machine.created event.
	h1 := hello("web01")
	h1.MachineSource, h1.MachineValue = protocol.MachineLinuxMachineID, "machine-aaa"
	reply, err := r.sendUnder(t, r.build.BuildID, r.keys, protocol.NewMessageID(), h1)
	if err != nil {
		t.Fatal(err)
	}
	sid := sessionID(t, r.open(t, reply))
	if len(machines.byKey) != 1 || countMachineCreatedEvents(r.bus.published()) != 1 {
		t.Fatalf("after first open: machines=%d events=%d", len(machines.byKey), countMachineCreatedEvents(r.bus.published()))
	}

	// 2. Second session on the same stable machine ID A -> deduplicates, no new machine.created event.
	h2 := hello("web01")
	h2.PID = 9999
	h2.MachineSource, h2.MachineValue = protocol.MachineLinuxMachineID, "machine-aaa"
	if _, err := r.sendUnder(t, r.build.BuildID, r.keys, protocol.NewMessageID(), h2); err != nil {
		t.Fatal(err)
	}
	if len(machines.byKey) != 1 || countMachineCreatedEvents(r.bus.published()) != 1 {
		t.Fatalf("after second open on same machine: machines=%d events=%d", len(machines.byKey), countMachineCreatedEvents(r.bus.published()))
	}

	// 3. Persisted session claimed from a new stable machine ID B -> creates machine B.
	b2, keys2 := r.persistedBuild(t, sid)
	claim := claimHello("web02", sid)
	claim.MachineSource, claim.MachineValue = protocol.MachineLinuxMachineID, "machine-bbb"
	if _, err := r.sendUnder(t, b2.BuildID, keys2, protocol.NewMessageID(), claim); err != nil {
		t.Fatal(err)
	}
	if len(machines.byKey) != 2 || countMachineCreatedEvents(r.bus.published()) != 2 {
		t.Fatalf("after claim on machine B: machines=%d events=%d", len(machines.byKey), countMachineCreatedEvents(r.bus.published()))
	}

	// 4. Rehello on active session with stable machine ID C -> creates machine C.
	rehello := hello("web03")
	rehello.PID = 777
	rehello.MachineSource, rehello.MachineValue = protocol.MachineLinuxMachineID, "machine-ccc"
	if _, err := r.sendUnder(t, sid, keys2, protocol.NewMessageID(), rehello); err != nil {
		t.Fatal(err)
	}
	if len(machines.byKey) != 3 || countMachineCreatedEvents(r.bus.published()) != 3 {
		t.Fatalf("after rehello on machine C: machines=%d events=%d", len(machines.byKey), countMachineCreatedEvents(r.bus.published()))
	}

	// 5. Repository error fails open: session still opens cleanly.
	machines.failErr = errors.New("db down")
	hErr := hello("web04")
	hErr.MachineSource, hErr.MachineValue = protocol.MachineLinuxMachineID, "machine-ddd"
	if _, err := r.sendUnder(t, r.build.BuildID, r.keys, protocol.NewMessageID(), hErr); err != nil {
		t.Fatalf("session open should fail-open on machine repo error, got: %v", err)
	}
}
