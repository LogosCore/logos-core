package machineimport

import (
	"strings"
	"testing"
)

func TestParseQuser(t *testing.T) {
	const sample = `C:\Users\Administrator>quser
 USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME
>administrator         rdp-tcp#2           2  Active          .  6/10/2026 2:02 PM
 svc_backup                                3  Disc      1+04:12  10.06.2026 09:15
 administrator                             4  Disc         0:15  6/10/2026 11:00 AM
 alice                 console             1  Active      none   2026-06-10 14:02`

	t.Run("imports active and disconnected Windows sessions and folds duplicates", func(t *testing.T) {
		r := Parse(sample)
		eq(t, "command", r.Command, CommandQuser)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "administrator", From: "", TTY: "rdp-tcp#2", LastSeen: "6/10/2026 2:02 PM", Count: 2},
			{User: "svc_backup", From: "", TTY: "", LastSeen: "10.06.2026 09:15", Count: 1},
			{User: "alice", From: "", TTY: "console", LastSeen: "2026-06-10 14:02", Count: 1},
		})
		eq(t, "usedCount", r.UsedCount, 3)
		checkReassembles(t, r)
	})

	t.Run("recognizes query user and localized headers", func(t *testing.T) {
		r := Parse(`PS C:\> query user
 ПОЛЬЗОВАТЕЛЬ          СЕАНС              ID  СОСТОЯНИЕ   ВРЕМЯ ПРОСТОЯ  ВРЕМЯ ВХОДА
>ivan                  rdp-tcp#1           2  Активно          .         10.06.2026 14:02`)
		eq(t, "command", r.Command, CommandQuser)
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "ivan", From: "", TTY: "rdp-tcp#1", LastSeen: "10.06.2026 14:02", Count: 1},
		})
		checkReassembles(t, r)
	})
}

func TestParseNetSession(t *testing.T) {
	const sample = `C:\Windows\system32>net session

Computer               User name            Client Type       Opens Idle time

-------------------------------------------------------------------------------
\\10.10.20.15          ADMINISTRATOR        Windows 2002      2     00:00:14
\\10.10.20.15          ADMINISTRATOR        Windows 2002      1     00:01:00
\\10.10.20.42          svc_sql                                0     00:04:01
\\10.10.20.88          WS01$                Windows 2002      1     00:00:02
\\10.10.20.98                               Windows 2002      0     00:01:30
\\10.10.20.99                                                 0     00:02:11
\\127.0.0.1            localadmin                             1     00:00:05
The command completed successfully.`

	t.Run("imports user SMB sessions with source host and skips machine/anonymous accounts", func(t *testing.T) {
		r := Parse(sample)
		eq(t, "command", r.Command, CommandNetSession)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "ADMINISTRATOR", From: "10.10.20.15", TTY: "smb", LastSeen: "", Count: 2},
			{User: "svc_sql", From: "10.10.20.42", TTY: "smb", LastSeen: "", Count: 1},
			{User: "localadmin", From: "", TTY: "smb", LastSeen: "", Count: 1},
		})
		eq(t, "usedCount", r.UsedCount, 3)
		checkReassembles(t, r)
	})
}

func TestParseRoutePrint(t *testing.T) {
	const sample = `route print
===========================================================================
Interface List
 12...00 0c 29 3e 4b 5a ......Intel(R) 82574L Gigabit Network Connection
  1...........................Software Loopback Interface 1
===========================================================================

IPv4 Route Table
===========================================================================
Active Routes:
Network Destination        Netmask          Gateway       Interface  Metric
          0.0.0.0          0.0.0.0       10.10.20.1     10.10.20.15     25
        10.10.20.0    255.255.255.0         On-link     10.10.20.15    281
       10.10.20.15  255.255.255.255         On-link     10.10.20.15    281
        10.20.0.0      255.255.0.0     10.10.20.254     10.10.20.15     30
        10.40.0.0    255.255.255.0         На связи     10.10.20.15    281
        127.0.0.0        255.0.0.0         On-link         127.0.0.1    331
        224.0.0.0        240.0.0.0         On-link     10.10.20.15    281
  255.255.255.255  255.255.255.255         On-link     10.10.20.15    281
===========================================================================
Persistent Routes:
  Network Address          Netmask  Gateway Address  Metric
        10.20.0.0      255.255.0.0     10.10.20.254       1
        10.30.0.0    255.255.255.0     10.10.20.253       1
===========================================================================

IPv6 Route Table
===========================================================================
Active Routes:
 If Metric Network Destination      Gateway
 12    281 ::/0                     2001:db8::1
  1    331 ::1/128                  On-link
 12    281 fe80::/64                On-link
===========================================================================`

	t.Run("imports IPv4/IPv6 active and persistent gatewayed routes, skipping On-link and localized На связи", func(t *testing.T) {
		r := Parse(sample)
		eq(t, "command", r.Command, CommandRoutePrint)
		eq(t, "errorCount", r.ErrorCount, 0)
		eq(t, "routes", r.Routes, []ParsedRoute{
			{Destination: "0.0.0.0/0", Gateway: "10.10.20.1", Interface: "10.10.20.15"},
			{Destination: "10.20.0.0/16", Gateway: "10.10.20.254", Interface: "10.10.20.15"},
			{Destination: "10.30.0.0/24", Gateway: "10.10.20.253", Interface: ""},
			{Destination: "::/0", Gateway: "2001:db8::1", Interface: ""},
		})
		checkReassembles(t, r)
	})

	t.Run("flags a non-contiguous netmask as an error", func(t *testing.T) {
		r := Parse("route -4 print\n10.20.0.0  255.0.255.0  10.10.20.1  10.10.20.15  10")
		eq(t, "errorCount", r.ErrorCount, 1)
		eq(t, "routes", len(r.Routes), 0)
	})
}

