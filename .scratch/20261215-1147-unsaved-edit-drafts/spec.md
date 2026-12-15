**Status:** done

## Problem Statement

Unsaved changes in dtc live only in browser localStorage. That is good when the service is down,
but the unsaved work does not survive the browser's storage being cleared and is not kept anywhere
the service owns. A user wants a ticket's unsaved changes — both a new ticket being composed and
edits to an existing ticket — to be saved in the browser first and regularly mirrored into the
database, so the work is protected yet the browser remains usable while the service is down.

## Solution

The browser stays the first write: each edit is written to localStorage on the existing debounce.
Every three seconds, any unsaved edit that has not yet reached the server is posted to it, and a
failed post is retried until it succeeds. On load the browser compares its local copy against the
server copy by edit time and keeps the newer one.

The database stores unsaved edits in two tables: one for new-ticket edits (many allowed, each with
its own generated record id) and one for existing-ticket edits (one per ticket). New-ticket edits
are offered through a picker showing each draft's title and modified time; an existing ticket's
edit draft is offered only by the chip in its dialog, never loaded automatically. An hourly sweep
deletes edits older than seven days and ticket edits whose ticket is gone or no longer editable.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want my unsaved edits written to the browser immediately, so that a closed tab
   does not lose typing even if the service is unreachable.
2. As a dtc user, I want my unsaved edits mirrored to the database every few seconds, so that
   clearing browser storage or opening the box elsewhere does not lose them.
3. As a dtc user, I want the server sync to retry while dirty and to continue after I close the
   dialog, so that a service restart does not silently drop the mirrored copy.
4. As a dtc user, I want composing several new tickets at once to keep each as its own unsaved
   edit, so that switching ideas does not overwrite one with another.
5. As a dtc user, I want the new-ticket chip to open a picker listing each draft's title and
   modified time, so that I can pick the one I mean.
6. As a dtc user, I want to click a picker entry to see the draft's details and then resume or
   discard it, so that I know what I am restoring.
7. As a dtc user, I want a new-ticket draft to exist only once both title and description are
   entered, so that half-empty forms do not pile up as drafts.
8. As a dtc user, I want clearing the title or description of a new-ticket draft to drop the draft,
   so that an abandoned form leaves nothing behind.
9. As a dtc user, I want the create dialog to open blank and offer existing drafts only through
   the chip, so that a new ticket never starts with unexpected text.
10. As a dtc user, I want an existing ticket's unsaved edits kept per ticket in the database, so
    that the draft is not lost if the browser copy is.
11. As a dtc user, I want an existing ticket's draft offered only when I click Resume in the chip,
    so that freshly typed text is never replaced by an older draft.
12. As a dtc user, I want a chip to mark an edit that is saved locally but not yet backed up, so
    that a service outage is visible.
13. As a dtc user, I want unsaved edits to disappear once the ticket is created or saved, or when I
    discard them, so that finished work leaves no drafts behind.
14. As a dtc user, I want unsaved edits older than seven days and ticket edits whose ticket is no
    longer editable to be swept hourly, so that the tables do not grow with dead drafts.
15. As a dtc user, I want old localStorage drafts dropped, so that the new shape starts from one
    consistent rule.
16. As an agent reading the dtc database, I want each unsaved edit row readable with its field
    payload and edit time, so that I can inspect drafts without the browser.

## Implementation Decisions

- **Vocabulary.** The GLOSSARY term is **Unsaved edit**: unsaved changes to a ticket, either a new
  ticket being composed or edits to an existing one. `Draft` stays the ticket Status only; the
  spec and code avoid calling unsaved edits "drafts".
- **Two tables.** New-ticket edits and existing-ticket edits live in separate tables
  (`new_ticket_edit`, `ticket_edit`), each a GORM model applied by `AutoMigrate` on startup. Per
  ADR-0001 there is no hand-written DDL snapshot.
- **Payload as JSON.** Each row carries a JSON payload column plus a real `edited_at` column.
  New-ticket payload fields: `title`, `home`, `description`, `status`. Ticket-edit payload fields:
  `title`, `home`, `description`. Whole field set on every save.
