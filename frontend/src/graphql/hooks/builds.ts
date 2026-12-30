import { useEffect, useMemo, useRef, useState } from "react"
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { scheduleRefresh } from "@/lib/live-lists"
import { useSubscription } from "@/hooks/use-subscription"
import {
  FactoryKindsDocument,
  BuildFilesDocument,
  BuildsDocument,
  BuildCandidatesDocument,
  BuildDocument,
  BuildChangedDocument,
  BuildRequestDocument,
  BuildLogDocument,
  CreateBuildDocument,
  CancelBuildDocument,
  DeleteBuildArtifactDocument,
  UpdateBuildDescriptionDocument,
  SetBuildAllowNewSessionsDocument,
  DeleteBuildDocument,
  DeleteBuildsDocument,
  BuildRecipesDocument,
  BuildRecipeDocument,
  CreateBuildRecipeDocument,
  UpdateBuildRecipeDocument,
  DeleteBuildRecipeDocument,
  RunBuildRecipeDocument,
  type CreateBuildMutationVariables,
  type DeleteBuildsMutationVariables,
  type CreateBuildRecipeMutationVariables,
  type UpdateBuildRecipeMutationVariables,
  type RunBuildRecipeMutationVariables,
  type BuildState,
} from "@/graphql/gql/graphql"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { EMPTY_LOG, mergeLogPage, type BuildLogState } from "@/components/builds/build-log"

export const buildKeys = {
  all: ["builds"] as const,
  kinds: () => [...buildKeys.all, "kinds"] as const,
  files: (operationId: string) => [...buildKeys.all, "files", operationId] as const,
  list: (operationId: string) => [...buildKeys.all, "list", operationId] as const,
  infiniteList: (params: BuildListParams) => [...buildKeys.list(params.operationId), params] as const,
  detail: (id: string) => [...buildKeys.all, "detail", id] as const,
  /** What core sent the factory, per offer: a build offered again has a new startedAt. */
  request: (id: string, startedAt: string | null) => [...buildKeys.all, "request", id, startedAt] as const,
  recipes: (search?: string | null) => [...buildKeys.all, "recipes", search ?? ""] as const,
  recipe: (id: string) => [...buildKeys.all, "recipe", id] as const,
}

/** How often a running build's log is read. */
const LIVE_LOG_MS = 1500

const UNFINISHED = new Set(["QUEUED", "BUILDING"])

export function isUnfinished(state: string): boolean {
  return UNFINISHED.has(state)
}

/** Factory kinds that declared a build schema, with their current one. */
export function useFactoryKinds() {
  return useQuery({
    queryKey: buildKeys.kinds(),
    queryFn: () => graphqlClient(FactoryKindsDocument),
  })
}

/** Factory kinds' icons by module name ("" when a kind sent none). */
export function useFactoryIcons(): Map<string, ModuleIconSvgs> {
  const { data } = useFactoryKinds()
  return useMemo(
    () => new Map((data?.factoryKinds ?? []).map((k) => [k.moduleName, { icon: k.icon, iconLight: k.iconLight }])),
    [data],
  )
}

/** An operation's build files, newest first. */
export function useBuildFiles(operationId: string) {
  return useQuery({
    queryKey: buildKeys.files(operationId),
    queryFn: () => graphqlClient(BuildFilesDocument, { operationId }),
    enabled: operationId !== "",
  })
}

export function useInvalidateBuildFiles() {
  const queryClient = useQueryClient()
  return (operationId: string) => queryClient.invalidateQueries({ queryKey: buildKeys.files(operationId) })
}

/** What the Builds page lists: the server searches and filters. */
export interface BuildListParams {
  operationId: string
  search: string | null
  states: BuildState[] | null
  moduleNames: string[] | null
  targets?: string[] | null
  platforms?: string[] | null
  kinds?: string[] | null
}

/** Succeeded builds in an operation, for artifact input pickers on bundle and stager targets. */
export function useBuildCandidates(operationId: string, enabled = true) {
  return useQuery({
    queryKey: [...buildKeys.list(operationId), "candidates"] as const,
    queryFn: () => graphqlClient(BuildCandidatesDocument, { operationId, first: 200 }),
    enabled: enabled && operationId !== "",
  })
}

/**
 * An operation's builds, newest first, a page at a time as the table scrolls.
 * The loaded pages refresh while any of their builds is unfinished.
 */
