# Define macOS packaging, install layout, and appctl integration

Type: grilling
Blocked by: 02
Status: closed
Owner: orchestrator

## Question

Decide how the desktop app is built, packaged, installed, and launched on macOS relative to the
dtc backend: raw binary vs `.app` bundle, Info.plist/icon/minimum macOS version, signing scope,
where the app and `appctl` script live, how `appctl` starts dtc with `dtc.open-url` disabled, and
what build targets or scripts the repo ships.

## Resolution

- Build produces a plain `dtc-app` binary and a `Dtc.app` bundle.
- Outputs live under gitignored `bin/` in the dtc repo: `bin/dtc`, `bin/dtc-app`, `bin/Dtc.app`,
  and `bin/appctl` beside the dtc binary.
- Packaging is local-only: ad-hoc signed `.app` bundle, default SDK minimum macOS version, no
  Developer ID signing or notarization.
- `appctl` follows the miso deployment pattern (start/stop/restart/status, pidfile, logs beside
  binary); `dtc.open-url` defaults to `false` so dtc does not open Chrome while kept alive.

