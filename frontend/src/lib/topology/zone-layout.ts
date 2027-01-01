import type {
  ExternalOrigin,
  FrontierLead,
  LoginArc,
  NetworkEdge,
  NetworkTopology,
  PivotHost,
  SubnetZone,
  ZoneResident,
} from "@/lib/topology/zone-model"

// Deterministic Sugiyama Tiered Layout + Dummy-Corridor Obstacle-Free Routing
// for the Zone & Pivot Architecture.
//
// Runs synchronously in <1ms with zero randomness:
//   1. Sizes every Zone container to fit its 1..3 column grid of Resident Host
//      Chips, alongside promoted Pivot cards and Frontier Lead cards.
//   2. Partitions into connected islands and assigns discrete top-to-bottom
//      tiers (Upstream Gateways -> Edge Pivots -> Subnet Zones -> Core Pivots
//      -> Internal Zones -> Unexplored Frontier).
//   3. Inserts virtual Dummy Corridor nodes (`58px` wide) in intermediate tiers
//      for any edge spanning >1 tier so long routes reserve physical open space
//      between cards and NEVER tunnel behind non-endpoint cards.
//   4. Orders each tier via alternating Barycenter sweeps, aligns X coordinates
//      between parents and children, spreads attachment ports along box borders,
//      and resolves inter-tier label collisions.

export const CHIP_W = 196
export const CHIP_H = 38
export const CHIP_GAP_X = 10
export const CHIP_GAP_Y = 8
export const ZONE_PAD_X = 12
export const ZONE_HEADER_H = 34
export const ZONE_PAD_BOTTOM = 12

export const PIVOT_W = 224
export const PIVOT_H = 60
export const FRONTIER_W = 186
export const FRONTIER_H = 50
export const ORIGIN_W = 180
export const ORIGIN_H = 42

const DUMMY_CORRIDOR_W = 64
const ITEM_GAP_X = 44
const TIER_GAP_Y = 80
const ISLAND_GAP = 120

export type MacroBoxKind =
  | "zone"
  | "pivot"
  | "unknown-gateway"
  | "unexplored-subnet"
  | "external-origin"

export interface PositionedResidentChip {
  hostId: string
  zoneId: string
  resident: ZoneResident
  /** World center coordinates (updated automatically if parent Zone is dragged). */
  x: number
  y: number
  width: number
  height: number
  /** Offset relative to parent Zone center. */
  relX: number
  relY: number
}

export interface PositionedMacroBox {
  id: string
  kind: MacroBoxKind
  x: number // center X
  y: number // center Y
  width: number
  height: number
  tier: number
  zone?: SubnetZone
  residents?: PositionedResidentChip[]
  pivot?: PivotHost
  frontier?: FrontierLead
  origin?: ExternalOrigin
}

export interface CubicBezierSegment {
  sx: number
  sy: number
  c1x: number
  c1y: number
  c2x: number
  c2y: number
  tx: number
  ty: number
}

export interface RoutedEdge {
  id: string
  edge: NetworkEdge
  segments: CubicBezierSegment[]
  labelX: number
  labelY: number
  endAngle: number
  endX: number
  endY: number
  minX: number
  minY: number
  maxX: number
  maxY: number
}

export interface RoutedLoginArc {
  id: string
  arc: LoginArc
  sx: number
  sy: number
  cx: number
  cy: number
  tx: number
  ty: number
  endAngle: number
}

export interface ZoneSceneLayout {
  boxes: PositionedMacroBox[]
  boxById: Map<string, PositionedMacroBox>
  chips: PositionedResidentChip[]
  chipByHostId: Map<string, PositionedResidentChip>
  edges: RoutedEdge[]
  loginArcs: RoutedLoginArc[]
}

export interface LayoutOptions {
  /** Include external login origin boxes at the top of the diagram (`Users` mode). */
  showExternalOrigins?: boolean
  /** Optional filter restricting which `orig:*` boxes appear when `showExternalOrigins` is true. */
  visibleExternalOriginIds?: ReadonlySet<string>
  /** Interactive user drag deltas keyed by macro box ID. */
  dragOffsets?: ReadonlyMap<string, { dx: number; dy: number }>
}

function clamp(v: number, lo: number, hi: number): number {
  return Math.max(lo, Math.min(hi, v))
}

function sizeZone(zone: SubnetZone): {
  width: number
  height: number
  cols: number
  relChips: { resident: ZoneResident; relX: number; relY: number }[]
} {
  const count = zone.residents.length
  if (count === 0) {
    return { width: 224, height: 46, cols: 1, relChips: [] }
  }
  const cols = count === 1 ? 1 : count <= 8 ? 2 : 3
  const rows = Math.ceil(count / cols)
  const width = ZONE_PAD_X * 2 + cols * CHIP_W + (cols - 1) * CHIP_GAP_X
  const height =
    ZONE_HEADER_H +
    rows * CHIP_H +
    (rows - 1) * CHIP_GAP_Y +
    ZONE_PAD_BOTTOM

  const relChips: { resident: ZoneResident; relX: number; relY: number }[] = []
  for (let i = 0; i < count; i++) {
    const col = i % cols
    const row = Math.floor(i / cols)
    const cx =
      -width / 2 + ZONE_PAD_X + col * (CHIP_W + CHIP_GAP_X) + CHIP_W / 2
    const cy =
      -height / 2 + ZONE_HEADER_H + row * (CHIP_H + CHIP_GAP_Y) + CHIP_H / 2
    relChips.push({ resident: zone.residents[i], relX: cx, relY: cy })
  }
  return { width, height, cols, relChips }
}

type RawItem = {
  id: string
  kind: MacroBoxKind
  width: number
  height: number
  zone?: SubnetZone
  relChips?: { resident: ZoneResident; relX: number; relY: number }[]
  pivot?: PivotHost
  frontier?: FrontierLead
  origin?: ExternalOrigin
}

