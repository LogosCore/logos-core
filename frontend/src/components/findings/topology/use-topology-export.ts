import { useCallback, useState, type RefObject } from "react"
import { toast } from "sonner"
import { resolveTopologyPalette } from "@/components/findings/topology/canvas-theme"
import {
  exportTopologyPngBlob,
  serializeTopologySvg,
  type TopologyImageFormat,
} from "@/components/findings/topology/export-topology"
import type { TopologyCanvasHandle } from "@/components/findings/topology/topology-canvas"
import type { SceneSpotlight } from "@/components/findings/topology/zone-emphasis"
import { buildExportFilename, triggerDownload } from "@/lib/file-export"
import type { TopologyRelation } from "@/stores/machines"

export type { TopologyImageFormat }

interface UseTopologyExportArgs {
  relation: TopologyRelation
  spotlight: SceneSpotlight | null
  canvasRef: RefObject<TopologyCanvasHandle | null>
}

export function useTopologyExport({
  relation,
  spotlight,
  canvasRef,
}: UseTopologyExportArgs) {
  const [isExporting, setIsExporting] = useState(false)

  const exportImage = useCallback(
    async (format: TopologyImageFormat) => {
      if (isExporting) return
      const handle = canvasRef.current
      const scene = handle?.getScene()
      if (!scene || scene.boxes.length === 0) {
        toast.error("Nothing to export")
        return
      }
      setIsExporting(true)
      try {
        const palette = handle?.getPalette() ?? resolveTopologyPalette(null)
        const iconCache = handle?.getIconCache() ?? new Map()
        const blob =
          format === "png"
            ? await exportTopologyPngBlob({
                scene,
                palette,
                spotlight,
                iconCache,
              })
            : new Blob(
                [
                  serializeTopologySvg({
                    scene,
                    palette,
                    spotlight,
                    iconCache,
                  }),
                ],
                { type: "image/svg+xml;charset=utf-8" },
              )

        const url = URL.createObjectURL(blob)
        try {
          const slug = relation === "identities" ? "users" : "network"
          triggerDownload(url, buildExportFilename("topology", slug, format))
        } finally {
          setTimeout(() => URL.revokeObjectURL(url), 1000)
        }
        toast.success(`Exported topology as ${format.toUpperCase()}`)
      } catch {
        toast.error("Couldn’t export the topology")
      } finally {
        setIsExporting(false)
      }
    },
    [canvasRef, isExporting, relation, spotlight],
  )

  return { exportImage, isExporting }
}
