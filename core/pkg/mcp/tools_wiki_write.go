package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"go.uber.org/zap"
)

type createWikiDocumentArgs struct {
	IdempotencyKey
	OperationID string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Title       string   `json:"title,omitempty"        jsonschema:"Page title. Required unless template_id is given."`
	Kind        string   `json:"kind,omitempty"         jsonschema:"document (default) for a Markdown page, or drawing for an Excalidraw canvas you then fill in with draw_wiki_diagram."`
	Content     string   `json:"content,omitempty"      jsonschema:"Markdown body, up to 1 MB in one call. Ignored with template_id."`
	ParentID    string   `json:"parent_id,omitempty"    jsonschema:"Parent page id."`
	TemplateID  string   `json:"template_id,omitempty"  jsonschema:"Copy this template's structure and content, from list_wiki_templates."`
	PageType    string   `json:"page_type,omitempty"    jsonschema:"Semantic type: Finding, Playbook, Recon Notes, etc. Check list_wiki_page_types first."`
	Tags        []string `json:"tags,omitempty"         jsonschema:"Labels for filtering. Check list_wiki_tags first."`
	Status      string   `json:"status,omitempty"       jsonschema:"draft, stable (default) or deprecated."`
	visualIdentity
	StageRef
}

// sectionWriteArgs is add_wiki_section's input: the same content, one or
// many targets, and which end it lands on.
type sectionWriteArgs struct {
	IdempotencyKey
	DocumentID  string   `json:"document_id,omitempty"  jsonschema:"Page id."`
	DocumentIDs []string `json:"document_ids,omitempty" jsonschema:"Several page ids to add the same content to in one call."`
	Content     string   `json:"content,omitempty"      jsonschema:"Markdown to add, whole, up to 1 MB. Existing content is untouched."`
	Position    string   `json:"position,omitempty"     jsonschema:"end (default) or start."`
	StageRef
}

type updateWikiDocumentArgs struct {
	IdempotencyKey
	DocumentID string   `json:"document_id"            jsonschema:"Page id."`
	Content    string   `json:"content,omitempty"      jsonschema:"The complete new body as Markdown, up to 1 MB in one call. Anything omitted is deleted. Empty or absent leaves the body as it is."`
	Title      string   `json:"title,omitempty"        jsonschema:"New title."`
	PageType   string   `json:"page_type,omitempty"    jsonschema:"Semantic type: Finding, Playbook, Recon Notes, etc."`
	Tags       []string `json:"tags,omitempty"         jsonschema:"Replace all tags. Check list_wiki_tags first."`
	Status     string   `json:"status,omitempty"       jsonschema:"draft, stable or deprecated."`
	visualIdentity
	StageRef
}

type editWikiDocumentArgs struct {
	IdempotencyKey
	DocumentID string `json:"document_id"          jsonschema:"Page id."`
	OldText    string `json:"old_text"             jsonschema:"Exact text to replace, copied verbatim; must be unique on the page."`
	NewText    string `json:"new_text"             jsonschema:"Replacement; empty deletes the match, or takes stage_id's text."`
	ReplaceAll bool   `json:"replace_all,omitempty" jsonschema:"Replace every occurrence."`
	StageRef
}

