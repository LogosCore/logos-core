import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import {
  hostAddr,
  ipv4SortKey,
  isLocalNoiseIp,
  isValidCidr,
  networkKey,
  shortIpInZone,
} from "@/lib/topology/cidr"

// Unified Zone & Pivot Network Model (Topology 2.0).
//
// Instead of splitting L2 subnets, L3 routes, and user logins into three
// mutually-blind force-directed hairballs, this model derives the real
// operational architecture in one coherent structure:
//
//   1. Subnet Zones (`zone:<cidr>`): visual enclosures holding their single-
//      homed resident machines in a sorted grid — zero spokes, zero redundant
//      "default route" arrow spam.
//   2. Pivot / Bridge Hosts (`<machine.id>`): multi-zone machines and active
//      gateways promoted outside Zone grids to bridge segments and tiers.
//   3. Frontier Leads (`ugw:<ip>` & `unet:<cidr>`): unknown gateways and
//      unexplored reachable subnets hanging off the pivots/hosts that see them.
//   4. Unmapped Hosts: machines with no interfaces/routes/cross-host logins yet,
//      kept in a clean collapsible tray so they don't pollute the diagram
//      (unless *every* host in the operation is unmapped, in which case they
//      render in an introductory grid).
//   5. Lateral Movement Layer (`IdentityTrack` & `LoginArc`): cross-host and
//      cross-zone credential movement overlaid directly over the real Zones.

export const DEFAULT_ROUTES = new Set(["default", "0.0.0.0/0", "::/0"])

export const WELL_KNOWN_ACCOUNTS: ReadonlySet<string> = new Set([
  "root",
  "daemon",
  "bin",
  "sys",
  "sync",
  "nobody",
  "www-data",
  "sshd",
  "ubuntu",
  "debian",
  "centos",
  "ec2-user",
  "fedora",
  "alpine",
  "kali",
  "vagrant",
  "ansible",
  "pi",
  "git",
  "postgres",
  "mysql",
  "redis",
  "nginx",
  "apache",
  "docker",
  "administrator",
  "guest",
  "defaultaccount",
  "wdagutilityaccount",
  "system",
  "nt authority\\system",
  "local service",
  "network service",
  "admin",
  "user",
  "test",
  "operator",
  "backup",
  "default",
])

export function isWellKnownAccount(user: string): boolean {
  return WELL_KNOWN_ACCOUNTS.has(user.trim().toLowerCase())
}

export const zoneNodeId = (cidr: string) => `zone:${cidr}`
export const unknownGwNodeId = (ip: string) => `ugw:${ip}`
export const unexploredNetNodeId = (cidr: string) => `unet:${cidr}`
export const externalOriginNodeId = (label: string) =>
  `orig:${label.toLowerCase()}`
export const identityTrackId = (user: string) =>
  `identity:${user.trim().toLowerCase()}`

export interface InterfaceMembership {
  iface: string
  ip: string
  cidr: string // normalized subnet CIDR ("10.30.0.0/24")
  rawAddress: string
}

export interface FoldedSubnet {
  iface: string
  ip: string
  cidr: string
}

export type HostRole = "pivot" | "resident" | "unmapped"

export interface HostRecord {
  id: string
  machine: MachineFieldsFragment
  role: HostRole
  /** Assigned when `role === "resident"`. */
  homeZoneId: string | null
  homeIp: string | null
  homeIpShort: string | null
  /** Zones this host attaches to (`>= 2` for multi-homed pivots, `1` for residents). */
  zoneIds: string[]
  memberships: InterfaceMembership[]
  /** Single-member private/tunnel subnets (`tun0`, `docker0`, `cni0`) folded into `+N`. */
  foldedSubnets: FoldedSubnet[]
  isGateway: boolean
}

export interface ZoneResident {
  hostId: string
  machine: MachineFieldsFragment
  iface: string
  ip: string
  ipShort: string
  foldedCount: number
}

export interface ZoneGatewayAttachment {
  pivotId: string
  hostname: string
  iface: string
  ip: string
  ipShort: string
  /** True when at least one host inside this zone routes traffic through this pivot. */
  servesAsGateway: boolean
}

