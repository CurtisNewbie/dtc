# Followed status

**Status:** done

## Problem Statement

A ready ticket says its work may start, but nothing records that an agent has actually taken it up.
Two agents can pick the same ticket, and the owner cannot tell an unstarted ticket from one already
occupied. When the work finishes, the ticket jumps to done with no record of what was done, so the
box remembers the idea but loses the outcome.

## Solution

A fifth status, `followed`, sits between ready and done: an agent sets it when it takes a ticket, and
while a ticket is followed its fields are frozen. The lifecycle becomes draft → ready → followed →
done. Entering `followed` or `done` may carry a short remark — what the agent is doing, what it
finished — stored in a column of its own, and shown in the ticket dialog. Both remarks are optional
and are written only by the move that enters their status: no other move clears them, and nothing
edits them without a status move.

## Repos

- dtc — base `main`

## User Stories

1. As an agent taking a ticket, I want to mark it followed, so that the owner can see it is occupied and no other agent starts it.
2. As an agent taking a ticket, I want to attach a short remark when marking it followed, so that the owner knows what I am doing with it.
3. As an agent finishing a ticket, I want to mark it done from followed, so that the outcome is recorded against the ticket.
4. As an agent finishing a ticket, I want to attach a remark when marking it done, so that the ticket says what was actually done.
5. As an agent that cannot continue, I want to move a followed ticket back to ready, so that it returns to the queue for someone else.
6. As the owner, I want a followed ticket read-only, so that the record an agent is working from does not change under it.
7. As the owner, I want a followed ticket still closable, so that a decision to drop the work is recorded like any other.
8. As the owner, I want ready tickets to reach done only through followed, so that every finished ticket carries the work record.
9. As the owner, I want the remark optional, so that a quick status move stays one click.
10. As the owner, I want an empty remark allowed, so that a move never blocks on text I do not have yet.
11. As the owner, I want the followed remark kept when the ticket returns to ready, so that the next agent sees why it was occupied before.
12. As the owner, I want re-entering followed to replace the remark, so that the column always describes the current occupancy.
13. As the owner, I want moves to ready, closed or draft to leave both remark columns alone, so that a remark is never silently lost.
14. As the owner, I want no way to edit a remark without a status move, so that the remark stays tied to the move that produced it.
15. As the owner, I want a remark sent with a move to ready, closed or draft rejected, so that the contract is explicit rather than quietly ignored.
16. As the owner, I want the status in the ticket dialog to offer followed exactly when ready allows it, so that an illegal move is never offered.
17. As the owner, I want the Change status confirmation to offer a remark box when the target is followed or done, so that the note is typed where the move is confirmed.
18. As the owner, I want a move to ready or closed confirmed without a remark box, so that the dialog does not ask for text that would be rejected.
19. As the owner, I want the remark box empty by default, so that it reads as optional.
20. As the owner, I want the remark sent with the confirmed move, so that one request records both status and note.
21. As the owner, I want a read-only remark row in the ticket dialog when a remark exists, so that I can read what the agent wrote.
22. As the owner, I want a ticket in followed to show its followed remark, so that I know what is in progress.
23. As the owner, I want a done ticket to show its done remark, so that the ticket explains the finished work.
24. As the owner, I want a followed ticket with no remark to show no empty row, so that the dialog stays clean.
25. As the owner, I want the status filter to list followed, so that I can filter for occupied tickets.
26. As the owner, I want followed tickets read-only in title, home and description, so that field edits cannot race the agent.
27. As the owner, I want the Save button absent on a followed ticket, so that the dialog matches the server rule.
28. As the owner, I want followed tickets still deletable and restorable like any other ticket, so that the existing recovery path is unchanged.
29. As the owner, I want a deleted followed ticket readable with its remark, so that deleting never hides what the agent recorded.
30. As the owner, I want new tickets to start in draft or ready only, so that a ticket cannot be born followed or done.
31. As the owner, I want existing done tickets to keep working with an empty remark, so that the schema change needs no backfill.
32. As the owner, I want keyword search to stay on title, home and description, so that search results do not change meaning.
33. As a later agent, I want the status move endpoint to accept the remark, so that one call records the move and its note.
34. As a later agent, I want the ticket entry to carry both remarks, so that a client can read them without a second call.

