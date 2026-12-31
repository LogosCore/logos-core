import { fsMachineKey } from "@/components/file-browser/file-browser-export"
import { lateness } from "@/components/minion-sessions/sessions-layout"

export type SessionStanding =
  | "live"
  | "late"
  | "unscheduled"
  | "lost"
  | "archived"
  | "closed"

export interface LinkedMachineSession {
  id: string
  number: number
  host?: string | null
  user?: string | null
  state: string
  connected: boolean
  archived: boolean
  connKind?: string | null
  lateAt?: string | null
  lostAt?: string | null
  lastSeenAt?: string | null
}

// Only actively live/late sessions float ahead; disconnected/unscheduled and
// lost sessions share one inactive tier so an old unscheduled session never
// jumps ahead of a much newer session, and every tier sorts by most recently
// seen (`lastSeenAt` desc, then `number` desc).
const STANDING_TIER: Record<SessionStanding, number> = {
  live: 0,
  late: 1,
  unscheduled: 2,
  lost: 2,
  archived: 3,
  closed: 4,
}

function lastSeenMs(s: LinkedMachineSession): number {
  if (!s.lastSeenAt) return -1
  const t = Date.parse(s.lastSeenAt)
  return Number.isFinite(t) ? t : -1
}

export const STANDING_DOT_CLASS: Record<SessionStanding, string> = {
  live: "bg-emerald-500",
  late: "bg-amber-500",
  unscheduled: "border border-muted-foreground/50 bg-transparent",
  lost: "bg-muted-foreground/35",
  archived: "bg-muted-foreground/25",
  closed: "bg-muted-foreground/20",
}

export function sessionStanding(
  s: LinkedMachineSession,
  now: number,
): SessionStanding {
  if (s.state === "CLOSED") return "closed"
  if (s.archived) return "archived"
  if (s.connected) return "live"
  const l = lateness(
    { lateAt: s.lateAt ?? null, lostAt: s.lostAt ?? null, connKind: s.connKind },
    now,
  )
  return l ?? "unscheduled"
}

export function sortMachineSessions<T extends LinkedMachineSession>(
  sessions: readonly T[],
  now: number,
): { session: T; standing: SessionStanding }[] {
  return sessions
    .map((session) => ({
      session,
      standing: sessionStanding(session, now),
      seen: lastSeenMs(session),
    }))
    .sort(
      (a, b) =>
        STANDING_TIER[a.standing] - STANDING_TIER[b.standing] ||
        b.seen - a.seen ||
        b.session.number - a.session.number,
    )
    .map(({ session, standing }) => ({ session, standing }))
}

/**
 * Strips redundant local-machine prefix (`DESKTOP-4VC4EKT\alice` -> `alice`)
 * and `NT AUTHORITY\` (`NT AUTHORITY\SYSTEM` -> `SYSTEM`) so a pill shows the
 * account name instead of truncating inside the machine's own hostname, while
 * keeping distinct AD domains (`CORP\alice` on `DC01`).
 */
export function shortSessionUser(
  user: string | null | undefined,
  machineHostname: string,
  sessionHost?: string | null,
): string {
  const raw = (user ?? "").trim()
  if (!raw) return ""
  const slash = raw.indexOf("\\")
  if (slash <= 0) return raw
  const domain = raw.slice(0, slash).trim()
  const account = raw.slice(slash + 1).trim()
  if (!account) return raw
  const dl = domain.toLowerCase()
  if (dl === "nt authority") return account
  const candidates = [machineHostname, sessionHost ?? ""]
    .map((h) => h.trim().toLowerCase())
    .filter(Boolean)
  for (const h of candidates) {
    const shortHost = h.split(".")[0]
    if (dl === h || (shortHost && dl === shortHost)) {
      return account
    }
  }
  return raw
}

export interface MachineSessionEventSource {
  id: string
  number: number
  machineId?: string | null
  host?: string | null
  user?: string | null
  acting?: { user?: string | null } | null
  state: string
  connected: boolean
  archived: boolean
  connKind?: string | null
  lateAt?: string | null
  lostAt?: string | null
  lastSeenAt?: string | null
}

function toLinkedMachineSession(
  s: MachineSessionEventSource,
): LinkedMachineSession {
  const user = (s.acting?.user ? s.acting.user : s.user) || null
  return {
    id: s.id,
    number: s.number,
    host: s.host || null,
    user,
    state: s.state === "CLOSED" ? "CLOSED" : "OPEN",
    connected: s.connected,
    archived: s.archived,
    connKind: s.connKind ?? null,
    lateAt: s.lateAt ?? null,
    lostAt: s.lostAt ?? null,
    lastSeenAt: s.lastSeenAt ?? null,
  }
}

function sameLinkedSession(
  a: LinkedMachineSession,
  b: LinkedMachineSession,
): boolean {
  return (
    a.id === b.id &&
    a.number === b.number &&
    (a.host ?? null) === (b.host ?? null) &&
    (a.user ?? null) === (b.user ?? null) &&
    a.state === b.state &&
    a.connected === b.connected &&
    a.archived === b.archived &&
    (a.connKind ?? null) === (b.connKind ?? null) &&
    (a.lateAt ?? null) === (b.lateAt ?? null) &&
    (a.lostAt ?? null) === (b.lostAt ?? null) &&
    (a.lastSeenAt ?? null) === (b.lastSeenAt ?? null)
  )
}

/**
 * Folds a minionSessionChanged event into a machine's cached session list.
 * Returns `current` unchanged (same array reference) when the event belongs to
 * another machine or carries no visible diff.
 */
export function patchMachineSessionsFromEvent(
  current: LinkedMachineSession[],
  machineKey: string,
  action: string,
  sessionId: string,
  session: MachineSessionEventSource | null | undefined,
): LinkedMachineSession[] {
  if (!machineKey) return current
  if (action === "DELETED") {
    const idx = current.findIndex((s) => s.id === sessionId)
    return idx === -1 ? current : current.filter((s) => s.id !== sessionId)
  }
  if (!session || session.state === "RESERVED") return current

  const matches = fsMachineKey(session.id, session.machineId) === machineKey
  const idx = current.findIndex((s) => s.id === session.id)
  if (!matches) {
    return idx === -1 ? current : current.filter((s) => s.id !== session.id)
  }

  const next = toLinkedMachineSession(session)
  if (idx === -1) {
    return [next, ...current]
  }
  if (sameLinkedSession(current[idx], next)) {
    return current
  }
  const copy = current.slice()
  copy[idx] = next
  return copy
}
