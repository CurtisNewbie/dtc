# 02: Keyword search, status filter, reset and refresh

**What to build:** The list can be narrowed the way the owner thinks: one keyword matched case-insensitively against title, home and description, plus any combination of statuses from a multi-select. Filters ride on the request, so the total counts the filtered set rather than the page. Keyword input fires once typing settles and returns to page 1; Reset clears everything and refetches page 1; Refresh refetches the current page with the current filters.

**Blocked by:** 01.

**Repo:** dtc

**Status:** done

- [x] The list is filtered by multiple statuses and by a case-insensitive keyword over title, home and description.
- [x] A filter change returns to page 1 and the total count reflects the filtered set.
- [x] Reset clears every filter and refetches page 1; Refresh refetches the current page keeping filters.
