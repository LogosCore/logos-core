import { useEffect, useRef, useState } from "react"
import { useTheme } from "next-themes"
import { usePrintMode } from "@/hooks/use-print-mode"
import { holdMermaidSettled, renderMermaid } from "@/lib/mermaid-render"

// While someone types, redraw once they pause rather than on every key:
// Mermaid lays the whole diagram out again each time.
const TYPING_DEBOUNCE_MS = 300

interface Drawn {
  /** The last diagram that drew; kept through a syntax error so the picture
   * does not vanish while a line is half typed. */
  svg: string | null
  error: string | null
}

/**
 * The picture of a Mermaid code block (WikiCodeBlock with language
 * "mermaid"): under the code while editing, in place of it when reading.
 * The text stays an ordinary code block, so Markdown import and export,
 * search, MCP and collaboration see it as one.
 */
export function WikiMermaidDiagram({ text, editable }: { text: string; editable: boolean }) {
  const { resolvedTheme } = useTheme()
  // The PDF export prints in the light theme whatever the app's (wiki-print.tsx).
  const printing = usePrintMode()
  const dark = resolvedTheme === "dark" && !printing
  const [drawn, setDrawn] = useState<Drawn>({ svg: null, error: null })
  const drewOnceRef = useRef(false)
  const empty = !text.trim()

  useEffect(() => {
    if (empty) return
    // Held from now, not from when the debounce ends, so the PDF export
    // cannot print in between.
    const release = holdMermaidSettled()
    let current = true
    const delay = editable && drewOnceRef.current ? TYPING_DEBOUNCE_MS : 0
    drewOnceRef.current = true
    const timer = setTimeout(() => {
      void renderMermaid(text, { dark })
        .then((result) => {
          if (!current) return
          setDrawn((prev) =>
            "svg" in result ? { svg: result.svg, error: null } : { svg: prev.svg, error: result.error },
          )
        })
        .finally(release)
    }, delay)
    return () => {
      current = false
      clearTimeout(timer)
      release()
    }
  }, [text, dark, editable, empty])

  return (
    <div
      className="wiki-mermaid"
      contentEditable={false}
      data-stale={drawn.svg && drawn.error ? "true" : "false"}
    >
      {empty ? (
        <div className="wiki-mermaid__note">
          {editable ? "Write a Mermaid diagram above." : "Empty Mermaid diagram."}
        </div>
      ) : (
        <>
          {drawn.svg && (
            // Mermaid's own output under securityLevel "strict": sanitized
            // by Mermaid (DOMPurify) before it reaches here.
            <div className="wiki-mermaid__svg" dangerouslySetInnerHTML={{ __html: drawn.svg }} />
          )}
          {drawn.error && (
            <pre className="wiki-mermaid__error" role="status">
              {drawn.error}
            </pre>
          )}
          {!drawn.svg && !drawn.error && <div className="wiki-mermaid__note">Drawing…</div>}
        </>
      )}
    </div>
  )
}
