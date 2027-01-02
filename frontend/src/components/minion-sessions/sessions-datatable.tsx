import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react"
import { Virtuoso, type VirtuosoHandle } from "react-virtuoso"
import {
  DndContext,
  PointerSensor,
  KeyboardSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core"
import {
  SortableContext,
  horizontalListSortingStrategy,
  sortableKeyboardCoordinates,
  useSortable,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  ArchiveXIcon,
  ArrowDownIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  ArrowUpIcon,
  CableIcon,
  ChartNoAxesGanttIcon,
  Columns3Icon,
  CrosshairIcon,
  EyeOffIcon,
  FilterIcon,
  FilterXIcon,
  HammerIcon,
  InfoIcon,
  ImagesIcon,
  MonitorDotIcon,
  CopyIcon,
  ListRestartIcon,
  FolderIcon,
  FolderInputIcon,
  FolderMinusIcon,
  FolderPlusIcon,
  FolderSyncIcon,
  MoveHorizontalIcon,
  ListChecksIcon,
  LoaderIcon,
  MessageSquareWarningIcon,
  PencilIcon,
  PinIcon,
  SearchIcon,
  ServerIcon,
  SquareTerminalIcon,
  FolderTreeIcon,
  DatabaseIcon,
  TagIcon,
  XIcon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ContextMenu,
  ContextMenuCheckboxItem,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import { Popover, PopoverContent } from "@/components/ui/popover"
import { Skeleton } from "@/components/ui/skeleton"
import type { MinionSessionFieldsFragment, MinionSessionFolderFieldsFragment, SetMinionSessionsFolderMutationVariables } from "@/graphql/gql/graphql"
import { PLACEHOLDER_DELAY_MS, useDelayedFlag } from "@/hooks/use-delayed-flag"
import { cn } from "@/lib/utils"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useOpenSessionMachine } from "@/graphql/hooks/machines"
import { useFactoryKinds } from "@/graphql/hooks/builds"
import { factoryKindsByName } from "@/components/builds/build-values"
import {
  useSetMinionSessionAddress,
  useSetMinionSessionArchived,
  useSetMinionSessionsArchived,
  useSetMinionSessionMark,
  useSetMinionSessionsMark,
} from "@/graphql/hooks/minion-sessions"
import { useBindConnections } from "@/graphql/hooks/minion-targets"
import { Checkbox } from "@/components/ui/checkbox"
import { errorMessage } from "@/components/modules/management/api-errors"
import { toast } from "sonner"
import {
  emptySelection,
  selectLoaded,
  selectedIds,
  selectionIn,
  toggleSelected,
  type SessionSelection,
} from "./session-selection"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { SessionCell } from "./session-cells"
import { FeedbackCounts } from "./feedback-parts"
import { SessionFire } from "./session-fire"
import { SessionFilterEditor, SessionSearchEditor } from "./session-filter-editor"
import { SessionDescriptionDialog } from "./session-description-dialog"
import { SessionWebDavDialog } from "./session-webdav-dialog"
import type { SessionMarkTarget } from "./session-mark-dialog"
import { preloadable, useLoaded } from "@/lib/preloadable"
import { markColorVars, markRowClass } from "./session-mark-colors"
import {
  DEFAULT_SESSIONS_LAYOUT,
  addressMatcher,
  SESSION_COLUMNS,
  SESSION_COLUMN_BY_ID,
  cycleSort,
  describeFilter,
  filterOf,
  moveColumn,
  columnTrack,
  rowMinWidth,
  setFilter,
  setSort,
  shiftColumn,
  sizeColumn,
  toggleColumn,
  type SessionColumnDef,
  type SessionColumnId,
  type SessionsLayout,
  UNFILED,
} from "./sessions-layout"
import { SwitchConnectionMenu } from "./switch-connection-menu"
import { FolderGlyph } from "./session-folder-tabs"
import { ConnectTargetMenu } from "./connect-target-menu"

// The Sessions table: the operators' main view. Unlike the app's other
// tables, its columns are the operator's: any property of a session, in any
// order (drag a header, or Move left / right), filtered and sorted on any
// column, all from the header: a click sorts, the funnel filters, and a right
// click (or the columns button at the end) opens the rest. Core filters and
// sorts; the layout is saved on the operator (useMinionSessionsLayout).

const SKELETON_ROWS = 5
/** The operation's folders, as the table's menus use them (the page's). */
export interface FolderControls {
  list: readonly MinionSessionFolderFieldsFragment[]
  /** The folder shown; null: All, UNFILED: those in none. */
  current: string | null
  canWrite: boolean
  onSelect: (folderId: string | null) => void
  /** Opens New folder; with sessions, they go in it once it is made. */
  onNew: (move?: { ids: string[] }) => void
  /** Puts sessions in a folder (null: out of theirs), by ids or all a list matches; then done. */
  moveTo: (folderId: string | null, which: { ids: string[] } | { matching: SetMinionSessionsFolderMutationVariables["matching"] }, done?: () => void) => void
}

const MENU_PX = 36
const CHECK_PX = 20
const MENU_TRACK = `${MENU_PX}px`
const CHECK_TRACK = `${CHECK_PX}px`
// A pinned cell ([data-pinned]) covers what scrolls under it, under any mark
// (session-mark-styles.css).
// Pinned at the scroller's edge, over the row's px-4: the cell takes the
// padding in (margin out, padding in), so it keeps its space and covers what
// scrolls under it; the row's ROW_PAD too, so it is the row's height.
// A picked row's tint: a layer over the whole row, the pinned cells (z 1)
// and the row's mark included, so a marked row shows its mark and the pick
// at once, and picked rows next to each other make one block. Clicks go
// through it. An element, not the row's ::after, which two marks' scanlines
// use.
const PICK_TINT = "pointer-events-none absolute inset-0 z-[2] bg-primary/10"
// The bar down the left edge of the row whose tab is in front.
const ACTIVE_BAR = "before:pointer-events-none before:absolute before:inset-y-0 before:left-0 before:w-1 before:bg-primary"
// A row's padding above and below: rows kept low, as a process list's, so a
// view holds more of them; the ⋯ button a line high (ContextMenuRow's line).
const ROW_PAD = "py-0.5"
const PIN_LEFT = "left-0 -ml-4 pl-4 -my-0.5 py-0.5 grid items-center self-stretch"
// While selecting, the checkbox is pinned first (PIN_LEFT: the row's 16px
// padding and its 20px track), and the pinned # after it, at 36px, taking in
// the 12px gap before it (margin out, padding in) so nothing shows through.
const PIN_AFTER_CHECK = "left-[36px] -ml-3 pl-3"
const PIN_RIGHT = "right-0 -mr-4 pr-4 -my-0.5 py-0.5 flex items-center self-stretch"
const PINNED_HEADER = "sticky z-[2] bg-[color-mix(in_oklab,var(--color-muted)_50%,var(--color-card))]"

/** Where a column's filter editor is open: the column, and the element it hangs from. */
interface FilterTarget {
  column: SessionColumnId
  anchor: HTMLElement
}

/** Where the table's search editor is open: the element it hangs from, and which edge. */
interface SearchTarget {
  anchor: HTMLElement
  align: "start" | "end"
}

export function SessionsDatatable({
  operationId,
  canWrite,
  archived,
  onArchivedChange,
  search = "",
  onSearchChange,
  layout,
  onLayoutChange,
  onInteract,
  onMedia,
  onFileBrowser,
  onRegistryBrowser,
  activeSessionId = null,
  sessions,
  icons,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  total,
  emptyState,
  folders,
}: {
  /** The operation's folders: the one shown, and showing, making and filling them. */
  folders: FolderControls
  operationId: string
  /** How many sessions the list matches, every page: for "select all matching". */
  total: number
  /** Whether the viewer may change sessions (pick an address, archive). */
  canWrite: boolean
  /** The archived sessions are listed instead of the others. */
  archived: boolean
  onArchivedChange: (archived: boolean) => void
  /** The table's cross-column search text; "" for none. */
  search?: string
  onSearchChange?: (search: string) => void
  layout: SessionsLayout
  onLayoutChange: (layout: SessionsLayout | null) => void
  /** Opens the session in the work pane below. */
  onInteract: (session: MinionSessionFieldsFragment) => void
  /** Opens the session's machine's recordings and screenshots. */
  onMedia: (session: MinionSessionFieldsFragment) => void
  /** Opens the session's machine's file browser in the work pane below. */
  onFileBrowser: (session: MinionSessionFieldsFragment) => void
  onRegistryBrowser: (session: MinionSessionFieldsFragment) => void
  /** The session whose tab is in front in the work pane: marked, and
   *  scrolled to when the tab changes. */
  activeSessionId?: string | null
  sessions: MinionSessionFieldsFragment[]
  icons: ReadonlyMap<string, ModuleIconSvgs>
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  emptyState: ReactNode
}) {
  // No clock here: the cells that count time read it themselves
  // (session-cells.tsx), so a tick re-renders them, not the table.
  const [filterTarget, setFilterTarget] = useState<FilterTarget | null>(null)
  const [searchTarget, setSearchTarget] = useState<SearchTarget | null>(null)
  const searchChipRef = useRef<HTMLSpanElement>(null)
  const columnsButtonRef = useRef<HTMLButtonElement>(null)
  const activeSearch = search.trim() || null
  // The session whose description is being edited.
  const [describing, setDescribing] = useState<MinionSessionFieldsFragment | null>(null)
  // The session whose WebDAV connection info is shown.
  const [webdavSession, setWebdavSession] = useState<MinionSessionFieldsFragment | null>(null)
  // What the mark dialog marks: a session, or the selection.
  const [marking, setMarking] = useState<SessionMarkTarget | null>(null)
  const { mutateAsync: markOne } = useSetMinionSessionMark()
  const { mutateAsync: markMany } = useSetMinionSessionsMark()
  // The column a right click landed on; null: the header past the columns.
  const [menuColumn, setMenuColumn] = useState<SessionColumnId | null>(null)
  const cells = useRef(new Map<SessionColumnId, HTMLElement>())
  const setAddress = useSetMinionSessionAddress()
  // Whose minions can claim a persisted session: the factory says.
  const kindsQuery = useFactoryKinds()
  const persistable = useMemo(() => {
    const kinds = factoryKindsByName(kindsQuery.data?.factoryKinds ?? [])
    return (s: MinionSessionFieldsFragment) => kinds.get(s.moduleName)?.persistedSessions === true
  }, [kindsQuery.data])
  const matchAddress = useMemo(() => addressMatcher(layout.filters, activeSearch), [layout.filters, activeSearch])
  const { mutate: pick } = setAddress
  const ctx = useMemo(
    () => ({
      icons,
      matchAddress,
      pickAddress: canWrite
        ? (s: MinionSessionFieldsFragment, address: string) => pick({ id: s.id, address })
        : undefined,
      openConsole: onInteract,
    }),
    [icons, matchAddress, canWrite, pick, onInteract],
  )

  // The selection for bulk actions, made under this view and these filters
  // (session-selection.ts): a change to either empties it.
  const scope = JSON.stringify([archived, activeSearch, layout.filters])
  const [selectionState, setSelection] = useState<SessionSelection>(() => emptySelection(scope))
  const selection = selectionIn(selectionState, scope)
  const order = useMemo(() => sessions.map((s) => s.id), [sessions])
  const picked = selectedIds(selection, order)
  const pickedSet = new Set(picked)
  const selecting = selection.all || picked.length > 0
  const clearSelection = () => setSelection(emptySelection(scope))
  // Esc leaves selecting.
  useEffect(() => {
    if (!selecting) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setSelection(emptySelection(scope))
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [selecting, scope])

  // The work pane's tab in front: its row comes into view when the tab
  // changes (only then: scrolling away from it is the operator's to do).
  const list = useRef<VirtuosoHandle>(null)
  const headerBar = useRef<HTMLDivElement>(null)
  const headerScroller = useRef<HTMLDivElement>(null)
  const listScroller = useRef<HTMLElement | null>(null)
  const scrollerObserver = useRef<ResizeObserver | null>(null)
  const attachScroller = useCallback((el: HTMLElement | Window | null) => {
    scrollerObserver.current?.disconnect()
    scrollerObserver.current = null
    const node = el instanceof HTMLElement ? el : null
    listScroller.current = node
    if (!node) {
      if (headerBar.current) headerBar.current.style.paddingRight = ""
      return
    }
    if (headerScroller.current) {
      node.scrollLeft = headerScroller.current.scrollLeft
    }
    const syncGutter = () => {
      if (!headerBar.current) return
      const w = Math.max(0, node.offsetWidth - node.clientWidth)
      headerBar.current.style.paddingRight = w > 0 ? `${w}px` : ""
    }
    syncGutter()
    if (typeof ResizeObserver !== "undefined") {
      const ro = new ResizeObserver(syncGutter)
      ro.observe(node)
      if (node.firstElementChild) ro.observe(node.firstElementChild)
      scrollerObserver.current = ro
    }
  }, [])
  useEffect(() => () => scrollerObserver.current?.disconnect(), [])
  const loaded = useRef(sessions)
  useEffect(() => {
    loaded.current = sessions
  }, [sessions])
  useEffect(() => {
    if (!activeSessionId) return
    const index = loaded.current.findIndex((s) => s.id === activeSessionId)
    if (index >= 0) list.current?.scrollIntoView({ index, behavior: "smooth" })
  }, [activeSessionId])

  const columns = useMemo(() => layout.columns.map((id) => SESSION_COLUMN_BY_ID.get(id)!), [layout.columns])
  // A column being sized: its width as dragged, kept in the layout on release.
  const [sizing, setSizing] = useState<{ id: SessionColumnId; px: number; dragging?: boolean } | null>(null)
  const widths = sizing ? { ...layout.widths, [sizing.id]: sizing.px } : layout.widths
  // The layout caught up with a released size: the width is its own now
  // (state adjusted while rendering, as React has it for state from props).
  if (sizing !== null && !sizing.dragging && layout.widths[sizing.id] === sizing.px) setSizing(null)
  const template = [...(selecting ? [CHECK_TRACK] : []), ...columns.map((c) => columnTrack(c, widths)), MENU_TRACK].join(" ")
  // Past the room the window has, the table scrolls sideways, the header with
  // the rows; # and the menu stay in view.
  const minWidth = rowMinWidth(columns, widths, [...(selecting ? [CHECK_PX] : []), MENU_PX])
  const grid = { gridTemplateColumns: template, minWidth }
  // The cell a right click came from: its value to copy, from the row's menu.
  const [copyCell, setCopyCell] = useState<{ label: string; text: string; column: SessionColumnId } | null>(null)
  const copyColumn = copyCell?.column ?? null
  const pinned = (col: SessionColumnDef, i: number) => col.id === "number" && i === 0
  const pinnedFirst = columns.length > 0 && pinned(columns[0], 0)

  const sensors = useSensors(
    // A click sorts; only a drag past 6px moves the column.
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )
  const onDragEnd = ({ active, over }: DragEndEvent) => {
    if (over && active.id !== over.id) {
      onLayoutChange(moveColumn(layout, active.id as SessionColumnId, over.id as SessionColumnId))
    }
  }

  const openFilter = (column: SessionColumnId, anchor?: HTMLElement | null) => {
    const el = anchor ?? cells.current.get(column)
    if (el) setFilterTarget({ column, anchor: el })
  }
  const openSearch = (column?: SessionColumnId | null, anchor?: HTMLElement | null, align: "start" | "end" = "start") => {
    const el = anchor ?? searchChipRef.current ?? (column ? cells.current.get(column) : null) ?? headerBar.current
    if (el) setSearchTarget({ anchor: el, align: anchor ? align : "start" })
  }
  const clearAllFilters = () => {
    if (layout.filters.length > 0) onLayoutChange({ ...layout, filters: [] })
    onSearchChange?.("")
  }

  const slowLoad = useDelayedFlag(isLoading, PLACEHOLDER_DELAY_MS)
  const showEmpty = !isLoading && sessions.length === 0
  const showList = !isLoading && sessions.length > 0

  const components = useMemo(
    () => ({
      Footer: () => {
        if (isFetchingNextPage) {
          return (
            <div className="flex items-center justify-center py-4">
              <LoaderIcon className="size-4 animate-spin" />
            </div>
          )
        }
        if (!hasNextPage && sessions.length > 0) {
          return (
            <div className="flex items-center justify-center py-4 text-sm text-muted-foreground">
              No more sessions to load
            </div>
          )
        }
        return null
      },
    }),
    [isFetchingNextPage, hasNextPage, sessions.length],
  )

  const filterColumn = filterTarget ? SESSION_COLUMN_BY_ID.get(filterTarget.column)! : null

  // The header: fixed above the list so rows scroll vertically under it, while
  // its own scroller stays in step sideways with Virtuoso's scroller.
  const headerBlock = (
    <ContextMenu>
      <ContextMenuTrigger
        // A right click past the cells is about the table, not a column.
        onContextMenu={(e) => {
          if (e.target === e.currentTarget) setMenuColumn(null)
        }}
        // Opaque: as wide as the rows are, to the end.
        className="w-fit min-w-full bg-[color-mix(in_oklab,var(--color-muted)_50%,var(--color-card))]"
        render={<div />}
      >
        <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
          <SortableContext items={layout.columns} strategy={horizontalListSortingStrategy}>
            <div
              className="grid items-center gap-3 px-4 py-0.5 text-xs leading-4 font-medium tracking-wide text-muted-foreground uppercase"
              style={grid}
              onContextMenu={(e) => {
                if (e.target === e.currentTarget) setMenuColumn(null)
              }}
            >
              {selecting && (
                // Pinned, as the rows' checkboxes: the # pinned after it would cover it.
                <div className={cn(PINNED_HEADER, PIN_LEFT)}>
                  <Checkbox
                    aria-label="Select every loaded session"
                    checked={selection.all || (order.length > 0 && picked.length === order.length)}
                    indeterminate={!selection.all && picked.length > 0 && picked.length < order.length}
                    onCheckedChange={(on) => setSelection(selectLoaded(selection, order, on))}
                  />
                </div>
              )}
              {columns.map((col, i) => (
                <HeaderCell
                  key={col.id}
                  column={col}
                  pinned={pinned(col, i)}
                  afterCheck={selecting}
                  onSize={(px) => setSizing({ id: col.id, px, dragging: true })}
                  onSized={(px) => {
                    const next = sizeColumn(layout, col.id, px)
                    // Held until the layout has it (it comes a moment later):
                    // dropped now, the old width showed for a frame.
                    setSizing(px === null ? null : { id: col.id, px: next.widths[col.id]! })
                    onLayoutChange(next)
                  }}
                  layout={layout}
                  cellRef={(el) => {
                    if (el) cells.current.set(col.id, el)
                    else cells.current.delete(col.id)
                  }}
                  onSort={() => onLayoutChange(cycleSort(layout, col.id))}
                  onFilter={() => openFilter(col.id)}
                  onContextMenu={() => setMenuColumn(col.id)}
                />
              ))}
              <div className={cn(PINNED_HEADER, PIN_RIGHT, "justify-self-end")}>
                <ColumnsButton
                  buttonRef={columnsButtonRef}
                  layout={layout}
                  onLayoutChange={onLayoutChange}
                  archived={archived}
                  onArchivedChange={onArchivedChange}
                  hasSearch={activeSearch !== null}
                  onSearch={onSearchChange ? () => openSearch(null, columnsButtonRef.current, "end") : undefined}
                  onClearSearch={onSearchChange ? () => onSearchChange("") : undefined}
                />
              </div>
            </div>
          </SortableContext>
        </DndContext>
      </ContextMenuTrigger>
      <HeaderMenu
        folders={folders}
        column={menuColumn}
        archived={archived}
        onArchivedChange={onArchivedChange}
        hasSearch={activeSearch !== null}
        onSearch={onSearchChange ? (col) => openSearch(col) : undefined}
        onClearSearch={onSearchChange ? () => onSearchChange("") : undefined}
        onClearAllFilters={clearAllFilters}
        layout={layout}
        onLayoutChange={onLayoutChange}
        onFilter={(column) => openFilter(column)}
      />
    </ContextMenu>
  )


  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <FilterChips
        selectionBar={
          selecting ? (
            <SelectionBar
              folders={folders}
              operationId={operationId}
              archived={archived}
              search={activeSearch}
              canWrite={canWrite}
              selection={selection}
              picked={picked}
              loaded={order.length}
              total={total}
              filters={layout.filters}
              onSelectAll={() => setSelection({ ...selection, all: true, anchor: null })}
              onMark={() => {
                const n = selection.all ? total : picked.length
                setMarking({
                  title: `${n} ${n === 1 ? "session" : "sessions"}`,
                  mark: null,
                  many: true,
                  save: async (mark) => {
                    const { setMinionSessionsMark: marked } = await markMany({
                      operationId,
                      mark,
                      ...(selection.all
                        ? { matching: { archived, folderId: folders.current, search: activeSearch, filters: layout.filters } }
                        : { ids: picked }),
                    })
                    toast.success(`${mark ? "Marked" : "Cleared the marks of"} ${marked} ${marked === 1 ? "session" : "sessions"}`)
                    clearSelection()
                  },
                })
              }}
              onDone={clearSelection}
            />
          ) : null
        }
        search={activeSearch}
        searchChipRef={searchChipRef}
        onEditSearch={(anchor) => openSearch(null, anchor)}
        onClearSearch={() => onSearchChange?.("")}
        layout={layout}
        onEdit={(column, anchor) => openFilter(column, anchor)}
        onRemove={(column) => onLayoutChange(setFilter(layout, column, null))}
        onClearAll={clearAllFilters}
      />
      {/* Edge to edge: no card around it, a line where the divider below starts. */}
      <div className="flex min-h-0 flex-1 flex-col overflow-hidden border-b bg-card">
        <div
          ref={headerBar}
          className="shrink-0 border-b bg-[color-mix(in_oklab,var(--color-muted)_50%,var(--color-card))]"
        >
          <div
            ref={headerScroller}
            onScroll={(e) => {
              const s = listScroller.current
              if (s && s.scrollLeft !== e.currentTarget.scrollLeft) {
                s.scrollLeft = e.currentTarget.scrollLeft
              }
            }}
            className="no-scrollbar overflow-x-auto overflow-y-hidden"
          >
            {headerBlock}
          </div>
        </div>

        {slowLoad && (
          <div className="space-y-3 p-4 animate-in duration-200 fade-in-0">
            {Array.from({ length: SKELETON_ROWS }).map((_, i) => (
              <Skeleton key={i} className="h-8 w-full" />
            ))}
          </div>
        )}
        {showEmpty && (
          <div className="flex flex-1 flex-col items-center justify-center gap-2 py-16 text-muted-foreground">
            {emptyState}
          </div>
        )}
        {showList && (
          <div className="flex min-h-0 flex-1 flex-col">
            <Virtuoso
              ref={list}
              scrollerRef={attachScroller}
              onScroll={(e) => {
                const h = headerScroller.current
                if (h && h.scrollLeft !== e.currentTarget.scrollLeft) {
                  h.scrollLeft = e.currentTarget.scrollLeft
                }
              }}
              data={sessions}
              endReached={() => {
                if (hasNextPage && !isFetchingNextPage) fetchNextPage()
              }}
              overscan={200}
              style={{ height: "100%" }}
              className="min-h-0 flex-1"
              components={components}
              itemContent={(_, s) => (
                <ContextMenuRow
                  gridCols=""
                  // The caller's mark tints (or styles) the row; a picked row gets a tint
                  // over it (PICK_TINT), so it shows marked and picked at once.
                  style={{ ...grid, ...markColorVars(s.mark?.color) }}
                  // While selecting, a drag or shift-click does not select text.
                  className={cn(
                    "group/row",
                    ROW_PAD,
                    selecting && "select-none",
                    markRowClass(s.mark?.color),
                    pickedSet.has(s.id) && "relative",
                    // Its tab is in front: a bar down its left edge. On the first
                    // pinned cell when there is one (the checkbox while selecting,
                    // else the #): the row's edge scrolls away under it.
                    s.id === activeSessionId && !selecting && !pinnedFirst && cn("relative", ACTIVE_BAR),
                  )}
                  // While selecting, a click picks the row (shift: a range).
                  onOpen={selecting ? (e) => setSelection(toggleSelected(selection, order, s.id, e.shiftKey)) : undefined}
                  // A double click interacts, as the menu's Interact does.
                  onDoubleClick={selecting ? undefined : () => onInteract(s)}
                  menuLabel="Session actions"
                  menuButtonSize="line"
                  menu={
                    <SessionMenu
                      copyCell={copyCell}
                      folders={folders}
                      table={{
                        column: copyColumn,
                        archived,
                        onArchivedChange,
                        hasSearch: activeSearch !== null,
                        onSearch: onSearchChange ? (col) => openSearch(col) : undefined,
                        onClearSearch: onSearchChange ? () => onSearchChange("") : undefined,
                        onClearAllFilters: clearAllFilters,
                        layout,
                        onLayoutChange,
                        folders,
                      }}
                      session={s}
                      canWrite={canWrite}
                      persistable={persistable(s)}
                      onSelect={() => setSelection(toggleSelected(selection, order, s.id, false))}
                      onEditDescription={() => setDescribing(s)}
                      onInteract={() => onInteract(s)}
                      onMedia={() => onMedia(s)}
                      onFileBrowser={() => onFileBrowser(s)}
                      onRegistryBrowser={() => onRegistryBrowser(s)}
                      onWebDav={() => setWebdavSession(s)}
                      onMark={() =>
                        setMarking({
                          title: `session #${s.number}`,
                          mark: s.mark ?? null,
                          save: async (mark) => {
                            await markOne({ id: s.id, mark })
                          },
                        })
                      }
                      selected={pickedSet.has(s.id)}
                    />
                  }
                >
                  {(menuButton) => (
                    <>
                      {selecting && (
                        // Pinned first: it stays in view as the row scrolls sideways.
                        <div data-pinned className={cn(PIN_LEFT, s.id === activeSessionId && ACTIVE_BAR)}>
                          {s.mark?.color === "on-fire" && <SessionFire />}
                          <Checkbox
                            aria-label={`Select session ${s.number}`}
                            // Opaque: on a tinted or styled row its light border alone vanished.
                            className="pointer-events-none bg-background"
                            checked={pickedSet.has(s.id)}
                            tabIndex={-1}
                          />
                        </div>
                      )}
                      {columns.map((col, i) => {
                        const cell = (
                          <div
                            key={col.id}
                            data-cell
                            data-column={col.id}
                            className="min-w-0"
                            // Its value, for the menu's Copy, and in a title when it is cut:
                            // measured each hover, as the row may show another session by
                            // then (Virtuoso keys rows by place).
                            onContextMenu={(e) => setCopyCell({ label: col.label, text: cellText(e.currentTarget), column: col.id })}
                            onPointerOver={(e) => titleIfCut(e.currentTarget)}
                            onPointerLeave={(e) => e.currentTarget.removeAttribute("title")}
                          >
                            <SessionCell id={col.id} session={s} ctx={ctx} />
                          </div>
                        )
                        // Pinned: in a wrapper that covers what scrolls under it.
                        return pinned(col, i) ? (
                          <div
                            key={col.id}
                            data-pinned
                            className={cn(PIN_LEFT, selecting ? PIN_AFTER_CHECK : s.id === activeSessionId && ACTIVE_BAR)}
                          >
                            {s.mark?.color === "on-fire" && <SessionFire />}
                            {cell}
                          </div>
                        ) : (
                          cell
                        )
                      })}
                      <div
                        className={cn("justify-self-end", PIN_RIGHT)}
                        data-pinned
                        onPointerDownCapture={() => setCopyCell(null)}
                      >
                        {s.mark?.color === "on-fire" && <SessionFire />}
                        {menuButton}
                      </div>
                      {/* Positioned behind the cells, it takes no place in the grid. */}
                      {s.mark?.color === "on-fire" && <SessionFire />}
                      {pickedSet.has(s.id) && <span data-pick aria-hidden className={PICK_TINT} />}
                    </>
                  )}
                </ContextMenuRow>
              )}
            />
          </div>
        )}
      </div>

      <SessionDescriptionDialog session={describing} onClose={() => setDescribing(null)} />
      <SessionWebDavDialog session={webdavSession} onClose={() => setWebdavSession(null)} />
      {/* Its code (the icon picker and the icon catalogs) the first time a
          mark is set, then kept mounted so it closes as it opened. */}
      {(marking !== null || markDialogCode.current()) && <MarkDialog target={marking} onClose={() => setMarking(null)} />}
      <Popover open={searchTarget !== null} onOpenChange={(open) => !open && setSearchTarget(null)}>
        <PopoverContent anchor={searchTarget?.anchor} align={searchTarget?.align ?? "start"} className="w-72">
          {searchTarget && (
            <SessionSearchEditor
              key={activeSearch ?? ""}
              initial={activeSearch ?? ""}
              onApply={(next) => {
                onSearchChange?.(next)
                setSearchTarget(null)
              }}
              onClear={() => {
                onSearchChange?.("")
                setSearchTarget(null)
              }}
            />
          )}
        </PopoverContent>
      </Popover>
      <Popover open={filterTarget !== null} onOpenChange={(open) => !open && setFilterTarget(null)}>
        <PopoverContent anchor={filterTarget?.anchor} align="start" className="w-72">
          {filterTarget && filterColumn && (
            <SessionFilterEditor
              key={filterTarget.column}
              column={filterColumn}
              operationId={operationId}
              initial={filterOf(layout, filterTarget.column)}
              onApply={(f) => {
                onLayoutChange(setFilter(layout, filterTarget.column, f))
                setFilterTarget(null)
              }}
              onClear={() => {
                onLayoutChange(setFilter(layout, filterTarget.column, null))
                setFilterTarget(null)
              }}
            />
          )}
        </PopoverContent>
      </Popover>
    </div>
  )
}

/**
 * One header cell: drag it to move the column, click its label to sort, the
 * funnel to filter (shown on hover, and always while the column is filtered).
 */
function HeaderCell({
  column,
  pinned,
  afterCheck,
  onSize,
  onSized,
  layout,
  cellRef,
  onSort,
  onFilter,
  onContextMenu,
}: {
  column: SessionColumnDef
  /** Stays in view as the table scrolls sideways. */
  pinned: boolean
  /** Pinned after the selection's pinned checkbox. */
  afterCheck: boolean
  /** Its width as dragged; onSized on release (null: back to its own). */
  onSize: (px: number) => void
  onSized: (px: number | null) => void
  layout: SessionsLayout
  cellRef: (el: HTMLElement | null) => void
  onSort: () => void
  onFilter: () => void
  onContextMenu: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: column.id })
  const sorted = layout.sort?.column === column.id ? layout.sort.direction : null
  const filtered = filterOf(layout, column.id) !== undefined
  return (
    <div
      ref={(el) => {
        setNodeRef(el)
        cellRef(el)
      }}
      style={{ transform: CSS.Translate.toString(transform), transition }}
      className={cn(
        "group/header relative -mx-1 flex min-w-0 cursor-grab items-center gap-0.5 rounded px-1 py-0 select-none hover:bg-muted active:cursor-grabbing",
        // Its -mx-1 and the row's padding, as the cells' PIN_LEFT; after the
        // pinned checkbox while selecting, its -mx-1 and the gap (PIN_AFTER_CHECK).
        pinned && cn(PINNED_HEADER, "-my-0.5 self-stretch rounded-none py-0.5", afterCheck ? "left-[36px] -ml-4 pl-4" : "left-0 -ml-5 pl-5"),
        isDragging && "z-10 bg-muted shadow-sm",
        (sorted || filtered) && "text-foreground",
      )}
      onContextMenu={onContextMenu}
      {...attributes}
      {...listeners}
    >
      <button
        type="button"
        className={cn("flex min-w-0 items-center gap-1 uppercase", column.sortable ? "cursor-pointer" : "cursor-grab")}
        onClick={column.sortable ? onSort : undefined}
        title={column.sortable ? `Sort by ${column.label}` : column.label}
      >
        <span className="truncate">{column.label}</span>
        {sorted === "ASC" && <ArrowUpIcon className="size-3 shrink-0" />}
        {sorted === "DESC" && <ArrowDownIcon className="size-3 shrink-0" />}
      </button>
      <button
        type="button"
        aria-label={`Filter ${column.label}`}
        title={filtered ? `Filtered: ${describeFilter(filterOf(layout, column.id)!)}` : `Filter ${column.label}`}
        className={cn(
          "ml-auto shrink-0 cursor-pointer rounded p-0.5 hover:bg-background",
          filtered ? "text-foreground" : "opacity-0 group-hover/header:opacity-60",
        )}
        // The funnel opens the filter; it must not start a drag.
        onPointerDown={(e) => e.stopPropagation()}
        onClick={onFilter}
      >
        <FilterIcon className={cn("size-3", filtered && "fill-current")} />
      </button>
      <ResizeHandle column={column} onSize={onSize} onSized={onSized} />
    </div>
  )
}

