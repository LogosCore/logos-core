import { useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent } from "react"
import {
  BracesIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  CopyIcon,
  CornerLeftUpIcon,
  DownloadIcon,
  LanguagesIcon,
  MessageSquareTextIcon,
  PlayIcon,
  RotateCcwIcon,
  SearchIcon,
  SquareIcon,
  SquareTerminalIcon,
  StarIcon,
  TimerIcon,
  Trash2Icon,
  WrapTextIcon,
  XIcon,
} from "lucide-react"
import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import { LazyJsonEditor, preloadJsonEditor } from "@/components/ui/lazy-json-editor"
import { useAddMinionTaskComment, useMinionTaskDocument, useMinionTaskFeedback, useMinionTaskOutput } from "@/graphql/hooks/minion-tasks"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useSteadyTitle } from "@/hooks/use-steady-title"
import { formatDateTime } from "@/lib/date-format"
import { formatAbsolute } from "@/lib/relative-time"
import { cn } from "@/lib/utils"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { lineOf } from "./command-line"
import type { ConsoleCommand } from "./command-bar"
import { readDirListing } from "./dir-listing"
import { readDirWalk } from "./dir-walk"
import { readMassFileDownload } from "./mass-file-download"
import { MassFileDownloadView } from "./mass-file-download-view"
import { readRegKey, readRegUsers, readRegWalk } from "./reg-key"
import { RegKeyView } from "./reg-key-view"
import { RegUsersView } from "./reg-users-view"
import { RegWalkView } from "./reg-walk-view"
import { WalkView } from "./walk-view"
import { FeedbackCounts } from "./feedback-parts"
import { feedbackSummary } from "./feedback-values"
import { TaskFeedbackView } from "./task-feedback"
import { readVolumes } from "./volumes"
import { VolumesView } from "./volumes-view"
import { ProcessListView } from "./process-list-view"
import { TableResultView } from "./table-result-view"
import { EventSequenceView } from "./event-sequence-view"
import { CommandHelpView } from "./command-help-view"
import { MediaStreamView } from "./media-stream-view"
import type { KillTarget } from "./kill-dialog"
import { DirListingView } from "./dir-listing-view"
import { FileView } from "./file-view"
import { DeleteScreenshotButton } from "./delete-screenshot"
import { UploadView } from "./upload-view"
import { StreamView } from "./stream-view"
import { TunnelView } from "./tunnel-view"
import { RecordingsView } from "./recordings-view"
import { opensOnRecordings } from "./recording-values"
import { DelegateView } from "./delegate-view"
import { FRONT_FORWARD, FRONT_TERMINAL, FRONT_VPN } from "./tunnel-values"
import type { DeleteTarget } from "./delete-dialog"
import type { UploadTarget } from "./upload-target"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import type { MenuCommand } from "./action-menu"
import { findMatches, MAX_MATCHES, segments } from "./output-find"
import { clock, FINISHED, markedBy, useTaskActions, type Task } from "./task-actions"
import { LazyScheduleStopDialog } from "./lazy-schedule-stop-dialog"
import { preloadScheduleStopDialog } from "./schedule-stop-dialog-code"
import { desktopName, isDesktopFront } from "./desktop-values"
import { STAR, StateLabel, TaskTimes } from "./task-state"
import { useTaskWaiting } from "@/components/targets/use-task-waiting"
import { TaskAs } from "./task-as"
import { CompositeView } from "./composite-view"
import { subtaskText } from "./composite-values"
import { OutputEncodingDialog } from "./output-encoding-dialog"
import { encodingName } from "./output-encoding-values"
import { FACTORY } from "./factory-values"
import { ResultFilesView } from "./result-files-view"
import { commentAuthorOf, issuerOf } from "./task-issuer"

// The right of a session's console: the task picked in the list, whole
// (its command is the list's row): where it stands and who gave it, what can be done with it,
// and what came back: the output as text, read again as more comes (Ctrl+F
// finds in it), and any data the command gave, in its result's
// view (a dir_listing as a file browser, a process_list as a table read
// from core) or as raw JSON. Output and data
// download as the minion sent them. What the minion said of it as feedback
// is a tab of its own, its counts in the tab's name. A composite command's
// task has a tab of what its factory's code decided (its status, its own op,
// its subtasks), its status line beside its state; a subtask goes to its
// composite task, shown with its subtasks.
// The JSON tab shows the task as core keeps it, for debugging.

const API_URL = import.meta.env.VITE_API_URL as string

// The viewer's toggles, kept in this browser: whether output lines wrap,
// whether data shows as raw JSON.
const WRAP_KEY = "logos.console.wrap"
const RAW_DATA_KEY = "logos.console.rawData"

function readFlag(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(key)
    return v === null ? fallback : v === "on"
  } catch {
    return fallback
  }
}

function saveFlag(key: string, on: boolean) {
  try {
    localStorage.setItem(key, on ? "on" : "off")
  } catch {
    // Kept for the page only.
  }
}

const noChange = () => {}

