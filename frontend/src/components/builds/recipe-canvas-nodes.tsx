import { Handle, Position, type Node, type NodeProps } from "@xyflow/react"
import { FileInputIcon, HammerIcon, PackageIcon, PinIcon, PlusIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { ModuleIcon } from "@/components/modules/module-icon"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { cn } from "@/lib/utils"
import { platformLabel, type BundleTargetOption, type TargetInput } from "./build-values"
import type { RecipeNodeKind } from "./recipe-values"

export interface RecipeCanvasNodeData extends Record<string, unknown> {
  kind: RecipeNodeKind
  title: string
  subtitle: string
  icon?: ModuleIconSvgs
  outputFormat: string | null
  platform: string
  askCount: number
  isSink: boolean
  readOnly?: boolean
  slots: {
    slot: TargetInput
    connectedCount: number
  }[]
  nextOptions: BundleTargetOption[]
  onQuickAddNext: (sourceNodeId: string, option: BundleTargetOption) => void
}

export type RecipeFlowNodeType = Node<RecipeCanvasNodeData, "recipeNode">

export function RecipeFlowNode({ id, data, selected }: NodeProps<RecipeFlowNodeType>) {
  const kindBadge =
    data.kind === "minion" ? "minion" : data.kind === "input" ? "input" : data.isSink ? "final bundle" : "bundle"

  return (
    <div
      className={cn(
        "relative w-64 rounded-xl border bg-card text-card-foreground shadow-sm transition-shadow",
        selected ? "border-primary ring-2 shadow-md" : "border-border",
      )}
    >
      {/* Card Header */}
      <div className="flex items-center gap-2.5 border-b px-3 py-2.5">
        <div
          className={cn(
            "flex size-7 shrink-0 items-center justify-center rounded-md border",
            data.kind === "minion"
              ? "border-sky-500/30 bg-sky-500/10 text-sky-600 dark:text-sky-400"
              : data.kind === "input"
                ? "border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400"
                : "border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400",
          )}
        >
          {data.icon ? (
            <ModuleIcon type="factory" icon={data.icon} className="size-4" />
          ) : data.kind === "minion" ? (
            <HammerIcon className="size-4" />
          ) : data.kind === "input" ? (
            <FileInputIcon className="size-4" />
          ) : (
            <PackageIcon className="size-4" />
          )}
        </div>
        <div className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-xs font-semibold leading-tight" title={data.title}>
            {data.title}
          </span>
          <span className="truncate font-mono text-[11px] text-muted-foreground" title={data.subtitle}>
            {data.subtitle}
          </span>
        </div>
        <Badge
          variant={data.isSink ? "default" : "secondary"}
          className="shrink-0 font-mono text-[10px] capitalize"
        >
          {kindBadge}
        </Badge>
      </div>

      {/* Input slots (Bundle nodes) */}
      {data.slots.length > 0 && (
        <div className="flex flex-col divide-y border-b bg-muted/20">
          {data.slots.map(({ slot, connectedCount }) => {
            const formats = slot.accepts?.formats ?? []
            return (
              <div key={slot.key} className="relative flex items-center justify-between gap-2 px-3 py-1.5 text-xs">
                <Handle
                  type="target"
                  position={Position.Left}
                  id={slot.key}
                  style={{ width: 12, height: 12 }}
                />
                <div className="flex min-w-0 items-center gap-1.5">
                  <span className="truncate font-medium">{slot.label || slot.key}</span>
                  {slot.required && <span className="text-destructive">*</span>}
                  {slot.multiple && (
                    <span className="font-mono text-[10px] text-muted-foreground">({connectedCount})</span>
                  )}
                </div>
                <span className="truncate font-mono text-[10px] text-muted-foreground">
                  {formats.length > 0 ? formats.join("|") : "any"}
                </span>
              </div>
            )
          })}
        </div>
      )}

      {/* Footer / Output row */}
      <div className="relative flex items-center justify-between gap-2 px-3 py-2 text-[11px] text-muted-foreground">
        <div className="flex min-w-0 flex-wrap items-center gap-1.5">
          {data.platform && <span>{platformLabel(data.platform)}</span>}
          {data.askCount > 0 && (
            <span className="inline-flex items-center gap-0.5 rounded bg-muted px-1.5 py-0.5 text-[10px] text-foreground">
              <PinIcon className="size-2.5" />
              {data.askCount} ask on run
            </span>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {data.outputFormat && (
            <Badge variant="outline" className="font-mono text-[10px]">
              {data.outputFormat}
            </Badge>
          )}
          {!data.readOnly && data.nextOptions.length > 0 && (
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <button
                    type="button"
                    onClick={(e) => e.stopPropagation()}
                    title="Append compatible bundle step"
                    className="nodrag nopan flex size-5 items-center justify-center rounded-full border bg-background text-foreground shadow-xs transition-colors hover:bg-accent"
                  >
                    <PlusIcon className="size-3" />
                  </button>
                }
              />
              <DropdownMenuContent
                align="start"
                className="max-h-64 w-max min-w-56 max-w-80 overflow-y-auto"
              >
                {data.nextOptions.map((opt) => (
                  <DropdownMenuItem
                    key={`${opt.factory.name}:${opt.target.id}:${opt.slot.key}`}
                    onClick={(e) => {
                      e.stopPropagation()
                      data.onQuickAddNext(id, opt)
                    }}
                  >
                    <ModuleIcon type="factory" icon={opt.factory.icon} className="size-4 shrink-0" />
                    <span className="truncate">
                      <span className="font-mono">{opt.factory.name}</span> · {opt.target.label}
                    </span>
                    <span className="ml-auto shrink-0 pl-3 font-mono text-xs text-muted-foreground">{opt.target.format}</span>
                  </DropdownMenuItem>
                ))}
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
        <Handle
          type="source"
          position={Position.Right}
          id="out"
          style={{ width: 12, height: 12 }}
        />
      </div>
    </div>
  )
}
