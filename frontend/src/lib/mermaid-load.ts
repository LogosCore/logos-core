import type { Mermaid } from "mermaid"

/**
 * Mermaid, loaded the first time a page shows a Mermaid code block. It is a
 * few megabytes with its diagram chunks, so it stays off first paint and out
 * of every page that has no diagram.
 *
 * The HTML export's offline viewer cannot load chunks at runtime (file://);
 * vite.viewer.config.ts swaps this module for src/viewer/viewer-mermaid-load.ts,
 * which loads Mermaid's own prebuilt bundle from assets/mermaid.js.
 */
export function loadMermaid(): Promise<Mermaid> {
  return import("mermaid").then((m) => m.default)
}
