package mcp

import (
	"archive/zip"
	_ "embed"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"text/template"

	"github.com/logoscore/logos-core/core/pkg/mcp/skillchangelog"
)

// The prose lives in real markdown files rather than Go string literals: it is
// documentation, it is edited far more often than the code around it, and
// markdown full of backticks cannot be written as a Go raw string at all.
var (
	//go:embed skillassets/SKILL.md.tmpl
	skillTemplateSource string
	//go:embed skillassets/SKILL-minions.md.tmpl
	minionsTemplateSource string
	//go:embed skillassets/SKILL-builds.md.tmpl
	buildsTemplateSource string
	//go:embed skillassets/structure.md
	structureMD string
	//go:embed skillassets/wiki.md
	wikiMD string
	//go:embed skillassets/findings.md
	findingsMD string
	//go:embed skillassets/tasks.md
	tasksMD string
	//go:embed skillassets/drawings.md
	drawingsMD string
	//go:embed skillassets/attachments.md
	attachmentsMD string
	//go:embed skillassets/icons.md
	iconsMD string
	//go:embed skillassets/skills.md
	skillsMD string
	//go:embed skillassets/commands.md
	commandsMD string
	//go:embed skillassets/builds.md
	buildsMD string
	//go:embed skillassets/targets.md
	targetsMD string
	//go:embed skillassets/distributions.md
	distributionsMD string

	skillTemplate   = template.Must(template.New("skill").Parse(skillTemplateSource))
	minionsTemplate = template.Must(template.New("skill-minions").Parse(minionsTemplateSource))
	buildsTemplate  = template.Must(template.New("skill-builds").Parse(buildsTemplateSource))
)

// referenceGuide is one on-demand reference file. The same text ships as
// reference/<Name>.md in the skill and as the resource logos://guide/<Name>,
// so a client without a skill mechanism can still load one job's guidance
// without paying for all of them.
type referenceGuide struct {
	Name    string
	Summary string
	Content string
}

// referenceGuides lists the split reference files. One file per job rather
// than one workflows file: progressive disclosure only works at file
// granularity, and an agent that wants "how do I edit a page" should not have
// to load the icon palette to find out.
var referenceGuides = []referenceGuide{
	{"structure", "one subject per page, placed in the tree", structureMD},
	{"wiki", "reading, editing and templating pages", wikiMD},
	{"findings", "recording machines, credentials and hashes", findingsMD},
	{"commands", "reading a session's results, and giving its minion commands", commandsMD},
	{"builds", "channel endpoints, and building a minion from its target to its artifact", buildsMD},
	{"targets", "where core reaches the minions it calls: reading targets, and calling, moving or removing one", targetsMD},
	{"distributions", "the files the operation keeps, and the strategies a channel hands them out by", distributionsMD},
	{"tasks", "proposing, linking and closing tasks", tasksMD},
	{"drawings", "reading and editing a page's canvas", drawingsMD},
	{"attachments", "reading and adding files on a page", attachmentsMD},
	{"icons", "when and how to give a page an icon", iconsMD},
	{"skills", "finding, installing and publishing skills", skillsMD},
}

// findReferenceGuide returns the guide with that name.
func findReferenceGuide(name string) (referenceGuide, bool) {
	for _, g := range referenceGuides {
		if g.Name == name {
			return g, true
		}
	}
	return referenceGuide{}, false
}

// builtinSkill is one of the generated skills. They are a series: one
// download holds them all, one release number versions them, and each
// carries its own SKILL.md, its own tool index (its groups of toolGroups)
// and its own reference guides.
//
// A series rather than one skill: the minion work had grown into a skill
// shaped for records, its description named none of it, and the rules for
// acting on someone's machine sat deep in a reference file an agent might
// never open. Each skill's description now says when it applies, and its
// SKILL.md opens with its own rules. The base keeps its name: renaming it
// would orphan every installed copy.
type builtinSkill struct {
	Name string
	// Description is the one line that stays in the agent's context
	// permanently. It has to say both what the skill covers and when to
	// reach for it, because that sentence alone decides whether the rest is
	// ever loaded.
	Description string
	Template    *template.Template
	// Groups are the toolGroups titles its tools.md lists.
	Groups []string
	// Guides are the referenceGuides it ships as reference/<name>.md.
	Guides []string
}

