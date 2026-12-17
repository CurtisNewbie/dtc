# 01: Home Option spawn fields

**What to build:** A dtc user can store an optional absolute path and an optional extra prompt on a
Home Option, edit or clear them later, see the absolute path in the Homes table, and read both
fields back from the Home Option API. Existing Home Option create, edit, search, ordering and
delete behaviour stays unchanged.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Home Option create, update and list accept/expose optional `absolutePath` and `extraPrompt`,
      trimming outer whitespace, storing empty as empty string, preserving extra prompt newlines,
      and clearing on update when omitted/empty.
- [x] Existing Home Option validation, uniqueness, paging, search, delete and ticket-isolation
      tests stay green, with new tests covering the fields.
- [x] Homes Add/Edit dialog edits both optional fields and sends them on create/update; Homes table
      shows the `Absolute Path` column.
- [x] New inputs carry the repo's required input attributes; embedded frontend logic tests and
      generated API registration/docs are updated so misoapi drift and check script pass.