/**
 * A header's right edge: dragged, it sizes the column; a double click fits
 * it to the widest value on screen (and its label).
 */
function ResizeHandle({
  column,
  onSize,
  onSized,
}: {
  column: SessionColumnDef
  onSize: (px: number) => void
  onSized: (px: number | null) => void
}) {
  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label={`Resize ${column.label}`}
      title="Drag to resize; double-click to fit"
      className="absolute inset-y-0 -right-2 z-[3] w-3 cursor-col-resize after:absolute after:inset-y-1 after:left-1/2 after:w-px after:bg-border after:opacity-0 group-hover/header:after:opacity-100 hover:after:bg-primary"
      // Its own drag, not the column's move nor a sort.
      onPointerDown={(e) => {
        e.stopPropagation()
        e.preventDefault()
        const cell = e.currentTarget.parentElement!
        const start = e.clientX
        // The column's width: the header cell overhangs it by its -mx-1, 4px a side.
        const from = cell.getBoundingClientRect().width - 8
        let px: number | null = null
        const move = (ev: PointerEvent) => {
          // A click (or a double click's) is no drag: nothing changes.
          if (px === null && Math.abs(ev.clientX - start) < 3) return
          px = Math.max(column.min / 2, from + ev.clientX - start)
          onSize(px)
        }
        const up = () => {
          window.removeEventListener("pointermove", move)
          window.removeEventListener("pointerup", up)
          if (px !== null) onSized(px)
        }
        window.addEventListener("pointermove", move)
        window.addEventListener("pointerup", up)
      }}
      onClick={(e) => e.stopPropagation()}
      onDoubleClick={(e) => {
        e.stopPropagation()
        // The header's own (its label, the sort arrow, the funnel), then
        // each row on screen's; the header cell overhangs its column by 8px.
        let widest = naturalWidth(e.currentTarget.parentElement!) - 8
        for (const el of document.querySelectorAll<HTMLElement>(`[data-cell][data-column="${column.id}"]`)) {
          widest = Math.max(widest, naturalWidth(el.firstElementChild as HTMLElement | null))
        }
        onSized(Math.ceil(widest) + 2)
      }}
    />
  )
}

