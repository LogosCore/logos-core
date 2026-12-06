import { useEffect, useRef, useState, type PointerEvent, type ReactNode } from "react"
import {
  AudioScope,
  KEEP_SECONDS,
  SCOPE_SECONDS,
  WAVE_BIN_MS,
  SILENT_DB,
  SPEC_ROWS,
  SPEC_COLS_PER_S,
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

// An audio track's picture (audio-scope.ts): its level now, then the last
// SCOPE_SECONDS as a waveform over a spectrogram, newest at the right.
// The pictures run on a clock of their own, a little behind the newest
// sound, moved every animation frame (nextViewEnd): sound comes in chunks
// (a minion's frames, a player's reads), and drawn as it came it would
// scroll in steps. The spectrogram's image is painted anew as sound comes,
// and moved by sub-pixels each frame; the meter shows the newest sound. Monochrome, as the app is:
// from the surface to the text's colour by loudness, in either theme; the
// spectrogram's range follows what it holds, eased so it does not flicker.

/** How long the meter's peak mark holds, and "clipping" shows, ms. */
const HOLD_MS = 1500
/** A peak over this is at full scale, dBFS: clipping at a player's position. */
const CLIP_PEAK_DB = -0.01
/** The frequencies the spectrogram's axis names, those clear of its edges. */
const AXIS_HZ = [100, 300, 1000, 3000, 10000]
/** How far the spectrogram's range moves towards the one it holds at each redraw. */
const RANGE_EASE = 0.15

interface Theme {
  dark: boolean
  /** 256 RGB entries: a spectrogram cell's colour by its shade, the surface's to the text's. */
  ramp: Uint8ClampedArray
  peak: string
  rms: string
  axis: string
}

function rgbOf(color: string): [number, number, number] {
  const c = document.createElement("canvas")
  c.width = c.height = 1
  const ctx = c.getContext("2d", { willReadFrequently: true })
  if (!ctx) return [0, 0, 0]
  ctx.fillStyle = color
  ctx.fillRect(0, 0, 1, 1)
  const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data
  return [r, g, b]
}

/** The theme as it is now, read from el: its surface (the canvases' background) and its text's colour. */
function readTheme(el: HTMLElement): Theme {
  const dark = document.documentElement.classList.contains("dark")
  const style = getComputedStyle(el)
  const bg = rgbOf(style.backgroundColor)
  const fg = rgbOf(style.color)
  const mix = (t: number) => bg.map((b, k) => Math.round(b + (fg[k] - b) * t))
  const ramp = new Uint8ClampedArray(256 * 3)
  for (let v = 0; v < 256; v++) ramp.set(mix(v / 255), v * 3)
  const css = (t: number) => `rgb(${mix(t).join(" ")})`
  return { dark, ramp, peak: css(0.3), rms: css(0.75), axis: style.borderColor || css(0.15) }
}

/** A canvas sized to its box in device pixels: whether it changed. */
function fit(c: HTMLCanvasElement): boolean {
  const dpr = window.devicePixelRatio || 1
  const w = Math.max(1, Math.round(c.clientWidth * dpr))
  const h = Math.max(1, Math.round(c.clientHeight * dpr))
  if (c.width === w && c.height === h) return false
  c.width = w
  c.height = h
  return true
}

/** A waveform in dB from floor (its centre line) to full scale, mirrored, the SCOPE_SECONDS up to viewEnd (the
 * stream's ms): each pixel column's peak (light) and RMS (dark), from the bins it covers. */
function drawWave(c: HTMLCanvasElement, s: AudioScope, theme: Theme, floor: number, viewEnd: number) {
  const ctx = c.getContext("2d")
  if (!ctx) return
  const { width: w, height: h } = c
  ctx.clearRect(0, 0, w, h)
  const mid = h / 2
  ctx.fillStyle = theme.axis
  ctx.fillRect(0, Math.floor(mid), w, 1)
  const end = s.waveEndMs
  if (end === null) return
  const n = s.wMax.length
  const span = SCOPE_SECONDS * 1000
  const start = viewEnd - span
  for (let x = 0; x < w; x++) {
    // Bin j (0 the newest) spans end - (j + 1) * WAVE_BIN_MS to end - j * WAVE_BIN_MS.
    const t0 = start + (x * span) / w
    const t1 = start + ((x + 1) * span) / w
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
    const p = waveFrac(toDb(peak), floor) * (mid - 1)
    if (p >= 0.5) {
      ctx.fillStyle = theme.peak
      ctx.fillRect(x, mid - p, 1, p * 2)
    }
    const r = waveFrac(toDb(Math.sqrt(sq / k)), floor) * (mid - 1)
    if (r >= 0.5) {
      ctx.fillStyle = theme.rms
      ctx.fillRect(x, mid - r, 1, r * 2)
    }
  }
}

/** The spectrogram's image: its columns, oldest first, a cell a pixel, shaded between floor and top. */
function paintSpec(img: { canvas: HTMLCanvasElement; data: ImageData }, s: AudioScope, theme: Theme, range: { floor: number; top: number }) {
  const ictx = img.canvas.getContext("2d")
  if (!ictx) return
  // A colour for each cell value, for this range.
  const lut = new Uint8ClampedArray(256 * 3)
  for (let v = 0; v < 256; v++) {
    const at = Math.round(cellShade(v, range.floor, range.top) * 255) * 3
    lut[v * 3] = theme.ramp[at]
    lut[v * 3 + 1] = theme.ramp[at + 1]
    lut[v * 3 + 2] = theme.ramp[at + 2]
  }
  const cols = img.data.width
  const px = img.data.data
  for (let x = 0; x < cols; x++) {
    const col = (s.sHead + x) % cols
    for (let r = 0; r < SPEC_ROWS; r++) {
      const v = s.spec[col * SPEC_ROWS + r]
      const at = ((SPEC_ROWS - 1 - r) * cols + x) * 4
      px[at] = lut[v * 3]
      px[at + 1] = lut[v * 3 + 1]
      px[at + 2] = lut[v * 3 + 2]
      px[at + 3] = 255
    }
  }
  ictx.putImageData(img.data, 0, 0)
}

/** The spectrogram's image on the canvas, the SCOPE_SECONDS up to viewEnd: stretched, and moved by where its newest
 * column ends (sub-pixel, so it scrolls smoothly); the surface where it holds nothing. */
function drawSpec(c: HTMLCanvasElement, img: { canvas: HTMLCanvasElement }, s: AudioScope, theme: Theme, viewEnd: number) {
  const ctx = c.getContext("2d")
  if (!ctx) return
  ctx.fillStyle = `rgb(${theme.ramp[0]} ${theme.ramp[1]} ${theme.ramp[2]})`
  ctx.fillRect(0, 0, c.width, c.height)
  if (s.specEndMs === null) return
  const scale = c.width / (SCOPE_SECONDS * 1000)
  const x = (s.specEndMs - KEEP_SECONDS * 1000 - (viewEnd - SCOPE_SECONDS * 1000)) * scale
  ctx.imageSmoothingEnabled = true
  ctx.drawImage(img.canvas, x, 0, KEEP_SECONDS * 1000 * scale, c.height)
}

interface Hover {
  /** 0..1 across the pictures, and the text it reads. */
  x: number
  text: string
}

/** header: the track's card header (its switch), left of the meter; label names the canvases for a screen reader.
 * cursorAt: a player's position, the stream's ms (null while it has none): it is the pictures' middle, marked, with
 * what plays next on its right (the scope holds sound ahead of it), and the meter's. edgeAt: the stream's ms heard now
 * (null while none is: the sound off), the right edge and the meter's; without either, the right edge runs a little
 * behind the newest sound. */
export function AudioScopeView({
  scope,
  label,
  header,
  cursorAt,
  edgeAt,
}: {
  scope: AudioScope
  label: string
  header: ReactNode
  cursorAt?: () => number | null
  edgeAt?: () => number | null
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
    const cols = KEEP_SECONDS * SPEC_COLS_PER_S
    const icanvas = document.createElement("canvas")
    icanvas.width = cols
    icanvas.height = SPEC_ROWS
    const img = { canvas: icanvas, data: new ImageData(cols, SPEC_ROWS) }
    let theme = readTheme(el)
    let themeAt = performance.now()
    let range: { floor: number; top: number } | null = null
    let floor: number | null = null
    let painted = -1
    let drawnAt: number | null = null
    let viewEnd: number | null = null
    let last = performance.now()
    let held = -Infinity
    let heldAt = 0
    let clips = scope.clips
    let clipAt = -Infinity
    let frame = 0
    viewEndRef.current = null
    const tick = (now: number) => {
      frame = requestAnimationFrame(tick)
      const dt = now - last
      last = now
      let redraw = false
      let repaint = scope.version !== painted
      if (now - themeAt > 1000) {
        themeAt = now
        const dark = document.documentElement.classList.contains("dark")
        if (dark !== theme.dark) {
          theme = readTheme(el)
          repaint = redraw = true
        }
      }
      if (fit(wc)) redraw = true
      if (fit(sc)) redraw = true
      // What the sound gave: the ranges eased towards it, the spectrogram's image anew.
      if (repaint) {
        painted = scope.version
        const want = specRange(scope.spec)
        if (want) {
          range = range
            ? { floor: range.floor + (want.floor - range.floor) * RANGE_EASE, top: range.top + (want.top - range.top) * RANGE_EASE }
            : want
        }
        const wantFloor = waveFloor(scope)
        if (wantFloor !== null) floor = floor === null ? wantFloor : floor + (wantFloor - floor) * RANGE_EASE
        if (noise.current) noise.current.textContent = floor === null ? "" : `noise ${dbText(floor)}`
        paintSpec(img, scope, theme, range ?? { floor: 255, top: 256 })
        redraw = true
      }
      // Every frame the clock moves, the pictures move with it: a player's position in the middle, else a little
      // behind the newest sound.
      const end = scope.endMs
      const cursor = cursorAt ? cursorAt() : null
      const edge = edgeAt ? edgeAt() : null
      if (cursorAt) {
        if (cursor !== null) viewEnd = cursor + (SCOPE_SECONDS * 1000) / 2
      } else if (edge !== null) viewEnd = edge
      else if (end !== null) viewEnd = nextViewEnd(viewEnd, end, dt)
      if (viewEnd !== drawnAt) redraw = true
      if (redraw) {
        drawnAt = viewEnd
        viewEndRef.current = viewEnd
        drawWave(wc, scope, theme, floor ?? WAVE_FLOOR_DB, viewEnd ?? 0)
        drawSpec(sc, img, scope, theme, viewEnd ?? 0)
      }
      // The meter: RMS of the last 100 ms (up to a player's position), the peak held a while.
      const at = cursor ?? edge ?? undefined
      const lv = scope.level(100, at)
      if (lv.peakDb >= held || now - heldAt > HOLD_MS) {
        held = lv.peakDb
        heldAt = now
      }
      if (meterRms.current) meterRms.current.style.width = `${waveFrac(lv.rmsDb) * 100}%`
      if (meterPeak.current) {
        meterPeak.current.style.left = `calc(${waveFrac(held) * 100}% - 1px)`
        meterPeak.current.style.opacity = waveFrac(held) > 0 ? "1" : "0"
      }
      if (meterText.current) meterText.current.textContent = dbText(lv.rmsDb)
      // Clipping as it is counted; at a player's position (the count runs ahead), a peak at full scale.
      if (cursorAt ? lv.peakDb > CLIP_PEAK_DB : scope.clips !== clips) {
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
  }, [scope, cursorAt, edgeAt])

  const onMove = (e: PointerEvent<HTMLDivElement>) => {
    const r = e.currentTarget.getBoundingClientRect()
    const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
    const ago = (1 - x) * SCOPE_SECONDS
    // Before or after a player's position; else before the right edge.
    const off = cursorAt ? SCOPE_SECONDS / 2 - ago : -ago
    const parts = [Math.abs(off) < 0.05 ? "now" : cursorAt && off > 0 ? `+${off.toFixed(1)} s` : `${off.toFixed(1).replace("-", "−")} s`]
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
    <figure ref={box} className="flex w-full flex-col gap-1.5 rounded-md border bg-background p-1 pb-2 text-xs">
      <figcaption className="flex min-w-0 items-center gap-2 pr-1">
        {header}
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
      <div className="relative mx-1 flex flex-col gap-1" onPointerMove={onMove} onPointerLeave={() => setHover(null)}>
        <canvas
          ref={wave}
          className="h-16 w-full"
          aria-label={`${label}: waveform of the last ${SCOPE_SECONDS} seconds`}
          title="Waveform in dB: the centre line the track's noise, the edges 0 dB"
        />
        <div className="relative">
          <canvas ref={spec} className="block h-28 w-full rounded-sm" aria-label={`${label}: spectrogram of the last ${SCOPE_SECONDS} seconds`} />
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
        {cursorAt && (
          <div className="pointer-events-none absolute inset-y-0 left-1/2 w-0.5 -translate-x-1/2 bg-foreground" title="Where it plays" />
        )}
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
      <div className="mx-1 flex justify-between text-[10px] text-muted-foreground tabular-nums">
        {cursorAt ? (
          <>
            <span>−{SCOPE_SECONDS / 2} s</span>
            <span className="font-medium text-foreground">now</span>
            <span>+{SCOPE_SECONDS / 2} s</span>
          </>
        ) : (
          <>
            <span>{SCOPE_SECONDS} s ago</span>
            <span>{SCOPE_SECONDS / 2} s</span>
            <span>now</span>
          </>
        )}
      </div>
    </figure>
  )
}
