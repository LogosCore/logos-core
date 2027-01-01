import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from "react"
import {
  Maximize2Icon,
  MinusIcon,
  PlusIcon,
  RotateCcwIcon,
} from "lucide-react"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { Button } from "@/components/ui/button"
import type { CustomIconCache } from "@/components/findings/topology/canvas-icons"
import {
  resolveTopologyPalette,
  type TopologyPalette,
} from "@/components/findings/topology/canvas-theme"
import { CustomIconHarvester } from "@/components/findings/topology/custom-icon-harvester"
import type { SceneSpotlight } from "@/components/findings/topology/zone-emphasis"
import {
  computeSceneBounds,
  hitTestZoneScene,
  type CanvasHit,
  type WorldBounds,
} from "@/components/findings/topology/zone-hit-test"
import {
  renderZoneScene,
  type Camera,
} from "@/components/findings/topology/zone-renderer"
import {
  buildZoneSceneLayout,
  type ZoneSceneLayout,
} from "@/lib/topology/zone-layout"
import type { NetworkTopology } from "@/lib/topology/zone-model"

export interface TopologyCanvasHandle {
  fitAll: (animate?: boolean) => void
  fitTargetIds: (ids: ReadonlyArray<string>, animate?: boolean) => void
  flyToItem: (id: string, minZoom?: number) => void
  zoomIn: () => void
  zoomOut: () => void
  getScene: () => ZoneSceneLayout
  getIconCache: () => CustomIconCache
  getPalette: () => TopologyPalette
}

interface TopologyCanvasProps {
  machines: ReadonlyArray<MachineFieldsFragment>
  topology: NetworkTopology
  spotlight: SceneSpotlight | null
  onHitClick: (hit: CanvasHit) => void
  onPaneClick: () => void
  onHitContextMenu: (at: { x: number; y: number }, hit: CanvasHit) => boolean
}

const MIN_ZOOM = 0.08
const MAX_ZOOM = 2.4
const FIT_MAX_ZOOM = 1.35
const FIT_PADDING_FRAC = 0.12
const FOCUS_PADDING_FRAC = 0.24
const TWEEN_MS = 400
const DRAG_THRESHOLD_PX = 4

interface CameraTween {
  from: Camera
  to: Camera
  startMs: number
  durationMs: number
}

function clamp(v: number, lo: number, hi: number): number {
  return Math.max(lo, Math.min(hi, v))
}

function easeOutCubic(t: number): number {
  const u = 1 - t
  return 1 - u * u * u
}

function cameraForBounds(
  bounds: WorldBounds,
  viewW: number,
  viewH: number,
  paddingFrac: number,
  maxZoom: number,
): Camera {
  const bw = Math.max(bounds.maxX - bounds.minX, 80)
  const bh = Math.max(bounds.maxY - bounds.minY, 80)
  const availW = Math.max(viewW * (1 - paddingFrac * 2), 64)
  const availH = Math.max(viewH * (1 - paddingFrac * 2), 64)
  const zoom = clamp(Math.min(availW / bw, availH / bh), MIN_ZOOM, maxZoom)
  const cx = (bounds.minX + bounds.maxX) / 2
  const cy = (bounds.minY + bounds.maxY) / 2
  return {
    x: viewW / 2 - cx * zoom,
    y: viewH / 2 - cy * zoom,
    zoom,
  }
}

function hitIdOf(hit: CanvasHit | null): string | null {
  if (!hit) return null
  switch (hit.kind) {
    case "resident":
      return hit.chip.hostId
    case "box":
      return hit.box.id
    case "arc":
      return hit.arc.id
    case "edge":
      return hit.edge.id
  }
}

