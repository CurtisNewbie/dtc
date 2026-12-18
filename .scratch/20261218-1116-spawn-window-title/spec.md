**Status:** done

## Problem Statement

When Spawn starts a new opencode session, the tmux window is named `<home>-<short id>` for one
ticket or `<home>-<N>tickets` for a batch. Neither name says what work the window is doing, so a
user looking at tmux cannot recognise a window from its ticket subject.

## Solution

Name the tmux window after the work it starts. For one ticket the window is
`<home option name>-<ticket title>`, where a title longer than 30 characters is hard-cut to its first
30 characters followed by ` ...`. For a batch the window is
`<home option name>-<last 8 characters of the first ticket id>, <last 8 characters of the second
ticket id>, ...`. Everything else about Spawn stays as it is: the agent prompt, validation, API
fields, failure codes and ticket state.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a single-ticket Spawn to name the tmux window
   `<home option name>-<ticket title>`, so that the window shows the work's subject.
2. As a ticketbox user, I want a title of 30 characters or fewer used unchanged in the window name,
   so that ordinary titles do not lose text.
3. As a ticketbox user, I want a title longer than 30 characters hard-cut to its first 30 characters
   and followed by ` ...`, so that long subjects stay readable in tmux.
4. As a ticketbox user, I want the title characters preserved as stored except for the length cut,
   so that punctuation, spaces and non-ASCII characters remain recognisable.
5. As a ticketbox user, I want a batch Spawn window named
   `<home option name>-<short id 1>, <short id 2>, ...`, so that each window in a batch shows which
   tickets it holds.
6. As a ticketbox user, I want batch short ids to be the last 8 characters of each ticket record id
   in request order, with duplicate ids already removed, so that batch naming stays tied to the
   existing Spawn id rules.
7. As a ticketbox user, I want the Spawn response's `windowName` and the tmux window name to carry
   the same new value, so that the API still reports the created window accurately.
8. As a ticketbox user, I want the agent's first message, ticket validation, tmux session selection,
   working directory and failure codes to stay unchanged, so that this change affects naming only.
9. As a ticketbox developer, I want window naming covered through the existing Spawn domain seam
   with temporary SQLite and a fake launcher, so that tests verify the tmux request without a real
   tmux server.
10. As a ticketbox developer, I want no request or response schema change, so that existing Spawn
    callers and generated API docs stay compatible.

## Implementation Decisions

- **Window naming scope.** Change only the tmux window name: the value passed to tmux
  `new-window -n` and returned as `windowName`. The tmux session name, opencode session title and
  working directory stay unchanged. Tmux window naming applies to every Spawn, single and batch.
- **Single-ticket window name.** Use the matched Home Option's canonical name as the home token and
  the loaded ticket's stored title as the title token: `<home option name>-<title>`. The title is
  measured in Unicode runes. If it has more than 30 runes, use the first 30 runes followed by the
  exact suffix ` ...` (one space and three dots). A title of 30 runes or fewer gets no suffix and no
  padding. Do not trim, collapse or otherwise normalise whitespace, punctuation or other stored
  characters; only the length cut changes the title.
- **Batch window name.** For two or more distinct ticket ids, use
  `<home option name>-<short ids joined with ", ">`. Each short id is the last 8 characters of the
  ticket record id, the same short id rule Spawn already uses. Keep request order after trimming and
  deduplication. No ticket titles are included in a batch window name, and batch names are not
  length-trimmed.
- **Examples.** A single ticket titled `fix login bug` under Home Option `ticketbox` is
  `ticketbox-fix login bug`. A single ticket with a 31-rune title is
  `ticketbox-<first 30 runes> ...`. A batch of ids ending in `a1b2c3d4` and `e5f6g7h8` under
  `ticketbox` is `ticketbox-a1b2c3d4, e5f6g7h8`.
- **Orchestration ownership.** The existing Spawn domain service owns naming and the ordered
  validation, reads and tmux call. Naming is computed from the ticket rows and Home Option it already
  loaded after validation, before creating the window. No lock, cache or database write is involved;
  Spawn still reads ticket rows once as a request-time snapshot and writes nothing.
- **No API or data contract change.** The Spawn request and response fields keep their names and
  shapes; only the value of `windowName` changes. No schema, config key, Home Option field, failure
  code or ticket status changes. The shipped Spawn specs stay frozen; this change has its own
  record.
- **No ticket files.** Ticketless spec: no implementation tickets under `issues/`.

