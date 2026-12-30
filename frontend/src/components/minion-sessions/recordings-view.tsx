import { Suspense, lazy, useEffect, useState, type ReactNode } from "react"
import { DownloadIcon, FileTextIcon, FilmIcon, Loader2Icon, PlayIcon, Trash2Icon } from "lucide-react"
import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteRecording, useMinionDesktopSettings, useRecordings } from "@/graphql/hooks/minion-tasks"
import { useNow } from "@/hooks/use-now"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { downloadTranscript } from "./cast-file"
import { desktopName } from "./desktop-values"
import { LazyRecordingPlayer } from "./lazy-recording-player"
import { LazyTerminalRecordingPlayer } from "./lazy-terminal-recording-player"
import { preloadRecordingPlayer } from "./recording-code"
import {
  RECORDING,
  downloadable,
  fileSize,
  formatClock,
  isCleaned,
  isMediaRecording,
  isSoundOnly,
  isTerminalRecording,
  isVideo,
  openedBy,
  playable,
  recordingFileName,
  tracksText,
  recordingState,
  settingsSummary,
  videoNote,
  type Recording,
} from "./recording-values"

// A desktop recording made a video: the browser's own player, a chunk of
// its own (its keys are read with Guacamole's interpreter).
const VideoRecordingPlayer = lazy(() => import("./video-recording-player"))
// A media stream's, encoded: its own chunk too (its picture of the sound).
const MediaRecordingPlayer = lazy(() => import("./media-recording-player"))
import { preloadTerminalRecordingPlayer } from "./terminal-recording-code"
import { FRONT_TERMINAL, type Tone } from "./tunnel-values"
import { FINISHED } from "./task-actions"
import { issuerOf } from "./task-issuer"
import { RecordingPreviewCell, AudioRowBackground } from "./recording-preview-cell"

import { ErrorBanner } from "@/components/ui/error-banner"
// A task's or a whole machine's recordings (docs:
// contracts/tunnel-fronts.md, Recordings): desktops, terminal sessions and
// media streams, the latest first, read a page at a time from core, and
// again as one starts, ends or is deleted (the task's live updates). One
// plays in place of the list, with a back control; its
// file downloads (Guacamole's format, or an asciicast), and a terminal's
// output as text; an operator
// deletes one that ended. They stay after the task ends, until the
// operation is deleted, or a retention cleanup takes their files (docs:
// Storage, Retention cleanups): listed still, marked cleaned up.

const API_URL = import.meta.env.VITE_API_URL as string

const TONE: Record<Tone, string> = {
  pending: "text-amber-600 dark:text-amber-400",
  good: "text-emerald-600 dark:text-emerald-400",
  muted: "text-muted-foreground",
  bad: "text-red-600 dark:text-red-400",
}

const GRID_COLS =
  "grid-cols-[3rem_minmax(10rem,2.2fr)_11.5rem_4.5rem_5rem_minmax(6.5rem,0.9fr)_6.25rem]"
const GRID_COLS_PREVIEW =
  "grid-cols-[8rem_3rem_minmax(10rem,2.2fr)_11.5rem_4.5rem_5rem_minmax(6.5rem,0.9fr)_6.25rem]"
const GRID_COLS_MIXED =
  "grid-cols-[8rem_4.75rem_minmax(8.5rem,1.1fr)_minmax(11rem,2fr)_11.5rem_4.5rem_5rem_minmax(6.5rem,0.85fr)_6.25rem]"

type Task = MinionTaskFieldsFragment

