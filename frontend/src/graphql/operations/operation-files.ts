import { graphql } from "@/graphql/gql"

// The files operators keep in an operation, in groups (the Files page).
// Their bytes go up and down over REST: POST /api/v1/operation-files, GET
// …/{id}.

export const OperationFileFields = graphql(`
  fragment OperationFileFields on OperationFile {
    id
    operationId
    groupId
    name
    size
    sha256
    contentType
    uploadedBy {
      type
      id
      name
    }
    createdAt
  }
`)

export const OperationFileGroupFields = graphql(`
  fragment OperationFileGroupFields on OperationFileGroup {
    id
    operationId
    name
    files
    size
    soleFile {
      ...OperationFileFields
    }
    createdBy {
      type
      id
      name
    }
    ephemeral
    keep
    idleSince
    autoDeletesAt
    createdAt
    updatedAt
  }
`)

export const OperationFileGroupsQuery = graphql(`
  query OperationFileGroups($operationId: ID!, $search: String, $includeEphemeral: Boolean, $first: Int, $after: String) {
    operationFileGroups(operationId: $operationId, search: $search, includeEphemeral: $includeEphemeral, first: $first, after: $after) {
      edges {
        node {
          ...OperationFileGroupFields
        }
        cursor
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
      maxSize
    }
  }
`)

export const OperationFileGroupQuery = graphql(`
  query OperationFileGroup($id: ID!) {
    operationFileGroup(id: $id) {
      ...OperationFileGroupFields
    }
  }
`)

export const OperationFilesQuery = graphql(`
  query OperationFiles($groupId: ID!, $search: String, $first: Int, $after: String) {
    operationFiles(groupId: $groupId, search: $search, first: $first, after: $after) {
      edges {
        node {
          ...OperationFileFields
        }
        cursor
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
      maxSize
    }
  }
`)

export const SendBuildArtifactsToDistributionMutation = graphql(`
  mutation SendBuildArtifactsToDistribution(
    $operationId: ID!
    $items: [SendBuildArtifactInput!]!
    $groupId: ID
    $groupName: String
  ) {
    sendBuildArtifactsToDistribution(
      operationId: $operationId
      items: $items
      groupId: $groupId
      groupName: $groupName
    ) {
      ...OperationFileFields
    }
  }
`)

export const RenameOperationFileGroupMutation = graphql(`
  mutation RenameOperationFileGroup($id: ID!, $name: String!) {
    renameOperationFileGroup(id: $id, name: $name) {
      ...OperationFileGroupFields
    }
  }
`)

export const SetOperationFileGroupKeepMutation = graphql(`
  mutation SetOperationFileGroupKeep($id: ID!, $keep: Boolean!) {
    setOperationFileGroupKeep(id: $id, keep: $keep) {
      ...OperationFileGroupFields
    }
  }
`)

export const DeleteOperationFileGroupMutation = graphql(`
  mutation DeleteOperationFileGroup($id: ID!) {
    deleteOperationFileGroup(id: $id)
  }
`)

export const RenameOperationFileMutation = graphql(`
  mutation RenameOperationFile($id: ID!, $name: String!) {
    renameOperationFile(id: $id, name: $name) {
      ...OperationFileFields
    }
  }
`)

export const MoveOperationFileMutation = graphql(`
  mutation MoveOperationFile($id: ID!, $groupId: ID!) {
    moveOperationFile(id: $id, groupId: $groupId) {
      ...OperationFileFields
    }
  }
`)

export const DeleteOperationFileMutation = graphql(`
  mutation DeleteOperationFile($id: ID!) {
    deleteOperationFile(id: $id)
  }
`)

export const OperationFileChangedSubscription = graphql(`
  subscription OperationFileChanged($operationId: ID!) {
    operationFileChanged(operationId: $operationId) {
      action
      change
      operationId
      groupId
      fileId
    }
  }
`)

// A group's distribution strategies: the ways channel instances hand out
// some of its files (docs: contracts/file-distribution), each holding its
// files, how core picks the file of each fetch, its instance and that
// channel's params.

