import { ChevronRightIcon, CircleAlertIcon, EyeIcon, EyeOffIcon, InfoIcon, TriangleAlertIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import type { MinionFeedbackFieldsFragment } from "@/graphql/gql/graphql"
import { formatDateTime } from "@/lib/date-format"
import { cn } from "@/lib/utils"
import { FEEDBACK_TONE, feedbackKind, feedbackLevel, feedbackSummary, firstLine, type FeedbackLevel } from "./feedback-values"

// A minion's feedback as the session's views show it: a level's icon, the
// counts, and an entry.

const LEVEL_ICON = { error: CircleAlertIcon, warning: TriangleAlertIcon, info: InfoIcon } as const
const LEVEL_LABEL = { error: "Error", warning: "Warning", info: "Info" } as const

export function FeedbackLevelIcon({ level, className }: { level: FeedbackLevel; className?: string }) {
  const Icon = LEVEL_ICON[level]
  return <Icon className={cn("size-3.5 shrink-0", FEEDBACK_TONE[level], className)} aria-label={LEVEL_LABEL[level]} />
}

/**
 * A session's unread errors, warnings and information, or a task's (titled
 * so), each with its icon; nothing when there are none.
 */
export function FeedbackCounts({
  errors,
  warnings = 0,
  infos = 0,
  className,
  title = `Unread feedback: ${feedbackSummary(errors, warnings, infos)}`,
}: {
  errors: number
  warnings?: number
  infos?: number
  className?: string
  title?: string
}) {
  if (errors + warnings + infos === 0) return null
  return (
    <span className={cn("inline-flex items-center gap-2 tabular-nums", className)} title={title}>
      {errors > 0 && (
        <span className={cn("inline-flex items-center gap-0.5", FEEDBACK_TONE.error)}>
          <CircleAlertIcon className="size-3.5" aria-hidden />
          {errors}
        </span>
      )}
      {warnings > 0 && (
        <span className={cn("inline-flex items-center gap-0.5", FEEDBACK_TONE.warning)}>
          <TriangleAlertIcon className="size-3.5" aria-hidden />
          {warnings}
        </span>
      )}
      {infos > 0 && (
        <span className={cn("inline-flex items-center gap-0.5", FEEDBACK_TONE.info)}>
          <InfoIcon className="size-3.5" aria-hidden />
          {infos}
        </span>
      )}
    </span>
  )
}

// Longer than this, a one-line message is cut until opened.
const LONG = 100

/**
 * One entry, a line: its level, when, its code, the message, how many
 * times, the task it is about (showTask). A long message shows its first
 * line until opened, in place, by a click on the line or its chevron.
 * compact: the console's size. An ignored one is dimmed; onIgnore (an
 * operator's) offers to ignore its kind in the session, or stop.
 */
export function FeedbackEntry({
  entry: e,
  open,
  onToggle,
  compact = false,
  showTask = false,
  onIgnore,
  ignoring = false,
}: {
  entry: MinionFeedbackFieldsFragment
  open: boolean
  onToggle: () => void
  compact?: boolean
  showTask?: boolean
  /** Ignore the entry's kind in its session (true), or stop ignoring it (false). */
  onIgnore?: (ignored: boolean) => void
  /** A change of it is on its way. */
  ignoring?: boolean
}) {
  const level = feedbackLevel(e.level)
  const when = e.at ?? e.receivedAt
  const { line, more } = firstLine(e.msg)
  const long = more > 0 || line.length > LONG
  const shut = long && !open
  const kind = feedbackKind(e.code)
  return (
    <div
      className={cn(
        "group flex items-baseline gap-2 border-b",
        compact ? "px-3 py-1 text-xs" : "px-4 py-1.5 text-sm",
        long && "cursor-pointer hover:bg-muted/60",
        e.unread && "bg-muted/40",
        e.ignored && "text-muted-foreground [&>svg:first-child]:opacity-50",
      )}
      // Not when text was selected in it: that was to copy it.
      onClick={long ? () => window.getSelection()?.isCollapsed !== false && onToggle() : undefined}
    >
      <FeedbackLevelIcon level={level} className="self-center" />
      <span className="shrink-0 text-muted-foreground tabular-nums" title={e.at ? `Received ${formatDateTime(e.receivedAt)}` : undefined}>
        {formatDateTime(when)}
      </span>
      {e.fromCore && (
        <span className="shrink-0 rounded border px-1 text-[10px] leading-4 text-muted-foreground uppercase" title="Core said it of the session, not its minion">
          core
        </span>
      )}
      {e.code && <span className="shrink-0 font-mono text-xs text-muted-foreground">{e.code}</span>}
      <span className={cn("min-w-0 flex-1", shut ? "truncate" : "break-words whitespace-pre-wrap", e.unread && "font-medium")}>
        {shut ? line : e.msg}
      </span>
      {shut && more > 0 && (
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          +{more} {more === 1 ? "line" : "lines"}
        </span>
      )}
      {e.count > 1 && (
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums" title={`Happened ${e.count} times`}>
          ×{e.count}
        </span>
      )}
      {showTask && e.taskId && (
        <span className="shrink-0 font-mono text-xs text-muted-foreground" title={`About task ${e.taskId}`}>
          task {e.taskId.slice(0, 8)}
        </span>
      )}
      {e.ignored && !onIgnore && (
        <span className="self-center" title={`Ignored in this session: ${kind} flags nothing`}>
          <EyeOffIcon className="size-3.5 shrink-0 text-muted-foreground" aria-label="Ignored" />
        </span>
      )}
      {onIgnore && (
        <Button
          variant="ghost"
          size="icon-xs"
          className={cn("self-center", !e.ignored && "opacity-0 group-hover:opacity-100 focus-visible:opacity-100")}
          disabled={ignoring}
          title={
            e.ignored
              ? `Ignored in this session: ${kind} flags nothing. Stop ignoring it, for everyone in the operation`
              : `Ignore ${kind} in this session, for everyone in the operation: it flags nothing, whatever its level`
          }
          aria-label={e.ignored ? `Stop ignoring ${kind}` : `Ignore ${kind}`}
          aria-pressed={e.ignored}
          onClick={(ev) => {
            ev.stopPropagation()
            onIgnore(!e.ignored)
          }}
        >
          {e.ignored ? <EyeOffIcon /> : <EyeIcon />}
        </Button>
      )}
      {long && (
        <Button
          variant="ghost"
          size="icon-xs"
          className="self-start"
          aria-label={open ? "Show its first line" : "Show all of it"}
          aria-expanded={open}
          onClick={(ev) => {
            ev.stopPropagation()
            onToggle()
          }}
        >
          <ChevronRightIcon className={cn("transition-transform", open && "rotate-90")} />
        </Button>
      )}
    </div>
  )
}
