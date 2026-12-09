package resolver

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"github.com/logoscore/logos-core/core/pkg/wikimd"
)

// MarkdownWriter writes Markdown into a page's live room, as an edit of
// whoever asks. Satisfied by *wiki.HocuspocusClient (MCP's wiki tools write
// through it too).
type MarkdownWriter interface {
	ApplyMarkdown(ctx context.Context, documentID, markdown string, mode wiki.ApplyMode, userID string) (wiki.ApplyMarkdownResult, error)
	EditMarkdown(ctx context.Context, documentID, oldText, newText string, replaceAll bool, userID string) (wiki.EditMarkdownResult, error)
}

// SetWikiDocumentContent writes a page's body from Markdown (the GraphQL
// form of MCP's update_wiki_document and add_wiki_section).
func (r *wikiDocumentResolver) SetWikiDocumentContent(ctx context.Context, id, markdown string, mode model.WikiContentMode) (*models.WikiDocument, error) {
	doc, err := r.writableProse(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkPageMarkdown(markdown); err != nil {
		return nil, err
	}
	applyMode := map[model.WikiContentMode]wiki.ApplyMode{
		model.WikiContentModeReplace: wiki.ApplyReplace,
		model.WikiContentModeAppend:  wiki.ApplyAppend,
		model.WikiContentModePrepend: wiki.ApplyPrepend,
	}[mode]
	if applyMode == "" {
		return nil, apierr.BadInput("mode is REPLACE, APPEND or PREPEND")
	}
	_, err = r.writer.ApplyMarkdown(ctx, doc.DocumentID.String(), markdown, applyMode, gqlctx.AuthFromContext(ctx).UserID)
	if err != nil {
		return nil, writeError(err)
	}
	return r.reread(ctx, doc)
}

// EditWikiDocumentContent replaces an exact snippet of a page's Markdown
// (MCP's edit_wiki_document).
func (r *wikiDocumentResolver) EditWikiDocumentContent(ctx context.Context, id, oldText, newText string, replaceAll *bool) (*model.WikiContentEdit, error) {
	if oldText == "" {
		return nil, apierr.BadInput("oldText is the snippet to replace: to add to a page use setWikiDocumentContent with APPEND")
	}
	if oldText == newText {
		return nil, apierr.BadInput("oldText and newText are the same")
	}
	doc, err := r.writableProse(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := checkPageMarkdown(newText); err != nil {
		return nil, err
	}
	result, err := r.writer.EditMarkdown(ctx, doc.DocumentID.String(), oldText, newText, replaceAll != nil && *replaceAll,
		gqlctx.AuthFromContext(ctx).UserID)
	var noMatch *wiki.EditNoMatchError
	var ambiguous *wiki.EditAmbiguousError
	switch {
	case errors.As(err, &noMatch):
		return nil, apierr.NotFound("oldText is not on the page: %s", noMatch.Diagnosis)
	case errors.As(err, &ambiguous):
		return nil, apierr.Conflict("oldText is on the page %d times: give more of it, or replaceAll", ambiguous.Matches)
	case err != nil:
		return nil, writeError(err)
	}
	updated, err := r.reread(ctx, doc)
	if err != nil {
		return nil, err
	}
	return &model.WikiContentEdit{Document: updated, Replacements: result.Replacements}, nil
}

// writableProse is the page of id, for an operator to write Markdown into:
// not in the trash, not a drawing, with the room's service there.
func (r *wikiDocumentResolver) writableProse(ctx context.Context, id string) (*models.WikiDocument, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, apierr.BadInput("invalid document id")
	}
	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		if apierr.IsNotFound(err) {
			return nil, apierr.NotFound("no such document")
		}
		return nil, apierr.Internal("internal error", err)
	}
	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}
	switch {
	case doc.DeletedAt != nil:
		return nil, apierr.Conflict("the document is in the trash: restore it first")
	case doc.Kind.IsDrawing():
		return nil, apierr.BadInput("%q is a drawing: it has no Markdown body", doc.Title)
	case r.writer == nil:
		return nil, apierr.Internal("wiki writing is unavailable: the collaboration service is not configured", nil)
	}
	return &doc, nil
}

// checkPageMarkdown refuses a body the page could not take as written: over
// the size a page holds, or with a credential block or a logos:// link the
// page's parser would turn into something else.
func checkPageMarkdown(markdown string) error {
	if len(markdown) > wiki.MaxMarkdownBytes {
		return apierr.New(apierr.CodeTooLarge, "a page's Markdown is 1 MiB at most: attach a larger text as a file")
	}
	if p := wikimd.Check(markdown); p != nil {
		return apierr.BadInput("%s", p.Error())
	}
	return nil
}

func writeError(err error) error {
	if errors.Is(err, wiki.ErrMarkdownTooLarge) {
		return apierr.New(apierr.CodeTooLarge, "the page would be past 1 MiB of Markdown")
	}
	return apierr.Internal("failed to save the page", err)
}

func (r *wikiDocumentResolver) reread(ctx context.Context, doc *models.WikiDocument) (*models.WikiDocument, error) {
	updated, err := r.docRepo.FindByID(ctx, doc.DocumentID)
	if err != nil {
		return doc, nil //nolint:nilerr // the write went; the page as it was read is what there is
	}
	return &updated, nil
}
