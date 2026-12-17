# 03: Update active docs for ticketbox rename

**What to build:** Update all active repository documentation from `dtc` to `ticketbox` according to spec §Implementation Decisions, including README, AGENTS.md, GLOSSARY title, agent code-review rules, ticketbox skill text, and config comments. Document the manual move of `~/.dtc/dtc.db` to `~/.ticketbox/ticketbox.db`. Frozen shipped specs, discussion records, and historical ADR prose stay untouched.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Active docs, README, GLOSSARY title, agent rules, skill text, and config comments use `ticketbox` names and paths.
- [x] README documents the manual legacy DB move and no-auto-migration behavior.
- [x] Frozen `.scratch/**` shipped specs/tickets, `doc/discussions/**`, and historical ADR prose are unchanged.
