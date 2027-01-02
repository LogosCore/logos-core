import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react"
import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  CURSOR_ATTR,
  MONTHS,
  addDays,
  addMonths,
  clampDay,
  dayAllowed,
  dayLabel,
  inMonth,
  monthAllowed,
  monthGrid,
  monthOf,
  monthTitle,
  moveAllowedDay,
  moveDay,
  moveInGrid,
  nearestDay,
  sameMonth,
  stepDay,
  stepDayScope,
  weekdays,
  yearAllowed,
  yearOf,
  yearPage,
  wheelSteps,
  type DayKey,
} from "@/lib/calendar"
import { cn } from "@/lib/utils"

// A month's calendar (lib/calendar.ts reckons it), the date pickers' heart
// (date-picker.tsx): a month's six weeks from Monday, today marked, the day
// picked filled, days past a bound dimmed and not to be picked. Its title
// zooms out to the year's months, then to twelve years, and back in as one
// is picked. The keyboard moves as a grid does: ← → ↑ ↓ by a day and a
// week, PageUp and PageDown by a month (a year with Shift), Home and End to
// the week's ends; Enter or Space picks. One element of it takes Tab: the
// day the focus is on (its cursor), which follows the day picked. The wheel
// over the days picks the day after or before, a step a notch, the page
// turning with it past a month's end.

type View = "days" | "months" | "years"

