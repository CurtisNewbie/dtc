# 02: Rename frontend browser identifiers

**What to build:** Rename the embedded frontend browser global from `DtcTicketLogic` to `TicketboxTicketLogic` and all browser localStorage keys from the `dtc.*` prefixes to `ticketbox.*` according to spec §Implementation Decisions. The embedded UI continues to work and its frontend tests pass.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Embedded HTML and JS use only `TicketboxTicketLogic`; no `DtcTicketLogic` remains.
- [x] Theme, edit-draft, new-ticket draft, and stale-draft cleanup localStorage keys use the `ticketbox.` prefix.
- [x] Frontend test fixtures and the new browser-global assertion pass; no-active-`dtc` frontend check passes.
- [x] Browser smoke verifies the UI loads and theme/draft behavior works with the renamed keys.
