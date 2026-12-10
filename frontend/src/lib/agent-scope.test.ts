import { describe, expect, it } from "vitest"
import {
  commandCatalog,
  commandMatches,
  effectiveRole,
  mayOpen,
  scopeProblem,
  unknownCommands,
  type AgentScopeValues,
  type FactoryKindInput,
} from "./agent-scope"

const base: AgentScopeValues = {
  operationScopes: null,
  maxRole: "OPERATOR",
  allowWrites: true,
  commandsMode: "none",
  commands: null,
  allowTunnels: false,
}

describe("commandCatalog", () => {
  const kinds: FactoryKindInput[] = [
    {
      moduleName: "raven",
      schema: { commands: [{ id: "shell", label: "Shell" }], factoryCommands: [] },
      instances: [],
    },
    {
      moduleName: "bob",
      schema: {
        commands: [
          { id: "shell", label: "Shell", description: "Run a command line" },
          { id: "socks", label: "SOCKS proxy", action: "tunnel" },
          { id: "relay", label: "", action: "delegate" },
          // A schema from before help was core's: core's wins.
          { id: "help", label: "Old help" },
        ],
        factoryCommands: [{ id: "build_info", label: "Build info" }],
      },
      // An older instance declares one the current schema dropped.
      instances: [{ schema: { commands: [{ id: "keylog", label: "Keylogger", legacy: true }], factoryCommands: [] } }],
    },
  ]
  const catalog = commandCatalog(kinds)

  it("groups by kind, by name, core's own last", () => {
    expect(catalog.map((g) => g.name)).toEqual(["bob", "raven", "core"])
  })
  it("takes the schema's, its instances', and the factory's commands", () => {
    const bob = catalog[0].commands
    expect(bob.map((c) => c.id)).toEqual(["shell", "socks", "relay", "build_info", "keylog"])
    expect(bob.find((c) => c.id === "socks")?.opens).toBe("tunnel")
    expect(bob.find((c) => c.id === "relay")).toMatchObject({ opens: "delegate", label: "relay" })
    expect(bob.find((c) => c.id === "build_info")?.byFactory).toBe(true)
    expect(bob.find((c) => c.id === "keylog")?.legacy).toBe(true)
  })
  it("leaves core's commands to the core group", () => {
    expect(catalog[0].commands.some((c) => c.id === "help")).toBe(false)
    expect(catalog[2].commands.map((c) => c.id)).toContain("help")
  })
  it("names ids no factory declares", () => {
    expect(unknownCommands(["shell", "gone", "help"], catalog)).toEqual(["gone"])
  })
  it("searches id, label and description", () => {
    const shell = catalog[0].commands[0]
    expect(commandMatches(shell, "command line")).toBe(true)
    expect(commandMatches(shell, "SHE")).toBe(true)
    expect(commandMatches(shell, "proxy")).toBe(false)
  })
})

describe("mayOpen, as the server decides", () => {
  it("a plain command, always", () => {
    expect(mayOpen(null, "ask", false)).toBe(true)
  })
  it("a tunnel only without asking, tunnels allowed", () => {
    expect(mayOpen("tunnel", "run", true)).toBe(true)
    expect(mayOpen("tunnel", "ask", true)).toBe(false)
    expect(mayOpen("tunnel", "run", false)).toBe(false)
  })
  it("a delegate with tunnels allowed, asking first or not", () => {
    expect(mayOpen("delegate", "ask", true)).toBe(true)
    expect(mayOpen("delegate", "run", true)).toBe(true)
    expect(mayOpen("delegate", "ask", false)).toBe(false)
  })
})

describe("effectiveRole", () => {
  it("is the lower of the owner's and the cap", () => {
    expect(effectiveRole("ADMIN", "OPERATOR")).toBe("OPERATOR")
    expect(effectiveRole("VIEWER", "OPERATOR")).toBe("VIEWER")
    expect(effectiveRole("OPERATOR", "VIEWER")).toBe("VIEWER")
  })
})

describe("scopeProblem", () => {
  it("wants a name", () => {
    expect(scopeProblem(base, "  ")).toMatch(/Name/)
  })
  // The server reads [] as the widest choice: an empty "only these" must not save.
  it("refuses only-these operations with none picked", () => {
    expect(scopeProblem({ ...base, operationScopes: [] }, "a")).toMatch(/operation/)
  })
  it("refuses only-these commands with none picked, when commands are on", () => {
    expect(scopeProblem({ ...base, commandsMode: "ask", commands: [] }, "a")).toMatch(/command/)
    expect(scopeProblem({ ...base, commandsMode: "none", commands: [] }, "a")).toBeNull()
  })
  it("takes the rest", () => {
    expect(scopeProblem({ ...base, operationScopes: ["x"], commandsMode: "run", commands: ["shell"] }, "a")).toBeNull()
  })
})
