**Status:** done

## Problem Statement

When a user adds Ticket Images to a Ticket in the New Ticket or Edit Ticket dialog, the images appear
as separate thumbnails and the description stays independent plain text. The user has no way to refer
to a specific image from the description, so the connection between the description and the image
order is lost.

## Solution

Use **Image Placeholders** in the form `[image1]`, `[image2]`, and so on, numbered by the Ticket
Image's 1-based order. Adding, pasting, or dropping an image inserts its placeholder into the
description at the caret, and thumbnails show the matching placeholder label in the New Ticket, Edit
Ticket, and View Ticket dialogs. Removing an image removes its placeholders and renumbers later
placeholders and labels. Existing images in Edit Ticket and View Ticket get labels based on their
current order without rewriting the existing description text.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket author, I want adding an image through the file picker to insert `[imageN]` into the
   description, so that I can refer to that image from the text.
2. As a ticket author, I want pasting an image into the description to insert `[imageN]` at the caret,
   so that the image reference lands where I am writing.
3. As a ticket author, I want dropping an image onto the description to insert `[imageN]` at the
   caret, so that drag-and-drop and the picker behave the same way.
4. As a ticket author, I want the placeholder inserted at the exact caret position or over the current
   selection, so that it does not corrupt the surrounding text.
5. As a ticket author, I want multiple images added together to insert their placeholders on the same
   line separated by one space in image order, so that their references stay compact and predictable.
6. As a ticket author, I want New Ticket thumbnails to show `[imageN]` labels matching the current
   image order, so that I can see which placeholder refers to which image.
7. As a ticket author opening an existing ticket for editing, I want existing images labelled
   `[image1]`, `[image2]`, and so on, so that I can reference them in the description.
8. As a ticket author opening an existing ticket for editing, I want its existing description text
   left untouched, so that labels do not unexpectedly rewrite what I already wrote.
9. As a ticket author editing an existing ticket, I want newly added images to receive the next
   placeholder number at the caret, so that new references match the current image order.
10. As a ticket author, I want the View Ticket dialog to show placeholder text literally in the
    description and matching `[imageN]` labels on thumbnails, so that the reference maps directly to
    the image list.
11. As a ticket author, I want removing an image to remove every occurrence of its `[imagek]`
    placeholder from the description, so that no dangling reference remains.
12. As a ticket author, I want removing an image to renumber later placeholders and thumbnail labels
    so that the list stays consecutive and matches the image order.
13. As a ticket author, I want every occurrence of a later placeholder to be renumbered, so that
    repeated references stay consistent.
14. As a ticket author, I want unsaved edit drafts to keep the description tokens and image order, so
    that restoring a draft restores the same placeholder numbers.
15. As a ticket author, I want a failed image upload to insert no placeholder, so that the
    description never references an image that was not attached.
16. As a ticket author, I want removing or renumbering placeholders to leave all other description
    text and spacing untouched, so that only the placeholder tokens change.

## Implementation Decisions

- Use the domain term **Image Placeholder**: an exact token `[imageN]` with lowercase `image` and a
  positive integer `N`, bounded by square brackets and containing no spaces.
- Numbering is derived from the current Ticket Image order, 1-based; no placeholder number is stored
  apart from the token text in the description.
- Add, paste, and drop for images share the same insertion path: after the upload succeeds and the
  image enters the staged image list, insert its placeholder into the description.
- Insertion replaces the current selection or inserts at the caret with no automatic spaces around
  existing text. If the description has no caret state, append at the end.
- When several images are added together, insert their placeholders on the same line in staged image
  order, separated by one space, and keep token order equal to image order.
- A failed or cancelled upload inserts no placeholder; the existing upload failure behaviour stays.
- Thumbnails in New Ticket, Edit Ticket, and View Ticket show the matching `[imageN]` label.
- Opening Edit Ticket or View Ticket with existing images labels them from their current order but
  does not rewrite the description.
- Removing an image numbered `k` removes every exact `[imagek]` occurrence from the description and
  renumbers every exact token for images after `k` from `[imageM]` to `[imageM-1]`. Each original
  token is mapped once from its pre-removal number, so a token is never decremented twice.
- Removing an image updates thumbnail labels for the remaining images to the same renumbered order.
- Placeholder removal and renumbering change only matching tokens; all other text and spacing remain
  unchanged.
- The View Ticket dialog shows literal placeholder text in the description; placeholders are not
  rendered as inline images and no markdown or HTML parser is introduced.
