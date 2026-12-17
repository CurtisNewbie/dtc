# 01: Rename backend runtime, module and desktop app

**What to build:** Rename the Go module, backend runtime identity, desktop app and build/test surface from `dtc` to `ticketbox` according to spec §Implementation Decisions. The built backend runs as `bin/ticketbox`, the desktop app builds as `bin/Ticketbox.app` with `bin/ticketbox-app`, uses the new bundle/plist values, data/log paths, config key, spawn env names, and desktop symbols/messages. Generated API docs use app name `ticketbox` while HTTP endpoints stay unchanged.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Go module and all internal imports use `github.com/CurtisNewbie/ticketbox`.
- [x] Build produces `bin/ticketbox`, `bin/ticketbox-app`, and `bin/Ticketbox.app`; plist values match the mapping; install script installs `Ticketbox.app`.
- [x] Miso app name is `ticketbox`; generated API docs/registration are regenerated and drift-clean; public HTTP endpoints and port remain unchanged.
- [x] Config prop `ticketbox.open-url` defaults to `false` and accepts `MISO_TICKETBOX_OPEN_URL`; SQLite resolves `~/.ticketbox/ticketbox.db`; desktop log resolves `~/.ticketbox/ticketbox.log`.
- [x] Spawned-agent command uses `TICKETBOX_OPENCODE`, `TICKETBOX_SESSION_ID`, `TICKETBOX_PROMPT`; no `DTC_*` runtime env names remain.
- [x] Desktop supervisor messages, error text, log prefixes, C/Objective-C symbols, config comments, and gitignore binary entry use `ticketbox`.
- [x] Go tests and build/install shell tests pass with updated expectations.
