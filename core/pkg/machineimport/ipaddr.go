package machineimport

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The web app reads addresses with ipaddr.js 2.5 (through
// frontend/src/lib/topology/cidr.ts), which accepts more than net/netip:
// IPv4 in octal, hex and the short forms ("10.1", "167772161"), IPv6 zone
// ids, IPv4 inside IPv6. This is the part of it the parsers use, ported
// rule for rule, so an address valid in the web app is valid here and
// prints the same.

// ipv4Part is one ipaddr.js IPv4 part: decimal, octal with a leading 0, or
// hex. Its i flag is spelled out ([a-fA-F], 0[xX]).
const ipv4Part = `(0?\d+|0[xX][a-fA-F0-9]+)`

const (
	ipv6Part  = `(?:[0-9a-fA-F]+::?)+`
	zoneIndex = `%[0-9a-zA-Z]{1,}`
	ipv4Quad  = ipv4Part + `\.` + ipv4Part + `\.` + ipv4Part + `\.` + ipv4Part
)

var (
	ipv4FourOctetRE  = regexp.MustCompile(`^` + ipv4Quad + `$`)
	ipv4ThreeOctetRE = regexp.MustCompile(`^` + ipv4Part + `\.` + ipv4Part + `\.` + ipv4Part + `$`)
	ipv4TwoOctetRE   = regexp.MustCompile(`^` + ipv4Part + `\.` + ipv4Part + `$`)
	ipv4LongValueRE  = regexp.MustCompile(`^` + ipv4Part + `$`)
	octalRE          = regexp.MustCompile(`^0[0-7]+$`)
	hexRE            = regexp.MustCompile(`^0[xX][a-fA-F0-9]+$`)

	ipv6ZoneRE                   = regexp.MustCompile(zoneIndex)
	ipv6ZoneTailRE               = regexp.MustCompile(`%` + jsAny + `+$`)
	ipv6NativeRE                 = regexp.MustCompile(`^(::)?(` + ipv6Part + `)?([0-9a-fA-F]+)?(::)?(` + zoneIndex + `)?$`)
	ipv6DeprecatedTransitionalRE = regexp.MustCompile(`^(?:::)(` + ipv4Quad + `(` + zoneIndex + `)?)$`)
	ipv6TransitionalRE           = regexp.MustCompile(`^((?:` + ipv6Part + `)|(?:::)(?:` + ipv6Part + `)?)` + ipv4Quad + `(` + zoneIndex + `)?$`)

	cidrRE     = regexp.MustCompile(`^(` + jsAny + `+)/(\d+)$`)
	rfc5952Run = regexp.MustCompile(`((^|:)(0(:|$)){2,})`)
)

// nan stands for JavaScript's NaN among parsed parts: it fails every range
// check.
var nan = math.NaN()

// ipAddr is a parsed address: four octets, or eight IPv6 parts and a zone.
type ipAddr struct {
	v6     bool
	octets [4]int
	parts  [8]int
	zone   string
}

// String is ipaddr.js's toString: dotted IPv4, or RFC 5952 IPv6 with its
// zone.
func (a ipAddr) String() string {
	if !a.v6 {
		return strconv.Itoa(a.octets[0]) + "." + strconv.Itoa(a.octets[1]) + "." +
			strconv.Itoa(a.octets[2]) + "." + strconv.Itoa(a.octets[3])
	}
	groups := make([]string, 8)
	for i, p := range a.parts {
		groups[i] = strconv.FormatInt(int64(p), 16)
	}
	s := strings.Join(groups, ":")
	suffix := ""
	if a.zone != "" {
		suffix = "%" + a.zone
	}
	// The longest run of zero groups, the leftmost of equal ones, becomes
	// "::".
	bestIdx, bestLen, bestGroups := 0, -1, -1
	for _, m := range rfc5952Run.FindAllStringIndex(s, -1) {
		if g := strings.Count(s[m[0]:m[1]], "0"); g > bestGroups {
			bestGroups, bestIdx, bestLen = g, m[0], m[1]-m[0]
		}
	}
	if bestLen < 0 {
		return s + suffix
	}
	return s[:bestIdx] + "::" + s[bestIdx+bestLen:] + suffix
}

// jsParseInt is JavaScript's parseInt(s, radix) for the strings ipaddr.js
// hands it: an optional 0x before hex digits (radix 16, or radix 0 for
// parseInt without one), then the longest run of digits; NaN when there is
// none. Large values lose precision as JavaScript's do; every caller only
// compares them with bounds far below that.
func jsParseInt(s string, radix int) float64 {
	s = jsTrim(s)
	if (radix == 16 || radix == 0) && len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		s, radix = s[2:], 16
	}
	if radix == 0 {
		radix = 10
	}
	v, digits := 0.0, 0
	for _, c := range s {
		d := digitValue(c)
		if d < 0 || d >= radix {
			break
		}
		v = v*float64(radix) + float64(d)
		digits++
	}
	if digits == 0 {
		return nan
	}
	return v
}

