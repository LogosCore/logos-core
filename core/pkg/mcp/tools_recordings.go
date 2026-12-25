package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Recordings (docs: contracts/tunnel-fronts.md, Recordings): every desktop
// and terminal the team opens is recorded. An agent finds them, reads a
// terminal's as text (what its screen showed, what was typed; one still
// recording as far as core kept it), a desktop's keys as what was typed, and
// puts one on a wiki page as evidence. It deletes and cuts nothing.

// Recordings reads the recordings' files (recordings.Service).
type Recordings interface {
	Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error)
	Video(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error)
	Keys(ctx context.Context, id uuid.UUID) (io.ReadCloser, *models.Recording, error)
}

const (
	// maxRecordingRead is the most of a recording's file one read takes.
	maxRecordingRead = 64 << 20
	// recordingTextWindow is how much of a terminal's screen one read shows.
	recordingTextWindow = 16 * 1024
	// recordingTypedBytes is how much of the response budget a page of
	// typed lines takes, as JSON.
	recordingTypedBytes = MaxResponseBytes - 4096
)

type findRecordingsArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	TaskID      string `json:"task_id,omitempty"      jsonschema:"Only one task's (a terminal or desktop task)."`
	SessionID   string `json:"session_id,omitempty"   jsonschema:"Only one session's."`
	Front       string `json:"front,omitempty"        jsonschema:"terminal, rdp, vnc, ssh, telnet or media."`
	Since       string `json:"since,omitempty"        jsonschema:"Only those started at or after this time, RFC 3339."`
	Limit       int    `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page: older recordings."`
}

type readTerminalRecordingArgs struct {
	RecordingID string `json:"recording_id"     jsonschema:"A terminal recording's id (find_recordings)."`
	View        string `json:"view,omitempty"   jsonschema:"screen (default: what the terminal showed) or typed (what was typed, a line each Enter)."`
	From        int    `json:"from,omitempty"   jsonschema:"screen: the character to start at; omitted, its last 16 KB."`
	Search      string `json:"search,omitempty" jsonschema:"Only the lines holding it, any case."`
	Limit       int    `json:"limit,omitempty"  jsonschema:"typed: lines a read shows, max 200 (default 100)."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"typed: nextCursor from the previous read."`
}

type readDesktopKeysArgs struct {
	RecordingID string `json:"recording_id"     jsonschema:"A desktop recording's id (find_recordings)."`
	Search      string `json:"search,omitempty" jsonschema:"Only the lines holding it, any case."`
	Limit       int    `json:"limit,omitempty"  jsonschema:"Lines a read shows, max 200 (default 100)."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"nextCursor from the previous read."`
}

type attachRecordingArgs struct {
	IdempotencyKey
	RecordingID string `json:"recording_id"       jsonschema:"The recording."`
	DocumentID  string `json:"document_id"        jsonschema:"The page."`
	Filename    string `json:"filename,omitempty" jsonschema:"Its name on the page; omitted: one from the session and its number."`
	Place       string `json:"place,omitempty"    jsonschema:"end (default), start or none."`
}

func registerRecordingTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "find_recordings",
		Description: "Recordings of the team's terminals and desktops (and media streams), the latest first: an operation's, a session's or a task's.",
	}, readTool, handleFindRecordings)

	register(s, &mcp.Tool{
		Name: "read_terminal_recording",
		Description: "A terminal session as text: what its screen showed, or what was typed (a line each Enter, with times). " +
			"One still recording reads as far as it came: read it again to follow it.",
	}, readTool, handleReadTerminalRecording)

	register(s, &mcp.Tool{
		Name:        "read_desktop_keys",
		Description: "What was typed in a desktop session (RDP, VNC, SSH, telnet), from its recorded keys: a line each Enter, with times.",
	}, readTool, handleReadDesktopKeys)

	register(s, &mcp.Tool{
		Name: "attach_recording_to_wiki_document",
		Description: "Put a recording on a wiki page as evidence: a terminal's as its text (screen and typed lines), " +
			"a desktop's as its video (25 MB at most).",
	}, writeTool, handleAttachRecording)
}

