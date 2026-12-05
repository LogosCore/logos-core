import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"

// A table task's cells as its view shows them (docs: Task Results and
// Actions, table): each column of a field type, its cells that type's value
// (an integer beyond 2^53 comes as its digits), shown as a field of that
// type is. A type a later version adds ("type 9") shows its cells as text.

/** A table's column, as minionTaskTable gives it. */
export interface TableColumn {
  key: string
  label: string
  type: string
  unit?: string | null
}

const NUMERIC = new Set(["int", "number", "bytes", "duration"])

/** Whether a column's values are numbers, shown at its right end. */
export function isNumeric(type: string): boolean {
  return NUMERIC.has(type)
}

/** A cell's value as a number: one that comes as its digits too; null for none. */
function numberOf(v: unknown): number | null {
  if (typeof v === "number") return v
  if (typeof v === "string" && /^-?\d+$/.test(v)) return Number(v)
  return null
}

/**
 * A duration of ms milliseconds as the app writes one: "250ms" under a
 * second, "1.5s" under a minute, then its days, hours, minutes and seconds
 * that are not 0 ("1m 30s", "2h 5s").
 */
export function durationText(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60_000) return `${Number((ms / 1000).toFixed(1))}s`
  let s = Math.floor(ms / 1000)
  const parts: string[] = []
  for (const [unit, size] of [["d", 86400], ["h", 3600], ["m", 60]] as const) {
    if (s >= size) {
      parts.push(`${Math.floor(s / size)}${unit}`)
      s %= size
    }
  }
  if (s > 0) parts.push(`${s}s`)
  return parts.join(" ")
}

/** A cell as its column shows it: "" for an empty one. */
export function cellText(col: Pick<TableColumn, "type" | "unit">, v: unknown): string {
  if (v === null || v === undefined) return ""
  const n = numberOf(v)
  const unit = col.unit ? ` ${col.unit}` : ""
  switch (col.type) {
    case "bool":
      return v === true ? "yes" : v === false ? "no" : String(v)
    case "bytes":
      return n === null ? String(v) : formatBytes(n)
    case "duration":
      return n === null ? String(v) : durationText(n)
    case "datetime":
      return n === null ? String(v) : formatDateTime(n * 1000)
    case "int":
    case "number":
      return `${typeof v === "string" ? v : String(v)}${unit}`
  }
  return typeof v === "string" ? v : JSON.stringify(v)
}

/** A cell's value itself, to copy: its text, its number's digits, true or false; "" for an empty one. */
export function cellValue(v: unknown): string {
  if (v === null || v === undefined) return ""
  return typeof v === "string" ? v : JSON.stringify(v)
}

/** A row's values, tab-separated in the columns' order: what Copy row copies. */
export function rowTSV(cells: readonly unknown[]): string {
  return cells.map((c) => cellValue(c).replace(/[\t\r\n]+/g, " ")).join("\t")
}

/**
 * A column's width, by its type: the room its values take (a yes or no, a
 * size, a date and time), text sharing what is left. They hold as the table
 * scrolls; past their least it scrolls sideways.
 */
export function columnWidth(type: string): string {
  switch (type) {
    case "bool":
      return "4.5rem"
    case "bytes":
      return "6.5rem"
    case "duration":
    case "int":
    case "number":
      return "minmax(5rem,8rem)"
    case "datetime":
      return "10rem"
  }
  return "minmax(8rem,1fr)"
}

/** The table's grid: a column each, as columnWidth says. */
export function gridTemplate(columns: readonly Pick<TableColumn, "type">[]): string {
  return columns.map((c) => columnWidth(c.type)).join(" ")
}

/** Which way a column sorts at first: sizes, durations and times the largest or the latest first. */
export function firstDirection(type: string): "ASC" | "DESC" {
  return type === "bytes" || type === "duration" || type === "datetime" ? "DESC" : "ASC"
}
