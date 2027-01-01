import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { osLabel } from "@/components/minion-sessions/os-icon"
import {
  customIconKey,
  drawVectorGlyph,
  resolveOsGlyph,
  TOPO_GLYPHS,
  type CustomIconCache,
} from "@/components/findings/topology/canvas-icons"
import type { TopologyPalette } from "@/components/findings/topology/canvas-theme"
import {
  DIM_ALPHA,
  type SceneSpotlight,
} from "@/components/findings/topology/zone-emphasis"
import {
  ZONE_HEADER_H,
  type PositionedMacroBox,
  type PositionedResidentChip,
  type RoutedEdge,
  type RoutedLoginArc,
  type ZoneSceneLayout,
} from "@/lib/topology/zone-layout"

// HiDPI Immediate-Mode Canvas 2D Renderer for the Unified Zone & Pivot
// Architecture (Topology 2.0).

export interface Camera {
  x: number
  y: number
  zoom: number
}

export interface RenderZoneSceneParams {
  ctx: CanvasRenderingContext2D
  width: number
  height: number
  dpr: number
  camera: Camera
  scene: ZoneSceneLayout
  palette: TopologyPalette
  spotlight: SceneSpotlight | null
  hoveredId: string | null
  draggedBoxId: string | null
  dashOffset: number
  iconCache: CustomIconCache
  exportMode?: boolean
}

const truncateCache = new Map<string, string>()

function fitText(
  ctx: CanvasRenderingContext2D,
  text: string,
  maxWidth: number,
  fontKey: string,
): string {
  if (!text || maxWidth <= 8) return ""
  const key = `${fontKey}|${Math.round(maxWidth)}|${text}`
  const cached = truncateCache.get(key)
  if (cached !== undefined) return cached

  let out = text
  if (ctx.measureText(text).width > maxWidth) {
    const ell = "…"
    let lo = 0
    let hi = text.length
    while (lo < hi) {
      const mid = (lo + hi + 1) >> 1
      if (ctx.measureText(text.slice(0, mid) + ell).width <= maxWidth) lo = mid
      else hi = mid - 1
    }
    out = lo > 0 ? text.slice(0, lo) + ell : ell
  }
  if (truncateCache.size > 6000) truncateCache.clear()
  truncateCache.set(key, out)
  return out
}

function drawDotGrid(
  ctx: CanvasRenderingContext2D,
  width: number,
  height: number,
  camera: Camera,
  palette: TopologyPalette,
): void {
  if (camera.zoom < 0.28) return
  const step = camera.zoom < 0.55 ? 32 : 16
  const screenStep = step * camera.zoom
  if (screenStep < 8) return

  ctx.save()
  ctx.globalAlpha = Math.min(1, (camera.zoom - 0.28) / 0.25)
  ctx.fillStyle = palette.gridDot

  const startX = ((camera.x % screenStep) + screenStep) % screenStep
  const startY = ((camera.y % screenStep) + screenStep) % screenStep
  const r = Math.max(0.85, Math.min(1.35, 1.05 * Math.sqrt(camera.zoom)))

  ctx.beginPath()
  for (let x = startX; x < width; x += screenStep) {
    for (let y = startY; y < height; y += screenStep) {
      ctx.moveTo(x + r, y)
      ctx.arc(x, y, r, 0, Math.PI * 2)
    }
  }
  ctx.fill()
  ctx.restore()
}

