// A log line as JSON, for the detail pane's raw view and its copy button;
// the line's attrs are laid out by components/structured/attr-detail.ts.

import type { LogLine } from "./log-buffer"

/** The record as JSON, attrs exactly as the module sent them. */
export function recordJSON(line: LogLine): string {
  return JSON.stringify(
    { time: line.time, level: line.level, message: line.message, attrs: line.attrs ?? {} },
    null,
    2,
  )
}