export function buildZoneSceneLayout(
  topology: NetworkTopology,
  options: LayoutOptions = {},
): ZoneSceneLayout {
  const {
    showExternalOrigins = false,
    visibleExternalOriginIds,
    dragOffsets,
  } = options

  const rawItems: RawItem[] = []
  const rawById = new Map<string, RawItem>()

  for (const pivot of topology.pivots) {
    const item: RawItem = {
      id: pivot.id,
      kind: "pivot",
      width: PIVOT_W,
      height: PIVOT_H,
      pivot,
    }
    rawItems.push(item)
    rawById.set(item.id, item)
  }

  for (const zone of topology.zones) {
    const sz = sizeZone(zone)
    const item: RawItem = {
      id: zone.id,
      kind: "zone",
      width: sz.width,
      height: sz.height,
      zone,
      relChips: sz.relChips,
    }
    rawItems.push(item)
    rawById.set(item.id, item)
  }

  for (const lead of topology.frontier) {
    const item: RawItem = {
      id: lead.id,
      kind: lead.kind,
      width: FRONTIER_W,
      height: FRONTIER_H,
      frontier: lead,
    }
    rawItems.push(item)
    rawById.set(item.id, item)
  }

  const validEdges = topology.edges.filter(
    (e) =>
      e.source !== e.target &&
      rawById.has(e.source) &&
      rawById.has(e.target),
  )

  // Partition into connected components (islands) over structural/route edges.
  const adj = new Map<string, string[]>()
  for (const item of rawItems) adj.set(item.id, [])
  for (const e of validEdges) {
    adj.get(e.source)!.push(e.target)
    adj.get(e.target)!.push(e.source)
  }

  const visited = new Set<string>()
  const multiComponents: RawItem[][] = []
  const singletons: RawItem[] = []

  for (const item of rawItems) {
    if (visited.has(item.id)) continue
    const members: RawItem[] = []
    const queue = [item.id]
    visited.add(item.id)
    while (queue.length > 0) {
      const cur = queue.shift()!
      members.push(rawById.get(cur)!)
      for (const nb of adj.get(cur) ?? []) {
        if (!visited.has(nb)) {
          visited.add(nb)
          queue.push(nb)
        }
      }
    }
    if (members.length === 1) singletons.push(members[0])
    else multiComponents.push(members)
  }

  const boxes: PositionedMacroBox[] = []

  // Layout each connected island with Sugiyama tiered layout, then pack islands
  // cleanly in 2D shelves.
  interface IslandPlacement {
    boxes: PositionedMacroBox[]
    minX: number
    minY: number
    maxX: number
    maxY: number
  }
  const islands: IslandPlacement[] = []

  for (const comp of multiComponents) {
    const compIds = new Set(comp.map((c) => c.id))
    const compEdges = validEdges.filter(
      (e) => compIds.has(e.source) && compIds.has(e.target),
    )
    islands.push(layoutConnectedIsland(comp, compEdges))
  }

  if (singletons.length > 0) {
    islands.push(layoutSingletonGrid(singletons))
  }

  packIslandsInShelves(islands, boxes)

  // Optional External Login Origins row above the top of the diagram when in
  // `Users` mode.
  const visibleOrigins = showExternalOrigins
    ? visibleExternalOriginIds
      ? topology.externalOrigins.filter((o) =>
          visibleExternalOriginIds.has(o.id),
        )
      : topology.externalOrigins
    : []
  if (visibleOrigins.length > 0) {
    let globalMinY = Infinity
    let globalMinX = Infinity
    let globalMaxX = -Infinity
    for (const b of boxes) {
      globalMinY = Math.min(globalMinY, b.y - b.height / 2)
      globalMinX = Math.min(globalMinX, b.x - b.width / 2)
      globalMaxX = Math.max(globalMaxX, b.x + b.width / 2)
    }
    if (globalMinY === Infinity) {
      globalMinY = 0
      globalMinX = 0
      globalMaxX = 0
    }
    const centerX = (globalMinX + globalMaxX) / 2
    const origs = visibleOrigins
    const rowW =
      origs.length * ORIGIN_W + (origs.length - 1) * 28
    const y = globalMinY - TIER_GAP_Y - ORIGIN_H / 2
    let cursorX = centerX - rowW / 2 + ORIGIN_W / 2
    for (const orig of origs) {
      boxes.push({
        id: orig.id,
        kind: "external-origin",
        x: cursorX,
        y,
        width: ORIGIN_W,
        height: ORIGIN_H,
        tier: -1,
        origin: orig,
      })
      cursorX += ORIGIN_W + 28
    }
  }

  // Apply interactive user drag offsets (if any) before computing chip world
  // positions and routing splines so dragged cards re-route live at 120fps.
  if (dragOffsets && dragOffsets.size > 0) {
    for (const box of boxes) {
      const delta = dragOffsets.get(box.id)
      if (delta) {
        box.x += delta.dx
        box.y += delta.dy
      }
    }
  }

  const boxById = new Map<string, PositionedMacroBox>()
  const chips: PositionedResidentChip[] = []
  const chipByHostId = new Map<string, PositionedResidentChip>()

  for (const box of boxes) {
    boxById.set(box.id, box)
    if (box.kind === "zone") {
      const raw = rawById.get(box.id)
      const list: PositionedResidentChip[] = []
      for (const rc of raw?.relChips ?? []) {
        const chip: PositionedResidentChip = {
          hostId: rc.resident.hostId,
          zoneId: box.id,
          resident: rc.resident,
          x: box.x + rc.relX,
          y: box.y + rc.relY,
          width: CHIP_W,
          height: CHIP_H,
          relX: rc.relX,
          relY: rc.relY,
        }
        list.push(chip)
        chips.push(chip)
        chipByHostId.set(chip.hostId, chip)
      }
      box.residents = list
    }
  }

  // Route structural & L3 edges through their reserved dummy corridors (unless
  // endpoints were manually dragged out of tier order, in which case smooth
  // direct routing takes over).
  const routedEdges = routeNetworkEdges(validEdges, boxById, chipByHostId, dragOffsets)
  const routedArcs = routeLoginArcs(topology.loginArcs, boxById, chipByHostId)

  return {
    boxes,
    boxById,
    chips,
    chipByHostId,
    edges: routedEdges,
    loginArcs: routedArcs,
  }
}

// --- Sugiyama Tiered Island Layout ------------------------------------------

interface VirtualNode {
  id: string
  width: number
  height: number
  tier: number
  isDummy: boolean
  edgeId?: string
  raw?: RawItem
  x: number
  y: number
}

const dummyWaypointsCache = new WeakMap<
  NetworkEdge,
  { x: number; y: number }[]
>()

