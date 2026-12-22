import { DEFAULT_FAILOVER } from "./failover-values"
import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { kindsByName } from "@/components/endpoints/endpoint-values"
import type { BuildSchemaFieldsFragment } from "@/graphql/gql/graphql"
import { formatJson, hintsAt } from "@/lib/json-edit"
import { buildRecordJson, type BuildRecord } from "./build-record"
import { evaluateForm, factoryKindsByName, initialForm } from "./build-values"
import {
  buildJson,
  buildJsonHints,
  buildProblemPointer,
  documentInput,
  formDocument,
  formFromDocument,
  readBuildJson,
  type BuildDocument,
} from "./build-json"

/** One running instance of the kind. */
const running = () => [{ instance: "bob-1", version: "dev", dev: false, schema, schemaVersion: 1, current: true, commands: [] }]

function field(f: Partial<FieldDef> & Pick<FieldDef, "key" | "type">): FieldDef {
  return { label: f.key, order: 0, required: false, ...f } as FieldDef
}

// BOB's build schema (as build-values.test.ts has it), and the HTTP channel.
const schema: BuildSchemaFieldsFragment = {
  version: 1,
  crypto: null,
  failover: false,
  maxTasks: false,
  compression: [],
  errorCodesPerBuild: false,
  persistedSessions: false,
  dynamicCommands: { add: true, remove: true, removePrepare: false },
  factoryCommands: [],
  errorCodes: [],
  fields: [
    field({ key: "greeting", type: "string", default: "hello from BOB", order: 1 }),
    field({ key: "punches", type: "enum_list", order: 2, options: [{ value: "jab" }, { value: "hook" }] }),
    field({ key: "rounds", type: "int", order: 3, min: 1 }),
  ],
  metadata: [],
  channels: [
    {
      moduleName: "http",
      versions: [2],
      kinds: [
        {
          kind: "reverse-call",
          fields: [field({ key: "method", type: "enum", default: "POST", options: [{ value: "GET" }, { value: "POST" }] })],
        },
      ],
    },
  ],
  targets: [
    { id: "dummy", kind: "minion", label: "Dummy", description: null, format: "json", platforms: ["any/any"], platformFrom: null, traits: [], optionalTraits: [], inputs: [], fields: [], metadata: [], channels: [{ moduleName: "http", versions: [2], kinds: ["reverse-call"] }], hasCommandLoader: true, dynamicCommands: { add: true, remove: true, removePrepare: false } },
    {
      id: "service",
      kind: "minion",
      label: "Service",
      description: null,
      format: "exe",
      platforms: ["windows/amd64", "windows/arm64"],
      platformFrom: null,
      traits: [],
      optionalTraits: [],
      inputs: [],
      fields: [
        field({ key: "service_name", type: "string", required: true }),
        // For one of the target's platforms alone.
        field({ key: "tuning", type: "enum", default: "v8", options: [{ value: "v8" }, { value: "v9" }], platforms: ["windows/arm64"] }),
      ],
      metadata: [],
      channels: [{ moduleName: "http", versions: [2], kinds: ["reverse-call"] }],
      hasCommandLoader: false,
      dynamicCommands: { add: false, remove: false, removePrepare: false },
    },
  ],
  commands: [
    { id: "sleep", op: 1, label: "Sleep", description: null, targets: ["dummy", "service"], platforms: [], default: false, required: true, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: [], dynamicRemoveTargets: [], params: [] },
    { id: "hello", op: 2, label: "Say hello", description: "Answers.", targets: ["dummy", "service"], platforms: [], default: true, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: ["dummy"], dynamicRemoveTargets: ["dummy"], params: [] },
    { id: "shell", op: 3, label: "Shell", description: null, targets: ["dummy"], platforms: [], default: false, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: ["dummy"], dynamicRemoveTargets: ["dummy"], params: [] },
  ],
}
const kind = factoryKindsByName([{ moduleName: "bob", instances: running(), schema }]).get("bob")!
const channels = kindsByName([
  {
    moduleName: "http",
    schema: {
      version: 2,
      kinds: [
        {
          kind: "reverse-call",
          fields: [
            field({ key: "base_url", type: "url", required: true, order: 1 }),
            field({ key: "request_timeout", type: "duration", default: "40s", order: 2 }),
          ],
        },
      ],
    },
  },
  { moduleName: "dns", schema: { version: 1, kinds: [{ kind: "reverse-call", fields: [field({ key: "zone", type: "string" })] }] } },
])

