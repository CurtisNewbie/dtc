**Status:** done

## Problem Statement

The Tickets and Deleted tabs filter with one fuzz search input that matches a Ticket's title, home
and description together. When the user wants the Tickets of one Home, they cannot pick it from the
Home Options they already keep, and typing a home word into the search also matches tickets merely
mentioning that word in title or description.

## Solution

Add a Home dropdown to the Tickets and Deleted filter bar, sourced from Home Options. Its default
**All homes** option applies no home filter. Selecting a Home sends the existing `home` filter to
the list endpoints, so the list shows that Home's Tickets and the search input matches only title
and description. The dropdown selection is shared across both tabs, cleared by Reset, refreshes
when Home Options change, and falls back to **All homes** when the selected Home no longer exists.

## Repos

- dtc — base `main`

## User Stories

1. As a Ticket box user, I want a Home dropdown in the Tickets and Deleted filter bar, so that I can filter the list by a Home Option without typing it into the search.
2. As a Ticket box user, I want the dropdown to list my active Home Options in the same order as the Homes tab, so that it agrees with the Home Options I manage there.
3. As a Ticket box user, I want an **All homes** default option, so that the list stays unfiltered until I pick a Home.
4. As a Ticket box user, I want selecting a Home to filter both the Tickets and Deleted lists, so that deleted Tickets of that Home are reachable the same way.
5. As a Ticket box user, I want the search input to match only title and description while a Home is selected, so that unrelated Tickets mentioning the word only in their Home do not appear.
6. As a Ticket box user, I want the search placeholder to say what the search matches, so that the title/description-only behavior is visible.
7. As a Ticket box user, I want Reset to clear the selected Home too, and to appear whenever any filter including the Home is active, so that clearing all filters is one action.
8. As a Ticket box user, I want the selected Home kept when I switch between Tickets and Deleted, so that I can inspect both views of the same Home.
9. As a Ticket box user, I want the Home dropdown to pick up Home Option additions, renames and deletions, so that it never offers a hidden Home Option.
10. As a Ticket box user, I want a selected Home that is renamed or deleted to fall back to **All homes** and refresh the list, so that the view never stays stuck on a missing Home.
11. As a Ticket box user, I want changing the Home selection to return to page one, so that I never land on an empty page of the new result.
12. As a developer, I want the list URL construction and filter-state decisions in the shared pure frontend logic, so that automated tests cover them without a browser.
13. As a developer, I want no backend, database or API change, so that existing clients and data keep working.

## Implementation Decisions

- Add a native Home `<select>` to the shared Tickets/Deleted filter bar beside the search input and status filter, using the existing select styling. It applies to both tabs because the filter bar and table are shared.
- The dropdown's first option is **All homes** with an empty value. The remaining options are the active Home Options' names in the `/home-option/list` order (newest first), loaded with page 1 and size 200; at most the newest 200 Home Options are offered. No free-form or ticket-derived homes are added.
- The selected Home is part of the shared ticket filter state. The list request adds the `home` query parameter only when the selection is non-empty, for both `/ticket/list` and `/ticket/deleted`.
- Matching reuses the existing `home` query parameter behavior: case-insensitive substring match on the Ticket's home. No backend filter change is made; the backend already omits home matching from `q` when `home` is present.
- While a Home is selected, the search input placeholder reads **Search title, description**; otherwise it stays **Search title, home, description**.
- Changing the Home selection refreshes the list immediately at page one (no debounce). The search input keeps its existing debounced refresh.
- Reset clears the search, statuses and Home selection. The Reset button is shown whenever the search, any status or a Home selection is active.
- Home Options are fetched at page initialization and refetched after a Home Option is created, updated or deleted. After each refetch the selected Home is reconciled: if it is no longer present, the selection clears to **All homes** and the ticket list refreshes at its current page.
- A Home Options fetch failure does not block the ticket list; the dropdown keeps **All homes** and its last known options.
- Navigation: the dropdown is keyboard and mouse operable as a native select; no custom menu is built.

## Testing Decisions

