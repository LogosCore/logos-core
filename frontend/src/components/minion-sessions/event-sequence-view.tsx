import { useState } from "react"
import { ActivityIcon, CopyIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuTrigger } from "@/components/ui/context-menu"
import { DateTimePicker } from "@/components/ui/date-picker"
import { SearchInput } from "@/components/ui/search-input"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import { useMinionTaskEventSequence, useMinionTaskEvents, type EventsView } from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { eventFields, eventTimeText, eventTSV, pickerMs, type EventType, type SequenceEvent } from "./event-sequence"

// An event sequence task's view (docs: contracts/task-results-and-actions.md,
// event_sequence): one timeline of its events, every type's, the latest
// first, read from core a page at a time, filtered there (by time and a
// search), and read again as more come. Events offer no actions: core
// takes nothing from them.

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
      <TimelineView task={task} types={types} version={version} />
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

/** Every type's events, the latest first: filtered by time and a search. */
function TimelineView({ task, types, version }: { task: EventTask; types: EventType[]; version: string }) {
  const [search, setSearch] = useState("")
  const [from, setFrom] = useState("")
  const [to, setTo] = useState("")
  const view: EventsView = { search, from: pickerMs(from), to: pickerMs(to), oldestFirst: false }
  const q = useMinionTaskEvents(task.id, view, version)
  const events: SequenceEvent[] = q.data?.pages.flatMap((p) => p.minionTaskEvents.edges.map((e) => e.node)) ?? []
  const total = q.data?.pages[0]?.minionTaskEvents.totalCount ?? 0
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
