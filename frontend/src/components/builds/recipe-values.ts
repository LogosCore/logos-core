// Pure graph, static compatibility, drift, and serialization helpers for
// Build Recipes (contracts/build-recipes.md). Kept free of React components so
// vitest tests it directly and fast-refresh stays happy.

import {
  fieldApplies,
  initialDraft,
  parseDraft,
  validateValue,
  type Draft,
  type FieldDef,
} from "@/components/modules/management/field-values"
import { isRecord, sameJSON, slugify } from "@/components/endpoints/endpoint-values"
import type {
  BuildFieldsFragment,
  BuildRecipeEdgeInput,
  BuildRecipeFieldsFragment,
  BuildRecipeInput,
  BuildRecipeNodeInput,
} from "@/graphql/gql/graphql"
import {
  artifactMatchesAccepts,
  candidateDescriptor,
  defaultCommands,
  draftsFor,
  effectiveInputMaxItems,
  onPlatform,
  pickedCommands,
  plainFilenameError,
  targetFields,
  type ArtifactAccepts,
  type BundleTargetOption,
  type CandidateBuild,
  type FactoryKind,
  type Target,
  type TargetInput,
} from "./build-values"

const AS_TEXT = { secretAsText: true }

export type RecipeNodeKind = "minion" | "input" | "bundle"

export interface RecipeNodeDraft {
  id: string
  kind: RecipeNodeKind
  label: string
  positionX: number
  positionY: number
  // For minion & bundle nodes:
  moduleName: string
  target: string
  schemaVersion: number
  platform: string
  values: Record<string, unknown>
  askFields: string[]
  // For minion nodes:
  commands: string[] | null
  askCommands: boolean
  compression: boolean | null
  uniqueErrorCodes: boolean | null
  commandLoader: boolean | null
  maxTasks: number | null
  failover?: Record<string, unknown> | null
  // For input root nodes:
  allowFiles: boolean
  accepts: ArtifactAccepts | null
  // Transient editor drafts so unparsed typing survives node switching & client validation:
  fieldDrafts?: Record<string, Draft>
}

export interface RecipeEdgeDraft {
  id: string
  sourceNodeId: string
  targetNodeId: string
  targetSlot: string
  position: number
  fileName: string
  askFileName: boolean
}

export interface RecipeGraphSource {
  id?: string | null
  name: string
  description?: string
  nodes: readonly RecipeNodeDraft[]
  edges: readonly RecipeEdgeDraft[]
}

export interface RecipeRunInit {
  operationId: string
  graph: RecipeGraphSource
  inlineGraph?: boolean
  initialDescription?: string
  prefillInputs?: Record<string, import("./build-values").InputBinding[]>
}

export function runInitFromSavedRecipe(operationId: string, rec: BuildRecipeFieldsFragment): RecipeRunInit {
  const d = draftsFromSavedRecipe(rec)
  return {
    operationId,
    graph: {
      id: rec.id,
      name: rec.name,
      description: rec.description,
      nodes: d.nodes,
      edges: d.edges,
    },
  }
}

export function runInitFromBundleWithRecipe(
  operationId: string,
  sourceBuild: Pick<BuildFieldsFragment, "id" | "description">,
  opt: CompatibleRecipeOption,
): RecipeRunInit {
  const base = runInitFromSavedRecipe(operationId, opt.recipe)
  return {
    ...base,
    initialDescription: sourceBuild.description ? `${sourceBuild.description} (${opt.recipe.name})` : opt.recipe.name,
    prefillInputs: {
      [opt.inputNodeId]: [{ source: "build", buildId: sourceBuild.id }],
    },
  }
}

export function runInitFromBuildSnapshot(
  build: Pick<BuildFieldsFragment, "operationId" | "description" | "inputs" | "recipeSnapshot">,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): RecipeRunInit | null {
  const snap = build.recipeSnapshot
  if (!snap) return null
  const nodeDrafts = snap.nodes.map(nodeDraftFromFragment)
  const edgeDrafts = snap.edges.map(edgeDraftFromFragment)
  const prefillInputs: Record<string, import("./build-values").InputBinding[]> = {}
  for (const ref of build.inputs) {
    const inputNode = nodeDrafts.find((n) => n.id === ref.key && n.kind === "input")
    if (!inputNode) continue
    if (ref.source === "file" && ref.fileId) {
      const metaFields =
        ref.metadataFields ??
        (allKinds ? effectiveInputSlotForRootNode(inputNode, edgeDrafts, nodeDrafts, allKinds).slot.fileMetadata : [])
      const hasMeta = metaFields.length > 0 || isRecord(ref.metadata)
      prefillInputs[ref.key] = [
        {
          source: "file",
          fileId: ref.fileId,
          ...(ref.filename ? { filename: ref.filename } : {}),
          ...(ref.platform && ref.platform !== "any/any" ? { platform: ref.platform } : {}),
          ...(hasMeta ? { metadata: draftsFor(metaFields, isRecord(ref.metadata) ? ref.metadata : null) } : {}),
        },
      ]
    } else if (ref.buildId && !ref.buildDeleted) {
      prefillInputs[ref.key] = [
        {
          source: "build",
          buildId: ref.buildId,
          ...(ref.filename ? { filename: ref.filename } : {}),
        },
      ]
    }
  }
  return {
    operationId: build.operationId,
    inlineGraph: true,
    initialDescription: build.description,
    prefillInputs,
    graph: {
      id: snap.recipeId ?? null,
      name: snap.recipeName || "Saved recipe",
      nodes: nodeDrafts,
      edges: edgeDrafts,
    },
  }
}

/** Operation-bound or secret fields can never be hardcoded in a global recipe — they are always Ask on Run. */
export function isAlwaysAskField(field: Pick<FieldDef, "type">): boolean {
  return (
    field.type === "file" ||
    field.type === "credential" ||
    field.type === "credential_list" ||
    field.type === "secret"
  )
}

export function isFieldAskedOnRun(node: Pick<RecipeNodeDraft, "askFields">, field: Pick<FieldDef, "key" | "type">): boolean {
  return isAlwaysAskField(field) || node.askFields.includes(field.key)
}

export function nodeFieldDraft(node: RecipeNodeDraft, field: FieldDef): Draft {
  return node.fieldDrafts?.[field.key] ?? initialDraft(field, node.values[field.key] ?? field.default ?? null, AS_TEXT)
}

export function checkNodeFieldDraft(field: FieldDef, draft: Draft): string | null {
  const parsed = parseDraft(field, draft)
  if (!parsed.ok) return parsed.error
  return validateValue(field, parsed.value, { fallback: field.default })
}

export function edgeDraftFromFragment(e: BuildRecipeFieldsFragment["edges"][number]): RecipeEdgeDraft {
  return {
    id: e.id,
    sourceNodeId: e.sourceNodeId,
    targetNodeId: e.targetNodeId,
    targetSlot: e.targetSlot,
    position: e.position,
    fileName: e.fileName,
    askFileName: e.askFileName,
  }
}

/** Converts a saved BuildRecipe fragment into editable node/edge drafts. */
export function draftsFromSavedRecipe(rec: BuildRecipeFieldsFragment): {
  name: string
  description: string
  nodes: RecipeNodeDraft[]
  edges: RecipeEdgeDraft[]
} {
  return {
    name: rec.name,
    description: rec.description,
    nodes: rec.nodes.map(nodeDraftFromFragment),
    edges: rec.edges.map(edgeDraftFromFragment),
  }
}

