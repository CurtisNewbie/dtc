# Ticket table and edit status actions

**Status:** done

## Problem Statement

The ticket list is too narrow to read comfortably, and a ticket's `record_id` — the key an agent
or user copies to address the ticket — is not visible in the list. In the Edit Ticket dialog,
changing a ticket's Status leaves the dialog open after the change succeeds, adding an extra close
click, and moving a draft ticket to ready requires picking Ready from the Status select.

## Solution

Widen the ticket page to 1600px and add a leftmost **Record ID** column showing each ticket's full
one-line `record_id`. In the Edit Ticket dialog, a successful status change closes the dialog
directly when Title, Home and Description have no unsaved changes; when they do have changes, the
status update still runs, the list refreshes and the dialog stays open with the typed values
preserved. A draft ticket in the normal edit view gains a secondary **Ready** button before **Save**
that reuses the existing status-change flow, and is hidden in review mode.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want the ticket page wider, so that the tickets table has room to show all its columns comfortably.
2. As a dtc user, I want the ticket page widened to 1600px, so that tabs, filters, pager and table share the wider layout.
3. As a dtc user, I want a **Record ID** column on the left of the tickets table, so that I can read each ticket's `record_id` from the list.
4. As a dtc user, I want the full 27-character `record_id` shown on one line in monospace, so that the identifier is readable and copyable at a glance.
5. As a dtc user, I want the table to keep horizontal scrolling on narrow viewports, so that the wider table stays usable on small screens.
6. As a dtc user, I want the empty-row message to span all six columns, so that the table does not break when the list is empty.
7. As a dtc user, I want a successful status change in Edit to close the dialog when Title, Home and Description have no changes, so that a status move is one less step.
8. As a dtc user, I want a status change with typed field changes to still apply the new status, refresh the list and keep the dialog open with my typed values preserved, so that my edits are not lost.
9. As a dtc user, I want the dialog after a status change with field edits to show updated status/actions while keeping my field values, so that the form does not offer stale actions.
10. As a dtc user, I want failed status changes to keep the dialog open with the error, so that errors stay actionable.
11. As a dtc user, I want a draft ticket's Edit dialog to show a Ready button next to Save, so that marking it ready is one action.
12. As a dtc user, I want the Ready button to use the existing status-change confirmation and in-flight guard, so that it behaves like a Status select move to ready.
13. As a dtc user, I want the Ready button hidden when the ticket is not draft and hidden in review mode, so that it only appears where it applies.
14. As a dtc user, I want the Ready button to obey the same close-on-success rule as the Status select, so that status moves behave consistently.

## Implementation Decisions

- **Frontend-only.** The change lives in the embedded frontend. No backend, API, model or schema change is made. The list already returns the ticket key as `id`, which is the ticket's `record_id`; the status endpoint already accepts `ready` from `draft`.
- **Page width.** The page container increases from 960px to 1600px; tabs, filters, pager and table follow the wider layout, still centered with padding.
- **Ticket table.** Table minimum width grows so all six columns fit at the minimum width. Columns in order: **Record ID**, **Title**, **Status**, **Home**, **Updated At**, **Actions**. Column percentages are redistributed across six columns. The **Record ID** column is sized for the full 27-character identifier plus cell padding; the cell renders `ticket.id` in full on one line with `nowrap` and a monospace font. No copy control is added. The empty row spans six columns. Horizontal overflow handling stays.
- **Status change flow.** The existing status-change path keeps its confirmation step, remark prompt for remark-taking targets, in-flight guard, error handling, list refresh and status API call. It is shared by the Status select and the new Ready button.
- **Status change result.** On success, the list refreshes. If Title, Home and Description match the saved ticket after the status update, the Edit dialog closes directly. If any of those fields differs from the saved ticket, the dialog stays open, the typed field values are preserved as entered, and the dialog's status and action state updates from the server response (rule: no close when field edits exist). No error text is shown.
- **Status change failure.** Existing failure handling remains: the Status select reverts when it was the trigger, the dialog stays open and the error is shown.
- **Ready button.** A secondary (non-primary) button labeled **Ready** sits immediately before **Save** in the Edit dialog footer. It is visible only when the open ticket's status is draft and the dialog is in the normal edit view; it is hidden in review mode and for every non-draft status. It calls the shared status-change flow with target `ready` and participates in the in-flight guard (disabled while a status or delete action is pending). On success it follows the same close/stay rule as the Status select.

## Testing Decisions

- Tests cover observable frontend behaviour through the existing pure ticket logic module and its Node test runner, plus the repo's `scripts/check.sh` (Go build/test, misoapi drift, embedded JS syntax and logic tests).
- New pure logic decisions are tested at that existing seam: Ready button visibility (draft only, hidden in review mode) and status-change close/stay outcome based on whether field changes exist. Tests assert outcomes, not implementation details; prior art is the existing save/diff/row-action logic tests.
- Layout width, column rendering and real dialog closing are verified against the isolated-data UI recipe in `AGENTS.md` when a browser is needed; ask the user before opening a browser.

## Required Skills

- `miso` — required by repo `AGENTS.md` for any task in this repo.

## Acceptance Criteria

- [x] Tickets page container is max-width 1600px and the table minimum width fits six columns.
- [x] Tickets table shows a leftmost **Record ID** column with each ticket's full `id` on one line in monospace, no copy control; other columns and widths are redistributed; empty row spans six columns.
- [x] Successful status change in Edit closes the dialog directly when Title, Home and Description have no changes, after refreshing the list.
- [x] Successful status change with field changes refreshes the list, keeps the dialog open, preserves typed field values, shows no error and updates the dialog's status/action state from the server response.
- [x] Failed status change keeps the existing error behavior and dialog open.
- [x] Draft ticket in normal Edit view shows a secondary **Ready** button immediately before **Save**; hidden in review mode and for non-draft statuses; clicking it runs the existing status-change confirmation/API/guard flow with the same close/stay result.
- [x] Frontend logic tests and `scripts/check.sh` pass; no backend/API/schema changes.

## Out of Scope

- Backend, API contract, model or schema changes.
- Searching or filtering the list by `record_id`, or adding a copy button to the Record ID cell.
- Changes to the View dialog, diff/review behavior, unsaved-edit lifecycle, or ticket transitions.
- Reworking the status select options or adding new status values.

## Further Notes

- Shipped specs kept frozen as reference: `.scratch/20261214-1307-ticket-box/spec.md`, `.scratch/20261215-1553-ticket-edit-diff/spec.md`, `.scratch/20261215-2123-view-edit-ui-revisions/spec.md`.
- This change was run as a ticketless spec at the user's call.
