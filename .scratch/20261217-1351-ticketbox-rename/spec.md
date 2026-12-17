**Status:** done

## Problem Statement

The product, repository, and everything built around them are still named
`dtc`, while the user is renaming the GitHub repository to `ticketbox`. The
local checkout, remote URL, Go module path, binaries, macOS app bundle, data
and log paths, configuration keys, spawned-agent environment variables,
embedded frontend globals/storage keys, and active documentation all still use
`dtc`. The existing SQLite database also stores `dtc` in ticket home values and
free text, and in the Home Option row for this repo.

The user will rename the GitHub repository. The agent must update the local
git configuration and checkout directory name at the end, keep historical
workflow records frozen, and provide SQL for the existing database for review
before running it.

## Solution

Rename all active code, build, runtime, frontend, and documentation
identifiers from `dtc` to `ticketbox` according to the mapping below. Leave
shipped specs, discussion records, and the historical ADR prose untouched. Keep
the public HTTP API and database schema unchanged. Add a reviewed, tested SQL
migration script for the legacy database; do not auto-migrate data or browser
storage in the app. After merge and cleanup, update the local `origin` URL,
move the checkout directory to `ticketbox`, repair existing sibling worktrees,
and leave their names alone.

## Repos

- dtc — base `main`

## User Stories

1. As the product owner, I want the local checkout directory and GitHub remote URL renamed to `ticketbox`, so the repository identity matches the new name.
2. As a Go developer, I want the module and import path to be `github.com/CurtisNewbie/ticketbox`, so all code builds under the new module identity.
3. As a user, I want built binaries named `bin/ticketbox` and `bin/ticketbox-app`, so CLI and desktop artifacts use the new product name.
4. As a macOS user, I want the desktop app bundle named `bin/Ticketbox.app` with executable `ticketbox-app`, bundle identifier `com.curtisnewbie.ticketbox`, and bundle name `Ticketbox`, so macOS shows and identifies the renamed app.
5. As a user, I want desktop supervisor messages, error pages, C/Objective-C symbols, log prefixes, and logs to use `ticketbox`, so no active runtime surface still says `dtc`.
6. As a user, I want my data stored at `~/.ticketbox/ticketbox.db` and logs at `~/.ticketbox/ticketbox.log`, so runtime paths match the new name.
7. As a user, I want the app to start cleanly at the new data path without reading or silently migrating `~/.dtc/dtc.db`, so the no-auto-migration decision is honored.
8. As a user, I want the configuration key `ticketbox.open-url` with env override `MISO_TICKETBOX_OPEN_URL` and default `false`, so the open-after-start switch uses the new name.
9. As an agent launcher, I want spawned agent commands to use `TICKETBOX_OPENCODE`, `TICKETBOX_SESSION_ID`, and `TICKETBOX_PROMPT`, so spawned processes inherit the renamed contract.
10. As a frontend user, I want the embedded UI global renamed to `TicketboxTicketLogic` and all browser storage keys prefixed `ticketbox.`, so frontend state uses the new namespace.
11. As a user, I want active documentation, README, glossary title, agent rules, skill text, and config comments updated to `ticketbox`, so current docs describe the current product.
12. As a maintainer, I want shipped `.scratch` specs and tickets, `doc/discussions` records, and the historical ADR prose left untouched, so frozen history stays as reviewed.
13. As a user, I want a reviewed SQL script that updates legacy `ticket.home` values from `dtc` to `ticketbox`, rewrites `dtc` mentions in ticket text and Home Option rows, and updates draft payloads if present, so existing data follows the rename.
14. As a user, I want the SQL script tested on a temporary fixture DB and run against the legacy live DB only after I explicitly approve it, so I control the data change.
15. As a user, I want README instructions for manually moving `~/.dtc/dtc.db` to the new path, because the app does not auto-migrate.
16. As a developer, I want generated API documentation and registration regenerated with app name `ticketbox` while all HTTP endpoints stay at their existing paths, so clients keep working.
17. As a developer, I want build, install, Go, frontend, and migration tests updated and green under the new identity, so regressions back to `dtc` fail loudly.
18. As a user, I want the local `origin` URL updated to `git@github.com:CurtisNewbie/ticketbox.git`, the checkout moved to `/Users/photon/dev/git/ticketbox`, and existing sibling worktrees repaired with their names left intact, after I have renamed the GitHub repo and the work is merged.

