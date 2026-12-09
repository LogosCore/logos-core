import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { graphqlClient } from "@/lib/graphql-client"
import { userKeys } from "@/graphql/hooks/users"
import {
  MyApiKeyDocument,
  CreateMyApiKeyDocument,
  RegenerateMyApiKeyDocument,
  SetMyApiKeyEnabledDocument,
  DeleteMyApiKeyDocument,
  AdminSetApiKeyEnabledDocument,
  AdminDeleteApiKeyDocument,
  type ApiKeyInput,
} from "@/graphql/gql/graphql"

// Query keys for the caller's own key. An admin sees other users' keys on
// the users list (User.apiKey), refreshed with it.
export const apiKeyKeys = {
  all: ["api-keys"] as const,
  me: () => [...apiKeyKeys.all, "me"] as const,
}

export function useMyAPIKey() {
  return useQuery({
    queryKey: apiKeyKeys.me(),
    queryFn: () => graphqlClient(MyApiKeyDocument),
  })
}

// Create and Regenerate both return the full raw token. The caller is
// responsible for surfacing it to the user once — none of the cache
// invalidation flows store it.
export function useCreateMyAPIKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: ApiKeyInput) => graphqlClient(CreateMyApiKeyDocument, { input }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}

export function useRegenerateMyAPIKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: ApiKeyInput) => graphqlClient(RegenerateMyApiKeyDocument, { input }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}

export function useSetMyAPIKeyEnabled() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (enabled: boolean) =>
      graphqlClient(SetMyApiKeyEnabledDocument, { enabled }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}

export function useDeleteMyAPIKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => graphqlClient(DeleteMyApiKeyDocument),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}

// An admin turns a user's key off or on, or deletes it; the users list
// shows the change.
export function useAdminSetAPIKeyEnabled() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (v: { userId: string; enabled: boolean }) => graphqlClient(AdminSetApiKeyEnabledDocument, v),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: userKeys.lists() })
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}

export function useAdminDeleteAPIKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (userId: string) => graphqlClient(AdminDeleteApiKeyDocument, { userId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: userKeys.lists() })
      queryClient.invalidateQueries({ queryKey: apiKeyKeys.me() })
    },
  })
}