function tooltipOf(hit: CanvasHit | null, activeUserLower?: string | null): string {
  if (!hit) return ""
  switch (hit.kind) {
    case "resident": {
      const m = hit.chip.resident.machine
      return `${m.hostname} (${hit.chip.resident.ip})`
    }
    case "box": {
      const b = hit.box
      if (b.kind === "zone") return `${b.zone!.cidr} — ${b.zone!.totalHostCount} machines`
      if (b.kind === "pivot") return `${b.pivot!.machine.hostname} — Pivot / Bridge`
      if (b.kind === "unknown-gateway") return `Unknown gateway ${b.frontier!.value}`
      if (b.kind === "unexplored-subnet") return `Unexplored subnet ${b.frontier!.value}`
      return `External login origin ${b.origin?.label ?? ""}`
    }
    case "arc": {
      const users = activeUserLower
        ? hit.arc.arc.users.filter((u) => u.user.toLowerCase() === activeUserLower)
        : hit.arc.arc.users
      const shown = users.length > 0 ? users : hit.arc.arc.users
      return shown.map((u) => `${u.user} (×${u.count})`).join(", ")
    }
    case "edge":
      return hit.edge.edge.details.join("\n") || (hit.edge.edge.label ?? "")
  }
}

function visibleOriginIdsOf(sp: SceneSpotlight | null): Set<string> {
  if (!sp?.forceShowArcs) return new Set()
  return new Set([...sp.litItemIds].filter((id) => id.startsWith("orig:")))
}

function extKeyOf(sp: SceneSpotlight | null): string {
  if (!sp?.forceShowArcs) return ""
  return [...sp.litItemIds]
    .filter((id) => id.startsWith("orig:"))
    .sort()
    .join("|")
}

export const TopologyCanvas = forwardRef<
  TopologyCanvasHandle,
  TopologyCanvasProps