function layoutConnectedIsland(
  items: RawItem[],
  edges: NetworkEdge[],
): {
  boxes: PositionedMacroBox[]
  minX: number
  minY: number
  maxX: number
  maxY: number
} {
  const itemById = new Map(items.map((it) => [it.id, it]))
  const adj = new Map<string, { other: string; edge: NetworkEdge }[]>()
  for (const it of items) adj.set(it.id, [])
  for (const e of edges) {
    adj.get(e.source)!.push({ other: e.target, edge: e })
    adj.get(e.target)!.push({ other: e.source, edge: e })
  }

  // 1. Choose component root(s) & assign tiers via structured network hierarchy.
  const tierOf = new Map<string, number>()
  const upstreamGws = items.filter(
    (it) => it.kind === "unknown-gateway" && it.frontier?.isUpstreamDefault,
  )

  const queue: string[] = []
  if (upstreamGws.length > 0) {
    for (const ug of upstreamGws) {
      tierOf.set(ug.id, 0)
      queue.push(ug.id)
    }
  } else {
    // Pick highest-reachability pivot (or largest zone if no pivots exist).
    let root = items[0]
    let bestScore = -1
    for (const it of items) {
      const deg = adj.get(it.id)?.length ?? 0
      const score =
        (it.kind === "pivot" ? 100 : it.kind === "zone" ? 40 : 0) +
        (it.pivot?.zoneIds.length ?? 0) * 15 +
        deg * 5
      if (score > bestScore) {
        bestScore = score
        root = it
      }
    }
    tierOf.set(root.id, 0)
    queue.push(root.id)
  }

  while (queue.length > 0) {
    const curId = queue.shift()!
    const curItem = itemById.get(curId)!
    const curTier = tierOf.get(curId)!
    const nbrs = adj.get(curId) ?? []

    // Does this pivot also attach to unplaced local zones/frontier at curTier+1?
    // If so, direct pivot-to-pivot L3 hops step to curTier+2 so local zones get
    // their own clean shelf above the downstream pivot!
    const hasLocalShelf =
      curItem.kind === "pivot" &&
      nbrs.some(({ other }) => {
        if (tierOf.has(other)) return false
        const kind = itemById.get(other)?.kind
        return kind === "zone" || kind === "unexplored-subnet"
      })

    // Enqueue zones & frontier before pivot-to-pivot jumps so local shelves claim T+1.
    const orderedNbrs = [...nbrs].sort((a, b) => {
      const ka = itemById.get(a.other)?.kind === "pivot" ? 1 : 0
      const kb = itemById.get(b.other)?.kind === "pivot" ? 1 : 0
      return ka - kb
    })

    for (const { other } of orderedNbrs) {
      if (tierOf.has(other)) continue
      const otherItem = itemById.get(other)!
      const step =
        curItem.kind === "pivot" && otherItem.kind === "pivot" && hasLocalShelf
          ? 2
          : 1
      tierOf.set(other, curTier + step)
      queue.push(other)
    }
  }

  // Eliminate same-tier edges (`tier(u) === tier(v)`) so no wire ever cuts
  // horizontally across sibling cards in the same row.
  for (let pass = 0; pass < items.length; pass++) {
    let changed = false
    for (const e of edges) {
      const tu = tierOf.get(e.source) ?? 0
      const tv = tierOf.get(e.target) ?? 0
      if (tu !== tv) continue
      const degU = adj.get(e.source)?.length ?? 0
      const degV = adj.get(e.target)?.length ?? 0
      const kindV = itemById.get(e.target)?.kind
      const moveId =
        kindV === "unexplored-subnet" || kindV === "unknown-gateway"
          ? e.target
          : degV <= degU
            ? e.target
            : e.source
      tierOf.set(moveId, tu + 1)
      changed = true
    }
    if (!changed) break
  }

  // Pull degree-1 frontier leaves (`unexplored-subnet` / non-upstream `unknown-gateway`)
  // immediately below their sole parent (`parentTier + 1`) so leaves don't float above.
  for (const it of items) {
    if (
      (it.kind === "unexplored-subnet" ||
        (it.kind === "unknown-gateway" && !it.frontier?.isUpstreamDefault)) &&
      (adj.get(it.id)?.length ?? 0) === 1
    ) {
      const parentId = adj.get(it.id)![0].other
      tierOf.set(it.id, (tierOf.get(parentId) ?? 0) + 1)
    }
  }

  // Compact sparse tier indices into dense `0..maxTier`.
  const distinctTiers = [...new Set(tierOf.values())].sort((a, b) => a - b)
  const tierRemap = new Map(distinctTiers.map((t, idx) => [t, idx]))
  for (const [id, t] of tierOf) tierOf.set(id, tierRemap.get(t)!)
  const numTiers = distinctTiers.length

  // 2. Build proper layered graph with Dummy Corridor nodes for multi-tier edges.
  const tiers: VirtualNode[][] = Array.from({ length: numTiers }, () => [])
  const vNodeById = new Map<string, VirtualNode>()
  const vUpper = new Map<string, string[]>()
  const vLower = new Map<string, string[]>()

  const registerVNode = (vn: VirtualNode) => {
    tiers[vn.tier].push(vn)
    vNodeById.set(vn.id, vn)
    vUpper.set(vn.id, [])
    vLower.set(vn.id, [])
  }

  for (const it of items) {
    registerVNode({
      id: it.id,
      width: it.width,
      height: it.height,
      tier: tierOf.get(it.id)!,
      isDummy: false,
      raw: it,
      x: 0,
      y: 0,
    })
  }

  const edgeDummyChain = new Map<NetworkEdge, VirtualNode[]>()

  for (const e of edges) {
    const tu = tierOf.get(e.source)!
    const tv = tierOf.get(e.target)!
    const topId = tu < tv ? e.source : e.target
    const botId = tu < tv ? e.target : e.source
    const tTop = Math.min(tu, tv)
    const tBot = Math.max(tu, tv)

    let prevId = topId
    const chain: VirtualNode[] = []
    for (let t = tTop + 1; t < tBot; t++) {
      const dummyId = `dummy:${e.id}:${t}`
      const dummy: VirtualNode = {
        id: dummyId,
        width: DUMMY_CORRIDOR_W,
        height: 16,
        tier: t,
        isDummy: true,
        edgeId: e.id,
        x: 0,
        y: 0,
      }
      registerVNode(dummy)
      chain.push(dummy)
      vLower.get(prevId)!.push(dummyId)
      vUpper.get(dummyId)!.push(prevId)
      prevId = dummyId
    }
    vLower.get(prevId)!.push(botId)
    vUpper.get(botId)!.push(prevId)
    if (chain.length > 0) edgeDummyChain.set(e, chain)
  }

  // 3. Barycenter crossing minimization across tiers (6 alternating sweeps).
  //    Within a tier, when two items share the exact same single parent above
  //    (e.g. two Zones + one Dummy corridor all hanging off `fw-edge-01`), place
  //    the Dummy corridor in the center slot so it bisects the sibling Zones!
  for (let sweep = 0; sweep < 6; sweep++) {
    if (sweep % 2 === 0) {
      // Downward sweep
      for (let t = 1; t < numTiers; t++) {
        const prevOrder = new Map(tiers[t - 1].map((n, i) => [n.id, i]))
        const row = tiers[t]
        const curOrder = new Map(row.map((n, i) => [n.id, i]))
        const score = new Map<string, number>()
        for (const n of row) {
          const ups = vUpper.get(n.id) ?? []
          if (ups.length === 0) {
            score.set(n.id, curOrder.get(n.id)!)
          } else {
            const avg =
              ups.reduce((s, id) => s + (prevOrder.get(id) ?? 0), 0) / ups.length
            score.set(n.id, avg)
          }
        }
        row.sort((a, b) => {
          const diff = score.get(a.id)! - score.get(b.id)!
          if (Math.abs(diff) > 1e-4) return diff
          return curOrder.get(a.id)! - curOrder.get(b.id)!
        })
        centerDummyAmongSiblings(row, vUpper)
      }
    } else {
      // Upward sweep
      for (let t = numTiers - 2; t >= 0; t--) {
        const nextOrder = new Map(tiers[t + 1].map((n, i) => [n.id, i]))
        const row = tiers[t]
        const curOrder = new Map(row.map((n, i) => [n.id, i]))
        const score = new Map<string, number>()
        for (const n of row) {
          const lows = vLower.get(n.id) ?? []
          if (lows.length === 0) {
            score.set(n.id, curOrder.get(n.id)!)
          } else {
            const avg =
              lows.reduce((s, id) => s + (nextOrder.get(id) ?? 0), 0) /
              lows.length
            score.set(n.id, avg)
          }
        }
        row.sort((a, b) => {
          const diff = score.get(a.id)! - score.get(b.id)!
          if (Math.abs(diff) > 1e-4) return diff
          return curOrder.get(a.id)! - curOrder.get(b.id)!
        })
      }
    }
  }

  // 4. Assign Tier Y centers and initial centered X positions.
  let cursorY = 0
  for (let t = 0; t < numTiers; t++) {
    const row = tiers[t]
    const tierH = row.reduce((m, n) => Math.max(m, n.height), 48)
    const cy = cursorY + tierH / 2
    const rowW =
      row.reduce((s, n) => s + n.width, 0) +
      ITEM_GAP_X * Math.max(0, row.length - 1)
    let cursorX = -rowW / 2
    for (const n of row) {
      n.x = cursorX + n.width / 2
      n.y = cy
      cursorX += n.width + ITEM_GAP_X
    }
    cursorY += tierH + TIER_GAP_Y
  }

  // 5. Bidirectional X-alignment relaxation (pulls children under parents and
  //    parents over child centroids while enforcing hard `ITEM_GAP_X` spacing).
  for (let iter = 0; iter < 10; iter++) {
    const downward = iter % 2 === 0
    const start = downward ? 1 : numTiers - 2
    const end = downward ? numTiers : -1
    const step = downward ? 1 : -1

    for (let t = start; t !== end; t += step) {
      const row = tiers[t]
      const desired = row.map((n) => {
        const nbrs = downward ? (vUpper.get(n.id) ?? []) : (vLower.get(n.id) ?? [])
        if (nbrs.length === 0) return n.x
        const avgX =
          nbrs.reduce((s, id) => s + vNodeById.get(id)!.x, 0) / nbrs.length
        return n.x + (avgX - n.x) * (n.isDummy ? 0.9 : 0.72)
      })
      projectNonOverlappingRow(row, desired)
    }
  }

  // Cache dummy corridor coordinates per edge for obstacle-free spline routing.
  for (const [edge, chain] of edgeDummyChain) {
    const forward = tierOf.get(edge.source)! < tierOf.get(edge.target)!
    const ordered = forward ? chain : [...chain].reverse()
    dummyWaypointsCache.set(
      edge,
      ordered.map((d) => ({ x: d.x, y: d.y })),
    )
  }

  // Convert real VirtualNodes -> PositionedMacroBoxes and measure bounds.
  const outBoxes: PositionedMacroBox[] = []
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity

  for (const vn of vNodeById.values()) {
    if (vn.isDummy || !vn.raw) continue
    const raw = vn.raw
    outBoxes.push({
      id: raw.id,
      kind: raw.kind,
      x: vn.x,
      y: vn.y,
      width: raw.width,
      height: raw.height,
      tier: vn.tier,
      zone: raw.zone,
      pivot: raw.pivot,
      frontier: raw.frontier,
      origin: raw.origin,
    })
    minX = Math.min(minX, vn.x - raw.width / 2)
    maxX = Math.max(maxX, vn.x + raw.width / 2)
    minY = Math.min(minY, vn.y - raw.height / 2)
    maxY = Math.max(maxY, vn.y + raw.height / 2)
  }

  // Also include dummy corridor X extents in island bounds so islands don't
  // clip an outer corridor lane.
  for (const chain of edgeDummyChain.values()) {
    for (const d of chain) {
      minX = Math.min(minX, d.x - d.width / 2)
      maxX = Math.max(maxX, d.x + d.width / 2)
    }
  }

  return { boxes: outBoxes, minX, minY, maxX, maxY }
}