function drawMachineGlyph(
  ctx: CanvasRenderingContext2D,
  machine: MachineFieldsFragment,
  x: number,
  y: number,
  size: number,
  palette: TopologyPalette,
  iconCache: CustomIconCache,
): void {
  const icon = machine.icon ?? ""
  const color = machine.color || palette.mutedForeground

  if (icon) {
    const entry = iconCache.get(customIconKey(icon, color))
    if (entry && entry.img.complete && entry.img.naturalWidth > 0) {
      ctx.drawImage(entry.img, x, y, size, size)
      return
    }
  }

  if (machine.emoji) {
    ctx.save()
    ctx.font = `${Math.round(size * 0.95)}px ${palette.fontSans}`
    ctx.textAlign = "center"
    ctx.textBaseline = "middle"
    ctx.fillStyle = palette.foreground
    ctx.fillText(machine.emoji, x + size / 2, y + size / 2 + 0.5)
    ctx.restore()
    return
  }

  const osRaw = (machine.os ?? "").trim().toLowerCase()
  drawVectorGlyph(ctx, resolveOsGlyph(osRaw), x, y, size, color)
}

function drawArrowhead(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  angle: number,
  size: number,
  color: string,
): void {
  ctx.save()
  ctx.translate(x, y)
  ctx.rotate(angle)
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.moveTo(0.5, 0)
  ctx.lineTo(-size, -size * 0.56)
  ctx.lineTo(-size * 0.76, 0)
  ctx.lineTo(-size, size * 0.56)
  ctx.closePath()
  ctx.fill()
  ctx.restore()
}

function drawPillLabel(
  ctx: CanvasRenderingContext2D,
  text: string,
  cx: number,
  cy: number,
  bg: string,
  border: string,
  fg: string,
  font: string,
): void {
  ctx.font = font
  const tw = ctx.measureText(text).width
  const pw = tw + 12
  const ph = 16
  ctx.fillStyle = bg
  ctx.strokeStyle = border
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.roundRect(cx - pw / 2, cy - ph / 2, pw, ph, 4)
  ctx.fill()
  ctx.stroke()

  ctx.fillStyle = fg
  ctx.textAlign = "center"
  ctx.textBaseline = "middle"
  ctx.fillText(text, cx, cy + 0.5)
}

function drawNetworkEdge(
  ctx: CanvasRenderingContext2D,
  routed: RoutedEdge,
  palette: TopologyPalette,
  lit: boolean,
  dimmed: boolean,
  hovered: boolean,
  usersModeQuiet: boolean,
  zoom: number,
  dashOffset: number,
): void {
  const { edge, segments } = routed
  let stroke = palette.border
  let width = 1.6

  switch (edge.kind) {
    case "zone-link":
      stroke =
        lit || hovered
          ? palette.primary
          : edge.isGatewayLink
            ? palette.primaryBorder
            : palette.border
      width = edge.isGatewayLink ? 1.85 : 1.5
      break
    case "l3-route":
      stroke = palette.primary
      width = 2
      break
    case "unknown-gw":
      stroke = palette.amber
      width = 2
      break
    case "unexplored":
      stroke = palette.sky
      width = 1.75
      break
  }

  const alpha = dimmed
    ? DIM_ALPHA
    : usersModeQuiet && !lit && !hovered
      ? 0.35
      : 1

  ctx.save()
  ctx.globalAlpha = alpha
  ctx.strokeStyle = stroke
  ctx.lineWidth = hovered ? width + 0.8 : width
  ctx.lineCap = "round"

  const march = (lit || hovered) && edge.directed
  if (march) {
    ctx.setLineDash([8, 6])
    ctx.lineDashOffset = dashOffset
  } else if (edge.dashed) {
    ctx.setLineDash(edge.kind === "unexplored" ? [4, 4] : [6, 4])
  }

  ctx.beginPath()
  const first = segments[0]
  ctx.moveTo(first.sx, first.sy)
  for (const seg of segments) {
    ctx.bezierCurveTo(seg.c1x, seg.c1y, seg.c2x, seg.c2y, seg.tx, seg.ty)
  }
  ctx.stroke()
  ctx.setLineDash([])

  if (edge.directed && zoom >= 0.2) {
    drawArrowhead(
      ctx,
      routed.endX,
      routed.endY,
      routed.endAngle,
      width >= 2 ? 8 : 7,
      stroke,
    )
  } else if (edge.kind === "zone-link" && zoom >= 0.25) {
    // Crisp port terminal dot on the Zone border
    const end = segments[segments.length - 1]
    ctx.fillStyle = stroke
    ctx.beginPath()
    ctx.arc(end.tx, end.ty, 2.6, 0, Math.PI * 2)
    ctx.fill()
  }

  if (
    edge.label &&
    !dimmed &&
    !usersModeQuiet &&
    (zoom >= 0.45 || lit || hovered)
  ) {
    const labelFg =
      edge.kind === "unknown-gw"
        ? palette.amberText
        : edge.kind === "l3-route" || hovered || lit
          ? palette.foreground
          : palette.mutedForeground
    drawPillLabel(
      ctx,
      edge.label,
      routed.labelX,
      routed.labelY,
      palette.card,
      hovered || lit ? palette.hoverBorder : palette.border,
      labelFg,
      `500 10px ${palette.fontMono}`,
    )
  }

  ctx.restore()
}