export function nodeDraftFromFragment(n: BuildRecipeFieldsFragment["nodes"][number]): RecipeNodeDraft {
  return {
    id: n.id,
    kind: (n.kind === "minion" || n.kind === "input" ? n.kind : "bundle") as RecipeNodeKind,
    label: n.label,
    positionX: n.positionX,
    positionY: n.positionY,
    moduleName: n.moduleName,
    target: n.target,
    schemaVersion: n.schemaVersion,
    platform: n.platform,
    values: isRecord(n.values) ? { ...n.values } : {},
    askFields: [...n.askFields],
    commands: n.commands ? [...n.commands] : null,
    askCommands: n.askCommands,
    compression: n.compression ?? null,
    uniqueErrorCodes: n.uniqueErrorCodes ?? null,
    commandLoader: n.commandLoader ?? null,
    maxTasks: n.maxTasks ?? null,
    failover: isRecord(n.failover) ? { ...n.failover } : null,
    allowFiles: n.allowFiles,
    accepts: n.accepts
      ? {
          formats: [...n.accepts.formats],
          platforms: [...n.accepts.platforms],
          traits: [...n.accepts.traits],
          excludeTraits: [...n.accepts.excludeTraits],
          metadata: [...n.accepts.metadata],
        }
      : null,
  }
}

/** Creates a fresh RecipeNodeDraft for a factory target or an input slot. */
export function makeFactoryNodeDraft(
  id: string,
  factory: FactoryKind,
  target: Target,
  position: { x: number; y: number },
  inheritedPlatform = "",
): RecipeNodeDraft {
  const kind: RecipeNodeKind = target.kind === "bundle" ? "bundle" : "minion"
  const platform =
    target.platformFrom
      ? ""
      : inheritedPlatform && target.platforms.includes(inheritedPlatform)
        ? inheritedPlatform
        : target.platforms.length === 1
          ? target.platforms[0]
          : target.platforms[0] ?? ""
  const allTargetFields = targetFields(factory, target)
  const askFields: string[] = []
  for (const f of allTargetFields) {
    if (isAlwaysAskField(f)) {
      askFields.push(f.key)
    }
  }
  return {
    id,
    kind,
    label: "",
    positionX: position.x,
    positionY: position.y,
    moduleName: factory.name,
    target: target.id,
    schemaVersion: factory.version,
    platform,
    values: {},
    askFields,
    commands: kind === "minion" ? defaultCommands(factory, target, platform || undefined) : null,
    askCommands: false,
    compression: kind === "minion" && factory.compression ? true : null,
    uniqueErrorCodes: kind === "minion" && factory.errorCodesPerBuild ? true : null,
    commandLoader: kind === "minion" && target.hasCommandLoader ? true : null,
    maxTasks: null,
    failover: null,
    allowFiles: false,
    accepts: null,
  }
}

export function makeInputNodeDraft(id: string, position: { x: number; y: number }, label = "Input Artifact"): RecipeNodeDraft {
  return {
    id,
    kind: "input",
    label,
    positionX: position.x,
    positionY: position.y,
    moduleName: "",
    target: "",
    schemaVersion: 0,
    platform: "",
    values: {},
    askFields: [],
    commands: null,
    askCommands: false,
    compression: null,
    uniqueErrorCodes: null,
    commandLoader: null,
    maxTasks: null,
    allowFiles: true,
    accepts: null,
  }
}

/** Display title of a recipe node. */
export function recipeNodeTitle(node: RecipeNodeDraft, allKinds?: ReadonlyMap<string, FactoryKind>): string {
  if (node.label.trim()) return node.label.trim()
  if (node.kind === "input") return "External Input"
  const fk = allKinds?.get(node.moduleName)
  const t = fk?.targets.find((x) => x.id === node.target)
  if (t) return `${node.moduleName} · ${t.label}`
  if (node.moduleName && node.target) return `${node.moduleName} · ${node.target}`
  return node.id
}

/** Topological order of nodes; returns null if the graph contains a cycle. */
export function topologicalRecipeOrder(
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
): RecipeNodeDraft[] | null {
  const byId = new Map(nodes.map((n) => [n.id, n]))
  const inDegree = new Map<string, number>()
  const outgoing = new Map<string, string[]>()
  for (const n of nodes) {
    inDegree.set(n.id, 0)
    outgoing.set(n.id, [])
  }
  for (const e of edges) {
    if (!byId.has(e.sourceNodeId) || !byId.has(e.targetNodeId)) continue
    inDegree.set(e.targetNodeId, (inDegree.get(e.targetNodeId) ?? 0) + 1)
    outgoing.get(e.sourceNodeId)!.push(e.targetNodeId)
  }
  const queue = nodes.filter((n) => (inDegree.get(n.id) ?? 0) === 0).map((n) => n.id)
  const order: RecipeNodeDraft[] = []
  while (queue.length > 0) {
    const id = queue.shift()!
    const node = byId.get(id)
    if (node) order.push(node)
    for (const dst of outgoing.get(id) ?? []) {
      const next = (inDegree.get(dst) ?? 1) - 1
      inDegree.set(dst, next)
      if (next === 0) queue.push(dst)
    }
  }
  return order.length === nodes.length ? order : null
}

/** Resolves effective static platforms per node ID in topological order ("" when dynamic at run time). */
export function resolveStaticNodePlatforms(
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
  allKinds: ReadonlyMap<string, FactoryKind>,
): Map<string, string> {
  const order = topologicalRecipeOrder(nodes, edges) ?? nodes
  const incoming = new Map<string, RecipeEdgeDraft[]>()
  for (const e of edges) {
    const list = incoming.get(e.targetNodeId) ?? []
    list.push(e)
    incoming.set(e.targetNodeId, list)
  }
  const platforms = new Map<string, string>()
  for (const n of order) {
    if (n.kind === "input") {
      const acc = n.accepts?.platforms ?? []
      platforms.set(n.id, acc.length === 1 && !acc[0].includes("any") ? acc[0] : "")
      continue
    }
    const fk = allKinds.get(n.moduleName)
    const t = fk?.targets.find((x) => x.id === n.target)
    if (!t) {
      platforms.set(n.id, n.platform)
      continue
    }
    if (t.platformFrom) {
      const edge = (incoming.get(n.id) ?? []).find((e) => e.targetSlot === t.platformFrom)
      const up = edge ? (platforms.get(edge.sourceNodeId) ?? "") : ""
      platforms.set(n.id, up || n.platform || (t.platforms.length === 1 ? t.platforms[0] : ""))
    } else {
      platforms.set(n.id, n.platform || (t.platforms.length === 1 ? t.platforms[0] : ""))
    }
  }
  return platforms
}

interface StaticNodeOutput {
  isDynamicInput: boolean
  format: string
  platform: string
  staticTraits: string[]
  possibleTraits: string[]
  inputAccepts: ArtifactAccepts | null
}

