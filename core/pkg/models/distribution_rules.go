package models

import (
	"fmt"
	"maps"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A distribution strategy's rules: what the recipient of a fetch must be for
// core to grant it (docs: contracts/file-distribution, Rules). Each looks at
// one field of the recipient the channel sent: "address", its IP address,
// or a path into its details, nested keys joined by "." as the records and
// the Logs filter write them (headers.user-agent). Core checks them on each
// fetch; the channel never sees them.

// DistributionRuleOp is what a rule asks of its field.
type DistributionRuleOp string

const (
	RuleEquals        DistributionRuleOp = "EQUALS"
	RuleNotEquals     DistributionRuleOp = "NOT_EQUALS"
	RuleContains      DistributionRuleOp = "CONTAINS"
	RuleNotContains   DistributionRuleOp = "NOT_CONTAINS"
	RuleStartsWith    DistributionRuleOp = "STARTS_WITH"
	RuleNotStartsWith DistributionRuleOp = "NOT_STARTS_WITH"
	RuleEndsWith      DistributionRuleOp = "ENDS_WITH"
	RuleNotEndsWith   DistributionRuleOp = "NOT_ENDS_WITH"
	RuleMatches       DistributionRuleOp = "MATCHES"
	RuleNotMatches    DistributionRuleOp = "NOT_MATCHES"
	RulePresent       DistributionRuleOp = "PRESENT"
	RuleMissing       DistributionRuleOp = "MISSING"
	RuleInNetwork     DistributionRuleOp = "IN_NETWORK"
	RuleNotInNetwork  DistributionRuleOp = "NOT_IN_NETWORK"
)

// ruleNegations are the "not" ops, each with the op it is the negation of.
var ruleNegations = map[DistributionRuleOp]DistributionRuleOp{
	RuleNotEquals: RuleEquals, RuleNotContains: RuleContains, RuleNotStartsWith: RuleStartsWith,
	RuleNotEndsWith: RuleEndsWith, RuleNotMatches: RuleMatches, RuleMissing: RulePresent, RuleNotInNetwork: RuleInNetwork,
}

// ruleWords are how a rule reads, by its op: "headers.user-agent contains
// "Firefox"".
var ruleWords = map[DistributionRuleOp]string{
	RuleEquals: "is", RuleNotEquals: "is not", RuleContains: "contains", RuleNotContains: "does not contain",
	RuleStartsWith: "starts with", RuleNotStartsWith: "does not start with", RuleEndsWith: "ends with",
	RuleNotEndsWith: "does not end with", RuleMatches: "matches", RuleNotMatches: "does not match",
	RulePresent: "is present", RuleMissing: "is missing", RuleInNetwork: "is in", RuleNotInNetwork: "is not in",
}

// DistributionRulesMatch is how a strategy's rules combine.
type DistributionRulesMatch string

const (
	// RulesMatchAll: every rule must hold.
	RulesMatchAll DistributionRulesMatch = "ALL"
	// RulesMatchAny: one rule at least must hold.
	RulesMatchAny DistributionRulesMatch = "ANY"
)

// Rule limits.
const (
	MaxDistributionRules = 32
	MaxRulePathLen       = 256
	MaxRuleValueLen      = 1024
	MaxRuleNetworks      = 64
)

// DistributionRule is one rule of a strategy: Value is what the op compares
// the field with (text, a regexp, or networks: CIDRs or addresses, by commas
// or spaces); none for PRESENT and MISSING.
type DistributionRule struct {
	Path  string             `bson:"path" json:"path"`
	Op    DistributionRuleOp `bson:"op" json:"op"`
	Value string             `bson:"value,omitempty" json:"value,omitempty"`
}

// String is how the rule reads: its path, its op's words, its value quoted.
func (r DistributionRule) String() string {
	words, ok := ruleWords[r.Op]
	if !ok {
		words = strings.ToLower(string(r.Op))
	}
	if r.Op == RulePresent || r.Op == RuleMissing {
		return r.Path + " " + words
	}
	return r.Path + " " + words + " " + strconv.Quote(r.Value)
}

// CheckDistributionRules says what is wrong with rules and match, by rule
// ("rule 2: ..."); "" when nothing is. match "" is ALL.
func CheckDistributionRules(rules []DistributionRule, match DistributionRulesMatch) string {
	if match != "" && match != RulesMatchAll && match != RulesMatchAny {
		return fmt.Sprintf("rules match %q: all or any", match)
	}
	if len(rules) > MaxDistributionRules {
		return fmt.Sprintf("a strategy has at most %d rules", MaxDistributionRules)
	}
	for i, r := range rules {
		if why := checkRule(r); why != "" {
			return fmt.Sprintf("rule %d: %s", i+1, why)
		}
	}
	return ""
}

func checkRule(r DistributionRule) string {
	path := strings.TrimSpace(r.Path)
	switch {
	case path == "" || path != r.Path:
		return "a path, with no space around it (address, headers.user-agent)"
	case len(path) > MaxRulePathLen || !utf8.ValidString(path):
		return fmt.Sprintf("a path of %d bytes at most", MaxRulePathLen)
	case strings.HasPrefix(path, ".") || strings.HasSuffix(path, ".") || strings.Contains(path, ".."):
		return "a path's keys are joined by single dots"
	}
	if _, ok := ruleWords[r.Op]; !ok {
		return fmt.Sprintf("no operator %q", r.Op)
	}
	if len(r.Value) > MaxRuleValueLen || !utf8.ValidString(r.Value) {
		return fmt.Sprintf("a value of %d bytes at most", MaxRuleValueLen)
	}
	switch positive(r.Op) {
	case RulePresent:
		if r.Value != "" {
			return "is present and is missing take no value"
		}
	case RuleMatches:
		if _, err := regexp.Compile(r.Value); err != nil {
			return "not a regular expression: " + err.Error()
		}
	case RuleInNetwork:
		nets, err := parseNetworks(r.Value)
		switch {
		case err != nil:
			return err.Error()
		case len(nets) == 0:
			return "a network at least (10.0.0.0/8, 2001:db8::/32, 203.0.113.7)"
		case len(nets) > MaxRuleNetworks:
			return fmt.Sprintf("%d networks at most", MaxRuleNetworks)
		}
	case RuleContains, RuleStartsWith, RuleEndsWith:
		if r.Value == "" {
			return "a value to look for"
		}
	}
	return ""
}

// positive is op, or the op a "not" op negates.
func positive(op DistributionRuleOp) DistributionRuleOp {
	if p, ok := ruleNegations[op]; ok {
		return p
	}
	return op
}

// parseNetworks reads a rule's networks: CIDRs or addresses (a /32 or a
// /128), by commas or spaces.
func parseNetworks(v string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' }) {
		if strings.Contains(s, "/") {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				return nil, fmt.Errorf("%q is no network (10.0.0.0/8)", s)
			}
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("%q is no address or network", s)
		}
		out = append(out, netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()))
	}
	return out, nil
}