/**
 * How wide an element would be uncut: laid out at max-content for a moment
 * (its parts side by side, none truncated), then put back.
 */
function naturalWidth(el: HTMLElement | null): number {
  if (!el) return 0
  const { width, minWidth, maxWidth, flex } = el.style
  el.style.width = "max-content"
  el.style.minWidth = "max-content"
  el.style.maxWidth = "none"
  el.style.flex = "none"
  const w = el.getBoundingClientRect().width
  Object.assign(el.style, { width, minWidth, maxWidth, flex })
  return w
}

/**
 * A cell's value as text, for Copy: its value's title, else its text (read
 * now, not the cell's own title, which is the text as titleIfCut found it).
 */
function cellText(cell: HTMLElement): string {
  const t = (cell.querySelector<HTMLElement>("[title]")?.title || cell.innerText).trim()
  return t === "—" ? "" : t
}

/** Gives a cell whose text is cut its whole text as a title, unless it has one; the pointer leaving takes it off. */
function titleIfCut(cell: HTMLElement) {
  if (cell.querySelector("[title]") || cell.title) return
  const cut = [...cell.querySelectorAll<HTMLElement>("*")].some((el) => el.scrollWidth > el.clientWidth + 1)
  if (cut) cell.title = cell.innerText.trim()
}

