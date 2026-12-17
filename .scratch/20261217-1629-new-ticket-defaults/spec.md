**Status:** done

## Problem Statement

The New Ticket dialog asks for Title before Home, requires a Description, starts Status on Draft, and
shows plain, uncolored Status options. A user who already knows the Home and a one-line title has to
fill extra fields before creating the Ticket, and the Status control does not match the colored
Status pills shown in the Tickets table.

## Solution

The New Ticket dialog presents Home first, then Title, Status and Description, and focuses Home on
open. Description is optional for both creating a Ticket and saving a title-only **Unsaved edit**;
Title and Home remain required. The Status defaults to **Ready**, with the server declaring which
Status is the default, and the New Ticket Status control becomes a custom dropdown whose selected
value and options render as the same colored Status pills used in the Tickets table. The Edit Ticket
dialog keeps its existing layout and native Status select.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want Home to be the first field in the New Ticket dialog, so that I choose where the work belongs before describing it.
2. As a ticketbox user, I want the Home field focused when the New Ticket dialog opens, so that I can start typing or pick a Home suggestion immediately.
3. As a ticketbox user, I want the New Ticket fields in the order Home, Title, Status, Description, so that the dialog follows the way I think about a Ticket.
4. As a ticketbox user, I want to create a Ticket with only a Title and Home, so that a short idea is not blocked on writing a Description.
5. As a ticketbox user, I want creating a Ticket with an empty Description to succeed, so that the optional Description behaved consistently on the server too.
6. As a ticketbox user, I want a Title by itself to be saved as an Unsaved edit while I compose a new Ticket, so that closing the dialog does not lose a title-only start.
7. As a ticketbox user, I want image-only and title-plus-image compositions to stay eligible as Unsaved edits, so that existing behavior is preserved.
8. As a ticketbox user, I want a Description alone, with no Title and no images, not to create an Unsaved edit, so that empty or incomplete starts stay out of the Unsaved edits picker.
9. As a ticketbox user, I want the New Ticket dialog to start with Status set to Ready, so that I do not have to change it for the common case.
10. As a ticketbox user, I want the server to declare the default Status, so that the default has one owner and follows the server's Status table.
11. As a ticketbox user, I want the Status dropdown in New Ticket to show the selected Status as a colored pill matching the Tickets table, so that the control reads the same as the table.
12. As a ticketbox user, I want each Status option in the New Ticket dropdown to show its table color, so that I can recognize Draft, Ready and any future creatable Status before choosing.
13. As a ticketbox user, I want the Status dropdown to work with mouse and keyboard, close on Escape or outside click, and submit the chosen Status, so that replacing the native select does not regress interaction.
14. As a ticketbox user, I want resuming an Unsaved edit to restore its Status in the custom dropdown, so that saved compositions reopen as they were left.
15. As a ticketbox user, I want the Edit Ticket dialog's field order and native Status select left alone, so that this change stays scoped to New Ticket.
16. As a ticketbox user, I want existing Title and Home validation to remain, so that a Ticket still needs a Title and a Home.
17. As a ticketbox user, I want existing Status validation on the API to remain, so that a new Ticket still starts only in a creatable Status.
18. As a ticketbox user, I want tickets with empty Descriptions to list, view and update normally, so that optional Description works across the app.
19. As a ticketbox user, I want existing Status pill colors and contrast to stay unchanged, so that the new dropdown matches the table and themes.
20. As a ticketbox user, I want no database migration for this change, so that existing ticket data stays untouched.

## Implementation Decisions

- The New Ticket dialog renders its fields in the order Home, Title, Status, Description, followed by the existing image attachment and form error areas. Opening the dialog focuses Home.
- Description becomes optional for Ticket creation: the New Ticket form drops its required constraint, and the server's new-Ticket validation accepts a blank or whitespace-only Description as an empty string. Title and Home remain required and keep their existing length limits.
- A New Ticket composition is eligible as an Unsaved edit when its trimmed Title is non-empty or it has at least one Ticket Image. A Description alone, with empty Title and no images, is not eligible. The server's new-Ticket Unsaved edit validation applies the same rule: without images, Title is required and Description may be empty; with images, Title and Description may both be empty.
- Status owns its default in the server Status table: a boolean `default` field sits alongside the existing `creatable` and `remark` flags returned in the status option list. Ready is the only default Status. The New Ticket dialog selects the Status marked default when it opens and when it resets, rather than hardcoding Ready.
- The New Ticket Status control is a custom dropdown replacing the native select in the New Ticket dialog only. The selected value and every dropdown option render with the same status-pill style and `statusTone` colors used by the Tickets table. Options are built from the server's creatable Statuses and their server labels, in server order. The chosen Status is carried in form state so submit and Unsaved edit save send it.
- The custom dropdown supports opening by click and keyboard, moving through options with arrow keys, selecting with Enter or click, closing on Escape and outside click, and reflects the current value on the trigger. The Edit Ticket dialog keeps its native Status select and existing field order.
- Status options and labels stay server-owned; the frontend does not add a hardcoded Status option array or default. Existing status tone colors and the status contrast check remain the source of color values.
- No table schema change is needed: the Ticket Description column is already a non-null string with an empty-string default.

## Contracts

### Data

- The Ticket table is unchanged. `description` remains a non-null string defaulting to `''`.
- POST `/ticket/create` inserts exactly one Ticket row per successful request; no uniqueness rule or cardinality change applies.
- The status option list is static data from the Ticket domain's status table, not a database table. Extending the returned status entry with `default` adds no storage.

### Interfaces

`GET /ticket/list` and `GET /ticket/deleted` response `statuses` entries:

