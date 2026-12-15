# 02: New-ticket unsaved edits with record ids, database sync and picker

**What to build:** Composing a new ticket keeps each unsaved edit as its own row. The create
dialog opens blank without a record id; the first edit where both title and description are non-empty
(trimmed) mints a 27-character `record_id` in the browser and creates the edit in localStorage and,
within 3 seconds, in the `new_ticket_edit` table, retried until confirmed. Later edits update by
id; clearing title or description drops the edit locally and on the server. A `new_ticket_edit` row
holds the record id, a JSON payload `{title, home, description, status}`, and `edited_at`.
`POST /edit-draft/new/save`, `GET /edit-draft/new/list` and `POST /edit-draft/new/discard` follow
the spec's contracts. The chip shows the newest modified time and the count, opens a picker listing
each edit's title and modified time, with a detail view and Resume/Discard; the chip also marks
edits not yet backed up. Load merges local and server rows by `edited_at`, newest wins. The hourly
sweep also deletes new-ticket edits older than 7 days. Old `dtc.draft.new` local key is dropped
without migration.

**Blocked by:** 01 (Existing-ticket unsaved edits mirrored to the database)

**Repo:** dtc

**Status:** done

- [x] `new_ticket_edit` table applied by AutoMigrate: `record_id` primary key, `payload` JSON
      `{title, home, description, status}`, `edited_at` epoch-ms column (indexed).
- [x] Endpoints `POST /edit-draft/new/save`, `GET /edit-draft/new/list`,
      `POST /edit-draft/new/discard` follow the spec's contracts, validation (trimmed non-empty
      title and description, creatable status, field limits), newest-wins guard, idempotent
      discard, list ordered newest first; `doc/api.md` regenerated.
- [x] Browser mints the record id at the first title+description edit, updates by id, drops the
      edit when either is cleared, and creates nothing for a blank dialog.
- [x] New-ticket edits sync to the database within 3 s, retry until confirmed, merge newest-wins
      on load, and mark unsynced in the chip.
- [x] The chip shows the newest modified time (and count when more than one) and opens a picker:
      each row shows title and modified time, clicking shows details, Resume loads fields into the
      create dialog, Discard removes the row locally and on the server.
- [x] The hourly sweep deletes new-ticket edits older than 7 days.
- [x] Old `dtc.draft.new` key is removed on load without migration.
- [x] Tests at the two agreed seams: HTTP handlers through the gin router and the edit-draft
      domain service over temporary SQLite (upsert by id, threshold validation, list ordering,
      7-day sweep).
