# Ticket box

**Status:** done

## Problem Statement

Ideas with a decided way of working on them are forgotten between sessions. There is no single place
to drop such a ticket, see what is ready to work on, see what has been done, and record the
deliberate decision to drop an idea. Notes scattered across chat history and scratch files cannot be
filtered by state, searched by keyword, or recovered once deleted by mistake.

## Solution

A local ticket box served by dtc. The user creates tickets from the browser, each carrying a title,
a status, a home (where the work starts), and a description. Tickets move through a fixed lifecycle:
draft → ready → done, with draft or ready closable at any point, and closed reusable by reopening to
draft. The list is searched by keyword across title, home and description, filtered by one or more
statuses, sorted newest first and paged. Deleting a ticket only flags it: it disappears from the list
but stays visible on a Deleted tab, where it can be restored with its status intact. Done tickets are
read-only; closed tickets are read-only until reopened. Every status value, its display label and the
actions a row allows come from the server, so the page holds no copy of the workflow.

## Repos

- dtc — base `main`

## User Stories

1. As the owner of the box, I want to create a ticket with a title, status, home and description, so that an idea is kept with the approach already decided for it.
2. As the owner, I want the status chosen at creation to be draft or ready, so that a ticket I have not committed to plan yet stays distinct from one I am about to start.
3. As the owner, I want title, status, home and description all required on creation, so that a kept ticket is complete enough to act on later.
4. As the owner, I want a draft ticket marked ready, so that the list separates decided-but-unstarted work from undecided ideas.
5. As the owner, I want a ready ticket marked done, so that finished items leave the working set.
6. As the owner, I want to close a draft or ready ticket, so that I can record the decision not to do it without deleting its history.
7. As the owner, I want to reopen a closed ticket back to draft, so that a decision can be reversed.
8. As the owner, I want done to be terminal, so that a finished ticket is never quietly moved back into the workflow.
9. As the owner, I want a done ticket read-only, so that the record of what was finished stays intact.
10. As the owner, I want a closed ticket read-only until reopened, so that the decision recorded while closing it is not edited away.
11. As the owner, I want to edit title, home and description of a draft or ready ticket, so that the ticket keeps matching my intent.
12. As the owner, I want to move status from the ticket's dialog, so that the transition and the fields are handled in one place.
13. As the owner, I want the actions a ticket allows shown on that ticket only, so that an illegal transition is not offered at all.
14. As the owner, I want to filter the list by several statuses at once, so that I can see just the work I care about now.
15. As the owner, I want a keyword search over title, home and description, so that I can find a ticket I half remember.
16. As the owner, I want search case-insensitive, so that I do not have to match capitalisation.
17. As the owner, I want newest tickets first, so that recent ideas surface without sorting.
18. As the owner, I want the list paged at 20 rows, so that a large box still loads instantly.
19. As the owner, I want to reset filters in one click, so that I return to the full list quickly.
20. As the owner, I want to refresh the current page without losing filters, so that I see changes without retyping.
21. As the owner, I want each list row to show title, status, home and last update, so that I can scan without opening tickets.
22. As the owner, I want a ticket dialog to open from its row, so that reading and editing stay in one place.
23. As the owner, I want the dialog to show the status actions available for that ticket, so that I only choose legal moves.
24. As the owner, I want deletion available from the ticket dialog in any status, so that an unwanted ticket leaves the list immediately.
25. As the owner, I want deletion to be a flag, not an erase, so that a decision recorded in a ticket is not lost.
26. As the owner, I want a Deleted tab listing only deleted tickets, so that I can recover one.
27. As the owner, I want the Deleted tab to support the same filters, search and paging, so that recovery works the same way as browsing.
28. As the owner, I want restoring a ticket to clear the flag and keep its status, so that recovery puts the ticket back where it was.
29. As the owner, I want deleted tickets absent from the normal list even when they match the filters, so that the working set stays clean.
30. As the owner, I want each tab to load its own data when opened, so that I do not wait for data I am not looking at.
31. As the owner, I want the page to open in Chrome when dtc starts, so that the box is one command away.
32. As the owner, I want the box reachable on localhost only, so that nothing about it is exposed on the network.
33. As the owner, I want status labels and the option list to come from the server, so that adding or renaming a status never needs a frontend change.
34. As a later agent, I want the same list and search endpoints the page uses, so that checking tickets needs no separate API.
35. As the owner, I want an illegal transition rejected with a clear error code, so that the rule is enforced by the server, not only the page.
36. As the owner, I want an edit or delete confirmed before it fires, so that a misclick does not change a ticket.