/** The header's right-click menu: about the column clicked, then the table. */
function HeaderMenu({
  folders,
  column,
  archived,
  onArchivedChange,
  hasSearch,
  onSearch,
  onClearSearch,
  onClearAllFilters,
  layout,
  onLayoutChange,
  onFilter,
}: {
  folders: FolderControls
  column: SessionColumnId | null
  archived: boolean
  onArchivedChange: (archived: boolean) => void
  hasSearch: boolean
  onSearch?: (column: SessionColumnId | null) => void
  onClearSearch?: () => void
  onClearAllFilters: () => void
  layout: SessionsLayout
  onLayoutChange: (layout: SessionsLayout | null) => void
  onFilter: (column: SessionColumnId) => void
}) {
  const col = column ? SESSION_COLUMN_BY_ID.get(column) : undefined
  const i = column ? layout.columns.indexOf(column) : -1
  const sorted = col && layout.sort?.column === col.id ? layout.sort.direction : null
  const filtered = col ? filterOf(layout, col.id) !== undefined : false
  return (
    <ContextMenuContent className="min-w-52">
      {col && (
        <>
          {col.sortable && (
            <>
              <ContextMenuItem
                disabled={sorted === "ASC"}
                onClick={() => onLayoutChange(setSort(layout, { column: col.id, direction: "ASC" }))}
              >
                <ArrowUpIcon />
                Sort ascending
              </ContextMenuItem>
              <ContextMenuItem
                disabled={sorted === "DESC"}
                onClick={() => onLayoutChange(setSort(layout, { column: col.id, direction: "DESC" }))}
              >
                <ArrowDownIcon />
                Sort descending
              </ContextMenuItem>
              {sorted && (
                <ContextMenuItem onClick={() => onLayoutChange(setSort(layout, null))}>
                  <ListRestartIcon />
                  Clear sort (newest first)
                </ContextMenuItem>
              )}
              <ContextMenuSeparator />
            </>
          )}
          <ContextMenuItem onClick={() => onFilter(col.id)}>
            <FilterIcon />
            {filtered ? "Edit filter…" : "Filter…"}
          </ContextMenuItem>
          {filtered && (
            <ContextMenuItem onClick={() => onLayoutChange(setFilter(layout, col.id, null))}>
              <FilterXIcon />
              Clear filter
            </ContextMenuItem>
          )}
          <ContextMenuSeparator />
          <ContextMenuItem disabled={i <= 0} onClick={() => onLayoutChange(shiftColumn(layout, col.id, -1))}>
            <ArrowLeftIcon />
            Move left
          </ContextMenuItem>
          <ContextMenuItem
            disabled={i < 0 || i >= layout.columns.length - 1}
            onClick={() => onLayoutChange(shiftColumn(layout, col.id, 1))}
          >
            <ArrowRightIcon />
            Move right
          </ContextMenuItem>
          {layout.widths[col.id] && (
            <ContextMenuItem onClick={() => onLayoutChange(sizeColumn(layout, col.id, null))}>
              <MoveHorizontalIcon />
              Reset width
            </ContextMenuItem>
          )}
          <ContextMenuItem
            disabled={layout.columns.length === 1}
            onClick={() => onLayoutChange(toggleColumn(layout, col.id))}
          >
            <EyeOffIcon />
            Hide column
          </ContextMenuItem>
          <ContextMenuSeparator />
        </>
      )}
      <TableMenuItems
        column={column}
        archived={archived}
        onArchivedChange={onArchivedChange}
        hasSearch={hasSearch}
        onSearch={onSearch}
        onClearSearch={onClearSearch}
        onClearAllFilters={onClearAllFilters}
        layout={layout}
        onLayoutChange={onLayoutChange}
        folders={folders}
      />
    </ContextMenuContent>
  )
}