export function TaskDetail({
  task: t,
  command,
  canWrite,
  canMark,
  onDeleteResult,
  onQueued,
  onOpenPath,
  listCommands,
  onDownloadFile,
  downloadCommands,
  onUploadHere,
  uploadCommands,
  onStreamFile,
  streamCommands,
  onDeletePath,
  onWalkPath,
  walkCommands,
  onOpenInFileBrowser,
  onOpenInRegistryBrowser,
  onRunAction,
  deleteCommands,
  onKillProcess,
  killCommands,
  onRefreshProcesses,
  refreshCommands,
  findSignal,
  onShowComposite,
  showingComposite,
  commands,
  onUseCommand,
}: {
  task: Task
  command?: ConsoleCommand
  /** The session's commands: a help task shows them (command-help-view). */
  commands?: readonly ConsoleCommand[]
  /** Puts a line on the command line; absent where the viewer may not give tasks. */
  onUseCommand?: (line: string) => void
  canWrite: boolean
  /** Whether the caller marks tasks important: an operator, whatever the session's state. */
  canMark: boolean
  /** Opens confirmation to delete this command's result (admin only). */
  onDeleteResult?: (t: Task) => void
  onQueued: (t: Task) => void
  /** Lists another path (a folder opened in a listing): with commandId, or
   *  the task's own command again; absent where the viewer may not give
   *  tasks. */
  onOpenPath?: (path: string, commandId?: string) => void
  /** Downloads a file in a listing, with a download_file command; absent
   *  where the viewer may not give tasks. */
  onDownloadFile?: (path: string, commandId: string) => void
  /** The session's download_file commands: what Download offers. */
  downloadCommands?: readonly MenuCommand[]
  /** Uploads a file to a folder in a listing, with an upload_file command:
   *  the folder, and the names in it when the listing shows them; absent
   *  where the viewer may not give tasks. */
  onUploadHere?: (target: UploadTarget, commandId: string) => void
  /** The session's upload_file commands: what Upload here offers. */
  uploadCommands?: readonly MenuCommand[]
  /** Streams a file in a listing, with a stream_file command; absent where
   *  the viewer may not give tasks. */
  onStreamFile?: (path: string, commandId: string) => void
  /** The session's stream_file commands: what Stream offers. */
  streamCommands?: readonly MenuCommand[]
  /** Deletes an entry of a listing, with a delete_path command (after a
   *  confirmation); absent where the viewer may not give tasks. */
  onDeletePath?: (target: DeleteTarget, commandId: string) => void
  /** Opens a listing's folder in the machine's file browser. */
  onOpenInFileBrowser?: (path: string) => void
  /** Opens a registry key in the machine's registry browser. */
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
  /** Runs a session command with args from a result view. */
  onRunAction?: (commandId: string, args: Record<string, unknown>) => void
  /** The session's delete_path commands: what Delete offers. */
  deleteCommands?: readonly MenuCommand[]
  /** Walks a listing's folder and those under it, with a walk_dir command;
   *  absent where the viewer may not give tasks. */
  onWalkPath?: (path: string, commandId: string) => void
  /** The session's walk_dir commands: what Walk from here offers. */
  walkCommands?: readonly MenuCommand[]
  /** The session's list_dir commands, the task's own first: what List
   *  directory offers. */
  listCommands?: readonly MenuCommand[]
  /** Kills a process of a process list, with a kill_process command (after
   *  a confirmation); absent where the viewer may not give tasks. */
  onKillProcess?: (target: KillTarget, commandId: string) => void
  /** The session's kill_process commands: what Kill offers. */
  killCommands?: readonly MenuCommand[]
  /** Lists the processes again, with a list_processes command: a process
   *  list's Refresh; absent where the viewer may not give tasks. */
  onRefreshProcesses?: (commandId: string) => void
  /** The session's list_processes commands, the task's own first. */
  refreshCommands?: readonly MenuCommand[]
  /** Goes up when Ctrl+F is pressed in the console: the find bar opens. */
  findSignal: number
  /** Shows a composite task with its subtasks in the list, pick picked there. */
  onShowComposite?: (id: string, pick?: string) => void
  /** The composite task the list shows with its subtasks now; "" for none. */
  showingComposite?: string
}) {
  const held = useTaskWaiting(t.sessionId, { live: true })
  const [stopDialogOpen, setStopDialogOpen] = useState(false)
  const [commentOpen, setCommentOpen] = useState(false)
  const [commentText, setCommentText] = useState("")
  const [commentTaskId, setCommentTaskId] = useState(t.id)
  if (t.id !== commentTaskId) {
    setCommentTaskId(t.id)
    setCommentOpen(false)
    setCommentText("")
  }
  const addComment = useAddMinionTaskComment()
  const submitComment = async () => {
    const trimmed = commentText.trim()
    if (!trimmed || addComment.isPending) return
    try {
      await addComment.mutateAsync({ id: t.id, text: trimmed })
      setCommentText("")
      setCommentOpen(false)
    } catch (err) {
      toast.error(errorMessage(err, "Could not add comment"))
    }
  }
  const resultDeleted = !!t.resultDeletedAt
  const canDeleteResult = !!onDeleteResult && FINISHED.has(t.state) && !resultDeleted
  const line = lineOf(t.command, t.args as Record<string, unknown> | null, command)
  const actions = useTaskActions(t, line, { canWrite, canMark, onQueued })
  // Read again when they change: more output, a part with data, its end.
  // Not on every part: a walk sends parts with listings alone, many a
  // second, and its progress (its data) every 2 seconds.
  // And again when the session's encoding, what core reads it as, changes.
  const session = useMinionSession(t.sessionId).data?.minionSession
  const outputEncoding = session?.outputEncoding ?? null
  const outputQ = useMinionTaskOutput(
    resultDeleted ? null : t.id,
    `${t.outputSize}:${t.dataParts}:${t.state}:${outputEncoding ?? ""}:${t.resultDeletedAt ?? ""}`,
    FINISHED.has(t.state),
  )
  const detail = outputQ.data?.minionTask
  const output = detail?.output ?? ""
  const data = (detail?.data as Record<string, unknown> | null | undefined) ?? null
  // A factory command's task's files, those its result named: read with it.
  const files = detail?.files ?? []
  // Its feedback, read when it has some, again as more comes, the
  // session's is marked read (unread ones are marked) or a kind of it is
  // ignored or no longer. Information and ignored entries too, which mark
  // the task in no list.
  const counts = { errors: t.feedbackErrors, warnings: t.feedbackWarnings, infos: t.feedbackInfos, ignored: t.feedbackIgnored }
  const hasFeedback = counts.errors + counts.warnings + counts.infos + counts.ignored > 0
  const feedbackQ = useMinionTaskFeedback(
    t.id,
    `${counts.errors}:${counts.warnings}:${counts.infos}:${counts.ignored}:${session?.feedbackReadAt ?? ""}:${session?.feedbackIgnoresAt ?? ""}`,
    hasFeedback,
  )
  const feedback = feedbackQ.data?.minionTask?.feedback ?? []
  const feedbackTitle = `What the minion said of it: ${[feedbackSummary(counts.errors, counts.warnings, counts.infos), counts.ignored > 0 ? `${counts.ignored} ignored` : ""].filter(Boolean).join(", ")}`
  const { open: openRecord } = useRecordModals()
  const sessionId = t.sessionId
  // Whether it gave data, known from its size until it is read (and
  // guessed for a task kept before that: parts with no output are data),
  // so an ls opens on its Data tab at once rather than on an empty Output.
  // A file_download task's file shows from its first chunk, before its data;
  // a screenshot task's picture likewise.
  const isFile = t.result === "file_download" || t.result === "screenshot"
  // A screenshot opens on its picture: what it prints only says which.
  const isShot = t.result === "screenshot"
  // A file_upload task's upload shows from its queueing, before its data.
  const isUpload = t.result === "file_upload" && t.upload != null
  // A file_stream task's stream shows from the minion's announcement; its
  // file, once core kept a copy of all of it, as a download's.
  const isStream = t.result === "file_stream" && t.stream != null
  const keptStream = t.result === "file_stream" && t.file?.state === "COMPLETE"
  // A tunnel task's proxy shows from its queueing: core took its port then.
  const isTunnel = t.tunnel != null
  // A desktop task's: each desktop opened here, recorded.
  const isDesktop = t.tunnel != null && !t.tunnel.reverse && isDesktopFront(t.tunnel.front)
  // A terminal task's: each terminal session, recorded.
  const isTerminal = t.tunnel != null && !t.tunnel.reverse && t.tunnel.front === FRONT_TERMINAL
  // A media stream's: played live, recorded.
  const isMedia = t.result === "media_stream"
  // Its sessions are recorded: a desktop's, or a terminal's; a media
  // stream itself.
  const recorded = !resultDeleted && (isDesktop || isTerminal || isMedia)
  // A delegate task's: what it serves and carries.
  const isDelegate = t.delegate != null
  // A composite command's: what its factory's code decided.
  const isComposite = t.composite != null
  const hasData =
    !resultDeleted &&
    ((isFile && t.file != null) ||
      isUpload ||
      isStream ||
      isTunnel ||
      isDelegate ||
      // Its events are not its parts' data: a part may carry nothing else.
      (t.result === "event_sequence" && t.parts > 0) ||
      // A media stream plays live: its frames are never data.
      isMedia ||
      (detail ? data !== null : t.dataSize > 0 || (t.outputSize === 0 && t.parts > 0)))
  // The result's view, for data that fits it; the rest shows raw.
  const listing = t.result === "dir_listing" && !t.dataProblem ? readDirListing(data) : null
  const walk = t.result === "dir_walk" && !t.dataProblem ? readDirWalk(data) : null
  const massDownload = t.result === "mass_file_download" && !t.dataProblem ? readMassFileDownload(data) : null
  const volumes = t.result === "volumes" && !t.dataProblem ? readVolumes(data) : null
  const regKey = t.result === "reg_key" && !t.dataProblem ? readRegKey(data) : null
  const regWalk = t.result === "reg_walk" && !t.dataProblem ? readRegWalk(data) : null
  const regUsers = t.result === "reg_users" && !t.dataProblem ? readRegUsers(data) : null
  // A process list is read from core a page at a time, not from data; so is
  // a table.
  const processList = t.result === "process_list" && !t.dataProblem
  const table = t.result === "table" && !t.dataProblem
  // An event sequence's events are core's records, read a page at a time:
  // its view shows them whatever its parts' data.
  const events = t.result === "event_sequence" && !t.dataProblem
  const media = isMedia && !t.dataProblem
  const dataNotes = [
    t.dataProblem ? `The data does not fit ${t.result}: ${t.dataProblem}. It shows raw.` : null,
    t.result &&
    !["dir_listing", "dir_walk", "mass_file_download", "volumes", "reg_key", "reg_walk", "reg_users", "process_list", "table", "event_sequence", "media_stream", "file_upload", "file_stream"].includes(t.result) &&
    !isFile
      ? `Its result, ${t.result}, is not one this version shows: the data shows raw.`
      : null,
    t.missingParts > 0
      ? `${t.missingParts} ${t.missingParts === 1 ? "part" : "parts"} before the last never came: the data may lack some.`
      : null,
    t.dataTruncated ? "Cut at 4 MiB with the output: the rest was dropped." : null,
  ].filter((n): n is string => n !== null)

  const [tab, setTab] = useState<"output" | "data" | "files" | "feedback" | "recordings" | "composite" | "json" | null>(null)
  // Data alone shows as data; with output, the output first. An upload
  // shows its progress first, whatever it prints, and a screenshot its
  // picture. Feedback and a desktop's recordings only when asked; a media
  // stream's or terminal's once it ended.
  // A composite task opens on what its factory's code decided, until it has
  // output or data to show.
  const compositeShown = isComposite && (tab === "composite" || (tab === null && t.outputSize === 0 && !hasData))
  // A factory command's task opens on its result's files when it printed
  // nothing and gave no data.
  const filesShown = files.length > 0 && (tab === "files" || (tab === null && t.outputSize === 0 && !hasData))
  // A media stream's or terminal tunnel's task opened once it ended (or was
  // stopped) opens on its recordings; one watched as it ends stays on its
  // live tab.
  const [openedEnded] = useState(() => opensOnRecordings(t))
  const shown =
    tab === "json"
      ? "json"
      : compositeShown
        ? "composite"
      : filesShown
        ? "files"
      : recorded && (tab === "recordings" || (tab === null && openedEnded))
        ? "recordings"
      : tab === "feedback" && hasFeedback
        ? "feedback"
        : tab === "data" && hasData
        ? "data"
        : tab === "output" || !hasData || (t.outputSize > 0 && !isUpload && !isStream && !isTunnel && !isDelegate && !isShot)
          ? "output"
          : "data"
  // A help task's output is shown as the session's commands (command-help-view), core's text kept to copy.
  const helpView = t.command === "help" && commands !== undefined
  const [wrap, setWrap] = useState(() => readFlag(WRAP_KEY, true))
  const [encodingsOpen, setEncodingsOpen] = useState(false)
  const [rawData, setRawData] = useState(() => readFlag(RAW_DATA_KEY, false))
  // The stored task, read while its tab is open, again as it changes.
  const documentQ = useMinionTaskDocument(
    t.id,
    [t.state, t.parts, t.sendCount, t.ackedAt, t.cancelRequestedAt, t.resultDeletedAt, t.factory?.instance, t.factory?.acceptedAt, t.factory?.waiting].join(":"),
    shown === "json",
  )
  // The editor's code, ahead of the JSON tab or raw data being opened.
  useEffect(() => preloadJsonEditor(), [])

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      {/* One line: the tabs, where it stands, what can be done. The command
          itself is the list's picked row. */}
      <div className="flex items-center gap-2 border-b px-2 py-1">
        <Tabs value={shown} onValueChange={(v) => setTab(v as typeof shown)} className="shrink-0 gap-0">
          <TabsList size="sm">
            <TabsTrigger value="output">
              {helpView ? "Commands" : "Output"}
            </TabsTrigger>
            {hasData && (
              <TabsTrigger value="data">
                {isDelegate ? "Delegate" : isFile ? "File" : isUpload ? "Upload" : isStream ? "Stream" : isTunnel ? (t.tunnel?.front === FRONT_FORWARD ? "Forward" : t.tunnel?.front === FRONT_TERMINAL ? "Terminal" : t.tunnel?.front === FRONT_VPN ? "VPN" : t.tunnel && isDesktopFront(t.tunnel.front) ? desktopName(t.tunnel.front) : "Proxy") : isMedia ? "Live" : "Data"}
              </TabsTrigger>
            )}
            {files.length > 0 && (
              <TabsTrigger value="files" title="The files kept with the task">
                Files
                <span className="text-muted-foreground tabular-nums">{files.length}</span>
              </TabsTrigger>
            )}
            {recorded && (
              <TabsTrigger
                value="recordings"
                title={
                  isMedia
                    ? "The stream, recorded: it plays here once it ended, a video"
                    : isDesktop
                      ? "Each desktop opened here, recorded: they play here"
                      : "Each terminal session, recorded: they play here"
                }
              >
                Recordings
                {t.recordings > 0 && <span className="text-muted-foreground tabular-nums">{t.recordings}</span>}
              </TabsTrigger>
            )}
            {isComposite && (
              <TabsTrigger
                value="composite"
                title="What its factory's code decided: its status, its own op, its subtasks"
              >
                Composite
              </TabsTrigger>
            )}
            {hasFeedback && (
              <TabsTrigger value="feedback" title={feedbackTitle}>
                Feedback
                <FeedbackCounts errors={counts.errors} warnings={counts.warnings} infos={counts.infos} className="gap-1.5" title={feedbackTitle} />
              </TabsTrigger>
            )}
            <TabsTrigger value="json" title="The task as core keeps it: for debugging">
              JSON
            </TabsTrigger>
          </TabsList>
        </Tabs>
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-0.5 border-l pl-2">
          <StateLabel t={t} held={held} />
          {t.composite?.status && <StatusLine status={t.composite.status} />}
          {t.parentId && (
            <button
              type="button"
              disabled={!onShowComposite}
              onClick={() => onShowComposite?.(t.parentId ?? "", t.parentId ?? undefined)}
              title="A subtask of a composite task: show it, with its subtasks"
              className="inline-flex max-w-full min-w-0 cursor-pointer items-baseline gap-1 text-xs text-violet-700 hover:underline disabled:cursor-default disabled:no-underline dark:text-violet-400"
            >
              <CornerLeftUpIcon className="size-3 shrink-0 self-center" aria-hidden />
              <span className="truncate">subtask{subtaskText(t) ? `: ${subtaskText(t)}` : ""}</span>
            </button>
          )}
          {t.connectionText && (
            <span className="text-xs text-muted-foreground" title="The connection it named, as the session had it when the task was queued">
              connection {t.connectionText}
            </span>
          )}
          <span className="text-xs text-muted-foreground" title={`Queued ${formatAbsolute(t.queuedAt)}`}>
            by {issuerOf(t)}
          </span>
          <TaskAs as={t.as} />
          <TaskTimes t={t} />
        </div>
        <div className="flex shrink-0 items-center gap-0.5">
          {shown === "output" && !helpView && !resultDeleted && (
            <Button variant={wrap ? "secondary" : "ghost"} size="icon-xs" title={wrap ? "Lines wrap" : "Lines do not wrap"} aria-label="Wrap lines" aria-pressed={wrap}
              onClick={() => {
                saveFlag(WRAP_KEY, !wrap)
                setWrap(!wrap)
              }}>
              <WrapTextIcon />
            </Button>
          )}
          {shown === "data" &&
            (listing || walk || massDownload || volumes || regKey || regWalk || regUsers || ((processList || table || events || media) && data) || (isFile && t.file && data) || (isUpload && data) || (isStream && data)) && (
            <Button variant={rawData ? "secondary" : "ghost"} size="icon-xs" title={rawData ? "Raw JSON: show it rendered" : "Rendered: show the raw JSON"}
              aria-label="Show the data as raw JSON" aria-pressed={rawData}
              onClick={() => {
                saveFlag(RAW_DATA_KEY, !rawData)
                setRawData(!rawData)
              }}>
              <BracesIcon />
            </Button>
          )}
          {shown === "recordings" || shown === "composite" || shown === "files" || (shown === "output" && resultDeleted) || (shown === "data" && (isTunnel || isDelegate)) ? null : shown === "data" ? (
            <>
              <Button variant="ghost" size="icon-xs" title="Copy the data as JSON" aria-label="Copy the data" disabled={!data}
                onClick={() => void copyToClipboard(JSON.stringify(data, null, 2), "data")}>
                <CopyIcon />
              </Button>
              <Button variant="ghost" size="icon-xs" title="Download the data as the minion sent it: CBOR, a sequence of its parts" aria-label="Download the raw data"
                nativeButton={false}
                render={<a href={`${API_URL}/minion-tasks/${encodeURIComponent(t.id)}/data`} download />}>
                <DownloadIcon />
              </Button>
            </>
          ) : shown === "feedback" ? null : (
            <>
              {/* On every output: valid UTF-8 can still be another encoding's
                  bytes (short CP866 text often is). */}
              {actions.hasOutput && !helpView && (
                <Button variant={outputEncoding ? "secondary" : "ghost"} size="icon-xs"
                  title={`Read as ${outputEncoding ? encodingName([], outputEncoding) : "UTF-8"}: the output in every encoding, to pick the session's`}
                  aria-label="Pick the output's encoding" onClick={() => setEncodingsOpen(true)}>
                  <LanguagesIcon />
                </Button>
              )}
              <Button variant="ghost" size="icon-xs" title="Copy the output" aria-label="Copy the output" disabled={!actions.hasOutput}
                onClick={() => void actions.copyOutput(detail ? output : undefined)}>
                <CopyIcon />
              </Button>
              <Button variant="ghost" size="icon-xs" title="Download the output as it came, bytes and all" aria-label="Download the raw output"
                disabled={!actions.hasOutput}
                nativeButton={!actions.hasOutput}
                render={actions.hasOutput ? <a href={`${API_URL}/minion-tasks/${encodeURIComponent(t.id)}/output`} download /> : undefined}>
                <DownloadIcon />
              </Button>
            </>
          )}
          {actions.canMark ? (
            <Button variant="ghost" size="icon-xs" aria-pressed={!!t.importantAt} disabled={actions.marking} onClick={actions.toggleImportant}
              title={t.importantAt ? `Marked important by ${markedBy(t)}: unmark it (S in the list)` : "Mark it important (S in the list)"}
              aria-label={t.importantAt ? "Unmark the task as important" : "Mark the task important"}>
              <StarIcon className={cn(t.importantAt && STAR)} />
            </Button>
          ) : (
            t.importantAt && (
              <span className="inline-flex size-6 items-center justify-center" title={`Marked important by ${markedBy(t)}`}>
                <StarIcon className={cn("size-3.5", STAR)} aria-label="important" />
              </span>
            )
          )}
          {actions.canMark ? (
            <Button
              variant={commentOpen ? "secondary" : "ghost"}
              size={t.comments.length > 0 ? "xs" : "icon-xs"}
              aria-pressed={commentOpen}
              title={
                t.comments.length > 0
                  ? `${t.comments.length} ${t.comments.length === 1 ? "comment" : "comments"}: toggle comment input`
                  : "Add a comment"
              }
              aria-label="Comment on the task"
              onClick={() => setCommentOpen((v) => !v)}
            >
              <MessageSquareTextIcon />
              {t.comments.length > 0 && <span className="tabular-nums">{t.comments.length}</span>}
            </Button>
          ) : (
            t.comments.length > 0 && (
              <span
                className="inline-flex h-6 items-center gap-1 px-1.5 text-xs text-muted-foreground"
                title={`${t.comments.length} ${t.comments.length === 1 ? "comment" : "comments"}`}
              >
                <MessageSquareTextIcon className="size-3.5" aria-hidden />
                <span className="tabular-nums">{t.comments.length}</span>
              </span>
            )
          )}
          {actions.canDecide && (
            <>
              <Button variant="outline" size="xs" title="Let it go to the minion" disabled={actions.deciding} onClick={actions.approve}>
                <CheckIcon />
                Approve
              </Button>
              <Button
                variant="outline"
                size="xs"
                title={commentText.trim() ? "Cancel it and post your comment as the reason" : "Cancel it: nothing of it ran"}
                disabled={actions.deciding}
                onClick={() => {
                  const note = commentText.trim()
                  actions.reject(note || null)
                  if (note) {
                    setCommentText("")
                    setCommentOpen(false)
                  }
                }}
              >
                <XIcon />
                Reject
              </Button>
            </>
          )}
          {actions.canRunNow && (
            <Button variant="ghost" size="icon-xs" title="Run it now: its time dropped, it goes on at once" aria-label="Run the task now"
              disabled={actions.runningNow} onClick={actions.runNow}>
              <PlayIcon />
            </Button>
          )}
          {actions.canRunAgain && (
            <Button variant="ghost" size="icon-xs" title="Run it again" aria-label="Run the task again" disabled={actions.runningAgain} onClick={actions.runAgain}>
              <RotateCcwIcon />
            </Button>
          )}
          {actions.canScheduleStop && (
            <Button
              variant={actions.hasScheduledStop ? "secondary" : "ghost"}
              size="icon-xs"
              title={actions.hasScheduledStop ? "Edit scheduled stop" : "Schedule stop"}
              aria-label={actions.hasScheduledStop ? "Edit scheduled stop" : "Schedule stop"}
              onMouseEnter={preloadScheduleStopDialog}
              onClick={() => setStopDialogOpen(true)}
            >
              <TimerIcon />
            </Button>
          )}
          {actions.canStop && (
            <Button variant="ghost" size="icon-xs" title={actions.stopTitle} aria-label={actions.stopLabel === "Stop" ? "Stop the task" : "Stop the task now"}
              disabled={actions.stopping} onClick={actions.stop}>
              <SquareIcon />
            </Button>
          )}
          {canDeleteResult && (
            <Button
              variant="ghost"
              size="icon-xs"
              title="Delete command result"
              aria-label="Delete command result"
              onClick={() => onDeleteResult(t)}
            >
              <Trash2Icon />
            </Button>
          )}
        </div>
      </div>
      <LazyScheduleStopDialog open={stopDialogOpen} onClose={() => setStopDialogOpen(false)} task={t} />
      <OutputEncodingDialog
        open={encodingsOpen}
        onClose={() => setEncodingsOpen(false)}
        taskId={t.id}
        version={String(t.outputSize)}
        session={session}
        canPick={canMark}
      />
      {!resultDeleted && t.err && <div className="border-b px-3 py-1 font-mono text-xs whitespace-pre-wrap text-red-600 dark:text-red-400">{t.err}</div>}
      {t.cancelReason && <div className="border-b px-3 py-1 text-xs text-muted-foreground">{t.cancelReason}</div>}
      {(t.comments.length > 0 || (actions.canMark && (commentOpen || actions.canDecide))) && (
        <div className="flex flex-col gap-1.5 border-b bg-muted/20 px-3 py-1.5 text-xs">
          {t.comments.map((c) => (
            <div key={c.id} className="flex items-baseline gap-1.5">
              <MessageSquareTextIcon className="size-3 shrink-0 self-center text-muted-foreground" aria-hidden />
              <span className="shrink-0 font-medium text-foreground">{commentAuthorOf(c)}</span>
              {c.authorAgent && (
                <span
                  className="shrink-0 rounded bg-muted px-1 py-0 text-[10px] text-muted-foreground"
                  title="Agent-supplied note (verify actual command arguments before approving)"
                >
                  agent note
                </span>
              )}
              <span className="shrink-0 font-mono text-muted-foreground tabular-nums" title={formatAbsolute(c.createdAt)}>
                {clock(c.createdAt)}
              </span>
              <span className="min-w-0 whitespace-pre-wrap text-foreground/90">{c.text}</span>
            </div>
          ))}
          {actions.canMark && (commentOpen || actions.canDecide) && (
            <form
              className="flex items-center gap-1.5"
              onSubmit={(e) => {
                e.preventDefault()
                void submitComment()
              }}
            >
              <Input
                key={commentOpen ? "focused" : "passive"}
                autoFocus={commentOpen}
                name="comment"
                aria-label="Task comment"
                value={commentText}
                onChange={(e) => setCommentText(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Escape" && !e.nativeEvent.isComposing) {
                    e.preventDefault()
                    e.stopPropagation()
                    setCommentOpen(false)
                  }
                }}
                placeholder={
                  actions.canDecide
                    ? "Add a comment (or type a reason before clicking Reject)…"
                    : "Add a comment for operators or agents…"
                }
                maxLength={4000}
                className="h-6 flex-1 px-2 py-0 text-xs md:text-xs"
              />
              <Button type="submit" variant="secondary" size="xs" disabled={!commentText.trim() || addComment.isPending}>
                Comment
              </Button>
            </form>
          )}
        </div>
      )}

      {shown === "composite" ? (
        <CompositeView task={t} command={command} showingSubtasks={showingComposite === t.id} onShowComposite={onShowComposite} />
      ) : shown === "files" ? (
        <ResultFilesView key={t.id} files={files} />
      ) : shown === "recordings" ? (
        <RecordingsView key={t.id} task={t} canDelete={canMark} />
      ) : shown === "feedback" ? (
        <TaskFeedbackView
          key={t.id}
          entries={feedback}
          errors={counts.errors}
          warnings={counts.warnings}
          infos={counts.infos}
          ignored={counts.ignored}
          canIgnore={canWrite}
          loading={feedbackQ.isLoading}
          onOpenSession={() => openRecord({ kind: "session", id: sessionId, tab: "feedback" })}
        />
      ) : shown === "output" && t.resultDeletedAt ? (
        <div className="flex min-h-0 flex-1 items-start overflow-auto">
          <div className="flex w-full max-w-2xl flex-col gap-4 p-4">
            <InfoCard title="Result deleted" labelWidth="w-28">
              <LabelRow label="Deleted by">{t.resultDeletedByName || t.resultDeletedBy || "admin"}</LabelRow>
              <LabelRow label="Deleted at">
                <span className="tabular-nums">{formatDateTime(t.resultDeletedAt)}</span>
              </LabelRow>
              {t.resultDeletedReason && (
                <LabelRow label="Reason">
                  <span className="whitespace-pre-wrap">{t.resultDeletedReason}</span>
                </LabelRow>
              )}
            </InfoCard>
          </div>
        </div>
      ) : shown === "output" && helpView ? (
        <CommandHelpView
          key={t.id}
          commands={commands}
          topic={typeof (t.args as Record<string, unknown> | null)?.command === "string" ? ((t.args as Record<string, unknown>).command as string) : undefined}
          onUse={onUseCommand}
        />
      ) : shown === "output" ? (
        <OutputView
          output={output}
          loading={outputQ.isLoading}
          running={!FINISHED.has(t.state)}
          empty={
            t.state === "AWAITING_APPROVAL"
              ? "No output: an agent gave it, and it awaits an operator's approval."
              : t.state === "SCHEDULED"
              ? "No output yet: it is scheduled, and goes on at its time."
              : t.state === "PREPROCESSING"
              ? "No output yet: its factory is preprocessing the task."
              : t.state === "QUEUED" || t.state === "SENT"
              ? "No output yet."
              : FINISHED.has(t.state)
                ? "No output."
                : t.state === "POSTPROCESSING"
                  ? "Processing output: its factory is postprocessing the minion's result."
                  : t.state === "COMPOSING"
                  ? "No output yet: its factory's code runs it, in core (the Composite tab)."
                  : t.state === FACTORY && !t.factory?.acceptedAt
                    ? "No output yet: no instance of its factory has taken it."
                    : "Waiting for output…"
          }
          wrap={wrap}
          findSignal={findSignal}
          notes={[
            outputEncoding
              ? `Read as ${encodingName([], outputEncoding)}, the session's encoding (the encodings button above picks another); the download has the bytes as they came.`
              : detail && !detail.outputUtf8
                ? "Not all of it is UTF-8: bytes that are not show as �. The encodings button above reads it in others, to pick the session's; the download has the bytes."
                : null,
            t.outputTruncated ? "Cut at 4 MiB: the rest was dropped." : null,
          ]}
        />
      ) : shown === "data" ? (
        <div className="flex min-h-0 flex-1 flex-col">
          {dataNotes.length > 0 && (
            <p className="border-b px-3 py-1 text-xs text-amber-700 dark:text-amber-400">{dataNotes.join(" ")}</p>
          )}
          {isDelegate && t.delegate ? (
            <DelegateView delegate={t.delegate} args={t.args} command={command} />
          ) : isTunnel && t.tunnel ? (
            <TunnelView key={t.id} task={t} tunnel={t.tunnel} />
          ) : (isFile || keptStream) && t.file && !rawData ? (
            <FileView key={t.file.id} file={t.file} end={canMark ? <DeleteScreenshotButton file={t.file} /> : undefined} />
          ) : isUpload && !(rawData && data) ? (
            <UploadView task={t} data={data} />
          ) : isStream && t.stream && !(rawData && data) ? (
            <StreamView task={t} stream={t.stream} />
          ) : walk && !rawData ? (
            <WalkView task={t} walk={walk} onOpenInFileBrowser={onOpenInFileBrowser} />
          ) : massDownload && !rawData ? (
            <MassFileDownloadView
              task={t}
              progress={massDownload}
              command={command}
              canWrite={canWrite}
              onOpenInFileBrowser={onOpenInFileBrowser}
              onQueued={onQueued}
            />
          ) : regWalk && !rawData ? (
            <RegWalkView task={t} walk={regWalk} onOpenInRegistryBrowser={onOpenInRegistryBrowser} />
          ) : regKey && !rawData ? (
            <RegKeyView
              keyData={regKey}
              commands={commands ?? []}
              ownCommand={command}
              canRun={canWrite && !!onRunAction}
              running={!FINISHED.has(t.state)}
              onRun={(commandId, args) => onRunAction?.(commandId, args)}
              onOpenInRegistryBrowser={onOpenInRegistryBrowser}
            />
          ) : regUsers && !rawData ? (
            <RegUsersView regUsers={regUsers} onOpenInRegistryBrowser={onOpenInRegistryBrowser} />
          ) : volumes && !rawData ? (
            <VolumesView volumes={volumes} onOpenInFileBrowser={onOpenInFileBrowser} />
          ) : table && !rawData ? (
            <TableResultView
              task={t}
              rowActions={command?.rowActions}
              commands={commands}
              canWrite={canWrite}
              onQueued={onQueued}
              onRunAction={onRunAction}
            />
          ) : events && !rawData ? (
            <EventSequenceView task={t} />
          ) : media && !rawData ? (
            <MediaStreamView task={t} onRecordings={() => setTab("recordings")} canCut={canMark} />
          ) : processList && !rawData ? (
            <ProcessListView
              task={t}
              hostArch={session?.arch}
              onKill={onKillProcess}
              killCommands={killCommands}
              onOpenPath={onOpenPath}
              listCommands={listCommands}
              onDownload={onDownloadFile}
              downloadCommands={downloadCommands}
              onRefresh={onRefreshProcesses}
              refreshCommands={refreshCommands}
            />
          ) : listing && !rawData ? (
            <DirListingView
              listing={listing}
              onOpen={onOpenPath}
              listCommands={listCommands}
              onDownload={onDownloadFile}
              downloadCommands={downloadCommands}
              onUploadHere={onUploadHere}
              uploadCommands={uploadCommands}
              onStream={onStreamFile}
              streamCommands={streamCommands}
              onDelete={onDeletePath}
              deleteCommands={deleteCommands}
              onWalk={onWalkPath}
              walkCommands={walkCommands}
              onOpenInFileBrowser={onOpenInFileBrowser}
            />
          ) : (
            data && (
              <LazyJsonEditor
                value={JSON.stringify(data, null, 2)}
                onChange={noChange}
                readOnly
                fileName={`${t.command}-${t.id.slice(0, 8)}.data.json`}
                aria-label="The task's data as JSON"
                className="min-h-0 flex-1"
              />
            )
          )}
        </div>
      ) : (
        documentQ.data?.minionTask && (
          <LazyJsonEditor
            value={documentQ.data.minionTask.document}
            onChange={noChange}
            readOnly
            fileName={`${t.command}-${t.id.slice(0, 8)}.task.json`}
            aria-label="The task as core keeps it"
            className="min-h-0 flex-1"
          />
        )
      )}
    </div>
  )
}

