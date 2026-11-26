// What a drop on the Files page holds: its files, and what a new group for
// them is named at first. A dropped folder's files come with it, those of
// its subfolders too: groups do not nest, so they all go into the one group.
//
// A DataTransfer is emptied once its drop handler returns, so takeDropped
// takes its entries then; readDropped reads the folders after.

/** One thing dropped: a file, or an entry of the browser's (a file or a folder) to read. */
export type DroppedItem = { kind: "file"; file: File } | { kind: "entry"; entry: FileSystemEntry }

export interface Dropped {
  items: DroppedItem[]
  /** What a new group for them is named at first: the first thing's name (a folder's, or a file's). */
  name: string
}

/** The DataTransferItem surface takeDropped reads: a browser's, or a test's. */
export interface DropItemLike {
  kind: string
  getAsFile(): File | null
  webkitGetAsEntry?(): FileSystemEntry | null
}

/** Takes a drop's things, in its handler. */
export function takeDropped(items: ArrayLike<DropItemLike>): Dropped {
  const out: DroppedItem[] = []
  for (const item of Array.from(items)) {
    if (item.kind !== "file") continue
    const entry = item.webkitGetAsEntry?.() ?? null
    if (entry) {
      out.push({ kind: "entry", entry })
      continue
    }
    const file = item.getAsFile()
    if (file) out.push({ kind: "file", file })
  }
  const first = out[0]
  const name = first === undefined ? "" : first.kind === "file" ? first.file.name : first.entry.name
  return { items: out, name }
}

/** Every file of what was dropped: the files, and every file in a folder and its subfolders, in order. */
export async function readDropped(items: readonly DroppedItem[]): Promise<File[]> {
  const files: File[] = []
  for (const item of items) {
    if (item.kind === "file") files.push(item.file)
    else await walk(item.entry, files)
  }
  return files
}

async function walk(entry: FileSystemEntry, into: File[]): Promise<void> {
  if (isFile(entry)) {
    into.push(await new Promise<File>((resolve, reject) => entry.file(resolve, reject)))
    return
  }
  if (isDirectory(entry)) {
    for (const child of await readAll(entry)) await walk(child, into)
  }
}

function isFile(entry: FileSystemEntry): entry is FileSystemFileEntry {
  return entry.isFile
}

function isDirectory(entry: FileSystemEntry): entry is FileSystemDirectoryEntry {
  return entry.isDirectory
}

/** A folder's entries: its reader hands them over a batch at a time (Chrome's: 100), then an empty one. */
async function readAll(dir: FileSystemDirectoryEntry): Promise<FileSystemEntry[]> {
  const reader = dir.createReader()
  const all: FileSystemEntry[] = []
  for (;;) {
    const batch = await new Promise<FileSystemEntry[]>((resolve, reject) => reader.readEntries(resolve, reject))
    if (batch.length === 0) return all
    all.push(...batch)
  }
}

/** Why core would refuse a group's name (operationfiles.CleanGroupName), or null: none, a control character, over 255 bytes. */
export function groupNameProblem(name: string): string | null {
  const trimmed = name.trim()
  if (trimmed === "") return "A group needs a name"
  // eslint-disable-next-line no-control-regex
  if (/[\u0000-\u001f\u007f-\u009f]/.test(trimmed)) return "A group's name holds no control characters"
  if (new TextEncoder().encode(trimmed).length > 255) return "A group's name is at most 255 bytes"
  return null
}