- Good tests assert observable pure behavior: list URL and query parameters for both endpoints with and without a Home selected, filter-active and reset state including the Home selection, search placeholder text for the selected Home, home dropdown option normalization from the Home Options list response, and stale-selection reconciliation. Tests must not assert markup, CSS or DOM wiring.
- The shared pure frontend logic module is tested in the existing Node test suite for frontend logic; that suite and its home-option helpers are the prior art for pure frontend behavior tests.
- Verification is automated only: the existing Node frontend tests plus the full `./scripts/check.sh` run (Go build/tests, misoapi drift, inline JS syntax, status tones, frontend tests). No browser check is opened.
- No backend test changes are required because no backend code changes.

## Contracts

### Data

No table, column or payload change. The existing Home Option list response returns `homeOptions`
entries with `id`, `name`, `createdAt` and `updatedAt`; active names are unique case-insensitively
among active Home Options (enforced in the domain layer, not a database constraint). Home Options
are listed newest first (`created_at DESC`, `record_id DESC`) and paged with a maximum size of 200.
A ticket list request carries one optional `home` value, and each returned Ticket entry is one row.

### Interfaces

No new or changed API.

- `GET /home-option/list` accepts `page`, `size` and optional `q`; the dropdown calls it with
  page 1 and size 200 without `q`. It can return `VALIDATION_FAILED` for out-of-range paging.
- `GET /ticket/list` and `GET /ticket/deleted` accept `page`, `size`, optional `q`, optional `home`
  and repeated `status`. When `home` is non-empty the backend matches it case-insensitively as a
  substring of the Ticket's home; when `home` is present, `q` matches only title and description,
  and when `home` is empty `q` also matches home. Failure codes are unchanged.

### Config

N/A — not settled; no configuration knob is added or changed.

## Invariants

- The Home dropdown selection never rewrites a Ticket's Home; Home remains free text.
- Whenever the selected Home is non-empty, both list endpoints receive it as the `home` query
  parameter; whenever it is empty, no `home` parameter is sent.
- While a Home is selected, the search input matches only title and description; the backend enforces
  this.
- The Tickets and Deleted tabs share the same Home selection and filter state.
- The dropdown never offers a deleted Home Option; a stale selection resolves to **All homes**.
- Existing list ordering, pagination and other filters are unchanged.

## States and failure

The feature adds transient frontend filter state only — no lifecycle transition, persistence or new
failure code. A Home Options list request can fail: the dropdown falls back to **All homes** with
its last known options and the ticket list still loads. A ticket list request failure keeps the
existing page error behavior. There is no retry loop beyond the explicit refresh and the existing
SSE-triggered refresh.

## Boundaries

The frontend reads the existing Home Options and ticket list endpoints and writes nothing for this
feature. No lock or cache is involved: the browser owns the selected Home in page state, the server
remains the owner of filter matching and Ticket data. When Home Options change in the Homes tab,
the frontend awaits the mutation response, refetches Home Options, reconciles the selected Home,
and refreshes the ticket list if the selection was cleared, in that order.

## Required Skills

None — `AGENTS.md` already requires `miso`.

## Acceptance Criteria

- [x] The Tickets and Deleted filter bar shows a Home dropdown with **All homes** first and the active Home Options in `/home-option/list` order.
- [x] Selecting a Home sends `home=<value>` on both `/ticket/list` and `/ticket/deleted`; clearing the selection sends no `home` parameter.
- [x] With a Home selected, the search input matches only title and description and its placeholder reads **Search title, description**; otherwise the placeholder stays **Search title, home, description**.
- [x] The Home selection persists across the Tickets and Deleted tabs; Reset clears it; Reset is visible when the Home selection is the only active filter.
- [x] The dropdown options load at initialization and refetch after Home Option create, update or delete; a selected Home that disappears clears to **All homes** and refreshes the list.
- [x] No backend, database or API change is made.
- [x] `./scripts/check.sh` passes, with new frontend tests covering the list URL, filter state, placeholder, option normalization and stale-selection behavior.

## Out of Scope

- Changing backend home or keyword matching (for example exact-home matching or ranking).
- Free-form Home entries in the dropdown, or adding homes seen on Tickets that are not Home Options.
- Paging, searching or virtual scrolling the Home dropdown beyond the first 200 Home Options.
- Filtering the Homes tab itself by home.
- Changing Ticket create/edit Home autocomplete.
- Adding a Home filter to the URL or persisting it across reloads.

## Further Notes

No glossary terms or ADRs change.
