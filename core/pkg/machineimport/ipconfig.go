package machineimport

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// adapterHeaderRE matches a non-indented section header ending in ":",
	// "Ethernet adapter X:" or "Адаптер Ethernet X:". The global banner
	// ("Windows IP Configuration") has no colon and never matches.
	adapterHeaderRE = regexp.MustCompile(`^(` + jsNonSpace + `[^:]*):` + jsSpace + `*$`)

	// fieldRE matches an indented field line, `   Key . . . . : value`. The
	// value, and the space after the colon, may be missing ("Default
	// Gateway . . . :" with no gateway). The lazy key and the [ .]* leader
	// keep colons inside the value (times, IPv6) out of the key.
	fieldRE = regexp.MustCompile(`^(` + jsSpace + `+)(` + jsNonSpace + `[^:]*?)[ .]*:(?:` + jsSpace + `(` + jsAny + `*))?$`)

	// virtualAdapterNameRE and virtualAdapterDescRE (matched lowercased)
	// find host-side virtual adapters, Windows' docker0 and virbr0: Hyper-V
	// vSwitch and WSL (vEthernet ...), VMware and VirtualBox host-only NICs,
	// OpenVPN TAP, Npcap and Microsoft loopback. Their subnets are host-local
	// and collide across hosts, so they are recognized and never imported,
	// as in `ip a`. vEthernet is matched anywhere in the name: a localized
	// header keeps the type word ("Ethernet vEthernet (...)" in Russian).
	// Driver descriptions stay in the vendor's English on a localized
	// Windows.
	virtualAdapterNameRE = regexp.MustCompile(`\bvethernet\b`)
	virtualAdapterDescRE = regexp.MustCompile(`hyper-v virtual|vmware virtual|virtualbox host-only|tap-windows|loopback adapter`)

	// macRE is a MAC after normalization: six colon-separated octets.
	// Tunnel adapters print 8-octet pseudo-MACs (00-00-00-00-00-00-00-E0),
	// which never reach the form.
	macRE = regexp.MustCompile(`^(?:[0-9a-f]{2}:){5}[0-9a-f]{2}$`)

	stateSuffixRE = regexp.MustCompile(`\([^)]*\)` + jsSpace + `*$`)
	zoneSuffixRE  = regexp.MustCompile(`%\w+$`)
)

// canonicalKey translates a localized field label to its canonical English
// key; an English or unknown label is itself, lowercased (unknown ones are
// then noise).
func canonicalKey(rawKey string) string {
	norm := collapseSpace(jsToLower(jsTrim(rawKey)))
	if k, ok := ipconfigKeyAliases[norm]; ok {
		return k
	}
	return norm
}

// parseAdapterHeader reads an adapter section's header: its name, and
// whether the section is excluded (tunnel or host-side virtual). The
// localized adapter keyword splits it: the type before it ("Ethernet
// adapter"; Russian's "Адаптер" leads), the name after it. In a display
// language it does not know, the whole header is the name, so sections
// still split rather than run together.
func parseAdapterHeader(raw string) (name string, excluded, ok bool) {
	m := adapterHeaderRE.FindStringSubmatch(raw)
	if m == nil {
		return "", false, false
	}
	head := jsTrim(m[1])
	lower := jsToLower(head)

	kwIdx, kwLen := -1, 0
	for _, kw := range adapterKeywords {
		if i := strings.Index(lower, kw); i >= 0 {
			kwIdx, kwLen = i, len(kw)
			break
		}
	}
	if kwIdx < 0 {
		return head, false, true
	}

	before := lower[:kwIdx]
	// The web app cuts the header where the keyword ends in its lowercased
	// copy, counted in UTF-16 units; the same count here keeps a header
	// whose lowercase is longer (İ) cut where the web app cuts it.
	after := jsTrim(sliceFromUTF16(head, utf16Len(lower[:kwIdx+kwLen])))
	name = after
	if name == "" {
		name = head
	}
	isTunnel := false
	for _, kw := range tunnelKeywords {
		if strings.Contains(before, kw) {
			isTunnel = true
			break
		}
	}
	return name, isTunnel || virtualAdapterNameRE.MatchString(asciiLower(name)), true
}

