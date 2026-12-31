import { forwardRef } from "react"

import "./wiki-chips.css"
import { ServerIcon } from "lucide-react"
import { MachineIcon } from "@/components/findings/machine-icon"
import { osLabel } from "@/components/minion-sessions/os-icon"
import { useMachine } from "@/graphql/hooks/machines"
import { useMachineStore } from "@/stores/machines"
import { useInViewport } from "@/hooks/use-in-viewport"
import { isForbiddenError } from "@/lib/graphql-client"
import { cn } from "@/lib/utils"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"

interface WikiMachineChipViewProps {
  id: string
  machine?: MachineFieldsFragment | null
  isLoading?: boolean
  error?: unknown
  selected?: boolean
}

/**
 * Presentation-only machine chip. Same visual language as the credential / hash
 * chips (see wiki-chips.css) but with a slate "infrastructure" accent and the
 * machine's own glyph (emoji / lucide icon / OS-derived Tux/Windows/Server) in
 * place of the credential's key. Always click-to-open: clicking opens the
 * machine dialog (the app's machine detail + edit surface), seeded from the
 * live node so interfaces / routes / logins are already present.
 *
 * The machine record is fetched live via `useMachine` — the node persists only
 * `machineId`, so renames and topology edits flow through without rewriting the
 * document. Sibling of WikiHashChipView.
 */
export const WikiMachineChipView = forwardRef<HTMLElement, WikiMachineChipViewProps>(
  function WikiMachineChipView({ id, machine, isLoading, error, selected }, ref) {
    const openMachine = useMachineStore((s) => s.openEditDialog)

    if (!id) {
      return (
        <BrokenSpan
          ref={ref}
          selected={selected}
          title="This machine reference is missing an id"
          label="Broken reference"
        />
      )
    }

    if (isLoading && !machine) {
      return (
        <span
          ref={ref as React.Ref<HTMLSpanElement>}
          className={cn(
            "wiki-machine-chip wiki-machine-chip--loading",
            selected && "is-selected",
          )}
        >
          <ServerIcon className="size-3.5" />
          <span className="wiki-machine-chip__skel" aria-hidden />
        </span>
      )
    }

    if (error || !machine) {
      const forbidden = isForbiddenError(error)
      return (
        <BrokenSpan
          ref={ref}
          selected={selected}
          title={
            forbidden
              ? "You don't have access to this machine in its operation"
              : "Machine not found — it may have been deleted"
          }
          label={forbidden ? "No access" : "Machine deleted"}
        />
      )
    }

    const label = machine.hostname || "Unnamed machine"
    // Hover is the only place the chip can say anything beyond the name, so
    // it carries both lines when both exist: what the machine is, then what
    // it runs.
    const title = [label, machine.machineKey, machine.description, osLabel(machine.os)]
      .filter(Boolean)
      .join("\n")

    return (
      <button
        ref={ref as React.Ref<HTMLButtonElement>}
        type="button"
        onClick={(e) => {
          e.preventDefault()
          openMachine(machine)
        }}
        className={cn("wiki-machine-chip", selected && "is-selected")}
        title={title}
      >
        <MachineIcon
          emoji={machine.emoji}
          icon={machine.icon}
          color={machine.color}
          os={machine.os}
          size={14}
          className="wiki-machine-chip__icon"
        />
        <span className="wiki-machine-chip__name">{label}</span>
      </button>
    )
  },
)

const BrokenSpan = forwardRef<
  HTMLElement,
  { selected?: boolean; title: string; label: string }
>(function BrokenSpan({ selected, title, label }, ref) {
  return (
    <span
      ref={ref as React.Ref<HTMLSpanElement>}
      className={cn(
        "wiki-machine-chip wiki-machine-chip--missing",
        selected && "is-selected",
      )}
      title={title}
    >
      <ServerIcon className="size-3.5" />
      <span className="wiki-machine-chip__name">{label}</span>
    </span>
  )
})

interface WikiMachineChipByIdProps {
  id: string
  gateOnViewport?: boolean
  selected?: boolean
}

/**
 * Id-driven wrapper that fetches the machine via useMachine and renders the
 * view. Used by the editor NodeView with `gateOnViewport` so a long document
 * with many inline chips doesn't fan out one request per chip on mount.
 * Mirrors WikiHashChipById.
 */
export function WikiMachineChipById({
  id,
  gateOnViewport = false,
  selected,
}: WikiMachineChipByIdProps) {
  const { ref, isVisible } = useInViewport<HTMLElement>()
  const effectivelyVisible = gateOnViewport ? isVisible : true
  const { data, isLoading, error } = useMachine(id, {
    enabled: effectivelyVisible,
  })
  const machine = data?.machine
  const showLoading =
    (isLoading && !machine) || (gateOnViewport && !isVisible && !machine)

  return (
    <WikiMachineChipView
      ref={ref}
      id={id}
      machine={machine}
      isLoading={showLoading}
      error={error}
      selected={selected}
    />
  )
}