export function RecordingsView({ task: t, canDelete }: { task: Task; canDelete: boolean }) {
  const q = useRecordings(t.id, String(t.rev))
  const recordings = q.data?.pages.flatMap((p) => p.recordings.recordings) ?? []
  const front = t.tunnel?.front ?? ""
  const terminal = front === FRONT_TERMINAL
  const media = t.result === "media_stream"
  const ended = FINISHED.has(t.state) || Boolean(t.cancelRequestedAt)
  // Audio-only streams draw their track visualization across each row's background
  // instead of taking a 16:9 thumbnail column.
  const showPreview = !terminal && (!media || recordings.some((r) => !isSoundOnly(r)))
  const startedBy = issuerOf(t)
  return (
    <RecordingBrowser
      recordings={recordings}
      isLoading={q.isLoading}
      error={q.error?.message ?? null}
      isFetchingNextPage={q.isFetchingNextPage}
      hasNextPage={q.hasNextPage}
      fetchNextPage={() => void q.fetchNextPage()}
      canDelete={canDelete}
      startedBy={() => startedBy}
      showPreview={showPreview}
      whoLabel={media ? "Started by" : "Opened by"}
      settingsFront={front}
      preloadTerminal={terminal}
      header={
        !media ? (
          <p className="shrink-0 text-xs text-muted-foreground">
            {terminal ? (
              <>
                Each terminal session is recorded, here or on the raw port: what the process wrote, what was typed (a password typed at a
                prompt too), and the terminal&apos;s sizes. They stay until the operation is deleted, or an admin&apos;s retention cleanup
                takes those that ended long ago: marking the task important keeps them.
              </>
            ) : (
              <>
                Each {desktopName(front)} desktop opened here is recorded: what it showed, the mouse, and the keys typed in it (none for a
                view-only one). A client of your own on the port is not. They stay until the operation is deleted, or an admin&apos;s
                retention cleanup takes those that ended long ago: marking the task important keeps them.
              </>
            )}
          </p>
        ) : undefined
      }
      emptyState={
        <>
          <FilmIcon className="size-8 opacity-50" />
          <p className="text-sm">{ended ? "No recordings." : "No recording yet."}</p>
          {!media && !ended && (
            <p className="max-w-md text-center text-xs">
              {terminal
                ? "Open a terminal (on the Terminal tab, or with a client of the raw port): each session is recorded as it goes, and plays here once it ended."
                : `Open the desktop (Open desktop, on the ${desktopName(front)} tab): each one opened is recorded as it goes, and plays here once it ended.`}
            </p>
          )}
        </>
      }
    />
  )
}

