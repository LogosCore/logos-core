import { useMemo, useState, type ComponentProps } from "react"
import { Loader2Icon, PlayIcon, PlusIcon, WorkflowIcon } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { CARD_GROUND, RECORD_FORM_WIDTH } from "@/components/ui/record-modal"
import { SettingRow, SettingsSection } from "@/components/ui/settings-rows"
import { Textarea } from "@/components/ui/textarea"
import { useChannelIcons, useChannelKinds } from "@/graphql/hooks/channel-endpoints"
import {
  useBuildCandidates,
  useBuildFiles,
  useFactoryIcons,
  useFactoryKinds,
  useInvalidateBuildFiles,
  useRunBuildRecipe,
} from "@/graphql/hooks/builds"
import { uploadBuildFile } from "@/lib/build-file-upload"
import { sectionId } from "@/lib/section-id"
import { cn } from "@/lib/utils"
import { errorMessage } from "@/components/modules/management/api-errors"
import { kindsByName, problemsFromError } from "@/components/endpoints/endpoint-values"
import type { Draft } from "@/components/modules/management/field-values"
import type { BuildConnectionInput, BuildRecipeNodeRunInput } from "@/graphql/gql/graphql"
import { BuildFilesContext, type BuildFilesContextValue } from "./build-files-context"
import { FieldRow } from "./build-field-row"
import { ARTIFACT_INPUTS, BuildInputSlotRow } from "./build-inputs-section"
import { CommandPicker } from "./command-picker"
import { ConnectionCard, type EndpointOption } from "./connection-card"
import { ConnectionPickerDialog } from "./connection-picker-dialog"
import { SaveEndpointDialog } from "./save-endpoint-dialog"
import { connectionFailoverErrors, connectionFailoverInput } from "./failover-values"
import {
  candidateDescriptor,
  channelUnusable,
  connectionDraft,
  connectionNames,
  defaultCommands,
  draftsFor,
  effectiveKind,
  evaluateFields,
  factoryKindsByName,
  fillFromEndpoint,
  move,
  paramFields,
  pickedCommands,
  plainFilenameError,
  settingFields,
  targetCommands,
  targetFields,
  usableKinds,
  withKind,
  type CandidateBuild,
  type ChannelKind,
  type ConnectionDraft,
  type FactoryKind,
  type InputBinding,
  type Target,
} from "./build-values"
import {
  effectiveInputSlotForRootNode,
  isFieldAskedOnRun,
  recipeNodeTitle,
  resolveStaticNodePlatforms,
  toBuildRecipeEdgeInputs,
  toBuildRecipeNodeInputs,
  topologicalRecipeOrder,
  type RecipeGraphSource,
  type RecipeNodeDraft,
} from "./recipe-values"

import { ErrorBanner } from "@/components/ui/error-banner"
export interface RunRecipeRequest {
  operationId: string
  graph: RecipeGraphSource
  /** When true, sends nodes/edges inline instead of recipeId (for ad-hoc Run now or Build again snapshot). */
  inlineGraph?: boolean
  initialDescription?: string
  /** Optional pre-filled root input bindings by input node ID (e.g. from "Bundle with recipe…"). */
  prefillInputs?: Record<string, InputBinding[]>
}

