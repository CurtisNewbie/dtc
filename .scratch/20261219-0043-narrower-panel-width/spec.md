**Status:** done

## Problem Statement

The Tickets tab is a wide fixed-layout table that needs about 72rem of width. When the user makes the ticketbox window much narrower, the table scrolls sideways and the ticket list is hard to read and act on. The user wants ticketbox to notice the narrower width and show the ticket list in a layout that works like a mobile app, changing how the ticket information is presented instead of keeping a table.

## Solution

When the viewport is 48rem (768px) wide or narrower, the Tickets and Deleted tabs render the ticket list as Status Groups, the layout the user picked from the prototype: collapsible sections per Status in fixed lifecycle order, each showing its non-empty ticket rows. Wider viewports keep the existing table unchanged. The switch follows the live viewport width and needs no reload. A ticket row in narrow mode shows its selection checkbox when selection applies, title with unread badge, Home, Agent Attachment indicator, Created At and Updated At, and its Edit or Restore action; clicking the row opens the ticket view. Filters, pager, bulk Spawn bar, empty state, dark theme and dialogs keep their existing behavior. Homes tab stays unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user with a narrow window, I want the Tickets tab to switch away from the wide table, so that I can read tickets without horizontal scrolling.
2. As a ticketbox user, I want tickets grouped by Status in a fixed lifecycle order, so that tickets in the same Status are together and their order never jumps around.
3. As a ticketbox user, I want a group for a Status to appear only when it has tickets on the current page, so that the list does not show empty sections.
4. As a ticketbox user, I want to collapse and expand a Status group, so that I can hide tickets I am not looking at.
5. As a ticketbox user, I want every group expanded when the page loads, so that no ticket is hidden by default.
6. As a ticketbox user, I want a group header to show the Status, its ticket count and a chevron, so that I can see what the section holds and whether it is open.
7. As a ticketbox user, I want a narrow ticket row to show its title, unread comment badge, Home, Agent Attachment indicator, Created At and Updated At, so that I keep the information the wide table gives me.
8. As a ticketbox user, I want long titles and Home values cut with the full value in a tooltip, so that a narrow row stays one readable line without losing data.
9. As a ticketbox user, I want clicking a narrow ticket row to open the ticket view, so that I can inspect it as before.
10. As a ticketbox user, I want the Edit or Restore action on the row to work, so that I can edit a ticket or restore a deleted one directly.
11. As a ticketbox user, I want the Spawn selection checkbox on narrow rows when selection applies, so that I can select Tickets and use bulk Spawn as before.
12. As a ticketbox user, I want the narrow list to respect the shared-Home selection rules and pending Spawn state, so that selection behaves exactly like it does in the table.
13. As a ticketbox user, I want the search, Home filter, Status filter, Reset, Refresh and New Ticket controls to keep working above the narrow list, so that filtering and creating tickets is unchanged.
14. As a ticketbox user, I want the pager below the narrow list to keep working page by page, so that large ticket boxes remain paged from the server.
15. As a ticketbox user, I want the Deleted tab to use the same narrow Status Groups layout, so that deleted tickets remain easy to browse and restore.
16. As a ticketbox user, I want the Homes tab and all dialogs to stay as they are, so that this change stays focused on the ticket list.
17. As a ticketbox user, I want resizing the window to switch between the table and the narrow list immediately, so that I can drag the window narrower and wider without reloading.
18. As a ticketbox user, I want the narrow layout to work in light and dark themes and have no horizontal overflow at 390px and 360px widths, so that it feels like a mobile app.
19. As a keyboard or screen-reader user, I want group headers and row controls to be reachable and to report expanded state, so that I can use the narrow list without a pointer.
20. As a ticketbox user, I want the statuses to come from the server's status metadata, so that status labels, tones, and order stay consistent with the rest of ticketbox.

## Implementation Decisions