export function Calendar({
  value,
  onSelect,
  today,
  min,
  max,
  days,
  autoFocus,
}: {
  /** The day picked; null for none. */
  value: DayKey | null
  /** A day picked: by a click or a key (pick), or by the wheel (wheel), which goes on picking. */
  onSelect: (day: DayKey, how: "pick" | "wheel") => void
  /** Today: marked, and where the cursor starts without a day picked. */
  today: DayKey
  /** The first and last days that can be picked; none: no bound. */
  min?: DayKey | null
  max?: DayKey | null
  /**
   * When given (sorted ascending), only these days can be picked, and each is
   * highlighted: for jumping to dates that hold items.
   */
  days?: readonly DayKey[]
  /** The cursor takes the focus as it shows (a picker's popup opening). */
  autoFocus?: boolean
}) {
  const daySet = useMemo(() => (days ? new Set(days) : null), [days])
  const monthSet = useMemo(() => (days ? new Set(days.map((d) => d.slice(0, 7))) : null), [days])
  const yearSet = useMemo(() => (days ? new Set(days.map((d) => yearOf(d))) : null), [days])
  const snap = (k: DayKey) => (days ? (nearestDay(k, days) ?? k) : clampDay(k, min, max))

  const [cursor, setCursor] = useState<DayKey>(() => snap(value ?? today))
  const [view, setView] = useState<View>("days")
  // A day picked from elsewhere (typed): the cursor goes to it.
  const [had, setHad] = useState(value)
  if (value !== had) {
    setHad(value)
    if (value) setCursor(snap(value))
  }
  // Allowed days arriving or narrowing: keep the cursor on one of them so its
  // cell is never disabled.
  if (daySet && days && days.length > 0 && !daySet.has(cursor)) {
    const next = nearestDay(value && daySet.has(value) ? value : cursor, days)
    if (next && next !== cursor) setCursor(next)
  }
  const body = useRef<HTMLDivElement>(null)
  // The cursor's element takes the focus after a move by key, or a view
  // changed: a click elsewhere (a month on) leaves the focus where it is.
  const focusCursor = useRef(false)
  useEffect(() => {
    if (!focusCursor.current) return
    focusCursor.current = false
    body.current?.querySelector<HTMLElement>(`[${CURSOR_ATTR}]`)?.focus()
  }, [cursor, view])
  useEffect(() => {
    if (!autoFocus) return
    // After the popup's own focus, which comes as it opens.
    const id = requestAnimationFrame(() => {
      const el = body.current?.querySelector<HTMLElement>(`[${CURSOR_ATTR}]`)
      if (el && !body.current?.contains(document.activeElement)) el.focus()
    })
    return () => cancelAnimationFrame(id)
  }, [autoFocus])

  // The wheel over the days picks the day after or before, a step a notch,
  // the page following; the page under the popup does not scroll (a native
  // listener: React's onWheel is passive). Days past a bound are passed by
  // as the keys pass them: the wheel stops at the bound.
  const root = useRef<HTMLDivElement>(null)
  const gathered = useRef(0)
  // The day the wheel picked last, until the value shows it.
  const wheeled = useRef<DayKey | null>(null)
  useEffect(() => {
    const el = root.current
    wheeled.current = null
    if (!el || view !== "days" || (days && days.length === 0)) return
    const onWheel = (e: WheelEvent) => {
      // Pinching zooms, a sideways swipe is no day's.
      if (e.ctrlKey || Math.abs(e.deltaY) < Math.abs(e.deltaX)) return
      e.preventDefault()
      const r = wheelSteps(e.deltaY, e.deltaMode, gathered.current)
      gathered.current = r.gathered
      if (!r.steps) return
      const from = wheeled.current ?? value ?? cursor
      const next = days ? stepDay(from, days, r.steps) : clampDay(addDays(from, r.steps), min, max)
      if (next === from) return
      wheeled.current = next
      setCursor(next)
      onSelect(next, "wheel")
    }
    el.addEventListener("wheel", onWheel, { passive: false })
    return () => el.removeEventListener("wheel", onWheel)
  }, [view, value, cursor, min, max, days, onSelect])

  const move = (k: DayKey, focus = true) => {
    setCursor(snap(k))
    focusCursor.current = focus
  }
  const zoom = (v: View) => {
    setView(v)
    focusCursor.current = true
  }

  const year = yearOf(cursor)
  const month = monthOf(cursor)
  const page = yearPage(year)
  const step = {
    days: { back: addMonths(cursor, -1), on: addMonths(cursor, 1), what: "month", scope: "month" as const },
    months: { back: addMonths(cursor, -12), on: addMonths(cursor, 12), what: "year", scope: "year" as const },
    years: { back: addMonths(cursor, -144), on: addMonths(cursor, 144), what: "twelve years", scope: "page" as const },
  }[view]
  // A step whose page has nothing to pick is none.
  const reachable = (k: DayKey) =>
    view === "days"
      ? monthAllowed(yearOf(k), monthOf(k), min, max)
      : view === "months"
        ? yearAllowed(yearOf(k), min, max)
        : yearPage(yearOf(k)).some((y) => yearAllowed(y, min, max))
  const backTarget = days ? stepDayScope(cursor, days, step.scope, -1) : reachable(step.back) ? step.back : null
  const onTarget = days ? stepDayScope(cursor, days, step.scope, 1) : reachable(step.on) ? step.on : null
  const title = view === "days" ? monthTitle(cursor) : view === "months" ? String(year) : `${page[0]} – ${page[11]}`

  return (
    <div ref={root} className="flex w-[16.75rem] flex-col gap-1.5 select-none">
      <div className="flex items-center justify-between gap-1">
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={`The ${step.what} before`}
          title={`The ${step.what} before${view === "days" ? " (PageUp)" : ""}`}
          disabled={backTarget === null}
          onClick={() => backTarget && move(backTarget, false)}
        >
          <ChevronLeftIcon />
        </Button>
        <button
          type="button"
          disabled={view === "years" || (days !== undefined && days.length === 0)}
          onClick={() => zoom(view === "days" ? "months" : "years")}
          title={view === "days" ? "Pick a month" : view === "months" ? "Pick a year" : undefined}
          aria-label={view === "years" ? title : `${title}: pick a ${view === "days" ? "month" : "year"}`}
          className="rounded-md px-2 py-1 text-sm font-medium tabular-nums transition-colors outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring/50 disabled:hover:bg-transparent"
        >
          {title}
        </button>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={`The ${step.what} after`}
          title={`The ${step.what} after${view === "days" ? " (PageDown)" : ""}`}
          disabled={onTarget === null}
          onClick={() => onTarget && move(onTarget, false)}
        >
          <ChevronRightIcon />
        </Button>
      </div>
      <div ref={body}>
        {view === "days" && (
          <Days
            cursor={cursor}
            value={value}
            today={today}
            min={min}
            max={max}
            days={days}
            daySet={daySet}
            onMove={move}
            onPick={(k) => {
              setCursor(k)
              onSelect(k, "pick")
            }}
          />
        )}
        {view === "months" && (
          <Choices
            label={`The months of ${year}`}
            columns={3}
            items={MONTHS.map((name, m) => {
              const ym = `${year}-${String(m + 1).padStart(2, "0")}`
              const hasDays = monthSet ? monthSet.has(ym) : false
              return {
                key: m,
                text: name.slice(0, 3),
                label: `${name} ${year}`,
                cursor: m === month,
                picked: value !== null && yearOf(value) === year && monthOf(value) === m,
                highlighted: hasDays,
                now: yearOf(today) === year && monthOf(today) === m,
                allowed: monthAllowed(year, m, min, max) && (!monthSet || hasDays),
              }
            })}
            onMove={(i) => move(inMonth(cursor, year, i))}
            onPick={(i) => {
              move(inMonth(cursor, year, i))
              zoom("days")
            }}
          />
        )}
        {view === "years" && (
          <Choices
            label={title}
            columns={3}
            items={page.map((y) => {
              const hasDays = yearSet ? yearSet.has(y) : false
              return {
                key: y,
                text: String(y),
                label: String(y),
                cursor: y === year,
                picked: value !== null && yearOf(value) === y,
                highlighted: hasDays,
                now: yearOf(today) === y,
                allowed: yearAllowed(y, min, max) && (!yearSet || hasDays),
              }
            })}
            onMove={(i) => move(inMonth(cursor, page[i], month))}
            onPick={(i) => {
              move(inMonth(cursor, page[i], month))
              zoom("months")
            }}
          />
        )}
      </div>
    </div>
  )
}

