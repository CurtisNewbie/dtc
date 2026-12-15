# Ticket edit diff

**Status:** done

## Problem Statement

While editing an existing Ticket, the user cannot see what changed between the saved Ticket and the
current unsaved edits. Title, Home and Description are plain edit controls, so reviewing an edit
before saving relies on memory. The user wants a manual preview of the changes, formatted like a
git diff, and a review step before Save commits the update.

## Solution

The existing-Ticket edit dialog gains two connected diff views. While editing, a **Show Diff /
Hide Diff** toggle reveals a side-by-side layout: the three fields on the left and a GitHub-style
line diff on the right, comparing the saved Ticket with the current unsaved field values. Clicking
Save with changes switches the same dialog to a read-only full-dialog review diff with **Cancel**
and **Save** actions; only that **Save** sends the update.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want the edit dialog to keep showing the normal editable fields until I ask for
   a diff, so that editing is not crowded by previews I did not open.
2. As a dtc user, I want one Show Diff / Hide Diff toggle for Title, Home and Description, so that
   I can reveal every field's changes with one control.
3. As a dtc user, I want the toggle to start off whenever I open the edit dialog, so that each edit
   starts in the normal form.
4. As a dtc user, I want the diff to compare the saved Ticket against my current unsaved field
   values, so that I see exactly what Save will change.
5. As a dtc user, I want the diff to show all three fields side by side with their inputs, so that
   I can read each change next to the text I am editing.
6. As a dtc user, I want a GitHub-style line diff with red/green rows, line-number gutters, `-`/`+`
   markers and `@@` hunks, so that the preview reads like a familiar git diff.
7. As a dtc user, I want single-line Title and Home changes shown as the old line removed and the
   new line added, so that their diffs follow the same line-based format.
8. As a dtc user, I want an unchanged field to say **No changes** while diff is on, so that I can
   tell at a glance which fields differ.
9. As a dtc user, I want the diff preview to update after typing pauses, so that it reflects my
   edits without flickering on every keystroke.
10. As a dtc user, I want the preview to handle an emptied field correctly, so that clearing a
    field shows its removal in the diff.
11. As a dtc user, I want clicking Save with changes to show a read-only review of every field's
    diff before anything is saved, so that I can inspect the exact change before it reaches the
    server.
12. As a dtc user, I want **Cancel** on the review view to return to editing with my fields and
    diff toggle state intact, so that I can adjust without losing work.
13. As a dtc user, I want **Save** on the review view to be the only action that sends the update,
    so that no Ticket change happens before I confirm the review.
14. As a dtc user, I want clicking Save with no changed fields to stay in the editor and send
    nothing, so that an empty save does not open review or change the Ticket.
15. As a dtc user, I want a failed update to return me to editing with my values and an error
    message, so that I can retry without retyping.
16. As a dtc user, I want a successful save to return the dialog to the normal edit view with the
    saved Ticket, so that the dialog reflects what the server accepted.
17. As a dtc user, I want the unsaved edit mirror to keep working while I edit and to be cleared
    after the confirmed save, so that the existing unsaved-edit lifecycle is unchanged.

## Implementation Decisions

- **Frontend-only.** The change lives in the embedded frontend Ticket edit dialog. No backend
  endpoint, request/response field, validation rule, database model, schema or API documentation
  change is added.
- **Baseline.** The diff baseline is always the saved Ticket's `title`, `home` and `description`,
  not a resumed Unsaved edit's stored copy. The diff's other side is the current value of each edit
  control. Status is not part of the diff.
- **Edit mode layout (variant A).** With diff off, the edit form keeps its current arrangement.
  With diff on, the dialog widens into a two-column layout: Title, Home and Description inputs on
  the left and one diff pane on the right. Each field in the pane is labelled by its field name.
  The dialog remains viewport-capped with a scrolling body; on narrow viewports the layout stacks
  so the dialog stays usable.
