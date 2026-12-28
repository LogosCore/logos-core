import { useEffect, useMemo, useRef, useState, type MouseEvent, type WheelEvent } from "react"
import {
  ActivityIcon,
  ArchiveIcon,
  ArchiveRestoreIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  FlagIcon,
  LoaderIcon,
  NetworkIcon,
  PlayIcon,
  RefreshCwIcon,
  RotateCcwIcon,
  RouteIcon,
  SquareTerminalIcon,
} from "lucide-react"
import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { Virtuoso, type VirtuosoHandle } from "react-virtuoso"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { MinionSessionTimelineDocument, type MinionSessionFieldsFragment } from "@/graphql/gql/graphql"
import { minionSessionKeys } from "@/graphql/hooks/minion-sessions"
import { graphqlClient } from "@/lib/graphql-client"
import { useNow } from "@/hooks/use-now"
import { useRecordModals } from "@/hooks/use-record-modals"
import { setConsoleTask } from "@/lib/open-session"
import { formatAbsolute } from "@/lib/relative-time"
import { cn } from "@/lib/utils"
import { useInteractWithSession } from "./use-interact"
import {
  coalesceSpans,
  computeTimelineSummary,
  formatBytes,
  formatDurationMs,
  packConcurrentRows,
  pickAxisTicks,
  pickAxisTickStep,
  presetWindow,
  spanLabel,
  standingLabel,
  TIMELINE_PRESETS,
  type CoalescedSpan,
  type TimelinePreset,
  type TimelineSpan,
} from "./session-timeline-model"

type Session = MinionSessionFieldsFragment
type LaneFilter = "ALL" | "STANDING" | "ROUTE" | "TUNNEL" | "DELEGATION" | "ACTIVITY"

const LANE_LABEL_WIDTH = 164
const MIN_ZOOM_MS = 60_000

const LANE_FILTERS: readonly { id: LaneFilter; label: string }[] = [
  { id: "ALL", label: "All" },
  { id: "STANDING", label: "Standing" },
  { id: "ROUTE", label: "Route" },
  { id: "TUNNEL", label: "Tunnels" },
  { id: "DELEGATION", label: "Delegations" },
  { id: "ACTIVITY", label: "Tasks" },
]

// Restrained tinted fills + subtle borders matching SessionModal's STANDING palette.
// Rendered over an opaque bg-background button so overlapping short spans never alpha-blend.
const STANDING_BAR: Record<string, string> = {
  live: "bg-emerald-500/25 border-y border-emerald-600/40 dark:bg-emerald-500/20",
  connected: "bg-emerald-500/30 border-y border-emerald-600/45 dark:bg-emerald-500/25",
  idle: "bg-muted/60 border-y border-dashed border-border",
  late: "bg-amber-500/30 border-y border-amber-600/50 dark:bg-amber-500/25",
  lost: "bg-destructive/25 border-y border-destructive/60 dark:bg-destructive/30",
  unreachable: "bg-destructive/25 border-y border-destructive/60 dark:bg-destructive/30",
  codec_down: "bg-orange-500/25 border-y border-orange-600/50",
  core_offline: "bg-muted/80 border-y border-dashed border-muted-foreground/40",
}

// Higher-severity outages render on top when zoomed out so short lost/late
// spans stay crisp instead of being covered by adjacent live spans.
const STANDING_Z: Record<string, string> = {
  lost: "z-[4]",
  unreachable: "z-[4]",
  codec_down: "z-[3]",
  late: "z-[2]",
  connected: "z-[1]",
  live: "z-[1]",
  idle: "z-[1]",
}

function spanBadgeClass(sp: TimelineSpan): string {
  if (sp.lane === "STANDING") {
    switch (sp.kind) {
      case "live":
      case "connected":
      case "hello":
        return "border-emerald-600/40 text-emerald-600 dark:text-emerald-400"
      case "late":
      case "sleep":
      case "codec_down":
        return "border-amber-600/40 text-amber-600 dark:text-amber-400"
      case "lost":
      case "unreachable":
      case "closed":
        return "border-destructive/40 text-destructive"
      default:
        return "text-muted-foreground"
    }
  }
  if (sp.lane === "ROUTE" && sp.kind === "via") {
    return "border-indigo-500/40 text-indigo-700 dark:text-indigo-300"
  }
  if (sp.lane === "TUNNEL") {
    return "border-sky-600/40 text-sky-700 dark:text-sky-300"
  }
  if (sp.lane === "DELEGATION") {
    return "border-violet-600/40 text-violet-700 dark:text-violet-300"
  }
  if (sp.lane === "ACTIVITY") {
    return "border-teal-600/40 text-teal-700 dark:text-teal-300"
  }
  return "text-muted-foreground"
}

function spanBadgeLabel(sp: TimelineSpan): string {
  if (sp.lane === "STANDING") return standingLabel(sp.kind)
  if (sp.lane === "ROUTE") return sp.kind === "via" ? "Via" : "Connection"
  if (sp.lane === "TUNNEL") {
    if (sp.kind === "reverse_forward") return "Reverse"
    return sp.kind.toUpperCase()
  }
  if (sp.lane === "DELEGATION") {
    return sp.kind === "reverse_delegate" ? "Reverse delegate" : "Delegate"
  }
  if (sp.lane === "ACTIVITY") {
    switch (sp.kind) {
      case "event_sequence":
        return "Event stream"
      case "media_stream":
        return "Media stream"
      case "file_stream":
        return "File stream"
      case "file_transfer":
        return "Transfer"
      case "walk":
        return "Walk"
      default:
        return "Task"
    }
  }
  return sp.kind
}

