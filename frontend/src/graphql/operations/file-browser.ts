import { graphql } from "@/graphql/gql"

// The file browser (core: file_browser.graphql): what core's minions have
// seen of a machine's files, asked for by one of its sessions.

export const FsTaskRefFields = graphql(`
  fragment FsTaskRefFields on FsTaskRef {
    taskId
    sessionId
    number
    user
  }
`)

export const FsEntryFields = graphql(`
  fragment FsEntryFields on FsEntry {
    path
    name
    parent
    sep
    type
    size
    modified
    mode
    owner
    group
    target
    hidden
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
    downloaded {
      taskId
      fileId
      size
      sha256
      stream
      at
    }
    streamed {
      taskId
      size
      sha256
      at
    }
    uploaded {
      taskId
      size
      sha256
      stream
      by
      at
    }
    volume {
      kind
      device
      label
      fs
      size
      free
      readOnly
      noMedia
      seenAt
      seenBy {
        ...FsTaskRefFields
      }
    }
  }
`)

export const FileBrowserQuery = graphql(`
  query FileBrowser($sessionId: ID!) {
    fileBrowser(sessionId: $sessionId) {
      key
      networkHosts
      sessions {
        id
        number
        host
        user
        state
        lastSeenAt
      }
      shareCredentials {
        path
        credentialId
        credentialName
      }
    }
  }
`)

export const SetFileBrowserShareCredentialMutation = graphql(`
  mutation SetFileBrowserShareCredential($sessionId: ID!, $path: String!, $credentialId: ID) {
    setFileBrowserShareCredential(sessionId: $sessionId, path: $path, credentialId: $credentialId) {
      path
      credentialId
      credentialName
    }
  }
`)

export const DeleteFileBrowserTreeMutation = graphql(`
  mutation DeleteFileBrowserTree($sessionId: ID!, $path: String!, $reason: String!) {
    deleteFileBrowserTree(sessionId: $sessionId, path: $path, reason: $reason) {
      deletedEntries
      deletedFiles
    }
  }
`)

export const FileBrowserEntriesQuery = graphql(`
  query FileBrowserEntries(
    $sessionId: ID!
    $path: String
    $after: String
    $first: Int
    $search: String
    $sortBy: String
    $sortDirection: SortDirection
    $showDeleted: Boolean
    $foldersOnly: Boolean
  ) {
    fileBrowserEntries(
      sessionId: $sessionId
      path: $path
      after: $after
      first: $first
      search: $search
      sortBy: $sortBy
      sortDirection: $sortDirection
      showDeleted: $showDeleted
      foldersOnly: $foldersOnly
    ) {
      entries: nodes {
        ...FsEntryFields
      }
      pageInfo {
        endCursor
      }
      folder {
        ...FsEntryFields
      }
    }
  }
`)

export const FileBrowserSearchQuery = graphql(`
  query FileBrowserSearch($sessionId: ID!, $query: String!, $host: String, $after: String, $first: Int, $showDeleted: Boolean) {
    fileBrowserSearch(sessionId: $sessionId, query: $query, host: $host, after: $after, first: $first, showDeleted: $showDeleted) {
      entries: nodes {
        ...FsEntryFields
      }
      pageInfo {
        endCursor
      }
    }
  }
`)

export const FileBrowserChangedSubscription = graphql(`
  subscription FileBrowserChanged($sessionId: ID!) {
    fileBrowserChanged(sessionId: $sessionId) {
      folder
    }
  }
`)

export const MinionTaskQuery = graphql(`
  query MinionTask($id: ID!) {
    minionTask(id: $id) {
      ...MinionTaskFields
    }
  }
`)
