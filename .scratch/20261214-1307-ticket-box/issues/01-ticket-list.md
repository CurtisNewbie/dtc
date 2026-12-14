# 01: Ticket table, create and paged list

**What to build:** The ticket box opens in the browser and holds real tickets. A ticket can be created with a title, status (draft or ready), home and description — all required, title and home capped at 512 characters. The list below shows tickets newest first, 20 per page, each row carrying title, status, home and last update, with status labels and the create form's option list taken from the server rather than hardcoded. The schema is applied on startup, so a fresh `~/.dtc/dtc.db` yields a working box.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] A ticket can be created with title, status, home and description, with status limited to draft or ready.
- [x] Creating with a missing or blank required field is rejected with `VALIDATION_FAILED`.
- [x] The list is ordered newest first and paged 20 per page, with a total count over the filtered set.
- [x] Status labels and the option list for the form are returned by the server, not held in the page.