## Implementation Decisions

- **Canonical rename mapping:**
  - Repository/remote: `dtc` → `ticketbox`; origin `git@github.com:CurtisNewbie/dtc.git` → `git@github.com:CurtisNewbie/ticketbox.git`.
  - Go module: `github.com/CurtisNewbie/dtc` → `github.com/CurtisNewbie/ticketbox`.
  - Backend binary: `bin/dtc` → `bin/ticketbox`.
  - Desktop command/binary: `cmd/dtc-app`, `bin/dtc-app`, `CFBundleExecutable` → `cmd/ticketbox-app`, `bin/ticketbox-app`, `ticketbox-app`.
  - macOS bundle: `bin/Dtc.app` → `bin/Ticketbox.app`; `CFBundleName` = `Ticketbox`; `CFBundleIdentifier` = `com.curtisnewbie.ticketbox`.
  - Desktop C/Objective-C symbols: `dtcInstallMainMenu` → `ticketboxInstallMainMenu`, `dtcAddEditMenuItem` → `ticketboxAddEditMenuItem`, `dtcAddEditMenuSeparator` → `ticketboxAddEditMenuSeparator`, `dtcOnWillTerminate` → `ticketboxOnWillTerminate`, `DtcTerminationObserver` → `TicketboxTerminationObserver`.
  - Miso app name: `dtc` → `ticketbox`; generated API examples use `/ticketbox/...` and dyn-client app name `ticketbox`; HTTP route paths and port stay unchanged.
  - Config prop: `dtc.open-url` → `ticketbox.open-url`; default `false`; env override `MISO_TICKETBOX_OPEN_URL`.
  - Data and logs: `~/.dtc` → `~/.ticketbox`; `dtc.db` → `ticketbox.db`; `dtc.log` → `ticketbox.log`; rotated log backup prefix follows `ticketbox`.
  - Spawn contract: `DTC_OPENCODE`, `DTC_SESSION_ID`, `DTC_PROMPT` → `TICKETBOX_OPENCODE`, `TICKETBOX_SESSION_ID`, `TICKETBOX_PROMPT`; command text uses the new names.
  - Frontend: `DtcTicketLogic` → `TicketboxTicketLogic` everywhere in embedded HTML/JS; localStorage keys `dtc.theme`, `dtc.ticket-edit.*`, `dtc.ticket-edit-del`, `dtc.new-ticket-edit.*`, `dtc.new-ticket-edit-del`, `dtc.draft.new`, `dtc.draft.ticket.*` → the same keys with `ticketbox.` prefix.
  - Desktop messages/log labels: `dtc-app` and `dtc` process/error text → `ticketbox-app` / `ticketbox`; already-renamed title `ticketbox`/`Ticket Box` stays.
  - Git ignore entry for the root binary `/dtc` → `/ticketbox`.
