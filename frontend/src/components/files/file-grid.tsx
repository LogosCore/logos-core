import { forwardRef, useState, type CSSProperties, type ReactNode } from "react"
import { VirtuosoGrid } from "react-virtuoso"
import { LoaderIcon } from "lucide-react"
import { ContextMenuTarget } from "@/components/ui/context-menu-row"
import { Skeleton } from "@/components/ui/skeleton"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { imagePreviewFormat } from "@/components/file-preview/image"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"

type FileTile = OperationFileFieldsFragment

// A picture up to this size is its own thumbnail (the browser scales the
// whole file down); a larger one keeps its icon.
const THUMBNAIL_MAX_BYTES = 8 * 1024 * 1024

// As many tiles a line as fit, each at least this wide.
const GRID = "grid grid-cols-[repeat(auto-fill,minmax(6.5rem,1fr))] gap-1 px-2"

// VirtuosoGrid's list: the tiles' grid (its own div, which it measures).
// Its top and bottom padding are VirtuosoGrid's (inline: the room of the
// tiles not drawn), so the space above and below the tiles is Header's
// and Footer's.
const List = forwardRef<HTMLDivElement, { className?: string; style?: CSSProperties; children?: ReactNode }>(function List(
  { className, style, children },
  ref,
) {
  return (
    <div ref={ref} style={style} className={cn(GRID, className)}>
      {children}
    </div>
  )
})

const Header = () => <div className="h-2" />

/**
 * A group's files as an open folder in a file manager shows them: a tile
 * each, a picture's thumbnail or its kind's icon, large, its name (two
 * lines at most) and size under it, newest first, the server's pages loaded as the grid scrolls (only the
 * tiles in sight drawn). A click picks a file, a double click shows it;
 * right-click, or the ⋯ on a hovered or picked tile, opens its menu.
 */
export function FileGrid({
  files,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  pickedId,
  onPick,
  onShow,
  menu,
}: {
  files: FileTile[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  pickedId: string | null
  onPick: (f: FileTile) => void
  onShow: (f: FileTile) => void
  /** A file's menu: its ContextMenuItems. */
  menu: (f: FileTile) => ReactNode
}) {
  if (isLoading) {
    return (
      <div className={cn(GRID, "py-2")} aria-busy>
        {Array.from({ length: 8 }, (_, i) => (
          <div key={i} className="flex flex-col items-center gap-2 p-2">
            <Skeleton className="size-12 rounded-md" />
            <Skeleton className="h-3 w-16" />
          </div>
        ))}
      </div>
    )
  }
  if (files.length === 0) return <p className="m-auto p-4 text-sm text-muted-foreground">No files.</p>
  return (
    <VirtuosoGrid
      className="min-h-0 flex-1"
      data={files}
      computeItemKey={(_, f) => f.id}
      components={{
        List,
        Header,
        Footer: () =>
          isFetchingNextPage ? (
            <div className="flex justify-center py-2">
              <LoaderIcon className="size-4 animate-spin text-muted-foreground" />
            </div>
          ) : (
            <div className="h-2" />
          ),
      }}
      endReached={() => {
        if (hasNextPage && !isFetchingNextPage) fetchNextPage()
      }}
      itemContent={(_, f) => {
        const picked = f.id === pickedId
        return (
          <ContextMenuTarget
            className={cn(
              // One height for all (the grid measures one tile), room for the
              // picture, two lines of name and the size (none of them shrinks:
              // a squeezed name is cut mid-line), what is left below.
              "group relative flex h-[8.5rem] flex-col items-center gap-1 rounded-lg px-1.5 pt-2.5 pb-2 text-center outline-none transition-colors",
              "hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring/50",
              picked && "bg-accent ring-1 ring-primary/40 hover:bg-accent",
            )}
            onOpen={() => onPick(f)}
            onDoubleClick={() => onShow(f)}
            menu={menu(f)}
            menuLabel="File actions"
            menuButtonSize="icon-xs"
          >
            {(menuButton) => (
              <>
                <TilePicture file={f} />
                <span className="line-clamp-2 w-full shrink-0 text-xs leading-snug wrap-anywhere" title={f.name}>
                  {f.name}
                </span>
                <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums" title={`${f.size.toLocaleString("en-US")} bytes`}>
                  {formatBytes(f.size)}
                </span>
                {/* Over the tile's corner, seen on a hovered, focused or picked tile. */}
                <span
                  className={cn(
                    "absolute top-0.5 right-0.5 opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100",
                    picked && "opacity-100",
                  )}
                >
                  {menuButton}
                </span>
              </>
            )}
          </ContextMenuTarget>
        )
      }}
    />
  )
}

/**
 * A tile's picture: a browser-drawn image's own thumbnail (loaded when its
 * tile comes into sight), else, or when it fails, its kind's icon.
 */
function TilePicture({ file: f }: { file: FileTile }) {
  const [failed, setFailed] = useState(false)
  const thumbnail = !failed && f.size > 0 && f.size <= THUMBNAIL_MAX_BYTES && imagePreviewFormat(f.contentType, f.name) === "native"
  return (
    <span className="flex size-14 shrink-0 items-center justify-center">
      {thumbnail ? (
        <img
          src={`${operationFileUrl(f.id)}?preview=1`}
          alt=""
          loading="lazy"
          decoding="async"
          draggable={false}
          // A checkerboard under a transparent picture, as the preview's:
          // its transparency shows as such.
          className="max-h-full max-w-full rounded-sm object-contain shadow-sm ring-1 ring-foreground/10 [background:repeating-conic-gradient(var(--color-muted)_0_25%,var(--color-background)_0_50%)_0_0/8px_8px]"
          onError={() => setFailed(true)}
        />
      ) : (
        <FileTypeIcon contentType={f.contentType} filename={f.name} className="size-11 text-muted-foreground" strokeWidth={1.25} />
      )}
    </span>
  )
}
