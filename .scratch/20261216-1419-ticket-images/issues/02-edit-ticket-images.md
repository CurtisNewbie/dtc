# 02: Edit Ticket Images

**What to build:** A user editing an existing Ticket sees its attached images as thumbnails in the edit dialog, can remove existing images and add new ones through paste, file picker or drag/drop, and saves the complete image set atomically with the field edits. Update API callers can omit `imageIds` to preserve images, send `[]` to remove all, or send a complete ordered list to attach and detach; removed image rows are deleted only after a successful save.

**Blocked by:** 01: Attach Images to New Tickets

**Repo:** dtc

**Status:** done

- [x] Ticket update accepts optional `imageIds`: omitted or null preserves existing images; `[]` removes all; a provided list replaces the set in order, attaching new unbound ids and detaching/deleting omitted attached images after success.
- [x] Update validates duplicates, unknown ids (`TICKET_IMAGE_NOT_FOUND`), foreign ids and more than twenty images (`VALIDATION_FAILED`); failures change neither fields nor Ticket Images; read-only or deleted tickets return `TICKET_READ_ONLY`.
- [x] Edit dialog displays existing thumbnails beneath the description, allows removing them and adding new images via paste, picker and drop, and blocks save while an upload is in flight.
- [x] Saving an edit persists the image changes and the refreshed view dialog shows the updated thumbnails and preview.
- [x] Tests at the agreed HTTP API, domain and frontend logic seams cover update image semantics, rollback, ordering and dialog logic; frontend verification covers the edit dialog.
