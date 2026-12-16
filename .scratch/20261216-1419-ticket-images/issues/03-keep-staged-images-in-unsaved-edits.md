# 03: Keep Staged Images in Unsaved Edits

**What to build:** Unsaved edits for new and existing Tickets retain staged image ids and return ordered image metadata, so closing and reopening a dialog or reloading the browser restores the thumbnails while the draft persists. Discarding an unsaved edit releases its unbound images that no other draft references, leaving attached images and images referenced by other drafts untouched.

**Blocked by:** 01: Attach Images to New Tickets; 02: Edit Ticket Images

**Repo:** dtc

**Status:** done

- [x] Unsaved edit save requests accept optional `imageIds`, defaulting to empty; validation rejects malformed, duplicate, over-limit, unknown (`TICKET_IMAGE_NOT_FOUND`) and foreign image ids, allowing unbound ids and ids already attached to that draft's Ticket.
- [x] Unsaved edit get/list entries include resolved ordered `images` metadata alongside existing fields, omitting ids that no longer resolve.
- [x] Frontend create and edit drafts store image ids locally and in server sync, restore thumbnails into the dialog, and save the current ordered list with the Ticket; discarding a draft or saving the Ticket handles image release correctly.
- [x] Discarding an unsaved edit removes the draft row first, then deletes its unbound images not referenced by any other unsaved edit; attached images are never deleted.
- [x] Tests at the agreed HTTP API, domain and frontend logic seams cover draft image round-trip, validation, metadata restoration and discard release.
