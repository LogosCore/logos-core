// Shared client-side file-export primitives for the Findings export actions
// (credentials, hashes). The browser-download mechanics, the format union, and
// the format-agnostic CSV / filename encoders live here. Per-entity column
// selection and JSON shape live in the entity modules (credential-export.ts,
// hash-export.ts), which delegate the mechanical bits back to this file.

export type ExportFormat = "json" | "csv"

// The `<a download>` click dance, shared by every client-side download. Takes a
// ready-to-use href (blob: or data: URL) so both blob and data-URL callers
// reuse one code path.
export function triggerDownload(href: string, filename: string): void {
  const a = document.createElement("a")
  a.href = href
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
}

export function downloadBlob(
  content: string,
  filename: string,
  mime: string,
): void {
  const blob = new Blob([content], { type: `${mime};charset=utf-8` })
  const url = URL.createObjectURL(blob)
  triggerDownload(url, filename)
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// Date-stamped, slugified download name: `<prefix>-<slug>-<YYYY-MM-DD>.<ext>`.
// `label` is reduced to filename-safe characters; an empty slug falls back to
// "export". The entity modules supply their own `prefix` ("credentials",
// "hashes"); `ext` is any file extension ("json", "csv", "png", "svg").
export function buildExportFilename(
  prefix: string,
  label: string,
  ext: string,
): string {
  const date = new Date().toISOString().slice(0, 10)
  const safe = label.replace(/[^a-zA-Z0-9._-]+/g, "-").replace(/^-+|-+$/g, "")
  const slug = safe || "export"
  return `${prefix}-${slug}-${date}.${ext}`
}
