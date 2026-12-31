package machineimport

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The cases of the web app's frontend/src/lib/host-import/parse.test.ts,
// one subtest each, with its names and expectations.

// reassemble joins a line's segments, which must give the raw line.
func reassemble(l ParsedLine) string {
	var b strings.Builder
	for _, s := range l.Segments {
		b.WriteString(s.Text)
	}
	return b.String()
}

// rolesOf is the distinct roles of a line's segments, in the order first
// seen.
func rolesOf(l ParsedLine) []SegRole {
	var out []SegRole
	for _, s := range l.Segments {
		if !slices.Contains(out, s.Role) {
			out = append(out, s.Role)
		}
	}
	return out
}

// textWithRole is the text of a line's first segment of the role, false
// when there is none.
func textWithRole(l ParsedLine, role SegRole) (string, bool) {
	for _, s := range l.Segments {
		if s.Role == role {
			return s.Text, true
		}
	}
	return "", false
}

// findLine is the first line pred holds for; the test fails without one.
func findLine(t *testing.T, r ParseResult, pred func(ParsedLine) bool) ParsedLine {
	t.Helper()
	for _, l := range r.Lines {
		if pred(l) {
			return l
		}
	}
	t.Fatal("no such line")
	return ParsedLine{}
}

func rawContains(sub string) func(ParsedLine) bool {
	return func(l ParsedLine) bool { return strings.Contains(l.Raw, sub) }
}

func rawStartsWith(prefix string) func(ParsedLine) bool {
	return func(l ParsedLine) bool { return strings.HasPrefix(l.Raw, prefix) }
}

func hasError(l ParsedLine) bool { return l.Error != "" }

func eq[T any](t *testing.T, what string, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v", what, got, want)
	}
}

func eqRoles(t *testing.T, l ParsedLine, want ...SegRole) {
	t.Helper()
	eq(t, "roles of "+l.Raw, rolesOf(l), want)
}

func eqTextWithRole(t *testing.T, l ParsedLine, role SegRole, want string) {
	t.Helper()
	got, ok := textWithRole(l, role)
	if !ok || got != want {
		t.Errorf("%s text of %q = %q (found %v), want %q", role, l.Raw, got, ok, want)
	}
}

func checkReassembles(t *testing.T, r ParseResult) {
	t.Helper()
	for _, l := range r.Lines {
		if got := reassemble(l); got != l.Raw {
			t.Errorf("segments give %q, want %q", got, l.Raw)
		}
	}
}

func interfaceNames(r ParseResult) []string {
	out := []string{}
	for _, i := range r.Interfaces {
		out = append(out, i.Name)
	}
	return out
}

func TestDetectCommand(t *testing.T) {
	t.Run("recognizes ip a variants", func(t *testing.T) {
		for _, cmd := range []string{"ip a", "ip addr", "ip address show", "ip -4 a", "sudo ip a"} {
			eq(t, cmd, Parse(cmd).Command, CommandIPAddr)
		}
	})

	t.Run("recognizes ip ro variants", func(t *testing.T) {
		for _, cmd := range []string{"ip r", "ip ro", "ip route", "ip route show", "ip -6 ro"} {
			eq(t, cmd, Parse(cmd).Command, CommandIPRoute)
		}
	})

	t.Run("rejects unsupported commands with an error on the command line", func(t *testing.T) {
		r := Parse("netstat -an\nsomething")
		eq(t, "command", r.Command, "")
		if !strings.Contains(r.CommandError, "Unsupported command") {
			t.Errorf("commandError = %q", r.CommandError)
		}
		eq(t, "errorCount", r.ErrorCount, 1)
		eq(t, "first role", r.Lines[0].Segments[0].Role, RoleError)
		// Output lines after an unsupported command are left skipped.
		for _, s := range r.Lines[1].Segments {
			eq(t, "output role", s.Role, RoleSkipped)
		}
	})

	t.Run("returns an empty, non-error result for blank input", func(t *testing.T) {
		r := Parse("")
		eq(t, "command", r.Command, "")
		eq(t, "commandError", r.CommandError, "")
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
	})
}

const ipA = `ip a
1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue state UNKNOWN group default qlen 1000
    link/loopback 00:00:00:00:00:00 brd 00:00:00:00:00:00
    inet 127.0.0.1/8 scope host lo
       valid_lft forever preferred_lft forever
    inet6 ::1/128 scope host
       valid_lft forever preferred_lft forever
2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000
    link/ether 08:00:27:12:34:56 brd ff:ff:ff:ff:ff:ff
    inet 10.0.5.12/24 brd 10.0.5.255 scope global eth0
       valid_lft forever preferred_lft forever
    inet6 fe80::a00:27ff:fe12:3456/64 scope link
       valid_lft forever preferred_lft forever`