func handleCreateWikiDocument(ctx context.Context, s *Server, args createWikiDocumentArgs) (toolResult, error) {
	content, err := s.stagedText(ctx, args.Content, args.StageID, "content")
	if err != nil {
		return toolResult{}, err
	}
	args.Content = content

	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if args.TemplateID != "" {
		return s.createFromTemplate(ctx, opID, args)
	}
	if args.Title == "" {
		return toolResult{}, refuse("title is required unless template_id is given.")
	}

	kind := models.WikiDocumentKind(strings.ToLower(strings.TrimSpace(args.Kind)))
	if !kind.Valid() {
		return toolResult{}, refuse(
			"unknown kind %q. Use document for a Markdown page or drawing for a canvas.", args.Kind)
	}
	// A drawing is filled in through draw_wiki_diagram, so Markdown handed to
	// this call has nowhere to go. Refusing beats dropping it silently and
	// leaving the agent to wonder where its content went.
	if kind.IsDrawing() && args.Content != "" {
		return toolResult{}, refuse(
			"a drawing page has no Markdown body. Create it without content, then draw on it with draw_wiki_diagram.")
	}

	// Create through the resolver so nesting depth, title limits, the ancestor
	// path and the domain event are all handled the same way they are for a
	// human. Content is applied afterwards, because it needs the CRDT seeding
	// the resolver does not do — see writeBody.
	if err := args.validate(); err != nil {
		return toolResult{}, err
	}
	emoji, icon, color := args.applyWithAdaptiveDefault()
	// A drawing renders a fixed glyph in the default colour, so it takes no
	// identity — not even the Adaptive default, which is for prose pages.
	if kind.HasFixedIcon() {
		if kind.FixedIconConflict(args.apply()) {
			return toolResult{}, refuse(
				"a drawing has a fixed icon. Create it without emoji, icon or color.")
		}
		emoji, icon, color = nil, nil, nil
	}

	input := model.CreateWikiDocumentInput{
		Title:            args.Title,
		Kind:             &kind,
		ParentDocumentID: optionalString(args.ParentID),
		Emoji:            emoji,
		Icon:             icon,
		Color:            color,
	}
	if args.PageType != "" {
		input.PageType = &args.PageType
	}
	if len(args.Tags) > 0 {
		input.Tags = args.Tags
	}
	if args.Status != "" {
		s := model.WikiDocumentStatus(strings.ToUpper(args.Status))
		input.Status = &s
	}
	doc, err := s.deps.WikiDocs.CreateWikiDocument(ctx, opID.String(), input)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to create wiki page: %w", err)
	}

	// A page created with no body — every drawing, and a prose page meant as a
	// container — wrote nothing, so the write result has nothing to report.
	// Returning it anyway states "watchers: 0, attachmentCards: 0" about a
	// write that never happened, which reads as a fact rather than as an
	// absence.
	if args.Content == "" {
		return toolResult{
			Payload:     toWikiDocView(doc),
			OperationID: &opID,
			Summary:     fmt.Sprintf("created wiki page %s", doc.Title),
		}, nil
	}

	written, err := s.writeBody(ctx, doc, args.Content, wiki.ApplyReplace)
	if err != nil {
		return toolResult{}, err
	}

	return toolResult{
		Payload:     newWikiWriteResult(toWikiDocView(doc), written.Watchers, written.AttachmentAudit, written.Checklist),
		OperationID: &opID,
		Summary:     fmt.Sprintf("created wiki page %s", doc.Title),
	}, nil
}

// maxSectionTargets bounds one multi-page write.
//
// Each target is a separate sidecar transaction, so this is a wall-clock and
// blast-radius limit rather than a payload one. Twenty-five is well above the
// real cases (stamping a notice across a handful of host pages) and far below
// "rewrite the whole wiki by accident".
const maxSectionTargets = 25

// targets resolves the one-or-many document argument into a deduplicated list.
//
// Both forms are accepted and merged rather than treated as mutually
// exclusive. An agent that sends both means the union of them, and refusing
// that would be pedantry that costs a round trip to correct.
func (a sectionWriteArgs) targets() ([]string, error) {
	seen := make(map[string]bool, len(a.DocumentIDs)+1)
	var ids []string
	for _, id := range append([]string{a.DocumentID}, a.DocumentIDs...) {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}

	if len(ids) == 0 {
		return nil, refuse("give document_id for one page, or document_ids for several.")
	}
	if len(ids) > maxSectionTargets {
		return nil, refuse(
			"that is %d pages in one call and the limit is %d. Split it into batches — "+
				"the limit is about how much one call should be able to change at once, "+
				"not about the size of the content.", len(ids), maxSectionTargets)
	}
	return ids, nil
}

// handleAddWikiSection adds to either end of one or more pages. One tool
// with a position rather than an append and a prepend tool: the two were
// identical but for the insertion point, and every tool definition is paid
// for on every turn.
func handleAddWikiSection(ctx context.Context, s *Server, args sectionWriteArgs) (toolResult, error) {
	content, err := s.stagedText(ctx, args.Content, args.StageID, "content")
	if err != nil {
		return toolResult{}, err
	}
	args.Content = content

	switch strings.ToLower(strings.TrimSpace(args.Position)) {
	case "", "end":
		return s.writeSection(ctx, args, wiki.ApplyAppend)
	case "start":
		return s.writeSection(ctx, args, wiki.ApplyPrepend)
	}
	return toolResult{}, refuse("position must be end or start, not %q.", args.Position)
}

