import { useEffect, useRef, useState } from "react"
import { useFullscreen } from "@/hooks/use-fullscreen"
import {
  ArrowLeftIcon,
  DownloadIcon,
  ExpandIcon,
  KeyboardIcon,
  LoaderIcon,
  PauseIcon,
  PlayIcon,
  ShrinkIcon,
  SkipForwardIcon,
} from "lucide-react"
import Guacamole from "@/vendor/guacamole/guacamole-common"
import { Button } from "@/components/ui/button"
import { Slider } from "@/components/ui/slider"
import { formatDateTime } from "@/lib/date-format"
import { cn } from "@/lib/utils"
import { desktopName, fitScale } from "./desktop-values"
import { recordingTunnel } from "./recording-tunnel"
import { RecordingSpeedControl } from "./recording-speed-control"
import {
  MAX_RECORDING_PAUSE_MS,
  RECORDING_SPEEDS,
  advanceGuacPosition,
  formatClock,
  lineAt,
  recordingFileName,
  typedLines,
  type Recording,
  type TypedLine,
} from "./recording-values"
import { useRecordingSpeedKeys } from "./use-playback"

// A desktop's recording, played (a chunk of its own: recording-code.ts):
// Guacamole's own player, reading the recording's file from core as it
// comes, plays from its first frames while the rest is read, fitted to the
// frame as the desktop was. What was typed, line by line, once it is all
// read: a line plays from where it began.

const API_URL = import.meta.env.VITE_API_URL as string

export interface RecordingPlayerProps {
  recording: Recording
  /** What it opened with, as its front's form says (settingsSummary). */
  settings: readonly string[]
  onClose: () => void
}

