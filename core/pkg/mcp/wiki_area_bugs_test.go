package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/wiki"
)

// Regression tests for the wiki and attachment tools, one per defect found in
// the night review of 2026-12-10. Each says what went wrong before.

// update_wiki_document changed the title, tags and status first and checked
// the body afterwards, so a body that was then refused (a dead logos:// link,
// a broken credential fence, over the size limit) came back as a failed call
// for a page whose metadata had already changed. The agent, told it failed,
// retried or reported nothing done; the operator saw a renamed page.
func TestUpdateWikiDocument_BodyRefusedBeforeMetadataChanges(t *testing.T) {
	bodies := map[string]string{
		"a resource URI":     "See [the page](logos://guide).",
		"a broken fence":     "```logos-credential\nnot json\n```",
		"a body over 1 MB":   strings.Repeat("x", wiki.MaxMarkdownBytes+1),
		"a chip with no id":  "[machine](logos://machine/)",
		"a credential link":  "[c](logos://credential/" + uuid.NewString() + ")",
		"a chip with bad id": "[m](logos://machine/web01)",
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			w := newWikiWorld(t)
			doc := w.page(w.opA, "Recon", nil)

			_, err := handleUpdateWikiDocument(w.ctx(), w.server, updateWikiDocumentArgs{
				DocumentID: doc.DocumentID.String(), Title: "Renamed", Tags: []string{"x"}, Content: body,
			})
			if err == nil {
				t.Fatal("the body was accepted")
			}
			if len(w.docs.updates) != 0 {
				t.Fatalf("the metadata was written before the body was refused: %+v", w.docs.updates)
			}
			if w.car.total() != 0 {
				t.Fatal("the sidecar was called for a refused body")
			}
		})
	}
}