- Unsaved edit drafts continue to persist description text and image ids/order; placeholder text
  survives as part of the description, and existing images are labelled from the restored order.
- The ticket dialogs own placeholder mutation synchronously when their staged image list changes; the
  server continues to store the description and image ids independently and does not parse
  placeholders. No backend endpoint, payload, or schema changes are needed.
- Add the **Image Placeholder** term to `GLOSSARY.md`.

## Testing Decisions

- Tests verify observable frontend logic behaviour through the public pure frontend logic seam, not
  DOM internals or implementation details.
- Use the existing pure frontend logic module and its Node test seam, following the prior art in the
  frontend logic tests. Cover insertion at caret/selection, multi-image token order and spacing,
  placeholder removal, one-pass renumbering of every occurrence, and thumbnail labels.
- Existing Go tests and frontend checks stay green; no new backend seam is needed because storage
  and APIs do not change.
- Confirm the frontend UI wiring through the repository check script and browser verification of the
  New Ticket, Edit Ticket, and View Ticket dialogs.

## Acceptance Criteria

- [x] Adding, pasting, or dropping an image in New Ticket or Edit Ticket inserts `[imageN]` into the
      description at the exact caret/selection position, replacing any selection and adding no
      surrounding spaces.
- [x] Adding several images together inserts their placeholders on the same line, space-separated,
      in image order.
- [x] New Ticket, Edit Ticket, and View Ticket thumbnails show `[imageN]` labels matching the
      1-based current image order.
- [x] Opening Edit Ticket or View Ticket with existing images shows labels without changing the
      existing description text.
- [x] The View Ticket dialog shows placeholder text literally in the description and matching
      labelled thumbnails.
- [x] Removing an image removes every occurrence of its `[imagek]` placeholder, renumbers every
      later placeholder exactly once, and updates the remaining labels.
- [x] Removing or renumbering placeholders leaves all other description text and spacing unchanged.
- [x] Unsaved draft restore keeps placeholder tokens and image order consistent, and failed uploads
      insert no placeholder.
- [x] Pure frontend logic tests cover insertion, removal, one-pass renumbering, repeated tokens, and
      labels; the full check script passes.

## Out of Scope

- Rendering placeholders as inline images in the View Ticket dialog.
- Markdown or HTML rendering of ticket descriptions.
- Reordering images through drag-and-drop or another reorder control.
- Changing the image upload/download API, storage model, or image limits.
- Rewriting descriptions of existing tickets on open or creating placeholders for legacy images.
- Placeholder syntax in comments, ticket titles, or homes.

## Further Notes

This changes shipped image-insertion behaviour, so it owns a new record and leaves the shipped
ticket-images specification untouched.

## Contracts

### Data

No table, column, JSON payload, or stored field is added. A Ticket has zero or more Ticket Images in
a defined order; each 1-based position in that order maps to exactly one Ticket Image at a time. A
description is one plain-text field per Ticket, and an Image Placeholder token may appear zero, one,
or many times in that text; placeholder uniqueness is not enforced.

### Interfaces

No HTTP API or message shape changes. The frontend token contract is the exact string `[imageN]`
with lowercase `image`, a positive integer, and square brackets. `N` ranges from 1 to the current
Ticket Image count, and the same token text is used for the thumbnail label and description
placeholder. No new failure codes are introduced.

### Config

N/A — no configuration changes.

## Invariants

- Every visible `[imageN]` label refers to the Ticket Image at 0-based index `N - 1` in the current
  image order.
- Opening a ticket never mutates its existing description.
- Removing an image maps each pre-removal placeholder token once; no token is decremented twice.
- Insertion at the caret adds no characters other than the placeholders and the single spaces
  between multiple placeholders inserted together.
- A failed or cancelled upload never adds a placeholder token.

## States and failure

Image upload failure or cancellation keeps the existing error behaviour and leaves the description
unchanged. Removing an image with no matching token still removes the image, updates labels, and
renumbers later tokens. Draft restore restores the saved description and image order; draft discard
restores the baseline description and images. No new persistent state or transition is added.

## Boundaries

There are no external systems. The browser dialog writes the description and image order; the server
stores both independently and treats the description as opaque text. Image ordering is the existing
stored/submitted order, and placeholder numbering always derives from that order. There is no lock
or cache to coordinate: the dialog owns placeholder mutation synchronously as the staged image list
changes.
