import { memo, useCallback, useLayoutEffect, useMemo, useRef, useState } from "react"
import { useVirtualizer } from "@tanstack/react-virtual"
import { ArrowDownToLineIcon, ChevronRightIcon, ChevronsDownUpIcon, ChevronsUpDownIcon, CopyIcon, DownloadIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { downloadBlob } from "@/lib/file-export"
import { useNow } from "@/hooks/use-now"
import { cn } from "@/lib/utils"
import { formatTime } from "@/lib/date-format"
import { isUnfinished, useBuildLog } from "@/graphql/hooks/builds"
import { BuildPipeline, StageIcon } from "@/components/builds/build-pipeline"
import {
  buildLogRows,
  logSections,
  logText,
  missingText,
  openByDefault,
  type BuildLogRow,
  type LogSection,
} from "@/components/builds/build-log"
import { BuildNotices, Section } from "@/components/builds/build-detail-parts"
import type { BuildRecord } from "@/components/builds/build-record"

/**
 * The build modal's Pipeline tab: how the build went. Its stages on the
 * dotted canvas (the build's state and time are in the modal's header), the
 * error and the factory's warnings, and its log by step under them, filling
 * what is left. It changes as the build runs (the build query and the log
 * poll while it does).
 */
export function BuildRun({ build: b }: { build: BuildRecord }) {
  const running = isUnfinished(b.state)
  return (
    <div className="flex h-full min-w-0 flex-col gap-6 px-4 py-6">
      <Section title="Pipeline" className="dot-grid">
        <div className="py-3">
          <LiveBuildPipeline stages={b.stages} />
        </div>
      </Section>

      <BuildNotices build={b} />

      <BuildLog key={b.id} build={b} running={running} />
    </div>
  )
}

/** The pipeline, timing a running stage on the shared clock: a tick re-renders it, not the tab. */
function LiveBuildPipeline({ stages }: { stages: BuildRecord["stages"] }) {
  const now = useNow()
  return <BuildPipeline stages={stages} now={now} />
}

/**
 * The build's log by step, as the factory wrote it: a section for each step
 * that wrote lines, in the plan's order, with its state and line count; the
 * running or failed step open, the others a click away. While at the bottom
 * it stays at the end as lines come in, until the reader scrolls up to read;
 * scrolling back to the end (or clicking Latest) follows again. A factory
 * that sends its log with its result gives one section of it, without steps
 * or times.
 */
function BuildLog({ build: b, running }: { build: BuildRecord; running: boolean }) {
  const log = useBuildLog(b.id, running)
  const sections = useMemo(() => logSections(log.lines, b.stages), [log.lines, b.stages])
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const [follow, setFollow] = useState(true)
  const isOpen = useCallback((s: LogSection) => open[s.id] ?? openByDefault(s, sections), [open, sections])
  const allOpen = sections.every(isOpen)
  const rows = useMemo(() => buildLogRows(log, sections, isOpen), [log, sections, isOpen])
  const box = useRef<HTMLDivElement>(null)
  const lines = log.lines.length

  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => box.current,
    estimateSize: (i) => (rows[i].kind === "line" ? 20 : 28),
    overscan: 25,
    paddingStart: 4,
    paddingEnd: 4,
    getItemKey: (i) => rows[i].key,
  })
  const totalSize = virtualizer.getTotalSize()

  useLayoutEffect(() => {
    const el = box.current
    if (el && follow) el.scrollTop = el.scrollHeight
  }, [follow, rows.length, totalSize])

  const toggleSection = useCallback((id: string, currentlyOpen: boolean) => {
    if (!currentlyOpen) setFollow(false)
    setOpen((o) => ({ ...o, [id]: !currentlyOpen }))
  }, [])

  const text = () => logText(log, sections)
  const fileName = `${b.id}.log`
  return (
    <section className="flex min-h-72 flex-1 flex-col">
      <div className="mb-1 flex min-h-5 items-center gap-2">
        <h2 className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Build log</h2>
        <span className="truncate text-xs text-muted-foreground">
          {log.live || lines === 0 ? "the factory's output, by step" : "the factory's output with its result, its last 64 KiB"}
        </span>
        <Button
          variant="ghost"
          size="icon-xs"
          className="ml-auto"
          title={allOpen ? "Collapse all steps" : "Expand all steps"}
          aria-label={allOpen ? "Collapse all steps" : "Expand all steps"}
          disabled={sections.length < 2}
          onClick={() => {
            if (!allOpen) setFollow(false)
            setOpen(Object.fromEntries(sections.map((s) => [s.id, !allOpen])))
          }}
        >
          {allOpen ? <ChevronsDownUpIcon /> : <ChevronsUpDownIcon />}
        </Button>
        <Button
          variant="ghost"
          size="icon-xs"
          title="Copy the log"
          aria-label="Copy the log"
          disabled={lines === 0}
          onClick={() => void copyToClipboard(text(), "log")}
        >
          <CopyIcon />
        </Button>
        <Button
          variant="ghost"
          size="icon-xs"
          title={`Download as ${fileName}`}
          aria-label="Download the log"
          disabled={lines === 0}
          onClick={() => downloadBlob(text(), fileName, "text/plain")}
        >
          <DownloadIcon />
        </Button>
      </div>
      {lines > 0 ? (
        <div className="relative flex min-h-0 flex-1 flex-col">
          <div
            ref={box}
            onScroll={(e) => {
              const el = e.currentTarget
              setFollow(el.scrollHeight - el.scrollTop - el.clientHeight < 24)
            }}
            // A card on the tab's ground, as the pipeline is (RecordModalBody's cards).
            className="min-h-0 flex-1 overflow-auto rounded-xl border bg-card font-mono text-xs leading-5"
          >
            <div className="relative w-full" style={{ height: totalSize }}>
              {virtualizer.getVirtualItems().map((item) => (
                <BuildLogRowView
                  key={item.key}
                  row={rows[item.index]}
                  index={item.index}
                  top={item.start}
                  measure={virtualizer.measureElement}
                  onToggle={toggleSection}
                />
              ))}
            </div>
          </div>
          {!follow && (
            <Button
              size="sm"
              className="absolute right-5 bottom-3 shadow-md"
              onClick={() => setFollow(true)}
            >
              <ArrowDownToLineIcon />
              Latest
            </Button>
          )}
        </div>
      ) : (
        <div className="flex flex-1 items-center justify-center rounded-xl border bg-card text-sm text-muted-foreground">
          {running ? "No output yet." : "The factory sent no output."}
        </div>
      )}
    </section>
  )
}

