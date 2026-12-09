package hostimport

import (
	"regexp"
	"strings"
)

const supportedHint = "Supported commands: ip a, ip ro, last, ipconfig /all"

// Parse reads a pasted command and its output: the first non-blank line
// names the command, the lines below are its output. An unsupported command
// is an error on its line, the rest left skipped; blank input is an empty
// result without errors.
func Parse(text string) ParseResult {
	rawLines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	cmdIdx := -1
	for i, l := range rawLines {
		if jsTrim(l) != "" {
			cmdIdx = i
			break
		}
	}

	// Nothing typed yet.
	if cmdIdx == -1 {
		lines := make([]*ParsedLine, len(rawLines))
		for i, raw := range rawLines {
			lines[i] = skippedLine(raw)
		}
		return ParseResult{SubParse: emptySubParse(lines)}
	}

	command := detectCommand(rawLines[cmdIdx])
	var lines []*ParsedLine

	// Blank lines before the command are noise.
	for _, raw := range rawLines[:cmdIdx] {
		lines = append(lines, skippedLine(raw))
	}

	if command == "" {
		message := "Unsupported command. " + supportedHint
		lines = append(lines, &ParsedLine{
			Raw:      rawLines[cmdIdx],
			Segments: []Segment{{Text: rawLines[cmdIdx], Role: RoleError}},
			Error:    message,
		})
		for _, raw := range rawLines[cmdIdx+1:] {
			lines = append(lines, skippedLine(raw))
		}
		sub := emptySubParse(lines)
		sub.ErrorCount = 1
		return ParseResult{CommandError: message, SubParse: sub}
	}

	// The command line itself is recognized: used context.
	lines = append(lines, &ParsedLine{
		Raw:      rawLines[cmdIdx],
		Segments: []Segment{{Text: rawLines[cmdIdx], Role: RoleUsed}},
	})

	output := rawLines[cmdIdx+1:]
	var parsed SubParse
	switch command {
	case CommandIPAddr:
		parsed = parseIPAddr(output)
	case CommandIPRoute:
		parsed = parseIPRoute(output)
	case CommandIpconfig:
		parsed = parseIpconfig(output)
	default:
		parsed = parseLast(output)
	}
	parsed.Lines = append(valueLines(lines), parsed.Lines...)
	return ParseResult{Command: command, SubParse: parsed}
}

func emptySubParse(lines []*ParsedLine) SubParse {
	return SubParse{
		Lines:      valueLines(lines),
		Interfaces: []ParsedInterface{},
		Routes:     []ParsedRoute{},
		Logins:     []ParsedLogin{},
	}
}

// --- command detection -------------------------------------------------------

var (
	lastCommandRE = regexp.MustCompile(`^lastb?(` + jsSpace + `|$)`)
	// A pasted cmd or PowerShell prompt ("C:\Users\x>", "PS C:\>").
	windowsPromptRE = regexp.MustCompile(`^(?:ps )?[a-z]:[^>]*> ?`)
	ipconfigRE      = regexp.MustCompile(`^ipconfig(?:\.exe)?(?: |/|$)`)
	ipObjectRE      = regexp.MustCompile(`^ip(?:` + jsSpace + `+-` + jsNonSpace + `+)*` + jsSpace + `+(` + jsNonSpace + `+)`)
	ipAddrObjectRE  = regexp.MustCompile(`^a(ddr(ess)?)?$`)
	ipRouteObjectRE = regexp.MustCompile(`^r(o(ute)?)?$`)
)

// detectCommand normalizes the command line (lowercase, whitespace
// collapsed, a leading sudo dropped) and names its command, "" when it is
// none supported. iproute2's object word is matched past flags (`ip -4 a`)
// and in its long forms (`ip address show`). `last` and `lastb` take any
// flags. On Windows a pasted prompt, an .exe suffix and cmd.exe's space-less
// `ipconfig/all` are tolerated; plain `ipconfig` prints the same shape less
// the MAC and host name, so it parses too.
func detectCommand(line string) CommandKind {
	norm := strings.TrimPrefix(collapseSpace(jsToLower(jsTrim(line))), "sudo ")
	if lastCommandRE.MatchString(norm) {
		return CommandLast
	}
	win := windowsPromptRE.ReplaceAllString(norm, "")
	if ipconfigRE.MatchString(win) {
		return CommandIpconfig
	}
	m := ipObjectRE.FindStringSubmatch(norm)
	if m == nil {
		return ""
	}
	switch obj := m[1]; {
	case ipAddrObjectRE.MatchString(obj):
		return CommandIPAddr
	case ipRouteObjectRE.MatchString(obj):
		return CommandIPRoute
	}
	return ""
}

