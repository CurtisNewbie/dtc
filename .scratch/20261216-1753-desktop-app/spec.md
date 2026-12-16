**Status:** done

## Problem Statement

The dtc UI is currently served at `http://127.0.0.1:7788` as a webpage and opened in Chrome. I want
to open and use that UI as a native macOS app without Electron, keeping vanilla JavaScript and HTML
on the frontend and the existing Go dtc binary as the separate backend. The dtc backend should be
kept running by a script instead of relying on a browser tab or a manually started process.

## Solution

Add a lightweight macOS desktop shell that opens the existing dtc UI in a native WebKit window,
and a backend control script that keeps the dtc binary running in the background.

The shell is a small Go program built with `github.com/webview/webview_go` pinned to commit
`6173450d4dd61511002d897d55e4d0b6e75aeb96`. It loads `http://127.0.0.1:7788` by default, or the URL
from `DTC_URL`, in a resizable window titled `dtc` with an initial size of 1200 by 800. Closing the
window quits the app. The app does not start or stop dtc; if dtc is unreachable at launch, the app
shows a minimal local error page with startup instructions and a Retry link.

The dtc backend stops opening Chrome by default by changing `dtc.open-url` to default to `false`.
A miso-style `appctl` script starts, stops, restarts, and reports dtc status using a pidfile and log
beside the dtc binary. A build script produces the backend binary, the desktop app binary, the
ad-hoc-signed `Dtc.app` bundle, and `appctl` under a gitignored `bin/` directory in the repo.

## Repos

- dtc — base `main`

## User Stories

1. As the dtc user, I want to open the dtc UI in a native macOS window so that I do not need Chrome.
2. As the dtc user, I want the desktop app to load the existing dtc server URL so that the frontend and backend remain separate.
3. As the dtc user, I want the desktop app to default to `http://127.0.0.1:7788` so that it works without configuration.
4. As the dtc user, I want to set `DTC_URL` to point the desktop app at another dtc server port or URL.
5. As the dtc user, I want the window titled `dtc` and initially 1200 by 800 so that the app is easy to recognize and use.
6. As the dtc user, I want to resize the window so that I can fit the ticket list to my screen.
7. As the dtc user, I want closing the window to quit the desktop app so that I can close it like a normal macOS app.
8. As the dtc user, I want closing the desktop app to leave the dtc backend running so that the server stays available for agents and later app launches.
9. As the dtc user, I want dtc to stop opening Chrome on startup by default so that Chrome does not launch whenever the backend restarts.
10. As the dtc user, I want to opt back into browser launch by setting `dtc.open-url` to true when I need the browser UI.
11. As the dtc user, I want a minimal local error page when dtc is not running at launch so that I know to start the backend, with a Retry link to load the UI.
12. As the dtc user, I want `appctl start` to run dtc in the background with its log recorded so that dtc stays up after my terminal closes.
13. As the dtc user, I want `appctl status` to tell me whether dtc is running so that I can check the backend.
14. As the dtc user, I want `appctl stop` to terminate dtc gracefully and force kill only after a grace period so that shutdown hooks can run.
15. As the dtc user, I want `appctl restart` to stop and start dtc so that I can apply a new binary.
16. As the dtc user, I want `appctl` to reject duplicate starts and stale pidfiles so that it does not run two dtc processes or kill an unrelated process.
17. As the dtc user, I want a build script that produces `bin/dtc`, `bin/dtc-app`, `bin/Dtc.app`, and `bin/appctl` so that I can build the desktop app and backend together.
18. As the dtc user, I want `Dtc.app` to have a valid macOS app bundle and ad-hoc signature so that it launches normally from Finder or Spotlight on this machine.
19. As the dtc user, I want the desktop app build outputs under gitignored `bin/` so that build artifacts are never committed.
20. As the dtc user, I want the build to require no Electron or bundled Chromium so that the app stays lightweight.
21. As the dtc developer, I want config and script tests so that the default browser behavior and backend lifecycle remain reliable.
22. As the dtc developer, I want the existing tests and frontend checks to stay green so that the web UI and API behavior are not disrupted.
23. As the dtc developer, I want README instructions for building, starting dtc with `appctl`, and launching the desktop app so that the workflow is discoverable.

## Implementation Decisions

