// Pure value handling for minion builds: factory kinds as the forms use them,
// the channels a target can connect through, the build form's drafts and what
// it submits, and display helpers. Field rules are the ones of
// field-values.ts; errors are keyed like the server's problems ("values.<key>",
// "connections[<i>].settings.<key>", ...) so both land on the same control.
// No React here, so all of it is unit-tested directly.

import type { FilterOption } from "@/components/ui/filter-multi-select-state"
import {
  compareFields,
  emptyDraft,
  fieldApplies,
  humanizeBytes,
  initialDraft,
  parseDraft,
  validateValue,
  type Draft,
  type FieldDef,
} from "@/components/modules/management/field-values"
import {
  connectionKind,
  evaluateEndpoint,
  freeSlug,
  isRecord,
  kindNames,
  slugError,
  sameJSON,
  settingRows,
  type Kind,
} from "@/components/endpoints/endpoint-values"
import type { BuildSchemaFieldsFragment } from "@/graphql/gql/graphql"
import {
  DEFAULT_FAILOVER,
  connectionFailoverErrors,
  connectionFailoverInput,
  failoverErrors,
  recordConnectionFailover,
  recordFailover,
  type ConnectionFailover,
  type FailoverPolicy,
} from "./failover-values"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { DEFAULT_MAX_TASKS, parseMaxTasks } from "@/components/minion-sessions/max-tasks-values"

// Secrets in a build are operation data, edited as text like the rest.
const AS_TEXT = { secretAsText: true }

// ---------------------------------------------------------------------------
// Files
// ---------------------------------------------------------------------------

export interface FileLike {
  name: string
  size: number
  mediaType?: string | null
}

/**
 * Why a file does not fit a file field (accept, max size), or null when it
 * does. Mirrors protocol.ValidateFile: an extension matches the end of the
 * name, a media type matches exactly or by "type/*", case-insensitively.
 */
export function fileFits(field: FieldDef, file: FileLike): string | null {
  const maxSize = typeof field.maxSize === "number" ? field.maxSize : null
  if (maxSize !== null && maxSize > 0 && file.size > maxSize) {
    return `Larger than ${humanizeBytes(maxSize)}`
  }
  const accept = field.accept ?? []
  if (accept.length === 0) return null
  const name = file.name.toLowerCase()
  const media = (file.mediaType ?? "").split(";")[0].trim().toLowerCase()
  for (const raw of accept) {
    const a = raw.toLowerCase()
    if (a.startsWith(".")) {
      if (name.endsWith(a)) return null
    } else if (a.endsWith("/*")) {
      if (media !== "" && media.startsWith(a.slice(0, -1))) return null
    } else if (media === a) {
      return null
    }
  }
  return `Must be ${accept.join(", ")}`
}

/** What a file field takes, for the line under its control. */
export function acceptText(field: FieldDef): string {
  const parts: string[] = []
  parts.push(field.accept && field.accept.length > 0 ? field.accept.join(", ") : "Any file")
  if (typeof field.maxSize === "number" && field.maxSize > 0) parts.push(`up to ${humanizeBytes(field.maxSize)}`)
  return parts.join(" · ")
}

// ---------------------------------------------------------------------------
// Factory kinds
// ---------------------------------------------------------------------------

export type TargetKind = "minion" | "bundle"

export interface ArtifactAccepts {
  formats: string[]
  platforms: string[]
  traits: string[]
  excludeTraits: string[]
  metadata: string[]
}

export interface TargetInput {
  key: string
  label: string
  description: string | null
  required: boolean
  multiple: boolean
  maxItems: number
  accepts: ArtifactAccepts | null
  allowFiles: boolean
  requireBuildFilename?: boolean
  acceptFiles: string[]
  maxFileSize: number
  fileMetadata: FieldDef[]
}

/** One item bound to a TargetInput slot in the form. */
export type InputBinding =
  | { source: "build"; buildId: string; filename?: string }
  | {
      source: "file"
      fileId: string
      /** Optional filename override inside the bundle container. */
      filename?: string
      /** Declared platform for raw files when accepts.platforms is set (and slot is not platformFrom). */
      platform?: string
      /** Draft values for slot.fileMetadata fields. */
      metadata?: Record<string, Draft>
    }

/** One item bound to a TargetInput slot as JSON / BuildInput.inputs carries it. */
export type InputBindingJSON =
  | string
  | { build_id: string; filename?: string }
  | { file_id: string; filename?: string; platform?: string; metadata?: Record<string, unknown> }

/** Input source value accepted by FormSource / initialForm (strings for builds, or full InputBinding). */
export type FormInputSourceItem =
  | string
  | InputBinding
  | { source: "file"; fileId: string; filename?: string; platform?: string; metadataValues?: Record<string, unknown> }

export interface Target {
  id: string
  kind: TargetKind
  label: string
  description: string | null
  format: string
  platforms: string[]
  platformFrom: string | null
  traits: string[]
  optionalTraits: string[]
  inputs: TargetInput[]
  /** The target's own fields; the kind's shared ones come first in a form (unless a mixed factory's bundle target). */
  fields: FieldDef[]
  /** Channel kinds and connection schema versions the target can use, and the connection kinds through each, in the factory's order. */
  channels: { moduleName: string; versions: number[]; kinds: string[] }[]
  /** Whether builds of this target can include the runtime command loader. */
  hasCommandLoader?: boolean
  /** Resolved hello_hook declaration for this target, when enabled. */
  helloHook?: {
    required: boolean
    rehello: boolean
    timeout: string
    apiScopes: string[]
  } | null
}

export const DEFAULT_BUILD_INPUT_ITEMS = 16
export const MAX_BUILD_TOTAL_INPUTS = 32

export function isBundleTarget(target: Pick<Target, "kind"> | undefined): boolean {
  return target?.kind === "bundle"
}

export function effectiveInputMaxItems(input: Pick<TargetInput, "multiple" | "maxItems">): number {
  if (!input.multiple) return 1
  return input.maxItems > 0 ? input.maxItems : DEFAULT_BUILD_INPUT_ITEMS
}

/**
 * One of a factory's error codes: what a minion's exit code means. A build's
 * has exitCode, what its minion exits with: drawn for the build, or code.
 */
export interface ErrorCode {
  code: number
  label: string
  description?: string | null
  /** The same in every build: core draws none for it. */
  fixed?: boolean
  exitCode?: number
}

/** A command a factory's minions can be built with. */
export interface Command {
  id: string
  /** Its number on the wire; 0 for a composite command with no op of its own. */
  op: number
  label: string
  description: string | null
  /** The targets whose builds can have it. */
  targets: string[]
  /**
   * The platforms of the builds it is on, "os/arch" with either half "any"
   * (docs: contracts/minion-build, Commands for some platforms); empty: every
   * platform of its targets.
   */
  platforms: string[]
  /** Picked in a new build until the operator unpicks it. */
  default: boolean
  /** In every build of its targets: it cannot be unpicked. */
  required: boolean
  /** Kept for the builds that have it: no new build picks it (docs: contracts/minion-build, Legacy commands). */
  legacy: boolean
  /** One of core's actions it serves (list_dir); null: none. */
  action: string | null
  /** The connection kinds it works over; empty: every kind. */
  kinds: string[]
  /**
   * A composite command (docs: contracts/task-outsourcing): its factory's
   * code runs the commands it uses as its subtasks. Picking it picks them;
   * one with no op of its own builds nothing, and a session has it once its
   * build has every command it uses.
   */
  composite: boolean
  uses: string[]
  /** Targets on which this command can be dynamically loaded / unloaded at runtime. */
  dynamicAddTargets?: string[]
  dynamicRemoveTargets?: string[]
  /** What a task of the command takes, sorted. */
  params: FieldDef[]
}

/** A registered instance of a factory kind, as a build may name it. */
export interface FactoryInstanceInfo {
  instance: string
  /** The factory's version ("dev" for a development build). */
  version: string
  /** A development instance: it builds only what is pinned to it. */
  dev: boolean
  /** The build schema it declares: what a build pinned to it follows. */
  schema: BuildSchemaFieldsFragment
  schemaVersion: number
  /** It declares the kind's current schema version: a build can go to it. */
  current: boolean
  /** The commands its schema declares, by id. */
  commands: readonly string[]
}

export interface FactoryKind {
  name: string
  /** The kind's own icon; its SVGs are "" for the default. */
  icon: ModuleIconSvgs
  version: number
  /** Registered instances an Auto build can go to: declaring this version, not development ones. */
  instances: number
  /** Its registered instances, by id: what a build may be pinned to. */
  instanceList: FactoryInstanceInfo[]
  crypto?: string | null
  /** The minions can claim a persisted session (a build made from a session). */
  persistedSessions?: boolean
  /** The minions honor the build's failover settings; without it the factory may ignore them. */
  failover?: boolean
  /** The minions run up to a number of tasks at once: a build says how many, a session changes it. */
  maxTasks?: boolean
  /** The minions inflate packed items: a build packs its messages, on unless turned off. */
  compression?: boolean
  /** The minions exit with codes each build gets drawn, on unless turned off. */
  errorCodesPerBuild?: boolean
  /** Fields every target shares, sorted. */
  fields: FieldDef[]
  /** The factory's connection parameters by channel kind, then connection kind, sorted. */
  channelFields: Map<string, Map<string, FieldDef[]>>
  targets: Target[]
  /** What the minions can do, in the factory's order. */
  commands: Command[]
  /** The factory's error codes, in its order: what a minion's exit code means. */
  errorCodes: ErrorCode[]
}

