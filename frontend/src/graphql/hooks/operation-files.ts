import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { useSubscription } from "@/hooks/use-subscription"
import {
  DeleteOperationFileDocument,
  OperationFileChangedDocument,
  OperationFilesDocument,
  RenameOperationFileDocument,
} from "@/graphql/gql/graphql"

// The files operators keep in an operation (the Files page). Their bytes go
// up and down over REST (lib/build-file-upload.ts: uploadOperationFile,
// operationFileUrl); the list, a rename and a delete are GraphQL.

export const operationFileKeys = {
  all: ["operation-files"] as const,
  lists: () => [...operationFileKeys.all, "list"] as const,
  list: (params: OperationFileListParams) => [...operationFileKeys.lists(), params] as const,
}

/** What the files list shows: the server searches. */
export interface OperationFileListParams {
  operationId: string
  search: string | null
}

/** An operation's files, newest first, a page at a time. */
export function useInfiniteOperationFiles(params: OperationFileListParams) {
  return useInfiniteQuery({
    queryKey: operationFileKeys.list(params),
    queryFn: ({ pageParam }) => graphqlClient(OperationFilesDocument, { ...params, first: 50, after: pageParam }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) =>
      last.operationFiles.pageInfo.hasNextPage ? (last.operationFiles.pageInfo.endCursor ?? undefined) : undefined,
    enabled: params.operationId !== "",
  })
}

/** Refetches every files list shown: after an upload, a rename, a delete, or a teammate's. */
export function useInvalidateOperationFiles() {
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: operationFileKeys.lists() })
}

export function useRenameOperationFile() {
  const invalidate = useInvalidateOperationFiles()
  return useMutation({
    mutationFn: (vars: { id: string; name: string }) => graphqlClient(RenameOperationFileDocument, vars),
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

/**
 * Keeps an operation's files live where they show: any change (uploaded,
 * renamed, deleted, by anyone) refetches them. Files change seldom enough
 * that refetching beats patching rows in place.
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
