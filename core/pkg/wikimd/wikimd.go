// Package wikimd checks Markdown on its way into a wiki page for what the
// page's parser would silently turn into something else: a credential
// block it cannot read (left as a code block), a logos:// link that is not
// a reference chip (left as dead text). Every writer of Markdown (MCP's
// tools, GraphQL's content mutations) refuses these before the write, in
// its own words (Problem's Kind says which).
package wikimd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// CredentialFenceInfo is a credential block's info string. It must stay in
// step with the hocuspocus serializer.
const CredentialFenceInfo = "logos-credential"

// ReferenceLinkScheme is the scheme reference chips and MCP's resource URIs
// share. It must stay in step with REFERENCE_LINK_SCHEME in
// hocuspocus/src/markdown-serializer.ts.
const ReferenceLinkScheme = "logos://"

// ChipSegments are the path segments the sidecar lowers into chips, mapped
// to their label. Must stay in step with REFERENCE_CHIP_KINDS in
// hocuspocus/src/markdown-serializer.ts.
var ChipSegments = map[string]string{
	"doc":     "page",
	"machine": "machine",
	"hash":    "hash",
}

// resourceRoots are the first segments of MCP's resource URIs: how an
// agent reads a record, never a link on a page.
var resourceRoots = map[string]bool{
	"op":      true,
	"guide":   true,
	"session": true,
}

// logosURI matches a logos:// URI wherever it sits — inside a markdown link
// target or bare in prose. The excluded bytes are what closes a link, a
// sentence or a code span around one.
var logosURI = regexp.MustCompile("logos://[^\\s)\\]}>\"'`]*")

// Kind is what a Problem is.
type Kind int

const (
	// CredentialNotJSON: a credential block whose body is not JSON.
	CredentialNotJSON Kind = iota + 1
	// CredentialNoID: a credential block with no string "id".
	CredentialNoID
	// ChipNoID: a chip link with no id (logos://host/).
	ChipNoID
	// ChipBadID: a chip link whose id is not a full uuid.
	ChipBadID
	// CredentialLink: logos://credential/..., which is a block, not a link.
	CredentialLink
	// ResourceURI: an MCP resource address (logos://op/..., guide, session).
	ResourceURI
	// NotAChip: any other logos:// link.
	NotAChip
)

// Problem is what is wrong with a body: its Kind, the URI it is about (for
// a link), the chip's segment and label.
type Problem struct {
	Kind    Kind
	URI     string
	Segment string
	Label   string
}

// CredentialShape is how a credential block is written.
const CredentialShape = "```" + CredentialFenceInfo + "\n{\"id\": \"<credential-uuid>\"}\n```"

func (p *Problem) Error() string {
	switch p.Kind {
	case CredentialNotJSON:
		return "a " + CredentialFenceInfo + " block's body is not JSON, so it would show as a code block: write it as " + CredentialShape
	case CredentialNoID:
		return "a " + CredentialFenceInfo + " block needs an \"id\" holding the credential's uuid as a string: write it as " + CredentialShape
	case ChipNoID:
		return fmt.Sprintf("%s has no id: write it as logos://%s/<uuid>", p.URI, p.Segment)
	case ChipBadID:
		return fmt.Sprintf("%s does not name a %s: the id is the record's full uuid", p.URI, p.Label)
	case CredentialLink:
		return fmt.Sprintf("%s is no link: a credential is a block, %s", p.URI, CredentialShape)
	case ResourceURI:
		return fmt.Sprintf("%s is an MCP resource address, not a link: link a page as [page](logos://doc/<id>)", p.URI)
	}
	return fmt.Sprintf("%s is not a reference: [page](logos://doc/<id>), [machine](logos://machine/<id>) and [hash](logos://hash/<id>) are; quote it in backticks to write about it", p.URI)
}

// Check is the first problem of a body (credential blocks, then links),
// nil for none.
func Check(markdown string) *Problem {
	if p := CheckCredentialFences(markdown); p != nil {
		return p
	}
	return CheckReferenceLinks(markdown)
}

// CheckCredentialFences is the first credential block the parser would not
// read.
//
// Fence tracking rather than a regex, so an example of the syntax wrapped
// in a longer ```` fence — which is how the guides show it — is content,
// not a fence to validate.
func CheckCredentialFences(markdown string) *Problem {
	var openDelim string
	var info string
	var body strings.Builder

	finish := func() *Problem {
		if info != CredentialFenceInfo {
			return nil
		}
		return checkCredentialBody(body.String())
	}

	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		delim := LeadingFenceDelimiter(trimmed)

		if openDelim == "" {
			if delim == "" {
				continue
			}
			openDelim = delim
			info = strings.TrimSpace(trimmed[len(delim):])
			body.Reset()
			continue
		}

		// Inside a fence. A closing fence is the same character, at least as
		// long, and carries no info string; anything else is content.
		if delim != "" && delim[0] == openDelim[0] && len(delim) >= len(openDelim) &&
			strings.TrimSpace(trimmed[len(delim):]) == "" {
			if p := finish(); p != nil {
				return p
			}
			openDelim, info = "", ""
			continue
		}
		body.WriteString(line)
		body.WriteString("\n")
	}

	// An unterminated fence closes at the end of the document, the same way
	// CommonMark closes it.
	if openDelim != "" {
		return finish()
	}
	return nil
}