const good: BuildDocument = {
  description: "EU dry run",
  target: "dummy",
  platform: "any/any",
  commands: ["sleep", "hello"],
  values: { punches: ["jab"] },
  connections: [
    { moduleName: "http", kind: "", name: "", description: "", settings: { base_url: "https://edge.example.com" }, values: {} },
  ],
  failover: { ...DEFAULT_FAILOVER },
}
const read = (doc: unknown) => readBuildJson(typeof doc === "string" ? doc : JSON.stringify(doc), kind, channels)
const problems = (doc: unknown) => {
  const r = read(doc)
  if (!r.ok) throw new Error(r.message)
  return Object.fromEntries(r.problems.map((p) => [p.path, p.message]))
}
const json = (over: Partial<BuildDocument> = {}) => JSON.parse(buildJson(kind, channels, { ...good, ...over }))

describe("buildJson", () => {
  it("is what createBuild takes, every value listed with the one the build will use", () => {
    expect(json()).toEqual({
      factory: { module_name: "bob", schema_version: 1 },
      description: "EU dry run",
      target: "dummy",
      platform: "any/any",
      commands: ["sleep", "hello"],
      values: { greeting: "hello from BOB", punches: ["jab"], rounds: null },
      connections: [
        {
          channel: "http",
          name: "",
          description: "",
          settings: { base_url: "https://edge.example.com", request_timeout: "40s" },
          values: { method: "POST" },
        },
      ],
      failover: DEFAULT_FAILOVER,
    })
  })

  it("starts a new build at the defaults, from the form", () => {
    const doc = JSON.parse(buildJson(kind, channels, formDocument(kind, channels, initialForm(kind, null, channels))))
    expect(doc.values).toEqual({ greeting: "hello from BOB", punches: [], rounds: null })
    expect(doc.commands).toEqual(["sleep", "hello"])
    expect(doc.connections).toEqual([])
  })
})

