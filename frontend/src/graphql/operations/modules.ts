import { graphql } from "@/graphql/gql"

export const ModuleFields = graphql(`
  fragment ModuleFields on Module {
    instance
    type
    name
    version
    description
    icon
    iconLight
    status
    lastStatus
    registeredAt
    lastHeartbeatAt
    deregisteredAt
    deregisterReason
    declaredDeadAt
    blockedAt
    blockedBy {
      type
      id
      name
    }
    blockReason
    brokerAuth
    brokerUser
  }
`)

export const ModulesQuery = graphql(`
  query Modules($search: String, $status: [ModuleStatus!], $type: [String!], $first: Int, $after: String) {
    modules(search: $search, status: $status, type: $type, first: $first, after: $after) {
      edges {
        node {
          ...ModuleFields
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

export const BlockModuleMutation = graphql(`
  mutation BlockModule($instance: ID!, $reason: String) {
    blockModule(instance: $instance, reason: $reason) {
      ...ModuleFields
    }
  }
`)

export const UnblockModuleMutation = graphql(`
  mutation UnblockModule($instance: ID!) {
    unblockModule(instance: $instance) {
      ...ModuleFields
    }
  }
`)

export const DeleteModuleMutation = graphql(`
  mutation DeleteModule($instance: ID!) {
    deleteModule(instance: $instance)
  }
`)

// Real-time subscription — streams module lifecycle changes (registered /
// deregistered / dead). Admin-only (gated by module:read). The server includes
// the full Module row on every event.
export const ModuleChangedSubscription = graphql(`
  subscription ModuleChanged {
    moduleChanged {
      action
      kind
      instance
      module {
        ...ModuleFields
      }
    }
  }
`)

// --- Module management (detail page) ---

export const ModuleFieldDefFields = graphql(`
  fragment ModuleFieldDefFields on ModuleField {
    key
    num
    type
    label
    description
    group
    order
    unit
    placeholder
    format
    required
    default
    min
    max
    pattern
    maxLength
    keyPattern
    maxItems
    options {
      value
      label
      description
    }
    accept
    maxSize
    when {
      key
      values
    }
    advanced
    platforms
  }
`)

export const ModuleDetailFields = graphql(`
  fragment ModuleDetailFields on Module {
    ...ModuleFields
    management {
      schemaVersion
      revision
      appliedRevision
      syncState
      lastApplyError
      capabilities
      properties {
        field {
          ...ModuleFieldDefFields
        }
        apply
        effective
        source
        value
        isSet
        rejectedReason
        restartRequired
      }
      actions {
        name
        label
        description
        risk
        confirm
        timeoutSeconds
        available
        unavailableReason
        params {
          ...ModuleFieldDefFields
        }
      }
      status {
        key
        type
        label
        description
        unit
        value
        alert
      }
    }
    connection {
      version
      kinds {
        kind
        agentless
        fields {
          ...ModuleFieldDefFields
        }
        target {
          ...ModuleFieldDefFields
        }
      }
    }
    build {
      ...BuildSchemaFields
    }
    credential {
      ...ModuleCredentialFields
    }
  }
`)

export const ModuleQuery = graphql(`
  query Module($instance: ID!) {
    module(instance: $instance) {
      ...ModuleDetailFields
    }
  }
`)

export const ModuleActionInvocationFields = graphql(`
  fragment ModuleActionInvocationFields on ModuleActionInvocation {
    id
    instance
    action
    params
    status
    result
    error
    actor {
      type
      id
      name
    }
    startedAt
    finishedAt
  }
`)

export const ModuleActionInvocationsQuery = graphql(`
  query ModuleActionInvocations($instance: ID!, $limit: Int) {
    moduleActionInvocations(instance: $instance, limit: $limit) {
      ...ModuleActionInvocationFields
    }
  }
`)

export const ModuleConfigChangesQuery = graphql(`
  query ModuleConfigChanges($instance: ID!, $limit: Int) {
    moduleConfigChanges(instance: $instance, limit: $limit) {
      id
      instance
      revision
      changes {
        key
        old
        new
      }
      actor {
        type
        id
        name
      }
      at
    }
  }
`)

export const UpdateModuleConfigMutation = graphql(`
  mutation UpdateModuleConfig(
    $instance: ID!
    $values: [ModuleConfigValueInput!]!
    $expectedRevision: Int!
  ) {
    updateModuleConfig(
      instance: $instance
      values: $values
      expectedRevision: $expectedRevision
    ) {
      ...ModuleDetailFields
    }
  }
`)

export const InvokeModuleActionMutation = graphql(`
  mutation InvokeModuleAction($instance: ID!, $action: String!, $params: JSON) {
    invokeModuleAction(instance: $instance, action: $action, params: $params) {
      ...ModuleActionInvocationFields
    }
  }
`)

export const ModuleLogsSubscription = graphql(`
  subscription ModuleLogs($instance: ID!, $minLevel: ModuleLogLevel) {
    moduleLogs(instance: $instance, minLevel: $minLevel) {
      backlog
      dropped
      lost
      state
      reason
      records {
        time
        level
        message
        attrs
      }
    }
  }
`)

// --- Per-module RabbitMQ credentials ---

export const ModuleCredentialFields = graphql(`
  fragment ModuleCredentialFields on ModuleCredential {
    instance
    moduleType
    username
    status
    createdBy {
      type
      id
      name
    }
    createdAt
    rotatedAt
    rotatedBy {
      type
      id
      name
    }
    lastUsedAt
    lastSyncedAt
    lastSyncError
  }
`)

export const ModuleBrokerConfigQuery = graphql(`
  query ModuleBrokerConfig {
    moduleBrokerConfig {
      authMode
      vhost
    }
  }
`)

export const ModuleCredentialsQuery = graphql(`
  query ModuleCredentials($moduleType: String, $search: String) {
    moduleCredentials(moduleType: $moduleType, search: $search) {
      ...ModuleCredentialFields
    }
  }
`)

export const CreateModuleCredentialMutation = graphql(`
  mutation CreateModuleCredential($moduleType: String!, $instance: ID!) {
    createModuleCredential(moduleType: $moduleType, instance: $instance) {
      credential {
        ...ModuleCredentialFields
      }
      password
      vhost
    }
  }
`)

export const RotateModuleCredentialMutation = graphql(`
  mutation RotateModuleCredential($instance: ID!, $disconnect: Boolean) {
    rotateModuleCredential(instance: $instance, disconnect: $disconnect) {
      credential {
        ...ModuleCredentialFields
      }
      password
      vhost
    }
  }
`)

export const RevokeModuleCredentialMutation = graphql(`
  mutation RevokeModuleCredential($instance: ID!) {
    revokeModuleCredential(instance: $instance)
  }
`)

export const SyncModuleCredentialsMutation = graphql(`
  mutation SyncModuleCredentials {
    syncModuleCredentials {
      total
      synced
      failed
    }
  }
`)