function staticOutputOf(
  node: RecipeNodeDraft,
  resolvedPlatforms: ReadonlyMap<string, string>,
  allKinds: ReadonlyMap<string, FactoryKind>,
): StaticNodeOutput | null {
  if (node.kind === "input") {
    return {
      isDynamicInput: true,
      format: "",
      platform: resolvedPlatforms.get(node.id) ?? "",
      staticTraits: node.accepts?.traits ?? [],
      possibleTraits: node.accepts?.traits ?? [],
      inputAccepts: node.accepts,
    }
  }
  const fk = allKinds.get(node.moduleName)
  const t = fk?.targets.find((x) => x.id === node.target)
  if (!t) return null
  const possible = [...new Set([...t.traits, ...t.optionalTraits])]
  return {
    isDynamicInput: false,
    format: t.format,
    platform: resolvedPlatforms.get(node.id) || node.platform,
    staticTraits: t.traits,
    possibleTraits: possible,
    inputAccepts: null,
  }
}

/**
 * Pass 1 static compatibility check for wiring sourceNodeId -> targetNodeId.targetSlot.
 * Returns null when compatible, or a human-readable rejection reason.
 */
export function canConnectRecipeEdge(
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
  sourceNodeId: string,
  targetNodeId: string,
  targetSlot: string,
  allKinds: ReadonlyMap<string, FactoryKind>,
  ignoreEdgeId?: string,
): string | null {
  if (sourceNodeId === targetNodeId) return "A node cannot connect to itself"
  const src = nodes.find((n) => n.id === sourceNodeId)
  const dst = nodes.find((n) => n.id === targetNodeId)
  if (!src || !dst) return "Unknown node"
  if (dst.kind !== "bundle") return "Only bundle nodes accept upstream artifact inputs"

  const activeEdges = ignoreEdgeId ? edges.filter((e) => e.id !== ignoreEdgeId) : edges
  if (
    activeEdges.some(
      (e) => e.sourceNodeId === sourceNodeId && e.targetNodeId === targetNodeId && e.targetSlot === targetSlot,
    )
  ) {
    return "Already connected to this slot"
  }
  const candidateEdges: RecipeEdgeDraft[] = [
    ...activeEdges,
    {
      id: "__check__",
      sourceNodeId,
      targetNodeId,
      targetSlot,
      position: 0,
      fileName: "",
      askFileName: false,
    },
  ]
  if (!topologicalRecipeOrder(nodes, candidateEdges)) {
    return "Connecting these nodes would create a cycle"
  }

  const dstKind = allKinds.get(dst.moduleName)
  const dstTarget = dstKind?.targets.find((t) => t.id === dst.target)
  if (!dstTarget) return null
  const slot = dstTarget.inputs.find((s) => s.key === targetSlot)
  if (!slot) return `Target "${dst.target}" has no input slot "${targetSlot}"`

  const existingInSlot = activeEdges.filter((e) => e.targetNodeId === targetNodeId && e.targetSlot === targetSlot)
  const maxItems = effectiveInputMaxItems(slot)
  if (!slot.multiple && existingInSlot.length >= 1) {
    return `Slot "${slot.label}" accepts only 1 input`
  }
  if (slot.multiple && existingInSlot.length >= maxItems) {
    return `Slot "${slot.label}" accepts at most ${maxItems} inputs`
  }

  const platforms = resolveStaticNodePlatforms(nodes, activeEdges, allKinds)
  const out = staticOutputOf(src, platforms, allKinds)
  if (!out) return null
  return staticMatchIssue(out, dstTarget, slot)
}

function staticMatchIssue(out: StaticNodeOutput, dstTarget: Target, slot: TargetInput): string | null {
  const acc = slot.accepts
  if (out.isDynamicInput) {
    if (acc && out.inputAccepts) {
      if (
        acc.formats.length > 0 &&
        out.inputAccepts.formats.length > 0 &&
        !out.inputAccepts.formats.some((f) => acc.formats.includes(f))
      ) {
        return `Input formats (${out.inputAccepts.formats.join(", ")}) do not overlap slot formats (${acc.formats.join(", ")})`
      }
    }
    return null
  }
  if (acc) {
    if (acc.formats.length > 0 && !acc.formats.includes(out.format)) {
      return `Format "${out.format}" is not accepted by "${slot.label}" (expects ${acc.formats.join(", ")})`
    }
    if (acc.platforms.length > 0 && out.platform && !onPlatform({ platforms: acc.platforms }, out.platform)) {
      return `Platform "${out.platform}" is not accepted by "${slot.label}"`
    }
    for (const reqTrait of acc.traits) {
      if (!out.possibleTraits.includes(reqTrait)) {
        return `Target never emits required trait "${reqTrait}"`
      }
    }
    for (const exTrait of acc.excludeTraits) {
      if (out.staticTraits.includes(exTrait)) {
        return `Target always emits excluded trait "${exTrait}"`
      }
    }
  }
  if (dstTarget.platformFrom === slot.key && out.platform && !onPlatform({ platforms: dstTarget.platforms }, out.platform)) {
    return `Target "${dstTarget.label}" does not support upstream platform "${out.platform}"`
  }
  return null
}

/**
 * Compatible bundle targets that can be appended directly to sourceNodeId's
 * output handle via the "+" quick-add menu on the recipe canvas.
 */
export function compatibleNextBundlesForNode(
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
  sourceNodeId: string,
  allKinds: ReadonlyMap<string, FactoryKind>,
): BundleTargetOption[] {
  const src = nodes.find((n) => n.id === sourceNodeId)
  if (!src) return []
  const platforms = resolveStaticNodePlatforms(nodes, edges, allKinds)
  const out = staticOutputOf(src, platforms, allKinds)
  if (!out) return []

  const options: BundleTargetOption[] = []
  for (const factory of allKinds.values()) {
    for (const target of factory.targets) {
      if (target.kind !== "bundle" || target.inputs.length === 0) continue
      const slot = target.inputs.find((s) => staticMatchIssue(out, target, s) === null)
      if (slot) {
        options.push({ factory, target, slot })
      }
    }
  }
  return options
}

export const MAX_RECIPE_NAME_LENGTH = 120
export const MAX_RECIPE_DESCRIPTION_LENGTH = 1000
export const MAX_RECIPE_NODES = 32
export const MAX_RECIPE_EDGES = 64

