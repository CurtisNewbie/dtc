**Status:** done

## Problem Statement

On the Homes tab, the Home Options table allocates most of its width to the Name column and too
little to Actions. At a 1300px viewport the Name column takes 699px while the Actions column is
168px wide with 144px of inner space, but the three row buttons (Copy, Edit, Delete) need 200px.
The Delete button paints past the Actions cell and beyond the viewport edge, so the row actions
are clipped. The preceding layout fix sized the table for two actions; adding Copy made the
Actions column too narrow and left the Name column dominating the table.

## Solution

Rebalance the four Homes table columns as fixed shares of the table width and raise the table's
minimum width so the columns never compress into overlap. Name takes about 35%, Created At and
Updated At about 20% each, and Actions about 25%. At the 56rem minimum width both full timestamps
fit in their time cells and Copy, Edit and Delete fit whole with their gap in Actions; narrower
windows scroll the table horizontally inside its existing wrapper. The four columns, timestamp
formatting, tooltips, row actions and all other Homes behavior stay as they are.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box owner, I want the Homes table columns balanced across the available width, so
   that the Name column does not consume most of the table while Actions is squeezed.
2. As a ticket box owner, I want the Copy, Edit and Delete buttons to render whole with their
   normal gap on every row, so that I can see and click every row action without clipping.
3. As a ticket box owner, I want the Created At and Updated At columns to keep enough width for
   full locale-formatted timestamps at the table's minimum width, so that I do not lose time
   detail.
4. As a ticket box owner, I want narrow windows to scroll the table horizontally inside its
   wrapper, so that every column and action stays reachable instead of overlapping or clipping.
5. As a ticket box owner, I want a timestamp that still exceeds its cell to clip with an ellipsis
   and show the full value in a hover tooltip, so that the value stays readable.
6. As a ticket box owner, I want the Name column to keep its single-line ellipsis and hover
   tooltip, so that long names do not break the layout.
7. As a ticket box owner, I want paging, search, Refresh, Reset, Add Home, Copy, Edit and Delete to
   keep working as before, so that the layout change does not disturb existing behavior.
8. As a ticket box owner, I want the updated table to follow the existing light, dark and spacing
   conventions, so that the Homes tab stays visually consistent.

## Implementation Decisions

- The Homes table keeps four columns in order: Name, Created At, Updated At, Actions.
- Column shares are balanced across the full table width: Name about 35%, Created At about 20%,
  Updated At about 20%, Actions about 25%.
- The Homes table minimum width rises to 56rem so that at the minimum width both full
  locale-formatted timestamps fit inside their time cells and all three row actions fit whole
  with their gap inside Actions. At narrower viewports the existing horizontal table wrapper
  scrolls.
- At the 1300px viewport that exposes the bug, the rebalanced columns render roughly 438px for
  Name, 250px each for the time columns and 313px for Actions, with no cell content painting
  outside its cell and no button clipped.
- Name keeps its one-line truncation with ellipsis and hover tooltip. Time cells keep their
  one-line rendering, ellipsis and full-value hover tooltip, shared with the Ticket table.
- Timestamp formatting, column labels, row actions, paging, search, dialogs and the Empty state
  stay unchanged.
- The change is presentation-only inside the embedded frontend. No backend, API, database or
  config behavior changes. There is no lock, cache or backend orchestration to add: the browser
  renders the static table from the list response.
- Follow the existing table, spacing and dark-mode conventions; add no dependency.

## Testing Decisions

- Good tests assert observable layout and DOM behavior, not CSS implementation details.
- No unit-test seam reaches rendered CSS layout; existing pure logic tests stay unchanged.
- Pre-agreed verification seam: browser check against the embedded frontend on an isolated local
  dtc backend seeded with Home Options, at the wide viewport that reproduces the bug (about
  1300px) and a narrow viewport (about 534px). Assert that cells do not overlap, no cell content
  paints outside its cell box, all three row action buttons render whole with their gap inside
  Actions, the table scrolls horizontally inside its wrapper below the minimum width, and time
  cells keep their ellipsis and full-value title tooltip.
- Red evidence captured before the fix: at a 1300px viewport the Homes table is 1252px wide; Name
  is 699px, each time column is 192px, Actions is 168px with 144px inner width while the
  row-actions content needs 200px, and the Delete button reaches 1313.7px past the cell's
  1275.5px right edge and the viewport edge.
- Prior art: the preceding Homes table layout spec established this browser verification shape;
  the repo's static checks cover frontend syntax, input attributes, status tones and pure logic.

## Required Skills

None beyond repo `AGENTS.md`.

## Acceptance Criteria

- [x] The Homes table keeps its Name, Created At, Updated At and Actions columns.
- [x] At about a 1300px viewport, Name takes about 35%, Created At and Updated At about 20% each,
      and Actions about 25% of the table width; no cell content overlaps or paints outside its cell.
- [x] Copy, Edit and Delete render whole with their existing gap inside the Actions cell at both
      the wide viewport and the table's 56rem minimum width.
- [x] At the 56rem minimum width, full locale-formatted timestamps fit in both time columns.
- [x] Below 56rem, for example at about 534px, the table scrolls horizontally inside its wrapper
      and every column and action remains reachable.
- [x] Time cells clip with an ellipsis and expose the full formatted timestamp in a hover tooltip
      when space is insufficient; Name keeps its ellipsis and tooltip.
- [x] Existing automated checks pass.

## Out of Scope

- Backend, API, database and configuration changes.
- Adding or removing Homes table columns or changing timestamp formatting.
- Paging, search, Refresh, Reset, Add Home, Copy, Edit and Delete behavior.
- Card or mobile layouts beyond horizontal table scrolling.
- Redesigning the Ticket table or other screens beyond the shared time-cell rendering already in
  place.

## Further Notes

- The prior Homes table layout spec stays frozen as reviewed; this change has its own record.
- The slug is `home-table-columns`.
