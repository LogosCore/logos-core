package machineimport

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The parsers were written against JavaScript's string semantics, and these
// helpers keep them: JavaScript's whitespace is wider than Go's (U+FEFF is
// space, U+0085 is not), its `.` stops at four line terminators rather than
// one, and its toLowerCase maps İ to two characters.

// jsSpaceClass is the inside of a character class matching what JavaScript's
// \s matches and trim removes: WhiteSpace and LineTerminator.
const jsSpaceClass = `\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

const (
	// jsSpace is JavaScript's \s, jsNonSpace its \S.
	jsSpace    = "[" + jsSpaceClass + "]"
	jsNonSpace = "[^" + jsSpaceClass + "]"
	// jsAny is JavaScript's `.` without the s flag.
	jsAny = `[^\n\r\x{2028}\x{2029}]`
)

var jsSpaceRunRE = regexp.MustCompile(jsSpace + "+")

// isJSSpace reports whether r is whitespace to JavaScript.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// jsTrim is String.prototype.trim.
func jsTrim(s string) string {
	return strings.TrimFunc(s, isJSSpace)
}

// startsWithJSSpace is /^\s/.test(s).
func startsWithJSSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return isJSSpace(r)
}

// collapseSpace is s.replace(/\s+/g, " ").
func collapseSpace(s string) string {
	return jsSpaceRunRE.ReplaceAllString(s, " ")
}

// jsToLower is String.prototype.toLowerCase: the simple mappings plus the
// one unconditional special case, İ to i and a combining dot above. The
// conditional Final_Sigma rule (a word-final Σ to ς rather than σ) is left
// out: no lowered string here is returned or compared with a Greek letter,
// and σ and ς have the same length in UTF-8 and in UTF-16. Bytes that are
// not UTF-8 are kept as they are.
func jsToLower(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			b.WriteByte(s[i])
		case r == 'İ':
			b.WriteString("i̇")
		default:
			b.WriteRune(unicode.ToLower(r))
		}
		i += size
	}
	return b.String()
}

// asciiLower lowers A-Z alone, keeping every byte offset. A JavaScript
// regular expression with the i flag (and no u flag) never matches an ASCII
// letter with a non-ASCII character, so matching a lowercase ASCII pattern
// against asciiLower(s) is that expression; Go's (?i) is not, as it folds
// the Kelvin sign into k and ſ into s.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// utf16Len is s.length in JavaScript: its length in UTF-16 code units.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// sliceFromUTF16 is s.slice(unit) in JavaScript, unit counted in UTF-16 code
// units. A unit inside a surrogate pair, which JavaScript would cut into a
// lone low surrogate, starts the result with U+FFFD instead: Go's strings
// hold no lone surrogates.
func sliceFromUTF16(s string, unit int) string {
	n := 0
	for i, r := range s {
		if n == unit {
			return s[i:]
		}
		w := 1
		if r >= 0x10000 {
			w = 2
		}
		if n+w > unit {
			return "�" + s[i+utf8.RuneLen(r):]
		}
		n += w
	}
	return ""
}
