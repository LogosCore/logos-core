import { useState } from "react"
import { ShieldAlertIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
// Generic despite its location — its null-means-"all my operations" contract
// is exactly the agent key's empty-scopes semantics, so it is reused rather
// than reimplemented.
import { OperationMultiSelect } from "@/components/findings/operation-multi-select"
import type { OperationRole } from "@/graphql/gql/graphql"
import { parseCommandIds } from "@/lib/agent-rows"

export interface AgentKeyFormValues {
  name: string
  // null ⇒ every operation the owner belongs to. Mirrors the server, where an
  // empty operation_scopes list means the same thing.
  operationScopes: string[] | null
  maxRole: OperationRole
  allowWrites: boolean
  allowCommands: boolean
  // Each command it gives waits for an operator's approval.
  approveCommands: boolean
  // Its commands may open tunnels: proxies, forwards, a VPN, desktops.
  allowTunnels: boolean
  // The only command ids the key may give; empty: any.
  commands: string[]
}

type CommandsMode = "none" | "ask" | "run"

// What the agent may do with sessions' minions: the key's allowCommands and
// approveCommands as one choice.
const COMMAND_MODES: { value: CommandsMode; label: string; hint: string }[] = [
  { value: "none", label: "No commands", hint: "It reads the results, and runs nothing" },
  {
    value: "ask",
    label: "Commands, ask first",
    hint: "Each command waits in the session's console until an operator approves it; not approved within 30 minutes, it is cancelled",
  },
  { value: "run", label: "Commands, without asking", hint: "Each command goes to the minion at its next check-in" },
]

// ADMIN is absent by design: agent keys work inside an operation, they do not
// administer one. The server rejects it too — this just keeps the UI from
// offering something that would fail.
const MAX_ROLE_OPTIONS: { value: OperationRole; label: string; hint: string }[] = [
  { value: "VIEWER", label: "Viewer", hint: "Read only, whatever you can read" },
  { value: "OPERATOR", label: "Operator", hint: "Can change things you can change" },
]

interface AgentKeyFormProps {
  initial?: Partial<AgentKeyFormValues>
  submitLabel: string
  pending?: boolean
  onSubmit: (values: AgentKeyFormValues) => void
  onCancel: () => void
}

export function AgentKeyForm({
  initial,
  submitLabel,
  pending,
  onSubmit,
  onCancel,
}: AgentKeyFormProps) {
  const [name, setName] = useState(initial?.name ?? "")
  const [operationScopes, setOperationScopes] = useState<string[] | null>(
    initial?.operationScopes ?? null,
  )
  const [maxRole, setMaxRole] = useState<OperationRole>(initial?.maxRole ?? "VIEWER")
  const [allowWrites, setAllowWrites] = useState(initial?.allowWrites ?? false)
  const [mode, setMode] = useState<CommandsMode>(
    !initial?.allowCommands ? "none" : initial.approveCommands ? "ask" : "run",
  )
  const allowCommands = mode !== "none"
  const [allowTunnels, setAllowTunnels] = useState(initial?.allowTunnels ?? false)
  const [commandsText, setCommandsText] = useState((initial?.commands ?? []).join(", "))

  const trimmedName = name.trim()
  const canSubmit = trimmedName.length > 0 && !pending

  // Writes are meaningless at viewer level — the operation role would refuse
  // them anyway. Surfacing that here stops an operator building a key that
  // silently cannot do what they configured.
  const writesInert = maxRole === "VIEWER" && allowWrites
  const commandsInert = maxRole === "VIEWER" && allowCommands

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault()
        if (!canSubmit) return
        onSubmit({
          name: trimmedName,
          operationScopes,
          maxRole,
          allowWrites,
          allowCommands,
          approveCommands: mode === "ask",
          // A tunnel opens its port as it is queued: never with asking first.
          allowTunnels: mode === "run" && allowTunnels,
          commands: parseCommandIds(commandsText),
        })
      }}
    >
      <div className="space-y-1.5">
        <Label htmlFor="agent-key-name">Name</Label>
        <Input
          id="agent-key-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Claude — Operation Nightfall"
          maxLength={80}
          autoFocus
        />
        <p className="text-xs text-muted-foreground">
          Shown wherever this agent is attributed — the timeline, the activity
          rail.
        </p>
      </div>

      <div className="space-y-1.5">
        <Label>Operations</Label>
        <OperationMultiSelect value={operationScopes} onChange={setOperationScopes} />
        <p className="text-xs text-muted-foreground">
          Leave as all operations to track your membership automatically. Naming
          operations narrows the key — it never grants access you don&apos;t
          already have. The shared Public wiki stays reachable either way; it
          isn&apos;t one of your operations.
        </p>
      </div>

      <div className="space-y-1.5">
        <Label htmlFor="agent-key-role">Maximum role</Label>
        <Select
          value={maxRole}
          onValueChange={(val) => setMaxRole(val as OperationRole)}
        >
          <SelectTrigger id="agent-key-role">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {MAX_ROLE_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <p className="text-xs text-muted-foreground">
          {MAX_ROLE_OPTIONS.find((o) => o.value === maxRole)?.hint}. This is a
          ceiling: the agent gets the lower of this and your own role in each
          operation, even if you are an admin.
        </p>
      </div>

      <div className="flex items-start justify-between gap-4 rounded-md border p-3">
        <div className="space-y-0.5">
          <Label htmlFor="agent-key-writes" className="text-sm">
            Allow writes
          </Label>
          <p className="text-xs text-muted-foreground">
            Lets the agent create and edit wiki pages, tasks, hosts and
            findings. Off means it can only look.
          </p>
          {writesInert && (
            <p className="text-xs text-yellow-700 dark:text-yellow-400">
              A viewer-capped key cannot write. Raise the maximum role to
              operator for this to take effect.
            </p>
          )}
        </div>
        <Switch
          id="agent-key-writes"
          checked={allowWrites}
          onCheckedChange={setAllowWrites}
        />
      </div>

      <div className="space-y-3 rounded-md border p-3">
        <div className="space-y-1.5">
          <Label htmlFor="agent-key-commands" className="text-sm">
            Commands
          </Label>
          <Select value={mode} onValueChange={(val) => setMode(val as CommandsMode)}>
            <SelectTrigger id="agent-key-commands">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {COMMAND_MODES.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-xs text-muted-foreground">
            {COMMAND_MODES.find((o) => o.value === mode)?.hint}. Commands run code
            on the targets, shown as the agent&apos;s, via you.
          </p>
          {commandsInert && (
            <p className="text-xs text-muted-foreground">
              A viewer-capped key cannot give commands. Raise the maximum role to
              operator for this to take effect.
            </p>
          )}
        </div>
        {allowCommands && (
          <div className="space-y-1.5">
            <Label htmlFor="agent-key-command-ids" className="text-xs">
              Only these commands
            </Label>
            <Input
              id="agent-key-command-ids"
              value={commandsText}
              onChange={(e) => setCommandsText(e.target.value)}
              placeholder="Any command"
              className="font-mono text-xs"
            />
            <p className="text-xs text-muted-foreground">
              Command ids, as a session&apos;s console names them (list_processes,
              screenshot): the agent gives those alone.
            </p>
          </div>
        )}
        {mode === "run" && (
          <div className="flex items-start justify-between gap-4 border-t pt-3">
            <div className="space-y-0.5">
              <Label htmlFor="agent-key-tunnels" className="text-xs">
                Allow tunnels
              </Label>
              <p className="text-xs text-muted-foreground">
                Lets the agent open proxies and port forwards (and the session&apos;s
                other tunnels and delegates): a path into the target&apos;s network
                for its own tools, not one command&apos;s run.
              </p>
            </div>
            <Switch id="agent-key-tunnels" checked={allowTunnels} onCheckedChange={setAllowTunnels} />
          </div>
        )}
      </div>

      {/* At the point of decision, not in a collapsed panel elsewhere. What an
          agent may read is what leaves the platform, and scope is the only
          control over it — an operator setting that scope is the one person who
          can weigh it, and only while they are setting it. */}
      <div className="flex items-start gap-2 rounded-md border border-yellow-500/40 bg-yellow-500/5 p-3 text-xs">
        <ShieldAlertIcon className="mt-0.5 size-4 shrink-0 text-yellow-700 dark:text-yellow-400" />
        <p className="text-muted-foreground">
          Credentials and hashes are returned to the agent in full, including
          secret material. That material leaves this platform and reaches your
          model provider. Narrow the operations, or cap the key at viewer, if
          that is not what you want.
        </p>
      </div>

      <div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" disabled={!canSubmit}>
          {pending ? "Working…" : submitLabel}
        </Button>
      </div>
    </form>
  )
}
