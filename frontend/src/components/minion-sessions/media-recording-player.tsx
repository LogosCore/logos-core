import { useRef, useState } from "react"
import { ArrowLeftIcon, DownloadIcon, ExpandIcon, ShrinkIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useFullscreen } from "@/hooks/use-fullscreen"
import { formatDateTime } from "@/lib/date-format"
import { RecordingSpeedControl } from "./recording-speed-control"
import { RECORDING_SPEEDS, isSoundOnly, recordingFileName, tracksText, type Recording } from "./recording-values"
import { SoundRecordingPlayer } from "./sound-recording-player"
import { usePlayback, useRecordingSpeedKeys } from "./use-playback"

// A media stream's recording, once core encoded it (docs: media_stream,
// The recording): one MP4, played by the browser's own player as core
// serves it (in ranges, to seek in). A picture plays as a video; sound
// alone in a player made to go through it (sound-recording-player.tsx: its
// audio map, the waveform, its loud parts).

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
  const [speed, setSpeed] = useState<number>(1)
  const url = `${API_URL}${rec.path}`
  useRecordingSpeedKeys(rootRef, sound ? [] : RECORDING_SPEEDS, speed, setSpeed)
  return (
    <div ref={rootRef} className="flex min-h-0 flex-1 flex-col overflow-hidden bg-background">
      <div className="flex min-h-8 flex-wrap items-center gap-1 border-b px-3 py-1.5 text-xs">
        <Button variant="ghost" size="xs" title="Back to recordings" aria-label="Back to recordings" onClick={onClose}>
          <ArrowLeftIcon />
          Back
        </Button>
        <span className="flex min-w-0 flex-1 items-baseline gap-1.5">
          <span className="font-medium">
            Recording #{rec.number} · {sound ? "sound" : "video"}
          </span>
          <span className="truncate text-muted-foreground">
            {[startedBy, formatDateTime(rec.startedAt), tracksText(rec)].filter(Boolean).join(" · ")}
          </span>
        </span>
        {!sound && <RecordingSpeedControl speed={speed} speeds={RECORDING_SPEEDS} onSpeedChange={setSpeed} />}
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
      </div>
      {sound ? (
        <SoundRecordingPlayer rec={rec} url={url} />
      ) : (
        <VideoPlayer rec={rec} url={url} speed={speed} onSpeedChange={setSpeed} />
      )}
    </div>
  )
}

/** A picture: the browser's own video player. */
function VideoPlayer({
  rec,
  url,
  speed,
  onSpeedChange,
}: {
  rec: Recording
  url: string
  speed: number
  onSpeedChange: (speed: number) => void
}) {
  const videoRef = useRef<HTMLVideoElement>(null)
  usePlayback(videoRef, url, speed)
  return (
    <div className="flex min-h-0 flex-1 items-center justify-center bg-black">
      <video
        ref={videoRef}
        controls
        preload="metadata"
        aria-label={`Recording #${rec.number} of the stream`}
        className="max-h-full max-w-full"
        onRateChange={(e) => onSpeedChange(e.currentTarget.playbackRate)}
      />
    </div>
  )
}
