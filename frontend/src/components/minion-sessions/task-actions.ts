import { toast } from "sonner"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import {
  fetchMinionTaskOutput,
  useCancelMinionTask,
  useQueueMinionTask,
  useApproveMinionTask,
  useRejectMinionTask,
  useRunMinionTaskNow,
  useSetMinionTaskImportant,
} from "@/graphql/hooks/minion-tasks"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatInterval } from "./sessions-layout"
import { formatTime } from "@/lib/date-format"
import { formatAbsolute } from "@/lib/relative-time"
import { stopsAtOnce } from "./composite-values"

// What the console's task list and the task it shows share: a task's
// times, and what can be done with it (task-state.tsx draws where it
// stands).

export type Task = MinionTaskFieldsFragment

export const FINISHED = new Set(["DONE", "FAILED", "CANCELLED"])

/** HH:MM:SS of a time. */
export function clock(at: string): string {
  return formatTime(at)
}

/** How long it ran, from when it went out to its end. */
export function took(t: Task): string | null {
  const from = t.startedAt ?? t.sentAt
  if (!from || !t.doneAt) return null
  return formatInterval(Math.max(0, Date.parse(t.doneAt) - Date.parse(from)))
}

/** Who marked a task important, and when: "eve, 2026.11.13 10:01:02". */
export function markedBy(t: Task): string {
  return `${t.importantByName ?? "someone gone"}, ${t.importantAt ? formatAbsolute(t.importantAt) : ""}`
}

/** Marks a task important, or no longer; a failure said in a toast. */
export function useToggleImportant() {
  const mark = useSetMinionTaskImportant()
  return {
    pending: mark.isPending,
    // mutateAsync, as stop's: a menu that ran it is gone by the answer.
    toggle: (t: Task) =>
      void mark
        .mutateAsync({ id: t.id, important: !t.importantAt })
        .catch((err: unknown) => toast.error(errorMessage(err, t.importantAt ? "Could not unmark the task" : "Could not mark the task"))),
  }
}

/**
 * What can be done with a task: stop it, run a scheduled one now (its time
 * dropped), run it again (onQueued gets the new one), copy its command line
 * or output, mark it important (canMark: an operator's, a closed session's
 * tasks too) or no longer. Each says false when it does not apply.
 */
export function useTaskActions(
  t: Task,
  line: string,
  { canWrite, canMark = false, onQueued }: { canWrite: boolean; canMark?: boolean; onQueued?: (t: Task) => void },
) {
  const cancel = useCancelMinionTask()
  const queue = useQueueMinionTask()
  const runNow = useRunMinionTaskNow()
  const approve = useApproveMinionTask()
  const reject = useRejectMinionTask()
  const important = useToggleImportant()
  const finished = FINISHED.has(t.state)
  // A composite command's task stops again once stopped: the second stop
  // ends it at once, its cleanup with it, as one in a closed session (docs:
  // Task Outsourcing, Stopping). Its own op's cancel is core's.
  const atOnce = stopsAtOnce(t)
  return {
    canMark,
    marking: important.pending,
    toggleImportant: () => important.toggle(t),
    canStop: canWrite && !finished && (t.composite != null || !t.cancelRequestedAt),
    canScheduleStop: canWrite && !finished && !t.cancelRequestedAt,
    hasScheduledStop: !!(t.stopAt || t.runFor),
    /** The stop's words: a composite task's second ends it at once. */
    stopLabel: atOnce ? "Stop now" : "Stop",
    stopTitle: atOnce
      ? "Stop it now: what cleans up after the stop stops too"
      : t.composite
        ? "Stop it: what is under way stops, then its factory may clean up"
        : "Stop it",
    stopping: cancel.isPending,
    // mutateAsync, not mutate's callbacks: a menu that ran it closes, and
    // callbacks do not run once the caller is gone.
    stop: () => void cancel.mutateAsync(t.id).catch((err: unknown) => toast.error(errorMessage(err, "Could not stop the task"))),
    // An agent's task, held for an operator: any of the operation's decides.
    canDecide: canWrite && t.state === "AWAITING_APPROVAL",
    deciding: approve.isPending || reject.isPending,
    approve: () => void approve.mutateAsync(t.id).catch((err: unknown) => toast.error(errorMessage(err, "Could not approve the task"))),
    reject: (comment?: string | null) =>
      void reject
        .mutateAsync({ id: t.id, comment: comment?.trim() || null })
        .catch((err: unknown) => toast.error(errorMessage(err, "Could not reject the task"))),
    // A scheduled task's time dropped: it goes on at once.
    canRunNow: canWrite && t.state === "SCHEDULED",
    runningNow: runNow.isPending,
    runNow: () => void runNow.mutateAsync(t.id).catch((err: unknown) => toast.error(errorMessage(err, "Could not run the task now"))),
    canRunAgain: canWrite,
    runningAgain: queue.isPending,
    runAgain: () =>
      void queue
        .mutateAsync({ sessionId: t.sessionId, command: t.command, args: (t.args as Record<string, unknown> | null) ?? null })
        .then(
          (data) => onQueued?.(data.queueMinionTask),
          (err: unknown) => toast.error(errorMessage(err, "Could not queue the task")),
        ),
    copyCommand: () => void copyToClipboard(line, "command"),
    hasOutput: t.outputSize > 0,
    copyOutput: async (output?: string) => {
      try {
        await copyToClipboard(output ?? (await fetchMinionTaskOutput(t.id)), "output")
      } catch (err) {
        toast.error(errorMessage(err, "Could not read the output"))
      }
    },
  }
}