/** A month's six weeks, from Monday. */
function Days({
  cursor,
  value,
  today,
  min,
  max,
  days: allowedDays,
  daySet,
  onMove,
  onPick,
}: {
  cursor: DayKey
  value: DayKey | null
  today: DayKey
  min?: DayKey | null
  max?: DayKey | null
  days?: readonly DayKey[]
  daySet: ReadonlySet<DayKey> | null
  onMove: (k: DayKey) => void
  onPick: (k: DayKey) => void
}) {
  const days = monthGrid(cursor)
  const weeks = Array.from({ length: 6 }, (_, i) => days.slice(i * 7, i * 7 + 7))
  const onKeyDown = (e: KeyboardEvent) => {
    const next = allowedDays ? moveAllowedDay(cursor, e.key, e.shiftKey, allowedDays) : moveDay(cursor, e.key, e.shiftKey)
    if (!next) return
    e.preventDefault()
    onMove(next)
  }
  return (
    <div role="grid" aria-label={monthTitle(cursor)} onKeyDown={onKeyDown} className="flex flex-col gap-0.5">
      <div role="row" className="grid grid-cols-7">
        {weekdays().map((w) => (
          <div key={w.long} role="columnheader" aria-label={w.long} title={w.long} className="py-1 text-center text-[0.7rem] font-medium text-muted-foreground">
            {w.short}
          </div>
        ))}
      </div>
      {weeks.map((week) => (
        <div key={week[0]} role="row" className="grid grid-cols-7 gap-0.5">
          {week.map((k) => {
            const picked = k === value
            const highlighted = daySet?.has(k) ?? false
            const allowed = dayAllowed(k, min, max) && (!daySet || highlighted)
            const outside = !sameMonth(k, cursor)
            const isCursor = k === cursor && allowed
            return (
              <button
                key={k}
                type="button"
                role="gridcell"
                tabIndex={isCursor ? 0 : -1}
                {...(isCursor ? { [CURSOR_ATTR]: "" } : {})}
                aria-label={dayLabel(k)}
                aria-selected={picked}
                aria-current={k === today ? "date" : undefined}
                disabled={!allowed}
                onClick={() => onPick(k)}
                className={cn(
                  "relative flex h-8 items-center justify-center rounded-md text-sm tabular-nums transition-colors outline-none",
                  "focus-visible:ring-2 focus-visible:ring-ring/60",
                  // One look each, the first that holds: past a bound, picked, highlighted, the rest.
                  !allowed
                    ? "cursor-not-allowed text-muted-foreground/35"
                    : picked
                      ? "bg-primary font-semibold text-primary-foreground hover:bg-primary/90"
                      : highlighted
                        ? cn(
                            "ring-1 ring-primary/30",
                            outside
                              ? "bg-primary/5 font-medium text-muted-foreground hover:bg-primary/10 hover:text-accent-foreground"
                              : "bg-primary/10 font-semibold text-foreground hover:bg-primary/15",
                          )
                        : cn("hover:bg-accent hover:text-accent-foreground", outside ? "text-muted-foreground" : "text-foreground"),
                  k === today && !picked && allowed && "font-semibold",
                  // Today's mark: a dot under its number, in its color.
                  k === today &&
                    "after:absolute after:bottom-1 after:left-1/2 after:size-1 after:-translate-x-1/2 after:rounded-full after:bg-current",
                )}
              >
                {Number(k.slice(8))}
              </button>
            )
          })}
        </div>
      ))}
    </div>
  )
}

