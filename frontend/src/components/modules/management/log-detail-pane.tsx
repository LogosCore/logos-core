import { RecordDetailPane } from "@/components/structured/record-detail-pane"
import { cn } from "@/lib/utils"
import type { LogLine } from "./log-buffer"
import { recordJSON } from "./log-detail"
import { formatDateTime } from "@/lib/date-format"

const LEVEL_BADGE: Record<LogLine["level"], string> = {
  DEBUG: "bg-muted text-muted-foreground",
  INFO: "bg-sky-500/15 text-sky-700 dark:text-sky-400",
  WARN: "bg-amber-500/15 text-amber-700 dark:text-amber-400",
  ERROR: "bg-destructive/15 text-destructive",
}

interface LogDetailPaneProps {
  line: LogLine
  onClose: () => void
  /** The fields highlighted in every line (components/structured/highlights.ts), by path. */
  highlights: readonly string[]
  /** Highlights a field in every line, or stops. */
  onHighlight: (path: string) => void
  className?: string
}

/**
 * One log record laid out for reading (components/structured/
 * record-detail-pane.tsx): its level, time and message, then its attrs as
 * the module structured them, or the raw JSON.
 */
export function LogDetailPane({ line, onClose, highlights, onHighlight, className }: LogDetailPaneProps) {
  return (
    <RecordDetailPane
      label="Log line details"
      header={
        <>
          <div className="flex items-center gap-2">
            <span className={cn("rounded px-1.5 py-0.5 font-mono text-[11px] font-semibold", LEVEL_BADGE[line.level])}>{line.level}</span>
            <time className="text-xs text-muted-foreground tabular-nums" dateTime={line.time} title={line.time}>
              {formatDateTime(new Date(line.ms), "yyyy.mm.dd hh:MM:ss.SSS")}
            </time>
          </div>
          <p className="text-sm font-medium break-words">{line.message}</p>
        </>
      }
      attrs={line.attrs}
      json={recordJSON(line)}
      copyLabel="log line"
      onClose={onClose}
      highlights={highlights}
      onHighlight={onHighlight}
      className={className}
    />
  )
}
