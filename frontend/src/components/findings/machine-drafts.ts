import { makeClientId } from "@/components/findings/credential-key-drafts"
import type {
  LoginInput,
  MachineFieldsFragment,
  NetworkInterfaceInput,
  RouteInput,
} from "@/graphql/gql/graphql"

// Draft state + wire converters for the machine form. Lives apart from the form
// component because react-refresh forbids exporting plain functions from
// component files (same reason credential-key-drafts.ts exists).
//
// Drafts carry a client-only `_id` so React can identify a row across inserts
// and deletes (same trick as KeyDraft); the id is stripped before submit.
// An interface's addresses are edited as ONE newline/comma-separated string
// rather than a nested list editor: CIDRs are short, and operators typically
// paste several at once from `ip a` output.

export interface InterfaceDraft {
  _id: string
  name: string
  mac: string
  addresses: string
}

export interface RouteDraft {
  _id: string
  destination: string
  gateway: string
  interface: string
}

// A user footprint row. `count` is carried from the `last` importer (sessions
// collapsed into this user+from pair) and defaults to 1 for a manual add; it's
// surfaced read-only in the editor, not an input the operator types.
export interface LoginDraft {
  _id: string
  user: string
  from: string
  tty: string
  lastSeen: string
  count: number
}

export interface MachineFormValues {
  hostname: string
  description: string
  os: string
  // Visual identity triple (see DocumentIconValue): emoji XOR lucide icon
  // name, plus an optional color. All empty = OS-derived default glyph.
  emoji: string
  icon: string
  color: string
  interfaces: InterfaceDraft[]
  routes: RouteDraft[]
  logins: LoginDraft[]
}

export function machineFormValuesFromWire(
  machine: MachineFieldsFragment,
): MachineFormValues {
  return {
    hostname: machine.hostname,
    description: machine.description,
    os: machine.os,
    emoji: machine.emoji,
    icon: machine.icon,
    color: machine.color,
    interfaces: machine.interfaces.map((i) => ({
      _id: makeClientId(),
      name: i.name,
      mac: i.mac,
      addresses: i.addresses.join("\n"),
    })),
    routes: machine.routes.map((r) => ({
      _id: makeClientId(),
      destination: r.destination,
      gateway: r.gateway,
      interface: r.interface,
    })),
    logins: machine.logins.map(loginToDraft),
  }
}

// Builds a login row from any source carrying the five footprint fields — the
// wire fragment (edit prefill) or a ParsedLogin from the `last` importer — so
// the projection and the client-id assignment live in exactly one place.
export function loginToDraft(l: {
  user: string
  from: string
  tty: string
  lastSeen: string
  count: number
}): LoginDraft {
  return {
    _id: makeClientId(),
    user: l.user,
    from: l.from,
    tty: l.tty,
    lastSeen: l.lastSeen,
    count: l.count,
  }
}

export function emptyMachineFormValues(): MachineFormValues {
  return {
    hostname: "",
    description: "",
    os: "",
    emoji: "",
    icon: "",
    color: "",
    interfaces: [],
    routes: [],
    logins: [],
  }
}

// Mirrors the backend's normalizeInterfaces: trim everything, split the
// addresses blob on newlines/commas dropping blanks (so a trailing newline
// can't produce a "" address the CIDR parser would reject), and drop rows
// that ended up fully empty.
export function interfaceDraftsToInputs(
  drafts: InterfaceDraft[],
): NetworkInterfaceInput[] {
  const out: NetworkInterfaceInput[] = []
  for (const d of drafts) {
    const name = d.name.trim()
    const mac = d.mac.trim()
    const addresses = splitAddresses(d.addresses)
    if (!name && !mac && addresses.length === 0) continue
    out.push({ name, mac, addresses })
  }
  return out
}

// Mirrors the backend's normalizeRoutes: trim, drop fully-empty rows.
export function routeDraftsToInputs(drafts: RouteDraft[]): RouteInput[] {
  const out: RouteInput[] = []
  for (const d of drafts) {
    const destination = d.destination.trim()
    const gateway = d.gateway.trim()
    const iface = d.interface.trim()
    if (!destination && !gateway && !iface) continue
    out.push({ destination, gateway, interface: iface })
  }
  return out
}

// Mirrors the backend's normalizeLogins: a footprint with no user is
// meaningless (the identity is the whole record), so trim and drop userless
// rows; count falls back to 1.
export function loginDraftsToInputs(drafts: LoginDraft[]): LoginInput[] {
  const out: LoginInput[] = []
  for (const d of drafts) {
    const user = d.user.trim()
    if (!user) continue
    out.push({
      user,
      from: d.from.trim(),
      tty: d.tty.trim(),
      lastSeen: d.lastSeen.trim(),
      count: d.count > 0 ? d.count : 1,
    })
  }
  return out
}

