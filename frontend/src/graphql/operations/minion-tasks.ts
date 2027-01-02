import { graphql } from "@/graphql/gql"

// A file core keeps for a task: a download's, a screenshot's picture, one a
// factory command's result named (MinionTask.files).
export const MinionFileFields = graphql(`
  fragment MinionFileFields on MinionFile {
    id
    name
    kind
    size
    received
    sha256
    state
    err
    contentType
    doneAt
    width
    height
    display
    thumb
    createdAt
    deletedAt
    deletedBy
    deletedByName
    deletedReason
  }
`)

// The commands operators give a session's minion, and what it answered
// (core: minion_tasks.graphql). Lists and live updates carry a task without
// its output; the console reads the output of the task it shows
// (MinionTaskOutput) again as parts come.
export const MinionTaskFields = graphql(`
  fragment MinionTaskFields on MinionTask {
    id
    rev
    sessionId
    operationId
    command
    args
    issuedBy
    issuedByName
    issuedByAgent
    importantAt
    importantBy
    importantByName
    state
    queuedAt
    scheduledAt
    stopAt
    runFor
    approvalUntil
    decidedBy
    decidedByName
    decidedAt
    sentAt
    sendCount
    ackedAt
    startedAt
    doneAt
    cancelRequestedAt
    cancelReason
    ok
    exit
    err
    outputSize
    outputTruncated
    parts
    dataParts
    result
    action
    dataSize
    dataTruncated
    dataProblem
    missingParts
    feedbackErrors
    feedbackWarnings
    feedbackInfos
    feedbackIgnored
    recordings
    as {
      user
      domain
      integrity
      how
      credentialId
      taskId
      since
    }
    file {
      ...MinionFileFields
    }
    upload {
      fileId
      name
      size
      sha256
      acked
      state
      firstAckAt
      lastAckAt
      stream
      sized
      received
      uploaderState
      from
      attachedAt
      uploaderAt
    }
    stream {
      name
      size
      sent
      delivered
      state
      sha256
      announcedAt
      from
      attachedAt
      readerAt
    }
    delegate {
      held
      serves {
        moduleName
        versions
        kinds
      }
      stopIdle
      usedAt
      carried
      waiting
      connections {
        n
        moduleName
        kind
        peer
        openedAt
        session {
          id
          number
        }
      }
    }
    tunnel {
      port
      address
      front
      desktop
      login
      loginProblem
      reverse
      to
      path
      source
      tls
      program
      args
      rows
      cols
      socksBind
      cap
      bind
      listen
      bound
      udp
      listening
      stopsAt
      open
      streams
      maxStreams
      timeoutMs
      kept
      up
      down
      rttMs
      resendAfterMs
      routes
      vpnClients {
        id
        name
        user
        machine
        os
        arch
        version
        from
        since
        connected
        open
        streams
        up
        down
      }
    }
    parentId
    subtaskAs
    connectionText
    cleanup
    resultOf
    composite {
      status
      ownOp
      ownArgs
      ownEnd {
        state
        ok
        exit
        err
        at
      }
      subtasksUnderWay
      subtasksEnded
      phase
      timerAt
      silentSince
      stoppedAt
      calls
    }
    factory {
      module
      instance
      acceptedAt
      reportAt
      waiting
      waitingSince
      resultAt
    }
    resultDeletedAt
    resultDeletedBy
    resultDeletedByName
    resultDeletedReason
    comments {
      id
      authorId
      authorName
      authorAgent
      text
      createdAt
    }
  }
`)

// A tunnel task's streams, the latest first a page at a time: who reached
// what through its proxy (core: minion_tasks.graphql).
export const MinionTunnelStreamsQuery = graphql(`
  query MinionTunnelStreams($taskId: ID!, $last: Int, $before: String, $search: String, $state: String) {
    minionTunnelStreams(taskId: $taskId, last: $last, before: $before, search: $search, state: $state) {
      streams: nodes {
        stream
        client
        host
        port
        path
        udp
        kind
        program
        terminal
        exit
        came
        openedAt
        state
        result
        bound
        msg
        endedAt
        end
        up
        down
        resends
        probes
        windowUp
        windowDown
      }
      pageInfo {
        startCursor
      }
    }
  }
`)

export const RecordingFields = graphql(`
  fragment RecordingFields on Recording {
    id
    taskId
    sessionId
    machine
    number
    front
    format
    userId
    username
    client
    stream
    settings
    width
    height
    keys
    state
    startedAt
    endedAt
    durationMs
    size
    lost
    video
    videoSize
    videoError
    tracks {
      id
      kind
      codec
      label
      width
      height
      rate
      channels
    }
    end
    msg
    cleanedAt
    path
  }
`)