const asText = (f: FieldDef): FieldDef => (f.type === "secret" ? { ...f, type: "string" } : f)
const sorted = (fields: readonly FieldDef[]) => fields.map(asText).sort(compareFields)

/** A factory kind as the factoryKinds query has it. */
export type RawFactoryKind = Parameters<typeof factoryKindsByName>[0][number]

/** What the form follows for an instance: the kind's schema for Auto, or an
 * instance whose schema is the kind's, else the instance's own (a
 * development instance's new commands); key names the schema. */
export function schemaFor(raw: RawFactoryKind, instance: string): { key: string; kind: FactoryKind } {
  const i = raw.instances.find((x) => x.instance === instance)
  const own = i && JSON.stringify(i.schema) !== JSON.stringify(raw.schema)
  const kind = factoryKindsByName([own ? { ...raw, schema: i.schema } : raw]).get(raw.moduleName)!
  return { key: own ? `instance:${instance}` : "kind", kind }
}

/** Factory kinds by name from the factoryKinds query. */
export function factoryKindsByName(
  kinds: readonly {
    moduleName: string
    icon?: string
    iconLight?: string
    instances: readonly FactoryInstanceInfo[]
    schema: BuildSchemaFieldsFragment
  }[],
): Map<string, FactoryKind> {
  const out = new Map<string, FactoryKind>()
  for (const k of kinds) {
    out.set(k.moduleName, {
      name: k.moduleName,
      icon: { icon: k.icon ?? "", iconLight: k.iconLight ?? "" },
      version: k.schema.version,
      instances: k.instances.filter((i) => i.current && !i.dev).length,
      instanceList: [...k.instances],
      crypto: k.schema.crypto,
      persistedSessions: k.schema.persistedSessions,
      failover: k.schema.failover,
      maxTasks: k.schema.maxTasks,
      compression: k.schema.compression.length > 0,
      errorCodesPerBuild: k.schema.errorCodesPerBuild,
      fields: sorted(k.schema.fields),
      channelFields: new Map(
        k.schema.channels.map((c) => [c.moduleName, new Map(c.kinds.map((ck) => [ck.kind, sorted(ck.fields)]))]),
      ),
      targets: k.schema.targets.map((t) => ({
        id: t.id,
        kind: t.kind === "bundle" ? "bundle" : "minion",
        label: t.label,
        description: t.description ?? null,
        format: t.format,
        platforms: t.platforms,
        platformFrom: t.platformFrom ?? null,
        traits: [...(t.traits ?? [])],
        optionalTraits: [...(t.optionalTraits ?? [])],
        inputs: (t.inputs ?? []).map((inSlot) => ({
          key: inSlot.key,
          label: inSlot.label,
          description: inSlot.description ?? null,
          required: inSlot.required,
          multiple: inSlot.multiple,
          maxItems: inSlot.maxItems,
          accepts: inSlot.accepts
            ? {
                formats: [...inSlot.accepts.formats],
                platforms: [...inSlot.accepts.platforms],
                traits: [...inSlot.accepts.traits],
                excludeTraits: [...inSlot.accepts.excludeTraits],
                metadata: [...inSlot.accepts.metadata],
              }
            : null,
          allowFiles: Boolean(inSlot.allowFiles),
          requireBuildFilename: Boolean(inSlot.requireBuildFilename),
          acceptFiles: [...(inSlot.acceptFiles ?? [])],
          maxFileSize: inSlot.maxFileSize ?? 0,
          fileMetadata: sorted(inSlot.fileMetadata ?? []),
        })),
        fields: sorted(t.fields),
        channels: t.channels.map((c) => ({ moduleName: c.moduleName, versions: c.versions, kinds: c.kinds })),
        hasCommandLoader: Boolean(t.hasCommandLoader),
        helloHook: t.helloHook
          ? {
              required: Boolean(t.helloHook.required),
              rehello: Boolean(t.helloHook.rehello),
              timeout: t.helloHook.timeout,
              apiScopes: [...(t.helloHook.apiScopes ?? [])],
            }
          : null,
      })),
      commands: k.schema.commands.map((c) => ({
        id: c.id,
        op: c.op,
        label: c.label,
        description: c.description ?? null,
        targets: c.targets,
        platforms: c.platforms,
        default: c.default,
        required: c.required,
        legacy: c.legacy,
        action: c.action ?? null,
        kinds: c.kinds,
        composite: c.composite,
        uses: c.uses,
        dynamicAddTargets: [...(c.dynamicAddTargets ?? [])],
        dynamicRemoveTargets: [...(c.dynamicRemoveTargets ?? [])],
        params: sorted(c.params),
      })),
      errorCodes: k.schema.errorCodes.map((e) => ({
        code: e.code,
        label: e.label,
        description: e.description ?? null,
        fixed: e.fixed,
      })),
    })
  }
  return out
}

/**
 * The fields a build of target takes: the shared ones (omitted on bundle
 * targets of a mixed factory, where shared fields carry minion wire numbers),
 * then its own; with a platform, only those that apply to a build for it
 * (onPlatform). Drafts keep every one, so a platform picked again finds its
 * values.
 */
export function targetFields(kind: FactoryKind, target: Target | undefined, platform?: string): FieldDef[] {
  const shared =
    target && target.kind === "bundle" && kind.targets.some((t) => t.kind !== "bundle")
      ? []
      : kind.fields
  const all = target ? [...shared, ...target.fields] : kind.fields
  return platform === undefined ? all : all.filter((f) => onPlatform(f, platform))
}

/**
 * Whether a build field applies to a build for platform: always when it
 * names no platforms, else when one matches it half by half, "any"
 * matching either (the protocol's FieldSpec.OnPlatform). A field for some
 * platforms waits for one to be picked.
 */
export function onPlatform(field: Pick<FieldDef, "platforms">, platform: string): boolean {
  const platforms = field.platforms ?? []
  if (platforms.length === 0) return true
  const [os, arch] = platform.split("/")
  if (!os || !arch) return false
  return platforms.some((p) => {
    const [pos, parch] = p.split("/")
    return (pos === "any" || pos === os) && (parch === "any" || parch === arch)
  })
}

/** "only for linux/arm": why a field of target takes no value on another platform; null when it does, or is no field of target. */
export function offPlatform(kind: FactoryKind, target: Target | undefined, key: string, platform: string): string | null {
  const f = targetFields(kind, target).find((f) => f.key === key)
  return f && !onPlatform(f, platform) ? `Only for ${(f.platforms ?? []).join(", ")}` : null
}

// ---------------------------------------------------------------------------
// Commands
// ---------------------------------------------------------------------------

/**
 * The commands a build of target can have, in the factory's order; with a
 * platform, only those on it (onPlatform: a command for some platforms
 * waits for one of them to be picked).
 */
export function targetCommands(kind: FactoryKind, target: Target | undefined, platform?: string): Command[] {
  if (!target || target.kind === "bundle") return []
  return kind.commands.filter(
    (c) => c.targets.includes(target.id) && !c.legacy && (platform === undefined || onPlatform(c, platform)),
  )
}

/**
 * What a new build of target for platform starts with, and one naming none
 * gets: its default and required commands there, with what they use.
 */
export function defaultCommands(kind: FactoryKind, target: Target | undefined, platform?: string): string[] {
  return pickedCommands(
    kind,
    target,
    targetCommands(kind, target, platform)
      .filter((c) => c.default || c.required)
      .map((c) => c.id),
    platform,
  )
}

/**
 * The commands picked, as a build of target (on platform, when given) has
 * them: the target's among them, with its required ones and what each
 * composite among them uses (and what those use in turn), in the factory's
 * order: core's PickCommands. A
 * composite with no op of its own stays among the picks; core builds what
 * it uses, and its sessions have it. A legacy one picked gives way to the
 * target's commands of its action.
 */
export function pickedCommands(
  kind: FactoryKind,
  target: Target | undefined,
  picked: Iterable<string>,
  platform?: string,
): string[] {
  const commands = targetCommands(kind, target, platform)
  const byId = new Map(commands.map((c) => [c.id, c]))
  const on = new Set<string>()
  const pick = (id: string) => {
    const c = byId.get(id)
    if (!c || on.has(id)) return
    on.add(id)
    for (const u of c.uses) pick(u)
  }
  // A legacy command (a build made again from one that has it) is no new
  // build's: the commands of its action take its place.
  const legacy = new Map(kind.commands.filter((c) => c.legacy).map((c) => [c.id, c]))
  for (const id of picked) {
    const old = legacy.get(id)
    if (old?.action) for (const c of commands) if (c.action === old.action) pick(c.id)
  }
  for (const id of picked) pick(id)
  for (const c of commands) if (c.required) pick(c.id)
  return commands.filter((c) => on.has(c.id)).map((c) => c.id)
}

/**
 * The picks after a change of them (next, a move in the picker): a command
 * taken out of before takes out every composite among before that uses it,
 * in turn too (a composite using that composite), as a composite cannot run
 * without what it uses. Taking a composite out leaves what it uses picked.
 */
export function withoutUsersOf(commands: readonly Command[], before: readonly string[], next: readonly string[]): string[] {
  const removed = before.filter((id) => !next.includes(id))
  if (removed.length === 0) return [...next]
  const users = usedBy(commands, before)
  const out = new Set(removed.flatMap((id) => users.get(id) ?? []))
  return next.filter((id) => !out.has(id))
}

/**
 * The commands picked composites use, each with the composites among picked
 * that use it (in turn too), in their order: those taking it out takes out
 * with it (withoutUsersOf).
 */
