import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react"
import {
  NetworkIcon,
  TriangleAlertIcon,
  UsersIcon,
} from "lucide-react"
import { IdentitiesPanel } from "@/components/findings/topology/identities-panel"
import {
  NodeContextMenu,
  type NodeMenuState,
} from "@/components/findings/topology/node-context-menu"
import {
  TopologyCanvas,
  type TopologyCanvasHandle,
} from "@/components/findings/topology/topology-canvas"
import { TopologyExportButton } from "@/components/findings/topology/topology-export-button"
import { TopologyInspector } from "@/components/findings/topology/topology-inspector"
import { TopologyLegend } from "@/components/findings/topology/topology-legend"
import { TopologySearch } from "@/components/findings/topology/topology-search"
import { UnmappedTray } from "@/components/findings/topology/unmapped-tray"
import {
  computeSpotlight,
  type TopologySelection,
} from "@/components/findings/topology/zone-emphasis"
import type { CanvasHit } from "@/components/findings/topology/zone-hit-test"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { MAX_TOPOLOGY_MACHINES, useAllMachines } from "@/graphql/hooks/machines"
import { useMe, useSetHiddenIdentities } from "@/graphql/hooks/users"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { matchNetworkTopology } from "@/lib/topology/search"
import {
  deriveNetworkTopology,
  WELL_KNOWN_ACCOUNTS,
  type NetworkStats,
  type NetworkTopology,
} from "@/lib/topology/zone-model"
import { useMachineStore, type TopologyRelation } from "@/stores/machines"

interface TopologyViewProps {
  operationId: string
}

function selectionFromId(
  id: string,
  topology: NetworkTopology,
): TopologySelection | null {
  if (topology.hostById.has(id)) return { kind: "host", id }
  if (topology.zoneById.has(id)) return { kind: "zone", id }
  if (topology.frontierById.has(id)) return { kind: "frontier", id }
  if (id.startsWith("orig:")) return { kind: "origin", id }
  if (id.startsWith("identity:")) return { kind: "identity", id }
  return null
}

function selectionFromHit(hit: CanvasHit): TopologySelection {
  switch (hit.kind) {
    case "resident":
      return { kind: "host", id: hit.chip.hostId }
    case "box":
      if (hit.box.kind === "zone") return { kind: "zone", id: hit.box.id }
      if (hit.box.kind === "pivot") return { kind: "host", id: hit.box.id }
      if (hit.box.kind === "external-origin")
        return { kind: "origin", id: hit.box.id }
      return { kind: "frontier", id: hit.box.id }
    case "edge":
      return { kind: "edge", id: hit.edge.id }
    case "arc":
      return { kind: "arc", id: hit.arc.id }
  }
}

function buildContextMenu(
  hit: CanvasHit,
  at: { x: number; y: number },
): NodeMenuState | null {
  switch (hit.kind) {
    case "resident":
      return {
        ...at,
        kind: "host",
        host: hit.chip.resident.machine,
        ip: hit.chip.resident.ip,
      }
    case "box": {
      const b = hit.box
      if (b.kind === "pivot") {
        const primaryIp = b.pivot!.machine.interfaces[0]?.addresses[0] ?? null
        return { ...at, kind: "host", host: b.pivot!.machine, ip: primaryIp }
      }
      if (b.kind === "zone") {
        return { ...at, kind: "copy", copyLabel: "CIDR", value: b.zone!.cidr }
      }
      if (b.kind === "unknown-gateway") {
        return {
          ...at,
          kind: "copy",
          copyLabel: "gateway IP",
          value: b.frontier!.value,
        }
      }
      if (b.kind === "unexplored-subnet") {
        return {
          ...at,
          kind: "copy",
          copyLabel: "CIDR",
          value: b.frontier!.value,
        }
      }
      if (b.kind === "external-origin" && b.origin) {
        return {
          ...at,
          kind: "copy",
          copyLabel: "origin",
          value: b.origin.label,
        }
      }
      return null
    }
    case "arc":
      if (hit.arc.arc.users.length === 1) {
        return {
          ...at,
          kind: "identity",
          user: hit.arc.arc.users[0].user,
        }
      }
      return null
    case "edge":
      return null
  }
}