describe("readBuildJson", () => {
  it("reads what it wrote back, the defaults left to the server", () => {
    expect(read(buildJson(kind, channels, good))).toEqual({ ok: true, doc: good, problems: [] })
  })

  it("ignores a pasted build's crypto: a new build gets keys of its own", () => {
    const doc = { ...json(), crypto: { suite: "aes-256-cbc-hmac-sha256", material: {} } }
    expect(read(doc)).toEqual({ ok: true, doc: good, problems: [] })
  })

  it("is not a build when it is not a JSON object", () => {
    expect(read('{"target": ').ok).toBe(false)
    expect(read("[]")).toEqual({ ok: false, message: "A build is a JSON object." })
  })

  it("takes empty values for not set, as core does for a build", () => {
    const r = read({ ...json(), values: { greeting: "", punches: [], rounds: null } })
    expect(r.ok && r.doc.values).toEqual({})
  })

  it("marks what the form would, at its place", () => {
    expect(
      problems({
        ...json(),
        description: "",
        platform: "linux/amd64",
        values: { greeting: "hi", punches: ["kick"], rounds: 0 },
        connections: [
          { channel: "http", name: "Edge!", settings: { base_url: "" }, values: { method: "PUT" } },
          { channel: "dns", name: "" },
        ],
      }),
    ).toEqual({
      "/description": "Required",
      "/platform": "Not a platform of dummy: any/any",
      "/values/punches": '"kick" is not one of the allowed options',
      "/values/rounds": "Must be at least 1",
      "/connections/0/name": expect.any(String),
      "/connections/0/settings/base_url": "Required",
      "/connections/0/values/method": "Not one of the allowed options",
      "/connections/1/channel": "This target does not speak dns",
    })
  })

  it("wants a target of the factory, a connection, and names apart", () => {
    expect(problems({ ...json(), target: "drone" })["/target"]).toBe("Not a target of bob: dummy, service")
    expect(problems({ ...json(), connections: [] })["/connections"]).toBe("Add at least one connection")
    const twice = json().connections[0]
    expect(problems({ ...json(), connections: [twice, { ...twice, name: "http-1" }] })["/connections/1/name"]).toBe(
      "Connection 1 is called http-1 too",
    )
  })

  it("refuses keys a build, a connection or a field list does not have", () => {
    const c = json().connections[0]
    expect(
      Object.keys(
        problems({
          ...json(),
          id: "x",
          values: { colour: "red" },
          connections: [{ ...c, retries: 3, settings: { ...c.settings, zone: "z" }, values: { verb: "GET" } }],
        }),
      ).sort(),
    ).toEqual(["/connections/0/retries", "/connections/0/settings/zone", "/connections/0/values/verb", "/id", "/values/colour"])
  })

  it("keeps the factory as it is", () => {
    expect(problems({ ...json(), factory: { module_name: "bob", schema_version: 2 } })).toEqual({
      "/factory": "Must stay this build's factory: bob, schema v1",
    })
  })

  it("checks a target's own values", () => {
    expect(problems({ ...json(), target: "service", platform: "windows/amd64" })).toEqual({
      "/values/service_name": "Required",
    })
  })

  it("takes a value for a field of the build's platform alone", () => {
    const service = { ...json(), target: "service", platform: "windows/arm64", values: { service_name: "svc", tuning: "v9" } }
    const r = read(service)
    expect(r.ok && r.problems).toEqual([])
    expect(r.ok && r.doc.values).toEqual({ service_name: "svc", tuning: "v9" })
    expect(problems({ ...service, platform: "windows/amd64" })).toEqual({ "/values/tuning": "Only for windows/arm64" })
  })

  it("leaves a field of another platform out of the form's JSON", () => {
    const form = { ...initialForm(kind, null, channels), target: "service", platform: "windows/amd64" }
    const withDrafts = formFromDocument(kind, channels, { ...formDocument(kind, channels, form), values: { service_name: "svc", tuning: "v9" } })
    expect(formDocument(kind, channels, withDrafts).values).not.toHaveProperty("tuning")
    // The draft is kept: picked again, the platform finds it.
    expect(formDocument(kind, channels, { ...withDrafts, platform: "windows/arm64" }).values).toMatchObject({ service_name: "svc", tuning: "v9" })
  })

  it("takes the commands the target has, each once, and wants its required ones", () => {
    const r = read({ ...json(), commands: ["sleep", 5, "sleep", "fly", "hello"] })
    expect(r.ok && r.doc.commands).toEqual(["sleep", "hello"])
    expect(r.ok && Object.fromEntries(r.problems.map((p) => [p.path, p.message]))).toEqual({
      "/commands/1": "Must be a command id",
      "/commands/2": "Listed twice",
      "/commands/3": "Not a command of bob",
    })
    const service = { ...json(), target: "service", platform: "windows/amd64", values: { service_name: "svc" } }
    expect(problems({ ...service, commands: ["sleep", "shell"] })).toEqual({ "/commands/1": "Not a command of the service target" })
    expect(problems({ ...json(), commands: ["hello"] })).toEqual({ "/commands": "The dummy target requires sleep" })
    expect(problems({ ...json(), commands: "sleep" })).toEqual({ "/commands": "Must be a list of command ids" })
  })

  it("takes the target's default commands when none are listed", () => {
    const without = json()
    delete without.commands
    for (const doc of [without, { ...json(), commands: null }]) {
      const r = read(doc)
      expect(r.ok && r.doc.commands).toEqual(["sleep", "hello"])
      expect(r.ok && r.problems).toEqual([])
    }
  })
})

