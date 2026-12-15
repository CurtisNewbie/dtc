# Home Options

**Status:** done

## Problem Statement

The Home field on a Ticket is free text, so the owner has to remember each repository name and type
it again for every new Ticket. A typo or an inconsistent spelling creates a different Home value
that searches and filtering do not group with the intended one.

## Solution

Saved Home Options give the owner a curated list of Home values that can be added, listed, searched,
renamed and logically deleted from a new **Homes** tab. The Home field on New Ticket and Edit Ticket
remains free text and offers active Home Options through remote autocomplete, so the owner can pick
a saved value or type an arbitrary one. Home Options start empty and never seed from existing
Tickets; changing or deleting a Home Option never changes any Ticket.

## Repos

- dtc — base `main`

## User Stories

1. As the owner, I want a Home Option list to start empty, so that only values I consciously save appear as suggestions.
2. As the owner, I want to add a Home Option by name, so that a frequently used Home is available for later Tickets.
3. As the owner, I want leading and trailing whitespace trimmed from a Home Option name, so that accidental spaces do not create duplicate-looking entries.
4. As the owner, I want a blank or whitespace-only Home Option name rejected, so that no empty suggestion exists.
5. As the owner, I want a Home Option name capped at the same 512-character limit as Ticket Home, so that saved values remain valid Ticket Homes.
6. As the owner, I want active Home Option names to be unique ignoring case, so that "dtc" and "DTC" cannot both appear as suggestions.
7. As the owner, I want the original casing of a Home Option name preserved, so that the saved label reads as I typed it.
8. As the owner, I want a duplicate active Home Option rejected with a clear validation error, so that I can correct the name.
9. As the owner, I want a Homes tab after Deleted, so that saved Home values live in their own view without disturbing ticket tabs.
10. As the owner, I want the Homes tab to page through active Home Options, so that the list stays usable as it grows.
11. As the owner, I want active Home Options ordered newest first, so that the most recently added entry appears at the top.
12. As the owner, I want to search Home Options by a case-insensitive substring, so that I can find a saved Home without remembering its exact spelling.
13. As the owner, I want Home Option search to treat wildcard characters literally, so that a name containing `%`, `_` or `\` searches for those characters.
14. As the owner, I want Home Option search to fire on settled input for any non-empty trimmed keyword, so that typing quickly does not send a request per keystroke.
15. As the owner, I want Refresh and Reset on the Homes tab, so that I can reload the current page or clear filters back to page 1.
16. As the owner, I want to rename an active Home Option, so that a typo or changed name can be corrected without deleting and re-adding it.
17. As the owner, I want a rename that collides with another active Home Option rejected, so that active-case-insensitive uniqueness holds.
18. As the owner, I want a rename to change only the saved Home Option, so that existing Tickets and their Home values remain untouched.
19. As the owner, I want renaming a Home Option to pass through a confirmation step, so that a state change is deliberate.
20. As the owner, I want to logically delete a Home Option after a confirmation naming the target and consequence, so that hidden values stop appearing as suggestions.
21. As the owner, I want a deleted Home Option to stay hidden with no restore view, so that the list reflects the permanent removal.
22. As the owner, I want the same Home name to be addable again after deletion as a new Home Option, so that a name is not reserved forever by an old hidden row.
23. As the owner, I want deleting a Home Option to leave existing Tickets unchanged, so that Ticket history is not rewritten.
24. As the owner, I want duplicate Home Option submissions disabled while a request is pending, so that a double click does not create repeats.
25. As the owner, I want write failures shown in the dialog without closing it, so that I can correct the name and retry.
26. As the owner, I want a successful add to close the dialog and refresh the Homes list, so that the new entry is visible immediately.
27. As the owner, I want a successful rename or delete to refresh the Homes list from the server, so that the screen does not drift from stored data.
28. As the owner, I want the Homes tab to use the existing table, pager, dialog, dark-mode and confirmation conventions, so that the new screen fits the app.
29. As the owner, I want Home autocomplete on New Ticket, so that I can select an active Home Option instead of remembering and typing it.
30. As the owner, I want Home autocomplete on Edit Ticket, so that editing a Ticket's Home gets the same suggestions as creating one.
31. As the owner, I want the Home field to remain free text, so that I can still enter a Home that is not saved as a Home Option.
32. As the owner, I want no suggestions fetched on focus with an empty input, so that opening the field does not run an unnecessary query.
33. As the owner, I want a hint while the Home input is empty and suggestions only after non-empty trimmed input, so that the autocomplete behavior is clear.
34. As the owner, I want autocomplete to search active Home Options by case-insensitive substring after a 300ms debounce, so that results stay relevant and bounded.
35. As the owner, I want stale autocomplete responses ignored, so that a slower response for an older keyword cannot replace current suggestions.
36. As the owner, I want selecting a suggestion to fill the Home input while leaving it editable, so that I can adjust the value if needed.
37. As the owner, I want autocomplete failures to keep the typed Home usable, so that the form never blocks on suggestion loading.
38. As the owner, I want Home Option API documentation generated with the rest of the HTTP API, so that the endpoints are described accurately.
39. As a maintainer, I want domain and HTTP tests covering Home Option behavior and contract, so that rules and payload shapes stay pinned.
40. As a maintainer, I want existing Ticket creation, update, listing and ticket Home validation unchanged, so that this feature adds suggestions without altering Ticket behavior.

## Implementation Decisions

- **Home Option** is the domain term: a curated, selectable **Home** value. The Ticket's Home field
  remains free text and is not constrained to saved Home Options. New Ticket and Edit Ticket only
  add suggestions.
- The Home Option table starts empty on every fresh deployment; no seeding from existing Ticket
  Home values runs. The table is added through GORM `AutoMigrate`, and the repo keeps no DDL
  snapshot, per ADR-0001.
- A Home Option carries an application-generated record id, a trimmed non-empty `name` of at most
  512 characters, a `deleted` flag, and created/updated timestamps. It has no audit columns, no
  trace id and no separate display label. The existing ticket-only audit hooks stay unchanged.
- Active Home Option names are unique ignoring case and whitespace trimming, with the original
  casing preserved. Uniqueness is enforced in code among non-deleted rows; deleted rows do not
  reserve their names, and adding a previously deleted name creates a new active row with a new id.
  There is no database unique index because uniqueness applies only to active rows.
- Listing returns active Home Options only, newest first by creation time with record id as the
  stable tie-breaker. The list is paginated with the existing defaults (page 1, size 20, ceiling
  200), rejects negative page or size and size above 200 with `VALIDATION_FAILED`, and filters with
  one trimmed keyword matched case-insensitively as a literal substring of the name.
- A Home Option delete is a one-way logical hide: deleted rows leave the list, search and
  autocomplete and have no restore endpoint or UI. Rename applies only to active rows. Ticketing
  data is never rewritten by Home Option create, rename or delete.
- The API surface is `GET /home-option/list`, `POST /home-option/create`,
  `POST /home-option/update` and `POST /home-option/delete`. The list response carries page, size,
  total, max name length and the page of Home Option entries; mutations return the affected entry.
  Missing or unknown ids use `HOME_OPTION_NOT_FOUND`; invalid fields, duplicates and invalid paging
  use `VALIDATION_FAILED`.
- Orchestration: handlers decode HTTP requests and call one Home Option domain function. The
  domain layer trims and validates input, then for create and update takes a package-level mutex,
  checks for a conflicting active name (excluding the row itself on rename), writes the row and
  releases the lock. Delete loads the row under the same lock, rejects unknown ids, and no-ops when
  already deleted. List/search reads take no lock. There is no cache, no transaction, and writes
  are serialized in the single local process.
- The frontend stays plain JavaScript with no build step. The top navigation appends a **Homes**
  tab after **Deleted**. The Homes tab lists active Home Options with Name, Created At, Updated At
  and Actions columns, a keyword search submitting on settled input for any non-empty trimmed
  keyword with 300ms debounce, Reset, Refresh, pagination, an Add Home dialog, an Edit action for
  renaming, and a Delete action. Rename-save and delete pass through confirmation dialogs naming
  the target and consequence. Writes disable their triggering controls until the request settles,
  refresh the list from the server, and keep dialog errors visible. The tab loads when activated
  and follows the existing dark-mode, viewport-capped dialog, button-gap, escaping and Title Case
  label conventions.
- New Ticket and Edit Ticket Home inputs keep their free-text behavior and gain a suggestion
  dropdown fed by the active Home Option list endpoint. On focus with empty input no request runs
  and a hint tells the user to type; a trimmed non-empty keyword triggers a 300ms-debounced remote
  search showing one bounded page of active matches, newest first. Responses for superseded
  keywords are discarded, suggestions are clickable/selectable, selecting fills the input without
  locking it, and suggestion failures leave the typed value usable. The autocomplete applies to
  both New and Edit; unsaved-edit drafts keep storing Home as free text.
- The generated HTTP API documentation is refreshed with the new endpoints. Existing Ticket
  endpoints, list shape, status lifecycle, delete/restore, unsaved edits and dialogs remain as
  shipped outside the added Home suggestions.

## Contracts

### Data

| Column | Type | Null / default | Intent |
|---|---|---|---|
| `record_id` | text, primary key, 27 chars | not null | Application-generated via `idutil.New`; public `id`; tie-breaker for equal created times. |
| `name` | text | not null | Trimmed, non-empty, at most 512 characters; preserves original casing. |
| `name_folded` | text | not null, default empty | Derived Go lowercase form of `name`, not exposed in JSON; used for Unicode case-insensitive active-name uniqueness and literal substring search. |
| `deleted` | boolean | not null, default false | One-way hidden flag; deleted rows are excluded from all list/search/autocomplete queries. |
| `created_at` | timestamp | not null | Creation time; newest-first ordering. |
| `updated_at` | timestamp | not null | Last rename or delete time. |

- Cardinality: each `id` addresses exactly one row. An active name addresses at most one row
  (case-insensitive, after trimming), enforced in the domain layer. Multiple rows may share a name
  across history when a deleted name is added again, with at most one active at a time.
- Index intent: `(deleted, created_at)` supports active newest-first paging. Active-name uniqueness
  compares `name_folded`; substring search scans active rows with literal case-insensitive
  matching on `name_folded` without a dedicated index because the curated table stays small.
- No columns are added to the Ticket table. No backfill or seed runs when the Home Option table is
  created.

### Interfaces

| Interface | Input | Output / behavior | Failure codes |
|---|---|---|---|
| `GET /home-option/list` | query `page`, `size`, `q` | Active Home Options only, `q` trimmed and matched case-insensitively as a literal substring of `name`; newest first by `created_at`, then `record_id`; default page 1, size 20, max size 200; response fields `page`, `size`, `total`, `maxNameLen` (512), `homeOptions` (array of entries `{id, name, createdAt, updatedAt}`). | `VALIDATION_FAILED` for negative page/size or size above 200. |
| `POST /home-option/create` | JSON `{name}` | Trim, validate, require unique active name ignoring case; create active row and return its entry `{id, name, createdAt, updatedAt}`. | `VALIDATION_FAILED` for blank/too long/duplicate name. |
| `POST /home-option/update` | JSON `{id, name}` | Rename an active row; trim, validate, require unique active name ignoring case excluding itself; update `name` and updated time and return its entry. Existing Tickets unchanged. | `VALIDATION_FAILED` for blank/too long/duplicate name; `HOME_OPTION_NOT_FOUND` for unknown or deleted id. |
| `POST /home-option/delete` | JSON `{id}` | Logically hide the row and return its entry; deleting an already hidden row is a no-op; no restore endpoint. | `HOME_OPTION_NOT_FOUND` for unknown id. |

- Every HTTP response uses the existing miso envelope `{errorCode, msg, error, data}`. Array fields
  are empty arrays, never null.
- The `id` field in payloads is the public record id. The API exposes no deleted listing.

### Config

N/A — no config keys or knobs are added.

## Invariants

- Ticket Home stays free text; Home Option create, rename and delete never write or rewrite Ticket
  rows, including Tickets whose Home matches a renamed or deleted option.
- Active Home Option names are trimmed, non-empty, at most 512 characters, and unique ignoring case.
- Deleted Home Options are hidden from every list, search and autocomplete query and never restored;
  their names may be reused by a new active Home Option with a new id.
- Home Option search matches case-insensitive literal substrings and escapes SQL wildcard characters.
- Homes list order is newest first by creation time, with record id descending as the tie-breaker.
- Existing Ticket API shapes, validation, statuses, search and edits stay unchanged.

## States and failure

- Home Option states: `active` and `deleted`. Legal transition: `active -> deleted`. `deleted` is
  terminal in the product and API; there is no restore transition. A new row may later take the
  same name.
- Rename is legal only in `active`. Update on an unknown or deleted id fails with
  `HOME_OPTION_NOT_FOUND`. Delete on an unknown id fails with `HOME_OPTION_NOT_FOUND`; delete on
  `deleted` is an idempotent no-op.
- Validation failures (`VALIDATION_FAILED`) leave storage unchanged. There is no multi-row write,
  so no partial-success state exists.

## Boundaries

- SQLite is the only system: dtc owns all reads and writes through its local database; there are no
  external services, caches or upstream tables. List/search reads see committed local rows.
- Write ordering: the domain layer takes the package mutex before checking active-name uniqueness
  and holds it through the single insert/update/delete, serializing all Home Option writes in the
  process. Reads do not take the lock and may run concurrently. The app is single-process and
  single-user; no cross-process coordination or transaction is required.
- Frontend requests to the Home Option API have no retry; a failed write stays in the dialog with
  the server message, and a failed read/suggestion request leaves the current list or typed input
  intact.

## Testing Decisions

- Good tests observe external behavior through public boundaries and survive refactoring: no
  assertions on private helpers and no extra queries proving writes already returned by the
  boundary. Expected values come from this spec or known literals.
- Seams:
  - **Home Option domain service** (new seam, real temporary SQLite): create/list/search/paging,
    trim, blank and length validation, case-insensitive active uniqueness preserving casing, rename
    including self-case change and conflict, delete hidden from list, idempotent delete, re-add same
    name creating a new id, newest-first order, literal wildcard search, rename/delete leaving
    Tickets unchanged, and no rows seeded in a fresh database. This catches storage and rules.
  - **HTTP handlers** (existing seam, router with miso test environment): create/list/update/delete
    request and response field names, pagination limits, empty-array shape, max name length,
    failure codes and duplicate handling; existing Ticket handler shapes remain unchanged.
  - **Frontend logic** (existing Node logic-test seam): pure helper decisions for autocomplete
    query eligibility (trimmed non-empty keyword triggers, empty does not), suggestion selection
    and list request/format decisions are tested as plain functions. DOM behavior — Homes tab,
    list/search/pager, add/edit/delete dialogs and confirmations, and autocomplete interaction —
    has no DOM harness and is verified following the frontend-verification reference, asking
    before opening a browser when one is needed.
- Prior art: existing ticket service tests, web handler tests, frontend logic tests and the
  repository check script.

## Required Skills

- `miso` — handler annotations, generated API documentation, GORM `AutoMigrate`, `dbquery`, error codes and tests.
- `tdd` and `code-review` — the build loop and review.
- `frontend-code-review` — review of the browser diff.

## Acceptance Criteria

- [x] A Home Option table exists through `AutoMigrate`, starts empty with no seed/backfill, has the specified columns and leaves the Ticket table and audit hooks unchanged.
- [x] `/home-option/list` returns active entries newest first with paging defaults/limits, literal case-insensitive substring search, `maxNameLen` 512 and empty arrays; invalid paging returns `VALIDATION_FAILED`.
- [x] `/home-option/create` trims, validates, preserves casing and rejects blank, over-length and duplicate active names case-insensitively with `VALIDATION_FAILED`.
- [x] `/home-option/update` renames only an active option under the same validation/uniqueness rules, leaves Tickets unchanged, and returns `HOME_OPTION_NOT_FOUND` for unknown or deleted ids.
- [x] `/home-option/delete` hides the row from list/search/autocomplete, is idempotent, returns `HOME_OPTION_NOT_FOUND` for unknown ids, and re-adding the same name creates a new active id; there is no restore endpoint.
- [x] The Homes tab sits after Deleted, lists Name/Created At/Updated At/Actions with paging, search on settled any-non-empty keyword, Reset, Refresh and the existing dark-mode/dialog/confirmation conventions.
- [x] Add Home creates and refreshes the list; Edit renames through confirmation and refreshes; Delete confirms target/consequence, hides and refreshes; pending writes disable triggers and failures stay in the dialog.
- [x] New Ticket and Edit Ticket Home fields remain free text and show active Home Option suggestions only after non-empty trimmed input with 300ms debounce, no focus defaults, stale-response protection, selectable suggestions, and failures leaving typed input usable.
- [x] Generated API documentation includes the Home Option endpoints; domain, handler and frontend logic tests cover the agreed seams; the repository check script passes and the frontend is verified per the frontend-verification reference.
- [x] Glossary records the Home Option term and existing Ticket behavior stays unchanged.

## Out of Scope

Seeding or syncing Home Options from existing Tickets; constraining Ticket Home to saved options; auto-saving typed Ticket Homes as Home Options; restoring deleted Home Options; bulk-updating Tickets when a Home Option is renamed; usage frequency tracking or ranking; authentication; schema snapshots; changes to Ticket comments, statuses, remarks, unsaved-edit drafts or ticket-box agent skill.

## Further Notes

- Schema stays in GORM models with `AutoMigrate`, per ADR-0001.
- The repo glossary gains the **Home Option** term.
- Shipped specs this touches at the UI shell only (tab navigation and the Home inputs in ticket dialogs); their records stay frozen and this record carries the change.