/** Validates the entire recipe graph on the client before Save or Run. */
export function validateRecipeDraft(
  name: string,
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
  allKinds: ReadonlyMap<string, FactoryKind>,
  requireName = true,
  description = "",
): string[] {
  const issues: string[] = []
  const trimmedName = name.trim()
  if (requireName && !trimmedName) issues.push("Give the recipe a name.")
  if ([...trimmedName].length > MAX_RECIPE_NAME_LENGTH) {
    issues.push(`Recipe name must be at most ${MAX_RECIPE_NAME_LENGTH} characters.`)
  }
  if ([...description.trim()].length > MAX_RECIPE_DESCRIPTION_LENGTH) {
    issues.push(`Description must be at most ${MAX_RECIPE_DESCRIPTION_LENGTH} characters.`)
  }
  if (nodes.length === 0) {
    issues.push("Add at least one bundle node and one input or minion node.")
    return issues
  }
  if (nodes.length > MAX_RECIPE_NODES) {
    issues.push(`A recipe can have at most ${MAX_RECIPE_NODES} steps.`)
  }
  if (edges.length > MAX_RECIPE_EDGES) {
    issues.push(`A recipe can have at most ${MAX_RECIPE_EDGES} connections.`)
  }
  const order = topologicalRecipeOrder(nodes, edges)
  if (!order) {
    issues.push("The recipe graph contains a cycle.")
    return issues
  }
  const bundleNodes = nodes.filter((n) => n.kind === "bundle")
  if (bundleNodes.length === 0) {
    issues.push("A recipe needs at least one bundle step.")
  }
  const outgoingCount = new Map<string, number>()
  const incomingByNode = new Map<string, RecipeEdgeDraft[]>()
  const nodesById = new Map(nodes.map((n) => [n.id, n]))
  for (const n of nodes) {
    outgoingCount.set(n.id, 0)
    incomingByNode.set(n.id, [])
  }
  const seenStaticSlotNames = new Map<string, Set<string>>()
  for (const e of edges) {
    outgoingCount.set(e.sourceNodeId, (outgoingCount.get(e.sourceNodeId) ?? 0) + 1)
    incomingByNode.get(e.targetNodeId)?.push(e)
    const err = canConnectRecipeEdge(nodes, edges, e.sourceNodeId, e.targetNodeId, e.targetSlot, allKinds, e.id)
    if (err) issues.push(err)
    const fnErr = plainFilenameError(e.fileName)
    if (fnErr) {
      const src = nodesById.get(e.sourceNodeId)
      const dst = nodesById.get(e.targetNodeId)
      issues.push(
        `Connection "${src ? recipeNodeTitle(src, allKinds) : e.sourceNodeId} → ${dst ? recipeNodeTitle(dst, allKinds) : e.targetNodeId}": ${fnErr.toLowerCase()}.`,
      )
    } else if (!e.askFileName && e.fileName.trim() !== "") {
      const slotKey = `${e.targetNodeId}::${e.targetSlot}`
      const norm = e.fileName.trim().toLowerCase()
      const seen = seenStaticSlotNames.get(slotKey) ?? new Set<string>()
      if (seen.has(norm)) {
        const dst = nodesById.get(e.targetNodeId)
        issues.push(
          `Duplicate filename override "${e.fileName.trim()}" into "${dst ? recipeNodeTitle(dst, allKinds) : e.targetNodeId}" (${e.targetSlot}).`,
        )
      }
      seen.add(norm)
      seenStaticSlotNames.set(slotKey, seen)
    } else if (!e.askFileName && e.fileName.trim() === "") {
      const src = nodesById.get(e.sourceNodeId)
      const dst = nodesById.get(e.targetNodeId)
      if (src && src.kind !== "input" && dst) {
        const dstSlot = allKinds
          .get(dst.moduleName)
          ?.targets.find((t) => t.id === dst.target)
          ?.inputs.find((s) => s.key === e.targetSlot)
        if (dstSlot?.requireBuildFilename) {
          issues.push(
            `Connection "${recipeNodeTitle(src, allKinds)} → ${recipeNodeTitle(dst, allKinds)}": filename override is required (or enable "Ask filename on run").`,
          )
        }
      }
    }
  }
  const sinks = nodes.filter((n) => (outgoingCount.get(n.id) ?? 0) === 0)
  if (sinks.length === 0) {
    issues.push("No final output node found.")
  } else if (sinks.length > 1) {
    issues.push(`Connect all branches into a single final bundle output (${sinks.length} unconnected outputs right now).`)
  } else if (sinks[0].kind !== "bundle") {
    issues.push("The final output node must be a bundle target.")
  }

  const resolvedPlatforms = resolveStaticNodePlatforms(nodes, edges, allKinds)

  for (const n of nodes) {
    const title = recipeNodeTitle(n, allKinds)
    if (n.kind === "input") {
      if ((outgoingCount.get(n.id) ?? 0) === 0) {
        issues.push(`Input "${title}" is not connected to any bundle step.`)
      }
      continue
    }
    const fk = allKinds.get(n.moduleName)
    const t = fk?.targets.find((x) => x.id === n.target)
    if (!fk || !t) {
      issues.push(`"${title}": factory "${n.moduleName}" or target "${n.target}" is not registered.`)
      continue
    }
    if (n.kind === "bundle") {
      const inc = incomingByNode.get(n.id) ?? []
      if (inc.length === 0) {
        issues.push(`Bundle step "${title}" needs at least one connected input.`)
      }
      for (const slot of t.inputs) {
        if (slot.required && !inc.some((e) => e.targetSlot === slot.key)) {
          issues.push(`Bundle step "${title}" requires input slot "${slot.label}".`)
        }
      }
    }
    const plat = resolvedPlatforms.get(n.id) || n.platform
    const fields = targetFields(fk, t, plat || undefined)
    const draftsMap: Record<string, Draft> = {}
    for (const f of fields) {
      draftsMap[f.key] = nodeFieldDraft(n, f)
    }
    for (const f of fields) {
      if (isFieldAskedOnRun(n, f)) continue
      if (!fieldApplies(f, fields, draftsMap)) continue
      const fieldErr = checkNodeFieldDraft(f, draftsMap[f.key])
      if (fieldErr) {
        issues.push(`"${title}" · ${f.label}: ${fieldErr}.`)
      }
    }
  }
  return [...new Set(issues)]
}

export interface RecipeHealth {
  status: "ready" | "drift" | "offline" | "broken"
  notes: string[]
}

export function canModifyRecipe(
  rec: Pick<BuildRecipeFieldsFragment, "ownerUserId">,
  user: { userId: string; roles: readonly string[] } | null,
): boolean {
  if (!user) return false
  return user.roles.includes("admin") || (Boolean(user.userId) && rec.ownerUserId === user.userId)
}

/** Checks a saved recipe against currently registered FactoryKinds for drift or offline factories. */
export function inspectRecipeHealth(
  recipe: Pick<BuildRecipeFieldsFragment, "nodes" | "edges">,
  allKinds: ReadonlyMap<string, FactoryKind>,
): RecipeHealth {
  const notes: string[] = []
  let broken = false
  let offline = false
  let drift = false

  for (const raw of recipe.nodes) {
    if (raw.kind === "input") continue
    const fk = allKinds.get(raw.moduleName)
    if (!fk) {
      broken = true
      notes.push(`Factory "${raw.moduleName}" is not registered`)
      continue
    }
    const target = fk.targets.find((t) => t.id === raw.target)
    if (!target) {
      broken = true
      notes.push(`Target "${raw.moduleName} · ${raw.target}" no longer exists`)
      continue
    }
    if (fk.instanceList.length === 0) {
      offline = true
      notes.push(`No "${raw.moduleName}" factory instance is running`)
    }
    if (raw.schemaVersion > 0 && fk.version !== raw.schemaVersion) {
      drift = true
      notes.push(`"${raw.moduleName}" updated schema v${raw.schemaVersion} → v${fk.version}`)
    }
  }

  const status = broken ? "broken" : offline ? "offline" : drift ? "drift" : "ready"
  return { status, notes: [...new Set(notes)] }
}