// cleanWinAddress strips ipconfig's state suffix ("10.0.0.5(Preferred)",
// "(Deprecated)", "(Duplicate)") and an IPv6 zone index ("fe80::1%12").
func cleanWinAddress(value string) string {
	return zoneSuffixRE.ReplaceAllString(stateSuffixRE.ReplaceAllString(value, ""), "")
}

// adapterSection is the adapter section being read. Like `ip a`'s, its
// name, MAC and address lines are tagged used before it is known whether it
// is imported (tentative), and demoted if it is dropped. Its routes are kept
// apart: a real gateway counts even when the adapter has no address.
type adapterSection struct {
	iface      ParsedInterface
	excluded   bool
	tentative  []*ParsedLine
	routes     []ParsedRoute
	routeLines []*ParsedLine
}

// pendingIPv4 is an IPv4 address waiting for the Subnet Mask line below it.
// noise (an excluded adapter, an APIPA or loopback address) keeps the pair
// skipped while it still takes the mask line.
type pendingIPv4 struct {
	addr  string
	noise bool
	line  *ParsedLine
}

// ipconfigParser holds parseIpconfig's state between lines.
type ipconfigParser struct {
	lines        []*ParsedLine
	interfaces   []ParsedInterface
	routes       []ParsedRoute
	hostname     string
	errorCount   int
	skippedCount int
	cur          *adapterSection
	pendingV4    *pendingIPv4
	// currentKey is the last field key seen, which key-less continuation
	// lines carry on.
	currentKey string
}

// parseIpconfig reads Windows `ipconfig` and `ipconfig /all`: key-value
// lines per adapter section, the one command that gives several things at
// once: interfaces, their default-gateway routes (the pivot signal) and the
// machine's name. Unlike `ip a`:
//   - The IPv4 address and its subnet mask are separate lines, paired
//     (pendingV4) and joined into a CIDR.
//   - Multi-value fields (Default Gateway with IPv6 and IPv4, DNS Servers)
//     go on in key-less indented lines; currentKey says whose they are.
//   - Field labels are localized, each translated to a canonical key
//     (ipconfig_locales.go: English and Russian). In an unknown display
//     language sections still split, every field is skipped, and nothing is
//     imported, without an error.
func parseIpconfig(output []string) SubParse {
	p := &ipconfigParser{interfaces: []ParsedInterface{}, routes: []ParsedRoute{}}
	for _, raw := range output {
		p.line(raw)
	}
	p.flush()

	used := len(p.interfaces) + len(p.routes)
	if p.hostname != "" {
		used++
	}
	return SubParse{
		Lines:        valueLines(p.lines),
		Interfaces:   p.interfaces,
		Routes:       p.routes,
		Logins:       []ParsedLogin{},
		Hostname:     p.hostname,
		ErrorCount:   p.errorCount,
		UsedCount:    used,
		SkippedCount: p.skippedCount,
	}
}

// failPendingV4 marks an IPv4 address that never met its mask: it cannot be
// a CIDR, so its line becomes the error (blocking, as in `ip a`).
func (p *ipconfigParser) failPendingV4() {
	if p.pendingV4 == nil {
		return
	}
	if !p.pendingV4.noise {
		l := p.pendingV4.line
		l.Error = "IPv4 address has no Subnet Mask line below it."
		segs := make([]Segment, len(l.Segments))
		for i, s := range l.Segments {
			if s.Role == RoleUsed {
				s.Role = RoleError
			}
			segs[i] = s
		}
		l.Segments = segs
		p.errorCount++
	}
	p.pendingV4 = nil
}

// exclude turns the current adapter excluded mid-section (Media
// disconnected, or a virtual Description after the header) and demotes its
// lines.
func (p *ipconfigParser) exclude() {
	if p.cur == nil || p.cur.excluded {
		return
	}
	p.cur.excluded = true
	demoteToSkipped(p.cur.tentative)
	demoteToSkipped(p.cur.routeLines)
	p.cur.tentative = nil
	p.cur.routes = nil
	p.cur.routeLines = nil
}

