import { useMemo, useState, type CSSProperties } from "react"
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  ChartNoAxesGanttIcon,
  MonitorDotIcon,
  PinIcon,
  SquareTerminalIcon,
} from "lucide-react"
import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Button } from "@/components/ui/button"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { ErrorBanner } from "@/components/ui/error-banner"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { SearchInput } from "@/components/ui/search-input"
import { SortableHeader } from "@/components/ui/sortable-header"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import type { MinionSessionFieldsFragment } from "@/graphql/gql/graphql"
import { isUnfinished, useFactoryIcons } from "@/graphql/hooks/builds"
import { useInfiniteMinionSessions, useSetMinionSessionArchived } from "@/graphql/hooks/minion-sessions"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useDebounced } from "@/hooks/use-debounced"
import { useRecordModals } from "@/hooks/use-record-modals"
import type { DataTableSort } from "@/lib/data-table-sort"
import { cn } from "@/lib/utils"
import { SessionCell, type CellContext } from "@/components/minion-sessions/session-cells"
import { markColorVars, markRowClass } from "@/components/minion-sessions/session-mark-colors"
import { addressMatcher, shownAddress } from "@/components/minion-sessions/sessions-layout"
import { useInteractWithSession } from "@/components/minion-sessions/use-interact"
import { buildSessionsFilter, type BuildRecord } from "./build-record"

type BuildSessionSortField = "" | "number" | "lastSeen" | "host" | "user" | "os" | "proc" | "opened"

const DEFAULT_SORT: DataTableSort<BuildSessionSortField> = { field: "", direction: "DESC" }

const GRID_COLS =
  "min-w-[56rem] grid-cols-[5.5rem_minmax(7.5rem,1fr)_minmax(9rem,1.4fr)_minmax(8rem,1.2fr)_5.5rem_minmax(8rem,1.2fr)_9.5rem_7.25rem]"

/**
 * A build's minion sessions (its modal's Sessions tab): active or archived,
 * searched and sorted by core. Clicking a row opens the session's details
 * modal over the build modal (Back returns here); Interact jumps straight to
 * the session's console on the Sessions page.
 */