export function RunRecipeDialog({
  request,
  onClose,
  onStarted,
}: {
  request: RunRecipeRequest | null
  onClose: () => void
  onStarted: (bundleBuildId: string) => void
}) {
  const runRecipe = useRunBuildRecipe()

  return (
    <Dialog
      open={request !== null}
      onOpenChange={(open) => {
        if (!open && !runRecipe.isPending) onClose()
      }}
    >
      <DialogContent
        style={{ maxHeight: "90vh" }}
        className={cn("flex w-full max-w-[calc(100%-2rem)] flex-col gap-0 overflow-hidden p-0", RECORD_FORM_WIDTH)}
      >
        {request && (
          <RunRecipeDialogInner
            key={`${request.graph.id ?? "inline"}:${request.initialDescription ?? ""}`}
            request={request}
            runRecipe={runRecipe}
            onClose={onClose}
            onStarted={onStarted}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

interface NodeRunState {
  drafts: Record<string, Draft>
  commands: string[]
  connections: ConnectionDraft[]
  openConnections: Set<string>
}

function RunRecipeDialogInner({
  request,
  runRecipe,
  onClose,
  onStarted,
}: {
  request: RunRecipeRequest
  runRecipe: ReturnType<typeof useRunBuildRecipe>
  onClose: () => void
  onStarted: (bundleBuildId: string) => void
}) {
  const { operationId, graph } = request
  const kindsQuery = useFactoryKinds()
  const channelKindsQuery = useChannelKinds()
  const buildFilesQuery = useBuildFiles(operationId)
  const candidatesQuery = useBuildCandidates(operationId, true)
  const factoryIcons = useFactoryIcons()
  const channelIcons = useChannelIcons()
  const invalidateFiles = useInvalidateBuildFiles()

  const allKinds = useMemo(() => factoryKindsByName(kindsQuery.data?.factoryKinds ?? []), [kindsQuery.data])
  const channels = useMemo(() => kindsByName(channelKindsQuery.data?.channelKinds ?? []), [channelKindsQuery.data])
  const candidates = useMemo<CandidateBuild[]>(() => candidatesQuery.data?.builds.nodes ?? [], [candidatesQuery.data])
  const candidatesById = useMemo(
    () => new Map(candidates.flatMap((b) => [[b.id, b], [b.id.toLowerCase(), b]])),
    [candidates],
  )
  const files = useMemo(() => buildFilesQuery.data?.buildFiles ?? [], [buildFilesQuery.data])

  const orderedNodes = useMemo(
    () => topologicalRecipeOrder(graph.nodes, graph.edges) ?? [...graph.nodes],
    [graph.nodes, graph.edges],
  )
  const staticPlatforms = useMemo(
    () => resolveStaticNodePlatforms(graph.nodes, graph.edges, allKinds),
    [graph.nodes, graph.edges, allKinds],
  )

  const [description, setDescription] = useState(request.initialDescription ?? "")
  const [rootInputs, setRootInputs] = useState<Record<string, InputBinding[]>>(() => ({
    ...(request.prefillInputs ?? {}),
  }))
  const [edgeFileNames, setEdgeFileNames] = useState<Record<string, string>>(() => {
    const init: Record<string, string> = {}
    for (const e of graph.edges) {
      if (e.askFileName) init[e.id] = e.fileName
    }
    return init
  })

  // Dynamic platforms propagating selected root input platforms through platformFrom edges.
  const effectivePlatforms = useMemo(() => {
    const map = new Map(staticPlatforms)
    for (const node of orderedNodes) {
      if (node.kind === "input") {
        const first = rootInputs[node.id]?.[0]
        if (first?.source === "build") {
          const cand = candidatesById.get(first.buildId) ?? candidatesById.get(first.buildId.toLowerCase())
          const desc = cand ? candidateDescriptor(cand, allKinds) : null
          if (desc?.platform) map.set(node.id, desc.platform)
        } else if (first?.source === "file" && first.platform) {
          map.set(node.id, first.platform)
        }
        continue
      }
      if (node.kind === "bundle") {
        const fk = allKinds.get(node.moduleName)
        const target = fk?.targets.find((t) => t.id === node.target)
        if (target?.platformFrom) {
          const edge = graph.edges.find((e) => e.targetNodeId === node.id && e.targetSlot === target.platformFrom)
          const up = edge ? map.get(edge.sourceNodeId) : undefined
          if (up) map.set(node.id, up)
        }
      }
    }
    return map
  }, [staticPlatforms, orderedNodes, rootInputs, candidatesById, allKinds, graph.edges])

  // Per-node run state (lazily initialized on first access so async factory schemas hydrate cleanly).
  const [nodeStates, setNodeStates] = useState<Record<string, NodeRunState>>({})
  const [serverErrors, setServerErrors] = useState<Record<string, string>>({})
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [submitted, setSubmitted] = useState(false)

  // Active connection picker / save endpoint dialog across minion nodes
  const [picker, setPicker] = useState<{ nodeId: string; fillKey: string | null } | null>(null)
  const [savingEp, setSavingEp] = useState<{ nodeId: string; connKey: string } | null>(null)

  function clearServerError(keyPrefix: string) {
    const hit = (k: string) =>
      keyPrefix.endsWith(".") || keyPrefix.endsWith("[") ? k.startsWith(keyPrefix) : k === keyPrefix
    setServerErrors((prev) => {
      if (!Object.keys(prev).some(hit)) return prev
      return Object.fromEntries(Object.entries(prev).filter(([k]) => !hit(k)))
    })
  }

  const filesCtx: BuildFilesContextValue = useMemo(
    () => ({
      files,
      upload: async (file, onProgress) => {
        const f = await uploadBuildFile(file, operationId, { onProgress })
        await invalidateFiles(operationId)
        return { id: f.id, name: f.name, size: f.size, mediaType: f.mediaType ?? null }
      },
    }),
    [files, operationId, invalidateFiles],
  )

  function getNodeState(node: RecipeNodeDraft, fk: FactoryKind | undefined, target: Target | undefined): NodeRunState {
    const existing = nodeStates[node.id]
    const plat = effectivePlatforms.get(node.id) || node.platform
    const fields =
      fk && target ? targetFields(fk, target, plat || undefined).filter((f) => isFieldAskedOnRun(node, f)) : []
    const defaultDrafts = draftsFor(fields, node.values)
    const defaultCmds =
      fk && target && node.kind === "minion"
        ? node.commands
          ? pickedCommands(fk, target, node.commands, plat || undefined)
          : defaultCommands(fk, target, plat || undefined)
        : []
    if (!existing) {
      return {
        drafts: defaultDrafts,
        commands: defaultCmds,
        connections: [],
        openConnections: new Set(),
      }
    }
    return {
      ...existing,
      drafts: { ...defaultDrafts, ...existing.drafts },
    }
  }

  function updateNodeState(
    node: RecipeNodeDraft,
    fk: FactoryKind | undefined,
    target: Target | undefined,
    updater: (cur: NodeRunState) => NodeRunState,
  ) {
    setNodeStates((prev) => {
      const cur = prev[node.id] ?? getNodeState(node, fk, target)
      return { ...prev, [node.id]: updater(cur) }
    })
  }

  const askedEdges = useMemo(() => graph.edges.filter((e) => e.askFileName), [graph.edges])
  const inputRootNodes = useMemo(() => orderedNodes.filter((n) => n.kind === "input"), [orderedNodes])
  const stepNodes = useMemo(() => orderedNodes.filter((n) => n.kind !== "input"), [orderedNodes])

  function edgeSlotRequiresBuildFilename(edge: { sourceNodeId: string; targetNodeId: string; targetSlot: string }): boolean {
    const dst = graph.nodes.find((n) => n.id === edge.targetNodeId)
    if (!dst) return false
    const sl = allKinds
      .get(dst.moduleName)
      ?.targets.find((t) => t.id === dst.target)
      ?.inputs.find((s) => s.key === edge.targetSlot)
    return Boolean(sl?.requireBuildFilename)
  }

  function askedEdgeRequiresFilename(edge: { id: string; sourceNodeId: string; targetNodeId: string; targetSlot: string }): boolean {
    if (!edgeSlotRequiresBuildFilename(edge)) return false
    const src = graph.nodes.find((n) => n.id === edge.sourceNodeId)
    if (!src) return false
    if (src.kind !== "input") return true
    const first = (rootInputs[src.id] ?? [])[0]
    return Boolean(first && first.source === "build" && !(first.filename ?? "").trim())
  }

  function evaluateAll(): {
    errors: Record<string, string>
    nodeInputs: BuildRecipeNodeRunInput[]
  } {
    const errors: Record<string, string> = {}
    if (!description.trim()) {
      errors.description = "Required"
    } else if ([...description.trim()].length > 500) {
      errors.description = "At most 500 characters"
    }

    for (const edge of askedEdges) {
      const val = (edgeFileNames[edge.id] ?? "").trim()
      const fnErr = plainFilenameError(val)
      if (fnErr) {
        errors[`edgeFileNames.${edge.id}`] = fnErr
      } else if (!val && askedEdgeRequiresFilename(edge)) {
        errors[`edgeFileNames.${edge.id}`] = "Required"
      }
    }

    const nodeInputs: BuildRecipeNodeRunInput[] = []

    for (const node of orderedNodes) {
      const prefix = `nodeInputs.${node.id}`
      if (node.kind === "input") {
        const { slot, derivesPlatformForTarget } = effectiveInputSlotForRootNode(
          node,
          graph.edges,
          graph.nodes,
          allKinds,
        )
        const items = rootInputs[node.id] ?? []
        if (items.length === 0) {
          errors[prefix] = "Select a build or upload a file"
          continue
        }
        const first = items[0]
        const fn = first.filename?.trim() ?? ""
        const fnErr = plainFilenameError(fn)
        if (fnErr) {
          errors[`${prefix}.filename`] = fnErr
        }
        if (first.source === "build") {
          if (!fn) {
            const needsInputFn = graph.edges.some((e) => {
              if (e.sourceNodeId !== node.id || !edgeSlotRequiresBuildFilename(e)) return false
              const effEdgeFn = (e.askFileName ? (edgeFileNames[e.id] ?? "") : e.fileName).trim()
              return effEdgeFn === ""
            })
            if (needsInputFn) {
              errors[`${prefix}.filename`] = "Required"
            }
          }
          nodeInputs.push({
            nodeId: node.id,
            input: {
              buildId: first.buildId,
              ...(fn ? { filename: fn } : {}),
            },
          })
        } else {
          const meta =
            slot.fileMetadata.length > 0
              ? evaluateFields(`${prefix}.metadata.`, slot.fileMetadata, first.metadata ?? {}, errors)
              : {}
          const requiresPerFilePlatform = !derivesPlatformForTarget && (slot.accepts?.platforms.length ?? 0) > 0
          if (requiresPerFilePlatform && !first.platform) {
            errors[`${prefix}.platform`] = "Pick a platform"
          }
          nodeInputs.push({
            nodeId: node.id,
            input: {
              fileId: first.fileId,
              ...(fn ? { filename: fn } : {}),
              ...(first.platform ? { platform: first.platform } : {}),
              ...(Object.keys(meta).length > 0 ? { metadata: meta } : {}),
            },
          })
        }
        continue
      }

      const fk = allKinds.get(node.moduleName)
      const target = fk?.targets.find((t) => t.id === node.target)
      if (!fk || !target) continue
      const st = getNodeState(node, fk, target)
      const plat = effectivePlatforms.get(node.id) || node.platform
      const askFields = targetFields(fk, target, plat || undefined).filter((f) => isFieldAskedOnRun(node, f))
      const values = askFields.length > 0 ? evaluateFields(`${prefix}.values.`, askFields, st.drafts, errors) : {}

      if (node.kind === "minion") {
        if (st.connections.length === 0) {
          errors[`${prefix}.connections`] = "Add at least one connection"
        }
        const conns: BuildConnectionInput[] = st.connections.map((c, i) => {
          const at = `${prefix}.connections[${i}]`
          const ch = channels.get(c.moduleName)
          const connKind = effectiveKind(c, target, ch)
          connectionFailoverErrors(at, c.failover, errors)
          return {
            moduleName: c.moduleName,
            kind: c.kind || null,
            name: c.name.trim() || null,
            description: c.description.trim() || null,
            settings: evaluateFields(`${at}.settings.`, settingFields(ch, connKind), c.settings, errors),
            values: evaluateFields(`${at}.values.`, paramFields(fk, c.moduleName, connKind), c.drafts, errors),
            failover: connectionFailoverInput(c.failover),
          }
        })
        nodeInputs.push({
          nodeId: node.id,
          values,
          ...(node.askCommands ? { commands: st.commands } : {}),
          connections: conns,
        })
      } else if (Object.keys(values).length > 0) {
        nodeInputs.push({
          nodeId: node.id,
          values,
        })
      }
    }

    return { errors, nodeInputs }
  }

  const schemasLoading = kindsQuery.isLoading || channelKindsQuery.isLoading || buildFilesQuery.isLoading
  const evaluated = schemasLoading ? { errors: {}, nodeInputs: [] } : evaluateAll()
  const shownErrors = submitted ? { ...evaluated.errors, ...serverErrors } : serverErrors

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (schemasLoading) return
    setSubmitted(true)
    setSubmitError(null)
    const { errors, nodeInputs } = evaluateAll()
    if (Object.keys(errors).length > 0) return

    const useInline = request.inlineGraph || !graph.id
    try {
      const res = await runRecipe.mutateAsync({
        operationId,
        input: {
          description: description.trim(),
          ...(useInline
            ? {
                nodes: toBuildRecipeNodeInputs(graph.nodes, allKinds, graph.edges),
                edges: toBuildRecipeEdgeInputs(graph.edges),
              }
            : {
                recipeId: graph.id,
              }),
          nodeInputs,
          edgeFileNames: Object.entries(edgeFileNames).map(([edgeId, fileName]) => ({
            edgeId,
            fileName: fileName.trim(),
          })),
        },
      })
      toast.success("Recipe pipeline started")
      onClose()
      onStarted(res.runBuildRecipe.bundleBuild.id)
    } catch (err) {
      const probs = problemsFromError(err)
      setServerErrors(probs)
      setSubmitError(probs[""] ?? errorMessage(err, "Failed to start recipe"))
    }
  }

  const chainLabels = orderedNodes.map((n) => recipeNodeTitle(n, allKinds)).join(" → ")

  // Picker context resolution for active minion node
  const pickerNode = picker ? orderedNodes.find((n) => n.id === picker.nodeId) : undefined
  const pickerKind = pickerNode ? allKinds.get(pickerNode.moduleName) : undefined
  const pickerTarget = pickerKind?.targets.find((t) => t.id === pickerNode?.target)
  const pickerNodeState = pickerNode ? getNodeState(pickerNode, pickerKind, pickerTarget) : undefined

  function addMinionConnection(node: RecipeNodeDraft, moduleName: string, ep: EndpointOption | null) {
    const fk = allKinds.get(node.moduleName)
    const target = fk?.targets.find((t) => t.id === node.target)
    if (!fk || !target) return
    const ch = channels.get(moduleName)
    clearServerError(`nodeInputs.${node.id}.connections`)
    clearServerError(`nodeInputs.${node.id}.connections[`)
    updateNodeState(node, fk, target, (cur) => {
      let draft = connectionDraft(fk, ch, { moduleName }, target)
      if (ep && ch) {
        draft = fillFromEndpoint(draft, ch, fk, ep, connectionNames(cur.connections))
      }
      const nextOpen = new Set(cur.openConnections)
      if (!ep) nextOpen.add(draft.key)
      return {
        ...cur,
        connections: [...cur.connections, draft],
        openConnections: nextOpen,
      }
    })
    setPicker(null)
  }

  function fillMinionConnection(node: RecipeNodeDraft, connKey: string, ep: EndpointOption) {
    const fk = allKinds.get(node.moduleName)
    const target = fk?.targets.find((t) => t.id === node.target)
    const ch = channels.get(ep.moduleName)
    if (!fk || !target || !ch) return
    clearServerError(`nodeInputs.${node.id}.connections[`)
    updateNodeState(node, fk, target, (cur) => {
      const idx = cur.connections.findIndex((c) => c.key === connKey)
      if (idx < 0) return cur
      const taken = connectionNames(cur.connections.filter((_, i) => i !== idx))
      const updated = fillFromEndpoint(cur.connections[idx], ch, fk, ep, taken)
      return {
        ...cur,
        connections: cur.connections.map((c, i) => (i === idx ? updated : c)),
      }
    })
    setPicker(null)
  }

  let pickerProps: Omit<
    ComponentProps<typeof ConnectionPickerDialog>,
    "open" | "onClose" | "operationId" | "channels" | "channelIcons"
  > | null = null
  if (picker && pickerNode && pickerKind && pickerTarget && pickerNodeState) {
    const speaks = pickerTarget.channels.map((c) => ({
      name: c.moduleName,
      why: channelUnusable(pickerTarget, c.moduleName, channels),
    }))
    const usable = speaks.filter((c) => c.why === null).map((c) => c.name)
    const usableConnKinds = [...new Set(usable.flatMap((m) => usableKinds(pickerTarget, channels.get(m), m)))]
    const fillingIdx = picker.fillKey ? pickerNodeState.connections.findIndex((c) => c.key === picker.fillKey) : -1
    pickerProps =
      fillingIdx < 0
        ? {
            title: `Add connection (${recipeNodeTitle(pickerNode, allKinds)})`,
            description: "Pick an endpoint to copy its settings, or start a blank connection.",
            kinds: usable,
            connectionKinds: usableConnKinds,
            blank: speaks,
            onEndpoint: (ep) => addMinionConnection(pickerNode, ep.moduleName, ep),
            onBlank: (mod) => addMinionConnection(pickerNode, mod, null),
          }
        : {
            title: `Fill connection ${fillingIdx + 1} from an endpoint`,
            description: "Its kind and settings become the endpoint's.",
            kinds: [pickerNodeState.connections[fillingIdx].moduleName],
            connectionKinds: usableKinds(
              pickerTarget,
              channels.get(pickerNodeState.connections[fillingIdx].moduleName),
              pickerNodeState.connections[fillingIdx].moduleName,
            ),
            onEndpoint: (ep) => fillMinionConnection(pickerNode, pickerNodeState.connections[fillingIdx].key, ep),
          }
  }

  const savingNode = savingEp ? orderedNodes.find((n) => n.id === savingEp.nodeId) : undefined
  const savingKind = savingNode ? allKinds.get(savingNode.moduleName) : undefined
  const savingTarget = savingKind?.targets.find((t) => t.id === savingNode?.target)
  const savingState = savingNode ? getNodeState(savingNode, savingKind, savingTarget) : undefined
  const savingIndex = savingEp && savingState ? savingState.connections.findIndex((c) => c.key === savingEp.connKey) : -1
  const savingConn = savingIndex >= 0 && savingState ? savingState.connections[savingIndex] : undefined

  return (
    <BuildFilesContext.Provider value={filesCtx}>
      <form onSubmit={handleSubmit} className="flex min-h-0 flex-1 flex-col">
        <DialogHeader className="border-b px-6 py-4 pr-12">
          <div className="flex items-center gap-2.5">
            <div className="flex size-8 shrink-0 items-center justify-center rounded-md border bg-muted/40">
              <WorkflowIcon className="size-4" />
            </div>
            <div className="min-w-0">
              <DialogTitle className="truncate">Run {graph.name}</DialogTitle>
              <DialogDescription className="truncate font-mono text-xs">{chainLabels}</DialogDescription>
            </div>
          </div>
        </DialogHeader>

        {schemasLoading ? (
          <div className="flex min-h-56 flex-1 items-center justify-center gap-2 p-8 text-sm text-muted-foreground">
            <Loader2Icon className="size-4 animate-spin" />
            Loading recipe schema…
          </div>
        ) : (
          <div className="min-h-0 flex-1 overflow-y-auto px-6 py-5">
            <div className="@container/settings flex flex-col gap-6">
              {submitError && (
                <ErrorBanner>{submitError}</ErrorBanner>
              )}

              <SettingsSection id={sectionId("Run details")} title="Run details">
                <SettingRow
                  id="recipe-run-description"
                  label="Description"
                  required
                  help="Stored on the resulting bundle build (and any root minion build)."
                  error={shownErrors.description}
                >
                  <Textarea
                    id="recipe-run-description"
                    value={description}
                    onChange={(e) => {
                      setDescription(e.target.value)
                      clearServerError("description")
                    }}
                    rows={2}
                    maxLength={500}
                    placeholder={`e.g. ${graph.name} for client staging`}
                    disabled={runRecipe.isPending}
                  />
                </SettingRow>
              </SettingsSection>

              {inputRootNodes.length > 0 && (
                <SettingsSection id={sectionId(ARTIFACT_INPUTS)} title={ARTIFACT_INPUTS}>
                  {inputRootNodes.map((node) => {
                    const title = recipeNodeTitle(node, allKinds)
                    const prefix = `nodeInputs.${node.id}`
                    const { slot, derivesPlatformForTarget } = effectiveInputSlotForRootNode(
                      node,
                      graph.edges,
                      graph.nodes,
                      allKinds,
                    )
                    const syntheticTarget: Target = {
                      id: node.id,
                      kind: "bundle",
                      label: title,
                      description: null,
                      format: "",
                      platforms: derivesPlatformForTarget?.platforms ?? ["any/any"],
                      platformFrom: derivesPlatformForTarget ? slot.key : null,
                      traits: [],
                      optionalTraits: [],
                      inputs: [slot],
                      fields: [],
                      channels: [],
                    }
                    const slotErrors: Record<string, string> = {}
                    const baseErr = shownErrors[prefix] ?? shownErrors[`${prefix}.input`]
                    if (baseErr) slotErrors[`inputs.${slot.key}`] = baseErr
                    const fnErr = shownErrors[`${prefix}.filename`] ?? shownErrors[`${prefix}.input.filename`]
                    if (fnErr) slotErrors[`inputs.${slot.key}.filename`] = fnErr
                    const platErr = shownErrors[`${prefix}.platform`] ?? shownErrors[`${prefix}.input.platform`]
                    if (platErr) slotErrors[`inputs.${slot.key}.platform`] = platErr

                    const metaPrefixClient = `${prefix}.metadata.`
                    const metaPrefixServer = `${prefix}.input.metadata.`
                    for (const [k, msg] of Object.entries(shownErrors)) {
                      if (k.startsWith(metaPrefixClient)) {
                        slotErrors[`inputs.${slot.key}.metadata.${k.slice(metaPrefixClient.length)}`] = msg
                      } else if (k.startsWith(metaPrefixServer)) {
                        slotErrors[`inputs.${slot.key}.metadata.${k.slice(metaPrefixServer.length)}`] = msg
                      }
                    }

                    return (
                      <BuildInputSlotRow
                        key={node.id}
                        target={syntheticTarget}
                        slot={slot}
                        selected={rootInputs[node.id] ?? []}
                        candidates={candidates}
                        candidatesById={candidatesById}
                        allKinds={allKinds}
                        icons={factoryIcons}
                        errors={slotErrors}
                        disabled={runRecipe.isPending}
                        onChange={(items) => {
                          setRootInputs((prev) => ({ ...prev, [node.id]: items }))
                          clearServerError(prefix)
                          clearServerError(`${prefix}.`)
                        }}
                      />
                    )
                  })}
                </SettingsSection>
              )}

              {stepNodes.map((node) => {
                const title = recipeNodeTitle(node, allKinds)
                const prefix = `nodeInputs.${node.id}`
                const fk = allKinds.get(node.moduleName)
                const target = fk?.targets.find((t) => t.id === node.target)
                if (!fk || !target) return null
                const plat = effectivePlatforms.get(node.id) || node.platform
                const askFields = targetFields(fk, target, plat || undefined).filter((f) => isFieldAskedOnRun(node, f))
                const st = getNodeState(node, fk, target)

                if (node.kind === "bundle" && askFields.length === 0) {
                  return null
                }

                return (
                  <div key={node.id} className="flex flex-col gap-4 rounded-xl border bg-muted/20 p-4">
                    <div className="flex items-center justify-between gap-2 border-b pb-2">
                      <div className="flex items-center gap-2">
                        <Badge variant="secondary" className="font-mono text-[10px] capitalize">
                          {node.kind}
                        </Badge>
                        <span className="text-sm font-semibold">{title}</span>
                      </div>
                      <span className="font-mono text-xs text-muted-foreground">
                        {node.moduleName} · {node.target}
                      </span>
                    </div>

                    {node.kind === "minion" && node.askCommands && fk.commands.length > 0 && (
                      <CommandPicker
                        id={`run-cmds-${node.id}`}
                        title="Commands"
                        commands={targetCommands(fk, target, plat || undefined)}
                        picked={st.commands}
                        defaults={defaultCommands(fk, target, plat || undefined)}
                        onChange={(picked) => {
                          clearServerError(`${prefix}.commands`)
                          clearServerError(`${prefix}.commands[`)
                          updateNodeState(node, fk, target, (cur) => ({
                            ...cur,
                            commands: pickedCommands(fk, target, picked, plat || undefined),
                          }))
                        }}
                        disabled={runRecipe.isPending}
                      />
                    )}

                    {askFields.length > 0 && (
                      <div className="flex flex-col gap-3">
                        {askFields.map((f) => (
                          <FieldRow
                            key={f.key}
                            idPrefix={`run-${node.id}`}
                            field={f}
                            draft={st.drafts[f.key]}
                            onChange={(d) => {
                              clearServerError(`${prefix}.values.${f.key}`)
                              updateNodeState(node, fk, target, (cur) => ({
                                ...cur,
                                drafts: { ...cur.drafts, [f.key]: d },
                              }))
                            }}
                            error={shownErrors[`${prefix}.values.${f.key}`]}
                            disabled={runRecipe.isPending}
                          />
                        ))}
                      </div>
                    )}

                    {node.kind === "minion" && (
                      <MinionConnectionsBlock
                        node={node}
                        fk={fk}
                        target={target}
                        operationId={operationId}
                        channels={channels}
                        channelIcons={channelIcons}
                        connections={st.connections}
                        openConnections={st.openConnections}
                        errors={shownErrors}
                        errorPrefix={prefix}
                        disabled={runRecipe.isPending}
                        onToggleOpen={(key, open) =>
                          updateNodeState(node, fk, target, (cur) => {
                            const next = new Set(cur.openConnections)
                            if (open) next.add(key)
                            else next.delete(key)
                            return { ...cur, openConnections: next }
                          })
                        }
                        onUpdateConnections={(fn) => {
                          clearServerError(`${prefix}.connections`)
                          clearServerError(`${prefix}.connections[`)
                          updateNodeState(node, fk, target, (cur) => ({
                            ...cur,
                            connections: fn(cur.connections),
                          }))
                        }}
                        onOpenPicker={(fillKey) => setPicker({ nodeId: node.id, fillKey })}
                        onSaveEndpoint={(connKey) => setSavingEp({ nodeId: node.id, connKey })}
                      />
                    )}
                  </div>
                )
              })}

              {askedEdges.length > 0 && (
                <SettingsSection id={sectionId("Intermediate filenames")} title="Intermediate filenames">
                  {askedEdges.map((edge) => {
                    const src = graph.nodes.find((n) => n.id === edge.sourceNodeId)
                    const dst = graph.nodes.find((n) => n.id === edge.targetNodeId)
                    const label = `${src ? recipeNodeTitle(src, allKinds) : edge.sourceNodeId} → ${dst ? recipeNodeTitle(dst, allKinds) : edge.targetNodeId}`
                    const reqFn = askedEdgeRequiresFilename(edge)
                    return (
                      <SettingRow
                        key={edge.id}
                        id={`run-edge-${edge.id}`}
                        label={label}
                        required={reqFn}
                        help={
                          reqFn
                            ? `Filename passed into slot "${edge.targetSlot}".`
                            : `Filename passed into slot "${edge.targetSlot}". Leave empty to keep the upstream filename.`
                        }
                        error={shownErrors[`edgeFileNames.${edge.id}`]}
                      >
                        <Input
                          id={`run-edge-${edge.id}`}
                          value={edgeFileNames[edge.id] ?? ""}
                          onChange={(e) => {
                            setEdgeFileNames((prev) => ({ ...prev, [edge.id]: e.target.value }))
                            clearServerError(`edgeFileNames.${edge.id}`)
                          }}
                          placeholder="e.g. client-app.exe"
                          maxLength={255}
                          disabled={runRecipe.isPending}
                          aria-invalid={!!shownErrors[`edgeFileNames.${edge.id}`] || undefined}
                        />
                      </SettingRow>
                    )
                  })}
                </SettingsSection>
              )}
            </div>
          </div>
        )}

        <DialogFooter className="mx-0 mb-0 rounded-none border-t px-6 py-3.5">
          <Button type="button" variant="outline" onClick={onClose} disabled={runRecipe.isPending}>
            Cancel
          </Button>
          <Button type="submit" disabled={runRecipe.isPending || schemasLoading}>
            <PlayIcon className="size-4" />
            {runRecipe.isPending ? "Starting pipeline..." : "Run recipe"}
          </Button>
        </DialogFooter>
      </form>

      {pickerProps && (
        <ConnectionPickerDialog
          open={picker !== null}
          onClose={() => setPicker(null)}
          operationId={operationId}
          channels={channels}
          channelIcons={channelIcons}
          {...pickerProps}
        />
      )}

      {savingKind && savingTarget && (
        <SaveEndpointDialog
          open={savingEp !== null && savingIndex >= 0}
          onClose={() => setSavingEp(null)}
          operationId={operationId}
          factory={savingKind.name}
          channel={savingConn && channels.get(savingConn.moduleName)}
          channelIcon={savingConn && channelIcons.get(savingConn.moduleName)}
          connection={savingConn}
          connectionKind={
            savingConn ? effectiveKind(savingConn, savingTarget, channels.get(savingConn.moduleName)) : ""
          }
          index={savingIndex}
        />
      )}
    </BuildFilesContext.Provider>
  )
}

function MinionConnectionsBlock({
  node,
  fk,
  target,
  operationId,
  channels,
  channelIcons,
  connections,
  openConnections,
  errors,
  errorPrefix,
  disabled,
  onToggleOpen,
  onUpdateConnections,
  onOpenPicker,
  onSaveEndpoint,
}: {
  node: RecipeNodeDraft
  fk: FactoryKind
  target: Target
  operationId: string
  channels: ReadonlyMap<string, ChannelKind>
  channelIcons: ReturnType<typeof useChannelIcons>
  connections: ConnectionDraft[]
  openConnections: Set<string>
  errors: Record<string, string>
  errorPrefix: string
  disabled: boolean
  onToggleOpen: (key: string, open: boolean) => void
  onUpdateConnections: (fn: (cs: ConnectionDraft[]) => ConnectionDraft[]) => void
  onOpenPicker: (fillKey: string | null) => void
  onSaveEndpoint: (connKey: string) => void
}) {
  // Remap node-scoped connection errors to local keys expected by ConnectionCard.
  const localErrors: Record<string, string> = {}
  const subPrefix = `${errorPrefix}.`
  for (const [k, v] of Object.entries(errors)) {
    if (k.startsWith(subPrefix)) localErrors[k.slice(subPrefix.length)] = v
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Connections</div>
      {localErrors.connections && <p className="text-xs text-destructive">{localErrors.connections}</p>}
      <div className={cn("flex flex-col gap-3 rounded-xl p-3", CARD_GROUND)}>
        {connections.map((c, i) => {
          const ch = channels.get(c.moduleName)
          return (
            <ConnectionCard
              key={c.key}
              id={`recipe-conn-${node.id}-${c.key}`}
              open={openConnections.has(c.key)}
              onOpenChange={(open) => onToggleOpen(c.key, open)}
              operationId={operationId}
              index={i}
              count={connections.length}
              connection={c}
              kind={fk}
              kinds={usableKinds(target, ch, c.moduleName)}
              channel={ch}
              channelIcon={channelIcons.get(c.moduleName)}
              errors={localErrors}
              disabled={disabled}
              onKind={(k) => onUpdateConnections((cs) => cs.map((x, j) => (j === i ? withKind(x, k, ch, fk) : x)))}
              onName={(name) =>
                onUpdateConnections((cs) => cs.map((x, j) => (j === i ? { ...x, name, named: name.trim() !== "" } : x)))
              }
              onDescription={(desc) =>
                onUpdateConnections((cs) =>
                  cs.map((x, j) => (j === i ? { ...x, description: desc, described: desc.trim() !== "" } : x)),
                )
              }
              onSetting={(key, d) =>
                onUpdateConnections((cs) =>
                  cs.map((x, j) => (j === i ? { ...x, settings: { ...x.settings, [key]: d } } : x)),
                )
              }
              onParam={(key, d) =>
                onUpdateConnections((cs) =>
                  cs.map((x, j) => (j === i ? { ...x, drafts: { ...x.drafts, [key]: d } } : x)),
                )
              }
              onFill={() => onOpenPicker(c.key)}
              onSave={() => onSaveEndpoint(c.key)}
              onMove={(by) => onUpdateConnections((cs) => move(cs, i, by))}
              onRemove={() => onUpdateConnections((cs) => cs.filter((_, j) => j !== i))}
              buildFailAfter={5}
              onFailover={(failover) =>
                onUpdateConnections((cs) => cs.map((x, j) => (j === i ? { ...x, failover } : x)))
              }
            />
          )
        })}
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="self-start"
          disabled={disabled || target.channels.length === 0}
          onClick={() => onOpenPicker(null)}
        >
          <PlusIcon className="size-3.5" />
          Add connection
        </Button>
      </div>
    </div>
  )
}
