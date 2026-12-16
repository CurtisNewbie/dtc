**Status:** done

## Problem Statement

The ticket box dialogs can only be closed with the Close button or the Escape key. When the user
clicks the dimmed space outside a dialog, nothing happens, so the user must move the pointer to a
small button every time they want to dismiss a dialog.

## Solution

Clicking the backdrop outside a dialog closes that dialog, matching the existing Close button and
Escape behaviour. The closing gesture counts only when the pointer press starts and ends on the
backdrop, so selecting text inside the dialog and releasing outside does not dismiss it. The
confirmation dialog is excluded and keeps requiring an explicit choice.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box user, I want a dialog to close when I click the backdrop outside it, so that I do not have to find and click the Close button.
2. As a ticket box user, I want the backdrop click to close the Create, View and Edit dialogs, so that the main ticket workflows dismiss consistently.
3. As a ticket box user, I want the Home Option dialog and the Unsaved edits picker to close on a backdrop click, so that every non-confirmation dialog behaves the same way.
4. As a ticket box user, I want the confirmation dialog to ignore backdrop clicks, so that a pending state-changing action is not accidentally dismissed before I choose.
5. As a ticket box user, I want a drag that starts inside a dialog and releases on the backdrop not to close the dialog, so that selecting text is safe.
6. As a ticket box user, I want a backdrop click to take the same close path as the Close button, so that cleanup, draft flushing and cancellation behave identically.
7. As a ticket box user with an unsaved edit, I want a backdrop click to preserve my unsaved edit as a draft, so that dismissing the dialog does not lose work.
8. As a ticket box user while the Home Option save is pending, I want a backdrop click not to close the dialog, so that an in-flight save keeps its dialog open.
9. As a ticket box user, I want the confirmation dialog's Escape and button behaviour to stay unchanged, so that existing keyboard and explicit-choice behaviour is preserved.
10. As a ticket box user, I want backdrop clicking to work in both light and dark themes, so that the gesture is independent of theme styling.

## Implementation Decisions

- Every native modal dialog except the confirmation dialog gains backdrop-click dismissal: Create, View, Edit, Home Option and Unsaved edits picker.
- A backdrop click is recognised only when both the pointer press and the pointer release target the dialog element itself (the backdrop area outside the dialog card), not a descendant. Press-inside/release-outside and press-outside/release-inside do not close.
- Dismissal invokes the same close path as each dialog's existing Close button or Escape handling. Existing `close` and `cancel` listeners keep their behaviour, including flushing unsaved edits as drafts and running view/edit cleanup.
- The confirmation dialog does not close on a backdrop click; it resolves only through its explicit buttons or Escape as today.
- The Home Option dialog keeps its existing pending guard: while a Home Option save is pending, a backdrop click does not close it, matching its Escape guard.
- The click-eligibility decision is a pure function in the shared frontend logic module, taking the press target, release target and dialog element and returning whether the gesture dismisses the dialog, so it can be unit-tested without a browser.
- Dialog elements keep their native `<dialog>` backdrop; no separate overlay element is introduced.

### Contracts

#### Data

N/A — no data changes.

#### Interfaces

N/A — no API or message contract changes.

#### Config

N/A — no configuration keys change.

### Invariants

- Every dialog except the confirmation dialog closes on a valid backdrop click, using its normal close path.
- A backdrop click never closes the dialog when the press or release target is inside the dialog card.
- The confirmation dialog never closes on a backdrop click.
- An in-flight Home Option save blocks backdrop dismissal, as it blocks Escape.

### States and failure

Dialogs stay in their existing native open/closed states. A backdrop gesture either triggers the existing close transition or does nothing; no new state or failure mode is added.

### Boundaries

N/A — no external system or cross-repo boundary is touched.

## Testing Decisions

- Test the pure backdrop-gesture predicate, not the DOM event wiring: target matching and press/release cases (both on backdrop, press inside/release outside, press outside/release inside, release on a descendant or card, null targets).
- The pure helper lives in the existing shared frontend logic module and is covered by the existing Node test suite used by the repo check script.
- Prior art: existing pure helper tests in the frontend Node test suite.
- Frontend checks also parse the embedded inline script and run the repo check script.

## Required Skills

- `miso` — per repo `AGENTS.md`.

## Acceptance Criteria

- [x] Clicking the backdrop of the Create, View, Edit, Home Option and Unsaved edits picker dialogs closes the dialog.
- [x] A gesture that presses inside the dialog and releases on the backdrop, or presses on the backdrop and releases inside the dialog, does not close it.
- [x] The confirmation dialog does not close on a backdrop click.
- [x] Backdrop dismissal follows each dialog's existing close path, including unsaved-edit draft flushing and view/edit cleanup.
- [x] The Home Option dialog stays open while a save is pending.
- [x] The backdrop-gesture predicate is covered by the existing Node frontend test suite.
- [x] The repo check script passes.

## Out of Scope

- Changing the confirmation dialog's dismissal behaviour.
- Adding new keyboard shortcuts or changing Escape handling.
- Restyling the dialog backdrop.
- Non-dialog popovers, menus or autocomplete lists.

## Further Notes

- The change is a change to shipped dialog behaviour covered by an earlier shipped spec; it gets its own record directory and leaves the shipped spec untouched.
