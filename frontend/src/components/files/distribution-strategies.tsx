import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { CopyIcon, PencilIcon, PlusIcon, PowerIcon, PowerOffIcon, Trash2Icon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
} from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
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
import { AttrsText } from "@/components/structured/attrs-text"
import { pairsText } from "@/components/structured/attrs"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { ModuleIcon } from "@/components/modules/module-icon"
import { errorMessage, graphqlErrorProblems } from "@/components/modules/management/api-errors"
import {
  evaluateParams,
  initialDraft,
  initialParamDrafts,
  localInputToRFC3339,
  rfc3339ToLocalInput,
  type Draft,
} from "@/components/modules/management/field-values"
import { ParamFields } from "@/components/modules/management/param-fields"
import type {
  DistributionChannelFieldsFragment,
  DistributionStrategyFieldsFragment,
  DistributionStrategyState,
  OperationFileFieldsFragment,
} from "@/graphql/gql/graphql"
import {
  useCreateDistributionStrategy,
  useDeleteDistributionStrategy,
  useDistributionChannels,
  useDistributionStrategies,
  useUpdateDistributionStrategy,
} from "@/graphql/hooks/operation-files"
import { useNow } from "@/hooks/use-now"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { downloadsProblem, STRATEGY_STATE_LABEL, strategyCopyItems, strategyParamPairs, strategyStateAt } from "./strategy-state"

type Strategy = DistributionStrategyFieldsFragment
type Channel = DistributionChannelFieldsFragment

// State, channel, downloads, end at their widths, the params all the rest
// (at least 14rem: the table scrolls sideways below that), ⋯. On and off
// is the menu's.
const COLS = "grid-cols-[84px_minmax(0,8rem)_80px_9.5rem_minmax(14rem,1fr)_24px]"
const NO_HIGHLIGHTS: readonly string[] = []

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

/** A channel instance as a strategy names it: its icon and id, and "down" unless it is registered. */
function ChannelName({ instance, channel }: { instance: string; channel: Channel | null | undefined }) {
  return (
    <span className="inline-flex min-w-0 items-baseline gap-1.5">
      <ModuleIcon type="channel" icon={channel} className="self-center" />
      <span className="truncate">{instance}</span>
      {channel && channel.status !== "registered" && <span className="shrink-0 text-xs text-muted-foreground">{channel.status}</span>}
    </span>
  )
}

/**
 * A strategy's menu (right-click on its row, or its ⋯): change it, turn it
 * on or off, copy any of its channel's params (its own value, or the
 * channel's default), its id or its channel, and delete it.
 */
function StrategyMenu({
  strategy: d,
  canWrite,
  switching,
  onEdit,
  onSwitch,
  onDelete,
}: {
  strategy: Strategy
  canWrite: boolean
  switching: boolean
  onEdit: () => void
  onSwitch: (on: boolean) => void
  onDelete: () => void
}) {
  const items = d.distributor ? strategyCopyItems(d.params as Record<string, unknown>, d.distributor.fields) : []
  return (
    <>
      {canWrite && (
        <>
          <ContextMenuItem onClick={onEdit}>
            <PencilIcon className="size-4" />
            Change…
          </ContextMenuItem>
          {/* One that names no channel is changed in its dialog first. */}
          <ContextMenuItem disabled={switching || d.channel === ""} onClick={() => onSwitch(!d.active)}>
            {d.active ? <PowerOffIcon className="size-4" /> : <PowerIcon className="size-4" />}
            {d.active ? "Turn off" : "Turn on"}
          </ContextMenuItem>
        </>
      )}
      <ContextMenuSub>
        <ContextMenuSubTrigger>
          <CopyIcon className="size-4" />
          Copy
        </ContextMenuSubTrigger>
        <ContextMenuSubContent className="max-w-md">
          {items.map((it) => (
            <ContextMenuItem key={it.key} onClick={() => void copyToClipboard(it.text, it.label)}>
              <span className="shrink-0">{it.label}</span>
              <span className="ml-auto min-w-0 truncate pl-4 font-mono text-xs text-muted-foreground" title={it.isDefault ? `${it.preview} (the channel's default)` : it.preview}>
                {it.preview}
                {it.isDefault && <span className="font-sans"> · default</span>}
              </span>
            </ContextMenuItem>
          ))}
          {items.length > 0 && <ContextMenuSeparator />}
          {d.channel && (
            <ContextMenuItem onClick={() => void copyToClipboard(d.channel, "channel")}>
              <span className="shrink-0">Channel</span>
              <span className="ml-auto min-w-0 truncate pl-4 font-mono text-xs text-muted-foreground">{d.channel}</span>
            </ContextMenuItem>
          )}
          <ContextMenuItem onClick={() => void copyToClipboard(d.id, "strategy ID")}>
            <span className="shrink-0">Strategy ID</span>
            <span className="ml-auto min-w-0 truncate pl-4 font-mono text-xs text-muted-foreground">{d.id}</span>
          </ContextMenuItem>
        </ContextMenuSubContent>
      </ContextMenuSub>
      {canWrite && (
        <>
          <ContextMenuSeparator />
          <ContextMenuItem variant="destructive" onClick={onDelete}>
            <Trash2Icon className="size-4" />
            Delete…
          </ContextMenuItem>
        </>
      )}
    </>
  )
}

