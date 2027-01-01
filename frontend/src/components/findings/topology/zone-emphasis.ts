import type { NetworkTopology } from "@/lib/topology/zone-model"

// Spotlight / Focus & Search emphasis state over the Zone & Pivot scene.
//
// Supports spotlighting any entity in the architecture:
//   - A Machine (`hostId`, whether a Zone Resident Chip, Pivot Card, or Unmapped)
//   - A Subnet Zone (`zone:<cidr>`)
//   - A Frontier Lead (`ugw:<ip>` or `unet:<cidr>`)
//   - An External Login Origin (`orig:<ip>`)
//   - An Identity Track (`identity:<user>` — lights every host & arc touched!)
//   - A Network Edge (`zl:*`, `l3:*`, `ug:*`, `un:*`) or Login Arc (`arc:*`)
//   - `/` Search match set

export const DIM_ALPHA = 0.18

export type TopologySelection =
  | { kind: "host"; id: string }
  | { kind: "zone"; id: string }
  | { kind: "frontier"; id: string }
  | { kind: "origin"; id: string }
  | { kind: "identity"; id: string }
  | { kind: "edge"; id: string }
  | { kind: "arc"; id: string }

export interface SceneSpotlight {
  /** Active primary ID receiving the strong selection ring. */
  activeId: string | null
  /** Ring all `litItemIds` (used when `/` search is active). */
  ringAllMatches: boolean
  /** Macro boxes (`zone:*`, pivot `hostId`, `ugw:*`, `unet:*`, `orig:*`) AND resident `hostId`s that stay at full opacity. */
  litItemIds: Set<string>
  /** Zones that stay partially illuminated (`0.55` frame) because at least one resident inside them is lit, even when the whole zone isn't selected. */
  containerZoneIds: Set<string>
  /** Structural / route edge IDs at full opacity. */
  litEdgeIds: Set<string>
  /** Lateral-movement `LoginArc` IDs at full opacity (+ animated flow). */
  litArcIds: Set<string>
  /** When set, draw these `LoginArc`s even if the operator is in `"network"` mode (e.g. clicking an identity inside a machine's inspector). */
  forceShowArcs: boolean
  /** Active identity filter name (if an `identity:*` is selected) so arc badges single out that user. */
  activeUserLower: string | null
  /** IDs to frame in the viewport on selection change. */
  fitTargetIds: string[]
}

export function computeSpotlight(
  topology: NetworkTopology,
  selection: TopologySelection | null,
  searchMatches: ReadonlyArray<string>,
  activeMatchIndex: number,
): SceneSpotlight | null {
  if (selection) {
    return spotlightForSelection(topology, selection)
  }
  if (searchMatches.length > 0) {
    const litItemIds = new Set<string>(searchMatches)
    const containerZoneIds = new Set<string>()
    for (const id of searchMatches) {
      const rec = topology.hostById.get(id)
      if (rec?.homeZoneId) containerZoneIds.add(rec.homeZoneId)
    }
    const activeId = searchMatches[activeMatchIndex] ?? searchMatches[0] ?? null
    return {
      activeId,
      ringAllMatches: true,
      litItemIds,
      containerZoneIds,
      litEdgeIds: new Set(),
      litArcIds: new Set(),
      forceShowArcs: false,
      activeUserLower: null,
      fitTargetIds: activeId ? [activeId] : [],
    }
  }
  return null
}

