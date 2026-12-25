import { useCallback, useEffect, useMemo, useState } from "react"
import { ArrowLeftIcon, ChevronLeftIcon, ChevronRightIcon, FilmIcon, ImageIcon, Loader2Icon } from "lucide-react"
import { toast } from "sonner"
import { useCanBuild } from "@/components/builds/build-access"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import type { MachineScreenshotsQuery } from "@/graphql/gql/graphql"
import { useFileBrowser } from "@/graphql/hooks/file-browser"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useMachineRecordings, useMachineScreenshots, useMinionTaskSubscription } from "@/graphql/hooks/minion-tasks"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { FileView, type FileViewTab } from "./file-view"
import { DeleteScreenshotButton } from "./delete-screenshot"
import { RecordingBrowser } from "./recordings-view"
import { mediaSessionLabel, type MediaSession } from "./session-media-label"
import { TabButton } from "./tab-button"

const API_URL = import.meta.env.VITE_API_URL as string
const ALL_SESSIONS = "all"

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
  const sessions = machine?.sessions ?? []
  const [section, setSection] = useState<Section>("recordings")
  const [sessionFilter, setSessionFilter] = useState(ALL_SESSIONS)
  const selectedSession = sessionFilter === ALL_SESSIONS ? null : sessionFilter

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
          Recordings
        </TabButton>
        <TabButton active={section === "screenshots"} onClick={() => setSection("screenshots")}>
          Screenshots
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
          operationId={operationId}
          machine={machine?.key ?? ""}
          sessionId={selectedSession}
          sessions={sessions}
          canDelete={access.canWrite}
        />
      ) : (
        <MachineScreenshots operationId={operationId} machine={machine?.key ?? ""} sessionId={selectedSession} sessions={sessions} canDelete={access.canWrite} />
      )}
    </div>
  )
}

function MachineRecordings({
  operationId,
  machine,
  sessionId,
  sessions,
  canDelete,
}: {
  operationId: string
  machine: string
  sessionId: string | null
  sessions: MediaSession[]
  canDelete: boolean
}) {
  const q = useMachineRecordings(operationId, machine, sessionId)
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
  operationId,
  machine,
  sessionId,
  sessions,
  canDelete,
}: {
  operationId: string
  machine: string
  sessionId: string | null
  sessions: MediaSession[]
  canDelete: boolean
}) {
  const q = useMachineScreenshots(operationId, machine, sessionId)
  const { fetchNextPage, hasNextPage, isFetchingNextPage } = q
  const screenshots = useMemo(() => q.data?.pages.flatMap((p) => p.minionFiles.screenshots) ?? [], [q.data])
  const [picked, setPicked] = useState<string | null>(null)
  const [fileView, setFileView] = useState<FileViewTab>("preview")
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
    <div className="flex min-h-0 flex-1 flex-col overflow-auto p-3">
      <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
        {screenshots.map((f) => (
          <ScreenshotCard key={f.id} file={f} origin={mediaSessionLabel(sessions, f.sessionId)} onOpen={() => select(f.id)} />
        ))}
      </div>
      {hasNextPage && (
        <div className="flex justify-center py-4">
          <Button variant="outline" size="sm" disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
            {isFetchingNextPage && <Loader2Icon className="animate-spin" />}
            Load more
          </Button>
        </div>
      )}
    </div>
  )
}

function ScreenshotCard({ file: f, origin, onOpen }: { file: ScreenshotFile; origin: string; onOpen: () => void }) {
  const pixels = f.width != null && f.height != null ? `${f.width} × ${f.height}` : null
  return (
    <button
      type="button"
      className="group flex min-w-0 cursor-pointer flex-col overflow-hidden rounded-md border bg-card text-left hover:border-foreground/30"
      onClick={onOpen}
      title={`Open ${f.name}`}
    >
      <div className="flex aspect-video items-center justify-center overflow-hidden bg-muted/40 text-muted-foreground">
        {f.state === "COMPLETE" ? <ScreenshotImage file={f} /> : <ImageIcon className="size-6 opacity-50" />}
      </div>
      <div className="flex min-w-0 flex-col gap-0.5 border-t px-2 py-1.5 text-xs">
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
  )
}

function screenshotURL(f: ScreenshotFile): string {
  return `${API_URL}/minion-files/${encodeURIComponent(f.id)}`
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
