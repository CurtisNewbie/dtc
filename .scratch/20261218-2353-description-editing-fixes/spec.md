# View Description Fits Text and Ctrl+J After Image Insert

**Status:** done

## Problem Statement

Two follow-up problems remain in the ticket dialogs' description editing:

1. In the View Ticket dialog, the description textarea grows taller than the text needs. A short
   description still occupies the height reserved by its multiline rows and the 16rem minimum
   height, so the dialog has much more empty description space than the content requires. The user
   wants the View description area to fit the text it actually holds.
2. In the New Ticket and Edit Ticket dialogs, pasting an image prevents `Ctrl+J` from inserting a
   newline until the user presses space first. While the image uploads, the description textarea is
   disabled and loses focus; when the upload finishes and the Image Placeholder is inserted, focus
   is not restored to the description. The same happens when adding an image through the file picker
   or by dropping an image on the description. The user wants `Ctrl+J` to work immediately after
   adding an image by any of these paths.

## Solution

The View Ticket dialog's description textarea is sized to its text: it starts at one line when
empty or one line long, grows line by line as the text wraps, and long descriptions are read by
scrolling the dialog body. It has no 16rem minimum. This applies to the View dialog only; the New
Ticket and Edit Ticket descriptions keep their current auto-grow behavior and 16rem minimum.

After an image upload inserts its Image Placeholder in the New Ticket or Edit Ticket description —
through paste, drop, or the file picker — the description regains focus and its caret sits after the
inserted placeholder, so `Ctrl+J` works immediately without pressing space. The active element is
captured when the image is enqueued, together with the insertion point. After a successful upload,
focus is restored when the current focus is the document body, the dialog, the description textarea,
or unchanged from the active element captured at image-enqueue time (for example the Add Images
button after a file picker, or a field that held focus when an image was dropped on the
description). If the user moved focus to another control during the upload, that control keeps
focus.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user viewing a Ticket with a one-line description, I want the description area to take about one line of height, so that the View dialog does not show a large empty box.
2. As a ticketbox user viewing a Ticket with an empty description, I want the View description area to remain one line high, so that the dialog does not collapse or leave excessive empty space.
3. As a ticketbox user viewing a Ticket with a multi-line or wrapping description, I want the description area to grow to fit the full text, so that the whole description is readable without an inner textarea scrollbar.
4. As a ticketbox user viewing a Ticket with a very long description, I want the dialog body to scroll while the description shows its full text, so that the description is not clipped or given a second scrollbar.
5. As a ticketbox user creating or editing a Ticket with a short description, I want the description area to keep its existing 16rem minimum height, so that the New Ticket and Edit Ticket dialogs keep their current layout.
6. As a ticketbox user resizing the window while the View dialog is open, I want the View description height to recalculate for the new wrapping, so that lines gained or lost to wrapping are reflected immediately.
7. As a ticketbox user opening the View dialog for a Ticket that has comments loaded later, I want the description height to stay fitted to its text, so that loading comments does not leave the box too tall or too short.
8. As a ticketbox user pasting an image into a New Ticket description, I want `Ctrl+J` to insert a newline immediately after the Image Placeholder appears, so that I can continue typing without pressing space first.
9. As a ticketbox user pasting an image into an existing Ticket's Edit description, I want `Ctrl+J` to insert a newline immediately after the Image Placeholder appears, so that editing behavior matches creating.
10. As a ticketbox user adding an image through the file picker or drag-and-drop, I want the
    description to regain focus and the caret to sit after the inserted placeholder, even if the Add
    Images button or another field held focus when I added the image, so that all image insertion
    paths return the user to typing.
11. As a ticketbox user who moves focus to another field while an image is uploading, I want that
    field to keep focus, so that the completed upload does not steal my place.
