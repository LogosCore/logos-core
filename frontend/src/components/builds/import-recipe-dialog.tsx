import { useRef, useState } from "react"
import { FileUpIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Textarea } from "@/components/ui/textarea"
import type { FactoryKind } from "./build-values"
import { RECIPE_EXPORT_FORMAT, parseRecipeImport, type RecipeImport } from "./recipe-values"

import { ErrorBanner } from "@/components/ui/error-banner"
/**
 * Import a build recipe from its JSON export (Copy / Download as JSON): pasted
 * or chosen from a file. A valid export opens in the Recipe Editor as an
 * unsaved draft so the operator can inspect it on the canvas before saving.
 */
export function ImportRecipeDialog({
  open,
  onClose,
  allKinds,
  onImported,
}: {
  open: boolean
  onClose: () => void
  allKinds: ReadonlyMap<string, FactoryKind>
  onImported: (imported: RecipeImport) => void
}) {
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        {open && <ImportRecipeBody key="import" allKinds={allKinds} onClose={onClose} onImported={onImported} />}
      </DialogContent>
    </Dialog>
  )
}

function ImportRecipeBody({
  allKinds,
  onClose,
  onImported,
}: {
  allKinds: ReadonlyMap<string, FactoryKind>
  onClose: () => void
  onImported: (imported: RecipeImport) => void
}) {
  const fileRef = useRef<HTMLInputElement>(null)
  const [text, setText] = useState("")
  const [error, setError] = useState<string | null>(null)

  function proceed() {
    const res = parseRecipeImport(text, allKinds)
    if (!res.ok) {
      setError(res.error)
      return
    }
    onClose()
    onImported(res.value)
  }

  return (
    <>
      <DialogHeader>
        <DialogTitle>Import a recipe</DialogTitle>
        <DialogDescription>
          Paste a recipe copied as JSON, or choose a file downloaded as JSON. It opens in the recipe editor for you to
          check before saving.
        </DialogDescription>
      </DialogHeader>
      <Textarea
        value={text}
        onChange={(e) => {
          setText(e.target.value)
          setError(null)
        }}
        rows={10}
        spellCheck={false}
        placeholder={`{ "format": "${RECIPE_EXPORT_FORMAT}", … }`}
        aria-label="Recipe JSON"
        className="font-mono text-xs"
      />
      <div>
        <input
          ref={fileRef}
          type="file"
          accept=".json,application/json"
          className="hidden"
          onChange={async (e) => {
            const f = e.target.files?.[0]
            e.target.value = ""
            if (!f) return
            setText(await f.text())
            setError(null)
          }}
        />
        <Button type="button" variant="outline" size="sm" onClick={() => fileRef.current?.click()}>
          <FileUpIcon />
          Choose file
        </Button>
      </div>
      {error && <ErrorBanner>{error}</ErrorBanner>}
      <DialogFooter>
        <Button variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button onClick={proceed} disabled={text.trim() === ""}>
          Continue
        </Button>
      </DialogFooter>
    </>
  )
}