// A task's recordings, or a whole machine's, the latest first a page at a
// time (core: minion_tasks.graphql).
export const RecordingsQuery = graphql(`
  query Recordings($taskId: ID!, $last: Int, $before: String) {
    recordings(taskId: $taskId, last: $last, before: $before) {
      recordings: nodes {
        ...RecordingFields
      }
      pageInfo {
        startCursor
      }
    }
  }
`)

export const MachineRecordingsQuery = graphql(`
  query MachineRecordings($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {
    operationRecordings(operationId: $operationId, machine: $machine, sessionId: $sessionId, last: $last, before: $before) {
      recordings: nodes {
        ...RecordingFields
      }
      totalCount
      pageInfo {
        startCursor
      }
    }
  }
`)

export const MachineScreenshotsQuery = graphql(`
  query MachineScreenshots($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {
    minionFiles(operationId: $operationId, kind: "screenshot", machine: $machine, sessionId: $sessionId, last: $last, before: $before) {
      screenshots: nodes {
        ...MinionFileFields
        taskId
        sessionId
        machine
      }
      totalCount
      pageInfo {
        startCursor
      }
    }
  }
`)

// Deletes a recording that ended, its file with it.
export const DeleteRecordingMutation = graphql(`
  mutation DeleteRecording($id: ID!) {
    deleteRecording(id: $id)
  }
`)

export const DeleteScreenshotMutation = graphql(`
  mutation DeleteScreenshot($id: ID!) {
    deleteScreenshot(id: $id)
  }
`)

// The task the console shows: its output and data, and a factory command's
// task's files (none for another task, and none is read for it).
export const MinionTaskOutputQuery = graphql(`
  query MinionTaskOutput($id: ID!) {
    minionTask(id: $id) {
      id
      output
      outputUtf8
      data
      files {
        ...MinionFileFields
      }
    }
  }
`)

// A piece of a task's output read in every encoding core knows: the
// table an operator picks the session's encoding from.
export const MinionTaskOutputDecodingsQuery = graphql(`
  query MinionTaskOutputDecodings($id: ID!) {
    minionTask(id: $id) {
      id
      outputDecodings {
        encoding
        name
        text
        unreadable
      }
    }
  }
`)

// What its minion said of a task as feedback (the latest 20), read apart
// from its output: it comes with the session's feedback, not its parts.
export const MinionTaskFeedbackQuery = graphql(`
  query MinionTaskFeedback($id: ID!) {
    minionTask(id: $id) {
      id
      feedback {
        ...MinionFeedbackFields
      }
    }
  }
`)

export const MinionFileStringsQuery = graphql(`
  query MinionFileStrings($fileId: ID!, $after: String, $first: Int, $minLength: Int, $encoding: String, $search: String) {
    minionFileStrings(fileId: $fileId, after: $after, first: $first, minLength: $minLength, encoding: $encoding, search: $search) {
      strings: nodes {
        offset
        length
        encoding
        text
      }
      next
      done
      readTo
    }
  }
`)

// A session's tasks, a page at a time, as core searches them (each task's
// line as the console shows it), keeps the ones marked important, and a
// composite command's task with its subtasks alone.
export const MinionTasksQuery = graphql(`
  query MinionTasks($sessionId: ID!, $last: Int, $before: String, $search: String, $important: Boolean, $composite: ID) {
    minionTasks(sessionId: $sessionId, last: $last, before: $before, search: $search, important: $important, composite: $composite) {
      tasks: nodes {
        ...MinionTaskFields
      }
      pageInfo {
        startCursor
      }
    }
  }
`)

export const MinionTaskImportantCountQuery = graphql(`
  query MinionTaskImportantCount($sessionId: ID!) {
    minionTaskImportantCount(sessionId: $sessionId)
  }
`)

export const MinionTaskDaysQuery = graphql(`
  query MinionTaskDays($sessionId: ID!, $timezone: String!, $search: String, $important: Boolean, $composite: ID) {
    minionTaskDays(sessionId: $sessionId, timezone: $timezone, search: $search, important: $important, composite: $composite)
  }
`)

// The task as core keeps it, for the console's JSON tab (debugging).
export const MinionTaskDocumentQuery = graphql(`
  query MinionTaskDocument($id: ID!) {
    minionTask(id: $id) {
      id
      document
    }
  }
`)

export const MinionSessionCommandsQuery = graphql(`
  query MinionSessionCommands($sessionId: ID!) {
    minionSessionCommands(sessionId: $sessionId) {
      id
      label
      description
      required
      legacy
      result
      action
      kinds
      composite
      uses
      factory
      schedulable
      stoppable
      params {
        ...ModuleFieldDefFields
      }
      rowActions {
        id
        label
        command
        mode
        params {
          param
          columns
        }
      }
    }
  }
`)