export function usedBy(commands: readonly Command[], picked: readonly string[]): Map<string, string[]> {
  const byId = new Map(commands.map((c) => [c.id, c]))
  const out = new Map<string, string[]>()
  for (const id of picked) {
    const c = byId.get(id)
    if (!c?.composite) continue
    const seen = new Set<string>()
    const walk = (uses: readonly string[]) => {
      for (const u of uses) {
        if (seen.has(u)) continue
        seen.add(u)
        out.set(u, [...(out.get(u) ?? []), c.id])
        walk(byId.get(u)?.uses ?? [])
      }
    }
    walk(c.uses)
  }
  return out
}

// ---------------------------------------------------------------------------
// Channels a target can connect through
// ---------------------------------------------------------------------------

/** A channel kind as the build form uses it: its connection kinds, each with its settings, sorted. */
export type ChannelKind = Kind

/** The channel's settings for a connection of kind (connection kind); none when it does not carry it. */
export function settingFields(ch: ChannelKind | null | undefined, kind: string): FieldDef[] {
  return connectionKind(ch, kind)?.fields ?? []
}

/** The factory's parameters for a connection through channel moduleName of kind. */
export function paramFields(factory: FactoryKind, moduleName: string, kind: string): FieldDef[] {
  return factory.channelFields.get(moduleName)?.get(kind) ?? []
}

/**
 * The connection kind connection c uses: its own, or "" for the first the
 * target and the channel both support (what core picks).
 */
export function effectiveKind(
  c: { moduleName: string; kind: string },
  target: Target | undefined,
  ch: ChannelKind | undefined,
): string {
  return c.kind || usableKinds(target, ch, c.moduleName)[0] || ""
}

/**
 * Why target cannot connect through the channel kind moduleName, or null when
 * it can: the channel must declare connection settings, of a version the
 * target reads, for a connection kind the target speaks.
 */
export function channelUnusable(
  target: Target | undefined,
  moduleName: string,
  channels: ReadonlyMap<string, ChannelKind>,
): string | null {
  const ch = channels.get(moduleName)
  if (!ch) return `No ${moduleName} channel declares connection settings`
  if (!target) return "Pick a target first"
  const supported = target.channels.find((c) => c.moduleName === moduleName)
  if (!supported) return `This target does not speak ${moduleName}`
  if (!supported.versions.includes(ch.version)) {
    return `The ${moduleName} channel is at settings v${ch.version}; this factory reads v${supported.versions.join(", v")}`
  }
  if (usableKinds(target, ch, moduleName).length === 0) {
    return `The ${moduleName} channel carries none of the kinds this target speaks`
  }
  return null
}

// ---------------------------------------------------------------------------
// Artifact input matching (bundles and stagers)
// ---------------------------------------------------------------------------

export interface CandidateArtifactDescriptor {
  format: string
  platform: string
  traits: readonly string[]
  metadata?: unknown
}

export interface CandidateBuild {
  id: string
  description: string
  moduleName: string
  target: string
  kind: string
  platform: string
  createdAt?: string
  artifact?: {
    filename: string
    size: number
    format: string
    platform: string
    traits: readonly string[]
    metadata?: unknown
    deleted: boolean
  } | null
}

/**
 * Effective artifact descriptor of a succeeded build, falling back to the
 * factory's target schema for builds produced before v0.87.0 recorded
 * descriptor fields directly on artifact. Returns null if the build has no
 * live artifact bytes.
 */
export function candidateDescriptor(
  b: CandidateBuild,
  kinds?: ReadonlyMap<string, FactoryKind>,
): CandidateArtifactDescriptor | null {
  if (!b.artifact || b.artifact.deleted) return null
  const target = kinds?.get(b.moduleName)?.targets.find((t) => t.id === b.target)
  const format = b.artifact.format || target?.format || ""
  const platform = b.artifact.platform || b.platform
  const traits =
    b.artifact.traits.length > 0 ? b.artifact.traits : !b.artifact.format ? (target?.traits ?? []) : []
  return { format, platform, traits, metadata: b.artifact.metadata }
}

function hasPresentMetadata(meta: unknown, key: string): boolean {
  if (!isRecord(meta)) return false
  const v = meta[key]
  if (v === undefined || v === null) return false
  if (typeof v === "string") return v !== ""
  if (Array.isArray(v)) return v.length > 0
  if (isRecord(v)) return Object.keys(v).length > 0
  return true
}

/**
 * Why an artifact does not satisfy accepts, or null when it does. Mirrors
 * protocol.ArtifactAccepts.Matches.
 */
export function artifactMatchesIssue(
  art: CandidateArtifactDescriptor,
  accepts: ArtifactAccepts | null | undefined,
): string | null {
  if (!accepts) return null
  if (accepts.formats.length > 0 && !accepts.formats.includes(art.format)) {
    return `Format "${art.format}" is not one of ${accepts.formats.join(", ")}`
  }
  if (accepts.platforms.length > 0 && !onPlatform({ platforms: accepts.platforms }, art.platform)) {
    return `Platform "${art.platform}" does not match ${accepts.platforms.join(", ")}`
  }
  for (const tr of accepts.traits) {
    if (!art.traits.includes(tr)) return `Lacks required trait "${tr}"`
  }
  for (const tr of accepts.excludeTraits) {
    if (art.traits.includes(tr)) return `Has excluded trait "${tr}"`
  }
  for (const k of accepts.metadata) {
    if (!hasPresentMetadata(art.metadata, k)) return `Lacks required metadata "${k}"`
  }
  return null
}

export function artifactMatchesAccepts(
  art: CandidateArtifactDescriptor,
  accepts: ArtifactAccepts | null | undefined,
): boolean {
  return artifactMatchesIssue(art, accepts) === null
}

/** Human-readable accepts summary shown under an artifact input slot. */
export function acceptsSummary(
  input: Pick<TargetInput, "multiple" | "maxItems" | "accepts"> &
    Partial<Pick<TargetInput, "allowFiles" | "acceptFiles" | "maxFileSize">>,
): string {
  const parts: string[] = []
  const a = input.accepts
  if (a) {
    if (a.formats.length > 0) parts.push(`formats: ${a.formats.join(", ")}`)
    if (a.platforms.length > 0) parts.push(`platforms: ${a.platforms.join(", ")}`)
    if (a.traits.length > 0) parts.push(`traits: ${a.traits.join(", ")}`)
    if (a.excludeTraits.length > 0) parts.push(`excludes: ${a.excludeTraits.join(", ")}`)
    if (a.metadata.length > 0) parts.push(`metadata: ${a.metadata.join(", ")}`)
  }
  if (parts.length === 0) parts.push(input.allowFiles ? "Any build artifact or uploaded file" : "Any build artifact")
  else if (input.allowFiles) {
    const fileParts: string[] = []
    if (input.acceptFiles && input.acceptFiles.length > 0) fileParts.push(input.acceptFiles.join(", "))
    if (input.maxFileSize && input.maxFileSize > 0) fileParts.push(`up to ${humanizeBytes(input.maxFileSize)}`)
    parts.push(fileParts.length > 0 ? `or file (${fileParts.join(" · ")})` : "or uploaded file")
  }
  if (input.multiple) parts.push(`up to ${effectiveInputMaxItems(input)} items`)
  return parts.join(" · ")
}

/** Checks whether an uploaded file fits a TargetInput slot's acceptFiles and maxFileSize. */
export function fileInputFits(slot: Pick<TargetInput, "key" | "label" | "acceptFiles" | "maxFileSize">, file: FileLike): string | null {
  return fileFits(
    {
      key: slot.key,
      type: "file",
      label: slot.label,
      order: 0,
      required: false,
      accept: slot.acceptFiles,
      maxSize: slot.maxFileSize > 0 ? slot.maxFileSize : null,
    } as FieldDef,
    file,
  )
}

const COMMON_PLATFORMS = [
  "windows/amd64",
  "windows/386",
  "windows/arm64",
  "linux/amd64",
  "linux/386",
  "linux/arm64",
  "linux/arm",
  "darwin/amd64",
  "darwin/arm64",
]

/** Concrete platform options a raw file can declare for a slot with accepts.platforms. */
export function filePlatformOptions(acceptsPlatforms: readonly string[], targetPlatforms: readonly string[] = []): string[] {
  if (acceptsPlatforms.length === 0) return []
  const concrete = acceptsPlatforms.filter((p) => !p.includes("any"))
  if (concrete.length === acceptsPlatforms.length) return [...concrete]
  const pool = [...new Set([...concrete, ...targetPlatforms.filter((p) => !p.includes("any")), ...COMMON_PLATFORMS])]
  return pool.filter((p) => onPlatform({ platforms: [...acceptsPlatforms] }, p))
}

export interface BundleTargetOption {
  factory: FactoryKind
  target: Target
  slot: TargetInput
}

/**
 * Every target across registered factories that has an input slot accepting b's
 * artifact (and, when platformFrom names that slot, supports b's platform).
 * Bundle targets come before minion targets with inputs.
 */
export function compatibleBundleTargets(
  b: CandidateBuild,
  kinds: ReadonlyMap<string, FactoryKind>,
): BundleTargetOption[] {
  const art = candidateDescriptor(b, kinds)
  if (!art) return []
  const bundles: BundleTargetOption[] = []
  const others: BundleTargetOption[] = []
  for (const factory of kinds.values()) {
    for (const target of factory.targets) {
      if (target.inputs.length === 0) continue
      const slot = target.inputs.find(
        (s) =>
          artifactMatchesAccepts(art, s.accepts) &&
          (target.platformFrom !== s.key || target.platforms.includes(art.platform)),
      )
      if (!slot) continue
      const opt: BundleTargetOption = { factory, target, slot }
      if (target.kind === "bundle") bundles.push(opt)
      else others.push(opt)
    }
  }
  return [...bundles, ...others]
}

