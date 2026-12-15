# Ticket comments

**Status:** done

## Problem Statement

Agents working a ticket learn extra context — what they tried, links, decisions — beyond the single
followed or done remark. A status-move remark is written once at transition and cannot carry later
notes. The owner also has no read-only place to see a ticket's details and the agent's notes side by
side: clicking a row both opens the ticket and starts editing, so reading and editing are not
separate actions.

## Solution

A ticket gains an append-only list of **Comments** that agents add through the HTTP API in any status
except soft-deleted. Each comment carries its trimmed non-empty content and the server time it was
added. Comments are not returned in ticket list entries; a separate read endpoint returns them newest
first for the ticket's **View** dialog. Each ticket row opens through explicit buttons instead of a
row click: **View** opens a read-only dialog with the ticket details, remarks, a right-hand comments
panel and the status/delete/restore actions the server allows; **Edit** opens the edit dialog for
editable tickets only. Deleted rows offer **View** and **Restore**.

## Repos

- dtc — base `main`

## User Stories

1. As an agent, I want to append a comment to a ticket through the API, so that I can record extra information beyond the status remark.
2. As an agent, I want each comment to carry its content and the server time it was added, so that the owner can see when it was recorded.
3. As an agent, I want comments accepted in any ticket status, so that I can add information while a ticket is draft, ready, followed, done or closed.
4. As an agent, I want comments rejected on soft-deleted tickets with `TICKET_READ_ONLY`, so that hidden tickets are not written to.
5. As an agent, I want blank or whitespace-only comments rejected with `VALIDATION_FAILED`, so that empty notes cannot be stored.
6. As an agent, I want comment content trimmed before storage, so that accidental surrounding whitespace is removed.
7. As an agent, I want no maximum comment length, so that long details can be recorded like descriptions.
8. As an agent, I want the append response to return the created comment with its server time, so that I can confirm what was stored.
9. As an agent, I want append validation to run before ticket lookup, so that a bad content error is reported consistently.
10. As an agent, I want comments to remain append-only with no edit or delete operation, so that recorded history cannot be rewritten.
11. As an agent, I want to read a ticket's comments through the API, so that I can see what earlier agents recorded.
12. As an agent, I want comments returned newest first, so that the latest information appears first.
13. As an agent, I want comments readable for a soft-deleted ticket, so that the record survives deletion.
14. As an agent, I want a missing or unknown ticket id rejected with `TICKET_NOT_FOUND`, so that calls against wrong ids fail clearly.
15. As the owner, I want appending a comment to leave the ticket's Updated At unchanged, so that the list reflects field and status work, not notes.
16. As the owner, I want ticket list entries to stay free of comments, so that normal list responses keep their shape and size.
17. As the owner, I want comments preserved through status changes, field edits, delete and restore, so that history is never lost.
18. As the owner, I want keyword search to stay on title, home and description, so that search results do not change meaning because of comments.
19. As the owner, I want the ticket table to have an Actions column on both tabs, so that actions are discoverable.
20. As the owner, I want clicking a row to do nothing and explicit View and Edit buttons to open dialogs, so that reading and editing are separate intentional actions.
21. As the owner, I want the Edit button shown only when the ticket is editable, so that a dead edit control is never offered.
22. As the owner, I want View always shown on live rows, so that every ticket can be read.
23. As the owner, I want deleted rows to offer View and Restore, so that I can read a deleted ticket and still recover it.
24. As the owner, I want View to open a read-only dialog with ticket fields and existing remarks, so that I can read without entering an edit state.
25. As the owner, I want View to keep the status change and Delete/Restore actions the server allows, so that acting on a ticket stays in the read-only dialog.
26. As the owner, I want View to have no Edit button, no edit inputs, no Show Diff and no Save, so that it stays read-only.
27. As the owner, I want Edit to open the existing edit form with Title, Home and Description, diff preview and Save review flow, so that editing keeps its shipped behavior.
28. As the owner, I want Edit to have no status change or Delete/Restore controls, so that actions live in View only.
29. As the owner, I want the Edit dialog body to show only inputs, diff and review, so that status and remarks are read in View.
30. As the owner, I want unsaved-edit merge, chip, Resume and Discard to work only in Edit, so that View never creates or changes drafts.
31. As the owner, I want View to show a Comments panel on the right when the ticket has comments, so that I can read agent notes beside the ticket.
32. As the owner, I want the Comments panel hidden when the ticket has no comments, so that empty space is not reserved.
33. As the owner, I want each comment to show its time and content, newest first, so that I can follow the notes.
34. As the owner, I want the comments panel to load when View opens and ignore stale responses, so that it always matches the ticket shown.
35. As the owner, I want a comments fetch failure to show the ticket error while keeping ticket details visible, so that the dialog degrades clearly.
36. As the owner, I want comments rendered as plain text, so that arbitrary content is safe and readable.
37. As the owner, I want the two-column View dialog to fit the viewport and stack on narrow screens, so that comments stay readable.
38. As a later agent, I want the ticket-box skill to document the comment endpoints, so that agents know how to append and read comments.