func TestParseIPAddr(t *testing.T) {
	t.Run("imports the real interface, dropping loopback", func(t *testing.T) {
		r := Parse(ipA)
		eq(t, "command", r.Command, CommandIPAddr)
		eq(t, "errorCount", r.ErrorCount, 0)
		if len(r.Interfaces) != 1 {
			t.Fatalf("interfaces = %v", r.Interfaces)
		}
		eth0 := r.Interfaces[0]
		eq(t, "name", eth0.Name, "eth0")
		eq(t, "mac", eth0.MAC, "08:00:27:12:34:56")
		// The link-local fe80:: is dropped; only the routable address stays.
		eq(t, "addresses", eth0.Addresses, []string{"10.0.5.12/24"})
		// lo counts as a skipped interface.
		eq(t, "skippedCount", r.SkippedCount, 1)
		eq(t, "usedCount", r.UsedCount, 1)
	})

	t.Run("highlights the routable address as used and the link-local as skipped", func(t *testing.T) {
		r := Parse(ipA)
		findLine(t, r, func(l ParsedLine) bool {
			s, ok := textWithRole(l, RoleUsed)
			return ok && s == "10.0.5.12/24"
		})
		eqRoles(t, findLine(t, r, rawContains("fe80::")), RoleSkipped)
	})

	t.Run("every line's segments reassemble to the raw line", func(t *testing.T) {
		checkReassembles(t, Parse(ipA))
	})

	t.Run("strips a VLAN @ifN suffix from the interface name", func(t *testing.T) {
		r := Parse("ip a\n3: eth0.10@eth0: <UP> mtu 1500\n    inet 10.0.9.5/24 scope global")
		eq(t, "names", interfaceNames(r), []string{"eth0.10"})
	})

	t.Run("flags an invalid CIDR as an error and blocks (errorCount > 0)", func(t *testing.T) {
		r := Parse("ip a\n2: eth0: <UP>\n    inet 10.0.5.999/24 scope global eth0")
		eq(t, "errorCount", r.ErrorCount, 1)
		eqTextWithRole(t, findLine(t, r, hasError), RoleError, "10.0.5.999/24")
		// The interface had no valid address: not imported.
		eq(t, "interfaces", len(r.Interfaces), 0)
	})

	t.Run("parses multiple real interfaces", func(t *testing.T) {
		r := Parse(`ip a
2: eth0: <UP>
    link/ether 08:00:27:00:00:01 brd ff:ff:ff:ff:ff:ff
    inet 10.0.5.12/24 scope global eth0
3: eth1: <UP>
    link/ether 08:00:27:00:00:02 brd ff:ff:ff:ff:ff:ff
    inet 192.168.50.4/24 scope global eth1`)
		eq(t, "names", interfaceNames(r), []string{"eth0", "eth1"})
		eq(t, "eth1 addresses", r.Interfaces[1].Addresses, []string{"192.168.50.4/24"})
	})

	t.Run("demotes name/mac highlights of an address-less (dropped) interface to skipped", func(t *testing.T) {
		// eth0 is DOWN with no inet line: not imported, so nothing on its
		// lines may be used. eth1 has an address and stays used.
		r := Parse(`ip a
2: eth0: <BROADCAST,MULTICAST> mtu 1500 qdisc noop state DOWN group default qlen 1000
    link/ether 00:1d:c3:00:85:fe brd ff:ff:ff:ff:ff:ff
3: eth1: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc mq state UP group default qlen 1000
    link/ether 6c:b3:11:5e:ac:70 brd ff:ff:ff:ff:ff:ff
    inet 10.1.142.65/24 brd 10.1.142.255 scope global eth1`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "names", interfaceNames(r), []string{"eth1"})
		eq(t, "usedCount", r.UsedCount, 1)
		eq(t, "skippedCount", r.SkippedCount, 1)

		eqRoles(t, findLine(t, r, rawContains("2: eth0")), RoleSkipped)
		eqRoles(t, findLine(t, r, rawContains("00:1d:c3:00:85:fe")), RoleSkipped)
		eqTextWithRole(t, findLine(t, r, rawContains("3: eth1")), RoleUsed, "eth1")
	})

	t.Run("demotes the last interface when it is address-less (flush at end of input)", func(t *testing.T) {
		r := Parse(`ip a
2: eth0: <UP>
    inet 10.0.5.12/24 scope global eth0
3: eth1: <BROADCAST,MULTICAST> mtu 1500 qdisc noop state DOWN
    link/ether 08:00:27:00:00:02 brd ff:ff:ff:ff:ff:ff`)
		eq(t, "names", interfaceNames(r), []string{"eth0"})
		eq(t, "skippedCount", r.SkippedCount, 1)
		eqRoles(t, findLine(t, r, rawContains("3: eth1")), RoleSkipped)
	})

	t.Run("errors on an address with no preceding interface header", func(t *testing.T) {
		r := Parse("ip a\n    inet 10.0.5.12/24 scope global")
		eq(t, "errorCount", r.ErrorCount, 1)
		eq(t, "interfaces", len(r.Interfaces), 0)
	})

	t.Run("drops host-local virtual interfaces (docker0, br-*, virbr0, cni0) by name", func(t *testing.T) {
		// A Docker host: the real eth0 plus docker0 and a custom bridge, both
		// 172.x ranges that collide across hosts.
		r := Parse(`ip a
2: eth0: <UP>
    link/ether 08:00:27:00:00:01 brd ff:ff:ff:ff:ff:ff
    inet 10.0.5.12/24 scope global eth0
3: docker0: <NO-CARRIER,BROADCAST,MULTICAST,UP>
    link/ether 02:42:9b:1a:2c:3d brd ff:ff:ff:ff:ff:ff
    inet 172.17.0.1/16 brd 172.17.255.255 scope global docker0
4: br-1a2b3c4d5e6f: <UP>
    link/ether 02:42:aa:bb:cc:dd brd ff:ff:ff:ff:ff:ff
    inet 172.18.0.1/16 scope global br-1a2b3c4d5e6f
5: virbr0: <UP>
    link/ether 52:54:00:11:22:33 brd ff:ff:ff:ff:ff:ff
    inet 192.168.122.1/24 scope global virbr0`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "names", interfaceNames(r), []string{"eth0"})
		eq(t, "usedCount", r.UsedCount, 1)
		eq(t, "skippedCount", r.SkippedCount, 3)
		// docker0's address line is never used.
		eqRoles(t, findLine(t, r, rawContains("172.17.0.1/16")), RoleSkipped)
	})

	t.Run("drops a virtual interface caught only by its 02:42 MAC OUI", func(t *testing.T) {
		// The name is not in the list; Docker's locally administered OUI is.
		r := Parse(`ip a
2: myveth42: <UP>
    link/ether 02:42:de:ad:be:ef brd ff:ff:ff:ff:ff:ff
    inet 172.20.0.1/16 scope global myveth42`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "skippedCount", r.SkippedCount, 1)
		eqRoles(t, findLine(t, r, rawContains("2: myveth42")), RoleSkipped)
	})

	t.Run("keeps a real bridge named brN that isn't a Docker br-<hex> bridge", func(t *testing.T) {
		// A host bridge (br0) with a normal MAC is imported: only Docker's
		// br-<12 hex> form and the 02:42 OUI are virtual.
		r := Parse(`ip a
2: br0: <UP>
    link/ether 08:00:27:ab:cd:ef brd ff:ff:ff:ff:ff:ff
    inet 10.10.0.1/24 scope global br0`)
		eq(t, "names", interfaceNames(r), []string{"br0"})
	})
}