describe("persisted_session", () => {
  const persisting = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, persistedSessions: true } }]).get("bob")!
  const readP = (doc: unknown) => readBuildJson(JSON.stringify(doc), persisting, channels)
  const sid = "8fba1ac4-b8e7-46ca-b96e-bdddc9e52906"

  it("writes the choice: false, true or the session's id", () => {
    const write = (persisted: BuildDocument["persisted"]) =>
      JSON.parse(buildJson(persisting, channels, { ...good, persisted })).persisted_session
    expect(write({ kind: "off" })).toBe(false)
    expect(write({ kind: "new" })).toBe(true)
    expect(write({ kind: "same", id: sid })).toBe(sid)
    expect(write(undefined)).toBeUndefined()
  })

  it("reads it back, and refuses anything else", () => {
    const at = (value: unknown) => {
      const r = readP({ ...json(), persisted_session: value })
      if (!r.ok) throw new Error(r.message)
      return { persisted: r.doc.persisted, problems: r.problems.map((p) => p.path) }
    }
    expect(at(true).persisted).toEqual({ kind: "new" })
    expect(at(false).persisted).toEqual({ kind: "off" })
    expect(at(sid.toUpperCase()).persisted).toEqual({ kind: "same", id: sid })
    expect(at("nope").problems).toEqual(["/persisted_session"])
  })

  it("is not for a factory whose minions claim none", () => {
    expect(problems({ ...json(), persisted_session: true })["/persisted_session"]).toMatch(/do not claim/)
  })
})

describe("max_tasks", () => {
  const limited = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, maxTasks: true } }]).get("bob")!
  const readM = (doc: unknown) => readBuildJson(JSON.stringify(doc), limited, channels)

  it("goes in and out of the form, and to createBuild", () => {
    const form = formFromDocument(limited, channels, { ...good, maxTasks: 8 })
    expect(form.maxTasks).toBe("8")
    expect(formDocument(limited, channels, { ...form, maxTasks: "3" }).maxTasks).toBe(3)
    expect(formDocument(limited, channels, { ...form, maxTasks: "lots" }).maxTasks).toBe("lots")
    expect(formFromDocument(limited, channels, good).maxTasks).toBe("5")
    expect(JSON.parse(buildJson(limited, channels, { ...good, maxTasks: 3 })).max_tasks).toBe(3)
    expect(documentInput({ ...good, maxTasks: 3 }).maxTasks).toBe(3)
    expect(documentInput(good).maxTasks).toBeNull()
  })

  it("reads it back, 0 to 64, and refuses anything else", () => {
    const at = (value: unknown) => {
      const r = readM({ ...json(), max_tasks: value })
      if (!r.ok) throw new Error(r.message)
      return { maxTasks: r.doc.maxTasks, problems: r.problems.map((p) => p.path) }
    }
    expect(at(0)).toEqual({ maxTasks: 0, problems: [] })
    expect(at(64).maxTasks).toBe(64)
    expect(at(65).problems).toEqual(["/max_tasks"])
    expect(at(2.5).problems).toEqual(["/max_tasks"])
    expect(at("5").problems).toEqual(["/max_tasks"])
  })

  it("is not for a factory whose minions take no limit", () => {
    expect(problems({ ...json(), max_tasks: 5 })["/max_tasks"]).toMatch(/take no limit/)
    expect(formFromDocument(kind, channels, good).maxTasks).toBe("")
  })
})

