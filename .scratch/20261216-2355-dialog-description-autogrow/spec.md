# Dialog Description Auto-Grow and Ctrl+J Newline

**Status:** done

## Problem Statement

In the ticket dialogs, the description textarea has a fixed height and scrolls internally when the description is long. Its scrollbar sits close to the dialog body's scrollbar, so the two scrollbars nearly collide and scrolling the whole dialog is awkward. The user wants long descriptions to expand the textarea vertically so only the dialog body scrolls, and also wants `Ctrl+J` to insert a new line.

## Solution

Description textareas in the Create, View and Edit dialogs grow vertically to fit their full content while keeping the existing 16rem minimum height. The textarea itself no longer scrolls; the dialog body scrolls instead. No extra dialog horizontal padding is added.

`Ctrl+J` inserts a newline in every editable textarea in the app, including the dialog remark field. Only `Ctrl+J` triggers this, not `Cmd+J`; the browser default is prevented.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box user viewing a long description, I want the description textarea to show the whole description, so that I only scroll the dialog body and not a nested textarea scrollbar.
2. As a ticket box user creating a ticket with a long description, I want the description textarea to grow as I type or paste, so that the full text stays visible while I work.
3. As a ticket box user editing a ticket with a long description, I want the description textarea to grow to fit the existing content when the dialog opens, so that no part of the description is hidden behind an inner scrollbar.
4. As a ticket box user with a short description, I want the description textarea to keep its current minimum height, so that the dialog does not shrink into a different layout.
5. As a ticket box user typing in an editable textarea, I want `Ctrl+J` to insert a newline at the caret, so that I can enter line breaks with that shortcut.
6. As a ticket box user with a selection in an editable textarea, I want `Ctrl+J` to replace the selection with a newline, so that the shortcut behaves like normal text entry.
7. As a ticket box user pressing `Ctrl+J` in a description textarea, I want the textarea to grow and the unsaved-edit tracking to notice the change, so that the newline integrates with existing behavior.
8. As a macOS user, I want `Cmd+J` to keep its normal browser behavior, so that only the requested `Ctrl+J` shortcut is captured.
9. As a ticket box user, I want `Ctrl+J` in a disabled or read-only textarea to have no effect, so that read-only content cannot be changed.

## Implementation Decisions

- Description textareas in the Create, View and Edit dialogs auto-grow to fit their content, computed from the textarea's content height, with the existing 16rem minimum height preserved. The confirm remark textarea stays fixed-height.
- Description textareas no longer show a manual resize handle; auto-grow owns their height.
- Auto-grow recalculates when content is set on dialog open/populate (including drafts and restored edits), on user input, paste, drop and image-placeholder insertion, and when the viewport width changes while the dialog is open.
- Dialog horizontal padding stays unchanged; the auto-growing textarea removes the nested scrollbar problem without padding changes.
- `Ctrl+J` handling applies to all editable textareas in the app: Create description, Edit description and the confirm remark field. It inserts a newline at the caret or replaces the current selection, leaves the caret after the inserted newline, and fires an input event so existing input listeners (unsaved-edit tracking, auto-grow) run. The key event's default is prevented.
- The shortcut matches only `Ctrl+J` (Control key, `j`/`J`, without Meta/Alt/Shift modifiers). Disabled and read-only textareas are left untouched.
- Pure text/selection logic (newline insertion at a selection and shortcut matching) lives in the frontend logic module; DOM event wiring and layout measurement stay in the page script. The page script owns orchestration: it measures the textarea height after content or size changes, applies the shortcut on keydown, updates the value and selection, and dispatches the input event; the pure module makes no DOM calls and holds no state.

## Contracts

### Data

N/A — no stored data or payload changes.

### Interfaces

N/A — no API or message changes.

### Config

N/A — no configuration changes.

## Invariants

- Description textareas in Create, View and Edit never scroll internally when their content is longer than the minimum height; only the dialog body scrolls.
- Short descriptions keep at least the existing 16rem textarea height.
- A textarea's computed text value and caret are consistent with the pure newline insertion result after `Ctrl+J`.
- `Cmd+J`, `Alt+J` and `Shift+Ctrl+J` do not insert a newline through this shortcut.

## States and failure

N/A — no state machine or failure paths beyond ignoring disabled/read-only textareas.

## Boundaries

N/A — no external systems.

## Testing Decisions

- Tests exercise behavior through public seams; they do not assert private DOM helpers or CSS implementation details.
- Pure logic seam: exported functions in the frontend logic module are tested by the existing Node test suite. Tests cover newline insertion at a caret, replacing a selection, insertion into empty text and end-of-text, and matching only `Ctrl+J` (rejecting Meta/Alt/Shift and other keys). This catches selection/caret and modifier-matching bugs; it misses DOM event wiring and layout measurement.
- DOM/layout verification: browser check against isolated local data with seeded tickets containing short and long multi-line descriptions. Verify Create/View/Edit descriptions auto-grow with no inner scrollbar, the dialog body scrolls, the 16rem minimum holds for short text, auto-grow updates on input, paste, image placeholder insertion and viewport resize, and `Ctrl+J` inserts newlines in Create/Edit descriptions and confirm remark while `Cmd+J` does not. Browser opening is confirmed with the user before launching.
- Prior art: `scripts/frontend-test.js` using `node:test` against pure helpers from `ticket-logic.js`.

## Required Skills

- `miso` — required by the repo `AGENTS.md` at the start of any task.
- `tdd` — implementation runs test-first at the seams above.

## Acceptance Criteria

- [x] Create, View and Edit description textareas expand to fit their full content with no inner vertical scrollbar; only the dialog body scrolls.
- [x] Auto-grow updates when the dialog opens with existing content or a draft, when the user types, pastes, drops files, inserts image placeholders, and when the viewport width changes while the dialog is open.
- [x] Short descriptions keep the existing 16rem minimum textarea height.
- [x] `Ctrl+J` inserts a newline at the caret or replaces the selection in Create description, Edit description and confirm remark, moves the caret after the newline, triggers input listeners and auto-grow, and prevents the browser default.
- [x] `Cmd+J`, `Alt+J` and `Shift+Ctrl+J` do not insert a newline through this shortcut; disabled and read-only textareas are unchanged.
- [x] Dialog horizontal padding is unchanged.
- [x] `./scripts/check.sh` passes and the browser check confirms the behavior.

## Out of Scope

- Changing dialog left/right padding.
- Auto-growing the confirm remark textarea.
- `Cmd+J` support.
- Changing Enter key behavior in textareas.
- Backend, API, storage or desktop app changes.

## Further Notes

- Originating ticket: `201M9ZRRHRAC0WEN1CJ1J2Z85HA` ("dtc add dialog padding"). The original ticket mentioned padding as one option; the grill settled on auto-grow only.
