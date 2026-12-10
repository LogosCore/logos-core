package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Behaviour of the wiki and attachment tools through their handlers: who may
// call them, what they refuse, and what they report.

// --- Every write tool in this area is gated as a write ---

// A read-only key must not change anything, and the write gate is applied by
// the dispatcher on the kind a tool was registered with, so a write tool
// registered as a read would be open to every read-only key.
func TestWikiAreaWriteToolsAreRegisteredAsWrites(t *testing.T) {
	s := New(Deps{})
	defer s.Close()
	writes := []string{
		"set_wiki_template", "create_wiki_document", "add_wiki_section", "edit_wiki_document",
		"update_wiki_document", "move_wiki_document", "set_checklist_answer", "set_block_content",
		"delete_wiki_document", "set_wiki_tags", "draw_wiki_diagram", "edit_wiki_drawing",
		"attach_text_to_wiki_document", "attach_file_to_wiki_document",
	}
	reads := []string{
		"search_wiki", "list_wiki_tree", "list_wiki_templates", "get_wiki_document",
		"get_checklist_status", "get_block_status", "list_wiki_tags", "list_wiki_page_types",
		"get_wiki_drawing", "list_wiki_attachments", "read_wiki_attachment",
	}
	kind := map[string]bool{}
	for _, d := range s.tools {
		kind[d.Name] = d.Write
	}
	for _, name := range writes {
		if w, ok := kind[name]; !ok || !w {
			t.Errorf("%s is not registered as a write tool (registered: %v)", name, ok)
		}
	}
	for _, name := range reads {
		if w, ok := kind[name]; !ok || w {
			t.Errorf("%s is not registered as a read tool (registered: %v)", name, ok)
		}
	}
}

// --- Role and scope refusals, across the record-by-id tools ---

func TestWikiTools_RefuseWithoutTheRoleOrScope(t *testing.T) {
	w := newWikiWorld(t)
	viewerPage := w.page(w.opB, "Viewer page", nil)
	foreign := w.page(w.opC, "Not ours", nil)
	scopedAway := w.page(w.opA, "Out of scope", nil)
	ctx := w.ctx()

	writes := map[string]func(id string) error{
		"set_block_content": func(id string) error {
			_, err := handleSetBlockContent(ctx, w.server, setBlockContentArgs{DocumentID: id, Key: "k", Markdown: "x"})
			return err
		},
		"set_checklist_answer": func(id string) error {
			_, err := handleSetChecklistAnswer(ctx, w.server, setChecklistAnswerArgs{DocumentID: id, Key: "k", Answer: "x"})
			return err
		},
		"delete_wiki_document": func(id string) error {
			_, err := handleDeleteWikiDocument(ctx, w.server, deleteWikiDocumentArgs{DocumentID: id})
			return err
		},
		"edit_wiki_document": func(id string) error {
			_, err := handleEditWikiDocument(ctx, w.server, editWikiDocumentArgs{DocumentID: id, OldText: "a", NewText: "b"})
			return err
		},
		"update_wiki_document": func(id string) error {
			_, err := handleUpdateWikiDocument(ctx, w.server, updateWikiDocumentArgs{DocumentID: id, Content: "x"})
			return err
		},
		"add_wiki_section": func(id string) error {
			_, err := handleAddWikiSection(ctx, w.server, sectionWriteArgs{DocumentID: id, Content: "x"})
			return err
		},
		"attach_text_to_wiki_document": func(id string) error {
			_, err := handleAttachTextToWikiDocument(ctx, w.server, attachTextArgs{DocumentID: id, Filename: "a.txt", Content: "x"})
			return err
		},
	}
	reads := map[string]func(id string) error{
		"get_block_status": func(id string) error {
			_, err := handleGetBlockStatus(ctx, w.server, getBlockStatusArgs{DocumentID: id})
			return err
		},
		"get_checklist_status": func(id string) error {
			_, err := handleGetChecklistStatus(ctx, w.server, getChecklistStatusArgs{DocumentID: id})
			return err
		},
		"get_wiki_document": func(id string) error {
			_, err := handleGetWikiDocument(ctx, w.server, getWikiDocumentArgs{DocumentID: id})
			return err
		},
		"list_wiki_attachments": func(id string) error {
			_, err := handleListWikiAttachments(ctx, w.server, listWikiAttachmentsArgs{DocumentID: id})
			return err
		},
	}
	w.server.deps.Files = &wikiIngest{}

	for name, call := range writes {
		t.Run(name+" needs operator", func(t *testing.T) {
			mustRefuse(t, call(viewerPage.DocumentID.String()), "requires 'operator'")
		})
		t.Run(name+" needs membership", func(t *testing.T) {
			mustRefuse(t, call(foreign.DocumentID.String()), "not a member")
		})
		t.Run(name+" on an unknown page", func(t *testing.T) {
			mustRefuse(t, call(uuid.NewString()), "not found")
		})
	}
	for name, call := range reads {
		t.Run(name+" needs membership", func(t *testing.T) {
			mustRefuse(t, call(foreign.DocumentID.String()), "not a member")
		})
	}

	// The key's scope list narrows further than the owner's membership.
	scoped := w.ctxScoped(w.opB)
	_, err := handleGetWikiDocument(scoped, w.server, getWikiDocumentArgs{DocumentID: scopedAway.DocumentID.String()})
	mustRefuse(t, err, "not scoped")

	// And its role ceiling caps the owner's role.
	capped := w.ctxFor(&gqlctx.AgentInfo{AgentKeyID: "key-1", MaxRole: models.OperationRoleViewer, AllowWrites: true})
	_, err = handleSetBlockContent(capped, w.server, setBlockContentArgs{DocumentID: scopedAway.DocumentID.String(), Key: "k", Markdown: "x"})
	mustRefuse(t, err, "capped")

	if w.car.total() != 0 || len(w.docs.updates) != 0 || len(w.docs.deleted) != 0 {
		t.Fatalf("a refused call reached a write: %d sidecar, %d updates, %d deletes",
			w.car.total(), len(w.docs.updates), len(w.docs.deleted))
	}
}

