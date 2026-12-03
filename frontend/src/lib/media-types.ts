// Media types as a Content-Type header says them, for a field that holds one
// (protocol.FormatMediaType): common ones, each with a name and its file
// extensions, matched as they are typed by any part of the type, the name,
// or an extension ("exe", ".pdf"). A suggestion only: any type typed whole
// is taken as it is, and the module checks it.

export interface MediaType {
  /** The type: application/pdf. */
  type: string
  /** What it is: PDF document. */
  name: string
  /** Its file extensions, without the dot; none for a type of any file. */
  extensions: readonly string[]
}

/** The common types, most asked for first: the order of an empty query. */
export const MEDIA_TYPES: readonly MediaType[] = [
  { type: "application/octet-stream", name: "Any file (binary), saved", extensions: ["bin"] },
  { type: "application/vnd.microsoft.portable-executable", name: "Windows executable", extensions: ["exe", "dll"] },
  { type: "application/x-msdownload", name: "Windows executable (older name)", extensions: ["exe", "dll"] },
  { type: "application/x-msi", name: "Windows Installer package", extensions: ["msi"] },
  { type: "application/vnd.ms-cab-compressed", name: "Windows cabinet", extensions: ["cab"] },
  { type: "application/hta", name: "HTML application", extensions: ["hta"] },
  { type: "application/x-sh", name: "Shell script", extensions: ["sh"] },
  { type: "application/zip", name: "ZIP archive", extensions: ["zip"] },
  { type: "application/x-7z-compressed", name: "7-Zip archive", extensions: ["7z"] },
  { type: "application/vnd.rar", name: "RAR archive", extensions: ["rar"] },
  { type: "application/x-tar", name: "Tar archive", extensions: ["tar"] },
  { type: "application/gzip", name: "Gzip archive", extensions: ["gz", "tgz"] },
  { type: "application/x-bzip2", name: "Bzip2 archive", extensions: ["bz2"] },
  { type: "application/x-xz", name: "XZ archive", extensions: ["xz"] },
  { type: "application/zstd", name: "Zstandard archive", extensions: ["zst"] },
  { type: "application/x-iso9660-image", name: "Disc image", extensions: ["iso"] },
  { type: "application/x-apple-diskimage", name: "macOS disk image", extensions: ["dmg"] },
  { type: "application/vnd.debian.binary-package", name: "Debian package", extensions: ["deb"] },
  { type: "application/x-rpm", name: "RPM package", extensions: ["rpm"] },
  { type: "application/vnd.android.package-archive", name: "Android package", extensions: ["apk"] },
  { type: "application/java-archive", name: "Java archive", extensions: ["jar"] },
  { type: "application/wasm", name: "WebAssembly module", extensions: ["wasm"] },
  { type: "application/x-x509-ca-cert", name: "X.509 certificate", extensions: ["crt", "cer", "der"] },
  { type: "application/x-pem-file", name: "PEM file", extensions: ["pem"] },
  { type: "application/pdf", name: "PDF document", extensions: ["pdf"] },
  { type: "application/msword", name: "Word document (97-2003)", extensions: ["doc"] },
  {
    type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    name: "Word document",
    extensions: ["docx"],
  },
  { type: "application/vnd.ms-word.document.macroEnabled.12", name: "Word document with macros", extensions: ["docm"] },
  { type: "application/vnd.ms-excel", name: "Excel workbook (97-2003)", extensions: ["xls"] },
  {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    name: "Excel workbook",
    extensions: ["xlsx"],
  },
  { type: "application/vnd.ms-excel.sheet.macroEnabled.12", name: "Excel workbook with macros", extensions: ["xlsm"] },
  { type: "application/vnd.ms-powerpoint", name: "PowerPoint presentation (97-2003)", extensions: ["ppt"] },
  {
    type: "application/vnd.openxmlformats-officedocument.presentationml.presentation",
    name: "PowerPoint presentation",
    extensions: ["pptx"],
  },
  { type: "application/vnd.oasis.opendocument.text", name: "OpenDocument text", extensions: ["odt"] },
  { type: "application/rtf", name: "Rich Text document", extensions: ["rtf"] },
  { type: "application/json", name: "JSON", extensions: ["json"] },
  { type: "application/xml", name: "XML", extensions: ["xml"] },
  { type: "text/plain", name: "Plain text", extensions: ["txt", "log", "ini", "conf"] },
  { type: "text/plain; charset=utf-8", name: "Plain text, UTF-8", extensions: ["txt"] },
  { type: "text/html", name: "HTML page", extensions: ["html", "htm"] },
  { type: "text/css", name: "CSS stylesheet", extensions: ["css"] },
  { type: "text/javascript", name: "JavaScript", extensions: ["js", "mjs"] },
  { type: "text/csv", name: "CSV table", extensions: ["csv"] },
  { type: "text/markdown", name: "Markdown", extensions: ["md"] },
  { type: "image/png", name: "PNG image", extensions: ["png"] },
  { type: "image/jpeg", name: "JPEG image", extensions: ["jpg", "jpeg"] },
  { type: "image/gif", name: "GIF image", extensions: ["gif"] },
  { type: "image/webp", name: "WebP image", extensions: ["webp"] },
  { type: "image/svg+xml", name: "SVG image", extensions: ["svg"] },
  { type: "image/x-icon", name: "Icon", extensions: ["ico"] },
  { type: "image/bmp", name: "BMP image", extensions: ["bmp"] },
  { type: "audio/mpeg", name: "MP3 audio", extensions: ["mp3"] },
  { type: "audio/wav", name: "WAV audio", extensions: ["wav"] },
  { type: "audio/ogg", name: "Ogg audio", extensions: ["ogg", "oga"] },
  { type: "video/mp4", name: "MP4 video", extensions: ["mp4"] },
  { type: "video/webm", name: "WebM video", extensions: ["webm"] },
  { type: "font/woff2", name: "WOFF2 font", extensions: ["woff2"] },
  { type: "font/ttf", name: "TrueType font", extensions: ["ttf"] },
]

/**
 * The types a query names, at most limit: those whose type, name or an
 * extension has it ("pdf", "word", "vnd.ms", ".exe"); an extension typed
 * whole first, then types starting with it, then extensions starting with
 * it, then the rest, each in the list's order. An empty query: all.
 */
export function matchMediaTypes(query: string, types: readonly MediaType[] = MEDIA_TYPES, limit = 50): MediaType[] {
  const q = query.trim().toLowerCase()
  const ext = q.replace(/^\./, "")
  const rank = (m: MediaType): number => {
    if (q === "") return 0
    if (m.extensions.includes(ext)) return 0
    if (m.type.startsWith(q)) return 1
    if (m.extensions.some((e) => e.startsWith(ext))) return 2
    if (m.type.includes(q) || m.name.toLowerCase().includes(q)) return 3
    return -1
  }
  return types
    .map((m, i) => ({ m, i, r: rank(m) }))
    .filter(({ r }) => r >= 0)
    .sort((a, b) => a.r - b.r || a.i - b.i)
    .slice(0, limit)
    .map(({ m }) => m)
}