## Contracts

### Data

No table, column, index or JSON payload shape change. Spawn reads `ticket` rows by `record_id`
(primary key, so at most one row per id) and one active `home_option` row matched by folded name (at
most one active row per folded name, enforced in code). `ticket.title` is the stored non-null title
used for a single-ticket window name; `home_option.name` is the canonical home token. Spawn writes
no rows and holds no lock or cache.

### Interfaces

| API | Request fields | Response data fields | Failure codes |
|---|---|---|---|
| `POST /ticket/spawn` | unchanged (`ticketIds` or legacy `id`, and `agent`) | unchanged (`ticketIds`, `agent`, `sessionId`, `tmuxSession`, `windowName`) | unchanged |

`windowName` has its new single or batch format above. The tmux window request's name matches
`windowName` exactly. No failure code is added, removed or reworded.

### Config

No new config keys or Home Option fields. The existing optional `extra_prompt` keeps its trimmed,
omitted-when-empty behaviour and does not affect window naming.

## Invariants

- A single-ticket window name is `<home option name>-<stored title>` when the title is at most 30
  runes, and `<home option name>-<first 30 runes> ...` when it is longer.
- The trimming threshold counts the title only in Unicode runes; the suffix is exactly ` ...` and
  appears only when trimming occurred.
- Stored title characters are preserved except for the hard length cut; no whitespace or punctuation
  normalisation is added.
- A batch window name is `<home option name>-` followed by each ticket id's last 8 characters joined
  with `, `, in deduplicated request order.
- The response `windowName` equals the tmux window name created by the launcher.
- The agent's first message, validation order, failure codes, tmux session choice, working directory
  and ticket state are unchanged, and Spawn performs no database write.

## States and failure

No state or transition changes. Spawn still leaves every ticket's **Status** unchanged and has the
same failure codes and partial-failure behaviour. No cleanup or retry behaviour changes.

## Boundaries

tmux is the only external system touched by the new value: Spawn passes the computed window name to
the existing `new-window -n` call as a single argument, with no shell interpolation, and returns it
in the response. tmux owns the window lifetime as before. The database remains read-only for Spawn,
with ticket and Home Option reads taken once before window creation.

## Testing Decisions

- Test external behaviour at the existing Spawn domain seam: a temporary SQLite database seeded with
  ticket rows and a Home Option, plus a fake launcher that captures the tmux window request and
  returns a Session list. This is the highest existing seam and avoids testing a private naming
  helper.
- Cover single-ticket names with a short title, a title of exactly 30 runes, and a title longer than
  30 runes (including non-ASCII characters) to assert the hard cut, exact ` ...` suffix and preserved
  characters.
- Cover batch window names for two and more ids, asserting the home prefix, last-8 short ids, comma
  and space join, request order and duplicate removal.
- Assert the captured tmux request name and the response `windowName` match for both single and
  batch Spawns, and that prompt, failure and no-write behaviour tests stay green.
- Prior art: existing Spawn domain and batch tests using a temporary SQLite database and fake
  launcher.

## Required Skills

None beyond `miso` — `AGENTS.md` requires `miso` for every task in this repo.

## Acceptance Criteria

- [x] A single-ticket Spawn with a title of 30 runes or fewer names the tmux window
  `<home option name>-<stored title>`.
- [x] A single-ticket Spawn with a title longer than 30 runes names the tmux window
  `<home option name>-<first 30 runes> ...`, preserving stored characters and counting runes.
- [x] A batch Spawn names the tmux window
  `<home option name>-<last 8 characters of id 1>, <last 8 characters of id 2>, ...` in deduplicated
  request order.
- [x] The Spawn response `windowName` matches the tmux window name created by the launcher.
- [x] Agent prompt, validation, failure codes, tmux session choice, working directory and ticket
  state remain unchanged.
- [x] Spawn tests cover the single and batch window names and pass with the full suite.

## Out of Scope

- Changing the tmux session name, opencode session title, or any non-window naming.
- Changing the Spawn request or response fields, validation, failure codes, prompt text or ticket
  mutation.
- Changing the single-ticket short id rule used by tooltips or other features.
- Changing Home Option fields or frontend UI.
- Adding tickets under this spec.

## Further Notes

Window naming shipped under the spawn specs; because this changes shipped behaviour, it has its own
record and the shipped specs stay as reviewed. This is a ticketless spec. The existing Spawn prompt
title change stays untouched.
