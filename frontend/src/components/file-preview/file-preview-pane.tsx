import { useRef, useState, type ReactElement, type ReactNode } from "react"
import { CodeIcon, ExternalLinkIcon, FileTextIcon, WrapTextIcon } from "lucide-react"
import { useTheme } from "next-themes"
import Lightbox from "yet-another-react-lightbox"
import Zoom from "yet-another-react-lightbox/plugins/zoom"
import Fullscreen from "yet-another-react-lightbox/plugins/fullscreen"
import "yet-another-react-lightbox/styles.css"

import { Button } from "@/components/ui/button"
import { FileTextPreview } from "./file-text-preview"
import type { FilePreviewKind } from "./kind"
import { FilePreviewPanel } from "./preview-panel"
import { useRenderedPreview } from "./source"
import { useDecodedImage } from "./use-decoded-image"
import "./file-preview.css"

// A file's preview filling the space it is given, for a dialog or pane that
// shows one file (the Files page, build sidecars, the session console's file
// view). Plain text uses the virtualized in-DOM FileTextPreview (search, line
// numbers, wrap, copy); images, PDFs and media render natively (with Open in
// new tab); structured/office/HTML formats render in the sandboxed frame.

const WRAP_STORAGE_KEY = "logos:file-preview-wrap"

function readStoredWrap(): boolean {
  try {
    return window.localStorage.getItem(WRAP_STORAGE_KEY) === "1"
  } catch {
    return false
  }
}

function writeStoredWrap(wrap: boolean): void {
  try {
    window.localStorage.setItem(WRAP_STORAGE_KEY, wrap ? "1" : "0")
  } catch {
    // Ignore storage quota / private-browsing failures.
  }
}

export function FilePreviewPane({
  url,
  kind,
  filename,
  size,
  toolbar,
}: {
  /** The file's bytes; with ?preview=1, served inline (kind.ts). */
  url: string
  kind: FilePreviewKind
  filename: string
  size: number
  /** Renders the parent's toolbar row with preview-specific tools at its end. */
  toolbar?: (tools: ReactNode) => ReactNode
}): ReactElement {
  const inlineUrl = `${url}${url.includes("?") ? "&" : "?"}preview=1`
  const { resolvedTheme } = useTheme()
  const [wrap, setWrap] = useState<boolean>(readStoredWrap)
  const [rawMode, setRawMode] = useState(false)

  const toggleWrap = () => {
    setWrap((w) => {
      const next = !w
      writeStoredWrap(next)
      return next
    })
  }

  const canToggleRaw = kind.renderedKind === "markdown" || kind.renderedKind === "csv"
  const useTextPane = kind.renderedKind === "text" || (canToggleRaw && rawMode)
  const canToggleSrcdocWrap =
    kind.renderedKind === "json" || kind.renderedKind === "yaml" || kind.renderedKind === "script"

  const rendered = useRenderedPreview(
    url,
    kind.renderedKind,
    kind.renderedKind !== null && !useTextPane,
    resolvedTheme === "dark" ? "dim" : "light",
    filename,
    canToggleSrcdocWrap && wrap,
  )
  const containerRef = useRef<HTMLDivElement>(null)
  const imageRef = useRef<HTMLDivElement>(null)
  const decoded = useDecodedImage(
    kind.imageFormat === "native" ? null : kind.imageFormat,
    url,
    size,
    imageRef,
    true,
  )
  const [lightbox, setLightbox] = useState(false)
  const [imageFailed, setImageFailed] = useState(false)

  const rawToggle = canToggleRaw ? (
    <Button
      type="button"
      variant={rawMode ? "secondary" : "ghost"}
      size="xs"
      aria-pressed={rawMode}
      onClick={() => setRawMode((r) => !r)}
      title={rawMode ? "Show rendered preview" : "Show raw text with search"}
    >
      {rawMode ? <FileTextIcon /> : <CodeIcon />}
      {rawMode ? "Rendered" : "Raw"}
    </Button>
  ) : null

  if (useTextPane) {
    return (
      <FileTextPreview
        url={url}
        filename={filename}
        wrap={wrap}
        onToggleWrap={toggleWrap}
        extraTools={rawToggle}
        toolbar={toolbar}
      />
    )
  }

  const canOpenNativeTab = kind.isPdf || kind.imageFormat === "native" || kind.mediaKind !== null
  const openInTab = canOpenNativeTab ? (
    <Button
      variant="ghost"
      size="icon-xs"
      title={`Open ${filename} in a new tab`}
      aria-label="Open in new tab"
      nativeButton={false}
      render={<a href={inlineUrl} target="_blank" rel="noopener noreferrer" />}
    >
      <ExternalLinkIcon />
    </Button>
  ) : null

  const wrapToggle = canToggleSrcdocWrap ? (
    <Button
      type="button"
      variant={wrap ? "secondary" : "ghost"}
      size="icon-xs"
      aria-pressed={wrap}
      onClick={toggleWrap}
      title={wrap ? "Disable line wrap" : "Wrap long lines"}
      aria-label={wrap ? "Disable line wrap" : "Wrap long lines"}
    >
      <WrapTextIcon />
    </Button>
  ) : null

  const tools =
    rawToggle || wrapToggle || openInTab ? (
      <>
        {rawToggle}
        {wrapToggle}
        {openInTab}
      </>
    ) : null

  if (kind.imageFormat !== null) {
    const src = kind.imageFormat === "native" ? inlineUrl : decoded.src
    return (
      <div className="flex min-h-0 flex-1 flex-col">
        {toolbar?.(tools)}
        <div ref={imageRef} className="flex min-h-0 flex-1 items-center justify-center overflow-hidden p-4">
          {imageFailed || decoded.failed ? (
            <p className="text-sm text-muted-foreground">This browser can&rsquo;t show this picture.</p>
          ) : src === null ? (
            <p className="text-sm text-muted-foreground">Decoding the picture…</p>
          ) : (
            // The button fills the pane and the picture is fitted in it: a
            // button the size of its picture gives max-h-full nothing to be a
            // share of, and a tall picture ran under the pane's edge.
            <button type="button" className="relative size-full cursor-zoom-in" title="Open full size" onClick={() => setLightbox(true)}>
              <img
                src={src}
                alt={filename}
                className="absolute inset-0 m-auto max-h-full max-w-full object-contain [background:repeating-conic-gradient(var(--color-muted)_0_25%,transparent_0_50%)_0_0/16px_16px]"
                draggable={false}
                onError={() => setImageFailed(true)}
              />
            </button>
          )}
          {lightbox && src !== null && (
            <Lightbox
              open
              close={() => setLightbox(false)}
              slides={[{ src, alt: filename }]}
              plugins={[Zoom, Fullscreen]}
              carousel={{ finite: true }}
              controller={{ closeOnBackdropClick: true }}
              render={{ buttonPrev: () => null, buttonNext: () => null }}
              zoom={{ maxZoomPixelRatio: 8, scrollToZoom: true }}
            />
          )}
        </div>
      </div>
    )
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {toolbar?.(tools)}
      <FilePreviewPanel
        containerRef={containerRef}
        isPdf={kind.isPdf}
        mediaKind={kind.mediaKind}
        previewUrl={inlineUrl}
        filename={filename}
        rendered={rendered}
        startActive
        fill
      />
    </div>
  )
}