// update_wiki_document is the only tool that renames a page or sets its page
// type and status, and it took content as required: an agent renaming a page
// sent content:"" (it had no new body to give) and the page's whole body was
// replaced with nothing. An empty body is now no body: the metadata changes
// and the text stays, the way a drawing's always has.
func TestUpdateWikiDocument_EmptyContentLeavesTheBody(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Recon", nil)

	res, err := handleUpdateWikiDocument(w.ctx(), w.server, updateWikiDocumentArgs{
		DocumentID: doc.DocumentID.String(), Title: "Recon (external)", Content: "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := w.car.count("/internal/apply-markdown"); n != 0 {
		t.Fatalf("a rename wrote the body %d time(s)", n)
	}
	if len(w.docs.updates) != 1 || res.Payload.(wikiWriteResultView).Title != "Recon (external)" {
		t.Fatalf("updates %+v, payload %+v", w.docs.updates, res.Payload)
	}

	// Nothing to change is refused, not reported as a rewrite.
	_, err = handleUpdateWikiDocument(w.ctx(), w.server, updateWikiDocumentArgs{DocumentID: doc.DocumentID.String()})
	mustRefuse(t, err, "changes nothing")
}

// A rename through update_wiki_document reported the old title: the result
// was built from the page as read before the update.
func TestUpdateWikiDocument_ResultCarriesTheNewTitle(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Old name", nil)

	res, err := handleUpdateWikiDocument(w.ctx(), w.server, updateWikiDocumentArgs{
		DocumentID: doc.DocumentID.String(), Title: "New name", Content: "# Body",
	})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(wikiWriteResultView)
	if view.Title != "New name" {
		t.Fatalf("result title = %q, want the new one", view.Title)
	}
	if !strings.Contains(res.Summary, "New name") {
		t.Fatalf("summary = %q, want the new title", res.Summary)
	}
}

// delete_wiki_document and move_wiki_document counted the pages below the
// target through the resolver's tree, which outside a GraphQL request
// selects every field and so read the text of every page in the operation
// (FindBodiesByOperationID) to count ids. The repository's summaries carry
// the ancestor paths without the bodies.
func TestCountWikiDescendants_ReadsNoBodies(t *testing.T) {
	w := newWikiWorld(t)
	root := w.page(w.opA, "Hosts", nil)
	child := w.page(w.opA, "web01", root)
	w.page(w.opA, "notes", child)

	res, err := handleDeleteWikiDocument(w.ctx(), w.server, deleteWikiDocumentArgs{
		DocumentID: root.DocumentID.String(), WithChildren: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Payload.(deleteWikiDocumentView).Descendants; got != 2 {
		t.Fatalf("descendants = %d, want 2", got)
	}
	if w.docs.treeCalls != 0 {
		t.Fatalf("the count read the resolver's tree (every page body) %d time(s)", w.docs.treeCalls)
	}

	other := w.page(w.opA, "Other", nil)
	if _, err := handleMoveWikiDocument(w.ctx(), w.server, moveWikiDocumentArgs{
		DocumentID: child.DocumentID.String(), ParentID: other.DocumentID.String(),
	}); err != nil {
		t.Fatal(err)
	}
	if w.docs.treeCalls != 0 {
		t.Fatalf("the move's count read the resolver's tree %d time(s)", w.docs.treeCalls)
	}
}

// list_wiki_tree filtered the pages before building the tree, so a page that
// matched sat under a parent that did not, was neither a root nor reachable
// from one, and vanished: tags:["finding"] on a wiki that keeps findings
// under a "Findings" page listed none of them. parent_id was looked up in the
// filtered list too, so descending into that page was refused as "not a page
// in this operation".
func TestListWikiTree_FilterKeepsPagesUnderUnmatchedParents(t *testing.T) {
	w := newWikiWorld(t)
	folder := w.page(w.opA, "Findings", nil)
	f1 := w.page(w.opA, "SQLi in login", folder)
	f1.Tags = []string{"finding"}
	f2 := w.page(w.opA, "Weak TLS", folder)
	f2.Tags = []string{"finding"}
	w.page(w.opA, "Notes", nil)

	res, err := handleListWikiTree(w.ctx(), w.server, listWikiTreeArgs{
		OperationID: w.opA.String(), Tags: []string{"finding"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Payload.(page[treeRow])
	if got.Returned != 2 {
		t.Fatalf("listed %q, want both findings", titles(got.Items))
	}

	res, err = handleListWikiTree(w.ctx(), w.server, listWikiTreeArgs{
		OperationID: w.opA.String(), Tags: []string{"finding"}, ParentID: folder.DocumentID.String(),
	})
	if err != nil {
		t.Fatalf("descending into an untagged parent was refused: %v", err)
	}
	if got := res.Payload.(page[treeRow]); got.Returned != 2 {
		t.Fatalf("subtree listed %q, want both findings", titles(got.Items))
	}
}

// read_wiki_attachment answered with up to 200 KB of text, more than three
// times the 60 KB a tool result is held to, and JSON escaping grows it
// further: a window of an XML or HTML file, whose < > & each encode as six
// bytes, came back at several hundred kilobytes.
func TestReadWikiAttachment_TextWindowFitsTheResponseBudget(t *testing.T) {
	s, _ := stageServer()
	file := &models.WikiFile{FileID: uuid.New(), Filename: "dump.xml"}
	for name, text := range map[string]string{
		"plain text":         strings.Repeat("process line ж\n", 30000),
		"markup":             strings.Repeat("<a href=\"x&y\">\t</a>\n", 30000),
		"control characters": strings.Repeat("\x01\x02\x1b[0m", 30000),
	} {
		t.Run(name, func(t *testing.T) {
			var whole strings.Builder
			offset := 0
			for range 500 {
				res, err := s.textAttachmentResult(file, text, "text", false, offset)
				if err != nil {
					t.Fatal(err)
				}
				if n := encodedSize(t, res.Payload); n > MaxResponseBytes {
					t.Fatalf("a window at offset %d encodes to %d bytes, over the %d budget", offset, n, MaxResponseBytes)
				}
				raw, _ := json.Marshal(res.Payload)
				var p struct {
					Text       string `json:"text"`
					NextOffset int    `json:"nextOffset"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					t.Fatal(err)
				}
				whole.WriteString(p.Text)
				if p.NextOffset == 0 {
					break
				}
				offset = p.NextOffset
			}
			if whole.String() != text {
				t.Fatalf("paging read %d of %d bytes", whole.Len(), len(text))
			}
		})
	}
}

// The outline of a page is one entry per heading, and nothing bounded it: a
// 1 MB page of short headings returned an outline of several megabytes, and
// asking that page for a section it does not have listed every heading in
// the refusal.
func TestGetWikiDocument_OutlineAndHeadingListFitTheBudget(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Huge", nil)
	var b strings.Builder
	for i := 0; b.Len() < wiki.MaxMarkdownBytes-32; i++ {
		fmt.Fprintf(&b, "## H%d\n", i)
	}
	doc.Content = b.String()

	res, err := handleGetWikiDocument(w.ctx(), w.server, getWikiDocumentArgs{DocumentID: doc.DocumentID.String(), Outline: true})
	if err != nil {
		t.Fatal(err)
	}
	if n := encodedSize(t, res.Payload); n > MaxResponseBytes {
		t.Fatalf("the outline encodes to %d bytes, over the %d budget", n, MaxResponseBytes)
	}
	view := res.Payload.(wikiOutlineView)
	if len(view.Outline) == 0 {
		t.Fatal("the outline came back empty")
	}
	if !strings.Contains(strings.Join(view.Notes, " "), "section") {
		t.Fatalf("a cut outline does not say so: %v", view.Notes)
	}

	_, err = handleGetWikiDocument(w.ctx(), w.server, getWikiDocumentArgs{DocumentID: doc.DocumentID.String(), Section: "nope"})
	if err == nil {
		t.Fatal("a missing section was answered")
	}
	if len(err.Error()) > MaxResponseBytes {
		t.Fatalf("the refusal is %d bytes", len(err.Error()))
	}
}

// get_wiki_document cut a body at 40 KB of raw text, which is a 60 KB answer
// only for prose: a page of markup or a pasted XML dump, whose < > & encode
// as six bytes each, came back at several times the budget. The cut is made
// on the encoded size, and paging still reads the page whole.
func TestGetWikiDocument_BodyWindowFitsTheResponseBudget(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Dump", nil)
	body := strings.Repeat("<td><b>&amp;</b></td>\n", 8000)
	doc.Content = "# Dump\n" + body

	for _, args := range []getWikiDocumentArgs{
		{Full: true},
		{Section: "Dump"},
	} {
		args.DocumentID = doc.DocumentID.String()
		var whole strings.Builder
		for range 200 {
			res, err := handleGetWikiDocument(w.ctx(), w.server, args)
			if err != nil {
				t.Fatal(err)
			}
			if n := encodedSize(t, res.Payload); n > MaxResponseBytes {
				t.Fatalf("%+v: a window encodes to %d bytes, over the %d budget", args, n, MaxResponseBytes)
			}
			view := res.Payload.(wikiDocDetailView)
			text := view.Content
			if !view.Truncated {
				whole.WriteString(text)
				break
			}
			cut := strings.LastIndex(text, "\n\n…[showing bytes")
			whole.WriteString(text[:cut])
			var from, to, total, next int
			if _, err := fmt.Sscanf(text[cut:], "\n\n…[showing bytes %d–%d of %d", &from, &to, &total); err != nil {
				t.Fatalf("no continuation in %q: %v", text[cut:], err)
			}
			next = to
			args.Offset = next
		}
		want := doc.Content
		if args.Section != "" {
			want = strings.TrimRight(want, "\n")
		}
		if whole.String() != want {
			t.Fatalf("%+v: paging read %d of %d bytes", args, whole.Len(), len(want))
		}
	}
}

// Writes to a page in the trash were accepted and reported as done: the text
// changed on a page nobody can open, and the agent told the operator about an
// edit they could not find. move, delete and the attach tools already
// refused; the rest did not look.
func TestWikiWrites_RefuseAPageInTheTrash(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Old notes", nil)
	drawing := w.drawing(w.opA, "Old map")
	now := time.Now()
	doc.DeletedAt = &now
	drawing.DeletedAt = &now
	id, did := doc.DocumentID.String(), drawing.DocumentID.String()
	ctx := w.ctx()

	calls := map[string]func() error{
		"edit_wiki_document": func() error {
			_, err := handleEditWikiDocument(ctx, w.server, editWikiDocumentArgs{DocumentID: id, OldText: "a", NewText: "b"})
			return err
		},
		"update_wiki_document": func() error {
			_, err := handleUpdateWikiDocument(ctx, w.server, updateWikiDocumentArgs{DocumentID: id, Title: "x", Content: "y"})
			return err
		},
		"add_wiki_section": func() error {
			_, err := handleAddWikiSection(ctx, w.server, sectionWriteArgs{DocumentID: id, Content: "more"})
			return err
		},
		"set_checklist_answer": func() error {
			_, err := handleSetChecklistAnswer(ctx, w.server, setChecklistAnswerArgs{DocumentID: id, Key: "k", Answer: "a"})
			return err
		},
		"set_block_content": func() error {
			_, err := handleSetBlockContent(ctx, w.server, setBlockContentArgs{DocumentID: id, Key: "k", Markdown: "a"})
			return err
		},
		// A batch tool: the page's refusal is in its row, not the call's error.
		"set_wiki_tags": func() error {
			res, err := handleSetWikiTags(ctx, w.server, setWikiTagsArgs{DocumentID: id, Tags: []string{"x"}})
			if err != nil {
				return err
			}
			raw, _ := json.Marshal(res.Payload)
			if strings.Contains(string(raw), `"applied":0`) {
				return fmt.Errorf("%s", raw)
			}
			return nil
		},
		"edit_wiki_drawing": func() error {
			_, err := handleEditWikiDrawing(ctx, w.server, editWikiDrawingArgs{DocumentID: did, Elements: []map[string]any{{"type": "rectangle"}}})
			return err
		},
		"draw_wiki_diagram": func() error {
			_, err := handleDrawWikiDiagram(ctx, w.server, drawWikiDiagramArgs{DocumentID: did, Diagram: "flowchart LR\n a --> b"})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()
			mustRefuse(t, err, "trash")
		})
	}
	if w.car.total() != 0 || len(w.docs.updates) != 0 {
		t.Fatalf("a trashed page was written: %d sidecar call(s), %d update(s)", w.car.total(), len(w.docs.updates))
	}
}

// The sidecar client reads a set-block-content reply through a 4 KB window.
// Fifty blocks (the old cap) answered "ok" with their UUID keys come to more
// than that, so a batch at the cap was written in full and then reported as a
// failure ("unexpected EOF"), inviting the agent to write it all again.
func TestSetBlockContent_ABatchAtTheCapReadsItsReply(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Notices", nil)

	var blocks []blockContentEntry
	var results []map[string]string
	for range maxBlocksPerCall {
		key := uuid.NewString()
		blocks = append(blocks, blockContentEntry{Key: key, Markdown: "text"})
		// The longest row the sidecar writes: a keyed checklist item that
		// failed to parse.
		results = append(results, map[string]string{"key": key, "nodeType": "wikiChecklistItem", "status": "parse_error"})
	}
	w.car.reply("/internal/set-block-content", map[string]any{"results": results, "watchers": 12})

	res, err := handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: doc.DocumentID.String(), Blocks: blocks})
	if err != nil {
		t.Fatalf("a batch at the cap (%d) failed to read the sidecar's reply: %v", maxBlocksPerCall, err)
	}
	if got := res.Payload.(blockWriteResultView).Errors; got != maxBlocksPerCall {
		t.Fatalf("errors = %d, want %d", got, maxBlocksPerCall)
	}

	over := append(blocks, blockContentEntry{Key: uuid.NewString(), Markdown: "x"})
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: doc.DocumentID.String(), Blocks: over})
	mustRefuse(t, err, "limit")
}

// get_wiki_drawing's pages were held to 256 KB (full) and to nothing at all
// (outline), against the 60 KB every tool result is meant to fit: an outline
// of two hundred text shapes with a paragraph each came back at hundreds of
// kilobytes.
func TestDrawingPage_FitsTheResponseBudget(t *testing.T) {
	paragraph := strings.Repeat("Domain controller for the finance VLAN. ", 30)
	outline := drawingPage(wikiDocView{}, sceneOf(450, "text", map[string]any{"text": paragraph}), getWikiDrawingArgs{View: "outline"})
	if n := encodedSize(t, outline); n > MaxResponseBytes {
		t.Fatalf("an outline page encodes to %d bytes, over the %d budget", n, MaxResponseBytes)
	}
	if len(outline.Elements) == 0 || outline.NextOffset != len(outline.Elements) {
		t.Fatalf("outline page: %d elements, next %d", len(outline.Elements), outline.NextOffset)
	}

	points := make([]any, 600)
	for i := range points {
		points[i] = []any{float64(i) * 1.37, float64(i) * 2.11}
	}
	full := drawingPage(wikiDocView{}, sceneOf(40, "freedraw", map[string]any{"points": points}), getWikiDrawingArgs{View: "full"})
	if n := encodedSize(t, full); n > MaxResponseBytes {
		t.Fatalf("a full page encodes to %d bytes, over the %d budget", n, MaxResponseBytes)
	}
	if len(full.Full) == 0 || full.NextOffset != len(full.Full) {
		t.Fatalf("full page: %d elements, next %d", len(full.Full), full.NextOffset)
	}
}
