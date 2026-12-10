import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import {
  AgentKeyOperationsDocument,
  MyAgentKeysDocument,
  CreateAgentKeyDocument,
  RegenerateAgentKeyDocument,
  UpdateAgentKeyDocument,
  SetAgentKeyEnabledDocument,
  DeleteAgentKeyDocument,
  type CreateAgentKeyInput,
  type UpdateAgentKeyInput,
} from "@/graphql/gql/graphql"

// A user may own several agent keys, so unlike apiKeyKeys this is a list, not
// a single row. Every mutation invalidates the whole list rather than patching
// one entry — the list is small and always fully rendered.
export const agentKeyKeys = {
  all: ["agent-keys"] as const,
  mine: () => [...agentKeyKeys.all, "mine"] as const,
  operations: (search: string) => [...agentKeyKeys.all, "operations", search] as const,
}

export function useMyAgentKeys() {
  return useQuery({
    queryKey: agentKeyKeys.mine(),
    queryFn: () => graphqlClient(MyAgentKeysDocument),
  })
}

// Create and regenerate return the raw token. The caller surfaces it once;
// nothing in the cache retains it.
export function useCreateAgentKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateAgentKeyInput) =>
      graphqlClient(CreateAgentKeyDocument, { input }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: agentKeyKeys.mine() })
    },
  })
}

export function useRegenerateAgentKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(RegenerateAgentKeyDocument, { id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: agentKeyKeys.mine() })
    },
  })
}

export function useUpdateAgentKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; input: UpdateAgentKeyInput }) =>
      graphqlClient(UpdateAgentKeyDocument, vars),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: agentKeyKeys.mine() })
    },
  })
}

export function useSetAgentKeyEnabled() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; enabled: boolean }) =>
      graphqlClient(SetAgentKeyEnabledDocument, vars),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: agentKeyKeys.mine() })
    },
  })
}

export function useDeleteAgentKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteAgentKeyDocument, { id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: agentKeyKeys.mine() })
    },
  })
}

// The operations a key can reach: the caller's own (an app admin's too, who
// otherwise lists every operation), by name, searched on the server.
export function useAgentKeyOperations(search: string) {
  return useInfiniteQuery({
    queryKey: agentKeyKeys.operations(search),
    queryFn: ({ pageParam }) =>
      graphqlClient(AgentKeyOperationsDocument, { search: search || null, first: 50, after: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) =>
      last.operations.pageInfo.hasNextPage ? (last.operations.pageInfo.endCursor ?? undefined) : undefined,
  })
}