- Narrow mode starts at viewport width 48rem (768px) and below, detected with a live media query; resizing across the breakpoint toggles between the existing table and the narrow list without reload.
- Narrow mode applies only to the Tickets and Deleted tabs. The Homes tab and all dialogs keep their current layout and responsive CSS.
- No backend, API, database, or configuration change. The narrow list consumes the same paged list responses and status metadata as the wide table.
- The frontend rendering layer owns grouping and layout. Grouping runs at render time over the tickets already fetched for the current page; the existing fetch, error, pager, filter, and selection state stay the single owners of their data. There is no new cache, lock, or persistence.
- Status groups follow the fixed lifecycle order from the server's status metadata: Draft, Ready, Followed, Done, Closed. Any status value not present in that metadata is appended after the known statuses in order of first appearance. Groups with zero tickets on the current page are omitted. Ticket order inside each group preserves the current list order.
- Each group header is a button showing the Status pill, a singular/plural ticket count for the current page, and a chevron; it toggles the group and exposes `aria-expanded`. All groups start expanded. Collapse state lives in page memory only, is not persisted across reloads, and resets when the page is reloaded.
- Narrow rows show: selection checkbox when the existing spawn-selection rules make it visible, title cut to one line with a tooltip naming title and short record id, unread comment badge per existing rules (hidden on Deleted), Home chip with tooltip, Agent Attachment indicator (working spinner + "Agent Working" or dot + "Agent Attached", tooltip with agent and tmux session/window; hidden on Deleted), Created At and Updated At in short local form with the full timestamp in a tooltip, and the row's existing Edit or Restore action. The row's Status is carried by its group header, so the row does not repeat it.
- Clicking a narrow row opens the existing view dialog. Interactive children (checkbox, Edit/Restore, labels) stop propagation so their own action fires. The restore action keeps the existing confirmation.
- Unread badge, Agent Attachment indicator, Spawn selection rules, row actions, status labels, status tones, and time formatting reuse the existing shared frontend logic and backend-provided values rather than duplicating them.
- The existing filters, bulk Spawn bar, pager, page error, and empty-state copy ("No tickets yet." / "No deleted tickets.") remain above/below the narrow list. The table itself is hidden in narrow mode so only one list representation is visible and reachable.
- The prototype's chosen variant is B (Status Groups). The full prototype is preserved on branch `prototype-narrower-panel-width` at commit `20e1bf2`; it is a design reference only and its switcher, other variants, and prototype code do not land.

## Testing Decisions

- Tests assert observable behavior through public seams, never internal implementation details.
- Seam 1: the pure frontend logic module's exported grouping helper, tested with the existing node test runner. Prior art is the existing pure frontend logic tests. It covers fixed lifecycle order from server status metadata, omitting empty groups, preserving ticket order inside a group, appending unknown statuses in first-appearance order, and page-local counts. It fails if the grouping behavior reverts.
- Seam 2: the rendered embedded frontend in a browser against an isolated seeded backend, at a wide viewport and at narrow viewports (390×844 and 360×[a phone height]), plus a live resize across the 48rem breakpoint. It confirms: table vs Status Groups switch, group order and counts, collapse/expand and `aria-expanded`, row fields and tooltips, row click view, Edit/Restore, checkbox selection and bulk Spawn, filters, pager, Deleted tab, dark theme, no horizontal overflow, and Homes tab unchanged. This is the existing browser verification practice for embedded frontend changes; no browser harness exists in the repo, so it is a verification step rather than a checked-in test.
- The repo's existing check script, Go tests, frontend node tests, status-tone check, and input-attribute check stay green; no new backend tests are needed because no backend behavior changes.

## Required Skills

- `miso` — required by the repo for every task.
- `tdd` — implement the grouping logic test-first at Seam 1.
- `code-review` — review the diff before handover.

## Acceptance Criteria

- [x] At 48rem (768px) and below, the Tickets and Deleted tabs render the Status Groups list instead of the table; wider viewports render the existing table; resizing across the breakpoint switches live without reload.
- [x] Groups render in fixed lifecycle order from server status metadata (Draft, Ready, Followed, Done, Closed), unknown statuses after, only non-empty groups shown, ticket order inside each group preserved, and counts match the current page.
- [x] Group headers are clickable and keyboard-operable, show Status pill, count, and chevron, reflect `aria-expanded`, start expanded, and collapse state is memory-only.
- [x] Narrow rows show checkbox when selection applies, title with tooltip and unread badge, Home chip, Agent Attachment indicator, Created At and Updated At with full timestamp tooltips, and Edit or Restore action; clicking the row opens the ticket view; row controls do not trigger the row click.
- [x] The narrow layout has no horizontal overflow at 390px and 360px widths and works in light and dark themes.
- [x] Search, Home/Status filters, Reset, Refresh, New Ticket, pager, bulk Spawn bar, and shared-Home selection rules keep working in narrow mode.
- [x] Homes tab and dialogs remain unchanged.
- [x] Pure grouping logic tests cover order, empty groups, preserved order, unknown statuses, and counts, and fail if the behavior is reverted.
- [x] Browser verification passes at wide and narrow viewports including live resize, and the repo's full check script passes.

## Out of Scope

- Narrow layout for the Homes tab.
- Redesigning or reworking View, Edit, Create, or other dialogs for narrow widths beyond existing responsive behavior.
- Backend, API, database schema, or configuration changes.
- Persisting collapsed group state.
- Configurable breakpoint or a user toggle between table and Status Groups.
- Changes to list sorting, filtering, paging, Spawn behavior, Agent Attachment data, or unread comment rules.

## Further Notes

- Prototype verdict: variant B (Status Groups) was picked by the user; variants A (Cards) and C (Accordion) were rejected. Prototype branch `prototype-narrower-panel-width`, commit `20e1bf2`.
- The change is a new feature record for ticketbox; no earlier shipped spec covers narrow viewport behavior.
