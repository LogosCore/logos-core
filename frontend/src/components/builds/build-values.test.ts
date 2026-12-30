import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { kindsByName } from "@/components/endpoints/endpoint-values"
import type { BuildSchemaFieldsFragment } from "@/graphql/gql/graphql"
import { DEFAULT_FAILOVER } from "./failover-values"
import { connectionOfDraft, draftOfConnection, readConnectionJSON } from "./connection-value"
import {
  acceptsSummary,
  acceptText,
  artifactMatchesAccepts,
  buildConnectionRows,
  buildPlatformFilterOptions,
  buildTargetFilterOptions,
  channelUnusable,
  compatibleBundleTargets,
  connectionDraft,
  connectionNames,
  currentStage,
  defaultCommands,
  draftsFor,
  endpointFromConnection,
  evaluateFields,
  evaluateForm,
  factoryKindsByName,
  schemaFor,
  fileFits,
  fillFromEndpoint,
  initialForm,
  move,
  pickedCommands,
  platformLabel,
  settingsSummary,
  sourceFromBuild,
  sourceFromBundle,
  stageDuration,
  targetCommands,
  targetFields,
  usedBy,
  withInput,
  withKind,
  withPlatform,
  withTarget,
  withoutUsersOf,
  type BuildForm,
  type CandidateBuild,
  type FactoryKind,
  onPlatform,
} from "./build-values"

/** One running instance of the kind. */
const running = () => [{ instance: "bob-1", version: "dev", dev: false, schema, schemaVersion: 1, current: true, commands: [] }]

function field(f: Partial<FieldDef> & Pick<FieldDef, "key" | "type">): FieldDef {
  return { label: f.key, order: 0, required: false, ...f } as FieldDef
}

// BOB's build schema, plus a second target with a required field, and
// commands of each kind: required, default, picked, one target's only.
const schema: BuildSchemaFieldsFragment = {
  version: 1,
  crypto: null,
  failover: false,
  maxTasks: false,
  compression: [],
  persistedSessions: false,
  errorCodesPerBuild: true,
  dynamicCommands: { add: true, remove: true, removePrepare: false },
  factoryCommands: [],
  errorCodes: [
    { code: 5, label: "No connection it can use", description: null, fixed: false },
    { code: 3, label: "Its config does not read", description: "Build it again.", fixed: false },
    { code: 2, label: "Crashed", description: null, fixed: true },
  ],
  fields: [
    field({ key: "greeting", type: "string", default: "hello from BOB", order: 1 }),
    field({ key: "kill_date", type: "datetime", order: 2 }),
    field({ key: "punches", type: "enum_list", order: 3, options: [{ value: "jab" }, { value: "hook" }] }),
    field({ key: "badge", type: "file", order: 4, accept: ["image/*"], maxSize: 1024 }),
    field({ key: "token", type: "secret", order: 5 }),
  ],
  metadata: [],
  channels: [
    {
      moduleName: "http",
      versions: [2],
      kinds: [
        {
          kind: "reverse-call",
          fields: [
            field({ key: "method", type: "enum", default: "POST", options: [{ value: "GET" }, { value: "POST" }] }),
            field({ key: "path_prefix", type: "string", default: "/", pattern: "^/" }),
          ],
        },
        { kind: "reverse-persistent", fields: [field({ key: "path_prefix", type: "string", default: "/ws", pattern: "^/" })] },
      ],
    },
  ],
  targets: [
    {
      id: "dummy",
      kind: "minion",
      label: "Dummy minion",
      description: null,
      format: "json",
      platforms: ["any/any"],
      platformFrom: null,
      traits: [],
      optionalTraits: [],
      inputs: [],
      fields: [],
      metadata: [],
      channels: [{ moduleName: "http", versions: [2], kinds: ["reverse-call", "reverse-persistent"] }],
      hasCommandLoader: true,
      dynamicCommands: { add: true, remove: true, removePrepare: false },
    },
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
      fields: [field({ key: "service_name", type: "string", required: true })],
      metadata: [],
      channels: [{ moduleName: "http", versions: [2], kinds: ["reverse-call"] }],
      hasCommandLoader: false,
      dynamicCommands: { add: false, remove: false, removePrepare: false },
    },
  ],
  commands: [
    {
      id: "sleep",
      op: 1,
      label: "Sleep",
      description: null,
     
      targets: ["dummy", "service"],
      platforms: [],
      default: false,
      required: true,
      legacy: false,
      action: null,
      kinds: [],
      composite: false,
      uses: [],
      dynamicAddTargets: [],
      dynamicRemoveTargets: [],
      params: [field({ key: "jitter", type: "int", order: 2 }), field({ key: "interval", type: "duration", order: 1 })],
    },
    { id: "hello", op: 2, label: "Say hello", description: "Answers.", targets: ["dummy", "service"], platforms: [], default: true, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: ["dummy"], dynamicRemoveTargets: ["dummy"], params: [] },
    { id: "ls", op: 3, label: "List", description: null, targets: ["dummy", "service"], platforms: [], default: false, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: ["dummy"], dynamicRemoveTargets: ["dummy"], params: [] },
    { id: "shell", op: 4, label: "Shell", description: null, targets: ["dummy"], platforms: [], default: true, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: ["dummy"], dynamicRemoveTargets: ["dummy"], params: [] },
    { id: "stop", op: 5, label: "Stop the service", description: null, targets: ["service"], platforms: [], default: true, required: false, legacy: false, action: null, kinds: [], composite: false, uses: [], dynamicAddTargets: [], dynamicRemoveTargets: [], params: [] },
  ],
}

const kind = factoryKindsByName([{ moduleName: "bob", instances: running(), schema }]).get("bob")!

// The HTTP channel's connection settings; BOB's minions do not speak dns.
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
            field({ key: "token", type: "secret", order: 3 }),
          ],
        },
        {
          kind: "reverse-persistent",
          fields: [
            field({ key: "base_url", type: "url", required: true, order: 1 }),
            field({ key: "ws_reconnect_backoff", type: "duration", default: "1m", order: 2 }),
          ],
        },
      ],
    },
  },
  { moduleName: "dns", schema: { version: 1, kinds: [{ kind: "reverse-call", fields: [field({ key: "zone", type: "string" })] }] } },
])
const http = channels.get("http")!

/** A blank connection through channel moduleName, with settings and parameters typed in. */
function connection(
  moduleName: string,
  typed: { name?: string; description?: string; settings?: Record<string, string>; params?: Record<string, string> } = {},
) {
  const c = connectionDraft(
    kind,
    channels.get(moduleName),
    { moduleName, name: typed.name, description: typed.description },
    kind.targets[0],
  )
  for (const [k, text] of Object.entries(typed.settings ?? {})) c.settings[k] = { kind: "text", text }
  for (const [k, text] of Object.entries(typed.params ?? {})) c.drafts[k] = { kind: "text", text }
  return c
}

const edge = { settings: { base_url: "https://edge.example.com" } }

