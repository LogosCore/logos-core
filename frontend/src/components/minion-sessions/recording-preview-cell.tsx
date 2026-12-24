import { useEffect, useRef, useState, type PointerEvent } from "react"
import { CircleIcon, FilmIcon, Loader2Icon, PlayIcon, Volume2Icon } from "lucide-react"
import { useNow } from "@/hooks/use-now"
import { cn } from "@/lib/utils"
import { fit, shade } from "./audio-theme"
import {
  PREVIEW_ROTATE_MS,
  activeFrameIndex,
  frameCountOf,
  isLoudAt,
  previewKindOf,
  readAudioPreview,
  type AudioPreviewData,
} from "./recording-preview"
import type { Recording } from "./recording-values"

const API_URL = import.meta.env.VITE_API_URL as string

const THUMB_W = 128
const THUMB_H = 72

// In-memory cache so scrolling Virtuoso rows up and down redraws audio backgrounds immediately.
const audioPreviewCache = new Map<string, AudioPreviewData>()

export function RecordingPreviewCell({
  r,
  active,
  onPlay,
}: {
  r: Recording
  active: boolean
  onPlay?: () => void
}) {
  const boxRef = useRef<HTMLDivElement>(null)
  const [visible, setVisible] = useState(() => typeof IntersectionObserver === "undefined")
  const kind = previewKindOf(r)

  useEffect(() => {
    const el = boxRef.current
    if (!el || typeof IntersectionObserver === "undefined") {
      return
    }
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          setVisible(entry.isIntersecting)
        }
      },
      { rootMargin: "200px" },
    )
    io.observe(el)
    return () => io.disconnect()
  }, [])

  const interactive = Boolean(onPlay)
  const shellClass = cn(
    "group relative flex w-32 shrink-0 items-center justify-center overflow-hidden rounded border bg-muted/40 text-xs select-none",
    active && "ring-2 ring-primary",
    interactive && "cursor-pointer",
  )

  return (
    <div
      ref={boxRef}
      style={{ width: THUMB_W, height: THUMB_H }}
      className={shellClass}
      role={interactive ? "button" : undefined}
      tabIndex={interactive ? 0 : undefined}
      aria-label={interactive ? `Play recording #${r.number}` : undefined}
      onClick={onPlay}
      onKeyDown={
        onPlay
          ? (e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault()
                onPlay()
              }
            }
          : undefined
      }
    >
      {kind === "video" ? (
        <VideoStripPreview key={r.id} url={`${API_URL}${r.path}/preview`} seed={r.number} visible={visible} playable={interactive} />
      ) : kind === "audio" ? (
        <Volume2Icon className="size-4 text-muted-foreground" />
      ) : kind === "recording" ? (
        <span className="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
          <CircleIcon className="size-2 fill-current" />
          Live
        </span>
      ) : kind === "encoding" ? (
        <span className="inline-flex items-center gap-1 text-muted-foreground">
          <Loader2Icon className="size-3.5 animate-spin" />
          Encoding…
        </span>
      ) : kind === "raw" ? (
        <span className="inline-flex items-center gap-1 text-muted-foreground group-hover:text-foreground">
          <FilmIcon className="size-3.5" />
          Desktop
        </span>
      ) : (
        <span className="text-muted-foreground">—</span>
      )}
    </div>
  )
}

function VideoStripPreview({
  url,
  seed,
  visible,
  playable,
}: {
  url: string
  seed: number
  visible: boolean
  playable: boolean
}) {
  const [everVisible, setEverVisible] = useState(visible)
  if (visible && !everVisible) setEverVisible(true)

  const [frames, setFrames] = useState<number | null>(null)
  const [attempt, setAttempt] = useState(0)
  const [failed, setFailed] = useState(false)
  const [hoverFrac, setHoverFrac] = useState<number | null>(null)
  const now = useNow(visible && frames !== null && frames > 1 && hoverFrac === null ? PREVIEW_ROTATE_MS : 60_000)
  const tick = Math.floor(now / PREVIEW_ROTATE_MS)

  useEffect(() => {
    if (!failed || attempt >= 5) return
    const timer = setTimeout(() => {
      setFailed(false)
      setAttempt((a) => a + 1)
    }, 4000)
    return () => clearTimeout(timer)
  }, [failed, attempt])

  if (!everVisible) {
    return <FilmIcon className="size-4 text-muted-foreground/50" />
  }

  const idx = activeFrameIndex(frames ?? 1, tick, hoverFrac, seed)
  const count = frames ?? 1
  const src = attempt > 0 ? `${url}?try=${attempt}` : url

  const onMove = (e: PointerEvent<HTMLDivElement>) => {
    if (!frames || frames <= 1) return
    const rect = e.currentTarget.getBoundingClientRect()
    if (rect.width <= 0) return
    setHoverFrac((e.clientX - rect.left) / rect.width)
  }

  return (
    <div
      className="relative h-full w-full bg-black"
      onPointerMove={onMove}
      onPointerLeave={() => setHoverFrac(null)}
    >
      {!failed ? (
        <img
          src={src}
          alt=""
          draggable={false}
          onLoad={(e) => {
            const img = e.currentTarget
            setFrames(frameCountOf(img.naturalWidth, img.naturalHeight))
          }}
          onError={() => setFailed(true)}
          className={cn("block h-full max-w-none", frames === null && "opacity-0")}
          style={{
            width: `${count * 100}%`,
            transform: `translateX(-${(idx * 100) / count}%)`,
          }}
        />
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-muted/40">
          <FilmIcon className="size-4 text-muted-foreground/60" />
        </div>
      )}
      {frames === null && !failed && (
        <div className="absolute inset-0 flex items-center justify-center bg-muted/40">
          <Loader2Icon className="size-3.5 animate-spin text-muted-foreground" />
        </div>
      )}
      {frames !== null && frames > 1 && (
        <div className="pointer-events-none absolute inset-x-1.5 bottom-1 flex gap-0.5">
          {Array.from({ length: frames }, (_, i) => (
            <span
              key={i}
              className={cn("h-0.5 flex-1 rounded-full", i === idx ? "bg-white" : "bg-white/35")}
            />
          ))}
        </div>
      )}
      {playable && frames !== null && (
        <span className="pointer-events-none absolute inset-0 flex items-center justify-center bg-black/0 opacity-0 transition-opacity group-hover:bg-black/25 group-hover:opacity-100">
          <span className="flex size-6 items-center justify-center rounded-full bg-black/70 text-white">
            <PlayIcon className="size-3 fill-current" />
          </span>
        </span>
      )}
    </div>
  )
}

