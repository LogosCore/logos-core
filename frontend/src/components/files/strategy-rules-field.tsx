import { useId } from "react"
import { PlusIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { attrPairs } from "@/components/structured/attrs"
import type { DistributionRuleOp, DistributionRulesMatch } from "@/graphql/gql/graphql"
import { useInfiniteDistributionRecords } from "@/graphql/hooks/operation-files"
import { RULE_OP_LABEL, RULE_OPS, ruleKey, rulePlaceholder, ruleProblem, ruleTakesValue, type RuleDraft, type RuleOf } from "./strategy-state"

const MATCH_LABEL: Record<DistributionRulesMatch, string> = {
  ALL: "Every rule must hold",
  ANY: "One rule is enough",
}

/**
 * A strategy's rules: rows of a field, an operator and a value, and whether
 * every one must hold or one is enough. The field's suggestions are the
 * paths the group's latest records' details have, and address.
 */
export function StrategyRulesField({
  groupId,
  rules,
  match,
  onChange,
  onMatchChange,
  disabled,
}: {
  groupId: string
  rules: readonly RuleDraft[]
  match: DistributionRulesMatch
  onChange: (next: RuleDraft[]) => void
  onMatchChange: (next: DistributionRulesMatch) => void
  disabled?: boolean
}) {
  const listId = useId()
  // The records list's first page (shared with the table below when it shows
  // them all): what the channels send, to suggest paths from.
  const records = useInfiniteDistributionRecords({ groupId, outcome: null, fileIds: null, channels: null, search: null })
  const paths = new Set<string>(["address"])
  for (const page of records.data?.pages ?? []) {
    for (const e of page.distributionRecords.edges) {
      for (const p of attrPairs(e.node.details as Record<string, unknown> | null)) paths.add(p.path.toLowerCase())
    }
  }
  const set = (i: number, patch: Partial<RuleOf>) => onChange(rules.map((r, j) => (j === i ? { ...r, ...patch } : r)))

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <Label>Rules</Label>
        <Button
          type="button"
          variant="outline"
          size="xs"
          disabled={disabled}
          onClick={() => onChange([...rules, { key: ruleKey(), path: "", op: "CONTAINS", value: "" }])}
        >
          <PlusIcon />
          Add rule
        </Button>
      </div>
      {rules.length === 0 ? (
        <p className="text-xs text-muted-foreground">None: anyone who asks gets a file.</p>
      ) : (
        <>
          {rules.length > 1 && (
            <Select value={match} onValueChange={(v) => onMatchChange((v as DistributionRulesMatch | null) ?? "ALL")} disabled={disabled}>
              <SelectTrigger className="w-full" aria-label="How the rules combine">
                <SelectValue>{(v) => MATCH_LABEL[v as DistributionRulesMatch]}</SelectValue>
              </SelectTrigger>
              <SelectContent>
                {(["ALL", "ANY"] as const).map((m) => (
                  <SelectItem key={m} value={m}>
                    {MATCH_LABEL[m]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          <div className="flex flex-col gap-2">
            {rules.map((r, i) => {
              const problem = ruleProblem(r)
              const takesValue = ruleTakesValue(r.op)
              return (
                <div key={r.key} className="flex flex-col gap-1">
                  <div className="grid grid-cols-[minmax(0,1fr)_9.5rem_minmax(0,1fr)_auto] items-center gap-1.5">
                    <Input
                      value={r.path}
                      list={listId}
                      placeholder="headers.user-agent"
                      aria-label={`Rule ${i + 1}: field`}
                      aria-invalid={problem !== null && r.path.trim() === ""}
                      disabled={disabled}
                      className="font-mono text-xs"
                      onChange={(e) => set(i, { path: e.target.value })}
                    />
                    <Select value={r.op} onValueChange={(v) => set(i, { op: (v as DistributionRuleOp | null) ?? r.op })} disabled={disabled}>
                      <SelectTrigger className="w-full" aria-label={`Rule ${i + 1}: operator`}>
                        <SelectValue>{(v) => RULE_OP_LABEL[v as DistributionRuleOp]}</SelectValue>
                      </SelectTrigger>
                      <SelectContent>
                        {RULE_OPS.map((op) => (
                          <SelectItem key={op} value={op}>
                            {RULE_OP_LABEL[op]}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    {takesValue ? (
                      <Input
                        value={r.value}
                        placeholder={rulePlaceholder(r.op)}
                        aria-label={`Rule ${i + 1}: value`}
                        aria-invalid={problem !== null && r.path.trim() !== ""}
                        disabled={disabled}
                        className="font-mono text-xs"
                        onChange={(e) => set(i, { value: e.target.value })}
                      />
                    ) : (
                      <span className="px-2 text-xs text-muted-foreground">no value</span>
                    )}
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      aria-label={`Remove rule ${i + 1}`}
                      disabled={disabled}
                      onClick={() => onChange(rules.filter((_, j) => j !== i))}
                    >
                      <XIcon />
                    </Button>
                  </div>
                  {problem && <p className="text-xs text-destructive">{problem}</p>}
                </div>
              )
            })}
          </div>
        </>
      )}
      <p className="text-xs text-muted-foreground">
        A field is address (who asked) or a path into what the channel says of them, as the distributions below show it (headers.user-agent).
        Text ignores case. A field that is missing fails every rule but the "not" ones and "is missing".
      </p>
      <datalist id={listId}>
        {[...paths].sort().map((p) => (
          <option key={p} value={p} />
        ))}
      </datalist>
    </div>
  )
}
