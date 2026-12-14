# 03: Status transitions and read-only rules

**What to build:** A ticket moves through its lifecycle from its dialog, and only by the moves the server allows: draft → ready, ready → done, draft or ready → closed, closed → draft. Done is terminal. The dialog shows exactly the moves the ticket permits, each confirmed before it fires, and the list refetches afterwards. A done ticket is fully read-only; a closed ticket accepts only reopening. An illegal move or a field edit on a read-only ticket is rejected by the server with a code, not silently ignored.

**Blocked by:** 01.

**Repo:** dtc

**Status:** done

- [x] The four legal transitions succeed; every other pair is rejected — `INVALID_TRANSITION` when the ticket is not read-only, `TICKET_READ_ONLY` when it is.
- [x] A done ticket rejects field edits and status changes with `TICKET_READ_ONLY`.
- [x] A closed ticket rejects field edits with `TICKET_READ_ONLY` and accepts reopening to draft.
- [x] The dialog offers only the statuses the ticket may move to, as returned by the server.
- [x] Every state change asks for confirmation first, and a successful write refetches the list it changed.