12. As a ticketbox user with a selection in the description when adding an image, I want the placeholder inserted as before with the caret after it, so that existing Image Placeholder behavior is unchanged.
13. As a ticketbox user with a Ticket in a read-only Edit state, I want image insertion and focus behavior to remain unavailable, so that read-only content cannot be changed.
14. As a ticketbox user, I want the View dialog's description to remain read-only and uneditable, so that viewing a Ticket never changes it.
15. As a ticketbox user, I want `Cmd+J` and modified Ctrl+J combinations to keep their existing behavior, so that only the documented shortcut changes.

## Implementation Decisions

- The View Ticket description textarea fits its content height with a one-line minimum and no 16rem minimum. Height measurement must not inherit the textarea's default multiline rows as a floor; the fitted height must reflect the wrapped text height. Empty and one-line content render at one line height.
- View description auto-grow continues to run when the dialog opens, when content is populated, when viewport width changes while the dialog is open, and when the dialog content (including comments) is rendered. Only the View dialog changes; Create and Edit keep their existing 16rem minimum and auto-grow rules.
- The View description keeps `resize: none`, no inner vertical scrollbar, and lets the dialog body scroll.
- While an image upload is pending, the existing behavior that disables the description textarea and image actions stays. When the upload completes and the placeholder is inserted, the description is re-enabled as today and then regains focus and selection at the end of the inserted placeholder batch.
- Focus restoration after image insertion applies to all image insertion paths in the New Ticket and
  Edit Ticket dialogs: paste, drop, and file picker. It runs after the placeholder insertion sets the
  textarea value and selection range.
- The active element is captured with the insertion point when an image is enqueued, not when its
  upload completes.
- Focus restoration is guarded: it happens when the current active element is the document body, the
  dialog, the description textarea, or unchanged from the active element captured at image-enqueue
  time. If current focus is a different control than the enqueue-time element (for example the user
  moved to Title, Home, a button, or another input during the upload), that control keeps focus. This
  restores focus after a file picker opened from the Add Images button and after a drop that leaves
  focus on another field, while leaving alone a control the user moved focus to during the upload.
- The caret after insertion stays at the end of the inserted placeholder batch, matching existing Image Placeholder insertion semantics, and `Ctrl+J` continues to insert a newline at that caret.
- The focus-guard decision lives as pure logic in the frontend logic module, taking the current
  active element, the description textarea, and the enqueue-time active element, so it can be tested
  without DOM measurement; DOM focus capture, focusing, selection and height measurement stay in the
  page script. The page invokes focus restoration through the image flow hook rather than attaching
  methods to the returned flow object.
- No stored data, API payload, configuration, or Status behavior changes.

## Contracts

### Data

N/A — no stored data or payload changes.

### Interfaces

N/A — no API or message changes.

### Config

N/A — no configuration changes.

## Invariants

- The View description textarea's height fits its wrapped text, with a one-line minimum and no 16rem floor; it never shows an inner vertical scrollbar.
- The New Ticket and Edit Ticket description textareas keep their 16rem minimum height and existing auto-grow behavior.
- The View description remains read-only.
- After every image insertion path completes successfully, focus is restored to the description with
  the caret after the inserted placeholder and `Ctrl+J` inserts a newline immediately, when the
  current focus is the body, the dialog, the description, or unchanged from the enqueue-time active
  element.
- Focus restoration never steals focus from a control the user moved to during the upload (current
  focus differs from enqueue-time focus and is another control).
- Existing `Ctrl+J` modifier matching (`Ctrl+J` only, not `Cmd+J`, Alt, or Shift) is unchanged.
- The ticketbox backend, database schema, HTTP API, and desktop app lifecycle are unchanged.

## States and failure

- An image upload in flight keeps the description and image controls disabled as today; an upload
  failure keeps existing error handling and does not move focus.
- During the pending upload, focus may stay on the enqueue-time active element or move to another
  control (for example after the textarea is disabled or the user clicks another field); the guard
  compares current active element with the enqueue-time active element to decide whether focus
  returns to the description on completion.
- Closing or resetting a dialog during an upload keeps existing generation-based cancellation behavior and inserts no placeholder and moves no focus.

## Boundaries

N/A — no external systems.

## Testing Decisions

