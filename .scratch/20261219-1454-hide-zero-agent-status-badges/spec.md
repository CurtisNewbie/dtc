**Status:** done

## Problem Statement

The Summary Bar on the Tickets tab shows a badge for each of the four attached-agent states even when a state has zero agents. Zero-count badges add noise next to the states that need attention. Seeing `0 Waiting for Confirmation`, `0 Working`, `0 Idle`, `0 Error` makes the bar harder to scan than the real counts.

## Solution

Hide every state badge whose count is zero. When at least one state count is non-zero, the Summary Bar shows the total Agents Attached and only the state badges with a non-zero count, in the order the server returns them. When all four state counts are zero, the entire Summary Bar is hidden. Non-zero badges keep their existing icon, label, tone, waiting highlight, and accessible label.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want state badges with zero agents hidden, so that the Summary Bar shows only states that actually have agents.
2. As a ticketbox user, I want the remaining badges to keep the server's order, labels, icons, tones, and waiting highlight, so that the bar stays familiar and readable.
3. As a ticketbox user, I want the total Agents Attached count to stay as it is, so that the bar still reports how many agents are attached overall.
4. As a ticketbox user, I want the whole Summary Bar hidden when every state count is zero, so that an empty bar takes no space or attention.
5. As a ticketbox user, I want a badge to appear when its count changes from zero to non-zero and disappear when it changes back to zero, so that live updates follow the same rule without a reload.
6. As a screen-reader user, I want hidden zero-count badges omitted from the bar, while visible badges keep their accessible labels, so that only displayed counts are announced.
7. As a ticketbox user, I want row status pills, the View dialog status, and the Deleted and Homes tabs to behave as before, so that only the Summary Bar counts change.
8. As a ticketbox user, I want a failed summary request to keep hiding the bar without showing a page error, so that existing degradation stays intact.

## Implementation Decisions

- The frontend Summary Bar view model omits every state entry whose normalized count is zero. Non-zero entries keep the server's order, label, tone, icon, glyph, waiting highlight, and accessible label.
- When no non-zero state entries remain after filtering, the Summary Bar view model returns no model, hiding the whole bar.
- The total Agents Attached display is unchanged and is shown whenever the bar model exists.
- Badges are removed from the rendered bar rather than visually hidden, so zero-count badges are not in the DOM and are not announced by assistive technology.
- Count normalization keeps its existing rule: non-numeric, non-finite, negative, and zero values count as zero, so malformed counts are filtered out the same way as real zero counts. Malformed entries with a missing or empty state value are skipped as before.
- The server summary endpoint still returns all four states with labels and counts; only the frontend display filters them. No backend, API, DTO, database, or configuration change is made.
- The Summary Bar is still rendered only on the Tickets tab, refreshed with the list and on live agent status events, and hidden when summary data is missing or the request fails.
- Display filtering is owned entirely by the frontend Summary Bar view model. No lock, cache, or write path is involved.

## Contracts

### Data

N/A — no data model, stored shape, or payload change. The existing summary response still carries the total attached count and four state entries; cardinality and uniqueness rules are unchanged.

### Interfaces

N/A — no API or message change. Existing summary endpoint fields and failure codes are unchanged; zero-count states are omitted in the frontend display only.

### Config

N/A — no configuration keys or defaults change.

## Invariants

- The Summary Bar renders only state badges whose count is greater than zero, in server order.
- The Summary Bar is hidden when all state counts are zero, when summary data is missing, or when the summary request fails.
- Whenever the Summary Bar is shown, its total Agents Attached display is unchanged from the existing behavior.
- Non-zero Waiting for Confirmation badges keep their waiting highlight, text label, and icon.
- Row status pills, the View dialog Agent Attachment Status row, the Deleted and Homes tab layouts, list refresh, and live update paths stay unchanged.

## States and failure

- A state badge is visible while its count is greater than zero and removed when its count reaches zero; the reverse applies when a count rises from zero on a refresh or live event.
- All four state counts at zero removes the whole Summary Bar.
- Missing or failed summary data produces no bar and no page error, as before. No new failure codes or retry behavior are added.
- Non-positive or malformed counts normalize to zero and are hidden like a real zero count.

## Boundaries

No boundary changes. The backend remains the owner of attached-agent counts, state labels, and server order; the frontend reads the existing summary endpoint and only decides which entries to display. The frontend performs no writes and holds no cache beyond the existing summary state.

## Testing Decisions

- Tests verify the Summary Bar view model through the existing pure frontend logic seam and the repository's node frontend test suite; rendered-markup assertions stay only where the embedded page changes.
- A good test asserts observable view-model output: a mixed summary includes only non-zero states in server order with their labels, tones, and waiting highlight; an all-zero summary yields no model; malformed non-positive counts are omitted; a summary with all non-zero states is unchanged; the total attached value is untouched.
- Prior art is the existing Summary Bar view-model and embedded frontend tests in the frontend test suite. Tests must not reach into private helpers.
- Browser verification is not part of this change.

## Required Skills

None — `AGENTS.md` already requires `miso`; this change is embedded frontend logic only.

## Acceptance Criteria

- [x] Summary Bar omits state badges whose count is zero; non-zero badges keep server order, label, icon, tone, waiting highlight, and accessible label.
- [x] All four state counts at zero hides the entire Summary Bar.
- [x] Total Agents Attached, live refresh/events, failure degradation, row pills, View dialog, and Deleted/Homes tabs behave unchanged.
- [x] Frontend logic tests cover mixed zero/non-zero counts and the all-zero hidden bar; `./scripts/check.sh` passes.
- [x] On close-out, this ticketless spec has its criteria ticked and `**Status:** done` set and committed.

## Out of Scope

- Changing the backend summary endpoint, count computation, state labels, or state order.
- Changing row status pills, the View dialog status, or Deleted/Homes tab behavior.
- Restyling the Summary Bar or changing the total Agents Attached wording.
- Browser verification.

## Further Notes

This change supersedes the zero-state display in User Story 19 of the shipped `agent-session-status` spec; that shipped spec stays frozen and untouched. This change gets its own record.
