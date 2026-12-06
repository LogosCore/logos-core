import { useEffect, type RefObject } from "react"

/**
 * Gives a media element its file and plays it, and stops it for good when
 * it goes (the player closed, re-made): paused, its file let go. A media
 * element taken out of the page is not sure to stop by itself, and one
 * left playing goes on unseen, with nothing to pause it.
 */
export function usePlayback(ref: RefObject<HTMLMediaElement | null>, url: string) {
  useEffect(() => {
    const el = ref.current
    if (!el) return
    el.src = url
    void el.play().catch(() => {})
    return () => {
      el.pause()
      el.removeAttribute("src")
      el.load()
    }
  }, [ref, url])
}
