import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { osLabel } from "@/components/minion-sessions/os-icon"
import {
  customIconKey,
  resolveOsGlyph,
  TOPO_GLYPHS,
  type CustomIconCache,
  type VectorGlyph,
} from "@/components/findings/topology/canvas-icons"
import type { TopologyPalette } from "@/components/findings/topology/canvas-theme"
import {
  DIM_ALPHA,
  type SceneSpotlight,
} from "@/components/findings/topology/zone-emphasis"
import { computeSceneBounds } from "@/components/findings/topology/zone-hit-test"
import { renderZoneScene } from "@/components/findings/topology/zone-renderer"
import {
  ZONE_HEADER_H,
  type PositionedMacroBox,
  type PositionedResidentChip,
  type RoutedEdge,
  type RoutedLoginArc,
  type ZoneSceneLayout,
} from "@/lib/topology/zone-layout"

export type TopologyImageFormat = "png" | "svg"

const MARGIN_PX = 64
const MAX_CANVAS_DIMENSION = 12000
const MAX_INNER = MAX_CANVAS_DIMENSION - MARGIN_PX * 2

export interface ExportZoneSceneParams {
  scene: ZoneSceneLayout
  palette: TopologyPalette
  spotlight: SceneSpotlight | null
  iconCache: CustomIconCache
}

export async function exportTopologyPngBlob(
  params: ExportZoneSceneParams,
): Promise<Blob> {
  const bounds = computeSceneBounds(params.scene)
  if (!bounds) throw new Error("nothing to export")

  const rawW = Math.max(1, bounds.maxX - bounds.minX)
  const rawH = Math.max(1, bounds.maxY - bounds.minY)
  const fit = Math.min(1, MAX_INNER / rawW, MAX_INNER / rawH)

  const logicalW = Math.max(1, Math.ceil(rawW * fit) + MARGIN_PX * 2)
  const logicalH = Math.max(1, Math.ceil(rawH * fit) + MARGIN_PX * 2)
  const dpr = Math.min(
    2,
    MAX_CANVAS_DIMENSION / Math.max(logicalW, logicalH, 1),
  )

  const canvas = document.createElement("canvas")
  canvas.width = Math.max(1, Math.round(logicalW * dpr))
  canvas.height = Math.max(1, Math.round(logicalH * dpr))
  const ctx = canvas.getContext("2d")
  if (!ctx) throw new Error("2d context unavailable")

  const cx = (bounds.minX + bounds.maxX) / 2
  const cy = (bounds.minY + bounds.maxY) / 2

  renderZoneScene({
    ctx,
    width: logicalW,
    height: logicalH,
    dpr,
    camera: {
      x: logicalW / 2 - cx * fit,
      y: logicalH / 2 - cy * fit,
      zoom: fit,
    },
    scene: params.scene,
    palette: params.palette,
    spotlight: params.spotlight,
    hoveredId: null,
    draggedBoxId: null,
    dashOffset: 0,
    iconCache: params.iconCache,
    exportMode: true,
  })

  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (blob) resolve(blob)
      else reject(new Error("canvas.toBlob returned null"))
    }, "image/png")
  })
}

function esc(text: string): string {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
}

function truncChars(text: string, maxPx: number, charPx: number): string {
  const cap = Math.max(2, Math.floor(maxPx / charPx))
  if (text.length <= cap) return text
  return `${text.slice(0, Math.max(1, cap - 1))}…`
}

function svgGlyph(
  glyph: VectorGlyph,
  x: number,
  y: number,
  size: number,
  color: string,
): string {
  const scale = (size / 24).toFixed(4)
  if (glyph.mode === "fill") {
    return `<g transform="translate(${x.toFixed(2)} ${y.toFixed(2)}) scale(${scale})"><path d="${glyph.d}" fill="${esc(color)}"/></g>`
  }
  const sw = glyph.strokeWidth ?? 2
  const lj = glyph.linejoin ?? "round"
  return `<g transform="translate(${x.toFixed(2)} ${y.toFixed(2)}) scale(${scale})"><path d="${glyph.d}" fill="none" stroke="${esc(color)}" stroke-width="${sw}" stroke-linecap="round" stroke-linejoin="${lj}"/></g>`
}