export function BuildSessions({
  build,
  canWrite,
  activeCount,
  archivedCount,
  onAllowNewSessions,
}: {
  build: Pick<BuildRecord, "id" | "operationId" | "allowNewSessions" | "state">
  canWrite: boolean
  activeCount?: number
  archivedCount?: number
  onAllowNewSessions?: () => void
}) {
  const modals = useRecordModals()
  const interact = useInteractWithSession()
  const icons = useFactoryIcons()
  const setSessionArchived = useSetMinionSessionArchived()
  const [archived, setArchived] = useState(false)
  const [searchText, setSearchText] = useState("")
  const [sort, setSort] = useState<DataTableSort<BuildSessionSortField>>(DEFAULT_SORT)
  const debouncedSearch = useDebounced(searchText, searchText.trim() === "" ? 0 : 200)
  const searchTerm = debouncedSearch.trim() || null

  const filters = useMemo(() => buildSessionsFilter(build.id), [build.id])
  const sortParam = useMemo(
    () => (sort.field ? { column: sort.field, direction: sort.direction } : null),
    [sort.field, sort.direction],
  )

  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteMinionSessions({
    operationId: build.operationId,
    archived,
    folderId: null,
    search: searchTerm,
    filters,
    sort: sortParam,
  })
  const sessions = useConnectionNodes(data, (p) => p.minionSessions)

  const matchAddress = useMemo(() => addressMatcher(filters, searchTerm), [filters, searchTerm])
  const cellCtx = useMemo<CellContext>(
    () => ({
      icons,
      matchAddress,
      openConsole: (s) => interact({ id: s.id, operationId: s.operationId }),
    }),
    [icons, matchAddress, interact],
  )

  async function toggleArchive(s: MinionSessionFieldsFragment) {
    const next = !s.archived
    try {
      await setSessionArchived.mutateAsync({ id: s.id, archived: next })
      toast.success(next ? `Session #${s.number} archived` : `Session #${s.number} restored`)
    } catch (err) {
      toast.error(next ? "Could not archive session" : "Could not restore session", {
        description: errorMessage(err, "Request failed"),
      })
    }
  }

  const emptySubtitle = archived
    ? undefined
    : isUnfinished(build.state)
      ? "Once the build finishes and its minion runs on a host, its sessions appear here."
      : build.state !== "SUCCEEDED"
        ? "This build did not produce an artifact that opens sessions."
        : !build.allowNewSessions
          ? "New sessions from this build are turned off."
          : (archivedCount ?? 0) > 0
            ? "All sessions from this build are currently archived."
            : "Deploy and run this build's artifact (or connect a target) to open a session."

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <SearchInput value={searchText} onValueChange={setSearchText} placeholder="Search sessions..." />
        <Tabs
          value={archived ? "archived" : "active"}
          onValueChange={(v) => setArchived(v === "archived")}
          className="gap-0"
        >
          <TabsList size="sm">
            <TabsTrigger value="active">
              Active
              {activeCount !== undefined && (
                <span className="text-muted-foreground tabular-nums">{activeCount}</span>
              )}
            </TabsTrigger>
            <TabsTrigger value="archived">
              Archived
              {archivedCount !== undefined && (
                <span className="text-muted-foreground tabular-nums">{archivedCount}</span>
              )}
            </TabsTrigger>
          </TabsList>
        </Tabs>
        {!build.allowNewSessions && (
          <div className="ml-auto flex items-center gap-2 text-xs">
            <span className="text-amber-700 dark:text-amber-400">New sessions turned off</span>
            {canWrite && onAllowNewSessions && (
              <Button variant="outline" size="xs" onClick={onAllowNewSessions}>
                Allow new sessions
              </Button>
            )}
          </div>
        )}
      </div>

      {error ? (
        <ErrorBanner>{error.message}</ErrorBanner>
      ) : (
        <VirtualizedDataTable
          scrollX
          items={sessions}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={() => void fetchNextPage()}
          gridCols={GRID_COLS}
          entityNoun="sessions"
          header={
            <>
              <SortableHeader label="#" field="number" sort={sort} onSortChange={setSort} initialDirection="DESC" />
              <SortableHeader
                label="Last seen"
                field="lastSeen"
                sort={sort}
                onSortChange={setSort}
                initialDirection="DESC"
              />
              <SortableHeader label="Host" field="host" sort={sort} onSortChange={setSort} />
              <SortableHeader label="User" field="user" sort={sort} onSortChange={setSort} />
              <SortableHeader label="OS" field="os" sort={sort} onSortChange={setSort} />
              <SortableHeader label="Process" field="proc" sort={sort} onSortChange={setSort} />
              <SortableHeader
                label="Opened"
                field="opened"
                sort={sort}
                onSortChange={setSort}
                initialDirection="DESC"
              />
              <div />
            </>
          }
          emptyState={
            searchTerm ? (
              <p className="text-sm">No sessions match the search.</p>
            ) : (
              <>
                <MonitorDotIcon className="size-8 opacity-50" />
                <p className="text-sm">
                  {archived ? "No archived sessions for this build." : "No active sessions for this build."}
                </p>
                {emptySubtitle && <p className="max-w-md text-center text-xs">{emptySubtitle}</p>}
              </>
            )
          }
          renderRow={(s) => {
            const addr = s.peerAddress ?? shownAddress(s, matchAddress)
            const hostTitle = [
              s.host && `Host: ${s.host}`,
              s.peerAddress && `External: ${s.peerAddress}`,
              shownAddress(s, matchAddress) && `Address: ${shownAddress(s, matchAddress)}`,
              s.description && `Note: ${s.description}`,
            ]
              .filter(Boolean)
              .join("\n")

            return (
              <ContextMenuRow
                gridCols={GRID_COLS}
                style={markColorVars(s.mark?.color) as CSSProperties}
                className={cn(markRowClass(s.mark?.color))}
                onOpen={() => modals.open({ kind: "session", id: s.id })}
                menuLabel={`Session #${s.number} actions`}
                menuButtonSize="icon-xs"
                menu={
                  <>
                    <ContextMenuItem onClick={() => interact({ id: s.id, operationId: s.operationId })}>
                      <SquareTerminalIcon />
                      Interact
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id })}>
                      <MonitorDotIcon />
                      Open session
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id, tab: "timeline" })}>
                      <ChartNoAxesGanttIcon />
                      Timeline
                    </ContextMenuItem>
                    {canWrite && (
                      <>
                        <ContextMenuSeparator />
                        <ContextMenuItem onClick={() => void toggleArchive(s)}>
                          {s.archived ? <ArchiveRestoreIcon /> : <ArchiveIcon />}
                          {s.archived ? "Restore" : "Archive"}
                        </ContextMenuItem>
                      </>
                    )}
                  </>
                }
              >
                {(menuButton) => (
                  <>
                    <div className="flex min-w-0 items-center gap-1">
                      <SessionCell id="number" session={s} ctx={cellCtx} />
                      {s.persisted && (
                        <span
                          className="shrink-0 text-muted-foreground"
                          title={`Persisted (${s.restartCount} ${s.restartCount === 1 ? "restart" : "restarts"})`}
                        >
                          <PinIcon className="size-3" aria-label="Persisted" />
                        </span>
                      )}
                    </div>
                    <div className="min-w-0 text-xs">
                      <SessionCell id="lastSeen" session={s} ctx={cellCtx} />
                    </div>
                    <div className="flex min-w-0 flex-col" title={hostTitle || undefined}>
                      <span className="truncate font-medium">
                        {s.host || <span className="font-normal text-muted-foreground">unknown host</span>}
                      </span>
                      {addr && <span className="truncate font-mono text-xs text-muted-foreground">{addr}</span>}
                    </div>
                    <div className="min-w-0 text-xs">
                      <SessionCell id="user" session={s} ctx={cellCtx} />
                    </div>
                    <div className="min-w-0">
                      <SessionCell id="os" session={s} ctx={cellCtx} />
                    </div>
                    <div
                      className="min-w-0 truncate text-xs"
                      title={[s.proc, s.pid > 0 ? `PID ${s.pid}` : ""].filter(Boolean).join(" · ") || undefined}
                    >
                      {s.proc ? (
                        <>
                          <span>{s.proc}</span>
                          {s.pid > 0 && <span className="font-mono text-muted-foreground tabular-nums"> · {s.pid}</span>}
                        </>
                      ) : s.pid > 0 ? (
                        <span className="font-mono tabular-nums">{s.pid}</span>
                      ) : (
                        <span className="text-muted-foreground">—</span>
                      )}
                    </div>
                    <div className="truncate text-xs text-muted-foreground tabular-nums">
                      <FormattedDateTimeText date={s.createdAt} />
                    </div>
                    <div
                      className="flex items-center justify-end gap-1"
                      onClick={(e) => e.stopPropagation()}
                      onKeyDown={(e) => e.stopPropagation()}
                    >
                      <Button
                        type="button"
                        variant="outline"
                        size="xs"
                        className="h-6 px-2 text-xs"
                        title="Open in the Sessions console"
                        onClick={() => interact({ id: s.id, operationId: s.operationId })}
                      >
                        <SquareTerminalIcon className="size-3" />
                        Interact
                      </Button>
                      {menuButton}
                    </div>
                  </>
                )}
              </ContextMenuRow>
            )
          }}
        />
      )}
    </div>
  )
}
