# 01: View/Edit UI revisions

**What to build:** Make View strictly read-only with disabled form controls matching Edit, move
status change and Delete into Edit, make Edit reachable from every live row, keep Restore only as
a Deleted-row action, and highlight the selected list tab.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] View shows Status, Title, Home and Description as disabled inputs/textarea matching the Edit form, plus non-empty remarks, Updated At, comments panel and Close only.
- [x] Live rows show View and Edit; Deleted rows show View and Restore; Restore is not in View.
- [x] Edit shows Status select and Delete per server flags; non-editable fields are disabled; diff/review/Save/unsaved-edit flow stays editable-only.
- [x] Selected tab uses distinct blue highlight; checks pass and frontend logic tests updated.
