import { useCallback } from "react"
import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from "@tanstack/react-query"
import { toast } from "sonner"
import { graphqlClient } from "@/lib/graphql-client"
import {
  applyRowRemoval,
  applyRowUpdate,
  mergeRow,
  patchDetail,
  scheduleRefresh,
  type LiveListSpec,
} from "@/lib/live-lists"
import { useSubscription } from "@/hooks/use-subscription"
import type {
  CreateMachineInput,
  MachineFieldsFragment,
  MachineSortField,
  SortDirection,
  UpdateMachineInput,
} from "@/graphql/gql/graphql"
import {
  MachinesDocument,
  MachineDocument,
  SessionMachineDocument,
  MachineSessionsDocument,
  CreateMachineDocument,
  UpdateMachineDocument,
  DeleteMachineDocument,
  MachineChangedDocument,
  MinionSessionChangedDocument,
  ParseMachineImportDocument,
  type MachineSessionsQuery,
  type ParseMachineImportQuery,
  type SessionMachineQuery,
} from "@/graphql/gql/graphql"
import { patchMachineSessionsFromEvent } from "@/components/findings/machine-sessions-utils"
import { useDebounced } from "@/hooks/use-debounced"
import {
  machineDetailQueryKey,
  useMachineStore,
} from "@/stores/machines"

export type MachineListParams = {
  operationId: string
  search?: string | null
  // Sort params live in the query key (via the params object), so changing
  // the sort automatically restarts pagination from the first page.
  sortBy?: MachineSortField | null
  sortDirection?: SortDirection | null
  first?: number
}

// Query key factory. The table/topology read through the infinite list, but
// the inline /machine wiki chip resolves a single machine by id (it persists only the
// id), so there is also a per-machine detail key. Mutations and the live
// subscription fold each change into all three through applyMachineEvent.
export const machineKeys = {
  all: ["machines"] as const,
  lists: () => [...machineKeys.all, "list"] as const,
  infiniteList: (params: MachineListParams) =>
    [...machineKeys.lists(), "infinite", params] as const,
  // The topology needs the whole operation in one snapshot, not a page, so it
  // gets its own key independent of the list's search/pagination params.
  topology: (operationId: string) =>
    [...machineKeys.all, "topology", operationId] as const,
  // Per-machine detail, keyed by id — backs the inline /machine wiki reference chip.
  details: () => [...machineKeys.all, "detail"] as const,
  detail: machineDetailQueryKey,
  bySession: (sessionId: string) =>
    [...machineKeys.all, "by-session", sessionId] as const,
  sessions: (machineId: string) =>
    [...machineKeys.all, "sessions", machineId] as const,
  machineImport: (text: string) => [...machineKeys.all, "import", text] as const,
}

export type MachineImport = ParseMachineImportQuery["parseMachineImport"]

/** What nothing pasted reads as. */
export const EMPTY_MACHINE_IMPORT: MachineImport = {
  command: null,
  commandError: null,
  hostname: "",
  errorCount: 0,
  usedCount: 0,
  skippedCount: 0,
  lines: [],
  interfaces: [],
  routes: [],
  logins: [],
}

/**
 * The Magic import: core reads the pasted command output (parseMachineImport)
 * as typing pauses, the last reading kept on screen until the next comes.
 */
export function useMachineImport(text: string) {
  const debounced = useDebounced(text, 250)
  const q = useQuery({
    queryKey: machineKeys.machineImport(debounced),
    queryFn: () => graphqlClient(ParseMachineImportDocument, { text: debounced }),
    enabled: debounced.trim() !== "",
    placeholderData: keepPreviousData,
    staleTime: Infinity,
  })
  const result =
    text.trim() === ""
      ? EMPTY_MACHINE_IMPORT
      : (q.data?.parseMachineImport ?? EMPTY_MACHINE_IMPORT)
  // Settled: the reading shown is of the text as it is now.
  return { result, settled: text === debounced && !q.isFetching, error: q.error }
}

// How machine events and mutations keep the table live (lib/live-lists).
// Membership lists every field the search or a sort reads.
const machineLists: LiveListSpec<MachineFieldsFragment> = {
  lists: machineKeys.lists(),
  sensitive: (params) => {
    const p = params as MachineListParams
    return !!p.search || (p.sortBy != null && p.sortBy !== "CREATED_AT")
  },
  membership: (m) => [
    m.hostname,
    m.machineKey,
    m.os,
    m.description,
    m.interfaces,
    m.logins,
  ],
}

interface TopologySnapshot {
  machines: MachineFieldsFragment[]
  truncated: boolean
}

