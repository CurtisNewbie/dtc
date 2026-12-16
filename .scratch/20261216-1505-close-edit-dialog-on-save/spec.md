**Status:** done

## Problem Statement

After a Ticket box user edits a Ticket, clicks Save to review the changes, and confirms the save in the review pane, the Edit Ticket dialog stays open. The save is already complete and the list is refreshed, so the open dialog is stale and the user must close it by hand.

## Solution

Close the Edit Ticket dialog after a confirmed save succeeds, leaving the refreshed Ticket list in view. A failed save keeps the dialog open with its error so the user can retry.

## Repos

- dtc — base `main`

## User Stories

1. As a Ticket box user, I want the Edit Ticket dialog to close after I confirm Save, so that I return to the Ticket list once my edit is saved.
2. As a Ticket box user, I want the Ticket list to show the saved Ticket when the dialog closes, so that I can confirm the save took effect.
3. As a Ticket box user, I want no "Unsaved edit" chip or local draft left for a Ticket I just saved, so that I am not prompted to resume or discard work that is already saved.
4. As a Ticket box user, I want the Edit Ticket dialog to stay open with the error when a save fails, so that I can correct the problem and try again.
5. As a Ticket box user, I want other dialogs and flows to behave as before, so that existing deletion, restore, status change, and New Ticket behavior is unchanged.

## Implementation Decisions

- The change applies only to the Edit Ticket dialog's save flow: Save opens Review Changes, then Save in the review pane sends the Ticket update and confirms the save.
- After the update succeeds, the list refreshes, the Ticket's unsaved edit is cleared, and the Edit Ticket dialog closes.
- Closing after save must not recreate an unsaved edit draft from the pre-save field values.
- If the update fails, the dialog stays open, leaves Review Changes, shows the error, and keeps the entered fields so the user can retry.
- No other dialog behavior changes: New Ticket still closes after Create, and status, delete, and restore confirmations stay as they are.
- No API, data, or configuration contract changes.

## Testing Decisions

- This is frontend dialog behavior wired through the browser's DOM in the embedded page script; no existing automated seam observes dialog open/close behavior, and asserting on a helper invented only for the test would test implementation detail.
- No new automated test seam is introduced.
- Existing checks in `scripts/check.sh` still run (build, Go tests, embedded script syntax, status tone contrast, frontend logic tests).
- Browser verification covers the success path (edit a Ticket, confirm Save, dialog closes, list shows updated Ticket, no "Unsaved edit" chip remains) and the failure path (failed update keeps the dialog open with error and entered values).

## Required Skills

None

## Acceptance Criteria

- [x] After the Review Changes pane's Save succeeds, the Edit Ticket dialog closes.
- [x] The refreshed Ticket list shows the saved changes.
- [x] No "Unsaved edit" chip or stored local draft remains for the saved Ticket.
- [x] A failed save keeps the Edit Ticket dialog open with the error shown and entered fields preserved.
- [x] Other dialogs and flows are unchanged.
- [x] `scripts/check.sh` passes.
- [x] Browser verification confirms the success and failure paths.

## Out of Scope

- Removing or changing the Review Changes confirmation step.
- Changing New Ticket, status change, delete, or restore flows.
- Changing autosave or unsaved-edit behavior beyond clearing the saved Ticket's draft on a successful save.
- Backend, API, schema, or configuration changes.

## Further Notes

Ticket: `201M9YSKC8AKS8MZA8THTB2EGDM` — "dtc close edit dialog when save is confirmed".
