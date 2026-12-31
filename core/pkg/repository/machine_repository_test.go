package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
)

func TestBuildMachineFilter_OperationOnly(t *testing.T) {
	opID := uuid.New()
	f := buildMachineFilter(opID, MachineFilter{})

	if f["operation_id"] != opID {
		t.Fatalf("operation_id missing or wrong: got %v", f["operation_id"])
	}
	if _, hasSearch := f["$or"]; hasSearch {
		t.Fatalf("did not expect $or when no search provided")
	}
}

func TestBuildMachineFilter_SearchSpansHostnameDescriptionOsAndAddresses(t *testing.T) {
	opID := uuid.New()
	f := buildMachineFilter(opID, MachineFilter{Search: "10.0.5"})

	or, ok := f["$or"].(bson.A)
	if !ok {
		t.Fatalf("$or missing or wrong type: %T", f["$or"])
	}
	if len(or) != 6 {
		t.Fatalf("expected 6 $or branches (hostname, machine_key, os, description, interfaces.addresses, logins.user), got %d", len(or))
	}

	fields := map[string]bool{}
	for _, clause := range or {
		m, ok := clause.(bson.M)
		if !ok {
			t.Fatalf("clause is not bson.M: %T", clause)
		}
		for k := range m {
			fields[k] = true
		}
	}
	for _, want := range []string{"hostname", "machine_key", "os", "description", "interfaces.addresses", "logins.user"} {
		if !fields[want] {
			t.Errorf("search did not cover field %q", want)
		}
	}
}

func TestBuildMachineFilter_SearchEscapesRegexMetachars(t *testing.T) {
	opID := uuid.New()
	f := buildMachineFilter(opID, MachineFilter{Search: "10.0.5.1"})

	or := f["$or"].(bson.A)
	first := or[0].(bson.M)["hostname"].(bson.M)
	if got := first["$regex"].(string); got != `10\.0\.5\.1` {
		t.Fatalf("regex not escaped: got %q", got)
	}
}

func TestMachineSortSortKey(t *testing.T) {
	cases := []struct {
		sort       MachineSort
		wantField  string
		wantString bool
		wantAsc    bool
	}{
		{DefaultMachineSort(), "createAt", false, false},
		{MachineSort{Field: MachineSortFieldHostname, Ascending: true}, "hostname", true, true},
		{MachineSort{Field: MachineSortFieldOS, Ascending: false}, "os", true, false},
	}
	for _, tc := range cases {
		key := tc.sort.SortKey()
		if key.Field != tc.wantField || key.String != tc.wantString || key.Ascending != tc.wantAsc {
			t.Fatalf("sort %+v: got key %+v", tc.sort, key)
		}
	}
}

func TestMachineSortCursor(t *testing.T) {
	machine := &models.Machine{
		Hostname: "dc01.corp.local",
		OS:       "Windows Server 2019",
	}
	machine.CreateAt = time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	byHostname := MachineSort{Field: MachineSortFieldHostname, Ascending: true}
	c, err := pagination.DecodeCursor(byHostname.Cursor(machine))
	if err != nil {
		t.Fatalf("decode hostname cursor: %v", err)
	}
	if c.Str == nil || *c.Str != "dc01.corp.local" {
		t.Fatalf("hostname cursor should carry the hostname, got %v", c.Str)
	}

	byOS := MachineSort{Field: MachineSortFieldOS}
	c, err = pagination.DecodeCursor(byOS.Cursor(machine))
	if err != nil {
		t.Fatalf("decode os cursor: %v", err)
	}
	if c.Str == nil || *c.Str != "Windows Server 2019" {
		t.Fatalf("os cursor should carry the os, got %v", c.Str)
	}

	c, err = pagination.DecodeCursor(DefaultMachineSort().Cursor(machine))
	if err != nil {
		t.Fatalf("decode createAt cursor: %v", err)
	}
	if c.Str != nil {
		t.Fatalf("createAt cursor should not carry a string key, got %q", *c.Str)
	}
	if !c.CreateAt.Equal(machine.CreateAt) {
		t.Fatalf("createAt cursor should carry the timestamp, got %v", c.CreateAt)
	}
}

func TestMachineHostnameFromSession(t *testing.T) {
	if got := models.MachineHostnameFromSession(models.MinionSession{
		Number: 3,
		Hello:  models.MinionHello{Host: " WS-FIN-04 ", Addrs: []string{"10.0.0.5"}},
	}); got != "WS-FIN-04" {
		t.Fatalf("got %q, want WS-FIN-04", got)
	}
	if got := models.MachineHostnameFromSession(models.MinionSession{
		Number: 3,
		Hello:  models.MinionHello{Addrs: []string{"127.0.0.1", "10.0.0.5"}},
	}); got != "10.0.0.5" {
		t.Fatalf("got %q, want 10.0.0.5", got)
	}
	if got := models.MachineHostnameFromSession(models.MinionSession{Number: 7}); got != "session-7" {
		t.Fatalf("got %q, want session-7", got)
	}
	if got := models.MachineHostnameFromSession(models.MinionSession{}); got != "unknown" {
		t.Fatalf("got %q, want unknown", got)
	}
}
