import { describe, expect, it } from "vitest"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import {
  matchesSearchQuery,
  matchNetworkTopology,
  parseSearchQuery,
} from "@/lib/topology/search"
import { buildZoneSceneLayout } from "@/lib/topology/zone-layout"
import { deriveNetworkTopology } from "@/lib/topology/zone-model"

function mkHost(
  id: string,
  hostname: string,
  ip: string,
  key?: string,
): MachineFieldsFragment {
  return {
    id,
    rev: 1,
    operationId: "op",
    machineKey: key ?? null,
    hostname,
    description: "",
    os: "windows",
    emoji: "",
    icon: "",
    color: "",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    createdBy: null,
    interfaces: [{ name: "eth0", mac: "", addresses: [ip] }],
    routes: [{ destination: "10.88.0.0/24", gateway: "10.0.0.254", interface: "eth0" }],
    logins: [{ user: "svc-deploy", from: "198.51.100.9", tty: "", lastSeen: "", count: 1 }],
  }
}

describe("matchNetworkTopology", () => {
  const topo = deriveNetworkTopology([
    mkHost("h1", "dc01.corp.local", "10.1.142.1/24", "smbios-uuid:abc"),
    mkHost("h2", "sql-prod-01", "10.1.142.13/24", "smbios-uuid:def"),
  ])

  it("matches hostnames, machine keys, zones, and frontier gateways by substring", () => {
    expect(matchNetworkTopology(topo, "dc01")).toEqual(["h1"])
    expect(matchNetworkTopology(topo, "uuid:def")).toEqual(["h2"])
    expect(matchNetworkTopology(topo, "10.1.142.0/24")).toEqual([
      "zone:10.1.142.0/24",
    ])
    expect(matchNetworkTopology(topo, "10.0.0.254")).toContain("ugw:10.0.0.254")
  })

  it("supports exact quoted queries so \"10.1.142.1\" does not match 10.1.142.13", () => {
    expect(matchNetworkTopology(topo, "10.1.142.1")).toEqual(["h1", "h2"])
    expect(matchNetworkTopology(topo, '"10.1.142.1"')).toEqual(["h1"])
  })

  it("filters accounts via matchesSearchQuery and scopes visible external origins to the selected account", () => {
    const usersTopo = deriveNetworkTopology([
      {
        ...mkHost("h1", "dc01.corp.local", "10.1.142.1/24"),
        logins: [{ user: "admin", from: "198.51.100.14", tty: "", lastSeen: "", count: 1 }],
      },
      {
        ...mkHost("h2", "sql-prod-01", "10.1.142.13/24"),
        logins: [{ user: "localadmin", from: "198.51.100.88", tty: "", lastSeen: "", count: 2 }],
      },
    ])

    const substr = parseSearchQuery("admin")!
    const exact = parseSearchQuery('"admin"')!
    expect(
      usersTopo.identities
        .filter((t) => matchesSearchQuery(t.user, substr))
        .map((t) => t.user),
    ).toEqual(["localadmin", "admin"])
    expect(
      usersTopo.identities
        .filter((t) => matchesSearchQuery(t.user, exact))
        .map((t) => t.user),
    ).toEqual(["admin"])

    // Unselected Users lens hides all external origin boxes; selecting one
    // account lays out only that account's external origin box.
    const cleanScene = buildZoneSceneLayout(usersTopo, {
      showExternalOrigins: false,
    })
    expect(
      cleanScene.boxes.filter((b) => b.kind === "external-origin"),
    ).toHaveLength(0)

    const scopedScene = buildZoneSceneLayout(usersTopo, {
      showExternalOrigins: true,
      visibleExternalOriginIds: new Set(["orig:198.51.100.88"]),
    })
    expect(
      scopedScene.boxes
        .filter((b) => b.kind === "external-origin")
        .map((b) => b.id),
    ).toEqual(["orig:198.51.100.88"])
  })
})
