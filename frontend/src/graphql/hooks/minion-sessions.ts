import { useCallback, useEffect, useMemo, useRef } from "react"
import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
  type InfiniteData,
  type QueryClient,
} from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { mapListRows, mergeRow, scheduleRefresh, setNewer } from "@/lib/live-lists"
import { useSubscription } from "@/hooks/use-subscription"
import {
  MinionSessionCountDocument,
  MinionSessionFoldersDocument,
  CreateMinionSessionFolderDocument,
  UpdateMinionSessionFolderDocument,
  MoveMinionSessionFolderDocument,
  DeleteMinionSessionFolderDocument,
  SetMinionSessionsFolderDocument,
  type MinionSessionFolderInput,
  type SetMinionSessionsFolderMutationVariables,
  MinionSessionsDocument,
  MinionSessionChangedDocument,
  MinionSessionValuesDocument,
  MinionSessionDocument,
  MinionSessionConnectionsDocument,
  MinionSessionsLayoutDocument,
  SetMinionSessionsLayoutDocument,
  SetMinionSessionAddressDocument,
  SetMinionSessionMaxTasksDocument,
  MinionFeedbackDocument,
  MinionIdentitiesDocument,
  MarkMinionFeedbackReadDocument,
  MinionFeedbackIgnoresDocument,
  SetMinionFeedbackIgnoredDocument,
  RemoveMinionFeedbackIgnoreDocument,
  MinionSessionRunningTasksDocument,
  SetMinionSessionArchivedDocument,
  SetMinionSessionsArchivedDocument,
  SetMinionSessionDescriptionDocument,
  SetMinionSessionMarkDocument,
  SetMinionSessionsMarkDocument,
  type SetMinionSessionsMarkMutationVariables,
  type MinionSessionFilterInput,
  type MinionSessionMarkInput,
  type SetMinionSessionsArchivedMutationVariables,
  type MinionSessionFieldsFragment,
  type MinionSessionsLayoutQuery,
  type MinionSessionsQuery,
  type SortDirection,
} from "@/graphql/gql/graphql"
import {
  SESSION_COLUMN_BY_ID,
  dependentColumns,
  isClockFilter,
  readSessionsLayout,
  sessionsLayoutInput,
  type SessionsLayout,
} from "@/components/minion-sessions/sessions-layout"

/** What a sessions list shows: the server searches, filters and sorts. */
export interface MinionSessionListParams {
  operationId: string
  /** The archived sessions instead of the others. */
  archived: boolean
  /** The folder's sessions; null: all (All). */
  folderId: string | null
  search: string | null
  filters: MinionSessionFilterInput[]
  sort: { column: string; direction: SortDirection } | null
}

export const minionSessionKeys = {
  all: ["minion-sessions"] as const,
  lists: () => [...minionSessionKeys.all, "list"] as const,
  infiniteList: (params: MinionSessionListParams) => [...minionSessionKeys.lists(), params] as const,
  values: (operationId: string, column: string) => [...minionSessionKeys.all, "values", operationId, column] as const,
  layout: () => [...minionSessionKeys.all, "layout"] as const,
  details: () => [...minionSessionKeys.all, "detail"] as const,
  detail: (id: string) => [...minionSessionKeys.details(), id] as const,
  folders: (operationId: string) => [...minionSessionKeys.all, "folders", operationId] as const,
  // Under folders: read again with them (every count the tabs show).
  count: (operationId: string) => [...minionSessionKeys.all, "folders", operationId, "count"] as const,
  connections: (id: string) => [...minionSessionKeys.all, "connections", id] as const,
  runningTasks: (id: string, rev: number) => [...minionSessionKeys.all, "running-tasks", id, rev] as const,
  feedback: (id: string) => [...minionSessionKeys.all, "feedback", id] as const,
  feedbackIgnores: (id: string) => [...minionSessionKeys.all, "feedback-ignores", id] as const,
  identities: (id: string) => [...minionSessionKeys.all, "identities", id] as const,
  timeline: (id: string) => [...minionSessionKeys.all, "timeline", id] as const,
}

