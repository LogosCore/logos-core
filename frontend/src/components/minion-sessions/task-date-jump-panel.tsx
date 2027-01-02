import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { useNow } from "@/hooks/use-now"
import { dayDistanceText, dayKey, type DayKey } from "@/lib/calendar"
import { dateText } from "@/lib/date-time-text"

// The task list's date-jump popup (task-date-jump.tsx loads it when first
// opened): a month's calendar where only days that hold tasks are highlighted
// and clickable, plus a shortcut to the latest day with tasks.

export function TaskDateJumpPanel({
  days,
  activeDay,
  onJump,
  onDone,
}: {
  days: readonly DayKey[]
  activeDay: DayKey | null
  onJump: (day: DayKey) => void
  onDone: () => void
}) {
  const today = dayKey(new Date(useNow(60_000)))
  const latest = days.at(-1) ?? null
  const shown = activeDay && days.includes(activeDay) ? activeDay : latest
  const pick = (day: DayKey) => {
    onJump(day)
    onDone()
  }
  return (
    <div className="flex flex-col gap-2">
      <Calendar
        value={shown}
        today={today}
        days={days}
        autoFocus
        onSelect={(day, how) => (how === "wheel" ? onJump(day) : pick(day))}
      />
      <div className="flex items-center justify-between gap-2 border-t pt-2">
        <div className="min-w-0 text-xs leading-snug">
          {shown ? (
            <>
              <div className="font-mono text-foreground tabular-nums">{dateText(shown)}</div>
              <div className="text-muted-foreground">
                {dayDistanceText(shown, today)} · {days.length} {days.length === 1 ? "day" : "days"} with tasks
              </div>
            </>
          ) : (
            <div className="text-muted-foreground">No tasks</div>
          )}
        </div>
        {latest && (
          <Button type="button" variant="outline" size="sm" onClick={() => pick(latest)}>
            {latest === today ? "Today" : "Latest"}
          </Button>
        )}
      </div>
    </div>
  )
}