export function RecordingPlayer({ recording: rec, settings, onClose }: RecordingPlayerProps) {
  const rootRef = useRef<HTMLDivElement>(null)
  const fullscreen = useFullscreen(rootRef)
  const frameRef = useRef<HTMLDivElement>(null)
  const keysRef = useRef<HTMLDivElement>(null)
  const playerRef = useRef<Guacamole.SessionRecording | null>(null)
  // The operator wants it playing: one paused at the end of what was read,
  // with more to come, goes on as it comes.
  const want = useRef(true)
  const waiting = useRef(true)
  const seekingRef = useRef(false)
  const positionRef = useRef(0)
  const durationRef = useRef(0)
  const doneRef = useRef(false)
  const syncsRef = useRef<number[]>([])
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [duration, setDuration] = useState(0)
  const [read, setRead] = useState(0)
  const [position, setPosition] = useState(0)
  // While the bar is dragged: where to, before it is let go.
  const [scrub, setScrub] = useState<number | null>(null)
  const [playing, setPlaying] = useState(false)
  const [seeking, setSeeking] = useState(false)
  const [speed, setSpeed] = useState<number>(1)
  const [skip, setSkip] = useState(false)
  const [lines, setLines] = useState<TypedLine[] | null>(null)
  const [keysOpen, setKeysOpen] = useState(rec.keys)
  const paced = speed !== 1 || skip
  const pacedRef = useRef(paced)
  useRecordingSpeedKeys(rootRef, RECORDING_SPEEDS, speed, setSpeed)

  useEffect(() => {
    const frame = frameRef.current
    if (!frame) return
    syncsRef.current = []
    positionRef.current = 0
    durationRef.current = 0
    doneRef.current = false
    let firstSync: number | null = null
    const tunnel = recordingTunnel(`${API_URL}${rec.path}`, (ts) => {
      if (firstSync === null) firstSync = ts
      const rel = ts - firstSync
      const arr = syncsRef.current
      if (arr.length === 0 || rel > arr[arr.length - 1]) arr.push(rel)
    })
    const player = new Guacamole.SessionRecording(tunnel, 250)
    playerRef.current = player
    want.current = waiting.current = true
    const display = player.getDisplay()
    const element = display.getElement()
    frame.appendChild(element)
    const fit = () => display.scale(fitScale(frame.clientWidth, frame.clientHeight, display.getWidth(), display.getHeight()))
    display.onresize = fit
    const goOn = () => {
      if (waiting.current && want.current && !seekingRef.current) {
        waiting.current = false
        if (pacedRef.current) setPlaying(true)
        else player.play()
      }
    }
    player.onprogress = (d, size) => {
      durationRef.current = d
      setDuration(d)
      setRead(size)
      goOn()
    }
    player.onload = () => {
      doneRef.current = true
      setLoaded(true)
      const d = player.getDuration()
      durationRef.current = d
      setDuration(d)
      goOn()
    }
    player.onerror = (message) => setError(message || "The recording could not be read")
    player.onplay = () => setPlaying(true)
    player.onpause = () => {
      if (seekingRef.current || pacedRef.current) return
      setPlaying(false)
      // At the end of what was read: on as more comes; at its end, done.
      if (want.current && !doneRef.current) waiting.current = true
      else want.current = false
    }
    player.onseek = (p) => {
      positionRef.current = p
      setPosition(p)
    }
    player.onkeyevents = (events) => setLines(typedLines(events))
    const observer = new ResizeObserver(fit)
    observer.observe(frame)
    player.connect()
    return () => {
      observer.disconnect()
      player.onprogress = player.onload = player.onerror = player.onplay = player.onpause = player.onseek = null
      player.onkeyevents = null
      player.pause()
      player.abort()
      element.remove()
      playerRef.current = null
    }
  }, [rec.path])

  // Hand off smoothly between Guacamole's native 1× timer and the paced RAF loop.
  useEffect(() => {
    pacedRef.current = paced
    const player = playerRef.current
    if (!player) return
    if (paced) {
      if (player.isPlaying()) {
        want.current = true
        const pos = player.getPosition()
        positionRef.current = pos
        seekingRef.current = true
        player.pause()
        seekingRef.current = false
        setPosition(pos)
        setPlaying(true)
      }
    } else if (want.current && !seekingRef.current && !player.isPlaying()) {
      const pos = positionRef.current
      if (doneRef.current && pos >= durationRef.current - 50) {
        want.current = false
        setPlaying(false)
        return
      }
      seekingRef.current = true
      player.seek(pos, () => {
        seekingRef.current = false
        if (want.current && !pacedRef.current) {
          waiting.current = true
          player.play()
          if (player.isPlaying()) waiting.current = false
        }
      })
    }
  }, [paced])

  // Variable-speed and pause-skipping playback loop when speed !== 1 or skip is on.
  useEffect(() => {
    if (!playing || !paced) return
    let cancelled = false
    let busy = false
    let raf = 0
    let lastTs = performance.now()

    const tick = (now: number) => {
      if (cancelled) return
      if (busy) {
        raf = requestAnimationFrame(tick)
        return
      }
      const player = playerRef.current
      if (!player || seekingRef.current) {
        lastTs = now
        raf = requestAnimationFrame(tick)
        return
      }
      const dt = Math.max(0, now - lastTs) * speed
      lastTs = now
      const dur = durationRef.current
      const cur = positionRef.current
      if (dur <= 0 || cur >= dur) {
        if (doneRef.current && dur > 0 && cur >= dur) {
          want.current = false
          waiting.current = false
          setPlaying(false)
          return
        }
        waiting.current = true
        raf = requestAnimationFrame(tick)
        return
      }
      const nextPos = advanceGuacPosition(
        syncsRef.current,
        cur,
        dt,
        skip ? MAX_RECORDING_PAUSE_MS : null,
        dur,
      )
      if (nextPos <= cur) {
        raf = requestAnimationFrame(tick)
        return
      }
      busy = true
      seekingRef.current = true
      player.seek(nextPos, () => {
        seekingRef.current = false
        busy = false
        if (cancelled) return
        positionRef.current = nextPos
        setPosition(nextPos)
      })
      raf = requestAnimationFrame(tick)
    }

    raf = requestAnimationFrame(tick)
    return () => {
      cancelled = true
      cancelAnimationFrame(raf)
    }
  }, [playing, paced, speed, skip])

  const seekTo = (ms: number, then?: () => void) => {
    const player = playerRef.current
    if (!player) return
    const resumeNative = !pacedRef.current && (playing || player.isPlaying())
    if (player.isPlaying()) {
      seekingRef.current = true
      player.pause()
    }
    seekingRef.current = true
    setSeeking(true)
    player.seek(ms, () => {
      seekingRef.current = false
      setSeeking(false)
      positionRef.current = ms
      setPosition(ms)
      if (resumeNative && want.current) player.play()
      then?.()
    })
  }

  // The whole recording's length, as its record says, until it is read.
  const total = loaded ? duration : Math.max(duration, rec.durationMs)
  const atEnd = loaded && position >= duration - 50
  const toggle = () => {
    const player = playerRef.current
    if (!player) return
    if (playing || player.isPlaying()) {
      want.current = false
      waiting.current = false
      if (player.isPlaying()) player.pause()
      setPlaying(false)
      return
    }
    want.current = true
    const resume = () => {
      if (pacedRef.current) {
        setPlaying(true)
      } else {
        waiting.current = true
        player.play()
        if (player.isPlaying()) waiting.current = false
      }
    }
    if (atEnd) {
      seekTo(0, resume)
      return
    }
    resume()
  }

  const current = lines ? lineAt(lines, scrub ?? position) : -1
  useEffect(() => {
    if (current < 0) return
    keysRef.current?.querySelector(`[data-line="${current}"]`)?.scrollIntoView({ block: "nearest" })
  }, [current])

  const percent = rec.size > 0 ? Math.min(99, Math.floor((read / rec.size) * 100)) : 0
  return (
    <div ref={rootRef} className="flex min-h-0 flex-1 flex-col overflow-hidden bg-background">
      <div className="flex min-h-8 flex-wrap items-center gap-1 border-b px-2 py-1 text-xs">
        <Button variant="ghost" size="xs" title="Back to recordings" aria-label="Back to recordings" onClick={onClose}>
          <ArrowLeftIcon />
          Back
        </Button>
        <span className="flex min-w-0 flex-1 items-baseline gap-1.5">
          <span className="font-medium">
            Recording #{rec.number} · {desktopName(rec.front)}
          </span>
          <span className="truncate text-muted-foreground">
            {rec.username} · {formatDateTime(rec.startedAt)}
            {settings.length > 0 && ` · ${settings.join(" · ")}`}
          </span>
        </span>
        <Button
          variant={keysOpen ? "secondary" : "ghost"}
          size="xs"
          aria-pressed={keysOpen}
          title="What was typed in it, line by line: a line plays from where it began"
          onClick={() => setKeysOpen((o) => !o)}
        >
          <KeyboardIcon />
          Keys
        </Button>
        <Button
          variant={skip ? "secondary" : "ghost"}
          size="xs"
          aria-pressed={skip}
          title={`Skip pauses: idle gaps longer than ${MAX_RECORDING_PAUSE_MS / 1000} seconds skip ahead`}
          onClick={() => setSkip((s) => !s)}
        >
          <SkipForwardIcon />
          Skip pauses
        </Button>
        <RecordingSpeedControl speed={speed} speeds={RECORDING_SPEEDS} onSpeedChange={setSpeed} />
        <Button
          variant="ghost"
          size="icon-xs"
          title="Download the recording: Guacamole's format, which guacenc makes a video of"
          aria-label="Download the recording"
          nativeButton={false}
          render={<a href={`${API_URL}${rec.path}`} download={recordingFileName(rec)} />}
        >
          <DownloadIcon />
        </Button>
        <Button
          variant="ghost"
          size="icon-xs"
          title={fullscreen.full ? "Leave full screen" : "Full screen (Esc leaves it too)"}
          aria-label={fullscreen.full ? "Leave full screen" : "Full screen"}
          aria-pressed={fullscreen.full}
          onClick={fullscreen.toggle}
        >
          {fullscreen.full ? <ShrinkIcon /> : <ExpandIcon />}
        </Button>
      </div>
      <div className="flex min-h-0 flex-1">
        <div className="relative flex min-h-0 min-w-0 flex-1">
          <div
            ref={frameRef}
            aria-label={`Recording #${rec.number} of the ${desktopName(rec.front)} desktop`}
            className="flex min-h-0 flex-1 items-center justify-center overflow-hidden bg-black"
          />
          {(error || (!loaded && read === 0) || seeking) && (
            <div
              className={cn(
                "pointer-events-none absolute inset-0 flex items-center justify-center p-4 text-center text-sm",
                error && "pointer-events-auto bg-background/80 text-red-600 dark:text-red-400",
              )}
            >
              {error ?? (
                <span className="flex items-center gap-1.5 rounded-md bg-background/80 px-2 py-1 text-muted-foreground">
                  <LoaderIcon className="size-3.5 animate-spin" />
                  {seeking ? "Seeking…" : "Reading the recording…"}
                </span>
              )}
            </div>
          )}
        </div>
        {keysOpen && (
          <div ref={keysRef} className="flex w-64 shrink-0 flex-col overflow-y-auto border-l text-xs">
            {!rec.keys ? (
              <p className="p-2 text-muted-foreground">No keys: the desktop was view only.</p>
            ) : lines === null ? (
              <p className="p-2 text-muted-foreground">{error ? "The keys are read with the recording." : "Read once the recording is."}</p>
            ) : lines.length === 0 ? (
              <p className="p-2 text-muted-foreground">Nothing was typed.</p>
            ) : (
              lines.map((l, i) => (
                <button
                  key={i}
                  type="button"
                  data-line={i}
                  title={`Play from ${formatClock(l.at)}`}
                  onClick={() => seekTo(l.at)}
                  className={cn(
                    "flex cursor-pointer items-baseline gap-2 border-b px-2 py-1 text-left hover:bg-muted/50",
                    i === current && "bg-muted",
                  )}
                >
                  <span className="shrink-0 text-muted-foreground tabular-nums">{formatClock(l.at)}</span>
                  <span className="min-w-0 font-mono break-all whitespace-pre-wrap">{l.text}</span>
                </button>
              ))
            )}
          </div>
        )}
      </div>
      <div className="flex items-center gap-2 border-t px-2 py-1 text-xs">
        <Button
          variant="ghost"
          size="icon-xs"
          title={playing ? "Pause" : atEnd ? "Play it again" : "Play"}
          aria-label={playing ? "Pause" : "Play"}
          disabled={!!error && duration === 0}
          onClick={toggle}
        >
          {playing ? <PauseIcon /> : <PlayIcon />}
        </Button>
        <span className="shrink-0 text-muted-foreground tabular-nums">
          {formatClock(scrub ?? position)} / {formatClock(total)}
        </span>
        <Slider
          className="min-w-24 flex-1"
          aria-label="Position"
          min={0}
          max={Math.max(total, 1)}
          step={100}
          value={Math.min(scrub ?? position, Math.max(total, 1))}
          disabled={duration === 0}
          onValueChange={(v) => setScrub(v)}
          onValueCommitted={(v) => {
            setScrub(null)
            seekTo(v)
          }}
        />
        {!loaded && !error && (
          <span className="shrink-0 text-muted-foreground tabular-nums" title="Read from core so far: it plays as it comes">
            read {percent}%
          </span>
        )}
      </div>
    </div>
  )
}
