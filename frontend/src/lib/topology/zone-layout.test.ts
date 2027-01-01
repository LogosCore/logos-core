import { describe, expect, it } from "vitest"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import {
  buildZoneSceneLayout,
  type CubicBezierSegment,
  type PositionedMacroBox,
} from "@/lib/topology/zone-layout"
import { deriveNetworkTopology } from "@/lib/topology/zone-model"

function mkHost(
  id: string,
  hostname: string,
  ifaces: string[],
  routes: [string, string][] = [],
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
    interfaces: ifaces.map((a, idx) => ({
      name: `eth${idx}`,
      mac: "",
      addresses: [a],
    })),
    routes: routes.map(([destination, gateway]) => ({
      destination,
      gateway,
      interface: "eth0",
    })),
    logins: [],
  }
}

function boxesOverlap(
  a: PositionedMacroBox,
  b: PositionedMacroBox,
  gap = 12,
): boolean {
  return (
    Math.abs(a.x - b.x) < (a.width + b.width) / 2 + gap &&
    Math.abs(a.y - b.y) < (a.height + b.height) / 2 + gap
  )
}

function sampleSeg(s: CubicBezierSegment, t: number) {
  const u = 1 - t
  return {
    x:
      u * u * u * s.sx +
      3 * u * u * t * s.c1x +
      3 * u * t * t * s.c2x +
      t * t * t * s.tx,
    y:
      u * u * u * s.sy +
      3 * u * u * t * s.c1y +
      3 * u * t * t * s.c2y +
      t * t * t * s.ty,
  }
}

describe("buildZoneSceneLayout (Sugiyama Tiered + Obstacle-Free Corridors)", () => {
  const enterpriseFixture = () =>
    deriveNetworkTopology([
      mkHost(
        "fw",
        "fw-edge-01",
        ["172.16.10.1/24", "10.10.20.1/24"],
        [
          ["default", "203.0.113.1"],
          ["10.40.0.0/24", "10.20.10.1"],
        ],
      ),
      mkHost("web", "web-01", ["172.16.10.10/24"], [["default", "172.16.10.1"]]),
      mkHost("mail", "mail-01", ["172.16.10.25/24"], [["default", "172.16.10.1"]]),
      mkHost("d1", "desk-01", ["10.10.20.10/24"], [["default", "10.10.20.1"]]),
      mkHost("d2", "desk-02", ["10.10.20.11/24"], [["default", "10.10.20.1"]]),
      mkHost("d3", "desk-03", ["10.10.20.12/24"], [["default", "10.10.20.1"]]),
      mkHost("core", "core-rtr-01", ["10.20.10.1/24", "10.30.0.1/24"]),
      mkHost("git", "git-ci", ["10.20.10.15/24"], [["default", "10.20.10.1"]]),
      mkHost("k8s", "k8s-ctrl", ["10.20.10.30/24"], [["default", "10.20.10.1"]]),
      mkHost(
        "jump",
        "jump-ops-01",
        ["10.20.10.5/24", "192.168.90.1/24"],
        [
          ["10.40.0.0/24", "10.20.10.1"],
          ["10.50.0.0/24", "10.20.10.1"],
        ],
      ),
      mkHost("dc1", "dc01", ["10.30.0.10/24"], [["default", "10.30.0.1"]]),
      mkHost(
        "dc2",
        "dc02",
        ["10.30.0.11/24"],
        [
          ["default", "10.30.0.1"],
          ["10.250.0.0/24", "10.30.0.254"],
        ],
      ),
      mkHost("nas", "nas-01", ["192.168.90.10/24"], [["default", "192.168.90.1"]]),
      mkHost("lab", "lab-01", ["192.168.90.20/24"], [["default", "192.168.90.1"]]),
    ])

  it("is strictly deterministic and produces zero overlapping macro boxes", () => {
    const topo = enterpriseFixture()
    const first = buildZoneSceneLayout(topo)
    const second = buildZoneSceneLayout(topo)

    expect(first.boxes.map((b) => [b.id, b.x, b.y])).toEqual(
      second.boxes.map((b) => [b.id, b.x, b.y]),
    )

    for (let i = 0; i < first.boxes.length; i++) {
      for (let j = i + 1; j < first.boxes.length; j++) {
        expect(boxesOverlap(first.boxes[i], first.boxes[j], 20)).toBe(false)
      }
    }
  })

  it("contains every resident chip strictly inside its parent Zone box without chip overlap", () => {
    const scene = buildZoneSceneLayout(enterpriseFixture())
    for (const box of scene.boxes) {
      if (box.kind !== "zone" || !box.residents) continue
      const zLeft = box.x - box.width / 2
      const zRight = box.x + box.width / 2
      const zTop = box.y - box.height / 2
      const zBot = box.y + box.height / 2

      for (let i = 0; i < box.residents.length; i++) {
        const c = box.residents[i]
        expect(c.x - c.width / 2).toBeGreaterThanOrEqual(zLeft)
        expect(c.x + c.width / 2).toBeLessThanOrEqual(zRight)
        expect(c.y - c.height / 2).toBeGreaterThanOrEqual(zTop + 28)
        expect(c.y + c.height / 2).toBeLessThanOrEqual(zBot)

        for (let j = i + 1; j < box.residents.length; j++) {
          const o = box.residents[j]
          const hit =
            Math.abs(c.x - o.x) < (c.width + o.width) / 2 &&
            Math.abs(c.y - o.y) < (c.height + o.height) / 2
          expect(hit).toBe(false)
        }
      }
    }
  })

  it("routes multi-tier edges (e.g. fw-edge-01 -> core-rtr-01) through open corridors without tunneling through intermediate cards", () => {
    const scene = buildZoneSceneLayout(enterpriseFixture())
    const bridge = scene.edges.find((e) => e.id === "l3:fw->core")
    expect(bridge).toBeDefined()

    for (const seg of bridge!.segments) {
      for (let k = 1; k < 16; k++) {
        const pt = sampleSeg(seg, k / 16)
        for (const box of scene.boxes) {
          if (box.id === "fw" || box.id === "core") continue
          const insideOtherBox =
            Math.abs(pt.x - box.x) < box.width / 2 - 2 &&
            Math.abs(pt.y - box.y) < box.height / 2 - 2
          expect(insideOtherBox).toBe(false)
        }
      }
    }
  })
})
