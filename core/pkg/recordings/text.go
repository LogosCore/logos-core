package recordings

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

// Recordings read as text, for an agent (MCP) and anyone else who wants a
// session as words rather than a player: a terminal's asciicast as what its
// screen showed and what was typed, a desktop's keys as what was typed.

// TerminalText is a terminal recording read as text: Screen, what the
// process wrote with its escape codes taken out and its carriage returns and
// backspaces applied (a full-screen program reads poorly); Typed, its
// input in lines, each at its time (seconds from the start).
type TerminalText struct {
	Screen string
	Typed  []TypedLine
	// FullScreen: the process drew a full screen at some point (an
	// alternate screen, a cleared one): Screen shows it poorly.
	FullScreen bool
}

// TypedLine is one line typed, ended by Enter (or the recording's end),
// and when, in seconds from the recording's start.
type TypedLine struct {
	At   float64
	Text string
	// Ended: Enter ended it; false for the line being typed at the end.
	Ended bool
}

// ReadTerminalText reads an asciicast v2 (its header, then [time, code,
// data] events) as far as it is whole.
func ReadTerminalText(r io.Reader) (TerminalText, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	var screen screenText
	var typed typedText
	first := true
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 && !first {
			var ev []json.RawMessage
			if json.Unmarshal(line, &ev) == nil && len(ev) == 3 {
				var at float64
				var code, data string
				if json.Unmarshal(ev[0], &at) == nil && json.Unmarshal(ev[1], &code) == nil && json.Unmarshal(ev[2], &data) == nil {
					switch code {
					case "o":
						screen.write(data)
					case "i":
						typed.write(at, data)
					}
				}
			}
		}
		first = false
		if err == io.EOF {
			break
		}
		if err != nil {
			return TerminalText{}, err
		}
	}
	return TerminalText{Screen: screen.text(), Typed: typed.lines(), FullScreen: screen.full}, nil
}

// screenText applies a process's output to lines: printable characters at
// the cursor, carriage returns, backspaces and line feeds; escape codes
// dropped (an erase to the line's end applied).
type screenText struct {
	done []string
	cur  []rune
	col  int
	esc  []rune // an escape code under way
	full bool
}

func (s *screenText) write(data string) {
	for _, r := range data {
		if s.esc != nil {
			s.escape(r)
			continue
		}
		switch r {
		case 0x1b:
			s.esc = []rune{}
		case '\r':
			s.col = 0
		case '\n':
			s.done = append(s.done, string(s.cur))
			s.cur, s.col = nil, 0
		case '\b':
			if s.col > 0 {
				s.col--
			}
		case '\a':
		case '\t':
			s.put('\t')
		default:
			if unicode.IsControl(r) {
				continue
			}
			s.put(r)
		}
	}
}

func (s *screenText) put(r rune) {
	if s.col < len(s.cur) {
		s.cur[s.col] = r
	} else {
		for len(s.cur) < s.col {
			s.cur = append(s.cur, ' ')
		}
		s.cur = append(s.cur, r)
	}
	s.col++
}

// escape reads an escape code a rune at a time: a CSI (ESC [ … final), an
// OSC (ESC ] … BEL or ESC \), or a two-character one.
func (s *screenText) escape(r rune) {
	s.esc = append(s.esc, r)
	switch s.esc[0] {
	case '[':
		if len(s.esc) > 1 && r >= 0x40 && r <= 0x7e {
			params := string(s.esc[1 : len(s.esc)-1])
			switch r {
			case 'K':
				if params == "" || params == "0" {
					s.cur = s.cur[:min(s.col, len(s.cur))]
				}
			case 'J':
				s.full = true
			case 'h', 'l':
				if strings.Contains(params, "1049") || strings.Contains(params, "47") {
					s.full = true
				}
			}
			s.esc = nil
		}
	case ']':
		if r == '\a' || (r == '\\' && len(s.esc) > 1 && s.esc[len(s.esc)-2] == 0x1b) {
			s.esc = nil
		}
	default:
		s.esc = nil
	}
}

