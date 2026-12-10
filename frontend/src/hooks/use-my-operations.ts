import { useMemo } from "react"
import { useAgentKeyOperations } from "@/graphql/hooks/agent-keys"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import type { ScopeOperation } from "@/lib/agent-scope"
import { useAuthStore } from "@/stores/auth"

/** The caller's operations, each with the caller's role in it. */
export function useMyOperations(search: string) {
  const me = useAuthStore((s) => s.user?.userId)
  const query = useAgentKeyOperations(search)
  const nodes = useConnectionNodes(query.data, (p) => p.operations)
  const operations = useMemo<ScopeOperation[]>(
    () =>
      nodes.map((op) => ({
        id: op.id,
        name: op.name,
        role: op.members.find((m) => m.user.id === me)?.role ?? "VIEWER",
      })),
    [nodes, me],
  )
  const total = query.data?.pages[0]?.operations.totalCount ?? 0
  return { ...query, operations, total }
}