## Implementation Decisions

- One repository, one spec. New package per concern following the miso layering already in place: web layer registers routes and decodes requests, domain layer owns ticket rules, data access lives with the domain package for this size of service.
- The domain layer owns every rule: validation, status transitions, read-only rules for done and closed, soft-delete visibility, search and paging. Handlers decode, call one domain function, and return its result; the page never decides legality.
- Persistence uses GORM on the existing miso SQLite connection. The schema comes from the model struct and is applied with `AutoMigrate` at startup, per the repo's AGENTS.md; no DDL snapshot file is maintained.
- Ticket statuses are the four values `draft`, `ready`, `done`, `closed`, with display labels `Draft`, `Ready`, `Done`, `Closed`. The server returns value, label and whether the value may be chosen at creation; the page renders the label the server sends and falls back to the raw value.
- Legal transitions: draft → ready, draft → closed, ready → done, ready → closed, closed → draft. `done` has no outgoing transition. A transition to the current status, or any pair not listed, is rejected.
- Creation accepts status `draft` or `ready` only; `done` and `closed` are rejected at creation.
- Fields are editable only while the ticket is `draft` or `ready` and not deleted. A `done` ticket is fully read-only; a `closed` ticket accepts only reopening to `draft` and deletion.
- Validation: title, home and description are trimmed and required non-empty at creation; title and home are also limited to 512 characters. On update, title and home keep the same rule; description may be cleared. The limits are returned by the server so the form applies the same numbers.
- Search is one keyword matched case-insensitively as a literal substring against title, home and description, combined with an optional set of statuses; an empty keyword and an empty status set mean no such filter. `%` and `_` in the keyword match themselves, not as wildcards. Case folding is ASCII-only, the limit of SQLite's `lower()`. Results are ordered by creation time descending, record id descending as tiebreak; record ids are ULIDs, so they increase with creation time.
- Paging: `page` defaults to 1, `size` defaults to 20. A negative `page` or `size`, or a `size` above 200, is a validation failure; zero means "not supplied". Responses carry the page, size, total count and that page's tickets.
- Deletion sets a flag and leaves status untouched; restore clears the flag. Both are idempotent: deleting an already-deleted ticket or restoring a live one changes nothing and returns the ticket as it stands. The normal list excludes flagged tickets unconditionally; the deleted list includes only flagged tickets.
- Both list views return, per ticket, the fields the page shows plus whether it is editable, whether it is deletable, whether it is restorable, and which statuses it may move to.
- HTTP surface, all JSON, no authentication, bound to loopback:
  - `GET /ticket/list` — page, size, repeated `status` values, `q`.
  - `GET /ticket/deleted` — same parameters, deleted tickets only.
  - `POST /ticket/create` — title, home, description, status.
  - `POST /ticket/update` — id, title, home, description.
  - `POST /ticket/status` — id, target status.
  - `POST /ticket/delete` — id.
  - `POST /ticket/restore` — id.
- List responses also carry the status option list (value and label) and the title/home length limits, so the page holds no workflow copy.
- Error responses carry a code and a message. Codes: `TICKET_NOT_FOUND`, `TICKET_READ_ONLY`, `INVALID_TRANSITION`, `VALIDATION_FAILED`. An unknown ticket id yields `TICKET_NOT_FOUND` for update, status change, delete and restore.
- The frontend is plain JavaScript with no build step, served from the embedded static files: one page with two tabs (Tickets, Deleted), a shared filter row, a paged table, a New Ticket dialog for creation and a ticket dialog for viewing, editing and acting on an existing ticket.
- The page follows the repo's frontend conventions: Title Case labels, one field per column, long description cut with a tooltip rather than wrapped, filters and keyword search firing on settled input (roughly 300 ms debounce) and returning to page 1, each tab loading its own data on activation, a write refetching the list it changed, a confirmation before each state change, refresh beside the filters and reset once filters exist, and a dialog capped at the viewport height with a scrolling body.
- Orchestration: no cache, no distributed lock. Each write holds a per-ticket mutex from the read until its statement returns, so two requests for one ticket cannot both pass a rule check; different tickets do not block each other. No database transaction is used — the mutex, not a lock escalation, is what serialises a ticket's writes. There is no cross-system write, so no idempotency key or ordering guarantee is needed.
- Startup: SQLite file resolution and `AutoMigrate` run during bootstrap; the browser opens once the server is up, as already wired.

