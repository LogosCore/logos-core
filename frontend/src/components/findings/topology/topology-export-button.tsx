import type { RefObject } from "react"
import { DownloadIcon, ImageIcon, Loader2Icon, ShapesIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import type { TopologyCanvasHandle } from "@/components/findings/topology/topology-canvas"
import { useTopologyExport } from "@/components/findings/topology/use-topology-export"
import type { SceneSpotlight } from "@/components/findings/topology/zone-emphasis"
import type { TopologyRelation } from "@/stores/machines"

interface TopologyExportButtonProps {
  relation: TopologyRelation
  spotlight: SceneSpotlight | null
  canvasRef: RefObject<TopologyCanvasHandle | null>
}

export function TopologyExportButton({
  relation,
  spotlight,
  canvasRef,
}: TopologyExportButtonProps) {
  const { exportImage, isExporting } = useTopologyExport({
    relation,
    spotlight,
    canvasRef,
  })

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="secondary"
            size="sm"
            className="h-7 gap-1.5 border bg-card/90 text-xs shadow-sm backdrop-blur"
            disabled={isExporting}
            title="Export the current map to an image"
          >
            {isExporting ? (
              <Loader2Icon className="size-3.5 animate-spin" />
            ) : (
              <DownloadIcon className="size-3.5" />
            )}
            Export
          </Button>
        }
      />
      <DropdownMenuContent align="end" className="w-44">
        <DropdownMenuGroup>
          <DropdownMenuLabel>Export map as</DropdownMenuLabel>
          <DropdownMenuItem onClick={() => exportImage("png")}>
            <ImageIcon className="size-4" />
            PNG image
          </DropdownMenuItem>
          <DropdownMenuItem onClick={() => exportImage("svg")}>
            <ShapesIcon className="size-4" />
            SVG vector
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