interface Choice {
  key: number
  text: string
  label: string
  /** Where the focus is (the one Tab stop). */
  cursor: boolean
  /** The value's month or year. */
  picked: boolean
  /** Holds allowed days when restricted to a sparse set. */
  highlighted?: boolean
  /** Today's. */
  now: boolean
  allowed: boolean
}

/** A grid of months or years, columns wide. */
function Choices({
  label,
  columns,
  items,
  onMove,
  onPick,
}: {
  label: string
  columns: number
  items: Choice[]
  onMove: (i: number) => void
  onPick: (i: number) => void
}) {
  const at = items.findIndex((c) => c.cursor)
  const onKeyDown = (e: KeyboardEvent) => {
    const raw = moveInGrid(at, e.key, columns, items.length)
    if (raw === null) return
    e.preventDefault()
    if (items[raw]?.allowed) {
      onMove(raw)
      return
    }
    const dir = raw >= at ? 1 : -1
    for (let i = raw + dir; i >= 0 && i < items.length; i += dir) {
      if (items[i].allowed) {
        onMove(i)
        return
      }
    }
  }
  return (
    <div role="grid" aria-label={label} onKeyDown={onKeyDown} className="grid grid-cols-3 gap-1 pt-1">
      {items.map((c, i) => {
        const isCursor = c.cursor && c.allowed
        return (
          <button
            key={c.key}
            type="button"
            role="gridcell"
            tabIndex={isCursor ? 0 : -1}
            {...(isCursor ? { [CURSOR_ATTR]: "" } : {})}
            aria-label={c.label}
            aria-selected={c.picked}
            disabled={!c.allowed}
            onClick={() => onPick(i)}
            className={cn(
              "h-[3.25rem] rounded-md text-sm tabular-nums transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring/60",
              !c.allowed
                ? "cursor-not-allowed text-muted-foreground/35"
                : c.picked
                  ? "bg-primary font-semibold text-primary-foreground hover:bg-primary/90"
                  : c.highlighted
                    ? "bg-primary/10 font-semibold text-foreground ring-1 ring-primary/30 hover:bg-primary/15"
                    : "text-foreground hover:bg-accent hover:text-accent-foreground",
              c.now && !c.picked && c.allowed && "font-semibold underline decoration-2 underline-offset-4",
            )}
          >
            {c.text}
          </button>
        )
      })}
    </div>
  )
}