- **Frozen history:** leave `.scratch/**` shipped specs/tickets, `doc/discussions/**`, and the prose mention in `doc/adr/0001-gorm-automigrate-schema.md` untouched. Update only active docs, glossary title, skill text, agent rules, README, and config comments.
- **No auto-migration:** the app only resolves `~/.ticketbox/ticketbox.db` and `~/.ticketbox/ticketbox.log`. It never reads, creates, copies, or deletes `~/.dtc` or `dtc.db`. README documents the manual move of the legacy DB.
- **SQL migration script:** a committed SQL script in the scripts directory, wrapped in a transaction, idempotent, with no schema changes:
  - `ticket.home`: rows where `lower(trim(home)) = 'dtc'` become `ticketbox`; other homes untouched.
  - `ticket` columns `title`, `description`, `followed_remark`, `done_remark`, `comments`: replace literal `dtc` → `ticketbox`, `Dtc` → `Ticketbox`, `DTC` → `TICKETBOX` across all rows, including closed/deleted rows. Live occurrences are repo/product identifiers (paths, app names, env vars), so literal replacement is intended.
  - `home_option` columns `name`, `name_folded`, `absolute_path`, `extra_prompt`: same case-preserving replacements; `name_folded` equals lowercase of the replaced name.
  - `ticket_edit.payload` and `new_ticket_edit.payload`: same replacements if any rows exist (none in the live DB today).
  - The script runs in one transaction; rerunning it is a no-op. The legacy live DB is updated only after explicit user review and approval; orchestrator owns execution, not app code.
- **Repo move ordering:** after GitHub rename, merge, squash, and integration-worktree cleanup, update local `origin` URL, move `/Users/photon/dev/git/dtc` to `/Users/photon/dev/git/ticketbox`, run `git worktree repair` for existing sibling worktrees `dtc-dark-mode-integration` and `dtc-prototype-edit-field-diff`, and leave those worktree directories and branches named as they are. Verify `git worktree list` resolves.
- **Orchestration/cache/locking:** no new runtime orchestration, cache, lock, or self-healing path is introduced; this is a mechanical identity rename plus a standalone reviewed SQL script. No app code runs the SQL.
- **Tests and fixtures:** update all active Go tests, shell scripts, and frontend test fixtures from `dtc` to `ticketbox` (case-insensitivity tests use `ticketbox`/`TICKETBOX`). Regenerate misoapi output after changing the module path and app name.

## Contracts

### Data

No schema changes. Existing SQLite tables and column types stay as defined by GORM AutoMigrate. The SQL script updates rows as follows:

| Table | Columns | Rule | Cardinality |
|---|---|---|---|
| `ticket` | `home` | `lower(trim(home)) = 'dtc'` → `ticketbox` | Many ticket rows may share home `dtc` (24 live); each row updated independently |
| `ticket` | `title`, `description`, `followed_remark`, `done_remark`, `comments` | Literal replacements `dtc` → `ticketbox`, `Dtc` → `Ticketbox`, `DTC` → `TICKETBOX` | One value per ticket row; many rows affected |
| `home_option` | `name`, `name_folded`, `absolute_path`, `extra_prompt` | Same literal replacements; `name_folded` equals lowercase of replaced `name` | One row per Home Option; matches by row identity |
| `ticket_edit`, `new_ticket_edit` | `payload` | Same literal replacements in JSON text | Zero rows live; update all existing rows if any |

Uniqueness and keys are unchanged; no index or uniqueness rule is added. Home values other than exact `dtc` (case-insensitive, trimmed) are untouched. Deleted and closed ticket rows are included. Ticket images and unrelated tables are untouched.

### Interfaces

No HTTP endpoint, route path, port, request/response field, or failure code changes. The miso application identity changes to `ticketbox`, which changes generated API documentation examples (`/ticketbox/...` and dyn-client app name `ticketbox`) but not server routes. Built artifact contract: backend binary `ticketbox`, desktop binary `ticketbox-app`, app bundle `Ticketbox.app`, bundle executable `ticketbox-app`, bundle identifier `com.curtisnewbie.ticketbox`, bundle name `Ticketbox`.

### Config

