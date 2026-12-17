**Status:** done

## Problem Statement

When a **Spawn** starts an opencode agent on a **Ready** **Ticket**, the agent's first user message
carries the ticket id but not its title. The title sits in the same ticket row the agent must load
anyway, and the spawned session gives no immediate hint of the work's subject.

## Solution

Include each ticket's title next to its id in the spawn first user message: `<ticket_id>
(<title>)` for a single ticket, and each id with its title in request order for a batch. Window
naming, validation, the extra prompt, and the literal environment-variable launch stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a single-ticket Spawn prompt to name the ticket as `<ticket_id>
   (<title>)`, so that the session's first message shows what the ticket is about.
2. As a ticketbox user, I want a batch Spawn prompt to list each ticket as `<ticket_id> (<title>)`
   in request order, so that every ticket's subject appears next to its id.
3. As a ticketbox user, I want the title taken from the same loaded ticket row as the id, so that
   the prompt matches the ticket at Spawn time.
4. As a ticketbox user, I want the remaining prompt lines — followed instruction, extra prompt, done
   instruction — to stay as they are, so that existing workflow instructions keep working.
5. As a ticketbox user, I want titles passed literally through the tmux environment-variable launch
   with no shell interpolation, so that quotes, parentheses and newlines arrive intact.
6. As a ticketbox user, I want Spawn validation, window naming, and no ticket mutation to stay
   unchanged, so that adding titles changes only the first message.
7. As a ticketbox user, I want the domain glossary's **Spawn** term to mention ticket ids and
   titles, so that the model stays accurate.

## Implementation Decisions

- **Single-ticket first line.** Quote verbatim: `Load ticketbox skill, work on ticket
  <ticket_id> (<title>)`, replacing `<ticket_id>` with the ticket's record id and `<title>` with the
  ticket's title. The rest of the single-ticket message stays unchanged.
- **Batch first line.** Quote verbatim: `Load ticketbox skill, work on tickets <ticket_id>
  (<title>), <ticket_id> (<title>)`, joining each distinct ticket id in request order with `, `,
  each followed by its title in parentheses.
- **Title source.** Build the prompt from the ticket rows `Spawn` already loads for validation; no
  extra query. Use each row's stored title as-is — no trimming, escaping, or other transformation.
- **Message transport.** Keep the existing literal environment-variable launch and fixed shell
  command; the title joins the same prompt string and receives no interpolation.
- **Glossary.** Update the **Spawn** term to say that the agent's first message carries each
  ticket's id and title.
- **Orchestration.** The Spawn domain service owns the flow in order: validate and load every
  ticket row, load the active Home Option, resolve binaries and session, assemble the prompt from
  the loaded ids and titles, then create the tmux window. No lock or cache is involved; no ticket,
  Home Option, remark or comment is written.
- **No ticket files.** Ticketless spec: no implementation tickets under `issues/`.

## Contracts

### Data

No schema change. A ticket is addressed by its record id, which is the primary key; one id maps to
at most one ticket row. The prompt reads `record_id` and `title` from that row, where `title` is a
non-null stored string.

### Interfaces

The opencode agent's first user message is the only changed interface; the Spawn API payload and
response are unchanged. Single-ticket prompt:

```
Load ticketbox skill, work on ticket <ticket_id> (<title>)
Update the ticket as "followed" with remark.
<extra_prompt>
Once you are done, set the ticket from ticketbox as done with remark.
```

Batch prompt:

```
Load ticketbox skill, work on tickets <ticket_id> (<title>), <ticket_id> (<title>)
Update all of the tickets as "followed" with remark before starting.
Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark.
<extra_prompt>
```

The `<extra_prompt>` line is the trimmed Home Option extra prompt; omit it when empty. Failure codes
are unchanged.

### Config

No new config keys or Home Option fields; the existing optional `extra_prompt` keeps its trimmed,
omitted-when-empty behaviour.

## Invariants

- Every ticket id in the first line appears as `<ticket_id> (<title>)`.
- Titles are used as stored, in request order, with ids deduplicated as before.
- The prompt, titles and extra prompt travel literally; no shell interpolation.
- Spawn performs no ticket mutation.

## States and failure

No state or transition changes. Existing Spawn failures and their codes remain unchanged.

## Boundaries

opencode receives the message through the same tmux environment variable and fixed launcher
command as before. Spawn is the only writer of that message; it reads the ticket rows read-only and
writes nothing to the database.

## Testing Decisions

- Test the Spawn domain service through its existing seam: a temporary SQLite database and a fake
  launcher that captures the tmux window request, asserting the exact prompt environment for single
  and batch Spawns. Prior art: the existing spawn service tests that check `TICKETBOX_PROMPT`.
- Test external behaviour only: prompt text contains each id and title in the agreed format for one
  ticket and for a batch, extra prompt handling stays unchanged, and window naming, errors and
  no-write behaviour are untouched.

## Required Skills

None — `AGENTS.md` requires `miso`.

## Acceptance Criteria

- [x] Single-ticket Spawn first line reads `Load ticketbox skill, work on ticket <ticket_id> (<title>)`.
- [x] Batch Spawn first line lists each ticket as `<ticket_id> (<title>)` in request order.
- [x] Extra prompt line and remaining instructions are unchanged, with empty extra prompt omitted.
- [x] Prompt is passed literally through the existing environment-variable launch.
- [x] `GLOSSARY.md` **Spawn** term mentions ticket ids and titles.
- [x] Spawn tests cover the single and batch title formats and pass with the full suite.

## Out of Scope

- Changing what ticket details the agent's later steps load or display.
- Changing window names, ids, extra prompt, tmux selection, or API fields.
- Adding tickets under this spec.

## Further Notes

The shipped spawn specs stay as reviewed; this change has its own record.