## Implementation Decisions

- Statuses become five: `draft`, `ready`, `followed`, `done`, `closed`, labelled `Draft`, `Ready`, `Followed`, `Done`, `Closed`. `creatable` stays true for draft and ready only, and a new `remark` flag is true for followed and done. The status table keeps its role as the single place a status's label, flags, remark capability and legal targets are stated, and the server returns value, label, creatable and remark to the page.
- Legal transitions: draft → ready, draft → closed, ready → followed, ready → closed, followed → done, followed → ready, followed → closed, closed → draft. `ready → done` is removed. `done` stays terminal. A move to the current status, or any pair not listed, is rejected: `INVALID_TRANSITION` when the ticket is not read-only, `TICKET_READ_ONLY` when it is.
- Fields are editable only in `draft` or `ready`, and not while deleted. `followed`, `done` and `closed` accept no field edit; `followed` and `done` additionally offer no Save in the page. The read-only rule for a status move becomes "the status has at least one legal target", which is unchanged; followed's targets make its moves legal while its fields stay frozen.
- Two columns join the model: `followed_remark` and `done_remark`, both free text, not null, default empty, with no length cap — the same shape as description. `AutoMigrate` adds them; existing rows take the default, so no backfill runs and a done ticket written before this change simply has an empty done remark.
- A status move may carry one `remark` string. It is trimmed. When the target is `followed` the value is written to `followed_remark`, when `done` to `done_remark`; with any other target a non-empty remark is a `VALIDATION_FAILED`. That remark check runs before the lookup, alongside the unknown-status check, so it outranks the transition legality of the same request. Moves that do not target followed or done never write either column, so followed → ready and followed → closed keep the note, and re-entering followed replaces it.
- Remarks are write-once at the transition: no endpoint, and no page control, changes either column without a status move. `POST /ticket/update` does not touch them.
- The ticket entry gains `followedRemark` and `doneRemark`, always present (empty string when unset), so the page can render without a second request. The existing entry fields and their meanings are unchanged.
- Keyword search stays over title, home and description; remarks are not searched. `%` and `_` handling, ordering and paging are unchanged.
- The HTTP surface is unchanged except `POST /ticket/status`, whose body gains the optional `remark` field. All other endpoints and their failure codes keep their contract; `VALIDATION_FAILED` additionally covers a remark sent with a target other than followed or done.
- The frontend keeps plain JavaScript in the embedded page, with no build step. The status select in the ticket dialog is built from the current status and `nextStatuses`, so `Followed` appears exactly when ready or followed allows it. Choosing a target whose status carries `remark` opens the Change status confirmation with an optional Remark textarea in its body, above Cancel and Change; any other target opens the same confirmation without the box. The confirmed call carries the remark. Cancelling closes the confirmation and puts the select back on the ticket's status.
- The ticket dialog shows a read-only `Followed Remark` or `Done Remark` row with the corresponding text whenever it is non-empty, whichever status the ticket is in; an empty remark shows no row. The row is read-only in every status, including deleted.
- The status filter's checkbox panel lists the server's five statuses in table order. Nothing else about the filter changes.
- Orchestration: unchanged. Each write takes the existing per-ticket mutex from the read to the statement's return, and the remark is written in the same single update statement as the status, so the two cannot land apart. There is no cache, no transaction, and no cross-system write.
- GLOSSARY gains **Followed** and its lifecycle wording; the old ticket-box spec stays frozen as history.

## Testing Decisions