// ---------------------------------------------------------------------------
// The form
// ---------------------------------------------------------------------------

/** One connection: a channel kind, its settings, the factory's options for it. */
export interface ConnectionDraft {
  /** Tells connections apart while they move and go. */
  key: string
  moduleName: string
  /** The connection kind; "" for the first the target and the channel both support. Its settings and parameters are the ones below. */
  kind: string
  /** What the minion calls the connection; "" for "<channel>-<position>". */
  name: string
  /** The name is the operator's, not one a fill gave: the next fill keeps it. */
  named: boolean
  /** The operators' note on the connection: core keeps it, the factory never gets it. */
  description: string
  /** The description is the operator's: the next fill keeps it. */
  described: boolean
  /** The endpoint the settings were last filled from. */
  filledFrom: string | null
  /** The channel's connection settings. */
  settings: Record<string, Draft>
  /** The factory's connection parameters for the channel kind. */
  drafts: Record<string, Draft>
  /** What the form says about the connection: settings of another version, settings left out. */
  notes: string[]
  /** The connection's own failover settings; unset keys take the defaults. */
  failover?: ConnectionFailover
}

export interface BuildForm {
  /** What the build is for: the operators' note, required. */
  description: string
  target: string
  platform: string
  drafts: Record<string, Draft>
  /** Selected upstream builds or uploaded files by declared TargetInput key. */
  inputs: Record<string, InputBinding[]>
  /** The commands picked, the target's required ones among them, in the factory's order. */
  commands: string[]
  connections: ConnectionDraft[]
  /** How the minion moves between its connections on its own. */
  failover: FailoverPolicy
  /** How many tasks the minion runs at once, as typed; "" for a factory whose minions take no limit. */
  maxTasks: string
  /** Whether the build packs its messages; kept, unused, for a factory whose minions inflate nothing. */
  compression: boolean
  /** Whether core draws the build's own exit codes; kept, unused, for a factory without them. */
  uniqueErrorCodes: boolean
  /** Whether the build includes the runtime command loader; kept, unused, for targets without one. */
  commandLoader: boolean
}

/** A connection as an earlier build's turns into ("Build again"). */
export interface ConnectionSource {
  moduleName: string
  kind?: string | null
  name?: string | null
  description?: string | null
  /** The channel's settings version they were saved against. */
  schemaVersion?: number | null
  settings?: Record<string, unknown> | null
  values?: Record<string, unknown> | null
  notes?: readonly string[]
  failover?: ConnectionFailover
}

/** What a form is filled from: an earlier build ("Build again"). */
export interface FormSource {
  description?: string | null
  target: string
  platform?: string | null
  values?: Record<string, unknown> | null
  /** Bound source builds or files by input slot key. */
  inputs?: Record<string, readonly FormInputSourceItem[]> | null
  /** The commands it had; none named: the target's defaults. */
  commands?: readonly string[] | null
  connections?: readonly ConnectionSource[]
  failover?: FailoverPolicy
  /** How many tasks at once it had; none for a factory without the limit. */
  maxTasks?: number | null
  /** Whether it packed its messages; none: on. */
  compression?: boolean | null
  /** Whether core drew its own exit codes; none: on. */
  uniqueErrorCodes?: boolean | null
  /** Whether the build included the runtime command loader; none: on. */
  commandLoader?: boolean | null
}

/** Creates a file InputBinding with initialized drafts for slot.fileMetadata. */
export function fileInputBinding(
  slot: TargetInput | undefined,
  fileId: string,
  platform?: string,
  metadataValues?: Record<string, unknown> | null,
  filename?: string,
): Extract<InputBinding, { source: "file" }> {
  const fn = filename?.trim()
  return {
    source: "file",
    fileId: fileId.trim(),
    ...(fn ? { filename: fn } : {}),
    ...(platform ? { platform } : {}),
    metadata: draftsFor(slot?.fileMetadata ?? [], metadataValues),
  }
}

/** Normalizes input bindings for target's declared input slots. */
export function inputsForTarget(
  target: Target | undefined,
  raw?: Record<string, readonly FormInputSourceItem[]> | null,
): Record<string, InputBinding[]> {
  const out: Record<string, InputBinding[]> = {}
  for (const slot of target?.inputs ?? []) {
    const items: InputBinding[] = []
    for (const entry of raw?.[slot.key] ?? []) {
      if (typeof entry === "string") {
        const id = entry.trim()
        if (id) items.push({ source: "build", buildId: id })
      } else if (entry.source === "build") {
        const id = entry.buildId.trim()
        const fn = entry.filename?.trim()
        if (id) items.push({ source: "build", buildId: id, ...(fn ? { filename: fn } : {}) })
      } else if (entry.source === "file") {
        const id = entry.fileId.trim()
        if (!id) continue
        if ("metadataValues" in entry) {
          items.push(fileInputBinding(slot, id, entry.platform, entry.metadataValues, entry.filename))
        } else {
          const drafts = draftsFor(slot.fileMetadata, null)
          const existingMeta = "metadata" in entry ? entry.metadata : undefined
          for (const f of slot.fileMetadata) {
            if (existingMeta?.[f.key]) drafts[f.key] = existingMeta[f.key]
          }
          const fn = entry.filename?.trim()
          items.push({
            source: "file",
            fileId: id,
            ...(fn ? { filename: fn } : {}),
            ...(entry.platform ? { platform: entry.platform } : {}),
            metadata: drafts,
          })
        }
      }
    }
    out[slot.key] = slot.multiple ? items : items.slice(0, 1)
  }
  return out
}

/**
 * Serializes form input slots into the JSON object BuildInput.inputs takes,
 * evaluating any file_metadata drafts into values (and recording errors when
 * errors map is passed), or null when target declares no inputs.
 */
export function serializeInputs(
  target: Target | undefined,
  inputs: Record<string, readonly InputBinding[]>,
  errors?: Record<string, string>,
): Record<string, InputBindingJSON | InputBindingJSON[]> | null {
  if (!target || target.inputs.length === 0) return null
  const out: Record<string, InputBindingJSON | InputBindingJSON[]> = {}
  for (const slot of target.inputs) {
    const items = inputs[slot.key] ?? []
    const serialized: InputBindingJSON[] = []
    items.forEach((item, i) => {
      const at = slot.multiple ? `inputs.${slot.key}[${i}]` : `inputs.${slot.key}`
      const fn = item.filename?.trim()
      if (item.source === "build") {
        const id = item.buildId.trim()
        if (!id) return
        serialized.push(fn ? { build_id: id, filename: fn } : id)
      } else {
        const id = item.fileId.trim()
        if (!id) return
        const errs: Record<string, string> = errors ?? {}
        const meta =
          slot.fileMetadata.length > 0
            ? evaluateFields(`${at}.metadata.`, slot.fileMetadata, item.metadata ?? {}, errs)
            : {}
        serialized.push({
          file_id: id,
          ...(fn ? { filename: fn } : {}),
          ...(item.platform ? { platform: item.platform } : {}),
          ...(Object.keys(meta).length > 0 ? { metadata: meta } : {}),
        })
      }
    })
    if (serialized.length === 0) continue
    out[slot.key] = slot.multiple ? serialized : serialized[0]
  }
  return out
}

/**
 * When target declares platformFrom, returns the platform derived from the
 * Logos build bound to that slot ("" when none is selected yet, null when
 * target has no platformFrom, when a raw file is bound to that slot so the
 * operator chooses platform explicitly, or when the bound build is not in
 * candidates).
 */
export function derivedPlatformOf(
  target: Target | undefined,
  inputs: Record<string, readonly InputBinding[]>,
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): string | null {
  if (!target?.platformFrom) return null
  const items = inputs[target.platformFrom] ?? []
  if (items.length === 0) return ""
  const first = items[0]
  if (first.source === "file") return null
  const cand = candidates?.get(first.buildId) ?? candidates?.get(first.buildId.toLowerCase())
  if (!cand) return null
  return candidateDescriptor(cand, allKinds)?.platform ?? cand.platform
}

/**
 * Drafts for fields from values, a field values do not set filled in with its
 * default: the form shows what the build will use, not empty fields.
 */
export function draftsFor(
  fields: readonly FieldDef[],
  values: Record<string, unknown> | null | undefined,
): Record<string, Draft> {
  const out: Record<string, Draft> = {}
  for (const f of fields) out[f.key] = initialDraft(f, values?.[f.key] ?? f.default ?? null, AS_TEXT)
  return out
}

let lastKey = 0

/**
 * A connection of target through ch (undefined: the channel declares no
 * settings now), from source: its kind is the source's ("" none), its
 * settings and parameters those of that kind, or of the first the target and
 * the channel both support.
 */
export function connectionDraft(
  kind: FactoryKind,
  ch: ChannelKind | undefined,
  source: ConnectionSource,
  target: Target | undefined,
): ConnectionDraft {
  const notes = [...(source.notes ?? [])]
  if (ch && typeof source.schemaVersion === "number" && source.schemaVersion !== ch.version) {
    notes.unshift(`Saved for ${ch.name} settings v${source.schemaVersion}; the channel is at v${ch.version}. Check the settings.`)
  }
  const connKind = source.kind || usableKinds(target, ch, source.moduleName)[0] || ""
  return {
    key: `connection-${++lastKey}`,
    moduleName: source.moduleName,
    kind: source.kind ?? "",
    name: source.name ?? "",
    named: !!source.name?.trim(),
    description: source.description ?? "",
    described: !!source.description?.trim(),
    filledFrom: null,
    settings: draftsFor(settingFields(ch, connKind), source.settings),
    drafts: draftsFor(paramFields(kind, source.moduleName, connKind), source.values),
    notes,
    ...(source.failover ? { failover: source.failover } : {}),
  }
}

