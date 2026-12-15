# 02: Save review changes confirmation

**What to build:** Clicking Save in the Ticket edit dialog with changed fields switches the same dialog to a read-only full-dialog review diff of Title, Home and Description, using the same GitHub-style line diff and **No changes** for unchanged fields. The header says `Review Changes` and the footer offers Cancel / Save. Cancel returns to editing with field values and Show Diff state intact; only Save in review sends `POST /ticket/update`. Clicking Save with no changed fields stays in the edit view and sends nothing. On success the dialog returns to the normal edit view with the refreshed Ticket, toggle off, pending unsaved edit cleared, and no stale debounce recreating a draft; on failure it returns to editing with values preserved and the existing Ticket error shown. Status, delete and restore confirmations stay unchanged.

**Blocked by:** 01: Edit dialog side-by-side diff preview

**Repo:** dtc

**Status:** done

- [x] Clicking Save with changed fields switches the dialog to read-only review mode showing all three fields' diffs (or No changes) with header `Review Changes` and buttons Cancel / Save; no update request fires before review Save.
- [x] Cancel in review returns to edit view with field values and Show Diff state preserved and sends no request.
- [x] Save in review sends `POST /ticket/update`; success returns to edit view with refreshed Ticket, toggle off, pending unsaved edit cleared, and no stale debounce recreating a draft; failure returns to edit view with entered values and error shown.
- [x] Clicking Save with no changed fields stays in edit view and sends no request.
- [x] Existing status, delete, restore and unsaved-edit sync behaviors are unaffected.
- [x] `scripts/check.sh` passes; no backend, schema or API changes.

Prototype reference: winning Review Changes variant (C) on branch `prototype/edit-field-diff`; rewrite as production frontend code, do not promote the prototype file.
