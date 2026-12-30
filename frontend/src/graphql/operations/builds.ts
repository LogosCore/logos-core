import { graphql } from "@/graphql/gql"

export const BuildSchemaFields = graphql(`
  fragment BuildSchemaFields on BuildSchema {
    version
    crypto
    persistedSessions
    failover
    maxTasks
    compression
    errorCodesPerBuild
    dynamicCommands {
      add
      remove
      removePrepare
    }
    helloHook {
      required
      rehello
      timeout
      apiScopes
    }
    fields {
      ...ModuleFieldDefFields
    }
    metadata {
      ...ModuleFieldDefFields
    }
    channels {
      moduleName
      num
      versions
      kinds {
        kind
        fields {
          ...ModuleFieldDefFields
        }
      }
    }
    targets {
      id
      kind
      label
      description
      format
      platforms
      platformFrom
      traits
      optionalTraits
      inputs {
        key
        label
        description
        required
        multiple
        maxItems
        allowFiles
        requireBuildFilename
        acceptFiles
        maxFileSize
        fileMetadata {
          ...ModuleFieldDefFields
        }
        accepts {
          formats
          platforms
          traits
          excludeTraits
          metadata
        }
      }
      fields {
        ...ModuleFieldDefFields
      }
      metadata {
        ...ModuleFieldDefFields
      }
      channels {
        moduleName
        versions
        kinds
      }
      hasCommandLoader
      dynamicCommands {
        add
        remove
        removePrepare
      }
      helloHook {
        required
        rehello
        timeout
        apiScopes
      }
    }
    commands {
      id
      op
      label
      description
      targets
      platforms
      default
      required
      legacy
      action
      kinds
      composite
      uses
      dynamicAddTargets
      dynamicRemoveTargets
      params {
        ...ModuleFieldDefFields
      }
    }
    factoryCommands {
      id
      label
      description
      result
      params {
        ...ModuleFieldDefFields
      }
    }
    errorCodes {
      code
      label
      description
      fixed
    }
  }
`)

export const BuildFileFields = graphql(`
  fragment BuildFileFields on BuildFile {
    id
    operationId
    name
    size
    sha256
    mediaType
    createdAt
  }
`)

export const BuildRecipeFields = graphql(`
  fragment BuildRecipeFields on BuildRecipe {
    id
    name
    description
    ownerUserId
    ownerUsername
    createdAt
    updatedAt
    nodes {
      id
      kind
      label
      positionX
      positionY
      moduleName
      target
      schemaVersion
      platform
      values
      askFields
      commands
      askCommands
      compression
      uniqueErrorCodes
      commandLoader
      maxTasks
      failover
      allowFiles
      accepts {
        formats
        platforms
        traits
        excludeTraits
        metadata
      }
    }
    edges {
      id
      sourceNodeId
      targetNodeId
      targetSlot
      position
      fileName
      askFileName
    }
  }
`)

export const BuildFields = graphql(`
  fragment BuildFields on Build {
    id
    operationId
    persistedSession
    description
    moduleName
    target
    kind
    platform
    schemaVersion
    state
    allowNewSessions
    pinnedInstance
    instance
    factoryVersion
    recipeSnapshot {
      recipeId
      recipeName
      nodes {
        id
        kind
        label
        positionX
        positionY
        moduleName
        target
        schemaVersion
        platform
        values
        askFields
        commands
        askCommands
        compression
        uniqueErrorCodes
        commandLoader
        maxTasks
        failover
        allowFiles
        accepts {
          formats
          platforms
          traits
          excludeTraits
          metadata
        }
      }
      edges {
        id
        sourceNodeId
        targetNodeId
        targetSlot
        position
        fileName
        askFileName
      }
    }
    inputs {
      key
      source
      buildId
      fileId
      description
      moduleName
      target
      filename
      size
      sha256
      mediaType
      format
      platform
      traits
      metadata
      metadataFields {
        ...ModuleFieldDefFields
      }
      buildDeleted
    }
    stages {
      id
      label
      core
      state
      message
      startedAt
      finishedAt
    }
    artifact {
      filename
      size
      sha256
      mediaType
      format
      platform
      traits
      metadata
      metadataFields {
        ...ModuleFieldDefFields
      }
      deleted
    }
    sidecars {
      key
      filename
      size
      sha256
      mediaType
    }
    error {
      code
      message
    }
    createdBy {
      type
      id
      name
    }
    createdAt
    startedAt
    finishedAt
    deadline
  }
`)

export const FactoryKindsQuery = graphql(`
  query FactoryKinds {
    factoryKinds {
      moduleName
      icon
      iconLight
      instances {
        instance
        version
        dev
        schemaVersion
        current
        commands
        schema {
          ...BuildSchemaFields
        }
      }
      schema {
        ...BuildSchemaFields
      }
    }
  }
`)

export const BuildFilesQuery = graphql(`
  query BuildFiles($operationId: ID!) {
    buildFiles(operationId: $operationId) {
      ...BuildFileFields
    }
  }
`)