// flush commits or drops the current adapter, as `ip a` does: one excluded
// or without an address is dropped, demoted and counted as skipped. The
// routes of any adapter not excluded are kept.
func (p *ipconfigParser) flush() {
	p.failPendingV4()
	if p.cur == nil {
		return
	}
	if !p.cur.excluded && len(p.cur.iface.Addresses) > 0 {
		p.interfaces = append(p.interfaces, p.cur.iface)
	} else {
		demoteToSkipped(p.cur.tentative)
		p.skippedCount++
	}
	if !p.cur.excluded {
		p.routes = append(p.routes, p.cur.routes...)
	}
	p.cur = nil
}

// valueLine builds a line whose one tagged span is text, found from the end
// of raw (values follow the dotted key); a skipped line when text is empty
// or not there.
func valueLine(raw, text string, role SegRole, errMsg string) *ParsedLine {
	start := strings.LastIndex(raw, text)
	if text == "" || start == -1 {
		return skippedLine(raw)
	}
	return &ParsedLine{Raw: raw, Segments: segmentLine(raw, []span{{start, start + len(text), role}}), Error: errMsg}
}

// gateway reads a Default Gateway value, keyed or a continuation. Empty or
// unspecified (0.0.0.0, ::) is no gateway, and a link-local IPv6 gateway
// carries no pivot signal (as fe80 addresses do not); any other is a
// default route through this adapter. An error or skipped span covers the
// value as printed, a used one the cleaned address alone, so a state
// suffix never shows green.
func (p *ipconfigParser) gateway(raw, value string) {
	gw := cleanWinAddress(value)
	if !isValidIP(gw) {
		p.lines = append(p.lines, valueLine(raw, value, RoleError, "Not a valid gateway IP: "+value))
		p.errorCount++
		return
	}
	if p.cur == nil || p.cur.excluded || gw == "0.0.0.0" || gw == "::" || isNoiseAddress(gw) {
		p.lines = append(p.lines, valueLine(raw, value, RoleSkipped, ""))
		return
	}
	line := valueLine(raw, gw, RoleUsed, "")
	p.lines = append(p.lines, line)
	destination := "0.0.0.0/0"
	if strings.Contains(gw, ":") {
		destination = "::/0"
	}
	p.cur.routes = append(p.cur.routes, ParsedRoute{Destination: destination, Gateway: gw, Interface: p.cur.iface.Name})
	p.cur.routeLines = append(p.cur.routeLines, line)
}