| Field | Type | Value |
|---|---|---|
| `value` | string | Status code |
| `label` | string | Display label |
| `creatable` | bool | Whether a new Ticket may start in this Status |
| `remark` | bool | Whether a move into this Status carries a remark |
| `default` | bool | True only for the default new-Ticket Status (Ready) |

`POST /ticket/create` request fields affected:

| Field | Rule |
|---|---|
| `title` | Required after trim; existing max length |
| `home` | Required after trim; existing max length |
| `description` | Optional; trimmed; empty allowed and stored as `''` |
| `status` | Required; must be a creatable Status (`draft` or `ready`) |
| `imageIds` | Existing Ticket Image rules unchanged |

Failure behavior: missing/blank Title or Home and a non-creatable Status still return `VALIDATION_FAILED`.
Blank Description no longer returns `VALIDATION_FAILED`.

`POST /edit-draft/new/save` request fields affected:

| Field | Rule |
|---|---|
| `title` | Required when no images are attached; existing max length |
| `home` | Existing max length; blank home may still be saved as an Unsaved edit |
| `description` | Optional; trimmed; empty allowed |
| `status` | Required; must be a creatable Status |
| `imageIds` | Existing rules unchanged |

Failure behavior: a title-less, image-less save still returns `VALIDATION_FAILED`; a blank Description with a non-empty Title succeeds without images.

### Config

None.

## Invariants

- The server Status table remains the single owner of Status values, labels, creatable flag, remark flag, default flag and their order; the frontend applies what the status list returns.
- Status pill colors stay the existing gray/green/blue/purple/red tone mapping and keep passing the contrast check.
- Title and Home validation and length limits remain unchanged.
- Description is always stored as a trimmed string, never null, including when empty.
- Only the New Ticket Status control changes; Edit Ticket Status selection remains a native select.

## States and failure

- The Ticket Status lifecycle is unchanged. A new Ticket starts in the default Ready Status from the dialog, or in any creatable Status the user picks, and the server still accepts only a creatable Status on create.
- When the New Ticket dialog opens or resets, the Status returns to the server-declared default; resuming an Unsaved edit restores that edit's saved Status instead.
- The custom Status dropdown opens and closes locally; Escape and outside click close it. Arrow-key navigation and Enter selection do not submit the form.
- Create and Unsaved edit validation failures keep showing the existing form error message; the dropdown stays usable after a failure.
- If the status list has no entry marked default, the dialog falls back to the first creatable Status rather than rendering an empty selection. (Degrade, never blank.)

## Boundaries

No external systems. The Ticket domain validates and persists Ticket and Unsaved edit rows against the local SQLite database through the existing miso middleware; HTTP handlers decode requests and delegate to the domain; the embedded frontend reads the server status list and calls the existing endpoints. No cache or lock changes are introduced.

## Testing Decisions

- Tests verify observable behavior through existing public seams, not internal helpers or implementation details.
- Proposed seams:
  1. Ticket domain service (`Create`, `Statuses`): create accepts a blank Description, still rejects blank Title/Home and non-creatable Status; status list marks Ready as default. Catches server optional-description and default-owner regressions; misses browser interaction.
  2. HTTP endpoints (`/ticket/create`, `/ticket/list`, `/edit-draft/new/save`): create with empty Description returns a Ticket; list statuses JSON carries `default`; new-ticket Unsaved edit accepts title-only and rejects title-less/no-image. Catches contract drift in payloads and validation at the boundary; misses DOM behavior.
  3. Frontend pure logic and embedded markup checks (`ticket-logic.js` functions and existing syntax/markup checks): Unsaved edit eligibility returns true for title or images and false for description alone; status default selection picks the server-marked default (with first-creatable fallback); New Ticket field markup order and required attributes match the spec; custom dropdown markup and script syntax are valid. Catches logic and markup drift; actual pointer/keyboard behavior is checked in browser only if needed.
- Prior art: existing Go domain tests against temporary SQLite, HTTP handler tests, and Node tests over exported pure frontend logic plus static checks in the repo check script.

## Required Skills

- `miso` — Go server changes follow miso handler/domain conventions.
- `tdd` — implementation proceeds red → green at the confirmed seams.
- `code-review` — review after implementation.
- `frontend-ui`, `frontend-verification`, `frontend-code-review` — frontend dialog/dropdown work and review.

## Acceptance Criteria

- [x] New Ticket dialog fields render in order Home, Title, Status, Description, with Home focused on open.
- [x] Creating a Ticket with Title and Home but an empty Description succeeds from both the dialog and the server.
- [x] Blank Title or Home still fails with `VALIDATION_FAILED`; non-creatable Status still fails; Description is stored as an empty string when omitted.
- [x] Status list responses include a `default` boolean, true only for Ready; the New Ticket dialog opens and resets with the server-declared default selected.
- [x] The New Ticket Status control is a custom dropdown whose selected value and options render as status pills matching the Tickets table colors, and it supports click, arrow keys, Enter, Escape and outside-click close.
- [x] Resuming an Unsaved edit restores its saved Status in the custom dropdown; Edit Ticket keeps its native Status select and field order.
- [x] A New Ticket composition with Title alone or images is saved as an Unsaved edit; Description alone is not; new-ticket Unsaved edit saves accept a blank Description when Title is present.
- [x] Status color contrast check and frontend checks pass; full test suite passes.
- [x] No database schema migration is introduced.

## Out of Scope

- Reordering fields or changing the Status control in the Edit Ticket or View Ticket dialogs.
- Changing Status lifecycle transitions, Status colors, or the status contrast palette.
- Prefilling Home from the active list filter or other New Ticket behaviors not named here.
- Changing Home autocomplete, Ticket Image handling, or Spawn.

## Further Notes

Covers ticketbox ticket `201MA1EGJKX37TTA8RGCKJ33TS1`.
