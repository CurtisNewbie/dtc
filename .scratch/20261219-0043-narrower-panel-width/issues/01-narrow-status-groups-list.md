# 01: Narrow Status Groups list

**What to build:** At viewport widths of 48rem (768px) and below, the Tickets and Deleted tabs show the ticket list as collapsible Status Groups instead of the wide table, switching live on resize and keeping the existing filters, pager, bulk Spawn bar, row actions, selection, unread badges, Agent Attachment indicators, themes, and empty state. Wider viewports keep the existing table; Homes and dialogs stay unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] At 48rem and below, Tickets and Deleted render Status Groups; wider viewports render the existing table; resizing switches live without reload.
- [x] Groups follow fixed lifecycle order from server status metadata (Draft, Ready, Followed, Done, Closed), unknown statuses after, only non-empty groups, in-group order preserved, page-local counts.
- [x] Group headers show Status pill, count, and chevron; click/keyboard toggles; `aria-expanded` reflects state; start expanded; collapse memory-only.
- [x] Rows show checkbox when selection applies, title with tooltip and unread badge, Home chip, Agent Attachment indicator, Created At and Updated At with full timestamp tooltips, Edit or Restore; row click opens view; controls stop propagation.
- [x] No horizontal overflow at 390px and 360px; light and dark themes work.
- [x] Search, Home/Status filters, Reset, Refresh, New Ticket, pager, bulk Spawn bar, and shared-Home selection rules work in narrow mode.
- [x] Homes tab and dialogs unchanged.
- [x] Pure grouping logic tests cover order, empty groups, preserved order, unknown statuses, and counts, and fail if reverted.
- [x] Browser verification passes at wide and narrow viewports including live resize, and the repo's full check script passes.