// patchTopologies folds a machine change into every loaded topology snapshot.
// A snapshot is every machine of its operation, unfiltered, so a change maps
// onto it exactly and the whole-operation drain behind it is not repeated.
// The exception is the render cap: past it, which machines belong in the
// snapshot is the server's call, so a truncated snapshot refetches.
function patchTopologies(
  queryClient: QueryClient,
  action: string,
  machineId: string,
  machine: MachineFieldsFragment | null | undefined,
) {
  for (const [key, snap] of queryClient.getQueriesData<TopologySnapshot>({
    queryKey: [...machineKeys.all, "topology"],
  })) {
    if (!snap) continue
    const operationId = key[key.length - 1]
    const holds = snap.machines.some((m) => m.id === machineId)
    let machines: MachineFieldsFragment[] | undefined
    if (action === "CREATED" && machine && machine.operationId === operationId) {
      if (snap.truncated || snap.machines.length >= MAX_TOPOLOGY_MACHINES) {
        scheduleRefresh(queryClient, key, { exact: true })
        continue
      }
      machines = [...snap.machines, machine]
    } else if (action === "DELETED" && holds) {
      if (snap.truncated) {
        scheduleRefresh(queryClient, key, { exact: true })
        continue
      }
      machines = snap.machines.filter((m) => m.id !== machineId)
    } else if (action !== "CREATED" && action !== "DELETED" && holds) {
      if (!machine) {
        scheduleRefresh(queryClient, key, { exact: true })
        continue
      }
      machines = snap.machines.map((m) => (m.id === machineId ? mergeRow(m, machine) : m))
    }
    if (machines) queryClient.setQueryData(key, { ...snap, machines })
  }
}

// applyMachineEvent folds one machine change — from the subscription or from the
// caller's own mutation — into the table, the chip details and the topology.
function applyMachineEvent(
  queryClient: QueryClient,
  action: string,
  machineId: string,
  machine: MachineFieldsFragment | null | undefined,
) {
  if (action === "DELETED") {
    queryClient.removeQueries({ queryKey: machineKeys.detail(machineId) })
    applyRowRemoval(queryClient, machineLists, machineId)
  } else if (machine && action !== "CREATED") {
    patchDetail(queryClient, machineKeys.detail(machineId), "machine", machine)
    applyRowUpdate(queryClient, machineLists, machine)
  } else {
    scheduleRefresh(queryClient, machineKeys.lists())
  }
  patchTopologies(queryClient, action, machineId, machine)
  for (const [key, snap] of queryClient.getQueriesData<SessionMachineQuery>({
    queryKey: [...machineKeys.all, "by-session"],
  })) {
    if (snap?.sessionMachine?.id !== machineId) continue
    if (action === "DELETED") {
      queryClient.removeQueries({ queryKey: key, exact: true })
    } else if (machine) {
      queryClient.setQueryData<SessionMachineQuery>(key, {
        sessionMachine: mergeRow(snap.sessionMachine, machine),
      })
    }
  }
}

// The topology cross-references every machine against every other (a route's
// gateway is matched against all interface IPs), so a partial set produces a
// WRONG graph — real routers misread as phantoms. We must fetch the complete
// operation. Page size trades request count vs. per-request payload; the cap is
// a render-perf guard (React Flow is comfortable into the few-hundreds of
// nodes). Past the cap we surface `truncated` so the UI can warn rather than
// silently present an incomplete map.
const TOPOLOGY_PAGE = 100
export const MAX_TOPOLOGY_MACHINES = 1000

// --- Queries ---

// Single-machine fetch for the inline /machine wiki reference chip. Mirrors useHash:
// the chip persists only a machineId and resolves the machine live so renames and
// topology edits flow through without rewriting the document. `enabled` lets
// the NodeView gate the request on viewport visibility.
export function useMachine(id: string, options?: { enabled?: boolean }) {
  return useQuery({
    queryKey: machineKeys.detail(id),
    queryFn: () => graphqlClient(MachineDocument, { id }),
    enabled: !!id && (options?.enabled ?? true),
  })
}

export function useMachineSessions(
  machine: Pick<MachineFieldsFragment, "id" | "operationId" | "machineKey">,
) {
  const queryClient = useQueryClient()
  const machineKey = machine.machineKey ?? ""
  const enabled = !!machine.id && !!machineKey
  const queryKey = machineKeys.sessions(machine.id)

  useSubscription(
    MinionSessionChangedDocument,
    { operationId: machine.operationId },
    {
      enabled: enabled && !!machine.operationId,
      onData: ({ minionSessionChanged }) => {
        const { action, sessionId, session } = minionSessionChanged
        if (!session && action !== "DELETED") {
          scheduleRefresh(queryClient, queryKey, { exact: true })
          return
        }
        const existing = queryClient.getQueryData<MachineSessionsQuery>(queryKey)
        if (!existing) {
          if (queryClient.getQueryState(queryKey)?.fetchStatus === "fetching") {
            scheduleRefresh(queryClient, queryKey, { exact: true })
          }
          return
        }
        const next = patchMachineSessionsFromEvent(
          existing.machineSessions,
          machineKey,
          action,
          sessionId,
          session,
        )
        if (next !== existing.machineSessions) {
          queryClient.setQueryData<MachineSessionsQuery>(queryKey, {
            machineSessions: next,
          })
        }
      },
    },
  )

  return useQuery({
    queryKey,
    queryFn: () => graphqlClient(MachineSessionsDocument, { machineId: machine.id }),
    enabled,
  })
}