/** A composite task's status line beside its state, cut to its room: whole on hover, held while hovered (its factory's code changes it as it goes). */
function StatusLine({ status }: { status: string }) {
  const hover = useSteadyTitle(status)
  return (
    <span className="max-w-full min-w-0 truncate text-xs" {...hover}>
      {status}
    </span>
  )
}

function OutputView({
  output,
  loading,
  running,
  empty,
  wrap,
  findSignal,
  notes,
}: {
  output: string
  loading: boolean
  running: boolean
  empty: string
  wrap: boolean
  findSignal: number
  notes: (string | null)[]
}) {
  const box = useRef<HTMLDivElement>(null)
  // A running task's output stays at the bottom as it grows, unless the
  // operator scrolled up to read; a finished one opens at the top.
  const atBottom = useRef(running)
  useLayoutEffect(() => {
    const el = box.current
    if (el && atBottom.current) el.scrollTop = el.scrollHeight
  }, [output])

  // Find: opened by Ctrl+F, closed by Escape.
  const [finding, setFinding] = useState(false)
  const [query, setQuery] = useState("")
  const [current, setCurrent] = useState(0)
  const findInput = useRef<HTMLInputElement>(null)
  const firstSignal = useRef(findSignal)
  useEffect(() => {
    if (findSignal === firstSignal.current) return
    setFinding(true)
    // After the bar renders.
    requestAnimationFrame(() => {
      findInput.current?.focus()
      findInput.current?.select()
    })
  }, [findSignal])

  const matches = useMemo(() => (finding ? findMatches(output, query) : []), [finding, output, query])
  const at = matches.length > 0 ? Math.min(current, matches.length - 1) : -1
  const parts = useMemo(() => (matches.length > 0 ? segments(output, matches, query.length) : null), [output, matches, query.length])

  useEffect(() => {
    if (at < 0) return
    // The output alone scrolls, to put the match in its middle:
    // scrollIntoView would move the page too.
    const el = box.current
    const mark = el?.querySelector<HTMLElement>("[data-current]")
    if (el && mark) {
      const r = mark.getBoundingClientRect()
      const b = el.getBoundingClientRect()
      el.scrollTop += r.top - b.top - (el.clientHeight - r.height) / 2
      if (r.left < b.left || r.right > b.right) el.scrollLeft += r.left - b.left - (el.clientWidth - r.width) / 2
    }
    atBottom.current = false
  }, [at, query])

  const step = (by: 1 | -1) => {
    if (matches.length === 0) return
    setCurrent((at + by + matches.length) % matches.length)
  }
  const onFindKey = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      e.preventDefault()
      step(e.shiftKey ? -1 : 1)
    } else if (e.key === "Escape") {
      e.preventDefault()
      setFinding(false)
    }
  }

  const shownNotes = notes.filter((n): n is string => n !== null)
  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      {finding && (
        <div className="absolute top-2 right-4 z-10 flex items-center gap-1 rounded-md border bg-popover px-2 py-1 shadow-md">
          <SearchIcon className="size-3.5 text-muted-foreground" />
          <input
            ref={findInput}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              setCurrent(0)
            }}
            onKeyDown={onFindKey}
            placeholder="Find in output"
            aria-label="Find in the output"
            spellCheck={false}
            className="w-40 bg-transparent text-xs outline-none"
          />
          <span className="min-w-14 text-right text-xs text-muted-foreground tabular-nums">
            {query === "" ? "" : matches.length === 0 ? "none" : `${at + 1}/${matches.length}${matches.length >= MAX_MATCHES ? "+" : ""}`}
          </span>
          <Button variant="ghost" size="icon-xs" aria-label="Previous match" title="Previous (Shift+Enter)" disabled={matches.length === 0} onClick={() => step(-1)}>
            <ChevronUpIcon />
          </Button>
          <Button variant="ghost" size="icon-xs" aria-label="Next match" title="Next (Enter)" disabled={matches.length === 0} onClick={() => step(1)}>
            <ChevronDownIcon />
          </Button>
          <Button variant="ghost" size="icon-xs" aria-label="Close find" title="Close (Escape)" onClick={() => setFinding(false)}>
            <XIcon />
          </Button>
        </div>
      )}
      <div
        ref={box}
        tabIndex={0}
        aria-label="Output"
        onScroll={(e) => {
          const el = e.currentTarget
          atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 24
        }}
        className="min-h-0 flex-1 overflow-auto outline-none"
      >
        {output === "" ? (
          // Nothing while it is read: a placeholder for a moment is a flicker.
          !loading && (
            <div className="flex h-full flex-col items-center justify-center gap-2 p-6 text-center text-muted-foreground">
              <SquareTerminalIcon className="size-6 opacity-50" />
              <p className="text-sm">{empty}</p>
            </div>
          )
        ) : (
          <pre className={cn("px-3 py-2 font-mono text-xs", wrap ? "break-all whitespace-pre-wrap" : "w-max whitespace-pre")}>
            {parts
              ? parts.map((s, i) =>
                  s.match === undefined ? (
                    s.text
                  ) : (
                    <mark
                      key={i}
                      data-current={s.match === at ? "" : undefined}
                      className={cn("rounded-sm text-inherit", s.match === at ? "bg-amber-400/80 dark:bg-amber-500/70" : "bg-amber-200/70 dark:bg-amber-400/30")}
                    >
                      {s.text}
                    </mark>
                  ),
                )
              : output}
          </pre>
        )}
      </div>
      {shownNotes.length > 0 && <p className="border-t px-3 py-1 text-xs text-muted-foreground">{shownNotes.join(" ")}</p>}
    </div>
  )
}
