package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Resources let an agent cite a wiki page or a host by URI instead of spending
// a tool call to fetch it, and let a client attach one to a conversation
// directly. They read through exactly the same authorization as the tools —
// a resource URI is not a way around the scope list or the role ceiling.
const (
	opResourceScheme       = "logos://op/"
	focusResourceURI       = "logos://session/focus"
	guideResourceURI       = "logos://guide"
	resourceMIMEText       = "text/markdown"
	resourceMIMEJSON       = "application/json"
	resourceMIMEPlain      = "text/plain"
	wikiResourceSegment    = "/wiki/"
	machineResourceSegment = "/machine/"
)

func registerResources(s *Server) {
	s.server.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:        "wiki-page",
		Title:       "Wiki page",
		URITemplate: "logos://op/{operationId}/wiki/{documentId}",
		Description: "A wiki page's Markdown body. Same access rules as get_wiki_document.",
		MIMEType:    resourceMIMEText,
	}, s.readResource)

	s.server.AddResourceTemplate(&mcp.ResourceTemplate{
		Name:        "machine",
		Title:       "Machine",
		URITemplate: "logos://op/{operationId}/machine/{machineId}",
		Description: "One machine with its interfaces, routes and recorded logins, as JSON.",
		MIMEType:    resourceMIMEJSON,
	}, s.readResource)

	s.server.AddResource(&mcp.Resource{
		Name:  "logos-guide",
		Title: "How to work in Logos",
		URI:   guideResourceURI,
		Description: "The data model, the conduct rules and a tool index. Read this first " +
			"if you have not worked here before; it points at the per-job guides.",
		MIMEType: resourceMIMEText,
	}, s.readResource)

	// The other skills of the series, for a client without skills: each one's
	// rules and tool index, as the base's is at logos://guide.
	for _, sk := range builtinSkills[1:] {
		s.server.AddResource(&mcp.Resource{
			Name:        "logos-guide-" + sk.Name,
			Title:       "Skill: " + sk.Name,
			URI:         guideResourceURI + "/" + sk.Name,
			Description: sk.Description,
			MIMEType:    resourceMIMEText,
		}, s.readResource)
	}

	for _, g := range referenceGuides {
		s.server.AddResource(&mcp.Resource{
			Name:        "logos-guide-" + g.Name,
			Title:       "Guide: " + g.Summary,
			URI:         guideResourceURI + "/" + g.Name,
			Description: "How to work here: " + g.Summary + ".",
			MIMEType:    resourceMIMEText,
		}, s.readResource)
	}

	s.server.AddResource(&mcp.Resource{
		Name:        "operator-focus",
		Title:       "What the operator is looking at",
		URI:         focusResourceURI,
		Description: "The operator's current location in the app, or a note that they are away.",
		MIMEType:    resourceMIMEJSON,
	}, s.readResource)
}

