# 03: Comments panel in the View dialog

**What to build:** Opening a ticket's View dialog fetches its comments through `GET /ticket/comments?id=`. When comments exist, the dialog shows a right-hand Comments panel listing them newest first, each with its locale-formatted time and escaped content; when there are no comments, or while loading, or on fetch failure, the panel stays hidden and the dialog keeps its single-column layout. The dialog stays viewport-capped and the columns stack on narrow screens. A stale response for a ticket no longer open is discarded, a fetch error shows in the dialog without hiding ticket details, and Edit never fetches or shows comments.

**Blocked by:** 01: Comment API and documentation; 02: Ticket row View/Edit buttons and dialog split.

**Repo:** dtc

**Status:** done

- [x] Opening View fetches that ticket's comments; non-empty comments show a right-hand Comments panel newest first, each with time formatted like other ticket timestamps and content rendered as escaped plain text; no comments keep the panel hidden and the single-column layout.
- [x] Loading or fetch failure keeps the panel hidden; a fetch failure shows the dialog error while ticket details stay visible; stale responses for a previous or closed ticket are ignored.
- [x] The View dialog stays capped at the viewport height and the two-column layout stacks on narrow viewports; comment content stays readable and wrapped.
- [x] Edit never fetches or displays comments; the repository check script passes, any newly extracted pure helpers are covered by frontend logic tests, and the frontend is verified following the frontend-verification reference.