// --- set_block_content / get_block_status ---

func TestSetBlockContent(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Runbook", nil)
	id := doc.DocumentID.String()
	k1, k2 := uuid.NewString(), uuid.NewString()
	w.car.reply("/internal/set-block-content", map[string]any{
		"results": []map[string]string{
			{"key": k1, "nodeType": "wikiNotice", "status": "ok"},
			{"key": k2, "nodeType": "", "status": "not_found"},
		},
		"watchers": 1,
	})

	res, err := handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{
		DocumentID: id, Key: k1, Markdown: "**careful**",
		Blocks: []blockContentEntry{{Key: k1, Markdown: "dup"}, {Key: " " + k2 + " ", Markdown: "two"}, {Key: "", Markdown: "blank"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Blocks []wiki.BlockContentInput `json:"blocks"`
		UserID string                   `json:"userId"`
	}
	w.car.sent("/internal/set-block-content", &sent)
	if len(sent.Blocks) != 2 || sent.Blocks[0].Markdown != "**careful**" || sent.Blocks[1].Key != k2 {
		t.Fatalf("sent %+v, want the single key first, the duplicate and the blank dropped, keys trimmed", sent.Blocks)
	}
	if sent.UserID != w.owner.String() {
		t.Fatalf("edit attributed to %q, want the key's owner", sent.UserID)
	}
	view := res.Payload.(blockWriteResultView)
	if view.Filled != 1 || view.NotFound != 1 || len(view.Results) != 2 || view.Watchers != 1 {
		t.Fatalf("view = %+v", view)
	}
	if !strings.Contains(strings.Join(view.Notes, " "), "get_block_status") || !strings.Contains(res.Summary, "1 not found") {
		t.Fatalf("notes %v / summary %q do not point at the missing key", view.Notes, res.Summary)
	}

	// All ok: no per-key rows.
	w.car.reply("/internal/set-block-content", map[string]any{"results": []map[string]string{{"key": k1, "status": "ok"}}})
	res, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id, Key: k1, Markdown: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(blockWriteResultView); v.Results != nil || v.Filled != 1 {
		t.Fatalf("an all-ok write listed rows: %+v", v)
	}

	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id})
	mustRefuse(t, err, "give key")
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id, Key: k1, Markdown: "[x](logos://guide)"})
	mustRefuse(t, err, "resource address")
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id, Key: k1, Markdown: "```logos-credential\nnope\n```"})
	mustRefuse(t, err, "JSON")
	drawing := w.drawing(w.opA, "Map")
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: drawing.DocumentID.String(), Key: k1, Markdown: "x"})
	mustRefuse(t, err, "drawing")

	w.car.answer("/internal/set-block-content", http.StatusInternalServerError, map[string]string{"error": "boom"})
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id, Key: k1, Markdown: "x"})
	if err == nil || isRefusal(err) || !strings.Contains(err.Error(), "failed to set block content") {
		t.Fatalf("a sidecar fault = %v, want a plain error", err)
	}

	w.server.deps.Hocuspocus = nil
	_, err = handleSetBlockContent(w.ctx(), w.server, setBlockContentArgs{DocumentID: id, Key: k1, Markdown: "x"})
	mustRefuse(t, err, "not configured")
}

func TestGetBlockStatus(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opB, "Runbook", nil) // viewer is enough to look
	id := doc.DocumentID.String()

	w.car.reply("/internal/get-block-status", map[string]any{"total": 0})
	_, err := handleGetBlockStatus(w.ctx(), w.server, getBlockStatusArgs{DocumentID: id})
	mustRefuse(t, err, "no keyed blocks")

	w.car.reply("/internal/get-block-status", map[string]any{
		"total":  1,
		"blocks": []map[string]any{{"key": "k1", "nodeType": "wikiNotice", "variant": "warning", "hasContent": true, "contentBytes": 12}},
	})
	res, err := handleGetBlockStatus(w.ctx(), w.server, getBlockStatusArgs{DocumentID: id})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(blockStatusResultView)
	if view.Total != 1 || len(view.Blocks) != 1 || view.Blocks[0].Variant != "warning" || view.Blocks[0].ContentBytes != 12 {
		t.Fatalf("view = %+v", view)
	}

	drawing := w.drawing(w.opA, "Map")
	_, err = handleGetBlockStatus(w.ctx(), w.server, getBlockStatusArgs{DocumentID: drawing.DocumentID.String()})
	mustRefuse(t, err, "drawing")

	w.car.answer("/internal/get-block-status", http.StatusBadGateway, map[string]string{})
	if _, err := handleGetBlockStatus(w.ctx(), w.server, getBlockStatusArgs{DocumentID: id}); err == nil {
		t.Fatal("a sidecar fault was answered")
	}
	w.server.deps.Hocuspocus = nil
	_, err = handleGetBlockStatus(w.ctx(), w.server, getBlockStatusArgs{DocumentID: id})
	mustRefuse(t, err, "not configured")
}