- Good tests observe behaviour through the seam: no assertions on internal helpers, and no follow-up query to prove a write the seam already returns.
- Two existing seams carry it. First, the domain ticket service, against a real temporary SQLite database: the transition matrix with followed, the read-only rule for followed fields, and the remark rules — written on entering followed or done, absent otherwise, untouched by leaving, replaced on re-entry, rejected with a non-matching target, trimmed before storage. Second, the HTTP handlers, through the router with the miso test environment: the status request carries the optional remark and the entry carries both fields, including their empty values. The contract stays at that seam, not the rules.
- Prior art: the existing ticket status and ticket service tests, and the web handler tests, all in this repo.
- The frontend has no automated tests. It is verified in Chrome against the acceptance criteria, following the repo's frontend verification reference, with a throwaway server and database.

## Contracts

### Data

One table, `ticket`, one row per ticket. `record_id` is the primary key and the only key any interface addresses; the store holds one row per record id by construction, so no interface needs a duplicate rejection rule.

| Column | Type | Null | Default | Meaning |
|---|---|---|---|---|
| record_id | text(27), primary key | no | — | ticket id, application-generated |
| title | text | no | — | ticket title, ≤512 characters |
| home | text | no | — | where the work starts, ≤512 characters |
| description | text | no | `''` | free text, no length cap |
| status | text | no | — | one of draft, ready, followed, done, closed |
| followed_remark | text | no | `''` | why the ticket is followed; written by the move into followed |
| done_remark | text | no | `''` | what was done; written by the move into done |
| trace_id | text(32) | no | `''` | audit: trace of the last write |
| created_at | datetime | yes | current time | creation time |
| created_by | text(255) | no | `''` | audit: creator |
| updated_at | datetime | yes | current time | last write time |
| updated_by | text(255) | no | `''` | audit: last writer |
| deleted | integer (boolean) | no | 0 | soft-delete flag |

Index intent is unchanged: status and creation time serve the filtered, ordered list.

### Interfaces

`GET /ticket/list` and `GET /ticket/deleted` are unchanged except that `status` accepts five values, and the status option list carries five entries of `{value, label, creatable, remark}`: `creatable` is true only for draft and ready, `remark` only for followed and done.

Ticket entry: the existing fields — `id`, `title`, `home`, `description`, `status`, `createdAt`, `updatedAt`, `editable`, `deletable`, `nextStatuses`, `restorable` — plus:

| Field | Type | Notes |
|---|---|---|
| followedRemark | string | empty when never set |
| doneRemark | string | empty when never set |

`POST /ticket/status`

| Field | Type | Required | Notes |
|---|---|---|---|
| id | string | yes | the record id |
| status | string | yes | the target status; one of the five values |
| remark | string | no | trimmed; written to followed_remark or done_remark when the target is followed or done; a non-empty value with any other target is `VALIDATION_FAILED`; empty is always accepted |

Response: the updated ticket entry. `POST /ticket/create`, `POST /ticket/update`, `POST /ticket/delete` and `POST /ticket/restore` keep their fields and responses; `update` never writes either remark.

Failure codes are unchanged in meaning: `VALIDATION_FAILED` (missing or invalid field, unknown status value, remark with a non-matching target, out-of-range paging), `TICKET_NOT_FOUND`, `TICKET_READ_ONLY` (field edit or status change on a followed, done, closed or deleted ticket; a followed ticket's own legal moves and a closed ticket's reopen are the exceptions), `INVALID_TRANSITION` (a known target the current status may not move to). Validation runs before the lookup.

### Config

No new configuration keys. Title and home limits remain contract values, not configuration.

## Invariants

- A ticket's status is always one of draft, ready, followed, done, closed.
- A `followed` ticket never changes title, home or description.
- A `done` ticket never changes status and never changes title, home or description.
- A `closed` ticket changes only by reopening to draft.
- `followed_remark` changes only when a ticket enters followed; `done_remark` changes only when a ticket enters done. No other operation writes either column.
- Remarks are optional and never gate a move.
- A deleted ticket accepts no field edit and no status change, only restoring.
- Restoring a ticket never changes its status or its remarks.
- Soft-deleting never removes a row, never changes status and never clears a remark.
- Only the server decides which transitions and actions are legal; the page renders what it is told.
- Every list response's `total` counts the filtered set, not the page.