/**
 * The connection with another kind: the settings and the factory's
 * parameters of that kind, each keeping what it had where a field of the same
 * key carries over.
 */
export function withKind(
  c: ConnectionDraft,
  connKind: string,
  ch: ChannelKind | undefined,
  factory: FactoryKind,
): ConnectionDraft {
  const carry = (fields: readonly FieldDef[], had: Record<string, Draft>) => {
    const out = draftsFor(fields, null)
    for (const f of fields) if (had[f.key]) out[f.key] = had[f.key]
    return out
  }
  return {
    ...c,
    kind: connKind,
    settings: carry(settingFields(ch, connKind), c.settings),
    drafts: carry(paramFields(factory, c.moduleName, connKind), c.drafts),
  }
}

/**
 * The connection with its kind and settings replaced by an endpoint's (the
 * factory's parameters follow the kind). It takes the endpoint's slug and
 * description too, unless the operator wrote their own: the connection named
 * the first of slug, slug-2, -3… no other connection is called (taken).
 */
export function fillFromEndpoint(
  c: ConnectionDraft,
  ch: ChannelKind,
  factory: FactoryKind,
  ep: { name: string; slug: string; kind: string; description?: string | null; values?: unknown },
  taken: Iterable<string> = [],
): ConnectionDraft {
  return {
    ...withKind(c, ep.kind, ch, factory),
    name: c.named ? c.name : freeSlug(ep.slug, taken, ""),
    description: c.described ? c.description : (ep.description ?? ""),
    filledFrom: ep.name,
    settings: draftsFor(settingFields(ch, ep.kind), isRecord(ep.values) ? ep.values : null),
    notes: [],
  }
}

/** A connection as a new endpoint of its channel, and what keeps it from being one. */
export interface EndpointDraft {
  /** The connection's name, or its default, made free of taken. */
  name: string
  description: string
  /** The connection kind, the endpoint's. */
  kind: string
  /** The settings set, as an endpoint stores them; the factory's parameters are no endpoint's. */
  values: Record<string, unknown>
  /** Settings an endpoint cannot take as they are: it needs every required one, valid. */
  problems: { label: string; message: string }[]
}

/**
 * What saving connection i (c) of kind connKind (its effective kind) as an
 * endpoint makes. Its name is the connection's; the form asks the server for
 * a free one like it.
 */
export function endpointFromConnection(
  c: ConnectionDraft,
  i: number,
  channel: ChannelKind,
  connKind: string,
): EndpointDraft {
  const fields = settingFields(channel, connKind)
  const { values, errors } = evaluateEndpoint(fields, c.settings)
  return {
    name: c.name.trim() || defaultConnectionName(c.moduleName, i),
    description: c.description.trim(),
    kind: connKind,
    values,
    problems: fields.filter((f) => errors[f.key]).map((f) => ({ label: f.label, message: errors[f.key] })),
  }
}

/** The names the connections go by, theirs or the server's default. */
export function connectionNames(connections: readonly Pick<ConnectionDraft, "moduleName" | "name">[]): string[] {
  return connections.map((c, i) => c.name.trim() || defaultConnectionName(c.moduleName, i))
}

/**
 * A connection's settings for one line, what tells it from others: the ones
 * the channel's summary names for connection kind connKind, in its order,
 * those set ("url-based · https://edge.example.com"); without a summary,
 * the first two settings set. The same everywhere a connection is listed.
 */
export function settingsSummary(channel: ChannelKind | undefined, connKind: string, values: unknown): string {
  const kind = connectionKind(channel, connKind)
  const rows = settingRows(kind?.fields, isRecord(values) ? values : {})
  const summary = kind?.summary ?? []
  const shown =
    summary.length > 0
      ? summary.flatMap((key) => rows.filter((r) => r.key === key))
      : rows.slice(0, 2)
  return shown.map((r) => r.text).join(" · ")
}

/** The name the server gives connection i when it has none. */
export function defaultConnectionName(moduleName: string, i: number): string {
  return `${moduleName}-${i + 1}`
}

/** A form's start: the source's settings, or the first target with its only platform when it has one. */
export function initialForm(
  kind: FactoryKind,
  source: FormSource | null,
  channels: ReadonlyMap<string, ChannelKind>,
): BuildForm {
  const target = kind.targets.find((t) => t.id === source?.target) ?? kind.targets[0]
  const inputs = inputsForTarget(target, source?.inputs)
  const platform =
    source?.platform && target?.platforms.includes(source.platform)
      ? source.platform
      : target?.platformFrom
        ? ""
        : target?.platforms.length === 1
          ? target.platforms[0]
          : ""
  return {
    description: source?.description ?? "",
    target: target?.id ?? "",
    platform,
    drafts: draftsFor(targetFields(kind, target), source?.values),
    inputs,
    commands: isBundleTarget(target)
      ? []
      : source?.commands
        ? pickedCommands(kind, target, source.commands, platform)
        : defaultCommands(kind, target, platform),
    connections: isBundleTarget(target)
      ? []
      : (source?.connections ?? []).map((c) => connectionDraft(kind, channels.get(c.moduleName), c, target)),
    failover: source?.failover ?? { ...DEFAULT_FAILOVER },
    maxTasks: kind.maxTasks ? String(source?.maxTasks ?? DEFAULT_MAX_TASKS) : "",
    compression: source?.compression ?? true,
    uniqueErrorCodes: source?.uniqueErrorCodes ?? true,
    commandLoader: source?.commandLoader ?? true,
  }
}

/** What "Bundle…" fills the form with for a compatible factory and optional target id. */
export function sourceFromBundle(
  kind: FactoryKind,
  sourceBuild: CandidateBuild,
  preferredTargetId?: string | null,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): FormSource {
  const art = candidateDescriptor(sourceBuild, allKinds)
  const matchesSlot = (t: Target, s: TargetInput) =>
    art !== null &&
    artifactMatchesAccepts(art, s.accepts) &&
    (t.platformFrom !== s.key || t.platforms.includes(art.platform))
  const target =
    (preferredTargetId ? kind.targets.find((t) => t.id === preferredTargetId) : undefined) ??
    kind.targets.find((t) => t.kind === "bundle" && t.inputs.some((s) => matchesSlot(t, s))) ??
    kind.targets.find((t) => t.inputs.some((s) => matchesSlot(t, s))) ??
    kind.targets[0]
  const slot = target?.inputs.find((s) => matchesSlot(target, s)) ?? target?.inputs[0]
  const artPlatform = art?.platform ?? sourceBuild.platform
  const platform =
    target?.platformFrom && slot && target.platformFrom === slot.key
      ? artPlatform
      : target?.platforms.includes(artPlatform)
        ? artPlatform
        : target?.platforms.length === 1
          ? target.platforms[0]
          : ""
  return {
    description: "",
    target: target?.id ?? "",
    platform,
    inputs: slot ? { [slot.key]: [sourceBuild.id] } : {},
  }
}

/** A build as its record holds it, for what is read back from it. */
export interface BuildRecordLike {
  description?: string | null
  target: string
  kind?: string | null
  platform: string
  values?: unknown
  inputs?: readonly {
    key: string
    source?: string
    buildId?: string | null
    fileId?: string | null
    filename?: string | null
    platform?: string
    metadata?: unknown
  }[] | null
  /** The commands the minion was built with. */
  commands?: readonly string[] | null
  /** What the factory got: [{endpoint: <export>, values}]. */
  connections?: unknown
  /** The operators' notes on the connections, by position. */
  connectionDescriptions?: readonly string[] | null
  /** The failover policy as the factory got it. */
  failover?: unknown
  /** How many tasks at once the factory got; none for a factory without the limit. */
  maxTasks?: number | null
  /** The algorithm it packed its messages with; none when it packed none. */
  compression?: string | null
  /** Core drew its own exit codes. */
  uniqueErrorCodes?: boolean | null
  /** The build included the runtime command loader. */
  commandLoader?: boolean | null
  /** The factory instance it was pinned to; none for Auto. */
  pinnedInstance?: string | null
}

/** One of a build record's connections, as far as it reads. */
function recordedConnection(raw: unknown) {
  const rec = isRecord(raw) ? raw : {}
  const ep = isRecord(rec.endpoint) ? rec.endpoint : {}
  const channel = isRecord(ep.channel) ? ep.channel : {}
  return {
    moduleName: typeof channel.module_name === "string" ? channel.module_name : "",
    /** The connection kind, the endpoint's. */
    kind: typeof ep.kind === "string" ? ep.kind : "",
    name: typeof ep.name === "string" ? ep.name : "",
    schemaVersion: typeof channel.schema_version === "number" ? channel.schema_version : null,
    params: isRecord(ep.params) ? ep.params : {},
    values: isRecord(rec.values) ? rec.values : {},
    failover: recordConnectionFailover(rec.failover),
  }
}

/** A build record's connections as far as they read, with the operators' notes. */
export function recordedConnections(build: Pick<BuildRecordLike, "connections" | "connectionDescriptions">) {
  const records = Array.isArray(build.connections) ? build.connections : []
  return records.map((raw: unknown, i) => ({
    ...recordedConnection(raw),
    description: build.connectionDescriptions?.[i] ?? "",
  }))
}

