# 04: Add reviewed SQL migration script

**What to build:** Add an idempotent, transactional SQL migration script and a scenario test over a temporary SQLite fixture DB, according to spec §Implementation Decisions. The script rewrites legacy `dtc` ticket homes, all target ticket text columns, Home Option rows, and any draft payload rows using case-preserving replacements, with no schema changes. Wire the scenario test into `scripts/check.sh`; do not auto-migrate data in app code.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] SQL migration script exists in the scripts directory, runs in one transaction, changes only the settled columns, and is idempotent.
- [x] Scenario test over a temp SQLite fixture covers ticket home/text, Home Option, draft payload, untouched rows, schema unchanged, and second-run no-op; passes and is wired into `scripts/check.sh`.
- [x] Dry-run against a temporary copy of the live DB is verified before the user-approved live run.
- [x] Live `~/.dtc/dtc.db` remains untouched until explicit user review and approval; reviewed SQL run command is handed over in README/handover.