## States and Failure

States: `draft`, `ready`, `followed`, `done`, `closed`; terminal: `done`. Deleted is a flag orthogonal to status and can be set from any status.

```
draft ──▶ ready ──▶ followed ──▶ done
  │         │           │
  │         │           ├──▶ ready      (agent gives it up)
  └────┬────┴────┬──────┘
       ▼         ▼
     closed ──▶ draft
```

If the diagram and the list below disagree, the list wins.

Legal transitions: draft → ready, draft → closed, ready → followed, ready → closed, followed → done, followed → ready, followed → closed, closed → draft.

Failure handling is unchanged: a rejected request changes nothing and returns its code with a message. Each request touches one ticket, so partial success does not exist. No retry logic and no background work.

## Boundaries

- Browser client: the page is the only client of the API; it holds no workflow rules of its own and renders the label, flags and targets the server sends.
- SQLite file at `~/.dtc/dtc.db`: dtc is its only writer; no other system reads it. Schema changes are applied by `AutoMigrate` at startup.
- No external service, message, cache or lock beyond the in-process per-ticket mutex. There is no cross-system write, so no idempotency key or ordering guarantee is needed.
- No rate limiting: the server binds loopback and serves one user.

## Required Skills

- `miso` — web layer, DTOs and handlers, sqlite middleware, error handling.
- `tdd` and `code-review` — the build loop, per the workflow.

## Acceptance Criteria

- [x] The status option list carries five values with labels Draft, Ready, Followed, Done, Closed, `creatable` true only for Draft and Ready and `remark` only for Followed and Done.
- [x] The eight legal transitions succeed; every other pair is rejected — `INVALID_TRANSITION` when the ticket is not read-only, `TICKET_READ_ONLY` when it is.
- [x] `ready → done` is rejected with `INVALID_TRANSITION`; `done` has no outgoing transition.
- [x] A followed ticket rejects title, home and description edits with `TICKET_READ_ONLY` and accepts moves to done, ready and closed.
- [x] A move into followed stores the trimmed remark in `followed_remark`; a move into done stores it in `done_remark`.
- [x] A move without a remark into followed or done succeeds and leaves the column empty.
- [x] A non-empty remark with a target other than followed or done is rejected with `VALIDATION_FAILED` and changes nothing.
- [x] Leaving followed for ready or closed keeps `followed_remark`; entering followed again replaces it.
- [x] Deleting and restoring a ticket never change status or either remark.
- [x] The ticket entry carries `followedRemark` and `doneRemark`, empty when unset, on both the list and the single-ticket responses.
- [x] Existing rows survive `AutoMigrate` with empty remarks; a done ticket written before the change shows no done remark.
- [x] The ticket dialog's status select offers Followed exactly when the server allows it, shows no Save on a followed ticket, and leaves Save on draft and ready.
- [x] A move to followed or done confirms with an optional Remark box in the confirmation; a move to ready or closed confirms without it; confirming sends the remark, cancelling reverts the select.
- [x] The dialog shows a read-only remark row only when the matching remark is non-empty, in any status including deleted.
- [x] The status filter lists five statuses and filters followed tickets correctly.
- [x] The frontend verification in Chrome passes the criteria above against a throwaway server and database, and is cleaned up afterwards.
- [x] `GLOSSARY.md` names Followed and states the new lifecycle.

## Out of Scope

- Editing either remark without a status move.
- Searching or filtering by remark.
- Backfilling remarks on existing tickets, or rewriting the old ticket-box spec.
- Recording who followed a ticket beyond the existing audit columns.
- Notifications, reminders, or any agent-facing skill, MCP surface or CLI.
- Authentication, users, permissions, non-local exposure.

## Further Notes

The old spec `.scratch/20261214-1307-ticket-box/spec.md` covers this behaviour and shipped; it stays
frozen as reference for what it shipped. `followed` means an agent has taken the ticket up, so the
read-only rule protects the working copy. The remark is the agent's note to the owner, not a log: one
remark per occupancy, replaced on the next one.
