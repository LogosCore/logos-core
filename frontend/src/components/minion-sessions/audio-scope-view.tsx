import { useEffect, useRef, useState, type PointerEvent, type ReactNode } from "react"
import { cn } from "@/lib/utils"
import { AudioScope, SCOPE_SECONDS, SILENT_DB, WAVE_BIN_MS, WAVE_FLOOR_DB, dbText, nextViewEnd, toDb, waveFloor, waveFrac } from "./audio-scope"
import { fit, readTheme, type Theme } from "./audio-theme"

// An audio track's picture in the Live tab (audio-scope.ts): its level now,
// then the last SCOPE_SECONDS as a waveform, newest at the right. Columns are
// drawn on a strip as sound comes, and a frame copies the part in view moved
// by whole pixels. The clock follows what is heard with the sound on, or runs
// steadily a little behind the newest sound with it off.

/** How long the meter's peak mark holds, and "clipping" shows, ms. */
const HOLD_MS = 1500
/** How fast the meter's level falls back, dB a second (it rises at once). */
const METER_FALL_DB_S = 24
/** How long the noise line takes to follow what the sound holds, ms (as a time constant). */
const FOLLOW_MS = 5000
/** How often it looks again at what the sound holds, ms. */
const LOOK_MS = 500
/** How far the noise line moves before the strip is drawn again, dB. */
const REDRAW_FLOOR_DB = 1.5

/** A canvas a little wider than the view. Past its right end, the picture moves left by whole pixels. */
class Strip {
  readonly wave = document.createElement("canvas")
  origin = 0
  pxPerMs = 1
  drawn = 0

  reset(width: number, height: number, pxPerMs: number, origin: number) {
    this.wave.width = width
    this.wave.height = height
    this.pxPerMs = pxPerMs
    this.origin = origin
    this.drawn = 0
  }

  x(ms: number): number {
    return (ms - this.origin) * this.pxPerMs
  }

  ms(x: number): number {
    return this.origin + x / this.pxPerMs
  }

  room(x: number, keep: number) {
    if (x <= this.wave.width) return
    const shift = Math.ceil(x - this.wave.width + keep)
    const ctx = this.wave.getContext("2d")
    if (ctx) {
      ctx.globalCompositeOperation = "copy"
      ctx.drawImage(this.wave, -shift, 0)
      ctx.globalCompositeOperation = "source-over"
    }
    this.origin += shift / this.pxPerMs
    this.drawn = Math.max(0, this.drawn - shift)
  }
}

/** The waveform's columns x0..x1 (not x1): each its bins' peak (light) and RMS (dark), in dB from floor, mirrored. */
function drawWave(st: Strip, s: AudioScope, theme: Theme, floor: number, x0: number, x1: number) {
  const ctx = st.wave.getContext("2d")
  const end = s.waveEndMs
  if (!ctx || end === null || x1 <= x0) return
  const h = st.wave.height
  const mid = h / 2
  ctx.clearRect(x0, 0, x1 - x0, h)
  ctx.fillStyle = theme.axis
  ctx.fillRect(x0, Math.floor(mid), x1 - x0, 1)
  const n = s.wMax.length
  const peaks = new Float32Array(x1 - x0)
  const rms = new Float32Array(x1 - x0)
  for (let x = x0; x < x1; x++) {
    const t0 = st.ms(x)
    const t1 = st.ms(x + 1)
    const j0 = Math.max(0, Math.floor((end - t1) / WAVE_BIN_MS))
    const j1 = Math.min(n - 1, Math.ceil((end - t0) / WAVE_BIN_MS) - 1)
    let peak = 0
    let sq = 0
    let k = 0
    for (let j = j0; j <= j1; j++) {
      const b = (s.wHead - 1 - j + n) % n
      if (Number.isNaN(s.wMax[b])) continue
      peak = Math.max(peak, s.wMax[b], -s.wMin[b])
      sq += s.wMs[b]
      k++
    }
    if (!k) continue
    peaks[x - x0] = waveFrac(toDb(peak), floor) * (mid - 1)
    rms[x - x0] = waveFrac(toDb(Math.sqrt(sq / k)), floor) * (mid - 1)
  }
  ctx.fillStyle = theme.peak
  for (let i = 0; i < peaks.length; i++) if (peaks[i] >= 0.5) ctx.fillRect(x0 + i, mid - peaks[i], 1, peaks[i] * 2)
  ctx.fillStyle = theme.rms
  for (let i = 0; i < rms.length; i++) if (rms[i] >= 0.5) ctx.fillRect(x0 + i, mid - rms[i], 1, rms[i] * 2)
}