const ipRo = `ip ro
default via 10.0.5.1 dev eth0 proto dhcp metric 100
10.0.5.0/24 dev eth0 proto kernel scope link src 10.0.5.12 metric 100
10.0.8.0/24 via 10.0.5.1 dev eth0`

func TestParseIPRoute(t *testing.T) {
	t.Run("imports gatewayed routes and maps default to 0.0.0.0/0", func(t *testing.T) {
		r := Parse(ipRo)
		eq(t, "command", r.Command, CommandIPRoute)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", r.Routes, []ParsedRoute{
			{Destination: "0.0.0.0/0", Gateway: "10.0.5.1", Interface: "eth0"},
			{Destination: "10.0.8.0/24", Gateway: "10.0.5.1", Interface: "eth0"},
		})
		// The on-link kernel route is recognized and skipped.
		eq(t, "skippedCount", r.SkippedCount, 1)
		eq(t, "usedCount", r.UsedCount, 2)
	})

	t.Run("highlights destination, gateway, and dev as used", func(t *testing.T) {
		r := Parse(ipRo)
		def := findLine(t, r, rawStartsWith("default"))
		var used []string
		for _, s := range def.Segments {
			if s.Role == RoleUsed {
				used = append(used, s.Text)
			}
		}
		for _, want := range []string{"default", "10.0.5.1", "eth0"} {
			if !slices.Contains(used, want) {
				t.Errorf("used %v lacks %q", used, want)
			}
		}
	})

	t.Run("marks the whole on-link route line as skipped", func(t *testing.T) {
		r := Parse(ipRo)
		eqRoles(t, findLine(t, r, rawStartsWith("10.0.5.0/24")), RoleSkipped)
	})

	t.Run("flags a bad gateway IP as an error", func(t *testing.T) {
		r := Parse("ip ro\ndefault via 10.0.5.999 dev eth0")
		eq(t, "errorCount", r.ErrorCount, 1)
		eqTextWithRole(t, findLine(t, r, hasError), RoleError, "10.0.5.999")
		eq(t, "routes", len(r.Routes), 0)
	})

	t.Run("flags a bad destination as an error", func(t *testing.T) {
		r := Parse("ip ro\nnot-a-cidr via 10.0.5.1 dev eth0")
		eq(t, "errorCount", r.ErrorCount, 1)
		eq(t, "routes", len(r.Routes), 0)
	})

	t.Run("skips special route types (blackhole/unreachable) without erroring", func(t *testing.T) {
		r := Parse("ip ro\nblackhole 10.244.89.64/26 proto 80\nunreachable 10.0.0.0/8")
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", len(r.Routes), 0)
		eq(t, "skippedCount", r.SkippedCount, 2)
	})

	t.Run("skips on-link host routes (bare IP, no gateway) without erroring", func(t *testing.T) {
		// The k8s/calico shape: a bare-IP destination, dev only, no via.
		r := Parse(`ip ro
10.244.89.68 dev calif2a7a17753a scope link
10.244.89.69 dev calif9bf21e7ace scope link`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", len(r.Routes), 0)
		eq(t, "skippedCount", r.SkippedCount, 2)
	})

	t.Run("normalizes a gatewayed bare-IP host route to /32", func(t *testing.T) {
		r := Parse("ip ro\n10.0.9.5 via 10.0.5.1 dev eth0")
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "10.0.9.5/32", Gateway: "10.0.5.1", Interface: "eth0"}})
	})

	t.Run("reassembles every route line verbatim", func(t *testing.T) {
		checkReassembles(t, Parse(ipRo))
	})
}

