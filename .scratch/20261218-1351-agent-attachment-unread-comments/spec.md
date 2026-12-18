**Status:** done

## Problem Statement

Ticketbox Spawn starts an agent in a tmux window, then forgets which agent, tmux session and window
it created. The user cannot return to a spawned agent, cannot tell whether it is still running, and
has no action that brings its tmux window back into view.

Ticketbox also stores agent Comments on a Ticket without recording whether the user has read them.
The ticket table gives no signal that a Ticket gained Comments, so the user has to open every Ticket
to discover them. Computing the count after loading a page of Tickets would add one query per row,
which the table cannot afford.

## Solution

Ticketbox records an Agent Attachment for every Ticket in a Spawn batch: the agent, opencode session
id, tmux session and tmux window. A Ticket has at most one Agent Attachment, shared with the other
Tickets of its latest Spawn, and it is cleared when the Ticket moves to Done, returns to Ready, is
Closed, or is Deleted. The View dialog shows the Agent Attachment's agent, tmux session and window
name, its live Running or Not Running state, and a Show Agent button while running. The backend
checks tmux every 3 seconds, caches running state in memory and notifies the frontend over SSE when
state changes. Show Agent selects the tmux window for attached tmux clients, or opens macOS Terminal
attached to the session when no tmux client is attached.

Ticketbox stores the read point for each Ticket's Comments on the server. Each ticket entry in the
ticket list carries its unread Comment count, computed from columns on the Ticket row in the same
query, with no per-ticket queries. The ticket table shows a small red numbered circle beside the
Title when unread Comments exist. Opening the View dialog marks the Comments loaded at that moment
as read; Comments appended while the dialog stays open remain unread until the next open. Existing
Comments present when the feature is first deployed start as read.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want Ticketbox to remember the agent it spawned for a Ticket, so that I can return
   to that agent later.
2. As a user, I want every Ticket in a multi-ticket Spawn to point at the same spawned agent, so
   that opening any Ticket in the batch shows the agent working on the batch.
3. As a user, I want a later Spawn of the same Ticket to replace its previous Agent Attachment, so
   that the Ticket always points at the agent most recently started for it.
4. As a user, I want the Agent Attachment cleared when a Ticket moves to Done, returns to Ready, is
   Closed, or is Deleted, so that stale agent links do not attach to inactive Tickets.
5. As a user, I want a Ticket in Followed to keep its Agent Attachment while the agent works on it,
   so that I can still display the agent during the work.
6. As a user, I want the ticket table to stay free of agent details, while the View dialog shows
   the attached agent, its tmux session and window name, so that row layout stays unchanged and
   details live where Ticket information already lives.
7. As a user, I want the View dialog to show whether the attached agent is Running or Not Running,
   so that I know whether the agent is still alive before acting on it.
8. As a user, I want the Show Agent button to appear only while the agent is Running, so that I am
   not offered an action that cannot work.
9. As a user, I want Show Agent to switch attached tmux clients to the agent's tmux window, so that
   clicking it brings the running agent into view.
10. As a user, I want Show Agent to open macOS Terminal attached to the agent's tmux session and
    window when no tmux client is attached, so that the action still displays the agent when tmux
    is only running in the background.
11. As a user, I want Ticketbox to notice within about 3 seconds that a spawned agent stopped, so
    that the View dialog updates without manual refresh.
12. As a user, I want the View dialog to update from SSE notifications when the agent's running state
    changes, so that the status and Show Agent button stay current.
13. As a user, I want the ticket table to show a small red numbered circle beside a Ticket's Title
    when unread Comments exist, so that I can see at a glance which Tickets gained Comments.
14. As a user, I want the circle hidden when a Ticket has no unread Comments, so that the table stays
    quiet for read Tickets.
15. As a user, I want opening a Ticket's View dialog to mark the Comments shown at that moment as
    read, so that the circle clears once I have seen them.
16. As a user, I want a Comment appended while a View dialog stays open to remain unread until the
    next open, so that reading is tied to opening the Ticket rather than to leaving the dialog open.
17. As a user, I want the unread count computed in the ticket list query without one query per
    Ticket, so that list performance stays independent of page size.