/** A strip's part ending at x shown on c: the view's width of it, whole pixels; what is before the strip, blank. */
function show(c: HTMLCanvasElement, strip: HTMLCanvasElement, x: number) {
  const ctx = c.getContext("2d")
  if (!ctx) return
  const sx = Math.round(x) - c.width
  ctx.clearRect(0, 0, c.width, c.height)
  const from = Math.max(0, sx)
  const w = Math.min(strip.width, sx + c.width) - from
  if (w > 0) ctx.drawImage(strip, from, 0, w, c.height, from - sx, 0, w, c.height)
}

interface Hover {
  x: number
  text: string
}

/** header: the track's card header (its switch), left of the meter; label names the canvas for a screen reader.
 * edgeAt: the stream's ms heard now (null while none is: the sound off), the right edge and the meter's; without it,
 * the right edge runs a little behind the newest sound. */
export function AudioScopeView({
  scope,
  label,
  header,
  edgeAt,
  fill = false,
  compact = false,
  speaking = false,
}: {
  scope: AudioScope
  label: string
  header?: ReactNode
  edgeAt?: () => number | null
  /** Fills the available pane directly without a card border (single-track stream). */
  fill?: boolean
  /** Sleek compact strip for transcript-first live audio monitoring. */
  compact?: boolean
  /** Subtle visual accent when live VAD detects speech. */
  speaking?: boolean
}) {
  const box = useRef<HTMLElement>(null)
  const wave = useRef<HTMLCanvasElement>(null)
  const meterRms = useRef<HTMLDivElement>(null)
  const meterPeak = useRef<HTMLDivElement>(null)
  const meterText = useRef<HTMLSpanElement>(null)
  const status = useRef<HTMLSpanElement>(null)
  const noise = useRef<HTMLSpanElement>(null)
  const viewEndRef = useRef<number | null>(null)
  const [hover, setHover] = useState<Hover | null>(null)

  useEffect(() => {
    const el = box.current
    const wc = wave.current
    if (!el || !wc) return
    const st = new Strip()
    let theme = readTheme(el)
    let themeAt = performance.now()
    let floor: number | null = null
    let drawnFloor: number | null = null
    let lookedAt = -Infinity
    let redraw = true
    let viewEnd: number | null = null
    let last = performance.now()
    let shown = -Infinity
    let held = -Infinity
    let heldAt = 0
    let clips = scope.clips
    let clipAt = -Infinity
    let frame = 0
    viewEndRef.current = null
    const tick = (now: number) => {
      frame = requestAnimationFrame(tick)
      const dt = Math.min(now - last, 250)
      last = now
      if (now - themeAt > 1000) {
        themeAt = now
        const dark = document.documentElement.classList.contains("dark")
        if (dark !== theme.dark) {
          theme = readTheme(el)
          redraw = true
        }
      }
      if (fit(wc)) redraw = true

      if (now - lookedAt > LOOK_MS) {
        const k = floor === null ? 1 : Math.min(1, (now - lookedAt) / FOLLOW_MS)
        lookedAt = now
        const wantFloor = waveFloor(scope)
        if (wantFloor !== null) floor = floor === null ? wantFloor : floor + (wantFloor - floor) * k
        if (noise.current) noise.current.textContent = floor === null ? "" : `noise ${dbText(floor)}`
        if (floor !== null && (drawnFloor === null || Math.abs(floor - drawnFloor) > REDRAW_FLOOR_DB)) redraw = true
      }

      const end = scope.endMs
      const edge = edgeAt ? edgeAt() : null
      if (edge !== null) viewEnd = edge
      else if (end !== null) viewEnd = nextViewEnd(viewEnd, end, dt)
      if (viewEnd === null || scope.waveEndMs === null) return
      const span = SCOPE_SECONDS * 1000
      const pxPerMs = wc.width / span

      if (redraw || st.pxPerMs !== pxPerMs || st.x(viewEnd) < wc.width || st.wave.height !== wc.height) {
        redraw = false
        drawnFloor = floor
        st.reset(Math.ceil(wc.width * 1.5), wc.height, pxPerMs, viewEnd - span - 1000)
      }
      const waveTo = Math.floor(st.x(scope.waveEndMs))
      st.room(Math.max(waveTo, st.x(viewEnd)), Math.ceil(wc.width / 8))
      const to = Math.floor(st.x(scope.waveEndMs))
      if (to > st.drawn) {
        drawWave(st, scope, theme, drawnFloor ?? WAVE_FLOOR_DB, st.drawn, to)
        st.drawn = to
      }
      show(wc, st.wave, st.x(viewEnd))
      viewEndRef.current = viewEnd

      const at = edge ?? undefined
      const lv = scope.level(100, at)
      shown = lv.rmsDb >= shown ? lv.rmsDb : Math.max(lv.rmsDb, shown - (METER_FALL_DB_S * dt) / 1000)
      if (lv.peakDb >= held || now - heldAt > HOLD_MS) {
        held = lv.peakDb
        heldAt = now
      }
      if (scope.clips !== clips) {
        clips = scope.clips
        clipAt = now
      }
      const clip = now - clipAt < HOLD_MS
      const silent = !clip && !(scope.level(1000, at).rmsDb > SILENT_DB) && scope.version > 0
      if (meterRms.current) {
        meterRms.current.style.width = `${waveFrac(shown) * 100}%`
        meterRms.current.dataset.state = clip ? "clip" : shown >= -6 ? "hot" : ""
      }
      if (meterPeak.current) {
        meterPeak.current.style.left = `calc(${waveFrac(held) * 100}% - 1px)`
        meterPeak.current.style.opacity = waveFrac(held) > 0 ? "1" : "0"
      }
      if (meterText.current) meterText.current.textContent = dbText(shown)
      if (status.current) {
        status.current.textContent = clip ? "clipping" : silent ? "silent" : ""
        status.current.dataset.state = clip ? "clip" : silent ? "silent" : ""
      }
    }
    frame = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(frame)
  }, [scope, edgeAt, compact])

  const onMove = (e: PointerEvent<HTMLDivElement>) => {
    const r = e.currentTarget.getBoundingClientRect()
    const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
    const ago = (1 - x) * SCOPE_SECONDS
    const at = (viewEndRef.current ?? 0) - ago * 1000
    const peak = scope.waveEndMs === null ? null : scope.waveAt((scope.waveEndMs - at) / 1000)
    setHover({ x, text: `${ago < 0.05 ? "now" : `${ago.toFixed(1)} s ago`} · ${peak === null ? "no sound came" : `peak ${dbText(peak)}`}` })
  }

  if (compact) {
    return (
      <figure
        ref={box}
        className="flex w-full shrink-0 flex-col gap-2 border-b bg-muted/15 px-4 py-2.5 text-xs"
      >
        <div
          className={cn(
            "relative overflow-hidden rounded-md border bg-background transition-colors",
            speaking ? "border-emerald-500/45 ring-1 ring-emerald-500/20" : "border-border/70",
          )}
          onPointerMove={onMove}
          onPointerLeave={() => setHover(null)}
        >
          <div className="relative h-14 w-full">
            <canvas
              ref={wave}
              className="absolute inset-0 block h-full w-full"
              aria-label={`${label}: waveform of the last ${SCOPE_SECONDS} seconds`}
              title="Waveform in dB: the centre line the track's noise, the edges 0 dB"
            />
            <div className={cn("pointer-events-none absolute inset-y-2 right-0 w-px", speaking ? "bg-emerald-500" : "bg-emerald-500/50")} />
          </div>
          {hover && (
            <>
              <div className="pointer-events-none absolute inset-y-0 w-px bg-foreground/40" style={{ left: `${hover.x * 100}%` }} />
              <div
                className="pointer-events-none absolute top-1 rounded-sm border bg-popover px-1.5 py-0.5 whitespace-nowrap text-[11px] text-popover-foreground tabular-nums shadow-sm"
                style={hover.x > 0.6 ? { right: `calc(${(1 - hover.x) * 100}% + 6px)` } : { left: `calc(${hover.x * 100}% + 6px)` }}
              >
                {hover.text}
              </div>
            </>
          )}
        </div>
        <figcaption className="flex min-w-0 items-center gap-3 text-[11px] text-muted-foreground">
          <div className="flex min-w-0 flex-1 items-center gap-2">
            <div
              className="relative h-1.5 w-28 shrink-0 overflow-hidden rounded-full bg-muted"
              title={`Level: RMS of the last 0.1 s, the mark its peak (${dbText(WAVE_FLOOR_DB)} to 0 dB)`}
            >
              <div
                ref={meterRms}
                className={cn(
                  "h-full rounded-full transition-colors data-[state=clip]:bg-red-500 data-[state=hot]:bg-amber-500",
                  speaking ? "bg-emerald-500" : "bg-foreground/55",
                )}
                style={{ width: 0 }}
              />
              <div ref={meterPeak} className="absolute top-0 h-full w-0.5 rounded-full bg-foreground/75" style={{ opacity: 0 }} />
            </div>
            <span ref={meterText} className="w-12 flex-none font-mono font-medium text-foreground tabular-nums">
              −∞ dB
            </span>
            <span
              ref={noise}
              className="hidden font-mono text-muted-foreground/75 tabular-nums sm:inline"
              title="The track's noise floor"
            />
            <span
              ref={status}
              className="data-[state=clip]:font-medium data-[state=clip]:text-red-600 dark:data-[state=clip]:text-red-400"
            />
          </div>
          {speaking && (
            <span className="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-emerald-500/10 px-2 py-0.5 font-medium text-emerald-700 dark:text-emerald-400">
              <span className="size-1.5 animate-pulse rounded-full bg-current" />
              Speech detected
            </span>
          )}
        </figcaption>
      </figure>
    )
  }

  return (
    <figure
      ref={box}
      className={cn(
        "flex w-full flex-col bg-background text-xs",
        fill ? "min-h-0 flex-1 justify-start gap-3 overflow-y-auto px-4 py-3" : "gap-2 rounded-md border p-2",
      )}
    >
      <figcaption className="flex min-w-0 shrink-0 items-center gap-2">
        {header ?? <span className="font-medium text-muted-foreground">Input level</span>}
        <span className="flex-1" />
        <span
          ref={status}
          className="text-muted-foreground data-[state=clip]:font-medium data-[state=clip]:text-red-600 dark:data-[state=clip]:text-red-400"
          title="Clipping: samples at full scale, the sound cut off (too loud, or too close). Silent: under −60 dB for a second."
        />
        <span
          ref={noise}
          className="hidden text-muted-foreground/80 tabular-nums sm:inline"
          title="The track's noise: the waveform's centre line, so hiss draws thin and what is louder stands out"
        />
        <span ref={meterText} className="w-14 flex-none text-right font-medium tabular-nums">
          −∞ dB
        </span>
      </figcaption>
      <div
        className="relative h-1 w-full shrink-0 rounded-full bg-muted"
        title={`Level: RMS of the last 0.1 s, the mark its peak (${dbText(WAVE_FLOOR_DB)} to 0 dB)`}
      >
        <div
          ref={meterRms}
          className="h-full rounded-full bg-foreground/55 transition-colors data-[state=clip]:bg-red-500 data-[state=hot]:bg-amber-500"
          style={{ width: 0 }}
        />
        <div ref={meterPeak} className="absolute top-0 h-full w-0.5 rounded-full bg-foreground/70" style={{ opacity: 0 }} />
      </div>
      <div className="relative shrink-0" onPointerMove={onMove} onPointerLeave={() => setHover(null)}>
        <div className={cn("relative w-full overflow-hidden rounded-md bg-muted/20", fill ? "h-36" : "h-28")}>
          <canvas
            ref={wave}
            className="absolute inset-0 block h-full w-full"
            aria-label={`${label}: waveform of the last ${SCOPE_SECONDS} seconds`}
            title="Waveform in dB: the centre line the track's noise, the edges 0 dB"
          />
          <div className="pointer-events-none absolute inset-y-3 right-0 w-px bg-emerald-500/60" />
        </div>
        {hover && (
          <>
            <div className="pointer-events-none absolute inset-y-0 w-px bg-foreground/40" style={{ left: `${hover.x * 100}%` }} />
            <div
              className="pointer-events-none absolute top-0 rounded-sm border bg-popover px-1.5 py-0.5 whitespace-nowrap text-popover-foreground tabular-nums shadow-sm"
              style={hover.x > 0.6 ? { right: `calc(${(1 - hover.x) * 100}% + 6px)` } : { left: `calc(${hover.x * 100}% + 6px)` }}
            >
              {hover.text}
            </div>
          </>
        )}
      </div>
      <div className="flex shrink-0 justify-between text-[10px] text-muted-foreground/75 tabular-nums">
        <span>{SCOPE_SECONDS} s ago</span>
        <span>{SCOPE_SECONDS / 2} s</span>
        <span>now</span>
      </div>
    </figure>
  )
}