/**
 * Subtle full-width waveform + loud-segment visualization drawn across the
 * background of an audio recording's row item.
 */
export function AudioRowBackground({
  cacheKey,
  url,
}: {
  cacheKey: string
  url: string
}) {
  const boxRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [everVisible, setEverVisible] = useState(() => typeof IntersectionObserver === "undefined")
  const [data, setData] = useState<AudioPreviewData | null>(() => audioPreviewCache.get(cacheKey) ?? null)

  useEffect(() => {
    const el = boxRef.current
    if (!el || everVisible || typeof IntersectionObserver === "undefined") return
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setEverVisible(true)
          io.disconnect()
        }
      },
      { rootMargin: "200px" },
    )
    io.observe(el)
    return () => io.disconnect()
  }, [everVisible])

  useEffect(() => {
    if (!everVisible || audioPreviewCache.has(cacheKey)) return
    const ac = new AbortController()
    let retry: ReturnType<typeof setTimeout> | undefined
    const load = async (tries: number) => {
      try {
        const res = await fetch(url, { credentials: "same-origin", signal: ac.signal })
        if (res.status === 503 && tries < 6) {
          retry = setTimeout(() => void load(tries + 1), 3500)
          return
        }
        if (!res.ok) return
        const parsed = readAudioPreview(await res.json())
        audioPreviewCache.set(cacheKey, parsed)
        setData(parsed)
      } catch {
        // Ignore aborted or offline preview reads; the row stays clean.
      }
    }
    void load(0)
    return () => {
      ac.abort()
      clearTimeout(retry)
    }
  }, [everVisible, cacheKey, url])

  useEffect(() => {
    const box = boxRef.current
    const c = canvasRef.current
    if (!box || !c || !data) return
    const surface = box.parentElement ?? box

    const draw = () => {
      fit(c)
      const ctx = c.getContext("2d")
      if (!ctx) return
      const dpr = window.devicePixelRatio || 1
      const w = c.width
      const h = c.height
      ctx.clearRect(0, 0, w, h)
      if (w <= 0 || h <= 0 || data.peaks.length === 0) return

      const dark = document.documentElement.classList.contains("dark")
      const quietColor = shade(surface, 1, dark ? 0.065 : 0.05)
      const loudColor = shade(surface, 1, dark ? 0.17 : 0.12)
      const accentColor = shade(surface, 1, dark ? 0.28 : 0.2)

      const barW = Math.max(1, Math.round(2 * dpr))
      const gap = Math.max(1, Math.round(1 * dpr))
      const step = barW + gap
      const maxBarH = h * 0.78
      const n = data.peaks.length
      const dur = data.durationMs

      for (let x = 0; x < w; x += step) {
        const f0 = x / w
        const f1 = Math.min(1, (x + step) / w)
        const i0 = Math.floor(f0 * n)
        const i1 = Math.max(i0 + 1, Math.ceil(f1 * n))
        let peak = 0
        for (let i = i0; i < i1 && i < n; i++) {
          if (data.peaks[i] > peak) peak = data.peaks[i]
        }
        if (peak === 0) continue
        const barH = Math.max(Math.round(1.5 * dpr), Math.round((peak / 255) * maxBarH))
        const midMs = dur > 0 ? ((f0 + f1) * 0.5) * dur : -1
        ctx.fillStyle = dur > 0 && isLoudAt(data.segments, midMs) ? loudColor : quietColor
        ctx.fillRect(x, h - barH, barW, barH)
      }

      if (dur > 0 && data.segments.length > 0) {
        const lineH = Math.max(1, Math.round(2 * dpr))
        ctx.fillStyle = accentColor
        for (const [start, end] of data.segments) {
          const x0 = Math.round((start / dur) * w)
          const x1 = Math.max(x0 + barW, Math.round((end / dur) * w))
          ctx.fillRect(x0, h - lineH, x1 - x0, lineH)
        }
      }
    }

    draw()
    const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(draw) : null
    ro?.observe(box)
    const mo = new MutationObserver(draw)
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] })
    return () => {
      ro?.disconnect()
      mo.disconnect()
    }
  }, [data])

  return (
    <div ref={boxRef} aria-hidden className="pointer-events-none absolute inset-0 overflow-hidden">
      <canvas ref={canvasRef} className="block h-full w-full opacity-60 blur-[0.6px]" />
    </div>
  )
}
