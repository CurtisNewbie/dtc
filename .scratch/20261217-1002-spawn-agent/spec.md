**Status:** done

## Problem Statement

A **Ready** **Ticket** records an idea and its decided approach, but starting an agent on it is
manual: find the repository checkout, open a tmux window there, and type the ticketbox
instructions with the ticket id and any project-specific skills or workflow. **Home Options** exist
only as names, so dtc does not know where the work lives or what extra instructions the agent needs.

## Solution

A **Home Option** gains two optional, editable fields: an absolute path and an extra prompt. From
the View Ticket dialog of a **Ready** **Ticket**, the user picks an agent (only `opencode` for now)
and clicks **Spawn**. dtc matches the ticket's **Home** to an active **Home Option**, validates its
absolute path, creates a new window in the most recently active tmux session at that path, and
launches `opencode` with a fresh session id and the first user message built from the ticket id and
the **Home Option**'s extra prompt. An attached tmux client sees and switches to the new window.
The dialog closes on success; failures appear in the dialog. Spawn itself leaves the ticket's
**Status** at **Ready**; the spawned agent moves it to **Followed**.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want to save an optional absolute path on a Home Option, so that Spawn knows
   where to start work for tickets with that Home.
2. As a dtc user, I want to save an optional extra prompt on a Home Option, so that Spawn can inject
   project-specific skills to load and workflows to follow into the agent's first message.
3. As a dtc user, I want to edit or clear the absolute path and extra prompt of an existing Home
   Option, so that moved checkouts and changed instructions stay current.
4. As a dtc user, I want both new fields to be optional on create and edit, so that existing Home
   Options and ticket entry keep working unchanged.
5. As a dtc user, I want to see a Home Option's absolute path in the Homes table, so that I can
   tell which Homes are ready to Spawn.
6. As a dtc user, I want Home Option search, ordering, uniqueness and deletion behaviour to stay
   unchanged, so that the new fields do not disturb the existing Homes feature.
7. As a dtc user, I want the View Ticket dialog for a Ready Ticket to show a Spawn button and an
   agent dropdown defaulting to `opencode`, so that I can start work without leaving dtc.
8. As a dtc user, I want Spawn hidden for draft, followed, done, closed and deleted tickets, so that
   only Ready Tickets can start an agent.
9. As a dtc user, I want a clear inline error when Spawn cannot run — no matching active Home
   Option, empty path, non-absolute path, missing directory, no tmux session, missing tool, or an
   unsupported agent — so that I know what to fix.
10. As a dtc user, I want a successful Spawn to close the View Ticket dialog, so that I can return
    to the list and watch the new tmux window.
11. As a dtc user, I want Spawn to add a new window to the most recently active tmux session, so
    that a tmux client already attached to that session sees the new opencode session automatically.
12. As a dtc user, I want Spawn to reject the request when no tmux session exists, so that nothing
    is silently created detached where I cannot see it.
13. As a dtc user, I want the new tmux window named `dtc-<short id>` from the ticket's record id, so
    that the window is recognisable and tied to its ticket.
14. As a dtc user, I want the window's working directory set to the Home Option's absolute path, so
    that the agent starts in the right checkout.
15. As a dtc user, I want the agent launched as an interactive opencode TUI with a generated `ses_`
    session id and the first user message auto-submitted, so that the agent starts working
    immediately.
16. As a dtc user, I want the first user message to contain the ticketbox instructions with the
    selected ticket id and the Home Option's extra prompt in place of `<extra_prompt>`, so that the
    agent follows the ticketbox workflow.
17. As a dtc user, I want an empty extra prompt to omit the placeholder line, so that the message
    stays clean.
18. As a dtc user, I want extra prompt text with quotes, newlines or shell metacharacters passed
    literally to opencode without shell interpretation, so that any instructions are safe.
19. As a dtc user, I want `tmux` and `opencode` resolved through my login shell PATH, so that Spawn
    works when the desktop app is launched from Finder without a login-shell environment.
20. As a dtc user, I want Spawn to match the ticket's Home to an active Home Option
    case-insensitively, so that `dtc` and `DTC` reach the same Home Option.
21. As a dtc user, I want Spawn to leave the ticket Ready, so that the spawned agent's own ticketbox
    skill moves it to Followed with its session id.
22. As a dtc user, I want to be able to Spawn again later for the same Ready Ticket, so that a
    closed window or failed run can be retried.
23. As a dtc user, I want the agent dropdown to send the chosen agent name to the backend, so that
    more agents can be added later without changing the UI shape.