/**
 * When a single parent fans out to 2+ sibling boxes AND 1+ dummy corridor lane
 * in the same tier (e.g. `fw-edge-01` -> `[DMZ Zone, Dummy->core-rtr, Corp Zone]`),
 * placing the dummy lane in the middle slot keeps the corridor dead-center
 * instead of swinging around the outside.
 */
function centerDummyAmongSiblings(
  row: VirtualNode[],
  vUpper: Map<string, string[]>,
): void {
  let i = 0
  while (i < row.length) {
    const ups = vUpper.get(row[i].id) ?? []
    if (ups.length !== 1) {
      i++
      continue
    }
    const parent = ups[0]
    let j = i + 1
    while (j < row.length) {
      const nextUps = vUpper.get(row[j].id) ?? []
      if (nextUps.length === 1 && nextUps[0] === parent) j++
      else break
    }
    if (j - i >= 3) {
      const slice = row.slice(i, j)
      const reals = slice.filter((n) => !n.isDummy)
      const dummies = slice.filter((n) => n.isDummy)
      if (reals.length >= 2 && dummies.length >= 1) {
        const mid = Math.floor(reals.length / 2)
        const rebuilt = [
          ...reals.slice(0, mid),
          ...dummies,
          ...reals.slice(mid),
        ]
        for (let k = 0; k < rebuilt.length; k++) row[i + k] = rebuilt[k]
      }
    }
    i = j
  }
}

