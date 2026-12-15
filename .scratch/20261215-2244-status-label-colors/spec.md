# Status label colors

**Status:** done

## Problem Statement

The ticket box renders every status label as the same neutral gray badge, so ready, followed, done
and closed tickets are not distinguishable at a glance. The owner wants status-based colors on the
ticket list, status filter menu and View status field, while keeping readable labels in both light
and dark themes.

## Solution

Give each ticket status a soft tinted color treatment: draft gray, ready green, followed blue, done
purple and closed red. Apply the treatment to table Status badges, the status filter menu options
(as a small tinted pill beside each checkbox) and the disabled Status field in View. Keep the label
text server-owned and visible; color supplements the label and never replaces it.

## Repos

- dtc — base `main`

## User Stories

1. As the ticket box owner, I want draft status to stay neutral gray, so that unfinished ideas are
   visually quiet.
2. As the ticket box owner, I want ready status in green, so that work I can start right now stands
   out.
3. As the ticket box owner, I want followed status in blue, so that in-progress work is distinct
   from ready work.
4. As the ticket box owner, I want done status in purple, so that completed work reads differently
   from active work.
5. As the ticket box owner, I want closed status in red, so that dropped tickets are clearly
   separated from finished work.
6. As the ticket box owner, I want each status in the ticket table to appear as a soft tinted pill,
   so that the list is scannable without harsh solid blocks.
7. As the ticket box owner, I want each option in the status filter menu to show the same tinted
   pill beside its checkbox, so that filter choices match the list language.
8. As the ticket box owner, I want the read-only Status field in View to use the same status color
   on its disabled field, so that the ticket detail confirms the status visually.
9. As a dark-mode user, I want the status colors to remain readable in dark mode, so that the
   palette works in both themes.
10. As a ticket box user, I want status labels to remain the text supplied by the server, so that
    renaming or adding a status never breaks the display.
11. As a ticket box user, I want an unknown status value to fall back to neutral gray, so that a
    future or unexpected status still renders clearly.
12. As a ticket box user, I want color to supplement the status text rather than replace it, so that
    the status is still identifiable without relying on color alone.
13. As a ticket box user, I want edit and create status selects, status summary text and generic
    badges to stay unchanged, so that this change stays focused on the three requested surfaces.

## Implementation Decisions

- Palette mapping: draft gray, ready green, followed blue, done purple, closed red.
- Style: soft tinted pill with tinted background, readable status text color and subtle border,
  applied consistently to the table Status badge, the status filter menu pill and the View disabled
  Status field.
- Status filter menu: keep each checkbox, render the status label inside a small tinted pill beside
  it; preserve status order, selection behavior and menu signature/re-render behavior.
- View dialog: keep the existing disabled Status input structure; apply the status tint to its
  background, border and text, and update it whenever the viewed ticket renders.
- Table: apply the tinted status pill to the Status column badge only; existing Deleted and Unsaved
  badges keep their current styling.
- Status-to-color mapping lives in the frontend as a pure status-tone helper and CSS theme tokens;
  the server status list and API payloads are unchanged.
- Unknown or missing status values fall back to the neutral gray tone.
- The existing label lookup from server status metadata stays the source of label text.
- Edit/Create status selects, native select options, status summary text and unsaved-edit picker
  status text stay neutral.
- No backend, schema, API or embedded-API-doc changes are made.

## Testing Decisions

- Tests verify observable behavior through the public pure-logic seam rather than CSS internals.
- Seam: the frontend pure status-tone helper in the shared ticket logic module, tested by the
  existing Node frontend logic test suite. It pins the mapping of all five statuses to tones and the
  neutral fallback for unknown/missing values.
- Existing frontend tests and the repository check script stay green.
- Visual theme readability is verified against the frontend-verification reference; if browser
  verification is needed, confirm with the user before opening a browser.

## Required Skills

`miso` per `AGENTS.md`; `tdd` for implementation.

## Acceptance Criteria

- [x] Table Status column badges show soft tinted pills mapped draft gray, ready green, followed
      blue, done purple, closed red.
- [x] Status filter menu options show the same tinted pill beside each checkbox, preserving order,
      selection and filtering behavior.
- [x] View dialog shows the status tint on the disabled Status field for the viewed ticket.
- [x] Status colors use readable light and dark theme values; dark mode remains legible.
- [x] Status label text still comes from server status metadata; unknown values fall back to neutral
      gray; color supplements the visible label.
- [x] Edit/Create status selects, status summary text and generic Deleted/Unsaved badges remain
      unchanged.
- [x] Frontend logic tests cover the status-tone mapping and unknown fallback; `scripts/check.sh`
      passes.

## Out of Scope

- Backend or API changes, including adding color tokens to server status metadata.
- Schema or configuration changes.
- Coloring Edit/Create status selects, native dropdown options, the filter summary text or the
  unsaved-edit picker status text.
- Changing status labels, status ordering, transitions or list ordering.
- Redesigning badges, dialogs, table layout or dark-mode surfaces.

## Further Notes

This adds visual status color to the shipped dark-mode surface; every tone must remain readable in
both themes. The existing shipped ticket-box and dark-mode specs stay as reviewed.

## Contracts

### Data

No data schema, column, payload or field changes. The frontend continues to receive status entries
from server metadata with `value`, `label`, `creatable` and `remark`. The frontend maintains a pure
visually-scoped mapping from status value to tone name:

| Status value | Tone |
|---|---|
| `draft` | gray |
| `ready` | green |
| `followed` | blue |
| `done` | purple |
| `closed` | red |
| any other/missing | gray |

Cardinality: each status value maps to exactly one tone; unknown values collapse to the neutral
gray tone.

### Interfaces

`GET /ticket/list` and `GET /ticket/deleted` response shapes and failure codes are unchanged. The
new visual behavior is limited to frontend rendering of the table Status cell, status filter menu
options and View Status field. Label text remains whatever `statusLabel(value)` resolves from server
metadata, with raw value fallback as before.

### Config

N/A — no configuration keys are added or changed.

## Invariants

- Every status display keeps its visible text label; color never replaces the label.
- The five tones map exactly to the chosen palette; unknown or missing status maps to gray.
- Light and dark themes both define readable background, text and border values for every tone.
- Generic badges and neutral controls are unaffected by status-tone styling.
- No ticket data, label text, status ordering or API contract changes.

## States and Failure

No status set, legal transition, terminal state or failure code changes. Missing or unexpected
status values degrade to the neutral gray tone and still render their raw/label text.

## Boundaries

Single embedded frontend served by dtc; no external systems, writes, caches or cross-system ordering
change. Status values and labels are read from the server; visual tone mapping and CSS tokens are
owned by the frontend per the user's decision. The status filter menu preserves its existing
signature-based reuse and selection behavior.
