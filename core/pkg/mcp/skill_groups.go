package mcp

// toolGroups organizes the tool surface for the generated skill.
//
// An explicit table rather than a prefix rule: the names are consistent enough
// that a rule would mostly work, and "mostly" is how a tool ends up filed
// under the wrong heading and never found. Anything missing here lands in
// "Other", which a test refuses — so a new tool cannot be shipped without
// someone deciding where it belongs.
//
// Order is the order an agent should meet them: orient, then look, then change.
var toolGroups = []toolGroup{
	{
		Title: "Orientation",
		Intro: "Where you are and what you can reach.",
		Tools: []string{"list_operations", "get_operation_summary", "get_user_focus"},
	},
	{
		Title: "Machines and the network",
		Intro: "Sessions register their machines automatically; interfaces, routes and logins are what the topology view draws from.",
		Tools: []string{"find_machines", "get_machine", "create_machine", "update_machine"},
	},
	{
		Title: "Minion sessions",
		Intro: "The operation's running minions and where each runs; you read them and write a session's description, " +
			"nothing else. Each new machine in sessions creates a Machine entry automatically; a recon machine " +
			"find_machines lacks is yours to record with create_machine, and a new identity a session runs as (a stolen " +
			"token, a become) a credential or a timeline milestone.",
		Tools: []string{"find_sessions", "get_session", "set_session_description"},
	},
	{
		Title: "Minion commands",
		Intro: "A session's tasks and their results; with a key that allows commands, giving one and stopping it. " +
			"Read commands.md before giving one.",
		Tools: []string{"find_session_tasks", "get_minion_task", "list_session_commands", "set_task_important",
			"add_minion_task_comment", "queue_minion_task", "cancel_minion_task", "set_minion_task_stop"},
	},
	{
		Title: "Files from minions",
		Intro: "What tasks brought core (a download, a screenshot): read as text, strings, hex, or a picture you look at; " +
			"onto a wiki page as evidence. With commands allowed, task files for upload_file.",
		Tools: []string{"read_minion_file", "find_minion_files", "attach_minion_file_to_wiki_document", "create_task_file"},
	},
	{
		Title: "File browser",
		Intro: "What the team's minions have seen of a machine's files: browsing and searching run nothing on it. " +
			"A folder says when it was last listed; with commands allowed, run_file_action lists it again or fetches a file.",
		Tools: []string{"browse_files", "search_files", "run_file_action"},
	},
	{
		Title: "Recordings",
		Intro: "Every terminal and desktop the team opens is recorded. A terminal reads as text (its screen, or what was " +
			"typed: a command history), live ones too; a desktop as what was typed. Evidence goes onto the page.",
		Tools: []string{"find_recordings", "read_terminal_recording", "read_desktop_keys", "attach_recording_to_wiki_document"},
	},
	{
		Title: "Tunnels",
		Intro: "The paths the team's minions open into their networks: proxies, forwards, VPNs, and what went through them. " +
			"With tunnels allowed, open_proxy opens one for your own tools; stop it when done (cancel_minion_task).",
		Tools: []string{"find_tunnels", "get_tunnel_streams", "open_proxy"},
	},
	{
		Title: "Channel endpoints",
		Intro: "Ready-made connection settings a minion is built with. See builds.md.",
		Tools: []string{"find_endpoints", "get_endpoint", "list_channel_kinds", "create_endpoint", "update_endpoint"},
	},
	{
		Title: "Builds",
		Intro: "What the factories build: minions, with the targets, commands and connections given. " +
			"A succeeded build's artifact is fetched over HTTP with your agent key. See builds.md.",
		Tools: []string{"get_build_schema", "find_builds", "get_build", "create_build", "cancel_build", "update_build",
			"delete_build", "list_build_files", "delete_build_file"},
	},
	{
		Title: "Targets",
		Intro: "Where core reaches the minions it calls: a page on a web server, a server an agentless channel acts on. " +
			"Any key reads them; disconnect and remove need writes; add, update, check and connect need commands too, " +
			"since each makes core call the target. get_session shows a called session's target. See targets.md.",
		Tools: []string{"find_minion_targets", "get_minion_target", "add_minion_target", "update_minion_target", "check_minion_target",
			"connect_minion_target", "disconnect_minion_target", "remove_minion_target"},
	},
	{
		Title: "Kept files and distributions",
		Intro: "The files the team keeps in the operation, in groups, and the strategies a channel hands them out by. " +
			"Any key reads them, and a file's bytes; one that allows writes keeps the files and sets the strategies. " +
			"A file's bytes go up and down over HTTP with your agent key. See distributions.md.",
		Tools: []string{"find_file_groups", "find_operation_files", "get_operation_file", "read_operation_file",
			"upload_operation_file", "rename_operation_file", "move_operation_file", "delete_operation_file",
			"rename_file_group", "delete_file_group",
			"find_distribution_channels", "find_distribution_strategies", "find_distribution_records",
			"create_distribution_strategy", "update_distribution_strategy", "add_distribution_strategy_files",
			"remove_distribution_strategy_files", "delete_distribution_strategy"},
	},
	{
		Title: "Credentials",
		Intro: "Recovered secrets, returned in full.",
		Tools: []string{"find_credentials", "get_credential", "list_credential_tags", "create_credential",
			"create_credentials", "update_credential", "add_credential_comment"},
	},
	{
		Title: "Hashes",
		Intro: "Captured hashes and what became of them.",
		Tools: []string{"find_hashes", "get_hash", "create_hash", "import_hashes", "update_hash", "mark_hash_cracked"},
	},
	{
		Title: "Tasks",
		Intro: "The operator's board. Propose work here rather than doing something nobody asked for. " +
			"You see tasks assigned to the operator you act for and unassigned ones; tasks another " +
			"operator has taken are withheld. Link every task to the pages and credentials it " +
			"relates to (`wiki_ids`/`credential_ids` on `create_task`, or `link_task` later).",
		Tools: []string{"find_tasks", "get_task", "create_task", "update_task", "change_task_stage",
			"set_task_assignment", "link_task"},
	},
	{
		Title: "Wiki",
		Intro: "Engagement notes, collaboratively edited, with file attachments. Some pages are drawings instead of prose. See wiki.md, drawings.md and attachments.md.",
		Tools: []string{"search_wiki", "list_wiki_tree", "get_wiki_document",
			"list_wiki_templates", "set_wiki_template",
			"create_wiki_document", "add_wiki_section",
			"edit_wiki_document", "update_wiki_document",
			"move_wiki_document", "delete_wiki_document",
			"set_wiki_tags", "list_wiki_tags", "list_wiki_page_types",
			"get_wiki_drawing", "draw_wiki_diagram", "edit_wiki_drawing",
			"get_checklist_status", "set_checklist_answer",
			"get_block_status", "set_block_content",
			"list_wiki_attachments", "read_wiki_attachment",
			"attach_text_to_wiki_document", "attach_file_to_wiki_document",
			"stage_text"},
	},
	{
		Title: "Timeline",
		Intro: "Milestones only: a task closed, a credential recovered, a hash cracked, and whatever you record with create_timeline_event — a DC owned, a foothold lost. Wiki edits and task bookkeeping do not appear.",
		Tools: []string{"get_timeline", "create_timeline_event"},
	},
	{
		Title: "Skills",
		Intro: "Working methods other operators have published, packaged the way this skill is. See skills.md.",
		Tools: []string{"find_skills", "get_skill"},
	},
}

type toolGroup struct {
	Title string
	Intro string
	Tools []string
}

// groupedTools arranges the live registry into the groups above, returning
// anything unclaimed so it is visible rather than quietly dropped.
func groupedTools(tools []toolDoc) (groups []renderedGroup, ungrouped []toolDoc) {
	byName := make(map[string]toolDoc, len(tools))
	for _, t := range tools {
		byName[t.Name] = t
	}

	claimed := map[string]bool{}
	for _, g := range toolGroups {
		rendered := renderedGroup{Title: g.Title, Intro: g.Intro}
		for _, name := range g.Tools {
			t, ok := byName[name]
			if !ok {
				// Listed in a group but not registered — a rename, most
				// likely. Skip rather than documenting a tool that is not
				// there, which would send an agent calling something that
				// does not exist.
				continue
			}
			claimed[name] = true
			rendered.Tools = append(rendered.Tools, t)
		}
		if len(rendered.Tools) > 0 {
			groups = append(groups, rendered)
		}
	}

	for _, t := range tools {
		if !claimed[t.Name] {
			ungrouped = append(ungrouped, t)
		}
	}
	return groups, ungrouped
}

type renderedGroup struct {
	Title string
	Intro string
	Tools []toolDoc
}
