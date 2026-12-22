import {
  fieldHints,
  formValues,
  jsonFieldValues,
  readFieldValues,
} from "@/components/modules/management/field-json"
import {
  childPointer,
  formatJson,
  isRecord,
  parseJson,
  sameJSON,
  textOf,
  type JsonHints,
  type JsonKeyHint,
  type JsonProblem,
} from "@/lib/json-edit"
import {
  acceptsSummary,
  checkBuild,
  connectionDraft,
  defaultCommands,
  derivedPlatformOf,
  draftsFor,
  effectiveKind,
  fileInputBinding,
  isBundleTarget,
  paramFields,
  settingFields,
  pickedCommands,
  targetCommands,
  offPlatform,
  targetFields,
  type BuildForm,
  type CandidateBuild,
  type ChannelKind,
  type FactoryKind,
  type FileLike,
  type FormInput,
  type InputBinding,
  type InputBindingJSON,
  type PersistedChoice,
  type Target,
  type TargetInput,
} from "./build-values"
import {
  DEFAULT_FAILOVER,
  readConnectionFailover,
  readFailover,
  type ConnectionFailover,
  type FailoverPolicy,
} from "./failover-values"
import { DEFAULT_MAX_TASKS, MAX_TASKS_LIMIT, parseMaxTasks } from "@/components/minion-sessions/max-tasks-values"

// A new build as the build modal's JSON tab edits it: what createBuild takes,
// every value listed with the one the build will use, the factory's or the
// channel's default where none is set, as the form shows it (the rules are
// modules/management/field-json.ts'). A value at its default, or empty, is
// left to the server's default, which core does for null, "" and [] anyway.
//
//   { "factory": { "module_name": "bob", "schema_version": 1 },
//     "description": "…", "target": "dummy", "platform": "any/any",
//     "commands": ["sleep", "exit", "hello"],
//     "values": { "greeting": "hello from BOB" },
//     "connections": [
//       { "channel": "http", "name": "", "description": "",
//         "settings": { "base_url": "https://…" }, "values": { "method": "POST" } } ] }
//
// "failover" is how the minion moves between its connections on its own
// ({enabled, fail_after, fail_for, wrap, cycle_pause, failback_after}; keys
// left out take the defaults), and a connection's "failover" its own
// ({auto, fail_after}).
//
// "max_tasks", for a factory whose minions take a limit: how many tasks the
// minion runs at once, 0 to 64 (left out: 5); its sessions change it live.
//
// "compression", for a factory whose minions inflate packed items: whether
// the build packs its messages (left out: true).
//
// "unique_error_codes", for a factory whose minions take their exit codes
// per build: whether core draws the build's own (left out: true).
//
// "persisted_session", for a factory whose minions claim persisted sessions:
// false (none), true (a new one, reserved with the build), or an existing
// session's id, which the minion takes over.
//
// "factory" says what builds it and stays as it is. "commands" are what the
// minion can do, by id: the target's required ones stay in, and leaving the
// list out takes the target's defaults. A connection's "settings" are its
// channel's connection settings, its "values" the factory's parameters for
// that channel.

/** A connection as the JSON tab and the form share it; settings and values hold set ones only. */
export interface ConnectionDocument {
  moduleName: string
  /** The connection kind; "" for the default. */
  kind: string
  name: string
  description: string
  settings: Record<string, unknown>
  values: Record<string, unknown>
  failover?: ConnectionFailover
}

/** One input item as the JSON tab's BuildDocument holds it. */
export type DocumentInputItem =
  | { source: "build"; buildId: string; filename?: string }
  | { source: "file"; fileId: string; filename?: string; platform?: string; metadata?: Record<string, unknown> }

/** What the JSON tab and the form share; values hold set ones only. */
export interface BuildDocument {
  description: string
  target: string
  platform: string
  /** Bound source builds or files by input slot key, when the target declares inputs. */
  inputs?: Record<string, DocumentInputItem[]>
  /** The commands listed that the target has, as listed. */
  commands: string[]
  values: Record<string, unknown>
  connections: ConnectionDocument[]
  failover: FailoverPolicy
  /** How many tasks at once, typed text that does not read kept as typed; absent where the factory has none. */
  maxTasks?: number | string
  /** Whether the build packs its messages; absent where the factory has none, or the JSON leaves it out (on). */
  compression?: boolean
  /** Whether core draws the build's own exit codes; absent where the factory has none, or the JSON leaves it out (on). */
  uniqueErrorCodes?: boolean
  /** Whether the build includes the runtime command loader; absent where the target has none, or the JSON leaves it out (on). */
  commandLoader?: boolean
  /** The persisted session; absent where the factory has none, or the JSON leaves it out. */
  persisted?: PersistedChoice
}

/** The parts the JSON tab locks. */
export const BUILD_JSON_LOCKED: readonly string[] = ["/factory"]

const KEYS = [
  "factory",
  "description",
  "target",
  "platform",
  "inputs",
  "commands",
  "values",
  "connections",
  "failover",
  "max_tasks",
  "compression",
  "unique_error_codes",
  "command_loader",
  "persisted_session",
]
const CONNECTION_KEYS = ["channel", "kind", "name", "description", "settings", "values", "failover"]

