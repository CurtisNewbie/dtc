**Status:** done

## Problem Statement

The desktop app and the dtc backend are separate pieces the user has to start and stop. Launching
`Dtc.app` requires starting dtc first with `appctl`, and closing the app leaves dtc running. The old
`appctl` script should go away so the desktop app owns the backend lifecycle from launch to quit.

## Solution

The macOS desktop app starts and stops its bundled dtc backend directly.

`Dtc.app` contains both the desktop binary `dtc-app` and the dtc backend binary `dtc`. On launch the
app checks `http://127.0.0.1:7788`. If dtc is already responding, the app refuses to start a second
backend and shows a local error page naming the URL; it does not spawn or kill the existing
backend. If nothing is responding, the app starts its bundled `dtc` as a child process, sends its
output through a rotating log at `~/.dtc/dtc.log`, waits for the URL to respond, then loads the UI.
Closing the app sends SIGTERM to the child, waits up to 30 seconds for graceful shutdown, then
sends SIGKILL if needed.

`appctl`, its tests, and `DTC_URL` override are removed. The build script produces `bin/dtc`,
`bin/dtc-app`, and the ad-hoc-signed `bin/Dtc.app` with both binaries inside.

## Repos

- dtc — base `main`

## User Stories

1. As the dtc user, I want launching `Dtc.app` to start the dtc backend automatically so that I do not run a second command.
2. As the dtc user, I want closing the app window to stop the dtc backend so that I do not leave a server running.
3. As the dtc user, I want the dtc binary bundled inside `Dtc.app` so that the app is one self-contained artifact.
4. As the dtc user, I want the app to refuse to start when dtc is already responding on `http://127.0.0.1:7788` so that it never spawns a conflicting second backend or kills a backend it does not own.
5. As the dtc user, I want a clear local error page when dtc is already running so that I know why the app did not start.
6. As the dtc user, I want the app to wait until the spawned backend responds before loading the UI so that I do not see a blank page during startup.
7. As the dtc user, I want a clear local error page when the spawned backend fails to start or does not become ready in time so that I know where to look.
8. As the dtc user, I want spawned dtc output written to `~/.dtc/dtc.log` so that startup failures are diagnosable.
9. As the dtc user, I want `~/.dtc/dtc.log` rotated and bounded so that logs do not grow without limit.
10. As the dtc user, I want closing the app to let dtc shut down gracefully before forcing it so that shutdown hooks and data writes complete.
11. As the dtc user, I want `appctl` removed from the repo, build, and docs so that there is only one way to run the backend.
12. As the dtc user, I want `DTC_URL` removed so that the app always uses the bundled backend URL `http://127.0.0.1:7788`.
13. As the dtc user, I want the build script to keep producing standalone `bin/dtc` and `bin/dtc-app` plus the `Dtc.app` bundle with both binaries inside.
14. As the dtc user, I want `dtc.open-url` to remain `false` by default and still be opt-in true so that backend browser launch behavior does not regress.
15. As the dtc developer, I want backend supervision tests so that spawn, readiness, refusal, failure, log rotation, and shutdown behavior are reliable.
16. As the dtc developer, I want the build-output check updated for the bundled dtc binary and absent appctl so that packaging regressions are caught.
17. As the dtc developer, I want the existing config, Go, and frontend checks to stay green.
18. As the dtc developer, I want README and AGENTS updated for the single-app workflow and no appctl references in current docs.

## Implementation Decisions

