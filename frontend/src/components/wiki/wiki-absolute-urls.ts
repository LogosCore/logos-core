/**
 * Rewrite a page's attachment and image links to absolute URLs for export.
 *
 * Inside the app a link like `/api/v1/wiki/files/<id>` resolves against the
 * current origin and works. Taken somewhere else — Obsidian, a ticket, a
 * report — it resolves against nothing and is dead. The relative form stays
 * canonical in the document; this is applied only on the way out.
 *
 * The origin comes from the browser rather than from server config because
 * the browser knows the address the operator actually reaches this
 * deployment on, which is the one that has to work when they paste the link
 * elsewhere. A server behind a proxy often does not.
 */

// Only the two media routes and the page route, and only with a well-formed
// id. Narrow on purpose: the replacement runs over the whole document,
// including code fences, and a loose pattern would rewrite prose that merely
// mentions a path.
//
// The page route is here because a chip pointing at another page leaves the
// server as `/wiki/<id>`: the backend deliberately does not guess this
// deployment's public address, for the same reason it does not for media.
const UUID = "[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"
const WIKI_LINK = new RegExp(
  `\\]\\(((?:/api/v1/wiki/(?:images|files)|/wiki)/${UUID})\\)`,
  "gi",
)
const ABSOLUTE_WIKI_IMAGE = new RegExp(
  `^[a-z][a-z0-9+.-]*://[^/]+(/api/v1/wiki/images/${UUID}(?:[/?#].*)?)$`,
  "i",
)

/**
 * Strip a deployment origin from an absolute wiki image URL so it always
 * resolves against the current origin (domain or IP). External image URLs
 * without `/api/v1/wiki/images/<uuid>` are returned unchanged.
 */
export function normalizeWikiImageSrc(src: string): string {
  const m = ABSOLUTE_WIKI_IMAGE.exec(src)
  return m ? m[1] : src
}

/**
 * Prefix every wiki media and page link in `markdown` with `origin`.
 *
 * A trailing slash on the origin is tolerated — `window.location.origin`
 * never has one, but a caller-supplied value might, and doubling the slash
 * would produce a URL that 404s.
 */
export function absolutizeWikiMedia(markdown: string, origin: string): string {
  if (!origin) return markdown
  const base = origin.replace(/\/+$/, "")
  return markdown.replace(WIKI_LINK, (_match, path: string) => `](${base}${path})`)
}
