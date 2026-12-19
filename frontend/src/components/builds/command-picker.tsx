import type { ReactNode } from "react"
import { SettingsSection } from "@/components/ui/settings-rows"
import { TransferList, type TransferItem } from "@/components/ui/transfer-list"
import { usedBy, withoutUsersOf, type Command } from "@/components/builds/build-values"
import { commandKindsNote } from "@/components/minion-sessions/command-kinds"

/**
 * The build form's commands: what the minion will be able to do, and nothing
 * else. The target's commands to pick from, and the ones picked, in two lists
 * in the factory's order. A new build starts with the target's default and
 * required ones picked; the required ones cannot be taken out. Picking a
 * composite command picks what it uses (the form's pickedCommands), and
 * taking one of those out takes out the composites picked that use it
 * (withoutUsersOf). onChange gets the picks as they are then: the form keeps
 * them to the target's.
 */
export function CommandPicker({
  id,
  title,
  commands,
  picked,
  defaults,
  targetId,
  commandLoader,
  onChange,
  error,
  disabled,
  children,
}: {
  /** The section's id: its anchor. */
  id: string
  title: string
  /** The target's commands, in the factory's order. */
  commands: readonly Command[]
  picked: readonly string[]
  /** What a new build of the target starts with. */
  defaults: readonly string[]
  /** Current target id, used with commandLoader to mark static-only commands. */
  targetId?: string
  /** Whether the runtime command loader is enabled on this build. */
  commandLoader?: boolean
  onChange: (picked: string[]) => void
  error?: string
  disabled: boolean
  /** More of the section, under the lists: how the commands run (tasks at once). */
  children?: ReactNode
}) {
  const users = usedBy(commands, picked)
  const items = commands.map((c): TransferItem => {
    const by = users.get(c.id)
    const staticOnly = Boolean(
      commandLoader && targetId && !c.required && !(c.dynamicAddTargets ?? []).includes(targetId),
    )
    return {
      id: c.id,
      label: c.label,
      hint: staticOnly ? `${c.id} · static` : c.id,
      description: [
        c.description,
        compositeNote(c),
        staticOnly ? "Static only: cannot be loaded dynamically after the minion is built." : "",
        c.params.length > 0 ? `Takes ${c.params.map((f) => f.key).join(", ")}.` : "",
        // Where it works, when not over every kind: a minion on another is
        // switched first.
        commandKindsNote(c.kinds)?.text.concat(".") ?? "",
        by ? `Used by ${by.join(", ")}: taking it out takes ${by.length === 1 ? "it" : "them"} out too.` : "",
      ]
        .filter(Boolean)
        .join("\n"),
      locked: c.required,
    }
  })
  return (
    <SettingsSection id={id} title={title}>
      <div className="flex flex-col gap-3 py-3">
        <p className="text-sm text-muted-foreground">
          {commands.length === 0
            ? "This target has no commands."
            : "The minion can do the selected commands and nothing else. The locked ones are built into every minion of the target. Selecting a composite command selects what it uses; taking one of those out takes the composite out too."}
        </p>
        {commands.length > 0 && (
          <TransferList
            items={items}
            selected={picked}
            onChange={(next) => onChange(withoutUsersOf(commands, picked, next))}
            defaults={defaults}
            titles={{ available: "Available", selected: "Selected" }}
            lockedNote="Built into every minion of the target"
            searchPlaceholder="Search commands…"
            empty={{ available: "Every command is selected.", selected: "No commands selected." }}
            invalid={!!error}
            disabled={disabled}
          />
        )}
        {error && <p className="text-sm text-destructive">{error}</p>}
      </div>
      {children}
    </SettingsSection>
  )
}

/** What a composite command does, in its tooltip: what it uses, and whether it builds anything itself. */
function compositeNote(c: Command): string {
  if (!c.composite) return ""
  const uses = c.uses.join(", ")
  return c.op === 0
    ? `Composite, with no op of its own: its factory's code runs ${uses} as its subtasks. It builds nothing: a session has it once its build has ${uses}.`
    : `Composite: its factory's code runs ${uses} as its subtasks, around its own op.`
}
