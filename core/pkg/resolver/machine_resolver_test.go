package resolver

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

type mockMachineRepo struct {
	repository.IMachineRepository
	created []*models.Machine
	byID    map[uuid.UUID]models.Machine
	updated map[string]interface{}
	deleted []uuid.UUID
}

func (m *mockMachineRepo) Create(_ context.Context, machine *models.Machine) error {
	m.created = append(m.created, machine)
	if m.byID == nil {
		m.byID = make(map[uuid.UUID]models.Machine)
	}
	m.byID[machine.MachineID] = *machine
	return nil
}

func (m *mockMachineRepo) FindByID(_ context.Context, id uuid.UUID) (models.Machine, error) {
	if v, ok := m.byID[id]; ok {
		return v, nil
	}
	return models.Machine{}, repository.ErrNotFound
}

func (m *mockMachineRepo) FindByOperationAndKey(_ context.Context, opID uuid.UUID, key string) (*models.Machine, error) {
	for _, v := range m.byID {
		if v.OperationID == opID && v.MachineKey == key {
			cp := v
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockMachineRepo) EnsureFromSession(_ context.Context, s models.MinionSession) (*models.Machine, bool, error) {
	key := models.FsMachineKey(s)
	if existing, _ := m.FindByOperationAndKey(context.Background(), s.OperationID, key); existing != nil {
		return existing, false, nil
	}
	created := &models.Machine{
		MachineID:   uuid.New(),
		OperationID: s.OperationID,
		MachineKey:  key,
		Hostname:    models.MachineHostnameFromSession(s),
		OS:          s.Hello.OS,
	}
	_ = m.Create(context.Background(), created)
	return created, true, nil
}

func (m *mockMachineRepo) Update(_ context.Context, machine *models.Machine, updates map[string]interface{}) error {
	m.updated = updates
	v := m.byID[machine.MachineID]
	if h, ok := updates["hostname"].(string); ok {
		v.Hostname = h
	}
	if os, ok := updates["os"].(string); ok {
		v.OS = os
	}
	m.byID[machine.MachineID] = v
	return nil
}

func (m *mockMachineRepo) Delete(_ context.Context, machine *models.Machine) error {
	m.deleted = append(m.deleted, machine.MachineID)
	delete(m.byID, machine.MachineID)
	return nil
}

func (m *mockMachineRepo) CountByOperationID(_ context.Context, _ uuid.UUID, _ repository.MachineFilter) (int64, error) {
	return int64(len(m.byID)), nil
}

func (m *mockMachineRepo) FindByOperationIDWithCursor(_ context.Context, _ uuid.UUID, _ repository.MachineFilter, _ repository.MachineSort, _ *pagination.Cursor, _ int64, _ bool) ([]models.Machine, error) {
	out := make([]models.Machine, 0, len(m.byID))
	for _, v := range m.byID {
		out = append(out, v)
	}
	return out, nil
}

type mockWikiCleanupResolver struct {
	IWikiDocumentResolver
	cleanedOpID      uuid.UUID
	cleanedMachineID uuid.UUID
}

func (m *mockWikiCleanupResolver) CleanupMachineReferences(_ context.Context, opID, machineID uuid.UUID) error {
	m.cleanedOpID = opID
	m.cleanedMachineID = machineID
	return nil
}

type captureMachineBus struct {
	eventbus.IEventBus
	events []eventbus.Event
}

func (b *captureMachineBus) Publish(e eventbus.Event) { b.events = append(b.events, e) }

type mockMachineSessionRepo struct {
	repository.IMinionSessionRepository
	byID map[uuid.UUID]models.MinionSession
}

func (m *mockMachineSessionRepo) FindBySessionID(_ context.Context, id uuid.UUID) (*models.MinionSession, error) {
	if s, ok := m.byID[id]; ok {
		return &s, nil
	}
	return nil, repository.ErrNotFound
}

func (m *mockMachineSessionRepo) ByMachine(_ context.Context, opID uuid.UUID, machineID string) ([]models.MinionSession, error) {
	var out []models.MinionSession
	for _, s := range m.byID {
		if s.OperationID == opID && s.Hello.MachineID == machineID {
			out = append(out, s)
		}
	}
	return out, nil
}

func TestMachineResolver_CRUDAndImport(t *testing.T) {
	opID := uuid.New()
	callerID := uuid.New()
	ctx := newCallerCtx(callerID)

	opRepo := &mockOpRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (models.Operation, error) {
			return models.Operation{
				OperationID: id,
				Members: []models.OperationMember{
					{UserID: callerID, Role: models.OperationRoleOperator},
				},
			}, nil
		},
	}
	mRepo := &mockMachineRepo{byID: make(map[uuid.UUID]models.Machine)}
	wikiCleanup := &mockWikiCleanupResolver{}
	bus := &captureMachineBus{}

	sessID := uuid.New()
	sRepo := &mockMachineSessionRepo{
		byID: map[uuid.UUID]models.MinionSession{
			sessID: {
				SessionID:   sessID,
				OperationID: opID,
				Number:      7,
				Hello:       models.MinionHello{Host: "WS-07", User: "alice", OS: "windows", MachineID: "win-machine-guid:777"},
			},
		},
	}
	res := NewMachineResolver(mRepo, sRepo, opRepo, &mockUserRepo{}, wikiCleanup, bus)

	// Reject non-CIDR interface address.
	_, err := res.CreateMachine(ctx, opID.String(), model.CreateMachineInput{
		Hostname: "dc01",
		Interfaces: []*model.NetworkInterfaceInput{
			{Name: "eth0", Addresses: []string{"10.0.5.10"}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "expected CIDR") {
		t.Fatalf("expected CIDR validation error, got %v", err)
	}

	// Create manual/recon machine (no MachineKey); OS is normalized to lowercase GOOS token.
	osStr := " Windows "
	gw := "10.0.5.1"
	created, err := res.CreateMachine(ctx, opID.String(), model.CreateMachineInput{
		Hostname: "  dc01.corp.local  ",
		Os:       &osStr,
		Interfaces: []*model.NetworkInterfaceInput{
			{Name: "eth0", Addresses: []string{"10.0.5.10/24"}},
		},
		Routes: []*model.RouteInput{
			{Destination: "0.0.0.0/0", Gateway: &gw},
		},
	})
	if err != nil {
		t.Fatalf("CreateMachine: %v", err)
	}
	if created.Hostname != "dc01.corp.local" || created.OS != "windows" || created.MachineKey != "" {
		t.Fatalf("unexpected created machine: %+v", created)
	}
	if key, err := res.MachineKeyField(ctx, created); err != nil || key != nil {
		t.Fatalf("expected nil MachineKeyField for manual machine, got %v (%v)", key, err)
	}
	sessionBacked := *created
	sessionBacked.MachineKey = "machine-guid:abc"
	if key, err := res.MachineKeyField(ctx, &sessionBacked); err != nil || key == nil || *key != "machine-guid:abc" {
		t.Fatalf("expected MachineKeyField=machine-guid:abc, got %v (%v)", key, err)
	}

	// Update machine.
	newHost := "dc01"
	updated, err := res.UpdateMachine(ctx, created.MachineID.String(), model.UpdateMachineInput{
		Hostname: &newHost,
	})
	if err != nil {
		t.Fatalf("UpdateMachine: %v", err)
	}
	if updated.Hostname != "dc01" {
		t.Fatalf("expected updated hostname dc01, got %q", updated.Hostname)
	}

	// Delete machine cleans up wiki machine references and emits machine.deleted.
	ok, err := res.DeleteMachine(ctx, created.MachineID.String())
	if err != nil || !ok {
		t.Fatalf("DeleteMachine: ok=%v err=%v", ok, err)
	}
	if wikiCleanup.cleanedOpID != opID || wikiCleanup.cleanedMachineID != created.MachineID {
		t.Fatalf("expected wiki cleanup for (%s, %s), got (%s, %s)", opID, created.MachineID, wikiCleanup.cleanedOpID, wikiCleanup.cleanedMachineID)
	}
	if len(bus.events) != 3 ||
		bus.events[0].Topic != eventbus.TopicMachineCreated ||
		bus.events[1].Topic != eventbus.TopicMachineUpdated ||
		bus.events[2].Topic != eventbus.TopicMachineDeleted {
		t.Fatalf("unexpected event sequence: %+v", bus.events)
	}

	// ParseMachineImport parses `ip ro` output.
	parsed, err := ParseMachineImport("ip ro\ndefault via 10.0.5.1 dev eth0\n")
	if err != nil {
		t.Fatalf("ParseMachineImport: %v", err)
	}
	if parsed.Command == nil || *parsed.Command != "ip-route" || len(parsed.Routes) != 1 || parsed.Routes[0].Gateway != "10.0.5.1" {
		t.Fatalf("unexpected ParseMachineImport result: %+v", parsed)
	}

	// SessionMachine resolves/ensures the machine for a session, and MachineSessions lists its sessions.
	sm, err := res.SessionMachine(ctx, sessID.String())
	if err != nil || sm == nil || sm.MachineKey != "win-machine-guid:777" || sm.Hostname != "WS-07" {
		t.Fatalf("SessionMachine: got %+v, err=%v", sm, err)
	}
	linked, err := res.MachineSessions(ctx, sm.MachineID.String())
	if err != nil || len(linked) != 1 || linked[0].ID != sessID.String() || linked[0].Number != 7 {
		t.Fatalf("MachineSessions: got %+v, err=%v", linked, err)
	}
}