/**
 * A file's distribution strategies (the file view's Distribution tab): the
 * ways channel instances hand it out, each naming its instance, with that
 * channel's params, the downloads it has left, on or off, and until when,
 * and what that comes to now (live: one shows as ended the moment its end
 * passes). Core tells the instance about every change, and gives it the file
 * while the strategy is active, a download taken off each time. Operators
 * add, switch, change and delete them.
 */
export function DistributionStrategies({ file, canWrite }: { file: OperationFileFieldsFragment; canWrite: boolean }) {
  const { data, isLoading, error } = useDistributionStrategies(file.id)
  const strategies = data?.distributionStrategies ?? []
  const now = useNow(1000)
  const update = useUpdateDistributionStrategy()
  const [editing, setEditing] = useState<Strategy | "new" | null>(null)
  const [deleting, setDeleting] = useState<Strategy | null>(null)

  // Downloads or the end set in place (the row's cells): the rest as it is.
  const setDownloads = (d: Strategy, availableDownloads: number) =>
    update.mutateAsync({
      id: d.id,
      input: { channel: d.channel, params: d.params, availableDownloads, active: d.active, activeUntil: d.activeUntil ?? null },
    })
  const setActiveUntil = (d: Strategy, activeUntil: string | null) =>
    update.mutateAsync({
      id: d.id,
      input: { channel: d.channel, params: d.params, availableDownloads: d.availableDownloads, active: d.active, activeUntil },
    })

  const switchTo = (d: Strategy, active: boolean) =>
    update.mutate(
      {
        id: d.id,
        input: { channel: d.channel, params: d.params, availableDownloads: d.availableDownloads, active, activeUntil: d.activeUntil ?? null },
      },
      { onError: (err) => toast.error(errorMessage(err, "Could not switch the strategy")) },
    )

  return (
    <div className="flex min-h-0 flex-1 items-start overflow-auto">
      {/* The pane is the table: its header at the pane's top, its rows to its
          edges, no heading (the pane is the file's strategies); adding one
          is its last row. */}
      <div className="flex w-full flex-col">
        {error ? (
          <div className="m-3 rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
        ) : isLoading ? (
          <Skeleton className="m-3 h-24" />
        ) : strategies.length === 0 ? (
          <div className="m-3 flex flex-col items-center gap-3 rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
            No distribution strategies.
            {canWrite && (
              <Button size="sm" variant="outline" onClick={() => setEditing("new")}>
                <PlusIcon />
                Add strategy
              </Button>
            )}
          </div>
        ) : (
          <div className="overflow-x-auto">
            <div className="min-w-[38rem]">
              <div className={`grid ${COLS} gap-3 border-b bg-muted/50 px-4 py-2 text-xs font-medium tracking-wide text-muted-foreground uppercase`}>
                <div>State</div>
                <div>Channel</div>
                <div className="text-right">Downloads</div>
                <div>Active until</div>
                <div>Details</div>
                <div />
              </div>
              {strategies.map((d) => {
                const pairs = d.distributor ? strategyParamPairs(d.params as Record<string, unknown>, d.distributor.fields) : []
                const details = pairsText(pairs)
                return (
                  <ContextMenuRow
                    key={d.id}
                    gridCols={COLS}
                    className="items-start last:border-b-0"
                    // A double click changes it, as Edit does.
                    onDoubleClick={canWrite ? () => setEditing(d) : undefined}
                    menuLabel="Strategy actions"
                    menuButtonSize="icon-xs"
                    menu={
                      <StrategyMenu
                        strategy={d}
                        canWrite={canWrite}
                        switching={update.isPending}
                        onEdit={() => setEditing(d)}
                        onSwitch={(on) => switchTo(d, on)}
                        onDelete={() => setDeleting(d)}
                      />
                    }
                  >
                    {(menuButton) => (
                      <>
                        <StateLabel state={strategyStateAt(d, now)} />
                        <div className="min-w-0">
                          {d.channel ? <ChannelName instance={d.channel} channel={d.distributor} /> : <span className="text-muted-foreground">No channel</span>}
                        </div>
                        <DownloadsCell
                          downloads={d.availableDownloads}
                          // One that names no channel is changed in its dialog first.
                          editable={canWrite && d.channel !== ""}
                          onApply={(n) => setDownloads(d, n)}
                        />
                        <ActiveUntilCell
                          activeUntil={d.activeUntil ?? null}
                          editable={canWrite && d.channel !== ""}
                          onApply={(at) => setActiveUntil(d, at)}
                        />
                        {/* The channel's params, as a distribution's details read: wrapped,
                            up to three lines (long values anywhere); the Copy menu has each. */}
                        <div className="min-w-0">
                          {pairs.length > 0 ? (
                            <span className="line-clamp-3 font-mono text-xs wrap-anywhere" title={details}>
                              <AttrsText pairs={pairs} highlights={NO_HIGHLIGHTS} preview={details} />
                            </span>
                          ) : (
                            d.problems.length === 0 && <span className="text-muted-foreground">—</span>
                          )}
                          {d.problems.map((p) => (
                            <div key={p.key ?? ""} className="text-xs text-amber-700 dark:text-amber-400">
                              {p.key ? `${p.key}: ` : ""}
                              {p.message}
                            </div>
                          ))}
                        </div>
                        <div className="flex justify-end">{menuButton}</div>
                      </>
                    )}
                  </ContextMenuRow>
                )
              })}
              {/* The table's last row: another strategy. */}
              {canWrite && (
                <button
                  type="button"
                  className="flex w-full cursor-pointer items-center gap-1.5 px-4 py-2 text-left text-sm text-muted-foreground transition-colors hover:bg-muted/50 hover:text-foreground"
                  onClick={() => setEditing("new")}
                >
                  <PlusIcon className="size-4" />
                  Add strategy
                </button>
              )}
            </div>
          </div>
        )}
      </div>
      <StrategyDialog fileId={file.id} editing={editing} onClose={() => setEditing(null)} />
      <DeleteStrategyDialog strategy={deleting} onClose={() => setDeleting(null)} />
    </div>
  )
}

