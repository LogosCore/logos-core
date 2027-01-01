import { useEffect, useMemo, useRef } from "react"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { DocumentIcon } from "@/components/wiki/document-icon"
import {
  customIconKey,
  type CustomIconCache,
  type CustomIconEntry,
} from "@/components/findings/topology/canvas-icons"

export function CustomIconHarvester({
  machines,
  defaultColor,
  cache,
  onReady,
}: {
  machines: ReadonlyArray<MachineFieldsFragment>
  defaultColor: string
  cache: CustomIconCache
  onReady: () => void
}) {
  const hostRef = useRef<HTMLDivElement>(null)

  const specs = useMemo(() => {
    const map = new Map<string, { key: string; icon: string; color: string }>()
    for (const m of machines) {
      const icon = m.icon ?? ""
      if (!icon) continue
      const color = m.color || defaultColor
      const key = customIconKey(icon, color)
      if (!map.has(key)) map.set(key, { key, icon, color })
    }
    return [...map.values()]
  }, [machines, defaultColor])

  useEffect(() => {
    const root = hostRef.current
    if (!root || specs.length === 0) return

    const harvest = () => {
      let added = false
      for (const slot of root.querySelectorAll<HTMLElement>("[data-icon-key]")) {
        const key = slot.dataset.iconKey
        if (!key || cache.has(key)) continue
        const svg = slot.querySelector("svg")
        if (!svg) continue

        const clone = svg.cloneNode(true) as SVGSVGElement
        const color = slot.dataset.iconColor || defaultColor
        clone.setAttribute("xmlns", "http://www.w3.org/2000/svg")
        clone.setAttribute("width", "56")
        clone.setAttribute("height", "56")
        clone.style.color = color
        const raw = new XMLSerializer()
          .serializeToString(clone)
          .replaceAll("currentColor", color)
        const img = new Image()
        const entry: CustomIconEntry = {
          img,
          svgInner: clone.innerHTML.replaceAll("currentColor", color),
          viewBox: clone.getAttribute("viewBox") || "0 0 24 24",
        }
        cache.set(key, entry)
        added = true
        img.onload = () => onReady()
        img.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(raw)}`
      }
      if (added) onReady()
    }

    harvest()
    const observer = new MutationObserver(harvest)
    observer.observe(root, { childList: true, subtree: true })
    return () => observer.disconnect()
  }, [specs, defaultColor, cache, onReady])

  if (specs.length === 0) return null

  return (
    <div
      ref={hostRef}
      aria-hidden
      style={{
        position: "absolute",
        width: 0,
        height: 0,
        overflow: "hidden",
        pointerEvents: "none",
        opacity: 0,
      }}
    >
      {specs.map((s) => (
        <span
          key={s.key}
          data-icon-key={s.key}
          data-icon-color={s.color}
        >
          <DocumentIcon icon={s.icon} color={s.color} size={24} />
        </span>
      ))}
    </div>
  )
}