>(function TopologyCanvas(
  {
    machines,
    topology,
    spotlight,
    onHitClick,
    onPaneClick,
    onHitContextMenu,
  },
  ref,
) {
  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const iconCacheRef = useRef<CustomIconCache>(new Map())
  const [hasCustomDrag, setHasCustomDrag] = useState(false)

  const [palette, setPalette] = useState<TopologyPalette>(() =>
    resolveTopologyPalette(null),
  )
  const paletteRef = useRef<TopologyPalette>(palette)
  useEffect(() => {
    paletteRef.current = palette
  }, [palette])

  const dragOffsetsRef = useRef<Map<string, { dx: number; dy: number }>>(
    new Map(),
  )
  const topologyRef = useRef(topology)
  const spotlightRef = useRef(spotlight)

  const sceneRef = useRef<ZoneSceneLayout>(
    buildZoneSceneLayout(topology, {
      showExternalOrigins: Boolean(spotlight?.forceShowArcs),
      visibleExternalOriginIds: visibleOriginIdsOf(spotlight),
    }),
  )

  const sizeRef = useRef({ width: 0, height: 0, dpr: 1 })
  const cameraRef = useRef<Camera>({ x: 0, y: 0, zoom: 1 })
  const tweenRef = useRef<CameraTween | null>(null)
  const hasInitialFitRef = useRef(false)

  const hoveredIdRef = useRef<string | null>(null)
  const draggedBoxIdRef = useRef<string | null>(null)
  const dashOffsetRef = useRef(0)
  const lastFrameMsRef = useRef(0)

  const isVisibleRef = useRef(true)
  const reducedMotionRef = useRef(false)
  const rafIdRef = useRef<number | null>(null)
  const needsDrawRef = useRef(true)

  const callbacksRef = useRef({
    onHitClick,
    onPaneClick,
    onHitContextMenu,
  })
  useEffect(() => {
    callbacksRef.current = { onHitClick, onPaneClick, onHitContextMenu }
  }, [onHitClick, onPaneClick, onHitContextMenu])

  const hasAnimatedPaths = useCallback((): boolean => {
    if (reducedMotionRef.current) return false
    const sp = spotlightRef.current
    const hov = hoveredIdRef.current
    if (!sp && !hov) return false
    if (sp && (sp.litArcIds.size > 0 || sp.litEdgeIds.size > 0)) return true
    if (hov && (hov.startsWith("arc:") || hov.startsWith("l3:") || hov.startsWith("ug:") || hov.startsWith("un:"))) {
      return true
    }
    return false
  }, [])

  const scheduleFrameRef = useRef<() => void>(() => {})

  useEffect(() => {
    const step = (nowMs: number) => {
      rafIdRef.current = null
      if (!isVisibleRef.current || document.hidden) return

      const dt =
        lastFrameMsRef.current > 0
          ? Math.min(50, nowMs - lastFrameMsRef.current)
          : 16.67
      lastFrameMsRef.current = nowMs

      let keepAlive = false

      const tween = tweenRef.current
      if (tween) {
        const elapsed = nowMs - tween.startMs
        const t =
          tween.durationMs <= 0 ? 1 : clamp(elapsed / tween.durationMs, 0, 1)
        const k = easeOutCubic(t)
        cameraRef.current = {
          x: tween.from.x + (tween.to.x - tween.from.x) * k,
          y: tween.from.y + (tween.to.y - tween.from.y) * k,
          zoom: tween.from.zoom + (tween.to.zoom - tween.from.zoom) * k,
        }
        needsDrawRef.current = true
        if (t >= 1) tweenRef.current = null
        else keepAlive = true
      }

      if (hasAnimatedPaths()) {
        dashOffsetRef.current = (dashOffsetRef.current - dt * 0.018) % 14
        needsDrawRef.current = true
        keepAlive = true
      }

      if (needsDrawRef.current) {
        needsDrawRef.current = false
        const canvas = canvasRef.current
        const { width, height, dpr } = sizeRef.current
        if (canvas && width > 0 && height > 0) {
          const ctx = canvas.getContext("2d")
          if (ctx) {
            renderZoneScene({
              ctx,
              width,
              height,
              dpr,
              camera: cameraRef.current,
              scene: sceneRef.current,
              palette: paletteRef.current,
              spotlight: spotlightRef.current,
              hoveredId: hoveredIdRef.current,
              draggedBoxId: draggedBoxIdRef.current,
              dashOffset: dashOffsetRef.current,
              iconCache: iconCacheRef.current,
            })
          }
        }
      }

      if (keepAlive) {
        rafIdRef.current = requestAnimationFrame(step)
      } else {
        lastFrameMsRef.current = 0
      }
    }

    scheduleFrameRef.current = () => {
      needsDrawRef.current = true
      if (
        rafIdRef.current === null &&
        isVisibleRef.current &&
        !document.hidden
      ) {
        rafIdRef.current = requestAnimationFrame(step)
      }
    }

    return () => {
      if (rafIdRef.current !== null) {
        cancelAnimationFrame(rafIdRef.current)
        rafIdRef.current = null
      }
    }
  }, [hasAnimatedPaths])

  const requestDraw = useCallback(() => {
    scheduleFrameRef.current()
  }, [])

  const rebuildScene = useCallback(() => {
    sceneRef.current = buildZoneSceneLayout(topologyRef.current, {
      showExternalOrigins: Boolean(spotlightRef.current?.forceShowArcs),
      visibleExternalOriginIds: visibleOriginIdsOf(spotlightRef.current),
      dragOffsets: dragOffsetsRef.current,
    })
  }, [])

  const moveToCamera = useCallback(
    (target: Camera, animate: boolean) => {
      if (!animate || reducedMotionRef.current) {
        tweenRef.current = null
        cameraRef.current = target
        requestDraw()
        return
      }
      tweenRef.current = {
        from: { ...cameraRef.current },
        to: target,
        startMs: performance.now(),
        durationMs: TWEEN_MS,
      }
      requestDraw()
    },
    [requestDraw],
  )

  const fitAll = useCallback(
    (animate = true) => {
      const { width, height } = sizeRef.current
      if (width <= 0 || height <= 0) return
      const bounds = computeSceneBounds(sceneRef.current)
      if (!bounds) return
      moveToCamera(
        cameraForBounds(bounds, width, height, FIT_PADDING_FRAC, FIT_MAX_ZOOM),
        animate,
      )
    },
    [moveToCamera],
  )

  const fitTargetIds = useCallback(
    (ids: ReadonlyArray<string>, animate = true) => {
      const { width, height } = sizeRef.current
      if (width <= 0 || height <= 0 || ids.length === 0) return
      const bounds = computeSceneBounds(sceneRef.current, ids)
      if (!bounds) return
      moveToCamera(
        cameraForBounds(
          bounds,
          width,
          height,
          FOCUS_PADDING_FRAC,
          MAX_ZOOM,
        ),
        animate,
      )
    },
    [moveToCamera],
  )

  const flyToItem = useCallback(
    (id: string, minZoom = 0.9) => {
      const { width, height } = sizeRef.current
      if (width <= 0 || height <= 0) return
      const chip = sceneRef.current.chipByHostId.get(id)
      const box = chip ? null : sceneRef.current.boxById.get(id)
      const target = chip ?? box
      if (!target) return
      const zoom = clamp(
        Math.max(cameraRef.current.zoom, minZoom),
        MIN_ZOOM,
        MAX_ZOOM,
      )
      moveToCamera(
        {
          x: width / 2 - target.x * zoom,
          y: height / 2 - target.y * zoom,
          zoom,
        },
        true,
      )
    },
    [moveToCamera],
  )

  const zoomBy = useCallback(
    (factor: number) => {
      const { width, height } = sizeRef.current
      if (width <= 0 || height <= 0) return
      const cur = cameraRef.current
      const cx = width / 2
      const cy = height / 2
      const nextZoom = clamp(cur.zoom * factor, MIN_ZOOM, MAX_ZOOM)
      const ratio = nextZoom / cur.zoom
      moveToCamera(
        {
          x: cx - (cx - cur.x) * ratio,
          y: cy - (cy - cur.y) * ratio,
          zoom: nextZoom,
        },
        true,
      )
    },
    [moveToCamera],
  )

  const resetLayout = useCallback(() => {
    dragOffsetsRef.current.clear()
    setHasCustomDrag(false)
    rebuildScene()
    fitAll(true)
  }, [fitAll, rebuildScene])

  useImperativeHandle(
    ref,
    () => ({
      fitAll,
      fitTargetIds,
      flyToItem,
      zoomIn: () => zoomBy(1.32),
      zoomOut: () => zoomBy(1 / 1.32),
      getScene: () => sceneRef.current,
      getIconCache: () => iconCacheRef.current,
      getPalette: () => paletteRef.current,
    }),
    [fitAll, fitTargetIds, flyToItem, zoomBy],
  )

  // Rebuild deterministic scene whenever topology data changes.
  useEffect(() => {
    const first = !hasInitialFitRef.current
    const prevBoxCount = sceneRef.current.boxes.length
    topologyRef.current = topology
    dragOffsetsRef.current.clear()
    setHasCustomDrag(false)
    rebuildScene()
    if (sizeRef.current.width > 0 && sizeRef.current.height > 0) {
      hasInitialFitRef.current = true
      fitAll(!first && prevBoxCount > 0)
    } else {
      requestDraw()
    }
  }, [topology, fitAll, rebuildScene, requestDraw])

  // Rebuild external-origins row whenever the visible set of `orig:*` boxes changes.
  useEffect(() => {
    const prevKey = extKeyOf(spotlightRef.current)
    spotlightRef.current = spotlight
    const nextKey = extKeyOf(spotlight)
    if (prevKey !== nextKey) {
      rebuildScene()
    }
    requestDraw()
  }, [spotlight, rebuildScene, requestDraw])

  // Resize & HiDPI observer
  useEffect(() => {
    const container = containerRef.current
    const canvas = canvasRef.current
    if (!container || !canvas) return

    const updateSize = () => {
      const rect = container.getBoundingClientRect()
      const width = Math.max(0, Math.floor(rect.width))
      const height = Math.max(0, Math.floor(rect.height))
      const dpr = Math.min(window.devicePixelRatio || 1, 2.5)
      const targetW = Math.max(1, Math.round(width * dpr))
      const targetH = Math.max(1, Math.round(height * dpr))
      if (canvas.width !== targetW || canvas.height !== targetH) {
        canvas.width = targetW
        canvas.height = targetH
      }
      sizeRef.current = { width, height, dpr }
      if (
        !hasInitialFitRef.current &&
        width > 0 &&
        height > 0 &&
        sceneRef.current.boxes.length > 0
      ) {
        hasInitialFitRef.current = true
        fitAll(false)
      } else {
        requestDraw()
      }
    }

    updateSize()
    const ro = new ResizeObserver(updateSize)
    ro.observe(container)
    return () => ro.disconnect()
  }, [fitAll, requestDraw])

  // Theme, reduced-motion, and visibility observers
  useEffect(() => {
    const container = containerRef.current
    const refreshPalette = () => {
      const next = resolveTopologyPalette(container)
      paletteRef.current = next
      setPalette(next)
      iconCacheRef.current.clear()
      requestDraw()
    }
    refreshPalette()

    const themeObs = new MutationObserver(refreshPalette)
    themeObs.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["class", "style"],
    })

    const mq = window.matchMedia("(prefers-reduced-motion: reduce)")
    reducedMotionRef.current = mq.matches
    const onMotion = () => {
      reducedMotionRef.current = mq.matches
      requestDraw()
    }
    mq.addEventListener("change", onMotion)

    const onVisibility = () => {
      if (!document.hidden) requestDraw()
    }
    document.addEventListener("visibilitychange", onVisibility)

    let io: IntersectionObserver | null = null
    if (container && "IntersectionObserver" in window) {
      io = new IntersectionObserver((entries) => {
        const entry = entries[0]
        if (!entry) return
        isVisibleRef.current = entry.isIntersecting
        if (entry.isIntersecting) requestDraw()
      })
      io.observe(container)
    }

    return () => {
      themeObs.disconnect()
      mq.removeEventListener("change", onMotion)
      document.removeEventListener("visibilitychange", onVisibility)
      io?.disconnect()
    }
  }, [requestDraw])

  // Cursor-centered smooth wheel/pinch zoom
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const onWheel = (e: WheelEvent) => {
      e.preventDefault()
      const rect = canvas.getBoundingClientRect()
      const sx = e.clientX - rect.left
      const sy = e.clientY - rect.top
      tweenRef.current = null
      const cur = cameraRef.current
      const speed = e.ctrlKey ? 0.0085 : 0.0016
      const delta =
        e.deltaMode === 1
          ? e.deltaY * 18
          : e.deltaMode === 2
            ? e.deltaY * 120
            : e.deltaY
      const factor = Math.exp(-clamp(delta, -240, 240) * speed)
      const nextZoom = clamp(cur.zoom * factor, MIN_ZOOM, MAX_ZOOM)
      const ratio = nextZoom / cur.zoom
      cameraRef.current = {
        x: sx - (sx - cur.x) * ratio,
        y: sy - (sy - cur.y) * ratio,
        zoom: nextZoom,
      }
      requestDraw()
    }
    canvas.addEventListener("wheel", onWheel, { passive: false })
    return () => canvas.removeEventListener("wheel", onWheel)
  }, [requestDraw])

  const dragStateRef = useRef<{
    pointerId: number
    button: number
    startSx: number
    startSy: number
    lastSx: number
    lastSy: number
    moved: boolean
    downHit: CanvasHit | null
    dragBoxId: string | null
  } | null>(null)

  const screenToWorld = (sx: number, sy: number) => ({
    wx: (sx - cameraRef.current.x) / cameraRef.current.zoom,
    wy: (sy - cameraRef.current.y) / cameraRef.current.zoom,
  })

  const onPointerDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (e.button !== 0 && e.button !== 1) return
    const canvas = canvasRef.current
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    const sx = e.clientX - rect.left
    const sy = e.clientY - rect.top
    const { wx, wy } = screenToWorld(sx, sy)
    const arcsVisible = Boolean(spotlightRef.current?.forceShowArcs)
    const visibleArcIds = arcsVisible ? spotlightRef.current!.litArcIds : null
    const hit =
      e.button === 0
        ? hitTestZoneScene(
            sceneRef.current,
            wx,
            wy,
            8 / Math.max(cameraRef.current.zoom, 0.1),
            arcsVisible,
            visibleArcIds,
          )
        : null

    // Dragging a Zone header/frame, Pivot card, Frontier card, or Origin card
    // repositions that macro box smoothly (while clicking a Resident Chip inside
    // a Zone selects the host, and dragging from a Resident Chip pans or drags
    // its parent Zone!).
    const dragBoxId =
      hit?.kind === "box"
        ? hit.box.id
        : hit?.kind === "resident"
          ? hit.zoneBox.id
          : null

    canvas.setPointerCapture(e.pointerId)
    dragStateRef.current = {
      pointerId: e.pointerId,
      button: e.button,
      startSx: sx,
      startSy: sy,
      lastSx: sx,
      lastSy: sy,
      moved: false,
      downHit: hit,
      dragBoxId,
    }
  }

  const onPointerMove = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const canvas = canvasRef.current
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    const sx = e.clientX - rect.left
    const sy = e.clientY - rect.top

    const drag = dragStateRef.current
    if (drag && drag.pointerId === e.pointerId) {
      if (!drag.moved) {
        if (
          Math.hypot(sx - drag.startSx, sy - drag.startSy) < DRAG_THRESHOLD_PX
        ) {
          return
        }
        drag.moved = true
        tweenRef.current = null
        if (drag.dragBoxId) {
          draggedBoxIdRef.current = drag.dragBoxId
          setHasCustomDrag(true)
        }
        canvas.style.cursor = "grabbing"
        canvas.title = ""
      }

      const dx = sx - drag.lastSx
      const dy = sy - drag.lastSy
      if (drag.dragBoxId) {
        const zoom = cameraRef.current.zoom
        const prev = dragOffsetsRef.current.get(drag.dragBoxId) ?? {
          dx: 0,
          dy: 0,
        }
        dragOffsetsRef.current.set(drag.dragBoxId, {
          dx: prev.dx + dx / zoom,
          dy: prev.dy + dy / zoom,
        })
        rebuildScene()
        requestDraw()
      } else {
        cameraRef.current = {
          ...cameraRef.current,
          x: cameraRef.current.x + dx,
          y: cameraRef.current.y + dy,
        }
        requestDraw()
      }
      drag.lastSx = sx
      drag.lastSy = sy
      return
    }

    const { wx, wy } = screenToWorld(sx, sy)
    const arcsVisible = Boolean(spotlightRef.current?.forceShowArcs)
    const visibleArcIds = arcsVisible ? spotlightRef.current!.litArcIds : null
    const hit = hitTestZoneScene(
      sceneRef.current,
      wx,
      wy,
      8 / Math.max(cameraRef.current.zoom, 0.1),
      arcsVisible,
      visibleArcIds,
    )
    const nextId = hitIdOf(hit)
    if (nextId !== hoveredIdRef.current) {
      hoveredIdRef.current = nextId
      canvas.style.cursor = hit ? "pointer" : "grab"
      canvas.title = tooltipOf(hit, spotlightRef.current?.activeUserLower)
      requestDraw()
    }
  }

  const finishPointer = (
    e: React.PointerEvent<HTMLCanvasElement>,
    cancelled: boolean,
  ) => {
    const drag = dragStateRef.current
    if (!drag || drag.pointerId !== e.pointerId) return
    dragStateRef.current = null

    if (draggedBoxIdRef.current !== null) {
      draggedBoxIdRef.current = null
      requestDraw()
    }

    if (!cancelled && !drag.moved && drag.button === 0) {
      if (drag.downHit) callbacksRef.current.onHitClick(drag.downHit)
      else callbacksRef.current.onPaneClick()
    }

    const canvas = canvasRef.current
    if (canvas) {
      canvas.style.cursor = hoveredIdRef.current ? "pointer" : "grab"
    }
  }

  const onPointerLeave = () => {
    if (dragStateRef.current) return
    if (hoveredIdRef.current !== null) {
      hoveredIdRef.current = null
      requestDraw()
    }
  }

  const onContextMenu = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const canvas = canvasRef.current
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    const { wx, wy } = screenToWorld(
      e.clientX - rect.left,
      e.clientY - rect.top,
    )
    const arcsVisible = Boolean(spotlightRef.current?.forceShowArcs)
    const visibleArcIds = arcsVisible ? spotlightRef.current!.litArcIds : null
    const hit = hitTestZoneScene(
      sceneRef.current,
      wx,
      wy,
      8 / Math.max(cameraRef.current.zoom, 0.1),
      arcsVisible,
      visibleArcIds,
    )
    if (!hit) return
    if (
      callbacksRef.current.onHitContextMenu(
        { x: e.clientX, y: e.clientY },
        hit,
      )
    ) {
      e.preventDefault()
    }
  }

  const onKeyDown = (e: React.KeyboardEvent<HTMLCanvasElement>) => {
    const step = 48
    if (e.key === "=" || e.key === "+") {
      e.preventDefault()
      zoomBy(1.25)
    } else if (e.key === "-") {
      e.preventDefault()
      zoomBy(1 / 1.25)
    } else if (e.key === "0") {
      e.preventDefault()
      fitAll(true)
    } else if (e.key === "ArrowLeft") {
      e.preventDefault()
      cameraRef.current = { ...cameraRef.current, x: cameraRef.current.x + step }
      requestDraw()
    } else if (e.key === "ArrowRight") {
      e.preventDefault()
      cameraRef.current = { ...cameraRef.current, x: cameraRef.current.x - step }
      requestDraw()
    } else if (e.key === "ArrowUp") {
      e.preventDefault()
      cameraRef.current = { ...cameraRef.current, y: cameraRef.current.y + step }
      requestDraw()
    } else if (e.key === "ArrowDown") {
      e.preventDefault()
      cameraRef.current = { ...cameraRef.current, y: cameraRef.current.y - step }
      requestDraw()
    }
  }

  return (
    <div
      ref={containerRef}
      className="relative h-full w-full select-none bg-muted/20"
    >
      <canvas
        ref={canvasRef}
        role="img"
        aria-label="Network architecture map showing subnet zones, gateway pivots, routes, and lateral movement."
        tabIndex={0}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={(e) => finishPointer(e, false)}
        onLostPointerCapture={(e) => finishPointer(e, true)}
        onPointerLeave={onPointerLeave}
        onContextMenu={onContextMenu}
        onKeyDown={onKeyDown}
        className="block h-full w-full outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
        style={{
          touchAction: "none",
          WebkitUserSelect: "none",
          userSelect: "none",
          cursor: "grab",
        }}
      />

      <CustomIconHarvester
        machines={machines}
        defaultColor={palette.mutedForeground}
        cache={iconCacheRef.current}
        onReady={requestDraw}
      />

      <div className="absolute bottom-3 left-3 z-10 flex flex-col overflow-hidden rounded-md border bg-card/90 shadow-sm backdrop-blur">
        <Button
          variant="ghost"
          size="icon"
          className="size-7 rounded-none border-b text-muted-foreground hover:text-foreground"
          onClick={() => zoomBy(1.32)}
          title="Zoom in (+)"
          aria-label="Zoom in"
        >
          <PlusIcon className="size-3.5" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          className="size-7 rounded-none border-b text-muted-foreground hover:text-foreground"
          onClick={() => zoomBy(1 / 1.32)}
          title="Zoom out (−)"
          aria-label="Zoom out"
        >
          <MinusIcon className="size-3.5" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          className={`size-7 rounded-none text-muted-foreground hover:text-foreground ${hasCustomDrag ? "border-b" : ""}`}
          onClick={() => fitAll(true)}
          title="Fit map to view (0)"
          aria-label="Fit map to view"
        >
          <Maximize2Icon className="size-3.5" />
        </Button>
        {hasCustomDrag && (
          <Button
            variant="ghost"
            size="icon"
            className="size-7 rounded-none text-muted-foreground hover:text-foreground"
            onClick={resetLayout}
            title="Reset dragged positions"
            aria-label="Reset dragged positions"
          >
            <RotateCcwIcon className="size-3.5" />
          </Button>
        )}
      </div>
    </div>
  )
})
