package minionstreams

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"testing"
	"testing/iotest"
	"time"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func setupUp(t *testing.T, size int) (*Service, *memTasks, []byte) {
	t.Helper()
	s, tasks, _, _, xfer := setup(t, 0)
	tasks.t.Result = protocol.ResultFileUpload
	tasks.t.Upload = &models.MinionTaskUpload{Name: "big.iso", Xfer: xfer, Stream: true}
	body := make([]byte, size)
	_, _ = rand.Read(body)
	return s, tasks, body
}

// pullAll plays the minion: it asks for each chunk from what it has, as
// they come, and records how far it has the file, as minionsync does. It
// runs beside the uploader, so it says what went wrong rather than fail
// the test itself.
func pullAll(s *Service, tasks *memTasks, want int) ([]byte, error) {
	var got bytes.Buffer
	var sum []byte
	for tries := 0; got.Len() < want; tries++ {
		if tries > 50000 {
			return nil, fmt.Errorf("stuck at %d", got.Len())
		}
		cur := tasks.get()
		c, a, err := s.Pull(context.Background(), &cur, int64(got.Len()), protocol.MaxMinionMessageSize)
		if err != nil {
			return nil, err
		}
		tasks.mu.Lock()
		tasks.t.Upload.Acked = int64(got.Len())
		tasks.mu.Unlock()
		if c == nil {
			if a == nil || !a.Hold {
				return nil, fmt.Errorf("neither a chunk nor hold at %d: %+v", got.Len(), a)
			}
			time.Sleep(time.Millisecond)
			continue
		}
		if c.Off == 0 && (c.Total == nil || int(*c.Total) != want) {
			return nil, fmt.Errorf("the first chunk's total: %v", c.Total)
		}
		got.Write(c.Data)
		if c.SHA256 != nil {
			sum = c.SHA256
		}
	}
	whole := sha256.Sum256(got.Bytes())
	if !bytes.Equal(sum, whole[:]) {
		return nil, fmt.Errorf("the last chunk's sha256 %x, the bytes' %x", sum, whole)
	}
	return got.Bytes(), nil
}

// An uploader's body goes to the minion through the buffer, a window
// ahead at most; the last chunk says the SHA-256 core hashed.
func TestUpstream(t *testing.T) {
	s, tasks, body := setupUp(t, 5*protocol.MaxChunkData+11)
	// The minion, holding with all core had, is woken as bytes come.
	w := &wakes{}
	s.WithWaker(w)
	defer func() {
		if w.count() == 0 {
			t.Error("the minion was never woken for the uploader's bytes")
		}
	}()
	done := make(chan error)
	go func() {
		_, err := s.Write(context.Background(), tasks.t.TaskID, 0, int64(len(body)), bytes.NewReader(body))
		done <- err
	}()
	got, perr := pullAll(s, tasks, len(body))
	if err := <-done; err != nil || perr != nil || !bytes.Equal(got, body) {
		t.Fatalf("write: %v, pull: %v, equal %v", err, perr, bytes.Equal(got, body))
	}
}

// An upload resumed: a part, then the rest from where core is; a part from
// elsewhere is refused with where; the hash goes on across the parts.
func TestUpstreamResume(t *testing.T) {
	s, tasks, body := setupUp(t, 3*protocol.MaxChunkData)
	id := tasks.t.TaskID
	pulled := make(chan []byte)
	go func() {
		got, err := pullAll(s, tasks, len(body))
		if err != nil {
			got = nil
		}
		pulled <- got
	}()

	cut := protocol.MaxChunkData + 7
	if at, err := s.Write(context.Background(), id, 0, int64(len(body)), io.LimitReader(bytes.NewReader(body), int64(cut))); err != nil || at != int64(cut) {
		t.Fatalf("the first part: %d %v", at, err)
	}
	var off *OffsetError
	if _, err := s.Write(context.Background(), id, 5, -1, bytes.NewReader(body[5:])); !errors.As(err, &off) || off.At != int64(cut) {
		t.Fatalf("from elsewhere: %v", err)
	}
	if _, err := s.Write(context.Background(), id, int64(cut), -1, bytes.NewReader(body[cut:])); err != nil {
		t.Fatalf("the rest: %v", err)
	}
	if got := <-pulled; !bytes.Equal(got, body) {
		t.Fatal("not the file")
	}
	// All of it: more is past the size.
	if _, err := s.Write(context.Background(), id, int64(len(body)), -1, bytes.NewReader([]byte("x"))); !errors.Is(err, ErrSize) {
		t.Fatalf("past the end: %v", err)
	}
}