// readResource dispatches every logos:// URI. One handler rather than three
// closures so the authorization path is impossible to skip for a new kind.
func (s *Server) readResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI

	if uri == guideResourceURI {
		// No authorization: the guide describes the tool surface, which the
		// caller can already enumerate, and contains nothing about any
		// operation. Gating it would only stop an agent learning how to
		// behave.
		return textResource(uri, resourceMIMEText, s.GuideText()), nil
	}
	if name, ok := strings.CutPrefix(uri, guideResourceURI+"/"); ok {
		if g, found := findReferenceGuide(name); found {
			return textResource(uri, resourceMIMEText, g.Content), nil
		}
		if sk, found := findBuiltinSkill(name); found && sk.Name != SkillName {
			return textResource(uri, resourceMIMEText, s.skillGuideText(sk)), nil
		}
		return nil, fmt.Errorf("unknown guide %q", uri)
	}

	// What is left reads the operator's data, so it is a call like any tool's:
	// rate limited, and recorded on the audit trail and the activity rail.
	// Read straight from here it was neither — a page read by URI left no
	// trace, and a loop over resources ran past the limit the tools keep.
	started := time.Now()
	var out *mcp.ReadResourceResult
	args := readResourceArgs{URI: uri}
	result, err := invoke(ctx, s, readResourceToolName, readTool, args,
		func(ctx context.Context, s *Server, _ readResourceArgs) (toolResult, error) {
			read, res, readErr := s.readOperationResource(ctx, uri)
			out = read
			return res, readErr
		})
	s.record(ctx, auditEntry{
		tool:     readResourceToolName,
		kind:     readTool,
		args:     args,
		result:   result,
		err:      err,
		duration: time.Since(started),
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// readResourceToolName is how a resource read appears in the audit trail and
// the activity rail.
const readResourceToolName = "read_resource"

// readResourceArgs is what the audit row records of a resource read.
type readResourceArgs struct {
	URI string `json:"uri"`
}

// readOperationResource reads the focus or a record by its URI.
func (s *Server) readOperationResource(ctx context.Context, uri string) (*mcp.ReadResourceResult, toolResult, error) {
	if uri == focusResourceURI {
		out, opID, err := s.readFocusResource(ctx, uri)
		return out, toolResult{OperationID: opID, Summary: "checked operator focus"}, err
	}

	opID, kind, id, err := parseLogosURI(uri)
	if err != nil {
		return nil, toolResult{}, err
	}
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleViewer); err != nil {
		return nil, toolResult{}, err
	}

	switch kind {
	case "wiki":
		doc, err := s.deps.WikiDocs.WikiDocument(ctx, id)
		if err != nil || doc.OperationID != opID {
			return nil, toolResult{}, fmt.Errorf("wiki page not found")
		}
		md := s.documentMarkdown(ctx, doc)
		body, truncated, shown := bodyWindow(md)
		if truncated {
			body += "\n\n" + continuationSentinel("get_wiki_document full:true", 0, shown, len(md))
		}
		return textResource(uri, resourceMIMEText, body),
			toolResult{OperationID: &opID, Summary: fmt.Sprintf("read wiki page %s", doc.Title)}, nil
	case "machine":
		machine, err := s.deps.Machines.Machine(ctx, id)
		if err != nil || machine.OperationID != opID {
			return nil, toolResult{}, fmt.Errorf("machine not found")
		}
		view, err := fittedMachineDetail(machine)
		if err != nil {
			return nil, toolResult{}, err
		}
		encoded, err := encodeResult(view)
		if err != nil {
			return nil, toolResult{}, fmt.Errorf("failed to encode machine: %w", err)
		}
		return textResource(uri, resourceMIMEJSON, string(encoded)),
			toolResult{OperationID: &opID, Summary: fmt.Sprintf("read machine %s", machine.Hostname)}, nil
	}

	return nil, toolResult{}, fmt.Errorf("unknown resource %q", uri)
}

func (s *Server) readFocusResource(ctx context.Context, uri string) (*mcp.ReadResourceResult, *uuid.UUID, error) {
	auth := gqlctx.AuthFromContext(ctx)
	current, ok := focus.Read(ctx, s.deps.Cache, auth.UserID)
	if !ok {
		return textResource(uri, resourceMIMEPlain,
			"The operator is not currently active in the app."), nil, nil
	}
	// The same view of it get_user_focus gives: nothing of an operation the
	// key may not read.
	visible, opID, withheld := s.scopedFocus(ctx, current)
	if withheld {
		return textResource(uri, resourceMIMEPlain,
			"The operator is active in an operation outside this key's scope."), nil, nil
	}
	encoded, err := json.Marshal(visible)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to encode focus: %w", err)
	}
	return textResource(uri, resourceMIMEJSON, string(encoded)), opID, nil
}

func textResource(uri, mime, text string) *mcp.ReadResourceResult {
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mime, Text: text}},
	}
}

// parseLogosURI splits logos://op/{operationId}/{kind}/{id}.
func parseLogosURI(uri string) (uuid.UUID, string, string, error) {
	if !strings.HasPrefix(uri, opResourceScheme) {
		return uuid.Nil, "", "", fmt.Errorf("unknown resource %q", uri)
	}
	rest := strings.TrimPrefix(uri, opResourceScheme)

	var kind, segment string
	switch {
	case strings.Contains(rest, wikiResourceSegment):
		kind, segment = "wiki", wikiResourceSegment
	case strings.Contains(rest, machineResourceSegment):
		kind, segment = "machine", machineResourceSegment
	default:
		return uuid.Nil, "", "", fmt.Errorf("unknown resource %q", uri)
	}

	opPart, idPart, found := strings.Cut(rest, segment)
	if !found || opPart == "" || idPart == "" {
		return uuid.Nil, "", "", fmt.Errorf("malformed resource uri %q", uri)
	}
	opID, err := uuid.Parse(opPart)
	if err != nil {
		return uuid.Nil, "", "", fmt.Errorf("malformed operation id in %q", uri)
	}
	return opID, kind, idPart, nil
}