// --- set_checklist_answer / get_checklist_status ---

func TestSetChecklistAnswer(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Checklist", nil)
	id := doc.DocumentID.String()
	w.car.reply("/internal/set-checklist-answers", map[string]any{
		"results":   []map[string]string{{"key": "k1", "status": "ok"}, {"key": "k2", "status": "not_found"}, {"key": "k3", "status": "parse_error"}},
		"checklist": map[string]int{"total": 5, "required": 3, "answered": 2},
		"watchers":  2,
	})

	res, err := handleSetChecklistAnswer(w.ctx(), w.server, setChecklistAnswerArgs{
		DocumentID: id, Key: "k1", Answer: "yes",
		Answers: []checklistAnswerEntry{{Key: "k2", Answer: "a"}, {Key: "k3", Answer: "b"}, {Key: "k1", Answer: "dup"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(checklistWriteResultView)
	if view.Filled != 1 || view.NotFound != 1 || view.Errors != 1 || len(view.Results) != 3 {
		t.Fatalf("view = %+v", view)
	}
	if view.Checklist == nil || view.Checklist.Total != 5 || view.Checklist.Answered != 2 {
		t.Fatalf("coverage = %+v", view.Checklist)
	}
	if len(view.Notes) != 2 {
		t.Fatalf("notes = %v, want watchers and the missing key", view.Notes)
	}

	_, err = handleSetChecklistAnswer(w.ctx(), w.server, setChecklistAnswerArgs{DocumentID: id})
	mustRefuse(t, err, "give key")
	many := make([]checklistAnswerEntry, 51)
	for i := range many {
		many[i] = checklistAnswerEntry{Key: fmt.Sprintf("k%d", i), Answer: "a"}
	}
	_, err = handleSetChecklistAnswer(w.ctx(), w.server, setChecklistAnswerArgs{DocumentID: id, Answers: many})
	mustRefuse(t, err, "limit is 50")
	_, err = handleSetChecklistAnswer(w.ctx(), w.server, setChecklistAnswerArgs{DocumentID: id, Key: "k", Answer: "[a](logos://op/x/wiki/y)"})
	mustRefuse(t, err, "resource address")

	w.car.answer("/internal/set-checklist-answers", http.StatusInternalServerError, nil)
	if _, err := handleSetChecklistAnswer(w.ctx(), w.server, setChecklistAnswerArgs{DocumentID: id, Key: "k", Answer: "a"}); err == nil {
		t.Fatal("a sidecar fault was reported as success")
	}
}

func TestGetChecklistStatus(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opB, "Checklist", nil)
	id := doc.DocumentID.String()

	w.car.reply("/internal/get-checklist-status", map[string]any{"coverage": map[string]int{"total": 0}})
	_, err := handleGetChecklistStatus(w.ctx(), w.server, getChecklistStatusArgs{DocumentID: id})
	mustRefuse(t, err, "no checklist items")

	w.car.reply("/internal/get-checklist-status", map[string]any{
		"items": []map[string]any{
			{"key": "k1", "prompt": "Ports?", "required": true, "answered": true, "state": "answered", "answerBytes": 40},
			{"key": "k2", "prompt": "VPN?", "state": "not_applicable"},
		},
		"coverage": map[string]int{"total": 2, "required": 1, "answered": 1},
	})
	res, err := handleGetChecklistStatus(w.ctx(), w.server, getChecklistStatusArgs{DocumentID: id})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(checklistStatusResultView)
	if len(view.Items) != 2 || view.Items[0].State != "" || view.Items[1].State != "not_applicable" {
		t.Fatalf("items = %+v, want only the unusual state shown", view.Items)
	}
	if view.Coverage.Total != 2 || !strings.Contains(res.Summary, "1/2") {
		t.Fatalf("coverage %+v, summary %q", view.Coverage, res.Summary)
	}

	w.server.deps.Hocuspocus = nil
	_, err = handleGetChecklistStatus(w.ctx(), w.server, getChecklistStatusArgs{DocumentID: id})
	mustRefuse(t, err, "not configured")
}

// --- set_wiki_tags / list_wiki_tags / list_wiki_page_types ---

func TestSetWikiTags(t *testing.T) {
	w := newWikiWorld(t)
	a := w.page(w.opA, "A", nil)
	b := w.page(w.opA, "B", nil)
	viewerPage := w.page(w.opB, "Viewer", nil)

	res, err := handleSetWikiTags(w.ctx(), w.server, setWikiTagsArgs{
		DocumentID: a.DocumentID.String(), DocumentIDs: []string{b.DocumentID.String(), a.DocumentID.String()},
		Tags: []string{"web"},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(res.Payload)
	if string(raw) != `{"applied":2}` {
		t.Fatalf("payload = %s, want two applied and no rows", raw)
	}
	if *res.OperationID != w.opA || len(w.docs.updates) != 2 {
		t.Fatalf("op %v, %d updates", res.OperationID, len(w.docs.updates))
	}

	// A batch reports each failure and keeps going.
	res, err = handleSetWikiTags(w.ctx(), w.server, setWikiTagsArgs{
		DocumentIDs: []string{a.DocumentID.String(), viewerPage.DocumentID.String(), "nope"}, Tags: nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(res.Payload)
	for _, want := range []string{`"applied":1`, `"failed":2`, "requires 'operator'", "not found"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("payload %s does not carry %q", raw, want)
		}
	}

	_, err = handleSetWikiTags(w.ctx(), w.server, setWikiTagsArgs{})
	mustRefuse(t, err, "give document_id")
	ids := make([]string, 26)
	for i := range ids {
		ids[i] = uuid.NewString()
	}
	_, err = handleSetWikiTags(w.ctx(), w.server, setWikiTagsArgs{DocumentIDs: ids})
	mustRefuse(t, err, "limit is 25")
}

func TestListWikiTagsAndPageTypes(t *testing.T) {
	w := newWikiWorld(t)
	w.repo.tags = []repository.TagCount{{Tag: "web", Count: 3}, {Tag: "ad", Count: 1}}
	w.repo.pageTypes = []repository.PageTypeCount{{PageType: "Finding", Count: 4}}

	res, err := handleListWikiTags(w.ctx(), w.server, listWikiTagsArgs{OperationID: w.opB.String()})
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(res.Payload); string(raw) != `[{"tag":"web","count":3},{"tag":"ad","count":1}]` {
		t.Fatalf("tags = %s", raw)
	}
	res, err = handleListWikiPageTypes(w.ctx(), w.server, listWikiPageTypesArgs{OperationID: w.opB.String()})
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(res.Payload); string(raw) != `[{"pageType":"Finding","count":4}]` {
		t.Fatalf("page types = %s", raw)
	}

	if _, err := handleListWikiTags(w.ctx(), w.server, listWikiTagsArgs{OperationID: w.opC.String()}); err == nil {
		t.Fatal("listed the tags of an operation the owner is not in")
	}
	if _, err := handleListWikiPageTypes(w.ctx(), w.server, listWikiPageTypesArgs{OperationID: w.opC.String()}); err == nil {
		t.Fatal("listed the page types of an operation the owner is not in")
	}

	w.server.deps.WikiDocRepo = nil
	if _, err := handleListWikiTags(w.ctx(), w.server, listWikiTagsArgs{OperationID: w.opA.String()}); err == nil {
		t.Fatal("answered without a repository")
	}
	if _, err := handleListWikiPageTypes(w.ctx(), w.server, listWikiPageTypesArgs{OperationID: w.opA.String()}); err == nil {
		t.Fatal("answered without a repository")
	}
}

func TestMatchesWikiFilter(t *testing.T) {
	doc := &models.WikiDocument{Tags: []string{"web", "prod"}, Status: models.WikiDocumentStatusDraft, PageType: "Finding"}
	cases := []struct {
		tags             []string
		status, pageType string
		want             bool
	}{
		{nil, "", "", true},
		{[]string{"web"}, "", "", true},
		{[]string{"web", "dev"}, "", "", false},
		{nil, "DRAFT", "", true},
		{nil, "stable", "", false},
		{nil, "", "finding", true},
		{nil, "", "Playbook", false},
	}
	for _, c := range cases {
		if got := matchesWikiFilter(doc, c.tags, c.status, c.pageType); got != c.want {
			t.Errorf("filter %v/%q/%q = %v, want %v", c.tags, c.status, c.pageType, got, c.want)
		}
	}
}

// --- delete_wiki_document ---

func TestDeleteWikiDocument(t *testing.T) {
	w := newWikiWorld(t)
	parent := w.page(w.opA, "Subnet", nil)
	w.page(w.opA, "Host", parent)
	tmpl := w.page(w.opA, "Template", nil)
	tmpl.IsTemplate = true
	trashed := w.page(w.opA, "Gone", nil)
	now := time.Now()
	trashed.DeletedAt = &now

	_, err := handleDeleteWikiDocument(w.ctx(), w.server, deleteWikiDocumentArgs{DocumentID: parent.DocumentID.String()})
	mustRefuse(t, err, "1 page(s) under it", "with_children")
	_, err = handleDeleteWikiDocument(w.ctx(), w.server, deleteWikiDocumentArgs{DocumentID: tmpl.DocumentID.String()})
	mustRefuse(t, err, "template")
	_, err = handleDeleteWikiDocument(w.ctx(), w.server, deleteWikiDocumentArgs{DocumentID: trashed.DocumentID.String()})
	mustRefuse(t, err, "already in the trash")
	if len(w.docs.deleted) != 0 {
		t.Fatalf("a refused delete went through: %v", w.docs.deleted)
	}

	leaf := w.page(w.opA, "Leaf", nil)
	res, err := handleDeleteWikiDocument(w.ctx(), w.server, deleteWikiDocumentArgs{DocumentID: leaf.DocumentID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.docs.deleted) != 1 || res.Payload.(deleteWikiDocumentView).Descendants != 0 || !strings.Contains(res.Summary, "restore") {
		t.Fatalf("deleted %v, result %+v", w.docs.deleted, res)
	}
}

// --- writes: add_wiki_section, edit, create ---

func TestAddWikiSection_ReportsEachPage(t *testing.T) {
	w := newWikiWorld(t)
	a := w.page(w.opA, "A", nil)
	b := w.page(w.opA, "B", nil)
	foreign := w.page(w.opC, "C", nil)
	w.car.reply("/internal/apply-markdown", map[string]any{"watchers": 1, "attachmentCards": 0})

	res, err := handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{
		DocumentIDs: []string{a.DocumentID.String(), foreign.DocumentID.String(), b.DocumentID.String()},
		Content:     "## Update", Position: "start",
	})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(sectionWriteResultView)
	if view.Applied != 2 || view.Failed != 1 || len(view.Notes) != 1 || !strings.Contains(res.Summary, "prepended to 2 of 3") {
		t.Fatalf("view %+v, summary %q", view, res.Summary)
	}
	var sent struct {
		Mode string `json:"mode"`
	}
	w.car.sent("/internal/apply-markdown", &sent)
	if sent.Mode != "prepend" {
		t.Fatalf("mode = %q", sent.Mode)
	}

	// Nothing landed: a failed call, and a single page keeps its refusal typed.
	_, err = handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{DocumentID: foreign.DocumentID.String(), Content: "x"})
	mustRefuse(t, err, "not a member")
	if !isRefusal(err) {
		t.Fatalf("a single refused page lost its refusal type: %v", err)
	}
	_, err = handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{DocumentIDs: []string{foreign.DocumentID.String(), uuid.NewString()}, Content: "x"})
	mustRefuse(t, err, "none of the 2 pages")

	// One page keeps the single-page shape.
	res, err = handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{DocumentID: a.DocumentID.String(), Content: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := res.Payload.(wikiWriteResultView); !ok || v.Watchers != 1 || v.Title != "A" {
		t.Fatalf("single-page payload = %#v", res.Payload)
	}

	_, err = handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{DocumentID: a.DocumentID.String(), Content: "x", Position: "middle"})
	mustRefuse(t, err, "end or start")
	_, err = handleAddWikiSection(w.ctx(), w.server, sectionWriteArgs{DocumentID: a.DocumentID.String()})
	mustRefuse(t, err, "content is required")
}

func TestEditWikiDocument_SidecarAnswers(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Recon", nil)
	id := doc.DocumentID.String()
	edit := func(args editWikiDocumentArgs) (toolResult, error) {
		args.DocumentID = id
		return handleEditWikiDocument(w.ctx(), w.server, args)
	}

	w.car.reply("/internal/apply-markdown", map[string]any{"replacements": 2, "watchers": 0})
	res, err := edit(editWikiDocumentArgs{OldText: "10.0.0.1", NewText: "10.0.0.2", ReplaceAll: true})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(res.Payload)
	if !strings.Contains(string(raw), `"replacements":2`) {
		t.Fatalf("payload = %s", raw)
	}

	w.car.answer("/internal/apply-markdown", http.StatusConflict, map[string]any{"error": "no_match", "diagnosis": "Close match on line 3."})
	_, err = edit(editWikiDocumentArgs{OldText: "a", NewText: "b"})
	mustRefuse(t, err, "not on \"Recon\"", "Close match on line 3.")

	w.car.answer("/internal/apply-markdown", http.StatusConflict, map[string]any{"error": "ambiguous", "matches": 4})
	_, err = edit(editWikiDocumentArgs{OldText: "a", NewText: "b"})
	mustRefuse(t, err, "appears 4 times")

	w.car.answer("/internal/apply-markdown", http.StatusRequestEntityTooLarge, nil)
	_, err = edit(editWikiDocumentArgs{OldText: "a", NewText: "b"})
	mustRefuse(t, err, "past its limit")

	w.car.answer("/internal/apply-markdown", http.StatusInternalServerError, nil)
	_, err = edit(editWikiDocumentArgs{OldText: "a", NewText: "b"})
	if err == nil || isRefusal(err) {
		t.Fatalf("a sidecar fault = %v, want a plain error", err)
	}

	_, err = edit(editWikiDocumentArgs{NewText: "b"})
	mustRefuse(t, err, "old_text is required")
	_, err = edit(editWikiDocumentArgs{OldText: "same", NewText: "same"})
	mustRefuse(t, err, "identical")
	_, err = edit(editWikiDocumentArgs{OldText: "a", NewText: "[x](logos://session/focus)"})
	mustRefuse(t, err, "resource address")
}

func TestCreateWikiDocument_WithContent(t *testing.T) {
	w := newWikiWorld(t)
	w.car.reply("/internal/apply-markdown", map[string]any{"watchers": 0, "attachmentCards": 1})

	res, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
		OperationID: w.opA.String(), Title: "Recon", Content: "# Hosts", PageType: "Recon Notes",
		Tags: []string{"net"}, Status: "draft",
	})
	if err != nil {
		t.Fatal(err)
	}
	in := w.docs.created[0]
	if *in.PageType != "Recon Notes" || in.Tags[0] != "net" || string(*in.Status) != "DRAFT" {
		t.Fatalf("create input = %+v", in)
	}
	if v := res.Payload.(wikiWriteResultView); v.AttachmentCards != 1 || v.Title != "Recon" {
		t.Fatalf("payload = %+v", v)
	}

	_, err = handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{OperationID: w.opA.String()})
	mustRefuse(t, err, "title is required")
	_, err = handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{OperationID: w.opA.String(), Title: "x", Kind: "spreadsheet"})
	mustRefuse(t, err, "unknown kind")
	_, err = handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{OperationID: w.opA.String(), Title: "x", Kind: "drawing", Content: "# no"})
	mustRefuse(t, err, "no Markdown body")
	_, err = handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{OperationID: w.opB.String(), Title: "x"})
	mustRefuse(t, err, "requires 'operator'")
}