describe("fileFits", () => {
  const f = field({ key: "icon", type: "file", accept: [".ico", "image/*"], maxSize: 100 })
  it("matches extensions and media types like the server", () => {
    expect(fileFits(f, { name: "APP.ICO", size: 10 })).toBeNull()
    expect(fileFits(f, { name: "logo", size: 10, mediaType: "image/png; charset=binary" })).toBeNull()
    expect(fileFits(f, { name: "app.exe", size: 10, mediaType: "application/octet-stream" })).toMatch(/must be/i)
    expect(fileFits(f, { name: "app.ico", size: 101 })).toMatch(/larger/i)
    expect(fileFits(field({ key: "any", type: "file" }), { name: "x.bin", size: 1e9 })).toBeNull()
  })
  it("says what a field takes", () => {
    expect(acceptText(f)).toBe(".ico, image/* · up to 100 B")
    expect(acceptText(field({ key: "any", type: "file" }))).toBe("Any file")
  })
})

describe("factoryKindsByName", () => {
  it("sorts fields and edits secrets as text", () => {
    expect(kind.fields.map((f) => f.key)).toEqual(["greeting", "kill_date", "punches", "badge", "token"])
    expect(kind.fields.find((f) => f.key === "token")?.type).toBe("string")
    expect(kind.channelFields.get("http")?.get("reverse-call")?.map((f) => f.key)).toEqual(["method", "path_prefix"])
    expect(kind.channelFields.get("http")?.get("reverse-persistent")?.map((f) => f.key)).toEqual(["path_prefix"])
  })

  it("keeps the error codes in the factory's order, the fixed ones marked", () => {
    expect(kind.errorCodesPerBuild).toBe(true)
    expect(kind.errorCodes).toEqual([
      { code: 5, label: "No connection it can use", description: null, fixed: false },
      { code: 3, label: "Its config does not read", description: "Build it again.", fixed: false },
      { code: 2, label: "Crashed", description: null, fixed: true },
    ])
  })

  it("keeps the commands in the factory's order, their params sorted", () => {
    expect(kind.commands.map((c) => c.id)).toEqual(["sleep", "hello", "ls", "shell", "stop"])
    expect(kind.commands[0].params.map((f) => f.key)).toEqual(["interval", "jitter"])
  })
})

describe("commands", () => {
  const dummy = kind.targets[0]
  const service = kind.targets[1]

  it("are a target's", () => {
    expect(targetCommands(kind, dummy).map((c) => c.id)).toEqual(["sleep", "hello", "ls", "shell"])
    expect(targetCommands(kind, service).map((c) => c.id)).toEqual(["sleep", "hello", "ls", "stop"])
    expect(targetCommands(kind, undefined)).toEqual([])
  })

  it("picked keep to the target's, required ones added, in the factory's order", () => {
    expect(pickedCommands(kind, dummy, ["shell", "ls", "stop", "nope"])).toEqual(["sleep", "ls", "shell"])
    expect(pickedCommands(kind, service, [])).toEqual(["sleep"])
  })

  it("leave a legacy one out, and pick the commands of its action in its place", () => {
    const cmd = (id: string, op: number, action: string | null, legacy = false) => ({
      ...kind.commands[1],
      id,
      op,
      label: id,
      targets: ["dummy"],
      platforms: [],
      default: false,
      legacy,
      action,
    })
    const renamed = {
      ...kind,
      commands: [...kind.commands, cmd("switch", 12, "switch_connection", true), cmd("switch_connection", 22, "switch_connection"), cmd("dir", 6, null, true)],
    }
    expect(targetCommands(renamed, dummy).map((c) => c.id)).not.toContain("switch")
    expect(pickedCommands(renamed, dummy, ["ls", "switch", "dir"])).toEqual(["sleep", "ls", "switch_connection"])
  })

  it("start as the target's defaults, or as the build again's picks", () => {
    expect(initialForm(kind, null, channels).commands).toEqual(["sleep", "hello", "shell"])
    expect(initialForm(kind, { target: "dummy", commands: ["ls"] }, channels).commands).toEqual(["sleep", "ls"])
    expect(initialForm(kind, { target: "service", commands: null }, channels).commands).toEqual(["sleep", "hello", "stop"])
  })

  it("keep their picks across targets that share them; the new target's others start as its defaults", () => {
    const form = initialForm(kind, null, channels)
    form.commands = ["sleep", "ls", "shell"] // hello unpicked
    expect(withTarget(kind, form, "service").commands).toEqual(["sleep", "ls", "stop"])
    expect(withTarget(kind, withTarget(kind, form, "service"), "dummy").commands).toEqual(["sleep", "ls", "shell"])
  })

  it("must hold the target's required ones", () => {
    const form = initialForm(kind, null, channels)
    form.commands = ["hello"]
    expect(evaluateForm(kind, form, channels).errors.commands).toBe("The dummy target requires sleep")
  })

  // archive uses ls and hello; bundle, with no op of its own, uses archive.
  const composites: FactoryKind = {
    ...kind,
    commands: [
      ...kind.commands,
      { id: "archive", op: 40, label: "Archive", description: null, targets: ["dummy"], platforms: [], default: false, required: false, legacy: false, action: null, kinds: [], composite: true, uses: ["ls", "hello"], params: [] },
      { id: "bundle", op: 0, label: "Bundle", description: null, targets: ["dummy"], platforms: [], default: false, required: false, legacy: false, action: null, kinds: [], composite: true, uses: ["archive"], params: [] },
    ],
  }

  it("picked with what a composite among them uses, in turn too, as core picks them", () => {
    expect(pickedCommands(composites, dummy, ["archive"])).toEqual(["sleep", "hello", "ls", "archive"])
    expect(pickedCommands(composites, dummy, ["bundle"])).toEqual(["sleep", "hello", "ls", "archive", "bundle"])
    expect(pickedCommands(composites, dummy, ["shell"])).toEqual(["sleep", "shell"])
  })

  it("used by the composites picked stay picked while they are", () => {
    const used = usedBy(targetCommands(composites, dummy), ["bundle", "archive", "shell"])
    expect(used.get("archive")).toEqual(["bundle"])
    expect(used.get("ls")).toEqual(["bundle", "archive"])
    expect(used.get("hello")).toEqual(["bundle", "archive"])
    expect(used.has("shell")).toBe(false)
    expect(usedBy(targetCommands(composites, dummy), ["shell", "ls"]).size).toBe(0)
  })

  it("taken out take out the composites picked that use them, in turn too; a composite taken out leaves what it uses", () => {
    const commands = targetCommands(composites, dummy)
    const before = pickedCommands(composites, dummy, ["bundle", "shell"])
    expect(before).toEqual(["sleep", "hello", "ls", "shell", "archive", "bundle"])
    const without = (...ids: string[]) => before.filter((id) => !ids.includes(id))
    // ls out: archive uses it, and bundle uses archive.
    expect(withoutUsersOf(commands, before, without("ls"))).toEqual(without("ls", "archive", "bundle"))
    // archive out: bundle goes; ls and hello stay.
    expect(withoutUsersOf(commands, before, without("archive"))).toEqual(without("archive", "bundle"))
    // bundle out: what it uses stays.
    expect(withoutUsersOf(commands, before, without("bundle"))).toEqual(without("bundle"))
    // shell out, used by none: alone.
    expect(withoutUsersOf(commands, before, without("shell"))).toEqual(without("shell"))
    // Something added: nothing taken out.
    expect(withoutUsersOf(commands, ["sleep"], ["sleep", "ls"])).toEqual(["sleep", "ls"])
  })

  it("picked again in a build made again: a composite with no op is in no build's commands, but its sessions have it", () => {
    // The form sends bundle among the picks; core keeps what it uses, as
    // bundle builds nothing (the protocol's PickCommands).
    const picked = pickedCommands(composites, dummy, ["bundle"])
    const built = picked.filter((id) => id !== "bundle")
    const again = (commands: string[]) =>
      initialForm(composites, sourceFromBuild(composites, { target: "dummy", platform: "any/any", commands }, channels), channels).commands
    expect(again(built)).toEqual(picked)
    // A build without all that bundle uses has no bundle: its sessions have none.
    expect(again(["sleep", "hello", "ls"])).toEqual(["sleep", "hello", "ls"])
  })
})