export interface SubnetZone {
  id: string // `zone:<cidr>`
  cidr: string
  residents: ZoneResident[]
  attachedPivots: ZoneGatewayAttachment[]
  totalHostCount: number
}

export interface PivotHost {
  id: string // `machine.id`
  machine: MachineFieldsFragment
  zoneIds: string[]
  foldedSubnets: FoldedSubnet[]
  isGateway: boolean
  /** True when this host has 0 interfaces of its own (standalone routed/login host). */
  standalone: boolean
}

export interface FrontierLead {
  id: string // `ugw:<ip>` | `unet:<cidr>`
  kind: "unknown-gateway" | "unexplored-subnet"
  value: string // IP or CIDR
  /** Known host IDs that route through / reach this lead. */
  viaHostIds: string[]
  /** True when an edge router uses this unknown gateway strictly as default egress. */
  isUpstreamDefault: boolean
}

export interface NetworkEdge {
  id: string
  kind: "zone-link" | "l3-route" | "unknown-gw" | "unexplored"
  /** Macro-node source (`machine.id` for pivots, `zone:<cidr>` for zones, or `ugw:<ip>`). */
  source: string
  /** Macro-node target. */
  target: string
  /** Specific resident host inside `source` Zone if an edge originates from one resident (e.g. `dc02 -> unknown gw`). */
  viaResidentId: string | null
  label: string | null
  /** Full list of destination CIDRs / interface bindings represented by this edge. */
  details: string[]
  dashed: boolean
  directed: boolean
  /** Gateway marker on `zone-link` edges when residents route out via this pivot. */
  isGatewayLink: boolean
}

export interface ExternalOrigin {
  id: string // `orig:<lower>`
  label: string
  targetHostIds: string[]
  users: string[]
}

export interface LoginHop {
  user: string
  wellKnown: boolean
  fromLabel: string // source hostname, unknown origin label, or "(local)"
  fromNodeId: string | null // `machine.id` or `orig:<lower>`
  toHostId: string
  toHostname: string
  toZoneId: string | null
  fromZoneId: string | null
  count: number
  lastSeen: string
  tty: string
}

export interface IdentityTrack {
  id: string // `identity:<lower>`
  user: string
  wellKnown: boolean
  hostIds: string[] // distinct destination hosts where account logged in
  sourceHostIds: string[] // distinct known origin hosts
  externalOriginIds: string[] // distinct unknown `orig:*` origins
  zoneIds: string[] // distinct zones touched (origin or destination)
  hops: LoginHop[]
  totalCount: number
  /** Single host, no remote origin — quiet local account. */
  localOnly: boolean
  /** Crosses 2+ distinct subnet zones (highest lateral-movement signal). */
  crossZone: boolean
}

export interface LoginArc {
  id: string
  /** Anchor ID: `machine.id` (pivot or resident chip!) or `orig:<lower>`. */
  sourceId: string
  /** Destination `machine.id` (pivot or resident chip!). */
  targetId: string
  users: { user: string; wellKnown: boolean; count: number }[]
  crossZone: boolean
}

export interface NetworkStats {
  totalMachines: number
  mappedHosts: number
  unmappedHosts: number
  zones: number
  pivots: number
  unknownGateways: number
  unexploredSubnets: number
  identities: number
  sharedIdentities: number
  externalOrigins: number
}

export interface NetworkTopology {
  zones: SubnetZone[]
  pivots: PivotHost[]
  frontier: FrontierLead[]
  unmapped: MachineFieldsFragment[]
  /** True when 0 hosts had network data so unmapped hosts are shown as standalone cards. */
  showingUnmappedOnCanvas: boolean
  edges: NetworkEdge[]
  identities: IdentityTrack[]
  externalOrigins: ExternalOrigin[]
  loginArcs: LoginArc[]
  hostById: Map<string, HostRecord>
  zoneById: Map<string, SubnetZone>
  frontierById: Map<string, FrontierLead>
  stats: NetworkStats
}

function pushUnique<T>(arr: T[], item: T): void {
  if (!arr.includes(item)) arr.push(item)
}