// recordingView is a recording as a list shows it.
type recordingView struct {
	ID         string `json:"id"`
	TaskID     string `json:"taskId"`
	SessionID  string `json:"sessionId"`
	Number     int    `json:"number"`
	Front      string `json:"front"`
	Who        string `json:"who"`
	State      string `json:"state"`
	StartedAt  string `json:"startedAt"`
	DurationMs int    `json:"durationMs"`
	Size       int    `json:"size"`
	Keys       bool   `json:"keys,omitempty"`
	Video      string `json:"video,omitempty"`
	End        string `json:"end,omitempty"`
	Cleaned    bool   `json:"cleaned,omitempty"`
}

func toRecordingView(r *model.Recording) recordingView {
	who := r.Client
	if who == "" {
		who = r.Username
	}
	v := recordingView{ID: r.ID, TaskID: r.TaskID, SessionID: r.SessionID, Number: r.Number, Front: r.Front, Who: who, State: r.State,
		StartedAt: r.StartedAt, DurationMs: r.DurationMs, Size: r.Size, Keys: r.Keys, Video: deref(r.Video), Cleaned: r.CleanedAt != nil}
	if end := deref(r.End); end != "" {
		v.End = end
		if msg := deref(r.Msg); msg != "" {
			v.End += ": " + msg
		}
	}
	return v
}

func handleFindRecordings(ctx context.Context, s *Server, args findRecordingsArgs) (toolResult, error) {
	limit := clampPageSize(args.Limit)
	var page *model.RecordingPage
	var opID *uuid.UUID
	if args.TaskID != "" {
		t, err := s.loadMinionTask(ctx, args.TaskID)
		if err != nil {
			return toolResult{}, err
		}
		opID = parseOp(t.OperationID)
		if page, err = s.deps.MinionTasks.Recordings(ctx, t.ID, &limit, optionalString(args.Cursor)); err != nil {
			return toolResult{}, toolError("failed to list the task's recordings", err)
		}
	} else {
		op, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
		if err != nil {
			return toolResult{}, err
		}
		opID = &op
		if args.Since != "" {
			if _, err := time.Parse(time.RFC3339Nano, args.Since); err != nil {
				return toolResult{}, refuse("since is not an RFC 3339 time, e.g. 2026-12-09T14:30:00Z")
			}
		}
		page, err = s.deps.MinionTasks.OperationRecordings(ctx, op.String(), nil, optionalString(args.SessionID),
			optionalString(strings.ToLower(strings.TrimSpace(args.Front))), optionalString(args.Since), &limit, optionalString(args.Cursor))
		if err != nil {
			return toolResult{}, toolError("failed to list the recordings", err)
		}
	}
	views := make([]recordingView, 0, len(page.Nodes))
	for _, r := range page.Nodes {
		views = append(views, toRecordingView(r))
	}
	older := ""
	if page.PageInfo != nil && page.PageInfo.HasPreviousPage && page.PageInfo.StartCursor != nil {
		older = *page.PageInfo.StartCursor
	}
	result, err := newPage(views, older)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: result, OperationID: opID, Summary: fmt.Sprintf("listed %d recordings", len(views))}, nil
}

// recordingOpener is one of Recordings' files: its own, its video or its keys.
type recordingOpener func(context.Context, uuid.UUID) (io.ReadCloser, *models.Recording, error)

// openRecording opens a recording's file for an agent that may see its
// operation: its bytes (up to maxRecordingRead) and record.
func (s *Server) openRecording(ctx context.Context, id string, open recordingOpener) ([]byte, *models.Recording, error) {
	body, rec, err := s.openRecordingBody(ctx, id, open)
	if err != nil {
		return nil, rec, err
	}
	raw, err := readRecording(body, maxRecordingRead)
	return raw, rec, err
}

// readRecording reads at most limit bytes of an opened file, and closes it.
func readRecording(body io.ReadCloser, limit int64) ([]byte, error) {
	defer func() { _ = body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(body, limit))
	if err != nil && len(raw) == 0 {
		return nil, fmt.Errorf("failed to read the recording: %w", err)
	}
	return raw, nil
}

