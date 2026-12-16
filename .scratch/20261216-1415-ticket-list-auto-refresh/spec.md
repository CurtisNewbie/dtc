**Status:** done

## Problem Statement

A user viewing the Tickets tab sees stale data: new Tickets, Status changes, edits, deletes and
restores made elsewhere do not appear until the page is manually refreshed. The ticket box is
updated by agents over HTTP while the page is open, so the open list drifts from the server.

## Solution

The server pushes a small change signal over Server-Sent Events whenever a Ticket mutation
succeeds. The Tickets tab keeps one EventSource open and refetches its current page with its
current filters and paging on every signal and on every (re)connection, so the list stays current
without pressing Refresh.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want new Tickets to appear on the Tickets tab without manual refresh, so I see work as it is filed.
2. As a dtc user, I want Ticket Status changes to appear on the Tickets tab without manual refresh, so I see which Tickets are ready, followed, done or closed.
3. As a dtc user, I want edited Ticket title, Home and updated time to appear on the Tickets tab without manual refresh, so the list matches the server.
4. As a dtc user, I want deleted Tickets to leave the Tickets tab without manual refresh, so the list matches the live set.
5. As a dtc user, I want restored Tickets to return to the Tickets tab without manual refresh, so the list matches the live set.
6. As a dtc user, I want the list to refresh when a Ticket comment is appended, so any change to a Ticket triggers a current list.
7. As a dtc user, I want my current page, search keyword and Status filters preserved on an automatic refresh, so the view does not jump or reset.
8. As a dtc user, I want the Deleted and Homes tabs to keep their existing manual refresh behaviour, so auto-refresh scope stays the Tickets tab.
9. As a dtc user, I want the list to catch up after a dropped SSE connection reconnects, so changes missed during the drop appear.
10. As a dtc user, I want a failed background refetch to leave the current table in place without replacing it with an error, so a transient failure does not disrupt browsing.
11. As a dtc user, I want the manual Refresh button to keep working and still show errors when it fails, so explicit refresh behaviour is unchanged.
12. As a dtc user, I want one slow or disconnected browser tab not to block Ticket mutations for other requests, so the ticket box stays reliable.

## Implementation Decisions

- **Transport:** Server-Sent Events at `GET /ticket/events`, using the existing native EventSource in the browser. No WebSocket and no new dependency.
- **Event payload:** signal only — the event carries no Ticket rows or list payload. The frontend refetches `GET /ticket/list` with the current page and filters; the list remains server-owned and paged.
- **Triggers:** every successful Ticket mutation publishes a signal: create, update, status transition, delete, restore, and comment append. Mutation endpoints' requests, responses and error codes are unchanged. A failed or rejected mutation publishes nothing.
- **Broadcast ownership and order:** the Ticket domain layer owns the mutation and publishes to an in-memory hub only after the database write succeeds; the HTTP handler only subscribes to the hub and streams events. Existing per-Ticket locks stay as they are; no cache is added. Broadcasting is non-blocking, so a slow or disconnected subscriber never delays a mutation; multiple signals may coalesce into one pending signal per subscriber because the signal has no payload.
- **Subscriber lifecycle:** each SSE connection gets its own subscription and removes it when the request ends or the write fails. No event history is stored.
- **Frontend wiring:** one EventSource is open from page load and stays connected regardless of active tab, browser visibility or open dialogs. On an incoming event, the frontend refetches only when the Tickets tab is active; on Deleted or Homes it does nothing. On every EventSource `open` (initial connection and reconnects), it refetches the current Tickets page when the Tickets tab is active.
- **Automatic refetch behaviour:** silent on failure — keep the current table and wait for the next event or connection open. It preserves `state.page` and current filters and uses the existing list rendering path and stale-response sequence guard.
- **Manual Refresh:** unchanged; still calls the current page refresh and still shows the page error when it fails.
- **SSE format:** `text/event-stream`; a named `tickets-changed` event with a fixed non-empty data line. No initial event on connect; the client's open handler handles the initial fetch.

## Testing Decisions

- Tests verify external behaviour at the confirmed seams, not private helpers: event delivery through real HTTP responses and the rendered list's refetch policy.

### Seams

1. **Go HTTP seam** — web handler tests against `GET /ticket/events` plus the Ticket mutation endpoints. Covers: each successful mutation delivers a signal to connected subscribers, failed mutations deliver none, multiple subscribers each receive the signal, and a closed subscriber is cleaned up. Misses browser EventSource behaviour.
2. **Frontend logic seam** — existing `node:test` suite over pure frontend logic. Covers the auto-refresh decision: only the Tickets tab refetches on an event; Deleted and Homes do not; background failure policy stays silent. Misses real DOM/EventSource wiring, which is verified with the isolated server and a browser check when the user confirms one.
3. **Go package hub seam** — ticket-package test over subscribe/unsubscribe: a subscription receives a notification, unsubscribe removes and closes it, and later notifications do not deliver. The HTTP seam also asserts the active subscriber count rises while connected and returns to baseline after disconnect, so removing the handler unsubscribe fails a test.

### Prior art

- Go HTTP endpoint tests follow the existing Ticket endpoint test pattern: in-memory SQLite, test router, real requests.
- Frontend tests follow the existing pure-logic test file and the embedded-script syntax check in `scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`, for the HTTP handler and SSE conventions.
- `tdd` and `code-review` — per dev-flow.

## Acceptance Criteria

- [x] `GET /ticket/events` opens a `text/event-stream` response and stays open until the client disconnects.
- [x] Each successful Ticket create, update, status transition, delete, restore and comment append delivers a `tickets-changed` event to every connected subscriber.
- [x] Failed or rejected mutations deliver no event.
- [x] A disconnected or slow subscriber does not block mutations and is removed from the hub.
- [x] The Tickets tab refetches its current page and filters on a `tickets-changed` event and on EventSource open/reconnect.
- [x] The Deleted and Homes tabs do not refetch on events.
- [x] Background refetch failures keep the current table and show no page error; manual Refresh still shows errors.
- [x] The pure frontend auto-refresh decision tests and all Go tests pass via `./scripts/check.sh`.

## Out of Scope

- Auto-refresh of the Deleted tab and Homes tab.
- Pushing Ticket rows or full list payloads over the stream; WebSocket transport.
- Refreshing an open view/edit dialog or its comments.
- Persisted event history, cross-process/multi-instance sync, or authentication.
- Pausing the connection when the browser tab is hidden or a dialog is open.
- Schema changes, new dependencies or new configuration keys.

## Further Notes

- This is a ticketless spec: its acceptance criteria are the review and suite checklist.
- Frontend browser verification follows the project's frontend-verification reference: ask before opening a browser.
