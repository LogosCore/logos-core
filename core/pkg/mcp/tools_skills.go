package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/mcp/skillchangelog"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The registry is reachable over plain HTTP with the same agent key that
// authenticates the MCP endpoint. Bytes never travel through a tool result:
// a bundle base64'd into JSON would be read into the model's context on the
// way past, which is both expensive and pointless, since nothing in the
// conversation needs to see the zip.
const (
	skillDownloadPath = "/api/v1/mcp/skills/download"
	skillUploadPath   = "/api/v1/mcp/skills/upload"
)

type findSkillsArgs struct {
	Query string `json:"query,omitempty" jsonschema:"Match against name and description; omit to list everything."`
	Limit int    `json:"limit,omitempty"  jsonschema:"How many to return; default 25, max 50."`
}

type getSkillArgs struct {
	Name string `json:"name" jsonschema:"Skill name."`
}

// skillView is one skill in a listing.
type skillView struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Owner       string `json:"owner"`
	Version     int    `json:"version"`
	SizeBytes   int64  `json:"sizeBytes"`
	UpdatedAt   string `json:"updatedAt"`
	// Mine marks a skill published by the operator who owns this agent key,
	// which is also the only one this key may publish a new version of.
	Mine bool `json:"mine"`
	// BuiltIn marks the skill this server generates rather than one an
	// operator published. It is listed because an inventory that silently
	// omits a skill invites the reader to conclude it does not exist — which
	// is what kept happening — but it behaves differently enough to flag:
	// nobody owns it, it has no version history, and it is rebuilt from the
	// live tool registry on every download.
	BuiltIn bool `json:"builtIn,omitempty"`
}

// skillDetailView adds the history and the two things an agent needs in order
// to act: where to fetch the bundle, and where to send one.
type skillDetailView struct {
	skillView
	DownloadURL string             `json:"downloadUrl"`
	Versions    []skillVersionView `json:"versions,omitempty"`
	HowToUse    string             `json:"howToUse"`
	HowToUpdate string             `json:"howToUpdate,omitempty"`
}

type skillVersionView struct {
	Version    int    `json:"version"`
	UploadedAt string `json:"uploadedAt"`
	UploadedBy string `json:"uploadedBy"`
	SizeBytes  int64  `json:"sizeBytes"`
	Notes      string `json:"notes,omitempty"`
	// ViaAgent distinguishes an upload the operator made from one their agent
	// made for them.
	ViaAgent bool `json:"viaAgent,omitempty"`
}

func registerSkillTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "find_skills",
		Description: "Published skills on this server, plus the built-in (builtIn). Names and descriptions.",
	}, readTool, handleFindSkills)

	register(s, &mcp.Tool{
		Name:        "get_skill",
		Description: "One skill in full: version history and download URL.",
	}, readTool, handleGetSkill)
}

func handleFindSkills(ctx context.Context, s *Server, args findSkillsArgs) (toolResult, error) {
	if s.deps.Skills == nil {
		return toolResult{}, refuse("this server has no skill registry configured.")
	}
	all, err := s.deps.Skills.List(ctx)
	if err != nil {
		return toolResult{}, err
	}

	viewer := viewerID(ctx)
	matched := make([]skillView, 0, len(all)+len(builtinSkills))
	// First, because they are the ones every agent already has and the ones
	// a listing used to be silent about.
	for _, sk := range builtinSkills {
		if builtin, ok := builtinSkillView(sk, args.Query); ok {
			matched = append(matched, builtin)
		}
	}
	for _, skill := range all {
		if !matchesSkillQuery(skill, args.Query) {
			continue
		}
		matched = append(matched, toSkillView(skill, viewer))
	}

	limit := clampPageSize(args.Limit)
	var notes []string
	if len(matched) > limit {
		notes = append(notes, fmt.Sprintf(
			"Showing %d of %d skills. Narrow it with query.", limit, len(matched)))
		matched = matched[:limit]
	}
	if len(matched) == 0 {
		notes = append(notes, "Nobody has published a skill matching that yet.")
	}

	result, err := newPage(matched, "", notes...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: result, Summary: "listed published skills"}, nil
}

