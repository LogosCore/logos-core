# Kept files and distributions: what the operation keeps, and how it is handed out

The files a team keeps in an operation, in groups (tools, payloads, loot,
reports), and the strategies by which a channel hands some of them to
whoever asks.

Reading needs any key. Every change needs writes.

## Reading

- `find_file_groups` lists the groups; its `search` reaches their files'
  names. `find_operation_files` lists a group's files. `get_operation_file`
  reads one with its group and the strategies holding it.
- `read_operation_file` reads a file's bytes: `text` (a window, or the lines
  holding `search`), `hex`, or a picture as an image. `auto` picks.
- `GET /api/v1/mcp/operation-files/<id>` with the agent key downloads one
  whole, any size.
- `find_distribution_channels` lists the channel instances that distribute
  files, with the params each takes. Only a registered one serves.
- `find_distribution_strategies` lists a group's: its files, `rolling`
  (how the file of each download is picked), `rules` (who is granted),
  downloads left, `state`, `problems`, and a `note` on what to do.
- `find_distribution_records` lists every fetch core decided: who asked
  (`address`, `details` as `path=value`), granted or why refused. Its
  `facets` give the files and channels to filter by.

## Changing

Only when the operator asked for the work or agreed to it.

1. `upload_operation_file` keeps a text file: in `group_id`, or in a new
   group (`group_name`, else named after the file). Other bytes, or a large
   file: `POST /api/v1/mcp/operation-files` (multipart: `operationId`,
   `groupId` or `groupName`, `file`).
2. `rename_operation_file`, `move_operation_file`, `delete_operation_file`;
   `rename_file_group`, `delete_file_group`. A delete is for good; a group
   goes with its last file, and the answer says what went with it.
3. `create_distribution_strategy`: the group, `file_ids` (in order),
   `channel` (an instance from find_distribution_channels), its `params`,
   `available_downloads`, `active`, `active_until`; `rolling`, with
   `per_file` for `SEQUENTIAL`; `rules` (`path`, `op`, `value`) with
   `rules_match`.
4. `update_distribution_strategy` changes what is sent: turn it on, give it
   downloads or an end (`""`: none), its files, rules, channel, params.
   Files, rules and params replace: send every one to keep.
   `add_distribution_strategy_files` and
   `remove_distribution_strategy_files` change some.
5. `delete_distribution_strategy` deletes one; its files stay.

Each answer shows the strategy as it is now; its `note` says what its state
asks for. Who fetched what: `find_distribution_records`.
