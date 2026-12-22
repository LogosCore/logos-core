import { describe, expect, it } from "vitest"
import { factoryKindsByName } from "./build-values"
import {
  RECIPE_EXPORT_FORMAT,
  canConnectRecipeEdge,
  compatibleNextBundlesForNode,
  compatibleRecipesForBuild,
  exportRecipeJson,
  inspectRecipeHealth,
  isAlwaysAskField,
  makeFactoryNodeDraft,
  makeInputNodeDraft,
  parseRecipeImport,
  recipeExportFileName,
  runInitFromBuildSnapshot,
  summarizeRecipeChain,
  validateRecipeDraft,
  type RecipeEdgeDraft,
} from "./recipe-values"
import type { BuildRecipeFieldsFragment, FactoryKindsQuery } from "@/graphql/gql/graphql"

function sampleKinds() {
  const raw: FactoryKindsQuery["factoryKinds"] = [
    {
      moduleName: "bob",
      icon: "",
      iconLight: "",
      instances: [
        {
          instance: "bob-1",
          version: "v1.0.0",
          dev: false,
          schemaVersion: 1,
          current: true,
          commands: ["sleep"],
          schema: {
            version: 1,
            crypto: null,
            persistedSessions: false,
            failover: false,
            maxTasks: false,
            compression: [],
            errorCodesPerBuild: false,
            dynamicCommands: { add: false, remove: false, removePrepare: false },
            fields: [],
            metadata: [],
            channels: [{ moduleName: "http", num: 1, versions: [1], kinds: [{ kind: "reverse-call", fields: [] }] }],
            commands: [],
            factoryCommands: [],
            errorCodes: [],
            targets: [
              {
                id: "exe",
                kind: "minion",
                label: "Windows EXE",
                description: null,
                format: "exe",
                platforms: ["windows/amd64"],
                platformFrom: null,
                traits: ["native"],
                optionalTraits: ["signed"],
                inputs: [],
                fields: [],
                metadata: [],
                channels: [{ moduleName: "http", versions: [1], kinds: ["reverse-call"] }],
                hasCommandLoader: false,
                dynamicCommands: { add: false, remove: false, removePrepare: false },
              },
            ],
          },
        },
      ],
      schema: {
        version: 1,
        crypto: null,
        persistedSessions: false,
        failover: false,
        maxTasks: false,
        compression: [],
        errorCodesPerBuild: false,
        dynamicCommands: { add: false, remove: false, removePrepare: false },
        fields: [],
        metadata: [],
        channels: [{ moduleName: "http", num: 1, versions: [1], kinds: [{ kind: "reverse-call", fields: [] }] }],
        commands: [],
        factoryCommands: [],
        errorCodes: [],
        targets: [
          {
            id: "exe",
            kind: "minion",
            label: "Windows EXE",
            description: null,
            format: "exe",
            platforms: ["windows/amd64"],
            platformFrom: null,
            traits: ["native"],
            optionalTraits: ["signed"],
            inputs: [],
            fields: [],
            metadata: [],
            channels: [{ moduleName: "http", versions: [1], kinds: ["reverse-call"] }],
            hasCommandLoader: false,
            dynamicCommands: { add: false, remove: false, removePrepare: false },
          },
        ],
      },
    },
    {
      moduleName: "crate",
      icon: "",
      iconLight: "",
      instances: [
        {
          instance: "crate-1",
          version: "v1.0.0",
          dev: false,
          schemaVersion: 2,
          current: true,
          commands: [],
          schema: {
            version: 2,
            crypto: null,
            persistedSessions: false,
            failover: false,
            maxTasks: false,
            compression: [],
            errorCodesPerBuild: false,
            dynamicCommands: { add: false, remove: false, removePrepare: false },
            fields: [],
            metadata: [],
            channels: [],
            commands: [],
            factoryCommands: [],
            errorCodes: [],
            targets: [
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
                    maxItems: 16,
                    allowFiles: true,
                    requireBuildFilename: false,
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
              {
                id: "iso",
                kind: "bundle",
                label: "ISO Image",
                description: null,
                format: "iso",
                platforms: ["any/any"],
                platformFrom: null,
                traits: ["disk-image"],
                optionalTraits: [],
                inputs: [
                  {
                    key: "archive",
                    label: "Inner Archive",
                    description: null,
                    required: true,
                    multiple: false,
                    maxItems: 1,
                    allowFiles: false,
                    requireBuildFilename: false,
                    acceptFiles: [],
                    maxFileSize: 0,
                    fileMetadata: [],
                    accepts: {
                      formats: ["zip"],
                      platforms: [],
                      traits: [],
                      excludeTraits: [],
                      metadata: [],
                    },
                  },
                ],
                fields: [],
                metadata: [],
                channels: [],
                hasCommandLoader: false,
                dynamicCommands: { add: false, remove: false, removePrepare: false },
              },
            ],
          },
        },
      ],
      schema: {
        version: 2,
        crypto: null,
        persistedSessions: false,
        failover: false,
        maxTasks: false,
        compression: [],
        errorCodesPerBuild: false,
        dynamicCommands: { add: false, remove: false, removePrepare: false },
        fields: [],
        metadata: [],
        channels: [],
        commands: [],
        factoryCommands: [],
        errorCodes: [],
        targets: [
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
                maxItems: 16,
                allowFiles: true,
                requireBuildFilename: false,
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
          {
            id: "iso",
            kind: "bundle",
            label: "ISO Image",
            description: null,
            format: "iso",
            platforms: ["any/any"],
            platformFrom: null,
            traits: ["disk-image"],
            optionalTraits: [],
            inputs: [
              {
                key: "archive",
                label: "Inner Archive",
                description: null,
                required: true,
                multiple: false,
                maxItems: 1,
                allowFiles: false,
                requireBuildFilename: false,
                acceptFiles: [],
                maxFileSize: 0,
                fileMetadata: [],
                accepts: {
                  formats: ["zip"],
                  platforms: [],
                  traits: [],
                  excludeTraits: [],
                  metadata: [],
                },
              },
            ],
            fields: [],
            metadata: [],
            channels: [],
            hasCommandLoader: false,
            dynamicCommands: { add: false, remove: false, removePrepare: false },
          },
        ],
      },
    },
  ]
  return factoryKindsByName(raw)
}

