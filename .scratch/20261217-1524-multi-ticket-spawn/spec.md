**Status:** done

## Problem Statement

Spawn starts one agent for one **Ready** **Ticket**. For several small tickets, the user has to spawn
and babysit one tmux window and one agent session per ticket, even though one agent session could
handle them in sequence.

## Solution

The Tickets table gains row checkboxes for selecting several **Ready** **Tickets** from the same
**Home**. While at least one row is checked, a toolbar bar shows an agent dropdown and a
`Spawn selected (N)` action. Spawn accepts a list of ticket ids: it validates all of them, then
starts one tmux window and one opencode session for the whole batch, with a first message that asks
the agent to work through the tickets one at a time in the listed order, moving each to
**Followed** and then to **Done** before starting the next. The existing View Ticket dialog Spawn
for a single ticket stays as it is. The ticketbox skill is updated to allow an explicit batch in
one session.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a checkbox on each Ready Ticket row in the Tickets table, so that I
   can select several tickets to spawn together.
2. As a ticketbox user, I want non-ready and deleted tickets to have no checkbox, so that only
   spawnable tickets can be selected.
3. As a ticketbox user, I want clicking a row checkbox not to open the View Ticket dialog, so that
   selecting does not disturb browsing.
4. As a ticketbox user, I want a toolbar action bar to appear above the Tickets table while at least
   one ticket is checked, so that the multi-ticket Spawn action is close to the selection.
5. As a ticketbox user, I want the toolbar to show an agent dropdown defaulting to `opencode` and a
   `Spawn selected (N)` button showing the selected count, so that I know what will run and how many
   tickets it covers.
6. As a ticketbox user, I want checkboxes for tickets with a different Home to become disabled once
   one Home is selected, so that I cannot build a mixed-Home batch by mistake.
7. As a ticketbox user, I want auto-refreshes, filter changes and page changes to drop checked ids
   that are no longer in the current list or no longer ready/same-Home, so that stale selections do
   not linger.
8. As a ticketbox user, I want a successful batch Spawn to clear the selection, so that I can pick
   the next batch directly.
9. As a ticketbox user, I want a failed batch Spawn to keep the selection and show the error near
   the toolbar, so that I can fix the problem and retry.
10. As a ticketbox user, I want batch Spawn controls disabled while the request is in flight, so
    that repeated clicks cannot launch duplicate sessions.
11. As a ticketbox user, I want the View Ticket dialog Spawn for a single ticket to keep its current
    behaviour, so that single-ticket Spawn still works the same way.
12. As a ticketbox user, I want the Spawn request to accept a list of ticket ids and still accept
    the legacy single `id`, so that the API extends cleanly without breaking existing callers.
13. As a ticketbox user, I want the backend to reject a batch with an unknown, deleted or non-ready
    ticket, or with tickets from different Homes, naming the problem, so that no partial session is
    started.
14. As a ticketbox user, I want a valid batch to start exactly one tmux window and one opencode
    session in the most recently active tmux session, at the shared Home Option's absolute path, so
    that one agent session works all selected tickets.
15. As a ticketbox user, I want the batch tmux window named `<home>-<N>tickets` (for example
    `ticketbox-3tickets`), so that the window shows it holds a batch.
16. As a ticketbox user, I want a single-ticket window to keep its existing `<home>-<short id>` name,
    so that single Spawn is unchanged.
17. As a ticketbox user, I want the batch first message to list the ticket ids in order and tell the
    agent to work through them one at a time, moving each to followed before work and done after it,
    so that no ticket is skipped or left in followed.
18. As a ticketbox user, I want the Home Option's extra prompt included literally in the batch
    first message, and omitted when empty, so that project-specific instructions still apply.
19. As a ticketbox user, I want the ticketbox skill to allow an explicit batch in one session, one
    ticket at a time in the listed order, so that the spawned agent follows the skill without
    contradicting its one-ticket-per-request rule.
20. As a ticketbox user, I want Spawn to leave every ticket's Status unchanged, so that the spawned
    agent owns the followed and done moves.
