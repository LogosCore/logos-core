package machineimport

import (
	"regexp"
	"strings"
)

const supportedHint = "Supported commands: ip a, ip ro, last, ipconfig /all, route print, quser, net session"

// Parse reads a pasted command and its output (or raw command output alone when
// its layout is unmistakable): an explicit command on the first non-blank line
// is tagged used, while an unsupported command is flagged as an error on that
// line with the rest left skipped; blank input is an empty result without errors.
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

	var lines []*ParsedLine
	// Blank lines before the command/output are noise.
	for _, raw := range rawLines[:cmdIdx] {
		lines = append(lines, skippedLine(raw))
	}

	command := detectCommand(rawLines[cmdIdx])
	var output []string
	if command != "" {
		// Explicit command line: tag it as used context and parse lines below it.
		lines = append(lines, &ParsedLine{
			Raw:      rawLines[cmdIdx],
			Segments: []Segment{{Text: rawLines[cmdIdx], Role: RoleUsed}},
		})
		output = rawLines[cmdIdx+1:]
	} else if sniffed := sniffOutput(rawLines[cmdIdx:]); sniffed != "" {
		// Command-less paste: parse starting from the first non-blank line itself.
		command = sniffed
		output = rawLines[cmdIdx:]
	} else {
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

	var parsed SubParse
	switch command {
	case CommandIPAddr:
		parsed = parseIPAddr(output)
	case CommandIPRoute:
		parsed = parseIPRoute(output)
	case CommandIpconfig:
		parsed = parseIpconfig(output)
	case CommandQuser:
		parsed = parseQuser(output)
	case CommandNetSession:
		parsed = parseNetSession(output)
	case CommandRoutePrint:
		parsed = parseRoutePrint(output)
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
	windowsPromptRE     = regexp.MustCompile(`^(?:ps )?[a-z]:[^>]*> ?`)
	ipconfigRE          = regexp.MustCompile(`^ipconfig(?:\.exe)?(?: |/|$)`)
	quserRE             = regexp.MustCompile(`^(?:quser(?:\.exe)?|query(?:\.exe)?` + jsSpace + `+user)(?: |/|$)`)
	netSessionRE        = regexp.MustCompile(`^net(?:\.exe)?` + jsSpace + `+sess(?:ions?)?(?: |/|$)`)
	routePrintRE        = regexp.MustCompile(`^route(?:\.exe)?(?:` + jsSpace + `+-[46p]+)*` + jsSpace + `+print(?:` + jsSpace + `|$)`)
	ipObjectRE          = regexp.MustCompile(`^ip(?:` + jsSpace + `+-` + jsNonSpace + `+)*` + jsSpace + `+(` + jsNonSpace + `+)`)
	ipAddrObjectRE      = regexp.MustCompile(`^a(ddr(ess)?)?$`)
	ipRouteObjectRE     = regexp.MustCompile(`^r(o(ute)?)?$`)
	ipAddrSniffHeaderRE = regexp.MustCompile(`^` + jsSpace + `*\d+:` + jsSpace + `+[^` + jsSpaceClass + `:@]+(?:@` + jsNonSpace + `+)?:` + jsSpace + `*<[A-Z0-9,_ -]+>`)
	equalsBannerRE      = regexp.MustCompile(`^={10,}$`)
	dashesBannerRE      = regexp.MustCompile(`^-{10,}$`)
)

// detectCommand normalizes the command line (lowercase, whitespace
// collapsed, a leading sudo or Windows prompt dropped) and names its command,
// "" when it is none supported.
func detectCommand(line string) CommandKind {
	norm := strings.TrimPrefix(collapseSpace(jsToLower(jsTrim(line))), "sudo ")
	if lastCommandRE.MatchString(norm) {
		return CommandLast
	}
	win := windowsPromptRE.ReplaceAllString(norm, "")
	switch {
	case ipconfigRE.MatchString(win):
		return CommandIpconfig
	case quserRE.MatchString(win):
		return CommandQuser
	case netSessionRE.MatchString(win):
		return CommandNetSession
	case routePrintRE.MatchString(win):
		return CommandRoutePrint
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

// sniffOutput recognizes raw command output pasted without its command line on
// line 1. Only unmistakable structural shapes match so unknown commands (e.g.
// `netstat -an`) still surface an "Unsupported command" error.
func sniffOutput(lines []string) CommandKind {
	var nonEmpty []string
	for _, l := range lines {
		if jsTrim(l) != "" {
			nonEmpty = append(nonEmpty, l)
			if len(nonEmpty) >= 8 {
				break
			}
		}
	}
	if len(nonEmpty) == 0 {
		return ""
	}
	first := nonEmpty[0]
	firstTrim := jsTrim(first)
	firstLower := collapseSpace(jsToLower(firstTrim))
	toks0 := tokenize(first)

	// 1. `ip a`: `1: lo: <LOOPBACK,UP,...>` or `2: eth0: <BROADCAST,...>`.
	if ipAddrSniffHeaderRE.MatchString(first) {
		return CommandIPAddr
	}

	// 2. `ipconfig`: global banner, adapter header followed by dotted fields,
	// or dotted field lines directly (`   IPv4 Address. . . : 10.0.0.5`).
	if strings.Contains(firstLower, "windows ip configuration") ||
		strings.Contains(firstLower, "windows-ip-konfiguration") ||
		strings.Contains(firstLower, "настройка протокола ip для windows") ||
		strings.Contains(firstLower, "налаштування протоколу ip для windows") ||
		strings.Contains(firstLower, "configuración ip de windows") ||
		strings.Contains(firstLower, "configuration ip de windows") {
		return CommandIpconfig
	}
	if strings.Contains(first, ". .") && fieldRE.MatchString(first) {
		return CommandIpconfig
	}
	if adapterHeaderRE.MatchString(first) {
		for _, next := range nonEmpty[1:] {
			if fieldRE.MatchString(next) {
				return CommandIpconfig
			}
		}
	}

	// 3. `route print`: `===...===` banner, route table headers, or IPv4 route rows
	// anywhere in the first 5 non-blank lines (handles localized `Активные маршруты:`
	// pastes without the `====` banner).
	for _, l := range nonEmpty[:min(5, len(nonEmpty))] {
		lt := collapseSpace(jsToLower(jsTrim(l)))
		if equalsBannerRE.MatchString(lt) ||
			lt == "ipv4 route table" ||
			lt == "ipv6 route table" ||
			lt == "active routes:" ||
			lt == "persistent routes:" ||
			(strings.Contains(lt, "network destination") && strings.Contains(lt, "netmask")) {
			return CommandRoutePrint
		}
		ltToks := tokenize(l)
		if len(ltToks) >= 4 && strings.Count(ltToks[0].text, ".") == 3 && strings.Count(ltToks[1].text, ".") == 3 {
			if _, ok0 := parseIPv4(ltToks[0].text); ok0 {
				if _, ok1 := maskToPrefix(ltToks[1].text); ok1 {
					return CommandRoutePrint
				}
			}
		}
	}

	// 4. `ip ro`: `default via <IP> ...` or `<CIDR> via <IP> / dev <iface>`.
	if len(toks0) >= 3 {
		dest, destOK := normalizeDestination(toks0[0].text)
		if destOK && (toks0[0].text == "default" || strings.Contains(toks0[0].text, "/")) && dest != "" {
			if (toks0[1].text == "via" && isValidIP(toks0[2].text)) || toks0[1].text == "dev" {
				return CommandIPRoute
			}
		}
	}

	// 5. `net session`: `\\<host>` row directly, or header + `---...---` + `\\<host>`.
	if len(toks0) >= 3 && strings.HasPrefix(toks0[0].text, `\\`) && len(toks0[0].text) > 2 &&
		smbIdleTimeRE.MatchString(toks0[len(toks0)-1].text) {
		return CommandNetSession
	}
	for i, l := range nonEmpty {
		if dashesBannerRE.MatchString(jsTrim(l)) && i+1 < len(nonEmpty) {
			nt := tokenize(nonEmpty[i+1])
			if len(nt) >= 2 && strings.HasPrefix(nt[0].text, `\\`) && len(nt[0].text) > 2 {
				return CommandNetSession
			}
		}
	}

	// 6. `quser`: table header (`USERNAME ... ID ... STATE`), `><user>` active row,
	// or a `>`-less session row (e.g. run from a service/Session 0 minion) carrying
	// a numeric ID column followed by a logon date.
	if (strings.Contains(firstLower, "username") && strings.Contains(firstLower, " id ") && strings.Contains(firstLower, "state")) ||
		(strings.Contains(firstLower, "пользователь") && strings.Contains(firstLower, " id ")) ||
		(strings.Contains(firstLower, "користувач") && strings.Contains(firstLower, " id ")) {
		return CommandQuser
	}
	if len(toks0) >= 4 {
		if _, _, _, after, ok := quserUserToken(toks0); ok {
			if _, idIdx, ok := quserSessionAndID(toks0, after); ok && idIdx+1 < len(toks0) {
				if strings.HasPrefix(toks0[0].text, ">") {
					return CommandQuser
				}
				for i := idIdx + 2; i < len(toks0); i++ {
					if quserDateRE.MatchString(toks0[i].text) {
						return CommandQuser
					}
				}
			}
		}
	}

	// 7. `last`: `USER TTY [FROM] <weekday/ISO-timestamp> ...`.
	if len(toks0) >= 4 && !lastPseudoUsers[jsToLower(toks0[0].text)] {
		if idx, _ := findLastTimestamp(toks0); idx == 2 || idx == 3 {
			return CommandLast
		}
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

// weekdays: the login time starts with an abbreviated weekday in `last`'s
// default format and `last -F` across common Unix locales (EN, RU, UK, DE, FR,
// ES). Under `last --time-format iso`, it starts with an ISO-8601 timestamp
// instead (lastISOTimeRE). Matching only at token index >= 2 (past USER and
// TTY) and requiring a HH:MM clock token prevents usernames or hostnames like
// "sun" or "sam" from being misread as the date column.
var (
	weekdays = map[string]bool{
		// English
		"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true,
		// Russian & Ukrainian
		"пн": true, "вт": true, "ср": true, "чт": true, "пт": true, "сб": true, "вс": true, "нд": true,
		"пнд": true, "втр": true, "срд": true, "чтв": true, "птн": true, "сбт": true, "вск": true,
		// German
		"mo": true, "di": true, "mi": true, "do": true, "fr": true, "sa": true, "so": true,
		// French & Spanish
		"lun": true, "mar": true, "mer": true, "jeu": true, "ven": true, "sam": true, "dim": true,
		"mié": true, "mie": true, "jue": true, "vie": true, "sáb": true, "sab": true, "dom": true,
	}
	lastClockRE   = regexp.MustCompile(`^\d{1,2}:\d{2}(?::\d{2})?$`)
	lastISOTimeRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}`)
)

func isWeekday(text string) bool {
	return weekdays[strings.TrimSuffix(jsToLower(text), ".")]
}

// findLastTimestamp returns the token index (>= 2) where the login timestamp
// begins and how many tokens belong to `lastSeen` (4 for `Weekday Mon Day
// HH:MM`, 1 for ISO-8601), or (-1, 0) when the line has no login timestamp.
func findLastTimestamp(toks []token) (idx, width int) {
	for i := 2; i < len(toks); i++ {
		if lastISOTimeRE.MatchString(toks[i].text) {
			return i, 1
		}
		if isWeekday(toks[i].text) && i+3 < len(toks) && lastClockRE.MatchString(toks[i+3].text) {
			return i, 4
		}
	}
	return -1, 0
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
		weekdayIdx, seenWidth := findLastTimestamp(toks)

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
		var seen []string
		for _, t := range toks[weekdayIdx:min(weekdayIdx+seenWidth, len(toks))] {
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