// How often a list with a filter on the clock ("seen within 5m") refetches:
// rows leave it as time passes, with no event to say so.
const CLOCK_REFETCH_MS = 30_000

/** An operation's sessions as params ask, a page at a time as the table scrolls. */
export function useInfiniteMinionSessions(params: MinionSessionListParams, options?: { enabled?: boolean }) {
  return useInfiniteQuery({
    queryKey: minionSessionKeys.infiniteList(params),
    queryFn: ({ pageParam }) =>
      graphqlClient(MinionSessionsDocument, {
        operationId: params.operationId,
        archived: params.archived,
        folderId: params.folderId,
        search: params.search,
        filters: params.filters,
        sortBy: params.sort?.column ?? null,
        sortDirection: params.sort?.direction ?? null,
        first: 50,
        after: pageParam,
      }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) =>
      lastPage.minionSessions.pageInfo.hasNextPage
        ? (lastPage.minionSessions.pageInfo.endCursor ?? undefined)
        : undefined,
    enabled: params.operationId !== "" && (options?.enabled ?? true),
    refetchInterval: params.filters.some(isClockFilter) ? CLOCK_REFETCH_MS : false,
  })
}

/** The distinct values of an enum column, for its filter. */
export function useMinionSessionValues(operationId: string, column: string, enabled: boolean) {
  return useQuery({
    queryKey: minionSessionKeys.values(operationId, column),
    queryFn: () => graphqlClient(MinionSessionValuesDocument, { operationId, column }),
    enabled: enabled && operationId !== "",
    staleTime: 30_000,
  })
}

// A layout change waits this long for the next one before it is saved: a
// drag or a few quick clicks make one write.
const SAVE_DELAY_MS = 600

/**
 * The caller's Sessions table layout, kept in core for all their operations
 * and browsers. Changes show at once and are saved shortly after; a failed
 * save reloads what core has.
 */
// The layouts setLayout put in the cache: already as the page uses them.
const setHere = new WeakSet<object>()

export function useMinionSessionsLayout() {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: minionSessionKeys.layout(),
    queryFn: () => graphqlClient(MinionSessionsLayoutDocument),
    staleTime: Infinity,
  })
  // A layout set here is used as it is: its parts that did not change keep
  // their identity, so moving a divider does not hand the table new columns
  // and filters and re-render every row.
  const layout = useMemo(() => {
    const stored = query.data?.minionSessionsLayout
    return stored && setHere.has(stored) ? (stored as unknown as SessionsLayout) : readSessionsLayout(stored)
  }, [query.data])
  const save = useMutation({
    mutationFn: (next: SessionsLayout | null) =>
      graphqlClient(SetMinionSessionsLayoutDocument, { layout: next ? sessionsLayoutInput(next) : null }),
    onError: () => queryClient.invalidateQueries({ queryKey: minionSessionKeys.layout() }),
  })

  const pending = useRef<{ layout: SessionsLayout | null } | null>(null)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const { mutate } = save
  const flush = useCallback(() => {
    if (timer.current) clearTimeout(timer.current)
    timer.current = null
    if (pending.current) {
      mutate(pending.current.layout)
      pending.current = null
    }
  }, [mutate])
  // A change still waiting is saved when the page goes.
  useEffect(() => flush, [flush])

  const setLayout = useCallback(
    (next: SessionsLayout | null) => {
      if (next) setHere.add(next)
      queryClient.setQueryData<MinionSessionsLayoutQuery>(minionSessionKeys.layout(), {
        minionSessionsLayout: next as MinionSessionsLayoutQuery["minionSessionsLayout"],
      })
      pending.current = { layout: next }
      if (timer.current) clearTimeout(timer.current)
      timer.current = setTimeout(flush, SAVE_DELAY_MS)
    },
    [queryClient, flush],
  )

  return { layout, isLoading: query.isLoading, setLayout }
}