func TestSniffCommandlessOutput(t *testing.T) {
	t.Run("auto-detects raw ip a, ip ro, ipconfig, route print, quser, net session, and last without command line", func(t *testing.T) {
		ipAddrNoCmd := strings.TrimPrefix(ipA, "ip a\n")
		rAddr := Parse(ipAddrNoCmd)
		eq(t, "ip a command", rAddr.Command, CommandIPAddr)
		eq(t, "ip a count", len(rAddr.Interfaces), 1)

		rRoute := Parse("default via 10.0.5.1 dev eth0 proto dhcp\n10.0.8.0/24 via 10.0.5.1 dev eth0")
		eq(t, "ip ro command", rRoute.Command, CommandIPRoute)
		eq(t, "ip ro count", len(rRoute.Routes), 2)

		ipcfgNoCmd := strings.TrimPrefix(ipconfigAll, "ipconfig /all\n")
		rCfg := Parse(ipcfgNoCmd)
		eq(t, "ipconfig command", rCfg.Command, CommandIpconfig)
		eq(t, "ipconfig host", rCfg.Hostname, "DESKTOP-ABC123")

		rWinRoute := Parse("Active Routes:\nNetwork Destination Netmask Gateway Interface Metric\n0.0.0.0 0.0.0.0 10.10.20.1 10.10.20.15 25")
		eq(t, "route print command", rWinRoute.Command, CommandRoutePrint)
		eq(t, "route print count", len(rWinRoute.Routes), 1)

		rWinRouteRU := Parse("Активные маршруты:\nСетевой адрес Маска сети Адрес шлюза Интерфейс Метрика\n0.0.0.0 0.0.0.0 10.10.20.1 10.10.20.15 25")
		eq(t, "localized route print command", rWinRouteRU.Command, CommandRoutePrint)
		eq(t, "localized route print count", len(rWinRouteRU.Routes), 1)

		rQuser := Parse(" USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME\n>alice                 rdp-tcp#1           2  Active          .  6/10/2026 2:02 PM")
		eq(t, "quser command", rQuser.Command, CommandQuser)
		eq(t, "quser count", len(rQuser.Logins), 1)

		rQuserNoArrow := Parse(" administrator         rdp-tcp#2           2  Active          .  6/10/2026 2:02 PM\n svc_backup                                3  Disc      1+04:12  10.06.2026 09:15")
		eq(t, "quser without > or header", rQuserNoArrow.Command, CommandQuser)
		eq(t, "quser without > count", len(rQuserNoArrow.Logins), 2)

		rNet := Parse(`\\10.10.20.15   ADMINISTRATOR   Windows 2002   1   00:00:10`)
		eq(t, "net session command", rNet.Command, CommandNetSession)
		eq(t, "net session count", len(rNet.Logins), 1)

		rLast := Parse("alice    pts/0   10.0.5.12   Tue Jun 10 14:02   still logged in")
		eq(t, "last command", rLast.Command, CommandLast)
		eq(t, "last count", len(rLast.Logins), 1)
	})
}

func TestParseLastLocalesAndEdgeCases(t *testing.T) {
	t.Run("supports localized weekdays, ISO timestamps, and usernames matching weekday names", func(t *testing.T) {
		r := Parse(strings.Join([]string{
			"last",
			"sun      pts/0   10.0.5.12   Tue Jun 10 14:02   still logged in",
			"ivan     pts/1   10.0.5.20   Вт июн 10 09:15 - 11:00  (01:45)",
			"olena    pts/2   10.0.5.30   2026-06-10T14:02:05+02:00   still logged in",
		}, "\n"))
		eq(t, "logins", r.Logins, []ParsedLogin{
			{User: "sun", From: "10.0.5.12", TTY: "pts/0", LastSeen: "Tue Jun 10 14:02", Count: 1},
			{User: "ivan", From: "10.0.5.20", TTY: "pts/1", LastSeen: "Вт июн 10 09:15", Count: 1},
			{User: "olena", From: "10.0.5.30", TTY: "pts/2", LastSeen: "2026-06-10T14:02:05+02:00", Count: 1},
		})
	})
}
