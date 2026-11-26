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
    createdAt
    updatedAt
  }
`)

export const OperationFileGroupsQuery = graphql(`
  query OperationFileGroups($operationId: ID!, $search: String, $first: Int, $after: String) {
    operationFileGroups(operationId: $operationId, search: $search, first: $first, after: $after) {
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

export const RenameOperationFileGroupMutation = graphql(`
  mutation RenameOperationFileGroup($id: ID!, $name: String!) {
    renameOperationFileGroup(id: $id, name: $name) {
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
      operationId
      groupId
      fileId
    }
  }
`)
