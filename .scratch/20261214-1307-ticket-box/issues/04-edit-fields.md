# 04: Edit ticket fields

**What to build:** Opening a ticket's dialog shows its fields, and a draft or ready ticket can have its title, home and description changed and saved. Title and home stay non-empty and within 512 characters; description may be cleared. The save is confirmed first, the list refetches after it lands, and a ticket that became read-only (done, closed) rejects the edit with `TICKET_READ_ONLY`.

**Blocked by:** 01, 03.

**Repo:** dtc

**Status:** done

- [x] A draft or ready ticket's title, home and description can be edited and the change is visible in the list after a refetch.
- [x] An update with a blank title or home is rejected with `VALIDATION_FAILED`; a cleared description is accepted.
- [x] Editing a done or closed ticket is rejected with `TICKET_READ_ONLY`.
- [x] The save asks for confirmation before the request fires.