func TestMoveWikiDocument_Refusals(t *testing.T) {
	w := newWikiWorld(t)
	a := w.page(w.opA, "A", nil)
	child := w.page(w.opA, "A1", a)
	other := w.page(w.opB, "B", nil)
	readable := w.page(w.opA, "R", nil)
	gone := w.page(w.opA, "Gone", nil)
	now := time.Now()
	gone.DeletedAt = &now

	cases := map[string]struct {
		doc, parent string
		want        string
	}{
		"under itself":           {a.DocumentID.String(), a.DocumentID.String(), "under itself"},
		"under its descendant":   {a.DocumentID.String(), child.DocumentID.String(), "detach the branch"},
		"into another operation": {readable.DocumentID.String(), other.DocumentID.String(), "requires 'operator'"},
		"under a trashed page":   {readable.DocumentID.String(), gone.DocumentID.String(), "in the trash"},
		"a trashed page":         {gone.DocumentID.String(), "", "in the trash"},
		"where it already is":    {child.DocumentID.String(), a.DocumentID.String(), "already there"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := handleMoveWikiDocument(w.ctx(), w.server, moveWikiDocumentArgs{DocumentID: c.doc, ParentID: c.parent})
			mustRefuse(t, err, c.want)
		})
	}
	if len(w.docs.updates) != 0 {
		t.Fatalf("a refused move was written: %+v", w.docs.updates)
	}

	// Two operations the key may operate in are still two operations.
	both := newWikiWorld(t)
	both.server.deps.OperationRepo.(worldOps).ops[both.opB] = models.Operation{
		OperationID: both.opB, Members: []models.OperationMember{{UserID: both.owner, Role: models.OperationRoleOperator}},
	}
	p := both.page(both.opA, "P", nil)
	q := both.page(both.opB, "Q", nil)
	_, err := handleMoveWikiDocument(both.ctx(), both.server, moveWikiDocumentArgs{DocumentID: p.DocumentID.String(), ParentID: q.DocumentID.String()})
	mustRefuse(t, err, "different operation")

	res, err := handleMoveWikiDocument(w.ctx(), w.server, moveWikiDocumentArgs{DocumentID: child.DocumentID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Summary, "top level") || res.Payload.(moveWikiDocumentView).ParentID != "" {
		t.Fatalf("moved to %+v: %q", res.Payload, res.Summary)
	}
}