function svgMachineGlyph(
  machine: MachineFieldsFragment,
  x: number,
  y: number,
  size: number,
  palette: TopologyPalette,
  iconCache: CustomIconCache,
): string {
  const icon = machine.icon ?? ""
  const color = machine.color || palette.mutedForeground
  if (icon) {
    const entry = iconCache.get(customIconKey(icon, color))
    if (entry) {
      return `<svg x="${x.toFixed(2)}" y="${y.toFixed(2)}" width="${size}" height="${size}" viewBox="${esc(entry.viewBox)}">${entry.svgInner}</svg>`
    }
  }
  if (machine.emoji) {
    const cx = (x + size / 2).toFixed(2)
    const cy = (y + size / 2 + 0.5).toFixed(2)
    return `<text x="${cx}" y="${cy}" text-anchor="middle" dominant-baseline="central" font-family="${esc(palette.fontSans)}" font-size="${Math.round(size * 0.95)}">${esc(machine.emoji)}</text>`
  }
  const osRaw = (machine.os ?? "").trim().toLowerCase()
  return svgGlyph(resolveOsGlyph(osRaw), x, y, size, color)
}

function svgPill(
  text: string,
  cx: number,
  cy: number,
  bg: string,
  border: string,
  fg: string,
  fontMono: string,
): string {
  const pw = text.length * 6.3 + 12
  const ph = 16
  return `<rect x="${(cx - pw / 2).toFixed(2)}" y="${(cy - ph / 2).toFixed(2)}" width="${pw.toFixed(2)}" height="${ph}" rx="4" fill="${esc(bg)}" stroke="${esc(border)}" stroke-width="1"/><text x="${cx.toFixed(2)}" y="${(cy + 0.5).toFixed(2)}" text-anchor="middle" dominant-baseline="central" font-family="${esc(fontMono)}" font-size="10" font-weight="500" fill="${esc(fg)}">${esc(text)}</text>`
}

function svgArrow(
  x: number,
  y: number,
  angleRad: number,
  sz: number,
  color: string,
): string {
  const deg = (angleRad * 180) / Math.PI
  return `<polygon points="0.5,0 ${-sz},${(-sz * 0.56).toFixed(2)} ${(-sz * 0.76).toFixed(2)},0 ${-sz},${(sz * 0.56).toFixed(2)}" fill="${esc(color)}" transform="translate(${x.toFixed(2)} ${y.toFixed(2)}) rotate(${deg.toFixed(2)})"/>`
}

function svgResidentChip(
  chip: PositionedResidentChip,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  iconCache: CustomIconCache,
): string {
  const { hostId, resident } = chip
  const left = chip.x - chip.width / 2
  const top = chip.y - chip.height / 2
  const isLit = spotlight ? spotlight.litItemIds.has(hostId) : true
  const isActive = spotlight?.activeId === hostId
  const opacity = spotlight && !isLit ? 0.24 : 1

  const p: string[] = [`<g opacity="${opacity}">`]
  p.push(
    `<rect x="${left.toFixed(2)}" y="${top.toFixed(2)}" width="${chip.width}" height="${chip.height}" rx="6" fill="${esc(palette.card)}" stroke="${esc(palette.border)}" stroke-width="1"/>`,
  )
  if (isActive) {
    p.push(
      `<rect x="${(left - 2).toFixed(2)}" y="${(top - 2).toFixed(2)}" width="${chip.width + 4}" height="${chip.height + 4}" rx="8" fill="none" stroke="${esc(palette.primaryRing)}" stroke-width="2.25"/>`,
    )
  }
  p.push(
    svgMachineGlyph(
      resident.machine,
      left + 10,
      chip.y - 7,
      14,
      palette,
      iconCache,
    ),
  )

  let rightX = left + chip.width - 9
  if (resident.foldedCount > 0) {
    const fold = `+${resident.foldedCount}`
    const fw = fold.length * 6 + 8
    p.push(
      `<rect x="${(rightX - fw).toFixed(2)}" y="${(chip.y - 7.5).toFixed(2)}" width="${fw}" height="15" rx="3.5" fill="${esc(palette.muted)}"/><text x="${(rightX - fw / 2).toFixed(2)}" y="${(chip.y + 0.5).toFixed(2)}" text-anchor="middle" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="9.5" font-weight="500" fill="${esc(palette.mutedForeground)}">${fold}</text>`,
    )
    rightX -= fw + 5
  }
  if (resident.ipShort) {
    p.push(
      `<text x="${rightX.toFixed(2)}" y="${(chip.y + 0.5).toFixed(2)}" text-anchor="end" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="10.5" fill="${esc(palette.mutedForeground)}">${esc(resident.ipShort)}</text>`,
    )
    rightX -= resident.ipShort.length * 6.5 + 6
  }
  const textLeft = left + 30
  p.push(
    `<text x="${textLeft.toFixed(2)}" y="${(chip.y + 0.5).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="11.5" font-weight="500" fill="${esc(palette.cardForeground)}">${esc(truncChars(resident.machine.hostname, rightX - textLeft, 7))}</text>`,
  )
  p.push(`</g>`)
  return p.join("")
}