export function SessionTimelineView({ s }: { s: Session }) {
  const { open } = useRecordModals()
  const interact = useInteractWithSession()
  const trackRef = useRef<HTMLDivElement | null>(null)
  const listRef = useRef<VirtuosoHandle | null>(null)
  const panAnimRef = useRef<{
    rafId: number | null
    currentFrom: number
    targetFrom: number
    spanMs: number
    lastTime: number
  }>({ rafId: null, currentFrom: 0, targetFrom: 0, spanMs: MIN_ZOOM_MS, lastTime: 0 })
  const panBoundsRef = useRef({ createdMs: 0, endBoundMs: 0, trackWidth: 720 })

  const [preset, setPreset] = useState<TimelinePreset>("24h")
  const [customRange, setCustomRange] = useState<[number, number] | null>(null)
  const [laneFilter, setLaneFilter] = useState<LaneFilter>("ALL")
  const [hoverMs, setHoverMs] = useState<number | null>(null)
  const [hoverX, setHoverX] = useState<number | null>(null)
  const [dragStartMs, setDragStartMs] = useState<number | null>(null)
  const [dragEndMs, setDragEndMs] = useState<number | null>(null)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [lostCycle, setLostCycle] = useState(0)
  const [trackWidth, setTrackWidth] = useState(720)
  const now = useNow(15_000)

  useEffect(() => {
    const el = trackRef.current
    if (!el) return
    const update = () => {
      if (el.clientWidth > 0) setTrackWidth(el.clientWidth)
    }
    update()
    const obs = new ResizeObserver(update)
    obs.observe(el)
    return () => obs.disconnect()
  }, [])

  const query = useQuery({
    queryKey: [...minionSessionKeys.timeline(s.id), s.rev],
    queryFn: () => graphqlClient(MinionSessionTimelineDocument, { sessionId: s.id, from: null, to: null }),
    enabled: s.id !== "",
    refetchInterval: 15_000,
    placeholderData: keepPreviousData,
  })
  const timeline = query.data?.minionSessionTimeline
  const createdMs = timeline?.sessionCreatedAt ? Date.parse(timeline.sessionCreatedAt) : Date.parse(s.createdAt)
  const closedMs = timeline?.sessionClosedAt ? Date.parse(timeline.sessionClosedAt) : null
  const serverNowMs = timeline?.serverNow ? Date.parse(timeline.serverNow) : now
  const endBoundMs = closedMs ? Math.min(closedMs, serverNowMs) : serverNowMs

  const [viewFrom, viewTo] = useMemo<[number, number]>(() => {
    if (customRange) return customRange
    return presetWindow(preset, createdMs, endBoundMs)
  }, [customRange, preset, createdMs, endBoundMs])

  const viewSpanMs = Math.max(MIN_ZOOM_MS, viewTo - viewFrom)
  const ticks = useMemo(() => pickAxisTicks(viewFrom, viewTo, trackWidth), [viewFrom, viewTo, trackWidth])

  useEffect(() => {
    panBoundsRef.current = { createdMs, endBoundMs, trackWidth }
  }, [createdMs, endBoundMs, trackWidth])

  const cancelPanAnimation = () => {
    if (panAnimRef.current.rafId !== null) {
      cancelAnimationFrame(panAnimRef.current.rafId)
      panAnimRef.current.rafId = null
    }
  }

  useEffect(() => () => cancelPanAnimation(), [])

  const spans = useMemo(() => timeline?.spans ?? [], [timeline])
  const summary = useMemo(() => computeTimelineSummary(spans, viewFrom, viewTo), [spans, viewFrom, viewTo])

  const standingPrimary = useMemo(
    () =>
      coalesceSpans(
        spans.filter(
          (sp) =>
            sp.lane === "STANDING" &&
            !sp.point &&
            sp.kind !== "codec_down" &&
            sp.kind !== "core_offline",
        ),
        viewFrom,
        viewTo,
        trackWidth,
      ),
    [spans, viewFrom, viewTo, trackWidth],
  )
  const standingOverlays = useMemo(
    () =>
      spans.filter(
        (sp) =>
          sp.lane === "STANDING" &&
          !sp.point &&
          (sp.kind === "codec_down" || sp.kind === "core_offline"),
      ),
    [spans],
  )
  const standingPoints = useMemo(
    () =>
      spans.filter((sp) => {
        if (sp.lane !== "STANDING" || !sp.point) return false
        const at = Date.parse(sp.startedAt)
        return at >= viewFrom && at <= viewTo
      }),
    [spans, viewFrom, viewTo],
  )

  const connSpans = useMemo(
    () => spans.filter((sp) => sp.lane === "ROUTE" && sp.kind === "conn"),
    [spans],
  )
  const viaSpans = useMemo(
    () => spans.filter((sp) => sp.lane === "ROUTE" && sp.kind === "via"),
    [spans],
  )
  const tunnelPacked = useMemo(
    () => packConcurrentRows(spans.filter((sp) => sp.lane === "TUNNEL"), viewFrom, viewTo),
    [spans, viewFrom, viewTo],
  )
  const delegationPacked = useMemo(
    () => packConcurrentRows(spans.filter((sp) => sp.lane === "DELEGATION"), viewFrom, viewTo),
    [spans, viewFrom, viewTo],
  )
  const activityPacked = useMemo(
    () => packConcurrentRows(spans.filter((sp) => sp.lane === "ACTIVITY"), viewFrom, viewTo),
    [spans, viewFrom, viewTo],
  )

  // Chronological list of spans overlapping the current window, newest first.
  const listEntries = useMemo(() => {
    const out = spans.filter((sp) => {
      if (laneFilter !== "ALL" && sp.lane !== laneFilter) return false
      const sMs = Date.parse(sp.startedAt)
      if (sMs > viewTo) return false
      if (sp.point) return sMs >= viewFrom
      const eMs = sp.endedAt ? Date.parse(sp.endedAt) : serverNowMs
      return eMs >= viewFrom
    })
    out.sort((a, b) => Date.parse(b.startedAt) - Date.parse(a.startedAt))
    return out
  }, [spans, laneFilter, viewFrom, viewTo, serverNowMs])

  const selectSpan = (sp: TimelineSpan) => {
    setSelectedId(sp.id)
    if (laneFilter !== "ALL" && sp.lane !== laneFilter) {
      setLaneFilter("ALL")
      return
    }
    const idx = listEntries.findIndex((e) => e.id === sp.id)
    if (idx >= 0) {
      listRef.current?.scrollToIndex({ index: idx, align: "center", behavior: "smooth" })
    }
  }

  const xPct = (ms: number) => Math.max(0, Math.min(100, ((ms - viewFrom) / viewSpanMs) * 100))

  const msFromMouse = (e: MouseEvent<HTMLDivElement>): { ms: number; x: number } | null => {
    const el = trackRef.current
    if (!el) return null
    const rect = el.getBoundingClientRect()
    if (rect.width <= 0) return null
    const x = Math.max(0, Math.min(rect.width, e.clientX - rect.left))
    return { ms: viewFrom + (x / rect.width) * viewSpanMs, x }
  }

  const handleMouseMove = (e: MouseEvent<HTMLDivElement>) => {
    const pos = msFromMouse(e)
    if (!pos) return
    setHoverMs(pos.ms)
    setHoverX(pos.x)
    if (dragStartMs !== null) {
      setDragEndMs(pos.ms)
    }
  }

  const handleMouseDown = (e: MouseEvent<HTMLDivElement>) => {
    if (e.button !== 0) return
    const pos = msFromMouse(e)
    if (!pos) return
    setDragStartMs(pos.ms)
    setDragEndMs(pos.ms)
  }

  const handleMouseUp = () => {
    if (dragStartMs !== null && dragEndMs !== null) {
      const a = Math.min(dragStartMs, dragEndMs)
      const b = Math.max(dragStartMs, dragEndMs)
      if (b - a >= MIN_ZOOM_MS && b - a < viewSpanMs * 0.95) {
        cancelPanAnimation()
        setCustomRange([a, b])
      }
    }
    setDragStartMs(null)
    setDragEndMs(null)
  }

  const clampPanFrom = (from: number, span: number, minMs: number, maxMs: number) => {
    let nextFrom = from
    if (nextFrom < minMs) nextFrom = minMs
    if (nextFrom + span > maxMs) nextFrom = Math.max(minMs, maxMs - span)
    return nextFrom
  }

  const shiftWindow = (shift: number) => {
    panBoundsRef.current = { createdMs, endBoundMs, trackWidth }
    const anim = panAnimRef.current
    const active = anim.rafId !== null
    const span = active ? anim.spanMs : viewSpanMs
    const baseFrom = active ? anim.targetFrom : viewFrom
    const nextTarget = clampPanFrom(baseFrom + shift, span, createdMs, endBoundMs)

    if (!active) {
      if (nextTarget === viewFrom) return
      anim.currentFrom = viewFrom
      anim.spanMs = span
      anim.lastTime = performance.now()
    }
    anim.targetFrom = nextTarget

    if (anim.rafId !== null) return

    // Smoothly interpolate pan position and cap per-frame displacement below
    // 1/3 of the axis tick step so periodic hour ticks cannot trigger the
    // wagon-wheel (reverse-motion) optical illusion during wheel/button pans.
    const stepFrame = (nowTs: number) => {
      const { createdMs: minMs, endBoundMs: maxMs, trackWidth: widthPx } = panBoundsRef.current
      const dt = Math.min(50, Math.max(1, nowTs - anim.lastTime))
      anim.lastTime = nowTs

      const clampedTarget = clampPanFrom(anim.targetFrom, anim.spanMs, minMs, maxMs)
      anim.targetFrom = clampedTarget
      const remaining = clampedTarget - anim.currentFrom
      const snapEps = (anim.spanMs / Math.max(widthPx, 240)) * 0.5

      if (Math.abs(remaining) <= snapEps) {
        anim.currentFrom = clampedTarget
        anim.rafId = null
        setCustomRange([clampedTarget, Math.max(clampedTarget + MIN_ZOOM_MS, Math.min(maxMs, clampedTarget + anim.spanMs))])
        return
      }

      const tickStepMs = pickAxisTickStep(anim.currentFrom, anim.currentFrom + anim.spanMs, widthPx)
      const maxFrameDelta = tickStepMs * 0.32
      const alpha = 1 - Math.exp(-dt / 45)
      let delta = remaining * alpha
      if (Math.abs(delta) > maxFrameDelta) {
        delta = Math.sign(delta) * maxFrameDelta
      }

      anim.currentFrom = clampPanFrom(anim.currentFrom + delta, anim.spanMs, minMs, maxMs)
      setCustomRange([
        anim.currentFrom,
        Math.max(anim.currentFrom + MIN_ZOOM_MS, Math.min(maxMs, anim.currentFrom + anim.spanMs)),
      ])
      anim.rafId = requestAnimationFrame(stepFrame)
    }

    anim.rafId = requestAnimationFrame(stepFrame)
  }

  const handleWheel = (e: WheelEvent<HTMLDivElement>) => {
    const deltaScale = e.deltaMode === 1 ? 32 : e.deltaMode === 2 ? trackWidth : 1
    const rawDelta = (Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY) * deltaScale
    if (Math.abs(rawDelta) < 2) return
    if (e.ctrlKey || e.metaKey) {
      cancelPanAnimation()
      const el = trackRef.current
      if (!el) return
      const rect = el.getBoundingClientRect()
      const ratio = rect.width > 0 ? Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width)) : 0.5
      const anchor = viewFrom + ratio * viewSpanMs
      const factor = e.deltaY > 0 ? 1.35 : 0.72
      const nextSpan = Math.max(MIN_ZOOM_MS, Math.min(Math.max(MIN_ZOOM_MS, endBoundMs - createdMs), viewSpanMs * factor))
      let nextFrom = anchor - ratio * nextSpan
      let nextTo = nextFrom + nextSpan
      if (nextFrom < createdMs) {
        nextFrom = createdMs
        nextTo = Math.min(endBoundMs, nextFrom + nextSpan)
      }
      if (nextTo > endBoundMs) {
        nextTo = endBoundMs
        nextFrom = Math.max(createdMs, nextTo - nextSpan)
      }
      setCustomRange([nextFrom, Math.max(nextFrom + MIN_ZOOM_MS, nextTo)])
      return
    }
    const shift = (rawDelta / Math.max(trackWidth, 240)) * viewSpanMs * 0.5
    shiftWindow(shift)
  }

  const panBy = (dir: -1 | 1) => shiftWindow(viewSpanMs * 0.5 * dir)

  const jumpToLostOutage = () => {
    if (summary.lostWindows.length === 0) return
    cancelPanAnimation()
    const w = summary.lostWindows[lostCycle % summary.lostWindows.length]
    setLostCycle((c) => c + 1)
    const pad = Math.max(5 * 60_000, (w.endMs - w.startMs) * 0.35)
    setCustomRange([Math.max(createdMs, w.startMs - pad), Math.min(endBoundMs, w.endMs + pad)])
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {/* Top toolbar: matches FeedbackView / IdentityView edge-to-edge header */}
      <div className="flex flex-wrap items-center gap-2 border-b px-4 py-2">
        <div className="inline-flex items-center rounded-md border bg-muted/40 p-0.5">
          {TIMELINE_PRESETS.map((p) => {
            const active = !customRange && preset === p.id
            return (
              <button
                key={p.id}
                type="button"
                onClick={() => {
                  cancelPanAnimation()
                  setPreset(p.id)
                  setCustomRange(null)
                }}
                className={cn(
                  "rounded-sm px-2 py-0.5 text-xs font-medium transition-colors",
                  active ? "bg-background text-foreground shadow-2xs" : "text-muted-foreground hover:text-foreground",
                )}
              >
                {p.label}
              </button>
            )
          })}
        </div>
        <div className="inline-flex items-center gap-1">
          <Button variant="outline" size="icon-xs" onClick={() => panBy(-1)} disabled={viewFrom <= createdMs} title="Pan earlier">
            <ChevronLeftIcon />
          </Button>
          <Button variant="outline" size="icon-xs" onClick={() => panBy(1)} disabled={viewTo >= endBoundMs} title="Pan later">
            <ChevronRightIcon />
          </Button>
          {customRange && (
            <Button
              variant="ghost"
              size="xs"
              onClick={() => {
                cancelPanAnimation()
                setCustomRange(null)
              }}
              title="Reset zoom to preset"
            >
              <RotateCcwIcon className="size-3.5" />
              Reset
            </Button>
          )}
        </div>

        <div className="ml-auto flex flex-wrap items-center gap-2">
          <Badge variant="outline" className="border-emerald-600/40 text-emerald-600 tabular-nums dark:text-emerald-400">
            Live {summary.livePct.toFixed(summary.livePct === 100 ? 0 : 1)}%
          </Badge>
          {summary.lostCount > 0 && (
            <button type="button" onClick={jumpToLostOutage} title="Click to zoom to a Lost outage in this window">
              <Badge variant="outline" className="cursor-pointer border-destructive/40 text-destructive tabular-nums hover:bg-destructive/10">
                Lost {summary.lostCount}× · {formatDurationMs(summary.lostMs)}
              </Badge>
            </button>
          )}
          {summary.lateCount > 0 && (
            <Badge variant="outline" className="border-amber-600/40 text-amber-600 tabular-nums dark:text-amber-400">
              Late {summary.lateCount}× · {formatDurationMs(summary.lateMs)}
            </Badge>
          )}
          {query.isFetching && <LoaderIcon className="size-3.5 animate-spin text-muted-foreground" />}
        </div>
      </div>

      {/* Edge-to-edge swimlanes chart */}
      <div className="relative flex shrink-0 flex-col border-b bg-background">
        {/* Time ruler */}
        <div className="flex border-b bg-muted/30">
          <div
            className="flex shrink-0 items-center border-r px-4 py-1 text-xs text-muted-foreground"
            style={{ width: LANE_LABEL_WIDTH }}
          >
            {hoverMs !== null ? (
              <span className="font-mono text-[11px] text-foreground tabular-nums">{formatAbsolute(new Date(hoverMs).toISOString())}</span>
            ) : (
              <span className="text-[11px]">Drag to zoom</span>
            )}
          </div>
          <div
            ref={trackRef}
            onMouseMove={handleMouseMove}
            onMouseLeave={() => {
              setHoverMs(null)
              setHoverX(null)
            }}
            onMouseDown={handleMouseDown}
            onMouseUp={handleMouseUp}
            onWheel={handleWheel}
            className="relative h-7 flex-1 cursor-crosshair overflow-hidden select-none"
          >
            {ticks.map((t) => (
              <div
                key={t.atMs}
                className={cn(
                  "pointer-events-none absolute top-0 bottom-0 whitespace-nowrap border-l pl-1.5 text-[11px] leading-7 font-mono tabular-nums",
                  t.major ? "border-border font-medium text-foreground" : "border-border/60 text-muted-foreground",
                )}
                style={{ left: `${((t.atMs - viewFrom) / viewSpanMs) * 100}%` }}
              >
                {t.label}
              </div>
            ))}
          </div>
        </div>

        {/* Lanes body */}
        <div
          className="relative flex flex-col divide-y"
          onMouseMove={handleMouseMove}
          onMouseLeave={() => {
            setHoverMs(null)
            setHoverX(null)
          }}
          onMouseDown={handleMouseDown}
          onMouseUp={handleMouseUp}
          onWheel={handleWheel}
        >
          {ticks.map((t) => {
            if (t.atMs < viewFrom || t.atMs > viewTo) return null
            const pct = (t.atMs - viewFrom) / viewSpanMs
            return (
              <div
                key={`grid-${t.atMs}`}
                className={cn(
                  "pointer-events-none absolute top-0 bottom-0 w-px",
                  t.major ? "bg-border/50" : "bg-border/25",
                )}
                style={{
                  left: `calc(${LANE_LABEL_WIDTH}px + (100% - ${LANE_LABEL_WIDTH}px) * ${pct})`,
                }}
              />
            )
          })}
          {hoverX !== null && (
            <div
              className="pointer-events-none absolute top-0 bottom-0 z-20 w-px bg-foreground/35"
              style={{ left: LANE_LABEL_WIDTH + hoverX }}
            />
          )}
          {dragStartMs !== null && dragEndMs !== null && Math.abs(dragEndMs - dragStartMs) > 0 && (
            <div
              className="pointer-events-none absolute top-0 bottom-0 z-10 border-x border-primary/50 bg-primary/10"
              style={{
                left: `calc(${LANE_LABEL_WIDTH}px + (100% - ${LANE_LABEL_WIDTH}px) * ${xPct(Math.min(dragStartMs, dragEndMs)) / 100})`,
                width: `calc((100% - ${LANE_LABEL_WIDTH}px) * ${(xPct(Math.max(dragStartMs, dragEndMs)) - xPct(Math.min(dragStartMs, dragEndMs))) / 100})`,
              }}
            />
          )}

          {/* Lane 1: Standing */}
          <LaneRow label="Standing" icon={<ActivityIcon className="size-3.5" />} height={54}>
            <div className="relative h-4 w-full">
              {standingPoints.map((pt) => (
                <button
                  key={pt.id}
                  type="button"
                  onClick={(e) => {
                    e.stopPropagation()
                    selectSpan(pt)
                  }}
                  title={`${standingLabel(pt.kind)} · ${formatAbsolute(pt.startedAt)}`}
                  className={cn(
                    "absolute top-0.5 -translate-x-1/2 rounded-full border bg-background p-0.5 text-muted-foreground hover:text-foreground",
                    selectedId === pt.id && "ring-1 ring-foreground/60 text-foreground",
                  )}
                  style={{ left: `${xPct(Date.parse(pt.startedAt))}%` }}
                >
                  <PointMarkerIcon kind={pt.kind} />
                </button>
              ))}
            </div>
            <div className="relative h-5 w-full overflow-hidden rounded-sm bg-muted/25">
              {standingPrimary.map((c: CoalescedSpan, idx: number) => {
                // LaneRow adds px-2 (16px total) around the bar relative to trackRef.
                const barWidth = Math.max(1, trackWidth - 16)
                const leftPx = Math.floor((xPct(c.startMs) / 100) * barWidth)
                let rightPx = Math.ceil((xPct(c.endMs) / 100) * barWidth)
                const next = standingPrimary[idx + 1]
                if (next) {
                  const nextLeftPx = Math.floor((xPct(next.startMs) / 100) * barWidth)
                  if (Math.abs(nextLeftPx - rightPx) <= 1) {
                    rightPx = nextLeftPx
                  }
                }
                const widthPx = Math.max(2, rightPx - leftPx)
                const title =
                  c.count > 1
                    ? `${standingLabel(c.kind)} (${c.count}× · total ${formatDurationMs(c.totalMs)})`
                    : `${standingLabel(c.kind)} · ${formatDurationMs(c.totalMs)}`
                const isSel = c.spans.some((sp) => sp.id === selectedId)
                return (
                  <button
                    key={c.id}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation()
                      selectSpan(c.spans[0])
                    }}
                    title={title}
                    className={cn(
                      "absolute top-0 bottom-0 bg-background transition-opacity hover:brightness-95 dark:hover:brightness-110",
                      STANDING_Z[c.kind] ?? "z-[1]",
                      isSel && "z-[6] ring-1 ring-inset ring-foreground/60",
                    )}
                    style={{ left: `${leftPx}px`, width: `${widthPx}px` }}
                  >
                    <span className={cn("block h-full w-full", STANDING_BAR[c.kind] ?? "bg-muted-foreground/30")} />
                  </button>
                )
              })}
              {standingOverlays.map((sp) => {
                const sMs = Math.max(viewFrom, Date.parse(sp.startedAt))
                const eMs = Math.min(viewTo, sp.endedAt ? Date.parse(sp.endedAt) : viewTo)
                if (eMs <= sMs) return null
                const left = xPct(sMs)
                const width = Math.max(0.4, xPct(eMs) - left)
                return (
                  <button
                    key={sp.id}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation()
                      selectSpan(sp)
                    }}
                    title={`${standingLabel(sp.kind)} · ${formatDurationMs(eMs - sMs)}`}
                    className={cn(
                      "absolute top-0 bottom-0 z-[5] flex items-center justify-center overflow-hidden text-[10px] font-medium text-muted-foreground",
                      STANDING_BAR[sp.kind] ?? "bg-muted",
                      selectedId === sp.id && "z-[6] ring-1 ring-inset ring-foreground/60",
                    )}
                    style={{ left: `${left}%`, width: `${width}%` }}
                  >
                    {(width / 100) * trackWidth >= 28 && <span className="truncate px-1">{standingLabel(sp.kind)}</span>}
                  </button>
                )
              })}
            </div>
          </LaneRow>

          {/* Lane 2: Connection & Route */}
          <LaneRow label="Connection & Route" icon={<RouteIcon className="size-3.5" />} height={58}>
            <div className="relative h-5 w-full overflow-hidden rounded-sm bg-muted/15">
              {connSpans.map((sp) => {
                const sMs = Math.max(viewFrom, Date.parse(sp.startedAt))
                const eMs = Math.min(viewTo, sp.endedAt ? Date.parse(sp.endedAt) : viewTo)
                if (eMs <= sMs) return null
                const left = xPct(sMs)
                const width = Math.max(0.4, xPct(eMs) - left)
                const label = spanLabel(sp)
                return (
                  <button
                    key={sp.id}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation()
                      selectSpan(sp)
                    }}
                    title={`${label}${sp.reason ? ` (${sp.reason})` : ""}`}
                    className={cn(
                      "absolute top-0 bottom-0 flex items-center overflow-hidden border border-border/80 bg-muted/60 px-1.5 text-[11px] font-medium text-foreground hover:bg-muted",
                      selectedId === sp.id && "ring-1 ring-foreground/60",
                    )}
                    style={{ left: `${left}%`, width: `${width}%` }}
                  >
                    {(width / 100) * trackWidth >= 24 && <span className="truncate">{label}</span>}
                  </button>
                )
              })}
            </div>
            <div className="relative h-5 w-full overflow-hidden rounded-sm bg-muted/10">
              {viaSpans.map((sp) => {
                const sMs = Math.max(viewFrom, Date.parse(sp.startedAt))
                const eMs = Math.min(viewTo, sp.endedAt ? Date.parse(sp.endedAt) : viewTo)
                if (eMs <= sMs) return null
                const left = xPct(sMs)
                const width = Math.max(0.4, xPct(eMs) - left)
                const label = spanLabel(sp)
                return (
                  <button
                    key={sp.id}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation()
                      selectSpan(sp)
                    }}
                    title={label}
                    className={cn(
                      "absolute top-0 bottom-0 flex items-center overflow-hidden rounded-sm border border-indigo-500/35 bg-indigo-500/12 px-1.5 text-[11px] font-medium text-indigo-700 hover:bg-indigo-500/20 dark:text-indigo-300",
                      selectedId === sp.id && "ring-1 ring-foreground/60",
                    )}
                    style={{ left: `${left}%`, width: `${width}%` }}
                  >
                    {(width / 100) * trackWidth >= 24 && <span className="truncate">{label}</span>}
                  </button>
                )
              })}
              {viaSpans.length === 0 && (
                <span className="px-1.5 text-[11px] leading-5 text-muted-foreground/70">Direct</span>
              )}
            </div>
          </LaneRow>

          {/* Lane 3: Tunnels */}
          <LaneRow
            label="Tunnels"
            icon={<NetworkIcon className="size-3.5" />}
            height={Math.max(38, tunnelPacked.rowCount * 24 + 12)}
          >
            {tunnelPacked.rows.length === 0 ? (
              <div className="flex h-5 items-center text-xs text-muted-foreground/60">No tunnels in this window</div>
            ) : (
              <div className="relative w-full" style={{ height: tunnelPacked.rowCount * 24 }}>
                {tunnelPacked.rows.map(({ span: sp, startMs, endMs, row }) => {
                  const sMs = Math.max(viewFrom, startMs)
                  const eMs = Math.min(viewTo, endMs)
                  const left = xPct(sMs)
                  const width = Math.max(0.5, xPct(eMs) - left)
                  const label = spanLabel(sp)
                  return (
                    <button
                      key={sp.id}
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        selectSpan(sp)
                      }}
                      title={`${label} · ${formatDurationMs(endMs - startMs)}`}
                      className={cn(
                        "absolute flex h-5 items-center overflow-hidden rounded-sm border border-sky-600/35 bg-sky-500/12 px-1.5 text-[11px] font-medium text-sky-700 hover:bg-sky-500/20 dark:text-sky-300",
                        !sp.endedAt && "border-r-2 border-r-sky-500",
                        selectedId === sp.id && "ring-1 ring-foreground/60",
                      )}
                      style={{ left: `${left}%`, width: `${width}%`, top: row * 24 + 2 }}
                    >
                      {(width / 100) * trackWidth >= 24 && <span className="truncate">{label}</span>}
                    </button>
                  )
                })}
              </div>
            )}
          </LaneRow>

          {/* Lane 4: Delegations */}
          <LaneRow
            label="Delegations"
            icon={<RouteIcon className="size-3.5" />}
            height={Math.max(38, delegationPacked.rowCount * 24 + 12)}
          >
            {delegationPacked.rows.length === 0 ? (
              <div className="flex h-5 items-center text-xs text-muted-foreground/60">No delegations in this window</div>
            ) : (
              <div className="relative w-full" style={{ height: delegationPacked.rowCount * 24 }}>
                {delegationPacked.rows.map(({ span: sp, startMs, endMs, row }) => {
                  const sMs = Math.max(viewFrom, startMs)
                  const eMs = Math.min(viewTo, endMs)
                  const left = xPct(sMs)
                  const width = Math.max(0.5, xPct(eMs) - left)
                  const label = spanLabel(sp)
                  return (
                    <button
                      key={sp.id}
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        selectSpan(sp)
                      }}
                      title={`${label} · ${formatDurationMs(endMs - startMs)}`}
                      className={cn(
                        "absolute flex h-5 items-center overflow-hidden rounded-sm border border-violet-600/35 bg-violet-500/12 px-1.5 text-[11px] font-medium text-violet-700 hover:bg-violet-500/20 dark:text-violet-300",
                        !sp.endedAt && "border-r-2 border-r-violet-500",
                        selectedId === sp.id && "ring-1 ring-foreground/60",
                      )}
                      style={{ left: `${left}%`, width: `${width}%`, top: row * 24 + 2 }}
                    >
                      {(width / 100) * trackWidth >= 24 && <span className="truncate">{label}</span>}
                    </button>
                  )
                })}
              </div>
            )}
          </LaneRow>

          {/* Lane 5: Long-running tasks & streams */}
          <LaneRow
            label="Tasks"
            icon={<SquareTerminalIcon className="size-3.5" />}
            height={Math.max(38, activityPacked.rowCount * 24 + 12)}
          >
            {activityPacked.rows.length === 0 ? (
              <div className="flex h-5 items-center text-xs text-muted-foreground/60">No long-running tasks in this window</div>
            ) : (
              <div className="relative w-full" style={{ height: activityPacked.rowCount * 24 }}>
                {activityPacked.rows.map(({ span: sp, startMs, endMs, row }) => {
                  const sMs = Math.max(viewFrom, startMs)
                  const eMs = Math.min(viewTo, endMs)
                  const left = xPct(sMs)
                  const width = Math.max(0.5, xPct(eMs) - left)
                  const label = spanLabel(sp)
                  return (
                    <button
                      key={sp.id}
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        selectSpan(sp)
                      }}
                      title={`${spanBadgeLabel(sp)} · ${label} · ${formatDurationMs(endMs - startMs)}`}
                      className={cn(
                        "absolute flex h-5 items-center overflow-hidden rounded-sm border border-teal-600/35 bg-teal-500/12 px-1.5 text-[11px] font-medium text-teal-700 hover:bg-teal-500/20 dark:text-teal-300",
                        !sp.endedAt && "border-r-2 border-r-teal-500",
                        selectedId === sp.id && "ring-1 ring-foreground/60",
                      )}
                      style={{ left: `${left}%`, width: `${width}%`, top: row * 24 + 2 }}
                    >
                      {(width / 100) * trackWidth >= 24 && <span className="truncate">{label}</span>}
                    </button>
                  )
                })}
              </div>
            )}
          </LaneRow>
        </div>
      </div>

      {/* Sub-header for the chronological list below (matches IdentityView / FeedbackView) */}
      <div className="flex flex-wrap items-center gap-2 border-b bg-muted/20 px-4 py-1.5 text-xs">
        <div className="flex items-center gap-1">
          {LANE_FILTERS.map((f) => (
            <button
              key={f.id}
              type="button"
              onClick={() => setLaneFilter(f.id)}
              className={cn(
                "rounded-md px-2 py-0.5 font-medium transition-colors",
                laneFilter === f.id
                  ? "bg-muted text-foreground"
                  : "text-muted-foreground hover:bg-muted/50 hover:text-foreground",
              )}
            >
              {f.label}
            </button>
          ))}
        </div>
        <span className="ml-auto text-muted-foreground tabular-nums">
          {listEntries.length} {listEntries.length === 1 ? "entry" : "entries"} in window
        </span>
      </div>

      {/* Chronological spans & events list, matching IdentityView's Virtuoso rows */}
      {query.isLoading ? (
        <div className="flex flex-1 items-center justify-center p-6 text-muted-foreground">
          <LoaderIcon className="size-4 animate-spin" />
        </div>
      ) : query.isError ? (
        <p className="p-6 text-sm text-red-600 dark:text-red-400">
          {query.error instanceof Error ? query.error.message : "Couldn't read the timeline."}
        </p>
      ) : listEntries.length === 0 ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center text-muted-foreground">
          <ActivityIcon className="size-6 opacity-50" />
          <p className="text-sm">No timeline entries in this window.</p>
        </div>
      ) : (
        <Virtuoso
          ref={listRef}
          data={listEntries}
          className="min-h-0 flex-1"
          style={{ height: "100%" }}
          computeItemKey={(_, sp) => sp.id}
          itemContent={(_, sp) => {
            const startMs = Date.parse(sp.startedAt)
            const endMs = sp.endedAt ? Date.parse(sp.endedAt) : serverNowMs
            const isSel = selectedId === sp.id
            return (
              <div
                onClick={() => setSelectedId(isSel ? null : sp.id)}
                className={cn(
                  "flex cursor-pointer flex-wrap items-baseline gap-x-3 gap-y-1 border-b px-4 py-1.5 text-sm transition-colors hover:bg-muted/30",
                  isSel && "bg-muted/50",
                )}
              >
                <span className="w-36 shrink-0 font-mono text-xs text-muted-foreground tabular-nums">
                  <FormattedDateTimeText date={sp.startedAt} />
                </span>
                <Badge variant="outline" className={spanBadgeClass(sp)}>
                  {spanBadgeLabel(sp)}
                </Badge>
                <span className="font-medium">{spanLabel(sp)}</span>
                {!sp.point && (
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {formatDurationMs(Math.max(0, endMs - startMs))}
                    {!sp.endedAt && " · active"}
                  </span>
                )}
                {sp.pid != null && <span className="font-mono text-xs text-muted-foreground">PID {sp.pid}</span>}
                {sp.intervalMs != null && (
                  <span className="text-xs text-muted-foreground tabular-nums">
                    every {formatDurationMs(sp.intervalMs)}
                    {sp.jitter ? ` ±${sp.jitter}%` : ""}
                  </span>
                )}
                {sp.streams != null && (
                  <span className="text-xs text-muted-foreground tabular-nums">{sp.streams} streams</span>
                )}
                {(sp.up != null || sp.down != null) && (
                  <span className="font-mono text-xs text-muted-foreground tabular-nums">
                    ↑ {formatBytes(sp.up ?? 0)} · ↓ {formatBytes(sp.down ?? 0)}
                  </span>
                )}
                {sp.reason && <span className="text-xs text-muted-foreground">· {sp.reason}</span>}
                {sp.via.length > 0 && (
                  <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                    {sp.via.map((v) => (
                      <button
                        key={v.taskId}
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation()
                          open({ kind: "session", id: v.sessionId, tab: "timeline" })
                        }}
                        className="rounded border px-1.5 py-0.2 font-mono text-foreground hover:bg-muted"
                      >
                        #{v.number}
                      </button>
                    ))}
                  </span>
                )}
                {sp.downstream.length > 0 && (
                  <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                    downstream
                    {sp.downstream.map((p) => (
                      <button
                        key={p.sessionId}
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation()
                          open({ kind: "session", id: p.sessionId, tab: "timeline" })
                        }}
                        className="rounded border px-1.5 py-0.2 font-mono text-foreground hover:bg-muted"
                      >
                        #{p.number}
                      </button>
                    ))}
                  </span>
                )}
                {sp.taskId && (
                  <Button
                    variant="ghost"
                    size="xs"
                    className="ms-auto h-6 px-2 text-xs text-muted-foreground hover:text-foreground"
                    onClick={(e) => {
                      e.stopPropagation()
                      setConsoleTask(s.id, sp.taskId!)
                      interact(s)
                    }}
                  >
                    <SquareTerminalIcon className="size-3.5" />
                    Console
                  </Button>
                )}
              </div>
            )
          }}
        />
      )}
    </div>
  )
}

