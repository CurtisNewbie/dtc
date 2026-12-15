# Dark mode

**Status:** done

## Problem Statement

The dtc ticket box UI has only a light theme. Its hardcoded light surfaces and text colors are hard to
read in low light, and there is no way for the user to switch the interface to a dark appearance.

## Solution

Add a manual Light/Dark toggle to the dtc frontend. The app keeps its current light appearance by
default and remembers the chosen theme in the browser. Switching to dark restyles the entire UI —
ticket list, tabs, filters, dialogs, comments, badges, errors, disabled fields and diff view — with a
neutral dark palette and the existing blue accent. No server, API or database behavior changes.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want the app to open in the existing light theme by default, so current behavior
   does not change until I choose otherwise.
2. As a dtc user, I want a visible Dark Mode button at the top-right of the main header, so I can
   find and switch the theme quickly.
3. As a dtc user, I want the button label to name the action (`Dark Mode` while light, `Light Mode`
   while dark), so I know what clicking it will do.
4. As a dtc user, I want one click to switch the whole interface to dark mode, so I can use it
   comfortably in low light.
5. As a dtc user, I want one click to switch back to light mode, so the original appearance returns.
6. As a dtc user, I want my chosen theme remembered across page reloads in this browser, so I do
   not have to switch again each visit.
7. As a dtc user, I want dark mode to cover the ticket list, tabs, filters, status menu and pager, so
   no bright sections remain.
8. As a dtc user, I want dark mode to cover all dialogs — create, edit, view, comments panel,
   confirmation and new-ticket picker — so reading and editing remain comfortable.
9. As a dtc user, I want badges, status colors, error text, disabled fields and the edit diff view to
   remain readable in dark mode, so no information is lost.
10. As a dtc user, I want a neutral dark palette that keeps the existing blue accent, so dark mode
    feels like the same product.
11. As a dtc user, I want a reload in dark mode to render dark immediately, so I do not see a bright
    flash on load.
12. As a dtc user, I want a missing, invalid or unavailable browser preference to fall back to light
    without breaking the page, so the app stays usable.
13. As a dtc user, I want changing the theme to affect only my browser view and never modify Tickets
    or Comments, so my data stays unchanged.
14. As a developer, I want the pure theme logic covered by the existing frontend logic test seam, so
    defaulting, toggling and button labels do not regress.
15. As a developer, I want the feature kept entirely in the embedded frontend, so no API, config,
    database or migration changes are needed.

## Implementation Decisions

- Theme is a two-state browser preference: `light` or `dark`. The default is `light`; no operating
  system preference detection and no automatic switching.
- A native text button sits at the top-right of a header row above the tabs, aligned inside the main
  column. Its label is `Dark Mode` while the current theme is light and `Light Mode` while dark;
  clicking it toggles the theme immediately without reload.
- The light palette preserves the current appearance. The dark palette uses neutral dark surfaces and
  light text, keeps the existing blue accent (`#1f6feb`), and adapts badges, errors, disabled states,
  selected tabs and diff highlighting for readable contrast.
- Theme colors are owned by shared theme tokens rather than duplicated per component, so every
  surface switches together and remains consistent.
- The chosen theme is stored in browser `localStorage` under key `dtc.theme`. On page load the stored
  value is resolved and applied before first paint, so a saved dark theme does not flash light.
- Missing or unrecognized stored values resolve to `light`. If browser storage is unavailable or
  fails, the page still loads in light and the toggle still works for the current page view.
- Theme orchestration is frontend-owned: on load, resolve the stored theme, apply the document theme
  and button label before paint; on toggle, compute the opposite theme, update the document theme
  and button label, then persist to local storage. There is no lock, cache, server call or ordering
  dependency beyond that sequence.
- No HTTP API, server config, data model, generated API documentation or database schema changes.

## Contracts

### Data

| Storage key | Type | Domain | Default | Cardinality | Uniqueness / write rule |
|---|---|---|---|---|---|
| `dtc.theme` | string | `light`, `dark` | `light` | One value per browser origin/profile | Last write wins; missing, invalid or unreadable value behaves as `light` |

