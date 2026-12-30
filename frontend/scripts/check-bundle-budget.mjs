// Fails the build when the first-paint critical path grows past its budget.
//
// The critical path is the entry script plus every modulepreload and stylesheet
// index.html names: exactly what a cold browser must download, parse and compile
// before React mounts. Anything reached by a lazy route is deliberately not
// counted — those load after first paint and are supposed to be large.
//
// This exists because the expensive regressions in this app are not written as
// performance mistakes. They are a static import added to a module the shell
// already reaches, which is invisible in review and moves a few hundred KB onto
// first paint. Three of them had accumulated: a Cmd-K palette pulling 1 MB of
// icon catalogs into the shell, a favicon hook putting 370 KB into every page's
// chunk, and graphql-js shipped to print query strings. A number that fails here
// is how the next one gets noticed on the pull request instead of in a profile.
//
// RAW is the budget that matters most. On a low-end machine the binding cost of
// a bundle is parse and compile, which scales with bytes of source, not with the
// compressed size on the wire.

import fs from "node:fs"
import path from "node:path"
import zlib from "node:zlib"

// Budgets are set just above what the tree costs today, so a regression that
// matters trips them and ordinary feature work does not. They are not aspirations
// — lowering them after a win is the point, and raising one should take an
// explanation in the commit message.
//
// At the time of writing the critical path is 964 KB raw / 269 KB served.
// Raw was raised from 1 050 KB when the app moved to React Router's data
// router, which useBlocker needs (an open build or endpoint form asks before
// Back drops its changes): +54 KB raw / +16 KB served, to 1 056 / 293.
// Served was raised from 300 KB with minion tasks (the Sessions console), at
// 1 087 / 300.3: growth by features, not a stray import. graphql-client.js
// carries every generated GraphQL document (the client preset's one map, on
// first paint by design: +2.7 KB raw for six task operations), and the CSS
// the new Tailwind classes (+1 KB).
// Raw was raised from 1 100 KB with the file browser and the file view's
// rework, at 1 100.3 / 302.5: the same two, growth by features (the file
// browser's GraphQL documents, and the classes the new views use).
// Lowered from 1 110 / 305 at 1 103.3 / 303.0 → 1 012.1 / 273.0: the
// operation switcher's list and the user menu's two dialogs load when first
// opened (react-virtuoso, 58 KB, and the dialog primitives' chunk, 51 KB, came
// to first paint through them); room for ordinary feature work kept.
// Raised to 1 040 at 1 031.9 / 275.8 with the Sessions table's folders: their
// GraphQL documents (six operations) are in the generated document map,
// which first paint carries.
// Raised to 1 050 at 1 040.0 / 277.7 with the tunnels' terminals and SOCKS
// BIND: the new tunnel and stream fields in the generated document map and
// the classes the terminal front's view uses (xterm.js itself, 337 KB, is
// a lazy chunk: web-terminal-code.ts).
// Lowered from 1 050 / 280 at 1 048.2 / 278.7 → 905.7 / 259.1: the generated
// GraphQL documents are a module each in the build
// (vite-plugins/split-graphql-documents.ts), so first paint carries the
// shell's documents and no longer the whole map (graphql-client.js, 132 KB
// raw, is under 1 KB); the skill prompts, the guide overlay and the
// sidebar's phone sheet load when they show. Room for ordinary feature work
// kept.
// Served raised to 266 at 923.8 / 265.6 with the Ports page across
// operations: Rollup grouped shared chunks anew when the lazy Ports page
// stopped importing the onboarding panel (button's chunk became four,
// react-query's useBaseQuery among them, all on first paint already): 35
// requests to 39, +1.2 KB served of chunk overhead. Measured: the same tree
// with that import kept is 922.4 / 264.4, so the shell's own growth is
// 0.1 KB served (the switcher's label, the sidebar's unscoped flag).
// Served raised to 267 at 924.2 / 265.6 here, 266.0 on CI (whose gzip comes
// out about 0.4 KB above this machine's: the last raise, measured here, left
// CI at the line): MinionSessionFields carries outputEncoding, in every
// first-paint document with the fragment, so a pick reaches every open
// console with the session's live updates.
// Raised to 931 / 273 at 929.8 / 271.4 here (51 requests, from 41) with the
// Files page: no code of its own reaches first paint (its route and sidebar
// entry are 0.8 KB raw: 925.0 / 265.8 with the page stubbed out), but a new
// lazy page that imports ContextMenuRow makes Rolldown cut base-ui's menu
// internals and a few small stores out of the entry into chunks of their
// own: bisected, the table's ContextMenuRow alone does it.
// Lowered from 931 / 273 at 929.8 / 271.4 → 915.1 / 253.7, over 13 requests
// from 51: vite.config.ts keeps the base-ui and floating-ui modules the
// entry loads in one chunk (its "base-ui" group, tagged $initial as the
// icons' is), so a page's menu no longer splits them. The same code in
// fewer chunks: less of what each chunk costs (its imports and exports,
// gzip starting over). Room for ordinary feature work kept.
// Raised to 930 at 925.2 / 256.2 with the Registry Browser: CSS classes and
// icons for the new browser and task views.
// Raised to 935 at 932.2 / 257.1 with the Session Timeline tab: CSS utility
// classes and icons for the lazy-loaded Timeline view and menu item.
// Raised to 938 at 935.4 / 257.5 with Build Bundles & Build Recipes: CSS
// utility classes and icons for the lazy-loaded recipe canvas, table, and run
// views (no recipe JS on first paint).
// Raised to 940 at 938.2 / 258.0 with compact sessions header, file-preview
// modal controls, and single-track media stream layout: CSS utility classes
// only (first-paint JS chunks unchanged at 459.3 KB entry / 167.1 KB base-ui).
// Raised to 941 at 940.5 / 258.2 with session Media: its generated GraphQL
// operations and the shell's menu/workspace wiring. The recording players and
// screenshot gallery stay lazy.
// Raised to 944 at 941.9 / 258.3 with live & recording speech-to-text UI:
// Tailwind CSS utility classes only (first-paint JS chunks unchanged at
// 459.3 KB entry / 167.1 KB base-ui).
// Raised to 948 at 944.6 / 258.9 (13 requests) with audited result deletion,
// recording playback speed controls, build Sessions tab, and build
// target/platform filters: Tailwind CSS utility classes (+2.0 KB) and shell
// modal/fragment growth (+0.7 KB entry; base-ui unchanged at 167.1 KB).
const BUDGET_RAW_KB = 948
const BUDGET_SERVED_KB = 260