function spotlightForSelection(
  topology: NetworkTopology,
  sel: TopologySelection,
): SceneSpotlight {
  const litItemIds = new Set<string>()
  const containerZoneIds = new Set<string>()
  const litEdgeIds = new Set<string>()
  const litArcIds = new Set<string>()
  let forceShowArcs = false
  let activeUserLower: string | null = null

  const lightHost = (hostId: string) => {
    litItemIds.add(hostId)
    const rec = topology.hostById.get(hostId)
    if (rec?.homeZoneId) containerZoneIds.add(rec.homeZoneId)
  }

  switch (sel.kind) {
    case "host": {
      lightHost(sel.id)
      const rec = topology.hostById.get(sel.id)
      if (rec) {
        if (rec.role === "pivot") {
          // Light connected zones, peer pivots, and frontier leads.
          for (const e of topology.edges) {
            if (e.source === sel.id || e.target === sel.id) {
              litEdgeIds.add(e.id)
              litItemIds.add(e.source)
              litItemIds.add(e.target)
              // If attached to a zone, also keep the zone's residents readable!
              const otherZone = topology.zoneById.get(
                e.source === sel.id ? e.target : e.source,
              )
              if (otherZone) {
                for (const r of otherZone.residents) litItemIds.add(r.hostId)
              }
            }
          }
        } else if (rec.homeZoneId) {
          // Resident inside a Zone: light its home Zone frame, its Zone's
          // attached gateway pivots, and any anomalous direct edge (`viaResidentId`).
          containerZoneIds.add(rec.homeZoneId)
          const zone = topology.zoneById.get(rec.homeZoneId)
          for (const att of zone?.attachedPivots ?? []) {
            litItemIds.add(att.pivotId)
          }
          for (const e of topology.edges) {
            if (
              e.viaResidentId === sel.id ||
              (e.kind === "zone-link" && e.target === rec.homeZoneId)
            ) {
              litEdgeIds.add(e.id)
              litItemIds.add(e.source)
              litItemIds.add(e.target)
            }
          }
        }
      }
      break
    }

    case "zone": {
      litItemIds.add(sel.id)
      containerZoneIds.add(sel.id)
      const zone = topology.zoneById.get(sel.id)
      if (zone) {
        for (const r of zone.residents) litItemIds.add(r.hostId)
        for (const att of zone.attachedPivots) litItemIds.add(att.pivotId)
      }
      for (const e of topology.edges) {
        if (e.source === sel.id || e.target === sel.id) {
          litEdgeIds.add(e.id)
          litItemIds.add(e.source)
          litItemIds.add(e.target)
        }
      }
      break
    }

    case "frontier": {
      litItemIds.add(sel.id)
      const lead = topology.frontierById.get(sel.id)
      for (const hId of lead?.viaHostIds ?? []) lightHost(hId)
      for (const e of topology.edges) {
        if (e.source === sel.id || e.target === sel.id) {
          litEdgeIds.add(e.id)
          litItemIds.add(e.source)
          litItemIds.add(e.target)
          if (e.viaResidentId) lightHost(e.viaResidentId)
        }
      }
      break
    }

    case "origin": {
      litItemIds.add(sel.id)
      forceShowArcs = true
      for (const arc of topology.loginArcs) {
        if (arc.sourceId === sel.id) {
          litArcIds.add(arc.id)
          lightHost(arc.targetId)
        }
      }
      break
    }

    case "identity": {
      forceShowArcs = true
      const track = topology.identities.find((t) => t.id === sel.id)
      if (track) {
        activeUserLower = track.user.toLowerCase()
        for (const hId of track.hostIds) lightHost(hId)
        for (const sId of track.sourceHostIds) lightHost(sId)
        for (const oId of track.externalOriginIds) litItemIds.add(oId)
        for (const arc of topology.loginArcs) {
          if (arc.users.some((u) => u.user.toLowerCase() === activeUserLower)) {
            litArcIds.add(arc.id)
          }
        }
      }
      break
    }

    case "edge": {
      const edge = topology.edges.find((e) => e.id === sel.id)
      if (edge) {
        litEdgeIds.add(edge.id)
        litItemIds.add(edge.source)
        litItemIds.add(edge.target)
        if (edge.viaResidentId) lightHost(edge.viaResidentId)
        for (const endId of [edge.source, edge.target]) {
          const z = topology.zoneById.get(endId)
          if (z) {
            containerZoneIds.add(z.id)
            for (const r of z.residents) litItemIds.add(r.hostId)
          }
        }
      }
      break
    }

    case "arc": {
      forceShowArcs = true
      const arc = topology.loginArcs.find((a) => a.id === sel.id)
      if (arc) {
        litArcIds.add(arc.id)
        if (arc.sourceId.startsWith("orig:")) litItemIds.add(arc.sourceId)
        else lightHost(arc.sourceId)
        lightHost(arc.targetId)
      }
      break
    }
  }

  const fitTargetIds = [...litItemIds]
  return {
    activeId: sel.id,
    ringAllMatches: false,
    litItemIds,
    containerZoneIds,
    litEdgeIds,
    litArcIds,
    forceShowArcs,
    activeUserLower,
    fitTargetIds,
  }
}
