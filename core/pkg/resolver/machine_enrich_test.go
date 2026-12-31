package resolver

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
)

type enrichMockMachineRepo struct {
	mockMachineRepo
	updateCalls   int
	conflictFirst bool
}

func (m *enrichMockMachineRepo) Update(_ context.Context, machine *models.Machine, updates map[string]interface{}) error {
	m.updateCalls++
	if m.conflictFirst {
		m.conflictFirst = false
		// Simulate a concurrent writer adding a manual route while bumping Rev.
		cur := m.byID[machine.MachineID]
		cur.Rev++
		cur.Routes = append(slices.Clone(cur.Routes), models.Route{
			Destination: "10.99.0.0/16",
			Gateway:     "10.0.1.254",
			Interface:   "eth0",
		})
		m.byID[machine.MachineID] = cur
		return apierr.Conflict("it changed since rev %d: read it again", machine.Rev)
	}
	cur := m.byID[machine.MachineID]
	cur.Rev++
	if h, ok := updates["hostname"].(string); ok {
		cur.Hostname = h
	}
	if osVal, ok := updates["os"].(string); ok {
		cur.OS = osVal
	}
	if ifaces, ok := updates["interfaces"].([]models.Interface); ok {
		cur.Interfaces = ifaces
	}
	if routes, ok := updates["routes"].([]models.Route); ok {
		cur.Routes = routes
	}
	if logins, ok := updates["logins"].([]models.Login); ok {
		cur.Logins = logins
	}
	m.byID[machine.MachineID] = cur
	return nil
}

func intPtr(n int) *int { return &n }