- The desktop app always uses `http://127.0.0.1:7788`; remove `DTC_URL` support.
- The app resolves `dtc` beside its own executable inside the bundle: `Dtc.app/Contents/MacOS/dtc` next to `Dtc.app/Contents/MacOS/dtc-app`.
- Launch sequence: probe `http://127.0.0.1:7788`; if any HTTP response arrives, show the already-running local error page and do not spawn. If unreachable, start the bundled `dtc` child process and poll the URL until any HTTP response arrives, the child exits, or a 10 second timeout expires.
- Polling uses a short interval and a bounded timeout. If the child exits or timeout expires, terminate the child if still running, show a local error page naming `~/.dtc/dtc.log`, and allow closing the window to quit.
- Spawn the child with stdout and stderr written through a size-rotating log writer at `~/.dtc/dtc.log`. Rotate at 10 MiB per file, keep at most 3 backup files, and delete backups older than 30 days. Create `~/.dtc` if needed.
- Window behavior stays as before except the title: native window titled `ticketbox`, initial 1200 by 800, resizable, standard macOS behavior, no custom menu or shortcuts; local error pages use document title `ticketbox`.
- On normal exit from the window event loop, if the app spawned a child that is still running, send SIGTERM, wait up to 30 seconds, then send SIGKILL if still alive and reap it. If the app did not spawn a child, do not signal any process.
- Do not auto-restart a child that exits while the app is open.
- Remove `scripts/appctl`, its shell test, its build-script copy step, and its check-script invocation. Remove current README and AGENTS references to appctl.
- Build script keeps building standalone `bin/dtc` and `bin/dtc-app`, copies both into `Dtc.app/Contents/MacOS/`, creates `Info.plist`, and ad-hoc signs the bundle as before. No `bin/appctl` output.
- Keep `dtc.open-url` default `false` and existing opt-in behavior unchanged.
- The previous shipped spec and its tickets stay untouched; this change has its own record.

## Contracts

### Data

No dtc database, table, column, payload, or ticket behavior changes. The only persistent new file is
the app-managed log at `~/.dtc/dtc.log` with its rotation backups. No new keyed store; cardinality is
N/A.

### Interfaces

Desktop app executable `dtc-app`:

| Surface | Contract |
|---|---|
| Command line | No arguments required. |
| Backend URL | Fixed `http://127.0.0.1:7788`; no environment override. |
| Bundled backend | Spawns `dtc` from the same directory as the `dtc-app` executable. |
| Window | Native macOS window, title `ticketbox`, initial size 1200 by 800, resizable. |
| Existing backend | If `http://127.0.0.1:7788` responds before spawn, show local error page naming the URL; do not spawn or kill anything. |
| Spawned backend | Start bundled `dtc`, redirect stdout and stderr to rotating `~/.dtc/dtc.log`, wait up to 10 seconds for an HTTP response. |
| Startup failure | Missing/unexecutable backend, child exit, or timeout shows local error page naming `~/.dtc/dtc.log`; child cleaned up if running. |
| Close | Closing the window or quitting sends SIGTERM to owned child, waits up to 30 seconds, then SIGKILL and reaps; unowned backend is never signalled. |

`dtc-app` environment variables: none are required by the app. `dtc.open-url` remains a dtc backend
configuration property.

Build outputs:

| Output | Contract |
|---|---|
| `bin/dtc` | Standalone backend binary. |
| `bin/dtc-app` | Standalone desktop app binary. |
| `bin/Dtc.app` | Ad-hoc-signed macOS app bundle containing `Contents/MacOS/dtc-app`, `Contents/MacOS/dtc`, and `Contents/Info.plist`. |
| `bin/appctl` | Removed; must not exist. |

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| `dtc.open-url` | bool | `true` or `false` | `false` | dtc backend | When true, dtc opens its UI URL in the default browser after the HTTP server starts. When false, dtc does not open a browser. |

Log rotation limits are fixed app behavior, not configuration keys: 10 MiB max file size, 3 max
backups, 30 day max backup age.

## Invariants

- The desktop app starts at most one backend child and only when `http://127.0.0.1:7788` was unreachable at launch.
- The app never kills or stops a backend it did not spawn.
- The app always exits after closing its window, after cleaning up any owned child.
- `Dtc.app` is self-contained with both `dtc-app` and `dtc` inside `Contents/MacOS/`.
- No current script, build output, README, or AGENTS workflow uses `appctl`.
- Log storage stays bounded by rotation limits.
- The dtc UI, API, schema, and `dtc.open-url` behavior stay unchanged.
- `bin/` stays gitignored.

## States and failure

App lifecycle: launch, probe URL, then either refuse with local already-running page, spawn child and
wait for readiness, load UI, run window loop, and on exit terminate owned child and return. There is
no auto-restart loop and no `DTC_URL` external mode.

Startup failure states: already-running probe response, missing or non-executable bundled `dtc`,
child startup error, child exits before ready, or readiness timeout after 10 seconds. Each shows a
local error page with a relevant message and allows closing the window to quit. Any child spawned by
this launch is terminated and reaped before exit.

Shutdown: owned child receives SIGTERM; app waits up to 30 seconds polling; if still alive, sends
SIGKILL and reaps. If the app refused to spawn or spawned nothing, no signal is sent. A child that
already exited is reaped without error.

