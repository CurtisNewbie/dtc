# 01: Add image placeholders when attaching images

**What to build:** In New Ticket and Edit Ticket, adding, pasting, or dropping an image inserts an
`[imageN]` Image Placeholder into the description at the caret/selection after upload succeeds, and
thumbnails show the matching label. Existing images in Edit Ticket and View Ticket get labels by
current order without rewriting description text, and View Ticket shows literal placeholder text
with labelled thumbnails. Multiple images added together get space-separated placeholders on one
line in image order; failed uploads add no placeholder.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Adding, pasting, or dropping an image in New Ticket or Edit Ticket inserts `[imageN]` at the
      exact caret/selection position, replacing selections and adding no surrounding spaces.
- [x] Adding several images together inserts space-separated placeholders on the same line in image
      order.
- [x] New Ticket, Edit Ticket, and View Ticket thumbnails show `[imageN]` labels matching the
      1-based current image order.
- [x] Existing images on Edit Ticket and View Ticket are labelled without changing the existing
      description text.
- [x] View Ticket shows literal placeholder text in the description and matching labelled
      thumbnails.
- [x] Failed or cancelled uploads insert no placeholder, and unsaved draft text preserves inserted
      placeholders.
- [x] Pure frontend logic tests cover insertion, multi-image order/spacing, and labels; check script
      passes.