export function deriveNetworkTopology(
  machines: ReadonlyArray<MachineFieldsFragment>,
  hiddenUsers: ReadonlySet<string> = new Set(),
): NetworkTopology {
  // 1. Index all interface IPs (including loopbacks only for ownership lookup,
  //    excluding loopbacks/link-local from subnet zones) and lowercased hostnames.
  const ipOwner = new Map<string, string>()
  const hostByName = new Map<string, string>()
  const membershipsByHost = new Map<string, InterfaceMembership[]>()
  const allSubnets = new Map<string, { cidr: string; hostIds: string[] }>()

  for (const m of machines) {
    const name = m.hostname.trim().toLowerCase()
    if (name && !hostByName.has(name)) hostByName.set(name, m.id)

    const list: InterfaceMembership[] = []
    const seenNetIface = new Set<string>()
    for (const iface of m.interfaces) {
      for (const raw of iface.addresses) {
        const ip = hostAddr(raw)
        if (ip && !isLocalNoiseIp(raw) && !ipOwner.has(ip)) {
          ipOwner.set(ip, m.id)
        }
        if (isLocalNoiseIp(raw)) continue
        const cidr = networkKey(raw)
        if (!cidr || !ip) continue

        const dedupeKey = `${cidr}|${iface.name}|${ip}`
        if (seenNetIface.has(dedupeKey)) continue
        seenNetIface.add(dedupeKey)
        list.push({ iface: iface.name, ip, cidr, rawAddress: raw })

        const sub = allSubnets.get(cidr) ?? { cidr, hostIds: [] }
        pushUnique(sub.hostIds, m.id)
        allSubnets.set(cidr, sub)
      }
    }
    membershipsByHost.set(m.id, list)
  }

  // 2. Scan routes to discover which known machines act as gateways for others,
  //    which machines have outbound routes, and which subnets are referenced.
  const gatewayHostIds = new Set<string>()
  const hostsWithRoutes = new Set<string>()
  const routedTargetSubnets = new Set<string>()

  for (const m of machines) {
    for (const r of m.routes) {
      const gw = r.gateway.trim()
      if (!gw) continue
      const gwIp = hostAddr(gw) ?? gw
      const ownerId = ipOwner.get(gwIp)
      if (ownerId === m.id) continue // self-gateway noise

      hostsWithRoutes.add(m.id)
      if (ownerId) gatewayHostIds.add(ownerId)

      const dest = r.destination.trim()
      if (!DEFAULT_ROUTES.has(dest) && isValidCidr(dest)) {
        const net = networkKey(dest)
        if (net) routedTargetSubnets.add(net)
      }
    }
  }

  // 3. Scan logins to identify hosts participating in cross-host lateral movement
  //    even if their interfaces haven't been enumerated yet.
  const hostsInCrossLogins = new Set<string>()
  for (const m of machines) {
    for (const l of m.logins ?? []) {
      const user = l.user.trim()
      const from = l.from.trim()
      if (!user || !from) continue
      const fromIp = hostAddr(from)
      const srcHostId =
        (fromIp ? ipOwner.get(fromIp) : undefined) ??
        hostByName.get(from.toLowerCase())
      if (srcHostId && srcHostId !== m.id) {
        hostsInCrossLogins.add(srcHostId)
        hostsInCrossLogins.add(m.id)
      } else if (!srcHostId) {
        hostsInCrossLogins.add(m.id)
      }
    }
  }

  // 4. Decide which subnets become visual Zones vs folded single-host local
  //    interfaces (`tun0`, `docker0`, `cni0`).
  //    - Every shared subnet (`>= 2` hosts) is a Zone.
  //    - Every single-host subnet explicitly targeted by another host's route is a Zone.
  //    - For a non-gateway host that sits ONLY on single-host subnets, its first
  //      subnet becomes its home Zone and any extra single-host subnets fold into `+N`.
  const activeZoneCidrs = new Set<string>()
  for (const [cidr, sub] of allSubnets) {
    if (sub.hostIds.length >= 2 || routedTargetSubnets.has(cidr)) {
      activeZoneCidrs.add(cidr)
    }
  }
  for (const m of machines) {
    const mems = membershipsByHost.get(m.id) ?? []
    if (mems.length === 0) continue
    const sharedCount = mems.filter((x) => activeZoneCidrs.has(x.cidr)).length
    if (sharedCount === 0 && !gatewayHostIds.has(m.id)) {
      activeZoneCidrs.add(mems[0].cidr)
    }
  }

  // 5. Classify every machine into `"pivot" | "resident" | "unmapped"`.
  const hostById = new Map<string, HostRecord>()
  const unmapped: MachineFieldsFragment[] = []

  for (const m of machines) {
    const mems = membershipsByHost.get(m.id) ?? []
    const zoneCidrs: string[] = []
    const foldedSubnets: FoldedSubnet[] = []

    for (const mem of mems) {
      if (activeZoneCidrs.has(mem.cidr)) {
        pushUnique(zoneCidrs, mem.cidr)
      } else {
        if (!foldedSubnets.some((f) => f.cidr === mem.cidr && f.iface === mem.iface)) {
          foldedSubnets.push({ iface: mem.iface, ip: mem.ip, cidr: mem.cidr })
        }
      }
    }

    const zoneIds = zoneCidrs.map(zoneNodeId)
    const isGateway = gatewayHostIds.has(m.id)
    const hasNetworkPresence =
      mems.length > 0 ||
      hostsWithRoutes.has(m.id) ||
      hostsInCrossLogins.has(m.id)

    let role: HostRole
    let homeZoneId: string | null = null
    let homeIp: string | null = null
    let homeIpShort: string | null = null

    if (!hasNetworkPresence) {
      role = "unmapped"
      unmapped.push(m)
    } else if (isGateway || zoneIds.length >= 2 || zoneIds.length === 0) {
      // Note: a gateway host that only had private 1-member subnets (`zoneIds.length === 0`
      // while `mems.length > 0`) keeps its interfaces in `foldedSubnets` and
      // renders cleanly as a promoted Pivot card!
      role = "pivot"
    } else {
      role = "resident"
      const zCidr = zoneCidrs[0]
      homeZoneId = zoneNodeId(zCidr)
      const primaryMem = mems.find((x) => x.cidr === zCidr) ?? mems[0]
      homeIp = primaryMem?.ip ?? null
      homeIpShort = homeIp ? shortIpInZone(homeIp, zCidr) : null
    }

    hostById.set(m.id, {
      id: m.id,
      machine: m,
      role,
      homeZoneId,
      homeIp,
      homeIpShort,
      zoneIds,
      memberships: mems,
      foldedSubnets,
      isGateway,
    })
  }

  // Fallback: if *every* machine in the operation is unmapped (0 interfaces,
  // 0 routes, 0 remote logins), promote them onto the canvas as standalone
  // cards so a brand-new operation still shows its hosts cleanly.
  let showingUnmappedOnCanvas = false
  if (unmapped.length > 0 && unmapped.length === machines.length) {
    showingUnmappedOnCanvas = true
    for (const m of unmapped) {
      const rec = hostById.get(m.id)!
      rec.role = "pivot"
    }
    unmapped.length = 0
  }

  // 6. Build SubnetZone objects & PivotHost objects.
  //    Determine which pivots actually serve as routed gateways for residents
  //    inside each Zone so we can badge their `zone-link` cleanly.
  const zoneGatewayUsage = new Set<string>() // `${zoneId}|${pivotId}`
  for (const m of machines) {
    const rec = hostById.get(m.id)!
    for (const r of m.routes) {
      const gw = r.gateway.trim()
      if (!gw) continue
      const gwIp = hostAddr(gw) ?? gw
      const ownerId = ipOwner.get(gwIp)
      if (!ownerId || ownerId === m.id) continue
      const ownerRec = hostById.get(ownerId)
      if (!ownerRec) continue

      for (const zId of rec.zoneIds) {
        if (ownerRec.zoneIds.includes(zId)) {
          zoneGatewayUsage.add(`${zId}|${ownerId}`)
        }
      }
    }
  }

  const zones: SubnetZone[] = []
  const zoneById = new Map<string, SubnetZone>()
  const sortedZoneCidrs = [...activeZoneCidrs].sort(
    (a, b) => ipv4SortKey(a.split("/")[0]) - ipv4SortKey(b.split("/")[0]),
  )

  for (const cidr of sortedZoneCidrs) {
    const zId = zoneNodeId(cidr)
    const sub = allSubnets.get(cidr)
    if (!sub) continue

    const residents: ZoneResident[] = []
    const attachedPivots: ZoneGatewayAttachment[] = []

    for (const hId of sub.hostIds) {
      const rec = hostById.get(hId)
      if (!rec) continue
      const mem = rec.memberships.find((x) => x.cidr === cidr)
      if (!mem) continue

      if (rec.role === "resident" && rec.homeZoneId === zId) {
        residents.push({
          hostId: hId,
          machine: rec.machine,
          iface: mem.iface,
          ip: mem.ip,
          ipShort: shortIpInZone(mem.ip, cidr),
          foldedCount: rec.foldedSubnets.length,
        })
      } else if (rec.role === "pivot") {
        attachedPivots.push({
          pivotId: hId,
          hostname: rec.machine.hostname,
          iface: mem.iface,
          ip: mem.ip,
          ipShort: shortIpInZone(mem.ip, cidr),
          servesAsGateway: zoneGatewayUsage.has(`${zId}|${hId}`),
        })
      }
    }

    // Sort residents in natural IP order (.10, .11, .12, .42).
    residents.sort(
      (a, b) =>
        ipv4SortKey(a.ip) - ipv4SortKey(b.ip) ||
        a.machine.hostname.localeCompare(b.machine.hostname),
    )

    // Keep zone only if it actually holds at least one resident or pivot
    if (residents.length === 0 && attachedPivots.length === 0) continue

    const zone: SubnetZone = {
      id: zId,
      cidr,
      residents,
      attachedPivots,
      totalHostCount: residents.length + attachedPivots.length,
    }
    zones.push(zone)
    zoneById.set(zId, zone)
  }

  const pivots: PivotHost[] = []
  for (const m of machines) {
    const rec = hostById.get(m.id)!
    if (rec.role !== "pivot") continue
    pivots.push({
      id: m.id,
      machine: m,
      zoneIds: rec.zoneIds.filter((z) => zoneById.has(z)),
      foldedSubnets: rec.foldedSubnets,
      isGateway: rec.isGateway,
      standalone: rec.memberships.length === 0,
    })
  }

  // 7. Derive Structural Zone Links, Deduped Cross-Routes, and Frontier Leads.
  const edges: NetworkEdge[] = []
  const frontierById = new Map<string, FrontierLead>()

  // 7a. Pivot <-> Zone links (`zone-link`)
  for (const zone of zones) {
    for (const att of zone.attachedPivots) {
      const label = att.iface ? `${att.iface} ${att.ipShort}` : att.ipShort
      edges.push({
        id: `zl:${att.pivotId}->${zone.id}`,
        kind: "zone-link",
        source: att.pivotId,
        target: zone.id,
        viaResidentId: null,
        label,
        details: [`${att.hostname} (${att.iface || "iface"}: ${att.ip})`],
        dashed: false,
        directed: false,
        isGatewayLink: att.servesAsGateway,
      })
    }
  }

  // 7b. L3 routes, Unknown Gateways, and Unexplored Subnets
  const l3Accum = new Map<
    string,
    {
      source: string
      target: string
      viaResidentId: string | null
      dests: string[]
      allDefault: boolean
    }
  >()
  const ugwAccum = new Map<
    string,
    {
      gwIp: string
      viaHostIds: string[]
      hasNonDefault: boolean
      hasPivotDefault: boolean
    }
  >()
  const ugwEdgeAccum = new Map<
    string,
    {
      source: string
      target: string
      viaResidentId: string | null
      dests: string[]
      allDefault: boolean
    }
  >()
  const unetAccum = new Map<string, { cidr: string; viaHostIds: string[] }>()
  const unetEdgeSet = new Set<string>()

  const macroIdOfHost = (hId: string): string => {
    const rec = hostById.get(hId)
    if (rec?.role === "resident" && rec.homeZoneId && zoneById.has(rec.homeZoneId)) {
      return rec.homeZoneId
    }
    return hId
  }

  for (const m of machines) {
    const rec = hostById.get(m.id)!
    if (rec.role === "unmapped") continue
    const srcMacro = macroIdOfHost(m.id)

    for (const r of m.routes) {
      const gw = r.gateway.trim()
      if (!gw) continue
      const gwIp = hostAddr(gw) ?? gw
      const ownerId = ipOwner.get(gwIp)
      if (ownerId === m.id) continue

      const dest = r.destination.trim()
      const isDefault = DEFAULT_ROUTES.has(dest)
      const destNet = !isDefault && isValidCidr(dest) ? networkKey(dest) : null
      const destDisplay = isDefault ? "default" : (destNet ?? (dest || "route"))

      if (ownerId) {
        const ownerRec = hostById.get(ownerId)
        const tgtMacro = macroIdOfHost(ownerId)

        // Unexplored reachable subnet hanging off the known gateway pivot!
        if (destNet && !allSubnets.has(destNet)) {
          const unetId = unexploredNetNodeId(destNet)
          const entry = unetAccum.get(unetId) ?? { cidr: destNet, viaHostIds: [] }
          pushUnique(entry.viaHostIds, ownerId)
          unetAccum.set(unetId, entry)

          const ueKey = `${tgtMacro}->${unetId}`
          if (!unetEdgeSet.has(ueKey)) {
            unetEdgeSet.add(ueKey)
            edges.push({
              id: `un:${ueKey}`,
              kind: "unexplored",
              source: tgtMacro,
              target: unetId,
              viaResidentId: null,
              label: null,
              details: [`Reachable via ${ownerRec?.machine.hostname ?? ownerId}`],
              dashed: true,
              directed: true,
              isGatewayLink: false,
            })
          }
        }

        // Skip redundant LAN route edges when `m` and gateway `ownerId` share
        // an active Zone (their connection is already drawn by the Zone + its
        // `zone-link` to `ownerId`!).
        const sharesActiveZone = rec.zoneIds.some(
          (zId) => zoneById.has(zId) && ownerRec?.zoneIds.includes(zId),
        )
        if (sharesActiveZone || srcMacro === tgtMacro) continue

        const key = `${srcMacro}->${tgtMacro}`
        const cur = l3Accum.get(key) ?? {
          source: srcMacro,
          target: tgtMacro,
          viaResidentId: rec.role === "resident" ? m.id : null,
          dests: [],
          allDefault: true,
        }
        pushUnique(cur.dests, destDisplay)
        if (!isDefault) cur.allDefault = false
        l3Accum.set(key, cur)
      } else {
        // Unknown gateway lead!
        const ugwId = unknownGwNodeId(gwIp)
        const gEntry = ugwAccum.get(ugwId) ?? {
          gwIp,
          viaHostIds: [],
          hasNonDefault: false,
          hasPivotDefault: false,
        }
        pushUnique(gEntry.viaHostIds, m.id)
        if (!isDefault) gEntry.hasNonDefault = true
        if (isDefault && rec.role === "pivot") gEntry.hasPivotDefault = true
        ugwAccum.set(ugwId, gEntry)

        const eKey = `${srcMacro}->${ugwId}`
        const cur = ugwEdgeAccum.get(eKey) ?? {
          source: srcMacro,
          target: ugwId,
          viaResidentId: rec.role === "resident" ? m.id : null,
          dests: [],
          allDefault: true,
        }
        pushUnique(cur.dests, destDisplay)
        if (!isDefault) cur.allDefault = false
        ugwEdgeAccum.set(eKey, cur)
      }
    }
  }

  const formatRouteLabel = (dests: string[], allDefault: boolean): string | null => {
    if (allDefault) return null // dashed line already encodes default route!
    const specific = dests.filter((d) => d !== "default")
    if (specific.length === 0) return null
    return specific.length === 1
      ? specific[0]
      : `${specific[0]} +${specific.length - 1}`
  }

  for (const [key, item] of l3Accum) {
    edges.push({
      id: `l3:${key}`,
      kind: "l3-route",
      source: item.source,
      target: item.target,
      viaResidentId: item.viaResidentId,
      label: formatRouteLabel(item.dests, item.allDefault),
      details: item.dests,
      dashed: item.allDefault,
      directed: true,
      isGatewayLink: false,
    })
  }

  const frontier: FrontierLead[] = []
  for (const [ugwId, g] of ugwAccum) {
    const lead: FrontierLead = {
      id: ugwId,
      kind: "unknown-gateway",
      value: g.gwIp,
      viaHostIds: g.viaHostIds,
      isUpstreamDefault: g.hasPivotDefault && !g.hasNonDefault,
    }
    frontier.push(lead)
    frontierById.set(ugwId, lead)
  }
  for (const [unetId, u] of unetAccum) {
    const lead: FrontierLead = {
      id: unetId,
      kind: "unexplored-subnet",
      value: u.cidr,
      viaHostIds: u.viaHostIds,
      isUpstreamDefault: false,
    }
    frontier.push(lead)
    frontierById.set(unetId, lead)
  }

  for (const [key, item] of ugwEdgeAccum) {
    const lead = frontierById.get(item.target)
    const isUpstream = lead?.isUpstreamDefault ?? false
    const residentPrefix =
      item.viaResidentId
        ? `${hostById.get(item.viaResidentId)?.machine.hostname ?? ""}`
        : ""
    const routePart = formatRouteLabel(item.dests, item.allDefault)
    const label =
      residentPrefix && routePart
        ? `${residentPrefix} · ${routePart}`
        : routePart || (residentPrefix ? `via ${residentPrefix}` : null)

    edges.push({
      id: `ug:${key}`,
      kind: "unknown-gw",
      source: item.source,
      target: item.target,
      viaResidentId: item.viaResidentId,
      label: isUpstream ? null : label,
      details: item.dests,
      dashed: true,
      directed: true,
      isGatewayLink: false,
    })
  }

  // 8. Derive Lateral Movement Tracks, External Login Origins, and Jump Arcs.
  const tracksById = new Map<string, IdentityTrack>()
  const extOriginsById = new Map<string, ExternalOrigin>()
  const arcsByKey = new Map<string, LoginArc>()
  let totalAllIdentities = 0
  const allIdentityNames = new Set<string>()

  for (const m of machines) {
    const dstRec = hostById.get(m.id)!
    const dstZone = dstRec.homeZoneId ?? dstRec.zoneIds[0] ?? null

    for (const l of m.logins ?? []) {
      const user = l.user.trim()
      if (!user) continue
      const lower = user.toLowerCase()
      allIdentityNames.add(lower)
      if (hiddenUsers.has(lower)) continue

      const wellKnown = isWellKnownAccount(user)
      const tId = identityTrackId(user)
      let track = tracksById.get(tId)
      if (!track) {
        track = {
          id: tId,
          user,
          wellKnown,
          hostIds: [],
          sourceHostIds: [],
          externalOriginIds: [],
          zoneIds: [],
          hops: [],
          totalCount: 0,
          localOnly: false,
          crossZone: false,
        }
        tracksById.set(tId, track)
      }

      pushUnique(track.hostIds, m.id)
      for (const zId of dstRec.zoneIds) {
        if (zoneById.has(zId)) pushUnique(track.zoneIds, zId)
      }

      const rawFrom = l.from.trim()
      let fromNodeId: string | null = null
      let fromLabel = "(local)"
      let fromZoneId: string | null = null

      if (rawFrom && !isLocalNoiseIp(rawFrom)) {
        const fromIp = hostAddr(rawFrom)
        const srcHostId =
          (fromIp ? ipOwner.get(fromIp) : undefined) ??
          hostByName.get(rawFrom.toLowerCase())

        if (srcHostId) {
          if (srcHostId !== m.id) {
            fromNodeId = srcHostId
            const srcRec = hostById.get(srcHostId)
            fromLabel = srcRec?.machine.hostname ?? rawFrom
            fromZoneId = srcRec?.homeZoneId ?? srcRec?.zoneIds[0] ?? null
            pushUnique(track.sourceHostIds, srcHostId)
            for (const zId of srcRec?.zoneIds ?? []) {
              if (zoneById.has(zId)) pushUnique(track.zoneIds, zId)
            }
          } else {
            fromLabel = `${m.hostname} (self)`
          }
        } else {
          const origLabel = fromIp ?? rawFrom
          const origId = externalOriginNodeId(origLabel)
          fromNodeId = origId
          fromLabel = origLabel
          pushUnique(track.externalOriginIds, origId)

          const ext = extOriginsById.get(origId) ?? {
            id: origId,
            label: origLabel,
            targetHostIds: [],
            users: [],
          }
          pushUnique(ext.targetHostIds, m.id)
          pushUnique(ext.users, user)
          extOriginsById.set(origId, ext)
        }
      }

      const count = Math.max(1, l.count || 1)
      track.totalCount += count
      track.hops.push({
        user,
        wellKnown,
        fromLabel,
        fromNodeId,
        toHostId: m.id,
        toHostname: m.hostname,
        toZoneId: dstZone,
        fromZoneId,
        count,
        lastSeen: l.lastSeen ?? "",
        tty: l.tty ?? "",
      })

      if (fromNodeId && fromNodeId !== m.id) {
        const arcKey = `${fromNodeId}->${m.id}`
        const crossZone =
          fromNodeId.startsWith("orig:") ||
          (fromZoneId !== null && dstZone !== null && fromZoneId !== dstZone) ||
          !sharesAnyZone(hostById.get(fromNodeId), dstRec)
        let arc = arcsByKey.get(arcKey)
        if (!arc) {
          arc = {
            id: `arc:${arcKey}`,
            sourceId: fromNodeId,
            targetId: m.id,
            users: [],
            crossZone,
          }
          arcsByKey.set(arcKey, arc)
        }
        if (crossZone) arc.crossZone = true
        const existingUser = arc.users.find(
          (u) => u.user.toLowerCase() === lower,
        )
        if (existingUser) existingUser.count += count
        else arc.users.push({ user, wellKnown, count })
      }
    }
  }

  totalAllIdentities = allIdentityNames.size

  const identities = [...tracksById.values()]
  for (const t of identities) {
    t.localOnly =
      t.hostIds.length <= 1 &&
      t.sourceHostIds.length === 0 &&
      t.externalOriginIds.length === 0
    t.crossZone =
      t.zoneIds.length >= 2 || t.externalOriginIds.length > 0
  }

  // Rank identities by lateral-movement blast radius:
  // cross-zone -> non-local -> distinct touched hosts -> custom before well-known.
  identities.sort((a, b) => {
    if (a.localOnly !== b.localOnly) return a.localOnly ? 1 : -1
    if (a.crossZone !== b.crossZone) return a.crossZone ? -1 : 1
    if (b.zoneIds.length !== a.zoneIds.length)
      return b.zoneIds.length - a.zoneIds.length
    const aReach = a.hostIds.length + a.sourceHostIds.length
    const bReach = b.hostIds.length + b.sourceHostIds.length
    if (bReach !== aReach) return bReach - aReach
    if (a.wellKnown !== b.wellKnown) return a.wellKnown ? 1 : -1
    return a.user.localeCompare(b.user)
  })

  const sharedIdentities = identities.filter((t) => !t.localOnly).length
  const externalOrigins = [...extOriginsById.values()]
  const loginArcs = [...arcsByKey.values()]

  const stats: NetworkStats = {
    totalMachines: machines.length,
    mappedHosts: machines.length - unmapped.length,
    unmappedHosts: unmapped.length,
    zones: zones.length,
    pivots: pivots.length,
    unknownGateways: [...ugwAccum.keys()].length,
    unexploredSubnets: [...unetAccum.keys()].length,
    identities: totalAllIdentities,
    sharedIdentities,
    externalOrigins: externalOrigins.length,
  }

  return {
    zones,
    pivots,
    frontier,
    unmapped,
    showingUnmappedOnCanvas,
    edges,
    identities,
    externalOrigins,
    loginArcs,
    hostById,
    zoneById,
    frontierById,
    stats,
  }
}

function sharesAnyZone(
  a: HostRecord | undefined,
  b: HostRecord | undefined,
): boolean {
  if (!a || !b) return false
  return a.zoneIds.some((z) => b.zoneIds.includes(z))
}
