import { describe, expect, it } from "vitest"
import {
  patchMachineSessionsFromEvent,
  sessionStanding,
  shortSessionUser,
  sortMachineSessions,
  type LinkedMachineSession,
  type MachineSessionEventSource,
} from "./machine-sessions-utils"

const NOW = Date.parse("2026-12-31T12:00:00Z")

function sess(
  number: number,
  overrides: Partial<LinkedMachineSession> = {},
): LinkedMachineSession {
  return {
    id: `s-${number}`,
    number,
    host: "DESKTOP-4VC4EKT",
    user: "DESKTOP-4VC4EKT\\alice",
    state: "OPEN",
    connected: false,
    archived: false,
    connKind: "reverse-call",
    lateAt: null,
    lostAt: null,
    lastSeenAt: "2026-12-31T11:59:00Z",
    ...overrides,
  }
}

describe("sessionStanding & sortMachineSessions", () => {
  it("distinguishes live, late, lost, archived, and closed instead of marking every OPEN session green", () => {
    const live = sess(10, { lateAt: "2026-12-31T12:05:00Z", lostAt: "2026-12-31T12:15:00Z" })
    const late = sess(12, { lateAt: "2026-12-31T11:58:00Z", lostAt: "2026-12-31T12:10:00Z" })
    const lost = sess(15, { lateAt: "2026-12-31T11:00:00Z", lostAt: "2026-12-31T11:10:00Z" })
    const archived = sess(18, { archived: true, lateAt: "2026-12-31T12:05:00Z" })
    const closed = sess(20, { state: "CLOSED" })

    expect(sessionStanding(live, NOW)).toBe("live")
    expect(sessionStanding(late, NOW)).toBe("late")
    expect(sessionStanding(lost, NOW)).toBe("lost")
    expect(sessionStanding(archived, NOW)).toBe("archived")
    expect(sessionStanding(closed, NOW)).toBe("closed")

    const sorted = sortMachineSessions([closed, lost, archived, late, live], NOW)
    expect(sorted.map((x) => x.session.number)).toEqual([10, 12, 15, 18, 20])
  })

  it("orders inactive sessions by lastSeenAt desc rather than letting an older unscheduled session jump ahead", () => {
    const oldUnscheduled = sess(124, {
      lateAt: null,
      lostAt: null,
      lastSeenAt: "2026-12-29T08:00:00Z",
    })
    const lostOlderSeen = sess(183, {
      lateAt: "2026-12-31T10:00:00Z",
      lostAt: "2026-12-31T10:05:00Z",
      lastSeenAt: "2026-12-31T10:00:00Z",
    })
    const lostMostRecentSeen = sess(182, {
      lateAt: "2026-12-31T11:30:00Z",
      lostAt: "2026-12-31T11:35:00Z",
      lastSeenAt: "2026-12-31T11:29:00Z",
    })

    const sorted = sortMachineSessions(
      [oldUnscheduled, lostOlderSeen, lostMostRecentSeen],
      NOW,
    )
    expect(sorted.map((x) => x.session.number)).toEqual([182, 183, 124])
  })
})

describe("shortSessionUser", () => {
  it("strips local machine hostname and NT AUTHORITY prefixes while preserving AD domain prefixes", () => {
    expect(shortSessionUser("DESKTOP-4VC4EKT\\operator", "DESKTOP-4VC4EKT")).toBe("operator")
    expect(shortSessionUser("dc01\\admin", "dc01.corp.local")).toBe("admin")
    expect(shortSessionUser("NT AUTHORITY\\SYSTEM", "DESKTOP-4VC4EKT")).toBe("SYSTEM")
    expect(shortSessionUser("CORP\\da_alice", "dc01.corp.local")).toBe("CORP\\da_alice")
    expect(shortSessionUser("root", "web01")).toBe("root")
  })
})

describe("patchMachineSessionsFromEvent", () => {
  const KEY = "smbios-uuid:d5ae7456-84ca-4245-9ed3-7d1177481eac"

  function eventSession(
    number: number,
    overrides: Partial<MachineSessionEventSource> = {},
  ): MachineSessionEventSource {
    return {
      id: `s-${number}`,
      number,
      machineId: KEY,
      host: "DESKTOP-4VC4EKT",
      user: "DESKTOP-4VC4EKT\\alice",
      acting: null,
      state: "OPEN",
      connected: false,
      archived: false,
      connKind: "reverse-call",
      lateAt: "2026-12-31T12:05:00Z",
      lostAt: "2026-12-31T12:15:00Z",
      lastSeenAt: "2026-12-31T12:00:00Z",
      ...overrides,
    }
  }

  it("updates check-in timestamps, acting user, and archived/closed state in place", () => {
    const current = [sess(182), sess(183)]
    const updated = patchMachineSessionsFromEvent(
      current,
      KEY,
      "UPDATED",
      "s-182",
      eventSession(182, {
        connected: true,
        acting: { user: "NT AUTHORITY\\SYSTEM" },
        lastSeenAt: "2026-12-31T12:00:05Z",
      }),
    )

    expect(updated).not.toBe(current)
    expect(updated[0]).toMatchObject({
      id: "s-182",
      connected: true,
      user: "NT AUTHORITY\\SYSTEM",
      lastSeenAt: "2026-12-31T12:00:05Z",
    })
    // Unchanged duplicate event returns the exact same array reference.
    const repeat = patchMachineSessionsFromEvent(
      updated,
      KEY,
      "UPDATED",
      "s-182",
      eventSession(182, {
        connected: true,
        acting: { user: "NT AUTHORITY\\SYSTEM" },
        lastSeenAt: "2026-12-31T12:00:05Z",
      }),
    )
    expect(repeat).toBe(updated)
  })

  it("inserts newly opened sessions for the same machine and ignores other machines", () => {
    const current = [sess(182)]
    const other = patchMachineSessionsFromEvent(
      current,
      KEY,
      "CREATED",
      "s-999",
      eventSession(999, { machineId: "smbios-uuid:other" }),
    )
    expect(other).toBe(current)

    const added = patchMachineSessionsFromEvent(
      current,
      KEY,
      "CREATED",
      "s-184",
      eventSession(184, { connected: true }),
    )
    expect(added.map((s) => s.number)).toEqual([184, 182])

    const removed = patchMachineSessionsFromEvent(
      added,
      KEY,
      "DELETED",
      "s-182",
      null,
    )
    expect(removed.map((s) => s.number)).toEqual([184])
  })
})
