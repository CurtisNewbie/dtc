**Status:** done

## Problem Statement

The ticket table shows a wide Record ID column whose values are long identifiers. The column takes
space that the ticket content needs, and users rarely need to read the identifier while scanning the
list. At the same time, clicking a ticket row does nothing, so opening a ticket always means finding
and clicking its View button; once row click opens the view, the View button is redundant.

## Solution

Remove the Record ID column from the ticket table and show the record id inside the View Ticket
dialog as a detail row with a small copy icon button beside it. Make every ticket table row open the
View Ticket dialog when clicked, on both the Tickets and Deleted tabs, while row action buttons keep
their own actions. Remove the View button from row actions on both tabs, leaving Edit on live rows
and Restore on deleted rows.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box user, I want the Record ID column hidden from the ticket table, so that the
   remaining columns have more room for ticket content.
2. As a ticket box user, I want to see the record id inside the View Ticket dialog, so that I can
   still inspect a ticket's identifier when I open it.
3. As a ticket box user, I want a small copy icon button next to the record id in the View Ticket
   dialog, so that I can copy the identifier in one click.
4. As a ticket box user, I want brief visual confirmation after copying the record id, so that I
   know the copy succeeded.
5. As a ticket box user, I want clicking a ticket row to open the View Ticket dialog, so that I can
   view a ticket without hunting for a button.
6. As a ticket box user, I want row click to work on both the Tickets and Deleted tabs, so that the
   interaction is consistent wherever tickets appear.
7. As a ticket box user, I want clicks on row action buttons to keep performing their own action,
   so that Edit or Restore is not swallowed by the row click.
8. As a ticket box user, I want the View button removed from row actions, so that the Actions column
   is less cluttered now that row click opens the view.
9. As a ticket box user, I want live rows to keep only the Edit action, so that editing stays one
   click away.
10. As a ticket box user, I want deleted rows to keep only the Restore action, so that restoring
    stays one click away.
11. As a keyboard or accessibility user, I want the copy button to have an accessible name, so that
    it is understandable when focused or read by assistive technology.

## Implementation Decisions

- The ticket table column model drops the `id` column; no other table column changes order or label.
- The View Ticket dialog adds a `Record ID` detail row in the metadata detail list with the ticket's
  record id shown whole, followed by a small copy icon button. Labels follow the repo's Title Case
  convention; the label is `Record ID` (not `ticket_id`).
- The copy button copies the ticket's record id to the clipboard using the browser clipboard API and
  shows brief success feedback on the button (for example a check mark or copied state) that reverts
  after a short delay. A copy failure surfaces in the dialog's error area.
- Clicking anywhere on a ticket table row on either the Tickets or Deleted tab opens the View Ticket
  dialog for that ticket. Row click does not fire when the click originates from a row action button
  (the button's own action wins). Rows show a pointer cursor to signal clickability.
- Row actions: live rows return only `edit`; deleted rows return `restore` when the ticket is
  restorable and no action otherwise. `view` is removed from row actions on both tabs.
- The table empty-state row continues to span all remaining columns.
- Existing View dialog behavior (status, title, home, description, image thumbnails, comments,
  followed/done remarks, updated at, deleted badge, close/backdrop) stays unchanged.

## Testing Decisions

- Tests target external behavior through existing seams, not implementation details.
- The pure frontend logic module is tested through its existing node test suite; prior art is the
  existing row-actions and table-columns checks. Update those checks to assert that live rows expose
  only `edit`, deleted rows expose `restore` (plus no `view`), and the table columns no longer
  include the record id column.
- DOM behavior — row click opening the View dialog, action buttons not triggering row click, record
  id detail row and copy feedback — is verified against the running app when needed; opening a real
  browser requires the user's confirmation first.

## Required Skills

None beyond repo `AGENTS.md`.

## Acceptance Criteria

- [x] Ticket table header and rows no longer include the Record ID column.
- [x] View Ticket dialog shows `Record ID` detail row with the full record id and a copy icon button.
- [x] Clicking the copy button copies the record id and shows brief success feedback.
- [x] Clicking a ticket row on the Tickets tab opens the View Ticket dialog for that ticket.
- [x] Clicking a ticket row on the Deleted tab opens the View Ticket dialog for that ticket.
- [x] Clicking Edit or Restore in a row performs that action and does not open the View dialog.
- [x] Row actions no longer include View on either tab.
- [x] Live row actions contain Edit only; deleted row actions contain Restore only for restorable tickets.
- [x] Existing frontend checks and suite pass with updated row-action and column tests.

## Out of Scope

- Backend, API, database, and configuration changes.
- Changing the record id format or adding record id display elsewhere.
- Changing any other View dialog fields, comments panel, image handling, or row actions behavior.
- Making table rows keyboard-focusable or adding keyboard shortcuts beyond the copy button's normal
  button behavior.

## Further Notes

This is a change to shipped frontend behaviour; it replaces the previous table-bearing Record ID
column and View row-action button with the view-dialog detail row and row click.