// No size said, none known: refused.
func TestUpstreamNoSize(t *testing.T) {
	s, tasks, _ := setupUp(t, 10)
	if _, err := s.Write(context.Background(), tasks.t.TaskID, 0, -1, bytes.NewReader(nil)); !errors.Is(err, ErrNoSize) {
		t.Fatalf("%v", err)
	}
}

// A part that ends as it should keeps its uploader (the next comes in a
// moment); one cut short lets go of it.
func TestUpstreamPartKeepsUploader(t *testing.T) {
	s, tasks, body := setupUp(t, 2*protocol.MaxChunkData)
	go func() { _, _ = pullAll(s, tasks, len(body)) }()
	if _, err := s.Write(context.Background(), tasks.t.TaskID, 0, int64(len(body)), io.LimitReader(bytes.NewReader(body), 100)); err != nil {
		t.Fatal(err)
	}
	if u := tasks.get().Upload; u.Uploader == "" || u.IdleSince != nil {
		t.Fatalf("after a part: uploader %q, idle since %v", u.Uploader, u.IdleSince)
	}
	// The connection drops: reading the body fails.
	cut := io.MultiReader(bytes.NewReader(body[100:200]), iotest.ErrReader(io.ErrClosedPipe))
	_, _ = s.Write(context.Background(), tasks.t.TaskID, 100, -1, cut)
	if u := tasks.get().Upload; u.Uploader != "" {
		t.Fatalf("cut short: uploader %q still", u.Uploader)
	}
}

// A minion asking for a chunk not come yet, while an uploader sends, gets
// it as it comes rather than a hold; with no uploader, a hold at once.
func TestUpstreamPullWaits(t *testing.T) {
	s, tasks, body := setupUp(t, 2*protocol.MaxChunkData)
	s.cfg.PullWait, s.cfg.PullPoll = 2*time.Second, time.Millisecond
	id := tasks.t.TaskID

	// No uploader: hold, without waiting.
	cur := tasks.get()
	start := time.Now()
	if c, a, _ := s.Pull(context.Background(), &cur, 0, protocol.MaxMinionMessageSize); c != nil || a == nil || !a.Hold ||
		time.Since(start) > time.Second {
		t.Fatalf("no uploader: %+v %+v after %s", c, a, time.Since(start))
	}

	// An uploader that sends a part, then the rest a moment later.
	pr, pw := io.Pipe()
	go func() { _, _ = s.Write(context.Background(), id, 0, int64(len(body)), pr) }()
	_, _ = pw.Write(body[:protocol.MaxChunkData])
	waitFor(t, "the first chunk", func() bool { return tasks.get().Upload.Received == int64(protocol.MaxChunkData) })
	cur = tasks.get()
	c, _, _ := s.Pull(context.Background(), &cur, 0, protocol.MaxMinionMessageSize)
	if c == nil {
		t.Fatal("no first chunk")
	}
	tasks.mu.Lock()
	tasks.t.Upload.Acked = int64(protocol.MaxChunkData)
	tasks.mu.Unlock()
	go func() {
		time.Sleep(200 * time.Millisecond)
		_, _ = pw.Write(body[protocol.MaxChunkData:])
		_ = pw.Close()
	}()
	cur = tasks.get()
	c, a, _ := s.Pull(context.Background(), &cur, int64(protocol.MaxChunkData), protocol.MaxMinionMessageSize)
	if c == nil || c.Off != uint64(protocol.MaxChunkData) || c.SHA256 == nil {
		t.Fatalf("waited for the last chunk: %+v %+v", c, a)
	}
}