## Boundaries

- **dtc child process**: the app is the sole writer for starting and stopping its own child. It reads
  readiness through HTTP GET responses on `http://127.0.0.1:7788`. The existing dtc SQLite database
  stays under `~/.dtc/dtc.db`; dtc owns its writes. When an existing server responds, app stays out
  of its lifecycle.
- **Filesystem logs**: app owns `~/.dtc/dtc.log` and its rotated backups; child writes stdout/stderr
  into that writer. Rotation keeps total files bounded.
- **macOS WebKit and bundle**: app links system WebKit through `webview_go`; bundle must be ad-hoc
  signed and contain both executables.
- **Existing dtc HTTP server**: app only probes and navigates; it does not call ticketbox APIs.

## Testing Decisions

Tests verify external behavior at public seams, not internals. Go tests use `// Seam:` headers.

- **Backend supervision seam**: Go tests exercise app backend supervision with a fake child command
  and a local HTTP test server: refuses when server already responds without spawning; spawns child
  when unreachable and waits for readiness; handles missing/non-executable binary; handles child exit
  and timeout; sends SIGTERM on shutdown, escalates to SIGKILL for a child that ignores SIGTERM, and
  reaps; log writer rotates/bounds files. GUI window behavior stays manual.
- **Build output seam**: updated shell check runs build script and verifies `bin/dtc`, `bin/dtc-app`,
  `bin/Dtc.app/Contents/MacOS/dtc-app`, `bin/Dtc.app/Contents/MacOS/dtc`, Info.plist keys, ad-hoc
  signature, and absence of `bin/appctl`, `scripts/appctl`, and `scripts/appctl-test.sh`.
- **Config seam**: existing `dtc.open-url` default/override test remains.
- **Manual GUI check**: launch `bin/Dtc.app` with port free, verify backend starts and UI loads,
  closing app stops backend; launch while a dtc is already running and verify local error page; force
  startup failure and verify error page plus `~/.dtc/dtc.log`.

## Required Skills

None beyond `AGENTS.md`, which already requires `miso` for dtc changes. Implementers load `tdd` per
the feature lane.

## Acceptance Criteria

- [x] Launching `Dtc.app` with nothing on `http://127.0.0.1:7788` starts bundled dtc, waits until the URL responds, and loads the dtc UI with no appctl.
- [x] The desktop window title is `ticketbox`.
- [x] Closing the app window stops the owned dtc backend gracefully (SIGTERM, 30 second wait, SIGKILL fallback) and the app exits.
- [x] Launching while `http://127.0.0.1:7788` already responds shows a local error page naming the URL, spawns no child, and does not signal the existing backend.
- [x] Child start failure, early exit, or 10 second readiness timeout shows a local error page naming `~/.dtc/dtc.log` and cleans up any spawned child.
- [x] Child stdout/stderr goes to `~/.dtc/dtc.log`, rotating at 10 MiB with at most 3 backups and deleting backups older than 30 days.
- [x] `DTC_URL` support is removed; the app always uses `http://127.0.0.1:7788`.
- [x] `Dtc.app` contains both `Contents/MacOS/dtc-app` and `Contents/MacOS/dtc`; build script outputs `bin/dtc`, `bin/dtc-app`, `bin/Dtc.app`, and no `bin/appctl`.
- [x] `scripts/appctl` and `scripts/appctl-test.sh` are removed, and check script, README, and AGENTS have no appctl workflow references.
- [x] `dtc.open-url` still defaults false with opt-in true working.
- [x] Backend supervision Go tests and updated build-output shell check pass through the repo check script, and existing Go/frontend checks pass.
- [x] README and AGENTS document the single-app build and launch workflow.

## Out of Scope

- Keeping `DTC_URL` or supporting a remote backend URL.
- Keeping `appctl` compatibility or a manual backend control script.
- Auto-restarting a crashed backend while the app is open.
- Adopting/attaching to an already-running backend; it is refused instead.
- Developer ID signing, notarization, DMG packaging, or Windows/Linux targets.
- Changing dtc's HTTP API, UI, database schema, or `dtc.open-url` opt-in behavior.

## Further Notes

This changes shipped behavior from the desktop-app spec in `.scratch/20261216-1753-desktop-app/`;
that earlier spec and its tickets remain frozen and are history only.