function svgZoneBox(
  box: PositionedMacroBox,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  iconCache: CustomIconCache,
): string {
  const zone = box.zone!
  const left = box.x - box.width / 2
  const top = box.y - box.height / 2
  const isLit = spotlight ? spotlight.litItemIds.has(box.id) : true
  const hasLitChild = spotlight ? spotlight.containerZoneIds.has(box.id) : false
  const alpha = !spotlight ? 1 : isLit ? 1 : hasLitChild ? 0.85 : DIM_ALPHA
  const headerCy = top + (ZONE_HEADER_H - 2) / 2
  const countLabel =
    zone.residents.length > 0
      ? `${zone.totalHostCount} machine${zone.totalHostCount === 1 ? "" : "s"}`
      : `${zone.attachedPivots.length} gateways · transit`

  const p: string[] = [`<g opacity="${alpha}">`]
  p.push(
    `<rect x="${left.toFixed(2)}" y="${top.toFixed(2)}" width="${box.width}" height="${box.height}" rx="10" fill="${esc(palette.zoneFill)}" stroke="${esc(palette.border)}" stroke-width="1.5"/>`,
  )
  p.push(
    `<line x1="${left.toFixed(2)}" y1="${(top + ZONE_HEADER_H - 2).toFixed(2)}" x2="${(left + box.width).toFixed(2)}" y2="${(top + ZONE_HEADER_H - 2).toFixed(2)}" stroke="${esc(palette.border)}" stroke-width="1"/>`,
  )
  p.push(
    svgGlyph(
      TOPO_GLYPHS.network,
      left + 12,
      headerCy - 7,
      14,
      palette.mutedForeground,
    ),
  )
  p.push(
    `<text x="${(left + 32).toFixed(2)}" y="${(headerCy + 0.5).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="12" font-weight="600" fill="${esc(palette.foreground)}">${esc(zone.cidr)}</text>`,
  )
  p.push(
    `<text x="${(left + box.width - 12).toFixed(2)}" y="${(headerCy + 0.5).toFixed(2)}" text-anchor="end" dominant-baseline="central" font-family="${esc(palette.fontSans)}" font-size="10.5" font-weight="500" fill="${esc(palette.mutedForeground)}">${esc(countLabel)}</text>`,
  )
  p.push(`</g>`)

  for (const chip of box.residents ?? []) {
    p.push(svgResidentChip(chip, palette, spotlight, iconCache))
  }
  return p.join("")
}

function svgEdge(
  routed: RoutedEdge,
  palette: TopologyPalette,
  lit: boolean,
  dimmed: boolean,
  arcsVisible: boolean,
): string {
  const { edge, segments } = routed
  const stroke =
    edge.kind === "unknown-gw"
      ? palette.amber
      : edge.kind === "unexplored"
        ? palette.sky
        : edge.kind === "l3-route" || lit
          ? palette.primary
          : edge.isGatewayLink
            ? palette.primaryBorder
            : palette.border
  const width =
    edge.kind === "l3-route" || edge.kind === "unknown-gw"
      ? 2
      : edge.isGatewayLink
        ? 1.85
        : 1.5
  const alpha = dimmed ? DIM_ALPHA : arcsVisible && !lit ? 0.35 : 1
  const dash = edge.dashed
    ? ` stroke-dasharray="${edge.kind === "unexplored" ? "4 4" : "6 4"}"`
    : ""

  let d = `M${segments[0].sx.toFixed(2)},${segments[0].sy.toFixed(2)}`
  for (const s of segments) {
    d += ` C${s.c1x.toFixed(2)},${s.c1y.toFixed(2)} ${s.c2x.toFixed(2)},${s.c2y.toFixed(2)} ${s.tx.toFixed(2)},${s.ty.toFixed(2)}`
  }

  const p: string[] = [`<g opacity="${alpha}">`]
  p.push(
    `<path d="${d}" fill="none" stroke="${esc(stroke)}" stroke-width="${width}" stroke-linecap="round"${dash}/>`,
  )
  if (edge.directed) {
    p.push(
      svgArrow(
        routed.endX,
        routed.endY,
        routed.endAngle,
        width >= 2 ? 8 : 7,
        stroke,
      ),
    )
  } else {
    const end = segments[segments.length - 1]
    p.push(
      `<circle cx="${end.tx.toFixed(2)}" cy="${end.ty.toFixed(2)}" r="2.6" fill="${esc(stroke)}"/>`,
    )
  }
  if (edge.label && !dimmed && !arcsVisible) {
    const fg =
      edge.kind === "unknown-gw"
        ? palette.amberText
        : edge.kind === "l3-route"
          ? palette.foreground
          : palette.mutedForeground
    p.push(
      svgPill(
        edge.label,
        routed.labelX,
        routed.labelY,
        palette.card,
        palette.border,
        fg,
        palette.fontMono,
      ),
    )
  }
  p.push(`</g>`)
  return p.join("")
}