/** A build's connections as its page lists them: who, where, and the operators' note. */
export function buildConnectionRows(
  build: Pick<BuildRecordLike, "connections" | "connectionDescriptions">,
  channels: ReadonlyMap<string, ChannelKind>,
): { moduleName: string; kind: string; name: string; address: string; description: string }[] {
  const records = Array.isArray(build.connections) ? build.connections : []
  return records.map((raw: unknown, i) => {
    const c = recordedConnection(raw)
    return {
      moduleName: c.moduleName,
      kind: c.kind,
      name: c.name,
      // The channel's first setting, usually where the minion connects.
      address: settingsSummary(channels.get(c.moduleName), c.kind, c.params),
      description: build.connectionDescriptions?.[i] ?? "",
    }
  })
}

/**
 * What "build again" fills the form with. A build holds every default
 * filled in: values equal to today's defaults are left out, so they read as
 * defaults; so are connection names the server gave, and settings the channel
 * no longer declares, with a note. Its commands are picked again, those the
 * target no longer has aside, and each composite with no op of its own whose
 * commands the build all has: it builds nothing, so it is in no build's
 * commands, but the build's sessions have it (composedOf).
 */
export function sourceFromBuild(
  kind: FactoryKind,
  build: BuildRecordLike,
  channels: ReadonlyMap<string, ChannelKind>,
): FormSource {
  const target = kind.targets.find((t) => t.id === build.target)
  const records = Array.isArray(build.connections) ? build.connections : []
  const connections = records.map((raw: unknown, i): ConnectionSource => {
    const { moduleName, kind: connKind, name, schemaVersion, params, values, failover } = recordedConnection(raw)
    const ch = channels.get(moduleName)
    const notes: string[] = []
    const fields = settingFields(ch, connKind)
    const dropped = ch ? Object.keys(params).filter((k) => !fields.some((f) => f.key === k)) : []
    if (ch && dropped.length > 0) {
      notes.push(`Left out, not ${connKind} settings of ${moduleName} v${ch.version}: ${dropped.sort().join(", ")}.`)
    }
    return {
      moduleName,
      kind: connKind || null,
      name: name !== "" && name !== defaultConnectionName(moduleName, i) ? name : null,
      description: build.connectionDescriptions?.[i] || null,
      schemaVersion,
      settings: withoutDefaults(fields, params),
      values: withoutDefaults(paramFields(kind, moduleName, connKind), values),
      notes,
      ...(failover ? { failover } : {}),
    }
  })
  const inputs: Record<string, FormInputSourceItem[]> = {}
  for (const ref of build.inputs ?? []) {
    let item: FormInputSourceItem | null = null
    if (ref.source === "file" && ref.fileId) {
      item = {
        source: "file",
        fileId: ref.fileId,
        ...(ref.filename ? { filename: ref.filename } : {}),
        ...(ref.platform && ref.platform !== "any/any" ? { platform: ref.platform } : {}),
        metadataValues: isRecord(ref.metadata) ? ref.metadata : {},
      }
    } else if (ref.buildId) {
      item = {
        source: "build",
        buildId: ref.buildId,
        ...(ref.filename ? { filename: ref.filename } : {}),
      }
    }
    if (!item) continue
    if (!inputs[ref.key]) inputs[ref.key] = [item]
    else inputs[ref.key].push(item)
  }
  const bundle = isBundleTarget(target) || build.kind === "bundle"
  return {
    description: build.description,
    target: build.target,
    platform: build.platform,
    values: withoutDefaults(targetFields(kind, target, build.platform), isRecord(build.values) ? build.values : {}),
    inputs,
    commands: bundle
      ? null
      : build.commands
        ? [...build.commands, ...composedOf(kind, target, build.platform, build.commands)]
        : null,
    connections: bundle ? [] : connections,
    failover: recordFailover(build.failover),
    maxTasks: build.maxTasks ?? null,
    compression: build.compression != null,
    uniqueErrorCodes: build.uniqueErrorCodes ?? null,
    commandLoader: build.commandLoader ?? null,
  }
}

/**
 * The composites with no op of their own that a build of target for
 * platform has every command of (they use): none is among a build's
 * commands, as it builds nothing, but its sessions have it (the protocol's
 * SessionCommands), and so does the form made again from it.
 */
function composedOf(kind: FactoryKind, target: Target | undefined, platform: string, commands: readonly string[]): string[] {
  return targetCommands(kind, target, platform)
    .filter((c) => c.composite && c.op === 0 && c.uses.length > 0 && c.uses.every((u) => commands.includes(u)))
    .map((c) => c.id)
}

/** values of fields, but those equal to their field's default. */
function withoutDefaults(fields: readonly FieldDef[], values: Record<string, unknown>): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const f of fields) {
    const v = values[f.key]
    if (v !== undefined && v !== null && !sameJSON(v, f.default)) out[f.key] = v
  }
  return out
}

/** One connection as createBuild takes it. */
export interface ConnectionInput {
  moduleName: string
  /** The connection kind; null for the first the target and the channel both support. */
  kind?: string | null
  name: string | null
  description: string | null
  settings: Record<string, unknown>
  values: Record<string, unknown>
  /** The connection's own failover settings; null for none. */
  failover?: ConnectionFailover | null
}

/** What createBuild takes from the form. */
export interface FormInput {
  description: string
  target: string
  platform: string
  values: Record<string, unknown>
  inputs?: Record<string, InputBindingJSON | InputBindingJSON[]> | null
  commands: string[] | null
  connections: ConnectionInput[] | null
  failover: FailoverPolicy | null
  /** How many tasks the minion runs at once; null for a factory without the limit (or a bundle). */
  maxTasks: number | null
  /** Whether the build packs its messages; null for a factory whose minions inflate nothing (or a bundle). */
  compression: boolean | null
  /** Whether core draws the build's own exit codes; null for a factory without them (or a bundle). */
  uniqueErrorCodes: boolean | null
  /** Whether the build includes the runtime command loader; null for targets without one (or a bundle). */
  commandLoader: boolean | null
}

/**
 * The values fields' drafts hold, adding their errors under prefix: those at
 * their default left to the server's. A field that does not apply (its
 * when: a channel's setting by another) is neither sent nor checked, as the
 * form does not show it.
 */
export function evaluateFields(
  prefix: string,
  fields: readonly FieldDef[],
  drafts: Record<string, Draft>,
  errors: Record<string, string>,
): Record<string, unknown> {
  const values: Record<string, unknown> = {}
  for (const f of fields) {
    if (!fieldApplies(f, fields, drafts)) continue
    const parsed = parseDraft(f, drafts[f.key] ?? emptyDraft(f, AS_TEXT))
    if (!parsed.ok) {
      errors[prefix + f.key] = parsed.error
      continue
    }
    const v = parsed.value
    const error = validateValue(f, v, { fallback: f.default })
    if (error) errors[prefix + f.key] = error
    // At its default (the form starts there), left to the server's default.
    else if (v !== null && v !== undefined && !sameJSON(v, f.default)) values[f.key] = v
  }
  return values
}

/** The longest description core takes, of a build and of a connection, in characters. */
const MAX_DESCRIPTION = 500

const BUILD_UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/**
 * Why an entry filename override is invalid, or null when empty or valid.
 * Mirrors isValidPlainFilename in core: plain filename with no path separators,
 * no control characters, not "." or "..", and at most 255 UTF-8 bytes.
 */
export function plainFilenameError(raw: string): string | null {
  const fn = raw.trim()
  if (fn === "") return null
  if (
    fn.includes("/") ||
    fn.includes("\\") ||
    // eslint-disable-next-line no-control-regex
    /[\u0000-\u001f\u007f-\u009f]/.test(fn) ||
    fn === "." ||
    fn === ".." ||
    new TextEncoder().encode(fn).length > 255
  ) {
    return "Must be a plain filename without path separators"
  }
  return null
}

/** What checkBuild looks at: a build's own parts, its values aside. */
export interface BuildShape {
  description: string
  target: string
  platform: string
  inputs?: Record<string, readonly InputBinding[]>
  commands: readonly string[]
  connections: readonly { moduleName: string; kind: string; name: string; description: string }[]
}

/**
 * Adds to errors what a build needs besides valid values: a description, a
 * target and one of its platforms (or a derived platformFrom input), valid
 * artifact/file inputs, and on minion targets the target's required commands and
 * at least one valid connection.
 */
