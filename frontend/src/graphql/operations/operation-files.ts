import { graphql } from "@/graphql/gql"

// The files operators keep in an operation (the Files page). Their bytes go
// up and down over REST: POST /api/v1/operation-files, GET …/{id}.

export const OperationFileFields = graphql(`
  fragment OperationFileFields on OperationFile {
    id
    operationId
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

export const OperationFilesQuery = graphql(`
  query OperationFiles($operationId: ID!, $search: String, $first: Int, $after: String) {
    operationFiles(operationId: $operationId, search: $search, first: $first, after: $after) {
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

export const RenameOperationFileMutation = graphql(`
  mutation RenameOperationFile($id: ID!, $name: String!) {
    renameOperationFile(id: $id, name: $name) {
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
      fileId
      operationId
    }
  }
`)