- Use `github.com/webview/webview_go` pinned to commit `6173450d4dd61511002d897d55e4d0b6e75aeb96`. The app is a separate Go main program in the repo, not part of the dtc HTTP server binary.
- The desktop app loads the URL from `DTC_URL`; when `DTC_URL` is unset or empty, it loads `http://127.0.0.1:7788`.
- The desktop app uses a normal native window with title `dtc`, initial size 1200 by 800, resize enabled, and no fixed-size hint.
- Closing the window quits the desktop app. The app has no custom menu or custom shortcuts; standard macOS behavior applies.
- The desktop app does not embed, start, stop, or monitor the dtc backend. At launch it checks the URL once with a short HTTP GET; if the URL responds, it navigates there. If the URL is unreachable, it shows a minimal local HTML error page saying dtc is not running at the URL, how to start it with `bin/appctl start`, and a Retry link to the URL. If dtc drops after the UI has loaded, WebKit's normal failure behavior applies.
- Change the dtc backend property `dtc.open-url` to default to `false`; setting it to `true` still opens the UI URL in the browser on startup.
- Add a miso-style `appctl` script with subcommands `start`, `stop`, `restart`, and `status`. It places the pidfile and output log beside the dtc binary, checks process identity to avoid stale pidfile mistakes, rejects duplicate starts, runs dtc detached, sends SIGTERM on stop, and escalates to SIGKILL after `GRACE_SEC`.
- The build script builds both `dtc` and `dtc-app` into gitignored `bin/`, copies `appctl` into `bin/`, creates `Dtc.app` with the standard bundle layout and `Info.plist`, and applies ad-hoc signing with `codesign --force --deep --sign -`.
- `Dtc.app` bundle metadata uses package type `APPL`, executable `dtc-app`, identifier `com.curtisnewbie.dtc`, name `dtc`, short version `0.0.0`, and high-resolution support enabled. No custom icon is added.
- Packaging is local-only. Do not add Developer ID signing, notarization, DMG, or distribution steps. Leave the binary minimum macOS version at the local SDK default.
- README gets the build, backend start, and app launch instructions. The existing dtc UI and HTTP API stay unchanged.

## Contracts

### Data

No new tables, columns, JSON payloads, or persisted rows are introduced. The dtc SQLite schema is
unchanged. There is no new keyed data store; cardinality is N/A.

### Interfaces

Desktop app executable `dtc-app`:

| Surface | Contract |
|---|---|
| Command line | No arguments required. |
| Environment `DTC_URL` | URL to load. Unset or empty means `http://127.0.0.1:7788`. |
| Window | Native macOS window, title `dtc`, initial size 1200 by 800, resizable. |
| Close | Closing the window terminates the app process normally. |
| Backend down at launch | One short HTTP GET probe; on no response, a minimal local HTML page says dtc is not running at the URL, how to start it with `bin/appctl start`, and shows a Retry link to the URL. No polling or auto-retry. |

`appctl` script commands:

| Command | Contract |
|---|---|
| `start` | Refuse with nonzero status if dtc is already running. Remove stale pidfile. Fail nonzero if binary is missing or not executable. Start dtc detached, write pidfile, and confirm it is alive. On failure, show tail of log and remove pidfile. Exit 0 on success. |
| `stop` | If no pidfile, exit 0. If pidfile is stale, remove it and exit 0. Send SIGTERM, wait up to `GRACE_SEC`, send SIGKILL if still alive, remove pidfile. Exit 0 when stopped; nonzero if forced kill was required. |
| `restart` | Run stop, ignoring stop failure, then start. Return start's exit status. |
| `status` | Exit 0 and say running when pidfile names a live dtc process; otherwise exit nonzero and say not running. |
| unknown or missing command | Print usage and exit 2. |

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| `dtc.open-url` | bool | `true` or `false` | `false` | dtc backend | When true, dtc opens its UI URL in the default browser after the HTTP server starts. When false, dtc does not open a browser. |
| `DTC_URL` | string | URL or empty | `http://127.0.0.1:7788` | desktop app | URL the desktop window loads; empty or unset uses the default. |
| `GRACE_SEC` | integer seconds | positive integer | `30` | `appctl` script | Seconds to wait after SIGTERM before sending SIGKILL and reporting failure. |

## Invariants

- The desktop app never starts, stops, restarts, or manages the dtc backend.
- The desktop app loads the UI over HTTP from dtc; it does not bundle a copy of the frontend.
- The desktop app uses the macOS system WebKit through `webview_go`; no Electron or Chromium runtime is linked or bundled.
- Closing the app window quits only the desktop app; a running dtc process is unaffected.
- The dtc backend's UI, API, database schema, and ticket behavior remain unchanged; only the `dtc.open-url` default changes.
- The build outputs under `bin/` are gitignored and never committed.

## States and failure

Desktop app lifecycle: launch, create the window, probe the URL once, navigate to the URL or show
the minimal local error page, remain open while the window exists, and exit when the window closes.
The error page has a Retry link but no polling, auto-retry loop, or waiting screen. If dtc drops
after the UI has loaded, WebKit's normal failure behavior applies; the user starts dtc and retries
or relaunches the app.

