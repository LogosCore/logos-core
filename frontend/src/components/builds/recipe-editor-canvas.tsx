import { useCallback, useMemo, useRef, useState } from "react"
import {
  Background,
  Controls,
  MarkerType,
  ReactFlow,
  ReactFlowProvider,
  type Connection,
  type Edge,
  type IsValidConnection,
  type NodeChange,
} from "@xyflow/react"
import "@xyflow/react/dist/style.css"
import { useTheme } from "next-themes"
import {
  AlertCircleIcon,
  BracesIcon,
  CheckCircle2Icon,
  ChevronDownIcon,
  CopyIcon,
  DownloadIcon,
  FileInputIcon,
  FileUpIcon,
  HammerIcon,
  LockIcon,
  PackageIcon,
  PinIcon,
  PlayIcon,
  SaveIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { FieldControl } from "@/components/modules/management/field-control"
import {
  emptyDraft,
  fieldApplies,
  initialDraft,
  parseDraft,
  type Draft,
  type FieldDef,
} from "@/components/modules/management/field-values"
import { ModuleIcon } from "@/components/modules/module-icon"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { CommandPicker } from "./command-picker"
import {
  defaultCommands,
  pickedCommands,
  platformLabel,
  targetCommands,
  targetFields,
  type BundleTargetOption,
  type FactoryKind,
  type Target,
} from "./build-values"
import {
  canConnectRecipeEdge,
  compatibleNextBundlesForNode,
  exportRecipeJson,
  isAlwaysAskField,
  isFieldAskedOnRun,
  makeFactoryNodeDraft,
  makeInputNodeDraft,
  recipeExportFileName,
  recipeNodeTitle,
  resolveStaticNodePlatforms,
  validateRecipeDraft,
  type RecipeEdgeDraft,
  type RecipeImport,
  type RecipeNodeDraft,
} from "./recipe-values"
import { ImportRecipeDialog } from "./import-recipe-dialog"
import { deliverRecipeJson } from "./recipe-export"
import { RecipeFlowNode, type RecipeFlowNodeType } from "./recipe-canvas-nodes"

const nodeTypes = {
  recipeNode: RecipeFlowNode,
}

const AS_TEXT = { secretAsText: true }

export interface RecipeEditorCanvasProps {
  initialId: string | null
  initialName: string
  initialDescription: string
  initialNodes: RecipeNodeDraft[]
  initialEdges: RecipeEdgeDraft[]
  initialNotes?: string[]
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  canSave: boolean
  canRun: boolean
  saving: boolean
  saveError: string | null
  onSave: (name: string, description: string, nodes: RecipeNodeDraft[], edges: RecipeEdgeDraft[]) => void
  onRunNow: (name: string, description: string, nodes: RecipeNodeDraft[], edges: RecipeEdgeDraft[]) => void
  onClose: () => void
}

export default function RecipeEditorCanvas(props: RecipeEditorCanvasProps) {
  return (
    <ReactFlowProvider>
      <RecipeEditorCanvasInner {...props} />
    </ReactFlowProvider>
  )
}

function RecipeEditorCanvasInner({
  initialId,
  initialName,
  initialDescription,
  initialNodes,
  initialEdges,
  initialNotes,
  allKinds,
  icons,
  canSave,
  canRun,
  saving,
  saveError,
  onSave,
  onRunNow,
  onClose,
}: RecipeEditorCanvasProps) {
  const { resolvedTheme } = useTheme()
  const [name, setName] = useState(initialName)
  const [description, setDescription] = useState(initialDescription)
  const [nodes, setNodes] = useState<RecipeNodeDraft[]>(initialNodes)
  const [edges, setEdges] = useState<RecipeEdgeDraft[]>(initialEdges)
  const [notes, setNotes] = useState<string[]>(initialNotes ?? [])
  const [importingJson, setImportingJson] = useState(false)
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(initialNodes[0]?.id ?? null)
  const [selectedEdgeId, setSelectedEdgeId] = useState<string | null>(null)
  const [nodeLayout, setNodeLayout] = useState<
    Record<string, { measured?: { width?: number; height?: number }; dragging?: boolean }>
  >({})
  const idCounter = useRef(initialNodes.length + initialEdges.length + 1)

  const nextId = (prefix: string) => {
    let candidate = `${prefix}_${idCounter.current++}`
    while (nodes.some((n) => n.id === candidate) || edges.some((e) => e.id === candidate)) {
      candidate = `${prefix}_${idCounter.current++}`
    }
    return candidate
  }

  const minionTargets = useMemo(() => {
    const list: { factory: FactoryKind; target: Target }[] = []
    for (const fk of allKinds.values()) {
      for (const t of fk.targets) {
        if (t.kind !== "bundle") list.push({ factory: fk, target: t })
      }
    }
    return list
  }, [allKinds])

  const bundleTargets = useMemo(() => {
    const list: { factory: FactoryKind; target: Target }[] = []
    for (const fk of allKinds.values()) {
      for (const t of fk.targets) {
        if (t.kind === "bundle") list.push({ factory: fk, target: t })
      }
    }
    return list
  }, [allKinds])

  const resolvedPlatforms = useMemo(
    () => resolveStaticNodePlatforms(nodes, edges, allKinds),
    [nodes, edges, allKinds],
  )

  const validationIssues = useMemo(
    () => validateRecipeDraft(name, nodes, edges, allKinds, true),
    [name, nodes, edges, allKinds],
  )

  const runIssues = useMemo(
    () => validateRecipeDraft(name || "Ad-hoc recipe", nodes, edges, allKinds, false),
    [name, nodes, edges, allKinds],
  )

  const handleQuickAddNext = useCallback(
    (sourceNodeId: string, option: BundleTargetOption) => {
      const src = nodes.find((n) => n.id === sourceNodeId)
      if (!src) return
      const newNodeId = `step_${idCounter.current++}`
      const srcPlat = resolvedPlatforms.get(sourceNodeId) ?? ""
      const existingDownstream = edges.filter((e) => e.sourceNodeId === sourceNodeId).length
      const newNode = makeFactoryNodeDraft(
        newNodeId,
        option.factory,
        option.target,
        {
          x: src.positionX + 340,
          y: src.positionY + existingDownstream * 150,
        },
        srcPlat,
      )
      const newEdge: RecipeEdgeDraft = {
        id: `edge_${idCounter.current++}`,
        sourceNodeId,
        targetNodeId: newNodeId,
        targetSlot: option.slot.key,
        position: 0,
        fileName: "",
        askFileName: false,
      }
      setNodes((prev) => [...prev, newNode])
      setEdges((prev) => [...prev, newEdge])
      setSelectedEdgeId(null)
      setSelectedNodeId(newNodeId)
    },
    [nodes, edges, resolvedPlatforms],
  )

  const outgoingCount = useMemo(() => {
    const counts = new Map<string, number>()
    for (const e of edges) counts.set(e.sourceNodeId, (counts.get(e.sourceNodeId) ?? 0) + 1)
    return counts
  }, [edges])

  const flowNodes: RecipeFlowNodeType[] = useMemo(() => {
    return nodes.map((n) => {
      const fk = allKinds.get(n.moduleName)
      const target = fk?.targets.find((t) => t.id === n.target)
      const plat = resolvedPlatforms.get(n.id) ?? n.platform
      const fields = fk && target ? targetFields(fk, target, plat || undefined) : []
      const askFieldsCount = fields.filter((f) => isFieldAskedOnRun(n, f)).length
      const askCount =
        n.kind === "input"
          ? 1
          : askFieldsCount + (n.kind === "minion" ? 1 + (n.askCommands ? 1 : 0) : 0)
      const isSink = n.kind === "bundle" && (outgoingCount.get(n.id) ?? 0) === 0
      const slots =
        n.kind === "bundle" && target
          ? target.inputs.map((slot) => ({
              slot,
              connectedCount: edges.filter((e) => e.targetNodeId === n.id && e.targetSlot === slot.key).length,
            }))
          : []

      const layout = nodeLayout[n.id]

      return {
        id: n.id,
        type: "recipeNode",
        position: { x: n.positionX, y: n.positionY },
        selected: selectedNodeId === n.id,
        ...(layout?.measured ? { measured: layout.measured } : {}),
        ...(layout?.dragging !== undefined ? { dragging: layout.dragging } : {}),
        data: {
          kind: n.kind,
          title: recipeNodeTitle(n, allKinds),
          subtitle:
            n.kind === "input"
              ? n.allowFiles
                ? "Build or uploaded file"
                : "Existing build only"
              : `${n.moduleName} · ${n.target}`,
          icon: n.kind !== "input" ? icons.get(n.moduleName) : undefined,
          outputFormat: n.kind === "input" ? null : (target?.format ?? null),
          platform: plat,
          askCount,
          isSink,
          slots,
          nextOptions: compatibleNextBundlesForNode(nodes, edges, n.id, allKinds),
          onQuickAddNext: handleQuickAddNext,
        },
      }
    })
  }, [nodes, edges, allKinds, icons, resolvedPlatforms, outgoingCount, selectedNodeId, nodeLayout, handleQuickAddNext])

  const flowEdges: Edge[] = useMemo(() => {
    return edges.map((e) => {
      const label = e.askFileName
        ? e.fileName
          ? `rename: ${e.fileName} (ask)`
          : "rename on run"
        : e.fileName
          ? `as ${e.fileName}`
          : undefined
      const selected = selectedEdgeId === e.id
      return {
        id: e.id,
        source: e.sourceNodeId,
        sourceHandle: "out",
        target: e.targetNodeId,
        targetHandle: e.targetSlot,
        selected,
        label,
        animated: selected,
        markerEnd: { type: MarkerType.ArrowClosed },
        style: {
          strokeWidth: selected ? 2.5 : 1.75,
        },
      }
    })
  }, [edges, selectedEdgeId])

  const handleNodesChange = useCallback((changes: NodeChange<RecipeFlowNodeType>[]) => {
    let hasPosition = false
    let hasLayout = false
    for (const ch of changes) {
      if (ch.type === "position") {
        if (ch.position) hasPosition = true
        if (ch.dragging !== undefined) hasLayout = true
      } else if (ch.type === "dimensions" && ch.dimensions) {
        hasLayout = true
      }
    }
    if (hasPosition) {
      setNodes((prev) => {
        let updated = prev
        for (const ch of changes) {
          if (ch.type === "position" && ch.position) {
            const { x, y } = ch.position
            updated = updated.map((n) => (n.id === ch.id ? { ...n, positionX: x, positionY: y } : n))
          }
        }
        return updated
      })
    }
    if (hasLayout) {
      setNodeLayout((prev) => {
        const next = { ...prev }
        for (const ch of changes) {
          if (ch.type === "dimensions" && ch.dimensions) {
            next[ch.id] = { ...next[ch.id], measured: { ...ch.dimensions } }
          } else if (ch.type === "position" && ch.dragging !== undefined) {
            next[ch.id] = { ...next[ch.id], dragging: ch.dragging }
          }
        }
        return next
      })
    }
  }, [])

  const isValidConnection: IsValidConnection = useCallback(
    (conn) => {
      if (!conn.source || !conn.target || !conn.targetHandle) return false
      return canConnectRecipeEdge(nodes, edges, conn.source, conn.target, conn.targetHandle, allKinds) === null
    },
    [nodes, edges, allKinds],
  )

  const handleConnect = useCallback(
    (conn: Connection) => {
      if (!conn.source || !conn.target || !conn.targetHandle) return
      const issue = canConnectRecipeEdge(nodes, edges, conn.source, conn.target, conn.targetHandle, allKinds)
      if (issue) {
        toast.error("Incompatible connection", { description: issue })
        return
      }
      const slotCount = edges.filter((e) => e.targetNodeId === conn.target && e.targetSlot === conn.targetHandle).length
      const newEdge: RecipeEdgeDraft = {
        id: `edge_${idCounter.current++}`,
        sourceNodeId: conn.source,
        targetNodeId: conn.target,
        targetSlot: conn.targetHandle,
        position: slotCount,
        fileName: "",
        askFileName: false,
      }
      setEdges((prev) => [...prev, newEdge])
      setSelectedNodeId(null)
      setSelectedEdgeId(newEdge.id)
    },
    [nodes, edges, allKinds],
  )

  function addMinionNode(factory: FactoryKind, target: Target) {
    const id = nextId("minion")
    const rootCount = nodes.filter((n) => n.kind !== "bundle").length
    const draft = makeFactoryNodeDraft(id, factory, target, { x: 60, y: 80 + rootCount * 170 })
    setNodes((prev) => [...prev, draft])
    setSelectedEdgeId(null)
    setSelectedNodeId(id)
  }

  function addInputNode() {
    const id = nextId("input")
    const rootCount = nodes.filter((n) => n.kind !== "bundle").length
    const inputCount = nodes.filter((n) => n.kind === "input").length
    const draft = makeInputNodeDraft(
      id,
      { x: 60, y: 80 + rootCount * 170 },
      inputCount === 0 ? "Input Artifact" : `Input Artifact ${inputCount + 1}`,
    )
    setNodes((prev) => [...prev, draft])
    setSelectedEdgeId(null)
    setSelectedNodeId(id)
  }

  function addBundleNode(factory: FactoryKind, target: Target) {
    const id = nextId("bundle")
    const maxX = nodes.reduce((acc, n) => Math.max(acc, n.positionX), 60)
    const draft = makeFactoryNodeDraft(id, factory, target, {
      x: nodes.length === 0 ? 340 : maxX + 340,
      y: 100,
    })
    setNodes((prev) => [...prev, draft])
    setSelectedEdgeId(null)
    setSelectedNodeId(id)
  }

  function removeNode(nodeId: string) {
    setNodes((prev) => prev.filter((n) => n.id !== nodeId))
    setEdges((prev) => prev.filter((e) => e.sourceNodeId !== nodeId && e.targetNodeId !== nodeId))
    setNodeLayout((prev) => {
      const next = { ...prev }
      delete next[nodeId]
      return next
    })
    if (selectedNodeId === nodeId) setSelectedNodeId(null)
  }

  function removeEdge(edgeId: string) {
    setEdges((prev) => prev.filter((e) => e.id !== edgeId))
    if (selectedEdgeId === edgeId) setSelectedEdgeId(null)
  }

  function applyImportedRecipe(imp: RecipeImport) {
    setName(imp.name)
    setDescription(imp.description)
    setNodes(imp.nodes)
    setEdges(imp.edges)
    setNotes(imp.notes)
    setNodeLayout({})
    setSelectedEdgeId(null)
    setSelectedNodeId(imp.nodes[0]?.id ?? null)
    idCounter.current += imp.nodes.length + imp.edges.length + 1
    toast.success(`Loaded "${imp.name}" from JSON`)
  }

  function exportCurrentDraft(mode: "copy" | "download") {
    const json = exportRecipeJson({ name, description, nodes, edges }, allKinds)
    void deliverRecipeJson(json, recipeExportFileName(name), mode)
  }

  const selectedNode = useMemo(
    () => (selectedNodeId ? (nodes.find((n) => n.id === selectedNodeId) ?? null) : null),
    [nodes, selectedNodeId],
  )
  const selectedEdge = useMemo(
    () => (selectedEdgeId ? (edges.find((e) => e.id === selectedEdgeId) ?? null) : null),
    [edges, selectedEdgeId],
  )

  return (
    <div className="flex h-full min-h-0 flex-1 flex-col">
      {/* Top Header Bar */}
      <div className="flex flex-wrap items-center gap-3 border-b bg-card px-4 py-2.5">
        <div className="flex min-w-0 flex-1 items-center gap-2.5">
          <Input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Recipe name (e.g. Windows EXE → ZIP → ISO)..."
            maxLength={120}
            className="h-8 max-w-80 font-medium"
            aria-label="Recipe name"
          />
          <Badge variant="outline" className="shrink-0 text-xs">
            {initialId ? "Editing recipe" : "New recipe"}
          </Badge>
          {runIssues.length === 0 ? (
            <span className="inline-flex items-center gap-1 text-xs text-emerald-600 dark:text-emerald-400">
              <CheckCircle2Icon className="size-3.5" />
              Valid pipeline
            </span>
          ) : (
            <span className="inline-flex items-center gap-1 truncate text-xs text-amber-600 dark:text-amber-400" title={runIssues[0]}>
              <AlertCircleIcon className="size-3.5 shrink-0" />
              <span className="truncate">{runIssues[0]}</span>
            </span>
          )}
        </div>

        {/* Palette & Actions */}
        <div className="flex flex-wrap items-center gap-2">
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button variant="outline" size="sm" disabled={minionTargets.length === 0}>
                  <HammerIcon className="size-3.5" />
                  + Minion
                  <ChevronDownIcon className="size-3.5" />
                </Button>
              }
            />
            <DropdownMenuContent align="end" className="max-h-64 w-max min-w-56 max-w-80 overflow-y-auto">
              {minionTargets.map(({ factory, target }) => (
                <DropdownMenuItem
                  key={`${factory.name}:${target.id}`}
                  onClick={() => addMinionNode(factory, target)}
                >
                  <ModuleIcon type="factory" icon={icons.get(factory.name)} className="size-4 shrink-0" />
                  <span className="truncate">
                    <span className="font-mono">{factory.name}</span> · {target.label}
                  </span>
                  <span className="ml-auto shrink-0 pl-3 font-mono text-xs text-muted-foreground">{target.format}</span>
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>

          <Button variant="outline" size="sm" onClick={addInputNode}>
            <FileInputIcon className="size-3.5" />
            + Input slot
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button variant="outline" size="sm" disabled={bundleTargets.length === 0}>
                  <PackageIcon className="size-3.5" />
                  + Bundle step
                  <ChevronDownIcon className="size-3.5" />
                </Button>
              }
            />
            <DropdownMenuContent align="end" className="max-h-64 w-max min-w-56 max-w-80 overflow-y-auto">
              {bundleTargets.map(({ factory, target }) => (
                <DropdownMenuItem
                  key={`${factory.name}:${target.id}`}
                  onClick={() => addBundleNode(factory, target)}
                >
                  <ModuleIcon type="factory" icon={icons.get(factory.name)} className="size-4 shrink-0" />
                  <span className="truncate">
                    <span className="font-mono">{factory.name}</span> · {target.label}
                  </span>
                  <span className="ml-auto shrink-0 pl-3 font-mono text-xs text-muted-foreground">{target.format}</span>
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>

          <div className="mx-1 h-5 w-px bg-border" />

          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button variant="outline" size="sm">
                  <BracesIcon className="size-3.5" />
                  JSON
                  <ChevronDownIcon className="size-3.5" />
                </Button>
              }
            />
            <DropdownMenuContent align="end" className="w-max min-w-48">
              <DropdownMenuItem disabled={nodes.length === 0} onClick={() => exportCurrentDraft("copy")}>
                <CopyIcon className="size-4" />
                Copy as JSON
              </DropdownMenuItem>
              <DropdownMenuItem disabled={nodes.length === 0} onClick={() => exportCurrentDraft("download")}>
                <DownloadIcon className="size-4" />
                Download as JSON
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => setImportingJson(true)}>
                <FileUpIcon className="size-4" />
                Import from JSON…
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          {canRun && (
            <Button
              variant="secondary"
              size="sm"
              disabled={runIssues.length > 0 || saving}
              onClick={() => onRunNow(name.trim() || "Ad-hoc recipe", description, nodes, edges)}
            >
              <PlayIcon className="size-3.5" />
              Run now…
            </Button>
          )}
          {canSave && (
            <Button
              size="sm"
              disabled={validationIssues.length > 0 || saving}
              onClick={() => onSave(name, description, nodes, edges)}
            >
              <SaveIcon className="size-3.5" />
              {saving ? "Saving..." : "Save recipe"}
            </Button>
          )}
          <Button variant="ghost" size="icon-sm" onClick={onClose} aria-label="Close recipe editor">
            <XIcon className="size-4" />
          </Button>
        </div>
      </div>

      {saveError && (
        <div className="border-b bg-destructive/15 px-4 py-2 text-xs text-destructive">{saveError}</div>
      )}
      {notes.length > 0 && (
        <div className="flex items-start justify-between gap-3 border-b bg-amber-500/10 px-4 py-2 text-xs text-amber-700 dark:text-amber-400">
          <div className="flex flex-col gap-0.5">
            {notes.map((n) => (
              <span key={n}>{n}</span>
            ))}
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            onClick={() => setNotes([])}
            aria-label="Dismiss import notices"
          >
            <XIcon className="size-3.5" />
          </Button>
        </div>
      )}

      {/* Main Split Body: Canvas + Inspector */}
      <div className="flex min-h-0 flex-1">
        <div className="relative min-h-0 flex-1 bg-muted/20">
          <ReactFlow
            nodes={flowNodes}
            edges={flowEdges}
            nodeTypes={nodeTypes}
            onNodesChange={handleNodesChange}
            onConnect={handleConnect}
            isValidConnection={isValidConnection}
            onNodeClick={(_, node) => {
              setSelectedEdgeId(null)
              setSelectedNodeId(node.id)
            }}
            onEdgeClick={(_, edge) => {
              setSelectedNodeId(null)
              setSelectedEdgeId(edge.id)
            }}
            onPaneClick={() => {
              setSelectedNodeId(null)
              setSelectedEdgeId(null)
            }}
            colorMode={resolvedTheme === "light" ? "light" : "dark"}
            proOptions={{ hideAttribution: true }}
            fitView
            fitViewOptions={{ padding: 0.25, maxZoom: 1 }}
            minZoom={0.25}
            maxZoom={1.5}
          >
            <Background gap={20} size={1} />
            <Controls showInteractive={false} />
          </ReactFlow>

          {nodes.length === 0 && (
            <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center gap-2 p-6 text-center">
              <p className="text-sm font-medium">Start your build recipe</p>
              <p className="max-w-md text-xs text-muted-foreground">
                Add a <strong>+ Minion</strong> build (to compile a fresh minion each run) or an{" "}
                <strong>+ Input slot</strong> (to wrap any existing build or uploaded file), then click the{" "}
                <strong>+</strong> button on its output handle to chain compatible bundle steps.
              </p>
            </div>
          )}
        </div>

        {/* Right-hand Inspector Sidebar */}
        <aside className="flex w-96 shrink-0 flex-col overflow-y-auto border-l bg-card">
          {selectedNode ? (
            <NodeInspector
              key={selectedNode.id}
              node={selectedNode}
              resolvedPlatform={resolvedPlatforms.get(selectedNode.id) ?? selectedNode.platform}
              allKinds={allKinds}
              onUpdate={(updater) =>
                setNodes((prev) => prev.map((n) => (n.id === selectedNode.id ? updater(n) : n)))
              }
              onDelete={() => removeNode(selectedNode.id)}
            />
          ) : selectedEdge ? (
            <EdgeInspector
              edge={selectedEdge}
              nodes={nodes}
              allKinds={allKinds}
              onUpdate={(updater) =>
                setEdges((prev) => prev.map((e) => (e.id === selectedEdge.id ? updater(e) : e)))
              }
              onDelete={() => removeEdge(selectedEdge.id)}
            />
          ) : (
            <RecipeOverviewInspector
              name={name}
              description={description}
              onNameChange={setName}
              onDescriptionChange={setDescription}
              issues={validationIssues}
              nodeCount={nodes.length}
              edgeCount={edges.length}
            />
          )}
        </aside>
      </div>

      <ImportRecipeDialog
        open={importingJson}
        onClose={() => setImportingJson(false)}
        allKinds={allKinds}
        onImported={applyImportedRecipe}
      />
    </div>
  )
}

function RecipeOverviewInspector({
  name,
  description,
  onNameChange,
  onDescriptionChange,
  issues,
  nodeCount,
  edgeCount,
}: {
  name: string
  description: string
  onNameChange: (v: string) => void
  onDescriptionChange: (v: string) => void
  issues: string[]
  nodeCount: number
  edgeCount: number
}) {
  return (
    <div className="flex flex-col gap-5 p-4">
      <div>
        <h3 className="text-sm font-semibold">Recipe Details</h3>
        <p className="text-xs text-muted-foreground">
          Saved recipes are shared across operations. Operation-specific items (connections, credentials, uploaded
          files) are always asked when the recipe runs.
        </p>
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor="recipe-overview-name" className="text-xs font-medium">
          Name <span className="text-destructive">*</span>
        </label>
        <Input
          id="recipe-overview-name"
          value={name}
          onChange={(e) => onNameChange(e.target.value)}
          placeholder="e.g. Standard Delivery Container"
          maxLength={120}
        />
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor="recipe-overview-desc" className="text-xs font-medium">
          Description
        </label>
        <Textarea
          id="recipe-overview-desc"
          value={description}
          onChange={(e) => onDescriptionChange(e.target.value)}
          rows={3}
          maxLength={1000}
          placeholder="Notes on when to use this pipeline..."
        />
      </div>

      <div className="rounded-lg border bg-muted/30 p-3 text-xs">
        <div className="mb-2 font-medium">
          Graph summary: {nodeCount} {nodeCount === 1 ? "node" : "nodes"} · {edgeCount}{" "}
          {edgeCount === 1 ? "edge" : "edges"}
        </div>
        {issues.length === 0 ? (
          <div className="flex items-center gap-1.5 text-emerald-600 dark:text-emerald-400">
            <CheckCircle2Icon className="size-3.5 shrink-0" />
            Ready to save or run. Click any node or edge on the canvas to configure parameters or filename overrides.
          </div>
        ) : (
          <ul className="flex flex-col gap-1 text-amber-600 dark:text-amber-400">
            {issues.map((iss) => (
              <li key={iss} className="flex items-start gap-1.5">
                <AlertCircleIcon className="mt-0.5 size-3.5 shrink-0" />
                <span>{iss}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

function NodeInspector({
  node,
  resolvedPlatform,
  allKinds,
  onUpdate,
  onDelete,
}: {
  node: RecipeNodeDraft
  resolvedPlatform: string
  allKinds: ReadonlyMap<string, FactoryKind>
  onUpdate: (fn: (n: RecipeNodeDraft) => RecipeNodeDraft) => void
  onDelete: () => void
}) {
  const fk = allKinds.get(node.moduleName)
  const target = fk?.targets.find((t) => t.id === node.target)
  const fields = useMemo(
    () => (fk && target ? targetFields(fk, target, resolvedPlatform || undefined) : []),
    [fk, target, resolvedPlatform],
  )

  const [drafts, setDrafts] = useState<Record<string, Draft>>(() => {
    const out: Record<string, Draft> = {}
    for (const f of fields) {
      out[f.key] = initialDraft(f, node.values[f.key] ?? f.default ?? null, AS_TEXT)
    }
    return out
  })

  function handleFieldDraft(field: FieldDef, d: Draft) {
    setDrafts((prev) => ({ ...prev, [field.key]: d }))
    const parsed = parseDraft(field, d)
    if (parsed.ok) {
      onUpdate((n) => ({
        ...n,
        values: { ...n.values, [field.key]: parsed.value },
      }))
    }
  }

  function toggleAskField(field: FieldDef, ask: boolean) {
    if (isAlwaysAskField(field)) return
    onUpdate((n) => {
      const nextAsk = ask
        ? [...new Set([...n.askFields, field.key])]
        : n.askFields.filter((k) => k !== field.key)
      return { ...n, askFields: nextAsk }
    })
  }

  const commands = useMemo(
    () => (fk && target && node.kind === "minion" ? targetCommands(fk, target, resolvedPlatform || undefined) : []),
    [fk, target, node.kind, resolvedPlatform],
  )
  const cmdDefaults = useMemo(
    () => (fk && target && node.kind === "minion" ? defaultCommands(fk, target, resolvedPlatform || undefined) : []),
    [fk, target, node.kind, resolvedPlatform],
  )

  return (
    <div className="flex flex-col gap-4 p-4">
      <div className="flex items-start justify-between gap-2 border-b pb-3">
        <div className="min-w-0">
          <div className="flex items-center gap-1.5">
            <Badge variant="secondary" className="font-mono text-[10px] capitalize">
              {node.kind}
            </Badge>
            <span className="truncate font-mono text-xs text-muted-foreground">{node.id}</span>
          </div>
          <h3 className="mt-1 truncate text-sm font-semibold">{recipeNodeTitle(node, allKinds)}</h3>
        </div>
        <Button variant="ghost" size="icon-sm" onClick={onDelete} title="Remove step" className="text-destructive">
          <Trash2Icon className="size-4" />
        </Button>
      </div>

      {/* Custom Label */}
      <div className="flex flex-col gap-1.5">
        <label htmlFor={`node-label-${node.id}`} className="text-xs font-medium">
          Step Label
        </label>
        <Input
          id={`node-label-${node.id}`}
          value={node.label}
          onChange={(e) => onUpdate((n) => ({ ...n, label: e.target.value }))}
          placeholder={
            node.kind === "input"
              ? "e.g. Primary Artifact"
              : `${node.moduleName} · ${target?.label ?? node.target}`
          }
          maxLength={120}
        />
      </div>

      {node.kind === "input" ? (
        <div className="flex flex-col gap-3 rounded-lg border bg-muted/20 p-3">
          <div className="flex items-center justify-between gap-3">
            <div className="flex flex-col">
              <span className="text-xs font-medium">Allow raw uploaded files</span>
              <span className="text-[11px] text-muted-foreground">
                When enabled, operators can pick either an existing build or upload a file on run (when downstream slots
                support raw files).
              </span>
            </div>
            <Switch
              checked={node.allowFiles}
              onCheckedChange={(checked) => onUpdate((n) => ({ ...n, allowFiles: checked }))}
            />
          </div>
        </div>
      ) : (
        <>
          {/* Platform selector */}
          {target && (
            <div className="flex flex-col gap-1.5">
              <label htmlFor={`node-plat-${node.id}`} className="text-xs font-medium">
                Platform
              </label>
              {target.platformFrom ? (
                <div className="rounded-md border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
                  Inherited from slot <span className="font-mono text-foreground">{target.platformFrom}</span>
                  {resolvedPlatform ? ` (${platformLabel(resolvedPlatform)})` : ""}
                </div>
              ) : (
                <Select
                  value={node.platform || target.platforms[0] || ""}
                  onValueChange={(val) => {
                    if (typeof val === "string") onUpdate((n) => ({ ...n, platform: val }))
                  }}
                >
                  <SelectTrigger id={`node-plat-${node.id}`}>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {target.platforms.map((p) => (
                      <SelectItem key={p} value={p} description={p}>
                        {platformLabel(p)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </div>
          )}

          {node.kind === "minion" && (
            <div className="rounded-lg border bg-muted/20 p-2.5 text-xs text-muted-foreground">
              <strong className="text-foreground">Connections:</strong> Always asked on run so this recipe works across
              any operation. When run, this step creates a normal Minion Build record so C2 sessions link normally.
            </div>
          )}

          {/* Minion commands */}
          {node.kind === "minion" && fk && commands.length > 0 && (
            <div className="flex flex-col gap-2 rounded-lg border p-3">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold">Minion Commands</span>
                <BindingToggle
                  asked={node.askCommands}
                  locked={false}
                  onToggle={(ask) => onUpdate((n) => ({ ...n, askCommands: ask }))}
                />
              </div>
              {!node.askCommands && (
                <CommandPicker
                  id={`recipe-cmds-${node.id}`}
                  title="Commands"
                  commands={commands}
                  picked={node.commands ?? cmdDefaults}
                  defaults={cmdDefaults}
                  onChange={(picked) =>
                    onUpdate((n) => ({
                      ...n,
                      commands: pickedCommands(fk, target, picked, resolvedPlatform || undefined),
                    }))
                  }
                  disabled={false}
                />
              )}
            </div>
          )}

          {/* Parameter fields with Fixed / Ask on Run toggles */}
          {fields.length > 0 ? (
            <div className="flex flex-col gap-3">
              <div className="flex items-center justify-between border-b pb-1.5">
                <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Parameters</span>
                <span className="text-[11px] text-muted-foreground">Fixed vs. Ask on Run</span>
              </div>
              {fields.map((f) => {
                const alwaysAsk = isAlwaysAskField(f)
                const asked = isFieldAskedOnRun(node, f)
                if (!asked && !fieldApplies(f, fields, drafts)) return null
                const draft = drafts[f.key] ?? emptyDraft(f, AS_TEXT)
                return (
                  <div key={f.key} className="flex flex-col gap-2 rounded-lg border bg-muted/20 p-3">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <div className="flex items-center gap-1 text-xs font-medium">
                          <span className="truncate">{f.label}</span>
                          {f.required && <span className="text-destructive">*</span>}
                        </div>
                        {f.description && (
                          <p className="mt-0.5 text-[11px] text-muted-foreground">{f.description}</p>
                        )}
                      </div>
                      <BindingToggle
                        asked={asked}
                        locked={alwaysAsk}
                        onToggle={(nextAsk) => toggleAskField(f, nextAsk)}
                      />
                    </div>
                    {!asked && (
                      <FieldControl
                        field={f}
                        id={`recipe-field-${node.id}-${f.key}`}
                        draft={draft}
                        onChange={(d) => handleFieldDraft(f, d)}
                        disabled={false}
                        invalid={false}
                        defaultValue={f.default}
                      />
                    )}
                  </div>
                )
              })}
            </div>
          ) : (
            <p className="text-xs text-muted-foreground">This target declares no additional parameters.</p>
          )}
        </>
      )}
    </div>
  )
}

function BindingToggle({
  asked,
  locked,
  onToggle,
}: {
  asked: boolean
  locked: boolean
  onToggle: (ask: boolean) => void
}) {
  if (locked) {
    return (
      <span
        className="inline-flex shrink-0 items-center gap-1 rounded border bg-muted px-2 py-0.5 text-[10px] font-medium text-muted-foreground"
        title="Operation-bound items are always chosen when the recipe runs"
      >
        <PinIcon className="size-2.5" />
        Always ask
      </span>
    )
  }
  return (
    <button
      type="button"
      onClick={() => onToggle(!asked)}
      className={
        asked
          ? "inline-flex shrink-0 items-center gap-1 rounded border border-primary/40 bg-primary/10 px-2 py-0.5 text-[10px] font-medium text-primary transition-colors hover:bg-primary/15"
          : "inline-flex shrink-0 items-center gap-1 rounded border bg-background px-2 py-0.5 text-[10px] font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
      }
      title={asked ? "Prompted when running the recipe (click to fix in recipe)" : "Saved in recipe (click to ask on run)"}
    >
      {asked ? <PinIcon className="size-2.5" /> : <LockIcon className="size-2.5" />}
      {asked ? "Ask on run" : "Fixed"}
    </button>
  )
}

function EdgeInspector({
  edge,
  nodes,
  allKinds,
  onUpdate,
  onDelete,
}: {
  edge: RecipeEdgeDraft
  nodes: readonly RecipeNodeDraft[]
  allKinds: ReadonlyMap<string, FactoryKind>
  onUpdate: (fn: (e: RecipeEdgeDraft) => RecipeEdgeDraft) => void
  onDelete: () => void
}) {
  const src = nodes.find((n) => n.id === edge.sourceNodeId)
  const dst = nodes.find((n) => n.id === edge.targetNodeId)

  return (
    <div className="flex flex-col gap-4 p-4">
      <div className="flex items-start justify-between gap-2 border-b pb-3">
        <div className="min-w-0">
          <Badge variant="secondary" className="font-mono text-[10px]">
            connection
          </Badge>
          <h3 className="mt-1 text-sm font-semibold">
            {src ? recipeNodeTitle(src, allKinds) : edge.sourceNodeId} →{" "}
            {dst ? recipeNodeTitle(dst, allKinds) : edge.targetNodeId}
          </h3>
          <p className="font-mono text-xs text-muted-foreground">slot: {edge.targetSlot}</p>
        </div>
        <Button variant="ghost" size="icon-sm" onClick={onDelete} title="Disconnect" className="text-destructive">
          <Trash2Icon className="size-4" />
        </Button>
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor={`edge-fn-${edge.id}`} className="text-xs font-medium">
          Filename Override (optional)
        </label>
        <Input
          id={`edge-fn-${edge.id}`}
          value={edge.fileName}
          onChange={(e) => onUpdate((ed) => ({ ...ed, fileName: e.target.value }))}
          placeholder="e.g. updater.exe (leave empty to keep upstream name)"
        />
        <p className="text-[11px] text-muted-foreground">
          Renames the artifact as seen by the downstream bundler without changing any stored upstream build record. Must
          be a plain filename without slashes.
        </p>
      </div>

      <div className="flex items-center justify-between gap-3 rounded-lg border bg-muted/20 p-3">
        <div className="flex flex-col">
          <span className="text-xs font-medium">Ask filename on run</span>
          <span className="text-[11px] text-muted-foreground">
            Prompt the operator for this intermediate filename each time the recipe runs.
          </span>
        </div>
        <Switch
          checked={edge.askFileName}
          onCheckedChange={(checked) => onUpdate((ed) => ({ ...ed, askFileName: checked }))}
        />
      </div>
    </div>
  )
}
