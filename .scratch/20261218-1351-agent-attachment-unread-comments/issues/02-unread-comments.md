# 02: Unread Comments

**What to build:** Each Ticket records how many Comments it has and how many were read last. Existing
Tickets are backfilled at startup so existing Comments start read; new Tickets start at 0 and
appending a Comment increments the Comment count without changing Updated At. Marking a Ticket read
sets its last-read count to the current Comment count without changing Updated At and notifies the
ticket change stream. The ticket list returns `unreadCommentCount` for every entry, computed inside
the existing list query with no per-ticket queries. The ticket table shows a small red numbered
circle beside the Title for unread Comments and hides it at 0 while keeping title truncation and
tooltip intact. Opening the View dialog loads Comments and then marks the Ticket read; Comments
appended while the dialog remains open stay unread until the next open, and the table badge clears
on refresh.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Ticket rows store Comment count and last-read count, backfilled at startup so existing
      Comments start read, with new Tickets starting at 0.
- [x] Appending a Comment increments Comment count only; marking read resets unread to 0; neither
      changes Ticket Updated At.
- [x] `POST /ticket/comments/read` returns the specified payload and error codes; deleted Tickets
      are rejected and all non-deleted statuses are allowed.
- [x] Ticket list entries include `unreadCommentCount` computed in the list query with a fixed
      query count independent of Ticket page size.
- [x] The ticket table shows a small red numbered circle beside the Title for unread Comments,
      hides it at 0, and keeps title truncation and tooltip intact.
- [x] Opening the View dialog loads Comments then marks them read; Comments appended while the
      dialog stays open remain unread until the next open.
- [x] Mark-read notifies the ticket change stream so the table badge clears.