func digitValue(c rune) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'z':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'Z':
		return int(c-'A') + 10
	}
	return -1
}

// parseIntAuto is ipaddr.js's IPv4 part reader: hex after 0x, octal after a
// leading 0 (an error when a digit is 8 or 9), decimal otherwise.
func parseIntAuto(s string) (float64, bool) {
	if hexRE.MatchString(s) {
		return jsParseInt(s, 16), true
	}
	if len(s) > 1 && s[0] == '0' && '0' <= s[1] && s[1] <= '9' {
		if octalRE.MatchString(s) {
			return jsParseInt(s, 8), true
		}
		return 0, false
	}
	return jsParseInt(s, 10), true
}

// parseIPv4 is ipaddr.IPv4.parse: the four-part form, then one 32-bit
// value, then a.b (b 24 bits), then a.b.c (c 16 bits).
func parseIPv4(s string) (ipAddr, bool) {
	var vals [4]float64
	if m := ipv4FourOctetRE.FindStringSubmatch(s); m != nil {
		for i := range 4 {
			v, ok := parseIntAuto(m[i+1])
			if !ok {
				return ipAddr{}, false
			}
			vals[i] = v
		}
	} else if m := ipv4LongValueRE.FindStringSubmatch(s); m != nil {
		v, ok := parseIntAuto(m[1])
		if !ok || v > 0xffffffff || v < 0 {
			return ipAddr{}, false
		}
		u := uint32(v)
		vals = [4]float64{float64(u >> 24), float64(u >> 16 & 0xff), float64(u >> 8 & 0xff), float64(u & 0xff)}
	} else if m := ipv4TwoOctetRE.FindStringSubmatch(s); m != nil {
		v, ok := parseIntAuto(m[2])
		if !ok || v > 0xffffff || v < 0 {
			return ipAddr{}, false
		}
		a, ok := parseIntAuto(m[1])
		if !ok {
			return ipAddr{}, false
		}
		u := uint32(v)
		vals = [4]float64{a, float64(u >> 16 & 0xff), float64(u >> 8 & 0xff), float64(u & 0xff)}
	} else if m := ipv4ThreeOctetRE.FindStringSubmatch(s); m != nil {
		v, ok := parseIntAuto(m[3])
		if !ok || v > 0xffff || v < 0 {
			return ipAddr{}, false
		}
		a, okA := parseIntAuto(m[1])
		b, okB := parseIntAuto(m[2])
		if !okA || !okB {
			return ipAddr{}, false
		}
		u := uint32(v)
		vals = [4]float64{a, b, float64(u >> 8 & 0xff), float64(u & 0xff)}
	} else {
		return ipAddr{}, false
	}
	var a ipAddr
	for i, v := range vals {
		if !(0 <= v && v <= 255) {
			return ipAddr{}, false
		}
		a.octets[i] = int(v)
	}
	return a, true
}

// expandIPv6 is ipaddr.js's expandIPv6: it takes the zone off, fills "::"
// with the zero parts missing from `parts`, and reads each part (NaN for an
// empty one or one over 4 digits).
func expandIPv6(s string, parts int) ([]float64, string, bool) {
	if strings.Index(s, "::") != strings.LastIndex(s, "::") {
		return nil, "", false
	}
	zone := ipv6ZoneRE.FindString(s)
	if zone != "" {
		zone = zone[1:]
		s = ipv6ZoneTailRE.ReplaceAllString(s, "")
	}
	colons := strings.Count(s, ":")
	if strings.HasPrefix(s, "::") {
		colons--
	}
	if strings.HasSuffix(s, "::") {
		colons--
	}
	if colons >= parts {
		return nil, "", false
	}
	s = strings.Replace(s, "::", ":"+strings.Repeat("0:", max(parts-colons, 0)), 1)
	s = strings.TrimSuffix(strings.TrimPrefix(s, ":"), ":")
	var out []float64
	for _, p := range strings.Split(s, ":") {
		if utf16Len(p) > 4 {
			out = append(out, nan)
		} else {
			out = append(out, jsParseInt(p, 16))
		}
	}
	return out, zone, true
}