- Tests verify observable behavior through public seams, never private DOM helpers or CSS implementation details.
- Proposed seams:
  1. Frontend pure logic seam (existing Node test suite over the exported frontend logic module):
     test the focus-restoration guard — returns true when current focus is the body, dialog, or
     description textarea, or unchanged from the enqueue-time active element (including the Add
     Images button and a field focused when an image was dropped on the description), and false when
     current focus is another control that differs from the enqueue-time element. Also cover any
     pure height/insertion decision extracted for this change. Catches guard drift; misses real DOM
     focus and layout.
  2. Embedded markup and static checks (existing frontend test suite): verify the View description
     no longer carries the fixed multiline-row floor or 16rem rule that caused excess height,
     Create/Edit retain their minimum-height rule and auto-grow wiring, View auto-grow runs on open,
     comment/content rendering and viewport resize, and the page captures enqueue-time focus and
     restores description focus after a successful upload. Catches markup/CSS/wiring regressions;
     misses measured layout and real focus.
  3. Browser check against isolated local data with seeded tickets containing empty, one-line, wrapped multi-line, and very long descriptions, plus pasted, dropped and file-picker images: verify View description height fits text with one-line minimum and 16rem absent in View only, dialog body scrolls for long text, pasting, dropping or picking an image restores description focus/caret and `Ctrl+J` inserts a newline immediately, and moving focus to another field during upload keeps that field focused. Browser opening is confirmed with the user before launching.
- Prior art: existing Node tests over pure frontend logic and static embedded-markup checks; existing browser verification workflow for dialog behavior.

## Required Skills

- `miso` — required by the repo `AGENTS.md` at the start of any task.
- `tdd` — implementation runs test-first at the seams above.
- `code-review` — review after implementation.
- `frontend-ui`, `frontend-verification`, `frontend-code-review` — frontend dialog behavior and review.

## Acceptance Criteria

- [x] In the View Ticket dialog, an empty or one-line description renders at one-line height with no 16rem minimum.
- [x] In the View Ticket dialog, wrapped and multi-line descriptions grow to fit their full text with no inner vertical scrollbar while the dialog body scrolls for long content.
- [x] The View description height recalculates on dialog open, comment/content rendering, and viewport width change.
- [x] New Ticket and Edit Ticket descriptions keep their existing 16rem minimum and auto-grow behavior.
- [x] The View description remains read-only.
- [x] After pasting an image into the New Ticket or Edit Ticket description, the description is focused with the caret after the inserted placeholder and `Ctrl+J` inserts a newline immediately without pressing space.
- [x] After adding an image by file picker or drag-and-drop, the description regains focus with the caret after the inserted placeholder and `Ctrl+J` works immediately, including when the Add Images button or another field held focus at enqueue time.
- [x] If the user moves focus to another interactive control while an image upload is pending (a control different from the one focused at enqueue time), that control keeps focus when the upload finishes.
- [x] Existing image placeholder insertion, selection replacement, removal/renumbering, and `Ctrl+J` modifier rules are unchanged.
- [x] Frontend tests cover the focus-restoration guard including enqueue-time focus and the page wiring that restores focus after a successful upload; `./scripts/check.sh` passes and the browser check confirms the behavior.

## Out of Scope

- Changing the Create or Edit description minimum height or auto-grow behavior.
- Changing image upload disable/enable rules while an upload is pending.
- Changing Image Placeholder format, insertion order, or removal behavior.
- Backend, API, storage, desktop app, or Status lifecycle changes.
- Any `Cmd+J`, Alt+J, or Shift+Ctrl+J behavior.

## Further Notes

- Originating tickets: `201MA3ZSBRGEV0D8E8JA1AX7ECD` ("view dialog description too much") and `201MA3V845FAXC86P7NTKHTZWHF` ("unable to do ctrl+j after pasting image").
- Prior shipped behavior lives in the dialog description auto-grow and Ctrl+J spec and the Ticket Images / Image Placeholders specs; this change keeps their other decisions intact.