describe("recipe-values", () => {
  it("validates static edge compatibility, cycles, and single-sink DAG rules", () => {
    const kinds = sampleKinds()
    const bob = kinds.get("bob")!
    const crate = kinds.get("crate")!
    const m1 = makeFactoryNodeDraft("m1", bob, bob.targets[0], { x: 0, y: 0 })
    const z1 = makeFactoryNodeDraft("z1", crate, crate.targets[0], { x: 300, y: 0 })
    const i1 = makeFactoryNodeDraft("i1", crate, crate.targets[1], { x: 600, y: 0 })
    const nodes = [m1, z1, i1]

    // exe -> iso directly fails format check ("iso" wants "zip").
    expect(canConnectRecipeEdge(nodes, [], "m1", "i1", "archive", kinds)).toMatch(/Format "exe"/)
    // exe -> zip succeeds, zip -> iso succeeds.
    expect(canConnectRecipeEdge(nodes, [], "m1", "z1", "files", kinds)).toBeNull()
    const edges: RecipeEdgeDraft[] = [
      { id: "e1", sourceNodeId: "m1", targetNodeId: "z1", targetSlot: "files", position: 0, fileName: "", askFileName: false },
      { id: "e2", sourceNodeId: "z1", targetNodeId: "i1", targetSlot: "archive", position: 0, fileName: "", askFileName: false },
    ]
    expect(validateRecipeDraft("Delivery Chain", nodes, edges, kinds)).toEqual([])

    // Cycle check: i1 -> z1 is rejected.
    expect(canConnectRecipeEdge(nodes, edges, "i1", "z1", "files", kinds)).toMatch(/cycle/i)

    // Quick-add from m1 suggests zip (and not iso).
    const nextFromMinion = compatibleNextBundlesForNode(nodes, [], "m1", kinds)
    expect(nextFromMinion.map((o) => o.target.id)).toEqual(["zip"])
  })

  it("matches saved input-root recipes for Bundle with recipe and detects schema drift", () => {
    const kinds = sampleKinds()
    const crate = kinds.get("crate")!
    const in1 = makeInputNodeDraft("in1", { x: 0, y: 0 }, "Primary File")
    const z1 = makeFactoryNodeDraft("z1", crate, crate.targets[0], { x: 300, y: 0 })

    const saved: BuildRecipeFieldsFragment = {
      id: "rec-1",
      name: "Wrap in ZIP",
      description: "",
      ownerUserId: "u-1",
      ownerUsername: "alice",
      createdAt: "2026-12-18T10:00:00Z",
      updatedAt: "2026-12-18T10:00:00Z",
      nodes: [
        {
          ...in1,
          commands: null,
          compression: null,
          uniqueErrorCodes: null,
          maxTasks: null,
          failover: null,
          accepts: null,
        },
        {
          ...z1,
          schemaVersion: 1, // crate is now at v2 -> drift!
          commands: null,
          compression: null,
          uniqueErrorCodes: null,
          maxTasks: null,
          failover: null,
          accepts: null,
        },
      ],
      edges: [
        {
          id: "e1",
          sourceNodeId: "in1",
          targetNodeId: "z1",
          targetSlot: "files",
          position: 0,
          fileName: "",
          askFileName: false,
        },
      ],
    }

    const health = inspectRecipeHealth(saved, kinds)
    expect(health.status).toBe("drift")
    expect(summarizeRecipeChain(saved, kinds).chain).toBe("Primary File → crate · zip")

    const compatible = compatibleRecipesForBuild(
      {
        id: "b-1",
        description: "Built minion",
        moduleName: "bob",
        target: "exe",
        kind: "minion",
        platform: "windows/amd64",
        artifact: {
          filename: "app.exe",
          size: 1024,
          format: "exe",
          platform: "windows/amd64",
          traits: ["native"],
          deleted: false,
        },
      },
      [saved],
      kinds,
    )
    expect(compatible).toHaveLength(1)
    expect(compatible[0].inputNodeId).toBe("in1")
  })

  it("exports and imports recipes as portable JSON with schema drift and unknown-setting resilience", () => {
    const kinds = sampleKinds()
    const bob = kinds.get("bob")!
    const crate = kinds.get("crate")!

    const m1 = makeFactoryNodeDraft("m1", bob, bob.targets[0], { x: 60, y: 80 })
    const in1 = makeInputNodeDraft("in1", { x: 60, y: 240 }, "Readme")
    const z1 = makeFactoryNodeDraft("z1", crate, crate.targets[0], { x: 380, y: 120 })
    const i1 = makeFactoryNodeDraft("i1", crate, crate.targets[1], { x: 700, y: 120 })

    const edges: RecipeEdgeDraft[] = [
      { id: "e1", sourceNodeId: "m1", targetNodeId: "z1", targetSlot: "files", position: 0, fileName: "app.exe", askFileName: false },
      { id: "e2", sourceNodeId: "in1", targetNodeId: "z1", targetSlot: "files", position: 1, fileName: "", askFileName: true },
      { id: "e3", sourceNodeId: "z1", targetNodeId: "i1", targetSlot: "archive", position: 0, fileName: "", askFileName: false },
    ]

    expect(recipeExportFileName("Windows EXE → ZIP → ISO")).toBe("windows-exe-zip-iso.recipe.json")
    expect(recipeExportFileName("   ")).toBe("recipe.recipe.json")

    const json = exportRecipeJson(
      {
        name: "Windows EXE → ZIP → ISO",
        description: "Multi-step archive delivery",
        nodes: [m1, in1, z1, i1],
        edges,
      },
      kinds,
    )
    const rawDoc = JSON.parse(json)
    expect(rawDoc.format).toBe(RECIPE_EXPORT_FORMAT)
    expect(rawDoc.nodes).toHaveLength(4)
    expect(rawDoc.edges).toHaveLength(3)

    const roundTrip = parseRecipeImport(json, kinds)
    expect(roundTrip.ok).toBe(true)
    if (!roundTrip.ok) return
    expect(roundTrip.value.name).toBe("Windows EXE → ZIP → ISO")
    expect(roundTrip.value.description).toBe("Multi-step archive delivery")
    expect(roundTrip.value.notes).toEqual([])
    expect(roundTrip.value.nodes.map((n) => n.id)).toEqual(["m1", "in1", "z1", "i1"])
    expect(roundTrip.value.edges[0].fileName).toBe("app.exe")
    expect(roundTrip.value.edges[1].askFileName).toBe(true)
    expect(validateRecipeDraft(roundTrip.value.name, roundTrip.value.nodes, roundTrip.value.edges, kinds)).toEqual([])

    // Cross-instance drift & unknown setting filtering
    rawDoc.nodes[2].factory.schema_version = 99
    rawDoc.nodes[2].values = { obsolete_key: "secret" }
    const drifted = parseRecipeImport(JSON.stringify(rawDoc), kinds)
    expect(drifted.ok).toBe(true)
    if (drifted.ok) {
      expect(drifted.value.nodes[2].schemaVersion).toBe(2)
      expect(drifted.value.nodes[2].values).toEqual({})
      expect(drifted.value.notes).toEqual(
        expect.arrayContaining([
          expect.stringMatching(/schema v99.*v2/),
          expect.stringMatching(/obsolete_key/),
        ]),
      )
    }

    // Invalid format & cycle detection
    expect(parseRecipeImport("not json", kinds)).toEqual({ ok: false, error: expect.stringMatching(/^Not JSON:/) })
    expect(parseRecipeImport('{"format":"wrong"}', kinds)).toEqual({
      ok: false,
      error: expect.stringMatching(/logos\.build-recipe\.v1/),
    })

    rawDoc.edges.push({
      id: "cycle_edge",
      source_node_id: "i1",
      target_node_id: "z1",
      target_slot: "files",
      position: 2,
      file_name: "",
      ask_file_name: false,
    })
    expect(parseRecipeImport(JSON.stringify(rawDoc), kinds)).toEqual({
      ok: false,
      error: expect.stringMatching(/cycle/i),
    })

    // Incoming edge to minion node is rejected on import
    const badMinionEdge = JSON.parse(json)
    badMinionEdge.edges.push({
      id: "to_minion",
      source_node_id: "in1",
      target_node_id: "m1",
      target_slot: "payload",
      position: 0,
      file_name: "",
      ask_file_name: false,
    })
    expect(parseRecipeImport(JSON.stringify(badMinionEdge), kinds)).toEqual({
      ok: false,
      error: expect.stringMatching(/only bundle nodes accept upstream artifact inputs/),
    })
  })

  it("forces secret fields to Ask on Run, validates edge filename collisions, and hydrates file metadata on Build again", () => {
    expect(isAlwaysAskField({ type: "secret" })).toBe(true)
    expect(isAlwaysAskField({ type: "file" })).toBe(true)
    expect(isAlwaysAskField({ type: "credential" })).toBe(true)
    expect(isAlwaysAskField({ type: "string" })).toBe(false)

    const kinds = sampleKinds()
    const bob = kinds.get("bob")!
    const crate = kinds.get("crate")!
    const m1 = makeFactoryNodeDraft("m1", bob, bob.targets[0], { x: 0, y: 0 })
    const in1 = makeInputNodeDraft("in1", { x: 0, y: 200 }, "Second File")
    const z1 = makeFactoryNodeDraft("z1", crate, crate.targets[0], { x: 320, y: 100 })

    const dupEdges: RecipeEdgeDraft[] = [
      { id: "e1", sourceNodeId: "m1", targetNodeId: "z1", targetSlot: "files", position: 0, fileName: "App.exe", askFileName: false },
      { id: "e2", sourceNodeId: "in1", targetNodeId: "z1", targetSlot: "files", position: 1, fileName: "app.exe", askFileName: false },
    ]
    expect(validateRecipeDraft("Dup Names", [m1, in1, z1], dupEdges, kinds)).toEqual(
      expect.arrayContaining([expect.stringMatching(/Duplicate filename override/)]),
    )

    const snapInit = runInitFromBuildSnapshot({
      operationId: "op-1",
      description: "Prev recipe run",
      inputs: [
        {
          key: "in1",
          source: "file",
          buildId: null,
          fileId: "11111111-1111-4111-8111-111111111111",
          moduleName: "",
          target: "",
          description: "",
          filename: "loader.bin",
          size: 512,
          sha256: "abc",
          mediaType: "application/octet-stream",
          format: "",
          platform: "windows/amd64",
          traits: [],
          buildDeleted: false,
          metadata: { entry_offset: 64 },
          metadataFields: [
            {
              key: "entry_offset",
              label: "Entry Offset",
              description: null,
              type: "int",
              required: true,
              order: 1,
              group: null,
              unit: null,
              placeholder: null,
              default: 0,
              min: 0,
              max: null,
              pattern: null,
              maxLength: null,
              maxSize: null,
              accept: null,
              advanced: false,
              platforms: [],
              options: null,
              when: null,
            },
          ],
        },
      ],
      recipeSnapshot: {
        recipeId: "rec-1",
        recipeName: "Loader Chain",
        nodes: [
          {
            ...in1,
            commands: null,
            compression: null,
            uniqueErrorCodes: null,
            maxTasks: null,
            failover: null,
            accepts: null,
          },
          {
            ...z1,
            commands: null,
            compression: null,
            uniqueErrorCodes: null,
            maxTasks: null,
            failover: null,
            accepts: null,
          },
        ],
        edges: [
          {
            id: "e1",
            sourceNodeId: "in1",
            targetNodeId: "z1",
            targetSlot: "files",
            position: 0,
            fileName: "",
            askFileName: false,
          },
        ],
      },
    })
    expect(snapInit).not.toBeNull()
    const prefilled = snapInit!.prefillInputs?.in1?.[0]
    expect(prefilled?.source).toBe("file")
    if (prefilled?.source === "file") {
      expect(prefilled.metadata?.entry_offset).toEqual({ kind: "text", text: "64" })
    }
  })
})