## Testing Decisions

- Good tests observe behaviour through the seam and survive refactoring: no assertions on internal helpers, no queries issued to verify a write when the seam already returns the result.
- Two seams are proposed. First, the domain ticket service — create, update, transition, delete, restore, list, deleted list — tested against a real temporary SQLite database. It carries the lifecycle, read-only rules, validation, soft-delete visibility, search matching, ordering and paging. Second, the HTTP handlers — request decoding, filter parameters, response shape and error codes — tested through the router with the miso test environment. It carries the contract, not the rules.
- Prior art: the existing config test in this repo (a real SQLite file under a temp home) and miso's own sqlite and web testing conventions.
- The frontend has no automated tests. It is verified manually in the browser against the spec's acceptance criteria and the repo's frontend verification reference.

## Contracts

### Data

One table, `ticket`. One row per ticket. `record_id` is the ticket's id: generated by the application (`idutil.New()`, 27 characters) before the row is written, it is the primary key and the only key any interface addresses.

| Column | Type | Null | Default | Meaning |
|---|---|---|---|---|
| record_id | text(27), primary key | no | — | ticket id, application-generated |
| title | text | no | — | ticket title, ≤512 characters |
| home | text | no | — | where the work starts, ≤512 characters |
| description | text | no | `''` | free text, no length cap |
| status | text | no | — | one of draft, ready, done, closed |
| trace_id | text(32) | no | `''` | audit: trace of the last write |
| created_at | datetime | yes | current time | creation time |
| created_by | text(255) | no | `''` | audit: creator |
| updated_at | datetime | yes | current time | last write time |
| updated_by | text(255) | no | `''` | audit: last writer |
| deleted | integer (boolean) | no | 0 | soft-delete flag |

Index intent: an index on status and creation time serves the filtered, ordered list; the keyword search scans and needs no index.

### Interfaces

`GET /ticket/list` and `GET /ticket/deleted`

| Field | Type | Required | Notes |
|---|---|---|---|
| page | integer | no | default 1; zero means not supplied, a negative value is a validation failure |
| size | integer | no | default 20, maximum 200; zero means not supplied, a negative value or one above 200 is a validation failure |
| status | string, repeated | no | each value one of the four statuses; unknown value is a validation failure |
| q | string | no | trimmed; empty means no keyword; `%` and `_` match literally |

Response: `page`, `size`, `total`, `statuses` (array of `{value, label, creatable}`, where `creatable` is true only for draft and ready), `maxTitleLen`, `maxHomeLen`, `tickets` (array).

Ticket entry: `id` (the 27-character record id, a string), `title`, `home`, `description`, `status`, `createdAt`, `updatedAt`, `editable`, `deletable`, `nextStatuses` (array of status values), `restorable` (true only for a deleted ticket, and present on every entry so one renderer serves both lists).

`POST /ticket/create` — `title`, `home`, `description`, `status` (all required; status draft or ready). Response: the created ticket entry.

`POST /ticket/update` — `id` (the record id), `title`, `home`, `description`. Response: the updated ticket entry.

`POST /ticket/status` — `id` (the record id), `status` (target). Response: the updated ticket entry.

`POST /ticket/delete` — `id` (the record id). Response: the ticket entry with `deletable` false.

`POST /ticket/restore` — `id` (the record id). Response: the ticket entry with `restorable` false.

