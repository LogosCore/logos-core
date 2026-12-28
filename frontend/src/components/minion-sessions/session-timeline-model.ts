import type { MinionSessionTimelineQuery } from "@/graphql/gql/graphql"

export type TimelineSpan = NonNullable<MinionSessionTimelineQuery["minionSessionTimeline"]>["spans"][number]

export type TimelinePreset = "1h" | "6h" | "24h" | "7d" | "30d" | "all"

export const TIMELINE_PRESETS: readonly { id: TimelinePreset; label: string; ms: number | null }[] = [
  { id: "1h", label: "1h", ms: 60 * 60_000 },
  { id: "6h", label: "6h", ms: 6 * 60 * 60_000 },
  { id: "24h", label: "24h", ms: 24 * 60 * 60_000 },
  { id: "7d", label: "7d", ms: 7 * 24 * 60 * 60_000 },
  { id: "30d", label: "30d", ms: 30 * 24 * 60 * 60_000 },
  { id: "all", label: "All", ms: null },
]

export function presetWindow(preset: TimelinePreset, createdMs: number, endBoundMs: number): [number, number] {
  const def = TIMELINE_PRESETS.find((p) => p.id === preset)
  const to = Math.max(createdMs, endBoundMs)
  if (!def || def.ms === null) {
    const minSpan = Math.max(60_000, to - createdMs)
    return [createdMs, createdMs + minSpan]
  }
  const from = Math.max(createdMs, to - def.ms)
  return [from, Math.max(from + 60_000, to)]
}

export interface AxisTick {
  atMs: number
  label: string
  major: boolean
}

const TICK_STEPS = [
  60_000,           // 1m
  5 * 60_000,       // 5m
  15 * 60_000,      // 15m
  30 * 60_000,      // 30m
  60 * 60_000,      // 1h
  3 * 60 * 60_000,  // 3h
  6 * 60 * 60_000,  // 6h
  12 * 60 * 60_000, // 12h
  24 * 60 * 60_000, // 1d
  2 * 24 * 60 * 60_000,
  7 * 24 * 60 * 60_000,
]

export function pickAxisTickStep(fromMs: number, toMs: number, widthPx: number): number {
  const span = Math.max(1, toMs - fromMs)
  const targetCount = Math.max(3, Math.floor(widthPx / 95))
  const rawStep = span / targetCount
  return TICK_STEPS.find((s) => s >= rawStep) ?? TICK_STEPS[TICK_STEPS.length - 1]
}

export function pickAxisTicks(fromMs: number, toMs: number, widthPx: number): AxisTick[] {
  const step = pickAxisTickStep(fromMs, toMs, widthPx)
  const first = Math.ceil(fromMs / step) * step
  // Include one leading tick just before fromMs so its label slides smoothly
  // off the left edge instead of popping out when its border crosses 0%.
  const start = first > fromMs ? first - step : first
  const ticks: AxisTick[] = []
  for (let t = start; t <= toMs; t += step) {
    const d = new Date(t)
    const isMidnight = d.getHours() === 0 && d.getMinutes() === 0
    const label =
      step >= 24 * 60 * 60_000 || isMidnight
        ? d.toLocaleDateString(undefined, { month: "short", day: "numeric" })
        : d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit", hour12: false })
    ticks.push({ atMs: t, label, major: isMidnight })
  }
  return ticks
}

export interface CoalescedSpan {
  id: string
  kind: string
  startMs: number
  endMs: number
  active: boolean
  count: number
  totalMs: number
  spans: TimelineSpan[]
}

/**
 * Merges consecutive narrow spans of the same kind when the rendered gap
 * between them is under 1.5px and both spans are under 3px wide, keeping
 * zoomed-out multi-day timelines fast and legible.
 */