21. As a ticketbox developer, I want the generated API registration and API docs updated with the
    extended Spawn request and response, so that misoapi drift checks stay green.

## Implementation Decisions

- **Spawn request extension.** Extend the existing `POST /ticket/spawn` to accept `ticketIds`, an
  array of ticket record ids, plus `agent`. The legacy single `id` field remains accepted when
  `ticketIds` is absent or empty; supplying both non-empty `id` and `ticketIds` is rejected. Each id
  is trimmed; a blank id or an empty resulting list is rejected. Duplicate ids are removed keeping
  the first occurrence, preserving request order; the tickets are processed in that order.
- **Ticket eligibility.** Every listed ticket must exist, not be deleted, and have **Status**
  `ready`. All listed tickets must share the same **Home**, compared trimmed and case-insensitively.
  A mixed-Home request fails with `SPAWN_MIXED_HOMES` and a message naming the conflicting Homes.
  The shared Home must match an active Home Option case-insensitively, and that Home Option's
  `absolutePath` must be non-empty, absolute and an existing directory, as for single Spawn.
- **Validation order and orchestration.** The spawn domain function owns validation, ordering and
  the tmux commands — the HTTP handler only decodes the request and calls it. Order: validate agent
  and ticket ids; load every ticket in order and check existence/deleted/ready; check all Homes
  match; resolve the active Home Option and validate its path; resolve `tmux` and `opencode` through
  the login shell; list tmux sessions and choose the most recently active one; generate one session
  id; build the first message; create one window. No lock, cache or database write is involved; the
  ticket rows are read once as a snapshot at request time.
- **Single-ticket compatibility.** A request with exactly one id follows the existing single-ticket
  prompt and window naming unchanged (`<home>-<short id>`, where short id is the last 8 characters
  of the record id). The View Ticket dialog Spawn keeps its existing visible behaviour and sends the
  ticket id in the `ticketIds` array.
- **Batch window identity.** For two or more ids, create one tmux window in the chosen session with
  name `<home>-<N>tickets`, where `<home>` is the Home Option name and `<N>` the number of distinct
  ticket ids. The window working directory is the Home Option's absolute path.
- **Batch first user message.** For two or more ids, build the message from this template, with
  `<ticket-id-list>` replaced by the ids joined with `, ` in request order:

  ```
  Load ticketbox skill, work on tickets <ticket-id-list>
  Work through the tickets one at a time in this order. For each ticket: update it as "followed" with remark, do the work, then set it from ticketbox as done with remark before starting the next.
  <extra_prompt>
  ```

  Replace the `<extra_prompt>` line with the trimmed Home Option extra prompt; omit that line when
  the extra prompt is empty. The single-ticket message template stays as it is. Messages, extra
  prompts, paths and ids are passed literally through the existing tmux environment-variable launch
  mechanism, never interpolated into a shell command.
- **No ticket mutation.** Spawn still performs no database write: every ticket's **Status**, delete
  flag, remarks and comments stay unchanged, and no comment is added.
- **Frontend selection state.** The Tickets table gains a checkbox column: each non-deleted ticket
  row with **Status** `ready` has a checkbox; other rows have none. Clicking a checkbox does not
  open the View Ticket dialog. Selection is held by ticket record id and recomputed on each list
  render/refresh/filter/page change: ids not in the current page, no longer ready, deleted, or no
  longer matching the first checked ticket's Home (case-insensitive) are dropped. A single ticket's
  selection behaves like a batch of one. Selecting any ticket disables checkboxes of rows with a
  different Home.
- **Frontend bulk action bar.** While at least one ticket is checked, a toolbar bar appears above
  the Tickets table with an agent dropdown (same options as the view dialog, default `opencode`) and
  a `Spawn selected (N)` button where N is the number of checked tickets; the bar is hidden when
  none are checked. Submitting sends the checked ids in current table order and the chosen agent.
  While pending, the button, dropdown and checkboxes are disabled. On success, clear the selection;
  on failure, keep it and show the error message in an inline error area of the bar. Only one batch
  request runs at a time.
