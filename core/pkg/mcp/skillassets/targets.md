# Targets: where core reaches the minions it calls

A minion core calls only answers: a page put on a web server, a server an
agentless channel acts on. A target says where it is, as the build's
connection takes it (`get_build`'s `targetConnections`: the connection's
place, and the fields its values follow). Not a factory's build target, which
is what to build.

Reading needs any key. `disconnect_minion_target` and `remove_minion_target`
need writes. `add`, `update`, `check` and `connect` need commands too,
without asking first: each makes core reach the target.

## Reading

- `find_minion_targets` lists the operation's, by build or state;
  `get_minion_target` reads one. Its `state` is what the latest call came
  to: `connected`; `unreachable` (core calls again: `nextCallAt`);
  `not_the_minion` and `refused` (something else answered, or it was not
  let in: core does not call again by itself); `stopped` (a day
  unreachable); `needs_editing` (`problems` say which values no longer
  fit); `no_channel`; and for a connection kept open, `connecting` and
  `not_connected`.
- `get_session` shows a session core calls with its `target`, and
  `waiting`: why its tasks are not reaching the minion.

## Changing

Only with the switches above, and only when the operator asked for the work
or agreed to it.

1. `add_minion_target`: the build, `conn` (the connection's place),
   `values` (its target fields; a `credential` field takes a credential's
   id), `retries`, and for a connection kept open (bind-persistent) its
   `policy`. With `session_id`, the target takes over a session whose
   target was removed, and that session goes on.
2. A kind only delegates carry (`delegatedOnly`) needs `delegate_session_id`:
   a session `find_sessions` lists with `delegates_for`.
3. Each answers with what the call came to, waiting up to `wait_seconds`
   (60). A note says when the call outlasts that: `get_minion_target`
   again.
4. `update_minion_target` changes `values` by key (one left out stays,
   `null` clears it), `retries`, `policy`, or `delegate_session_id`
   (`"none"`: an instance of the channel again). A target not connected is
   called again.
5. `check_minion_target` calls one now. `connect_minion_target` opens a
   kept connection, which one of policy `manual` waits for;
   `disconnect_minion_target` closes it. `remove_minion_target` stops the
   calls; the session stays, with its history.

The minion must be in place first, which is the operator's step: until then
a call comes back unreachable or not_the_minion.
