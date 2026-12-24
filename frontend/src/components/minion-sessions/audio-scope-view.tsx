import { useEffect, useRef, useState, type PointerEvent, type ReactNode } from "react"
import { cn } from "@/lib/utils"
import {
  AudioScope,
  SCOPE_SECONDS,
  SILENT_DB,
  SPEC_COLS_PER_S,
  SPEC_ROWS,
  WAVE_BIN_MS,
  WAVE_FLOOR_DB,
  cellShade,
  dbText,
  hzFrac,
  hzText,
  nextViewEnd,
  specRange,
  toDb,
  waveFloor,
  waveFrac,
} from "./audio-scope"
import { fit, readTheme, type Theme } from "./audio-theme"

// An audio track's picture in the Live tab (audio-scope.ts): its level now,
// then the last SCOPE_SECONDS as a waveform over a spectrogram, newest at
// the right. Each is drawn on a strip of its own (Strips), at the canvas's
// own pixels, a column a pixel, once, as its sound comes; a frame copies
// the part it shows, moved by whole pixels: nothing stretched, nothing
// drawn twice. They run on one clock: a steady one a little behind the
// newest sound (nextViewEnd: real time's pace, within a few percent), or,
// with the sound on, what is heard. Monochrome, as the app is: from the
// surface to the text's colour by loudness, in either theme; the
// spectrogram's range and the waveform's centre line (its noise) follow
// what it holds slowly, the strips drawn again when they moved.

/** How long the meter's peak mark holds, and "clipping" shows, ms. */
const HOLD_MS = 1500
/** How fast the meter's level falls back, dB a second (it rises at once). */
const METER_FALL_DB_S = 24
/** The frequencies the spectrogram's axis names, those clear of its edges. */
const AXIS_HZ = [100, 300, 1000, 3000, 10000]
/** How long the colour range and the noise line take to follow what the sound holds, ms (as a time constant). */
const FOLLOW_MS = 5000
/** How often they look again at what it holds, ms. */
const LOOK_MS = 500
/** How far they move before the strips are drawn again: cell values, dB. */
const REDRAW_RANGE = 4
const REDRAW_FLOOR_DB = 1.5

/**
 * The waveform's and the spectrogram's strips: canvases a little wider than
 * the view, sharing a time axis (origin: the stream's ms at x 0; pxPerMs).
 * Columns are drawn on as sound comes; past the right end, what they hold
 * moves left by whole pixels, and the origin with it.
 */
class Strips {
  readonly wave = document.createElement("canvas")
  readonly spec = document.createElement("canvas")
  origin = 0
  pxPerMs = 1
  /** The columns drawn on each, up to (not) this x. */
  waveDrawn = 0
  specDrawn = 0

  reset(width: number, waveH: number, specH: number, pxPerMs: number, origin: number) {
    this.wave.width = this.spec.width = width
    this.wave.height = waveH
    this.spec.height = specH
    this.pxPerMs = pxPerMs
    this.origin = origin
    this.waveDrawn = this.specDrawn = 0
  }

  x(ms: number): number {
    return (ms - this.origin) * this.pxPerMs
  }

  ms(x: number): number {
    return this.origin + x / this.pxPerMs
  }

  /** Room up to x: past the right end, both move left (whole pixels, keep more besides). */
  room(x: number, keep: number) {
    if (x <= this.wave.width) return
    const shift = Math.ceil(x - this.wave.width + keep)
    for (const c of [this.wave, this.spec]) {
      const ctx = c.getContext("2d")
      if (!ctx) continue
      ctx.globalCompositeOperation = "copy"
      ctx.drawImage(c, -shift, 0)
      ctx.globalCompositeOperation = "source-over"
    }
    this.origin += shift / this.pxPerMs
    this.waveDrawn = Math.max(0, this.waveDrawn - shift)
    this.specDrawn = Math.max(0, this.specDrawn - shift)
  }
}

/** The waveform's columns x0..x1 (not x1): each its bins' peak (light) and RMS (dark), in dB from floor, mirrored. */
function drawWave(st: Strips, s: AudioScope, theme: Theme, floor: number, x0: number, x1: number) {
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
  // A colour at a time: the peaks, then the RMS over them.
  ctx.fillStyle = theme.peak
  for (let i = 0; i < peaks.length; i++) if (peaks[i] >= 0.5) ctx.fillRect(x0 + i, mid - peaks[i], 1, peaks[i] * 2)
  ctx.fillStyle = theme.rms
  for (let i = 0; i < rms.length; i++) if (rms[i] >= 0.5) ctx.fillRect(x0 + i, mid - rms[i], 1, rms[i] * 2)
}