/**
 * The table's own items, the same in the header's menu and a row's, last in
 * both: search, which columns show (one added beside the column the menu is
 * about), archived sessions, the filters, the layout's reset.
 */
function TableMenuItems({
  column,
  archived,
  onArchivedChange,
  hasSearch,
  onSearch,
  onClearSearch,
  onClearAllFilters,
  layout,
  onLayoutChange,
  folders,
}: {
  folders: FolderControls
  column: SessionColumnId | null
  archived: boolean
  onArchivedChange: (archived: boolean) => void
  hasSearch: boolean
  onSearch?: (column: SessionColumnId | null) => void
  onClearSearch?: () => void
  onClearAllFilters: () => void
  layout: SessionsLayout
  onLayoutChange: (layout: SessionsLayout | null) => void
}) {
  return (
    <>
      {onSearch && (
        <ContextMenuItem onClick={() => onSearch(column)}>
          <SearchIcon />
          {hasSearch ? "Edit search…" : "Search…"}
        </ContextMenuItem>
      )}
      {hasSearch && onClearSearch && (
        <ContextMenuItem onClick={onClearSearch}>
          <FilterXIcon />
          Clear search
        </ContextMenuItem>
      )}
      <ContextMenuSub>
        <ContextMenuSubTrigger>
          <FolderIcon />
          Folder
        </ContextMenuSubTrigger>
        <ContextMenuSubContent className="max-h-80 overflow-y-auto">
          <ContextMenuCheckboxItem checked={folders.current === null} closeOnClick onCheckedChange={() => folders.onSelect(null)}>
            All
          </ContextMenuCheckboxItem>
          {folders.list.length > 0 && (
            <ContextMenuCheckboxItem checked={folders.current === UNFILED} closeOnClick onCheckedChange={() => folders.onSelect(UNFILED)}>
              Unfiled
            </ContextMenuCheckboxItem>
          )}
          {folders.list.map((f) => (
            <ContextMenuCheckboxItem key={f.id} checked={folders.current === f.id} closeOnClick onCheckedChange={() => folders.onSelect(f.id)}>
              <FolderGlyph folder={f} />
              {f.name}
            </ContextMenuCheckboxItem>
          ))}
          {folders.canWrite && (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem onClick={() => folders.onNew()}>
                <FolderPlusIcon />
                New folder…
              </ContextMenuItem>
            </>
          )}
        </ContextMenuSubContent>
      </ContextMenuSub>
      <ContextMenuSub>
        <ContextMenuSubTrigger>
          <Columns3Icon />
          Columns
        </ContextMenuSubTrigger>
        <ContextMenuSubContent className="max-h-96 overflow-y-auto">
          {SESSION_COLUMNS.map((c) => (
            <ContextMenuCheckboxItem
              key={c.id}
              checked={layout.columns.includes(c.id)}
              disabled={layout.columns.length === 1 && layout.columns[0] === c.id}
              // Added next to the column the menu is about.
              onCheckedChange={() => onLayoutChange(toggleColumn(layout, c.id, column))}
            >
              {c.id === "number" ? "Number" : c.label}
            </ContextMenuCheckboxItem>
          ))}
        </ContextMenuSubContent>
      </ContextMenuSub>
      {/* Says what it does: the other view. */}
      <ContextMenuItem onClick={() => onArchivedChange(!archived)}>
        {archived ? <ArchiveXIcon /> : <ArchiveIcon />}
        {archived ? "Hide archived sessions" : "Show archived sessions"}
      </ContextMenuItem>
      {layout.filters.length > 0 && (
        <ContextMenuItem onClick={onClearAllFilters}>
          <FilterXIcon />
          Clear all filters
        </ContextMenuItem>
      )}
      <ContextMenuItem onClick={() => onLayoutChange(null)}>
        <ListRestartIcon />
        Reset to default
      </ContextMenuItem>
    </>
  )
}