type ListData = InfiniteData<MinionSessionsQuery>

// The columns the app's search reads (core's minionSessionListFilter).
const SEARCHED = ["peer", "host", "user", "domain", "proc", "os", "arch", "addrs", "version", "description", "buildDescription", "build", "target", "platform"] as const

// Server-supported filter/sort/search columns not listed in SESSION_COLUMNS.
const EXTRA_SESSION_VALUES: Readonly<Record<string, (s: MinionSessionFieldsFragment) => unknown>> = {
  buildId: (s) => s.buildId,
  opened: (s) => s.createdAt,
  arch: (s) => s.arch,
  version: (s) => s.version,
  buildDescription: (s) => s.buildDescription,
  target: (s) => s.target,
  platform: (s) => s.platform,
  persisted: (s) => s.persisted,
  restarts: (s) => s.restartCount,
  staged: (s) => s.staged,
}

/**
 * Folds one session change into every cached list. A new session refetches
 * (it lands wherever the sort puts it). A changed one patches its row in
 * place unless the change moves it in or out of a list, or within it: then
 * that list alone refetches. Which changes move it depends on the list's
 * filters, sort and search; a check-in moves rows only in a list filtered or
 * sorted by last seen.
 */
export function applyMinionSessionEvent(
  queryClient: QueryClient,
  action: string,
  session: MinionSessionFieldsFragment | null | undefined,
) {
  if (action === "CREATED" || !session) {
    scheduleRefresh(queryClient, minionSessionKeys.lists())
    // The folders' counts change with a new session; a change naming no
    // session may be the folders' own (made, moved, filled).
    scheduleRefresh(queryClient, [...minionSessionKeys.all, "folders"])
    return
  }
  // The session's own query (its Details), where loaded.
  if (queryClient.getQueryData(minionSessionKeys.detail(session.id))) {
    setNewer(queryClient, minionSessionKeys.detail(session.id), "minionSession", session)
  }
  for (const [key, data] of queryClient.getQueriesData<ListData>({ queryKey: minionSessionKeys.lists() })) {
    if (!data) continue
    const params = key[key.length - 1] as MinionSessionListParams
    const before = data.pages.flatMap((p) => p.minionSessions.edges).find((e) => e.node.id === session.id)?.node
    // Archiving or restoring moves the row between the two lists, and
    // changes the folders' counts.
    if (before && before.archived !== session.archived) {
      scheduleRefresh(queryClient, minionSessionKeys.lists())
      scheduleRefresh(queryClient, [...minionSessionKeys.all, "folders"])
      continue
    }
    const narrowed =
      params.archived || params.folderId !== null || params.search !== null || params.filters.length > 0 || params.sort !== null
    if (!before) {
      // Not loaded here: it may belong now. The list of every session
      // newest first gains rows by new sessions alone, so an event there
      // for one it lacks but would show means the new session's own event
      // was lost on the way (core's bus drops events for a viewer that falls
      // behind): it refetches too, and the folders' counts with it. A lost
      // session comes in with its next check-in.
      if (narrowed) {
        scheduleRefresh(queryClient, key, { exact: true })
      } else if (withinLoaded(data, session)) {
        scheduleRefresh(queryClient, key, { exact: true })
        scheduleRefresh(queryClient, [...minionSessionKeys.all, "folders"])
      }
      continue
    }
    const columns = [...dependentColumns(params), ...(params.search ? SEARCHED : [])]
    const moved = columns.some((id) => {
      const value = SESSION_COLUMN_BY_ID.get(id)?.value ?? EXTRA_SESSION_VALUES[id]
      return value ? JSON.stringify(value(before)) !== JSON.stringify(value(session)) : false
    })
    if (moved) {
      scheduleRefresh(queryClient, key, { exact: true })
    } else {
      const next = mapListRows(data as never, (r) => (r.id === session.id ? mergeRow(r, session) : r))
      if (next !== (data as never)) queryClient.setQueryData(key, next)
    }
  }
}

