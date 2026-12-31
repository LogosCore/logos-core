import { describe, expect, it } from "vitest"
import {
  mergeInterfaceDrafts,
  mergeLoginDrafts,
  mergeRouteDrafts,
  type InterfaceDraft,
  type LoginDraft,
  type RouteDraft,
} from "@/components/findings/machine-drafts"

describe("machine import draft merging", () => {
  it("merges quser and net session footprints without wiping or doubling re-pastes", () => {
    const quser: LoginDraft[] = [
      {
        _id: "1",
        user: "Administrator",
        from: "",
        tty: "rdp-tcp#2",
        lastSeen: "6/10/2026 2:02 PM",
        count: 2,
      },
      { _id: "2", user: "", from: "", tty: "", lastSeen: "", count: 1 },
    ]
    const netSession: LoginDraft[] = [
      {
        _id: "3",
        user: "ADMINISTRATOR",
        from: "10.10.20.15",
        tty: "smb",
        lastSeen: "",
        count: 1,
      },
      {
        _id: "4",
        user: "administrator",
        from: "",
        tty: "",
        lastSeen: "",
        count: 1,
      },
    ]

    const merged = mergeLoginDrafts(quser, netSession)
    expect(merged).toHaveLength(2)
    expect(merged[0]).toMatchObject({
      user: "Administrator",
      from: "",
      tty: "rdp-tcp#2",
      count: 2,
    })
    expect(merged[1]).toMatchObject({
      user: "ADMINISTRATOR",
      from: "10.10.20.15",
      tty: "smb",
      count: 1,
    })
  })

  it("merges ipconfig default gateway and route print pivot routes, preferring named interface", () => {
    const fromRoutePrint: RouteDraft[] = [
      { _id: "1", destination: "0.0.0.0/0", gateway: "10.10.20.1", interface: "10.10.20.15" },
      { _id: "2", destination: "10.20.0.0/16", gateway: "10.10.20.254", interface: "10.10.20.15" },
    ]
    const fromIpconfig: RouteDraft[] = [
      { _id: "3", destination: "0.0.0.0/0", gateway: "10.10.20.1", interface: "Ethernet0" },
    ]

    const merged = mergeRouteDrafts(fromRoutePrint, fromIpconfig)
    expect(merged).toEqual([
      { _id: "1", destination: "0.0.0.0/0", gateway: "10.10.20.1", interface: "Ethernet0" },
      { _id: "2", destination: "10.20.0.0/16", gateway: "10.10.20.254", interface: "10.10.20.15" },
    ])
  })

  it("merges interface addresses by name or MAC and drops blank placeholder rows", () => {
    const existing: InterfaceDraft[] = [
      { _id: "blank", name: "", mac: "", addresses: "" },
      { _id: "1", name: "eth0", mac: "", addresses: "10.0.5.12/24" },
    ]
    const incoming: InterfaceDraft[] = [
      {
        _id: "2",
        name: "eth0",
        mac: "08:00:27:12:34:56",
        addresses: "10.0.5.12/24\n10.0.5.13/24",
      },
      { _id: "3", name: "eth1", mac: "", addresses: "10.0.8.2/24" },
    ]

    const merged = mergeInterfaceDrafts(existing, incoming)
    expect(merged).toEqual([
      {
        _id: "1",
        name: "eth0",
        mac: "08:00:27:12:34:56",
        addresses: "10.0.5.12/24\n10.0.5.13/24",
      },
      { _id: "3", name: "eth1", mac: "", addresses: "10.0.8.2/24" },
    ])
  })
})
