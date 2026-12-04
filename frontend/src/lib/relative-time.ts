// Human-friendly time helpers. No date library — the project has none and
// this is all we need. Dates and times are in the app's format
// (lib/date-format.ts), never the browser locale's.

import { DATE_TIME, formatDate, formatDateTime } from "./date-format"

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"]

const MINUTE = 60 * 1000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

export function relativeTime(input: string | Date, now: Date = new Date()): string {
  const date = typeof input === "string" ? new Date(input) : input
  const diff = now.getTime() - date.getTime()

  if (diff < 30 * 1000) return "just now"
  if (diff < HOUR) {
    const m = Math.max(1, Math.floor(diff / MINUTE))
    return `${m}m ago`
  }
  if (isSameDay(date, now)) {
    const h = Math.max(1, Math.floor(diff / HOUR))
    return `${h}h ago`
  }

  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  if (isSameDay(date, yesterday)) {
    return `yesterday at ${formatClock(date)}`
  }

  if (diff < 7 * DAY) {
    return `${WEEKDAYS[date.getDay()]} at ${formatClock(date)}`
  }

  // Older than a week: drop time.
  return formatDate(date)
}

/**
 * How long ago, for the last day, at one unit: "just now" for up to 3
 * seconds (a minion checking in every second stays there), then seconds
 * under a minute ("47s ago"), minutes under an hour ("4m ago"), hours
 * ("3h ago"); null from a day on (the date and time say it better). The
 * hover gives it exactly (formatAgoExact).
 */
export function formatAgo(diffMs: number): string | null {
  const s = Math.max(0, Math.floor(diffMs / 1000))
  if (s >= 86400) return null
  if (s <= 3) return "just now"
  if (s < 60) return `${s}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ago`
  return `${Math.floor(s / 3600)}h ago`
}

/** How long ago to the second, for a hover: "4m 05s ago", "3h 12m 09s ago", "2d 3h ago". */
export function formatAgoExact(diffMs: number): string {
  const s = Math.max(0, Math.floor(diffMs / 1000))
  const pad = (n: number) => String(n).padStart(2, "0")
  if (s < 60) return `${s}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ${pad(s % 60)}s ago`
  if (s < 86400) return `${Math.floor(s / 3600)}h ${pad(Math.floor(s / 60) % 60)}m ${pad(s % 60)}s ago`
  return `${Math.floor(s / 86400)}d ${Math.floor(s / 3600) % 24}h ago`
}

/** The full time, yyyy.mm.dd hh:mm:ss: a tooltip's, beside a relative one. */
export function formatAbsolute(input: string | Date): string {
  return formatDateTime(input, DATE_TIME)
}

// Day-group bucketing. Returns a stable key + display label.
// The key is used for React keys and grouping; the label is rendered as a
// sticky section header.
export function dayGroup(input: string | Date, now: Date = new Date()): { key: string; label: string } {
  const date = typeof input === "string" ? new Date(input) : input

  if (isSameDay(date, now)) return { key: "today", label: "Today" }

  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  if (isSameDay(date, yesterday)) return { key: "yesterday", label: "Yesterday" }

  const key = `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
  return { key, label: `${formatDate(date)}, ${WEEKDAYS[date.getDay()]}` }
}

// Visit-history bucketing. Coarser than dayGroup: collapses days 2–7 into a
// single "2–7 days ago" bucket, then falls through to per-day labels for
// older entries. Used by the wiki history dropdown.
export function historyGroup(
  input: string | Date,
  now: Date = new Date(),
): { key: string; label: string } {
  const date = typeof input === "string" ? new Date(input) : input

  if (isSameDay(date, now)) return { key: "today", label: "Today" }

  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  if (isSameDay(date, yesterday)) return { key: "yesterday", label: "Yesterday" }

  // 2–7 days ago: collapse the calendar-day range [now-7, now-2] into a
  // single bucket. Compute the diff against day-aligned timestamps so DST
  // transitions don't shift the boundary.
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const diffDays = Math.round((startOfToday.getTime() - startOfDate.getTime()) / DAY)
  if (diffDays >= 2 && diffDays <= 7) {
    return { key: "2-7d", label: "2–7 days ago" }
  }

  const key = `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
  return { key, label: formatDate(date) }
}

function isSameDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  )
}

function formatClock(date: Date): string {
  return formatDateTime(date, "hh:MM")
}