export function coalesceSpans(spans: readonly TimelineSpan[], fromMs: number, toMs: number, widthPx: number): CoalescedSpan[] {
  const windowMs = Math.max(1, toMs - fromMs)
  const pxPerMs = Math.max(widthPx, 100) / windowMs
  const sorted = [...spans].sort((a, b) => Date.parse(a.startedAt) - Date.parse(b.startedAt))
  const out: CoalescedSpan[] = []

  for (const sp of sorted) {
    const sMs = Date.parse(sp.startedAt)
    const eMs = sp.endedAt ? Date.parse(sp.endedAt) : toMs
    if (eMs <= fromMs || sMs >= toMs) continue
    const cs = Math.max(fromMs, sMs)
    const ce = Math.min(toMs, eMs)
    if (ce <= cs) continue

    const prev = out[out.length - 1]
    if (
      prev &&
      prev.kind === sp.kind &&
      !prev.active &&
      !(!sp.endedAt) &&
      (cs - prev.endMs) * pxPerMs < 1.5 &&
      (prev.endMs - prev.startMs) * pxPerMs < 3 &&
      (ce - cs) * pxPerMs < 3
    ) {
      prev.endMs = Math.max(prev.endMs, ce)
      prev.count += 1
      prev.totalMs += Math.max(0, ce - cs)
      prev.spans.push(sp)
      continue
    }

    out.push({
      id: sp.id,
      kind: sp.kind,
      startMs: cs,
      endMs: ce,
      active: !sp.endedAt,
      count: 1,
      totalMs: Math.max(0, ce - cs),
      spans: [sp],
    })
  }
  return out
}

export interface PackedSpanRow {
  span: TimelineSpan
  startMs: number
  endMs: number
  row: number
}

/** Packs overlapping tunnel or delegation spans into non-overlapping sub-rows. */
export function packConcurrentRows(spans: readonly TimelineSpan[], fromMs: number, toMs: number): { rows: PackedSpanRow[]; rowCount: number } {
  const sorted = [...spans]
    .map((span) => {
      const sMs = Date.parse(span.startedAt)
      const eMs = span.endedAt ? Date.parse(span.endedAt) : toMs
      return { span, startMs: sMs, endMs: Math.max(sMs, eMs) }
    })
    .filter((item) => item.endMs >= fromMs && item.startMs <= toMs)
    .sort((a, b) => a.startMs - b.startMs)

  const rowEnds: number[] = []
  const rows: PackedSpanRow[] = []
  for (const item of sorted) {
    let assigned = rowEnds.findIndex((end) => end <= item.startMs)
    if (assigned < 0) {
      assigned = rowEnds.length
      rowEnds.push(item.endMs)
    } else {
      rowEnds[assigned] = item.endMs
    }
    rows.push({ ...item, row: assigned })
  }
  return { rows, rowCount: Math.max(1, rowEnds.length) }
}

export interface TimelineSummary {
  liveMs: number
  livePct: number
  lateCount: number
  lateMs: number
  lostCount: number
  lostMs: number
  tunnelCount: number
  delegationCount: number
  lostWindows: { startMs: number; endMs: number }[]
}

export function computeTimelineSummary(spans: readonly TimelineSpan[], fromMs: number, toMs: number): TimelineSummary {
  let liveMs = 0
  let totalTrackedMs = 0
  let lateCount = 0
  let lateMs = 0
  let lostCount = 0
  let lostMs = 0
  let tunnelCount = 0
  let delegationCount = 0
  const lostWindows: { startMs: number; endMs: number }[] = []

  for (const sp of spans) {
    if (sp.point) continue
    const sMs = Date.parse(sp.startedAt)
    const eMs = sp.endedAt ? Date.parse(sp.endedAt) : toMs
    const cs = Math.max(fromMs, sMs)
    const ce = Math.min(toMs, eMs)
    if (ce <= cs) continue
    const dur = ce - cs

    if (sp.lane === "STANDING") {
      if (sp.kind === "live" || sp.kind === "connected" || sp.kind === "idle") {
        liveMs += dur
        totalTrackedMs += dur
      } else if (sp.kind === "late") {
        lateCount += 1
        lateMs += dur
        totalTrackedMs += dur
      } else if (sp.kind === "lost" || sp.kind === "unreachable") {
        lostCount += 1
        lostMs += dur
        totalTrackedMs += dur
        lostWindows.push({ startMs: cs, endMs: ce })
      }
    } else if (sp.lane === "TUNNEL") {
      tunnelCount += 1
    } else if (sp.lane === "DELEGATION") {
      delegationCount += 1
    }
  }

  const livePct = totalTrackedMs > 0 ? Math.min(100, Math.max(0, (liveMs / totalTrackedMs) * 100)) : 100
  return { liveMs, livePct, lateCount, lateMs, lostCount, lostMs, tunnelCount, delegationCount, lostWindows }
}

