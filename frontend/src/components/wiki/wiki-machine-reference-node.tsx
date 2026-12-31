import { Node, mergeAttributes } from "@tiptap/core"
import { ReactNodeViewRenderer } from "@tiptap/react"
import { WikiMachineChip } from "@/components/wiki/wiki-machine-chip"

/**
 * Inline atom node that points at a Findings machine by id. Renders as a chip
 * whose click opens the machine dialog (the app's machine detail + edit
 * surface). All data (hostname, OS glyph, interfaces) is fetched live from the
 * server via `useMachine` — the node persists only `machineId`, so renames and
 * topology edits flow through without rewriting the document.
 *
 * Serializes to `<span data-wiki-machine data-machine-id="…">` so any
 * downstream HTML consumer that strips custom nodes still sees a stable
 * reference marker. Sibling of WikiHashReferenceExtension.
 */
export const WikiMachineReferenceExtension = Node.create({
  name: "wikiMachineReference",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  draggable: false,

  addAttributes() {
    return {
      machineId: {
        default: null,
        parseHTML: (el) => el.getAttribute("data-machine-id"),
        renderHTML: (attrs) =>
          attrs.machineId
            ? { "data-machine-id": attrs.machineId as string }
            : {},
      },
    }
  },

  parseHTML() {
    return [{ tag: "span[data-wiki-machine]" }]
  },

  renderHTML({ HTMLAttributes }) {
    return [
      "span",
      mergeAttributes(HTMLAttributes, {
        "data-wiki-machine": "true",
        class: "wiki-machine-chip",
      }),
    ]
  },

  addNodeView() {
    return ReactNodeViewRenderer(WikiMachineChip)
  },
})