function drawResidentChip(
  ctx: CanvasRenderingContext2D,
  chip: PositionedResidentChip,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  hovered: boolean,
  zoom: number,
  iconCache: CustomIconCache,
  exportMode: boolean,
): void {
  const { hostId, resident } = chip
  const left = chip.x - chip.width / 2
  const top = chip.y - chip.height / 2

  const isLit = spotlight ? spotlight.litItemIds.has(hostId) : true
  const isActive = spotlight?.activeId === hostId
  const isMatchRing = Boolean(spotlight?.ringAllMatches && isLit && !isActive)
  const dimmed = Boolean(spotlight && !isLit)

  ctx.save()
  ctx.globalAlpha = dimmed ? 0.24 : 1

  // Chip background + soft elevation
  ctx.save()
  if (!dimmed && zoom >= 0.4) {
    ctx.shadowColor = palette.shadow
    ctx.shadowBlur = 2.5
    ctx.shadowOffsetY = 1
  }
  ctx.fillStyle = hovered ? palette.hoverFill : palette.card
  ctx.beginPath()
  ctx.roundRect(left, top, chip.width, chip.height, 6)
  ctx.fill()
  ctx.restore()

  // Chip border
  ctx.strokeStyle = hovered ? palette.hoverBorder : palette.border
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.roundRect(left, top, chip.width, chip.height, 6)
  ctx.stroke()

  if (isActive || isMatchRing) {
    ctx.strokeStyle = isActive ? palette.primaryRing : palette.primaryRingSoft
    ctx.lineWidth = isActive ? 2.25 : 1.75
    ctx.beginPath()
    ctx.roundRect(left - 2, top - 2, chip.width + 4, chip.height + 4, 8)
    ctx.stroke()
  }

  // Far tactical LOD: clean color block without tiny text noise
  if (!exportMode && zoom < 0.3) {
    drawMachineGlyph(
      ctx,
      resident.machine,
      left + 10,
      chip.y - 7,
      14,
      palette,
      iconCache,
    )
    ctx.restore()
    return
  }

  const iconSize = 14
  drawMachineGlyph(
    ctx,
    resident.machine,
    left + 10,
    chip.y - iconSize / 2,
    iconSize,
    palette,
    iconCache,
  )

  // Right-side suffix + optional `+N` folded local nets badge
  let rightCursor = left + chip.width - 9
  ctx.textBaseline = "middle"

  if (resident.foldedCount > 0 && (zoom >= 0.5 || exportMode)) {
    const foldText = `+${resident.foldedCount}`
    ctx.font = `500 9.5px ${palette.fontMono}`
    const fw = ctx.measureText(foldText).width + 8
    const fh = 15
    const fx = rightCursor - fw
    ctx.fillStyle = palette.muted
    ctx.beginPath()
    ctx.roundRect(fx, chip.y - fh / 2, fw, fh, 3.5)
    ctx.fill()
    ctx.fillStyle = palette.mutedForeground
    ctx.textAlign = "center"
    ctx.fillText(foldText, fx + fw / 2, chip.y + 0.5)
    rightCursor = fx - 5
  }

  if (resident.ipShort) {
    ctx.font = `400 10.5px ${palette.fontMono}`
    ctx.fillStyle = palette.mutedForeground
    ctx.textAlign = "right"
    ctx.fillText(resident.ipShort, rightCursor, chip.y + 0.5)
    rightCursor -= ctx.measureText(resident.ipShort).width + 6
  }

  // Hostname
  const textLeft = left + 10 + iconSize + 6
  const maxNameW = rightCursor - textLeft
  ctx.font = `500 11.5px ${palette.fontMono}`
  ctx.fillStyle = palette.cardForeground
  ctx.textAlign = "left"
  ctx.fillText(
    fitText(ctx, resident.machine.hostname, maxNameW, "ch-n"),
    textLeft,
    chip.y + 0.5,
  )

  ctx.restore()
}

