# 01: Followed status across the lifecycle

**What to build:** A fifth status, Followed, sits between ready and done. An agent marks a ready ticket followed; the ticket's title, home and description freeze; the dialog offers Done, Ready and Closed from there and no Save; a followed ticket is still deletable and restorable. Ready no longer moves straight to done. The status filter lists Followed and filters on it, and the create form still offers only Draft and Ready.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] The status option list carries five values with labels Draft, Ready, Followed, Done, Closed, and `creatable` true only for Draft and Ready.
- [x] The eight legal transitions succeed; every other pair is rejected — `INVALID_TRANSITION` when the ticket is not read-only, `TICKET_READ_ONLY` when it is.
- [x] `ready → done` is rejected with `INVALID_TRANSITION`; `done` has no outgoing transition.
- [x] A followed ticket rejects title, home and description edits with `TICKET_READ_ONLY` and accepts moves to done, ready and closed.
- [x] The ticket dialog's status select offers Followed exactly when the server allows it, shows no Save on a followed ticket, and leaves Save on draft and ready.
- [x] The status filter lists five statuses and filters followed tickets correctly.
- [x] Deleting and restoring a followed ticket keeps its status and works as before.
- [x] `GLOSSARY.md` names Followed and states the new lifecycle.