- **Toggle.** One manual **Show Diff / Hide Diff** control governs all three fields. It is off each
  time the Ticket edit dialog opens, and resets off when the dialog closes. Toggle state survives
  switching to review and returning with Cancel.
- **Diff rendering.** Line-based GitHub-style diff: monospace table with old/new line-number
  gutters, red deletion rows, green addition rows, `-`/`+` markers, context lines and `@@` hunk
  headers for multiline Description. Title and Home render as one removed line and one added line.
  An unchanged field renders **No changes**. Rows are HTML-escaped; diff computation uses line
  tokens so long descriptions do not diff per character.
- **Debounce.** While diff is on, the preview re-renders 300 ms after the last input. The preview
  is not computed while diff is off. The 300 ms value is a frontend constant, not a config key.
- **Save review (variant C).** When the user clicks Save and at least one of title, home or
  description differs from the saved Ticket, the dialog body switches to a read-only full-dialog
  stacked diff of all three fields, using the same line-diff rendering and **No changes** for
  unchanged fields. The dialog header shows `Review Changes` and the footer offers **Cancel** and
  **Save**. Editing controls are unavailable while in review.
- **Confirmation gate.** The review view replaces the existing simple save confirmation for Ticket
  field edits. Only **Save** in review sends `POST /ticket/update`. **Cancel** returns to the edit
  view with field values and Show Diff state preserved and sends nothing. Status, delete and
  restore confirmations are unchanged.
- **No changes.** If no field differs when Save is clicked, the handler stays in the edit view,
  sends no request and does not enter review.
- **Save result.** On successful update, the dialog returns to edit view with the refreshed Ticket
  as rendered by the existing save flow, resets the diff toggle off, clears the pending unsaved
  edit and ensures no debounced edit timer recreates an Unsaved edit after the save. On update
  failure, return to edit view with the entered values intact and show the existing Ticket error.
- **Ownership and ordering.** The frontend owns the diff calculation, review state, debounce and
  save gate. There is no server lock or cache: the sequence is edit → debounced preview → review
  on Save → update request only on review Save → on success discard the Unsaved edit and re-render
  the Ticket. The existing unsaved-edit mirror continues during editing and review until the save
  succeeds or the user cancels; reading and syncing Unsaved edits is unchanged.
- **Prototype decision.** The throwaway UI prototype settled the layout and review flow: variant A
  (side pane) and variant C (review changes on save) were chosen; the character-level in-editor
  variant was dropped. Prototype source is kept on branch `prototype/edit-field-diff`; the winning
  parts are rewritten as production frontend code, not promoted directly.

## Contracts

### Data

N/A — no persisted data changes. Diff state and review state live only in the browser page; no
table, payload shape or uniqueness rule changes. (Pinned guarantee: there is no new key addressed
against storage.)

### Interfaces

Existing `POST /ticket/update` is unchanged: request and response fields, validation and failure
codes stay as shipped. The frontend calls it only from the review view's **Save** action after a
changed-field Save click. No other endpoint is added or changed.

### Config

No config keys. The 300 ms preview debounce is a frontend constant; changing it is a code change.

## Invariants

- The diff baseline is always the saved Ticket values, never the stored Unsaved edit copy.
- Status is never part of the edit diff or review view.
- The edit dialog's Show Diff toggle is off on every dialog open.
- While diff is on, every field renders either its line diff or `No changes`.
- Review mode is read-only.
- No Ticket update request leaves the browser before the user clicks Save inside review mode.
- Cancel from review preserves entered field values and the edit view's Show Diff state.
- Save with no changed fields sends no request and stays in edit view.
- Only draft and ready Tickets are editable; read-only Tickets show no edit form or diff controls.

## States and failure

- **Edit view, diff off**: normal editable fields; existing unsaved-edit mirroring and input
  handling run as before.
