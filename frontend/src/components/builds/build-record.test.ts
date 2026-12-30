import { DEFAULT_FAILOVER } from "./failover-values"
import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { buildRecordJson, buildSessionsFilter, defaultBuildTab, resolveBuildTab, sentNote, valueRows, type BuildRecord } from "./build-record"

function field(f: Partial<FieldDef> & Pick<FieldDef, "key" | "type">): FieldDef {
  return { label: f.key, order: 0, required: false, ...f } as FieldDef
}

describe("defaultBuildTab", () => {
  it("opens on the pipeline until the build has succeeded", () => {
    for (const state of ["QUEUED", "BUILDING", "FAILED", "CANCELLED"]) expect(defaultBuildTab(state)).toBe("pipeline")
    expect(defaultBuildTab("SUCCEEDED")).toBe("overview")
  })

  it("allows sessions tab on minion builds and falls back on bundle builds", () => {
    expect(resolveBuildTab("sessions", "overview", false)).toBe("sessions")
    expect(resolveBuildTab("sessions", "overview", true)).toBe("overview")
    expect(resolveBuildTab(null, "pipeline", false)).toBe("pipeline")
    expect(buildSessionsFilter("b-123")).toEqual([{ column: "buildId", op: "EQUALS", text: "b-123" }])
  })
})

describe("buildRecordJson", () => {
  it("is what it takes to build it, as a new build's JSON writes it", () => {
    const b = {
      id: "m-1",
      operationId: "op",
      description: "EU dry run",
      moduleName: "bob",
      target: "dummy",
      platform: "any/any",
      schemaVersion: 1,
      state: "SUCCEEDED",
      stages: [{ id: "core.queue" }],
      warnings: ["debug build"],
      artifact: { filename: "bob.json" },
      values: { greeting: "hi" },
      commands: ["sleep", "hello"],
      connections: [
        {
          endpoint: {
            format: "logos.channel-endpoint.v1",
            name: "edge",
            channel: { module_name: "http", schema_version: 2 },
            params: { base_url: "https://edge.example.com", request_timeout: "40s" },
          },
          values: { method: "POST" },
        },
      ],
      connectionDescriptions: ["the EU front"],
      createdBy: { type: "user", id: "u", name: "ann" },
      createdAt: "2026-10-28T10:00:00Z",
      deadline: "2026-10-28T11:00:00Z",
      log: "x".repeat(70_000),
    } as unknown as BuildRecord
    expect(buildRecordJson(b)).toEqual({
      factory: { module_name: "bob", schema_version: 1 },
      description: "EU dry run",
      target: "dummy",
      platform: "any/any",
      commands: ["sleep", "hello"],
      values: { greeting: "hi" },
      connections: [
        {
          channel: "http",
          name: "edge",
          description: "the EU front",
          settings: { base_url: "https://edge.example.com", request_timeout: "40s" },
          values: { method: "POST" },
        },
      ],
      // A build from before builds had a policy: the defaults.
      failover: DEFAULT_FAILOVER,
    })
  })

  it("lists the payload crypto core generated, when there is one", () => {
    const crypto = { suite: "aes-256-cbc-hmac-sha256", material: { enc_key: "ZW5j", mac_key: "bWFj" } }
    const b = {
      moduleName: "bob", schemaVersion: 1, description: "", target: "dummy", platform: "any/any",
      values: {}, commands: [], connections: [], connectionDescriptions: [], crypto,
    } as unknown as BuildRecord
    expect(buildRecordJson(b).crypto).toEqual(crypto)
    expect("crypto" in buildRecordJson({ ...b, crypto: null })).toBe(false)
  })

  it("writes a bundle build with its inputs and no minion-only keys", () => {
    const b = {
      id: "b-bundle",
      operationId: "op",
      description: "ZIP package",
      moduleName: "archive",
      target: "zip",
      kind: "bundle",
      platform: "windows/amd64",
      schemaVersion: 1,
      state: "SUCCEEDED",
      inputs: [
        { key: "primary", buildId: "11111111-1111-4111-8111-111111111111" },
        { key: "extras", buildId: "22222222-2222-4222-8222-222222222222" },
        { key: "extras", buildId: "33333333-3333-4333-8333-333333333333" },
      ],
      values: { password: "secret" },
      commands: [],
      connections: [],
      connectionDescriptions: [],
    } as unknown as BuildRecord
    expect(buildRecordJson(b)).toEqual({
      factory: { module_name: "archive", schema_version: 1 },
      description: "ZIP package",
      target: "zip",
      platform: "windows/amd64",
      inputs: {
        primary: "11111111-1111-4111-8111-111111111111",
        extras: [
          "22222222-2222-4222-8222-222222222222",
          "33333333-3333-4333-8333-333333333333",
        ],
      },
      values: { password: "secret" },
    })
  })
})

describe("valueRows", () => {
  const fields = [
    field({ key: "greeting", type: "string", default: "hello" }),
    field({ key: "rounds", type: "int" }),
    field({ key: "punches", type: "enum_list", default: [] }),
  ]

  it("lists each field with what the build was given, marking defaults", () => {
    const rows = valueRows(fields, { greeting: "hello", punches: ["jab"], colour: "red" })
    expect(rows.map((r) => [r.key, r.value, r.isDefault, r.field !== null])).toEqual([
      ["greeting", "hello", true, true],
      ["rounds", undefined, false, true],
      ["punches", ["jab"], false, true],
      ["colour", "red", false, false],
    ])
  })

  it("survives values that are not an object", () => {
    expect(valueRows(fields, null).map((r) => r.value)).toEqual([undefined, undefined, undefined])
  })
})

describe("sentNote", () => {
  it("says where the request went and when", () => {
    expect(sentNote("bob-local", "2026-11-11T09:20:00Z")).toMatch(
      /^The factory\.build request core sent to bob-local on \d{4}\.\d{2}\.\d{2} \d{2}:\d{2}:\d{2}, as it went\. Download saves its exact bytes\.$/,
    )
  })

  it("leaves out what it does not know", () => {
    expect(sentNote(null, null)).toBe("The factory.build request core sent, as it went. Download saves its exact bytes.")
  })
})
