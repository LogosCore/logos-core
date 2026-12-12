package mcp

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Operation files (docs: Core Infrastructure, operation files): the files a
// team keeps in an operation, in groups (its Distributions page), and the
// distribution strategies by which a channel hands them out (docs:
// contracts/file-distribution). Any key reads them; one that allows writes
// keeps them and sets the strategies (tools_operation_files_write.go). A
// file's bytes go up and down over HTTP as well, as a build's do
// (operation_files_transport.go).

type findFileGroupsArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string `json:"search,omitempty" jsonschema:"Matches a group's name, and its files' names, types, SHA-256s and uploaders."`
	Limit       int    `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page."`
}

type findOperationFilesArgs struct {
	GroupID string `json:"group_id" jsonschema:"Group id (find_file_groups)."`
	Search  string `json:"search,omitempty" jsonschema:"Matches a file's name, type, SHA-256 and uploader."`
	Limit   int    `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor  string `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page."`
}

type getOperationFileArgs struct {
	FileID string `json:"file_id" jsonschema:"File id (find_operation_files, a strategy's files)."`
}

type readOperationFileArgs struct {
	FileID string `json:"file_id" jsonschema:"File id (find_operation_files)."`
	As     string `json:"as,omitempty" jsonschema:"auto (default), text, hex or image."`
	From   int64  `json:"from,omitempty" jsonschema:"text and hex: the byte to start at."`
	Search string `json:"search,omitempty" jsonschema:"text: only the lines holding it. Any case."`
	Length int    `json:"length,omitempty" jsonschema:"hex: bytes to show, max 4096."`
}

type findDistributionChannelsArgs struct {
	Channel string `json:"channel,omitempty" jsonschema:"Only this channel instance, e.g. http-1."`
}

type findDistributionStrategiesArgs struct {
	GroupID    string `json:"group_id" jsonschema:"Group id (find_file_groups)."`
	StrategyID string `json:"strategy_id,omitempty" jsonschema:"Only this strategy (one of a list that was cut)."`
}

var distributionOutcomes = []string{"GRANTED", "REFUSED"}

type findDistributionRecordsArgs struct {
	GroupID  string   `json:"group_id" jsonschema:"Group id (find_file_groups)."`
	Outcome  string   `json:"outcome,omitempty" jsonschema:"GRANTED or REFUSED; omitted: both."`
	FileIDs  []string `json:"file_ids,omitempty" jsonschema:"Only these files' records (facets.files)."`
	Channels []string `json:"channels,omitempty" jsonschema:"Only these channel instances (facets.channels)."`
	Search   string   `json:"search,omitempty" jsonschema:"Words each matched, any case, in the outcome, the file's name, the channel, the address, or the details as written (headers.user-agent=curl)."`
	Limit    int      `json:"limit,omitempty" jsonschema:"Page size, max 50."`
	Cursor   string   `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page."`
}

func registerOperationFileTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "find_file_groups",
		Description: "An operation's file groups: where the team keeps its files (tools, payloads, loot, reports), newest first. " +
			"A group of one file shows it.",
	}, readTool, handleFindFileGroups)

	register(s, &mcp.Tool{
		Name:        "find_operation_files",
		Description: "The files kept in one of an operation's file groups, newest first.",
	}, readTool, handleFindOperationFiles)

	register(s, &mcp.Tool{
		Name:        "get_operation_file",
		Description: "One file kept in the operation: its group, and the distribution strategies that hand it out.",
	}, readTool, handleGetOperationFile)

	register(s, &mcp.Tool{
		Name: "read_operation_file",
		Description: "Read a file kept in the operation: its text in windows or by matching lines, its bytes as hex, " +
			"or a picture as an image you can look at.",
	}, readTool, handleReadOperationFile)

	register(s, &mcp.Tool{
		Name:        "find_distribution_channels",
		Description: "The channel instances that distribute files, and the params a strategy gives each of them.",
	}, readTool, handleFindDistributionChannels)

	register(s, &mcp.Tool{
		Name: "find_distribution_strategies",
		Description: "A file group's distribution strategies: which files a channel hands out, how it picks the file of " +
			"each download, for whom, and how many are left.",
	}, readTool, handleFindDistributionStrategies)

	register(s, &mcp.Tool{
		Name: "find_distribution_records",
		Description: "Every fetch of a file group's distributed files that core decided, newest first: who asked, and " +
			"whether it was granted or why it was refused.",
	}, readTool, handleFindDistributionRecords)

	registerOperationFileWriteTools(s)
}

