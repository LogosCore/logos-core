import { forwardRef, useCallback, useEffect, useMemo, useState, type CSSProperties, type ReactNode } from "react"
import { VirtuosoGrid } from "react-virtuoso"
import {
  ArrowLeftIcon,
  CheckIcon,
  CheckSquareIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  DownloadIcon,
  EyeIcon,
  FilmIcon,
  ImageIcon,
  Loader2Icon,
  SquareIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react"
import { toast } from "sonner"
import { useCanBuild } from "@/components/builds/build-access"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import type { MachineScreenshotsQuery } from "@/graphql/gql/graphql"
import { useFileBrowser } from "@/graphql/hooks/file-browser"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useMachineRecordings, useMachineScreenshots, useMinionTaskSubscription } from "@/graphql/hooks/minion-tasks"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { FileView, type FileViewTab } from "./file-view"
import { DeleteScreenshotButton, DeleteScreenshotDialog } from "./delete-screenshot"
import { RecordingBrowser } from "./recordings-view"
import { mediaSessionLabel, type MediaSession } from "./session-media-label"
import { emptySelection, selectLoaded, selectedIds, selectionIn, toggleSelected, type SessionSelection } from "./session-selection"
import { TabButton } from "./tab-button"

const API_URL = import.meta.env.VITE_API_URL as string
const ALL_SESSIONS = "all"
const SCREENSHOT_GRID = "grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3 px-3"

const ScreenshotGridList = forwardRef<HTMLDivElement, { className?: string; style?: CSSProperties; children?: ReactNode }>(
  function ScreenshotGridList({ className, style, children }, ref) {
    return (
      <div ref={ref} style={style} className={cn(SCREENSHOT_GRID, className)}>
        {children}
      </div>
    )
  },
)

function ScreenshotGridItem({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("min-w-0", className)} {...props} />
}

const ScreenshotGridHeader = () => <div className="h-3" />

type Section = "recordings" | "screenshots"
type ScreenshotFile = MachineScreenshotsQuery["minionFiles"]["screenshots"][number]

export function SessionTaskSubscription({ sessionId }: { sessionId: string }) {
  useMinionTaskSubscription(sessionId)
  return null
}

