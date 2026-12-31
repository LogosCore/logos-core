// Package machineimport is the machine form's "Magic" import: the operator
// pastes a recon command and its output, and Parse turns it into the machine's
// interfaces, routes, logins and name, with each pasted line split into
// segments that say what was used, what was noise (skipped) and what was
// malformed (an error, which blocks the import).
//
// Supported commands: `ip a` (interfaces), `ip ro` (routes), `last` / `lastb`
// (user footprints), Windows `ipconfig /all` (interfaces, default-gateway
// routes and host name), Windows `route print` (active and persistent routes),
// and Windows `quser` / `query user` and `net session` (user footprints).
// Pasted output without the command line is auto-detected when its layout is
// unambiguous.
//
// It is a port of the web app's parsers (frontend/src/lib/host-import) and
// does what they do, JavaScript's string semantics included (jstext.go) and
// addresses read as ipaddr.js reads them (ipaddr.go). It never fails: what
// it cannot read is an error line in the result.
package machineimport

import (
	"encoding/json"
	"sort"
	"strings"
)

// SegRole is how the parser treated a run of a line's characters.
type SegRole string

const (
	RoleUsed    SegRole = "used"
	RoleSkipped SegRole = "skipped"
	RoleError   SegRole = "error"
)

// Segment is one run of characters of a pasted line, tagged with how the
// parser treated it. A line's segments, joined, are the line.
type Segment struct {
	Text string  `json:"text"`
	Role SegRole `json:"role"`
}

// ParsedLine is one pasted line, its segments, and the error that marks it
// when it holds one.
type ParsedLine struct {
	Raw      string    `json:"raw"`
	Segments []Segment `json:"segments"`
	Error    string    `json:"error,omitempty"`
}

// ParsedInterface is a network interface to import.
type ParsedInterface struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac"`
	Addresses []string `json:"addresses"`
}

// ParsedRoute is a gatewayed route to import.
type ParsedRoute struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
}

// ParsedLogin is one user footprint: the sessions of one distinct (user,
// from) pair. From is the host or address the sessions came from, "" for
// local logins; TTY and LastSeen are the first (most recent) session's.
type ParsedLogin struct {
	User     string `json:"user"`
	From     string `json:"from"`
	TTY      string `json:"tty"`
	LastSeen string `json:"lastSeen"`
	Count    int    `json:"count"`
}

// SubParse is what each command's parser makes of the output lines.
type SubParse struct {
	Lines      []ParsedLine      `json:"lines"`
	Interfaces []ParsedInterface `json:"interfaces"`
	Routes     []ParsedRoute     `json:"routes"`
	Logins     []ParsedLogin     `json:"logins"`
	// Hostname is the machine's name, when the command tells it
	// (`ipconfig /all`'s Host Name).
	Hostname     string `json:"hostname"`
	ErrorCount   int    `json:"errorCount"`
	UsedCount    int    `json:"usedCount"`
	SkippedCount int    `json:"skippedCount"`
}

// CommandKind is a supported command.
type CommandKind string

const (
	CommandIPAddr     CommandKind = "ip-addr"
	CommandIPRoute    CommandKind = "ip-route"
	CommandLast       CommandKind = "last"
	CommandIpconfig   CommandKind = "ipconfig"
	CommandQuser      CommandKind = "quser"
	CommandNetSession CommandKind = "net-session"
	CommandRoutePrint CommandKind = "route-print"
)

// ParseResult is Parse's result: the command found (empty when none or
// none supported), why it is not supported, and what its parser made of
// the paste. Lines holds every pasted line, the command's included.
type ParseResult struct {
	Command      CommandKind `json:"command"`
	CommandError string      `json:"commandError"`
	SubParse
}

// MarshalJSON writes an empty Command and CommandError as null, as the web
// app's result has them.
func (r ParseResult) MarshalJSON() ([]byte, error) {
	type plain ParseResult
	out := struct {
		Command      *CommandKind `json:"command"`
		CommandError *string      `json:"commandError"`
		plain
	}{plain: plain(r)}
	if r.Command != "" {
		out.Command = &r.Command
	}
	if r.CommandError != "" {
		out.CommandError = &r.CommandError
	}
	return json.Marshal(out)
}

// span is a run of a line, in bytes, to tag with a role.
type span struct {
	start, end int
	role       SegRole
}

// jsSlice is String.prototype.slice for non-negative offsets: clamped to the
// string, empty when end is before start.
func jsSlice(s string, start, end int) string {
	start, end = min(start, len(s)), min(end, len(s))
	if end <= start {
		return ""
	}
	return s[start:end]
}

// segmentLine stitches the tagged spans together with the untagged gaps
// between them (skipped), so the segments reproduce the whole line in order.
func segmentLine(raw string, spans []span) []Segment {
	sorted := append([]span(nil), spans...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].start < sorted[j].start })
	segs := []Segment{}
	cursor := 0
	for _, s := range sorted {
		if s.start > cursor {
			segs = append(segs, Segment{Text: jsSlice(raw, cursor, s.start), Role: RoleSkipped})
		}
		segs = append(segs, Segment{Text: jsSlice(raw, s.start, s.end), Role: s.role})
		cursor = s.end
	}
	if cursor < len(raw) {
		segs = append(segs, Segment{Text: raw[cursor:], Role: RoleSkipped})
	}
	if len(segs) == 0 {
		segs = append(segs, Segment{Text: raw, Role: RoleSkipped})
	}
	return segs
}

func skippedLine(raw string) *ParsedLine {
	return &ParsedLine{Raw: raw, Segments: []Segment{{Text: raw, Role: RoleSkipped}}}
}

// demoteToSkipped turns the lines' used segments back to skipped, so no line
// shows green that will not be imported. The interface parsers (`ip a`,
// `ipconfig`) tag optimistically and learn whether an interface survives
// only once its section has been read.
func demoteToSkipped(lines []*ParsedLine) {
	for _, l := range lines {
		segs := make([]Segment, len(l.Segments))
		for i, s := range l.Segments {
			if s.Role == RoleUsed {
				s.Role = RoleSkipped
			}
			segs[i] = s
		}
		l.Segments = segs
	}
}

// isNoiseAddress reports a loopback (127/8, ::1) or link-local (fe80::/10,
// 169.254/16) address or CIDR: recognized, never useful for topology, so
// skipped rather than imported.
func isNoiseAddress(cidrOrIP string) bool {
	host, ok := hostAddr(cidrOrIP)
	if !ok || host == "" {
		return false
	}
	return strings.HasPrefix(host, "127.") ||
		host == "::1" ||
		strings.HasPrefix(jsToLower(host), "fe80") ||
		strings.HasPrefix(host, "169.254.")
}

// token is a run of non-space characters and its byte offsets in its line.
type token struct {
	text       string
	start, end int
}

// tokenize splits a line at JavaScript whitespace, keeping offsets for
// span-based highlighting.
func tokenize(raw string) []token {
	var out []token
	start := -1
	for i, r := range raw {
		if isJSSpace(r) {
			if start >= 0 {
				out = append(out, token{text: raw[start:i], start: start, end: i})
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, token{text: raw[start:], start: start, end: len(raw)})
	}
	return out
}

// tokenIndex is the index of the first token whose text is text, -1 when
// none is.
func tokenIndex(toks []token, text string) int {
	for i, t := range toks {
		if t.text == text {
			return i
		}
	}
	return -1
}

// valueLines turns the lines built by a parser into the result's.
func valueLines(lines []*ParsedLine) []ParsedLine {
	out := make([]ParsedLine, len(lines))
	for i, l := range lines {
		out[i] = *l
	}
	return out
}
