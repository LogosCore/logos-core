import { describe, expect, it } from "vitest"
import { groupNameProblem, readDropped, takeDropped, type DropItemLike } from "./dropped-files"

// A file system's entries, as a browser hands them over in a drop.
function fileEntry(name: string): FileSystemFileEntry {
  return {
    name,
    isFile: true,
    isDirectory: false,
    file: (resolve: (f: File) => void) => resolve(new File([name], name)),
  } as unknown as FileSystemFileEntry
}

// A folder whose reader hands its entries over in batches of batchSize, then
// an empty one, as Chrome's does (100 at a time).
function folderEntry(name: string, children: FileSystemEntry[], batchSize = 2): FileSystemDirectoryEntry {
  return {
    name,
    isFile: false,
    isDirectory: true,
    createReader: () => {
      let at = 0
      return {
        readEntries: (resolve: (entries: FileSystemEntry[]) => void) => {
          const batch = children.slice(at, at + batchSize)
          at += batch.length
          resolve(batch)
        },
      }
    },
  } as unknown as FileSystemDirectoryEntry
}

function item(entry: FileSystemEntry | null, file: File | null = null, kind = "file"): DropItemLike {
  return { kind, getAsFile: () => file, webkitGetAsEntry: () => entry }
}

describe("dropped files", () => {
  it("reads a folder's files, its subfolders' too, past one batch of its reader", async () => {
    const tools = folderEntry("tools", [
      fileEntry("a.exe"),
      fileEntry("b.exe"),
      folderEntry("x64", [fileEntry("c.exe"), folderEntry("empty", [])]),
      fileEntry("README.md"),
    ])
    const dropped = takeDropped([item(tools)])
    expect(dropped.name).toBe("tools")
    const files = await readDropped(dropped.items)
    expect(files.map((f) => f.name)).toEqual(["a.exe", "b.exe", "c.exe", "README.md"])
  })

  it("names a new group after the first thing dropped, file or folder", async () => {
    const dropped = takeDropped([item(fileEntry("report.pdf")), item(folderEntry("loot", [fileEntry("hashes.txt")]))])
    expect(dropped.name).toBe("report.pdf")
    expect((await readDropped(dropped.items)).map((f) => f.name)).toEqual(["report.pdf", "hashes.txt"])
  })

  it("takes a file the browser gives no entry for, and leaves out what is not a file", async () => {
    const plain = new File(["x"], "plain.txt")
    const dropped = takeDropped([item(null, plain), item(null, null, "string")])
    expect(dropped.name).toBe("plain.txt")
    expect(await readDropped(dropped.items)).toEqual([plain])
    expect(takeDropped([])).toEqual({ items: [], name: "" })
  })

  it("says why core would refuse a group's name", () => {
    expect(groupNameProblem("Loot / host-a")).toBeNull()
    expect(groupNameProblem("  ")).toBe("A group needs a name")
    expect(groupNameProblem("two\nlines")).toBe("A group's name holds no control characters")
    expect(groupNameProblem("я".repeat(127))).toBeNull()
    expect(groupNameProblem("я".repeat(128))).toBe("A group's name is at most 255 bytes")
  })
})
