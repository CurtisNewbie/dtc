# View/Edit UI revisions

**Status:** done

## Problem Statement

The **Ticket comments** change put ticket mutations in the read-only **View** dialog and made
**Edit** available only for field-editable tickets. Two follow-up UI reviews changed that model:
**View** needed to look like the edit form with disabled fields instead of detail rows, and every
mutation (status change, Delete) needed to live in **Edit**. The selected list tab was also hard to
tell apart from the unselected one.

## Solution

**View** is strictly read-only: it shows Status, Title, Home and Description in disabled
inputs/textarea matching the Edit form, plus non-empty remarks, Updated At, comments, and Close.
**Edit** opens for every live ticket. It carries the Status select and Delete button; its
Title/Home/Description fields are disabled when the server says the ticket is not editable, and its
diff/review/Save/unsaved-edit flow applies only to editable tickets. Deleted rows keep View and
Restore; Restore is not in View. The selected tab has a blue highlight.

## Repos

- dtc — base `main`

## Implementation Decisions

- View fields use HTML `disabled` inputs/textarea (same labels and controls as Edit) with muted
  disabled styling. View header reads `View Ticket` and keeps the `Deleted` badge.
- View shows Status as disabled text from the server's status label; it never renders a status
  control. View footer has Close only.
- Edit includes a Status select populated from the ticket's current status and `nextStatuses`
  (disabled when there are no legal moves or an action is pending). Changing it keeps the existing
  confirmation, remark prompt, API call, refresh and error handling.
- Edit includes Delete for tickets the server marks `deletable`; it keeps the existing confirmation,
  draft discard, close and refresh behavior.
- Every live row offers View and Edit. Deleted rows offer View and Restore. View never exposes
  Restore; Restore remains a row action.
- Non-editable live tickets (followed, done, closed) open Edit with disabled field controls;
  status moves and Delete remain available according to server flags.
- Status and Delete actions share the existing in-flight guard; controls and row action buttons are
  disabled while an action runs.
- Selected tabs use `#eaf2ff` background, `#1f6feb` border and `#0a3069` text.

## Further Notes

- This record refines the UI decisions in `.scratch/20261215-1756-ticket-comments/spec.md`, which
  stays as shipped history; its comment API and storage decisions continue to apply.
- Comment `time` is an `atom.Time` serialized as epoch-millisecond int64 like ticket
  `createdAt`/`updatedAt` (not a JSON string); `doc/api.md` reflects this.

## Acceptance Criteria

- [x] View shows Status, Title, Home and Description in disabled inputs/textarea matching Edit, with non-empty remarks, Updated At, comments panel and Close only.
- [x] Row actions: every live row shows View and Edit; deleted rows show View and Restore; Restore is absent from View.
- [x] Edit opens for every live ticket, shows Status select and Delete per server flags, disables fields for non-editable tickets, and preserves diff/review/Save/unsaved-edit behavior for editable tickets.
- [x] Selected tab has a distinct blue highlight; status and Delete actions have confirmation, error handling and an in-flight guard.
- [x] Repository checks pass; frontend logic tests cover row action availability.
