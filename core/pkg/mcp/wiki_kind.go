package mcp

import "github.com/logoscore/logos-core/core/pkg/models"

// Kind gating for the wiki tools.
//
// Every Markdown write funnels into the sidecar's apply-markdown route, which
// parses the body into a ProseMirror tree and writes it to the Y.js room's
// "default" fragment. A drawing page's body is an Excalidraw scene living in a
// different root key of that same room, so such a write does not fail — it
// quietly grows a prose document alongside the scene, and the next projection
// overwrites the page's indexed content with it. Nothing surfaces an error and
// the operator's canvas still looks right until the room is next re-hydrated.
//
// That is why these guards sit in front of the tools rather than inside the
// sidecar: by the time the bytes reach the room there is no longer anything
// distinguishing "an agent meant to write prose here" from a legitimate edit.

// requireProse refuses a page whose body is not Markdown.
//
// The refusal names the kind and points at the tool that does work, because an
// agent that gets a bare "not allowed" will usually retry the same call.
func requireProse(doc *models.WikiDocument, action string) error {
	if !doc.Kind.IsDrawing() {
		return nil
	}
	return refuse(
		"%q is a drawing, so it has no Markdown body to %s. "+
			"Use get_wiki_drawing to read it and draw_wiki_diagram to change it.",
		doc.Title, action)
}

// requireLive refuses a page in the trash, for the tools that change one.
//
// A trashed page still loads by id, so without this a write landed on it and
// was reported as done: the text changed on a page nobody can open, and the
// agent told the operator about an edit they could not find. Reads are left
// alone; looking at what is in the trash is how an agent helps decide
// whether to restore it.
func requireLive(doc *models.WikiDocument, action string) error {
	if doc.DeletedAt == nil {
		return nil
	}
	return refuse("%q is in the trash; an admin restores it before you can %s it.", doc.Title, action)
}

// requireDrawing refuses a page whose body is not a drawing. The mirror of
// requireProse, for the drawing tools.
func requireDrawing(doc *models.WikiDocument, action string) error {
	if doc.Kind.IsDrawing() {
		return nil
	}
	return refuse(
		"%q is a Markdown page, not a drawing, so there is no scene to %s. "+
			"Use edit_wiki_document to change its text, or get_wiki_document to read it.",
		doc.Title, action)
}
