import type {
  CubicBezierSegment,
  PositionedMacroBox,
  PositionedResidentChip,
  RoutedEdge,
  RoutedLoginArc,
  ZoneSceneLayout,
} from "@/lib/topology/zone-layout"

// Spatial hit-testing and world-bounds helpers for the Zone & Pivot Canvas.

export interface WorldBounds {
  minX: number
  minY: number
  maxX: number
  maxY: number
}

export type CanvasHit =
  | { kind: "resident"; chip: PositionedResidentChip; zoneBox: PositionedMacroBox }
  | { kind: "box"; box: PositionedMacroBox }
  | { kind: "arc"; arc: RoutedLoginArc }
  | { kind: "edge"; edge: RoutedEdge }

function pointInRect(
  wx: number,
  wy: number,
  cx: number,
  cy: number,
  w: number,
  h: number,
): boolean {
  return Math.abs(wx - cx) <= w / 2 && Math.abs(wy - cy) <= h / 2
}

function distToSegSq(
  px: number,
  py: number,
  ax: number,
  ay: number,
  bx: number,
  by: number,
): number {
  const vx = bx - ax
  const vy = by - ay
  const wx = px - ax
  const wy = py - ay
  const lenSq = vx * vx + vy * vy
  if (lenSq <= 1e-6) return wx * wx + wy * wy
  const t = Math.max(0, Math.min(1, (wx * vx + wy * vy) / lenSq))
  const dx = px - (ax + t * vx)
  const dy = py - (ay + t * vy)
  return dx * dx + dy * dy
}

function cubicAt(s: CubicBezierSegment, t: number): { x: number; y: number } {
  const u = 1 - t
  const a = u * u * u
  const b = 3 * u * u * t
  const c = 3 * u * t * t
  const d = t * t * t
  return {
    x: a * s.sx + b * s.c1x + c * s.c2x + d * s.tx,
    y: a * s.sy + b * s.c1y + c * s.c2y + d * s.ty,
  }
}

function quadAt(
  arc: RoutedLoginArc,
  t: number,
): { x: number; y: number } {
  const u = 1 - t
  return {
    x: u * u * arc.sx + 2 * u * t * arc.cx + t * t * arc.tx,
    y: u * u * arc.sy + 2 * u * t * arc.cy + t * t * arc.ty,
  }
}

/**
 * Hit-tests the scene at world coordinates `(wx, wy)` in top-down paint priority:
 *   1. Lateral movement arcs (when visible, label pills + curves above zones)
 *   2. Resident host chips inside Subnet Zones
 *   3. Macro boxes (Pivots, Zone headers/frames, Frontier leads, External origins)
 *   4. Structural / L3 route splines & their midpoint pills
 */
export function hitTestZoneScene(
  scene: ZoneSceneLayout,
  wx: number,
  wy: number,
  toleranceWorld: number,
  arcsVisible: boolean,
  visibleArcIds?: ReadonlySet<string> | null,
): CanvasHit | null {
  const tolSq = toleranceWorld * toleranceWorld

  // 1. Resident Chips & Non-Zone Cards (endpoints always stay clickable)
  for (let i = scene.boxes.length - 1; i >= 0; i--) {
    const box = scene.boxes[i]
    if (!pointInRect(wx, wy, box.x, box.y, box.width, box.height)) continue
    if (box.kind === "zone") {
      if (box.residents) {
        for (let j = box.residents.length - 1; j >= 0; j--) {
          const chip = box.residents[j]
          if (pointInRect(wx, wy, chip.x, chip.y, chip.width, chip.height)) {
            return { kind: "resident", chip, zoneBox: box }
          }
        }
      }
      continue
    }
    return { kind: "box", box }
  }

  // 2. Lateral movement arc curves (painted on the topmost layer, including
  //    intra-zone C-arcs passing over a zone's background/padding)
  if (arcsVisible) {
    let bestArc: RoutedLoginArc | null = null
    let bestArcSq = tolSq
    for (let i = scene.loginArcs.length - 1; i >= 0; i--) {
      const a = scene.loginArcs[i]
      if (visibleArcIds && !visibleArcIds.has(a.id)) continue
      let prevX = a.sx
      let prevY = a.sy
      const steps = 14
      for (let k = 1; k <= steps; k++) {
        const pt = quadAt(a, k / steps)
        const dSq = distToSegSq(wx, wy, prevX, prevY, pt.x, pt.y)
        if (dSq < bestArcSq) {
          bestArcSq = dSq
          bestArc = a
        }
        prevX = pt.x
        prevY = pt.y
      }
    }
    if (bestArc) return { kind: "arc", arc: bestArc }
  }

  // 3. Subnet Zone Enclosures (header & background)
  for (let i = scene.boxes.length - 1; i >= 0; i--) {
    const box = scene.boxes[i]
    if (box.kind !== "zone") continue
    if (pointInRect(wx, wy, box.x, box.y, box.width, box.height)) {
      return { kind: "box", box }
    }
  }

  // 4. Structural & L3 route edges (label pills + spline segments)
  let bestEdge: RoutedEdge | null = null
  let bestEdgeSq = tolSq

  for (let i = scene.edges.length - 1; i >= 0; i--) {
    const r = scene.edges[i]
    if (wx < r.minX || wx > r.maxX || wy < r.minY || wy > r.maxY) continue

    if (r.edge.label) {
      const pillW = r.edge.label.length * 6.3 + 14
      if (pointInRect(wx, wy, r.labelX, r.labelY, pillW, 17)) {
        return { kind: "edge", edge: r }
      }
    }

    for (const seg of r.segments) {
      let prevX = seg.sx
      let prevY = seg.sy
      const steps = 10
      for (let k = 1; k <= steps; k++) {
        const pt = cubicAt(seg, k / steps)
        const dSq = distToSegSq(wx, wy, prevX, prevY, pt.x, pt.y)
        if (dSq < bestEdgeSq) {
          bestEdgeSq = dSq
          bestEdge = r
        }
        prevX = pt.x
        prevY = pt.y
      }
    }
  }

  return bestEdge ? { kind: "edge", edge: bestEdge } : null
}

export function computeSceneBounds(
  scene: ZoneSceneLayout,
  ids?: ReadonlyArray<string>,
): WorldBounds | null {
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity

  const includeRect = (cx: number, cy: number, w: number, h: number) => {
    minX = Math.min(minX, cx - w / 2)
    maxX = Math.max(maxX, cx + w / 2)
    minY = Math.min(minY, cy - h / 2)
    maxY = Math.max(maxY, cy + h / 2)
  }

  if (ids && ids.length > 0) {
    for (const id of ids) {
      const chip = scene.chipByHostId.get(id)
      if (chip) {
        includeRect(chip.x, chip.y, chip.width, chip.height)
        continue
      }
      const box = scene.boxById.get(id)
      if (box) includeRect(box.x, box.y, box.width, box.height)
    }
  } else {
    for (const box of scene.boxes) {
      includeRect(box.x, box.y, box.width, box.height)
    }
    for (const e of scene.edges) {
      minX = Math.min(minX, e.minX + 20)
      maxX = Math.max(maxX, e.maxX - 20)
      minY = Math.min(minY, e.minY + 20)
      maxY = Math.max(maxY, e.maxY - 20)
    }
  }

  return minX === Infinity ? null : { minX, minY, maxX, maxY }
}