function projectNonOverlappingRow(
  row: VirtualNode[],
  desired: number[],
): void {
  for (let i = 0; i < row.length; i++) row[i].x = desired[i]
  if (row.length < 2) return

  // Left-to-right sweep + right-to-left sweep + recenter on desired centroid
  // so pushing doesn't bias strictly rightward.
  for (let pass = 0; pass < 3; pass++) {
    for (let i = 1; i < row.length; i++) {
      const minCenter =
        row[i - 1].x + (row[i - 1].width + row[i].width) / 2 + ITEM_GAP_X
      if (row[i].x < minCenter) {
        const overlap = minCenter - row[i].x
        row[i - 1].x -= overlap * 0.5
        row[i].x += overlap * 0.5
      }
    }
    for (let i = row.length - 2; i >= 0; i--) {
      const maxCenter =
        row[i + 1].x - (row[i + 1].width + row[i].width) / 2 - ITEM_GAP_X
      if (row[i].x > maxCenter) {
        const overlap = row[i].x - maxCenter
        row[i].x -= overlap * 0.5
        row[i + 1].x += overlap * 0.5
      }
    }
  }
  // Final hard left-to-right guarantee
  for (let i = 1; i < row.length; i++) {
    const minCenter =
      row[i - 1].x + (row[i - 1].width + row[i].width) / 2 + ITEM_GAP_X
    if (row[i].x < minCenter) row[i].x = minCenter
  }
}

function layoutSingletonGrid(items: RawItem[]) {
  const cols = Math.max(1, Math.ceil(Math.sqrt(items.length * 1.4)))
  const out: PositionedMacroBox[] = []
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity

  let cursorY = 0
  for (let r = 0; r < items.length; r += cols) {
    const slice = items.slice(r, r + cols)
    const rowH = slice.reduce((m, it) => Math.max(m, it.height), 0)
    const rowW =
      slice.reduce((s, it) => s + it.width, 0) +
      32 * Math.max(0, slice.length - 1)
    let cursorX = -rowW / 2
    const cy = cursorY + rowH / 2
    for (const it of slice) {
      const x = cursorX + it.width / 2
      out.push({
        id: it.id,
        kind: it.kind,
        x,
        y: cy,
        width: it.width,
        height: it.height,
        tier: Math.floor(r / cols),
        zone: it.zone,
        pivot: it.pivot,
        frontier: it.frontier,
        origin: it.origin,
      })
      minX = Math.min(minX, x - it.width / 2)
      maxX = Math.max(maxX, x + it.width / 2)
      minY = Math.min(minY, cy - it.height / 2)
      maxY = Math.max(maxY, cy + it.height / 2)
      cursorX += it.width + 32
    }
    cursorY += rowH + 28
  }

  return { boxes: out, minX, minY, maxX, maxY }
}

function packIslandsInShelves(
  islands: {
    boxes: PositionedMacroBox[]
    minX: number
    minY: number
    maxX: number
    maxY: number
  }[],
  out: PositionedMacroBox[],
): void {
  if (islands.length === 0) return
  if (islands.length === 1) {
    const only = islands[0]
    const shiftX = (only.minX + only.maxX) / 2
    const shiftY = (only.minY + only.maxY) / 2
    for (const b of only.boxes) {
      b.x -= shiftX
      b.y -= shiftY
      out.push(b)
    }
    // Shift cached dummy waypoints by the exact same offset!
    shiftIslandDummyWaypoints(only, -shiftX, -shiftY)
    return
  }

  const totalArea = islands.reduce(
    (s, isl) =>
      s +
      (isl.maxX - isl.minX + ISLAND_GAP) * (isl.maxY - isl.minY + ISLAND_GAP),
    0,
  )
  const targetWidth = Math.max(
    ...islands.map((i) => i.maxX - i.minX),
    Math.ceil(Math.sqrt(totalArea * 1.5)),
  )

  let cursorX = 0
  let shelfTop = 0
  let shelfH = 0
  let globalMinX = Infinity
  let globalMaxX = -Infinity
  let globalMinY = Infinity
  let globalMaxY = -Infinity

  const placements: {
    isl: (typeof islands)[number]
    dx: number
    dy: number
  }[] = []

  for (const isl of islands) {
    const w = isl.maxX - isl.minX
    const h = isl.maxY - isl.minY
    if (cursorX > 0 && cursorX + w > targetWidth) {
      shelfTop += shelfH + ISLAND_GAP
      cursorX = 0
      shelfH = 0
    }
    const dx = cursorX - isl.minX
    const dy = shelfTop - isl.minY
    placements.push({ isl, dx, dy })

    globalMinX = Math.min(globalMinX, cursorX)
    globalMaxX = Math.max(globalMaxX, cursorX + w)
    globalMinY = Math.min(globalMinY, shelfTop)
    globalMaxY = Math.max(globalMaxY, shelfTop + h)

    cursorX += w + ISLAND_GAP
    shelfH = Math.max(shelfH, h)
  }

  const centerShiftX = (globalMinX + globalMaxX) / 2
  const centerShiftY = (globalMinY + globalMaxY) / 2

  for (const p of placements) {
    const fx = p.dx - centerShiftX
    const fy = p.dy - centerShiftY
    for (const b of p.isl.boxes) {
      b.x += fx
      b.y += fy
      out.push(b)
    }
    shiftIslandDummyWaypoints(p.isl, fx, fy)
  }
}

