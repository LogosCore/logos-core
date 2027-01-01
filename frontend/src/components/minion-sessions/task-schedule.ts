import { parseGoDuration, type FieldDef } from "@/components/modules/management/field-values"
import { formatDateTime } from "@/lib/date-format"
import { dateTimeValue } from "@/lib/date-time-text"
import { commandOf, restParam, words, type CommandDef } from "./command-line"

// A task's time (docs: contracts/minion-messages/tasks-and-results,
// Scheduled tasks & Scheduled stop): the command form's Schedule / Stop at /
// Run for fields, and a command line's --at= / --stop-at=. A time is a date
// and time, in this browser's time zone as the app shows times
// (2026.11.24 10:00:00), or RFC 3339 with its zone. --stop-at= also accepts a
// Go duration (30m, 2h) which starts counting once execution begins.

/** The command form's Schedule field's key: none a param can have (keys are [a-z][a-z0-9_]*). */
export const SCHEDULE_KEY = "@at"
export const STOP_AT_KEY = "@stop_at"
export const RUN_FOR_KEY = "@run_for"
export const COMMENT_KEY = "@comment"

/** The command form's Schedule field, under More options, after the params. */
export const SCHEDULE_FIELD: FieldDef = {
  key: SCHEDULE_KEY,
  type: "datetime",
  label: "Schedule",
  description: "When it may go to the minion, in this browser's time: core keeps it until then. Empty: at once.",
  order: Number.MAX_SAFE_INTEGER,
  required: false,
  advanced: true,
  platforms: [],
}

/** Optional wall-clock time to cancel the task automatically. */
export const STOP_AT_FIELD: FieldDef = {
  key: STOP_AT_KEY,
  type: "datetime",
  label: "Stop at",
  description: "Optional time to stop the task automatically, in this browser's time. Empty: runs until done.",
  order: Number.MAX_SAFE_INTEGER,
  required: false,
  advanced: true,
  platforms: [],
}

/** Optional duration to run once execution begins. */
export const RUN_FOR_FIELD: FieldDef = {
  key: RUN_FOR_KEY,
  type: "duration",
  label: "Run for",
  description: 'Optional duration after execution starts (e.g. "30m", "2h"). Do not set together with Stop at.',
  min: "1s",
  max: "8760h",
  order: Number.MAX_SAFE_INTEGER,
  required: false,
  advanced: true,
  platforms: [],
}

/** Optional operator note stored on the task when queued from the command form. */
export const COMMENT_FIELD: FieldDef = {
  key: COMMENT_KEY,
  type: "string",
  label: "Comment",
  description: "Optional note for operators and agents explaining why this command is being run.",
  order: Number.MAX_SAFE_INTEGER,
  required: false,
  advanced: true,
  platforms: [],
}

/** A command a line can schedule: one that takes a time, with no param of its own called at. */
type Schedulable = CommandDef & { schedulable?: boolean; stoppable?: boolean }

function nonEmptyStr(v: unknown): string | null {
  return typeof v === "string" && v !== "" ? v : null
}

/** The command form's values split: the params' args, and the task's start/stop schedule (null: none). */
export function splitSchedule(values: Record<string, unknown>): {
  args: Record<string, unknown>
  at: string | null
  stopAt: string | null
  runFor: string | null
  comment: string | null
} {
  const { [SCHEDULE_KEY]: at, [STOP_AT_KEY]: stopAt, [RUN_FOR_KEY]: runFor, [COMMENT_KEY]: comment, ...args } = values
  const trimmedComment = typeof comment === "string" ? comment.trim() : ""
  return {
    args,
    at: nonEmptyStr(at),
    stopAt: nonEmptyStr(stopAt),
    runFor: nonEmptyStr(runFor),
    comment: trimmedComment !== "" ? trimmedComment : null,
  }
}

/** A task's time as a line's option: --at="2026.11.24 10:00:00". */
export function atOption(at: string): string {
  return `--at="${formatDateTime(at)}"`
}

// An RFC 3339 time with its zone (Z, +02:00).
const ZONED = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/i
const MIN_RUN_FOR_NS = 1_000_000_000
const MAX_RUN_FOR_NS = 8760 * 3600 * 1_000_000_000

/**
 * A time as typed (--at=): the RFC 3339 time core takes, or why it is not
 * one. A date and time after now: the app's form in this browser's time
 * zone (2026.11.24 10:00, seconds if wanted; - or / for the dots, T for the
 * space), or RFC 3339 with its zone.
 */
