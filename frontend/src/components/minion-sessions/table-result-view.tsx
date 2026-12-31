import { useMemo, useState } from "react"
import { ChevronDownIcon, CopyIcon, DownloadIcon, ListRestartIcon, PlayIcon, TableIcon } from "lucide-react"
import { Button, buttonVariants } from "@/components/ui/button"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import type { Draft } from "@/components/modules/management/field-values"
import { SearchInput } from "@/components/ui/search-input"
import { SortableHeader } from "@/components/ui/sortable-header"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { useMinionTaskTable } from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import type { DataTableSort } from "@/lib/data-table-sort"
import { cn } from "@/lib/utils"
import type { ConsoleCommand } from "./command-bar"
import { SessionCommandDialog } from "./session-command-dialog"
import { ConnectionChoicesProvider } from "./session-connection-choices"
import { cellText, cellValue, firstDirection, gridTemplate, isNumeric, rowTSV, type TableColumn } from "./table-result"
import {
  buildRowActionArgs,
  buildRowActionPrefill,
  resolveTableRowActions,
  type ConsoleRowAction,
  type ResolvedRowAction,
} from "./table-row-actions"
import { useSessionConnectionChoices } from "./use-connection-choices"

import { ErrorBanner } from "@/components/ui/error-banner"
// A table task's view (docs: contracts/task-results-and-actions.md, table):
// rows under the columns its data names, read from core a page at a time,
// searched and sorted there. A column's header sorts by it, as its type
// orders (again: the other way; empty cells last either way); Data order
// goes back to the rows as they came. Each column holds its width as the
// table scrolls, a value too long for one cut, whole in its title; a click
// on a row opens it, its values whole and wrapped. A row's context menu
// copies a cell, as shown or its value, or the row; Download takes the whole
// table as CSV or TSV. When the table command declares row_actions whose target
// command is in the session's build, each row also offers those actions.

const API_URL = import.meta.env.VITE_API_URL as string

/** The data's order: no column sorts it. */
const DATA_ORDER: DataTableSort<string> = { field: "", direction: "ASC" }
const ACTION_BUTTON_CLASS = "h-5 px-2 text-xs"

interface RowActionPrefill {
  action: ResolvedRowAction
  command: ConsoleCommand
  rowIndex: number
  drafts: Record<string, Draft>
}

