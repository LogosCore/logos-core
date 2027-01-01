import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { osLabel } from "@/components/minion-sessions/os-icon"
import type { NetworkTopology } from "@/lib/topology/zone-model"

// Topology search over the Unified Zone & Pivot model.
//
// Supports substring matching (default) and exact `"quoted"` token matching
// across every mapped machine (Pivot or Zone Resident), Subnet Zone CIDR,
// Frontier Lead (Unknown Gateway IP / Unexplored Subnet CIDR), External Login
// Origin, and Unmapped machine.

export interface ParsedQuery {
  term: string
  exact: boolean
}

export function parseSearchQuery(raw: string): ParsedQuery | null {
  const trimmed = raw.trim()
  if (!trimmed) return null
  if (
    trimmed.length >= 2 &&
    trimmed.startsWith('"') &&
    trimmed.endsWith('"')
  ) {
    const inner = trimmed.slice(1, -1).trim().toLowerCase()
    return inner ? { term: inner, exact: true } : null
  }
  return { term: trimmed.toLowerCase(), exact: false }
}

export function matchesSearchQuery(
  token: string | null | undefined,
  q: ParsedQuery,
): boolean {
  if (!token) return false
  const lower = token.trim().toLowerCase()
  if (!lower) return false
  return q.exact ? lower === q.term : lower.includes(q.term)
}

function machineMatches(m: MachineFieldsFragment, q: ParsedQuery): boolean {
  if (matchesSearchQuery(m.hostname, q)) return true
  if (matchesSearchQuery(m.machineKey, q)) return true
  if (matchesSearchQuery(m.os, q) || matchesSearchQuery(osLabel(m.os), q)) return true
  if (matchesSearchQuery(m.description, q)) return true
  for (const iface of m.interfaces) {
    if (matchesSearchQuery(iface.name, q) || matchesSearchQuery(iface.mac, q)) return true
    for (const addr of iface.addresses) {
      if (matchesSearchQuery(addr, q)) return true
      // Also allow exact IP match without `/prefix` (`"10.1.142.1"` matches `10.1.142.1/24`)
      const slash = addr.indexOf("/")
      if (slash > 0 && matchesSearchQuery(addr.slice(0, slash), q)) return true
    }
  }
  for (const r of m.routes) {
    if (matchesSearchQuery(r.destination, q) || matchesSearchQuery(r.gateway, q)) return true
  }
  for (const l of m.logins ?? []) {
    if (matchesSearchQuery(l.user, q) || matchesSearchQuery(l.from, q)) return true
  }
  return false
}

export function matchNetworkTopology(
  topology: NetworkTopology,
  rawQuery: string,
  includeExternalOrigins = false,
): string[] {
  const q = parseSearchQuery(rawQuery)
  if (!q) return []

  const matches: string[] = []
  const seen = new Set<string>()
  const add = (id: string) => {
    if (!seen.has(id)) {
      seen.add(id)
      matches.push(id)
    }
  }

  // 1. Mapped hosts (Pivots & Zone Residents)
  for (const pivot of topology.pivots) {
    if (machineMatches(pivot.machine, q)) add(pivot.id)
  }
  for (const zone of topology.zones) {
    if (matchesSearchQuery(zone.cidr, q)) add(zone.id)
    for (const res of zone.residents) {
      if (machineMatches(res.machine, q)) add(res.hostId)
    }
  }

  // 2. Frontier leads
  for (const lead of topology.frontier) {
    if (matchesSearchQuery(lead.value, q)) add(lead.id)
  }

  // 3. External origins (when visible)
  if (includeExternalOrigins) {
    for (const orig of topology.externalOrigins) {
      if (
        matchesSearchQuery(orig.label, q) ||
        orig.users.some((u) => matchesSearchQuery(u, q))
      ) {
        add(orig.id)
      }
    }
  }

  return matches
}
