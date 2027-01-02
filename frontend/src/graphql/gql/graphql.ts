/* eslint-disable */
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core';
export type Maybe<T> = T | null;
export type InputMaybe<T> = T | null | undefined;
export type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
export type MakeOptional<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]?: Maybe<T[SubKey]> };
export type MakeMaybe<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]: Maybe<T[SubKey]> };
export type MakeEmpty<T extends { [key: string]: unknown }, K extends keyof T> = { [_ in K]?: never };
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
/** All built-in and custom scalars, mapped to their actual values */
export type Scalars = {
  ID: { input: string; output: string; }
  String: { input: string; output: string; }
  Boolean: { input: boolean; output: boolean; }
  Int: { input: number; output: number; }
  Float: { input: number; output: number; }
  DateTime: { input: string; output: string; }
  JSON: { input: unknown; output: unknown; }
};

export type ApiKey = {
  createdAt: Scalars['DateTime']['output'];
  enabled: Scalars['Boolean']['output'];
  expiresAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  keyId: Scalars['String']['output'];
  lastUsedAt?: Maybe<Scalars['DateTime']['output']>;
  readOnly: Scalars['Boolean']['output'];
  updatedAt: Scalars['DateTime']['output'];
};

export type ApiKeyInput = {
  expiresAt?: InputMaybe<Scalars['DateTime']['input']>;
  readOnly?: InputMaybe<Scalars['Boolean']['input']>;
};

export type ApiKeyWithSecret = {
  apiKey: ApiKey;
  token: Scalars['String']['output'];
};

export type AgentAction = {
  agentKeyId: Scalars['ID']['output'];
  agentName: Scalars['String']['output'];
  arguments: Scalars['String']['output'];
  durationMs: Scalars['Int']['output'];
  error?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  occurredAt: Scalars['DateTime']['output'];
  operation?: Maybe<Operation>;
  operationId?: Maybe<Scalars['ID']['output']>;
  outcome: AgentActionOutcome;
  tool: Scalars['String']['output'];
  write: Scalars['Boolean']['output'];
};

export type AgentActionConnection = {
  edges: Array<AgentActionEdge>;
  nodes: Array<AgentAction>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type AgentActionEdge = {
  cursor: Scalars['String']['output'];
  node: AgentAction;
};

export type AgentActionOutcome =
  | 'ERROR'
  | 'OK'
  | 'REFUSED';

export type AgentActivityEvent = {
  agentKeyId: Scalars['ID']['output'];
  agentLabel: Scalars['String']['output'];
  agentName: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  outcome: Scalars['String']['output'];
  ownerUserId: Scalars['ID']['output'];
  summary: Scalars['String']['output'];
  tool: Scalars['String']['output'];
  write: Scalars['Boolean']['output'];
};

export type AgentActivitySummary = {
  actions: Scalars['Int']['output'];
  agentKeyId: Scalars['ID']['output'];
  agentName: Scalars['String']['output'];
  lastSeen: Scalars['DateTime']['output'];
  operations: Scalars['Int']['output'];
};

export type AgentKey = {
  allowCommands: Scalars['Boolean']['output'];
  allowTunnels: Scalars['Boolean']['output'];
  allowWrites: Scalars['Boolean']['output'];
  approveCommands: Scalars['Boolean']['output'];
  commands: Array<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  enabled: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  keyId: Scalars['String']['output'];
  lastUsedAt?: Maybe<Scalars['DateTime']['output']>;
  maxRole: OperationRole;
  name: Scalars['String']['output'];
  operationScopes: Array<Operation>;
  updatedAt: Scalars['DateTime']['output'];
};

export type AgentKeyWithSecret = {
  agentKey: AgentKey;
  token: Scalars['String']['output'];
};

export type BindConnection = {
  agentless: Scalars['Boolean']['output'];
  delegatedOnly: Scalars['Boolean']['output'];
  fields: Array<ModuleField>;
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  name: Scalars['String']['output'];
  place: Scalars['Int']['output'];
  problem?: Maybe<Scalars['String']['output']>;
  version: Scalars['Int']['output'];
};

export type Build = {
  allowNewSessions: Scalars['Boolean']['output'];
  artifact?: Maybe<BuildArtifact>;
  bindConnections: Array<BindConnection>;
  bundledInto: Array<BuildSummary>;
  cancelledBy?: Maybe<ModuleActor>;
  codec?: Maybe<Scalars['JSON']['output']>;
  commandLoader: Scalars['Boolean']['output'];
  commands: Array<Scalars['String']['output']>;
  compression?: Maybe<Scalars['String']['output']>;
  connectionDescriptions: Array<Scalars['String']['output']>;
  connections: Scalars['JSON']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  crypto?: Maybe<Scalars['JSON']['output']>;
  deadline: Scalars['String']['output'];
  description: Scalars['String']['output'];
  envelope: Scalars['String']['output'];
  error?: Maybe<BuildError>;
  errorCodes: Array<BuildExitCode>;
  factoryVersion?: Maybe<Scalars['String']['output']>;
  failover: Scalars['JSON']['output'];
  finishedAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  inputs: Array<BuildInputRef>;
  instance?: Maybe<Scalars['String']['output']>;
  kind: Scalars['String']['output'];
  log?: Maybe<Scalars['String']['output']>;
  maxTasks?: Maybe<Scalars['Int']['output']>;
  moduleName: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  persistedSession?: Maybe<Scalars['ID']['output']>;
  pinnedInstance?: Maybe<Scalars['String']['output']>;
  platform: Scalars['String']['output'];
  recipeSnapshot?: Maybe<BuildRecipeSnapshot>;
  request?: Maybe<Scalars['String']['output']>;
  schemaVersion: Scalars['Int']['output'];
  sidecars: Array<BuildSidecar>;
  stages: Array<BuildStage>;
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  state: BuildState;
  target: Scalars['String']['output'];
  uniqueErrorCodes: Scalars['Boolean']['output'];
  values: Scalars['JSON']['output'];
  warnings: Array<Scalars['String']['output']>;
};

export type BuildArtifact = {
  deleted: Scalars['Boolean']['output'];
  filename: Scalars['String']['output'];
  format: Scalars['String']['output'];
  mediaType?: Maybe<Scalars['String']['output']>;
  metadata: Scalars['JSON']['output'];
  metadataFields: Array<ModuleField>;
  platform: Scalars['String']['output'];
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  traits: Array<Scalars['String']['output']>;
};

export type BuildArtifactAccepts = {
  excludeTraits: Array<Scalars['String']['output']>;
  formats: Array<Scalars['String']['output']>;
  metadata: Array<Scalars['String']['output']>;
  platforms: Array<Scalars['String']['output']>;
  traits: Array<Scalars['String']['output']>;
};

export type BuildArtifactAcceptsInput = {
  excludeTraits?: InputMaybe<Array<Scalars['String']['input']>>;
  formats?: InputMaybe<Array<Scalars['String']['input']>>;
  metadata?: InputMaybe<Array<Scalars['String']['input']>>;
  platforms?: InputMaybe<Array<Scalars['String']['input']>>;
  traits?: InputMaybe<Array<Scalars['String']['input']>>;
};

export type BuildChannel = {
  kinds: Array<BuildChannelKind>;
  moduleName: Scalars['String']['output'];
  num?: Maybe<Scalars['Int']['output']>;
  versions: Array<Scalars['Int']['output']>;
};

export type BuildChannelKind = {
  fields: Array<ModuleField>;
  kind: Scalars['String']['output'];
};

export type BuildChannelVersions = {
  kinds: Array<Scalars['String']['output']>;
  moduleName: Scalars['String']['output'];
  versions: Array<Scalars['Int']['output']>;
};

export type BuildCommand = {
  action?: Maybe<Scalars['String']['output']>;
  apiScopes: Array<Scalars['String']['output']>;
  composite: Scalars['Boolean']['output'];
  default: Scalars['Boolean']['output'];
  description?: Maybe<Scalars['String']['output']>;
  dynamicAddTargets: Array<Scalars['String']['output']>;
  dynamicRemoveTargets: Array<Scalars['String']['output']>;
  factory: Scalars['Boolean']['output'];
  id: Scalars['String']['output'];
  kinds: Array<Scalars['String']['output']>;
  label: Scalars['String']['output'];
  legacy: Scalars['Boolean']['output'];
  op: Scalars['Int']['output'];
  params: Array<ModuleField>;
  platforms: Array<Scalars['String']['output']>;
  postprocess: Scalars['Boolean']['output'];
  preprocess: Scalars['Boolean']['output'];
  required: Scalars['Boolean']['output'];
  result?: Maybe<Scalars['String']['output']>;
  rowActions: Array<TableRowAction>;
  schedulable: Scalars['Boolean']['output'];
  serves: Array<BuildServe>;
  stoppable: Scalars['Boolean']['output'];
  targets: Array<Scalars['String']['output']>;
  uses: Array<Scalars['String']['output']>;
  wireParams: Array<ModuleField>;
};

export type BuildConnection = {
  edges: Array<BuildEdge>;
  nodes: Array<Build>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type BuildConnectionInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  failover?: InputMaybe<Scalars['JSON']['input']>;
  kind?: InputMaybe<Scalars['String']['input']>;
  moduleName: Scalars['String']['input'];
  name?: InputMaybe<Scalars['String']['input']>;
  settings?: InputMaybe<Scalars['JSON']['input']>;
  values?: InputMaybe<Scalars['JSON']['input']>;
};

export type BuildEdge = {
  cursor: Scalars['String']['output'];
  node: Build;
};

export type BuildError = {
  code: Scalars['String']['output'];
  message: Scalars['String']['output'];
};

export type BuildErrorCode = {
  code: Scalars['Int']['output'];
  description?: Maybe<Scalars['String']['output']>;
  fixed: Scalars['Boolean']['output'];
  label: Scalars['String']['output'];
};

export type BuildEvent = {
  build?: Maybe<Build>;
  buildId: Scalars['ID']['output'];
  deleted: Scalars['Boolean']['output'];
  operationId: Scalars['ID']['output'];
};

export type BuildExitCode = {
  code: Scalars['Int']['output'];
  description?: Maybe<Scalars['String']['output']>;
  exitCode: Scalars['Int']['output'];
  fixed: Scalars['Boolean']['output'];
  label: Scalars['String']['output'];
};

export type BuildFile = {
  createdAt: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
  mediaType?: Maybe<Scalars['String']['output']>;
  name: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  uploadedBy: ModuleActor;
};

export type BuildHelloHook = {
  apiScopes: Array<Scalars['String']['output']>;
  rehello: Scalars['Boolean']['output'];
  required: Scalars['Boolean']['output'];
  timeout: Scalars['String']['output'];
};

export type BuildInput = {
  commandLoader?: InputMaybe<Scalars['Boolean']['input']>;
  commands?: InputMaybe<Array<Scalars['String']['input']>>;
  compression?: InputMaybe<Scalars['Boolean']['input']>;
  connections?: InputMaybe<Array<BuildConnectionInput>>;
  description: Scalars['String']['input'];
  failover?: InputMaybe<Scalars['JSON']['input']>;
  inputs?: InputMaybe<Scalars['JSON']['input']>;
  instance?: InputMaybe<Scalars['String']['input']>;
  maxTasks?: InputMaybe<Scalars['Int']['input']>;
  moduleName: Scalars['String']['input'];
  newPersistedSession?: InputMaybe<Scalars['Boolean']['input']>;
  persistedSession?: InputMaybe<Scalars['ID']['input']>;
  platform?: InputMaybe<Scalars['String']['input']>;
  target: Scalars['String']['input'];
  uniqueErrorCodes?: InputMaybe<Scalars['Boolean']['input']>;
  values: Scalars['JSON']['input'];
};

export type BuildInputRef = {
  buildDeleted: Scalars['Boolean']['output'];
  buildId?: Maybe<Scalars['ID']['output']>;
  description: Scalars['String']['output'];
  fileId?: Maybe<Scalars['ID']['output']>;
  filename: Scalars['String']['output'];
  format: Scalars['String']['output'];
  key: Scalars['String']['output'];
  mediaType?: Maybe<Scalars['String']['output']>;
  metadata: Scalars['JSON']['output'];
  metadataFields: Array<ModuleField>;
  moduleName: Scalars['String']['output'];
  platform: Scalars['String']['output'];
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  source: Scalars['String']['output'];
  target: Scalars['String']['output'];
  traits: Array<Scalars['String']['output']>;
};

export type BuildLog = {
  cursor: Scalars['Int']['output'];
  lines: Array<BuildLogLine>;
  live: Scalars['Boolean']['output'];
  more: Scalars['Boolean']['output'];
  trimmed: Scalars['Int']['output'];
};

export type BuildLogLine = {
  at?: Maybe<Scalars['DateTime']['output']>;
  missing?: Maybe<Scalars['Int']['output']>;
  step?: Maybe<Scalars['String']['output']>;
  text: Scalars['String']['output'];
};

export type BuildMatchInput = {
  formats?: InputMaybe<Array<Scalars['String']['input']>>;
  kinds?: InputMaybe<Array<Scalars['String']['input']>>;
  moduleNames?: InputMaybe<Array<Scalars['String']['input']>>;
  platforms?: InputMaybe<Array<Scalars['String']['input']>>;
  search?: InputMaybe<Scalars['String']['input']>;
  states?: InputMaybe<Array<BuildState>>;
  targets?: InputMaybe<Array<Scalars['String']['input']>>;
  traits?: InputMaybe<Array<Scalars['String']['input']>>;
};

export type BuildProblem = {
  key?: Maybe<Scalars['String']['output']>;
  message: Scalars['String']['output'];
};

export type BuildRecipe = {
  createdAt: Scalars['DateTime']['output'];
  description: Scalars['String']['output'];
  edges: Array<BuildRecipeEdge>;
  id: Scalars['ID']['output'];
  name: Scalars['String']['output'];
  nodes: Array<BuildRecipeNode>;
  ownerUserId: Scalars['ID']['output'];
  ownerUsername: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
};

export type BuildRecipeEdge = {
  askFileName: Scalars['Boolean']['output'];
  fileName: Scalars['String']['output'];
  id: Scalars['String']['output'];
  position: Scalars['Int']['output'];
  sourceNodeId: Scalars['String']['output'];
  targetNodeId: Scalars['String']['output'];
  targetSlot: Scalars['String']['output'];
};

export type BuildRecipeEdgeFileNameInput = {
  edgeId: Scalars['String']['input'];
  fileName: Scalars['String']['input'];
};

export type BuildRecipeEdgeInput = {
  askFileName?: InputMaybe<Scalars['Boolean']['input']>;
  fileName?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['String']['input'];
  position?: InputMaybe<Scalars['Int']['input']>;
  sourceNodeId: Scalars['String']['input'];
  targetNodeId: Scalars['String']['input'];
  targetSlot: Scalars['String']['input'];
};

export type BuildRecipeExternalInput = {
  buildId?: InputMaybe<Scalars['ID']['input']>;
  fileId?: InputMaybe<Scalars['ID']['input']>;
  filename?: InputMaybe<Scalars['String']['input']>;
  metadata?: InputMaybe<Scalars['JSON']['input']>;
  platform?: InputMaybe<Scalars['String']['input']>;
};

export type BuildRecipeInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  edges: Array<BuildRecipeEdgeInput>;
  name: Scalars['String']['input'];
  nodes: Array<BuildRecipeNodeInput>;
};

export type BuildRecipeNode = {
  accepts?: Maybe<BuildArtifactAccepts>;
  allowFiles: Scalars['Boolean']['output'];
  askCommands: Scalars['Boolean']['output'];
  askFields: Array<Scalars['String']['output']>;
  commandLoader?: Maybe<Scalars['Boolean']['output']>;
  commands?: Maybe<Array<Scalars['String']['output']>>;
  compression?: Maybe<Scalars['Boolean']['output']>;
  failover?: Maybe<Scalars['JSON']['output']>;
  id: Scalars['String']['output'];
  kind: Scalars['String']['output'];
  label: Scalars['String']['output'];
  maxTasks?: Maybe<Scalars['Int']['output']>;
  moduleName: Scalars['String']['output'];
  platform: Scalars['String']['output'];
  positionX: Scalars['Float']['output'];
  positionY: Scalars['Float']['output'];
  schemaVersion: Scalars['Int']['output'];
  target: Scalars['String']['output'];
  uniqueErrorCodes?: Maybe<Scalars['Boolean']['output']>;
  values: Scalars['JSON']['output'];
};

export type BuildRecipeNodeInput = {
  accepts?: InputMaybe<BuildArtifactAcceptsInput>;
  allowFiles?: InputMaybe<Scalars['Boolean']['input']>;
  askCommands?: InputMaybe<Scalars['Boolean']['input']>;
  askFields?: InputMaybe<Array<Scalars['String']['input']>>;
  commandLoader?: InputMaybe<Scalars['Boolean']['input']>;
  commands?: InputMaybe<Array<Scalars['String']['input']>>;
  compression?: InputMaybe<Scalars['Boolean']['input']>;
  failover?: InputMaybe<Scalars['JSON']['input']>;
  id: Scalars['String']['input'];
  kind: Scalars['String']['input'];
  label?: InputMaybe<Scalars['String']['input']>;
  maxTasks?: InputMaybe<Scalars['Int']['input']>;
  moduleName?: InputMaybe<Scalars['String']['input']>;
  platform?: InputMaybe<Scalars['String']['input']>;
  positionX?: InputMaybe<Scalars['Float']['input']>;
  positionY?: InputMaybe<Scalars['Float']['input']>;
  schemaVersion?: InputMaybe<Scalars['Int']['input']>;
  target?: InputMaybe<Scalars['String']['input']>;
  uniqueErrorCodes?: InputMaybe<Scalars['Boolean']['input']>;
  values?: InputMaybe<Scalars['JSON']['input']>;
};

export type BuildRecipeNodeRunInput = {
  commands?: InputMaybe<Array<Scalars['String']['input']>>;
  connections?: InputMaybe<Array<BuildConnectionInput>>;
  input?: InputMaybe<BuildRecipeExternalInput>;
  instance?: InputMaybe<Scalars['String']['input']>;
  newPersistedSession?: InputMaybe<Scalars['Boolean']['input']>;
  nodeId: Scalars['String']['input'];
  persistedSession?: InputMaybe<Scalars['ID']['input']>;
  platform?: InputMaybe<Scalars['String']['input']>;
  values?: InputMaybe<Scalars['JSON']['input']>;
};

export type BuildRecipeRunResult = {
  bundleBuild: Build;
  minionBuilds: Array<Build>;
};

export type BuildRecipeSnapshot = {
  edges: Array<BuildRecipeEdge>;
  nodes: Array<BuildRecipeNode>;
  recipeId?: Maybe<Scalars['ID']['output']>;
  recipeName: Scalars['String']['output'];
};

export type BuildSchema = {
  channels: Array<BuildChannel>;
  commands: Array<BuildCommand>;
  compression: Array<Scalars['String']['output']>;
  crypto?: Maybe<Scalars['String']['output']>;
  dynamicCommands: DynamicCommandsPolicy;
  errorCodes: Array<BuildErrorCode>;
  errorCodesPerBuild: Scalars['Boolean']['output'];
  factoryCommands: Array<BuildCommand>;
  failover: Scalars['Boolean']['output'];
  fields: Array<ModuleField>;
  helloHook?: Maybe<BuildHelloHook>;
  maxTasks: Scalars['Boolean']['output'];
  metadata: Array<ModuleField>;
  persistedSessions: Scalars['Boolean']['output'];
  targets: Array<BuildTarget>;
  version: Scalars['Int']['output'];
};

export type BuildServe = {
  kinds: Array<Scalars['String']['output']>;
  moduleName: Scalars['String']['output'];
  versions: Array<Scalars['Int']['output']>;
};

export type BuildSidecar = {
  filename: Scalars['String']['output'];
  key: Scalars['String']['output'];
  mediaType?: Maybe<Scalars['String']['output']>;
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
};

export type BuildStage = {
  core: Scalars['Boolean']['output'];
  finishedAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['String']['output'];
  label: Scalars['String']['output'];
  message?: Maybe<Scalars['String']['output']>;
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  state: BuildStageState;
};

export type BuildStageState =
  | 'CANCELLED'
  | 'FAILED'
  | 'PENDING'
  | 'RUNNING'
  | 'SKIPPED'
  | 'SUCCEEDED';

export type BuildState =
  | 'BUILDING'
  | 'CANCELLED'
  | 'FAILED'
  | 'QUEUED'
  | 'SUCCEEDED';

export type BuildSummary = {
  createdAt: Scalars['DateTime']['output'];
  description: Scalars['String']['output'];
  filename?: Maybe<Scalars['String']['output']>;
  format?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  platform: Scalars['String']['output'];
  state: BuildState;
  target: Scalars['String']['output'];
};

export type BuildTarget = {
  channels: Array<BuildChannelVersions>;
  crypto?: Maybe<Scalars['String']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  dynamicCommands: DynamicCommandsPolicy;
  envelope: Scalars['String']['output'];
  fields: Array<ModuleField>;
  format: Scalars['String']['output'];
  hasCommandLoader: Scalars['Boolean']['output'];
  helloHook?: Maybe<BuildHelloHook>;
  id: Scalars['String']['output'];
  inputs: Array<BuildTargetInput>;
  kind: Scalars['String']['output'];
  label: Scalars['String']['output'];
  metadata: Array<ModuleField>;
  optionalTraits: Array<Scalars['String']['output']>;
  platformFrom?: Maybe<Scalars['String']['output']>;
  platforms: Array<Scalars['String']['output']>;
  traits: Array<Scalars['String']['output']>;
};

export type BuildTargetInput = {
  acceptFiles: Array<Scalars['String']['output']>;
  accepts?: Maybe<BuildArtifactAccepts>;
  allowFiles: Scalars['Boolean']['output'];
  description?: Maybe<Scalars['String']['output']>;
  fileMetadata: Array<ModuleField>;
  key: Scalars['String']['output'];
  label: Scalars['String']['output'];
  maxFileSize: Scalars['Int']['output'];
  maxItems: Scalars['Int']['output'];
  multiple: Scalars['Boolean']['output'];
  requireBuildFilename: Scalars['Boolean']['output'];
  required: Scalars['Boolean']['output'];
};

export type BulkDeleted = {
  deleted: Scalars['Int']['output'];
  errors: Array<BulkError>;
};

export type BulkError = {
  code: Scalars['String']['output'];
  index: Scalars['Int']['output'];
  message: Scalars['String']['output'];
};

export type BulkImportHashesInput = {
  comment?: InputMaybe<Scalars['String']['input']>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  text: Scalars['String']['input'];
};

export type BulkImportHashesResult = {
  added: Scalars['Int']['output'];
  hashes: Array<Hash>;
  skipped: Scalars['Int']['output'];
};

export type ChangeTaskStageInput = {
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  stage: TaskStage;
  status?: InputMaybe<TaskStatus>;
  summary?: InputMaybe<Scalars['String']['input']>;
  taskId: Scalars['ID']['input'];
};

export type ChannelEndpoint = {
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  name: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  problems: Array<ChannelEndpointProblem>;
  revision: Scalars['Int']['output'];
  schemaChanged: Scalars['Boolean']['output'];
  schemaVersion: Scalars['Int']['output'];
  slug: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
  updatedBy: ModuleActor;
  values: Scalars['JSON']['output'];
};

export type ChannelEndpointConnection = {
  edges: Array<ChannelEndpointEdge>;
  nodes: Array<ChannelEndpoint>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ChannelEndpointEdge = {
  cursor: Scalars['String']['output'];
  node: ChannelEndpoint;
};

export type ChannelEndpointInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  kind: Scalars['String']['input'];
  name: Scalars['String']['input'];
  slug?: InputMaybe<Scalars['String']['input']>;
  values: Scalars['JSON']['input'];
};

export type ChannelEndpointProblem = {
  key?: Maybe<Scalars['String']['output']>;
  message: Scalars['String']['output'];
};

export type ChannelKind = {
  icon: Scalars['String']['output'];
  iconLight: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  schema: ModuleConnectionSchema;
};

export type ComposeEndState =
  | 'cancelled'
  | 'done'
  | 'failed'
  | 'refused';

export type CreateAgentKeyInput = {
  allowCommands?: Scalars['Boolean']['input'];
  allowTunnels?: Scalars['Boolean']['input'];
  allowWrites?: Scalars['Boolean']['input'];
  approveCommands?: Scalars['Boolean']['input'];
  commands?: InputMaybe<Array<Scalars['String']['input']>>;
  maxRole: OperationRole;
  name: Scalars['String']['input'];
  operationScopes?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type CreateCredentialInput = {
  algorithm?: InputMaybe<Scalars['String']['input']>;
  certificate?: InputMaybe<Scalars['String']['input']>;
  expiresAt?: InputMaybe<Scalars['DateTime']['input']>;
  hash?: InputMaybe<Scalars['String']['input']>;
  hex?: InputMaybe<Scalars['String']['input']>;
  key?: InputMaybe<Scalars['String']['input']>;
  keys?: InputMaybe<Array<CredentialKeyInput>>;
  name: Scalars['String']['input'];
  passphrase?: InputMaybe<Scalars['String']['input']>;
  password?: InputMaybe<Scalars['String']['input']>;
  privateKey?: InputMaybe<Scalars['String']['input']>;
  properties?: InputMaybe<Array<CredentialPropertyInput>>;
  realm?: InputMaybe<Scalars['String']['input']>;
  service?: InputMaybe<Scalars['String']['input']>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  ticket?: InputMaybe<Scalars['String']['input']>;
  type: CredentialType;
  username?: InputMaybe<Scalars['String']['input']>;
  validity?: InputMaybe<CredentialValidity>;
};

export type CreateCustomTimelineEventInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  occurredAt: Scalars['DateTime']['input'];
};

export type CreateHashInput = {
  comment?: InputMaybe<Scalars['String']['input']>;
  credentialId?: InputMaybe<Scalars['ID']['input']>;
  status?: InputMaybe<HashStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  value: Scalars['String']['input'];
};

export type CreateMachineInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  hostname: Scalars['String']['input'];
  icon?: InputMaybe<Scalars['String']['input']>;
  interfaces?: InputMaybe<Array<NetworkInterfaceInput>>;
  logins?: InputMaybe<Array<LoginInput>>;
  os?: InputMaybe<Scalars['String']['input']>;
  routes?: InputMaybe<Array<RouteInput>>;
};

export type CreateOperationInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
};

export type CreateTaskInput = {
  assigneeIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  credentialReferenceIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  description?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  operationId: Scalars['ID']['input'];
  profitDescription?: InputMaybe<Scalars['String']['input']>;
  profitScore: Scalars['Int']['input'];
  riskDescription?: InputMaybe<Scalars['String']['input']>;
  riskScore: Scalars['Int']['input'];
  stage?: InputMaybe<TaskStage>;
  status?: InputMaybe<TaskStatus>;
  summary?: InputMaybe<Scalars['String']['input']>;
  wikiReferenceIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type CreateUserInput = {
  active?: InputMaybe<Scalars['Boolean']['input']>;
  password: Scalars['String']['input'];
  roles: Array<Scalars['String']['input']>;
  username: Scalars['String']['input'];
};

export type CreateWikiDocumentInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  content?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  kind?: InputMaybe<WikiDocumentKind>;
  pageType?: InputMaybe<Scalars['String']['input']>;
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
  sortOrder?: InputMaybe<Scalars['String']['input']>;
  status?: InputMaybe<WikiDocumentStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  title: Scalars['String']['input'];
};

export type Credential = {
  algorithm: Scalars['String']['output'];
  backlinkCount: Scalars['Int']['output'];
  backlinks: Array<WikiDocument>;
  certificate: Scalars['String']['output'];
  comments: Array<CredentialComment>;
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  expiresAt?: Maybe<Scalars['DateTime']['output']>;
  hash: Scalars['String']['output'];
  hex: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  key: Scalars['String']['output'];
  keys: Array<CredentialKey>;
  legacyType?: Maybe<Scalars['String']['output']>;
  name: Scalars['String']['output'];
  operation: Operation;
  operationId: Scalars['ID']['output'];
  passphrase: Scalars['String']['output'];
  password: Scalars['String']['output'];
  privateKey: Scalars['String']['output'];
  properties: Array<CredentialProperty>;
  realm: Scalars['String']['output'];
  rev: Scalars['Int']['output'];
  service: Scalars['String']['output'];
  sourceHashes: Array<Hash>;
  tags: Array<Scalars['String']['output']>;
  taskBacklinks: Array<Task>;
  ticket: Scalars['String']['output'];
  type: CredentialType;
  updatedAt: Scalars['DateTime']['output'];
  usage: CredentialUsage;
  username: Scalars['String']['output'];
  validity: CredentialValidity;
  viewerCanModerateComments: Scalars['Boolean']['output'];
};

export type CredentialComment = {
  author?: Maybe<User>;
  createdAt: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
  text: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
};

export type CredentialConnection = {
  edges: Array<CredentialEdge>;
  nodes: Array<Credential>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type CredentialEdge = {
  cursor: Scalars['String']['output'];
  node: Credential;
};

export type CredentialEndpointUse = {
  accept: Array<CredentialType>;
  id: Scalars['ID']['output'];
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  name: Scalars['String']['output'];
};

export type CredentialEvent = {
  action: EventAction;
  credential?: Maybe<Credential>;
  credentialId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
};

export type CredentialField =
  | 'ALGORITHM'
  | 'CERTIFICATE'
  | 'EXPIRES_AT'
  | 'HASH'
  | 'HEX'
  | 'KEY'
  | 'KEYS'
  | 'PASSPHRASE'
  | 'PASSWORD'
  | 'PRIVATE_KEY'
  | 'REALM'
  | 'SERVICE'
  | 'TICKET'
  | 'USERNAME';

export type CredentialFieldKind =
  | 'BLOB'
  | 'DATETIME'
  | 'KEY_LIST'
  | 'SECRET'
  | 'TEXT';

export type CredentialFieldSpec = {
  field: CredentialField;
  hint: Scalars['String']['output'];
  kind: CredentialFieldKind;
  label: Scalars['String']['output'];
  required: Scalars['Boolean']['output'];
};

export type CredentialKey = {
  content: Scalars['String']['output'];
  name: Scalars['String']['output'];
};

export type CredentialKeyInput = {
  content: Scalars['String']['input'];
  name: Scalars['String']['input'];
};

export type CredentialLogin = {
  accepted: Scalars['Boolean']['output'];
  at: Scalars['DateTime']['output'];
};

export type CredentialProperty = {
  name: Scalars['String']['output'];
  value: Scalars['String']['output'];
};

export type CredentialPropertyInput = {
  name: Scalars['String']['input'];
  value: Scalars['String']['input'];
};

export type CredentialSearchField =
  | 'ALGORITHM'
  | 'HASH'
  | 'HEX'
  | 'NAME'
  | 'PASSWORD'
  | 'PROPERTIES'
  | 'REALM'
  | 'SERVICE'
  | 'USERNAME';

export type CredentialSortField =
  | 'CREATED_AT'
  | 'NAME'
  | 'USERNAME';

export type CredentialTargetUse = {
  accept: Array<CredentialType>;
  buildId: Scalars['ID']['output'];
  id: Scalars['ID']['output'];
  kind: Scalars['String']['output'];
  login?: Maybe<CredentialLogin>;
  moduleName: Scalars['String']['output'];
  name: Scalars['String']['output'];
};

export type CredentialType =
  | 'CERTIFICATE'
  | 'HASH'
  | 'HEX'
  | 'KEY'
  | 'OTHER'
  | 'PLAINTEXT'
  | 'TICKET';

export type CredentialTypeSpec = {
  description: Scalars['String']['output'];
  fields: Array<CredentialFieldSpec>;
  label: Scalars['String']['output'];
  type: CredentialType;
};

export type CredentialUsage = {
  builds: Scalars['Int']['output'];
  endpoints: Array<CredentialEndpointUse>;
  targets: Array<CredentialTargetUse>;
  tasks: Scalars['Int']['output'];
};

export type CredentialValidity =
  | 'INVALID'
  | 'UNKNOWN'
  | 'VALID';

export type CredentialsCreated = {
  credentials: Array<Credential>;
  errors: Array<BulkError>;
};

export type DeleteFsSnapshotTreeResult = {
  deletedEntries: Scalars['Int']['output'];
  deletedFiles: Scalars['Int']['output'];
};

export type DeleteRegSnapshotTreeResult = {
  deletedKeys: Scalars['Int']['output'];
  deletedValues: Scalars['Int']['output'];
};

export type DistributionChannel = {
  fields: Array<ModuleField>;
  icon: Scalars['String']['output'];
  iconLight: Scalars['String']['output'];
  instance: Scalars['ID']['output'];
  moduleName: Scalars['String']['output'];
  status: Scalars['String']['output'];
  summary: Array<Scalars['String']['output']>;
};

export type DistributionChannelEvent = {
  instance: Scalars['ID']['output'];
  status: Scalars['String']['output'];
};

export type DistributionOutcome =
  | 'GRANTED'
  | 'REFUSED';

export type DistributionRecord = {
  address: Scalars['String']['output'];
  channel: Scalars['String']['output'];
  channelKind: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  details: Scalars['JSON']['output'];
  downloadsLeft?: Maybe<Scalars['Int']['output']>;
  fileId?: Maybe<Scalars['ID']['output']>;
  fileName: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  outcome: DistributionOutcome;
  reason?: Maybe<DistributionRefusal>;
  reasonDetail?: Maybe<Scalars['String']['output']>;
  strategyId: Scalars['ID']['output'];
};

export type DistributionRecordChannelFacet = {
  channel: Scalars['String']['output'];
  channelKind: Scalars['String']['output'];
  records: Scalars['Int']['output'];
};

export type DistributionRecordConnection = {
  edges: Array<DistributionRecordEdge>;
  nodes: Array<DistributionRecord>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type DistributionRecordEdge = {
  cursor: Scalars['String']['output'];
  node: DistributionRecord;
};

export type DistributionRecordFacets = {
  channels: Array<DistributionRecordChannelFacet>;
  files: Array<DistributionRecordFileFacet>;
};

export type DistributionRecordFileFacet = {
  fileId: Scalars['ID']['output'];
  fileName: Scalars['String']['output'];
  records: Scalars['Int']['output'];
};

export type DistributionRefusal =
  | 'CHANNEL_NOT_REGISTERED'
  | 'EXPIRED'
  | 'INACTIVE'
  | 'NO_DISTRIBUTION'
  | 'NO_FILES'
  | 'OTHER_CHANNEL'
  | 'RULES'
  | 'USED_UP';

export type DistributionRolling =
  | 'IN_TURN'
  | 'LEAST_DOWNLOADED'
  | 'RANDOM'
  | 'SEQUENTIAL';

export type DistributionRule = {
  op: DistributionRuleOp;
  path: Scalars['String']['output'];
  value: Scalars['String']['output'];
};

export type DistributionRuleInput = {
  op: DistributionRuleOp;
  path: Scalars['String']['input'];
  value?: InputMaybe<Scalars['String']['input']>;
};

export type DistributionRuleOp =
  | 'CONTAINS'
  | 'ENDS_WITH'
  | 'EQUALS'
  | 'IN_NETWORK'
  | 'MATCHES'
  | 'MISSING'
  | 'NOT_CONTAINS'
  | 'NOT_ENDS_WITH'
  | 'NOT_EQUALS'
  | 'NOT_IN_NETWORK'
  | 'NOT_MATCHES'
  | 'NOT_STARTS_WITH'
  | 'PRESENT'
  | 'STARTS_WITH';

export type DistributionRulesMatch =
  | 'ALL'
  | 'ANY';

export type DistributionStrategy = {
  active: Scalars['Boolean']['output'];
  activeUntil?: Maybe<Scalars['DateTime']['output']>;
  availableDownloads: Scalars['Int']['output'];
  channel: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  distributor?: Maybe<DistributionChannel>;
  files: Array<DistributionStrategyFile>;
  granted: Scalars['Int']['output'];
  groupId: Scalars['ID']['output'];
  id: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
  params: Scalars['JSON']['output'];
  perFile?: Maybe<Scalars['Int']['output']>;
  problems: Array<DistributionStrategyProblem>;
  rolling: DistributionRolling;
  rules: Array<DistributionRule>;
  rulesMatch: DistributionRulesMatch;
  state: DistributionStrategyState;
  updatedAt: Scalars['DateTime']['output'];
};

export type DistributionStrategyFile = {
  file?: Maybe<OperationFile>;
  fileId: Scalars['ID']['output'];
  grants: Scalars['Int']['output'];
};

export type DistributionStrategyInput = {
  active: Scalars['Boolean']['input'];
  activeUntil?: InputMaybe<Scalars['DateTime']['input']>;
  availableDownloads: Scalars['Int']['input'];
  channel: Scalars['String']['input'];
  fileIds: Array<Scalars['ID']['input']>;
  params?: InputMaybe<Scalars['JSON']['input']>;
  perFile?: InputMaybe<Scalars['Int']['input']>;
  rolling?: DistributionRolling;
  rules?: InputMaybe<Array<DistributionRuleInput>>;
  rulesMatch?: InputMaybe<DistributionRulesMatch>;
};

export type DistributionStrategyPatch = {
  active?: InputMaybe<Scalars['Boolean']['input']>;
  activeUntil?: InputMaybe<Scalars['DateTime']['input']>;
  availableDownloads?: InputMaybe<Scalars['Int']['input']>;
  channel?: InputMaybe<Scalars['String']['input']>;
  fileIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  params?: InputMaybe<Scalars['JSON']['input']>;
  perFile?: InputMaybe<Scalars['Int']['input']>;
  rolling?: InputMaybe<DistributionRolling>;
  rules?: InputMaybe<Array<DistributionRuleInput>>;
  rulesMatch?: InputMaybe<DistributionRulesMatch>;
};

export type DistributionStrategyProblem = {
  key?: Maybe<Scalars['String']['output']>;
  message: Scalars['String']['output'];
};

export type DistributionStrategyState =
  | 'ACTIVE'
  | 'EXPIRED'
  | 'INACTIVE'
  | 'USED_UP';

export type DynamicCommandsPolicy = {
  add: Scalars['Boolean']['output'];
  remove: Scalars['Boolean']['output'];
  removePrepare: Scalars['Boolean']['output'];
};

export type EnrichSessionMachineInput = {
  hostname?: InputMaybe<Scalars['String']['input']>;
  interfaces?: InputMaybe<Array<NetworkInterfaceInput>>;
  logins?: InputMaybe<Array<LoginInput>>;
  os?: InputMaybe<Scalars['String']['input']>;
  rawText?: InputMaybe<Scalars['String']['input']>;
  routes?: InputMaybe<Array<RouteInput>>;
};

export type EventAction =
  | 'CREATED'
  | 'DELETED'
  | 'UPDATED';

export type FactoryInstance = {
  commands: Array<Scalars['String']['output']>;
  current: Scalars['Boolean']['output'];
  dev: Scalars['Boolean']['output'];
  instance: Scalars['String']['output'];
  schema: BuildSchema;
  schemaVersion: Scalars['Int']['output'];
  version: Scalars['String']['output'];
};

export type FactoryKind = {
  icon: Scalars['String']['output'];
  iconLight: Scalars['String']['output'];
  instances: Array<FactoryInstance>;
  moduleName: Scalars['String']['output'];
  schema: BuildSchema;
};

export type FsChange = {
  folder: Scalars['String']['output'];
};

export type FsEntry = {
  downloaded: Array<FsTransfer>;
  goneAt?: Maybe<Scalars['DateTime']['output']>;
  goneBy?: Maybe<FsTaskRef>;
  goneHow?: Maybe<Scalars['String']['output']>;
  group?: Maybe<Scalars['String']['output']>;
  hidden: Scalars['Boolean']['output'];
  known: Scalars['Boolean']['output'];
  listErr?: Maybe<Scalars['String']['output']>;
  listErrAt?: Maybe<Scalars['DateTime']['output']>;
  listErrBy?: Maybe<FsTaskRef>;
  listedAt?: Maybe<Scalars['DateTime']['output']>;
  listedBy?: Maybe<FsTaskRef>;
  mode?: Maybe<Scalars['String']['output']>;
  modified?: Maybe<Scalars['Int']['output']>;
  name: Scalars['String']['output'];
  owner?: Maybe<Scalars['String']['output']>;
  parent?: Maybe<Scalars['String']['output']>;
  path: Scalars['String']['output'];
  seenAt?: Maybe<Scalars['DateTime']['output']>;
  seenBy?: Maybe<FsTaskRef>;
  sep: Scalars['String']['output'];
  size?: Maybe<Scalars['Int']['output']>;
  streamed: Array<FsTransfer>;
  target?: Maybe<Scalars['String']['output']>;
  type: Scalars['String']['output'];
  uploaded: Array<FsTransfer>;
  volume?: Maybe<FsVolume>;
};

export type FsEntryPage = {
  folder?: Maybe<FsEntry>;
  nodes: Array<FsEntry>;
  pageInfo: PageInfo;
};

export type FsMachine = {
  key: Scalars['String']['output'];
  networkHosts: Array<Scalars['String']['output']>;
  sessions: Array<FsMachineSession>;
  shareCredentials: Array<FsShareCredential>;
};

export type FsMachineSession = {
  archived: Scalars['Boolean']['output'];
  connKind?: Maybe<Scalars['String']['output']>;
  connected: Scalars['Boolean']['output'];
  host?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  lastSeenAt?: Maybe<Scalars['DateTime']['output']>;
  lateAt?: Maybe<Scalars['DateTime']['output']>;
  lostAt?: Maybe<Scalars['DateTime']['output']>;
  number: Scalars['Int']['output'];
  state: Scalars['String']['output'];
  user?: Maybe<Scalars['String']['output']>;
};

export type FsShareCredential = {
  credentialId?: Maybe<Scalars['ID']['output']>;
  credentialName?: Maybe<Scalars['String']['output']>;
  path: Scalars['String']['output'];
};

export type FsTaskRef = {
  number: Scalars['Int']['output'];
  sessionId: Scalars['ID']['output'];
  taskId: Scalars['ID']['output'];
  user?: Maybe<Scalars['String']['output']>;
};

export type FsTransfer = {
  at: Scalars['DateTime']['output'];
  by?: Maybe<Scalars['ID']['output']>;
  fileId?: Maybe<Scalars['ID']['output']>;
  sha256?: Maybe<Scalars['String']['output']>;
  size: Scalars['Int']['output'];
  stream: Scalars['Boolean']['output'];
  taskId: Scalars['ID']['output'];
};

export type FsVolume = {
  device?: Maybe<Scalars['String']['output']>;
  free?: Maybe<Scalars['Int']['output']>;
  fs?: Maybe<Scalars['String']['output']>;
  kind: Scalars['String']['output'];
  label?: Maybe<Scalars['String']['output']>;
  noMedia: Scalars['Boolean']['output'];
  readOnly: Scalars['Boolean']['output'];
  seenAt: Scalars['DateTime']['output'];
  seenBy: FsTaskRef;
  size?: Maybe<Scalars['Int']['output']>;
};

export type Hash = {
  backlinkCount: Scalars['Int']['output'];
  backlinks: Array<WikiDocument>;
  comment: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  credential?: Maybe<Credential>;
  credentialId?: Maybe<Scalars['ID']['output']>;
  id: Scalars['ID']['output'];
  operation: Operation;
  operationId: Scalars['ID']['output'];
  rev: Scalars['Int']['output'];
  status: HashStatus;
  tags: Array<Scalars['String']['output']>;
  updatedAt: Scalars['DateTime']['output'];
  value: Scalars['String']['output'];
};

export type HashConnection = {
  edges: Array<HashEdge>;
  nodes: Array<Hash>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type HashEdge = {
  cursor: Scalars['String']['output'];
  node: Hash;
};

export type HashEvent = {
  action: EventAction;
  hash?: Maybe<Hash>;
  hashId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
};

export type HashStatus =
  | 'CRACKED'
  | 'CRACKING'
  | 'FAILED'
  | 'NOT_PROCESSED'
  | 'QUEUED';

export type IconUsageInput = {
  count: Scalars['Int']['input'];
  lastUsedAt: Scalars['DateTime']['input'];
  name: Scalars['String']['input'];
};

export type ImportLocalPreferencesInput = {
  frequentIcons: Array<IconUsageInput>;
  recentOperationIds: Array<Scalars['ID']['input']>;
};

export type IssuedModuleCredential = {
  credential: ModuleCredential;
  password: Scalars['String']['output'];
  vhost: Scalars['String']['output'];
};

export type Login = {
  count: Scalars['Int']['output'];
  from: Scalars['String']['output'];
  lastSeen: Scalars['String']['output'];
  tty: Scalars['String']['output'];
  user: Scalars['String']['output'];
};

export type LoginInput = {
  count?: InputMaybe<Scalars['Int']['input']>;
  from?: InputMaybe<Scalars['String']['input']>;
  lastSeen?: InputMaybe<Scalars['String']['input']>;
  tty?: InputMaybe<Scalars['String']['input']>;
  user: Scalars['String']['input'];
};

export type Machine = {
  color: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  description: Scalars['String']['output'];
  emoji: Scalars['String']['output'];
  hostname: Scalars['String']['output'];
  icon: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  interfaces: Array<NetworkInterface>;
  logins: Array<Login>;
  machineKey?: Maybe<Scalars['String']['output']>;
  operation: Operation;
  operationId: Scalars['ID']['output'];
  os: Scalars['String']['output'];
  rev: Scalars['Int']['output'];
  routes: Array<Route>;
  updatedAt: Scalars['DateTime']['output'];
};

export type MachineConnection = {
  edges: Array<MachineEdge>;
  nodes: Array<Machine>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MachineEdge = {
  cursor: Scalars['String']['output'];
  node: Machine;
};

export type MachineEvent = {
  action: EventAction;
  machine?: Maybe<Machine>;
  machineId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
};

export type MachineImport = {
  command?: Maybe<Scalars['String']['output']>;
  commandError?: Maybe<Scalars['String']['output']>;
  errorCount: Scalars['Int']['output'];
  hostname: Scalars['String']['output'];
  interfaces: Array<MachineImportInterface>;
  lines: Array<MachineImportLine>;
  logins: Array<MachineImportLogin>;
  routes: Array<MachineImportRoute>;
  skippedCount: Scalars['Int']['output'];
  usedCount: Scalars['Int']['output'];
};

export type MachineImportInterface = {
  addresses: Array<Scalars['String']['output']>;
  mac: Scalars['String']['output'];
  name: Scalars['String']['output'];
};

export type MachineImportLine = {
  error?: Maybe<Scalars['String']['output']>;
  raw: Scalars['String']['output'];
  segments: Array<MachineImportSegment>;
};

export type MachineImportLogin = {
  count: Scalars['Int']['output'];
  from: Scalars['String']['output'];
  lastSeen: Scalars['String']['output'];
  tty: Scalars['String']['output'];
  user: Scalars['String']['output'];
};

export type MachineImportRole =
  | 'error'
  | 'skipped'
  | 'used';

export type MachineImportRoute = {
  destination: Scalars['String']['output'];
  gateway: Scalars['String']['output'];
  interface: Scalars['String']['output'];
};

export type MachineImportSegment = {
  role: MachineImportRole;
  text: Scalars['String']['output'];
};

export type MachineSortField =
  | 'CREATED_AT'
  | 'HOSTNAME'
  | 'OS';

export type MachinesCreated = {
  errors: Array<BulkError>;
  machines: Array<Machine>;
};

export type MarkHashCrackedInput = {
  credentialId?: InputMaybe<Scalars['ID']['input']>;
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  newCredential?: InputMaybe<CreateCredentialInput>;
};

export type Minion = {
  commands: Array<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  id: Scalars['ID']['output'];
  moduleName: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  platform: Scalars['String']['output'];
  target: Scalars['String']['output'];
};

export type MinionComposeOwnEnd = {
  at: Scalars['DateTime']['output'];
  err?: Maybe<Scalars['String']['output']>;
  exit?: Maybe<Scalars['Int']['output']>;
  ok: Scalars['Boolean']['output'];
  state: ComposeEndState;
};

export type MinionComposite = {
  calls: Scalars['Int']['output'];
  ownArgs?: Maybe<Scalars['JSON']['output']>;
  ownEnd?: Maybe<MinionComposeOwnEnd>;
  ownOp?: Maybe<Scalars['String']['output']>;
  phase?: Maybe<Scalars['String']['output']>;
  silentSince?: Maybe<Scalars['DateTime']['output']>;
  status?: Maybe<Scalars['String']['output']>;
  stoppedAt?: Maybe<Scalars['DateTime']['output']>;
  subtasksEnded: Scalars['Int']['output'];
  subtasksUnderWay: Scalars['Int']['output'];
  timerAt?: Maybe<Scalars['DateTime']['output']>;
};

export type MinionConnChange = {
  at: Scalars['DateTime']['output'];
  from?: Maybe<Scalars['Int']['output']>;
  reason?: Maybe<Scalars['String']['output']>;
  to: Scalars['Int']['output'];
};

export type MinionConnection = {
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  params: Scalars['JSON']['output'];
  place: Scalars['Int']['output'];
  values: Scalars['JSON']['output'];
};

export type MinionDelegate = {
  carried: Scalars['Int']['output'];
  connections: Array<MinionDelegateConnection>;
  held: Scalars['Boolean']['output'];
  serves: Array<BuildServe>;
  stopIdle?: Maybe<Scalars['String']['output']>;
  usedAt?: Maybe<Scalars['DateTime']['output']>;
  waiting: Scalars['Int']['output'];
};

export type MinionDelegateConnection = {
  kind: Scalars['String']['output'];
  moduleName: Scalars['String']['output'];
  n: Scalars['Int']['output'];
  openedAt: Scalars['DateTime']['output'];
  peer?: Maybe<Scalars['String']['output']>;
  session?: Maybe<MinionSession>;
};

export type MinionDelegatesForInput = {
  kind: Scalars['String']['input'];
  moduleName: Scalars['String']['input'];
  version: Scalars['Int']['input'];
};

export type MinionFeedback = {
  at?: Maybe<Scalars['DateTime']['output']>;
  code?: Maybe<Scalars['String']['output']>;
  count: Scalars['Int']['output'];
  fromCore: Scalars['Boolean']['output'];
  id: Scalars['ID']['output'];
  ignored: Scalars['Boolean']['output'];
  level: MinionFeedbackLevel;
  msg: Scalars['String']['output'];
  receivedAt: Scalars['DateTime']['output'];
  taskId?: Maybe<Scalars['ID']['output']>;
  unread: Scalars['Boolean']['output'];
};

export type MinionFeedbackIgnore = {
  at: Scalars['DateTime']['output'];
  by: Scalars['ID']['output'];
  byName?: Maybe<Scalars['String']['output']>;
  code?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  msg?: Maybe<Scalars['String']['output']>;
};

export type MinionFeedbackLevel =
  | 'error'
  | 'info'
  | 'warning';

export type MinionFeedbackPage = {
  nodes: Array<MinionFeedback>;
  pageInfo: PageInfo;
};

export type MinionFile = {
  contentType?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  deletedAt?: Maybe<Scalars['DateTime']['output']>;
  deletedBy?: Maybe<Scalars['ID']['output']>;
  deletedByName?: Maybe<Scalars['String']['output']>;
  deletedReason?: Maybe<Scalars['String']['output']>;
  display?: Maybe<Scalars['String']['output']>;
  doneAt?: Maybe<Scalars['DateTime']['output']>;
  err?: Maybe<Scalars['String']['output']>;
  height?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  kind?: Maybe<Scalars['String']['output']>;
  machine?: Maybe<Scalars['String']['output']>;
  name: Scalars['String']['output'];
  received: Scalars['Int']['output'];
  sessionId?: Maybe<Scalars['ID']['output']>;
  sha256?: Maybe<Scalars['String']['output']>;
  size: Scalars['Int']['output'];
  state: MinionFileState;
  taskId?: Maybe<Scalars['ID']['output']>;
  thumb: Scalars['Boolean']['output'];
  width?: Maybe<Scalars['Int']['output']>;
};

export type MinionFilePage = {
  nodes: Array<MinionFile>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MinionFileState =
  | 'CANCELLED'
  | 'COMPLETE'
  | 'DELETED'
  | 'FAILED'
  | 'JOINING'
  | 'RECEIVING';

export type MinionFileString = {
  encoding: Scalars['String']['output'];
  length: Scalars['Int']['output'];
  offset: Scalars['Int']['output'];
  text: Scalars['String']['output'];
};

export type MinionFileStringPage = {
  done: Scalars['Boolean']['output'];
  next: Scalars['Int']['output'];
  nodes: Array<MinionFileString>;
  pageInfo: PageInfo;
  readTo: Scalars['Int']['output'];
};

export type MinionIdentity = {
  credentialId?: Maybe<Scalars['ID']['output']>;
  domain?: Maybe<Scalars['String']['output']>;
  how?: Maybe<Scalars['String']['output']>;
  integrity?: Maybe<Scalars['String']['output']>;
  since: Scalars['DateTime']['output'];
  taskId?: Maybe<Scalars['ID']['output']>;
  user?: Maybe<Scalars['String']['output']>;
};

export type MinionIdentityEvent = {
  at: Scalars['DateTime']['output'];
  credentialId?: Maybe<Scalars['ID']['output']>;
  domain?: Maybe<Scalars['String']['output']>;
  how?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  integrity?: Maybe<Scalars['String']['output']>;
  scope: Scalars['String']['output'];
  taskId?: Maybe<Scalars['ID']['output']>;
  user?: Maybe<Scalars['String']['output']>;
};

export type MinionIdentityPage = {
  nodes: Array<MinionIdentityEvent>;
  pageInfo: PageInfo;
};

export type MinionListener = {
  bind: Scalars['String']['output'];
  bound?: Maybe<Scalars['String']['output']>;
  front: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  listen: Scalars['Int']['output'];
  listening: Scalars['Boolean']['output'];
  open: Scalars['Int']['output'];
  openedAt: Scalars['DateTime']['output'];
  openedBy: Scalars['ID']['output'];
  openedByName?: Maybe<Scalars['String']['output']>;
  operationId: Scalars['ID']['output'];
  operationName: Scalars['String']['output'];
  sessionId: Scalars['ID']['output'];
  sessionNumber: Scalars['Int']['output'];
  stopsAt?: Maybe<Scalars['DateTime']['output']>;
  streams: Scalars['Int']['output'];
  taskId: Scalars['ID']['output'];
  to?: Maybe<Scalars['String']['output']>;
  udp: Scalars['Boolean']['output'];
};

export type MinionListenerConnection = {
  edges: Array<MinionListenerEdge>;
  nodes: Array<MinionListener>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MinionListenerEdge = {
  cursor: Scalars['String']['output'];
  node: MinionListener;
};

export type MinionListenerEvent = {
  action: EventAction;
  id: Scalars['ID']['output'];
  listener?: Maybe<MinionListener>;
  operationId: Scalars['ID']['output'];
};

export type MinionOutputDecoding = {
  encoding: Scalars['String']['output'];
  name: Scalars['String']['output'];
  text: Scalars['String']['output'];
  unreadable: Scalars['Int']['output'];
};

export type MinionProcess = {
  arch?: Maybe<Scalars['String']['output']>;
  builtinMark: Scalars['Boolean']['output'];
  children: Scalars['Int']['output'];
  cmdline?: Maybe<Scalars['String']['output']>;
  context: Scalars['Boolean']['output'];
  cpuTime?: Maybe<Scalars['Int']['output']>;
  depth: Scalars['Int']['output'];
  guides: Array<Scalars['Boolean']['output']>;
  hidden: Scalars['Int']['output'];
  integrity?: Maybe<Scalars['String']['output']>;
  last: Scalars['Boolean']['output'];
  mark?: Maybe<MinionProcessMark>;
  memory?: Maybe<Scalars['Int']['output']>;
  minion: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  path?: Maybe<Scalars['String']['output']>;
  pid: Scalars['Int']['output'];
  ppid?: Maybe<Scalars['Int']['output']>;
  session?: Maybe<Scalars['Int']['output']>;
  started?: Maybe<Scalars['String']['output']>;
  state?: Maybe<Scalars['String']['output']>;
  stem: Scalars['Boolean']['output'];
  threads?: Maybe<Scalars['Int']['output']>;
  user?: Maybe<Scalars['String']['output']>;
  x?: Maybe<Scalars['JSON']['output']>;
};

export type MinionProcessConnection = {
  edges: Array<MinionProcessEdge>;
  hidden: Scalars['Int']['output'];
  nodes: Array<MinionProcess>;
  pageInfo: PageInfo;
  sep: Scalars['String']['output'];
  systemTrees: Scalars['Int']['output'];
  totalCount: Scalars['Int']['output'];
};

export type MinionProcessEdge = {
  cursor: Scalars['String']['output'];
  node: MinionProcess;
};

export type MinionProcessFold =
  | 'ALL'
  | 'NONE'
  | 'SYSTEM';

export type MinionProcessMark = {
  builtin: Scalars['Boolean']['output'];
  color?: Maybe<Scalars['String']['output']>;
  emoji?: Maybe<Scalars['String']['output']>;
  icon?: Maybe<Scalars['String']['output']>;
};

export type MinionProcessOrder =
  | 'CPU_TIME'
  | 'MEMORY'
  | 'NAME'
  | 'PID'
  | 'STARTED'
  | 'THREADS'
  | 'TREE'
  | 'USER';

export type MinionSession = {
  acting?: Maybe<MinionIdentity>;
  address?: Maybe<Scalars['String']['output']>;
  addressPicked: Scalars['Boolean']['output'];
  addrs: Array<Scalars['String']['output']>;
  arch: Scalars['String']['output'];
  archived: Scalars['Boolean']['output'];
  awaitingApproval: Scalars['Int']['output'];
  bindTarget?: Maybe<MinionTarget>;
  buildDescription: Scalars['String']['output'];
  buildId: Scalars['ID']['output'];
  codecDownSince?: Maybe<Scalars['DateTime']['output']>;
  commandLoader: Scalars['Boolean']['output'];
  commandsChangedAt?: Maybe<Scalars['DateTime']['output']>;
  conn?: Maybe<Scalars['Int']['output']>;
  connChanges: Array<MinionConnChange>;
  connCount: Scalars['Int']['output'];
  connKind?: Maybe<Scalars['String']['output']>;
  connected: Scalars['Boolean']['output'];
  connections: Array<MinionConnection>;
  connectionsChangedAt?: Maybe<Scalars['DateTime']['output']>;
  createdAt: Scalars['DateTime']['output'];
  description: Scalars['String']['output'];
  domain?: Maybe<Scalars['String']['output']>;
  feedbackAt?: Maybe<Scalars['DateTime']['output']>;
  feedbackErrors: Scalars['Int']['output'];
  feedbackIgnores: Array<MinionFeedbackIgnore>;
  feedbackIgnoresAt?: Maybe<Scalars['DateTime']['output']>;
  feedbackInfos: Scalars['Int']['output'];
  feedbackReadAt?: Maybe<Scalars['DateTime']['output']>;
  feedbackWarnings: Scalars['Int']['output'];
  folderId?: Maybe<Scalars['ID']['output']>;
  host?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  integrity?: Maybe<Scalars['String']['output']>;
  lastSeenAt?: Maybe<Scalars['DateTime']['output']>;
  lateAt?: Maybe<Scalars['DateTime']['output']>;
  lostAt?: Maybe<Scalars['DateTime']['output']>;
  machineId?: Maybe<Scalars['String']['output']>;
  mark?: Maybe<MinionSessionMark>;
  maxTasks?: Maybe<Scalars['Int']['output']>;
  maxTasksNotTaken?: Maybe<Scalars['Int']['output']>;
  maxTasksPending?: Maybe<Scalars['Int']['output']>;
  maxTasksSettable: Scalars['Boolean']['output'];
  moduleName: Scalars['String']['output'];
  number: Scalars['Int']['output'];
  operationId: Scalars['ID']['output'];
  os: Scalars['String']['output'];
  outputEncoding?: Maybe<Scalars['String']['output']>;
  peerAddress?: Maybe<Scalars['String']['output']>;
  peers: Array<MinionSessionPeer>;
  persisted: Scalars['Boolean']['output'];
  pid: Scalars['Int']['output'];
  platform: Scalars['String']['output'];
  proc?: Maybe<Scalars['String']['output']>;
  restartCount: Scalars['Int']['output'];
  restarts: Array<MinionSessionRestart>;
  rev: Scalars['Int']['output'];
  roundtripTime?: Maybe<Scalars['Int']['output']>;
  runningTasks: Scalars['Int']['output'];
  runningTunnels: Scalars['Int']['output'];
  sleepInterval?: Maybe<Scalars['Int']['output']>;
  sleepJitter?: Maybe<Scalars['Int']['output']>;
  staged: Scalars['Boolean']['output'];
  state: MinionSessionState;
  target: Scalars['String']['output'];
  user?: Maybe<Scalars['String']['output']>;
  version?: Maybe<Scalars['String']['output']>;
  via: Array<MinionSessionVia>;
  viaSince?: Maybe<Scalars['DateTime']['output']>;
  x?: Maybe<Scalars['JSON']['output']>;
};

export type MinionSessionCatalogCommand = {
  canLoad: Scalars['Boolean']['output'];
  canUnload: Scalars['Boolean']['output'];
  composite: Scalars['Boolean']['output'];
  description?: Maybe<Scalars['String']['output']>;
  id: Scalars['String']['output'];
  inBuild: Scalars['Boolean']['output'];
  label: Scalars['String']['output'];
  loaded: Scalars['Boolean']['output'];
  op: Scalars['Int']['output'];
  pendingAction?: Maybe<Scalars['String']['output']>;
  pendingTaskId?: Maybe<Scalars['ID']['output']>;
  required: Scalars['Boolean']['output'];
  unloadBlockedReason?: Maybe<Scalars['String']['output']>;
  uses: Array<Scalars['String']['output']>;
};

export type MinionSessionColumnWidth = {
  column: Scalars['String']['output'];
  px: Scalars['Int']['output'];
};

export type MinionSessionColumnWidthInput = {
  column: Scalars['String']['input'];
  px: Scalars['Int']['input'];
};

export type MinionSessionCommandCatalog = {
  commandLoader: Scalars['Boolean']['output'];
  commands: Array<MinionSessionCatalogCommand>;
  commandsChangedAt?: Maybe<Scalars['DateTime']['output']>;
  supportsAdd: Scalars['Boolean']['output'];
  supportsRemove: Scalars['Boolean']['output'];
};

export type MinionSessionConnection = {
  edges: Array<MinionSessionEdge>;
  nodes: Array<MinionSession>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MinionSessionEdge = {
  cursor: Scalars['String']['output'];
  node: MinionSession;
};

export type MinionSessionEvent = {
  action: EventAction;
  operationId: Scalars['ID']['output'];
  session?: Maybe<MinionSession>;
  sessionId: Scalars['ID']['output'];
};

export type MinionSessionFilter = {
  column: Scalars['String']['output'];
  from?: Maybe<Scalars['String']['output']>;
  max?: Maybe<Scalars['Float']['output']>;
  min?: Maybe<Scalars['Float']['output']>;
  op: MinionSessionFilterOp;
  seconds?: Maybe<Scalars['Int']['output']>;
  text?: Maybe<Scalars['String']['output']>;
  to?: Maybe<Scalars['String']['output']>;
  values?: Maybe<Array<Scalars['String']['output']>>;
};

export type MinionSessionFilterInput = {
  column: Scalars['String']['input'];
  from?: InputMaybe<Scalars['String']['input']>;
  max?: InputMaybe<Scalars['Float']['input']>;
  min?: InputMaybe<Scalars['Float']['input']>;
  op: MinionSessionFilterOp;
  seconds?: InputMaybe<Scalars['Int']['input']>;
  text?: InputMaybe<Scalars['String']['input']>;
  to?: InputMaybe<Scalars['String']['input']>;
  values?: InputMaybe<Array<Scalars['String']['input']>>;
};

export type MinionSessionFilterOp =
  | 'CONTAINS'
  | 'EMPTY'
  | 'EQUALS'
  | 'IN'
  | 'LATE'
  | 'LIVE'
  | 'LOST'
  | 'NEVER'
  | 'NOT_CONTAINS'
  | 'NOT_EMPTY'
  | 'NOT_IN'
  | 'OLDER_THAN'
  | 'RANGE'
  | 'WITHIN';

export type MinionSessionFolder = {
  color?: Maybe<Scalars['String']['output']>;
  emoji?: Maybe<Scalars['String']['output']>;
  icon?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  name: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  order: Scalars['Int']['output'];
  sessions: Scalars['Int']['output'];
};

export type MinionSessionFolderChoice = {
  folderId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
};

export type MinionSessionFolderChoiceInput = {
  folderId: Scalars['ID']['input'];
  operationId: Scalars['ID']['input'];
};

export type MinionSessionFolderInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
};

export type MinionSessionMark = {
  color?: Maybe<Scalars['String']['output']>;
  emoji?: Maybe<Scalars['String']['output']>;
  icon?: Maybe<Scalars['String']['output']>;
};

export type MinionSessionMarkInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
};

export type MinionSessionMatchInput = {
  archived?: InputMaybe<Scalars['Boolean']['input']>;
  filters?: InputMaybe<Array<MinionSessionFilterInput>>;
  folderId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};

export type MinionSessionPeer = {
  address: Scalars['String']['output'];
  count: Scalars['Int']['output'];
  firstSeen: Scalars['DateTime']['output'];
  lastSeen: Scalars['DateTime']['output'];
};

export type MinionSessionRestart = {
  at: Scalars['DateTime']['output'];
  buildId: Scalars['ID']['output'];
  host?: Maybe<Scalars['String']['output']>;
  machineId?: Maybe<Scalars['String']['output']>;
  pid: Scalars['Int']['output'];
};

export type MinionSessionSort = {
  column: Scalars['String']['output'];
  direction: SortDirection;
};

export type MinionSessionSortInput = {
  column: Scalars['String']['input'];
  direction: SortDirection;
};

export type MinionSessionSpan = {
  bind?: Maybe<Scalars['String']['output']>;
  bound?: Maybe<Scalars['String']['output']>;
  buildId?: Maybe<Scalars['ID']['output']>;
  channel?: Maybe<Scalars['String']['output']>;
  command?: Maybe<Scalars['String']['output']>;
  connKind?: Maybe<Scalars['String']['output']>;
  connPlace?: Maybe<Scalars['Int']['output']>;
  down?: Maybe<Scalars['Int']['output']>;
  downstream: Array<MinionSessionSpanPeer>;
  endedAt?: Maybe<Scalars['DateTime']['output']>;
  fromPlace?: Maybe<Scalars['Int']['output']>;
  host?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  intervalMs?: Maybe<Scalars['Int']['output']>;
  jitter?: Maybe<Scalars['Int']['output']>;
  kind: Scalars['String']['output'];
  lane: MinionSessionSpanLane;
  openedByName?: Maybe<Scalars['String']['output']>;
  pid?: Maybe<Scalars['Int']['output']>;
  point: Scalars['Boolean']['output'];
  port?: Maybe<Scalars['Int']['output']>;
  reason?: Maybe<Scalars['String']['output']>;
  routes: Array<Scalars['String']['output']>;
  serves: Array<Scalars['String']['output']>;
  startedAt: Scalars['DateTime']['output'];
  streams?: Maybe<Scalars['Int']['output']>;
  target?: Maybe<Scalars['String']['output']>;
  taskId?: Maybe<Scalars['ID']['output']>;
  tls: Scalars['Boolean']['output'];
  udp: Scalars['Boolean']['output'];
  up?: Maybe<Scalars['Int']['output']>;
  via: Array<MinionSessionVia>;
};

export type MinionSessionSpanLane =
  | 'ACTIVITY'
  | 'DELEGATION'
  | 'ROUTE'
  | 'STANDING'
  | 'TUNNEL';

export type MinionSessionSpanPeer = {
  number: Scalars['Int']['output'];
  sessionId: Scalars['ID']['output'];
};

export type MinionSessionState =
  | 'CLOSED'
  | 'OPEN'
  | 'RESERVED';

export type MinionSessionTimeline = {
  serverNow: Scalars['DateTime']['output'];
  sessionClosedAt?: Maybe<Scalars['DateTime']['output']>;
  sessionCreatedAt: Scalars['DateTime']['output'];
  sessionId: Scalars['ID']['output'];
  spans: Array<MinionSessionSpan>;
};

export type MinionSessionVia = {
  number: Scalars['Int']['output'];
  session?: Maybe<MinionSession>;
  sessionId: Scalars['ID']['output'];
  taskId: Scalars['ID']['output'];
};

export type MinionSessionsLayout = {
  columns: Array<Scalars['String']['output']>;
  consoleSplit?: Maybe<Scalars['Float']['output']>;
  filesSplit?: Maybe<Scalars['Float']['output']>;
  filters: Array<MinionSessionFilter>;
  folders: Array<MinionSessionFolderChoice>;
  paneParked: Scalars['Boolean']['output'];
  paneTextSize?: Maybe<Scalars['Int']['output']>;
  promptFx?: Maybe<Scalars['String']['output']>;
  sort?: Maybe<MinionSessionSort>;
  split?: Maybe<Scalars['Float']['output']>;
  widths: Array<MinionSessionColumnWidth>;
};

export type MinionSessionsLayoutInput = {
  columns: Array<Scalars['String']['input']>;
  consoleSplit?: InputMaybe<Scalars['Float']['input']>;
  filesSplit?: InputMaybe<Scalars['Float']['input']>;
  filters: Array<MinionSessionFilterInput>;
  folders?: InputMaybe<Array<MinionSessionFolderChoiceInput>>;
  paneParked?: InputMaybe<Scalars['Boolean']['input']>;
  paneTextSize?: InputMaybe<Scalars['Int']['input']>;
  promptFx?: InputMaybe<Scalars['String']['input']>;
  sort?: InputMaybe<MinionSessionSortInput>;
  split?: InputMaybe<Scalars['Float']['input']>;
  widths?: InputMaybe<Array<MinionSessionColumnWidthInput>>;
};

export type MinionStreamLink = {
  expiresAt: Scalars['DateTime']['output'];
  path: Scalars['String']['output'];
};

export type MinionStreamState =
  | 'CANCELLED'
  | 'DONE'
  | 'FAILED'
  | 'PAUSED'
  | 'STREAMING'
  | 'WAITING';

export type MinionTableColumn = {
  key: Scalars['String']['output'];
  label: Scalars['String']['output'];
  type: Scalars['String']['output'];
  unit?: Maybe<Scalars['String']['output']>;
};

export type MinionTableRow = {
  cells: Array<Maybe<Scalars['JSON']['output']>>;
  index: Scalars['Int']['output'];
};

export type MinionTableRowEdge = {
  cursor: Scalars['String']['output'];
  node: MinionTableRow;
};

export type MinionTarget = {
  buildDescription?: Maybe<Scalars['String']['output']>;
  buildId: Scalars['ID']['output'];
  calls: Scalars['Int']['output'];
  conn: Scalars['Int']['output'];
  connName?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  delegate?: Maybe<MinionSession>;
  delegateId?: Maybe<Scalars['ID']['output']>;
  failures: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  kind: Scalars['String']['output'];
  lastCallAt?: Maybe<Scalars['DateTime']['output']>;
  lastOkAt?: Maybe<Scalars['DateTime']['output']>;
  moduleName: Scalars['String']['output'];
  name: Scalars['String']['output'];
  nextCallAt?: Maybe<Scalars['DateTime']['output']>;
  operationId: Scalars['ID']['output'];
  policy?: Maybe<Scalars['String']['output']>;
  problems: Array<ChannelEndpointProblem>;
  retries: Scalars['Boolean']['output'];
  session?: Maybe<MinionSession>;
  sessionId?: Maybe<Scalars['ID']['output']>;
  state: Scalars['String']['output'];
  stateAt: Scalars['DateTime']['output'];
  stateDetail?: Maybe<Scalars['String']['output']>;
  unreachableSince?: Maybe<Scalars['DateTime']['output']>;
  updatedAt: Scalars['DateTime']['output'];
  values: Scalars['JSON']['output'];
};

export type MinionTargetConnection = {
  edges: Array<MinionTargetEdge>;
  nodes: Array<MinionTarget>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MinionTargetEdge = {
  cursor: Scalars['String']['output'];
  node: MinionTarget;
};

export type MinionTargetEvent = {
  action: EventAction;
  operationId: Scalars['ID']['output'];
  target?: Maybe<MinionTarget>;
  targetId: Scalars['ID']['output'];
};

export type MinionTargetInput = {
  delegateId?: InputMaybe<Scalars['ID']['input']>;
  policy?: InputMaybe<Scalars['String']['input']>;
  retries?: InputMaybe<Scalars['Boolean']['input']>;
  values: Scalars['JSON']['input'];
};

export type MinionTask = {
  ackedAt?: Maybe<Scalars['DateTime']['output']>;
  action?: Maybe<Scalars['String']['output']>;
  approvalUntil?: Maybe<Scalars['DateTime']['output']>;
  args?: Maybe<Scalars['JSON']['output']>;
  as?: Maybe<MinionIdentity>;
  cancelReason?: Maybe<Scalars['String']['output']>;
  cancelRequestedAt?: Maybe<Scalars['DateTime']['output']>;
  cleanup: Scalars['Boolean']['output'];
  command: Scalars['String']['output'];
  comments: Array<MinionTaskComment>;
  composite?: Maybe<MinionComposite>;
  connectionText?: Maybe<Scalars['String']['output']>;
  data?: Maybe<Scalars['JSON']['output']>;
  dataParts: Scalars['Int']['output'];
  dataProblem?: Maybe<Scalars['String']['output']>;
  dataSize: Scalars['Int']['output'];
  dataTruncated: Scalars['Boolean']['output'];
  decidedAt?: Maybe<Scalars['DateTime']['output']>;
  decidedBy?: Maybe<Scalars['ID']['output']>;
  decidedByName?: Maybe<Scalars['String']['output']>;
  delegate?: Maybe<MinionDelegate>;
  document: Scalars['String']['output'];
  doneAt?: Maybe<Scalars['DateTime']['output']>;
  err?: Maybe<Scalars['String']['output']>;
  exit?: Maybe<Scalars['Int']['output']>;
  factory?: Maybe<MinionTaskFactory>;
  feedback: Array<MinionFeedback>;
  feedbackErrors: Scalars['Int']['output'];
  feedbackIgnored: Scalars['Int']['output'];
  feedbackInfos: Scalars['Int']['output'];
  feedbackWarnings: Scalars['Int']['output'];
  file?: Maybe<MinionFile>;
  files: Array<MinionFile>;
  id: Scalars['ID']['output'];
  importantAt?: Maybe<Scalars['DateTime']['output']>;
  importantBy?: Maybe<Scalars['ID']['output']>;
  importantByName?: Maybe<Scalars['String']['output']>;
  issuedBy: Scalars['ID']['output'];
  issuedByAgent?: Maybe<Scalars['String']['output']>;
  issuedByName?: Maybe<Scalars['String']['output']>;
  line: Scalars['String']['output'];
  missingParts: Scalars['Int']['output'];
  ok?: Maybe<Scalars['Boolean']['output']>;
  operationId: Scalars['ID']['output'];
  output: Scalars['String']['output'];
  outputDecodings: Array<MinionOutputDecoding>;
  outputSize: Scalars['Int']['output'];
  outputTruncated: Scalars['Boolean']['output'];
  outputUtf8: Scalars['Boolean']['output'];
  parentId?: Maybe<Scalars['ID']['output']>;
  parts: Scalars['Int']['output'];
  queuedAt: Scalars['DateTime']['output'];
  recordings: Scalars['Int']['output'];
  result?: Maybe<Scalars['String']['output']>;
  resultDeletedAt?: Maybe<Scalars['DateTime']['output']>;
  resultDeletedBy?: Maybe<Scalars['ID']['output']>;
  resultDeletedByName?: Maybe<Scalars['String']['output']>;
  resultDeletedReason?: Maybe<Scalars['String']['output']>;
  resultOf?: Maybe<Scalars['ID']['output']>;
  rev: Scalars['Int']['output'];
  runFor?: Maybe<Scalars['String']['output']>;
  scheduledAt?: Maybe<Scalars['DateTime']['output']>;
  sendCount: Scalars['Int']['output'];
  sentAt?: Maybe<Scalars['DateTime']['output']>;
  sessionId: Scalars['ID']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  state: MinionTaskState;
  stopAt?: Maybe<Scalars['DateTime']['output']>;
  stream?: Maybe<MinionTaskStream>;
  subtaskAs?: Maybe<Scalars['String']['output']>;
  tunnel?: Maybe<MinionTunnel>;
  upload?: Maybe<MinionTaskUpload>;
};

export type MinionTaskComment = {
  authorAgent?: Maybe<Scalars['String']['output']>;
  authorId: Scalars['ID']['output'];
  authorName?: Maybe<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  id: Scalars['ID']['output'];
  text: Scalars['String']['output'];
};

export type MinionTaskEvent = {
  cells: Array<Maybe<Scalars['JSON']['output']>>;
  index: Scalars['Int']['output'];
  problem?: Maybe<Scalars['String']['output']>;
  received: Scalars['String']['output'];
  seq: Scalars['Int']['output'];
  time: Scalars['Int']['output'];
  type: Scalars['String']['output'];
};

export type MinionTaskEventConnection = {
  edges: Array<MinionTaskEventEdge>;
  nodes: Array<MinionTaskEvent>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type MinionTaskEventEdge = {
  cursor: Scalars['String']['output'];
  node: MinionTaskEvent;
};

export type MinionTaskEventSequence = {
  droppedByCore: Scalars['Int']['output'];
  droppedByMinion: Scalars['Int']['output'];
  problem?: Maybe<Scalars['String']['output']>;
  title?: Maybe<Scalars['String']['output']>;
  total: Scalars['Int']['output'];
  types: Array<MinionTaskEventType>;
  whole: Scalars['Boolean']['output'];
};

export type MinionTaskEventType = {
  fields: Array<MinionTableColumn>;
  key: Scalars['String']['output'];
  label: Scalars['String']['output'];
};

export type MinionTaskFactory = {
  acceptedAt?: Maybe<Scalars['DateTime']['output']>;
  instance?: Maybe<Scalars['String']['output']>;
  module: Scalars['String']['output'];
  reportAt?: Maybe<Scalars['DateTime']['output']>;
  resultAt?: Maybe<Scalars['DateTime']['output']>;
  waiting?: Maybe<Scalars['String']['output']>;
  waitingSince?: Maybe<Scalars['DateTime']['output']>;
};

export type MinionTaskPage = {
  nodes: Array<MinionTask>;
  pageInfo: PageInfo;
};

export type MinionTaskState =
  | 'AWAITING_APPROVAL'
  | 'CANCELLED'
  | 'COMPOSING'
  | 'DONE'
  | 'FACTORY'
  | 'FAILED'
  | 'POSTPROCESSING'
  | 'PREPROCESSING'
  | 'QUEUED'
  | 'RUNNING'
  | 'SCHEDULED'
  | 'SENT';

export type MinionTaskStream = {
  announcedAt: Scalars['DateTime']['output'];
  attachedAt?: Maybe<Scalars['DateTime']['output']>;
  delivered: Scalars['Int']['output'];
  from: Scalars['Int']['output'];
  name: Scalars['String']['output'];
  readerAt?: Maybe<Scalars['DateTime']['output']>;
  sent: Scalars['Int']['output'];
  sha256?: Maybe<Scalars['String']['output']>;
  size: Scalars['Int']['output'];
  state: MinionStreamState;
};

export type MinionTaskTable = {
  columns: Array<MinionTableColumn>;
  edges: Array<MinionTableRowEdge>;
  pageInfo: PageInfo;
  title?: Maybe<Scalars['String']['output']>;
  totalCount: Scalars['Int']['output'];
  whole: Scalars['Boolean']['output'];
};

export type MinionTaskUpload = {
  acked: Scalars['Int']['output'];
  attachedAt?: Maybe<Scalars['DateTime']['output']>;
  fileId: Scalars['ID']['output'];
  firstAckAt?: Maybe<Scalars['DateTime']['output']>;
  from: Scalars['Int']['output'];
  lastAckAt?: Maybe<Scalars['DateTime']['output']>;
  name: Scalars['String']['output'];
  received: Scalars['Int']['output'];
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  sized: Scalars['Boolean']['output'];
  state: MinionUploadState;
  stream: Scalars['Boolean']['output'];
  uploaderAt?: Maybe<Scalars['DateTime']['output']>;
  uploaderState?: Maybe<Scalars['String']['output']>;
};

export type MinionTasksQueued = {
  errors: Array<BulkError>;
  tasks: Array<MinionTask>;
};

export type MinionTunnel = {
  address?: Maybe<Scalars['String']['output']>;
  args?: Maybe<Scalars['String']['output']>;
  bind?: Maybe<Scalars['String']['output']>;
  bound?: Maybe<Scalars['String']['output']>;
  cap: Scalars['Int']['output'];
  cols?: Maybe<Scalars['Int']['output']>;
  desktop: Scalars['Boolean']['output'];
  down: Scalars['Int']['output'];
  front: Scalars['String']['output'];
  kept: Scalars['Int']['output'];
  listen?: Maybe<Scalars['Int']['output']>;
  listening: Scalars['Boolean']['output'];
  login?: Maybe<Scalars['String']['output']>;
  loginProblem?: Maybe<Scalars['String']['output']>;
  maxStreams: Scalars['Int']['output'];
  open: Scalars['Int']['output'];
  path?: Maybe<Scalars['String']['output']>;
  port: Scalars['Int']['output'];
  program?: Maybe<Scalars['String']['output']>;
  resendAfterMs?: Maybe<Scalars['Int']['output']>;
  reverse: Scalars['Boolean']['output'];
  routes?: Maybe<Array<Scalars['String']['output']>>;
  rows?: Maybe<Scalars['Int']['output']>;
  rttMs?: Maybe<Scalars['Int']['output']>;
  socksBind: Scalars['Boolean']['output'];
  source?: Maybe<Scalars['String']['output']>;
  stopsAt?: Maybe<Scalars['DateTime']['output']>;
  streams: Scalars['Int']['output'];
  timeoutMs: Scalars['Int']['output'];
  tls: Scalars['Boolean']['output'];
  to?: Maybe<Scalars['String']['output']>;
  udp?: Maybe<Scalars['Boolean']['output']>;
  up: Scalars['Int']['output'];
  vpnClients: Array<MinionVpnClient>;
};

export type MinionTunnelStream = {
  bound?: Maybe<Scalars['String']['output']>;
  came?: Maybe<Scalars['String']['output']>;
  client: Scalars['String']['output'];
  down: Scalars['Int']['output'];
  end?: Maybe<Scalars['String']['output']>;
  endedAt?: Maybe<Scalars['DateTime']['output']>;
  exit?: Maybe<Scalars['Int']['output']>;
  host: Scalars['String']['output'];
  kind?: Maybe<Scalars['String']['output']>;
  msg?: Maybe<Scalars['String']['output']>;
  openedAt: Scalars['DateTime']['output'];
  path?: Maybe<Scalars['String']['output']>;
  port: Scalars['Int']['output'];
  probes: Scalars['Int']['output'];
  program?: Maybe<Scalars['String']['output']>;
  resends: Scalars['Int']['output'];
  result?: Maybe<Scalars['String']['output']>;
  state: MinionTunnelStreamState;
  stream: Scalars['Int']['output'];
  terminal?: Maybe<Scalars['Boolean']['output']>;
  udp: Scalars['Boolean']['output'];
  up: Scalars['Int']['output'];
  windowDown: Scalars['Int']['output'];
  windowUp: Scalars['Int']['output'];
};

export type MinionTunnelStreamPage = {
  nodes: Array<MinionTunnelStream>;
  pageInfo: PageInfo;
};

export type MinionTunnelStreamState =
  | 'ENDED'
  | 'OPEN'
  | 'OPENING';

export type MinionUploadState =
  | 'CANCELLED'
  | 'DONE'
  | 'FAILED'
  | 'SENDING'
  | 'SENT'
  | 'WAITING';

export type MinionVpnClient = {
  arch: Scalars['String']['output'];
  connected: Scalars['Boolean']['output'];
  down: Scalars['Int']['output'];
  from: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  machine: Scalars['String']['output'];
  name: Scalars['String']['output'];
  open: Scalars['Int']['output'];
  os: Scalars['String']['output'];
  since: Scalars['DateTime']['output'];
  streams: Scalars['Int']['output'];
  up: Scalars['Int']['output'];
  user: Scalars['String']['output'];
  version: Scalars['String']['output'];
};

export type MinionVpnKey = {
  key: Scalars['String']['output'];
  lapsesAt: Scalars['DateTime']['output'];
};

export type Module = {
  blockReason: Scalars['String']['output'];
  blockedAt?: Maybe<Scalars['DateTime']['output']>;
  blockedBy?: Maybe<ModuleActor>;
  brokerAuth: Scalars['String']['output'];
  brokerUser: Scalars['String']['output'];
  build?: Maybe<BuildSchema>;
  connection?: Maybe<ModuleConnectionSchema>;
  credential?: Maybe<ModuleCredential>;
  declaredDeadAt?: Maybe<Scalars['DateTime']['output']>;
  deregisterReason: Scalars['String']['output'];
  deregisteredAt?: Maybe<Scalars['DateTime']['output']>;
  description: Scalars['String']['output'];
  icon: Scalars['String']['output'];
  iconLight: Scalars['String']['output'];
  instance: Scalars['ID']['output'];
  lastHeartbeatAt?: Maybe<Scalars['DateTime']['output']>;
  lastStatus: Scalars['String']['output'];
  management?: Maybe<ModuleManagement>;
  name: Scalars['String']['output'];
  registeredAt: Scalars['DateTime']['output'];
  status: ModuleStatus;
  type: Scalars['String']['output'];
  version: Scalars['String']['output'];
};

export type ModuleAction = {
  available: Scalars['Boolean']['output'];
  confirm?: Maybe<Scalars['String']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  label: Scalars['String']['output'];
  name: Scalars['String']['output'];
  params: Array<ModuleField>;
  risk: Scalars['String']['output'];
  timeoutSeconds: Scalars['Int']['output'];
  unavailableReason?: Maybe<Scalars['String']['output']>;
};

export type ModuleActionInvocation = {
  action: Scalars['String']['output'];
  actor: ModuleActor;
  error?: Maybe<Scalars['String']['output']>;
  finishedAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  instance: Scalars['ID']['output'];
  params?: Maybe<Scalars['JSON']['output']>;
  result?: Maybe<Scalars['JSON']['output']>;
  startedAt: Scalars['DateTime']['output'];
  status: ModuleActionStatus;
};

export type ModuleActionStatus =
  | 'FAILED'
  | 'RUNNING'
  | 'SUCCEEDED'
  | 'TIMED_OUT';

export type ModuleActor = {
  id: Scalars['String']['output'];
  name?: Maybe<Scalars['String']['output']>;
  type: Scalars['String']['output'];
};

export type ModuleBrokerAuthMode =
  | 'STRICT'
  | 'TRANSITIONAL';

export type ModuleBrokerConfig = {
  authMode: ModuleBrokerAuthMode;
  vhost: Scalars['String']['output'];
};

export type ModuleConfigChange = {
  actor: ModuleActor;
  at: Scalars['DateTime']['output'];
  changes: Array<ModuleConfigKeyChange>;
  id: Scalars['ID']['output'];
  instance: Scalars['ID']['output'];
  revision: Scalars['Int']['output'];
};

export type ModuleConfigKeyChange = {
  key: Scalars['String']['output'];
  new?: Maybe<Scalars['JSON']['output']>;
  old?: Maybe<Scalars['JSON']['output']>;
};

export type ModuleConfigValueInput = {
  key: Scalars['String']['input'];
  value?: InputMaybe<Scalars['JSON']['input']>;
};

export type ModuleConnection = {
  edges: Array<ModuleEdge>;
  nodes: Array<Module>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type ModuleConnectionKind = {
  agentless: Scalars['Boolean']['output'];
  fields: Array<ModuleField>;
  kind: Scalars['String']['output'];
  summary: Array<Scalars['String']['output']>;
  target: Array<ModuleField>;
};

export type ModuleConnectionSchema = {
  kinds: Array<ModuleConnectionKind>;
  version: Scalars['Int']['output'];
};

export type ModuleCredential = {
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<ModuleActor>;
  instance: Scalars['ID']['output'];
  lastSyncError: Scalars['String']['output'];
  lastSyncedAt?: Maybe<Scalars['DateTime']['output']>;
  lastUsedAt?: Maybe<Scalars['DateTime']['output']>;
  moduleType: Scalars['String']['output'];
  rotatedAt?: Maybe<Scalars['DateTime']['output']>;
  rotatedBy?: Maybe<ModuleActor>;
  status: ModuleCredentialStatus;
  username: Scalars['String']['output'];
};

export type ModuleCredentialStatus =
  | 'ACTIVE'
  | 'DISABLED';

export type ModuleCredentialSyncResult = {
  failed: Scalars['Int']['output'];
  synced: Scalars['Int']['output'];
  total: Scalars['Int']['output'];
};

export type ModuleEdge = {
  cursor: Scalars['String']['output'];
  node: Module;
};

export type ModuleEnumOption = {
  description?: Maybe<Scalars['String']['output']>;
  label?: Maybe<Scalars['String']['output']>;
  value: Scalars['String']['output'];
};

export type ModuleEvent = {
  action: EventAction;
  instance: Scalars['ID']['output'];
  kind: ModuleEventKind;
  module?: Maybe<Module>;
};

export type ModuleEventKind =
  | 'BLOCKED'
  | 'CHANGED'
  | 'DEAD'
  | 'DELETED'
  | 'DEREGISTERED'
  | 'HEARTBEAT'
  | 'REGISTERED'
  | 'UNBLOCKED';

export type ModuleField = {
  accept?: Maybe<Array<Scalars['String']['output']>>;
  advanced: Scalars['Boolean']['output'];
  default?: Maybe<Scalars['JSON']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  format?: Maybe<Scalars['String']['output']>;
  group?: Maybe<Scalars['String']['output']>;
  key: Scalars['String']['output'];
  keyPattern?: Maybe<Scalars['String']['output']>;
  label: Scalars['String']['output'];
  max?: Maybe<Scalars['JSON']['output']>;
  maxItems?: Maybe<Scalars['Int']['output']>;
  maxLength?: Maybe<Scalars['Int']['output']>;
  maxSize?: Maybe<Scalars['JSON']['output']>;
  min?: Maybe<Scalars['JSON']['output']>;
  num?: Maybe<Scalars['Int']['output']>;
  options?: Maybe<Array<ModuleEnumOption>>;
  order: Scalars['Int']['output'];
  pattern?: Maybe<Scalars['String']['output']>;
  placeholder?: Maybe<Scalars['String']['output']>;
  platforms: Array<Scalars['String']['output']>;
  required: Scalars['Boolean']['output'];
  type: Scalars['String']['output'];
  unit?: Maybe<Scalars['String']['output']>;
  when?: Maybe<ModuleFieldCondition>;
};

export type ModuleFieldCondition = {
  key: Scalars['String']['output'];
  values: Array<Scalars['String']['output']>;
};

export type ModuleLogEvent = {
  backlog: Scalars['Boolean']['output'];
  dropped: Scalars['Int']['output'];
  lost: Scalars['Boolean']['output'];
  reason?: Maybe<Scalars['String']['output']>;
  records: Array<ModuleLogRecord>;
  state?: Maybe<ModuleLogStreamState>;
};

export type ModuleLogLevel =
  | 'DEBUG'
  | 'ERROR'
  | 'INFO'
  | 'WARN';

export type ModuleLogRecord = {
  attrs?: Maybe<Scalars['JSON']['output']>;
  level: ModuleLogLevel;
  message: Scalars['String']['output'];
  time: Scalars['String']['output'];
};

export type ModuleLogStreamState =
  | 'DISCONNECTED'
  | 'ENDED'
  | 'STREAMING';

export type ModuleManagement = {
  actions: Array<ModuleAction>;
  appliedRevision: Scalars['Int']['output'];
  capabilities: Array<Scalars['String']['output']>;
  lastApplyError?: Maybe<Scalars['String']['output']>;
  properties: Array<ModuleProperty>;
  revision: Scalars['Int']['output'];
  schemaVersion: Scalars['String']['output'];
  status: Array<ModuleStatusValue>;
  syncState: ModuleSyncState;
};

export type ModuleProperty = {
  apply: Scalars['String']['output'];
  effective?: Maybe<Scalars['JSON']['output']>;
  field: ModuleField;
  isSet: Scalars['Boolean']['output'];
  rejectedReason?: Maybe<Scalars['String']['output']>;
  restartRequired: Scalars['Boolean']['output'];
  source: Scalars['String']['output'];
  value?: Maybe<Scalars['JSON']['output']>;
};

export type ModuleStatus =
  | 'blocked'
  | 'dead'
  | 'deregistered'
  | 'registered';

export type ModuleStatusValue = {
  alert?: Maybe<Scalars['JSON']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  key: Scalars['String']['output'];
  label: Scalars['String']['output'];
  type: Scalars['String']['output'];
  unit?: Maybe<Scalars['String']['output']>;
  value?: Maybe<Scalars['JSON']['output']>;
};

export type ModuleSyncState =
  | 'IN_SYNC'
  | 'OUT_OF_SYNC'
  | 'PENDING';

export type Mutation = {
  addCredentialComment: Credential;
  addDistributionStrategyFiles: DistributionStrategy;
  addMinionTarget: MinionTarget;
  addMinionTaskComment: MinionTask;
  addOperationMember: Operation;
  addTaskWikiReference: Task;
  adminDeleteAPIKey: Scalars['Boolean']['output'];
  adminRevokeAllUserSessions: Scalars['Int']['output'];
  adminRevokeSession: Scalars['Boolean']['output'];
  adminSetAPIKeyEnabled: ApiKey;
  approveMinionTask: MinionTask;
  blockModule: Module;
  bulkImportHashes: BulkImportHashesResult;
  cancelBuild: Build;
  cancelMinionTask: MinionTask;
  cancelStorageAction: StorageAction;
  changeTaskStage: Task;
  checkMinionTarget: MinionTarget;
  cleanUpOperationFiles: OperationFilesCleanupResult;
  cleanUpStorage: StorageAction;
  completeGuide: User;
  connectMinionTarget: MinionTarget;
  createAgentKey: AgentKeyWithSecret;
  createBuild: Build;
  createBuildRecipe: BuildRecipe;
  createChannelEndpoint: ChannelEndpoint;
  createCredential: Credential;
  createCredentials: CredentialsCreated;
  createCustomTimelineEvent: TimelineEvent;
  createDistributionStrategy: DistributionStrategy;
  createHash: Hash;
  createMachine: Machine;
  createMachines: MachinesCreated;
  createMinionSessionFolder: MinionSessionFolder;
  createMinionVPNKey: MinionVpnKey;
  createModuleCredential: IssuedModuleCredential;
  createMyAPIKey: ApiKeyWithSecret;
  createOperation: Operation;
  createTask: Task;
  createTasks: TasksCreated;
  createUser: User;
  createWikiDocument: WikiDocument;
  createWikiDocumentBackup: WikiDocumentBackup;
  cutMediaRecording: Scalars['Int']['output'];
  deleteAgentKey: Scalars['Boolean']['output'];
  deleteBuild: Scalars['Boolean']['output'];
  deleteBuildArtifact: Build;
  deleteBuildFile: Scalars['Boolean']['output'];
  deleteBuildRecipe: Scalars['Boolean']['output'];
  deleteBuilds: Scalars['Int']['output'];
  deleteChannelEndpoint: Scalars['Boolean']['output'];
  deleteCredential: Scalars['Boolean']['output'];
  deleteCredentialComment: Credential;
  deleteCredentials: BulkDeleted;
  deleteCustomTimelineEvent: Scalars['Boolean']['output'];
  deleteDistributionStrategy: Scalars['Boolean']['output'];
  deleteFileBrowserTree: DeleteFsSnapshotTreeResult;
  deleteHash: Scalars['Boolean']['output'];
  deleteMachine: Scalars['Boolean']['output'];
  deleteMachines: BulkDeleted;
  deleteMinionSessionFolder: Scalars['Boolean']['output'];
  deleteMinionTaskResult: MinionTask;
  deleteModule: Scalars['Boolean']['output'];
  deleteMyAPIKey: Scalars['Boolean']['output'];
  deleteOperation: Scalars['Boolean']['output'];
  deleteOperationFile: Scalars['Boolean']['output'];
  deleteOperationFileGroup: Scalars['Boolean']['output'];
  deleteRecording: Scalars['Boolean']['output'];
  deleteRegistryBrowserTree: DeleteRegSnapshotTreeResult;
  deleteScreenshot: Scalars['Boolean']['output'];
  deleteTask: Scalars['Boolean']['output'];
  deleteTasks: BulkDeleted;
  deleteUser: Scalars['Boolean']['output'];
  deleteWikiDocument: Scalars['Boolean']['output'];
  deleteWikiDocumentBackup: Scalars['Boolean']['output'];
  disconnectMinionTarget: MinionTarget;
  disconnectMinionVPNClient: MinionTask;
  duplicateWikiDocument: WikiDocument;
  editWikiDocumentContent: WikiContentEdit;
  emptyWikiDocumentTrash: Scalars['Boolean']['output'];
  enrichSessionMachine: Machine;
  growStorageBucket: StorageAction;
  importLocalPreferences: User;
  instantiateTemplate: WikiDocument;
  invokeModuleAction: ModuleActionInvocation;
  loadMinionSessionCommands: MinionTask;
  markHashCracked: Hash;
  markMinionFeedbackRead: MinionSession;
  minionStreamLink: MinionStreamLink;
  moveMinionSessionFolder: Array<MinionSessionFolder>;
  moveOperationFile: OperationFile;
  permanentlyDeleteWikiDocument: Scalars['Boolean']['output'];
  publishOperatorFocus: Scalars['Boolean']['output'];
  purgeTask: Scalars['Boolean']['output'];
  queueMinionTask: MinionTask;
  queueMinionTasks: MinionTasksQueued;
  reclaimStorage: StorageAction;
  recordIconUse: User;
  regenerateAgentKey: AgentKeyWithSecret;
  regenerateMyAPIKey: ApiKeyWithSecret;
  rejectMinionTask: MinionTask;
  removeDistributionStrategyFiles: DistributionStrategy;
  removeMinionFeedbackIgnore: MinionSession;
  removeMinionTarget: Scalars['Boolean']['output'];
  removeOperationMember: Operation;
  removeSkill: Skill;
  renameOperationFile: OperationFile;
  renameOperationFileGroup: OperationFileGroup;
  reorderWikiDocumentSiblings: Array<WikiDocument>;
  resetMinionProcessMark?: Maybe<MinionProcessMark>;
  restoreTask: Task;
  restoreWikiDocument: WikiDocument;
  restoreWikiDocumentBackup: WikiDocument;
  revokeAllMySessions: Scalars['Int']['output'];
  revokeModuleCredential: Scalars['Boolean']['output'];
  revokeSession: Scalars['Boolean']['output'];
  rotateModuleCredential: IssuedModuleCredential;
  runBuildRecipe: BuildRecipeRunResult;
  runMinionTaskNow: MinionTask;
  sendBuildArtifactsToDistribution: Array<OperationFile>;
  setAgentKeyEnabled: AgentKey;
  setBuildAllowNewSessions: Build;
  setFileBrowserShareCredential: FsShareCredential;
  setHiddenIdentities: User;
  setMinionFeedbackIgnored: MinionSession;
  setMinionProcessMark?: Maybe<MinionProcessMark>;
  setMinionSessionAddress: MinionSession;
  setMinionSessionArchived: MinionSession;
  setMinionSessionDescription: MinionSession;
  setMinionSessionMark: MinionSession;
  setMinionSessionMaxTasks: MinionSession;
  setMinionSessionOutputEncoding: MinionSession;
  setMinionSessionsArchived: Scalars['Int']['output'];
  setMinionSessionsFolder: Scalars['Int']['output'];
  setMinionSessionsLayout?: Maybe<MinionSessionsLayout>;
  setMinionSessionsMark: Scalars['Int']['output'];
  setMinionTaskImportant: MinionTask;
  setMinionTaskStop: MinionTask;
  setMinionTunnelCap: MinionTask;
  setMinionTunnelRoutes: MinionTask;
  setMyAPIKeyEnabled: ApiKey;
  setOperationFileGroupKeep: OperationFileGroup;
  setOperationFilesRetention: StorageRetention;
  setStorageRetention: StorageRetention;
  setTaskAssignees: Task;
  setTaskCredentialReferences: Task;
  setTaskWikiReferences: Task;
  setWikiDocumentContent: WikiDocument;
  setWikiDocumentTemplate: WikiDocument;
  snoozeSkill: Skill;
  snoozeSkillUpdate: User;
  syncModuleCredentials: ModuleCredentialSyncResult;
  touchRecentOperation: User;
  trackWikiDocumentVisit: WikiDocumentVisit;
  transferSkill: Skill;
  unblockModule: Module;
  unloadMinionSessionCommands: MinionTask;
  updateAgentKey: AgentKey;
  updateBuildDescription: Build;
  updateBuildRecipe: BuildRecipe;
  updateChannelEndpoint: ChannelEndpoint;
  updateCredential: Credential;
  updateCredentialComment: Credential;
  updateCustomTimelineEvent: TimelineEvent;
  updateDistributionStrategy: DistributionStrategy;
  updateHash: Hash;
  updateMachine: Machine;
  updateMinionSessionFolder: MinionSessionFolder;
  updateMinionTarget: MinionTarget;
  updateModuleConfig: Module;
  updateOperation: Operation;
  updateOperationMemberRole: Operation;
  updateOwnProfile: User;
  updateTask: Task;
  updateUser: User;
  updateWikiDocument: WikiDocument;
};


export type MutationAddCredentialCommentArgs = {
  credentialId: Scalars['ID']['input'];
  text: Scalars['String']['input'];
};


export type MutationAddDistributionStrategyFilesArgs = {
  fileIds: Array<Scalars['ID']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationAddMinionTargetArgs = {
  buildId: Scalars['ID']['input'];
  conn: Scalars['Int']['input'];
  input: MinionTargetInput;
  sessionId?: InputMaybe<Scalars['ID']['input']>;
};


export type MutationAddMinionTaskCommentArgs = {
  id: Scalars['ID']['input'];
  text: Scalars['String']['input'];
};


export type MutationAddOperationMemberArgs = {
  operationId: Scalars['ID']['input'];
  role: OperationRole;
  userId: Scalars['ID']['input'];
};


export type MutationAddTaskWikiReferenceArgs = {
  taskId: Scalars['ID']['input'];
  wikiId: Scalars['ID']['input'];
};


export type MutationAdminDeleteApiKeyArgs = {
  userId: Scalars['ID']['input'];
};


export type MutationAdminRevokeAllUserSessionsArgs = {
  userId: Scalars['ID']['input'];
};


export type MutationAdminRevokeSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationAdminSetApiKeyEnabledArgs = {
  enabled: Scalars['Boolean']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationApproveMinionTaskArgs = {
  id: Scalars['ID']['input'];
};


export type MutationBlockModuleArgs = {
  instance: Scalars['ID']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
};


export type MutationBulkImportHashesArgs = {
  input: BulkImportHashesInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCancelBuildArgs = {
  id: Scalars['ID']['input'];
};


export type MutationCancelMinionTaskArgs = {
  id: Scalars['ID']['input'];
};


export type MutationCancelStorageActionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationChangeTaskStageArgs = {
  input: ChangeTaskStageInput;
};


export type MutationCheckMinionTargetArgs = {
  id: Scalars['ID']['input'];
};


export type MutationCleanUpOperationFilesArgs = {
  olderThanDays: Scalars['Int']['input'];
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type MutationCleanUpStorageArgs = {
  olderThanDays: Scalars['Int']['input'];
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type MutationCompleteGuideArgs = {
  guide: Scalars['String']['input'];
};


export type MutationConnectMinionTargetArgs = {
  id: Scalars['ID']['input'];
};


export type MutationCreateAgentKeyArgs = {
  input: CreateAgentKeyInput;
};


export type MutationCreateBuildArgs = {
  input: BuildInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateBuildRecipeArgs = {
  input: BuildRecipeInput;
};


export type MutationCreateChannelEndpointArgs = {
  input: ChannelEndpointInput;
  moduleName: Scalars['String']['input'];
  operationId: Scalars['ID']['input'];
};


export type MutationCreateCredentialArgs = {
  input: CreateCredentialInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateCredentialsArgs = {
  inputs: Array<CreateCredentialInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateCustomTimelineEventArgs = {
  input: CreateCustomTimelineEventInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateDistributionStrategyArgs = {
  groupId: Scalars['ID']['input'];
  input: DistributionStrategyInput;
};


export type MutationCreateHashArgs = {
  input: CreateHashInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateMachineArgs = {
  input: CreateMachineInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateMachinesArgs = {
  inputs: Array<CreateMachineInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateMinionSessionFolderArgs = {
  input: MinionSessionFolderInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateMinionVpnKeyArgs = {
  taskId: Scalars['ID']['input'];
};


export type MutationCreateModuleCredentialArgs = {
  instance: Scalars['ID']['input'];
  moduleType: Scalars['String']['input'];
};


export type MutationCreateMyApiKeyArgs = {
  input?: InputMaybe<ApiKeyInput>;
};


export type MutationCreateOperationArgs = {
  input: CreateOperationInput;
};


export type MutationCreateTaskArgs = {
  input: CreateTaskInput;
};


export type MutationCreateTasksArgs = {
  inputs: Array<CreateTaskInput>;
};


export type MutationCreateUserArgs = {
  input: CreateUserInput;
};


export type MutationCreateWikiDocumentArgs = {
  input: CreateWikiDocumentInput;
  operationId: Scalars['ID']['input'];
};


export type MutationCreateWikiDocumentBackupArgs = {
  description?: InputMaybe<Scalars['String']['input']>;
  documentId: Scalars['ID']['input'];
};


export type MutationCutMediaRecordingArgs = {
  taskId: Scalars['ID']['input'];
};


export type MutationDeleteAgentKeyArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteBuildArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteBuildArtifactArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteBuildFileArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteBuildRecipeArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteBuildsArgs = {
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  matching?: InputMaybe<BuildMatchInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationDeleteChannelEndpointArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteCredentialArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteCredentialCommentArgs = {
  commentId: Scalars['ID']['input'];
  credentialId: Scalars['ID']['input'];
};


export type MutationDeleteCredentialsArgs = {
  ids: Array<Scalars['ID']['input']>;
};


export type MutationDeleteCustomTimelineEventArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteDistributionStrategyArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteFileBrowserTreeArgs = {
  path: Scalars['String']['input'];
  reason: Scalars['String']['input'];
  sessionId: Scalars['ID']['input'];
};


export type MutationDeleteHashArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteMachineArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteMachinesArgs = {
  ids: Array<Scalars['ID']['input']>;
};


export type MutationDeleteMinionSessionFolderArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteMinionTaskResultArgs = {
  id: Scalars['ID']['input'];
  reason: Scalars['String']['input'];
};


export type MutationDeleteModuleArgs = {
  instance: Scalars['ID']['input'];
};


export type MutationDeleteOperationArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteOperationFileArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteOperationFileGroupArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteRecordingArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteRegistryBrowserTreeArgs = {
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  path: Scalars['String']['input'];
  reason: Scalars['String']['input'];
  sessionId: Scalars['ID']['input'];
};


export type MutationDeleteScreenshotArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteTaskArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteTasksArgs = {
  ids: Array<Scalars['ID']['input']>;
};


export type MutationDeleteUserArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteWikiDocumentArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDeleteWikiDocumentBackupArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDisconnectMinionTargetArgs = {
  id: Scalars['ID']['input'];
};


export type MutationDisconnectMinionVpnClientArgs = {
  client: Scalars['ID']['input'];
  taskId: Scalars['ID']['input'];
};


export type MutationDuplicateWikiDocumentArgs = {
  id: Scalars['ID']['input'];
  withChildren?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationEditWikiDocumentContentArgs = {
  id: Scalars['ID']['input'];
  newText: Scalars['String']['input'];
  oldText: Scalars['String']['input'];
  replaceAll?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationEmptyWikiDocumentTrashArgs = {
  operationId: Scalars['ID']['input'];
};


export type MutationEnrichSessionMachineArgs = {
  input: EnrichSessionMachineInput;
  sessionId: Scalars['ID']['input'];
};


export type MutationGrowStorageBucketArgs = {
  bucket: Scalars['String']['input'];
};


export type MutationImportLocalPreferencesArgs = {
  input: ImportLocalPreferencesInput;
};


export type MutationInstantiateTemplateArgs = {
  color?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
  targetOperationId: Scalars['ID']['input'];
  templateId: Scalars['ID']['input'];
  title?: InputMaybe<Scalars['String']['input']>;
};


export type MutationInvokeModuleActionArgs = {
  action: Scalars['String']['input'];
  instance: Scalars['ID']['input'];
  params?: InputMaybe<Scalars['JSON']['input']>;
};


export type MutationLoadMinionSessionCommandsArgs = {
  commands: Array<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
};


export type MutationMarkHashCrackedArgs = {
  id: Scalars['ID']['input'];
  input: MarkHashCrackedInput;
};


export type MutationMarkMinionFeedbackReadArgs = {
  id: Scalars['ID']['input'];
};


export type MutationMinionStreamLinkArgs = {
  taskId: Scalars['ID']['input'];
};


export type MutationMoveMinionSessionFolderArgs = {
  before?: InputMaybe<Scalars['ID']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationMoveOperationFileArgs = {
  groupId: Scalars['ID']['input'];
  id: Scalars['ID']['input'];
};


export type MutationPermanentlyDeleteWikiDocumentArgs = {
  id: Scalars['ID']['input'];
};


export type MutationPublishOperatorFocusArgs = {
  input: OperatorFocusInput;
};


export type MutationPurgeTaskArgs = {
  id: Scalars['ID']['input'];
};


export type MutationQueueMinionTaskArgs = {
  args?: InputMaybe<Scalars['JSON']['input']>;
  at?: InputMaybe<Scalars['DateTime']['input']>;
  command: Scalars['String']['input'];
  comment?: InputMaybe<Scalars['String']['input']>;
  runFor?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  stopAt?: InputMaybe<Scalars['DateTime']['input']>;
};


export type MutationQueueMinionTasksArgs = {
  args?: InputMaybe<Scalars['JSON']['input']>;
  at?: InputMaybe<Scalars['DateTime']['input']>;
  command: Scalars['String']['input'];
  sessionIds: Array<Scalars['ID']['input']>;
};


export type MutationRecordIconUseArgs = {
  name: Scalars['String']['input'];
};


export type MutationRegenerateAgentKeyArgs = {
  id: Scalars['ID']['input'];
};


export type MutationRegenerateMyApiKeyArgs = {
  input?: InputMaybe<ApiKeyInput>;
};


export type MutationRejectMinionTaskArgs = {
  comment?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationRemoveDistributionStrategyFilesArgs = {
  fileIds: Array<Scalars['ID']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationRemoveMinionFeedbackIgnoreArgs = {
  ruleId: Scalars['ID']['input'];
  sessionId: Scalars['ID']['input'];
};


export type MutationRemoveMinionTargetArgs = {
  id: Scalars['ID']['input'];
};


export type MutationRemoveOperationMemberArgs = {
  operationId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationRemoveSkillArgs = {
  name: Scalars['String']['input'];
};


export type MutationRenameOperationFileArgs = {
  id: Scalars['ID']['input'];
  name: Scalars['String']['input'];
};


export type MutationRenameOperationFileGroupArgs = {
  id: Scalars['ID']['input'];
  name: Scalars['String']['input'];
};


export type MutationReorderWikiDocumentSiblingsArgs = {
  input: ReorderWikiDocumentSiblingsInput;
};


export type MutationResetMinionProcessMarkArgs = {
  name: Scalars['String']['input'];
};


export type MutationRestoreTaskArgs = {
  id: Scalars['ID']['input'];
};


export type MutationRestoreWikiDocumentArgs = {
  cascade?: InputMaybe<Scalars['Boolean']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationRestoreWikiDocumentBackupArgs = {
  backupId: Scalars['ID']['input'];
  documentId: Scalars['ID']['input'];
};


export type MutationRevokeModuleCredentialArgs = {
  instance: Scalars['ID']['input'];
};


export type MutationRevokeSessionArgs = {
  id: Scalars['ID']['input'];
};


export type MutationRotateModuleCredentialArgs = {
  disconnect?: InputMaybe<Scalars['Boolean']['input']>;
  instance: Scalars['ID']['input'];
};


export type MutationRunBuildRecipeArgs = {
  input: RunBuildRecipeInput;
  operationId: Scalars['ID']['input'];
};


export type MutationRunMinionTaskNowArgs = {
  id: Scalars['ID']['input'];
};


export type MutationSendBuildArtifactsToDistributionArgs = {
  groupId?: InputMaybe<Scalars['ID']['input']>;
  groupName?: InputMaybe<Scalars['String']['input']>;
  items: Array<SendBuildArtifactInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationSetAgentKeyEnabledArgs = {
  enabled: Scalars['Boolean']['input'];
  id: Scalars['ID']['input'];
};


export type MutationSetBuildAllowNewSessionsArgs = {
  allow: Scalars['Boolean']['input'];
  id: Scalars['ID']['input'];
};


export type MutationSetFileBrowserShareCredentialArgs = {
  credentialId?: InputMaybe<Scalars['ID']['input']>;
  path: Scalars['String']['input'];
  sessionId: Scalars['ID']['input'];
};


export type MutationSetHiddenIdentitiesArgs = {
  names: Array<Scalars['String']['input']>;
};


export type MutationSetMinionFeedbackIgnoredArgs = {
  id: Scalars['ID']['input'];
  ignored: Scalars['Boolean']['input'];
};


export type MutationSetMinionProcessMarkArgs = {
  mark?: InputMaybe<MinionSessionMarkInput>;
  name: Scalars['String']['input'];
};


export type MutationSetMinionSessionAddressArgs = {
  address?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationSetMinionSessionArchivedArgs = {
  archived: Scalars['Boolean']['input'];
  id: Scalars['ID']['input'];
};


export type MutationSetMinionSessionDescriptionArgs = {
  description: Scalars['String']['input'];
  id: Scalars['ID']['input'];
};


export type MutationSetMinionSessionMarkArgs = {
  id: Scalars['ID']['input'];
  mark?: InputMaybe<MinionSessionMarkInput>;
};


export type MutationSetMinionSessionMaxTasksArgs = {
  id: Scalars['ID']['input'];
  max: Scalars['Int']['input'];
};


export type MutationSetMinionSessionOutputEncodingArgs = {
  encoding?: InputMaybe<Scalars['String']['input']>;
  id: Scalars['ID']['input'];
};


export type MutationSetMinionSessionsArchivedArgs = {
  archived: Scalars['Boolean']['input'];
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationSetMinionSessionsFolderArgs = {
  folderId?: InputMaybe<Scalars['ID']['input']>;
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationSetMinionSessionsLayoutArgs = {
  layout?: InputMaybe<MinionSessionsLayoutInput>;
};


export type MutationSetMinionSessionsMarkArgs = {
  ids?: InputMaybe<Array<Scalars['ID']['input']>>;
  mark?: InputMaybe<MinionSessionMarkInput>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  operationId: Scalars['ID']['input'];
};


export type MutationSetMinionTaskImportantArgs = {
  id: Scalars['ID']['input'];
  important: Scalars['Boolean']['input'];
};


export type MutationSetMinionTaskStopArgs = {
  id: Scalars['ID']['input'];
  runFor?: InputMaybe<Scalars['String']['input']>;
  stopAt?: InputMaybe<Scalars['DateTime']['input']>;
};


export type MutationSetMinionTunnelCapArgs = {
  cap: Scalars['Int']['input'];
  taskId: Scalars['ID']['input'];
};


export type MutationSetMinionTunnelRoutesArgs = {
  routes: Array<Scalars['String']['input']>;
  taskId: Scalars['ID']['input'];
};


export type MutationSetMyApiKeyEnabledArgs = {
  enabled: Scalars['Boolean']['input'];
};


export type MutationSetOperationFileGroupKeepArgs = {
  id: Scalars['ID']['input'];
  keep: Scalars['Boolean']['input'];
};


export type MutationSetOperationFilesRetentionArgs = {
  enabled: Scalars['Boolean']['input'];
  olderThanDays: Scalars['Int']['input'];
};


export type MutationSetStorageRetentionArgs = {
  enabled: Scalars['Boolean']['input'];
  olderThanDays: Scalars['Int']['input'];
};


export type MutationSetTaskAssigneesArgs = {
  assigneeIds: Array<Scalars['ID']['input']>;
  taskId: Scalars['ID']['input'];
};


export type MutationSetTaskCredentialReferencesArgs = {
  credentialIds: Array<Scalars['ID']['input']>;
  taskId: Scalars['ID']['input'];
};


export type MutationSetTaskWikiReferencesArgs = {
  taskId: Scalars['ID']['input'];
  wikiIds: Array<Scalars['ID']['input']>;
};


export type MutationSetWikiDocumentContentArgs = {
  id: Scalars['ID']['input'];
  markdown: Scalars['String']['input'];
  mode?: InputMaybe<WikiContentMode>;
};


export type MutationSetWikiDocumentTemplateArgs = {
  id: Scalars['ID']['input'];
  isTemplate: Scalars['Boolean']['input'];
};


export type MutationSnoozeSkillArgs = {
  name: Scalars['String']['input'];
  version: Scalars['Int']['input'];
};


export type MutationSnoozeSkillUpdateArgs = {
  version: Scalars['Int']['input'];
};


export type MutationTouchRecentOperationArgs = {
  operationId: Scalars['ID']['input'];
};


export type MutationTrackWikiDocumentVisitArgs = {
  documentId: Scalars['ID']['input'];
};


export type MutationTransferSkillArgs = {
  name: Scalars['String']['input'];
  userId: Scalars['ID']['input'];
};


export type MutationUnblockModuleArgs = {
  instance: Scalars['ID']['input'];
};


export type MutationUnloadMinionSessionCommandsArgs = {
  commands: Array<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
};


export type MutationUpdateAgentKeyArgs = {
  id: Scalars['ID']['input'];
  input: UpdateAgentKeyInput;
};


export type MutationUpdateBuildDescriptionArgs = {
  description: Scalars['String']['input'];
  id: Scalars['ID']['input'];
};


export type MutationUpdateBuildRecipeArgs = {
  id: Scalars['ID']['input'];
  input: BuildRecipeInput;
};


export type MutationUpdateChannelEndpointArgs = {
  expectedRevision: Scalars['Int']['input'];
  id: Scalars['ID']['input'];
  input: ChannelEndpointInput;
};


export type MutationUpdateCredentialArgs = {
  id: Scalars['ID']['input'];
  input: UpdateCredentialInput;
};


export type MutationUpdateCredentialCommentArgs = {
  commentId: Scalars['ID']['input'];
  credentialId: Scalars['ID']['input'];
  text: Scalars['String']['input'];
};


export type MutationUpdateCustomTimelineEventArgs = {
  id: Scalars['ID']['input'];
  input: UpdateCustomTimelineEventInput;
};


export type MutationUpdateDistributionStrategyArgs = {
  id: Scalars['ID']['input'];
  input: DistributionStrategyPatch;
};


export type MutationUpdateHashArgs = {
  id: Scalars['ID']['input'];
  input: UpdateHashInput;
};


export type MutationUpdateMachineArgs = {
  id: Scalars['ID']['input'];
  input: UpdateMachineInput;
};


export type MutationUpdateMinionSessionFolderArgs = {
  id: Scalars['ID']['input'];
  input: MinionSessionFolderInput;
};


export type MutationUpdateMinionTargetArgs = {
  id: Scalars['ID']['input'];
  input: MinionTargetInput;
};


export type MutationUpdateModuleConfigArgs = {
  expectedRevision: Scalars['Int']['input'];
  instance: Scalars['ID']['input'];
  values: Array<ModuleConfigValueInput>;
};


export type MutationUpdateOperationArgs = {
  id: Scalars['ID']['input'];
  input: UpdateOperationInput;
};


export type MutationUpdateOperationMemberRoleArgs = {
  operationId: Scalars['ID']['input'];
  role: OperationRole;
  userId: Scalars['ID']['input'];
};


export type MutationUpdateOwnProfileArgs = {
  input: UpdateOwnProfileInput;
};


export type MutationUpdateTaskArgs = {
  id: Scalars['ID']['input'];
  input: UpdateTaskInput;
};


export type MutationUpdateUserArgs = {
  id: Scalars['ID']['input'];
  input: UpdateUserInput;
};


export type MutationUpdateWikiDocumentArgs = {
  id: Scalars['ID']['input'];
  input: UpdateWikiDocumentInput;
};

export type NetworkInterface = {
  addresses: Array<Scalars['String']['output']>;
  mac: Scalars['String']['output'];
  name: Scalars['String']['output'];
};

export type NetworkInterfaceInput = {
  addresses?: InputMaybe<Array<Scalars['String']['input']>>;
  mac?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
};

export type Operation = {
  createdAt: Scalars['DateTime']['output'];
  description: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  members: Array<OperationMember>;
  name: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
};

export type OperationConnection = {
  edges: Array<OperationEdge>;
  nodes: Array<Operation>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type OperationEdge = {
  cursor: Scalars['String']['output'];
  node: Operation;
};

export type OperationEvent = {
  action: EventAction;
  name?: Maybe<Scalars['String']['output']>;
  operation?: Maybe<Operation>;
  operationId: Scalars['ID']['output'];
};

export type OperationFile = {
  contentType: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  groupId: Scalars['ID']['output'];
  id: Scalars['ID']['output'];
  name: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  sha256: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  uploadedBy: ModuleActor;
};

export type OperationFileChange =
  | 'FILES'
  | 'RECORDS'
  | 'STRATEGIES';

export type OperationFileConnection = {
  edges: Array<OperationFileEdge>;
  maxSize: Scalars['Int']['output'];
  nodes: Array<OperationFile>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type OperationFileEdge = {
  cursor: Scalars['String']['output'];
  node: OperationFile;
};

export type OperationFileEvent = {
  action: EventAction;
  change: OperationFileChange;
  fileId?: Maybe<Scalars['ID']['output']>;
  groupId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
};

export type OperationFileGroup = {
  autoDeletesAt?: Maybe<Scalars['DateTime']['output']>;
  createdAt: Scalars['DateTime']['output'];
  createdBy: ModuleActor;
  ephemeral: Scalars['Boolean']['output'];
  files: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  idleSince?: Maybe<Scalars['DateTime']['output']>;
  keep: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  operationId: Scalars['ID']['output'];
  size: Scalars['Int']['output'];
  soleFile?: Maybe<OperationFile>;
  updatedAt: Scalars['DateTime']['output'];
};

export type OperationFileGroupConnection = {
  edges: Array<OperationFileGroupEdge>;
  maxSize: Scalars['Int']['output'];
  nodes: Array<OperationFileGroup>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type OperationFileGroupEdge = {
  cursor: Scalars['String']['output'];
  node: OperationFileGroup;
};

export type OperationFilesCleanupOperation = {
  bytes: Scalars['Int']['output'];
  groups: Scalars['Int']['output'];
  operationId: Scalars['ID']['output'];
  operationName?: Maybe<Scalars['String']['output']>;
};

export type OperationFilesCleanupOperationConnection = {
  edges: Array<OperationFilesCleanupOperationEdge>;
  nodes: Array<OperationFilesCleanupOperation>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type OperationFilesCleanupOperationEdge = {
  cursor: Scalars['String']['output'];
  node: OperationFilesCleanupOperation;
};

export type OperationFilesCleanupPreview = {
  before: Scalars['DateTime']['output'];
  bytes: Scalars['Int']['output'];
  groups: Scalars['Int']['output'];
  olderThanDays: Scalars['Int']['output'];
  operations: OperationFilesCleanupOperationConnection;
};

export type OperationFilesCleanupResult = {
  bytes: Scalars['Int']['output'];
  groups: Scalars['Int']['output'];
};

export type OperationMember = {
  role: OperationRole;
  user: User;
};

export type OperationMemberEvent = {
  action: EventAction;
  operationId: Scalars['ID']['output'];
  userId: Scalars['ID']['output'];
};

export type OperationRole =
  | 'ADMIN'
  | 'OPERATOR'
  | 'VIEWER';

export type OperationSortField =
  | 'CREATED_AT'
  | 'NAME';

export type OperationalPort = {
  address?: Maybe<Scalars['String']['output']>;
  front: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  listening: Scalars['Boolean']['output'];
  open: Scalars['Int']['output'];
  openedAt: Scalars['DateTime']['output'];
  openedBy: Scalars['ID']['output'];
  openedByName?: Maybe<Scalars['String']['output']>;
  operationId: Scalars['ID']['output'];
  operationName: Scalars['String']['output'];
  path?: Maybe<Scalars['String']['output']>;
  port: Scalars['Int']['output'];
  program?: Maybe<Scalars['String']['output']>;
  sessionId: Scalars['ID']['output'];
  sessionNumber: Scalars['Int']['output'];
  stopsAt?: Maybe<Scalars['DateTime']['output']>;
  streams: Scalars['Int']['output'];
  taskId: Scalars['ID']['output'];
  to?: Maybe<Scalars['String']['output']>;
};

export type OperationalPortConnection = {
  edges: Array<OperationalPortEdge>;
  nodes: Array<OperationalPort>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type OperationalPortEdge = {
  cursor: Scalars['String']['output'];
  node: OperationalPort;
};

export type OperationalPortEvent = {
  action: EventAction;
  id: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
  port?: Maybe<OperationalPort>;
};

export type OperatorFocus = {
  credentialId?: Maybe<Scalars['ID']['output']>;
  fileBrowserPath?: Maybe<Scalars['String']['output']>;
  findingsTab?: Maybe<Scalars['String']['output']>;
  hashId?: Maybe<Scalars['ID']['output']>;
  machineId?: Maybe<Scalars['ID']['output']>;
  minionTaskId?: Maybe<Scalars['ID']['output']>;
  operationId?: Maybe<Scalars['ID']['output']>;
  route: Scalars['String']['output'];
  searchSummary?: Maybe<Scalars['String']['output']>;
  sessionId?: Maybe<Scalars['ID']['output']>;
  sessionView?: Maybe<Scalars['String']['output']>;
  taskId?: Maybe<Scalars['ID']['output']>;
  topologyFocusedEdgeId?: Maybe<Scalars['String']['output']>;
  topologyFocusedNodeId?: Maybe<Scalars['String']['output']>;
  topologyLens?: Maybe<Scalars['String']['output']>;
  updatedAt?: Maybe<Scalars['DateTime']['output']>;
  wikiDocumentId?: Maybe<Scalars['ID']['output']>;
  wikiOperationId?: Maybe<Scalars['ID']['output']>;
};

export type OperatorFocusInput = {
  credentialId?: InputMaybe<Scalars['ID']['input']>;
  fileBrowserPath?: InputMaybe<Scalars['String']['input']>;
  findingsTab?: InputMaybe<Scalars['String']['input']>;
  hashId?: InputMaybe<Scalars['ID']['input']>;
  machineId?: InputMaybe<Scalars['ID']['input']>;
  minionTaskId?: InputMaybe<Scalars['ID']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  route: Scalars['String']['input'];
  searchSummary?: InputMaybe<Scalars['String']['input']>;
  sessionId?: InputMaybe<Scalars['ID']['input']>;
  sessionView?: InputMaybe<Scalars['String']['input']>;
  taskId?: InputMaybe<Scalars['ID']['input']>;
  topologyFocusedEdgeId?: InputMaybe<Scalars['String']['input']>;
  topologyFocusedNodeId?: InputMaybe<Scalars['String']['input']>;
  topologyLens?: InputMaybe<Scalars['String']['input']>;
  wikiDocumentId?: InputMaybe<Scalars['ID']['input']>;
  wikiOperationId?: InputMaybe<Scalars['ID']['input']>;
};

export type PageInfo = {
  endCursor?: Maybe<Scalars['String']['output']>;
  hasNextPage: Scalars['Boolean']['output'];
  hasPreviousPage: Scalars['Boolean']['output'];
  startCursor?: Maybe<Scalars['String']['output']>;
};

export type PresenceAction =
  | 'JOINED'
  | 'LEFT';

export type Query = {
  build?: Maybe<Build>;
  buildFiles: Array<BuildFile>;
  buildLog?: Maybe<BuildLog>;
  buildRecipe?: Maybe<BuildRecipe>;
  buildRecipes: Array<BuildRecipe>;
  builds: BuildConnection;
  channelEndpoint?: Maybe<ChannelEndpoint>;
  channelEndpointExport: Scalars['JSON']['output'];
  channelEndpoints: ChannelEndpointConnection;
  channelKinds: Array<ChannelKind>;
  credential: Credential;
  credentialTags: Array<Scalars['String']['output']>;
  credentialTypes: Array<CredentialTypeSpec>;
  credentials: CredentialConnection;
  distributionChannels: Array<DistributionChannel>;
  distributionRecordFacets: DistributionRecordFacets;
  distributionRecords: DistributionRecordConnection;
  distributionStrategies: Array<DistributionStrategy>;
  factoryKinds: Array<FactoryKind>;
  fileBrowser: FsMachine;
  fileBrowserEntries: FsEntryPage;
  fileBrowserSearch: FsEntryPage;
  freeChannelEndpointSlug: Scalars['String']['output'];
  hash: Hash;
  hashTags: Array<Scalars['String']['output']>;
  hashes: HashConnection;
  machine: Machine;
  machineSessions: Array<FsMachineSession>;
  machines: MachineConnection;
  me: User;
  minionDesktopSettings: Array<ModuleField>;
  minionFeedback: MinionFeedbackPage;
  minionFileStrings: MinionFileStringPage;
  minionFiles: MinionFilePage;
  minionIdentities: MinionIdentityPage;
  minionListeners: MinionListenerConnection;
  minionSession?: Maybe<MinionSession>;
  minionSessionCommandCatalog: MinionSessionCommandCatalog;
  minionSessionCommands: Array<BuildCommand>;
  minionSessionCount: Scalars['Int']['output'];
  minionSessionFolders: Array<MinionSessionFolder>;
  minionSessionTimeline: MinionSessionTimeline;
  minionSessionValues: Array<Scalars['String']['output']>;
  minionSessions: MinionSessionConnection;
  minionSessionsLayout?: Maybe<MinionSessionsLayout>;
  minionTarget?: Maybe<MinionTarget>;
  minionTargets: MinionTargetConnection;
  minionTask?: Maybe<MinionTask>;
  minionTaskDays: Array<Scalars['String']['output']>;
  minionTaskEventSequence: MinionTaskEventSequence;
  minionTaskEvents: MinionTaskEventConnection;
  minionTaskImportantCount: Scalars['Int']['output'];
  minionTaskProcesses: MinionProcessConnection;
  minionTaskTable: MinionTaskTable;
  minionTasks: MinionTaskPage;
  minionTunnelStreams: MinionTunnelStreamPage;
  minions: Array<Minion>;
  module?: Maybe<Module>;
  moduleActionInvocations: Array<ModuleActionInvocation>;
  moduleBrokerConfig: ModuleBrokerConfig;
  moduleConfigChanges: Array<ModuleConfigChange>;
  moduleCredentials: Array<ModuleCredential>;
  modules: ModuleConnection;
  myAPIKey?: Maybe<ApiKey>;
  myAgentActions: AgentActionConnection;
  myAgentActivitySummary: Array<AgentActivitySummary>;
  myAgentKeys: Array<AgentKey>;
  myCredentialTags: Array<Scalars['String']['output']>;
  myCredentials: CredentialConnection;
  myHashTags: Array<Scalars['String']['output']>;
  myHashes: HashConnection;
  myOperationRole?: Maybe<OperationRole>;
  myOperatorFocus?: Maybe<OperatorFocus>;
  mySessions: SessionConnection;
  operation: Operation;
  operationFileGroup?: Maybe<OperationFileGroup>;
  operationFileGroups: OperationFileGroupConnection;
  operationFiles: OperationFileConnection;
  operationFilesCleanupPreview: OperationFilesCleanupPreview;
  operationFilesRetention: StorageRetention;
  operationRecordings: RecordingPage;
  operationalPorts: OperationalPortConnection;
  operations: OperationConnection;
  parseMachineImport: MachineImport;
  recordings: RecordingPage;
  registryBrowser: RegMachine;
  registryBrowserKeys: RegKeyPage;
  registryBrowserSearch: RegSearchPage;
  registryBrowserValues: RegValuePage;
  session: Session;
  sessionMachine?: Maybe<Machine>;
  sessions: SessionConnection;
  skillChangelog: SkillChangelog;
  skillRegistry: SkillRegistry;
  skillVersions: Array<SkillVersion>;
  storageAction?: Maybe<StorageAction>;
  storageActions: StorageActionConnection;
  storageCleanupPreview: StorageCleanupPreview;
  storageConsumers: StorageConsumerConnection;
  storageRetention: StorageRetention;
  storageStatus: StorageStatus;
  task: Task;
  taskTrash: TaskConnection;
  tasks: TaskConnection;
  tasksReferencingWikiDocument: Array<Task>;
  timelineBuckets: Array<TimelineBucket>;
  timelineEventsByDay: TimelineEventConnection;
  user: User;
  userSuggestions: Array<UserSuggestion>;
  users: UserConnection;
  vpnTunnels: VpnTunnelConnection;
  wikiDocument: WikiDocument;
  wikiDocumentBacklinks: Array<WikiDocument>;
  wikiDocumentBackup: WikiDocumentBackup;
  wikiDocumentBackups: WikiDocumentBackupConnection;
  wikiDocumentChildren: Array<WikiDocument>;
  wikiDocumentDescendantIds: Array<Scalars['ID']['output']>;
  wikiDocumentHistory: WikiDocumentVisitConnection;
  wikiDocumentMarkdown: Scalars['String']['output'];
  wikiDocumentPageTypes: Array<WikiPageTypeCount>;
  wikiDocumentPresence: WikiDocumentPresence;
  wikiDocumentTags: Array<WikiTagCount>;
  wikiDocumentTrash: WikiDocumentConnection;
  wikiDocumentTrashCount: Scalars['Int']['output'];
  wikiDocumentTrashedDescendants: Array<WikiDocument>;
  wikiDocumentTree: Array<WikiDocument>;
  wikiDocumentTreeRevealPath: Array<WikiDocument>;
  wikiDocuments: WikiDocumentConnection;
  wikiDocumentsReferencingCredential: Array<WikiDocument>;
  wikiDocumentsReferencingHash: Array<WikiDocument>;
  wikiDrawingScene: Scalars['String']['output'];
  wikiOperationPresence: Array<WikiDocumentPresence>;
  wikiSearch: WikiSearchConnection;
  wikiTemplates: Array<WikiDocument>;
};


export type QueryBuildArgs = {
  id: Scalars['ID']['input'];
};


export type QueryBuildFilesArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryBuildLogArgs = {
  after?: InputMaybe<Scalars['Int']['input']>;
  id: Scalars['ID']['input'];
};


export type QueryBuildRecipeArgs = {
  id: Scalars['ID']['input'];
};


export type QueryBuildRecipesArgs = {
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryBuildsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  formats?: InputMaybe<Array<Scalars['String']['input']>>;
  kinds?: InputMaybe<Array<Scalars['String']['input']>>;
  last?: InputMaybe<Scalars['Int']['input']>;
  moduleNames?: InputMaybe<Array<Scalars['String']['input']>>;
  operationId: Scalars['ID']['input'];
  platforms?: InputMaybe<Array<Scalars['String']['input']>>;
  search?: InputMaybe<Scalars['String']['input']>;
  states?: InputMaybe<Array<BuildState>>;
  targets?: InputMaybe<Array<Scalars['String']['input']>>;
  traits?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryChannelEndpointArgs = {
  id: Scalars['ID']['input'];
};


export type QueryChannelEndpointExportArgs = {
  id: Scalars['ID']['input'];
};


export type QueryChannelEndpointsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  kinds?: InputMaybe<Array<Scalars['String']['input']>>;
  last?: InputMaybe<Scalars['Int']['input']>;
  moduleNames?: InputMaybe<Array<Scalars['String']['input']>>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryCredentialArgs = {
  id: Scalars['ID']['input'];
};


export type QueryCredentialTagsArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryCredentialsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  searchFields?: InputMaybe<Array<CredentialSearchField>>;
  sortBy?: InputMaybe<CredentialSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  type?: InputMaybe<CredentialType>;
  types?: InputMaybe<Array<CredentialType>>;
  updatedSince?: InputMaybe<Scalars['DateTime']['input']>;
  validity?: InputMaybe<Array<CredentialValidity>>;
};


export type QueryDistributionRecordFacetsArgs = {
  groupId: Scalars['ID']['input'];
};


export type QueryDistributionRecordsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  channels?: InputMaybe<Array<Scalars['String']['input']>>;
  fileIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  first?: InputMaybe<Scalars['Int']['input']>;
  groupId: Scalars['ID']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  outcome?: InputMaybe<DistributionOutcome>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryDistributionStrategiesArgs = {
  groupId: Scalars['ID']['input'];
};


export type QueryFileBrowserArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QueryFileBrowserEntriesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  foldersOnly?: InputMaybe<Scalars['Boolean']['input']>;
  path?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
};


export type QueryFileBrowserSearchArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  host?: InputMaybe<Scalars['String']['input']>;
  query: Scalars['String']['input'];
  sessionId: Scalars['ID']['input'];
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryFreeChannelEndpointSlugArgs = {
  operationId: Scalars['ID']['input'];
  tag?: InputMaybe<Scalars['String']['input']>;
  text: Scalars['String']['input'];
};


export type QueryHashArgs = {
  id: Scalars['ID']['input'];
};


export type QueryHashTagsArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryHashesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  hasCredential?: InputMaybe<Scalars['Boolean']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  statuses?: InputMaybe<Array<HashStatus>>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  updatedSince?: InputMaybe<Scalars['DateTime']['input']>;
};


export type QueryMachineArgs = {
  id: Scalars['ID']['input'];
};


export type QueryMachineSessionsArgs = {
  machineId: Scalars['ID']['input'];
};


export type QueryMachinesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<MachineSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  updatedSince?: InputMaybe<Scalars['DateTime']['input']>;
};


export type QueryMinionDesktopSettingsArgs = {
  front: Scalars['String']['input'];
};


export type QueryMinionFeedbackArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  level?: InputMaybe<MinionFeedbackLevel>;
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionFileStringsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  encoding?: InputMaybe<Scalars['String']['input']>;
  fileId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  minLength?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryMinionFilesArgs = {
  before?: InputMaybe<Scalars['String']['input']>;
  kind: Scalars['String']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  machine?: InputMaybe<Scalars['String']['input']>;
  operationId: Scalars['ID']['input'];
  sessionId?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryMinionIdentitiesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionListenersArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryMinionSessionArgs = {
  id: Scalars['ID']['input'];
};


export type QueryMinionSessionCommandCatalogArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionSessionCommandsArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionSessionCountArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryMinionSessionFoldersArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryMinionSessionTimelineArgs = {
  from?: InputMaybe<Scalars['DateTime']['input']>;
  sessionId: Scalars['ID']['input'];
  to?: InputMaybe<Scalars['DateTime']['input']>;
};


export type QueryMinionSessionValuesArgs = {
  column: Scalars['String']['input'];
  operationId: Scalars['ID']['input'];
};


export type QueryMinionSessionsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  archived?: InputMaybe<Scalars['Boolean']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  delegatesFor?: InputMaybe<MinionDelegatesForInput>;
  filters?: InputMaybe<Array<MinionSessionFilterInput>>;
  first?: InputMaybe<Scalars['Int']['input']>;
  folderId?: InputMaybe<Scalars['ID']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
};


export type QueryMinionTargetArgs = {
  id: Scalars['ID']['input'];
};


export type QueryMinionTargetsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  buildId?: InputMaybe<Scalars['ID']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  states?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryMinionTaskArgs = {
  id: Scalars['ID']['input'];
};


export type QueryMinionTaskDaysArgs = {
  composite?: InputMaybe<Scalars['ID']['input']>;
  important?: InputMaybe<Scalars['Boolean']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  timezone: Scalars['String']['input'];
};


export type QueryMinionTaskEventSequenceArgs = {
  taskId: Scalars['ID']['input'];
};


export type QueryMinionTaskEventsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  from?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  taskId: Scalars['ID']['input'];
  to?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryMinionTaskImportantCountArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionTaskProcessesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  flip?: InputMaybe<Array<Scalars['Int']['input']>>;
  fold?: InputMaybe<MinionProcessFold>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<MinionProcessOrder>;
  sortDirection?: InputMaybe<SortDirection>;
  taskId: Scalars['ID']['input'];
};


export type QueryMinionTaskTableArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  taskId: Scalars['ID']['input'];
};


export type QueryMinionTasksArgs = {
  before?: InputMaybe<Scalars['String']['input']>;
  composite?: InputMaybe<Scalars['ID']['input']>;
  important?: InputMaybe<Scalars['Boolean']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
};


export type QueryMinionTunnelStreamsArgs = {
  before?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  state?: InputMaybe<Scalars['String']['input']>;
  taskId: Scalars['ID']['input'];
};


export type QueryMinionsArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryModuleArgs = {
  instance: Scalars['ID']['input'];
};


export type QueryModuleActionInvocationsArgs = {
  instance: Scalars['ID']['input'];
  limit?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryModuleConfigChangesArgs = {
  instance: Scalars['ID']['input'];
  limit?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryModuleCredentialsArgs = {
  moduleType?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryModulesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  status?: InputMaybe<Array<ModuleStatus>>;
  type?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryMyAgentActionsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  agentKeyId?: InputMaybe<Scalars['ID']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  outcomes?: InputMaybe<Array<AgentActionOutcome>>;
  writesOnly?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryMyCredentialTagsArgs = {
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type QueryMyCredentialsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  search?: InputMaybe<Scalars['String']['input']>;
  searchFields?: InputMaybe<Array<CredentialSearchField>>;
  sortBy?: InputMaybe<CredentialSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  type?: InputMaybe<CredentialType>;
  types?: InputMaybe<Array<CredentialType>>;
  validity?: InputMaybe<Array<CredentialValidity>>;
};


export type QueryMyHashTagsArgs = {
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type QueryMyHashesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  hasCredential?: InputMaybe<Scalars['Boolean']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  search?: InputMaybe<Scalars['String']['input']>;
  statuses?: InputMaybe<Array<HashStatus>>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryMyOperationRoleArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryMySessionsArgs = {
  activeOnly?: InputMaybe<Scalars['Boolean']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryOperationArgs = {
  id: Scalars['ID']['input'];
};


export type QueryOperationFileGroupArgs = {
  id: Scalars['ID']['input'];
};


export type QueryOperationFileGroupsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  includeEphemeral?: InputMaybe<Scalars['Boolean']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryOperationFilesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  groupId: Scalars['ID']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryOperationFilesCleanupPreviewArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  olderThanDays: Scalars['Int']['input'];
};


export type QueryOperationRecordingsArgs = {
  before?: InputMaybe<Scalars['String']['input']>;
  front?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  machine?: InputMaybe<Scalars['String']['input']>;
  operationId: Scalars['ID']['input'];
  sessionId?: InputMaybe<Scalars['ID']['input']>;
  since?: InputMaybe<Scalars['DateTime']['input']>;
};


export type QueryOperationalPortsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryOperationsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  member?: InputMaybe<Scalars['Boolean']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<OperationSortField>;
  sortDirection?: InputMaybe<SortDirection>;
};


export type QueryParseMachineImportArgs = {
  text: Scalars['String']['input'];
};


export type QueryRecordingsArgs = {
  before?: InputMaybe<Scalars['String']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  taskId: Scalars['ID']['input'];
};


export type QueryRegistryBrowserArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QueryRegistryBrowserKeysArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  parentPath: Scalars['String']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryRegistryBrowserSearchArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  query: Scalars['String']['input'];
  rootPath?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryRegistryBrowserValuesArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  keyPath: Scalars['String']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sessionId: Scalars['ID']['input'];
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
};


export type QuerySessionArgs = {
  id: Scalars['ID']['input'];
};


export type QuerySessionMachineArgs = {
  sessionId: Scalars['ID']['input'];
};


export type QuerySessionsArgs = {
  activeOnly?: InputMaybe<Scalars['Boolean']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  userId?: InputMaybe<Scalars['ID']['input']>;
};


export type QuerySkillVersionsArgs = {
  name: Scalars['String']['input'];
};


export type QueryStorageActionArgs = {
  id: Scalars['ID']['input'];
};


export type QueryStorageActionsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
};


export type QueryStorageCleanupPreviewArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  olderThanDays: Scalars['Int']['input'];
};


export type QueryStorageConsumersArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  bucket: Scalars['String']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryTaskArgs = {
  id: Scalars['ID']['input'];
};


export type QueryTaskTrashArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
};


export type QueryTasksArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  excludeStages?: InputMaybe<Array<TaskStage>>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  profitScoreMax?: InputMaybe<Scalars['Int']['input']>;
  profitScoreMin?: InputMaybe<Scalars['Int']['input']>;
  riskScoreMax?: InputMaybe<Scalars['Int']['input']>;
  riskScoreMin?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  stage?: InputMaybe<TaskStage>;
  updatedSince?: InputMaybe<Scalars['DateTime']['input']>;
};


export type QueryTasksReferencingWikiDocumentArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryTimelineBucketsArgs = {
  actorIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  from?: InputMaybe<Scalars['String']['input']>;
  granularity?: InputMaybe<TimelineGranularity>;
  operationId: Scalars['ID']['input'];
  timezone: Scalars['String']['input'];
  to?: InputMaybe<Scalars['String']['input']>;
  types?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryTimelineEventsByDayArgs = {
  actorIds?: InputMaybe<Array<Scalars['ID']['input']>>;
  after?: InputMaybe<Scalars['String']['input']>;
  date: Scalars['DateTime']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  granularity?: InputMaybe<TimelineGranularity>;
  operationId: Scalars['ID']['input'];
  timezone: Scalars['String']['input'];
  types?: InputMaybe<Array<Scalars['String']['input']>>;
};


export type QueryUserArgs = {
  id: Scalars['ID']['input'];
};


export type QueryUserSuggestionsArgs = {
  first?: InputMaybe<Scalars['Int']['input']>;
  search: Scalars['String']['input'];
};


export type QueryUsersArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<UserSortField>;
  sortDirection?: InputMaybe<SortDirection>;
};


export type QueryVpnTunnelsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
};


export type QueryWikiDocumentArgs = {
  id: Scalars['ID']['input'];
};


export type QueryWikiDocumentBacklinksArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryWikiDocumentBackupArgs = {
  id: Scalars['ID']['input'];
};


export type QueryWikiDocumentBackupsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  documentId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  trigger?: InputMaybe<WikiDocumentBackupTrigger>;
};


export type QueryWikiDocumentChildrenArgs = {
  operationId: Scalars['ID']['input'];
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryWikiDocumentDescendantIdsArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryWikiDocumentHistoryArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentMarkdownArgs = {
  id: Scalars['ID']['input'];
};


export type QueryWikiDocumentPageTypesArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentPresenceArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTagsArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTrashArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTrashCountArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTrashedDescendantsArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTreeArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryWikiDocumentTreeRevealPathArgs = {
  documentId: Scalars['ID']['input'];
};


export type QueryWikiDocumentsArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<WikiDocumentSortField>;
};


export type QueryWikiDocumentsReferencingCredentialArgs = {
  credentialId: Scalars['ID']['input'];
};


export type QueryWikiDocumentsReferencingHashArgs = {
  hashId: Scalars['ID']['input'];
};


export type QueryWikiDrawingSceneArgs = {
  id: Scalars['ID']['input'];
};


export type QueryWikiOperationPresenceArgs = {
  operationId: Scalars['ID']['input'];
};


export type QueryWikiSearchArgs = {
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  operationId: Scalars['ID']['input'];
  query: Scalars['String']['input'];
  scope?: InputMaybe<Scalars['ID']['input']>;
};


export type QueryWikiTemplatesArgs = {
  operationId: Scalars['ID']['input'];
};

export type Recording = {
  cleanedAt?: Maybe<Scalars['DateTime']['output']>;
  client: Scalars['String']['output'];
  durationMs: Scalars['Int']['output'];
  end?: Maybe<Scalars['String']['output']>;
  endedAt?: Maybe<Scalars['DateTime']['output']>;
  format: Scalars['String']['output'];
  front: Scalars['String']['output'];
  height: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  keys: Scalars['Boolean']['output'];
  lost: Scalars['Int']['output'];
  machine?: Maybe<Scalars['String']['output']>;
  msg?: Maybe<Scalars['String']['output']>;
  number: Scalars['Int']['output'];
  path: Scalars['String']['output'];
  sessionId: Scalars['ID']['output'];
  settings?: Maybe<Scalars['JSON']['output']>;
  size: Scalars['Int']['output'];
  startedAt: Scalars['DateTime']['output'];
  state: RecordingState;
  stream: Scalars['Int']['output'];
  taskId: Scalars['ID']['output'];
  tracks: Array<RecordingTrack>;
  userId?: Maybe<Scalars['ID']['output']>;
  username: Scalars['String']['output'];
  video?: Maybe<Scalars['String']['output']>;
  videoError?: Maybe<Scalars['String']['output']>;
  videoSize?: Maybe<Scalars['Int']['output']>;
  width: Scalars['Int']['output'];
};

export type RecordingPage = {
  nodes: Array<Recording>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type RecordingState =
  | 'FAILED'
  | 'RECORDING'
  | 'SAVED';

export type RecordingTrack = {
  channels: Scalars['Int']['output'];
  codec: Scalars['String']['output'];
  height: Scalars['Int']['output'];
  id: Scalars['Int']['output'];
  kind: Scalars['String']['output'];
  label: Scalars['String']['output'];
  rate: Scalars['Int']['output'];
  width: Scalars['Int']['output'];
};

export type RegChange = {
  keyPath: Scalars['String']['output'];
  scopeKey: Scalars['String']['output'];
};

export type RegHkcuScope = {
  lastSeenAt: Scalars['DateTime']['output'];
  loaded?: Maybe<Scalars['Boolean']['output']>;
  profilePath?: Maybe<Scalars['String']['output']>;
  scopeKey: Scalars['String']['output'];
  sid?: Maybe<Scalars['String']['output']>;
  user?: Maybe<Scalars['String']['output']>;
};

export type RegKeyEntry = {
  goneAt?: Maybe<Scalars['DateTime']['output']>;
  goneBy?: Maybe<FsTaskRef>;
  goneHow?: Maybe<Scalars['String']['output']>;
  hive: Scalars['String']['output'];
  known: Scalars['Boolean']['output'];
  listErr?: Maybe<Scalars['String']['output']>;
  listErrAt?: Maybe<Scalars['DateTime']['output']>;
  listErrBy?: Maybe<FsTaskRef>;
  listedAt?: Maybe<Scalars['DateTime']['output']>;
  listedBy?: Maybe<FsTaskRef>;
  modified?: Maybe<Scalars['Int']['output']>;
  name: Scalars['String']['output'];
  parent?: Maybe<Scalars['String']['output']>;
  path: Scalars['String']['output'];
  scopeKey: Scalars['String']['output'];
  seenAt?: Maybe<Scalars['DateTime']['output']>;
  seenBy?: Maybe<FsTaskRef>;
};

export type RegKeyPage = {
  key?: Maybe<RegKeyEntry>;
  nodes: Array<RegKeyEntry>;
  pageInfo: PageInfo;
};

export type RegMachine = {
  key: Scalars['String']['output'];
  scopes: Array<RegHkcuScope>;
  sessions: Array<RegMachineSession>;
  usersListedAt?: Maybe<Scalars['DateTime']['output']>;
  usersListedBy?: Maybe<FsTaskRef>;
};

export type RegMachineSession = {
  actingUser?: Maybe<Scalars['String']['output']>;
  host?: Maybe<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  lastSeenAt?: Maybe<Scalars['DateTime']['output']>;
  number: Scalars['Int']['output'];
  state: Scalars['String']['output'];
  user?: Maybe<Scalars['String']['output']>;
};

export type RegSearchHit = {
  key?: Maybe<RegKeyEntry>;
  kind: Scalars['String']['output'];
  scopeKey: Scalars['String']['output'];
  value?: Maybe<RegValueEntry>;
};

export type RegSearchPage = {
  nodes: Array<RegSearchHit>;
  pageInfo: PageInfo;
};

export type RegValueEntry = {
  data?: Maybe<Scalars['JSON']['output']>;
  goneAt?: Maybe<Scalars['DateTime']['output']>;
  goneBy?: Maybe<FsTaskRef>;
  goneHow?: Maybe<Scalars['String']['output']>;
  keyPath: Scalars['String']['output'];
  name: Scalars['String']['output'];
  rawType?: Maybe<Scalars['Int']['output']>;
  scopeKey: Scalars['String']['output'];
  seenAt?: Maybe<Scalars['DateTime']['output']>;
  seenBy?: Maybe<FsTaskRef>;
  size?: Maybe<Scalars['Int']['output']>;
  truncated: Scalars['Boolean']['output'];
  type: Scalars['String']['output'];
  writtenAt?: Maybe<Scalars['DateTime']['output']>;
  writtenBy?: Maybe<FsTaskRef>;
};

export type RegValuePage = {
  key?: Maybe<RegKeyEntry>;
  nodes: Array<RegValueEntry>;
  pageInfo: PageInfo;
};

export type ReorderWikiDocumentSiblingsInput = {
  operationId: Scalars['ID']['input'];
  orderedIds: Array<Scalars['ID']['input']>;
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
};

export type Route = {
  destination: Scalars['String']['output'];
  gateway: Scalars['String']['output'];
  interface: Scalars['String']['output'];
};

export type RouteInput = {
  destination: Scalars['String']['input'];
  gateway?: InputMaybe<Scalars['String']['input']>;
  interface?: InputMaybe<Scalars['String']['input']>;
};

export type RunBuildRecipeInput = {
  description: Scalars['String']['input'];
  edgeFileNames?: InputMaybe<Array<BuildRecipeEdgeFileNameInput>>;
  edges?: InputMaybe<Array<BuildRecipeEdgeInput>>;
  nodeInputs?: InputMaybe<Array<BuildRecipeNodeRunInput>>;
  nodes?: InputMaybe<Array<BuildRecipeNodeInput>>;
  recipeId?: InputMaybe<Scalars['ID']['input']>;
};

export type SendBuildArtifactInput = {
  buildId: Scalars['ID']['input'];
  fileName?: InputMaybe<Scalars['String']['input']>;
};

export type Session = {
  browser: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  device: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  ipAddress: Scalars['String']['output'];
  isCurrent: Scalars['Boolean']['output'];
  lastActivityAt?: Maybe<Scalars['DateTime']['output']>;
  os: Scalars['String']['output'];
  status: SessionStatus;
  updatedAt: Scalars['DateTime']['output'];
  user?: Maybe<User>;
  userAgent: Scalars['String']['output'];
  userId: Scalars['ID']['output'];
};

export type SessionConnection = {
  edges: Array<SessionEdge>;
  nodes: Array<Session>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type SessionEdge = {
  cursor: Scalars['String']['output'];
  node: Session;
};

export type SessionEvent = {
  action: EventAction;
  session?: Maybe<Session>;
  sessionId: Scalars['ID']['output'];
  userId: Scalars['ID']['output'];
};

export type SessionStatus =
  | 'ACTIVE'
  | 'INACTIVE';

export type Skill = {
  currentVersion: Scalars['Int']['output'];
  description: Scalars['String']['output'];
  downloadUrl: Scalars['String']['output'];
  downloadedAt?: Maybe<Scalars['DateTime']['output']>;
  downloadedVersion?: Maybe<Scalars['Int']['output']>;
  id: Scalars['ID']['output'];
  mine: Scalars['Boolean']['output'];
  name: Scalars['String']['output'];
  ownerUserId: Scalars['ID']['output'];
  ownerUsername: Scalars['String']['output'];
  sizeBytes: Scalars['Int']['output'];
  snoozedVersion?: Maybe<Scalars['Int']['output']>;
  updatedAt: Scalars['DateTime']['output'];
};

export type SkillChangelog = {
  currentVersion: Scalars['Int']['output'];
  releases: Array<SkillRelease>;
};

export type SkillEvent = {
  action: EventAction;
  name: Scalars['String']['output'];
  skillId: Scalars['ID']['output'];
};

export type SkillRegistry = {
  maxUploadBytes: Scalars['Int']['output'];
  skills: Array<Skill>;
};

export type SkillRelease = {
  date: Scalars['String']['output'];
  notes: Array<Scalars['String']['output']>;
  version: Scalars['Int']['output'];
};

export type SkillVersion = {
  notes: Scalars['String']['output'];
  sizeBytes: Scalars['Int']['output'];
  uploadedAt: Scalars['DateTime']['output'];
  uploadedByUsername: Scalars['String']['output'];
  version: Scalars['Int']['output'];
  viaAgent: Scalars['Boolean']['output'];
};

export type SortDirection =
  | 'ASC'
  | 'DESC';

export type StorageAction = {
  action: Scalars['String']['output'];
  actor: ModuleActor;
  before?: Maybe<Scalars['DateTime']['output']>;
  bucket?: Maybe<Scalars['String']['output']>;
  bytes: Scalars['Int']['output'];
  cancelRequestedAt?: Maybe<Scalars['DateTime']['output']>;
  cancelledBy?: Maybe<ModuleActor>;
  error?: Maybe<Scalars['String']['output']>;
  finishedAt?: Maybe<Scalars['DateTime']['output']>;
  freed: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  olderThanDays?: Maybe<Scalars['Int']['output']>;
  operationId?: Maybe<Scalars['ID']['output']>;
  operationName?: Maybe<Scalars['String']['output']>;
  plannedBytes: Scalars['Int']['output'];
  plannedRecordings: Scalars['Int']['output'];
  reclaimVolumes: Array<StorageReclaimVolume>;
  recordings: Scalars['Int']['output'];
  startedAt: Scalars['DateTime']['output'];
  status: Scalars['String']['output'];
  step?: Maybe<Scalars['String']['output']>;
  stepAt?: Maybe<Scalars['DateTime']['output']>;
  vacuumPaused: Scalars['Boolean']['output'];
  volumes: Scalars['Int']['output'];
};

export type StorageActionConnection = {
  edges: Array<StorageActionEdge>;
  nodes: Array<StorageAction>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type StorageActionEdge = {
  cursor: Scalars['String']['output'];
  node: StorageAction;
};

export type StorageBucket = {
  deletedBytes: Scalars['Int']['output'];
  name: Scalars['String']['output'];
  objectBytes: Scalars['Int']['output'];
  objects: Scalars['Int']['output'];
  purposes: Array<Scalars['String']['output']>;
  readOnlyVolumes: Scalars['Int']['output'];
  size: Scalars['Int']['output'];
  volumes: Scalars['Int']['output'];
  writableVolumes: Scalars['Int']['output'];
};

export type StorageCleanupOperation = {
  bytes: Scalars['Int']['output'];
  operationId: Scalars['ID']['output'];
  operationName?: Maybe<Scalars['String']['output']>;
  recordings: Scalars['Int']['output'];
};

export type StorageCleanupOperationConnection = {
  edges: Array<StorageCleanupOperationEdge>;
  nodes: Array<StorageCleanupOperation>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type StorageCleanupOperationEdge = {
  cursor: Scalars['String']['output'];
  node: StorageCleanupOperation;
};

export type StorageCleanupPreview = {
  before: Scalars['DateTime']['output'];
  bytes: Scalars['Int']['output'];
  olderThanDays: Scalars['Int']['output'];
  operations: StorageCleanupOperationConnection;
  recordings: Scalars['Int']['output'];
};

export type StorageConsumer = {
  bytes: Scalars['Int']['output'];
  kind: Scalars['String']['output'];
  objects: Scalars['Int']['output'];
  operationId?: Maybe<Scalars['ID']['output']>;
  operationName?: Maybe<Scalars['String']['output']>;
  purpose: Scalars['String']['output'];
};

export type StorageConsumerConnection = {
  edges: Array<StorageConsumerEdge>;
  nodes: Array<StorageConsumer>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type StorageConsumerEdge = {
  cursor: Scalars['String']['output'];
  node: StorageConsumer;
};

export type StorageDisk = {
  dir?: Maybe<Scalars['String']['output']>;
  error?: Maybe<Scalars['String']['output']>;
  free: Scalars['Int']['output'];
  maxVolumes: Scalars['Int']['output'];
  node: Scalars['String']['output'];
  total: Scalars['Int']['output'];
  used: Scalars['Int']['output'];
  volumes: Scalars['Int']['output'];
};

export type StorageReclaimVolume = {
  bucket: Scalars['String']['output'];
  deletedBytes: Scalars['Int']['output'];
  finishedAt?: Maybe<Scalars['DateTime']['output']>;
  freed: Scalars['Int']['output'];
  id: Scalars['Int']['output'];
  msg?: Maybe<Scalars['String']['output']>;
  server: Scalars['String']['output'];
  size: Scalars['Int']['output'];
  startedAt?: Maybe<Scalars['DateTime']['output']>;
  state: Scalars['String']['output'];
};

export type StorageRetention = {
  enabled: Scalars['Boolean']['output'];
  lastRun?: Maybe<StorageAction>;
  nextRunAt?: Maybe<Scalars['DateTime']['output']>;
  olderThanDays: Scalars['Int']['output'];
  updatedAt?: Maybe<Scalars['DateTime']['output']>;
  updatedBy?: Maybe<ModuleActor>;
};

export type StorageSeaweedFs = {
  configured: Scalars['Boolean']['output'];
  error?: Maybe<Scalars['String']['output']>;
  freeSlots: Scalars['Int']['output'];
  leader?: Maybe<Scalars['String']['output']>;
  reachable: Scalars['Boolean']['output'];
  slots: Scalars['Int']['output'];
  version?: Maybe<Scalars['String']['output']>;
};

export type StorageStatus = {
  at: Scalars['DateTime']['output'];
  buckets: Array<StorageBucket>;
  disks: Array<StorageDisk>;
  recordsError?: Maybe<Scalars['String']['output']>;
  seaweedfs: StorageSeaweedFs;
  warnings: Array<StorageWarning>;
};

export type StorageWarning = {
  bucket?: Maybe<Scalars['String']['output']>;
  code: Scalars['String']['output'];
  level: Scalars['String']['output'];
  message: Scalars['String']['output'];
};

export type Subscription = {
  agentActivity: AgentActivityEvent;
  buildChanged: BuildEvent;
  credentialChanged: CredentialEvent;
  distributionChannelChanged: DistributionChannelEvent;
  fileBrowserChanged: FsChange;
  hashChanged: HashEvent;
  machineChanged: MachineEvent;
  minionListenerChanged: MinionListenerEvent;
  minionSessionChanged: MinionSessionEvent;
  minionTargetChanged: MinionTargetEvent;
  minionTaskChanged: MinionTask;
  moduleChanged: ModuleEvent;
  moduleLogs: ModuleLogEvent;
  myAgentActionOccurred: AgentActivityEvent;
  myCredentialChanged: CredentialEvent;
  myHashChanged: HashEvent;
  mySessionChanged: SessionEvent;
  operationChanged: OperationEvent;
  operationFileChanged: OperationFileEvent;
  operationMemberChanged: OperationMemberEvent;
  operationalPortChanged: OperationalPortEvent;
  registryBrowserChanged: RegChange;
  sessionChanged: SessionEvent;
  skillChanged: SkillEvent;
  taskChanged: TaskEvent;
  timelineEventAdded: TimelineEvent;
  userChanged: UserEvent;
  vpnTunnelChanged: VpnTunnelEvent;
  wikiDocumentChanged: WikiDocumentEvent;
  wikiDocumentPresenceChanged: WikiDocumentPresenceEvent;
};


export type SubscriptionAgentActivityArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionBuildChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionCredentialChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionFileBrowserChangedArgs = {
  sessionId: Scalars['ID']['input'];
};


export type SubscriptionHashChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionMachineChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionMinionListenerChangedArgs = {
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionMinionSessionChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionMinionTargetChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionMinionTaskChangedArgs = {
  sessionId: Scalars['ID']['input'];
};


export type SubscriptionModuleLogsArgs = {
  instance: Scalars['ID']['input'];
  minLevel?: InputMaybe<ModuleLogLevel>;
};


export type SubscriptionMyCredentialChangedArgs = {
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type SubscriptionMyHashChangedArgs = {
  operationIds?: InputMaybe<Array<Scalars['ID']['input']>>;
};


export type SubscriptionOperationChangedArgs = {
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionOperationFileChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionOperationMemberChangedArgs = {
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionOperationalPortChangedArgs = {
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionRegistryBrowserChangedArgs = {
  sessionId: Scalars['ID']['input'];
};


export type SubscriptionSessionChangedArgs = {
  userId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionTaskChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionTimelineEventAddedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionVpnTunnelChangedArgs = {
  operationId?: InputMaybe<Scalars['ID']['input']>;
};


export type SubscriptionWikiDocumentChangedArgs = {
  operationId: Scalars['ID']['input'];
};


export type SubscriptionWikiDocumentPresenceChangedArgs = {
  operationId: Scalars['ID']['input'];
};

export type TableRowAction = {
  command: Scalars['String']['output'];
  id: Scalars['String']['output'];
  label: Scalars['String']['output'];
  mode: Scalars['String']['output'];
  params: Array<TableRowParam>;
};

export type TableRowParam = {
  columns: Array<Scalars['String']['output']>;
  param: Scalars['String']['output'];
};

export type Task = {
  assignees: Array<User>;
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  credentialReferences: Array<Credential>;
  deletedAt?: Maybe<Scalars['DateTime']['output']>;
  description: Scalars['String']['output'];
  doneAt?: Maybe<Scalars['DateTime']['output']>;
  id: Scalars['ID']['output'];
  lastUpdatedAt?: Maybe<Scalars['DateTime']['output']>;
  lastUpdatedBy?: Maybe<User>;
  name: Scalars['String']['output'];
  operation: Operation;
  operationId: Scalars['ID']['output'];
  profitDescription: Scalars['String']['output'];
  profitScore: Scalars['Int']['output'];
  rev: Scalars['Int']['output'];
  riskDescription: Scalars['String']['output'];
  riskScore: Scalars['Int']['output'];
  stage: TaskStage;
  status: TaskStatus;
  summary: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
  wikiReferences: Array<WikiDocument>;
};

export type TaskConnection = {
  edges: Array<TaskEdge>;
  nodes: Array<Task>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type TaskEdge = {
  cursor: Scalars['String']['output'];
  node: Task;
};

export type TaskEvent = {
  action: EventAction;
  operationId: Scalars['ID']['output'];
  task?: Maybe<Task>;
  taskId: Scalars['ID']['output'];
};

export type TaskStage =
  | 'BACKLOG'
  | 'DONE'
  | 'IN_PROCESS'
  | 'TODO';

export type TaskStatus =
  | 'FAIL'
  | 'SUCCESS'
  | 'UNDEFINED';

export type TasksCreated = {
  errors: Array<BulkError>;
  tasks: Array<Task>;
};

export type TimelineBucket = {
  bucketStart: Scalars['String']['output'];
  count: Scalars['Int']['output'];
  topicCounts: Array<TimelineTopicCount>;
};

export type TimelineEvent = {
  actor?: Maybe<User>;
  actorKind: Scalars['String']['output'];
  actorLabel: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  metadata: Scalars['String']['output'];
  occurredAt: Scalars['DateTime']['output'];
  operationId: Scalars['ID']['output'];
  subjectId: Scalars['ID']['output'];
  subjectKind: Scalars['String']['output'];
  subjectName: Scalars['String']['output'];
  topic: Scalars['String']['output'];
};

export type TimelineEventConnection = {
  edges: Array<TimelineEventEdge>;
  nodes: Array<TimelineEvent>;
  pageInfo: PageInfo;
};

export type TimelineEventEdge = {
  cursor: Scalars['String']['output'];
  node: TimelineEvent;
};

export type TimelineGranularity =
  | 'DAY'
  | 'MONTH'
  | 'WEEK';

export type TimelineTopicCount = {
  color: Scalars['String']['output'];
  count: Scalars['Int']['output'];
  emoji: Scalars['String']['output'];
  icon: Scalars['String']['output'];
  subjectKind: Scalars['String']['output'];
  topic: Scalars['String']['output'];
};

export type UpdateAgentKeyInput = {
  allowCommands?: InputMaybe<Scalars['Boolean']['input']>;
  allowTunnels?: InputMaybe<Scalars['Boolean']['input']>;
  allowWrites?: InputMaybe<Scalars['Boolean']['input']>;
  approveCommands?: InputMaybe<Scalars['Boolean']['input']>;
  commands?: InputMaybe<Array<Scalars['String']['input']>>;
  maxRole?: InputMaybe<OperationRole>;
  name?: InputMaybe<Scalars['String']['input']>;
  operationScopes?: InputMaybe<Array<Scalars['ID']['input']>>;
};

export type UpdateCredentialInput = {
  algorithm?: InputMaybe<Scalars['String']['input']>;
  certificate?: InputMaybe<Scalars['String']['input']>;
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  expiresAt?: InputMaybe<Scalars['DateTime']['input']>;
  hash?: InputMaybe<Scalars['String']['input']>;
  hex?: InputMaybe<Scalars['String']['input']>;
  key?: InputMaybe<Scalars['String']['input']>;
  keys?: InputMaybe<Array<CredentialKeyInput>>;
  name?: InputMaybe<Scalars['String']['input']>;
  passphrase?: InputMaybe<Scalars['String']['input']>;
  password?: InputMaybe<Scalars['String']['input']>;
  privateKey?: InputMaybe<Scalars['String']['input']>;
  properties?: InputMaybe<Array<CredentialPropertyInput>>;
  realm?: InputMaybe<Scalars['String']['input']>;
  service?: InputMaybe<Scalars['String']['input']>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  ticket?: InputMaybe<Scalars['String']['input']>;
  type?: InputMaybe<CredentialType>;
  username?: InputMaybe<Scalars['String']['input']>;
  validity?: InputMaybe<CredentialValidity>;
};

export type UpdateCustomTimelineEventInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  occurredAt?: InputMaybe<Scalars['DateTime']['input']>;
};

export type UpdateHashInput = {
  comment?: InputMaybe<Scalars['String']['input']>;
  credentialId?: InputMaybe<Scalars['ID']['input']>;
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  status?: InputMaybe<HashStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  value?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateMachineInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  hostname?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  interfaces?: InputMaybe<Array<NetworkInterfaceInput>>;
  logins?: InputMaybe<Array<LoginInput>>;
  os?: InputMaybe<Scalars['String']['input']>;
  routes?: InputMaybe<Array<RouteInput>>;
};

export type UpdateOperationInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateOwnProfileInput = {
  currentPassword: Scalars['String']['input'];
  password?: InputMaybe<Scalars['String']['input']>;
  username?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateTaskInput = {
  description?: InputMaybe<Scalars['String']['input']>;
  expectedRev?: InputMaybe<Scalars['Int']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  profitDescription?: InputMaybe<Scalars['String']['input']>;
  profitScore?: InputMaybe<Scalars['Int']['input']>;
  riskDescription?: InputMaybe<Scalars['String']['input']>;
  riskScore?: InputMaybe<Scalars['Int']['input']>;
};

export type UpdateUserInput = {
  active?: InputMaybe<Scalars['Boolean']['input']>;
  password?: InputMaybe<Scalars['String']['input']>;
  roles?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  username?: InputMaybe<Scalars['String']['input']>;
};

export type UpdateWikiDocumentInput = {
  color?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  pageType?: InputMaybe<Scalars['String']['input']>;
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
  sortOrder?: InputMaybe<Scalars['String']['input']>;
  status?: InputMaybe<WikiDocumentStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']>>;
  title?: InputMaybe<Scalars['String']['input']>;
};

export type User = {
  active: Scalars['Boolean']['output'];
  apiKey?: Maybe<ApiKey>;
  authSource: Scalars['String']['output'];
  completedGuides: Array<Scalars['String']['output']>;
  createdAt: Scalars['DateTime']['output'];
  frequentIcons: Array<Scalars['String']['output']>;
  hiddenIdentities: Array<Scalars['String']['output']>;
  id: Scalars['ID']['output'];
  recentOperations: Array<Operation>;
  roles: Array<Scalars['String']['output']>;
  skillDownloadedAt?: Maybe<Scalars['DateTime']['output']>;
  skillDownloadedVersion?: Maybe<Scalars['Int']['output']>;
  skillUpdateSnoozedVersion?: Maybe<Scalars['Int']['output']>;
  updatedAt: Scalars['DateTime']['output'];
  username: Scalars['String']['output'];
};

export type UserConnection = {
  edges: Array<UserEdge>;
  nodes: Array<User>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type UserEdge = {
  cursor: Scalars['String']['output'];
  node: User;
};

export type UserEvent = {
  action: EventAction;
  user?: Maybe<User>;
  userId: Scalars['ID']['output'];
  username?: Maybe<Scalars['String']['output']>;
};

export type UserSortField =
  | 'CREATED_AT'
  | 'USERNAME';

export type UserSuggestion = {
  id: Scalars['ID']['output'];
  username: Scalars['String']['output'];
};

export type VpnTunnel = {
  clients: Scalars['Int']['output'];
  id: Scalars['ID']['output'];
  listening: Scalars['Boolean']['output'];
  open: Scalars['Int']['output'];
  openedAt: Scalars['DateTime']['output'];
  openedBy: Scalars['ID']['output'];
  openedByName?: Maybe<Scalars['String']['output']>;
  operationId: Scalars['ID']['output'];
  operationName: Scalars['String']['output'];
  routes: Array<Scalars['String']['output']>;
  sessionId: Scalars['ID']['output'];
  sessionNumber: Scalars['Int']['output'];
  stopsAt?: Maybe<Scalars['DateTime']['output']>;
  streams: Scalars['Int']['output'];
  taskId: Scalars['ID']['output'];
};

export type VpnTunnelConnection = {
  edges: Array<VpnTunnelEdge>;
  nodes: Array<VpnTunnel>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type VpnTunnelEdge = {
  cursor: Scalars['String']['output'];
  node: VpnTunnel;
};

export type VpnTunnelEvent = {
  action: EventAction;
  id: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
  tunnel?: Maybe<VpnTunnel>;
};

export type WikiContentEdit = {
  document: WikiDocument;
  replacements: Scalars['Int']['output'];
};

export type WikiContentMode =
  | 'APPEND'
  | 'PREPEND'
  | 'REPLACE';

export type WikiDocument = {
  ancestors: Array<WikiDocumentAncestor>;
  backlinks: Array<WikiDocument>;
  checklistAnswered: Scalars['Int']['output'];
  checklistRequired: Scalars['Int']['output'];
  checklistTotal: Scalars['Int']['output'];
  childCount: Scalars['Int']['output'];
  childDocuments: Array<WikiDocument>;
  color: Scalars['String']['output'];
  content: Scalars['String']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  deletedAt?: Maybe<Scalars['DateTime']['output']>;
  deletedBy?: Maybe<User>;
  emoji: Scalars['String']['output'];
  excerpt: Scalars['String']['output'];
  hasContent: Scalars['Boolean']['output'];
  icon: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  isTemplate: Scalars['Boolean']['output'];
  kind: WikiDocumentKind;
  lastBackupAt?: Maybe<Scalars['DateTime']['output']>;
  lastUpdatedAt?: Maybe<Scalars['DateTime']['output']>;
  lastUpdatedBy?: Maybe<User>;
  operationId: Scalars['ID']['output'];
  pageType?: Maybe<Scalars['String']['output']>;
  parentDocument?: Maybe<WikiDocument>;
  parentDocumentId?: Maybe<Scalars['ID']['output']>;
  sortOrder: Scalars['String']['output'];
  sourceTemplateId?: Maybe<Scalars['ID']['output']>;
  status: WikiDocumentStatus;
  tags: Array<Scalars['String']['output']>;
  taskBacklinks: Array<Task>;
  title: Scalars['String']['output'];
  updatedAt: Scalars['DateTime']['output'];
};


export type WikiDocumentExcerptArgs = {
  maxLength?: InputMaybe<Scalars['Int']['input']>;
};

export type WikiDocumentAncestor = {
  color: Scalars['String']['output'];
  emoji: Scalars['String']['output'];
  icon: Scalars['String']['output'];
  id: Scalars['ID']['output'];
  isDeleted: Scalars['Boolean']['output'];
  kind: WikiDocumentKind;
  title: Scalars['String']['output'];
};

export type WikiDocumentBackup = {
  content: Scalars['String']['output'];
  contentLength: Scalars['Int']['output'];
  createdAt: Scalars['DateTime']['output'];
  createdBy?: Maybe<User>;
  description: Scalars['String']['output'];
  documentId: Scalars['ID']['output'];
  id: Scalars['ID']['output'];
  kind: WikiDocumentKind;
  title: Scalars['String']['output'];
  trigger: WikiDocumentBackupTrigger;
};

export type WikiDocumentBackupConnection = {
  edges: Array<WikiDocumentBackupEdge>;
  nodes: Array<WikiDocumentBackup>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type WikiDocumentBackupEdge = {
  cursor: Scalars['String']['output'];
  node: WikiDocumentBackup;
};

export type WikiDocumentBackupTrigger =
  | 'AUTO'
  | 'MANUAL';

export type WikiDocumentConnection = {
  edges: Array<WikiDocumentEdge>;
  nodes: Array<WikiDocument>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type WikiDocumentEdge = {
  cursor: Scalars['String']['output'];
  node: WikiDocument;
};

export type WikiDocumentEditor = {
  connectedAt: Scalars['DateTime']['output'];
  userId: Scalars['ID']['output'];
  username: Scalars['String']['output'];
};

export type WikiDocumentEvent = {
  action: EventAction;
  document?: Maybe<WikiDocument>;
  documentId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
  parentDocumentId?: Maybe<Scalars['ID']['output']>;
  previousParentDocumentId?: Maybe<Scalars['ID']['output']>;
};

export type WikiDocumentKind =
  | 'DOCUMENT'
  | 'DRAWING';

export type WikiDocumentPresence = {
  activeEditors: Array<WikiDocumentEditor>;
  documentId: Scalars['ID']['output'];
};

export type WikiDocumentPresenceEvent = {
  action: PresenceAction;
  documentId: Scalars['ID']['output'];
  operationId: Scalars['ID']['output'];
  userId: Scalars['ID']['output'];
  username: Scalars['String']['output'];
};

export type WikiDocumentSortField =
  | 'CREATED_AT'
  | 'UPDATED_AT';

export type WikiDocumentStatus =
  | 'DEPRECATED'
  | 'DRAFT'
  | 'STABLE';

export type WikiDocumentVisit = {
  document: WikiDocument;
  id: Scalars['ID']['output'];
  visitedAt: Scalars['DateTime']['output'];
};

export type WikiDocumentVisitConnection = {
  edges: Array<WikiDocumentVisitEdge>;
  nodes: Array<WikiDocumentVisit>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type WikiDocumentVisitEdge = {
  cursor: Scalars['String']['output'];
  node: WikiDocumentVisit;
};

export type WikiPageTypeCount = {
  count: Scalars['Int']['output'];
  pageType: Scalars['String']['output'];
};

export type WikiSearchConnection = {
  nodes: Array<WikiSearchHit>;
  pageInfo: PageInfo;
  totalCount: Scalars['Int']['output'];
};

export type WikiSearchHit = {
  document: WikiDocument;
  matchRanges: Array<WikiSearchMatchRange>;
  score?: Maybe<Scalars['Float']['output']>;
  snippet: Scalars['String']['output'];
};

export type WikiSearchMatchRange = {
  end: Scalars['Int']['output'];
  start: Scalars['Int']['output'];
};

export type WikiTagCount = {
  count: Scalars['Int']['output'];
  tag: Scalars['String']['output'];
};

export type AgentActionFieldsFragment = { id: string, agentKeyId: string, agentName: string, tool: string, write: boolean, outcome: AgentActionOutcome, error?: string | null, arguments: string, durationMs: number, occurredAt: string, operation?: { id: string, name: string } | null };

export type MyAgentActionsQueryVariables = Exact<{
  agentKeyId?: InputMaybe<Scalars['ID']['input']>;
  operationId?: InputMaybe<Scalars['ID']['input']>;
  writesOnly?: InputMaybe<Scalars['Boolean']['input']>;
  outcomes?: InputMaybe<Array<AgentActionOutcome> | AgentActionOutcome>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MyAgentActionsQuery = { myAgentActions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, agentKeyId: string, agentName: string, tool: string, write: boolean, outcome: AgentActionOutcome, error?: string | null, arguments: string, durationMs: number, occurredAt: string, operation?: { id: string, name: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MyAgentActivitySummaryQueryVariables = Exact<{ [key: string]: never; }>;


export type MyAgentActivitySummaryQuery = { myAgentActivitySummary: Array<{ agentKeyId: string, agentName: string, actions: number, operations: number, lastSeen: string }> };

export type MyAgentActionOccurredSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type MyAgentActionOccurredSubscription = { myAgentActionOccurred: { agentKeyId: string, agentName: string, tool: string, write: boolean, outcome: string, operationId: string } };

export type AgentActivitySubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type AgentActivitySubscription = { agentActivity: { operationId: string, agentKeyId: string, agentName: string, agentLabel: string, ownerUserId: string, tool: string, write: boolean, outcome: string, summary: string } };

export type AgentKeyFieldsFragment = { id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> };

export type MyAgentKeysQueryVariables = Exact<{ [key: string]: never; }>;


export type MyAgentKeysQuery = { myAgentKeys: Array<{ id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> }> };

export type CreateAgentKeyMutationVariables = Exact<{
  input: CreateAgentKeyInput;
}>;


export type CreateAgentKeyMutation = { createAgentKey: { token: string, agentKey: { id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> } } };

export type RegenerateAgentKeyMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type RegenerateAgentKeyMutation = { regenerateAgentKey: { token: string, agentKey: { id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> } } };

export type UpdateAgentKeyMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateAgentKeyInput;
}>;


export type UpdateAgentKeyMutation = { updateAgentKey: { id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> } };

export type SetAgentKeyEnabledMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  enabled: Scalars['Boolean']['input'];
}>;


export type SetAgentKeyEnabledMutation = { setAgentKeyEnabled: { id: string, keyId: string, name: string, enabled: boolean, maxRole: OperationRole, allowWrites: boolean, allowCommands: boolean, approveCommands: boolean, allowTunnels: boolean, commands: Array<string>, lastUsedAt?: string | null, createdAt: string, updatedAt: string, operationScopes: Array<{ id: string, name: string }> } };

export type DeleteAgentKeyMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteAgentKeyMutation = { deleteAgentKey: boolean };

export type AgentKeyOperationsQueryVariables = Exact<{
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type AgentKeyOperationsQuery = { operations: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, name: string, members: Array<{ role: OperationRole, user: { id: string } }> } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type ApiKeyFieldsFragment = { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string };

export type MyApiKeyQueryVariables = Exact<{ [key: string]: never; }>;


export type MyApiKeyQuery = { myAPIKey?: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } | null };

export type CreateMyApiKeyMutationVariables = Exact<{
  input?: InputMaybe<ApiKeyInput>;
}>;


export type CreateMyApiKeyMutation = { createMyAPIKey: { token: string, apiKey: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } } };

export type RegenerateMyApiKeyMutationVariables = Exact<{
  input?: InputMaybe<ApiKeyInput>;
}>;


export type RegenerateMyApiKeyMutation = { regenerateMyAPIKey: { token: string, apiKey: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } } };

export type SetMyApiKeyEnabledMutationVariables = Exact<{
  enabled: Scalars['Boolean']['input'];
}>;


export type SetMyApiKeyEnabledMutation = { setMyAPIKeyEnabled: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } };

export type DeleteMyApiKeyMutationVariables = Exact<{ [key: string]: never; }>;


export type DeleteMyApiKeyMutation = { deleteMyAPIKey: boolean };

export type AdminSetApiKeyEnabledMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
  enabled: Scalars['Boolean']['input'];
}>;


export type AdminSetApiKeyEnabledMutation = { adminSetAPIKeyEnabled: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } };

export type AdminDeleteApiKeyMutationVariables = Exact<{
  userId: Scalars['ID']['input'];
}>;


export type AdminDeleteApiKeyMutation = { adminDeleteAPIKey: boolean };

export type BuildSchemaFieldsFragment = { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> };

export type BuildFileFieldsFragment = { id: string, operationId: string, name: string, size: number, sha256: string, mediaType?: string | null, createdAt: string };

export type BuildRecipeFieldsFragment = { id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, createdAt: string, updatedAt: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> };

export type BuildFieldsFragment = { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } };

export type FactoryKindsQueryVariables = Exact<{ [key: string]: never; }>;


export type FactoryKindsQuery = { factoryKinds: Array<{ moduleName: string, icon: string, iconLight: string, instances: Array<{ instance: string, version: string, dev: boolean, schemaVersion: number, current: boolean, commands: Array<string>, schema: { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> } }>, schema: { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> } }> };

export type BuildFilesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type BuildFilesQuery = { buildFiles: Array<{ id: string, operationId: string, name: string, size: number, sha256: string, mediaType?: string | null, createdAt: string }> };

export type BuildsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  states?: InputMaybe<Array<BuildState> | BuildState>;
  moduleNames?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  targets?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  platforms?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  kinds?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type BuildsQuery = { builds: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type BuildCandidatesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type BuildCandidatesQuery = { builds: { nodes: Array<{ id: string, description: string, moduleName: string, target: string, kind: string, platform: string, createdAt: string, artifact?: { filename: string, size: number, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean } | null }> } };

export type BuildQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BuildQuery = { build?: { values: unknown, commands: Array<string>, connections: unknown, connectionDescriptions: Array<string>, failover: unknown, maxTasks?: number | null, compression?: string | null, uniqueErrorCodes: boolean, commandLoader: boolean, crypto?: unknown | null, envelope: string, codec?: unknown | null, warnings: Array<string>, id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, bundledInto: Array<{ id: string, description: string, moduleName: string, target: string, kind: string, platform: string, state: BuildState, format?: string | null, filename?: string | null, createdAt: string }>, errorCodes: Array<{ exitCode: number, code: number, label: string, description?: string | null, fixed: boolean }>, cancelledBy?: { type: string, id: string, name?: string | null } | null, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } | null };

export type BuildLogQueryVariables = Exact<{
  id: Scalars['ID']['input'];
  after?: InputMaybe<Scalars['Int']['input']>;
}>;


export type BuildLogQuery = { buildLog?: { live: boolean, cursor: number, more: boolean, trimmed: number, lines: Array<{ step?: string | null, at?: string | null, text: string, missing?: number | null }> } | null };

export type BuildRequestQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BuildRequestQuery = { build?: { id: string, request?: string | null, instance?: string | null, startedAt?: string | null } | null };

export type CreateBuildMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: BuildInput;
}>;


export type CreateBuildMutation = { createBuild: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type CancelBuildMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CancelBuildMutation = { cancelBuild: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type DeleteBuildMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteBuildMutation = { deleteBuild: boolean };

export type DeleteBuildsMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  ids?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  matching?: InputMaybe<BuildMatchInput>;
}>;


export type DeleteBuildsMutation = { deleteBuilds: number };

export type UpdateBuildDescriptionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  description: Scalars['String']['input'];
}>;


export type UpdateBuildDescriptionMutation = { updateBuildDescription: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type SetBuildAllowNewSessionsMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  allow: Scalars['Boolean']['input'];
}>;


export type SetBuildAllowNewSessionsMutation = { setBuildAllowNewSessions: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type DeleteBuildArtifactMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteBuildArtifactMutation = { deleteBuildArtifact: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type BuildChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type BuildChangedSubscription = { buildChanged: { buildId: string, operationId: string, deleted: boolean } };

export type BuildRecipesQueryVariables = Exact<{
  search?: InputMaybe<Scalars['String']['input']>;
}>;


export type BuildRecipesQuery = { buildRecipes: Array<{ id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, createdAt: string, updatedAt: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> }> };

export type BuildRecipeQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BuildRecipeQuery = { buildRecipe?: { id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, createdAt: string, updatedAt: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null };

export type CreateBuildRecipeMutationVariables = Exact<{
  input: BuildRecipeInput;
}>;


export type CreateBuildRecipeMutation = { createBuildRecipe: { id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, createdAt: string, updatedAt: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } };

export type UpdateBuildRecipeMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: BuildRecipeInput;
}>;


export type UpdateBuildRecipeMutation = { updateBuildRecipe: { id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, createdAt: string, updatedAt: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } };

export type DeleteBuildRecipeMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteBuildRecipeMutation = { deleteBuildRecipe: boolean };

export type RunBuildRecipeMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: RunBuildRecipeInput;
}>;


export type RunBuildRecipeMutation = { runBuildRecipe: { bundleBuild: { id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } }, minionBuilds: Array<{ id: string, operationId: string, persistedSession?: string | null, description: string, moduleName: string, target: string, kind: string, platform: string, schemaVersion: number, state: BuildState, allowNewSessions: boolean, pinnedInstance?: string | null, instance?: string | null, factoryVersion?: string | null, createdAt: string, startedAt?: string | null, finishedAt?: string | null, deadline: string, recipeSnapshot?: { recipeId?: string | null, recipeName: string, nodes: Array<{ id: string, kind: string, label: string, positionX: number, positionY: number, moduleName: string, target: string, schemaVersion: number, platform: string, values: unknown, askFields: Array<string>, commands?: Array<string> | null, askCommands: boolean, compression?: boolean | null, uniqueErrorCodes?: boolean | null, commandLoader?: boolean | null, maxTasks?: number | null, failover?: unknown | null, allowFiles: boolean, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, edges: Array<{ id: string, sourceNodeId: string, targetNodeId: string, targetSlot: string, position: number, fileName: string, askFileName: boolean }> } | null, inputs: Array<{ key: string, source: string, buildId?: string | null, fileId?: string | null, description: string, moduleName: string, target: string, filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, buildDeleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, stages: Array<{ id: string, label: string, core: boolean, state: BuildStageState, message?: string | null, startedAt?: string | null, finishedAt?: string | null }>, artifact?: { filename: string, size: number, sha256: string, mediaType?: string | null, format: string, platform: string, traits: Array<string>, metadata: unknown, deleted: boolean, metadataFields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, sidecars: Array<{ key: string, filename: string, size: number, sha256: string, mediaType?: string | null }>, error?: { code: string, message: string } | null, createdBy: { type: string, id: string, name?: string | null } }> } };

export type ChannelEndpointFieldsFragment = { id: string, operationId: string, name: string, slug: string, description?: string | null, moduleName: string, kind: string, schemaVersion: number, schemaChanged: boolean, values: unknown, revision: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, updatedBy: { type: string, id: string, name?: string | null } };

export type ChannelKindsQueryVariables = Exact<{ [key: string]: never; }>;


export type ChannelKindsQuery = { channelKinds: Array<{ moduleName: string, icon: string, iconLight: string, schema: { version: number, kinds: Array<{ kind: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> } }> };

export type ChannelEndpointsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  moduleNames?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  kinds?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type ChannelEndpointsQuery = { channelEndpoints: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, name: string, slug: string, description?: string | null, moduleName: string, kind: string, schemaVersion: number, schemaChanged: boolean, values: unknown, revision: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, updatedBy: { type: string, id: string, name?: string | null } } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type ChannelEndpointQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ChannelEndpointQuery = { channelEndpoint?: { id: string, operationId: string, name: string, slug: string, description?: string | null, moduleName: string, kind: string, schemaVersion: number, schemaChanged: boolean, values: unknown, revision: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, updatedBy: { type: string, id: string, name?: string | null } } | null };

export type ChannelEndpointExportQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ChannelEndpointExportQuery = { channelEndpointExport: unknown };

export type CreateChannelEndpointMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  moduleName: Scalars['String']['input'];
  input: ChannelEndpointInput;
}>;


export type CreateChannelEndpointMutation = { createChannelEndpoint: { id: string, operationId: string, name: string, slug: string, description?: string | null, moduleName: string, kind: string, schemaVersion: number, schemaChanged: boolean, values: unknown, revision: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, updatedBy: { type: string, id: string, name?: string | null } } };

export type UpdateChannelEndpointMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: ChannelEndpointInput;
  expectedRevision: Scalars['Int']['input'];
}>;


export type UpdateChannelEndpointMutation = { updateChannelEndpoint: { id: string, operationId: string, name: string, slug: string, description?: string | null, moduleName: string, kind: string, schemaVersion: number, schemaChanged: boolean, values: unknown, revision: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, updatedBy: { type: string, id: string, name?: string | null } } };

export type DeleteChannelEndpointMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteChannelEndpointMutation = { deleteChannelEndpoint: boolean };

export type CredentialCommentFieldsFragment = { id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null };

export type CredentialFieldsFragment = { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null };

export type CredentialFieldsWithOperationFragment = { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, operation: { id: string, name: string }, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null };

export type CredentialChipFieldsFragment = { id: string, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }> };

export type CredentialTypesQueryVariables = Exact<{ [key: string]: never; }>;


export type CredentialTypesQuery = { credentialTypes: Array<{ type: CredentialType, label: string, description: string, fields: Array<{ field: CredentialField, label: string, kind: CredentialFieldKind, required: boolean, hint: string }> }> };

export type CredentialChipQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CredentialChipQuery = { credential: { id: string, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }> } };

export type CredentialQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CredentialQuery = { credential: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type CredentialsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  searchFields?: InputMaybe<Array<CredentialSearchField> | CredentialSearchField>;
  type?: InputMaybe<CredentialType>;
  types?: InputMaybe<Array<CredentialType> | CredentialType>;
  tags?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  validity?: InputMaybe<Array<CredentialValidity> | CredentialValidity>;
  sortBy?: InputMaybe<CredentialSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type CredentialsQuery = { credentials: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type CredentialUsageQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CredentialUsageQuery = { credential: { id: string, usage: { builds: number, tasks: number, targets: Array<{ id: string, name: string, moduleName: string, kind: string, buildId: string, accept: Array<CredentialType>, login?: { accepted: boolean, at: string } | null }>, endpoints: Array<{ id: string, name: string, moduleName: string, kind: string, accept: Array<CredentialType> }> } } };

export type CredentialTagsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type CredentialTagsQuery = { credentialTags: Array<string> };

export type CredentialSourceHashesQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CredentialSourceHashesQuery = { credential: { id: string, sourceHashes: Array<{ id: string, value: string, status: HashStatus }> } };

export type CredentialBacklinksQueryVariables = Exact<{
  credentialId: Scalars['ID']['input'];
}>;


export type CredentialBacklinksQuery = { wikiDocumentsReferencingCredential: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> }> };

export type MyCredentialsQueryVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  searchFields?: InputMaybe<Array<CredentialSearchField> | CredentialSearchField>;
  type?: InputMaybe<CredentialType>;
  types?: InputMaybe<Array<CredentialType> | CredentialType>;
  tags?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  validity?: InputMaybe<Array<CredentialValidity> | CredentialValidity>;
  sortBy?: InputMaybe<CredentialSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MyCredentialsQuery = { myCredentials: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, operation: { id: string, name: string }, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MyCredentialTagsQueryVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type MyCredentialTagsQuery = { myCredentialTags: Array<string> };

export type CreateCredentialMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: CreateCredentialInput;
}>;


export type CreateCredentialMutation = { createCredential: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type UpdateCredentialMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateCredentialInput;
}>;


export type UpdateCredentialMutation = { updateCredential: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type DeleteCredentialMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteCredentialMutation = { deleteCredential: boolean };

export type AddCredentialCommentMutationVariables = Exact<{
  credentialId: Scalars['ID']['input'];
  text: Scalars['String']['input'];
}>;


export type AddCredentialCommentMutation = { addCredentialComment: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type UpdateCredentialCommentMutationVariables = Exact<{
  credentialId: Scalars['ID']['input'];
  commentId: Scalars['ID']['input'];
  text: Scalars['String']['input'];
}>;


export type UpdateCredentialCommentMutation = { updateCredentialComment: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type DeleteCredentialCommentMutationVariables = Exact<{
  credentialId: Scalars['ID']['input'];
  commentId: Scalars['ID']['input'];
}>;


export type DeleteCredentialCommentMutation = { deleteCredentialComment: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } };

export type CredentialChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type CredentialChangedSubscription = { credentialChanged: { action: EventAction, credentialId: string, operationId: string, credential?: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } | null } };

export type MyCredentialChangedSubscriptionVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type MyCredentialChangedSubscription = { myCredentialChanged: { action: EventAction, credentialId: string, operationId: string, credential?: { id: string, rev: number, operationId: string, name: string, type: CredentialType, legacyType?: string | null, username: string, realm: string, password: string, key: string, passphrase: string, certificate: string, privateKey: string, ticket: string, service: string, expiresAt?: string | null, hash: string, hex: string, algorithm: string, validity: CredentialValidity, tags: Array<string>, viewerCanModerateComments: boolean, backlinkCount: number, createdAt: string, updatedAt: string, operation: { id: string, name: string }, keys: Array<{ name: string, content: string }>, properties: Array<{ name: string, value: string }>, comments: Array<{ id: string, text: string, createdAt: string, updatedAt: string, author?: { id: string, username: string } | null }>, createdBy?: { id: string, username: string } | null } | null } };

export type FsTaskRefFieldsFragment = { taskId: string, sessionId: string, number: number, user?: string | null };

export type FsEntryFieldsFragment = { path: string, name: string, parent?: string | null, sep: string, type: string, size?: number | null, modified?: number | null, mode?: string | null, owner?: string | null, group?: string | null, target?: string | null, hidden: boolean, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, downloaded: Array<{ taskId: string, fileId?: string | null, size: number, sha256?: string | null, stream: boolean, at: string }>, streamed: Array<{ taskId: string, size: number, sha256?: string | null, at: string }>, uploaded: Array<{ taskId: string, size: number, sha256?: string | null, stream: boolean, by?: string | null, at: string }>, volume?: { kind: string, device?: string | null, label?: string | null, fs?: string | null, size?: number | null, free?: number | null, readOnly: boolean, noMedia: boolean, seenAt: string, seenBy: { taskId: string, sessionId: string, number: number, user?: string | null } } | null };

export type FileBrowserQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type FileBrowserQuery = { fileBrowser: { key: string, networkHosts: Array<string>, sessions: Array<{ id: string, number: number, host?: string | null, user?: string | null, state: string, lastSeenAt?: string | null }>, shareCredentials: Array<{ path: string, credentialId?: string | null, credentialName?: string | null }> } };

export type SetFileBrowserShareCredentialMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  path: Scalars['String']['input'];
  credentialId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type SetFileBrowserShareCredentialMutation = { setFileBrowserShareCredential: { path: string, credentialId?: string | null, credentialName?: string | null } };

export type DeleteFileBrowserTreeMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  path: Scalars['String']['input'];
  reason: Scalars['String']['input'];
}>;


export type DeleteFileBrowserTreeMutation = { deleteFileBrowserTree: { deletedEntries: number, deletedFiles: number } };

export type FileBrowserEntriesQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  path?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
  foldersOnly?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type FileBrowserEntriesQuery = { fileBrowserEntries: { entries: Array<{ path: string, name: string, parent?: string | null, sep: string, type: string, size?: number | null, modified?: number | null, mode?: string | null, owner?: string | null, group?: string | null, target?: string | null, hidden: boolean, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, downloaded: Array<{ taskId: string, fileId?: string | null, size: number, sha256?: string | null, stream: boolean, at: string }>, streamed: Array<{ taskId: string, size: number, sha256?: string | null, at: string }>, uploaded: Array<{ taskId: string, size: number, sha256?: string | null, stream: boolean, by?: string | null, at: string }>, volume?: { kind: string, device?: string | null, label?: string | null, fs?: string | null, size?: number | null, free?: number | null, readOnly: boolean, noMedia: boolean, seenAt: string, seenBy: { taskId: string, sessionId: string, number: number, user?: string | null } } | null }>, pageInfo: { endCursor?: string | null }, folder?: { path: string, name: string, parent?: string | null, sep: string, type: string, size?: number | null, modified?: number | null, mode?: string | null, owner?: string | null, group?: string | null, target?: string | null, hidden: boolean, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, downloaded: Array<{ taskId: string, fileId?: string | null, size: number, sha256?: string | null, stream: boolean, at: string }>, streamed: Array<{ taskId: string, size: number, sha256?: string | null, at: string }>, uploaded: Array<{ taskId: string, size: number, sha256?: string | null, stream: boolean, by?: string | null, at: string }>, volume?: { kind: string, device?: string | null, label?: string | null, fs?: string | null, size?: number | null, free?: number | null, readOnly: boolean, noMedia: boolean, seenAt: string, seenBy: { taskId: string, sessionId: string, number: number, user?: string | null } } | null } | null } };

export type FileBrowserSearchQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  query: Scalars['String']['input'];
  host?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type FileBrowserSearchQuery = { fileBrowserSearch: { entries: Array<{ path: string, name: string, parent?: string | null, sep: string, type: string, size?: number | null, modified?: number | null, mode?: string | null, owner?: string | null, group?: string | null, target?: string | null, hidden: boolean, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, downloaded: Array<{ taskId: string, fileId?: string | null, size: number, sha256?: string | null, stream: boolean, at: string }>, streamed: Array<{ taskId: string, size: number, sha256?: string | null, at: string }>, uploaded: Array<{ taskId: string, size: number, sha256?: string | null, stream: boolean, by?: string | null, at: string }>, volume?: { kind: string, device?: string | null, label?: string | null, fs?: string | null, size?: number | null, free?: number | null, readOnly: boolean, noMedia: boolean, seenAt: string, seenBy: { taskId: string, sessionId: string, number: number, user?: string | null } } | null }>, pageInfo: { endCursor?: string | null } } };

export type FileBrowserChangedSubscriptionVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type FileBrowserChangedSubscription = { fileBrowserChanged: { folder: string } };

export type MinionTaskQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionTaskQuery = { minionTask?: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } | null };

export type PublishOperatorFocusMutationVariables = Exact<{
  input: OperatorFocusInput;
}>;


export type PublishOperatorFocusMutation = { publishOperatorFocus: boolean };

export type MyOperatorFocusQueryVariables = Exact<{ [key: string]: never; }>;


export type MyOperatorFocusQuery = { myOperatorFocus?: { route: string, operationId?: string | null, wikiOperationId?: string | null, wikiDocumentId?: string | null, machineId?: string | null, credentialId?: string | null, hashId?: string | null, taskId?: string | null, findingsTab?: string | null, topologyLens?: string | null, topologyFocusedNodeId?: string | null, topologyFocusedEdgeId?: string | null, searchSummary?: string | null, updatedAt?: string | null } | null };

export type HashFieldsFragment = { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null };

export type HashFieldsWithCredentialFragment = { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, credential?: { id: string, name: string, type: CredentialType, username: string } | null, createdBy?: { id: string, username: string } | null };

export type HashFieldsWithOperationFragment = { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, operation: { id: string, name: string }, createdBy?: { id: string, username: string } | null };

export type HashChipFieldsFragment = { id: string, operationId: string, value: string, status: HashStatus, credentialId?: string | null };

export type HashChipQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type HashChipQuery = { hash: { id: string, operationId: string, value: string, status: HashStatus, credentialId?: string | null } };

export type HashQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type HashQuery = { hash: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, credential?: { id: string, name: string, type: CredentialType, username: string } | null, createdBy?: { id: string, username: string } | null } };

export type HashesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  statuses?: InputMaybe<Array<HashStatus> | HashStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  hasCredential?: InputMaybe<Scalars['Boolean']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type HashesQuery = { hashes: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type HashTagsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type HashTagsQuery = { hashTags: Array<string> };

export type HashBacklinksQueryVariables = Exact<{
  hashId: Scalars['ID']['input'];
}>;


export type HashBacklinksQuery = { wikiDocumentsReferencingHash: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> }> };

export type MyHashesQueryVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  statuses?: InputMaybe<Array<HashStatus> | HashStatus>;
  tags?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  hasCredential?: InputMaybe<Scalars['Boolean']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MyHashesQuery = { myHashes: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, operation: { id: string, name: string }, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MyHashTagsQueryVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type MyHashTagsQuery = { myHashTags: Array<string> };

export type CreateHashMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: CreateHashInput;
}>;


export type CreateHashMutation = { createHash: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null } };

export type UpdateHashMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateHashInput;
}>;


export type UpdateHashMutation = { updateHash: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null } };

export type DeleteHashMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteHashMutation = { deleteHash: boolean };

export type BulkImportHashesMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: BulkImportHashesInput;
}>;


export type BulkImportHashesMutation = { bulkImportHashes: { added: number, skipped: number, hashes: Array<{ id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null }> } };

export type MarkHashCrackedMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: MarkHashCrackedInput;
}>;


export type MarkHashCrackedMutation = { markHashCracked: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, credential?: { id: string, name: string, type: CredentialType, username: string } | null, createdBy?: { id: string, username: string } | null } };

export type HashChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type HashChangedSubscription = { hashChanged: { action: EventAction, hashId: string, operationId: string, hash?: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null } | null } };

export type MyHashChangedSubscriptionVariables = Exact<{
  operationIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type MyHashChangedSubscription = { myHashChanged: { action: EventAction, hashId: string, operationId: string, hash?: { id: string, rev: number, operationId: string, value: string, status: HashStatus, comment: string, tags: Array<string>, credentialId?: string | null, createdAt: string, updatedAt: string, operation: { id: string, name: string }, createdBy?: { id: string, username: string } | null } | null } };

export type MachineFieldsFragment = { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null };

export type MachinesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<MachineSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MachinesQuery = { machines: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MachineQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MachineQuery = { machine: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } };

export type SessionMachineQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type SessionMachineQuery = { sessionMachine?: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } | null };

export type MachineSessionsQueryVariables = Exact<{
  machineId: Scalars['ID']['input'];
}>;


export type MachineSessionsQuery = { machineSessions: Array<{ id: string, number: number, host?: string | null, user?: string | null, state: string, connected: boolean, archived: boolean, connKind?: string | null, lateAt?: string | null, lostAt?: string | null, lastSeenAt?: string | null }> };

export type CreateMachineMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: CreateMachineInput;
}>;


export type CreateMachineMutation = { createMachine: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } };

export type UpdateMachineMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateMachineInput;
}>;


export type UpdateMachineMutation = { updateMachine: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } };

export type DeleteMachineMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteMachineMutation = { deleteMachine: boolean };

export type MachineChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MachineChangedSubscription = { machineChanged: { action: EventAction, machineId: string, machine?: { id: string, rev: number, operationId: string, machineKey?: string | null, hostname: string, description: string, os: string, emoji: string, icon: string, color: string, createdAt: string, updatedAt: string, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }>, createdBy?: { id: string, username: string } | null } | null } };

export type ParseMachineImportQueryVariables = Exact<{
  text: Scalars['String']['input'];
}>;


export type ParseMachineImportQuery = { parseMachineImport: { command?: string | null, commandError?: string | null, hostname: string, errorCount: number, usedCount: number, skippedCount: number, lines: Array<{ raw: string, error?: string | null, segments: Array<{ text: string, role: MachineImportRole }> }>, interfaces: Array<{ name: string, mac: string, addresses: Array<string> }>, routes: Array<{ destination: string, gateway: string, interface: string }>, logins: Array<{ user: string, from: string, tty: string, lastSeen: string, count: number }> } };

export type MinionListenerFieldsFragment = { id: string, operationId: string, operationName: string, bind: string, listen: number, bound?: string | null, udp: boolean, front: string, to?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null };

export type MinionListenersQueryVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionListenersQuery = { minionListeners: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, operationName: string, bind: string, listen: number, bound?: string | null, udp: boolean, front: string, to?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MinionListenerChangedSubscriptionVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type MinionListenerChangedSubscription = { minionListenerChanged: { action: EventAction, id: string, operationId: string, listener?: { id: string, operationId: string, operationName: string, bind: string, listen: number, bound?: string | null, udp: boolean, front: string, to?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null } | null } };

export type MinionSessionFieldsFragment = { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> };

export type MinionFeedbackFieldsFragment = { id: string, level: MinionFeedbackLevel, msg: string, code?: string | null, taskId?: string | null, at?: string | null, count: number, receivedAt: string, unread: boolean, ignored: boolean, fromCore: boolean };

export type MinionFeedbackQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  level?: InputMaybe<MinionFeedbackLevel>;
  search?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type MinionFeedbackQuery = { minionFeedback: { entries: Array<{ id: string, level: MinionFeedbackLevel, msg: string, code?: string | null, taskId?: string | null, at?: string | null, count: number, receivedAt: string, unread: boolean, ignored: boolean, fromCore: boolean }>, pageInfo: { endCursor?: string | null } } };

export type MinionIdentitiesQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type MinionIdentitiesQuery = { minionIdentities: { entries: Array<{ id: string, at: string, scope: string, user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null }>, pageInfo: { endCursor?: string | null } } };

export type MinionSessionTimelineQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  from?: InputMaybe<Scalars['DateTime']['input']>;
  to?: InputMaybe<Scalars['DateTime']['input']>;
}>;


export type MinionSessionTimelineQuery = { minionSessionTimeline: { sessionId: string, sessionCreatedAt: string, sessionClosedAt?: string | null, serverNow: string, spans: Array<{ id: string, lane: MinionSessionSpanLane, kind: string, point: boolean, startedAt: string, endedAt?: string | null, taskId?: string | null, intervalMs?: number | null, jitter?: number | null, pid?: number | null, host?: string | null, buildId?: string | null, reason?: string | null, connPlace?: number | null, fromPlace?: number | null, channel?: string | null, connKind?: string | null, command?: string | null, port?: number | null, bind?: string | null, bound?: string | null, target?: string | null, routes: Array<string>, udp: boolean, tls: boolean, openedByName?: string | null, streams?: number | null, up?: number | null, down?: number | null, serves: Array<string>, via: Array<{ sessionId: string, number: number, taskId: string }>, downstream: Array<{ sessionId: string, number: number }> }> } };

export type MarkMinionFeedbackReadMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MarkMinionFeedbackReadMutation = { markMinionFeedbackRead: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type MinionFeedbackIgnoresQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionFeedbackIgnoresQuery = { minionSession?: { id: string, feedbackIgnores: Array<{ id: string, code?: string | null, msg?: string | null, by: string, byName?: string | null, at: string }> } | null };

export type SetMinionFeedbackIgnoredMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  ignored: Scalars['Boolean']['input'];
}>;


export type SetMinionFeedbackIgnoredMutation = { setMinionFeedbackIgnored: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type RemoveMinionFeedbackIgnoreMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  ruleId: Scalars['ID']['input'];
}>;


export type RemoveMinionFeedbackIgnoreMutation = { removeMinionFeedbackIgnore: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type MinionSessionsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  archived?: InputMaybe<Scalars['Boolean']['input']>;
  folderId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  filters?: InputMaybe<Array<MinionSessionFilterInput> | MinionSessionFilterInput>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionSessionsQuery = { minionSessions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MinionSessionChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MinionSessionChangedSubscription = { minionSessionChanged: { action: EventAction, sessionId: string, operationId: string, session?: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } | null } };

export type MinionSessionValuesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  column: Scalars['String']['input'];
}>;


export type MinionSessionValuesQuery = { minionSessionValues: Array<string> };

export type MinionSessionsLayoutFieldsFragment = { columns: Array<string>, split?: number | null, consoleSplit?: number | null, filesSplit?: number | null, paneTextSize?: number | null, promptFx?: string | null, paneParked: boolean, sort?: { column: string, direction: SortDirection } | null, filters: Array<{ column: string, op: MinionSessionFilterOp, text?: string | null, values?: Array<string> | null, min?: number | null, max?: number | null, seconds?: number | null, from?: string | null, to?: string | null }>, widths: Array<{ column: string, px: number }>, folders: Array<{ operationId: string, folderId: string }> };

export type MinionSessionsLayoutQueryVariables = Exact<{ [key: string]: never; }>;


export type MinionSessionsLayoutQuery = { minionSessionsLayout?: { columns: Array<string>, split?: number | null, consoleSplit?: number | null, filesSplit?: number | null, paneTextSize?: number | null, promptFx?: string | null, paneParked: boolean, sort?: { column: string, direction: SortDirection } | null, filters: Array<{ column: string, op: MinionSessionFilterOp, text?: string | null, values?: Array<string> | null, min?: number | null, max?: number | null, seconds?: number | null, from?: string | null, to?: string | null }>, widths: Array<{ column: string, px: number }>, folders: Array<{ operationId: string, folderId: string }> } | null };

export type SetMinionSessionsLayoutMutationVariables = Exact<{
  layout?: InputMaybe<MinionSessionsLayoutInput>;
}>;


export type SetMinionSessionsLayoutMutation = { setMinionSessionsLayout?: { columns: Array<string>, split?: number | null, consoleSplit?: number | null, filesSplit?: number | null, paneTextSize?: number | null, promptFx?: string | null, paneParked: boolean, sort?: { column: string, direction: SortDirection } | null, filters: Array<{ column: string, op: MinionSessionFilterOp, text?: string | null, values?: Array<string> | null, min?: number | null, max?: number | null, seconds?: number | null, from?: string | null, to?: string | null }>, widths: Array<{ column: string, px: number }>, folders: Array<{ operationId: string, folderId: string }> } | null };

export type SetMinionSessionAddressMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  address?: InputMaybe<Scalars['String']['input']>;
}>;


export type SetMinionSessionAddressMutation = { setMinionSessionAddress: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type SetMinionSessionOutputEncodingMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  encoding?: InputMaybe<Scalars['String']['input']>;
}>;


export type SetMinionSessionOutputEncodingMutation = { setMinionSessionOutputEncoding: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type SetMinionSessionMaxTasksMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  max: Scalars['Int']['input'];
}>;


export type SetMinionSessionMaxTasksMutation = { setMinionSessionMaxTasks: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type MinionSessionRunningTasksQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionSessionRunningTasksQuery = { minionSession?: { id: string, runningTasks: number, runningTunnels: number } | null };

export type MinionSessionQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionSessionQuery = { minionSession?: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } | null };

export type MinionSessionConnectionsQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionSessionConnectionsQuery = { minionSession?: { id: string, connections: Array<{ place: number, moduleName: string, kind: string, params: unknown, values: unknown }> } | null };

export type SetMinionSessionArchivedMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  archived: Scalars['Boolean']['input'];
}>;


export type SetMinionSessionArchivedMutation = { setMinionSessionArchived: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type SetMinionSessionsArchivedMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  ids?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  archived: Scalars['Boolean']['input'];
}>;


export type SetMinionSessionsArchivedMutation = { setMinionSessionsArchived: number };

export type SetMinionSessionDescriptionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  description: Scalars['String']['input'];
}>;


export type SetMinionSessionDescriptionMutation = { setMinionSessionDescription: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type SetMinionSessionMarkMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  mark?: InputMaybe<MinionSessionMarkInput>;
}>;


export type SetMinionSessionMarkMutation = { setMinionSessionMark: { id: string, rev: number, state: MinionSessionState, archived: boolean, folderId?: string | null, number: number, operationId: string, buildId: string, buildDescription: string, description: string, moduleName: string, target: string, platform: string, commandLoader: boolean, commandsChangedAt?: string | null, staged: boolean, pid: number, os: string, arch: string, host?: string | null, user?: string | null, domain?: string | null, proc?: string | null, machineId?: string | null, integrity?: string | null, addrs: Array<string>, address?: string | null, addressPicked: boolean, outputEncoding?: string | null, sleepInterval?: number | null, sleepJitter?: number | null, lateAt?: string | null, lostAt?: string | null, persisted: boolean, restartCount: number, peerAddress?: string | null, viaSince?: string | null, version?: string | null, roundtripTime?: number | null, x?: unknown | null, createdAt: string, lastSeenAt?: string | null, connected: boolean, codecDownSince?: string | null, conn?: number | null, connKind?: string | null, connCount: number, connectionsChangedAt?: string | null, maxTasks?: number | null, maxTasksSettable: boolean, maxTasksPending?: number | null, maxTasksNotTaken?: number | null, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, awaitingApproval: number, feedbackAt?: string | null, feedbackReadAt?: string | null, feedbackIgnoresAt?: string | null, mark?: { color?: string | null, icon?: string | null, emoji?: string | null } | null, acting?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, restarts: Array<{ at: string, pid: number, host?: string | null, buildId: string }>, peers: Array<{ address: string, firstSeen: string, lastSeen: string, count: number }>, via: Array<{ sessionId: string, number: number, taskId: string }>, connChanges: Array<{ at: string, from?: number | null, to: number, reason?: string | null }> } };

export type SetMinionSessionsMarkMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  ids?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  mark?: InputMaybe<MinionSessionMarkInput>;
}>;


export type SetMinionSessionsMarkMutation = { setMinionSessionsMark: number };

export type MinionSessionFolderFieldsFragment = { id: string, operationId: string, name: string, icon?: string | null, emoji?: string | null, color?: string | null, order: number, sessions: number };

export type MinionSessionFoldersQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MinionSessionFoldersQuery = { minionSessionFolders: Array<{ id: string, operationId: string, name: string, icon?: string | null, emoji?: string | null, color?: string | null, order: number, sessions: number }> };

export type CreateMinionSessionFolderMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: MinionSessionFolderInput;
}>;


export type CreateMinionSessionFolderMutation = { createMinionSessionFolder: { id: string, operationId: string, name: string, icon?: string | null, emoji?: string | null, color?: string | null, order: number, sessions: number } };

export type UpdateMinionSessionFolderMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: MinionSessionFolderInput;
}>;


export type UpdateMinionSessionFolderMutation = { updateMinionSessionFolder: { id: string, operationId: string, name: string, icon?: string | null, emoji?: string | null, color?: string | null, order: number, sessions: number } };

export type MoveMinionSessionFolderMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  before?: InputMaybe<Scalars['ID']['input']>;
}>;


export type MoveMinionSessionFolderMutation = { moveMinionSessionFolder: Array<{ id: string, operationId: string, name: string, icon?: string | null, emoji?: string | null, color?: string | null, order: number, sessions: number }> };

export type DeleteMinionSessionFolderMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteMinionSessionFolderMutation = { deleteMinionSessionFolder: boolean };

export type SetMinionSessionsFolderMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  ids?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  matching?: InputMaybe<MinionSessionMatchInput>;
  folderId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type SetMinionSessionsFolderMutation = { setMinionSessionsFolder: number };

export type MinionSessionCountQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MinionSessionCountQuery = { minionSessionCount: number };

export type MinionTargetFieldsFragment = { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } };

export type MinionTargetsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  buildId?: InputMaybe<Scalars['ID']['input']>;
  states?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionTargetsQuery = { minionTargets: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type BuildBindConnectionsQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type BuildBindConnectionsQuery = { build?: { id: string, bindConnections: Array<{ place: number, name: string, moduleName: string, kind: string, version: number, delegatedOnly: boolean, agentless: boolean, problem?: string | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> } | null };

export type AddMinionTargetMutationVariables = Exact<{
  buildId: Scalars['ID']['input'];
  conn: Scalars['Int']['input'];
  input: MinionTargetInput;
  sessionId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type AddMinionTargetMutation = { addMinionTarget: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type UpdateMinionTargetMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: MinionTargetInput;
}>;


export type UpdateMinionTargetMutation = { updateMinionTarget: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type CheckMinionTargetMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CheckMinionTargetMutation = { checkMinionTarget: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type ConnectMinionTargetMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ConnectMinionTargetMutation = { connectMinionTarget: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type DisconnectMinionTargetMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DisconnectMinionTargetMutation = { disconnectMinionTarget: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type RemoveMinionTargetMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type RemoveMinionTargetMutation = { removeMinionTarget: boolean };

export type MinionTargetChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MinionTargetChangedSubscription = { minionTargetChanged: { action: EventAction, targetId: string, operationId: string } };

export type DelegateSessionsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  delegatesFor: MinionDelegatesForInput;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type DelegateSessionsQuery = { minionSessions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, number: number, host?: string | null, user?: string | null, moduleName: string } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MinionSessionTargetQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionSessionTargetQuery = { minionSession?: { id: string, operationId: string, connKind?: string | null, bindTarget?: { id: string, operationId: string, buildId: string, buildDescription?: string | null, conn: number, connName?: string | null, moduleName: string, kind: string, values: unknown, name: string, retries: boolean, policy?: string | null, state: string, stateDetail?: string | null, stateAt: string, sessionId?: string | null, delegateId?: string | null, failures: number, unreachableSince?: string | null, nextCallAt?: string | null, lastCallAt?: string | null, lastOkAt?: string | null, calls: number, createdAt: string, updatedAt: string, problems: Array<{ key?: string | null, message: string }>, session?: { id: string, number: number } | null, delegate?: { id: string, number: number, host?: string | null, user?: string | null } | null, createdBy: { type: string, id: string, name?: string | null } } | null } | null };

export type MinionFileFieldsFragment = { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null };

export type MinionTaskFieldsFragment = { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> };

export type MinionTunnelStreamsQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  state?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionTunnelStreamsQuery = { minionTunnelStreams: { streams: Array<{ stream: number, client: string, host: string, port: number, path?: string | null, udp: boolean, kind?: string | null, program?: string | null, terminal?: boolean | null, exit?: number | null, came?: string | null, openedAt: string, state: MinionTunnelStreamState, result?: string | null, bound?: string | null, msg?: string | null, endedAt?: string | null, end?: string | null, up: number, down: number, resends: number, probes: number, windowUp: number, windowDown: number }>, pageInfo: { startCursor?: string | null } } };

export type RecordingFieldsFragment = { id: string, taskId: string, sessionId: string, machine?: string | null, number: number, front: string, format: string, userId?: string | null, username: string, client: string, stream: number, settings?: unknown | null, width: number, height: number, keys: boolean, state: RecordingState, startedAt: string, endedAt?: string | null, durationMs: number, size: number, lost: number, video?: string | null, videoSize?: number | null, videoError?: string | null, end?: string | null, msg?: string | null, cleanedAt?: string | null, path: string, tracks: Array<{ id: number, kind: string, codec: string, label: string, width: number, height: number, rate: number, channels: number }> };

export type RecordingsQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type RecordingsQuery = { recordings: { recordings: Array<{ id: string, taskId: string, sessionId: string, machine?: string | null, number: number, front: string, format: string, userId?: string | null, username: string, client: string, stream: number, settings?: unknown | null, width: number, height: number, keys: boolean, state: RecordingState, startedAt: string, endedAt?: string | null, durationMs: number, size: number, lost: number, video?: string | null, videoSize?: number | null, videoError?: string | null, end?: string | null, msg?: string | null, cleanedAt?: string | null, path: string, tracks: Array<{ id: number, kind: string, codec: string, label: string, width: number, height: number, rate: number, channels: number }> }>, pageInfo: { startCursor?: string | null } } };

export type MachineRecordingsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  machine: Scalars['String']['input'];
  sessionId?: InputMaybe<Scalars['ID']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type MachineRecordingsQuery = { operationRecordings: { totalCount: number, recordings: Array<{ id: string, taskId: string, sessionId: string, machine?: string | null, number: number, front: string, format: string, userId?: string | null, username: string, client: string, stream: number, settings?: unknown | null, width: number, height: number, keys: boolean, state: RecordingState, startedAt: string, endedAt?: string | null, durationMs: number, size: number, lost: number, video?: string | null, videoSize?: number | null, videoError?: string | null, end?: string | null, msg?: string | null, cleanedAt?: string | null, path: string, tracks: Array<{ id: number, kind: string, codec: string, label: string, width: number, height: number, rate: number, channels: number }> }>, pageInfo: { startCursor?: string | null } } };

export type MachineScreenshotsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  machine: Scalars['String']['input'];
  sessionId?: InputMaybe<Scalars['ID']['input']>;
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
}>;


export type MachineScreenshotsQuery = { minionFiles: { totalCount: number, screenshots: Array<{ taskId?: string | null, sessionId?: string | null, machine?: string | null, id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null }>, pageInfo: { startCursor?: string | null } } };

export type DeleteRecordingMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteRecordingMutation = { deleteRecording: boolean };

export type DeleteScreenshotMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteScreenshotMutation = { deleteScreenshot: boolean };

export type MinionTaskOutputQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionTaskOutputQuery = { minionTask?: { id: string, output: string, outputUtf8: boolean, data?: unknown | null, files: Array<{ id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null }> } | null };

export type MinionTaskOutputDecodingsQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionTaskOutputDecodingsQuery = { minionTask?: { id: string, outputDecodings: Array<{ encoding: string, name: string, text: string, unreadable: number }> } | null };

export type MinionTaskFeedbackQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionTaskFeedbackQuery = { minionTask?: { id: string, feedback: Array<{ id: string, level: MinionFeedbackLevel, msg: string, code?: string | null, taskId?: string | null, at?: string | null, count: number, receivedAt: string, unread: boolean, ignored: boolean, fromCore: boolean }> } | null };

export type MinionFileStringsQueryVariables = Exact<{
  fileId: Scalars['ID']['input'];
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  minLength?: InputMaybe<Scalars['Int']['input']>;
  encoding?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionFileStringsQuery = { minionFileStrings: { next: number, done: boolean, readTo: number, strings: Array<{ offset: number, length: number, encoding: string, text: string }> } };

export type MinionTasksQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  last?: InputMaybe<Scalars['Int']['input']>;
  before?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  important?: InputMaybe<Scalars['Boolean']['input']>;
  composite?: InputMaybe<Scalars['ID']['input']>;
}>;


export type MinionTasksQuery = { minionTasks: { tasks: Array<{ id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> }>, pageInfo: { startCursor?: string | null } } };

export type MinionTaskImportantCountQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type MinionTaskImportantCountQuery = { minionTaskImportantCount: number };

export type MinionTaskDaysQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  timezone: Scalars['String']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  important?: InputMaybe<Scalars['Boolean']['input']>;
  composite?: InputMaybe<Scalars['ID']['input']>;
}>;


export type MinionTaskDaysQuery = { minionTaskDays: Array<string> };

export type MinionTaskDocumentQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type MinionTaskDocumentQuery = { minionTask?: { id: string, document: string } | null };

export type MinionSessionCommandsQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type MinionSessionCommandsQuery = { minionSessionCommands: Array<{ id: string, label: string, description?: string | null, required: boolean, legacy: boolean, result?: string | null, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, factory: boolean, schedulable: boolean, stoppable: boolean, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, rowActions: Array<{ id: string, label: string, command: string, mode: string, params: Array<{ param: string, columns: Array<string> }> }> }> };

export type MinionDesktopSettingsQueryVariables = Exact<{
  front: Scalars['String']['input'];
}>;


export type MinionDesktopSettingsQuery = { minionDesktopSettings: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> };

export type QueueMinionTaskMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  command: Scalars['String']['input'];
  args?: InputMaybe<Scalars['JSON']['input']>;
  at?: InputMaybe<Scalars['DateTime']['input']>;
  stopAt?: InputMaybe<Scalars['DateTime']['input']>;
  runFor?: InputMaybe<Scalars['String']['input']>;
  comment?: InputMaybe<Scalars['String']['input']>;
}>;


export type QueueMinionTaskMutation = { queueMinionTask: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type ApproveMinionTaskMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type ApproveMinionTaskMutation = { approveMinionTask: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type RejectMinionTaskMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  comment?: InputMaybe<Scalars['String']['input']>;
}>;


export type RejectMinionTaskMutation = { rejectMinionTask: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type RunMinionTaskNowMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type RunMinionTaskNowMutation = { runMinionTaskNow: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type CancelMinionTaskMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CancelMinionTaskMutation = { cancelMinionTask: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type SetMinionTaskStopMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  stopAt?: InputMaybe<Scalars['DateTime']['input']>;
  runFor?: InputMaybe<Scalars['String']['input']>;
}>;


export type SetMinionTaskStopMutation = { setMinionTaskStop: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type CutMediaRecordingMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
}>;


export type CutMediaRecordingMutation = { cutMediaRecording: number };

export type SetMinionTaskImportantMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  important: Scalars['Boolean']['input'];
}>;


export type SetMinionTaskImportantMutation = { setMinionTaskImportant: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type AddMinionTaskCommentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  text: Scalars['String']['input'];
}>;


export type AddMinionTaskCommentMutation = { addMinionTaskComment: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type SetMinionTunnelCapMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  cap: Scalars['Int']['input'];
}>;


export type SetMinionTunnelCapMutation = { setMinionTunnelCap: { id: string } };

export type SetMinionTunnelRoutesMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  routes: Array<Scalars['String']['input']> | Scalars['String']['input'];
}>;


export type SetMinionTunnelRoutesMutation = { setMinionTunnelRoutes: { id: string } };

export type CreateMinionVpnKeyMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
}>;


export type CreateMinionVpnKeyMutation = { createMinionVPNKey: { key: string, lapsesAt: string } };

export type DisconnectMinionVpnClientMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  client: Scalars['ID']['input'];
}>;


export type DisconnectMinionVpnClientMutation = { disconnectMinionVPNClient: { id: string } };

export type MinionStreamLinkMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
}>;


export type MinionStreamLinkMutation = { minionStreamLink: { path: string, expiresAt: string } };

export type MinionTaskChangedSubscriptionVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type MinionTaskChangedSubscription = { minionTaskChanged: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type MinionSessionCommandCatalogQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type MinionSessionCommandCatalogQuery = { minionSessionCommandCatalog: { commandLoader: boolean, supportsAdd: boolean, supportsRemove: boolean, commandsChangedAt?: string | null, commands: Array<{ id: string, op: number, label: string, description?: string | null, required: boolean, composite: boolean, uses: Array<string>, loaded: boolean, inBuild: boolean, canLoad: boolean, canUnload: boolean, unloadBlockedReason?: string | null, pendingAction?: string | null, pendingTaskId?: string | null }> } };

export type LoadMinionSessionCommandsMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  commands: Array<Scalars['String']['input']> | Scalars['String']['input'];
}>;


export type LoadMinionSessionCommandsMutation = { loadMinionSessionCommands: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type UnloadMinionSessionCommandsMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  commands: Array<Scalars['String']['input']> | Scalars['String']['input'];
}>;


export type UnloadMinionSessionCommandsMutation = { unloadMinionSessionCommands: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type MinionTaskProcessesQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<MinionProcessOrder>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  fold?: InputMaybe<MinionProcessFold>;
  flip?: InputMaybe<Array<Scalars['Int']['input']> | Scalars['Int']['input']>;
}>;


export type MinionTaskProcessesQuery = { minionTaskProcesses: { totalCount: number, sep: string, systemTrees: number, edges: Array<{ cursor: string, node: { pid: number, ppid?: number | null, name: string, path?: string | null, cmdline?: string | null, user?: string | null, started?: string | null, session?: number | null, integrity?: string | null, arch?: string | null, threads?: number | null, memory?: number | null, cpuTime?: number | null, state?: string | null, depth: number, children: number, minion: boolean, context: boolean, last: boolean, guides: Array<boolean>, hidden: number, stem: boolean, builtinMark: boolean, mark?: { color?: string | null, icon?: string | null, emoji?: string | null, builtin: boolean } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MinionTaskTableQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionTaskTableQuery = { minionTaskTable: { title?: string | null, totalCount: number, whole: boolean, columns: Array<{ key: string, label: string, type: string, unit?: string | null }>, edges: Array<{ cursor: string, node: { index: number, cells: Array<unknown | null> } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type MinionTaskEventSequenceQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
}>;


export type MinionTaskEventSequenceQuery = { minionTaskEventSequence: { title?: string | null, total: number, droppedByCore: number, droppedByMinion: number, problem?: string | null, whole: boolean, types: Array<{ key: string, label: string, fields: Array<{ key: string, label: string, type: string, unit?: string | null }> }> } };

export type MinionTaskEventsQueryVariables = Exact<{
  taskId: Scalars['ID']['input'];
  from?: InputMaybe<Scalars['Int']['input']>;
  to?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MinionTaskEventsQuery = { minionTaskEvents: { totalCount: number, edges: Array<{ cursor: string, node: { seq: number, index: number, time: number, type: string, cells: Array<unknown | null>, problem?: string | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type SetMinionProcessMarkMutationVariables = Exact<{
  name: Scalars['String']['input'];
  mark?: InputMaybe<MinionSessionMarkInput>;
}>;


export type SetMinionProcessMarkMutation = { setMinionProcessMark?: { color?: string | null, icon?: string | null, emoji?: string | null, builtin: boolean } | null };

export type ResetMinionProcessMarkMutationVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type ResetMinionProcessMarkMutation = { resetMinionProcessMark?: { color?: string | null, icon?: string | null, emoji?: string | null, builtin: boolean } | null };

export type DeleteMinionTaskResultMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  reason: Scalars['String']['input'];
}>;


export type DeleteMinionTaskResultMutation = { deleteMinionTaskResult: { id: string, rev: number, sessionId: string, operationId: string, command: string, args?: unknown | null, issuedBy: string, issuedByName?: string | null, issuedByAgent?: string | null, importantAt?: string | null, importantBy?: string | null, importantByName?: string | null, state: MinionTaskState, queuedAt: string, scheduledAt?: string | null, stopAt?: string | null, runFor?: string | null, approvalUntil?: string | null, decidedBy?: string | null, decidedByName?: string | null, decidedAt?: string | null, sentAt?: string | null, sendCount: number, ackedAt?: string | null, startedAt?: string | null, doneAt?: string | null, cancelRequestedAt?: string | null, cancelReason?: string | null, ok?: boolean | null, exit?: number | null, err?: string | null, outputSize: number, outputTruncated: boolean, parts: number, dataParts: number, result?: string | null, action?: string | null, dataSize: number, dataTruncated: boolean, dataProblem?: string | null, missingParts: number, feedbackErrors: number, feedbackWarnings: number, feedbackInfos: number, feedbackIgnored: number, recordings: number, parentId?: string | null, subtaskAs?: string | null, connectionText?: string | null, cleanup: boolean, resultOf?: string | null, resultDeletedAt?: string | null, resultDeletedBy?: string | null, resultDeletedByName?: string | null, resultDeletedReason?: string | null, as?: { user?: string | null, domain?: string | null, integrity?: string | null, how?: string | null, credentialId?: string | null, taskId?: string | null, since: string } | null, file?: { id: string, name: string, kind?: string | null, size: number, received: number, sha256?: string | null, state: MinionFileState, err?: string | null, contentType?: string | null, doneAt?: string | null, width?: number | null, height?: number | null, display?: string | null, thumb: boolean, createdAt: string, deletedAt?: string | null, deletedBy?: string | null, deletedByName?: string | null, deletedReason?: string | null } | null, upload?: { fileId: string, name: string, size: number, sha256: string, acked: number, state: MinionUploadState, firstAckAt?: string | null, lastAckAt?: string | null, stream: boolean, sized: boolean, received: number, uploaderState?: string | null, from: number, attachedAt?: string | null, uploaderAt?: string | null } | null, stream?: { name: string, size: number, sent: number, delivered: number, state: MinionStreamState, sha256?: string | null, announcedAt: string, from: number, attachedAt?: string | null, readerAt?: string | null } | null, delegate?: { held: boolean, stopIdle?: string | null, usedAt?: string | null, carried: number, waiting: number, serves: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, connections: Array<{ n: number, moduleName: string, kind: string, peer?: string | null, openedAt: string, session?: { id: string, number: number } | null }> } | null, tunnel?: { port: number, address?: string | null, front: string, desktop: boolean, login?: string | null, loginProblem?: string | null, reverse: boolean, to?: string | null, path?: string | null, source?: string | null, tls: boolean, program?: string | null, args?: string | null, rows?: number | null, cols?: number | null, socksBind: boolean, cap: number, bind?: string | null, listen?: number | null, bound?: string | null, udp?: boolean | null, listening: boolean, stopsAt?: string | null, open: number, streams: number, maxStreams: number, timeoutMs: number, kept: number, up: number, down: number, rttMs?: number | null, resendAfterMs?: number | null, routes?: Array<string> | null, vpnClients: Array<{ id: string, name: string, user: string, machine: string, os: string, arch: string, version: string, from: string, since: string, connected: boolean, open: number, streams: number, up: number, down: number }> } | null, composite?: { status?: string | null, ownOp?: string | null, ownArgs?: unknown | null, subtasksUnderWay: number, subtasksEnded: number, phase?: string | null, timerAt?: string | null, silentSince?: string | null, stoppedAt?: string | null, calls: number, ownEnd?: { state: ComposeEndState, ok: boolean, exit?: number | null, err?: string | null, at: string } | null } | null, factory?: { module: string, instance?: string | null, acceptedAt?: string | null, reportAt?: string | null, waiting?: string | null, waitingSince?: string | null, resultAt?: string | null } | null, comments: Array<{ id: string, authorId: string, authorName?: string | null, authorAgent?: string | null, text: string, createdAt: string }> } };

export type ModuleFieldsFragment = { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, blockedBy?: { type: string, id: string, name?: string | null } | null };

export type ModulesQueryVariables = Exact<{
  search?: InputMaybe<Scalars['String']['input']>;
  status?: InputMaybe<Array<ModuleStatus> | ModuleStatus>;
  type?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type ModulesQuery = { modules: { totalCount: number, edges: Array<{ cursor: string, node: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, blockedBy?: { type: string, id: string, name?: string | null } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type BlockModuleMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
  reason?: InputMaybe<Scalars['String']['input']>;
}>;


export type BlockModuleMutation = { blockModule: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, blockedBy?: { type: string, id: string, name?: string | null } | null } };

export type UnblockModuleMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
}>;


export type UnblockModuleMutation = { unblockModule: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, blockedBy?: { type: string, id: string, name?: string | null } | null } };

export type DeleteModuleMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
}>;


export type DeleteModuleMutation = { deleteModule: boolean };

export type ModuleChangedSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type ModuleChangedSubscription = { moduleChanged: { action: EventAction, kind: ModuleEventKind, instance: string, module?: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, blockedBy?: { type: string, id: string, name?: string | null } | null } | null } };

export type ModuleFieldDefFieldsFragment = { key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null };

export type ModuleDetailFieldsFragment = { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, management?: { schemaVersion: string, revision: number, appliedRevision: number, syncState: ModuleSyncState, lastApplyError?: string | null, capabilities: Array<string>, properties: Array<{ apply: string, effective?: unknown | null, source: string, value?: unknown | null, isSet: boolean, rejectedReason?: string | null, restartRequired: boolean, field: { key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null } }>, actions: Array<{ name: string, label: string, description?: string | null, risk: string, confirm?: string | null, timeoutSeconds: number, available: boolean, unavailableReason?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, status: Array<{ key: string, type: string, label: string, description?: string | null, unit?: string | null, value?: unknown | null, alert?: unknown | null }> } | null, connection?: { version: number, kinds: Array<{ kind: string, agentless: boolean, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, target: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> } | null, build?: { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> } | null, credential?: { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null } | null, blockedBy?: { type: string, id: string, name?: string | null } | null };

export type ModuleQueryVariables = Exact<{
  instance: Scalars['ID']['input'];
}>;


export type ModuleQuery = { module?: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, management?: { schemaVersion: string, revision: number, appliedRevision: number, syncState: ModuleSyncState, lastApplyError?: string | null, capabilities: Array<string>, properties: Array<{ apply: string, effective?: unknown | null, source: string, value?: unknown | null, isSet: boolean, rejectedReason?: string | null, restartRequired: boolean, field: { key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null } }>, actions: Array<{ name: string, label: string, description?: string | null, risk: string, confirm?: string | null, timeoutSeconds: number, available: boolean, unavailableReason?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, status: Array<{ key: string, type: string, label: string, description?: string | null, unit?: string | null, value?: unknown | null, alert?: unknown | null }> } | null, connection?: { version: number, kinds: Array<{ kind: string, agentless: boolean, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, target: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> } | null, build?: { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> } | null, credential?: { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null } | null, blockedBy?: { type: string, id: string, name?: string | null } | null } | null };

export type ModuleActionInvocationFieldsFragment = { id: string, instance: string, action: string, params?: unknown | null, status: ModuleActionStatus, result?: unknown | null, error?: string | null, startedAt: string, finishedAt?: string | null, actor: { type: string, id: string, name?: string | null } };

export type ModuleActionInvocationsQueryVariables = Exact<{
  instance: Scalars['ID']['input'];
  limit?: InputMaybe<Scalars['Int']['input']>;
}>;


export type ModuleActionInvocationsQuery = { moduleActionInvocations: Array<{ id: string, instance: string, action: string, params?: unknown | null, status: ModuleActionStatus, result?: unknown | null, error?: string | null, startedAt: string, finishedAt?: string | null, actor: { type: string, id: string, name?: string | null } }> };

export type ModuleConfigChangesQueryVariables = Exact<{
  instance: Scalars['ID']['input'];
  limit?: InputMaybe<Scalars['Int']['input']>;
}>;


export type ModuleConfigChangesQuery = { moduleConfigChanges: Array<{ id: string, instance: string, revision: number, at: string, changes: Array<{ key: string, old?: unknown | null, new?: unknown | null }>, actor: { type: string, id: string, name?: string | null } }> };

export type UpdateModuleConfigMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
  values: Array<ModuleConfigValueInput> | ModuleConfigValueInput;
  expectedRevision: Scalars['Int']['input'];
}>;


export type UpdateModuleConfigMutation = { updateModuleConfig: { instance: string, type: string, name: string, version: string, description: string, icon: string, iconLight: string, status: ModuleStatus, lastStatus: string, registeredAt: string, lastHeartbeatAt?: string | null, deregisteredAt?: string | null, deregisterReason: string, declaredDeadAt?: string | null, blockedAt?: string | null, blockReason: string, brokerAuth: string, brokerUser: string, management?: { schemaVersion: string, revision: number, appliedRevision: number, syncState: ModuleSyncState, lastApplyError?: string | null, capabilities: Array<string>, properties: Array<{ apply: string, effective?: unknown | null, source: string, value?: unknown | null, isSet: boolean, rejectedReason?: string | null, restartRequired: boolean, field: { key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null } }>, actions: Array<{ name: string, label: string, description?: string | null, risk: string, confirm?: string | null, timeoutSeconds: number, available: boolean, unavailableReason?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, status: Array<{ key: string, type: string, label: string, description?: string | null, unit?: string | null, value?: unknown | null, alert?: unknown | null }> } | null, connection?: { version: number, kinds: Array<{ kind: string, agentless: boolean, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, target: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> } | null, build?: { version: number, crypto?: string | null, persistedSessions: boolean, failover: boolean, maxTasks: boolean, compression: Array<string>, errorCodesPerBuild: boolean, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, num?: number | null, versions: Array<number>, kinds: Array<{ kind: string, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> }>, targets: Array<{ id: string, kind: string, label: string, description?: string | null, format: string, platforms: Array<string>, platformFrom?: string | null, traits: Array<string>, optionalTraits: Array<string>, hasCommandLoader: boolean, inputs: Array<{ key: string, label: string, description?: string | null, required: boolean, multiple: boolean, maxItems: number, allowFiles: boolean, requireBuildFilename: boolean, acceptFiles: Array<string>, maxFileSize: number, fileMetadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, accepts?: { formats: Array<string>, platforms: Array<string>, traits: Array<string>, excludeTraits: Array<string>, metadata: Array<string> } | null }>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, metadata: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }>, channels: Array<{ moduleName: string, versions: Array<number>, kinds: Array<string> }>, dynamicCommands: { add: boolean, remove: boolean, removePrepare: boolean }, helloHook?: { required: boolean, rehello: boolean, timeout: string, apiScopes: Array<string> } | null }>, commands: Array<{ id: string, op: number, label: string, description?: string | null, targets: Array<string>, platforms: Array<string>, default: boolean, required: boolean, legacy: boolean, action?: string | null, kinds: Array<string>, composite: boolean, uses: Array<string>, dynamicAddTargets: Array<string>, dynamicRemoveTargets: Array<string>, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, factoryCommands: Array<{ id: string, label: string, description?: string | null, result?: string | null, params: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }>, errorCodes: Array<{ code: number, label: string, description?: string | null, fixed: boolean }> } | null, credential?: { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null } | null, blockedBy?: { type: string, id: string, name?: string | null } | null } };

export type InvokeModuleActionMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
  action: Scalars['String']['input'];
  params?: InputMaybe<Scalars['JSON']['input']>;
}>;


export type InvokeModuleActionMutation = { invokeModuleAction: { id: string, instance: string, action: string, params?: unknown | null, status: ModuleActionStatus, result?: unknown | null, error?: string | null, startedAt: string, finishedAt?: string | null, actor: { type: string, id: string, name?: string | null } } };

export type ModuleLogsSubscriptionVariables = Exact<{
  instance: Scalars['ID']['input'];
  minLevel?: InputMaybe<ModuleLogLevel>;
}>;


export type ModuleLogsSubscription = { moduleLogs: { backlog: boolean, dropped: number, lost: boolean, state?: ModuleLogStreamState | null, reason?: string | null, records: Array<{ time: string, level: ModuleLogLevel, message: string, attrs?: unknown | null }> } };

export type ModuleCredentialFieldsFragment = { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null };

export type ModuleBrokerConfigQueryVariables = Exact<{ [key: string]: never; }>;


export type ModuleBrokerConfigQuery = { moduleBrokerConfig: { authMode: ModuleBrokerAuthMode, vhost: string } };

export type ModuleCredentialsQueryVariables = Exact<{
  moduleType?: InputMaybe<Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
}>;


export type ModuleCredentialsQuery = { moduleCredentials: Array<{ instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null }> };

export type CreateModuleCredentialMutationVariables = Exact<{
  moduleType: Scalars['String']['input'];
  instance: Scalars['ID']['input'];
}>;


export type CreateModuleCredentialMutation = { createModuleCredential: { password: string, vhost: string, credential: { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null } } };

export type RotateModuleCredentialMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
  disconnect?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type RotateModuleCredentialMutation = { rotateModuleCredential: { password: string, vhost: string, credential: { instance: string, moduleType: string, username: string, status: ModuleCredentialStatus, createdAt: string, rotatedAt?: string | null, lastUsedAt?: string | null, lastSyncedAt?: string | null, lastSyncError: string, createdBy?: { type: string, id: string, name?: string | null } | null, rotatedBy?: { type: string, id: string, name?: string | null } | null } } };

export type RevokeModuleCredentialMutationVariables = Exact<{
  instance: Scalars['ID']['input'];
}>;


export type RevokeModuleCredentialMutation = { revokeModuleCredential: boolean };

export type SyncModuleCredentialsMutationVariables = Exact<{ [key: string]: never; }>;


export type SyncModuleCredentialsMutation = { syncModuleCredentials: { total: number, synced: number, failed: number } };

export type OperationFileFieldsFragment = { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } };

export type OperationFileGroupFieldsFragment = { id: string, operationId: string, name: string, files: number, size: number, ephemeral: boolean, keep: boolean, idleSince?: string | null, autoDeletesAt?: string | null, createdAt: string, updatedAt: string, soleFile?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null, createdBy: { type: string, id: string, name?: string | null } };

export type OperationFileGroupsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  includeEphemeral?: InputMaybe<Scalars['Boolean']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type OperationFileGroupsQuery = { operationFileGroups: { totalCount: number, maxSize: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, name: string, files: number, size: number, ephemeral: boolean, keep: boolean, idleSince?: string | null, autoDeletesAt?: string | null, createdAt: string, updatedAt: string, soleFile?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null, createdBy: { type: string, id: string, name?: string | null } } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type OperationFileGroupQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type OperationFileGroupQuery = { operationFileGroup?: { id: string, operationId: string, name: string, files: number, size: number, ephemeral: boolean, keep: boolean, idleSince?: string | null, autoDeletesAt?: string | null, createdAt: string, updatedAt: string, soleFile?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null, createdBy: { type: string, id: string, name?: string | null } } | null };

export type OperationFilesQueryVariables = Exact<{
  groupId: Scalars['ID']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type OperationFilesQuery = { operationFiles: { totalCount: number, maxSize: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type SendBuildArtifactsToDistributionMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  items: Array<SendBuildArtifactInput> | SendBuildArtifactInput;
  groupId?: InputMaybe<Scalars['ID']['input']>;
  groupName?: InputMaybe<Scalars['String']['input']>;
}>;


export type SendBuildArtifactsToDistributionMutation = { sendBuildArtifactsToDistribution: Array<{ id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } }> };

export type RenameOperationFileGroupMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  name: Scalars['String']['input'];
}>;


export type RenameOperationFileGroupMutation = { renameOperationFileGroup: { id: string, operationId: string, name: string, files: number, size: number, ephemeral: boolean, keep: boolean, idleSince?: string | null, autoDeletesAt?: string | null, createdAt: string, updatedAt: string, soleFile?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type SetOperationFileGroupKeepMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  keep: Scalars['Boolean']['input'];
}>;


export type SetOperationFileGroupKeepMutation = { setOperationFileGroupKeep: { id: string, operationId: string, name: string, files: number, size: number, ephemeral: boolean, keep: boolean, idleSince?: string | null, autoDeletesAt?: string | null, createdAt: string, updatedAt: string, soleFile?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null, createdBy: { type: string, id: string, name?: string | null } } };

export type DeleteOperationFileGroupMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteOperationFileGroupMutation = { deleteOperationFileGroup: boolean };

export type RenameOperationFileMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  name: Scalars['String']['input'];
}>;


export type RenameOperationFileMutation = { renameOperationFile: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } };

export type MoveOperationFileMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  groupId: Scalars['ID']['input'];
}>;


export type MoveOperationFileMutation = { moveOperationFile: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } };

export type DeleteOperationFileMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteOperationFileMutation = { deleteOperationFile: boolean };

export type OperationFileChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type OperationFileChangedSubscription = { operationFileChanged: { action: EventAction, change: OperationFileChange, operationId: string, groupId: string, fileId?: string | null } };

export type DistributionChannelFieldsFragment = { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> };

export type DistributionChannelChangedSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type DistributionChannelChangedSubscription = { distributionChannelChanged: { instance: string, status: string } };

export type DistributionChannelsQueryVariables = Exact<{ [key: string]: never; }>;


export type DistributionChannelsQuery = { distributionChannels: Array<{ instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> }> };

export type DistributionStrategyFieldsFragment = { id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } };

export type DistributionStrategiesQueryVariables = Exact<{
  groupId: Scalars['ID']['input'];
}>;


export type DistributionStrategiesQuery = { distributionStrategies: Array<{ id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } }> };

export type CreateDistributionStrategyMutationVariables = Exact<{
  groupId: Scalars['ID']['input'];
  input: DistributionStrategyInput;
}>;


export type CreateDistributionStrategyMutation = { createDistributionStrategy: { id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } } };

export type UpdateDistributionStrategyMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: DistributionStrategyPatch;
}>;


export type UpdateDistributionStrategyMutation = { updateDistributionStrategy: { id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } } };

export type AddDistributionStrategyFilesMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  fileIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type AddDistributionStrategyFilesMutation = { addDistributionStrategyFiles: { id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } } };

export type RemoveDistributionStrategyFilesMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  fileIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type RemoveDistributionStrategyFilesMutation = { removeDistributionStrategyFiles: { id: string, groupId: string, operationId: string, rolling: DistributionRolling, perFile?: number | null, granted: number, rulesMatch: DistributionRulesMatch, channel: string, params: unknown, availableDownloads: number, active: boolean, activeUntil?: string | null, state: DistributionStrategyState, createdAt: string, updatedAt: string, files: Array<{ fileId: string, grants: number, file?: { id: string, operationId: string, groupId: string, name: string, size: number, sha256: string, contentType: string, createdAt: string, uploadedBy: { type: string, id: string, name?: string | null } } | null }>, rules: Array<{ path: string, op: DistributionRuleOp, value: string }>, distributor?: { instance: string, moduleName: string, icon: string, iconLight: string, status: string, summary: Array<string>, fields: Array<{ key: string, num?: number | null, type: string, label: string, description?: string | null, group?: string | null, order: number, unit?: string | null, placeholder?: string | null, format?: string | null, required: boolean, default?: unknown | null, min?: unknown | null, max?: unknown | null, pattern?: string | null, maxLength?: number | null, keyPattern?: string | null, maxItems?: number | null, accept?: Array<string> | null, maxSize?: unknown | null, advanced: boolean, platforms: Array<string>, options?: Array<{ value: string, label?: string | null, description?: string | null }> | null, when?: { key: string, values: Array<string> } | null }> } | null, problems: Array<{ key?: string | null, message: string }>, createdBy: { type: string, id: string, name?: string | null } } };

export type DeleteDistributionStrategyMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteDistributionStrategyMutation = { deleteDistributionStrategy: boolean };

export type DistributionRecordFieldsFragment = { id: string, fileId?: string | null, fileName: string, strategyId: string, channel: string, channelKind: string, outcome: DistributionOutcome, reason?: DistributionRefusal | null, reasonDetail?: string | null, downloadsLeft?: number | null, address: string, details: unknown, createdAt: string };

export type DistributionRecordsQueryVariables = Exact<{
  groupId: Scalars['ID']['input'];
  outcome?: InputMaybe<DistributionOutcome>;
  fileIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  channels?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type DistributionRecordsQuery = { distributionRecords: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, fileId?: string | null, fileName: string, strategyId: string, channel: string, channelKind: string, outcome: DistributionOutcome, reason?: DistributionRefusal | null, reasonDetail?: string | null, downloadsLeft?: number | null, address: string, details: unknown, createdAt: string } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type DistributionRecordFacetsQueryVariables = Exact<{
  groupId: Scalars['ID']['input'];
}>;


export type DistributionRecordFacetsQuery = { distributionRecordFacets: { files: Array<{ fileId: string, fileName: string, records: number }>, channels: Array<{ channel: string, channelKind: string, records: number }> } };

export type OperationalPortFieldsFragment = { id: string, operationId: string, operationName: string, port: number, front: string, to?: string | null, path?: string | null, program?: string | null, address?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null };

export type OperationalPortsQueryVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type OperationalPortsQuery = { operationalPorts: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, operationName: string, port: number, front: string, to?: string | null, path?: string | null, program?: string | null, address?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type OperationalPortChangedSubscriptionVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type OperationalPortChangedSubscription = { operationalPortChanged: { action: EventAction, id: string, operationId: string, port?: { id: string, operationId: string, operationName: string, port: number, front: string, to?: string | null, path?: string | null, program?: string | null, address?: string | null, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, open: number, streams: number, stopsAt?: string | null } | null } };

export type OperationMemberFieldsFragment = { role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } };

export type OperationFieldsFragment = { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> };

export type OperationQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type OperationQuery = { operation: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type OperationsQueryVariables = Exact<{
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<OperationSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  member?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type OperationsQuery = { operations: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } }>, pageInfo: { hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null } } };

export type MyOperationRoleQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type MyOperationRoleQuery = { myOperationRole?: OperationRole | null };

export type CreateOperationMutationVariables = Exact<{
  input: CreateOperationInput;
}>;


export type CreateOperationMutation = { createOperation: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type UpdateOperationMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateOperationInput;
}>;


export type UpdateOperationMutation = { updateOperation: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type DeleteOperationMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteOperationMutation = { deleteOperation: boolean };

export type AddOperationMemberMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
  role: OperationRole;
}>;


export type AddOperationMemberMutation = { addOperationMember: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type RemoveOperationMemberMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
}>;


export type RemoveOperationMemberMutation = { removeOperationMember: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type UpdateOperationMemberRoleMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  userId: Scalars['ID']['input'];
  role: OperationRole;
}>;


export type UpdateOperationMemberRoleMutation = { updateOperationMemberRole: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } };

export type UserSuggestionsQueryVariables = Exact<{
  search: Scalars['String']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
}>;


export type UserSuggestionsQuery = { userSuggestions: Array<{ id: string, username: string }> };

export type OperationChangedSubscriptionVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type OperationChangedSubscription = { operationChanged: { action: EventAction, operationId: string, name?: string | null, operation?: { id: string, name: string, description: string, createdAt: string, updatedAt: string, members: Array<{ role: OperationRole, user: { id: string, username: string, roles: Array<string>, active: boolean, createdAt: string, updatedAt: string } }> } | null } };

export type OperationMemberChangedSubscriptionVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type OperationMemberChangedSubscription = { operationMemberChanged: { action: EventAction, operationId: string, userId: string } };

export type RegKeyEntryFieldsFragment = { scopeKey: string, hive: string, path: string, name: string, parent?: string | null, modified?: number | null, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null };

export type RegValueEntryFieldsFragment = { scopeKey: string, keyPath: string, name: string, type: string, rawType?: number | null, size?: number | null, data?: unknown | null, truncated: boolean, seenAt?: string | null, writtenAt?: string | null, goneAt?: string | null, goneHow?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, writtenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null };

export type RegistryBrowserQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type RegistryBrowserQuery = { registryBrowser: { key: string, usersListedAt?: string | null, sessions: Array<{ id: string, number: number, host?: string | null, user?: string | null, actingUser?: string | null, state: string, lastSeenAt?: string | null }>, scopes: Array<{ scopeKey: string, user?: string | null, sid?: string | null, profilePath?: string | null, loaded?: boolean | null, lastSeenAt: string }>, usersListedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null } };

export type RegistryBrowserKeysQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  parentPath: Scalars['String']['input'];
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type RegistryBrowserKeysQuery = { registryBrowserKeys: { key?: { scopeKey: string, hive: string, path: string, name: string, parent?: string | null, modified?: number | null, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null } | null, nodes: Array<{ scopeKey: string, hive: string, path: string, name: string, parent?: string | null, modified?: number | null, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null }>, pageInfo: { endCursor?: string | null, hasNextPage: boolean } } };

export type RegistryBrowserValuesQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  keyPath: Scalars['String']['input'];
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<Scalars['String']['input']>;
  sortDirection?: InputMaybe<SortDirection>;
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type RegistryBrowserValuesQuery = { registryBrowserValues: { key?: { scopeKey: string, hive: string, path: string, name: string, parent?: string | null, modified?: number | null, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null } | null, nodes: Array<{ scopeKey: string, keyPath: string, name: string, type: string, rawType?: number | null, size?: number | null, data?: unknown | null, truncated: boolean, seenAt?: string | null, writtenAt?: string | null, goneAt?: string | null, goneHow?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, writtenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null }>, pageInfo: { endCursor?: string | null, hasNextPage: boolean } } };

export type RegistryBrowserSearchQueryVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  query: Scalars['String']['input'];
  rootPath?: InputMaybe<Scalars['String']['input']>;
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  showDeleted?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type RegistryBrowserSearchQuery = { registryBrowserSearch: { nodes: Array<{ kind: string, scopeKey: string, key?: { scopeKey: string, hive: string, path: string, name: string, parent?: string | null, modified?: number | null, known: boolean, seenAt?: string | null, goneAt?: string | null, goneHow?: string | null, listedAt?: string | null, listErr?: string | null, listErrAt?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listedBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, listErrBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null } | null, value?: { scopeKey: string, keyPath: string, name: string, type: string, rawType?: number | null, size?: number | null, data?: unknown | null, truncated: boolean, seenAt?: string | null, writtenAt?: string | null, goneAt?: string | null, goneHow?: string | null, seenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, writtenBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null, goneBy?: { taskId: string, sessionId: string, number: number, user?: string | null } | null } | null }>, pageInfo: { endCursor?: string | null, hasNextPage: boolean } } };

export type RegistryBrowserChangedSubscriptionVariables = Exact<{
  sessionId: Scalars['ID']['input'];
}>;


export type RegistryBrowserChangedSubscription = { registryBrowserChanged: { scopeKey: string, keyPath: string } };

export type DeleteRegistryBrowserTreeMutationVariables = Exact<{
  sessionId: Scalars['ID']['input'];
  path: Scalars['String']['input'];
  hkcuScope?: InputMaybe<Scalars['String']['input']>;
  reason: Scalars['String']['input'];
}>;


export type DeleteRegistryBrowserTreeMutation = { deleteRegistryBrowserTree: { deletedKeys: number, deletedValues: number } };

export type SessionFieldsFragment = { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null };

export type MySessionsQueryVariables = Exact<{
  activeOnly?: InputMaybe<Scalars['Boolean']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type MySessionsQuery = { mySessions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null } } };

export type SessionsQueryVariables = Exact<{
  userId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  activeOnly?: InputMaybe<Scalars['Boolean']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type SessionsQuery = { sessions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null } } };

export type SessionQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type SessionQuery = { session: { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null } };

export type RevokeSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type RevokeSessionMutation = { revokeSession: boolean };

export type RevokeAllMySessionsMutationVariables = Exact<{ [key: string]: never; }>;


export type RevokeAllMySessionsMutation = { revokeAllMySessions: number };

export type AdminRevokeSessionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type AdminRevokeSessionMutation = { adminRevokeSession: boolean };

export type MySessionChangedSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type MySessionChangedSubscription = { mySessionChanged: { action: EventAction, sessionId: string, userId: string, session?: { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null } | null } };

export type SessionChangedSubscriptionVariables = Exact<{
  userId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type SessionChangedSubscription = { sessionChanged: { action: EventAction, sessionId: string, userId: string, session?: { id: string, userId: string, ipAddress: string, userAgent: string, browser: string, os: string, device: string, status: SessionStatus, lastActivityAt?: string | null, isCurrent: boolean, createdAt: string, updatedAt: string, user?: { id: string, username: string } | null } | null } };

export type SkillChangelogQueryVariables = Exact<{ [key: string]: never; }>;


export type SkillChangelogQuery = { skillChangelog: { currentVersion: number, releases: Array<{ version: number, date: string, notes: Array<string> }> } };

export type SnoozeSkillUpdateMutationVariables = Exact<{
  version: Scalars['Int']['input'];
}>;


export type SnoozeSkillUpdateMutation = { snoozeSkillUpdate: { id: string, skillUpdateSnoozedVersion?: number | null } };

export type SkillRegistryQueryVariables = Exact<{ [key: string]: never; }>;


export type SkillRegistryQuery = { skillRegistry: { maxUploadBytes: number, skills: Array<{ id: string, name: string, description: string, ownerUserId: string, ownerUsername: string, currentVersion: number, updatedAt: string, sizeBytes: number, mine: boolean, downloadedVersion?: number | null, downloadedAt?: string | null, snoozedVersion?: number | null, downloadUrl: string }> } };

export type SkillVersionsQueryVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type SkillVersionsQuery = { skillVersions: Array<{ version: number, uploadedAt: string, uploadedByUsername: string, sizeBytes: number, notes: string, viaAgent: boolean }> };

export type SnoozeSkillMutationVariables = Exact<{
  name: Scalars['String']['input'];
  version: Scalars['Int']['input'];
}>;


export type SnoozeSkillMutation = { snoozeSkill: { id: string, snoozedVersion?: number | null } };

export type RemoveSkillMutationVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type RemoveSkillMutation = { removeSkill: { id: string, name: string } };

export type SkillChangedSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type SkillChangedSubscription = { skillChanged: { action: EventAction, skillId: string, name: string } };

export type StorageStatusQueryVariables = Exact<{ [key: string]: never; }>;


export type StorageStatusQuery = { storageStatus: { at: string, recordsError?: string | null, seaweedfs: { configured: boolean, reachable: boolean, error?: string | null, version?: string | null, leader?: string | null, slots: number, freeSlots: number }, disks: Array<{ node: string, dir?: string | null, error?: string | null, total: number, used: number, free: number, volumes: number, maxVolumes: number }>, buckets: Array<{ name: string, purposes: Array<string>, volumes: number, writableVolumes: number, readOnlyVolumes: number, size: number, deletedBytes: number, objects: number, objectBytes: number }>, warnings: Array<{ level: string, code: string, bucket?: string | null, message: string }> } };

export type StorageWarningsQueryVariables = Exact<{ [key: string]: never; }>;


export type StorageWarningsQuery = { storageStatus: { warnings: Array<{ level: string }> } };

export type StorageConsumersQueryVariables = Exact<{
  bucket: Scalars['String']['input'];
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type StorageConsumersQuery = { storageConsumers: { totalCount: number, edges: Array<{ cursor: string, node: { operationId?: string | null, operationName?: string | null, purpose: string, kind: string, objects: number, bytes: number } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type StorageActionFieldsFragment = { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> };

export type StorageActionQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type StorageActionQuery = { storageAction?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, reclaimVolumes: Array<{ id: number, bucket: string, server: string, size: number, deletedBytes: number, state: string, freed: number, msg?: string | null, startedAt?: string | null, finishedAt?: string | null }>, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null } | null };

export type CancelStorageActionMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type CancelStorageActionMutation = { cancelStorageAction: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } };

export type StorageActionsQueryVariables = Exact<{
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type StorageActionsQuery = { storageActions: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type ReclaimStorageMutationVariables = Exact<{ [key: string]: never; }>;


export type ReclaimStorageMutation = { reclaimStorage: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } };

export type GrowStorageBucketMutationVariables = Exact<{
  bucket: Scalars['String']['input'];
}>;


export type GrowStorageBucketMutation = { growStorageBucket: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } };

export type StorageRetentionFieldsFragment = { enabled: boolean, olderThanDays: number, updatedAt?: string | null, nextRunAt?: string | null, updatedBy?: { type: string, id: string, name?: string | null } | null, lastRun?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } | null };

export type StorageRetentionQueryVariables = Exact<{ [key: string]: never; }>;


export type StorageRetentionQuery = { storageRetention: { enabled: boolean, olderThanDays: number, updatedAt?: string | null, nextRunAt?: string | null, updatedBy?: { type: string, id: string, name?: string | null } | null, lastRun?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } | null } };

export type StorageCleanupPreviewQueryVariables = Exact<{
  olderThanDays: Scalars['Int']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type StorageCleanupPreviewQuery = { storageCleanupPreview: { olderThanDays: number, before: string, recordings: number, bytes: number, operations: { totalCount: number, edges: Array<{ cursor: string, node: { operationId: string, operationName?: string | null, recordings: number, bytes: number } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } } };

export type SetStorageRetentionMutationVariables = Exact<{
  enabled: Scalars['Boolean']['input'];
  olderThanDays: Scalars['Int']['input'];
}>;


export type SetStorageRetentionMutation = { setStorageRetention: { enabled: boolean, olderThanDays: number, updatedAt?: string | null, nextRunAt?: string | null, updatedBy?: { type: string, id: string, name?: string | null } | null, lastRun?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } | null } };

export type CleanUpStorageMutationVariables = Exact<{
  olderThanDays: Scalars['Int']['input'];
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type CleanUpStorageMutation = { cleanUpStorage: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } };

export type OperationFilesRetentionQueryVariables = Exact<{ [key: string]: never; }>;


export type OperationFilesRetentionQuery = { operationFilesRetention: { enabled: boolean, olderThanDays: number, updatedAt?: string | null, nextRunAt?: string | null, updatedBy?: { type: string, id: string, name?: string | null } | null, lastRun?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } | null } };

export type OperationFilesCleanupPreviewQueryVariables = Exact<{
  olderThanDays: Scalars['Int']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type OperationFilesCleanupPreviewQuery = { operationFilesCleanupPreview: { olderThanDays: number, before: string, groups: number, bytes: number, operations: { totalCount: number, edges: Array<{ cursor: string, node: { operationId: string, operationName?: string | null, groups: number, bytes: number } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } } };

export type SetOperationFilesRetentionMutationVariables = Exact<{
  enabled: Scalars['Boolean']['input'];
  olderThanDays: Scalars['Int']['input'];
}>;


export type SetOperationFilesRetentionMutation = { setOperationFilesRetention: { enabled: boolean, olderThanDays: number, updatedAt?: string | null, nextRunAt?: string | null, updatedBy?: { type: string, id: string, name?: string | null } | null, lastRun?: { id: string, action: string, bucket?: string | null, status: string, error?: string | null, startedAt: string, finishedAt?: string | null, freed: number, volumes: number, olderThanDays?: number | null, before?: string | null, operationId?: string | null, operationName?: string | null, recordings: number, bytes: number, plannedRecordings: number, plannedBytes: number, step?: string | null, stepAt?: string | null, cancelRequestedAt?: string | null, vacuumPaused: boolean, actor: { type: string, id: string, name?: string | null }, cancelledBy?: { type: string, id: string, name?: string | null } | null, reclaimVolumes: Array<{ state: string }> } | null } };

export type CleanUpOperationFilesMutationVariables = Exact<{
  olderThanDays: Scalars['Int']['input'];
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type CleanUpOperationFilesMutation = { cleanUpOperationFiles: { groups: number, bytes: number } };

export type TaskFieldsFragment = { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null };

export type TaskBacklinkFieldsFragment = { id: string, operationId: string, name: string, stage: TaskStage, status: TaskStatus, riskScore: number, profitScore: number, assignees: Array<{ id: string, username: string }> };

export type TaskQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type TaskQuery = { task: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type TasksQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  stage?: InputMaybe<TaskStage>;
  excludeStages?: InputMaybe<Array<TaskStage> | TaskStage>;
  riskScoreMin?: InputMaybe<Scalars['Int']['input']>;
  riskScoreMax?: InputMaybe<Scalars['Int']['input']>;
  profitScoreMin?: InputMaybe<Scalars['Int']['input']>;
  profitScoreMax?: InputMaybe<Scalars['Int']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type TasksQuery = { tasks: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type TasksReferencingWikiDocumentQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type TasksReferencingWikiDocumentQuery = { tasksReferencingWikiDocument: Array<{ id: string, operationId: string, name: string, stage: TaskStage, status: TaskStatus, riskScore: number, profitScore: number, assignees: Array<{ id: string, username: string }> }> };

export type CreateTaskMutationVariables = Exact<{
  input: CreateTaskInput;
}>;


export type CreateTaskMutation = { createTask: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type UpdateTaskMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateTaskInput;
}>;


export type UpdateTaskMutation = { updateTask: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type ChangeTaskStageMutationVariables = Exact<{
  input: ChangeTaskStageInput;
}>;


export type ChangeTaskStageMutation = { changeTaskStage: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type SetTaskAssigneesMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  assigneeIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type SetTaskAssigneesMutation = { setTaskAssignees: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type SetTaskWikiReferencesMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  wikiIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type SetTaskWikiReferencesMutation = { setTaskWikiReferences: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type AddTaskWikiReferenceMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  wikiId: Scalars['ID']['input'];
}>;


export type AddTaskWikiReferenceMutation = { addTaskWikiReference: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type SetTaskCredentialReferencesMutationVariables = Exact<{
  taskId: Scalars['ID']['input'];
  credentialIds: Array<Scalars['ID']['input']> | Scalars['ID']['input'];
}>;


export type SetTaskCredentialReferencesMutation = { setTaskCredentialReferences: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type DeleteTaskMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteTaskMutation = { deleteTask: boolean };

export type TaskChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type TaskChangedSubscription = { taskChanged: { action: EventAction, taskId: string, operationId: string, task?: { id: string, rev: number, operationId: string, name: string, description: string, riskScore: number, riskDescription: string, profitScore: number, profitDescription: string, stage: TaskStage, status: TaskStatus, summary: string, lastUpdatedAt?: string | null, deletedAt?: string | null, doneAt?: string | null, createdAt: string, updatedAt: string, assignees: Array<{ id: string, username: string }>, wikiReferences: Array<{ id: string, title: string, emoji: string }>, credentialReferences: Array<{ id: string, name: string, type: CredentialType }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } | null } };

export type TimelineEventFieldsFragment = { id: string, operationId: string, topic: string, subjectKind: string, subjectId: string, subjectName: string, occurredAt: string, metadata: string, actorKind: string, actorLabel: string, actor?: { id: string, username: string } | null };

export type TimelineBucketsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  granularity?: InputMaybe<TimelineGranularity>;
  timezone: Scalars['String']['input'];
  from?: InputMaybe<Scalars['String']['input']>;
  to?: InputMaybe<Scalars['String']['input']>;
  types?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  actorIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
}>;


export type TimelineBucketsQuery = { timelineBuckets: Array<{ bucketStart: string, count: number, topicCounts: Array<{ topic: string, subjectKind: string, count: number, emoji: string, icon: string, color: string }> }> };

export type TimelineEventsByDayQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  date: Scalars['DateTime']['input'];
  timezone: Scalars['String']['input'];
  granularity?: InputMaybe<TimelineGranularity>;
  types?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
  actorIds?: InputMaybe<Array<Scalars['ID']['input']> | Scalars['ID']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type TimelineEventsByDayQuery = { timelineEventsByDay: { edges: Array<{ cursor: string, node: { id: string, operationId: string, topic: string, subjectKind: string, subjectId: string, subjectName: string, occurredAt: string, metadata: string, actorKind: string, actorLabel: string, actor?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null } } };

export type TimelineEventAddedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type TimelineEventAddedSubscription = { timelineEventAdded: { id: string, operationId: string, topic: string, subjectKind: string, subjectId: string, subjectName: string, occurredAt: string, metadata: string, actorKind: string, actorLabel: string, actor?: { id: string, username: string } | null } };

export type CreateCustomTimelineEventMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: CreateCustomTimelineEventInput;
}>;


export type CreateCustomTimelineEventMutation = { createCustomTimelineEvent: { id: string, operationId: string, topic: string, subjectKind: string, subjectId: string, subjectName: string, occurredAt: string, metadata: string, actorKind: string, actorLabel: string, actor?: { id: string, username: string } | null } };

export type UpdateCustomTimelineEventMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateCustomTimelineEventInput;
}>;


export type UpdateCustomTimelineEventMutation = { updateCustomTimelineEvent: { id: string, operationId: string, topic: string, subjectKind: string, subjectId: string, subjectName: string, occurredAt: string, metadata: string, actorKind: string, actorLabel: string, actor?: { id: string, username: string } | null } };

export type DeleteCustomTimelineEventMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteCustomTimelineEventMutation = { deleteCustomTimelineEvent: boolean };

export type UserFieldsFragment = { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string };

export type MeQueryVariables = Exact<{ [key: string]: never; }>;


export type MeQuery = { me: { hiddenIdentities: Array<string>, skillDownloadedVersion?: number | null, skillDownloadedAt?: string | null, skillUpdateSnoozedVersion?: number | null, completedGuides: Array<string>, frequentIcons: Array<string>, id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string, recentOperations: Array<{ id: string, name: string, description: string }> } };

export type CompleteGuideMutationVariables = Exact<{
  guide: Scalars['String']['input'];
}>;


export type CompleteGuideMutation = { completeGuide: { id: string, completedGuides: Array<string> } };

export type RecordIconUseMutationVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type RecordIconUseMutation = { recordIconUse: { id: string, frequentIcons: Array<string> } };

export type TouchRecentOperationMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type TouchRecentOperationMutation = { touchRecentOperation: { id: string, recentOperations: Array<{ id: string, name: string, description: string }> } };

export type ImportLocalPreferencesMutationVariables = Exact<{
  input: ImportLocalPreferencesInput;
}>;


export type ImportLocalPreferencesMutation = { importLocalPreferences: { id: string, frequentIcons: Array<string>, recentOperations: Array<{ id: string, name: string, description: string }> } };

export type UserQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type UserQuery = { user: { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string } };

export type UsersQueryVariables = Exact<{
  search?: InputMaybe<Scalars['String']['input']>;
  sortBy?: InputMaybe<UserSortField>;
  sortDirection?: InputMaybe<SortDirection>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type UsersQuery = { users: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string, apiKey?: { id: string, keyId: string, enabled: boolean, readOnly: boolean, expiresAt?: string | null, lastUsedAt?: string | null, createdAt: string, updatedAt: string } | null } }>, pageInfo: { hasNextPage: boolean, hasPreviousPage: boolean, startCursor?: string | null, endCursor?: string | null } } };

export type CreateUserMutationVariables = Exact<{
  input: CreateUserInput;
}>;


export type CreateUserMutation = { createUser: { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string } };

export type UpdateUserMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateUserInput;
}>;


export type UpdateUserMutation = { updateUser: { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string } };

export type DeleteUserMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteUserMutation = { deleteUser: boolean };

export type SetHiddenIdentitiesMutationVariables = Exact<{
  names: Array<Scalars['String']['input']> | Scalars['String']['input'];
}>;


export type SetHiddenIdentitiesMutation = { setHiddenIdentities: { id: string, hiddenIdentities: Array<string> } };

export type UserChangedSubscriptionVariables = Exact<{ [key: string]: never; }>;


export type UserChangedSubscription = { userChanged: { action: EventAction, userId: string, username?: string | null, user?: { id: string, username: string, roles: Array<string>, active: boolean, authSource: string, createdAt: string, updatedAt: string } | null } };

export type VpnTunnelFieldsFragment = { id: string, operationId: string, operationName: string, routes: Array<string>, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, clients: number, open: number, streams: number, stopsAt?: string | null };

export type VpnTunnelsQueryVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
  search?: InputMaybe<Scalars['String']['input']>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type VpnTunnelsQuery = { vpnTunnels: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, operationId: string, operationName: string, routes: Array<string>, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, clients: number, open: number, streams: number, stopsAt?: string | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type VpnTunnelChangedSubscriptionVariables = Exact<{
  operationId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type VpnTunnelChangedSubscription = { vpnTunnelChanged: { action: EventAction, id: string, operationId: string, tunnel?: { id: string, operationId: string, operationName: string, routes: Array<string>, sessionId: string, sessionNumber: number, taskId: string, openedBy: string, openedByName?: string | null, openedAt: string, listening: boolean, clients: number, open: number, streams: number, stopsAt?: string | null } | null } };

export type WikiDocumentTreeFieldsFragment = { id: string, operationId: string, parentDocumentId?: string | null, title: string, emoji: string, icon: string, color: string, sortOrder: string, childCount: number, hasContent: boolean, kind: WikiDocumentKind, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, updatedAt: string };

export type WikiDocumentLiteFieldsFragment = { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isTemplate: boolean, deletedAt?: string | null };

export type WikiDocumentBacklinkFieldsFragment = { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> };

export type WikiDocumentFieldsFragment = { id: string, operationId: string, parentDocumentId?: string | null, title: string, kind: WikiDocumentKind, content: string, emoji: string, color: string, icon: string, sortOrder: string, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, lastBackupAt?: string | null, createdAt: string, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null };

export type WikiDocumentBackupListFieldsFragment = { id: string, documentId: string, title: string, trigger: WikiDocumentBackupTrigger, description: string, contentLength: number, createdAt: string, createdBy?: { id: string, username: string } | null };

export type WikiDocumentBackupDetailFieldsFragment = { id: string, documentId: string, title: string, kind: WikiDocumentKind, content: string, contentLength: number, trigger: WikiDocumentBackupTrigger, description: string, createdAt: string, createdBy?: { id: string, username: string } | null };

export type WikiDocumentVisitListFieldsFragment = { id: string, visitedAt: string, document: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> } };

export type WikiDocumentTreeQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type WikiDocumentTreeQuery = { wikiDocumentTree: Array<{ id: string, operationId: string, parentDocumentId?: string | null, title: string, emoji: string, icon: string, color: string, sortOrder: string, childCount: number, hasContent: boolean, kind: WikiDocumentKind, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, updatedAt: string }> };

export type WikiTemplatesQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type WikiTemplatesQuery = { wikiTemplates: Array<{ id: string, operationId: string, parentDocumentId?: string | null, title: string, emoji: string, icon: string, color: string, sortOrder: string, childCount: number, hasContent: boolean, kind: WikiDocumentKind, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, updatedAt: string }> };

export type WikiDocumentMarkdownQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type WikiDocumentMarkdownQuery = { wikiDocumentMarkdown: string };

export type WikiDrawingSceneQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type WikiDrawingSceneQuery = { wikiDrawingScene: string };

export type WikiDocumentChildrenQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
}>;


export type WikiDocumentChildrenQuery = { wikiDocumentChildren: Array<{ id: string, operationId: string, parentDocumentId?: string | null, title: string, emoji: string, icon: string, color: string, sortOrder: string, childCount: number, hasContent: boolean, kind: WikiDocumentKind, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, updatedAt: string }> };

export type WikiDocumentTreeRevealPathQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type WikiDocumentTreeRevealPathQuery = { wikiDocumentTreeRevealPath: Array<{ id: string, operationId: string, parentDocumentId?: string | null, title: string, emoji: string, icon: string, color: string, sortOrder: string, childCount: number, hasContent: boolean, kind: WikiDocumentKind, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, updatedAt: string }> };

export type WikiDocumentDescendantIdsQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type WikiDocumentDescendantIdsQuery = { wikiDocumentDescendantIds: Array<string> };

export type WikiDocumentTrashCountQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type WikiDocumentTrashCountQuery = { wikiDocumentTrashCount: number };

export type WikiDocumentQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type WikiDocumentQuery = { wikiDocument: { id: string, operationId: string, parentDocumentId?: string | null, title: string, kind: WikiDocumentKind, content: string, emoji: string, color: string, icon: string, sortOrder: string, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, lastUpdatedAt?: string | null, lastBackupAt?: string | null, createdAt: string, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } };

export type WikiRecentDocumentsQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  sortBy?: InputMaybe<WikiDocumentSortField>;
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type WikiRecentDocumentsQuery = { wikiDocuments: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, parentDocumentId?: string | null, createdAt: string, updatedAt: string, lastUpdatedAt?: string | null, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }>, createdBy?: { id: string, username: string } | null, lastUpdatedBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type WikiSearchQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  scope?: InputMaybe<Scalars['ID']['input']>;
  query: Scalars['String']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type WikiSearchQuery = { wikiSearch: { total: number, hits: Array<{ snippet: string, score?: number | null, document: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, parentDocumentId?: string | null, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }>, createdBy?: { id: string, username: string } | null }, matchRanges: Array<{ start: number, end: number }> }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type WikiDocumentLiteQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type WikiDocumentLiteQuery = { wikiDocument: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isTemplate: boolean, deletedAt?: string | null } };

export type WikiDocumentPreviewQueryVariables = Exact<{
  id: Scalars['ID']['input'];
  excerptLength?: InputMaybe<Scalars['Int']['input']>;
}>;


export type WikiDocumentPreviewQuery = { wikiDocument: { excerpt: string, hasContent: boolean, kind: WikiDocumentKind, childCount: number, updatedAt: string, id: string, title: string, emoji: string, icon: string, color: string, isTemplate: boolean, deletedAt?: string | null, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, isDeleted: boolean }> } };

export type WikiDocumentBacklinksQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type WikiDocumentBacklinksQuery = { wikiDocumentBacklinks: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, updatedAt: string, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> }> };

export type WikiDocumentTrashQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type WikiDocumentTrashQuery = { wikiDocumentTrash: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, deletedAt?: string | null, createdAt: string, deletedBy?: { id: string, username: string } | null, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type WikiDocumentBackupsQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type WikiDocumentBackupsQuery = { wikiDocumentBackups: { totalCount: number, edges: Array<{ cursor: string, node: { id: string, documentId: string, title: string, trigger: WikiDocumentBackupTrigger, description: string, contentLength: number, createdAt: string, createdBy?: { id: string, username: string } | null } }>, pageInfo: { hasNextPage: boolean, endCursor?: string | null } } };

export type WikiDocumentBackupDetailQueryVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type WikiDocumentBackupDetailQuery = { wikiDocumentBackup: { id: string, documentId: string, title: string, kind: WikiDocumentKind, content: string, contentLength: number, trigger: WikiDocumentBackupTrigger, description: string, createdAt: string, createdBy?: { id: string, username: string } | null } };

export type WikiDocumentPresenceQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type WikiDocumentPresenceQuery = { wikiDocumentPresence: { documentId: string, activeEditors: Array<{ userId: string, username: string, connectedAt: string }> } };

export type WikiDocumentHistoryQueryVariables = Exact<{
  operationId: Scalars['ID']['input'];
  first?: InputMaybe<Scalars['Int']['input']>;
  after?: InputMaybe<Scalars['String']['input']>;
}>;


export type WikiDocumentHistoryQuery = { wikiDocumentHistory: { totalCount: number, edges: Array<{ node: { id: string, visitedAt: string, document: { id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, ancestors: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind, isDeleted: boolean }> } } }> } };

export type CreateWikiDocumentMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
  input: CreateWikiDocumentInput;
}>;


export type CreateWikiDocumentMutation = { createWikiDocument: { id: string, operationId: string, title: string, emoji: string, color: string, icon: string, sortOrder: string, parentDocumentId?: string | null, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, createdAt: string, updatedAt: string, createdBy?: { id: string, username: string } | null } };

export type UpdateWikiDocumentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  input: UpdateWikiDocumentInput;
}>;


export type UpdateWikiDocumentMutation = { updateWikiDocument: { id: string, title: string, emoji: string, color: string, icon: string, sortOrder: string, parentDocumentId?: string | null, pageType?: string | null, tags: Array<string>, status: WikiDocumentStatus, updatedAt: string } };

export type ReorderWikiDocumentSiblingsMutationVariables = Exact<{
  input: ReorderWikiDocumentSiblingsInput;
}>;


export type ReorderWikiDocumentSiblingsMutation = { reorderWikiDocumentSiblings: Array<{ id: string, sortOrder: string, parentDocumentId?: string | null, updatedAt: string }> };

export type DeleteWikiDocumentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteWikiDocumentMutation = { deleteWikiDocument: boolean };

export type DuplicateWikiDocumentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  withChildren?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type DuplicateWikiDocumentMutation = { duplicateWikiDocument: { id: string, operationId: string, title: string, emoji: string, color: string, icon: string, sortOrder: string, parentDocumentId?: string | null, createdAt: string, updatedAt: string } };

export type SetWikiDocumentTemplateMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  isTemplate: Scalars['Boolean']['input'];
}>;


export type SetWikiDocumentTemplateMutation = { setWikiDocumentTemplate: { id: string, operationId: string, title: string, emoji: string, icon: string, color: string, sortOrder: string, parentDocumentId?: string | null, isTemplate: boolean, updatedAt: string } };

export type InstantiateTemplateMutationVariables = Exact<{
  templateId: Scalars['ID']['input'];
  targetOperationId: Scalars['ID']['input'];
  parentDocumentId?: InputMaybe<Scalars['ID']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
  emoji?: InputMaybe<Scalars['String']['input']>;
  icon?: InputMaybe<Scalars['String']['input']>;
  color?: InputMaybe<Scalars['String']['input']>;
}>;


export type InstantiateTemplateMutation = { instantiateTemplate: { id: string, operationId: string, title: string, emoji: string, color: string, icon: string, sortOrder: string, parentDocumentId?: string | null, isTemplate: boolean, sourceTemplateId?: string | null, checklistTotal: number, checklistRequired: number, checklistAnswered: number, createdAt: string, updatedAt: string } };

export type RestoreWikiDocumentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
  cascade?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type RestoreWikiDocumentMutation = { restoreWikiDocument: { id: string, operationId: string, title: string, emoji: string, icon: string, color: string, sortOrder: string, parentDocumentId?: string | null } };

export type WikiDocumentTrashedDescendantsQueryVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type WikiDocumentTrashedDescendantsQuery = { wikiDocumentTrashedDescendants: Array<{ id: string, title: string, emoji: string, icon: string, color: string, kind: WikiDocumentKind }> };

export type PermanentlyDeleteWikiDocumentMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type PermanentlyDeleteWikiDocumentMutation = { permanentlyDeleteWikiDocument: boolean };

export type EmptyWikiDocumentTrashMutationVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type EmptyWikiDocumentTrashMutation = { emptyWikiDocumentTrash: boolean };

export type CreateWikiDocumentBackupMutationVariables = Exact<{
  documentId: Scalars['ID']['input'];
  description?: InputMaybe<Scalars['String']['input']>;
}>;


export type CreateWikiDocumentBackupMutation = { createWikiDocumentBackup: { id: string, documentId: string, title: string, trigger: WikiDocumentBackupTrigger, description: string, createdAt: string, createdBy?: { id: string, username: string } | null } };

export type RestoreWikiDocumentBackupMutationVariables = Exact<{
  documentId: Scalars['ID']['input'];
  backupId: Scalars['ID']['input'];
}>;


export type RestoreWikiDocumentBackupMutation = { restoreWikiDocumentBackup: { id: string, title: string, content: string } };

export type DeleteWikiDocumentBackupMutationVariables = Exact<{
  id: Scalars['ID']['input'];
}>;


export type DeleteWikiDocumentBackupMutation = { deleteWikiDocumentBackup: boolean };

export type TrackWikiDocumentVisitMutationVariables = Exact<{
  documentId: Scalars['ID']['input'];
}>;


export type TrackWikiDocumentVisitMutation = { trackWikiDocumentVisit: { id: string, visitedAt: string } };

export type WikiDocumentChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type WikiDocumentChangedSubscription = { wikiDocumentChanged: { action: EventAction, documentId: string, operationId: string, parentDocumentId?: string | null, previousParentDocumentId?: string | null } };

export type WikiDocumentPresenceChangedSubscriptionVariables = Exact<{
  operationId: Scalars['ID']['input'];
}>;


export type WikiDocumentPresenceChangedSubscription = { wikiDocumentPresenceChanged: { documentId: string, operationId: string, userId: string, username: string, action: PresenceAction } };

export class TypedDocumentString<TResult, TVariables>
  extends String
  implements DocumentTypeDecoration<TResult, TVariables>
{
  __apiType?: NonNullable<DocumentTypeDecoration<TResult, TVariables>['__apiType']>;
  private value: string;
  public __meta__?: Record<string, any> | undefined;

  constructor(value: string, __meta__?: Record<string, any> | undefined) {
    super(value);
    this.value = value;
    this.__meta__ = __meta__;
  }

  override toString(): string & DocumentTypeDecoration<TResult, TVariables> {
    return this.value;
  }
}
export const AgentActionFieldsFragmentDoc = new TypedDocumentString(`
    fragment AgentActionFields on AgentAction {
  id
  agentKeyId
  agentName
  tool
  write
  outcome
  error
  arguments
  durationMs
  occurredAt
  operation {
    id
    name
  }
}
    `, {"fragmentName":"AgentActionFields"}) as unknown as TypedDocumentString<AgentActionFieldsFragment, unknown>;
export const AgentKeyFieldsFragmentDoc = new TypedDocumentString(`
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}
    `, {"fragmentName":"AgentKeyFields"}) as unknown as TypedDocumentString<AgentKeyFieldsFragment, unknown>;
export const ApiKeyFieldsFragmentDoc = new TypedDocumentString(`
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}
    `, {"fragmentName":"APIKeyFields"}) as unknown as TypedDocumentString<ApiKeyFieldsFragment, unknown>;
export const BuildFileFieldsFragmentDoc = new TypedDocumentString(`
    fragment BuildFileFields on BuildFile {
  id
  operationId
  name
  size
  sha256
  mediaType
  createdAt
}
    `, {"fragmentName":"BuildFileFields"}) as unknown as TypedDocumentString<BuildFileFieldsFragment, unknown>;
export const BuildRecipeFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"BuildRecipeFields"}) as unknown as TypedDocumentString<BuildRecipeFieldsFragment, unknown>;
export const ModuleFieldDefFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"ModuleFieldDefFields"}) as unknown as TypedDocumentString<ModuleFieldDefFieldsFragment, unknown>;
export const BuildFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"BuildFields"}) as unknown as TypedDocumentString<BuildFieldsFragment, unknown>;
export const ChannelEndpointFieldsFragmentDoc = new TypedDocumentString(`
    fragment ChannelEndpointFields on ChannelEndpoint {
  id
  operationId
  name
  slug
  description
  moduleName
  kind
  schemaVersion
  schemaChanged
  values
  problems {
    key
    message
  }
  revision
  updatedBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}
    `, {"fragmentName":"ChannelEndpointFields"}) as unknown as TypedDocumentString<ChannelEndpointFieldsFragment, unknown>;
export const CredentialCommentFieldsFragmentDoc = new TypedDocumentString(`
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
    `, {"fragmentName":"CredentialCommentFields"}) as unknown as TypedDocumentString<CredentialCommentFieldsFragment, unknown>;
export const CredentialFieldsFragmentDoc = new TypedDocumentString(`
    fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}`, {"fragmentName":"CredentialFields"}) as unknown as TypedDocumentString<CredentialFieldsFragment, unknown>;
export const CredentialFieldsWithOperationFragmentDoc = new TypedDocumentString(`
    fragment CredentialFieldsWithOperation on Credential {
  ...CredentialFields
  operation {
    id
    name
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`, {"fragmentName":"CredentialFieldsWithOperation"}) as unknown as TypedDocumentString<CredentialFieldsWithOperationFragment, unknown>;
export const CredentialChipFieldsFragmentDoc = new TypedDocumentString(`
    fragment CredentialChipFields on Credential {
  id
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  validity
  keys {
    name
    content
  }
  properties {
    name
    value
  }
}
    `, {"fragmentName":"CredentialChipFields"}) as unknown as TypedDocumentString<CredentialChipFieldsFragment, unknown>;
export const FsTaskRefFieldsFragmentDoc = new TypedDocumentString(`
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
    `, {"fragmentName":"FsTaskRefFields"}) as unknown as TypedDocumentString<FsTaskRefFieldsFragment, unknown>;
export const FsEntryFieldsFragmentDoc = new TypedDocumentString(`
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}`, {"fragmentName":"FsEntryFields"}) as unknown as TypedDocumentString<FsEntryFieldsFragment, unknown>;
export const HashFieldsFragmentDoc = new TypedDocumentString(`
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}
    `, {"fragmentName":"HashFields"}) as unknown as TypedDocumentString<HashFieldsFragment, unknown>;
export const HashFieldsWithCredentialFragmentDoc = new TypedDocumentString(`
    fragment HashFieldsWithCredential on Hash {
  ...HashFields
  credential {
    id
    name
    type
    username
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`, {"fragmentName":"HashFieldsWithCredential"}) as unknown as TypedDocumentString<HashFieldsWithCredentialFragment, unknown>;
export const HashFieldsWithOperationFragmentDoc = new TypedDocumentString(`
    fragment HashFieldsWithOperation on Hash {
  ...HashFields
  operation {
    id
    name
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`, {"fragmentName":"HashFieldsWithOperation"}) as unknown as TypedDocumentString<HashFieldsWithOperationFragment, unknown>;
export const HashChipFieldsFragmentDoc = new TypedDocumentString(`
    fragment HashChipFields on Hash {
  id
  operationId
  value
  status
  credentialId
}
    `, {"fragmentName":"HashChipFields"}) as unknown as TypedDocumentString<HashChipFieldsFragment, unknown>;
export const MachineFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"MachineFields"}) as unknown as TypedDocumentString<MachineFieldsFragment, unknown>;
export const MinionListenerFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionListenerFields on MinionListener {
  id
  operationId
  operationName
  bind
  listen
  bound
  udp
  front
  to
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}
    `, {"fragmentName":"MinionListenerFields"}) as unknown as TypedDocumentString<MinionListenerFieldsFragment, unknown>;
export const MinionSessionFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}
    `, {"fragmentName":"MinionSessionFields"}) as unknown as TypedDocumentString<MinionSessionFieldsFragment, unknown>;
export const MinionFeedbackFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionFeedbackFields on MinionFeedback {
  id
  level
  msg
  code
  taskId
  at
  count
  receivedAt
  unread
  ignored
  fromCore
}
    `, {"fragmentName":"MinionFeedbackFields"}) as unknown as TypedDocumentString<MinionFeedbackFieldsFragment, unknown>;
export const MinionSessionsLayoutFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionSessionsLayoutFields on MinionSessionsLayout {
  columns
  sort {
    column
    direction
  }
  filters {
    column
    op
    text
    values
    min
    max
    seconds
    from
    to
  }
  split
  consoleSplit
  filesSplit
  paneTextSize
  promptFx
  widths {
    column
    px
  }
  paneParked
  folders {
    operationId
    folderId
  }
}
    `, {"fragmentName":"MinionSessionsLayoutFields"}) as unknown as TypedDocumentString<MinionSessionsLayoutFieldsFragment, unknown>;
export const MinionSessionFolderFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionSessionFolderFields on MinionSessionFolder {
  id
  operationId
  name
  icon
  emoji
  color
  order
  sessions
}
    `, {"fragmentName":"MinionSessionFolderFields"}) as unknown as TypedDocumentString<MinionSessionFolderFieldsFragment, unknown>;
export const MinionTargetFieldsFragmentDoc = new TypedDocumentString(`
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}
    `, {"fragmentName":"MinionTargetFields"}) as unknown as TypedDocumentString<MinionTargetFieldsFragment, unknown>;
export const MinionFileFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"MinionFileFields"}) as unknown as TypedDocumentString<MinionFileFieldsFragment, unknown>;
export const MinionTaskFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"MinionTaskFields"}) as unknown as TypedDocumentString<MinionTaskFieldsFragment, unknown>;
export const RecordingFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"RecordingFields"}) as unknown as TypedDocumentString<RecordingFieldsFragment, unknown>;
export const ModuleFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"ModuleFields"}) as unknown as TypedDocumentString<ModuleFieldsFragment, unknown>;
export const BuildSchemaFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"BuildSchemaFields"}) as unknown as TypedDocumentString<BuildSchemaFieldsFragment, unknown>;
export const ModuleCredentialFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"ModuleCredentialFields"}) as unknown as TypedDocumentString<ModuleCredentialFieldsFragment, unknown>;
export const ModuleDetailFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"ModuleDetailFields"}) as unknown as TypedDocumentString<ModuleDetailFieldsFragment, unknown>;
export const ModuleActionInvocationFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"ModuleActionInvocationFields"}) as unknown as TypedDocumentString<ModuleActionInvocationFieldsFragment, unknown>;
export const OperationFileFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"OperationFileFields"}) as unknown as TypedDocumentString<OperationFileFieldsFragment, unknown>;
export const OperationFileGroupFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"OperationFileGroupFields"}) as unknown as TypedDocumentString<OperationFileGroupFieldsFragment, unknown>;
export const DistributionChannelFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"DistributionChannelFields"}) as unknown as TypedDocumentString<DistributionChannelFieldsFragment, unknown>;
export const DistributionStrategyFieldsFragmentDoc = new TypedDocumentString(`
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
}`, {"fragmentName":"DistributionStrategyFields"}) as unknown as TypedDocumentString<DistributionStrategyFieldsFragment, unknown>;
export const DistributionRecordFieldsFragmentDoc = new TypedDocumentString(`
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
    `, {"fragmentName":"DistributionRecordFields"}) as unknown as TypedDocumentString<DistributionRecordFieldsFragment, unknown>;
export const OperationalPortFieldsFragmentDoc = new TypedDocumentString(`
    fragment OperationalPortFields on OperationalPort {
  id
  operationId
  operationName
  port
  front
  to
  path
  program
  address
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}
    `, {"fragmentName":"OperationalPortFields"}) as unknown as TypedDocumentString<OperationalPortFieldsFragment, unknown>;
export const OperationMemberFieldsFragmentDoc = new TypedDocumentString(`
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
    `, {"fragmentName":"OperationMemberFields"}) as unknown as TypedDocumentString<OperationMemberFieldsFragment, unknown>;
export const OperationFieldsFragmentDoc = new TypedDocumentString(`
    fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}`, {"fragmentName":"OperationFields"}) as unknown as TypedDocumentString<OperationFieldsFragment, unknown>;
export const RegKeyEntryFieldsFragmentDoc = new TypedDocumentString(`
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}`, {"fragmentName":"RegKeyEntryFields"}) as unknown as TypedDocumentString<RegKeyEntryFieldsFragment, unknown>;
export const RegValueEntryFieldsFragmentDoc = new TypedDocumentString(`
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}`, {"fragmentName":"RegValueEntryFields"}) as unknown as TypedDocumentString<RegValueEntryFieldsFragment, unknown>;
export const SessionFieldsFragmentDoc = new TypedDocumentString(`
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}
    `, {"fragmentName":"SessionFields"}) as unknown as TypedDocumentString<SessionFieldsFragment, unknown>;
export const StorageActionFieldsFragmentDoc = new TypedDocumentString(`
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}
    `, {"fragmentName":"StorageActionFields"}) as unknown as TypedDocumentString<StorageActionFieldsFragment, unknown>;
export const StorageRetentionFieldsFragmentDoc = new TypedDocumentString(`
    fragment StorageRetentionFields on StorageRetention {
  enabled
  olderThanDays
  updatedAt
  updatedBy {
    type
    id
    name
  }
  lastRun {
    ...StorageActionFields
  }
  nextRunAt
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`, {"fragmentName":"StorageRetentionFields"}) as unknown as TypedDocumentString<StorageRetentionFieldsFragment, unknown>;
export const TaskFieldsFragmentDoc = new TypedDocumentString(`
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}
    `, {"fragmentName":"TaskFields"}) as unknown as TypedDocumentString<TaskFieldsFragment, unknown>;
export const TaskBacklinkFieldsFragmentDoc = new TypedDocumentString(`
    fragment TaskBacklinkFields on Task {
  id
  operationId
  name
  stage
  status
  riskScore
  profitScore
  assignees {
    id
    username
  }
}
    `, {"fragmentName":"TaskBacklinkFields"}) as unknown as TypedDocumentString<TaskBacklinkFieldsFragment, unknown>;
export const TimelineEventFieldsFragmentDoc = new TypedDocumentString(`
    fragment TimelineEventFields on TimelineEvent {
  id
  operationId
  topic
  subjectKind
  subjectId
  subjectName
  occurredAt
  metadata
  actor {
    id
    username
  }
  actorKind
  actorLabel
}
    `, {"fragmentName":"TimelineEventFields"}) as unknown as TypedDocumentString<TimelineEventFieldsFragment, unknown>;
export const UserFieldsFragmentDoc = new TypedDocumentString(`
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}
    `, {"fragmentName":"UserFields"}) as unknown as TypedDocumentString<UserFieldsFragment, unknown>;
export const VpnTunnelFieldsFragmentDoc = new TypedDocumentString(`
    fragment VPNTunnelFields on VPNTunnel {
  id
  operationId
  operationName
  routes
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  clients
  open
  streams
  stopsAt
}
    `, {"fragmentName":"VPNTunnelFields"}) as unknown as TypedDocumentString<VpnTunnelFieldsFragment, unknown>;
export const WikiDocumentTreeFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentTreeFields on WikiDocument {
  id
  operationId
  parentDocumentId
  title
  emoji
  icon
  color
  sortOrder
  childCount
  hasContent
  kind
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  lastUpdatedAt
  updatedAt
}
    `, {"fragmentName":"WikiDocumentTreeFields"}) as unknown as TypedDocumentString<WikiDocumentTreeFieldsFragment, unknown>;
export const WikiDocumentLiteFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentLiteFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  isTemplate
  deletedAt
}
    `, {"fragmentName":"WikiDocumentLiteFields"}) as unknown as TypedDocumentString<WikiDocumentLiteFieldsFragment, unknown>;
export const WikiDocumentBacklinkFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentBacklinkFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  updatedAt
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
}
    `, {"fragmentName":"WikiDocumentBacklinkFields"}) as unknown as TypedDocumentString<WikiDocumentBacklinkFieldsFragment, unknown>;
export const WikiDocumentFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentFields on WikiDocument {
  id
  operationId
  parentDocumentId
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
  title
  kind
  content
  emoji
  color
  icon
  sortOrder
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  lastBackupAt
  createdAt
  updatedAt
}
    `, {"fragmentName":"WikiDocumentFields"}) as unknown as TypedDocumentString<WikiDocumentFieldsFragment, unknown>;
export const WikiDocumentBackupListFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentBackupListFields on WikiDocumentBackup {
  id
  documentId
  title
  trigger
  description
  contentLength
  createdBy {
    id
    username
  }
  createdAt
}
    `, {"fragmentName":"WikiDocumentBackupListFields"}) as unknown as TypedDocumentString<WikiDocumentBackupListFieldsFragment, unknown>;
export const WikiDocumentBackupDetailFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentBackupDetailFields on WikiDocumentBackup {
  id
  documentId
  title
  kind
  content
  contentLength
  trigger
  description
  createdBy {
    id
    username
  }
  createdAt
}
    `, {"fragmentName":"WikiDocumentBackupDetailFields"}) as unknown as TypedDocumentString<WikiDocumentBackupDetailFieldsFragment, unknown>;
export const WikiDocumentVisitListFieldsFragmentDoc = new TypedDocumentString(`
    fragment WikiDocumentVisitListFields on WikiDocumentVisit {
  id
  visitedAt
  document {
    id
    title
    emoji
    icon
    color
    kind
    ancestors {
      id
      title
      emoji
      icon
      color
      kind
      isDeleted
    }
  }
}
    `, {"fragmentName":"WikiDocumentVisitListFields"}) as unknown as TypedDocumentString<WikiDocumentVisitListFieldsFragment, unknown>;
export const MyAgentActionsDocument = new TypedDocumentString(`
    query MyAgentActions($agentKeyId: ID, $operationId: ID, $writesOnly: Boolean, $outcomes: [AgentActionOutcome!], $first: Int, $after: String) {
  myAgentActions(
    agentKeyId: $agentKeyId
    operationId: $operationId
    writesOnly: $writesOnly
    outcomes: $outcomes
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...AgentActionFields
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
    fragment AgentActionFields on AgentAction {
  id
  agentKeyId
  agentName
  tool
  write
  outcome
  error
  arguments
  durationMs
  occurredAt
  operation {
    id
    name
  }
}`) as unknown as TypedDocumentString<MyAgentActionsQuery, MyAgentActionsQueryVariables>;
export const MyAgentActivitySummaryDocument = new TypedDocumentString(`
    query MyAgentActivitySummary {
  myAgentActivitySummary {
    agentKeyId
    agentName
    actions
    operations
    lastSeen
  }
}
    `) as unknown as TypedDocumentString<MyAgentActivitySummaryQuery, MyAgentActivitySummaryQueryVariables>;
export const MyAgentActionOccurredDocument = new TypedDocumentString(`
    subscription MyAgentActionOccurred {
  myAgentActionOccurred {
    agentKeyId
    agentName
    tool
    write
    outcome
    operationId
  }
}
    `) as unknown as TypedDocumentString<MyAgentActionOccurredSubscription, MyAgentActionOccurredSubscriptionVariables>;
export const AgentActivityDocument = new TypedDocumentString(`
    subscription AgentActivity($operationId: ID!) {
  agentActivity(operationId: $operationId) {
    operationId
    agentKeyId
    agentName
    agentLabel
    ownerUserId
    tool
    write
    outcome
    summary
  }
}
    `) as unknown as TypedDocumentString<AgentActivitySubscription, AgentActivitySubscriptionVariables>;
export const MyAgentKeysDocument = new TypedDocumentString(`
    query MyAgentKeys {
  myAgentKeys {
    ...AgentKeyFields
  }
}
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MyAgentKeysQuery, MyAgentKeysQueryVariables>;
export const CreateAgentKeyDocument = new TypedDocumentString(`
    mutation CreateAgentKey($input: CreateAgentKeyInput!) {
  createAgentKey(input: $input) {
    agentKey {
      ...AgentKeyFields
    }
    token
  }
}
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateAgentKeyMutation, CreateAgentKeyMutationVariables>;
export const RegenerateAgentKeyDocument = new TypedDocumentString(`
    mutation RegenerateAgentKey($id: ID!) {
  regenerateAgentKey(id: $id) {
    agentKey {
      ...AgentKeyFields
    }
    token
  }
}
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<RegenerateAgentKeyMutation, RegenerateAgentKeyMutationVariables>;
export const UpdateAgentKeyDocument = new TypedDocumentString(`
    mutation UpdateAgentKey($id: ID!, $input: UpdateAgentKeyInput!) {
  updateAgentKey(id: $id, input: $input) {
    ...AgentKeyFields
  }
}
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateAgentKeyMutation, UpdateAgentKeyMutationVariables>;
export const SetAgentKeyEnabledDocument = new TypedDocumentString(`
    mutation SetAgentKeyEnabled($id: ID!, $enabled: Boolean!) {
  setAgentKeyEnabled(id: $id, enabled: $enabled) {
    ...AgentKeyFields
  }
}
    fragment AgentKeyFields on AgentKey {
  id
  keyId
  name
  enabled
  maxRole
  allowWrites
  allowCommands
  approveCommands
  allowTunnels
  commands
  operationScopes {
    id
    name
  }
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SetAgentKeyEnabledMutation, SetAgentKeyEnabledMutationVariables>;
export const DeleteAgentKeyDocument = new TypedDocumentString(`
    mutation DeleteAgentKey($id: ID!) {
  deleteAgentKey(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteAgentKeyMutation, DeleteAgentKeyMutationVariables>;
export const AgentKeyOperationsDocument = new TypedDocumentString(`
    query AgentKeyOperations($search: String, $first: Int, $after: String) {
  operations(
    search: $search
    first: $first
    after: $after
    member: true
    sortBy: NAME
    sortDirection: ASC
  ) {
    edges {
      node {
        id
        name
        members {
          role
          user {
            id
          }
        }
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
    `) as unknown as TypedDocumentString<AgentKeyOperationsQuery, AgentKeyOperationsQueryVariables>;
export const MyApiKeyDocument = new TypedDocumentString(`
    query MyAPIKey {
  myAPIKey {
    ...APIKeyFields
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MyApiKeyQuery, MyApiKeyQueryVariables>;
export const CreateMyApiKeyDocument = new TypedDocumentString(`
    mutation CreateMyAPIKey($input: APIKeyInput) {
  createMyAPIKey(input: $input) {
    apiKey {
      ...APIKeyFields
    }
    token
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateMyApiKeyMutation, CreateMyApiKeyMutationVariables>;
export const RegenerateMyApiKeyDocument = new TypedDocumentString(`
    mutation RegenerateMyAPIKey($input: APIKeyInput) {
  regenerateMyAPIKey(input: $input) {
    apiKey {
      ...APIKeyFields
    }
    token
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<RegenerateMyApiKeyMutation, RegenerateMyApiKeyMutationVariables>;
export const SetMyApiKeyEnabledDocument = new TypedDocumentString(`
    mutation SetMyAPIKeyEnabled($enabled: Boolean!) {
  setMyAPIKeyEnabled(enabled: $enabled) {
    ...APIKeyFields
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SetMyApiKeyEnabledMutation, SetMyApiKeyEnabledMutationVariables>;
export const DeleteMyApiKeyDocument = new TypedDocumentString(`
    mutation DeleteMyAPIKey {
  deleteMyAPIKey
}
    `) as unknown as TypedDocumentString<DeleteMyApiKeyMutation, DeleteMyApiKeyMutationVariables>;
export const AdminSetApiKeyEnabledDocument = new TypedDocumentString(`
    mutation AdminSetAPIKeyEnabled($userId: ID!, $enabled: Boolean!) {
  adminSetAPIKeyEnabled(userId: $userId, enabled: $enabled) {
    ...APIKeyFields
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<AdminSetApiKeyEnabledMutation, AdminSetApiKeyEnabledMutationVariables>;
export const AdminDeleteApiKeyDocument = new TypedDocumentString(`
    mutation AdminDeleteAPIKey($userId: ID!) {
  adminDeleteAPIKey(userId: $userId)
}
    `) as unknown as TypedDocumentString<AdminDeleteApiKeyMutation, AdminDeleteApiKeyMutationVariables>;
export const FactoryKindsDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<FactoryKindsQuery, FactoryKindsQueryVariables>;
export const BuildFilesDocument = new TypedDocumentString(`
    query BuildFiles($operationId: ID!) {
  buildFiles(operationId: $operationId) {
    ...BuildFileFields
  }
}
    fragment BuildFileFields on BuildFile {
  id
  operationId
  name
  size
  sha256
  mediaType
  createdAt
}`) as unknown as TypedDocumentString<BuildFilesQuery, BuildFilesQueryVariables>;
export const BuildsDocument = new TypedDocumentString(`
    query Builds($operationId: ID!, $search: String, $states: [BuildState!], $moduleNames: [String!], $targets: [String!], $platforms: [String!], $kinds: [String!], $first: Int, $after: String) {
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
}`) as unknown as TypedDocumentString<BuildsQuery, BuildsQueryVariables>;
export const BuildCandidatesDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<BuildCandidatesQuery, BuildCandidatesQueryVariables>;
export const BuildDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<BuildQuery, BuildQueryVariables>;
export const BuildLogDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<BuildLogQuery, BuildLogQueryVariables>;
export const BuildRequestDocument = new TypedDocumentString(`
    query BuildRequest($id: ID!) {
  build(id: $id) {
    id
    request
    instance
    startedAt
  }
}
    `) as unknown as TypedDocumentString<BuildRequestQuery, BuildRequestQueryVariables>;
export const CreateBuildDocument = new TypedDocumentString(`
    mutation CreateBuild($operationId: ID!, $input: BuildInput!) {
  createBuild(operationId: $operationId, input: $input) {
    ...BuildFields
  }
}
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
}`) as unknown as TypedDocumentString<CreateBuildMutation, CreateBuildMutationVariables>;
export const CancelBuildDocument = new TypedDocumentString(`
    mutation CancelBuild($id: ID!) {
  cancelBuild(id: $id) {
    ...BuildFields
  }
}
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
}`) as unknown as TypedDocumentString<CancelBuildMutation, CancelBuildMutationVariables>;
export const DeleteBuildDocument = new TypedDocumentString(`
    mutation DeleteBuild($id: ID!) {
  deleteBuild(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteBuildMutation, DeleteBuildMutationVariables>;
export const DeleteBuildsDocument = new TypedDocumentString(`
    mutation DeleteBuilds($operationId: ID!, $ids: [ID!], $matching: BuildMatchInput) {
  deleteBuilds(operationId: $operationId, ids: $ids, matching: $matching)
}
    `) as unknown as TypedDocumentString<DeleteBuildsMutation, DeleteBuildsMutationVariables>;
export const UpdateBuildDescriptionDocument = new TypedDocumentString(`
    mutation UpdateBuildDescription($id: ID!, $description: String!) {
  updateBuildDescription(id: $id, description: $description) {
    ...BuildFields
  }
}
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
}`) as unknown as TypedDocumentString<UpdateBuildDescriptionMutation, UpdateBuildDescriptionMutationVariables>;
export const SetBuildAllowNewSessionsDocument = new TypedDocumentString(`
    mutation SetBuildAllowNewSessions($id: ID!, $allow: Boolean!) {
  setBuildAllowNewSessions(id: $id, allow: $allow) {
    ...BuildFields
  }
}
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
}`) as unknown as TypedDocumentString<SetBuildAllowNewSessionsMutation, SetBuildAllowNewSessionsMutationVariables>;
export const DeleteBuildArtifactDocument = new TypedDocumentString(`
    mutation DeleteBuildArtifact($id: ID!) {
  deleteBuildArtifact(id: $id) {
    ...BuildFields
  }
}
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
}`) as unknown as TypedDocumentString<DeleteBuildArtifactMutation, DeleteBuildArtifactMutationVariables>;
export const BuildChangedDocument = new TypedDocumentString(`
    subscription BuildChanged($operationId: ID!) {
  buildChanged(operationId: $operationId) {
    buildId
    operationId
    deleted
  }
}
    `) as unknown as TypedDocumentString<BuildChangedSubscription, BuildChangedSubscriptionVariables>;
export const BuildRecipesDocument = new TypedDocumentString(`
    query BuildRecipes($search: String) {
  buildRecipes(search: $search) {
    ...BuildRecipeFields
  }
}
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
}`) as unknown as TypedDocumentString<BuildRecipesQuery, BuildRecipesQueryVariables>;
export const BuildRecipeDocument = new TypedDocumentString(`
    query BuildRecipe($id: ID!) {
  buildRecipe(id: $id) {
    ...BuildRecipeFields
  }
}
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
}`) as unknown as TypedDocumentString<BuildRecipeQuery, BuildRecipeQueryVariables>;
export const CreateBuildRecipeDocument = new TypedDocumentString(`
    mutation CreateBuildRecipe($input: BuildRecipeInput!) {
  createBuildRecipe(input: $input) {
    ...BuildRecipeFields
  }
}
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
}`) as unknown as TypedDocumentString<CreateBuildRecipeMutation, CreateBuildRecipeMutationVariables>;
export const UpdateBuildRecipeDocument = new TypedDocumentString(`
    mutation UpdateBuildRecipe($id: ID!, $input: BuildRecipeInput!) {
  updateBuildRecipe(id: $id, input: $input) {
    ...BuildRecipeFields
  }
}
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
}`) as unknown as TypedDocumentString<UpdateBuildRecipeMutation, UpdateBuildRecipeMutationVariables>;
export const DeleteBuildRecipeDocument = new TypedDocumentString(`
    mutation DeleteBuildRecipe($id: ID!) {
  deleteBuildRecipe(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteBuildRecipeMutation, DeleteBuildRecipeMutationVariables>;
export const RunBuildRecipeDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<RunBuildRecipeMutation, RunBuildRecipeMutationVariables>;
export const ChannelKindsDocument = new TypedDocumentString(`
    query ChannelKinds {
  channelKinds {
    moduleName
    icon
    iconLight
    schema {
      version
      kinds {
        kind
        fields {
          ...ModuleFieldDefFields
        }
        summary
      }
    }
  }
}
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
}`) as unknown as TypedDocumentString<ChannelKindsQuery, ChannelKindsQueryVariables>;
export const ChannelEndpointsDocument = new TypedDocumentString(`
    query ChannelEndpoints($operationId: ID!, $search: String, $moduleNames: [String!], $kinds: [String!], $first: Int, $after: String) {
  channelEndpoints(
    operationId: $operationId
    search: $search
    moduleNames: $moduleNames
    kinds: $kinds
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...ChannelEndpointFields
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
    fragment ChannelEndpointFields on ChannelEndpoint {
  id
  operationId
  name
  slug
  description
  moduleName
  kind
  schemaVersion
  schemaChanged
  values
  problems {
    key
    message
  }
  revision
  updatedBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<ChannelEndpointsQuery, ChannelEndpointsQueryVariables>;
export const ChannelEndpointDocument = new TypedDocumentString(`
    query ChannelEndpoint($id: ID!) {
  channelEndpoint(id: $id) {
    ...ChannelEndpointFields
  }
}
    fragment ChannelEndpointFields on ChannelEndpoint {
  id
  operationId
  name
  slug
  description
  moduleName
  kind
  schemaVersion
  schemaChanged
  values
  problems {
    key
    message
  }
  revision
  updatedBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<ChannelEndpointQuery, ChannelEndpointQueryVariables>;
export const ChannelEndpointExportDocument = new TypedDocumentString(`
    query ChannelEndpointExport($id: ID!) {
  channelEndpointExport(id: $id)
}
    `) as unknown as TypedDocumentString<ChannelEndpointExportQuery, ChannelEndpointExportQueryVariables>;
export const CreateChannelEndpointDocument = new TypedDocumentString(`
    mutation CreateChannelEndpoint($operationId: ID!, $moduleName: String!, $input: ChannelEndpointInput!) {
  createChannelEndpoint(
    operationId: $operationId
    moduleName: $moduleName
    input: $input
  ) {
    ...ChannelEndpointFields
  }
}
    fragment ChannelEndpointFields on ChannelEndpoint {
  id
  operationId
  name
  slug
  description
  moduleName
  kind
  schemaVersion
  schemaChanged
  values
  problems {
    key
    message
  }
  revision
  updatedBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateChannelEndpointMutation, CreateChannelEndpointMutationVariables>;
export const UpdateChannelEndpointDocument = new TypedDocumentString(`
    mutation UpdateChannelEndpoint($id: ID!, $input: ChannelEndpointInput!, $expectedRevision: Int!) {
  updateChannelEndpoint(
    id: $id
    input: $input
    expectedRevision: $expectedRevision
  ) {
    ...ChannelEndpointFields
  }
}
    fragment ChannelEndpointFields on ChannelEndpoint {
  id
  operationId
  name
  slug
  description
  moduleName
  kind
  schemaVersion
  schemaChanged
  values
  problems {
    key
    message
  }
  revision
  updatedBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateChannelEndpointMutation, UpdateChannelEndpointMutationVariables>;
export const DeleteChannelEndpointDocument = new TypedDocumentString(`
    mutation DeleteChannelEndpoint($id: ID!) {
  deleteChannelEndpoint(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteChannelEndpointMutation, DeleteChannelEndpointMutationVariables>;
export const CredentialTypesDocument = new TypedDocumentString(`
    query CredentialTypes {
  credentialTypes {
    type
    label
    description
    fields {
      field
      label
      kind
      required
      hint
    }
  }
}
    `) as unknown as TypedDocumentString<CredentialTypesQuery, CredentialTypesQueryVariables>;
export const CredentialChipDocument = new TypedDocumentString(`
    query CredentialChip($id: ID!) {
  credential(id: $id) {
    ...CredentialChipFields
  }
}
    fragment CredentialChipFields on Credential {
  id
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  validity
  keys {
    name
    content
  }
  properties {
    name
    value
  }
}`) as unknown as TypedDocumentString<CredentialChipQuery, CredentialChipQueryVariables>;
export const CredentialDocument = new TypedDocumentString(`
    query Credential($id: ID!) {
  credential(id: $id) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CredentialQuery, CredentialQueryVariables>;
export const CredentialsDocument = new TypedDocumentString(`
    query Credentials($operationId: ID!, $search: String, $searchFields: [CredentialSearchField!], $type: CredentialType, $types: [CredentialType!], $tags: [String!], $validity: [CredentialValidity!], $sortBy: CredentialSortField, $sortDirection: SortDirection, $first: Int, $after: String) {
  credentials(
    operationId: $operationId
    search: $search
    searchFields: $searchFields
    type: $type
    types: $types
    tags: $tags
    validity: $validity
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...CredentialFields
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
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CredentialsQuery, CredentialsQueryVariables>;
export const CredentialUsageDocument = new TypedDocumentString(`
    query CredentialUsage($id: ID!) {
  credential(id: $id) {
    id
    usage {
      targets {
        id
        name
        moduleName
        kind
        buildId
        accept
        login {
          accepted
          at
        }
      }
      endpoints {
        id
        name
        moduleName
        kind
        accept
      }
      builds
      tasks
    }
  }
}
    `) as unknown as TypedDocumentString<CredentialUsageQuery, CredentialUsageQueryVariables>;
export const CredentialTagsDocument = new TypedDocumentString(`
    query CredentialTags($operationId: ID!) {
  credentialTags(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<CredentialTagsQuery, CredentialTagsQueryVariables>;
export const CredentialSourceHashesDocument = new TypedDocumentString(`
    query CredentialSourceHashes($id: ID!) {
  credential(id: $id) {
    id
    sourceHashes {
      id
      value
      status
    }
  }
}
    `) as unknown as TypedDocumentString<CredentialSourceHashesQuery, CredentialSourceHashesQueryVariables>;
export const CredentialBacklinksDocument = new TypedDocumentString(`
    query CredentialBacklinks($credentialId: ID!) {
  wikiDocumentsReferencingCredential(credentialId: $credentialId) {
    ...WikiDocumentBacklinkFields
  }
}
    fragment WikiDocumentBacklinkFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  updatedAt
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
}`) as unknown as TypedDocumentString<CredentialBacklinksQuery, CredentialBacklinksQueryVariables>;
export const MyCredentialsDocument = new TypedDocumentString(`
    query MyCredentials($operationIds: [ID!], $search: String, $searchFields: [CredentialSearchField!], $type: CredentialType, $types: [CredentialType!], $tags: [String!], $validity: [CredentialValidity!], $sortBy: CredentialSortField, $sortDirection: SortDirection, $first: Int, $after: String) {
  myCredentials(
    operationIds: $operationIds
    search: $search
    searchFields: $searchFields
    type: $type
    types: $types
    tags: $tags
    validity: $validity
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...CredentialFieldsWithOperation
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
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}
fragment CredentialFieldsWithOperation on Credential {
  ...CredentialFields
  operation {
    id
    name
  }
}`) as unknown as TypedDocumentString<MyCredentialsQuery, MyCredentialsQueryVariables>;
export const MyCredentialTagsDocument = new TypedDocumentString(`
    query MyCredentialTags($operationIds: [ID!]) {
  myCredentialTags(operationIds: $operationIds)
}
    `) as unknown as TypedDocumentString<MyCredentialTagsQuery, MyCredentialTagsQueryVariables>;
export const CreateCredentialDocument = new TypedDocumentString(`
    mutation CreateCredential($operationId: ID!, $input: CreateCredentialInput!) {
  createCredential(operationId: $operationId, input: $input) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateCredentialMutation, CreateCredentialMutationVariables>;
export const UpdateCredentialDocument = new TypedDocumentString(`
    mutation UpdateCredential($id: ID!, $input: UpdateCredentialInput!) {
  updateCredential(id: $id, input: $input) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateCredentialMutation, UpdateCredentialMutationVariables>;
export const DeleteCredentialDocument = new TypedDocumentString(`
    mutation DeleteCredential($id: ID!) {
  deleteCredential(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteCredentialMutation, DeleteCredentialMutationVariables>;
export const AddCredentialCommentDocument = new TypedDocumentString(`
    mutation AddCredentialComment($credentialId: ID!, $text: String!) {
  addCredentialComment(credentialId: $credentialId, text: $text) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<AddCredentialCommentMutation, AddCredentialCommentMutationVariables>;
export const UpdateCredentialCommentDocument = new TypedDocumentString(`
    mutation UpdateCredentialComment($credentialId: ID!, $commentId: ID!, $text: String!) {
  updateCredentialComment(
    credentialId: $credentialId
    commentId: $commentId
    text: $text
  ) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateCredentialCommentMutation, UpdateCredentialCommentMutationVariables>;
export const DeleteCredentialCommentDocument = new TypedDocumentString(`
    mutation DeleteCredentialComment($credentialId: ID!, $commentId: ID!) {
  deleteCredentialComment(credentialId: $credentialId, commentId: $commentId) {
    ...CredentialFields
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<DeleteCredentialCommentMutation, DeleteCredentialCommentMutationVariables>;
export const CredentialChangedDocument = new TypedDocumentString(`
    subscription CredentialChanged($operationId: ID!) {
  credentialChanged(operationId: $operationId) {
    action
    credentialId
    operationId
    credential {
      ...CredentialFields
    }
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CredentialChangedSubscription, CredentialChangedSubscriptionVariables>;
export const MyCredentialChangedDocument = new TypedDocumentString(`
    subscription MyCredentialChanged($operationIds: [ID!]) {
  myCredentialChanged(operationIds: $operationIds) {
    action
    credentialId
    operationId
    credential {
      ...CredentialFieldsWithOperation
    }
  }
}
    fragment CredentialCommentFields on CredentialComment {
  id
  text
  createdAt
  updatedAt
  author {
    id
    username
  }
}
fragment CredentialFields on Credential {
  id
  rev
  operationId
  name
  type
  legacyType
  username
  realm
  password
  key
  passphrase
  certificate
  privateKey
  ticket
  service
  expiresAt
  hash
  hex
  algorithm
  keys {
    name
    content
  }
  properties {
    name
    value
  }
  validity
  tags
  comments {
    ...CredentialCommentFields
  }
  viewerCanModerateComments
  createdBy {
    id
    username
  }
  backlinkCount
  createdAt
  updatedAt
}
fragment CredentialFieldsWithOperation on Credential {
  ...CredentialFields
  operation {
    id
    name
  }
}`) as unknown as TypedDocumentString<MyCredentialChangedSubscription, MyCredentialChangedSubscriptionVariables>;
export const FileBrowserDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<FileBrowserQuery, FileBrowserQueryVariables>;
export const SetFileBrowserShareCredentialDocument = new TypedDocumentString(`
    mutation SetFileBrowserShareCredential($sessionId: ID!, $path: String!, $credentialId: ID) {
  setFileBrowserShareCredential(
    sessionId: $sessionId
    path: $path
    credentialId: $credentialId
  ) {
    path
    credentialId
    credentialName
  }
}
    `) as unknown as TypedDocumentString<SetFileBrowserShareCredentialMutation, SetFileBrowserShareCredentialMutationVariables>;
export const DeleteFileBrowserTreeDocument = new TypedDocumentString(`
    mutation DeleteFileBrowserTree($sessionId: ID!, $path: String!, $reason: String!) {
  deleteFileBrowserTree(sessionId: $sessionId, path: $path, reason: $reason) {
    deletedEntries
    deletedFiles
  }
}
    `) as unknown as TypedDocumentString<DeleteFileBrowserTreeMutation, DeleteFileBrowserTreeMutationVariables>;
export const FileBrowserEntriesDocument = new TypedDocumentString(`
    query FileBrowserEntries($sessionId: ID!, $path: String, $after: String, $first: Int, $search: String, $sortBy: String, $sortDirection: SortDirection, $showDeleted: Boolean, $foldersOnly: Boolean) {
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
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
}`) as unknown as TypedDocumentString<FileBrowserEntriesQuery, FileBrowserEntriesQueryVariables>;
export const FileBrowserSearchDocument = new TypedDocumentString(`
    query FileBrowserSearch($sessionId: ID!, $query: String!, $host: String, $after: String, $first: Int, $showDeleted: Boolean) {
  fileBrowserSearch(
    sessionId: $sessionId
    query: $query
    host: $host
    after: $after
    first: $first
    showDeleted: $showDeleted
  ) {
    entries: nodes {
      ...FsEntryFields
    }
    pageInfo {
      endCursor
    }
  }
}
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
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
}`) as unknown as TypedDocumentString<FileBrowserSearchQuery, FileBrowserSearchQueryVariables>;
export const FileBrowserChangedDocument = new TypedDocumentString(`
    subscription FileBrowserChanged($sessionId: ID!) {
  fileBrowserChanged(sessionId: $sessionId) {
    folder
  }
}
    `) as unknown as TypedDocumentString<FileBrowserChangedSubscription, FileBrowserChangedSubscriptionVariables>;
export const MinionTaskDocument = new TypedDocumentString(`
    query MinionTask($id: ID!) {
  minionTask(id: $id) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<MinionTaskQuery, MinionTaskQueryVariables>;
export const PublishOperatorFocusDocument = new TypedDocumentString(`
    mutation PublishOperatorFocus($input: OperatorFocusInput!) {
  publishOperatorFocus(input: $input)
}
    `) as unknown as TypedDocumentString<PublishOperatorFocusMutation, PublishOperatorFocusMutationVariables>;
export const MyOperatorFocusDocument = new TypedDocumentString(`
    query MyOperatorFocus {
  myOperatorFocus {
    route
    operationId
    wikiOperationId
    wikiDocumentId
    machineId
    credentialId
    hashId
    taskId
    findingsTab
    topologyLens
    topologyFocusedNodeId
    topologyFocusedEdgeId
    searchSummary
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<MyOperatorFocusQuery, MyOperatorFocusQueryVariables>;
export const HashChipDocument = new TypedDocumentString(`
    query HashChip($id: ID!) {
  hash(id: $id) {
    ...HashChipFields
  }
}
    fragment HashChipFields on Hash {
  id
  operationId
  value
  status
  credentialId
}`) as unknown as TypedDocumentString<HashChipQuery, HashChipQueryVariables>;
export const HashDocument = new TypedDocumentString(`
    query Hash($id: ID!) {
  hash(id: $id) {
    ...HashFieldsWithCredential
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}
fragment HashFieldsWithCredential on Hash {
  ...HashFields
  credential {
    id
    name
    type
    username
  }
}`) as unknown as TypedDocumentString<HashQuery, HashQueryVariables>;
export const HashesDocument = new TypedDocumentString(`
    query Hashes($operationId: ID!, $search: String, $statuses: [HashStatus!], $tags: [String!], $hasCredential: Boolean, $first: Int, $after: String) {
  hashes(
    operationId: $operationId
    search: $search
    statuses: $statuses
    tags: $tags
    hasCredential: $hasCredential
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...HashFields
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
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<HashesQuery, HashesQueryVariables>;
export const HashTagsDocument = new TypedDocumentString(`
    query HashTags($operationId: ID!) {
  hashTags(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<HashTagsQuery, HashTagsQueryVariables>;
export const HashBacklinksDocument = new TypedDocumentString(`
    query HashBacklinks($hashId: ID!) {
  wikiDocumentsReferencingHash(hashId: $hashId) {
    ...WikiDocumentBacklinkFields
  }
}
    fragment WikiDocumentBacklinkFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  updatedAt
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
}`) as unknown as TypedDocumentString<HashBacklinksQuery, HashBacklinksQueryVariables>;
export const MyHashesDocument = new TypedDocumentString(`
    query MyHashes($operationIds: [ID!], $search: String, $statuses: [HashStatus!], $tags: [String!], $hasCredential: Boolean, $first: Int, $after: String) {
  myHashes(
    operationIds: $operationIds
    search: $search
    statuses: $statuses
    tags: $tags
    hasCredential: $hasCredential
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...HashFieldsWithOperation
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
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}
fragment HashFieldsWithOperation on Hash {
  ...HashFields
  operation {
    id
    name
  }
}`) as unknown as TypedDocumentString<MyHashesQuery, MyHashesQueryVariables>;
export const MyHashTagsDocument = new TypedDocumentString(`
    query MyHashTags($operationIds: [ID!]) {
  myHashTags(operationIds: $operationIds)
}
    `) as unknown as TypedDocumentString<MyHashTagsQuery, MyHashTagsQueryVariables>;
export const CreateHashDocument = new TypedDocumentString(`
    mutation CreateHash($operationId: ID!, $input: CreateHashInput!) {
  createHash(operationId: $operationId, input: $input) {
    ...HashFields
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateHashMutation, CreateHashMutationVariables>;
export const UpdateHashDocument = new TypedDocumentString(`
    mutation UpdateHash($id: ID!, $input: UpdateHashInput!) {
  updateHash(id: $id, input: $input) {
    ...HashFields
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateHashMutation, UpdateHashMutationVariables>;
export const DeleteHashDocument = new TypedDocumentString(`
    mutation DeleteHash($id: ID!) {
  deleteHash(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteHashMutation, DeleteHashMutationVariables>;
export const BulkImportHashesDocument = new TypedDocumentString(`
    mutation BulkImportHashes($operationId: ID!, $input: BulkImportHashesInput!) {
  bulkImportHashes(operationId: $operationId, input: $input) {
    added
    skipped
    hashes {
      ...HashFields
    }
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<BulkImportHashesMutation, BulkImportHashesMutationVariables>;
export const MarkHashCrackedDocument = new TypedDocumentString(`
    mutation MarkHashCracked($id: ID!, $input: MarkHashCrackedInput!) {
  markHashCracked(id: $id, input: $input) {
    ...HashFieldsWithCredential
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}
fragment HashFieldsWithCredential on Hash {
  ...HashFields
  credential {
    id
    name
    type
    username
  }
}`) as unknown as TypedDocumentString<MarkHashCrackedMutation, MarkHashCrackedMutationVariables>;
export const HashChangedDocument = new TypedDocumentString(`
    subscription HashChanged($operationId: ID!) {
  hashChanged(operationId: $operationId) {
    action
    hashId
    operationId
    hash {
      ...HashFields
    }
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<HashChangedSubscription, HashChangedSubscriptionVariables>;
export const MyHashChangedDocument = new TypedDocumentString(`
    subscription MyHashChanged($operationIds: [ID!]) {
  myHashChanged(operationIds: $operationIds) {
    action
    hashId
    operationId
    hash {
      ...HashFieldsWithOperation
    }
  }
}
    fragment HashFields on Hash {
  id
  rev
  operationId
  value
  status
  comment
  tags
  credentialId
  createdBy {
    id
    username
  }
  createdAt
  updatedAt
}
fragment HashFieldsWithOperation on Hash {
  ...HashFields
  operation {
    id
    name
  }
}`) as unknown as TypedDocumentString<MyHashChangedSubscription, MyHashChangedSubscriptionVariables>;
export const MachinesDocument = new TypedDocumentString(`
    query Machines($operationId: ID!, $search: String, $sortBy: MachineSortField, $sortDirection: SortDirection, $first: Int, $after: String) {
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
}`) as unknown as TypedDocumentString<MachinesQuery, MachinesQueryVariables>;
export const MachineDocument = new TypedDocumentString(`
    query Machine($id: ID!) {
  machine(id: $id) {
    ...MachineFields
  }
}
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
}`) as unknown as TypedDocumentString<MachineQuery, MachineQueryVariables>;
export const SessionMachineDocument = new TypedDocumentString(`
    query SessionMachine($sessionId: ID!) {
  sessionMachine(sessionId: $sessionId) {
    ...MachineFields
  }
}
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
}`) as unknown as TypedDocumentString<SessionMachineQuery, SessionMachineQueryVariables>;
export const MachineSessionsDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<MachineSessionsQuery, MachineSessionsQueryVariables>;
export const CreateMachineDocument = new TypedDocumentString(`
    mutation CreateMachine($operationId: ID!, $input: CreateMachineInput!) {
  createMachine(operationId: $operationId, input: $input) {
    ...MachineFields
  }
}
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
}`) as unknown as TypedDocumentString<CreateMachineMutation, CreateMachineMutationVariables>;
export const UpdateMachineDocument = new TypedDocumentString(`
    mutation UpdateMachine($id: ID!, $input: UpdateMachineInput!) {
  updateMachine(id: $id, input: $input) {
    ...MachineFields
  }
}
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
}`) as unknown as TypedDocumentString<UpdateMachineMutation, UpdateMachineMutationVariables>;
export const DeleteMachineDocument = new TypedDocumentString(`
    mutation DeleteMachine($id: ID!) {
  deleteMachine(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteMachineMutation, DeleteMachineMutationVariables>;
export const MachineChangedDocument = new TypedDocumentString(`
    subscription MachineChanged($operationId: ID!) {
  machineChanged(operationId: $operationId) {
    action
    machineId
    machine {
      ...MachineFields
    }
  }
}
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
}`) as unknown as TypedDocumentString<MachineChangedSubscription, MachineChangedSubscriptionVariables>;
export const ParseMachineImportDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<ParseMachineImportQuery, ParseMachineImportQueryVariables>;
export const MinionListenersDocument = new TypedDocumentString(`
    query MinionListeners($operationId: ID, $search: String, $first: Int, $after: String) {
  minionListeners(
    operationId: $operationId
    search: $search
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...MinionListenerFields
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
    fragment MinionListenerFields on MinionListener {
  id
  operationId
  operationName
  bind
  listen
  bound
  udp
  front
  to
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<MinionListenersQuery, MinionListenersQueryVariables>;
export const MinionListenerChangedDocument = new TypedDocumentString(`
    subscription MinionListenerChanged($operationId: ID) {
  minionListenerChanged(operationId: $operationId) {
    action
    id
    operationId
    listener {
      ...MinionListenerFields
    }
  }
}
    fragment MinionListenerFields on MinionListener {
  id
  operationId
  operationName
  bind
  listen
  bound
  udp
  front
  to
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<MinionListenerChangedSubscription, MinionListenerChangedSubscriptionVariables>;
export const MinionFeedbackDocument = new TypedDocumentString(`
    query MinionFeedback($sessionId: ID!, $level: MinionFeedbackLevel, $search: String, $after: String, $first: Int) {
  minionFeedback(
    sessionId: $sessionId
    level: $level
    search: $search
    after: $after
    first: $first
  ) {
    entries: nodes {
      ...MinionFeedbackFields
    }
    pageInfo {
      endCursor
    }
  }
}
    fragment MinionFeedbackFields on MinionFeedback {
  id
  level
  msg
  code
  taskId
  at
  count
  receivedAt
  unread
  ignored
  fromCore
}`) as unknown as TypedDocumentString<MinionFeedbackQuery, MinionFeedbackQueryVariables>;
export const MinionIdentitiesDocument = new TypedDocumentString(`
    query MinionIdentities($sessionId: ID!, $after: String, $first: Int) {
  minionIdentities(sessionId: $sessionId, after: $after, first: $first) {
    entries: nodes {
      id
      at
      scope
      user
      domain
      integrity
      how
      credentialId
      taskId
    }
    pageInfo {
      endCursor
    }
  }
}
    `) as unknown as TypedDocumentString<MinionIdentitiesQuery, MinionIdentitiesQueryVariables>;
export const MinionSessionTimelineDocument = new TypedDocumentString(`
    query MinionSessionTimeline($sessionId: ID!, $from: DateTime, $to: DateTime) {
  minionSessionTimeline(sessionId: $sessionId, from: $from, to: $to) {
    sessionId
    sessionCreatedAt
    sessionClosedAt
    serverNow
    spans {
      id
      lane
      kind
      point
      startedAt
      endedAt
      taskId
      intervalMs
      jitter
      pid
      host
      buildId
      reason
      connPlace
      fromPlace
      channel
      connKind
      via {
        sessionId
        number
        taskId
      }
      command
      port
      bind
      bound
      target
      routes
      udp
      tls
      openedByName
      streams
      up
      down
      serves
      downstream {
        sessionId
        number
      }
    }
  }
}
    `) as unknown as TypedDocumentString<MinionSessionTimelineQuery, MinionSessionTimelineQueryVariables>;
export const MarkMinionFeedbackReadDocument = new TypedDocumentString(`
    mutation MarkMinionFeedbackRead($id: ID!) {
  markMinionFeedbackRead(id: $id) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<MarkMinionFeedbackReadMutation, MarkMinionFeedbackReadMutationVariables>;
export const MinionFeedbackIgnoresDocument = new TypedDocumentString(`
    query MinionFeedbackIgnores($id: ID!) {
  minionSession(id: $id) {
    id
    feedbackIgnores {
      id
      code
      msg
      by
      byName
      at
    }
  }
}
    `) as unknown as TypedDocumentString<MinionFeedbackIgnoresQuery, MinionFeedbackIgnoresQueryVariables>;
export const SetMinionFeedbackIgnoredDocument = new TypedDocumentString(`
    mutation SetMinionFeedbackIgnored($id: ID!, $ignored: Boolean!) {
  setMinionFeedbackIgnored(id: $id, ignored: $ignored) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionFeedbackIgnoredMutation, SetMinionFeedbackIgnoredMutationVariables>;
export const RemoveMinionFeedbackIgnoreDocument = new TypedDocumentString(`
    mutation RemoveMinionFeedbackIgnore($sessionId: ID!, $ruleId: ID!) {
  removeMinionFeedbackIgnore(sessionId: $sessionId, ruleId: $ruleId) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<RemoveMinionFeedbackIgnoreMutation, RemoveMinionFeedbackIgnoreMutationVariables>;
export const MinionSessionsDocument = new TypedDocumentString(`
    query MinionSessions($operationId: ID!, $archived: Boolean, $folderId: ID, $search: String, $filters: [MinionSessionFilterInput!], $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {
  minionSessions(
    operationId: $operationId
    archived: $archived
    folderId: $folderId
    search: $search
    filters: $filters
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...MinionSessionFields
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
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<MinionSessionsQuery, MinionSessionsQueryVariables>;
export const MinionSessionChangedDocument = new TypedDocumentString(`
    subscription MinionSessionChanged($operationId: ID!) {
  minionSessionChanged(operationId: $operationId) {
    action
    sessionId
    operationId
    session {
      ...MinionSessionFields
    }
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<MinionSessionChangedSubscription, MinionSessionChangedSubscriptionVariables>;
export const MinionSessionValuesDocument = new TypedDocumentString(`
    query MinionSessionValues($operationId: ID!, $column: String!) {
  minionSessionValues(operationId: $operationId, column: $column)
}
    `) as unknown as TypedDocumentString<MinionSessionValuesQuery, MinionSessionValuesQueryVariables>;
export const MinionSessionsLayoutDocument = new TypedDocumentString(`
    query MinionSessionsLayout {
  minionSessionsLayout {
    ...MinionSessionsLayoutFields
  }
}
    fragment MinionSessionsLayoutFields on MinionSessionsLayout {
  columns
  sort {
    column
    direction
  }
  filters {
    column
    op
    text
    values
    min
    max
    seconds
    from
    to
  }
  split
  consoleSplit
  filesSplit
  paneTextSize
  promptFx
  widths {
    column
    px
  }
  paneParked
  folders {
    operationId
    folderId
  }
}`) as unknown as TypedDocumentString<MinionSessionsLayoutQuery, MinionSessionsLayoutQueryVariables>;
export const SetMinionSessionsLayoutDocument = new TypedDocumentString(`
    mutation SetMinionSessionsLayout($layout: MinionSessionsLayoutInput) {
  setMinionSessionsLayout(layout: $layout) {
    ...MinionSessionsLayoutFields
  }
}
    fragment MinionSessionsLayoutFields on MinionSessionsLayout {
  columns
  sort {
    column
    direction
  }
  filters {
    column
    op
    text
    values
    min
    max
    seconds
    from
    to
  }
  split
  consoleSplit
  filesSplit
  paneTextSize
  promptFx
  widths {
    column
    px
  }
  paneParked
  folders {
    operationId
    folderId
  }
}`) as unknown as TypedDocumentString<SetMinionSessionsLayoutMutation, SetMinionSessionsLayoutMutationVariables>;
export const SetMinionSessionAddressDocument = new TypedDocumentString(`
    mutation SetMinionSessionAddress($id: ID!, $address: String) {
  setMinionSessionAddress(id: $id, address: $address) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionAddressMutation, SetMinionSessionAddressMutationVariables>;
export const SetMinionSessionOutputEncodingDocument = new TypedDocumentString(`
    mutation SetMinionSessionOutputEncoding($id: ID!, $encoding: String) {
  setMinionSessionOutputEncoding(id: $id, encoding: $encoding) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionOutputEncodingMutation, SetMinionSessionOutputEncodingMutationVariables>;
export const SetMinionSessionMaxTasksDocument = new TypedDocumentString(`
    mutation SetMinionSessionMaxTasks($id: ID!, $max: Int!) {
  setMinionSessionMaxTasks(id: $id, max: $max) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionMaxTasksMutation, SetMinionSessionMaxTasksMutationVariables>;
export const MinionSessionRunningTasksDocument = new TypedDocumentString(`
    query MinionSessionRunningTasks($id: ID!) {
  minionSession(id: $id) {
    id
    runningTasks
    runningTunnels
  }
}
    `) as unknown as TypedDocumentString<MinionSessionRunningTasksQuery, MinionSessionRunningTasksQueryVariables>;
export const MinionSessionDocument = new TypedDocumentString(`
    query MinionSession($id: ID!) {
  minionSession(id: $id) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<MinionSessionQuery, MinionSessionQueryVariables>;
export const MinionSessionConnectionsDocument = new TypedDocumentString(`
    query MinionSessionConnections($id: ID!) {
  minionSession(id: $id) {
    id
    connections {
      place
      moduleName
      kind
      params
      values
    }
  }
}
    `) as unknown as TypedDocumentString<MinionSessionConnectionsQuery, MinionSessionConnectionsQueryVariables>;
export const SetMinionSessionArchivedDocument = new TypedDocumentString(`
    mutation SetMinionSessionArchived($id: ID!, $archived: Boolean!) {
  setMinionSessionArchived(id: $id, archived: $archived) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionArchivedMutation, SetMinionSessionArchivedMutationVariables>;
export const SetMinionSessionsArchivedDocument = new TypedDocumentString(`
    mutation SetMinionSessionsArchived($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $archived: Boolean!) {
  setMinionSessionsArchived(
    operationId: $operationId
    ids: $ids
    matching: $matching
    archived: $archived
  )
}
    `) as unknown as TypedDocumentString<SetMinionSessionsArchivedMutation, SetMinionSessionsArchivedMutationVariables>;
export const SetMinionSessionDescriptionDocument = new TypedDocumentString(`
    mutation SetMinionSessionDescription($id: ID!, $description: String!) {
  setMinionSessionDescription(id: $id, description: $description) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionDescriptionMutation, SetMinionSessionDescriptionMutationVariables>;
export const SetMinionSessionMarkDocument = new TypedDocumentString(`
    mutation SetMinionSessionMark($id: ID!, $mark: MinionSessionMarkInput) {
  setMinionSessionMark(id: $id, mark: $mark) {
    ...MinionSessionFields
  }
}
    fragment MinionSessionFields on MinionSession {
  id
  rev
  state
  archived
  folderId
  mark {
    color
    icon
    emoji
  }
  number
  operationId
  buildId
  buildDescription
  description
  moduleName
  target
  platform
  commandLoader
  commandsChangedAt
  staged
  pid
  os
  arch
  host
  user
  domain
  proc
  machineId
  integrity
  acting {
    user
    domain
    integrity
    how
    credentialId
    taskId
    since
  }
  addrs
  address
  addressPicked
  outputEncoding
  sleepInterval
  sleepJitter
  lateAt
  lostAt
  persisted
  restartCount
  restarts {
    at
    pid
    host
    buildId
  }
  peerAddress
  peers {
    address
    firstSeen
    lastSeen
    count
  }
  via {
    sessionId
    number
    taskId
  }
  viaSince
  version
  roundtripTime
  x
  createdAt
  lastSeenAt
  connected
  codecDownSince
  conn
  connKind
  connCount
  connectionsChangedAt
  connChanges {
    at
    from
    to
    reason
  }
  maxTasks
  maxTasksSettable
  maxTasksPending
  maxTasksNotTaken
  feedbackErrors
  feedbackWarnings
  feedbackInfos
  awaitingApproval
  feedbackAt
  feedbackReadAt
  feedbackIgnoresAt
}`) as unknown as TypedDocumentString<SetMinionSessionMarkMutation, SetMinionSessionMarkMutationVariables>;
export const SetMinionSessionsMarkDocument = new TypedDocumentString(`
    mutation SetMinionSessionsMark($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $mark: MinionSessionMarkInput) {
  setMinionSessionsMark(
    operationId: $operationId
    ids: $ids
    matching: $matching
    mark: $mark
  )
}
    `) as unknown as TypedDocumentString<SetMinionSessionsMarkMutation, SetMinionSessionsMarkMutationVariables>;
export const MinionSessionFoldersDocument = new TypedDocumentString(`
    query MinionSessionFolders($operationId: ID!) {
  minionSessionFolders(operationId: $operationId) {
    ...MinionSessionFolderFields
  }
}
    fragment MinionSessionFolderFields on MinionSessionFolder {
  id
  operationId
  name
  icon
  emoji
  color
  order
  sessions
}`) as unknown as TypedDocumentString<MinionSessionFoldersQuery, MinionSessionFoldersQueryVariables>;
export const CreateMinionSessionFolderDocument = new TypedDocumentString(`
    mutation CreateMinionSessionFolder($operationId: ID!, $input: MinionSessionFolderInput!) {
  createMinionSessionFolder(operationId: $operationId, input: $input) {
    ...MinionSessionFolderFields
  }
}
    fragment MinionSessionFolderFields on MinionSessionFolder {
  id
  operationId
  name
  icon
  emoji
  color
  order
  sessions
}`) as unknown as TypedDocumentString<CreateMinionSessionFolderMutation, CreateMinionSessionFolderMutationVariables>;
export const UpdateMinionSessionFolderDocument = new TypedDocumentString(`
    mutation UpdateMinionSessionFolder($id: ID!, $input: MinionSessionFolderInput!) {
  updateMinionSessionFolder(id: $id, input: $input) {
    ...MinionSessionFolderFields
  }
}
    fragment MinionSessionFolderFields on MinionSessionFolder {
  id
  operationId
  name
  icon
  emoji
  color
  order
  sessions
}`) as unknown as TypedDocumentString<UpdateMinionSessionFolderMutation, UpdateMinionSessionFolderMutationVariables>;
export const MoveMinionSessionFolderDocument = new TypedDocumentString(`
    mutation MoveMinionSessionFolder($id: ID!, $before: ID) {
  moveMinionSessionFolder(id: $id, before: $before) {
    ...MinionSessionFolderFields
  }
}
    fragment MinionSessionFolderFields on MinionSessionFolder {
  id
  operationId
  name
  icon
  emoji
  color
  order
  sessions
}`) as unknown as TypedDocumentString<MoveMinionSessionFolderMutation, MoveMinionSessionFolderMutationVariables>;
export const DeleteMinionSessionFolderDocument = new TypedDocumentString(`
    mutation DeleteMinionSessionFolder($id: ID!) {
  deleteMinionSessionFolder(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteMinionSessionFolderMutation, DeleteMinionSessionFolderMutationVariables>;
export const SetMinionSessionsFolderDocument = new TypedDocumentString(`
    mutation SetMinionSessionsFolder($operationId: ID!, $ids: [ID!], $matching: MinionSessionMatchInput, $folderId: ID) {
  setMinionSessionsFolder(
    operationId: $operationId
    ids: $ids
    matching: $matching
    folderId: $folderId
  )
}
    `) as unknown as TypedDocumentString<SetMinionSessionsFolderMutation, SetMinionSessionsFolderMutationVariables>;
export const MinionSessionCountDocument = new TypedDocumentString(`
    query MinionSessionCount($operationId: ID!) {
  minionSessionCount(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<MinionSessionCountQuery, MinionSessionCountQueryVariables>;
export const MinionTargetsDocument = new TypedDocumentString(`
    query MinionTargets($operationId: ID!, $search: String, $buildId: ID, $states: [String!], $first: Int, $after: String) {
  minionTargets(
    operationId: $operationId
    search: $search
    buildId: $buildId
    states: $states
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...MinionTargetFields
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
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MinionTargetsQuery, MinionTargetsQueryVariables>;
export const BuildBindConnectionsDocument = new TypedDocumentString(`
    query BuildBindConnections($id: ID!) {
  build(id: $id) {
    id
    bindConnections {
      place
      name
      moduleName
      kind
      version
      delegatedOnly
      agentless
      problem
      fields {
        ...ModuleFieldDefFields
      }
    }
  }
}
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
}`) as unknown as TypedDocumentString<BuildBindConnectionsQuery, BuildBindConnectionsQueryVariables>;
export const AddMinionTargetDocument = new TypedDocumentString(`
    mutation AddMinionTarget($buildId: ID!, $conn: Int!, $input: MinionTargetInput!, $sessionId: ID) {
  addMinionTarget(
    buildId: $buildId
    conn: $conn
    input: $input
    sessionId: $sessionId
  ) {
    ...MinionTargetFields
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<AddMinionTargetMutation, AddMinionTargetMutationVariables>;
export const UpdateMinionTargetDocument = new TypedDocumentString(`
    mutation UpdateMinionTarget($id: ID!, $input: MinionTargetInput!) {
  updateMinionTarget(id: $id, input: $input) {
    ...MinionTargetFields
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateMinionTargetMutation, UpdateMinionTargetMutationVariables>;
export const CheckMinionTargetDocument = new TypedDocumentString(`
    mutation CheckMinionTarget($id: ID!) {
  checkMinionTarget(id: $id) {
    ...MinionTargetFields
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CheckMinionTargetMutation, CheckMinionTargetMutationVariables>;
export const ConnectMinionTargetDocument = new TypedDocumentString(`
    mutation ConnectMinionTarget($id: ID!) {
  connectMinionTarget(id: $id) {
    ...MinionTargetFields
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<ConnectMinionTargetMutation, ConnectMinionTargetMutationVariables>;
export const DisconnectMinionTargetDocument = new TypedDocumentString(`
    mutation DisconnectMinionTarget($id: ID!) {
  disconnectMinionTarget(id: $id) {
    ...MinionTargetFields
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<DisconnectMinionTargetMutation, DisconnectMinionTargetMutationVariables>;
export const RemoveMinionTargetDocument = new TypedDocumentString(`
    mutation RemoveMinionTarget($id: ID!) {
  removeMinionTarget(id: $id)
}
    `) as unknown as TypedDocumentString<RemoveMinionTargetMutation, RemoveMinionTargetMutationVariables>;
export const MinionTargetChangedDocument = new TypedDocumentString(`
    subscription MinionTargetChanged($operationId: ID!) {
  minionTargetChanged(operationId: $operationId) {
    action
    targetId
    operationId
  }
}
    `) as unknown as TypedDocumentString<MinionTargetChangedSubscription, MinionTargetChangedSubscriptionVariables>;
export const DelegateSessionsDocument = new TypedDocumentString(`
    query DelegateSessions($operationId: ID!, $delegatesFor: MinionDelegatesForInput!, $search: String, $first: Int, $after: String) {
  minionSessions(
    operationId: $operationId
    delegatesFor: $delegatesFor
    search: $search
    first: $first
    after: $after
  ) {
    edges {
      node {
        id
        number
        host
        user
        moduleName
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
    `) as unknown as TypedDocumentString<DelegateSessionsQuery, DelegateSessionsQueryVariables>;
export const MinionSessionTargetDocument = new TypedDocumentString(`
    query MinionSessionTarget($id: ID!) {
  minionSession(id: $id) {
    id
    operationId
    connKind
    bindTarget {
      ...MinionTargetFields
    }
  }
}
    fragment MinionTargetFields on MinionTarget {
  id
  operationId
  buildId
  buildDescription
  conn
  connName
  moduleName
  kind
  values
  name
  retries
  policy
  state
  stateDetail
  stateAt
  problems {
    key
    message
  }
  sessionId
  session {
    id
    number
  }
  delegateId
  delegate {
    id
    number
    host
    user
  }
  failures
  unreachableSince
  nextCallAt
  lastCallAt
  lastOkAt
  calls
  createdBy {
    type
    id
    name
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MinionSessionTargetQuery, MinionSessionTargetQueryVariables>;
export const MinionTunnelStreamsDocument = new TypedDocumentString(`
    query MinionTunnelStreams($taskId: ID!, $last: Int, $before: String, $search: String, $state: String) {
  minionTunnelStreams(
    taskId: $taskId
    last: $last
    before: $before
    search: $search
    state: $state
  ) {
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
    `) as unknown as TypedDocumentString<MinionTunnelStreamsQuery, MinionTunnelStreamsQueryVariables>;
export const RecordingsDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<RecordingsQuery, RecordingsQueryVariables>;
export const MachineRecordingsDocument = new TypedDocumentString(`
    query MachineRecordings($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {
  operationRecordings(
    operationId: $operationId
    machine: $machine
    sessionId: $sessionId
    last: $last
    before: $before
  ) {
    recordings: nodes {
      ...RecordingFields
    }
    totalCount
    pageInfo {
      startCursor
    }
  }
}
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
}`) as unknown as TypedDocumentString<MachineRecordingsQuery, MachineRecordingsQueryVariables>;
export const MachineScreenshotsDocument = new TypedDocumentString(`
    query MachineScreenshots($operationId: ID!, $machine: String!, $sessionId: ID, $last: Int, $before: String) {
  minionFiles(
    operationId: $operationId
    kind: "screenshot"
    machine: $machine
    sessionId: $sessionId
    last: $last
    before: $before
  ) {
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
}`) as unknown as TypedDocumentString<MachineScreenshotsQuery, MachineScreenshotsQueryVariables>;
export const DeleteRecordingDocument = new TypedDocumentString(`
    mutation DeleteRecording($id: ID!) {
  deleteRecording(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteRecordingMutation, DeleteRecordingMutationVariables>;
export const DeleteScreenshotDocument = new TypedDocumentString(`
    mutation DeleteScreenshot($id: ID!) {
  deleteScreenshot(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteScreenshotMutation, DeleteScreenshotMutationVariables>;
export const MinionTaskOutputDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<MinionTaskOutputQuery, MinionTaskOutputQueryVariables>;
export const MinionTaskOutputDecodingsDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<MinionTaskOutputDecodingsQuery, MinionTaskOutputDecodingsQueryVariables>;
export const MinionTaskFeedbackDocument = new TypedDocumentString(`
    query MinionTaskFeedback($id: ID!) {
  minionTask(id: $id) {
    id
    feedback {
      ...MinionFeedbackFields
    }
  }
}
    fragment MinionFeedbackFields on MinionFeedback {
  id
  level
  msg
  code
  taskId
  at
  count
  receivedAt
  unread
  ignored
  fromCore
}`) as unknown as TypedDocumentString<MinionTaskFeedbackQuery, MinionTaskFeedbackQueryVariables>;
export const MinionFileStringsDocument = new TypedDocumentString(`
    query MinionFileStrings($fileId: ID!, $after: String, $first: Int, $minLength: Int, $encoding: String, $search: String) {
  minionFileStrings(
    fileId: $fileId
    after: $after
    first: $first
    minLength: $minLength
    encoding: $encoding
    search: $search
  ) {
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
    `) as unknown as TypedDocumentString<MinionFileStringsQuery, MinionFileStringsQueryVariables>;
export const MinionTasksDocument = new TypedDocumentString(`
    query MinionTasks($sessionId: ID!, $last: Int, $before: String, $search: String, $important: Boolean, $composite: ID) {
  minionTasks(
    sessionId: $sessionId
    last: $last
    before: $before
    search: $search
    important: $important
    composite: $composite
  ) {
    tasks: nodes {
      ...MinionTaskFields
    }
    pageInfo {
      startCursor
    }
  }
}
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
}`) as unknown as TypedDocumentString<MinionTasksQuery, MinionTasksQueryVariables>;
export const MinionTaskImportantCountDocument = new TypedDocumentString(`
    query MinionTaskImportantCount($sessionId: ID!) {
  minionTaskImportantCount(sessionId: $sessionId)
}
    `) as unknown as TypedDocumentString<MinionTaskImportantCountQuery, MinionTaskImportantCountQueryVariables>;
export const MinionTaskDaysDocument = new TypedDocumentString(`
    query MinionTaskDays($sessionId: ID!, $timezone: String!, $search: String, $important: Boolean, $composite: ID) {
  minionTaskDays(
    sessionId: $sessionId
    timezone: $timezone
    search: $search
    important: $important
    composite: $composite
  )
}
    `) as unknown as TypedDocumentString<MinionTaskDaysQuery, MinionTaskDaysQueryVariables>;
export const MinionTaskDocumentDocument = new TypedDocumentString(`
    query MinionTaskDocument($id: ID!) {
  minionTask(id: $id) {
    id
    document
  }
}
    `) as unknown as TypedDocumentString<MinionTaskDocumentQuery, MinionTaskDocumentQueryVariables>;
export const MinionSessionCommandsDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<MinionSessionCommandsQuery, MinionSessionCommandsQueryVariables>;
export const MinionDesktopSettingsDocument = new TypedDocumentString(`
    query MinionDesktopSettings($front: String!) {
  minionDesktopSettings(front: $front) {
    ...ModuleFieldDefFields
  }
}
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
}`) as unknown as TypedDocumentString<MinionDesktopSettingsQuery, MinionDesktopSettingsQueryVariables>;
export const QueueMinionTaskDocument = new TypedDocumentString(`
    mutation QueueMinionTask($sessionId: ID!, $command: String!, $args: JSON, $at: DateTime, $stopAt: DateTime, $runFor: String, $comment: String) {
  queueMinionTask(
    sessionId: $sessionId
    command: $command
    args: $args
    at: $at
    stopAt: $stopAt
    runFor: $runFor
    comment: $comment
  ) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<QueueMinionTaskMutation, QueueMinionTaskMutationVariables>;
export const ApproveMinionTaskDocument = new TypedDocumentString(`
    mutation ApproveMinionTask($id: ID!) {
  approveMinionTask(id: $id) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<ApproveMinionTaskMutation, ApproveMinionTaskMutationVariables>;
export const RejectMinionTaskDocument = new TypedDocumentString(`
    mutation RejectMinionTask($id: ID!, $comment: String) {
  rejectMinionTask(id: $id, comment: $comment) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<RejectMinionTaskMutation, RejectMinionTaskMutationVariables>;
export const RunMinionTaskNowDocument = new TypedDocumentString(`
    mutation RunMinionTaskNow($id: ID!) {
  runMinionTaskNow(id: $id) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<RunMinionTaskNowMutation, RunMinionTaskNowMutationVariables>;
export const CancelMinionTaskDocument = new TypedDocumentString(`
    mutation CancelMinionTask($id: ID!) {
  cancelMinionTask(id: $id) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<CancelMinionTaskMutation, CancelMinionTaskMutationVariables>;
export const SetMinionTaskStopDocument = new TypedDocumentString(`
    mutation SetMinionTaskStop($id: ID!, $stopAt: DateTime, $runFor: String) {
  setMinionTaskStop(id: $id, stopAt: $stopAt, runFor: $runFor) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<SetMinionTaskStopMutation, SetMinionTaskStopMutationVariables>;
export const CutMediaRecordingDocument = new TypedDocumentString(`
    mutation CutMediaRecording($taskId: ID!) {
  cutMediaRecording(taskId: $taskId)
}
    `) as unknown as TypedDocumentString<CutMediaRecordingMutation, CutMediaRecordingMutationVariables>;
export const SetMinionTaskImportantDocument = new TypedDocumentString(`
    mutation SetMinionTaskImportant($id: ID!, $important: Boolean!) {
  setMinionTaskImportant(id: $id, important: $important) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<SetMinionTaskImportantMutation, SetMinionTaskImportantMutationVariables>;
export const AddMinionTaskCommentDocument = new TypedDocumentString(`
    mutation AddMinionTaskComment($id: ID!, $text: String!) {
  addMinionTaskComment(id: $id, text: $text) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<AddMinionTaskCommentMutation, AddMinionTaskCommentMutationVariables>;
export const SetMinionTunnelCapDocument = new TypedDocumentString(`
    mutation SetMinionTunnelCap($taskId: ID!, $cap: Int!) {
  setMinionTunnelCap(taskId: $taskId, cap: $cap) {
    id
  }
}
    `) as unknown as TypedDocumentString<SetMinionTunnelCapMutation, SetMinionTunnelCapMutationVariables>;
export const SetMinionTunnelRoutesDocument = new TypedDocumentString(`
    mutation SetMinionTunnelRoutes($taskId: ID!, $routes: [String!]!) {
  setMinionTunnelRoutes(taskId: $taskId, routes: $routes) {
    id
  }
}
    `) as unknown as TypedDocumentString<SetMinionTunnelRoutesMutation, SetMinionTunnelRoutesMutationVariables>;
export const CreateMinionVpnKeyDocument = new TypedDocumentString(`
    mutation CreateMinionVPNKey($taskId: ID!) {
  createMinionVPNKey(taskId: $taskId) {
    key
    lapsesAt
  }
}
    `) as unknown as TypedDocumentString<CreateMinionVpnKeyMutation, CreateMinionVpnKeyMutationVariables>;
export const DisconnectMinionVpnClientDocument = new TypedDocumentString(`
    mutation DisconnectMinionVPNClient($taskId: ID!, $client: ID!) {
  disconnectMinionVPNClient(taskId: $taskId, client: $client) {
    id
  }
}
    `) as unknown as TypedDocumentString<DisconnectMinionVpnClientMutation, DisconnectMinionVpnClientMutationVariables>;
export const MinionStreamLinkDocument = new TypedDocumentString(`
    mutation MinionStreamLink($taskId: ID!) {
  minionStreamLink(taskId: $taskId) {
    path
    expiresAt
  }
}
    `) as unknown as TypedDocumentString<MinionStreamLinkMutation, MinionStreamLinkMutationVariables>;
export const MinionTaskChangedDocument = new TypedDocumentString(`
    subscription MinionTaskChanged($sessionId: ID!) {
  minionTaskChanged(sessionId: $sessionId) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<MinionTaskChangedSubscription, MinionTaskChangedSubscriptionVariables>;
export const MinionSessionCommandCatalogDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<MinionSessionCommandCatalogQuery, MinionSessionCommandCatalogQueryVariables>;
export const LoadMinionSessionCommandsDocument = new TypedDocumentString(`
    mutation LoadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {
  loadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<LoadMinionSessionCommandsMutation, LoadMinionSessionCommandsMutationVariables>;
export const UnloadMinionSessionCommandsDocument = new TypedDocumentString(`
    mutation UnloadMinionSessionCommands($sessionId: ID!, $commands: [String!]!) {
  unloadMinionSessionCommands(sessionId: $sessionId, commands: $commands) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<UnloadMinionSessionCommandsMutation, UnloadMinionSessionCommandsMutationVariables>;
export const MinionTaskProcessesDocument = new TypedDocumentString(`
    query MinionTaskProcesses($taskId: ID!, $search: String, $sortBy: MinionProcessOrder, $sortDirection: SortDirection, $first: Int, $after: String, $fold: MinionProcessFold, $flip: [Int!]) {
  minionTaskProcesses(
    taskId: $taskId
    search: $search
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
    fold: $fold
    flip: $flip
  ) {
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
    `) as unknown as TypedDocumentString<MinionTaskProcessesQuery, MinionTaskProcessesQueryVariables>;
export const MinionTaskTableDocument = new TypedDocumentString(`
    query MinionTaskTable($taskId: ID!, $search: String, $sortBy: String, $sortDirection: SortDirection, $first: Int, $after: String) {
  minionTaskTable(
    taskId: $taskId
    search: $search
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
  ) {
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
    `) as unknown as TypedDocumentString<MinionTaskTableQuery, MinionTaskTableQueryVariables>;
export const MinionTaskEventSequenceDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<MinionTaskEventSequenceQuery, MinionTaskEventSequenceQueryVariables>;
export const MinionTaskEventsDocument = new TypedDocumentString(`
    query MinionTaskEvents($taskId: ID!, $from: Int, $to: Int, $search: String, $sortDirection: SortDirection, $first: Int, $after: String) {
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
    `) as unknown as TypedDocumentString<MinionTaskEventsQuery, MinionTaskEventsQueryVariables>;
export const SetMinionProcessMarkDocument = new TypedDocumentString(`
    mutation SetMinionProcessMark($name: String!, $mark: MinionSessionMarkInput) {
  setMinionProcessMark(name: $name, mark: $mark) {
    color
    icon
    emoji
    builtin
  }
}
    `) as unknown as TypedDocumentString<SetMinionProcessMarkMutation, SetMinionProcessMarkMutationVariables>;
export const ResetMinionProcessMarkDocument = new TypedDocumentString(`
    mutation ResetMinionProcessMark($name: String!) {
  resetMinionProcessMark(name: $name) {
    color
    icon
    emoji
    builtin
  }
}
    `) as unknown as TypedDocumentString<ResetMinionProcessMarkMutation, ResetMinionProcessMarkMutationVariables>;
export const DeleteMinionTaskResultDocument = new TypedDocumentString(`
    mutation DeleteMinionTaskResult($id: ID!, $reason: String!) {
  deleteMinionTaskResult(id: $id, reason: $reason) {
    ...MinionTaskFields
  }
}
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
}`) as unknown as TypedDocumentString<DeleteMinionTaskResultMutation, DeleteMinionTaskResultMutationVariables>;
export const ModulesDocument = new TypedDocumentString(`
    query Modules($search: String, $status: [ModuleStatus!], $type: [String!], $first: Int, $after: String) {
  modules(
    search: $search
    status: $status
    type: $type
    first: $first
    after: $after
  ) {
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
}`) as unknown as TypedDocumentString<ModulesQuery, ModulesQueryVariables>;
export const BlockModuleDocument = new TypedDocumentString(`
    mutation BlockModule($instance: ID!, $reason: String) {
  blockModule(instance: $instance, reason: $reason) {
    ...ModuleFields
  }
}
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
}`) as unknown as TypedDocumentString<BlockModuleMutation, BlockModuleMutationVariables>;
export const UnblockModuleDocument = new TypedDocumentString(`
    mutation UnblockModule($instance: ID!) {
  unblockModule(instance: $instance) {
    ...ModuleFields
  }
}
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
}`) as unknown as TypedDocumentString<UnblockModuleMutation, UnblockModuleMutationVariables>;
export const DeleteModuleDocument = new TypedDocumentString(`
    mutation DeleteModule($instance: ID!) {
  deleteModule(instance: $instance)
}
    `) as unknown as TypedDocumentString<DeleteModuleMutation, DeleteModuleMutationVariables>;
export const ModuleChangedDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<ModuleChangedSubscription, ModuleChangedSubscriptionVariables>;
export const ModuleDocument = new TypedDocumentString(`
    query Module($instance: ID!) {
  module(instance: $instance) {
    ...ModuleDetailFields
  }
}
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
}`) as unknown as TypedDocumentString<ModuleQuery, ModuleQueryVariables>;
export const ModuleActionInvocationsDocument = new TypedDocumentString(`
    query ModuleActionInvocations($instance: ID!, $limit: Int) {
  moduleActionInvocations(instance: $instance, limit: $limit) {
    ...ModuleActionInvocationFields
  }
}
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
}`) as unknown as TypedDocumentString<ModuleActionInvocationsQuery, ModuleActionInvocationsQueryVariables>;
export const ModuleConfigChangesDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<ModuleConfigChangesQuery, ModuleConfigChangesQueryVariables>;
export const UpdateModuleConfigDocument = new TypedDocumentString(`
    mutation UpdateModuleConfig($instance: ID!, $values: [ModuleConfigValueInput!]!, $expectedRevision: Int!) {
  updateModuleConfig(
    instance: $instance
    values: $values
    expectedRevision: $expectedRevision
  ) {
    ...ModuleDetailFields
  }
}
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
}`) as unknown as TypedDocumentString<UpdateModuleConfigMutation, UpdateModuleConfigMutationVariables>;
export const InvokeModuleActionDocument = new TypedDocumentString(`
    mutation InvokeModuleAction($instance: ID!, $action: String!, $params: JSON) {
  invokeModuleAction(instance: $instance, action: $action, params: $params) {
    ...ModuleActionInvocationFields
  }
}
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
}`) as unknown as TypedDocumentString<InvokeModuleActionMutation, InvokeModuleActionMutationVariables>;
export const ModuleLogsDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<ModuleLogsSubscription, ModuleLogsSubscriptionVariables>;
export const ModuleBrokerConfigDocument = new TypedDocumentString(`
    query ModuleBrokerConfig {
  moduleBrokerConfig {
    authMode
    vhost
  }
}
    `) as unknown as TypedDocumentString<ModuleBrokerConfigQuery, ModuleBrokerConfigQueryVariables>;
export const ModuleCredentialsDocument = new TypedDocumentString(`
    query ModuleCredentials($moduleType: String, $search: String) {
  moduleCredentials(moduleType: $moduleType, search: $search) {
    ...ModuleCredentialFields
  }
}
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
}`) as unknown as TypedDocumentString<ModuleCredentialsQuery, ModuleCredentialsQueryVariables>;
export const CreateModuleCredentialDocument = new TypedDocumentString(`
    mutation CreateModuleCredential($moduleType: String!, $instance: ID!) {
  createModuleCredential(moduleType: $moduleType, instance: $instance) {
    credential {
      ...ModuleCredentialFields
    }
    password
    vhost
  }
}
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
}`) as unknown as TypedDocumentString<CreateModuleCredentialMutation, CreateModuleCredentialMutationVariables>;
export const RotateModuleCredentialDocument = new TypedDocumentString(`
    mutation RotateModuleCredential($instance: ID!, $disconnect: Boolean) {
  rotateModuleCredential(instance: $instance, disconnect: $disconnect) {
    credential {
      ...ModuleCredentialFields
    }
    password
    vhost
  }
}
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
}`) as unknown as TypedDocumentString<RotateModuleCredentialMutation, RotateModuleCredentialMutationVariables>;
export const RevokeModuleCredentialDocument = new TypedDocumentString(`
    mutation RevokeModuleCredential($instance: ID!) {
  revokeModuleCredential(instance: $instance)
}
    `) as unknown as TypedDocumentString<RevokeModuleCredentialMutation, RevokeModuleCredentialMutationVariables>;
export const SyncModuleCredentialsDocument = new TypedDocumentString(`
    mutation SyncModuleCredentials {
  syncModuleCredentials {
    total
    synced
    failed
  }
}
    `) as unknown as TypedDocumentString<SyncModuleCredentialsMutation, SyncModuleCredentialsMutationVariables>;
export const OperationFileGroupsDocument = new TypedDocumentString(`
    query OperationFileGroups($operationId: ID!, $search: String, $includeEphemeral: Boolean, $first: Int, $after: String) {
  operationFileGroups(
    operationId: $operationId
    search: $search
    includeEphemeral: $includeEphemeral
    first: $first
    after: $after
  ) {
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
}`) as unknown as TypedDocumentString<OperationFileGroupsQuery, OperationFileGroupsQueryVariables>;
export const OperationFileGroupDocument = new TypedDocumentString(`
    query OperationFileGroup($id: ID!) {
  operationFileGroup(id: $id) {
    ...OperationFileGroupFields
  }
}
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
}`) as unknown as TypedDocumentString<OperationFileGroupQuery, OperationFileGroupQueryVariables>;
export const OperationFilesDocument = new TypedDocumentString(`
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
}`) as unknown as TypedDocumentString<OperationFilesQuery, OperationFilesQueryVariables>;
export const SendBuildArtifactsToDistributionDocument = new TypedDocumentString(`
    mutation SendBuildArtifactsToDistribution($operationId: ID!, $items: [SendBuildArtifactInput!]!, $groupId: ID, $groupName: String) {
  sendBuildArtifactsToDistribution(
    operationId: $operationId
    items: $items
    groupId: $groupId
    groupName: $groupName
  ) {
    ...OperationFileFields
  }
}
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
}`) as unknown as TypedDocumentString<SendBuildArtifactsToDistributionMutation, SendBuildArtifactsToDistributionMutationVariables>;
export const RenameOperationFileGroupDocument = new TypedDocumentString(`
    mutation RenameOperationFileGroup($id: ID!, $name: String!) {
  renameOperationFileGroup(id: $id, name: $name) {
    ...OperationFileGroupFields
  }
}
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
}`) as unknown as TypedDocumentString<RenameOperationFileGroupMutation, RenameOperationFileGroupMutationVariables>;
export const SetOperationFileGroupKeepDocument = new TypedDocumentString(`
    mutation SetOperationFileGroupKeep($id: ID!, $keep: Boolean!) {
  setOperationFileGroupKeep(id: $id, keep: $keep) {
    ...OperationFileGroupFields
  }
}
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
}`) as unknown as TypedDocumentString<SetOperationFileGroupKeepMutation, SetOperationFileGroupKeepMutationVariables>;
export const DeleteOperationFileGroupDocument = new TypedDocumentString(`
    mutation DeleteOperationFileGroup($id: ID!) {
  deleteOperationFileGroup(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteOperationFileGroupMutation, DeleteOperationFileGroupMutationVariables>;
export const RenameOperationFileDocument = new TypedDocumentString(`
    mutation RenameOperationFile($id: ID!, $name: String!) {
  renameOperationFile(id: $id, name: $name) {
    ...OperationFileFields
  }
}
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
}`) as unknown as TypedDocumentString<RenameOperationFileMutation, RenameOperationFileMutationVariables>;
export const MoveOperationFileDocument = new TypedDocumentString(`
    mutation MoveOperationFile($id: ID!, $groupId: ID!) {
  moveOperationFile(id: $id, groupId: $groupId) {
    ...OperationFileFields
  }
}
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
}`) as unknown as TypedDocumentString<MoveOperationFileMutation, MoveOperationFileMutationVariables>;
export const DeleteOperationFileDocument = new TypedDocumentString(`
    mutation DeleteOperationFile($id: ID!) {
  deleteOperationFile(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteOperationFileMutation, DeleteOperationFileMutationVariables>;
export const OperationFileChangedDocument = new TypedDocumentString(`
    subscription OperationFileChanged($operationId: ID!) {
  operationFileChanged(operationId: $operationId) {
    action
    change
    operationId
    groupId
    fileId
  }
}
    `) as unknown as TypedDocumentString<OperationFileChangedSubscription, OperationFileChangedSubscriptionVariables>;
export const DistributionChannelChangedDocument = new TypedDocumentString(`
    subscription DistributionChannelChanged {
  distributionChannelChanged {
    instance
    status
  }
}
    `) as unknown as TypedDocumentString<DistributionChannelChangedSubscription, DistributionChannelChangedSubscriptionVariables>;
export const DistributionChannelsDocument = new TypedDocumentString(`
    query DistributionChannels {
  distributionChannels {
    ...DistributionChannelFields
  }
}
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
}`) as unknown as TypedDocumentString<DistributionChannelsQuery, DistributionChannelsQueryVariables>;
export const DistributionStrategiesDocument = new TypedDocumentString(`
    query DistributionStrategies($groupId: ID!) {
  distributionStrategies(groupId: $groupId) {
    ...DistributionStrategyFields
  }
}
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
}`) as unknown as TypedDocumentString<DistributionStrategiesQuery, DistributionStrategiesQueryVariables>;
export const CreateDistributionStrategyDocument = new TypedDocumentString(`
    mutation CreateDistributionStrategy($groupId: ID!, $input: DistributionStrategyInput!) {
  createDistributionStrategy(groupId: $groupId, input: $input) {
    ...DistributionStrategyFields
  }
}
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
}`) as unknown as TypedDocumentString<CreateDistributionStrategyMutation, CreateDistributionStrategyMutationVariables>;
export const UpdateDistributionStrategyDocument = new TypedDocumentString(`
    mutation UpdateDistributionStrategy($id: ID!, $input: DistributionStrategyPatch!) {
  updateDistributionStrategy(id: $id, input: $input) {
    ...DistributionStrategyFields
  }
}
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
}`) as unknown as TypedDocumentString<UpdateDistributionStrategyMutation, UpdateDistributionStrategyMutationVariables>;
export const AddDistributionStrategyFilesDocument = new TypedDocumentString(`
    mutation AddDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {
  addDistributionStrategyFiles(id: $id, fileIds: $fileIds) {
    ...DistributionStrategyFields
  }
}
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
}`) as unknown as TypedDocumentString<AddDistributionStrategyFilesMutation, AddDistributionStrategyFilesMutationVariables>;
export const RemoveDistributionStrategyFilesDocument = new TypedDocumentString(`
    mutation RemoveDistributionStrategyFiles($id: ID!, $fileIds: [ID!]!) {
  removeDistributionStrategyFiles(id: $id, fileIds: $fileIds) {
    ...DistributionStrategyFields
  }
}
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
}`) as unknown as TypedDocumentString<RemoveDistributionStrategyFilesMutation, RemoveDistributionStrategyFilesMutationVariables>;
export const DeleteDistributionStrategyDocument = new TypedDocumentString(`
    mutation DeleteDistributionStrategy($id: ID!) {
  deleteDistributionStrategy(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteDistributionStrategyMutation, DeleteDistributionStrategyMutationVariables>;
export const DistributionRecordsDocument = new TypedDocumentString(`
    query DistributionRecords($groupId: ID!, $outcome: DistributionOutcome, $fileIds: [ID!], $channels: [String!], $search: String, $first: Int, $after: String) {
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
}`) as unknown as TypedDocumentString<DistributionRecordsQuery, DistributionRecordsQueryVariables>;
export const DistributionRecordFacetsDocument = new TypedDocumentString(`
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
    `) as unknown as TypedDocumentString<DistributionRecordFacetsQuery, DistributionRecordFacetsQueryVariables>;
export const OperationalPortsDocument = new TypedDocumentString(`
    query OperationalPorts($operationId: ID, $search: String, $first: Int, $after: String) {
  operationalPorts(
    operationId: $operationId
    search: $search
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...OperationalPortFields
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
    fragment OperationalPortFields on OperationalPort {
  id
  operationId
  operationName
  port
  front
  to
  path
  program
  address
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<OperationalPortsQuery, OperationalPortsQueryVariables>;
export const OperationalPortChangedDocument = new TypedDocumentString(`
    subscription OperationalPortChanged($operationId: ID) {
  operationalPortChanged(operationId: $operationId) {
    action
    id
    operationId
    port {
      ...OperationalPortFields
    }
  }
}
    fragment OperationalPortFields on OperationalPort {
  id
  operationId
  operationName
  port
  front
  to
  path
  program
  address
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<OperationalPortChangedSubscription, OperationalPortChangedSubscriptionVariables>;
export const OperationDocument = new TypedDocumentString(`
    query Operation($id: ID!) {
  operation(id: $id) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<OperationQuery, OperationQueryVariables>;
export const OperationsDocument = new TypedDocumentString(`
    query Operations($search: String, $sortBy: OperationSortField, $sortDirection: SortDirection, $first: Int, $after: String, $member: Boolean) {
  operations(
    search: $search
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
    member: $member
  ) {
    edges {
      node {
        ...OperationFields
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    totalCount
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<OperationsQuery, OperationsQueryVariables>;
export const MyOperationRoleDocument = new TypedDocumentString(`
    query MyOperationRole($operationId: ID!) {
  myOperationRole(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<MyOperationRoleQuery, MyOperationRoleQueryVariables>;
export const CreateOperationDocument = new TypedDocumentString(`
    mutation CreateOperation($input: CreateOperationInput!) {
  createOperation(input: $input) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateOperationMutation, CreateOperationMutationVariables>;
export const UpdateOperationDocument = new TypedDocumentString(`
    mutation UpdateOperation($id: ID!, $input: UpdateOperationInput!) {
  updateOperation(id: $id, input: $input) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateOperationMutation, UpdateOperationMutationVariables>;
export const DeleteOperationDocument = new TypedDocumentString(`
    mutation DeleteOperation($id: ID!) {
  deleteOperation(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteOperationMutation, DeleteOperationMutationVariables>;
export const AddOperationMemberDocument = new TypedDocumentString(`
    mutation AddOperationMember($operationId: ID!, $userId: ID!, $role: OperationRole!) {
  addOperationMember(operationId: $operationId, userId: $userId, role: $role) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<AddOperationMemberMutation, AddOperationMemberMutationVariables>;
export const RemoveOperationMemberDocument = new TypedDocumentString(`
    mutation RemoveOperationMember($operationId: ID!, $userId: ID!) {
  removeOperationMember(operationId: $operationId, userId: $userId) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<RemoveOperationMemberMutation, RemoveOperationMemberMutationVariables>;
export const UpdateOperationMemberRoleDocument = new TypedDocumentString(`
    mutation UpdateOperationMemberRole($operationId: ID!, $userId: ID!, $role: OperationRole!) {
  updateOperationMemberRole(
    operationId: $operationId
    userId: $userId
    role: $role
  ) {
    ...OperationFields
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateOperationMemberRoleMutation, UpdateOperationMemberRoleMutationVariables>;
export const UserSuggestionsDocument = new TypedDocumentString(`
    query UserSuggestions($search: String!, $first: Int) {
  userSuggestions(search: $search, first: $first) {
    id
    username
  }
}
    `) as unknown as TypedDocumentString<UserSuggestionsQuery, UserSuggestionsQueryVariables>;
export const OperationChangedDocument = new TypedDocumentString(`
    subscription OperationChanged($operationId: ID) {
  operationChanged(operationId: $operationId) {
    action
    operationId
    name
    operation {
      ...OperationFields
    }
  }
}
    fragment OperationMemberFields on OperationMember {
  user {
    id
    username
    roles
    active
    createdAt
    updatedAt
  }
  role
}
fragment OperationFields on Operation {
  id
  name
  description
  members {
    ...OperationMemberFields
  }
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<OperationChangedSubscription, OperationChangedSubscriptionVariables>;
export const OperationMemberChangedDocument = new TypedDocumentString(`
    subscription OperationMemberChanged($operationId: ID) {
  operationMemberChanged(operationId: $operationId) {
    action
    operationId
    userId
  }
}
    `) as unknown as TypedDocumentString<OperationMemberChangedSubscription, OperationMemberChangedSubscriptionVariables>;
export const RegistryBrowserDocument = new TypedDocumentString(`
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}`) as unknown as TypedDocumentString<RegistryBrowserQuery, RegistryBrowserQueryVariables>;
export const RegistryBrowserKeysDocument = new TypedDocumentString(`
    query RegistryBrowserKeys($sessionId: ID!, $parentPath: String!, $hkcuScope: String, $after: String, $first: Int, $search: String, $showDeleted: Boolean) {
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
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
}`) as unknown as TypedDocumentString<RegistryBrowserKeysQuery, RegistryBrowserKeysQueryVariables>;
export const RegistryBrowserValuesDocument = new TypedDocumentString(`
    query RegistryBrowserValues($sessionId: ID!, $keyPath: String!, $hkcuScope: String, $after: String, $first: Int, $search: String, $sortBy: String, $sortDirection: SortDirection, $showDeleted: Boolean) {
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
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
}`) as unknown as TypedDocumentString<RegistryBrowserValuesQuery, RegistryBrowserValuesQueryVariables>;
export const RegistryBrowserSearchDocument = new TypedDocumentString(`
    query RegistryBrowserSearch($sessionId: ID!, $query: String!, $rootPath: String, $hkcuScope: String, $after: String, $first: Int, $showDeleted: Boolean) {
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
    fragment FsTaskRefFields on FsTaskRef {
  taskId
  sessionId
  number
  user
}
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
}`) as unknown as TypedDocumentString<RegistryBrowserSearchQuery, RegistryBrowserSearchQueryVariables>;
export const RegistryBrowserChangedDocument = new TypedDocumentString(`
    subscription RegistryBrowserChanged($sessionId: ID!) {
  registryBrowserChanged(sessionId: $sessionId) {
    scopeKey
    keyPath
  }
}
    `) as unknown as TypedDocumentString<RegistryBrowserChangedSubscription, RegistryBrowserChangedSubscriptionVariables>;
export const DeleteRegistryBrowserTreeDocument = new TypedDocumentString(`
    mutation DeleteRegistryBrowserTree($sessionId: ID!, $path: String!, $hkcuScope: String, $reason: String!) {
  deleteRegistryBrowserTree(
    sessionId: $sessionId
    path: $path
    hkcuScope: $hkcuScope
    reason: $reason
  ) {
    deletedKeys
    deletedValues
  }
}
    `) as unknown as TypedDocumentString<DeleteRegistryBrowserTreeMutation, DeleteRegistryBrowserTreeMutationVariables>;
export const MySessionsDocument = new TypedDocumentString(`
    query MySessions($activeOnly: Boolean, $first: Int, $after: String) {
  mySessions(activeOnly: $activeOnly, first: $first, after: $after) {
    edges {
      node {
        ...SessionFields
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    totalCount
  }
}
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MySessionsQuery, MySessionsQueryVariables>;
export const SessionsDocument = new TypedDocumentString(`
    query Sessions($userId: ID, $search: String, $activeOnly: Boolean, $first: Int, $after: String) {
  sessions(
    userId: $userId
    search: $search
    activeOnly: $activeOnly
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...SessionFields
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    totalCount
  }
}
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SessionsQuery, SessionsQueryVariables>;
export const SessionDocument = new TypedDocumentString(`
    query Session($id: ID!) {
  session(id: $id) {
    ...SessionFields
  }
}
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SessionQuery, SessionQueryVariables>;
export const RevokeSessionDocument = new TypedDocumentString(`
    mutation RevokeSession($id: ID!) {
  revokeSession(id: $id)
}
    `) as unknown as TypedDocumentString<RevokeSessionMutation, RevokeSessionMutationVariables>;
export const RevokeAllMySessionsDocument = new TypedDocumentString(`
    mutation RevokeAllMySessions {
  revokeAllMySessions
}
    `) as unknown as TypedDocumentString<RevokeAllMySessionsMutation, RevokeAllMySessionsMutationVariables>;
export const AdminRevokeSessionDocument = new TypedDocumentString(`
    mutation AdminRevokeSession($id: ID!) {
  adminRevokeSession(id: $id)
}
    `) as unknown as TypedDocumentString<AdminRevokeSessionMutation, AdminRevokeSessionMutationVariables>;
export const MySessionChangedDocument = new TypedDocumentString(`
    subscription MySessionChanged {
  mySessionChanged {
    action
    sessionId
    userId
    session {
      ...SessionFields
    }
  }
}
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MySessionChangedSubscription, MySessionChangedSubscriptionVariables>;
export const SessionChangedDocument = new TypedDocumentString(`
    subscription SessionChanged($userId: ID) {
  sessionChanged(userId: $userId) {
    action
    sessionId
    userId
    session {
      ...SessionFields
    }
  }
}
    fragment SessionFields on Session {
  id
  userId
  user {
    id
    username
  }
  ipAddress
  userAgent
  browser
  os
  device
  status
  lastActivityAt
  isCurrent
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SessionChangedSubscription, SessionChangedSubscriptionVariables>;
export const SkillChangelogDocument = new TypedDocumentString(`
    query SkillChangelog {
  skillChangelog {
    currentVersion
    releases {
      version
      date
      notes
    }
  }
}
    `) as unknown as TypedDocumentString<SkillChangelogQuery, SkillChangelogQueryVariables>;
export const SnoozeSkillUpdateDocument = new TypedDocumentString(`
    mutation SnoozeSkillUpdate($version: Int!) {
  snoozeSkillUpdate(version: $version) {
    id
    skillUpdateSnoozedVersion
  }
}
    `) as unknown as TypedDocumentString<SnoozeSkillUpdateMutation, SnoozeSkillUpdateMutationVariables>;
export const SkillRegistryDocument = new TypedDocumentString(`
    query SkillRegistry {
  skillRegistry {
    maxUploadBytes
    skills {
      id
      name
      description
      ownerUserId
      ownerUsername
      currentVersion
      updatedAt
      sizeBytes
      mine
      downloadedVersion
      downloadedAt
      snoozedVersion
      downloadUrl
    }
  }
}
    `) as unknown as TypedDocumentString<SkillRegistryQuery, SkillRegistryQueryVariables>;
export const SkillVersionsDocument = new TypedDocumentString(`
    query SkillVersions($name: String!) {
  skillVersions(name: $name) {
    version
    uploadedAt
    uploadedByUsername
    sizeBytes
    notes
    viaAgent
  }
}
    `) as unknown as TypedDocumentString<SkillVersionsQuery, SkillVersionsQueryVariables>;
export const SnoozeSkillDocument = new TypedDocumentString(`
    mutation SnoozeSkill($name: String!, $version: Int!) {
  snoozeSkill(name: $name, version: $version) {
    id
    snoozedVersion
  }
}
    `) as unknown as TypedDocumentString<SnoozeSkillMutation, SnoozeSkillMutationVariables>;
export const RemoveSkillDocument = new TypedDocumentString(`
    mutation RemoveSkill($name: String!) {
  removeSkill(name: $name) {
    id
    name
  }
}
    `) as unknown as TypedDocumentString<RemoveSkillMutation, RemoveSkillMutationVariables>;
export const SkillChangedDocument = new TypedDocumentString(`
    subscription SkillChanged {
  skillChanged {
    action
    skillId
    name
  }
}
    `) as unknown as TypedDocumentString<SkillChangedSubscription, SkillChangedSubscriptionVariables>;
export const StorageStatusDocument = new TypedDocumentString(`
    query StorageStatus {
  storageStatus {
    at
    recordsError
    seaweedfs {
      configured
      reachable
      error
      version
      leader
      slots
      freeSlots
    }
    disks {
      node
      dir
      error
      total
      used
      free
      volumes
      maxVolumes
    }
    buckets {
      name
      purposes
      volumes
      writableVolumes
      readOnlyVolumes
      size
      deletedBytes
      objects
      objectBytes
    }
    warnings {
      level
      code
      bucket
      message
    }
  }
}
    `) as unknown as TypedDocumentString<StorageStatusQuery, StorageStatusQueryVariables>;
export const StorageWarningsDocument = new TypedDocumentString(`
    query StorageWarnings {
  storageStatus {
    warnings {
      level
    }
  }
}
    `) as unknown as TypedDocumentString<StorageWarningsQuery, StorageWarningsQueryVariables>;
export const StorageConsumersDocument = new TypedDocumentString(`
    query StorageConsumers($bucket: String!, $search: String, $first: Int, $after: String) {
  storageConsumers(bucket: $bucket, search: $search, first: $first, after: $after) {
    edges {
      cursor
      node {
        operationId
        operationName
        purpose
        kind
        objects
        bytes
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
    totalCount
  }
}
    `) as unknown as TypedDocumentString<StorageConsumersQuery, StorageConsumersQueryVariables>;
export const StorageActionDocument = new TypedDocumentString(`
    query StorageAction($id: ID!) {
  storageAction(id: $id) {
    ...StorageActionFields
    reclaimVolumes {
      id
      bucket
      server
      size
      deletedBytes
      state
      freed
      msg
      startedAt
      finishedAt
    }
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<StorageActionQuery, StorageActionQueryVariables>;
export const CancelStorageActionDocument = new TypedDocumentString(`
    mutation CancelStorageAction($id: ID!) {
  cancelStorageAction(id: $id) {
    ...StorageActionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<CancelStorageActionMutation, CancelStorageActionMutationVariables>;
export const StorageActionsDocument = new TypedDocumentString(`
    query StorageActions($first: Int, $after: String) {
  storageActions(first: $first, after: $after) {
    edges {
      cursor
      node {
        ...StorageActionFields
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
    totalCount
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<StorageActionsQuery, StorageActionsQueryVariables>;
export const ReclaimStorageDocument = new TypedDocumentString(`
    mutation ReclaimStorage {
  reclaimStorage {
    ...StorageActionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<ReclaimStorageMutation, ReclaimStorageMutationVariables>;
export const GrowStorageBucketDocument = new TypedDocumentString(`
    mutation GrowStorageBucket($bucket: String!) {
  growStorageBucket(bucket: $bucket) {
    ...StorageActionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<GrowStorageBucketMutation, GrowStorageBucketMutationVariables>;
export const StorageRetentionDocument = new TypedDocumentString(`
    query StorageRetention {
  storageRetention {
    ...StorageRetentionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}
fragment StorageRetentionFields on StorageRetention {
  enabled
  olderThanDays
  updatedAt
  updatedBy {
    type
    id
    name
  }
  lastRun {
    ...StorageActionFields
  }
  nextRunAt
}`) as unknown as TypedDocumentString<StorageRetentionQuery, StorageRetentionQueryVariables>;
export const StorageCleanupPreviewDocument = new TypedDocumentString(`
    query StorageCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {
  storageCleanupPreview(
    olderThanDays: $olderThanDays
    first: $first
    after: $after
  ) {
    olderThanDays
    before
    recordings
    bytes
    operations {
      edges {
        cursor
        node {
          operationId
          operationName
          recordings
          bytes
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
    }
  }
}
    `) as unknown as TypedDocumentString<StorageCleanupPreviewQuery, StorageCleanupPreviewQueryVariables>;
export const SetStorageRetentionDocument = new TypedDocumentString(`
    mutation SetStorageRetention($enabled: Boolean!, $olderThanDays: Int!) {
  setStorageRetention(enabled: $enabled, olderThanDays: $olderThanDays) {
    ...StorageRetentionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}
fragment StorageRetentionFields on StorageRetention {
  enabled
  olderThanDays
  updatedAt
  updatedBy {
    type
    id
    name
  }
  lastRun {
    ...StorageActionFields
  }
  nextRunAt
}`) as unknown as TypedDocumentString<SetStorageRetentionMutation, SetStorageRetentionMutationVariables>;
export const CleanUpStorageDocument = new TypedDocumentString(`
    mutation CleanUpStorage($olderThanDays: Int!, $operationId: ID) {
  cleanUpStorage(olderThanDays: $olderThanDays, operationId: $operationId) {
    ...StorageActionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}`) as unknown as TypedDocumentString<CleanUpStorageMutation, CleanUpStorageMutationVariables>;
export const OperationFilesRetentionDocument = new TypedDocumentString(`
    query OperationFilesRetention {
  operationFilesRetention {
    ...StorageRetentionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}
fragment StorageRetentionFields on StorageRetention {
  enabled
  olderThanDays
  updatedAt
  updatedBy {
    type
    id
    name
  }
  lastRun {
    ...StorageActionFields
  }
  nextRunAt
}`) as unknown as TypedDocumentString<OperationFilesRetentionQuery, OperationFilesRetentionQueryVariables>;
export const OperationFilesCleanupPreviewDocument = new TypedDocumentString(`
    query OperationFilesCleanupPreview($olderThanDays: Int!, $first: Int, $after: String) {
  operationFilesCleanupPreview(
    olderThanDays: $olderThanDays
    first: $first
    after: $after
  ) {
    olderThanDays
    before
    groups
    bytes
    operations {
      edges {
        cursor
        node {
          operationId
          operationName
          groups
          bytes
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
      totalCount
    }
  }
}
    `) as unknown as TypedDocumentString<OperationFilesCleanupPreviewQuery, OperationFilesCleanupPreviewQueryVariables>;
export const SetOperationFilesRetentionDocument = new TypedDocumentString(`
    mutation SetOperationFilesRetention($enabled: Boolean!, $olderThanDays: Int!) {
  setOperationFilesRetention(enabled: $enabled, olderThanDays: $olderThanDays) {
    ...StorageRetentionFields
  }
}
    fragment StorageActionFields on StorageAction {
  id
  action
  bucket
  actor {
    type
    id
    name
  }
  status
  error
  startedAt
  finishedAt
  freed
  volumes
  olderThanDays
  before
  operationId
  operationName
  recordings
  bytes
  plannedRecordings
  plannedBytes
  step
  stepAt
  cancelRequestedAt
  cancelledBy {
    type
    id
    name
  }
  vacuumPaused
  reclaimVolumes {
    state
  }
}
fragment StorageRetentionFields on StorageRetention {
  enabled
  olderThanDays
  updatedAt
  updatedBy {
    type
    id
    name
  }
  lastRun {
    ...StorageActionFields
  }
  nextRunAt
}`) as unknown as TypedDocumentString<SetOperationFilesRetentionMutation, SetOperationFilesRetentionMutationVariables>;
export const CleanUpOperationFilesDocument = new TypedDocumentString(`
    mutation CleanUpOperationFiles($olderThanDays: Int!, $operationId: ID) {
  cleanUpOperationFiles(olderThanDays: $olderThanDays, operationId: $operationId) {
    groups
    bytes
  }
}
    `) as unknown as TypedDocumentString<CleanUpOperationFilesMutation, CleanUpOperationFilesMutationVariables>;
export const TaskDocument = new TypedDocumentString(`
    query Task($id: ID!) {
  task(id: $id) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<TaskQuery, TaskQueryVariables>;
export const TasksDocument = new TypedDocumentString(`
    query Tasks($operationId: ID!, $stage: TaskStage, $excludeStages: [TaskStage!], $riskScoreMin: Int, $riskScoreMax: Int, $profitScoreMin: Int, $profitScoreMax: Int, $search: String, $first: Int, $after: String) {
  tasks(
    operationId: $operationId
    stage: $stage
    excludeStages: $excludeStages
    riskScoreMin: $riskScoreMin
    riskScoreMax: $riskScoreMax
    profitScoreMin: $profitScoreMin
    profitScoreMax: $profitScoreMax
    search: $search
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...TaskFields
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
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<TasksQuery, TasksQueryVariables>;
export const TasksReferencingWikiDocumentDocument = new TypedDocumentString(`
    query TasksReferencingWikiDocument($documentId: ID!) {
  tasksReferencingWikiDocument(documentId: $documentId) {
    ...TaskBacklinkFields
  }
}
    fragment TaskBacklinkFields on Task {
  id
  operationId
  name
  stage
  status
  riskScore
  profitScore
  assignees {
    id
    username
  }
}`) as unknown as TypedDocumentString<TasksReferencingWikiDocumentQuery, TasksReferencingWikiDocumentQueryVariables>;
export const CreateTaskDocument = new TypedDocumentString(`
    mutation CreateTask($input: CreateTaskInput!) {
  createTask(input: $input) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateTaskMutation, CreateTaskMutationVariables>;
export const UpdateTaskDocument = new TypedDocumentString(`
    mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {
  updateTask(id: $id, input: $input) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateTaskMutation, UpdateTaskMutationVariables>;
export const ChangeTaskStageDocument = new TypedDocumentString(`
    mutation ChangeTaskStage($input: ChangeTaskStageInput!) {
  changeTaskStage(input: $input) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<ChangeTaskStageMutation, ChangeTaskStageMutationVariables>;
export const SetTaskAssigneesDocument = new TypedDocumentString(`
    mutation SetTaskAssignees($taskId: ID!, $assigneeIds: [ID!]!) {
  setTaskAssignees(taskId: $taskId, assigneeIds: $assigneeIds) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SetTaskAssigneesMutation, SetTaskAssigneesMutationVariables>;
export const SetTaskWikiReferencesDocument = new TypedDocumentString(`
    mutation SetTaskWikiReferences($taskId: ID!, $wikiIds: [ID!]!) {
  setTaskWikiReferences(taskId: $taskId, wikiIds: $wikiIds) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SetTaskWikiReferencesMutation, SetTaskWikiReferencesMutationVariables>;
export const AddTaskWikiReferenceDocument = new TypedDocumentString(`
    mutation AddTaskWikiReference($taskId: ID!, $wikiId: ID!) {
  addTaskWikiReference(taskId: $taskId, wikiId: $wikiId) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<AddTaskWikiReferenceMutation, AddTaskWikiReferenceMutationVariables>;
export const SetTaskCredentialReferencesDocument = new TypedDocumentString(`
    mutation SetTaskCredentialReferences($taskId: ID!, $credentialIds: [ID!]!) {
  setTaskCredentialReferences(taskId: $taskId, credentialIds: $credentialIds) {
    ...TaskFields
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<SetTaskCredentialReferencesMutation, SetTaskCredentialReferencesMutationVariables>;
export const DeleteTaskDocument = new TypedDocumentString(`
    mutation DeleteTask($id: ID!) {
  deleteTask(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteTaskMutation, DeleteTaskMutationVariables>;
export const TaskChangedDocument = new TypedDocumentString(`
    subscription TaskChanged($operationId: ID!) {
  taskChanged(operationId: $operationId) {
    action
    taskId
    operationId
    task {
      ...TaskFields
    }
  }
}
    fragment TaskFields on Task {
  id
  rev
  operationId
  name
  description
  riskScore
  riskDescription
  profitScore
  profitDescription
  stage
  status
  summary
  assignees {
    id
    username
  }
  wikiReferences {
    id
    title
    emoji
  }
  credentialReferences {
    id
    name
    type
  }
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  deletedAt
  doneAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<TaskChangedSubscription, TaskChangedSubscriptionVariables>;
export const TimelineBucketsDocument = new TypedDocumentString(`
    query TimelineBuckets($operationId: ID!, $granularity: TimelineGranularity = DAY, $timezone: String!, $from: String, $to: String, $types: [String!], $actorIds: [ID!]) {
  timelineBuckets(
    operationId: $operationId
    granularity: $granularity
    timezone: $timezone
    from: $from
    to: $to
    types: $types
    actorIds: $actorIds
  ) {
    bucketStart
    count
    topicCounts {
      topic
      subjectKind
      count
      emoji
      icon
      color
    }
  }
}
    `) as unknown as TypedDocumentString<TimelineBucketsQuery, TimelineBucketsQueryVariables>;
export const TimelineEventsByDayDocument = new TypedDocumentString(`
    query TimelineEventsByDay($operationId: ID!, $date: DateTime!, $timezone: String!, $granularity: TimelineGranularity = DAY, $types: [String!], $actorIds: [ID!], $first: Int = 100, $after: String) {
  timelineEventsByDay(
    operationId: $operationId
    date: $date
    timezone: $timezone
    granularity: $granularity
    types: $types
    actorIds: $actorIds
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...TimelineEventFields
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
  }
}
    fragment TimelineEventFields on TimelineEvent {
  id
  operationId
  topic
  subjectKind
  subjectId
  subjectName
  occurredAt
  metadata
  actor {
    id
    username
  }
  actorKind
  actorLabel
}`) as unknown as TypedDocumentString<TimelineEventsByDayQuery, TimelineEventsByDayQueryVariables>;
export const TimelineEventAddedDocument = new TypedDocumentString(`
    subscription TimelineEventAdded($operationId: ID!) {
  timelineEventAdded(operationId: $operationId) {
    ...TimelineEventFields
  }
}
    fragment TimelineEventFields on TimelineEvent {
  id
  operationId
  topic
  subjectKind
  subjectId
  subjectName
  occurredAt
  metadata
  actor {
    id
    username
  }
  actorKind
  actorLabel
}`) as unknown as TypedDocumentString<TimelineEventAddedSubscription, TimelineEventAddedSubscriptionVariables>;
export const CreateCustomTimelineEventDocument = new TypedDocumentString(`
    mutation CreateCustomTimelineEvent($operationId: ID!, $input: CreateCustomTimelineEventInput!) {
  createCustomTimelineEvent(operationId: $operationId, input: $input) {
    ...TimelineEventFields
  }
}
    fragment TimelineEventFields on TimelineEvent {
  id
  operationId
  topic
  subjectKind
  subjectId
  subjectName
  occurredAt
  metadata
  actor {
    id
    username
  }
  actorKind
  actorLabel
}`) as unknown as TypedDocumentString<CreateCustomTimelineEventMutation, CreateCustomTimelineEventMutationVariables>;
export const UpdateCustomTimelineEventDocument = new TypedDocumentString(`
    mutation UpdateCustomTimelineEvent($id: ID!, $input: UpdateCustomTimelineEventInput!) {
  updateCustomTimelineEvent(id: $id, input: $input) {
    ...TimelineEventFields
  }
}
    fragment TimelineEventFields on TimelineEvent {
  id
  operationId
  topic
  subjectKind
  subjectId
  subjectName
  occurredAt
  metadata
  actor {
    id
    username
  }
  actorKind
  actorLabel
}`) as unknown as TypedDocumentString<UpdateCustomTimelineEventMutation, UpdateCustomTimelineEventMutationVariables>;
export const DeleteCustomTimelineEventDocument = new TypedDocumentString(`
    mutation DeleteCustomTimelineEvent($id: ID!) {
  deleteCustomTimelineEvent(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteCustomTimelineEventMutation, DeleteCustomTimelineEventMutationVariables>;
export const MeDocument = new TypedDocumentString(`
    query Me {
  me {
    ...UserFields
    hiddenIdentities
    skillDownloadedVersion
    skillDownloadedAt
    skillUpdateSnoozedVersion
    completedGuides
    frequentIcons
    recentOperations {
      id
      name
      description
    }
  }
}
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<MeQuery, MeQueryVariables>;
export const CompleteGuideDocument = new TypedDocumentString(`
    mutation CompleteGuide($guide: String!) {
  completeGuide(guide: $guide) {
    id
    completedGuides
  }
}
    `) as unknown as TypedDocumentString<CompleteGuideMutation, CompleteGuideMutationVariables>;
export const RecordIconUseDocument = new TypedDocumentString(`
    mutation RecordIconUse($name: String!) {
  recordIconUse(name: $name) {
    id
    frequentIcons
  }
}
    `) as unknown as TypedDocumentString<RecordIconUseMutation, RecordIconUseMutationVariables>;
export const TouchRecentOperationDocument = new TypedDocumentString(`
    mutation TouchRecentOperation($operationId: ID!) {
  touchRecentOperation(operationId: $operationId) {
    id
    recentOperations {
      id
      name
      description
    }
  }
}
    `) as unknown as TypedDocumentString<TouchRecentOperationMutation, TouchRecentOperationMutationVariables>;
export const ImportLocalPreferencesDocument = new TypedDocumentString(`
    mutation ImportLocalPreferences($input: ImportLocalPreferencesInput!) {
  importLocalPreferences(input: $input) {
    id
    frequentIcons
    recentOperations {
      id
      name
      description
    }
  }
}
    `) as unknown as TypedDocumentString<ImportLocalPreferencesMutation, ImportLocalPreferencesMutationVariables>;
export const UserDocument = new TypedDocumentString(`
    query User($id: ID!) {
  user(id: $id) {
    ...UserFields
  }
}
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UserQuery, UserQueryVariables>;
export const UsersDocument = new TypedDocumentString(`
    query Users($search: String, $sortBy: UserSortField, $sortDirection: SortDirection, $first: Int, $after: String) {
  users(
    search: $search
    sortBy: $sortBy
    sortDirection: $sortDirection
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...UserFields
        apiKey {
          ...APIKeyFields
        }
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    totalCount
  }
}
    fragment APIKeyFields on APIKey {
  id
  keyId
  enabled
  readOnly
  expiresAt
  lastUsedAt
  createdAt
  updatedAt
}
fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UsersQuery, UsersQueryVariables>;
export const CreateUserDocument = new TypedDocumentString(`
    mutation CreateUser($input: CreateUserInput!) {
  createUser(input: $input) {
    ...UserFields
  }
}
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<CreateUserMutation, CreateUserMutationVariables>;
export const UpdateUserDocument = new TypedDocumentString(`
    mutation UpdateUser($id: ID!, $input: UpdateUserInput!) {
  updateUser(id: $id, input: $input) {
    ...UserFields
  }
}
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UpdateUserMutation, UpdateUserMutationVariables>;
export const DeleteUserDocument = new TypedDocumentString(`
    mutation DeleteUser($id: ID!) {
  deleteUser(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteUserMutation, DeleteUserMutationVariables>;
export const SetHiddenIdentitiesDocument = new TypedDocumentString(`
    mutation SetHiddenIdentities($names: [String!]!) {
  setHiddenIdentities(names: $names) {
    id
    hiddenIdentities
  }
}
    `) as unknown as TypedDocumentString<SetHiddenIdentitiesMutation, SetHiddenIdentitiesMutationVariables>;
export const UserChangedDocument = new TypedDocumentString(`
    subscription UserChanged {
  userChanged {
    action
    userId
    username
    user {
      ...UserFields
    }
  }
}
    fragment UserFields on User {
  id
  username
  roles
  active
  authSource
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<UserChangedSubscription, UserChangedSubscriptionVariables>;
export const VpnTunnelsDocument = new TypedDocumentString(`
    query VPNTunnels($operationId: ID, $search: String, $first: Int, $after: String) {
  vpnTunnels(
    operationId: $operationId
    search: $search
    first: $first
    after: $after
  ) {
    edges {
      node {
        ...VPNTunnelFields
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
    fragment VPNTunnelFields on VPNTunnel {
  id
  operationId
  operationName
  routes
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  clients
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<VpnTunnelsQuery, VpnTunnelsQueryVariables>;
export const VpnTunnelChangedDocument = new TypedDocumentString(`
    subscription VPNTunnelChanged($operationId: ID) {
  vpnTunnelChanged(operationId: $operationId) {
    action
    id
    operationId
    tunnel {
      ...VPNTunnelFields
    }
  }
}
    fragment VPNTunnelFields on VPNTunnel {
  id
  operationId
  operationName
  routes
  sessionId
  sessionNumber
  taskId
  openedBy
  openedByName
  openedAt
  listening
  clients
  open
  streams
  stopsAt
}`) as unknown as TypedDocumentString<VpnTunnelChangedSubscription, VpnTunnelChangedSubscriptionVariables>;
export const WikiDocumentTreeDocument = new TypedDocumentString(`
    query WikiDocumentTree($operationId: ID!) {
  wikiDocumentTree(operationId: $operationId) {
    ...WikiDocumentTreeFields
  }
}
    fragment WikiDocumentTreeFields on WikiDocument {
  id
  operationId
  parentDocumentId
  title
  emoji
  icon
  color
  sortOrder
  childCount
  hasContent
  kind
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  lastUpdatedAt
  updatedAt
}`) as unknown as TypedDocumentString<WikiDocumentTreeQuery, WikiDocumentTreeQueryVariables>;
export const WikiTemplatesDocument = new TypedDocumentString(`
    query WikiTemplates($operationId: ID!) {
  wikiTemplates(operationId: $operationId) {
    ...WikiDocumentTreeFields
  }
}
    fragment WikiDocumentTreeFields on WikiDocument {
  id
  operationId
  parentDocumentId
  title
  emoji
  icon
  color
  sortOrder
  childCount
  hasContent
  kind
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  lastUpdatedAt
  updatedAt
}`) as unknown as TypedDocumentString<WikiTemplatesQuery, WikiTemplatesQueryVariables>;
export const WikiDocumentMarkdownDocument = new TypedDocumentString(`
    query WikiDocumentMarkdown($id: ID!) {
  wikiDocumentMarkdown(id: $id)
}
    `) as unknown as TypedDocumentString<WikiDocumentMarkdownQuery, WikiDocumentMarkdownQueryVariables>;
export const WikiDrawingSceneDocument = new TypedDocumentString(`
    query WikiDrawingScene($id: ID!) {
  wikiDrawingScene(id: $id)
}
    `) as unknown as TypedDocumentString<WikiDrawingSceneQuery, WikiDrawingSceneQueryVariables>;
export const WikiDocumentChildrenDocument = new TypedDocumentString(`
    query WikiDocumentChildren($operationId: ID!, $parentDocumentId: ID) {
  wikiDocumentChildren(
    operationId: $operationId
    parentDocumentId: $parentDocumentId
  ) {
    ...WikiDocumentTreeFields
  }
}
    fragment WikiDocumentTreeFields on WikiDocument {
  id
  operationId
  parentDocumentId
  title
  emoji
  icon
  color
  sortOrder
  childCount
  hasContent
  kind
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  lastUpdatedAt
  updatedAt
}`) as unknown as TypedDocumentString<WikiDocumentChildrenQuery, WikiDocumentChildrenQueryVariables>;
export const WikiDocumentTreeRevealPathDocument = new TypedDocumentString(`
    query WikiDocumentTreeRevealPath($documentId: ID!) {
  wikiDocumentTreeRevealPath(documentId: $documentId) {
    ...WikiDocumentTreeFields
  }
}
    fragment WikiDocumentTreeFields on WikiDocument {
  id
  operationId
  parentDocumentId
  title
  emoji
  icon
  color
  sortOrder
  childCount
  hasContent
  kind
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  lastUpdatedAt
  updatedAt
}`) as unknown as TypedDocumentString<WikiDocumentTreeRevealPathQuery, WikiDocumentTreeRevealPathQueryVariables>;
export const WikiDocumentDescendantIdsDocument = new TypedDocumentString(`
    query WikiDocumentDescendantIds($documentId: ID!) {
  wikiDocumentDescendantIds(documentId: $documentId)
}
    `) as unknown as TypedDocumentString<WikiDocumentDescendantIdsQuery, WikiDocumentDescendantIdsQueryVariables>;
export const WikiDocumentTrashCountDocument = new TypedDocumentString(`
    query WikiDocumentTrashCount($operationId: ID!) {
  wikiDocumentTrashCount(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<WikiDocumentTrashCountQuery, WikiDocumentTrashCountQueryVariables>;
export const WikiDocumentDocument = new TypedDocumentString(`
    query WikiDocument($id: ID!) {
  wikiDocument(id: $id) {
    ...WikiDocumentFields
  }
}
    fragment WikiDocumentFields on WikiDocument {
  id
  operationId
  parentDocumentId
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
  title
  kind
  content
  emoji
  color
  icon
  sortOrder
  isTemplate
  sourceTemplateId
  checklistTotal
  checklistRequired
  checklistAnswered
  pageType
  tags
  status
  createdBy {
    id
    username
  }
  lastUpdatedBy {
    id
    username
  }
  lastUpdatedAt
  lastBackupAt
  createdAt
  updatedAt
}`) as unknown as TypedDocumentString<WikiDocumentQuery, WikiDocumentQueryVariables>;
export const WikiRecentDocumentsDocument = new TypedDocumentString(`
    query WikiRecentDocuments($operationId: ID!, $sortBy: WikiDocumentSortField, $first: Int, $after: String) {
  wikiDocuments(
    operationId: $operationId
    sortBy: $sortBy
    first: $first
    after: $after
  ) {
    edges {
      node {
        id
        title
        emoji
        icon
        color
        kind
        parentDocumentId
        ancestors {
          id
          title
          emoji
          icon
          color
          kind
          isDeleted
        }
        createdAt
        updatedAt
        lastUpdatedAt
        createdBy {
          id
          username
        }
        lastUpdatedBy {
          id
          username
        }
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
    `) as unknown as TypedDocumentString<WikiRecentDocumentsQuery, WikiRecentDocumentsQueryVariables>;
export const WikiSearchDocument = new TypedDocumentString(`
    query WikiSearch($operationId: ID!, $scope: ID, $query: String!, $first: Int, $after: String) {
  wikiSearch(
    operationId: $operationId
    scope: $scope
    query: $query
    first: $first
    after: $after
  ) {
    hits: nodes {
      document {
        id
        title
        emoji
        icon
        color
        kind
        parentDocumentId
        ancestors {
          id
          title
          emoji
          icon
          color
          kind
          isDeleted
        }
        createdBy {
          id
          username
        }
      }
      snippet
      matchRanges {
        start
        end
      }
      score
    }
    total: totalCount
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}
    `) as unknown as TypedDocumentString<WikiSearchQuery, WikiSearchQueryVariables>;
export const WikiDocumentLiteDocument = new TypedDocumentString(`
    query WikiDocumentLite($id: ID!) {
  wikiDocument(id: $id) {
    ...WikiDocumentLiteFields
  }
}
    fragment WikiDocumentLiteFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  isTemplate
  deletedAt
}`) as unknown as TypedDocumentString<WikiDocumentLiteQuery, WikiDocumentLiteQueryVariables>;
export const WikiDocumentPreviewDocument = new TypedDocumentString(`
    query WikiDocumentPreview($id: ID!, $excerptLength: Int) {
  wikiDocument(id: $id) {
    ...WikiDocumentLiteFields
    excerpt(maxLength: $excerptLength)
    hasContent
    kind
    childCount
    updatedAt
    ancestors {
      id
      title
      emoji
      icon
      color
      isDeleted
    }
  }
}
    fragment WikiDocumentLiteFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  isTemplate
  deletedAt
}`) as unknown as TypedDocumentString<WikiDocumentPreviewQuery, WikiDocumentPreviewQueryVariables>;
export const WikiDocumentBacklinksDocument = new TypedDocumentString(`
    query WikiDocumentBacklinks($documentId: ID!) {
  wikiDocumentBacklinks(documentId: $documentId) {
    ...WikiDocumentBacklinkFields
  }
}
    fragment WikiDocumentBacklinkFields on WikiDocument {
  id
  title
  emoji
  icon
  color
  kind
  updatedAt
  ancestors {
    id
    title
    emoji
    icon
    color
    kind
    isDeleted
  }
}`) as unknown as TypedDocumentString<WikiDocumentBacklinksQuery, WikiDocumentBacklinksQueryVariables>;
export const WikiDocumentTrashDocument = new TypedDocumentString(`
    query WikiDocumentTrash($operationId: ID!, $first: Int, $after: String) {
  wikiDocumentTrash(operationId: $operationId, first: $first, after: $after) {
    edges {
      node {
        id
        title
        emoji
        icon
        color
        kind
        deletedAt
        deletedBy {
          id
          username
        }
        createdAt
        ancestors {
          id
          title
          emoji
          icon
          color
          kind
          isDeleted
        }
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
    `) as unknown as TypedDocumentString<WikiDocumentTrashQuery, WikiDocumentTrashQueryVariables>;
export const WikiDocumentBackupsDocument = new TypedDocumentString(`
    query WikiDocumentBackups($documentId: ID!, $first: Int, $after: String) {
  wikiDocumentBackups(documentId: $documentId, first: $first, after: $after) {
    edges {
      node {
        ...WikiDocumentBackupListFields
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
    fragment WikiDocumentBackupListFields on WikiDocumentBackup {
  id
  documentId
  title
  trigger
  description
  contentLength
  createdBy {
    id
    username
  }
  createdAt
}`) as unknown as TypedDocumentString<WikiDocumentBackupsQuery, WikiDocumentBackupsQueryVariables>;
export const WikiDocumentBackupDetailDocument = new TypedDocumentString(`
    query WikiDocumentBackupDetail($id: ID!) {
  wikiDocumentBackup(id: $id) {
    ...WikiDocumentBackupDetailFields
  }
}
    fragment WikiDocumentBackupDetailFields on WikiDocumentBackup {
  id
  documentId
  title
  kind
  content
  contentLength
  trigger
  description
  createdBy {
    id
    username
  }
  createdAt
}`) as unknown as TypedDocumentString<WikiDocumentBackupDetailQuery, WikiDocumentBackupDetailQueryVariables>;
export const WikiDocumentPresenceDocument = new TypedDocumentString(`
    query WikiDocumentPresence($documentId: ID!) {
  wikiDocumentPresence(documentId: $documentId) {
    documentId
    activeEditors {
      userId
      username
      connectedAt
    }
  }
}
    `) as unknown as TypedDocumentString<WikiDocumentPresenceQuery, WikiDocumentPresenceQueryVariables>;
export const WikiDocumentHistoryDocument = new TypedDocumentString(`
    query WikiDocumentHistory($operationId: ID!, $first: Int, $after: String) {
  wikiDocumentHistory(operationId: $operationId, first: $first, after: $after) {
    edges {
      node {
        ...WikiDocumentVisitListFields
      }
    }
    totalCount
  }
}
    fragment WikiDocumentVisitListFields on WikiDocumentVisit {
  id
  visitedAt
  document {
    id
    title
    emoji
    icon
    color
    kind
    ancestors {
      id
      title
      emoji
      icon
      color
      kind
      isDeleted
    }
  }
}`) as unknown as TypedDocumentString<WikiDocumentHistoryQuery, WikiDocumentHistoryQueryVariables>;
export const CreateWikiDocumentDocument = new TypedDocumentString(`
    mutation CreateWikiDocument($operationId: ID!, $input: CreateWikiDocumentInput!) {
  createWikiDocument(operationId: $operationId, input: $input) {
    id
    operationId
    title
    emoji
    color
    icon
    sortOrder
    parentDocumentId
    pageType
    tags
    status
    createdBy {
      id
      username
    }
    createdAt
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<CreateWikiDocumentMutation, CreateWikiDocumentMutationVariables>;
export const UpdateWikiDocumentDocument = new TypedDocumentString(`
    mutation UpdateWikiDocument($id: ID!, $input: UpdateWikiDocumentInput!) {
  updateWikiDocument(id: $id, input: $input) {
    id
    title
    emoji
    color
    icon
    sortOrder
    parentDocumentId
    pageType
    tags
    status
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<UpdateWikiDocumentMutation, UpdateWikiDocumentMutationVariables>;
export const ReorderWikiDocumentSiblingsDocument = new TypedDocumentString(`
    mutation ReorderWikiDocumentSiblings($input: ReorderWikiDocumentSiblingsInput!) {
  reorderWikiDocumentSiblings(input: $input) {
    id
    sortOrder
    parentDocumentId
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<ReorderWikiDocumentSiblingsMutation, ReorderWikiDocumentSiblingsMutationVariables>;
export const DeleteWikiDocumentDocument = new TypedDocumentString(`
    mutation DeleteWikiDocument($id: ID!) {
  deleteWikiDocument(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteWikiDocumentMutation, DeleteWikiDocumentMutationVariables>;
export const DuplicateWikiDocumentDocument = new TypedDocumentString(`
    mutation DuplicateWikiDocument($id: ID!, $withChildren: Boolean) {
  duplicateWikiDocument(id: $id, withChildren: $withChildren) {
    id
    operationId
    title
    emoji
    color
    icon
    sortOrder
    parentDocumentId
    createdAt
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<DuplicateWikiDocumentMutation, DuplicateWikiDocumentMutationVariables>;
export const SetWikiDocumentTemplateDocument = new TypedDocumentString(`
    mutation SetWikiDocumentTemplate($id: ID!, $isTemplate: Boolean!) {
  setWikiDocumentTemplate(id: $id, isTemplate: $isTemplate) {
    id
    operationId
    title
    emoji
    icon
    color
    sortOrder
    parentDocumentId
    isTemplate
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<SetWikiDocumentTemplateMutation, SetWikiDocumentTemplateMutationVariables>;
export const InstantiateTemplateDocument = new TypedDocumentString(`
    mutation InstantiateTemplate($templateId: ID!, $targetOperationId: ID!, $parentDocumentId: ID, $title: String, $emoji: String, $icon: String, $color: String) {
  instantiateTemplate(
    templateId: $templateId
    targetOperationId: $targetOperationId
    parentDocumentId: $parentDocumentId
    title: $title
    emoji: $emoji
    icon: $icon
    color: $color
  ) {
    id
    operationId
    title
    emoji
    color
    icon
    sortOrder
    parentDocumentId
    isTemplate
    sourceTemplateId
    checklistTotal
    checklistRequired
    checklistAnswered
    createdAt
    updatedAt
  }
}
    `) as unknown as TypedDocumentString<InstantiateTemplateMutation, InstantiateTemplateMutationVariables>;
export const RestoreWikiDocumentDocument = new TypedDocumentString(`
    mutation RestoreWikiDocument($id: ID!, $cascade: Boolean) {
  restoreWikiDocument(id: $id, cascade: $cascade) {
    id
    operationId
    title
    emoji
    icon
    color
    sortOrder
    parentDocumentId
  }
}
    `) as unknown as TypedDocumentString<RestoreWikiDocumentMutation, RestoreWikiDocumentMutationVariables>;
export const WikiDocumentTrashedDescendantsDocument = new TypedDocumentString(`
    query WikiDocumentTrashedDescendants($documentId: ID!) {
  wikiDocumentTrashedDescendants(documentId: $documentId) {
    id
    title
    emoji
    icon
    color
    kind
  }
}
    `) as unknown as TypedDocumentString<WikiDocumentTrashedDescendantsQuery, WikiDocumentTrashedDescendantsQueryVariables>;
export const PermanentlyDeleteWikiDocumentDocument = new TypedDocumentString(`
    mutation PermanentlyDeleteWikiDocument($id: ID!) {
  permanentlyDeleteWikiDocument(id: $id)
}
    `) as unknown as TypedDocumentString<PermanentlyDeleteWikiDocumentMutation, PermanentlyDeleteWikiDocumentMutationVariables>;
export const EmptyWikiDocumentTrashDocument = new TypedDocumentString(`
    mutation EmptyWikiDocumentTrash($operationId: ID!) {
  emptyWikiDocumentTrash(operationId: $operationId)
}
    `) as unknown as TypedDocumentString<EmptyWikiDocumentTrashMutation, EmptyWikiDocumentTrashMutationVariables>;
export const CreateWikiDocumentBackupDocument = new TypedDocumentString(`
    mutation CreateWikiDocumentBackup($documentId: ID!, $description: String) {
  createWikiDocumentBackup(documentId: $documentId, description: $description) {
    id
    documentId
    title
    trigger
    description
    createdBy {
      id
      username
    }
    createdAt
  }
}
    `) as unknown as TypedDocumentString<CreateWikiDocumentBackupMutation, CreateWikiDocumentBackupMutationVariables>;
export const RestoreWikiDocumentBackupDocument = new TypedDocumentString(`
    mutation RestoreWikiDocumentBackup($documentId: ID!, $backupId: ID!) {
  restoreWikiDocumentBackup(documentId: $documentId, backupId: $backupId) {
    id
    title
    content
  }
}
    `) as unknown as TypedDocumentString<RestoreWikiDocumentBackupMutation, RestoreWikiDocumentBackupMutationVariables>;
export const DeleteWikiDocumentBackupDocument = new TypedDocumentString(`
    mutation DeleteWikiDocumentBackup($id: ID!) {
  deleteWikiDocumentBackup(id: $id)
}
    `) as unknown as TypedDocumentString<DeleteWikiDocumentBackupMutation, DeleteWikiDocumentBackupMutationVariables>;
export const TrackWikiDocumentVisitDocument = new TypedDocumentString(`
    mutation TrackWikiDocumentVisit($documentId: ID!) {
  trackWikiDocumentVisit(documentId: $documentId) {
    id
    visitedAt
  }
}
    `) as unknown as TypedDocumentString<TrackWikiDocumentVisitMutation, TrackWikiDocumentVisitMutationVariables>;
export const WikiDocumentChangedDocument = new TypedDocumentString(`
    subscription WikiDocumentChanged($operationId: ID!) {
  wikiDocumentChanged(operationId: $operationId) {
    action
    documentId
    operationId
    parentDocumentId
    previousParentDocumentId
  }
}
    `) as unknown as TypedDocumentString<WikiDocumentChangedSubscription, WikiDocumentChangedSubscriptionVariables>;
export const WikiDocumentPresenceChangedDocument = new TypedDocumentString(`
    subscription WikiDocumentPresenceChanged($operationId: ID!) {
  wikiDocumentPresenceChanged(operationId: $operationId) {
    documentId
    operationId
    userId
    username
    action
  }
}
    `) as unknown as TypedDocumentString<WikiDocumentPresenceChangedSubscription, WikiDocumentPresenceChangedSubscriptionVariables>;