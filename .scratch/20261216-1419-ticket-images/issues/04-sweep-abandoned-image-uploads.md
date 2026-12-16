# 04: Sweep Abandoned Image Uploads

**What to build:** Image uploads that are never attached to a Ticket and never referenced by a remaining unsaved edit are deleted after seven days by the hourly sweep and once at application startup. Draft-referenced images, attached images and images of deleted Tickets are preserved. Expired unsaved edits are removed before the image sweep evaluates references.

**Blocked by:** 03: Keep Staged Images in Unsaved Edits

**Repo:** dtc

**Status:** done

- [x] A domain sweep accepts the current time, deletes expired unsaved edits first, then deletes unbound images with `created_at` older than seven days that are referenced by no remaining ticket or new-ticket unsaved edit.
- [x] The hourly scheduled sweep and a startup sweep both invoke image cleanup without breaking when the database has no images or drafts.
- [x] Attached images, images of deleted Tickets, images referenced by any remaining unsaved edit, and unbound images younger than seven days are never deleted.
- [x] Tests at the agreed domain seam cover cutoff boundaries, draft protection, attached/deleted-ticket preservation and expired-draft-first ordering.
