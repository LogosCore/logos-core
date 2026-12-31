package mcp

import "github.com/logoscore/logos-core/core/pkg/wikimd"

// Guarding the reference chip.
//
// `logos://` names two unrelated things and only one of them belongs in a
// page body:
//
//   - `[page](logos://doc/<id>)`, `[machine](logos://machine/<id>)` and
//     `[hash](logos://hash/<id>)` are reference chips. The sidecar's parser
//     lowers those three links into inline atoms, which render as a live chip
//     carrying the subject's current title and a link the operator can follow.
//   - `logos://guide`, `logos://session/focus` and
//     `logos://op/<op>/wiki/<doc>` are MCP resource URIs: addresses an agent
//     reads a record through. On a page they are inert text.
//
// The second kind reaches pages constantly, and not out of carelessness. It
// is what the resource surface hands out — an agent that has just read
// `logos://op/<op>/wiki/<doc>` has been given something that looks exactly
// like a link to that page, and the guides then tell it to link pages with
// `logos://`. The failure is silent in the way that matters: the write is
// accepted, the markdown reads back the way it was sent, and the operator
// finds a link that goes nowhere.
//
// So a logos:// link the renderer would not turn into a chip is refused
// before the write lands, naming the three that work. Same reasoning as a
// malformed credential fence, whose header tells the same story from the
// other direction: the contract is invisible from the tool schema, and a
// refusal an agent can read and correct beats a write that quietly did less
// than it claimed. See credential_fence.go.

// checkReferenceLinks refuses markdown carrying a logos:// link that would
// not render as a reference chip (wikimd finds it), in words for an agent:
// a resource URI it read off the resource surface gets "that is how you
// read, this is how you link" rather than "no such kind".
func checkReferenceLinks(markdown string) error {
	p := wikimd.CheckReferenceLinks(markdown)
	if p == nil {
		return nil
	}
	switch p.Kind {
	case wikimd.ChipNoID:
		return refuse(
			"%s has no id, so it renders as plain text rather than a %s chip. "+
				"Write it as logos://%s/<uuid>, with the id a tool returned.",
			p.URI, p.Label, p.Segment)
	case wikimd.ChipBadID:
		return refuse(
			"%s does not name a %s: the id has to be the full uuid a tool returned, not "+
				"a name or a fragment. A chip whose id resolves to nothing renders on the "+
				"page as a missing-record placeholder.",
			p.URI, p.Label)
	case wikimd.CredentialLink:
		return refuse(
			"a credential is a block, not a link: %s resolves to nothing and renders as "+
				"plain text. Fence it instead:\n\n%s\n\nTake the id from find_credentials "+
				"or get_credential.",
			p.URI, "```logos-credential\n{\"id\": \"<credential-uuid>\"}\n```")
	case wikimd.ResourceURI:
		return refuse(
			"%s is a resource address — it is how you read that record, not a link the "+
				"operator can follow, and on a page it renders as dead text. To link a "+
				"page use its chip, [page](logos://doc/<id>), with the uuid from "+
				"list_wiki_tree or search_wiki. Quote the URI in backticks if you meant "+
				"to write about it.",
			p.URI)
	}
	return refuse(
		"%s is not a reference chip. Three kinds render as one: "+
			"[page](logos://doc/<id>), [machine](logos://machine/<id>) and "+
			"[hash](logos://hash/<id>). A credential is a logos-credential block "+
			"instead; anything else has no chip, so name it in prose or link the page "+
			"that covers it. Quote the URI in backticks if you meant to write about it.",
		p.URI)
}