| Key / surface | Type | Domain / default | Effect |
|---|---|---|---|
| `ticketbox.open-url` (env `MISO_TICKETBOX_OPEN_URL`) | bool | default `false` | Replaces `dtc.open-url`; controls opening the URL after launch |
| SQLite file path | path | `~/.ticketbox/ticketbox.db` | New data location; no fallback to legacy path |
| Desktop log path | path | `~/.ticketbox/ticketbox.log` | New log location and rotated backup prefix |
| Spawn env | strings | `TICKETBOX_OPENCODE`, `TICKETBOX_SESSION_ID`, `TICKETBOX_PROMPT` | Passed to spawned agent command; old `DTC_*` names gone |
| Browser storage keys | string prefixes | `ticketbox.theme`, `ticketbox.ticket-edit.*`, `ticketbox.ticket-edit-del`, `ticketbox.new-ticket-edit.*`, `ticketbox.new-ticket-edit-del`, `ticketbox.draft.new`, `ticketbox.draft.ticket.*` | Frontend persistence namespace; no old-key migration |

## Invariants

- No active code, runtime path, config key, env var, frontend global/storage key, build artifact, app bundle, or active documentation uses the old `dtc` identity; exceptions are frozen historical records, the migration script/test data, README manual-move instructions, and unrelated hash substrings.
- Public HTTP endpoints remain at the same host, port, and paths.
- The app never reads, creates, copies, or deletes `~/.dtc` or `dtc.db`; it starts a fresh DB at the new path if none exists.
- Frozen `.scratch/**` shipped specs/tickets, `doc/discussions/**`, and the historical ADR prose stay unchanged.
- The SQL script is idempotent, transactional, case-preserving, schema-stable, and runs only after explicit user approval.
- Sibling worktrees `dtc-dark-mode-integration` and `dtc-prototype-edit-field-diff` keep their names and branches; only their links are repaired after the checkout move.

## States and failure

- Rename has no runtime state machine; statuses and ticket transitions are unchanged.
- SQL script runs in one transaction: any statement failure rolls back and leaves the legacy DB unchanged. Rerunning after success is a no-op.
- Live SQL execution is an offline reviewed operation owned by the orchestrator, not app code; if the user declines or a failure occurs, the legacy DB stays as-is and the app still uses the new empty data path.
- Repo directory move and remote URL update happen after GitHub rename, merge, and cleanup. If the GitHub rename has not happened when the local update is due, pause and ask the user; do not guess another remote.
- After moving the checkout, `git worktree repair` must make existing sibling worktrees resolve; if repair fails, report exact `git worktree list` output and ask before touching those worktrees.

## Boundaries

- **GitHub remote:** the user renames `CurtisNewbie/dtc` to `CurtisNewbie/ticketbox`; the agent only updates local `origin` URL afterward. No network push is required by this spec; fetch/push may fail until the user completes the GitHub rename.
- **Legacy SQLite DB at `~/.dtc/dtc.db`:** owned by the user's existing app data; read/updated only by the reviewed SQL script after approval, not by app code. The user moves it manually to `~/.ticketbox/ticketbox.db` if desired; README documents the steps. New app does not depend on the legacy file.
- **Sibling worktrees `dtc-dark-mode-integration` and `dtc-prototype-edit-field-diff`:** not owned by this run; never edit their files or branches. After main checkout move, repair their git links only.
- **GitHub UI / GitHub repository rename:** external manual step owned by the user; agent waits for user action before finalizing local remote config.

## Testing Decisions

Good tests observe externally visible behavior at existing seams, not private implementation details. Rename behavior is pinned by expectations that fail when an old identifier is still returned or built.