describe("channelUnusable", () => {
  const dummy = kind.targets[0]
  it("takes the channels the target speaks, at a version it reads", () => {
    expect(channelUnusable(dummy, "http", channels)).toBeNull()
    expect(channelUnusable(dummy, "dns", channels)).toMatch(/does not speak dns/)
    expect(channelUnusable(dummy, "smtp", channels)).toMatch(/no smtp channel/i)
    expect(channelUnusable(undefined, "http", channels)).toMatch(/pick a target/i)
    const v3 = new Map([["http", { ...http, version: 3 }]])
    expect(channelUnusable(dummy, "http", v3)).toMatch(/settings v3; this factory reads v2/)
  })
})

describe("the build form", () => {
  it("starts from the first target and its only platform", () => {
    const form = initialForm(kind, null, channels)
    expect(form.target).toBe("dummy")
    expect(form.platform).toBe("any/any")
    expect(Object.keys(form.drafts)).toEqual(["greeting", "kill_date", "punches", "badge", "token"])
    expect(form.connections).toEqual([])
    expect(form.description).toBe("")
  })

  it("submits set values and settings, defaults left to the server", () => {
    const form = initialForm(kind, null, channels)
    form.description = " EU front dry run "
    form.drafts.punches = { kind: "set", values: ["hook", "jab"] }
    form.drafts.badge = { kind: "file", id: "file-1" }
    form.connections = [
      connection("http", {
        name: " edge ",
        description: " EU front ",
        settings: { base_url: "https://edge.example.com", token: "s3cret" },
        params: { path_prefix: "/cdn/" },
      }),
      connection("http", { ...edge, description: "  " }),
    ]
    const { input, errors } = evaluateForm(kind, form, channels)
    expect(errors).toEqual({})
    expect(input).toEqual({
      description: "EU front dry run",
      target: "dummy",
      platform: "any/any",
      values: { punches: ["jab", "hook"], badge: "file-1" },
      commands: ["sleep", "hello", "shell"],
      connections: [
        {
          moduleName: "http",
          kind: null,
          name: "edge",
          description: "EU front",
          settings: { base_url: "https://edge.example.com", token: "s3cret" },
          values: { path_prefix: "/cdn/" },
          failover: null,
        },
        {
          moduleName: "http",
          kind: null,
          name: null,
          description: null,
          settings: { base_url: "https://edge.example.com" },
          values: {},
          failover: null,
        },
      ],
      failover: DEFAULT_FAILOVER,
      maxTasks: null,
      compression: null,
      uniqueErrorCodes: true,
      commandLoader: true,
    })
  })

  it("enables commandLoader by default on targets with a loader, allows disabling it, and omits it on targets without one", () => {
    const form = initialForm(kind, null, channels)
    expect(form.commandLoader).toBe(true)
    expect(evaluateForm(kind, form, channels).input.commandLoader).toBe(true)
    expect(evaluateForm(kind, { ...form, commandLoader: false }, channels).input.commandLoader).toBe(false)
    const serviceForm = initialForm(kind, { target: "service" }, channels)
    expect(evaluateForm(kind, serviceForm, channels).input.commandLoader).toBeNull()
  })

  it("draws unique error codes by default where the factory's minions take them, and says off", () => {
    const form = initialForm(kind, null, channels)
    expect(form.uniqueErrorCodes).toBe(true)
    expect(evaluateForm(kind, form, channels).input.uniqueErrorCodes).toBe(true)
    expect(evaluateForm(kind, { ...form, uniqueErrorCodes: false }, channels).input.uniqueErrorCodes).toBe(false)
    const declared = factoryKindsByName([
      { moduleName: "bob", instances: running(), schema: { ...schema, errorCodesPerBuild: false } },
    ]).get("bob")!
    expect(evaluateForm(declared, { ...form, uniqueErrorCodes: false }, channels).input.uniqueErrorCodes).toBeNull()
  })

  it("packs by default where the factory's minions inflate, and says off", () => {
    const packing = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, compression: ["deflate"] } }]).get("bob")!
    const form = initialForm(packing, null, channels)
    expect(form.compression).toBe(true)
    expect(evaluateForm(packing, form, channels).input.compression).toBe(true)
    expect(evaluateForm(packing, { ...form, compression: false }, channels).input.compression).toBe(false)
    expect(evaluateForm(kind, { ...form, compression: false }, channels).input.compression).toBeNull()
  })

  it("keys errors like the server's problems", () => {
    let form = initialForm(kind, null, channels)
    form = withTarget(kind, form, "service")
    form.connections = [
      connection("http", { name: "Edge Node", settings: { base_url: "edge", request_timeout: "soon" }, params: { path_prefix: "cdn" } }),
      connection("dns"),
    ]
    form.drafts.kill_date = { kind: "text", text: "not a date" }
    const { errors } = evaluateForm(kind, form, channels)
    expect(errors).toMatchObject({
      description: "Required",
      platform: "Pick a platform",
      "values.service_name": "Required",
      "values.kill_date": "Not a date and time",
      "connections[0].name": expect.stringMatching(/lowercase letters/i),
      "connections[0].settings.base_url": "Must be a valid URL",
      "connections[0].settings.request_timeout": expect.stringMatching(/invalid duration/i),
      "connections[0].values.path_prefix": "Must match ^/",
      "connections[1]": "This target does not speak dns",
    })
    expect(Object.keys(errors)).toHaveLength(9)
  })

  it("wants connection names unique, the server's defaults counted", () => {
    const form = initialForm(kind, null, channels)
    form.description = "dry run"
    form.connections = [connection("http", { ...edge, name: "edge" }), connection("http", { ...edge, name: "edge" })]
    expect(evaluateForm(kind, form, channels).errors).toEqual({ "connections[1].name": "Connection 1 is called edge too" })
    form.connections = [connection("http", { ...edge, name: "http-2" }), connection("http", edge)]
    expect(evaluateForm(kind, form, channels).errors).toEqual({ "connections[1].name": "Connection 1 is called http-2 too" })
  })

  it("needs a description, a connection, and every required value and setting", () => {
    const form = initialForm(kind, null, channels)
    form.description = "  "
    expect(evaluateForm(kind, form, channels).errors).toEqual({ description: "Required", connections: "Add at least one connection" })
    form.description = "dry run"
    form.connections = [connection("http")]
    expect(evaluateForm(kind, form, channels).errors).toEqual({ "connections[0].settings.base_url": "Required" })
  })

  it("keeps values that carry over to another target", () => {
    const form = initialForm(kind, null, channels)
    form.drafts.greeting = { kind: "text", text: "hi" }
    const service = withTarget(kind, form, "service")
    expect(service.drafts.greeting).toEqual({ kind: "text", text: "hi" })
    expect(service.drafts.service_name).toEqual({ kind: "text", text: "" })
    expect(service.platform).toBe("") // two platforms: the user picks
  })

  it("fills in from an earlier build's settings", () => {
    const form = initialForm(
      kind,
      {
        description: "WinTelemetry for the dry run",
        target: "service",
        platform: "windows/arm64",
        values: { service_name: "WinTelemetry", kill_date: "2027-01-31T00:00:00Z", punches: ["jab"] },
        connections: [
          {
            moduleName: "http",
            name: "edge",
            description: "EU front",
            schemaVersion: 1,
            settings: { base_url: "https://edge.example.com" },
            values: { method: "GET" },
          },
        ],
      },
      channels,
    )
    expect(form.platform).toBe("windows/arm64")
    expect(form.description).toBe("WinTelemetry for the dry run")
    expect(form.drafts.punches).toEqual({ kind: "set", values: ["jab"] })
    const c = form.connections[0]
    expect(c.name).toBe("edge")
    expect(c.settings.base_url).toEqual({ kind: "text", text: "https://edge.example.com" })
    expect(c.drafts.method).toEqual({ kind: "text", text: "GET" })
    expect(c.notes).toEqual(["Saved for http settings v1; the channel is at v2. Check the settings."])
    const { input, errors } = evaluateForm(kind, form, channels)
    expect(errors).toEqual({})
    expect(input.values.kill_date).toBe("2027-01-31T00:00:00Z")
    expect(c.described).toBe(true)
    expect(input.connections![0]).toEqual({
      moduleName: "http",
      kind: null,
      name: "edge",
      description: "EU front",
      settings: { base_url: "https://edge.example.com" },
      values: { method: "GET" },
      failover: null,
    })
  })
})