export function SessionMedia({ sessionId }: { sessionId: string }) {
  const session = useMinionSession(sessionId).data?.minionSession
  const operationId = session?.operationId ?? ""
  const access = useCanBuild(operationId)
  const machineQ = useFileBrowser(sessionId)
  const machine = machineQ.data?.fileBrowser
  const machineKey = machine?.key ?? ""
  const sessions = machine?.sessions ?? []
  const [section, setSection] = useState<Section>("recordings")
  const [sessionFilter, setSessionFilter] = useState(ALL_SESSIONS)
  const selectedSession = sessionFilter === ALL_SESSIONS ? null : sessionFilter
  const recordingsQ = useMachineRecordings(operationId, machineKey, selectedSession)
  const screenshotsQ = useMachineScreenshots(operationId, machineKey, selectedSession)
  const recordingsCount = recordingsQ.data?.pages[0]?.operationRecordings.totalCount
  const screenshotsCount = screenshotsQ.data?.pages[0]?.minionFiles.totalCount

  if (machineQ.isLoading) {
    return (
      <div className="flex flex-1 items-center justify-center text-muted-foreground">
        <Loader2Icon className="size-5 animate-spin" />
      </div>
    )
  }
  if (machineQ.error) {
    return <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{machineQ.error.message}</div>
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {sessions.filter((s) => s.id !== sessionId).map((s) => <SessionTaskSubscription key={s.id} sessionId={s.id} />)}
      <div className="flex shrink-0 items-center gap-1 border-b px-2 py-1">
        <TabButton active={section === "recordings"} onClick={() => setSection("recordings")}>
          <span className="inline-flex items-center gap-1.5">
            Recordings
            {recordingsCount != null && <span className="text-muted-foreground tabular-nums">{recordingsCount}</span>}
          </span>
        </TabButton>
        <TabButton active={section === "screenshots"} onClick={() => setSection("screenshots")}>
          <span className="inline-flex items-center gap-1.5">
            Screenshots
            {screenshotsCount != null && <span className="text-muted-foreground tabular-nums">{screenshotsCount}</span>}
          </span>
        </TabButton>
        <div className="ml-auto">
          <Select value={sessionFilter} onValueChange={(value) => setSessionFilter(value ?? ALL_SESSIONS)}>
            <SelectTrigger size="sm" className="h-6 min-w-40 text-xs" aria-label="Filter media by session">
              <SelectValue>
                {(value: string) => value === ALL_SESSIONS ? "All sessions" : mediaSessionLabel(sessions, value)}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL_SESSIONS}>All sessions</SelectItem>
              {sessions.map((s) => (
                <SelectItem key={s.id} value={s.id}>
                  {mediaSessionLabel(sessions, s.id)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>
      {section === "recordings" ? (
        <MachineRecordings
          query={recordingsQ}
          sessionId={selectedSession}
          sessions={sessions}
          canDelete={access.canWrite}
        />
      ) : (
        <MachineScreenshots
          query={screenshotsQ}
          operationId={operationId}
          machine={machineKey}
          sessionId={selectedSession}
          sessions={sessions}
          canDelete={access.canWrite}
        />
      )}
    </div>
  )
}

function MachineRecordings({
  query: q,
  sessionId,
  sessions,
  canDelete,
}: {
  query: ReturnType<typeof useMachineRecordings>
  sessionId: string | null
  sessions: MediaSession[]
  canDelete: boolean
}) {
  const { fetchNextPage, hasNextPage, isFetchingNextPage } = q
  const recordings = q.data?.pages.flatMap((p) => p.operationRecordings.recordings) ?? []
  return (
    <RecordingBrowser
      recordings={recordings}
      isLoading={q.isLoading}
      error={q.error?.message ?? null}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={() => void fetchNextPage()}
      canDelete={canDelete}
      startedBy={(r) => r.username || r.client}
      origin={(r) => mediaSessionLabel(sessions, r.sessionId)}
      showPreview
      showType
      emptyState={
        <>
          <FilmIcon className="size-8 opacity-50" />
          <p className="text-sm">No recordings {sessionId ? "in this session" : "on this machine"}.</p>
          <p className="max-w-md text-center text-xs">
            Desktop, terminal, audio, and video recordings from every task {sessionId ? "in this session" : "on this machine"} appear here.
          </p>
        </>
      }
    />
  )
}

function MachineScreenshots({
  query: q,
  operationId,
  machine,
  sessionId,
  sessions,
  canDelete,
}: {
  query: ReturnType<typeof useMachineScreenshots>
  operationId: string
  machine: string
  sessionId: string | null
  sessions: MediaSession[]
  canDelete: boolean
}) {
  const { fetchNextPage, hasNextPage, isFetchingNextPage } = q
  const screenshots = useMemo(() => q.data?.pages.flatMap((p) => p.minionFiles.screenshots) ?? [], [q.data])
  const [picked, setPicked] = useState<string | null>(null)
  const [deleting, setDeleting] = useState<ScreenshotFile[]>([])
  const [fileView, setFileView] = useState<FileViewTab>("preview")
  const selectionScope = `${operationId}:${machine}:${sessionId ?? ALL_SESSIONS}`
  const [rawSelection, setSelection] = useState<SessionSelection>(() => emptySelection(selectionScope))
  const selection = selectionIn(rawSelection, selectionScope)
  const deletableOrder = useMemo(
    () => (canDelete ? screenshots.filter((f) => f.kind === "screenshot" && f.state === "COMPLETE").map((f) => f.id) : []),
    [canDelete, screenshots],
  )
  const selected = useMemo(() => selectedIds(selection, deletableOrder), [selection, deletableOrder])
  const selectedSet = useMemo(() => new Set(selected), [selected])
  const selectedFiles = useMemo(() => screenshots.filter((f) => selectedSet.has(f.id)), [screenshots, selectedSet])
  const selecting = selected.length > 0
  const selectedBytes = useMemo(() => selectedFiles.reduce((sum, f) => sum + f.size, 0), [selectedFiles])
  const clearSelection = useCallback(() => setSelection(emptySelection(selectionScope)), [selectionScope])
  const openIndex = screenshots.findIndex((f) => f.id === picked)
  const open = openIndex >= 0 ? screenshots[openIndex] : undefined
  const canGoOlder = openIndex >= 0 && (openIndex + 1 < screenshots.length || hasNextPage)
  const select = useCallback((id: string) => {
    setFileView("preview")
    setPicked(id)
  }, [])

  const goOlder = useCallback(async () => {
    if (openIndex < 0 || isFetchingNextPage) return
    if (openIndex + 1 < screenshots.length) {
      select(screenshots[openIndex + 1].id)
      return
    }
    if (!hasNextPage) return
    try {
      const result = await fetchNextPage()
      if (result.error) throw result.error
      const loaded = result.data?.pages.flatMap((p) => p.minionFiles.screenshots) ?? []
      const next = loaded[openIndex + 1]
      if (next) select(next.id)
    } catch (err) {
      toast.error(errorMessage(err, "Could not load older screenshots"))
    }
  }, [openIndex, screenshots, fetchNextPage, hasNextPage, isFetchingNextPage, select])

  useEffect(() => {
    if (openIndex < 0) return
    for (const f of [screenshots[openIndex - 1], screenshots[openIndex + 1]]) {
      if (!f || f.state !== "COMPLETE") continue
      const image = new Image()
      image.src = screenshotURL(f)
    }
  }, [openIndex, screenshots])

  useEffect(() => {
    if (openIndex < 0 || (fileView !== "preview" && fileView !== "overview")) return
    const onKey = (event: KeyboardEvent) => {
      if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey || isFetchingNextPage) return
      const target = event.target
      if (target instanceof HTMLElement && target.closest("input, textarea, select, [contenteditable]:not([contenteditable='false'])")) return
      if (event.key === "ArrowLeft" && openIndex > 0) {
        event.preventDefault()
        select(screenshots[openIndex - 1].id)
      } else if (event.key === "ArrowRight" && canGoOlder) {
        event.preventDefault()
        void goOlder()
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [canGoOlder, fileView, goOlder, openIndex, isFetchingNextPage, screenshots, select])

  useEffect(() => {
    if (openIndex >= 0 || !selecting || deleting.length > 0) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return
      const target = event.target
      if (target instanceof HTMLElement && target.closest("input, textarea, select, [contenteditable]:not([contenteditable='false'])")) return
      event.preventDefault()
      clearSelection()
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [clearSelection, deleting.length, openIndex, selecting])

  const gridComponents = useMemo(
    () => ({
      List: ScreenshotGridList,
      Item: ScreenshotGridItem,
      Header: ScreenshotGridHeader,
      Footer: () => {
        if (isFetchingNextPage) {
          return (
            <div className="flex items-center justify-center py-4">
              <Loader2Icon className="size-4 animate-spin text-muted-foreground" />
            </div>
          )
        }
        if (!hasNextPage && screenshots.length > 0) {
          return (
            <div className="flex items-center justify-center py-4 text-sm text-muted-foreground">
              No more screenshots to load
            </div>
          )
        }
        return <div className="h-3" />
      },
    }),
    [hasNextPage, isFetchingNextPage, screenshots.length],
  )

  if (open) {
    return (
      <div className="flex min-h-0 flex-1 flex-col p-3">
        <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-md border bg-background">
          <FileView
            key={open.id}
            file={open}
            onViewChange={setFileView}
            end={canDelete ? <DeleteScreenshotButton file={open} onDeleted={() => setPicked(null)} /> : undefined}
            start={
              <div className="flex shrink-0 items-center gap-0.5">
                <Button variant="ghost" size="xs" title="Back to screenshots" aria-label="Back to screenshots" onClick={() => setPicked(null)}>
                  <ArrowLeftIcon />
                  Back
                </Button>
                <span className="mx-1 h-4 border-l" />
                <Button
                  variant="ghost"
                  size="icon-xs"
                  title="Previous screenshot (newer, Left Arrow in Preview or Overview)"
                  aria-label="Previous screenshot"
                  disabled={openIndex === 0 || isFetchingNextPage}
                  onClick={() => select(screenshots[openIndex - 1].id)}
                >
                  <ChevronLeftIcon />
                </Button>
                <span className="min-w-16 text-center text-xs text-muted-foreground tabular-nums">
                  {openIndex + 1} of {screenshots.length}{hasNextPage ? "+" : ""}
                </span>
                <Button
                  variant="ghost"
                  size="icon-xs"
                  title="Next screenshot (older, Right Arrow in Preview or Overview)"
                  aria-label="Next screenshot"
                  disabled={!canGoOlder || isFetchingNextPage}
                  onClick={() => void goOlder()}
                >
                  {isFetchingNextPage ? <Loader2Icon className="animate-spin" /> : <ChevronRightIcon />}
                </Button>
                <span className="ml-2 truncate text-xs text-muted-foreground">{mediaSessionLabel(sessions, open.sessionId)}</span>
              </div>
            }
          />
        </div>
      </div>
    )
  }

  if (q.error) {
    return <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{q.error.message}</div>
  }
  if (q.isLoading) {
    return (
      <div className="flex flex-1 items-center justify-center text-muted-foreground">
        <Loader2Icon className="size-5 animate-spin" />
      </div>
    )
  }
  if (screenshots.length === 0) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center text-muted-foreground">
        <ImageIcon className="size-8 opacity-50" />
        <p className="text-sm">No screenshots {sessionId ? "in this session" : "on this machine"}.</p>
        <p className="max-w-md text-xs">Every screenshot taken by {sessionId ? "this session's" : "the machine's"} tasks appears here.</p>
      </div>
    )
  }
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {selecting && (
        <div className="flex shrink-0 flex-wrap items-center gap-2 border-b bg-muted/40 px-3 py-1.5 text-xs">
          <label className="flex cursor-pointer items-center gap-2 select-none">
            <Checkbox
              aria-label="Select all loaded screenshots"
              checked={deletableOrder.length > 0 && selected.length === deletableOrder.length}
              indeterminate={selected.length > 0 && selected.length < deletableOrder.length}
              onCheckedChange={(on) => setSelection(selectLoaded(selection, deletableOrder, on))}
            />
            <span className="font-medium tabular-nums">
              {selected.length} of {deletableOrder.length} selected
            </span>
          </label>
          <span className="text-muted-foreground tabular-nums">({formatBytes(selectedBytes)})</span>
          <span className="hidden text-muted-foreground sm:inline">· Click previews to toggle, Shift+click for range</span>
          <div className="ml-auto flex items-center gap-1.5">
            <Button variant="destructive" size="xs" onClick={() => setDeleting(selectedFiles)}>
              <Trash2Icon />
              Delete {selectedFiles.length}
            </Button>
            <Button variant="ghost" size="xs" onClick={clearSelection}>
              <XIcon />
              Clear
            </Button>
          </div>
        </div>
      )}
      <VirtuosoGrid
        className="min-h-0 flex-1"
        data={screenshots}
        computeItemKey={(_, f) => f.id}
        increaseViewportBy={400}
        components={gridComponents}
        endReached={() => {
          if (hasNextPage && !isFetchingNextPage) void fetchNextPage()
        }}
        itemContent={(_, f) => {
          const deletable = canDelete && f.kind === "screenshot" && f.state === "COMPLETE"
          const isSelected = selectedSet.has(f.id)
          return (
            <ScreenshotCard
              file={f}
              origin={mediaSessionLabel(sessions, f.sessionId)}
              selected={isSelected}
              selecting={selecting}
              selectedCount={selectedFiles.length}
              onOpen={() => select(f.id)}
              onToggleSelect={deletable ? (shift) => setSelection(toggleSelected(selection, deletableOrder, f.id, shift)) : undefined}
              onDelete={deletable ? () => setDeleting([f]) : undefined}
              onDeleteSelected={isSelected && selectedFiles.length > 1 ? () => setDeleting(selectedFiles) : undefined}
            />
          )
        }}
      />
      <DeleteScreenshotDialog
        files={deleting}
        onOpenChange={(next) => !next && setDeleting([])}
        onDeleted={(deletedIds) => {
          const gone = new Set(deletedIds)
          setDeleting((prev) => prev.filter((f) => !gone.has(f.id)))
          setSelection((prev) => {
            const cur = selectionIn(prev, selectionScope)
            const remaining = cur.ids.filter((id) => !gone.has(id))
            return {
              ...cur,
              ids: remaining,
              all: false,
              anchor: cur.anchor && gone.has(cur.anchor) ? null : cur.anchor,
            }
          })
        }}
      />
    </div>
  )
}

function ScreenshotCard({
  file: f,
  origin,
  selected,
  selecting,
  selectedCount,
  onOpen,
  onToggleSelect,
  onDelete,
  onDeleteSelected,
}: {
  file: ScreenshotFile
  origin: string
  selected: boolean
  selecting: boolean
  selectedCount: number
  onOpen: () => void
  onToggleSelect?: (shift: boolean) => void
  onDelete?: () => void
  onDeleteSelected?: () => void
}) {
  const pixels = f.width != null && f.height != null ? `${f.width} × ${f.height}` : null
  return (
    <ContextMenu>
      <ContextMenuTrigger
        render={
          <div
            className={cn(
              "group relative flex min-w-0 flex-col overflow-hidden rounded-md border bg-card text-left transition-colors",
              selected ? "border-primary ring-2 ring-primary/40" : "hover:border-foreground/30",
            )}
          />
        }
      >
        <button
          type="button"
          className="flex min-w-0 flex-1 cursor-pointer flex-col text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
          onClick={(e) => {
            if (onToggleSelect && (selecting || e.shiftKey || e.ctrlKey || e.metaKey)) {
              onToggleSelect(e.shiftKey)
              return
            }
            onOpen()
          }}
          title={selecting && onToggleSelect ? `${selected ? "Deselect" : "Select"} ${f.name} (Shift+click for range)` : `Open ${f.name}`}
        >
          <div className="flex aspect-video w-full items-center justify-center overflow-hidden bg-muted/40 text-muted-foreground">
            {f.state === "COMPLETE" ? <ScreenshotImage file={f} /> : <ImageIcon className="size-6 opacity-50" />}
          </div>
          <div className="flex w-full min-w-0 flex-col gap-0.5 border-t px-2 py-1.5 text-xs">
            <span className="truncate font-medium" title={f.name}>
              {f.name}
            </span>
            <span className="truncate text-muted-foreground tabular-nums">{formatDateTime(f.doneAt ?? f.createdAt)}</span>
            <span className="truncate text-muted-foreground">{origin}</span>
            <span className="truncate text-muted-foreground">
              {[pixels, f.display, formatBytes(f.size), f.state === "COMPLETE" ? null : f.state.toLowerCase()].filter(Boolean).join(" · ")}
            </span>
          </div>
        </button>
        {onToggleSelect && (
          <button
            type="button"
            role="checkbox"
            aria-checked={selected}
            aria-label={`${selected ? "Deselect" : "Select"} screenshot ${f.name}`}
            title={selected ? `Deselect ${f.name} (Shift+click for range)` : `Select ${f.name} (Shift+click for range)`}
            onClick={(e) => {
              e.stopPropagation()
              onToggleSelect(e.shiftKey)
            }}
            className={cn(
              "absolute top-1.5 left-1.5 flex size-5 cursor-pointer items-center justify-center rounded border shadow-xs transition-opacity focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
              selected
                ? "border-primary bg-primary text-primary-foreground opacity-100"
                : selecting
                  ? "border-foreground/40 bg-background/85 text-transparent opacity-100 backdrop-blur-xs hover:border-foreground"
                  : "border-foreground/40 bg-background/85 text-transparent opacity-0 backdrop-blur-xs group-hover:opacity-100 group-focus-within:opacity-100 hover:border-foreground",
            )}
          >
            <CheckIcon className="size-3.5" />
          </button>
        )}
        {onDelete && !selecting && (
          <Button
            variant="secondary"
            size="icon-xs"
            className="absolute top-1.5 right-1.5 bg-background/85 text-foreground opacity-0 shadow-xs backdrop-blur-xs transition-opacity group-hover:opacity-100 group-focus-within:opacity-100 hover:bg-destructive hover:text-white focus-visible:opacity-100"
            title={`Delete screenshot ${f.name}`}
            aria-label={`Delete screenshot ${f.name}`}
            onClick={onDelete}
          >
            <Trash2Icon />
          </Button>
        )}
      </ContextMenuTrigger>
      <ContextMenuContent>
        <ContextMenuItem onClick={onOpen}>
          <EyeIcon />
          Open
        </ContextMenuItem>
        {f.state === "COMPLETE" && (
          <ContextMenuItem onClick={() => downloadScreenshot(f)}>
            <DownloadIcon />
            Download
          </ContextMenuItem>
        )}
        {onToggleSelect && (
          <ContextMenuItem onClick={() => onToggleSelect(false)}>
            {selected ? <SquareIcon /> : <CheckSquareIcon />}
            {selected ? "Deselect" : "Select"}
          </ContextMenuItem>
        )}
        {(onDeleteSelected || onDelete) && (
          <>
            <ContextMenuSeparator />
            {onDeleteSelected ? (
              <ContextMenuItem variant="destructive" onClick={onDeleteSelected}>
                <Trash2Icon />
                Delete {selectedCount} selected
              </ContextMenuItem>
            ) : (
              onDelete && (
                <ContextMenuItem variant="destructive" onClick={onDelete}>
                  <Trash2Icon />
                  Delete
                </ContextMenuItem>
              )
            )}
          </>
        )}
      </ContextMenuContent>
    </ContextMenu>
  )
}

function screenshotURL(f: ScreenshotFile): string {
  return `${API_URL}/minion-files/${encodeURIComponent(f.id)}`
}

function downloadScreenshot(f: ScreenshotFile) {
  const link = document.createElement("a")
  link.href = screenshotURL(f)
  link.download = f.name
  document.body.appendChild(link)
  link.click()
  link.remove()
}

function ScreenshotImage({ file: f }: { file: ScreenshotFile }) {
  const url = screenshotURL(f)
  const [src, setSrc] = useState(f.thumb ? `${url}?thumb=1` : `${url}?preview=1`)
  const [failed, setFailed] = useState(false)
  if (failed) return <ImageIcon className="size-6 opacity-50" />
  return (
    <img
      src={src}
      alt={f.name}
      loading="lazy"
      className="size-full object-cover transition-transform group-hover:scale-[1.02]"
      onError={() => {
        if (src !== url) setSrc(url)
        else setFailed(true)
      }}
    />
  )
}
