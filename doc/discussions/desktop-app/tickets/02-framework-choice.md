# Choose the Go desktop framework

Type: grilling
Blocked by:
Status: closed
Owner: orchestrator

## Question

Based on the [framework research](../research/finding.md), which framework should dtc use for the
macOS desktop app shell: `github.com/webview/webview_go` pinned to commit
`6173450d4dd61511002d897d55e4d0b6e75aeb96`, or Wails v3.1.0?

Research recommends `webview_go`: 3.1 MB binary, native macOS WKWebView, minimal dependencies,
quits when the window closes, but the Go binding is not actively maintained. Wails v3 is actively
maintained and includes `.app` packaging, signing, and notarization tooling, at 15 MB and a much
larger dependency graph.

## Resolution

Use `github.com/webview/webview_go` pinned to commit `6173450d4dd61511002d897d55e4d0b6e75aeb96`.
User confirmed the lightweight native macOS WebKit wrapper over Wails v3.

