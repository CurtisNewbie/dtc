**Status:** done

## Problem Statement

In the macOS desktop app, text editing does not behave like a normal Mac app:

- Select All (`Cmd+A`) and Copy (`Cmd+C`) do nothing in text fields, including the Ticket title,
  description, Home, and other text areas.
- macOS autocorrect/autocapitalization rewrites typed input, for example a Home named `dtc`
  becomes `Dtc`.
- Read-only Ticket fields in the View Ticket dialog cannot be selected or copied.

## Solution

Give the desktop app the standard macOS Edit menu so native Select All, Copy, Cut, Paste, Undo,
and Redo shortcuts work through AppKit and WKWebView in focused text fields. Disable OS
autocorrect, autocapitalization, spellcheck, and autocomplete on the app's text inputs and
textareas, leaving the app's own Home Option suggestion list unchanged. Make the View Ticket
dialog's read-only text fields focusable and selectable for copying while keeping them
non-editable.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want `Cmd+A` to select all text in a focused field, so that I can quickly select
   a whole title, description, Home, or filter.
2. As a dtc user, I want `Cmd+C` to copy selected text, so that I can reuse Ticket content elsewhere.
3. As a dtc user, I want standard `Cmd+X`, `Cmd+V`, `Cmd+Z`, and `Shift+Cmd+Z` to work in editable
   fields, so that editing feels like a normal Mac app.
4. As a dtc user, I want to select and copy Ticket Status, Title, Home, and Description from the
   View Ticket dialog, so that I can copy existing Tickets without entering edit mode.
5. As a dtc user, I want the View Ticket fields to stay non-editable, so that viewing cannot change
   Ticket content.
6. As a dtc user, I want typing `dtc` to stay `dtc` in Home, title, description, filters, and other
   text fields, so that macOS does not unexpectedly change case or words.
7. As a dtc user, I want spellcheck and autocomplete suggestions from the operating system not to
   alter my input, so that identifiers and ticket text remain exactly as typed.
8. As a dtc user, I want the app's Home Option suggestions to keep working, so that I can still pick
   curated Home values without the OS rewriting my text.
9. As a dtc user, I want no custom app-specific menus or shortcuts added, so that the app uses
   only standard macOS editing behavior.
10. As a maintainer, I want automated checks to pin the Edit menu commands and text-field
    attributes, so that a future field or menu change does not regress copying or input handling.

## Implementation Decisions

- The desktop app installs a standard macOS main menu containing an **Edit** menu with Undo,
  Redo, a separator, Cut, Copy, Paste, and Select All.
- Each menu item uses the standard AppKit first-responder selector (`undo:`, `redo:`, `cut:`,
  `copy:`, `paste:`, `selectAll:`) with a nil target and the standard key equivalent/modifiers.
  The app adds no custom editing shortcuts or business-logic handlers.
- Menu item definitions live in plain Go data used by the desktop app to build the native menu,
  so the command list can be unit-tested without driving a GUI.
- Every editable text input and textarea disables OS text assistance with
  `autocorrect="off"`, `autocapitalize="off"`, `spellcheck="false"`, and `autocomplete="off"`.
  This covers Ticket create/edit fields, filter/search inputs, Home Option inputs, confirmation
  remark, and any other free-text field in the embedded UI.
- The existing app-owned Home Option suggestion dropdown stays in place and keeps its
  case-insensitive remote search, debounce, stale-response handling, and explicit selection
  behavior. It is not OS autocomplete and its behavior does not change.
- The View Ticket dialog's Status, Title, Home, and Description fields stay visually and
  functionally non-editable but use `readonly` instead of `disabled`, so they can receive focus,
  be selected, and be copied through the Edit menu.
- No backend, API, database, or configuration change is made.
- This change replaces the shipped desktop-app constraint forbidding menus/shortcuts with a
  standard-only Edit menu; the shipped spec remains frozen and untouched.

## Testing Decisions

- A good test asserts externally observable behavior/contract, not private implementation shape.
- **Go unit seam:** test the desktop app's standard Edit menu item definitions for exact order,
  titles, selectors, key equivalents, modifier masks, and separator. The expected list is an
  independent literal from the macOS standard Edit menu, not derived from the implementation. It
  catches a missing, mis-keyed, or wrongly wired standard command; the native menu builder wires
  every item to the first responder with a nil target.