// operationFileView is a kept file as its group lists it and its view shows
// what it is.
type operationFileView struct {
	ID          string `json:"id"`
	OperationID string `json:"operationId"`
	GroupID     string `json:"groupId"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	ContentType string `json:"contentType"`
	UploadedBy  string `json:"uploadedBy"`
	CreatedAt   string `json:"createdAt"`
}

func operationFileViewOf(f *model.OperationFile) operationFileView {
	return operationFileView{ID: f.ID, OperationID: f.OperationID, GroupID: f.GroupID, Name: f.Name, Size: int64(f.Size),
		SHA256: f.Sha256, ContentType: f.ContentType, UploadedBy: actorName(f.UploadedBy), CreatedAt: f.CreatedAt}
}

// keptFileView is operationFileViewOf for the file's record as the service
// keeps it.
func keptFileView(f *models.OperationFile) operationFileView {
	return operationFileView{ID: f.FileID.String(), OperationID: f.OperationID.String(), GroupID: f.GroupID.String(), Name: f.Name,
		Size: f.Size, SHA256: f.SHA256, ContentType: f.ContentType, UploadedBy: keptActor(f.UploadedBy), CreatedAt: formatTime(f.CreateAt)}
}

// keptActor is who made a record as a line shows them: their name, their id
// when the record kept none.
func keptActor(a models.ModuleActor) string {
	if a.Name != "" {
		return a.Name
	}
	return a.ID
}

// fileGroupView is a group as the list shows it, with its file when it holds one.
type fileGroupView struct {
	ID          string             `json:"id"`
	OperationID string             `json:"operationId"`
	Name        string             `json:"name"`
	Files       int                `json:"files"`
	Size        int64              `json:"size"`
	SoleFile    *operationFileView `json:"soleFile,omitempty"`
	CreatedBy   string             `json:"createdBy"`
	CreatedAt   string             `json:"createdAt"`
	UpdatedAt   string             `json:"updatedAt"`
}

func toFileGroupView(g *model.OperationFileGroup) fileGroupView {
	v := fileGroupView{ID: g.ID, OperationID: g.OperationID, Name: g.Name, Files: g.Files, Size: int64(g.Size),
		CreatedBy: actorName(g.CreatedBy), CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}
	if g.SoleFile != nil {
		file := operationFileViewOf(g.SoleFile)
		v.SoleFile = &file
	}
	return v
}

// loadFileGroup is a group for minRole and up, in the key's scope: the
// resolver authorizes the owner against the group's operation, but knows
// nothing of the key's scope list.
func (s *Server) loadFileGroup(ctx context.Context, id string, minRole models.OperationRole) (*model.OperationFileGroup, *uuid.UUID, error) {
	g, err := s.deps.OperationFiles.OperationFileGroup(ctx, id)
	if err != nil {
		return nil, nil, toolError("failed to read the file group", err)
	}
	if g == nil {
		return nil, nil, refuseNotFound("file group not found: %s (find_file_groups lists them)", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, g.OperationID, minRole)
	if err != nil {
		return nil, nil, err
	}
	return g, opID, nil
}

// loadOperationFile is a kept file for minRole and up, in the key's scope.
func (s *Server) loadOperationFile(ctx context.Context, id string, minRole models.OperationRole) (*models.OperationFile, *uuid.UUID, error) {
	fid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, nil, refuse("file_id %q is not a file id: find_operation_files lists a group's", id)
	}
	f, err := s.deps.OperationFileBytes.Get(ctx, fid)
	if err != nil {
		if errors.Is(err, operationfiles.ErrNotFound) {
			return nil, nil, refuseNotFound("file not found: %s", id)
		}
		return nil, nil, fmt.Errorf("failed to read the file: %w", err)
	}
	if f == nil {
		return nil, nil, refuseNotFound("file not found: %s", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, f.OperationID.String(), minRole)
	if err != nil {
		return nil, nil, err
	}
	return f, opID, nil
}

func handleFindFileGroups(ctx context.Context, s *Server, args findFileGroupsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.OperationFiles.OperationFileGroups(ctx, opID.String(), optionalString(args.Search), nil, &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list file groups", err)
	}
	items, cursors := []fileGroupView{}, []string{}
	if conn != nil {
		for _, e := range conn.Edges {
			if e != nil && e.Node != nil {
				items, cursors = append(items, toFileGroupView(e.Node)), append(cursors, e.Cursor)
			}
		}
	}
	notes := []string(nil)
	if len(items) == 0 && (conn == nil || conn.TotalCount == 0) {
		notes = append(notes, "no file group matches; with writes allowed, upload_operation_file keeps a file here")
	}
	var next string
	if conn != nil {
		notes = append(notes, totalNote(conn.TotalCount, len(items))...)
		next = endCursor(conn.PageInfo)
	}
	result, err := newPage(items, next, notes...)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	total := 0
	if conn != nil {
		total = conn.TotalCount
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed file groups (%d shown of %d)", len(items), total),
	}, nil
}

func handleFindOperationFiles(ctx context.Context, s *Server, args findOperationFilesArgs) (toolResult, error) {
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.OperationFiles.OperationFiles(ctx, g.ID, optionalString(args.Search), &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list the group's files", err)
	}
	items, cursors := []operationFileView{}, []string{}
	if conn != nil {
		for _, e := range conn.Edges {
			if e != nil && e.Node != nil {
				items, cursors = append(items, operationFileViewOf(e.Node)), append(cursors, e.Cursor)
			}
		}
	}
	notes := []string(nil)
	if len(items) == 0 && (conn == nil || conn.TotalCount == 0) {
		notes = append(notes, "no file matches in this group")
	}
	var next string
	if conn != nil {
		notes = append(notes, totalNote(conn.TotalCount, len(items))...)
		next = endCursor(conn.PageInfo)
	}
	result, err := newPage(items, next, notes...)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	total := 0
	if conn != nil {
		total = conn.TotalCount
	}
	return toolResult{
		Payload:     result,
		OperationID: opID,
		Summary:     fmt.Sprintf("listed the files of %s (%d shown of %d)", g.Name, len(items), total),
	}, nil
}

func handleGetOperationFile(ctx context.Context, s *Server, args getOperationFileArgs) (toolResult, error) {
	f, opID, err := s.loadOperationFile(ctx, args.FileID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	type strategyRef struct {
		ID      string `json:"id"`
		Channel string `json:"channel"`
		State   string `json:"state"`
	}
	v := struct {
		File       operationFileView `json:"file"`
		Group      *fileGroupView    `json:"group,omitempty"`
		Strategies []strategyRef     `json:"strategies,omitempty"`
		Notes      []string          `json:"notes,omitempty"`
	}{File: keptFileView(f)}
	notes := []string{"read_operation_file reads its bytes as text, hex or an image; GET /api/v1/mcp/operation-files/" + f.FileID.String() + " downloads it whole"}
	// Its group, and which of the group's strategies hold it.
	if g, err := s.deps.OperationFiles.OperationFileGroup(ctx, f.GroupID.String()); err != nil || g == nil {
		notes = append(notes, "its group could not be read: whether a distribution strategy holds it is not shown")
	} else {
		v.Group = ptr(toFileGroupView(g))
		list, err := s.deps.OperationFiles.DistributionStrategies(ctx, g.ID)
		if err != nil {
			notes = append(notes, "the group's distribution strategies could not be read")
			list = nil
		}
		for _, d := range list {
			if d == nil {
				continue
			}
			for _, sf := range d.Files {
				if sf != nil && sf.FileID == f.FileID.String() {
					v.Strategies = append(v.Strategies, strategyRef{ID: d.ID, Channel: d.Channel, State: string(d.State)})
				}
			}
		}
	}
	v.Notes = notes
	return toolResult{
		Payload:     v,
		OperationID: opID,
		Summary:     fmt.Sprintf("read the file %s", f.Name),
	}, nil
}

func handleReadOperationFile(ctx context.Context, s *Server, args readOperationFileArgs) (toolResult, error) {
	f, opID, err := s.loadOperationFile(ctx, args.FileID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	as := strings.ToLower(strings.TrimSpace(args.As))
	if as == "" || as == "auto" {
		if as, err = s.howToRead(ctx, f); err != nil {
			return toolResult{}, err
		}
	}
	var result toolResult
	switch as {
	case "image":
		result, err = s.keptFileImage(ctx, f)
	case "text":
		result, err = s.keptFileText(ctx, f, args)
	case "hex":
		result, err = s.keptFileHex(ctx, f, args)
	default:
		return toolResult{}, refuse("as is auto, text, hex or image, not %q", args.As)
	}
	if err != nil {
		return toolResult{}, err
	}
	result.OperationID = opID
	if result.Summary == "" {
		result.Summary = fmt.Sprintf("read %s as %s", path.Base(f.Name), as)
	}
	return result, nil
}

// howToRead picks how auto reads a file: a picture as an image, text as
// text, anything else as hex.
func (s *Server) howToRead(ctx context.Context, f *models.OperationFile) (string, error) {
	ct := strings.ToLower(f.ContentType)
	switch {
	case isPicture(ct):
		return "image", nil
	case strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml"):
		return "text", nil
	}
	head, err := s.readKept(ctx, f, 0, fileSniff)
	if err != nil {
		return "", err
	}
	if len(head) == 0 || (utf8.Valid(trimPartialRune(head)) && !strings.ContainsRune(string(head), 0)) {
		return "text", nil
	}
	return "hex", nil
}

// readKept reads n bytes of a kept file from off, as far as it goes.
func (s *Server) readKept(ctx context.Context, f *models.OperationFile, off, n int64) ([]byte, error) {
	if off >= f.Size {
		return nil, nil
	}
	body, err := s.deps.OperationFileBytes.Open(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", path.Base(f.Name), err)
	}
	defer func() { _ = body.Close() }()
	// The store's body seeks; one that does not is read up to off.
	if seeker, ok := body.(io.Seeker); ok {
		if _, err := seeker.Seek(off, io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek in %s: %w", path.Base(f.Name), err)
		}
	} else if _, err := io.CopyN(io.Discard, body, off); err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", path.Base(f.Name), err)
	}
	out, err := io.ReadAll(io.LimitReader(body, min(n, f.Size-off)))
	if err != nil && len(out) == 0 {
		return nil, fmt.Errorf("failed to read %s: %w", path.Base(f.Name), err)
	}
	return out, nil
}

// matchingLines scans body for the lines holding q (any case), as a text
// read's search shows them: "line: text", within fileTextWindow bytes. It
// says how many lines matched, the shown ones or not.
func matchingLines(body io.Reader, q string) (kept []string, matched int, err error) {
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	size, line := 0, 0
	for sc.Scan() {
		line++
		text := strings.ToValidUTF8(sc.Text(), "�")
		if !strings.Contains(strings.ToLower(text), q) {
			continue
		}
		matched++
		entry := fmt.Sprintf("%d: %s", line, text)
		if size+len(entry) > fileTextWindow {
			continue
		}
		size += len(entry) + 1
		kept = append(kept, entry)
	}
	return kept, matched, sc.Err()
}

// hexDump is raw, which starts at offset off, as a hex read shows it: the
// offset, the bytes, and the printable ones.
func hexDump(raw []byte, off int64) string {
	var b strings.Builder
	for i := 0; i < len(raw); i += 16 {
		row := raw[i:min(i+16, len(raw))]
		fmt.Fprintf(&b, "%08x  %-47s  %s\n", off+int64(i), spaced(hex.EncodeToString(row)), printable(row))
	}
	return b.String()
}

func (s *Server) keptFileText(ctx context.Context, f *models.OperationFile, args readOperationFileArgs) (toolResult, error) {
	type textView struct {
		File  operationFileView `json:"file"`
		From  int64             `json:"from"`
		To    int64             `json:"to"`
		Text  string            `json:"text"`
		Next  int64             `json:"nextFrom,omitempty"`
		Notes []string          `json:"notes,omitempty"`
	}
	v := textView{File: keptFileView(f)}
	if q := strings.ToLower(strings.TrimSpace(args.Search)); q != "" {
		body, err := s.deps.OperationFileBytes.Open(ctx, f)
		if err != nil {
			return toolResult{}, fmt.Errorf("failed to open %s: %w", path.Base(f.Name), err)
		}
		defer func() { _ = body.Close() }()
		kept, matched, err := matchingLines(io.LimitReader(body, min(f.Size, fileSearchScan)), q)
		if err != nil && len(kept) == 0 {
			return toolResult{}, fmt.Errorf("failed to read %s: %w", path.Base(f.Name), err)
		}
		v.Text, v.To = strings.Join(kept, "\n"), min(f.Size, fileSearchScan)
		switch {
		case matched == 0:
			v.Notes = append(v.Notes, "no line holds search")
		case matched > len(kept):
			v.Notes = append(v.Notes, fmt.Sprintf("%d of %d matching lines shown: narrow search", len(kept), matched))
		}
		if f.Size > fileSearchScan {
			v.Notes = append(v.Notes, fmt.Sprintf("only its first %d MB were searched", fileSearchScan>>20))
		}
		return toolResult{Payload: v}, nil
	}
	from := max(args.From, 0)
	raw, err := s.readKept(ctx, f, from, fileTextWindow)
	if err != nil {
		return toolResult{}, err
	}
	raw = trimPartialRune(raw)
	v.From, v.To, v.Text = from, from+int64(len(raw)), strings.ToValidUTF8(string(raw), "�")
	if v.To < f.Size {
		v.Next = v.To
		v.Notes = append(v.Notes, fmt.Sprintf("bytes %d to %d of %d shown: from %d reads on, search finds lines", v.From, v.To, f.Size, v.To))
	}
	return toolResult{Payload: v}, nil
}

func (s *Server) keptFileHex(ctx context.Context, f *models.OperationFile, args readOperationFileArgs) (toolResult, error) {
	n := args.Length
	if n <= 0 {
		n = fileHexWindow
	}
	n = min(n, fileHexMax)
	from := max(args.From, 0)
	raw, err := s.readKept(ctx, f, from, int64(n))
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: struct {
		File  operationFileView `json:"file"`
		Hex   string            `json:"hex"`
		Notes []string          `json:"notes,omitempty"`
	}{keptFileView(f), hexDump(raw, from), nil}}, nil
}

func (s *Server) keptFileImage(ctx context.Context, f *models.OperationFile) (toolResult, error) {
	ct := strings.ToLower(f.ContentType)
	if !isPicture(ct) {
		return toolResult{}, refuse("%s is %s, not a picture: read it as text or hex", path.Base(f.Name), f.ContentType)
	}
	if f.Size > maxInlineImageBytes {
		return toolResult{}, refuse("%s is %d KB, past the %d KB a picture is shown at whole; GET /api/v1/mcp/operation-files/%s downloads it",
			path.Base(f.Name), f.Size/1024, maxInlineImageBytes/1024, f.FileID)
	}
	raw, err := s.readKept(ctx, f, 0, f.Size)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("%s (%s):", path.Base(f.Name), ct)},
			&mcp.ImageContent{Data: raw, MIMEType: ct},
		},
		Summary: "looked at " + path.Base(f.Name),
	}, nil
}

// distributionChannelView is a channel instance that distributes files, with
// the params a strategy gives it.
type distributionChannelView struct {
	Instance   string `json:"instance"`
	ModuleName string `json:"moduleName"`
	// Status is "registered", "deregistered", "dead" or "blocked": only a
	// registered one is told about the strategies naming it and serves them.
	Status  string      `json:"status"`
	Fields  []fieldView `json:"fields,omitempty"`
	Summary []string    `json:"summary,omitempty"`
}

func toDistributionChannelView(c *model.DistributionChannel) distributionChannelView {
	return distributionChannelView{Instance: c.Instance, ModuleName: c.ModuleName, Status: c.Status, Fields: fieldViews(c.Fields), Summary: c.Summary}
}

func handleFindDistributionChannels(ctx context.Context, s *Server, args findDistributionChannelsArgs) (toolResult, error) {
	channels, err := s.deps.OperationFiles.DistributionChannels(ctx)
	if err != nil {
		return toolResult{}, toolError("failed to read the distribution channels", err)
	}
	want := strings.TrimSpace(args.Channel)
	out := []distributionChannelView{}
	for _, c := range channels {
		if c == nil || (want != "" && !strings.EqualFold(c.Instance, want)) {
			continue
		}
		out = append(out, toDistributionChannelView(c))
	}
	if want != "" && len(out) == 0 {
		names := make([]string, 0, len(channels))
		for _, c := range channels {
			if c != nil {
				names = append(names, c.Instance)
			}
		}
		return toolResult{}, refuse("no channel instance %q distributes files; have: %s", want, strings.Join(names, ", "))
	}
	notes := []string(nil)
	if len(out) == 0 {
		notes = append(notes, "no channel instance declared distribution: a channel that does registers with it")
	} else {
		notes = append(notes, "only a registered instance is told about the strategies naming it, and serves their files")
		if want != "" {
			notes = append(notes, "create_distribution_strategy takes channel and params from here; a param left out takes the default the channel declared")
		}
	}
	return toolResult{
		Payload: struct {
			Channels []distributionChannelView `json:"channels"`
			Notes    []string                  `json:"notes,omitempty"`
		}{out, notes},
		Summary: fmt.Sprintf("listed %d distribution channels", len(out)),
	}, nil
}

// strategyFilesShown is how many of a strategy's files its view lists.
const strategyFilesShown = 200

// distributionStrategyFileView is a file a strategy holds, and the downloads
// the strategy granted of it.
type distributionStrategyFileView struct {
	FileID string `json:"fileId"`
	Grants int    `json:"grants"`
	// Name is its name; one not there (deleted, or moved out of the group)
	// has no name and is missing.
	Name    string `json:"name,omitempty"`
	Missing bool   `json:"missing,omitempty"`
}

type distributionRuleView struct {
	Path  string `json:"path"`
	Op    string `json:"op"`
	Value string `json:"value,omitempty"`
}

type distributionStrategyView struct {
	ID          string                         `json:"id"`
	GroupID     string                         `json:"groupId"`
	OperationID string                         `json:"operationId"`
	Files       []distributionStrategyFileView `json:"files"`
	MoreFiles   int                            `json:"moreFiles,omitempty"`
	Rolling     string                         `json:"rolling"`
	PerFile     *int                           `json:"perFile,omitempty"`
	Granted     int                            `json:"granted"`
	Rules       []distributionRuleView         `json:"rules,omitempty"`
	RulesMatch  string                         `json:"rulesMatch,omitempty"`
	Channel     string                         `json:"channel"`
	// ChannelStatus is the instance's as the registry has it: "registered",
	// "deregistered", "dead" or "blocked"; empty when it is gone.
	ChannelStatus      string         `json:"channelStatus,omitempty"`
	Params             map[string]any `json:"params"`
	Problems           []string       `json:"problems,omitempty"`
	AvailableDownloads int            `json:"availableDownloads"`
	Active             bool           `json:"active"`
	ActiveUntil        *string        `json:"activeUntil,omitempty"`
	State              string         `json:"state"`
	// Note says what its state asks for; none when it serves.
	Note      string `json:"note,omitempty"`
	CreatedBy string `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// problemTexts is what keeps a record from being used as it is: each under
// its key where it names one.
func problemTexts(problems []*model.DistributionStrategyProblem) []string {
	out := make([]string, 0, len(problems))
	for _, p := range problems {
		if p == nil {
			continue
		}
		if key := deref(p.Key); key != "" {
			out = append(out, key+": "+p.Message)
		} else {
			out = append(out, p.Message)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func toDistributionStrategyView(d *model.DistributionStrategy) distributionStrategyView {
	v := distributionStrategyView{ID: d.ID, GroupID: d.GroupID, OperationID: d.OperationID, Files: []distributionStrategyFileView{},
		Rolling: string(d.Rolling), PerFile: d.PerFile, Granted: d.Granted, Channel: d.Channel, Params: valuesOf(d.Params),
		AvailableDownloads: d.AvailableDownloads, Active: d.Active, ActiveUntil: d.ActiveUntil, State: string(d.State), Note: strategyNote(d),
		CreatedBy: actorName(d.CreatedBy), CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
	if d.Distributor != nil {
		v.ChannelStatus = d.Distributor.Status
	}
	for _, f := range d.Files {
		if f == nil {
			continue
		}
		fv := distributionStrategyFileView{FileID: f.FileID, Grants: f.Grants, Missing: f.File == nil}
		if f.File != nil {
			fv.Name = f.File.Name
		}
		v.Files = append(v.Files, fv)
	}
	if len(v.Files) > strategyFilesShown {
		v.MoreFiles, v.Files = len(v.Files)-strategyFilesShown, v.Files[:strategyFilesShown]
	}
	for _, r := range d.Rules {
		if r != nil {
			v.Rules = append(v.Rules, distributionRuleView{Path: r.Path, Op: string(r.Op), Value: r.Value})
		}
	}
	if len(v.Rules) > 0 {
		v.RulesMatch = string(d.RulesMatch)
	}
	v.Problems = problemTexts(d.Problems)
	fitStrategyFiles(&v)
	return v
}

// strategyViewRoom is what one strategy's view may take of an answer: the
// budget, less room for the list around it and its notes.
const strategyViewRoom = MaxResponseBytes - 1024

// fitStrategyFiles lists fewer of a strategy's files when its view is over
// strategyViewRoom (names run to 255 bytes, so 200 of them can be), the rest
// counted. Without it a strategy too large alone was cut from its list whole,
// and strategy_id answered no strategy either.
func fitStrategyFiles(v *distributionStrategyView) {
	size := func(n int) int {
		trial := *v
		trial.Files, trial.MoreFiles = v.Files[:n], v.MoreFiles+len(v.Files)-n
		encoded, err := encodeResult(trial)
		if err != nil {
			return 0
		}
		return len(encoded)
	}
	if size(len(v.Files)) <= strategyViewRoom {
		return
	}
	// The most files that fit: none always does, as far as the files go.
	lo, hi := 0, len(v.Files)
	for hi-lo > 1 {
		if mid := (lo + hi) / 2; size(mid) <= strategyViewRoom {
			lo = mid
		} else {
			hi = mid
		}
	}
	v.MoreFiles, v.Files = v.MoreFiles+len(v.Files)-lo, v.Files[:lo]
}

// strategyNote says what a strategy's state asks for; "" when it serves.
func strategyNote(d *model.DistributionStrategy) string {
	switch {
	case len(d.Problems) > 0:
		return "its problems keep it from being distributed: change what they name"
	case d.State == model.DistributionStrategyStateInactive:
		return "turned off: update_distribution_strategy with active true turns it on"
	case d.State == model.DistributionStrategyStateExpired:
		return "past activeUntil: update_distribution_strategy moves it"
	case d.State == model.DistributionStrategyStateUsedUp:
		return "no downloads left: update_distribution_strategy with available_downloads gives it more"
	case d.Distributor != nil && d.Distributor.Status != models.ModuleStatusRegistered:
		return "the channel instance is " + d.Distributor.Status + ": core tells it nothing until it registers again"
	}
	return ""
}

func handleFindDistributionStrategies(ctx context.Context, s *Server, args findDistributionStrategiesArgs) (toolResult, error) {
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	list, err := s.deps.OperationFiles.DistributionStrategies(ctx, g.ID)
	if err != nil {
		return toolResult{}, toolError("failed to read the distribution strategies", err)
	}
	want := strings.TrimSpace(args.StrategyID)
	items := []distributionStrategyView{}
	for _, d := range list {
		if d == nil || (want != "" && d.ID != want) {
			continue
		}
		items = append(items, toDistributionStrategyView(d))
	}
	if want != "" && len(items) == 0 {
		return toolResult{}, refuseNotFound("no distribution strategy %s in %s (find_distribution_strategies lists the group's)", want, g.Name)
	}
	result, err := newPage(items, "")
	if err != nil {
		return toolResult{}, err
	}
	notes := result.Notes
	if len(list) == 0 {
		notes = append(notes, "no distribution strategy: with writes allowed, create_distribution_strategy gives the group one")
	}
	// A list cut for size is read one at a time.
	if result.Returned < len(items) {
		notes = append(notes, "strategy_id reads one of them")
	}
	result.Notes = notes
	return toolResult{
		Payload:     result,
		OperationID: opID,
		Summary:     fmt.Sprintf("listed %d distribution strategies of %s", result.Returned, g.Name),
	}, nil
}

// distributionRecordView is one fetch core decided, as the group's list and
// its details show it.
type distributionRecordView struct {
	ID            string `json:"id"`
	CreatedAt     string `json:"createdAt"`
	Outcome       string `json:"outcome"`
	FileID        string `json:"fileId,omitempty"`
	FileName      string `json:"fileName,omitempty"`
	StrategyID    string `json:"strategyId"`
	Channel       string `json:"channel"`
	ChannelKind   string `json:"channelKind,omitempty"`
	Reason        string `json:"reason,omitempty"`
	ReasonDetail  string `json:"reasonDetail,omitempty"`
	DownloadsLeft *int   `json:"downloadsLeft,omitempty"`
	Address       string `json:"address,omitempty"`
	// Details is who the file was for, as the channel said, on one line as
	// path=value; what a search matches.
	Details          string `json:"details,omitempty"`
	DetailsTruncated bool   `json:"detailsTruncated,omitempty"`
}

// recordDetailsShown is how much of a record's details its row shows.
const recordDetailsShown = 2048

func toDistributionRecordView(r *model.DistributionRecord) distributionRecordView {
	v := distributionRecordView{ID: r.ID, CreatedAt: r.CreatedAt, Outcome: string(r.Outcome), FileName: r.FileName, StrategyID: r.StrategyID,
		Channel: r.Channel, ChannelKind: r.ChannelKind, Address: r.Address}
	if r.FileID != nil {
		v.FileID = *r.FileID
	}
	if r.Reason != nil {
		v.Reason = string(*r.Reason)
	}
	if r.ReasonDetail != nil {
		v.ReasonDetail = *r.ReasonDetail
	}
	if r.DownloadsLeft != nil {
		v.DownloadsLeft = ptr(*r.DownloadsLeft)
	}
	if details := models.AttrPairsText(valuesOf(r.Details)); details != "" {
		if v.Details, v.DetailsTruncated = cutDetails(details); v.DetailsTruncated {
			v.Details += "…"
		}
	}
	return v
}

// cutDetails is a record's details within recordDetailsShown bytes, cut at a
// pair's end; true when it cut.
func cutDetails(details string) (string, bool) {
	if len(details) <= recordDetailsShown {
		return details, false
	}
	cut := strings.LastIndex(details[:recordDetailsShown], " ")
	if cut <= 0 {
		cut = recordDetailsShown
	}
	return details[:cut], true
}

// distributionFacetsView is what a group's records name, for its filters.
type distributionFacetsView struct {
	Files    []distributionFileFacetView    `json:"files"`
	Channels []distributionChannelFacetView `json:"channels"`
	// More says facets were left out of each list.
	MoreFiles    int `json:"moreFiles,omitempty"`
	MoreChannels int `json:"moreChannels,omitempty"`
}

type distributionFileFacetView struct {
	FileID   string `json:"fileId"`
	FileName string `json:"fileName"`
	Records  int    `json:"records"`
}

type distributionChannelFacetView struct {
	Channel     string `json:"channel"`
	ChannelKind string `json:"channelKind,omitempty"`
	Records     int    `json:"records"`
}

// facetsShown is how many of each facet list the first page shows.
const facetsShown = 30

func handleFindDistributionRecords(ctx context.Context, s *Server, args findDistributionRecordsArgs) (toolResult, error) {
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	var outcome *model.DistributionOutcome
	if o := strings.ToUpper(strings.TrimSpace(args.Outcome)); o != "" {
		if !containsFold(distributionOutcomes, o) {
			return toolResult{}, refuse("%q is not an outcome; one of: %s", args.Outcome, strings.Join(distributionOutcomes, ", "))
		}
		outcome = ptr(model.DistributionOutcome(o))
	}
	if err := checkUUIDs(args.FileIDs, "file_ids"); err != nil {
		return toolResult{}, err
	}
	limit := clampPageSize(args.Limit)
	conn, err := s.deps.OperationFiles.DistributionRecords(ctx, g.ID, outcome, listFilter(args.FileIDs), listFilter(args.Channels),
		optionalString(args.Search), &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list the distribution records", err)
	}
	items, cursors := []distributionRecordView{}, []string{}
	if conn != nil {
		for _, e := range conn.Edges {
			if e != nil && e.Node != nil {
				items, cursors = append(items, toDistributionRecordView(e.Node)), append(cursors, e.Cursor)
			}
		}
	}
	notes := []string(nil)
	if len(items) == 0 && (conn == nil || conn.TotalCount == 0) {
		notes = append(notes, "no distribution record: each fetch of a strategy's file, granted or refused, shows here")
	}
	var next string
	total := 0
	if conn != nil {
		notes = append(notes, totalNote(conn.TotalCount, len(items))...)
		next, total = endCursor(conn.PageInfo), conn.TotalCount
	}
	// The facets, for the filters, on the first page. Read first: they share
	// the answer with the page, which is fitted to the room they leave.
	var facets *distributionFacetsView
	beside := 0
	if args.Cursor == "" {
		if read, err := s.deps.OperationFiles.DistributionRecordFacets(ctx, g.ID); err != nil {
			return toolResult{}, toolError("failed to read the distribution record facets", err)
		} else if read != nil {
			facets = toDistributionFacetsView(read)
			if encoded, err := encodeResult(facets); err == nil {
				beside = len(encoded) + len(`,"facets":`)
			}
		}
	}
	result, err := fitBeside(items, next, notes, beside)
	if err != nil {
		return toolResult{}, err
	}
	result.NextCursor = cursorAfter(cursors, result.Returned, result.NextCursor)
	payload := struct {
		page[distributionRecordView]
		Facets *distributionFacetsView `json:"facets,omitempty"`
	}{page: result, Facets: facets}
	return toolResult{
		Payload:     payload,
		OperationID: opID,
		Summary:     fmt.Sprintf("listed the distribution records of %s (%d shown of %d)", g.Name, len(items), total),
	}, nil
}

// fitBeside is newPage for a page that shares the answer with beside bytes of
// something else (a records page's facets): the rows that fit in the room
// left, cut as fit cuts them and said as it says it. newPage alone fitted the
// page to the whole budget, and what went beside it took the answer over.
func fitBeside[T any](items []T, next string, notes []string, beside int) (page[T], error) {
	p, err := newPage(items, next, notes...)
	if err != nil || beside <= 0 {
		return p, err
	}
	fits := func(q page[T]) bool {
		encoded, err := encodeResult(q)
		return err == nil && len(encoded)+beside <= MaxResponseBytes
	}
	if fits(p) {
		return p, nil
	}
	cut := func(n int) page[T] {
		return page[T]{Items: items[:n], Returned: n, NextCursor: next, Notes: append(append([]string{}, notes...), fmt.Sprintf(
			"Truncated to fit the response budget: %d of %d results shown. Narrow the filter or page with the cursor.", n, len(items)))}
	}
	lo, hi := 0, p.Returned // lo fits (no row does), hi does not
	for hi-lo > 1 {
		if mid := (lo + hi) / 2; fits(cut(mid)) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return cut(lo), nil
}

func toDistributionFacetsView(f *model.DistributionRecordFacets) *distributionFacetsView {
	v := &distributionFacetsView{Files: []distributionFileFacetView{}, Channels: []distributionChannelFacetView{}}
	for _, file := range f.Files {
		if file != nil {
			v.Files = append(v.Files, distributionFileFacetView{FileID: file.FileID, FileName: file.FileName, Records: file.Records})
		}
	}
	for _, c := range f.Channels {
		if c != nil {
			v.Channels = append(v.Channels, distributionChannelFacetView{Channel: c.Channel, ChannelKind: c.ChannelKind, Records: c.Records})
		}
	}
	if len(v.Files) > facetsShown {
		v.MoreFiles, v.Files = len(v.Files)-facetsShown, v.Files[:facetsShown]
	}
	if len(v.Channels) > facetsShown {
		v.MoreChannels, v.Channels = len(v.Channels)-facetsShown, v.Channels[:facetsShown]
	}
	return v
}

// checkUUIDs refuses an id in a list that is none, naming it.
func checkUUIDs(ids []string, field string) error {
	for _, id := range ids {
		if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
			return refuse("%s: %q is not an id", field, id)
		}
	}
	return nil
}