func TestEnrichSessionMachine_KeepAddNoiseFilterAndIdempotency(t *testing.T) {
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
	mRepo := &enrichMockMachineRepo{mockMachineRepo: mockMachineRepo{byID: make(map[uuid.UUID]models.Machine)}}
	bus := &captureMachineBus{}

	sessID := uuid.New()
	sRepo := &mockMachineSessionRepo{
		byID: map[uuid.UUID]models.MinionSession{
			sessID: {
				SessionID:   sessID,
				OperationID: opID,
				Number:      4,
				// Blank Host -> fallback hostname "10.0.1.5" is eligible for upgrade.
				Hello: models.MinionHello{Addrs: []string{"10.0.1.5"}, OS: "linux", MachineID: "machine-id:web01"},
			},
		},
	}
	res := NewMachineResolver(mRepo, sRepo, opRepo, &mockUserRepo{}, nil, bus)

	// Initial machine already holds a VPN interface, an analyst's manual route, and an old login.
	initial, err := res.SessionMachine(ctx, sessID.String())
	if err != nil || initial == nil {
		t.Fatalf("SessionMachine: %v", err)
	}
	seed := mRepo.byID[initial.MachineID]
	seed.Rev = 1
	seed.Interfaces = []models.Interface{{Name: "tun0", Addresses: []string{"172.16.0.9/24"}}}
	seed.Routes = []models.Route{{Destination: "192.168.50.0/24", Gateway: "172.16.0.1", Interface: "tun0"}}
	seed.Logins = []models.Login{{User: "alice", From: "10.0.1.50", TTY: "pts/0", LastSeen: "2026-12-30 10:00 UTC", Count: 1}}
	mRepo.byID[initial.MachineID] = seed
	bus.events = nil

	// First enrichment: includes loopback/link-local noise, on-link/multicast routes,
	// a machine$ account, real eth0 CIDRs (including IPv6 with %eth0 zone), a default gateway,
	// and two active sessions (alice newer timestamp + bob new footprint), plus a real hostname.
	enriched, err := res.EnrichSessionMachine(ctx, sessID.String(), model.EnrichSessionMachineInput{
		Hostname: strPtr("web-01"),
		Interfaces: []*model.NetworkInterfaceInput{
			{Name: "lo", Addresses: []string{"127.0.0.1/8", "::1/128"}},
			{Name: "eth0", Mac: strPtr("00:11:22:33:44:55"), Addresses: []string{
				"10.0.1.5/24",
				"fe80::1234%eth0/64",
				"2001:db8::5%eth0/64",
			}},
		},
		Routes: []*model.RouteInput{
			{Destination: "10.0.1.0/24", Gateway: strPtr(""), Interface: strPtr("eth0")},                // on-link -> skipped
			{Destination: "224.0.0.0/4", Gateway: strPtr("10.0.1.1"), Interface: strPtr("eth0")},        // multicast -> skipped
			{Destination: "255.255.255.255/32", Gateway: strPtr("10.0.1.1")},                            // broadcast -> skipped
			{Destination: "0.0.0.0/0", Gateway: strPtr("10.0.1.1"), Interface: strPtr("eth0")},          // kept
			{Destination: "10.20.0.5/16", Gateway: strPtr("10.0.1.254"), Interface: strPtr("10.0.1.5")}, // masked to 10.20.0.0/16
		},
		Logins: []*model.LoginInput{
			{User: "WEB01$", From: strPtr("10.0.1.9")}, // machine account -> skipped
			{User: "alice", From: strPtr("10.0.1.50"), Tty: strPtr("pts/2"), LastSeen: strPtr("2026-12-31 18:00 UTC"), Count: intPtr(2)},
			{User: "bob", From: strPtr("10.0.1.60"), Tty: strPtr("pts/1"), LastSeen: strPtr("2026-12-31 19:00 UTC"), Count: intPtr(1)},
		},
	})
	if err != nil {
		t.Fatalf("EnrichSessionMachine: %v", err)
	}
	if enriched.Hostname != "web-01" {
		t.Fatalf("expected fallback IP hostname upgraded to web-01, got %q", enriched.Hostname)
	}
	if len(enriched.Interfaces) != 2 || enriched.Interfaces[0].Name != "tun0" || enriched.Interfaces[1].Name != "eth0" {
		t.Fatalf("expected tun0 preserved and eth0 added (lo dropped), got %+v", enriched.Interfaces)
	}
	wantAddrs := []string{"10.0.1.5/24", "2001:db8::5/64"}
	if !slices.Equal(enriched.Interfaces[1].Addresses, wantAddrs) {
		t.Fatalf("expected eth0 addresses %v, got %v", wantAddrs, enriched.Interfaces[1].Addresses)
	}
	if len(enriched.Routes) != 3 || enriched.Routes[0].Destination != "192.168.50.0/24" ||
		enriched.Routes[1].Destination != "0.0.0.0/0" || enriched.Routes[2].Destination != "10.20.0.0/16" {
		t.Fatalf("unexpected merged routes: %+v", enriched.Routes)
	}
	if len(enriched.Logins) != 2 || enriched.Logins[0].User != "alice" || enriched.Logins[0].Count != 2 ||
		enriched.Logins[0].LastSeen != "2026-12-31 18:00 UTC" || enriched.Logins[0].TTY != "pts/2" ||
		enriched.Logins[1].User != "bob" {
		t.Fatalf("unexpected merged logins: %+v", enriched.Logins)
	}
	if mRepo.updateCalls != 1 || len(bus.events) != 1 || bus.events[0].Topic != eventbus.TopicMachineUpdated {
		t.Fatalf("expected 1 write and 1 MachineUpdated event, got writes=%d events=%+v", mRepo.updateCalls, bus.events)
	}

	// Re-running the exact same enrichment (or an older login timestamp) performs zero writes and emits no event.
	same, err := res.EnrichSessionMachine(ctx, sessID.String(), model.EnrichSessionMachineInput{
		Hostname: strPtr("another-hostname-ignored-once-set"),
		Interfaces: []*model.NetworkInterfaceInput{
			{Name: "eth0", Mac: strPtr("00:11:22:33:44:55"), Addresses: []string{"10.0.1.5/24"}},
		},
		Logins: []*model.LoginInput{
			{User: "alice", From: strPtr("10.0.1.50"), Tty: strPtr("pts/0"), LastSeen: strPtr("2026-12-29 08:00 UTC"), Count: intPtr(1)},
		},
	})
	if err != nil {
		t.Fatalf("second EnrichSessionMachine: %v", err)
	}
	if same.Hostname != "web-01" || mRepo.updateCalls != 1 || len(bus.events) != 1 {
		t.Fatalf("expected idempotent no-op preserving custom hostname, got host=%q writes=%d events=%d",
			same.Hostname, mRepo.updateCalls, len(bus.events))
	}

	// Concurrent revision conflict retries and preserves both concurrent writes.
	mRepo.conflictFirst = true
	raw := "ip ro\n172.30.0.0/16 via 10.0.1.2 dev eth0\n"
	retried, err := res.EnrichSessionMachine(ctx, sessID.String(), model.EnrichSessionMachineInput{
		RawText: &raw,
		Routes: []*model.RouteInput{
			// Also upgrades bare-IP interface "10.0.1.5" on 10.20.0.0/16 to "eth0".
			{Destination: "10.20.0.0/16", Gateway: strPtr("10.0.1.254"), Interface: strPtr("eth0")},
		},
	})
	if err != nil {
		t.Fatalf("conflict-retried EnrichSessionMachine: %v", err)
	}
	if mRepo.updateCalls != 3 { // 1 initial + 1 conflict + 1 retry success
		t.Fatalf("expected 3 total update attempts, got %d", mRepo.updateCalls)
	}
	hasConcurrent := slices.ContainsFunc(retried.Routes, func(r models.Route) bool { return r.Destination == "10.99.0.0/16" })
	hasRaw := slices.ContainsFunc(retried.Routes, func(r models.Route) bool { return r.Destination == "172.30.0.0/16" })
	upgradedIface := slices.ContainsFunc(retried.Routes, func(r models.Route) bool {
		return r.Destination == "10.20.0.0/16" && r.Interface == "eth0"
	})
	if !hasConcurrent || !hasRaw || !upgradedIface {
		t.Fatalf("expected concurrent route, rawText route, and upgraded interface in %+v", retried.Routes)
	}
}