// openRecordingBody is openRecording's checks, its file opened and not
// read: for a caller that reads less of it, or none.
func (s *Server) openRecordingBody(ctx context.Context, id string, open recordingOpener) (io.ReadCloser, *models.Recording, error) {
	rid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, nil, refuse("recording_id is not a recording id: find_recordings lists them")
	}
	if s.deps.Recordings == nil {
		return nil, nil, fmt.Errorf("recordings are unavailable")
	}
	body, rec, err := open(ctx, rid)
	if rec == nil {
		return nil, nil, fmt.Errorf("recording not found")
	}
	if _, authErr := s.authorizeOperation(ctx, rec.OperationID, models.OperationRoleViewer); authErr != nil {
		if body != nil {
			_ = body.Close()
		}
		return nil, nil, fmt.Errorf("recording not found")
	}
	switch {
	case errors.Is(err, recordings.ErrCleaned):
		return nil, rec, refuse("a retention cleanup deleted its files: nothing is left to read")
	case errors.Is(err, recordings.ErrNothing):
		return nil, rec, refuse("it did not open: nothing was recorded")
	case err != nil:
		return nil, rec, err
	}
	return body, rec, nil
}

// lineAt is a typed line's time as a date: the recording's start plus its
// seconds.
func lineAt(rec *models.Recording, seconds float64) string {
	return rec.StartedAt.Add(time.Duration(seconds * float64(time.Second))).UTC().Format(time.RFC3339)
}

// typedPage is a page of typed lines, searched, past a cursor (an index).
// A cursor no read gave is refused: a negative one would index before the
// lines' start.
func typedPage(rec *models.Recording, lines []recordings.TypedLine, search, cursor string, limit int) ([]string, string, error) {
	if limit <= 0 {
		limit = 100
	}
	limit = min(limit, 200)
	from := 0
	if cursor != "" {
		n, err := strconv.Atoi(cursor)
		if err != nil || n < 0 {
			return nil, "", refuse("cursor is the nextCursor of a previous read")
		}
		from = n
	}
	q := strings.ToLower(strings.TrimSpace(search))
	var out []string
	// A line is as long as what was typed or pasted: the page stops at the
	// response budget (as JSON), the cursor at the first line not shown, and
	// a first line past it alone is cut.
	size := 0
	i := from
	for ; i < len(lines) && len(out) < limit; i++ {
		l := lines[i]
		if q != "" && !strings.Contains(strings.ToLower(l.Text), q) {
			continue
		}
		text := lineAt(rec, l.At) + "  " + l.Text
		if !l.Ended {
			text += "  (not entered)"
		}
		b, _ := json.Marshal(text)
		if size+len(b) > recordingTypedBytes {
			if len(out) > 0 {
				break
			}
			runes := []rune(text)
			text = string(runes[:min(len(runes), recordingTypedBytes/8)]) + "… (cut: too long for one read)"
			b, _ = json.Marshal(text)
		}
		size += len(b) + 1
		out = append(out, text)
	}
	next := ""
	if i < len(lines) {
		next = strconv.Itoa(i)
	}
	return out, next, nil
}

func recordingHeader(rec *models.Recording) string {
	who := rec.Client
	if who == "" {
		who = rec.Username
	}
	return fmt.Sprintf("%s recording %d of task %s, %s, %s, %s", rec.Front, rec.Number, rec.TaskID, who,
		rec.StartedAt.UTC().Format(time.RFC3339), strings.ToLower(rec.State))
}