- **Record ids.** Both tables use an application-style 27-character `record_id` as primary key,
  same shape as a Ticket's record id. Because the browser writes first and may be offline, the
  browser mints the `record_id` when a new-ticket edit is created; the server validates the format
  (leading `2` followed by 26 Crockford base32 characters, the same form `idutil.New` produces) and
  upserts by it. `ticket_edit` also carries `ticket_record_id` with a unique index: one edit row
  per ticket.
- **Timestamps.** `editedAt` is epoch milliseconds, supplied by the browser as the edit time and
  stored verbatim in `edited_at`. Both local and server copies compare on the same value; no
  timezone handling, no separate server clock. The newest `editedAt` wins.
- **New-ticket edit lifecycle.** The create dialog opens blank and starts without a record id. The
  first edit where both title and description are non-empty (trimmed) mints a `record_id` and
  creates the edit in localStorage and on the server; later edits update by that id. Clearing
  either title or description while such an edit exists drops it locally and on the server.
  Closing a dialog that never crossed the threshold creates nothing. Resuming an edit keeps its
  record id.
- **Ticket-edit lifecycle.** Any change to title, home or description of an editable ticket
  against the ticket's current values creates or updates that ticket's single edit row (a fresh
  `record_id` on first change, updated by id afterwards). Returning all fields to the ticket's
  values, a successful Save, or Discard deletes the row locally and on the server.
- **Restore rules.** New-ticket edits resume only through the picker: the chip opens a list of
  rows showing title and modified time; clicking a row shows its fields; Resume loads them into
  the create dialog, Discard removes the row. The chip itself shows only the modified time of
  the newest edit (and the count when more than one). Existing-ticket edits resume only through
  the chip's Resume in that ticket's dialog, never automatically, even when the draft is newer
  than the ticket.
- **Local storage.** Browser storage mirrors both tables keyed by `record_id`, with the payload,
  `editedAt`, and a dirty flag. Pending deletions are tracked locally too. The old keys
  (`dtc.draft.new`, `dtc.draft.ticket.<id>`) are deleted on load, not migrated.
- **Sync protocol.** Local writes happen on the existing 500 ms debounce. A separate 3-second
  timer posts every dirty row (save) and every pending deletion (discard) to the server and keeps
  retrying until the server confirms; it keeps running after the dialog closes while anything is
  dirty. While a row stays dirty after a failed post, the chip marks it as saved locally, not yet
  backed up.
- **Merge on load.** Load local rows and the server's rows, joining by `record_id`: the newer
  `editedAt` wins and is written back to the older side; a local row absent on the server is
  pushed; a pending local deletion is re-sent. A server-ticket edit is only usable while its
  ticket is editable.
- **Sweep.** A miso cron task runs hourly and deletes `new_ticket_edit` rows older than 7 days,
  `ticket_edit` rows older than 7 days, and `ticket_edit` rows whose ticket is missing, deleted, or
  in a status that is not editable (only draft and ready are editable). Reads do not filter by
  age or orphan state.
- **Orchestration.** The domain layer (`internal/editdraft`, beside the ticket domain) owns all
  reads, writes, the newest-wins upsert guard, and the sweep, and exposes it to thin HTTP handlers
  and the cron task. The browser owns local storage, the merge decision, and the dirty set. There
  is no lock and no cache: single-user local service, each write is one row upsert by primary key.
- **API surface.** Separate endpoints per kind, no kind discriminator:
  `POST /edit-draft/new/save`, `GET /edit-draft/new/list`, `POST /edit-draft/new/discard`,
  `POST /edit-draft/ticket/save`, `GET /edit-draft/ticket`, `GET /edit-draft/ticket/list`,
  `POST /edit-draft/ticket/discard`.
  The generated API docs are regenerated with the handlers.
- **Validation.** New-ticket save requires non-empty trimmed title and description, and a status
  that is creatable (draft or ready). Ticket-edit save requires the ticket to exist
  (`TICKET_NOT_FOUND`) and be editable (`TICKET_READ_ONLY`). Field limits follow the ticket's
  title and home limits. Validation failures return `VALIDATION_FAILED`. Discard is idempotent:
  discarding an unknown row succeeds. `GET /edit-draft/ticket` returns null data when the ticket
  has no edit.

## Contracts

### Data

Table `new_ticket_edit` — many rows allowed, one per minted `record_id`:

| column | type | null | default | key / index |
|---|---|---|---|---|
| record_id | 27-char string | no | — | primary key; supplied by the browser, unique by key |
| payload | JSON text | no | — | object `{title, home, description, status}`, all strings |
| edited_at | 64-bit integer (epoch ms) | no | — | indexed; browser-supplied edit time |

Table `ticket_edit` — many rows, at most one per ticket:

| column | type | null | default | key / index |
|---|---|---|---|---|
| record_id | 27-char string | no | — | primary key; supplied by the browser, unique by key |
| ticket_record_id | 27-char string | no | — | unique index; one edit per ticket, enforced in the database |
| payload | JSON text | no | — | object `{title, home, description}`, all strings |
| edited_at | 64-bit integer (epoch ms) | no | — | indexed; browser-supplied edit time |

Cardinality: `new_ticket_edit` is one row per `record_id` (no duplicate ids by primary key);
`ticket_edit` is whatever count its unique `ticket_record_id` allows — at most one row per ticket.

### Interfaces

All responses use the existing envelope `{errorCode, msg, error, data}`.

- `POST /edit-draft/new/save`
  Request: `recordId` string, `title` string, `home` string, `description` string, `status`
  string, `editedAt` int64. Response data: `{recordId, title, home, description, status,
  editedAt}` — the stored row after the newest-wins guard, so the client learns when it lost.
  Failures: `VALIDATION_FAILED`.
- `GET /edit-draft/new/list`
  Response data: `{edits: [{recordId, title, home, description, status, editedAt}]}`, ordered by
  `editedAt` descending. No failure codes.
- `POST /edit-draft/new/discard`
  Request: `recordId` string. Response data: empty. Idempotent: an unknown `recordId` succeeds.
- `POST /edit-draft/ticket/save`
  Request: `recordId` string, `ticketId` string, `title` string, `home` string, `description`
  string, `editedAt` int64. Response data: `{recordId, ticketId, title, home, description,
  editedAt}` — stored row after the newest-wins guard. Failures: `VALIDATION_FAILED`,
  `TICKET_NOT_FOUND`, `TICKET_READ_ONLY`.
- `GET /edit-draft/ticket`
  Request: query `ticketId` string. Response data: `{recordId, ticketId, title, home,
  description, editedAt}` or null data when the ticket has no edit. No failure codes.
- `GET /edit-draft/ticket/list`
  Response data: `{edits: [{recordId, ticketId, title, home, description, editedAt}]}`, ordered by
  `editedAt` descending. Used by the load merge so a server-only ticket edit repopulates localStorage.
  No failure codes.
- `POST /edit-draft/ticket/discard`
  Request: `recordId` string. Response data: empty. Idempotent: an unknown `recordId` succeeds.

### Config

No config keys: the 500 ms local debounce, 3-second sync tick, 7-day retention and hourly sweep
are constants, not knobs. Changing any of them is a code change.

## Invariants

- `record_id` is 27 characters — a leading `2` and 26 Crockford base32 characters — in both
  tables and equals the key the browser holds; the server rejects any other form with
  `VALIDATION_FAILED`.
- `ticket_edit` holds at most one row per `ticket_record_id`.
- A stored payload always holds the whole field set for its kind; a new-ticket payload always has
  trimmed non-empty `title` and `description` and a creatable `status`.
- A save with `editedAt` not greater than the stored row's `edited_at` leaves the stored row
  unchanged and returns it. A save with a strictly greater `editedAt` replaces it.
- Discard deletes by `record_id` and is a no-op for an unknown id.
- Reads never filter by age, ticket state or orphan state; only the hourly sweep deletes.
- `editedAt` is stored and compared verbatim; no server clock, no timezone conversion.

## States and failure

- Client edit states: clean (local equals server), dirty (local newer or absent on server),
  pending deletion (local gone, server row may still exist). A confirmed save or discard clears the
  state; `editedAt` equality counts as clean.
- A failed request — transport error or server error — keeps the row dirty and is retried on the
  next 3-second tick until confirmed. Repeats are safe because save is an upsert keyed by
  `record_id` with the newest-wins guard and discard is idempotent.