// parseIPv6 is ipaddr.IPv6.parse: the IPv4-mapped short form ("::1.2.3.4"),
// then plain IPv6, then IPv6 ending in a dotted IPv4.
func parseIPv6(s string) (ipAddr, bool) {
	if m := ipv6DeprecatedTransitionalRE.FindStringSubmatch(s); m != nil {
		return parseIPv6("::ffff:" + m[1])
	}
	if ipv6NativeRE.MatchString(s) {
		parts, zone, ok := expandIPv6(s, 8)
		if !ok {
			return ipAddr{}, false
		}
		return newIPv6(parts, zone)
	}
	m := ipv6TransitionalRE.FindStringSubmatch(s)
	if m == nil {
		return ipAddr{}, false
	}
	addr := m[1]
	if !strings.HasSuffix(addr, "::") {
		addr = addr[:len(addr)-1]
	}
	parts, zone, ok := expandIPv6(addr+m[6], 6)
	if !ok {
		return ipAddr{}, false
	}
	var octets [4]float64
	for i := range 4 {
		o := jsParseInt(m[i+2], 0)
		if !(0 <= o && o <= 255) {
			return ipAddr{}, false
		}
		octets[i] = o
	}
	parts = append(parts, float64(int(octets[0])<<8|int(octets[1])), float64(int(octets[2])<<8|int(octets[3])))
	return newIPv6(parts, zone)
}

// newIPv6 is the IPv6 constructor's check: eight 16-bit parts, or sixteen
// bytes paired into them.
func newIPv6(parts []float64, zone string) (ipAddr, bool) {
	if len(parts) == 16 {
		paired := make([]float64, 8)
		for i := range 8 {
			paired[i] = float64(jsInt32(parts[2*i])<<8 | jsInt32(parts[2*i+1]))
		}
		parts = paired
	}
	if len(parts) != 8 {
		return ipAddr{}, false
	}
	a := ipAddr{v6: true, zone: zone}
	for i, p := range parts {
		if !(0 <= p && p <= 0xffff) {
			return ipAddr{}, false
		}
		a.parts[i] = int(p)
	}
	return a, true
}

// jsInt32 is JavaScript's ToInt32, as a bitwise operator applies it.
func jsInt32(v float64) int32 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return int32(uint32(int64(math.Trunc(math.Mod(v, 1<<32)))))
}

// parseIP is ipaddr.parse: IPv6 when the string holds a colon and reads as
// one, IPv4 otherwise.
func parseIP(s string) (ipAddr, bool) {
	if strings.Contains(s, ":") {
		if a, ok := parseIPv6(s); ok {
			return a, true
		}
	}
	return parseIPv4(s)
}

// parseCIDR is ipaddr.parseCIDR: an address, a slash and a prefix length,
// IPv6 (0-128) tried before IPv4 (0-32).
func parseCIDR(s string) (ipAddr, int, bool) {
	m := cidrRE.FindStringSubmatch(s)
	if m == nil {
		return ipAddr{}, 0, false
	}
	prefix := jsParseInt(m[2], 10)
	if prefix <= 128 {
		if a, ok := parseIPv6(m[1]); ok {
			return a, int(prefix), true
		}
	}
	if prefix <= 32 {
		if a, ok := parseIPv4(m[1]); ok {
			return a, int(prefix), true
		}
	}
	return ipAddr{}, 0, false
}

// isValidCidr is cidr.ts's isValidCidr.
func isValidCidr(value string) bool {
	_, _, ok := parseCIDR(jsTrim(value))
	return ok
}

// isValidIP is cidr.ts's isValidIp: a bare address, no prefix.
func isValidIP(value string) bool {
	_, ok := parseIP(jsTrim(value))
	return ok
}

// hostAddr is cidr.ts's hostAddr: the address of an address or a CIDR, as
// ipaddr.js prints it.
func hostAddr(value string) (string, bool) {
	v := jsTrim(value)
	if strings.Contains(v, "/") {
		a, _, ok := parseCIDR(v)
		if !ok {
			return "", false
		}
		return a.String(), true
	}
	a, ok := parseIP(v)
	if !ok {
		return "", false
	}
	return a.String(), true
}

// subnetMaskZeros is how many trailing zero bits each valid mask octet has.
var subnetMaskZeros = map[int]int{0: 8, 128: 7, 192: 6, 224: 5, 240: 4, 248: 3, 252: 2, 254: 1, 255: 0}

// maskToPrefix is cidr.ts's maskToPrefix: a dotted IPv4 netmask's prefix
// length, false for anything but a contiguous IPv4 mask.
func maskToPrefix(mask string) (int, bool) {
	a, ok := parseIP(jsTrim(mask))
	if !ok || a.v6 {
		return 0, false
	}
	zeros, stop := 0, false
	for i := 3; i >= 0; i-- {
		z, ok := subnetMaskZeros[a.octets[i]]
		if !ok || (stop && z != 0) {
			return 0, false
		}
		if z != 8 {
			stop = true
		}
		zeros += z
	}
	return 32 - zeros, true
}