export function TableResultView({
  task,
  rowActions,
  commands,
  canWrite = false,
  onQueued,
  onRunAction,
}: {
  task: { id: string; sessionId?: string; dataParts: number; state: string }
  rowActions?: readonly ConsoleRowAction[]
  commands?: readonly ConsoleCommand[]
  canWrite?: boolean
  onQueued?: (task: MinionTaskFieldsFragment) => void
  onRunAction?: (commandId: string, args: Record<string, unknown>) => void
}) {
  const [search, setSearch] = useState("")
  const [sort, setSort] = useState(DATA_ORDER)
  // The rows opened by a click, by their place in the table.
  const [opened, setOpened] = useState<ReadonlySet<number>>(() => new Set())
  // The row and cell whose menu is open: its cell the one right-clicked.
  const [menu, setMenu] = useState<{ row: number; cell: number } | null>(null)
  const [prefill, setPrefill] = useState<RowActionPrefill | null>(null)
  const q = useMinionTaskTable(task.id, { search, sort: sort.field, desc: sort.direction === "DESC" }, `${task.dataParts}:${task.state}`)
  const first = q.data?.pages[0]?.minionTaskTable
  const columns: TableColumn[] = first?.columns ?? []
  const rows = q.data?.pages.flatMap((p) => p.minionTaskTable.edges.map((e) => e.node)) ?? []
  const total = first?.totalCount ?? 0
  const searching = search.trim() !== ""
  const actions = useMemo(
    () =>
      canWrite
        ? resolveTableRowActions(rowActions, commands).filter((a) =>
            a.mode === "run" ? Boolean(onRunAction) : Boolean(task.sessionId),
          )
        : [],
    [canWrite, rowActions, commands, onRunAction, task.sessionId],
  )
  const showActions = actions.length > 0 && columns.length > 0
  const template = showActions ? `${gridTemplate(columns)} auto` : gridTemplate(columns)
  const triggerAction = (action: ResolvedRowAction, rowIndex: number, cells: readonly unknown[]) => {
    if (action.mode === "run") {
      onRunAction?.(action.target.id, buildRowActionArgs(action, columns, cells))
      return
    }
    const { command, drafts } = buildRowActionPrefill(action, columns, cells)
    setPrefill({
      action,
      command,
      rowIndex,
      drafts,
    })
  }
  const toggleOpen = (index: number) => {
    // Not a click that ends a selection of its text (to copy a part of it).
    if (window.getSelection()?.toString()) return
    setOpened((s) => {
      const next = new Set(s)
      if (next.has(index)) next.delete(index)
      else next.add(index)
      return next
    })
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-2 border-b px-3 py-1 text-xs">
        {first?.title && (
          <span className="max-w-80 truncate font-medium" title={first.title}>
            {first.title}
          </span>
        )}
        <span className="text-muted-foreground tabular-nums">
          {first ? `${total.toLocaleString("en-US")} ${searching ? (total === 1 ? "match" : "matches") : total === 1 ? "row" : "rows"}` : ""}
        </span>
        {first && !first.whole && (
          <span className="text-amber-700 dark:text-amber-400" title="Its data was cut at the task's 4 MiB, or parts of it never came">
            not whole
          </span>
        )}
        <SearchInput
          value={search}
          onValueChange={setSearch}
          placeholder="Search..."
          title="Matches a row by its cells, as text, case aside: every word in one cell or another"
          className="relative w-64"
        />
        <Button
          variant="ghost"
          size="xs"
          disabled={sort.field === ""}
          onClick={() => setSort(DATA_ORDER)}
          title="The rows in the order the data gave them"
        >
          <ListRestartIcon />
          Data order
        </Button>
        <span className="flex-1" />
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant="ghost"
                size="xs"
                title="Download the whole table as CSV or TSV: each cell's value (a size in bytes, a time in RFC 3339)"
              >
                <DownloadIcon />
                Download
                <ChevronDownIcon className="size-3 opacity-60" />
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-auto min-w-36">
            <DropdownMenuItem
              render={<a href={`${API_URL}/minion-tasks/${encodeURIComponent(task.id)}/table.csv`} download />}
            >
              CSV (.csv)
            </DropdownMenuItem>
            <DropdownMenuItem
              render={<a href={`${API_URL}/minion-tasks/${encodeURIComponent(task.id)}/table.tsv`} download />}
            >
              TSV (.tsv)
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      {q.error ? (
        <ErrorBanner className="m-3">{q.error.message}</ErrorBanner>
      ) : (
        <VirtualizedDataTable
          bare
          scrollX
          items={rows}
          isLoading={q.isLoading}
          isFetchingNextPage={q.isFetchingNextPage}
          hasNextPage={q.hasNextPage}
          fetchNextPage={() => void q.fetchNextPage()}
          gridCols="min-w-min"
          gridTemplate={template}
          entityNoun="rows"
          header={[
            ...columns.map((c) => (
              <SortableHeader
                key={c.key}
                label={c.label}
                field={c.key}
                sort={sort}
                onSortChange={setSort}
                initialDirection={firstDirection(c.type)}
                className={cn(isNumeric(c.type) && "justify-self-end")}
              />
            )),
            ...(showActions
              ? [
                  // Keep the header's `auto` track the exact width of each row's
                  // action buttons (resetting the header's uppercase/tracking).
                  <span
                    key="__actions"
                    aria-hidden="true"
                    className="pointer-events-none invisible flex h-0 items-center justify-end gap-1 self-center normal-case tracking-normal select-none"
                  >
                    {actions.map((a) => (
                      <span
                        key={a.id}
                        className={cn(buttonVariants({ variant: "outline", size: "xs", className: ACTION_BUTTON_CLASS }))}
                      >
                        <PlayIcon className="size-3" />
                        {a.label}
                      </span>
                    ))}
                  </span>,
                ]
              : []),
          ]}
          emptyState={
            <>
              <TableIcon className="size-8 opacity-50" />
              <p className="text-sm">{searching ? "No row matches." : "The table has no rows."}</p>
            </>
          }
          renderRow={(row) => {
            const open = opened.has(row.index)
            const cells = (row.cells as unknown[]) ?? []
            return (
              <ContextMenu onOpenChange={(o) => !o && setMenu(null)}>
                <ContextMenuTrigger
                  render={
                    <div
                      role="button"
                      tabIndex={0}
                      aria-expanded={open}
                      onClick={() => toggleOpen(row.index)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter" || e.key === " ") {
                          e.preventDefault()
                          toggleOpen(row.index)
                        }
                      }}
                      style={{ gridTemplateColumns: template }}
                      className={dataTableRowClass(
                        "min-w-min",
                        cn("cursor-pointer py-1", open && "items-start bg-muted/30", menu?.row === row.index && "bg-muted"),
                      )}
                    />
                  }
                >
                  {columns.map((c, i) => {
                    const text = cellText(c, cells[i])
                    return (
                      <span
                        key={c.key}
                        onContextMenu={() => setMenu({ row: row.index, cell: i })}
                        className={cn(
                          "min-w-0 text-xs",
                          isNumeric(c.type) && "text-right tabular-nums",
                          c.type === "datetime" && "tabular-nums",
                          open ? "whitespace-pre-wrap [overflow-wrap:anywhere]" : "truncate",
                          text === "" && "text-muted-foreground",
                        )}
                        title={open || text === "" ? undefined : text}
                      >
                        {text === "" ? "—" : text}
                      </span>
                    )
                  })}
                  {showActions && (
                    <span
                      className="flex items-center justify-end gap-1"
                      onClick={(e) => e.stopPropagation()}
                      onKeyDown={(e) => e.stopPropagation()}
                    >
                      {actions.map((a) => (
                        <Button
                          key={a.id}
                          type="button"
                          variant="outline"
                          size="xs"
                          className={ACTION_BUTTON_CLASS}
                          title={`${a.label} (${a.target.id})`}
                          onClick={() => triggerAction(a, row.index, cells)}
                        >
                          <PlayIcon className="size-3" />
                          {a.label}
                        </Button>
                      ))}
                    </span>
                  )}
                </ContextMenuTrigger>
                <ContextMenuContent>
                  <RowMenu
                    columns={columns}
                    cells={cells}
                    cell={menu?.row === row.index ? menu.cell : null}
                    actions={actions}
                    onAction={(a) => triggerAction(a, row.index, cells)}
                  />
                </ContextMenuContent>
              </ContextMenu>
            )
          }}
        />
      )}
      {task.sessionId && actions.some((a) => a.mode === "prefill") && (
        <RowActionCommandDialog
          sessionId={task.sessionId}
          prefill={prefill}
          onClose={() => setPrefill(null)}
          onQueued={onQueued}
        />
      )}
    </div>
  )
}