No ticket or comment fields change; theme never reaches the server.

### Interfaces

No API or message contract changes. The frontend exposes the theme preference through the toggle
button:

| Control | Current state | Label | Effect |
|---|---|---|---|
| Theme toggle | `light` | `Dark Mode` | Switch to `dark`, update UI, persist `dark` |
| Theme toggle | `dark` | `Light Mode` | Switch to `light`, update UI, persist `light` |

There are no new failure codes. Browser storage failure degrades to in-memory toggling.

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| `dtc.theme` | string | `light`, `dark` | `light` | Frontend theme logic | Active theme on page load and across reloads in the same browser |

No server configuration knobs are added.

## Invariants

- The light theme keeps the existing dtc appearance; adding dark mode changes no light-theme layout
  or behavior.
- Every UI surface and dialog remains readable in both themes, including status badges, errors,
  disabled fields, comments and diff lines.
- The toggle label always names the action for the current theme and updates immediately after each
  toggle and on load.
- Ticket and Comment data and all HTTP API responses are unaffected by the theme preference.
- Theme preference is per-browser and never syncs across browsers, devices or users.
- A missing, corrupt or unavailable stored preference never blocks the app from rendering or
  toggling.

## States and failure

State set: `light`, `dark`. The only legal transition is toggling between the two; there is no
terminal state. Initial state resolves from stored value: `dark` selects dark, anything else selects
light. Persistence failure leaves the current page usable in the toggled state; reload falls back to
light if the write did not stick. No retry, partial success or server failure path exists.

## Boundaries

The browser's local storage is the only external boundary. The frontend is the sole writer and
reader of `dtc.theme`; it writes on toggle and reads on load. There is no server, cache, message bus
or cross-tab synchronization. Ordering guarantees are limited to applying the loaded theme before
first paint and updating the UI before persisting on toggle. If storage is unavailable, the UI keeps
working in memory and defaults to light on the next load.

## Testing Decisions

- Test external behavior through the existing pure frontend logic seam, not private implementation
  details: resolving a stored value to `light`/`dark` with missing and invalid fallback to `light`,
  toggling in both directions, and the action label for each current theme.
- Prior art: the repo's pure frontend logic tests run with `node:test`; add cases there without
  changing the test runner.
- Verify the actual rendering and persistence in an isolated browser run: light/dark appearance
  across all screens and dialogs, reload persistence, default behavior, and readable badges, errors,
  disabled fields and diff view.
- Repository checks must pass, including build, Go tests, API doc drift, embedded script syntax and
  frontend logic tests.

## Required Skills

None beyond repo `AGENTS.md` (`miso` is required for every dtc task).

## Acceptance Criteria

- [x] A text toggle button appears at the top-right of the main header row above the tabs and shows `Dark Mode` in light mode and `Light Mode` in dark mode.
- [x] Missing preference defaults to the existing light theme; toggling switches the entire UI immediately between light and dark.
- [x] Dark mode uses neutral dark surfaces with the existing blue accent and keeps all text, badges, errors, disabled fields, comments, selected tabs and diff lines readable.
- [x] Every dialog and panel uses the active theme, with no light-only areas in dark mode.
- [x] Theme choice persists across reloads in the same browser via `dtc.theme`; invalid or unavailable storage falls back without breaking the UI.
- [x] A saved dark theme renders dark before first paint without a light flash.
- [x] Pure frontend logic tests cover stored-value resolution, toggling and action labels, and all repository checks pass.
- [x] Isolated browser verification covers the main screen, all dialogs, theme persistence and light-theme regression.

## Out of Scope

- Automatic operating-system theme following or a System/Light/Dark three-state mode.
- Server-side or config-file theme settings and cross-browser/device synchronization.
- Custom user palettes, high-contrast mode or warm themes.
- Accessing the theme toggle while a modal dialog is open.
- API, server, database, schema or generated API documentation changes.

## Further Notes

- This is a new ticketless spec with no tickets; it extends the shipped View/Edit UI without
  changing any shipped spec.
- Use the repo's isolated UI verification recipe when checking the embedded frontend against test
  data.