describe("compression", () => {
  const packing = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, compression: ["deflate"] } }]).get("bob")!
  const readC = (doc: unknown) => readBuildJson(JSON.stringify(doc), packing, channels)

  it("is on unless turned off, in and out of the form, and to createBuild", () => {
    expect(formFromDocument(packing, channels, good).compression).toBe(true)
    const off = formFromDocument(packing, channels, { ...good, compression: false })
    expect(off.compression).toBe(false)
    expect(formDocument(packing, channels, off).compression).toBe(false)
    expect(JSON.parse(buildJson(packing, channels, { ...good, compression: false })).compression).toBe(false)
    expect(documentInput({ ...good, compression: false }).compression).toBe(false)
    expect(documentInput(good).compression).toBeNull()
  })

  it("reads back true or false, and refuses anything else", () => {
    const at = (value: unknown) => {
      const r = readC({ ...json(), compression: value })
      if (!r.ok) throw new Error(r.message)
      return { compression: r.doc.compression, problems: r.problems.map((p) => p.path) }
    }
    expect(at(false)).toEqual({ compression: false, problems: [] })
    expect(at(true)).toEqual({ compression: true, problems: [] })
    expect(at("deflate").problems).toEqual(["/compression"])
  })

  it("is not for a factory whose minions inflate nothing", () => {
    expect(problems({ ...json(), compression: true })["/compression"]).toMatch(/inflate nothing/)
    expect(formDocument(kind, channels, formFromDocument(kind, channels, good)).compression).toBeUndefined()
  })
})

describe("unique error codes", () => {
  const drawing = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, errorCodesPerBuild: true } }]).get("bob")!
  const readU = (doc: unknown) => readBuildJson(JSON.stringify(doc), drawing, channels)

  it("is on unless turned off, in and out of the form, and to createBuild", () => {
    expect(formFromDocument(drawing, channels, good).uniqueErrorCodes).toBe(true)
    const off = formFromDocument(drawing, channels, { ...good, uniqueErrorCodes: false })
    expect(off.uniqueErrorCodes).toBe(false)
    expect(formDocument(drawing, channels, off).uniqueErrorCodes).toBe(false)
    expect(JSON.parse(buildJson(drawing, channels, { ...good, uniqueErrorCodes: false })).unique_error_codes).toBe(false)
    expect(documentInput({ ...good, uniqueErrorCodes: false }).uniqueErrorCodes).toBe(false)
    expect(documentInput(good).uniqueErrorCodes).toBeNull()
  })

  it("reads back true or false, and refuses anything else", () => {
    const at = (value: unknown) => {
      const r = readU({ ...json(), unique_error_codes: value })
      if (!r.ok) throw new Error(r.message)
      return { uniqueErrorCodes: r.doc.uniqueErrorCodes, problems: r.problems.map((p) => p.path) }
    }
    expect(at(false)).toEqual({ uniqueErrorCodes: false, problems: [] })
    expect(at(true)).toEqual({ uniqueErrorCodes: true, problems: [] })
    expect(at("yes").problems).toEqual(["/unique_error_codes"])
  })

  it("is not for a factory whose minions take no codes per build", () => {
    expect(problems({ ...json(), unique_error_codes: true })["/unique_error_codes"]).toMatch(/no exit codes per build/)
    expect(formDocument(kind, channels, formFromDocument(kind, channels, good)).uniqueErrorCodes).toBeUndefined()
  })
})

describe("a finished build's JSON", () => {
  it("reads back as a new build's, the defaults it holds left to the server", () => {
    const record = {
      description: "EU dry run",
      moduleName: "bob",
      schemaVersion: 1,
      target: "dummy",
      platform: "any/any",
      values: { greeting: "hello from BOB", punches: ["jab"] },
      commands: ["sleep", "hello"],
      connections: [
        {
          endpoint: {
            name: "edge",
            channel: { module_name: "http", schema_version: 2 },
            params: { base_url: "https://edge.example.com", request_timeout: "40s" },
          },
          values: { method: "POST" },
        },
      ],
      connectionDescriptions: [""],
    } as unknown as BuildRecord
    expect(read(formatJson(buildRecordJson(record)))).toEqual({
      ok: true,
      doc: { ...good, connections: [{ ...good.connections[0], name: "edge" }] },
      problems: [],
    })
  })
})