/** Short visual chain summary for a recipe row, e.g. "bob · exe → crate · zip → crate · iso". */
export function summarizeRecipeChain(
  recipe: Pick<BuildRecipeFieldsFragment, "nodes" | "edges">,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): { chain: string; outputFormat: string | null; stepCount: number } {
  const drafts = recipe.nodes.map(nodeDraftFromFragment)
  const edges: RecipeEdgeDraft[] = recipe.edges.map(edgeDraftFromFragment)
  const order = topologicalRecipeOrder(drafts, edges) ?? drafts
  const labels = order.map((n) => {
    if (n.kind === "input") return n.label.trim() || "Input"
    const fk = allKinds?.get(n.moduleName)
    const t = fk?.targets.find((x) => x.id === n.target)
    return t ? `${n.moduleName} · ${t.id}` : `${n.moduleName} · ${n.target}`
  })
  const sink = order[order.length - 1]
  const sinkTarget = sink && sink.kind === "bundle" ? allKinds?.get(sink.moduleName)?.targets.find((t) => t.id === sink.target) : undefined
  return {
    chain: labels.join(" → "),
    outputFormat: sinkTarget?.format ?? null,
    stepCount: drafts.filter((n) => n.kind !== "input").length,
  }
}

export interface CompatibleRecipeOption {
  recipe: BuildRecipeFieldsFragment
  inputNodeId: string
  inputLabel: string
}

/**
 * Finds saved recipes that have an "input" root node compatible with build's
 * artifact, powering right-click -> "Bundle with recipe…".
 */
export function compatibleRecipesForBuild(
  build: CandidateBuild,
  recipes: readonly BuildRecipeFieldsFragment[],
  allKinds: ReadonlyMap<string, FactoryKind>,
): CompatibleRecipeOption[] {
  const art = candidateDescriptor(build, allKinds)
  if (!art) return []
  const matches: CompatibleRecipeOption[] = []

  for (const rec of recipes) {
    const inputNodes = rec.nodes.filter((n) => n.kind === "input")
    if (inputNodes.length === 0) continue

    for (const inNode of inputNodes) {
      if (inNode.accepts && !artifactMatchesAccepts(art, inNode.accepts)) {
        continue
      }
      const outEdges = rec.edges.filter((e) => e.sourceNodeId === inNode.id)
      if (outEdges.length === 0) continue

      let allDownstreamFit = true
      for (const edge of outEdges) {
        const dstNode = rec.nodes.find((n) => n.id === edge.targetNodeId)
        if (!dstNode) {
          allDownstreamFit = false
          break
        }
        const fk = allKinds.get(dstNode.moduleName)
        const target = fk?.targets.find((t) => t.id === dstNode.target)
        const slot = target?.inputs.find((s) => s.key === edge.targetSlot)
        if (!target || !slot) {
          allDownstreamFit = false
          break
        }
        if (!artifactMatchesAccepts(art, slot.accepts)) {
          allDownstreamFit = false
          break
        }
        if (target.platformFrom === slot.key && !onPlatform({ platforms: target.platforms }, art.platform)) {
          allDownstreamFit = false
          break
        }
      }
      if (allDownstreamFit) {
        matches.push({
          recipe: rec,
          inputNodeId: inNode.id,
          inputLabel: inNode.label.trim() || "External Input",
        })
        break
      }
    }
  }
  return matches
}

/** Serializes editable recipe drafts into GraphQL BuildRecipeInput. */
export function toBuildRecipeInput(
  name: string,
  description: string,
  nodes: readonly RecipeNodeDraft[],
  edges: readonly RecipeEdgeDraft[],
  allKinds: ReadonlyMap<string, FactoryKind>,
): BuildRecipeInput {
  return {
    name: name.trim(),
    description: description.trim(),
    nodes: toBuildRecipeNodeInputs(nodes, allKinds, edges),
    edges: toBuildRecipeEdgeInputs(edges),
  }
}

function serializeFixedNodeValues(
  n: RecipeNodeDraft,
  fk: FactoryKind | undefined,
  t: Target | undefined,
  resolvedPlatform: string,
): { fixedValues: Record<string, unknown>; askFields: string[] } {
  const fields = fk && t ? targetFields(fk, t, resolvedPlatform || undefined) : null
  const allTargetFields = fk && t ? targetFields(fk, t) : null
  const askSet = new Set(n.askFields)
  if (allTargetFields) {
    for (const f of allTargetFields) {
      if (isAlwaysAskField(f)) askSet.add(f.key)
    }
  }
  if (fields) {
    const validAskKeys = new Set((allTargetFields ?? fields).map((f) => f.key))
    for (const k of [...askSet]) {
      if (!validAskKeys.has(k)) askSet.delete(k)
    }
  }
  const byKey = fields ? new Map(fields.map((f) => [f.key, f])) : null
  const draftsMap: Record<string, Draft> = {}
  if (fields) {
    for (const f of fields) draftsMap[f.key] = nodeFieldDraft(n, f)
  }

  const fixedValues: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(n.values)) {
    if (askSet.has(k) || v === undefined || v === null || v === "") continue
    if (byKey && fields) {
      const f = byKey.get(k)
      if (!f || isAlwaysAskField(f)) continue
      if (resolvedPlatform && !fieldApplies(f, fields, draftsMap)) continue
      if (f.default !== undefined && f.default !== null && sameJSON(v, f.default)) continue
    }
    fixedValues[k] = v
  }
  return { fixedValues, askFields: [...askSet] }
}

export function toBuildRecipeNodeInputs(
  nodes: readonly RecipeNodeDraft[],
  allKinds: ReadonlyMap<string, FactoryKind>,
  edges: readonly RecipeEdgeDraft[] = [],
): BuildRecipeNodeInput[] {
  const resolvedPlatforms = resolveStaticNodePlatforms(nodes, edges, allKinds)
  return nodes.map((n) => {
    if (n.kind === "input") {
      return {
        id: n.id,
        kind: "input",
        label: n.label.trim(),
        positionX: Math.round(n.positionX),
        positionY: Math.round(n.positionY),
        allowFiles: n.allowFiles,
        ...(n.accepts ? { accepts: n.accepts } : {}),
      }
    }
    const fk = allKinds.get(n.moduleName)
    const t = fk?.targets.find((x) => x.id === n.target)
    const plat = resolvedPlatforms.get(n.id) || n.platform
    const { fixedValues, askFields } = serializeFixedNodeValues(n, fk, t, plat)
    const commands =
      n.kind === "minion" && !n.askCommands && n.commands && fk && t
        ? pickedCommands(fk, t, n.commands, plat || undefined)
        : null
    return {
      id: n.id,
      kind: n.kind,
      label: n.label.trim(),
      positionX: Math.round(n.positionX),
      positionY: Math.round(n.positionY),
      moduleName: n.moduleName,
      target: n.target,
      schemaVersion: fk?.version ?? n.schemaVersion,
      platform: t?.platformFrom ? "" : n.platform,
      values: fixedValues,
      askFields,
      ...(n.kind === "minion"
        ? {
            commands,
            askCommands: n.askCommands,
            compression: n.compression,
            uniqueErrorCodes: n.uniqueErrorCodes,
            commandLoader: n.commandLoader,
            maxTasks: n.maxTasks,
            ...(n.failover ? { failover: n.failover } : {}),
          }
        : {}),
    }
  })
}

