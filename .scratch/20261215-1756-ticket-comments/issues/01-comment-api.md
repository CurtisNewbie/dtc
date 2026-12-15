# 01: Comment API and documentation

**What to build:** An agent can append a comment to any non-deleted ticket through the HTTP API and read a ticket's comments through a separate endpoint. Each comment carries trimmed non-empty content and the server time it was added; comments are append-only, stored as a JSON column on the ticket row, returned newest first, and omitted from ticket list entries. Appending changes only the comments column and leaves Updated At unchanged. The generated API documentation and the ticket-box agent skill document both endpoints.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] `POST /ticket/comment` with `{id, content}` trims content, rejects empty or whitespace-only content with `VALIDATION_FAILED` before lookup, appends one comment `{content, time}` in any non-deleted status, returns the created comment, rejects soft-deleted tickets with `TICKET_READ_ONLY` and unknown ids with `TICKET_NOT_FOUND`, and has no content length cap.
- [x] `GET /ticket/comments?id=` returns `{comments: [{content, time}, ...]}` newest first, returns an empty array when none exist, allows soft-deleted tickets, and rejects missing or unknown ids with `TICKET_NOT_FOUND`.
- [x] The ticket table has a comments JSON column with an empty-array default applied by `AutoMigrate`; appending changes only that column; Updated At and other columns stay unchanged; status changes, field edits, delete and restore preserve comments; ticket entries and keyword search keep their existing shapes and meaning.
- [x] Generated API documentation and the ticket-box agent skill document the comment endpoints.
- [x] Ticket service and HTTP handler tests cover the comment rules and contract; the repository check script passes.