describe("fillFromEndpoint", () => {
  const eu = {
    name: "EU front",
    slug: "eu",
    kind: "reverse-call",
    values: { base_url: "https://eu.example.com", request_timeout: "10s", gone: true },
  }
  const us = { name: "US front", slug: "us", kind: "reverse-call", values: { base_url: "https://us.example.com" } }

  it("names the connection after the endpoint's slug, until the operator names it, and copies its settings", () => {
    const c = fillFromEndpoint(connection("http", { settings: { token: "typed" } }), http, kind, eu)
    expect(c.name).toBe("eu")
    expect(c.named).toBe(false)
    // What the card says it was filled from: the endpoint's name, any text.
    expect(c.filledFrom).toBe("EU front")
    expect(c.settings).toEqual({
      base_url: { kind: "text", text: "https://eu.example.com" },
      request_timeout: { kind: "text", text: "10s" },
      token: { kind: "text", text: "" },
    })
    expect(fillFromEndpoint(c, http, kind, us).name).toBe("us")
    expect(fillFromEndpoint({ ...c, name: "primary", named: true }, http, kind, us).name).toBe("primary")
    // An earlier build's own name counts as the operator's.
    expect(fillFromEndpoint(connection("http", { name: "primary" }), http, kind, us).name).toBe("primary")
  })

  it("gives the endpoint's name free of the other connections'", () => {
    const blank = connection("http")
    expect(fillFromEndpoint(blank, http, kind, eu, ["eu", "eu-2", "http-1"]).name).toBe("eu-3")
    expect(fillFromEndpoint(blank, http, kind, eu, ["us"]).name).toBe("eu")
    expect(connectionNames([connection("http", { name: " eu " }), connection("http"), connection("dns")])).toEqual([
      "eu",
      "http-2",
      "dns-3",
    ])
  })

  it("copies the endpoint's description, until the operator writes one", () => {
    const c = fillFromEndpoint(connection("http"), http, kind, { ...eu, description: "EU front" })
    expect(c.description).toBe("EU front")
    expect(c.described).toBe(false)
    expect(fillFromEndpoint(c, http, kind, us).description).toBe("")
    expect(fillFromEndpoint({ ...c, description: "mine", described: true }, http, kind, us).description).toBe("mine")
    expect(fillFromEndpoint(connection("http", { description: "kept" }), http, kind, eu).description).toBe("kept")
  })

  it("leaves the factory's parameters and drops old notes", () => {
    const c = { ...connection("http", { params: { method: "GET" } }), notes: ["Saved for v1"] }
    const filled = fillFromEndpoint(c, http, kind, us)
    expect(filled.drafts.method).toEqual({ kind: "text", text: "GET" })
    expect(filled.notes).toEqual([])
    expect(filled.key).toBe(c.key)
  })

  it("takes the endpoint's kind, with that kind's settings and parameters", () => {
    const c = connection("http", { params: { method: "GET", path_prefix: "/cdn/" } })
    const ws = { name: "WS", slug: "ws", kind: "reverse-persistent", values: { base_url: "https://ws.example.com" } }
    const filled = fillFromEndpoint(c, http, kind, ws)
    expect(filled.kind).toBe("reverse-persistent")
    expect(Object.keys(filled.settings)).toEqual(["base_url", "ws_reconnect_backoff"])
    expect(filled.settings.ws_reconnect_backoff).toEqual({ kind: "text", text: "1m" })
    // path_prefix carries over; method is reverse-call's alone.
    expect(filled.drafts).toEqual({ path_prefix: { kind: "text", text: "/cdn/" } })
  })
})

describe("withKind", () => {
  it("swaps in the kind's settings and parameters, keeping what carries over", () => {
    const c = connection("http", { settings: { base_url: "https://a.example.com", token: "t" }, params: { path_prefix: "/x/" } })
    const ws = withKind(c, "reverse-persistent", http, kind)
    expect(ws.kind).toBe("reverse-persistent")
    expect(ws.settings).toEqual({ base_url: { kind: "text", text: "https://a.example.com" }, ws_reconnect_backoff: { kind: "text", text: "1m" } })
    expect(ws.drafts).toEqual({ path_prefix: { kind: "text", text: "/x/" } })
    const back = withKind(ws, "reverse-call", http, kind)
    expect(back.drafts.method).toEqual({ kind: "text", text: "POST" })
    expect(back.settings.token).toEqual({ kind: "text", text: "" })
  })

  it("checks a kind the target and the channel cannot both use", () => {
    let form = initialForm(kind, null, channels)
    form = { ...form, description: "x", connections: [withKind(connection("http", edge), "bind-call", http, kind)] }
    expect(evaluateForm(kind, form, channels).errors["connections[0].kind"]).toMatch(/Not a kind/)
  })
})

