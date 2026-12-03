import { SuggestionInput, type SuggestionOption } from "@/components/ui/suggestion-input"
import { matchMediaTypes } from "@/lib/media-types"

// A field that holds a media type (protocol.FormatMediaType): typed as text,
// common types suggested as it is (by any part of the type, its name, or a
// file extension: "pdf", ".exe", "word"), each with its name and
// extensions. Any type typed whole is taken as it is: the module checks it.

export function MediaTypeInput({
  id,
  value,
  onChange,
  disabled,
  invalid,
  placeholder,
  maxLength,
}: {
  id?: string
  value: string
  onChange: (value: string) => void
  disabled?: boolean
  invalid?: boolean
  placeholder?: string
  maxLength?: number
}) {
  const options: SuggestionOption[] = matchMediaTypes(value).map((m) => ({
    value: m.type,
    label: m.type,
    subtitle: <span className="text-xs text-muted-foreground">{m.name}</span>,
    hint: m.extensions.map((e) => `.${e}`).join(" "),
  }))
  return (
    <SuggestionInput
      id={id}
      freeText
      openOnFocus
      search={value}
      onSearchChange={onChange}
      selected={null}
      onSelect={() => {}}
      options={options}
      placeholder={placeholder}
      emptyMessage="None suggested: any type is taken"
      disabled={disabled}
      invalid={invalid}
      maxLength={maxLength}
    />
  )
}