function RowActionCommandDialog({
  sessionId,
  prefill,
  onClose,
  onQueued,
}: {
  sessionId: string
  prefill: RowActionPrefill | null
  onClose: () => void
  onQueued?: (task: MinionTaskFieldsFragment) => void
}) {
  const connections = useSessionConnectionChoices(sessionId)
  const connKind = useMinionSession(sessionId).data?.minionSession?.connKind
  return (
    <ConnectionChoicesProvider choices={connections}>
      <SessionCommandDialog
        sessionId={sessionId}
        command={prefill?.command}
        open={prefill !== null}
        onOpenChange={(o) => !o && onClose()}
        initialDrafts={prefill?.drafts}
        formKey={prefill ? `${prefill.action.id}-${prefill.action.target.id}-${prefill.rowIndex}` : "closed"}
        connections={connections}
        connKind={connKind}
        onQueued={onQueued}
      />
    </ConnectionChoicesProvider>
  )
}

/** A row's menu: any declared row actions first, then the cell right-clicked and the row. */
function RowMenu({
  columns,
  cells,
  cell,
  actions,
  onAction,
}: {
  columns: readonly TableColumn[]
  cells: readonly unknown[]
  cell: number | null
  actions: readonly ResolvedRowAction[]
  onAction: (action: ResolvedRowAction) => void
}) {
  const col = cell !== null ? columns[cell] : undefined
  const shown = col ? cellText(col, cells[cell ?? 0]) : ""
  const value = col ? cellValue(cells[cell ?? 0]) : ""
  return (
    <>
      {actions.map((a) => (
        <ContextMenuItem key={a.id} onClick={() => onAction(a)}>
          <PlayIcon />
          {a.label}
        </ContextMenuItem>
      ))}
      {actions.length > 0 && <ContextMenuSeparator />}
      {col && shown !== "" && (
        <ContextMenuItem onClick={() => void copyToClipboard(shown, col.label)}>
          <CopyIcon />
          Copy {col.label}
        </ContextMenuItem>
      )}
      {col && value !== "" && value !== shown && (
        <ContextMenuItem onClick={() => void copyToClipboard(value, col.label)} title={value}>
          <CopyIcon />
          Copy {col.label}'s value
        </ContextMenuItem>
      )}
      {col && shown !== "" && <ContextMenuSeparator />}
      <ContextMenuItem onClick={() => void copyToClipboard(rowTSV(cells), "row")} title="Its values, tab-separated, in the columns' order">
        <CopyIcon />
        Copy row
      </ContextMenuItem>
    </>
  )
}