// pullRoom plays the minion as pullAll does, each reply leaving room bytes
// for the chunk: it reports how many chunks it took.
func pullRoom(s *Service, tasks *memTasks, want, room int) ([]byte, int, error) {
	var got bytes.Buffer
	var sum []byte
	chunks := 0
	for tries := 0; got.Len() < want; tries++ {
		if tries > 200000 {
			return nil, chunks, fmt.Errorf("stuck at %d", got.Len())
		}
		cur := tasks.get()
		c, a, err := s.Pull(context.Background(), &cur, int64(got.Len()), room)
		if err != nil {
			return nil, chunks, err
		}
		tasks.mu.Lock()
		tasks.t.Upload.Acked = int64(got.Len())
		tasks.mu.Unlock()
		if c == nil {
			if a == nil || !a.Hold {
				return nil, chunks, fmt.Errorf("neither a chunk nor hold at %d: %+v", got.Len(), a)
			}
			time.Sleep(time.Millisecond)
			continue
		}
		if len(c.Data) > room || c.Off != uint64(got.Len()) {
			return nil, chunks, fmt.Errorf("a chunk of %d at %d, room %d", len(c.Data), c.Off, room)
		}
		chunks++
		got.Write(c.Data)
		if c.SHA256 != nil {
			sum = c.SHA256
		}
	}
	whole := sha256.Sum256(got.Bytes())
	if !bytes.Equal(sum, whole[:]) {
		return nil, chunks, fmt.Errorf("the last chunk's sha256 %x, the bytes' %x", sum, whole)
	}
	return got.Bytes(), chunks, nil
}

// A reply with less room than a chunk of the buffer gets the bytes cut to
// it: a connection that carries little, or a reply tunnels share, still
// takes the stream. The uploader's parts may end anywhere.
func TestUpstreamSmallRoom(t *testing.T) {
	for _, room := range []int{300 << 10, 64 << 10, 900} {
		s, tasks, body := setupUp(t, 2*protocol.MaxChunkData+333)
		s.cfg.Window = 64 * protocol.MaxChunkData
		id := tasks.t.TaskID
		done := make(chan error, 1)
		go func() {
			// Three parts, the first ending inside a slot.
			cut1, cut2 := 70_000, protocol.MaxChunkData+90_000
			if _, err := s.Write(context.Background(), id, 0, int64(len(body)), bytes.NewReader(body[:cut1])); err != nil {
				done <- err
				return
			}
			if _, err := s.Write(context.Background(), id, int64(cut1), -1, bytes.NewReader(body[cut1:cut2])); err != nil {
				done <- err
				return
			}
			_, err := s.Write(context.Background(), id, int64(cut2), -1, bytes.NewReader(body[cut2:]))
			done <- err
		}()
		got, n, err := pullRoom(s, tasks, len(body), room)
		if werr := <-done; werr != nil || err != nil || !bytes.Equal(got, body) {
			t.Fatalf("room %d: write %v, pull %v after %d chunks", room, werr, err, n)
		}
	}
}

// A minion asking again from before what core still has (restarted, its
// temporary file shorter) is told core no longer has those bytes, rather
// than an ack to ask again.
func TestUpstreamAskFromGone(t *testing.T) {
	s, tasks, body := setupUp(t, 2*protocol.MaxChunkData)
	go func() {
		_, _ = s.Write(context.Background(), tasks.t.TaskID, 0, int64(len(body)), bytes.NewReader(body))
	}()
	waitFor(t, "both chunks", func() bool { return tasks.get().Upload.Received == int64(len(body)) })
	cur := tasks.get()
	if c, _, _ := s.Pull(context.Background(), &cur, 0, protocol.MaxMinionMessageSize); c == nil {
		t.Fatal("no first chunk")
	}
	tasks.mu.Lock()
	tasks.t.Upload.Acked = int64(protocol.MaxChunkData)
	tasks.mu.Unlock()
	cur.Upload.Acked = 0
	if c, _, _ := s.Pull(context.Background(), &cur, int64(protocol.MaxChunkData), protocol.MaxMinionMessageSize); c == nil {
		t.Fatal("no second chunk")
	}
	cur = tasks.get()
	c, a, err := s.Pull(context.Background(), &cur, 0, protocol.MaxMinionMessageSize)
	var gone *GoneError
	if c != nil || a != nil || !errors.As(err, &gone) || gone.From != 0 {
		t.Fatalf("asked from 0 again: %+v %+v %v", c, a, err)
	}
}