Backend process lifecycle: not running or running, tracked by pidfile with process identity and
zombie checks. `start` moves not running to running; `stop` moves running to not running; `restart`
runs stop then start. A stale pidfile is cleaned up rather than treated as running. Failure to start
is reported with the tail of the log and leaves no pidfile.

Orchestration: the build script owns creating binaries, bundle, and copied script under `bin/`.
`appctl` owns dtc process lifecycle and its pidfile/log. The desktop app owns only window creation
and navigation. There is no lock or cache beyond the pidfile guard in `appctl`.

## Boundaries

- **dtc backend HTTP server**: dtc writes tickets and serves the UI on loopback; the desktop app only
  probes, navigates, and renders it. No auth exists; `appctl` does not call the API. When dtc is down
  at launch, the app shows its minimal local error page with a Retry link. Ordering and idempotency
  are N/A because the app only reads pages and sends the UI's own requests.
- **macOS WebKit and toolchain**: the app links the system WebKit framework and builds with cgo and
  Xcode Command Line Tools. No other runtime ships with the app.
- **Filesystem artifacts**: the build script writes build outputs under `bin/`; `appctl` writes
  pidfile and log beside the dtc binary. Concurrent starts are guarded only by the pidfile identity
  check.

## Testing Decisions

Tests verify external behavior through public interfaces, not internals. Go tests follow the repo's
existing package test conventions, including the `// Seam:` comment at the top of each test file.

- **Config seam**: a Go test in the config package verifies the default value of `dtc.open-url` is
  false and that an explicit true value still reads as true. Prior art is the existing config
  package tests. This catches a wrong default but does not verify browser launch itself.
- **`appctl` CLI seam**: a shell test runs a copy of `appctl` in a temporary directory against a
  fake `dtc` executable and verifies start, status, stop, restart, duplicate start refusal, stale
  pidfile cleanup, missing binary failure, and invalid usage exit status, including pidfile and log
  creation. It is run from the repo check script. This catches lifecycle and process-identity
  mistakes but does not test a real dtc binary or port conflicts.
- **Build output seam**: a shell check runs the build script and verifies `bin/dtc`, `bin/dtc-app`,
  executable `bin/appctl`, `bin/Dtc.app/Contents/MacOS/dtc-app`, required `Info.plist` keys, and an
  ad-hoc signature from `codesign --verify`. It is run from the repo check script. This catches
  missing or malformed packaging artifacts but does not open the GUI.
- **Manual GUI check**: with dtc running, launch the app and verify the window title, size, loaded
  UI, close-to-quit behavior, and with dtc down at launch verify the minimal local error page and
  Retry link. This is not automated.

## Required Skills

None beyond `AGENTS.md`, which already requires `miso` for dtc changes. Implementers load `tdd` per
the feature lane.

## Acceptance Criteria

- [x] A native macOS window opens the dtc UI from `http://127.0.0.1:7788` by default in a separate desktop app built with `webview/webview_go`.
- [x] Setting `DTC_URL` changes the URL loaded by the desktop app; empty or unset uses `http://127.0.0.1:7788`.
- [x] The window is titled `dtc`, starts at 1200 by 800, is resizable, and has no custom menu or shortcuts.
- [x] Closing the window quits the desktop app and does not stop the dtc backend.
- [x] Starting the app while dtc is down shows a minimal local error page naming the URL with a `bin/appctl start` hint and a Retry link.
- [x] The dtc backend default for `dtc.open-url` is `false`, and setting it to `true` still opens the UI in the browser.
- [x] An `appctl` script supports start, stop, restart, and status with pidfile and log beside the dtc binary, rejecting duplicate starts and handling stale pidfiles.
- [x] A build script produces `bin/dtc`, `bin/dtc-app`, ad-hoc-signed `bin/Dtc.app`, and `bin/appctl`, and `bin/` is gitignored.
- [x] Config, `appctl`, and build-output tests exist and pass through the repo check script, and existing Go and frontend checks still pass.
- [x] README documents building the artifacts, starting dtc with `appctl`, and launching the desktop app.

## Out of Scope

- Windows and Linux desktop targets.
- Electron or bundled Chromium runtimes.
- Starting, stopping, or supervising dtc from the desktop app.
- Polling, auto-retry loops, or a styled error experience beyond the minimal local launch error page.
- Custom app icons, menus, keyboard shortcuts, or developer tools access.
- Developer ID signing, notarization, DMG packaging, or Mac App Store distribution.

## Further Notes

The wayfinding topic and research that led to this spec are kept as provenance under
`doc/discussions/desktop-app/`; they are optional context and not required reading to implement the
spec.