// --- shared helpers ------------------------------------------------------------

// virtualIfaceNameRE matches host-local virtual interfaces, lowercased:
// Docker bridges and veth pairs, libvirt/KVM bridges, k8s CNI interfaces.
// Their addresses are host-local and collide across hosts (every Docker
// host's docker0 is 172.17.0.0/16), so importing them as subnets would merge
// unrelated hosts into one network. Recognized, never imported: skipped,
// like loopback.
var virtualIfaceNameRE = regexp.MustCompile(`^(?:docker|br-[0-9a-f]{12}|veth|virbr|cni\d*|cali|flannel|cbr\d+|tunl\d+|kube-ipvs|nodelocaldns)`)

// virtualMACPrefix is the locally administered OUI Docker gives its bridge
// and veth interfaces: a backstop for virtual interfaces whose names are not
// in the list above.
const virtualMACPrefix = "02:42:"

func isVirtualInterfaceName(name string) bool {
	return virtualIfaceNameRE.MatchString(asciiLower(name))
}

func isVirtualMAC(mac string) bool {
	return strings.HasPrefix(jsToLower(mac), virtualMACPrefix)
}

// --- ip a --------------------------------------------------------------------

var (
	ipHeaderRE = regexp.MustCompile(`^(` + jsSpace + `*)(\d+):` + jsSpace + `+([^` + jsSpaceClass + `:@]+)(@` + jsNonSpace + `+)?:`)
	ipLinkRE   = regexp.MustCompile(`^(` + jsSpace + `*)link/(ether|loopback)` + jsSpace + `+(` + jsNonSpace + `+)`)
	ipInetRE   = regexp.MustCompile(`^(` + jsSpace + `*)(inet6?)` + jsSpace + `+(` + jsNonSpace + `+)`)
	loopbackRE = regexp.MustCompile(`\bLOOPBACK\b`)
)

// ipInterface is the interface `ip a` output is describing, built from
// successive indented lines.
type ipInterface struct {
	iface ParsedInterface
	// excluded: loopback or host-local virtual, recognized but never
	// imported.
	excluded bool
	// tentative holds the lines whose name and MAC were tagged used before
	// it was known whether the interface is imported, to demote them if not.
	tentative []*ParsedLine
}

func parseIPAddr(output []string) SubParse {
	var lines []*ParsedLine
	interfaces := []ParsedInterface{}
	errorCount, skippedCount := 0, 0
	var cur *ipInterface

	// Commit or drop the current interface. One excluded or without a usable
	// address (down, address-less) is dropped, counted as skipped, and its
	// tentative lines demoted.
	flush := func() {
		if cur == nil {
			return
		}
		if !cur.excluded && len(cur.iface.Addresses) > 0 {
			interfaces = append(interfaces, cur.iface)
		} else {
			demoteToSkipped(cur.tentative)
			skippedCount++
		}
		cur = nil
	}

	for _, raw := range output {
		if h := ipHeaderRE.FindStringSubmatch(raw); h != nil {
			flush()
			name := h[3]
			rest := raw[len(h[0]):]
			excluded := name == "lo" || loopbackRE.MatchString(rest) || isVirtualInterfaceName(name)
			cur = &ipInterface{iface: ParsedInterface{Name: name, Addresses: []string{}}, excluded: excluded}
			nameStart := indexFrom(raw, name, len(h[1])+len(h[2]))
			role := RoleUsed
			if excluded {
				role = RoleSkipped
			}
			headerLine := &ParsedLine{Raw: raw, Segments: segmentLine(raw, []span{{nameStart, nameStart + len(name), role}})}
			lines = append(lines, headerLine)
			if !excluded {
				cur.tentative = append(cur.tentative, headerLine)
			}
			continue
		}

		if link := ipLinkRE.FindStringSubmatch(raw); link != nil {
			kind, mac := link[2], link[3]
			// The MAC backstop: a Docker bridge or veth whose name was not in
			// the list. Its header, tagged used, is demoted.
			if cur != nil && !cur.excluded && isVirtualMAC(mac) {
				cur.excluded = true
				demoteToSkipped(cur.tentative)
				cur.tentative = nil
			}
			// link/loopback addresses are all-zero placeholders, never used.
			useMAC := kind == "ether" && cur != nil && !cur.excluded
			macStart := indexFrom(raw, mac, len(link[1])+len("link/")+len(kind))
			role := RoleSkipped
			if useMAC {
				role = RoleUsed
				cur.iface.MAC = mac
			}
			linkLine := &ParsedLine{Raw: raw, Segments: segmentLine(raw, []span{{macStart, macStart + len(mac), role}})}
			lines = append(lines, linkLine)
			if useMAC {
				cur.tentative = append(cur.tentative, linkLine)
			}
			continue
		}

		if inet := ipInetRE.FindStringSubmatch(raw); inet != nil {
			addr := inet[3]
			addrStart := indexFrom(raw, addr, len(inet[1])+len(inet[2]))
			addrSpan := func(role SegRole) []span { return []span{{addrStart, addrStart + len(addr), role}} }

			if cur == nil {
				lines = append(lines, &ParsedLine{
					Raw:      raw,
					Segments: segmentLine(raw, addrSpan(RoleError)),
					Error:    "Address outside any interface — expected an interface header first.",
				})
				errorCount++
				continue
			}
			if !isValidCidr(addr) {
				lines = append(lines, &ParsedLine{
					Raw:      raw,
					Segments: segmentLine(raw, addrSpan(RoleError)),
					Error:    "Not a valid CIDR: " + addr,
				})
				errorCount++
				continue
			}
			if cur.excluded || isNoiseAddress(addr) {
				lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, addrSpan(RoleSkipped))})
				continue
			}
			cur.iface.Addresses = append(cur.iface.Addresses, addr)
			lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, addrSpan(RoleUsed))})
			continue
		}

		// valid_lft, brd-only lines, altname, blanks: noise.
		lines = append(lines, skippedLine(raw))
	}
	flush()

	return SubParse{
		Lines:        valueLines(lines),
		Interfaces:   interfaces,
		Routes:       []ParsedRoute{},
		Logins:       []ParsedLogin{},
		ErrorCount:   errorCount,
		UsedCount:    len(interfaces),
		SkippedCount: skippedCount,
	}
}

