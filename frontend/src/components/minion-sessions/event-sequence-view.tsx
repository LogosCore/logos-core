import { useEffect, useRef, useState } from "react"
import { ActivityIcon, CopyIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuTrigger } from "@/components/ui/context-menu"
import { DateTimePicker } from "@/components/ui/date-picker"
import { SearchInput } from "@/components/ui/search-input"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import {
  EVENTS_NEWER_PAGE,
  useMinionTaskEventHistory,
  useMinionTaskEventSequence,
  useMinionTaskEventsNewer,
  type EventsView,
} from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { eventFields, eventTimeText, eventTSV, pickerMs, type EventType, type SequenceEvent } from "./event-sequence"

// An event sequence task's view (docs: contracts/task-results-and-actions.md,
// event_sequence): one timeline of its events, every type's, read as a chat:
// the newest at the bottom, where it opens; older pages load as it scrolls
// up, and the events that come while it is open are added at the bottom
// (followed while it is there). Read from core a page at a time and filtered
// there (by time and a search). Events offer no actions: core takes nothing
// from them.

/** The task as the view reads it: it reads again when its parts or its state move. */
interface EventTask {
  id: string
  parts: number
  state: string
}

export function EventSequenceView({ task }: { task: EventTask }) {
  const version = `${task.parts}:${task.state}`
  const q = useMinionTaskEventSequence(task.id, version)
  const seq = q.data?.minionTaskEventSequence
  const types: EventType[] = seq?.types ?? []
  const dropped = [
    seq && seq.droppedByCore > 0 ? `${seq.droppedByCore.toLocaleString("en-US")} dropped by core` : null,
    seq && seq.droppedByMinion > 0 ? `${seq.droppedByMinion.toLocaleString("en-US")} by the minion` : null,
  ].filter(Boolean)

  if (q.error) return <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{q.error.message}</div>
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1 border-b px-3 py-1 text-xs">
        {seq?.title && (
          <span className="max-w-80 truncate font-medium" title={seq.title}>
            {seq.title}
          </span>
        )}
        <span className="text-muted-foreground tabular-nums">
          {seq ? `${seq.total.toLocaleString("en-US")} ${seq.total === 1 ? "event" : "events"}` : ""}
          {dropped.length > 0 && ` · ${dropped.join(" · ")}`}
        </span>
        {seq && !seq.whole && (
          <span className="text-amber-700 dark:text-amber-400" title="Parts of it never came">
            not whole
          </span>
        )}
        {seq?.problem && (
          <span className="max-w-full truncate text-amber-700 dark:text-amber-400" title={seq.problem}>
            {seq.problem}
          </span>
        )}
      </div>
      {seq && <TimelineView task={task} types={types} version={version} />}
    </div>
  )
}

/** A range of time as two pickers: the events' own time, from and to. */
function RangePickers({ from, to, onFrom, onTo }: { from: string; to: string; onFrom: (v: string) => void; onTo: (v: string) => void }) {
  return (
    <>
      <DateTimePicker seconds value={from} onChange={onFrom} max={to || null} placeholder="From" aria-label="From" className="w-44" />
      <DateTimePicker seconds value={to} onChange={onTo} min={from || null} placeholder="To" aria-label="To" className="w-44" />
    </>
  )
}

/** Where the list's first item counts from, so older pages put before it keep every shown item's index. */
const FIRST_INDEX = 1_000_000_000