// --- attachments ---

// wikiIngest stands in for the file and image ingest paths.
type wikiIngest struct {
	files  []string
	images int
	err    *wiki.IngestError
}

func (f *wikiIngest) IngestFile(_ context.Context, doc *models.WikiDocument, _ uuid.UUID, body io.Reader, filename, _ string) (*models.WikiFile, *wiki.IngestError) {
	if f.err != nil {
		return nil, f.err
	}
	b, _ := io.ReadAll(body)
	f.files = append(f.files, filename)
	return &models.WikiFile{FileID: uuid.New(), OperationID: doc.OperationID, DocumentID: doc.DocumentID, Filename: filename, ContentType: "text/plain", SizeBytes: int64(len(b))}, nil
}

func (f *wikiIngest) IngestImage(_ context.Context, doc *models.WikiDocument, _ uuid.UUID, body io.Reader) (*models.WikiImage, *wiki.IngestError) {
	if f.err != nil {
		return nil, f.err
	}
	b, _ := io.ReadAll(body)
	f.images++
	return &models.WikiImage{ImageID: uuid.New(), OperationID: doc.OperationID, SizeBytes: int64(len(b)), Width: 640, Height: 480}, nil
}

// memBlobs serves objects from memory.
type memBlobs struct {
	blob.ObjectStore
	objects map[string][]byte
}

