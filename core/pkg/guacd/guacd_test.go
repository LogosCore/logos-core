package guacd

import (
	"bufio"
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEncodeParse(t *testing.T) {
	ins := []Instruction{
		{Opcode: "size", Args: []string{"1024", "768", "96"}},
		{Opcode: "clipboard", Args: []string{"héllo, wörld; 🦅"}}, // lengths in characters
		{Opcode: "audio"},
		{Opcode: "", Args: []string{"ping", "1731600000000"}},
	}
	if got := ins[0].Encode(); got != "4.size,4.1024,3.768,2.96;" {
		t.Fatalf("encode %q", got)
	}
	if got := ins[1].Encode(); got != "9.clipboard,15.héllo, wörld; 🦅;" {
		t.Fatalf("encode %q", got)
	}
	var text string
	for _, i := range ins {
		text += i.Encode()
	}
	got, err := Parse(text)
	if err != nil || len(got) != len(ins) {
		t.Fatalf("parse %v: %v", got, err)
	}
	for n := range ins {
		if got[n].Opcode != ins[n].Opcode || !slices.Equal(got[n].Args, ins[n].Args) && len(ins[n].Args)+len(got[n].Args) > 0 {
			t.Errorf("%d: %v, want %v", n, got[n], ins[n])
		}
	}
	// What is not whole, or not Guacamole's.
	for text, want := range map[string]error{
		"4.size,4.10":   ErrIncomplete,
		"4.size,4.1024": ErrIncomplete,
		"4.size":        ErrIncomplete,
		"4.size,":       ErrIncomplete,
		"12":            ErrIncomplete,
	} {
		if _, err := Parse(text); !errors.Is(err, want) {
			t.Errorf("%q: %v", text, err)
		}
	}
	for _, text := range []string{"x.size;", "4.size:", "4.sizeX;", "1234567.a;", "-1.a;", "99999999999;"} {
		if _, err := Parse(text); err == nil || errors.Is(err, ErrIncomplete) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestRead(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("4.args,13.VERSION_1_5_0,8.hostname;5.ready,5.$abcd;"))
	a, err := Read(r)
	if err != nil || a.Opcode != "args" || !slices.Equal(a.Args, []string{"VERSION_1_5_0", "hostname"}) {
		t.Fatalf("%v %v", a, err)
	}
	b, err := Read(r)
	if err != nil || b.Opcode != "ready" || b.Args[0] != "$abcd" {
		t.Fatalf("%v %v", b, err)
	}
	if _, err := Read(r); err == nil {
		t.Fatal("read past the end")
	}
}

// A message to the web app ends after a whole instruction: the rest, one
// not all come yet (a character's first bytes too), waits for what comes
// next; bytes that are not Guacamole's are an error.
func TestCutInstructions(t *testing.T) {
	eagle := "🦅" // 4 bytes, one character
	sync := "4.sync,3.100;"
	blob := "4.blob,1.3,2." + eagle + "A;"
	for _, c := range []struct{ in, whole string }{
		{"", ""},
		{sync, sync},
		{sync + blob, sync + blob},
		{sync + "4.blob,1.3,10.AAAAA", sync},
		{sync + "4.bl", sync},
		{sync + "4", sync},
		// A character cut in two is not counted whole.
		{sync + blob[:len(blob)-4], sync},
		{sync + blob[:len(blob)-2], sync},
		// All its characters come, its terminator not yet.
		{sync + blob[:len(blob)-1], sync},
	} {
		whole, rest, err := CutInstructions([]byte(c.in))
		if err != nil || string(whole) != c.whole || string(whole)+string(rest) != c.in {
			t.Errorf("%q: cut %q %q %v", c.in, whole, rest, err)
		}
	}
	for _, bad := range []string{"4.blob,1.3,2.AAX;", "x.sync;", "1234567.a;", "4.sync" + strings.Repeat(",1.a", MaxElements) + ";"} {
		if _, _, err := CutInstructions([]byte(sync + bad)); err == nil {
			t.Errorf("%q: cut", bad)
		}
	}
}

// fakeGuacd is guacd for one session: it asks for args, reads what core
// sends up to connect, and answers ready (or ends with errorAt).
func fakeGuacd(t *testing.T, args []string, errorAt string) (string, <-chan []Instruction) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	got := make(chan []Instruction, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		r := bufio.NewReader(c)
		var seen []Instruction
		sel, _ := Read(r)
		seen = append(seen, sel)
		if errorAt == "select" {
			_, _ = c.Write([]byte(Instruction{Opcode: "error", Args: []string{"No such protocol", "512"}}.Encode()))
			got <- seen
			return
		}
		_, _ = c.Write([]byte(Instruction{Opcode: "args", Args: args}.Encode()))
		for {
			ins, err := Read(r)
			if err != nil {
				got <- seen
				return
			}
			seen = append(seen, ins)
			if ins.Opcode == "connect" {
				break
			}
		}
		if errorAt == "connect" {
			_, _ = c.Write([]byte(Instruction{Opcode: "error", Args: []string{"Aborted. See logs.", "519"}}.Encode()))
			got <- seen
			return
		}
		// Ready, and the session's first instructions with it.
		_, _ = c.Write([]byte(Instruction{Opcode: "ready", Args: []string{"$conn-1"}}.Encode() + "4.sync,1.0;"))
		// What core relays after: echoed back.
		buf := make([]byte, 64)
		n, _ := r.Read(buf)
		_, _ = c.Write(buf[:n])
		got <- seen
	}()
	return l.Addr().String(), got
}

func TestOpen(t *testing.T) {
	addr, got := fakeGuacd(t, []string{"VERSION_1_5_0", "hostname", "port", "username", "password", "color-depth"}, "")
	var dialed net.Addr
	s, err := Open(context.Background(), addr, Config{Protocol: "rdp", Width: 1280, Height: 720, DPI: 96, Name: "alice",
		Params: map[string]string{"hostname": "core", "port": "24005", "username": "admin", "password": "p,a;s.s", "unasked": ""},
		Dialed: func(remote net.Addr) { dialed = remote }})
	if err != nil {
		t.Fatal(err)
	}
	// Where core reached guacd, said before the session opened.
	if dialed == nil || dialed.String() != addr {
		t.Errorf("dialed %v, want %s", dialed, addr)
	}
	defer func() { _ = s.Close() }()
	if s.ID != "$conn-1" || s.Version != "VERSION_1_5_0" {
		t.Fatalf("session %+v", s)
	}
	// What was bought with ready comes first.
	buf := make([]byte, 64)
	n, _ := s.Read(buf)
	if string(buf[:n]) != "4.sync,1.0;" {
		t.Fatalf("first read %q", buf[:n])
	}
	if _, err := s.Write([]byte("5.mouse,1.1,1.2,1.0;")); err != nil {
		t.Fatal(err)
	}
	_ = s.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, _ = s.Read(buf)
	if string(buf[:n]) != "5.mouse,1.1,1.2,1.0;" {
		t.Fatalf("echo %q", buf[:n])
	}
	seen := <-got
	var ops []string
	for _, i := range seen {
		ops = append(ops, i.Opcode)
	}
	// No timezone: the browser's is not said (a desktop's is its setting).
	if strings.Join(ops, " ") != "select size audio video image name connect" {
		t.Fatalf("sent %v", ops)
	}
	if seen[0].Args[0] != "rdp" || !slices.Equal(seen[1].Args, []string{"1280", "720", "96"}) || seen[5].Args[0] != "alice" {
		t.Errorf("select, size, name: %v", seen)
	}
	// connect: the version, then each arg guacd asked for, in its order.
	if !slices.Equal(seen[6].Args, []string{"VERSION_1_5_0", "core", "24005", "admin", "p,a;s.s", ""}) {
		t.Errorf("connect %v", seen[6].Args)
	}
}

func TestOpenRefused(t *testing.T) {
	for _, at := range []string{"select", "connect"} {
		addr, _ := fakeGuacd(t, []string{"VERSION_1_5_0", "hostname"}, at)
		_, err := Open(context.Background(), addr, Config{Protocol: "rdp", Width: 800, Height: 600, DPI: 96})
		var e *Error
		if !errors.As(err, &e) || e.Message == "" || (at == "connect" && e.Status != 519) || (at == "select" && e.Status != 512) {
			t.Errorf("%s: %v", at, err)
		}
	}
	// A param with a value that guacd does not ask for (a patched guacd's,
	// say): refused before connect, never left out unsaid.
	addr, got := fakeGuacd(t, []string{"VERSION_1_5_0", "hostname", "client-name"}, "")
	_, err := Open(context.Background(), addr, Config{Protocol: "rdp", Width: 800, Height: 600, DPI: 96,
		Params: map[string]string{"hostname": "core", "client-name": "", "workstation-name": "WS01", "zz-other": "1"}})
	var e *Error
	if !errors.As(err, &e) || e.Status != StatusUnsupported ||
		!strings.Contains(e.Message, "guacd takes no workstation-name, zz-other for rdp") {
		t.Errorf("unasked: %v", err)
	}
	if seen := <-got; len(seen) != 1 || seen[0].Opcode != "select" {
		t.Errorf("unasked, sent %v", seen)
	}
	// No guacd there.
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr = l.Addr().String()
	_ = l.Close()
	if _, err := Open(context.Background(), addr, Config{Protocol: "vnc"}); !errors.As(err, &e) || e.Status != StatusUpstreamNotFound {
		t.Errorf("no guacd: %v", err)
	}
}

func TestVersionAtLeast(t *testing.T) {
	for v, want := range map[string]bool{"VERSION_1_5_0": true, "VERSION_1_3_0": true, "VERSION_1_1_0": false, "VERSION_2_0_0": true, "": false, "VERSION_x": false} {
		if versionAtLeast(v, 1, 3) != want {
			t.Errorf("%q", v)
		}
	}
}

// guacd that takes nothing once its session opened (stuck): a write to it
// fails within WriteWait, and Close returns within CloseWait, rather than
// wait for it for good.
func TestWriteToStuckGuacd(t *testing.T) {
	writeWait, closeWait := WriteWait, CloseWait
	WriteWait, CloseWait = 200*time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { WriteWait, CloseWait = writeWait, closeWait })
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	stuck := make(chan struct{})
	t.Cleanup(func() { close(stuck) })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		r := bufio.NewReader(c)
		for {
			ins, err := Read(r)
			if err != nil {
				return
			}
			switch ins.Opcode {
			case "select":
				_, _ = c.Write([]byte(Instruction{Opcode: "args", Args: []string{"VERSION_1_5_0", "hostname"}}.Encode()))
			case "connect":
				_, _ = c.Write([]byte(Instruction{Opcode: "ready", Args: []string{"$conn-1"}}.Encode()))
				// Reads nothing more.
				<-stuck
				return
			}
		}
	}()
	s, err := Open(context.Background(), l.Addr().String(), Config{Protocol: "rdp", Width: 800, Height: 600, DPI: 96})
	if err != nil {
		t.Fatal(err)
	}
	failed := make(chan error, 1)
	go func() {
		chunk := []byte(strings.Repeat("5.mouse,1.1,1.2,1.0;", 1<<14))
		for {
			if _, err := s.Write(chunk); err != nil {
				failed <- err
				return
			}
		}
	}()
	select {
	case err := <-failed:
		var ne net.Error
		if !errors.As(err, &ne) || !ne.Timeout() {
			t.Errorf("write: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a write to guacd that takes nothing never failed")
	}
	closed := make(chan struct{})
	go func() {
		_ = s.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close waited for guacd")
	}
}

func BenchmarkInstructionParseEncode(b *testing.B) {
	msg := "5.mouse,3.412,3.289,1.0;3.key,5.65293,1.1;0.,4.ping,5.12345;"
	frame := []byte("4.blob,1.1,6048." + strings.Repeat("A", 6048) + ";4.sync,5.12345;")
	b.ReportAllocs()
	for b.Loop() {
		ins, err := Parse(msg)
		if err != nil {
			b.Fatal(err)
		}
		out := make([]byte, 0, len(msg))
		for _, i := range ins {
			out = i.AppendEncode(out)
		}
		if len(out) == 0 {
			b.Fatal("empty")
		}
		whole, _, err := CutInstructions(frame)
		if err != nil || len(whole) != len(frame) {
			b.Fatal(err)
		}
	}
}