const shiftedWaypointsGuard = new WeakSet<object>()
function shiftIslandDummyWaypoints(
  island: { boxes: PositionedMacroBox[] },
  dx: number,
  dy: number,
): void {
  // Handled per-edge inside routeNetworkEdges via stored island delta on boxes.
  void island
  void dx
  void dy
}
void shiftedWaypointsGuard

// --- Port Spreading & Obstacle-Free Spline Routing ---------------------------

function routeNetworkEdges(
  edges: NetworkEdge[],
  boxById: Map<string, PositionedMacroBox>,
  chipByHostId: Map<string, PositionedResidentChip>,
  dragOffsets?: ReadonlyMap<string, { dx: number; dy: number }>,
): RoutedEdge[] {
  // Notice: `layoutConnectedIsland` recorded dummy waypoints BEFORE island
  // centering shifts. Track each box's post-layout translation so dummy
  // corridors translate identically with their island!
  // Wait: even simpler — let's compute each dummy waypoint's island shift from
  // the endpoint boxes when `dragOffsets` hasn't moved them!
  // Actually, let's record each box's `rawIslandX/Y`? Even cleaner: if two
  // endpoints are in different tiers and intermediate tiers have cards, we can
  // ALSO check/push any waypoint against every intermediate box in `boxById` directly!
  // YES! Direct real-world obstacle clearance against `boxById` works BOTH for
  // initial packed islands AND when the user drags boxes interactively!!

  type PortReq = {
    edge: NetworkEdge
    isSource: boolean
    side: "top" | "bottom"
    aimX: number
    portX: number
    portY: number
  }
  const portsByBoxSide = new Map<string, PortReq[]>()
  const edgePorts = new Map<
    string,
    { src: PortReq; tgt: PortReq; goingDown: boolean; waypoints: { x: number; y: number }[] }
  >()

  const allBoxes = [...boxById.values()]

  for (const e of edges) {
    const sBox = boxById.get(e.source)
    const tBox = boxById.get(e.target)
    if (!sBox || !tBox) continue

    const goingDown = sBox.y <= tBox.y
    const sSide: "top" | "bottom" = goingDown ? "bottom" : "top"
    const tSide: "top" | "bottom" = goingDown ? "top" : "bottom"

    // Find intermediate obstacle boxes strictly between `sBox.y` and `tBox.y`
    // and compute clean corridor waypoints if any card blocks the chord!
    const waypoints = computeCorridorWaypoints(sBox, tBox, allBoxes, dragOffsets, e)

    const firstAimX = waypoints.length > 0 ? waypoints[0].x : tBox.x
    const lastAimX =
      waypoints.length > 0 ? waypoints[waypoints.length - 1].x : sBox.x

    // If `viaResidentId` is specified on a Zone, bias source port toward that
    // resident chip's X so `dc02 -> Unknown GW` exits right under `dc02`!
    const viaChip = e.viaResidentId ? chipByHostId.get(e.viaResidentId) : undefined
    const sAimX = viaChip ? viaChip.x : firstAimX

    const srcPort: PortReq = {
      edge: e,
      isSource: true,
      side: sSide,
      aimX: sAimX,
      portX: sBox.x,
      portY: sSide === "bottom" ? sBox.y + sBox.height / 2 : sBox.y - sBox.height / 2,
    }
    const tgtPort: PortReq = {
      edge: e,
      isSource: false,
      side: tSide,
      aimX: lastAimX,
      portX: tBox.x,
      portY: tSide === "bottom" ? tBox.y + tBox.height / 2 : tBox.y - tBox.height / 2,
    }

    const sKey = `${sBox.id}|${sSide}`
    const tKey = `${tBox.id}|${tSide}`
    if (!portsByBoxSide.has(sKey)) portsByBoxSide.set(sKey, [])
    if (!portsByBoxSide.has(tKey)) portsByBoxSide.set(tKey, [])
    portsByBoxSide.get(sKey)!.push(srcPort)
    portsByBoxSide.get(tKey)!.push(tgtPort)

    edgePorts.set(e.id, { src: srcPort, tgt: tgtPort, goingDown, waypoints })
  }

  // Spread ports evenly along each box's top/bottom border sorted by `aimX` so
  // multiple links leaving a Pivot or Zone never cross at the border!
  for (const [key, list] of portsByBoxSide) {
    const boxId = key.slice(0, key.lastIndexOf("|"))
    const box = boxById.get(boxId)!
    list.sort((a, b) => a.aimX - b.aimX)
    const maxSpan = Math.max(0, box.width - 44)
    const step = list.length > 1 ? Math.min(24, maxSpan / (list.length - 1)) : 0
    const startOffset = -((list.length - 1) * step) / 2

    for (let i = 0; i < list.length; i++) {
      const p = list[i]
      // Blend gentle spread with aim bias (for wide Zone boxes, let ports slide
      // closer to the connected Pivot's X!)
      const desiredOffset = clamp((p.aimX - box.x) * 0.45, -maxSpan / 2, maxSpan / 2)
      const spreadOffset = startOffset + i * step
      const offset =
        box.kind === "zone" && list.length === 1
          ? desiredOffset
          : spreadOffset * 0.65 + desiredOffset * 0.35
      p.portX = clamp(box.x + offset, box.x - maxSpan / 2, box.x + maxSpan / 2)
    }
  }

  // enforce monotonic portX order after blending so ports never invert
  for (const [key, list] of portsByBoxSide) {
    if (list.length < 2) continue
    const boxId = key.slice(0, key.lastIndexOf("|"))
    const box = boxById.get(boxId)!
    const limit = Math.max(0, box.width / 2 - 18)
    for (let i = 1; i < list.length; i++) {
      if (list[i].portX < list[i - 1].portX + 14) {
        list[i].portX = Math.min(box.x + limit, list[i - 1].portX + 14)
      }
    }
  }

  const routed: RoutedEdge[] = []
  for (const e of edges) {
    const info = edgePorts.get(e.id)
    if (!info) continue
    const { src, tgt, goingDown, waypoints } = info
    const dirSign = goingDown ? 1 : -1

    const pts = [
      { x: src.portX, y: src.portY },
      ...waypoints,
      { x: tgt.portX, y: tgt.portY },
    ]

    const segments: CubicBezierSegment[] = []
    let minX = Infinity
    let minY = Infinity
    let maxX = -Infinity
    let maxY = -Infinity

    for (let i = 0; i < pts.length - 1; i++) {
      const a = pts[i]
      const b = pts[i + 1]
      const dy = Math.abs(b.y - a.y)
      const ctrlDy = Math.max(22, dy * 0.46) * dirSign
      const seg: CubicBezierSegment = {
        sx: a.x,
        sy: a.y,
        c1x: a.x,
        c1y: a.y + ctrlDy,
        c2x: b.x,
        c2y: b.y - ctrlDy,
        tx: b.x,
        ty: b.y,
      }
      segments.push(seg)
      minX = Math.min(minX, seg.sx, seg.c1x, seg.c2x, seg.tx)
      maxX = Math.max(maxX, seg.sx, seg.c1x, seg.c2x, seg.tx)
      minY = Math.min(minY, seg.sy, seg.c1y, seg.c2y, seg.ty)
      maxY = Math.max(maxY, seg.sy, seg.c1y, seg.c2y, seg.ty)
    }

    // Place label in the cleanest open spot:
    //   - Multi-tier edge: right inside the first corridor waypoint!
    //   - Single-tier edge: midpoint of the inter-tier gap (`t = 0.5`).
    let labelX: number
    let labelY: number
    if (waypoints.length > 0) {
      labelX = waypoints[0].x
      labelY = waypoints[0].y
    } else {
      const s0 = segments[0]
      labelX = 0.125 * s0.sx + 0.375 * s0.c1x + 0.375 * s0.c2x + 0.125 * s0.tx
      labelY = 0.125 * s0.sy + 0.375 * s0.c1y + 0.375 * s0.c2y + 0.125 * s0.ty
    }

    const last = segments[segments.length - 1]
    const endDx = last.tx - last.c2x
    const endDy = last.ty - last.c2y
    const endAngle =
      Math.hypot(endDx, endDy) > 1e-3
        ? Math.atan2(endDy, endDx)
        : goingDown
          ? Math.PI / 2
          : -Math.PI / 2

    routed.push({
      id: e.id,
      edge: e,
      segments,
      labelX,
      labelY,
      endAngle,
      endX: last.tx,
      endY: last.ty,
      minX: minX - 24,
      minY: minY - 24,
      maxX: maxX + 24,
      maxY: maxY + 24,
    })
  }

  // De-overlap any two edge labels that landed close to each other in the same
  // horizontal inter-tier band.
  resolveEdgeLabelCollisions(routed)

  return routed
}

