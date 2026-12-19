**Status:** done

## Problem Statement

The Ticket table and Home Options table show 15 rows per page. The user wants 10 rows per page.

When a dialog is open in the desktop app, scrolling with the wheel or trackpad can still move the
page behind the dialog, so the background table scrolls instead of only the dialog's body.

Pressing keys such as Escape in the desktop app can produce a macOS alert beep, as if an unknown key
was pressed. The page does not capture these key events, and with no dialog open Escape does nothing
useful.

## Solution

Change the default list page size for both the Ticket table and the Home Options table from 15 to
10.

While any dialog is open, lock scrolling of the background page. The dialog body keeps its own
scrolling. When the last dialog closes, restore the page to the scroll position it had before the
first dialog opened.

Capture Escape key events in the page so macOS no longer beeps. Escape closes the topmost open
dialog when closing it is allowed, and is silently consumed when no dialog can be closed. Escape
consumers that already exist for menus and autocomplete keep priority over dialog closing.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Ticket table to show 10 tickets per page, so that the list is
   scannable without endless scrolling.
2. As a ticketbox user, I want the Home Options table to show 10 Home Options per page, so that both
   tables share the same row density.
3. As a ticketbox user, I want table paging to keep working with the new page size, so that
   Previous/Next and the page summary reflect 10 rows per request.
4. As a ticketbox user, I want the page behind an open dialog not to scroll when I use the wheel or
   trackpad, so that the background table stays where I left it.
5. As a ticketbox user, I want the dialog body to scroll independently while the page behind it is
   locked, so that I can read long ticket descriptions, comments, and diffs.
6. As a ticketbox user, I want page scrolling locked for every dialog, including Create, View, Edit,
   Home Option, Image Preview, Confirm, and New Ticket Picker, so that no dialog lets the background
   move.
7. As a ticketbox user, I want the page scroll lock to stay active while stacked dialogs are open
   and release only when the last dialog closes, so that closing an inner dialog does not unlock the
   page under a remaining dialog.
8. As a ticketbox user, I want the page restored to its previous scroll position after all dialogs
   close, so that I return to the row I was looking at.
9. As a desktop app user, I want pressing Escape to make no macOS alert beep, whether or not a
   dialog is open.
10. As a desktop app user, I want Escape to close the topmost open dialog when closing is allowed, so
    that dialogs can be dismissed from the keyboard.
11. As a desktop app user, I want Escape to leave the page unchanged when no dialog is open, while
    still suppressing the system beep.
12. As a desktop app user, I want Escape not to close a dialog whose pending operation blocks cancel
    (for example a Home Option save in progress), so that a pending request is not hidden by a
    keystroke, while the beep is still suppressed.
13. As a desktop app user, I want an open status menu, create status dropdown, or Home autocomplete
    to keep taking Escape first, so that Escape closes the menu or suggestion list without also
    closing the dialog behind it.
14. As a ticketbox user, I want normal keyboard input, text editing shortcuts, and form controls to
    keep working, so that capturing Escape does not interfere with typing or other keys.

## Implementation Decisions

- Only the frontend default list page size changes: both tables read one shared default constant set
  to 10. The backend API default page size remains 15 for requests that omit `size`; the skill's API
  documentation stays unchanged.
- Page scroll locking is shared across all dialogs rather than copied per dialog. Every time a
  dialog opens or closes, the page derives the locked state from whether any dialog is currently
  open. The lock blocks background page scrolling only; the dialog's own scrolling area is
  unaffected.
- The scroll position of the main page is captured when the lock engages and restored when the lock
  releases after the last dialog closes. A page at scroll position 0 stays at 0.
- Escape capture is done in the page's key handling, not in native AppKit code. The page consumes
  Escape in all cases with `preventDefault` so WebKit/macOS does not treat it as an unhandled key.
- Existing Escape consumers keep priority: the status menu, the create status dropdown, and the Home
  autocomplete consume Escape first and stop the dialog-closing handler from also acting. When one of
  those menus is open, Escape closes the menu only.
- When no existing consumer handled Escape, the global handler closes the topmost open dialog unless
  that dialog blocks cancel. Closing uses the same close path triggered by the dialog's native
  Escape cancel, so existing close listeners and cleanup run. With no open dialog, the handler still
  consumes Escape and changes nothing else.
- A dialog blocks cancel while its pending operation forbids dismissal, matching the existing guard
  on the Home Option dialog.
- The decision logic for which action Escape takes is a pure frontend logic helper so it can be
  tested without a DOM; the page wiring supplies the current open-dialog and blocked-cancel state.
- Desktop verification is part of the work: build the desktop app and confirm no beep occurs for
  Escape with a dialog open and with no dialog open. If the page-level `preventDefault` does not stop
  the beep in the real desktop app, add a native AppKit key guard in the desktop app as a fallback
  within this same change so the acceptance criterion is still met.
- The page scroll lock wiring lives beside the existing dialog open/close handling and must cover
  dialogs opened by `showModal` and closed by any path (button, backdrop click, Escape, form action).

## Contracts

### Data

N/A — no stored data shape changes.

Cardinality guarantees: N/A — no stored records or keys change.

### Interfaces

No public HTTP API changes. Frontend request URLs continue to pass the chosen page size explicitly;
the default list requests now emit `size=10`.

### Config

N/A — no configuration keys change.

## Invariants