/** The button at the header's end: which columns show, search, and the reset. */
function ColumnsButton({
  buttonRef,
  layout,
  onLayoutChange,
  archived,
  onArchivedChange,
  hasSearch,
  onSearch,
  onClearSearch,
}: {
  buttonRef: React.Ref<HTMLButtonElement>
  layout: SessionsLayout
  onLayoutChange: (layout: SessionsLayout | null) => void
  archived: boolean
  onArchivedChange: (archived: boolean) => void
  hasSearch: boolean
  onSearch?: () => void
  onClearSearch?: () => void
}) {
  const isDefault = JSON.stringify(layout) === JSON.stringify(DEFAULT_SESSIONS_LAYOUT)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button ref={buttonRef} variant="ghost" size="icon-xs" aria-label="Columns" title="Columns" className="size-4.5 justify-self-end">
            <Columns3Icon />
          </Button>
        }
      />
      <DropdownMenuContent align="end" className="max-h-96 min-w-52 overflow-y-auto">
        {/* A label must sit in a group, or Base UI throws. */}
        <DropdownMenuGroup>
          <DropdownMenuLabel>Columns</DropdownMenuLabel>
          {SESSION_COLUMNS.map((c) => (
            <DropdownMenuCheckboxItem
              key={c.id}
              checked={layout.columns.includes(c.id)}
              disabled={layout.columns.length === 1 && layout.columns[0] === c.id}
              onCheckedChange={() => onLayoutChange(toggleColumn(layout, c.id))}
            >
              {c.id === "number" ? "Number" : c.label}
            </DropdownMenuCheckboxItem>
          ))}
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        {onSearch && (
          <DropdownMenuItem onClick={onSearch}>
            <SearchIcon />
            {hasSearch ? "Edit search…" : "Search…"}
          </DropdownMenuItem>
        )}
        {hasSearch && onClearSearch && (
          <DropdownMenuItem onClick={onClearSearch}>
            <FilterXIcon />
            Clear search
          </DropdownMenuItem>
        )}
        <DropdownMenuItem onClick={() => onArchivedChange(!archived)}>
          {archived ? <ArchiveXIcon /> : <ArchiveIcon />}
          {archived ? "Hide archived sessions" : "Show archived sessions"}
        </DropdownMenuItem>
        <DropdownMenuItem disabled={isDefault} onClick={() => onLayoutChange(null)}>
          <ListRestartIcon />
          Reset to default
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