/**
 * Whether the list of every session newest first would show s among the
 * rows it loaded: s is open and not archived (the list has neither closed
 * nor archived sessions), and no older than its oldest row, or every page
 * is loaded.
 */
function withinLoaded(data: ListData, s: MinionSessionFieldsFragment): boolean {
  if (s.archived || s.state === "CLOSED") return false
  const last = data.pages.at(-1)?.minionSessions
  if (!last?.pageInfo.hasNextPage) return true
  const oldest = last.edges.at(-1)?.node
  return !oldest || Date.parse(s.createdAt) >= Date.parse(oldest.createdAt)
}

/** Keeps the sessions table live: see applyMinionSessionEvent. */
export function useMinionSessionChangedSubscription(operationId: string) {
  const queryClient = useQueryClient()
  useSubscription(
    MinionSessionChangedDocument,
    { operationId },
    {
      onData: (data) => {
        const { action, session } = data.minionSessionChanged
        applyMinionSessionEvent(queryClient, action, session)
      },
      enabled: operationId !== "",
    },
  )
}

/** Picks the address a session shows, for the whole operation; null goes back to core's guess. */
export function useSetMinionSessionAddress() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; address: string | null }) => graphqlClient(SetMinionSessionAddressDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.setMinionSessionAddress),
  })
}

/** How a session's feedback is asked for: one level, a word of its message or code. */
export interface FeedbackFilter {
  level: "" | "warning" | "error" | "info"
  search: string
}

/** When a session's feedback changed: more came, it was marked read, or a kind of it was ignored or no longer. */
export interface FeedbackVersion {
  feedbackAt?: string | null
  feedbackReadAt?: string | null
  feedbackIgnoresAt?: string | null
}

/**
 * A session's feedback, newest first, a page at a time: read again when it
 * changed (FeedbackVersion).
 */
export function useMinionFeedback(sessionId: string, filter: FeedbackFilter, v: FeedbackVersion) {
  return useInfiniteQuery({
    queryKey: [...minionSessionKeys.feedback(sessionId), filter, v.feedbackAt ?? "", v.feedbackReadAt ?? "", v.feedbackIgnoresAt ?? ""],
    queryFn: ({ pageParam }) =>
      graphqlClient(MinionFeedbackDocument, {
        sessionId,
        level: filter.level || null,
        search: filter.search.trim() || null,
        after: pageParam,
        first: 200,
      }),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.minionFeedback.pageInfo.endCursor ?? null,
    enabled: sessionId !== "",
    placeholderData: keepPreviousData,
  })
}

/**
 * A session's identity history, newest first, a page at a time. rev (the
 * session's) asks again when it changes: a new identity is a session change.
 */
export function useMinionIdentities(sessionId: string, rev: number) {
  return useInfiniteQuery({
    queryKey: [...minionSessionKeys.identities(sessionId), rev],
    queryFn: ({ pageParam }) => graphqlClient(MinionIdentitiesDocument, { sessionId, after: pageParam, first: 100 }),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.minionIdentities.pageInfo.endCursor ?? null,
    enabled: sessionId !== "",
    placeholderData: keepPreviousData,
  })
}

/** Marks the session's feedback read, for everyone in the operation. */
export function useMarkMinionFeedbackRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(MarkMinionFeedbackReadDocument, { id }),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.markMinionFeedbackRead),
  })
}

/** A session's feedback ignore rules, read again when they changed (its feedbackIgnoresAt). */
export function useMinionFeedbackIgnores(sessionId: string, ignoresAt: string | null | undefined, enabled = true) {
  return useQuery({
    queryKey: [...minionSessionKeys.feedbackIgnores(sessionId), ignoresAt ?? ""],
    queryFn: () => graphqlClient(MinionFeedbackIgnoresDocument, { id: sessionId }),
    enabled: enabled && sessionId !== "",
    placeholderData: keepPreviousData,
  })
}

/**
 * Ignores the kind of a feedback entry (its code, else its message) in its
 * session, for everyone in the operation, or stops ignoring it.
 */
