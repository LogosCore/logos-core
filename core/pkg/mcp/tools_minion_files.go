package mcp

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Files from minions: the files a session's tasks brought core (a
// download_file's, a screenshot's picture, a stream's copy) read as text, as
// their strings, as hex or as an image; copied onto a wiki page; listed by
// kind; and task files an agent hands a minion (upload_file's file param),
// behind commands being allowed.

// MinionFiles are the files minions sent core and the task files kept for
// them (minionfiles.Service).
type MinionFiles interface {
	FileByID(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error)
	// ReadFrom reads a file from off: what has come of it, kept or not.
	ReadFrom(ctx context.Context, fileID uuid.UUID, off int64, follow bool) io.ReadCloser
	// OpenThumb is a screenshot's thumbnail, a JPEG.
	OpenThumb(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, int64, *models.MinionFile, error)
	// PutTaskFileSized keeps a task file of size bytes, known up front: one
	// over the largest kept is refused unread, and the store takes it in one
	// upload rather than through the buffer an unknown size needs.
	PutTaskFileSized(ctx context.Context, operationID, by uuid.UUID, name string, body io.Reader, size int64) (*models.MinionFile, error)
}

const (
	// fileTextWindow is how much of a file one text read shows.
	fileTextWindow = 16 * 1024
	// fileSearchScan is how far into a file a line search reads.
	fileSearchScan = 32 * 1024 * 1024
	// fileHexWindow and fileHexMax: a hex read's bytes, by default and at
	// most.
	fileHexWindow = 512
	fileHexMax    = 4096
	// fileSniff is how much of a file auto reads to tell text from binary.
	fileSniff = 8 * 1024
	// fileStringsBytes is how much of the response budget a page of strings
	// takes, as JSON: the rest is the file's record and the notes.
	fileStringsBytes = MaxResponseBytes - 4096
)

type readMinionFileArgs struct {
	FileID string `json:"file_id" jsonschema:"A minion file's id: a task's files in get_minion_task, or find_minion_files."`
	As     string `json:"as,omitempty" jsonschema:"auto (default), text, strings, hex or image."`
	From   int64  `json:"from,omitempty" jsonschema:"text and hex: the byte to start at."`
	Search string `json:"search,omitempty" jsonschema:"text: only the lines holding it; strings: only the strings holding it. Any case."`
	Length int    `json:"length,omitempty" jsonschema:"hex: bytes to show, max 4096."`
	Full   bool   `json:"full,omitempty" jsonschema:"image: the whole picture (4 MB at most) instead of a 400-pixel thumbnail."`
	// The strings view's own.
	MinLength int    `json:"min_length,omitempty" jsonschema:"strings: the shortest string shown, 2 to 256 (default 4)."`
	Encoding  string `json:"encoding,omitempty" jsonschema:"strings: ascii or utf16le; both by default."`
	Cursor    string `json:"cursor,omitempty" jsonschema:"strings: nextCursor from the previous read."`
}

type findMinionFilesArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Kind        string `json:"kind,omitempty" jsonschema:"screenshot (default: every session's screenshots) or task (files uploaded for tasks)."`
	Limit       int    `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page: older files."`
}

type attachMinionFileArgs struct {
	IdempotencyKey
	FileID     string `json:"file_id"           jsonschema:"The minion file."`
	DocumentID string `json:"document_id"       jsonschema:"The page."`
	Filename   string `json:"filename,omitempty" jsonschema:"Its name on the page; omitted: the file's own."`
	As         string `json:"as,omitempty"       jsonschema:"image (shown on the page; the default for a picture) or attachment."`
	Place      string `json:"place,omitempty"    jsonschema:"end (default), start or none."`
}

type createTaskFileArgs struct {
	IdempotencyKey
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Name        string `json:"name"                   jsonschema:"Its name, with an extension: enum.ps1, notes.txt."`
	Content     string `json:"content,omitempty"      jsonschema:"The text, whole."`
	StageRef
}

func registerMinionFileTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "read_minion_file",
		Description: "Read a file a minion sent core (a download, a screenshot): text in windows or by matching lines, " +
			"a binary's printable strings, hex, or a picture as an image you can look at.",
	}, readTool, handleReadMinionFile)

	register(s, &mcp.Tool{
		Name:        "find_minion_files",
		Description: "An operation's screenshots, or files uploaded for tasks, every session's, newest first.",
	}, readTool, handleFindMinionFiles)

	register(s, &mcp.Tool{
		Name: "attach_minion_file_to_wiki_document",
		Description: "Copy a minion file (a screenshot, a fetched config) onto a wiki page as evidence: " +
			"a picture shown on the page, anything else as an attachment.",
	}, writeTool, handleAttachMinionFile)

	register(s, &mcp.Tool{
		Name: "create_task_file",
		Description: "Keep a text file for a command's file param (upload_file): give its id as that param's value. " +
			"Binary files: POST /api/v1/mcp/minion-files. Needs a key that allows commands.",
	}, commandTool, handleCreateTaskFile)
}

