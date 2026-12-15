# 02: Ticket row View/Edit buttons and dialog split

**What to build:** Ticket rows are no longer clickable; both tabs show an Actions column with buttons. Live rows offer View always and Edit only when the ticket is editable; Deleted rows offer View and Restore. View opens a read-only dialog with the ticket details, remarks, Updated At and the server-allowed status change, Delete and Restore actions, with no edit inputs, Show Diff, Save or Edit button. Edit opens only for editable tickets and shows only the Title, Home and Description inputs with the existing diff preview and Save review flow, with no status change, Delete/Restore or read-only info rows. Existing unsaved-edit mirroring, merge, badge, chip, Resume and Discard apply only in Edit; View never touches drafts.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] Row click and keyboard opening are removed; both tabs show an Actions column; live rows show View plus Edit only when editable; Deleted rows show View plus Restore; the empty-state row spans all columns.
- [x] View shows the ticket title as header, details, non-empty Followed/Done Remark, Updated At, Deleted badge when deleted, and keeps status change, Delete and Restore controls according to server flags; it has no edit inputs, Show Diff, Save or Edit button.
- [x] Edit is reachable only when editable; its body contains only Title, Home and Description inputs plus the diff and review panes; its existing Show Diff/Hide Diff, debounced diff, review-before-save flow, Save/Cancel/Close behavior, error display, pending states and post-save refresh are preserved; it has no status control, remarks, Updated At, Delete or Restore.
- [x] Unsaved-edit merge on open, local/server mirroring, unsaved badge, chip, Resume and Discard work only in the Edit dialog; opening or closing View never merges, displays, modifies or discards drafts or flushes hidden fields.
- [x] Existing confirmations and list refreshes for status change, delete and restore stay as shipped; the repository check script passes and frontend logic tests cover any newly extracted pure helpers.