func (m memBlobs) Get(_ context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error) {
	b, ok := m.objects[key]
	if !ok {
		return nil, blob.ObjectInfo{}, fmt.Errorf("no such object")
	}
	return io.NopCloser(bytes.NewReader(b)), blob.ObjectInfo{}, nil
}

func (w *wikiWorld) file(doc *models.WikiDocument, name, contentType string, content []byte) models.WikiFile {
	f := models.WikiFile{
		FileID: uuid.New(), OperationID: doc.OperationID, DocumentID: doc.DocumentID,
		ObjectKey: "wiki/" + uuid.NewString(), Filename: name, ContentType: contentType, SizeBytes: int64(len(content)),
	}
	w.files.files[f.FileID] = f
	if w.server.deps.Blobs == nil {
		w.server.deps.Blobs = memBlobs{objects: map[string][]byte{}}
	}
	w.server.deps.Blobs.(memBlobs).objects[f.ObjectKey] = content
	return f
}

func TestReadWikiAttachment(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opB, "Evidence", nil) // viewer reads
	read := func(id uuid.UUID) (toolResult, error) {
		return handleReadWikiAttachment(w.ctx(), w.server, readWikiAttachmentArgs{AttachmentID: id.String()})
	}

	txt := w.file(doc, "ps.txt", "text/plain", []byte("root 1 init\n"))
	res, err := read(txt.FileID)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(res.Payload); !strings.Contains(string(raw), `"text":"root 1 init\n"`) {
		t.Fatalf("payload = %s", raw)
	}

	png := w.file(doc, "shot.png", "application/octet-stream", []byte("\x89PNG...."))
	res, err = read(png.FileID)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Content) != 2 || res.Content[1].(*mcp.ImageContent).MIMEType != "image/png" {
		t.Fatalf("image result = %+v", res.Content)
	}

	// An image recorded over the inline limit is refused on that record,
	// without pulling its bytes out of storage (here there are none to pull).
	big := w.file(doc, "huge.png", "image/png", nil)
	big.SizeBytes = maxInlineImageBytes + 1
	w.files.files[big.FileID] = big
	delete(w.server.deps.Blobs.(memBlobs).objects, big.ObjectKey)
	_, err = read(big.FileID)
	mustRefuse(t, err, "too large to view")

	// One whose record undersells it is still refused once read.
	liar := w.file(doc, "liar.png", "image/png", make([]byte, maxInlineImageBytes+1))
	liar.SizeBytes = 10
	w.files.files[liar.FileID] = liar
	_, err = read(liar.FileID)
	mustRefuse(t, err, "too large to view")

	pdf := w.file(doc, "report.pdf", "application/pdf", []byte("%PDF"))
	_, err = read(pdf.FileID)
	mustRefuse(t, err, "cannot be read")

	docx := w.file(doc, "notes.docx", "", []byte("PK..."))
	w.car.reply("/internal/extract-text", map[string]any{"kind": "docx", "text": "Hello", "truncated": true})
	res, err = read(docx.FileID)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(res.Payload); !strings.Contains(string(raw), "converter stopped") {
		t.Fatalf("a truncated conversion is not flagged: %s", raw)
	}
	w.car.answer("/internal/extract-text", http.StatusUnsupportedMediaType, nil)
	_, err = read(docx.FileID)
	mustRefuse(t, err, "not a document this platform can convert")
	w.car.answer("/internal/extract-text", http.StatusInternalServerError, nil)
	if _, err = read(docx.FileID); err == nil || !strings.Contains(err.Error(), "corrupt or password-protected") {
		t.Fatalf("a failed conversion = %v", err)
	}

	foreign := w.file(w.page(w.opC, "Theirs", nil), "loot.txt", "text/plain", []byte("x"))
	_, err = read(foreign.FileID)
	mustRefuse(t, err, "not a member")

	gone := w.file(doc, "gone.txt", "text/plain", []byte("x"))
	now := time.Now()
	gone.DeletedAt = &now
	w.files.files[gone.FileID] = gone
	_, err = read(gone.FileID)
	mustRefuse(t, err, "attachment not found")
	_, err = read(uuid.New())
	mustRefuse(t, err, "attachment not found")
	_, err = handleReadWikiAttachment(w.ctx(), w.server, readWikiAttachmentArgs{AttachmentID: "nope"})
	if err == nil {
		t.Fatal("a malformed id was looked up")
	}

	huge := w.file(doc, "dump.log", "text/plain", nil)
	huge.SizeBytes = maxAttachmentBytes + 1
	w.files.files[huge.FileID] = huge
	_, err = read(huge.FileID)
	mustRefuse(t, err, "past the 25 MB")
}