// Resolves a minion session's Findings Machine and opens its dialog in-place.
export function useOpenSessionMachine() {
  const queryClient = useQueryClient()
  return useCallback(
    (sessionId: string) => {
      if (!sessionId) return
      queryClient
        .fetchQuery({
          queryKey: machineKeys.bySession(sessionId),
          queryFn: () => graphqlClient(SessionMachineDocument, { sessionId }),
          staleTime: 15_000,
        })
        .then(({ sessionMachine }) => {
          if (!sessionMachine) {
            toast.info("No machine record yet for this session")
            return
          }
          queryClient.setQueryData(machineKeys.detail(sessionMachine.id), {
            machine: sessionMachine,
          })
          useMachineStore.getState().openEditDialog(sessionMachine)
        })
        .catch(() => {
          toast.error("Could not open this session's machine")
        })
    },
    [queryClient],
  )
}

export function useInfiniteMachines(params: MachineListParams) {
  return useInfiniteQuery({
    queryKey: machineKeys.infiniteList(params),
    queryFn: ({ pageParam }) =>
      graphqlClient(MachinesDocument, {
        operationId: params.operationId,
        search: params.search ?? null,
        sortBy: params.sortBy ?? null,
        sortDirection: params.sortDirection ?? null,
        first: params.first ?? 20,
        after: pageParam,
      }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) =>
      lastPage.machines.pageInfo.hasNextPage
        ? lastPage.machines.pageInfo.endCursor ?? undefined
        : undefined,
    enabled: !!params.operationId,
  })
}

// Drains the whole operation's machines (ignoring search — a filtered subset would
// derive false phantoms) into one flat array for the topology view. Keyed
// separately from the list so the two views don't share cache state, but it
// hangs off `machineKeys.all` so the same subscription invalidation refreshes it.
export function useAllMachines(operationId: string) {
  return useQuery({
    queryKey: machineKeys.topology(operationId),
    enabled: !!operationId,
    queryFn: async () => {
      const machines: MachineFieldsFragment[] = []
      let after: string | undefined
      let truncated = false
      for (;;) {
        const page = await graphqlClient(MachinesDocument, {
          operationId,
          search: null,
          first: TOPOLOGY_PAGE,
          after,
        })
        machines.push(...page.machines.edges.map((e) => e.node))
        const hasNext = page.machines.pageInfo.hasNextPage
        if (!hasNext) break
        if (machines.length >= MAX_TOPOLOGY_MACHINES) {
          truncated = true
          break
        }
        after = page.machines.pageInfo.endCursor ?? undefined
        if (!after) break
      }
      return { machines, truncated }
    },
  })
}

// --- Mutations ---

// The mutations apply their result the same way the subscription applies the
// event it echoes back; applying both is harmless, and their refreshes fold
// into one.
export function useCreateMachine() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { operationId: string; input: CreateMachineInput }) =>
      graphqlClient(CreateMachineDocument, vars),
    onSuccess: (data) => {
      applyMachineEvent(queryClient, "CREATED", data.createMachine.id, data.createMachine)
    },
  })
}

export function useUpdateMachine() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; input: UpdateMachineInput }) =>
      graphqlClient(UpdateMachineDocument, vars),
    onSuccess: (data) => {
      applyMachineEvent(queryClient, "UPDATED", data.updateMachine.id, data.updateMachine)
    },
  })
}

export function useDeleteMachine() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteMachineDocument, { id }),
    onSuccess: (_data, id) => {
      applyMachineEvent(queryClient, "DELETED", id, null)
    },
  })
}

// --- Subscriptions ---

// Keeps every operator's Machines table, chips and topology live.
export function useMachineChangedSubscription(operationId: string) {
  const queryClient = useQueryClient()

  useSubscription(
    MachineChangedDocument,
    { operationId },
    {
      onData: (data) => {
        const { action, machineId, machine } = data.machineChanged
        applyMachineEvent(queryClient, action, machineId, machine)
      },
      enabled: !!operationId,
    },
  )
}