export function TopologyView({ operationId }: TopologyViewProps) {
  const { data, isLoading, isError } = useAllMachines(operationId)
  const relation = useMachineStore((s) => s.topologyRelation)
  const setRelation = useMachineStore((s) => s.setTopologyRelation)
  const hideWellKnown = useMachineStore((s) => s.hideWellKnownIdentities)
  const setHideWellKnown = useMachineStore((s) => s.setHideWellKnownIdentities)
  const legendOpen = useMachineStore((s) => s.topologyLegendOpen)
  const setLegendOpen = useMachineStore((s) => s.setTopologyLegendOpen)
  const openEditDialog = useMachineStore((s) => s.openEditDialog)
  const setTopologyFocus = useMachineStore((s) => s.setTopologyFocus)

  const { data: meData } = useMe()
  const setHiddenIdentities = useSetHiddenIdentities()
  const customHidden = useMemo(
    () => meData?.me.hiddenIdentities ?? [],
    [meData?.me.hiddenIdentities],
  )

  const hiddenUsers = useMemo(() => {
    const set = new Set<string>(customHidden)
    if (hideWellKnown) for (const a of WELL_KNOWN_ACCOUNTS) set.add(a)
    return set
  }, [customHidden, hideWellKnown])

  const hideIdentity = useCallback(
    (user: string) => {
      const name = user.trim().toLowerCase()
      if (!name || customHidden.includes(name)) return
      setHiddenIdentities.mutate([...customHidden, name])
    },
    [customHidden, setHiddenIdentities],
  )
  const unhideIdentity = useCallback(
    (user: string) => {
      const name = user.trim().toLowerCase()
      setHiddenIdentities.mutate(customHidden.filter((n) => n !== name))
    },
    [customHidden, setHiddenIdentities],
  )

  const machines = useMemo(() => data?.machines ?? [], [data?.machines])
  const topology = useMemo(
    () => deriveNetworkTopology(machines, hiddenUsers),
    [machines, hiddenUsers],
  )

  const showAccountsPanel = relation === "identities"
  const canvasRef = useRef<TopologyCanvasHandle>(null)
  const [nodeMenu, setNodeMenu] = useState<NodeMenuState | null>(null)

  // Selection + `/` Search state
  const [rawSelection, setRawSelection] = useState<TopologySelection | null>(
    null,
  )
  const [query, setQuery] = useState("")
  const [activeMatch, setActiveMatch] = useState(0)
  const [restoreSignal, setRestoreSignal] = useState(0)
  const searchReturnRef = useRef<{ query: string; activeMatch: number } | null>(
    null,
  )

  // Guard stale selections if an item vanishes on refetch or filter toggle
  const selection = useMemo<TopologySelection | null>(() => {
    if (!rawSelection) return null
    switch (rawSelection.kind) {
      case "host":
        return topology.hostById.has(rawSelection.id) ? rawSelection : null
      case "zone":
        return topology.zoneById.has(rawSelection.id) ? rawSelection : null
      case "frontier":
        return topology.frontierById.has(rawSelection.id) ? rawSelection : null
      case "origin":
        return topology.externalOrigins.some((o) => o.id === rawSelection.id)
          ? rawSelection
          : null
      case "identity":
        return topology.identities.some((t) => t.id === rawSelection.id)
          ? rawSelection
          : null
      case "edge":
        return topology.edges.some((e) => e.id === rawSelection.id)
          ? rawSelection
          : null
      case "arc":
        return topology.loginArcs.some((a) => a.id === rawSelection.id)
          ? rawSelection
          : null
    }
  }, [rawSelection, topology])

  const matchIds = useMemo(
    () =>
      matchNetworkTopology(
        topology,
        query,
        selection?.kind === "identity" ||
          selection?.kind === "origin" ||
          selection?.kind === "arc",
      ),
    [topology, query, selection?.kind],
  )
  const activeIndex = activeMatch < matchIds.length ? activeMatch : 0

  const spotlight = useMemo(
    () => computeSpotlight(topology, selection, matchIds, activeIndex),
    [topology, selection, matchIds, activeIndex],
  )

  // Mirror operator focus into machine store for the MCP focus beacon.
  useEffect(() => {
    if (!selection) {
      setTopologyFocus(null, null)
    } else if (selection.kind === "edge" || selection.kind === "arc") {
      setTopologyFocus(null, selection.id)
    } else {
      setTopologyFocus(selection.id, null)
    }
  }, [selection, setTopologyFocus])
  useEffect(() => {
    return () => setTopologyFocus(null, null)
  }, [setTopologyFocus])

  // Frame spotlighted targets when selection changes (excluding unmapped hosts
  // that aren't placed on the canvas).
  const lastFittedKeyRef = useRef<string>("")
  useEffect(() => {
    if (!selection || !spotlight || spotlight.fitTargetIds.length === 0) {
      lastFittedKeyRef.current = ""
      return
    }
    const key = `${selection.kind}:${selection.id}`
    if (lastFittedKeyRef.current === key) return
    lastFittedKeyRef.current = key
    canvasRef.current?.fitTargetIds(spotlight.fitTargetIds, true)
  }, [selection, spotlight])

  const selectDirect = useCallback((next: TopologySelection | null) => {
    searchReturnRef.current = null
    setQuery("")
    setRawSelection(next)
  }, [])

  const onHitClick = useCallback((hit: CanvasHit) => {
    searchReturnRef.current = null
    setQuery("")
    const target = selectionFromHit(hit)
    setRawSelection((prev) =>
      prev && prev.kind === target.kind && prev.id === target.id
        ? null
        : target,
    )
  }, [])

  const clearAll = useCallback(() => {
    searchReturnRef.current = null
    setRawSelection(null)
    setQuery("")
  }, [])

  const onQueryChange = useCallback((q: string) => {
    searchReturnRef.current = null
    setQuery(q)
    setActiveMatch(0)
    setRawSelection(null)
  }, [])

  const handleRelationChange = useCallback(
    (next: TopologyRelation) => {
      setRelation(next)
      if (next === "network") {
        setRawSelection((prev) =>
          prev &&
          (prev.kind === "identity" ||
            prev.kind === "origin" ||
            prev.kind === "arc")
            ? null
            : prev,
        )
      }
    },
    [setRelation],
  )

  const focusFromSearch = useCallback(
    (id: string) => {
      const sel = selectionFromId(id, topology)
      if (!sel) return
      searchReturnRef.current = { query, activeMatch: activeIndex }
      setQuery("")
      setRawSelection(sel)
    },
    [activeIndex, query, topology],
  )

  const handleEscape = useCallback((): "restored" | "cleared" => {
    const saved = searchReturnRef.current
    if (saved && selection) {
      searchReturnRef.current = null
      setRawSelection(null)
      setQuery(saved.query)
      setActiveMatch(saved.activeMatch)
      setRestoreSignal((n) => n + 1)
      return "restored"
    }
    clearAll()
    return "cleared"
  }, [clearAll, selection])

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || event.defaultPrevented) return
      handleEscape()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [handleEscape])

  const onHitContextMenu = useCallback(
    (at: { x: number; y: number }, hit: CanvasHit): boolean => {
      const menu = buildContextMenu(hit, at)
      if (!menu) return false
      setNodeMenu(menu)
      return true
    },
    [],
  )

  const onFlyTo = useCallback((id: string, minZoom?: number) => {
    canvasRef.current?.flyToItem(id, minZoom)
  }, [])

  if (isLoading) {
    return (
      <div className="flex min-h-0 flex-1 flex-col gap-3 rounded-lg border bg-card p-4">
        <Skeleton className="h-full w-full" />
      </div>
    )
  }

  if (isError) {
    return (
      <Centered>
        <TriangleAlertIcon className="size-8 text-destructive opacity-70" />
        <p className="text-sm">Couldn’t load the topology. Try again.</p>
      </Centered>
    )
  }

  if (machines.length === 0) {
    return (
      <Centered>
        <NetworkIcon className="size-8 opacity-50" />
        <p className="text-sm">
          No machines yet — add machines in the table to build the network map.
        </p>
      </Centered>
    )
  }

  return (
    <div className="relative flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card">
      {data?.truncated && (
        <div className="flex items-center gap-2 border-b bg-amber-500/10 px-4 py-2 text-xs text-amber-700 dark:text-amber-400">
          <TriangleAlertIcon className="size-3.5 shrink-0" />
          Showing the first {MAX_TOPOLOGY_MACHINES} machines — the map may be
          incomplete.
        </div>
      )}

      <div className="relative min-h-0 flex-1">
        <TopologyCanvas
          ref={canvasRef}
          machines={machines}
          topology={topology}
          spotlight={spotlight}
          onHitClick={onHitClick}
          onPaneClick={clearAll}
          onHitContextMenu={onHitContextMenu}
        />

        <StatsSummary
          stats={topology.stats}
          showingUnmapped={topology.showingUnmappedOnCanvas}
        />

        <TopologyInspector
          topology={topology}
          selection={selection}
          onSelect={selectDirect}
          onEditHost={openEditDialog}
          onHideIdentity={hideIdentity}
        />

        <TopologySearch
          query={query}
          onQueryChange={onQueryChange}
          matchIds={matchIds}
          activeIndex={activeIndex}
          onActiveIndexChange={setActiveMatch}
          restoreSignal={restoreSignal}
          onSelect={focusFromSearch}
          onEscape={handleEscape}
          onFlyTo={onFlyTo}
        />

        <div className="absolute right-3 top-3 z-10 flex flex-col items-end gap-2">
          <div className="flex items-center gap-2">
            <TopologyExportButton
              relation={relation}
              spotlight={spotlight}
              canvasRef={canvasRef}
            />
            <ModePicker relation={relation} onChange={handleRelationChange} />
          </div>
          {showAccountsPanel && (
            <IdentitiesPanel
              identities={topology.identities}
              selection={selection}
              onSelect={selectDirect}
              hideWellKnown={hideWellKnown}
              onToggleWellKnown={setHideWellKnown}
              customHidden={customHidden}
              onUnhide={unhideIdentity}
            />
          )}
        </div>

        <UnmappedTray
          machines={topology.unmapped}
          onInspect={(id) => selectDirect({ kind: "host", id })}
          onEdit={openEditDialog}
        />

        <TopologyLegend
          relation={relation}
          open={legendOpen}
          onOpenChange={setLegendOpen}
        />

        {nodeMenu && (
          <NodeContextMenu
            menu={nodeMenu}
            onHide={hideIdentity}
            onEdit={openEditDialog}
            onCopy={copyToClipboard}
            onClose={() => setNodeMenu(null)}
          />
        )}
      </div>
    </div>
  )
}

