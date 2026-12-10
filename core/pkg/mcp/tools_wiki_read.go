package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

type searchWikiArgs struct {
	OperationID string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string   `json:"search,omitempty"       jsonschema:"Free-text match against title and body."`
	Tags        []string `json:"tags,omitempty"         jsonschema:"Only pages carrying all of these tags."`
	Status      string   `json:"status,omitempty"       jsonschema:"Only pages with this status (draft, stable, deprecated)."`
	PageType    string   `json:"page_type,omitempty"    jsonschema:"Only pages of this type."`
	Limit       int      `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string   `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type listWikiTreeArgs struct {
	OperationID string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	ParentID    string   `json:"parent_id,omitempty"    jsonschema:"Only this page's subtree."`
	Tags        []string `json:"tags,omitempty"         jsonschema:"Only pages carrying all of these tags."`
	Status      string   `json:"status,omitempty"       jsonschema:"Only pages with this status (draft, stable, deprecated)."`
	PageType    string   `json:"page_type,omitempty"    jsonschema:"Only pages of this type."`
	Depth       int      `json:"depth,omitempty"        jsonschema:"Levels to include below the root or parent_id; default 2, -1 for all."`
	Limit       int      `json:"limit,omitempty"        jsonschema:"Page size, max 250."`
	Cursor      string   `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type getWikiDocumentArgs struct {
	DocumentID string `json:"document_id" jsonschema:"Page id."`
	Outline    bool   `json:"outline,omitempty" jsonschema:"Return headings and section sizes instead of text."`
	Section    string `json:"section,omitempty" jsonschema:"Return only this heading and what nests under it, as the outline names it."`
	Full       bool   `json:"full,omitempty"    jsonschema:"Return the body even when large. Over 40 KB, truncated with an offset to continue from."`
	Offset     int    `json:"offset,omitempty"  jsonschema:"Resume a truncated read at this byte offset from the previous read."`
}

func registerWikiTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "search_wiki",
		Description: "Search wiki pages by title and body. Each hit carries a matching snippet.",
	}, readTool, handleSearchWiki)

	register(s, &mcp.Tool{
		Name:        "list_wiki_tree",
		Description: "The page tree: titles, parents, icons, child counts. parent_id to descend, depth:-1 for all.",
	}, readTool, handleListWikiTree)

	register(s, &mcp.Tool{
		Name:        "list_wiki_templates",
		Description: "Page templates: the operation's own plus shared ones. Check before writing from scratch.",
	}, readTool, handleListWikiTemplates)

	register(s, &mcp.Tool{
		Name: "set_wiki_template",
		Description: "Mark a page as a reusable template, or unmark it. Templates are a team " +
			"convention: propose this rather than deciding alone.",
	}, writeTool, handleSetWikiTemplate)

	register(s, &mcp.Tool{
		Name:        "get_wiki_document",
		Description: "One wiki page as Markdown. Pages over 8 KB return an outline; use section or full:true. See wiki.md.",
	}, readTool, handleGetWikiDocument)

	register(s, &mcp.Tool{
		Name:        "get_checklist_status",
		Description: "Checklist items on a page: keys, prompts, answered state. Use before set_checklist_answer.",
	}, readTool, handleGetChecklistStatus)

	register(s, &mcp.Tool{
		Name: "create_wiki_document",
		Description: "Create a wiki page, from Markdown content or from a template " +
			"(template_id).",
	}, writeTool, handleCreateWikiDocument)

	register(s, &mcp.Tool{
		Name:        "add_wiki_section",
		Description: "Append (or prepend with position:\"start\") a section to one or many pages. See wiki.md.",
	}, writeTool, handleAddWikiSection)

	register(s, &mcp.Tool{
		Name:        "edit_wiki_document",
		Description: "Replace an exact snippet on a page. The tool for almost every edit.",
	}, writeTool, handleEditWikiDocument)

	register(s, &mcp.Tool{
		Name:        "update_wiki_document",
		Description: "Replace a page's whole body, or with no content change only its title, type, status or tags. Read first; anything content omits is deleted.",
	}, writeTool, handleUpdateWikiDocument)

	register(s, &mcp.Tool{
		Name:        "move_wiki_document",
		Description: "Move a page under a different parent with its subtree. Omit parent_id for top level.",
	}, writeTool, handleMoveWikiDocument)

	register(s, &mcp.Tool{
		Name:        "set_checklist_answer",
		Description: "Fill checklist answers by key. Markdown; fenced code blocks for command output.",
	}, writeTool, handleSetChecklistAnswer)

	register(s, &mcp.Tool{
		Name:        "get_block_status",
		Description: "Keyed blocks (notices) on a page: keys, types, variants, content state. Use before set_block_content.",
	}, readTool, handleGetBlockStatus)

	register(s, &mcp.Tool{
		Name:        "set_block_content",
		Description: "Replace the content of a keyed block (e.g. a notice) by its key. Markdown.",
	}, writeTool, handleSetBlockContent)

	register(s, &mcp.Tool{
		Name:        "delete_wiki_document",
		Description: "Trash a page. Refused if it has children (unless with_children:true) or is a template.",
	}, writeTool, handleDeleteWikiDocument)
}

func handleSearchWiki(ctx context.Context, s *Server, args searchWikiArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	limit := clampPageSize(args.Limit)
	conn, err := s.deps.WikiDocs.WikiDocuments(ctx, opID.String(), nil, optionalString(args.Search),
		nil, &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to search wiki: %w", err)
	}

	views, cursors := make([]wikiSearchHitView, 0, len(conn.Edges)), make([]string, 0, len(conn.Edges))
	for _, edge := range conn.Edges {
		if !matchesWikiFilter(edge.Node, args.Tags, args.Status, args.PageType) {
			continue
		}
		cursors = append(cursors, edge.Cursor)
		views = append(views, wikiSearchHitView{
			wikiDocView: toWikiDocView(edge.Node),
			// From the already-loaded search projection, so this costs no
			// extra I/O — see wiki_snippet.go.
			Snippet: buildSnippet(edge.Node.Content, args.Search),
		})
	}

	result, err := connectionPage(views, cursors, endCursor(conn.PageInfo), totalNote(conn.TotalCount, len(views))...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("searched wiki (%d shown of %d)", len(views), conn.TotalCount),
	}, nil
}

func handleListWikiTree(ctx context.Context, s *Server, args listWikiTreeArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	offset, err := decodeTreeCursor(args.Cursor)
	if err != nil {
		return toolResult{}, err
	}
	// JSON cannot tell an omitted depth from 0, so 0 means the default and a
	// negative value means every level.
	depth := args.Depth
	switch {
	case depth == 0:
		depth = treeDefaultDepth
	case depth < 0:
		depth = 0
	}

	allDocs, err := s.wikiSummaries(ctx, opID, false)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to read wiki tree: %w", err)
	}

	// The filter picks rows, not the tree: the walk and the parent_id lookup
	// both see every page, so a match under a page that does not match is
	// still reached (see flattenTree).
	match := func(d *models.WikiDocument) bool {
		return matchesWikiFilter(d, args.Tags, args.Status, args.PageType)
	}

	var root *uuid.UUID
	if args.ParentID != "" {
		id, err := parseUUIDArg(args.ParentID, "parent_id")
		if err != nil {
			return toolResult{}, err
		}
		found := false
		for _, d := range allDocs {
			if d.DocumentID == id {
				found = true
				break
			}
		}
		if !found {
			return toolResult{}, refuse("parent_id %s is not a page in this operation.", args.ParentID)
		}
		root = &id
	}

	rows, beyondDepth := flattenTree(allDocs, root, depth, match)
	result, err := treePage(rows, offset, clampTreePageSize(args.Limit))
	if err != nil {
		return toolResult{}, err
	}
	if beyondDepth > 0 {
		result.Notes = append(result.Notes, fmt.Sprintf(
			"%d page(s) sit deeper than depth %d and are not shown. Pass parent_id to descend, "+
				"or depth:-1 for everything.", beyondDepth, depth))
	}

	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed %d of %d wiki pages", result.Returned, len(rows)),
	}, nil
}

// wikiSummaries lists an operation's active pages without their bodies.
// Through the projection when the repository is wired, through the resolver
// otherwise (tests), and authorization has already happened in the caller.
func (s *Server) wikiSummaries(ctx context.Context, opID uuid.UUID, templatesOnly bool) ([]models.WikiDocument, error) {
	if s.deps.WikiDocRepo != nil {
		return s.deps.WikiDocRepo.FindSummariesByOperationID(ctx, opID, templatesOnly)
	}
	var (
		docs []*models.WikiDocument
		err  error
	)
	if templatesOnly {
		docs, err = s.deps.WikiDocs.WikiTemplates(ctx, opID.String())
	} else {
		docs, err = s.deps.WikiDocs.WikiDocumentTree(ctx, opID.String())
	}
	if err != nil {
		return nil, err
	}
	out := make([]models.WikiDocument, 0, len(docs))
	for _, d := range docs {
		out = append(out, *d)
	}
	return out, nil
}

func handleGetWikiDocument(ctx context.Context, s *Server, args getWikiDocumentArgs) (toolResult, error) {
	doc, err := s.loadWikiDocument(ctx, args.DocumentID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	// Refused rather than answered with an empty body: every option this tool
	// offers (outline, section, full) is a way of slicing prose, and a page
	// that came back blank would read as an empty page rather than as the
	// wrong tool for the job.
	if err := requireProse(doc, "read as Markdown"); err != nil {
		return toolResult{}, err
	}

	markdown := s.documentMarkdown(ctx, doc)

	if args.Outline {
		return outlineResult(doc, markdown), nil
	}
	if args.Section != "" {
		return sectionResult(doc, markdown, args.Section, args.Offset)
	}
	if outlineByDefault(args, markdown) {
		result := outlineResult(doc, markdown)
		result.Payload = withNote(result.Payload.(wikiOutlineView), fmt.Sprintf(
			"Outline returned instead of the body because this page is %d bytes. "+
				"Fetch one part with section:\"<heading>\", or the whole page with full:true.",
			len(markdown)))
		return result, nil
	}

	start := clampBodyOffset(markdown, args.Offset)
	body, truncated, shown := bodyWindow(markdown[start:])
	if truncated {
		body += "\n\n" + continuationSentinel("full:true", start, shown, len(markdown))
	}
	view := wikiDocDetailView{
		wikiDocView: toWikiDocView(doc),
		Content:     body,
		UpdatedAt:   formatTime(doc.UpdateAt),
		Truncated:   truncated,
	}
	if start > 0 {
		view.Notes = append(view.Notes, fmt.Sprintf(
			"Continued from byte %d of %d; this is part of the page.", start, len(markdown)))
	}
	// A big page that reached here has no headings (or full:true was passed),
	// so the section path cannot help; say so only when it could, and not when
	// this is the continuation of an earlier read.
	if !args.Full && args.Offset == 0 && len(markdown) > outlineHintBytes {
		view.Notes = append(view.Notes,
			"This page has no headings, so it cannot be read in sections.")
	}

	return toolResult{
		Payload:     view,
		OperationID: &doc.OperationID,
		Summary:     fmt.Sprintf("read wiki page %s", doc.Title),
	}, nil
}

// bodyWindow is truncateBody measured on the encoded size: the largest prefix
// of body whose JSON encoding fits one read, cut on a line break in the back
// half where there is one, whether it had to cut, and how many bytes of body
// it covers.
//
// truncateBody counts raw bytes, which is the budget only for prose. A page
// of markup or a pasted XML dump, whose < > & encode as six bytes each, came
// back at twice the 60 KB a result is held to and more.
func bodyWindow(body string) (string, bool, int) {
	cut := jsonPrefix(body, maxWikiBodyBytes)
	if cut == len(body) {
		return body, false, len(body)
	}
	window := body[:cut]
	if idx := strings.LastIndexByte(window, '\n'); idx > cut/2 {
		window = window[:idx]
	}
	return window, true, len(window)
}

// outlineNoteReserve is the room an outline leaves for its notes when it is
// fitted to the response budget.
const outlineNoteReserve = 2 * 1024

// outlineHintBytes is where a default read switches from body to outline.
// Set around the point a page stops being something you would read whole.
const outlineHintBytes = 8 * 1024

// outlineByDefault decides whether a plain read is answered with the outline.
//
// A large page with headings is, unless the caller insisted on the body.
// Sending 40 KB and then suggesting the cheaper read afterwards charged the
// agent for the advice; this way the default read of a big page costs a few
// hundred bytes and the agent chooses what to fetch next. A page without
// headings has no sections to offer, so it is sent whole.
func outlineByDefault(args getWikiDocumentArgs, markdown string) bool {
	if args.Full || args.Outline || args.Section != "" || args.Offset > 0 {
		return false
	}
	return len(markdown) > outlineHintBytes && hasHeadings(markdown)
}

// withNote prepends a note so it is the first thing the agent reads.
func withNote(view wikiOutlineView, note string) wikiOutlineView {
	view.Notes = append([]string{note}, view.Notes...)
	return view
}

func outlineResult(doc *models.WikiDocument, markdown string) toolResult {
	view := wikiOutlineView{
		wikiDocView: toWikiDocView(doc),
		UpdatedAt:   formatTime(doc.UpdateAt),
		Bytes:       len(markdown),
		Outline:     buildOutline(markdown),
	}

	// Held to the response budget like a list, with room kept for the notes
	// below and the one outlineByDefault puts in front of them.
	all := len(view.Outline)
	empty := view
	empty.Outline = nil
	if base, err := encodeResult(empty); err == nil {
		if kept := fitOutline(view.Outline, MaxResponseBytes-len(base)-outlineNoteReserve); kept < all {
			view.Outline = view.Outline[:kept]
			view.Notes = append(view.Notes, fmt.Sprintf(
				"Outline cut to its first %d of %d headings to fit the response budget. "+
					"Fetch a section by its heading, or read on with full:true and offset.", kept, all))
		}
	}

	switch {
	case len(view.Outline) == 0:
		// Otherwise an empty outline reads as an empty page, and the agent
		// concludes there is nothing there when the text simply has no
		// headings to hang an outline on.
		view.Notes = append(view.Notes,
			"This page has no headings, so there is nothing to outline and no section to "+
				"fetch. Read it without outline to get the text.")
	default:
		if pre := preambleBytes(markdown); pre > 0 {
			view.Notes = append(view.Notes, fmt.Sprintf(
				"%d bytes sit above the first heading and are in no section.", pre))
		}
		view.Notes = append(view.Notes,
			"Section sizes include nested sections.")
	}

	return toolResult{
		Payload:     view,
		OperationID: &doc.OperationID,
		Summary:     fmt.Sprintf("read the outline of %s", doc.Title),
	}
}

func sectionResult(doc *models.WikiDocument, markdown, heading string, offset int) (toolResult, error) {
	text, matches := sliceSection(markdown, heading)
	if matches == 0 {
		if available := headingList(markdown); available != "" {
			return toolResult{}, refuse(
				"%q has no heading %q. Its headings are: %s.", doc.Title, heading, available)
		}
		return toolResult{}, refuse(
			"%q has no headings at all, so there is no section to fetch. Read it without "+
				"the section argument.", doc.Title)
	}

	start := clampBodyOffset(text, offset)
	body, truncated, shown := bodyWindow(text[start:])
	if truncated {
		body += "\n\n" + continuationSentinel(fmt.Sprintf("section:%q", heading), start, shown, len(text))
	}
	view := wikiDocDetailView{
		wikiDocView: toWikiDocView(doc),
		Content:     body,
		UpdatedAt:   formatTime(doc.UpdateAt),
		Truncated:   truncated,
		Section:     heading,
	}
	// The dangerous misreading of a section fetch is treating it as the page.
	// Saying so on every one is cheap; the mistake deletes a page.
	view.Notes = append(view.Notes,
		"One section, not the whole page: change it with edit_wiki_document, never update_wiki_document.")
	if matches > 1 {
		view.Notes = append(view.Notes, fmt.Sprintf(
			"%d sections share this heading; this is the first.", matches))
	}

	return toolResult{
		Payload:     view,
		OperationID: &doc.OperationID,
		Summary:     fmt.Sprintf("read section %q of %s", heading, doc.Title),
	}, nil
}

// documentMarkdown renders a document's body as Markdown.
//
// It deliberately does NOT return WikiDocument.Content. That field is a
// plain-text search projection written by the sidecar — headings, lists and
// links are flattened and inline marks come out as pseudo-tags like <code>.
// Handing it to an agent as "the Markdown body" was wrong twice over: the
// agent reasons over degraded text, and update_wiki_document asks it to read
// a page and send the whole thing back, so a read-modify-write through these
// tools would have written those pseudo-tags in as literal text and destroyed
// every heading and list on the page.
//
// content_state is the authoritative body, so it is converted back through
// the same sidecar that wrote it. Falls back to the projection only for
// legacy rows that have no CRDT state at all, where degraded text still beats
// nothing.
//
// Rendered text is cached per document against the state's persistence stamp
// (wiki_markdown_cache.go), so repeated reads of one page cost one sidecar
// round trip rather than one per read.
func (s *Server) documentMarkdown(ctx context.Context, doc *models.WikiDocument) string {
	// A drawing has no Markdown body. Rendering its state anyway would walk an
	// empty ProseMirror fragment, spend a sidecar round trip to be told so, and
	// occupy a cache slot with the empty string. Callers that reach a drawing
	// here are read paths (search snippets, excerpts) for which "no text" is
	// the correct answer; the tools that must refuse outright do so through
	// requireProse before getting this far.
	if doc.Kind.IsDrawing() {
		return ""
	}
	if len(doc.ContentState) == 0 || s.deps.Hocuspocus == nil {
		return doc.Content
	}
	if markdown, hit := s.cachedMarkdown(ctx, doc); hit {
		return markdown
	}
	markdown, err := s.deps.Hocuspocus.YjsToMarkdown(ctx, doc.ContentState)
	if err != nil {
		s.deps.Logger.Warn("mcp: failed to render wiki body as markdown, falling back to the search projection",
			zap.String("document_id", doc.DocumentID.String()), zap.Error(err))
		return doc.Content
	}
	s.rememberMarkdown(ctx, doc, markdown)
	return markdown
}
