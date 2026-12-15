// Types and helpers for reg_key and reg_walk task results and Registry Browser values.

export interface RegSubkeyData {
  name: string
  modified?: number
}

export interface RegValueData {
  name: string
  type: string
  raw_type?: number
  size?: number
  data?: unknown
  truncated?: boolean
}

export interface RegKeyData {
  path: string
  parent?: string
  modified?: number
  sid?: string
  user?: string
  subkeys: RegSubkeyData[]
  values: RegValueData[]
}

export interface RegWalkData {
  root: string
  keys: number
  values: number
  matches?: number
  unread?: number
  skipped?: number
  current?: string
  sid?: string
  user?: string
}

export interface RegUserEntry {
  sid: string
  user?: string
  profile_path?: string
  loaded: boolean
}

export interface RegUsersData {
  users: RegUserEntry[]
}

export function hkcuScopeFor(sid?: string, user?: string): string | undefined {
  if (sid) return `sid:${sid.toUpperCase()}`
  if (user) return `user:${user.toLowerCase()}`
  return undefined
}

export function readRegKey(data: unknown): RegKeyData | null {
  if (!data || typeof data !== "object" || Array.isArray(data)) return null
  const r = data as Record<string, unknown>
  if (typeof r.path !== "string") return null
  const subkeys: RegSubkeyData[] = Array.isArray(r.subkeys)
    ? r.subkeys
        .filter((x): x is Record<string, unknown> => !!x && typeof x === "object" && typeof (x as Record<string, unknown>).name === "string")
        .map((x) => ({ name: String(x.name), modified: typeof x.modified === "number" ? x.modified : undefined }))
    : []
  const values: RegValueData[] = Array.isArray(r.values)
    ? r.values
        .filter((x): x is Record<string, unknown> => !!x && typeof x === "object" && typeof (x as Record<string, unknown>).type === "string")
        .map((x) => ({
          name: typeof x.name === "string" ? x.name : "",
          type: String(x.type),
          raw_type: typeof x.raw_type === "number" ? x.raw_type : undefined,
          size: typeof x.size === "number" ? x.size : undefined,
          data: x.data,
          truncated: x.truncated === true,
        }))
    : []
  return {
    path: r.path,
    parent: typeof r.parent === "string" ? r.parent : undefined,
    modified: typeof r.modified === "number" ? r.modified : undefined,
    sid: typeof r.sid === "string" ? r.sid : undefined,
    user: typeof r.user === "string" ? r.user : undefined,
    subkeys,
    values,
  }
}

export function readRegWalk(data: unknown): RegWalkData | null {
  if (!data || typeof data !== "object" || Array.isArray(data)) return null
  const r = data as Record<string, unknown>
  if (typeof r.root !== "string") return null
  return {
    root: r.root,
    keys: typeof r.keys === "number" ? r.keys : 0,
    values: typeof r.values === "number" ? r.values : 0,
    matches: typeof r.matches === "number" ? r.matches : undefined,
    unread: typeof r.unread === "number" ? r.unread : undefined,
    skipped: typeof r.skipped === "number" ? r.skipped : undefined,
    current: typeof r.current === "string" ? r.current : undefined,
    sid: typeof r.sid === "string" ? r.sid : undefined,
    user: typeof r.user === "string" ? r.user : undefined,
  }
}

export function readRegUsers(data: unknown): RegUsersData | null {
  if (!data || typeof data !== "object" || Array.isArray(data)) return null
  const r = data as Record<string, unknown>
  const raw = Array.isArray(r.users) ? r.users : []
  const users: RegUserEntry[] = []
  for (const item of raw) {
    if (!item || typeof item !== "object") continue
    const u = item as Record<string, unknown>
    if (typeof u.sid !== "string" || !u.sid) continue
    users.push({
      sid: u.sid,
      user: typeof u.user === "string" ? u.user : undefined,
      profile_path: typeof u.profile_path === "string" ? u.profile_path : undefined,
      loaded: u.loaded === true,
    })
  }
  return { users }
}

export function regCrumbs(path: string): { label: string; path: string }[] {
  const parts = path.split("\\").filter(Boolean)
  const out: { label: string; path: string }[] = []
  let acc = ""
  for (const p of parts) {
    acc = acc ? `${acc}\\${p}` : p
    out.push({ label: p, path: acc })
  }
  return out
}

const REG_TYPE_LABELS: Record<string, string> = {
  none: "REG_NONE",
  sz: "REG_SZ",
  expand_sz: "REG_EXPAND_SZ",
  binary: "REG_BINARY",
  dword: "REG_DWORD",
  dword_be: "REG_DWORD_BIG_ENDIAN",
  link: "REG_LINK",
  multi_sz: "REG_MULTI_SZ",
  resource_list: "REG_RESOURCE_LIST",
  full_resource_descriptor: "REG_FULL_RESOURCE_DESCRIPTOR",
  resource_requirements_list: "REG_RESOURCE_REQUIREMENTS_LIST",
  qword: "REG_QWORD",
}

export function regTypeLabel(type: string, rawType?: number | null): string {
  if (REG_TYPE_LABELS[type]) return REG_TYPE_LABELS[type]
  if (type === "other" && rawType != null) return `REG_${rawType}`
  return type
}

export interface RegBinaryData {
  bytes: Uint8Array
  base64: string
}

const PREVIEW_HEX_BYTES = 64

