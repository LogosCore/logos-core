/* eslint-disable */
import * as types from './graphql';



/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  fragment AgentActionFields on AgentAction {\n    id\n    agentKeyId\n    agentName\n    tool\n    write\n    outcome\n    error\n    arguments\n    durationMs\n    occurredAt\n    operation {\n      id\n      name\n    }\n  }\n": typeof types.AgentActionFieldsFragmentDoc,
    "\n  query MyAgentActions(\n    $agentKeyId: ID\n    $operationId: ID\n    $writesOnly: Boolean\n    $outcomes: [AgentActionOutcome!]\n    $first: Int\n    $after: String\n  ) {\n    myAgentActions(\n      agentKeyId: $agentKeyId\n      operationId: $operationId\n      writesOnly: $writesOnly\n      outcomes: $outcomes\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...AgentActionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MyAgentActionsDocument,
    "\n  query MyAgentActivitySummary {\n    myAgentActivitySummary {\n      agentKeyId\n      agentName\n      actions\n      operations\n      lastSeen\n    }\n  }\n": typeof types.MyAgentActivitySummaryDocument,
    "\n  subscription MyAgentActionOccurred {\n    myAgentActionOccurred {\n      agentKeyId\n      agentName\n      tool\n      write\n      outcome\n      operationId\n    }\n  }\n": typeof types.MyAgentActionOccurredDocument,
    "\n  subscription AgentActivity($operationId: ID!) {\n    agentActivity(operationId: $operationId) {\n      operationId\n      agentKeyId\n      agentName\n      agentLabel\n      ownerUserId\n      tool\n      write\n      outcome\n      summary\n    }\n  }\n": typeof types.AgentActivityDocument,
    "\n  fragment AgentKeyFields on AgentKey {\n    id\n    keyId\n    name\n    enabled\n    maxRole\n    allowWrites\n    allowCommands\n    approveCommands\n    allowTunnels\n    commands\n    operationScopes {\n      id\n      name\n    }\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n": typeof types.AgentKeyFieldsFragmentDoc,
    "\n  query MyAgentKeys {\n    myAgentKeys {\n      ...AgentKeyFields\n    }\n  }\n": typeof types.MyAgentKeysDocument,
    "\n  mutation CreateAgentKey($input: CreateAgentKeyInput!) {\n    createAgentKey(input: $input) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n": typeof types.CreateAgentKeyDocument,
    "\n  mutation RegenerateAgentKey($id: ID!) {\n    regenerateAgentKey(id: $id) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n": typeof types.RegenerateAgentKeyDocument,
    "\n  mutation UpdateAgentKey($id: ID!, $input: UpdateAgentKeyInput!) {\n    updateAgentKey(id: $id, input: $input) {\n      ...AgentKeyFields\n    }\n  }\n": typeof types.UpdateAgentKeyDocument,
    "\n  mutation SetAgentKeyEnabled($id: ID!, $enabled: Boolean!) {\n    setAgentKeyEnabled(id: $id, enabled: $enabled) {\n      ...AgentKeyFields\n    }\n  }\n": typeof types.SetAgentKeyEnabledDocument,
    "\n  mutation DeleteAgentKey($id: ID!) {\n    deleteAgentKey(id: $id)\n  }\n": typeof types.DeleteAgentKeyDocument,
    "\n  query AgentKeyOperations($search: String, $first: Int, $after: String) {\n    operations(search: $search, first: $first, after: $after, member: true, sortBy: NAME, sortDirection: ASC) {\n      edges {\n        node {\n          id\n          name\n          members {\n            role\n            user {\n              id\n            }\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.AgentKeyOperationsDocument,
    "\n  fragment APIKeyFields on APIKey {\n    id\n    keyId\n    enabled\n    readOnly\n    expiresAt\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n": typeof types.ApiKeyFieldsFragmentDoc,
    "\n  query MyAPIKey {\n    myAPIKey {\n      ...APIKeyFields\n    }\n  }\n": typeof types.MyApiKeyDocument,
    "\n  mutation CreateMyAPIKey($input: APIKeyInput) {\n    createMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n": typeof types.CreateMyApiKeyDocument,
    "\n  mutation RegenerateMyAPIKey($input: APIKeyInput) {\n    regenerateMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n": typeof types.RegenerateMyApiKeyDocument,
    "\n  mutation SetMyAPIKeyEnabled($enabled: Boolean!) {\n    setMyAPIKeyEnabled(enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n": typeof types.SetMyApiKeyEnabledDocument,
    "\n  mutation DeleteMyAPIKey {\n    deleteMyAPIKey\n  }\n": typeof types.DeleteMyApiKeyDocument,
    "\n  mutation AdminSetAPIKeyEnabled($userId: ID!, $enabled: Boolean!) {\n    adminSetAPIKeyEnabled(userId: $userId, enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n": typeof types.AdminSetApiKeyEnabledDocument,
    "\n  mutation AdminDeleteAPIKey($userId: ID!) {\n    adminDeleteAPIKey(userId: $userId)\n  }\n": typeof types.AdminDeleteApiKeyDocument,
    "\n  fragment BuildSchemaFields on BuildSchema {\n    version\n    crypto\n    persistedSessions\n    failover\n    maxTasks\n    compression\n    errorCodesPerBuild\n    dynamicCommands {\n      add\n      remove\n      removePrepare\n    }\n    helloHook {\n      required\n      rehello\n      timeout\n      apiScopes\n    }\n    fields {\n      ...ModuleFieldDefFields\n    }\n    metadata {\n      ...ModuleFieldDefFields\n    }\n    channels {\n      moduleName\n      num\n      versions\n      kinds {\n        kind\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    targets {\n      id\n      kind\n      label\n      description\n      format\n      platforms\n      platformFrom\n      traits\n      optionalTraits\n      inputs {\n        key\n        label\n        description\n        required\n        multiple\n        maxItems\n        allowFiles\n        requireBuildFilename\n        acceptFiles\n        maxFileSize\n        fileMetadata {\n          ...ModuleFieldDefFields\n        }\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      fields {\n        ...ModuleFieldDefFields\n      }\n      metadata {\n        ...ModuleFieldDefFields\n      }\n      channels {\n        moduleName\n        versions\n        kinds\n      }\n      hasCommandLoader\n      dynamicCommands {\n        add\n        remove\n        removePrepare\n      }\n      helloHook {\n        required\n        rehello\n        timeout\n        apiScopes\n      }\n    }\n    commands {\n      id\n      op\n      label\n      description\n      targets\n      platforms\n      default\n      required\n      legacy\n      action\n      kinds\n      composite\n      uses\n      dynamicAddTargets\n      dynamicRemoveTargets\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    factoryCommands {\n      id\n      label\n      description\n      result\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    errorCodes {\n      code\n      label\n      description\n      fixed\n    }\n  }\n": typeof types.BuildSchemaFieldsFragmentDoc,
    "\n  fragment BuildFileFields on BuildFile {\n    id\n    operationId\n    name\n    size\n    sha256\n    mediaType\n    createdAt\n  }\n": typeof types.BuildFileFieldsFragmentDoc,
    "\n  fragment BuildRecipeFields on BuildRecipe {\n    id\n    name\n    description\n    ownerUserId\n    ownerUsername\n    createdAt\n    updatedAt\n    nodes {\n      id\n      kind\n      label\n      positionX\n      positionY\n      moduleName\n      target\n      schemaVersion\n      platform\n      values\n      askFields\n      commands\n      askCommands\n      compression\n      uniqueErrorCodes\n      commandLoader\n      maxTasks\n      failover\n      allowFiles\n      accepts {\n        formats\n        platforms\n        traits\n        excludeTraits\n        metadata\n      }\n    }\n    edges {\n      id\n      sourceNodeId\n      targetNodeId\n      targetSlot\n      position\n      fileName\n      askFileName\n    }\n  }\n": typeof types.BuildRecipeFieldsFragmentDoc,
    "\n  fragment BuildFields on Build {\n    id\n    operationId\n    persistedSession\n    description\n    moduleName\n    target\n    kind\n    platform\n    schemaVersion\n    state\n    allowNewSessions\n    pinnedInstance\n    instance\n    factoryVersion\n    recipeSnapshot {\n      recipeId\n      recipeName\n      nodes {\n        id\n        kind\n        label\n        positionX\n        positionY\n        moduleName\n        target\n        schemaVersion\n        platform\n        values\n        askFields\n        commands\n        askCommands\n        compression\n        uniqueErrorCodes\n        commandLoader\n        maxTasks\n        failover\n        allowFiles\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      edges {\n        id\n        sourceNodeId\n        targetNodeId\n        targetSlot\n        position\n        fileName\n        askFileName\n      }\n    }\n    inputs {\n      key\n      source\n      buildId\n      fileId\n      description\n      moduleName\n      target\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      buildDeleted\n    }\n    stages {\n      id\n      label\n      core\n      state\n      message\n      startedAt\n      finishedAt\n    }\n    artifact {\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      deleted\n    }\n    sidecars {\n      key\n      filename\n      size\n      sha256\n      mediaType\n    }\n    error {\n      code\n      message\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    startedAt\n    finishedAt\n    deadline\n  }\n": typeof types.BuildFieldsFragmentDoc,
    "\n  query FactoryKinds {\n    factoryKinds {\n      moduleName\n      icon\n      iconLight\n      instances {\n        instance\n        version\n        dev\n        schemaVersion\n        current\n        commands\n        schema {\n          ...BuildSchemaFields\n        }\n      }\n      schema {\n        ...BuildSchemaFields\n      }\n    }\n  }\n": typeof types.FactoryKindsDocument,
    "\n  query BuildFiles($operationId: ID!) {\n    buildFiles(operationId: $operationId) {\n      ...BuildFileFields\n    }\n  }\n": typeof types.BuildFilesDocument,
    "\n  query Builds(\n    $operationId: ID!\n    $search: String\n    $states: [BuildState!]\n    $moduleNames: [String!]\n    $targets: [String!]\n    $platforms: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    builds(\n      operationId: $operationId\n      search: $search\n      states: $states\n      moduleNames: $moduleNames\n      targets: $targets\n      platforms: $platforms\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...BuildFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.BuildsDocument,
    "\n  query BuildCandidates($operationId: ID!, $first: Int) {\n    builds(operationId: $operationId, states: [SUCCEEDED], first: $first) {\n      nodes {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        createdAt\n        artifact {\n          filename\n          size\n          format\n          platform\n          traits\n          metadata\n          deleted\n        }\n      }\n    }\n  }\n": typeof types.BuildCandidatesDocument,
    "\n  query Build($id: ID!) {\n    build(id: $id) {\n      ...BuildFields\n      bundledInto {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        state\n        format\n        filename\n        createdAt\n      }\n      values\n      commands\n      connections\n      connectionDescriptions\n      failover\n      maxTasks\n      compression\n      errorCodes {\n        exitCode\n        code\n        label\n        description\n        fixed\n      }\n      uniqueErrorCodes\n      commandLoader\n      crypto\n      envelope\n      codec\n      warnings\n      cancelledBy {\n        type\n        id\n        name\n      }\n    }\n  }\n": typeof types.BuildDocument,
    "\n  query BuildLog($id: ID!, $after: Int) {\n    buildLog(id: $id, after: $after) {\n      live\n      cursor\n      more\n      trimmed\n      lines {\n        step\n        at\n        text\n        missing\n      }\n    }\n  }\n": typeof types.BuildLogDocument,
    "\n  query BuildRequest($id: ID!) {\n    build(id: $id) {\n      id\n      request\n      instance\n      startedAt\n    }\n  }\n": typeof types.BuildRequestDocument,
    "\n  mutation CreateBuild($operationId: ID!, $input: BuildInput!) {\n    createBuild(operationId: $operationId, input: $input) {\n      ...BuildFields\n    }\n  }\n": typeof types.CreateBuildDocument,
    "\n  mutation CancelBuild($id: ID!) {\n    cancelBuild(id: $id) {\n      ...BuildFields\n    }\n  }\n": typeof types.CancelBuildDocument,
    "\n  mutation DeleteBuild($id: ID!) {\n    deleteBuild(id: $id)\n  }\n": typeof types.DeleteBuildDocument,
    "\n  mutation DeleteBuilds($operationId: ID!, $ids: [ID!], $matching: BuildMatchInput) {\n    deleteBuilds(operationId: $operationId, ids: $ids, matching: $matching)\n  }\n": typeof types.DeleteBuildsDocument,
    "\n  mutation UpdateBuildDescription($id: ID!, $description: String!) {\n    updateBuildDescription(id: $id, description: $description) {\n      ...BuildFields\n    }\n  }\n": typeof types.UpdateBuildDescriptionDocument,
    "\n  mutation SetBuildAllowNewSessions($id: ID!, $allow: Boolean!) {\n    setBuildAllowNewSessions(id: $id, allow: $allow) {\n      ...BuildFields\n    }\n  }\n": typeof types.SetBuildAllowNewSessionsDocument,
    "\n  mutation DeleteBuildArtifact($id: ID!) {\n    deleteBuildArtifact(id: $id) {\n      ...BuildFields\n    }\n  }\n": typeof types.DeleteBuildArtifactDocument,
    "\n  subscription BuildChanged($operationId: ID!) {\n    buildChanged(operationId: $operationId) {\n      buildId\n      operationId\n      deleted\n    }\n  }\n": typeof types.BuildChangedDocument,
    "\n  query BuildRecipes($search: String) {\n    buildRecipes(search: $search) {\n      ...BuildRecipeFields\n    }\n  }\n": typeof types.BuildRecipesDocument,
    "\n  query BuildRecipe($id: ID!) {\n    buildRecipe(id: $id) {\n      ...BuildRecipeFields\n    }\n  }\n": typeof types.BuildRecipeDocument,
    "\n  mutation CreateBuildRecipe($input: BuildRecipeInput!) {\n    createBuildRecipe(input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n": typeof types.CreateBuildRecipeDocument,
    "\n  mutation UpdateBuildRecipe($id: ID!, $input: BuildRecipeInput!) {\n    updateBuildRecipe(id: $id, input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n": typeof types.UpdateBuildRecipeDocument,
    "\n  mutation DeleteBuildRecipe($id: ID!) {\n    deleteBuildRecipe(id: $id)\n  }\n": typeof types.DeleteBuildRecipeDocument,
    "\n  mutation RunBuildRecipe($operationId: ID!, $input: RunBuildRecipeInput!) {\n    runBuildRecipe(operationId: $operationId, input: $input) {\n      bundleBuild {\n        ...BuildFields\n      }\n      minionBuilds {\n        ...BuildFields\n      }\n    }\n  }\n": typeof types.RunBuildRecipeDocument,
    "\n  fragment ChannelEndpointFields on ChannelEndpoint {\n    id\n    operationId\n    name\n    slug\n    description\n    moduleName\n    kind\n    schemaVersion\n    schemaChanged\n    values\n    problems {\n      key\n      message\n    }\n    revision\n    updatedBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.ChannelEndpointFieldsFragmentDoc,
    "\n  query ChannelKinds {\n    channelKinds {\n      moduleName\n      icon\n      iconLight\n      schema {\n        version\n        kinds {\n          kind\n          fields {\n            ...ModuleFieldDefFields\n          }\n          summary\n        }\n      }\n    }\n  }\n": typeof types.ChannelKindsDocument,
    "\n  query ChannelEndpoints(\n    $operationId: ID!\n    $search: String\n    $moduleNames: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    channelEndpoints(\n      operationId: $operationId\n      search: $search\n      moduleNames: $moduleNames\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...ChannelEndpointFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.ChannelEndpointsDocument,
    "\n  query ChannelEndpoint($id: ID!) {\n    channelEndpoint(id: $id) {\n      ...ChannelEndpointFields\n    }\n  }\n": typeof types.ChannelEndpointDocument,
    "\n  query ChannelEndpointExport($id: ID!) {\n    channelEndpointExport(id: $id)\n  }\n": typeof types.ChannelEndpointExportDocument,
    "\n  mutation CreateChannelEndpoint($operationId: ID!, $moduleName: String!, $input: ChannelEndpointInput!) {\n    createChannelEndpoint(operationId: $operationId, moduleName: $moduleName, input: $input) {\n      ...ChannelEndpointFields\n    }\n  }\n": typeof types.CreateChannelEndpointDocument,
    "\n  mutation UpdateChannelEndpoint($id: ID!, $input: ChannelEndpointInput!, $expectedRevision: Int!) {\n    updateChannelEndpoint(id: $id, input: $input, expectedRevision: $expectedRevision) {\n      ...ChannelEndpointFields\n    }\n  }\n": typeof types.UpdateChannelEndpointDocument,
    "\n  mutation DeleteChannelEndpoint($id: ID!) {\n    deleteChannelEndpoint(id: $id)\n  }\n": typeof types.DeleteChannelEndpointDocument,
    "\n  fragment CredentialCommentFields on CredentialComment {\n    id\n    text\n    createdAt\n    updatedAt\n    author {\n      id\n      username\n    }\n  }\n": typeof types.CredentialCommentFieldsFragmentDoc,
    "\n  fragment CredentialFields on Credential {\n    id\n    rev\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n    validity\n    tags\n    comments {\n      ...CredentialCommentFields\n    }\n    viewerCanModerateComments\n    createdBy {\n      id\n      username\n    }\n    backlinkCount\n    createdAt\n    updatedAt\n  }\n": typeof types.CredentialFieldsFragmentDoc,
    "\n  fragment CredentialFieldsWithOperation on Credential {\n    ...CredentialFields\n    operation {\n      id\n      name\n    }\n  }\n": typeof types.CredentialFieldsWithOperationFragmentDoc,
    "\n  fragment CredentialChipFields on Credential {\n    id\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    validity\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n  }\n": typeof types.CredentialChipFieldsFragmentDoc,
    "\n  query CredentialTypes {\n    credentialTypes {\n      type\n      label\n      description\n      fields {\n        field\n        label\n        kind\n        required\n        hint\n      }\n    }\n  }\n": typeof types.CredentialTypesDocument,
    "\n  query CredentialChip($id: ID!) {\n    credential(id: $id) {\n      ...CredentialChipFields\n    }\n  }\n": typeof types.CredentialChipDocument,
    "\n  query Credential($id: ID!) {\n    credential(id: $id) {\n      ...CredentialFields\n    }\n  }\n": typeof types.CredentialDocument,
    "\n  query Credentials(\n    $operationId: ID!\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    credentials(\n      operationId: $operationId\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.CredentialsDocument,
    "\n  query CredentialUsage($id: ID!) {\n    credential(id: $id) {\n      id\n      usage {\n        targets {\n          id\n          name\n          moduleName\n          kind\n          buildId\n          accept\n          login {\n            accepted\n            at\n          }\n        }\n        endpoints {\n          id\n          name\n          moduleName\n          kind\n          accept\n        }\n        builds\n        tasks\n      }\n    }\n  }\n": typeof types.CredentialUsageDocument,
    "\n  query CredentialTags($operationId: ID!) {\n    credentialTags(operationId: $operationId)\n  }\n": typeof types.CredentialTagsDocument,
    "\n  query CredentialSourceHashes($id: ID!) {\n    credential(id: $id) {\n      id\n      sourceHashes {\n        id\n        value\n        status\n      }\n    }\n  }\n": typeof types.CredentialSourceHashesDocument,
    "\n  query CredentialBacklinks($credentialId: ID!) {\n    wikiDocumentsReferencingCredential(credentialId: $credentialId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": typeof types.CredentialBacklinksDocument,
    "\n  query MyCredentials(\n    $operationIds: [ID!]\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    myCredentials(\n      operationIds: $operationIds\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MyCredentialsDocument,
    "\n  query MyCredentialTags($operationIds: [ID!]) {\n    myCredentialTags(operationIds: $operationIds)\n  }\n": typeof types.MyCredentialTagsDocument,
    "\n  mutation CreateCredential($operationId: ID!, $input: CreateCredentialInput!) {\n    createCredential(operationId: $operationId, input: $input) {\n      ...CredentialFields\n    }\n  }\n": typeof types.CreateCredentialDocument,
    "\n  mutation UpdateCredential($id: ID!, $input: UpdateCredentialInput!) {\n    updateCredential(id: $id, input: $input) {\n      ...CredentialFields\n    }\n  }\n": typeof types.UpdateCredentialDocument,
    "\n  mutation DeleteCredential($id: ID!) {\n    deleteCredential(id: $id)\n  }\n": typeof types.DeleteCredentialDocument,
    "\n  mutation AddCredentialComment($credentialId: ID!, $text: String!) {\n    addCredentialComment(credentialId: $credentialId, text: $text) {\n      ...CredentialFields\n    }\n  }\n": typeof types.AddCredentialCommentDocument,
    "\n  mutation UpdateCredentialComment(\n    $credentialId: ID!\n    $commentId: ID!\n    $text: String!\n  ) {\n    updateCredentialComment(\n      credentialId: $credentialId\n      commentId: $commentId\n      text: $text\n    ) {\n      ...CredentialFields\n    }\n  }\n": typeof types.UpdateCredentialCommentDocument,
    "\n  mutation DeleteCredentialComment($credentialId: ID!, $commentId: ID!) {\n    deleteCredentialComment(credentialId: $credentialId, commentId: $commentId) {\n      ...CredentialFields\n    }\n  }\n": typeof types.DeleteCredentialCommentDocument,
    "\n  subscription CredentialChanged($operationId: ID!) {\n    credentialChanged(operationId: $operationId) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFields\n      }\n    }\n  }\n": typeof types.CredentialChangedDocument,
    "\n  subscription MyCredentialChanged($operationIds: [ID!]) {\n    myCredentialChanged(operationIds: $operationIds) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFieldsWithOperation\n      }\n    }\n  }\n": typeof types.MyCredentialChangedDocument,
    "\n  fragment FsTaskRefFields on FsTaskRef {\n    taskId\n    sessionId\n    number\n    user\n  }\n": typeof types.FsTaskRefFieldsFragmentDoc,
    "\n  fragment FsEntryFields on FsEntry {\n    path\n    name\n    parent\n    sep\n    type\n    size\n    modified\n    mode\n    owner\n    group\n    target\n    hidden\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n    downloaded {\n      taskId\n      fileId\n      size\n      sha256\n      stream\n      at\n    }\n    streamed {\n      taskId\n      size\n      sha256\n      at\n    }\n    uploaded {\n      taskId\n      size\n      sha256\n      stream\n      by\n      at\n    }\n    volume {\n      kind\n      device\n      label\n      fs\n      size\n      free\n      readOnly\n      noMedia\n      seenAt\n      seenBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n": typeof types.FsEntryFieldsFragmentDoc,
    "\n  query FileBrowser($sessionId: ID!) {\n    fileBrowser(sessionId: $sessionId) {\n      key\n      networkHosts\n      sessions {\n        id\n        number\n        host\n        user\n        state\n        lastSeenAt\n      }\n      shareCredentials {\n        path\n        credentialId\n        credentialName\n      }\n    }\n  }\n": typeof types.FileBrowserDocument,
    "\n  mutation SetFileBrowserShareCredential($sessionId: ID!, $path: String!, $credentialId: ID) {\n    setFileBrowserShareCredential(sessionId: $sessionId, path: $path, credentialId: $credentialId) {\n      path\n      credentialId\n      credentialName\n    }\n  }\n": typeof types.SetFileBrowserShareCredentialDocument,
    "\n  mutation DeleteFileBrowserTree($sessionId: ID!, $path: String!, $reason: String!) {\n    deleteFileBrowserTree(sessionId: $sessionId, path: $path, reason: $reason) {\n      deletedEntries\n      deletedFiles\n    }\n  }\n": typeof types.DeleteFileBrowserTreeDocument,
    "\n  query FileBrowserEntries(\n    $sessionId: ID!\n    $path: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n    $foldersOnly: Boolean\n  ) {\n    fileBrowserEntries(\n      sessionId: $sessionId\n      path: $path\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n      foldersOnly: $foldersOnly\n    ) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n      folder {\n        ...FsEntryFields\n      }\n    }\n  }\n": typeof types.FileBrowserEntriesDocument,
    "\n  query FileBrowserSearch($sessionId: ID!, $query: String!, $host: String, $after: String, $first: Int, $showDeleted: Boolean) {\n    fileBrowserSearch(sessionId: $sessionId, query: $query, host: $host, after: $after, first: $first, showDeleted: $showDeleted) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": typeof types.FileBrowserSearchDocument,
    "\n  subscription FileBrowserChanged($sessionId: ID!) {\n    fileBrowserChanged(sessionId: $sessionId) {\n      folder\n    }\n  }\n": typeof types.FileBrowserChangedDocument,
    "\n  query MinionTask($id: ID!) {\n    minionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.MinionTaskDocument,
    "\n  mutation PublishOperatorFocus($input: OperatorFocusInput!) {\n    publishOperatorFocus(input: $input)\n  }\n": typeof types.PublishOperatorFocusDocument,
    "\n  query MyOperatorFocus {\n    myOperatorFocus {\n      route\n      operationId\n      wikiOperationId\n      wikiDocumentId\n      machineId\n      credentialId\n      hashId\n      taskId\n      findingsTab\n      topologyLens\n      topologyFocusedNodeId\n      topologyFocusedEdgeId\n      searchSummary\n      updatedAt\n    }\n  }\n": typeof types.MyOperatorFocusDocument,
    "\n  fragment HashFields on Hash {\n    id\n    rev\n    operationId\n    value\n    status\n    comment\n    tags\n    credentialId\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.HashFieldsFragmentDoc,
    "\n  fragment HashFieldsWithCredential on Hash {\n    ...HashFields\n    credential {\n      id\n      name\n      type\n      username\n    }\n  }\n": typeof types.HashFieldsWithCredentialFragmentDoc,
    "\n  fragment HashFieldsWithOperation on Hash {\n    ...HashFields\n    operation {\n      id\n      name\n    }\n  }\n": typeof types.HashFieldsWithOperationFragmentDoc,
    "\n  fragment HashChipFields on Hash {\n    id\n    operationId\n    value\n    status\n    credentialId\n  }\n": typeof types.HashChipFieldsFragmentDoc,
    "\n  query HashChip($id: ID!) {\n    hash(id: $id) {\n      ...HashChipFields\n    }\n  }\n": typeof types.HashChipDocument,
    "\n  query Hash($id: ID!) {\n    hash(id: $id) {\n      ...HashFieldsWithCredential\n    }\n  }\n": typeof types.HashDocument,
    "\n  query Hashes(\n    $operationId: ID!\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    hashes(\n      operationId: $operationId\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.HashesDocument,
    "\n  query HashTags($operationId: ID!) {\n    hashTags(operationId: $operationId)\n  }\n": typeof types.HashTagsDocument,
    "\n  query HashBacklinks($hashId: ID!) {\n    wikiDocumentsReferencingHash(hashId: $hashId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": typeof types.HashBacklinksDocument,
    "\n  query MyHashes(\n    $operationIds: [ID!]\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    myHashes(\n      operationIds: $operationIds\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MyHashesDocument,
    "\n  query MyHashTags($operationIds: [ID!]) {\n    myHashTags(operationIds: $operationIds)\n  }\n": typeof types.MyHashTagsDocument,
    "\n  mutation CreateHash($operationId: ID!, $input: CreateHashInput!) {\n    createHash(operationId: $operationId, input: $input) {\n      ...HashFields\n    }\n  }\n": typeof types.CreateHashDocument,
    "\n  mutation UpdateHash($id: ID!, $input: UpdateHashInput!) {\n    updateHash(id: $id, input: $input) {\n      ...HashFields\n    }\n  }\n": typeof types.UpdateHashDocument,
    "\n  mutation DeleteHash($id: ID!) {\n    deleteHash(id: $id)\n  }\n": typeof types.DeleteHashDocument,
    "\n  mutation BulkImportHashes($operationId: ID!, $input: BulkImportHashesInput!) {\n    bulkImportHashes(operationId: $operationId, input: $input) {\n      added\n      skipped\n      hashes {\n        ...HashFields\n      }\n    }\n  }\n": typeof types.BulkImportHashesDocument,
    "\n  mutation MarkHashCracked($id: ID!, $input: MarkHashCrackedInput!) {\n    markHashCracked(id: $id, input: $input) {\n      ...HashFieldsWithCredential\n    }\n  }\n": typeof types.MarkHashCrackedDocument,
    "\n  subscription HashChanged($operationId: ID!) {\n    hashChanged(operationId: $operationId) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFields\n      }\n    }\n  }\n": typeof types.HashChangedDocument,
    "\n  subscription MyHashChanged($operationIds: [ID!]) {\n    myHashChanged(operationIds: $operationIds) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFieldsWithOperation\n      }\n    }\n  }\n": typeof types.MyHashChangedDocument,
    "\n  fragment MachineFields on Machine {\n    id\n    rev\n    operationId\n    machineKey\n    hostname\n    description\n    os\n    emoji\n    icon\n    color\n    interfaces {\n      name\n      mac\n      addresses\n    }\n    routes {\n      destination\n      gateway\n      interface\n    }\n    logins {\n      user\n      from\n      tty\n      lastSeen\n      count\n    }\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.MachineFieldsFragmentDoc,
    "\n  query Machines(\n    $operationId: ID!\n    $search: String\n    $sortBy: MachineSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    machines(\n      operationId: $operationId\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MachineFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MachinesDocument,
    "\n  query Machine($id: ID!) {\n    machine(id: $id) {\n      ...MachineFields\n    }\n  }\n": typeof types.MachineDocument,
    "\n  query SessionMachine($sessionId: ID!) {\n    sessionMachine(sessionId: $sessionId) {\n      ...MachineFields\n    }\n  }\n": typeof types.SessionMachineDocument,
    "\n  query MachineSessions($machineId: ID!) {\n    machineSessions(machineId: $machineId) {\n      id\n      number\n      host\n      user\n      state\n      connected\n      archived\n      connKind\n      lateAt\n      lostAt\n      lastSeenAt\n    }\n  }\n": typeof types.MachineSessionsDocument,
    "\n  mutation CreateMachine($operationId: ID!, $input: CreateMachineInput!) {\n    createMachine(operationId: $operationId, input: $input) {\n      ...MachineFields\n    }\n  }\n": typeof types.CreateMachineDocument,
    "\n  mutation UpdateMachine($id: ID!, $input: UpdateMachineInput!) {\n    updateMachine(id: $id, input: $input) {\n      ...MachineFields\n    }\n  }\n": typeof types.UpdateMachineDocument,
    "\n  mutation DeleteMachine($id: ID!) {\n    deleteMachine(id: $id)\n  }\n": typeof types.DeleteMachineDocument,
    "\n  subscription MachineChanged($operationId: ID!) {\n    machineChanged(operationId: $operationId) {\n      action\n      machineId\n      machine {\n        ...MachineFields\n      }\n    }\n  }\n": typeof types.MachineChangedDocument,
    "\n  query ParseMachineImport($text: String!) {\n    parseMachineImport(text: $text) {\n      command\n      commandError\n      hostname\n      errorCount\n      usedCount\n      skippedCount\n      lines {\n        raw\n        error\n        segments {\n          text\n          role\n        }\n      }\n      interfaces {\n        name\n        mac\n        addresses\n      }\n      routes {\n        destination\n        gateway\n        interface\n      }\n      logins {\n        user\n        from\n        tty\n        lastSeen\n        count\n      }\n    }\n  }\n": typeof types.ParseMachineImportDocument,
    "\n  fragment MinionListenerFields on MinionListener {\n    id\n    operationId\n    operationName\n    bind\n    listen\n    bound\n    udp\n    front\n    to\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n": typeof types.MinionListenerFieldsFragmentDoc,
    "\n  query MinionListeners($operationId: ID, $search: String, $first: Int, $after: String) {\n    minionListeners(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...MinionListenerFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MinionListenersDocument,
    "\n  subscription MinionListenerChanged($operationId: ID) {\n    minionListenerChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      listener {\n        ...MinionListenerFields\n      }\n    }\n  }\n": typeof types.MinionListenerChangedDocument,
    "\n  fragment MinionSessionFields on MinionSession {\n    id\n    rev\n    state\n    archived\n    folderId\n    mark {\n      color\n      icon\n      emoji\n    }\n    number\n    operationId\n    buildId\n    buildDescription\n    description\n    moduleName\n    target\n    platform\n    commandLoader\n    commandsChangedAt\n    staged\n    pid\n    os\n    arch\n    host\n    user\n    domain\n    proc\n    machineId\n    integrity\n    acting {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    addrs\n    address\n    addressPicked\n    outputEncoding\n    sleepInterval\n    sleepJitter\n    lateAt\n    lostAt\n    persisted\n    restartCount\n    restarts {\n      at\n      pid\n      host\n      buildId\n    }\n    peerAddress\n    peers {\n      address\n      firstSeen\n      lastSeen\n      count\n    }\n    via {\n      sessionId\n      number\n      taskId\n    }\n    viaSince\n    version\n    roundtripTime\n    x\n    createdAt\n    lastSeenAt\n    connected\n    codecDownSince\n    conn\n    connKind\n    connCount\n    connectionsChangedAt\n    connChanges {\n      at\n      from\n      to\n      reason\n    }\n    maxTasks\n    maxTasksSettable\n    maxTasksPending\n    maxTasksNotTaken\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    awaitingApproval\n    feedbackAt\n    feedbackReadAt\n    feedbackIgnoresAt\n  }\n": typeof types.MinionSessionFieldsFragmentDoc,
    "\n  fragment MinionFeedbackFields on MinionFeedback {\n    id\n    level\n    msg\n    code\n    taskId\n    at\n    count\n    receivedAt\n    unread\n    ignored\n    fromCore\n  }\n": typeof types.MinionFeedbackFieldsFragmentDoc,
    "\n  query MinionFeedback($sessionId: ID!, $level: MinionFeedbackLevel, $search: String, $after: String, $first: Int) {\n    minionFeedback(sessionId: $sessionId, level: $level, search: $search, after: $after, first: $first) {\n      entries: nodes {\n        ...MinionFeedbackFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": typeof types.MinionFeedbackDocument,
    "\n  query MinionIdentities($sessionId: ID!, $after: String, $first: Int) {\n    minionIdentities(sessionId: $sessionId, after: $after, first: $first) {\n      entries: nodes {\n        id\n        at\n        scope\n        user\n        domain\n        integrity\n        how\n        credentialId\n        taskId\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": typeof types.MinionIdentitiesDocument,
    "\n  query MinionSessionTimeline($sessionId: ID!, $from: DateTime, $to: DateTime) {\n    minionSessionTimeline(sessionId: $sessionId, from: $from, to: $to) {\n      sessionId\n      sessionCreatedAt\n      sessionClosedAt\n      serverNow\n      spans {\n        id\n        lane\n        kind\n        point\n        startedAt\n        endedAt\n        taskId\n        intervalMs\n        jitter\n        pid\n        host\n        buildId\n        reason\n        connPlace\n        fromPlace\n        channel\n        connKind\n        via {\n          sessionId\n          number\n          taskId\n        }\n        command\n        port\n        bind\n        bound\n        target\n        routes\n        udp\n        tls\n        openedByName\n        streams\n        up\n        down\n        serves\n        downstream {\n          sessionId\n          number\n        }\n      }\n    }\n  }\n": typeof types.MinionSessionTimelineDocument,
    "\n  mutation MarkMinionFeedbackRead($id: ID!) {\n    markMinionFeedbackRead(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.MarkMinionFeedbackReadDocument,
    "\n  query MinionFeedbackIgnores($id: ID!) {\n    minionSession(id: $id) {\n      id\n      feedbackIgnores {\n        id\n        code\n        msg\n        by\n        byName\n        at\n      }\n    }\n  }\n": typeof types.MinionFeedbackIgnoresDocument,
    "\n  mutation SetMinionFeedbackIgnored($id: ID!, $ignored: Boolean!) {\n    setMinionFeedbackIgnored(id: $id, ignored: $ignored) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionFeedbackIgnoredDocument,
    "\n  mutation RemoveMinionFeedbackIgnore($sessionId: ID!, $ruleId: ID!) {\n    removeMinionFeedbackIgnore(sessionId: $sessionId, ruleId: $ruleId) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.RemoveMinionFeedbackIgnoreDocument,
    "\n  query MinionSessions(\n    $operationId: ID!\n    $archived: Boolean\n    $folderId: ID\n    $search: String\n    $filters: [MinionSessionFilterInput!]\n    $sortBy: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionSessions(\n      operationId: $operationId\n      archived: $archived\n      folderId: $folderId\n      search: $search\n      filters: $filters\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionSessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MinionSessionsDocument,
    "\n  subscription MinionSessionChanged($operationId: ID!) {\n    minionSessionChanged(operationId: $operationId) {\n      action\n      sessionId\n      operationId\n      session {\n        ...MinionSessionFields\n      }\n    }\n  }\n": typeof types.MinionSessionChangedDocument,
    "\n  query MinionSessionValues($operationId: ID!, $column: String!) {\n    minionSessionValues(operationId: $operationId, column: $column)\n  }\n": typeof types.MinionSessionValuesDocument,
    "\n  fragment MinionSessionsLayoutFields on MinionSessionsLayout {\n    columns\n    sort {\n      column\n      direction\n    }\n    filters {\n      column\n      op\n      text\n      values\n      min\n      max\n      seconds\n      from\n      to\n    }\n    split\n    consoleSplit\n    filesSplit\n    paneTextSize\n    promptFx\n    widths {\n      column\n      px\n    }\n    paneParked\n    folders {\n      operationId\n      folderId\n    }\n  }\n": typeof types.MinionSessionsLayoutFieldsFragmentDoc,
    "\n  query MinionSessionsLayout {\n    minionSessionsLayout {\n      ...MinionSessionsLayoutFields\n    }\n  }\n": typeof types.MinionSessionsLayoutDocument,
    "\n  mutation SetMinionSessionsLayout($layout: MinionSessionsLayoutInput) {\n    setMinionSessionsLayout(layout: $layout) {\n      ...MinionSessionsLayoutFields\n    }\n  }\n": typeof types.SetMinionSessionsLayoutDocument,
    "\n  mutation SetMinionSessionAddress($id: ID!, $address: String) {\n    setMinionSessionAddress(id: $id, address: $address) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionAddressDocument,
    "\n  mutation SetMinionSessionOutputEncoding($id: ID!, $encoding: String) {\n    setMinionSessionOutputEncoding(id: $id, encoding: $encoding) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionOutputEncodingDocument,
    "\n  mutation SetMinionSessionMaxTasks($id: ID!, $max: Int!) {\n    setMinionSessionMaxTasks(id: $id, max: $max) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionMaxTasksDocument,
    "\n  query MinionSessionRunningTasks($id: ID!) {\n    minionSession(id: $id) {\n      id\n      runningTasks\n      runningTunnels\n    }\n  }\n": typeof types.MinionSessionRunningTasksDocument,
    "\n  query MinionSession($id: ID!) {\n    minionSession(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.MinionSessionDocument,
    "\n  query MinionSessionConnections($id: ID!) {\n    minionSession(id: $id) {\n      id\n      connections {\n        place\n        moduleName\n        kind\n        params\n        values\n      }\n    }\n  }\n": typeof types.MinionSessionConnectionsDocument,
    "\n  mutation SetMinionSessionArchived($id: ID!, $archived: Boolean!) {\n    setMinionSessionArchived(id: $id, archived: $archived) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionArchivedDocument,
    "\n  mutation SetMinionSessionsArchived(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $archived: Boolean!\n  ) {\n    setMinionSessionsArchived(operationId: $operationId, ids: $ids, matching: $matching, archived: $archived)\n  }\n": typeof types.SetMinionSessionsArchivedDocument,
    "\n  mutation SetMinionSessionDescription($id: ID!, $description: String!) {\n    setMinionSessionDescription(id: $id, description: $description) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionDescriptionDocument,
    "\n  mutation SetMinionSessionMark($id: ID!, $mark: MinionSessionMarkInput) {\n    setMinionSessionMark(id: $id, mark: $mark) {\n      ...MinionSessionFields\n    }\n  }\n": typeof types.SetMinionSessionMarkDocument,
    "\n  mutation SetMinionSessionsMark(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $mark: MinionSessionMarkInput\n  ) {\n    setMinionSessionsMark(operationId: $operationId, ids: $ids, matching: $matching, mark: $mark)\n  }\n": typeof types.SetMinionSessionsMarkDocument,
    "\n  fragment MinionSessionFolderFields on MinionSessionFolder {\n    id\n    operationId\n    name\n    icon\n    emoji\n    color\n    order\n    sessions\n  }\n": typeof types.MinionSessionFolderFieldsFragmentDoc,
    "\n  query MinionSessionFolders($operationId: ID!) {\n    minionSessionFolders(operationId: $operationId) {\n      ...MinionSessionFolderFields\n    }\n  }\n": typeof types.MinionSessionFoldersDocument,
    "\n  mutation CreateMinionSessionFolder($operationId: ID!, $input: MinionSessionFolderInput!) {\n    createMinionSessionFolder(operationId: $operationId, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n": typeof types.CreateMinionSessionFolderDocument,
    "\n  mutation UpdateMinionSessionFolder($id: ID!, $input: MinionSessionFolderInput!) {\n    updateMinionSessionFolder(id: $id, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n": typeof types.UpdateMinionSessionFolderDocument,
    "\n  mutation MoveMinionSessionFolder($id: ID!, $before: ID) {\n    moveMinionSessionFolder(id: $id, before: $before) {\n      ...MinionSessionFolderFields\n    }\n  }\n": typeof types.MoveMinionSessionFolderDocument,
    "\n  mutation DeleteMinionSessionFolder($id: ID!) {\n    deleteMinionSessionFolder(id: $id)\n  }\n": typeof types.DeleteMinionSessionFolderDocument,
    "\n  mutation SetMinionSessionsFolder($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $folderId: ID) {\n    setMinionSessionsFolder(operationId: $operationId, ids: $ids, matching: $matching, folderId: $folderId)\n  }\n": typeof types.SetMinionSessionsFolderDocument,
    "\n  query MinionSessionCount($operationId: ID!) {\n    minionSessionCount(operationId: $operationId)\n  }\n": typeof types.MinionSessionCountDocument,
    "\n  fragment MinionTargetFields on MinionTarget {\n    id\n    operationId\n    buildId\n    buildDescription\n    conn\n    connName\n    moduleName\n    kind\n    values\n    name\n    retries\n    policy\n    state\n    stateDetail\n    stateAt\n    problems {\n      key\n      message\n    }\n    sessionId\n    session {\n      id\n      number\n    }\n    delegateId\n    delegate {\n      id\n      number\n      host\n      user\n    }\n    failures\n    unreachableSince\n    nextCallAt\n    lastCallAt\n    lastOkAt\n    calls\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.MinionTargetFieldsFragmentDoc,
    "\n  query MinionTargets(\n    $operationId: ID!\n    $search: String\n    $buildId: ID\n    $states: [String!]\n    $first: Int\n    $after: String\n  ) {\n    minionTargets(\n      operationId: $operationId\n      search: $search\n      buildId: $buildId\n      states: $states\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionTargetFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MinionTargetsDocument,
    "\n  query BuildBindConnections($id: ID!) {\n    build(id: $id) {\n      id\n      bindConnections {\n        place\n        name\n        moduleName\n        kind\n        version\n        delegatedOnly\n        agentless\n        problem\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n  }\n": typeof types.BuildBindConnectionsDocument,
    "\n  mutation AddMinionTarget($buildId: ID!, $conn: Int!, $input: MinionTargetInput!, $sessionId: ID) {\n    addMinionTarget(buildId: $buildId, conn: $conn, input: $input, sessionId: $sessionId) {\n      ...MinionTargetFields\n    }\n  }\n": typeof types.AddMinionTargetDocument,
    "\n  mutation UpdateMinionTarget($id: ID!, $input: MinionTargetInput!) {\n    updateMinionTarget(id: $id, input: $input) {\n      ...MinionTargetFields\n    }\n  }\n": typeof types.UpdateMinionTargetDocument,
    "\n  mutation CheckMinionTarget($id: ID!) {\n    checkMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": typeof types.CheckMinionTargetDocument,
    "\n  mutation ConnectMinionTarget($id: ID!) {\n    connectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": typeof types.ConnectMinionTargetDocument,
    "\n  mutation DisconnectMinionTarget($id: ID!) {\n    disconnectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": typeof types.DisconnectMinionTargetDocument,
    "\n  mutation RemoveMinionTarget($id: ID!) {\n    removeMinionTarget(id: $id)\n  }\n": typeof types.RemoveMinionTargetDocument,
    "\n  subscription MinionTargetChanged($operationId: ID!) {\n    minionTargetChanged(operationId: $operationId) {\n      action\n      targetId\n      operationId\n    }\n  }\n": typeof types.MinionTargetChangedDocument,
    "\n  query DelegateSessions($operationId: ID!, $delegatesFor: MinionDelegatesForInput!, $search: String, $first: Int, $after: String) {\n    minionSessions(operationId: $operationId, delegatesFor: $delegatesFor, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          number\n          host\n          user\n          moduleName\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.DelegateSessionsDocument,
    "\n  query MinionSessionTarget($id: ID!) {\n    minionSession(id: $id) {\n      id\n      operationId\n      connKind\n      bindTarget {\n        ...MinionTargetFields\n      }\n    }\n  }\n": typeof types.MinionSessionTargetDocument,
    "\n  fragment MinionFileFields on MinionFile {\n    id\n    name\n    kind\n    size\n    received\n    sha256\n    state\n    err\n    contentType\n    doneAt\n    width\n    height\n    display\n    thumb\n    createdAt\n    deletedAt\n    deletedBy\n    deletedByName\n    deletedReason\n  }\n": typeof types.MinionFileFieldsFragmentDoc,
    "\n  fragment MinionTaskFields on MinionTask {\n    id\n    rev\n    sessionId\n    operationId\n    command\n    args\n    issuedBy\n    issuedByName\n    issuedByAgent\n    importantAt\n    importantBy\n    importantByName\n    state\n    queuedAt\n    scheduledAt\n    stopAt\n    runFor\n    approvalUntil\n    decidedBy\n    decidedByName\n    decidedAt\n    sentAt\n    sendCount\n    ackedAt\n    startedAt\n    doneAt\n    cancelRequestedAt\n    cancelReason\n    ok\n    exit\n    err\n    outputSize\n    outputTruncated\n    parts\n    dataParts\n    result\n    action\n    dataSize\n    dataTruncated\n    dataProblem\n    missingParts\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    feedbackIgnored\n    recordings\n    as {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    file {\n      ...MinionFileFields\n    }\n    upload {\n      fileId\n      name\n      size\n      sha256\n      acked\n      state\n      firstAckAt\n      lastAckAt\n      stream\n      sized\n      received\n      uploaderState\n      from\n      attachedAt\n      uploaderAt\n    }\n    stream {\n      name\n      size\n      sent\n      delivered\n      state\n      sha256\n      announcedAt\n      from\n      attachedAt\n      readerAt\n    }\n    delegate {\n      held\n      serves {\n        moduleName\n        versions\n        kinds\n      }\n      stopIdle\n      usedAt\n      carried\n      waiting\n      connections {\n        n\n        moduleName\n        kind\n        peer\n        openedAt\n        session {\n          id\n          number\n        }\n      }\n    }\n    tunnel {\n      port\n      address\n      front\n      desktop\n      login\n      loginProblem\n      reverse\n      to\n      path\n      source\n      tls\n      program\n      args\n      rows\n      cols\n      socksBind\n      cap\n      bind\n      listen\n      bound\n      udp\n      listening\n      stopsAt\n      open\n      streams\n      maxStreams\n      timeoutMs\n      kept\n      up\n      down\n      rttMs\n      resendAfterMs\n      routes\n      vpnClients {\n        id\n        name\n        user\n        machine\n        os\n        arch\n        version\n        from\n        since\n        connected\n        open\n        streams\n        up\n        down\n      }\n    }\n    parentId\n    subtaskAs\n    connectionText\n    cleanup\n    resultOf\n    composite {\n      status\n      ownOp\n      ownArgs\n      ownEnd {\n        state\n        ok\n        exit\n        err\n        at\n      }\n      subtasksUnderWay\n      subtasksEnded\n      phase\n      timerAt\n      silentSince\n      stoppedAt\n      calls\n    }\n    factory {\n      module\n      instance\n      acceptedAt\n      reportAt\n      waiting\n      waitingSince\n      resultAt\n    }\n    resultDeletedAt\n    resultDeletedBy\n    resultDeletedByName\n    resultDeletedReason\n    comments {\n      id\n      authorId\n      authorName\n      authorAgent\n      text\n      createdAt\n    }\n  }\n": typeof types.MinionTaskFieldsFragmentDoc,
    "\n  query MinionTunnelStreams($taskId: ID!, $last: Int, $before: String, $search: String, $state: String) {\n    minionTunnelStreams(taskId: $taskId, last: $last, before: $before, search: $search, state: $state) {\n      streams: nodes {\n        stream\n        client\n        host\n        port\n        path\n        udp\n        kind\n        program\n        terminal\n        exit\n        came\n        openedAt\n        state\n        result\n        bound\n        msg\n        endedAt\n        end\n        up\n        down\n        resends\n        probes\n        windowUp\n        windowDown\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": typeof types.MinionTunnelStreamsDocument,
    "\n  fragment RecordingFields on Recording {\n    id\n    taskId\n    sessionId\n    machine\n    number\n    front\n    format\n    userId\n    username\n    client\n    stream\n    settings\n    width\n    height\n    keys\n    state\n    startedAt\n    endedAt\n    durationMs\n    size\n    lost\n    video\n    videoSize\n    videoError\n    tracks {\n      id\n      kind\n      codec\n      label\n      width\n      height\n      rate\n      channels\n    }\n    end\n    msg\n    cleanedAt\n    path\n  }\n": typeof types.RecordingFieldsFragmentDoc,
    "\n  query Recordings($taskId: ID!, $last: Int, $before: String) {\n    recordings(taskId: $taskId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": typeof types.RecordingsDocument,
    "\n  query MachineRecordings($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    operationRecordings(operationId: $operationId, machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": typeof types.MachineRecordingsDocument,
    "\n  query MachineScreenshots($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    minionFiles(operationId: $operationId, kind: \"screenshot\", machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      screenshots: nodes {\n        ...MinionFileFields\n        taskId\n        sessionId\n        machine\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": typeof types.MachineScreenshotsDocument,
    "\n  mutation DeleteRecording($id: ID!) {\n    deleteRecording(id: $id)\n  }\n": typeof types.DeleteRecordingDocument,
    "\n  mutation DeleteScreenshot($id: ID!) {\n    deleteScreenshot(id: $id)\n  }\n": typeof types.DeleteScreenshotDocument,
    "\n  query MinionTaskOutput($id: ID!) {\n    minionTask(id: $id) {\n      id\n      output\n      outputUtf8\n      data\n      files {\n        ...MinionFileFields\n      }\n    }\n  }\n": typeof types.MinionTaskOutputDocument,
    "\n  query MinionTaskOutputDecodings($id: ID!) {\n    minionTask(id: $id) {\n      id\n      outputDecodings {\n        encoding\n        name\n        text\n        unreadable\n      }\n    }\n  }\n": typeof types.MinionTaskOutputDecodingsDocument,
    "\n  query MinionTaskFeedback($id: ID!) {\n    minionTask(id: $id) {\n      id\n      feedback {\n        ...MinionFeedbackFields\n      }\n    }\n  }\n": typeof types.MinionTaskFeedbackDocument,
    "\n  query MinionFileStrings($fileId: ID!, $after: String, $first: Int, $minLength: Int, $encoding: String, $search: String) {\n    minionFileStrings(fileId: $fileId, after: $after, first: $first, minLength: $minLength, encoding: $encoding, search: $search) {\n      strings: nodes {\n        offset\n        length\n        encoding\n        text\n      }\n      next\n      done\n      readTo\n    }\n  }\n": typeof types.MinionFileStringsDocument,
    "\n  query MinionTasks($sessionId: ID!, $last: Int, $before: String, $search: String, $important: Boolean, $composite: ID) {\n    minionTasks(sessionId: $sessionId, last: $last, before: $before, search: $search, important: $important, composite: $composite) {\n      tasks: nodes {\n        ...MinionTaskFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": typeof types.MinionTasksDocument,
    "\n  query MinionTaskImportantCount($sessionId: ID!) {\n    minionTaskImportantCount(sessionId: $sessionId)\n  }\n": typeof types.MinionTaskImportantCountDocument,
    "\n  query MinionTaskDays($sessionId: ID!, $timezone: String!, $search: String, $important: Boolean, $composite: ID) {\n    minionTaskDays(sessionId: $sessionId, timezone: $timezone, search: $search, important: $important, composite: $composite)\n  }\n": typeof types.MinionTaskDaysDocument,
    "\n  query MinionTaskDocument($id: ID!) {\n    minionTask(id: $id) {\n      id\n      document\n    }\n  }\n": typeof types.MinionTaskDocumentDocument,
    "\n  query MinionSessionCommands($sessionId: ID!) {\n    minionSessionCommands(sessionId: $sessionId) {\n      id\n      label\n      description\n      required\n      legacy\n      result\n      action\n      kinds\n      composite\n      uses\n      factory\n      schedulable\n      stoppable\n      params {\n        ...ModuleFieldDefFields\n      }\n      rowActions {\n        id\n        label\n        command\n        mode\n        params {\n          param\n          columns\n        }\n      }\n    }\n  }\n": typeof types.MinionSessionCommandsDocument,
    "\n  query MinionDesktopSettings($front: String!) {\n    minionDesktopSettings(front: $front) {\n      ...ModuleFieldDefFields\n    }\n  }\n": typeof types.MinionDesktopSettingsDocument,
    "\n  mutation QueueMinionTask(\n    $sessionId: ID!\n    $command: String!\n    $args: JSON\n    $at: DateTime\n    $stopAt: DateTime\n    $runFor: String\n    $comment: String\n  ) {\n    queueMinionTask(sessionId: $sessionId, command: $command, args: $args, at: $at, stopAt: $stopAt, runFor: $runFor, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.QueueMinionTaskDocument,
    "\n  mutation ApproveMinionTask($id: ID!) {\n    approveMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.ApproveMinionTaskDocument,
    "\n  mutation RejectMinionTask($id: ID!, $comment: String) {\n    rejectMinionTask(id: $id, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.RejectMinionTaskDocument,
    "\n  mutation RunMinionTaskNow($id: ID!) {\n    runMinionTaskNow(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.RunMinionTaskNowDocument,
    "\n  mutation CancelMinionTask($id: ID!) {\n    cancelMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.CancelMinionTaskDocument,
    "\n  mutation SetMinionTaskStop($id: ID!, $stopAt: DateTime, $runFor: String) {\n    setMinionTaskStop(id: $id, stopAt: $stopAt, runFor: $runFor) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.SetMinionTaskStopDocument,
    "\n  mutation CutMediaRecording($taskId: ID!) {\n    cutMediaRecording(taskId: $taskId)\n  }\n": typeof types.CutMediaRecordingDocument,
    "\n  mutation SetMinionTaskImportant($id: ID!, $important: Boolean!) {\n    setMinionTaskImportant(id: $id, important: $important) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.SetMinionTaskImportantDocument,
    "\n  mutation AddMinionTaskComment($id: ID!, $text: String!) {\n    addMinionTaskComment(id: $id, text: $text) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.AddMinionTaskCommentDocument,
    "\n  mutation SetMinionTunnelCap($taskId: ID!, $cap: Int!) {\n    setMinionTunnelCap(taskId: $taskId, cap: $cap) {\n      id\n    }\n  }\n": typeof types.SetMinionTunnelCapDocument,
    "\n  mutation SetMinionTunnelRoutes($taskId: ID!, $routes: [String!]!) {\n    setMinionTunnelRoutes(taskId: $taskId, routes: $routes) {\n      id\n    }\n  }\n": typeof types.SetMinionTunnelRoutesDocument,
    "\n  mutation CreateMinionVPNKey($taskId: ID!) {\n    createMinionVPNKey(taskId: $taskId) {\n      key\n      lapsesAt\n    }\n  }\n": typeof types.CreateMinionVpnKeyDocument,
    "\n  mutation DisconnectMinionVPNClient($taskId: ID!, $client: ID!) {\n    disconnectMinionVPNClient(taskId: $taskId, client: $client) {\n      id\n    }\n  }\n": typeof types.DisconnectMinionVpnClientDocument,
    "\n  mutation MinionStreamLink($taskId: ID!) {\n    minionStreamLink(taskId: $taskId) {\n      path\n      expiresAt\n    }\n  }\n": typeof types.MinionStreamLinkDocument,
    "\n  subscription MinionTaskChanged($sessionId: ID!) {\n    minionTaskChanged(sessionId: $sessionId) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.MinionTaskChangedDocument,
    "\n  query MinionSessionCommandCatalog($sessionId: ID!) {\n    minionSessionCommandCatalog(sessionId: $sessionId) {\n      commandLoader\n      supportsAdd\n      supportsRemove\n      commandsChangedAt\n      commands {\n        id\n        op\n        label\n        description\n        required\n        composite\n        uses\n        loaded\n        inBuild\n        canLoad\n        canUnload\n        unloadBlockedReason\n        pendingAction\n        pendingTaskId\n      }\n    }\n  }\n": typeof types.MinionSessionCommandCatalogDocument,
    "\n  mutation LoadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    loadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.LoadMinionSessionCommandsDocument,
    "\n  mutation UnloadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    unloadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.UnloadMinionSessionCommandsDocument,
    "\n  query MinionTaskProcesses(\n    $taskId: ID!\n    $search: String\n    $sortBy: MinionProcessOrder\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $fold: MinionProcessFold\n    $flip: [Int!]\n  ) {\n    minionTaskProcesses(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after, fold: $fold, flip: $flip) {\n      edges {\n        cursor\n        node {\n          pid\n          ppid\n          name\n          path\n          cmdline\n          user\n          started\n          session\n          integrity\n          arch\n          threads\n          memory\n          cpuTime\n          state\n          depth\n          children\n          minion\n          context\n          last\n          guides\n          hidden\n          stem\n          mark {\n            color\n            icon\n            emoji\n            builtin\n          }\n          builtinMark\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      sep\n      systemTrees\n    }\n  }\n": typeof types.MinionTaskProcessesDocument,
    "\n  query MinionTaskTable($taskId: ID!, $search: String, $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {\n    minionTaskTable(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after) {\n      title\n      columns {\n        key\n        label\n        type\n        unit\n      }\n      edges {\n        cursor\n        node {\n          index\n          cells\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      whole\n    }\n  }\n": typeof types.MinionTaskTableDocument,
    "\n  query MinionTaskEventSequence($taskId: ID!) {\n    minionTaskEventSequence(taskId: $taskId) {\n      title\n      types {\n        key\n        label\n        fields {\n          key\n          label\n          type\n          unit\n        }\n      }\n      total\n      droppedByCore\n      droppedByMinion\n      problem\n      whole\n    }\n  }\n": typeof types.MinionTaskEventSequenceDocument,
    "\n  query MinionTaskEvents(\n    $taskId: ID!\n    $from: Int\n    $to: Int\n    $search: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionTaskEvents(\n      taskId: $taskId\n      from: $from\n      to: $to\n      search: $search\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        cursor\n        node {\n          seq\n          index\n          time\n          type\n          cells\n          problem\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MinionTaskEventsDocument,
    "\n  mutation SetMinionProcessMark($name: String!, $mark: MinionSessionMarkInput) {\n    setMinionProcessMark(name: $name, mark: $mark) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n": typeof types.SetMinionProcessMarkDocument,
    "\n  mutation ResetMinionProcessMark($name: String!) {\n    resetMinionProcessMark(name: $name) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n": typeof types.ResetMinionProcessMarkDocument,
    "\n  mutation DeleteMinionTaskResult($id: ID!, $reason: String!) {\n    deleteMinionTaskResult(id: $id, reason: $reason) {\n      ...MinionTaskFields\n    }\n  }\n": typeof types.DeleteMinionTaskResultDocument,
    "\n  fragment ModuleFields on Module {\n    instance\n    type\n    name\n    version\n    description\n    icon\n    iconLight\n    status\n    lastStatus\n    registeredAt\n    lastHeartbeatAt\n    deregisteredAt\n    deregisterReason\n    declaredDeadAt\n    blockedAt\n    blockedBy {\n      type\n      id\n      name\n    }\n    blockReason\n    brokerAuth\n    brokerUser\n  }\n": typeof types.ModuleFieldsFragmentDoc,
    "\n  query Modules($search: String, $status: [ModuleStatus!], $type: [String!], $first: Int, $after: String) {\n    modules(search: $search, status: $status, type: $type, first: $first, after: $after) {\n      edges {\n        node {\n          ...ModuleFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.ModulesDocument,
    "\n  mutation BlockModule($instance: ID!, $reason: String) {\n    blockModule(instance: $instance, reason: $reason) {\n      ...ModuleFields\n    }\n  }\n": typeof types.BlockModuleDocument,
    "\n  mutation UnblockModule($instance: ID!) {\n    unblockModule(instance: $instance) {\n      ...ModuleFields\n    }\n  }\n": typeof types.UnblockModuleDocument,
    "\n  mutation DeleteModule($instance: ID!) {\n    deleteModule(instance: $instance)\n  }\n": typeof types.DeleteModuleDocument,
    "\n  subscription ModuleChanged {\n    moduleChanged {\n      action\n      kind\n      instance\n      module {\n        ...ModuleFields\n      }\n    }\n  }\n": typeof types.ModuleChangedDocument,
    "\n  fragment ModuleFieldDefFields on ModuleField {\n    key\n    num\n    type\n    label\n    description\n    group\n    order\n    unit\n    placeholder\n    format\n    required\n    default\n    min\n    max\n    pattern\n    maxLength\n    keyPattern\n    maxItems\n    options {\n      value\n      label\n      description\n    }\n    accept\n    maxSize\n    when {\n      key\n      values\n    }\n    advanced\n    platforms\n  }\n": typeof types.ModuleFieldDefFieldsFragmentDoc,
    "\n  fragment ModuleDetailFields on Module {\n    ...ModuleFields\n    management {\n      schemaVersion\n      revision\n      appliedRevision\n      syncState\n      lastApplyError\n      capabilities\n      properties {\n        field {\n          ...ModuleFieldDefFields\n        }\n        apply\n        effective\n        source\n        value\n        isSet\n        rejectedReason\n        restartRequired\n      }\n      actions {\n        name\n        label\n        description\n        risk\n        confirm\n        timeoutSeconds\n        available\n        unavailableReason\n        params {\n          ...ModuleFieldDefFields\n        }\n      }\n      status {\n        key\n        type\n        label\n        description\n        unit\n        value\n        alert\n      }\n    }\n    connection {\n      version\n      kinds {\n        kind\n        agentless\n        fields {\n          ...ModuleFieldDefFields\n        }\n        target {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    build {\n      ...BuildSchemaFields\n    }\n    credential {\n      ...ModuleCredentialFields\n    }\n  }\n": typeof types.ModuleDetailFieldsFragmentDoc,
    "\n  query Module($instance: ID!) {\n    module(instance: $instance) {\n      ...ModuleDetailFields\n    }\n  }\n": typeof types.ModuleDocument,
    "\n  fragment ModuleActionInvocationFields on ModuleActionInvocation {\n    id\n    instance\n    action\n    params\n    status\n    result\n    error\n    actor {\n      type\n      id\n      name\n    }\n    startedAt\n    finishedAt\n  }\n": typeof types.ModuleActionInvocationFieldsFragmentDoc,
    "\n  query ModuleActionInvocations($instance: ID!, $limit: Int) {\n    moduleActionInvocations(instance: $instance, limit: $limit) {\n      ...ModuleActionInvocationFields\n    }\n  }\n": typeof types.ModuleActionInvocationsDocument,
    "\n  query ModuleConfigChanges($instance: ID!, $limit: Int) {\n    moduleConfigChanges(instance: $instance, limit: $limit) {\n      id\n      instance\n      revision\n      changes {\n        key\n        old\n        new\n      }\n      actor {\n        type\n        id\n        name\n      }\n      at\n    }\n  }\n": typeof types.ModuleConfigChangesDocument,
    "\n  mutation UpdateModuleConfig(\n    $instance: ID!\n    $values: [ModuleConfigValueInput!]!\n    $expectedRevision: Int!\n  ) {\n    updateModuleConfig(\n      instance: $instance\n      values: $values\n      expectedRevision: $expectedRevision\n    ) {\n      ...ModuleDetailFields\n    }\n  }\n": typeof types.UpdateModuleConfigDocument,
    "\n  mutation InvokeModuleAction($instance: ID!, $action: String!, $params: JSON) {\n    invokeModuleAction(instance: $instance, action: $action, params: $params) {\n      ...ModuleActionInvocationFields\n    }\n  }\n": typeof types.InvokeModuleActionDocument,
    "\n  subscription ModuleLogs($instance: ID!, $minLevel: ModuleLogLevel) {\n    moduleLogs(instance: $instance, minLevel: $minLevel) {\n      backlog\n      dropped\n      lost\n      state\n      reason\n      records {\n        time\n        level\n        message\n        attrs\n      }\n    }\n  }\n": typeof types.ModuleLogsDocument,
    "\n  fragment ModuleCredentialFields on ModuleCredential {\n    instance\n    moduleType\n    username\n    status\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    rotatedAt\n    rotatedBy {\n      type\n      id\n      name\n    }\n    lastUsedAt\n    lastSyncedAt\n    lastSyncError\n  }\n": typeof types.ModuleCredentialFieldsFragmentDoc,
    "\n  query ModuleBrokerConfig {\n    moduleBrokerConfig {\n      authMode\n      vhost\n    }\n  }\n": typeof types.ModuleBrokerConfigDocument,
    "\n  query ModuleCredentials($moduleType: String, $search: String) {\n    moduleCredentials(moduleType: $moduleType, search: $search) {\n      ...ModuleCredentialFields\n    }\n  }\n": typeof types.ModuleCredentialsDocument,
    "\n  mutation CreateModuleCredential($moduleType: String!, $instance: ID!) {\n    createModuleCredential(moduleType: $moduleType, instance: $instance) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n": typeof types.CreateModuleCredentialDocument,
    "\n  mutation RotateModuleCredential($instance: ID!, $disconnect: Boolean) {\n    rotateModuleCredential(instance: $instance, disconnect: $disconnect) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n": typeof types.RotateModuleCredentialDocument,
    "\n  mutation RevokeModuleCredential($instance: ID!) {\n    revokeModuleCredential(instance: $instance)\n  }\n": typeof types.RevokeModuleCredentialDocument,
    "\n  mutation SyncModuleCredentials {\n    syncModuleCredentials {\n      total\n      synced\n      failed\n    }\n  }\n": typeof types.SyncModuleCredentialsDocument,
    "\n  fragment OperationFileFields on OperationFile {\n    id\n    operationId\n    groupId\n    name\n    size\n    sha256\n    contentType\n    uploadedBy {\n      type\n      id\n      name\n    }\n    createdAt\n  }\n": typeof types.OperationFileFieldsFragmentDoc,
    "\n  fragment OperationFileGroupFields on OperationFileGroup {\n    id\n    operationId\n    name\n    files\n    size\n    soleFile {\n      ...OperationFileFields\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    ephemeral\n    keep\n    idleSince\n    autoDeletesAt\n    createdAt\n    updatedAt\n  }\n": typeof types.OperationFileGroupFieldsFragmentDoc,
    "\n  query OperationFileGroups($operationId: ID!, $search: String, $includeEphemeral: Boolean, $first: Int, $after: String) {\n    operationFileGroups(operationId: $operationId, search: $search, includeEphemeral: $includeEphemeral, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileGroupFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n": typeof types.OperationFileGroupsDocument,
    "\n  query OperationFileGroup($id: ID!) {\n    operationFileGroup(id: $id) {\n      ...OperationFileGroupFields\n    }\n  }\n": typeof types.OperationFileGroupDocument,
    "\n  query OperationFiles($groupId: ID!, $search: String, $first: Int, $after: String) {\n    operationFiles(groupId: $groupId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n": typeof types.OperationFilesDocument,
    "\n  mutation SendBuildArtifactsToDistribution(\n    $operationId: ID!\n    $items: [SendBuildArtifactInput!]!\n    $groupId: ID\n    $groupName: String\n  ) {\n    sendBuildArtifactsToDistribution(\n      operationId: $operationId\n      items: $items\n      groupId: $groupId\n      groupName: $groupName\n    ) {\n      ...OperationFileFields\n    }\n  }\n": typeof types.SendBuildArtifactsToDistributionDocument,
    "\n  mutation RenameOperationFileGroup($id: ID!, $name: String!) {\n    renameOperationFileGroup(id: $id, name: $name) {\n      ...OperationFileGroupFields\n    }\n  }\n": typeof types.RenameOperationFileGroupDocument,
    "\n  mutation SetOperationFileGroupKeep($id: ID!, $keep: Boolean!) {\n    setOperationFileGroupKeep(id: $id, keep: $keep) {\n      ...OperationFileGroupFields\n    }\n  }\n": typeof types.SetOperationFileGroupKeepDocument,
    "\n  mutation DeleteOperationFileGroup($id: ID!) {\n    deleteOperationFileGroup(id: $id)\n  }\n": typeof types.DeleteOperationFileGroupDocument,
    "\n  mutation RenameOperationFile($id: ID!, $name: String!) {\n    renameOperationFile(id: $id, name: $name) {\n      ...OperationFileFields\n    }\n  }\n": typeof types.RenameOperationFileDocument,
    "\n  mutation MoveOperationFile($id: ID!, $groupId: ID!) {\n    moveOperationFile(id: $id, groupId: $groupId) {\n      ...OperationFileFields\n    }\n  }\n": typeof types.MoveOperationFileDocument,
    "\n  mutation DeleteOperationFile($id: ID!) {\n    deleteOperationFile(id: $id)\n  }\n": typeof types.DeleteOperationFileDocument,
    "\n  subscription OperationFileChanged($operationId: ID!) {\n    operationFileChanged(operationId: $operationId) {\n      action\n      change\n      operationId\n      groupId\n      fileId\n    }\n  }\n": typeof types.OperationFileChangedDocument,
    "\n  fragment DistributionChannelFields on DistributionChannel {\n    instance\n    moduleName\n    icon\n    iconLight\n    status\n    fields {\n      ...ModuleFieldDefFields\n    }\n    summary\n  }\n": typeof types.DistributionChannelFieldsFragmentDoc,
    "\n  subscription DistributionChannelChanged {\n    distributionChannelChanged {\n      instance\n      status\n    }\n  }\n": typeof types.DistributionChannelChangedDocument,
    "\n  query DistributionChannels {\n    distributionChannels {\n      ...DistributionChannelFields\n    }\n  }\n": typeof types.DistributionChannelsDocument,
    "\n  fragment DistributionStrategyFields on DistributionStrategy {\n    id\n    groupId\n    operationId\n    files {\n      fileId\n      grants\n      file {\n        ...OperationFileFields\n      }\n    }\n    rolling\n    perFile\n    granted\n    rules {\n      path\n      op\n      value\n    }\n    rulesMatch\n    channel\n    distributor {\n      ...DistributionChannelFields\n    }\n    params\n    problems {\n      key\n      message\n    }\n    availableDownloads\n    active\n    activeUntil\n    state\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.DistributionStrategyFieldsFragmentDoc,
    "\n  query DistributionStrategies($groupId: ID!) {\n    distributionStrategies(groupId: $groupId) {\n      ...DistributionStrategyFields\n    }\n  }\n": typeof types.DistributionStrategiesDocument,
    "\n  mutation CreateDistributionStrategy($groupId: ID!, $input: DistributionStrategyInput!) {\n    createDistributionStrategy(groupId: $groupId, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n": typeof types.CreateDistributionStrategyDocument,
    "\n  mutation UpdateDistributionStrategy($id: ID!, $input: DistributionStrategyPatch!) {\n    updateDistributionStrategy(id: $id, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n": typeof types.UpdateDistributionStrategyDocument,
    "\n  mutation AddDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    addDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n": typeof types.AddDistributionStrategyFilesDocument,
    "\n  mutation RemoveDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    removeDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n": typeof types.RemoveDistributionStrategyFilesDocument,
    "\n  mutation DeleteDistributionStrategy($id: ID!) {\n    deleteDistributionStrategy(id: $id)\n  }\n": typeof types.DeleteDistributionStrategyDocument,
    "\n  fragment DistributionRecordFields on DistributionRecord {\n    id\n    fileId\n    fileName\n    strategyId\n    channel\n    channelKind\n    outcome\n    reason\n    reasonDetail\n    downloadsLeft\n    address\n    details\n    createdAt\n  }\n": typeof types.DistributionRecordFieldsFragmentDoc,
    "\n  query DistributionRecords(\n    $groupId: ID!\n    $outcome: DistributionOutcome\n    $fileIds: [ID!]\n    $channels: [String!]\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    distributionRecords(\n      groupId: $groupId\n      outcome: $outcome\n      fileIds: $fileIds\n      channels: $channels\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...DistributionRecordFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.DistributionRecordsDocument,
    "\n  query DistributionRecordFacets($groupId: ID!) {\n    distributionRecordFacets(groupId: $groupId) {\n      files {\n        fileId\n        fileName\n        records\n      }\n      channels {\n        channel\n        channelKind\n        records\n      }\n    }\n  }\n": typeof types.DistributionRecordFacetsDocument,
    "\n  fragment OperationalPortFields on OperationalPort {\n    id\n    operationId\n    operationName\n    port\n    front\n    to\n    path\n    program\n    address\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n": typeof types.OperationalPortFieldsFragmentDoc,
    "\n  query OperationalPorts($operationId: ID, $search: String, $first: Int, $after: String) {\n    operationalPorts(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationalPortFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.OperationalPortsDocument,
    "\n  subscription OperationalPortChanged($operationId: ID) {\n    operationalPortChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      port {\n        ...OperationalPortFields\n      }\n    }\n  }\n": typeof types.OperationalPortChangedDocument,
    "\n  fragment OperationMemberFields on OperationMember {\n    user {\n      id\n      username\n      roles\n      active\n      createdAt\n      updatedAt\n    }\n    role\n  }\n": typeof types.OperationMemberFieldsFragmentDoc,
    "\n  fragment OperationFields on Operation {\n    id\n    name\n    description\n    members {\n      ...OperationMemberFields\n    }\n    createdAt\n    updatedAt\n  }\n": typeof types.OperationFieldsFragmentDoc,
    "\n  query Operation($id: ID!) {\n    operation(id: $id) {\n      ...OperationFields\n    }\n  }\n": typeof types.OperationDocument,
    "\n  query Operations(\n    $search: String\n    $sortBy: OperationSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $member: Boolean\n  ) {\n    operations(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n      member: $member\n    ) {\n      edges {\n        node {\n          ...OperationFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.OperationsDocument,
    "\n  query MyOperationRole($operationId: ID!) {\n    myOperationRole(operationId: $operationId)\n  }\n": typeof types.MyOperationRoleDocument,
    "\n  mutation CreateOperation($input: CreateOperationInput!) {\n    createOperation(input: $input) {\n      ...OperationFields\n    }\n  }\n": typeof types.CreateOperationDocument,
    "\n  mutation UpdateOperation($id: ID!, $input: UpdateOperationInput!) {\n    updateOperation(id: $id, input: $input) {\n      ...OperationFields\n    }\n  }\n": typeof types.UpdateOperationDocument,
    "\n  mutation DeleteOperation($id: ID!) {\n    deleteOperation(id: $id)\n  }\n": typeof types.DeleteOperationDocument,
    "\n  mutation AddOperationMember($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    addOperationMember(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n": typeof types.AddOperationMemberDocument,
    "\n  mutation RemoveOperationMember($operationId: ID!, $userId: ID!) {\n    removeOperationMember(operationId: $operationId, userId: $userId) {\n      ...OperationFields\n    }\n  }\n": typeof types.RemoveOperationMemberDocument,
    "\n  mutation UpdateOperationMemberRole($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    updateOperationMemberRole(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n": typeof types.UpdateOperationMemberRoleDocument,
    "\n  query UserSuggestions($search: String!, $first: Int) {\n    userSuggestions(search: $search, first: $first) {\n      id\n      username\n    }\n  }\n": typeof types.UserSuggestionsDocument,
    "\n  subscription OperationChanged($operationId: ID) {\n    operationChanged(operationId: $operationId) {\n      action\n      operationId\n      name\n      operation {\n        ...OperationFields\n      }\n    }\n  }\n": typeof types.OperationChangedDocument,
    "\n  subscription OperationMemberChanged($operationId: ID) {\n    operationMemberChanged(operationId: $operationId) {\n      action\n      operationId\n      userId\n    }\n  }\n": typeof types.OperationMemberChangedDocument,
    "\n  fragment RegKeyEntryFields on RegKeyEntry {\n    scopeKey\n    hive\n    path\n    name\n    parent\n    modified\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n  }\n": typeof types.RegKeyEntryFieldsFragmentDoc,
    "\n  fragment RegValueEntryFields on RegValueEntry {\n    scopeKey\n    keyPath\n    name\n    type\n    rawType\n    size\n    data\n    truncated\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    writtenAt\n    writtenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n  }\n": typeof types.RegValueEntryFieldsFragmentDoc,
    "\n  query RegistryBrowser($sessionId: ID!) {\n    registryBrowser(sessionId: $sessionId) {\n      key\n      sessions {\n        id\n        number\n        host\n        user\n        actingUser\n        state\n        lastSeenAt\n      }\n      scopes {\n        scopeKey\n        user\n        sid\n        profilePath\n        loaded\n        lastSeenAt\n      }\n      usersListedAt\n      usersListedBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n": typeof types.RegistryBrowserDocument,
    "\n  query RegistryBrowserKeys(\n    $sessionId: ID!\n    $parentPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $showDeleted: Boolean\n  ) {\n    registryBrowserKeys(\n      sessionId: $sessionId\n      parentPath: $parentPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegKeyEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": typeof types.RegistryBrowserKeysDocument,
    "\n  query RegistryBrowserValues(\n    $sessionId: ID!\n    $keyPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n  ) {\n    registryBrowserValues(\n      sessionId: $sessionId\n      keyPath: $keyPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegValueEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": typeof types.RegistryBrowserValuesDocument,
    "\n  query RegistryBrowserSearch(\n    $sessionId: ID!\n    $query: String!\n    $rootPath: String\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $showDeleted: Boolean\n  ) {\n    registryBrowserSearch(\n      sessionId: $sessionId\n      query: $query\n      rootPath: $rootPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      showDeleted: $showDeleted\n    ) {\n      nodes {\n        kind\n        scopeKey\n        key {\n          ...RegKeyEntryFields\n        }\n        value {\n          ...RegValueEntryFields\n        }\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": typeof types.RegistryBrowserSearchDocument,
    "\n  subscription RegistryBrowserChanged($sessionId: ID!) {\n    registryBrowserChanged(sessionId: $sessionId) {\n      scopeKey\n      keyPath\n    }\n  }\n": typeof types.RegistryBrowserChangedDocument,
    "\n  mutation DeleteRegistryBrowserTree($sessionId: ID!, $path: String!, $hkcuScope: String, $reason: String!) {\n    deleteRegistryBrowserTree(sessionId: $sessionId, path: $path, hkcuScope: $hkcuScope, reason: $reason) {\n      deletedKeys\n      deletedValues\n    }\n  }\n": typeof types.DeleteRegistryBrowserTreeDocument,
    "\n  fragment SessionFields on Session {\n    id\n    userId\n    user {\n      id\n      username\n    }\n    ipAddress\n    userAgent\n    browser\n    os\n    device\n    status\n    lastActivityAt\n    isCurrent\n    createdAt\n    updatedAt\n  }\n": typeof types.SessionFieldsFragmentDoc,
    "\n  query MySessions($activeOnly: Boolean, $first: Int, $after: String) {\n    mySessions(activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.MySessionsDocument,
    "\n  query Sessions($userId: ID, $search: String, $activeOnly: Boolean, $first: Int, $after: String) {\n    sessions(userId: $userId, search: $search, activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.SessionsDocument,
    "\n  query Session($id: ID!) {\n    session(id: $id) {\n      ...SessionFields\n    }\n  }\n": typeof types.SessionDocument,
    "\n  mutation RevokeSession($id: ID!) {\n    revokeSession(id: $id)\n  }\n": typeof types.RevokeSessionDocument,
    "\n  mutation RevokeAllMySessions {\n    revokeAllMySessions\n  }\n": typeof types.RevokeAllMySessionsDocument,
    "\n  mutation AdminRevokeSession($id: ID!) {\n    adminRevokeSession(id: $id)\n  }\n": typeof types.AdminRevokeSessionDocument,
    "\n  subscription MySessionChanged {\n    mySessionChanged {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n": typeof types.MySessionChangedDocument,
    "\n  subscription SessionChanged($userId: ID) {\n    sessionChanged(userId: $userId) {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n": typeof types.SessionChangedDocument,
    "\n  query SkillChangelog {\n    skillChangelog {\n      currentVersion\n      releases {\n        version\n        date\n        notes\n      }\n    }\n  }\n": typeof types.SkillChangelogDocument,
    "\n  mutation SnoozeSkillUpdate($version: Int!) {\n    snoozeSkillUpdate(version: $version) {\n      id\n      skillUpdateSnoozedVersion\n    }\n  }\n": typeof types.SnoozeSkillUpdateDocument,
    "\n  query SkillRegistry {\n    skillRegistry {\n      maxUploadBytes\n      skills {\n        id\n        name\n        description\n        ownerUserId\n        ownerUsername\n        currentVersion\n        updatedAt\n        sizeBytes\n        mine\n        downloadedVersion\n        downloadedAt\n        snoozedVersion\n        downloadUrl\n      }\n    }\n  }\n": typeof types.SkillRegistryDocument,
    "\n  query SkillVersions($name: String!) {\n    skillVersions(name: $name) {\n      version\n      uploadedAt\n      uploadedByUsername\n      sizeBytes\n      notes\n      viaAgent\n    }\n  }\n": typeof types.SkillVersionsDocument,
    "\n  mutation SnoozeSkill($name: String!, $version: Int!) {\n    snoozeSkill(name: $name, version: $version) {\n      id\n      snoozedVersion\n    }\n  }\n": typeof types.SnoozeSkillDocument,
    "\n  mutation RemoveSkill($name: String!) {\n    removeSkill(name: $name) {\n      id\n      name\n    }\n  }\n": typeof types.RemoveSkillDocument,
    "\n  subscription SkillChanged {\n    skillChanged {\n      action\n      skillId\n      name\n    }\n  }\n": typeof types.SkillChangedDocument,
    "\n  query StorageStatus {\n    storageStatus {\n      at\n      recordsError\n      seaweedfs {\n        configured\n        reachable\n        error\n        version\n        leader\n        slots\n        freeSlots\n      }\n      disks {\n        node\n        dir\n        error\n        total\n        used\n        free\n        volumes\n        maxVolumes\n      }\n      buckets {\n        name\n        purposes\n        volumes\n        writableVolumes\n        readOnlyVolumes\n        size\n        deletedBytes\n        objects\n        objectBytes\n      }\n      warnings {\n        level\n        code\n        bucket\n        message\n      }\n    }\n  }\n": typeof types.StorageStatusDocument,
    "\n  query StorageWarnings {\n    storageStatus {\n      warnings {\n        level\n      }\n    }\n  }\n": typeof types.StorageWarningsDocument,
    "\n  query StorageConsumers($bucket: String!, $search: String, $first: Int, $after: String) {\n    storageConsumers(bucket: $bucket, search: $search, first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          operationId\n          operationName\n          purpose\n          kind\n          objects\n          bytes\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.StorageConsumersDocument,
    "\n  fragment StorageActionFields on StorageAction {\n    id\n    action\n    bucket\n    actor {\n      type\n      id\n      name\n    }\n    status\n    error\n    startedAt\n    finishedAt\n    freed\n    volumes\n    olderThanDays\n    before\n    operationId\n    operationName\n    recordings\n    bytes\n    plannedRecordings\n    plannedBytes\n    step\n    stepAt\n    cancelRequestedAt\n    cancelledBy {\n      type\n      id\n      name\n    }\n    vacuumPaused\n    reclaimVolumes {\n      state\n    }\n  }\n": typeof types.StorageActionFieldsFragmentDoc,
    "\n  query StorageAction($id: ID!) {\n    storageAction(id: $id) {\n      ...StorageActionFields\n      reclaimVolumes {\n        id\n        bucket\n        server\n        size\n        deletedBytes\n        state\n        freed\n        msg\n        startedAt\n        finishedAt\n      }\n    }\n  }\n": typeof types.StorageActionDocument,
    "\n  mutation CancelStorageAction($id: ID!) {\n    cancelStorageAction(id: $id) {\n      ...StorageActionFields\n    }\n  }\n": typeof types.CancelStorageActionDocument,
    "\n  query StorageActions($first: Int, $after: String) {\n    storageActions(first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          ...StorageActionFields\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.StorageActionsDocument,
    "\n  mutation ReclaimStorage {\n    reclaimStorage {\n      ...StorageActionFields\n    }\n  }\n": typeof types.ReclaimStorageDocument,
    "\n  mutation GrowStorageBucket($bucket: String!) {\n    growStorageBucket(bucket: $bucket) {\n      ...StorageActionFields\n    }\n  }\n": typeof types.GrowStorageBucketDocument,
    "\n  fragment StorageRetentionFields on StorageRetention {\n    enabled\n    olderThanDays\n    updatedAt\n    updatedBy {\n      type\n      id\n      name\n    }\n    lastRun {\n      ...StorageActionFields\n    }\n    nextRunAt\n  }\n": typeof types.StorageRetentionFieldsFragmentDoc,
    "\n  query StorageRetention {\n    storageRetention {\n      ...StorageRetentionFields\n    }\n  }\n": typeof types.StorageRetentionDocument,
    "\n  query StorageCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    storageCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      recordings\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            recordings\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n": typeof types.StorageCleanupPreviewDocument,
    "\n  mutation SetStorageRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setStorageRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n": typeof types.SetStorageRetentionDocument,
    "\n  mutation CleanUpStorage($olderThanDays: Int!, $operationId: ID) {\n    cleanUpStorage(olderThanDays: $olderThanDays, operationId: $operationId) {\n      ...StorageActionFields\n    }\n  }\n": typeof types.CleanUpStorageDocument,
    "\n  query OperationFilesRetention {\n    operationFilesRetention {\n      ...StorageRetentionFields\n    }\n  }\n": typeof types.OperationFilesRetentionDocument,
    "\n  query OperationFilesCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    operationFilesCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      groups\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            groups\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n": typeof types.OperationFilesCleanupPreviewDocument,
    "\n  mutation SetOperationFilesRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setOperationFilesRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n": typeof types.SetOperationFilesRetentionDocument,
    "\n  mutation CleanUpOperationFiles($olderThanDays: Int!, $operationId: ID) {\n    cleanUpOperationFiles(olderThanDays: $olderThanDays, operationId: $operationId) {\n      groups\n      bytes\n    }\n  }\n": typeof types.CleanUpOperationFilesDocument,
    "\n  fragment TaskFields on Task {\n    id\n    rev\n    operationId\n    name\n    description\n    riskScore\n    riskDescription\n    profitScore\n    profitDescription\n    stage\n    status\n    summary\n    assignees {\n      id\n      username\n    }\n    wikiReferences {\n      id\n      title\n      emoji\n    }\n    credentialReferences {\n      id\n      name\n      type\n    }\n    createdBy {\n      id\n      username\n    }\n    lastUpdatedBy {\n      id\n      username\n    }\n    lastUpdatedAt\n    deletedAt\n    doneAt\n    createdAt\n    updatedAt\n  }\n": typeof types.TaskFieldsFragmentDoc,
    "\n  fragment TaskBacklinkFields on Task {\n    id\n    operationId\n    name\n    stage\n    status\n    riskScore\n    profitScore\n    assignees {\n      id\n      username\n    }\n  }\n": typeof types.TaskBacklinkFieldsFragmentDoc,
    "\n  query Task($id: ID!) {\n    task(id: $id) {\n      ...TaskFields\n    }\n  }\n": typeof types.TaskDocument,
    "\n  query Tasks(\n    $operationId: ID!\n    $stage: TaskStage\n    $excludeStages: [TaskStage!]\n    $riskScoreMin: Int\n    $riskScoreMax: Int\n    $profitScoreMin: Int\n    $profitScoreMax: Int\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    tasks(\n      operationId: $operationId\n      stage: $stage\n      excludeStages: $excludeStages\n      riskScoreMin: $riskScoreMin\n      riskScoreMax: $riskScoreMax\n      profitScoreMin: $profitScoreMin\n      profitScoreMax: $profitScoreMax\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TaskFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.TasksDocument,
    "\n  query TasksReferencingWikiDocument($documentId: ID!) {\n    tasksReferencingWikiDocument(documentId: $documentId) {\n      ...TaskBacklinkFields\n    }\n  }\n": typeof types.TasksReferencingWikiDocumentDocument,
    "\n  mutation CreateTask($input: CreateTaskInput!) {\n    createTask(input: $input) {\n      ...TaskFields\n    }\n  }\n": typeof types.CreateTaskDocument,
    "\n  mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {\n    updateTask(id: $id, input: $input) {\n      ...TaskFields\n    }\n  }\n": typeof types.UpdateTaskDocument,
    "\n  mutation ChangeTaskStage($input: ChangeTaskStageInput!) {\n    changeTaskStage(input: $input) {\n      ...TaskFields\n    }\n  }\n": typeof types.ChangeTaskStageDocument,
    "\n  mutation SetTaskAssignees($taskId: ID!, $assigneeIds: [ID!]!) {\n    setTaskAssignees(taskId: $taskId, assigneeIds: $assigneeIds) {\n      ...TaskFields\n    }\n  }\n": typeof types.SetTaskAssigneesDocument,
    "\n  mutation SetTaskWikiReferences($taskId: ID!, $wikiIds: [ID!]!) {\n    setTaskWikiReferences(taskId: $taskId, wikiIds: $wikiIds) {\n      ...TaskFields\n    }\n  }\n": typeof types.SetTaskWikiReferencesDocument,
    "\n  mutation AddTaskWikiReference($taskId: ID!, $wikiId: ID!) {\n    addTaskWikiReference(taskId: $taskId, wikiId: $wikiId) {\n      ...TaskFields\n    }\n  }\n": typeof types.AddTaskWikiReferenceDocument,
    "\n  mutation SetTaskCredentialReferences(\n    $taskId: ID!\n    $credentialIds: [ID!]!\n  ) {\n    setTaskCredentialReferences(\n      taskId: $taskId\n      credentialIds: $credentialIds\n    ) {\n      ...TaskFields\n    }\n  }\n": typeof types.SetTaskCredentialReferencesDocument,
    "\n  mutation DeleteTask($id: ID!) {\n    deleteTask(id: $id)\n  }\n": typeof types.DeleteTaskDocument,
    "\n  subscription TaskChanged($operationId: ID!) {\n    taskChanged(operationId: $operationId) {\n      action\n      taskId\n      operationId\n      task {\n        ...TaskFields\n      }\n    }\n  }\n": typeof types.TaskChangedDocument,
    "\n  fragment TimelineEventFields on TimelineEvent {\n    id\n    operationId\n    topic\n    subjectKind\n    subjectId\n    subjectName\n    occurredAt\n    metadata\n    actor {\n      id\n      username\n    }\n    # For an agent's action, actor resolves to the OWNER of the agent key —\n    # so filtering by an operator still finds what their agent did for them.\n    # actorKind and actorLabel are what distinguish the two.\n    actorKind\n    actorLabel\n  }\n": typeof types.TimelineEventFieldsFragmentDoc,
    "\n  query TimelineBuckets(\n    $operationId: ID!\n    $granularity: TimelineGranularity = DAY\n    $timezone: String!\n    $from: String\n    $to: String\n    $types: [String!]\n    $actorIds: [ID!]\n  ) {\n    timelineBuckets(\n      operationId: $operationId\n      granularity: $granularity\n      timezone: $timezone\n      from: $from\n      to: $to\n      types: $types\n      actorIds: $actorIds\n    ) {\n      bucketStart\n      count\n      topicCounts {\n        topic\n        subjectKind\n        count\n        emoji\n        icon\n        color\n      }\n    }\n  }\n": typeof types.TimelineBucketsDocument,
    "\n  query TimelineEventsByDay(\n    $operationId: ID!\n    $date: DateTime!\n    $timezone: String!\n    $granularity: TimelineGranularity = DAY\n    $types: [String!]\n    $actorIds: [ID!]\n    $first: Int = 100\n    $after: String\n  ) {\n    timelineEventsByDay(\n      operationId: $operationId\n      date: $date\n      timezone: $timezone\n      granularity: $granularity\n      types: $types\n      actorIds: $actorIds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TimelineEventFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n    }\n  }\n": typeof types.TimelineEventsByDayDocument,
    "\n  subscription TimelineEventAdded($operationId: ID!) {\n    timelineEventAdded(operationId: $operationId) {\n      ...TimelineEventFields\n    }\n  }\n": typeof types.TimelineEventAddedDocument,
    "\n  mutation CreateCustomTimelineEvent(\n    $operationId: ID!\n    $input: CreateCustomTimelineEventInput!\n  ) {\n    createCustomTimelineEvent(operationId: $operationId, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n": typeof types.CreateCustomTimelineEventDocument,
    "\n  mutation UpdateCustomTimelineEvent(\n    $id: ID!\n    $input: UpdateCustomTimelineEventInput!\n  ) {\n    updateCustomTimelineEvent(id: $id, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n": typeof types.UpdateCustomTimelineEventDocument,
    "\n  mutation DeleteCustomTimelineEvent($id: ID!) {\n    deleteCustomTimelineEvent(id: $id)\n  }\n": typeof types.DeleteCustomTimelineEventDocument,
    "\n  fragment UserFields on User {\n    id\n    username\n    roles\n    active\n    authSource\n    createdAt\n    updatedAt\n  }\n": typeof types.UserFieldsFragmentDoc,
    "\n  query Me {\n    me {\n      ...UserFields\n      hiddenIdentities\n      skillDownloadedVersion\n      skillDownloadedAt\n      skillUpdateSnoozedVersion\n      completedGuides\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": typeof types.MeDocument,
    "\n  mutation CompleteGuide($guide: String!) {\n    completeGuide(guide: $guide) {\n      id\n      completedGuides\n    }\n  }\n": typeof types.CompleteGuideDocument,
    "\n  mutation RecordIconUse($name: String!) {\n    recordIconUse(name: $name) {\n      id\n      frequentIcons\n    }\n  }\n": typeof types.RecordIconUseDocument,
    "\n  mutation TouchRecentOperation($operationId: ID!) {\n    touchRecentOperation(operationId: $operationId) {\n      id\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": typeof types.TouchRecentOperationDocument,
    "\n  mutation ImportLocalPreferences($input: ImportLocalPreferencesInput!) {\n    importLocalPreferences(input: $input) {\n      id\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": typeof types.ImportLocalPreferencesDocument,
    "\n  query User($id: ID!) {\n    user(id: $id) {\n      ...UserFields\n    }\n  }\n": typeof types.UserDocument,
    "\n  query Users(\n    $search: String\n    $sortBy: UserSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    users(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...UserFields\n          apiKey {\n            ...APIKeyFields\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.UsersDocument,
    "\n  mutation CreateUser($input: CreateUserInput!) {\n    createUser(input: $input) {\n      ...UserFields\n    }\n  }\n": typeof types.CreateUserDocument,
    "\n  mutation UpdateUser($id: ID!, $input: UpdateUserInput!) {\n    updateUser(id: $id, input: $input) {\n      ...UserFields\n    }\n  }\n": typeof types.UpdateUserDocument,
    "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n": typeof types.DeleteUserDocument,
    "\n  mutation SetHiddenIdentities($names: [String!]!) {\n    setHiddenIdentities(names: $names) {\n      id\n      hiddenIdentities\n    }\n  }\n": typeof types.SetHiddenIdentitiesDocument,
    "\n  subscription UserChanged {\n    userChanged {\n      action\n      userId\n      username\n      user {\n        ...UserFields\n      }\n    }\n  }\n": typeof types.UserChangedDocument,
    "\n  fragment VPNTunnelFields on VPNTunnel {\n    id\n    operationId\n    operationName\n    routes\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    clients\n    open\n    streams\n    stopsAt\n  }\n": typeof types.VpnTunnelFieldsFragmentDoc,
    "\n  query VPNTunnels($operationId: ID, $search: String, $first: Int, $after: String) {\n    vpnTunnels(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...VPNTunnelFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": typeof types.VpnTunnelsDocument,
    "\n  subscription VPNTunnelChanged($operationId: ID) {\n    vpnTunnelChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      tunnel {\n        ...VPNTunnelFields\n      }\n    }\n  }\n": typeof types.VpnTunnelChangedDocument,
    "\n  fragment WikiDocumentTreeFields on WikiDocument {\n    id\n    # operationId is required so per-parent cache writes (revealPath,\n    # ensureWikiTree) can key on the row's *actual* operation rather than\n    # trusting whichever operationId the caller had in scope at fetch time.\n    # Without it, opening a /wiki/<operationDocId> URL while the Public tab\n    # is active silently pollutes the Public children cache with operation\n    # rows — sidebar then renders the wrong tree under Public.\n    operationId\n    parentDocumentId\n    title\n    emoji\n    icon\n    color\n    sortOrder\n    childCount\n    hasContent\n    kind\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    lastUpdatedAt\n    updatedAt\n  }\n": typeof types.WikiDocumentTreeFieldsFragmentDoc,
    "\n  fragment WikiDocumentLiteFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    isTemplate\n    deletedAt\n  }\n": typeof types.WikiDocumentLiteFieldsFragmentDoc,
    "\n  fragment WikiDocumentBacklinkFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    updatedAt\n    ancestors { id title emoji icon color kind isDeleted }\n  }\n": typeof types.WikiDocumentBacklinkFieldsFragmentDoc,
    "\n  fragment WikiDocumentFields on WikiDocument {\n    id\n    operationId\n    parentDocumentId\n    ancestors { id title emoji icon color kind isDeleted }\n    title\n    kind\n    content\n    emoji\n    color\n    icon\n    sortOrder\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    createdBy { id username }\n    lastUpdatedBy { id username }\n    lastUpdatedAt\n    lastBackupAt\n    createdAt\n    updatedAt\n  }\n": typeof types.WikiDocumentFieldsFragmentDoc,
    "\n  fragment WikiDocumentBackupListFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    trigger\n    description\n    contentLength\n    createdBy { id username }\n    createdAt\n  }\n": typeof types.WikiDocumentBackupListFieldsFragmentDoc,
    "\n  fragment WikiDocumentBackupDetailFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    kind\n    content\n    contentLength\n    trigger\n    description\n    createdBy { id username }\n    createdAt\n  }\n": typeof types.WikiDocumentBackupDetailFieldsFragmentDoc,
    "\n  fragment WikiDocumentVisitListFields on WikiDocumentVisit {\n    id\n    visitedAt\n    document {\n      id\n      title\n      emoji\n      icon\n      color\n      kind\n      ancestors { id title emoji icon color kind isDeleted }\n    }\n  }\n": typeof types.WikiDocumentVisitListFieldsFragmentDoc,
    "\n  query WikiDocumentTree($operationId: ID!) {\n    wikiDocumentTree(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": typeof types.WikiDocumentTreeDocument,
    "\n  query WikiTemplates($operationId: ID!) {\n    wikiTemplates(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": typeof types.WikiTemplatesDocument,
    "\n  query WikiDocumentMarkdown($id: ID!) {\n    wikiDocumentMarkdown(id: $id)\n  }\n": typeof types.WikiDocumentMarkdownDocument,
    "\n  query WikiDrawingScene($id: ID!) {\n    wikiDrawingScene(id: $id)\n  }\n": typeof types.WikiDrawingSceneDocument,
    "\n  query WikiDocumentChildren($operationId: ID!, $parentDocumentId: ID) {\n    wikiDocumentChildren(\n      operationId: $operationId\n      parentDocumentId: $parentDocumentId\n    ) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": typeof types.WikiDocumentChildrenDocument,
    "\n  query WikiDocumentTreeRevealPath($documentId: ID!) {\n    wikiDocumentTreeRevealPath(documentId: $documentId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": typeof types.WikiDocumentTreeRevealPathDocument,
    "\n  query WikiDocumentDescendantIds($documentId: ID!) {\n    wikiDocumentDescendantIds(documentId: $documentId)\n  }\n": typeof types.WikiDocumentDescendantIdsDocument,
    "\n  query WikiDocumentTrashCount($operationId: ID!) {\n    wikiDocumentTrashCount(operationId: $operationId)\n  }\n": typeof types.WikiDocumentTrashCountDocument,
    "\n  query WikiDocument($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentFields\n    }\n  }\n": typeof types.WikiDocumentDocument,
    "\n  query WikiRecentDocuments(\n    $operationId: ID!\n    $sortBy: WikiDocumentSortField\n    $first: Int\n    $after: String\n  ) {\n    wikiDocuments(\n      operationId: $operationId\n      sortBy: $sortBy\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdAt\n          updatedAt\n          lastUpdatedAt\n          createdBy { id username }\n          lastUpdatedBy { id username }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": typeof types.WikiRecentDocumentsDocument,
    "\n  query WikiSearch(\n    $operationId: ID!\n    $scope: ID\n    $query: String!\n    $first: Int\n    $after: String\n  ) {\n    wikiSearch(\n      operationId: $operationId\n      scope: $scope\n      query: $query\n      first: $first\n      after: $after\n    ) {\n      hits: nodes {\n        document {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdBy { id username }\n        }\n        snippet\n        matchRanges { start end }\n        score\n      }\n      total: totalCount\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n": typeof types.WikiSearchDocument,
    "\n  query WikiDocumentLite($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n    }\n  }\n": typeof types.WikiDocumentLiteDocument,
    "\n  query WikiDocumentPreview($id: ID!, $excerptLength: Int) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n      excerpt(maxLength: $excerptLength)\n      hasContent\n      kind\n      childCount\n      updatedAt\n      ancestors {\n        id\n        title\n        emoji\n        icon\n        color\n        isDeleted\n      }\n    }\n  }\n": typeof types.WikiDocumentPreviewDocument,
    "\n  query WikiDocumentBacklinks($documentId: ID!) {\n    wikiDocumentBacklinks(documentId: $documentId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": typeof types.WikiDocumentBacklinksDocument,
    "\n  query WikiDocumentTrash($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentTrash(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          deletedAt\n          deletedBy { id username }\n          createdAt\n          ancestors { id title emoji icon color kind isDeleted }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": typeof types.WikiDocumentTrashDocument,
    "\n  query WikiDocumentBackups($documentId: ID!, $first: Int, $after: String) {\n    wikiDocumentBackups(documentId: $documentId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentBackupListFields\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": typeof types.WikiDocumentBackupsDocument,
    "\n  query WikiDocumentBackupDetail($id: ID!) {\n    wikiDocumentBackup(id: $id) {\n      ...WikiDocumentBackupDetailFields\n    }\n  }\n": typeof types.WikiDocumentBackupDetailDocument,
    "\n  query WikiDocumentPresence($documentId: ID!) {\n    wikiDocumentPresence(documentId: $documentId) {\n      documentId\n      activeEditors { userId username connectedAt }\n    }\n  }\n": typeof types.WikiDocumentPresenceDocument,
    "\n  query WikiDocumentHistory($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentHistory(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentVisitListFields\n        }\n      }\n      totalCount\n    }\n  }\n": typeof types.WikiDocumentHistoryDocument,
    "\n  mutation CreateWikiDocument($operationId: ID!, $input: CreateWikiDocumentInput!) {\n    createWikiDocument(operationId: $operationId, input: $input) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      createdBy { id username }\n      createdAt updatedAt\n    }\n  }\n": typeof types.CreateWikiDocumentDocument,
    "\n  mutation UpdateWikiDocument($id: ID!, $input: UpdateWikiDocumentInput!) {\n    updateWikiDocument(id: $id, input: $input) {\n      id title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      updatedAt\n    }\n  }\n": typeof types.UpdateWikiDocumentDocument,
    "\n  mutation ReorderWikiDocumentSiblings($input: ReorderWikiDocumentSiblingsInput!) {\n    reorderWikiDocumentSiblings(input: $input) {\n      id sortOrder parentDocumentId updatedAt\n    }\n  }\n": typeof types.ReorderWikiDocumentSiblingsDocument,
    "\n  mutation DeleteWikiDocument($id: ID!) {\n    deleteWikiDocument(id: $id)\n  }\n": typeof types.DeleteWikiDocumentDocument,
    "\n  mutation DuplicateWikiDocument($id: ID!, $withChildren: Boolean) {\n    duplicateWikiDocument(id: $id, withChildren: $withChildren) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      createdAt updatedAt\n    }\n  }\n": typeof types.DuplicateWikiDocumentDocument,
    "\n  mutation SetWikiDocumentTemplate($id: ID!, $isTemplate: Boolean!) {\n    setWikiDocumentTemplate(id: $id, isTemplate: $isTemplate) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n      isTemplate\n      updatedAt\n    }\n  }\n": typeof types.SetWikiDocumentTemplateDocument,
    "\n  mutation InstantiateTemplate(\n    $templateId: ID!\n    $targetOperationId: ID!\n    $parentDocumentId: ID\n    $title: String\n    $emoji: String\n    $icon: String\n    $color: String\n  ) {\n    instantiateTemplate(\n      templateId: $templateId\n      targetOperationId: $targetOperationId\n      parentDocumentId: $parentDocumentId\n      title: $title\n      emoji: $emoji\n      icon: $icon\n      color: $color\n    ) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      isTemplate\n      sourceTemplateId\n      checklistTotal\n      checklistRequired\n      checklistAnswered\n      createdAt updatedAt\n    }\n  }\n": typeof types.InstantiateTemplateDocument,
    "\n  mutation RestoreWikiDocument($id: ID!, $cascade: Boolean) {\n    restoreWikiDocument(id: $id, cascade: $cascade) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n    }\n  }\n": typeof types.RestoreWikiDocumentDocument,
    "\n  query WikiDocumentTrashedDescendants($documentId: ID!) {\n    wikiDocumentTrashedDescendants(documentId: $documentId) {\n      id title emoji icon color kind\n    }\n  }\n": typeof types.WikiDocumentTrashedDescendantsDocument,
    "\n  mutation PermanentlyDeleteWikiDocument($id: ID!) {\n    permanentlyDeleteWikiDocument(id: $id)\n  }\n": typeof types.PermanentlyDeleteWikiDocumentDocument,
    "\n  mutation EmptyWikiDocumentTrash($operationId: ID!) {\n    emptyWikiDocumentTrash(operationId: $operationId)\n  }\n": typeof types.EmptyWikiDocumentTrashDocument,
    "\n  mutation CreateWikiDocumentBackup($documentId: ID!, $description: String) {\n    createWikiDocumentBackup(documentId: $documentId, description: $description) {\n      id documentId title trigger description\n      createdBy { id username }\n      createdAt\n    }\n  }\n": typeof types.CreateWikiDocumentBackupDocument,
    "\n  mutation RestoreWikiDocumentBackup($documentId: ID!, $backupId: ID!) {\n    restoreWikiDocumentBackup(documentId: $documentId, backupId: $backupId) {\n      id title content\n    }\n  }\n": typeof types.RestoreWikiDocumentBackupDocument,
    "\n  mutation DeleteWikiDocumentBackup($id: ID!) {\n    deleteWikiDocumentBackup(id: $id)\n  }\n": typeof types.DeleteWikiDocumentBackupDocument,
    "\n  mutation TrackWikiDocumentVisit($documentId: ID!) {\n    trackWikiDocumentVisit(documentId: $documentId) {\n      id\n      visitedAt\n    }\n  }\n": typeof types.TrackWikiDocumentVisitDocument,
    "\n  subscription WikiDocumentChanged($operationId: ID!) {\n    wikiDocumentChanged(operationId: $operationId) {\n      action\n      documentId\n      operationId\n      parentDocumentId\n      previousParentDocumentId\n    }\n  }\n": typeof types.WikiDocumentChangedDocument,
    "\n  subscription WikiDocumentPresenceChanged($operationId: ID!) {\n    wikiDocumentPresenceChanged(operationId: $operationId) {\n      documentId operationId userId username action\n    }\n  }\n": typeof types.WikiDocumentPresenceChangedDocument,
};
const documents: Documents = {
    "\n  fragment AgentActionFields on AgentAction {\n    id\n    agentKeyId\n    agentName\n    tool\n    write\n    outcome\n    error\n    arguments\n    durationMs\n    occurredAt\n    operation {\n      id\n      name\n    }\n  }\n": types.AgentActionFieldsFragmentDoc,
    "\n  query MyAgentActions(\n    $agentKeyId: ID\n    $operationId: ID\n    $writesOnly: Boolean\n    $outcomes: [AgentActionOutcome!]\n    $first: Int\n    $after: String\n  ) {\n    myAgentActions(\n      agentKeyId: $agentKeyId\n      operationId: $operationId\n      writesOnly: $writesOnly\n      outcomes: $outcomes\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...AgentActionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MyAgentActionsDocument,
    "\n  query MyAgentActivitySummary {\n    myAgentActivitySummary {\n      agentKeyId\n      agentName\n      actions\n      operations\n      lastSeen\n    }\n  }\n": types.MyAgentActivitySummaryDocument,
    "\n  subscription MyAgentActionOccurred {\n    myAgentActionOccurred {\n      agentKeyId\n      agentName\n      tool\n      write\n      outcome\n      operationId\n    }\n  }\n": types.MyAgentActionOccurredDocument,
    "\n  subscription AgentActivity($operationId: ID!) {\n    agentActivity(operationId: $operationId) {\n      operationId\n      agentKeyId\n      agentName\n      agentLabel\n      ownerUserId\n      tool\n      write\n      outcome\n      summary\n    }\n  }\n": types.AgentActivityDocument,
    "\n  fragment AgentKeyFields on AgentKey {\n    id\n    keyId\n    name\n    enabled\n    maxRole\n    allowWrites\n    allowCommands\n    approveCommands\n    allowTunnels\n    commands\n    operationScopes {\n      id\n      name\n    }\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n": types.AgentKeyFieldsFragmentDoc,
    "\n  query MyAgentKeys {\n    myAgentKeys {\n      ...AgentKeyFields\n    }\n  }\n": types.MyAgentKeysDocument,
    "\n  mutation CreateAgentKey($input: CreateAgentKeyInput!) {\n    createAgentKey(input: $input) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n": types.CreateAgentKeyDocument,
    "\n  mutation RegenerateAgentKey($id: ID!) {\n    regenerateAgentKey(id: $id) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n": types.RegenerateAgentKeyDocument,
    "\n  mutation UpdateAgentKey($id: ID!, $input: UpdateAgentKeyInput!) {\n    updateAgentKey(id: $id, input: $input) {\n      ...AgentKeyFields\n    }\n  }\n": types.UpdateAgentKeyDocument,
    "\n  mutation SetAgentKeyEnabled($id: ID!, $enabled: Boolean!) {\n    setAgentKeyEnabled(id: $id, enabled: $enabled) {\n      ...AgentKeyFields\n    }\n  }\n": types.SetAgentKeyEnabledDocument,
    "\n  mutation DeleteAgentKey($id: ID!) {\n    deleteAgentKey(id: $id)\n  }\n": types.DeleteAgentKeyDocument,
    "\n  query AgentKeyOperations($search: String, $first: Int, $after: String) {\n    operations(search: $search, first: $first, after: $after, member: true, sortBy: NAME, sortDirection: ASC) {\n      edges {\n        node {\n          id\n          name\n          members {\n            role\n            user {\n              id\n            }\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.AgentKeyOperationsDocument,
    "\n  fragment APIKeyFields on APIKey {\n    id\n    keyId\n    enabled\n    readOnly\n    expiresAt\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n": types.ApiKeyFieldsFragmentDoc,
    "\n  query MyAPIKey {\n    myAPIKey {\n      ...APIKeyFields\n    }\n  }\n": types.MyApiKeyDocument,
    "\n  mutation CreateMyAPIKey($input: APIKeyInput) {\n    createMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n": types.CreateMyApiKeyDocument,
    "\n  mutation RegenerateMyAPIKey($input: APIKeyInput) {\n    regenerateMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n": types.RegenerateMyApiKeyDocument,
    "\n  mutation SetMyAPIKeyEnabled($enabled: Boolean!) {\n    setMyAPIKeyEnabled(enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n": types.SetMyApiKeyEnabledDocument,
    "\n  mutation DeleteMyAPIKey {\n    deleteMyAPIKey\n  }\n": types.DeleteMyApiKeyDocument,
    "\n  mutation AdminSetAPIKeyEnabled($userId: ID!, $enabled: Boolean!) {\n    adminSetAPIKeyEnabled(userId: $userId, enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n": types.AdminSetApiKeyEnabledDocument,
    "\n  mutation AdminDeleteAPIKey($userId: ID!) {\n    adminDeleteAPIKey(userId: $userId)\n  }\n": types.AdminDeleteApiKeyDocument,
    "\n  fragment BuildSchemaFields on BuildSchema {\n    version\n    crypto\n    persistedSessions\n    failover\n    maxTasks\n    compression\n    errorCodesPerBuild\n    dynamicCommands {\n      add\n      remove\n      removePrepare\n    }\n    helloHook {\n      required\n      rehello\n      timeout\n      apiScopes\n    }\n    fields {\n      ...ModuleFieldDefFields\n    }\n    metadata {\n      ...ModuleFieldDefFields\n    }\n    channels {\n      moduleName\n      num\n      versions\n      kinds {\n        kind\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    targets {\n      id\n      kind\n      label\n      description\n      format\n      platforms\n      platformFrom\n      traits\n      optionalTraits\n      inputs {\n        key\n        label\n        description\n        required\n        multiple\n        maxItems\n        allowFiles\n        requireBuildFilename\n        acceptFiles\n        maxFileSize\n        fileMetadata {\n          ...ModuleFieldDefFields\n        }\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      fields {\n        ...ModuleFieldDefFields\n      }\n      metadata {\n        ...ModuleFieldDefFields\n      }\n      channels {\n        moduleName\n        versions\n        kinds\n      }\n      hasCommandLoader\n      dynamicCommands {\n        add\n        remove\n        removePrepare\n      }\n      helloHook {\n        required\n        rehello\n        timeout\n        apiScopes\n      }\n    }\n    commands {\n      id\n      op\n      label\n      description\n      targets\n      platforms\n      default\n      required\n      legacy\n      action\n      kinds\n      composite\n      uses\n      dynamicAddTargets\n      dynamicRemoveTargets\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    factoryCommands {\n      id\n      label\n      description\n      result\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    errorCodes {\n      code\n      label\n      description\n      fixed\n    }\n  }\n": types.BuildSchemaFieldsFragmentDoc,
    "\n  fragment BuildFileFields on BuildFile {\n    id\n    operationId\n    name\n    size\n    sha256\n    mediaType\n    createdAt\n  }\n": types.BuildFileFieldsFragmentDoc,
    "\n  fragment BuildRecipeFields on BuildRecipe {\n    id\n    name\n    description\n    ownerUserId\n    ownerUsername\n    createdAt\n    updatedAt\n    nodes {\n      id\n      kind\n      label\n      positionX\n      positionY\n      moduleName\n      target\n      schemaVersion\n      platform\n      values\n      askFields\n      commands\n      askCommands\n      compression\n      uniqueErrorCodes\n      commandLoader\n      maxTasks\n      failover\n      allowFiles\n      accepts {\n        formats\n        platforms\n        traits\n        excludeTraits\n        metadata\n      }\n    }\n    edges {\n      id\n      sourceNodeId\n      targetNodeId\n      targetSlot\n      position\n      fileName\n      askFileName\n    }\n  }\n": types.BuildRecipeFieldsFragmentDoc,
    "\n  fragment BuildFields on Build {\n    id\n    operationId\n    persistedSession\n    description\n    moduleName\n    target\n    kind\n    platform\n    schemaVersion\n    state\n    allowNewSessions\n    pinnedInstance\n    instance\n    factoryVersion\n    recipeSnapshot {\n      recipeId\n      recipeName\n      nodes {\n        id\n        kind\n        label\n        positionX\n        positionY\n        moduleName\n        target\n        schemaVersion\n        platform\n        values\n        askFields\n        commands\n        askCommands\n        compression\n        uniqueErrorCodes\n        commandLoader\n        maxTasks\n        failover\n        allowFiles\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      edges {\n        id\n        sourceNodeId\n        targetNodeId\n        targetSlot\n        position\n        fileName\n        askFileName\n      }\n    }\n    inputs {\n      key\n      source\n      buildId\n      fileId\n      description\n      moduleName\n      target\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      buildDeleted\n    }\n    stages {\n      id\n      label\n      core\n      state\n      message\n      startedAt\n      finishedAt\n    }\n    artifact {\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      deleted\n    }\n    sidecars {\n      key\n      filename\n      size\n      sha256\n      mediaType\n    }\n    error {\n      code\n      message\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    startedAt\n    finishedAt\n    deadline\n  }\n": types.BuildFieldsFragmentDoc,
    "\n  query FactoryKinds {\n    factoryKinds {\n      moduleName\n      icon\n      iconLight\n      instances {\n        instance\n        version\n        dev\n        schemaVersion\n        current\n        commands\n        schema {\n          ...BuildSchemaFields\n        }\n      }\n      schema {\n        ...BuildSchemaFields\n      }\n    }\n  }\n": types.FactoryKindsDocument,
    "\n  query BuildFiles($operationId: ID!) {\n    buildFiles(operationId: $operationId) {\n      ...BuildFileFields\n    }\n  }\n": types.BuildFilesDocument,
    "\n  query Builds(\n    $operationId: ID!\n    $search: String\n    $states: [BuildState!]\n    $moduleNames: [String!]\n    $targets: [String!]\n    $platforms: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    builds(\n      operationId: $operationId\n      search: $search\n      states: $states\n      moduleNames: $moduleNames\n      targets: $targets\n      platforms: $platforms\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...BuildFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.BuildsDocument,
    "\n  query BuildCandidates($operationId: ID!, $first: Int) {\n    builds(operationId: $operationId, states: [SUCCEEDED], first: $first) {\n      nodes {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        createdAt\n        artifact {\n          filename\n          size\n          format\n          platform\n          traits\n          metadata\n          deleted\n        }\n      }\n    }\n  }\n": types.BuildCandidatesDocument,
    "\n  query Build($id: ID!) {\n    build(id: $id) {\n      ...BuildFields\n      bundledInto {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        state\n        format\n        filename\n        createdAt\n      }\n      values\n      commands\n      connections\n      connectionDescriptions\n      failover\n      maxTasks\n      compression\n      errorCodes {\n        exitCode\n        code\n        label\n        description\n        fixed\n      }\n      uniqueErrorCodes\n      commandLoader\n      crypto\n      envelope\n      codec\n      warnings\n      cancelledBy {\n        type\n        id\n        name\n      }\n    }\n  }\n": types.BuildDocument,
    "\n  query BuildLog($id: ID!, $after: Int) {\n    buildLog(id: $id, after: $after) {\n      live\n      cursor\n      more\n      trimmed\n      lines {\n        step\n        at\n        text\n        missing\n      }\n    }\n  }\n": types.BuildLogDocument,
    "\n  query BuildRequest($id: ID!) {\n    build(id: $id) {\n      id\n      request\n      instance\n      startedAt\n    }\n  }\n": types.BuildRequestDocument,
    "\n  mutation CreateBuild($operationId: ID!, $input: BuildInput!) {\n    createBuild(operationId: $operationId, input: $input) {\n      ...BuildFields\n    }\n  }\n": types.CreateBuildDocument,
    "\n  mutation CancelBuild($id: ID!) {\n    cancelBuild(id: $id) {\n      ...BuildFields\n    }\n  }\n": types.CancelBuildDocument,
    "\n  mutation DeleteBuild($id: ID!) {\n    deleteBuild(id: $id)\n  }\n": types.DeleteBuildDocument,
    "\n  mutation DeleteBuilds($operationId: ID!, $ids: [ID!], $matching: BuildMatchInput) {\n    deleteBuilds(operationId: $operationId, ids: $ids, matching: $matching)\n  }\n": types.DeleteBuildsDocument,
    "\n  mutation UpdateBuildDescription($id: ID!, $description: String!) {\n    updateBuildDescription(id: $id, description: $description) {\n      ...BuildFields\n    }\n  }\n": types.UpdateBuildDescriptionDocument,
    "\n  mutation SetBuildAllowNewSessions($id: ID!, $allow: Boolean!) {\n    setBuildAllowNewSessions(id: $id, allow: $allow) {\n      ...BuildFields\n    }\n  }\n": types.SetBuildAllowNewSessionsDocument,
    "\n  mutation DeleteBuildArtifact($id: ID!) {\n    deleteBuildArtifact(id: $id) {\n      ...BuildFields\n    }\n  }\n": types.DeleteBuildArtifactDocument,
    "\n  subscription BuildChanged($operationId: ID!) {\n    buildChanged(operationId: $operationId) {\n      buildId\n      operationId\n      deleted\n    }\n  }\n": types.BuildChangedDocument,
    "\n  query BuildRecipes($search: String) {\n    buildRecipes(search: $search) {\n      ...BuildRecipeFields\n    }\n  }\n": types.BuildRecipesDocument,
    "\n  query BuildRecipe($id: ID!) {\n    buildRecipe(id: $id) {\n      ...BuildRecipeFields\n    }\n  }\n": types.BuildRecipeDocument,
    "\n  mutation CreateBuildRecipe($input: BuildRecipeInput!) {\n    createBuildRecipe(input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n": types.CreateBuildRecipeDocument,
    "\n  mutation UpdateBuildRecipe($id: ID!, $input: BuildRecipeInput!) {\n    updateBuildRecipe(id: $id, input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n": types.UpdateBuildRecipeDocument,
    "\n  mutation DeleteBuildRecipe($id: ID!) {\n    deleteBuildRecipe(id: $id)\n  }\n": types.DeleteBuildRecipeDocument,
    "\n  mutation RunBuildRecipe($operationId: ID!, $input: RunBuildRecipeInput!) {\n    runBuildRecipe(operationId: $operationId, input: $input) {\n      bundleBuild {\n        ...BuildFields\n      }\n      minionBuilds {\n        ...BuildFields\n      }\n    }\n  }\n": types.RunBuildRecipeDocument,
    "\n  fragment ChannelEndpointFields on ChannelEndpoint {\n    id\n    operationId\n    name\n    slug\n    description\n    moduleName\n    kind\n    schemaVersion\n    schemaChanged\n    values\n    problems {\n      key\n      message\n    }\n    revision\n    updatedBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": types.ChannelEndpointFieldsFragmentDoc,
    "\n  query ChannelKinds {\n    channelKinds {\n      moduleName\n      icon\n      iconLight\n      schema {\n        version\n        kinds {\n          kind\n          fields {\n            ...ModuleFieldDefFields\n          }\n          summary\n        }\n      }\n    }\n  }\n": types.ChannelKindsDocument,
    "\n  query ChannelEndpoints(\n    $operationId: ID!\n    $search: String\n    $moduleNames: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    channelEndpoints(\n      operationId: $operationId\n      search: $search\n      moduleNames: $moduleNames\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...ChannelEndpointFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.ChannelEndpointsDocument,
    "\n  query ChannelEndpoint($id: ID!) {\n    channelEndpoint(id: $id) {\n      ...ChannelEndpointFields\n    }\n  }\n": types.ChannelEndpointDocument,
    "\n  query ChannelEndpointExport($id: ID!) {\n    channelEndpointExport(id: $id)\n  }\n": types.ChannelEndpointExportDocument,
    "\n  mutation CreateChannelEndpoint($operationId: ID!, $moduleName: String!, $input: ChannelEndpointInput!) {\n    createChannelEndpoint(operationId: $operationId, moduleName: $moduleName, input: $input) {\n      ...ChannelEndpointFields\n    }\n  }\n": types.CreateChannelEndpointDocument,
    "\n  mutation UpdateChannelEndpoint($id: ID!, $input: ChannelEndpointInput!, $expectedRevision: Int!) {\n    updateChannelEndpoint(id: $id, input: $input, expectedRevision: $expectedRevision) {\n      ...ChannelEndpointFields\n    }\n  }\n": types.UpdateChannelEndpointDocument,
    "\n  mutation DeleteChannelEndpoint($id: ID!) {\n    deleteChannelEndpoint(id: $id)\n  }\n": types.DeleteChannelEndpointDocument,
    "\n  fragment CredentialCommentFields on CredentialComment {\n    id\n    text\n    createdAt\n    updatedAt\n    author {\n      id\n      username\n    }\n  }\n": types.CredentialCommentFieldsFragmentDoc,
    "\n  fragment CredentialFields on Credential {\n    id\n    rev\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n    validity\n    tags\n    comments {\n      ...CredentialCommentFields\n    }\n    viewerCanModerateComments\n    createdBy {\n      id\n      username\n    }\n    backlinkCount\n    createdAt\n    updatedAt\n  }\n": types.CredentialFieldsFragmentDoc,
    "\n  fragment CredentialFieldsWithOperation on Credential {\n    ...CredentialFields\n    operation {\n      id\n      name\n    }\n  }\n": types.CredentialFieldsWithOperationFragmentDoc,
    "\n  fragment CredentialChipFields on Credential {\n    id\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    validity\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n  }\n": types.CredentialChipFieldsFragmentDoc,
    "\n  query CredentialTypes {\n    credentialTypes {\n      type\n      label\n      description\n      fields {\n        field\n        label\n        kind\n        required\n        hint\n      }\n    }\n  }\n": types.CredentialTypesDocument,
    "\n  query CredentialChip($id: ID!) {\n    credential(id: $id) {\n      ...CredentialChipFields\n    }\n  }\n": types.CredentialChipDocument,
    "\n  query Credential($id: ID!) {\n    credential(id: $id) {\n      ...CredentialFields\n    }\n  }\n": types.CredentialDocument,
    "\n  query Credentials(\n    $operationId: ID!\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    credentials(\n      operationId: $operationId\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.CredentialsDocument,
    "\n  query CredentialUsage($id: ID!) {\n    credential(id: $id) {\n      id\n      usage {\n        targets {\n          id\n          name\n          moduleName\n          kind\n          buildId\n          accept\n          login {\n            accepted\n            at\n          }\n        }\n        endpoints {\n          id\n          name\n          moduleName\n          kind\n          accept\n        }\n        builds\n        tasks\n      }\n    }\n  }\n": types.CredentialUsageDocument,
    "\n  query CredentialTags($operationId: ID!) {\n    credentialTags(operationId: $operationId)\n  }\n": types.CredentialTagsDocument,
    "\n  query CredentialSourceHashes($id: ID!) {\n    credential(id: $id) {\n      id\n      sourceHashes {\n        id\n        value\n        status\n      }\n    }\n  }\n": types.CredentialSourceHashesDocument,
    "\n  query CredentialBacklinks($credentialId: ID!) {\n    wikiDocumentsReferencingCredential(credentialId: $credentialId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": types.CredentialBacklinksDocument,
    "\n  query MyCredentials(\n    $operationIds: [ID!]\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    myCredentials(\n      operationIds: $operationIds\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MyCredentialsDocument,
    "\n  query MyCredentialTags($operationIds: [ID!]) {\n    myCredentialTags(operationIds: $operationIds)\n  }\n": types.MyCredentialTagsDocument,
    "\n  mutation CreateCredential($operationId: ID!, $input: CreateCredentialInput!) {\n    createCredential(operationId: $operationId, input: $input) {\n      ...CredentialFields\n    }\n  }\n": types.CreateCredentialDocument,
    "\n  mutation UpdateCredential($id: ID!, $input: UpdateCredentialInput!) {\n    updateCredential(id: $id, input: $input) {\n      ...CredentialFields\n    }\n  }\n": types.UpdateCredentialDocument,
    "\n  mutation DeleteCredential($id: ID!) {\n    deleteCredential(id: $id)\n  }\n": types.DeleteCredentialDocument,
    "\n  mutation AddCredentialComment($credentialId: ID!, $text: String!) {\n    addCredentialComment(credentialId: $credentialId, text: $text) {\n      ...CredentialFields\n    }\n  }\n": types.AddCredentialCommentDocument,
    "\n  mutation UpdateCredentialComment(\n    $credentialId: ID!\n    $commentId: ID!\n    $text: String!\n  ) {\n    updateCredentialComment(\n      credentialId: $credentialId\n      commentId: $commentId\n      text: $text\n    ) {\n      ...CredentialFields\n    }\n  }\n": types.UpdateCredentialCommentDocument,
    "\n  mutation DeleteCredentialComment($credentialId: ID!, $commentId: ID!) {\n    deleteCredentialComment(credentialId: $credentialId, commentId: $commentId) {\n      ...CredentialFields\n    }\n  }\n": types.DeleteCredentialCommentDocument,
    "\n  subscription CredentialChanged($operationId: ID!) {\n    credentialChanged(operationId: $operationId) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFields\n      }\n    }\n  }\n": types.CredentialChangedDocument,
    "\n  subscription MyCredentialChanged($operationIds: [ID!]) {\n    myCredentialChanged(operationIds: $operationIds) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFieldsWithOperation\n      }\n    }\n  }\n": types.MyCredentialChangedDocument,
    "\n  fragment FsTaskRefFields on FsTaskRef {\n    taskId\n    sessionId\n    number\n    user\n  }\n": types.FsTaskRefFieldsFragmentDoc,
    "\n  fragment FsEntryFields on FsEntry {\n    path\n    name\n    parent\n    sep\n    type\n    size\n    modified\n    mode\n    owner\n    group\n    target\n    hidden\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n    downloaded {\n      taskId\n      fileId\n      size\n      sha256\n      stream\n      at\n    }\n    streamed {\n      taskId\n      size\n      sha256\n      at\n    }\n    uploaded {\n      taskId\n      size\n      sha256\n      stream\n      by\n      at\n    }\n    volume {\n      kind\n      device\n      label\n      fs\n      size\n      free\n      readOnly\n      noMedia\n      seenAt\n      seenBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n": types.FsEntryFieldsFragmentDoc,
    "\n  query FileBrowser($sessionId: ID!) {\n    fileBrowser(sessionId: $sessionId) {\n      key\n      networkHosts\n      sessions {\n        id\n        number\n        host\n        user\n        state\n        lastSeenAt\n      }\n      shareCredentials {\n        path\n        credentialId\n        credentialName\n      }\n    }\n  }\n": types.FileBrowserDocument,
    "\n  mutation SetFileBrowserShareCredential($sessionId: ID!, $path: String!, $credentialId: ID) {\n    setFileBrowserShareCredential(sessionId: $sessionId, path: $path, credentialId: $credentialId) {\n      path\n      credentialId\n      credentialName\n    }\n  }\n": types.SetFileBrowserShareCredentialDocument,
    "\n  mutation DeleteFileBrowserTree($sessionId: ID!, $path: String!, $reason: String!) {\n    deleteFileBrowserTree(sessionId: $sessionId, path: $path, reason: $reason) {\n      deletedEntries\n      deletedFiles\n    }\n  }\n": types.DeleteFileBrowserTreeDocument,
    "\n  query FileBrowserEntries(\n    $sessionId: ID!\n    $path: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n    $foldersOnly: Boolean\n  ) {\n    fileBrowserEntries(\n      sessionId: $sessionId\n      path: $path\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n      foldersOnly: $foldersOnly\n    ) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n      folder {\n        ...FsEntryFields\n      }\n    }\n  }\n": types.FileBrowserEntriesDocument,
    "\n  query FileBrowserSearch($sessionId: ID!, $query: String!, $host: String, $after: String, $first: Int, $showDeleted: Boolean) {\n    fileBrowserSearch(sessionId: $sessionId, query: $query, host: $host, after: $after, first: $first, showDeleted: $showDeleted) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": types.FileBrowserSearchDocument,
    "\n  subscription FileBrowserChanged($sessionId: ID!) {\n    fileBrowserChanged(sessionId: $sessionId) {\n      folder\n    }\n  }\n": types.FileBrowserChangedDocument,
    "\n  query MinionTask($id: ID!) {\n    minionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": types.MinionTaskDocument,
    "\n  mutation PublishOperatorFocus($input: OperatorFocusInput!) {\n    publishOperatorFocus(input: $input)\n  }\n": types.PublishOperatorFocusDocument,
    "\n  query MyOperatorFocus {\n    myOperatorFocus {\n      route\n      operationId\n      wikiOperationId\n      wikiDocumentId\n      machineId\n      credentialId\n      hashId\n      taskId\n      findingsTab\n      topologyLens\n      topologyFocusedNodeId\n      topologyFocusedEdgeId\n      searchSummary\n      updatedAt\n    }\n  }\n": types.MyOperatorFocusDocument,
    "\n  fragment HashFields on Hash {\n    id\n    rev\n    operationId\n    value\n    status\n    comment\n    tags\n    credentialId\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n": types.HashFieldsFragmentDoc,
    "\n  fragment HashFieldsWithCredential on Hash {\n    ...HashFields\n    credential {\n      id\n      name\n      type\n      username\n    }\n  }\n": types.HashFieldsWithCredentialFragmentDoc,
    "\n  fragment HashFieldsWithOperation on Hash {\n    ...HashFields\n    operation {\n      id\n      name\n    }\n  }\n": types.HashFieldsWithOperationFragmentDoc,
    "\n  fragment HashChipFields on Hash {\n    id\n    operationId\n    value\n    status\n    credentialId\n  }\n": types.HashChipFieldsFragmentDoc,
    "\n  query HashChip($id: ID!) {\n    hash(id: $id) {\n      ...HashChipFields\n    }\n  }\n": types.HashChipDocument,
    "\n  query Hash($id: ID!) {\n    hash(id: $id) {\n      ...HashFieldsWithCredential\n    }\n  }\n": types.HashDocument,
    "\n  query Hashes(\n    $operationId: ID!\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    hashes(\n      operationId: $operationId\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.HashesDocument,
    "\n  query HashTags($operationId: ID!) {\n    hashTags(operationId: $operationId)\n  }\n": types.HashTagsDocument,
    "\n  query HashBacklinks($hashId: ID!) {\n    wikiDocumentsReferencingHash(hashId: $hashId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": types.HashBacklinksDocument,
    "\n  query MyHashes(\n    $operationIds: [ID!]\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    myHashes(\n      operationIds: $operationIds\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MyHashesDocument,
    "\n  query MyHashTags($operationIds: [ID!]) {\n    myHashTags(operationIds: $operationIds)\n  }\n": types.MyHashTagsDocument,
    "\n  mutation CreateHash($operationId: ID!, $input: CreateHashInput!) {\n    createHash(operationId: $operationId, input: $input) {\n      ...HashFields\n    }\n  }\n": types.CreateHashDocument,
    "\n  mutation UpdateHash($id: ID!, $input: UpdateHashInput!) {\n    updateHash(id: $id, input: $input) {\n      ...HashFields\n    }\n  }\n": types.UpdateHashDocument,
    "\n  mutation DeleteHash($id: ID!) {\n    deleteHash(id: $id)\n  }\n": types.DeleteHashDocument,
    "\n  mutation BulkImportHashes($operationId: ID!, $input: BulkImportHashesInput!) {\n    bulkImportHashes(operationId: $operationId, input: $input) {\n      added\n      skipped\n      hashes {\n        ...HashFields\n      }\n    }\n  }\n": types.BulkImportHashesDocument,
    "\n  mutation MarkHashCracked($id: ID!, $input: MarkHashCrackedInput!) {\n    markHashCracked(id: $id, input: $input) {\n      ...HashFieldsWithCredential\n    }\n  }\n": types.MarkHashCrackedDocument,
    "\n  subscription HashChanged($operationId: ID!) {\n    hashChanged(operationId: $operationId) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFields\n      }\n    }\n  }\n": types.HashChangedDocument,
    "\n  subscription MyHashChanged($operationIds: [ID!]) {\n    myHashChanged(operationIds: $operationIds) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFieldsWithOperation\n      }\n    }\n  }\n": types.MyHashChangedDocument,
    "\n  fragment MachineFields on Machine {\n    id\n    rev\n    operationId\n    machineKey\n    hostname\n    description\n    os\n    emoji\n    icon\n    color\n    interfaces {\n      name\n      mac\n      addresses\n    }\n    routes {\n      destination\n      gateway\n      interface\n    }\n    logins {\n      user\n      from\n      tty\n      lastSeen\n      count\n    }\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n": types.MachineFieldsFragmentDoc,
    "\n  query Machines(\n    $operationId: ID!\n    $search: String\n    $sortBy: MachineSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    machines(\n      operationId: $operationId\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MachineFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MachinesDocument,
    "\n  query Machine($id: ID!) {\n    machine(id: $id) {\n      ...MachineFields\n    }\n  }\n": types.MachineDocument,
    "\n  query SessionMachine($sessionId: ID!) {\n    sessionMachine(sessionId: $sessionId) {\n      ...MachineFields\n    }\n  }\n": types.SessionMachineDocument,
    "\n  query MachineSessions($machineId: ID!) {\n    machineSessions(machineId: $machineId) {\n      id\n      number\n      host\n      user\n      state\n      connected\n      archived\n      connKind\n      lateAt\n      lostAt\n      lastSeenAt\n    }\n  }\n": types.MachineSessionsDocument,
    "\n  mutation CreateMachine($operationId: ID!, $input: CreateMachineInput!) {\n    createMachine(operationId: $operationId, input: $input) {\n      ...MachineFields\n    }\n  }\n": types.CreateMachineDocument,
    "\n  mutation UpdateMachine($id: ID!, $input: UpdateMachineInput!) {\n    updateMachine(id: $id, input: $input) {\n      ...MachineFields\n    }\n  }\n": types.UpdateMachineDocument,
    "\n  mutation DeleteMachine($id: ID!) {\n    deleteMachine(id: $id)\n  }\n": types.DeleteMachineDocument,
    "\n  subscription MachineChanged($operationId: ID!) {\n    machineChanged(operationId: $operationId) {\n      action\n      machineId\n      machine {\n        ...MachineFields\n      }\n    }\n  }\n": types.MachineChangedDocument,
    "\n  query ParseMachineImport($text: String!) {\n    parseMachineImport(text: $text) {\n      command\n      commandError\n      hostname\n      errorCount\n      usedCount\n      skippedCount\n      lines {\n        raw\n        error\n        segments {\n          text\n          role\n        }\n      }\n      interfaces {\n        name\n        mac\n        addresses\n      }\n      routes {\n        destination\n        gateway\n        interface\n      }\n      logins {\n        user\n        from\n        tty\n        lastSeen\n        count\n      }\n    }\n  }\n": types.ParseMachineImportDocument,
    "\n  fragment MinionListenerFields on MinionListener {\n    id\n    operationId\n    operationName\n    bind\n    listen\n    bound\n    udp\n    front\n    to\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n": types.MinionListenerFieldsFragmentDoc,
    "\n  query MinionListeners($operationId: ID, $search: String, $first: Int, $after: String) {\n    minionListeners(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...MinionListenerFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MinionListenersDocument,
    "\n  subscription MinionListenerChanged($operationId: ID) {\n    minionListenerChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      listener {\n        ...MinionListenerFields\n      }\n    }\n  }\n": types.MinionListenerChangedDocument,
    "\n  fragment MinionSessionFields on MinionSession {\n    id\n    rev\n    state\n    archived\n    folderId\n    mark {\n      color\n      icon\n      emoji\n    }\n    number\n    operationId\n    buildId\n    buildDescription\n    description\n    moduleName\n    target\n    platform\n    commandLoader\n    commandsChangedAt\n    staged\n    pid\n    os\n    arch\n    host\n    user\n    domain\n    proc\n    machineId\n    integrity\n    acting {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    addrs\n    address\n    addressPicked\n    outputEncoding\n    sleepInterval\n    sleepJitter\n    lateAt\n    lostAt\n    persisted\n    restartCount\n    restarts {\n      at\n      pid\n      host\n      buildId\n    }\n    peerAddress\n    peers {\n      address\n      firstSeen\n      lastSeen\n      count\n    }\n    via {\n      sessionId\n      number\n      taskId\n    }\n    viaSince\n    version\n    roundtripTime\n    x\n    createdAt\n    lastSeenAt\n    connected\n    codecDownSince\n    conn\n    connKind\n    connCount\n    connectionsChangedAt\n    connChanges {\n      at\n      from\n      to\n      reason\n    }\n    maxTasks\n    maxTasksSettable\n    maxTasksPending\n    maxTasksNotTaken\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    awaitingApproval\n    feedbackAt\n    feedbackReadAt\n    feedbackIgnoresAt\n  }\n": types.MinionSessionFieldsFragmentDoc,
    "\n  fragment MinionFeedbackFields on MinionFeedback {\n    id\n    level\n    msg\n    code\n    taskId\n    at\n    count\n    receivedAt\n    unread\n    ignored\n    fromCore\n  }\n": types.MinionFeedbackFieldsFragmentDoc,
    "\n  query MinionFeedback($sessionId: ID!, $level: MinionFeedbackLevel, $search: String, $after: String, $first: Int) {\n    minionFeedback(sessionId: $sessionId, level: $level, search: $search, after: $after, first: $first) {\n      entries: nodes {\n        ...MinionFeedbackFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": types.MinionFeedbackDocument,
    "\n  query MinionIdentities($sessionId: ID!, $after: String, $first: Int) {\n    minionIdentities(sessionId: $sessionId, after: $after, first: $first) {\n      entries: nodes {\n        id\n        at\n        scope\n        user\n        domain\n        integrity\n        how\n        credentialId\n        taskId\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n": types.MinionIdentitiesDocument,
    "\n  query MinionSessionTimeline($sessionId: ID!, $from: DateTime, $to: DateTime) {\n    minionSessionTimeline(sessionId: $sessionId, from: $from, to: $to) {\n      sessionId\n      sessionCreatedAt\n      sessionClosedAt\n      serverNow\n      spans {\n        id\n        lane\n        kind\n        point\n        startedAt\n        endedAt\n        taskId\n        intervalMs\n        jitter\n        pid\n        host\n        buildId\n        reason\n        connPlace\n        fromPlace\n        channel\n        connKind\n        via {\n          sessionId\n          number\n          taskId\n        }\n        command\n        port\n        bind\n        bound\n        target\n        routes\n        udp\n        tls\n        openedByName\n        streams\n        up\n        down\n        serves\n        downstream {\n          sessionId\n          number\n        }\n      }\n    }\n  }\n": types.MinionSessionTimelineDocument,
    "\n  mutation MarkMinionFeedbackRead($id: ID!) {\n    markMinionFeedbackRead(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n": types.MarkMinionFeedbackReadDocument,
    "\n  query MinionFeedbackIgnores($id: ID!) {\n    minionSession(id: $id) {\n      id\n      feedbackIgnores {\n        id\n        code\n        msg\n        by\n        byName\n        at\n      }\n    }\n  }\n": types.MinionFeedbackIgnoresDocument,
    "\n  mutation SetMinionFeedbackIgnored($id: ID!, $ignored: Boolean!) {\n    setMinionFeedbackIgnored(id: $id, ignored: $ignored) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionFeedbackIgnoredDocument,
    "\n  mutation RemoveMinionFeedbackIgnore($sessionId: ID!, $ruleId: ID!) {\n    removeMinionFeedbackIgnore(sessionId: $sessionId, ruleId: $ruleId) {\n      ...MinionSessionFields\n    }\n  }\n": types.RemoveMinionFeedbackIgnoreDocument,
    "\n  query MinionSessions(\n    $operationId: ID!\n    $archived: Boolean\n    $folderId: ID\n    $search: String\n    $filters: [MinionSessionFilterInput!]\n    $sortBy: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionSessions(\n      operationId: $operationId\n      archived: $archived\n      folderId: $folderId\n      search: $search\n      filters: $filters\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionSessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MinionSessionsDocument,
    "\n  subscription MinionSessionChanged($operationId: ID!) {\n    minionSessionChanged(operationId: $operationId) {\n      action\n      sessionId\n      operationId\n      session {\n        ...MinionSessionFields\n      }\n    }\n  }\n": types.MinionSessionChangedDocument,
    "\n  query MinionSessionValues($operationId: ID!, $column: String!) {\n    minionSessionValues(operationId: $operationId, column: $column)\n  }\n": types.MinionSessionValuesDocument,
    "\n  fragment MinionSessionsLayoutFields on MinionSessionsLayout {\n    columns\n    sort {\n      column\n      direction\n    }\n    filters {\n      column\n      op\n      text\n      values\n      min\n      max\n      seconds\n      from\n      to\n    }\n    split\n    consoleSplit\n    filesSplit\n    paneTextSize\n    promptFx\n    widths {\n      column\n      px\n    }\n    paneParked\n    folders {\n      operationId\n      folderId\n    }\n  }\n": types.MinionSessionsLayoutFieldsFragmentDoc,
    "\n  query MinionSessionsLayout {\n    minionSessionsLayout {\n      ...MinionSessionsLayoutFields\n    }\n  }\n": types.MinionSessionsLayoutDocument,
    "\n  mutation SetMinionSessionsLayout($layout: MinionSessionsLayoutInput) {\n    setMinionSessionsLayout(layout: $layout) {\n      ...MinionSessionsLayoutFields\n    }\n  }\n": types.SetMinionSessionsLayoutDocument,
    "\n  mutation SetMinionSessionAddress($id: ID!, $address: String) {\n    setMinionSessionAddress(id: $id, address: $address) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionAddressDocument,
    "\n  mutation SetMinionSessionOutputEncoding($id: ID!, $encoding: String) {\n    setMinionSessionOutputEncoding(id: $id, encoding: $encoding) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionOutputEncodingDocument,
    "\n  mutation SetMinionSessionMaxTasks($id: ID!, $max: Int!) {\n    setMinionSessionMaxTasks(id: $id, max: $max) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionMaxTasksDocument,
    "\n  query MinionSessionRunningTasks($id: ID!) {\n    minionSession(id: $id) {\n      id\n      runningTasks\n      runningTunnels\n    }\n  }\n": types.MinionSessionRunningTasksDocument,
    "\n  query MinionSession($id: ID!) {\n    minionSession(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n": types.MinionSessionDocument,
    "\n  query MinionSessionConnections($id: ID!) {\n    minionSession(id: $id) {\n      id\n      connections {\n        place\n        moduleName\n        kind\n        params\n        values\n      }\n    }\n  }\n": types.MinionSessionConnectionsDocument,
    "\n  mutation SetMinionSessionArchived($id: ID!, $archived: Boolean!) {\n    setMinionSessionArchived(id: $id, archived: $archived) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionArchivedDocument,
    "\n  mutation SetMinionSessionsArchived(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $archived: Boolean!\n  ) {\n    setMinionSessionsArchived(operationId: $operationId, ids: $ids, matching: $matching, archived: $archived)\n  }\n": types.SetMinionSessionsArchivedDocument,
    "\n  mutation SetMinionSessionDescription($id: ID!, $description: String!) {\n    setMinionSessionDescription(id: $id, description: $description) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionDescriptionDocument,
    "\n  mutation SetMinionSessionMark($id: ID!, $mark: MinionSessionMarkInput) {\n    setMinionSessionMark(id: $id, mark: $mark) {\n      ...MinionSessionFields\n    }\n  }\n": types.SetMinionSessionMarkDocument,
    "\n  mutation SetMinionSessionsMark(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $mark: MinionSessionMarkInput\n  ) {\n    setMinionSessionsMark(operationId: $operationId, ids: $ids, matching: $matching, mark: $mark)\n  }\n": types.SetMinionSessionsMarkDocument,
    "\n  fragment MinionSessionFolderFields on MinionSessionFolder {\n    id\n    operationId\n    name\n    icon\n    emoji\n    color\n    order\n    sessions\n  }\n": types.MinionSessionFolderFieldsFragmentDoc,
    "\n  query MinionSessionFolders($operationId: ID!) {\n    minionSessionFolders(operationId: $operationId) {\n      ...MinionSessionFolderFields\n    }\n  }\n": types.MinionSessionFoldersDocument,
    "\n  mutation CreateMinionSessionFolder($operationId: ID!, $input: MinionSessionFolderInput!) {\n    createMinionSessionFolder(operationId: $operationId, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n": types.CreateMinionSessionFolderDocument,
    "\n  mutation UpdateMinionSessionFolder($id: ID!, $input: MinionSessionFolderInput!) {\n    updateMinionSessionFolder(id: $id, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n": types.UpdateMinionSessionFolderDocument,
    "\n  mutation MoveMinionSessionFolder($id: ID!, $before: ID) {\n    moveMinionSessionFolder(id: $id, before: $before) {\n      ...MinionSessionFolderFields\n    }\n  }\n": types.MoveMinionSessionFolderDocument,
    "\n  mutation DeleteMinionSessionFolder($id: ID!) {\n    deleteMinionSessionFolder(id: $id)\n  }\n": types.DeleteMinionSessionFolderDocument,
    "\n  mutation SetMinionSessionsFolder($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $folderId: ID) {\n    setMinionSessionsFolder(operationId: $operationId, ids: $ids, matching: $matching, folderId: $folderId)\n  }\n": types.SetMinionSessionsFolderDocument,
    "\n  query MinionSessionCount($operationId: ID!) {\n    minionSessionCount(operationId: $operationId)\n  }\n": types.MinionSessionCountDocument,
    "\n  fragment MinionTargetFields on MinionTarget {\n    id\n    operationId\n    buildId\n    buildDescription\n    conn\n    connName\n    moduleName\n    kind\n    values\n    name\n    retries\n    policy\n    state\n    stateDetail\n    stateAt\n    problems {\n      key\n      message\n    }\n    sessionId\n    session {\n      id\n      number\n    }\n    delegateId\n    delegate {\n      id\n      number\n      host\n      user\n    }\n    failures\n    unreachableSince\n    nextCallAt\n    lastCallAt\n    lastOkAt\n    calls\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": types.MinionTargetFieldsFragmentDoc,
    "\n  query MinionTargets(\n    $operationId: ID!\n    $search: String\n    $buildId: ID\n    $states: [String!]\n    $first: Int\n    $after: String\n  ) {\n    minionTargets(\n      operationId: $operationId\n      search: $search\n      buildId: $buildId\n      states: $states\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionTargetFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MinionTargetsDocument,
    "\n  query BuildBindConnections($id: ID!) {\n    build(id: $id) {\n      id\n      bindConnections {\n        place\n        name\n        moduleName\n        kind\n        version\n        delegatedOnly\n        agentless\n        problem\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n  }\n": types.BuildBindConnectionsDocument,
    "\n  mutation AddMinionTarget($buildId: ID!, $conn: Int!, $input: MinionTargetInput!, $sessionId: ID) {\n    addMinionTarget(buildId: $buildId, conn: $conn, input: $input, sessionId: $sessionId) {\n      ...MinionTargetFields\n    }\n  }\n": types.AddMinionTargetDocument,
    "\n  mutation UpdateMinionTarget($id: ID!, $input: MinionTargetInput!) {\n    updateMinionTarget(id: $id, input: $input) {\n      ...MinionTargetFields\n    }\n  }\n": types.UpdateMinionTargetDocument,
    "\n  mutation CheckMinionTarget($id: ID!) {\n    checkMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": types.CheckMinionTargetDocument,
    "\n  mutation ConnectMinionTarget($id: ID!) {\n    connectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": types.ConnectMinionTargetDocument,
    "\n  mutation DisconnectMinionTarget($id: ID!) {\n    disconnectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n": types.DisconnectMinionTargetDocument,
    "\n  mutation RemoveMinionTarget($id: ID!) {\n    removeMinionTarget(id: $id)\n  }\n": types.RemoveMinionTargetDocument,
    "\n  subscription MinionTargetChanged($operationId: ID!) {\n    minionTargetChanged(operationId: $operationId) {\n      action\n      targetId\n      operationId\n    }\n  }\n": types.MinionTargetChangedDocument,
    "\n  query DelegateSessions($operationId: ID!, $delegatesFor: MinionDelegatesForInput!, $search: String, $first: Int, $after: String) {\n    minionSessions(operationId: $operationId, delegatesFor: $delegatesFor, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          number\n          host\n          user\n          moduleName\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.DelegateSessionsDocument,
    "\n  query MinionSessionTarget($id: ID!) {\n    minionSession(id: $id) {\n      id\n      operationId\n      connKind\n      bindTarget {\n        ...MinionTargetFields\n      }\n    }\n  }\n": types.MinionSessionTargetDocument,
    "\n  fragment MinionFileFields on MinionFile {\n    id\n    name\n    kind\n    size\n    received\n    sha256\n    state\n    err\n    contentType\n    doneAt\n    width\n    height\n    display\n    thumb\n    createdAt\n    deletedAt\n    deletedBy\n    deletedByName\n    deletedReason\n  }\n": types.MinionFileFieldsFragmentDoc,
    "\n  fragment MinionTaskFields on MinionTask {\n    id\n    rev\n    sessionId\n    operationId\n    command\n    args\n    issuedBy\n    issuedByName\n    issuedByAgent\n    importantAt\n    importantBy\n    importantByName\n    state\n    queuedAt\n    scheduledAt\n    stopAt\n    runFor\n    approvalUntil\n    decidedBy\n    decidedByName\n    decidedAt\n    sentAt\n    sendCount\n    ackedAt\n    startedAt\n    doneAt\n    cancelRequestedAt\n    cancelReason\n    ok\n    exit\n    err\n    outputSize\n    outputTruncated\n    parts\n    dataParts\n    result\n    action\n    dataSize\n    dataTruncated\n    dataProblem\n    missingParts\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    feedbackIgnored\n    recordings\n    as {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    file {\n      ...MinionFileFields\n    }\n    upload {\n      fileId\n      name\n      size\n      sha256\n      acked\n      state\n      firstAckAt\n      lastAckAt\n      stream\n      sized\n      received\n      uploaderState\n      from\n      attachedAt\n      uploaderAt\n    }\n    stream {\n      name\n      size\n      sent\n      delivered\n      state\n      sha256\n      announcedAt\n      from\n      attachedAt\n      readerAt\n    }\n    delegate {\n      held\n      serves {\n        moduleName\n        versions\n        kinds\n      }\n      stopIdle\n      usedAt\n      carried\n      waiting\n      connections {\n        n\n        moduleName\n        kind\n        peer\n        openedAt\n        session {\n          id\n          number\n        }\n      }\n    }\n    tunnel {\n      port\n      address\n      front\n      desktop\n      login\n      loginProblem\n      reverse\n      to\n      path\n      source\n      tls\n      program\n      args\n      rows\n      cols\n      socksBind\n      cap\n      bind\n      listen\n      bound\n      udp\n      listening\n      stopsAt\n      open\n      streams\n      maxStreams\n      timeoutMs\n      kept\n      up\n      down\n      rttMs\n      resendAfterMs\n      routes\n      vpnClients {\n        id\n        name\n        user\n        machine\n        os\n        arch\n        version\n        from\n        since\n        connected\n        open\n        streams\n        up\n        down\n      }\n    }\n    parentId\n    subtaskAs\n    connectionText\n    cleanup\n    resultOf\n    composite {\n      status\n      ownOp\n      ownArgs\n      ownEnd {\n        state\n        ok\n        exit\n        err\n        at\n      }\n      subtasksUnderWay\n      subtasksEnded\n      phase\n      timerAt\n      silentSince\n      stoppedAt\n      calls\n    }\n    factory {\n      module\n      instance\n      acceptedAt\n      reportAt\n      waiting\n      waitingSince\n      resultAt\n    }\n    resultDeletedAt\n    resultDeletedBy\n    resultDeletedByName\n    resultDeletedReason\n    comments {\n      id\n      authorId\n      authorName\n      authorAgent\n      text\n      createdAt\n    }\n  }\n": types.MinionTaskFieldsFragmentDoc,
    "\n  query MinionTunnelStreams($taskId: ID!, $last: Int, $before: String, $search: String, $state: String) {\n    minionTunnelStreams(taskId: $taskId, last: $last, before: $before, search: $search, state: $state) {\n      streams: nodes {\n        stream\n        client\n        host\n        port\n        path\n        udp\n        kind\n        program\n        terminal\n        exit\n        came\n        openedAt\n        state\n        result\n        bound\n        msg\n        endedAt\n        end\n        up\n        down\n        resends\n        probes\n        windowUp\n        windowDown\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": types.MinionTunnelStreamsDocument,
    "\n  fragment RecordingFields on Recording {\n    id\n    taskId\n    sessionId\n    machine\n    number\n    front\n    format\n    userId\n    username\n    client\n    stream\n    settings\n    width\n    height\n    keys\n    state\n    startedAt\n    endedAt\n    durationMs\n    size\n    lost\n    video\n    videoSize\n    videoError\n    tracks {\n      id\n      kind\n      codec\n      label\n      width\n      height\n      rate\n      channels\n    }\n    end\n    msg\n    cleanedAt\n    path\n  }\n": types.RecordingFieldsFragmentDoc,
    "\n  query Recordings($taskId: ID!, $last: Int, $before: String) {\n    recordings(taskId: $taskId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": types.RecordingsDocument,
    "\n  query MachineRecordings($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    operationRecordings(operationId: $operationId, machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": types.MachineRecordingsDocument,
    "\n  query MachineScreenshots($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    minionFiles(operationId: $operationId, kind: \"screenshot\", machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      screenshots: nodes {\n        ...MinionFileFields\n        taskId\n        sessionId\n        machine\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": types.MachineScreenshotsDocument,
    "\n  mutation DeleteRecording($id: ID!) {\n    deleteRecording(id: $id)\n  }\n": types.DeleteRecordingDocument,
    "\n  mutation DeleteScreenshot($id: ID!) {\n    deleteScreenshot(id: $id)\n  }\n": types.DeleteScreenshotDocument,
    "\n  query MinionTaskOutput($id: ID!) {\n    minionTask(id: $id) {\n      id\n      output\n      outputUtf8\n      data\n      files {\n        ...MinionFileFields\n      }\n    }\n  }\n": types.MinionTaskOutputDocument,
    "\n  query MinionTaskOutputDecodings($id: ID!) {\n    minionTask(id: $id) {\n      id\n      outputDecodings {\n        encoding\n        name\n        text\n        unreadable\n      }\n    }\n  }\n": types.MinionTaskOutputDecodingsDocument,
    "\n  query MinionTaskFeedback($id: ID!) {\n    minionTask(id: $id) {\n      id\n      feedback {\n        ...MinionFeedbackFields\n      }\n    }\n  }\n": types.MinionTaskFeedbackDocument,
    "\n  query MinionFileStrings($fileId: ID!, $after: String, $first: Int, $minLength: Int, $encoding: String, $search: String) {\n    minionFileStrings(fileId: $fileId, after: $after, first: $first, minLength: $minLength, encoding: $encoding, search: $search) {\n      strings: nodes {\n        offset\n        length\n        encoding\n        text\n      }\n      next\n      done\n      readTo\n    }\n  }\n": types.MinionFileStringsDocument,
    "\n  query MinionTasks($sessionId: ID!, $last: Int, $before: String, $search: String, $important: Boolean, $composite: ID) {\n    minionTasks(sessionId: $sessionId, last: $last, before: $before, search: $search, important: $important, composite: $composite) {\n      tasks: nodes {\n        ...MinionTaskFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n": types.MinionTasksDocument,
    "\n  query MinionTaskImportantCount($sessionId: ID!) {\n    minionTaskImportantCount(sessionId: $sessionId)\n  }\n": types.MinionTaskImportantCountDocument,
    "\n  query MinionTaskDays($sessionId: ID!, $timezone: String!, $search: String, $important: Boolean, $composite: ID) {\n    minionTaskDays(sessionId: $sessionId, timezone: $timezone, search: $search, important: $important, composite: $composite)\n  }\n": types.MinionTaskDaysDocument,
    "\n  query MinionTaskDocument($id: ID!) {\n    minionTask(id: $id) {\n      id\n      document\n    }\n  }\n": types.MinionTaskDocumentDocument,
    "\n  query MinionSessionCommands($sessionId: ID!) {\n    minionSessionCommands(sessionId: $sessionId) {\n      id\n      label\n      description\n      required\n      legacy\n      result\n      action\n      kinds\n      composite\n      uses\n      factory\n      schedulable\n      stoppable\n      params {\n        ...ModuleFieldDefFields\n      }\n      rowActions {\n        id\n        label\n        command\n        mode\n        params {\n          param\n          columns\n        }\n      }\n    }\n  }\n": types.MinionSessionCommandsDocument,
    "\n  query MinionDesktopSettings($front: String!) {\n    minionDesktopSettings(front: $front) {\n      ...ModuleFieldDefFields\n    }\n  }\n": types.MinionDesktopSettingsDocument,
    "\n  mutation QueueMinionTask(\n    $sessionId: ID!\n    $command: String!\n    $args: JSON\n    $at: DateTime\n    $stopAt: DateTime\n    $runFor: String\n    $comment: String\n  ) {\n    queueMinionTask(sessionId: $sessionId, command: $command, args: $args, at: $at, stopAt: $stopAt, runFor: $runFor, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n": types.QueueMinionTaskDocument,
    "\n  mutation ApproveMinionTask($id: ID!) {\n    approveMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": types.ApproveMinionTaskDocument,
    "\n  mutation RejectMinionTask($id: ID!, $comment: String) {\n    rejectMinionTask(id: $id, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n": types.RejectMinionTaskDocument,
    "\n  mutation RunMinionTaskNow($id: ID!) {\n    runMinionTaskNow(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": types.RunMinionTaskNowDocument,
    "\n  mutation CancelMinionTask($id: ID!) {\n    cancelMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n": types.CancelMinionTaskDocument,
    "\n  mutation SetMinionTaskStop($id: ID!, $stopAt: DateTime, $runFor: String) {\n    setMinionTaskStop(id: $id, stopAt: $stopAt, runFor: $runFor) {\n      ...MinionTaskFields\n    }\n  }\n": types.SetMinionTaskStopDocument,
    "\n  mutation CutMediaRecording($taskId: ID!) {\n    cutMediaRecording(taskId: $taskId)\n  }\n": types.CutMediaRecordingDocument,
    "\n  mutation SetMinionTaskImportant($id: ID!, $important: Boolean!) {\n    setMinionTaskImportant(id: $id, important: $important) {\n      ...MinionTaskFields\n    }\n  }\n": types.SetMinionTaskImportantDocument,
    "\n  mutation AddMinionTaskComment($id: ID!, $text: String!) {\n    addMinionTaskComment(id: $id, text: $text) {\n      ...MinionTaskFields\n    }\n  }\n": types.AddMinionTaskCommentDocument,
    "\n  mutation SetMinionTunnelCap($taskId: ID!, $cap: Int!) {\n    setMinionTunnelCap(taskId: $taskId, cap: $cap) {\n      id\n    }\n  }\n": types.SetMinionTunnelCapDocument,
    "\n  mutation SetMinionTunnelRoutes($taskId: ID!, $routes: [String!]!) {\n    setMinionTunnelRoutes(taskId: $taskId, routes: $routes) {\n      id\n    }\n  }\n": types.SetMinionTunnelRoutesDocument,
    "\n  mutation CreateMinionVPNKey($taskId: ID!) {\n    createMinionVPNKey(taskId: $taskId) {\n      key\n      lapsesAt\n    }\n  }\n": types.CreateMinionVpnKeyDocument,
    "\n  mutation DisconnectMinionVPNClient($taskId: ID!, $client: ID!) {\n    disconnectMinionVPNClient(taskId: $taskId, client: $client) {\n      id\n    }\n  }\n": types.DisconnectMinionVpnClientDocument,
    "\n  mutation MinionStreamLink($taskId: ID!) {\n    minionStreamLink(taskId: $taskId) {\n      path\n      expiresAt\n    }\n  }\n": types.MinionStreamLinkDocument,
    "\n  subscription MinionTaskChanged($sessionId: ID!) {\n    minionTaskChanged(sessionId: $sessionId) {\n      ...MinionTaskFields\n    }\n  }\n": types.MinionTaskChangedDocument,
    "\n  query MinionSessionCommandCatalog($sessionId: ID!) {\n    minionSessionCommandCatalog(sessionId: $sessionId) {\n      commandLoader\n      supportsAdd\n      supportsRemove\n      commandsChangedAt\n      commands {\n        id\n        op\n        label\n        description\n        required\n        composite\n        uses\n        loaded\n        inBuild\n        canLoad\n        canUnload\n        unloadBlockedReason\n        pendingAction\n        pendingTaskId\n      }\n    }\n  }\n": types.MinionSessionCommandCatalogDocument,
    "\n  mutation LoadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    loadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n": types.LoadMinionSessionCommandsDocument,
    "\n  mutation UnloadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    unloadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n": types.UnloadMinionSessionCommandsDocument,
    "\n  query MinionTaskProcesses(\n    $taskId: ID!\n    $search: String\n    $sortBy: MinionProcessOrder\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $fold: MinionProcessFold\n    $flip: [Int!]\n  ) {\n    minionTaskProcesses(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after, fold: $fold, flip: $flip) {\n      edges {\n        cursor\n        node {\n          pid\n          ppid\n          name\n          path\n          cmdline\n          user\n          started\n          session\n          integrity\n          arch\n          threads\n          memory\n          cpuTime\n          state\n          depth\n          children\n          minion\n          context\n          last\n          guides\n          hidden\n          stem\n          mark {\n            color\n            icon\n            emoji\n            builtin\n          }\n          builtinMark\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      sep\n      systemTrees\n    }\n  }\n": types.MinionTaskProcessesDocument,
    "\n  query MinionTaskTable($taskId: ID!, $search: String, $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {\n    minionTaskTable(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after) {\n      title\n      columns {\n        key\n        label\n        type\n        unit\n      }\n      edges {\n        cursor\n        node {\n          index\n          cells\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      whole\n    }\n  }\n": types.MinionTaskTableDocument,
    "\n  query MinionTaskEventSequence($taskId: ID!) {\n    minionTaskEventSequence(taskId: $taskId) {\n      title\n      types {\n        key\n        label\n        fields {\n          key\n          label\n          type\n          unit\n        }\n      }\n      total\n      droppedByCore\n      droppedByMinion\n      problem\n      whole\n    }\n  }\n": types.MinionTaskEventSequenceDocument,
    "\n  query MinionTaskEvents(\n    $taskId: ID!\n    $from: Int\n    $to: Int\n    $search: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionTaskEvents(\n      taskId: $taskId\n      from: $from\n      to: $to\n      search: $search\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        cursor\n        node {\n          seq\n          index\n          time\n          type\n          cells\n          problem\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MinionTaskEventsDocument,
    "\n  mutation SetMinionProcessMark($name: String!, $mark: MinionSessionMarkInput) {\n    setMinionProcessMark(name: $name, mark: $mark) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n": types.SetMinionProcessMarkDocument,
    "\n  mutation ResetMinionProcessMark($name: String!) {\n    resetMinionProcessMark(name: $name) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n": types.ResetMinionProcessMarkDocument,
    "\n  mutation DeleteMinionTaskResult($id: ID!, $reason: String!) {\n    deleteMinionTaskResult(id: $id, reason: $reason) {\n      ...MinionTaskFields\n    }\n  }\n": types.DeleteMinionTaskResultDocument,
    "\n  fragment ModuleFields on Module {\n    instance\n    type\n    name\n    version\n    description\n    icon\n    iconLight\n    status\n    lastStatus\n    registeredAt\n    lastHeartbeatAt\n    deregisteredAt\n    deregisterReason\n    declaredDeadAt\n    blockedAt\n    blockedBy {\n      type\n      id\n      name\n    }\n    blockReason\n    brokerAuth\n    brokerUser\n  }\n": types.ModuleFieldsFragmentDoc,
    "\n  query Modules($search: String, $status: [ModuleStatus!], $type: [String!], $first: Int, $after: String) {\n    modules(search: $search, status: $status, type: $type, first: $first, after: $after) {\n      edges {\n        node {\n          ...ModuleFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.ModulesDocument,
    "\n  mutation BlockModule($instance: ID!, $reason: String) {\n    blockModule(instance: $instance, reason: $reason) {\n      ...ModuleFields\n    }\n  }\n": types.BlockModuleDocument,
    "\n  mutation UnblockModule($instance: ID!) {\n    unblockModule(instance: $instance) {\n      ...ModuleFields\n    }\n  }\n": types.UnblockModuleDocument,
    "\n  mutation DeleteModule($instance: ID!) {\n    deleteModule(instance: $instance)\n  }\n": types.DeleteModuleDocument,
    "\n  subscription ModuleChanged {\n    moduleChanged {\n      action\n      kind\n      instance\n      module {\n        ...ModuleFields\n      }\n    }\n  }\n": types.ModuleChangedDocument,
    "\n  fragment ModuleFieldDefFields on ModuleField {\n    key\n    num\n    type\n    label\n    description\n    group\n    order\n    unit\n    placeholder\n    format\n    required\n    default\n    min\n    max\n    pattern\n    maxLength\n    keyPattern\n    maxItems\n    options {\n      value\n      label\n      description\n    }\n    accept\n    maxSize\n    when {\n      key\n      values\n    }\n    advanced\n    platforms\n  }\n": types.ModuleFieldDefFieldsFragmentDoc,
    "\n  fragment ModuleDetailFields on Module {\n    ...ModuleFields\n    management {\n      schemaVersion\n      revision\n      appliedRevision\n      syncState\n      lastApplyError\n      capabilities\n      properties {\n        field {\n          ...ModuleFieldDefFields\n        }\n        apply\n        effective\n        source\n        value\n        isSet\n        rejectedReason\n        restartRequired\n      }\n      actions {\n        name\n        label\n        description\n        risk\n        confirm\n        timeoutSeconds\n        available\n        unavailableReason\n        params {\n          ...ModuleFieldDefFields\n        }\n      }\n      status {\n        key\n        type\n        label\n        description\n        unit\n        value\n        alert\n      }\n    }\n    connection {\n      version\n      kinds {\n        kind\n        agentless\n        fields {\n          ...ModuleFieldDefFields\n        }\n        target {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    build {\n      ...BuildSchemaFields\n    }\n    credential {\n      ...ModuleCredentialFields\n    }\n  }\n": types.ModuleDetailFieldsFragmentDoc,
    "\n  query Module($instance: ID!) {\n    module(instance: $instance) {\n      ...ModuleDetailFields\n    }\n  }\n": types.ModuleDocument,
    "\n  fragment ModuleActionInvocationFields on ModuleActionInvocation {\n    id\n    instance\n    action\n    params\n    status\n    result\n    error\n    actor {\n      type\n      id\n      name\n    }\n    startedAt\n    finishedAt\n  }\n": types.ModuleActionInvocationFieldsFragmentDoc,
    "\n  query ModuleActionInvocations($instance: ID!, $limit: Int) {\n    moduleActionInvocations(instance: $instance, limit: $limit) {\n      ...ModuleActionInvocationFields\n    }\n  }\n": types.ModuleActionInvocationsDocument,
    "\n  query ModuleConfigChanges($instance: ID!, $limit: Int) {\n    moduleConfigChanges(instance: $instance, limit: $limit) {\n      id\n      instance\n      revision\n      changes {\n        key\n        old\n        new\n      }\n      actor {\n        type\n        id\n        name\n      }\n      at\n    }\n  }\n": types.ModuleConfigChangesDocument,
    "\n  mutation UpdateModuleConfig(\n    $instance: ID!\n    $values: [ModuleConfigValueInput!]!\n    $expectedRevision: Int!\n  ) {\n    updateModuleConfig(\n      instance: $instance\n      values: $values\n      expectedRevision: $expectedRevision\n    ) {\n      ...ModuleDetailFields\n    }\n  }\n": types.UpdateModuleConfigDocument,
    "\n  mutation InvokeModuleAction($instance: ID!, $action: String!, $params: JSON) {\n    invokeModuleAction(instance: $instance, action: $action, params: $params) {\n      ...ModuleActionInvocationFields\n    }\n  }\n": types.InvokeModuleActionDocument,
    "\n  subscription ModuleLogs($instance: ID!, $minLevel: ModuleLogLevel) {\n    moduleLogs(instance: $instance, minLevel: $minLevel) {\n      backlog\n      dropped\n      lost\n      state\n      reason\n      records {\n        time\n        level\n        message\n        attrs\n      }\n    }\n  }\n": types.ModuleLogsDocument,
    "\n  fragment ModuleCredentialFields on ModuleCredential {\n    instance\n    moduleType\n    username\n    status\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    rotatedAt\n    rotatedBy {\n      type\n      id\n      name\n    }\n    lastUsedAt\n    lastSyncedAt\n    lastSyncError\n  }\n": types.ModuleCredentialFieldsFragmentDoc,
    "\n  query ModuleBrokerConfig {\n    moduleBrokerConfig {\n      authMode\n      vhost\n    }\n  }\n": types.ModuleBrokerConfigDocument,
    "\n  query ModuleCredentials($moduleType: String, $search: String) {\n    moduleCredentials(moduleType: $moduleType, search: $search) {\n      ...ModuleCredentialFields\n    }\n  }\n": types.ModuleCredentialsDocument,
    "\n  mutation CreateModuleCredential($moduleType: String!, $instance: ID!) {\n    createModuleCredential(moduleType: $moduleType, instance: $instance) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n": types.CreateModuleCredentialDocument,
    "\n  mutation RotateModuleCredential($instance: ID!, $disconnect: Boolean) {\n    rotateModuleCredential(instance: $instance, disconnect: $disconnect) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n": types.RotateModuleCredentialDocument,
    "\n  mutation RevokeModuleCredential($instance: ID!) {\n    revokeModuleCredential(instance: $instance)\n  }\n": types.RevokeModuleCredentialDocument,
    "\n  mutation SyncModuleCredentials {\n    syncModuleCredentials {\n      total\n      synced\n      failed\n    }\n  }\n": types.SyncModuleCredentialsDocument,
    "\n  fragment OperationFileFields on OperationFile {\n    id\n    operationId\n    groupId\n    name\n    size\n    sha256\n    contentType\n    uploadedBy {\n      type\n      id\n      name\n    }\n    createdAt\n  }\n": types.OperationFileFieldsFragmentDoc,
    "\n  fragment OperationFileGroupFields on OperationFileGroup {\n    id\n    operationId\n    name\n    files\n    size\n    soleFile {\n      ...OperationFileFields\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    ephemeral\n    keep\n    idleSince\n    autoDeletesAt\n    createdAt\n    updatedAt\n  }\n": types.OperationFileGroupFieldsFragmentDoc,
    "\n  query OperationFileGroups($operationId: ID!, $search: String, $includeEphemeral: Boolean, $first: Int, $after: String) {\n    operationFileGroups(operationId: $operationId, search: $search, includeEphemeral: $includeEphemeral, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileGroupFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n": types.OperationFileGroupsDocument,
    "\n  query OperationFileGroup($id: ID!) {\n    operationFileGroup(id: $id) {\n      ...OperationFileGroupFields\n    }\n  }\n": types.OperationFileGroupDocument,
    "\n  query OperationFiles($groupId: ID!, $search: String, $first: Int, $after: String) {\n    operationFiles(groupId: $groupId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n": types.OperationFilesDocument,
    "\n  mutation SendBuildArtifactsToDistribution(\n    $operationId: ID!\n    $items: [SendBuildArtifactInput!]!\n    $groupId: ID\n    $groupName: String\n  ) {\n    sendBuildArtifactsToDistribution(\n      operationId: $operationId\n      items: $items\n      groupId: $groupId\n      groupName: $groupName\n    ) {\n      ...OperationFileFields\n    }\n  }\n": types.SendBuildArtifactsToDistributionDocument,
    "\n  mutation RenameOperationFileGroup($id: ID!, $name: String!) {\n    renameOperationFileGroup(id: $id, name: $name) {\n      ...OperationFileGroupFields\n    }\n  }\n": types.RenameOperationFileGroupDocument,
    "\n  mutation SetOperationFileGroupKeep($id: ID!, $keep: Boolean!) {\n    setOperationFileGroupKeep(id: $id, keep: $keep) {\n      ...OperationFileGroupFields\n    }\n  }\n": types.SetOperationFileGroupKeepDocument,
    "\n  mutation DeleteOperationFileGroup($id: ID!) {\n    deleteOperationFileGroup(id: $id)\n  }\n": types.DeleteOperationFileGroupDocument,
    "\n  mutation RenameOperationFile($id: ID!, $name: String!) {\n    renameOperationFile(id: $id, name: $name) {\n      ...OperationFileFields\n    }\n  }\n": types.RenameOperationFileDocument,
    "\n  mutation MoveOperationFile($id: ID!, $groupId: ID!) {\n    moveOperationFile(id: $id, groupId: $groupId) {\n      ...OperationFileFields\n    }\n  }\n": types.MoveOperationFileDocument,
    "\n  mutation DeleteOperationFile($id: ID!) {\n    deleteOperationFile(id: $id)\n  }\n": types.DeleteOperationFileDocument,
    "\n  subscription OperationFileChanged($operationId: ID!) {\n    operationFileChanged(operationId: $operationId) {\n      action\n      change\n      operationId\n      groupId\n      fileId\n    }\n  }\n": types.OperationFileChangedDocument,
    "\n  fragment DistributionChannelFields on DistributionChannel {\n    instance\n    moduleName\n    icon\n    iconLight\n    status\n    fields {\n      ...ModuleFieldDefFields\n    }\n    summary\n  }\n": types.DistributionChannelFieldsFragmentDoc,
    "\n  subscription DistributionChannelChanged {\n    distributionChannelChanged {\n      instance\n      status\n    }\n  }\n": types.DistributionChannelChangedDocument,
    "\n  query DistributionChannels {\n    distributionChannels {\n      ...DistributionChannelFields\n    }\n  }\n": types.DistributionChannelsDocument,
    "\n  fragment DistributionStrategyFields on DistributionStrategy {\n    id\n    groupId\n    operationId\n    files {\n      fileId\n      grants\n      file {\n        ...OperationFileFields\n      }\n    }\n    rolling\n    perFile\n    granted\n    rules {\n      path\n      op\n      value\n    }\n    rulesMatch\n    channel\n    distributor {\n      ...DistributionChannelFields\n    }\n    params\n    problems {\n      key\n      message\n    }\n    availableDownloads\n    active\n    activeUntil\n    state\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n": types.DistributionStrategyFieldsFragmentDoc,
    "\n  query DistributionStrategies($groupId: ID!) {\n    distributionStrategies(groupId: $groupId) {\n      ...DistributionStrategyFields\n    }\n  }\n": types.DistributionStrategiesDocument,
    "\n  mutation CreateDistributionStrategy($groupId: ID!, $input: DistributionStrategyInput!) {\n    createDistributionStrategy(groupId: $groupId, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n": types.CreateDistributionStrategyDocument,
    "\n  mutation UpdateDistributionStrategy($id: ID!, $input: DistributionStrategyPatch!) {\n    updateDistributionStrategy(id: $id, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n": types.UpdateDistributionStrategyDocument,
    "\n  mutation AddDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    addDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n": types.AddDistributionStrategyFilesDocument,
    "\n  mutation RemoveDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    removeDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n": types.RemoveDistributionStrategyFilesDocument,
    "\n  mutation DeleteDistributionStrategy($id: ID!) {\n    deleteDistributionStrategy(id: $id)\n  }\n": types.DeleteDistributionStrategyDocument,
    "\n  fragment DistributionRecordFields on DistributionRecord {\n    id\n    fileId\n    fileName\n    strategyId\n    channel\n    channelKind\n    outcome\n    reason\n    reasonDetail\n    downloadsLeft\n    address\n    details\n    createdAt\n  }\n": types.DistributionRecordFieldsFragmentDoc,
    "\n  query DistributionRecords(\n    $groupId: ID!\n    $outcome: DistributionOutcome\n    $fileIds: [ID!]\n    $channels: [String!]\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    distributionRecords(\n      groupId: $groupId\n      outcome: $outcome\n      fileIds: $fileIds\n      channels: $channels\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...DistributionRecordFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.DistributionRecordsDocument,
    "\n  query DistributionRecordFacets($groupId: ID!) {\n    distributionRecordFacets(groupId: $groupId) {\n      files {\n        fileId\n        fileName\n        records\n      }\n      channels {\n        channel\n        channelKind\n        records\n      }\n    }\n  }\n": types.DistributionRecordFacetsDocument,
    "\n  fragment OperationalPortFields on OperationalPort {\n    id\n    operationId\n    operationName\n    port\n    front\n    to\n    path\n    program\n    address\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n": types.OperationalPortFieldsFragmentDoc,
    "\n  query OperationalPorts($operationId: ID, $search: String, $first: Int, $after: String) {\n    operationalPorts(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationalPortFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.OperationalPortsDocument,
    "\n  subscription OperationalPortChanged($operationId: ID) {\n    operationalPortChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      port {\n        ...OperationalPortFields\n      }\n    }\n  }\n": types.OperationalPortChangedDocument,
    "\n  fragment OperationMemberFields on OperationMember {\n    user {\n      id\n      username\n      roles\n      active\n      createdAt\n      updatedAt\n    }\n    role\n  }\n": types.OperationMemberFieldsFragmentDoc,
    "\n  fragment OperationFields on Operation {\n    id\n    name\n    description\n    members {\n      ...OperationMemberFields\n    }\n    createdAt\n    updatedAt\n  }\n": types.OperationFieldsFragmentDoc,
    "\n  query Operation($id: ID!) {\n    operation(id: $id) {\n      ...OperationFields\n    }\n  }\n": types.OperationDocument,
    "\n  query Operations(\n    $search: String\n    $sortBy: OperationSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $member: Boolean\n  ) {\n    operations(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n      member: $member\n    ) {\n      edges {\n        node {\n          ...OperationFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.OperationsDocument,
    "\n  query MyOperationRole($operationId: ID!) {\n    myOperationRole(operationId: $operationId)\n  }\n": types.MyOperationRoleDocument,
    "\n  mutation CreateOperation($input: CreateOperationInput!) {\n    createOperation(input: $input) {\n      ...OperationFields\n    }\n  }\n": types.CreateOperationDocument,
    "\n  mutation UpdateOperation($id: ID!, $input: UpdateOperationInput!) {\n    updateOperation(id: $id, input: $input) {\n      ...OperationFields\n    }\n  }\n": types.UpdateOperationDocument,
    "\n  mutation DeleteOperation($id: ID!) {\n    deleteOperation(id: $id)\n  }\n": types.DeleteOperationDocument,
    "\n  mutation AddOperationMember($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    addOperationMember(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n": types.AddOperationMemberDocument,
    "\n  mutation RemoveOperationMember($operationId: ID!, $userId: ID!) {\n    removeOperationMember(operationId: $operationId, userId: $userId) {\n      ...OperationFields\n    }\n  }\n": types.RemoveOperationMemberDocument,
    "\n  mutation UpdateOperationMemberRole($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    updateOperationMemberRole(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n": types.UpdateOperationMemberRoleDocument,
    "\n  query UserSuggestions($search: String!, $first: Int) {\n    userSuggestions(search: $search, first: $first) {\n      id\n      username\n    }\n  }\n": types.UserSuggestionsDocument,
    "\n  subscription OperationChanged($operationId: ID) {\n    operationChanged(operationId: $operationId) {\n      action\n      operationId\n      name\n      operation {\n        ...OperationFields\n      }\n    }\n  }\n": types.OperationChangedDocument,
    "\n  subscription OperationMemberChanged($operationId: ID) {\n    operationMemberChanged(operationId: $operationId) {\n      action\n      operationId\n      userId\n    }\n  }\n": types.OperationMemberChangedDocument,
    "\n  fragment RegKeyEntryFields on RegKeyEntry {\n    scopeKey\n    hive\n    path\n    name\n    parent\n    modified\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n  }\n": types.RegKeyEntryFieldsFragmentDoc,
    "\n  fragment RegValueEntryFields on RegValueEntry {\n    scopeKey\n    keyPath\n    name\n    type\n    rawType\n    size\n    data\n    truncated\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    writtenAt\n    writtenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n  }\n": types.RegValueEntryFieldsFragmentDoc,
    "\n  query RegistryBrowser($sessionId: ID!) {\n    registryBrowser(sessionId: $sessionId) {\n      key\n      sessions {\n        id\n        number\n        host\n        user\n        actingUser\n        state\n        lastSeenAt\n      }\n      scopes {\n        scopeKey\n        user\n        sid\n        profilePath\n        loaded\n        lastSeenAt\n      }\n      usersListedAt\n      usersListedBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n": types.RegistryBrowserDocument,
    "\n  query RegistryBrowserKeys(\n    $sessionId: ID!\n    $parentPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $showDeleted: Boolean\n  ) {\n    registryBrowserKeys(\n      sessionId: $sessionId\n      parentPath: $parentPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegKeyEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": types.RegistryBrowserKeysDocument,
    "\n  query RegistryBrowserValues(\n    $sessionId: ID!\n    $keyPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n  ) {\n    registryBrowserValues(\n      sessionId: $sessionId\n      keyPath: $keyPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegValueEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": types.RegistryBrowserValuesDocument,
    "\n  query RegistryBrowserSearch(\n    $sessionId: ID!\n    $query: String!\n    $rootPath: String\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $showDeleted: Boolean\n  ) {\n    registryBrowserSearch(\n      sessionId: $sessionId\n      query: $query\n      rootPath: $rootPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      showDeleted: $showDeleted\n    ) {\n      nodes {\n        kind\n        scopeKey\n        key {\n          ...RegKeyEntryFields\n        }\n        value {\n          ...RegValueEntryFields\n        }\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n": types.RegistryBrowserSearchDocument,
    "\n  subscription RegistryBrowserChanged($sessionId: ID!) {\n    registryBrowserChanged(sessionId: $sessionId) {\n      scopeKey\n      keyPath\n    }\n  }\n": types.RegistryBrowserChangedDocument,
    "\n  mutation DeleteRegistryBrowserTree($sessionId: ID!, $path: String!, $hkcuScope: String, $reason: String!) {\n    deleteRegistryBrowserTree(sessionId: $sessionId, path: $path, hkcuScope: $hkcuScope, reason: $reason) {\n      deletedKeys\n      deletedValues\n    }\n  }\n": types.DeleteRegistryBrowserTreeDocument,
    "\n  fragment SessionFields on Session {\n    id\n    userId\n    user {\n      id\n      username\n    }\n    ipAddress\n    userAgent\n    browser\n    os\n    device\n    status\n    lastActivityAt\n    isCurrent\n    createdAt\n    updatedAt\n  }\n": types.SessionFieldsFragmentDoc,
    "\n  query MySessions($activeOnly: Boolean, $first: Int, $after: String) {\n    mySessions(activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.MySessionsDocument,
    "\n  query Sessions($userId: ID, $search: String, $activeOnly: Boolean, $first: Int, $after: String) {\n    sessions(userId: $userId, search: $search, activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.SessionsDocument,
    "\n  query Session($id: ID!) {\n    session(id: $id) {\n      ...SessionFields\n    }\n  }\n": types.SessionDocument,
    "\n  mutation RevokeSession($id: ID!) {\n    revokeSession(id: $id)\n  }\n": types.RevokeSessionDocument,
    "\n  mutation RevokeAllMySessions {\n    revokeAllMySessions\n  }\n": types.RevokeAllMySessionsDocument,
    "\n  mutation AdminRevokeSession($id: ID!) {\n    adminRevokeSession(id: $id)\n  }\n": types.AdminRevokeSessionDocument,
    "\n  subscription MySessionChanged {\n    mySessionChanged {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n": types.MySessionChangedDocument,
    "\n  subscription SessionChanged($userId: ID) {\n    sessionChanged(userId: $userId) {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n": types.SessionChangedDocument,
    "\n  query SkillChangelog {\n    skillChangelog {\n      currentVersion\n      releases {\n        version\n        date\n        notes\n      }\n    }\n  }\n": types.SkillChangelogDocument,
    "\n  mutation SnoozeSkillUpdate($version: Int!) {\n    snoozeSkillUpdate(version: $version) {\n      id\n      skillUpdateSnoozedVersion\n    }\n  }\n": types.SnoozeSkillUpdateDocument,
    "\n  query SkillRegistry {\n    skillRegistry {\n      maxUploadBytes\n      skills {\n        id\n        name\n        description\n        ownerUserId\n        ownerUsername\n        currentVersion\n        updatedAt\n        sizeBytes\n        mine\n        downloadedVersion\n        downloadedAt\n        snoozedVersion\n        downloadUrl\n      }\n    }\n  }\n": types.SkillRegistryDocument,
    "\n  query SkillVersions($name: String!) {\n    skillVersions(name: $name) {\n      version\n      uploadedAt\n      uploadedByUsername\n      sizeBytes\n      notes\n      viaAgent\n    }\n  }\n": types.SkillVersionsDocument,
    "\n  mutation SnoozeSkill($name: String!, $version: Int!) {\n    snoozeSkill(name: $name, version: $version) {\n      id\n      snoozedVersion\n    }\n  }\n": types.SnoozeSkillDocument,
    "\n  mutation RemoveSkill($name: String!) {\n    removeSkill(name: $name) {\n      id\n      name\n    }\n  }\n": types.RemoveSkillDocument,
    "\n  subscription SkillChanged {\n    skillChanged {\n      action\n      skillId\n      name\n    }\n  }\n": types.SkillChangedDocument,
    "\n  query StorageStatus {\n    storageStatus {\n      at\n      recordsError\n      seaweedfs {\n        configured\n        reachable\n        error\n        version\n        leader\n        slots\n        freeSlots\n      }\n      disks {\n        node\n        dir\n        error\n        total\n        used\n        free\n        volumes\n        maxVolumes\n      }\n      buckets {\n        name\n        purposes\n        volumes\n        writableVolumes\n        readOnlyVolumes\n        size\n        deletedBytes\n        objects\n        objectBytes\n      }\n      warnings {\n        level\n        code\n        bucket\n        message\n      }\n    }\n  }\n": types.StorageStatusDocument,
    "\n  query StorageWarnings {\n    storageStatus {\n      warnings {\n        level\n      }\n    }\n  }\n": types.StorageWarningsDocument,
    "\n  query StorageConsumers($bucket: String!, $search: String, $first: Int, $after: String) {\n    storageConsumers(bucket: $bucket, search: $search, first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          operationId\n          operationName\n          purpose\n          kind\n          objects\n          bytes\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.StorageConsumersDocument,
    "\n  fragment StorageActionFields on StorageAction {\n    id\n    action\n    bucket\n    actor {\n      type\n      id\n      name\n    }\n    status\n    error\n    startedAt\n    finishedAt\n    freed\n    volumes\n    olderThanDays\n    before\n    operationId\n    operationName\n    recordings\n    bytes\n    plannedRecordings\n    plannedBytes\n    step\n    stepAt\n    cancelRequestedAt\n    cancelledBy {\n      type\n      id\n      name\n    }\n    vacuumPaused\n    reclaimVolumes {\n      state\n    }\n  }\n": types.StorageActionFieldsFragmentDoc,
    "\n  query StorageAction($id: ID!) {\n    storageAction(id: $id) {\n      ...StorageActionFields\n      reclaimVolumes {\n        id\n        bucket\n        server\n        size\n        deletedBytes\n        state\n        freed\n        msg\n        startedAt\n        finishedAt\n      }\n    }\n  }\n": types.StorageActionDocument,
    "\n  mutation CancelStorageAction($id: ID!) {\n    cancelStorageAction(id: $id) {\n      ...StorageActionFields\n    }\n  }\n": types.CancelStorageActionDocument,
    "\n  query StorageActions($first: Int, $after: String) {\n    storageActions(first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          ...StorageActionFields\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.StorageActionsDocument,
    "\n  mutation ReclaimStorage {\n    reclaimStorage {\n      ...StorageActionFields\n    }\n  }\n": types.ReclaimStorageDocument,
    "\n  mutation GrowStorageBucket($bucket: String!) {\n    growStorageBucket(bucket: $bucket) {\n      ...StorageActionFields\n    }\n  }\n": types.GrowStorageBucketDocument,
    "\n  fragment StorageRetentionFields on StorageRetention {\n    enabled\n    olderThanDays\n    updatedAt\n    updatedBy {\n      type\n      id\n      name\n    }\n    lastRun {\n      ...StorageActionFields\n    }\n    nextRunAt\n  }\n": types.StorageRetentionFieldsFragmentDoc,
    "\n  query StorageRetention {\n    storageRetention {\n      ...StorageRetentionFields\n    }\n  }\n": types.StorageRetentionDocument,
    "\n  query StorageCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    storageCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      recordings\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            recordings\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n": types.StorageCleanupPreviewDocument,
    "\n  mutation SetStorageRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setStorageRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n": types.SetStorageRetentionDocument,
    "\n  mutation CleanUpStorage($olderThanDays: Int!, $operationId: ID) {\n    cleanUpStorage(olderThanDays: $olderThanDays, operationId: $operationId) {\n      ...StorageActionFields\n    }\n  }\n": types.CleanUpStorageDocument,
    "\n  query OperationFilesRetention {\n    operationFilesRetention {\n      ...StorageRetentionFields\n    }\n  }\n": types.OperationFilesRetentionDocument,
    "\n  query OperationFilesCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    operationFilesCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      groups\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            groups\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n": types.OperationFilesCleanupPreviewDocument,
    "\n  mutation SetOperationFilesRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setOperationFilesRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n": types.SetOperationFilesRetentionDocument,
    "\n  mutation CleanUpOperationFiles($olderThanDays: Int!, $operationId: ID) {\n    cleanUpOperationFiles(olderThanDays: $olderThanDays, operationId: $operationId) {\n      groups\n      bytes\n    }\n  }\n": types.CleanUpOperationFilesDocument,
    "\n  fragment TaskFields on Task {\n    id\n    rev\n    operationId\n    name\n    description\n    riskScore\n    riskDescription\n    profitScore\n    profitDescription\n    stage\n    status\n    summary\n    assignees {\n      id\n      username\n    }\n    wikiReferences {\n      id\n      title\n      emoji\n    }\n    credentialReferences {\n      id\n      name\n      type\n    }\n    createdBy {\n      id\n      username\n    }\n    lastUpdatedBy {\n      id\n      username\n    }\n    lastUpdatedAt\n    deletedAt\n    doneAt\n    createdAt\n    updatedAt\n  }\n": types.TaskFieldsFragmentDoc,
    "\n  fragment TaskBacklinkFields on Task {\n    id\n    operationId\n    name\n    stage\n    status\n    riskScore\n    profitScore\n    assignees {\n      id\n      username\n    }\n  }\n": types.TaskBacklinkFieldsFragmentDoc,
    "\n  query Task($id: ID!) {\n    task(id: $id) {\n      ...TaskFields\n    }\n  }\n": types.TaskDocument,
    "\n  query Tasks(\n    $operationId: ID!\n    $stage: TaskStage\n    $excludeStages: [TaskStage!]\n    $riskScoreMin: Int\n    $riskScoreMax: Int\n    $profitScoreMin: Int\n    $profitScoreMax: Int\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    tasks(\n      operationId: $operationId\n      stage: $stage\n      excludeStages: $excludeStages\n      riskScoreMin: $riskScoreMin\n      riskScoreMax: $riskScoreMax\n      profitScoreMin: $profitScoreMin\n      profitScoreMax: $profitScoreMax\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TaskFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.TasksDocument,
    "\n  query TasksReferencingWikiDocument($documentId: ID!) {\n    tasksReferencingWikiDocument(documentId: $documentId) {\n      ...TaskBacklinkFields\n    }\n  }\n": types.TasksReferencingWikiDocumentDocument,
    "\n  mutation CreateTask($input: CreateTaskInput!) {\n    createTask(input: $input) {\n      ...TaskFields\n    }\n  }\n": types.CreateTaskDocument,
    "\n  mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {\n    updateTask(id: $id, input: $input) {\n      ...TaskFields\n    }\n  }\n": types.UpdateTaskDocument,
    "\n  mutation ChangeTaskStage($input: ChangeTaskStageInput!) {\n    changeTaskStage(input: $input) {\n      ...TaskFields\n    }\n  }\n": types.ChangeTaskStageDocument,
    "\n  mutation SetTaskAssignees($taskId: ID!, $assigneeIds: [ID!]!) {\n    setTaskAssignees(taskId: $taskId, assigneeIds: $assigneeIds) {\n      ...TaskFields\n    }\n  }\n": types.SetTaskAssigneesDocument,
    "\n  mutation SetTaskWikiReferences($taskId: ID!, $wikiIds: [ID!]!) {\n    setTaskWikiReferences(taskId: $taskId, wikiIds: $wikiIds) {\n      ...TaskFields\n    }\n  }\n": types.SetTaskWikiReferencesDocument,
    "\n  mutation AddTaskWikiReference($taskId: ID!, $wikiId: ID!) {\n    addTaskWikiReference(taskId: $taskId, wikiId: $wikiId) {\n      ...TaskFields\n    }\n  }\n": types.AddTaskWikiReferenceDocument,
    "\n  mutation SetTaskCredentialReferences(\n    $taskId: ID!\n    $credentialIds: [ID!]!\n  ) {\n    setTaskCredentialReferences(\n      taskId: $taskId\n      credentialIds: $credentialIds\n    ) {\n      ...TaskFields\n    }\n  }\n": types.SetTaskCredentialReferencesDocument,
    "\n  mutation DeleteTask($id: ID!) {\n    deleteTask(id: $id)\n  }\n": types.DeleteTaskDocument,
    "\n  subscription TaskChanged($operationId: ID!) {\n    taskChanged(operationId: $operationId) {\n      action\n      taskId\n      operationId\n      task {\n        ...TaskFields\n      }\n    }\n  }\n": types.TaskChangedDocument,
    "\n  fragment TimelineEventFields on TimelineEvent {\n    id\n    operationId\n    topic\n    subjectKind\n    subjectId\n    subjectName\n    occurredAt\n    metadata\n    actor {\n      id\n      username\n    }\n    # For an agent's action, actor resolves to the OWNER of the agent key —\n    # so filtering by an operator still finds what their agent did for them.\n    # actorKind and actorLabel are what distinguish the two.\n    actorKind\n    actorLabel\n  }\n": types.TimelineEventFieldsFragmentDoc,
    "\n  query TimelineBuckets(\n    $operationId: ID!\n    $granularity: TimelineGranularity = DAY\n    $timezone: String!\n    $from: String\n    $to: String\n    $types: [String!]\n    $actorIds: [ID!]\n  ) {\n    timelineBuckets(\n      operationId: $operationId\n      granularity: $granularity\n      timezone: $timezone\n      from: $from\n      to: $to\n      types: $types\n      actorIds: $actorIds\n    ) {\n      bucketStart\n      count\n      topicCounts {\n        topic\n        subjectKind\n        count\n        emoji\n        icon\n        color\n      }\n    }\n  }\n": types.TimelineBucketsDocument,
    "\n  query TimelineEventsByDay(\n    $operationId: ID!\n    $date: DateTime!\n    $timezone: String!\n    $granularity: TimelineGranularity = DAY\n    $types: [String!]\n    $actorIds: [ID!]\n    $first: Int = 100\n    $after: String\n  ) {\n    timelineEventsByDay(\n      operationId: $operationId\n      date: $date\n      timezone: $timezone\n      granularity: $granularity\n      types: $types\n      actorIds: $actorIds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TimelineEventFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n    }\n  }\n": types.TimelineEventsByDayDocument,
    "\n  subscription TimelineEventAdded($operationId: ID!) {\n    timelineEventAdded(operationId: $operationId) {\n      ...TimelineEventFields\n    }\n  }\n": types.TimelineEventAddedDocument,
    "\n  mutation CreateCustomTimelineEvent(\n    $operationId: ID!\n    $input: CreateCustomTimelineEventInput!\n  ) {\n    createCustomTimelineEvent(operationId: $operationId, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n": types.CreateCustomTimelineEventDocument,
    "\n  mutation UpdateCustomTimelineEvent(\n    $id: ID!\n    $input: UpdateCustomTimelineEventInput!\n  ) {\n    updateCustomTimelineEvent(id: $id, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n": types.UpdateCustomTimelineEventDocument,
    "\n  mutation DeleteCustomTimelineEvent($id: ID!) {\n    deleteCustomTimelineEvent(id: $id)\n  }\n": types.DeleteCustomTimelineEventDocument,
    "\n  fragment UserFields on User {\n    id\n    username\n    roles\n    active\n    authSource\n    createdAt\n    updatedAt\n  }\n": types.UserFieldsFragmentDoc,
    "\n  query Me {\n    me {\n      ...UserFields\n      hiddenIdentities\n      skillDownloadedVersion\n      skillDownloadedAt\n      skillUpdateSnoozedVersion\n      completedGuides\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": types.MeDocument,
    "\n  mutation CompleteGuide($guide: String!) {\n    completeGuide(guide: $guide) {\n      id\n      completedGuides\n    }\n  }\n": types.CompleteGuideDocument,
    "\n  mutation RecordIconUse($name: String!) {\n    recordIconUse(name: $name) {\n      id\n      frequentIcons\n    }\n  }\n": types.RecordIconUseDocument,
    "\n  mutation TouchRecentOperation($operationId: ID!) {\n    touchRecentOperation(operationId: $operationId) {\n      id\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": types.TouchRecentOperationDocument,
    "\n  mutation ImportLocalPreferences($input: ImportLocalPreferencesInput!) {\n    importLocalPreferences(input: $input) {\n      id\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n": types.ImportLocalPreferencesDocument,
    "\n  query User($id: ID!) {\n    user(id: $id) {\n      ...UserFields\n    }\n  }\n": types.UserDocument,
    "\n  query Users(\n    $search: String\n    $sortBy: UserSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    users(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...UserFields\n          apiKey {\n            ...APIKeyFields\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.UsersDocument,
    "\n  mutation CreateUser($input: CreateUserInput!) {\n    createUser(input: $input) {\n      ...UserFields\n    }\n  }\n": types.CreateUserDocument,
    "\n  mutation UpdateUser($id: ID!, $input: UpdateUserInput!) {\n    updateUser(id: $id, input: $input) {\n      ...UserFields\n    }\n  }\n": types.UpdateUserDocument,
    "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n": types.DeleteUserDocument,
    "\n  mutation SetHiddenIdentities($names: [String!]!) {\n    setHiddenIdentities(names: $names) {\n      id\n      hiddenIdentities\n    }\n  }\n": types.SetHiddenIdentitiesDocument,
    "\n  subscription UserChanged {\n    userChanged {\n      action\n      userId\n      username\n      user {\n        ...UserFields\n      }\n    }\n  }\n": types.UserChangedDocument,
    "\n  fragment VPNTunnelFields on VPNTunnel {\n    id\n    operationId\n    operationName\n    routes\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    clients\n    open\n    streams\n    stopsAt\n  }\n": types.VpnTunnelFieldsFragmentDoc,
    "\n  query VPNTunnels($operationId: ID, $search: String, $first: Int, $after: String) {\n    vpnTunnels(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...VPNTunnelFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n": types.VpnTunnelsDocument,
    "\n  subscription VPNTunnelChanged($operationId: ID) {\n    vpnTunnelChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      tunnel {\n        ...VPNTunnelFields\n      }\n    }\n  }\n": types.VpnTunnelChangedDocument,
    "\n  fragment WikiDocumentTreeFields on WikiDocument {\n    id\n    # operationId is required so per-parent cache writes (revealPath,\n    # ensureWikiTree) can key on the row's *actual* operation rather than\n    # trusting whichever operationId the caller had in scope at fetch time.\n    # Without it, opening a /wiki/<operationDocId> URL while the Public tab\n    # is active silently pollutes the Public children cache with operation\n    # rows — sidebar then renders the wrong tree under Public.\n    operationId\n    parentDocumentId\n    title\n    emoji\n    icon\n    color\n    sortOrder\n    childCount\n    hasContent\n    kind\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    lastUpdatedAt\n    updatedAt\n  }\n": types.WikiDocumentTreeFieldsFragmentDoc,
    "\n  fragment WikiDocumentLiteFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    isTemplate\n    deletedAt\n  }\n": types.WikiDocumentLiteFieldsFragmentDoc,
    "\n  fragment WikiDocumentBacklinkFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    updatedAt\n    ancestors { id title emoji icon color kind isDeleted }\n  }\n": types.WikiDocumentBacklinkFieldsFragmentDoc,
    "\n  fragment WikiDocumentFields on WikiDocument {\n    id\n    operationId\n    parentDocumentId\n    ancestors { id title emoji icon color kind isDeleted }\n    title\n    kind\n    content\n    emoji\n    color\n    icon\n    sortOrder\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    createdBy { id username }\n    lastUpdatedBy { id username }\n    lastUpdatedAt\n    lastBackupAt\n    createdAt\n    updatedAt\n  }\n": types.WikiDocumentFieldsFragmentDoc,
    "\n  fragment WikiDocumentBackupListFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    trigger\n    description\n    contentLength\n    createdBy { id username }\n    createdAt\n  }\n": types.WikiDocumentBackupListFieldsFragmentDoc,
    "\n  fragment WikiDocumentBackupDetailFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    kind\n    content\n    contentLength\n    trigger\n    description\n    createdBy { id username }\n    createdAt\n  }\n": types.WikiDocumentBackupDetailFieldsFragmentDoc,
    "\n  fragment WikiDocumentVisitListFields on WikiDocumentVisit {\n    id\n    visitedAt\n    document {\n      id\n      title\n      emoji\n      icon\n      color\n      kind\n      ancestors { id title emoji icon color kind isDeleted }\n    }\n  }\n": types.WikiDocumentVisitListFieldsFragmentDoc,
    "\n  query WikiDocumentTree($operationId: ID!) {\n    wikiDocumentTree(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": types.WikiDocumentTreeDocument,
    "\n  query WikiTemplates($operationId: ID!) {\n    wikiTemplates(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": types.WikiTemplatesDocument,
    "\n  query WikiDocumentMarkdown($id: ID!) {\n    wikiDocumentMarkdown(id: $id)\n  }\n": types.WikiDocumentMarkdownDocument,
    "\n  query WikiDrawingScene($id: ID!) {\n    wikiDrawingScene(id: $id)\n  }\n": types.WikiDrawingSceneDocument,
    "\n  query WikiDocumentChildren($operationId: ID!, $parentDocumentId: ID) {\n    wikiDocumentChildren(\n      operationId: $operationId\n      parentDocumentId: $parentDocumentId\n    ) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": types.WikiDocumentChildrenDocument,
    "\n  query WikiDocumentTreeRevealPath($documentId: ID!) {\n    wikiDocumentTreeRevealPath(documentId: $documentId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n": types.WikiDocumentTreeRevealPathDocument,
    "\n  query WikiDocumentDescendantIds($documentId: ID!) {\n    wikiDocumentDescendantIds(documentId: $documentId)\n  }\n": types.WikiDocumentDescendantIdsDocument,
    "\n  query WikiDocumentTrashCount($operationId: ID!) {\n    wikiDocumentTrashCount(operationId: $operationId)\n  }\n": types.WikiDocumentTrashCountDocument,
    "\n  query WikiDocument($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentFields\n    }\n  }\n": types.WikiDocumentDocument,
    "\n  query WikiRecentDocuments(\n    $operationId: ID!\n    $sortBy: WikiDocumentSortField\n    $first: Int\n    $after: String\n  ) {\n    wikiDocuments(\n      operationId: $operationId\n      sortBy: $sortBy\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdAt\n          updatedAt\n          lastUpdatedAt\n          createdBy { id username }\n          lastUpdatedBy { id username }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": types.WikiRecentDocumentsDocument,
    "\n  query WikiSearch(\n    $operationId: ID!\n    $scope: ID\n    $query: String!\n    $first: Int\n    $after: String\n  ) {\n    wikiSearch(\n      operationId: $operationId\n      scope: $scope\n      query: $query\n      first: $first\n      after: $after\n    ) {\n      hits: nodes {\n        document {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdBy { id username }\n        }\n        snippet\n        matchRanges { start end }\n        score\n      }\n      total: totalCount\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n": types.WikiSearchDocument,
    "\n  query WikiDocumentLite($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n    }\n  }\n": types.WikiDocumentLiteDocument,
    "\n  query WikiDocumentPreview($id: ID!, $excerptLength: Int) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n      excerpt(maxLength: $excerptLength)\n      hasContent\n      kind\n      childCount\n      updatedAt\n      ancestors {\n        id\n        title\n        emoji\n        icon\n        color\n        isDeleted\n      }\n    }\n  }\n": types.WikiDocumentPreviewDocument,
    "\n  query WikiDocumentBacklinks($documentId: ID!) {\n    wikiDocumentBacklinks(documentId: $documentId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n": types.WikiDocumentBacklinksDocument,
    "\n  query WikiDocumentTrash($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentTrash(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          deletedAt\n          deletedBy { id username }\n          createdAt\n          ancestors { id title emoji icon color kind isDeleted }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": types.WikiDocumentTrashDocument,
    "\n  query WikiDocumentBackups($documentId: ID!, $first: Int, $after: String) {\n    wikiDocumentBackups(documentId: $documentId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentBackupListFields\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n": types.WikiDocumentBackupsDocument,
    "\n  query WikiDocumentBackupDetail($id: ID!) {\n    wikiDocumentBackup(id: $id) {\n      ...WikiDocumentBackupDetailFields\n    }\n  }\n": types.WikiDocumentBackupDetailDocument,
    "\n  query WikiDocumentPresence($documentId: ID!) {\n    wikiDocumentPresence(documentId: $documentId) {\n      documentId\n      activeEditors { userId username connectedAt }\n    }\n  }\n": types.WikiDocumentPresenceDocument,
    "\n  query WikiDocumentHistory($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentHistory(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentVisitListFields\n        }\n      }\n      totalCount\n    }\n  }\n": types.WikiDocumentHistoryDocument,
    "\n  mutation CreateWikiDocument($operationId: ID!, $input: CreateWikiDocumentInput!) {\n    createWikiDocument(operationId: $operationId, input: $input) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      createdBy { id username }\n      createdAt updatedAt\n    }\n  }\n": types.CreateWikiDocumentDocument,
    "\n  mutation UpdateWikiDocument($id: ID!, $input: UpdateWikiDocumentInput!) {\n    updateWikiDocument(id: $id, input: $input) {\n      id title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      updatedAt\n    }\n  }\n": types.UpdateWikiDocumentDocument,
    "\n  mutation ReorderWikiDocumentSiblings($input: ReorderWikiDocumentSiblingsInput!) {\n    reorderWikiDocumentSiblings(input: $input) {\n      id sortOrder parentDocumentId updatedAt\n    }\n  }\n": types.ReorderWikiDocumentSiblingsDocument,
    "\n  mutation DeleteWikiDocument($id: ID!) {\n    deleteWikiDocument(id: $id)\n  }\n": types.DeleteWikiDocumentDocument,
    "\n  mutation DuplicateWikiDocument($id: ID!, $withChildren: Boolean) {\n    duplicateWikiDocument(id: $id, withChildren: $withChildren) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      createdAt updatedAt\n    }\n  }\n": types.DuplicateWikiDocumentDocument,
    "\n  mutation SetWikiDocumentTemplate($id: ID!, $isTemplate: Boolean!) {\n    setWikiDocumentTemplate(id: $id, isTemplate: $isTemplate) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n      isTemplate\n      updatedAt\n    }\n  }\n": types.SetWikiDocumentTemplateDocument,
    "\n  mutation InstantiateTemplate(\n    $templateId: ID!\n    $targetOperationId: ID!\n    $parentDocumentId: ID\n    $title: String\n    $emoji: String\n    $icon: String\n    $color: String\n  ) {\n    instantiateTemplate(\n      templateId: $templateId\n      targetOperationId: $targetOperationId\n      parentDocumentId: $parentDocumentId\n      title: $title\n      emoji: $emoji\n      icon: $icon\n      color: $color\n    ) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      isTemplate\n      sourceTemplateId\n      checklistTotal\n      checklistRequired\n      checklistAnswered\n      createdAt updatedAt\n    }\n  }\n": types.InstantiateTemplateDocument,
    "\n  mutation RestoreWikiDocument($id: ID!, $cascade: Boolean) {\n    restoreWikiDocument(id: $id, cascade: $cascade) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n    }\n  }\n": types.RestoreWikiDocumentDocument,
    "\n  query WikiDocumentTrashedDescendants($documentId: ID!) {\n    wikiDocumentTrashedDescendants(documentId: $documentId) {\n      id title emoji icon color kind\n    }\n  }\n": types.WikiDocumentTrashedDescendantsDocument,
    "\n  mutation PermanentlyDeleteWikiDocument($id: ID!) {\n    permanentlyDeleteWikiDocument(id: $id)\n  }\n": types.PermanentlyDeleteWikiDocumentDocument,
    "\n  mutation EmptyWikiDocumentTrash($operationId: ID!) {\n    emptyWikiDocumentTrash(operationId: $operationId)\n  }\n": types.EmptyWikiDocumentTrashDocument,
    "\n  mutation CreateWikiDocumentBackup($documentId: ID!, $description: String) {\n    createWikiDocumentBackup(documentId: $documentId, description: $description) {\n      id documentId title trigger description\n      createdBy { id username }\n      createdAt\n    }\n  }\n": types.CreateWikiDocumentBackupDocument,
    "\n  mutation RestoreWikiDocumentBackup($documentId: ID!, $backupId: ID!) {\n    restoreWikiDocumentBackup(documentId: $documentId, backupId: $backupId) {\n      id title content\n    }\n  }\n": types.RestoreWikiDocumentBackupDocument,
    "\n  mutation DeleteWikiDocumentBackup($id: ID!) {\n    deleteWikiDocumentBackup(id: $id)\n  }\n": types.DeleteWikiDocumentBackupDocument,
    "\n  mutation TrackWikiDocumentVisit($documentId: ID!) {\n    trackWikiDocumentVisit(documentId: $documentId) {\n      id\n      visitedAt\n    }\n  }\n": types.TrackWikiDocumentVisitDocument,
    "\n  subscription WikiDocumentChanged($operationId: ID!) {\n    wikiDocumentChanged(operationId: $operationId) {\n      action\n      documentId\n      operationId\n      parentDocumentId\n      previousParentDocumentId\n    }\n  }\n": types.WikiDocumentChangedDocument,
    "\n  subscription WikiDocumentPresenceChanged($operationId: ID!) {\n    wikiDocumentPresenceChanged(operationId: $operationId) {\n      documentId operationId userId username action\n    }\n  }\n": types.WikiDocumentPresenceChangedDocument,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment AgentActionFields on AgentAction {\n    id\n    agentKeyId\n    agentName\n    tool\n    write\n    outcome\n    error\n    arguments\n    durationMs\n    occurredAt\n    operation {\n      id\n      name\n    }\n  }\n"): typeof import('./graphql').AgentActionFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyAgentActions(\n    $agentKeyId: ID\n    $operationId: ID\n    $writesOnly: Boolean\n    $outcomes: [AgentActionOutcome!]\n    $first: Int\n    $after: String\n  ) {\n    myAgentActions(\n      agentKeyId: $agentKeyId\n      operationId: $operationId\n      writesOnly: $writesOnly\n      outcomes: $outcomes\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...AgentActionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MyAgentActionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyAgentActivitySummary {\n    myAgentActivitySummary {\n      agentKeyId\n      agentName\n      actions\n      operations\n      lastSeen\n    }\n  }\n"): typeof import('./graphql').MyAgentActivitySummaryDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MyAgentActionOccurred {\n    myAgentActionOccurred {\n      agentKeyId\n      agentName\n      tool\n      write\n      outcome\n      operationId\n    }\n  }\n"): typeof import('./graphql').MyAgentActionOccurredDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription AgentActivity($operationId: ID!) {\n    agentActivity(operationId: $operationId) {\n      operationId\n      agentKeyId\n      agentName\n      agentLabel\n      ownerUserId\n      tool\n      write\n      outcome\n      summary\n    }\n  }\n"): typeof import('./graphql').AgentActivityDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment AgentKeyFields on AgentKey {\n    id\n    keyId\n    name\n    enabled\n    maxRole\n    allowWrites\n    allowCommands\n    approveCommands\n    allowTunnels\n    commands\n    operationScopes {\n      id\n      name\n    }\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').AgentKeyFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyAgentKeys {\n    myAgentKeys {\n      ...AgentKeyFields\n    }\n  }\n"): typeof import('./graphql').MyAgentKeysDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateAgentKey($input: CreateAgentKeyInput!) {\n    createAgentKey(input: $input) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n"): typeof import('./graphql').CreateAgentKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RegenerateAgentKey($id: ID!) {\n    regenerateAgentKey(id: $id) {\n      agentKey {\n        ...AgentKeyFields\n      }\n      token\n    }\n  }\n"): typeof import('./graphql').RegenerateAgentKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateAgentKey($id: ID!, $input: UpdateAgentKeyInput!) {\n    updateAgentKey(id: $id, input: $input) {\n      ...AgentKeyFields\n    }\n  }\n"): typeof import('./graphql').UpdateAgentKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetAgentKeyEnabled($id: ID!, $enabled: Boolean!) {\n    setAgentKeyEnabled(id: $id, enabled: $enabled) {\n      ...AgentKeyFields\n    }\n  }\n"): typeof import('./graphql').SetAgentKeyEnabledDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteAgentKey($id: ID!) {\n    deleteAgentKey(id: $id)\n  }\n"): typeof import('./graphql').DeleteAgentKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query AgentKeyOperations($search: String, $first: Int, $after: String) {\n    operations(search: $search, first: $first, after: $after, member: true, sortBy: NAME, sortDirection: ASC) {\n      edges {\n        node {\n          id\n          name\n          members {\n            role\n            user {\n              id\n            }\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').AgentKeyOperationsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment APIKeyFields on APIKey {\n    id\n    keyId\n    enabled\n    readOnly\n    expiresAt\n    lastUsedAt\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').ApiKeyFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyAPIKey {\n    myAPIKey {\n      ...APIKeyFields\n    }\n  }\n"): typeof import('./graphql').MyApiKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateMyAPIKey($input: APIKeyInput) {\n    createMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n"): typeof import('./graphql').CreateMyApiKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RegenerateMyAPIKey($input: APIKeyInput) {\n    regenerateMyAPIKey(input: $input) {\n      apiKey {\n        ...APIKeyFields\n      }\n      token\n    }\n  }\n"): typeof import('./graphql').RegenerateMyApiKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMyAPIKeyEnabled($enabled: Boolean!) {\n    setMyAPIKeyEnabled(enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n"): typeof import('./graphql').SetMyApiKeyEnabledDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteMyAPIKey {\n    deleteMyAPIKey\n  }\n"): typeof import('./graphql').DeleteMyApiKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminSetAPIKeyEnabled($userId: ID!, $enabled: Boolean!) {\n    adminSetAPIKeyEnabled(userId: $userId, enabled: $enabled) {\n      ...APIKeyFields\n    }\n  }\n"): typeof import('./graphql').AdminSetApiKeyEnabledDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminDeleteAPIKey($userId: ID!) {\n    adminDeleteAPIKey(userId: $userId)\n  }\n"): typeof import('./graphql').AdminDeleteApiKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment BuildSchemaFields on BuildSchema {\n    version\n    crypto\n    persistedSessions\n    failover\n    maxTasks\n    compression\n    errorCodesPerBuild\n    dynamicCommands {\n      add\n      remove\n      removePrepare\n    }\n    helloHook {\n      required\n      rehello\n      timeout\n      apiScopes\n    }\n    fields {\n      ...ModuleFieldDefFields\n    }\n    metadata {\n      ...ModuleFieldDefFields\n    }\n    channels {\n      moduleName\n      num\n      versions\n      kinds {\n        kind\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    targets {\n      id\n      kind\n      label\n      description\n      format\n      platforms\n      platformFrom\n      traits\n      optionalTraits\n      inputs {\n        key\n        label\n        description\n        required\n        multiple\n        maxItems\n        allowFiles\n        requireBuildFilename\n        acceptFiles\n        maxFileSize\n        fileMetadata {\n          ...ModuleFieldDefFields\n        }\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      fields {\n        ...ModuleFieldDefFields\n      }\n      metadata {\n        ...ModuleFieldDefFields\n      }\n      channels {\n        moduleName\n        versions\n        kinds\n      }\n      hasCommandLoader\n      dynamicCommands {\n        add\n        remove\n        removePrepare\n      }\n      helloHook {\n        required\n        rehello\n        timeout\n        apiScopes\n      }\n    }\n    commands {\n      id\n      op\n      label\n      description\n      targets\n      platforms\n      default\n      required\n      legacy\n      action\n      kinds\n      composite\n      uses\n      dynamicAddTargets\n      dynamicRemoveTargets\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    factoryCommands {\n      id\n      label\n      description\n      result\n      params {\n        ...ModuleFieldDefFields\n      }\n    }\n    errorCodes {\n      code\n      label\n      description\n      fixed\n    }\n  }\n"): typeof import('./graphql').BuildSchemaFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment BuildFileFields on BuildFile {\n    id\n    operationId\n    name\n    size\n    sha256\n    mediaType\n    createdAt\n  }\n"): typeof import('./graphql').BuildFileFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment BuildRecipeFields on BuildRecipe {\n    id\n    name\n    description\n    ownerUserId\n    ownerUsername\n    createdAt\n    updatedAt\n    nodes {\n      id\n      kind\n      label\n      positionX\n      positionY\n      moduleName\n      target\n      schemaVersion\n      platform\n      values\n      askFields\n      commands\n      askCommands\n      compression\n      uniqueErrorCodes\n      commandLoader\n      maxTasks\n      failover\n      allowFiles\n      accepts {\n        formats\n        platforms\n        traits\n        excludeTraits\n        metadata\n      }\n    }\n    edges {\n      id\n      sourceNodeId\n      targetNodeId\n      targetSlot\n      position\n      fileName\n      askFileName\n    }\n  }\n"): typeof import('./graphql').BuildRecipeFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment BuildFields on Build {\n    id\n    operationId\n    persistedSession\n    description\n    moduleName\n    target\n    kind\n    platform\n    schemaVersion\n    state\n    allowNewSessions\n    pinnedInstance\n    instance\n    factoryVersion\n    recipeSnapshot {\n      recipeId\n      recipeName\n      nodes {\n        id\n        kind\n        label\n        positionX\n        positionY\n        moduleName\n        target\n        schemaVersion\n        platform\n        values\n        askFields\n        commands\n        askCommands\n        compression\n        uniqueErrorCodes\n        commandLoader\n        maxTasks\n        failover\n        allowFiles\n        accepts {\n          formats\n          platforms\n          traits\n          excludeTraits\n          metadata\n        }\n      }\n      edges {\n        id\n        sourceNodeId\n        targetNodeId\n        targetSlot\n        position\n        fileName\n        askFileName\n      }\n    }\n    inputs {\n      key\n      source\n      buildId\n      fileId\n      description\n      moduleName\n      target\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      buildDeleted\n    }\n    stages {\n      id\n      label\n      core\n      state\n      message\n      startedAt\n      finishedAt\n    }\n    artifact {\n      filename\n      size\n      sha256\n      mediaType\n      format\n      platform\n      traits\n      metadata\n      metadataFields {\n        ...ModuleFieldDefFields\n      }\n      deleted\n    }\n    sidecars {\n      key\n      filename\n      size\n      sha256\n      mediaType\n    }\n    error {\n      code\n      message\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    startedAt\n    finishedAt\n    deadline\n  }\n"): typeof import('./graphql').BuildFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query FactoryKinds {\n    factoryKinds {\n      moduleName\n      icon\n      iconLight\n      instances {\n        instance\n        version\n        dev\n        schemaVersion\n        current\n        commands\n        schema {\n          ...BuildSchemaFields\n        }\n      }\n      schema {\n        ...BuildSchemaFields\n      }\n    }\n  }\n"): typeof import('./graphql').FactoryKindsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildFiles($operationId: ID!) {\n    buildFiles(operationId: $operationId) {\n      ...BuildFileFields\n    }\n  }\n"): typeof import('./graphql').BuildFilesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Builds(\n    $operationId: ID!\n    $search: String\n    $states: [BuildState!]\n    $moduleNames: [String!]\n    $targets: [String!]\n    $platforms: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    builds(\n      operationId: $operationId\n      search: $search\n      states: $states\n      moduleNames: $moduleNames\n      targets: $targets\n      platforms: $platforms\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...BuildFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').BuildsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildCandidates($operationId: ID!, $first: Int) {\n    builds(operationId: $operationId, states: [SUCCEEDED], first: $first) {\n      nodes {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        createdAt\n        artifact {\n          filename\n          size\n          format\n          platform\n          traits\n          metadata\n          deleted\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').BuildCandidatesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Build($id: ID!) {\n    build(id: $id) {\n      ...BuildFields\n      bundledInto {\n        id\n        description\n        moduleName\n        target\n        kind\n        platform\n        state\n        format\n        filename\n        createdAt\n      }\n      values\n      commands\n      connections\n      connectionDescriptions\n      failover\n      maxTasks\n      compression\n      errorCodes {\n        exitCode\n        code\n        label\n        description\n        fixed\n      }\n      uniqueErrorCodes\n      commandLoader\n      crypto\n      envelope\n      codec\n      warnings\n      cancelledBy {\n        type\n        id\n        name\n      }\n    }\n  }\n"): typeof import('./graphql').BuildDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildLog($id: ID!, $after: Int) {\n    buildLog(id: $id, after: $after) {\n      live\n      cursor\n      more\n      trimmed\n      lines {\n        step\n        at\n        text\n        missing\n      }\n    }\n  }\n"): typeof import('./graphql').BuildLogDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildRequest($id: ID!) {\n    build(id: $id) {\n      id\n      request\n      instance\n      startedAt\n    }\n  }\n"): typeof import('./graphql').BuildRequestDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateBuild($operationId: ID!, $input: BuildInput!) {\n    createBuild(operationId: $operationId, input: $input) {\n      ...BuildFields\n    }\n  }\n"): typeof import('./graphql').CreateBuildDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CancelBuild($id: ID!) {\n    cancelBuild(id: $id) {\n      ...BuildFields\n    }\n  }\n"): typeof import('./graphql').CancelBuildDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteBuild($id: ID!) {\n    deleteBuild(id: $id)\n  }\n"): typeof import('./graphql').DeleteBuildDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteBuilds($operationId: ID!, $ids: [ID!], $matching: BuildMatchInput) {\n    deleteBuilds(operationId: $operationId, ids: $ids, matching: $matching)\n  }\n"): typeof import('./graphql').DeleteBuildsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateBuildDescription($id: ID!, $description: String!) {\n    updateBuildDescription(id: $id, description: $description) {\n      ...BuildFields\n    }\n  }\n"): typeof import('./graphql').UpdateBuildDescriptionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetBuildAllowNewSessions($id: ID!, $allow: Boolean!) {\n    setBuildAllowNewSessions(id: $id, allow: $allow) {\n      ...BuildFields\n    }\n  }\n"): typeof import('./graphql').SetBuildAllowNewSessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteBuildArtifact($id: ID!) {\n    deleteBuildArtifact(id: $id) {\n      ...BuildFields\n    }\n  }\n"): typeof import('./graphql').DeleteBuildArtifactDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription BuildChanged($operationId: ID!) {\n    buildChanged(operationId: $operationId) {\n      buildId\n      operationId\n      deleted\n    }\n  }\n"): typeof import('./graphql').BuildChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildRecipes($search: String) {\n    buildRecipes(search: $search) {\n      ...BuildRecipeFields\n    }\n  }\n"): typeof import('./graphql').BuildRecipesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildRecipe($id: ID!) {\n    buildRecipe(id: $id) {\n      ...BuildRecipeFields\n    }\n  }\n"): typeof import('./graphql').BuildRecipeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateBuildRecipe($input: BuildRecipeInput!) {\n    createBuildRecipe(input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n"): typeof import('./graphql').CreateBuildRecipeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateBuildRecipe($id: ID!, $input: BuildRecipeInput!) {\n    updateBuildRecipe(id: $id, input: $input) {\n      ...BuildRecipeFields\n    }\n  }\n"): typeof import('./graphql').UpdateBuildRecipeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteBuildRecipe($id: ID!) {\n    deleteBuildRecipe(id: $id)\n  }\n"): typeof import('./graphql').DeleteBuildRecipeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RunBuildRecipe($operationId: ID!, $input: RunBuildRecipeInput!) {\n    runBuildRecipe(operationId: $operationId, input: $input) {\n      bundleBuild {\n        ...BuildFields\n      }\n      minionBuilds {\n        ...BuildFields\n      }\n    }\n  }\n"): typeof import('./graphql').RunBuildRecipeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ChannelEndpointFields on ChannelEndpoint {\n    id\n    operationId\n    name\n    slug\n    description\n    moduleName\n    kind\n    schemaVersion\n    schemaChanged\n    values\n    problems {\n      key\n      message\n    }\n    revision\n    updatedBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').ChannelEndpointFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ChannelKinds {\n    channelKinds {\n      moduleName\n      icon\n      iconLight\n      schema {\n        version\n        kinds {\n          kind\n          fields {\n            ...ModuleFieldDefFields\n          }\n          summary\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').ChannelKindsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ChannelEndpoints(\n    $operationId: ID!\n    $search: String\n    $moduleNames: [String!]\n    $kinds: [String!]\n    $first: Int\n    $after: String\n  ) {\n    channelEndpoints(\n      operationId: $operationId\n      search: $search\n      moduleNames: $moduleNames\n      kinds: $kinds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...ChannelEndpointFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').ChannelEndpointsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ChannelEndpoint($id: ID!) {\n    channelEndpoint(id: $id) {\n      ...ChannelEndpointFields\n    }\n  }\n"): typeof import('./graphql').ChannelEndpointDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ChannelEndpointExport($id: ID!) {\n    channelEndpointExport(id: $id)\n  }\n"): typeof import('./graphql').ChannelEndpointExportDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateChannelEndpoint($operationId: ID!, $moduleName: String!, $input: ChannelEndpointInput!) {\n    createChannelEndpoint(operationId: $operationId, moduleName: $moduleName, input: $input) {\n      ...ChannelEndpointFields\n    }\n  }\n"): typeof import('./graphql').CreateChannelEndpointDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateChannelEndpoint($id: ID!, $input: ChannelEndpointInput!, $expectedRevision: Int!) {\n    updateChannelEndpoint(id: $id, input: $input, expectedRevision: $expectedRevision) {\n      ...ChannelEndpointFields\n    }\n  }\n"): typeof import('./graphql').UpdateChannelEndpointDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteChannelEndpoint($id: ID!) {\n    deleteChannelEndpoint(id: $id)\n  }\n"): typeof import('./graphql').DeleteChannelEndpointDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment CredentialCommentFields on CredentialComment {\n    id\n    text\n    createdAt\n    updatedAt\n    author {\n      id\n      username\n    }\n  }\n"): typeof import('./graphql').CredentialCommentFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment CredentialFields on Credential {\n    id\n    rev\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n    validity\n    tags\n    comments {\n      ...CredentialCommentFields\n    }\n    viewerCanModerateComments\n    createdBy {\n      id\n      username\n    }\n    backlinkCount\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').CredentialFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment CredentialFieldsWithOperation on Credential {\n    ...CredentialFields\n    operation {\n      id\n      name\n    }\n  }\n"): typeof import('./graphql').CredentialFieldsWithOperationFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment CredentialChipFields on Credential {\n    id\n    operationId\n    name\n    type\n    legacyType\n    username\n    realm\n    password\n    key\n    passphrase\n    certificate\n    privateKey\n    ticket\n    service\n    expiresAt\n    hash\n    hex\n    algorithm\n    validity\n    keys {\n      name\n      content\n    }\n    properties {\n      name\n      value\n    }\n  }\n"): typeof import('./graphql').CredentialChipFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialTypes {\n    credentialTypes {\n      type\n      label\n      description\n      fields {\n        field\n        label\n        kind\n        required\n        hint\n      }\n    }\n  }\n"): typeof import('./graphql').CredentialTypesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialChip($id: ID!) {\n    credential(id: $id) {\n      ...CredentialChipFields\n    }\n  }\n"): typeof import('./graphql').CredentialChipDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Credential($id: ID!) {\n    credential(id: $id) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').CredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Credentials(\n    $operationId: ID!\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    credentials(\n      operationId: $operationId\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').CredentialsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialUsage($id: ID!) {\n    credential(id: $id) {\n      id\n      usage {\n        targets {\n          id\n          name\n          moduleName\n          kind\n          buildId\n          accept\n          login {\n            accepted\n            at\n          }\n        }\n        endpoints {\n          id\n          name\n          moduleName\n          kind\n          accept\n        }\n        builds\n        tasks\n      }\n    }\n  }\n"): typeof import('./graphql').CredentialUsageDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialTags($operationId: ID!) {\n    credentialTags(operationId: $operationId)\n  }\n"): typeof import('./graphql').CredentialTagsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialSourceHashes($id: ID!) {\n    credential(id: $id) {\n      id\n      sourceHashes {\n        id\n        value\n        status\n      }\n    }\n  }\n"): typeof import('./graphql').CredentialSourceHashesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query CredentialBacklinks($credentialId: ID!) {\n    wikiDocumentsReferencingCredential(credentialId: $credentialId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n"): typeof import('./graphql').CredentialBacklinksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyCredentials(\n    $operationIds: [ID!]\n    $search: String\n    $searchFields: [CredentialSearchField!]\n    $type: CredentialType\n    $types: [CredentialType!]\n    $tags: [String!]\n    $validity: [CredentialValidity!]\n    $sortBy: CredentialSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    myCredentials(\n      operationIds: $operationIds\n      search: $search\n      searchFields: $searchFields\n      type: $type\n      types: $types\n      tags: $tags\n      validity: $validity\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...CredentialFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MyCredentialsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyCredentialTags($operationIds: [ID!]) {\n    myCredentialTags(operationIds: $operationIds)\n  }\n"): typeof import('./graphql').MyCredentialTagsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateCredential($operationId: ID!, $input: CreateCredentialInput!) {\n    createCredential(operationId: $operationId, input: $input) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').CreateCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateCredential($id: ID!, $input: UpdateCredentialInput!) {\n    updateCredential(id: $id, input: $input) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').UpdateCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteCredential($id: ID!) {\n    deleteCredential(id: $id)\n  }\n"): typeof import('./graphql').DeleteCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddCredentialComment($credentialId: ID!, $text: String!) {\n    addCredentialComment(credentialId: $credentialId, text: $text) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').AddCredentialCommentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateCredentialComment(\n    $credentialId: ID!\n    $commentId: ID!\n    $text: String!\n  ) {\n    updateCredentialComment(\n      credentialId: $credentialId\n      commentId: $commentId\n      text: $text\n    ) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').UpdateCredentialCommentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteCredentialComment($credentialId: ID!, $commentId: ID!) {\n    deleteCredentialComment(credentialId: $credentialId, commentId: $commentId) {\n      ...CredentialFields\n    }\n  }\n"): typeof import('./graphql').DeleteCredentialCommentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription CredentialChanged($operationId: ID!) {\n    credentialChanged(operationId: $operationId) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFields\n      }\n    }\n  }\n"): typeof import('./graphql').CredentialChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MyCredentialChanged($operationIds: [ID!]) {\n    myCredentialChanged(operationIds: $operationIds) {\n      action\n      credentialId\n      operationId\n      credential {\n        ...CredentialFieldsWithOperation\n      }\n    }\n  }\n"): typeof import('./graphql').MyCredentialChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment FsTaskRefFields on FsTaskRef {\n    taskId\n    sessionId\n    number\n    user\n  }\n"): typeof import('./graphql').FsTaskRefFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment FsEntryFields on FsEntry {\n    path\n    name\n    parent\n    sep\n    type\n    size\n    modified\n    mode\n    owner\n    group\n    target\n    hidden\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n    downloaded {\n      taskId\n      fileId\n      size\n      sha256\n      stream\n      at\n    }\n    streamed {\n      taskId\n      size\n      sha256\n      at\n    }\n    uploaded {\n      taskId\n      size\n      sha256\n      stream\n      by\n      at\n    }\n    volume {\n      kind\n      device\n      label\n      fs\n      size\n      free\n      readOnly\n      noMedia\n      seenAt\n      seenBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n"): typeof import('./graphql').FsEntryFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query FileBrowser($sessionId: ID!) {\n    fileBrowser(sessionId: $sessionId) {\n      key\n      networkHosts\n      sessions {\n        id\n        number\n        host\n        user\n        state\n        lastSeenAt\n      }\n      shareCredentials {\n        path\n        credentialId\n        credentialName\n      }\n    }\n  }\n"): typeof import('./graphql').FileBrowserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetFileBrowserShareCredential($sessionId: ID!, $path: String!, $credentialId: ID) {\n    setFileBrowserShareCredential(sessionId: $sessionId, path: $path, credentialId: $credentialId) {\n      path\n      credentialId\n      credentialName\n    }\n  }\n"): typeof import('./graphql').SetFileBrowserShareCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteFileBrowserTree($sessionId: ID!, $path: String!, $reason: String!) {\n    deleteFileBrowserTree(sessionId: $sessionId, path: $path, reason: $reason) {\n      deletedEntries\n      deletedFiles\n    }\n  }\n"): typeof import('./graphql').DeleteFileBrowserTreeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query FileBrowserEntries(\n    $sessionId: ID!\n    $path: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n    $foldersOnly: Boolean\n  ) {\n    fileBrowserEntries(\n      sessionId: $sessionId\n      path: $path\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n      foldersOnly: $foldersOnly\n    ) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n      folder {\n        ...FsEntryFields\n      }\n    }\n  }\n"): typeof import('./graphql').FileBrowserEntriesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query FileBrowserSearch($sessionId: ID!, $query: String!, $host: String, $after: String, $first: Int, $showDeleted: Boolean) {\n    fileBrowserSearch(sessionId: $sessionId, query: $query, host: $host, after: $after, first: $first, showDeleted: $showDeleted) {\n      entries: nodes {\n        ...FsEntryFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n"): typeof import('./graphql').FileBrowserSearchDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription FileBrowserChanged($sessionId: ID!) {\n    fileBrowserChanged(sessionId: $sessionId) {\n      folder\n    }\n  }\n"): typeof import('./graphql').FileBrowserChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTask($id: ID!) {\n    minionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').MinionTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PublishOperatorFocus($input: OperatorFocusInput!) {\n    publishOperatorFocus(input: $input)\n  }\n"): typeof import('./graphql').PublishOperatorFocusDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyOperatorFocus {\n    myOperatorFocus {\n      route\n      operationId\n      wikiOperationId\n      wikiDocumentId\n      machineId\n      credentialId\n      hashId\n      taskId\n      findingsTab\n      topologyLens\n      topologyFocusedNodeId\n      topologyFocusedEdgeId\n      searchSummary\n      updatedAt\n    }\n  }\n"): typeof import('./graphql').MyOperatorFocusDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment HashFields on Hash {\n    id\n    rev\n    operationId\n    value\n    status\n    comment\n    tags\n    credentialId\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').HashFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment HashFieldsWithCredential on Hash {\n    ...HashFields\n    credential {\n      id\n      name\n      type\n      username\n    }\n  }\n"): typeof import('./graphql').HashFieldsWithCredentialFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment HashFieldsWithOperation on Hash {\n    ...HashFields\n    operation {\n      id\n      name\n    }\n  }\n"): typeof import('./graphql').HashFieldsWithOperationFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment HashChipFields on Hash {\n    id\n    operationId\n    value\n    status\n    credentialId\n  }\n"): typeof import('./graphql').HashChipFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query HashChip($id: ID!) {\n    hash(id: $id) {\n      ...HashChipFields\n    }\n  }\n"): typeof import('./graphql').HashChipDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Hash($id: ID!) {\n    hash(id: $id) {\n      ...HashFieldsWithCredential\n    }\n  }\n"): typeof import('./graphql').HashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Hashes(\n    $operationId: ID!\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    hashes(\n      operationId: $operationId\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').HashesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query HashTags($operationId: ID!) {\n    hashTags(operationId: $operationId)\n  }\n"): typeof import('./graphql').HashTagsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query HashBacklinks($hashId: ID!) {\n    wikiDocumentsReferencingHash(hashId: $hashId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n"): typeof import('./graphql').HashBacklinksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyHashes(\n    $operationIds: [ID!]\n    $search: String\n    $statuses: [HashStatus!]\n    $tags: [String!]\n    $hasCredential: Boolean\n    $first: Int\n    $after: String\n  ) {\n    myHashes(\n      operationIds: $operationIds\n      search: $search\n      statuses: $statuses\n      tags: $tags\n      hasCredential: $hasCredential\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...HashFieldsWithOperation\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MyHashesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyHashTags($operationIds: [ID!]) {\n    myHashTags(operationIds: $operationIds)\n  }\n"): typeof import('./graphql').MyHashTagsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateHash($operationId: ID!, $input: CreateHashInput!) {\n    createHash(operationId: $operationId, input: $input) {\n      ...HashFields\n    }\n  }\n"): typeof import('./graphql').CreateHashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateHash($id: ID!, $input: UpdateHashInput!) {\n    updateHash(id: $id, input: $input) {\n      ...HashFields\n    }\n  }\n"): typeof import('./graphql').UpdateHashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteHash($id: ID!) {\n    deleteHash(id: $id)\n  }\n"): typeof import('./graphql').DeleteHashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BulkImportHashes($operationId: ID!, $input: BulkImportHashesInput!) {\n    bulkImportHashes(operationId: $operationId, input: $input) {\n      added\n      skipped\n      hashes {\n        ...HashFields\n      }\n    }\n  }\n"): typeof import('./graphql').BulkImportHashesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation MarkHashCracked($id: ID!, $input: MarkHashCrackedInput!) {\n    markHashCracked(id: $id, input: $input) {\n      ...HashFieldsWithCredential\n    }\n  }\n"): typeof import('./graphql').MarkHashCrackedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription HashChanged($operationId: ID!) {\n    hashChanged(operationId: $operationId) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFields\n      }\n    }\n  }\n"): typeof import('./graphql').HashChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MyHashChanged($operationIds: [ID!]) {\n    myHashChanged(operationIds: $operationIds) {\n      action\n      hashId\n      operationId\n      hash {\n        ...HashFieldsWithOperation\n      }\n    }\n  }\n"): typeof import('./graphql').MyHashChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MachineFields on Machine {\n    id\n    rev\n    operationId\n    machineKey\n    hostname\n    description\n    os\n    emoji\n    icon\n    color\n    interfaces {\n      name\n      mac\n      addresses\n    }\n    routes {\n      destination\n      gateway\n      interface\n    }\n    logins {\n      user\n      from\n      tty\n      lastSeen\n      count\n    }\n    createdBy {\n      id\n      username\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').MachineFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Machines(\n    $operationId: ID!\n    $search: String\n    $sortBy: MachineSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    machines(\n      operationId: $operationId\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MachineFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MachinesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Machine($id: ID!) {\n    machine(id: $id) {\n      ...MachineFields\n    }\n  }\n"): typeof import('./graphql').MachineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SessionMachine($sessionId: ID!) {\n    sessionMachine(sessionId: $sessionId) {\n      ...MachineFields\n    }\n  }\n"): typeof import('./graphql').SessionMachineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MachineSessions($machineId: ID!) {\n    machineSessions(machineId: $machineId) {\n      id\n      number\n      host\n      user\n      state\n      connected\n      archived\n      connKind\n      lateAt\n      lostAt\n      lastSeenAt\n    }\n  }\n"): typeof import('./graphql').MachineSessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateMachine($operationId: ID!, $input: CreateMachineInput!) {\n    createMachine(operationId: $operationId, input: $input) {\n      ...MachineFields\n    }\n  }\n"): typeof import('./graphql').CreateMachineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateMachine($id: ID!, $input: UpdateMachineInput!) {\n    updateMachine(id: $id, input: $input) {\n      ...MachineFields\n    }\n  }\n"): typeof import('./graphql').UpdateMachineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteMachine($id: ID!) {\n    deleteMachine(id: $id)\n  }\n"): typeof import('./graphql').DeleteMachineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MachineChanged($operationId: ID!) {\n    machineChanged(operationId: $operationId) {\n      action\n      machineId\n      machine {\n        ...MachineFields\n      }\n    }\n  }\n"): typeof import('./graphql').MachineChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ParseMachineImport($text: String!) {\n    parseMachineImport(text: $text) {\n      command\n      commandError\n      hostname\n      errorCount\n      usedCount\n      skippedCount\n      lines {\n        raw\n        error\n        segments {\n          text\n          role\n        }\n      }\n      interfaces {\n        name\n        mac\n        addresses\n      }\n      routes {\n        destination\n        gateway\n        interface\n      }\n      logins {\n        user\n        from\n        tty\n        lastSeen\n        count\n      }\n    }\n  }\n"): typeof import('./graphql').ParseMachineImportDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionListenerFields on MinionListener {\n    id\n    operationId\n    operationName\n    bind\n    listen\n    bound\n    udp\n    front\n    to\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n"): typeof import('./graphql').MinionListenerFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionListeners($operationId: ID, $search: String, $first: Int, $after: String) {\n    minionListeners(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...MinionListenerFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MinionListenersDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MinionListenerChanged($operationId: ID) {\n    minionListenerChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      listener {\n        ...MinionListenerFields\n      }\n    }\n  }\n"): typeof import('./graphql').MinionListenerChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionSessionFields on MinionSession {\n    id\n    rev\n    state\n    archived\n    folderId\n    mark {\n      color\n      icon\n      emoji\n    }\n    number\n    operationId\n    buildId\n    buildDescription\n    description\n    moduleName\n    target\n    platform\n    commandLoader\n    commandsChangedAt\n    staged\n    pid\n    os\n    arch\n    host\n    user\n    domain\n    proc\n    machineId\n    integrity\n    acting {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    addrs\n    address\n    addressPicked\n    outputEncoding\n    sleepInterval\n    sleepJitter\n    lateAt\n    lostAt\n    persisted\n    restartCount\n    restarts {\n      at\n      pid\n      host\n      buildId\n    }\n    peerAddress\n    peers {\n      address\n      firstSeen\n      lastSeen\n      count\n    }\n    via {\n      sessionId\n      number\n      taskId\n    }\n    viaSince\n    version\n    roundtripTime\n    x\n    createdAt\n    lastSeenAt\n    connected\n    codecDownSince\n    conn\n    connKind\n    connCount\n    connectionsChangedAt\n    connChanges {\n      at\n      from\n      to\n      reason\n    }\n    maxTasks\n    maxTasksSettable\n    maxTasksPending\n    maxTasksNotTaken\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    awaitingApproval\n    feedbackAt\n    feedbackReadAt\n    feedbackIgnoresAt\n  }\n"): typeof import('./graphql').MinionSessionFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionFeedbackFields on MinionFeedback {\n    id\n    level\n    msg\n    code\n    taskId\n    at\n    count\n    receivedAt\n    unread\n    ignored\n    fromCore\n  }\n"): typeof import('./graphql').MinionFeedbackFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionFeedback($sessionId: ID!, $level: MinionFeedbackLevel, $search: String, $after: String, $first: Int) {\n    minionFeedback(sessionId: $sessionId, level: $level, search: $search, after: $after, first: $first) {\n      entries: nodes {\n        ...MinionFeedbackFields\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MinionFeedbackDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionIdentities($sessionId: ID!, $after: String, $first: Int) {\n    minionIdentities(sessionId: $sessionId, after: $after, first: $first) {\n      entries: nodes {\n        id\n        at\n        scope\n        user\n        domain\n        integrity\n        how\n        credentialId\n        taskId\n      }\n      pageInfo {\n        endCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MinionIdentitiesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionTimeline($sessionId: ID!, $from: DateTime, $to: DateTime) {\n    minionSessionTimeline(sessionId: $sessionId, from: $from, to: $to) {\n      sessionId\n      sessionCreatedAt\n      sessionClosedAt\n      serverNow\n      spans {\n        id\n        lane\n        kind\n        point\n        startedAt\n        endedAt\n        taskId\n        intervalMs\n        jitter\n        pid\n        host\n        buildId\n        reason\n        connPlace\n        fromPlace\n        channel\n        connKind\n        via {\n          sessionId\n          number\n          taskId\n        }\n        command\n        port\n        bind\n        bound\n        target\n        routes\n        udp\n        tls\n        openedByName\n        streams\n        up\n        down\n        serves\n        downstream {\n          sessionId\n          number\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionTimelineDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation MarkMinionFeedbackRead($id: ID!) {\n    markMinionFeedbackRead(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').MarkMinionFeedbackReadDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionFeedbackIgnores($id: ID!) {\n    minionSession(id: $id) {\n      id\n      feedbackIgnores {\n        id\n        code\n        msg\n        by\n        byName\n        at\n      }\n    }\n  }\n"): typeof import('./graphql').MinionFeedbackIgnoresDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionFeedbackIgnored($id: ID!, $ignored: Boolean!) {\n    setMinionFeedbackIgnored(id: $id, ignored: $ignored) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionFeedbackIgnoredDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RemoveMinionFeedbackIgnore($sessionId: ID!, $ruleId: ID!) {\n    removeMinionFeedbackIgnore(sessionId: $sessionId, ruleId: $ruleId) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').RemoveMinionFeedbackIgnoreDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessions(\n    $operationId: ID!\n    $archived: Boolean\n    $folderId: ID\n    $search: String\n    $filters: [MinionSessionFilterInput!]\n    $sortBy: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionSessions(\n      operationId: $operationId\n      archived: $archived\n      folderId: $folderId\n      search: $search\n      filters: $filters\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionSessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MinionSessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MinionSessionChanged($operationId: ID!) {\n    minionSessionChanged(operationId: $operationId) {\n      action\n      sessionId\n      operationId\n      session {\n        ...MinionSessionFields\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionValues($operationId: ID!, $column: String!) {\n    minionSessionValues(operationId: $operationId, column: $column)\n  }\n"): typeof import('./graphql').MinionSessionValuesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionSessionsLayoutFields on MinionSessionsLayout {\n    columns\n    sort {\n      column\n      direction\n    }\n    filters {\n      column\n      op\n      text\n      values\n      min\n      max\n      seconds\n      from\n      to\n    }\n    split\n    consoleSplit\n    filesSplit\n    paneTextSize\n    promptFx\n    widths {\n      column\n      px\n    }\n    paneParked\n    folders {\n      operationId\n      folderId\n    }\n  }\n"): typeof import('./graphql').MinionSessionsLayoutFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionsLayout {\n    minionSessionsLayout {\n      ...MinionSessionsLayoutFields\n    }\n  }\n"): typeof import('./graphql').MinionSessionsLayoutDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionsLayout($layout: MinionSessionsLayoutInput) {\n    setMinionSessionsLayout(layout: $layout) {\n      ...MinionSessionsLayoutFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionsLayoutDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionAddress($id: ID!, $address: String) {\n    setMinionSessionAddress(id: $id, address: $address) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionAddressDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionOutputEncoding($id: ID!, $encoding: String) {\n    setMinionSessionOutputEncoding(id: $id, encoding: $encoding) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionOutputEncodingDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionMaxTasks($id: ID!, $max: Int!) {\n    setMinionSessionMaxTasks(id: $id, max: $max) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionMaxTasksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionRunningTasks($id: ID!) {\n    minionSession(id: $id) {\n      id\n      runningTasks\n      runningTunnels\n    }\n  }\n"): typeof import('./graphql').MinionSessionRunningTasksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSession($id: ID!) {\n    minionSession(id: $id) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').MinionSessionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionConnections($id: ID!) {\n    minionSession(id: $id) {\n      id\n      connections {\n        place\n        moduleName\n        kind\n        params\n        values\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionConnectionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionArchived($id: ID!, $archived: Boolean!) {\n    setMinionSessionArchived(id: $id, archived: $archived) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionArchivedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionsArchived(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $archived: Boolean!\n  ) {\n    setMinionSessionsArchived(operationId: $operationId, ids: $ids, matching: $matching, archived: $archived)\n  }\n"): typeof import('./graphql').SetMinionSessionsArchivedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionDescription($id: ID!, $description: String!) {\n    setMinionSessionDescription(id: $id, description: $description) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionDescriptionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionMark($id: ID!, $mark: MinionSessionMarkInput) {\n    setMinionSessionMark(id: $id, mark: $mark) {\n      ...MinionSessionFields\n    }\n  }\n"): typeof import('./graphql').SetMinionSessionMarkDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionsMark(\n    $operationId: ID!\n    $ids: [ID!]\n    $matching: MinionSessionMatchInput\n    $mark: MinionSessionMarkInput\n  ) {\n    setMinionSessionsMark(operationId: $operationId, ids: $ids, matching: $matching, mark: $mark)\n  }\n"): typeof import('./graphql').SetMinionSessionsMarkDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionSessionFolderFields on MinionSessionFolder {\n    id\n    operationId\n    name\n    icon\n    emoji\n    color\n    order\n    sessions\n  }\n"): typeof import('./graphql').MinionSessionFolderFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionFolders($operationId: ID!) {\n    minionSessionFolders(operationId: $operationId) {\n      ...MinionSessionFolderFields\n    }\n  }\n"): typeof import('./graphql').MinionSessionFoldersDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateMinionSessionFolder($operationId: ID!, $input: MinionSessionFolderInput!) {\n    createMinionSessionFolder(operationId: $operationId, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n"): typeof import('./graphql').CreateMinionSessionFolderDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateMinionSessionFolder($id: ID!, $input: MinionSessionFolderInput!) {\n    updateMinionSessionFolder(id: $id, input: $input) {\n      ...MinionSessionFolderFields\n    }\n  }\n"): typeof import('./graphql').UpdateMinionSessionFolderDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation MoveMinionSessionFolder($id: ID!, $before: ID) {\n    moveMinionSessionFolder(id: $id, before: $before) {\n      ...MinionSessionFolderFields\n    }\n  }\n"): typeof import('./graphql').MoveMinionSessionFolderDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteMinionSessionFolder($id: ID!) {\n    deleteMinionSessionFolder(id: $id)\n  }\n"): typeof import('./graphql').DeleteMinionSessionFolderDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionSessionsFolder($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $folderId: ID) {\n    setMinionSessionsFolder(operationId: $operationId, ids: $ids, matching: $matching, folderId: $folderId)\n  }\n"): typeof import('./graphql').SetMinionSessionsFolderDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionCount($operationId: ID!) {\n    minionSessionCount(operationId: $operationId)\n  }\n"): typeof import('./graphql').MinionSessionCountDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionTargetFields on MinionTarget {\n    id\n    operationId\n    buildId\n    buildDescription\n    conn\n    connName\n    moduleName\n    kind\n    values\n    name\n    retries\n    policy\n    state\n    stateDetail\n    stateAt\n    problems {\n      key\n      message\n    }\n    sessionId\n    session {\n      id\n      number\n    }\n    delegateId\n    delegate {\n      id\n      number\n      host\n      user\n    }\n    failures\n    unreachableSince\n    nextCallAt\n    lastCallAt\n    lastOkAt\n    calls\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').MinionTargetFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTargets(\n    $operationId: ID!\n    $search: String\n    $buildId: ID\n    $states: [String!]\n    $first: Int\n    $after: String\n  ) {\n    minionTargets(\n      operationId: $operationId\n      search: $search\n      buildId: $buildId\n      states: $states\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...MinionTargetFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MinionTargetsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query BuildBindConnections($id: ID!) {\n    build(id: $id) {\n      id\n      bindConnections {\n        place\n        name\n        moduleName\n        kind\n        version\n        delegatedOnly\n        agentless\n        problem\n        fields {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').BuildBindConnectionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddMinionTarget($buildId: ID!, $conn: Int!, $input: MinionTargetInput!, $sessionId: ID) {\n    addMinionTarget(buildId: $buildId, conn: $conn, input: $input, sessionId: $sessionId) {\n      ...MinionTargetFields\n    }\n  }\n"): typeof import('./graphql').AddMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateMinionTarget($id: ID!, $input: MinionTargetInput!) {\n    updateMinionTarget(id: $id, input: $input) {\n      ...MinionTargetFields\n    }\n  }\n"): typeof import('./graphql').UpdateMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CheckMinionTarget($id: ID!) {\n    checkMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n"): typeof import('./graphql').CheckMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ConnectMinionTarget($id: ID!) {\n    connectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n"): typeof import('./graphql').ConnectMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DisconnectMinionTarget($id: ID!) {\n    disconnectMinionTarget(id: $id) {\n      ...MinionTargetFields\n    }\n  }\n"): typeof import('./graphql').DisconnectMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RemoveMinionTarget($id: ID!) {\n    removeMinionTarget(id: $id)\n  }\n"): typeof import('./graphql').RemoveMinionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MinionTargetChanged($operationId: ID!) {\n    minionTargetChanged(operationId: $operationId) {\n      action\n      targetId\n      operationId\n    }\n  }\n"): typeof import('./graphql').MinionTargetChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DelegateSessions($operationId: ID!, $delegatesFor: MinionDelegatesForInput!, $search: String, $first: Int, $after: String) {\n    minionSessions(operationId: $operationId, delegatesFor: $delegatesFor, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          number\n          host\n          user\n          moduleName\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').DelegateSessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionTarget($id: ID!) {\n    minionSession(id: $id) {\n      id\n      operationId\n      connKind\n      bindTarget {\n        ...MinionTargetFields\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionTargetDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionFileFields on MinionFile {\n    id\n    name\n    kind\n    size\n    received\n    sha256\n    state\n    err\n    contentType\n    doneAt\n    width\n    height\n    display\n    thumb\n    createdAt\n    deletedAt\n    deletedBy\n    deletedByName\n    deletedReason\n  }\n"): typeof import('./graphql').MinionFileFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment MinionTaskFields on MinionTask {\n    id\n    rev\n    sessionId\n    operationId\n    command\n    args\n    issuedBy\n    issuedByName\n    issuedByAgent\n    importantAt\n    importantBy\n    importantByName\n    state\n    queuedAt\n    scheduledAt\n    stopAt\n    runFor\n    approvalUntil\n    decidedBy\n    decidedByName\n    decidedAt\n    sentAt\n    sendCount\n    ackedAt\n    startedAt\n    doneAt\n    cancelRequestedAt\n    cancelReason\n    ok\n    exit\n    err\n    outputSize\n    outputTruncated\n    parts\n    dataParts\n    result\n    action\n    dataSize\n    dataTruncated\n    dataProblem\n    missingParts\n    feedbackErrors\n    feedbackWarnings\n    feedbackInfos\n    feedbackIgnored\n    recordings\n    as {\n      user\n      domain\n      integrity\n      how\n      credentialId\n      taskId\n      since\n    }\n    file {\n      ...MinionFileFields\n    }\n    upload {\n      fileId\n      name\n      size\n      sha256\n      acked\n      state\n      firstAckAt\n      lastAckAt\n      stream\n      sized\n      received\n      uploaderState\n      from\n      attachedAt\n      uploaderAt\n    }\n    stream {\n      name\n      size\n      sent\n      delivered\n      state\n      sha256\n      announcedAt\n      from\n      attachedAt\n      readerAt\n    }\n    delegate {\n      held\n      serves {\n        moduleName\n        versions\n        kinds\n      }\n      stopIdle\n      usedAt\n      carried\n      waiting\n      connections {\n        n\n        moduleName\n        kind\n        peer\n        openedAt\n        session {\n          id\n          number\n        }\n      }\n    }\n    tunnel {\n      port\n      address\n      front\n      desktop\n      login\n      loginProblem\n      reverse\n      to\n      path\n      source\n      tls\n      program\n      args\n      rows\n      cols\n      socksBind\n      cap\n      bind\n      listen\n      bound\n      udp\n      listening\n      stopsAt\n      open\n      streams\n      maxStreams\n      timeoutMs\n      kept\n      up\n      down\n      rttMs\n      resendAfterMs\n      routes\n      vpnClients {\n        id\n        name\n        user\n        machine\n        os\n        arch\n        version\n        from\n        since\n        connected\n        open\n        streams\n        up\n        down\n      }\n    }\n    parentId\n    subtaskAs\n    connectionText\n    cleanup\n    resultOf\n    composite {\n      status\n      ownOp\n      ownArgs\n      ownEnd {\n        state\n        ok\n        exit\n        err\n        at\n      }\n      subtasksUnderWay\n      subtasksEnded\n      phase\n      timerAt\n      silentSince\n      stoppedAt\n      calls\n    }\n    factory {\n      module\n      instance\n      acceptedAt\n      reportAt\n      waiting\n      waitingSince\n      resultAt\n    }\n    resultDeletedAt\n    resultDeletedBy\n    resultDeletedByName\n    resultDeletedReason\n    comments {\n      id\n      authorId\n      authorName\n      authorAgent\n      text\n      createdAt\n    }\n  }\n"): typeof import('./graphql').MinionTaskFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTunnelStreams($taskId: ID!, $last: Int, $before: String, $search: String, $state: String) {\n    minionTunnelStreams(taskId: $taskId, last: $last, before: $before, search: $search, state: $state) {\n      streams: nodes {\n        stream\n        client\n        host\n        port\n        path\n        udp\n        kind\n        program\n        terminal\n        exit\n        came\n        openedAt\n        state\n        result\n        bound\n        msg\n        endedAt\n        end\n        up\n        down\n        resends\n        probes\n        windowUp\n        windowDown\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MinionTunnelStreamsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment RecordingFields on Recording {\n    id\n    taskId\n    sessionId\n    machine\n    number\n    front\n    format\n    userId\n    username\n    client\n    stream\n    settings\n    width\n    height\n    keys\n    state\n    startedAt\n    endedAt\n    durationMs\n    size\n    lost\n    video\n    videoSize\n    videoError\n    tracks {\n      id\n      kind\n      codec\n      label\n      width\n      height\n      rate\n      channels\n    }\n    end\n    msg\n    cleanedAt\n    path\n  }\n"): typeof import('./graphql').RecordingFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Recordings($taskId: ID!, $last: Int, $before: String) {\n    recordings(taskId: $taskId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n"): typeof import('./graphql').RecordingsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MachineRecordings($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    operationRecordings(operationId: $operationId, machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      recordings: nodes {\n        ...RecordingFields\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MachineRecordingsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MachineScreenshots($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {\n    minionFiles(operationId: $operationId, kind: \"screenshot\", machine: $machine, sessionId: $sessionId, last: $last, before: $before) {\n      screenshots: nodes {\n        ...MinionFileFields\n        taskId\n        sessionId\n        machine\n      }\n      totalCount\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MachineScreenshotsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteRecording($id: ID!) {\n    deleteRecording(id: $id)\n  }\n"): typeof import('./graphql').DeleteRecordingDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteScreenshot($id: ID!) {\n    deleteScreenshot(id: $id)\n  }\n"): typeof import('./graphql').DeleteScreenshotDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskOutput($id: ID!) {\n    minionTask(id: $id) {\n      id\n      output\n      outputUtf8\n      data\n      files {\n        ...MinionFileFields\n      }\n    }\n  }\n"): typeof import('./graphql').MinionTaskOutputDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskOutputDecodings($id: ID!) {\n    minionTask(id: $id) {\n      id\n      outputDecodings {\n        encoding\n        name\n        text\n        unreadable\n      }\n    }\n  }\n"): typeof import('./graphql').MinionTaskOutputDecodingsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskFeedback($id: ID!) {\n    minionTask(id: $id) {\n      id\n      feedback {\n        ...MinionFeedbackFields\n      }\n    }\n  }\n"): typeof import('./graphql').MinionTaskFeedbackDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionFileStrings($fileId: ID!, $after: String, $first: Int, $minLength: Int, $encoding: String, $search: String) {\n    minionFileStrings(fileId: $fileId, after: $after, first: $first, minLength: $minLength, encoding: $encoding, search: $search) {\n      strings: nodes {\n        offset\n        length\n        encoding\n        text\n      }\n      next\n      done\n      readTo\n    }\n  }\n"): typeof import('./graphql').MinionFileStringsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTasks($sessionId: ID!, $last: Int, $before: String, $search: String, $important: Boolean, $composite: ID) {\n    minionTasks(sessionId: $sessionId, last: $last, before: $before, search: $search, important: $important, composite: $composite) {\n      tasks: nodes {\n        ...MinionTaskFields\n      }\n      pageInfo {\n        startCursor\n      }\n    }\n  }\n"): typeof import('./graphql').MinionTasksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskImportantCount($sessionId: ID!) {\n    minionTaskImportantCount(sessionId: $sessionId)\n  }\n"): typeof import('./graphql').MinionTaskImportantCountDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskDays($sessionId: ID!, $timezone: String!, $search: String, $important: Boolean, $composite: ID) {\n    minionTaskDays(sessionId: $sessionId, timezone: $timezone, search: $search, important: $important, composite: $composite)\n  }\n"): typeof import('./graphql').MinionTaskDaysDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskDocument($id: ID!) {\n    minionTask(id: $id) {\n      id\n      document\n    }\n  }\n"): typeof import('./graphql').MinionTaskDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionCommands($sessionId: ID!) {\n    minionSessionCommands(sessionId: $sessionId) {\n      id\n      label\n      description\n      required\n      legacy\n      result\n      action\n      kinds\n      composite\n      uses\n      factory\n      schedulable\n      stoppable\n      params {\n        ...ModuleFieldDefFields\n      }\n      rowActions {\n        id\n        label\n        command\n        mode\n        params {\n          param\n          columns\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionCommandsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionDesktopSettings($front: String!) {\n    minionDesktopSettings(front: $front) {\n      ...ModuleFieldDefFields\n    }\n  }\n"): typeof import('./graphql').MinionDesktopSettingsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation QueueMinionTask(\n    $sessionId: ID!\n    $command: String!\n    $args: JSON\n    $at: DateTime\n    $stopAt: DateTime\n    $runFor: String\n    $comment: String\n  ) {\n    queueMinionTask(sessionId: $sessionId, command: $command, args: $args, at: $at, stopAt: $stopAt, runFor: $runFor, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').QueueMinionTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ApproveMinionTask($id: ID!) {\n    approveMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').ApproveMinionTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RejectMinionTask($id: ID!, $comment: String) {\n    rejectMinionTask(id: $id, comment: $comment) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').RejectMinionTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RunMinionTaskNow($id: ID!) {\n    runMinionTaskNow(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').RunMinionTaskNowDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CancelMinionTask($id: ID!) {\n    cancelMinionTask(id: $id) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').CancelMinionTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionTaskStop($id: ID!, $stopAt: DateTime, $runFor: String) {\n    setMinionTaskStop(id: $id, stopAt: $stopAt, runFor: $runFor) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').SetMinionTaskStopDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CutMediaRecording($taskId: ID!) {\n    cutMediaRecording(taskId: $taskId)\n  }\n"): typeof import('./graphql').CutMediaRecordingDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionTaskImportant($id: ID!, $important: Boolean!) {\n    setMinionTaskImportant(id: $id, important: $important) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').SetMinionTaskImportantDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddMinionTaskComment($id: ID!, $text: String!) {\n    addMinionTaskComment(id: $id, text: $text) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').AddMinionTaskCommentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionTunnelCap($taskId: ID!, $cap: Int!) {\n    setMinionTunnelCap(taskId: $taskId, cap: $cap) {\n      id\n    }\n  }\n"): typeof import('./graphql').SetMinionTunnelCapDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionTunnelRoutes($taskId: ID!, $routes: [String!]!) {\n    setMinionTunnelRoutes(taskId: $taskId, routes: $routes) {\n      id\n    }\n  }\n"): typeof import('./graphql').SetMinionTunnelRoutesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateMinionVPNKey($taskId: ID!) {\n    createMinionVPNKey(taskId: $taskId) {\n      key\n      lapsesAt\n    }\n  }\n"): typeof import('./graphql').CreateMinionVpnKeyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DisconnectMinionVPNClient($taskId: ID!, $client: ID!) {\n    disconnectMinionVPNClient(taskId: $taskId, client: $client) {\n      id\n    }\n  }\n"): typeof import('./graphql').DisconnectMinionVpnClientDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation MinionStreamLink($taskId: ID!) {\n    minionStreamLink(taskId: $taskId) {\n      path\n      expiresAt\n    }\n  }\n"): typeof import('./graphql').MinionStreamLinkDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MinionTaskChanged($sessionId: ID!) {\n    minionTaskChanged(sessionId: $sessionId) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').MinionTaskChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionSessionCommandCatalog($sessionId: ID!) {\n    minionSessionCommandCatalog(sessionId: $sessionId) {\n      commandLoader\n      supportsAdd\n      supportsRemove\n      commandsChangedAt\n      commands {\n        id\n        op\n        label\n        description\n        required\n        composite\n        uses\n        loaded\n        inBuild\n        canLoad\n        canUnload\n        unloadBlockedReason\n        pendingAction\n        pendingTaskId\n      }\n    }\n  }\n"): typeof import('./graphql').MinionSessionCommandCatalogDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation LoadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    loadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').LoadMinionSessionCommandsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UnloadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {\n    unloadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').UnloadMinionSessionCommandsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskProcesses(\n    $taskId: ID!\n    $search: String\n    $sortBy: MinionProcessOrder\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $fold: MinionProcessFold\n    $flip: [Int!]\n  ) {\n    minionTaskProcesses(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after, fold: $fold, flip: $flip) {\n      edges {\n        cursor\n        node {\n          pid\n          ppid\n          name\n          path\n          cmdline\n          user\n          started\n          session\n          integrity\n          arch\n          threads\n          memory\n          cpuTime\n          state\n          depth\n          children\n          minion\n          context\n          last\n          guides\n          hidden\n          stem\n          mark {\n            color\n            icon\n            emoji\n            builtin\n          }\n          builtinMark\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      sep\n      systemTrees\n    }\n  }\n"): typeof import('./graphql').MinionTaskProcessesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskTable($taskId: ID!, $search: String, $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {\n    minionTaskTable(taskId: $taskId, search: $search, sortBy: $sortBy, sortDirection: $sortDirection, first: $first, after: $after) {\n      title\n      columns {\n        key\n        label\n        type\n        unit\n      }\n      edges {\n        cursor\n        node {\n          index\n          cells\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      whole\n    }\n  }\n"): typeof import('./graphql').MinionTaskTableDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskEventSequence($taskId: ID!) {\n    minionTaskEventSequence(taskId: $taskId) {\n      title\n      types {\n        key\n        label\n        fields {\n          key\n          label\n          type\n          unit\n        }\n      }\n      total\n      droppedByCore\n      droppedByMinion\n      problem\n      whole\n    }\n  }\n"): typeof import('./graphql').MinionTaskEventSequenceDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MinionTaskEvents(\n    $taskId: ID!\n    $from: Int\n    $to: Int\n    $search: String\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    minionTaskEvents(\n      taskId: $taskId\n      from: $from\n      to: $to\n      search: $search\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        cursor\n        node {\n          seq\n          index\n          time\n          type\n          cells\n          problem\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MinionTaskEventsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetMinionProcessMark($name: String!, $mark: MinionSessionMarkInput) {\n    setMinionProcessMark(name: $name, mark: $mark) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n"): typeof import('./graphql').SetMinionProcessMarkDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ResetMinionProcessMark($name: String!) {\n    resetMinionProcessMark(name: $name) {\n      color\n      icon\n      emoji\n      builtin\n    }\n  }\n"): typeof import('./graphql').ResetMinionProcessMarkDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteMinionTaskResult($id: ID!, $reason: String!) {\n    deleteMinionTaskResult(id: $id, reason: $reason) {\n      ...MinionTaskFields\n    }\n  }\n"): typeof import('./graphql').DeleteMinionTaskResultDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ModuleFields on Module {\n    instance\n    type\n    name\n    version\n    description\n    icon\n    iconLight\n    status\n    lastStatus\n    registeredAt\n    lastHeartbeatAt\n    deregisteredAt\n    deregisterReason\n    declaredDeadAt\n    blockedAt\n    blockedBy {\n      type\n      id\n      name\n    }\n    blockReason\n    brokerAuth\n    brokerUser\n  }\n"): typeof import('./graphql').ModuleFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Modules($search: String, $status: [ModuleStatus!], $type: [String!], $first: Int, $after: String) {\n    modules(search: $search, status: $status, type: $type, first: $first, after: $after) {\n      edges {\n        node {\n          ...ModuleFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').ModulesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation BlockModule($instance: ID!, $reason: String) {\n    blockModule(instance: $instance, reason: $reason) {\n      ...ModuleFields\n    }\n  }\n"): typeof import('./graphql').BlockModuleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UnblockModule($instance: ID!) {\n    unblockModule(instance: $instance) {\n      ...ModuleFields\n    }\n  }\n"): typeof import('./graphql').UnblockModuleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteModule($instance: ID!) {\n    deleteModule(instance: $instance)\n  }\n"): typeof import('./graphql').DeleteModuleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription ModuleChanged {\n    moduleChanged {\n      action\n      kind\n      instance\n      module {\n        ...ModuleFields\n      }\n    }\n  }\n"): typeof import('./graphql').ModuleChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ModuleFieldDefFields on ModuleField {\n    key\n    num\n    type\n    label\n    description\n    group\n    order\n    unit\n    placeholder\n    format\n    required\n    default\n    min\n    max\n    pattern\n    maxLength\n    keyPattern\n    maxItems\n    options {\n      value\n      label\n      description\n    }\n    accept\n    maxSize\n    when {\n      key\n      values\n    }\n    advanced\n    platforms\n  }\n"): typeof import('./graphql').ModuleFieldDefFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ModuleDetailFields on Module {\n    ...ModuleFields\n    management {\n      schemaVersion\n      revision\n      appliedRevision\n      syncState\n      lastApplyError\n      capabilities\n      properties {\n        field {\n          ...ModuleFieldDefFields\n        }\n        apply\n        effective\n        source\n        value\n        isSet\n        rejectedReason\n        restartRequired\n      }\n      actions {\n        name\n        label\n        description\n        risk\n        confirm\n        timeoutSeconds\n        available\n        unavailableReason\n        params {\n          ...ModuleFieldDefFields\n        }\n      }\n      status {\n        key\n        type\n        label\n        description\n        unit\n        value\n        alert\n      }\n    }\n    connection {\n      version\n      kinds {\n        kind\n        agentless\n        fields {\n          ...ModuleFieldDefFields\n        }\n        target {\n          ...ModuleFieldDefFields\n        }\n      }\n    }\n    build {\n      ...BuildSchemaFields\n    }\n    credential {\n      ...ModuleCredentialFields\n    }\n  }\n"): typeof import('./graphql').ModuleDetailFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Module($instance: ID!) {\n    module(instance: $instance) {\n      ...ModuleDetailFields\n    }\n  }\n"): typeof import('./graphql').ModuleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ModuleActionInvocationFields on ModuleActionInvocation {\n    id\n    instance\n    action\n    params\n    status\n    result\n    error\n    actor {\n      type\n      id\n      name\n    }\n    startedAt\n    finishedAt\n  }\n"): typeof import('./graphql').ModuleActionInvocationFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ModuleActionInvocations($instance: ID!, $limit: Int) {\n    moduleActionInvocations(instance: $instance, limit: $limit) {\n      ...ModuleActionInvocationFields\n    }\n  }\n"): typeof import('./graphql').ModuleActionInvocationsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ModuleConfigChanges($instance: ID!, $limit: Int) {\n    moduleConfigChanges(instance: $instance, limit: $limit) {\n      id\n      instance\n      revision\n      changes {\n        key\n        old\n        new\n      }\n      actor {\n        type\n        id\n        name\n      }\n      at\n    }\n  }\n"): typeof import('./graphql').ModuleConfigChangesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateModuleConfig(\n    $instance: ID!\n    $values: [ModuleConfigValueInput!]!\n    $expectedRevision: Int!\n  ) {\n    updateModuleConfig(\n      instance: $instance\n      values: $values\n      expectedRevision: $expectedRevision\n    ) {\n      ...ModuleDetailFields\n    }\n  }\n"): typeof import('./graphql').UpdateModuleConfigDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation InvokeModuleAction($instance: ID!, $action: String!, $params: JSON) {\n    invokeModuleAction(instance: $instance, action: $action, params: $params) {\n      ...ModuleActionInvocationFields\n    }\n  }\n"): typeof import('./graphql').InvokeModuleActionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription ModuleLogs($instance: ID!, $minLevel: ModuleLogLevel) {\n    moduleLogs(instance: $instance, minLevel: $minLevel) {\n      backlog\n      dropped\n      lost\n      state\n      reason\n      records {\n        time\n        level\n        message\n        attrs\n      }\n    }\n  }\n"): typeof import('./graphql').ModuleLogsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment ModuleCredentialFields on ModuleCredential {\n    instance\n    moduleType\n    username\n    status\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    rotatedAt\n    rotatedBy {\n      type\n      id\n      name\n    }\n    lastUsedAt\n    lastSyncedAt\n    lastSyncError\n  }\n"): typeof import('./graphql').ModuleCredentialFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ModuleBrokerConfig {\n    moduleBrokerConfig {\n      authMode\n      vhost\n    }\n  }\n"): typeof import('./graphql').ModuleBrokerConfigDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ModuleCredentials($moduleType: String, $search: String) {\n    moduleCredentials(moduleType: $moduleType, search: $search) {\n      ...ModuleCredentialFields\n    }\n  }\n"): typeof import('./graphql').ModuleCredentialsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateModuleCredential($moduleType: String!, $instance: ID!) {\n    createModuleCredential(moduleType: $moduleType, instance: $instance) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n"): typeof import('./graphql').CreateModuleCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RotateModuleCredential($instance: ID!, $disconnect: Boolean) {\n    rotateModuleCredential(instance: $instance, disconnect: $disconnect) {\n      credential {\n        ...ModuleCredentialFields\n      }\n      password\n      vhost\n    }\n  }\n"): typeof import('./graphql').RotateModuleCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RevokeModuleCredential($instance: ID!) {\n    revokeModuleCredential(instance: $instance)\n  }\n"): typeof import('./graphql').RevokeModuleCredentialDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SyncModuleCredentials {\n    syncModuleCredentials {\n      total\n      synced\n      failed\n    }\n  }\n"): typeof import('./graphql').SyncModuleCredentialsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment OperationFileFields on OperationFile {\n    id\n    operationId\n    groupId\n    name\n    size\n    sha256\n    contentType\n    uploadedBy {\n      type\n      id\n      name\n    }\n    createdAt\n  }\n"): typeof import('./graphql').OperationFileFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment OperationFileGroupFields on OperationFileGroup {\n    id\n    operationId\n    name\n    files\n    size\n    soleFile {\n      ...OperationFileFields\n    }\n    createdBy {\n      type\n      id\n      name\n    }\n    ephemeral\n    keep\n    idleSince\n    autoDeletesAt\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').OperationFileGroupFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationFileGroups($operationId: ID!, $search: String, $includeEphemeral: Boolean, $first: Int, $after: String) {\n    operationFileGroups(operationId: $operationId, search: $search, includeEphemeral: $includeEphemeral, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileGroupFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n"): typeof import('./graphql').OperationFileGroupsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationFileGroup($id: ID!) {\n    operationFileGroup(id: $id) {\n      ...OperationFileGroupFields\n    }\n  }\n"): typeof import('./graphql').OperationFileGroupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationFiles($groupId: ID!, $search: String, $first: Int, $after: String) {\n    operationFiles(groupId: $groupId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationFileFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n      maxSize\n    }\n  }\n"): typeof import('./graphql').OperationFilesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SendBuildArtifactsToDistribution(\n    $operationId: ID!\n    $items: [SendBuildArtifactInput!]!\n    $groupId: ID\n    $groupName: String\n  ) {\n    sendBuildArtifactsToDistribution(\n      operationId: $operationId\n      items: $items\n      groupId: $groupId\n      groupName: $groupName\n    ) {\n      ...OperationFileFields\n    }\n  }\n"): typeof import('./graphql').SendBuildArtifactsToDistributionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RenameOperationFileGroup($id: ID!, $name: String!) {\n    renameOperationFileGroup(id: $id, name: $name) {\n      ...OperationFileGroupFields\n    }\n  }\n"): typeof import('./graphql').RenameOperationFileGroupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetOperationFileGroupKeep($id: ID!, $keep: Boolean!) {\n    setOperationFileGroupKeep(id: $id, keep: $keep) {\n      ...OperationFileGroupFields\n    }\n  }\n"): typeof import('./graphql').SetOperationFileGroupKeepDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteOperationFileGroup($id: ID!) {\n    deleteOperationFileGroup(id: $id)\n  }\n"): typeof import('./graphql').DeleteOperationFileGroupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RenameOperationFile($id: ID!, $name: String!) {\n    renameOperationFile(id: $id, name: $name) {\n      ...OperationFileFields\n    }\n  }\n"): typeof import('./graphql').RenameOperationFileDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation MoveOperationFile($id: ID!, $groupId: ID!) {\n    moveOperationFile(id: $id, groupId: $groupId) {\n      ...OperationFileFields\n    }\n  }\n"): typeof import('./graphql').MoveOperationFileDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteOperationFile($id: ID!) {\n    deleteOperationFile(id: $id)\n  }\n"): typeof import('./graphql').DeleteOperationFileDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription OperationFileChanged($operationId: ID!) {\n    operationFileChanged(operationId: $operationId) {\n      action\n      change\n      operationId\n      groupId\n      fileId\n    }\n  }\n"): typeof import('./graphql').OperationFileChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment DistributionChannelFields on DistributionChannel {\n    instance\n    moduleName\n    icon\n    iconLight\n    status\n    fields {\n      ...ModuleFieldDefFields\n    }\n    summary\n  }\n"): typeof import('./graphql').DistributionChannelFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription DistributionChannelChanged {\n    distributionChannelChanged {\n      instance\n      status\n    }\n  }\n"): typeof import('./graphql').DistributionChannelChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DistributionChannels {\n    distributionChannels {\n      ...DistributionChannelFields\n    }\n  }\n"): typeof import('./graphql').DistributionChannelsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment DistributionStrategyFields on DistributionStrategy {\n    id\n    groupId\n    operationId\n    files {\n      fileId\n      grants\n      file {\n        ...OperationFileFields\n      }\n    }\n    rolling\n    perFile\n    granted\n    rules {\n      path\n      op\n      value\n    }\n    rulesMatch\n    channel\n    distributor {\n      ...DistributionChannelFields\n    }\n    params\n    problems {\n      key\n      message\n    }\n    availableDownloads\n    active\n    activeUntil\n    state\n    createdBy {\n      type\n      id\n      name\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').DistributionStrategyFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DistributionStrategies($groupId: ID!) {\n    distributionStrategies(groupId: $groupId) {\n      ...DistributionStrategyFields\n    }\n  }\n"): typeof import('./graphql').DistributionStrategiesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateDistributionStrategy($groupId: ID!, $input: DistributionStrategyInput!) {\n    createDistributionStrategy(groupId: $groupId, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n"): typeof import('./graphql').CreateDistributionStrategyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateDistributionStrategy($id: ID!, $input: DistributionStrategyPatch!) {\n    updateDistributionStrategy(id: $id, input: $input) {\n      ...DistributionStrategyFields\n    }\n  }\n"): typeof import('./graphql').UpdateDistributionStrategyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    addDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n"): typeof import('./graphql').AddDistributionStrategyFilesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RemoveDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {\n    removeDistributionStrategyFiles(id: $id, fileIds: $fileIds) {\n      ...DistributionStrategyFields\n    }\n  }\n"): typeof import('./graphql').RemoveDistributionStrategyFilesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteDistributionStrategy($id: ID!) {\n    deleteDistributionStrategy(id: $id)\n  }\n"): typeof import('./graphql').DeleteDistributionStrategyDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment DistributionRecordFields on DistributionRecord {\n    id\n    fileId\n    fileName\n    strategyId\n    channel\n    channelKind\n    outcome\n    reason\n    reasonDetail\n    downloadsLeft\n    address\n    details\n    createdAt\n  }\n"): typeof import('./graphql').DistributionRecordFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DistributionRecords(\n    $groupId: ID!\n    $outcome: DistributionOutcome\n    $fileIds: [ID!]\n    $channels: [String!]\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    distributionRecords(\n      groupId: $groupId\n      outcome: $outcome\n      fileIds: $fileIds\n      channels: $channels\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...DistributionRecordFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').DistributionRecordsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query DistributionRecordFacets($groupId: ID!) {\n    distributionRecordFacets(groupId: $groupId) {\n      files {\n        fileId\n        fileName\n        records\n      }\n      channels {\n        channel\n        channelKind\n        records\n      }\n    }\n  }\n"): typeof import('./graphql').DistributionRecordFacetsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment OperationalPortFields on OperationalPort {\n    id\n    operationId\n    operationName\n    port\n    front\n    to\n    path\n    program\n    address\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    open\n    streams\n    stopsAt\n  }\n"): typeof import('./graphql').OperationalPortFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationalPorts($operationId: ID, $search: String, $first: Int, $after: String) {\n    operationalPorts(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...OperationalPortFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').OperationalPortsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription OperationalPortChanged($operationId: ID) {\n    operationalPortChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      port {\n        ...OperationalPortFields\n      }\n    }\n  }\n"): typeof import('./graphql').OperationalPortChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment OperationMemberFields on OperationMember {\n    user {\n      id\n      username\n      roles\n      active\n      createdAt\n      updatedAt\n    }\n    role\n  }\n"): typeof import('./graphql').OperationMemberFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment OperationFields on Operation {\n    id\n    name\n    description\n    members {\n      ...OperationMemberFields\n    }\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').OperationFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Operation($id: ID!) {\n    operation(id: $id) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').OperationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Operations(\n    $search: String\n    $sortBy: OperationSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n    $member: Boolean\n  ) {\n    operations(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n      member: $member\n    ) {\n      edges {\n        node {\n          ...OperationFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').OperationsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MyOperationRole($operationId: ID!) {\n    myOperationRole(operationId: $operationId)\n  }\n"): typeof import('./graphql').MyOperationRoleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateOperation($input: CreateOperationInput!) {\n    createOperation(input: $input) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').CreateOperationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateOperation($id: ID!, $input: UpdateOperationInput!) {\n    updateOperation(id: $id, input: $input) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').UpdateOperationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteOperation($id: ID!) {\n    deleteOperation(id: $id)\n  }\n"): typeof import('./graphql').DeleteOperationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddOperationMember($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    addOperationMember(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').AddOperationMemberDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RemoveOperationMember($operationId: ID!, $userId: ID!) {\n    removeOperationMember(operationId: $operationId, userId: $userId) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').RemoveOperationMemberDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateOperationMemberRole($operationId: ID!, $userId: ID!, $role: OperationRole!) {\n    updateOperationMemberRole(operationId: $operationId, userId: $userId, role: $role) {\n      ...OperationFields\n    }\n  }\n"): typeof import('./graphql').UpdateOperationMemberRoleDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query UserSuggestions($search: String!, $first: Int) {\n    userSuggestions(search: $search, first: $first) {\n      id\n      username\n    }\n  }\n"): typeof import('./graphql').UserSuggestionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription OperationChanged($operationId: ID) {\n    operationChanged(operationId: $operationId) {\n      action\n      operationId\n      name\n      operation {\n        ...OperationFields\n      }\n    }\n  }\n"): typeof import('./graphql').OperationChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription OperationMemberChanged($operationId: ID) {\n    operationMemberChanged(operationId: $operationId) {\n      action\n      operationId\n      userId\n    }\n  }\n"): typeof import('./graphql').OperationMemberChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment RegKeyEntryFields on RegKeyEntry {\n    scopeKey\n    hive\n    path\n    name\n    parent\n    modified\n    known\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n    listedAt\n    listedBy {\n      ...FsTaskRefFields\n    }\n    listErr\n    listErrAt\n    listErrBy {\n      ...FsTaskRefFields\n    }\n  }\n"): typeof import('./graphql').RegKeyEntryFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment RegValueEntryFields on RegValueEntry {\n    scopeKey\n    keyPath\n    name\n    type\n    rawType\n    size\n    data\n    truncated\n    seenAt\n    seenBy {\n      ...FsTaskRefFields\n    }\n    writtenAt\n    writtenBy {\n      ...FsTaskRefFields\n    }\n    goneAt\n    goneBy {\n      ...FsTaskRefFields\n    }\n    goneHow\n  }\n"): typeof import('./graphql').RegValueEntryFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query RegistryBrowser($sessionId: ID!) {\n    registryBrowser(sessionId: $sessionId) {\n      key\n      sessions {\n        id\n        number\n        host\n        user\n        actingUser\n        state\n        lastSeenAt\n      }\n      scopes {\n        scopeKey\n        user\n        sid\n        profilePath\n        loaded\n        lastSeenAt\n      }\n      usersListedAt\n      usersListedBy {\n        ...FsTaskRefFields\n      }\n    }\n  }\n"): typeof import('./graphql').RegistryBrowserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query RegistryBrowserKeys(\n    $sessionId: ID!\n    $parentPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $showDeleted: Boolean\n  ) {\n    registryBrowserKeys(\n      sessionId: $sessionId\n      parentPath: $parentPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegKeyEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n"): typeof import('./graphql').RegistryBrowserKeysDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query RegistryBrowserValues(\n    $sessionId: ID!\n    $keyPath: String!\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $search: String\n    $sortBy: String\n    $sortDirection: SortDirection\n    $showDeleted: Boolean\n  ) {\n    registryBrowserValues(\n      sessionId: $sessionId\n      keyPath: $keyPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      showDeleted: $showDeleted\n    ) {\n      key {\n        ...RegKeyEntryFields\n      }\n      nodes {\n        ...RegValueEntryFields\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n"): typeof import('./graphql').RegistryBrowserValuesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query RegistryBrowserSearch(\n    $sessionId: ID!\n    $query: String!\n    $rootPath: String\n    $hkcuScope: String\n    $after: String\n    $first: Int\n    $showDeleted: Boolean\n  ) {\n    registryBrowserSearch(\n      sessionId: $sessionId\n      query: $query\n      rootPath: $rootPath\n      hkcuScope: $hkcuScope\n      after: $after\n      first: $first\n      showDeleted: $showDeleted\n    ) {\n      nodes {\n        kind\n        scopeKey\n        key {\n          ...RegKeyEntryFields\n        }\n        value {\n          ...RegValueEntryFields\n        }\n      }\n      pageInfo {\n        endCursor\n        hasNextPage\n      }\n    }\n  }\n"): typeof import('./graphql').RegistryBrowserSearchDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription RegistryBrowserChanged($sessionId: ID!) {\n    registryBrowserChanged(sessionId: $sessionId) {\n      scopeKey\n      keyPath\n    }\n  }\n"): typeof import('./graphql').RegistryBrowserChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteRegistryBrowserTree($sessionId: ID!, $path: String!, $hkcuScope: String, $reason: String!) {\n    deleteRegistryBrowserTree(sessionId: $sessionId, path: $path, hkcuScope: $hkcuScope, reason: $reason) {\n      deletedKeys\n      deletedValues\n    }\n  }\n"): typeof import('./graphql').DeleteRegistryBrowserTreeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment SessionFields on Session {\n    id\n    userId\n    user {\n      id\n      username\n    }\n    ipAddress\n    userAgent\n    browser\n    os\n    device\n    status\n    lastActivityAt\n    isCurrent\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').SessionFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query MySessions($activeOnly: Boolean, $first: Int, $after: String) {\n    mySessions(activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').MySessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Sessions($userId: ID, $search: String, $activeOnly: Boolean, $first: Int, $after: String) {\n    sessions(userId: $userId, search: $search, activeOnly: $activeOnly, first: $first, after: $after) {\n      edges {\n        node {\n          ...SessionFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').SessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Session($id: ID!) {\n    session(id: $id) {\n      ...SessionFields\n    }\n  }\n"): typeof import('./graphql').SessionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RevokeSession($id: ID!) {\n    revokeSession(id: $id)\n  }\n"): typeof import('./graphql').RevokeSessionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RevokeAllMySessions {\n    revokeAllMySessions\n  }\n"): typeof import('./graphql').RevokeAllMySessionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AdminRevokeSession($id: ID!) {\n    adminRevokeSession(id: $id)\n  }\n"): typeof import('./graphql').AdminRevokeSessionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription MySessionChanged {\n    mySessionChanged {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n"): typeof import('./graphql').MySessionChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription SessionChanged($userId: ID) {\n    sessionChanged(userId: $userId) {\n      action\n      sessionId\n      userId\n      session {\n        ...SessionFields\n      }\n    }\n  }\n"): typeof import('./graphql').SessionChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SkillChangelog {\n    skillChangelog {\n      currentVersion\n      releases {\n        version\n        date\n        notes\n      }\n    }\n  }\n"): typeof import('./graphql').SkillChangelogDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SnoozeSkillUpdate($version: Int!) {\n    snoozeSkillUpdate(version: $version) {\n      id\n      skillUpdateSnoozedVersion\n    }\n  }\n"): typeof import('./graphql').SnoozeSkillUpdateDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SkillRegistry {\n    skillRegistry {\n      maxUploadBytes\n      skills {\n        id\n        name\n        description\n        ownerUserId\n        ownerUsername\n        currentVersion\n        updatedAt\n        sizeBytes\n        mine\n        downloadedVersion\n        downloadedAt\n        snoozedVersion\n        downloadUrl\n      }\n    }\n  }\n"): typeof import('./graphql').SkillRegistryDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query SkillVersions($name: String!) {\n    skillVersions(name: $name) {\n      version\n      uploadedAt\n      uploadedByUsername\n      sizeBytes\n      notes\n      viaAgent\n    }\n  }\n"): typeof import('./graphql').SkillVersionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SnoozeSkill($name: String!, $version: Int!) {\n    snoozeSkill(name: $name, version: $version) {\n      id\n      snoozedVersion\n    }\n  }\n"): typeof import('./graphql').SnoozeSkillDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RemoveSkill($name: String!) {\n    removeSkill(name: $name) {\n      id\n      name\n    }\n  }\n"): typeof import('./graphql').RemoveSkillDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription SkillChanged {\n    skillChanged {\n      action\n      skillId\n      name\n    }\n  }\n"): typeof import('./graphql').SkillChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageStatus {\n    storageStatus {\n      at\n      recordsError\n      seaweedfs {\n        configured\n        reachable\n        error\n        version\n        leader\n        slots\n        freeSlots\n      }\n      disks {\n        node\n        dir\n        error\n        total\n        used\n        free\n        volumes\n        maxVolumes\n      }\n      buckets {\n        name\n        purposes\n        volumes\n        writableVolumes\n        readOnlyVolumes\n        size\n        deletedBytes\n        objects\n        objectBytes\n      }\n      warnings {\n        level\n        code\n        bucket\n        message\n      }\n    }\n  }\n"): typeof import('./graphql').StorageStatusDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageWarnings {\n    storageStatus {\n      warnings {\n        level\n      }\n    }\n  }\n"): typeof import('./graphql').StorageWarningsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageConsumers($bucket: String!, $search: String, $first: Int, $after: String) {\n    storageConsumers(bucket: $bucket, search: $search, first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          operationId\n          operationName\n          purpose\n          kind\n          objects\n          bytes\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').StorageConsumersDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment StorageActionFields on StorageAction {\n    id\n    action\n    bucket\n    actor {\n      type\n      id\n      name\n    }\n    status\n    error\n    startedAt\n    finishedAt\n    freed\n    volumes\n    olderThanDays\n    before\n    operationId\n    operationName\n    recordings\n    bytes\n    plannedRecordings\n    plannedBytes\n    step\n    stepAt\n    cancelRequestedAt\n    cancelledBy {\n      type\n      id\n      name\n    }\n    vacuumPaused\n    reclaimVolumes {\n      state\n    }\n  }\n"): typeof import('./graphql').StorageActionFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageAction($id: ID!) {\n    storageAction(id: $id) {\n      ...StorageActionFields\n      reclaimVolumes {\n        id\n        bucket\n        server\n        size\n        deletedBytes\n        state\n        freed\n        msg\n        startedAt\n        finishedAt\n      }\n    }\n  }\n"): typeof import('./graphql').StorageActionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CancelStorageAction($id: ID!) {\n    cancelStorageAction(id: $id) {\n      ...StorageActionFields\n    }\n  }\n"): typeof import('./graphql').CancelStorageActionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageActions($first: Int, $after: String) {\n    storageActions(first: $first, after: $after) {\n      edges {\n        cursor\n        node {\n          ...StorageActionFields\n        }\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').StorageActionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ReclaimStorage {\n    reclaimStorage {\n      ...StorageActionFields\n    }\n  }\n"): typeof import('./graphql').ReclaimStorageDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation GrowStorageBucket($bucket: String!) {\n    growStorageBucket(bucket: $bucket) {\n      ...StorageActionFields\n    }\n  }\n"): typeof import('./graphql').GrowStorageBucketDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment StorageRetentionFields on StorageRetention {\n    enabled\n    olderThanDays\n    updatedAt\n    updatedBy {\n      type\n      id\n      name\n    }\n    lastRun {\n      ...StorageActionFields\n    }\n    nextRunAt\n  }\n"): typeof import('./graphql').StorageRetentionFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageRetention {\n    storageRetention {\n      ...StorageRetentionFields\n    }\n  }\n"): typeof import('./graphql').StorageRetentionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query StorageCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    storageCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      recordings\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            recordings\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n"): typeof import('./graphql').StorageCleanupPreviewDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetStorageRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setStorageRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n"): typeof import('./graphql').SetStorageRetentionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CleanUpStorage($olderThanDays: Int!, $operationId: ID) {\n    cleanUpStorage(olderThanDays: $olderThanDays, operationId: $operationId) {\n      ...StorageActionFields\n    }\n  }\n"): typeof import('./graphql').CleanUpStorageDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationFilesRetention {\n    operationFilesRetention {\n      ...StorageRetentionFields\n    }\n  }\n"): typeof import('./graphql').OperationFilesRetentionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query OperationFilesCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {\n    operationFilesCleanupPreview(olderThanDays: $olderThanDays, first: $first, after: $after) {\n      olderThanDays\n      before\n      groups\n      bytes\n      operations {\n        edges {\n          cursor\n          node {\n            operationId\n            operationName\n            groups\n            bytes\n          }\n        }\n        pageInfo {\n          hasNextPage\n          endCursor\n        }\n        totalCount\n      }\n    }\n  }\n"): typeof import('./graphql').OperationFilesCleanupPreviewDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetOperationFilesRetention($enabled: Boolean!, $olderThanDays: Int!) {\n    setOperationFilesRetention(enabled: $enabled, olderThanDays: $olderThanDays) {\n      ...StorageRetentionFields\n    }\n  }\n"): typeof import('./graphql').SetOperationFilesRetentionDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CleanUpOperationFiles($olderThanDays: Int!, $operationId: ID) {\n    cleanUpOperationFiles(olderThanDays: $olderThanDays, operationId: $operationId) {\n      groups\n      bytes\n    }\n  }\n"): typeof import('./graphql').CleanUpOperationFilesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment TaskFields on Task {\n    id\n    rev\n    operationId\n    name\n    description\n    riskScore\n    riskDescription\n    profitScore\n    profitDescription\n    stage\n    status\n    summary\n    assignees {\n      id\n      username\n    }\n    wikiReferences {\n      id\n      title\n      emoji\n    }\n    credentialReferences {\n      id\n      name\n      type\n    }\n    createdBy {\n      id\n      username\n    }\n    lastUpdatedBy {\n      id\n      username\n    }\n    lastUpdatedAt\n    deletedAt\n    doneAt\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').TaskFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment TaskBacklinkFields on Task {\n    id\n    operationId\n    name\n    stage\n    status\n    riskScore\n    profitScore\n    assignees {\n      id\n      username\n    }\n  }\n"): typeof import('./graphql').TaskBacklinkFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Task($id: ID!) {\n    task(id: $id) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').TaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Tasks(\n    $operationId: ID!\n    $stage: TaskStage\n    $excludeStages: [TaskStage!]\n    $riskScoreMin: Int\n    $riskScoreMax: Int\n    $profitScoreMin: Int\n    $profitScoreMax: Int\n    $search: String\n    $first: Int\n    $after: String\n  ) {\n    tasks(\n      operationId: $operationId\n      stage: $stage\n      excludeStages: $excludeStages\n      riskScoreMin: $riskScoreMin\n      riskScoreMax: $riskScoreMax\n      profitScoreMin: $profitScoreMin\n      profitScoreMax: $profitScoreMax\n      search: $search\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TaskFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').TasksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query TasksReferencingWikiDocument($documentId: ID!) {\n    tasksReferencingWikiDocument(documentId: $documentId) {\n      ...TaskBacklinkFields\n    }\n  }\n"): typeof import('./graphql').TasksReferencingWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateTask($input: CreateTaskInput!) {\n    createTask(input: $input) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').CreateTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {\n    updateTask(id: $id, input: $input) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').UpdateTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ChangeTaskStage($input: ChangeTaskStageInput!) {\n    changeTaskStage(input: $input) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').ChangeTaskStageDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetTaskAssignees($taskId: ID!, $assigneeIds: [ID!]!) {\n    setTaskAssignees(taskId: $taskId, assigneeIds: $assigneeIds) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').SetTaskAssigneesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetTaskWikiReferences($taskId: ID!, $wikiIds: [ID!]!) {\n    setTaskWikiReferences(taskId: $taskId, wikiIds: $wikiIds) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').SetTaskWikiReferencesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation AddTaskWikiReference($taskId: ID!, $wikiId: ID!) {\n    addTaskWikiReference(taskId: $taskId, wikiId: $wikiId) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').AddTaskWikiReferenceDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetTaskCredentialReferences(\n    $taskId: ID!\n    $credentialIds: [ID!]!\n  ) {\n    setTaskCredentialReferences(\n      taskId: $taskId\n      credentialIds: $credentialIds\n    ) {\n      ...TaskFields\n    }\n  }\n"): typeof import('./graphql').SetTaskCredentialReferencesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteTask($id: ID!) {\n    deleteTask(id: $id)\n  }\n"): typeof import('./graphql').DeleteTaskDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription TaskChanged($operationId: ID!) {\n    taskChanged(operationId: $operationId) {\n      action\n      taskId\n      operationId\n      task {\n        ...TaskFields\n      }\n    }\n  }\n"): typeof import('./graphql').TaskChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment TimelineEventFields on TimelineEvent {\n    id\n    operationId\n    topic\n    subjectKind\n    subjectId\n    subjectName\n    occurredAt\n    metadata\n    actor {\n      id\n      username\n    }\n    # For an agent's action, actor resolves to the OWNER of the agent key —\n    # so filtering by an operator still finds what their agent did for them.\n    # actorKind and actorLabel are what distinguish the two.\n    actorKind\n    actorLabel\n  }\n"): typeof import('./graphql').TimelineEventFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query TimelineBuckets(\n    $operationId: ID!\n    $granularity: TimelineGranularity = DAY\n    $timezone: String!\n    $from: String\n    $to: String\n    $types: [String!]\n    $actorIds: [ID!]\n  ) {\n    timelineBuckets(\n      operationId: $operationId\n      granularity: $granularity\n      timezone: $timezone\n      from: $from\n      to: $to\n      types: $types\n      actorIds: $actorIds\n    ) {\n      bucketStart\n      count\n      topicCounts {\n        topic\n        subjectKind\n        count\n        emoji\n        icon\n        color\n      }\n    }\n  }\n"): typeof import('./graphql').TimelineBucketsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query TimelineEventsByDay(\n    $operationId: ID!\n    $date: DateTime!\n    $timezone: String!\n    $granularity: TimelineGranularity = DAY\n    $types: [String!]\n    $actorIds: [ID!]\n    $first: Int = 100\n    $after: String\n  ) {\n    timelineEventsByDay(\n      operationId: $operationId\n      date: $date\n      timezone: $timezone\n      granularity: $granularity\n      types: $types\n      actorIds: $actorIds\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...TimelineEventFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n    }\n  }\n"): typeof import('./graphql').TimelineEventsByDayDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription TimelineEventAdded($operationId: ID!) {\n    timelineEventAdded(operationId: $operationId) {\n      ...TimelineEventFields\n    }\n  }\n"): typeof import('./graphql').TimelineEventAddedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateCustomTimelineEvent(\n    $operationId: ID!\n    $input: CreateCustomTimelineEventInput!\n  ) {\n    createCustomTimelineEvent(operationId: $operationId, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n"): typeof import('./graphql').CreateCustomTimelineEventDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateCustomTimelineEvent(\n    $id: ID!\n    $input: UpdateCustomTimelineEventInput!\n  ) {\n    updateCustomTimelineEvent(id: $id, input: $input) {\n      ...TimelineEventFields\n    }\n  }\n"): typeof import('./graphql').UpdateCustomTimelineEventDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteCustomTimelineEvent($id: ID!) {\n    deleteCustomTimelineEvent(id: $id)\n  }\n"): typeof import('./graphql').DeleteCustomTimelineEventDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment UserFields on User {\n    id\n    username\n    roles\n    active\n    authSource\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').UserFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Me {\n    me {\n      ...UserFields\n      hiddenIdentities\n      skillDownloadedVersion\n      skillDownloadedAt\n      skillUpdateSnoozedVersion\n      completedGuides\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n"): typeof import('./graphql').MeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CompleteGuide($guide: String!) {\n    completeGuide(guide: $guide) {\n      id\n      completedGuides\n    }\n  }\n"): typeof import('./graphql').CompleteGuideDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RecordIconUse($name: String!) {\n    recordIconUse(name: $name) {\n      id\n      frequentIcons\n    }\n  }\n"): typeof import('./graphql').RecordIconUseDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation TouchRecentOperation($operationId: ID!) {\n    touchRecentOperation(operationId: $operationId) {\n      id\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n"): typeof import('./graphql').TouchRecentOperationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ImportLocalPreferences($input: ImportLocalPreferencesInput!) {\n    importLocalPreferences(input: $input) {\n      id\n      frequentIcons\n      recentOperations {\n        id\n        name\n        description\n      }\n    }\n  }\n"): typeof import('./graphql').ImportLocalPreferencesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query User($id: ID!) {\n    user(id: $id) {\n      ...UserFields\n    }\n  }\n"): typeof import('./graphql').UserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Users(\n    $search: String\n    $sortBy: UserSortField\n    $sortDirection: SortDirection\n    $first: Int\n    $after: String\n  ) {\n    users(\n      search: $search\n      sortBy: $sortBy\n      sortDirection: $sortDirection\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          ...UserFields\n          apiKey {\n            ...APIKeyFields\n          }\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        hasPreviousPage\n        startCursor\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').UsersDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateUser($input: CreateUserInput!) {\n    createUser(input: $input) {\n      ...UserFields\n    }\n  }\n"): typeof import('./graphql').CreateUserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateUser($id: ID!, $input: UpdateUserInput!) {\n    updateUser(id: $id, input: $input) {\n      ...UserFields\n    }\n  }\n"): typeof import('./graphql').UpdateUserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteUser($id: ID!) {\n    deleteUser(id: $id)\n  }\n"): typeof import('./graphql').DeleteUserDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetHiddenIdentities($names: [String!]!) {\n    setHiddenIdentities(names: $names) {\n      id\n      hiddenIdentities\n    }\n  }\n"): typeof import('./graphql').SetHiddenIdentitiesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription UserChanged {\n    userChanged {\n      action\n      userId\n      username\n      user {\n        ...UserFields\n      }\n    }\n  }\n"): typeof import('./graphql').UserChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment VPNTunnelFields on VPNTunnel {\n    id\n    operationId\n    operationName\n    routes\n    sessionId\n    sessionNumber\n    taskId\n    openedBy\n    openedByName\n    openedAt\n    listening\n    clients\n    open\n    streams\n    stopsAt\n  }\n"): typeof import('./graphql').VpnTunnelFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query VPNTunnels($operationId: ID, $search: String, $first: Int, $after: String) {\n    vpnTunnels(operationId: $operationId, search: $search, first: $first, after: $after) {\n      edges {\n        node {\n          ...VPNTunnelFields\n        }\n        cursor\n      }\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').VpnTunnelsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription VPNTunnelChanged($operationId: ID) {\n    vpnTunnelChanged(operationId: $operationId) {\n      action\n      id\n      operationId\n      tunnel {\n        ...VPNTunnelFields\n      }\n    }\n  }\n"): typeof import('./graphql').VpnTunnelChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentTreeFields on WikiDocument {\n    id\n    # operationId is required so per-parent cache writes (revealPath,\n    # ensureWikiTree) can key on the row's *actual* operation rather than\n    # trusting whichever operationId the caller had in scope at fetch time.\n    # Without it, opening a /wiki/<operationDocId> URL while the Public tab\n    # is active silently pollutes the Public children cache with operation\n    # rows — sidebar then renders the wrong tree under Public.\n    operationId\n    parentDocumentId\n    title\n    emoji\n    icon\n    color\n    sortOrder\n    childCount\n    hasContent\n    kind\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    lastUpdatedAt\n    updatedAt\n  }\n"): typeof import('./graphql').WikiDocumentTreeFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentLiteFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    isTemplate\n    deletedAt\n  }\n"): typeof import('./graphql').WikiDocumentLiteFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentBacklinkFields on WikiDocument {\n    id\n    title\n    emoji\n    icon\n    color\n    kind\n    updatedAt\n    ancestors { id title emoji icon color kind isDeleted }\n  }\n"): typeof import('./graphql').WikiDocumentBacklinkFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentFields on WikiDocument {\n    id\n    operationId\n    parentDocumentId\n    ancestors { id title emoji icon color kind isDeleted }\n    title\n    kind\n    content\n    emoji\n    color\n    icon\n    sortOrder\n    isTemplate\n    sourceTemplateId\n    checklistTotal\n    checklistRequired\n    checklistAnswered\n    pageType\n    tags\n    status\n    createdBy { id username }\n    lastUpdatedBy { id username }\n    lastUpdatedAt\n    lastBackupAt\n    createdAt\n    updatedAt\n  }\n"): typeof import('./graphql').WikiDocumentFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentBackupListFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    trigger\n    description\n    contentLength\n    createdBy { id username }\n    createdAt\n  }\n"): typeof import('./graphql').WikiDocumentBackupListFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentBackupDetailFields on WikiDocumentBackup {\n    id\n    documentId\n    title\n    kind\n    content\n    contentLength\n    trigger\n    description\n    createdBy { id username }\n    createdAt\n  }\n"): typeof import('./graphql').WikiDocumentBackupDetailFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WikiDocumentVisitListFields on WikiDocumentVisit {\n    id\n    visitedAt\n    document {\n      id\n      title\n      emoji\n      icon\n      color\n      kind\n      ancestors { id title emoji icon color kind isDeleted }\n    }\n  }\n"): typeof import('./graphql').WikiDocumentVisitListFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentTree($operationId: ID!) {\n    wikiDocumentTree(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentTreeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiTemplates($operationId: ID!) {\n    wikiTemplates(operationId: $operationId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n"): typeof import('./graphql').WikiTemplatesDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentMarkdown($id: ID!) {\n    wikiDocumentMarkdown(id: $id)\n  }\n"): typeof import('./graphql').WikiDocumentMarkdownDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDrawingScene($id: ID!) {\n    wikiDrawingScene(id: $id)\n  }\n"): typeof import('./graphql').WikiDrawingSceneDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentChildren($operationId: ID!, $parentDocumentId: ID) {\n    wikiDocumentChildren(\n      operationId: $operationId\n      parentDocumentId: $parentDocumentId\n    ) {\n      ...WikiDocumentTreeFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentChildrenDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentTreeRevealPath($documentId: ID!) {\n    wikiDocumentTreeRevealPath(documentId: $documentId) {\n      ...WikiDocumentTreeFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentTreeRevealPathDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentDescendantIds($documentId: ID!) {\n    wikiDocumentDescendantIds(documentId: $documentId)\n  }\n"): typeof import('./graphql').WikiDocumentDescendantIdsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentTrashCount($operationId: ID!) {\n    wikiDocumentTrashCount(operationId: $operationId)\n  }\n"): typeof import('./graphql').WikiDocumentTrashCountDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocument($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiRecentDocuments(\n    $operationId: ID!\n    $sortBy: WikiDocumentSortField\n    $first: Int\n    $after: String\n  ) {\n    wikiDocuments(\n      operationId: $operationId\n      sortBy: $sortBy\n      first: $first\n      after: $after\n    ) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdAt\n          updatedAt\n          lastUpdatedAt\n          createdBy { id username }\n          lastUpdatedBy { id username }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').WikiRecentDocumentsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiSearch(\n    $operationId: ID!\n    $scope: ID\n    $query: String!\n    $first: Int\n    $after: String\n  ) {\n    wikiSearch(\n      operationId: $operationId\n      scope: $scope\n      query: $query\n      first: $first\n      after: $after\n    ) {\n      hits: nodes {\n        document {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          parentDocumentId\n          ancestors { id title emoji icon color kind isDeleted }\n          createdBy { id username }\n        }\n        snippet\n        matchRanges { start end }\n        score\n      }\n      total: totalCount\n      pageInfo {\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n"): typeof import('./graphql').WikiSearchDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentLite($id: ID!) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentLiteDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentPreview($id: ID!, $excerptLength: Int) {\n    wikiDocument(id: $id) {\n      ...WikiDocumentLiteFields\n      excerpt(maxLength: $excerptLength)\n      hasContent\n      kind\n      childCount\n      updatedAt\n      ancestors {\n        id\n        title\n        emoji\n        icon\n        color\n        isDeleted\n      }\n    }\n  }\n"): typeof import('./graphql').WikiDocumentPreviewDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentBacklinks($documentId: ID!) {\n    wikiDocumentBacklinks(documentId: $documentId) {\n      ...WikiDocumentBacklinkFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentBacklinksDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentTrash($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentTrash(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          id\n          title\n          emoji\n          icon\n          color\n          kind\n          deletedAt\n          deletedBy { id username }\n          createdAt\n          ancestors { id title emoji icon color kind isDeleted }\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').WikiDocumentTrashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentBackups($documentId: ID!, $first: Int, $after: String) {\n    wikiDocumentBackups(documentId: $documentId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentBackupListFields\n        }\n        cursor\n      }\n      pageInfo { hasNextPage endCursor }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').WikiDocumentBackupsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentBackupDetail($id: ID!) {\n    wikiDocumentBackup(id: $id) {\n      ...WikiDocumentBackupDetailFields\n    }\n  }\n"): typeof import('./graphql').WikiDocumentBackupDetailDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentPresence($documentId: ID!) {\n    wikiDocumentPresence(documentId: $documentId) {\n      documentId\n      activeEditors { userId username connectedAt }\n    }\n  }\n"): typeof import('./graphql').WikiDocumentPresenceDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentHistory($operationId: ID!, $first: Int, $after: String) {\n    wikiDocumentHistory(operationId: $operationId, first: $first, after: $after) {\n      edges {\n        node {\n          ...WikiDocumentVisitListFields\n        }\n      }\n      totalCount\n    }\n  }\n"): typeof import('./graphql').WikiDocumentHistoryDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateWikiDocument($operationId: ID!, $input: CreateWikiDocumentInput!) {\n    createWikiDocument(operationId: $operationId, input: $input) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      createdBy { id username }\n      createdAt updatedAt\n    }\n  }\n"): typeof import('./graphql').CreateWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateWikiDocument($id: ID!, $input: UpdateWikiDocumentInput!) {\n    updateWikiDocument(id: $id, input: $input) {\n      id title emoji color icon sortOrder\n      parentDocumentId\n      pageType tags status\n      updatedAt\n    }\n  }\n"): typeof import('./graphql').UpdateWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ReorderWikiDocumentSiblings($input: ReorderWikiDocumentSiblingsInput!) {\n    reorderWikiDocumentSiblings(input: $input) {\n      id sortOrder parentDocumentId updatedAt\n    }\n  }\n"): typeof import('./graphql').ReorderWikiDocumentSiblingsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteWikiDocument($id: ID!) {\n    deleteWikiDocument(id: $id)\n  }\n"): typeof import('./graphql').DeleteWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DuplicateWikiDocument($id: ID!, $withChildren: Boolean) {\n    duplicateWikiDocument(id: $id, withChildren: $withChildren) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      createdAt updatedAt\n    }\n  }\n"): typeof import('./graphql').DuplicateWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetWikiDocumentTemplate($id: ID!, $isTemplate: Boolean!) {\n    setWikiDocumentTemplate(id: $id, isTemplate: $isTemplate) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n      isTemplate\n      updatedAt\n    }\n  }\n"): typeof import('./graphql').SetWikiDocumentTemplateDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation InstantiateTemplate(\n    $templateId: ID!\n    $targetOperationId: ID!\n    $parentDocumentId: ID\n    $title: String\n    $emoji: String\n    $icon: String\n    $color: String\n  ) {\n    instantiateTemplate(\n      templateId: $templateId\n      targetOperationId: $targetOperationId\n      parentDocumentId: $parentDocumentId\n      title: $title\n      emoji: $emoji\n      icon: $icon\n      color: $color\n    ) {\n      id operationId title emoji color icon sortOrder\n      parentDocumentId\n      isTemplate\n      sourceTemplateId\n      checklistTotal\n      checklistRequired\n      checklistAnswered\n      createdAt updatedAt\n    }\n  }\n"): typeof import('./graphql').InstantiateTemplateDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RestoreWikiDocument($id: ID!, $cascade: Boolean) {\n    restoreWikiDocument(id: $id, cascade: $cascade) {\n      id operationId title emoji icon color sortOrder\n      parentDocumentId\n    }\n  }\n"): typeof import('./graphql').RestoreWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query WikiDocumentTrashedDescendants($documentId: ID!) {\n    wikiDocumentTrashedDescendants(documentId: $documentId) {\n      id title emoji icon color kind\n    }\n  }\n"): typeof import('./graphql').WikiDocumentTrashedDescendantsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation PermanentlyDeleteWikiDocument($id: ID!) {\n    permanentlyDeleteWikiDocument(id: $id)\n  }\n"): typeof import('./graphql').PermanentlyDeleteWikiDocumentDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation EmptyWikiDocumentTrash($operationId: ID!) {\n    emptyWikiDocumentTrash(operationId: $operationId)\n  }\n"): typeof import('./graphql').EmptyWikiDocumentTrashDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateWikiDocumentBackup($documentId: ID!, $description: String) {\n    createWikiDocumentBackup(documentId: $documentId, description: $description) {\n      id documentId title trigger description\n      createdBy { id username }\n      createdAt\n    }\n  }\n"): typeof import('./graphql').CreateWikiDocumentBackupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation RestoreWikiDocumentBackup($documentId: ID!, $backupId: ID!) {\n    restoreWikiDocumentBackup(documentId: $documentId, backupId: $backupId) {\n      id title content\n    }\n  }\n"): typeof import('./graphql').RestoreWikiDocumentBackupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteWikiDocumentBackup($id: ID!) {\n    deleteWikiDocumentBackup(id: $id)\n  }\n"): typeof import('./graphql').DeleteWikiDocumentBackupDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation TrackWikiDocumentVisit($documentId: ID!) {\n    trackWikiDocumentVisit(documentId: $documentId) {\n      id\n      visitedAt\n    }\n  }\n"): typeof import('./graphql').TrackWikiDocumentVisitDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription WikiDocumentChanged($operationId: ID!) {\n    wikiDocumentChanged(operationId: $operationId) {\n      action\n      documentId\n      operationId\n      parentDocumentId\n      previousParentDocumentId\n    }\n  }\n"): typeof import('./graphql').WikiDocumentChangedDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  subscription WikiDocumentPresenceChanged($operationId: ID!) {\n    wikiDocumentPresenceChanged(operationId: $operationId) {\n      documentId operationId userId username action\n    }\n  }\n"): typeof import('./graphql').WikiDocumentPresenceChangedDocument;


export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}
