import { useDeferredValue, useEffect, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from "react"
import { useVirtualizer } from "@tanstack/react-virtual"
import {
  ChevronDownIcon,
  ChevronUpIcon,
  CopyIcon,
  FilterIcon,
  LoaderIcon,
  SearchIcon,
  WrapTextIcon,
  XIcon,
} from "lucide-react"
import { usePaneRow } from "@/components/minion-sessions/pane-text"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { highlightTextLine, searchTextLines, splitTextLines } from "./text-search"

// Virtualized plain-text preview rendered as plain React text nodes (no
// dangerouslySetInnerHTML, so XSS-safe without needing a sandboxed iframe).
// Used for plain-text previews and for the "Raw" view of Markdown/CSV files
// inside FilePreviewPane.

export function FileTextPreview({
  url,
  filename,
  wrap,
  onToggleWrap,
  extraTools,
  toolbar,
}: {
  url: string
  filename: string
  wrap: boolean
  onToggleWrap: () => void
  /** Optional extra tools placed before Search (e.g. a Rendered/Raw toggle). */
  extraTools?: ReactNode
  /** Renders the parent's toolbar row with these tools at its end. */
  toolbar?: (tools: ReactNode) => ReactNode
}) {
  const [text, setText] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [query, setQuery] = useState("")
  const deferredQuery = useDeferredValue(query)
  const [matchingOnly, setMatchingOnly] = useState(false)
  const searchInputRef = useRef<HTMLInputElement>(null)
  const scrollRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    let cancelled = false
    const abort = new AbortController()
    void (async () => {
      try {
        const res = await fetch(url, {
          credentials: "same-origin",
          cache: "no-store",
          signal: abort.signal,
        })
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        const body = await res.text()
        if (!cancelled) setText(body)
      } catch (err: unknown) {
        if (!cancelled && !abort.signal.aborted) {
          setError(err instanceof Error ? err.message : "Could not load preview.")
        }
      }
    })()
    return () => {
      cancelled = true
      abort.abort()
    }
  }, [url])

  // Ctrl+F / Cmd+F focuses the preview search input instead of searching the
  // dimmed page behind the modal.
  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === "f") {
        e.preventDefault()
        searchInputRef.current?.focus()
        searchInputRef.current?.select()
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [])

  const lines = useMemo(() => (text === null ? [] : splitTextLines(text)), [text])
  const searched = useMemo(
    () => searchTextLines(lines, deferredQuery, matchingOnly),
    [lines, deferredQuery, matchingOnly],
  )

  const [matchCursor, setMatchCursor] = useState(0)
  const cursorScope = `${deferredQuery}\0${matchingOnly ? "1" : "0"}`
  const [syncedScope, setSyncedScope] = useState(cursorScope)
  if (cursorScope !== syncedScope) {
    setSyncedScope(cursorScope)
    setMatchCursor(0)
  }

  const matchCount = searched.matchRowIndices.length
  const safeCursor = matchCount > 0 ? ((matchCursor % matchCount) + matchCount) % matchCount : 0
  const activeMatchRow = matchCount > 0 ? searched.matchRowIndices[safeCursor] : -1

  const ROW_H = usePaneRow(20)
  const virtualizer = useVirtualizer({
    count: searched.rows.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => ROW_H,
    overscan: 30,
    paddingStart: 6,
    paddingEnd: 6,
    getItemKey: (i) => searched.rows[i].lineNumber,
  })

  useEffect(() => {
    virtualizer.measure()
  }, [virtualizer, wrap, ROW_H])

  useEffect(() => {
    if (deferredQuery.length > 0 && !matchingOnly && activeMatchRow >= 0) {
      virtualizer.scrollToIndex(activeMatchRow, { align: "center" })
    }
  }, [deferredQuery, matchingOnly, activeMatchRow, virtualizer])

  function moveMatch(delta: 1 | -1) {
    if (matchCount === 0) return
    setMatchCursor((c) => (c + delta + matchCount) % matchCount)
  }

  function onSearchKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Enter" && deferredQuery.length > 0 && matchCount > 0 && !matchingOnly) {
      e.preventDefault()
      moveMatch(e.shiftKey ? -1 : 1)
    } else if (e.key === "Escape" && query.length > 0) {
      e.preventDefault()
      e.stopPropagation()
      setQuery("")
    }
  }

  function copyContent() {
    if (text === null) return
    if (matchingOnly && deferredQuery.length > 0) {
      void copyToClipboard(
        searched.rows.map((r) => r.text).join("\n"),
        `${searched.rows.length} matching lines`,
      )
      return
    }
    void copyToClipboard(text, filename)
  }

  const tools = (
    <>
      {extraTools}
      <div className="relative w-44 sm:w-56">
        <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          ref={searchInputRef}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={onSearchKeyDown}
          placeholder="Search (Ctrl+F)"
          aria-label="Search text preview"
          className={cn("h-6 pl-7 font-mono text-xs", query && "pr-6")}
        />
        {query && (
          <button
            type="button"
            onClick={() => setQuery("")}
            aria-label="Clear search"
            className="absolute top-1/2 right-1.5 -translate-y-1/2 cursor-pointer text-muted-foreground hover:text-foreground"
          >
            <XIcon className="size-3.5" />
          </button>
        )}
      </div>
      {deferredQuery.length > 0 && (
        <span className="flex items-center gap-0.5 text-xs text-muted-foreground tabular-nums">
          {matchCount === 0 ? (
            <span className="px-1">0</span>
          ) : matchingOnly ? (
            <span className="px-1">{matchCount.toLocaleString("en-US")}</span>
          ) : (
            <>
              <span className="px-1">
                {(safeCursor + 1).toLocaleString("en-US")}/{matchCount.toLocaleString("en-US")}
              </span>
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                onClick={() => moveMatch(-1)}
                title="Previous match (Shift+Enter)"
                aria-label="Previous match"
              >
                <ChevronUpIcon />
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                onClick={() => moveMatch(1)}
                title="Next match (Enter)"
                aria-label="Next match"
              >
                <ChevronDownIcon />
              </Button>
            </>
          )}
        </span>
      )}
      <Button
        type="button"
        variant={matchingOnly ? "secondary" : "ghost"}
        size="icon-xs"
        aria-pressed={matchingOnly}
        onClick={() => setMatchingOnly((m) => !m)}
        title="Show only matching lines"
        aria-label="Show only matching lines"
      >
        <FilterIcon />
      </Button>
      <Button
        type="button"
        variant={wrap ? "secondary" : "ghost"}
        size="icon-xs"
        aria-pressed={wrap}
        onClick={onToggleWrap}
        title={wrap ? "Disable line wrap" : "Wrap long lines"}
        aria-label={wrap ? "Disable line wrap" : "Wrap long lines"}
      >
        <WrapTextIcon />
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon-xs"
        disabled={text === null}
        onClick={copyContent}
        title={
          matchingOnly && deferredQuery.length > 0
            ? `Copy ${searched.rows.length} matching lines`
            : `Copy ${filename}`
        }
        aria-label="Copy text"
      >
        <CopyIcon />
      </Button>
    </>
  )

  const gutterChars = Math.max(3, String(lines.length).length)
  const virtualItems = virtualizer.getVirtualItems()

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {toolbar ? (
        toolbar(tools)
      ) : (
        <div className="flex min-h-8 flex-wrap items-center justify-end gap-1 border-b px-2 py-1">{tools}</div>
      )}
      {error !== null ? (
        <div className="flex min-h-0 flex-1 items-center justify-center p-4 text-sm text-red-600 dark:text-red-400">
          Could not load preview ({error}).
        </div>
      ) : text === null ? (
        <div className="flex min-h-0 flex-1 items-center justify-center gap-2 p-4 text-sm text-muted-foreground">
          <LoaderIcon className="size-4 animate-spin" />
          Loading preview…
        </div>
      ) : lines.length === 0 ? (
        <div className="flex min-h-0 flex-1 items-center justify-center p-4 text-sm text-muted-foreground">
          This file is empty.
        </div>
      ) : searched.rows.length === 0 ? (
        <div className="flex min-h-0 flex-1 items-center justify-center p-4 text-sm text-muted-foreground">
          No matching lines.
        </div>
      ) : (
        <>
          <div ref={scrollRef} className="min-h-0 flex-1 overflow-auto font-mono text-xs leading-5">
            <div className="relative min-w-full" style={{ height: virtualizer.getTotalSize() }}>
              {virtualItems.map((item) => {
                const row = searched.rows[item.index]
                const isCurrent = !matchingOnly && item.index === activeMatchRow
                const segments =
                  row.matched && deferredQuery.length > 0 ? highlightTextLine(row.text, deferredQuery) : null
                return (
                  <div
                    key={item.key}
                    ref={wrap ? virtualizer.measureElement : undefined}
                    data-index={item.index}
                    className={cn(
                      "absolute top-0 left-0 flex items-baseline gap-3 px-3 hover:bg-muted/50",
                      wrap ? "w-full whitespace-pre-wrap break-all" : "min-w-full w-max whitespace-pre",
                      isCurrent && "bg-amber-500/15 hover:bg-amber-500/20",
                    )}
                    style={{
                      transform: `translateY(${item.start}px)`,
                      ...(wrap ? {} : { height: ROW_H }),
                    }}
                  >
                    <span
                      className="shrink-0 text-right text-muted-foreground/60 tabular-nums select-none"
                      style={{ width: `${gutterChars}ch` }}
                    >
                      {row.lineNumber}
                    </span>
                    <span className="min-w-0 flex-1">
                      {segments
                        ? segments.map((seg, idx) =>
                            seg.hit ? (
                              <mark
                                key={idx}
                                className={cn(
                                  "rounded-xs px-0.5 text-foreground",
                                  isCurrent
                                    ? "bg-amber-500/50 dark:bg-amber-400/45"
                                    : "bg-amber-500/25 dark:bg-amber-400/25",
                                )}
                              >
                                {seg.text}
                              </mark>
                            ) : (
                              <span key={idx}>{seg.text}</span>
                            ),
                          )
                        : row.text || "\u00A0"}
                    </span>
                  </div>
                )
              })}
            </div>
          </div>
          <div className="flex min-h-7 flex-wrap items-center justify-between gap-2 border-t px-3 py-1 font-mono text-xs text-muted-foreground tabular-nums">
            <span>
              {matchingOnly && deferredQuery.length > 0
                ? `${searched.rows.length.toLocaleString("en-US")} of ${lines.length.toLocaleString("en-US")} lines`
                : `${lines.length.toLocaleString("en-US")} ${lines.length === 1 ? "line" : "lines"}`}
            </span>
            {deferredQuery.length > 0 && searched.totalMatches > 0 && (
              <span>
                {searched.totalMatches.toLocaleString("en-US")}{" "}
                {searched.totalMatches === 1 ? "match" : "matches"}
              </span>
            )}
          </div>
        </>
      )}
    </div>
  )
}