func TestParseIPv6(t *testing.T) {
	t.Run("handles IPv6 interface addresses and routes", func(t *testing.T) {
		ifaces := Parse("ip a\n2: eth0: <UP>\n    inet6 2001:db8::5/64 scope global")
		if len(ifaces.Interfaces) != 1 {
			t.Fatalf("interfaces = %v", ifaces.Interfaces)
		}
		eq(t, "addresses", ifaces.Interfaces[0].Addresses, []string{"2001:db8::5/64"})

		routes := Parse("ip ro\n2001:db8:8::/64 via 2001:db8::1 dev eth0")
		eq(t, "routes", routes.Routes, []ParsedRoute{{Destination: "2001:db8:8::/64", Gateway: "2001:db8::1", Interface: "eth0"}})
	})
}

func TestDetectLast(t *testing.T) {
	t.Run("recognizes last variants", func(t *testing.T) {
		for _, cmd := range []string{"last", "last -i", "last -F -a", "sudo last -n 50", "lastb"} {
			eq(t, cmd, Parse(cmd).Command, CommandLast)
		}
	})
}

func TestParseLast(t *testing.T) {
	t.Run("parses a remote login: user + source host", func(t *testing.T) {
		line := "alice    pts/0        10.0.5.12        Tue Jun 10 14:02   still logged in"
		r := Parse("last\n" + line)
		eq(t, "command", r.Command, CommandLast)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "alice", From: "10.0.5.12", TTY: "pts/0", LastSeen: "Tue Jun 10 14:02", Count: 1},
		})
		// The user and the source host are used.
		eqTextWithRole(t, r.Lines[1], RoleUsed, "alice")
		eq(t, "reassembled", reassemble(r.Lines[1]), line)
	})

	t.Run("treats a local console login as having no source host", func(t *testing.T) {
		r := Parse("last\nroot     tty1                          Mon Jun  9 09:00 - 09:30  (00:30)")
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "root", From: "", TTY: "tty1", LastSeen: "Mon Jun 9 09:00", Count: 1},
		})
	})

	t.Run("drops reboot/shutdown pseudo-users and the wtmp footer as noise", func(t *testing.T) {
		r := Parse(strings.Join([]string{
			"last",
			"reboot   system boot  5.15.0-generic   Tue Jun 10 12:00   still running",
			"shutdown system down  5.15.0-generic   Tue Jun 10 11:59 - 12:00  (00:01)",
			"",
			"wtmp begins Mon Jun  9 09:00:00 2026",
		}, "\n"))
		eq(t, "logins", len(r.Logins), 0)
		eq(t, "usedCount", r.UsedCount, 0)
		if r.SkippedCount < 3 {
			t.Errorf("skippedCount = %d, want >= 3", r.SkippedCount)
		}
	})

	t.Run("collapses repeated sessions of the same (user, from) into a count", func(t *testing.T) {
		r := Parse(strings.Join([]string{
			"last",
			"alice    pts/0        10.0.5.12        Tue Jun 10 14:02   still logged in",
			"alice    pts/1        10.0.5.12        Tue Jun 10 09:10 - 11:00  (01:50)",
			"alice    pts/0        10.0.9.99        Mon Jun  9 18:00 - 19:00  (01:00)",
		}, "\n"))
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "alice", From: "10.0.5.12", TTY: "pts/0", LastSeen: "Tue Jun 10 14:02", Count: 2},
			{User: "alice", From: "10.0.9.99", TTY: "pts/0", LastSeen: "Mon Jun 9 18:00", Count: 1},
		})
		eq(t, "usedCount", r.UsedCount, 2)
	})

	t.Run("ignores the all-zero placeholder from `last -i` local logins", func(t *testing.T) {
		r := Parse("last -i\nbob      pts/2        0.0.0.0          Wed Jun 11 08:00   still logged in")
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "bob", From: "", TTY: "pts/2", LastSeen: "Wed Jun 11 08:00", Count: 1},
		})
	})

	t.Run("keeps a hostname source (not just IPs)", func(t *testing.T) {
		r := Parse("last\ncarol    pts/3        workstation.corp Thu Jun  5 13:00 - 14:00  (01:00)")
		if len(r.Logins) == 0 {
			t.Fatal("no logins")
		}
		eq(t, "user", r.Logins[0].User, "carol")
		eq(t, "from", r.Logins[0].From, "workstation.corp")
	})

	t.Run("treats localhost / loopback sources as local (no source host)", func(t *testing.T) {
		r := Parse(strings.Join([]string{
			"last",
			"alice    pts/0        localhost        Tue Jun 10 14:02   still logged in",
			"bob      pts/1        localhost.localdomain Tue Jun 10 13:00 - 13:45  (00:45)",
			"carol    pts/2        127.0.0.1        Mon Jun  9 09:00 - 09:30  (00:30)",
		}, "\n"))
		var froms []string
		for _, l := range r.Logins {
			froms = append(froms, l.From)
		}
		eq(t, "froms", froms, []string{"", "", ""})
	})
}

