package resolver

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/wiki"
)

type contentDocs struct {
	repository.IWikiDocumentRepository
	doc models.WikiDocument
}

func (f contentDocs) FindByID(context.Context, uuid.UUID) (models.WikiDocument, error) {
	return f.doc, nil
}

// recordingWriter keeps what it was asked to write, and answers editErr.
type recordingWriter struct {
	calls   []string
	editErr error
}

func (w *recordingWriter) ApplyMarkdown(_ context.Context, id, md string, mode wiki.ApplyMode, user string) (wiki.ApplyMarkdownResult, error) {
	w.calls = append(w.calls, string(mode)+":"+md+":"+user)
	return wiki.ApplyMarkdownResult{}, nil
}

func (w *recordingWriter) EditMarkdown(_ context.Context, id, oldText, newText string, all bool, user string) (wiki.EditMarkdownResult, error) {
	w.calls = append(w.calls, "edit:"+oldText+"->"+newText)
	return wiki.EditMarkdownResult{Replacements: 2}, w.editErr
}

func contentWorld(t *testing.T, doc models.WikiDocument, role models.OperationRole) (*wikiDocumentResolver, *recordingWriter, context.Context, string) {
	t.Helper()
	caller := uuid.New()
	w := &recordingWriter{}
	r := &wikiDocumentResolver{
		docRepo: contentDocs{doc: doc},
		operationRepo: &mockOpRepo{findByIDFn: func(context.Context, uuid.UUID) (models.Operation, error) {
			return memberOp(doc.OperationID, caller, role), nil
		}},
		writer: w,
	}
	return r, w, gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: caller.String()}), caller.String()
}

func apiCode(err error) string {
	code, _, _ := apierr.Classify(err)
	return code
}

// An operator writes a page's body through its room, in the mode asked, as
// themself; a viewer, a drawing, a page in the trash and a body the parser
// would mangle are refused, each with its code.
func TestSetWikiDocumentContent(t *testing.T) {
	doc := models.WikiDocument{DocumentID: uuid.New(), OperationID: uuid.New(), Title: "Notes"}
	r, w, ctx, caller := contentWorld(t, doc, models.OperationRoleOperator)
	if _, err := r.SetWikiDocumentContent(ctx, doc.DocumentID.String(), "# Hi", model.WikiContentModeAppend); err != nil {
		t.Fatal(err)
	}
	if len(w.calls) != 1 || w.calls[0] != "append:# Hi:"+caller {
		t.Fatalf("writes %v", w.calls)
	}
	for name, c := range map[string]struct {
		md   string
		code string
	}{
		"a link that is no chip": {"see [x](logos://op/1/wiki/2)", apierr.CodeBadInput},
		"a credential block":     {"```logos-credential\nnot json\n```", apierr.CodeBadInput},
		"over 1 MiB":             {strings.Repeat("a", wiki.MaxMarkdownBytes+1), apierr.CodeTooLarge},
	} {
		if _, err := r.SetWikiDocumentContent(ctx, doc.DocumentID.String(), c.md, model.WikiContentModeReplace); apiCode(err) != c.code {
			t.Errorf("%s: %v", name, err)
		}
	}
	viewer, _, vctx, _ := contentWorld(t, doc, models.OperationRoleViewer)
	if _, err := viewer.SetWikiDocumentContent(vctx, doc.DocumentID.String(), "x", model.WikiContentModeReplace); apiCode(err) != apierr.CodeForbidden {
		t.Errorf("a viewer: %v", err)
	}
	drawing := doc
	drawing.Kind = models.WikiDocumentKindDrawing
	dr, _, dctx, _ := contentWorld(t, drawing, models.OperationRoleOperator)
	if _, err := dr.SetWikiDocumentContent(dctx, doc.DocumentID.String(), "x", model.WikiContentModeReplace); apiCode(err) != apierr.CodeBadInput {
		t.Errorf("a drawing: %v", err)
	}
	trashed := doc
	now := doc.CreateAt
	trashed.DeletedAt = &now
	tr, _, tctx, _ := contentWorld(t, trashed, models.OperationRoleOperator)
	if _, err := tr.SetWikiDocumentContent(tctx, doc.DocumentID.String(), "x", model.WikiContentModeReplace); apiCode(err) != apierr.CodeConflict {
		t.Errorf("in the trash: %v", err)
	}
	if len(w.calls) != 1 {
		t.Fatalf("a refused write went: %v", w.calls)
	}
}

// An edit replaces a snippet; one that is nowhere is NOT_FOUND, one in
// several places CONFLICT.
func TestEditWikiDocumentContent(t *testing.T) {
	doc := models.WikiDocument{DocumentID: uuid.New(), OperationID: uuid.New(), Title: "Notes"}
	r, w, ctx, _ := contentWorld(t, doc, models.OperationRoleOperator)
	got, err := r.EditWikiDocumentContent(ctx, doc.DocumentID.String(), "old", "new", nil)
	if err != nil || got.Replacements != 2 || w.calls[0] != "edit:old->new" {
		t.Fatalf("%+v %v %v", got, err, w.calls)
	}
	for _, c := range []struct {
		err  error
		code string
	}{
		{&wiki.EditNoMatchError{Diagnosis: "the list markers differ"}, apierr.CodeNotFound},
		{&wiki.EditAmbiguousError{Matches: 3}, apierr.CodeConflict},
		{errors.New("sidecar down"), apierr.CodeInternal},
	} {
		w.editErr = c.err
		if _, err := r.EditWikiDocumentContent(ctx, doc.DocumentID.String(), "old", "new", nil); apiCode(err) != c.code {
			t.Errorf("%v: %v", c.err, err)
		}
	}
	if _, err := r.EditWikiDocumentContent(ctx, doc.DocumentID.String(), "", "x", nil); apiCode(err) != apierr.CodeBadInput {
		t.Errorf("no oldText: %v", err)
	}
}
