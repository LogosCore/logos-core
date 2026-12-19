# Builds: making minions, bundles, and the endpoints minions reach core through

A factory builds minions or wraps artifacts into bundles (`kind: "bundle"`,
such as archives, disk images, or loaders). A minion build takes a target, the
values of its fields, the commands it can do, and the connections it reaches
core through. A bundle build takes a target, its field values, and `inputs`
(succeeded build IDs or uploaded build files on `allowFiles` slots, with
optional per-item `filename` overrides). A succeeded build leaves an artifact
carrying `format`, `platform`, `traits`, and `metadata`. An endpoint is a saved
set of connection settings, reused by minion builds.

Changing anything here needs a key that allows writes.

## Endpoints

- `list_channel_kinds`: the channel kinds (http, tcp...) and the connection
  kinds each carries; with `channel_kind`, the fields an endpoint's values
  follow.
- `find_endpoints` lists the operation's; `get_endpoint` reads one: its
  values, whether it still fits its kind's schema (`problems`), its
  `revision`.
- `create_endpoint` saves one. `update_endpoint` changes one: send only what
  changes; `values` replace the stored ones, so send every key to keep.
  `expected_revision` (the one read) refuses a change that raced another.

## Building

1. `get_build_schema`: the factory kinds. With `factory`, what a build of it
   takes: `targets` (their platforms, fields and channels), `commands` (the
   ones a build may pick), `channels` (the factory's parameters, by
   connection kind), and whether it takes persisted sessions, failover,
   max_tasks, compression and error codes per build. With `target`, that
   target alone.
2. Each connection takes a channel, a connection kind, `settings` (the
   channel's connection fields: `list_channel_kinds` with `channel_kind`;
   an endpoint's values are these) and `values` (the factory's parameters
   for it: `get_build_schema`'s `channels`).
3. A `file` field (or an `inputs` slot with `allowFiles: true`) takes a build
   file's id: `POST /api/v1/mcp/build-files` (multipart: `operationId`, `file`)
   answers it, `list_build_files` lists them. Bundle `inputs` bind each slot key
   to a build ID, `{"build_id": "...", "filename": "..."}`, or
   `{"file_id": "...", "filename": "...", "platform": "...", "metadata": {...}}`
   (or a list when `multiple: true`). A `credential` field takes a credential's id.
4. `create_build` queues it. `from_build` builds again from an earlier
   single-step minion or bundle build, with what you send in place of its settings.
5. `get_build` follows it: `stages`, and its `log` a page at a time
   (`log_after`), until `state` is SUCCEEDED, FAILED or CANCELLED. A failed
   one says why in `error`.
6. A succeeded build's `artifact.downloadUrl` is fetched as a file with the
   agent key (`Authorization: Bearer …`). It holds the minion's keys.

`cancel_build` stops one that has not finished. `update_build` changes what
a build is for. `delete_build` deletes one, many, or every one a filter
matches; `artifact_only` removes the bytes and keeps the build. A minion of
a deleted build can no longer check in. `delete_build_file` removes a file
no build refers to.

`get_build` with `request: true` shows the request its factory got, the
minion's keys and its credentials' secrets among it: ask when needed.

Build what the operator asked for, with the connections they named: a
minion reaches core where its connections say.
