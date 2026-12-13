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

export function formatRegValueData(type: string, data: unknown): string {
  if (data === null || data === undefined) return ""
  if (type === "dword" || type === "dword_be" || type === "qword") {
    try {
      const n = BigInt(String(data))
      const pad = type === "qword" ? 16 : 8
      return `0x${n.toString(16).padStart(pad, "0")} (${n.toString(10)})`
    } catch {
      return String(data)
    }
  }
  if (type === "multi_sz" && Array.isArray(data)) {
    return data.map(String).join(" · ")
  }
  if (typeof data === "object" && data !== null && "$bytes" in data && typeof (data as { $bytes?: unknown }).$bytes === "string") {
    try {
      const bin = atob((data as { $bytes: string }).$bytes)
      const bytes = Array.from(bin, (c) => c.charCodeAt(0).toString(16).padStart(2, "0"))
      return bytes.slice(0, 64).join(" ") + (bytes.length > 64 ? " …" : "")
    } catch {
      return String((data as { $bytes: string }).$bytes)
    }
  }
  if (Array.isArray(data)) return data.map(String).join(" · ")
  return String(data)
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
  if (typeof data === "object" && data !== null && "$bytes" in data && typeof (data as { $bytes?: unknown }).$bytes === "string") {
    try {
      const bin = atob((data as { $bytes: string }).$bytes)
      const hex = Array.from(bin, (c) => c.charCodeAt(0).toString(16).padStart(2, "0")).join("")
      return { type: nextType, data: hex }
    } catch {
      return { type: nextType, data: "" }
    }
  }
  return { type: nextType, data: typeof data === "string" ? data : "" }
}
