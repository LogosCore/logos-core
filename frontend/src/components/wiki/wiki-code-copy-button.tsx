import { CheckIcon, CopyIcon } from "lucide-react"
import { useCopyFeedback } from "@/components/ui/copy-button"

interface CodeCopyButtonProps {
  getText: () => string
}

/**
 * Shared copy button for both the code-block toolbar (WikiCodeBlock) and the
 * inline-code popover (WikiInlineCodePopover). Owns its own copied state and
 * 1.5s reset timer so both surfaces stay visually identical.
 */
export function CodeCopyButton({ getText }: CodeCopyButtonProps) {
  const { copied, copy } = useCopyFeedback({ label: "code" })

  return (
    <button
      type="button"
      className="wiki-code-block__copy"
      // Prevent mousedown from stealing ProseMirror's selection: otherwise the
      // caret leaves the code node/mark, the toolbar/popover hides via its
      // cursor-inside trigger, and the click is dropped before it lands.
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => void copy(getText())}
      aria-label={copied ? "Copied" : "Copy code"}
    >
      {copied ? <CheckIcon size={14} /> : <CopyIcon size={14} />}
      <span>{copied ? "Copied" : "Copy"}</span>
    </button>
  )
}
