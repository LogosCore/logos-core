import { toast } from "sonner"

/** Copies or downloads a formatted recipe JSON document, matching EndpointsTable export UX. */
export async function deliverRecipeJson(json: string, fileName: string, mode: "copy" | "download") {
  if (mode === "download") {
    const url = URL.createObjectURL(new Blob([json], { type: "application/json" }))
    const a = document.createElement("a")
    a.href = url
    a.download = fileName
    a.click()
    URL.revokeObjectURL(url)
    return
  }
  try {
    await navigator.clipboard.writeText(json)
    toast.success("Copied", { description: "Build recipe copied to clipboard as JSON." })
  } catch {
    toast.error("Could not copy to the clipboard")
  }
}
