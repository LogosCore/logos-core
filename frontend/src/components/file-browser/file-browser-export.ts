import { toast } from "sonner"
import { triggerDownload } from "@/lib/file-export"
import { tryRefresh } from "@/services/api-client"

const API_URL = (import.meta.env.VITE_API_URL as string | undefined) ?? "/api/v1"

function resolveAbsoluteApiBase(origin?: string): string {
  const base = API_URL.replace(/\/+$/, "")
  if (/^https?:\/\//i.test(base)) {
    return base
  }
  const host = (origin ?? (typeof window !== "undefined" ? window.location.origin : "https://localhost")).replace(/\/+$/, "")
  return `${host}${base.startsWith("/") ? "" : "/"}${base}`
}

export type SnapshotListFormat = "csv" | "tsv"

/** URL that streams a .zip of kept downloads for a session's machine (or a folder subtree). */
export function collectedZipUrl(sessionId: string, path?: string | null): string {
  const base = API_URL.replace(/\/+$/, "")
  const url = `${base}/sessions/${encodeURIComponent(sessionId)}/file-browser/export.zip`
  const trimmed = path?.trim() ?? ""
  if (!trimmed) return url
  return `${url}?path=${encodeURIComponent(trimmed)}`
}

/** URL that streams a flat CSV/TSV file list from a session's file browser snapshot. */
export function snapshotListUrl(
  sessionId: string,
  format: SnapshotListFormat,
  path?: string | null,
  includeDeleted = false,
): string {
  const base = API_URL.replace(/\/+$/, "")
  const url = `${base}/sessions/${encodeURIComponent(sessionId)}/file-browser/export.${format}`
  const params = new URLSearchParams()
  const trimmed = path?.trim() ?? ""
  if (trimmed) params.set("path", trimmed)
  if (includeDeleted) params.set("include_deleted", "true")
  const qs = params.toString()
  return qs ? `${url}?${qs}` : url
}

/** Computes a session's snapshot machine key (mirrors backend models.FsMachineKey). */
export function fsMachineKey(sessionId: string, machineId?: string | null): string {
  return machineId && !machineId.startsWith("ephemeral:") ? machineId : `session:${sessionId}`
}

/** Absolute read-only WebDAV root URL for a machine of an operation. */
export function machineDavUrl(operationId: string, machineKey: string, origin?: string): string {
  return `${resolveAbsoluteApiBase(origin)}/operations/${encodeURIComponent(operationId)}/machines/${encodeURIComponent(machineKey)}/dav/`
}

/** Legacy session-addressed WebDAV root, used until the machine key has loaded. */
export function sessionDavUrl(sessionId: string, origin?: string): string {
  return `${resolveAbsoluteApiBase(origin)}/sessions/${encodeURIComponent(sessionId)}/dav/`
}

/** Absolute read-only WebDAV root URL for all machines of an operation. */
export function operationDavUrl(operationId: string, origin?: string): string {
  return `${resolveAbsoluteApiBase(origin)}/operations/${encodeURIComponent(operationId)}/dav/`
}

/** Desktop file-manager WebDAV URL (webdavs:// for HTTPS, webdav:// for HTTP, e.g. KDE Dolphin). */
export function desktopDavUrl(httpDavUrl: string): string {
  if (/^https:\/\//i.test(httpDavUrl)) {
    return httpDavUrl.replace(/^https:\/\//i, "webdavs://")
  }
  if (/^http:\/\//i.test(httpDavUrl)) {
    return httpDavUrl.replace(/^http:\/\//i, "webdav://")
  }
  return httpDavUrl
}

/** Ready-to-run rclone copy command pulling over read-only WebDAV with a personal lgs_ API key. */
export function rcloneCopyCommand(davUrl: string, targetDir = "./collected-files"): string {
  return [
    "rclone copy \\",
    `  --webdav-url "${davUrl}" \\`,
    '  --webdav-user "logos" \\',
    '  --webdav-pass "$(rclone obscure "$LOGOS_API_KEY")" \\',
    `  :webdav: ${targetDir}`,
  ].join("\n")
}

/**
 * Checks via HEAD that at least one kept download matches (refreshing an
 * expired access cookie once if needed), then hands off to the browser's
 * native streaming download so large archives never buffer in JS memory.
 */
export async function downloadCollectedZip(sessionId: string, path?: string | null): Promise<boolean> {
  const url = collectedZipUrl(sessionId, path)
  try {
    let res = await fetch(url, { method: "HEAD", credentials: "include" })
    if (res.status === 401 && (await tryRefresh())) {
      res = await fetch(url, { method: "HEAD", credentials: "include" })
    }
    if (res.status === 404) {
      toast.info(path ? `No downloaded files under ${path} yet.` : "No downloaded files kept for this machine yet.")
      return false
    }
    if (!res.ok) {
      toast.error("Could not export collected files.")
      return false
    }
    triggerDownload(url, "")
    return true
  } catch {
    toast.error("Could not reach server to export collected files.")
    return false
  }
}

/**
 * Checks via HEAD that at least one file exists in the snapshot under path,
 * then triggers a native streaming CSV/TSV download.
 */
export async function downloadSnapshotList(
  sessionId: string,
  format: SnapshotListFormat,
  path?: string | null,
  includeDeleted = false,
): Promise<boolean> {
  const url = snapshotListUrl(sessionId, format, path, includeDeleted)
  try {
    let res = await fetch(url, { method: "HEAD", credentials: "include" })
    if (res.status === 401 && (await tryRefresh())) {
      res = await fetch(url, { method: "HEAD", credentials: "include" })
    }
    if (res.status === 404) {
      toast.info(path ? `No files in snapshot under ${path} yet.` : "No files in this machine's snapshot yet.")
      return false
    }
    if (!res.ok) {
      toast.error("Could not export file list.")
      return false
    }
    triggerDownload(url, "")
    return true
  } catch {
    toast.error("Could not reach server to export file list.")
    return false
  }
}
