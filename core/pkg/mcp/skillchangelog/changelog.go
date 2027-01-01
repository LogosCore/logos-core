// Package skillchangelog is the version history of the generated agent skill.
//
// The skill itself is rendered from the live tool registry (see package mcp),
// so it has no natural version: it is whatever the server is running. That is
// fine for correctness and useless for telling an operator their installed
// copy is stale. This package supplies the missing number — a hand-bumped
// sequence with a note for each step — and a golden test in package mcp makes
// forgetting to bump it a build failure.
//
// A leaf package rather than part of mcp because two sides need it: mcp stamps
// the version into the bundle, and the GraphQL layer serves the changelog and
// validates snoozes. mcp already depends on the resolvers, so the resolvers
// cannot depend on mcp.
package skillchangelog

import (
	"fmt"
	"time"
)

// Release is one entry in the history.
type Release struct {
	// Version is a plain counter, not semver. There is nothing for a minor or
	// patch to mean: the operator either has the current bundle or does not.
	Version int
	// Date is the release day in YYYY-MM-DD. Informational.
	Date string
	// Notes are what the operator reads in the update prompt: one line per
	// change, written for someone deciding whether to re-download now.
	Notes []string
}

// releases is the history, oldest first. Append a new entry whenever the
// rendered bundle changes: the golden test refuses a content change without
// one. Never edit or remove an entry that has shipped — installed copies carry
// its number.
var releases = []Release{
	{
		Version: 1,
		Date:    "2026-09-14",
		Notes: []string{
			"First versioned release. The skill now carries its version in the frontmatter, and the app will tell you when a newer one is available.",
		},
	},
	{
		Version: 2,
		Date:    "2026-09-14",
		Notes: []string{
			"Clarified task outcomes: SUCCESS and FAIL now describe what the engagement gained, not whether the task was finished. A cleanly completed lead that is refuted or fails is a FAIL.",
		},
	},
	{
		Version: 3,
		Date:    "2026-09-15",
		Notes: []string{
			"Checklist answers: multi-line output (command results, host lists, config excerpts) goes in a fenced code block, one line per line, so the operator reads it as written instead of as one run-together line.",
		},
	},
	{
		Version: 4,
		Date:    "2026-09-15",
		Notes: []string{
			"Wiki structure: one subject per page, placed in the tree (Infrastructure → subnet → host) with parent_id, instead of growing one page into a dump. Pages cannot be re-parented, so the parent is chosen at creation.",
		},
	},
	{
		Version: 5,
		Date:    "2026-09-15",
		Notes: []string{
			"Attachments: attach_text_to_wiki_document and list_wiki_attachments now return a ready `markdown` line; paste it alone in a paragraph to show the file as an attachment card, anywhere on the page including inside a checklist answer.",
		},
	},
	{
		Version: 6,
		Date:    "2026-09-15",
		Notes: []string{
			"New delete_wiki_document: moves a page to the trash, where an admin can restore it. A page with children needs with_children:true; templates are refused.",
		},
	},
	{
		Version: 7,
		Date:    "2026-09-15",
		Notes: []string{
			"Structure guide lists what the page UI already shows (breadcrumb, tree, sub-pages, backlinks, task links, table of contents) so agents stop writing Parent:, Back to, sub-page lists and other links that duplicate it.",
		},
	},
	{
		Version: 8,
		Date:    "2026-09-15",
		Notes: []string{
			"Attachment feedback: every wiki write reports attachmentCards and fileLinksNotPlaced (file links that stayed plain text), and list_wiki_attachments marks each file placed or not, so an agent can see and fix a link that did not become a card.",
		},
	},
	{
		Version: 9,
		Date:    "2026-09-15",
		Notes: []string{
			"New attach_file_to_wiki_document: binary files from base64, and with as:\"image\" a screenshot placed inline on the page. The result carries the markdown line to paste.",
		},
	},
	{
		Version: 10,
		Date:    "2026-09-15",
		Notes: []string{
			"POST /api/v1/mcp/upload: raw multipart upload with the agent token, the same action and result as attach_file_to_wiki_document without base64 overhead. Preferred for screenshots and binaries.",
		},
	},
	{
		Version: 11,
		Date:    "2026-09-15",
		Notes: []string{
			"Uploads place themselves on the page: attach_file_to_wiki_document and /mcp/upload add the image or card at the end (or start) of the page by default, and report placed:true. place:\"none\" keeps the old store-only behaviour; an unplaced image is garbage-collected.",
		},
	},
	{
		Version: 12,
		Date:    "2026-09-16",
		Notes: []string{
			"Skills operators publish to each other. New find_skills and get_skill list what is on the server and give you a download URL your agent key can fetch; POST a zip to /api/v1/mcp/skills/upload to publish one. A name belongs to whoever claimed it first, every version is kept, and skills.md covers installing and publishing — including reading a downloaded skill before following it, since nobody reviews them.",
		},
	},
	{
		Version: 13,
		Date:    "2026-09-16",
		Notes: []string{
			"New update_credential: correct a credential you or anyone else recorded. Send only the fields that change; keys, properties and tags replace the whole list when sent, and clear it when sent empty.",
			"is_valid is a yes or no with no \"untested\" in between, and the operator's view labels false as Invalid. A credential recorded before you try it therefore reads as broken, so set is_valid:true once you have actually used it.",
			"A published skill can now be removed outright by its owner, so an earlier version is no longer guaranteed to stay downloadable. Publishing still never overwrites one.",
		},
	},
	{
		Version: 14,
		Date:    "2026-09-16",
		Notes: []string{
			"Wiki pages hold facts, not process. Plans, attempts and what they led to go to the operator in the chat, never into a document; the page gets the finding once there is one. structure.md leads with this and shows what a process dump looks like so it is recognisable.",
			"Dropped from the brief, to make room and because each is covered elsewhere: the icon default (reference/icons.md), idempotency_key (a described field on every write tool) and the search_wiki snippet hint (reference/wiki.md).",
		},
	},
	{
		Version: 15,
		Date:    "2026-09-17",
		Notes: []string{
			"Read the URL and token for the HTTP endpoints out of your MCP client's config at the time of use, never from memory. A token belongs to one server, and a machine used on several projects has several.",
			"A 401 from /mcp/upload or the skills endpoints means a stale or foreign token, not a broken endpoint. Re-read the config and retry rather than falling back to content_base64.",
		},
	},
	{
		Version: 16,
		Date:    "2026-09-17",
		Notes: []string{
			"Evidence belongs in a fenced code block on the page, however many lines it runs to: command output, configs, logs. A code block reads inline and its text is searchable; an attachment is stored as bytes, so only its filename is indexed and nothing inside it can be found.",
			"attach_text_to_wiki_document is now for a real file format somebody would open on its own, or a dump so long it would bury the page. The previous wording sent all raw output to an attachment, which is why pages ended up carrying .txt files they did not need.",
		},
	},
	{
		Version: 17,
		Date:    "2026-09-17",
		Notes: []string{
			"move_wiki_document files a page under a different parent, taking everything below it; omit parent_id for the top level. Until now there was no way to reparent a page, so reorganising meant rebuilding pages under the new parent and trashing the originals, which threw away their history, their attachments and every link pointing at them.",
		},
	},
	{
		Version: 18,
		Date:    "2026-09-17",
		Notes: []string{
			"A new fact joins the section that already covers its kind. A port found on Shodan goes in the services table with the rest, not under a second heading named after the tool that found it: two sections on one subject mean the operator has to read both to know what the host runs. structure.md has the rule as \"where a fact goes\", next to where a page goes.",
			"add_wiki_section is for a subject the page does not cover yet. Its description said only that it appends without touching what is there, which read as an invitation to append.",
		},
	},
	{
		Version: 19,
		Date:    "2026-09-17",
		Notes: []string{
			"Any lucide icon name and any simple-icons brand slug is accepted, which is exactly what the operator's own icon picker offers. The validator previously knew only a 140-name house palette, so an agent asked to match an icon its operator had set was refused and had to settle for a near miss.",
			"A refused icon now means a misspelled or invented name, not a missing one: retry with the right spelling rather than choosing a different glyph. icons.md still names the house shortlist, now as the preference it is.",
		},
	},
	{
		Version: 20,
		Date:    "2026-09-17",
		Notes: []string{
			"Hosts have a description: what the machine is to the engagement, the domain controller holding the PKI role or the jump box the team pivots through. os is the fingerprint and nothing else. Agents were writing the role into os for want of anywhere else to put it, and the operator sorts and filters on that column, so a sentence in it sorted under nothing.",
			"find_hosts search covers the description as well as the hostname and OS.",
		},
	},
	{
		Version: 21,
		Date:    "2026-09-17",
		Notes: []string{
			"Logos is multiplayer: operators share an operation from their own computers, and your filesystem is not one of them. A page that says \"see /tmp/scan.txt for the full report\" has recorded nothing for anybody who reads it. Paste the content into the page or attach the file.",
			"structure.md carries the same premise where it says who reads a page: weeks later, on another machine, by somebody who was not there.",
		},
	},
	{
		Version: 22,
		Date:    "2026-09-18",
		Notes: []string{
			"A credential chip is a fence with the info-string logos-credential whose body is JSON carrying the id. The guides named the fence but never showed the body, so agents tried a bare uuid, then a logos://credential/ link that does not exist. findings.md now has the shape and the three near-misses; wiki.md says a credential is a block, not one of the logos:// chips.",
			"A malformed logos-credential fence is refused before the write lands, with the shape that works. It used to be accepted and rendered as an ordinary code block, with nothing anywhere saying the chip had not been made.",
			"The block cannot sit in a table cell, and no logos://credential/ link exists. Chips are hosts, hashes and pages only.",
		},
	},
	{
		Version: 23,
		Date:    "2026-09-18",
		Notes: []string{
			"A credential's validity is three-state: UNKNOWN, VALID, INVALID. The boolean it replaces could not say \"nobody has tried this yet\", so an untested credential was stored as false and the operator's list, which hides what does not work, hid it. create_credential and update_credential now take validity, and it defaults to UNKNOWN.",
			"find_credentials takes validity as a list of states to include, replacing valid_only. Omit it for everything.",
			"Existing credentials are migrated on deploy: a true becomes VALID, a false becomes UNKNOWN rather than INVALID, since the old guidance had agents set true the moment a credential worked and left everything untried on false.",
		},
	},
	{
		Version: 24,
		Date:    "2026-09-19",
		Notes: []string{
			"Do not stamp a wiki fact with when you collected it. A line like \"Collected 2026-09-19 from public sources\" is a sentence about the agent, not the subject, and it turns into a lie the first time somebody adds to the paragraph under it — which is what these pages are for. The page footer already records who last changed it and when.",
			"Dates still belong wherever the date is itself the fact: a certificate expiry, when a password was set. The timeline is unaffected; it is the engagement's history and dating it is the point.",
			"SKILL.md folds the local-paths rule and the dates rule into one: a page carries nothing that is true only on your machine or only today.",
		},
	},
	{
		Version: 25,
		Date:    "2026-09-19",
		Notes: []string{
			"Wiki pages can now be drawings as well as prose. A drawing page holds an Excalidraw canvas instead of Markdown, and get_wiki_drawing / edit_wiki_drawing are how you read and change one. Both work while the operator has the canvas open: an edit merges and appears on their screen as it lands, and `watchers` tells you whether anyone was looking.",
			"Read a drawing before editing it. Edits address shapes by id, and the ids come from get_wiki_drawing — an update or delete naming a shape that is not there changes nothing and says so rather than inventing it.",
			"Elements are Excalidraw's own shape, and only `type` is required: rectangle, ellipse, diamond, text, arrow, line, freedraw, image or frame. Position, size, colour and the rest are optional and filled in for you. Do not send seeds or version nonces.",
			"The Markdown tools refuse a drawing and the drawing tools refuse a prose page, in both cases naming the tool that does work. A drawing has no Markdown body, so get_wiki_document cannot read one and update_wiki_document must not be pointed at one.",
			"reference/drawings.md is the guide for all of this. SKILL.md lost a line of its own prose to make room for pointing at it, which is the trade: the always-on brief stays the size it was.",
		},
	},
	{
		Version: 26,
		Date:    "2026-09-19",
		Notes: []string{
			"A page listing now marks a drawing: rows in list_wiki_tree and search_wiki carry kind:\"drawing\". Rows without it are prose. Until now nothing told you which was which, so the only way to find out was to aim a tool at one and be refused.",
			"Put words on a shape with `label` rather than composing the text element yourself. Excalidraw models a labelled box as a shape plus a bound text, and the pair only holds if each names the other — `label` builds and wires both.",
			"Connect an arrow with `startBinding`/`endBinding`, each the id of a shape. An unbound arrow is decoration: it does not follow the shapes when they move, so a diagram that looked right falls apart the first time somebody edits it. This was the quiet failure in agent-drawn diagrams before now.",
			"get_wiki_drawing summarises a canvas over 120 shapes — counts by type plus every label — instead of listing all of it. The Markdown side has always done this at 8 KB; a canvas had no such backstop and could spend your whole context on one read.",
			"Creating a page with no body no longer reports watchers and attachment counts about a write that never happened.",
			"Draw when the operator asks for a drawing, and otherwise write the page. A drawing exists for them, not for you: a topology or an attack path is far faster for a person to read as a picture, while you read a canvas as a list of shapes and lose the prose you could have searched, quoted and edited precisely. Turning notes into a diagram uninvited hands the operator shapes when they wanted sentences.",
		},
	},
	{
		Version: 27,
		Date:    "2026-09-19",
		Notes: []string{
			"find_skills lists published skills only. The built-in logos skill is not among them and never will be: it is the one you are already running, generated from the live tool registry on every download, and installed by an operator rather than published. A listing without it is a complete listing, not a missing entry — and searching the registry for it now says so rather than returning nothing.",
			"The name is reserved, so nobody can publish a skill called logos or logos-anything. If you were about to report the built-in skill as missing from the registry, this is why it is not there.",
		},
	},
	{
		Version: 28,
		Date:    "2026-09-19",
		Notes: []string{
			"Superseding v27: the built-in logos skill IS in find_skills now, marked builtIn, alongside the published ones. Explaining an absence was the wrong fix — a listing that silently leaves something out invites the reader to conclude it does not exist, and twice it did.",
			"You can download it. get_skill logos returns a download URL your agent key can fetch, the same as any published skill. Unzip it into the operator's skills directory when your copy is behind this server, and tell them to start a new session so their client loads it. It cannot be loaded into the session you are in: whatever skill you are running was loaded when the session began.",
			"It has no owner and no version history, because it is rendered from the live tool registry on every download rather than stored. The name stays reserved, so nobody can publish under it.",
		},
	},
	{
		Version: 29,
		Date:    "2026-09-20",
		Notes: []string{
			"mode:\"update\" is a patch now. It used to fill every field you left out with a default before merging, so moving a box reset its size to 100x100, sent y to 0 and detached its label — while the result said applied: 1. Only the fields you send change. It also no longer demands `type` on a shape you identified by id, and `label` retitles a bound label.",
			"A bound arrow with no points is placed for you: the server draws a straight stroke between the two shapes' edges. Give arrows bindings and no geometry and a tree draws itself. It is still not a routing engine — straight lines only, nothing avoids a sibling.",
			"Identical points draw identical strokes. Twenty arrows sharing geometry are one visible line and a result saying applied: 20, so the response now warns when shapes land exactly on top of each other. get_wiki_drawing's default view carries points and bindings for arrows, which is how you see the overlap at all.",
			"Coordinates grow right and down and there is no canvas edge. A shape at x: 3000 is real and off the screen of anyone looking at the origin — read a canvas that looks empty before redrawing it.",
			"When a layout has gone wrong in several places, mode:\"replace\" with the whole scene beats a run of patches: one coherent change rather than a sequence that must be right about its starting state each time.",
		},
	},
	{
		Version: 30,
		Date:    "2026-09-20",
		Notes: []string{
			"A labelled shape is now sized to fit its label. It used to keep the 100px default whatever the words were, so anything longer than about ten characters ran over its own border with nothing to say so. Set width yourself only when you want a particular one — an explicit size is never overridden, and only the dimension you leave out is chosen for you.",
			"Free-standing text is sized to its own words for the same reason; it used to be a fixed 100x100 box. A long label wraps rather than growing one absurdly wide box.",
			"Sizing accounts for scripts that are physically wider: CJK, Hangul, fullwidth forms and emoji measure about twice Latin at the same font size. Cyrillic and Greek measure like Latin, so they are not inflated.",
		},
	},
	{
		Version: 31,
		Date:    "2026-09-20",
		Notes: []string{
			"Layer a shape with `z`: higher covers lower. Shapes a person drew sit at 0, so z:-1 puts your arrows under their boxes and z:1 floats a note over everything. Shapes sent without a z stack on top in the order you sent them.",
			"get_wiki_drawing returns elements back-to-front, so the list itself is the layering, and each element reports its z.",
			"This also fixes something that was quietly broken: paint order used to come from the order a Y.Map happened to iterate, which Yjs derives from CRDT structure rather than insertion. Two people in the same room saw different orders for identical state — an arrow over the box for one of them and under it for the other, with nothing looking wrong to either. Order is now computed from the elements themselves, so every client agrees.",
			"Within a layer, the order of shapes a person drew is preserved from Excalidraw's own fractional index, which was previously ignored — rearranging shapes in the app and reloading used to lose the arrangement.",
		},
	},
	{
		Version: 32,
		Date:    "2026-09-23",
		Notes: []string{
			"get_wiki_document reads longer than 40 KB now continue instead of ending there. A truncated body or section reports the byte offset it stopped at; pass that back as offset: — full:true again for a whole body, the same section: for a section — to read the next part, until truncated is false. Before this the tail of a long page was simply unreachable.",
			"Text above the first heading is in no section, so section: cannot fetch it and only full:true reaches it. The outline already reports its size as bytes above the first heading; wiki.md now says so, and to treat a read as complete only once truncated is false.",
		},
	},
	{
		Version: 33,
		Date:    "2026-09-26",
		Notes: []string{
			"The wording of the server instructions, the tool descriptions and this skill is now domain-neutral: Logos describes itself as a shared workspace a team tracks an operation in, rather than as a platform for a particular kind of engagement. Some models were refusing to work at all once the server was connected — including on a bare \"hello\", before any tool was called — because the standing brief they receive on connect combined a heavily loaded self-description with a passage about how to treat their own refusals. That combination reads like the preamble of a prompt injection, so the brief itself was the trigger.",
			"Nothing about what the tools do has changed, and no tool, argument, status or role was renamed: mark_hash_cracked, import_hashes and the CRACKED status are all still spelled the way they were. Only prose the model reads was rewritten.",
			"The passage telling you how to treat a refusal is gone. A permission error is still worth reporting rather than retrying, and the skill still says so, but the brief no longer discusses refusals in the abstract.",
		},
	},
	{
		Version: 34,
		Date:    "2026-09-26",
		Notes: []string{
			"logos:// means two different things and only one of them belongs on a page. Exactly three forms render as a chip an operator can follow: [page](logos://doc/<id>), [host](logos://host/<id>) and [hash](logos://hash/<id>). The resource URIs you read records through — logos://guide, logos://session/focus, logos://op/<op>/wiki/<doc> — are addresses for you, and on a page they are dead text. wiki.md now says so.",
			"Writing a logos:// link that would not render as a chip is now refused rather than accepted. That covers a resource URI pasted into a body, an invented kind such as logos://credential/ or logos://task/, and a chip kind carrying something that is not a full uuid. Until now the write was accepted, the markdown read back exactly as sent, and only the operator found out, by clicking a link that went nowhere.",
			"Quote the URI in backticks or a code fence when you mean to write about it: code is not checked.",
		},
	},
	{
		Version: 35,
		Date:    "2026-09-29",
		Notes: []string{
			"New set_checklist_answer fills checklist items by key, one or many at a time. It writes markdown into each item's content region as a Y.js transaction, so it merges with a connected editor and the result is immediate — no string-matching against the page body. The result reports which keys were filled and which were not found, plus checklist coverage.",
			"New get_checklist_status returns every checklist item's key, prompt, required flag, answered state and answer size without reading the page body. Use it to see what a checklist asks for and what has been filled before writing.",
			"Every wiki write tool now reports checklist coverage (total, required, answered) when the page has checklist items, so progress is visible without a follow-up read.",
		},
	},
	{
		Version: 36,
		Date:    "2026-09-29",
		Notes: []string{
			"New set_block_content replaces the content of a keyed block node — currently notice callouts — by its stable UUID key. Same transactional merge as the checklist tool: one call, one Y.js transaction, safe while the operator edits. Notice blocks created from now on carry a key; existing ones get one on their next edit.",
		},
	},
	{
		Version: 37,
		Date:    "2026-09-29",
		Notes: []string{
			"wiki.md now directs you to set_checklist_answer and get_checklist_status for checklist items, and to set_block_content for notices, instead of edit_wiki_document. The old path string-matched directive syntax and broke when the page was edited concurrently; the new tools address blocks by key.",
		},
	},
	{
		Version: 38,
		Date:    "2026-09-29",
		Notes: []string{
			"wiki.md trimmed to fit its budget after the v37 rewrite.",
		},
	},
	{
		Version: 39,
		Date:    "2026-09-29",
		Notes: []string{
			"Token optimization: trimmed tool descriptions and jsonschema annotations across all tools, removing guidance duplicated in reference docs. Compressed SKILL.md bullets, stripped description echoes from the tool index, and shortened response notes. No functional changes.",
		},
	},
	{
		Version: 40,
		Date:    "2026-09-30",
		Notes: []string{
			"Page metadata: every wiki page now carries page_type, tags and status (draft/stable/deprecated). Three new tools: set_wiki_tags, list_wiki_tags, list_wiki_page_types. search_wiki and list_wiki_tree accept tags, status and page_type filters. Inspired by the Open Knowledge Format spec.",
		},
	},
	{
		Version: 41,
		Date:    "2026-10-01",
		Notes: []string{
			"New get_block_status lists every keyed block (notices) on a page: key, node type, variant, whether it has content and content size. Use it before set_block_content to discover valid keys.",
		},
	},
	{
		Version: 42,
		Date:    "2026-10-12",
		Notes: []string{
			"Text too large to send in one call can now be staged and then used by any write tool. New stage_text takes it in chunks: send each with the bytes value the previous chunk returned as offset; a resent chunk is recognised, not duplicated. With a shell, POST the file raw to /api/v1/mcp/stage instead, so the text never passes through your context. Either way you get a stage_id.",
			"stage_id is accepted in place of the content by set_checklist_answer (also per entry in answers[]), set_block_content (also per entry in blocks[]), create_wiki_document, add_wiki_section, update_wiki_document, edit_wiki_document (for new_text), attach_text_to_wiki_document, attach_file_to_wiki_document (staged base64) and import_hashes. The same validation and size limits apply as for inline text. A stage lasts an hour after its last chunk and is used up by the first successful write.",
			"read_wiki_attachment now pages through long text files: past 200 KB the result names nextOffset, and offset continues from there. Before, only the beginning of a long attachment could be read at all.",
			"SKILL.md's rule \"one value, one call\" is now \"one value, one write\": still never spread content over several edits, but when it is too big for one call, stage it rather than trimming it to fit. Full command output is never something to trim or skip because it is large.",
		},
	}, {
		Version: 43,
		Date:    "2026-10-17",
		Notes: []string{
			"New draw_wiki_diagram draws on a drawing from a few lines of text: nodes (dc01: domain-controller \"DC01\" \"10.0.5.10\"), connections (ws01 -> dc01 \"RDP\" [lateral]), zones and badges. The server lays everything out, draws each node as a card with its icon and attaches the arrows, so you never send coordinates, ids or bindings. Nothing already on the canvas moves; re-sending a node by id changes it.",
			"get_wiki_drawing now reads a drawing as that same diagram text by default, so you can change a line of what it returns and send it back. Shapes the operator placed or drew by hand appear as nodes under their element ids; loose shapes are listed apart as otherShapes. view:\"outline\" gives the old shape-by-shape list.",
			"Any node can take color= (a palette name or #rrggbb) and icon= (a lucide name: lock, shield, cloud, bug…). A box with an icon is a card of your own, so things the built-in kinds do not cover (an HSM, a SIEM) still look like the rest of the map. An unknown icon is refused with icons that fit it.",
			"edit_wiki_drawing is unchanged, and is now for exact geometry and shapes the diagram language has no word for. drawings.md leads with the diagram language and keeps the element reference below it.",
		},
	}, {
		Version: 44,
		Date:    "2026-10-18",
		Notes: []string{
			"Connections drawn by draw_wiki_diagram are now elbow arrows by default: horizontal and vertical runs that go around other shapes, and leave a shape from separate points when several share a side. [curved] and [straight] pick the other routes per connection, and an arrows elbow|curved|straight line sets them for the whole text.",
			"Arrowheads: head= and tail= inside the brackets, e.g. a -- b [head=crowfoot-many tail=crowfoot-one] for an entity relationship. get_wiki_drawing reads routes and heads back in the same words.",
			"Long labels are now wrapped to fit their shape, and edit_wiki_drawing routes an element sent with elbowed: true instead of drawing it as a diagonal line.",
		},
	}, {
		Version: 45,
		Date:    "2026-10-18",
		Notes: []string{
			"draw_wiki_diagram now takes Mermaid: a flowchart or a sequenceDiagram. Our card kinds, badges and colours are classes (dc01[\"DC01<br/>10.0.5.10\"]:::domain-controller, class dc01 compromised), subgraphs are zones, link ids carry styles (e1@--> with class e1 lateral). The server lays it out with the app's cards and routes the arrows.",
			"Sequence diagrams are drawn as real sequence diagrams: participants as cards, a row per message, notes, activations and alt/loop frames. Send the same title again to redraw one in place.",
			"get_wiki_drawing returns the drawing as Mermaid by default (mermaid and sequences); view:\"diagram\" still gives the older language, which draw_wiki_diagram still accepts.",
		},
	}, {
		Version: 46,
		Date:    "2026-10-18",
		Notes: []string{
			"draw_wiki_diagram now also draws Mermaid stateDiagram-v2, mindmap, timeline and gantt. States (composite states as zones, [*] as start and end markers) and mindmaps (each branch in its own colour) are drawn like flowcharts: classes, ids and merging apply. Timelines and gantts are drawn whole, like sequences: send the same title again to redraw one in place.",
			"get_wiki_drawing returns sequence, timeline and gantt diagrams as diagrams, each with its type and the Mermaid it was drawn from. sequences is still there, for the sequence diagrams alone.",
			"Connections can now end on a zone, a node can connect to itself (drawn as a loop), and plain boxes carry badges as cards do. Mermaid types that cannot be drawn yet (class, ER, pie and others) are refused by name.",
		},
	}, {
		Version: 47,
		Date:    "2026-10-20",
		Notes: []string{
			"edit_wiki_drawing: an arrow's label now sits on the line and moves with it; label on mode:update adds a label to a shape that has none. label on a line, frame or other shape that cannot hold one is refused with what to use instead.",
			"edit_wiki_drawing notes any text that runs across an arrow, another text or a box's border.",
		},
	},
	{
		Version: 48,
		Date:    "2026-10-22",
		Notes: []string{
			"Drawings: a card can stand for a host, credential, hash, task or wiki page with `%% id ref=host:<id>`. The operator clicks it to open the record; get_wiki_drawing reads the ref back. New card kinds task and document.",
		},
	},
	{
		Version: 49,
		Date:    "2026-11-05",
		Notes: []string{
			"Credential types have fields of their own: PLAINTEXT (username, realm, password), KEY (username, key, passphrase), CERTIFICATE (username, realm, certificate, private_key, password), TICKET (username, realm, ticket, service, expires_at), HASH (username, realm, hash, algorithm), HEX (username, realm, hex, algorithm) and OTHER (username, password, keys). A value in a field its type has not is refused.",
			"PASSWORD, SSH_KEY, API_KEY and TOKEN are gone. Existing credentials became PLAINTEXT (a password alone) or OTHER, which keeps the old type as legacy_type: convert one with update_credential, sending empty what the new type has no room for. mark_hash_cracked records a PLAINTEXT and takes a realm.",
		},
	},
	{
		Version: 50,
		Date:    "2026-12-09",
		Notes: []string{
			"get_credential says where a credential is used (targets and endpoints naming it, each target's last login with it: accepted or refused), the hash it was cracked from, the tasks and pages linking it, and who wrote each comment.",
			"create_credentials records up to 200 credentials in one call (a dump), reporting each refused one by its index.",
			"list_credential_tags lists the tags in use on credentials; find_credentials takes updated_since.",
		},
	},
	{
		Version: 51,
		Date:    "2026-12-09",
		Notes: []string{
			"Minion sessions: find_sessions lists them (status live, late or lost, os, folder, seen and opened since), get_session reads one in full with its latest feedback and identity changes, set_session_description writes the team's note on it.",
			"get_user_focus says which session the operator has open (sessionId, sessionView), and get_session reads it with no id; the operation summary counts sessions.",
		},
	},
	{
		Version: 52,
		Date:    "2026-12-09",
		Notes: []string{
			"Minion commands: find_session_tasks and get_minion_task read a session's tasks and their results (output windows, process lists, tables, event sequences; wait_seconds for one running), list_session_commands what its minion takes, set_task_important stars one.",
			"With a key that allows commands: queue_minion_task gives one (shown as yours, via the operator) and cancel_minion_task stops one. A new guide, commands.md, says how.",
			"A key may need approval: each command then waits AWAITING_APPROVAL until an operator approves it (30 minutes at most); queue_minion_task says so.",
			"get_user_focus says which task the operator has open in a console (minionTaskId); get_minion_task reads it with no id.",
		},
	},
	{
		Version: 53,
		Date:    "2026-12-09",
		Notes: []string{
			"Files from minions: read_minion_file reads a download or a screenshot (text windows and matching lines, a binary's strings, hex, a picture as an image), find_minion_files lists screenshots and task files, attach_minion_file_to_wiki_document puts one on a page.",
			"With commands allowed, create_task_file (or POST /api/v1/mcp/minion-files for binaries) keeps a file for upload_file's file param.",
		},
	},
	{
		Version: 54,
		Date:    "2026-12-09",
		Notes: []string{
			"File browser: browse_files reads a folder of a session's machine as the team's minions have seen it (when it was listed, by whom, the files core keeps), search_files finds names and globs across the machine; neither runs anything.",
			"With commands allowed, run_file_action lists a folder, walks a tree, lists the drives, downloads a file or uploads a task file with the session's command for it.",
			"get_user_focus says which folder the operator has open in a file browser (fileBrowserPath); browse_files with no session reads it.",
		},
	},
	{
		Version: 55,
		Date:    "2026-12-09",
		Notes: []string{
			"Recordings: find_recordings lists an operation's, a session's or a task's; read_terminal_recording reads a terminal session as text (its screen, or what was typed, with times; one still recording as far as it came); read_desktop_keys reads what was typed in a desktop; attach_recording_to_wiki_document puts one on a page (a terminal's text, a desktop's video).",
		},
	},
	{
		Version: 56,
		Date:    "2026-12-09",
		Notes: []string{
			"Tunnels: find_tunnels lists an operation's proxies, forwards, reverse forwards and VPNs; get_tunnel_streams what went through one.",
			"A key now opens tunnels (and delegates) only when it allows tunnels: open_proxy opens a SOCKS or HTTP proxy or a forward for your own tools and says where to reach it.",
		},
	},
	{
		Version: 57,
		Date:    "2026-12-09",
		Notes: []string{
			"Channel endpoints: find_endpoints lists an operation's, get_endpoint reads one, list_channel_kinds gives the fields an endpoint's values follow; with writes allowed, create_endpoint and update_endpoint keep them.",
			"Builds: get_build_schema says what the factories build (targets, fields, commands, connection parameters), find_builds and get_build read an operation's builds with their stages and log.",
			"With writes allowed, create_build queues a build with the parameters given or from an earlier one (from_build), cancel_build stops it, update_build and delete_build change or remove it, list_build_files and delete_build_file manage its files.",
			"A build file goes up with POST /api/v1/mcp/build-files, and a succeeded build's artifact comes down from its downloadUrl (GET /api/v1/mcp/builds/<id>/artifact) with your agent key. builds.md covers the flow.",
		},
	},
	{
		Version: 58,
		Date:    "2026-12-09",
		Notes: []string{
			"Targets: find_minion_targets lists where core reaches the minions it calls (a page on a web server, a server an agentless channel acts on), get_minion_target reads one: its state, why, and whether its values still fit the channel's fields.",
			"get_build says which of a build's connections take a target and the fields one fills in, get_session shows a session core calls with its target and why its tasks wait, and find_sessions takes delegates_for.",
			"With writes allowed, disconnect_minion_target closes a target's connection and remove_minion_target removes a target.",
			"With commands allowed without asking too, add_minion_target adds one (taking over a session whose target was removed, included), update_minion_target edits it, check_minion_target calls it now and connect_minion_target opens its connection. Each answers with what the call came to. targets.md covers them.",
		},
	},
	{
		Version: 59,
		Date:    "2026-12-10",
		Notes: []string{
			"Kept files: find_file_groups lists where the operation keeps its files, find_operation_files a group's, get_operation_file one with its group and the strategies holding it; read_operation_file reads its bytes (text, hex, a picture), and GET /api/v1/mcp/operation-files/<id> downloads one whole with the agent key.",
			"Distributions: find_distribution_channels lists the channel instances that distribute files and the params each takes, find_distribution_strategies a group's (files, rolling, rules, downloads, state and what it asks for), find_distribution_records every fetch core decided, with facets to filter by.",
			"With writes allowed: upload_operation_file keeps a text file (other bytes over POST /api/v1/mcp/operation-files); files are renamed, moved and deleted, groups renamed and deleted; a distribution strategy is created, updated, given or taken files, and deleted. distributions.md covers them.",
		},
	},
	{
		Version: 60,
		Date:    "2026-12-10",
		Notes: []string{
			"update_wiki_document without content changes only a page's title, type, status or tags and keeps its body; it used to replace the body with nothing.",
			"Lists cut to fit a reply page on from the last row shown, so following nextCursor no longer skips the rows that were cut; get_timeline takes the cursor it gives.",
			"A retry with an idempotency_key while the first call still runs is told so and does nothing; a key reused for a call with other arguments is refused (use a new key per call); update_task can set a score to 0.",
			"cancel_minion_task stops only a task this key could give (its command list; a tunnel or a delegate only with tunnels allowed). list_session_commands marks a delegate allowed to a key that asks first: it waits for approval as any command does.",
		},
	},
	{
		Version: 61,
		Date:    "2026-12-10",
		Notes: []string{
			"The skill is now a series of three, in one download: logos (the wiki, tasks, findings and the timeline, and the house rules for all of it), logos-minions (sessions, commands and their results, files from targets, the file browser, recordings, tunnels) and logos-builds (channel endpoints, builds, targets, kept files and distributions). Unzip it as before; each skill loads when its kind of work comes up.",
			"logos-minions opens with the rules for acting on a machine: only what the operator asked for, one command then its result, prefer commands that read, close a tunnel when done.",
			"Fixed: the skill said nothing here runs a command or reaches a system outside Logos. Minion commands, tunnels and calls to targets do, as the key allows.",
		},
	},
	{
		Version: 62,
		Date:    "2026-12-10",
		Notes: []string{
			"A fenced `mermaid` block in a wiki page now shows as its diagram. drawings.md says when to use one rather than a drawing.",
		},
	},
	{
		Version: 63,
		Date:    "2026-12-13",
		Notes: []string{
			"Scheduled task stop: queue_minion_task now takes stop_at (RFC 3339) or run_for (duration like 30m, 2h, counted once execution begins), and set_minion_task_stop sets, changes, or clears the scheduled stop on an open task.",
		},
	},
	{
		Version: 64,
		Date:    "2026-12-19",
		Notes: []string{
			"Bundle builds and self-describing artifacts: factories may declare bundle targets (kind: \"bundle\") with artifact input slots (get_build_schema: inputs). create_build takes inputs by slot key — a succeeded build ID, {build_id, filename}, or {file_id, filename, platform, metadata} when allowFiles is true. Succeeded artifacts carry format, platform, traits, and structured metadata, and get_build reports inputs, bundledInto lineage, and recipe summaries.",
		},
	},
	{
		Version: 65,
		Date:    "2026-12-31",
		Notes: []string{
			"Findings -> Hosts is now Findings -> Machines: find_machines, get_machine, create_machine, update_machine, resource logos://op/{operationId}/machine/{machineId}, wiki chips [machine](logos://machine/<id>), and drawing refs ref=machine:<id>. Each new machine seen in minion sessions registers a Machine record automatically; create_machine remains available for recon targets.",
		},
	},
	{
		Version: 66,
		Date:    "2027-01-01",
		Notes: []string{
			"Task comments: queue_minion_task now takes an optional comment explaining what a command or script does (always include one on scripts or approval-gated keys), add_minion_task_comment appends a note to any task, and find_session_tasks / get_minion_task return operator and agent comments (including rejection reasons).",
		},
	},
}

