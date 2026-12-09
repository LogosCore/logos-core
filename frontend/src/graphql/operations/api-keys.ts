import { graphql } from "@/graphql/gql"

export const APIKeyFields = graphql(`
  fragment APIKeyFields on APIKey {
    id
    keyId
    enabled
    readOnly
    expiresAt
    lastUsedAt
    createdAt
    updatedAt
  }
`)

// --- Queries ---

export const MyAPIKeyQuery = graphql(`
  query MyAPIKey {
    myAPIKey {
      ...APIKeyFields
    }
  }
`)

// --- Mutations ---

// CreateMyAPIKey / RegenerateMyAPIKey both return the full raw token.
// This is the ONLY time the secret is exposed — the client must capture
// it immediately. Subsequent queries surface only the public keyId prefix.
export const CreateMyAPIKeyMutation = graphql(`
  mutation CreateMyAPIKey($input: APIKeyInput) {
    createMyAPIKey(input: $input) {
      apiKey {
        ...APIKeyFields
      }
      token
    }
  }
`)

export const RegenerateMyAPIKeyMutation = graphql(`
  mutation RegenerateMyAPIKey($input: APIKeyInput) {
    regenerateMyAPIKey(input: $input) {
      apiKey {
        ...APIKeyFields
      }
      token
    }
  }
`)

export const SetMyAPIKeyEnabledMutation = graphql(`
  mutation SetMyAPIKeyEnabled($enabled: Boolean!) {
    setMyAPIKeyEnabled(enabled: $enabled) {
      ...APIKeyFields
    }
  }
`)

export const DeleteMyAPIKeyMutation = graphql(`
  mutation DeleteMyAPIKey {
    deleteMyAPIKey
  }
`)

// An admin's, on the users list.
export const AdminSetAPIKeyEnabledMutation = graphql(`
  mutation AdminSetAPIKeyEnabled($userId: ID!, $enabled: Boolean!) {
    adminSetAPIKeyEnabled(userId: $userId, enabled: $enabled) {
      ...APIKeyFields
    }
  }
`)

export const AdminDeleteAPIKeyMutation = graphql(`
  mutation AdminDeleteAPIKey($userId: ID!) {
    adminDeleteAPIKey(userId: $userId)
  }
`)
