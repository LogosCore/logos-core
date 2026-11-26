import { useRef, useState, type DragEvent } from "react"
import { takeDropped, type Dropped } from "./dropped-files"

/**
 * Files dropped anywhere on a page, for one who may upload: over says to
 * show where they go while files are dragged over it. What was dropped is
 * taken while the drop's event lasts (its DataTransfer is emptied after); a
 * dropped folder's files are read after (readDropped).
 */
export function useFileDrop(enabled: boolean, onDrop: (dropped: Dropped) => void) {
  const [over, setOver] = useState(false)
  // Enter and leave fire for every element crossed: over until the last leave.
  const depth = useRef(0)
  const carriesFiles = (e: DragEvent) => enabled && e.dataTransfer.types.includes("Files")
  return {
    over,
    handlers: {
      onDragEnter: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        depth.current += 1
        setOver(true)
      },
      onDragOver: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        e.dataTransfer.dropEffect = "copy"
      },
      onDragLeave: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        depth.current = Math.max(0, depth.current - 1)
        if (depth.current === 0) setOver(false)
      },
      onDrop: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        depth.current = 0
        setOver(false)
        onDrop(takeDropped(e.dataTransfer.items))
      },
    },
  }
}
