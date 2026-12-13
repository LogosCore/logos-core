import { useState } from "react"
import { errorMessage } from "@/components/modules/management/api-errors"
import {
  DURATION_HINT,
  localInputToRFC3339,
  parseGoDuration,
  rfc3339ToLocalInput,
} from "@/components/modules/management/field-values"
import { Button } from "@/components/ui/button"
import { DateTimePicker } from "@/components/ui/date-picker"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useSetMinionTaskStop } from "@/graphql/hooks/minion-tasks"
import type { Task } from "./task-actions"

const MIN_RUN_FOR_NS = 1_000_000_000
const MAX_RUN_FOR_NS = 8760 * 3600 * 1_000_000_000

type Mode = "stopAt" | "runFor"

export function ScheduleStopDialog({
  open,
  onClose,
  task,
}: {
  open: boolean
  onClose: () => void
  task: Task | null
}) {
  return (
    <Dialog open={open} onOpenChange={(next) => !next && onClose()}>
      {task && <ScheduleStopBody key={`${task.id}:${task.rev}`} task={task} onClose={onClose} />}
    </Dialog>
  )
}

function ScheduleStopBody({ task, onClose }: { task: Task; onClose: () => void }) {
  const setStop = useSetMinionTaskStop()
  const [mode, setMode] = useState<Mode>(() => (!task.stopAt && task.runFor ? "runFor" : "stopAt"))
  const [stopAtText, setStopAtText] = useState(() => (task.stopAt ? rfc3339ToLocalInput(task.stopAt) : ""))
  const [runForText, setRunForText] = useState(() => task.runFor ?? "")
  const [error, setError] = useState<string | null>(null)

  const [minIso] = useState(() => new Date().toISOString())
  const utc = stopAtText.trim() === "" ? null : localInputToRFC3339(stopAtText.trim())
  const hasStop = !!(task.stopAt || task.runFor)

  const save = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    let vars: { id: string; stopAt: string | null; runFor: string | null }
    if (mode === "stopAt") {
      if (!utc) {
        setError("Pick a valid date and time.")
        return
      }
      if (Date.parse(utc) <= Date.now()) {
        setError("Stop time must be in the future.")
        return
      }
      vars = { id: task.id, stopAt: utc, runFor: null }
    } else {
      const t = runForText.trim()
      const ns = parseGoDuration(t)
      if (ns === null) {
        setError(`Invalid duration. ${DURATION_HINT}`)
        return
      }
      if (ns < MIN_RUN_FOR_NS || ns > MAX_RUN_FOR_NS) {
        setError("Duration must be from 1s to 8760h.")
        return
      }
      vars = { id: task.id, stopAt: null, runFor: t }
    }
    try {
      await setStop.mutateAsync(vars)
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Could not update the scheduled stop"))
    }
  }

  const clearStop = async () => {
    setError(null)
    try {
      await setStop.mutateAsync({ id: task.id, stopAt: null, runFor: null })
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Could not clear the scheduled stop"))
    }
  }

  return (
    <DialogContent className="sm:max-w-md">
      <form onSubmit={(e) => void save(e)}>
        <DialogHeader>
          <DialogTitle>{hasStop ? "Edit scheduled stop" : "Schedule stop"}</DialogTitle>
          <DialogDescription>
            Automatically stop <code className="font-mono">{task.command}</code> at a specific time or after running for a duration.
          </DialogDescription>
        </DialogHeader>
        <div className="my-4 space-y-3">
          <div className="flex gap-1 rounded-md border p-0.5 text-xs">
            <button
              type="button"
              onClick={() => {
                setMode("stopAt")
                setError(null)
              }}
              className={`flex-1 rounded-sm px-2 py-1 font-medium transition-colors ${
                mode === "stopAt" ? "bg-secondary text-secondary-foreground" : "text-muted-foreground hover:text-foreground"
              }`}
            >
              At time
            </button>
            <button
              type="button"
              onClick={() => {
                setMode("runFor")
                setError(null)
              }}
              className={`flex-1 rounded-sm px-2 py-1 font-medium transition-colors ${
                mode === "runFor" ? "bg-secondary text-secondary-foreground" : "text-muted-foreground hover:text-foreground"
              }`}
            >
              After duration
            </button>
          </div>
          {mode === "stopAt" ? (
            <div className="space-y-1.5">
              <Label htmlFor={`stop-at-${task.id}`}>Stop at</Label>
              <DateTimePicker
                id={`stop-at-${task.id}`}
                value={stopAtText}
                onChange={setStopAtText}
                min={minIso}
                disabled={setStop.isPending}
                invalid={!!error}
                className="w-full"
              />
              <p className="text-xs text-muted-foreground">{utc ? `${utc} (UTC)` : "In your local time"}</p>
            </div>
          ) : (
            <div className="space-y-1.5">
              <Label htmlFor={`run-for-${task.id}`}>Run for</Label>
              <Input
                id={`run-for-${task.id}`}
                value={runForText}
                onChange={(e) => setRunForText(e.target.value)}
                placeholder="30m"
                autoFocus
              />
              <p className="text-xs text-muted-foreground">
                {task.startedAt || task.ackedAt
                  ? "Task is already running: counts from now."
                  : "Starts counting once execution begins."}{" "}
                ({DURATION_HINT})
              </p>
            </div>
          )}
          {error && <p className="text-xs text-destructive">{error}</p>}
        </div>
        <DialogFooter className="gap-2 sm:justify-between">
          {hasStop ? (
            <Button type="button" variant="outline" disabled={setStop.isPending} onClick={() => void clearStop()}>
              Clear stop
            </Button>
          ) : (
            <span />
          )}
          <div className="flex gap-2">
            <Button type="button" variant="ghost" disabled={setStop.isPending} onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={setStop.isPending}>
              Save
            </Button>
          </div>
        </DialogFooter>
      </form>
    </DialogContent>
  )
}