func TestListWikiAttachments(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opB, "Evidence", nil)
	placed := w.file(doc, "scan.txt", "text/plain", []byte("x"))
	w.file(doc, "loose.bin", "application/octet-stream", []byte("y"))
	gone := w.file(doc, "gone.txt", "text/plain", []byte("z"))
	now := time.Now()
	gone.DeletedAt = &now
	w.files.files[gone.FileID] = gone
	doc.FileReferences = []uuid.UUID{placed.FileID}

	res, err := handleListWikiAttachments(w.ctx(), w.server, listWikiAttachmentsArgs{DocumentID: doc.DocumentID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Payload.(page[attachmentView])
	if got.Returned != 2 {
		t.Fatalf("listed %d, want the two live files", got.Returned)
	}
	for _, v := range got.Items {
		switch v.Filename {
		case "scan.txt":
			if !v.Placed || !v.Readable || v.Kind != "text" {
				t.Errorf("scan.txt = %+v", v)
			}
		case "loose.bin":
			if v.Placed || v.Readable {
				t.Errorf("loose.bin = %+v", v)
			}
		}
	}
}

func TestAttachText(t *testing.T) {
	w := newWikiWorld(t)
	ingest := &wikiIngest{}
	w.server.deps.Files = ingest
	doc := w.page(w.opA, "Evidence", nil)
	attach := func(args attachTextArgs) (toolResult, error) {
		args.DocumentID = doc.DocumentID.String()
		return handleAttachTextToWikiDocument(w.ctx(), w.server, args)
	}

	res, err := attach(attachTextArgs{Filename: "history.txt", Content: "ls -la\n"})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(attachmentView)
	if view.Placed || view.SizeBytes != 7 || !strings.Contains(view.Markdown, "/api/v1/wiki/files/"+view.ID) {
		t.Fatalf("view = %+v", view)
	}

	_, err = attach(attachTextArgs{Filename: "", Content: "x"})
	mustRefuse(t, err, "filename is required")
	_, err = attach(attachTextArgs{Filename: "a.txt"})
	mustRefuse(t, err, "content is empty")
	ingest.err = &wiki.IngestError{Status: 415, Message: "type not allowed"}
	_, err = attach(attachTextArgs{Filename: "a.exe", Content: "MZ"})
	mustRefuse(t, err, "type not allowed")

	now := time.Now()
	doc.DeletedAt = &now
	ingest.err = nil
	_, err = attach(attachTextArgs{Filename: "a.txt", Content: "x"})
	mustRefuse(t, err, "in the trash")

	w.server.deps.Files = nil
	_, err = attach(attachTextArgs{Filename: "a.txt", Content: "x"})
	if err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("without file storage = %v", err)
	}
}

