import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from "react"
import { GroupedVirtuoso, type Components, type GroupedVirtuosoHandle } from "react-virtuoso"
import {
  ArrowDownIcon,
  CheckIcon,
  CopyIcon,
  CornerLeftUpIcon,
  ListTreeIcon,
  LoaderIcon,
  MessageSquareTextIcon,
  PlayIcon,
  RotateCcwIcon,
  SearchIcon,
  SquareIcon,
  StarIcon,
  StarOffIcon,
  TerminalIcon,
  TimerIcon,
  Trash2Icon,
  WorkflowIcon,
  XIcon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from "@/components/ui/context-menu"
import type { MinionTaskFilter } from "@/graphql/hooks/minion-tasks"
import { useNow } from "@/hooks/use-now"
import { useSteadyTitle } from "@/hooks/use-steady-title"
import { dayKey, type DayKey } from "@/lib/calendar"
import { dayGroup, formatAbsolute } from "@/lib/relative-time"
import { formatDateTime } from "@/lib/date-format"
import { cn } from "@/lib/utils"
import { fromWithin } from "@/lib/portal-events"
import { lineOf, type CommandDef } from "./command-line"
import { clock, FINISHED, markedBy, useTaskActions, useToggleImportant, type Task } from "./task-actions"
import { LazyScheduleStopDialog } from "./lazy-schedule-stop-dialog"
import { preloadScheduleStopDialog } from "./schedule-stop-dialog-code"
import { emptyListText } from "./task-filter"
import { ImportantIcon, StateIcon } from "./task-state"
import { FeedbackLevelIcon } from "./feedback-parts"
import { feedbackSummary } from "./feedback-values"
import { useTaskWaiting } from "@/components/targets/use-task-waiting"
import { TaskAs } from "./task-as"
import { subtaskText } from "./composite-values"
import {
  advanceVirtualWindow,
  dayGroups,
  earliestRowDay,
  findDayJumpTarget,
  TASK_LIST_FIRST_INDEX,
  type TaskTreePlace,
  type TaskTreeRow,
  type VirtualWindow,
} from "./task-tree"
import { TaskDateJump } from "./task-date-jump"
import { commentAuthorOf, firstCommentLine, issuerOf } from "./task-issuer"
import "./task-list.css"

// The left of a session's console: its tasks, a row each, oldest at the
// top and the newest at the bottom by the command line, under a heading
// for each day; a composite task's subtasks right under it, a tree's lines
// joining them as a process list's (task-tree.ts). A click or ↑ and ↓
// pick the one shown beside it; a row's context menu stops it, runs it
// again, copies its command or output, or marks it important (S does too):
// a star then stands for its state: yellow when it went well, else in its
// state's color. Older tasks load
// at the top. Above them, a search of their lines and a switch to the
// important ones alone, both core's (Ctrl+F in the list goes to the
// search). A composite command's task can be shown with its subtasks alone
// (a chip says so, and goes back to every task); a subtask's row says what
// its composite's factory named it.

interface TaskListContext {
  loadingOlder: boolean
}

const virtuosoComponents: Components<unknown, TaskListContext> = {
  // As wide as the widest line, every row with it: long lines scroll
  // sideways, not cut. What is centered stays in view (InView).
  List: ({ style, children, ref, "data-testid": testId }) => (
    <div ref={ref} style={style} data-testid={testId} className="w-max min-w-full">
      {children}
    </div>
  ),
  Header: ({ context }) =>
    context?.loadingOlder ? (
      <div className="py-2">
        <InView>
          <LoaderIcon className="size-4 animate-spin text-muted-foreground" />
        </InView>
      </div>
    ) : null,
  // Keeps the newest row above the horizontal scrollbar: react-virtuoso sizes
  // its viewport with offsetHeight/getBoundingClientRect().height (which include
  // the horizontal scrollbar), so scrolling to "LAST" stops short by the bar's
  // height unless the list has footer room of its own.
  Footer: () => <div aria-hidden className="h-4" />,
}

/**
 * key as it was when the shown data was read: while a new key's data is
 * still coming (pending), the list keeps showing the last key's, and must
 * not start over until it changes.
 */
function useShownKey(key: string, pending: boolean): string {
  const [shown, setShown] = useState(key)
  if (!pending && shown !== key) setShown(key)
  return shown
}

export function TaskList({
  rows,
  loading,
  listKey,
  selectedId,
  followTrigger,
  onSelect,
  onStep,
  onQueued,
  commands,
  canWrite,
  hasOlder,
  loadingOlder,
  onLoadOlder,
  moved,
  onFollow,
  searchText,
  onSearchText,
  important,
  onImportant,
  importantCount,
  taskDays,
  compositeLine,
  onAllTasks,
  onShowComposite,
  filter,
  stale,
  canMark,
  onDeleteResult,
}: {
  /** Oldest first, each composite task's subtasks under it (taskTree). */
  rows: readonly TaskTreeRow<Task>[]
  /** The first page is still coming. */
  loading: boolean
  /** Identifies the session + filter so a new list opens at the bottom. */
  listKey: string
  selectedId: string | null
  /** Incremented when the user explicitly jumps to / queues the newest task. */
  followTrigger: number
  onSelect: (id: string) => void
  onStep: (by: -1 | 1) => void
  /** A task run again from a row's menu. */
  onQueued: (t: Task) => void
  commands: ReadonlyMap<string, CommandDef>
  canWrite: boolean
  hasOlder: boolean
  loadingOlder: boolean
  onLoadOlder: () => void
  /** The newest, when it moved on while another is picked. */
  moved: { task: Task; isNew: boolean } | null
  onFollow: () => void
  /** The search as typed; filter has it once core is asked. */
  searchText: string
  onSearchText: (text: string) => void
  /** The important tasks alone. */
  important: boolean
  onImportant: (on: boolean) => void
  /** How many of the session's tasks are marked important. */
  importantCount: number
  /** Calendar days (YYYY-MM-DD) in this session matching filter, including older unloaded pages. */
  taskDays?: readonly DayKey[]
  /** The composite task the list is narrowed to, with its subtasks, as its line says it; null for every task. */
  compositeLine: string | null
  /** Goes back to every task. */
  onAllTasks: () => void
  /** Shows a composite task with its subtasks, pick picked there. */
  onShowComposite?: (id: string, pick?: string) => void
  /** What the tasks shown were read with. */
  filter: MinionTaskFilter
  /** The tasks shown are another filter's, until this one's come. */
  stale: boolean
  /** Whether the caller marks tasks important: an operator, whatever the session's state. */
  canMark: boolean
  /** Opens confirmation to delete an ended command's result (admin only). */
  onDeleteResult?: (t: Task) => void
}) {
  const virtuosoRef = useRef<GroupedVirtuosoHandle>(null)
  const scrollerRef = useRef<HTMLElement | null>(null)
  const search = useRef<HTMLInputElement>(null)
  const revealSelectedRef = useRef(false)
  const marks = useToggleImportant()
  const [stopTarget, setStopTarget] = useState<Task | null>(null)
  // Today and Yesterday move on at midnight.
  const nowMs = useNow(60_000)

  const shownKey = useShownKey(listKey, stale)
  const [windowState, setWindowState] = useState<VirtualWindow>(() => ({
    key: shownKey,
    firstId: rows[0]?.task.id ?? null,
    firstItemIndex: TASK_LIST_FIRST_INDEX,
  }))
  const nextWindow = advanceVirtualWindow(windowState, shownKey, rows)
  if (nextWindow !== windowState) setWindowState(nextWindow)
  const firstItemIndex = nextWindow.firstItemIndex

  const [atBottomState, setAtBottomState] = useState<{ key: string; atBottom: boolean }>({
    key: shownKey,
    atBottom: true,
  })
  const atBottom = atBottomState.key === shownKey ? atBottomState.atBottom : true

  const [jumpRequest, setJumpRequest] = useState<{ key: string; follow: number; day: DayKey; id: number } | null>(null)
  const handledJumpRef = useRef(0)
  const activeJump =
    jumpRequest && jumpRequest.key === shownKey && jumpRequest.follow === followTrigger ? jumpRequest : null

  // Scroll to the newest task only when the user explicitly requests it
  // (runs a command, presses End, clicks Latest / New task banner).
  const lastFollowTrigger = useRef(followTrigger)
  useEffect(() => {
    if (followTrigger === lastFollowTrigger.current) return
    lastFollowTrigger.current = followTrigger
    if (rows.length > 0) {
      virtuosoRef.current?.scrollToIndex({ index: "LAST", align: "end" })
    }
  }, [followTrigger, rows.length])

  // Reveal the selected task when the user steps with ↑ / ↓.
  useEffect(() => {
    if (!revealSelectedRef.current || !selectedId) return
    revealSelectedRef.current = false
    const idx = rows.findIndex((r) => r.task.id === selectedId)
    if (idx >= 0) {
      virtuosoRef.current?.scrollIntoView({
        index: idx,
        behavior: "auto",
        calculateViewLocation: ({ itemTop, itemBottom, viewportTop, viewportBottom, locationParams }) => {
          const sb = scrollerRef.current ? scrollerRef.current.offsetHeight - scrollerRef.current.clientHeight : 0
          if (itemTop < viewportTop) return { ...locationParams, align: "start" }
          if (itemBottom > viewportBottom - sb) return { ...locationParams, align: "end", offset: sb }
          return null
        },
      })
    }
  }, [selectedId, rows])

  const selected = selectedId ? rows.find((r) => r.task.id === selectedId)?.task : undefined
  const activeDay = selected ? dayKey(new Date(selected.queuedAt)) : null
  const availableDays = useMemo(() => {
    const set = new Set<DayKey>(stale ? undefined : taskDays)
    for (const r of rows) set.add(dayKey(new Date(r.task.queuedAt)))
    return [...set].sort()
  }, [rows, stale, taskDays])
  const earliestDay = useMemo(() => earliestRowDay(rows, (t) => dayKey(new Date(t.queuedAt))), [rows])
  const jumping =
    activeJump !== null && (stale || loading || (hasOlder && (earliestDay === null || earliestDay >= activeJump.day)))

  // Jump to a picked calendar day: fetch older pages until the entire day is
  // loaded (or no older pages remain), then select and scroll to its start.
  useEffect(() => {
    if (!activeJump || handledJumpRef.current === activeJump.id || stale || loading) return
    if (hasOlder && (earliestDay === null || earliestDay >= activeJump.day)) {
      if (!loadingOlder) onLoadOlder()
      return
    }
    handledJumpRef.current = activeJump.id
    const target = findDayJumpTarget(rows, activeJump.day, (t) => dayKey(new Date(t.queuedAt)))
    if (!target) return
    onSelect(target.taskId)
    const id = requestAnimationFrame(() => {
      if (target.groupIndex !== null) {
        virtuosoRef.current?.scrollToIndex({ groupIndex: target.groupIndex, align: "start" })
      } else {
        virtuosoRef.current?.scrollToIndex({ index: target.rowIndex, align: "start" })
      }
    })
    return () => cancelAnimationFrame(id)
  }, [activeJump, stale, loading, earliestDay, rows, hasOlder, loadingOlder, onLoadOlder, onSelect])

  const groups = useMemo(() => {
    const now = new Date(nowMs)
    return dayGroups(rows, (t) => dayGroup(t.queuedAt, now))
  }, [rows, nowMs])
  const groupCounts = useMemo(() => groups.map((g) => g.count), [groups])
  const virtuosoContext = useMemo<TaskListContext>(() => ({ loadingOlder }), [loadingOlder])

  const jumpToLatest = () => {
    setJumpRequest(null)
    onFollow()
    if (rows.length > 0) {
      virtuosoRef.current?.scrollToIndex({ index: "LAST", align: "end" })
    }
  }

  // The list's keys: not those of a row's menu, a popup opened from it
  // (its arrows move in the menu, S is no star there).
  const onKeyDown = (e: KeyboardEvent) => {
    if (!fromWithin(e)) return
    if (e.key === "ArrowUp" || e.key === "ArrowDown") {
      e.preventDefault()
      revealSelectedRef.current = true
      onStep(e.key === "ArrowUp" ? -1 : 1)
    } else if (e.key === "End") {
      e.preventDefault()
      jumpToLatest()
    } else if (e.key.toLowerCase() === "s" && !e.ctrlKey && !e.metaKey && !e.altKey && canMark && selected) {
      e.preventDefault()
      marks.toggle(selected)
    }
  }
  // Ctrl+F in the list goes to its search, not the output's find.
  const onPaneKeyDown = (e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === "f" && fromWithin(e)) {
      e.preventDefault()
      e.stopPropagation()
      search.current?.focus()
      search.current?.select()
    }
  }

  return (
    <div className="relative flex min-h-0 flex-1 flex-col" onKeyDown={onPaneKeyDown}>
      <div className="flex items-center gap-1 border-b px-2 py-1">
        <TaskDateJump
          days={availableDays}
          activeDay={activeDay}
          jumping={jumping}
          onJump={(day) =>
            setJumpRequest((prev) => ({ key: shownKey, follow: followTrigger, day, id: (prev?.id ?? 0) + 1 }))
          }
        />
        <div className="relative min-w-0 flex-1">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            ref={search}
            value={searchText}
            onChange={(e) => onSearchText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape" && searchText !== "") {
                // Clears it; another Escape goes on (a dialog closes).
                e.preventDefault()
                e.stopPropagation()
                onSearchText("")
              } else if (e.key === "ArrowDown") {
                e.preventDefault()
                scrollerRef.current?.focus()
              }
            }}
            placeholder="Search commands"
            aria-label="Search the tasks' command lines"
            title={'What a task\'s line holds, case aside; "quoted" for whole words'}
            className="h-7 px-7 text-xs md:text-xs"
          />
          {searchText !== "" && (
            <button
              type="button"
              aria-label="Clear the search"
              onClick={() => {
                onSearchText("")
                search.current?.focus()
              }}
              className="absolute top-1/2 right-1.5 -translate-y-1/2 rounded-sm p-0.5 text-muted-foreground hover:text-foreground"
            >
              <XIcon className="size-3.5" />
            </button>
          )}
        </div>
        <Button
          variant={important ? "secondary" : "ghost"}
          size="xs"
          aria-pressed={important}
          aria-label="The important tasks alone"
          title={important ? "The important tasks alone: show them all" : "Show the important tasks alone"}
          onClick={() => onImportant(!important)}
        >
          <StarIcon />
          {importantCount > 0 && <span className="tabular-nums">{importantCount}</span>}
        </Button>
      </div>
      {compositeLine !== null && (
        <div className="flex items-baseline gap-1.5 border-b bg-muted/40 px-3 py-1 text-xs">
          <WorkflowIcon className="size-3.5 shrink-0 self-center text-violet-600 dark:text-violet-400" aria-hidden />
          <span className="shrink-0 text-muted-foreground">Composite</span>
          <code className="min-w-0 flex-1 truncate font-mono" title={compositeLine}>
            {compositeLine}
          </code>
          <span className="shrink-0 text-muted-foreground">and its subtasks</span>
          <button
            type="button"
            onClick={onAllTasks}
            title="Show every task again"
            aria-label="Show every task again"
            className="shrink-0 self-center rounded-sm p-0.5 text-muted-foreground hover:text-foreground"
          >
            <XIcon className="size-3.5" />
          </button>
        </div>
      )}
      {rows.length > 0 ? (
        <GroupedVirtuoso
          key={shownKey}
          ref={virtuosoRef}
          scrollerRef={(el) => {
            scrollerRef.current = el instanceof HTMLElement ? el : null
          }}
          context={virtuosoContext}
          components={virtuosoComponents}
          groupCounts={groupCounts}
          firstItemIndex={firstItemIndex}
          initialTopMostItemIndex={{ index: "LAST", align: "end" }}
          startReached={() => {
            if (hasOlder && !loadingOlder && !stale) onLoadOlder()
          }}
          followOutput={(isAtBottom) => (isAtBottom ? "auto" : false)}
          atBottomStateChange={(bottom) => setAtBottomState({ key: shownKey, atBottom: bottom })}
          atBottomThreshold={24}
          overscan={200}
          defaultItemHeight={24}
          groupContent={(groupIndex) => <DaySeparator label={groups[groupIndex]?.label ?? ""} />}
          itemContent={(index) => {
            const r = rows[index - firstItemIndex]
            if (!r) return null
            const t = r.task
            return (
              <TaskRow
                task={t}
                place={r}
                command={commands.get(t.command)}
                selected={t.id === selectedId}
                onSelect={() => onSelect(t.id)}
                onQueued={onQueued}
                canWrite={canWrite}
                canMark={canMark}
                onUnmark={() => marks.toggle(t)}
                onShowComposite={onShowComposite}
                onScheduleStop={(task) => {
                  preloadScheduleStopDialog()
                  setStopTarget(task)
                }}
                onDeleteResult={onDeleteResult}
              />
            )
          }}
          role="listbox"
          aria-label="Tasks"
          tabIndex={0}
          onKeyDown={onKeyDown}
          aria-busy={stale || undefined}
          className={cn(
            "no-vertical-scrollbar min-h-0 flex-1 overflow-auto outline-none transition-opacity focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
            stale && "opacity-60",
          )}
        />
      ) : (
        <div
          ref={(el) => {
            scrollerRef.current = el
          }}
          role="listbox"
          aria-label="Tasks"
          tabIndex={0}
          onKeyDown={onKeyDown}
          aria-busy={stale || undefined}
          className={cn(
            "no-vertical-scrollbar min-h-0 flex-1 overflow-auto pb-1 outline-none transition-opacity focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
            stale && "opacity-60",
          )}
        >
          {!loading && <p className="px-3 py-2 text-sm text-muted-foreground">{emptyListText(filter)}</p>}
        </div>
      )}
      {moved && (
        <button
          type="button"
          onClick={jumpToLatest}
          title="Show the newest task, and follow it"
          className="absolute inset-x-2 bottom-2 z-20 flex cursor-pointer items-center gap-1.5 rounded-md border bg-popover px-2 py-1 text-left text-xs shadow-md hover:bg-muted"
        >
          <ArrowDownIcon className="size-3.5 shrink-0 text-sky-600 dark:text-sky-400" />
          <span className="shrink-0 text-muted-foreground">{moved.isNew ? "New task:" : "New output:"}</span>
          <code className="min-w-0 truncate font-mono">{lineOf(moved.task.command, moved.task.args as Record<string, unknown> | null)}</code>
        </button>
      )}
      {!moved && !atBottom && rows.length > 0 && (
        <Button
          size="xs"
          variant="secondary"
          className="absolute right-4 bottom-2 z-20 shadow-md"
          onClick={jumpToLatest}
          title="Scroll to the newest task"
        >
          <ArrowDownIcon />
          Latest
        </Button>
      )}
      <LazyScheduleStopDialog open={stopTarget !== null} onClose={() => setStopTarget(null)} task={stopTarget} />
    </div>
  )
}