/**
 * A strategy's downloads left, set in place: a click turns the number into
 * a field, and Enter or leaving it applies what it says (Esc, or the same
 * number, changes nothing). A number core would refuse stays in the field,
 * said why; leaving it then puts the number back.
 */
function DownloadsCell({ downloads, editable, onApply }: { downloads: number; editable: boolean; onApply: (n: number) => Promise<unknown> }) {
  const [draft, setDraft] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  // Enter applies and closes the field; the blur its closing may fire then
  // must not apply again.
  const done = useRef(false)

  if (!editable) {
    return (
      <div className="text-right tabular-nums" title="Downloads it has left">
        {downloads.toLocaleString("en-US")}
      </div>
    )
  }

  if (draft === null) {
    return (
      <button
        type="button"
        className="-mx-1.5 -my-0.5 cursor-text justify-self-end rounded px-1.5 py-0.5 text-right tabular-nums hover:bg-muted hover:ring-1 hover:ring-border"
        title="Downloads it has left: click to change"
        onClick={() => {
          done.current = false
          setDraft(String(downloads))
        }}
      >
        {downloads.toLocaleString("en-US")}
      </button>
    )
  }

  const wrong = downloadsProblem(draft)
  async function apply(leaving: boolean) {
    if (done.current || draft === null) return
    if (wrong) {
      // Leaving a wrong number puts the old one back; Enter keeps it to fix.
      if (leaving) {
        done.current = true
        setDraft(null)
      } else toast.error(wrong)
      return
    }
    done.current = true
    const n = Number(draft.trim())
    if (n === downloads) {
      setDraft(null)
      return
    }
    setSaving(true)
    try {
      await onApply(n)
      setDraft(null)
    } catch (err) {
      toast.error(errorMessage(err, "Could not change the downloads"))
      done.current = false
    } finally {
      setSaving(false)
    }
  }

  return (
    <Input
      type="number"
      inputMode="numeric"
      min={0}
      step={1}
      autoFocus
      value={draft}
      disabled={saving}
      aria-label="Downloads it has left"
      aria-invalid={wrong !== null}
      title={wrong ?? "Enter to apply, Esc to cancel"}
      className="-my-1 h-7 px-1.5 text-right tabular-nums"
      onFocus={(e) => e.currentTarget.select()}
      onChange={(e) => setDraft(e.target.value)}
      onBlur={() => void apply(true)}
      onKeyDown={(e) => {
        // Its keys are the field's, not the row's.
        e.stopPropagation()
        if (e.key === "Enter") {
          e.preventDefault()
          void apply(false)
        } else if (e.key === "Escape") {
          e.preventDefault()
          done.current = true
          setDraft(null)
        }
      }}
    />
  )
}

