import { useEffect, useMemo, useRef, useState, type ReactNode, type RefObject } from "react"
import {
  ArrowDownIcon,
  CaptionsIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  CircleIcon,
  CopyIcon,
  ExpandIcon,
  EyeIcon,
  EyeOffIcon,
  RadioIcon,
  ScissorsIcon,
  SearchIcon,
  ShrinkIcon,
  Trash2Icon,
  Volume2Icon,
  VolumeXIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { useCutMediaRecording } from "@/graphql/hooks/minion-tasks"
import { useFullscreen } from "@/hooks/use-fullscreen"
import { formatClock } from "./recording-values"
import { AudioScope } from "./audio-scope"
import { AudioScopeView } from "./audio-scope-view"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import {
  canPlay,
  h264Codec,
  mediaURL,
  SoundQueue,
  pcmChannels,
  readFrame,
  singleTrackHeading,
  trackText,
  type MediaFrame,
  type MediaStats,
  type MediaTrack,
  type MediaTranscriptEvent,
} from "./media-stream"

// A media stream task's player (docs: contracts/task-results-and-actions.md,
// media_stream): live while the task runs, over core's socket. Each video
// track draws on a canvas as its frames come (MJPEG as pictures, H.264 and
// VP8 through WebCodecs); each audio track plays through Web Audio (PCM as
// it is, Opus through WebCodecs), queued just ahead of now, so a burst from
// a link that polls plays at once rather than lagging, and shows as a
// level and a waveform (audio-scope), muted or not. Sound
// starts muted: the browser plays none before a click. Once the stream ended its
// recording is in the Recordings tab.

const CLOSE_NO_STREAM = 4000

type Phase = "connecting" | "waiting" | "live" | "ended" | "lost"

interface MediaTask {
  id: string
  state: string
}

const RUNNING = new Set(["QUEUED", "SENT", "RUNNING", "SCHEDULED", "AWAITING_APPROVAL"])

const PHASE_TEXT: Record<Phase, string> = {
  connecting: "connecting",
  waiting: "waiting for its tracks",
  live: "live",
  ended: "ended",
  lost: "reconnecting",
}

/** A track's player: what it does with each frame, and its end. */
interface TrackPlayer {
  frame(f: MediaFrame, muted: boolean): void
  close(): void
}

/** The tracks' players, by track id: each track's component adds and takes away its own. */
type Players = Map<number, TrackPlayer>

/** canCut: the viewer may cut its recording (an operator). */
export function MediaStreamView({ task, onRecordings, canCut }: { task: MediaTask; onRecordings?: () => void; canCut?: boolean }) {
  const running = RUNNING.has(task.state)
  const cut = useCutMediaRecording()
  const [phase, setPhase] = useState<Phase>("connecting")
  const [head, setHead] = useState<{ title?: string; tracks: MediaTrack[]; transcribing?: boolean } | null>(null)
  const [stats, setStats] = useState<MediaStats | null>(null)
  const [transcripts, setTranscripts] = useState<{ id: number; track: number; ts: number; text: string }[]>([])
  const [speaking, setSpeaking] = useState(false)
  const [showTranscript, setShowTranscript] = useState(true)
  const [hidden, setHidden] = useState<ReadonlySet<number>>(() => new Set())
  const [muted, setMuted] = useState(true)
  const [players] = useState<Players>(() => new Map())
  const nextTranscriptId = useRef(1)
  const audio = useRef<AudioContext | null>(null)
  const singleStage = useRef<HTMLDivElement>(null)
  const singleFullscreen = useFullscreen(singleStage)
  const mutedRef = useRef(muted)
  useEffect(() => {
    mutedRef.current = muted
  }, [muted])

  useEffect(() => {
    if (!running) return
    let ws: WebSocket | null = null
    let retry: ReturnType<typeof setTimeout> | undefined
    let stopped = false
    const connect = () => {
      ws = new WebSocket(mediaURL(task.id))
      ws.binaryType = "arraybuffer"
      ws.onmessage = (e) => {
        if (typeof e.data === "string") {
          const msg = JSON.parse(e.data) as {
            tracks?: MediaTrack[]
            title?: string
            transcribing?: boolean
            stats?: MediaStats
            transcript?: MediaTranscriptEvent
            end?: string
          }
          if (msg.tracks) {
            setHead({ title: msg.title, tracks: msg.tracks, transcribing: msg.transcribing })
            setTranscripts([])
            setSpeaking(false)
            setPhase("live")
          } else if (msg.stats) {
            setStats(msg.stats)
          } else if (msg.transcript) {
            const tr = msg.transcript
            if (typeof tr.speech === "boolean") setSpeaking(tr.speech)
            if (tr.text) {
              const id = nextTranscriptId.current++
              setTranscripts((prev) => [...prev.slice(-199), { id, track: tr.track, ts: tr.ts, text: tr.text! }])
            }
          } else if (msg.end) {
            setSpeaking(false)
            setPhase("ended")
          }
          return
        }
        const f = readFrame(e.data as ArrayBuffer)
        if (f) players.get(f.track)?.frame(f, mutedRef.current)
      }
      ws.onclose = (e) => {
        if (stopped) return
        if (e.code === CLOSE_NO_STREAM) {
          // Its tracks have not come yet: look again in a moment.
          setPhase("waiting")
          retry = setTimeout(connect, 3000)
        } else if (e.code !== 1000) {
          setPhase((p) => (p === "ended" ? p : "lost"))
          retry = setTimeout(connect, 5000)
        }
      }
    }
    connect()
    return () => {
      stopped = true
      clearTimeout(retry)
      ws?.close()
    }
  }, [task.id, running, players])

  useEffect(() => {
    const ctx = audio
    return () => {
      for (const p of players.values()) p.close()
      players.clear()
      void ctx.current?.close()
    }
  }, [players])

  const tracks = head?.tracks ?? []
  const single = tracks.length === 1 ? tracks[0] : null
  const singleHeading = single ? singleTrackHeading(head?.title, single) : null
  const singleAudio = single?.kind === "audio"
  const audios = tracks.filter((t) => t.kind === "audio")
  /** Turns a track off (its card folds to its details; nothing of it plays) or on again. */
  const toggle = (id: number) =>
    setHidden((h) => {
      const next = new Set(h)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  const toggleSound = () => {
    if (muted) void audioOf(audio).resume()
    setMuted(!muted)
  }
  const phaseBadge = (
    <span
      className={cn(
        "inline-flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5",
        phase === "live" ? "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400" : "bg-muted text-muted-foreground",
      )}
    >
      <RadioIcon className="size-3" />
      {PHASE_TEXT[phase]}
    </span>
  )
  const streamStats = stats && phase === "live" && (
    <span
      className="shrink-0 text-muted-foreground tabular-nums"
      title="How late the newest frame came; what core takes a second; frames dropped by the minion and by core"
    >
      {stats.lagMs > 0 ? `${(stats.lagMs / 1000).toFixed(1)} s behind · ` : ""}
      {formatBytes(stats.bytesPerSecond)}/s
      {stats.droppedByMinion + stats.droppedByCore > 0 && ` · dropped ${stats.droppedByMinion} by the minion, ${stats.droppedByCore} by core`}
    </span>
  )
  const recordingControl = stats?.recording && phase === "live" ? (
    <span className="inline-flex items-center gap-2 text-muted-foreground tabular-nums">
      <span className="inline-flex items-center gap-1.5" title="The recording core keeps of it now, and how long it has run">
        <CircleIcon className="size-2 fill-current" />
        recording #{stats.recording} · {formatClock(stats.recordingMs ?? 0)}
      </span>
      {canCut && (
        <Button
          variant="ghost"
          size="xs"
          disabled={cut.isPending}
          title={`End recording #${stats.recording} here, a recording of its own, and record on in #${stats.recording + 1}`}
          onClick={() =>
            cut.mutate(task.id, {
              onError: (err) => toast.error(`The recording was not cut: ${err instanceof Error ? err.message : String(err)}`),
            })
          }
        >
          <ScissorsIcon />
          Cut
        </Button>
      )}
    </span>
  ) : null
  const soundControl = audios.length > 0 && (
    <Button variant={muted ? "outline" : "secondary"} size="xs" onClick={toggleSound} title={muted ? "Play the sound" : "Mute"}>
      {muted ? <VolumeXIcon /> : <Volume2Icon />}
      {muted ? "Sound off" : "Sound on"}
    </Button>
  )
  const transcribing = Boolean(head?.transcribing)
  const transcriptControl = transcribing && (
    <Button
      variant={showTranscript ? "secondary" : "outline"}
      size="xs"
      onClick={() => setShowTranscript((v) => !v)}
      title={showTranscript ? "Hide live transcript" : "Show live transcript"}
    >
      <CaptionsIcon />
      Transcript
    </Button>
  )

  if (!running && phase !== "ended") {
    return (
      <div className="m-3 flex flex-col items-start gap-2 text-sm text-muted-foreground">
        <p>The stream ended.</p>
        {onRecordings && (
          <Button variant="outline" size="sm" onClick={onRecordings}>
            Recordings
          </Button>
        )}
      </div>
    )
  }
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {singleAudio ? (
        <div className="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b bg-background px-4 py-2.5 text-xs">
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              <span className="max-w-72 truncate text-sm font-semibold tracking-tight">{singleHeading?.title}</span>
              {phaseBadge}
            </div>
            <div className="flex min-w-0 flex-wrap items-center gap-x-2 text-[11px] text-muted-foreground">
              {singleHeading?.detail && <span className="max-w-[28rem] truncate">{singleHeading.detail}</span>}
              {stats && phase === "live" && (
                <span className="tabular-nums">
                  · {formatBytes(stats.bytesPerSecond)}/s
                  {stats.lagMs > 100 ? ` · ${(stats.lagMs / 1000).toFixed(1)}s lag` : ""}
                  {stats.droppedByMinion + stats.droppedByCore > 0
                    ? ` · ${stats.droppedByMinion + stats.droppedByCore} dropped`
                    : ""}
                </span>
              )}
            </div>
          </div>
          <span className="flex-1" />
          <div className="flex items-center gap-3">
            {stats?.recording && phase === "live" ? (
              <span className="inline-flex items-center gap-2 text-xs text-muted-foreground tabular-nums">
                <span className="inline-flex items-center gap-1.5">
                  <CircleIcon className="size-2 fill-red-500 text-red-500" />
                  REC #{stats.recording} · {formatClock(stats.recordingMs ?? 0)}
                </span>
                {canCut && (
                  <Button
                    variant="ghost"
                    size="xs"
                    disabled={cut.isPending}
                    title={`End recording #${stats.recording} here and start #${stats.recording + 1}`}
                    onClick={() =>
                      cut.mutate(task.id, {
                        onError: (err) => toast.error(`The recording was not cut: ${err instanceof Error ? err.message : String(err)}`),
                      })
                    }
                  >
                    <ScissorsIcon className="size-3" />
                    Cut
                  </Button>
                )}
              </span>
            ) : null}
            {soundControl}
            {transcriptControl}
          </div>
        </div>
      ) : (
        <div className="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 border-b px-3 py-1 text-xs">
          {singleHeading ? (
            <>
              <span className="max-w-80 truncate font-medium">{singleHeading.title}</span>
              {singleHeading.detail && <span className="max-w-80 truncate text-muted-foreground">{singleHeading.detail}</span>}
            </>
          ) : (
            head?.title && <span className="max-w-80 truncate font-medium">{head.title}</span>
          )}
          {phaseBadge}
          {streamStats}
          {recordingControl}
          <span className="flex-1" />
          {transcriptControl}
          {soundControl}
          {single?.kind === "video" && canPlay(single) && (
            <Button
              variant="ghost"
              size="icon-xs"
              title={singleFullscreen.full ? "Leave full screen" : "Full screen (a double-click on the picture too; Esc leaves it)"}
              aria-label={singleFullscreen.full ? "Leave full screen" : "Full screen"}
              aria-pressed={singleFullscreen.full}
              onClick={singleFullscreen.toggle}
            >
              {singleFullscreen.full ? <ShrinkIcon /> : <ExpandIcon />}
            </Button>
          )}
        </div>
      )}
      {single ? (
        single.kind === "video" ? (
          <VideoTrack
            key={single.id}
            track={single}
            hidden={false}
            players={players}
            fill
            externalStage={singleStage}
            externalFullscreen={singleFullscreen}
          />
        ) : (
          <div className="flex min-h-0 flex-1 flex-col">
            <AudioTrack
              key={single.id}
              track={single}
              hidden={false}
              muted={muted}
              players={players}
              audio={audio}
              compact
              speaking={speaking}
            />
            {transcribing && showTranscript && (
              <LiveTranscriptPanel
                lines={transcripts}
                speaking={speaking}
                ended={phase === "ended"}
                onClear={() => setTranscripts([])}
                fill
              />
            )}
          </div>
        )
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-auto bg-muted/20 p-3">
            {tracks.map((t) => {
              const header = <TrackHeader track={t} on={!hidden.has(t.id)} onToggle={() => toggle(t.id)} />
              return t.kind === "video" ? (
                <VideoTrack key={t.id} track={t} hidden={hidden.has(t.id)} players={players} header={header} />
              ) : (
                <AudioTrack key={t.id} track={t} hidden={hidden.has(t.id)} muted={muted} players={players} audio={audio} header={header} />
              )
            })}
          </div>
          {transcribing && showTranscript && (
            <LiveTranscriptPanel lines={transcripts} speaking={speaking} ended={phase === "ended"} />
          )}
        </div>
      )}
    </div>
  )
}

/** A track's card header, and its switch: its kind, label, codec and size or rate; on, the card shows it, off, this alone. */
function TrackHeader({ track, on, onToggle }: { track: MediaTrack; on: boolean; onToggle: () => void }) {
  const playable = canPlay(track)
  const Chevron = on && playable ? ChevronDownIcon : ChevronRightIcon
  return (
    <Button
      variant="ghost"
      size="xs"
      className={cn("-ml-1 min-w-0 justify-start font-medium", !(on && playable) && "text-muted-foreground")}
      disabled={!playable}
      aria-expanded={on && playable}
      title={playable ? (on ? "Turn it off: fold it, and play none of it" : "Turn it on") : "This browser cannot play its codec"}
      onClick={onToggle}
    >
      <Chevron />
      {track.kind === "video" ? on ? <EyeIcon /> : <EyeOffIcon /> : on ? <Volume2Icon /> : <VolumeXIcon />}
      <span className="truncate">{trackText(track)}</span>
      {!playable && <span className="font-normal"> · this browser cannot play it</span>}
    </Button>
  )
}

/** A track turned off (or one the browser cannot play): its card, folded to its header. */
function FoldedTrack({ header }: { header: ReactNode }) {
  return <div className="w-full rounded-md border bg-background p-1 text-xs">{header}</div>
}

/** The player's audio context, made at the first use (a click: the browser plays nothing before one). */
function audioOf(ref: RefObject<AudioContext | null>): AudioContext {
  ref.current ??= new AudioContext()
  return ref.current
}

/** The codec WebCodecs decodes a track's frames with, from a key frame: null when it does not say (an H.264 frame with no SPS). */
function webCodec(track: MediaTrack, key: MediaFrame): string | null {
  return track.codec === "vp8" ? "vp8" : h264Codec(key.payload)
}

function VideoTrack({
  track,
  hidden,
  players,
  header,
  fill = false,
  externalStage,
  externalFullscreen,
}: {
  track: MediaTrack
  hidden: boolean
  players: Players
  header?: ReactNode
  /** Fills the available pane directly without a card border (single-track stream). */
  fill?: boolean
  externalStage?: RefObject<HTMLDivElement | null>
  externalFullscreen?: { full: boolean; toggle: () => void }
}) {
  const canvas = useRef<HTMLCanvasElement>(null)
  // The picture's stage: what goes full screen (the picture fit to it, on black).
  const ownStage = useRef<HTMLDivElement>(null)
  const ownFullscreen = useFullscreen(ownStage)
  const stage = externalStage ?? ownStage
  const fullscreen = externalFullscreen ?? ownFullscreen
  const [error, setError] = useState<string | null>(null)
  useEffect(() => {
    const c = canvas.current
    if (!c || hidden || !canPlay(track)) return
    const ctx = c.getContext("2d")
    if (!ctx) return
    const draw = (img: CanvasImageSource, w: number, h: number) => {
      if (w && h && (c.width !== w || c.height !== h)) {
        c.width = w
        c.height = h
      }
      ctx.drawImage(img, 0, 0)
    }
    let player: TrackPlayer
    if (track.codec === "mjpeg") {
      // One picture decodes at a time: one that comes meanwhile waits, the
      // newest only.
      let busy = false
      let next: Uint8Array | null = null
      const show = (payload: Uint8Array) => {
        busy = true
        createImageBitmap(new Blob([payload as BlobPart], { type: "image/jpeg" }))
          .then((bmp) => {
            draw(bmp, bmp.width, bmp.height)
            bmp.close()
          })
          .catch(() => {})
          .finally(() => {
            busy = false
            if (next) {
              const n = next
              next = null
              show(n)
            }
          })
      }
      player = {
        frame: (f) => {
          if (busy) next = f.payload
          else show(f.payload)
        },
        close: () => {},
      }
    } else {
      let decoder: VideoDecoder | null = null
      const configure = (codec: string) => {
        decoder ??= new VideoDecoder({
          output: (frame) => {
            draw(frame, frame.displayWidth, frame.displayHeight)
            frame.close()
          },
          error: (e) => setError(e.message),
        })
        decoder.configure({ codec, optimizeForLatency: true })
      }
      player = {
        frame: (f) => {
          // From a key frame: at the start, after an error, and when it
          // fell behind (what waits goes).
          if (!decoder || decoder.state !== "configured" || decoder.decodeQueueSize > 30) {
            if (!f.key) return
            const codec = webCodec(track, f)
            if (!codec) return
            if (decoder && decoder.state === "configured") decoder.reset()
            if (decoder && decoder.state === "closed") decoder = null
            configure(codec)
          }
          try {
            decoder?.decode(new EncodedVideoChunk({ type: f.key ? "key" : "delta", timestamp: f.ts * 1000, data: f.payload }))
          } catch (e) {
            setError(e instanceof Error ? e.message : String(e))
          }
        },
        close: () => {
          if (decoder && decoder.state !== "closed") decoder.close()
        },
      }
    }
    players.set(track.id, player)
    return () => {
      player.close()
      players.delete(track.id)
    }
  }, [track, hidden, players])

  if (hidden || !canPlay(track)) {
    if (fill) {
      return (
        <div className="flex min-h-0 flex-1 items-center justify-center p-4 text-xs text-muted-foreground">
          This browser cannot play {track.codec}.
        </div>
      )
    }
    return <FoldedTrack header={header} />
  }
  if (fill) {
    return (
      <div
        ref={stage}
        className="group relative flex min-h-0 min-w-0 flex-1 items-center justify-center overflow-hidden bg-black"
        onDoubleClick={fullscreen.toggle}
      >
        <canvas
          ref={canvas}
          width={track.width || 640}
          height={track.height || 360}
          className="absolute inset-0 block h-full w-full bg-black object-contain"
          aria-label={track.label || "video"}
        />
        {error && (
          <div className="pointer-events-none absolute top-2 right-10 left-2 truncate rounded bg-black/70 px-2 py-1 text-xs text-red-400">
            {error}
          </div>
        )}
        {fullscreen.full && (
          <Button
            variant="secondary"
            size="icon-sm"
            className="absolute top-3 right-3 opacity-0 transition-opacity group-hover:opacity-80"
            title="Leave full screen (Esc)"
            aria-label="Leave full screen"
            onClick={fullscreen.toggle}
          >
            <ShrinkIcon />
          </Button>
        )}
      </div>
    )
  }
  return (
    <figure className="flex w-full flex-col gap-1.5 rounded-md border bg-background p-1 pb-2 text-xs">
      <figcaption className="flex min-w-0 items-center gap-2 pr-1">
        {header}
        {error && <span className="min-w-0 truncate text-red-600 dark:text-red-400">{error}</span>}
        <span className="flex-1" />
        <Button
          variant="ghost"
          size="icon-xs"
          title="Full screen (a double-click on the picture too; Esc leaves it)"
          aria-label="Full screen"
          onClick={fullscreen.toggle}
        >
          <ExpandIcon />
        </Button>
      </figcaption>
      <div
        ref={stage}
        className={cn("group relative mx-1 self-start", fullscreen.full && "m-0 flex h-full w-full items-center justify-center bg-black")}
        onDoubleClick={fullscreen.toggle}
      >
        <canvas
          ref={canvas}
          width={track.width || 640}
          height={track.height || 360}
          className={cn(
            "block bg-black object-contain",
            // Full screen: as big as the screen lets it, its proportions kept (a smaller stream scaled up).
            fullscreen.full ? "h-full w-full" : "max-h-[70vh] max-w-full rounded-sm",
          )}
          aria-label={track.label || "video"}
        />
        {fullscreen.full && (
          <Button
            variant="secondary"
            size="icon-sm"
            className="absolute top-3 right-3 opacity-0 transition-opacity group-hover:opacity-80"
            title="Leave full screen (Esc)"
            aria-label="Leave full screen"
            onClick={fullscreen.toggle}
          >
            <ShrinkIcon />
          </Button>
        )}
      </div>
    </figure>
  )
}

function AudioTrack({
  track,
  hidden,
  muted,
  players,
  audio,
  header,
  fill = false,
  compact = false,
  speaking = false,
}: {
  track: MediaTrack
  hidden: boolean
  /** The view's Sound off: what is queued stops at once. */
  muted: boolean
  players: Players
  audio: RefObject<AudioContext | null>
  header?: ReactNode
  /** Fills the available pane directly without a card border (single-track stream). */
  fill?: boolean
  compact?: boolean
  speaking?: boolean
}) {
  // Opus decodes at 48 kHz whatever it says.
  const rate = track.codec === "pcm_s16le" ? (track.rate ?? 48000) : 48000
  const scope = useMemo(() => new AudioScope(rate), [rate])
  // Its sound as queued, and whether it plays: with the sound on, the picture's now is what is heard (made once, so
  // the picture's loop keeps going across renders).
  const [sound] = useState(() => {
    const s = {
      queue: new SoundQueue(),
      playing: false,
      heard: (): number | null => {
        const ctx = audio.current
        if (!s.playing || !ctx || ctx.state !== "running") return null
        return s.queue.heard(ctx.currentTime - (ctx.outputLatency || ctx.baseLatency || 0))
      },
      /** Whether it plays now: turned off, what is queued stops. */
      plays: (on: boolean) => {
        if (!on) s.queue.stop()
        s.playing = on
      },
    }
    return s
  })
  useEffect(() => {
    if (muted) sound.plays(false)
  }, [muted, sound])
  useEffect(() => {
    if (hidden || !canPlay(track)) return
    const channels = Math.max(track.channels ?? 1, 1)
    const play = (data: Float32Array[], rate: number, ts: number) => {
      const ctx = audioOf(audio)
      if (ctx.state !== "running" || data[0].length === 0) return
      const buf = ctx.createBuffer(data.length, data[0].length, rate)
      data.forEach((d, c) => buf.copyToChannel(d as Float32Array<ArrayBuffer>, c))
      const src = ctx.createBufferSource()
      src.buffer = buf
      src.connect(ctx.destination)
      src.start(sound.queue.place(ctx.currentTime, buf.duration, ts, () => src.stop()))
      // Once over, it needs no stopping.
      src.onended = () => src.disconnect()
    }
    const playsNow = (muted: boolean) => {
      if (sound.playing === muted) sound.plays(!muted)
    }
    let player: TrackPlayer
    if (track.codec === "pcm_s16le") {
      player = {
        frame: (f, muted) => {
          const data = pcmChannels(f.payload, channels)
          scope.push(data, f.ts)
          playsNow(muted)
          if (!muted) play(data, rate, f.ts)
        },
        close: () => {},
      }
    } else {
      let decoder: AudioDecoder | null = null
      let muted = true
      player = {
        frame: (f, m) => {
          muted = m
          playsNow(m)
          if (!decoder) {
            decoder = new AudioDecoder({
              output: (d) => {
                const out = Array.from({ length: d.numberOfChannels }, (_, c) => {
                  const a = new Float32Array(d.numberOfFrames)
                  d.copyTo(a, { planeIndex: c, format: "f32-planar" })
                  return a
                })
                scope.push(out, d.timestamp / 1000)
                if (!muted) play(out, d.sampleRate, d.timestamp / 1000)
                d.close()
              },
              error: () => {},
            })
            decoder.configure({ codec: "opus", sampleRate: 48000, numberOfChannels: channels })
          }
          if (decoder.state === "configured") decoder.decode(new EncodedAudioChunk({ type: "key", timestamp: f.ts * 1000, data: f.payload }))
        },
        close: () => {
          if (decoder && decoder.state !== "closed") decoder.close()
        },
      }
    }
    players.set(track.id, player)
    return () => {
      player.close()
      players.delete(track.id)
      sound.plays(false)
    }
  }, [track, hidden, players, audio, scope, rate, sound])
  if (hidden || !canPlay(track)) {
    if (fill) {
      return (
        <div className="flex min-h-0 flex-1 items-center justify-center p-4 text-xs text-muted-foreground">
          This browser cannot play {track.codec}.
        </div>
      )
    }
    return <FoldedTrack header={header} />
  }
  return <AudioScopeView scope={scope} label={track.label || "Audio"} header={header} edgeAt={sound.heard} fill={fill} compact={compact} speaking={speaking} />
}

interface TranscriptLine {
  id: number
  track: number
  ts: number
  text: string
}

function highlightMatch(text: string, query: string): ReactNode {
  const q = query.trim()
  if (!q) return text
  const lower = text.toLowerCase()
  const needle = q.toLowerCase()
  const parts: ReactNode[] = []
  let from = 0
  let idx = lower.indexOf(needle, from)
  while (idx !== -1) {
    if (idx > from) parts.push(text.slice(from, idx))
    parts.push(
      <mark key={idx} className="rounded-xs bg-amber-300/60 px-0.5 text-foreground dark:bg-amber-500/35">
        {text.slice(idx, idx + q.length)}
      </mark>,
    )
    from = idx + q.length
    idx = lower.indexOf(needle, from)
  }
  if (from < text.length) parts.push(text.slice(from))
  return parts
}

/** Live speech-to-text workspace pushed from core's realtime transcriber. */
function LiveTranscriptPanel({
  lines,
  speaking,
  ended,
  onClear,
  fill = false,
}: {
  lines: TranscriptLine[]
  speaking: boolean
  ended: boolean
  onClear?: () => void
  fill?: boolean
}) {
  const [filter, setFilter] = useState("")
  const [pinned, setPinned] = useState(true)
  const listRef = useRef<HTMLDivElement>(null)
  const visible = useMemo(() => {
    const q = filter.trim().toLowerCase()
    return q ? lines.filter((l) => l.text.toLowerCase().includes(q)) : lines
  }, [lines, filter])

  useEffect(() => {
    const el = listRef.current
    if (!el || !pinned || filter.trim()) return
    el.scrollTop = el.scrollHeight
  }, [visible.length, speaking, pinned, filter])

  const onScroll = () => {
    const el = listRef.current
    if (!el) return
    const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 36
    setPinned(atBottom)
  }

  const jumpToLatest = () => {
    const el = listRef.current
    if (!el) return
    el.scrollTop = el.scrollHeight
    setPinned(true)
  }

  const copyAll = () => {
    const text = visible.map((l) => `[${formatClock(l.ts)}] ${l.text}`).join("\n")
    void navigator.clipboard.writeText(text).then(
      () => toast.success("Transcript copied"),
      () => toast.error("Failed to copy transcript"),
    )
  }

  return (
    <div className={cn("relative flex min-h-0 flex-col bg-background text-xs", fill ? "flex-1" : "max-h-60 min-h-36 shrink-0 border-t")}>
      <div className="flex flex-wrap items-center gap-2 border-b bg-muted/10 px-4 py-2">
        <CaptionsIcon className="size-3.5 text-muted-foreground" />
        <span className="font-medium">Live transcript</span>
        {lines.length > 0 && (
          <span className="rounded-full bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground tabular-nums">
            {visible.length === lines.length ? `${lines.length}` : `${visible.length} / ${lines.length}`}
          </span>
        )}
        {!ended && (
          <span
            className={cn(
              "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px]",
              speaking
                ? "bg-emerald-500/10 font-medium text-emerald-700 dark:text-emerald-400"
                : "text-muted-foreground",
            )}
          >
            <span className={cn("size-1.5 rounded-full", speaking ? "animate-pulse bg-emerald-500" : "bg-muted-foreground/40")} />
            {speaking ? "Speaking…" : "Listening"}
          </span>
        )}
        <span className="flex-1" />
        <div className="relative">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-3 -translate-y-1/2 text-muted-foreground" />
          <input
            type="search"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            placeholder="Filter transcript…"
            className="h-7 w-48 rounded-md border bg-background pr-2 pl-7 text-xs outline-none focus:border-ring"
          />
        </div>
        <Button variant="ghost" size="xs" disabled={visible.length === 0} onClick={copyAll} title="Copy transcript">
          <CopyIcon className="size-3" />
          Copy
        </Button>
        {onClear && (
          <Button variant="ghost" size="xs" disabled={lines.length === 0} onClick={onClear} title="Clear transcript view">
            <Trash2Icon className="size-3" />
            Clear
          </Button>
        )}
      </div>

      <div ref={listRef} onScroll={onScroll} className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
        {visible.length === 0 ? (
          <div className="flex h-full min-h-24 flex-col items-center justify-center gap-1.5 text-center text-muted-foreground">
            <CaptionsIcon className="size-5 opacity-40" />
            <p className="text-sm">
              {lines.length === 0
                ? ended
                  ? "No speech was detected in this stream."
                  : speaking
                    ? "Speech detected — transcribing…"
                    : "Listening for speech…"
                : "No lines match your filter."}
            </p>
          </div>
        ) : (
          <div className="mx-auto flex max-w-4xl flex-col gap-1">
            {visible.map((l) => (
              <div key={l.id} className="group flex items-baseline gap-3 rounded-md px-2 py-1.5 transition-colors hover:bg-muted/40">
                <span className="w-12 shrink-0 font-mono text-[11px] text-muted-foreground tabular-nums">{formatClock(l.ts)}</span>
                <p className="min-w-0 flex-1 break-words text-sm leading-relaxed text-foreground">{highlightMatch(l.text, filter)}</p>
              </div>
            ))}
            {!ended && speaking && (
              <div className="flex items-center gap-3 px-2 py-1.5 text-muted-foreground">
                <span className="w-12 shrink-0 font-mono text-[11px] tabular-nums">now</span>
                <span className="inline-flex items-center gap-1.5 text-xs text-emerald-700 dark:text-emerald-400">
                  <span className="size-1.5 animate-pulse rounded-full bg-current" />
                  Transcribing speech…
                </span>
              </div>
            )}
          </div>
        )}
      </div>

      {!pinned && visible.length > 0 && !filter.trim() && (
        <Button
          variant="secondary"
          size="xs"
          onClick={jumpToLatest}
          className="absolute right-4 bottom-3 shadow-md"
        >
          <ArrowDownIcon className="size-3" />
          Jump to latest
        </Button>
      )}
    </div>
  )
}
