import { useEffect, useRef } from "react"
import { keepPreviousData, useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { useSubscription } from "@/hooks/use-subscription"
import {
  DeleteRegistryBrowserTreeDocument,
  RegistryBrowserChangedDocument,
  RegistryBrowserDocument,
  RegistryBrowserKeysDocument,
  RegistryBrowserSearchDocument,
  RegistryBrowserValuesDocument,
} from "@/graphql/gql/graphql"

export const regBrowserKeys = {
  all: ["registryBrowser"] as const,
  session: (sessionId: string) => [...regBrowserKeys.all, sessionId] as const,
  machine: (sessionId: string) => [...regBrowserKeys.session(sessionId), "machine"] as const,
  keys: (sessionId: string, parentPath: string, hkcuScope: string | null, search: string, showDeleted: boolean) =>
    [...regBrowserKeys.session(sessionId), "keys", { parentPath, hkcuScope, search, showDeleted }] as const,
  values: (sessionId: string, keyPath: string, hkcuScope: string | null, filter: RegValuesFilter) =>
    [...regBrowserKeys.session(sessionId), "values", { keyPath, hkcuScope, ...filter }] as const,
  search: (sessionId: string, query: string, rootPath: string | null, hkcuScope: string | null, showDeleted: boolean) =>
    [...regBrowserKeys.session(sessionId), "search", { query, rootPath, hkcuScope, showDeleted }] as const,
}

export interface RegValuesFilter {
  sort: "name" | "type" | "size"
  desc: boolean
  search: string
  showDeleted: boolean
}

const PAGE = 200

export function useRegistryBrowser(sessionId: string) {
  return useQuery({
    queryKey: regBrowserKeys.machine(sessionId),
    queryFn: () => graphqlClient(RegistryBrowserDocument, { sessionId }),
    enabled: sessionId !== "",
  })
}

export function useDeleteRegistryBrowserTree(sessionId: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ path, hkcuScope, reason }: { path: string; hkcuScope?: string | null; reason: string }) =>
      graphqlClient(DeleteRegistryBrowserTreeDocument, { sessionId, path, hkcuScope: hkcuScope || null, reason }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: regBrowserKeys.all })
      void queryClient.invalidateQueries({ queryKey: ["timeline"] })
    },
  })
}

export function useRegistryBrowserKeys(
  sessionId: string,
  parentPath: string,
  hkcuScope: string | null,
  { search = "", showDeleted = true, enabled = true }: { search?: string; showDeleted?: boolean; enabled?: boolean } = {},
) {
  return useInfiniteQuery({
    queryKey: regBrowserKeys.keys(sessionId, parentPath, hkcuScope, search, showDeleted),
    queryFn: ({ pageParam }) =>
      graphqlClient(RegistryBrowserKeysDocument, {
        sessionId,
        parentPath,
        hkcuScope,
        after: pageParam,
        first: PAGE,
        search: search || null,
        showDeleted,
      }),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.registryBrowserKeys.pageInfo.endCursor ?? undefined,
    enabled: enabled && sessionId !== "" && parentPath !== "",
    placeholderData: keepPreviousData,
  })
}

export function useRegistryBrowserValues(
  sessionId: string,
  keyPath: string,
  hkcuScope: string | null,
  filter: RegValuesFilter,
  { enabled = true }: { enabled?: boolean } = {},
) {
  return useInfiniteQuery({
    queryKey: regBrowserKeys.values(sessionId, keyPath, hkcuScope, filter),
    queryFn: ({ pageParam }) =>
      graphqlClient(RegistryBrowserValuesDocument, {
        sessionId,
        keyPath,
        hkcuScope,
        after: pageParam,
        first: PAGE,
        search: filter.search || null,
        sortBy: filter.sort,
        sortDirection: filter.desc ? "DESC" : "ASC",
        showDeleted: filter.showDeleted,
      }),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.registryBrowserValues.pageInfo.endCursor ?? undefined,
    enabled: enabled && sessionId !== "" && keyPath !== "",
    placeholderData: keepPreviousData,
  })
}

export function useRegistryBrowserSearch(
  sessionId: string,
  query: string,
  rootPath: string | null,
  hkcuScope: string | null,
  showDeleted: boolean,
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: regBrowserKeys.search(sessionId, query, rootPath, hkcuScope, showDeleted),
    queryFn: ({ pageParam }) =>
      graphqlClient(RegistryBrowserSearchDocument, {
        sessionId,
        query,
        rootPath,
        hkcuScope,
        after: pageParam,
        first: 100,
        showDeleted,
      }),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.registryBrowserSearch.pageInfo.endCursor ?? undefined,
    enabled: enabled && sessionId !== "" && query.trim().length >= 2,
    placeholderData: keepPreviousData,
  })
}

const CHANGE_BATCH_MS = 1000

export function useRegistryBrowserChanges(sessionId: string) {
  const qc = useQueryClient()
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current)
      timer.current = null
    },
    [sessionId],
  )
  useSubscription(
    RegistryBrowserChangedDocument,
    { sessionId },
    {
      enabled: sessionId !== "",
      onData: () => {
        if (timer.current) return
        timer.current = setTimeout(() => {
          timer.current = null
          void qc.invalidateQueries({ queryKey: regBrowserKeys.session(sessionId) })
        }, CHANGE_BATCH_MS)
      },
    },
  )
}