// writeSection adds the same content to one or more pages.
//
// Partial success is reported, not hidden. Each page is a separate
// transaction, so a permission refusal on the third of five does not undo the
// first two and pretending otherwise would be a lie the agent then repeats to
// the operator. The result names every page and what happened to it; the call
// only fails outright when nothing at all was written.
func (s *Server) writeSection(ctx context.Context, args sectionWriteArgs, mode wiki.ApplyMode) (toolResult, error) {
	ids, err := args.targets()
	if err != nil {
		return toolResult{}, err
	}
	if args.Content == "" {
		return toolResult{}, refuse("content is required: it is the Markdown to add.")
	}

	verb := "appended to"
	if mode == wiki.ApplyPrepend {
		verb = "prepended to"
	}

	var (
		results  []sectionTargetResult
		opID     *uuid.UUID
		applied  int
		failures []error
	)

	for _, id := range ids {
		result, docOpID, err := s.writeSectionOne(ctx, id, args.Content, mode)
		results = append(results, result)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		applied++
		if opID == nil {
			opID = docOpID
		}
	}

	// Nothing landed: this is a failed call, not a report of failures.
	if applied == 0 {
		// One target returns its error unwrapped, so a refusal stays typed as
		// a refusal. The distinction is the difference between the operator
		// reading "your key cannot do that" and "the platform is broken".
		if len(ids) == 1 {
			return toolResult{}, failures[0]
		}
		return toolResult{}, fmt.Errorf("none of the %d pages could be written: %w",
			len(ids), errors.Join(failures...))
	}

	// One target keeps the original single-page shape. Agents and the skill
	// have been reading `watchers` off the top level since this tool existed,
	// and changing that for every caller to serve the batch case would be a
	// gratuitous break.
	if len(ids) == 1 {
		return toolResult{
			Payload:     newWikiWriteResult(wikiDocView{ID: results[0].ID, Title: results[0].Title}, results[0].Watchers, results[0].audit, results[0].checklist),
			OperationID: opID,
			Summary:     fmt.Sprintf("%s %s", verb, results[0].Title),
		}, nil
	}

	payload := sectionWriteResultView{
		Applied: applied,
		Failed:  len(ids) - applied,
		Results: results,
	}
	if payload.Failed > 0 {
		payload.Notes = append(payload.Notes,
			"Some pages were not written. The ones marked ok were, and re-sending to those "+
				"would add the content twice — retry only the failures.")
	}

	return toolResult{
		Payload:     payload,
		OperationID: opID,
		Summary:     fmt.Sprintf("%s %d of %d pages", verb, applied, len(ids)),
	}, nil
}

// writeSectionOne applies the edit to a single page, reporting the outcome
// rather than aborting the batch.
func (s *Server) writeSectionOne(ctx context.Context, id, content string, mode wiki.ApplyMode) (sectionTargetResult, *uuid.UUID, error) {
	result := sectionTargetResult{ID: id}

	doc, err := s.deps.WikiDocs.WikiDocument(ctx, id)
	if err != nil {
		err = fmt.Errorf("wiki page %s not found", id)
		result.Error = err.Error()
		return result, nil, err
	}
	result.Title = doc.Title

	if _, err := s.authorizeOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		result.Error = err.Error()
		return result, nil, err
	}

	written, err := s.writeBody(ctx, doc, content, mode)
	if err != nil {
		result.Error = err.Error()
		return result, nil, err
	}

	result.OK = true
	result.Watchers = written.Watchers
	result.audit = written.AttachmentAudit
	result.checklist = written.Checklist
	return result, &doc.OperationID, nil
}