describe("endpointFromConnection", () => {
  it("takes the settings, not the factory's parameters, under the connection's name", () => {
    const c = connection("http", {
      name: "edge",
      description: " EU front ",
      settings: { base_url: "https://edge.example.com", request_timeout: "10s" },
      params: { path_prefix: "/cdn/" },
    })
    expect(endpointFromConnection(c, 0, http, "reverse-call")).toEqual({
      name: "edge",
      description: "EU front",
      kind: "reverse-call",
      values: { base_url: "https://edge.example.com", request_timeout: "10s" },
      problems: [],
    })
  })

  it("names an unnamed one as the build does, and says what an endpoint cannot take", () => {
    const d = endpointFromConnection(connection("http", { settings: { request_timeout: "soon" } }), 2, http, "reverse-call")
    expect(d.name).toBe("http-3")
    expect(d.problems).toEqual([
      { label: "base_url", message: "Required" },
      { label: "request_timeout", message: expect.stringMatching(/invalid duration/i) },
    ])
  })
})

describe("endpoint summaries", () => {
  const eu = {
    name: "eu-front",
    description: "CDN in Frankfurt",
    moduleName: "http",
    values: { base_url: "https://cdn.eu.example.com", request_timeout: "10s", token: "s3cret" },
  }

  it("sums up the first settings", () => {
    expect(settingsSummary(http, "reverse-call", eu.values)).toBe("https://cdn.eu.example.com · 10s")
    expect(settingsSummary(http, "reverse-call", {})).toBe("")
    expect(settingsSummary(http, "reverse-call", null)).toBe("")
    // Another kind's fields: only base_url is one of reverse-persistent's.
    expect(settingsSummary(http, "reverse-persistent", eu.values)).toBe("https://cdn.eu.example.com")
  })

  it("sums up the settings the channel's summary names, in its order, those set", () => {
    const withSummary = {
      ...http,
      kinds: http.kinds.map((k) => (k.kind === "reverse-call" ? { ...k, summary: ["request_timeout", "base_url"] } : k)),
    }
    // Its settings in the summary's order; one not set left out.
    expect(settingsSummary(withSummary, "reverse-call", eu.values)).toBe("10s · https://cdn.eu.example.com")
    expect(settingsSummary(withSummary, "reverse-call", { base_url: "https://a.example" })).toBe("https://a.example")
  })
})

describe("max tasks", () => {
  const limited = factoryKindsByName([{ moduleName: "bob", instances: running(), schema: { ...schema, maxTasks: true } }]).get("bob")!
  it("starts at the default, checks what is typed, and goes to createBuild", () => {
    const form = initialForm(limited, null, channels)
    expect(form.maxTasks).toBe("5")
    expect(evaluateForm(limited, { ...form, maxTasks: "12" }, channels).input.maxTasks).toBe(12)
    expect(evaluateForm(limited, { ...form, maxTasks: "65" }, channels).errors.maxTasks).toBe("64 at most")
    expect(evaluateForm(limited, { ...form, maxTasks: "" }, channels).errors.maxTasks).toBe("A whole number")
  })
  it("is none for a factory whose minions take no limit, and comes back with Build again", () => {
    const form = initialForm(kind, null, channels)
    expect(form.maxTasks).toBe("")
    expect(evaluateForm(kind, form, channels).input.maxTasks).toBeNull()
    const again = sourceFromBuild(limited, { target: "dummy", platform: "any/any", maxTasks: 2 }, channels)
    expect(initialForm(limited, again, channels).maxTasks).toBe("2")
  })
})

describe("sourceFromBuild", () => {
  it("takes what the build set, not the defaults it holds", () => {
    const build = {
      description: "the EU front's dry run",
      target: "dummy",
      platform: "any/any",
      values: { greeting: "hello from BOB", punches: ["jab"] },
      commands: ["sleep", "ls"],
      connections: [
        {
          endpoint: {
            format: "logos.channel-endpoint.v2",
            name: "http-1",
            channel: { module_name: "http", schema_version: 2 },
            kind: "reverse-call",
            params: { base_url: "https://a.example.com", request_timeout: "40s", retired: "x" },
          },
          values: { method: "POST", path_prefix: "/cdn/" },
        },
        {
          endpoint: {
            name: "edge",
            channel: { module_name: "http", schema_version: 1 },
            kind: "reverse-persistent",
            params: { base_url: "https://b.example.com" },
          },
          values: { path_prefix: "/" },
        },
      ],
    }
    const source = sourceFromBuild(kind, { ...build, connectionDescriptions: ["", "fallback"] }, channels)
    expect(source.values).toEqual({ punches: ["jab"] })
    expect(source.description).toBe("the EU front's dry run")
    expect(source.connections).toEqual([
      {
        moduleName: "http",
        kind: "reverse-call",
        name: null,
        description: null,
        schemaVersion: 2,
        settings: { base_url: "https://a.example.com" },
        values: { path_prefix: "/cdn/" },
        notes: ["Left out, not reverse-call settings of http v2: retired."],
      },
      {
        moduleName: "http",
        kind: "reverse-persistent",
        name: "edge",
        description: "fallback",
        schemaVersion: 1,
        settings: { base_url: "https://b.example.com" },
        values: { path_prefix: "/" },
        notes: [],
      },
    ])

    expect(source.commands).toEqual(["sleep", "ls"])
    const form: BuildForm = initialForm(kind, source, channels)
    expect(form.commands).toEqual(["sleep", "ls"])
    expect(form.connections[1].notes).toEqual(["Saved for http settings v1; the channel is at v2. Check the settings."])
    expect(evaluateForm(kind, form, channels).errors).toEqual({})
  })

  it("lists the connections with their notes", () => {
    const build = {
      connections: [
        {
          endpoint: {
            name: "http-1",
            channel: { module_name: "http" },
            kind: "reverse-call",
            params: { request_timeout: "40s", base_url: "https://a.example.com" },
          },
        },
        {
          endpoint: {
            name: "edge",
            channel: { module_name: "http" },
            kind: "reverse-persistent",
            params: { base_url: "https://b.example.com" },
          },
        },
      ],
      connectionDescriptions: ["EU front"],
    }
    expect(buildConnectionRows(build, channels)).toEqual([
      { moduleName: "http", kind: "reverse-call", name: "http-1", address: "https://a.example.com · 40s", description: "EU front" },
      { moduleName: "http", kind: "reverse-persistent", name: "edge", address: "https://b.example.com", description: "" },
    ])
    expect(buildConnectionRows({ connections: null }, channels)).toEqual([])
  })

  it("survives what it does not know", () => {
    const source = sourceFromBuild(kind, { target: "dummy", platform: "any/any", values: null, connections: [null, { endpoint: 1 }] }, channels)
    expect(source.values).toEqual({})
    expect(source.connections?.map((c) => c.moduleName)).toEqual(["", ""])
  })
})