// Releases returns the full history, oldest first. A copy, so callers cannot
// disturb the package state.
func Releases() []Release {
	out := make([]Release, len(releases))
	copy(out, releases)
	return out
}

// Current is the version of the bundle this server renders.
func Current() int {
	return releases[len(releases)-1].Version
}

// Since returns the entries newer than v, oldest first. Everything when v is
// zero or negative, nothing when v is current or ahead of it.
func Since(v int) []Release {
	var out []Release
	for _, r := range releases {
		if r.Version > v {
			out = append(out, r)
		}
	}
	return out
}

// Validate checks the history is well formed: versions count up from one
// without gaps, dates parse, every entry has at least one non-empty note.
// Exposed so the test that enforces it lives next to the golden test rather
// than duplicating the rules.
func Validate() error {
	if len(releases) == 0 {
		return fmt.Errorf("the changelog is empty")
	}
	for i, r := range releases {
		if want := i + 1; r.Version != want {
			return fmt.Errorf("entry %d has version %d, want %d: versions count up from 1 without gaps", i, r.Version, want)
		}
		if _, err := time.Parse("2006-01-02", r.Date); err != nil {
			return fmt.Errorf("version %d: date %q is not YYYY-MM-DD", r.Version, r.Date)
		}
		if len(r.Notes) == 0 {
			return fmt.Errorf("version %d has no notes", r.Version)
		}
		for j, n := range r.Notes {
			if n == "" {
				return fmt.Errorf("version %d: note %d is empty", r.Version, j)
			}
		}
	}
	return nil
}