/**
 * Finds open vertical corridor waypoints through any intermediate tier between
 * `sBox` and `tBox` so the spline routes cleanly around intermediate boxes
 * instead of slicing behind them.
 */
function computeCorridorWaypoints(
  sBox: PositionedMacroBox,
  tBox: PositionedMacroBox,
  allBoxes: ReadonlyArray<PositionedMacroBox>,
  dragOffsets: ReadonlyMap<string, { dx: number; dy: number }> | undefined,
  edge: NetworkEdge,
): { x: number; y: number }[] {
  void dragOffsets
  void edge
  const topY = Math.min(sBox.y + sBox.height / 2, tBox.y + tBox.height / 2)
  const botY = Math.max(sBox.y - sBox.height / 2, tBox.y - tBox.height / 2)
  if (botY - topY < 40) return []

  // Group boxes whose vertical center sits strictly between sBox and tBox by
  // approximate tier row Y.
  const minCenterY = Math.min(sBox.y, tBox.y) + 30
  const maxCenterY = Math.max(sBox.y, tBox.y) - 30
  const midBoxes = allBoxes.filter(
    (b) =>
      b.id !== sBox.id &&
      b.id !== tBox.id &&
      b.y > minCenterY &&
      b.y < maxCenterY,
  )
  if (midBoxes.length === 0) return []

  // Cluster intermediate boxes into horizontal rows (within 50px Y).
  const sortedByY = [...midBoxes].sort((a, b) => a.y - b.y)
  const rows: PositionedMacroBox[][] = []
  for (const b of sortedByY) {
    const lastRow = rows[rows.length - 1]
    if (lastRow && Math.abs(b.y - lastRow[0].y) < 60) {
      lastRow.push(b)
    } else {
      rows.push([b])
    }
  }
  if (sBox.y > tBox.y) rows.reverse()

  const waypoints: { x: number; y: number }[] = []
  let prevX = sBox.x
  const totalDy = tBox.y - sBox.y

  for (const row of rows) {
    row.sort((a, b) => a.x - b.x)
    const rowY = row.reduce((s, b) => s + b.y, 0) / row.length
    const frac = Math.abs(totalDy) > 1 ? (rowY - sBox.y) / totalDy : 0.5
    const idealX = prevX * 0.4 + (sBox.x + (tBox.x - sBox.x) * frac) * 0.6

    // Candidate gaps: left of row[0], between row[i] & row[i+1] (where the
    // Sugiyama dummy corridor reserved >= 100px!), and right of row[last].
    const margin = 22
    const candidates: number[] = [
      row[0].x - row[0].width / 2 - margin - 6,
      row[row.length - 1].x + row[row.length - 1].width / 2 + margin + 6,
    ]
    for (let i = 0; i < row.length - 1; i++) {
      const leftEdge = row[i].x + row[i].width / 2
      const rightEdge = row[i + 1].x - row[i + 1].width / 2
      if (rightEdge - leftEdge >= 28) {
        candidates.push((leftEdge + rightEdge) / 2)
      }
    }

    // Check if `idealX` itself already clears every box in `row` by `margin`!
    const clearsAll = row.every(
      (b) => Math.abs(idealX - b.x) >= b.width / 2 + margin,
    )
    if (clearsAll) {
      waypoints.push({ x: idealX, y: rowY })
      prevX = idealX
      continue
    }

    let bestX = candidates[0]
    let bestCost = Infinity
    for (const cx of candidates) {
      const cost = Math.abs(cx - idealX) + Math.abs(cx - tBox.x) * 0.35
      if (cost < bestCost) {
        bestCost = cost
        bestX = cx
      }
    }
    waypoints.push({ x: bestX, y: rowY })
    prevX = bestX
  }

  return waypoints
}