function drawZoneBox(
  ctx: CanvasRenderingContext2D,
  box: PositionedMacroBox,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  hoveredId: string | null,
  dragged: boolean,
  zoom: number,
  iconCache: CustomIconCache,
  exportMode: boolean,
): void {
  const zone = box.zone!
  const left = box.x - box.width / 2
  const top = box.y - box.height / 2
  const hovered = hoveredId === box.id
  const isZoneLit = spotlight ? spotlight.litItemIds.has(box.id) : true
  const hasLitChild = spotlight ? spotlight.containerZoneIds.has(box.id) : false
  const isActive = spotlight?.activeId === box.id
  const isMatchRing = Boolean(
    spotlight?.ringAllMatches && isZoneLit && !isActive,
  )

  const frameAlpha = !spotlight
    ? 1
    : isZoneLit
      ? 1
      : hasLitChild
        ? 0.85
        : DIM_ALPHA

  ctx.save()
  ctx.globalAlpha = frameAlpha

  // Zone container body
  ctx.save()
  if (dragged) {
    ctx.shadowColor = palette.shadowLifted
    ctx.shadowBlur = 14
    ctx.shadowOffsetY = 5
  }
  ctx.fillStyle = palette.zoneFill
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 10)
  ctx.fill()
  ctx.restore()

  // Header band clipped to top rounded corners
  ctx.save()
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 10)
  ctx.clip()
  ctx.fillStyle = palette.zoneHeaderFill
  ctx.fillRect(left, top, box.width, ZONE_HEADER_H - 2)
  ctx.strokeStyle = palette.border
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.moveTo(left, top + ZONE_HEADER_H - 2)
  ctx.lineTo(left + box.width, top + ZONE_HEADER_H - 2)
  ctx.stroke()
  ctx.restore()

  // Outer Zone border
  ctx.strokeStyle =
    hovered || dragged ? palette.hoverBorder : palette.border
  ctx.lineWidth = 1.5
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 10)
  ctx.stroke()

  if (isActive || isMatchRing) {
    ctx.strokeStyle = isActive ? palette.primaryRing : palette.primaryRingSoft
    ctx.lineWidth = isActive ? 2.5 : 2
    ctx.beginPath()
    ctx.roundRect(left - 2.5, top - 2.5, box.width + 5, box.height + 5, 12.5)
    ctx.stroke()
  }

  // Header contents (CIDR + host count)
  const headerCy = top + (ZONE_HEADER_H - 2) / 2
  drawVectorGlyph(
    ctx,
    TOPO_GLYPHS.network,
    left + 12,
    headerCy - 7,
    14,
    palette.mutedForeground,
  )

  const headerFontPx =
    !exportMode && zoom < 0.34
      ? Math.min(20, Math.max(12, 10 / Math.max(zoom, 0.12)))
      : 12
  ctx.font = `600 ${headerFontPx.toFixed(1)}px ${palette.fontMono}`
  ctx.fillStyle = palette.foreground
  ctx.textAlign = "left"
  ctx.textBaseline = "middle"
  ctx.fillText(zone.cidr, left + 32, headerCy + 0.5)

  if (zoom >= 0.36 || exportMode) {
    const countLabel =
      zone.residents.length > 0
        ? `${zone.totalHostCount} machine${zone.totalHostCount === 1 ? "" : "s"}`
        : `${zone.attachedPivots.length} gateways · transit`
    ctx.font = `500 10.5px ${palette.fontSans}`
    ctx.fillStyle = palette.mutedForeground
    ctx.textAlign = "right"
    ctx.fillText(countLabel, left + box.width - 12, headerCy + 0.5)
  }

  ctx.restore()

  // Draw resident chips inside the Zone (each chip applies its own spotlight
  // opacity so a single spotlighted resident glows crisply inside a quiet zone!).
  for (const chip of box.residents ?? []) {
    drawResidentChip(
      ctx,
      chip,
      palette,
      spotlight,
      hoveredId === chip.hostId,
      zoom,
      iconCache,
      exportMode,
    )
  }
}