export function splitAddresses(blob: string): string[] {
  return blob
    .split(/[\n,]/)
    .map((a) => a.trim())
    .filter((a) => a.length > 0)
}

// Loose shape checks powering the form's inline hints. Deliberately NOT a
// faithful net.ParseCIDR/ParseIP port — the backend is the source of truth
// and its error lands in the dialog banner; these only catch obvious typos
// before the round-trip.
const CIDR_SHAPE = /^[0-9a-fA-F.:]+\/\d{1,3}$/
const IP_SHAPE = /^[0-9a-fA-F.:]+$/

export function looksLikeCidr(value: string): boolean {
  return CIDR_SHAPE.test(value)
}

export function looksLikeIp(value: string): boolean {
  return IP_SHAPE.test(value)
}

// --- Non-destructive import merging ---
//
// Subsequent Magic paste runs (e.g. `quser` followed by `net session`, or
// `ipconfig /all` followed by `route print`) merge into existing rows by
// natural identity instead of wiping earlier entries. Unfilled placeholder
// rows are dropped when real rows arrive.

export function mergeInterfaceDrafts(
  existing: InterfaceDraft[],
  incoming: InterfaceDraft[],
): InterfaceDraft[] {
  if (incoming.length === 0) return existing
  const out = existing
    .filter(
      (d) =>
        d.name.trim() !== "" ||
        d.mac.trim() !== "" ||
        splitAddresses(d.addresses).length > 0,
    )
    .map((d) => ({ ...d }))

  for (const inc of incoming) {
    const incName = inc.name.trim().toLowerCase()
    const incMac = inc.mac.trim().toLowerCase()
    const match = out.find((d) => {
      const name = d.name.trim().toLowerCase()
      const mac = d.mac.trim().toLowerCase()
      return (incName !== "" && name === incName) || (incMac !== "" && mac === incMac)
    })
    if (match) {
      if (!match.name.trim() && inc.name.trim()) match.name = inc.name.trim()
      if (inc.mac.trim()) match.mac = inc.mac.trim()
      const seen = new Set(splitAddresses(match.addresses))
      const merged = [...splitAddresses(match.addresses)]
      for (const addr of splitAddresses(inc.addresses)) {
        if (!seen.has(addr)) {
          seen.add(addr)
          merged.push(addr)
        }
      }
      match.addresses = merged.join("\n")
    } else {
      out.push(inc)
    }
  }
  return out
}

export function mergeRouteDrafts(
  existing: RouteDraft[],
  incoming: RouteDraft[],
): RouteDraft[] {
  if (incoming.length === 0) return existing
  const out = existing
    .filter((r) => {
      const dest = r.destination.trim()
      const gw = r.gateway.trim()
      const iface = r.interface.trim()
      if (!dest && !gw && !iface) return false
      // Drop the untouched blank row `Add route` prefills ("0.0.0.0/0", "", "").
      if (dest === "0.0.0.0/0" && !gw && !iface) return false
      return true
    })
    .map((r) => ({ ...r }))

  for (const inc of incoming) {
    const key = `${inc.destination.trim().toLowerCase()}|${inc.gateway.trim().toLowerCase()}`
    const match = out.find(
      (r) => `${r.destination.trim().toLowerCase()}|${r.gateway.trim().toLowerCase()}` === key,
    )
    if (match) {
      const curIf = match.interface.trim()
      const nextIf = inc.interface.trim()
      // Prefer a named adapter (`Ethernet0` from ipconfig) over an empty string
      // or a bare local IP (`10.10.20.15` from `route print`).
      if (nextIf && (!curIf || (looksLikeIp(curIf) && !looksLikeIp(nextIf)))) {
        match.interface = nextIf
      }
    } else {
      out.push(inc)
    }
  }
  return out
}

export function mergeLoginDrafts(
  existing: LoginDraft[],
  incoming: LoginDraft[],
): LoginDraft[] {
  if (incoming.length === 0) return existing
  const out = existing.filter((l) => l.user.trim() !== "").map((l) => ({ ...l }))

  for (const inc of incoming) {
    const key = `${inc.user.trim().toLowerCase()}|${inc.from.trim().toLowerCase()}`
    const match = out.find(
      (l) => `${l.user.trim().toLowerCase()}|${l.from.trim().toLowerCase()}` === key,
    )
    if (match) {
      match.count = Math.max(match.count, inc.count)
      if (!match.tty.trim() && inc.tty.trim()) match.tty = inc.tty
      if (!match.lastSeen.trim() && inc.lastSeen.trim()) match.lastSeen = inc.lastSeen
    } else {
      out.push(inc)
    }
  }
  return out
}