describe("form and document", () => {
  it("carry each other over", () => {
    const form = formFromDocument(kind, channels, good)
    expect(form.drafts.greeting).toEqual({ kind: "text", text: "hello from BOB" }) // its default, filled in
    expect(form.commands).toEqual(["sleep", "hello"])
    // The form holds the required ones whatever the JSON says, in the factory's order.
    expect(formFromDocument(kind, channels, { ...good, commands: ["shell", "hello"] }).commands).toEqual(["sleep", "hello", "shell"])
    expect(formDocument(kind, channels, form)).toEqual({
      ...good,
      commandLoader: true,
      values: { greeting: "hello from BOB", punches: ["jab"] },
      connections: [
        {
          ...good.connections[0],
          settings: { base_url: "https://edge.example.com", request_timeout: "40s" },
          values: { method: "POST" },
        },
      ],
    })
    // What the form would send is what the JSON says.
    expect(evaluateForm(kind, form, channels).input.values).toEqual(good.values)
  })
})

describe("documentInput", () => {
  it("is what createBuild takes: texts trimmed, an unnamed connection named by the server", () => {
    const input = documentInput({
      ...good,
      description: "  EU dry run ",
      connections: [{ ...good.connections[0], name: " ", description: " note " }],
    })
    expect(input).toEqual({
      description: "EU dry run",
      target: "dummy",
      platform: "any/any",
      values: { punches: ["jab"] },
      commands: ["sleep", "hello"],
      connections: [
        {
          moduleName: "http",
          kind: null,
          name: null,
          description: "note",
          settings: { base_url: "https://edge.example.com" },
          values: {},
          failover: null,
        },
      ],
      failover: DEFAULT_FAILOVER,
      maxTasks: null,
      compression: null,
      uniqueErrorCodes: null,
      commandLoader: null,
    })
  })
})

describe("buildProblemPointer", () => {
  it("places the form's and core's problem keys in the document", () => {
    expect(buildProblemPointer("description")).toBe("/description")
    expect(buildProblemPointer("values.greeting")).toBe("/values/greeting")
    expect(buildProblemPointer("commands")).toBe("/commands")
    expect(buildProblemPointer("commands[3]")).toBe("/commands/3")
    expect(buildProblemPointer("connections")).toBe("/connections")
    expect(buildProblemPointer("connections[2]")).toBe("/connections/2")
    expect(buildProblemPointer("connections[0].name")).toBe("/connections/0/name")
    expect(buildProblemPointer("connections[1].settings.base_url")).toBe("/connections/1/settings/base_url")
    expect(buildProblemPointer("connections[1].values.method")).toBe("/connections/1/values/method")
    expect(buildProblemPointer("failover.fail_for")).toBe("/failover/fail_for")
    expect(buildProblemPointer("connections[1].failover.fail_after")).toBe("/connections/1/failover/fail_after")
    expect(buildProblemPointer("")).toBe("")
  })
})

describe("buildJsonHints", () => {
  const hints = buildJsonHints(kind, channels, "dummy", [{ moduleName: "http", kind: "" }])

  it("offers the build's keys, its targets and the target's platforms", () => {
    expect(hints[""].map((h) => h.key)).toEqual([
      "description",
      "target",
      "platform",
      "commands",
      "values",
      "connections",
      "failover",
      "command_loader",
    ])
    expect(hints[""].find((h) => h.key === "commands")!.items).toEqual([
      { value: "sleep", detail: "Sleep, required", info: undefined },
      { value: "hello", detail: "Say hello", info: "Answers." },
      { value: "shell", detail: "Shell", info: undefined },
    ])
    expect(hints[""].find((h) => h.key === "target")!.values).toEqual(["dummy", "service"])
    expect(hints[""].find((h) => h.key === "platform")!.values).toEqual(["any/any"])
    expect(hints["/values"].map((h) => h.key)).toEqual(["greeting", "punches", "rounds"])
  })

  it("offers any connection's keys, and each one's settings by its channel", () => {
    expect(hintsAt(hints, "/connections/5")!.map((h) => h.key)).toEqual([
      "channel",
      "kind",
      "name",
      "description",
      "settings",
      "values",
      "failover",
    ])
    expect(hintsAt(hints, "/connections/0")!.find((h) => h.key === "channel")!.values).toEqual(["http"])
    expect(hints["/connections/0/settings"].map((h) => h.key)).toEqual(["base_url", "request_timeout"])
    expect(hints["/connections/0/values"].map((h) => h.key)).toEqual(["method"])
  })
})

