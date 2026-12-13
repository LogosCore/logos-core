import { useLoaded } from "@/lib/preloadable"
import { scheduleStopCode } from "./schedule-stop-dialog-code"
import type { Task } from "./task-actions"

export function LazyScheduleStopDialog({
  open,
  onClose,
  task,
}: {
  open: boolean
  onClose: () => void
  task: Task | null
}) {
  if (!open) return null
  return <LoadedScheduleStopDialog onClose={onClose} task={task} />
}

function LoadedScheduleStopDialog({ onClose, task }: { onClose: () => void; task: Task | null }) {
  const Dialog = useLoaded(scheduleStopCode)?.ScheduleStopDialog
  if (!Dialog) return null
  return <Dialog open onClose={onClose} task={task} />
}