18. As a user, I want existing Comments to count as read when the feature first appears, so that the
    new indicator starts clean and only reports Comments added afterwards.
19. As a user, I want reading Comments and appending Comments to leave the Ticket's Updated At
    unchanged, so that list ordering and row tooltips do not shift because of Comment activity.
20. As a user, I want a spawned Ticket's Updated At unchanged by recording its Agent Attachment, so
    that Spawn still does not change Ticket fields.

## Implementation Decisions

- The domain concept is an Agent Attachment: the record of the agent, opencode session id, tmux
  session and tmux window created for a Ticket by its latest Spawn. The ticket domain owns the
  stored attachment and clears it; the spawn domain owns launching, checking and displaying agents.
- A Spawn batch creates one shared agent spawn record linked from each Ticket in the batch. A Ticket
  holds at most one link. A later Spawn replaces the Ticket's link. An agent spawn record with no
  linked Tickets is deleted; spawn history is not kept. An old tmux window is not killed when its
  link is replaced or cleared.
- Agent Attachment creation or clearing does not change Ticket fields or Updated At; clearing happens
  in the same transaction as the status move or delete that triggers it. Spawn does not change
  Ticket Status.
- Running state is derived, never persisted. A backend checker runs one tmux query for all attached
  agents on startup and every 3 seconds, keeps the current Running or Not Running value per
  Attachment in memory, and emits an event when any value changes. tmux unavailable, target window
  missing, or a dead pane means Not Running. When no Agent Attachments exist the tmux query is
  skipped.
- The SSE stream keeps the existing `tickets-changed` event and adds an `agent-attachments-changed`
  event whose data is JSON listing the affected Ticket ids. Attachment creation, replacement,
  clearing and running state changes emit it. The frontend listens for it, quietly refreshes the
  ticket page, and updates the open View dialog's attachment section so the status and Show Agent
  visibility stay current.
- Show Agent verifies the target window is live, selects the stored tmux window for attached tmux
  clients, and when no tmux client is attached opens macOS Terminal attached to the stored tmux
  session with that window selected. A missing or dead window flips the cached state to Not Running,
  emits the status event, and rejects the action. Terminal or tmux command failure rejects the
  action with an error. Show Agent never changes the agent process or Ticket.
- The View dialog shows the Agent Attachment section only when an attachment exists. It shows agent
  name, tmux session name, window name, Running or Not Running, and the Show Agent button only while
  Running.
- Comment read state is a last-read count per Ticket stored on the server, compared with a maintained
  Comment count on the Ticket row. Appending a Comment increments the Comment count in the same
  transaction and leaves read state alone. Marking read sets the last-read count to the current
  Comment count in one transaction. Neither operation changes Updated At.
- Existing Tickets receive a one-time startup backfill after schema migration: their Comment count
  becomes the decoded length of their stored Comments and their last-read count starts equal to it,
  so existing Comments start read. New Tickets start with both counts at 0.
- The ticket list computes unread counts from the Ticket row columns inside its existing list query.
  It issues no per-Ticket query for Comments or read state.
- Opening the View dialog loads Comments, then marks the Ticket read through the API. A Comment
  appended after that mark remains unread until the next open, because the View dialog does not
  live-refresh Comments. Marking read notifies the ticket change stream so the table badge clears.
- The unread indicator is a small red numbered circle inside the Title cell beside the Title text.
  The Title stays one line with its existing end truncation and tooltip; the circle is not
  truncated. The circle is absent when the unread count is 0.
- The 3-second check interval is a fixed code constant, not a configuration key. No new configuration
  keys are added.
- Orchestration ownership: web handlers stay thin. The ticket domain owns attachment persistence,
  clear-on-transition and read-state writes; the spawn domain orchestrates Spawn (launch tmux, then
  persist attachments in one transaction, killing the new window best-effort if persistence fails),
  the background running checker, and Show Agent (verify target, then select window or open
  Terminal). The checker holds the only cache, an in-memory status map refreshed every 3 seconds and
  on attachment changes; there is no lock shared with database writes, and status reads never block
  the list query.

## Testing Decisions