func handleReadTerminalRecording(ctx context.Context, s *Server, args readTerminalRecordingArgs) (toolResult, error) {
	raw, rec, err := s.openRecording(ctx, args.RecordingID, s.deps.Recordings.Open)
	if err != nil {
		return toolResult{}, err
	}
	if rec.Front != "terminal" {
		return toolResult{}, refuse("it is a %s recording: read_desktop_keys reads what was typed in a desktop", rec.Front)
	}
	// Read in place: a string of raw would copy up to 64 MB again.
	text, err := recordings.ReadTerminalText(bytes.NewReader(raw))
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to read the recording: %w", err)
	}
	var notes []string
	if rec.State == models.RecordingStateRecording {
		notes = append(notes, "it is still recording: this is as far as it came; read it again to follow it")
	}
	if len(raw) == maxRecordingRead {
		notes = append(notes, fmt.Sprintf("only its first %d MB were read", maxRecordingRead>>20))
	}
	opID := &rec.OperationID
	switch strings.ToLower(strings.TrimSpace(args.View)) {
	case "typed":
		lines, next, err := typedPage(rec, text.Typed, args.Search, args.Cursor, args.Limit)
		if err != nil {
			return toolResult{}, err
		}
		if len(text.Typed) == 0 {
			notes = append(notes, "nothing was typed")
		}
		return toolResult{Payload: struct {
			Recording  string   `json:"recording"`
			Typed      []string `json:"typed"`
			NextCursor string   `json:"nextCursor,omitempty"`
			Notes      []string `json:"notes,omitempty"`
		}{recordingHeader(rec), lines, next, notes}, OperationID: opID, Summary: "read what was typed in a terminal"}, nil
	case "", "screen":
	default:
		return toolResult{}, refuse("view is screen or typed, not %q", args.View)
	}
	if text.FullScreen {
		notes = append(notes, "a full-screen program ran (an editor, top): what it drew reads poorly as text")
	}
	screen := []rune(text.Screen)
	var shown string
	var from, to int
	if q := strings.ToLower(strings.TrimSpace(args.Search)); q != "" {
		var kept []string
		size := 0
		for i, l := range strings.Split(text.Screen, "\n") {
			if strings.Contains(strings.ToLower(l), q) && size+len(l) < recordingTextWindow {
				kept = append(kept, fmt.Sprintf("%d: %s", i+1, l))
				size += len(l) + 8
			}
		}
		shown, to = strings.Join(kept, "\n"), len(screen)
		if len(kept) == 0 {
			notes = append(notes, "no line holds search")
		}
	} else {
		from = len(screen) - recordingTextWindow
		if args.From > 0 {
			from = args.From
		}
		from = max(0, min(from, len(screen)))
		to = min(len(screen), from+recordingTextWindow)
		shown = string(screen[from:to])
		if from > 0 || to < len(screen) {
			notes = append(notes, fmt.Sprintf("characters %d to %d of %d shown: from reads elsewhere, search finds lines", from, to, len(screen)))
		}
	}
	return toolResult{Payload: struct {
		Recording string   `json:"recording"`
		From      int      `json:"from"`
		To        int      `json:"to"`
		Of        int      `json:"of"`
		Screen    string   `json:"screen"`
		Notes     []string `json:"notes,omitempty"`
	}{recordingHeader(rec), from, to, len(screen), shown, notes}, OperationID: opID, Summary: "read a terminal recording"}, nil
}

// desktopKeys reads a desktop recording's keys: its video's, once it is
// one, else from its Guacamole recording.
func (s *Server) desktopKeys(ctx context.Context, id string) (recordings.RecordingKeys, *models.Recording, error) {
	raw, rec, err := s.openRecording(ctx, id, s.deps.Recordings.Keys)
	if err == nil {
		var keys recordings.RecordingKeys
		if jsonErr := json.Unmarshal(raw, &keys); jsonErr != nil {
			return keys, rec, fmt.Errorf("failed to read its keys: %w", jsonErr)
		}
		return keys, rec, nil
	}
	if rec == nil || !errors.Is(err, recordings.ErrNotVideo) {
		return recordings.RecordingKeys{}, rec, err
	}
	raw, rec, err = s.openRecording(ctx, id, s.deps.Recordings.Open)
	if err != nil {
		return recordings.RecordingKeys{}, rec, err
	}
	return recordings.ReadKeys(bytes.NewReader(raw)), rec, nil
}

