import { useMemo, useState } from "react"
import { LoaderIcon, XIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { useFactoryKinds } from "@/graphql/hooks/builds"
import {
  commandCatalog,
  commandMatches,
  mayOpen,
  unknownCommands,
  type CatalogCommand,
  type CommandsMode,
} from "@/lib/agent-scope"
import { Choice } from "./agent-form-parts"

/**
 * Which commands the agent may give: any, or only the ones picked from what
 * the factories' minions can do (each factory kind's commands, and core's
 * own), searched by id, label or description. A key holds ids alone, so the
 * same id in two kinds is one choice. A tunnel's or a delegate's is offered
 * only when the key may open one; ids saved that no factory declares any
 * more are shown, to be removed.
 */
export function AgentCommandsField({
  value,
  onChange,
  mode,
  allowTunnels,
}: {
  /** null: any command. */
  value: string[] | null
  onChange: (next: string[] | null) => void
  mode: CommandsMode
  allowTunnels: boolean
}) {
  const kinds = useFactoryKinds()
  const catalog = useMemo(() => commandCatalog(kinds.data?.factoryKinds ?? []), [kinds.data])
  const [search, setSearch] = useState("")
  const picked = useMemo(() => new Set(value ?? []), [value])
  const gone = value && kinds.data ? unknownCommands(value, catalog) : []

  function toggle(id: string, on: boolean) {
    const next = new Set(picked)
    if (on) next.add(id)
    else next.delete(id)
    onChange([...next])
  }

  const groups = catalog
    .map((g) => ({ ...g, commands: g.commands.filter((c) => commandMatches(c, search)) }))
    .filter((g) => g.commands.length > 0)

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap gap-x-4 gap-y-1.5">
        <Choice name="agent-commands" checked={value === null} onSelect={() => onChange(null)}>
          Any command
        </Choice>
        <Choice name="agent-commands" checked={value !== null} onSelect={() => value === null && onChange([])}>
          Only these{value && value.length > 0 ? ` (${value.length})` : ""}
        </Choice>
      </div>

      {value !== null && (
        <div className="space-y-2 rounded-md border p-2">
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search commands"
            className="h-7 text-xs"
          />
          <div className="max-h-72 space-y-2 overflow-y-auto">
            {kinds.isLoading && (
              <div className="flex justify-center py-3">
                <LoaderIcon className="size-3.5 animate-spin text-muted-foreground" />
              </div>
            )}
            {groups.map((g) => (
              <div key={g.name}>
                <div className="px-1.5 pb-0.5 text-xs font-medium text-muted-foreground">
                  {g.name === "core" ? "Core's own" : g.name}
                </div>
                {g.commands.map((c) => (
                  <CommandRow
                    key={`${g.name}:${c.id}`}
                    command={c}
                    checked={picked.has(c.id)}
                    allowed={mayOpen(c.opens, mode, allowTunnels)}
                    onToggle={(on) => toggle(c.id, on)}
                  />
                ))}
              </div>
            ))}
            {!kinds.isLoading && groups.length === 0 && (
              <p className="py-3 text-center text-sm text-muted-foreground">No command matches.</p>
            )}
          </div>
          {gone.length > 0 && (
            <div className="flex flex-wrap items-center gap-1.5 border-t pt-2">
              <span className="text-xs text-muted-foreground">No factory declares these now:</span>
              {gone.map((id) => (
                <Badge key={id} variant="destructive" className="gap-1 font-mono font-normal">
                  {id}
                  <button type="button" aria-label={`Remove ${id}`} onClick={() => toggle(id, false)}>
                    <XIcon className="size-3" />
                  </button>
                </Badge>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

const OPENS_WORD = { tunnel: "tunnel", delegate: "delegate" } as const

function CommandRow({
  command: c,
  checked,
  allowed,
  onToggle,
}: {
  command: CatalogCommand
  checked: boolean
  /** The key's settings let it give this (a tunnel's or a delegate's may not). */
  allowed: boolean
  onToggle: (on: boolean) => void
}) {
  // One it may not give stays uncheckable, unless it is checked already:
  // then it can be taken off.
  const disabled = !allowed && !checked
  return (
    <label
      className={`flex items-start gap-2 rounded-md px-1.5 py-1 text-sm ${
        disabled ? "cursor-not-allowed opacity-50" : "cursor-pointer hover:bg-accent/50"
      }`}
      title={
        !allowed && c.opens
          ? c.opens === "tunnel"
            ? "A tunnel needs tunnels allowed and commands without asking"
            : "A delegate needs tunnels allowed"
          : undefined
      }
    >
      <Checkbox className="mt-0.5" checked={checked} disabled={disabled} onCheckedChange={(on) => onToggle(on)} />
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-baseline gap-x-1.5">
          <span className="font-medium">{c.label}</span>
          {c.label !== c.id && <span className="font-mono text-xs text-muted-foreground">{c.id}</span>}
          {c.opens && (
            <Badge variant="outline" className="h-4 px-1 text-[10px] font-normal">
              {OPENS_WORD[c.opens]}
            </Badge>
          )}
          {c.byFactory && (
            <Badge variant="outline" className="h-4 px-1 text-[10px] font-normal">
              factory
            </Badge>
          )}
          {c.legacy && (
            <Badge variant="outline" className="h-4 px-1 text-[10px] font-normal">
              legacy
            </Badge>
          )}
        </div>
        {c.description && <p className="truncate text-xs text-muted-foreground">{c.description}</p>}
      </div>
    </label>
  )
}
