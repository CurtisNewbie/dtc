# 01: App owns dtc backend lifecycle

**What to build:** The desktop app spawns its sibling bundled `dtc` binary on launch when
`http://127.0.0.1:7788` is unreachable, waits for readiness, routes child output through a rotating
`~/.dtc/dtc.log`, refuses when a backend already responds, and terminates its child on window close.
`DTC_URL` is removed.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] App uses fixed `http://127.0.0.1:7788`; `DTC_URL` env support is removed.
- [x] Window title is `ticketbox`; local error pages use document title `ticketbox`.
- [x] When URL already responds, app shows local error page naming URL and does not spawn or signal anything.
- [x] When URL is unreachable, app spawns sibling `dtc`, waits up to 10 seconds for HTTP readiness, and loads UI or shows local error page naming `~/.dtc/dtc.log` on missing binary, child exit, or timeout.
- [x] Child stdout/stderr goes to `~/.dtc/dtc.log` with rotation at 10 MiB, max 3 backups, max 30 day age; `~/.dtc` created if needed.
- [x] Closing app sends SIGTERM to owned child, waits up to 30 seconds, SIGKILLs if still alive, and reaps; unowned backend untouched.
- [x] Backend supervision Go tests at the confirmed seam cover refusal, spawn/readiness, missing binary, child exit, timeout, log rotation bounds, graceful SIGTERM, and SIGKILL escalation.
- [x] Existing config and Go tests still pass.
