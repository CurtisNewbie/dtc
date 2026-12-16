Status: decided-yes

## Destination

A spec under `.scratch/` for a macOS-only desktop app that hosts the dtc UI in a native window
using vanilla HTML/JS and a Go desktop framework (no Electron), while the dtc backend stays a
separate long-running binary kept alive by a miso-style `appctl` script.

## Notes

- Target OS: macOS only.
- The app lives in the dtc repo.
- The app loads `http://127.0.0.1:7788` directly; the frontend stays served by dtc.
- `dtc.open-url` default becomes `false`; the desktop app is the UI launcher.
- Closing the app window quits the app; the dtc backend keeps running via `appctl`.
- Keep vanilla JS/HTML and a Go framework compatible with the current Go build (1.26.5).
- Skills: wayfinder, grilling, domain-modeling, research, miso.

## Decisions so far

- [Research Go desktop frameworks for macOS](tickets/01-framework-research.md): Recommended `webview/webview_go` pinned to commit `6173450d4dd6` (3.1 MB, native WKWebView, quits on close); Wails v3.1.0 is the maintained alternative with packaging/signing but 15 MB and larger dependency graph.
- [Choose the Go desktop framework](tickets/02-framework-choice.md): Use `webview/webview_go` pinned to `6173450d4dd61511002d897d55e4d0b6e75aeb96`.
- [Define app shell behavior and backend-down UX](tickets/03-app-behavior.md): Window `dtc`, 1200x800 resizable; WebKit built-in error page when backend unreachable; standard macOS menu/keys only, closing window quits.
- [Define macOS packaging, install layout, and appctl integration](tickets/04-packaging-appctl.md): Local-only `Dtc.app` + `dtc-app` in gitignored `bin/` with `bin/dtc` and `bin/appctl`; ad-hoc signed, default SDK min; `dtc.open-url` defaults false.

## Not yet specified

None.

## Out of scope

- Windows and Linux desktop targets.
- Replacing the dtc HTTP backend or embedding the frontend into a separate packaged runtime.
- Electron-based or other non-Go desktop shells.