// handleEditWikiDocument replaces an exact snippet.
//
// The reason this exists is cost. update_wiki_document takes the whole body,
// so fixing one line in a 10 KB page means an agent serializes 10 KB into a
// tool call — every time, for every edit. That is slow, expensive, and it puts
// the entire page at risk of a transcription slip on each pass.
//
// The match and the replacement happen in the sidecar, on the live document,
// in one transaction: no rendering of the persisted state here, no whole body
// sent back, and nothing a collaborator typed meanwhile is lost. The
// uniqueness rule is the same one a code-editing tool uses, and for the same
// reason: an ambiguous match is far more likely to be the agent misreading
// the page than a genuine intent to change all of them, so it is refused with
// the count rather than guessed at.
func handleEditWikiDocument(ctx context.Context, s *Server, args editWikiDocumentArgs) (toolResult, error) {
	newText, err := s.stagedText(ctx, args.NewText, args.StageID, "new_text")
	if err != nil {
		return toolResult{}, err
	}
	args.NewText = newText

	doc, err := s.loadWikiDocument(ctx, args.DocumentID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	// This path calls EditMarkdown directly rather than going through
	// writeBody, so it needs the kind guard of its own.
	if err := requireProse(doc, "edit"); err != nil {
		return toolResult{}, err
	}
	if err := requireLive(doc, "edit"); err != nil {
		return toolResult{}, err
	}

	if args.OldText == "" {
		return toolResult{}, refuse(
			"old_text is required: it is the snippet to replace. To add to the end of a page " +
				"use add_wiki_section instead.")
	}
	if args.OldText == args.NewText {
		return toolResult{}, refuse("old_text and new_text are identical, so this edit would do nothing.")
	}
	// Inserting a chip into an existing page goes through here rather than
	// writeBody, so the same guards apply to the replacement text.
	if err := checkCredentialFences(args.NewText); err != nil {
		return toolResult{}, err
	}
	if err := checkReferenceLinks(args.NewText); err != nil {
		return toolResult{}, err
	}
	if s.deps.Hocuspocus == nil {
		return toolResult{}, fmt.Errorf("wiki writing is unavailable: the collaboration service is not configured")
	}

	// Attributed to the key's owner, not to the key: a document records which
	// person last changed it, and an agent acts for one.
	result, err := s.deps.Hocuspocus.EditMarkdown(
		ctx, doc.DocumentID.String(), args.OldText, args.NewText, args.ReplaceAll, viewerID(ctx))
	var noMatch *wiki.EditNoMatchError
	var ambiguous *wiki.EditAmbiguousError
	switch {
	case errors.As(err, &noMatch):
		return toolResult{}, refuse(
			"that exact text is not on %q. %s Read it with get_wiki_document and copy the "+
				"snippet from what it returns — whitespace and list markers have to match "+
				"exactly.",
			doc.Title, noMatch.Diagnosis)
	case errors.As(err, &ambiguous):
		return toolResult{}, refuse(
			"that text appears %d times on %q, so it is ambiguous. Include more of the "+
				"surrounding lines to pin down which one you mean, or pass replace_all to "+
				"change every occurrence.", ambiguous.Matches, doc.Title)
	case errors.Is(err, wiki.ErrMarkdownTooLarge):
		return toolResult{}, refuse(
			"that edit would grow the page past its limit (about 1 MB). Attach the content " +
				"with attach_text_to_wiki_document instead.")
	case err != nil:
		s.deps.Logger.Warn("mcp: failed to apply wiki edit",
			zap.String("document_id", doc.DocumentID.String()), zap.Error(err))
		return toolResult{}, fmt.Errorf("failed to save the page: %w", err)
	}
	s.forgetMarkdown(ctx, doc.DocumentID.String())

	payload := struct {
		wikiWriteResultView
		Replacements int `json:"replacements"`
	}{
		wikiWriteResultView: newWikiWriteResult(toWikiDocView(doc), result.Watchers, result.AttachmentAudit, result.Checklist),
		Replacements:        result.Replacements,
	}

	return toolResult{
		Payload:     payload,
		OperationID: &doc.OperationID,
		Summary:     fmt.Sprintf("edited wiki page %s", doc.Title),
	}, nil
}

func handleUpdateWikiDocument(ctx context.Context, s *Server, args updateWikiDocumentArgs) (toolResult, error) {
	content, err := s.stagedText(ctx, args.Content, args.StageID, "content")
	if err != nil {
		return toolResult{}, err
	}
	args.Content = content

	doc, err := s.loadWikiDocument(ctx, args.DocumentID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	// A drawing has no Markdown body, but its title, tags, status and page type
	// are a page's like any other, and this is the tool that sets them. A body
	// is refused here, before anything is written: checked only in writeBody,
	// it came after the metadata update, so the agent was told the call failed
	// for a change that had already been made.
	if doc.Kind.IsDrawing() && args.Content != "" {
		return toolResult{}, requireProse(doc, "write")
	}

	if err := args.validate(); err != nil {
		return toolResult{}, err
	}
	emoji, icon, color := args.apply()
	if doc.Kind.FixedIconConflict(emoji, icon, color) {
		return toolResult{}, refuse("this page is a drawing, which has a fixed icon: emoji, icon and color cannot be set on it.")
	}

	// Title, metadata and the visual identity go through the resolver; only
	// the body needs the collaboration path.
	input := model.UpdateWikiDocumentInput{Emoji: emoji, Icon: icon, Color: color}
	needsUpdate := emoji != nil || icon != nil || color != nil
	if args.Title != "" && args.Title != doc.Title {
		input.Title = &args.Title
		needsUpdate = true
	}
	if args.PageType != "" {
		input.PageType = &args.PageType
		needsUpdate = true
	}
	if args.Tags != nil {
		input.Tags = args.Tags
		needsUpdate = true
	}
	if args.Status != "" {
		s := model.WikiDocumentStatus(strings.ToUpper(args.Status))
		input.Status = &s
		needsUpdate = true
	}
	// An empty body is no body: the text stays and only the metadata changes.
	// This is the one tool that renames a page or sets its type and status,
	// and content was required, so an agent renaming a page sent content:""
	// and the page's whole body was replaced with nothing.
	hasBody := args.Content != ""
	if !hasBody && !needsUpdate {
		if doc.Kind.IsDrawing() {
			return toolResult{}, refuse(
				"%q is a drawing, so it has no Markdown body to write and this call changes nothing. "+
					"Pass title, tags, status or page_type to change those, or use draw_wiki_diagram "+
					"to change the drawing itself.", doc.Title)
		}
		return toolResult{}, refuse(
			"this call changes nothing on %q: pass content for a new body, or title, tags, status "+
				"or page_type. An empty content leaves the body as it is; to remove text, use "+
				"edit_wiki_document.", doc.Title)
	}
	// The body is checked before the metadata is written, for the reason the
	// drawing refusal above is: a body refused after the update reported a
	// failed call for a page that had already been renamed or retagged.
	if err := requireLive(doc, "update"); err != nil {
		return toolResult{}, err
	}
	if hasBody {
		if err := s.checkBody(doc, args.Content); err != nil {
			return toolResult{}, err
		}
	}
	shown := doc
	if needsUpdate {
		updated, err := s.deps.WikiDocs.UpdateWikiDocument(ctx, args.DocumentID, input)
		if err != nil {
			return toolResult{}, fmt.Errorf("failed to update the wiki page: %w", err)
		}
		if doc.Kind.IsDrawing() {
			return toolResult{
				Payload:     newWikiWriteResult(toWikiDocView(updated), 0, wiki.AttachmentAudit{}, wiki.ChecklistCoverage{}),
				OperationID: &updated.OperationID,
				Summary:     fmt.Sprintf("updated wiki drawing %s", updated.Title),
			}, nil
		}
		if !hasBody {
			view := newWikiWriteResult(toWikiDocView(updated), 0, wiki.AttachmentAudit{}, wiki.ChecklistCoverage{})
			view.Note = "The body was left as it is."
			return toolResult{
				Payload:     view,
				OperationID: &updated.OperationID,
				Summary:     fmt.Sprintf("updated wiki page %s", updated.Title),
			}, nil
		}
		// The result names the page as it now is: built from the read taken
		// before the update, a rename came back under the old title.
		shown = updated
	}

	written, err := s.writeBody(ctx, doc, args.Content, wiki.ApplyReplace)
	if err != nil {
		return toolResult{}, err
	}

	return toolResult{
		Payload:     newWikiWriteResult(toWikiDocView(shown), written.Watchers, written.AttachmentAudit, written.Checklist),
		OperationID: &doc.OperationID,
		Summary:     fmt.Sprintf("rewrote wiki page %s", shown.Title),
	}, nil
}

// writeBody applies a Markdown edit to a document through the collaboration
// sidecar, and reports how many people were watching.
//
// Not a Mongo write. The sidecar's persistence layer treats content_state as
// the authoritative body and a connected editor holds it in memory, so
// overwriting the row would be erased on that client's next debounce — or
// land mid-keystroke, and the reader would watch their document change under
// the cursor. Going through the sidecar makes this an ordinary Y.js
// transaction: it merges, it broadcasts to everyone connected, and it
// persists through the same store any human edit does.
//
// This is what lets an agent write to the page the operator is looking at,
// which is the entire point of working alongside one. The previous
// implementation refused that case, which meant the more engaged the operator
// was with a page, the less the agent could help with it.
func (s *Server) writeBody(ctx context.Context, doc *models.WikiDocument, body string, mode wiki.ApplyMode) (wiki.ApplyMarkdownResult, error) {
	if err := s.checkBody(doc, body); err != nil {
		return wiki.ApplyMarkdownResult{}, err
	}

	result, err := s.deps.Hocuspocus.ApplyMarkdown(ctx, doc.DocumentID.String(), body, mode, viewerID(ctx))
	if errors.Is(err, wiki.ErrMarkdownTooLarge) {
		// Belt and braces: the check above should have caught this, and will
		// not if the sidecar's limit is lowered without this one following.
		return wiki.ApplyMarkdownResult{}, refuse(
			"that body is too large for one page. Attach it instead with " +
				"attach_text_to_wiki_document, rather than splitting it across several edits.")
	}
	if err != nil {
		s.deps.Logger.Warn("mcp: failed to apply wiki edit",
			zap.String("document_id", doc.DocumentID.String()),
			zap.String("mode", string(mode)), zap.Error(err))
		return wiki.ApplyMarkdownResult{}, fmt.Errorf("failed to save the page: %w", err)
	}

	// The body changed, so the cached rendering is wrong even though the
	// persistence stamp will not move until the sidecar's next debounce.
	s.forgetMarkdown(ctx, doc.DocumentID.String())
	return result, nil
}

// checkBody is everything writeBody refuses before it writes, split out so a
// tool that changes more than the body can ask first: update_wiki_document
// sets the title and tags through the resolver before the body goes to the
// sidecar, and a body refused only then left the page renamed under a call
// that reported failure.
func (s *Server) checkBody(doc *models.WikiDocument, body string) error {
	// Kind first: writing Markdown into a drawing corrupts it silently (see
	// wiki_kind.go), so this must be refused before any of the checks below
	// decide the body is acceptable. Every Markdown write tool reaches the
	// sidecar through here, which is what makes this the right chokepoint.
	if err := requireProse(doc, "write"); err != nil {
		return err
	}
	if err := requireLive(doc, "write to"); err != nil {
		return err
	}

	// Size is checked before the sidecar is: it is true whatever the rest of
	// the deployment looks like, and it is the more useful thing to say.
	//
	// Checked here as well as in the sidecar so the refusal names the limit
	// and a way forward. An agent that meets an opaque error starts splitting
	// its content into chunks, which is slower, leaves the page half-written
	// when one chunk fails, and was never necessary — see the note on the
	// tool descriptions.
	if len(body) > wiki.MaxMarkdownBytes {
		return refuse(
			"that body is %d bytes and the limit for one page is %d (about 1 MB). "+
				"Do not split it across several edits — attach it instead with "+
				"attach_text_to_wiki_document, which takes the whole thing in one call, "+
				"and link to it from the page.",
			len(body), wiki.MaxMarkdownBytes)
	}

	// A credential fence the renderer cannot parse is left as a code block
	// with no error anywhere, so it is caught here rather than discovered on
	// the page later. See credential_fence.go.
	if err := checkCredentialFences(body); err != nil {
		return err
	}

	// A logos:// link that is not one of the three chip forms is inert in the
	// same silent way, and the resource URIs an agent reads through look
	// exactly like one. See reference_link.go.
	if err := checkReferenceLinks(body); err != nil {
		return err
	}

	if s.deps.Hocuspocus == nil {
		return fmt.Errorf("wiki writing is unavailable: the collaboration service is not configured")
	}
	return nil
}

// moveWikiDocumentArgs is move_wiki_document's input. A move is nothing but a
// new parent, so parent_id carries the whole meaning: naming a page puts it
// under that page, omitting it puts the page at the top level. There is no
// separate "to root" flag because there is no third thing a move can mean.
type moveWikiDocumentArgs struct {
	IdempotencyKey
	DocumentID string `json:"document_id"         jsonschema:"Page id to move."`
	ParentID   string `json:"parent_id,omitempty" jsonschema:"Page it moves under. Omit to move it to the top level."`
}

// moveWikiDocumentView reports where the page ended up, including how many
// pages travelled with it. The subtree moving is the part an agent is most
// likely to have misjudged, so it is in the result rather than implied.
type moveWikiDocumentView struct {
	wikiDocView
	// ParentTitle is empty when the page now sits at the top level.
	ParentTitle string `json:"parentTitle,omitempty"`
	// Descendants is how many pages moved with it. Zero for a leaf.
	Descendants int `json:"descendants"`
}

// handleMoveWikiDocument reparents a page.
//
// Without this an agent that organised pages under the wrong parent had one
// way out: create them again in the right place and trash the originals. That
// loses the history, the attachments and every link pointing at the old ids,
// and it is what production agents were actually doing.
//
// The refusals below duplicate checks the resolver already makes. They are
// here because the resolver's wording is written for a UI that has already
// made the mistake impossible — the move dialog hides the page's own subtree —
// whereas an agent picks a parent id out of a tree listing and needs to be
// told which rule it hit and what to do instead.
func handleMoveWikiDocument(ctx context.Context, s *Server, args moveWikiDocumentArgs) (toolResult, error) {
	doc, err := s.loadWikiDocument(ctx, args.DocumentID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if doc.DeletedAt != nil {
		return toolResult{}, refuse("%q is in the trash; an admin restores it before it can be moved.", doc.Title)
	}

	var parent *models.WikiDocument
	if args.ParentID != "" {
		if args.ParentID == args.DocumentID {
			return toolResult{}, refuse("a page cannot be moved under itself.")
		}
		parent, err = s.loadWikiDocument(ctx, args.ParentID, models.OperationRoleOperator)
		if err != nil {
			return toolResult{}, err
		}
		if parent.OperationID != doc.OperationID {
			return toolResult{}, refuse(
				"%q belongs to a different operation; a page cannot move between operations. Copy the content into a new page there instead.",
				parent.Title)
		}
		if parent.DeletedAt != nil {
			return toolResult{}, refuse("%q is in the trash, so nothing can be filed under it.", parent.Title)
		}
		if wikiParentIsBelow(parent, doc.DocumentID) {
			return toolResult{}, refuse(
				"%q already sits under %q, so moving %q there would detach the branch. Pick a parent outside it, or omit parent_id for the top level.",
				parent.Title, doc.Title, doc.Title)
		}
	}

	if sameWikiParent(doc.ParentDocumentID, parent) {
		return toolResult{}, refuse("%q is already there.", doc.Title)
	}

	descendants, err := s.countWikiDescendants(ctx, doc)
	if err != nil {
		return toolResult{}, err
	}

	// An empty parent_id reaches the resolver as a pointer to an empty
	// string, which is how it spells "move to the top level"; a nil pointer
	// would mean "leave the parent alone" and move nothing.
	updated, err := s.deps.WikiDocs.UpdateWikiDocument(ctx, args.DocumentID, model.UpdateWikiDocumentInput{
		ParentDocumentID: &args.ParentID,
	})
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to move wiki page: %w", err)
	}

	view := moveWikiDocumentView{wikiDocView: toWikiDocView(updated), Descendants: descendants}
	where := "to the top level"
	if parent != nil {
		view.ParentTitle = parent.Title
		where = "under " + parent.Title
	}
	summary := fmt.Sprintf("moved %s %s", doc.Title, where)
	if descendants > 0 {
		summary = fmt.Sprintf("moved %s and the %d page(s) under it %s", doc.Title, descendants, where)
	}
	return toolResult{
		Payload:     view,
		OperationID: &doc.OperationID,
		Summary:     summary,
	}, nil
}

// sameWikiParent reports whether doc's current parent is already the one
// asked for, treating a nil parent and a nil target as the top level.
func sameWikiParent(current *uuid.UUID, target *models.WikiDocument) bool {
	if current == nil {
		return target == nil
	}
	return target != nil && *current == target.DocumentID
}

// wikiParentIsBelow reports whether the candidate parent sits inside docID's
// own subtree, which is the one move that would detach the branch from the
// tree. path_ids is the ancestor chain the server maintains on every page, so
// the answer is a scan of a short slice rather than a walk upward.
func wikiParentIsBelow(parent *models.WikiDocument, docID uuid.UUID) bool {
	for _, ancestorID := range parent.PathIDs {
		if ancestorID == docID {
			return true
		}
	}
	return false
}
