// The viewer's stand-in for src/lib/mermaid-load.ts (aliased in
// vite.viewer.config.ts). A page opened from disk cannot load ES chunks, so
// Mermaid comes as its own prebuilt classic bundle, assets/mermaid.js (copied
// from mermaid/dist/mermaid.min.js by the viewer build), the first time a page
// shows a diagram. It sets window.mermaid.

import type { Mermaid } from "mermaid"

declare global {
  interface Window {
    mermaid?: Mermaid
  }
}

let loading: Promise<Mermaid> | null = null

export function loadMermaid(): Promise<Mermaid> {
  if (window.mermaid) return Promise.resolve(window.mermaid)
  loading ??= new Promise<Mermaid>((resolve, reject) => {
    const script = document.createElement("script")
    script.src = "assets/mermaid.js"
    script.async = true
    script.onload = () =>
      window.mermaid ? resolve(window.mermaid) : reject(new Error("assets/mermaid.js did not load Mermaid"))
    script.onerror = () => {
      loading = null
      reject(new Error("assets/mermaid.js is missing from the export"))
    }
    document.head.appendChild(script)
  })
  return loading
}
