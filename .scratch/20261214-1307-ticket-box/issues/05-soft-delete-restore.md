# 05: Soft delete, Deleted tab, restore

**What to build:** Deleting a ticket from its dialog flags it rather than erasing it: the status is untouched, the row leaves the normal list forever after, and it appears only on a Deleted tab. That tab reuses the same filter row, keyword search and paging, and each row offers Restore, which clears the flag and returns the ticket to the normal list with the status it had. Restoring is confirmed like any other state change.

**Blocked by:** 01, 02.

**Repo:** dtc

**Status:** done

- [x] Deleting a ticket hides it from the normal list, keeps its status, and leaves it visible on the deleted list.
- [x] Restoring a deleted ticket brings it back to the normal list with its previous status.
- [x] The normal list never contains a deleted ticket, with or without filters.
- [x] The deleted tab reuses the same filters, search and paging and offers restore per row.
- [x] Deletion and restore each ask for confirmation first, and a successful one refetches the list it changed.