function drawPivotBox(
  ctx: CanvasRenderingContext2D,
  box: PositionedMacroBox,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  hovered: boolean,
  dragged: boolean,
  zoom: number,
  iconCache: CustomIconCache,
  exportMode: boolean,
): void {
  const pivot = box.pivot!
  const { machine } = pivot
  const left = box.x - box.width / 2
  const top = box.y - box.height / 2

  const isLit = spotlight ? spotlight.litItemIds.has(box.id) : true
  const isActive = spotlight?.activeId === box.id
  const isMatchRing = Boolean(spotlight?.ringAllMatches && isLit && !isActive)
  const dimmed = Boolean(spotlight && !isLit)

  ctx.save()
  ctx.globalAlpha = dimmed ? DIM_ALPHA : 1

  ctx.save()
  if (!dimmed && zoom >= 0.28) {
    ctx.shadowColor = dragged ? palette.shadowLifted : palette.shadow
    ctx.shadowBlur = dragged ? 14 : 6
    ctx.shadowOffsetY = dragged ? 4 : 2
  }
  ctx.fillStyle = hovered || dragged ? palette.hoverFill : palette.card
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 8)
  ctx.fill()
  ctx.restore()

  const isTruePivot = pivot.isGateway || pivot.zoneIds.length >= 2
  ctx.strokeStyle =
    hovered || dragged
      ? palette.primary
      : isTruePivot
        ? palette.primaryBorder
        : palette.border
  ctx.lineWidth = isTruePivot ? 1.75 : 1.25
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 8)
  ctx.stroke()

  if (isActive || isMatchRing) {
    ctx.strokeStyle = isActive ? palette.primaryRing : palette.primaryRingSoft
    ctx.lineWidth = isActive ? 2.5 : 2
    ctx.beginPath()
    ctx.roundRect(left - 2.5, top - 2.5, box.width + 5, box.height + 5, 10.5)
    ctx.stroke()
  }

  // Far zoom tactical label
  if (!exportMode && zoom < 0.32) {
    drawMachineGlyph(
      ctx,
      machine,
      left + 12,
      box.y - 8,
      16,
      palette,
      iconCache,
    )
    const fontPx = Math.min(22, Math.max(13, 10.5 / Math.max(zoom, 0.12)))
    ctx.font = `600 ${fontPx.toFixed(1)}px ${palette.fontMono}`
    ctx.fillStyle = palette.foreground
    ctx.textAlign = "left"
    ctx.textBaseline = "middle"
    ctx.fillText(
      fitText(ctx, machine.hostname, box.width - 42, "pv-z"),
      left + 34,
      box.y + 0.5,
    )
    ctx.restore()
    return
  }

  const row1Y = top + 20
  const row2Y = top + 41
  drawMachineGlyph(
    ctx,
    machine,
    left + 12,
    row1Y - 7.5,
    15,
    palette,
    iconCache,
  )

  let badgeLeft = left + box.width - 11
  if (isTruePivot) {
    const tag = "PIVOT"
    ctx.font = `600 9px ${palette.fontSans}`
    const tw = ctx.measureText(tag).width + 10
    const th = 15
    const tx = badgeLeft - tw
    ctx.fillStyle = palette.primarySoftFill
    ctx.strokeStyle = palette.primaryBorder
    ctx.lineWidth = 1
    ctx.beginPath()
    ctx.roundRect(tx, row1Y - th / 2, tw, th, 4)
    ctx.fill()
    ctx.stroke()
    ctx.fillStyle = palette.foreground
    ctx.textAlign = "center"
    ctx.textBaseline = "middle"
    ctx.fillText(tag, tx + tw / 2, row1Y + 0.5)
    badgeLeft = tx - 6
  }

  const titleLeft = left + 33
  ctx.font = `600 12.5px ${palette.fontMono}`
  ctx.fillStyle = palette.cardForeground
  ctx.textAlign = "left"
  ctx.textBaseline = "middle"
  ctx.fillText(
    fitText(ctx, machine.hostname, badgeLeft - titleLeft, "pv-t"),
    titleLeft,
    row1Y + 0.5,
  )

  // Tactical subline
  const parts: string[] = []
  if (machine.os) parts.push(osLabel(machine.os))
  if (pivot.zoneIds.length > 0) {
    parts.push(
      `${pivot.zoneIds.length} zone${pivot.zoneIds.length === 1 ? "" : "s"}`,
    )
  } else if (pivot.standalone) {
    parts.push("no interfaces")
  }
  if (pivot.foldedSubnets.length > 0) {
    parts.push(`+${pivot.foldedSubnets.length} local`)
  } else if (machine.routes.length > 0) {
    parts.push(
      `${machine.routes.length} route${machine.routes.length === 1 ? "" : "s"}`,
    )
  }
  const subline = parts.join(" · ") || "Enumerated machine"

  ctx.font = `400 11px ${palette.fontSans}`
  ctx.fillStyle = palette.mutedForeground
  ctx.fillText(
    fitText(ctx, subline, box.width - 24, "pv-s"),
    left + 12,
    row2Y,
  )

  ctx.restore()
}

