**Status:** done

## Problem Statement

The Tickets and Deleted tables show when a Ticket was last updated but not when it was created. A
Ticket with no edits since creation only shows its update time, and the owner cannot tell how long
the idea has been in the box or compare creation times of Tickets in the deleted list.

## Solution

Show a **Created At** column between **Home** and **Updated At** in the shared Ticket table, so
both the Tickets and Deleted tabs display each Ticket's creation time next to its update time.
The time uses the same formatting as the existing Updated At column and the Home Options table.

## Repos

- dtc — base `main`

## User Stories

1. As a Ticket box user, I want to see when a Ticket was created in the Tickets table, so that I can tell how long an idea has been in the box.
2. As a Ticket box user, I want the Created At column in the Deleted tab too, so that deleted Tickets show their creation time.
3. As a Ticket box user, I want Created At placed before Updated At, so that the table reads from oldest to newest timestamp in the natural order.
4. As a Ticket box user, I want Created At formatted like Updated At, so that timestamps in the table are consistent.
5. As a Ticket box user, I want the Created At column to show the Ticket's own creation time, so that editing a Ticket does not change its Created At value.
6. As a Ticket box user, I want the empty-state row to span the full table width with the new column, so that the layout has no ragged gap.
7. As a Ticket box user, I want the existing table ordering unchanged, so that the new column does not reorder rows.
8. As a Ticket box user, I want the Created At column to work without any API or database change, so that existing data and clients keep working.
9. As a developer, I want the table columns and row cells defined by one shared descriptor, so that both tabs and automated tests agree on the column set.

## Implementation Decisions

- The Tickets and Deleted tabs share one Ticket table and one row renderer; the new column is added to that shared table, so both tabs show it without a separate deleted-table path.
- The column header is **Created At**, placed between **Home** and **Updated At**: Record ID, Title, Status, Home, Created At, Updated At, Actions. This matches the Home Options table's Created At before Updated At order.
- The cell renders the Ticket entry's `createdAt` value with the existing time formatter, the same one used for Updated At and Home Options times.
- No backend, database, or API change: both list endpoints already return `createdAt` on every ticket entry. Active and deleted list ordering stay as they are.
- Table column definitions and row cell extraction move into the shared pure frontend logic module as one descriptor used by the renderer, so headers, row cells, and the empty-state column span derive from the same column list. The renderer keeps styling, cell kinds and action buttons; the descriptor supplies column keys, labels, order and which ticket field each column reads.
- Existing action-cell behavior and View/Edit/Restore actions are unchanged.
- The ticket table's column widths and minimum table width adapt so seven columns fit without changing other tables' widths.

## Testing Decisions

- Good tests assert the pure descriptor's observable output: the ordered column list contains Created At between Home and Updated At, each column names the Ticket field it reads and its display label, and both live and deleted rows map `createdAt` to the Created At cell. Tests must not assert markup, CSS or DOM wiring.
- The shared pure frontend logic module is tested in the existing Node test suite for frontend logic; that suite is the prior art for pure frontend behavior tests.
- The static HTML syntax check, status tone check and full `./scripts/check.sh` run verify the page still parses and passes existing checks. Verification is automated only; no browser check is opened.

## Contracts

### Data

No table, column or payload change. A Ticket entry returned by both `/ticket/list` and
`/ticket/deleted` already carries a non-null `createdAt` timestamp in the same form as `updatedAt`.
One Ticket record exists per record ID; a list entry is one Ticket.

### Interfaces

No new or changed API. Both paged list endpoints already return `createdAt` per entry; the
frontend reads it directly.

### Config

N/A — not settled; no configuration knob is added or changed.

## Invariants

- Created At always displays the Ticket's creation timestamp, never its update timestamp.
- The Tickets and Deleted tabs show the same column order.
- Existing active and deleted list ordering and pagination are unchanged.

## States and failure

No state transitions, failure codes or retry behavior change. The list endpoints and Ticket
lifecycle stay as they are.

## Boundaries

The frontend reads the existing list endpoints only; it writes nothing and owns no external
system. No lock or cache is involved; the shared table renderer displays the list response as
received. The server remains the owner of Ticket data and timestamps.

## Required Skills

None — `AGENTS.md` already requires `miso`.

## Acceptance Criteria

- [x] The shared Ticket table header shows Created At between Home and Updated At.
- [x] Every row in both the Tickets and Deleted tabs displays the Ticket's `createdAt` formatted with the existing time formatter.
- [x] The empty-state row spans all seven columns.
- [x] The column descriptor drives headers, row cells and empty-state span, and introduces no backend or API change.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Adding Created At to the View or Edit dialogs.
- Sorting or filtering the list by Created At.
- Changing active or deleted list ordering.
- Backend, database or API changes.
- Changing the Home Options table, which already shows Created At.

## Further Notes

No glossary terms or ADRs change.