func handleGetSkill(ctx context.Context, s *Server, args getSkillArgs) (toolResult, error) {
	// Answered before the registry is consulted: the built-in has no row, and
	// a lookup would report the skill missing.
	if name := strings.ToLower(strings.TrimSpace(args.Name)); skills.IsReserved(name) {
		sk, ok := findBuiltinSkill(name)
		if !ok {
			return toolResult{}, refuseNotFound("no built-in skill %q: they are %s", name, builtinSkillNames())
		}
		return toolResult{
			Payload: builtinSkillDetail(sk),
			Summary: "read the built-in skill " + sk.Name,
		}, nil
	}
	if s.deps.Skills == nil {
		return toolResult{}, refuse("this server has no skill registry configured.")
	}
	skill, err := s.deps.Skills.Lookup(ctx, args.Name)
	if err != nil {
		return toolResult{}, asRefusal(err)
	}
	history, err := s.deps.Skills.Versions(ctx, skill.SkillID)
	if err != nil {
		return toolResult{}, err
	}

	viewer := viewerID(ctx)
	view := skillDetailView{
		skillView:   toSkillView(skill, viewer),
		DownloadURL: fmt.Sprintf("%s?name=%s", skillDownloadPath, skill.Name),
		HowToUse: fmt.Sprintf(
			"GET %s?name=%s with your agent key, unzip it into your skills directory, and start a new session so your client loads it.",
			skillDownloadPath, skill.Name),
	}
	for _, row := range history {
		view.Versions = append(view.Versions, skillVersionView{
			Version:    row.Version,
			UploadedAt: formatTime(row.CreateAt),
			UploadedBy: row.UploadedByName,
			SizeBytes:  row.SizeBytes,
			Notes:      row.Notes,
			ViaAgent:   row.ViaAgentKeyID != nil,
		})
	}
	if view.Mine {
		view.HowToUpdate = fmt.Sprintf(
			"POST multipart/form-data to %s with fields name=%s, file=<the zip>, and optionally description and notes. "+
				"Publishing adds a version and never overwrites an earlier one, though "+
				"its owner can remove the whole skill.",
			skillUploadPath, skill.Name)
	}

	return toolResult{Payload: view, Summary: fmt.Sprintf("read the skill %q", skill.Name)}, nil
}

func toSkillView(skill models.Skill, viewer string) skillView {
	return skillView{
		Name:        skill.Name,
		Description: skill.Description,
		Owner:       skill.OwnerUsername,
		Version:     skill.CurrentVersion,
		SizeBytes:   skill.SizeBytes,
		UpdatedAt:   formatTime(skill.UploadedAt),
		Mine:        viewer != "" && skill.OwnerUserID.String() == viewer,
	}
}

func matchesSkillQuery(skill models.Skill, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(skill.Name), q) ||
		strings.Contains(strings.ToLower(skill.Description), q) ||
		strings.Contains(strings.ToLower(skill.OwnerUsername), q)
}

// viewerID is the operator behind this call: for an agent, the key's owner.
func viewerID(ctx context.Context) string {
	return gqlctx.AuthFromContext(ctx).UserID
}

// asRefusal converts a registry policy failure into a refusal, so the model
// reads "that name belongs to someone else" as a decision to work around
// rather than a fault to retry.
//
// The service error is kept as the cause rather than flattened into a string:
// the audit row wants to call this a refusal, and the HTTP layer wants the
// status the service chose. Wrapping gives both without a second code path.
func asRefusal(err error) error {
	var svcErr *skills.Error
	if errors.As(err, &svcErr) && svcErr.IsPolicy() {
		return refusal{err: svcErr}
	}
	return err
}

// builtinSkillView is a generated skill as a listing row, when the query
// admits it. Version is the release it would be rendered at right now, which
// is the only version there is: one for the whole series.
func builtinSkillView(sk builtinSkill, query string) (skillView, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q != "" &&
		!strings.Contains(sk.Name, q) &&
		!strings.Contains(strings.ToLower(sk.Description), q) {
		return skillView{}, false
	}
	return skillView{
		Name:        sk.Name,
		Description: sk.Description,
		Version:     skillchangelog.Current(),
		BuiltIn:     true,
	}, true
}

// builtinSkillNames lists the series, for a refusal that names them.
func builtinSkillNames() string {
	names := make([]string, len(builtinSkills))
	for i, sk := range builtinSkills {
		names[i] = sk.Name
	}
	return strings.Join(names, ", ")
}

// builtinSkillDetail is get_skill for a generated skill.
//
// No version history: it is rendered from the live tool registry on every
// download, so an older release cannot be reproduced and listing the numbers
// would imply they could be fetched.
func builtinSkillDetail(sk builtinSkill) skillDetailView {
	view, _ := builtinSkillView(sk, "")
	how := fmt.Sprintf(
		"GET %s?name=%s with your agent key and unzip it into the operator's skills directory", skillDownloadPath, sk.Name)
	if sk.Name == SkillName {
		how += " (it holds the whole series: " + builtinSkillNames() + ")"
	}
	return skillDetailView{
		skillView:   view,
		DownloadURL: fmt.Sprintf("%s?name=%s", skillDownloadPath, sk.Name),
		HowToUse: how + ", then tell them to start a new session so their client loads it. It cannot be loaded " +
			"into this session: the skills you are reading were loaded when this one began.",
	}
}