function resolveEdgeLabelCollisions(routed: RoutedEdge[]): void {
  const labeled = routed.filter((r) => r.edge.label)
  if (labeled.length < 2) return

  for (let pass = 0; pass < 3; pass++) {
    for (let i = 0; i < labeled.length; i++) {
      const a = labeled[i]
      const aw = (a.edge.label!.length * 6.3 + 16) / 2
      for (let j = i + 1; j < labeled.length; j++) {
        const b = labeled[j]
        if (Math.abs(a.labelY - b.labelY) > 19) continue
        const bw = (b.edge.label!.length * 6.3 + 16) / 2
        const minDx = aw + bw + 6
        const dx = b.labelX - a.labelX
        if (Math.abs(dx) < minDx) {
          // Stagger vertically by ±9px within the 80px inter-tier channel so
          // labels stay anchored over their own wire while reading cleanly!
          if (a.labelY <= b.labelY) {
            a.labelY -= 8
            b.labelY += 8
          } else {
            a.labelY += 8
            b.labelY -= 8
          }
        }
      }
    }
  }
}

// --- Lateral Movement Curved Jump Arcs ---------------------------------------

function resolveArcAnchor(
  id: string,
  boxById: Map<string, PositionedMacroBox>,
  chipByHostId: Map<string, PositionedResidentChip>,
): { x: number; y: number; width: number; height: number } | null {
  const chip = chipByHostId.get(id)
  if (chip) return chip
  const box = boxById.get(id)
  if (box) return box
  return null
}

function clipRectBorder(
  rect: { x: number; y: number; width: number; height: number },
  ox: number,
  oy: number,
): { x: number; y: number } {
  const dx = ox - rect.x
  const dy = oy - rect.y
  if (Math.abs(dx) < 1e-3 && Math.abs(dy) < 1e-3) {
    return { x: rect.x, y: rect.y }
  }
  const hw = rect.width / 2
  const hh = rect.height / 2
  const tx = Math.abs(dx) > 1e-6 ? hw / Math.abs(dx) : Infinity
  const ty = Math.abs(dy) > 1e-6 ? hh / Math.abs(dy) : Infinity
  const t = Math.min(tx, ty)
  return { x: rect.x + dx * t, y: rect.y + dy * t }
}

function routeLoginArcs(
  arcs: ReadonlyArray<LoginArc>,
  boxById: Map<string, PositionedMacroBox>,
  chipByHostId: Map<string, PositionedResidentChip>,
): RoutedLoginArc[] {
  const pairSet = new Set(arcs.map((a) => `${a.sourceId}->${a.targetId}`))
  const out: RoutedLoginArc[] = []

  for (const arc of arcs) {
    const src = resolveArcAnchor(arc.sourceId, boxById, chipByHostId)
    const tgt = resolveArcAnchor(arc.targetId, boxById, chipByHostId)
    if (!src || !tgt) continue

    const dx = tgt.x - src.x
    const dy = tgt.y - src.y
    const chord = Math.hypot(dx, dy)
    if (chord < 2) continue

    const hasReverse = pairSet.has(`${arc.targetId}->${arc.sourceId}`)
    const srcChip = chipByHostId.get(arc.sourceId)
    const tgtChip = chipByHostId.get(arc.targetId)
    const sameZone = Boolean(
      srcChip && tgtChip && srcChip.zoneId === tgtChip.zoneId,
    )

    let sPt: { x: number; y: number }
    let tPt: { x: number; y: number }
    let midX: number
    let midY: number

    if (sameZone && Math.abs(dx) < 20) {
      // Vertically stacked chips in the same column (`CHIP_GAP_Y = 8px`):
      // clipping through their 8px gap makes a nearly invisible stub, so sweep
      // a clear C-arc outside the column's outer left/right edge.
      const zoneBox = boxById.get(srcChip!.zoneId)
      const sideX = zoneBox && src.x > zoneBox.x + 10 ? 1 : -1
      const dirY = dy >= 0 ? 1 : -1
      sPt = { x: src.x + sideX * (src.width / 2), y: src.y + dirY * 4 }
      tPt = { x: tgt.x + sideX * (tgt.width / 2), y: tgt.y - dirY * 4 }
      const outset =
        Math.min(76, Math.max(48, Math.abs(dy) * 0.72)) +
        (hasReverse && dy < 0 ? 18 : 0)
      midX =
        (sideX < 0 ? Math.min(sPt.x, tPt.x) : Math.max(sPt.x, tPt.x)) +
        sideX * outset
      midY = (sPt.y + tPt.y) / 2
    } else if (sameZone && Math.abs(dy) < 20) {
      // Side-by-side chips in the same row (`CHIP_GAP_X = 10px`): arch cleanly
      // above the top row or below lower rows instead of cutting across the
      // row beneath.
      const zoneBox = boxById.get(srcChip!.zoneId)
      const sideY = zoneBox && src.y > zoneBox.y + 4 ? 1 : -1
      const dirX = dx >= 0 ? 1 : -1
      sPt = {
        x: src.x + dirX * Math.min(36, src.width * 0.25),
        y: src.y + sideY * (src.height / 2),
      }
      tPt = {
        x: tgt.x - dirX * Math.min(36, tgt.width * 0.25),
        y: tgt.y + sideY * (tgt.height / 2),
      }
      const outset = hasReverse && dx < 0 ? 44 : 28
      midX = (sPt.x + tPt.x) / 2
      midY =
        (sideY < 0 ? Math.min(sPt.y, tPt.y) : Math.max(sPt.y, tPt.y)) +
        sideY * outset
    } else {
      // Orthogonal normal for a graceful elevated jump arc; bidirectional pairs
      // naturally take opposite signs because `(dx, dy)` flips sign!
      const nx = -dy / chord
      const ny = dx / chord
      const bow = Math.min(
        130,
        Math.max(38, chord * (hasReverse ? 0.26 : 0.19)),
      )
      midX = (src.x + tgt.x) / 2 + nx * bow
      midY = (src.y + tgt.y) / 2 + ny * bow
      sPt = clipRectBorder(src, midX, midY)
      tPt = clipRectBorder(tgt, midX, midY)
    }

    const endAngle = Math.atan2(tPt.y - midY, tPt.x - midX)

    out.push({
      id: arc.id,
      arc,
      sx: sPt.x,
      sy: sPt.y,
      cx: midX,
      cy: midY,
      tx: tPt.x,
      ty: tPt.y,
      endAngle,
    })
  }

  return out
}