export function checkBuild(
  kind: FactoryKind,
  b: BuildShape,
  channels: ReadonlyMap<string, ChannelKind>,
  errors: Record<string, string>,
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
  filesById?: ReadonlyMap<string, FileLike>,
) {
  const description = b.description.trim()
  if (description === "") errors.description = "Required"
  else if ([...description].length > MAX_DESCRIPTION) errors.description = `At most ${MAX_DESCRIPTION} characters`
  const target = kind.targets.find((t) => t.id === b.target)
  if (!target) errors.target = "Pick a target"

  if (target && target.inputs.length > 0) {
    const distinct = new Set<string>()
    let totalSupplied = 0
    for (const slot of target.inputs) {
      const items = b.inputs?.[slot.key] ?? []
      if (items.length === 0) {
        if (slot.required) errors[`inputs.${slot.key}`] = "Required"
        continue
      }
      totalSupplied += items.length
      if (!slot.multiple && items.length > 1) {
        errors[`inputs.${slot.key}`] = "Takes a single item"
        continue
      }
      const max = effectiveInputMaxItems(slot)
      if (slot.multiple && items.length > max) {
        errors[`inputs.${slot.key}`] = `At most ${max} items`
        continue
      }
      const seenInSlot = new Set<string>()
      items.forEach((item, i) => {
        const at = slot.multiple ? `inputs.${slot.key}[${i}]` : `inputs.${slot.key}`
        const fnErr = plainFilenameError(item.filename ?? "")
        if (fnErr) {
          errors[`${at}.filename`] = fnErr
        }
        if (item.source === "file") {
          if (!slot.allowFiles) {
            errors[at] = `Slot "${slot.key}" does not accept raw files`
            return
          }
          const id = item.fileId.trim()
          if (!BUILD_UUID.test(id)) {
            errors[at] = "Must be a file ID (UUID)"
            return
          }
          const seenKey = `file:${id.toLowerCase()}`
          if (seenInSlot.has(seenKey)) {
            errors[at] = "Listed twice"
            return
          }
          seenInSlot.add(seenKey)
          distinct.add(seenKey)
          const file = filesById?.get(id) ?? filesById?.get(id.toLowerCase())
          if (file) {
            const misfit = fileInputFits(slot, file)
            if (misfit) errors[at] = misfit
          }
          if (target.platformFrom !== slot.key && (slot.accepts?.platforms.length ?? 0) > 0) {
            if (!item.platform) {
              errors[`${at}.platform`] = "Pick a platform"
            } else if (!onPlatform({ platforms: slot.accepts!.platforms }, item.platform)) {
              errors[`${at}.platform`] = `Platform "${item.platform}" does not match ${slot.accepts!.platforms.join(", ")}`
            }
          }
          return
        }
        const id = item.buildId.trim()
        if (slot.requireBuildFilename && !(item.filename ?? "").trim()) {
          errors[`${at}.filename`] = "Required"
        }
        if (!BUILD_UUID.test(id)) {
          errors[at] = "Must be a build ID (UUID)"
          return
        }
        const seenKey = `build:${id.toLowerCase()}`
        if (seenInSlot.has(seenKey)) {
          errors[at] = "Listed twice"
          return
        }
        seenInSlot.add(seenKey)
        distinct.add(seenKey)
        const cand = candidates?.get(id.toLowerCase()) ?? candidates?.get(id)
        if (cand) {
          const desc = candidateDescriptor(cand, allKinds)
          if (!desc) {
            errors[at] = "Build artifact is no longer available"
          } else {
            const issue = artifactMatchesIssue(desc, slot.accepts)
            if (issue) errors[at] = issue
          }
        }
      })
    }
    if (distinct.size > MAX_BUILD_TOTAL_INPUTS) {
      errors.inputs = `At most ${MAX_BUILD_TOTAL_INPUTS} distinct inputs`
    } else if (target.kind === "bundle" && totalSupplied === 0 && !target.inputs.some((s) => s.required)) {
      errors.inputs = "Pick at least one input"
    }
  }

  if (target) {
    if (target.platformFrom) {
      const bound = b.inputs?.[target.platformFrom]?.[0]
      if (bound?.source === "file") {
        const slot = target.inputs.find((s) => s.key === target.platformFrom)
        if (b.platform === "") errors.platform = "Pick a platform"
        else if (!target.platforms.includes(b.platform)) errors.platform = "Not a platform of this target"
        else if ((slot?.accepts?.platforms.length ?? 0) > 0 && !onPlatform({ platforms: slot!.accepts!.platforms }, b.platform)) {
          errors.platform = `Platform "${b.platform}" does not match ${slot!.accepts!.platforms.join(", ")}`
        }
      } else {
        const derived = derivedPlatformOf(target, b.inputs ?? {}, candidates, allKinds)
        if (derived && !target.platforms.includes(derived)) {
          errors[`inputs.${target.platformFrom}`] ??= `Platform "${derived}" is not supported by this target`
        } else if (b.platform !== "" && !target.platforms.includes(b.platform)) {
          errors.platform = "Not a platform of this target"
        } else if (derived && b.platform !== "" && b.platform !== derived) {
          errors.platform = `Must match ${target.platformFrom} (${derived})`
        }
      }
    } else if (b.platform === "") {
      errors.platform = "Pick a platform"
    } else if (!target.platforms.includes(b.platform)) {
      errors.platform = "Not a platform of this target"
    }
  }

  if (isBundleTarget(target)) {
    if (b.commands.length > 0) errors.commands = "A bundle target takes no commands"
    if (b.connections.length > 0) errors.connections = "A bundle target takes no connections"
    return
  }

  // The form cannot leave a required command out; the JSON tab can.
  const listed = new Set(b.commands)
  const missing = targetCommands(kind, target, b.platform).filter((c) => c.required && !listed.has(c.id))
  if (missing.length > 0) {
    errors.commands = `The ${target!.id} target requires ${missing.map((c) => c.id).join(", ")}`
  }

  if (b.connections.length === 0) errors.connections = "Add at least one connection"
  const named = new Map<string, number>()
  b.connections.forEach((c, i) => {
    const at = `connections[${i}]`
    const why = channelUnusable(target, c.moduleName, channels)
    if (why) errors[at] = why
    else if (c.kind && !usableKinds(target, channels.get(c.moduleName), c.moduleName).includes(c.kind)) {
      errors[`${at}.kind`] = `Not a kind both this target and the ${c.moduleName} channel support`
    }
    const name = c.name.trim()
    const resolved = name || defaultConnectionName(c.moduleName, i)
    const nameErr = name === "" ? null : slugError(name)
    if (nameErr) errors[`${at}.name`] = nameErr
    else if (named.has(resolved)) errors[`${at}.name`] = `Connection ${named.get(resolved)! + 1} is called ${resolved} too`
    else named.set(resolved, i)
    if ([...c.description.trim()].length > MAX_DESCRIPTION) errors[`${at}.description`] = `At most ${MAX_DESCRIPTION} characters`
  })
}

/**
 * The form as createBuild takes it, and its errors: a build needs a
 * description, a platform (or platformFrom input), valid inputs, and on minion
 * targets a connection and every required value and setting.
 */
export function evaluateForm(
  kind: FactoryKind,
  form: BuildForm,
  channels: ReadonlyMap<string, ChannelKind>,
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
  filesById?: ReadonlyMap<string, FileLike>,
): { input: FormInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {}
  const target = kind.targets.find((t) => t.id === form.target)
  const derived = derivedPlatformOf(target, form.inputs, candidates, allKinds)
  const effectivePlatform = derived !== null && derived !== "" ? derived : form.platform
  checkBuild(kind, { ...form, platform: effectivePlatform }, channels, errors, candidates, allKinds, filesById)
  const values = evaluateFields("values.", targetFields(kind, target, effectivePlatform), form.drafts, errors)
  const serializedInputs = serializeInputs(target, form.inputs, errors)
  if (isBundleTarget(target)) {
    return {
      input: {
        description: form.description.trim(),
        target: form.target,
        platform: effectivePlatform,
        values,
        ...(serializedInputs !== null ? { inputs: serializedInputs } : {}),
        commands: null,
        connections: null,
        failover: null,
        maxTasks: null,
        compression: null,
        uniqueErrorCodes: null,
        commandLoader: null,
      },
      errors,
    }
  }
  const connections = form.connections.map((c, i): ConnectionInput => {
    const at = `connections[${i}]`
    const ch = channels.get(c.moduleName)
    const connKind = effectiveKind(c, target, ch)
    connectionFailoverErrors(at, c.failover, errors)
    return {
      moduleName: c.moduleName,
      kind: c.kind || null,
      name: c.name.trim() || null,
      description: c.description.trim() || null,
      settings: evaluateFields(`${at}.settings.`, settingFields(ch, connKind), c.settings, errors),
      values: evaluateFields(`${at}.values.`, paramFields(kind, c.moduleName, connKind), c.drafts, errors),
      failover: connectionFailoverInput(c.failover),
    }
  })
  failoverErrors(form.failover, errors)
  let maxTasks: number | null = null
  if (kind.maxTasks) {
    const parsed = parseMaxTasks(form.maxTasks)
    if (parsed.ok) maxTasks = parsed.value
    else errors.maxTasks = parsed.error
  }
  const input: FormInput = {
    description: form.description.trim(),
    target: form.target,
    platform: effectivePlatform,
    values,
    ...(serializedInputs !== null ? { inputs: serializedInputs } : {}),
    commands: form.commands,
    connections,
    failover: form.failover,
    maxTasks,
    compression: kind.compression ? form.compression : null,
    uniqueErrorCodes: kind.errorCodesPerBuild ? form.uniqueErrorCodes : null,
    commandLoader: target?.hasCommandLoader ? form.commandLoader : null,
  }
  return { input, errors }
}

/**
 * The form with another target: drafts for its fields, kept where they carry
 * over, input slots carried where keys match, and so its commands.
 */
export function withTarget(
  kind: FactoryKind,
  form: BuildForm,
  targetId: string,
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): BuildForm {
  const target = kind.targets.find((t) => t.id === targetId)
  const drafts: Record<string, Draft> = {}
  for (const f of targetFields(kind, target)) {
    drafts[f.key] = form.drafts[f.key] ?? initialDraft(f, f.default ?? null, AS_TEXT)
  }
  const inputs = inputsForTarget(target, form.inputs)
  const derived = derivedPlatformOf(target, inputs, candidates, allKinds)
  const before = kind.targets.find((t) => t.id === form.target)
  const platform =
    derived !== null
      ? derived
      : target?.platforms.includes(form.platform)
        ? form.platform
        : target?.platforms.length === 1
          ? target.platforms[0]
          : ""
  if (isBundleTarget(target)) {
    return { ...form, target: targetId, platform, drafts, inputs, commands: [], connections: [] }
  }
  const had = new Set(targetCommands(kind, before, form.platform).map((c) => c.id))
  const picked = targetCommands(kind, target, platform).filter((c) => (had.has(c.id) ? form.commands.includes(c.id) : c.default))
  return {
    ...form,
    target: targetId,
    platform,
    drafts,
    inputs,
    commands: pickedCommands(kind, target, picked.map((c) => c.id), platform),
  }
}

