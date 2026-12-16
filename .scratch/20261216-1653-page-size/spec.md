**Status:** done

## Problem Statement

dtc lists 20 items per page by default, while the owner wants 15 per page. Both the API default and
the initial page size used by the interface currently use 20, so the default page size appears in
multiple places and in the agent-facing ticketbox documentation.

## Solution

Default to 15 items per page for the ticket list, deleted ticket list and Home Option list. The
backend uses 15 when the caller omits or zeroes the page size, and the frontend starts those lists
at 15 so the interface sends and displays 15. The maximum page size stays 200, the home-filter
dropdown keeps requesting 200, and Home autocomplete keeps requesting 10. The ticketbox skill
documentation states the default size is 15.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box user, I want the ticket list to show 15 tickets per page by default, so that I can scan a shorter page.
2. As a ticket box user, I want the deleted ticket list to show 15 tickets per page by default, so that both ticket lists behave the same.
3. As a ticket box user, I want the Home Options list to show 15 Home Options per page by default, so that list defaults are consistent across the app.
4. As a ticket box user, I want the initial interface request to send size 15 for those lists, so that the backend default is not bypassed by a hardcoded 20.
5. As an API consumer, I want an omitted or zero `size` to return 15 items per page, so that the documented default is 15.
6. As an API consumer, I want an explicit `size` from 1 to 200 to be honored, so that callers can request a different page size.
7. As an API consumer, I want a negative `size` or a `size` above 200 to keep failing with `VALIDATION_FAILED`, so that the existing paging contract is preserved.
8. As an API consumer, I want an omitted or zero `page` to keep defaulting to 1, so that page defaults are unchanged.
9. As a ticket box user, I want the home-filter dropdown to keep requesting size 200, so that it still loads all available Home Options.
10. As a ticket box user, I want Home autocomplete to keep requesting size 10, so that its suggestions are unchanged.
11. As an agent using the ticket box, I want the ticketbox skill documentation to state that `size` defaults to 15, so that my list requests match the current contract.
12. As an agent using the ticket box, I want the ticketbox skill to tell me to read a ticket's comments when I take it up, so that I see clarifications and constraints before starting work.
13. As a maintainer, I want API handler tests and frontend logic tests to cover the new default, so that 20 cannot silently return.

## Implementation Decisions

- The default list page size changes from 20 to 15 in both list domains: ticket lists (shared by `/ticket/list` and `/ticket/deleted`) and the Home Option list.
- The maximum page size remains 200. Negative page or size, and size above 200, remain `VALIDATION_FAILED`.
- A missing or zero `page` still means page 1. A missing or zero `size` now means 15.
- The frontend initial page size for the Tickets/Deleted tab state and the Homes tab state changes from 20 to 15.
- The shared frontend logic module exports the default list page size as 15; the initial UI states use that exported value, and the existing URL builders continue to send the explicit size.
- The home-filter dropdown keeps its explicit size 200 request. Home autocomplete keeps its explicit size 10.
- No configuration key is added; page sizes remain code constants and contract defaults.
- The ticketbox skill documentation is updated from a default size of 20 to 15. Shipped specs remain frozen and are not edited.
- The ticketbox skill also tells agents that list entries exclude comments and that, before writing code, they must read the ticket's comments with `GET /ticket/comments?id=<recordId>` (newest first) as part of the ticket's context when taking it up.

### Contracts

#### Data

N/A — no data changes.

#### Interfaces

| Endpoint | Query fields | Defaults | Validation |
|---|---|---|---|
| `GET /ticket/list` | `page`, `size` | `page=1`, `size=15` when omitted or zero | negative `page`/`size` or `size > 200` returns `VALIDATION_FAILED`; explicit `size` in 1–200 is honored |
| `GET /ticket/deleted` | `page`, `size` | `page=1`, `size=15` when omitted or zero | same as `/ticket/list` |
| `GET /home-option/list` | `page`, `size` | `page=1`, `size=15` when omitted or zero | same as `/ticket/list` |

Response fields `page`, `size` and `total` keep their existing shapes; `size` reports 15 when the
default is applied.

#### Config

N/A — no configuration keys change. Defaults are code constants and contract values.

### Invariants

- An omitted or zero `size` on ticket list, deleted ticket list or Home Option list yields page size 15.
- An explicit size from 1 to 200 is honored; negative values and values above 200 are rejected with `VALIDATION_FAILED`.
- An omitted or zero `page` yields page 1.
- The initial frontend list state for Tickets/Deleted and Homes is 15 and its requests carry that size.
- The home-filter dropdown requests size 200 and Home autocomplete requests size 10.
- No data shape, response field name or config key changes.

### States and failure

No new states or transitions are introduced. Paging validation failures keep returning
`VALIDATION_FAILED`; valid requests continue to return the existing list response. No partial
success or retry behaviour applies.

### Boundaries

N/A — no external system or cross-repo boundary is touched.

## Testing Decisions

- Tests verify external behaviour at public seams, not internal implementation details.
- **HTTP API seam:** the existing handler test seam over the test router and temporary SQLite database covers `/ticket/list`, `/ticket/deleted` and `/home-option/list`: omitted and zero size return 15; explicit sizes are honored; size 200 is accepted; size 201 and negative values return `VALIDATION_FAILED`; omitted page still yields page 1. This catches the public contract and response defaults; it does not cover browser initial state.
- **Frontend logic seam:** the existing Node `node:test` suite over the shared frontend logic module asserts the exported default list page size is 15, and that URL builders given the default emit `size=15`. The interface initial states consume that exported default. This catches the default propagated into requests; it does not execute DOM rendering.
- Prior art: existing web handler paging tests for the three list endpoints and existing pure-helper tests in the frontend Node suite.
- The repo check script (build, tests, generated API drift, inline script parse, status tone check and frontend logic tests) must pass.

## Required Skills

- `miso` — per repo `AGENTS.md`.

## Acceptance Criteria

- [x] `/ticket/list` with omitted or zero `size` returns page size 15 and page 1.
- [x] `/ticket/deleted` with omitted or zero `size` returns page size 15 and page 1.
- [x] `/home-option/list` with omitted or zero `size` returns page size 15 and page 1.
- [x] Explicit `size` values from 1 to 200 are honored; negative values and values above 200 return `VALIDATION_FAILED`.
- [x] The Tickets/Deleted list and Homes tab start at page size 15 and their requests carry size 15.
- [x] The home-filter dropdown still requests size 200 and Home autocomplete still requests size 10.
- [x] The shared frontend logic module exports default list page size 15 and its tests assert it.
- [x] The ticketbox skill documentation states `size` defaults to 15.
- [x] The ticketbox skill documentation tells agents to read a ticket's comments with `GET /ticket/comments?id=<recordId>` before writing code, noting that list entries exclude comments.
- [x] The API and frontend logic test seams pass, and the repo check script passes.

## Out of Scope

- Changing the maximum page size of 200.
- Adding a page-size selector to the interface.
- Changing the home-filter dropdown size 200 or autocomplete size 10.
- Changing list ordering, filtering, rendering or pager controls.
- Editing shipped specs.
- Adding a configuration key for page size.

## Further Notes

- The ticket calls for setting page size to 15 without creating a spec or tickets. Because page size
  20 is shipped behaviour covered by frozen specs, this run takes the ticketless-spec path: this
  spec records the change, no tickets are created, and the shipped specs remain untouched.
- This work uses TDD and the standard two-axis code review.