/** The filters in force, above the table: a click edits one, × removes it. */
function FilterChips({
  selectionBar,
  search,
  searchChipRef,
  onEditSearch,
  onClearSearch,
  layout,
  onEdit,
  onRemove,
  onClearAll,
}: {
  /** The bulk-action bar while rows are selected; it leads the row. */
  selectionBar: ReactNode
  search: string | null
  searchChipRef: React.Ref<HTMLSpanElement>
  onEditSearch: (anchor: HTMLElement) => void
  onClearSearch: () => void
  layout: SessionsLayout
  onEdit: (column: SessionColumnId, anchor: HTMLElement) => void
  onRemove: (column: SessionColumnId) => void
  onClearAll: () => void
}) {
  const filterCount = layout.filters.length + (search ? 1 : 0)
  if (filterCount === 0 && !selectionBar) return null
  return (
    // A strip across the top of the table, as wide as it.
    <div className="flex flex-wrap items-center gap-1.5 border-b px-2 py-1">
      {selectionBar}
      {search && (
        <span
          ref={searchChipRef}
          className="inline-flex max-w-full items-center rounded-md border bg-card text-xs"
        >
          <button
            type="button"
            className="flex min-w-0 cursor-pointer items-center gap-1 py-0.5 pr-1 pl-2 hover:text-foreground"
            onClick={(e) => onEditSearch(e.currentTarget.parentElement as HTMLElement)}
          >
            <SearchIcon className="size-3 shrink-0" />
            <span className="font-medium">Search</span>
            <span className="truncate text-muted-foreground">&quot;{search}&quot;</span>
          </button>
          <button
            type="button"
            aria-label="Remove the search filter"
            className="mr-0.5 cursor-pointer rounded p-0.5 text-muted-foreground hover:text-foreground"
            onClick={onClearSearch}
          >
            <XIcon className="size-3" />
          </button>
        </span>
      )}
      {layout.filters.map((f) => {
        const col = SESSION_COLUMN_BY_ID.get(f.column)!
        const hidden = !layout.columns.includes(f.column)
        return (
          <span
            key={f.column}
            className="inline-flex max-w-full items-center rounded-md border bg-card text-xs"
            title={hidden ? "This column is hidden; its filter still applies" : undefined}
          >
            <button
              type="button"
              className="flex min-w-0 cursor-pointer items-center gap-1 py-0.5 pr-1 pl-2 hover:text-foreground"
              onClick={(e) => onEdit(f.column, e.currentTarget.parentElement as HTMLElement)}
            >
              <FilterIcon className="size-3 shrink-0" />
              <span className={cn("font-medium", hidden && "italic")}>{col.id === "number" ? "Number" : col.label}</span>
              <span className="truncate text-muted-foreground">{describeFilter(f)}</span>
            </button>
            <button
              type="button"
              aria-label={`Remove the ${col.label} filter`}
              className="mr-0.5 cursor-pointer rounded p-0.5 text-muted-foreground hover:text-foreground"
              onClick={() => onRemove(f.column)}
            >
              <XIcon className="size-3" />
            </button>
          </span>
        )
      })}
      {filterCount > 1 && (
        <Button variant="ghost" size="xs" onClick={onClearAll}>
          Clear all
        </Button>
      )}
    </div>
  )
}

/**
 * A session row's menu: interact with it, its details (the session's, its
 * build's, and its build's targets where the build has a bind connection),
 * mark it, file it, build a minion that comes back to it.
 */
function SessionMenu({
  session: s,
  canWrite,
  persistable,
  onSelect,
  selected,
  onEditDescription,
  onMark,
  onInteract,
  onMedia,
  onFileBrowser,
  onRegistryBrowser,
  onWebDav,
  copyCell,
  table,
  folders,
}: {
  folders: FolderControls
  /** The table's items, after the session's (TableMenuItems). */
  table: {
    column: SessionColumnId | null
    archived: boolean
    onArchivedChange: (archived: boolean) => void
    hasSearch: boolean
    onSearch?: (column: SessionColumnId | null) => void
    onClearSearch?: () => void
    onClearAllFilters: () => void
    layout: SessionsLayout
    onLayoutChange: (layout: SessionsLayout | null) => void
    folders: FolderControls
  }
  /** The cell a right click opened the menu from: its value to copy. */
  copyCell?: { label: string; text: string } | null
  session: MinionSessionFieldsFragment
  canWrite: boolean
  persistable: boolean
  /** Opens the description's editor. */
  onEditDescription: () => void
  /** Opens the caller's mark for the session. */
  onMark: () => void
  /** Opens the session in the work pane. */
  onInteract: () => void
  /** Opens the session's machine's recordings and screenshots. */
  onMedia: () => void
  /** Opens its machine's file browser in the work pane. */
  onFileBrowser: () => void
  onRegistryBrowser: () => void
  /** Opens the WebDAV connection info modal for this session. */
  onWebDav: () => void
  /** Picks the row for bulk actions (or unpicks it). */
  onSelect: () => void
  selected: boolean
}) {
  const modals = useRecordModals()
  const openMachine = useOpenSessionMachine()
  const archive = useSetMinionSessionArchived()
  // Fetched as the menu opens (it mounts then), so Details knows by the time it is pointed at.
  const hasTargets = (useBindConnections(s.buildId).data ?? []).length > 0
  const why = !canWrite
    ? "Needs operator in this operation"
    : !persistable
      ? `The ${s.moduleName} factory's minions do not claim persisted sessions`
      : undefined
  return (
    <>
      {copyCell?.text && (
        <>
          <ContextMenuItem onClick={() => void copyToClipboard(copyCell.text, copyCell.label.toLowerCase())}>
            <CopyIcon />
            Copy {copyCell.label.toLowerCase()}
          </ContextMenuItem>
          <ContextMenuSeparator />
        </>
      )}
      <ContextMenuItem onClick={onInteract}>
        <SquareTerminalIcon />
        Interact
      </ContextMenuItem>
      <ContextMenuSub>
        <ContextMenuSubTrigger>
          <FolderTreeIcon />
          Browsers
        </ContextMenuSubTrigger>
        <ContextMenuSubContent>
          <ContextMenuItem onClick={onFileBrowser}>
            <FolderTreeIcon />
            File Browser
          </ContextMenuItem>
          {s.os === "windows" && (
            <ContextMenuItem onClick={onRegistryBrowser}>
              <DatabaseIcon />
              Registry Browser
            </ContextMenuItem>
          )}
          <ContextMenuItem onClick={onMedia}>
            <ImagesIcon />
            Media
          </ContextMenuItem>
          <ContextMenuItem onClick={onWebDav}>
            <FolderSyncIcon />
            WebDAV
          </ContextMenuItem>
        </ContextMenuSubContent>
      </ContextMenuSub>
      <ConnectTargetMenu s={s} canWrite={canWrite} onInteract={onInteract} />
      <SwitchConnectionMenu s={s} canWrite={canWrite} />
      {/* The session's own record, and the build its minion came from. */}
      <ContextMenuSub>
        <ContextMenuSubTrigger>
          <InfoIcon />
          Details
        </ContextMenuSubTrigger>
        <ContextMenuSubContent>
          <ContextMenuItem onClick={() => modals.open({ kind: "build", id: s.buildId })}>
            <HammerIcon />
            Build details
          </ContextMenuItem>
          <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id })}>
            <MonitorDotIcon />
            Session details
          </ContextMenuItem>
          {s.state !== "RESERVED" && (
            <ContextMenuItem onClick={() => openMachine(s.id)}>
              <ServerIcon />
              Machine details
            </ContextMenuItem>
          )}
          <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id, tab: "timeline" })}>
            <ChartNoAxesGanttIcon />
            Timeline
          </ContextMenuItem>
          {/* The session's details on their tabs, in the tabs' order:
              Connections (how many after), then Feedback (its unread
              feedback after). */}
          <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id, tab: "connections" })}>
            <CableIcon />
            Connections
            {s.connCount > 0 && <span className="ml-auto pl-4 text-xs text-muted-foreground tabular-nums">{s.connCount}</span>}
          </ContextMenuItem>
          <ContextMenuItem onClick={() => modals.open({ kind: "session", id: s.id, tab: "feedback" })}>
            <MessageSquareWarningIcon />
            Feedback
            <FeedbackCounts errors={s.feedbackErrors} warnings={s.feedbackWarnings} infos={s.feedbackInfos} className="ml-auto pl-4 text-xs" />
          </ContextMenuItem>
          {hasTargets && (
            <ContextMenuItem onClick={() => modals.open({ kind: "build", id: s.buildId, tab: "targets" })}>
              <CrosshairIcon />
              Targets
            </ContextMenuItem>
          )}
        </ContextMenuSubContent>
      </ContextMenuSub>
      <ContextMenuSeparator />
      {/* Any member selects: marking many is theirs too (archiving, in the
          bar, stays an operator's). */}
      <ContextMenuItem onClick={onSelect}>
        <ListChecksIcon />
        {selected ? "Unselect" : "Select"}
      </ContextMenuItem>
      {canWrite && (
        <ContextMenuItem onClick={onEditDescription}>
          <PencilIcon />
          Edit description…
        </ContextMenuItem>
      )}
      <ContextMenuSeparator />
      {/* A mark is the caller's own: any member marks. */}
      <ContextMenuItem onClick={onMark}>
        <TagIcon />
        Mark…
      </ContextMenuItem>
      {canWrite && (
        <ContextMenuSub>
          <ContextMenuSubTrigger>
            <FolderInputIcon />
            Move to folder
          </ContextMenuSubTrigger>
          <ContextMenuSubContent className="max-h-80 overflow-y-auto">
            {folders.list.map((f) => (
              <ContextMenuItem key={f.id} disabled={s.folderId === f.id} onClick={() => folders.moveTo(f.id, { ids: [s.id] })}>
                <FolderGlyph folder={f} />
                {f.name}
              </ContextMenuItem>
            ))}
            {folders.list.length > 0 && <ContextMenuSeparator />}
            <ContextMenuItem onClick={() => folders.onNew({ ids: [s.id] })}>
              <FolderPlusIcon />
              New folder…
            </ContextMenuItem>
            {s.folderId && (
              <ContextMenuItem onClick={() => folders.moveTo(null, { ids: [s.id] })}>
                <FolderMinusIcon />
                Remove from folder
              </ContextMenuItem>
            )}
          </ContextMenuSubContent>
        </ContextMenuSub>
      )}
      <ContextMenuItem
        disabled={why !== undefined}
        title={why}
        onClick={() => modals.open({ kind: "new-build", factory: s.moduleName, from: s.buildId, session: s.id })}
      >
        <PinIcon />
        Build with persisted session
      </ContextMenuItem>
      <ContextMenuItem
        disabled={!canWrite}
        title={canWrite ? undefined : "Needs operator in this operation"}
        onClick={() => archive.mutate({ id: s.id, archived: !s.archived })}
      >
        {s.archived ? <ArchiveRestoreIcon /> : <ArchiveIcon />}
        {s.archived ? "Restore" : "Archive"}
      </ContextMenuItem>
      <ContextMenuSeparator />
      <TableMenuItems {...table} />
    </>
  )
}

