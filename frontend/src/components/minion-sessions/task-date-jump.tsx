import { lazy, Suspense, useRef, useState } from "react"
import { CalendarIcon, LoaderIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { CURSOR_ATTR, type DayKey } from "@/lib/calendar"

const loadPanel = () => import("./task-date-jump-panel")
const TaskDateJumpPanel = lazy(() => loadPanel().then((m) => ({ default: m.TaskDateJumpPanel })))

export function TaskDateJump({
  days,
  activeDay,
  jumping,
  onJump,
}: {
  /** Sorted calendar days (YYYY-MM-DD) that hold tasks. */
  days: readonly DayKey[]
  /** The selected task's day, marked as current in the calendar. */
  activeDay: DayKey | null
  /** Loading older task pages to reach the picked day. */
  jumping: boolean
  onJump: (day: DayKey) => void
}) {
  const [open, setOpen] = useState(false)
  const popup = useRef<HTMLDivElement>(null)
  const disabled = days.length === 0 && !jumping
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        render={
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            disabled={disabled}
            aria-label="Jump to a date"
            title={
              jumping
                ? "Loading older tasks for the picked date…"
                : disabled
                  ? "No tasks to jump to"
                  : "Jump to a date with tasks"
            }
            onPointerEnter={() => void loadPanel()}
            onFocus={() => void loadPanel()}
          >
            {jumping ? <LoaderIcon className="size-3.5 animate-spin" /> : <CalendarIcon className="size-3.5" />}
          </Button>
        }
      />
      <PopoverContent
        ref={popup}
        align="start"
        className="w-auto p-3"
        initialFocus={() => popup.current?.querySelector<HTMLElement>(`[${CURSOR_ATTR}]`) ?? true}
      >
        <Suspense
          fallback={
            <div className="flex h-72 w-[16.75rem] items-center justify-center text-xs text-muted-foreground">
              Loading the calendar…
            </div>
          }
        >
          <TaskDateJumpPanel days={days} activeDay={activeDay} onJump={onJump} onDone={() => setOpen(false)} />
        </Suspense>
      </PopoverContent>
    </Popover>
  )
}