export const DistributionChannelFields = graphql(`
  fragment DistributionChannelFields on DistributionChannel {
    instance
    moduleName
    icon
    iconLight
    status
    fields {
      ...ModuleFieldDefFields
    }
    summary
  }
`)

// Channel instances' lifecycle (registered, down, blocked), for what a
// strategy naming one shows of it.
export const DistributionChannelChangedSubscription = graphql(`
  subscription DistributionChannelChanged {
    distributionChannelChanged {
      instance
      status
    }
  }
`)

export const DistributionChannelsQuery = graphql(`
  query DistributionChannels {
    distributionChannels {
      ...DistributionChannelFields
    }
  }
`)

export const DistributionStrategyFields = graphql(`
  fragment DistributionStrategyFields on DistributionStrategy {
    id
    groupId
    operationId
    files {
      fileId
      grants
      file {
        ...OperationFileFields
      }
    }
    rolling
    perFile
    granted
    rules {
      path
      op
      value
    }
    rulesMatch
    channel
    distributor {
      ...DistributionChannelFields
    }
    params
    problems {
      key
      message
    }
    availableDownloads
    active
    activeUntil
    state
    createdBy {
      type
      id
      name
    }
    createdAt
    updatedAt
  }
`)

export const DistributionStrategiesQuery = graphql(`
  query DistributionStrategies($groupId: ID!) {
    distributionStrategies(groupId: $groupId) {
      ...DistributionStrategyFields
    }
  }
`)

export const CreateDistributionStrategyMutation = graphql(`
  mutation CreateDistributionStrategy($groupId: ID!, $input: DistributionStrategyInput!) {
    createDistributionStrategy(groupId: $groupId, input: $input) {
      ...DistributionStrategyFields
    }
  }
`)

export const UpdateDistributionStrategyMutation = graphql(`
  mutation UpdateDistributionStrategy($id: ID!, $input: DistributionStrategyPatch!) {
    updateDistributionStrategy(id: $id, input: $input) {
      ...DistributionStrategyFields
    }
  }
`)

export const AddDistributionStrategyFilesMutation = graphql(`
  mutation AddDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {
    addDistributionStrategyFiles(id: $id, fileIds: $fileIds) {
      ...DistributionStrategyFields
    }
  }
`)

export const RemoveDistributionStrategyFilesMutation = graphql(`
  mutation RemoveDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {
    removeDistributionStrategyFiles(id: $id, fileIds: $fileIds) {
      ...DistributionStrategyFields
    }
  }
`)

export const DeleteDistributionStrategyMutation = graphql(`
  mutation DeleteDistributionStrategy($id: ID!) {
    deleteDistributionStrategy(id: $id)
  }
`)

// A group's distribution records: every fetch of its files' strategies core
// decided, granted or refused, with who it was for (docs:
// contracts/file-distribution, What core records).
export const DistributionRecordFields = graphql(`
  fragment DistributionRecordFields on DistributionRecord {
    id
    fileId
    fileName
    strategyId
    channel
    channelKind
    outcome
    reason
    reasonDetail
    downloadsLeft
    address
    details
    createdAt
  }
`)

export const DistributionRecordsQuery = graphql(`
  query DistributionRecords(
    $groupId: ID!
    $outcome: DistributionOutcome
    $fileIds: [ID!]
    $channels: [String!]
    $search: String
    $first: Int
    $after: String
  ) {
    distributionRecords(
      groupId: $groupId
      outcome: $outcome
      fileIds: $fileIds
      channels: $channels
      search: $search
      first: $first
      after: $after
    ) {
      edges {
        node {
          ...DistributionRecordFields
        }
        cursor
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
    }
  }
`)

export const DistributionRecordFacetsQuery = graphql(`
  query DistributionRecordFacets($groupId: ID!) {
    distributionRecordFacets(groupId: $groupId) {
      files {
        fileId
        fileName
        records
      }
      channels {
        channel
        channelKind
        records
      }
    }
  }
`)