export const BuildsQuery = graphql(`
  query Builds(
    $operationId: ID!
    $search: String
    $states: [BuildState!]
    $moduleNames: [String!]
    $targets: [String!]
    $platforms: [String!]
    $kinds: [String!]
    $first: Int
    $after: String
  ) {
    builds(
      operationId: $operationId
      search: $search
      states: $states
      moduleNames: $moduleNames
      targets: $targets
      platforms: $platforms
      kinds: $kinds
      first: $first
      after: $after
    ) {
      edges {
        node {
          ...BuildFields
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

export const BuildCandidatesQuery = graphql(`
  query BuildCandidates($operationId: ID!, $first: Int) {
    builds(operationId: $operationId, states: [SUCCEEDED], first: $first) {
      nodes {
        id
        description
        moduleName
        target
        kind
        platform
        createdAt
        artifact {
          filename
          size
          format
          platform
          traits
          metadata
          deleted
        }
      }
    }
  }
`)

export const BuildQuery = graphql(`
  query Build($id: ID!) {
    build(id: $id) {
      ...BuildFields
      bundledInto {
        id
        description
        moduleName
        target
        kind
        platform
        state
        format
        filename
        createdAt
      }
      values
      commands
      connections
      connectionDescriptions
      failover
      maxTasks
      compression
      errorCodes {
        exitCode
        code
        label
        description
        fixed
      }
      uniqueErrorCodes
      commandLoader
      crypto
      envelope
      codec
      warnings
      cancelledBy {
        type
        id
        name
      }
    }
  }
`)

// A page of a build's log, from a cursor: the Pipeline tab polls it while
// the build runs, asking only for what came since.
export const BuildLogQuery = graphql(`
  query BuildLog($id: ID!, $after: Int) {
    buildLog(id: $id, after: $after) {
      live
      cursor
      more
      trimmed
      lines {
        step
        at
        text
        missing
      }
    }
  }
`)

// What core sent the factory, fetched apart: the JSON tab's Sent to factory
// view asks for it, so the build's own query (polled while it runs) does not
// carry it.
export const BuildRequestQuery = graphql(`
  query BuildRequest($id: ID!) {
    build(id: $id) {
      id
      request
      instance
      startedAt
    }
  }
`)

export const CreateBuildMutation = graphql(`
  mutation CreateBuild($operationId: ID!, $input: BuildInput!) {
    createBuild(operationId: $operationId, input: $input) {
      ...BuildFields
    }
  }
`)

export const CancelBuildMutation = graphql(`
  mutation CancelBuild($id: ID!) {
    cancelBuild(id: $id) {
      ...BuildFields
    }
  }
`)

export const DeleteBuildMutation = graphql(`
  mutation DeleteBuild($id: ID!) {
    deleteBuild(id: $id)
  }
`)

export const DeleteBuildsMutation = graphql(`
  mutation DeleteBuilds($operationId: ID!, $ids: [ID!], $matching: BuildMatchInput) {
    deleteBuilds(operationId: $operationId, ids: $ids, matching: $matching)
  }
`)

export const UpdateBuildDescriptionMutation = graphql(`
  mutation UpdateBuildDescription($id: ID!, $description: String!) {
    updateBuildDescription(id: $id, description: $description) {
      ...BuildFields
    }
  }
`)

export const SetBuildAllowNewSessionsMutation = graphql(`
  mutation SetBuildAllowNewSessions($id: ID!, $allow: Boolean!) {
    setBuildAllowNewSessions(id: $id, allow: $allow) {
      ...BuildFields
    }
  }
`)

export const DeleteBuildArtifactMutation = graphql(`
  mutation DeleteBuildArtifact($id: ID!) {
    deleteBuildArtifact(id: $id) {
      ...BuildFields
    }
  }
`)

// An operation's builds as they change (in place of polling them).
export const BuildChangedSubscription = graphql(`
  subscription BuildChanged($operationId: ID!) {
    buildChanged(operationId: $operationId) {
      buildId
      operationId
      deleted
    }
  }
`)

export const BuildRecipesQuery = graphql(`
  query BuildRecipes($search: String) {
    buildRecipes(search: $search) {
      ...BuildRecipeFields
    }
  }
`)

export const BuildRecipeQuery = graphql(`
  query BuildRecipe($id: ID!) {
    buildRecipe(id: $id) {
      ...BuildRecipeFields
    }
  }
`)

export const CreateBuildRecipeMutation = graphql(`
  mutation CreateBuildRecipe($input: BuildRecipeInput!) {
    createBuildRecipe(input: $input) {
      ...BuildRecipeFields
    }
  }
`)

export const UpdateBuildRecipeMutation = graphql(`
  mutation UpdateBuildRecipe($id: ID!, $input: BuildRecipeInput!) {
    updateBuildRecipe(id: $id, input: $input) {
      ...BuildRecipeFields
    }
  }
`)

export const DeleteBuildRecipeMutation = graphql(`
  mutation DeleteBuildRecipe($id: ID!) {
    deleteBuildRecipe(id: $id)
  }
`)

export const RunBuildRecipeMutation = graphql(`
  mutation RunBuildRecipe($operationId: ID!, $input: RunBuildRecipeInput!) {
    runBuildRecipe(operationId: $operationId, input: $input) {
      bundleBuild {
        ...BuildFields
      }
      minionBuilds {
        ...BuildFields
      }
    }
  }
`)