/** The spectrogram's columns x0..x1 (not x1): each the scope's column at its middle, a band a pixel row (nearest). */
function drawSpec(st: Strips, s: AudioScope, lut: Uint8ClampedArray, x0: number, x1: number) {
  const ctx = st.spec.getContext("2d")
  const end = s.specEndMs
  if (!ctx || end === null || x1 <= x0) return
  const h = st.spec.height
  const w = x1 - x0
  const img = ctx.createImageData(w, h)
  const px = img.data
  const cols = s.spec.length / SPEC_ROWS
  const hop = 1000 / SPEC_COLS_PER_S
  const rowOf = new Int32Array(h)
  for (let y = 0; y < h; y++) rowOf[y] = Math.min(SPEC_ROWS - 1, Math.floor((1 - (y + 0.5) / h) * SPEC_ROWS))
  for (let i = 0; i < w; i++) {
    const back = Math.floor((end - st.ms(x0 + i + 0.5)) / hop)
    const col = back >= 0 && back < cols ? (s.sHead - 1 - back + cols) % cols : -1
    for (let y = 0; y < h; y++) {
      const v = col < 0 ? 0 : s.spec[col * SPEC_ROWS + rowOf[y]]
      const at = (y * w + i) * 4
      px[at] = lut[v * 3]
      px[at + 1] = lut[v * 3 + 1]
      px[at + 2] = lut[v * 3 + 2]
      px[at + 3] = 255
    }
  }
  ctx.putImageData(img, x0, 0)
}

/** A colour for each spectrogram cell value, between floor and top. */
function lutFor(theme: Theme, floor: number, top: number): Uint8ClampedArray {
  const lut = new Uint8ClampedArray(256 * 3)
  for (let v = 0; v < 256; v++) {
    const at = Math.round(cellShade(v, floor, top) * 255) * 3
    lut[v * 3] = theme.ramp[at]
    lut[v * 3 + 1] = theme.ramp[at + 1]
    lut[v * 3 + 2] = theme.ramp[at + 2]
  }
  return lut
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
  /** 0..1 across the pictures, and the text it reads. */
  x: number
  text: string
}

/** header: the track's card header (its switch), left of the meter; label names the canvases for a screen reader.
 * edgeAt: the stream's ms heard now (null while none is: the sound off), the right edge and the meter's; without it,
 * the right edge runs a little behind the newest sound. */