function LaneRow({
  label,
  icon,
  height,
  children,
}: {
  label: string
  icon: React.ReactNode
  height: number
  children: React.ReactNode
}) {
  return (
    <div className="flex items-stretch" style={{ minHeight: height }}>
      <div
        className="flex shrink-0 items-center gap-2 border-r bg-muted/15 px-4 text-xs font-medium text-muted-foreground"
        style={{ width: LANE_LABEL_WIDTH }}
      >
        {icon}
        <span className="truncate">{label}</span>
      </div>
      <div className="flex flex-1 flex-col justify-center gap-1 px-2 py-1.5">{children}</div>
    </div>
  )
}

function PointMarkerIcon({ kind }: { kind: string }) {
  switch (kind) {
    case "hello":
      return <PlayIcon className="size-2.5 text-emerald-600 dark:text-emerald-400" />
    case "restart":
      return <RefreshCwIcon className="size-2.5 text-sky-600 dark:text-sky-400" />
    case "sleep":
      return <ClockIcon className="size-2.5 text-amber-600 dark:text-amber-400" />
    case "archived":
      return <ArchiveIcon className="size-2.5" />
    case "restored":
      return <ArchiveRestoreIcon className="size-2.5" />
    case "closed":
      return <FlagIcon className="size-2.5 text-destructive" />
    default:
      return <ActivityIcon className="size-2.5" />
  }
}