// orientationGroup is in every skill's index: where an agent starts.
const orientationGroup = "Orientation"

var builtinSkills = []builtinSkill{
	{
		Name: SkillName,
		Description: "Work an operation in Logos through its MCP tools: the wiki, tasks, machines, credentials, " +
			"hashes and the timeline, and the house rules for all of it. Use when connected to a Logos MCP " +
			"endpoint or when the user mentions an operation; logos-minions and logos-builds cover minions and builds.",
		Template: skillTemplate,
		Groups: []string{orientationGroup, "Machines and the network", "Credentials", "Hashes", "Tasks", "Wiki",
			"Timeline", "Skills"},
		Guides: []string{"structure", "wiki", "findings", "tasks", "drawings", "attachments", "icons", "skills"},
	},
	{
		Name: "logos-minions",
		Description: "Work a Logos operation's minions through its MCP tools: sessions, their commands and " +
			"results, files from targets, the file browser, recordings and tunnels. Use when the user asks to " +
			"run something on a target, read a command's output, fetch a file from one, or open a proxy.",
		Template: minionsTemplate,
		Groups: []string{orientationGroup, "Minion sessions", "Minion commands", "Files from minions", "File browser",
			"Recordings", "Tunnels"},
		Guides: []string{"commands"},
	},
	{
		Name: "logos-builds",
		Description: "Prepare minions in a Logos operation through its MCP tools: channel endpoints, builds and " +
			"their artifacts, the targets core calls, and the files the operation keeps and hands out by " +
			"distribution strategies. Use when the user asks to build a minion, add or call a target, or serve a file.",
		Template: buildsTemplate,
		Groups:   []string{orientationGroup, "Channel endpoints", "Builds", "Targets", "Kept files and distributions"},
		Guides:   []string{"builds", "targets", "distributions"},
	},
}

// findBuiltinSkill returns the generated skill of that name.
func findBuiltinSkill(name string) (builtinSkill, bool) {
	for _, sk := range builtinSkills {
		if sk.Name == name {
			return sk, true
		}
	}
	return builtinSkill{}, false
}

type skillTemplateData struct {
	Name        string
	Description string
	// Version is stamped into the frontmatter metadata so an operator can
	// read which release they have installed, and so the update prompt in
	// the app has something to compare against. The number comes from
	// package skillchangelog; the golden test keeps it honest.
	Version int
}

// Skill generation.
//
// An operator should not have to teach their agent this platform. The server
// knows its own tool surface, so it can hand out a skill that describes it —
// and because the skill is assembled from the live registry, the copy an
// operator installs always matches the server they are pointed at. A
// hand-written skill in a separate repository is stale the first time somebody
// adds a tool.
//
// The format is Anthropic's Agent Skills: a directory with SKILL.md carrying
// YAML frontmatter, plus reference files loaded only when the agent decides
// they are relevant. That progressive disclosure is the reason to ship a skill
// rather than a longer `instructions` string — the detail costs nothing until
// it is needed.
//
// A skill is client-side and cannot be pushed over MCP. What the server can do
// is make installing it one step and keep it correct.

// SkillName is the directory and frontmatter name. Stable: renaming it would
// orphan every installed copy.
const SkillName = "logos"

// SkillFile is one file in the generated bundle.
type SkillFile struct {
	Path    string
	Content string
}

// SkillBundle renders the whole series: each skill's SKILL.md, its tool
// index and its reference guides, under its own directory.
func (s *Server) SkillBundle() []SkillFile {
	var files []SkillFile
	for _, sk := range builtinSkills {
		files = append(files, s.skillFiles(sk)...)
	}
	return files
}

