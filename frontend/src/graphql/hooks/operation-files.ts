import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { useSubscription } from "@/hooks/use-subscription"
import {
  CreateDistributionStrategyDocument,
  DeleteDistributionStrategyDocument,
  DistributionChannelsDocument,
  DistributionStrategiesDocument,
  UpdateDistributionStrategyDocument,
  type DistributionStrategyInput,
  DeleteOperationFileDocument,
  DeleteOperationFileGroupDocument,
  MoveOperationFileDocument,
  OperationFileChangedDocument,
  OperationFileGroupDocument,
  OperationFileGroupsDocument,
  OperationFilesDocument,
  RenameOperationFileDocument,
  RenameOperationFileGroupDocument,
} from "@/graphql/gql/graphql"

// The files operators keep in an operation, in groups (the Files page).
// Their bytes go up and down over REST (lib/build-file-upload.ts:
// uploadOperationFile, operationFileUrl); the lists, renames, moves and
// deletes are GraphQL.

export const operationFileKeys = {
  all: ["operation-files"] as const,
  groupLists: () => [...operationFileKeys.all, "groups"] as const,
  groupList: (params: OperationFileGroupListParams) => [...operationFileKeys.groupLists(), params] as const,
  group: (id: string) => [...operationFileKeys.all, "group", id] as const,
  fileLists: () => [...operationFileKeys.all, "files"] as const,
  fileList: (params: OperationFileListParams) => [...operationFileKeys.fileLists(), params] as const,
  strategies: (fileId: string) => [...operationFileKeys.all, "strategies", fileId] as const,
  channels: () => [...operationFileKeys.all, "distribution-channels"] as const,
}

/** What the groups list shows: the server searches. */
export interface OperationFileGroupListParams {
  operationId: string
  search: string | null
}

/** What a group's files list shows: the server searches. */
export interface OperationFileListParams {
  groupId: string
  search: string | null
}

/** An operation's groups, newest first, a page at a time. */
export function useInfiniteOperationFileGroups(params: OperationFileGroupListParams) {
  return useInfiniteQuery({
    queryKey: operationFileKeys.groupList(params),
    queryFn: ({ pageParam }) => graphqlClient(OperationFileGroupsDocument, { ...params, first: 50, after: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) =>
      last.operationFileGroups.pageInfo.hasNextPage ? (last.operationFileGroups.pageInfo.endCursor ?? undefined) : undefined,
    enabled: params.operationId !== "",
  })
}

/** One group; its data's group is null once it is gone (deleted, or gone with its last file). */
export function useOperationFileGroup(id: string | null) {
  return useQuery({
    queryKey: operationFileKeys.group(id ?? ""),
    queryFn: () => graphqlClient(OperationFileGroupDocument, { id: id ?? "" }),
    enabled: id !== null && id !== "",
  })
}

/** A group's files, newest first, a page at a time. */
export function useInfiniteOperationFiles(params: OperationFileListParams) {
  return useInfiniteQuery({
    queryKey: operationFileKeys.fileList(params),
    queryFn: ({ pageParam }) => graphqlClient(OperationFilesDocument, { ...params, first: 50, after: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) =>
      last.operationFiles.pageInfo.hasNextPage ? (last.operationFiles.pageInfo.endCursor ?? undefined) : undefined,
    enabled: params.groupId !== "",
  })
}

/**
 * Refetches all the Files page shows (the groups, a group, its files): after
 * an upload, a rename, a move, a delete, or a teammate's. One change can
 * reach all three (a file's delete takes its group with it, when it was the
 * last).
 */
export function useInvalidateOperationFiles() {
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: operationFileKeys.all })
}

export function useRenameOperationFileGroup() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { id: string; name: string }) => graphqlClient(RenameOperationFileGroupDocument, vars),
    onSuccess: invalidate,
  })
}

export function useDeleteOperationFileGroup() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteOperationFileGroupDocument, { id }),
    onSuccess: invalidate,
  })
}

export function useRenameOperationFile() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { id: string; name: string }) => graphqlClient(RenameOperationFileDocument, vars),
    onSuccess: invalidate,
  })
}

export function useMoveOperationFile() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { id: string; groupId: string }) => graphqlClient(MoveOperationFileDocument, vars),
    onSuccess: invalidate,
  })
}

export function useDeleteOperationFile() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteOperationFileDocument, { id }),
    onSuccess: invalidate,
  })
}

/** The channel instances a strategy may name: those that declared distribution, by instance. */
export function useDistributionChannels() {
  return useQuery({
    queryKey: operationFileKeys.channels(),
    queryFn: () => graphqlClient(DistributionChannelsDocument),
  })
}

/** A file's distribution strategies, oldest first. */
export function useDistributionStrategies(fileId: string) {
  return useQuery({
    queryKey: operationFileKeys.strategies(fileId),
    queryFn: () => graphqlClient(DistributionStrategiesDocument, { fileId }),
    enabled: fileId !== "",
  })
}

export function useCreateDistributionStrategy() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { fileId: string; input: DistributionStrategyInput }) => graphqlClient(CreateDistributionStrategyDocument, vars),
    onSuccess: invalidate,
  })
}

export function useUpdateDistributionStrategy() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { id: string; input: DistributionStrategyInput }) => graphqlClient(UpdateDistributionStrategyDocument, vars),
    onSuccess: invalidate,
  })
}

export function useDeleteDistributionStrategy() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (id: string) => graphqlClient(DeleteDistributionStrategyDocument, { id }),
    onSuccess: invalidate,
  })
}

/**
 * Keeps an operation's files and groups live where they show: any change
 * (uploaded, renamed, moved, deleted, by anyone) refetches them. They change
 * seldom enough that refetching beats patching rows in place.
 */
export function useOperationFileChangedSubscription(operationId: string) {
  const invalidate = useInvalidateOperationFiles()
  useSubscription(
    OperationFileChangedDocument,
    { operationId },
    {
      enabled: operationId !== "",
      onData: () => void invalidate(),
    },
  )
}