Proposed seams (to confirm with the user before implementation):
- **Go config/launcher seams:** existing tests for SQLite path resolution, `ticketbox.open-url` default/override, and spawned-agent env vars/command; expectations updated first, red against old code, green after rename.
- **Build/install shell seams:** existing build-app and install test scripts assert `bin/ticketbox`, `bin/ticketbox-app`, `bin/Ticketbox.app`, plist values, and installed bundle paths.
- **Generated API drift:** misoapi regeneration check covers app name `ticketbox` in generated docs and registration.
- **Frontend seam:** existing embedded-script syntax checks and state-logic tests; add a small browser-global assertion in the frontend node test that loading `ticket-logic.js` without CommonJS exposes `TicketboxTicketLogic` and not `DtcTicketLogic`; browser smoke verifies theme and draft storage use `ticketbox.*` keys.
- **SQL migration seam:** add a scenario test script over a temporary SQLite fixture DB with `dtc` home/text/home-option/draft rows and unrelated rows; assert all intended replacements, untouched non-dtc rows, schema unchanged, and second run idempotent. Wire it into `scripts/check.sh`. Dry-run against a temporary copy of the live DB before the user-approved live run.

## Required Skills

- `miso` — web/server, config prop, sqlite path, misoapi generation.
- `tdd` — red-green implementation at the agreed seams.
- `code-review` — review before merge.

## Acceptance Criteria

- [x] Go module path is `github.com/CurtisNewbie/ticketbox` and all internal imports use it.
- [x] Build produces `bin/ticketbox`, `bin/ticketbox-app`, and `bin/Ticketbox.app`; plist values match the mapping; install script installs `Ticketbox.app`.
- [x] Miso app name is `ticketbox`; generated API docs/registration are regenerated and drift-clean; public HTTP endpoints and port remain unchanged.
- [x] Config prop `ticketbox.open-url` defaults to `false` and accepts `MISO_TICKETBOX_OPEN_URL`; SQLite resolves `~/.ticketbox/ticketbox.db`; desktop log resolves `~/.ticketbox/ticketbox.log`.
- [x] Spawned-agent command uses `TICKETBOX_OPENCODE`, `TICKETBOX_SESSION_ID`, `TICKETBOX_PROMPT`; no `DTC_*` runtime env names remain.
- [x] Embedded frontend uses `TicketboxTicketLogic` and `ticketbox.*` storage keys; no active `DtcTicketLogic` or `dtc.*` keys remain.
- [x] Active docs, README, GLOSSARY title, agent rules, skill text, and config comments use `ticketbox` and document the manual DB move; frozen `.scratch`, `doc/discussions`, and historical ADR text remain untouched.
- [x] SQL migration script exists, is tested on a temp fixture DB, passes its scenario test, and is idempotent with no schema changes.
- [x] Full `scripts/check.sh` passes in the integration worktree, including build/install tests, misoapi drift, frontend checks, and SQL migration test; browser verification confirms the embedded UI works after the frontend rename.

## Out of Scope

- Performing the GitHub repository rename itself; the user does that.
- Auto-migrating `~/.dtc`, `~/.dtc/dtc.db`, old logs, or browser localStorage.
- Deleting old build artifacts, old binaries, old logs, or the legacy data directory.
- Rewriting frozen shipped `.scratch` specs/tickets, `doc/discussions/**`, or historical ADR prose.
- Renaming other repositories or Home Option rows that are not `dtc`.

## Further Notes

- The SQL rewrite applies to all ticket text per the chosen scope, so the ticket for this task becomes `ticketbox repo rename to ticketbox` in its title when the live DB script runs; the user reviews the SQL before execution.
- `misoapi` must be available when running `scripts/check.sh` to regenerate `internal/web/misoapi_generated.go` and `doc/api.md`; the drift check otherwise skips.
- Post-merge and user-gated operational steps (owned by the orchestrator, not branch acceptance): after handover approval, squash the integration branch into `main`; after explicit user review and approval of `scripts/rename-dtc-to-ticketbox.sql`, run it against the legacy `~/.dtc/dtc.db` (dry-run verified: 24 `dtc` homes, all ticket text and 1 Home Option updated, schema unchanged, idempotent); after the user renames the GitHub repo, update local origin to `git@github.com:CurtisNewbie/ticketbox.git`, move the checkout to `/Users/photon/dev/git/ticketbox`, and repair existing sibling worktrees with unchanged names/branches; verify and then mark the dtc ticket done.