- A terminal rejection (`VALIDATION_FAILED`, `TICKET_NOT_FOUND`, `TICKET_READ_ONLY`) stops the
  retry: the local edit is dropped, since it cannot become valid by retrying.
- Service down: local writes proceed, the chip marks the edit unsaved; the server catches up on
  later ticks or on the next load's merge.
- Sweep deletes rows older than 7 days in both tables and `ticket_edit` rows whose ticket is
  missing, deleted, or in a status other than draft or ready. Sweep failure logs and retries on the
  next hourly run.

## Boundaries

- **Browser localStorage ↔ dtc server.** Browser writes localStorage first, server second; the
  server is the durable copy, and after a merge the newer `editedAt` wins on both sides. Ordering
  guarantee: per row, the highest `editedAt` accepted by the server is what stays. Idempotency key:
  `record_id` plus `editedAt` comparison. When the server is down, local writes and the dirty set
  carry the work and the 3-second retry replays it later; when localStorage is empty, the server's
  rows repopulate it during the load merge.
- **Hourly sweep ↔ tables.** The dtc server owns both tables; no other writer. The sweep is the
  only cleanup path.

## Testing Decisions

- Tests check external behavior only: rows observed through public domain functions and HTTP
  responses through the router, never private helpers or SQL side channels.
- Two agreed seams:
  1. **HTTP handlers** through the miso gin router, following the existing ticket handler tests:
     save/list/discard contract per kind, newest-wins upsert, validation and error codes, the
     null result for a ticket with no edit, and the idempotent discard.
  2. **Edit-draft domain service** over a temporary real SQLite database, following the existing
     ticket domain tests: row creation and update by record id, one row per ticket enforced by
     unique index, 7-day expiry and orphan sweep (missing, deleted, non-editable tickets; gone
     older rows kept), and the list ordering.
- Frontend JavaScript has no test harness in this repo; it is covered by code review, and a
  browser check only if the user asks for one.

## Required Skills

- `miso` — misoapi handler annotations and regeneration with `doc/api.md`, dbquery/GORM models and
  AutoMigrate, miso cron task, error codes.
- `tdd` — the two agreed seams.
- `code-review` — before handover.
- `frontend-code-review` — review of the browser diff.
- `frontend-verification` — only if a browser check is requested.

## Acceptance Criteria

- [x] `new_ticket_edit` and `ticket_edit` exist on startup via AutoMigrate with the columns,
      keys, uniqueness and indexes in this spec.
- [x] Every unsaved edit is written to localStorage on the 500 ms debounce and posted to the
      database within 3 seconds, retried until confirmed, including after the dialog closes.
- [x] A failed post marks the edit as saved locally but not backed up in the chip.
- [x] Loading the page merges local and server copies for both kinds by `editedAt`, newest wins,
      pushing local newer rows and pending deletions and repopulating localStorage from server-only
      rows.
- [x] A new-ticket edit is created only when both title and description are non-empty, minted
      with its own 27-character record id; clearing either drops it.
- [x] The new-ticket chip shows the newest modified time and count; it opens a picker showing
      each edit's title and modified time with detail view, Resume and Discard.
- [x] A ticket edit is one row per ticket, created on any field change, offered only by the
      ticket dialog's chip, never auto-loaded, and deleted on save or discard.
- [x] Old `dtc.draft.*` localStorage keys are removed on load without migration.
- [x] The hourly sweep removes rows older than 7 days and ticket edits whose ticket is missing,
      deleted or not editable; reads do not filter.
- [x] `go test ./...` and `go build ./...` pass; `doc/api.md` documents the new endpoints.
- [x] New UI copy does not call an unsaved edit a "draft"; the glossary carries the **Unsaved edit**
      term.

## Out of Scope

- Drafts shared between users or browsers beyond the server copy; no merge UI, no conflict dialog.
- Editing drafts via the picker without resuming them.
- Migration of existing localStorage drafts.
- Any change to the ticket Status machine or the `Draft` status.
- Configurable intervals, retention length or table names.
- Browser-side test harness.

## Further Notes

- Existing hand-written ticket handler tests repeat route declarations because miso's generated
  registration does not expose a list; the new endpoints follow the same pattern.
- Local-storage shape, sync tick details and chip wording beyond what the acceptance criteria pin
  are left to implementation.