func TestAttachFile(t *testing.T) {
	w := newWikiWorld(t)
	ingest := &wikiIngest{}
	w.server.deps.Files = ingest
	w.server.deps.Images = ingest
	doc := w.page(w.opA, "Evidence", nil)
	w.car.reply("/internal/apply-markdown", map[string]any{"watchers": 1})
	attach := func(args attachFileArgs) (toolResult, error) {
		args.DocumentID = doc.DocumentID.String()
		return handleAttachFileToWikiDocument(w.ctx(), w.server, args)
	}

	res, err := attach(attachFileArgs{Filename: "cap.pcap", ContentBase64: "data:application/octet-stream;base64,AAEC"})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(res.Payload)
	if !strings.Contains(string(raw), `"placed":true`) || !strings.Contains(string(raw), "end of the page") ||
		!strings.Contains(string(raw), "operator saw") {
		t.Fatalf("payload = %s", raw)
	}

	res, err = attach(attachFileArgs{Filename: "shot.png", ContentBase64: "iVBORw0", As: "image", Place: "none"})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(inlineImageView); v.Placed || v.Width != 640 || !strings.Contains(res.Summary, "garbage-collected") {
		t.Fatalf("unplaced image = %+v, %q", v, res.Summary)
	}
	res, err = attach(attachFileArgs{Filename: "shot.png", ContentBase64: "iVBORw0", As: "image", Place: "start"})
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(res.Payload); !strings.Contains(string(raw), "start of the page") {
		t.Fatalf("placed image = %s", raw)
	}
	res, err = attach(attachFileArgs{Filename: "cap.pcap", ContentBase64: "AAEC", Place: "none"})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(attachmentView); v.Placed {
		t.Fatalf("an unplaced file says placed: %+v", v)
	}

	_, err = attach(attachFileArgs{Filename: "a.bin", ContentBase64: "!!!"})
	mustRefuse(t, err, "not valid base64")
	_, err = attach(attachFileArgs{Filename: "a.bin", ContentBase64: "AAEC", As: "video"})
	mustRefuse(t, err, "as must be")
	_, err = attach(attachFileArgs{Filename: "a.bin", ContentBase64: "AAEC", Place: "middle"})
	mustRefuse(t, err, "place must be")
	_, err = attach(attachFileArgs{Filename: "", ContentBase64: "AAEC"})
	mustRefuse(t, err, "filename is required")

	// Placing fails after the file is stored: the refusal carries the line.
	w.car.answer("/internal/apply-markdown", http.StatusInternalServerError, nil)
	_, err = attach(attachFileArgs{Filename: "cap.pcap", ContentBase64: "AAEC"})
	mustRefuse(t, err, "the file is stored", "/api/v1/wiki/files/")

	ingest.err = &wiki.IngestError{Status: 415, Message: "not an image"}
	_, err = attach(attachFileArgs{Filename: "x.png", ContentBase64: "AAEC", As: "image"})
	mustRefuse(t, err, "not an image")

	w.server.deps.Images = nil
	ingest.err = nil
	if _, err := attach(attachFileArgs{Filename: "x.png", ContentBase64: "AAEC", As: "image"}); err == nil {
		t.Fatal("placed an image without image storage")
	}

	viewerPage := w.page(w.opB, "Viewer", nil)
	_, err = handleAttachFileToWikiDocument(w.ctx(), w.server, attachFileArgs{DocumentID: viewerPage.DocumentID.String(), Filename: "a.bin", ContentBase64: "AAEC"})
	mustRefuse(t, err, "requires 'operator'")
}

// jsonPrefix has to agree with encoding/json byte for byte, or the window it
// cuts is not the budget it claims.
func TestJSONPrefix(t *testing.T) {
	samples := []string{
		"plain", "quote \" back \\ slash", "line\nbreak\ttab\r", "\x00\x01\x1f", "<tag a=\"b&c\">",
		"привет мир", "emoji 🚀 here", "sep  ", "bad \xff utf8 \xc3", "mixed <ж> & \"🚀\"\n",
	}
	for _, s := range samples {
		encoded, err := encodeResult(s)
		if err != nil {
			t.Fatal(err)
		}
		whole := len(encoded) - 2 // the surrounding quotes
		if got := jsonPrefix(s, whole); got != len(s) {
			t.Errorf("%q: prefix at its own encoded size = %d, want all %d", s, got, len(s))
		}
		for budget := 0; budget < whole; budget++ {
			cut := jsonPrefix(s, budget)
			part, _ := encodeResult(s[:cut])
			if len(part)-2 > budget {
				t.Fatalf("%q at budget %d: cut %d encodes to %d", s, budget, cut, len(part)-2)
			}
			if cut < len(s) {
				next, _ := encodeResult(s[:cut+nextRuneLen(s[cut:])])
				if len(next)-2 <= budget {
					t.Fatalf("%q at budget %d: cut %d stops short", s, budget, cut)
				}
			}
		}
	}
}

func nextRuneLen(s string) int {
	for i := 1; i < len(s); i++ {
		if s[i]&0xC0 != 0x80 {
			return i
		}
	}
	return len(s)
}
