**Status:** done

## Problem Statement

ticketbox attaches an agent to Tickets through Spawn or a followed remark session id, and currently shows only whether that agent process is running. The user cannot see from ticketbox whether an attached agent is waiting for confirmation or a question, or what state its session is in. They want ticketbox to detect attached agents' session status and show, at a glance, how many agents are attached across the whole ticket box and which ones are waiting for confirmation next to their ticket rows.

## Solution

ticketbox polls the local OpenCode v2 service for the sessions of running attached agents and derives each session's status: Waiting for Confirmation (pending form or permission request), Working (active), Error (failed outcome), or Idle. When an attached agent is not running, or its status cannot be determined, it is excluded from the summary; unknown running agents keep a plain Agent Attached indicator and are not counted. A Summary Bar on the Tickets tab shows the whole-box count of distinct attached agents and the per-state breakdown, refreshed live. Wide table rows and narrow Status Groups rows show an inline session state pill next to the ticket, with Waiting for Confirmation visually unmistakable; the View dialog Agent Attachment Status row reflects the same state. The chosen layout is prototype variant A (Summary Bar).

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want to see the number of distinct agents attached across the whole ticket box, so that I know how many agents are currently working on tickets.
2. As a ticketbox user, I want the summary to break those attached agents into Waiting for Confirmation, Working, Idle, and Error, so that I can see where attention is needed.
3. As a ticketbox user, I want a ticket row whose attached agent is waiting for confirmation to show that state clearly next to the ticket, so that I can jump straight to the agent that needs my answer.
4. As a ticketbox user, I want waiting for confirmation shown with text and an icon in a warning tone, so that it is distinguishable without relying on color alone.
5. As a ticketbox user, I want working, idle, and error session states shown next to ticket rows too, so that I can tell each attached agent's state without opening the ticket.
6. As a ticketbox user, I want batch tickets that share one spawned agent to count as one agent in the summary while every ticket in the batch shows that agent's state on its row, so that counts reflect actual agents.
7. As a ticketbox user, I want the summary to cover tickets on all pages, not just the current page, so that the number is true for the ticket box as a whole.
8. As a ticketbox user, I want agents whose process is not running to be excluded from counts and to show no indicator, so that stopped attachments do not inflate the summary.
9. As a ticketbox user, I want an agent that is running but whose status is unavailable to show no session pill and not be counted, with its View dialog showing Status Unavailable, so that ticketbox never presents a guessed state.
10. As a ticketbox user, I want the summary bar only on the Tickets tab, so that Deleted and Homes tabs keep their current layout.
11. As a ticketbox user, I want the summary and row states to update live when an agent's status changes or attachments appear/disappear, so that I do not need to reload the page.
12. As a ticketbox user, I want the summary and row indicator to appear in the narrow Status Groups layout as well as the wide table, so that both layouts show agent status.
13. As a ticketbox user, I want to see the session state in the View dialog's Agent Attachment Status row, so that the detail view agrees with the list.
14. As a ticketbox user, I want pending form questions and permission requests from a session or its subagents to count as Waiting for Confirmation, so that blocking prompts are surfaced.
15. As a ticketbox user, I want a failed session to show Error and a non-busy non-failed session to show Idle, so that the four states map to OpenCode's real activity.
16. As a ticketbox user, I want ticketbox to work without ocbar installed, by reading OpenCode's local service endpoint directly, so that the feature depends only on OpenCode.
17. As a ticketbox user, I want ticket lists to keep working when OpenCode is not running or its service file is missing, so that ticketbox never breaks because status detection is unavailable.
18. As a ticketbox user, I want an existing attachment with no OpenCode session id or no session reported yet to degrade to unknown, so that partial information is handled gracefully.
19. As a ticketbox user, I want the summary bar to show zero Agents Attached and zero state counts when nothing is attached, so that the empty state is clear.
20. As a ticketbox user, I want the summary bar and row pills to work in light and dark themes and not overflow narrow viewports, so that the UI stays consistent.
21. As a screen-reader user, I want the summary counts and state pills to carry accessible labels, so that agent status is readable without sight of the icons.
22. As a ticketbox user, I want existing Spawn, Agent Attachment, followed-remark fallback, Unread Comment, and narrow layout behavior to keep working, so that this feature layers on top without regressions.

## Implementation Decisions

