package models

import (
	"strings"
	"testing"
)

// What rules see of a recipient: every leaf by its lowercased path, a list
// each item, other values as JSON, and the address over a detail of that
// name.
func TestRecipientFields(t *testing.T) {
	got := RecipientFields("203.0.113.7", map[string]any{
		"Method":  "GET",
		"address": "10.0.0.1",
		"headers": map[string]any{"User-Agent": "Mozilla/5.0 Firefox/133.0", "accept-language": []any{"en", "uk"}},
		"n":       float64(3),
		"tls":     true,
	})
	want := map[string][]string{
		"method": {"GET"}, "address": {"203.0.113.7"}, "headers.user-agent": {"Mozilla/5.0 Firefox/133.0"},
		"headers.accept-language": {"en", "uk"}, "n": {"3"}, "tls": {"true"},
	}
	if len(got) != len(want) {
		t.Fatalf("fields %v", got)
	}
	for k, v := range want {
		if strings.Join(got[k], "|") != strings.Join(v, "|") {
			t.Errorf("%s: %v, want %v", k, got[k], v)
		}
	}
	if f := RecipientFields("", map[string]any{"address": "10.0.0.1"}); f["address"][0] != "10.0.0.1" {
		t.Errorf("no address: the detail's stays: %v", f)
	}
}

// Each op on a field there, one of several values, a field missing, and
// case aside; a "not" op holds where its positive one does not.
func TestRuleHolds(t *testing.T) {
	fields := RecipientFields("2001:db8::7", map[string]any{
		"method":  "GET",
		"empty":   "",
		"headers": map[string]any{"user-agent": "Mozilla/5.0 (X11) Gecko/20100101 Firefox/133.0", "accept-language": []any{"en-US", "uk"}},
		"peer":    "::ffff:10.1.2.3",
	})
	for _, tc := range []struct {
		rule DistributionRule
		want bool
	}{
		{DistributionRule{"method", RuleEquals, "get"}, true},
		{DistributionRule{"METHOD", RuleEquals, "GET"}, true},
		{DistributionRule{"method", RuleEquals, "GE"}, false},
		{DistributionRule{"method", RuleNotEquals, "POST"}, true},
		{DistributionRule{"empty", RuleEquals, ""}, true},
		{DistributionRule{"headers.user-agent", RuleContains, "firefox"}, true},
		{DistributionRule{"headers.user-agent", RuleNotContains, "Firefox"}, false},
		{DistributionRule{"headers.user-agent", RuleStartsWith, "mozilla/"}, true},
		{DistributionRule{"headers.user-agent", RuleNotStartsWith, "curl"}, true},
		{DistributionRule{"headers.user-agent", RuleEndsWith, "FIREFOX/133.0"}, true},
		{DistributionRule{"headers.user-agent", RuleNotEndsWith, "133.0"}, false},
		{DistributionRule{"headers.user-agent", RuleMatches, `Firefox/1[0-9]{2}\.`}, true},
		{DistributionRule{"headers.user-agent", RuleMatches, `^Firefox`}, false},
		{DistributionRule{"headers.user-agent", RuleNotMatches, `Chrome`}, true},
		{DistributionRule{"headers.accept-language", RuleEquals, "UK"}, true},
		{DistributionRule{"headers.accept-language", RuleNotEquals, "uk"}, false},
		{DistributionRule{"headers.referer", RulePresent, ""}, false},
		{DistributionRule{"headers.referer", RuleMissing, ""}, true},
		{DistributionRule{"headers.user-agent", RulePresent, ""}, true},
		// A field missing meets no positive op, and every "not" one.
		{DistributionRule{"headers.referer", RuleContains, "x"}, false},
		{DistributionRule{"headers.referer", RuleNotContains, "x"}, true},
		{DistributionRule{"address", RuleInNetwork, "2001:db8::/32"}, true},
		{DistributionRule{"address", RuleInNetwork, "10.0.0.0/8, 192.168.0.0/16"}, false},
		{DistributionRule{"address", RuleNotInNetwork, "10.0.0.0/8"}, true},
		{DistributionRule{"address", RuleInNetwork, "2001:db8::7"}, true},
		// An IPv4 address mapped into IPv6 is the IPv4 one.
		{DistributionRule{"peer", RuleInNetwork, "10.0.0.0/8"}, true},
		{DistributionRule{"method", RuleInNetwork, "0.0.0.0/0"}, false},
		{DistributionRule{"method", RuleNotInNetwork, "0.0.0.0/0"}, true},
	} {
		if got := tc.rule.holds(fields); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.rule, got, tc.want)
		}
	}
}