const BuildLogRowView = memo(function BuildLogRowView({
  row,
  index,
  top,
  measure,
  onToggle,
}: {
  row: BuildLogRow
  index: number
  top: number
  measure: (el: Element | null) => void
  onToggle: (id: string, currentlyOpen: boolean) => void
}) {
  if (row.kind === "trimmed") {
    return (
      <div
        ref={measure}
        data-index={index}
        className="absolute top-0 left-0 w-full px-3 py-1 text-muted-foreground italic"
        style={{ transform: `translateY(${top}px)` }}
      >
        … {row.trimmed} earlier lines dropped: core keeps a build&apos;s last 8 MiB
      </div>
    )
  }

  if (row.kind === "header") {
    const s = row.section
    return (
      <div
        ref={measure}
        data-index={index}
        className="absolute top-0 left-0 w-full"
        style={{ transform: `translateY(${top}px)` }}
      >
        <button
          type="button"
          onClick={() => onToggle(s.id, row.open)}
          aria-expanded={row.open}
          className="flex w-full min-w-0 items-center gap-2 px-2 py-1 text-left font-sans text-sm hover:bg-muted"
        >
          <ChevronRightIcon className={cn("size-4 shrink-0 text-muted-foreground transition-transform", row.open && "rotate-90")} />
          {s.state ? <StageIcon state={s.state} /> : <span className="size-4 shrink-0" />}
          <span className="truncate">{s.label}</span>
          <span className="ml-auto shrink-0 text-xs text-muted-foreground tabular-nums">
            {s.count} {s.count === 1 ? "line" : "lines"}
          </span>
        </button>
      </div>
    )
  }

  const l = row.line
  return (
    <div
      ref={measure}
      data-index={index}
      className={cn("absolute top-0 left-0 w-full", row.indented && "pl-6", row.lastInSection && "pb-1")}
      style={{ transform: `translateY(${top}px)` }}
    >
      {l.missing != null ? (
        <div className="px-3 text-muted-foreground italic">{missingText(l.missing)}</div>
      ) : (
        <div className="flex gap-3 px-3">
          {l.at && <span className="shrink-0 text-muted-foreground/70 tabular-nums select-none">{formatTime(l.at)}</span>}
          <span className="min-w-0 break-words whitespace-pre-wrap">{l.text}</span>
        </div>
      )}
    </div>
  )
})