/**
 * A strategy's end, set in place as its downloads are: a click turns it into
 * the app's date and time field (typed, or picked from its calendar), and
 * Enter, or a click or Tab out of the field and its calendar, applies it;
 * emptied, the strategy has no end. Esc, or the same time, changes nothing;
 * a text that is no time stays, said why, until left, which puts the end
 * back.
 */
function ActiveUntilCell({
  activeUntil,
  editable,
  onApply,
}: {
  activeUntil: string | null
  editable: boolean
  onApply: (at: string | null) => Promise<unknown>
}) {
  const [draft, setDraft] = useState<string | null>(null)
  const shown = (
    <span className="truncate tabular-nums">
      {activeUntil ? <FormattedDateTimeText date={activeUntil} /> : <span className="text-muted-foreground">No end</span>}
    </span>
  )

  if (!editable) return <div className="flex min-w-0">{shown}</div>
  if (draft === null) {
    return (
      <button
        type="button"
        className="-mx-1.5 -my-0.5 flex min-w-0 cursor-text justify-self-start rounded px-1.5 py-0.5 text-left hover:bg-muted hover:ring-1 hover:ring-border"
        title="When it ends: click to change"
        onClick={() => setDraft(activeUntil ? rfc3339ToLocalInput(activeUntil) : "")}
      >
        {shown}
      </button>
    )
  }
  return <ActiveUntilField initial={draft} activeUntil={activeUntil} onApply={onApply} onClose={() => setDraft(null)} />
}

// Inside the field or its calendar (a portal): not "outside".
const inEndField = (el: EventTarget | null) =>
  el instanceof Element && (el.closest("[data-inline-end]") !== null || el.closest("[data-slot=popover-content]") !== null)