export function toBuildRecipeEdgeInputs(edges: readonly RecipeEdgeDraft[]): BuildRecipeEdgeInput[] {
  return edges.map((e, idx) => ({
    id: e.id,
    sourceNodeId: e.sourceNodeId,
    targetNodeId: e.targetNodeId,
    targetSlot: e.targetSlot,
    position: e.position ?? idx,
    fileName: e.fileName.trim(),
    askFileName: e.askFileName,
  }))
}

/** Portable JSON export format for Build Recipes (Copy / Download / Import as JSON). */
export const RECIPE_EXPORT_FORMAT = "logos.build-recipe.v1"

export interface RecipeImport {
  name: string
  description: string
  nodes: RecipeNodeDraft[]
  edges: RecipeEdgeDraft[]
  /** Schema drift / dropped-setting notices shown in the editor after import. */
  notes: string[]
}

/** Suggested download filename for a recipe JSON export, e.g. "windows-exe-zip.recipe.json". */
export function recipeExportFileName(name: string): string {
  const trimmed = name.trim()
  if (!trimmed) return "recipe.recipe.json"
  const s = slugify(trimmed)
  const base = s === "endpoint" && !trimmed.toLowerCase().includes("endpoint") ? "recipe" : s
  return `${base}.recipe.json`
}

/** Serializes an editable recipe graph into portable formatted JSON. */
export function exportRecipeJson(
  source: {
    name: string
    description: string
    nodes: readonly RecipeNodeDraft[]
    edges: readonly RecipeEdgeDraft[]
  },
  allKinds?: ReadonlyMap<string, FactoryKind>,
): string {
  const resolvedPlatforms = allKinds ? resolveStaticNodePlatforms(source.nodes, source.edges, allKinds) : new Map<string, string>()
  const doc = {
    format: RECIPE_EXPORT_FORMAT,
    name: source.name.trim(),
    description: source.description.trim(),
    nodes: source.nodes.map((n) => {
      const position = { x: Math.round(n.positionX), y: Math.round(n.positionY) }
      if (n.kind === "input") {
        return {
          id: n.id,
          kind: "input" as const,
          label: n.label.trim(),
          position,
          allow_files: n.allowFiles,
          accepts: n.accepts
            ? {
                formats: [...n.accepts.formats],
                platforms: [...n.accepts.platforms],
                traits: [...n.accepts.traits],
                exclude_traits: [...n.accepts.excludeTraits],
                metadata: [...n.accepts.metadata],
              }
            : null,
        }
      }
      const fk = allKinds?.get(n.moduleName)
      const t = fk?.targets.find((x) => x.id === n.target)
      const plat = resolvedPlatforms.get(n.id) || n.platform
      const { fixedValues, askFields } = serializeFixedNodeValues(n, fk, t, plat)
      const commands =
        n.kind === "minion"
          ? n.askCommands
            ? null
            : n.commands && fk && t
              ? pickedCommands(fk, t, n.commands, plat || undefined)
              : n.commands
                ? [...n.commands]
                : null
          : undefined

      return {
        id: n.id,
        kind: n.kind,
        label: n.label.trim(),
        position,
        factory: {
          module_name: n.moduleName,
          schema_version: fk?.version ?? n.schemaVersion,
          target: n.target,
        },
        platform: t?.platformFrom ? "" : n.platform,
        values: fixedValues,
        ask_fields: askFields,
        ...(n.kind === "minion"
          ? {
              commands: commands ?? null,
              ask_commands: n.askCommands,
              compression: n.compression,
              unique_error_codes: n.uniqueErrorCodes,
              command_loader: n.commandLoader,
              max_tasks: n.maxTasks,
              ...(n.failover ? { failover: n.failover } : {}),
            }
          : {}),
      }
    }),
    edges: source.edges.map((e, idx) => ({
      id: e.id,
      source_node_id: e.sourceNodeId,
      target_node_id: e.targetNodeId,
      target_slot: e.targetSlot,
      position: e.position ?? idx,
      file_name: e.fileName.trim(),
      ask_file_name: e.askFileName,
    })),
  }
  return JSON.stringify(doc, null, 2) + "\n"
}

/** Serializes a saved BuildRecipe fragment into portable formatted JSON. */
export function exportSavedRecipeJson(
  rec: BuildRecipeFieldsFragment,
  allKinds?: ReadonlyMap<string, FactoryKind>,
): string {
  return exportRecipeJson(draftsFromSavedRecipe(rec), allKinds)
}

function readStringArray(raw: unknown): string[] {
  return Array.isArray(raw) ? raw.filter((x): x is string => typeof x === "string" && x.trim() !== "") : []
}

/**
 * Parses and validates a recipe JSON export against the currently registered
 * FactoryKinds, returning editable node/edge drafts and any drift notices.
 */
