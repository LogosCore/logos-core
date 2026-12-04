import { useNow } from "@/hooks/use-now"
import { useSteadyTitle } from "@/hooks/use-steady-title"
import { formatAbsolute, formatAgo, formatAgoExact } from "@/lib/relative-time"
import { FormattedDateTimeText } from "./formatted-date-time-text"

/**
 * When something happened, as the Sessions table says it: within the last
 * day how long ago (formatAgo: "just now", "47s ago", "4m ago", "3h ago"),
 * older the date and time as the app writes them. Counts on the shared
 * one-second clock (useNow), so the times of a table move together and only
 * they render again on a tick.
 *
 * hoverOf gives it its own hover, the full time and exactly how long ago
 * ("2026.12.04 00:50:23 (4m 05s ago)"), held while the pointer is on it
 * (useSteadyTitle; hoverOf names the row, as a table keys rows by place).
 * Without it, it has none: a cell whose hover says more gives its own.
 */
export function TimeAgo({ at, hoverOf, className }: { at: string; hoverOf?: string; className?: string }) {
  const now = useNow(1_000)
  const ago = formatAgo(now - Date.parse(at))
  const hover = useSteadyTitle(hoverOf === undefined ? undefined : `${formatAbsolute(at)} (${formatAgoExact(now - Date.parse(at))})`, hoverOf)
  const props = hoverOf === undefined ? {} : hover
  if (ago === null) return <FormattedDateTimeText date={at} className={className} {...props} />
  return (
    <span className={className} {...props}>
      {ago}
    </span>
  )
}