describe("pipeline stages", () => {
  const stage = (state: string, startedAt?: string, finishedAt?: string) => ({
    id: state.toLowerCase(),
    label: state,
    core: false,
    state,
    startedAt: startedAt ?? null,
    finishedAt: finishedAt ?? null,
  })
  const now = Date.parse("2026-10-27T09:00:20Z")

  it("times a stage, a running one until now", () => {
    expect(stageDuration(stage("SUCCEEDED", "2026-10-27T09:00:10Z", "2026-10-27T09:00:12.5Z"), now)).toBe(2500)
    expect(stageDuration(stage("RUNNING", "2026-10-27T09:00:15Z"), now)).toBe(5000)
    expect(stageDuration(stage("SUCCEEDED"), now)).toBeNull() // done without a report
    expect(stageDuration(stage("FAILED", "2026-10-27T09:00:15Z"), now)).toBeNull() // no end known
  })

  it("finds where a build is: running, or where it stopped", () => {
    expect(currentStage([stage("SUCCEEDED"), stage("RUNNING"), stage("PENDING")])?.state).toBe("RUNNING")
    expect(currentStage([stage("SUCCEEDED"), stage("FAILED"), stage("SKIPPED")])?.state).toBe("FAILED")
    expect(currentStage([stage("SUCCEEDED"), stage("CANCELLED"), stage("SKIPPED")])?.state).toBe("CANCELLED")
    expect(currentStage([stage("SUCCEEDED"), stage("SUCCEEDED")])).toBeNull()
  })
})

describe("helpers", () => {
  it("moves list items", () => {
    expect(move(["a", "b", "c"], 0, 1)).toEqual(["b", "a", "c"])
    expect(move(["a", "b", "c"], 0, -1)).toEqual(["a", "b", "c"])
  })
  it("names platforms", () => {
    expect(platformLabel("any/any")).toBe("Any platform")
    expect(platformLabel("windows/amd64")).toBe("Windows amd64")
    expect(platformLabel("darwin/any")).toBe("macOS (any arch)")
  })
})

describe("onPlatform", () => {
  it("matches a field's platforms half by half, any for either", () => {
    expect(onPlatform({ platforms: [] }, "linux/amd64")).toBe(true)
    expect(onPlatform({ platforms: ["linux/arm"] }, "linux/arm")).toBe(true)
    expect(onPlatform({ platforms: ["linux/arm"] }, "linux/arm64")).toBe(false)
    expect(onPlatform({ platforms: ["any/arm"] }, "windows/arm")).toBe(true)
    expect(onPlatform({ platforms: ["windows/any"] }, "windows/386")).toBe(true)
    // None picked yet: a field for some platforms waits.
    expect(onPlatform({ platforms: ["linux/arm"] }, "")).toBe(false)
    expect(onPlatform({ platforms: [] }, "")).toBe(true)
  })
})

describe("a connection param as a connection form", () => {
  const dummy = kind.targets[0]
  const text = JSON.stringify({
    channel: "http",
    kind: "reverse-call",
    version: 2,
    params: { base_url: "http://10.10.10.2:8090", request_timeout: "40s" },
    max_message: 4096,
  })

  it("shows every setting of its kind, set or not, and reads back what it had", () => {
    const v = readConnectionJSON(text)!
    const c = draftOfConnection(kind, http, v, dummy)
    // token is unset in the JSON, yet the form has it to fill.
    expect(Object.keys(c.settings).sort()).toEqual(["base_url", "request_timeout", "token"])
    const { value, errors } = connectionOfDraft(kind, http, c, dummy, v)
    expect(errors).toEqual({})
    // request_timeout at its default is left to core; version and max_message kept.
    expect(value).toEqual({ channel: "http", kind: "reverse-call", version: 2, params: { base_url: "http://10.10.10.2:8090" }, max_message: 4096 })
  })

  it("takes a setting typed in, and says a wrong one", () => {
    const v = readConnectionJSON(text)!
    const c = draftOfConnection(kind, http, v, dummy)
    c.settings.token = { kind: "text", text: "s3cret" }
    expect(connectionOfDraft(kind, http, c, dummy, v).value.params).toEqual({ base_url: "http://10.10.10.2:8090", token: "s3cret" })
    c.settings.request_timeout = { kind: "text", text: "soon" }
    expect(connectionOfDraft(kind, http, c, dummy, v).errors["params.request_timeout"]).toBeTruthy()
  })

  it("filled from a saved endpoint keeps the name it has, or takes the slug free of the session's", () => {
    const ep = { name: "EU front", slug: "front", kind: "reverse-call", values: { base_url: "https://eu.example.com" } }
    const edited = draftOfConnection(kind, http, readConnectionJSON(text)!, dummy)
    expect(fillFromEndpoint(edited, http, kind, ep, ["back"]).name).toBe("front")
    const added = connectionDraft(kind, http, { moduleName: "http" }, dummy)
    expect(fillFromEndpoint(added, http, kind, ep, ["front"]).name).toBe("front-2")
    expect(fillFromEndpoint(added, http, kind, ep, ["front"]).settings.base_url).toEqual({ kind: "text", text: "https://eu.example.com" })
  })

  it("reads only a connection: an object with a channel", () => {
    expect(readConnectionJSON("")).toBeNull()
    expect(readConnectionJSON("[1]")).toBeNull()
    expect(readConnectionJSON('{"kind":"reverse-call"}')).toBeNull()
  })
})

describe("evaluateFields, a channel's setting by another (when)", () => {
  // A proxy's address, only with route proxy: a build's connection, and a
  // session's connection form (connectionOfDraft), as an endpoint's.
  const settings: FieldDef[] = [
    field({ key: "base_url", type: "url", required: true }),
    field({ key: "route", type: "enum", default: "direct", options: [{ value: "direct" }, { value: "proxy" }] }),
    field({ key: "proxy_url", type: "url", required: true, when: { key: "route", values: ["proxy"] } }),
  ]

  it("leaves it out, and unchecked, while it does not apply", () => {
    const errors: Record<string, string> = {}
    const drafts = draftsFor(settings, { base_url: "https://edge.example.com", proxy_url: "http://10.0.0.2:3128" })
    expect(evaluateFields("connections[0].settings.", settings, drafts, errors)).toEqual({ base_url: "https://edge.example.com" })
    expect(errors).toEqual({})
  })

  it("takes it, and requires it, while it does", () => {
    const errors: Record<string, string> = {}
    const drafts = draftsFor(settings, { base_url: "https://edge.example.com", route: "proxy" })
    expect(evaluateFields("connections[0].settings.", settings, drafts, errors)).toEqual({
      base_url: "https://edge.example.com",
      route: "proxy",
    })
    expect(errors).toEqual({ "connections[0].settings.proxy_url": "Required" })
  })
})