export function parseRecipeImport(
  text: string,
  allKinds: ReadonlyMap<string, FactoryKind>,
): { ok: true; value: RecipeImport } | { ok: false; error: string } {
  let doc: unknown
  try {
    doc = JSON.parse(text)
  } catch (err) {
    return { ok: false, error: `Not JSON: ${err instanceof Error ? err.message : String(err)}` }
  }
  if (!isRecord(doc) || doc.format !== RECIPE_EXPORT_FORMAT) {
    return { ok: false, error: `Not a recipe export: its "format" must be "${RECIPE_EXPORT_FORMAT}".` }
  }
  if (!Array.isArray(doc.nodes) || doc.nodes.length === 0) {
    return { ok: false, error: 'The recipe export must contain a non-empty "nodes" array.' }
  }
  if (doc.nodes.length > MAX_RECIPE_NODES) {
    return { ok: false, error: `The recipe export contains ${doc.nodes.length} nodes (maximum ${MAX_RECIPE_NODES}).` }
  }
  if (!Array.isArray(doc.edges)) {
    return { ok: false, error: 'The recipe export must contain an "edges" array.' }
  }
  if (doc.edges.length > MAX_RECIPE_EDGES) {
    return { ok: false, error: `The recipe export contains ${doc.edges.length} edges (maximum ${MAX_RECIPE_EDGES}).` }
  }

  const notes: string[] = []
  const nodes: RecipeNodeDraft[] = []
  const seenNodeIds = new Set<string>()

  for (let i = 0; i < doc.nodes.length; i++) {
    const raw = doc.nodes[i]
    if (!isRecord(raw)) {
      return { ok: false, error: `Node #${i + 1} must be an object.` }
    }
    const id = typeof raw.id === "string" ? raw.id.trim() : ""
    if (!id) {
      return { ok: false, error: `Node #${i + 1} is missing a string "id".` }
    }
    if (seenNodeIds.has(id)) {
      return { ok: false, error: `Duplicate node id "${id}".` }
    }
    seenNodeIds.add(id)

    const kind = raw.kind
    if (kind !== "minion" && kind !== "input" && kind !== "bundle") {
      return { ok: false, error: `Node "${id}": kind must be "minion", "input", or "bundle".` }
    }

    const pos = isRecord(raw.position) ? raw.position : null
    const rawX = pos ? pos.x : raw.positionX
    const rawY = pos ? pos.y : raw.positionY
    const positionX = typeof rawX === "number" && Number.isFinite(rawX) ? rawX : 60 + i * 320
    const positionY = typeof rawY === "number" && Number.isFinite(rawY) ? rawY : 100
    const label = typeof raw.label === "string" ? raw.label.trim().slice(0, MAX_RECIPE_NAME_LENGTH) : ""

    if (kind === "input") {
      const allowFiles =
        typeof raw.allow_files === "boolean"
          ? raw.allow_files
          : typeof raw.allowFiles === "boolean"
            ? raw.allowFiles
            : true
      let accepts: ArtifactAccepts | null = null
      if (isRecord(raw.accepts)) {
        const formats = readStringArray(raw.accepts.formats)
        const platforms = readStringArray(raw.accepts.platforms)
        const traits = readStringArray(raw.accepts.traits)
        const excludeTraits = readStringArray(raw.accepts.exclude_traits ?? raw.accepts.excludeTraits)
        const metadata = readStringArray(raw.accepts.metadata)
        if (formats.length || platforms.length || traits.length || excludeTraits.length || metadata.length) {
          accepts = { formats, platforms, traits, excludeTraits, metadata }
        }
      }
      nodes.push({
        id,
        kind: "input",
        label,
        positionX,
        positionY,
        moduleName: "",
        target: "",
        schemaVersion: 0,
        platform: "",
        values: {},
        askFields: [],
        commands: null,
        askCommands: false,
        compression: null,
        uniqueErrorCodes: null,
        commandLoader: null,
        maxTasks: null,
        allowFiles,
        accepts,
      })
      continue
    }

    const fac = isRecord(raw.factory) ? raw.factory : null
    const moduleName =
      typeof fac?.module_name === "string"
        ? fac.module_name.trim()
        : typeof raw.moduleName === "string"
          ? raw.moduleName.trim()
          : ""
    const targetId =
      typeof fac?.target === "string"
        ? fac.target.trim()
        : typeof raw.target === "string"
          ? raw.target.trim()
          : ""
    const rawVer =
      typeof fac?.schema_version === "number"
        ? fac.schema_version
        : typeof raw.schemaVersion === "number"
          ? raw.schemaVersion
          : 0

    if (!moduleName || !targetId) {
      return { ok: false, error: `Node "${id}": missing factory "module_name" or "target".` }
    }
    if (raw.values !== undefined && raw.values !== null && !isRecord(raw.values)) {
      return { ok: false, error: `Node "${id}": "values" must be an object.` }
    }

    const rawValues = isRecord(raw.values) ? raw.values : {}
    const rawAskFields = readStringArray(raw.ask_fields ?? raw.askFields)
    const rawPlatform = typeof raw.platform === "string" ? raw.platform.trim() : ""

    const fk = allKinds.get(moduleName)
    const t = fk?.targets.find((x) => x.id === targetId)

    let schemaVersion = rawVer
    let platform = rawPlatform
    const values: Record<string, unknown> = {}
    let askFields: string[] = [...new Set(rawAskFields)]

    if (!fk) {
      notes.push(`Factory "${moduleName}" is not registered on this Logos instance.`)
      Object.assign(values, rawValues)
    } else if (!t) {
      notes.push(`Factory "${moduleName}" does not declare target "${targetId}" on this instance.`)
      Object.assign(values, rawValues)
    } else {
      if ((kind === "bundle") !== (t.kind === "bundle")) {
        return {
          ok: false,
          error: `Node "${id}": target "${moduleName} · ${targetId}" is a ${t.kind} target, not ${kind}.`,
        }
      }
      if (rawVer > 0 && rawVer !== fk.version) {
        notes.push(`Exported for "${moduleName}" schema v${rawVer}; this instance is at v${fk.version}. Check node settings.`)
      }
      schemaVersion = fk.version
      platform = t.platformFrom ? "" : rawPlatform || (t.platforms.length === 1 ? t.platforms[0] : "")

      const fields = t.platformFrom ? targetFields(fk, t) : targetFields(fk, t, platform || undefined)
      const byKey = new Map(fields.map((f) => [f.key, f]))
      const unknown = new Set<string>()
      const movedToAsk = new Set<string>()

      const validAsk = new Set<string>()
      for (const k of askFields) {
        if (byKey.has(k)) validAsk.add(k)
        else unknown.add(k)
      }
      for (const f of fields) {
        if (isAlwaysAskField(f)) validAsk.add(f.key)
      }
      for (const [k, v] of Object.entries(rawValues)) {
        const f = byKey.get(k)
        if (!f) {
          unknown.add(k)
        } else if (isAlwaysAskField(f)) {
          validAsk.add(k)
          if (v !== undefined && v !== null && v !== "") movedToAsk.add(f.label || k)
        } else if (!validAsk.has(k) && v !== undefined && v !== null && v !== "") {
          if (f.default === undefined || f.default === null || !sameJSON(v, f.default)) {
            values[k] = v
          }
        }
      }
      askFields = [...validAsk]
      if (unknown.size > 0) {
        notes.push(`${moduleName} · ${targetId}: left out unknown settings (${[...unknown].sort().join(", ")}).`)
      }
      if (movedToAsk.size > 0) {
        notes.push(`${moduleName} · ${targetId}: sensitive/operation fields switched to Ask on Run (${[...movedToAsk].sort().join(", ")}).`)
      }
    }

    const askCommands =
      kind === "minion"
        ? typeof raw.ask_commands === "boolean"
          ? raw.ask_commands
          : typeof raw.askCommands === "boolean"
            ? raw.askCommands
            : false
        : false

    let commands: string[] | null = null
    if (kind === "minion" && !askCommands) {
      if (Array.isArray(raw.commands)) {
        const rawCmds = readStringArray(raw.commands)
        commands = fk && t ? pickedCommands(fk, t, rawCmds, platform || undefined) : rawCmds
      } else if (fk && t) {
        commands = defaultCommands(fk, t, platform || undefined)
      }
    }

    const compression =
      kind === "minion" ? (typeof raw.compression === "boolean" ? raw.compression : null) : null
    const rawUniqueErr = raw.unique_error_codes ?? raw.uniqueErrorCodes
    const uniqueErrorCodes =
      kind === "minion" ? (typeof rawUniqueErr === "boolean" ? rawUniqueErr : null) : null
    const rawCmdLoader = raw.command_loader ?? raw.commandLoader
    const commandLoader =
      kind === "minion" ? (typeof rawCmdLoader === "boolean" ? rawCmdLoader : null) : null
    const rawMaxTasks = raw.max_tasks ?? raw.maxTasks
    const maxTasks =
      kind === "minion" && typeof rawMaxTasks === "number" && Number.isInteger(rawMaxTasks) && rawMaxTasks >= 0
        ? rawMaxTasks
        : null
    const failover = kind === "minion" && isRecord(raw.failover) ? { ...raw.failover } : null

    nodes.push({
      id,
      kind,
      label,
      positionX,
      positionY,
      moduleName,
      target: targetId,
      schemaVersion,
      platform,
      values,
      askFields,
      commands,
      askCommands,
      compression,
      uniqueErrorCodes,
      commandLoader,
      maxTasks,
      failover,
      allowFiles: false,
      accepts: null,
    })
  }

  const importedNodesById = new Map(nodes.map((n) => [n.id, n]))
  const edges: RecipeEdgeDraft[] = []
  const seenEdgeIds = new Set<string>()
  for (let i = 0; i < doc.edges.length; i++) {
    const raw = doc.edges[i]
    if (!isRecord(raw)) {
      return { ok: false, error: `Edge #${i + 1} must be an object.` }
    }
    const rawId = typeof raw.id === "string" ? raw.id.trim() : ""
    let id = rawId || `edge_${i + 1}`
    while (seenEdgeIds.has(id) || seenNodeIds.has(id)) {
      id = `${id}_${i + 1}`
    }
    seenEdgeIds.add(id)

    const sourceNodeId =
      typeof raw.source_node_id === "string"
        ? raw.source_node_id.trim()
        : typeof raw.sourceNodeId === "string"
          ? raw.sourceNodeId.trim()
          : ""
    const targetNodeId =
      typeof raw.target_node_id === "string"
        ? raw.target_node_id.trim()
        : typeof raw.targetNodeId === "string"
          ? raw.targetNodeId.trim()
          : ""
    const targetSlot =
      typeof raw.target_slot === "string"
        ? raw.target_slot.trim()
        : typeof raw.targetSlot === "string"
          ? raw.targetSlot.trim()
          : ""

    if (!sourceNodeId || !targetNodeId || !targetSlot) {
      return { ok: false, error: `Edge "${id}": requires "source_node_id", "target_node_id", and "target_slot".` }
    }
    if (!seenNodeIds.has(sourceNodeId)) {
      return { ok: false, error: `Edge "${id}": unknown source node "${sourceNodeId}".` }
    }
    if (!seenNodeIds.has(targetNodeId)) {
      return { ok: false, error: `Edge "${id}": unknown target node "${targetNodeId}".` }
    }
    if (sourceNodeId === targetNodeId) {
      return { ok: false, error: `Edge "${id}": a node cannot connect to itself.` }
    }
    const dstNode = importedNodesById.get(targetNodeId)
    if (dstNode && dstNode.kind !== "bundle") {
      return {
        ok: false,
        error: `Edge "${id}": only bundle nodes accept upstream artifact inputs ("${targetNodeId}" is ${dstNode.kind}).`,
      }
    }

    const rawFileName =
      typeof raw.file_name === "string"
        ? raw.file_name.trim()
        : typeof raw.fileName === "string"
          ? raw.fileName.trim()
          : ""
    if (plainFilenameError(rawFileName)) {
      return { ok: false, error: `Edge "${id}": "file_name" must be a plain filename without path separators.` }
    }
    const askFileName =
      typeof raw.ask_file_name === "boolean"
        ? raw.ask_file_name
        : typeof raw.askFileName === "boolean"
          ? raw.askFileName
          : false
    const position = typeof raw.position === "number" && Number.isInteger(raw.position) && raw.position >= 0 ? raw.position : i

    edges.push({
      id,
      sourceNodeId,
      targetNodeId,
      targetSlot,
      position,
      fileName: rawFileName,
      askFileName,
    })
  }

  if (!topologicalRecipeOrder(nodes, edges)) {
    return { ok: false, error: "The imported recipe graph contains a cycle." }
  }

  const name =
    (typeof doc.name === "string" ? doc.name.trim().replace(/\s+/g, " ") : "").slice(0, MAX_RECIPE_NAME_LENGTH) ||
    "Imported recipe"
  const description =
    typeof doc.description === "string" ? doc.description.trim().slice(0, MAX_RECIPE_DESCRIPTION_LENGTH) : ""

  return {
    ok: true,
    value: {
      name,
      description,
      nodes,
      edges,
      notes: [...new Set(notes)],
    },
  }
}