24. As a dtc developer, I want Spawn's tmux interaction behind a test seam, so that Go tests verify
    validation, prompt building and tmux arguments without a real tmux server or opencode binary.
25. As a dtc developer, I want the generated API registration and API docs updated with the new
    Home Option fields and Spawn endpoint, so that misoapi drift checks stay green.

## Implementation Decisions

- **Home Option fields.** Add `absolutePath` and `extraPrompt` to the Home Option record, entry
  DTO, create/update requests and list response. Both are optional strings; missing or whitespace
  is stored as the empty string; values are trimmed of leading and trailing whitespace, preserving
  internal newlines. Create and update accept both fields; update replaces all three editable
  fields (name, absolute path, extra prompt), so an omitted JSON field clears it. Home Option
  uniqueness, ordering, search, delete and pagination stay as they are. Re-running `misoapi` keeps
  generated registration and API docs in sync.
- **Home Options UI.** The Add/Edit Home Home Option dialog gains an optional single-line
  `Absolute Path` input and an optional multi-line `Extra Prompt` textarea, sent on create and
  update and pre-filled on edit. The Homes table gains an `Absolute Path` column showing the value
  (blank when empty). Extra prompt is edited only in the dialog. New inputs carry the repo's
  required input attributes.
- **Spawn endpoint.** A new HTTP API starts a Spawn from a ticket id and agent name. Request fields:
  `id` (ticket record id) and `agent` (agent identifier). Response fields: `ticketId`, `agent`,
  `sessionId`, `tmuxSession`, `windowName`. Only agent `opencode` is supported; any other or empty
  agent is rejected.
- **Spawn validation.** The spawn domain layer — not the HTTP handler — owns validation and
  ordering: require supported agent; load the ticket; require it exists, is not deleted, and has
  **Status** `ready`; match the ticket's **Home** case-insensitively against active Home Options;
  require a match with an `absolutePath` that is non-empty, absolute, and an existing directory.
  Then resolve binaries, list sessions, choose a session, generate the session id and prompt, and
  create the window. Any failure returns a failure code and a human-readable message shown by the
  UI; no partial window is created on validation failure.
- **Tmux target.** List tmux sessions and choose the most recently active one — greatest session
  activity time; ties break on last-attached time, then creation time, then lexicographically
  greatest session name. If tmux is
  not found, `list-sessions` fails because no server/sessions exist, or the list is empty, reject
  Spawn; never create a detached session. Add a new window to that session without `-d`, so the
  session's current window changes and attached clients see it automatically.
- **Window identity.** Window name is `dtc-<short id>`, where short id is the first 8 characters of
  the ticket's record id as stored (e.g. `dtc-201MA0TN`). Window working directory is the Home
  Option's absolute path. Repeated Spawn calls create a new window each time.
- **Binary resolution.** `tmux` and `opencode` are resolved through the user's login shell PATH, so
  Finder-launched dtc finds tools in login PATH (currently tmux 3.4 and opencode v2.5.1). Resolve
  both before creating the window; a missing tool rejects Spawn with a message naming it.
