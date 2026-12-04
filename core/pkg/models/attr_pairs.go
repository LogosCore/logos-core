package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// AttrPairsText is a structured record's fields (a log line's attrs, a
// distribution recipient's details) on one line as the web app writes them
// (frontend components/structured/attrs.ts, attrPairs and pairsText): each
// value by its path, nested objects' keys joined by ".", "path=value" with a
// space between, keys in order (sorted, as the JSON core serves them). A
// string is as it is, or quoted as JSON when it holds a space, a quote or
// "="; another value is its JSON. testdata/attr-pairs.json holds the cases
// both sides are tested against.
func AttrPairsText(attrs map[string]any) string {
	var pairs []string
	var walk func(obj map[string]any, prefix string)
	walk = func(obj map[string]any, prefix string) {
		for _, k := range slices.Sorted(maps.Keys(obj)) {
			if nested, ok := obj[k].(map[string]any); ok {
				walk(nested, prefix+k+".")
				continue
			}
			pairs = append(pairs, prefix+k+"="+attrText(obj[k]))
		}
	}
	walk(attrs, "")
	return strings.Join(pairs, " ")
}

// attrText is one value as AttrPairsText writes it.
func attrText(v any) string {
	s, isString := v.(string)
	if !isString {
		s = jsonText(v)
	}
	if strings.ContainsFunc(s, unicode.IsSpace) || strings.ContainsAny(s, `"=`) {
		return jsonText(s)
	}
	return s
}

// jsonText is v's JSON as JavaScript's JSON.stringify writes it: <, > and &
// as they are.
func jsonText(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return fmt.Sprint(v)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
