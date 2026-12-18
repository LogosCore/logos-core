import { Suspense, lazy, useEffect, useState } from "react"
import { Loader2Icon } from "lucide-react"
import { toast } from "sonner"
import { useCreateBuildRecipe, useUpdateBuildRecipe } from "@/graphql/hooks/builds"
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
  onClose,
  onRunGraph,
}: {
  target: RecipeEditorTarget | null
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  canSave: boolean
  canRun: boolean
  onClose: () => void
  onRunGraph: (graph: RecipeGraphSource) => void
}) {
  const createRecipe = useCreateBuildRecipe()
  const updateRecipe = useUpdateBuildRecipe()
  const [saveError, setSaveError] = useState<string | null>(null)
  const saving = createRecipe.isPending || updateRecipe.isPending

  useEffect(() => {
    if (!target) return
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || saving) return
      const tag = (e.target as HTMLElement | null)?.tagName
      if (e.key === "Escape" && tag !== "INPUT" && tag !== "TEXTAREA") {
        setSaveError(null)
        onClose()
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [target, saving, onClose])

  if (!target) return null

  async function handleSave(
    name: string,
    description: string,
    nodes: RecipeNodeDraft[],
    edges: RecipeEdgeDraft[],
  ) {
    if (!target) return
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
      onClose()
    } catch (err) {
      setSaveError(errorMessage(err, "Failed to save recipe"))
    }
  }

  return (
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
          allKinds={allKinds}
          icons={icons}
          canSave={canSave}
          canRun={canRun}
          saving={saving}
          saveError={saveError}
          onSave={handleSave}
          onRunNow={(name, description, nodes, edges) => {
            onRunGraph({
              id: target.id,
              name,
              description,
              nodes,
              edges,
            })
          }}
          onClose={() => {
            setSaveError(null)
            onClose()
          }}
        />
      </Suspense>
    </div>
  )
}