func TestDetectIpconfig(t *testing.T) {
	t.Run("recognizes ipconfig variants, prompts, and the space-less /all", func(t *testing.T) {
		for _, cmd := range []string{
			"ipconfig /all",
			"ipconfig",
			"ipconfig/all",
			"ipconfig.exe /all",
			`C:\Users\admin>ipconfig /all`,
			`PS C:\> ipconfig /all`,
		} {
			eq(t, cmd, Parse(cmd).Command, CommandIpconfig)
		}
	})

	t.Run("does not mistake other windows commands for ipconfig", func(t *testing.T) {
		eq(t, "command", Parse("ipconfigure").Command, "")
	})
}

const ipconfigAll = `ipconfig /all

Windows IP Configuration

   Host Name . . . . . . . . . . . . : DESKTOP-ABC123
   Primary Dns Suffix  . . . . . . . : corp.example.com
   Node Type . . . . . . . . . . . . : Hybrid
   IP Routing Enabled. . . . . . . . : No

Ethernet adapter Ethernet0:

   Connection-specific DNS Suffix  . : corp.example.com
   Description . . . . . . . . . . . : Intel(R) 82574L Gigabit Network Connection
   Physical Address. . . . . . . . . : 00-0C-29-3E-4B-5A
   DHCP Enabled. . . . . . . . . . . : Yes
   Link-local IPv6 Address . . . . . : fe80::1c2a:3b4c:5d6e:7f80%4(Preferred)
   IPv4 Address. . . . . . . . . . . : 10.10.20.15(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Lease Obtained. . . . . . . . . . : Tuesday, June 10, 2025 8:01:23 AM
   Default Gateway . . . . . . . . . : 10.10.20.1
   DHCP Server . . . . . . . . . . . : 10.10.20.1
   DNS Servers . . . . . . . . . . . : 10.10.20.5
                                       10.10.20.6
   NetBIOS over Tcpip. . . . . . . . : Enabled

Tunnel adapter Teredo Tunneling Pseudo-Interface:

   Media State . . . . . . . . . . . : Media disconnected
   Connection-specific DNS Suffix  . :
   Description . . . . . . . . . . . : Microsoft Teredo Tunneling Adapter
   Physical Address. . . . . . . . . : 00-00-00-00-00-00-00-E0`

