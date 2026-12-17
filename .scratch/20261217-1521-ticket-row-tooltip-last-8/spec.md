**Status:** done

## Problem Statement

The ticket table's Title cell shows a hover tooltip with the full ticket title, while Spawn names
its tmux window `<Home Option name>-<last 8 record id chars>`. Looking from the ticket table at a
running tmux window, the user cannot tell which row matches which window because the row tooltip
does not show the same record id suffix.

## Solution

Append the last 8 characters of the ticket's record id to the Title cell hover tooltip, separated
by a middle dot: `<title> · <last8>`. Existing Home and Updated At cell tooltips stay unchanged.
The change applies to ticket rows on both the Tickets and Deleted tabs.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticket box user, I want the Title cell tooltip to show the ticket title followed by the
   record id's last 8 characters, so that I can match a row to its tmux window title.
2. As a ticket box user, I want the suffix separated from the title by ` · `, so that the tooltip
   stays readable and the suffix is easy to spot.
3. As a ticket box user, I want long titles to remain readable in full in the Title cell tooltip,
   so that truncation does not hide the title.
4. As a ticket box user, I want the tooltip change on both the Tickets and Deleted tabs, so that I
   can match rows consistently wherever ticket rows appear.
5. As a ticket box user, I want Home and Updated At tooltips to keep showing their full values, so
   that unrelated tooltip behavior is unchanged.

## Implementation Decisions

- The Title cell's hover tooltip text is `<title> · <short id>`, where `<short id>` is the last 8
  characters of the ticket's record id; if the record id is 8 characters or fewer, use the whole
  record id. Example: `Fix login bug · 6MMWX122`.
- When the ticket title is empty, the tooltip is the short id alone.
- When the record id is missing or empty, the tooltip stays the title text; when both the title and
  the record id are empty, the tooltip is empty.
- Only the Title cell tooltip changes. Home and Updated At cells keep their existing full-value
  tooltips, and status and action cells remain unchanged.
- The change uses the same short id rule already used for Spawn tmux window names, so the title
  tooltip suffix and the tmux window suffix always agree.
- Both the Tickets tab and the Deleted tab render ticket rows through the shared ticket table
  rendering, so the new title tooltip applies to both.
- No backend, API, database, or configuration changes.

## Testing Decisions

- Tests verify observable behavior through existing seams rather than internal implementation.
- The existing pure frontend logic seam for ticket table row mapping is the primary test seam: a
  node test asserts that the title cell carries the tooltip text with the last 8 record id chars
  appended, and that other cells are unchanged.
- Prior art is the existing node test suite for the pure frontend logic module, including the ticket
  table row mapping test.
- Wiring of the tooltip to the rendered Title cell is verified through the embedded frontend
  checks; a real browser check is not needed unless verification shows a DOM-specific problem, and
  requires the user's confirmation before opening one.

## Required Skills

None beyond repo `AGENTS.md`.

## Acceptance Criteria

- [x] On the Tickets tab, hovering a ticket row's Title cell shows `<title> · <last8>`, where
      `<last8>` is the last 8 characters of that ticket's record id.
- [x] On the Deleted tab, hovering a ticket row's Title cell shows the same `<title> · <last8>`
      tooltip.
- [x] Home and Updated At cell tooltips remain unchanged.
- [x] Record ids of 8 characters or fewer show the whole id as the suffix; an empty title shows the
      suffix alone.
- [x] The node test suite and `scripts/check.sh` pass.

## Out of Scope

- Changing the tmux window naming or Spawn behavior.
- Changing the record id format or adding the record id to the table as a visible column.
- Changing any other tooltip, cell, tab, dialog, comment, image, or Home Option behavior.
- Backend, API, database, and configuration changes.

## Further Notes

This is a ticketless spec: no separate ticket files; its acceptance criteria are the checklist for
`code-review` and the suite run. It is a change to shipped frontend behavior (ticket table tooltip).