/**
 * Computes the effective TargetInput constraints for an "input" root node by
 * intersecting its downstream wired slots (so RunRecipeDialog can reuse BuildFile
 * & candidate build filtering!).
 */
export function effectiveInputSlotForRootNode(
  inputNode: RecipeNodeDraft,
  edges: readonly RecipeEdgeDraft[],
  nodes: readonly RecipeNodeDraft[],
  allKinds: ReadonlyMap<string, FactoryKind>,
): { slot: TargetInput; derivesPlatformForTarget: Target | null } {
  const outEdges = edges.filter((e) => e.sourceNodeId === inputNode.id)
  let allowFiles = inputNode.allowFiles
  let requireBuildFilename = false
  let maxFileSize = 0
  const acceptFiles: string[] = []
  let formats: string[] | null = inputNode.accepts?.formats.length ? [...inputNode.accepts.formats] : null
  let platforms: string[] | null = inputNode.accepts?.platforms.length ? [...inputNode.accepts.platforms] : null
  const traits = new Set<string>(inputNode.accepts?.traits ?? [])
  const excludeTraits = new Set<string>(inputNode.accepts?.excludeTraits ?? [])
  const metadata = new Set<string>(inputNode.accepts?.metadata ?? [])
  const fileMetadataByKey = new Map<string, FieldDef>()
  let derivesPlatformForTarget: Target | null = null

  for (const e of outEdges) {
    const dst = nodes.find((n) => n.id === e.targetNodeId)
    const fk = dst ? allKinds.get(dst.moduleName) : undefined
    const t = fk?.targets.find((x) => x.id === dst?.target)
    const sl = t?.inputs.find((s) => s.key === e.targetSlot)
    if (!t || !sl) continue
    if (!sl.allowFiles) allowFiles = false
    if (sl.requireBuildFilename && (!e.fileName.trim() || e.askFileName)) {
      requireBuildFilename = true
    }
    if (sl.maxFileSize > 0) {
      maxFileSize = maxFileSize === 0 ? sl.maxFileSize : Math.min(maxFileSize, sl.maxFileSize)
    }
    for (const af of sl.acceptFiles) {
      if (!acceptFiles.includes(af)) acceptFiles.push(af)
    }
    for (const fm of sl.fileMetadata) {
      if (!fileMetadataByKey.has(fm.key)) fileMetadataByKey.set(fm.key, fm)
    }
    if (t.platformFrom === sl.key) {
      derivesPlatformForTarget = t
    }
    if (sl.accepts) {
      if (sl.accepts.formats.length > 0) {
        formats = formats ? formats.filter((f) => sl.accepts!.formats.includes(f)) : [...sl.accepts.formats]
      }
      if (sl.accepts.platforms.length > 0) {
        platforms = platforms ? platforms.filter((p) => onPlatform({ platforms: sl.accepts!.platforms }, p)) : [...sl.accepts.platforms]
      }
      for (const tr of sl.accepts.traits) traits.add(tr)
      for (const tr of sl.accepts.excludeTraits) excludeTraits.add(tr)
      for (const mk of sl.accepts.metadata) metadata.add(mk)
    }
  }

  const hasAccepts =
    (formats && formats.length > 0) ||
    (platforms && platforms.length > 0) ||
    traits.size > 0 ||
    excludeTraits.size > 0 ||
    metadata.size > 0

  return {
    derivesPlatformForTarget,
    slot: {
      key: inputNode.id,
      label: inputNode.label.trim() || "Input Artifact",
      description: null,
      required: true,
      multiple: false,
      maxItems: 1,
      allowFiles,
      requireBuildFilename,
      acceptFiles,
      maxFileSize,
      fileMetadata: [...fileMetadataByKey.values()],
      accepts: hasAccepts
        ? {
            formats: formats ?? [],
            platforms: platforms ?? [],
            traits: [...traits],
            excludeTraits: [...excludeTraits],
            metadata: [...metadata],
          }
        : null,
    },
  }
}
