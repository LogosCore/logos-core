import { NodeViewWrapper, type NodeViewProps } from "@tiptap/react"
import { WikiMachineChipById } from "@/components/wiki/wiki-machine-chip-view"

/**
 * NodeView for `WikiMachineReferenceExtension`. Visual + behaviour live in
 * `WikiMachineChipView`; this file only adapts the TipTap NodeView API
 * (`NodeViewWrapper`, `selected`, viewport gating) to that presentation.
 * Sibling of WikiHashChip — simpler, because the machine chip has no in-editor
 * node-swap action, so the NodeView owns no document-position logic.
 */
export function WikiMachineChip({ node, selected }: NodeViewProps) {
  const id = (node.attrs.machineId as string | null) ?? ""

  return (
    <NodeViewWrapper as="span" className="wiki-machine-chip-wrapper">
      <WikiMachineChipById id={id} gateOnViewport selected={selected} />
    </NodeViewWrapper>
  )
}