// All: the first rule that does not hold is said; any: one is enough, and
// none is said as such; no rules: anyone.
func TestRulesHold(t *testing.T) {
	fields := RecipientFields("203.0.113.7", map[string]any{"headers": map[string]any{"user-agent": "curl/8.5.0"}})
	ff := DistributionRule{"headers.user-agent", RuleContains, "Firefox"}
	lan := DistributionRule{"address", RuleInNetwork, "10.0.0.0/8"}
	curl := DistributionRule{"headers.user-agent", RuleStartsWith, "curl/"}
	for _, tc := range []struct {
		rules  []DistributionRule
		match  DistributionRulesMatch
		ok     bool
		failed string
	}{
		{nil, "", true, ""},
		{[]DistributionRule{curl}, "", true, ""},
		{[]DistributionRule{curl, ff}, RulesMatchAll, false, `headers.user-agent contains "Firefox"`},
		{[]DistributionRule{ff, curl}, RulesMatchAny, true, ""},
		{[]DistributionRule{ff, lan}, RulesMatchAny, false, "none of 2 rules"},
		{[]DistributionRule{lan}, RulesMatchAny, false, `address is in "10.0.0.0/8"`},
	} {
		ok, failed := RulesHold(tc.rules, tc.match, fields)
		if ok != tc.ok || failed != tc.failed {
			t.Errorf("%v %s: %v %q, want %v %q", tc.rules, tc.match, ok, failed, tc.ok, tc.failed)
		}
	}
	if got := (DistributionRule{"headers.referer", RuleMissing, ""}).String(); got != "headers.referer is missing" {
		t.Errorf("reads %q", got)
	}
}

// What a strategy's rules may be.
func TestCheckDistributionRules(t *testing.T) {
	good := []DistributionRule{
		{"headers.user-agent", RuleContains, "Firefox"},
		{"address", RuleNotInNetwork, "10.0.0.0/8, 2001:db8::/32 203.0.113.7"},
		{"headers.referer", RuleMissing, ""},
		{"path", RuleMatches, `^/updates/`},
		{"method", RuleEquals, ""},
	}
	if why := CheckDistributionRules(good, RulesMatchAny); why != "" {
		t.Fatalf("good rules refused: %s", why)
	}
	if why := CheckDistributionRules(nil, ""); why != "" {
		t.Fatalf("no rules refused: %s", why)
	}
	for name, tc := range map[string]struct {
		rule DistributionRule
		want string
	}{
		"no path":              {DistributionRule{"", RuleEquals, "x"}, "a path"},
		"a padded path":        {DistributionRule{" method", RuleEquals, "x"}, "a path"},
		"a path of two dots":   {DistributionRule{"headers..ua", RuleEquals, "x"}, "single dots"},
		"a path ending .":      {DistributionRule{"headers.", RuleEquals, "x"}, "single dots"},
		"an op not known":      {DistributionRule{"method", "LIKE", "x"}, `no operator "LIKE"`},
		"contains nothing":     {DistributionRule{"method", RuleNotContains, ""}, "a value to look for"},
		"present with value":   {DistributionRule{"method", RulePresent, "x"}, "take no value"},
		"a broken regexp":      {DistributionRule{"method", RuleMatches, "(a"}, "not a regular expression"},
		"no network":           {DistributionRule{"address", RuleInNetwork, " , "}, "a network at least"},
		"a network that isnt":  {DistributionRule{"address", RuleInNetwork, "10.0.0.0/33"}, "is no network"},
		"an address that isnt": {DistributionRule{"address", RuleInNetwork, "10.0.0.256"}, "no address or network"},
		"a value too long":     {DistributionRule{"method", RuleEquals, strings.Repeat("a", MaxRuleValueLen+1)}, "bytes at most"},
		"a path too long":      {DistributionRule{strings.Repeat("a", MaxRulePathLen+1), RuleEquals, "x"}, "bytes at most"},
	} {
		why := CheckDistributionRules([]DistributionRule{{"method", RuleEquals, "GET"}, tc.rule}, RulesMatchAll)
		if !strings.HasPrefix(why, "rule 2: ") || !strings.Contains(why, tc.want) {
			t.Errorf("%s: %q", name, why)
		}
	}
	if why := CheckDistributionRules(good, "SOME"); !strings.Contains(why, "all or any") {
		t.Errorf("a match not known: %q", why)
	}
	many := make([]DistributionRule, MaxDistributionRules+1)
	for i := range many {
		many[i] = DistributionRule{"method", RuleEquals, "GET"}
	}
	if why := CheckDistributionRules(many, ""); !strings.Contains(why, "at most") {
		t.Errorf("too many: %q", why)
	}
}
