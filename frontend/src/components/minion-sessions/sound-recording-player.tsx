import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent, type RefObject } from "react"
import { PauseIcon, PlayIcon, SkipBackIcon, SkipForwardIcon, ZoomInIcon, ZoomOutIcon } from "lucide-react"
import WaveSurfer from "wavesurfer.js"
import HoverPlugin from "wavesurfer.js/dist/plugins/hover.esm.js"
import RegionsPlugin from "wavesurfer.js/dist/plugins/regions.esm.js"
import TimelinePlugin from "wavesurfer.js/dist/plugins/timeline.esm.js"
import ZoomPlugin from "wavesurfer.js/dist/plugins/zoom.esm.js"
import { Button } from "@/components/ui/button"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { cn } from "@/lib/utils"
import { nextPart, partAt, previousPart, readAudioMap, skipQuiet, type AudioMap } from "./audio-map"
import { cellShade, specRange } from "./audio-scope"
import { fit, readTheme, shade, type Theme } from "./audio-theme"
import { formatClock, type Recording } from "./recording-values"
import { usePlayback } from "./use-playback"

// A media stream's recording of sound alone (docs: media_stream, The
// recording), to go through it: its audio map (audio-map.ts, core's) drawn
// whole above (a coarse spectrogram, its loud parts under it, what the
// waveform shows and where it plays marked; a click goes there), the
// waveform below it (wavesurfer, from the map's peaks: zoomed with the
// wheel, its loud parts marked, a click plays one), then the controls (the
// loud part before and after, skipping the quiet between them, the pace).
// The sound itself plays in
// the page's audio element, streamed as core serves the file.

/** How much of the recording the waveform shows at first, s. */
const FIRST_SPAN_S = 60
/** The waveform's zoom bounds: pixels a second at most. */
const MAX_PX_PER_S = 1000
const RATES = ["0.75", "1", "1.25", "1.5", "2"]

