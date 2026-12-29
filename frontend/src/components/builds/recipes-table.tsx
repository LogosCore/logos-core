import { useState, type ReactNode } from "react"
import {
  CopyIcon,
  CopyPlusIcon,
  DownloadIcon,
  EyeIcon,
  PencilIcon,
  PlayIcon,
  Trash2Icon,
  WorkflowIcon,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import { ContextMenuRow } from "@/components/ui/context-menu-row"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import type { BuildRecipeFieldsFragment } from "@/graphql/gql/graphql"
import { useDeleteBuildRecipe } from "@/graphql/hooks/builds"
import { useAuthStore } from "@/stores/auth"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { FactoryKind } from "./build-values"
import { deliverRecipeJson } from "./recipe-export"
import {
  canModifyRecipe,
  exportSavedRecipeJson,
  inspectRecipeHealth,
  recipeExportFileName,
  summarizeRecipeChain,
} from "./recipe-values"

import { ErrorBanner } from "@/components/ui/error-banner"
const RECIPE_GRID_COLS =
  "grid-cols-[minmax(0,1.4fr)_minmax(0,2fr)_minmax(0,0.7fr)_minmax(0,0.8fr)_minmax(0,1fr)_48px]"

export function RecipesTable({
  recipes,
  allKinds,
  isLoading,
  canRun,
  canCreate,
  onRun,
  onOpen,
  onDuplicate,
  emptyState,
}: {
  recipes: BuildRecipeFieldsFragment[]
  allKinds: ReadonlyMap<string, FactoryKind>
  isLoading: boolean
  canRun: boolean
  canCreate: boolean
  onRun: (recipe: BuildRecipeFieldsFragment) => void
  onOpen: (recipe: BuildRecipeFieldsFragment, readOnly: boolean) => void
  onDuplicate: (recipe: BuildRecipeFieldsFragment) => void
  emptyState: ReactNode
}) {
  const user = useAuthStore((s) => s.user)
  const [deleting, setDeleting] = useState<BuildRecipeFieldsFragment | null>(null)
  const del = useDeleteBuildRecipe()
  const [deleteError, setDeleteError] = useState<string | null>(null)

  async function confirmDelete() {
    if (!deleting) return
    setDeleteError(null)
    try {
      await del.mutateAsync(deleting.id)
      toast.success(`Recipe "${deleting.name}" deleted`)
      setDeleting(null)
    } catch (err) {
      setDeleteError(errorMessage(err, "Failed to delete recipe"))
    }
  }

  return (
    <>
      <VirtualizedDataTable
        items={recipes}
        isLoading={isLoading}
        isFetchingNextPage={false}
        hasNextPage={false}
        fetchNextPage={() => {}}
        gridCols={RECIPE_GRID_COLS}
        entityNoun="recipes"
        header={
          <>
            <div>Recipe</div>
            <div>Pipeline</div>
            <div>Output</div>
            <div>Status</div>
            <div>Updated</div>
            <div />
          </>
        }
        emptyState={emptyState}
        renderRow={(rec) => {
          const summary = summarizeRecipeChain(rec, allKinds)
          const health = inspectRecipeHealth(rec, allKinds)
          const canModify = canModifyRecipe(rec, user)
          const editable = canModify && canCreate
          const healthTitle = health.notes.join(" · ") || undefined

          return (
            <ContextMenuRow
              gridCols={RECIPE_GRID_COLS}
              onOpen={() => onOpen(rec, !editable)}
              menuLabel="Recipe actions"
              menu={
                <>
                  {canRun && (
                    <ContextMenuItem
                      disabled={health.status === "broken"}
                      onClick={() => onRun(rec)}
                    >
                      <PlayIcon className="size-4" />
                      Run recipe…
                    </ContextMenuItem>
                  )}
                  {editable ? (
                    <ContextMenuItem onClick={() => onOpen(rec, false)}>
                      <PencilIcon className="size-4" />
                      Edit
                    </ContextMenuItem>
                  ) : (
                    <ContextMenuItem onClick={() => onOpen(rec, true)}>
                      <EyeIcon className="size-4" />
                      View
                    </ContextMenuItem>
                  )}
                  {canCreate && (
                    <ContextMenuItem onClick={() => onDuplicate(rec)}>
                      <CopyPlusIcon className="size-4" />
                      Duplicate
                    </ContextMenuItem>
                  )}
                  <ContextMenuSeparator />
                  <ContextMenuItem
                    onClick={() =>
                      void deliverRecipeJson(
                        exportSavedRecipeJson(rec, allKinds),
                        recipeExportFileName(rec.name),
                        "copy",
                      )
                    }
                  >
                    <CopyIcon className="size-4" />
                    Copy as JSON
                  </ContextMenuItem>
                  <ContextMenuItem
                    onClick={() =>
                      void deliverRecipeJson(
                        exportSavedRecipeJson(rec, allKinds),
                        recipeExportFileName(rec.name),
                        "download",
                      )
                    }
                  >
                    <DownloadIcon className="size-4" />
                    Download as JSON
                  </ContextMenuItem>
                  {editable && (
                    <>
                      <ContextMenuSeparator />
                      <ContextMenuItem variant="destructive" onClick={() => setDeleting(rec)}>
                        <Trash2Icon className="size-4" />
                        Delete
                      </ContextMenuItem>
                    </>
                  )}
                </>
              }
            >
              {(menuButton) => (
                <>
                  <div className="flex min-w-0 items-center gap-2.5">
                    <div className="flex size-9 shrink-0 items-center justify-center rounded-md border bg-muted/40 text-muted-foreground">
                      <WorkflowIcon className="size-4" />
                    </div>
                    <div className="flex min-w-0 flex-col">
                      <span className="truncate font-medium" title={rec.name}>
                        {rec.name}
                      </span>
                      <span className="truncate text-xs text-muted-foreground" title={rec.description || undefined}>
                        {rec.description || `${summary.stepCount} ${summary.stepCount === 1 ? "step" : "steps"}`}
                      </span>
                    </div>
                  </div>
                  <div className="truncate font-mono text-xs text-muted-foreground" title={summary.chain}>
                    {summary.chain}
                  </div>
                  <div className="flex items-center">
                    {summary.outputFormat ? (
                      <Badge variant="secondary" className="font-mono text-[10px]">
                        {summary.outputFormat}
                      </Badge>
                    ) : (
                      <span className="text-xs text-muted-foreground">—</span>
                    )}
                  </div>
                  <div className="flex items-center" title={healthTitle}>
                    {health.status === "ready" && (
                      <span className="text-sm text-muted-foreground">Ready</span>
                    )}
                    {health.status === "drift" && (
                      <Badge variant="outline" className="border-amber-600/40 text-amber-700 dark:text-amber-400">
                        Schema updated
                      </Badge>
                    )}
                    {health.status === "offline" && (
                      <Badge variant="outline" className="border-amber-600/40 text-amber-700 dark:text-amber-400">
                        Factory offline
                      </Badge>
                    )}
                    {health.status === "broken" && (
                      <Badge variant="destructive">Broken</Badge>
                    )}
                  </div>
                  <div className="truncate text-sm text-muted-foreground">
                    <FormattedDateTimeText date={rec.updatedAt} />
                    {rec.ownerUsername && <span> by {rec.ownerUsername}</span>}
                  </div>
                  <div>{menuButton}</div>
                </>
              )}
            </ContextMenuRow>
          )
        }}
      />

      <Dialog
        open={deleting !== null}
        onOpenChange={(o) => {
          if (!o && !del.isPending) {
            setDeleteError(null)
            setDeleting(null)
          }
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Delete recipe &ldquo;{deleting?.name}&rdquo;?</DialogTitle>
            <DialogDescription>
              Saved recipe templates are shared across operations. Existing builds created from this recipe keep their
              own snapshot and artifact.
            </DialogDescription>
          </DialogHeader>
          {deleteError && <ErrorBanner>{deleteError}</ErrorBanner>}
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleting(null)} disabled={del.isPending}>
              Cancel
            </Button>
            <Button variant="destructive" onClick={confirmDelete} disabled={del.isPending}>
              {del.isPending ? "Deleting..." : "Delete"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