// checkCredentialBody applies the parser's own rule: the body is JSON with
// a non-empty string id.
func checkCredentialBody(body string) *Problem {
	var payload struct {
		ID any `json:"id"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(body)), &payload); err != nil {
		return &Problem{Kind: CredentialNotJSON}
	}
	if id, ok := payload.ID.(string); !ok || id == "" {
		return &Problem{Kind: CredentialNoID}
	}
	return nil
}

// CheckReferenceLinks is the first logos:// link that would not render as
// a reference chip. Code is skipped, fenced blocks and inline spans: a
// page explaining the scheme is content, and quoting a URI is the escape.
func CheckReferenceLinks(markdown string) *Problem {
	var openDelim string

	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		delim := LeadingFenceDelimiter(trimmed)

		if openDelim == "" {
			if delim != "" {
				openDelim = delim
				continue
			}
			for _, uri := range logosURI.FindAllString(StripInlineCode(line), -1) {
				if p := checkReferenceLink(uri); p != nil {
					return p
				}
			}
			continue
		}

		// Inside a fence: a closing fence is the same character, at least as
		// long, and carries no info string. Everything else is content.
		if delim != "" && delim[0] == openDelim[0] && len(delim) >= len(openDelim) &&
			strings.TrimSpace(trimmed[len(delim):]) == "" {
			openDelim = ""
		}
	}
	return nil
}

func checkReferenceLink(uri string) *Problem {
	rest := strings.TrimPrefix(uri, ReferenceLinkScheme)
	segment, id, _ := strings.Cut(rest, "/")
	if label, ok := ChipSegments[segment]; ok {
		switch {
		case isCanonicalUUID(id):
			return nil
		case id == "":
			return &Problem{Kind: ChipNoID, URI: uri, Segment: segment, Label: label}
		}
		return &Problem{Kind: ChipBadID, URI: uri, Segment: segment, Label: label}
	}
	switch {
	case segment == "credential":
		return &Problem{Kind: CredentialLink, URI: uri, Segment: segment}
	case resourceRoots[segment]:
		return &Problem{Kind: ResourceURI, URI: uri, Segment: segment}
	}
	return &Problem{Kind: NotAChip, URI: uri, Segment: segment}
}

// isCanonicalUUID reports whether id is a uuid in the 36-character dashed
// form.
//
// The stricter of the two readers decides this. The sidecar's parser accepts
// any non-empty id and makes a chip out of it, but the export rewriter's
// pattern in wikitransfer/markdown/references.go matches only the 36-char
// form — so a uuid written any other way would render in the app and then
// survive an export as a raw logos:// link in someone else's markdown.
func isCanonicalUUID(id string) bool {
	if len(id) != 36 {
		return false
	}
	_, err := uuid.Parse(id)
	return err == nil
}

// StripInlineCode blanks the contents of inline code spans so a URI quoted in
// backticks is not read as a link. Returns a string of the same length, which
// keeps the result usable for anything that reports an offset later.
func StripInlineCode(line string) string {
	out := []byte(line)
	i := 0
	for i < len(out) {
		if out[i] != '`' {
			i++
			continue
		}
		open := i
		for i < len(out) && out[i] == '`' {
			i++
		}
		runLen := i - open
		// A closing run is the same length; an unmatched opener is literal
		// text and the rest of the line stays visible.
		for j := i; j < len(out); j++ {
			if out[j] != '`' {
				continue
			}
			end := j
			for end < len(out) && out[end] == '`' {
				end++
			}
			if end-j != runLen {
				j = end - 1
				continue
			}
			for k := i; k < j; k++ {
				out[k] = ' '
			}
			i = end
			break
		}
		if i == open+runLen {
			// No closing run: nothing on this line is code.
			break
		}
	}
	return string(out)
}

// LeadingFenceDelimiter returns the run of backticks or tildes opening or
// closing a fence on this line, or "" when the line is not a fence.
func LeadingFenceDelimiter(line string) string {
	if len(line) < 3 {
		return ""
	}
	marker := line[0]
	if marker != '`' && marker != '~' {
		return ""
	}
	n := 0
	for n < len(line) && line[n] == marker {
		n++
	}
	if n < 3 {
		return ""
	}
	// A backtick info-string may not itself contain a backtick (CommonMark),
	// which is what keeps inline code from opening a fence.
	if marker == '`' && strings.Contains(line[n:], "`") {
		return ""
	}
	return line[:n]
}

// ImageMarkdown is the line that shows an uploaded image on a page: alt
// text, its URL, its size when known (the editor keeps it).
func ImageMarkdown(alt, url string, width, height int) string {
	alt = strings.NewReplacer("[", "\\[", "]", "\\]").Replace(alt)
	if width > 0 && height > 0 {
		return fmt.Sprintf("![%s](%s \" =%dx%d\")", alt, url, width, height)
	}
	return fmt.Sprintf("![%s](%s)", alt, url)
}

// AttachmentMarkdown is the line that shows an uploaded file as an
// attachment card: `[name size](/api/v1/wiki/files/<id>)`, the shape the
// parser lifts into a file block (brackets in the name escaped).
func AttachmentMarkdown(id, filename string, sizeBytes int64) string {
	label := strings.NewReplacer("[", "\\[", "]", "\\]").Replace(filename)
	return fmt.Sprintf("[%s %d](/api/v1/wiki/files/%s)", label, sizeBytes, id)
}
