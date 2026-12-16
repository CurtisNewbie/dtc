# Research Go desktop frameworks for macOS

Type: research
Blocked by:
Status: closed
Owner: explorer

## Question

Which Go-compatible desktop app framework fits dtc's macOS-only native-window wrapper around the
existing vanilla HTML/JS UI served at `http://127.0.0.1:7788`?

Evaluate realistic candidates (for example Wails, `webview/webview`, and any other maintained Go
option) against these constraints:

- macOS only, lightweight, no Electron, no bundled Chromium runtime.
- Vanilla HTML/JS; the app simply loads `http://127.0.0.1:7788`.
- Compatible with the repo's current Go toolchain (`go 1.26.5`, miso dependency).
- Code lives in the dtc repo; the dtc backend remains a separate long-running binary.
- Support for a normal native window whose close quits the app.
- Practical build/package path on macOS (binary vs `.app` bundle, requirements such as Xcode
  command-line tools, cgo, signing/notarization, minimum macOS version).
- Maintenance status, license, and dependency weight.

Deliverable: a finding saved under `research/` with evidence links and captured relevant surfaces,
a clear recommendation with trade-offs, and build/run/package notes for the recommended option.

## Resolution

Finding: [../research/finding.md](../research/finding.md)

Recommendation: use `github.com/webview/webview_go` pinned to commit `6173450d4dd61511002d897d55e4d0b6e75aeb96`, the lightest native macOS WebKit wrapper that loads `http://127.0.0.1:7788` and quits when the window closes. Wails v3 is the maintained alternative with built-in packaging and signing, but adds size and dependencies (15 MB binary versus 3.1 MB). Evidence captures and build verification are under `../research/`.
