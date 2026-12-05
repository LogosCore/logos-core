import { useState } from "react"
import { CopyIcon, DownloadIcon, ListRestartIcon, TableIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import { SearchInput } from "@/components/ui/search-input"
import { SortableHeader } from "@/components/ui/sortable-header"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import { useMinionTaskTable } from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import type { DataTableSort } from "@/lib/data-table-sort"
import { cn } from "@/lib/utils"
import { cellText, cellValue, firstDirection, gridTemplate, isNumeric, rowTSV, type TableColumn } from "./table-result"

// A table task's view (docs: contracts/task-results-and-actions.md, table):
// rows under the columns its data names, read from core a page at a time,
// searched and sorted there. A column's header sorts by it, as its type
// orders (again: the other way; empty cells last either way); Data order
// goes back to the rows as they came. Each column holds its width as the
// table scrolls, a value too long for one cut, whole in its title; a click
// on a row opens it, its values whole and wrapped. A row's context menu
// copies a cell, as shown or its value, or the row; Download CSV takes the
// whole table. Rows offer no actions: core takes nothing from them.

const API_URL = import.meta.env.VITE_API_URL as string

/** The data's order: no column sorts it. */
const DATA_ORDER: DataTableSort<string> = { field: "", direction: "ASC" }

export function TableResultView({ task }: { task: { id: string; dataParts: number; state: string } }) {
  const [search, setSearch] = useState("")
  const [sort, setSort] = useState(DATA_ORDER)
  // The rows opened by a click, by their place in the table.
  const [opened, setOpened] = useState<ReadonlySet<number>>(() => new Set())
  // The row and cell whose menu is open: its cell the one right-clicked.
  const [menu, setMenu] = useState<{ row: number; cell: number } | null>(null)
  const q = useMinionTaskTable(task.id, { search, sort: sort.field, desc: sort.direction === "DESC" }, `${task.dataParts}:${task.state}`)
  const first = q.data?.pages[0]?.minionTaskTable
  const columns: TableColumn[] = first?.columns ?? []
  const rows = q.data?.pages.flatMap((p) => p.minionTaskTable.edges.map((e) => e.node)) ?? []
  const total = first?.totalCount ?? 0
  const searching = search.trim() !== ""
  const template = gridTemplate(columns)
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
        <Button
          variant="ghost"
          size="xs"
          title="The whole table as CSV: each cell's value (a size in bytes, a time in RFC 3339)"
          render={<a href={`${API_URL}/minion-tasks/${encodeURIComponent(task.id)}/table.csv`} download />}
        >
          <DownloadIcon />
          Download CSV
        </Button>
      </div>
      {q.error ? (
        <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{q.error.message}</div>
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
          header={columns.map((c) => (
            <SortableHeader
              key={c.key}
              label={c.label}
              field={c.key}
              sort={sort}
              onSortChange={setSort}
              initialDirection={firstDirection(c.type)}
              className={cn(isNumeric(c.type) && "justify-self-end")}
            />
          ))}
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
                </ContextMenuTrigger>
                <ContextMenuContent>
                  <RowMenu columns={columns} cells={cells} cell={menu?.row === row.index ? menu.cell : null} />
                </ContextMenuContent>
              </ContextMenu>
            )
          }}
        />
      )}
    </div>
  )
}

/** A row's menu: the cell right-clicked, as shown and as its value where they differ; the row, tab-separated. */
function RowMenu({ columns, cells, cell }: { columns: readonly TableColumn[]; cells: readonly unknown[]; cell: number | null }) {
  const col = cell !== null ? columns[cell] : undefined
  const shown = col ? cellText(col, cells[cell ?? 0]) : ""
  const value = col ? cellValue(cells[cell ?? 0]) : ""
  return (
    <>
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
