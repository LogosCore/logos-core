import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useInfiniteAgentActions } from "@/graphql/hooks/agent-actions"
import {
  outcomesFor,
  useAgentActivityParams,
} from "@/hooks/use-agent-activity-params"
import { AgentActionsTable } from "@/components/agent-activity/agent-actions-table"

/**
 * What the operator's own agents have been doing — across every operation they
 * touched.
 *
 * Reads are included, which is the point: the timeline shows what an agent
 * changed, this shows what it looked at. Operation is a filter here, not the
 * frame — you delegate to a key, not to an engagement, and one key can reach
 * several.
 */
export function AgentActivityTab() {
  const { filters } = useAgentActivityParams()

  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } =
    useInfiniteAgentActions({
      agentKeyId: filters.agentKeyId,
      operationId: filters.operationId,
      writesOnly: filters.writesOnly || null,
      outcomes: outcomesFor(filters.refusedOnly),
    })

  const actions = useConnectionNodes(data, (p) => p.myAgentActions)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      <AgentActionsTable
        actions={actions}
        isLoading={isLoading}
        isFetchingNextPage={isFetchingNextPage}
        hasNextPage={!!hasNextPage}
        fetchNextPage={fetchNextPage}
      />
    </div>
  )
}
