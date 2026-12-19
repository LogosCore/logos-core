import { Suspense, lazy, useEffect, useRef, useState } from "react"
import { useBlocker } from "react-router"
import { Loader2Icon } from "lucide-react"
import { toast } from "sonner"
import { DiscardChangesDialog } from "@/components/ui/record-modal"
import { useCreateBuildRecipe, useUpdateBuildRecipe } from "@/graphql/hooks/builds"
import { problemsFromError } from "@/components/endpoints/endpoint-values"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import type { FactoryKind } from "./build-values"
import {
  toBuildRecipeInput,
  type RecipeEdgeDraft,
  type RecipeGraphSource,
  type RecipeNodeDraft,
} from "./recipe-values"

const LazyRecipeEditorCanvas = lazy(() => import("./recipe-editor-canvas"))

export interface RecipeEditorTarget {
  /** Existing recipe ID when editing; null when creating, duplicating, or importing. */
  id: string | null
  /** Monotonic key so repeated new/import opens always remount a fresh canvas. */
  openKey?: number
  /** True when viewing a recipe the user cannot modify (non-owner or viewer role). */
  readOnly?: boolean
  name: string
  description: string
  nodes: RecipeNodeDraft[]
  edges: RecipeEdgeDraft[]
  /** Optional import notices (schema version drift, omitted unknown settings). */
  notes?: string[]
}

export function RecipeEditorDialog({
  target,
  allKinds,
  icons,
  canSave,
  canRun,
  canDuplicate,
  onClose,
  onDuplicate,
  onRunGraph,
}: {
  target: RecipeEditorTarget | null
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  canSave: boolean
  canRun: boolean
  canDuplicate?: boolean
  onClose: () => void
  onDuplicate?: (
    name: string,
    description: string,
    nodes: RecipeNodeDraft[],
    edges: RecipeEdgeDraft[],
  ) => void
  onRunGraph: (graph: RecipeGraphSource) => void
}) {
  const createRecipe = useCreateBuildRecipe()
  const updateRecipe = useUpdateBuildRecipe()
  const [saveError, setSaveError] = useState<string | null>(null)
  const [dirty, setDirty] = useState(false)
  const [confirmClose, setConfirmClose] = useState(false)
  const passRef = useRef(false)
  const saving = createRecipe.isPending || updateRecipe.isPending
  const readOnly = Boolean(target?.readOnly)
  const guarded = Boolean(target) && !readOnly && canSave && dirty

  const blocker = useBlocker(({ currentLocation, nextLocation }) => {
    const passing = passRef.current
    passRef.current = false
    return (
      guarded &&
      !passing &&
      (currentLocation.pathname !== nextLocation.pathname || currentLocation.search !== nextLocation.search)
    )
  })

  useEffect(() => {
    if (!guarded) return
    const ask = (e: BeforeUnloadEvent) => {
      e.preventDefault()
      e.returnValue = ""
    }
    window.addEventListener("beforeunload", ask)
    return () => window.removeEventListener("beforeunload", ask)
  }, [guarded])

  if (!target) return null

  function closeImmediately() {
    passRef.current = true
    setDirty(false)
    setConfirmClose(false)
    setSaveError(null)
    onClose()
  }

  function requestClose() {
    if (saving) return
    if (guarded) {
      setConfirmClose(true)
      return
    }
    closeImmediately()
  }

  async function handleSave(
    name: string,
    description: string,
    nodes: RecipeNodeDraft[],
    edges: RecipeEdgeDraft[],
  ) {
    if (!target || readOnly) return
    setSaveError(null)
    const input = toBuildRecipeInput(name, description, nodes, edges, allKinds)
    try {
      if (target.id) {
        await updateRecipe.mutateAsync({ id: target.id, input })
        toast.success(`Recipe "${input.name}" updated`)
      } else {
        await createRecipe.mutateAsync({ input })
        toast.success(`Recipe "${input.name}" saved`)
      }
      closeImmediately()
    } catch (err) {
      const probs = problemsFromError(err)
      const details = Object.entries(probs)
        .map(([k, msg]) => (k ? `${k}: ${msg}` : msg))
        .join(" · ")
      setSaveError(details || errorMessage(err, "Failed to save recipe"))
    }
  }

  return (
    <>
      <div className="relative flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card">
        <Suspense
          fallback={
            <div className="flex flex-1 items-center justify-center gap-2 text-sm text-muted-foreground">
              <Loader2Icon className="size-4 animate-spin" />
              Loading recipe canvas…
            </div>
          }
        >
          <LazyRecipeEditorCanvas
            key={target.openKey ?? target.id ?? `new-${target.name}`}
            initialId={target.id}
            initialName={target.name}
            initialDescription={target.description}
            initialNodes={target.nodes}
            initialEdges={target.edges}
            initialNotes={target.notes}
            readOnly={readOnly}
            allKinds={allKinds}
            icons={icons}
            canSave={!readOnly && canSave}
            canRun={canRun}
            canDuplicate={canDuplicate}
            saving={saving}
            saveError={saveError}
            onDirtyChange={setDirty}
            onSave={handleSave}
            onDuplicate={
              onDuplicate
                ? (name, description, nodes, edges) => {
                    passRef.current = true
                    setDirty(false)
                    setSaveError(null)
                    onDuplicate(name, description, nodes, edges)
                  }
                : undefined
            }
            onRunNow={(name, description, nodes, edges) => {
              onRunGraph({
                id: target.id,
                name,
                description,
                nodes,
                edges,
              })
            }}
            onClose={requestClose}
          />
        </Suspense>
      </div>

      <DiscardChangesDialog
        open={confirmClose || blocker.state === "blocked"}
        onKeep={() => {
          setConfirmClose(false)
          if (blocker.state === "blocked") blocker.reset()
        }}
        onDiscard={() => {
          if (blocker.state === "blocked") {
            setConfirmClose(false)
            setDirty(false)
            blocker.proceed()
          } else {
            closeImmediately()
          }
        }}
      />
    </>
  )
}