// indexFrom is s.indexOf(sub, from): the first sub at or after from, -1
// when there is none.
func indexFrom(s, sub string, from int) int {
	from = min(max(from, 0), len(s))
	i := strings.Index(s[from:], sub)
	if i < 0 {
		return -1
	}
	return from + i
}

// --- ip ro -------------------------------------------------------------------

// routeTypes are iproute2's route-type prefixes (`blackhole 10.0.0.0/8`,
// `unreachable ...`): control entries with no usable gateway, so the whole
// line is skipped rather than its type read as a destination.
var routeTypes = map[string]bool{
	"blackhole":   true,
	"unreachable": true,
	"prohibit":    true,
	"throw":       true,
	"local":       true,
	"broadcast":   true,
	"nat":         true,
	"anycast":     true,
	"multicast":   true,
}

// normalizeDestination reads a route's destination: `default` is
// 0.0.0.0/0, and a bare host address (a host route) gets /32 or /128 to be
// the CIDR the backend requires.
func normalizeDestination(text string) (string, bool) {
	if text == "default" {
		return "0.0.0.0/0", true
	}
	if isValidCidr(text) {
		return text, true
	}
	if isValidIP(text) {
		if strings.Contains(text, ":") {
			return text + "/128", true
		}
		return text + "/32", true
	}
	return text, false
}

func parseIPRoute(output []string) SubParse {
	var lines []*ParsedLine
	routes := []ParsedRoute{}
	errorCount, skippedCount := 0, 0

	for _, raw := range output {
		toks := tokenize(raw)
		if len(toks) == 0 {
			lines = append(lines, skippedLine(raw))
			continue
		}

		// Special route types and on-link routes (no `via`) carry no pivot
		// signal: the whole line is skipped. Only gatewayed routes have their
		// destination checked, so a bare host-route address or a type
		// keyword is never a false error.
		viaIdx := tokenIndex(toks, "via")
		if routeTypes[toks[0].text] || viaIdx < 0 || viaIdx+1 >= len(toks) {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}
		gw := toks[viaIdx+1]

		var spans []span
		errMsg := ""

		dest := toks[0]
		destination, destOK := normalizeDestination(dest.text)
		gwOK := isValidIP(gw.text)

		// The interface: `dev <name>`.
		devIdx := tokenIndex(toks, "dev")
		var dev *token
		if devIdx >= 0 && devIdx+1 < len(toks) {
			dev = &toks[devIdx+1]
		}

		if destOK {
			spans = append(spans, span{dest.start, dest.end, RoleUsed})
		} else {
			errMsg = "Not a valid destination: " + dest.text
			spans = append(spans, span{dest.start, dest.end, RoleError})
		}

		if gwOK {
			spans = append(spans, span{gw.start, gw.end, RoleUsed})
		} else {
			spans = append(spans, span{gw.start, gw.end, RoleError})
			errMsg = "Not a valid gateway IP: " + gw.text
		}

		if dev != nil {
			spans = append(spans, span{dev.start, dev.end, RoleUsed})
		}

		lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans), Error: errMsg})

		if errMsg != "" {
			errorCount++
			continue
		}
		iface := ""
		if dev != nil {
			iface = dev.text
		}
		routes = append(routes, ParsedRoute{Destination: destination, Gateway: gw.text, Interface: iface})
	}

	return SubParse{
		Lines:        valueLines(lines),
		Interfaces:   []ParsedInterface{},
		Routes:       routes,
		Logins:       []ParsedLogin{},
		ErrorCount:   errorCount,
		UsedCount:    len(routes),
		SkippedCount: skippedCount,
	}
}

