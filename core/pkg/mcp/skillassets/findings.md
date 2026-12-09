# Findings: hosts, credentials, hashes

Findings hold the data; the wiki explains it. Record both.

## Orienting

1. `get_user_focus` settles which operation you are in, what the operator is
   looking at, and its shape in numbers. A count that could not be read is
   unknown, not zero. `get_operation_summary` gives the same counts for an
   operation that is not in focus.
2. Only then go looking.

## Recording

- **A host**: `create_host` with interfaces, routes and logins where known.
  Without them it cannot appear on the topology graph. `update_host` REPLACES
  those lists, so read the host first and send the full set. `description` is
  what the machine is to the operation — the domain controller holding the
  PKI role, the jump box the team routes through. `os` is the fingerprint and
  nothing else: "Windows Server 2019", not "Windows Server 2019, DC, holds
  PKI". The operator sorts and filters on `os`, so a sentence in it sorts
  under nothing.
- **A secret**: `create_credential` (a dump: `create_credentials`), tagged
  with the host it came from, reusing `list_credential_tags`. Not a wiki
  page. A hash to crack is a hash, not a HASH credential; a domain goes in
  `realm`. `validity` stays UNKNOWN until somebody tries it (`get_credential`
  has each target's last login with it): VALID once used, INVALID once
  refused, never VALID for one you merely found.
- **A correction**: `update_credential` changes only the fields you send and
  leaves the rest alone. `keys`, `properties` and `tags` are the exception —
  sending one replaces that whole list, and sending `[]` clears it.
- **A list of hashes**: `import_hashes`. Known hashes are skipped, so
  re-importing a longer list is safe.
- **A plaintext**: `mark_hash_cracked`, which creates and links the credential.
  `update_hash` with status CRACKED records the outcome and leaves the
  plaintext nowhere.
- **Hash listings clip long values**; `get_hash` returns one whole. Filter on
  `status` rather than paging through everything.

Then write the page that says what it means: which hosts a credential reaches,
what that implies, what you would do next.

## Putting a credential on a page

Never retype the secret. Reference the record, so the page keeps showing its
current username, validity and comments:

````
```logos-credential
{"id": "<credential-uuid>"}
```
````

Three things that look right and are not:

- **A bare uuid in the fence.** The body must parse as JSON with a string
  `id`. Anything else stays an ordinary code block: no error, and it looks
  right in the markdown you sent.
- **`[credential](logos://credential/<id>)`.** That scheme covers hosts,
  hashes and pages only; for a credential it renders as a plain link.
- **A credential in a table.** The fence is a block and cannot sit in a cell.
  Put those rows in prose, or list the credentials under the table.

Copy a fence off another page only after checking it renders there; a broken
one propagates.

## Milestones on the timeline

The timeline is the operation's shared history and it is deliberately
sparse: milestones, not activity. Some land on their own — closing a task,
recording a credential, recording a hash's plaintext. Everything else that
changed the shape of the operation is yours to record with
`create_timeline_event`:

- a host or a domain controller reached;
- access gained or lost;
- a system changed, such as a form fixed or a config altered;
- a credential that opened a new network segment or a new tier;
- an alert, a lockout, or anything the operator would want to see on the
  history without reading the notes.

Name it the way the timeline is read later: "Administrative access to DC01", not
"progress". Put the detail in `description`, link the write-up from the wiki,
and use `occurred_at` when the event happened earlier than now. Do not record
routine work: reads, wiki edits and task bookkeeping are not milestones.

## Picking an operation back up

`get_timeline` for the days you were away, then `find_tasks` for what moved.
Report by theme rather than replaying the log line by line.