export function RecordingBrowser({
  recordings,
  isLoading,
  error,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  canDelete,
  startedBy,
  origin,
  showPreview,
  showType = false,
  whoLabel = "Opened by",
  settingsFront,
  preloadTerminal = false,
  header,
  emptyState,
}: {
  recordings: Recording[]
  isLoading: boolean
  error: string | null
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  canDelete: boolean
  startedBy: (recording: Recording) => string
  origin?: (recording: Recording) => string
  showPreview: boolean
  showType?: boolean
  whoLabel?: string
  settingsFront?: string
  preloadTerminal?: boolean
  header?: ReactNode
  emptyState: ReactNode
}) {
  const gridCols = showType ? GRID_COLS_MIXED : showPreview ? GRID_COLS_PREVIEW : GRID_COLS
  const [playing, setPlaying] = useState<Recording | null>(null)
  const [deleting, setDeleting] = useState<Recording | null>(null)
  const fields = useMinionDesktopSettings(playing?.front ?? settingsFront ?? "").data?.minionDesktopSettings ?? []
  const terminal = playing ? isTerminalRecording(playing) : preloadTerminal
  useEffect(() => (terminal ? preloadTerminalRecordingPlayer() : preloadRecordingPlayer()), [terminal])

  if (playing) {
    return (
      <div className="flex min-h-0 flex-1 flex-col">
        {isTerminalRecording(playing) ? (
          <LazyTerminalRecordingPlayer key={playing.id} recording={playing} onClose={() => setPlaying(null)} />
        ) : isMediaRecording(playing) ? (
          <Suspense
            fallback={
              <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">Loading the player…</div>
            }
          >
            <MediaRecordingPlayer key={playing.id} recording={playing} startedBy={startedBy(playing)} onClose={() => setPlaying(null)} />
          </Suspense>
        ) : isVideo(playing) ? (
          <Suspense
            fallback={
              <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">Loading the player…</div>
            }
          >
            <VideoRecordingPlayer
              key={playing.id}
              recording={playing}
              settings={settingsSummary(fields, playing.settings)}
              onClose={() => setPlaying(null)}
            />
          </Suspense>
        ) : (
          <LazyRecordingPlayer
            key={playing.id}
            recording={playing}
            settings={settingsSummary(fields, playing.settings)}
            onClose={() => setPlaying(null)}
          />
        )}
      </div>
    )
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-auto">
      {header && <div className="shrink-0 border-b px-4 py-2">{header}</div>}
      <div className="flex min-h-72 flex-1 flex-col">
        {error ? (
          <ErrorBanner className="m-3">{error}</ErrorBanner>
        ) : (
          <VirtualizedDataTable
            bare
            items={recordings}
            isLoading={isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={hasNextPage}
            fetchNextPage={fetchNextPage}
            gridCols={gridCols}
            entityNoun="recordings"
            header={
              <>
                {showPreview && <div className="truncate">Preview</div>}
                {showType && <div className="truncate">Type</div>}
                <div className="truncate">{origin ? "# / Session" : "#"}</div>
                <div className="truncate">{whoLabel}</div>
                <div className="truncate">When</div>
                <div className="truncate text-right">Length</div>
                <div className="truncate text-right">Size</div>
                <div className="truncate">State</div>
                <div />
              </>
            }
            emptyState={emptyState}
            renderRow={(r) => (
              <RecordingRow
                r={r}
                showPreview={showPreview}
                showType={showType}
                gridCols={gridCols}
                startedBy={startedBy}
                origin={origin}
                canDelete={canDelete}
                onPlay={() => setPlaying(r)}
                onDelete={() => setDeleting(r)}
              />
            )}
          />
        )}
      </div>
      {deleting && <DeleteRecordingDialog taskId={deleting.taskId} recording={deleting} onOpenChange={(open) => !open && setDeleting(null)} />}
    </div>
  )
}

function RecordingRow({
  r,
  showPreview,
  showType,
  gridCols,
  startedBy,
  origin,
  canDelete,
  onPlay,
  onDelete,
}: {
  r: Recording
  showPreview: boolean
  showType: boolean
  gridCols: string
  /** Who started its task: a media stream's recording's opener. */
  startedBy: (recording: Recording) => string
  origin?: (recording: Recording) => string
  canDelete: boolean
  onPlay: () => void
  onDelete: () => void
}) {
  const state = recordingState(r)
  const cleaned = isCleaned(r)
  const video = cleaned ? null : videoNote(r)
  const terminal = isTerminalRecording(r)
  // A terminal's: its stream, and the raw port's when no one signed in; a
  // media stream's: who started its task, and its tracks.
  const media = isMediaRecording(r)
  const sound = isSoundOnly(r)
  const who = media ? startedBy(r) || "Media stream" : openedBy(r)
  const detail = terminal ? `stream ${r.stream}${r.username ? "" : " · raw port"}` : media ? tracksText(r) || null : r.keys ? null : "view only"
  const audioBg = sound && isVideo(r) && !cleaned
  const [saving, setSaving] = useState(false)
  return (
    <div className={dataTableRowClass(gridCols, cn(audioBg && "relative overflow-hidden"))}>
      {audioBg && (
        <AudioRowBackground
          key={`${r.id}:${r.videoSize ?? r.size}`}
          cacheKey={`${r.id}:${r.videoSize ?? r.size}`}
          url={`${API_URL}${r.path}/audio-preview`}
        />
      )}
      {showPreview && (
        <div className="relative z-[1]">
          <RecordingPreviewCell r={r} onPlay={playable(r) ? onPlay : undefined} />
        </div>
      )}
      {showType && (
        <span className="relative z-[1] truncate text-xs">
          {terminal ? "Terminal" : media ? (sound ? "Audio" : "Video") : desktopName(r.front)}
        </span>
      )}
      <span className="relative z-[1] flex min-w-0 flex-col font-mono text-xs text-muted-foreground tabular-nums">
        <span>{r.number}</span>
        {origin && <span className="truncate" title={origin(r)}>{origin(r)}</span>}
      </span>
      <span className="relative z-[1] flex min-w-0 flex-col text-xs">
        <span className="truncate" title={media ? "Who started the task" : r.client || who}>
          {who}
        </span>
        {detail && (
          <span className="truncate text-muted-foreground" title={detail}>
            {detail}
          </span>
        )}
      </span>
      <span className="relative z-[1] flex min-w-0 flex-col text-xs tabular-nums">
        <span className="truncate">{formatDateTime(r.startedAt)}</span>
        {r.endedAt && <span className="truncate text-muted-foreground">to {formatDateTime(r.endedAt)}</span>}
      </span>
      <span className="relative z-[1] text-right text-xs tabular-nums">
        {r.state === RECORDING ? <LiveLength since={r.startedAt} /> : r.state === "FAILED" ? "" : formatClock(r.durationMs)}
      </span>
      <span
        className={cn("relative z-[1] text-right text-xs tabular-nums", cleaned && "text-muted-foreground line-through")}
        title={
          cleaned
            ? "What it held: a retention cleanup deleted its files"
            : isVideo(r)
              ? `${sound ? "An audio file" : "A video"} now; ${formatBytes(r.size)} as recorded`
              : undefined
        }
      >
        {r.state === "FAILED" ? "" : formatBytes(fileSize(r))}
      </span>
      <span className="relative z-[1] flex min-w-0 flex-col">
        <span className={cn("text-xs", TONE[state.tone])}>{state.label}</span>
        {video && (
          <span className="truncate text-xs text-muted-foreground" title={video.title}>
            {video.text}
          </span>
        )}
        {state.detail && (
          <span className="truncate text-xs text-muted-foreground" title={state.detail}>
            {state.detail}
          </span>
        )}
      </span>
      <span className="relative z-[1] flex items-center justify-end gap-0.5">
        <Button
          variant="ghost"
          size="icon-xs"
          title={
            playable(r)
              ? `Play recording #${r.number}`
              : r.state === RECORDING
                ? `It plays once its ${media ? "stream ends" : terminal ? "terminal closes" : "desktop closes"}`
                : media && !isVideo(r) && !cleaned
                  ? "It plays once core encoded it"
                : cleaned
                  ? "A retention cleanup deleted its files: it no longer plays"
                  : "Nothing to play"
          }
          aria-label={`Play recording #${r.number}`}
          disabled={!playable(r)}
          onClick={onPlay}
        >
          <PlayIcon />
        </Button>
        {downloadable(r) && (
          <Button
            variant="ghost"
            size="icon-xs"
            title={
              terminal
                ? `Download recording #${r.number}: an asciicast, which asciinema plays (asciinema play file.cast)`
                : isVideo(r)
                  ? `Download recording #${r.number}: ${sound ? "its sound (AAC, MP4)" : "a video (H.264, MP4)"}`
                  : `Download recording #${r.number}: Guacamole's format, which guacenc makes a video of`
            }
            aria-label={`Download recording #${r.number}`}
            nativeButton={false}
            render={<a href={`${API_URL}${r.path}`} download={recordingFileName(r, isVideo(r) && !media ? "mp4" : undefined)} />}
          >
            <DownloadIcon />
          </Button>
        )}
        {terminal && downloadable(r) && (
          <Button
            variant="ghost"
            size="icon-xs"
            title={`Download recording #${r.number}'s output as text: the lines the terminal showed, without colours`}
            aria-label={`Download recording #${r.number}'s output as text`}
            disabled={saving}
            onClick={() => {
              setSaving(true)
              downloadTranscript(r)
                .catch((err: unknown) => toast.error(`The transcript could not be made: ${errorMessage(err, "it could not be read")}`))
                .finally(() => setSaving(false))
            }}
          >
            {saving ? <Loader2Icon className="animate-spin" /> : <FileTextIcon />}
          </Button>
        )}
        {canDelete && r.state !== RECORDING && (
          <Button variant="ghost" size="icon-xs" title={`Delete recording #${r.number}`} aria-label={`Delete recording #${r.number}`} onClick={onDelete}>
            <Trash2Icon />
          </Button>
        )}
      </span>
    </div>
  )
}

/** How long a recording has gone, live. */
function LiveLength({ since }: { since: string }) {
  const now = useNow(1000)
  return <>{formatClock(now - Date.parse(since))}</>
}

function DeleteRecordingDialog({
  taskId,
  recording,
  onOpenChange,
}: {
  taskId: string
  recording: Recording | null
  onOpenChange: (open: boolean) => void
}) {
  const del = useDeleteRecording(taskId)
  const [failure, setFailure] = useState<string | null>(null)
  const r = recording
  return (
    <Dialog
      open={r !== null}
      onOpenChange={(open) => {
        if (!open) setFailure(null)
        onOpenChange(open)
      }}
    >
      <DialogContent className="sm:max-w-md">
        {r && (
          <form
            className="flex min-w-0 flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault()
              setFailure(null)
              del.mutate(r.id, {
                onSuccess: () => {
                  toast.success(`Recording #${r.number} deleted`)
                  onOpenChange(false)
                },
                onError: (err) => setFailure(errorMessage(err, "Could not delete it")),
              })
            }}
          >
            <DialogHeader>
              <DialogTitle>Delete recording #{r.number}?</DialogTitle>
              <DialogDescription>
                {isTerminalRecording(r)
                  ? `The terminal session of ${openedBy(r)} at ${formatDateTime(r.startedAt)}: its file goes with it, what it showed and what was typed in it. This cannot be undone.`
                  : `The ${desktopName(r.front)} desktop ${r.username} opened at ${formatDateTime(r.startedAt)}: its file goes with it, what it showed and the keys typed in it. This cannot be undone.`}
              </DialogDescription>
            </DialogHeader>
            {failure && <p className="text-sm text-destructive">{failure}</p>}
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="destructive" disabled={del.isPending}>
                {del.isPending ? <Loader2Icon className="animate-spin" /> : <Trash2Icon />}
                Delete
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
