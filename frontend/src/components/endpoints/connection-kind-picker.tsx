import { useState } from "react"
import { ChevronRightIcon } from "lucide-react"
import { SettingRow } from "@/components/ui/settings-rows"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { cn } from "@/lib/utils"
import { ConnectionKindDiagram } from "./connection-kind-diagram"
import { KIND_FLOWS } from "./connection-kind-flows"
import { kindNames, kindNotes, type Kind } from "./endpoint-values"

// A connection's kind, as a settings row (the rest of its settings follow
// from it): a segmented switch of the kinds the channel carries, those that
// cannot be picked here disabled with the reason; under it one sentence on
// the picked kind and "How it works", which opens its flow, played, its steps
// lit in time with it: beside it where the row is wide enough, under it where
// not, the diagram at a size that does not grow past it. The endpoint form
// and a build's connection both use it (EndpointSettings).

export function ConnectionKindPicker({
  channel,
  value,
  onChange,
  disabled,
  error,
  usable: allowed,
  why,
  idPrefix = "endpoint",
}: {
  channel: Kind
  value: string
  onChange: (kind: string) => void
  disabled: boolean
  error?: string
  /** The kinds that may be picked; the channel's when absent. */
  usable?: readonly string[]
  /** Why a kind the channel carries cannot be picked (a build's target lacks it). */
  why?: (kind: string) => string | undefined
  idPrefix?: string
}) {
  const carried = kindNames(channel)
  // The channel's kinds, and the one picked when the channel no longer carries it.
  const options = value && !carried.includes(value) ? [value, ...carried] : carried
  const usable = carried.filter((k) => !allowed || allowed.includes(k))
  const reason = (k: string) =>
    !carried.includes(k) ? `The ${channel.name} channel no longer carries it` : usable.includes(k) ? undefined : (why?.(k) ?? "Not usable here")
  const id = `${idPrefix}-kind`
  const [explained, setExplained] = useState(false)
  const [step, setStep] = useState<number | null>(null)
  const flow = KIND_FLOWS[value]

  return (
    <SettingRow
      id={id}
      label="Kind"
      error={error}
      hint={
        flow && (
          <div className="@container/flow flex flex-col gap-2">
            <p className="text-xs text-muted-foreground">
              {flow.summary}{" "}
              <button
                type="button"
                className="inline-flex items-center gap-0.5 font-medium text-foreground/80 hover:text-foreground"
                aria-expanded={explained}
                aria-controls={`${id}-flow`}
                onClick={() => setExplained((on) => !on)}
              >
                How it works
                <ChevronRightIcon className={cn("size-3 transition-transform", explained && "rotate-90")} />
              </button>
            </p>
            {explained && (
              <div
                id={`${id}-flow`}
                className="flex flex-col gap-3 rounded-lg bg-muted/40 p-3 @2xl/flow:flex-row @2xl/flow:items-center @2xl/flow:gap-6 @2xl/flow:p-4"
              >
                <ConnectionKindDiagram
                  key={value}
                  flow={flow}
                  kind={value}
                  onStep={setStep}
                  className="max-w-sm @2xl/flow:w-[26rem] @2xl/flow:max-w-none @2xl/flow:shrink-0"
                />
                <ol className="flex min-w-0 list-decimal flex-col gap-1 pl-4 text-xs text-muted-foreground">
                  {flow.steps.map((s, i) => (
                    <li key={s} className={cn("transition-colors", i === step && "text-foreground")}>
                      {s}
                    </li>
                  ))}
                </ol>
              </div>
            )}
          </div>
        )
      }
    >
      <Tabs
        value={value}
        onValueChange={(v) => {
          const next = String(v)
          if (next !== value) onChange(next)
        }}
        className="gap-0 self-start"
      >
        <TabsList id={id} aria-label="Kind" className="h-auto flex-wrap gap-0.5">
          {options.map((k) => {
            const off = reason(k) !== undefined
            return (
              <TabsTrigger
                key={k}
                value={k}
                disabled={disabled || off}
                title={reason(k) ?? kindNotes[k] ?? k}
                className={cn("h-7", off && "opacity-40")}
              >
                {k}
              </TabsTrigger>
            )
          })}
        </TabsList>
      </Tabs>
    </SettingRow>
  )
}