Good tests cross public seams and observe user-visible behaviour:

- Ticket domain seam with a temporary SQLite database: Spawn attachment recording shared across a
  batch, latest-Spawn replacement, orphan spawn record deletion, clearing on status targets Done,
  Ready, Closed and Delete, keeping attachment on Ready to Followed, restore unattended, and no
  Updated At change from attachment writes. Unread state: append increases unread and Comment
  count, mark read resets unread, read allowed on Done and Closed, deleted rejected, baseline
  backfill treats existing Comments as read, and Updated At unchanged by Comment append and mark
  read. This seam catches state and query correctness but not tmux interaction.
- Spawn domain seam with fake tmux and terminal launchers, matching the existing spawn tests: Spawn
  records the shared Agent Attachment only after a successful window launch, replaces a previous
  attachment, and kills the created window best-effort when persistence fails. Checker compares one
  tmux listing against cached states, flips on window disappearance or dead pane, tolerates tmux
  failure as Not Running, and emits change notifications only on state change. Show Agent selects
  the window when clients are attached, opens Terminal when none are attached, rejects not attached
  or not running, and flips cache state on a missing window. Launcher argument and output parsing
  tests cover the new tmux subcommands. This seam catches orchestration and boundary behaviour but
  not HTTP payloads or database persistence.
- HTTP seam with temporary SQLite and the existing fake spawn launcher pattern: ticket list entries
  include `unreadCommentCount` and `agentAttachment`; mark-read and Show Agent endpoints return the
  specified payloads and error codes; SSE stream emits `agent-attachments-changed` with affected
  Ticket ids; Spawn failure paths leave no attachment. A query-count test seeds many Tickets with
  Comments and asserts the ticket list executes a fixed number of database queries independent of
  Ticket count, catching N+1 regressions. Existing comment, spawn and ticket endpoint tests stay
  green.
- Frontend logic seam in the existing Node test file: Title cell view model carries unread badge
  visibility and count, View model carries attachment details, Running button visibility and
  mark-read call ordering after Comments load, status update handling from the new SSE event, and
  Show Agent button state. Source checks cover new markup attributes and keep existing check scripts
  green.
- Full verification runs the repo check script, which covers build, Go tests, app/install checks,
  misoapi drift, embedded JS syntax, attribute and tone checks, and Node tests.

## Required Skills

None beyond `miso`, required by `AGENTS.md`.

## Acceptance Criteria

- [x] Spawn records one shared Agent Attachment for all Tickets in its batch, replacing each
      Ticket's previous attachment; orphaned agent spawn records are deleted.
- [x] Agent Attachments are cleared when a Ticket moves to Done, returns to Ready, is Closed, or is
      Deleted, and survive Ready to Followed; restore leaves no attachment.
- [x] Recording or clearing an Agent Attachment does not change Ticket Title, Home, Description,
      Status or Updated At.
- [x] A 3-second backend check (and startup check) derives Running or Not Running from one batched
      tmux query, caches it in memory, and emits `agent-attachments-changed` with affected Ticket
      ids on change.
- [x] Ticket list entries include `agentAttachment` with agent, tmux session, window name and
      running state, or null.
- [x] Show Agent selects the tmux window for attached clients, opens macOS Terminal attached when
      no client is attached, rejects missing or stopped agents, and is shown only while Running in
      the View dialog.
- [x] The View dialog shows agent name, tmux session, window name, Running or Not Running, and the
      Show Agent button only while Running; status updates arrive through SSE without manual
      refresh.
- [x] Ticket list entries include `unreadCommentCount` computed inside the list query with no
      per-ticket queries.
- [x] The ticket table shows a small red numbered circle beside the Title for unread Comments and
      hides it at 0, keeping title truncation and tooltip intact.
- [x] Opening the View dialog marks the Comments loaded at that moment read; Comments appended
      while the dialog stays open remain unread until the next open.
- [x] Existing Comments start read after the one-time startup backfill; new Tickets start with
      zero comment and read counts.
- [x] Appending a Comment increments the Comment count, marking read resets unread, and neither
      changes Updated At.
- [x] The repo check script passes.

## Out of Scope