/**
 * Updates an artifact input slot on the form, automatically updating platform
 * (and platform-specific commands on minion targets) when target.platformFrom
 * points to that slot.
 */
export function withInput(
  kind: FactoryKind,
  form: BuildForm,
  slotKey: string,
  items: readonly FormInputSourceItem[],
  candidates?: ReadonlyMap<string, CandidateBuild>,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): BuildForm {
  const target = kind.targets.find((t) => t.id === form.target)
  const nextInputs = inputsForTarget(target, { ...form.inputs, [slotKey]: items })
  const next = { ...form, inputs: nextInputs }
  if (target?.platformFrom === slotKey) {
    const derived = derivedPlatformOf(target, nextInputs, candidates, allKinds)
    if (derived !== null) {
      return isBundleTarget(target) ? { ...next, platform: derived } : withPlatform(kind, next, derived)
    }
    // Raw file bound to platformFrom: keep existing valid platform or auto-pick if only one target platform fits.
    const slot = target.inputs.find((s) => s.key === slotKey)
    const allowed =
      (slot?.accepts?.platforms.length ?? 0) > 0
        ? target.platforms.filter((p) => onPlatform({ platforms: slot!.accepts!.platforms }, p))
        : target.platforms
    const keep = allowed.includes(form.platform) ? form.platform : allowed.length === 1 ? allowed[0] : ""
    return isBundleTarget(target) ? { ...next, platform: keep } : withPlatform(kind, next, keep)
  }
  return next
}

/**
 * The form on another platform: its commands as a build for it has them (a
 * command for some platforms: docs, contracts/minion-build, Commands for
 * some platforms). One both platforms have keeps its pick, one the new
 * platform adds starts as in a new build (picked when a default), and one
 * it lacks goes; its required ones come in.
 */
export function withPlatform(kind: FactoryKind, form: BuildForm, platform: string): BuildForm {
  const target = kind.targets.find((t) => t.id === form.target)
  const had = new Set(targetCommands(kind, target, form.platform).map((c) => c.id))
  const picked = targetCommands(kind, target, platform).filter((c) => (had.has(c.id) ? form.commands.includes(c.id) : c.default))
  return { ...form, platform, commands: pickedCommands(kind, target, picked.map((c) => c.id), platform) }
}

/** Moves item i of a list one place up (-1) or down (+1). */
export function move<T>(items: readonly T[], i: number, by: -1 | 1): T[] {
  const j = i + by
  if (j < 0 || j >= items.length) return [...items]
  const out = [...items]
  ;[out[i], out[j]] = [out[j], out[i]]
  return out
}

// ---------------------------------------------------------------------------
// Display
// ---------------------------------------------------------------------------

export type BuildState = "QUEUED" | "BUILDING" | "SUCCEEDED" | "FAILED" | "CANCELLED"

export const STATE_LABEL: Record<string, string> = {
  QUEUED: "Queued",
  BUILDING: "Building",
  SUCCEEDED: "Succeeded",
  FAILED: "Failed",
  CANCELLED: "Cancelled",
}

/** "os/arch" as people say it: "any/any" is "Any platform". */
export function platformLabel(platform: string): string {
  if (platform === "any/any") return "Any platform"
  const [os, arch] = platform.split("/")
  const osName: Record<string, string> = { windows: "Windows", linux: "Linux", darwin: "macOS", freebsd: "FreeBSD", android: "Android", ios: "iOS", any: "Any OS" }
  return `${osName[os] ?? os} ${arch === "any" ? "(any arch)" : arch}`
}

/** How long a build took, or has been running. */
export function buildElapsed(b: { createdAt: string; finishedAt?: string | null }, now = Date.now()): number {
  const end = b.finishedAt ? Date.parse(b.finishedAt) : now
  return Math.max(0, end - Date.parse(b.createdAt))
}

/** One stage of a build's pipeline, as Build.stages has it. */
export interface StageLike {
  id: string
  label: string
  /** Core's own stage (the queue, the artifact check), not the factory's. */
  core: boolean
  /** PENDING | RUNNING | SUCCEEDED | FAILED | CANCELLED | SKIPPED */
  state: string
  message?: string | null
  startedAt?: string | null
  finishedAt?: string | null
}

/** How long a stage took, or has been running; null when its times are not known. */
export function stageDuration(s: StageLike, now = Date.now()): number | null {
  if (!s.startedAt) return null
  const end = s.finishedAt ? Date.parse(s.finishedAt) : s.state === "RUNNING" ? now : null
  return end === null ? null : Math.max(0, end - Date.parse(s.startedAt))
}

/** The stage a build is at: the running one, or the one it stopped in when it did not succeed. */
export function currentStage<S extends StageLike>(stages: readonly S[]): S | null {
  return stages.find((s) => s.state === "RUNNING") ?? stages.find((s) => s.state === "FAILED" || s.state === "CANCELLED") ?? null
}

/**
 * A new build's persisted session: none, a new one reserved with the build,
 * or an existing one the minion takes over. Chosen when the build is made.
 */
export type PersistedChoice = { kind: "off" } | { kind: "new" } | { kind: "same"; id: string }

/** The createBuild input for a choice. */
export function persistedInput(c: PersistedChoice): { persistedSession?: string; newPersistedSession?: boolean } {
  if (c.kind === "new") return { newPersistedSession: true }
  if (c.kind === "same") return { persistedSession: c.id }
  return {}
}

/**
 * The connection kinds a connection of target through ch can use: the
 * target's (in the factory's order) the channel carries too.
 */
export function usableKinds(target: Target | undefined, ch: ChannelKind | undefined, moduleName: string): string[] {
  const own = target?.channels.find((c) => c.moduleName === moduleName)?.kinds ?? []
  const carried = kindNames(ch)
  return own.filter((k) => carried.includes(k))
}

/**
 * Target filter options for the Builds page toolbar, derived from active
 * factory schemas (narrowed by factoryFilter and kindFilter when set) plus any
 * extra target IDs already present in loaded builds or active selections.
 */
export function buildTargetFilterOptions(
  kinds: readonly FactoryKind[],
  factoryFilter: string | null,
  kindFilter: "minion" | "bundle" | null,
  extraTargets: readonly string[] = [],
): FilterOption[] {
  const byId = new Map<string, FilterOption>()
  for (const k of kinds) {
    if (factoryFilter && k.name !== factoryFilter) continue
    for (const t of k.targets) {
      if (kindFilter && t.kind !== kindFilter) continue
      if (byId.has(t.id)) continue
      const label = t.label || t.id
      byId.set(t.id, {
        value: t.id,
        label,
        ...(label !== t.id ? { hint: t.id } : {}),
      })
    }
  }
  for (const id of extraTargets) {
    if (!id || byId.has(id)) continue
    let foundLabel: string | undefined
    for (const k of kinds) {
      const t = k.targets.find((x) => x.id === id)
      if (t?.label) {
        foundLabel = t.label
        break
      }
    }
    const label = foundLabel || id
    byId.set(id, {
      value: id,
      label,
      ...(label !== id ? { hint: id } : {}),
    })
  }
  return [...byId.values()].sort((a, b) => a.label.localeCompare(b.label) || a.value.localeCompare(b.value))
}

/**
 * Platform filter options for the Builds page toolbar, derived from the
 * platforms declared on matching targets (including inherited platforms for
 * `platformFrom` bundle targets) and any extra platforms in loaded builds or
 * active selections.
 */
export function buildPlatformFilterOptions(
  kinds: readonly FactoryKind[],
  factoryFilter: string | null,
  kindFilter: "minion" | "bundle" | null,
  targetFilter: readonly string[],
  extraPlatforms: readonly string[] = [],
): FilterOption[] {
  const targetSet = targetFilter.length > 0 ? new Set(targetFilter) : null
  const seen = new Set<string>()
  for (const k of kinds) {
    if (factoryFilter && k.name !== factoryFilter) continue
    for (const t of k.targets) {
      if (kindFilter && t.kind !== kindFilter) continue
      if (targetSet && !targetSet.has(t.id)) continue
      if (t.platforms.length === 0 && !t.platformFrom) {
        seen.add("any/any")
      } else {
        for (const p of t.platforms) {
          if (p) seen.add(p)
        }
      }
      if (t.platformFrom) {
        for (const sk of kinds) {
          for (const st of sk.targets) {
            for (const p of st.platforms) {
              if (p) seen.add(p)
            }
          }
        }
      }
    }
  }
  for (const p of extraPlatforms) {
    if (p) seen.add(p)
  }
  return [...seen]
    .map((p): FilterOption => {
      const label = platformLabel(p)
      return {
        value: p,
        label,
        ...(p !== "any/any" && label !== p ? { hint: p } : {}),
      }
    })
    .sort((a, b) => {
      if (a.value === "any/any") return 1
      if (b.value === "any/any") return -1
      return a.label.localeCompare(b.label) || a.value.localeCompare(b.value)
    })
}

export { kindNotes } from "@/components/endpoints/endpoint-values"
