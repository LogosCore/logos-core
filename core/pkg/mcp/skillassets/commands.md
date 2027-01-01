# Commands: a session's minion at work

A session is a minion running on a target; its tasks are the commands the
team gave it, and their results. Reading them is safe. Giving one runs code
on someone's machine.

## Reading results

- `find_session_tasks` lists a session's tasks as its console does, newest
  first; `search` takes the line as it shows ("shell whoami").
- `get_minion_task` reads one: its end (`ok`, `exit`, `err`), a window of
  its output (the last 16 KB; `output_from` for elsewhere, `output_search`
  for the lines that matter), and its result as its view reads it: a
  process list's, a table's or an event sequence's rows, searchable and
  paged (`result_search`, `result_cursor`). A task that has not ended:
  `wait_seconds`, rather than calling again and again.
- A result that matters (the command that got admin, the listing that
  showed the share) gets a star (`set_task_important`) and a brief note
  (`add_minion_task_comment`) saying why it matters. The team finds starred
  tasks first.
- What a result shows belongs in the findings: a credential in an output is
  a credential, a host in a listing a host. The task is the evidence; link
  it from the page that explains it.

## Giving a command

Only with a key that allows commands, and only when the operator asked for
the work or agreed to it.

1. `get_session`: the session is live, on the machine you think, running
   as the user you think. Name it by `session_id`, always: never "the one
   open".
2. `list_session_commands`: what its minion takes, each command's params,
   and which ones this key may give (`allowed`).
3. `queue_minion_task` with `wait_seconds` for a short command, so the
   result comes back in the same call, and `comment` on scripts
   (`run_script`), non-obvious arguments, or any key that requires approval,
   explaining plainly what the command does and why. It runs at the minion's
   next check-in: a session that checks in every minute answers in about one.
4. Read the result before the next command. Do not chain commands blind.

A key may need approval: then each command waits (`AWAITING_APPROVAL`)
until an operator approves it in the console, 30 minutes at most, and a
rejection or no answer cancels it. Always set `comment` on `queue_minion_task`
so the operator sees your intent right on the task, and check `comments` on
`get_minion_task` if rejected for the operator's reason; do not queue it
again while it waits.

A machine's files as the team has seen them: `browse_files`, `search_files`
(a glob: `*.kdbx`); look there before listing anything. `run_file_action`
lists a folder, walks a tree or downloads a file with the session's own
command for it.

A task's files (a download, a screenshot) are read with `read_minion_file`:
a picture as an image, text by windows or matching lines, a binary by its
strings. Evidence goes onto the page that explains it:
`attach_minion_file_to_wiki_document`. A file for a command to send the
minion (`upload_file`): `create_task_file`, or
`POST /api/v1/mcp/minion-files` for binaries; its id is the file param.

A tunnel (a proxy, a forward, a VPN) opens a path into the network, not a
command's run: only a key that allows tunnels opens one (`open_proxy`), and
only for what the operator asked. Close it when done.

Prefer commands that read (processes, a listing, a screenshot) to ones that
change the machine. Never kill a process, delete a file, change a
connection or a minion's settings unless the operator asked for exactly
that. A task that runs too long: `cancel_minion_task`, or set `stop_at` /
`run_for` when queueing (and `set_minion_task_stop` later).

Every task you give is the operator's, through you: the console shows
"<agent> (via <operator>)", and the activity rail each call.
