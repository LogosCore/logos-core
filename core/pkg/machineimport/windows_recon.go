package machineimport

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	quserDateRE   = regexp.MustCompile(`^\d{1,4}[./-]\d{1,2}[./-]\d{1,4}$`)
	smbIdleTimeRE = regexp.MustCompile(`^\d{1,4}:\d{2}(?::\d{2})?$`)
)

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isMulticastOrBroadcastIPv4 reports 224.0.0.0/4 multicast and 240.0.0.0/4
// reserved/broadcast (including 255.255.255.255) destinations that Windows
// `route print` lists on every adapter.
func isMulticastOrBroadcastIPv4(a ipAddr) bool {
	return !a.v6 && a.octets[0] >= 224
}

// --- quser / query user ------------------------------------------------------

// parseQuser reads Windows `quser` / `query user` output:
//
//	 USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME
//	>administrator         rdp-tcp#2           2  Active          .  6/10/2026 2:02 PM
//	 svc_backup                                3  Disc      1+04:12  10.06.2026 09:15
//
// Disconnected sessions omit SESSIONNAME, shifting the numeric session ID to
// the column right after USERNAME. Column headers and "No User exists" lines
// lack a numeric ID column and are skipped regardless of display language.
func parseQuser(output []string) SubParse {
	var lines []*ParsedLine
	skippedCount := 0
	logins := []ParsedLogin{}
	byUser := map[string]int{}

	for _, raw := range output {
		toks := tokenize(raw)
		if len(toks) == 0 {
			lines = append(lines, skippedLine(raw))
			continue
		}

		user, userStart, userEnd, afterUser, ok := quserUserToken(toks)
		if !ok {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		ttyTok, idIdx, ok := quserSessionAndID(toks, afterUser)
		if !ok || idIdx+1 >= len(toks) {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		tty := ""
		if ttyTok != nil {
			tty = ttyTok.text
		}
		lastSeen := quserLogonTime(toks, idIdx)

		spans := []span{{userStart, userEnd, RoleUsed}}
		if ttyTok != nil {
			spans = append(spans, span{ttyTok.start, ttyTok.end, RoleUsed})
		}
		lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans)})

		key := jsToLower(user)
		if i, exists := byUser[key]; exists {
			logins[i].Count++
			if logins[i].TTY == "" && tty != "" {
				logins[i].TTY = tty
			}
			if logins[i].LastSeen == "" && lastSeen != "" {
				logins[i].LastSeen = lastSeen
			}
		} else {
			byUser[key] = len(logins)
			logins = append(logins, ParsedLogin{
				User:     user,
				TTY:      tty,
				LastSeen: lastSeen,
				Count:    1,
			})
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

func quserUserToken(toks []token) (user string, start, end, nextIdx int, ok bool) {
	t0 := toks[0]
	if t0.text == ">" {
		if len(toks) < 2 {
			return "", 0, 0, 0, false
		}
		t1 := toks[1]
		return t1.text, t1.start, t1.end, 2, true
	}
	if strings.HasPrefix(t0.text, ">") {
		if len(t0.text) == 1 {
			return "", 0, 0, 0, false
		}
		return t0.text[1:], t0.start + 1, t0.end, 1, true
	}
	return t0.text, t0.start, t0.end, 1, true
}

func quserSessionAndID(toks []token, afterUser int) (tty *token, idIdx int, ok bool) {
	if afterUser >= len(toks) {
		return nil, 0, false
	}
	// Active session: SESSIONNAME (console, rdp-tcp#2) followed by numeric ID.
	if afterUser+1 < len(toks) && !isDigits(toks[afterUser].text) && isDigits(toks[afterUser+1].text) {
		return &toks[afterUser], afterUser + 1, true
	}
	// Disconnected session: SESSIONNAME is blank, so numeric ID immediately follows USERNAME.
	if isDigits(toks[afterUser].text) {
		return nil, afterUser, true
	}
	return nil, 0, false
}

func quserLogonTime(toks []token, idIdx int) string {
	// After ID come STATE and IDLE TIME, then LOGON TIME starting with a date.
	// Scanning for the date token handles multi-word localized STATE/IDLE values.
	for i := idIdx + 2; i < len(toks); i++ {
		if quserDateRE.MatchString(toks[i].text) {
			return joinTokens(toks[i:])
		}
	}
	if idIdx+3 < len(toks) {
		return joinTokens(toks[idIdx+3:])
	}
	return ""
}

func joinTokens(toks []token) string {
	parts := make([]string, len(toks))
	for i, t := range toks {
		parts[i] = t.text
	}
	return strings.Join(parts, " ")
}

// --- net session -------------------------------------------------------------

// parseNetSession reads Windows `net session` output:
//
//	Computer               User name            Client Type       Opens Idle time
//	-------------------------------------------------------------------------------
//	\\10.10.20.15          ADMINISTRATOR        Windows 2002      2     00:00:14
//
// Every session row begins with `\\<computer>`. Anonymous sessions (blank user)
// and computer-account GPO polls (`WORKSTATION$`) are skipped as noise so
// Domain Controller pastes yield real operator/service footprints alone.
func parseNetSession(output []string) SubParse {
	var lines []*ParsedLine
	skippedCount := 0
	logins := []ParsedLogin{}
	byKey := map[string]int{}

	for _, raw := range output {
		toks := tokenize(raw)
		if len(toks) == 0 {
			lines = append(lines, skippedLine(raw))
			continue
		}

		if !strings.HasPrefix(toks[0].text, `\\`) || len(toks[0].text) <= 2 {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		// A row with no username leaves only `\\host <opens> <idle>` (3 tokens),
		// `\\host <idle>` (2 tokens), or jumps straight past the 20-char blank
		// User name column into Client Type (`\\host` + >=18 spaces at col >=40).
		if len(toks) < 2 ||
			(len(toks) == 2 && smbIdleTimeRE.MatchString(toks[1].text)) ||
			(len(toks) == 3 && isDigits(toks[1].text) && smbIdleTimeRE.MatchString(toks[2].text)) ||
			(toks[1].start >= 40 && toks[1].start-toks[0].end >= 18) {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		userTok := toks[1]
		user := userTok.text
		// Machine accounts (`PC01$`) authenticate over SMB for GPO/SYSVOL and
		// are computers, not user identities.
		if strings.HasSuffix(user, "$") {
			lines = append(lines, skippedLine(raw))
			skippedCount++
			continue
		}

		rawFrom := toks[0].text[2:]
		from := ""
		if !isLocalOrigin(rawFrom) {
			from = rawFrom
		}

		spans := []span{{userTok.start, userTok.end, RoleUsed}}
		if from != "" {
			spans = append(spans, span{toks[0].start + 2, toks[0].end, RoleUsed})
		}
		lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans)})

		key := jsToLower(user) + "|" + jsToLower(from)
		if i, exists := byKey[key]; exists {
			logins[i].Count++
		} else {
			byKey[key] = len(logins)
			logins = append(logins, ParsedLogin{
				User:  user,
				From:  from,
				TTY:   "smb",
				Count: 1,
			})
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

// --- route print -------------------------------------------------------------

// parseRoutePrint reads Windows `route print` (IPv4 and IPv6 Active and
// Persistent Route tables). On-link routes ("On-link", "На связи", etc.) and
// loopback/link-local/multicast/broadcast entries carry no pivot signal and
// are skipped across all display languages without needing localized keywords.
func parseRoutePrint(output []string) SubParse {
	var lines []*ParsedLine
	routes := []ParsedRoute{}
	byKey := map[string]int{}
	errorCount, skippedCount := 0, 0

	for _, raw := range output {
		toks := tokenize(raw)
		if len(toks) == 0 {
			lines = append(lines, skippedLine(raw))
			continue
		}

		// IPv4 Active (`Dest Mask Gateway Interface Metric`) and Persistent
		// (`Dest Mask Gateway Metric`) route rows start with an IPv4 address
		// and dotted mask.
		if len(toks) >= 4 && strings.Count(toks[0].text, ".") == 3 && strings.Count(toks[1].text, ".") == 3 {
			destAddr, destOK := parseIPv4(toks[0].text)
			prefix, maskOK := maskToPrefix(toks[1].text)
			if destOK && !maskOK {
				spans := []span{{toks[1].start, toks[1].end, RoleError}}
				lines = append(lines, &ParsedLine{
					Raw:      raw,
					Segments: segmentLine(raw, spans),
					Error:    "Not a valid subnet mask: " + toks[1].text,
				})
				errorCount++
				continue
			}
			if destOK && maskOK {
				gwAddr, gwOK := parseIPv4(toks[2].text)
				if !gwOK {
					// On-link Active Route in any display language ends with
					// `<Interface IPv4> <Metric digits>`.
					if len(toks) >= 5 && isDigits(toks[len(toks)-1].text) {
						if _, ifOK := parseIPv4(toks[len(toks)-2].text); ifOK {
							lines = append(lines, skippedLine(raw))
							skippedCount++
							continue
						}
					}
					spans := []span{{toks[2].start, toks[2].end, RoleError}}
					lines = append(lines, &ParsedLine{
						Raw:      raw,
						Segments: segmentLine(raw, spans),
						Error:    "Not a valid gateway IP: " + toks[2].text,
					})
					errorCount++
					continue
				}

				destCIDR := destAddr.String() + "/" + strconv.Itoa(prefix)
				gw := gwAddr.String()
				isDefault := destAddr.String() == "0.0.0.0" && prefix == 0
				if gw == "0.0.0.0" ||
					isNoiseAddress(gw) ||
					(!isDefault && (isNoiseAddress(destAddr.String()) || isMulticastOrBroadcastIPv4(destAddr))) {
					lines = append(lines, skippedLine(raw))
					skippedCount++
					continue
				}

				iface := ""
				spans := []span{
					{toks[0].start, toks[0].end, RoleUsed},
					{toks[1].start, toks[1].end, RoleUsed},
					{toks[2].start, toks[2].end, RoleUsed},
				}
				if len(toks) >= 5 {
					if ifAddr, ifOK := parseIPv4(toks[3].text); ifOK {
						iface = ifAddr.String()
						spans = append(spans, span{toks[3].start, toks[3].end, RoleUsed})
					}
				}
				lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans)})

				key := destCIDR + "|" + gw
				if idx, exists := byKey[key]; exists {
					if routes[idx].Interface == "" && iface != "" {
						routes[idx].Interface = iface
					}
				} else {
					byKey[key] = len(routes)
					routes = append(routes, ParsedRoute{Destination: destCIDR, Gateway: gw, Interface: iface})
				}
				continue
			}
		}

		// IPv6 Active and Persistent route rows: `<If int> <Metric int> <Dest IPv6 CIDR> <Gateway>`.
		if len(toks) >= 4 && isDigits(toks[0].text) && isDigits(toks[1].text) &&
			strings.Contains(toks[2].text, "/") && strings.Contains(toks[2].text, ":") {
			destCIDR := toks[2].text
			if !isValidCidr(destCIDR) {
				spans := []span{{toks[2].start, toks[2].end, RoleError}}
				lines = append(lines, &ParsedLine{
					Raw:      raw,
					Segments: segmentLine(raw, spans),
					Error:    "Not a valid destination: " + destCIDR,
				})
				errorCount++
				continue
			}
			gwRaw := toks[3].text
			// On-link keywords ("On-link", "На связи") contain no colon, while
			// every IPv6 gateway address does.
			if len(toks) > 4 || !strings.Contains(gwRaw, ":") {
				lines = append(lines, skippedLine(raw))
				skippedCount++
				continue
			}
			gw := cleanWinAddress(gwRaw)
			if !isValidIP(gw) {
				spans := []span{{toks[3].start, toks[3].end, RoleError}}
				lines = append(lines, &ParsedLine{
					Raw:      raw,
					Segments: segmentLine(raw, spans),
					Error:    "Not a valid gateway IP: " + gwRaw,
				})
				errorCount++
				continue
			}
			isDefault := destCIDR == "::/0"
			if gw == "::" || isNoiseAddress(gw) || (!isDefault && isNoiseAddress(destCIDR)) {
				lines = append(lines, skippedLine(raw))
				skippedCount++
				continue
			}

			spans := []span{
				{toks[2].start, toks[2].end, RoleUsed},
				{toks[3].start, toks[3].start + len(gw), RoleUsed},
			}
			lines = append(lines, &ParsedLine{Raw: raw, Segments: segmentLine(raw, spans)})

			key := destCIDR + "|" + gw
			if _, exists := byKey[key]; !exists {
				byKey[key] = len(routes)
				routes = append(routes, ParsedRoute{Destination: destCIDR, Gateway: gw})
			}
			continue
		}

		lines = append(lines, skippedLine(raw))
		skippedCount++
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