/** Where a day's tasks start, as in a messenger: it stays at the top while its day scrolls by. */
function DaySeparator({ label }: { label: string }) {
  return (
    <div role="presentation" className="bg-background/90 py-1 backdrop-blur-sm">
      <InView>
        <span className="text-xs font-medium text-muted-foreground tabular-nums">{label}</span>
      </InView>
    </div>
  )
}

/** Centered in the list's view, wherever it is scrolled sideways. */
function InView({ children }: { children: ReactNode }) {
  return <span className="sticky left-1/2 inline-block -translate-x-1/2">{children}</span>
}

/** How far a subtask's line is in from its composite task's. */
const INDENT = 16

/** The tree's upright: under the first character of its composite task's line. */
const LINE_X = 3

/** A row's padding above and below (py-1): the lines cross it to join the next row's. */
const ROW_PAD = 4

/** A line of the rows' text (text-xs): the stem starts under it, a corner turns at its middle. */
const LINE_H = 16

/**
 * A task's lines in the tree (its place, task-tree.ts), drawn as a process
 * list's are: a composite task's stem from under its line down to its
 * subtasks; a subtask's corner, its upright going on down to the next one
 * (├), or ending at it, the last (└), its arm stopping short of the line.
 */
function TaskTreeLines({ place }: { place: TaskTreePlace }) {
  const line = "pointer-events-none absolute bg-muted-foreground/40"
  if (place.stem) return <span aria-hidden className={cn(line, "w-px")} style={{ left: LINE_X, top: LINE_H, bottom: -ROW_PAD }} />
  if (!place.sub) return null
  // A hook's upright starts at its own line, with nothing above to join.
  const top = place.hook ? 0 : -ROW_PAD
  const corner = LINE_H / 2
  return (
    <>
      <span
        aria-hidden
        className={cn(line, "w-px")}
        style={place.last ? { left: LINE_X, top, height: corner - top } : { left: LINE_X, top, bottom: -ROW_PAD }}
      />
      <span aria-hidden className={cn(line, "h-px")} style={{ left: LINE_X, top: corner, width: INDENT - 3 - LINE_X }} />
    </>
  )
}