/** Every type's events, the newest at the bottom: filtered by time and a search. */
function TimelineView({ task, types, version }: { task: EventTask; types: EventType[]; version: string }) {
  const [search, setSearch] = useState("")
  const [from, setFrom] = useState("")
  const [to, setTo] = useState("")
  const view: EventsView = { search, from: pickerMs(from), to: pickerMs(to) }
  // The whole list is read again only when a type comes (events before it
  // are shown raw until then) or the task's state moves; new events alone
  // are read past the newest.
  const reset = `${types.length}:${task.state}`
  const history = useMinionTaskEventHistory(task.id, view, reset)
  const historyRead = history.data !== undefined && !history.isPlaceholderData
  const anchor = historyRead ? (history.data.pages[0]?.minionTaskEvents.edges[0]?.cursor ?? null) : undefined
  const newer = useMinionTaskEventsNewer(task.id, view, reset, anchor)
  useReadNewer(newer, version)

  const older: SequenceEvent[] = history.data?.pages.flatMap((p) => p.minionTaskEvents.edges.map((e) => e.node)) ?? []
  const newerPages = newer.data && !newer.isPlaceholderData ? newer.data.pages : []
  const events = [...older].reverse().concat(newerPages.flatMap((p) => p.minionTaskEvents.edges.map((e) => e.node)))
  const total = newerPages.at(-1)?.minionTaskEvents.totalCount ?? history.data?.pages[0]?.minionTaskEvents.totalCount ?? 0
  const listKey = useShownKey(`${JSON.stringify(view)}|${reset}`, !historyRead)
  const q = history
  const byKey = new Map(types.map((t) => [t.key, t]))
  const filtered = search.trim() !== "" || from !== "" || to !== ""
  const template = "12rem minmax(8rem,12rem) minmax(12rem,1fr)"

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-2 border-b px-3 py-1 text-xs">
        <RangePickers from={from} to={to} onFrom={setFrom} onTo={setTo} />
        <SearchInput value={search} onValueChange={setSearch} placeholder="Search..." className="relative w-56" />
        {filtered && (
          <Button
            variant="ghost"
            size="xs"
            onClick={() => {
              setSearch("")
              setFrom("")
              setTo("")
            }}
          >
            <XIcon />
            Clear
          </Button>
        )}
        <span className="flex-1" />
        <span className="text-muted-foreground tabular-nums">
          {q.data ? `${total.toLocaleString("en-US")} ${filtered ? (total === 1 ? "match" : "matches") : total === 1 ? "event" : "events"}` : ""}
        </span>
      </div>
      {q.error ? (
        <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{q.error.message}</div>
      ) : (
        <VirtualizedDataTable
          bare
          scrollX
          items={events}
          isLoading={q.isLoading}
          isFetchingNextPage={q.isFetchingNextPage}
          hasNextPage={q.hasNextPage}
          fetchNextPage={() => void q.fetchNextPage()}
          gridCols="min-w-min"
          gridTemplate={template}
          newestLast={{ firstItemIndex: FIRST_INDEX - older.length, listKey }}
          entityNoun="events"
          header={
            <>
              <span>Time</span>
              <span>Type</span>
              <span>Fields</span>
            </>
          }
          emptyState={
            <>
              <ActivityIcon className="size-8 opacity-50" />
              <p className="text-sm">{filtered ? "No event matches." : "No event has come yet."}</p>
            </>
          }
          renderRow={(ev) => {
            const type = byKey.get(ev.type)
            const fields = eventFields(type, ev)
            return (
              <ContextMenu>
                <ContextMenuTrigger
                  render={
                    <div
                      style={{ gridTemplateColumns: template }}
                      className={dataTableRowClass("min-w-min", "items-start py-1 text-xs")}
                    />
                  }
                >
                  <span className="tabular-nums">{eventTimeText(ev.time)}</span>
                  <span className="min-w-0 font-medium [overflow-wrap:anywhere]">{type?.label ?? ev.type}</span>
                  <div className="min-w-0 space-y-0.5">
                    {ev.problem && <div className="text-amber-700 dark:text-amber-400">{ev.problem}</div>}
                    {fields.map((f, i) => (
                      <div key={i} className="whitespace-pre-wrap [overflow-wrap:anywhere]">
                        <span className="text-muted-foreground">{f.label}: </span>
                        {f.text === "" ? <span className="text-muted-foreground">—</span> : f.text}
                      </div>
                    ))}
                  </div>
                </ContextMenuTrigger>
                <ContextMenuContent>
                  <ContextMenuItem onClick={() => void copyToClipboard(eventTSV(ev), "event")} title="Its time, type and values, tab-separated">
                    <CopyIcon />
                    Copy event
                  </ContextMenuItem>
                </ContextMenuContent>
              </ContextMenu>
            )
          }}
        />
      )}
    </div>
  )
}

/**
 * Reads the events that came since the last read, once for each version (a
 * new part, a new state) and again while a read comes back full. A version
 * that moves during a read is read for when that one ends, so the last
 * events of a task that just ended are not missed.
 */
function useReadNewer(newer: ReturnType<typeof useMinionTaskEventsNewer>, version: string) {
  const readFor = useRef<string | null>(null)
  // Not isSuccess: after a failed read it stays an error, and the next
  // version is what tries again.
  const ready = newer.data !== undefined && !newer.isPlaceholderData
  const fetching = newer.isFetching
  const lastFull = (newer.data?.pages.at(-1)?.minionTaskEvents.edges.length ?? 0) === EVENTS_NEWER_PAGE
  const readMore = newer.fetchNextPage
  useEffect(() => {
    if (!ready || fetching) return
    if (readFor.current === version && !lastFull) return
    readFor.current = version
    void readMore()
  }, [ready, fetching, lastFull, version, readMore])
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
