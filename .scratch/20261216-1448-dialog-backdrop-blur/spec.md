**Status:** done

## Problem Statement

When a modal dialog is open in the Ticket box, the Ticket list and other page content behind it remain sharp and visually compete with the dialog. This makes the dialog hard to read, especially the small "Unsaved edit" chip beside it.

## Solution

Blur and dim the page behind every modal dialog so the dialog and its contents are clearly separated from the list underneath.

## Repos

- dtc — base `main`

## User Stories

1. As a Ticket box user, I want the page behind an open modal dialog blurred and dimmed, so that the dialog is easy to see and read.
2. As a Ticket box user, I want the "Unsaved edit" chip to stay readable when a dialog is open, so that I can tell work is saved locally and act on it.
3. As a Ticket box user, I want the backdrop treatment to apply to every modal dialog, so that the UI feels consistent whichever dialog I open.
4. As a Ticket box user using either light or dark theme, I want the backdrop to work in both themes, so that the dialog remains readable regardless of my theme.

## Implementation Decisions

- The treatment applies to the native dialog backdrop of every modal dialog opened with `showModal()`, covering edit, create, view, confirm, New Ticket picker, and Home Option dialogs.
- The backdrop uses a medium blur of 8px together with a semi-transparent dark scrim.
- Dialog content, including the "Unsaved edit" chip, stays crisp above the backdrop and is not itself blurred.
- The rule is shared for all dialogs rather than copied per dialog.

## Testing Decisions

- This is a CSS-only presentation change. No new automated test seam is introduced, because no existing seam observes rendered backdrop styles and a source-text assertion would only test implementation detail.
- Existing checks in `scripts/check.sh` still run (build, Go tests, embedded script syntax, status tone contrast, frontend logic tests).
- Visual verification happens in a browser: open each modal dialog type and confirm the backdrop is blurred and dimmed, the dialog and "Unsaved edit" chip stay crisp, in both light and dark themes.

## Required Skills

None

## Acceptance Criteria

- [x] Every modal dialog opened with `showModal()` renders with an 8px blur and a semi-transparent dark scrim behind it.
- [x] Dialog content and the "Unsaved edit" chip remain sharp and readable above the backdrop.
- [x] The backdrop works in both light and dark themes.
- [x] `scripts/check.sh` passes.
- [x] Browser verification confirms the treatment across all modal dialog types.

## Out of Scope

- Changing dialog layout, sizing, copy, or behavior.
- Changing the "Unsaved edit" chip's behavior or placement.
- Adding animations or transitions to the backdrop.
- Styling non-modal content.

## Further Notes

This is a change to shipped dialog presentation, recorded under its own directory; shipped specs remain untouched.