- **Edit view, diff on**: split layout with debounced diff pane; unchanged fields show `No changes`.
- **Review view**: read-only full-dialog diff with Cancel and Save; entered fields stay in the
  form state but are not editable until Cancel.
- **Transitions**: diff toggle flips edit view off/on; Save with changes enters review; Cancel
  leaves review for edit view preserving values and toggle; Save in review sends update; success
  returns to edit view with saved Ticket and toggle off; failure returns to edit view with values
  and error visible; Close leaves the dialog and clears toggle state.
- **Failures**: update failure uses the existing Ticket error display and retry path. A terminal or
  non-terminal Unsaved edit sync failure keeps existing behaviour; the new diff/review state never
  itself persists to the server.

## Boundaries

- **Browser ↔ dtc server**: the browser remains the only writer of the diff/review view state; the
  server receives only the existing update request when review Save succeeds. No new idempotency
  key, ordering guarantee or fallback is added; the existing unsaved-edit mirror remains the only
  draft sync boundary.

## Testing Decisions

- The embedded frontend JavaScript has no test harness in this repo; no automated test seam is
  proposed for the diff renderer or dialog state. This follows the shipped unsaved-edit spec.
- Verification runs the existing `scripts/check.sh` (Go build and tests, misoapi drift check, inline
  JavaScript syntax check), plus code review using the project's frontend review checklist. A
  browser check happens only if the user requests one; no browser is opened silently.
- Good tests, where backend tests already exist, observe public HTTP/domain behavior; this change
  adds no backend behavior to test.

## Required Skills

- `miso` — required by `AGENTS.md`; embedded static frontend only, no API change expected.
- `code-review` — standards and spec review before handover.

## Acceptance Criteria

- [x] The existing Ticket edit dialog has one manual Show Diff / Hide Diff toggle for Title, Home
      and Description, off each time the dialog opens and reset on close.
- [x] With diff on, inputs sit on the left and a diff pane on the right; each field shows a
      GitHub-style line diff (red/green rows, line-number gutters, `-`/`+` markers, `@@` hunks for
      Description; old/new lines for Title and Home) or **No changes**.
- [x] The diff compares saved Ticket values against current unsaved field values, updates 300 ms
      after typing pauses while diff is on, and handles empty fields.
- [x] Clicking Save with changed fields switches the dialog to read-only review mode showing all
      three fields' diffs (or No changes) with header `Review Changes` and buttons Cancel / Save.
- [x] Cancel in review returns to edit view with field values and Show Diff state preserved and
      sends no update request.
- [x] Save in review is the only action that sends `POST /ticket/update`; success returns to edit
      view with refreshed Ticket, toggle off, pending unsaved edit cleared, and no stale debounce
      recreating a draft; failure returns to edit view with values preserved and error shown.
- [x] Clicking Save with no changed fields stays in edit view and sends no request.
- [x] Existing status, delete, restore and unsaved-edit behaviors are unaffected; no backend,
      schema or API changes are introduced.
- [x] `scripts/check.sh` passes.
- [x] No new UI copy calls an Unsaved edit a draft; existing glossary vocabulary is used.

## Out of Scope

- Character-level in-editor diff highlighting (prototype variant B, dropped).
- Diff previews in the New Ticket create dialog or the Unsaved edits picker.
- Diffing Status or description remarks.
- Changes to backend validation, persistence, APIs or config.
- A browser-side automated test harness.
- Changes to the frozen shipped specs for the Ticket box and Unsaved edit drafts.

## Further Notes

- Shipped references kept frozen: the Ticket box spec and its edit-fields ticket, and the Unsaved
  edit drafts spec, remain as reviewed; this change has its own record.
- Prototype source for the discarded and winning layout exploration lives on branch
  `prototype/edit-field-diff`; variants A (Side Pane) and C (Review Changes) were chosen.
- Test seam confirmed with the user through the spec/ticket confirmation: none for frontend
  JavaScript; `scripts/check.sh` plus code review is the verification path unless a browser check
  is requested.