export function AudioScopeView({
  scope,
  label,
  header,
  edgeAt,
  fill = false,
}: {
  scope: AudioScope
  label: string
  header?: ReactNode
  edgeAt?: () => number | null
  /** Fills the available pane directly without a card border (single-track stream). */
  fill?: boolean
}) {
  const box = useRef<HTMLElement>(null)
  const wave = useRef<HTMLCanvasElement>(null)
  const spec = useRef<HTMLCanvasElement>(null)
  const meterRms = useRef<HTMLDivElement>(null)
  const meterPeak = useRef<HTMLDivElement>(null)
  const meterText = useRef<HTMLSpanElement>(null)
  const status = useRef<HTMLSpanElement>(null)
  const noise = useRef<HTMLSpanElement>(null)
  /** The stream's ms at the pictures' right edge, as last drawn: for the hover's readout. */
  const viewEndRef = useRef<number | null>(null)
  const [hover, setHover] = useState<Hover | null>(null)

  useEffect(() => {
    const el = box.current
    const wc = wave.current
    const sc = spec.current
    if (!el || !wc || !sc) return
    const st = new Strips()
    let theme = readTheme(el)
    let themeAt = performance.now()
    // The colour range and the noise line: followed slowly; those the strips were drawn with.
    let range: { floor: number; top: number } | null = null
    let floor: number | null = null
    let drawnRange: { floor: number; top: number } | null = null
    let drawnFloor: number | null = null
    let lut = lutFor(theme, 255, 256)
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
      if (fit(sc)) redraw = true

      // What it holds, looked at now and then: the range and the noise line follow it slowly.
      if (now - lookedAt > LOOK_MS) {
        const k = range ? Math.min(1, (now - lookedAt) / FOLLOW_MS) : 1
        lookedAt = now
        const want = specRange(scope.spec)
        if (want) range = range ? { floor: range.floor + (want.floor - range.floor) * k, top: range.top + (want.top - range.top) * k } : want
        const wantFloor = waveFloor(scope)
        if (wantFloor !== null) floor = floor === null ? wantFloor : floor + (wantFloor - floor) * k
        if (noise.current) noise.current.textContent = floor === null ? "" : `noise ${dbText(floor)}`
        if (range && (!drawnRange || Math.abs(range.floor - drawnRange.floor) + Math.abs(range.top - drawnRange.top) > REDRAW_RANGE)) redraw = true
        if (floor !== null && (drawnFloor === null || Math.abs(floor - drawnFloor) > REDRAW_FLOOR_DB)) redraw = true
      }

      // The clock: what is heard, else steady behind the newest.
      const end = scope.endMs
      const edge = edgeAt ? edgeAt() : null
      if (edge !== null) viewEnd = edge
      else if (end !== null) viewEnd = nextViewEnd(viewEnd, end, dt)
      if (viewEnd === null || scope.waveEndMs === null) return
      const span = SCOPE_SECONDS * 1000
      const pxPerMs = wc.width / span

      // The strips: drawn anew (size, theme, range, a clock far off them), else the new columns on.
      if (redraw || st.pxPerMs !== pxPerMs || st.x(viewEnd) < wc.width || st.wave.height !== wc.height || st.spec.height !== sc.height) {
        redraw = false
        drawnRange = range
        drawnFloor = floor
        lut = lutFor(theme, range?.floor ?? 255, range?.top ?? 256)
        st.reset(Math.ceil(wc.width * 1.5), wc.height, sc.height, pxPerMs, viewEnd - span - 1000)
      }
      const waveTo = Math.floor(st.x(scope.waveEndMs))
      const specTo = scope.specEndMs === null ? 0 : Math.floor(st.x(scope.specEndMs))
      st.room(Math.max(waveTo, specTo, st.x(viewEnd)), Math.ceil(wc.width / 8))
      const wTo = Math.floor(st.x(scope.waveEndMs))
      const sTo = scope.specEndMs === null ? 0 : Math.floor(st.x(scope.specEndMs))
      if (wTo > st.waveDrawn) {
        drawWave(st, scope, theme, drawnFloor ?? WAVE_FLOOR_DB, st.waveDrawn, wTo)
        st.waveDrawn = wTo
      }
      if (sTo > st.specDrawn) {
        drawSpec(st, scope, lut, st.specDrawn, sTo)
        st.specDrawn = sTo
      }
      show(wc, st.wave, st.x(viewEnd))
      show(sc, st.spec, st.x(viewEnd))
      viewEndRef.current = viewEnd

      // The meter: RMS of the last 100 ms (up to what is heard), rising at once, falling back slowly; the peak held.
      const at = edge ?? undefined
      const lv = scope.level(100, at)
      shown = lv.rmsDb >= shown ? lv.rmsDb : Math.max(lv.rmsDb, shown - (METER_FALL_DB_S * dt) / 1000)
      if (lv.peakDb >= held || now - heldAt > HOLD_MS) {
        held = lv.peakDb
        heldAt = now
      }
      if (meterRms.current) meterRms.current.style.width = `${waveFrac(shown) * 100}%`
      if (meterPeak.current) {
        meterPeak.current.style.left = `calc(${waveFrac(held) * 100}% - 1px)`
        meterPeak.current.style.opacity = waveFrac(held) > 0 ? "1" : "0"
      }
      if (meterText.current) meterText.current.textContent = dbText(shown)
      if (scope.clips !== clips) {
        clips = scope.clips
        clipAt = now
      }
      if (status.current) {
        const clip = now - clipAt < HOLD_MS
        const silent = !clip && !(scope.level(1000, at).rmsDb > SILENT_DB) && scope.version > 0
        status.current.textContent = clip ? "clipping" : silent ? "silent" : ""
        status.current.dataset.state = clip ? "clip" : silent ? "silent" : ""
      }
    }
    frame = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(frame)
  }, [scope, edgeAt])

  const onMove = (e: PointerEvent<HTMLDivElement>) => {
    const r = e.currentTarget.getBoundingClientRect()
    const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
    const ago = (1 - x) * SCOPE_SECONDS
    const parts = [ago < 0.05 ? "now" : `${ago.toFixed(1)} s ago`]
    // The stream's ms under the pointer, and how far that is before each picture's newest.
    const at = (viewEndRef.current ?? 0) - ago * 1000
    const sr = spec.current?.getBoundingClientRect()
    if (sr && e.clientY >= sr.top && e.clientY <= sr.bottom) {
      const cell = scope.specEndMs === null ? null : scope.specAt((scope.specEndMs - at) / 1000, (sr.bottom - e.clientY) / sr.height)
      if (cell) parts.push(hzText(cell.hz), Number.isFinite(cell.db) ? dbText(cell.db) : "nothing")
    } else {
      const peak = scope.waveEndMs === null ? null : scope.waveAt((scope.waveEndMs - at) / 1000)
      parts.push(peak === null ? "no sound came" : `peak ${dbText(peak)}`)
    }
    setHover({ x, text: parts.join(" · ") })
  }

  const axisHz = AXIS_HZ.filter((hz) => {
    const f = hzFrac(hz, scope.topHz)
    return f > 0.08 && f < 0.92
  })
  return (
    <figure
      ref={box}
      className={cn(
        "flex w-full flex-col gap-1.5 bg-background text-xs",
        fill ? "min-h-0 flex-1 overflow-y-auto px-3 py-2" : "rounded-md border p-1 pb-2",
      )}
    >
      <figcaption className={cn("flex min-w-0 shrink-0 items-center gap-2", !fill && "pr-1")}>
        {header ?? <span className="text-muted-foreground">Level</span>}
        <span className="flex-1" />
        <span
          ref={status}
          className="text-muted-foreground data-[state=clip]:font-medium data-[state=clip]:text-amber-700 dark:data-[state=clip]:text-amber-400"
          title="Clipping: samples at full scale, the sound cut off (too loud, or too close). Silent: under −60 dB for a second."
        />
        <span
          ref={noise}
          className="hidden text-muted-foreground tabular-nums sm:inline"
          title="The track's noise: the waveform's centre line, so hiss draws thin and what is louder stands out"
        />
        <div
          className="relative h-2 w-32 flex-none overflow-hidden rounded-full bg-muted sm:w-48"
          title={`Level: RMS of the last 0.1 s, the mark its peak (${dbText(WAVE_FLOOR_DB)} to 0 dB)`}
        >
          <div ref={meterRms} className="h-full rounded-full bg-muted-foreground" style={{ width: 0 }} />
          <div ref={meterPeak} className="absolute top-0 h-full w-0.5 bg-foreground" style={{ opacity: 0 }} />
        </div>
        <span ref={meterText} className="w-14 flex-none text-right text-muted-foreground tabular-nums">
          −∞ dB
        </span>
      </figcaption>
      <div
        className={cn("relative flex flex-col gap-1", fill ? "min-h-40 flex-1" : "mx-1")}
        onPointerMove={onMove}
        onPointerLeave={() => setHover(null)}
      >
        <div className={cn("relative w-full", fill ? "min-h-12 flex-1" : "h-16")}>
          <canvas
            ref={wave}
            className="absolute inset-0 block h-full w-full"
            aria-label={`${label}: waveform of the last ${SCOPE_SECONDS} seconds`}
            title="Waveform in dB: the centre line the track's noise, the edges 0 dB"
          />
        </div>
        <div
          className={cn("relative w-full", fill ? "min-h-24 flex-1" : "h-28")}
          style={fill ? { flexGrow: 2 } : undefined}
        >
          <canvas
            ref={spec}
            className="absolute inset-0 block h-full w-full rounded-sm"
            aria-label={`${label}: spectrogram of the last ${SCOPE_SECONDS} seconds`}
          />
          {axisHz.map((hz) => (
            <span
              key={hz}
              className="pointer-events-none absolute left-1 text-[10px] leading-none text-muted-foreground tabular-nums [text-shadow:0_0_2px_var(--background),0_0_2px_var(--background)]"
              style={{ bottom: `${hzFrac(hz, scope.topHz) * 100}%`, transform: "translateY(50%)" }}
            >
              {hzText(hz)}
            </span>
          ))}
        </div>
        {hover && (
          <>
            <div className="pointer-events-none absolute inset-y-0 w-px bg-foreground/60" style={{ left: `${hover.x * 100}%` }} />
            <div
              className="pointer-events-none absolute top-0 rounded-sm border bg-popover px-1.5 py-0.5 whitespace-nowrap text-popover-foreground tabular-nums shadow-sm"
              style={hover.x > 0.6 ? { right: `calc(${(1 - hover.x) * 100}% + 6px)` } : { left: `calc(${hover.x * 100}% + 6px)` }}
            >
              {hover.text}
            </div>
          </>
        )}
      </div>
      <div className={cn("flex shrink-0 justify-between text-[10px] text-muted-foreground tabular-nums", !fill && "mx-1")}>
        <span>{SCOPE_SECONDS} s ago</span>
        <span>{SCOPE_SECONDS / 2} s</span>
        <span>now</span>
      </div>
    </figure>
  )
}