// RecipientFields are the fields rules look at, by lowercased path: each
// leaf of details (nested keys joined by "."), its values as text (a string
// as it is, another value its JSON; a list each item), and "address", the
// recipient's address, over any detail of that name.
func RecipientFields(address string, details map[string]any) map[string][]string {
	out := map[string][]string{}
	var walk func(obj map[string]any, prefix string)
	walk = func(obj map[string]any, prefix string) {
		for _, k := range slices.Sorted(maps.Keys(obj)) {
			path := prefix + strings.ToLower(k)
			switch v := obj[k].(type) {
			case map[string]any:
				walk(v, path+".")
			case []any:
				for _, item := range v {
					out[path] = append(out[path], valueText(item))
				}
			default:
				out[path] = append(out[path], valueText(v))
			}
		}
	}
	walk(details, "")
	if address != "" {
		out["address"] = []string{address}
	}
	return out
}

// valueText is one value as rules see it.
func valueText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return jsonText(v)
}

// RulesHold is whether fields (RecipientFields) meet rules, combined by
// match ("" is ALL; no rules: always); when not, which did not: the first
// rule that did not hold, or that none did.
func RulesHold(rules []DistributionRule, match DistributionRulesMatch, fields map[string][]string) (bool, string) {
	if len(rules) == 0 {
		return true, ""
	}
	if match == RulesMatchAny {
		for _, r := range rules {
			if r.holds(fields) {
				return true, ""
			}
		}
		if len(rules) == 1 {
			return false, rules[0].String()
		}
		return false, fmt.Sprintf("none of %d rules", len(rules))
	}
	for _, r := range rules {
		if !r.holds(fields) {
			return false, r.String()
		}
	}
	return true, ""
}

// holds is whether the rule holds for fields: a positive op when one of its
// field's values meets it (none when the field is missing), a "not" op when
// its positive one does not hold.
func (r DistributionRule) holds(fields map[string][]string) bool {
	values := fields[strings.ToLower(r.Path)]
	op := positive(r.Op)
	held := false
	switch op {
	case RulePresent:
		held = values != nil
	case RuleMatches:
		// Checked when saved; one that no longer compiles holds for none.
		if re, err := regexp.Compile(r.Value); err == nil {
			held = slices.ContainsFunc(values, re.MatchString)
		}
	case RuleInNetwork:
		nets, err := parseNetworks(r.Value)
		held = err == nil && slices.ContainsFunc(values, func(v string) bool {
			a, err := netip.ParseAddr(v)
			if err != nil {
				return false
			}
			a = a.Unmap().WithZone("")
			return slices.ContainsFunc(nets, func(p netip.Prefix) bool { return p.Contains(a) })
		})
	default:
		want := strings.ToLower(r.Value)
		held = slices.ContainsFunc(values, func(v string) bool {
			v = strings.ToLower(v)
			switch op {
			case RuleEquals:
				return v == want
			case RuleContains:
				return strings.Contains(v, want)
			case RuleStartsWith:
				return strings.HasPrefix(v, want)
			case RuleEndsWith:
				return strings.HasSuffix(v, want)
			}
			return false
		})
	}
	if op != r.Op {
		return !held
	}
	return held
}
