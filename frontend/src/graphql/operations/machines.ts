import { graphql } from "@/graphql/gql"

export const MachineFields = graphql(`
  fragment MachineFields on Machine {
    id
    rev
    operationId
    machineKey
    hostname
    description
    os
    emoji
    icon
    color
    interfaces {
      name
      mac
      addresses
    }
    routes {
      destination
      gateway
      interface
    }
    logins {
      user
      from
      tty
      lastSeen
      count
    }
    createdBy {
      id
      username
    }
    createdAt
    updatedAt
  }
`)

export const MachinesQuery = graphql(`
  query Machines(
    $operationId: ID!
    $search: String
    $sortBy: MachineSortField
    $sortDirection: SortDirection
    $first: Int
    $after: String
  ) {
    machines(
      operationId: $operationId
      search: $search
      sortBy: $sortBy
      sortDirection: $sortDirection
      first: $first
      after: $after
    ) {
      edges {
        node {
          ...MachineFields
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

export const MachineQuery = graphql(`
  query Machine($id: ID!) {
    machine(id: $id) {
      ...MachineFields
    }
  }
`)

export const SessionMachineQuery = graphql(`
  query SessionMachine($sessionId: ID!) {
    sessionMachine(sessionId: $sessionId) {
      ...MachineFields
    }
  }
`)

export const MachineSessionsQuery = graphql(`
  query MachineSessions($machineId: ID!) {
    machineSessions(machineId: $machineId) {
      id
      number
      host
      user
      state
      connected
      archived
      connKind
      lateAt
      lostAt
      lastSeenAt
    }
  }
`)

export const CreateMachineMutation = graphql(`
  mutation CreateMachine($operationId: ID!, $input: CreateMachineInput!) {
    createMachine(operationId: $operationId, input: $input) {
      ...MachineFields
    }
  }
`)

export const UpdateMachineMutation = graphql(`
  mutation UpdateMachine($id: ID!, $input: UpdateMachineInput!) {
    updateMachine(id: $id, input: $input) {
      ...MachineFields
    }
  }
`)

export const DeleteMachineMutation = graphql(`
  mutation DeleteMachine($id: ID!) {
    deleteMachine(id: $id)
  }
`)

export const MachineChangedSubscription = graphql(`
  subscription MachineChanged($operationId: ID!) {
    machineChanged(operationId: $operationId) {
      action
      machineId
      machine {
        ...MachineFields
      }
    }
  }
`)

export const ParseMachineImportQuery = graphql(`
  query ParseMachineImport($text: String!) {
    parseMachineImport(text: $text) {
      command
      commandError
      hostname
      errorCount
      usedCount
      skippedCount
      lines {
        raw
        error
        segments {
          text
          role
        }
      }
      interfaces {
        name
        mac
        addresses
      }
      routes {
        destination
        gateway
        interface
      }
      logins {
        user
        from
        tty
        lastSeen
        count
      }
    }
  }
`)