// The settings a desktop of a front opens with, picked each time one opens.
export const MinionDesktopSettingsQuery = graphql(`
  query MinionDesktopSettings($front: String!) {
    minionDesktopSettings(front: $front) {
      ...ModuleFieldDefFields
    }
  }
`)

export const QueueMinionTaskMutation = graphql(`
  mutation QueueMinionTask(
    $sessionId: ID!
    $command: String!
    $args: JSON
    $at: DateTime
    $stopAt: DateTime
    $runFor: String
    $comment: String
  ) {
    queueMinionTask(sessionId: $sessionId, command: $command, args: $args, at: $at, stopAt: $stopAt, runFor: $runFor, comment: $comment) {
      ...MinionTaskFields
    }
  }
`)

// Lets a task an agent gave, awaiting approval, go on.
export const ApproveMinionTaskMutation = graphql(`
  mutation ApproveMinionTask($id: ID!) {
    approveMinionTask(id: $id) {
      ...MinionTaskFields
    }
  }
`)

// Cancels a task an agent gave, awaiting approval.
export const RejectMinionTaskMutation = graphql(`
  mutation RejectMinionTask($id: ID!, $comment: String) {
    rejectMinionTask(id: $id, comment: $comment) {
      ...MinionTaskFields
    }
  }
`)

// Takes a scheduled task on at once, its time dropped.
export const RunMinionTaskNowMutation = graphql(`
  mutation RunMinionTaskNow($id: ID!) {
    runMinionTaskNow(id: $id) {
      ...MinionTaskFields
    }
  }
`)

export const CancelMinionTaskMutation = graphql(`
  mutation CancelMinionTask($id: ID!) {
    cancelMinionTask(id: $id) {
      ...MinionTaskFields
    }
  }
`)

// Sets, updates, or clears an open task's scheduled stop.
export const SetMinionTaskStopMutation = graphql(`
  mutation SetMinionTaskStop($id: ID!, $stopAt: DateTime, $runFor: String) {
    setMinionTaskStop(id: $id, stopAt: $stopAt, runFor: $runFor) {
      ...MinionTaskFields
    }
  }
`)

// Cuts a running media stream's recording: what it holds so far becomes a
// recording of its own, and the stream records on in the next (its number).
export const CutMediaRecordingMutation = graphql(`
  mutation CutMediaRecording($taskId: ID!) {
    cutMediaRecording(taskId: $taskId)
  }
`)

// Marks a task important for the team, or no longer.
export const SetMinionTaskImportantMutation = graphql(`
  mutation SetMinionTaskImportant($id: ID!, $important: Boolean!) {
    setMinionTaskImportant(id: $id, important: $important) {
      ...MinionTaskFields
    }
  }
`)

export const AddMinionTaskCommentMutation = graphql(`
  mutation AddMinionTaskComment($id: ID!, $text: String!) {
    addMinionTaskComment(id: $id, text: $text) {
      ...MinionTaskFields
    }
  }
`)

// A running tunnel's bandwidth cap, bytes a second each way (0: none). The
// task's live updates bring the tunnel as it is then: its id is enough.
export const SetMinionTunnelCapMutation = graphql(`
  mutation SetMinionTunnelCap($taskId: ID!, $cap: Int!) {
    setMinionTunnelCap(taskId: $taskId, cap: $cap) {
      id
    }
  }
`)

// A running VPN tunnel's routes (docs: contracts/vpn-front): its clients
// take them at once; the task's live updates bring them.
export const SetMinionTunnelRoutesMutation = graphql(`
  mutation SetMinionTunnelRoutes($taskId: ID!, $routes: [String!]!) {
    setMinionTunnelRoutes(taskId: $taskId, routes: $routes) {
      id
    }
  }
`)

// A key for one client of a running VPN tunnel, the caller's: logos-vpn
// connects with it once, within lapsesAt.
export const CreateMinionVPNKeyMutation = graphql(`
  mutation CreateMinionVPNKey($taskId: ID!) {
    createMinionVPNKey(taskId: $taskId) {
      key
      lapsesAt
    }
  }
`)

// Ends a client of a VPN tunnel.
export const DisconnectMinionVPNClientMutation = graphql(`
  mutation DisconnectMinionVPNClient($taskId: ID!, $client: ID!) {
    disconnectMinionVPNClient(taskId: $taskId, client: $client) {
      id
    }
  }
`)

