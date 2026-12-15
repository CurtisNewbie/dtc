# Code review rules: dtc

Mistakes this repo keeps making, each one a tell that shows up in a diff. Written by reviews;
empty until one finds a mistake here.

- **Async action double-submit**: a save/submit handler awaits a request without an in-flight guard or
  leaves its action controls enabled, so repeated clicks send duplicate requests; set a pending flag
  and disable the triggering controls until the request settles.
- **Mode-dependent overlay width**: a state/mode class that resizes a dialog or panel leaves a
  fixed-position sibling positioned against the old width, so it overlaps the wider content; position
  the sibling from the active dialog width or move it inline for that mode.
- **Dead control**: a toggle or action is shown while its precondition is false (no changes → Show
  Diff), or its dependent pane stays open when the precondition disappears; hide the action when it
  cannot act and close its pane when the precondition becomes false.
- **SQLite ASCII-only case folding**: SQLite `lower()` and `LIKE` fold ASCII only, so a
  case-insensitive uniqueness check or search over user-entered text accepts duplicates or misses
  non-ASCII variants; store a Go-folded key at write time and compare/search that column.