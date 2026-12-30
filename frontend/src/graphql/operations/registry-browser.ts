import { graphql } from "@/graphql/gql"

export const RegKeyEntryFields = graphql(`
  fragment RegKeyEntryFields on RegKeyEntry {
    scopeKey
    hive
    path
    name
    parent
    modified
    known
    seenAt
    seenBy {
      ...FsTaskRefFields
    }
    goneAt
    goneBy {
      ...FsTaskRefFields
    }
    goneHow
    listedAt
    listedBy {
      ...FsTaskRefFields
    }
    listErr
    listErrAt
    listErrBy {
      ...FsTaskRefFields
    }
  }
`)

export const RegValueEntryFields = graphql(`
  fragment RegValueEntryFields on RegValueEntry {
    scopeKey
    keyPath
    name
    type
    rawType
    size
    data
    truncated
    seenAt
    seenBy {
      ...FsTaskRefFields
    }
    writtenAt
    writtenBy {
      ...FsTaskRefFields
    }
    goneAt
    goneBy {
      ...FsTaskRefFields
    }
    goneHow
  }
`)

export const RegistryBrowserQuery = graphql(`
  query RegistryBrowser($sessionId: ID!) {
    registryBrowser(sessionId: $sessionId) {
      key
      sessions {
        id
        number
        host
        user
        actingUser
        state
        lastSeenAt
      }
      scopes {
        scopeKey
        user
        sid
        profilePath
        loaded
        lastSeenAt
      }
      usersListedAt
      usersListedBy {
        ...FsTaskRefFields
      }
    }
  }
`)

export const RegistryBrowserKeysQuery = graphql(`
  query RegistryBrowserKeys(
    $sessionId: ID!
    $parentPath: String!
    $hkcuScope: String
    $after: String
    $first: Int
    $search: String
    $showDeleted: Boolean
  ) {
    registryBrowserKeys(
      sessionId: $sessionId
      parentPath: $parentPath
      hkcuScope: $hkcuScope
      after: $after
      first: $first
      search: $search
      showDeleted: $showDeleted
    ) {
      key {
        ...RegKeyEntryFields
      }
      nodes {
        ...RegKeyEntryFields
      }
      pageInfo {
        endCursor
        hasNextPage
      }
    }
  }
`)

export const RegistryBrowserValuesQuery = graphql(`
  query RegistryBrowserValues(
    $sessionId: ID!
    $keyPath: String!
    $hkcuScope: String
    $after: String
    $first: Int
    $search: String
    $sortBy: String
    $sortDirection: SortDirection
    $showDeleted: Boolean
  ) {
    registryBrowserValues(
      sessionId: $sessionId
      keyPath: $keyPath
      hkcuScope: $hkcuScope
      after: $after
      first: $first
      search: $search
      sortBy: $sortBy
      sortDirection: $sortDirection
      showDeleted: $showDeleted
    ) {
      key {
        ...RegKeyEntryFields
      }
      nodes {
        ...RegValueEntryFields
      }
      pageInfo {
        endCursor
        hasNextPage
      }
    }
  }
`)

export const RegistryBrowserSearchQuery = graphql(`
  query RegistryBrowserSearch(
    $sessionId: ID!
    $query: String!
    $rootPath: String
    $hkcuScope: String
    $after: String
    $first: Int
    $showDeleted: Boolean
  ) {
    registryBrowserSearch(
      sessionId: $sessionId
      query: $query
      rootPath: $rootPath
      hkcuScope: $hkcuScope
      after: $after
      first: $first
      showDeleted: $showDeleted
    ) {
      nodes {
        kind
        scopeKey
        key {
          ...RegKeyEntryFields
        }
        value {
          ...RegValueEntryFields
        }
      }
      pageInfo {
        endCursor
        hasNextPage
      }
    }
  }
`)

export const RegistryBrowserChangedSubscription = graphql(`
  subscription RegistryBrowserChanged($sessionId: ID!) {
    registryBrowserChanged(sessionId: $sessionId) {
      scopeKey
      keyPath
    }
  }
`)

export const DeleteRegistryBrowserTreeMutation = graphql(`
  mutation DeleteRegistryBrowserTree($sessionId: ID!, $path: String!, $hkcuScope: String, $reason: String!) {
    deleteRegistryBrowserTree(sessionId: $sessionId, path: $path, hkcuScope: $hkcuScope, reason: $reason) {
      deletedKeys
      deletedValues
    }
  }
`)