func (p *ipconfigParser) line(raw string) {
	if jsTrim(raw) == "" {
		p.currentKey = ""
		p.lines = append(p.lines, skippedLine(raw))
		return
	}

	// A non-indented line is an adapter header or a banner ("Windows IP
	// Configuration"): fields are always indented.
	if !startsWithJSSpace(raw) {
		name, excluded, ok := parseAdapterHeader(raw)
		if !ok {
			p.lines = append(p.lines, skippedLine(raw))
			return
		}
		p.flush()
		p.currentKey = ""
		p.cur = &adapterSection{iface: ParsedInterface{Name: name, Addresses: []string{}}, excluded: excluded}
		role := RoleUsed
		if excluded {
			role = RoleSkipped
		}
		headerLine := valueLine(raw, name, role, "")
		p.lines = append(p.lines, headerLine)
		if !excluded {
			p.cur.tentative = append(p.cur.tentative, headerLine)
		}
		return
	}

	field := fieldRE.FindStringSubmatch(raw)
	if field == nil {
		// Indented and key-less: the previous multi-value field goes on.
		// Only Default Gateway's carry signal (IPv6 first, IPv4 below);
		// DNS servers, suffix lists and the like are noise.
		if p.currentKey == "default gateway" {
			p.gateway(raw, jsTrim(raw))
		} else {
			p.lines = append(p.lines, skippedLine(raw))
		}
		return
	}

	key := canonicalKey(field[2])
	value := jsTrim(field[3])
	p.currentKey = key
	cur := p.cur

	switch {
	// Host Name is in the global section, before any adapter.
	case key == "host name" && cur == nil && value != "":
		if p.hostname == "" {
			p.hostname = value
		}
		p.lines = append(p.lines, valueLine(raw, value, RoleUsed, ""))

	case key == "physical address" && cur != nil:
		mac := strings.ReplaceAll(jsToLower(value), "-", ":")
		useMAC := !cur.excluded && macRE.MatchString(mac)
		role := RoleSkipped
		if useMAC {
			role = RoleUsed
		}
		line := valueLine(raw, value, role, "")
		p.lines = append(p.lines, line)
		if useMAC {
			cur.iface.MAC = mac
			cur.tentative = append(cur.tentative, line)
		}

	case key == "media state":
		// Media disconnected: the adapter is down, dropped like a DOWN `ip a`
		// interface. In an unknown language the drop of an address-less
		// adapter in flush does it.
		v := jsToLower(value)
		for _, kw := range mediaDisconnectedKeywords {
			if strings.Contains(v, kw) {
				p.exclude()
				break
			}
		}
		p.lines = append(p.lines, skippedLine(raw))

	case key == "description":
		if virtualAdapterDescRE.MatchString(asciiLower(value)) {
			p.exclude()
		}
		p.lines = append(p.lines, skippedLine(raw))

	// IPv4, also the Autoconfiguration IPv4 Address (APIPA) and the bare
	// "IP Address" of pre-Vista ipconfig. Its mask comes on the next line.
	case strings.HasSuffix(key, "ipv4 address") || strings.HasSuffix(key, "ip address"):
		p.failPendingV4()
		addr := cleanWinAddress(value)
		if !isValidIP(addr) || strings.Contains(addr, ":") {
			p.lines = append(p.lines, valueLine(raw, value, RoleError, "Not a valid IPv4 address: "+value))
			p.errorCount++
			return
		}
		if cur == nil {
			p.lines = append(p.lines, valueLine(raw, value, RoleError, "Address outside any adapter section."))
			p.errorCount++
			return
		}
		noise := cur.excluded || isNoiseAddress(addr)
		role := RoleUsed
		if noise {
			role = RoleSkipped
		}
		line := valueLine(raw, addr, role, "")
		p.lines = append(p.lines, line)
		if !noise {
			cur.tentative = append(cur.tentative, line)
		}
		p.pendingV4 = &pendingIPv4{addr: addr, noise: noise, line: line}

	case key == "subnet mask":
		pending := p.pendingV4
		if pending == nil {
			p.lines = append(p.lines, skippedLine(raw))
			return
		}
		p.pendingV4 = nil
		prefix, ok := maskToPrefix(value)
		if !ok {
			p.lines = append(p.lines, valueLine(raw, value, RoleError, "Not a valid subnet mask: "+value))
			p.errorCount++
			return
		}
		if pending.noise {
			p.lines = append(p.lines, valueLine(raw, value, RoleSkipped, ""))
			return
		}
		line := valueLine(raw, value, RoleUsed, "")
		p.lines = append(p.lines, line)
		cur.tentative = append(cur.tentative, line)
		cur.iface.Addresses = append(cur.iface.Addresses, pending.addr+"/"+strconv.Itoa(prefix))

	// Temporary (privacy churn) and link-local addresses are noise; a global
	// IPv6 is printed without its prefix, so it is taken as /128.
	case strings.HasSuffix(key, "ipv6 address"):
		addr := cleanWinAddress(value)
		switch {
		case key != "ipv6 address" || cur == nil || cur.excluded:
			p.lines = append(p.lines, valueLine(raw, value, RoleSkipped, ""))
		case !isValidIP(addr):
			p.lines = append(p.lines, valueLine(raw, value, RoleError, "Not a valid IPv6 address: "+value))
			p.errorCount++
		case isNoiseAddress(addr):
			p.lines = append(p.lines, valueLine(raw, value, RoleSkipped, ""))
		default:
			line := valueLine(raw, addr, RoleUsed, "")
			p.lines = append(p.lines, line)
			cur.tentative = append(cur.tentative, line)
			cur.iface.Addresses = append(cur.iface.Addresses, addr+"/128")
		}

	case key == "default gateway":
		if value != "" {
			p.gateway(raw, value)
		} else {
			p.lines = append(p.lines, skippedLine(raw))
		}

	// DHCP flags, lease times, DNS servers, DUIDs, NetBIOS: noise.
	default:
		p.lines = append(p.lines, skippedLine(raw))
	}
}
