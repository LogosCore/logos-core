// What an agent key may reach and do, as the agent form shows it: the
// commands it can be limited to, the role it gets in each operation, and
// what keeps a choice from saving.
//
// Pure, so the form stays a rendering concern and this is what gets tested.

import type { OperationRole } from "@/graphql/gql/graphql"

export type CommandsMode = "none" | "ask" | "run"

export interface AgentScopeValues {
  /** null: every operation the owner is a member of, now and later. */
  operationScopes: string[] | null
  maxRole: OperationRole
  allowWrites: boolean
  commandsMode: CommandsMode
  /** null: any command. Saved as [], which the server reads the same way. */
  commands: string[] | null
  /**
   * Without asking: tunnels and delegates. Asking first: delegates alone, as
   * a tunnel opens its port as it is queued and cannot wait for approval.
   */
  allowTunnels: boolean
}

// Core's tunnel and delegate actions (protocol.TunnelActions,
// DelegateActions): what a command opens rather than runs.
const TUNNEL_ACTIONS = ["tunnel", "reverse_tunnel"]
const DELEGATE_ACTIONS = ["delegate", "reverse_delegate"]

export type CommandOpens = "tunnel" | "delegate" | null

export function commandOpens(action: string | null | undefined): CommandOpens {
  if (action && TUNNEL_ACTIONS.includes(action)) return "tunnel"
  if (action && DELEGATE_ACTIONS.includes(action)) return "delegate"
  return null
}

/**
 * Whether a key of these settings can give a command that opens this: what
 * the server decides (mayGive, the resolver's QueueMinionTask).
 */
export function mayOpen(opens: CommandOpens, mode: CommandsMode, allowTunnels: boolean): boolean {
  if (opens === null) return true
  if (!allowTunnels || mode === "none") return false
  return opens === "delegate" || mode === "run"
}

export interface CatalogCommand {
  id: string
  label: string
  description: string
  opens: CommandOpens
  /** Kept for old builds; no new build picks it. */
  legacy: boolean
  /** The factory runs it itself (a factory command), not the minion. */
  byFactory: boolean
}

export interface CatalogGroup {
  /** The factory kind ("bob"), or "core" for core's own commands. */
  name: string
  commands: CatalogCommand[]
}

interface KindCommand {
  id: string
  label: string
  description?: string | null
  action?: string | null
  legacy?: boolean | null
}

interface KindSchema {
  commands: KindCommand[]
  factoryCommands: { id: string; label: string; description?: string | null }[]
}

export interface FactoryKindInput {
  moduleName: string
  schema: KindSchema
  instances: { schema: KindSchema }[]
}

// Core's own commands (models.CoreCommands): every session has them, and a
// key's list holds them by id as any other.
const CORE_COMMANDS: CatalogCommand[] = [
  { id: "help", label: "Help", description: "What the session's commands are and take" },
  { id: "connect", label: "Connect", description: "Open the session's persistent connection" },
  { id: "disconnect", label: "Disconnect", description: "Close the session's persistent connection" },
  { id: "max_tasks", label: "Max tasks", description: "How many tasks the minion runs at once" },
  { id: "rehello", label: "Rehello", description: "Ask the minion for its host and process again" },
].map((c) => ({ ...c, opens: null, legacy: false, byFactory: false }))

/**
 * Every command a key can be limited to, by factory kind (the kind's current
 * schema, and what its registered instances declare), core's own last. A key
 * lists commands by id alone: the same id in two kinds is one choice.
 */
export function commandCatalog(kinds: FactoryKindInput[]): CatalogGroup[] {
  const groups: CatalogGroup[] = []
  for (const kind of [...kinds].sort((a, b) => a.moduleName.localeCompare(b.moduleName))) {
    const byId = new Map<string, CatalogCommand>()
    for (const schema of [kind.schema, ...kind.instances.map((i) => i.schema)]) {
      for (const c of schema.commands) {
        if (byId.has(c.id)) continue
        byId.set(c.id, {
          id: c.id,
          label: c.label || c.id,
          description: c.description ?? "",
          opens: commandOpens(c.action),
          legacy: !!c.legacy,
          byFactory: false,
        })
      }
      for (const c of schema.factoryCommands) {
        if (byId.has(c.id)) continue
        byId.set(c.id, {
          id: c.id,
          label: c.label || c.id,
          description: c.description ?? "",
          opens: null,
          legacy: false,
          byFactory: true,
        })
      }
    }
    const commands = [...byId.values()].filter((c) => !CORE_COMMANDS.some((core) => core.id === c.id))
    if (commands.length > 0) groups.push({ name: kind.moduleName, commands })
  }
  groups.push({ name: "core", commands: CORE_COMMANDS })
  return groups
}

/** A command id no group of the catalog has: saved before, gone since. */
export function unknownCommands(ids: string[], catalog: CatalogGroup[]): string[] {
  const known = new Set(catalog.flatMap((g) => g.commands.map((c) => c.id)))
  return ids.filter((id) => !known.has(id))
}

/** Matches a command against a search: its id, label or description. */
export function commandMatches(c: CatalogCommand, search: string): boolean {
  const q = search.trim().toLowerCase()
  if (!q) return true
  return [c.id, c.label, c.description].some((s) => s.toLowerCase().includes(q))
}

const ROLE_RANK: Record<OperationRole, number> = { VIEWER: 1, OPERATOR: 2, ADMIN: 3 }

/**
 * The agent's role in an operation: the lower of the owner's and the key's
 * cap. Never admin: a key's cap is viewer or operator.
 */
export function effectiveRole(mine: OperationRole, cap: OperationRole): OperationRole {
  return ROLE_RANK[mine] <= ROLE_RANK[cap] ? mine : cap
}

export interface ScopeOperation {
  id: string
  name: string
  /** The owner's role in it. */
  role: OperationRole
}

/** Why the form cannot save as it is, or null. */
export function scopeProblem(v: AgentScopeValues, name: string): string | null {
  if (!name.trim()) return "Name the agent."
  // The server reads an empty list as "every operation" and "any command":
  // a choice of "only these" with none picked would save as the widest.
  if (v.operationScopes !== null && v.operationScopes.length === 0) return "Pick at least one operation, or every operation."
  if (v.commandsMode !== "none" && v.commands !== null && v.commands.length === 0)
    return "Pick at least one command, or any command."
  return null
}
