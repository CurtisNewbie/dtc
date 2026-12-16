# 02: Native macOS desktop app window

**What to build:** A separate `dtc-app` Go program opens the existing dtc UI in a native macOS
WebKit window using `webview/webview_go`, loading `DTC_URL` or `http://127.0.0.1:7788`, and quits
when the window closes without affecting the dtc backend.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] `dtc-app` builds with the repo's Go 1.26.5 toolchain using pinned `github.com/webview/webview_go` commit `6173450d4dd61511002d897d55e4d0b6e75aeb96`.
- [x] With dtc running, the app opens a resizable native window titled `dtc` at 1200 by 800 showing the dtc UI at `http://127.0.0.1:7788`.
- [x] Setting `DTC_URL` loads that URL instead; unset or empty uses `http://127.0.0.1:7788`.
- [x] Closing the window quits the app and leaves the dtc process running.
- [x] Starting the app with dtc down shows a minimal local error page naming the URL with a `bin/appctl start` hint and a Retry link.
- [x] The app has no custom menu or shortcuts and does not bundle a frontend copy.