function svgCardBox(
  box: PositionedMacroBox,
  palette: TopologyPalette,
  spotlight: SceneSpotlight | null,
  iconCache: CustomIconCache,
): string {
  const left = box.x - box.width / 2
  const top = box.y - box.height / 2
  const isLit = spotlight ? spotlight.litItemIds.has(box.id) : true
  const alpha = spotlight && !isLit ? DIM_ALPHA : 1
  const p: string[] = [`<g opacity="${alpha}">`]

  if (box.kind === "pivot") {
    const pivot = box.pivot!
    const { machine } = pivot
    const isTruePivot = pivot.isGateway || pivot.zoneIds.length >= 2
    p.push(
      `<rect x="${left.toFixed(2)}" y="${top.toFixed(2)}" width="${box.width}" height="${box.height}" rx="8" fill="${esc(palette.card)}" stroke="${esc(isTruePivot ? palette.primaryBorder : palette.border)}" stroke-width="${isTruePivot ? 1.75 : 1.25}"/>`,
    )
    p.push(
      svgMachineGlyph(machine, left + 12, top + 12.5, 15, palette, iconCache),
    )
    let titleMax = box.width - 44
    if (isTruePivot) {
      const tx = left + box.width - 51
      p.push(
        `<rect x="${tx.toFixed(2)}" y="${(top + 12.5).toFixed(2)}" width="40" height="15" rx="4" fill="${esc(palette.primarySoftFill)}" stroke="${esc(palette.primaryBorder)}" stroke-width="1"/><text x="${(tx + 20).toFixed(2)}" y="${(top + 20.5).toFixed(2)}" text-anchor="middle" dominant-baseline="central" font-family="${esc(palette.fontSans)}" font-size="9" font-weight="600" fill="${esc(palette.foreground)}">PIVOT</text>`,
      )
      titleMax -= 46
    }
    p.push(
      `<text x="${(left + 33).toFixed(2)}" y="${(top + 20.5).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="12.5" font-weight="600" fill="${esc(palette.cardForeground)}">${esc(truncChars(machine.hostname, titleMax, 7.5))}</text>`,
    )
    const parts: string[] = []
    if (machine.os) parts.push(osLabel(machine.os))
    if (pivot.zoneIds.length > 0)
      parts.push(
        `${pivot.zoneIds.length} zone${pivot.zoneIds.length === 1 ? "" : "s"}`,
      )
    if (pivot.foldedSubnets.length > 0)
      parts.push(`+${pivot.foldedSubnets.length} local`)
    p.push(
      `<text x="${(left + 12).toFixed(2)}" y="${(top + 41).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontSans)}" font-size="11" fill="${esc(palette.mutedForeground)}">${esc(parts.join(" · ") || "Enumerated machine")}</text>`,
    )
  } else {
    const isGw = box.kind === "unknown-gateway"
    const isUn = box.kind === "unexplored-subnet"
    const fill = isGw
      ? palette.amberFill
      : isUn
        ? palette.skyFill
        : palette.muted
    const border = isGw
      ? palette.amberBorder
      : isUn
        ? palette.skyBorder
        : palette.mutedDashedBorder
    const accent = isGw
      ? palette.amberText
      : isUn
        ? palette.skyText
        : palette.violetText
    const glyph = isGw
      ? TOPO_GLYPHS.help
      : isUn
        ? TOPO_GLYPHS.route
        : TOPO_GLYPHS.monitor
    const value = box.frontier?.value ?? box.origin?.label ?? ""

    p.push(
      `<rect x="${left.toFixed(2)}" y="${top.toFixed(2)}" width="${box.width}" height="${box.height}" rx="7" fill="${esc(fill)}" stroke="${esc(border)}" stroke-width="1.8" stroke-dasharray="5 3"/>`,
    )
    if (box.kind === "external-origin") {
      p.push(svgGlyph(glyph, left + 11, box.y - 7, 14, accent))
      p.push(
        `<text x="${(left + 31).toFixed(2)}" y="${(box.y + 0.5).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="11.5" font-weight="500" fill="${esc(palette.foreground)}">${esc(truncChars(value, box.width - 42, 7.1))}</text>`,
      )
    } else {
      const heading = isGw ? "Unknown gateway" : "Unexplored subnet"
      p.push(svgGlyph(glyph, left + 11, top + 9.5, 13, accent))
      p.push(
        `<text x="${(left + 29).toFixed(2)}" y="${(top + 16.5).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontSans)}" font-size="10.5" font-weight="500" fill="${esc(accent)}">${heading}</text>`,
      )
      p.push(
        `<text x="${(left + 11).toFixed(2)}" y="${(top + 35).toFixed(2)}" dominant-baseline="central" font-family="${esc(palette.fontMono)}" font-size="12" font-weight="500" fill="${esc(palette.foreground)}">${esc(truncChars(value, box.width - 22, 7.2))}</text>`,
      )
    }
  }

  p.push(`</g>`)
  return p.join("")
}

