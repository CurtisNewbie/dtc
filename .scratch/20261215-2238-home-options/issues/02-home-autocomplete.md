# 02: Home autocomplete in Ticket forms

**What to build:** The Home inputs on New Ticket and Edit Ticket remain free text and gain a suggestion dropdown using active Home Options from the list endpoint. Suggestions load remotely only after the user types a non-empty trimmed keyword, debounced by 300ms, with stale responses discarded and selection filling the still-editable input. Empty focus shows a hint and runs no request; errors leave the typed Home usable.

**Blocked by:** 01: Home Option API and Homes tab.

**Repo:** dtc

**Status:** done

- [x] New Ticket and Edit Ticket Home inputs remain free text and show no fetch or candidates on focus with an empty input; a hint indicates typing is needed.
- [x] A non-empty trimmed keyword triggers a 300ms-debounced request to `/home-option/list` for active options newest first, showing one bounded page; stale responses are discarded when the keyword changes.
- [x] Suggestions are selectable by click and keyboard, selecting fills the Home input without locking it, and the user can still type an arbitrary Home not saved as an option.
- [x] Empty results and request failures show a usable state that does not block submitting the ticket or editing the Home text.
- [x] Frontend pure logic helpers are covered by Node logic tests; DOM behavior is verified per the frontend-verification reference; existing Ticket creation, update, unsaved-edit drafts and repository check script behavior stay green.