func (s *screenText) text() string {
	lines := append(append([]string{}, s.done...), string(s.cur))
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// typedText makes lines of what was typed: Enter ends one, a backspace takes
// a character back; keys that move or recall (arrows, Tab) show as marks,
// as what they did to the line is the shell's.
type typedText struct {
	done  []TypedLine
	cur   []rune
	at    float64
	begun bool
	esc   []rune
}

func (t *typedText) write(at float64, data string) {
	for _, r := range data {
		if !t.begun {
			t.at, t.begun = at, true
		}
		if t.esc != nil {
			t.esc = append(t.esc, r)
			if (len(t.esc) == 1 && r != '[' && r != 'O') || (len(t.esc) > 1 && r >= 0x40 && r <= 0x7e) {
				t.key(string(t.esc))
				t.esc = nil
			}
			continue
		}
		switch r {
		case 0x1b:
			t.esc = []rune{}
		case '\r', '\n':
			t.end(at)
		case 0x7f, '\b':
			if len(t.cur) > 0 {
				t.cur = t.cur[:len(t.cur)-1]
			}
		case '\t':
			t.cur = append(t.cur, []rune("⟨tab⟩")...)
		case 0x03:
			t.cur = append(t.cur, []rune("^C")...)
			t.end(at)
		case 0x04:
			t.cur = append(t.cur, []rune("^D")...)
			t.end(at)
		default:
			if r < 0x20 {
				t.cur = append(t.cur, '^', r+'@')
				continue
			}
			t.cur = append(t.cur, r)
		}
	}
}

// key marks an escape sequence typed: the arrows by name.
func (t *typedText) key(seq string) {
	names := map[string]string{"[A": "⟨up⟩", "[B": "⟨down⟩", "[C": "⟨right⟩", "[D": "⟨left⟩", "OA": "⟨up⟩", "OB": "⟨down⟩",
		"OC": "⟨right⟩", "OD": "⟨left⟩", "[H": "⟨home⟩", "[F": "⟨end⟩", "[3~": "⟨delete⟩"}
	if name, ok := names[seq]; ok {
		t.cur = append(t.cur, []rune(name)...)
	}
}

func (t *typedText) end(at float64) {
	t.done = append(t.done, TypedLine{At: t.at, Text: string(t.cur), Ended: true})
	t.cur, t.begun = nil, false
	_ = at
}

func (t *typedText) lines() []TypedLine {
	out := append([]TypedLine{}, t.done...)
	if len(t.cur) > 0 {
		out = append(out, TypedLine{At: t.at, Text: string(t.cur)})
	}
	return out
}

// DesktopTyped is what a desktop recording's keys typed, in lines: the
// keys pressed made text (Enter ends a line, BackSpace takes a character
// back), others shown as marks (⟨ctrl⟩c); each line at its time in
// milliseconds from the recording's first sync.
func DesktopTyped(keys RecordingKeys) []TypedLine {
	start, _ := strconv.ParseInt(keys.Start, 10, 64)
	var out []TypedLine
	var cur []rune
	at := int64(-1)
	held := map[string]bool{}
	end := func(ended bool) {
		if len(cur) > 0 || ended {
			out = append(out, TypedLine{At: float64(max(at-start, 0)) / 1000, Text: string(cur), Ended: ended})
		}
		cur, at = nil, -1
	}
	for _, k := range keys.Keys {
		sym, err := strconv.ParseUint(k[0], 10, 32)
		if err != nil {
			continue
		}
		name := keysymName(uint32(sym))
		if k[1] != "1" {
			delete(held, name)
			continue
		}
		ts, _ := strconv.ParseInt(k[2], 10, 64)
		if at < 0 {
			at = ts
		}
		switch name {
		case "shift", "ctrl", "alt", "super":
			held[name] = true
			continue
		case "enter":
			end(true)
			continue
		case "backspace":
			if len(cur) > 0 {
				cur = cur[:len(cur)-1]
			}
			continue
		}
		r, printable := keysymRune(uint32(sym))
		mods := ""
		for _, m := range []string{"ctrl", "alt", "super"} {
			if held[m] {
				mods += "⟨" + m + "⟩"
			}
		}
		switch {
		case printable && mods == "":
			cur = append(cur, r)
		case printable:
			cur = append(cur, []rune(mods+string(r))...)
		default:
			cur = append(cur, []rune(mods+"⟨"+name+"⟩")...)
		}
	}
	end(false)
	if len(out) > 0 && !out[len(out)-1].Ended && out[len(out)-1].Text == "" {
		out = out[:len(out)-1]
	}
	return out
}

// keysymRune is the character a keysym types: Latin-1's are their code
// points, Unicode's (0x01000000 + code point) theirs.
func keysymRune(sym uint32) (rune, bool) {
	switch {
	case sym >= 0x20 && sym <= 0x7e, sym >= 0xa0 && sym <= 0xff:
		return rune(sym), true
	case sym >= 0x01000100 && sym <= 0x0110ffff:
		return rune(sym - 0x01000000), true
	}
	return 0, false
}

// keysymName is a key's name for the keys that type nothing.
func keysymName(sym uint32) string {
	names := map[uint32]string{0xff0d: "enter", 0xff8d: "enter", 0xff08: "backspace", 0xff09: "tab", 0xff1b: "esc",
		0xffff: "delete", 0xff51: "left", 0xff52: "up", 0xff53: "right", 0xff54: "down", 0xff50: "home", 0xff57: "end",
		0xff55: "pageup", 0xff56: "pagedown", 0xffe1: "shift", 0xffe2: "shift", 0xffe3: "ctrl", 0xffe4: "ctrl",
		0xffe9: "alt", 0xffea: "alt", 0xfe03: "alt", 0xffeb: "super", 0xffec: "super", 0xffe7: "super", 0xffe8: "super"}
	if n, ok := names[sym]; ok {
		return n
	}
	if sym >= 0xffbe && sym <= 0xffc9 {
		return fmt.Sprintf("f%d", sym-0xffbe+1)
	}
	return fmt.Sprintf("0x%x", sym)
}

// ReadKeys reads a desktop recording's keys from its Guacamole recording,
// as conversion does: for one not converted.
func ReadKeys(r io.Reader) RecordingKeys { return readKeys(r) }