- **Frontend static-check seam:** extend the existing Node check scripts invoked by the repo check
  script to parse the embedded UI and assert every editable text input/textarea plus the View
  Ticket read-only fields carries the required disabling attributes and that View Ticket fields are
  readonly and not disabled. It catches a new or edited field missing the contract.
- **Manual app verification:** build and run the macOS app and confirm `Cmd+A`/`Cmd+C` in edit and
  view dialogs, standard Cut/Paste/Undo/Redo behavior, typing `dtc` stays lowercase in Home and
  other fields, and the Home Option suggestion dropdown still works.
- Existing repo checks cover Go build/tests, app build, inline script syntax, status tones, and
  frontend logic tests.

## Required Skills

None — `AGENTS.md` requires `miso` for this repo; no additional skill is required beyond the
lane's `tdd` and `code-review`.

## Acceptance Criteria

- [x] The desktop app's main menu contains a standard Edit menu with Undo, Redo, Cut, Copy, Paste,
      and Select All using native first-responder selectors and standard key equivalents, and no
      app-specific custom shortcuts.
- [x] With a text field focused in the app, `Cmd+A` selects all and `Cmd+C` copies;
      `Cmd+X`, `Cmd+V`, `Cmd+Z`, and `Shift+Cmd+Z` perform standard editing actions where applicable.
- [x] View Ticket Status, Title, Home, and Description can be focused, selected, and copied, and
      remain non-editable.
- [x] All editable text inputs and textareas in the embedded UI carry
      `autocorrect="off"`, `autocapitalize="off"`, `spellcheck="false"`, and `autocomplete="off"`.
- [x] Typing `dtc` into Home, title, description, and other fields keeps lowercase `dtc` without
      OS autocorrection or autocapitalization.
- [x] The Home Option suggestion dropdown still searches and selects options, and does not alter
      typed text unless an option is explicitly selected.
- [x] Automated checks pass (`scripts/check.sh`) and manual app verification is recorded.

## Out of Scope

- Custom application menus or custom key shortcuts beyond the standard Edit menu.
- Changing Home Option search, debounce, paging, or suggestion UI.
- Rich-text editing, clipboard history, or programmatic clipboard APIs.
- Changing the ticket backend, API, database, or configuration.
- Editing the frozen shipped specs under `.scratch/`.

## Contracts

### Data

N/A — no stored data, schema, or payload changes.

### Interfaces

Standard macOS **Edit** menu contract:

| Item | AppKit selector | Key equivalent | Modifiers |
|---|---|---|---|
| Undo | `undo:` | `z` | Command |
| Redo | `redo:` | `z` | Command + Shift |
| — separator — | — | — | — |
| Cut | `cut:` | `x` | Command |
| Copy | `copy:` | `c` | Command |
| Paste | `paste:` | `v` | Command |
| Select All | `selectAll:` | `a` | Command |

All items target the first responder (nil target); the menu installs before the app event loop
runs. Embedded UI text fields contract: every editable text input/textarea and the View Ticket
read-only text fields carry `autocorrect="off"`, `autocapitalize="off"`, `spellcheck="false"`,
`autocomplete="off"`; View Ticket text fields use `readonly`, not `disabled`.

### Config

N/A — no configuration knob is added or changed.

## Invariants

- Editing commands are always handled by the focused macOS first responder and WKWebView; the app
  never reimplements clipboard or text selection in JavaScript.
- No editable text field applies OS autocorrect, autocapitalization, spellcheck, or autocomplete
  substitution.
- View Ticket text is never editable, but is always selectable and copyable.
- Home Option suggestions never rewrite input except when the user explicitly selects a suggestion.

## States and failure

N/A — no state machine or persistent failure state. With no focused editable/selectable control,
standard AppKit menu actions are no-ops.

## Boundaries

macOS AppKit owns menu dispatch and key equivalents; WKWebView owns text editing, selection, and
clipboard behavior; the app only registers standard menu commands. The embedded frontend owns
field markup attributes. The desktop app installs the menu before running its event loop; there is
no lock, cache, or cross-system write involved.

## Further Notes

The frozen desktop-app spec stated "no custom menu or shortcuts"; this spec keeps zero custom
shortcuts and adds only the standard macOS Edit menu needed for standard text editing behavior.

Manual app verification (2026-12-16): built `Dtc.app` from the integration branch and verified in
the app that standard Edit menu shortcuts, selection/copy in edit and View Ticket fields, lowercase
`dtc` input without OS autocorrection, and Home Option suggestions all work.
