# 01: Existing-ticket unsaved edits mirrored to the database

**What to build:** Unsaved edits to an existing ticket survive in the database. A ticket's dialog
keeps writing localStorage first on the existing debounce, and a 3-second timer mirrors the dirty
edit to the server, retrying until confirmed, even after the dialog closes. A `ticket_edit` row
holds a generated 27-character `record_id`, the ticket's record id under a unique index, a JSON
payload `{title, home, description}`, and a browser-supplied `edited_at` epoch-ms column. The chip
marks an edit that is saved locally but not yet backed up. Loading the page merges local and server
copies by `edited_at`, newest wins, pushing local newer rows and pending deletions. Saving the
ticket or discarding the edit deletes the row; an hourly miso cron task deletes ticket edits older
than 7 days and ticket edits whose ticket is missing, deleted, or not editable. Old
`dtc.draft.ticket.*` localStorage keys are dropped on load without migration.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] `ticket_edit` table applied by AutoMigrate: `record_id` primary key, `ticket_record_id`
      unique index, `payload` JSON, `edited_at` epoch-ms column (indexed).
- [x] Endpoints `POST /edit-draft/ticket/save`, `GET /edit-draft/ticket?ticketId=`,
      `POST /edit-draft/ticket/discard` follow the spec's contracts, error codes
      (`VALIDATION_FAILED`, `TICKET_NOT_FOUND`, `TICKET_READ_ONLY`), newest-wins guard, and
      idempotent discard; `doc/api.md` regenerated.
- [x] Ticket dialog writes localStorage on the 500 ms debounce and posts dirty edits and pending
      deletions every 3 s, retrying until confirmed, continuing after the dialog closes.
- [x] A failed post marks the edit in the chip as saved locally, not yet backed up.
- [x] Load merge keeps the newer `edited_at` on both sides, pushes local-only rows, re-sends
      pending deletions; terminal 4xx rejection stops retry and drops the local edit.
- [x] Ticket-edit drafts resume only via the chip, never automatically; save/discard/return to
      baseline deletes the row locally and on the server.
- [x] Hourly cron sweep deletes ticket edits older than 7 days and those whose ticket is missing,
      deleted or not editable; reads do not filter.
- [x] Old `dtc.draft.ticket.*` keys are removed on load without migration.
- [x] Tests at the two agreed seams: HTTP handlers through the gin router and the edit-draft
      domain service over temporary SQLite.