export function useSetMinionFeedbackIgnored() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; ignored: boolean }) => graphqlClient(SetMinionFeedbackIgnoredDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.setMinionFeedbackIgnored),
  })
}

/** Takes one of a session's feedback ignore rules away. */
export function useRemoveMinionFeedbackIgnore() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { sessionId: string; ruleId: string }) => graphqlClient(RemoveMinionFeedbackIgnoreDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.removeMinionFeedbackIgnore),
  })
}

/** Sets how many tasks the session's minion runs at once: core sends it until the minion says it has it. */
export function useSetMinionSessionMaxTasks() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; max: number }) => graphqlClient(SetMinionSessionMaxTasksDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.setMinionSessionMaxTasks),
  })
}

/**
 * The session's tasks its minion has and has not ended, read again with
 * each change to the session (its rev: a check-in, a task's news reaching
 * it), the last count shown meanwhile.
 */
export function useMinionSessionRunningTasks(id: string, rev: number) {
  return useQuery({
    queryKey: minionSessionKeys.runningTasks(id, rev),
    queryFn: () => graphqlClient(MinionSessionRunningTasksDocument, { id }),
    enabled: id !== "",
    placeholderData: keepPreviousData,
  })
}

const sessionQuery = (id: string) => ({
  queryKey: minionSessionKeys.detail(id),
  queryFn: () => graphqlClient(MinionSessionDocument, { id }),
  enabled: id !== "",
})

/** One session (closed ones too). */
export function useMinionSession(id: string) {
  return useQuery(sessionQuery(id))
}

/**
 * A session's connections: its minion's own when it said them, else its
 * build's. Read again when the minion's own change (a connection_update:
 * the session's connectionsChangedAt moves), the last ones shown meanwhile.
 */
export function useMinionSessionConnections(id: string) {
  const changed = useMinionSession(id).data?.minionSession?.connectionsChangedAt ?? null
  return useQuery({
    queryKey: [...minionSessionKeys.connections(id), changed],
    placeholderData: keepPreviousData,
    queryFn: () => graphqlClient(MinionSessionConnectionsDocument, { id }),
    enabled: id !== "",
    staleTime: 5 * 60_000,
  })
}

/** Several sessions, each its own query (shared with useMinionSession): undefined while loading, null when gone. */
export function useMinionSessions(ids: readonly string[]) {
  return useQueries({ queries: ids.map(sessionQuery) }).map((q) =>
    q.isLoading ? undefined : (q.data?.minionSession ?? null),
  )
}

/** Archives a session or restores it, for the whole operation. */
export function useSetMinionSessionArchived() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; archived: boolean }) => graphqlClient(SetMinionSessionArchivedDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.setMinionSessionArchived),
  })
}

/**
 * Archives or restores many sessions at once: by ids, or every one a list's
 * view and filters match. The lists refetch; returns how many changed.
 */
export function useSetMinionSessionsArchived() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: SetMinionSessionsArchivedMutationVariables) => graphqlClient(SetMinionSessionsArchivedDocument, vars),
    onSuccess: () => {
      scheduleRefresh(queryClient, minionSessionKeys.lists())
      scheduleRefresh(queryClient, [...minionSessionKeys.all, "folders"])
    },
  })
}

/** Replaces a session's description, for the whole operation. */
export function useSetMinionSessionDescription() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; description: string }) => graphqlClient(SetMinionSessionDescriptionDocument, vars),
    onSuccess: (data) => applyMinionSessionEvent(queryClient, "UPDATED", data.setMinionSessionDescription),
  })
}

/** Marks a session for the caller alone (null clears their mark). */
export function useSetMinionSessionMark() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: { id: string; mark: MinionSessionMarkInput | null }) => graphqlClient(SetMinionSessionMarkDocument, vars),
    onSuccess: (data) => applyMinionSessionMark(queryClient, data.setMinionSessionMark),
  })
}