- **Session id and launch command.** Generate the session id as `ses_` followed by lowercase,
  unpadded RFC 4648 base32 (alphabet `a-z2-7`) of 16 bytes from `crypto/rand` (26 characters after
  `ses_`). Launch the resolved opencode binary in the new window as an interactive TUI with
  `--session <session id> --prompt <message>`; do not pass `--auto`, `run`, a model/agent flag, or
  a directory argument (the window's working directory is the directory).
- **Safe argument passing.** Do not interpolate the prompt, extra prompt, paths or binary paths into
  a shell string. Pass the resolved opencode binary path, session id and first message to the tmux
  window as environment variables using tmux's environment option, and run a fixed shell command
  that `exec`s the opencode binary with `"$DTC_SESSION_ID"` and `"$DTC_PROMPT"` quoted. Quotes,
  newlines and shell metacharacters in the message arrive literally.
- **First user message.** Build the message from this template, replacing the `<ticket-id>` token
  with the ticket's record id:

  ```
  Load ticketbox skill, work on ticket <ticket-id>
  Update the ticket as "followed" with remark.
  <extra_prompt>
  Once you are done, set the ticket from ticketbox as done with remark.
  ```

  Replace the `<extra_prompt>` line with the trimmed Home Option extra prompt. When the extra
  prompt is empty, omit that line entirely.
- **No ticket mutation.** Spawn performs no database write, changes no ticket status, adds no
  comment and updates no Home Option. It reads a snapshot of the ticket and active Home Option at
  request time; no lock or cache is involved.
- **Frontend Spawn UI.** The View Ticket dialog footer shows an agent dropdown (only option
  `opencode`, selected by default) and a `Spawn` button only while the viewed ticket has **Status**
  `ready` and is not deleted/restorable. While Spawn is pending, view dialog actions are disabled;
  errors appear in the existing view dialog error area; on success call the existing close-view
  action. The dropdown value is sent as `agent`; no client-side path or Home validation is done.
- **Orchestration ownership.** The HTTP handler decodes the request and calls one spawn domain
  function, which performs the ordered reads/validations/commands above; tmux execution and
  login-shell binary lookup sit behind a launcher seam injected for tests. The handler stays thin.

## Contracts

### Data

Table `home_option` gains two columns (GORM AutoMigrate; no separate DDL):

| Column | Type | Nullability | Default | Meaning |
|---|---|---|---|---|
| `absolute_path` | text | not null | `''` | Optional directory where Spawn starts work |
| `extra_prompt` | text | not null | `''` | Optional text injected into the Spawn message |

Cardinality: `home_option` has at most one row per `record_id` (primary key), and at most one active
row per folded name (enforced in the create/update code under the package write lock; database has
no unique index). Spawn reads at most one active row by folded name — one match, never a list.
Deleted Home Options are excluded from the match.

Home Option JSON entry adds `absolutePath` and `extraPrompt` strings; create/update requests accept
the same keys.

### Interfaces

| API | Request fields | Response data fields | Failure codes |
|---|---|---|---|
| `POST /home-option/create` | `name`, `absolutePath` (optional), `extraPrompt` (optional) | existing entry + `absolutePath`, `extraPrompt` | existing `VALIDATION_FAILED` |
| `POST /home-option/update` | `id`, `name`, `absolutePath` (optional), `extraPrompt` (optional) | existing entry + `absolutePath`, `extraPrompt` | existing `VALIDATION_FAILED`, `HOME_OPTION_NOT_FOUND` |
| `GET /home-option/list` | existing paging/search | each entry includes `absolutePath`, `extraPrompt` | existing |
| `POST /ticket/spawn` | `id`, `agent` | `ticketId`, `agent`, `sessionId`, `tmuxSession`, `windowName` | `VALIDATION_FAILED`, `SPAWN_AGENT_UNSUPPORTED`, `TICKET_NOT_FOUND`, `TICKET_NOT_READY`, `SPAWN_HOME_NOT_FOUND`, `SPAWN_PATH_MISSING`, `SPAWN_PATH_INVALID`, `SPAWN_TMUX_UNAVAILABLE`, `SPAWN_OPENCODE_UNAVAILABLE`, `SPAWN_NO_TMUX_SESSION`, `SPAWN_FAILED` |

Failure code meanings: `VALIDATION_FAILED` — missing id/agent or malformed request;
`SPAWN_AGENT_UNSUPPORTED` — agent not `opencode`; `TICKET_NOT_FOUND` — unknown record id;
`TICKET_NOT_READY` — ticket deleted or status not `ready`; `SPAWN_HOME_NOT_FOUND` — no active Home
Option matches the ticket's Home; `SPAWN_PATH_MISSING` — matched Home Option has empty absolute
path; `SPAWN_PATH_INVALID` — path is not absolute or is not an existing directory;
`SPAWN_TMUX_UNAVAILABLE` / `SPAWN_OPENCODE_UNAVAILABLE` — login-shell resolution failed or tool
could not be executed; `SPAWN_NO_TMUX_SESSION` — tmux reports no session; `SPAWN_FAILED` — creating
the window failed. Error `msg` is human-readable and shown verbatim in the dialog.

### Config

None. No new config keys; login shell and tool names are fixed application behavior, and no
default agent/config knob is introduced (only `opencode` is supported).

## Invariants

- Home remains free text on tickets; Home Options never constrain or rewrite tickets.
- Spawn never writes to the database and never changes a ticket's Status, delete flag, remarks or
  comments.
- A Spawn request is all-or-nothing at the window level: any validation or resolution failure
  leaves no tmux window behind.
- Active Home Option names stay unique case-insensitively; deleted rows never match Spawn.
- Extra prompt and first message contents are passed literally, never evaluated by a shell.
- Existing Home Option and Ticket APIs keep their current behaviour for requests without the new
  fields.

## States and failure

Spawn accepts only tickets in **Ready** status that are not deleted. It does not transition ticket
status. On success a new tmux window exists running opencode; the caller gets the identifiers. On
failure the endpoint returns one of the listed failure codes, no window is created, no retry is
performed automatically, and the user may retry from the open dialog or later. tmux/opencode
process lifetime belongs to tmux/opencode: dtc does not track or clean up windows; closing a
window is the user's action. A failed tmux `new-window` maps to `SPAWN_FAILED`; a dead tmux server
between listing and window creation likewise fails with `SPAWN_FAILED` (or no-session if listing
fails).

## Boundaries

- **tmux** (external): dtc invokes the tmux CLI resolved through login shell PATH. dtc writes by
  creating one window in the chosen existing session; it never creates or kills sessions, never
  sends keys, never attaches. Reads: `list-sessions` with format fields for activity/attachment/
  creation/name. Ordering guarantee: selection is a snapshot; if the session disappears before
  window creation, Spawn fails rather than retrying another session. No idempotency key; each call
  is a new window.
- **opencode** (external): dtc resolves the binary path but does not manage the process after
  starting it. The window command creates or continues the generated session id; because the id is
  fresh, opencode creates a new interactive session with the prompt as its first user message and
  stays interactive. dtc requires opencode CLI v2 semantics for `--session`/`--prompt`; older v1 is
  not supported.
- **Login shell** (external): used only to resolve binary paths; failure or missing tool rejects
  Spawn before any tmux mutation.

## Testing Decisions

Tests assert external behaviour only. Prior art: Home Option domain and web handler tests use a
temporary SQLite database through the repo's shared test helper; frontend logic is tested as pure
functions through Node's test runner; misoapi drift is checked by the repo check script.

Agreed seams:

1. **Home Option domain/HTTP tests**: extend existing tests to cover optional `absolutePath` and
   `extraPrompt` on create/update/list, trimming, clearing on update, and error codes unchanged.
2. **Spawn domain/HTTP tests**: exercise `POST /ticket/spawn` and its domain function with a fake
   launcher seam that substitutes login-shell binary lookup, tmux session listing and tmux
   window creation (no real tmux or opencode). Assert failure codes and messages for each rejection,
   the most-recent-session selection, window name/cwd, environment-passed session id and message,
   message template with and without extra prompt, literal special characters, session id format,
   and no success on failure.
3. **Frontend logic tests**: add pure helper coverage for Spawn control visibility (ready and not
   deleted only), agent option/default, request payload, and pending/error behavior; plus embedded
   frontend checks in the repo check script. A frontend diff also follows dev-flow's
   frontend-verification reference.

## Required Skills

- `miso` — HTTP handler/DTO annotations, misoapi regeneration, Go conventions.
- `tdd` — implementers write failing tests first at the agreed seams.

## Acceptance Criteria

- [x] Home Option create, update and list carry optional `absolutePath` and `extraPrompt`; existing
      Home Option behaviour and tests stay green.
- [x] Homes UI Add/Edit dialog edits both optional fields; Homes table shows the absolute path.
- [x] `POST /ticket/spawn` validates agent, ticket existence/ready/deleted, active Home Option
      case-insensitive match, and absolute existing directory path, returning the listed failure
      codes.
- [x] Successful Spawn creates a new window named `dtc-<first 8 record id chars>` in the most
      recently active tmux session, with cwd at the Home Option's absolute path, and rejects when
      no tmux session exists.
- [x] Spawn launches the login-shell-resolved opencode binary interactive TUI with a generated
      `ses_` base32 session id and the exact first message template containing the ticket id and
      trimmed extra prompt substitution (line omitted when empty), passed safely without shell
      interpolation.
- [x] Spawn leaves the ticket unchanged in status Ready and can be repeated.
- [x] View dialog shows agent dropdown (opencode) and Spawn only for ready non-deleted tickets;
      shows inline errors; closes on success; disables actions while pending.
- [x] Generated API registration/docs updated (misoapi drift check passes).
- [x] Go tests, frontend logic tests, and `scripts/check.sh` pass.

## Out of Scope

- Agents other than `opencode` (the dropdown shape leaves room for them later).
- Creating or killing tmux sessions, switching/attaching tmux clients, or cleaning up windows.
- Changing ticket status or comments from Spawn itself.
- Storing default agent or per-ticket spawn history.
- Editing ticket Home values from the View dialog.
- Supporting opencode CLI v1.
- Further tmux user configuration (prefix keys, session naming config, per-home tmux session
  choice).

## Further Notes

- Home Option absolute path and extra prompt are plain optional text; validation of path existence
  happens only at Spawn time.
- The user's environment had an old opencode v1.18.10 symlink in the system bin directory; it was
  removed out of band, and login shell now resolves opencode v2.5.1 and tmux 3.4.
- Prompt template wording is a contract; do not paraphrase it in code.
