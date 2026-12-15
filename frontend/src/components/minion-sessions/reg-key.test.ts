import { describe, expect, it } from "vitest"
import {
  bytesToHex,
  extractRegValueBytes,
  formatHexDump,
  formatRegIntParts,
  formatRegValueCopy,
  formatRegValueData,
  regValueToEditable,
} from "./reg-key"

function toBase64(bytes: Uint8Array): string {
  let s = ""
  for (let i = 0; i < bytes.length; i++) s += String.fromCharCode(bytes[i])
  return btoa(s)
}

describe("reg-key value formatting and lossless copy", () => {
  it("extracts bytes from $bytes and BSON fallback shapes", () => {
    const raw = new Uint8Array([0x98, 0xef, 0xa8, 0x62])
    const b64 = toBase64(raw)

    const fromWire = extractRegValueBytes({ $bytes: b64 })
    expect(fromWire).not.toBeNull()
    expect(Array.from(fromWire!.bytes)).toEqual([0x98, 0xef, 0xa8, 0x62])
    expect(fromWire!.base64).toBe(b64)

    const fromBson = extractRegValueBytes({ Subtype: 0, Data: b64 })
    expect(fromBson).not.toBeNull()
    expect(Array.from(fromBson!.bytes)).toEqual([0x98, 0xef, 0xa8, 0x62])
  })

  it("caps preview at 64 bytes but never truncates copy output", () => {
    const raw = new Uint8Array(100)
    for (let i = 0; i < raw.length; i++) raw[i] = i
    const data = { $bytes: toBase64(raw) }

    const preview = formatRegValueData("binary", data)
    expect(preview.endsWith(" …")).toBe(true)
    expect(preview.split(" ").length).toBe(65) // 64 hex bytes + "…"

    const copied = formatRegValueCopy("binary", data)
    expect(copied.includes("…")).toBe(false)
    expect(copied).toBe(bytesToHex(raw, " "))
    expect(copied.split(" ").length).toBe(100)
  })

  it("formats multi_sz with separator for preview and newlines for copy", () => {
    const list = ["first", "second", "third"]
    expect(formatRegValueData("multi_sz", list)).toBe("first · second · third")
    expect(formatRegValueCopy("multi_sz", list)).toBe("first\nsecond\nthird")
  })

  it("formats dword/qword hex and decimal parts", () => {
    expect(formatRegIntParts("dword", 8080)).toEqual({ hex: "0x00001f90", dec: "8080" })
    expect(formatRegValueData("dword", 8080)).toBe("0x00001f90 (8080)")
    expect(formatRegValueCopy("dword", 8080)).toBe("8080")
    expect(formatRegIntParts("qword", "18446744073709551615")).toEqual({
      hex: "0xffffffffffffffff",
      dec: "18446744073709551615",
    })
  })

  it("converts binary values to compact hex for editing", () => {
    const raw = new Uint8Array([0x01, 0x02, 0xab, 0xff])
    expect(regValueToEditable("binary", { $bytes: toBase64(raw) })).toEqual({
      type: "binary",
      data: "0102abff",
    })
  })

  it("renders a classic 16-byte hex + ASCII dump with optional limit", () => {
    const raw = new Uint8Array(Array.from("Hello, Registry!12", (c) => c.charCodeAt(0)))
    const full = formatHexDump(raw)
    expect(full.shown).toBe(18)
    expect(full.total).toBe(18)
    expect(full.text).toContain("00000000  48 65 6c 6c 6f 2c 20 52  65 67 69 73 74 72 79 21  |Hello, Registry!|")
    expect(full.text).toContain("00000010  31 32")

    const partial = formatHexDump(raw, 16)
    expect(partial.shown).toBe(16)
    expect(partial.total).toBe(18)
    expect(partial.text.split("\n")).toHaveLength(1)
  })
})
