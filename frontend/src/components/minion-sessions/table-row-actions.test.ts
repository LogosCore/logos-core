import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import type { ConsoleCommand } from "./command-bar"
import type { TableColumn } from "./table-result"
import {
  buildRowActionArgs,
  buildRowActionDrafts,
  buildRowActionPrefill,
  matchEnumOption,
  resolveTableRowActions,
} from "./table-row-actions"

function field(partial: Partial<FieldDef> & Pick<FieldDef, "key" | "type" | "label">): FieldDef {
  return {
    required: false,
    default: null,
    order: 0,
    advanced: false,
    platforms: [],
    ...partial,
  }
}

const micFields: FieldDef[] = [
  field({
    key: "rate",
    type: "enum",
    label: "Sample rate",
    default: "16000",
    options: [
      { value: "8000", label: "8 kHz" },
      { value: "16000", label: "16 kHz" },
      { value: "24000", label: "24 kHz" },
      { value: "44100", label: "44.1 kHz" },
      { value: "48000", label: "48 kHz" },
    ],
  }),
  field({
    key: "channels",
    type: "enum",
    label: "Channels",
    default: "1",
    options: [
      { value: "1", label: "Mono" },
      { value: "2", label: "Stereo" },
    ],
  }),
  field({
    key: "device",
    type: "string",
    label: "Input",
    default: null,
  }),
]

const micCommand: ConsoleCommand = {
  id: "microphone",
  label: "Listen to the microphone",
  params: [],
  fields: micFields,
}

const audioColumns: TableColumn[] = [
  { key: "input", label: "Input", type: "string" },
  { key: "name", label: "Name", type: "string" },
  { key: "channels", label: "Channels", type: "int" },
  { key: "rate", label: "Rate", type: "int", unit: "Hz" },
]

describe("resolveTableRowActions", () => {
  it("keeps actions whose target command is in the session and drops missing/legacy targets", () => {
    const actions = [
      { id: "listen", label: "Listen", command: "microphone", mode: "prefill", params: [] },
      { id: "watch", label: "Watch", command: "webcam", mode: "prefill", params: [] },
    ]
    const resolved = resolveTableRowActions(actions, [micCommand])
    expect(resolved).toHaveLength(1)
    expect(resolved[0].id).toBe("listen")
    expect(resolved[0].target.id).toBe("microphone")
  })
})

describe("matchEnumOption", () => {
  const sizeField = field({
    key: "size",
    type: "enum",
    label: "Size",
    default: "640x480",
    options: [
      { value: "320x240", label: "320×240" },
      { value: "640x480", label: "640×480" },
      { value: "1280x720", label: "1280×720" },
      { value: "1920x1080", label: "1920×1080" },
    ],
  })

  it("matches exact and clamps out-of-range numeric values to nearest option", () => {
    expect(matchEnumOption(micFields[0], 48000)).toBe("48000")
    expect(matchEnumOption(micFields[0], 96000)).toBe("48000")
    expect(matchEnumOption(micFields[1], 4)).toBe("2")
  })

  it("matches camera size lists and stepwise ranges, preferring default when supported", () => {
    expect(matchEnumOption(sizeField, "1920x1080, 1280x720, 640x480")).toBe("640x480")
    expect(matchEnumOption(sizeField, "1920x1080, 1280x720")).toBe("1280x720")
    expect(matchEnumOption(sizeField, "160x120 to 1920x1080")).toBe("640x480")
  })
})

describe("buildRowActionDrafts and buildRowActionArgs", () => {
  const [action] = resolveTableRowActions(
    [
      {
        id: "listen",
        label: "Listen",
        command: "microphone",
        mode: "prefill",
        params: [
          { param: "device", columns: ["name", "input"] },
          { param: "channels", columns: ["channels"] },
          { param: "rate", columns: ["rate"] },
        ],
      },
    ],
    [micCommand],
  )

  it("uses primary column when non-empty (Linux Pulse source) and clamps numeric enums", () => {
    const linuxCells = ["Built-in Audio", "alsa_input.pci-0000_00_1f.3", 2, 48000]
    const drafts = buildRowActionDrafts(action, audioColumns, linuxCells)
    expect(drafts.device).toEqual({ kind: "text", text: "alsa_input.pci-0000_00_1f.3" })
    expect(drafts.channels).toEqual({ kind: "text", text: "2" })
    expect(drafts.rate).toEqual({ kind: "text", text: "48000" })
  })

  it("falls back to secondary column and keeps field default when cell is null (Windows waveIn)", () => {
    const winCells = ["Microphone (Realtek Audio)", null, 1, null]
    const drafts = buildRowActionDrafts(action, audioColumns, winCells)
    expect(drafts.device).toEqual({ kind: "text", text: "Microphone (Realtek Audio)" })
    expect(drafts.channels).toEqual({ kind: "text", text: "1" })
    expect(drafts.rate).toEqual({ kind: "text", text: "16000" })

    const args = buildRowActionArgs(action, audioColumns, winCells)
    expect(args).toEqual({ device: "Microphone (Realtek Audio)", channels: "1" })
  })

  it("populates all camera sizes as dynamic suggestions on string size param", () => {
    const webcamCommand: ConsoleCommand = {
      id: "webcam",
      label: "Watch the webcam",
      params: [
        {
          key: "size",
          type: "string",
          label: "Size",
          required: false,
          default: "640x480",
          pattern: "^[1-9][0-9]{1,3}x[1-9][0-9]{1,3}$",
          options: ["320x240", "640x480", "1280x720"],
        },
      ],
      fields: [
        field({
          key: "size",
          type: "string",
          label: "Size",
          default: "640x480",
          pattern: "^[1-9][0-9]{1,3}x[1-9][0-9]{1,3}$",
          options: [
            { value: "320x240", label: "320×240 (4:3)" },
            { value: "640x480", label: "640×480 (4:3)" },
            { value: "1280x720", label: "1280×720 (HD)" },
          ],
        }),
        field({ key: "device", type: "string", label: "Camera" }),
      ],
    }
    const [watchAction] = resolveTableRowActions(
      [
        {
          id: "watch",
          label: "Watch",
          command: "webcam",
          mode: "prefill",
          params: [
            { param: "device", columns: ["path", "camera"] },
            { param: "size", columns: ["sizes"] },
          ],
        },
      ],
      [webcamCommand],
    )
    const videoCols: TableColumn[] = [
      { key: "camera", label: "Camera", type: "string" },
      { key: "path", label: "Path", type: "string" },
      { key: "sizes", label: "Sizes", type: "string" },
    ]
    const cells = [
      "Integrated Camera",
      "/dev/video0",
      "1280x720, 960x540, 848x480, 640x480, 640x360, 424x240, 320x240, 320x180",
    ]
    const { command, drafts } = buildRowActionPrefill(watchAction, videoCols, cells)
    expect(drafts.device).toEqual({ kind: "text", text: "/dev/video0" })
    expect(drafts.size).toEqual({ kind: "text", text: "640x480" })
    expect(command.fields[0].options?.map((o) => o.value)).toEqual([
      "1280x720",
      "960x540",
      "848x480",
      "640x480",
      "640x360",
      "424x240",
      "320x240",
      "320x180",
    ])
    expect(command.fields[0].options?.[0].label).toBe("1280×720 (HD)")
    expect(command.fields[0].options?.[1].label).toBe("960×540")
  })
})
