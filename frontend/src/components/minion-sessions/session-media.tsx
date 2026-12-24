import { useCallback, useEffect, useMemo, useState } from "react"
import { ArrowLeftIcon, ChevronLeftIcon, ChevronRightIcon, FilmIcon, ImageIcon, Loader2Icon } from "lucide-react"
import { toast } from "sonner"
import { useCanBuild } from "@/components/builds/build-access"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import type { MinionFileFieldsFragment } from "@/graphql/gql/graphql"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useMinionTaskSubscription, useSessionRecordings, useSessionScreenshots } from "@/graphql/hooks/minion-tasks"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { FileView, type FileViewTab } from "./file-view"
import { RecordingBrowser } from "./recordings-view"
import { TabButton } from "./tab-button"

const API_URL = import.meta.env.VITE_API_URL as string

type Section = "recordings" | "screenshots"

export function SessionTaskSubscription({ sessionId }: { sessionId: string }) {
  useMinionTaskSubscription(sessionId)
  return null
}

export function SessionMedia({ sessionId }: { sessionId: string }) {
  const session = useMinionSession(sessionId).data?.minionSession
  const operationId = session?.operationId ?? ""
  const access = useCanBuild(operationId)
  const [section, setSection] = useState<Section>("recordings")
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex shrink-0 items-center gap-1 border-b px-2 py-1">
        <TabButton active={section === "recordings"} onClick={() => setSection("recordings")}>
          Recordings
        </TabButton>
        <TabButton active={section === "screenshots"} onClick={() => setSection("screenshots")}>
          Screenshots
        </TabButton>
      </div>
      {section === "recordings" ? (
        <SessionRecordings operationId={operationId} sessionId={sessionId} canDelete={access.canWrite} />
      ) : (
        <SessionScreenshots operationId={operationId} sessionId={sessionId} />
      )}
    </div>
  )
}

function SessionRecordings({ operationId, sessionId, canDelete }: { operationId: string; sessionId: string; canDelete: boolean }) {
  const q = useSessionRecordings(operationId, sessionId)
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
      showPreview
      showType
      emptyState={
        <>
          <FilmIcon className="size-8 opacity-50" />
          <p className="text-sm">No recordings in this session.</p>
          <p className="max-w-md text-center text-xs">Desktop, terminal, audio, and video recordings from every task in this session appear here.</p>
        </>
      }
    />
  )
}

function SessionScreenshots({ operationId, sessionId }: { operationId: string; sessionId: string }) {
  const q = useSessionScreenshots(operationId, sessionId)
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
        <p className="text-sm">No screenshots in this session.</p>
        <p className="max-w-md text-xs">Every screenshot taken by this session&apos;s tasks appears here.</p>
      </div>
    )
  }
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-auto p-3">
      <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
        {screenshots.map((f) => (
          <ScreenshotCard key={f.id} file={f} onOpen={() => select(f.id)} />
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

function ScreenshotCard({ file: f, onOpen }: { file: MinionFileFieldsFragment; onOpen: () => void }) {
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
        <span className="truncate text-muted-foreground">
          {[pixels, f.display, formatBytes(f.size), f.state === "COMPLETE" ? null : f.state.toLowerCase()].filter(Boolean).join(" · ")}
        </span>
      </div>
    </button>
  )
}

function screenshotURL(f: MinionFileFieldsFragment): string {
  return `${API_URL}/minion-files/${encodeURIComponent(f.id)}`
}

function ScreenshotImage({ file: f }: { file: MinionFileFieldsFragment }) {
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