## Implementation Decisions

- **Comment** is the domain term: an append-only note an agent attaches to a **Ticket** through the
  API, carrying its content and server time. Comments are separate from the status-move remarks;
  remarks keep their existing rules.
- The existing ticket model gains one `comments` column storing a JSON array of comment objects,
  newest first. GORM `AutoMigrate` adds the column; existing rows take the empty-array default, so
  no backfill runs. No DDL snapshot is maintained, per the repo ADR.
- A comment object has `content` (string, trimmed, non-empty, no length cap, plain text) and `time`
  (string, server time at append, serialized the same way as ticket `createdAt`/`updatedAt`). It has
  no id or author. There is no edit or delete operation for comments.
- `POST /ticket/comment` accepts `{id, content}`, appends one comment in any status, and returns the
  created comment `{content, time}`. Content is trimmed; empty or whitespace-only content is
  `VALIDATION_FAILED`. Content validation runs before the ticket lookup. A missing or unknown ticket
  id is `TICKET_NOT_FOUND`. A soft-deleted ticket is `TICKET_READ_ONLY`.
- `GET /ticket/comments?id=<recordId>` returns `{comments: [{content, time}, ...]}` newest first. A
  ticket with no comments returns an empty array. Reads are allowed for soft-deleted tickets. A
  missing or unknown ticket id is `TICKET_NOT_FOUND`. Comments are not paged. Equal timestamps keep
  the later append first.
- Ticket entries returned by list, deleted list, create, update, status, delete and restore keep
  their existing shape and do not carry comments. Keyword search stays over title, home and
  description; comments are not searched.
- Appending a comment writes only the `comments` column. It leaves the ticket's `updated_at`,
  status, remarks, deleted flag and all other columns unchanged. Status changes, field edits,
  delete and restore leave comments untouched.
- Orchestration: handlers decode the request, call one domain function and return its result. The
  domain layer validates content before taking the ticket's existing keyed lock, then loads the
  ticket, rejects deleted, decodes the comment list, prepends the new comment and updates the
  `comments` column, all under that lock; it returns the created comment. Reads use one query and
  need no lock. There is no cache and no database transaction; the per-ticket lock serializes
  appends against each other and against other ticket writes.
- The generated HTTP API documentation is regenerated with the new handlers, and the ticket-box
  agent skill documents the comment endpoints.
- The frontend stays plain JavaScript with no build step and follows the repo's frontend
  conventions: Title Case labels, dialog capped at the viewport height with a scrolling body,
  button gaps, confirmation before state changes, write refreshes, and escaped text.
- Both tabs show an Actions column. The ticket row is no longer clickable or keyboard-activatable.
  Live rows show **View** always and **Edit** only when the server reports the ticket editable.
  Deleted rows show **View** and **Restore**. The empty-state row spans all five columns.
- **View** opens the read-only dialog: header shows the ticket title, the Deleted badge when
  deleted, and the body shows the ticket fields, non-empty Followed Remark and Done Remark, and
  Updated At. Status is a control when the ticket has legal next statuses and a badge otherwise.
  The footer keeps the existing status change, Delete and Restore actions according to the server
  flags, plus Close. View has no edit inputs, no Show Diff toggle, no Save and no Edit button.
  Existing confirmations and list refreshes for status change, delete and restore are unchanged.
- **Edit** opens only from the Edit button for editable tickets. Its body contains only the Title,
  Home and Description inputs plus the diff and review panes; its header is `Edit Ticket` or
  `Review Changes`. The existing Show Diff / Hide Diff toggle, debounced diff, review-before-save
  flow, Save/Close/Cancel behavior, error display and post-save refresh remain as shipped. Edit has
  no status control, remarks, Updated At, Delete or Restore.
- The existing unsaved-edit behavior (local and server mirroring, merge on open, unsaved badge,
  chip, Resume and Discard) applies only in the Edit dialog for editable tickets. Opening or closing
  View never merges, displays, modifies or discards an unsaved edit draft and never flushes hidden
  edit fields.
- View fetches `GET /ticket/comments?id=<recordId>` each time it opens. When comments are non-empty,
  the dialog uses two columns: ticket details on the left and a `Comments` panel on the right; the
  panel lists comments newest first, each showing its time formatted like other ticket timestamps
  and its content as escaped plain text. When there are no comments, or while loading, or on fetch
  failure, the panel stays hidden and the dialog uses its single-column layout. The dialog stays
  viewport-capped and the columns stack on narrow viewports. A response for a ticket no longer open
  is discarded. A fetch failure shows the dialog error without hiding the ticket details. Edit
  never fetches or shows comments.