function drawFrontierOrOriginBox(
  ctx: CanvasRenderingContext2D,
  box: PositionedMacroBox,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  hovered: boolean,
  dragged: boolean,
): void {
  const left = box.x - box.width / 2
  const top = box.y - box.height / 2
  const isLit = spotlight ? spotlight.litItemIds.has(box.id) : true
  const isActive = spotlight?.activeId === box.id
  const isMatchRing = Boolean(spotlight?.ringAllMatches && isLit && !isActive)
  const dimmed = Boolean(spotlight && !isLit)

  ctx.save()
  ctx.globalAlpha = dimmed ? DIM_ALPHA : 1

  let fill = palette.muted
  let border = palette.mutedDashedBorder
  let accent = palette.mutedForeground
  let heading = "External login origin"
  let value = box.origin?.label ?? ""
  let glyph = TOPO_GLYPHS.monitor

  if (box.kind === "unknown-gateway") {
    fill = palette.amberFill
    border = hovered ? palette.amber : palette.amberBorder
    accent = palette.amberText
    heading = "Unknown gateway"
    value = box.frontier?.value ?? ""
    glyph = TOPO_GLYPHS.help
  } else if (box.kind === "unexplored-subnet") {
    fill = palette.skyFill
    border = hovered ? palette.sky : palette.skyBorder
    accent = palette.skyText
    heading = "Unexplored subnet"
    value = box.frontier?.value ?? ""
    glyph = TOPO_GLYPHS.route
  } else if (hovered) {
    border = palette.hoverBorder
  }

  if (dragged) {
    ctx.save()
    ctx.shadowColor = palette.shadowLifted
    ctx.shadowBlur = 10
    ctx.shadowOffsetY = 3
    ctx.fillStyle = fill
    ctx.beginPath()
    ctx.roundRect(left, top, box.width, box.height, 7)
    ctx.fill()
    ctx.restore()
  } else {
    ctx.fillStyle = fill
    ctx.beginPath()
    ctx.roundRect(left, top, box.width, box.height, 7)
    ctx.fill()
  }

  ctx.save()
  ctx.strokeStyle = border
  ctx.lineWidth = box.kind === "external-origin" ? 1.4 : 1.8
  ctx.setLineDash([5, 3])
  ctx.beginPath()
  ctx.roundRect(left, top, box.width, box.height, 7)
  ctx.stroke()
  ctx.restore()

  if (isActive || isMatchRing) {
    ctx.strokeStyle = isActive ? palette.primaryRing : palette.primaryRingSoft
    ctx.lineWidth = isActive ? 2.4 : 1.8
    ctx.beginPath()
    ctx.roundRect(left - 2.5, top - 2.5, box.width + 5, box.height + 5, 9.5)
    ctx.stroke()
  }

  if (box.kind === "external-origin") {
    drawVectorGlyph(
      ctx,
      glyph,
      left + 11,
      box.y - 7,
      14,
      palette.violetText,
    )
    ctx.font = `500 11.5px ${palette.fontMono}`
    ctx.fillStyle = palette.foreground
    ctx.textAlign = "left"
    ctx.textBaseline = "middle"
    ctx.fillText(
      fitText(ctx, value, box.width - 42, "eo-v"),
      left + 31,
      box.y + 0.5,
    )
  } else {
    const r1 = top + 16
    const r2 = top + 35
    drawVectorGlyph(ctx, glyph, left + 11, r1 - 6.5, 13, accent)
    ctx.font = `500 10.5px ${palette.fontSans}`
    ctx.fillStyle = accent
    ctx.textAlign = "left"
    ctx.textBaseline = "middle"
    ctx.fillText(heading, left + 29, r1 + 0.5)

    ctx.font = `500 12px ${palette.fontMono}`
    ctx.fillStyle = palette.foreground
    ctx.fillText(
      fitText(ctx, value, box.width - 22, "fr-v"),
      left + 11,
      r2,
    )
  }

  ctx.restore()
}

