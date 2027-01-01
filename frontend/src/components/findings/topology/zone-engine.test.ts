import { describe, expect, it } from "vitest"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { resolveTopologyPalette } from "@/components/findings/topology/canvas-theme"
import { serializeTopologySvg } from "@/components/findings/topology/export-topology"
import { computeSpotlight } from "@/components/findings/topology/zone-emphasis"
import { hitTestZoneScene } from "@/components/findings/topology/zone-hit-test"
import { buildZoneSceneLayout } from "@/lib/topology/zone-layout"
import { deriveNetworkTopology } from "@/lib/topology/zone-model"

function host(
  id: string,
  hostname: string,
  ifaces: string[],
  logins: { user: string; from: string }[] = [],
): MachineFieldsFragment {
  return {
    id,
    rev: 1,
    operationId: "op",
    machineKey: null,
    hostname,
    description: "",
    os: "linux",
    emoji: "",
    icon: "",
    color: "",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    createdBy: null,
    interfaces: ifaces.map((a, i) => ({
      name: `eth${i}`,
      mac: "",
      addresses: [a],
    })),
    routes: [],
    logins: logins.map((l) => ({
      user: l.user,
      from: l.from,
      tty: "",
      lastSeen: "",
      count: 1,
    })),
  }
}

describe("Zone & Pivot hit-testing, spotlight, and SVG export", () => {
  const topo = deriveNetworkTopology([
    host("rtr", "core-rtr", ["10.0.1.1/24", "10.0.2.1/24"]),
    host("a1", "app-01", ["10.0.1.10/24"]),
    host("a2", "app-02", ["10.0.1.11/24"]),
    host(
      "db",
      "db-01 & <prod>",
      ["10.0.2.10/24"],
      [{ user: "svc-app", from: "10.0.1.10" }],
    ),
    host("db2", "db-02", ["10.0.2.11/24"]),
  ])
  const scene = buildZoneSceneLayout(topo, { showExternalOrigins: true })

  it("distinguishes clicking a Resident Chip inside a Zone from clicking the Zone header", () => {
    const chip = scene.chipByHostId.get("a1")!
    const zoneBox = scene.boxById.get("zone:10.0.1.0/24")!

    const chipHit = hitTestZoneScene(scene, chip.x, chip.y, 8, false)
    expect(chipHit).toMatchObject({ kind: "resident", chip: { hostId: "a1" } })

    const headerY = zoneBox.y - zoneBox.height / 2 + 12
    const zoneHit = hitTestZoneScene(scene, zoneBox.x, headerY, 8, false)
    expect(zoneHit).toMatchObject({
      kind: "box",
      box: { id: "zone:10.0.1.0/24" },
    })
  })

  it("spotlights cross-zone lateral movement arcs and both zones when an identity is selected", () => {
    const sp = computeSpotlight(
      topo,
      { kind: "identity", id: "identity:svc-app" },
      [],
      0,
    )!
    expect(sp.forceShowArcs).toBe(true)
    expect(sp.litItemIds.has("a1")).toBe(true)
    expect(sp.litItemIds.has("db")).toBe(true)
    expect(sp.litArcIds.has("arc:a1->db")).toBe(true)
    expect(sp.containerZoneIds).toEqual(
      new Set(["zone:10.0.1.0/24", "zone:10.0.2.0/24"]),
    )
  })

  it("serializes a valid standalone vector SVG including zones, pivots, chips, and spotlighted lateral arcs", () => {
    const sp = computeSpotlight(
      topo,
      { kind: "identity", id: "identity:svc-app" },
      [],
      0,
    )
    const svg = serializeTopologySvg({
      scene,
      palette: resolveTopologyPalette(null),
      spotlight: sp,
      iconCache: new Map(),
    })

    expect(svg.startsWith("<svg ")).toBe(true)
    expect(svg.endsWith("</svg>")).toBe(true)
    expect(svg).toContain("10.0.1.0/24")
    expect(svg).toContain("core-rtr")
    expect(svg).toContain("db-01 &amp; &lt;prod&gt;")
    expect(svg).not.toContain("svc-app")
  })

  it("routes jumps between vertically stacked chips in the same zone as visible outer C-arcs", () => {
    const intraTopo = deriveNetworkTopology([
      host("c1", "git-ci-01", ["10.20.10.15/24"]),
      host("c2", "vm-mythic3-04", ["10.20.10.22/24"]),
      host(
        "c3",
        "k8s-ctrl-01",
        ["10.20.10.30/24"],
        [{ user: "svc_deploy", from: "10.20.10.15" }],
      ),
    ])
    const intraScene = buildZoneSceneLayout(intraTopo)
    const arc = intraScene.loginArcs.find((a) => a.id === "arc:c1->c3")!
    expect(arc).toBeDefined()
    // Exits/enters the left edges rather than collapsing into the 8px gap.
    expect(Math.abs(arc.ty - arc.sy)).toBeGreaterThanOrEqual(35)
    expect(arc.cx).toBeLessThan(arc.sx - 40)

    const midX = 0.25 * arc.sx + 0.5 * arc.cx + 0.25 * arc.tx
    const midY = 0.25 * arc.sy + 0.5 * arc.cy + 0.25 * arc.ty
    const hit = hitTestZoneScene(
      intraScene,
      midX,
      midY,
      8,
      true,
      new Set([arc.id]),
    )
    expect(hit).toMatchObject({ kind: "arc", arc: { id: "arc:c1->c3" } })
  })
})