// --- last --------------------------------------------------------------------

// lastPseudoUsers are the users `last` prints for power events, and the
// first words of the wtmp/btmp footer ("wtmp begins <date>"): not logins,
// never imported.
var lastPseudoUsers = map[string]bool{
	"reboot":   true,
	"shutdown": true,
	"runlevel": true,
	"wtmp":     true,
	"btmp":     true,
}

// weekdays: the login time always starts with an abbreviated weekday, in the
// default format and under `last -F`. It tells an optional source host
// (column 3) from the date: when column 3 is a weekday there was no source.
var weekdays = map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true}

func isWeekday(text string) bool {
	return weekdays[jsToLower(text)]
}

// isLocalOrigin reports a source that names no remote origin: a local
// console or display (":0", "::1" both start with ":"), the all-zero
// placeholder `last -i` prints for local logins, or the loopback host some
// builds record for a local session. Such a session has no source host, so
// it never makes a phantom host.
func isLocalOrigin(from string) bool {
	f := jsToLower(from)
	return from == "" ||
		from == "0.0.0.0" ||
		strings.HasPrefix(from, ":") ||
		f == "localhost" ||
		f == "localhost.localdomain" ||
		strings.HasPrefix(from, "127.")
}

// parseLast reads `last`: one line per session from wtmp, most recent
// first, columns `USER TTY [FROM] WEEKDAY MON DAY TIME ...`. It keeps the
// user (the identity), the optional source host (an observed access path)
// and the first login time, and folds repeated sessions of one (user, from)
// pair into one footprint with a count. Power-event pseudo-users and the
// "wtmp begins" footer are noise.
func parseLast(output []string) SubParse {
	var lines []*ParsedLine
	skippedCount := 0

	// Footprints by `user|from`, in the order first seen (the most recent).
	logins := []ParsedLogin{}
	byKey := map[string]int{}

	for _, raw := range output {
		toks := tokenize(raw)
		if len(toks) == 0 {
			lines = append(lines, skippedLine(raw))
			continue
		}

		user := toks[0].text
		weekdayIdx := -1
		for i, t := range toks {
			if isWeekday(t.text) {
				weekdayIdx = i
				break
			}
		}

		// No date column (the footer, a header, a cut line) or a power-event
		// pseudo-user: noise.
		if weekdayIdx < 2 || lastPseudoUsers[jsToLower(user)] {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		// Column 3 is the source host only when it comes before the date.
		var fromTok *token
		if weekdayIdx > 2 {
			fromTok = &toks[2]
		}
		from := ""
		if fromTok != nil && !isLocalOrigin(fromTok.text) {
			from = fromTok.text
		}
		tty := toks[1].text
		// The login time is 4 tokens: weekday, month, day, time ("Tue Jun 10
		// 14:02"). What follows (logout, still logged in) is churn.
		var seen []string
		for _, t := range toks[weekdayIdx:min(weekdayIdx+4, len(toks))] {
			seen = append(seen, t.text)
		}
		lastSeen := strings.Join(seen, " ")

		spans := []span{{toks[0].start, toks[0].end, RoleUsed}}
		if from != "" {
			spans = append(spans, span{fromTok.start, fromTok.end, RoleUsed})
		}
		lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans)})

		key := user + "|" + from
		if i, ok := byKey[key]; ok {
			logins[i].Count++
		} else {
			byKey[key] = len(logins)
			logins = append(logins, ParsedLogin{User: user, From: from, TTY: tty, LastSeen: lastSeen, Count: 1})
		}
	}

	return SubParse{
		Lines:        valueLines(lines),
		Interfaces:   []ParsedInterface{},
		Routes:       []ParsedRoute{},
		Logins:       logins,
		UsedCount:    len(logins),
		SkippedCount: skippedCount,
	}
}