function ActiveUntilField({
  initial,
  activeUntil,
  onApply,
  onClose,
}: {
  initial: string
  activeUntil: string | null
  onApply: (at: string | null) => Promise<unknown>
  onClose: () => void
}) {
  const [draft, setDraft] = useState(initial)
  const [saving, setSaving] = useState(false)
  // Applied or given up: a later blur or click must not apply again.
  const done = useRef(false)
  const text = draft.trim()
  const at = text === "" ? null : localInputToRFC3339(text)
  const wrong = text !== "" && at === null ? "Not a date and time: yyyy.mm.dd hh:mm" : null

  async function apply(leaving: boolean) {
    if (done.current) return
    if (wrong) {
      // Leaving a wrong text puts the end back; Enter keeps it to fix.
      if (leaving) {
        done.current = true
        onClose()
      } else toast.error(wrong)
      return
    }
    done.current = true
    // The same time (to the second: the field keeps no more) changes nothing.
    const same =
      at === null ? activeUntil === null : activeUntil !== null && Math.floor(Date.parse(activeUntil) / 1000) === Math.floor(Date.parse(at) / 1000)
    if (same) {
      onClose()
      return
    }
    setSaving(true)
    try {
      await onApply(at)
      onClose()
    } catch (err) {
      toast.error(errorMessage(err, "Could not change the end"))
      done.current = false
      setSaving(false)
    }
  }
  const applyRef = useRef(apply)
  useEffect(() => {
    applyRef.current = apply
  })

  // A press outside the field and its calendar applies (the calendar, open,
  // would otherwise take that press to close and hand the focus back).
  useEffect(() => {
    const down = (e: PointerEvent) => {
      if (!inEndField(e.target)) void applyRef.current(true)
    }
    document.addEventListener("pointerdown", down, true)
    return () => document.removeEventListener("pointerdown", down, true)
  }, [])

  // The field's text focused and picked as it opens.
  const focusOnce = useCallback((el: HTMLDivElement | null) => {
    const input = el?.querySelector("input")
    input?.focus()
    input?.select()
  }, [])

  return (
    // Wider than its column while it is a field (the calendar's button
    // beside it), over the details.
    <div
      ref={focusOnce}
      data-inline-end
      className="relative z-10 -my-1 w-60 rounded-lg bg-card"
      title={wrong ?? "Enter to apply, Esc to cancel; empty: no end"}
      // Tab out: once the focus has moved, and not into the calendar.
      onBlur={() =>
        setTimeout(() => {
          if (!inEndField(document.activeElement)) void applyRef.current(true)
        }, 0)
      }
      onKeyDown={(e) => {
        // Its keys are the field's, not the row's; the calendar's keys
        // (its Esc closes it alone) are the calendar's.
        e.stopPropagation()
        if (e.target instanceof Element && e.target.closest("[data-slot=popover-content]")) return
        if (e.key === "Enter") {
          e.preventDefault()
          void apply(false)
        } else if (e.key === "Escape") {
          e.preventDefault()
          done.current = true
          onClose()
        }
      }}
    >
      <DateTimePicker value={draft} onChange={setDraft} placeholder="No end" disabled={saving} invalid={wrong !== null} aria-label="When it ends" />
    </div>
  )
}