describe("commands for some platforms", () => {
  // On the service target (windows/amd64, windows/arm64): stop, a default,
  // for windows/amd64 alone, and ls for windows/arm64 alone (docs:
  // contracts/minion-build, Commands for some platforms).
  const onSome = factoryKindsByName([
    {
      moduleName: "bob",
      instances: running(),
      schema: {
        ...schema,
        commands: schema.commands.map((c) =>
          c.id === "stop" ? { ...c, platforms: ["windows/amd64"] } : c.id === "ls" ? { ...c, platforms: ["windows/arm64"] } : c,
        ),
      },
    },
  ]).get("bob")!
  const service = onSome.targets.find((t) => t.id === "service")!
  const ids = (cs: readonly { id: string }[]) => cs.map((c) => c.id)

  it("are on builds for those platforms alone", () => {
    expect(ids(targetCommands(onSome, service))).toEqual(["sleep", "hello", "ls", "stop"])
    expect(ids(targetCommands(onSome, service, "windows/amd64"))).toEqual(["sleep", "hello", "stop"])
    expect(ids(targetCommands(onSome, service, "windows/arm64"))).toEqual(["sleep", "hello", "ls"])
    // No platform picked yet: those for some platforms wait for one.
    expect(ids(targetCommands(onSome, service, ""))).toEqual(["sleep", "hello"])
    expect(defaultCommands(onSome, service, "windows/amd64")).toEqual(["sleep", "hello", "stop"])
    expect(defaultCommands(onSome, service, "windows/arm64")).toEqual(["sleep", "hello"])
    expect(pickedCommands(onSome, service, ["ls", "stop"], "windows/arm64")).toEqual(["sleep", "ls"])
  })

  it("follow the platform picked: kept where both have them, the new one's defaults in, the rest out", () => {
    let form = withTarget(onSome, initialForm(onSome, null, new Map()), "service")
    expect(form.platform).toBe("")
    expect(form.commands).toEqual(["sleep", "hello"])
    form = withPlatform(onSome, form, "windows/amd64")
    expect(form.commands).toEqual(["sleep", "hello", "stop"])
    // hello unpicked stays so; stop goes; ls, no default, comes unpicked.
    form = withPlatform(onSome, { ...form, commands: ["sleep", "stop"] }, "windows/arm64")
    expect(form.platform).toBe("windows/arm64")
    expect(form.commands).toEqual(["sleep"])
  })
})


describe("schemaFor", () => {
  const dev = { ...running()[0], instance: "bob-dev", dev: true, schemaVersion: 2,
    schema: { ...schema, version: 2, commands: [...schema.commands, { ...schema.commands[0], id: "screen", op: 39 }] } }
  const raw = { moduleName: "bob", instances: [...running(), dev], schema }

  it("follows the kind's schema for Auto and for an instance declaring it", () => {
    for (const instance of ["", "bob-1"]) {
      const { key, kind } = schemaFor(raw, instance)
      expect(key).toBe("kind")
      expect(kind.version).toBe(schema.version)
    }
  })

  it("follows an instance's own schema where it differs", () => {
    const { key, kind } = schemaFor(raw, "bob-dev")
    expect(key).toBe("instance:bob-dev")
    expect(kind.version).toBe(2)
    expect(kind.commands.map((c: { id: string }) => c.id)).toContain("screen")
    // An Auto build goes to bob-1 alone.
    expect(kind.instances).toBe(1)
  })
})