Failure codes: `VALIDATION_FAILED` (missing or invalid field, unknown status value — an unknown target status included — out-of-range paging), `TICKET_NOT_FOUND`, `TICKET_READ_ONLY` (field edit or status change on a done, closed or deleted ticket; reopening a closed ticket is the exception), `INVALID_TRANSITION` (a known target status that the ticket's current status may not move to). Validation runs before the lookup, so an unknown status value on an unknown id is `VALIDATION_FAILED`, not `TICKET_NOT_FOUND`.

### Config

No new configuration keys. The existing `dtc.open-url` and `sqlite.file` are unchanged. Title and home limits are contract values returned by the API, not configuration.

## Invariants

- A ticket's status is always one of draft, ready, done, closed.
- A `done` ticket never changes status and never changes title, home or description.
- A `closed` ticket changes only by reopening to draft.
- A deleted ticket is invisible to the normal list regardless of filters, and visible only on the deleted list.
- A deleted ticket accepts no field edit and no status change, only restoring.
- Restoring a ticket never changes its status.
- Soft-deleting never removes a row and never changes status.
- Only the server decides which transitions and actions are legal; the page renders what it is told.
- Every list response's `total` counts the filtered set, not the page.

## States and Failure

States: `draft`, `ready`, `done`, `closed`; terminal: `done`. Deleted is a flag orthogonal to status and can be set from any status; restore returns the ticket to its unchanged status.

Legal transitions: draft → ready, draft → closed, ready → done, ready → closed, closed → draft.

Failure handling: a rejected request changes nothing and returns its code with a message. Partial success does not exist — each request touches one ticket. No retry logic and no background work; a failed request is retried by the user pressing the action again.

## Boundaries

- Browser client: the page is the only client of the API; it reads and writes through the endpoints above and holds no workflow rules of its own.
- SQLite file at `~/.dtc/dtc.db`: dtc is its only writer. No other system reads it. Schema changes are applied by `AutoMigrate` at startup.
- No external service, no message, no cache. If the database cannot be opened the process fails at startup, which is the intended behaviour.
- No rate limiting: the server binds loopback and serves one user, so no untrusted traffic reaches it.

## Required Skills

- `miso` — web layer, routing, DTO and handler conventions, sqlite middleware, error handling.
- `tdd` and `code-review` — the build loop, per the workflow.

## Acceptance Criteria

- [x] A ticket can be created with title, status, home and description, with status limited to draft or ready.
- [x] Creating with a missing or blank required field is rejected with `VALIDATION_FAILED`.
- [x] The four legal transitions succeed; every other pair is rejected — `INVALID_TRANSITION` when the ticket is not read-only, `TICKET_READ_ONLY` when it is.
- [x] A done ticket rejects field edits and status changes with `TICKET_READ_ONLY`.
- [x] A closed ticket rejects field edits with `TICKET_READ_ONLY` and accepts reopening to draft.
- [x] Deleting a ticket hides it from the normal list, keeps its status, and leaves it visible on the deleted list.
- [x] Restoring a deleted ticket brings it back to the normal list with its previous status.
- [x] The normal list never contains a deleted ticket, with or without filters.
- [x] The list is filtered by multiple statuses and by a case-insensitive keyword over title, home and description.
- [x] The list is ordered newest first and paged 20 per page, with a total count over the filtered set.
- [x] The page shows the tabs, filter row, table, pager and dialogs described above, with status labels and row actions taken from the server.
- [x] Every state change asks for confirmation first, and a successful write refetches the list it changed.
- [x] The deleted tab reuses the same filters, search and paging and offers restore per row.
- [x] The API is reachable on loopback only and requires no authentication.

## Out of Scope

- Authentication, users, permissions, and any non-local exposure.
- Hard delete, bulk delete, bulk restore.
- Ticket ordering or priority, tags, attachments, comments.
- Markdown rendering or rich text in description.
- The agent-facing skill or MCP surface for reading tickets; the API is the only interface this spec defines.
- Export, import, sync, or backup of the database.
- Notifications, reminders, deadlines.

## Further Notes

The repo's AGENTS.md records that the app's tickets are unrelated to the workflow tickets in
`.scratch/`; the app's own workflow for changing dtc still uses this spec and its tickets.
