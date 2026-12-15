# Ticket list ordering

**Status:** done

## Problem Statement

The active ticket list currently sorts by creation time only, so tickets that need attention are
buried under older or less actionable tickets. The owner wants actionable tickets at the top and
dropped tickets at the bottom, with recently updated tickets ahead within the same status.

## Solution

Order the active ticket list by status priority first — ready, followed, draft, done, closed — then
by update time newest first, with record id descending as the tiebreak. The deleted-ticket list keeps
its current creation-time ordering.

## Repos

- dtc — base `main`

## User Stories

1. As the ticket box owner, I want ready tickets at the top of the active list, so that work I can
   start right now is immediately visible.
2. As the ticket box owner, I want followed tickets after ready tickets, so that work already taken
   by an agent stays near the top without outranking unclaimed work.
3. As the ticket box owner, I want drafts after followed tickets, so that unrefined ideas stay
   below actionable work.
4. As the ticket box owner, I want done tickets above closed tickets, so that completed work is not
   confused with dropped work.
5. As the ticket box owner, I want closed tickets last, so that dropped ideas do not clutter the top
   of the list.
6. As the ticket box owner, I want tickets updated more recently to appear first within the same
   status, so that current activity surfaces.
7. As the ticket box owner, I want an older ticket moved to a higher-priority status to rise into
   that status group immediately, so that the list reflects the current lifecycle state.
8. As the ticket box owner, I want an existing ticket edited or transitioned to move ahead of older
   updates in its status group, so that recent changes are easy to find.
9. As the ticket box owner, I want ties in status and update time broken by record id descending, so
   that ordering is deterministic across pages.
10. As the ticket box owner, I want the same ordering under keyword, home and status filters, so that
    filtered views behave consistently.
11. As the ticket box owner, I want pagination to preserve the ordering without duplicates or gaps,
    so that browsing pages is predictable.
12. As the ticket box owner, I want the deleted-ticket list to keep its existing newest-created-first
    ordering, so that deleting a ticket does not change how the deleted view is browsed.
13. As an API consumer, I want response shapes and pagination fields unchanged, so that existing
    clients continue to work.

## Implementation Decisions

- Active list ordering is: status rank `ready` (1), `followed` (2), `draft` (3), `done` (4),
  `closed` (5); then `updatedAt` descending; then `recordId` descending.
- The status rank is specific to list ordering and is separate from the existing status table order
  used for validation and status metadata.
- The ticket domain service owns the ordering; HTTP handlers continue to decode filters and paging
  and delegate the list operation unchanged.
- The deleted-ticket list keeps its current ordering: creation time descending, then record id
  descending.
- Comments still do not change a ticket's update time; only ticket creation and ticket updates that
  already touch the update timestamp affect the ordering.
- No frontend change is needed: the frontend renders tickets in the order returned by the API.
- No schema or index change is required; ordering is applied by the list query.

## Testing Decisions

- Tests verify observable ordered output through public interfaces, not the query shape or internal
  helpers.
- Seam: the ticket domain service list and deleted-list operations against a real temporary SQLite
  database. This seam catches wrong status ranking, wrong update-time direction, missing tiebreak,
  ordering changes across filters and pages, and accidental changes to deleted-list ordering.
- Prior art: existing ticket domain list, filter, paging and deleted-list tests.
- No new HTTP seam is proposed because the endpoint contract, parameters and response shape do not
  change; existing handler tests continue to pin that contract.

## Required Skills

`miso` per `AGENTS.md`; `tdd` for implementation.

## Acceptance Criteria

- [x] The active ticket list orders tickets by status rank: ready, followed, draft, done, closed.
- [x] Within one status, tickets order by update time newest first, then record id descending.
- [x] Filtered and paged active lists preserve the same ordering and total count.
- [x] The deleted-ticket list keeps creation-time descending ordering with record id descending
      tiebreak.
- [x] API response shapes, validation, status transitions and schema are unchanged.
- [x] Automated tests cover status rank, update recency, tiebreak, filters, paging and deleted-list
      ordering at the ticket domain seam.
- [x] The repository check script passes.

## Out of Scope

- Changing the deleted-ticket list ordering.
- Frontend changes, client-side sorting or status color presentation.
- Status lifecycle changes, legal transitions or status metadata order.
- Schema or index changes, new configuration or new API parameters.
- Comment timestamps updating a ticket's update time.

## Further Notes

This changes shipped behaviour from the ticket box spec: the active list no longer orders by creation
time. The ticket box spec remains as reviewed.

## Contracts

### Data

No changes to ticket columns, types, nullability, defaults, uniqueness or indexes.

| Field | Contract |
|---|---|
| `recordId` | Unique identifier of one ticket; tiebreak descending when status and update time match. |
| `status` | One of `draft`, `ready`, `followed`, `done`, `closed`; rank for active-list ordering is fixed. |
| `updatedAt` | Timestamp set on creation and updated by existing ticket mutations; ordered descending within status. |

Cardinality: each `recordId` identifies exactly one ticket; one list response contains many tickets,
each appearing once per filtered page. Ordering is a query guarantee, not stored data.

### Interfaces

`GET /ticket/list` returns the existing ticket list response shape. `data.tickets` is ordered by
status rank, then `updatedAt` descending, then `recordId` descending; `data.total`, `page`, `size`
and filters are unchanged. Existing failure codes are unchanged. `GET /ticket/deleted` response shape
and creation-time ordering are unchanged.

### Config

N/A — no configuration knobs are added or changed.

## Invariants

- Active list ordering is total and deterministic: status rank, then update time descending, then
  record id descending.
- Filters and paging operate on the same ordered set; pages never reorder rows or duplicate a row.
- Deleted-ticket ordering stays creation time descending, then record id descending.
- No ticket is created, updated or transitioned by a list request.

## States and Failure

No state set, legal transition, terminal state or failure code changes. Existing validation of
filters and paging remains. The list read path has no retry boundary, partial success or
degradation.

## Boundaries

Single local SQLite store. The ticket domain layer reads tickets and owns the ordering; the web layer
only decodes request parameters and returns the domain result. There is no cache, invalidation step
or cross-system write on the list path. The ordering guarantee applies to the active ticket list
only; the deleted list keeps its own order.

## Orchestration

The ticket domain layer owns the list query and its ordering inside the existing read operation; no
lock is taken and no cache is read or invalidated. Web handlers pass validated filters and paging to
the domain layer and serialize the result unchanged.