- **Table layout.** Adding the checkbox column resizes the table columns and minimum width so no
  column clips at wide and minimum viewport sizes.
- **Ticketbox skill.** Update the skill's rule that currently says "Take one ticket per request. If
  the user wants several, ask which one to start with." to allow an explicit batch handed in one
  first message: work the tickets one at a time in the listed order, moving each to followed before
  its work and to done with a remark after it, before starting the next. When the user names several
  tickets without an explicit batch, still ask which one to start with.
- **Generated API docs.** Rerun misoapi so the generated route registration and `doc/api.md` reflect
  the extended request and response.

## Contracts

### Data

No table, column or index change. Spawn reads `ticket` rows by `record_id` — at most one row per id
(primary key) — and one active `home_option` row matched by folded name (at most one active row per
folded name, enforced in code). The request carries one or more distinct ticket ids after trimming
and deduplication. Spawn writes no rows and holds no lock or cache.

### Interfaces

| API | Request fields | Response data fields | Failure codes |
|---|---|---|---|
| `POST /ticket/spawn` | `ticketIds` (array of ticket record ids, at least one after trimming; legacy `id` accepted only when `ticketIds` is absent/empty) and `agent` (must be `opencode`) | `ticketIds` (deduplicated ids in request order), `agent`, `sessionId`, `tmuxSession`, `windowName` | `VALIDATION_FAILED`, `SPAWN_AGENT_UNSUPPORTED`, `TICKET_NOT_FOUND`, `TICKET_NOT_READY`, `SPAWN_MIXED_HOMES`, `SPAWN_HOME_NOT_FOUND`, `SPAWN_PATH_MISSING`, `SPAWN_PATH_INVALID`, `SPAWN_TMUX_UNAVAILABLE`, `SPAWN_OPENCODE_UNAVAILABLE`, `SPAWN_NO_TMUX_SESSION`, `SPAWN_FAILED` |

Failure code meanings: `VALIDATION_FAILED` — missing agent, empty or blank ticket ids, both `id`
and `ticketIds` supplied, or malformed request; `SPAWN_AGENT_UNSUPPORTED` — agent not `opencode`;
`TICKET_NOT_FOUND` — any listed record id unknown; `TICKET_NOT_READY` — any listed ticket deleted
or status not `ready`; `SPAWN_MIXED_HOMES` — listed tickets do not share one Home (compared trimmed,
case-insensitively); `SPAWN_HOME_NOT_FOUND` — no active Home Option matches the shared Home;
`SPAWN_PATH_MISSING` — matched Home Option has empty absolute path; `SPAWN_PATH_INVALID` — path is
not absolute or not an existing directory; `SPAWN_TMUX_UNAVAILABLE` / `SPAWN_OPENCODE_UNAVAILABLE` —
login-shell resolution failed or tool could not be executed; `SPAWN_NO_TMUX_SESSION` — tmux reports
no session; `SPAWN_FAILED` — creating the window failed. Error `msg` is human-readable and shown
verbatim by the UI.

### Config

None. No new config keys; supported agent stays `opencode`.

## Invariants

- Spawn never writes to the database and never changes a ticket's Status, delete flag, remarks or
  comments.
- Every request creates at most one tmux window and one opencode session; validation or resolution
  failure leaves no window behind (all-or-nothing).
- All tickets in one request share one Home (trimmed, case-insensitive).
- Ticket ids are processed and listed in request order with duplicates removed.
- The single-ticket prompt and window name remain unchanged; only a batch of two or more uses the
  batch prompt and `<home>-<N>tickets` name.
- First-message contents and extra prompts are passed literally, never evaluated by a shell.
- Existing Home Option and Ticket APIs keep their current behaviour.

## States and failure

Spawn accepts only non-deleted tickets in **Ready** status and does not transition them. On success
one tmux window exists running one opencode process for the whole batch, and the caller receives the
deduplicated ids and window/session identifiers. On failure the endpoint returns one of the listed
failure codes, no window is created, nothing is retried automatically, and the user may retry from
the same selection. Window/process lifetime belongs to tmux/opencode; ticketbox does not track or
clean up windows. The client prunes selection to eligible visible tickets on every list update and
clears it after a successful spawn.