describe("a command for some platforms", () => {
  // hello on windows/amd64 alone (docs: contracts/minion-build, Commands
  // for some platforms).
  const onSome = factoryKindsByName([
    { moduleName: "bob", instances: running(), schema: { ...schema, commands: schema.commands.map((c) => (c.id === "hello" ? { ...c, platforms: ["windows/amd64"] } : c)) } },
  ]).get("bob")!
  const service = { ...json(), target: "service", values: { service_name: "svc" }, commands: ["sleep", "hello"] }
  const commandProblems = (doc: unknown) => {
    const r = readBuildJson(JSON.stringify(doc), onSome, channels)
    return r.ok ? Object.fromEntries(r.problems.filter((p) => p.path.startsWith("/commands")).map((p) => [p.path, p.message])) : null
  }

  it("is a problem on another platform, and listed with its platforms", () => {
    expect(commandProblems({ ...service, platform: "windows/arm64" })).toEqual({ "/commands/1": "Only for windows/amd64" })
    expect(commandProblems({ ...service, platform: "windows/amd64" })).toEqual({})
    const hello = buildJsonHints(onSome, channels, "service", [])[""]
      ?.find((h) => h.key === "commands")
      ?.items?.find((i) => i.value === "hello")
    expect(hello?.detail).toBe("Say hello, only for windows/amd64")
  })
})

