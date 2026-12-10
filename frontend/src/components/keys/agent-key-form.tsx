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
import { AgentCommandsField } from "@/components/agents/agent-commands-field"
import { AgentOperationsField } from "@/components/agents/agent-operations-field"
import type { OperationRole } from "@/graphql/gql/graphql"
import { scopeProblem, type AgentScopeValues, type CommandsMode } from "@/lib/agent-scope"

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
  // Its commands may open tunnels and delegates; asking first, delegates
  // alone (a tunnel opens its port as it is queued and cannot wait).
  allowTunnels: boolean
  // The only command ids the key may give; empty: any.
  commands: string[]
}

// What the agent may do with sessions' minions: the key's allowCommands and
// approveCommands as one choice.
const COMMAND_MODES: { value: CommandsMode; label: string; hint: string }[] = [
  { value: "none", label: "No commands", hint: "It reads results and runs nothing." },
  { value: "ask", label: "Commands, ask first", hint: "Each waits up to 30 minutes for an operator's approval." },
  { value: "run", label: "Commands, without asking", hint: "Each goes to the minion at its next check-in." },
]

// ADMIN is absent by design: agent keys work inside an operation, they do not
// administer one. The server rejects it too.
const MAX_ROLE_OPTIONS: { value: OperationRole; label: string }[] = [
  { value: "VIEWER", label: "Viewer" },
  { value: "OPERATOR", label: "Operator" },
]

interface AgentKeyFormProps {
  initial?: Partial<AgentKeyFormValues>
  /** The key's operations as saved, with their names. */
  savedOperations?: { id: string; name: string }[]
  submitLabel: string
  pending?: boolean
  onSubmit: (values: AgentKeyFormValues) => void
  onCancel: () => void
}

export function AgentKeyForm({ initial, savedOperations = [], submitLabel, pending, onSubmit, onCancel }: AgentKeyFormProps) {
  const [name, setName] = useState(initial?.name ?? "")
  const [v, setV] = useState<AgentScopeValues>(() => ({
    operationScopes: initial?.operationScopes ?? null,
    maxRole: initial?.maxRole ?? "VIEWER",
    allowWrites: initial?.allowWrites ?? false,
    commandsMode: !initial?.allowCommands ? "none" : initial.approveCommands ? "ask" : "run",
    commands: initial?.commands && initial.commands.length > 0 ? initial.commands : null,
    allowTunnels: initial?.allowTunnels ?? false,
  }))
  const set = (patch: Partial<AgentScopeValues>) => setV((prev) => ({ ...prev, ...patch }))

  // An empty "only these" would save as the widest choice: the server reads
  // an empty list as every operation, or any command.
  const problem = scopeProblem(v, name)
  const viewer = v.maxRole === "VIEWER"

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault()
        if (problem || pending) return
        onSubmit({
          name: name.trim(),
          operationScopes: v.operationScopes,
          maxRole: v.maxRole,
          allowWrites: v.allowWrites,
          allowCommands: v.commandsMode !== "none",
          approveCommands: v.commandsMode === "ask",
          allowTunnels: v.commandsMode !== "none" && v.allowTunnels,
          // [] is "any command" to the server, as null is here.
          commands: v.commands ?? [],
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
      </div>

      <div className="space-y-1.5">
        <Label>Operations</Label>
        <AgentOperationsField
          value={v.operationScopes}
          onChange={(operationScopes) => set({ operationScopes })}
          maxRole={v.maxRole}
          saved={savedOperations}
        />
      </div>

      <div className="space-y-1.5">
        <Label htmlFor="agent-key-role">Maximum role</Label>
        <Select value={v.maxRole} onValueChange={(val) => set({ maxRole: val as OperationRole })}>
          <SelectTrigger id="agent-key-role">
            <SelectValue />
          </SelectTrigger>
          <SelectContent className="w-auto min-w-(--anchor-width)">
            {MAX_ROLE_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <p className="text-xs text-muted-foreground">The agent gets the lower of this and your own role.</p>
      </div>

      <div className="flex items-start justify-between gap-4 rounded-md border p-3">
        <div className="space-y-0.5">
          <Label htmlFor="agent-key-writes" className="text-sm">
            Allow writes
          </Label>
          <p className="text-xs text-muted-foreground">
            {viewer && v.allowWrites
              ? "A viewer cannot write: raise the role to operator."
              : "Wiki pages, tasks, hosts and findings."}
          </p>
        </div>
        <Switch id="agent-key-writes" checked={v.allowWrites} onCheckedChange={(allowWrites) => set({ allowWrites })} />
      </div>

      <div className="space-y-3 rounded-md border p-3">
        <div className="space-y-1.5">
          <Label htmlFor="agent-key-commands" className="text-sm">
            Commands
          </Label>
          <Select value={v.commandsMode} onValueChange={(val) => set({ commandsMode: val as CommandsMode })}>
            <SelectTrigger id="agent-key-commands">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="w-auto min-w-(--anchor-width)">
              {COMMAND_MODES.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-xs text-muted-foreground">
            {viewer && v.commandsMode !== "none"
              ? "A viewer cannot give commands: raise the role to operator."
              : COMMAND_MODES.find((o) => o.value === v.commandsMode)?.hint}
          </p>
        </div>
        {v.commandsMode !== "none" && (
          <AgentCommandsField
            value={v.commands}
            onChange={(commands) => set({ commands })}
            mode={v.commandsMode}
            allowTunnels={v.allowTunnels}
          />
        )}
        {v.commandsMode !== "none" && (
          <div className="flex items-start justify-between gap-4 border-t pt-3">
            <div className="space-y-0.5">
              <Label htmlFor="agent-key-tunnels" className="text-xs">
                {v.commandsMode === "run" ? "Allow tunnels" : "Allow delegates"}
              </Label>
              <p className="text-xs text-muted-foreground">
                {v.commandsMode === "run"
                  ? "Proxies, forwards and delegates into the targets' networks."
                  : "Each waits for approval; tunnels need commands without asking."}
              </p>
            </div>
            <Switch
              id="agent-key-tunnels"
              checked={v.allowTunnels}
              onCheckedChange={(allowTunnels) => set({ allowTunnels })}
            />
          </div>
        )}
      </div>

      {/* At the point of decision: what an agent may read is what leaves the
          platform, and scope is the only control over it. */}
      <div className="flex items-start gap-2 rounded-md border border-yellow-500/40 bg-yellow-500/5 p-3 text-xs">
        <ShieldAlertIcon className="mt-0.5 size-4 shrink-0 text-yellow-700 dark:text-yellow-400" />
        <p className="text-muted-foreground">Credential secrets and hashes reach the agent, and your model provider.</p>
      </div>

      <div className="flex items-center justify-end gap-2">
        {problem && name.trim() && <p className="mr-auto text-xs text-destructive">{problem}</p>}
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" disabled={!!problem || pending}>
          {pending ? "Working…" : submitLabel}
        </Button>
      </div>
    </form>
  )
}