func TestParseIpconfig(t *testing.T) {
	t.Run("imports the adapter with a CIDR built from address + mask", func(t *testing.T) {
		r := Parse(ipconfigAll)
		eq(t, "command", r.Command, CommandIpconfig)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", r.Interfaces, []ParsedInterface{
			{Name: "Ethernet0", MAC: "00:0c:29:3e:4b:5a", Addresses: []string{"10.10.20.15/24"}},
		})
	})

	t.Run("emits the default gateway as a route through the adapter", func(t *testing.T) {
		r := Parse(ipconfigAll)
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "10.10.20.1", Interface: "Ethernet0"}})
	})

	t.Run("extracts the host name from the global section", func(t *testing.T) {
		r := Parse(ipconfigAll)
		eq(t, "hostname", r.Hostname, "DESKTOP-ABC123")
		// Interface + route + host name.
		eq(t, "usedCount", r.UsedCount, 3)
	})

	t.Run("drops the tunnel adapter as skipped, never imported", func(t *testing.T) {
		r := Parse(ipconfigAll)
		eq(t, "skippedCount", r.SkippedCount, 1)
		eqRoles(t, findLine(t, r, rawStartsWith("Tunnel adapter")), RoleSkipped)
	})

	t.Run("highlights the address (not its (Preferred) suffix) as used", func(t *testing.T) {
		r := Parse(ipconfigAll)
		eqTextWithRole(t, findLine(t, r, rawContains("10.10.20.15")), RoleUsed, "10.10.20.15")
		// The link-local IPv6 stays skipped.
		eqRoles(t, findLine(t, r, rawContains("fe80::")), RoleSkipped)
	})

	t.Run("every line's segments reassemble to the raw line", func(t *testing.T) {
		checkReassembles(t, Parse(ipconfigAll))
	})

	t.Run("pairs multiple IPv4 address/mask pairs on one adapter", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   IPv4 Address. . . . . . . . . . . : 10.0.1.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.0.0`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "addresses", r.Interfaces[0].Addresses, []string{"10.0.0.5/24", "10.0.1.5/16"})
	})

	t.Run("takes the IPv4 gateway from a multi-line Default Gateway (IPv6 first)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : fe80::1%12
                                       10.0.0.1`)
		eq(t, "errorCount", r.ErrorCount, 0)
		// The link-local IPv6 gateway carries no pivot signal: skipped.
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "10.0.0.1", Interface: "Ethernet0"}})
	})

	t.Run("emits both default routes for a dual-stack gateway (routable IPv6 + IPv4)", func(t *testing.T) {
		// A dual-stack host has two default routes, both pivot signal.
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 2001:db8::1
                                       10.0.0.1`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", r.Routes, []ParsedRoute{
			{Destination: "::/0", Gateway: "2001:db8::1", Interface: "Ethernet0"},
			{Destination: "0.0.0.0/0", Gateway: "10.0.0.1", Interface: "Ethernet0"},
		})
	})

	t.Run("flags the first of two consecutive IPv4 addresses (mask never arrived)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   IPv4 Address. . . . . . . . . . . : 10.0.1.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0`)
		eq(t, "errorCount", r.ErrorCount, 1)
		bad := findLine(t, r, hasError)
		if !strings.Contains(bad.Raw, "10.0.0.5") || !strings.Contains(bad.Error, "Subnet Mask") {
			t.Errorf("error line = %+v", bad)
		}
		// The second address, paired, still imports.
		if len(r.Interfaces) == 0 {
			t.Fatal("no interfaces")
		}
		eq(t, "addresses", r.Interfaces[0].Addresses, []string{"10.0.1.5/24"})
	})

	t.Run("keeps a routable IPv6 gateway as a ::/0 route", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv6 Address. . . . . . . . . . . : 2001:db8::5(Preferred)
   Default Gateway . . . . . . . . . : 2001:db8::1`)
		eq(t, "addresses", r.Interfaces[0].Addresses, []string{"2001:db8::5/128"})
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "::/0", Gateway: "2001:db8::1", Interface: "Ethernet0"}})
	})

	t.Run("skips temporary IPv6 addresses (privacy churn)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv6 Address. . . . . . . . . . . : 2001:db8::5(Preferred)
   Temporary IPv6 Address. . . . . . : 2001:db8::abcd(Preferred)`)
		eq(t, "addresses", r.Interfaces[0].Addresses, []string{"2001:db8::5/128"})
	})

	t.Run("drops a media-disconnected ethernet adapter and demotes its lines", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet1:

   Media State . . . . . . . . . . . : Media disconnected
   Description . . . . . . . . . . . : Realtek PCIe GbE Family Controller
   Physical Address. . . . . . . . . : 54-BF-64-0A-1B-2C`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "skippedCount", r.SkippedCount, 1)
		eqRoles(t, findLine(t, r, rawStartsWith("Ethernet adapter")), RoleSkipped)
	})

	t.Run("drops host-side virtual adapters by name (vEthernet) and description (VMware)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter vEthernet (Default Switch):

   Physical Address. . . . . . . . . : 00-15-5D-01-02-03
   IPv4 Address. . . . . . . . . . . : 172.30.96.1(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.240.0

Ethernet adapter VMware Network Adapter VMnet8:

   Description . . . . . . . . . . . : VMware Virtual Ethernet Adapter for VMnet8
   Physical Address. . . . . . . . . : 00-50-56-C0-00-08
   IPv4 Address. . . . . . . . . . . : 192.168.142.1(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0

Ethernet adapter Ethernet0:

   Physical Address. . . . . . . . . : 00-0C-29-AA-BB-CC
   IPv4 Address. . . . . . . . . . . : 10.0.5.20(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "names", interfaceNames(r), []string{"Ethernet0"})
		eq(t, "skippedCount", r.SkippedCount, 2)
		// The VMware adapter's address is never used: its description comes
		// after the header, and the exclusion demotes it.
		eqRoles(t, findLine(t, r, rawContains("192.168.142.1")), RoleSkipped)
	})

	t.Run("skips an APIPA autoconfiguration address and drops the empty adapter", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   Autoconfiguration IPv4 Address. . : 169.254.33.7(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.0.0`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "skippedCount", r.SkippedCount, 1)
	})

	t.Run("flags an IPv4 address with no Subnet Mask line as an error", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Default Gateway . . . . . . . . . : 10.0.0.1`)
		eq(t, "errorCount", r.ErrorCount, 1)
		if bad := findLine(t, r, hasError); !strings.Contains(bad.Error, "Subnet Mask") {
			t.Errorf("error = %q", bad.Error)
		}
		eq(t, "interfaces", len(r.Interfaces), 0)
	})

	t.Run("flags an invalid subnet mask as an error", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.0.255.0`)
		eq(t, "errorCount", r.ErrorCount, 1)
		eq(t, "interfaces", len(r.Interfaces), 0)
	})

	t.Run("parses the pre-Vista key style (IP Address, no /all extras)", func(t *testing.T) {
		r := Parse(`ipconfig
Ethernet adapter Local Area Connection:

   IP Address. . . . . . . . . . . . : 192.168.1.50
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 192.168.1.1`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", r.Interfaces, []ParsedInterface{
			{Name: "Local Area Connection", MAC: "", Addresses: []string{"192.168.1.50/24"}},
		})
		eq(t, "routes", len(r.Routes), 1)
	})

	t.Run("degrades an unsupported display language (Finnish) to all-skipped, zero used, zero errors", func(t *testing.T) {
		r := Parse(`ipconfig /all

Windowsin IP-määritykset

   Isäntänimi  . . . . . . . . . . . : DESKTOP-FI
   Ensisijainen DNS-liite  . . . . . : corp.example.fi

Ethernet-sovitin Ethernet0:

   Fyysinen osoite . . . . . . . . . : 00-0C-29-3E-4B-5A
   IPv4-osoite . . . . . . . . . . . : 10.10.20.15(Ensisijainen)
   Aliverkon peite . . . . . . . . . : 255.255.255.0
   Oletusyhdyskäytävä. . . . . . . . : 10.10.20.1`)
		eq(t, "command", r.Command, CommandIpconfig)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "usedCount", r.UsedCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "routes", len(r.Routes), 0)
	})

	t.Run("parses German and Ukrainian ipconfig /all locales", func(t *testing.T) {
		de := Parse(`ipconfig /all

Windows-IP-Konfiguration

   Hostname  . . . . . . . . . . . . : DESKTOP-DE

Ethernet-Adapter Ethernet0:

   Physische Adresse . . . . . . . . : 00-0C-29-3E-4B-5A
   IPv4-Adresse  . . . . . . . . . . : 10.10.20.15(Bevorzugt)
   Subnetzmaske  . . . . . . . . . . : 255.255.255.0
   Standardgateway . . . . . . . . . : 10.10.20.1`)
		eq(t, "de hostname", de.Hostname, "DESKTOP-DE")
		eq(t, "de interfaces", de.Interfaces, []ParsedInterface{
			{Name: "Ethernet0", MAC: "00:0c:29:3e:4b:5a", Addresses: []string{"10.10.20.15/24"}},
		})
		eq(t, "de routes", de.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "10.10.20.1", Interface: "Ethernet0"}})

		uk := Parse(`ipconfig /all

Налаштування протоколу IP для Windows

   Ім'я комп'ютера . . . . . . . . . : DC-KYIV01

Адаптер Ethernet Ethernet0:

   Фізична адреса. . . . . . . . . . : 00-0C-29-3E-4B-5A
   IPv4-адреса . . . . . . . . . . . : 10.20.30.40(Основний)
   Маска підмережі . . . . . . . . . : 255.255.255.0
   Основний шлюз . . . . . . . . . . : 10.20.30.1`)
		eq(t, "uk hostname", uk.Hostname, "DC-KYIV01")
		eq(t, "uk interfaces", uk.Interfaces, []ParsedInterface{
			{Name: "Ethernet Ethernet0", MAC: "00:0c:29:3e:4b:5a", Addresses: []string{"10.20.30.40/24"}},
		})
		eq(t, "uk routes", uk.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "10.20.30.1", Interface: "Ethernet Ethernet0"}})
	})
}