const dist = path.resolve(import.meta.dirname, "..", "dist")
const indexHtml = path.join(dist, "index.html")

if (!fs.existsSync(indexHtml)) {
  console.error(
    `No build found at ${dist}. Run \`npm run build\` before this check.`,
  )
  process.exit(1)
}

const html = fs.readFileSync(indexHtml, "utf8")
const refs = [...html.matchAll(/(?:src|href)="\/assets\/([^"]+)"/g)].map(
  (m) => m[1],
)

if (refs.length === 0) {
  // A build that names no assets means the regex stopped matching what Vite
  // emits, not that the app got free. Failing loudly beats reporting 0 KB.
  console.error(
    "index.html referenced no /assets/ files — the build output shape changed.",
  )
  process.exit(1)
}

// Fonts are subset by unicode-range and parse as nothing; counting them in a
// budget meant to track JavaScript cost would make a font change look like a
// code regression. Reported, not budgeted.
const isFont = (f) => /\.(woff2?|ttf|otf|eot)$/.test(f)

const rows = []
for (const ref of refs) {
  const file = path.join(dist, "assets", ref)
  if (!fs.existsSync(file)) continue
  const source = fs.readFileSync(file)
  // Prefer the .gz the build wrote, since that is the byte count nginx serves
  // via gzip_static. Fall back to compressing here so the check still works on
  // a build made with precompression off.
  const gzPath = `${file}.gz`
  const served = fs.existsSync(gzPath)
    ? fs.statSync(gzPath).size
    : zlib.gzipSync(source, { level: 9 }).length
  rows.push({ ref, raw: source.length, served, font: isFont(ref) })
}

const code = rows.filter((r) => !r.font)
const fonts = rows.filter((r) => r.font)
const sum = (list, key) => list.reduce((a, r) => a + r[key], 0)

const rawKB = sum(code, "raw") / 1024
const servedKB = sum(code, "served") / 1024

const kb = (n) => `${(n / 1024).toFixed(1)} KB`.padStart(10)

console.log("First-paint critical path\n")
for (const r of [...code].sort((a, b) => b.raw - a.raw)) {
  console.log(`  ${kb(r.raw)} raw ${kb(r.served)} served  ${r.ref}`)
}
console.log(
  `\n  ${rawKB.toFixed(1)} KB raw / ${servedKB.toFixed(1)} KB served over ` +
    `${code.length} requests`,
)
if (fonts.length > 0) {
  console.log(
    `  plus ${(sum(fonts, "raw") / 1024).toFixed(1)} KB of preloaded fonts ` +
      `(not budgeted — see above)`,
  )
}

const failures = []
if (rawKB > BUDGET_RAW_KB) {
  failures.push(
    `raw ${rawKB.toFixed(1)} KB exceeds the ${BUDGET_RAW_KB} KB budget ` +
      `by ${(rawKB - BUDGET_RAW_KB).toFixed(1)} KB`,
  )
}
if (servedKB > BUDGET_SERVED_KB) {
  failures.push(
    `served ${servedKB.toFixed(1)} KB exceeds the ${BUDGET_SERVED_KB} KB ` +
      `budget by ${(servedKB - BUDGET_SERVED_KB).toFixed(1)} KB`,
  )
}

if (failures.length > 0) {
  console.error(`\nBundle budget exceeded:`)
  for (const f of failures) console.error(`  - ${f}`)
  console.error(
    `\nThe usual cause is a new static import in a module the app shell already
reaches, which pulls a lazy chunk onto first paint. Look for an import added to
app-layout.tsx, a hook every page calls, or a module that re-exports both a store
and the component that uses it — and make it a dynamic import or split the store
out. If the growth is genuinely required, raise the budget in this file and say
why in the commit message.`,
  )
  process.exit(1)
}

console.log(
  `\nWithin budget (${BUDGET_RAW_KB} KB raw / ${BUDGET_SERVED_KB} KB served).`,
)