/**
 * The caller's mark on a session, from its mutation's answer: the mark alone.
 * A mark is the caller's, not the session's, and does not count in its rev,
 * so the answer's copy of the session may be older than the one held (a
 * check-in came first); its mark is the newest all the same.
 */
export function applyMinionSessionMark(queryClient: QueryClient, session: MinionSessionFieldsFragment) {
  const detail = queryClient.getQueryData<{ minionSession: MinionSessionFieldsFragment | null }>(minionSessionKeys.detail(session.id))
  if (detail?.minionSession) {
    queryClient.setQueryData(minionSessionKeys.detail(session.id), { minionSession: { ...detail.minionSession, mark: session.mark } })
  }
  for (const [key, data] of queryClient.getQueriesData<ListData>({ queryKey: minionSessionKeys.lists() })) {
    if (!data) continue
    const next = mapListRows(data as never, (r) => (r.id === session.id ? { ...r, mark: session.mark } : r))
    if (next !== (data as never)) queryClient.setQueryData(key, next)
  }
}

/** Marks many sessions alike for the caller: by ids, or all a list matches. */
export function useSetMinionSessionsMark() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: SetMinionSessionsMarkMutationVariables) => graphqlClient(SetMinionSessionsMarkDocument, vars),
    onSuccess: () => {
      scheduleRefresh(queryClient, minionSessionKeys.lists())
      // The sessions read one by one (the work pane's tabs, a Details) are
      // read again too: which of them the marks reached, the answer does not say.
      void queryClient.invalidateQueries({ queryKey: minionSessionKeys.details() })
    },
  })
}

/** An operation's folders of sessions, in their order. */
export function useMinionSessionFolders(operationId: string) {
  return useQuery({
    queryKey: minionSessionKeys.folders(operationId),
    queryFn: () => graphqlClient(MinionSessionFoldersDocument, { operationId }),
    enabled: operationId !== "",
    select: (d) => d.minionSessionFolders,
  })
}

/** Makes, changes, moves and deletes an operation's folders; the folders and lists are read again. */
export function useMinionSessionFolderMutations(operationId: string) {
  const queryClient = useQueryClient()
  const done = () => {
    void queryClient.invalidateQueries({ queryKey: minionSessionKeys.folders(operationId) })
  }
  const create = useMutation({
    mutationFn: (input: MinionSessionFolderInput) => graphqlClient(CreateMinionSessionFolderDocument, { operationId, input }),
    onSuccess: done,
  })
  const update = useMutation({
    mutationFn: (vars: { id: string; input: MinionSessionFolderInput }) => graphqlClient(UpdateMinionSessionFolderDocument, vars),
    onSuccess: done,
  })
  const move = useMutation({
    mutationFn: (vars: { id: string; before: string | null }) => graphqlClient(MoveMinionSessionFolderDocument, vars),
    onSuccess: done,
  })
  const remove = useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteMinionSessionFolderDocument, { id }),
    onSuccess: () => {
      done()
      scheduleRefresh(queryClient, minionSessionKeys.lists())
    },
  })
  return { create, update, move, remove }
}

/** Puts sessions in a folder (null: out of theirs), by ids or all a list matches; how many moved. */
export function useSetMinionSessionsFolder() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (vars: SetMinionSessionsFolderMutationVariables) => graphqlClient(SetMinionSessionsFolderDocument, vars),
    onSuccess: () => {
      scheduleRefresh(queryClient, minionSessionKeys.lists())
      scheduleRefresh(queryClient, [...minionSessionKeys.all, "folders"])
      void queryClient.invalidateQueries({ queryKey: minionSessionKeys.details() })
    },
  })
}

/** How many sessions an operation has, not archived: All's count. */
export function useMinionSessionCount(operationId: string) {
  return useQuery({
    queryKey: minionSessionKeys.count(operationId),
    queryFn: () => graphqlClient(MinionSessionCountDocument, { operationId }),
    enabled: operationId !== "",
    select: (d) => d.minionSessionCount,
  })
}
