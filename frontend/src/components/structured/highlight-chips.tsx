import { DndContext, KeyboardSensor, PointerSensor, closestCenter, useSensor, useSensors, type DragEndEvent } from "@dnd-kit/core"
import { SortableContext, horizontalListSortingStrategy, sortableKeyboardCoordinates, useSortable } from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import type { CSSProperties, HTMLAttributes } from "react"
import { HighlighterIcon, XIcon } from "lucide-react"
import { cn } from "@/lib/utils"
import { HIGHLIGHT_TONES } from "./highlights"

/**
 * The fields highlighted in every row, in a toolbar: each in its tone, with
 * a button to stop it. With onMove, they are dragged into another order (or
 * moved with the keyboard: focus one, Space, the arrows, Space): the order
 * their values go up front in rows, and their tones by place.
 */
export function HighlightChips({
  highlights,
  onToggle,
  onMove,
}: {
  highlights: readonly string[]
  onToggle: (path: string) => void
  onMove?: (from: number, to: number) => void
}) {
  // A plain click on × is not the start of a drag (8px, as the app's other
  // sortable lists).
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )
  if (highlights.length === 0) return null
  const sortable = onMove !== undefined && highlights.length > 1

  function dragEnd(e: DragEndEvent) {
    if (!onMove || !e.over || e.active.id === e.over.id) return
    onMove(highlights.indexOf(String(e.active.id)), highlights.indexOf(String(e.over.id)))
  }

  return (
    <span className="flex flex-wrap items-center gap-1.5" aria-label="Highlighted fields">
      {sortable ? (
        <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={dragEnd}>
          <SortableContext items={[...highlights]} strategy={horizontalListSortingStrategy}>
            {highlights.map((path, tone) => (
              <SortableChip key={path} path={path} tone={tone} onToggle={onToggle} />
            ))}
          </SortableContext>
        </DndContext>
      ) : (
        highlights.map((path, tone) => <Chip key={path} path={path} tone={tone} onToggle={onToggle} />)
      )}
    </span>
  )
}

/** A chip in a sortable toolbar: the whole chip is its handle. */
function SortableChip({ path, tone, onToggle }: { path: string; tone: number; onToggle: (path: string) => void }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: path })
  return (
    <Chip
      path={path}
      tone={tone}
      onToggle={onToggle}
      sortable={{ ref: setNodeRef, style: { transform: CSS.Translate.toString(transform), transition }, dragging: isDragging, props: { ...attributes, ...listeners } }}
    />
  )
}

function Chip({
  path,
  tone,
  onToggle,
  sortable,
}: {
  path: string
  tone: number
  onToggle: (path: string) => void
  /** What makes it draggable (SortableChip); none for a chip that stays. */
  sortable?: { ref: (el: HTMLElement | null) => void; style: CSSProperties; dragging: boolean; props: HTMLAttributes<HTMLElement> }
}) {
  return (
    <span
      ref={sortable?.ref}
      style={sortable?.style}
      className={cn(
        "inline-flex items-center gap-1 rounded-md py-0.5 pr-0.5 pl-1.5 font-mono text-xs",
        HIGHLIGHT_TONES[tone].chip,
        sortable && "cursor-grab touch-none active:cursor-grabbing",
        sortable?.dragging && "z-10 shadow-md",
      )}
      title={`${path}: its value up front in every row that has it${sortable ? "; drag to reorder" : ""}`}
      {...sortable?.props}
    >
      <HighlighterIcon className="size-3 shrink-0" aria-hidden />
      {path}
      <button
        type="button"
        className="cursor-pointer rounded p-0.5 hover:bg-foreground/10"
        aria-label={`Stop highlighting ${path}`}
        title="Stop highlighting"
        // Not the start of a drag, nor a keyboard pick of the chip.
        onPointerDown={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.stopPropagation()}
        onClick={() => onToggle(path)}
      >
        <XIcon className="size-3" />
      </button>
    </span>
  )
}
