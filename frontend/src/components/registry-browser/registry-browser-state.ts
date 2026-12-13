import { useCallback, useSyncExternalStore } from "react"

export function regNodeId(scopeKey: string, path: string): string {
  return `${scopeKey}\0${path.toLowerCase()}`
}

export function isHKCUPath(path: string | null): boolean {
  if (!path) return false
  const u = path.toUpperCase()
  return u === "HKCU" || u.startsWith("HKCU\\")
}

export interface RegistryBrowserState {
  /** Selected key path; null shows the hives overview. */
  path: string | null
  /** Active HKCU scope key when browsing HKCU. */
  hkcuScope: string | null
  showDeleted: boolean
  autoList: boolean
  sort: "name" | "type" | "size"
  desc: boolean
  /** Expanded tree nodes as `${scopeKey}\0${pathKey}`. */
  expanded: string[]
}

export const DEFAULT_REG_STATE: RegistryBrowserState = {
  path: null,
  hkcuScope: null,
  showDeleted: true,
  autoList: false,
  sort: "name",
  desc: false,
  expanded: [],
}

const SORTS = new Set(["name", "type", "size"])
const storageKey = (tabId: string) => `logos.regBrowser.${tabId}`

export function readRegState(stored: unknown): RegistryBrowserState {
  if (typeof stored !== "object" || stored === null) return DEFAULT_REG_STATE
  const s = stored as Record<string, unknown>
  return {
    path: typeof s.path === "string" && s.path !== "" ? s.path : null,
    hkcuScope: typeof s.hkcuScope === "string" && s.hkcuScope !== "" ? s.hkcuScope : null,
    showDeleted: typeof s.showDeleted === "boolean" ? s.showDeleted : DEFAULT_REG_STATE.showDeleted,
    autoList: s.autoList === true,
    sort: typeof s.sort === "string" && SORTS.has(s.sort) ? (s.sort as RegistryBrowserState["sort"]) : DEFAULT_REG_STATE.sort,
    desc: s.desc === true,
    expanded: Array.isArray(s.expanded) ? s.expanded.filter((p): p is string => typeof p === "string").slice(0, 500) : [],
  }
}

const cache = new Map<string, RegistryBrowserState>()
const listeners = new Set<() => void>()

function load(tabId: string): RegistryBrowserState {
  let s = cache.get(tabId)
  if (s) return s
  try {
    const raw = localStorage.getItem(storageKey(tabId))
    s = raw ? readRegState(JSON.parse(raw)) : DEFAULT_REG_STATE
  } catch {
    s = DEFAULT_REG_STATE
  }
  cache.set(tabId, s)
  return s
}

function save(tabId: string, next: RegistryBrowserState) {
  cache.set(tabId, next)
  try {
    localStorage.setItem(storageKey(tabId), JSON.stringify(next))
  } catch {
    // Ignored when storage is unavailable.
  }
  for (const fn of listeners) fn()
}

export function setRegistryBrowserState(tabId: string, patch: Partial<RegistryBrowserState>) {
  save(tabId, { ...load(tabId), ...patch })
}

export function moveRegistryBrowserState(fromTabId: string, toTabId: string) {
  const s = load(fromTabId)
  cache.delete(fromTabId)
  try {
    localStorage.removeItem(storageKey(fromTabId))
  } catch {
    // Ignore.
  }
  save(toTabId, s)
}

export function dropRegistryBrowserState(tabId: string) {
  cache.delete(tabId)
  try {
    localStorage.removeItem(storageKey(tabId))
  } catch {
    // Ignore.
  }
  for (const fn of listeners) fn()
}

export function useRegistryBrowserState(tabId: string) {
  const state = useSyncExternalStore(
    (cb) => {
      listeners.add(cb)
      return () => listeners.delete(cb)
    },
    () => load(tabId),
  )
  const update = useCallback(
    (patch: Partial<RegistryBrowserState>) => setRegistryBrowserState(tabId, patch),
    [tabId],
  )
  return [state, update] as const
}