/** Adds a strategy (editing "new"), or changes one. */
function StrategyDialog({ fileId, editing, onClose }: { fileId: string; editing: Strategy | "new" | null; onClose: () => void }) {
  return (
    <Dialog open={editing !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        {editing !== null && <StrategyFormLoader key={editing === "new" ? "new" : editing.id} fileId={fileId} strategy={editing === "new" ? null : editing} onClose={onClose} />}
      </DialogContent>
    </Dialog>
  )
}

/** The form, once the channel instances to pick from are there. */
function StrategyFormLoader({ fileId, strategy, onClose }: { fileId: string; strategy: Strategy | null; onClose: () => void }) {
  const { data, isLoading, error } = useDistributionChannels()
  if (isLoading) return <Skeleton className="h-64 w-full" />
  if (error) return <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
  return <StrategyForm fileId={fileId} strategy={strategy} channels={data?.distributionChannels ?? []} onClose={onClose} />
}

/** The drafts of a channel's params: a strategy's values when it is its channel, else the channel's defaults. */
function draftsFor(channel: Channel | null, strategy: Strategy | null): Record<string, Draft> {
  if (!channel) return {}
  if (!strategy || strategy.channel !== channel.instance) return initialParamDrafts(channel.fields)
  const params = (strategy.params ?? {}) as Record<string, unknown>
  const out: Record<string, Draft> = {}
  for (const f of channel.fields) out[f.key] = initialDraft(f, params[f.key] ?? f.default ?? null, { secretAsText: true })
  return out
}

function StrategyForm({
  fileId,
  strategy,
  channels,
  onClose,
}: {
  fileId: string
  strategy: Strategy | null
  channels: readonly Channel[]
  onClose: () => void
}) {
  const create = useCreateDistributionStrategy()
  const update = useUpdateDistributionStrategy()
  const pending = create.isPending || update.isPending
  // A new one: the only channel when there is one, one download, on, no end.
  const [channel, setChannel] = useState(strategy ? strategy.channel : channels.length === 1 ? channels[0].instance : "")
  const picked = channels.find((c) => c.instance === channel) ?? null
  const [drafts, setDrafts] = useState<Record<string, Draft>>(() => draftsFor(picked, strategy))
  const [paramErrors, setParamErrors] = useState<Record<string, string>>({})
  const [downloads, setDownloads] = useState(strategy ? String(strategy.availableDownloads) : "1")
  const [active, setActive] = useState(strategy ? strategy.active : true)
  const [until, setUntil] = useState(strategy?.activeUntil ? rfc3339ToLocalInput(strategy.activeUntil) : "")
  const [error, setError] = useState<string | null>(null)
  const downloadsWrong = downloadsProblem(downloads)
  const untilValue = until.trim() === "" ? null : localInputToRFC3339(until.trim())
  const untilWrong = until.trim() !== "" && untilValue === null ? "Not a date and time" : null
  // The strategy's instance, no longer one that distributes: listed so it shows, not picked again.
  const gone = strategy && strategy.channel !== "" && !channels.some((c) => c.instance === strategy.channel) ? strategy.channel : null
  const channelWrong = picked ? null : "Pick the channel instance that distributes the file"

  const pick = (instance: string) => {
    setChannel(instance)
    setDrafts(draftsFor(channels.find((c) => c.instance === instance) ?? null, strategy))
    setParamErrors({})
  }

  async function submit() {
    if (!picked || downloadsWrong || untilWrong || pending) return
    const { values, errors } = evaluateParams(picked.fields, drafts)
    setParamErrors(errors)
    if (Object.keys(errors).length > 0) return
    setError(null)
    const input = { channel: picked.instance, params: values, availableDownloads: Number(downloads.trim()), active, activeUntil: untilValue }
    try {
      if (strategy) await update.mutateAsync({ id: strategy.id, input })
      else await create.mutateAsync({ fileId, input })
      onClose()
    } catch (err) {
      setParamErrors(graphqlErrorProblems(err) ?? {})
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
        <DialogDescription>
          The channel instance that hands the file out, with its params, how many downloads it has left, whether it is on, and until when.
        </DialogDescription>
      </DialogHeader>
      <div className="flex flex-col gap-2">
        <Label htmlFor="strategy-channel">Channel</Label>
        {channels.length === 0 && !gone ? (
          <p className="rounded-md border border-dashed p-3 text-sm text-muted-foreground">
            No channel distributes files yet: a channel instance declares it when it registers.
          </p>
        ) : (
          <Select value={channel} onValueChange={(v) => pick(String(v ?? ""))} disabled={pending}>
            <SelectTrigger id="strategy-channel" className="w-full" aria-invalid={channel !== "" && !picked}>
              <SelectValue>
                {(v) =>
                  v ? (
                    <ChannelName instance={String(v)} channel={channels.find((c) => c.instance === v)} />
                  ) : (
                    <span className="text-muted-foreground">Pick a channel instance</span>
                  )
                }
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              {channels.map((c) => (
                <SelectItem key={c.instance} value={c.instance}>
                  <ChannelName instance={c.instance} channel={c} />
                  <span className="ml-auto pl-3 text-xs text-muted-foreground">{c.moduleName}</span>
                </SelectItem>
              ))}
              {gone && (
                <SelectItem value={gone} disabled>
                  {gone} <span className="text-xs text-muted-foreground">gone</span>
                </SelectItem>
              )}
            </SelectContent>
          </Select>
        )}
        {gone && channel === gone && <p className="text-xs text-amber-700 dark:text-amber-400">{gone} no longer distributes files: pick another.</p>}
      </div>
      {picked && picked.fields.length > 0 && (
        <ParamFields
          params={picked.fields}
          drafts={drafts}
          onChange={(key, d) => {
            setDrafts((prev) => ({ ...prev, [key]: d }))
            setParamErrors((prev) => {
              const next = { ...prev }
              delete next[key]
              return next
            })
          }}
          errors={paramErrors}
          idPrefix="strategy-param"
          disabled={pending}
        />
      )}
      <div className="flex flex-col gap-2">
        <Label htmlFor="strategy-downloads">Available downloads</Label>
        <Input
          id="strategy-downloads"
          type="number"
          inputMode="numeric"
          min={0}
          step={1}
          value={downloads}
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
        <Button type="submit" disabled={channelWrong !== null || downloadsWrong !== null || untilWrong !== null || pending}>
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
          <DialogDescription>
            {strategy?.channel ? `${strategy.channel} stops handing the file out by it; ` : ""}its downloads, switch and end go. The file stays.
          </DialogDescription>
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