// loadMinionFile reads a file's record for an agent that may see its
// operation.
func (s *Server) loadMinionFile(ctx context.Context, id string) (*models.MinionFile, error) {
	fid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, refuse("file_id is not a file id: get_minion_task lists a task's files")
	}
	if s.deps.MinionFiles == nil {
		return nil, fmt.Errorf("minion files are unavailable")
	}
	f, err := s.deps.MinionFiles.FileByID(ctx, fid)
	if err != nil || f == nil {
		return nil, fmt.Errorf("file not found")
	}
	if _, err := s.authorizeOperation(ctx, f.OperationID, models.OperationRoleViewer); err != nil {
		return nil, fmt.Errorf("file not found")
	}
	return f, nil
}

// minionFileView is a file's record as an agent reads it.
type minionFileView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind,omitempty"`
	SessionID   string `json:"sessionId,omitempty"`
	TaskID      string `json:"taskId,omitempty"`
	Size        int64  `json:"size"`
	Received    int64  `json:"received"`
	State       string `json:"state"`
	ContentType string `json:"contentType,omitempty"`
	Width       int64  `json:"width,omitempty"`
	Height      int64  `json:"height,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

func toMinionFileView(f *models.MinionFile) minionFileView {
	v := minionFileView{ID: f.FileID.String(), Name: f.Name, Kind: f.Kind, Size: f.Total, Received: f.Received, State: f.State,
		ContentType: f.ContentType, Width: f.Width, Height: f.Height, CreatedAt: formatTime(f.CreateAt)}
	if f.SessionID != uuid.Nil {
		v.SessionID = f.SessionID.String()
	}
	if f.TaskID != uuid.Nil {
		v.TaskID = f.TaskID.String()
	}
	return v
}

func handleReadMinionFile(ctx context.Context, s *Server, args readMinionFileArgs) (toolResult, error) {
	f, err := s.loadMinionFile(ctx, args.FileID)
	if err != nil {
		return toolResult{}, err
	}
	as := strings.ToLower(strings.TrimSpace(args.As))
	if as == "" || as == "auto" {
		if as, err = s.sniffFile(ctx, f); err != nil {
			return toolResult{}, err
		}
	}
	var result toolResult
	switch as {
	case "image":
		result, err = s.readFileImage(ctx, f, args.Full)
	case "text":
		result, err = s.readFileText(ctx, f, args)
	case "hex":
		result, err = s.readFileHex(ctx, f, args)
	case "strings":
		result, err = s.readFileStrings(ctx, f, args)
	default:
		return toolResult{}, refuse("as is auto, text, strings, hex or image, not %q", args.As)
	}
	if err != nil {
		return toolResult{}, err
	}
	result.OperationID = &f.OperationID
	if result.Summary == "" {
		result.Summary = fmt.Sprintf("read %s as %s", path.Base(f.Name), as)
	}
	return result, nil
}

// sniffFile picks how auto reads a file: a picture as an image, text as
// text, anything else by its strings.
func (s *Server) sniffFile(ctx context.Context, f *models.MinionFile) (string, error) {
	ct := strings.ToLower(f.ContentType)
	switch {
	case isPicture(ct):
		return "image", nil
	case strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml"):
		return "text", nil
	}
	head, err := s.readRange(ctx, f, 0, fileSniff)
	if err != nil {
		return "", err
	}
	if len(head) == 0 || (utf8.Valid(trimPartialRune(head)) && !strings.ContainsRune(string(head), 0)) {
		return "text", nil
	}
	return "strings", nil
}

func isPicture(contentType string) bool {
	switch contentType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	}
	return false
}

// trimPartialRune drops a rune cut at the end of a window.
func trimPartialRune(b []byte) []byte {
	for i := 0; i < utf8.UTFMax && len(b) > 0; i++ {
		if utf8.Valid(b) {
			return b
		}
		b = b[:len(b)-1]
	}
	return b
}

// readRange is n bytes of the file from off, as far as they have come.
func (s *Server) readRange(ctx context.Context, f *models.MinionFile, off, n int64) ([]byte, error) {
	if off >= f.Received {
		return nil, nil
	}
	n = min(n, f.Received-off)
	body := s.deps.MinionFiles.ReadFrom(ctx, f.FileID, off, false)
	defer func() { _ = body.Close() }()
	out, err := io.ReadAll(io.LimitReader(body, n))
	if err != nil && len(out) == 0 {
		return nil, fmt.Errorf("failed to read %s: %w", path.Base(f.Name), err)
	}
	return out, nil
}

// comingNote says a file has not all come.
func comingNote(f *models.MinionFile) []string {
	if f.State == models.MinionFileComplete {
		return nil
	}
	return []string{fmt.Sprintf("the file is %s: %d of its %d bytes have come", strings.ToLower(f.State), f.Received, f.Total)}
}

func (s *Server) readFileText(ctx context.Context, f *models.MinionFile, args readMinionFileArgs) (toolResult, error) {
	type textView struct {
		File  minionFileView `json:"file"`
		From  int64          `json:"from"`
		To    int64          `json:"to"`
		Text  string         `json:"text"`
		Next  int64          `json:"nextFrom,omitempty"`
		Notes []string       `json:"notes,omitempty"`
	}
	v := textView{File: toMinionFileView(f), Notes: comingNote(f)}
	if q := strings.ToLower(strings.TrimSpace(args.Search)); q != "" {
		body := s.deps.MinionFiles.ReadFrom(ctx, f.FileID, 0, false)
		defer func() { _ = body.Close() }()
		kept, matched, _ := matchingLines(io.LimitReader(body, min(f.Received, fileSearchScan)), q)
		v.Text, v.To = strings.Join(kept, "\n"), min(f.Received, fileSearchScan)
		// 16 KB of lines is up to six times that as JSON (a control
		// character each byte): the last ones go until it fits.
		for len(kept) > 0 {
			if b, err := encodeResult(v); err != nil || len(b) <= MaxResponseBytes-512 {
				break
			}
			kept = kept[:len(kept)*3/4]
			v.Text = strings.Join(kept, "\n")
		}
		switch {
		case matched == 0:
			v.Notes = append(v.Notes, "no line holds search")
		case matched > len(kept):
			v.Notes = append(v.Notes, fmt.Sprintf("%d of %d matching lines shown: narrow search", len(kept), matched))
		}
		if f.Received > fileSearchScan {
			v.Notes = append(v.Notes, fmt.Sprintf("only its first %d MB were searched", fileSearchScan>>20))
		}
		return toolResult{Payload: v}, nil
	}
	from := max(args.From, 0)
	raw, err := s.readRange(ctx, f, from, fileTextWindow)
	if err != nil {
		return toolResult{}, err
	}
	show := func(n int) {
		cut := trimPartialRune(raw[:n])
		v.From, v.To, v.Text = from, from+int64(len(cut)), strings.ToValidUTF8(string(cut), "�")
	}
	show(len(raw))
	// A control character is six bytes as JSON, an invalid byte three: a
	// window of them is cut to the response budget, nextFrom going on.
	over := func() bool {
		b, err := encodeResult(v)
		return err == nil && len(b) > MaxResponseBytes-512
	}
	if over() {
		lo, hi := 0, len(raw)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if show(mid); over() {
				hi = mid - 1
			} else {
				lo = mid
			}
		}
		show(lo)
	}
	if v.To < f.Received {
		v.Next = v.To
		v.Notes = append(v.Notes, fmt.Sprintf("bytes %d to %d of %d shown: from %d reads on, search finds lines", v.From, v.To, f.Total, v.To))
	}
	return toolResult{Payload: v}, nil
}

func (s *Server) readFileHex(ctx context.Context, f *models.MinionFile, args readMinionFileArgs) (toolResult, error) {
	n := args.Length
	if n <= 0 {
		n = fileHexWindow
	}
	n = min(n, fileHexMax)
	from := max(args.From, 0)
	raw, err := s.readRange(ctx, f, from, int64(n))
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: struct {
		File  minionFileView `json:"file"`
		Hex   string         `json:"hex"`
		Notes []string       `json:"notes,omitempty"`
	}{toMinionFileView(f), hexDump(raw, from), comingNote(f)}}, nil
}

// spaced puts a space between each byte of a hex string.
func spaced(h string) string {
	parts := make([]string, 0, len(h)/2)
	for i := 0; i+1 < len(h); i += 2 {
		parts = append(parts, h[i:i+2])
	}
	return strings.Join(parts, " ")
}

func printable(b []byte) string {
	out := make([]byte, len(b))
	for i, c := range b {
		if c < 0x20 || c > 0x7e {
			c = '.'
		}
		out[i] = c
	}
	return string(out)
}

func (s *Server) readFileStrings(ctx context.Context, f *models.MinionFile, args readMinionFileArgs) (toolResult, error) {
	if f.State != models.MinionFileComplete {
		return toolResult{}, refuse("its strings are read once it is kept (it is %s): as text or hex reads what came", strings.ToLower(f.State))
	}
	first := 100
	var after, minLength *int
	if args.Cursor != "" {
		var n int
		if _, err := fmt.Sscan(args.Cursor, &n); err != nil {
			return toolResult{}, refuse("cursor is the nextCursor of a previous read")
		}
		after = &n
	}
	if args.MinLength > 0 {
		minLength = &args.MinLength
	}
	page, err := s.deps.MinionTasks.MinionFileStrings(ctx, f.FileID.String(), after, &first, minLength,
		optionalString(args.Encoding), optionalString(args.Search))
	if err != nil {
		return toolResult{}, toolError("failed to read its strings", err)
	}
	// A string is up to 4096 characters, and a page 100 of them: the page
	// stops at the response budget, and reads on from the first string cut.
	lines := make([]string, 0, len(page.Nodes))
	size, next := 0, ""
	for i, str := range page.Nodes {
		line := fmt.Sprintf("%08x %s", str.Offset, str.Text)
		b, _ := json.Marshal(line)
		if size+len(b)+1 > fileStringsBytes && i > 0 {
			next = strconv.Itoa(str.Offset)
			break
		}
		size += len(b) + 1
		lines = append(lines, line)
	}
	if next == "" && page.PageInfo != nil && page.PageInfo.HasNextPage && page.PageInfo.EndCursor != nil {
		next = *page.PageInfo.EndCursor
	}
	var notes []string
	if next != "" {
		notes = append(notes, "more strings follow: cursor reads on")
	}
	return toolResult{Payload: struct {
		File       minionFileView `json:"file"`
		Strings    []string       `json:"strings"`
		NextCursor string         `json:"nextCursor,omitempty"`
		Notes      []string       `json:"notes,omitempty"`
	}{toMinionFileView(f), lines, next, notes}}, nil
}

func (s *Server) readFileImage(ctx context.Context, f *models.MinionFile, full bool) (toolResult, error) {
	if f.State != models.MinionFileComplete {
		return toolResult{}, refuse("the picture is %s: it is shown once kept", strings.ToLower(f.State))
	}
	caption := fmt.Sprintf("%s (%s", path.Base(f.Name), f.ContentType)
	if f.Width > 0 {
		caption += fmt.Sprintf(", %dx%d", f.Width, f.Height)
	}
	if !full && f.Thumb {
		body, _, _, err := s.deps.MinionFiles.OpenThumb(ctx, f.FileID)
		if err != nil {
			return toolResult{}, fmt.Errorf("failed to read its thumbnail: %w", err)
		}
		defer func() { _ = body.Close() }()
		raw, err := io.ReadAll(io.LimitReader(body, maxInlineImageBytes))
		if err != nil {
			return toolResult{}, fmt.Errorf("failed to read its thumbnail: %w", err)
		}
		return toolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: caption + "; a 400-pixel thumbnail: full reads the whole):"},
				&mcp.ImageContent{Data: raw, MIMEType: "image/jpeg"},
			},
			Summary: "looked at " + path.Base(f.Name),
		}, nil
	}
	if !isPicture(strings.ToLower(f.ContentType)) {
		return toolResult{}, refuse("%s is %s, not a picture: read it as text, strings or hex", path.Base(f.Name), f.ContentType)
	}
	if f.Total > maxInlineImageBytes {
		return toolResult{}, refuse("%s is %d KB, past the %d KB a picture is shown at whole", path.Base(f.Name), f.Total/1024, maxInlineImageBytes/1024)
	}
	raw, err := s.readRange(ctx, f, 0, f.Total)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: caption + "):"},
			&mcp.ImageContent{Data: raw, MIMEType: f.ContentType},
		},
		Summary: "looked at " + path.Base(f.Name),
	}, nil
}

func handleFindMinionFiles(ctx context.Context, s *Server, args findMinionFilesArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	kind := strings.ToLower(strings.TrimSpace(args.Kind))
	switch kind {
	case "":
		kind = models.MinionFileKindScreenshot
	case models.MinionFileKindScreenshot, models.MinionFileKindTask:
	default:
		return toolResult{}, refuse("kind is screenshot or task, not %q: a download's file is its task's (get_minion_task)", args.Kind)
	}
	limit := clampPageSize(args.Limit)
	page, err := s.deps.MinionTasks.MinionFiles(ctx, opID.String(), kind, nil, nil, &limit, optionalString(args.Cursor))
	if err != nil {
		return toolResult{}, toolError("failed to list the files", err)
	}
	views := make([]minionFileView, 0, len(page.Nodes))
	for _, f := range page.Nodes {
		views = append(views, fromFileModel(f))
	}
	older := ""
	if page.PageInfo != nil && page.PageInfo.HasPreviousPage && page.PageInfo.StartCursor != nil {
		older = *page.PageInfo.StartCursor
	}
	result, err := newPage(views, older)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: result, OperationID: &opID, Summary: fmt.Sprintf("listed %d %s files", len(views), kind)}, nil
}

func fromFileModel(f *model.MinionFile) minionFileView {
	v := minionFileView{ID: f.ID, Name: f.Name, Kind: deref(f.Kind), SessionID: deref(f.SessionID), TaskID: deref(f.TaskID),
		Size: int64(f.Size), Received: int64(f.Received), State: f.State, ContentType: deref(f.ContentType), CreatedAt: f.CreatedAt}
	if f.Width != nil {
		v.Width, v.Height = int64(*f.Width), int64(deref0(f.Height))
	}
	return v
}

func deref0(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func handleAttachMinionFile(ctx context.Context, s *Server, args attachMinionFileArgs) (toolResult, error) {
	f, err := s.loadMinionFile(ctx, args.FileID)
	if err != nil {
		return toolResult{}, err
	}
	if f.State != models.MinionFileComplete {
		return toolResult{}, refuse("the file is %s: it attaches once kept", strings.ToLower(f.State))
	}
	if f.Total > maxAttachmentBytes {
		return toolResult{}, refuse("%s is %d MB, past the %d MB a page attachment takes", path.Base(f.Name), f.Total>>20, maxAttachmentBytes>>20)
	}
	name := strings.TrimSpace(args.Filename)
	if name == "" {
		name = baseName(f.Name)
		if path.Ext(name) == "" && isPicture(f.ContentType) {
			name += "." + strings.TrimPrefix(f.ContentType, "image/")
		}
	}
	as := strings.TrimSpace(args.As)
	if as == "" && isPicture(strings.ToLower(f.ContentType)) {
		as = "image"
	}
	raw, err := s.readRange(ctx, f, 0, f.Total)
	if err != nil {
		return toolResult{}, err
	}
	return attachBytes(ctx, s, attachBytesArgs{DocumentID: args.DocumentID, Filename: name, As: as, Place: args.Place, Raw: raw})
}

// baseName is a file's name without its host's path (Windows' or POSIX').
func baseName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// keptTaskFileView is a task file as its maker reads it back.
type keptTaskFileView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Note   string `json:"note"`
}

const taskFileNote = "give id as the file param of the command that sends it (upload_file); kept while a task names it, dropped after a day otherwise"

func handleCreateTaskFile(ctx context.Context, s *Server, args createTaskFileArgs) (toolResult, error) {
	content, err := s.stagedText(ctx, args.Content, args.StageID, "content")
	if err != nil {
		return toolResult{}, err
	}
	if content == "" {
		return toolResult{}, refuse("content is empty: there is nothing to keep")
	}
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	return s.keepTaskFile(ctx, opID, args.Name, strings.NewReader(content), int64(len(content)))
}

// keepTaskFile keeps a task file in the operation, for the agent's owner.
func (s *Server) keepTaskFile(ctx context.Context, opID uuid.UUID, name string, body io.Reader, size int64) (toolResult, error) {
	name = controller.SanitizeUploadFilename(name)
	if name == "" {
		return toolResult{}, refuse("name is required, with an extension: enum.ps1, notes.txt")
	}
	if s.deps.MinionFiles == nil {
		return toolResult{}, fmt.Errorf("minion files are unavailable")
	}
	owner, err := agentOwnerID(ctx)
	if err != nil {
		return toolResult{}, err
	}
	f, err := s.deps.MinionFiles.PutTaskFileSized(ctx, opID, owner, name, body, size)
	if errors.Is(err, minionfiles.ErrTooLarge) {
		// The agent's to fix, not a fault: the app's own upload answers 413.
		return toolResult{}, refuse("%s is too large: past the largest task file core keeps", name)
	}
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to keep %s: %w", name, err)
	}
	return toolResult{
		Payload:     keptTaskFileView{ID: f.FileID.String(), Name: f.Name, Size: f.Total, SHA256: hex.EncodeToString(f.SHA256), Note: taskFileNote},
		OperationID: &opID,
		Summary:     fmt.Sprintf("kept %s for a task", f.Name),
	}, nil
}
