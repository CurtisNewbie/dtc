# 01: Attach Images to New Tickets

**What to build:** A user can upload an image through the Ticket Image API and attach it while creating a Ticket; the create dialog supports paste, file picker and drag/drop with thumbnails beneath the description and a preview dialog; the view dialog shows the same thumbnails and preview; ticket entries expose ordered image metadata and a download URL; an agent can download the bytes. Uploaded images are stored in SQLite and survive ticket creation in the addition order.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Ticket Image storage is created by AutoMigrate and stores exact bytes plus sanitized filename, detected content type, size and timestamps.
- [x] Multipart upload accepts PNG, JPEG, GIF and WebP up to 10 MiB, rejects missing/unreadable/oversized/unsupported files with `VALIDATION_FAILED`, and returns metadata with a relative download URL.
- [x] Raw download returns exact bytes with stored content type, content length and inline disposition; missing id is `VALIDATION_FAILED`, unknown id is `TICKET_IMAGE_NOT_FOUND`.
- [x] Ticket create accepts optional `imageIds`, attaches unbound ids in order atomically, validates unknown/duplicate/foreign/over-limit ids, rejects read-only cases consistently, and returns an Entry with ordered images.
- [x] Ticket entries from list, deleted list, create, status, delete and restore include `images` metadata ordered by position, empty array when none, with download URLs; deleted tickets keep usable images.
- [x] Create dialog supports pasting, picking and dropping images; shows thumbnails beneath the description with a remove control and click-to-preview dialog fitting the viewport; blocks save while an upload is in flight; shows server upload errors without losing text.
- [x] View dialog renders ordered image thumbnails and opens the preview dialog.
- [x] Ticketbox agent skill and generated API documentation describe image metadata and curling download URLs into a temporary folder.
- [x] Tests at the agreed HTTP API and frontend logic seams cover this slice, and frontend verification covers the create and view dialogs.