function drawLoginArc(
  ctx: CanvasRenderingContext2D,
  routed: RoutedLoginArc,
  palette: TopologyPalette,
  hovered: boolean,
  zoom: number,
  dashOffset: number,
): void {
  const stroke = palette.violet

  ctx.save()
  ctx.strokeStyle = stroke
  ctx.lineWidth = hovered ? 2.8 : 2.5
  ctx.lineCap = "round"

  // Continuous subtle rail underneath the flowing dashes so short curves and
  // border crossings never disappear inside a dash gap.
  ctx.globalAlpha = 0.3
  ctx.beginPath()
  ctx.moveTo(routed.sx, routed.sy)
  ctx.quadraticCurveTo(routed.cx, routed.cy, routed.tx, routed.ty)
  ctx.stroke()

  ctx.globalAlpha = 1
  ctx.setLineDash([8, 6])
  ctx.lineDashOffset = dashOffset
  ctx.beginPath()
  ctx.moveTo(routed.sx, routed.sy)
  ctx.quadraticCurveTo(routed.cx, routed.cy, routed.tx, routed.ty)
  ctx.stroke()
  ctx.setLineDash([])

  if (zoom >= 0.22) {
    drawArrowhead(
      ctx,
      routed.tx,
      routed.ty,
      routed.endAngle,
      9.5,
      stroke,
    )
  }

  ctx.restore()
}