describe("bundle build JSON", () => {
  const BUILD_A = "11111111-1111-4111-8111-111111111111"
  const bundleSchema: BuildSchemaFieldsFragment = {
    version: 1,
    crypto: null,
    failover: false,
    maxTasks: false,
    compression: [],
    errorCodesPerBuild: false,
    persistedSessions: false,
    dynamicCommands: { add: false, remove: false, removePrepare: false },
    factoryCommands: [],
    errorCodes: [],
    fields: [],
    metadata: [],
    channels: [],
    commands: [],
    targets: [
      {
        id: "zip",
        kind: "bundle",
        label: "ZIP",
        description: null,
        format: "zip",
        platforms: ["any/any"],
        platformFrom: null,
        traits: [],
        optionalTraits: [],
        inputs: [
          { key: "primary", label: "Primary", description: null, required: true, multiple: false, maxItems: 0, allowFiles: true, requireBuildFilename: false, acceptFiles: [".bin"], maxFileSize: 0, fileMetadata: [field({ key: "entry_offset", type: "int", required: true })], accepts: null },
          { key: "extras", label: "Extras", description: null, required: false, multiple: true, maxItems: 4, allowFiles: true, requireBuildFilename: false, acceptFiles: [], maxFileSize: 0, fileMetadata: [], accepts: null },
        ],
        fields: [field({ key: "password", type: "string", default: "" })],
        metadata: [],
        channels: [],
        hasCommandLoader: false,
        dynamicCommands: { add: false, remove: false, removePrepare: false },
      },
    ],
  }
  const archiveKind = factoryKindsByName([
    {
      moduleName: "archive",
      instances: [{ instance: "archive-1", version: "1.0.0", dev: false, schema: bundleSchema, schemaVersion: 1, current: true, commands: [] }],
      schema: bundleSchema,
    },
  ]).get("archive")!

  it("writes and reads bundle JSON with inputs and refuses minion-only keys", () => {
    const form = initialForm(
      archiveKind,
      { description: "Release ZIP", target: "zip", platform: "any/any", inputs: { primary: [BUILD_A] }, values: { password: "pw" } },
      new Map(),
    )
    const doc = formDocument(archiveKind, new Map(), form)
    const text = buildJson(archiveKind, new Map(), doc)
    expect(JSON.parse(text)).toEqual({
      factory: { module_name: "archive", schema_version: 1 },
      description: "Release ZIP",
      target: "zip",
      platform: "any/any",
      inputs: { primary: BUILD_A },
      values: { password: "pw" },
    })

    const r = readBuildJson(text, archiveKind, new Map())
    expect(r.ok && r.problems).toEqual([])
    if (r.ok) {
      expect(documentInput(r.doc, archiveKind)).toEqual({
        description: "Release ZIP",
        target: "zip",
        platform: "any/any",
        values: { password: "pw" },
        inputs: { primary: BUILD_A },
        commands: null,
        connections: null,
        failover: null,
        maxTasks: null,
        compression: null,
        uniqueErrorCodes: null,
        commandLoader: null,
      })
    }

    const bad = readBuildJson(
      JSON.stringify({
        ...JSON.parse(text),
        commands: ["sleep"],
        connections: [{ channel: "http" }],
      }),
      archiveKind,
      new Map(),
    )
    expect(bad.ok && bad.problems.map((p) => p.path)).toEqual(["/commands", "/connections"])
    expect(buildProblemPointer("inputs.primary")).toBe("/inputs/primary")
    expect(buildProblemPointer("inputs.extras[2]")).toBe("/inputs/extras/2")
    expect(buildProblemPointer("inputs.primary.metadata.entry_offset")).toBe("/inputs/primary/metadata/entry_offset")

    const FILE_ID = "99999999-9999-4999-8999-999999999999"
    const fileJson = readBuildJson(
      JSON.stringify({
        factory: { module_name: "archive", schema_version: 1 },
        description: "File ZIP",
        target: "zip",
        platform: "any/any",
        inputs: {
          primary: { file_id: FILE_ID, metadata: { entry_offset: 32 } },
          extras: [BUILD_A, { file_id: FILE_ID }],
        },
        values: {},
      }),
      archiveKind,
      new Map(),
    )
    expect(fileJson.ok && fileJson.problems).toEqual([])
    if (fileJson.ok) {
      expect(documentInput(fileJson.doc, archiveKind).inputs).toEqual({
        primary: { file_id: FILE_ID, metadata: { entry_offset: 32 } },
        extras: [BUILD_A, { file_id: FILE_ID }],
      })
    }
  })

  it("round-trips command_loader: false on targets with a loader and rejects it on targets without one", () => {
    const disabled = readBuildJson(
      JSON.stringify({
        factory: { module_name: "bob", schema_version: 1 },
        description: "Static dummy",
        target: "dummy",
        platform: "any/any",
        command_loader: false,
        commands: ["sleep", "hello"],
        values: {},
        connections: [{ channel: "http", kind: "reverse-call", settings: { base_url: "https://a.example" } }],
      }),
      kind,
      channels,
    )
    expect(disabled.ok && disabled.problems).toEqual([])
    if (disabled.ok) {
      expect(documentInput(disabled.doc, kind).commandLoader).toBe(false)
    }

    const unsupported = readBuildJson(
      JSON.stringify({
        factory: { module_name: "bob", schema_version: 1 },
        description: "Service with loader flag",
        target: "service",
        platform: "windows/amd64",
        command_loader: true,
        commands: ["sleep"],
        values: { service_name: "svc" },
        connections: [{ channel: "http", kind: "reverse-call", settings: { base_url: "https://a.example" } }],
      }),
      kind,
      channels,
    )
    expect(unsupported.ok && unsupported.problems.map((p) => p.path)).toEqual(["/command_loader"])
  })
})