// skillFiles renders one skill of the series.
func (s *Server) skillFiles(sk builtinSkill) []SkillFile {
	groups, ungrouped := s.skillGroups(sk)
	files := []SkillFile{
		{Path: sk.Name + "/SKILL.md", Content: s.renderSkillMD(sk)},
		{Path: sk.Name + "/reference/tools.md", Content: renderToolsReference(groups, ungrouped)},
	}
	for _, name := range sk.Guides {
		if g, ok := findReferenceGuide(name); ok {
			files = append(files, SkillFile{Path: sk.Name + "/reference/" + g.Name + ".md", Content: g.Content})
		}
	}
	return files
}

// skillGroups is a skill's part of the tool index. Tools no group claims go
// in the base skill's, under "Other", where a test refuses them.
func (s *Server) skillGroups(sk builtinSkill) ([]renderedGroup, []toolDoc) {
	all, ungrouped := groupedTools(s.tools)
	var groups []renderedGroup
	for _, g := range all {
		if slices.Contains(sk.Groups, g.Title) {
			groups = append(groups, g)
		}
	}
	if sk.Name != SkillName {
		ungrouped = nil
	}
	return groups, ungrouped
}

// GuideText renders the core of the skill as one document, for clients that
// have no skill mechanism at all.
//
// A skill file is client-side: the operator installs it, and only Claude
// clients load it. An operator on any other MCP client would otherwise get
// nothing but the short instructions string — so the same guidance is offered
// as a resource they can pull on demand.
//
// Core only: the conduct rules and the tool index. The per-job references are
// separate resources (logos://guide/<name>), listed at the end, so a first
// read costs a few thousand tokens rather than everything the platform knows.
// The frontmatter is stripped: it exists so a skill runtime can decide whether
// to load the file, and whoever is reading this already decided.
func (s *Server) GuideText() string {
	base, _ := findBuiltinSkill(SkillName)
	return s.skillGuideText(base)
}

// skillGuideText is one skill of the series as a guide: its core and its
// tool index; the base's lists every guide, the other skills' cores first.
func (s *Server) skillGuideText(sk builtinSkill) string {
	groups, ungrouped := s.skillGroups(sk)

	var b strings.Builder
	b.WriteString(stripSkillOnly(stripFrontmatter(s.renderSkillSource(sk))))
	b.WriteString("\n\n---\n\n")
	b.WriteString(renderToolsReference(groups, ungrouped))
	b.WriteString("\n---\n\n## Further reading\n\nRead the resource that matches the job.\n\n")
	if sk.Name == SkillName {
		for _, other := range builtinSkills[1:] {
			fmt.Fprintf(&b, "- `%s/%s` — %s\n", guideResourceURI, other.Name, other.Description)
		}
	}
	for _, name := range sk.Guides {
		if g, ok := findReferenceGuide(name); ok {
			fmt.Fprintf(&b, "- `%s/%s` — %s.\n", guideResourceURI, g.Name, g.Summary)
		}
	}
	if sk.Name != SkillName {
		fmt.Fprintf(&b, "- `%s` — the model, the house rules, and recording what you find.\n", guideResourceURI)
	}
	return b.String()
}

// removeSkillOnlyMarkers deletes the marker lines, keeping what they wrap.
func removeSkillOnlyMarkers(doc string) string {
	doc = strings.ReplaceAll(doc, skillOnlyStart+"\n", "")
	doc = strings.ReplaceAll(doc, skillOnlyEnd+"\n", "")
	doc = strings.ReplaceAll(doc, skillOnlyStart, "")
	return strings.ReplaceAll(doc, skillOnlyEnd, "")
}

// skillOnly delimits passages that make sense only in the installed skill,
// where the reference files exist as sibling documents. In the flattened guide
// they would point at files the reader has no way to open.
const (
	skillOnlyStart = "<!-- skill-only:start -->"
	skillOnlyEnd   = "<!-- skill-only:end -->"
)