function Centered({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 rounded-lg border bg-card text-muted-foreground">
      {children}
    </div>
  )
}

function ModePicker({
  relation,
  onChange,
}: {
  relation: TopologyRelation
  onChange: (relation: TopologyRelation) => void
}) {
  return (
    <Tabs
      value={relation}
      onValueChange={(v) => onChange(v as TopologyRelation)}
      className="gap-0"
    >
      <TabsList
        size="sm"
        aria-label="Topology mode"
        className="border bg-card/90 shadow-sm backdrop-blur"
      >
        <TabsTrigger
          value="network"
          title="Unified subnet zones, gateway pivots, routes, and frontier leads"
        >
          <NetworkIcon className="size-3.5" />
          Network
        </TabsTrigger>
        <TabsTrigger
          value="identities"
          title="Overlay lateral movement & shared credentials across subnet zones"
        >
          <UsersIcon className="size-3.5" />
          Users
        </TabsTrigger>
      </TabsList>
    </Tabs>
  )
}

function StatsSummary({
  stats,
  showingUnmapped,
}: {
  stats: NetworkStats
  showingUnmapped: boolean
}) {
  if (showingUnmapped) {
    return (
      <div className="absolute left-3 top-3 z-10 flex items-center gap-2 rounded-md border bg-card/90 px-3 py-1.5 text-[11px] text-muted-foreground shadow-sm backdrop-blur">
        <span className="font-medium text-foreground">
          {stats.totalMachines} machines
        </span>
        <span>· no interfaces or routes mapped yet</span>
      </div>
    )
  }

  return (
    <div className="absolute left-3 top-3 z-10 flex items-center gap-1.5 rounded-md border bg-card/90 px-3 py-1.5 text-[11px] text-muted-foreground shadow-sm backdrop-blur">
      <span className="font-medium text-foreground">
        {stats.mappedHosts} mapped
      </span>
      <span>· {stats.zones} zones</span>
      <span>· {stats.pivots} pivots</span>
      {stats.unknownGateways + stats.unexploredSubnets > 0 && (
        <span className="text-sky-600 dark:text-sky-400">
          · {stats.unknownGateways + stats.unexploredSubnets} leads
        </span>
      )}
    </div>
  )
}