export function SoundRecordingPlayer({ rec, url }: { rec: Recording; url: string }) {
  const audioRef = useRef<HTMLAudioElement>(null)
  usePlayback(audioRef, url)
  const waveRef = useRef<HTMLDivElement>(null)
  const wsRef = useRef<WaveSurfer | null>(null)
  /** What the waveform shows, s: the overview marks it. */
  const viewRef = useRef({ start: 0, end: 0 })
  const [map, setMap] = useState<AudioMap | null>(null)
  const [note, setNote] = useState<string | null>(null)
  const [playing, setPlaying] = useState(false)
  const [time, setTime] = useState(0)
  const [rate, setRate] = useState("1")
  const [skip, setSkip] = useState(false)
  const [zoom, setZoom] = useState({ px: 0, fitPx: 0 })

  // The map: core's, made the first time it is asked for (a few seconds); asked again while core's encoder is busy.
  useEffect(() => {
    const ac = new AbortController()
    let retry: ReturnType<typeof setTimeout> | undefined
    const slow = setTimeout(() => setNote("Mapping its sound…"), 500)
    const load = async (tries: number) => {
      try {
        const res = await fetch(`${url}/audio-map`, { credentials: "same-origin", signal: ac.signal })
        if (res.status === 503 && tries < 10) {
          setNote("Waiting for core's encoder to map its sound…")
          retry = setTimeout(() => void load(tries + 1), 3000)
          return
        }
        if (!res.ok) {
          const body = (await res.json().catch(() => null)) as { error?: string } | null
          throw new Error(body?.error ?? `core answered ${res.status}`)
        }
        setMap(readAudioMap(await res.json()))
        clearTimeout(slow)
        setNote(null)
      } catch (err) {
        if (ac.signal.aborted) return
        clearTimeout(slow)
        setNote(`No map of its sound: ${err instanceof Error ? err.message : "it could not be read"}`)
      }
    }
    void load(0)
    return () => {
      ac.abort()
      clearTimeout(slow)
      clearTimeout(retry)
    }
  }, [url])

  // The audio element's state, and skipping quiet while it plays.
  useEffect(() => {
    const el = audioRef.current
    if (!el) return
    const onTime = () => {
      setTime(el.currentTime)
      if (skip && map && !el.paused) {
        const to = skipQuiet(map.parts, el.currentTime)
        if (to !== null) el.currentTime = to
      }
    }
    const onPlay = () => setPlaying(true)
    const onPause = () => setPlaying(false)
    el.addEventListener("timeupdate", onTime)
    el.addEventListener("seeked", onTime)
    el.addEventListener("play", onPlay)
    el.addEventListener("pause", onPause)
    setPlaying(!el.paused)
    return () => {
      el.removeEventListener("timeupdate", onTime)
      el.removeEventListener("seeked", onTime)
      el.removeEventListener("play", onPlay)
      el.removeEventListener("pause", onPause)
    }
  }, [skip, map])

  // The waveform: wavesurfer on the map's peaks, playing the page's audio element; its loud parts as regions.
  useEffect(() => {
    const el = audioRef.current
    const box = waveRef.current
    if (!map || !el || !box) return
    const colors = () => ({
      wave: shade(box, 0.35),
      progress: shade(box, 0.75),
      cursor: shade(box, 1),
      part: shade(box, 1, 0.07),
      muted: shade(box, 0.55),
    })
    let c = colors()
    const regions = RegionsPlugin.create()
    const fitPx = Math.max(1, box.clientWidth) / Math.max(map.duration, 1)
    const firstPx = Math.max(1, box.clientWidth) / Math.min(map.duration || 1, FIRST_SPAN_S)
    const ws = WaveSurfer.create({
      container: box,
      media: el,
      peaks: [map.peaks],
      duration: map.duration,
      height: 72,
      waveColor: c.wave,
      progressColor: c.progress,
      cursorColor: c.cursor,
      cursorWidth: 2,
      minPxPerSec: firstPx,
      autoScroll: true,
      autoCenter: true,
      dragToSeek: true,
      plugins: [
        regions,
        TimelinePlugin.create({ height: 16, style: { fontSize: "10px", color: c.muted }, formatTimeCallback: (s) => formatClock(s * 1000) }),
        HoverPlugin.create({
          lineColor: c.muted,
          lineWidth: 1,
          labelBackground: c.cursor,
          labelColor: shade(box, 0),
          labelSize: 10,
          formatTimeCallback: (s) => formatClock(s * 1000),
        }),
        ZoomPlugin.create({ scale: 0.25, maxZoom: MAX_PX_PER_S }),
      ],
    })
    wsRef.current = ws
    setZoom({ px: firstPx, fitPx })
    // The loud parts once it knows its duration: a region added before is
    // clamped to a duration of 0 (start and end 0, an unseen marker), and
    // stays so when the duration comes.
    const addParts = () => {
      regions.clearRegions()
      for (const p of map.parts) regions.addRegion({ start: p.start, end: p.end, color: c.part, drag: false, resize: false })
    }
    if (ws.getDuration() > 0) addParts()
    ws.on("ready", addParts)
    regions.on("region-clicked", (region, e) => {
      e.stopPropagation()
      el.currentTime = region.start
      void el.play().catch(() => {})
    })
    ws.on("scroll", (start, end) => {
      viewRef.current = { start, end }
    })
    ws.on("zoom", (px) => setZoom((z) => ({ ...z, px })))
    ws.on("redrawcomplete", () => {
      const r = ws.getRenderer().getVisibleRange().value
      viewRef.current = { start: r.startTime, end: r.endTime }
    })
    // Another theme: its colours again.
    const watch = new MutationObserver(() => {
      c = colors()
      ws.setOptions({ waveColor: c.wave, progressColor: c.progress, cursorColor: c.cursor })
      for (const r of regions.getRegions()) r.setOptions({ color: c.part })
    })
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] })
    return () => {
      watch.disconnect()
      wsRef.current = null
      ws.destroy()
    }
  }, [map])

  useEffect(() => {
    const el = audioRef.current
    if (el) el.playbackRate = Number(rate)
  }, [rate])

  const parts = useMemo(() => map?.parts ?? [], [map])
  const current = partAt(parts, time)
  const goTo = (t: number, play = true) => {
    const el = audioRef.current
    if (!el) return
    el.currentTime = Math.max(0, t)
    if (play) void el.play().catch(() => {})
  }
  const toggle = () => {
    const el = audioRef.current
    if (!el) return
    if (el.paused) void el.play().catch(() => {})
    else el.pause()
  }
  const goPart = (i: number) => {
    if (i >= 0) goTo(parts[i].start)
  }
  const zoomTo = (px: number) => wsRef.current?.zoom(Math.min(MAX_PX_PER_S, Math.max(zoom.fitPx, px)))

  const onKey = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.target instanceof HTMLInputElement || e.altKey || e.ctrlKey || e.metaKey) return
    const t = audioRef.current?.currentTime ?? 0
    const keys: Record<string, () => void> = {
      " ": toggle,
      ArrowLeft: () => goTo(t - 5, false),
      ArrowRight: () => goTo(t + 5, false),
      n: () => goPart(nextPart(parts, t)),
      p: () => goPart(previousPart(parts, t)),
    }
    const run = keys[e.key]
    if (run && !(e.target instanceof HTMLButtonElement && e.key === " ")) {
      e.preventDefault()
      run()
    }
  }

  const duration = map?.duration ?? 0
  return (
    <div
      tabIndex={0}
      onKeyDown={onKey}
      className="flex min-h-0 flex-1 flex-col gap-2 overflow-auto bg-muted/20 p-3 text-xs outline-none"
      aria-label={`Recording #${rec.number}: Space plays or pauses, the arrows go 5 s, N and P the next and previous loud part`}
    >
      <audio ref={audioRef} controls={!map} preload="metadata" className={map ? "hidden" : "w-full"} />
      {note && <p className={cn("px-1", note.startsWith("No map") ? "text-amber-700 dark:text-amber-400" : "text-muted-foreground")}>{note}</p>}
      {map && (
        <>
          <Overview map={map} audioRef={audioRef} viewRef={viewRef} onSeek={(t) => goTo(t, false)} />
          <div className="rounded-md border bg-background px-1 pt-1">
            {/* Its own background: the colours are read from it (shade). */}
            <div ref={waveRef} className="bg-background" />
          </div>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span className="flex items-center gap-1">
              <Button variant="outline" size="icon-sm" onClick={toggle} title={playing ? "Pause (Space)" : "Play (Space)"} aria-label={playing ? "Pause" : "Play"}>
                {playing ? <PauseIcon /> : <PlayIcon />}
              </Button>
              <span className="min-w-24 tabular-nums">
                {formatClock(time * 1000)} / {formatClock(duration * 1000)}
              </span>
            </span>
            <span className="flex items-center gap-1">
              <Button
                variant="ghost"
                size="icon-sm"
                disabled={previousPart(parts, time) < 0}
                onClick={() => goPart(previousPart(parts, time))}
                title="The loud part before (P)"
                aria-label="The loud part before"
              >
                <SkipBackIcon />
              </Button>
              <span className="min-w-20 text-center tabular-nums">
                {parts.length === 0 ? "no loud part" : `${current >= 0 ? current + 1 : "–"} of ${parts.length.toLocaleString()}`}
              </span>
              <Button
                variant="ghost"
                size="icon-sm"
                disabled={nextPart(parts, time) < 0}
                onClick={() => goPart(nextPart(parts, time))}
                title="The loud part after (N)"
                aria-label="The loud part after"
              >
                <SkipForwardIcon />
              </Button>
            </span>
            <label className="flex items-center gap-1.5" title="While it plays, go from the end of a loud part to the next one">
              <Switch size="sm" checked={skip} onCheckedChange={setSkip} disabled={parts.length === 0} />
              Skip quiet
            </label>
            <Select value={rate} onValueChange={(v) => v && setRate(v)}>
              <SelectTrigger size="sm" className="w-20" aria-label="Pace">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {RATES.map((r) => (
                  <SelectItem key={r} value={r}>
                    {r}×
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <span className="flex-1" />
            <span className="flex items-center gap-0.5">
              <Button variant="ghost" size="icon-sm" onClick={() => zoomTo(zoom.px / 2)} disabled={zoom.px <= zoom.fitPx * 1.01} title="Show more of it (the wheel too)" aria-label="Zoom out">
                <ZoomOutIcon />
              </Button>
              <Button variant="ghost" size="icon-sm" onClick={() => zoomTo(zoom.px * 2)} disabled={zoom.px >= MAX_PX_PER_S} title="Show less of it, closer" aria-label="Zoom in">
                <ZoomInIcon />
              </Button>
              <Button variant="ghost" size="sm" onClick={() => zoomTo(zoom.fitPx)} disabled={zoom.px <= zoom.fitPx * 1.01} title="All of it">
                All
              </Button>
            </span>
          </div>
        </>
      )}
    </div>
  )
}

/** Its height in CSS pixels: the spectrogram, a gap, the loud parts' lane. */
const SPEC_H = 36
const LANE_H = 6
const GAP_H = 2

/** The whole recording: its coarse spectrogram, its loud parts under it, what the waveform shows, where it plays; a
 * click or a drag goes there. */
function Overview({
  map,
  audioRef,
  viewRef,
  onSeek,
}: {
  map: AudioMap
  audioRef: RefObject<HTMLAudioElement | null>
  viewRef: RefObject<{ start: number; end: number }>
  onSeek: (t: number) => void
}) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [hover, setHover] = useState<{ x: number; text: string } | null>(null)
  const dragging = useRef(false)

  useEffect(() => {
    const c = canvasRef.current
    if (!c) return
    const still = document.createElement("canvas")
    let theme: Theme = readTheme(c)
    let drawnFor = ""
    let frame = 0
    const range = specRange(map.spec) ?? { floor: 255, top: 256 }
    const cols = Math.floor(map.spec.length / map.bands)
    // What does not move: the spectrogram and the loud parts, at this size and theme.
    const paint = () => {
      still.width = c.width
      still.height = c.height
      const ctx = still.getContext("2d")
      if (!ctx) return
      const dpr = window.devicePixelRatio || 1
      const w = c.width
      const specH = Math.round(SPEC_H * dpr)
      const img = new ImageData(w, map.bands)
      for (let x = 0; x < w; x++) {
        const c0 = Math.floor((x * cols) / w)
        const c1 = Math.max(c0 + 1, Math.floor(((x + 1) * cols) / w))
        for (let b = 0; b < map.bands; b++) {
          let v = 0
          for (let k = c0; k < c1 && k < cols; k++) v = Math.max(v, map.spec[k * map.bands + b])
          const at = Math.round(cellShade(v, range.floor, range.top) * 255) * 3
          const px = ((map.bands - 1 - b) * w + x) * 4
          img.data[px] = theme.ramp[at]
          img.data[px + 1] = theme.ramp[at + 1]
          img.data[px + 2] = theme.ramp[at + 2]
          img.data[px + 3] = 255
        }
      }
      const tmp = document.createElement("canvas")
      tmp.width = w
      tmp.height = map.bands
      tmp.getContext("2d")?.putImageData(img, 0, 0)
      ctx.imageSmoothingEnabled = true
      ctx.drawImage(tmp, 0, 0, w, specH)
      const laneY = specH + Math.round(GAP_H * dpr)
      ctx.fillStyle = theme.axis
      ctx.fillRect(0, laneY, w, Math.round(LANE_H * dpr))
      ctx.fillStyle = shade(c, 0.8)
      for (const p of map.parts) {
        const x0 = (p.start / map.duration) * w
        const x1 = (p.end / map.duration) * w
        ctx.fillRect(x0, laneY, Math.max(1, x1 - x0), Math.round(LANE_H * dpr))
      }
    }
    const tick = () => {
      frame = requestAnimationFrame(tick)
      const resized = fit(c)
      const dark = document.documentElement.classList.contains("dark")
      if (dark !== theme.dark) theme = readTheme(c)
      const key = `${c.width}x${c.height}:${theme.dark}`
      if (resized || key !== drawnFor) {
        drawnFor = key
        paint()
      }
      const ctx = c.getContext("2d")
      if (!ctx || !map.duration) return
      ctx.clearRect(0, 0, c.width, c.height)
      ctx.drawImage(still, 0, 0)
      const w = c.width
      const dpr = window.devicePixelRatio || 1
      // What the waveform shows.
      const v = viewRef.current
      if (v.end > v.start) {
        const x0 = (v.start / map.duration) * w
        const x1 = (v.end / map.duration) * w
        ctx.fillStyle = shade(c, 1, 0.1)
        ctx.fillRect(x0, 0, Math.max(2, x1 - x0), c.height)
        ctx.strokeStyle = shade(c, 0.6)
        ctx.lineWidth = dpr
        ctx.strokeRect(x0 + dpr / 2, dpr / 2, Math.max(2, x1 - x0) - dpr, c.height - dpr)
      }
      // Where it plays.
      const t = audioRef.current?.currentTime ?? 0
      ctx.fillStyle = shade(c, 1)
      ctx.fillRect((t / map.duration) * w - dpr, 0, 2 * dpr, c.height)
    }
    frame = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(frame)
  }, [map, audioRef, viewRef])

  const timeAt = (e: PointerEvent<HTMLCanvasElement>) => {
    const r = e.currentTarget.getBoundingClientRect()
    const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
    return { x, t: x * map.duration }
  }
  return (
    <div className="relative rounded-md border bg-background p-1">
      <canvas
        ref={canvasRef}
        className="block w-full cursor-pointer touch-none bg-background"
        style={{ height: SPEC_H + GAP_H + LANE_H }}
        aria-label="The whole recording: its spectrogram and loud parts; a click goes there"
        onPointerDown={(e) => {
          dragging.current = true
          e.currentTarget.setPointerCapture(e.pointerId)
          onSeek(timeAt(e).t)
        }}
        onPointerMove={(e) => {
          const { x, t } = timeAt(e)
          if (dragging.current) onSeek(t)
          const i = partAt(map.parts, t)
          setHover({ x, text: `${formatClock(t * 1000)}${i >= 0 ? ` · loud part ${i + 1}` : ""}` })
        }}
        onPointerUp={() => {
          dragging.current = false
        }}
        onPointerLeave={() => setHover(null)}
      />
      {hover && (
        <div
          className="pointer-events-none absolute -top-6 rounded-sm border bg-popover px-1.5 py-0.5 whitespace-nowrap text-popover-foreground tabular-nums shadow-sm"
          style={hover.x > 0.8 ? { right: `${(1 - hover.x) * 100}%` } : { left: `${hover.x * 100}%` }}
        >
          {hover.text}
        </div>
      )}
    </div>
  )
}