export function useInfiniteBuilds(params: BuildListParams) {
  return useInfiniteQuery({
    queryKey: buildKeys.infiniteList(params),
    queryFn: ({ pageParam }) =>
      graphqlClient(BuildsDocument, { ...params, first: 20, after: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) =>
      lastPage.builds.pageInfo.hasNextPage ? (lastPage.builds.pageInfo.endCursor ?? undefined) : undefined,
    enabled: params.operationId !== "",
  })
}

/** One build; useBuildChangedSubscription keeps it live. */
export function useBuild(id: string) {
  return useQuery({
    queryKey: buildKeys.detail(id),
    queryFn: () => graphqlClient(BuildDocument, { id }),
    enabled: id !== "",
  })
}

/**
 * Keeps an operation's builds live where they show: each change core
 * streams (made, a step, its end, deleted) schedules a coalesced refresh of
 * the lists and that build, following up after an in-flight refetch so
 * rapid back-to-back events (like result recorded -> artifact verified)
 * never drop the final state.
 */
export function useBuildChangedSubscription(operationId: string) {
  const queryClient = useQueryClient()
  useSubscription(
    BuildChangedDocument,
    { operationId },
    {
      enabled: operationId !== "",
      onData: (data) => {
        const id = data.buildChanged.buildId
        scheduleRefresh(queryClient, buildKeys.list(operationId))
        if (id) scheduleRefresh(queryClient, buildKeys.detail(id))
      },
    },
  )
}

/**
 * A build's log, read a page at a time from where the last read ended: while
 * the build runs, the lines that came since every LIVE_LOG_MS; once it has
 * ended, once more (its last lines, or the log of its result) and no
 * further. A failed read is tried again at the next tick.
 */
export function useBuildLog(id: string, running: boolean): BuildLogState {
  const [log, setLog] = useState<{ id: string; log: BuildLogState }>({ id, log: EMPTY_LOG })
  const cursor = useRef({ id, after: 0 })

  useEffect(() => {
    if (id === "") return
    if (cursor.current.id !== id) cursor.current = { id, after: 0 }
    let stopped = false
    let timer: ReturnType<typeof setTimeout> | undefined
    const read = async () => {
      try {
        for (;;) {
          const page = (await graphqlClient(BuildLogDocument, { id, after: cursor.current.after })).buildLog
          if (stopped || !page) return
          cursor.current = { id, after: page.cursor }
          setLog((prev) => ({ id, log: mergeLogPage(prev.id === id ? prev.log : EMPTY_LOG, page) }))
          if (!page.more) break
        }
      } catch {
        // The next tick reads from the same place.
      }
      if (!stopped && running) timer = setTimeout(() => void read(), LIVE_LOG_MS)
    }
    void read()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [id, running])

  return log.id === id ? log.log : EMPTY_LOG
}

/**
 * The factory.build request core sent for build, as it went, with the
 * instance and when; fetched only while enabled (the JSON tab's Sent to
 * factory view). One offer's request never changes, so it is not refetched
 * until the build is offered again.
 */
export function useBuildRequest(id: string, startedAt: string | null, enabled: boolean) {
  return useQuery({
    queryKey: buildKeys.request(id, startedAt),
    queryFn: () => graphqlClient(BuildRequestDocument, { id }),
    enabled: enabled && id !== "",
    staleTime: Infinity,
  })
}

function useInvalidateBuilds() {
  const queryClient = useQueryClient()
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: [...buildKeys.all, "list"] }),
      queryClient.invalidateQueries({ queryKey: [...buildKeys.all, "detail"] }),
    ])
}

export function useCreateBuild() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (vars: CreateBuildMutationVariables) => graphqlClient(CreateBuildDocument, vars),
    onSuccess: invalidate,
  })
}

export function useCancelBuild() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(CancelBuildDocument, { id }),
    onSuccess: invalidate,
  })
}

export function useDeleteBuild() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteBuildDocument, { id }),
    onSuccess: invalidate,
  })
}

/**
 * Deletes many builds in one go: the picked ids, or every build matching the
 * list's search and filters. Resolves to how many went.
 */
export function useDeleteBuilds() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (vars: DeleteBuildsMutationVariables) => graphqlClient(DeleteBuildsDocument, vars),
    onSettled: invalidate,
  })
}

export function useUpdateBuildDescription() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (v: { id: string; description: string }) => graphqlClient(UpdateBuildDescriptionDocument, v),
    onSuccess: invalidate,
  })
}

export function useSetBuildAllowNewSessions() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (v: { id: string; allow: boolean }) => graphqlClient(SetBuildAllowNewSessionsDocument, v),
    onSuccess: invalidate,
  })
}

export function useDeleteBuildArtifact() {
  const invalidate = useInvalidateBuilds()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteBuildArtifactDocument, { id }),
    onSuccess: invalidate,
  })
}

export function useBuildRecipes(search?: string | null, enabled = true) {
  const trimmed = search?.trim() || null
  return useQuery({
    queryKey: buildKeys.recipes(trimmed),
    queryFn: () => graphqlClient(BuildRecipesDocument, { search: trimmed }),
    enabled,
  })
}

export function useBuildRecipe(id: string) {
  return useQuery({
    queryKey: buildKeys.recipe(id),
    queryFn: () => graphqlClient(BuildRecipeDocument, { id }),
    enabled: id !== "",
  })
}

function useInvalidateRecipes() {
  const queryClient = useQueryClient()
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: [...buildKeys.all, "recipes"] }),
      queryClient.invalidateQueries({ queryKey: [...buildKeys.all, "recipe"] }),
    ])
}

export function useCreateBuildRecipe() {
  const invalidate = useInvalidateRecipes()
  return useMutation({
    mutationFn: (vars: CreateBuildRecipeMutationVariables) => graphqlClient(CreateBuildRecipeDocument, vars),
    onSuccess: invalidate,
  })
}

export function useUpdateBuildRecipe() {
  const invalidate = useInvalidateRecipes()
  return useMutation({
    mutationFn: (vars: UpdateBuildRecipeMutationVariables) => graphqlClient(UpdateBuildRecipeDocument, vars),
    onSuccess: invalidate,
  })
}

export function useDeleteBuildRecipe() {
  const invalidate = useInvalidateRecipes()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteBuildRecipeDocument, { id }),
    onSuccess: invalidate,
  })
}

export function useRunBuildRecipe() {
  const invalidateBuilds = useInvalidateBuilds()
  return useMutation({
    mutationFn: (vars: RunBuildRecipeMutationVariables) => graphqlClient(RunBuildRecipeDocument, vars),
    onSuccess: invalidateBuilds,
  })
}
