package mcp

import (
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// create_wiki_document from a template took page_type, tags and status and
// dropped them: the page carried the template's own, and nothing said so, so
// an agent filing a finding from a template believed it typed and tagged. The
// guide says they are set on create, so they are: over the template's.
func TestCreateFromTemplate_SetsTheMetadataItWasGiven(t *testing.T) {
	w := newWikiWorld(t)
	tmpl := w.page(w.opA, "Finding template", nil)
	tmpl.IsTemplate = true
	tmpl.Tags = []string{"template-tag"}

	res, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
		OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(), Title: "SQLi in login",
		PageType: "Finding", Tags: []string{"web"}, Status: "draft",
	})
	if err != nil {
		t.Fatal(err)
	}
	view := res.Payload.(wikiDocView)
	if view.PageType != "Finding" || len(view.Tags) != 1 || view.Tags[0] != "web" || view.Status != "draft" {
		t.Fatalf("created %+v, want the page type, tags and status it was given", view)
	}

	// Without any, the template's stand and nothing more is written.
	w.docs.updates = nil
	if _, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
		OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(),
	}); err != nil {
		t.Fatal(err)
	}
	if len(w.docs.updates) != 0 {
		t.Fatalf("a plain instantiation was followed by an update: %+v", w.docs.updates)
	}

	// A status it could not set is refused before the page is made.
	w.docs.templated = nil
	_, err = handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
		OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(), Status: "final",
	})
	mustRefuse(t, err, "status")
	if len(w.docs.templated) != 0 {
		t.Fatal("the page was created before its status was refused")
	}
}

func TestCreateFromTemplate(t *testing.T) {
	t.Run("a template the key can read becomes a page", func(t *testing.T) {
		w := newWikiWorld(t)
		tmpl := w.page(w.opB, "Host template", nil) // viewer is enough to read it
		tmpl.IsTemplate = true

		res, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
			OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(), Title: "web01",
		})
		if err != nil {
			t.Fatal(err)
		}
		view := res.Payload.(wikiDocView)
		if view.Title != "web01" || *res.OperationID != w.opA {
			t.Fatalf("created %+v in %s", view, *res.OperationID)
		}
	})

	t.Run("a template in an operation the owner is not in is refused", func(t *testing.T) {
		w := newWikiWorld(t)
		tmpl := w.page(w.opC, "Secret template", nil)
		tmpl.IsTemplate = true

		_, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
			OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(),
		})
		mustRefuse(t, err, "not a member")
		if len(w.docs.templated) != 0 {
			t.Fatal("instantiated a template the key may not read")
		}
	})

	t.Run("a template outside the key's scope list is refused", func(t *testing.T) {
		w := newWikiWorld(t)
		tmpl := w.page(w.opB, "Template", nil)
		tmpl.IsTemplate = true
		ctx := w.ctxScoped(w.opA)

		_, err := handleCreateWikiDocument(ctx, w.server, createWikiDocumentArgs{
			OperationID: w.opA.String(), TemplateID: tmpl.DocumentID.String(),
		})
		mustRefuse(t, err, "not scoped")
	})

	t.Run("an ordinary page is not a template", func(t *testing.T) {
		w := newWikiWorld(t)
		plain := w.page(w.opA, "Notes", nil)
		_, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
			OperationID: w.opA.String(), TemplateID: plain.DocumentID.String(),
		})
		mustRefuse(t, err, "not a template")
	})

	t.Run("an unknown template is not found", func(t *testing.T) {
		w := newWikiWorld(t)
		_, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
			OperationID: w.opA.String(), TemplateID: uuid.NewString(),
		})
		mustRefuse(t, err, "template not found")
	})

	t.Run("the destination needs operator", func(t *testing.T) {
		w := newWikiWorld(t)
		tmpl := w.page(w.opA, "Template", nil)
		tmpl.IsTemplate = true
		_, err := handleCreateWikiDocument(w.ctx(), w.server, createWikiDocumentArgs{
			OperationID: w.opB.String(), TemplateID: tmpl.DocumentID.String(),
		})
		mustRefuse(t, err, "requires")
	})
}

func TestListWikiTemplates(t *testing.T) {
	w := newWikiWorld(t)
	own := w.page(w.opA, "Recon template", nil)
	own.IsTemplate = true
	w.page(w.opA, "Notes", nil)
	shared := w.page(models.PublicOperationID, "House template", nil)
	shared.IsTemplate = true

	res, err := handleListWikiTemplates(w.ctx(), w.server, listWikiTemplatesArgs{OperationID: w.opA.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := res.Payload.(page[wikiTemplateView])
	if got.Returned != 2 {
		t.Fatalf("listed %d templates, want the operation's and the shared one", got.Returned)
	}
	var sawShared bool
	for _, v := range got.Items {
		if v.Title == "House template" && v.Shared {
			sawShared = true
		}
	}
	if !sawShared {
		t.Fatalf("the Public template is missing or not marked shared: %+v", got.Items)
	}

	// Listing Public itself does not fold Public in twice.
	res, err = handleListWikiTemplates(w.ctx(), w.server, listWikiTemplatesArgs{OperationID: models.PublicOperationID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Payload.(page[wikiTemplateView]); got.Returned != 1 {
		t.Fatalf("Public listed %d templates, want 1", got.Returned)
	}

	// An operation with none, and Public with none, says so.
	empty := newWikiWorld(t)
	res, err = handleListWikiTemplates(empty.ctx(), empty.server, listWikiTemplatesArgs{OperationID: empty.opA.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Payload.(page[wikiTemplateView]); got.Returned != 0 || len(got.Notes) == 0 {
		t.Fatalf("an empty listing = %+v, want a note", got)
	}

	if _, err := handleListWikiTemplates(w.ctx(), w.server, listWikiTemplatesArgs{OperationID: w.opC.String()}); err == nil {
		t.Fatal("listed the templates of an operation the owner is not in")
	}
}

func TestSetWikiTemplate(t *testing.T) {
	w := newWikiWorld(t)
	doc := w.page(w.opA, "Checklist", nil)

	res, err := handleSetWikiTemplate(w.ctx(), w.server, setWikiTemplateArgs{DocumentID: doc.DocumentID.String(), IsTemplate: true})
	if err != nil {
		t.Fatal(err)
	}
	if !w.docs.flagged[doc.DocumentID.String()] || !res.Payload.(wikiDocView).IsTemplate {
		t.Fatal("the flag was not set")
	}
	if _, err := handleSetWikiTemplate(w.ctx(), w.server, setWikiTemplateArgs{DocumentID: doc.DocumentID.String()}); err != nil {
		t.Fatal(err)
	}
	if w.docs.flagged[doc.DocumentID.String()] {
		t.Fatal("the flag was not cleared")
	}

	viewerPage := w.page(w.opB, "Read-only", nil)
	_, err = handleSetWikiTemplate(w.ctx(), w.server, setWikiTemplateArgs{DocumentID: viewerPage.DocumentID.String(), IsTemplate: true})
	mustRefuse(t, err, "requires")
	if _, ok := w.docs.flagged[viewerPage.DocumentID.String()]; ok {
		t.Fatal("a viewer flagged a template")
	}
}