export function parseScheduleText(
  text: string,
  now: Date = new Date(),
  option = "--at",
): { ok: true; at: string } | { ok: false; error: string } {
  const t = text.trim()
  let at: Date | null = null
  // The app's form in local time, as the form's field reads it
  // (a 31 November is none); else RFC 3339 with its zone.
  const local = dateTimeValue(t)
  if (local) at = new Date(local)
  else if (ZONED.test(t) && !Number.isNaN(Date.parse(t))) at = new Date(t)
  if (!at) return { ok: false, error: `${option}: a date and time, as 2026.11.24 10:00 (this browser's time), not "${t}"` }
  if (at.getTime() <= now.getTime()) return { ok: false, error: `${option}: ${formatDateTime(at)} has passed` }
  return { ok: true, at: at.toISOString() }
}

/** Parses --stop-at= as either a future date/time or a Go duration (1s..8760h). */
export function parseStopText(
  text: string,
  now: Date = new Date(),
): { ok: true; stopAt: string | null; runFor: string | null } | { ok: false; error: string } {
  const t = text.trim()
  const ns = parseGoDuration(t)
  if (ns !== null) {
    if (ns < MIN_RUN_FOR_NS || ns > MAX_RUN_FOR_NS) {
      return { ok: false, error: "--stop-at: duration must be from 1s to 8760h" }
    }
    return { ok: true, stopAt: null, runFor: t }
  }
  const dt = parseScheduleText(t, now, "--stop-at")
  if (dt.ok) return { ok: true, stopAt: dt.at, runFor: null }
  if (dt.error.includes("has passed")) return dt
  return { ok: false, error: `--stop-at: a date and time (2026.11.24 10:00) or duration (30m, 2h), not "${t}"` }
}

function extractFlag(
  line: string,
  flag: string,
  command: Schedulable,
  missingError: string,
): { found: false; line: string } | { found: true; line: string; text: string; error?: string } {
  const re = new RegExp(`^${flag}(?:=(.*))?$`)
  const ws = words(line)
  for (let i = 1; i < ws.length; i++) {
    const m = re.exec(ws[i].text)
    if (!m) continue
    const last = m[1] !== undefined ? i : i + 1
    if (last >= ws.length) return { found: true, line, text: "", error: missingError }
    if (restParam(command) && last !== ws.length - 1) continue
    const text = m[1] ?? ws[i + 1].text
    const rest = `${line.slice(0, ws[i].start).trimEnd()} ${line.slice(ws[last].end).trimStart()}`.trim()
    return { found: true, line: rest, text }
  }
  return { found: false, line }
}

/**
 * A line's start/stop times, taken off it: --at=… and --stop-at=… on commands
 * that accept them and have no conflicting param.
 */
export function takeSchedule(
  line: string,
  commands: readonly Schedulable[],
  now: Date = new Date(),
): {
  line: string
  at: string | null
  text: string | null
  stopAt: string | null
  runFor: string | null
  stopText: string | null
  error: string | null
} {
  let rest = line
  let at: string | null = null
  let text: string | null = null
  let stopAt: string | null = null
  let runFor: string | null = null
  let stopText: string | null = null
  let error: string | null = null

  const command = commandOf(line, commands) as Schedulable | undefined
  if (!command) return { line, at, text, stopAt, runFor, stopText, error }

  // With restParam (e.g. shell), flags can only sit at the end; strip in either order.
  let atDone = !command.schedulable || command.params.some((p) => p.key === "at")
  let stopDone = !command.stoppable || command.params.some((p) => p.key === "stop-at" || p.key === "stop_at")
  for (let pass = 0; pass < 2 && (!atDone || !stopDone); pass++) {
    if (!atDone) {
      const ex = extractFlag(rest, "--at", command, "--at: a date and time, as 2026.11.24 10:00")
      if (ex.found) {
        atDone = true
        rest = ex.line
        text = ex.text
        if (ex.error) error ??= ex.error
        else {
          const parsed = parseScheduleText(ex.text, now)
          if (parsed.ok) at = parsed.at
          else error ??= parsed.error
        }
      }
    }
    if (!stopDone) {
      const ex = extractFlag(rest, "--stop-at", command, "--stop-at: a date and time (2026.11.24 10:00) or duration (30m, 2h)")
      if (ex.found) {
        stopDone = true
        rest = ex.line
        stopText = ex.text
        if (ex.error) error ??= ex.error
        else {
          const parsed = parseStopText(ex.text, now)
          if (parsed.ok) {
            stopAt = parsed.stopAt
            runFor = parsed.runFor
          } else {
            error ??= parsed.error
          }
        }
      }
    }
  }

  if (!error && at && stopAt && Date.parse(stopAt) <= Date.parse(at)) {
    error = "--stop-at: must be after --at"
  }

  return { line: rest, at, text, stopAt, runFor, stopText, error }
}