func handleReadDesktopKeys(ctx context.Context, s *Server, args readDesktopKeysArgs) (toolResult, error) {
	keys, rec, err := s.desktopKeys(ctx, args.RecordingID)
	if err != nil {
		return toolResult{}, err
	}
	if rec.Front == "terminal" || rec.Front == models.RecordingFrontMedia {
		return toolResult{}, refuse("it is a %s recording: read_terminal_recording reads a terminal", rec.Front)
	}
	var notes []string
	if !rec.Keys {
		notes = append(notes, "a view-only desktop: nothing typed was recorded")
	}
	if rec.State == models.RecordingStateRecording {
		notes = append(notes, "it is still recording: this is as far as it came")
	}
	lines, next, err := typedPage(rec, recordings.DesktopTyped(keys), args.Search, args.Cursor, args.Limit)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: struct {
		Recording  string   `json:"recording"`
		Typed      []string `json:"typed"`
		NextCursor string   `json:"nextCursor,omitempty"`
		Notes      []string `json:"notes,omitempty"`
	}{recordingHeader(rec), lines, next, notes}, OperationID: &rec.OperationID, Summary: "read what was typed in a desktop"}, nil
}

func handleAttachRecording(ctx context.Context, s *Server, args attachRecordingArgs) (toolResult, error) {
	rid, err := uuid.Parse(strings.TrimSpace(args.RecordingID))
	if err != nil {
		return toolResult{}, refuse("recording_id is not a recording id: find_recordings lists them")
	}
	// Opened, not read: a desktop's own recording (its Guacamole parts, up
	// to 64 MB read) is not what it attaches as.
	file, rec, err := s.openRecordingBody(ctx, rid.String(), s.deps.Recordings.Open)
	limit := int64(maxRecordingRead)
	if rec != nil && rec.Front != "terminal" {
		if file != nil {
			_ = file.Close()
		}
		// A desktop's evidence is its video, refused past an attachment's
		// size by its recorded size before any of it is read.
		if file, rec, err = s.openRecordingBody(ctx, rid.String(), s.deps.Recordings.Video); errors.Is(err, recordings.ErrNotVideo) {
			return toolResult{}, refuse("its video is not made (%s): a desktop recording attaches as its video", orDash(rec.Video))
		}
		if err == nil && rec.VideoSize > maxAttachmentBytes {
			_ = file.Close()
			return toolResult{}, refuse("its video is %d MB, past the %d MB a page attachment takes", rec.VideoSize>>20, maxAttachmentBytes>>20)
		}
		limit = maxAttachmentBytes + 1
	}
	if err != nil {
		return toolResult{}, err
	}
	if rec.State == models.RecordingStateRecording {
		_ = file.Close()
		return toolResult{}, refuse("it is still recording: it attaches once it ended")
	}
	raw, err := readRecording(file, limit)
	if err != nil {
		return toolResult{}, err
	}
	base := fmt.Sprintf("%s-task-%s-%d", rec.Front, rec.TaskID.String()[:8], rec.Number)
	name := strings.TrimSpace(args.Filename)
	var body []byte
	if rec.Front == "terminal" {
		text, err := recordings.ReadTerminalText(bytes.NewReader(raw))
		if err != nil {
			return toolResult{}, fmt.Errorf("failed to read the recording: %w", err)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s\n\n== Typed ==\n", recordingHeader(rec))
		for _, l := range text.Typed {
			fmt.Fprintf(&b, "%s  %s\n", lineAt(rec, l.At), l.Text)
		}
		fmt.Fprintf(&b, "\n== Screen ==\n%s\n", text.Screen)
		body = []byte(b.String())
		if name == "" {
			name = base + ".txt"
		}
	} else {
		if int64(len(raw)) > maxAttachmentBytes {
			return toolResult{}, refuse("its video is %d MB, past the %d MB a page attachment takes", len(raw)>>20, maxAttachmentBytes>>20)
		}
		body = raw
		if name == "" {
			name = base + ".mp4"
		}
	}
	return attachBytes(ctx, s, attachBytesArgs{DocumentID: args.DocumentID, Filename: name, As: "attachment", Place: args.Place, Raw: body})
}

func orDash(s string) string {
	if s == "" {
		return "not converted"
	}
	return strings.ToLower(s)
}