function svgLoginArc(
  routed: RoutedLoginArc,
  palette: TopologyPalette,
): string {
  const stroke = palette.violet
  const p: string[] = [`<g>`]
  p.push(
    `<path d="M${routed.sx.toFixed(2)},${routed.sy.toFixed(2)} Q${routed.cx.toFixed(2)},${routed.cy.toFixed(2)} ${routed.tx.toFixed(2)},${routed.ty.toFixed(2)}" fill="none" stroke="${esc(stroke)}" stroke-width="2.6" stroke-linecap="round"/>`,
  )
  p.push(
    svgArrow(
      routed.tx,
      routed.ty,
      routed.endAngle,
      9.5,
      stroke,
    ),
  )
  p.push(`</g>`)
  return p.join("")
}

export function serializeTopologySvg(params: ExportZoneSceneParams): string {
  const { scene, palette, spotlight, iconCache } = params
  const bounds = computeSceneBounds(scene)
  if (!bounds) throw new Error("nothing to export")

  const vbX = Math.floor(bounds.minX - MARGIN_PX)
  const vbY = Math.floor(bounds.minY - MARGIN_PX)
  const vbW = Math.max(1, Math.ceil(bounds.maxX - bounds.minX + MARGIN_PX * 2))
  const vbH = Math.max(1, Math.ceil(bounds.maxY - bounds.minY + MARGIN_PX * 2))
  const arcsVisible = Boolean(spotlight?.forceShowArcs)

  const out: string[] = [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${vbW}" height="${vbH}" viewBox="${vbX} ${vbY} ${vbW} ${vbH}">`,
    `<rect x="${vbX}" y="${vbY}" width="${vbW}" height="${vbH}" fill="${esc(palette.card)}"/>`,
  ]

  for (const box of scene.boxes) {
    if (box.kind === "zone") {
      out.push(svgZoneBox(box, palette, spotlight, iconCache))
    }
  }
  for (const r of scene.edges) {
    const lit = spotlight ? spotlight.litEdgeIds.has(r.id) : false
    out.push(
      svgEdge(r, palette, lit, Boolean(spotlight && !lit), arcsVisible),
    )
  }
  for (const box of scene.boxes) {
    if (box.kind !== "zone") {
      out.push(svgCardBox(box, palette, spotlight, iconCache))
    }
  }
  if (arcsVisible && spotlight) {
    for (const arc of scene.loginArcs) {
      if (!spotlight.litArcIds.has(arc.id)) continue
      out.push(svgLoginArc(arc, palette))
    }
  }

  out.push(`</svg>`)
  return out.join("\n")
}