// ipconfigRU is the paste an operator gets from a Russian-language domain
// controller, through the cmd.exe prompt (Cyrillic in the path).
const ipconfigRU = `C:\Users\Администратор>ipconfig /all

Настройка протокола IP для Windows

   Имя компьютера  . . . . . . . . . : dc-net03
   Основной DNS-суффикс  . . . . . . : ABC.QWE-RT.ER
   Тип узла. . . . . . . . . . . . . : Гибридный
   IP-маршрутизация включена . . . . : Нет
   WINS-прокси включен . . . . . . . : Нет
   Порядок просмотра суффиксов DNS . : ABC.QWE-RT.ER

Адаптер Ethernet Net:

   DNS-суффикс подключения . . . . . :
   Описание. . . . . . . . . . . . . : Microsoft Network Adapter Multiplexor Driver
   Физический адрес. . . . . . . . . : 6C-B3-11-28-88-31
   DHCP включен. . . . . . . . . . . : Нет
   Автонастройка включена. . . . . . : Да
   Локальный IPv6-адрес канала . . . : fe80::9d53:6b10:fae5:8e24%8(Основной)
   IPv4-адрес. . . . . . . . . . . . : 15.3.142.32(Основной)
   Маска подсети . . . . . . . . . . : 255.255.255.0
   Основной шлюз. . . . . . . . . : 15.3.142.254
   IAID DHCPv6 . . . . . . . . . . . : 191673105
   DUID клиента DHCPv6 . . . . . . . : 00-01-00-01-2B-1B-5B-98-6C-B3-11-28-88-31
   DNS-серверы. . . . . . . . . . . : 15.3.113.2
                                       15.3.108.1
                                       15.3.108.2
   NetBios через TCP/IP. . . . . . . . : Включен`

