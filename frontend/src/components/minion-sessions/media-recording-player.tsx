import { useCallback, useEffect, useRef, useState } from "react"
import { DownloadIcon, ExpandIcon, ShrinkIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useFullscreen } from "@/hooks/use-fullscreen"
import { formatDateTime } from "@/lib/date-format"
import { AudioScope } from "./audio-scope"
import { AudioScopeView } from "./audio-scope-view"
import { Mp4AudioReader, frameAt, loadMp4Audio, type Mp4Audio } from "./mp4-audio"
import { isSoundOnly, recordingFileName, tracksText, type Recording } from "./recording-values"
import { usePlayback } from "./use-playback"

// A media stream's recording, once core encoded it (docs: media_stream,
// The recording): one MP4, played by the browser's own player as core
// serves it (in ranges, to seek in). A picture plays as a video; sound
// alone in an audio player, with the Live tab's picture of it (its level,
// a waveform over a spectrogram) around what plays: the 5 seconds before
// it and the 5 after. The picture's sound is decoded here (mp4-audio.ts:
// the file's index, then the AAC around what plays, in ranges), so each
// sample is drawn at its time in the file, and the player's position (its
// currentTime, which the browser keeps at what is heard) is the middle; a
// seek decodes around where it went.

const API_URL = import.meta.env.VITE_API_URL as string

export interface MediaRecordingPlayerProps {
  recording: Recording
  /** Who started the task, for the header. */
  startedBy: string
  onClose: () => void
}

export default function MediaRecordingPlayer({ recording: rec, startedBy, onClose }: MediaRecordingPlayerProps) {
  const rootRef = useRef<HTMLDivElement>(null)
  const fullscreen = useFullscreen(rootRef)
  const sound = isSoundOnly(rec)
  const url = `${API_URL}${rec.path}`
  return (
    <div ref={rootRef} className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-md border bg-background">
      <div className="flex min-h-8 flex-wrap items-center gap-1 border-b px-2 py-1 text-xs">
        <span className="flex min-w-0 flex-1 items-baseline gap-1.5">
          <span className="font-medium">
            Recording #{rec.number} · {sound ? "sound" : "video"}
          </span>
          <span className="truncate text-muted-foreground">
            {[startedBy, formatDateTime(rec.startedAt), tracksText(rec)].filter(Boolean).join(" · ")}
          </span>
        </span>
        <Button
          variant="ghost"
          size="icon-xs"
          title={sound ? "Download the sound (AAC, MP4)" : "Download the video (H.264, MP4)"}
          aria-label={sound ? "Download the sound" : "Download the video"}
          nativeButton={false}
          render={<a href={url} download={recordingFileName(rec)} />}
        >
          <DownloadIcon />
        </Button>
        {!sound && (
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
        )}
        <Button variant="ghost" size="icon-xs" title="Close the recording" aria-label="Close the recording" onClick={onClose}>
          <XIcon />
        </Button>
      </div>
      {sound ? (
        <SoundPlayer rec={rec} url={url} />
      ) : (
        <VideoPlayer rec={rec} url={url} />
      )}
    </div>
  )
}

/** A picture: the browser's own video player. */
function VideoPlayer({ rec, url }: { rec: Recording; url: string }) {
  const videoRef = useRef<HTMLVideoElement>(null)
  usePlayback(videoRef, url)
  return (
    <div className="flex min-h-0 flex-1 items-center justify-center bg-black">
      <video ref={videoRef} controls preload="metadata" aria-label={`Recording #${rec.number} of the stream`} className="max-h-full max-w-full" />
    </div>
  )
}

/** The picture's stretch around what plays, s: decoded from before its left edge to past its right. */
const BEHIND_S = 5.3
const AHEAD_S = 5.3
/** How much more it decodes at a time, once what is decoded nears the right edge, s. */
const STEP_S = 0.6

/** Sound alone: the browser's audio player, and the picture of what plays (its middle), the 5 seconds before and after. */
function SoundPlayer({ rec, url }: { rec: Recording; url: string }) {
  const audioRef = useRef<HTMLAudioElement>(null)
  usePlayback(audioRef, url)
  // The picture's scope, in the file's time (ms): made again at each seek, at the sound's rate.
  const [scope, setScope] = useState(() => new AudioScope(48000))
  // Why it has no picture, when it has none.
  const [note, setNote] = useState<string | null>(null)
  const cursorAt = useCallback(() => {
    const el = audioRef.current
    return el ? el.currentTime * 1000 : null
  }, [])

  useEffect(() => {
    const el = audioRef.current
    if (!el) return
    const ac = new AbortController()
    let reader: Mp4AudioReader | null = null
    let timer: ReturnType<typeof setInterval> | undefined
    void (async () => {
      let audio: Mp4Audio
      try {
        audio = await loadMp4Audio(url, ac.signal)
      } catch (err) {
        if (!ac.signal.aborted) setNote(`No picture: ${err instanceof Error ? err.message : "its index could not be read"}`)
        return
      }
      if (!(await Mp4AudioReader.supported(audio))) {
        if (!ac.signal.aborted) setNote("No picture: this browser cannot decode its sound (AAC) itself")
        return
      }
      if (ac.signal.aborted) return
      // What the reader decoded goes to the scope of the stretch it was decoding for.
      let current = new AudioScope(audio.sampleRate)
      const r = new Mp4AudioReader(url, audio, (channels, ms, span) => current.push(channels, ms, span))
      reader = r
      // Decoded up to (s), and where the stretch started; null before any.
      let until: number | null = null
      let busy = false
      const restart = (pos: number) => {
        current = new AudioScope(audio.sampleRate)
        setScope(current)
        until = Math.max(audio.times[0], pos - BEHIND_S)
      }
      // Keeps the decoded stretch around what plays: a step further as it nears the right edge; from the start again
      // after a seek (what plays before it, or past what is decoded).
      const keep = async () => {
        if (busy || ac.signal.aborted) return
        const pos = el.currentTime
        if (until === null || pos > until || pos < until - BEHIND_S - AHEAD_S - STEP_S * 2) restart(pos)
        if (until! >= pos + AHEAD_S) return
        busy = true
        const from = frameAt(audio, until!)
        const to = frameAt(audio, pos + AHEAD_S + STEP_S)
        const scopeNow = current
        try {
          await r.decode(from, to, ac.signal)
          if (scopeNow === current && to > from) until = audio.times[to - 1] + audio.durations[to - 1]
          else if (to <= from) until = pos + AHEAD_S + STEP_S
        } catch {
          // A fetch that failed: tried again at the next tick.
        } finally {
          busy = false
        }
        // A seek while it decoded: its next tick starts over.
      }
      const onSeeking = () => {
        until = null
      }
      el.addEventListener("seeking", onSeeking)
      ac.signal.addEventListener("abort", () => el.removeEventListener("seeking", onSeeking))
      restart(el.currentTime)
      void keep()
      timer = setInterval(() => void keep(), 150)
    })()
    return () => {
      ac.abort()
      clearInterval(timer)
      reader?.close()
    }
  }, [url])

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-auto bg-muted/20 p-3">
      <audio ref={audioRef} controls preload="metadata" className="w-full" aria-label={`Recording #${rec.number}: its sound`} />
      <AudioScopeView
        scope={scope}
        label={`Recording #${rec.number}`}
        cursorAt={cursorAt}
        header={note && <span className="truncate px-1 text-amber-700 dark:text-amber-400">{note}</span>}
      />
    </div>
  )
}