export function renderZoneScene(params: RenderZoneSceneParams): void {
  const {
    ctx,
    width,
    height,
    dpr,
    camera,
    scene,
    palette,
    spotlight,
    hoveredId,
    draggedBoxId,
    dashOffset,
    iconCache,
    exportMode = false,
  } = params

  ctx.save()
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

  if (exportMode) {
    ctx.fillStyle = palette.card
    ctx.fillRect(0, 0, width, height)
  } else {
    ctx.clearRect(0, 0, width, height)
    drawDotGrid(ctx, width, height, camera, palette)
  }

  const margin = 140 / Math.max(camera.zoom, 0.05)
  const viewMinX = -camera.x / camera.zoom - margin
  const viewMaxX = (width - camera.x) / camera.zoom + margin
  const viewMinY = -camera.y / camera.zoom - margin
  const viewMaxY = (height - camera.y) / camera.zoom + margin

  ctx.translate(camera.x, camera.y)
  ctx.scale(camera.zoom, camera.zoom)

  const effectiveZoom = exportMode ? 1 : camera.zoom
  const arcsVisible = Boolean(spotlight?.forceShowArcs)

  // 1. Subnet Zone Enclosures (and their internal Resident Host Chips)
  for (const box of scene.boxes) {
    if (box.kind !== "zone") continue
    if (
      box.x + box.width / 2 < viewMinX ||
      box.x - box.width / 2 > viewMaxX ||
      box.y + box.height / 2 < viewMinY ||
      box.y - box.height / 2 > viewMaxY
    ) {
      continue
    }
    drawZoneBox(
      ctx,
      box,
      palette,
      spotlight,
      hoveredId,
      draggedBoxId === box.id,
      effectiveZoom,
      iconCache,
      exportMode,
    )
  }

  // 2. Structural & L3 Route Edges (2-pass: background first, spotlighted/hovered on top)
  const fgEdges: RoutedEdge[] = []
  for (const r of scene.edges) {
    if (
      r.maxX < viewMinX ||
      r.minX > viewMaxX ||
      r.maxY < viewMinY ||
      r.minY > viewMaxY
    ) {
      continue
    }
    const lit = spotlight ? spotlight.litEdgeIds.has(r.id) : false
    const hovered = hoveredId === r.id
    if (lit || hovered) {
      fgEdges.push(r)
    } else {
      drawNetworkEdge(
        ctx,
        r,
        palette,
        false,
        Boolean(spotlight && !lit),
        false,
        arcsVisible,
        effectiveZoom,
        dashOffset,
      )
    }
  }
  for (const r of fgEdges) {
    drawNetworkEdge(
      ctx,
      r,
      palette,
      Boolean(spotlight?.litEdgeIds.has(r.id)),
      false,
      hoveredId === r.id,
      arcsVisible,
      effectiveZoom,
      dashOffset,
    )
  }

  // 3. Promoted Pivot Bridge Cards, Frontier Lead Cards & External Origin Cards
  for (const box of scene.boxes) {
    if (box.kind === "zone") continue
    if (
      box.x + box.width / 2 < viewMinX ||
      box.x - box.width / 2 > viewMaxX ||
      box.y + box.height / 2 < viewMinY ||
      box.y - box.height / 2 > viewMaxY
    ) {
      continue
    }
    if (box.kind === "pivot") {
      drawPivotBox(
        ctx,
        box,
        palette,
        spotlight,
        hoveredId === box.id,
        draggedBoxId === box.id,
        effectiveZoom,
        iconCache,
        exportMode,
      )
    } else {
      drawFrontierOrOriginBox(
        ctx,
        box,
        palette,
        spotlight,
        hoveredId === box.id,
        draggedBoxId === box.id,
      )
    }
  }

  // 4. Lateral Movement Curved Jump Arcs (topmost tactical overlay layer!)
  if (arcsVisible && spotlight) {
    for (const arc of scene.loginArcs) {
      if (!spotlight.litArcIds.has(arc.id)) continue
      drawLoginArc(
        ctx,
        arc,
        palette,
        hoveredId === arc.id,
        effectiveZoom,
        dashOffset,
      )
    }
  }

  ctx.restore()
}