/**
 * A connection's settings and the factory's values for it: those of its
 * kind, or of the first the target and the channel both support when it
 * names none.
 */
function connectionFields(
  kind: FactoryKind,
  channels: ReadonlyMap<string, ChannelKind>,
  target: Target | undefined,
  c: { moduleName: string; kind: string },
) {
  const ch = channels.get(c.moduleName)
  const connKind = effectiveKind(c, target, ch)
  return { settings: settingFields(ch, connKind), values: paramFields(kind, c.moduleName, connKind) }
}

function jsonInputObject(
  target: Target | undefined,
  inputs: Record<string, readonly DocumentInputItem[]> | undefined,
  withDefaults: boolean,
): Record<string, InputBindingJSON | InputBindingJSON[]> | null {
  if (!target || target.inputs.length === 0) return null
  const out: Record<string, InputBindingJSON | InputBindingJSON[]> = {}
  for (const slot of target.inputs) {
    const items = inputs?.[slot.key] ?? []
    const list: InputBindingJSON[] = items.map((item) => {
      const fn = item.filename?.trim()
      if (item.source === "build") return fn ? { build_id: item.buildId, filename: fn } : item.buildId
      const meta = withDefaults
        ? jsonFieldValues(slot.fileMetadata, item.metadata ?? {})
        : (item.metadata ?? {})
      return {
        file_id: item.fileId,
        ...(fn ? { filename: fn } : {}),
        ...(item.platform ? { platform: item.platform } : {}),
        ...(Object.keys(meta).length > 0 ? { metadata: meta } : {}),
      }
    })
    if (list.length === 0) continue
    out[slot.key] = slot.multiple ? list : list[0]
  }
  return out
}

/** The JSON tab's text for a build of kind. */
export function buildJson(kind: FactoryKind, channels: ReadonlyMap<string, ChannelKind>, doc: BuildDocument): string {
  const target = kind.targets.find((t) => t.id === doc.target)
  const inputs = jsonInputObject(target, doc.inputs, true)
  if (isBundleTarget(target)) {
    return formatJson({
      factory: { module_name: kind.name, schema_version: kind.version },
      description: doc.description,
      target: doc.target,
      platform: doc.platform,
      inputs: inputs ?? {},
      values: jsonFieldValues(targetFields(kind, target, doc.platform), doc.values),
    })
  }
  return formatJson({
    factory: { module_name: kind.name, schema_version: kind.version },
    description: doc.description,
    target: doc.target,
    platform: doc.platform,
    ...(inputs !== null ? { inputs } : {}),
    commands: doc.commands,
    values: jsonFieldValues(targetFields(kind, target, doc.platform), doc.values),
    connections: doc.connections.map((c) => {
      const fields = connectionFields(kind, channels, target, c)
      return {
        channel: c.moduleName,
        ...(c.kind ? { kind: c.kind } : {}),
        name: c.name,
        description: c.description,
        settings: jsonFieldValues(fields.settings, c.settings),
        values: jsonFieldValues(fields.values, c.values),
        ...(c.failover ? { failover: c.failover } : {}),
      }
    }),
    failover: doc.failover,
    ...(doc.maxTasks !== undefined ? { max_tasks: doc.maxTasks } : {}),
    ...(doc.compression !== undefined ? { compression: doc.compression } : {}),
    ...(doc.uniqueErrorCodes !== undefined ? { unique_error_codes: doc.uniqueErrorCodes } : {}),
    ...(doc.commandLoader !== undefined ? { command_loader: doc.commandLoader } : {}),
    ...(doc.persisted ? { persisted_session: persistedJson(doc.persisted) } : {}),
  })
}