- Killing or worrying about an old agent's tmux window after a respawn replaces its attachment.
- Attachment history and a View dialog list of earlier agents.
- Showing agent status or an agent button in the ticket table row.
- Auto-refreshing or live-marking Comments while a View dialog stays open.
- Manual mark-unread and per-Comment read state.
- Unread indicators in the deleted view.
- Changing Spawn validation, batch ordering, prompt text or window naming.
- Windows, Linux or non-macOS terminal integration for Show Agent.
- A configurable polling interval.

## Further Notes

- This spec merges ticketbox Tickets `201MA3KVEBECBYV3EVMS52WBE4K` (Agent Attachment) and
  `201MA3KR6WTKSX0NGYSWMBAHR5R` (unread Comments) into one record; implementation tickets keep the
  two features as separate slices.
- `GLOSSARY.md` adds the term Agent Attachment.

## Contracts

### Data

Ticket row additions:

| Column | Type | Nullability / default | Meaning |
|---|---|---|---|
| `comment_count` | INTEGER | Nullable only before backfill; new rows set 0 | Number of Comments in the Ticket's Comments array |
| `last_read_comment_count` | INTEGER | Nullable only before backfill; new rows set 0 | Comment count captured when the Ticket was last marked read |
| `agent_spawn_id` | TEXT | Nullable; no default | Latest Agent Attachment's agent spawn id |

Agent spawn table:

| Column | Type | Nullability / default | Meaning |
|---|---|---|---|
| `record_id` | TEXT | Primary key | Agent spawn record id using the repo's record id convention |
| `agent` | TEXT | NOT NULL | Spawned agent name, currently `opencode` |
| `session_id` | TEXT | NOT NULL | Agent session id generated by Spawn |
| `tmux_session` | TEXT | NOT NULL | tmux session name |
| `tmux_window_id` | TEXT | NOT NULL | Stable tmux window id used to find the window |
| `tmux_window_name` | TEXT | NOT NULL | tmux window name displayed in the View dialog |
| `created_at` | timestamp | NOT NULL | Spawn time stored with the repo's `atom.Time` column convention |

Data guarantees:

- One Ticket holds zero or one Agent Attachment, enforced by the single nullable `agent_spawn_id`
  column. One agent spawn row holds one or more linked Tickets for its live lifetime; a row with
  zero linked Tickets is deleted in the same transaction that clears the last link.
- Every Ticket row has `comment_count` and `last_read_comment_count` non-null at runtime;
  `last_read_comment_count` never exceeds `comment_count`.
- Comments stay in the existing Comments JSON column; `comment_count` always equals its decoded
  array length after append and migration.

### Interfaces

Ticket list entry additions on each ticket returned by `GET /ticket/list`:

| Field | Type | Meaning |
|---|---|---|
| `unreadCommentCount` | integer | `comment_count - last_read_comment_count`; 0 when none |
| `agentAttachment` | object or null | Present when the Ticket has an Agent Attachment |
| `agentAttachment.agent` | string | Agent name |
| `agentAttachment.tmuxSession` | string | tmux session name |
| `agentAttachment.tmuxWindow` | string | tmux window name |
| `agentAttachment.running` | boolean | Latest cached running state |

New endpoints:

| Call | Purpose | Failure codes |
|---|---|---|
| `POST /ticket/comments/read` body `{"id":"<recordId>"}` | Mark the Ticket's Comments read; returns `{"id":"<recordId>","unreadCommentCount":0}`; notifies `tickets-changed` | `VALIDATION_FAILED` missing id; `TICKET_NOT_FOUND` unknown id; `TICKET_READ_ONLY` deleted Ticket |
| `POST /ticket/agent/show` body `{"id":"<recordId>"}` | Display the attached agent's tmux window; returns `{"action":"tmux"}` when attached clients were switched or `{"action":"terminal"}` when Terminal was opened | `VALIDATION_FAILED` missing id; `TICKET_NOT_FOUND` unknown id; `AGENT_NOT_ATTACHED` no attachment; `AGENT_NOT_RUNNING` target window missing or dead; `AGENT_SHOW_FAILED` tmux or Terminal command failure |
| `GET /ticket/attachment?id=<recordId>` | Fetch the current Agent Attachment for an open View dialog as `{"agentAttachment": object or null}` in the same shape as the list entry, so SSE updates reach the dialog even when the Ticket is not on the current page or tab | `VALIDATION_FAILED` missing id; `TICKET_NOT_FOUND` unknown id |

