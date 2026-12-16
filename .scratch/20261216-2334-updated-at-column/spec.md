**Status:** done

## Problem Statement

The ticket table shows both Created At and Updated At columns. Together with the other columns the
table is wider than the window and crowds the ticket content. The Created At value is needed only
when inspecting a single ticket, not while scanning the list.

## Solution

Remove the Created At column from the ticket table, leaving one Updated At column so the five
remaining columns fit the window. Show both Created At and Updated At in the View Ticket dialog as
separate detail rows. This change overrides the earlier hide-ticket-id-column spec's table column
set with the smaller one.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box user, I want the ticket table to drop the Created At column, so that the table
   fits the window without horizontal crowding.
2. As a ticket box user, I want to keep the Updated At column in the ticket table, so that I can
   still see when a ticket last changed.
3. As a ticket box user, I want to see both Created At and Updated At in the View Ticket dialog, so
   that the creation time stays available when I open a ticket.
4. As a ticket box user, I want Created At and Updated At to stay separate labeled detail rows in
   the dialog, so that each timestamp is unambiguous.
5. As a ticket box user, I want the remaining table columns to fill the freed width, so that the
   list uses the window cleanly.

## Implementation Decisions

- The ticket table column model removes the `createdAt` column and keeps `title`, `status`, `home`,
  `updatedAt`, `actions` in that order. Header labels remain Title Case (`Updated At`).
- The ticket table renders five columns; width rules are adjusted so the five columns fill 100% of
  the table width. The empty-state cell spans all five columns automatically.
- The View Ticket dialog detail list includes `Created At` and `Updated At` as separate detail rows
  with Title Case labels, formatted with the existing time formatter. `Created At` sits before
  `Updated At`; existing followed/done remark rows keep their current behavior.
- Ticket row click, copy record id, row actions, filters, and other existing behavior stay
  unchanged.

## Testing Decisions

- Tests target external behavior through existing seams.
- The pure frontend logic module tests assert the ticket table columns and row mapping include
  `updatedAt` and omit `createdAt`, preserving the remaining order.
- Dialog display of Created At and Updated At is DOM behavior verified against the running app when
  needed; opening a real browser needs the user's confirmation first.

## Required Skills

None beyond repo `AGENTS.md`.

## Acceptance Criteria

- [x] Ticket table no longer has a Created At column.
- [x] Ticket table keeps the Updated At column in the remaining column order.
- [x] View Ticket dialog shows separate Created At and Updated At detail rows.
- [x] Ticket table columns fit the window without Created At.
- [x] Existing frontend checks and suite pass with updated column and row-mapping tests.

## Out of Scope

- Backend, API, database, and configuration changes.
- Changing row click, record id copy, row actions, filters, or other columns.
- Combining Created At and Updated At into one stacked cell or joined header.

## Further Notes

This changes the column set shipped by the hide-ticket-id-column spec; the table now has five
columns with Updated At as the only timestamp column.
