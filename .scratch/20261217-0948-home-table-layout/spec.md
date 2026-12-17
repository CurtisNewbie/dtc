**Status:** done

## Problem Statement

On the Homes tab, the Home Options table breaks at narrow window widths such as the 534px window
shown in the ticket image: the Created At and Updated At timestamp text paints across neighbouring
cells, and the Actions column is cut off so the Edit and Delete buttons are not fully visible. The
reader cannot tell which timestamp belongs to which column, or reach the row actions cleanly.

## Solution

Keep the four Homes table columns and let narrow windows scroll the table horizontally inside its
wrapper instead of letting cells overlap or clip. Size the table and its columns so full
locale-formatted timestamps and both action buttons fit whole at the table's minimum width. When a
timestamp still exceeds its time cell, clip it with an ellipsis and show the full value in a hover
tooltip.

## Repos

- dtc — base `main`

## User Stories

1. As a ticket box owner, I want the Homes table to keep its Name, Created At, Updated At and Actions
   columns, so that every Home Option detail remains available on the tab.
2. As a ticket box owner, I want the table to scroll horizontally inside its wrapper on a narrow
   window, so that I can reach every column instead of having it clipped.
3. As a ticket box owner, I want the Created At and Updated At timestamps to stay inside their own
   cells, so that I can read each timestamp without it running into its neighbour.
4. As a ticket box owner, I want full timestamps visible at the table's minimum width, so that I do
   not lose time detail on the Homes tab.
5. As a ticket box owner, I want the Edit and Delete buttons to render whole with their normal gap,
   so that I can tell the row actions apart and click them.
6. As a ticket box owner, I want a timestamp that still does not fit its cell to truncate with an
   ellipsis and reveal its full value on hover, so that the value stays readable without breaking
   the layout.
7. As a ticket box owner, I want the same safe time-cell rendering on the Ticket table, so that long
   locale timestamps never paint over neighbouring columns on any table.
8. As a ticket box owner, I want paging, search, Refresh, Reset, Add Home, Edit and Delete to keep
   working as before, so that the layout fix does not disturb existing behavior.
9. As a ticket box owner, I want the fixed table to follow the existing light, dark and spacing
   conventions, so that the tab stays visually consistent with the rest of the screen.

## Implementation Decisions

- The Homes table keeps four columns in order: Name, Created At, Updated At, Actions.
- The Homes table carries a minimum width large enough to show the full locale-formatted timestamp
  in both time columns and both action buttons whole in Actions, with Name taking the remaining
  width. At narrower viewports the existing horizontal table wrapper scrolls; the table does not
  compress columns into overlap or clip cell content.
- Name keeps its existing single-line truncation with ellipsis and hover tooltip.
- Time cells stay on one line. When a value exceeds the cell's width it clips with an ellipsis and
  sets its hover tooltip to the full formatted timestamp. The time-cell rendering and style are
  shared by the Ticket table and the Homes table.
- Timestamp formatting, column labels, row actions, paging, search, dialogs and the Empty state stay
  unchanged.
- The change is presentation-only inside the embedded frontend. No backend, API, database or config
  behavior changes. There is no lock, cache or backend orchestration to add: the browser renders the
  static table from the list response.
- Follow the existing table, spacing and dark-mode conventions; add no dependency.

## Testing Decisions

- Good tests assert observable behavior — the rendered layout and DOM — rather than CSS
  implementation details.
- No unit-test seam reaches rendered CSS layout; existing pure logic tests stay unchanged.
- Pre-agreed verification seam: browser check against the embedded frontend on an isolated local
  dtc backend seeded with Home Options, at a 534px-wide viewport. Assert that adjacent cell content
  does not overlap, no cell content paints outside its cell box, Edit and Delete render whole with
  their gap, the table scrolls horizontally inside its wrapper, and time cells expose the full
  timestamp through a title tooltip and clip with an ellipsis when narrower than the value.
- Red evidence captured before the fix: at a 534px viewport the table is 576px wide inside a 486px
  wrapper; the Created At cell is 255–358px while its text spans 267–401px, the Updated At cell is
  358–462px while its text spans 370–505px, and the Delete button sits at 532–600px beyond the
  wrapper's visible right edge at 510px.
- Prior art: this repo's frontend checks cover pure logic and static rules, while DOM-rendered
  behavior is verified against the running app and opening a browser needs the user's confirmation.

## Required Skills

None beyond repo `AGENTS.md`.

## Acceptance Criteria

- [x] The Homes table keeps its Name, Created At, Updated At and Actions columns.
- [x] At a narrow viewport (about 534px), the table scrolls horizontally within its wrapper; adjacent cell content does not overlap and no cell content paints outside its bounds.
- [x] At the table's minimum width, full locale-formatted timestamps fit in both time columns and Edit and Delete fit whole in Actions with their existing gap.
- [x] Time cells clip with an ellipsis and expose the full formatted timestamp in a hover tooltip when space is insufficient, for both the Homes table and the Ticket table.
- [x] Existing automated checks pass.

## Out of Scope

- Backend, API, database and configuration changes.
- Adding or removing Homes table columns or changing the time format.
- Paging, search, Refresh, Reset, Add Home, Edit and Delete behavior.
- Card or mobile layouts beyond horizontal table scrolling.
- Redesigning other screens beyond the shared time-cell clipping and tooltip.

## Further Notes

- The ticket image shows the overlap and clipped Actions column at 534px.
- This corrects the shipped Homes tab table layout; the shipped Home Options spec stays as
  reviewed.

## Contracts

### Data

N/A — no data shape, store key or cardinality change.

### Interfaces

N/A — no API or message change.

### Config

N/A — no config key added or changed.

## Invariants

- The Homes table always presents Name, Created At, Updated At and Actions in that order.
- Cell content never paints onto a neighbouring cell; overflow inside a cell is clipped.
- Narrow windows scroll the table horizontally rather than compressing or clipping its columns.

## States and failure

N/A — no state transitions, failure codes, retries or degradation added or changed.

## Boundaries

N/A — no external system; the embedded frontend renders the list response served by the same dtc
backend.
