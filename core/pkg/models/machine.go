package models

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// Interface is a single network interface on a discovered Machine. It is stored
// as an embedded sub-document (not a separate collection), the same convention
// as CredentialKey/CredentialProperty.
//
// Addresses are recorded in CIDR form ("10.0.5.12/24"), not as bare IPs. The
// prefix length is what lets the frontend cluster machines into subnets: two
// machines with an address in the same network are on the same L2/L3 segment,
// which is the backbone of the derived topology. Without the mask there is no
// segment to derive.
type Interface struct {
	Name      string   `bson:"name"      json:"name"`      // e.g. "eth0"
	MAC       string   `bson:"mac"       json:"mac"`       // hardware address, optional
	Addresses []string `bson:"addresses" json:"addresses"` // CIDR form, e.g. "10.0.5.12/24"
}

// Route is a single routing-table entry on a discovered Machine. Embedded
// sub-document, like Interface.
//
// Routes are what reveal the pivots in a topology: a route's Gateway is the
// next-hop IP used to reach Destination. When that gateway IP is owned by
// another recorded Machine, the frontend draws a directed edge through it —
// that's how routers and dual-homed boxes surface. A default route uses
// Destination "0.0.0.0/0".
type Route struct {
	Destination string `bson:"destination" json:"destination"` // CIDR, "0.0.0.0/0" = default
	Gateway     string `bson:"gateway"     json:"gateway"`     // next-hop IP
	Interface   string `bson:"interface"   json:"interface"`   // optional exiting iface name
}

// Login is a user footprint observed on a Machine, parsed from `last` output.
// Embedded sub-document, like Interface and Route.
//
// Where interfaces reveal segments and routes reveal network pivots, logins
// reveal the IDENTITY layer: the same username seen on two machines is a
// credential-reuse lead, and the From field — the source machine a session
// originated from — is an observed access path (A → user → B). The frontend
// derives an identity graph from these the same way it derives segments and
// pivots: nodes for users, edges to the machines they logged into and the
// machines they came from. Nothing about the relation is stored — it is
// recomputed from this data, so it can never go stale.
type Login struct {
	User     string `bson:"user"      json:"user"`      // account name, e.g. "root", "alice"
	From     string `bson:"from"      json:"from"`      // source host/IP the session came from; empty for local logins
	TTY      string `bson:"tty"       json:"tty"`       // line/terminal, e.g. "pts/0"; optional
	LastSeen string `bson:"last_seen" json:"last_seen"` // free-text login time from `last`; optional
	Count    int    `bson:"count"     json:"count"`     // sessions collapsed into this (user, from) footprint
}

// Machine is a target machine recorded in an operation — either auto-registered
// when a minion session checks in (keyed by MachineKey = FsMachineKey(session))
// or manually created during recon (MachineKey == ""). It carries interfaces
// (segments), routes (pivots), and logins (identity footprints) so the frontend
// can derive a network topology without storing graph edges.
type Machine struct {
	field.DefaultField `bson:",inline"`
	Rev                int64       `bson:"rev"                   json:"rev"` // writes counted (repository.revised): a client keeps the higher copy
	MachineID          uuid.UUID   `bson:"machine_id"            json:"machine_id"`
	OperationID        uuid.UUID   `bson:"operation_id"          json:"operation_id"`
	MachineKey         string      `bson:"machine_key,omitempty" json:"machine_key,omitempty"`
	Hostname           string      `bson:"hostname"              json:"hostname"`
	Description        string      `bson:"description"           json:"description"`
	Interfaces         []Interface `bson:"interfaces"            json:"interfaces"`
	Routes             []Route     `bson:"routes"                json:"routes"`
	Logins             []Login     `bson:"logins"                json:"logins"`
	OS                 string      `bson:"os"                    json:"os"` // Go GOOS token ("windows", "linux", "darwin", ...), or "" when unknown
	Emoji              string      `bson:"emoji"                 json:"emoji"`
	Icon               string      `bson:"icon"                  json:"icon"`
	Color              string      `bson:"color"                 json:"color"`
	CreatedByID        uuid.UUID   `bson:"created_by_id"         json:"created_by_id"`
}

// MachineHostnameFromSession picks a non-empty initial hostname for a machine
// auto-registered from a minion session: Hello.Host first, then its default
// local address, then "session-<number>" (or "unknown").
func MachineHostnameFromSession(s MinionSession) string {
	if h := strings.TrimSpace(s.Hello.Host); h != "" {
		return h
	}
	if addr := strings.TrimSpace(DefaultAddress(s.Hello.Addrs)); addr != "" {
		return addr
	}
	if s.Number > 0 {
		return fmt.Sprintf("session-%d", s.Number)
	}
	return "unknown"
}
