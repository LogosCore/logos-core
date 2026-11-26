import { useState } from "react"
import { toast } from "sonner"
import { PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { DateTimePicker } from "@/components/ui/date-picker"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { errorMessage } from "@/components/modules/management/api-errors"
import { localInputToRFC3339, rfc3339ToLocalInput } from "@/components/modules/management/field-values"
import type { DistributionStrategyFieldsFragment, DistributionStrategyState, OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import {
  useCreateDistributionStrategy,
  useDeleteDistributionStrategy,
  useDistributionStrategies,
  useUpdateDistributionStrategy,
} from "@/graphql/hooks/operation-files"
import { useNow } from "@/hooks/use-now"
import { cn } from "@/lib/utils"
import { downloadsProblem, STRATEGY_STATE_LABEL, strategyStateAt } from "./strategy-state"

type Strategy = DistributionStrategyFieldsFragment

const COLS = "grid-cols-[96px_104px_minmax(0,1.1fr)_minmax(0,1.4fr)_48px_64px]"

const DOT: Record<DistributionStrategyState, string> = {
  ACTIVE: "bg-emerald-500",
  INACTIVE: "bg-zinc-400",
  EXPIRED: "bg-amber-500",
  USED_UP: "bg-rose-500",
}

function StateLabel({ state }: { state: DistributionStrategyState }) {
  return (
    <span className="inline-flex items-center gap-1.5 text-sm">
      <span className={cn("size-2 shrink-0 rounded-full", DOT[state])} aria-hidden />
      {STRATEGY_STATE_LABEL[state]}
    </span>
  )
}

/**
 * A file's distribution strategies (the file view's Distribution tab): the
 * ways it may be handed out, each with the downloads it has left, on or
 * off, and until when, and what that comes to now (live: one shows as ended
 * the moment its end passes). Operators add, switch, change and delete
 * them. Nothing hands files out by them yet.
 */
export function DistributionStrategies({ file, canWrite }: { file: OperationFileFieldsFragment; canWrite: boolean }) {
  const { data, isLoading, error } = useDistributionStrategies(file.id)
  const strategies = data?.distributionStrategies ?? []
  const now = useNow(1000)
  const update = useUpdateDistributionStrategy()
  const [editing, setEditing] = useState<Strategy | "new" | null>(null)
  const [deleting, setDeleting] = useState<Strategy | null>(null)

  const switchTo = (d: Strategy, active: boolean) =>
    update.mutate(
      { id: d.id, input: { availableDownloads: d.availableDownloads, active, activeUntil: d.activeUntil ?? null } },
      { onError: (err) => toast.error(errorMessage(err, "Could not switch the strategy")) },
    )

  return (
    <div className="flex min-h-0 flex-1 items-start overflow-auto">
      <div className="flex w-full flex-col gap-3 p-4">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <h2 className="text-sm font-semibold">Distribution strategies</h2>
          {!isLoading && <span className="text-xs text-muted-foreground tabular-nums">{strategies.length}</span>}
          {canWrite && (
            <Button size="sm" className="ml-auto" onClick={() => setEditing("new")}>
              <PlusIcon />
              Add strategy
            </Button>
          )}
        </div>
        <p className="text-xs text-muted-foreground">
          The ways the file may be handed out: how many downloads one has left, whether it is on, and until when. Nothing hands files out by
          them yet.
        </p>
        {error ? (
          <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
        ) : isLoading ? (
          <Skeleton className="h-24 w-full" />
        ) : strategies.length === 0 ? (
          <div className="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">No distribution strategies.</div>
        ) : (
          <div className="overflow-x-auto rounded-lg border bg-card">
            <div className="min-w-[36rem]">
              <div className={`grid ${COLS} gap-3 border-b bg-muted/50 px-4 py-2 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
                <div>State</div>
                <div className="text-right">Downloads</div>
                <div>Active until</div>
                <div>Created</div>
                <div>On</div>
                <div />
              </div>
              {strategies.map((d) => (
                <div key={d.id} className={`grid ${COLS} items-center gap-3 border-b px-4 py-2 text-sm last:border-b-0`}>
                  <StateLabel state={strategyStateAt(d, now)} />
                  <div className="text-right tabular-nums" title="Downloads it has left">
                    {d.availableDownloads.toLocaleString("en-US")}
                  </div>
                  <div className="truncate tabular-nums">
                    {d.activeUntil ? <FormattedDateTimeText date={d.activeUntil} /> : <span className="text-muted-foreground">No end</span>}
                  </div>
                  <div className="truncate text-muted-foreground">
                    <FormattedDateTimeText date={d.createdAt} />
                    {d.createdBy.name && <span> by {d.createdBy.name}</span>}
                  </div>
                  <Switch
                    checked={d.active}
                    disabled={!canWrite || update.isPending}
                    onCheckedChange={(on) => switchTo(d, on)}
                    aria-label={d.active ? "Turn the strategy off" : "Turn the strategy on"}
                  />
                  <div className="flex justify-end gap-1">
                    {canWrite && (
                      <>
                        <Button variant="ghost" size="icon-xs" title="Change" aria-label="Change the strategy" onClick={() => setEditing(d)}>
                          <PencilIcon />
                        </Button>
                        <Button variant="ghost" size="icon-xs" className="text-destructive" title="Delete" aria-label="Delete the strategy" onClick={() => setDeleting(d)}>
                          <Trash2Icon />
                        </Button>
                      </>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
      <StrategyDialog fileId={file.id} editing={editing} onClose={() => setEditing(null)} />
      <DeleteStrategyDialog strategy={deleting} onClose={() => setDeleting(null)} />
    </div>
  )
}

/** Adds a strategy (editing "new"), or changes one. */
function StrategyDialog({ fileId, editing, onClose }: { fileId: string; editing: Strategy | "new" | null; onClose: () => void }) {
  return (
    <Dialog open={editing !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        {editing !== null && <StrategyForm key={editing === "new" ? "new" : editing.id} fileId={fileId} strategy={editing === "new" ? null : editing} onClose={onClose} />}
      </DialogContent>
    </Dialog>
  )
}

function StrategyForm({ fileId, strategy, onClose }: { fileId: string; strategy: Strategy | null; onClose: () => void }) {
  const create = useCreateDistributionStrategy()
  const update = useUpdateDistributionStrategy()
  const pending = create.isPending || update.isPending
  // A new one: one download, on, no end.
  const [downloads, setDownloads] = useState(strategy ? String(strategy.availableDownloads) : "1")
  const [active, setActive] = useState(strategy ? strategy.active : true)
  const [until, setUntil] = useState(strategy?.activeUntil ? rfc3339ToLocalInput(strategy.activeUntil) : "")
  const [error, setError] = useState<string | null>(null)
  const downloadsWrong = downloadsProblem(downloads)
  const untilValue = until.trim() === "" ? null : localInputToRFC3339(until.trim())
  const untilWrong = until.trim() !== "" && untilValue === null ? "Not a date and time" : null

  async function submit() {
    if (downloadsWrong || untilWrong || pending) return
    setError(null)
    const input = { availableDownloads: Number(downloads.trim()), active, activeUntil: untilValue }
    try {
      if (strategy) await update.mutateAsync({ id: strategy.id, input })
      else await create.mutateAsync({ fileId, input })
      onClose()
    } catch (err) {
      setError(errorMessage(err, strategy ? "Could not change the strategy" : "Could not add the strategy"))
    }
  }

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      <DialogHeader>
        <DialogTitle>{strategy ? "Change the distribution strategy" : "Add a distribution strategy"}</DialogTitle>
        <DialogDescription>How many downloads it has left, whether it is on, and until when.</DialogDescription>
      </DialogHeader>
      <div className="flex flex-col gap-2">
        <Label htmlFor="strategy-downloads">Available downloads</Label>
        <Input
          id="strategy-downloads"
          type="number"
          inputMode="numeric"
          min={0}
          step={1}
          value={downloads}
          autoFocus
          disabled={pending}
          aria-invalid={downloadsWrong !== null}
          onChange={(e) => setDownloads(e.target.value)}
        />
        {downloadsWrong && <p className="text-xs text-destructive">{downloadsWrong}</p>}
      </div>
      <div className="flex items-center gap-3">
        <Switch id="strategy-active" checked={active} disabled={pending} onCheckedChange={setActive} />
        <Label htmlFor="strategy-active">Active</Label>
      </div>
      <div className="flex flex-col gap-2">
        <Label htmlFor="strategy-until">Active until</Label>
        <DateTimePicker id="strategy-until" value={until} onChange={setUntil} placeholder="No end" disabled={pending} invalid={untilWrong !== null} />
        <p className={cn("text-xs", untilWrong ? "text-destructive" : "text-muted-foreground")}>{untilWrong ?? "Empty: it does not end."}</p>
      </div>
      {error && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error}</div>}
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose} disabled={pending}>
          Cancel
        </Button>
        <Button type="submit" disabled={downloadsWrong !== null || untilWrong !== null || pending}>
          {pending ? "Saving…" : strategy ? "Save" : "Add"}
        </Button>
      </DialogFooter>
    </form>
  )
}

/** Asks before deleting a strategy: the file stays. */
function DeleteStrategyDialog({ strategy, onClose }: { strategy: Strategy | null; onClose: () => void }) {
  const del = useDeleteDistributionStrategy()
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    if (!strategy) return
    setError(null)
    try {
      await del.mutateAsync(strategy.id)
      toast.success("Distribution strategy deleted")
      onClose()
    } catch (err) {
      setError(errorMessage(err, "Could not delete the strategy"))
    }
  }

  return (
    <Dialog
      open={strategy !== null}
      onOpenChange={(open) => {
        if (!open && !del.isPending) {
          setError(null)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Delete the distribution strategy?</DialogTitle>
          <DialogDescription>Its downloads, switch and end go; the file stays.</DialogDescription>
        </DialogHeader>
        {error && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error}</div>}
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={del.isPending}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={() => void confirm()} disabled={del.isPending}>
            {del.isPending ? "Deleting…" : "Delete"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