## Testing Decisions

- Good tests observe behavior through public boundaries and survive refactoring: no assertions on
  private helpers, no follow-up database query to prove a write the boundary already returns, and
  expected values come from the spec or known literals.
- Seams:
  - **Domain ticket service** (existing seam, real temporary SQLite): append and list comment
    rules — trimming, empty rejection, any non-deleted status accepted, deleted rejection,
    newest-first order, server timestamp present, unchanged Updated At and other columns, comments
    preserved through status change, field update, delete and restore, empty list for a ticket with
    no comments, unknown id. This catches the rules and storage.
  - **HTTP handlers** (existing seam, router with the miso test environment): `POST
    /ticket/comment` and `GET /ticket/comments` request and response shapes, field names, ordering,
    failure codes and validation-before-lookup; ticket list/deleted/other entries keep their shape
    without comments; deleted read allowed. This catches the contract, not the rules.
  - **Frontend logic** (existing Node logic-test seam): any pure decision newly extracted for row
    action availability, comment ordering or timestamp display is tested as a plain function. DOM
    behavior — row buttons, View/Edit dialog split, unsaved-edit placement, comments panel fetch and
    layout — has no DOM test harness and is verified in a browser against the acceptance criteria,
    asking before opening a browser as the frontend verification reference requires.
- Prior art: existing ticket service tests, web handler tests, frontend logic tests and the
  repository check script.

## Required Skills

- `miso` — handler annotations, generated API documentation, GORM `AutoMigrate`, `dbquery` and
  error codes.
- `tdd` and `code-review` — the build loop.
- `frontend-code-review` — review of the browser diff.

## Acceptance Criteria

- [x] The ticket table gains a `comments` JSON column via `AutoMigrate`, defaulting to an empty array; no DDL snapshot is added.
- [x] `POST /ticket/comment` appends a trimmed non-empty comment `{content, time}` in any non-deleted status; empty or whitespace content is `VALIDATION_FAILED` before lookup; deleted is `TICKET_READ_ONLY`; unknown id is `TICKET_NOT_FOUND`; content has no length cap.
- [x] `GET /ticket/comments?id=` returns `{comments: [{content, time}, ...]}` newest first, an empty array when none exist, allows soft-deleted tickets and rejects unknown ids with `TICKET_NOT_FOUND`.
- [x] Appending a comment changes only the `comments` column: Updated At and all other columns stay unchanged; ticket entries omit comments; search is unchanged; status/update/delete/restore preserve comments; no edit or delete comment operation exists.
- [x] Rows are not clickable or keyboard-activatable; both tabs have an Actions column; live rows offer View and Edit only when editable; Deleted rows offer View and Restore; empty-row layout spans all columns.
- [x] View is a read-only dialog showing ticket details, non-empty remarks, Updated At and the server-allowed status change/Delete/Restore actions; it has no edit inputs, Show Diff, Save or Edit button.
- [x] Edit is available only for editable tickets and shows only Title/Home/Description inputs, the existing diff preview and Save review flow, with existing unsaved-edit merge/chip/Resume/Discard; it has no status change, Delete/Restore or read-only info rows; View never touches unsaved edit drafts.
- [x] View fetches comments on each open; non-empty comments appear on the right newest first with locale time and escaped content; empty comments keep the panel hidden and single-column layout; the dialog stays viewport-capped and stacks on narrow viewports; stale responses are ignored; a fetch error shows the dialog error with ticket details still visible; Edit never fetches comments.
- [x] The generated API documentation and ticket-box agent skill document the comment endpoints.
- [x] The repository check script passes; service, handler and frontend logic tests cover the agreed seams; the frontend is verified following the frontend-verification reference.

## Out of Scope

Editing or deleting comments after append; per-comment id or author; comment pagination; searching
comment content; returning comments in list or other ticket entries; adding comments from the browser
UI; live updates or polling; changing status-move remarks, the status lifecycle, the edit diff flow
or unsaved-edit sync beyond where those dialogs live; a schema snapshot; authentication.

## Further Notes

- Shipped specs this changes: ticket-box (list row actions and ticket dialog), followed-status
  (remarks and dialog detail), unsaved-edit-drafts and ticket-edit-diff (edit dialog behavior).
  Those specs stay frozen as history; this new record carries the change.
- The schema stays in the GORM model with `AutoMigrate`, per ADR-0001.
- The repo glossary gains the **Comment** term.
