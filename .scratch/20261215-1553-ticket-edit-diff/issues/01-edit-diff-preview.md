# 01: Edit dialog side-by-side diff preview

**What to build:** In the existing Ticket edit dialog, a manual Show Diff / Hide Diff toggle reveals a side-by-side preview of changes for Title, Home and Description. Inputs stay on the left, a GitHub-style line diff pane appears on the right, comparing the saved Ticket against the current unsaved field values. Unchanged fields say **No changes**; the preview updates 300 ms after typing pauses. The toggle starts off on each dialog open and resets on close. All existing save/unsaved-edit behavior stays as shipped until the save-review ticket replaces the save confirmation.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] The existing Ticket edit dialog has a single manual Show Diff / Hide Diff toggle for Title, Home and Description; it starts off on each open and resets on close.
- [x] With diff on, the dialog shows inputs on the left and a diff pane on the right; Title, Home and Description each render a GitHub-style line diff (red/green rows, line-number gutters, `-`/`+` markers, `@@` hunks for Description; one removed/added line for Title and Home) or **No changes**.
- [x] The preview compares saved Ticket values with current unsaved field values, updates 300 ms after typing pauses while diff is on, escapes rendered text, and handles empty fields.
- [x] The dialog stays viewport-capped and readable on narrow viewports; read-only Tickets gain no diff controls.
- [x] Existing unsaved-edit mirroring and save confirmation remain unchanged for this slice.
- [x] `scripts/check.sh` passes; no backend, schema or API changes.

Prototype reference: winning Side Pane variant (A) on branch `prototype/edit-field-diff`; rewrite as production frontend code, do not promote the prototype file.