describe("bundle targets and artifact inputs", () => {
  const BUILD_A = "11111111-1111-4111-8111-111111111111"
  const BUILD_B = "22222222-2222-4222-8222-222222222222"

  const archiveSchema: BuildSchemaFieldsFragment = {
    version: 1,
    crypto: null,
    failover: false,
    maxTasks: false,
    compression: [],
    persistedSessions: false,
    errorCodesPerBuild: false,
    dynamicCommands: { add: false, remove: false, removePrepare: false },
    factoryCommands: [],
    errorCodes: [],
    fields: [field({ key: "comment", type: "string", default: "packaged" })],
    metadata: [],
    channels: [],
    commands: [],
    targets: [
      {
        id: "pe-loader",
        kind: "bundle",
        label: "PE Loader",
        description: "Wraps PIC shellcode into an executable",
        format: "exe",
        platforms: ["windows/amd64", "windows/arm64"],
        platformFrom: "payload",
        traits: [],
        optionalTraits: [],
        inputs: [
          {
            key: "payload",
            label: "PIC Payload",
            description: null,
            required: true,
            multiple: false,
            maxItems: 0,
            allowFiles: true,
            requireBuildFilename: false,
            acceptFiles: [".bin"],
            maxFileSize: 1 << 20,
            fileMetadata: [field({ key: "entry_offset", type: "int", required: true, min: 0 })],
            accepts: {
              formats: ["bin"],
              platforms: ["windows/any"],
              traits: ["pic"],
              excludeTraits: ["debug"],
              metadata: ["entry_offset"],
            },
          },
        ],
        fields: [field({ key: "section_name", type: "string", default: ".text" })],
        metadata: [],
        channels: [],
        hasCommandLoader: false,
        dynamicCommands: { add: false, remove: false, removePrepare: false },
      },
      {
        id: "zip",
        kind: "bundle",
        label: "ZIP Archive",
        description: null,
        format: "zip",
        platforms: ["any/any"],
        platformFrom: null,
        traits: ["archive"],
        optionalTraits: [],
        inputs: [
          {
            key: "files",
            label: "Files",
            description: null,
            required: true,
            multiple: true,
            maxItems: 4,
            allowFiles: true,
            requireBuildFilename: true,
            acceptFiles: [],
            maxFileSize: 0,
            fileMetadata: [],
            accepts: null,
          },
        ],
        fields: [],
        metadata: [],
        channels: [],
        hasCommandLoader: false,
        dynamicCommands: { add: false, remove: false, removePrepare: false },
      },
    ],
  }

  const allKinds = factoryKindsByName([
    { moduleName: "bob", instances: running(), schema },
    {
      moduleName: "packer",
      instances: [{ instance: "packer-1", version: "1.0.0", dev: false, schema: archiveSchema, schemaVersion: 1, current: true, commands: [] }],
      schema: archiveSchema,
    },
  ])
  const packer = allKinds.get("packer")!

  const picBuild: CandidateBuild = {
    id: BUILD_A,
    description: "Windows PIC stager",
    moduleName: "bob",
    target: "service",
    kind: "minion",
    platform: "windows/amd64",
    artifact: {
      filename: "stager.bin",
      size: 4096,
      format: "bin",
      platform: "windows/amd64",
      traits: ["pic", "x64"],
      metadata: { entry_offset: 64 },
      deleted: false,
    },
  }
  const plainExe: CandidateBuild = {
    id: BUILD_B,
    description: "Service EXE",
    moduleName: "bob",
    target: "service",
    kind: "minion",
    platform: "windows/arm64",
    artifact: {
      filename: "svc.exe",
      size: 8192,
      format: "exe",
      platform: "windows/arm64",
      traits: [],
      metadata: {},
      deleted: false,
    },
  }
  const candidatesById = new Map([
    [picBuild.id, picBuild],
    [plainExe.id, plainExe],
  ])

  it("matches artifact accepts constraints (formats, platforms, traits, excludeTraits, metadata)", () => {
    const accepts = packer.targets[0].inputs[0].accepts!
    expect(
      artifactMatchesAccepts(
        { format: "bin", platform: "windows/amd64", traits: ["pic"], metadata: { entry_offset: 0 } },
        accepts,
      ),
    ).toBe(true)
    expect(
      artifactMatchesAccepts(
        { format: "exe", platform: "windows/amd64", traits: ["pic"], metadata: { entry_offset: 0 } },
        accepts,
      ),
    ).toBe(false)
    expect(
      artifactMatchesAccepts(
        { format: "bin", platform: "linux/amd64", traits: ["pic"], metadata: { entry_offset: 0 } },
        accepts,
      ),
    ).toBe(false)
    expect(
      artifactMatchesAccepts(
        { format: "bin", platform: "windows/amd64", traits: ["pic", "debug"], metadata: { entry_offset: 0 } },
        accepts,
      ),
    ).toBe(false)
    expect(
      artifactMatchesAccepts(
        { format: "bin", platform: "windows/amd64", traits: ["pic"], metadata: {} },
        accepts,
      ),
    ).toBe(false)
    expect(acceptsSummary(packer.targets[0].inputs[0])).toContain("formats: bin")
  })

  it("discovers compatible bundle targets for a succeeded build", () => {
    expect(compatibleBundleTargets(picBuild, allKinds).map((o) => `${o.factory.name}:${o.target.id}`)).toEqual([
      "packer:pe-loader",
      "packer:zip",
    ])
    expect(compatibleBundleTargets(plainExe, allKinds).map((o) => `${o.factory.name}:${o.target.id}`)).toEqual([
      "packer:zip",
    ])
  })

  it("derives platform from platformFrom and omits minion-only fields on bundle submission", () => {
    const source = sourceFromBundle(packer, picBuild, "pe-loader", allKinds)
    let form = initialForm(packer, source, new Map())
    expect(form.target).toBe("pe-loader")
    expect(form.platform).toBe("windows/amd64")
    expect(form.inputs).toEqual({ payload: [{ source: "build", buildId: BUILD_A }] })

    form.description = "Loader EXE for Windows"
    const { input, errors } = evaluateForm(packer, form, new Map(), candidatesById, allKinds)
    expect(errors).toEqual({})
    expect(input).toEqual({
      description: "Loader EXE for Windows",
      target: "pe-loader",
      platform: "windows/amd64",
      values: {},
      inputs: { payload: BUILD_A },
      commands: null,
      connections: null,
      failover: null,
      maxTasks: null,
      compression: null,
      uniqueErrorCodes: null,
      commandLoader: null,
    })

    // Clearing the platformFrom slot clears the derived platform and flags the required input.
    form = withInput(packer, form, "payload", [], candidatesById, allKinds)
    expect(form.platform).toBe("")
    expect(evaluateForm(packer, form, new Map(), candidatesById, allKinds).errors).toEqual({
      "inputs.payload": "Required",
    })
  })

  it("omits shared numbered schema fields on bundle targets of a mixed factory", () => {
    const mixedSchema: BuildSchemaFieldsFragment = {
      ...schema,
      targets: [...schema.targets, archiveSchema.targets[1]],
    }
    const mixed = factoryKindsByName([{ moduleName: "mixed", instances: running(), schema: mixedSchema }]).get("mixed")!
    const dummyTarget = mixed.targets.find((t) => t.id === "dummy")!
    const zipTarget = mixed.targets.find((t) => t.id === "zip")!
    expect(targetFields(mixed, dummyTarget).map((f) => f.key)).toContain("greeting")
    expect(targetFields(mixed, zipTarget).map((f) => f.key)).toEqual([])
    // Pure-bundle factory shares its top-level unnumbered fields across all bundle targets.
    expect(targetFields(packer, packer.targets[0]).map((f) => f.key)).toEqual(["comment", "section_name"])
  })

  it("validates user-provided file inputs, file_metadata, and explicit platform on platformFrom slots", () => {
    const FILE_ID = "99999999-9999-4999-8999-999999999999"
    const filesById = new Map([[FILE_ID, { name: "custom.bin", size: 512, mediaType: "application/octet-stream" }]])
    let form = initialForm(packer, { target: "pe-loader" }, new Map())
    form.description = "Custom PIC loader"
    form = withInput(
      packer,
      form,
      "payload",
      [{ source: "file", fileId: FILE_ID, metadataValues: {} }],
      candidatesById,
      allKinds,
    )
    // Raw file unlocks platform selection and requires file_metadata entry_offset.
    const missing = evaluateForm(packer, form, new Map(), candidatesById, allKinds, filesById)
    expect(missing.errors).toEqual({
      platform: "Pick a platform",
      "inputs.payload.metadata.entry_offset": "Required",
    })

    form.platform = "windows/amd64"
    form = withInput(
      packer,
      form,
      "payload",
      [{ source: "file", fileId: FILE_ID, metadataValues: { entry_offset: 64 } }],
      candidatesById,
      allKinds,
    )
    const ok = evaluateForm(packer, form, new Map(), candidatesById, allKinds, filesById)
    expect(ok.errors).toEqual({})
    expect(ok.input.inputs).toEqual({
      payload: { file_id: FILE_ID, metadata: { entry_offset: 64 } },
    })
  })

  it("requires explicit filename for build inputs when requireBuildFilename is true, while allowing unrenamed files", () => {
    const FILE_ID = "99999999-9999-4999-8999-999999999999"
    const filesById = new Map([[FILE_ID, { name: "Report.pdf", size: 512, mediaType: "application/pdf" }]])
    let form = initialForm(packer, { target: "zip" }, new Map())
    form.description = "Named bundle"
    form = withInput(
      packer,
      form,
      "files",
      [
        { source: "build", buildId: BUILD_B },
        { source: "file", fileId: FILE_ID },
      ],
      candidatesById,
      allKinds,
    )
    const missing = evaluateForm(packer, form, new Map(), candidatesById, allKinds, filesById)
    expect(missing.errors).toEqual({
      "inputs.files[0].filename": "Required",
    })

    form = withInput(
      packer,
      form,
      "files",
      [
        { source: "build", buildId: BUILD_B, filename: "updater.exe" },
        { source: "file", fileId: FILE_ID },
      ],
      candidatesById,
      allKinds,
    )
    const ok = evaluateForm(packer, form, new Map(), candidatesById, allKinds, filesById)
    expect(ok.errors).toEqual({})
    expect(ok.input.inputs).toEqual({
      files: [{ build_id: BUILD_B, filename: "updater.exe" }, { file_id: FILE_ID }],
    })
  })
})

describe("Builds page target and platform filter options", () => {
  const bobKind = factoryKindsByName([{ moduleName: "bob", icon: "", iconLight: "", schema, instances: running() }]).get("bob")!

  it("collects targets and platforms narrowed by factory, kind, and target filters", () => {
    const targets = buildTargetFilterOptions([bobKind], null, null)
    expect(targets.map((t) => t.value)).toContain("dummy")
    expect(targets.find((t) => t.value === "dummy")).toEqual({
      value: "dummy",
      label: "Dummy minion",
      hint: "dummy",
    })
    expect(buildTargetFilterOptions([bobKind], "other", null)).toEqual([])
    expect(buildTargetFilterOptions([bobKind], "other", null, ["legacy-exe"])).toEqual([
      { value: "legacy-exe", label: "legacy-exe" },
    ])

    const platforms = buildPlatformFilterOptions([bobKind], "bob", "minion", ["dummy"], ["windows/amd64"])
    expect(platforms.some((p) => p.value === "windows/amd64" && p.hint === "windows/amd64")).toBe(true)
  })
})
