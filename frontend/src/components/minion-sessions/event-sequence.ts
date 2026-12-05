import { formatDateTime } from "@/lib/date-format"
import { cellText, cellValue, type TableColumn } from "./table-result"

// An event sequence task's events as its view shows them (docs: Task
// Results and Actions, event_sequence): each event's time in milliseconds
// by its minion's clock, its type's label, its fields shown as a table's
// cells of their types.

/** An event type, as minionTaskEventSequence gives it. */
export interface EventType {
  key: string
  label: string
  fields: TableColumn[]
}

/** An event, as minionTaskEvents gives it. */
export interface SequenceEvent {
  seq: number
  index: number
  time: number
  type: string
  cells: unknown[]
  problem?: string | null
}

/** An event's time, the app's date and time to the millisecond: 2026.12.06 10:30:00.123. */
export function eventTimeText(ms: number): string {
  return formatDateTime(ms, "yyyy.mm.dd hh:MM:ss.SSS")
}

/** An event's fields as label and value, as their types show them; for one that does not fit, its cells as they came. */
export function eventFields(type: EventType | undefined, ev: Pick<SequenceEvent, "cells" | "problem">): { label: string; text: string }[] {
  if (!type || ev.problem) {
    return ev.cells.map((c, i) => ({ label: type?.fields[i]?.label ?? `#${i + 1}`, text: cellValue(c) }))
  }
  return type.fields.map((f, i) => ({ label: f.label, text: cellText(f, ev.cells[i]) }))
}

/** An event's values, tab-separated: its time (RFC 3339 in UTC), its type, its cells. */
export function eventTSV(ev: SequenceEvent): string {
  return [new Date(ev.time).toISOString(), ev.type, ...ev.cells.map((c) => cellValue(c).replace(/[\t\r\n]+/g, " "))].join("\t")
}

/** A date-and-time picker's value (YYYY-MM-DDTHH:MM[:SS], this browser's zone) as unix ms; null for none or one that does not read. */
export function pickerMs(value: string): number | null {
  if (!value) return null
  const ms = new Date(value).getTime()
  return Number.isNaN(ms) ? null : ms
}