- Poll the OpenCode v2 local service directly, like ocbar: discover `~/.local/state/opencode/service.json` (`url`, `password`, `pid`), rewrite an unspecified/`0.0.0.0`/`::` host to `127.0.0.1`, authenticate with HTTP Basic (`opencode` as username, the file's password), and query the session, active, form, and permission endpoints. No ocbar or bridge plugin dependency. OpenCode setup/install is out of scope.
- Status derivation follows ocbar's rules over the session tree: build parent/child links from the session list; for each attached running agent's session id, consider the session and its descendants; Waiting for Confirmation if any of them has a pending form or permission request, else Working if any is in the active set, else Error if the attached session's outcome is `failed`, else Idle. Precedence is waiting > working > error > idle.
- Only running attachments (per the existing tmux/process checker) can have a session status. Non-running attachments have no session status and render no agent indicator. Attachments are identified by their existing sources: stored Agent Spawn session id, or followed remark `session=ses_...` fallback.
- An agent is one distinct OpenCode session id. Multiple Tickets sharing one spawned session or one remark session count once in the summary and each show that agent's state on its row.
- An attached agent's status is unknown (empty) when the OpenCode service file is missing, the service is unreachable or unhealthy, a required session or active request fails, or the session id is absent from OpenCode's session list (for example before its first message). Unknown running attachments are excluded from summary counts and show a plain Agent Attached indicator with no session pill; their View dialog Status shows Status Unavailable.
- A background status checker runs every 2 seconds with an immediate startup check, stops on shutdown, and skips OpenCode HTTP work when no running attached agents exist. Each cycle reads the service file fresh, fetches session status inputs once, atomically swaps the in-memory session-status snapshot, and emits the existing agent-attachments-changed event for the ticket ids whose attachment status changed. A missing/failed service or request degrades to unknown for that cycle and retries next cycle; it never fails the ticket list.
- The spawn domain owns detection and the in-memory status snapshot (existing checker state extended or a sibling status checker in the same domain, started and stopped with the existing agent checker lifecycle). The web layer reads the snapshot and returns it in existing list/attachment responses plus a new summary endpoint. The frontend owns only display and refresh; no new database column, table, or cache is added, and no lock ordering beyond the existing checker mutex is introduced.
- Summary counts are computed on request from all non-deleted Tickets with Agent Attachments that are running and have a known status, deduped by OpenCode session id. Counts are: total attached distinct agents, then Waiting for Confirmation, Working, Idle, Error. The summary endpoint returns labels from the backend so the UI does not keep a second copy of state labels.
- Agent Attachment responses add the session status value and its display label; existing fields (`agent`, `tmuxSession`, `tmuxWindow`, `running`) stay unchanged.
- Frontend: use prototype variant A (Summary Bar). On the Tickets tab only, above the list filters, render a summary bar with the total Agents Attached and the state breakdown in the server's order; the bar shows all four states even at zero and highlights Waiting for Confirmation when non-zero. Hide it on Deleted and Homes tabs.
- Row display: for a known session status, replace the existing agent spinner/label with a state pill containing an icon and the label (spinner for Working, dot for Idle, `!` for Waiting for Confirmation, `×` for Error, each in its state tone). In the wide table the pill sits after the title text in the title cell; in the narrow Status Groups layout it sits in the row meta after the Home chip. For unknown running attachments keep a plain Agent Attached indicator without spinner or session state; for non-running attachments render no indicator. Deleted rows have no Agent Attachment and render none.
- View dialog: the Agent Attachment Status row shows the state pill for known status, Status Unavailable for running-but-unknown, and the existing Not Running for stopped attachments.
- Live updates reuse the existing SSE event channel and the existing agent-attachments-changed event; the frontend refreshes the visible list and the summary on status events, on normal refresh/auto-refresh, and when opening the Tickets tab. The summary request runs alongside the list request and failure of the summary shows no summary bar (degrade), not a page error.
- The chosen prototype is variant A (Summary Bar); the full prototype is preserved on branch `prototype-agent-session-status` at commit `049e618` as a design reference only. Its other variants, fixtures, stub-state logic, and prototype code do not land.

## Contracts

### Data

Agent Attachment JSON gains two fields; all existing fields stay:

| Field | Type | Meaning |
|---|---|---|
| `sessionStatus` | string | `waiting`, `working`, `idle`, `error`, or empty when unknown/not running |
| `sessionStatusLabel` | string | Display label for the state: `Waiting for Confirmation`, `Working`, `Idle`, `Error`, or empty |

Existing Agent Spawn rows hold one agent per row with a unique `sessionId` and are shared by one or more Tickets; the Agent Attachment summary dedupes by that session id and counts one per distinct running session with a known status. No schema or migration change is needed; existing `agent_spawn.session_id` and followed-remark session ids supply identity. Session status is transient in-memory state; it is lost on restart and recomputed by the next poll.

### Interfaces

- `GET /ticket/agent-summary` — no parameters. Success response data:

| Field | Type | Meaning |
|---|---|---|
| `attached` | int | Total distinct running attached agents with a known status, whole non-deleted ticket box |
| `states` | array | Always four entries in order: `{value, label, count}` for `waiting`, `working`, `idle`, `error` |

  Labels are `Waiting for Confirmation`, `Working`, `Idle`, `Error`. `attached` equals the sum of state counts. Failures use the existing API error envelope; no new error codes.
- Existing `GET /ticket/list`, `GET /ticket/deleted`, and `GET /ticket/attachment` responses include `sessionStatus` and `sessionStatusLabel` on each non-null Agent Attachment; the new fields are additive and may be empty strings.
- Existing `GET /ticket/events` stream keeps its event types; `agent-attachments-changed` now also fires when a session status changes, with the affected ticket ids. No new event type is added.
- All API handler/DTO changes regenerate the misoapi registration and API docs in the same change.

### Config

No new configuration keys. The poll interval is a fixed 2-second constant; the OpenCode service file path is the fixed `~/.local/state/opencode/service.json` under the running user's home; per-request OpenCode HTTP timeout is 2 seconds so a hung service cannot stall the checker.

## Invariants

- Ticket lists and all existing ticket operations keep working when OpenCode is unavailable; status detection failure only degrades status display to unknown.
- Only running attached agents with known status are counted in the summary; non-running and unknown attachments are never counted or assigned a guessed state.
- Distinct-agent counts dedupe by OpenCode session id across all non-deleted Tickets; summary values never depend on the current page.
- Wide table layout and narrow Status Groups layout both show the same status pill for a ticket; Deleted and Homes tabs keep their current behavior and summary is Tickets-tab only.
- Waiting for Confirmation always includes text and an icon, not color alone.
- No database schema change, no new config knob, and no ocbar runtime dependency.

## States and failure

- Status values per attached running agent: `waiting`, `working`, `idle`, `error`, or empty (unknown). Precedence: waiting > working > error > idle. Non-running: empty and hidden.
- OpenCode service file missing, unreadable, unhealthy, auth rejected, session list/active failure, or session id absent → all affected attachments unknown for that cycle; retry on the next 2-second cycle. Form/permission request failure for a directory degrades that directory to no pending input for that cycle.
- Attachments are cleared by existing ticket status changes and deletion; the snapshot recomputes from current attachments each cycle, so removed agents leave the summary and row indicators on the next cycle/event.
- Status changes emit the existing agent-attachments-changed event for affected ticket ids. If no running attachments exist, the checker clears statuses and performs no OpenCode requests.

## Boundaries

- OpenCode v2 local HTTP service is the sole external boundary; ticketbox only reads from it (no writes, no form replies, no permission decisions). Discovery and auth come from `service.json` (`url`, `password`), with unspecified host rewritten to `127.0.0.1`, HTTP Basic `opencode:<password>`, and endpoints `GET /api/info` (health), `GET /api/session?limit=100&order=desc` (`data[]` with `id`, `parentID`, `outcome`, `location.directory`), `GET /api/session/active` (`data` map keys active session ids), and per-directory `GET /api/form?location[directory]=<dir>` and `GET /api/permission/request?location[directory]=<dir>` (`data[]` items carrying `sessionID`). Ticketbox polls every 2 seconds and never assumes the service is up; ordering of a cycle is read service → fetch sessions/active/forms/permissions → derive snapshot → swap → emit events. No cross-system write or idempotency key exists.
- Ticketbox SQLite remains the owner of Tickets, Agent Spawns, and followed remarks; the frontend reads only ticketbox HTTP endpoints and never talks to OpenCode.

## Testing Decisions

- Tests assert observable behavior through public seams, never internal implementation details, and come from an independent expected value (the status rules above).
- Seam 1 (Go boundary/domain): status detection tested against an `httptest` fake OpenCode service plus the existing fake launcher that controls running state. Prior art is the existing spawn checker and remark-agent tests using fake launchers. Covers waiting via form and via permission request, descendant waiting/active, working, error, idle, precedence, non-running exclusion, service file missing/unhealthy/session absent unknown, 2-second cycle/skip with no attachments, status-change event emission, distinct-agent dedupe, summary counts across non-deleted tickets, and additive attachment fields.
- Seam 2 (web API): handler tests for `GET /ticket/agent-summary` and attachment fields in list/attachment responses, following existing web handler test patterns; misoapi regeneration drift checked by the repo check script.
- Seam 3 (pure frontend logic): exported functions for summary bar model, row session status view (known/unknown/stopped), and label/tone mapping tested with the existing node frontend test runner.
- Seam 4 (browser verification): rendered embedded frontend against an isolated backend with seeded tickets and controlled status data (fake OpenCode service and live tmux attachment or equivalent seeded state) at wide and narrow viewports, light/dark, covering summary bar placement on Tickets only, counts and live updates, row pills in wide table and narrow Status Groups, waiting emphasis, unknown/stopped indicators, View dialog states, zero state, no horizontal overflow, and Homes/Deleted unchanged. No new browser harness is checked in; this is a verification step.
- The repo's full check script stays green; update existing tests whose expected Agent Attachment shapes/fields or title-cell markup change.

## Required Skills

- `miso` — required by the repo for every task; backend handlers, DTOs, misoapi regeneration, bootstrap/ticker lifecycle.
- `tdd` — implement Go, API, and frontend logic test-first at the confirmed seams.
- `code-review` — review the diff before handover.

## Acceptance Criteria

- [x] Backend polls the OpenCode v2 local service every 2 seconds with immediate startup check, skips OpenCode calls when no running attachments exist, and stops cleanly on shutdown.
- [x] Running attached agents (spawn and followed-remark session ids) receive `sessionStatus` and `sessionStatusLabel` for waiting, working, idle, or error per the precedence and descendant rules; non-running and unknown attachments have empty status.
- [x] Waiting is detected from pending forms and permission requests, including subagents; working from active sessions; error from failed session outcome; idle otherwise.
- [x] Missing service file, unreachable service, failed required requests, or missing session yield unknown without breaking ticket lists; form/permission fetch failures degrade safely.
- [x] `GET /ticket/agent-summary` returns whole-box distinct running attached agent counts with four ordered state entries and labels; sum equals attached; batch-shared agents count once; non-running/unknown excluded; zero returns zeros.
- [x] Session status changes emit the existing agent-attachments-changed SSE event for affected ticket ids.
- [x] Attachment responses in list/attachment include `sessionStatus` and `sessionStatusLabel` additively; API docs/misoapi regenerated.
- [x] Frontend shows prototype variant A Summary Bar on the Tickets tab only, above filters: total Agents Attached plus four state counts with labels, icons, accessible labels, waiting highlight when non-zero, zero state, hidden on Deleted/Homes, live refresh on SSE/refresh/tab open, graceful on summary failure.
- [x] Wide table rows and narrow Status Groups rows show the state pill for known statuses (waiting with text+icon in warning tone, working spinner, idle dot, error icon), unknown running shows plain Agent Attached with no session pill, non-running shows no indicator.
- [x] View dialog Agent Attachment Status shows the state pill for known status, Status Unavailable for running unknown, and Not Running for stopped.
- [x] Light and dark themes render correctly; no horizontal overflow at 390×844 and 360px narrow viewports; Homes and Deleted tabs unchanged aside from Deleted rows having no attachment indicator.
- [x] Go, API, and pure frontend logic tests cover the seams above and fail if reverted; browser verification passes; repo full check script passes.

## Out of Scope

- Clicking a waiting agent from ticketbox to answer/approve it, jumping to its tmux pane, or any OCBar-style notifications, alerts, or sounds.
- Installing or requiring ocbar or the ocbar-bridge plugin.
- Writing to OpenCode (replying to forms, approving permissions, sending messages).
- New configuration keys for polling interval, service path, or enabled state.
- Status history, per-agent timelines, or filtering/sorting tickets by session status.
- Changing Spawn, Agent Attachment lifecycle, followed-remark parsing, tmux/process running detection, or ticket list paging.
- Incremental summary updates on the Deleted or Homes tabs.

## Further Notes

- Prototype verdict: variant A (Summary Bar) was picked by the user; variants B (Count Cards) and C (Attention Strip) were rejected. Prototype branch `prototype-agent-session-status`, commit `049e618`.
- Reference behavior for OpenCode discovery, auth, endpoints, and status precedence comes from ocbar's session monitoring; ticketbox implements its own polling without coupling to ocbar.
- This is a new feature record; no earlier shipped spec covers agent session status.
