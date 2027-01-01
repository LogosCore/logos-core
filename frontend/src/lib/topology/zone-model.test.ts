import { describe, expect, it } from "vitest"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { deriveNetworkTopology } from "@/lib/topology/zone-model"

function host(
  id: string,
  hostname: string,
  opts: {
    ifaces?: { name: string; addresses: string[] }[]
    routes?: { destination: string; gateway: string }[]
    logins?: { user: string; from?: string; count?: number }[]
  } = {},
): MachineFieldsFragment {
  return {
    id,
    rev: 1,
    operationId: "op1",
    machineKey: `key-${id}`,
    hostname,
    description: "",
    os: "linux",
    emoji: "",
    icon: "",
    color: "",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    createdBy: null,
    interfaces: (opts.ifaces ?? []).map((i) => ({
      name: i.name,
      mac: "",
      addresses: i.addresses,
    })),
    routes: (opts.routes ?? []).map((r) => ({
      destination: r.destination,
      gateway: r.gateway,
      interface: "eth0",
    })),
    logins: (opts.logins ?? []).map((l) => ({
      user: l.user,
      from: l.from ?? "",
      tty: "pts/0",
      lastSeen: "",
      count: l.count ?? 1,
    })),
  }
}

describe("deriveNetworkTopology (Unified Zone & Pivot Model)", () => {
  it("groups single-homed machines into Subnet Zones, promotes multi-homed routers to Pivots, and eliminates redundant LAN default-route edges", () => {
    const topo = deriveNetworkTopology([
      host("fw", "fw-edge-01", {
        ifaces: [
          { name: "eth0", addresses: ["172.16.10.1/24"] },
          { name: "eth1", addresses: ["10.10.20.1/24"] },
        ],
        routes: [{ destination: "default", gateway: "203.0.113.1" }],
      }),
      host("web", "web-front-01", {
        ifaces: [{ name: "eth0", addresses: ["172.16.10.10/24"] }],
        routes: [{ destination: "default", gateway: "172.16.10.1" }],
      }),
      host("vpn", "vpn-gw-01", {
        ifaces: [
          { name: "eth0", addresses: ["172.16.10.20/24"] },
          { name: "tun0", addresses: ["10.99.1.1/24"] },
          { name: "tun1", addresses: ["10.99.2.1/24"] },
        ],
        routes: [{ destination: "default", gateway: "172.16.10.1" }],
      }),
      host("desk1", "DESKTOP-01", {
        ifaces: [{ name: "eth0", addresses: ["10.10.20.11/24"] }],
        routes: [{ destination: "0.0.0.0/0", gateway: "10.10.20.1" }],
      }),
      host("desk2", "DESKTOP-02", {
        ifaces: [{ name: "eth0", addresses: ["10.10.20.12/24"] }],
        routes: [{ destination: "0.0.0.0/0", gateway: "10.10.20.1" }],
      }),
      host("empty1", "unmapped-stub-01"),
      host("empty2", "unmapped-stub-02"),
    ])

    // Only the 2 real shared subnets become Zones; tun0/tun1 fold into vpn-gw-01!
    expect(topo.zones.map((z) => z.cidr)).toEqual([
      "10.10.20.0/24",
      "172.16.10.0/24",
    ])
    expect(topo.pivots.map((p) => p.id)).toEqual(["fw"])

    const dmz = topo.zoneById.get("zone:172.16.10.0/24")!
    expect(dmz.residents.map((r) => r.hostId)).toEqual(["web", "vpn"])
    expect(dmz.residents.find((r) => r.hostId === "vpn")?.foldedCount).toBe(2)
    expect(dmz.attachedPivots[0]).toMatchObject({
      pivotId: "fw",
      servesAsGateway: true,
    })

    // Zero redundant l3-route arrows for resident LAN default routes!
    expect(topo.edges.filter((e) => e.kind === "l3-route")).toHaveLength(0)
    // Only 2 clean zone-links + 1 upstream unknown-gateway lead
    expect(topo.edges.filter((e) => e.kind === "zone-link")).toHaveLength(2)
    expect(topo.frontier).toEqual([
      {
        id: "ugw:203.0.113.1",
        kind: "unknown-gateway",
        value: "203.0.113.1",
        viaHostIds: ["fw"],
        isUpstreamDefault: true,
      },
    ])

    // Empty stubs go to the Unmapped Tray instead of cluttering the map
    expect(topo.unmapped.map((m) => m.id)).toEqual(["empty1", "empty2"])
    expect(topo.showingUnmappedOnCanvas).toBe(false)
  })

  it("ignores loopback and link-local interfaces when forming zones", () => {
    const topo = deriveNetworkTopology([
      host("a", "alpha", {
        ifaces: [
          { name: "lo", addresses: ["127.0.0.1/8", "::1/128"] },
          { name: "eth0", addresses: ["10.0.0.10/24", "fe80::1/64"] },
        ],
      }),
      host("b", "bravo", {
        ifaces: [
          { name: "lo", addresses: ["127.0.0.1/8"] },
          { name: "eth0", addresses: ["10.0.1.10/24"] },
        ],
      }),
    ])

    expect(topo.zones.map((z) => z.cidr)).toEqual([
      "10.0.0.0/24",
      "10.0.1.0/24",
    ])
  })

  it("surfaces unexplored subnets, resident off-zone unknown gateways, and cross-zone lateral movement arcs", () => {
    const topo = deriveNetworkTopology([
      host("rtr", "core-rtr", {
        ifaces: [
          { name: "eth0", addresses: ["10.20.10.1/24"] },
          { name: "eth1", addresses: ["10.30.0.1/24"] },
        ],
      }),
      host("jump", "jump-ops", {
        ifaces: [{ name: "eth0", addresses: ["10.20.10.5/24"] }],
        routes: [{ destination: "10.50.0.0/24", gateway: "10.20.10.1" }],
      }),
      host("dc1", "dc01", {
        ifaces: [{ name: "eth0", addresses: ["10.30.0.10/24"] }],
        logins: [
          { user: "adm-karen", from: "10.20.10.5", count: 3 },
          { user: "adm-karen", from: "198.51.100.77", count: 1 },
        ],
      }),
      host("dc2", "dc02", {
        ifaces: [{ name: "eth0", addresses: ["10.30.0.11/24"] }],
        routes: [{ destination: "10.250.0.0/24", gateway: "10.30.0.254" }],
      }),
    ])

    // Unexplored 10.50.0.0/24 hangs off core-rtr; unknown gw 10.30.0.254 hangs off dc02's zone
    expect(
      topo.frontier.find((f) => f.id === "unet:10.50.0.0/24")?.viaHostIds,
    ).toEqual(["rtr"])
    expect(
      topo.frontier.find((f) => f.id === "ugw:10.30.0.254")?.viaHostIds,
    ).toEqual(["dc2"])

    // Lateral movement tracks & jump arcs
    const karen = topo.identities.find((i) => i.user === "adm-karen")!
    expect(karen.crossZone).toBe(true)
    expect(karen.zoneIds.sort()).toEqual([
      "zone:10.20.10.0/24",
      "zone:10.30.0.0/24",
    ])
    expect(topo.externalOrigins.map((o) => o.label)).toEqual(["198.51.100.77"])
    expect(topo.loginArcs.map((a) => `${a.sourceId}->${a.targetId}`).sort()).toEqual([
      "jump->dc1",
      "orig:198.51.100.77->dc1",
    ])
  })

  it("shows unmapped hosts on canvas when NO machine in the operation has network data yet", () => {
    const topo = deriveNetworkTopology([
      host("s1", "fresh-session-1"),
      host("s2", "fresh-session-2"),
    ])
    expect(topo.showingUnmappedOnCanvas).toBe(true)
    expect(topo.unmapped).toHaveLength(0)
    expect(topo.pivots.map((p) => p.id)).toEqual(["s1", "s2"])
  })
})
