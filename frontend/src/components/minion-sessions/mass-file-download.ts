// A mass_file_download task's data (docs: contracts/task-results-and-actions.md):
// where a multi-file download stands, the latest part's.

export interface MassFileDownload {
  /** Directory walked, when walking; omitted for non-walk collectors. */
  root?: string
  matched: number
  downloaded: number
  bytes: number
  failed: number
  skipped: number
  folders: number
  entries: number
  unread: number
  /** Path currently being read or sent; omitted once ended. */
  current?: string
}

const count = (v: unknown): number => {
  if (typeof v === "number" && Number.isFinite(v) && v >= 0) return v
  if (typeof v === "string" && /^\d+$/.test(v)) return Number(v)
  return 0
}

/** The data as a mass_file_download progress record, or null when not an object. */
export function readMassFileDownload(data: unknown): MassFileDownload | null {
  if (typeof data !== "object" || data === null || Array.isArray(data)) return null
  const d = data as Record<string, unknown>
  return {
    root: typeof d.root === "string" && d.root !== "" ? d.root : undefined,
    matched: count(d.matched),
    downloaded: count(d.downloaded),
    bytes: count(d.bytes),
    failed: count(d.failed),
    skipped: count(d.skipped),
    folders: count(d.folders),
    entries: count(d.entries),
    unread: count(d.unread),
    current: typeof d.current === "string" && d.current !== "" ? d.current : undefined,
  }
}