// stripSkillOnly removes every delimited passage. HTML comments because they
// are invisible wherever the skill itself is rendered.
func stripSkillOnly(doc string) string {
	for {
		start := strings.Index(doc, skillOnlyStart)
		if start < 0 {
			return doc
		}
		end := strings.Index(doc[start:], skillOnlyEnd)
		if end < 0 {
			// Unterminated: drop from the marker rather than leaving a
			// dangling instruction in a document that cannot honour it.
			return strings.TrimRight(doc[:start], "\n") + "\n"
		}
		doc = doc[:start] + doc[start+end+len(skillOnlyEnd):]
	}
}

// stripFrontmatter removes a leading YAML block, if there is one.
func stripFrontmatter(doc string) string {
	if !strings.HasPrefix(doc, "---\n") {
		return doc
	}
	end := strings.Index(doc[4:], "\n---\n")
	if end < 0 {
		return doc
	}
	return strings.TrimLeft(doc[4+end+len("\n---\n"):], "\n")
}

// SkillZip writes the whole series as a zip, ready to unpack into a skills
// directory: one directory each.
func (s *Server) SkillZip(w io.Writer) error {
	return writeSkillZip(w, s.SkillBundle())
}

// writeSkillZip writes files as a zip.
func writeSkillZip(w io.Writer, files []SkillFile) error {
	zw := zip.NewWriter(w)
	for _, file := range files {
		f, err := zw.Create(file.Path)
		if err != nil {
			return fmt.Errorf("create %s: %w", file.Path, err)
		}
		if _, err := io.WriteString(f, file.Content); err != nil {
			return fmt.Errorf("write %s: %w", file.Path, err)
		}
	}
	return zw.Close()
}

// renderSkillMD is the installed skill: the delimited content kept, the
// markers removed. An agent reads this file raw, so leftover plumbing is noise
// in its context.
func (s *Server) renderSkillMD(sk builtinSkill) string {
	return removeSkillOnlyMarkers(s.renderSkillSource(sk))
}

// renderSkillSource is the templated document with its markers intact. The two
// presentations both derive from it — one keeps the delimited passages, the
// other drops them — so neither can be built from the other's output.
func (s *Server) renderSkillSource(sk builtinSkill) string {
	var b strings.Builder
	if err := sk.Template.Execute(&b, skillTemplateData{
		Name:        sk.Name,
		Description: sk.Description,
		Version:     skillchangelog.Current(),
	}); err != nil {
		// Unreachable: the templates are embedded and parsed at init, so a
		// failure here would mean the binary shipped broken.
		return "---\nname: " + sk.Name + "\ndescription: " + sk.Description + "\n---\n"
	}
	return b.String()
}

// renderToolsReference is an index, not a second copy of the schema.
//
// The client already holds every tool's full description and argument schema
// and sends them on every turn; repeating the descriptions here meant an agent
// that opened the file paid for them twice. What the schema cannot carry is
// grouping and order, so that is what this file adds: one line per tool, under
// the heading an agent would look for it.
func renderToolsReference(groups []renderedGroup, ungrouped []toolDoc) string {
	var b strings.Builder

	b.WriteString(`# Tool index

Grouped by job. **(write)** tools change the operation; the rest only read.
Descriptions and arguments are in your tool schema.

`)

	for _, g := range groups {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", g.Title, g.Intro)
		for _, t := range g.Tools {
			b.WriteString(toolIndexLine(t))
		}
		b.WriteString("\n")
	}

	if len(ungrouped) > 0 {
		// Visible rather than dropped: a tool nobody filed is still a tool the
		// agent can call, and silently omitting it would be worse than an
		// untidy heading.
		b.WriteString("## Other\n\nNot yet grouped.\n\n")
		sort.Slice(ungrouped, func(i, j int) bool { return ungrouped[i].Name < ungrouped[j].Name })
		for _, t := range ungrouped {
			b.WriteString(toolIndexLine(t))
		}
	}

	return b.String()
}

// toolIndexLine is one tool in the index: its name and the write marker.
// Descriptions are already in the tool schema the client sends each turn,
// so echoing them here would be pure duplication.
func toolIndexLine(t toolDoc) string {
	marker := ""
	if t.Write {
		marker = " **(write)**"
	}
	return fmt.Sprintf("- `%s`%s\n", t.Name, marker)
}