export const MinionStreamLinkMutation = graphql(`
  mutation MinionStreamLink($taskId: ID!) {
    minionStreamLink(taskId: $taskId) {
      path
      expiresAt
    }
  }
`)

export const MinionTaskChangedSubscription = graphql(`
  subscription MinionTaskChanged($sessionId: ID!) {
    minionTaskChanged(sessionId: $sessionId) {
      ...MinionTaskFields
    }
  }
`)

export const MinionSessionCommandCatalogQuery = graphql(`
  query MinionSessionCommandCatalog($sessionId: ID!) {
    minionSessionCommandCatalog(sessionId: $sessionId) {
      commandLoader
      supportsAdd
      supportsRemove
      commandsChangedAt
      commands {
        id
        op
        label
        description
        required
        composite
        uses
        loaded
        inBuild
        canLoad
        canUnload
        unloadBlockedReason
        pendingAction
        pendingTaskId
      }
    }
  }
`)

export const LoadMinionSessionCommandsMutation = graphql(`
  mutation LoadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {
    loadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {
      ...MinionTaskFields
    }
  }
`)

export const UnloadMinionSessionCommandsMutation = graphql(`
  mutation UnloadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {
    unloadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {
      ...MinionTaskFields
    }
  }
`)

// A process_list task's processes, a page at a time, ordered and searched by
// core (docs: Task Results and Actions, process_list).
export const MinionTaskProcessesQuery = graphql(`
  query MinionTaskProcesses(
    $taskId: ID!
    $search: String
    $sortBy: MinionProcessOrder
    $sortDirection: SortDirection
    $first: Int
    $after: String
    $fold: MinionProcessFold
    $flip: [Int!]
  ) {
    minionTaskProcesses(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after, fold: $fold, flip: $flip) {
      edges {
        cursor
        node {
          pid
          ppid
          name
          path
          cmdline
          user
          started
          session
          integrity
          arch
          threads
          memory
          cpuTime
          state
          depth
          children
          minion
          context
          last
          guides
          hidden
          stem
          mark {
            color
            icon
            emoji
            builtin
          }
          builtinMark
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
      sep
      systemTrees
    }
  }
`)

// A table task's table (docs: Task Results and Actions, table): its title,
// its columns and a page of its rows, searched and sorted by core.
export const MinionTaskTableQuery = graphql(`
  query MinionTaskTable($taskId: ID!, $search: String, $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {
    minionTaskTable(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after) {
      title
      columns {
        key
        label
        type
        unit
      }
      edges {
        cursor
        node {
          index
          cells
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
      whole
    }
  }
`)

// An event sequence task's sequence: its title, types and counts (docs:
// Task Results and Actions, event_sequence).
export const MinionTaskEventSequenceQuery = graphql(`
  query MinionTaskEventSequence($taskId: ID!) {
    minionTaskEventSequence(taskId: $taskId) {
      title
      types {
        key
        label
        fields {
          key
          label
          type
          unit
        }
      }
      total
      droppedByCore
      droppedByMinion
      problem
      whole
    }
  }
`)

// A page of its events, the latest first (or the oldest), filtered by core.
export const MinionTaskEventsQuery = graphql(`
  query MinionTaskEvents(
    $taskId: ID!
    $from: Int
    $to: Int
    $search: String
    $sortDirection: SortDirection
    $first: Int
    $after: String
  ) {
    minionTaskEvents(
      taskId: $taskId
      from: $from
      to: $to
      search: $search
      sortDirection: $sortDirection
      first: $first
      after: $after
    ) {
      edges {
        cursor
        node {
          seq
          index
          time
          type
          cells
          problem
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
    }
  }
`)

// Marks the processes of a name for the caller alone, in every process list
// (core matches the name whatever its case): a mark as a session's, in place
// of the name's built-in one; null clears it (the built-in one hidden too).
export const SetMinionProcessMarkMutation = graphql(`
  mutation SetMinionProcessMark($name: String!, $mark: MinionSessionMarkInput) {
    setMinionProcessMark(name: $name, mark: $mark) {
      color
      icon
      emoji
      builtin
    }
  }
`)

// Goes back to a name's built-in mark: the caller's own, or their clearing,
// taken away.
export const ResetMinionProcessMarkMutation = graphql(`
  mutation ResetMinionProcessMark($name: String!) {
    resetMinionProcessMark(name: $name) {
      color
      icon
      emoji
      builtin
    }
  }
`)

export const DeleteMinionTaskResultMutation = graphql(`
  mutation DeleteMinionTaskResult($id: ID!, $reason: String!) {
    deleteMinionTaskResult(id: $id, reason: $reason) {
      ...MinionTaskFields
    }
  }
`)