function TaskRow({
  task: t,
  place,
  command,
  selected,
  onSelect,
  onQueued,
  canWrite,
  canMark,
  onUnmark,
  onShowComposite,
  onScheduleStop,
  onDeleteResult,
}: {
  task: Task
  /** Its place in the tree: its lines, a subtask's indent. */
  place: TaskTreePlace
  command?: CommandDef
  selected: boolean
  onSelect: () => void
  onQueued: (t: Task) => void
  canWrite: boolean
  canMark: boolean
  onUnmark: () => void
  onShowComposite?: (id: string, pick?: string) => void
  onScheduleStop?: (t: Task) => void
  onDeleteResult?: (t: Task) => void
}) {
  const held = useTaskWaiting(t.sessionId)
  const line = lineOf(t.command, t.args as Record<string, unknown> | null, command)
  // A subtask's line as its composite's factory named it, and the
  // connection a connection param named when the task was queued (its line
  // says only the place); a composite task's status line, on hover.
  const sub = subtaskText(t)
  const note = [sub, t.connectionText, t.resultDeletedAt ? "result deleted" : null].filter(Boolean).join(" · ")
  const status = t.composite?.status
  const scheduledStop = !FINISHED.has(t.state) && !t.cancelRequestedAt && (t.stopAt || t.runFor)
  const stopTooltip = t.stopAt ? `Stops at ${formatAbsolute(t.stopAt)}` : t.runFor ? `Runs for ${t.runFor} once execution begins` : ""
  const stopLabel = t.stopAt
    ? new Date(t.stopAt).toDateString() === new Date(t.queuedAt).toDateString()
      ? clock(t.stopAt)
      : formatDateTime(t.stopAt)
    : (t.runFor ?? "")
  const deletedNote = t.resultDeletedAt
    ? `\nResult deleted by ${t.resultDeletedByName || t.resultDeletedBy || "an admin"} on ${formatDateTime(t.resultDeletedAt)}${t.resultDeletedReason ? `: ${t.resultDeletedReason}` : ""}`
    : ""
  const latestComment = t.comments.at(-1)
  const commentsNote =
    t.comments.length > 0 ? `\n${t.comments.map((c) => `Comment by ${commentAuthorOf(c)}: ${c.text}`).join("\n")}` : ""
  const iconAlign = latestComment ? "mt-0.5 self-start" : "self-center"
  // The status changes as the factory's code goes: held while hovered (useSteadyTitle).
  const hover = useSteadyTitle(
    `${line}${t.connectionText ? `\nConnection ${t.connectionText}` : ""}${t.parentId ? `\nA subtask of a composite task${sub ? `: ${sub}` : ""}` : ""}${status ? `\n${status}` : ""}\n${issuerOf(t)} · queued ${formatAbsolute(t.queuedAt)}${t.state === "SCHEDULED" && t.scheduledAt ? `\nScheduled for ${formatAbsolute(t.scheduledAt)}` : ""}${scheduledStop ? `\n${stopTooltip}` : ""}${t.importantAt ? `\nMarked important by ${markedBy(t)}` : ""}${deletedNote}${commentsNote}`,
  )
  return (
    <ContextMenu>
      <ContextMenuTrigger
        render={
          <div
            role="option"
            aria-selected={selected}
            data-task-id={t.id}
            onClick={onSelect}
            // The menu shows the row it is for.
            onContextMenu={onSelect}
            {...hover}
            className={cn(
              "relative flex cursor-pointer items-baseline gap-2 px-3 py-1 text-xs select-none",
              selected ? "bg-muted before:absolute before:inset-y-0 before:left-0 before:w-0.5 before:bg-foreground" : "hover:bg-muted/50",
            )}
          />
        }
      >
        {t.importantAt && canMark ? (
          // The star unmarks it, and leaves the row as picked as it was.
          <button
            type="button"
            tabIndex={-1}
            aria-label="Unmark the task as important"
            onClick={(e) => {
              e.stopPropagation()
              onUnmark()
            }}
            className={cn(iconAlign, "rounded-sm")}
          >
            <ImportantIcon t={t} held={held} />
          </button>
        ) : t.importantAt ? (
          <ImportantIcon t={t} held={held} className={iconAlign} />
        ) : (
          <StateIcon t={t} held={held} className={iconAlign} />
        )}
        <span className="shrink-0 font-mono text-muted-foreground tabular-nums">{clock(t.queuedAt)}</span>
        {scheduledStop && (
          <span
            className={cn(
              "inline-flex shrink-0 items-center gap-0.5 font-mono text-yellow-600 tabular-nums dark:text-yellow-400",
              iconAlign,
            )}
            title={stopTooltip}
          >
            <TimerIcon className="size-3 shrink-0" aria-hidden />
            {stopLabel}
          </span>
        )}
        <span className="relative flex-1" style={place.sub ? { paddingLeft: INDENT } : undefined}>
          <TaskTreeLines place={place} />
          {t.parentId && <span className="sr-only">A subtask: </span>}
          <code className="font-mono whitespace-nowrap">{line}</code>
          {latestComment && (
            <span className="mt-0.5 flex max-w-2xl items-center gap-1 font-sans text-muted-foreground">
              <MessageSquareTextIcon className="size-3 shrink-0" aria-hidden />
              <span className="truncate">
                <span className="font-medium text-foreground/80">{commentAuthorOf(latestComment)}:</span>{" "}
                {firstCommentLine(latestComment.text)}
              </span>
              {t.comments.length > 1 && <span className="shrink-0 tabular-nums">(+{t.comments.length - 1})</span>}
            </span>
          )}
        </span>
        {note && <span className="shrink-0 whitespace-nowrap text-muted-foreground">{note}</span>}
        <TaskAs as={t.as} />
        {t.feedbackErrors + t.feedbackWarnings > 0 && (
          <span className="self-center" title={`What the minion said of it: ${feedbackSummary(t.feedbackErrors, t.feedbackWarnings)}`}>
            <FeedbackLevelIcon level={t.feedbackErrors > 0 ? "error" : "warning"} />
          </span>
        )}
      </ContextMenuTrigger>
      <ContextMenuContent>
        <TaskMenu
          task={t}
          line={line}
          canWrite={canWrite}
          canMark={canMark}
          onQueued={onQueued}
          onShowComposite={onShowComposite}
          onScheduleStop={onScheduleStop}
          onDeleteResult={onDeleteResult}
        />
      </ContextMenuContent>
    </ContextMenu>
  )
}