SSE events on `GET /ticket/events`:

| Event | Data | When |
|---|---|---|
| `tickets-changed` | `changed` | Existing Ticket mutation behaviour, including mark-read |
| `agent-attachments-changed` | JSON `{"ticketIds":["<recordId>", ...]}` | Attachment created, replaced, cleared, or running state changed for one or more Tickets |

Existing `POST /ticket/spawn` request and response fields stay unchanged; it additionally records
the shared Agent Attachment.

### Config

No new configuration keys. The running-check interval is a fixed 3-second constant owned by the
backend checker.

## Invariants

- A Ticket has at most one Agent Attachment before and after every operation.
- All Tickets of one Spawn point to one agent spawn row; agent spawn rows with no linked Tickets do
  not persist.
- An Agent Attachment survives Ready to Followed, is created without changing Ticket Status, and is
  cleared when a Ticket moves to Done, returns to Ready, is Closed, or is Deleted; a restored Ticket
  has no attachment.
- Running state is never stored in the database; it is the latest value produced by the backend
  checker and is false when tmux cannot confirm a live window.
- Show Agent is valid only for an attached Ticket whose cached state is Running; it never starts,
  stops or changes an agent.
- Ticket list responses compute unread counts from the Ticket row in the list query and issue no
  per-Ticket comment or read-state queries.
- `unreadCommentCount` equals `comment_count - last_read_comment_count` and is never negative.
- Appending a Comment increments `comment_count` only; marking read sets `last_read_comment_count`
  to the current `comment_count`; neither changes Ticket Updated At.
- Opening the View dialog marks only the Comments present at load time as read; later appends stay
  unread until the next open.
- Existing Tickets' Comments start read after the startup backfill; new Tickets start with both
  counts at 0.

## States and failure

- Agent Attachment states: absent, or attached with derived Running or Not Running state. Spawn
  success attaches and replaces; status moves to Done, Ready or Closed or a delete clear it;
  restore leaves it absent; a failed Spawn leaves it unchanged.
- If tmux window creation succeeds but attachment persistence fails, Ticketbox tries to kill that
  new tmux window best-effort and returns an error; no attachment is recorded.
- If the checker's tmux query fails, cached states become Not Running and the next successful check
  emits changes; there is no retry beyond the 3-second cadence.
- If Show Agent finds the target window missing or dead, it records Not Running, emits
  `agent-attachments-changed`, and returns `AGENT_NOT_RUNNING`. If tmux or Terminal launching fails,
  it returns `AGENT_SHOW_FAILED` without changing attachment records.
- Unread count grows on Comment append and resets on mark read. Mark read fails on a deleted Ticket
  with `TICKET_READ_ONLY`; all non-deleted statuses may be marked read. A failed mark-read leaves
  the unread count unchanged.
- Starting a read-mark request when the View dialog opens is idempotent; repeating it keeps the
  count at 0.

## Boundaries

- tmux: Ticketbox creates windows through the existing Spawn launcher, queries windows and clients
  every 3 seconds in one batched listing, selects windows and switches attached clients for Show
  Agent. It does not change tmux configuration or kill agents except the best-effort rollback of a
  window whose attachment failed to persist. tmux unavailable means Not Running; Show Agent returns
  `AGENT_SHOW_FAILED`.
- macOS Terminal: Ticketbox opens Terminal attached to the stored tmux session with the target
  window selected only when tmux reports no attached clients. Opening failure returns
  `AGENT_SHOW_FAILED` with no fallback terminal.
- SQLite: the single local database is the source for Tickets, Comments, Agent Attachments and read
  state. Schema changes and the one-time comment/read backfill run at startup before HTTP traffic.
  List reads stay a single query for ticket rows plus the existing image loading query.
- Single local user: read state is global across the desktop app and browser, not per user or
  device.