export function extractRegValueBytes(data: unknown): RegBinaryData | null {
  if (!data || typeof data !== "object" || Array.isArray(data)) return null
  const obj = data as Record<string, unknown>
  let b64: string | null = null
  if (typeof obj.$bytes === "string") {
    b64 = obj.$bytes
  } else if (typeof obj.Data === "string" && (obj.Subtype === undefined || typeof obj.Subtype === "number")) {
    // Defensive fallback if raw BSON primitive.Binary ever reaches the client.
    b64 = obj.Data
  }
  if (b64 === null) return null
  try {
    const bin = atob(b64)
    const bytes = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i++) {
      bytes[i] = bin.charCodeAt(i)
    }
    return { bytes, base64: b64 }
  } catch {
    return null
  }
}

export function bytesToHex(bytes: Uint8Array, sep = " "): string {
  if (bytes.length === 0) return ""
  const parts = new Array<string>(bytes.length)
  for (let i = 0; i < bytes.length; i++) {
    parts[i] = bytes[i].toString(16).padStart(2, "0")
  }
  return parts.join(sep)
}

export function formatRegIntParts(type: string, data: unknown): { hex: string; dec: string } | null {
  if (type !== "dword" && type !== "dword_be" && type !== "qword") return null
  if (data === null || data === undefined) return null
  try {
    const n = BigInt(String(data))
    const pad = type === "qword" ? 16 : 8
    return {
      hex: `0x${n.toString(16).padStart(pad, "0")}`,
      dec: n.toString(10),
    }
  } catch {
    return null
  }
}

// Single-line preview for table cells (binary values are capped to PREVIEW_HEX_BYTES
// so large blobs don't stall DOM rendering). Never use this for clipboard copy.
export function formatRegValueData(type: string, data: unknown): string {
  if (data === null || data === undefined) return ""
  const intParts = formatRegIntParts(type, data)
  if (intParts) {
    return `${intParts.hex} (${intParts.dec})`
  }
  if (type === "multi_sz" && Array.isArray(data)) {
    return data.map(String).join(" · ")
  }
  const bin = extractRegValueBytes(data)
  if (bin) {
    const slice = bin.bytes.length > PREVIEW_HEX_BYTES ? bin.bytes.subarray(0, PREVIEW_HEX_BYTES) : bin.bytes
    return bytesToHex(slice, " ") + (bin.bytes.length > PREVIEW_HEX_BYTES ? " …" : "")
  }
  if (Array.isArray(data)) return data.map(String).join(" · ")
  if (typeof data === "object") {
    try {
      return JSON.stringify(data)
    } catch {
      return String(data)
    }
  }
  return String(data)
}

// Lossless full representation for clipboard copy — never truncates.
export function formatRegValueCopy(type: string, data: unknown): string {
  if (data === null || data === undefined) return ""
  const intParts = formatRegIntParts(type, data)
  if (intParts) {
    return intParts.dec
  }
  if (type === "multi_sz" && Array.isArray(data)) {
    return data.map(String).join("\n")
  }
  const bin = extractRegValueBytes(data)
  if (bin) {
    return bytesToHex(bin.bytes, " ")
  }
  if (Array.isArray(data)) return data.map(String).join("\n")
  if (typeof data === "object") {
    try {
      return JSON.stringify(data)
    } catch {
      return String(data)
    }
  }
  return String(data)
}

export function formatHexDump(bytes: Uint8Array, limit?: number): { text: string; shown: number; total: number } {
  const total = bytes.length
  const shown = limit !== undefined && limit < total ? limit : total
  if (shown === 0) return { text: "", shown: 0, total }
  const lines: string[] = []
  for (let offset = 0; offset < shown; offset += 16) {
    const end = Math.min(offset + 16, shown)
    const addr = offset.toString(16).padStart(8, "0")
    let hexLeft = ""
    let hexRight = ""
    let ascii = ""
    for (let i = 0; i < 16; i++) {
      const idx = offset + i
      if (idx < end) {
        const b = bytes[idx]
        const h = b.toString(16).padStart(2, "0")
        if (i < 8) hexLeft += (i === 0 ? "" : " ") + h
        else hexRight += (i === 8 ? "" : " ") + h
        ascii += b >= 0x20 && b <= 0x7e ? String.fromCharCode(b) : "."
      } else {
        if (i < 8) hexLeft += (i === 0 ? "" : " ") + "  "
        else hexRight += (i === 8 ? "" : " ") + "  "
      }
    }
    lines.push(`${addr}  ${hexLeft}  ${hexRight}  |${ascii}|`)
  }
  return { text: lines.join("\n"), shown, total }
}

export function downloadRegValueBytes(name: string, bytes: Uint8Array): void {
  const safe = (name || "default").replace(/[^a-zA-Z0-9._-]+/g, "_").replace(/^_+|_+$/g, "") || "value"
  const copy = new Uint8Array(bytes.byteLength)
  copy.set(bytes)
  const blob = new Blob([copy], { type: "application/octet-stream" })
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = `${safe}.bin`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

export function regValueToEditable(type: string, data: unknown): { type: string; data?: unknown } {
  const supported = new Set(["sz", "expand_sz", "multi_sz", "dword", "dword_be", "qword", "binary", "none"])
  const nextType = supported.has(type) ? type : "binary"
  if (nextType === "sz" || nextType === "expand_sz") {
    return { type: nextType, data: typeof data === "string" ? data : "" }
  }
  if (nextType === "multi_sz") {
    return { type: nextType, data: Array.isArray(data) ? data.map(String) : [] }
  }
  if (nextType === "dword" || nextType === "dword_be" || nextType === "qword") {
    return { type: nextType, data: data !== undefined && data !== null ? String(data) : "0" }
  }
  const bin = extractRegValueBytes(data)
  if (bin) {
    return { type: nextType, data: bytesToHex(bin.bytes, "") }
  }
  return { type: nextType, data: typeof data === "string" ? data : "" }
}