- The default list page size is 10 for both the Ticket table and the Home Options table.
- Backend API default page size for omitted `size` stays 15.
- While at least one dialog is open, the main page does not scroll; the dialog body scrolls within
  its own bounds.
- When the last dialog closes, the main page is unlocked and restored to its pre-lock scroll
  position.
- Every Escape keydown is prevented from reaching the OS as an unhandled key event, so macOS does
  not beep.
- Escape closes at most the topmost open dialog; it closes none when no dialog is open, when an
  existing menu/autocomplete handler consumed it, or when the topmost dialog blocks cancel.

Orchestration: the frontend page owns the scroll-lock and Escape handling; there is no server lock,
cache, or cross-system write introduced.

## States and failure

- Dialog scroll lock states: unlocked (no open dialogs) and locked (one or more open dialogs).
  Opening a dialog while unlocked captures the page scroll position and enters locked; opening a
  stacked dialog leaves it locked; closing a dialog while others remain open leaves it locked;
  closing the last dialog leaves locked and restores the captured scroll position.
- Escape action states: ignored for non-Escape keys; consumed by an existing menu/autocomplete
  handler; consumed without dialog close when no dialog is open or the topmost dialog blocks cancel;
  consumed with close of the topmost dialog otherwise.
- Failure handling: if a dialog open/close path bypasses the shared lock update, the lock state can
  become stale; all existing show/close paths must call the shared update. No new API failure codes.

## Boundaries

N/A — no external systems, network boundaries, or persistence changes.

## Testing Decisions

A good test checks observable behavior and pure decisions rather than implementation details. Use
the existing pure frontend logic module and the existing Node test harness, plus the existing
static markup/wiring assertions where DOM behavior is not reachable in Node.

Test seams:

1. Existing frontend logic tests (`scripts/frontend-test.js`) update the default page size test to
   expect 10 and URL builders emitting `size=10` for ticket, deleted, and Home Options lists.
2. New pure helper in the frontend logic module for Escape handling: given whether the key is
   Escape, whether an existing consumer already handled it, whether a dialog is open, and whether the
   topmost dialog blocks cancel, return the action (ignore, consume only, close dialog). Test with
   `node --test scripts/frontend-test.js` across all branches.
3. Frontend wiring tests in `scripts/frontend-test.js` (existing regex style against the embedded
   page) assert that all dialog open/close paths update the shared scroll lock, the page applies the
   locked state, the global Escape handler calls `preventDefault`, and existing Escape consumers keep
   priority.
4. Go tests stay as they are; backend default page size remains 15, so existing backend tests keep
   passing.
5. Desktop/manual verification after build: run the desktop app and check (a) Ticket and Home
   Options tables show at most 10 rows, (b) wheel/trackpad scroll over a dialog does not move the page
   behind it while the dialog body can scroll, (c) closing all dialogs restores the page position,
   and (d) pressing Escape with a dialog open and with no dialog open produces no macOS beep.

Prior art: `scripts/frontend-test.js` combines pure logic tests from the UMD logic module with regex
assertions against the embedded page.

Commands: `node --test scripts/frontend-test.js` for frontend logic/wiring; `go test ./...` for
unchanged backend contract; `./scripts/check.sh` before handover; desktop verification as above.

## Required Skills

- `miso` — per `AGENTS.md` for work in this repo.
- `tdd` — implement red → green at the test seams above.
- `code-review` — review the change before handover.
- `frontend-verification` — desktop/frontend verification step.

## Acceptance Criteria

- [x] Ticket table requests and renders 10 rows per page.
- [x] Home Options table requests and renders 10 rows per page.
- [x] Backend API default page size for omitted `size` remains 15 and its tests pass.
- [x] While any dialog is open, scrolling the wheel/trackpad outside the dialog scrolls nothing on
      the main page; the dialog body still scrolls.
- [x] Stacked dialogs keep the page locked until the last dialog closes.
- [x] Closing the last dialog restores the main page's previous scroll position.
- [x] Every dialog open/close path participates in the shared scroll lock.
- [x] Pressing Escape produces no macOS alert beep in the desktop app, both with a dialog open and
      with no dialog open.
- [x] Escape closes the topmost open dialog when allowed; closes none when no dialog is open, when
      an existing menu/autocomplete consumed it, or when the topmost dialog blocks cancel.
- [x] Existing status menu, create status dropdown, and Home autocomplete Escape behavior still
      works and does not close an enclosing dialog.
- [x] Frontend logic and wiring tests pass; `./scripts/check.sh` passes.
- [x] Spec is completed and committed at its record home; ticketbox tickets are moved to done with
      verification remarks.

## Out of Scope

- Changing backend API default page size or the ticketbox skill documentation.
- Adding a page-size selector UI; 10 is the fixed default.
- Changing dialog layout, width, or max-height rules beyond scroll locking.
- Capturing keys other than Escape for the macOS beep.
- Native AppKit key handling unless the page-level fix fails desktop verification.
- Solving an unsaved-edit prompt or other dialog behavior changes not described here.

## Further Notes

This is a ticketless-spec small change under the feature lane, covering two ticketbox tickets:
201MA6DAZP9N3ECACRTJEQGY9E0 (table page size and scroll) and 201MA69T61SG4DT72EHTKHG02N2 (no alarm
when pressing keys like Esc). Both tickets move to done after their work is verified.