/**
 * The bar while sessions are selected: how many, the bulk action of the view
 * (Archive, or Restore among the archived), "select all matching" once every
 * loaded row is picked and more match, and Done. An action on all matching
 * asks first: it reaches rows not on screen.
 */
function SelectionBar({
  operationId,
  archived,
  search,
  canWrite,
  selection,
  picked,
  loaded,
  total,
  filters,
  onSelectAll,
  onMark,
  onDone,
  folders,
}: {
  folders: FolderControls
  operationId: string
  archived: boolean
  search: string | null
  canWrite: boolean
  selection: SessionSelection
  picked: string[]
  loaded: number
  total: number
  filters: SessionsLayout["filters"]
  onSelectAll: () => void
  /** Opens the mark for every selected session. */
  onMark: () => void
  onDone: () => void
}) {
  const bulk = useSetMinionSessionsArchived()
  const [confirming, setConfirming] = useState(false)
  const count = selection.all ? total : picked.length
  const verb = archived ? "Restore" : "Archive"
  const matching = { archived, folderId: folders.current, search, filters }
  const run = () => {
    setConfirming(false)
    bulk.mutate(
      {
        operationId,
        archived: !archived,
        ...(selection.all ? { matching } : { ids: picked }),
      },
      {
        onSuccess: (data) => {
          const n = data.setMinionSessionsArchived
          toast.success(`${archived ? "Restored" : "Archived"} ${n} ${n === 1 ? "session" : "sessions"}`)
          onDone()
        },
        onError: (err) => toast.error(errorMessage(err, `Failed to ${verb.toLowerCase()} the sessions`)),
      },
    )
  }
  return (
    <span className="inline-flex flex-wrap items-center gap-1.5 rounded-md border border-foreground/30 bg-muted px-2 py-0.5 text-xs">
      <ListChecksIcon className="size-3 shrink-0" />
      <span className="font-medium">
        {selection.all ? `All ${total} matching selected` : `${count} selected`}
      </span>
      {!selection.all && picked.length === loaded && total > loaded && (
        <Button variant="link" size="xs" className="h-auto px-0 text-xs" onClick={onSelectAll}>
          Select all {total} matching
        </Button>
      )}
      {canWrite &&
        (confirming ? (
          <>
            <span>
              {verb} {count} sessions?
            </span>
            <Button size="xs" onClick={run} disabled={bulk.isPending}>
              {verb}
            </Button>
            <Button size="xs" variant="ghost" onClick={() => setConfirming(false)}>
              Cancel
            </Button>
          </>
        ) : (
          <Button
            size="xs"
            variant="outline"
            disabled={bulk.isPending || count === 0}
            onClick={() => (selection.all ? setConfirming(true) : run())}
          >
            {archived ? <ArchiveRestoreIcon /> : <ArchiveIcon />}
            {verb}
          </Button>
        ))}
      <Button size="xs" variant="outline" disabled={count === 0} onClick={onMark}>
        <TagIcon />
        Mark…
      </Button>
      {canWrite && (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button size="xs" variant="outline" disabled={count === 0}>
                <FolderInputIcon />
                Move to folder
              </Button>
            }
          />
          <DropdownMenuContent align="start" className="max-h-80 overflow-y-auto">
            {folders.list.map((f) => (
              <DropdownMenuItem
                key={f.id}
                onClick={() =>
                  folders.moveTo(f.id, selection.all ? { matching } : { ids: picked }, onDone)
                }
              >
                <FolderGlyph folder={f} />
                {f.name}
              </DropdownMenuItem>
            ))}
            {folders.list.length > 0 && <DropdownMenuSeparator />}
            <DropdownMenuItem
              onClick={() =>
                folders.moveTo(null, selection.all ? { matching } : { ids: picked }, onDone)
              }
            >
              <FolderMinusIcon />
              Remove from folder
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      <Button size="xs" variant="ghost" onClick={onDone} title="Done (Esc)">
        Done
      </Button>
    </span>
  )
}

const markDialogCode = preloadable(() => import("./session-mark-dialog"))

function MarkDialog({ target, onClose }: { target: SessionMarkTarget | null; onClose: () => void }) {
  const code = useLoaded(markDialogCode)
  return code && <code.SessionMarkDialog target={target} onClose={onClose} />
}
