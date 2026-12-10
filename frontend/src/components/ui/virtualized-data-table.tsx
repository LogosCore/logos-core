import { useMemo, useRef, useState, type ReactNode } from "react"
import { Virtuoso, type VirtuosoHandle } from "react-virtuoso"
import { ArrowDownIcon, LoaderIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { PLACEHOLDER_DELAY_MS, useDelayedFlag } from "@/hooks/use-delayed-flag"
import { cn } from "@/lib/utils"

// Shared shell for every infinite-scrolling entity table (credentials,
// hashes, hosts, operations, users, sessions). Owns the chrome and the
// pagination mechanics — card border, fixed grid header, loading
// placeholders, empty state, Virtuoso wiring, and the loading/end-of-list
// footer — so the per-entity components only describe their columns and
// rows. The placeholders wait PLACEHOLDER_DELAY_MS: every search and filter
// change loads a new first page, and shown at once they flashed on and off
// for each quick one. Until then the table is just empty.
//
// Rows are rendered by the caller (some are buttons, some plain divs, some
// wrapped in context menus); use `dataTableRowClass(gridCols)` so the row
// grid stays aligned with the header.

const SKELETON_ROWS = 5

interface VirtualizedDataTableProps<T> {
  items: T[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  // Tailwind grid template class, e.g. "grid-cols-[2fr_1fr_140px]". Must be
  // the same value passed to dataTableRowClass by renderRow.
  gridCols: string
  // The grid's columns as CSS (grid-template-columns), for columns only
  // known at run time (a class Tailwind never saw is not built): the header
  // takes it, and renderRow's rows take the same in their style.
  gridTemplate?: string
  // Header cells, one element per column, in column order; none: no header
  // row (a plain list).
  header?: ReactNode
  renderRow: (item: T, index: number) => ReactNode
  // Rendered inside the standard centered empty container — typically an
  // icon plus a short message.
  emptyState: ReactNode
  // Plural noun for the end-of-list footer: "No more {entityNoun} to load".
  entityNoun: string
  // false: no such footer at the end (a plain list); the spinner while the
  // next page loads stays.
  endNote?: boolean
  // Drawn straight in its pane (a task's view), edge to edge: no card around
  // it, no border or rounding of its own.
  bare?: boolean
  // Wider than its pane, it scrolls sideways rather than squeezing its
  // columns: how narrow it goes is its grid's (gridCols with min-w-min:
  // the sum of its tracks' minimums, rows and header alike). The header
  // follows the rows; both keep room for the vertical scrollbar, so they
  // are the same width and stay aligned to the right end.
  scrollX?: boolean
  // The newest at the bottom, as a chat: items run oldest first, the list
  // opens at its end and follows items added there while it is at the end,
  // and the next page (older items) loads as it scrolls to the top, put
  // before the rest without moving what is shown. firstItemIndex goes down
  // by as many as that page held; listKey changes when the items are a new
  // set rather than more of them (a filter), which opens it at the end again.
  newestLast?: { firstItemIndex: number; listKey: string }
}

export function VirtualizedDataTable<T>({
  items,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  gridCols,
  gridTemplate,
  header,
  renderRow,
  emptyState,
  entityNoun,
  bare = false,
  scrollX = false,
  endNote = true,
  newestLast,
}: VirtualizedDataTableProps<T>) {
  const headerRef = useRef<HTMLDivElement>(null)
  const listRef = useRef<VirtuosoHandle>(null)
  const [atBottom, setAtBottom] = useState(true)
  const slowLoad = useDelayedFlag(isLoading, PLACEHOLDER_DELAY_MS)
  const showEmpty = !isLoading && items.length === 0
  const showList = !isLoading && items.length > 0

  // Memoized so Virtuoso sees a stable Footer reference — a fresh component
  // identity per render would remount the footer DOM on every state change.
  const itemCount = items.length
  const reversed = newestLast !== undefined
  const components = useMemo(() => {
    // Where the next page comes in: the end, or the top when the newest are last.
    const PageEdge = () => {
      if (isFetchingNextPage) {
        return (
          <div className="flex items-center justify-center py-4">
            <LoaderIcon className="size-4 animate-spin" />
          </div>
        )
      }
      if (endNote && !hasNextPage && itemCount > 0) {
        return (
          <div className="flex items-center justify-center py-4 text-sm text-muted-foreground">
            {reversed ? `No earlier ${entityNoun}` : `No more ${entityNoun} to load`}
          </div>
        )
      }
      return null
    }
    return reversed ? { Header: PageEdge } : { Footer: PageEdge }
  }, [isFetchingNextPage, hasNextPage, itemCount, entityNoun, endNote, reversed])
  const loadNext = () => {
    if (hasNextPage && !isFetchingNextPage) fetchNextPage()
  }

  return (
    <div className={cn("flex min-h-0 flex-1 flex-col overflow-hidden", !bare && "rounded-lg border bg-card")}>
      {header !== undefined && (
        <div ref={headerRef} className={cn("shrink-0 border-b bg-muted/50", scrollX && "overflow-hidden [scrollbar-gutter:stable]")}>
          <div
            className={`grid ${gridCols} gap-3 px-4 py-2 text-xs font-medium text-muted-foreground uppercase tracking-wide`}
            style={gridTemplate ? { gridTemplateColumns: gridTemplate } : undefined}
          >
            {header}
          </div>
        </div>
      )}

      {slowLoad && (
        <div className="space-y-3 p-4 animate-in duration-200 fade-in-0">
          {Array.from({ length: SKELETON_ROWS }).map((_, i) => (
            <Skeleton key={i} className="h-12 w-full" />
          ))}
        </div>
      )}

      {showEmpty && (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 py-16 text-muted-foreground">
          {emptyState}
        </div>
      )}

      {showList && (
        <div className="relative flex min-h-0 flex-1 flex-col">
          <Virtuoso
            key={newestLast?.listKey}
            ref={listRef}
            data={items}
            {...(newestLast
              ? {
                  firstItemIndex: newestLast.firstItemIndex,
                  initialTopMostItemIndex: { index: "LAST" as const, align: "end" as const },
                  startReached: loadNext,
                  followOutput: (bottom: boolean) => (bottom ? ("auto" as const) : false),
                  atBottomStateChange: setAtBottom,
                  atBottomThreshold: 24,
                }
              : { endReached: loadNext })}
            overscan={200}
            style={scrollX ? { height: "100%", scrollbarGutter: "stable" } : { height: "100%" }}
            onScroll={
              scrollX
                ? (e) => {
                    if (headerRef.current) headerRef.current.scrollLeft = e.currentTarget.scrollLeft
                  }
                : undefined
            }
            className="min-h-0 flex-1"
            itemContent={(index, item) => renderRow(item, index - (newestLast?.firstItemIndex ?? 0))}
            components={components}
          />
          {newestLast && !atBottom && (
            <Button
              size="xs"
              variant="secondary"
              className="absolute right-5 bottom-3 shadow-md"
              onClick={() => listRef.current?.scrollToIndex({ index: "LAST", align: "end" })}
            >
              <ArrowDownIcon />
              Latest
            </Button>
          )}
        </div>
      )}
    </div>
  )
}

// Canonical row classes. `w-full text-left` only matters for button rows but
// is harmless on divs, so every row shares one string and stays aligned with
// the header grid.
export function dataTableRowClass(gridCols: string, className?: string): string {
  return cn(
    `grid ${gridCols} w-full items-center gap-3 border-b px-4 py-2 text-left text-sm transition-colors hover:bg-muted/50`,
    className,
  )
}