## Boundaries

- **tmux** (external): ticketbox invokes the tmux CLI resolved through login-shell PATH. It writes
  by creating one window in the chosen existing session; it never creates or kills sessions, and
  attached clients switch to the new window as before. A dead tmux server between listing and
  window creation maps to `SPAWN_FAILED` or `SPAWN_NO_TMUX_SESSION` as for single Spawn.
- **opencode** (external): launched once per Spawn request with one generated `ses_` session id and
  one first message; the agent itself calls the ticketbox HTTP API to move each ticket through
  followed and done. Ticketbox does not wait for or check the agent's outcome.

## Testing Decisions

Tests verify public behaviour at existing seams; no HTTP/tmux call happens inside the domain tests.

- **Spawn domain service seam** (existing spawn tests with a fake launcher): batch of two or more
  ids builds the batch prompt and `<home>-<N>tickets` window name, preserves order and deduplicates,
  rejects mixed Homes, non-ready/deleted/unknown tickets, trims/validates ids, and creates exactly
  one window. Catches contract and validation regressions; misses real tmux/opencode execution.
- **Web HTTP handler seam** (`POST /ticket/spawn` through the miso router with the fake launcher):
  accepts `ticketIds`, legacy `id`, rejects both, returns `ticketIds` and window/session fields,
  and maps failures to the listed error codes. Misses browser rendering.
- **Pure frontend logic seam** (`ticket-logic.js` via node tests): selection pruning rules
  (current-page/ready/same-Home), disabled-state derivation for other-Home rows, bulk bar
  visibility, Spawn payload shape (`ticketIds` array, agent default), and error message helper.
  Misses actual DOM event wiring; the embedded HTML/JS is covered by the existing syntax/input/
  tone checks in `scripts/check.sh`.

## Required Skills

- `miso` — already required by `AGENTS.md`; needed for handler, dbquery reads and misoapi
  regeneration.

## Acceptance Criteria

- [x] Tickets table shows checkboxes only on Ready ticket rows; row checkbox click does not open the
      View Ticket dialog.
- [x] Selecting a ticket disables checkboxes on rows with a different Home; list refresh/filter/page
      changes prune ineligible or non-visible checked ids.
- [x] Bulk action bar appears with agent dropdown and `Spawn selected (N)` while selection is
      non-empty; controls disable while pending; success clears selection, failure keeps it and
      shows the error.
- [x] `POST /ticket/spawn` accepts `ticketIds` plus legacy `id`, rejects both together, returns
      deduplicated `ticketIds`, and reports the documented failure codes including
      `SPAWN_MIXED_HOMES`.
- [x] A batch of two or more tickets creates one window named `<home>-<N>tickets` in the most
      recently active tmux session at the Home Option's absolute path with the batch first message
      including the ordered ids and optional extra prompt.
- [x] A single-ticket spawn keeps its existing prompt and `<home>-<short id>` window name.
- [x] Spawn remains read-only on the database; no ticket status, remark or comment changes.
- [x] Ticketbox skill allows an explicit batch in one session, worked one ticket at a time in order.
- [x] Generated API registration and `doc/api.md` are in sync with misoapi.
- [x] Go tests, frontend logic tests and `scripts/check.sh` pass.

## Out of Scope

- Spawning tickets from different Homes in one request or grouping mixed-Home selections into
  multiple windows.
- A select-all (header) checkbox or cross-page selection.
- Changing the single-ticket prompt or window name, or adding agents beyond `opencode`.
- Changing ticket lifecycle rules or having ticketbox itself mark tickets followed/done.
- Tracking opencode sessions or windows after spawn.

## Further Notes

Originated from ticketbox ticket `201MA1DR51B4HG1M7W762TYEFBN` ("spawn one agent for multiple
tickets"). This changes shipped behaviour covered by the done spawn-agent spec, kept in its own
record as a ticketless spec.