/** A row's menu: mounted while it is open, so a row holds no mutations of its own. */
function TaskMenu({
  task: t,
  line,
  canWrite,
  canMark,
  onQueued,
  onShowComposite,
  onScheduleStop,
  onDeleteResult,
}: {
  task: Task
  line: string
  canWrite: boolean
  canMark: boolean
  onQueued: (t: Task) => void
  onShowComposite?: (id: string, pick?: string) => void
  onScheduleStop?: (t: Task) => void
  onDeleteResult?: (t: Task) => void
}) {
  const actions = useTaskActions(t, line, { canWrite, canMark, onQueued })
  // A composite task's subtasks, and a subtask's composite task, in the list.
  const parent = t.parentId
  return (
    <>
      <ContextMenuItem disabled={!actions.canMark || actions.marking} onClick={actions.toggleImportant}>
        {t.importantAt ? <StarOffIcon /> : <StarIcon />}
        {t.importantAt ? "Unmark important" : "Mark important"}
        <span className="ml-auto pl-4 text-xs text-muted-foreground">S</span>
      </ContextMenuItem>
      <ContextMenuSeparator />
      <ContextMenuItem disabled={!actions.canStop || actions.stopping} onClick={actions.stop}>
        <SquareIcon />
        {actions.stopLabel}
      </ContextMenuItem>
      {onScheduleStop && (
        <ContextMenuItem disabled={!actions.canScheduleStop} onClick={() => onScheduleStop(t)}>
          <TimerIcon />
          {actions.hasScheduledStop ? "Edit scheduled stop" : "Schedule stop"}
        </ContextMenuItem>
      )}
      {actions.canDecide && (
        <>
          <ContextMenuItem disabled={actions.deciding} onClick={actions.approve}>
            <CheckIcon />
            Approve
          </ContextMenuItem>
          <ContextMenuItem disabled={actions.deciding} onClick={() => actions.reject()}>
            <XIcon />
            Reject
          </ContextMenuItem>
        </>
      )}
      {actions.canRunNow && (
        <ContextMenuItem disabled={actions.runningNow} onClick={actions.runNow}>
          <PlayIcon />
          Run now
        </ContextMenuItem>
      )}
      <ContextMenuItem disabled={!actions.canRunAgain || actions.runningAgain} onClick={actions.runAgain}>
        <RotateCcwIcon />
        Run again
      </ContextMenuItem>
      <ContextMenuSeparator />
      <ContextMenuItem onClick={actions.copyCommand}>
        <TerminalIcon />
        Copy command
      </ContextMenuItem>
      <ContextMenuItem disabled={!actions.hasOutput} onClick={() => void actions.copyOutput()}>
        <CopyIcon />
        Copy output
      </ContextMenuItem>
      {onShowComposite && (t.composite || parent) && <ContextMenuSeparator />}
      {onShowComposite && t.composite && (
        <ContextMenuItem onClick={() => onShowComposite(t.id, t.id)}>
          <ListTreeIcon />
          Show it with its subtasks
        </ContextMenuItem>
      )}
      {onShowComposite && parent && (
        <ContextMenuItem onClick={() => onShowComposite(parent, parent)}>
          <CornerLeftUpIcon />
          Show its composite task
        </ContextMenuItem>
      )}
      {onDeleteResult && FINISHED.has(t.state) && !t.resultDeletedAt && (
        <>
          <ContextMenuSeparator />
          <ContextMenuItem variant="destructive" onClick={() => onDeleteResult(t)}>
            <Trash2Icon />
            Delete result…
          </ContextMenuItem>
        </>
      )}
    </>
  )
}