function persistedJson(c: PersistedChoice): boolean | string {
  return c.kind === "same" ? c.id : c.kind === "new"
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** "persisted_session" read back; undefined when absent. */
function readPersisted(raw: unknown, at: (path: string, message: string) => void): PersistedChoice | undefined {
  if (raw === undefined) return undefined
  if (raw === false || raw === null) return { kind: "off" }
  if (raw === true) return { kind: "new" }
  if (typeof raw === "string" && UUID.test(raw)) return { kind: "same", id: raw.toLowerCase() }
  at("/persisted_session", "false, true (a new session) or a session id")
  return undefined
}

function documentInputsFromForm(
  target: Target | undefined,
  inputs: Record<string, readonly InputBinding[]>,
): Record<string, DocumentInputItem[]> {
  const out: Record<string, DocumentInputItem[]> = {}
  for (const slot of target?.inputs ?? []) {
    out[slot.key] = (inputs[slot.key] ?? []).map((item): DocumentInputItem => {
      const fn = item.filename?.trim()
      return item.source === "build"
        ? { source: "build", buildId: item.buildId, ...(fn ? { filename: fn } : {}) }
        : {
            source: "file",
            fileId: item.fileId,
            ...(fn ? { filename: fn } : {}),
            ...(item.platform ? { platform: item.platform } : {}),
            ...(slot.fileMetadata.length > 0 ? { metadata: formValues(slot.fileMetadata, item.metadata ?? {}) } : {}),
          }
    })
  }
  return out
}

function formInputsFromDocument(
  target: Target | undefined,
  inputs: Record<string, readonly DocumentInputItem[]> | undefined,
): Record<string, InputBinding[]> {
  const out: Record<string, InputBinding[]> = {}
  for (const slot of target?.inputs ?? []) {
    const items = (inputs?.[slot.key] ?? []).map((item): InputBinding =>
      item.source === "build"
        ? { source: "build", buildId: item.buildId, ...(item.filename ? { filename: item.filename } : {}) }
        : fileInputBinding(slot, item.fileId, item.platform, item.metadata, item.filename),
    )
    out[slot.key] = slot.multiple ? items : items.slice(0, 1)
  }
  return out
}

/** The form as the JSON tab's document: what it holds, typed text that does not parse kept as typed. */
export function formDocument(kind: FactoryKind, channels: ReadonlyMap<string, ChannelKind>, form: BuildForm): BuildDocument {
  const target = kind.targets.find((t) => t.id === form.target)
  const hasInputs = (target?.inputs.length ?? 0) > 0
  if (isBundleTarget(target)) {
    return {
      description: form.description,
      target: form.target,
      platform: form.platform,
      inputs: documentInputsFromForm(target, form.inputs),
      commands: [],
      values: formValues(targetFields(kind, target, form.platform), form.drafts),
      connections: [],
      failover: form.failover,
    }
  }
  return {
    description: form.description,
    target: form.target,
    platform: form.platform,
    ...(hasInputs ? { inputs: documentInputsFromForm(target, form.inputs) } : {}),
    commands: form.commands,
    values: formValues(targetFields(kind, target, form.platform), form.drafts),
    connections: form.connections.map((c) => {
      const fields = connectionFields(kind, channels, target, c)
      return {
        moduleName: c.moduleName,
        kind: c.kind,
        name: c.name,
        description: c.description,
        settings: formValues(fields.settings, c.settings),
        values: formValues(fields.values, c.drafts),
        ...(c.failover ? { failover: c.failover } : {}),
      }
    }),
    failover: form.failover,
    ...(kind.maxTasks ? { maxTasks: maxTasksOf(form.maxTasks) } : {}),
    ...(kind.compression ? { compression: form.compression } : {}),
    ...(kind.errorCodesPerBuild ? { uniqueErrorCodes: form.uniqueErrorCodes } : {}),
    ...(target?.hasCommandLoader ? { commandLoader: form.commandLoader } : {}),
  }
}

/** A limit as typed: its number when it reads as one, the text otherwise. */
function maxTasksOf(text: string): number | string {
  const parsed = parseMaxTasks(text)
  return parsed.ok ? parsed.value : text
}

/** The JSON tab's document as the form, for the Form tab and the close guard. */
export function formFromDocument(kind: FactoryKind, channels: ReadonlyMap<string, ChannelKind>, doc: BuildDocument): BuildForm {
  const target = kind.targets.find((t) => t.id === doc.target)
  const bundle = isBundleTarget(target)
  return {
    description: doc.description,
    target: doc.target,
    platform: doc.platform,
    drafts: draftsFor(targetFields(kind, target), doc.values),
    inputs: formInputsFromDocument(target, doc.inputs),
    commands: bundle ? [] : pickedCommands(kind, target, doc.commands, doc.platform),
    connections: bundle
      ? []
      : doc.connections.map((c) =>
          connectionDraft(
            kind,
            channels.get(c.moduleName),
            {
              moduleName: c.moduleName,
              kind: c.kind || null,
              name: c.name || null,
              description: c.description || null,
              settings: c.settings,
              values: c.values,
              failover: c.failover,
            },
            target,
          ),
        ),
    failover: doc.failover,
    maxTasks: kind.maxTasks ? String(doc.maxTasks ?? DEFAULT_MAX_TASKS) : "",
    compression: doc.compression ?? true,
    uniqueErrorCodes: doc.uniqueErrorCodes ?? true,
    commandLoader: doc.commandLoader ?? true,
  }
}

/** What createBuild takes from the JSON tab's document. */
export function documentInput(doc: BuildDocument, kind?: FactoryKind): FormInput {
  const target = kind?.targets.find((t) => t.id === doc.target)
  const inputs = target
    ? jsonInputObject(target, doc.inputs, false)
    : doc.inputs && Object.keys(doc.inputs).length > 0
      ? Object.fromEntries(
          Object.entries(doc.inputs)
            .filter(([, items]) => items.length > 0)
            .map(([k, items]) => {
              const list: InputBindingJSON[] = items.map((it) => {
                const fn = it.filename?.trim()
                return it.source === "build"
                  ? fn
                    ? { build_id: it.buildId, filename: fn }
                    : it.buildId
                  : {
                      file_id: it.fileId,
                      ...(fn ? { filename: fn } : {}),
                      ...(it.platform ? { platform: it.platform } : {}),
                      ...(it.metadata && Object.keys(it.metadata).length > 0 ? { metadata: it.metadata } : {}),
                    }
              })
              return [k, list.length === 1 ? list[0] : list]
            }),
        )
      : null
  if (isBundleTarget(target)) {
    return {
      description: doc.description.trim(),
      target: doc.target,
      platform: doc.platform,
      values: doc.values,
      ...(inputs !== null ? { inputs } : {}),
      commands: null,
      connections: null,
      failover: null,
      maxTasks: null,
      compression: null,
      uniqueErrorCodes: null,
      commandLoader: null,
    }
  }
  return {
    description: doc.description.trim(),
    target: doc.target,
    platform: doc.platform,
    values: doc.values,
    ...(inputs !== null ? { inputs } : {}),
    commands: doc.commands,
    connections: doc.connections.map((c) => ({
      moduleName: c.moduleName,
      kind: c.kind || null,
      name: c.name.trim() || null,
      description: c.description.trim() || null,
      settings: c.settings,
      values: c.values,
      failover: c.failover ?? null,
    })),
    failover: doc.failover,
    maxTasks: typeof doc.maxTasks === "number" ? doc.maxTasks : null,
    compression: doc.compression ?? null,
    uniqueErrorCodes: doc.uniqueErrorCodes ?? null,
    commandLoader: doc.commandLoader ?? null,
  }
}

/** The JSON tab's text read back: not a build at all, or one with its problems. */
export type BuildJsonRead = { ok: false; message: string } | { ok: true; doc: BuildDocument; problems: JsonProblem[] }

/** Reads the JSON tab's text, checking it as the form checks itself. */
export function readBuildJson(
  text: string,
  kind: FactoryKind,
  channels: ReadonlyMap<string, ChannelKind>,
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
  filesById?: ReadonlyMap<string, FileLike>,
): BuildJsonRead {
  const parsed = parseJson(text)
  if (!parsed.ok) return { ok: false, message: parsed.message }
  const root = parsed.value
  if (!isRecord(root)) return { ok: false, message: "A build is a JSON object." }

  const problems: JsonProblem[] = []
  const at = (path: string, message: string) => problems.push({ path, message })
  for (const key of Object.keys(root)) {
    // A build's own JSON lists its keys; a new build gets fresh ones.
    if (key === "crypto") continue
    if (!KEYS.includes(key)) at(childPointer("", key), `Not part of a build, which has ${KEYS.join(", ")}`)
  }
  if (root.factory !== undefined && !sameJSON(root.factory, { module_name: kind.name, schema_version: kind.version })) {
    at("/factory", `Must stay this build's factory: ${kind.name}, schema v${kind.version}`)
  }
  const description = textOf(root.description, "/description", at)
  const targetId = textOf(root.target, "/target", at)
  const rawPlatform = textOf(root.platform, "/platform", at)
  const target = kind.targets.find((t) => t.id === targetId)
  const bundle = isBundleTarget(target)
  const inputs = readInputs(root.inputs, target, at, problems)
  const inputBindings = formInputsFromDocument(target, inputs)
  const derivedPlatform = derivedPlatformOf(target, inputBindings, candidates, allKinds)
  const platform = rawPlatform === "" && derivedPlatform ? derivedPlatform : rawPlatform
  const commands = bundle ? readBundleCommands(root.commands, at) : readCommands(root.commands, kind, target, platform, at)
  const values = readFieldValues(
    targetFields(kind, target, platform),
    root.values,
    "/values",
    {
      unknown: (key) =>
        offPlatform(kind, target, key, platform) ??
        (target ? `Not a value of ${kind.name}'s ${target.id} target` : `Not a value of ${kind.name}`),
      notObject: "Must be an object of values",
    },
    problems,
  )

  const connections: ConnectionDocument[] = []
  const list: unknown[] = Array.isArray(root.connections) ? root.connections : []
  if (bundle) {
    if (root.connections !== undefined && root.connections !== null && !(Array.isArray(root.connections) && root.connections.length === 0)) {
      at("/connections", "A bundle target takes no connections")
    }
  } else if (root.connections !== undefined && !Array.isArray(root.connections)) {
    at("/connections", "Must be a list of connections")
  } else {
    for (const [i, raw] of list.entries()) {
      const here = childPointer("/connections", i)
      if (!isRecord(raw)) {
        at(here, "Must be a connection: an object with its channel, settings and values")
        continue
      }
      for (const key of Object.keys(raw)) {
        if (!CONNECTION_KEYS.includes(key)) {
          at(childPointer(here, key), `Not part of a connection, which has ${CONNECTION_KEYS.join(", ")}`)
        }
      }
      const moduleName = textOf(raw.channel, childPointer(here, "channel"), at)
      const connKind = textOf(raw.kind, childPointer(here, "kind"), at)
      const fields = connectionFields(kind, channels, target, { moduleName, kind: connKind })
      const kindText = effectiveKind({ moduleName, kind: connKind }, target, channels.get(moduleName))
      connections.push({
        moduleName,
        kind: connKind,
        name: textOf(raw.name, childPointer(here, "name"), at),
        description: textOf(raw.description, childPointer(here, "description"), at),
        settings: readFieldValues(
          fields.settings,
          raw.settings,
          childPointer(here, "settings"),
          {
            unknown: `Not a ${kindText || "connection"} setting of ${moduleName || "this channel"}`,
            notObject: "Must be an object of settings",
          },
          problems,
        ),
        values: readFieldValues(
          fields.values,
          raw.values,
          childPointer(here, "values"),
          {
            unknown: `Not one of ${kind.name}'s ${kindText || "connection"} values for ${moduleName || "this channel"}`,
            notObject: "Must be an object of values",
          },
          problems,
        ),
        failover: readConnectionFailover(raw.failover, here, at),
      })
    }
  }

  // The checks the form makes on itself, said the JSON's way.
  const errors: Record<string, string> = {}
  if (bundle && root.failover !== undefined && root.failover !== null) {
    at("/failover", "A bundle target takes no failover settings")
  }
  const failover = bundle ? { ...DEFAULT_FAILOVER } : readFailover(root.failover, at)
  const hasInputs = (target?.inputs.length ?? 0) > 0 || Object.keys(inputs).length > 0
  const doc: BuildDocument = {
    description,
    target: targetId,
    platform,
    ...(hasInputs ? { inputs } : {}),
    commands,
    values,
    connections,
    failover,
  }
  if (root.max_tasks !== undefined && root.max_tasks !== null) {
    if (bundle) at("/max_tasks", "A bundle target takes no limit of tasks")
    else if (!kind.maxTasks) at("/max_tasks", `${kind.name}'s minions take no limit of tasks`)
    else {
      const raw = root.max_tasks
      const parsed = typeof raw === "number" ? parseMaxTasks(String(raw)) : null
      if (parsed?.ok) doc.maxTasks = parsed.value
      else {
        at("/max_tasks", `A whole number 0 to ${MAX_TASKS_LIMIT}`)
        doc.maxTasks = typeof raw === "string" || typeof raw === "number" ? raw : JSON.stringify(raw)
      }
    }
  }
  if (root.compression !== undefined && root.compression !== null) {
    if (bundle) at("/compression", "A bundle target takes no compression")
    else if (!kind.compression) at("/compression", `${kind.name}'s minions inflate nothing`)
    else if (typeof root.compression === "boolean") doc.compression = root.compression
    else at("/compression", "true or false")
  }
  if (root.unique_error_codes !== undefined && root.unique_error_codes !== null) {
    if (bundle) at("/unique_error_codes", "A bundle target takes no exit codes")
    else if (!kind.errorCodesPerBuild) at("/unique_error_codes", `${kind.name}'s minions take no exit codes per build`)
    else if (typeof root.unique_error_codes === "boolean") doc.uniqueErrorCodes = root.unique_error_codes
    else at("/unique_error_codes", "true or false")
  }
  if (root.command_loader !== undefined && root.command_loader !== null) {
    if (bundle) at("/command_loader", "A bundle target takes no command loader")
    else if (!target?.hasCommandLoader) at("/command_loader", `${target?.id ?? "This target"} supports no dynamic command loading`)
    else if (typeof root.command_loader === "boolean") doc.commandLoader = root.command_loader
    else at("/command_loader", "true or false")
  }
  if (root.persisted_session !== undefined) {
    if (bundle) {
      if (root.persisted_session !== null && root.persisted_session !== false) {
        at("/persisted_session", "A bundle target claims no persisted session")
      }
    } else if (!kind.persistedSessions) at("/persisted_session", `${kind.name}'s minions do not claim persisted sessions`)
    else doc.persisted = readPersisted(root.persisted_session, at)
  }
  checkBuild(kind, { ...doc, inputs: inputBindings }, channels, errors, candidates, allKinds, filesById)
  for (const [key, message] of Object.entries(errors)) {
    if (key === "target" && targetId !== "") {
      at("/target", `Not a target of ${kind.name}: ${kind.targets.map((t) => t.id).join(", ")}`)
    } else if (key === "platform" && target && platform !== "" && !target.platforms.includes(platform)) {
      at("/platform", `Not a platform of ${target.id}: ${target.platforms.join(", ")}`)
    } else {
      // A connection's own problem is its channel's: marked there.
      at(/^connections\[\d+\]$/.test(key) ? `${buildProblemPointer(key)}/channel` : buildProblemPointer(key), message)
    }
  }
  return { ok: true, doc, problems }
}

function readBundleCommands(raw: unknown, at: (path: string, message: string) => void): string[] {
  if (raw === undefined || raw === null || (Array.isArray(raw) && raw.length === 0)) return []
  at("/commands", "A bundle target takes no commands")
  return []
}

const INPUT_ITEM_KEYS = ["build_id", "file_id", "filename", "platform", "metadata"]

function readInputItem(
  raw: unknown,
  slot: TargetInput | undefined,
  here: string,
  at: (path: string, message: string) => void,
  problems: JsonProblem[],
): DocumentInputItem | null {
  if (raw === null || raw === undefined || raw === "") return null
  if (typeof raw === "string") {
    if (slot?.requireBuildFilename) {
      at(here, 'Use {"build_id": "...", "filename": "..."} — this slot requires a filename for build inputs')
    }
    return { source: "build", buildId: raw }
  }
  if (!isRecord(raw)) {
    at(here, slot?.allowFiles ? "Must be a build ID or {file_id, ...} object" : "Must be a build ID")
    return null
  }
  for (const k of Object.keys(raw)) {
    if (!INPUT_ITEM_KEYS.includes(k)) {
      at(childPointer(here, k), `Not part of an input item, which has ${INPUT_ITEM_KEYS.join(", ")}`)
    }
  }
  const buildId = textOf(raw.build_id, childPointer(here, "build_id"), at).trim()
  const fileId = textOf(raw.file_id, childPointer(here, "file_id"), at).trim()
  const filename = textOf(raw.filename, childPointer(here, "filename"), at).trim()
  if (buildId && fileId) {
    at(here, "Specify either build_id or file_id, not both")
    return null
  }
  if (buildId) {
    if (slot?.requireBuildFilename && !filename) {
      at(childPointer(here, "filename"), "Required for build inputs")
    }
    return { source: "build", buildId, ...(filename ? { filename } : {}) }
  }
  if (fileId) {
    const platform = textOf(raw.platform, childPointer(here, "platform"), at).trim()
    const metadata =
      slot && slot.fileMetadata.length > 0
        ? readFieldValues(
            slot.fileMetadata,
            raw.metadata,
            childPointer(here, "metadata"),
            {
              unknown: (k) => `Not a file_metadata field of ${slot.key}: ${k}`,
              notObject: "Must be an object of metadata values",
            },
            problems,
          )
        : raw.metadata !== undefined && raw.metadata !== null && (!isRecord(raw.metadata) || Object.keys(raw.metadata).length > 0)
          ? (at(childPointer(here, "metadata"), "This input slot declares no file_metadata fields"), {})
          : {}
    return {
      source: "file",
      fileId,
      ...(filename ? { filename } : {}),
      ...(platform ? { platform } : {}),
      ...(Object.keys(metadata).length > 0 ? { metadata } : {}),
    }
  }
  at(here, slot?.allowFiles ? "Must specify build_id or file_id" : "Must specify build_id")
  return null
}

function readInputs(
  raw: unknown,
  target: Target | undefined,
  at: (path: string, message: string) => void,
  problems: JsonProblem[],
): Record<string, DocumentInputItem[]> {
  if (raw === undefined || raw === null) return {}
  if (!isRecord(raw)) {
    at("/inputs", "Must be an object mapping input keys to build IDs or file objects")
    return {}
  }
  const out: Record<string, DocumentInputItem[]> = {}
  for (const [key, value] of Object.entries(raw)) {
    const here = childPointer("/inputs", key)
    const slot = target?.inputs.find((s) => s.key === key)
    if (target && !slot) {
      at(
        here,
        target.inputs.length === 0
          ? `The ${target.id} target takes no artifact inputs`
          : `Not an input of ${target.id}: ${target.inputs.map((s) => s.key).join(", ")}`,
      )
      continue
    }
    if (value === null || value === undefined || value === "") {
      out[key] = []
    } else if (Array.isArray(value)) {
      const items: DocumentInputItem[] = []
      value.forEach((elem: unknown, i) => {
        const parsed = readInputItem(elem, slot, childPointer(here, i), at, problems)
        if (parsed) items.push(parsed)
      })
      if (slot && !slot.multiple && items.length > 1) {
        at(here, "Takes a single item")
      }
      out[key] = items
    } else {
      const parsed = readInputItem(value, slot, here, at, problems)
      out[key] = parsed ? [parsed] : []
    }
  }
  return out
}

/**
 * The commands listed that target has on platform, each a problem where it
 * is not one of them (a command for other platforms says which); none
 * listed (no key, null), the defaults of the target and platform. A
 * platform that is not the target's is marked itself: no command is
 * checked against it.
 */
function readCommands(
  raw: unknown,
  kind: FactoryKind,
  target: Target | undefined,
  platform: string,
  at: (path: string, message: string) => void,
): string[] {
  const on = target?.platforms.includes(platform) ? platform : undefined
  if (raw === undefined || raw === null) return defaultCommands(kind, target, on)
  if (!Array.isArray(raw)) {
    // The one problem there: the form goes on with the defaults.
    at("/commands", "Must be a list of command ids")
    return defaultCommands(kind, target, on)
  }
  const own = new Set(targetCommands(kind, target).map((c) => c.id))
  const onHere = new Set(targetCommands(kind, target, on).map((c) => c.id))
  const out: string[] = []
  raw.forEach((id: unknown, i) => {
    const here = childPointer("/commands", i)
    if (typeof id !== "string") at(here, "Must be a command id")
    else if (out.includes(id)) at(here, "Listed twice")
    else if (!kind.commands.some((c) => c.id === id)) at(here, `Not a command of ${kind.name}`)
    // Without a target there is nothing to tell; the target is marked.
    else if (target && !own.has(id)) at(here, `Not a command of the ${target.id} target`)
    else if (target && !onHere.has(id)) {
      const c = kind.commands.find((c) => c.id === id)
      at(here, `Only for ${(c?.platforms ?? []).join(", ")}`)
    } else out.push(id)
  })
  return out
}

/**
 * A build problem's key, the form's and core's ("connections[1].settings.base_url"),
 * as a JSON Pointer into the JSON tab's document ("/connections/1/settings/base_url").
 */
export function buildProblemPointer(key: string): string {
  if (key === "") return ""
  const command = /^commands\[(\d+)\]$/.exec(key)
  if (command) return childPointer("/commands", command[1])
  const inputItemMeta = /^inputs\.([^.[]+)\[(\d+)\]\.metadata\.(.+)$/.exec(key)
  if (inputItemMeta) return childPointer(childPointer(childPointer(childPointer("/inputs", inputItemMeta[1]), inputItemMeta[2]), "metadata"), inputItemMeta[3])
  const inputItemPlatform = /^inputs\.([^.[]+)\[(\d+)\]\.platform$/.exec(key)
  if (inputItemPlatform) return childPointer(childPointer(childPointer("/inputs", inputItemPlatform[1]), inputItemPlatform[2]), "platform")
  const inputItemFilename = /^inputs\.([^.[]+)\[(\d+)\]\.filename$/.exec(key)
  if (inputItemFilename) return childPointer(childPointer(childPointer("/inputs", inputItemFilename[1]), inputItemFilename[2]), "filename")
  const inputItem = /^inputs\.([^.[]+)\[(\d+)\]$/.exec(key)
  if (inputItem) return childPointer(childPointer("/inputs", inputItem[1]), inputItem[2])
  const inputSlotMeta = /^inputs\.([^.[]+)\.metadata\.(.+)$/.exec(key)
  if (inputSlotMeta) return childPointer(childPointer(childPointer("/inputs", inputSlotMeta[1]), "metadata"), inputSlotMeta[2])
  const inputSlotPlatform = /^inputs\.([^.[]+)\.platform$/.exec(key)
  if (inputSlotPlatform) return childPointer(childPointer("/inputs", inputSlotPlatform[1]), "platform")
  const inputSlotFilename = /^inputs\.([^.[]+)\.filename$/.exec(key)
  if (inputSlotFilename) return childPointer(childPointer("/inputs", inputSlotFilename[1]), "filename")
  const inputSlot = /^inputs\.(.+)$/.exec(key)
  if (inputSlot) return childPointer("/inputs", inputSlot[1])
  const value = /^values\.(.+)$/.exec(key)
  if (value) return childPointer("/values", value[1])
  const failover = /^failover\.(.+)$/.exec(key)
  if (failover) return childPointer("/failover", failover[1])
  const connFailover = /^connections\[(\d+)\]\.failover\.(.+)$/.exec(key)
  if (connFailover) return childPointer(childPointer(childPointer("/connections", connFailover[1]), "failover"), connFailover[2])
  const field = /^connections\[(\d+)\]\.(settings|values)\.(.+)$/.exec(key)
  if (field) return childPointer(childPointer(childPointer("/connections", field[1]), field[2]), field[3])
  const connection = /^connections\[(\d+)\](?:\.(.+))?$/.exec(key)
  if (connection) {
    const here = childPointer("/connections", connection[1])
    return connection[2] ? childPointer(here, connection[2]) : here
  }
  return childPointer("", key)
}

/**
 * What the JSON tab offers as you type, and says on hover: the build's own
 * keys, the target's values, and for each connection, by its channel and
 * connection kind, the channel's settings and the factory's values for it.
 */
export function buildJsonHints(
  kind: FactoryKind,
  channels: ReadonlyMap<string, ChannelKind>,
  targetId: string,
  connections: readonly { moduleName: string; kind: string }[],
): JsonHints {
  const target = kind.targets.find((t) => t.id === targetId)
  const bundle = isBundleTarget(target)
  const hasInputs = (target?.inputs.length ?? 0) > 0
  const hints: Record<string, readonly JsonKeyHint[]> = {
    "": [
      {
        key: "description",
        detail: "text, required",
        info: "What this build is for, for the rest of the team. Core keeps it with the build; the factory and the minion never get it.",
      },
      { key: "target", detail: "text, required", info: "What the factory produces.", values: kind.targets.map((t) => t.id) },
      {
        key: "platform",
        detail: target?.platformFrom ? `text, derived from ${target.platformFrom}` : "text, required",
        info: target?.platformFrom
          ? `Derived automatically from input "${target.platformFrom}" when omitted.`
          : bundle
            ? "Target platform of the produced bundle."
            : "Where the minion runs.",
        values: target?.platforms,
      },
      ...(hasInputs
        ? [
            {
              key: "inputs",
              detail: bundle ? "object, required" : "object",
              info: "Succeeded build IDs bound to this target's artifact input slots.",
            },
          ]
        : []),
      ...(!bundle
        ? [
            {
              key: "commands",
              detail: "list",
              info: "What the minion can do, by command id: it has these and no others. The target's required ones stay in; null or none listed: its defaults.",
              items: targetCommands(kind, target).map((c) => ({
                value: c.id,
                detail: [c.label, c.required ? "required" : "", c.platforms.length > 0 ? `only for ${c.platforms.join(", ")}` : ""]
                  .filter(Boolean)
                  .join(", "),
                info: c.description ?? undefined,
              })),
            },
          ]
        : []),
      { key: "values", detail: "object", info: `${kind.name}'s values for the target; empty or null leaves one at its default.` },
      ...(!bundle
        ? [
            { key: "connections", detail: "list, required", info: "How the minion reaches its channels, tried in this order." },
            {
              key: "failover",
              detail: "object",
              info: kind.failover
                ? "How the minion moves between its connections on its own when the one in use keeps failing."
                : `How the minion moves between its connections on its own. ${kind.name} does not say its minions apply it: it may ignore these.`,
            },
            ...(kind.maxTasks
              ? [
                  {
                    key: "max_tasks",
                    detail: `number, 0 to ${MAX_TASKS_LIMIT}`,
                    info: `How many tasks the minion runs at once as it starts; 0: none until a session sets more. Left out: ${DEFAULT_MAX_TASKS}. Its sessions change it live.`,
                  },
                ]
              : []),
            ...(kind.compression
              ? [
                  {
                    key: "compression",
                    detail: "boolean",
                    info: "Whether the build packs its messages: each item that shrinks deflated, both ways. Left out: true. Off shows no compression in the traffic's sizes.",
                  },
                ]
              : []),
            ...(kind.errorCodesPerBuild
              ? [
                  {
                    key: "unique_error_codes",
                    detail: "boolean",
                    info: "Whether core draws the build's own exit codes, 3 to 255, for the factory's error codes but the fixed ones. Left out: true. Off: the factory's codes.",
                  },
                ]
              : []),
            ...(target?.hasCommandLoader
              ? [
                  {
                    key: "command_loader",
                    detail: "boolean",
                    info: "Whether the minion includes the runtime command loader so live sessions can load and unload commands. Left out: true. Off builds a static minion.",
                  },
                ]
              : []),
            ...(kind.persistedSessions
              ? [
                  {
                    key: "persisted_session",
                    detail: "false, true or a session id",
                    info: "A minion that comes back to its session when it restarts. true: a new session, reserved with the build; a session id: that session, which the minion takes over. Chosen now, fixed once built.",
                  },
                ]
              : []),
          ]
        : []),
    ],
    ...(hasInputs
      ? {
          "/inputs": (target?.inputs ?? []).map((slot) => ({
            key: slot.key,
            detail: [slot.multiple ? "list of build IDs" : "build ID", slot.required ? "required" : "optional"].join(", "),
            info: [slot.description, acceptsSummary(slot)].filter(Boolean).join(" — "),
          })),
        }
      : {}),
    "/values": fieldHints(targetFields(kind, target)),
    "/connections/*": [
      {
        key: "channel",
        detail: "text, required",
        info: "The channel the minion connects through.",
        values: target?.channels.map((c) => c.moduleName),
      },
      {
        key: "kind",
        detail: "text",
        info: "The connection kind; left out: the first the target and the channel both support.",
        values: [...new Set(target?.channels.flatMap((c) => c.kinds) ?? [])],
      },
      { key: "name", detail: "text", info: 'What the minion calls the connection; "" for <channel>-<position>.' },
      { key: "description", detail: "text", info: "A note for the team. Core keeps it; the factory never gets it." },
      { key: "settings", detail: "object", info: "The channel's settings for the connection kind." },
      { key: "values", detail: "object", info: `${kind.name}'s parameters for the channel and connection kind.` },
      {
        key: "failover",
        detail: "object",
        info: "This connection's own failover settings: auto (may failover move here; default yes, no for bind-persistent), fail_after (default the build's).",
      },
    ],
    "/failover": [
      { key: "enabled", detail: "true or false", info: `The minion moves on its own; false: only an operator's switch. Default ${DEFAULT_FAILOVER.enabled}.` },
      { key: "fail_after", detail: "number, 1 to 1000", info: `Failed exchanges in a row before moving off a connection. Default ${DEFAULT_FAILOVER.fail_after}.` },
      { key: "fail_for", detail: "duration", info: `How long it must also have been failing; "0s": the count alone. Default "${DEFAULT_FAILOVER.fail_for}".` },
      { key: "wrap", detail: "true or false", info: `After the last connection, the first again; false: stay on the last. Default ${DEFAULT_FAILOVER.wrap}.` },
      { key: "cycle_pause", detail: "duration", info: `The wait after a round where every connection failed. Default "${DEFAULT_FAILOVER.cycle_pause}".` },
      { key: "failback_after", detail: "duration", info: `How long away from the first connection before trying it again; "0s": never. Default "${DEFAULT_FAILOVER.failback_after}".` },
    ],
    "/connections/*/failover": [
      { key: "auto", detail: "true or false", info: "Failover may move the minion here. Default true; false for bind-persistent (core has to dial it)." },
      { key: "fail_after", detail: "number", info: "Failures in a row before the minion moves off this one; default the build's." },
    ],
  }
  connections.forEach((c, i) => {
    const fields = connectionFields(kind, channels, target, c)
    hints[`/connections/${i}/settings`] = fieldHints(fields.settings)
    hints[`/connections/${i}/values`] = fieldHints(fields.values)
  })
  return hints
}
