import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react"
import { CaptionsIcon, CopyIcon, PauseIcon, PlayIcon, SkipBackIcon, SkipForwardIcon, ZoomInIcon, ZoomOutIcon } from "lucide-react"
import { toast } from "sonner"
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
import { shade } from "./audio-theme"
import { formatClock, type Recording } from "./recording-values"
import { usePlayback } from "./use-playback"

// A media stream's recording of sound alone (docs: media_stream, The
// recording), to go through it: its audio map (audio-map.ts, core's) drawn
// as a waveform (wavesurfer, from the map's peaks: zoomed with the wheel,
// its loud parts marked, a click plays one), then the controls (the loud
// part before and after, skipping the quiet between them, the pace). The
// sound itself plays in the page's audio element, streamed as core serves it.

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
  const [map, setMap] = useState<AudioMap | null>(null)
  const [note, setNote] = useState<string | null>(null)
  const [transcript, setTranscript] = useState<RecordingTranscript | null>(null)
  const [transcriptNote, setTranscriptNote] = useState<string | null>(null)
  const [transcriptFilter, setTranscriptFilter] = useState("")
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

  // The transcript: core's, made on first request when not created at encode time.
  useEffect(() => {
    const ac = new AbortController()
    let retry: ReturnType<typeof setTimeout> | undefined
    const slow = setTimeout(() => setTranscriptNote("Transcribing speech…"), 400)
    const load = async (tries: number) => {
      try {
        const res = await fetch(`${url}/transcript`, { credentials: "same-origin", signal: ac.signal })
        if (res.status === 503) {
          const body = (await res.json().catch(() => null)) as { error?: string } | null
          if (body?.error?.includes("no transcriber")) {
            clearTimeout(slow)
            setTranscript(null)
            setTranscriptNote(null)
            return
          }
          if (tries < 10) {
            setTranscriptNote("Waiting for transcriber…")
            retry = setTimeout(() => void load(tries + 1), 3000)
            return
          }
          throw new Error(body?.error ?? "transcriber unavailable")
        }
        if (!res.ok) {
          const body = (await res.json().catch(() => null)) as { error?: string } | null
          throw new Error(body?.error ?? `core answered ${res.status}`)
        }
        const data = (await res.json()) as RecordingTranscript
        setTranscript(data)
        clearTimeout(slow)
        setTranscriptNote(null)
      } catch (err) {
        if (ac.signal.aborted) return
        clearTimeout(slow)
        setTranscript(null)
        setTranscriptNote(`No transcript: ${err instanceof Error ? err.message : "it could not be read"}`)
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
    ws.on("zoom", (px) => setZoom((z) => ({ ...z, px })))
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
      className="flex min-h-0 flex-1 flex-col overflow-auto bg-background text-xs outline-none"
      aria-label={`Recording #${rec.number}: Space plays or pauses, the arrows go 5 s, N and P the next and previous loud part`}
    >
      <audio ref={audioRef} controls={!map} preload="metadata" className={map ? "hidden" : "m-3 w-auto"} />
      {note && <p className={cn("px-4 py-2", note.startsWith("No map") ? "text-amber-700 dark:text-amber-400" : "text-muted-foreground")}>{note}</p>}
      {map && (
        <>
          <div className="shrink-0 border-b bg-background px-3 pt-2">
            {/* Its own background: the colours are read from it (shade). */}
            <div ref={waveRef} className="bg-background" />
          </div>
          <div className="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 border-b bg-muted/15 px-4 py-2">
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
      {(transcript || transcriptNote) && (
        <RecordingTranscriptCard
          transcript={transcript}
          note={transcriptNote}
          filter={transcriptFilter}
          onFilter={setTranscriptFilter}
          timeMs={time * 1000}
          onSeek={(ms) => goTo(ms / 1000, true)}
        />
      )}
    </div>
  )
}

interface RecordingTranscriptSegment {
  id: number
  start_ms: number
  end_ms: number
  text: string
}

interface RecordingTranscript {
  version: number
  language?: string
  duration_ms: number
  speech_ms: number
  text: string
  segments: RecordingTranscriptSegment[]
}

function RecordingTranscriptCard({
  transcript,
  note,
  filter,
  onFilter,
  timeMs,
  onSeek,
}: {
  transcript: RecordingTranscript | null
  note: string | null
  filter: string
  onFilter: (v: string) => void
  timeMs: number
  onSeek: (ms: number) => void
}) {
  const segments = useMemo(() => transcript?.segments ?? [], [transcript?.segments])
  const visible = useMemo(() => {
    const q = filter.trim().toLowerCase()
    return q ? segments.filter((s) => s.text.toLowerCase().includes(q)) : segments
  }, [segments, filter])

  const copyAll = () => {
    const text = visible.map((s) => `[${formatClock(s.start_ms)}] ${s.text}`).join("\n")
    void navigator.clipboard.writeText(text).then(
      () => toast.success("Transcript copied"),
      () => toast.error("Failed to copy transcript"),
    )
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-background">
      <div className="flex flex-wrap items-center gap-2 border-b bg-muted/10 px-4 py-1.5">
        <CaptionsIcon className="size-3.5 text-muted-foreground" />
        <span className="font-medium">Transcript</span>
        {transcript?.language && (
          <span className="rounded bg-muted px-1.5 py-0.5 text-[11px] uppercase text-muted-foreground">{transcript.language}</span>
        )}
        {transcript && (
          <span className="text-muted-foreground tabular-nums">
            {transcript.speech_ms > 0 ? `${Math.round(transcript.speech_ms / 1000)}s speech` : "no speech detected"}
          </span>
        )}
        <span className="flex-1" />
        {segments.length > 0 && (
          <>
            <input
              type="search"
              value={filter}
              onChange={(e) => onFilter(e.target.value)}
              placeholder="Search transcript…"
              className="h-6 w-44 rounded border bg-muted/30 px-2 text-xs outline-none focus:border-ring"
            />
            <Button variant="ghost" size="xs" disabled={visible.length === 0} onClick={copyAll} title="Copy transcript">
              <CopyIcon className="size-3" />
              Copy
            </Button>
          </>
        )}
      </div>
      <div className="min-h-24 flex-1 space-y-0.5 overflow-y-auto px-3 py-2">
        {note ? (
          <p className={cn("px-1 py-1", note.startsWith("No transcript") ? "text-amber-700 dark:text-amber-400" : "text-muted-foreground")}>{note}</p>
        ) : visible.length === 0 ? (
          <p className="px-1 py-1 text-muted-foreground">{segments.length === 0 ? "No speech detected in this recording." : "No matching lines."}</p>
        ) : (
          visible.map((seg) => {
            const active = timeMs >= seg.start_ms && timeMs <= seg.end_ms
            return (
              <button
                key={`${seg.id}-${seg.start_ms}`}
                type="button"
                onClick={() => onSeek(seg.start_ms)}
                className={cn(
                  "flex w-full items-baseline gap-2 rounded px-2 py-1 text-left transition-colors hover:bg-muted/60",
                  active && "bg-primary/10 text-foreground",
                )}
              >
                <span className="shrink-0 font-mono text-muted-foreground tabular-nums">{formatClock(seg.start_ms)}</span>
                <span className="min-w-0 break-words leading-relaxed">{seg.text}</span>
              </button>
            )
          })
        )}
      </div>
    </div>
  )
}