func TestParseIpconfigRussian(t *testing.T) {
	t.Run("imports the interface (name, MAC, CIDR) from the Russian DC paste", func(t *testing.T) {
		r := Parse(ipconfigRU)
		eq(t, "command", r.Command, CommandIpconfig)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", r.Interfaces, []ParsedInterface{
			{Name: "Ethernet Net", MAC: "6c:b3:11:28:88:31", Addresses: []string{"15.3.142.32/24"}},
		})
	})

	t.Run("emits the default gateway as a route, not confusing it with the DNS servers", func(t *testing.T) {
		r := Parse(ipconfigRU)
		// Основной шлюз is a route; DNS-серверы, bare IPv4s too, are not.
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "15.3.142.254", Interface: "Ethernet Net"}})
	})

	t.Run("extracts the host name and counts interface + route + hostname", func(t *testing.T) {
		r := Parse(ipconfigRU)
		eq(t, "hostname", r.Hostname, "dc-net03")
		eq(t, "usedCount", r.UsedCount, 3)
	})

	t.Run("skips the link-local IPv6 and the DHCPv6 DUID (not mistaken for a MAC)", func(t *testing.T) {
		r := Parse(ipconfigRU)
		eqRoles(t, findLine(t, r, rawContains("fe80::")), RoleSkipped)
		eqRoles(t, findLine(t, r, rawContains("00-01-00-01")), RoleSkipped)
	})

	t.Run("every line reassembles verbatim (Cyrillic preserved)", func(t *testing.T) {
		checkReassembles(t, Parse(ipconfigRU))
	})

	t.Run("excludes a Russian tunnel adapter (Туннельный адаптер)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Туннельный адаптер isatap.{GUID}:

   Состояние среды. . . . . . . . . : Среда передачи недоступна.
   Физический адрес. . . . . . . . . : 00-00-00-00-00-00-00-E0`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "skippedCount", r.SkippedCount, 1)
	})

	t.Run("drops a media-disconnected Russian adapter", func(t *testing.T) {
		r := Parse(`ipconfig /all
Адаптер Ethernet Ethernet1:

   Состояние среды. . . . . . . . . : Среда передачи недоступна.
   Физический адрес. . . . . . . . . : 54-BF-64-0A-1B-2C`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "interfaces", len(r.Interfaces), 0)
	})

	t.Run("treats an empty Default Gateway as no route", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . :
   DHCP Server . . . . . . . . . . . : 10.0.0.2`)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", len(r.Routes), 0)
		eq(t, "interfaces", len(r.Interfaces), 1)
	})

	t.Run("ignores a 0.0.0.0 gateway (no default route configured)", func(t *testing.T) {
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   IPv4 Address. . . . . . . . . . . : 10.0.0.5(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 0.0.0.0`)
		eq(t, "routes", len(r.Routes), 0)
		eq(t, "errorCount", r.ErrorCount, 0)
	})

	t.Run("keeps the gateway of an address-less adapter (route survives the iface drop)", func(t *testing.T) {
		// Odd but possible: no address to read, yet a real gateway.
		r := Parse(`ipconfig /all
Ethernet adapter Ethernet0:
   Default Gateway . . . . . . . . . : 10.0.0.1`)
		eq(t, "interfaces", len(r.Interfaces), 0)
		eq(t, "routes", r.Routes, []ParsedRoute{{Destination: "0.0.0.0/0", Gateway: "10.0.0.1", Interface: "Ethernet0"}})
	})
}