export function formatDurationMs(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000))
  if (s < 60) return `${s}s`
  const m = Math.floor(s / 60)
  const remS = s % 60
  if (m < 60) return remS > 0 ? `${m}m ${remS}s` : `${m}m`
  const h = Math.floor(m / 60)
  const remM = m % 60
  if (h < 24) return remM > 0 ? `${h}h ${remM}m` : `${h}h`
  const d = Math.floor(h / 24)
  const remH = h % 24
  return remH > 0 ? `${d}d ${remH}h` : `${d}d`
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  const units = ["KiB", "MiB", "GiB", "TiB"]
  let val = bytes / 1024
  let u = 0
  while (val >= 1024 && u < units.length - 1) {
    val /= 1024
    u++
  }
  return `${val >= 10 ? val.toFixed(0) : val.toFixed(1)} ${units[u]}`
}

export function standingLabel(kind: string): string {
  switch (kind) {
    case "live":
      return "Live"
    case "connected":
      return "Connected"
    case "idle":
      return "Idle"
    case "late":
      return "Late"
    case "lost":
      return "Lost"
    case "unreachable":
      return "Unreachable"
    case "codec_down":
      return "Codec down"
    case "core_offline":
      return "Core offline"
    case "hello":
      return "Session opened"
    case "restart":
      return "Process restarted"
    case "sleep":
      return "Sleep updated"
    case "archived":
      return "Archived"
    case "restored":
      return "Restored"
    case "closed":
      return "Closed"
    default:
      return kind
  }
}

export function spanLabel(sp: TimelineSpan): string {
  if (sp.lane === "STANDING") return standingLabel(sp.kind)
  if (sp.lane === "ROUTE") {
    if (sp.kind === "conn") {
      const place = sp.connPlace ? `#${sp.connPlace}` : ""
      return [place, sp.channel, sp.connKind].filter(Boolean).join(" · ") || "Connection"
    }
    if (sp.kind === "via") {
      return sp.via.length > 0 ? `Via ${sp.via.map((v) => `#${v.number}`).join(" → ")}` : "Direct"
    }
  }
  if (sp.lane === "TUNNEL") {
    const kindName = sp.kind === "reverse_forward" ? "Reverse" : sp.kind.toUpperCase()
    if (sp.kind === "vpn") {
      return sp.routes.length > 0 ? `VPN ${sp.routes.join(", ")}` : "VPN"
    }
    if (sp.kind === "reverse_forward") {
      const bind = sp.bound || (sp.port ? `:${sp.port}` : "")
      return [kindName, bind, sp.target ? `→ ${sp.target}` : ""].filter(Boolean).join(" ")
    }
    const port = sp.port ? `:${sp.port}` : ""
    return [kindName, port, sp.target].filter(Boolean).join(" ")
  }
  if (sp.lane === "DELEGATION") {
    const base = sp.kind === "reverse_delegate" ? "Reverse delegate" : "Delegate"
    const serves = sp.serves.length > 0 ? sp.serves.join(", ") : ""
    const peers = sp.downstream.length > 0 ? sp.downstream.map((p) => `#${p.number}`).join(", ") : ""
    return [base, serves, peers].filter(Boolean).join(" · ")
  }
  if (sp.lane === "ACTIVITY") {
    return [sp.command, sp.target].filter(Boolean).join(" · ") || sp.kind
  }
  return sp.kind
}
