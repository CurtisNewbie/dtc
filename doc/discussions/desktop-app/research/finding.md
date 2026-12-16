# Go desktop framework finding for dtc

## Recommendation

Use `github.com/webview/webview_go`, the Go binding to `webview/webview`, and pin it to commit `6173450d4dd61511002d897d55e4d0b6e75aeb96` (Go pseudo-version `v0.0.0-20240831120633-6173450d4dd6`). It is the lightest option that loads `http://127.0.0.1:7788` in a native macOS window through system WebKit, without Electron, Chromium, a bundled browser runtime, or a separate frontend build.

The trade-off is maintenance: the Go binding repository has no recent commits and no valid Go semver tags, while the underlying C++ `webview/webview` library remains active. The binding API is tiny and stable, and it compiled with the repository's Go 1.26.5. Pin the commit or vendor the dependency. Choose Wails v3 instead if first-party packaging, signing, notarization, and release tooling outweigh the extra size and dependencies.

## Constraints checked against webview/webview_go

The macOS backend is Cocoa plus `WKWebView`. The README platform table lists macOS as Cocoa and WebKit, and the Go package's cgo flags link only `-framework WebKit -ldl`. The arm64 test binary links WebKit, CoreFoundation, libobjc, libc++, libSystem, and libresolv. No Electron or Chromium framework is linked.

Loading the existing URL is direct. `webview.go` exposes `Navigate(string)`, which calls `webview_navigate`; the Cocoa backend creates an `NSURLRequest` and calls `loadRequest:` on the `WKWebView`. The wrapper needs only `New`, `SetTitle`, `SetSize`, `Navigate`, `Run`, and `Destroy`.

A normal native window is created with titled, closable, miniaturizable, and resizable style masks unless the fixed-size hint is used. Closing the window quits the process for a single-window app: `windowWillClose:` calls `on_window_will_close`, which dispatches `on_window_destroyed`; when the window count reaches zero, the library calls `terminate()`, which stops the `NSApplication` run loop and posts a wake-up event. `Run()` then returns and `main` exits. The Cocoa app delegate returns `NO` from `applicationShouldTerminateAfterLastWindowClosed:`, and the library terminates its own run loop instead.

Go 1.26.5 compatibility was verified by building a minimal window program with `/Users/photon/sdk/go1.26.5/bin/go` and `CGO_ENABLED=1`. The module declares `go 1.13`. The build produced a 3.1 MB arm64 binary, resolved two modules in total, and needed about 1.1 MB of module cache for this dependency. Build requirements are macOS, Xcode Command Line Tools, clang, and cgo, which the repository already needs for its SQLite dependency.

License is MIT.

## Wails v3 evaluation

Wails v3 is the strongest alternative. Tag `v3.1.0` was released on 2026-11-01, and Wails v2 also published `v2.17.3` on 2026-12-15. Repository commits continue through 2026-12-16. Documentation marks v3.0.0 and later stable for desktop targets, with Go 1.26 or later, Xcode Command Line Tools on macOS, and generated build tasks targeting macOS 12.0. License is MIT.

Wails v3 also uses native WebKit on macOS and supports the required URL directly. `WebviewWindowOptions` has a `URL` field, its macOS loader calls `NSURLRequest` and `loadRequest:` on `WKWebView`, and the official window example calls `SetURL("https://wails.io")`. Absolute URLs pass through `GetStartURL` unchanged when no frontend dev server is set.

Closing the window quits only when configured. `application.Options.Mac.ApplicationShouldTerminateAfterLastWindowClosed` defaults to false in the option struct and is passed to the Cocoa delegate at launch. Its source comment says the application terminates when the last window closes only if set to true. The macOS `windowShouldClose` path emits `WindowShouldClose`, which maps to the common `WindowClosing` event and the framework then destroys the window. Set the option to true to satisfy the dtc requirement.

Go 1.26.5 built Wails v3.1.0 successfully both with `GOTOOLCHAIN=local` and with the default toolchain setting; the resulting build metadata reports `go1.26.5`. The module declares `go 1.26.0` with a `toolchain go1.26.10` line, which did not force an upgrade for this build. A minimal build produced a 15 MB arm64 binary, 237 package dependencies including standard library, 147 entries in `go list -m all`, and a 52 MB module cache. It links Cocoa, AppKit, Carbon, WebKit, QuartzCore, Security, CoreGraphics, CoreServices, and other system frameworks. A direct `go build` also emitted linker deployment-target warnings because the local SDK objects were built for macOS 13.3 while the default link target was 11.0; the Wails taskfile sets the deployment target to 12.0.

Wails supplies a complete `.app` packaging path: `wails3 package GOOS=darwin` creates `bin/<AppName>.app` with binary, icon, and `Info.plist`; universal binaries and DMG packaging are available; signing uses `wails3 sign GOOS=darwin` or `wails3 task darwin:sign`; notarization uses `wails3 task darwin:sign:notarize`. Distribution signing needs an Apple Developer ID Application certificate, and notarization needs stored `notarytool` credentials. This path expects the Wails CLI and its Taskfile scaffold.

The cost is weight and unused framework surface for dtc: Wails brings bindings, events, asset server, and injected runtime behavior even though the UI is a separate server and only needs one plain window. It is still far lighter than Electron and has active maintenance and first-party release tooling. Use Wails v3 if that tooling is worth 15 MB versus 3.1 MB and the larger dependency graph; set `ApplicationShouldTerminateAfterLastWindowClosed` to true.

## Other options checked

`zserge/lorca` reuses an installed Chrome or Chromium instance and requires Chrome/Chromium 70 or later. It fails the no Chromium constraint. Last commit was 2024-01-07, license MIT.

`asticode/go-astilectron` is Electron based. Its README says the project is not maintained anymore. Last commit was 2024-02-16, license MIT.

`progrium/darwinkit` provides native Apple API bindings. Its README example creates a `WKWebView`, loads a URL, and sets `ApplicationShouldTerminateAfterLastWindowClosed` to true. It is a low-level binding library rather than a packaging or window framework, needs hand-written Cocoa lifecycle code, and last changed on 2024-07-15. License MIT.

`therecipe/qt` binds Qt, is LGPLv3, and last changed on 2020-09-04. It is not maintained and brings a large Qt runtime; HTML rendering through Qt WebEngine would add Chromium. It fails the no Chromium and maintenance constraints.

No other maintained Go framework met every constraint.

## Build, run, and package notes for the recommended option

Use a separate small `main` package in the dtc repository, for example under `cmd/dtc-app`, so the existing dtc backend remains a separate binary. A minimal window wrapper is:

```go
package main

import webview "github.com/webview/webview_go"

func main() {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle("dtc")
	w.SetSize(1200, 800, webview.HintNone)
	w.Navigate("http://127.0.0.1:7788")
	w.Run()
}
```

Pin the dependency because the repository's `0.10.0` tag lacks the `v` prefix required by Go semver and `go list -m -versions` returns no versions:

```sh
go get github.com/webview/webview_go@6173450d4dd61511002d897d55e4d0b6e75aeb96
```

Build on macOS with Xcode Command Line Tools:

```sh
CGO_ENABLED=1 go build -trimpath -o bin/dtc-app ./cmd/dtc-app
```

The wrapper does not embed or start the dtc backend. Start dtc with the existing `appctl` path, then launch the desktop app; closing the native window quits only the desktop app. If the backend is down, the window will show a WebKit load failure, so the spec can add a backend-unavailable UX later.

A plain binary runs as a normal window, including activation from the terminal, through the library's Cocoa activation code. For Finder launch and distribution, create a standard app bundle manually:

```sh
mkdir -p Dtc.app/Contents/MacOS
cp bin/dtc-app Dtc.app/Contents/MacOS/dtc-app
```

Create `Dtc.app/Contents/Info.plist` with `CFBundlePackageType` set to `APPL`, plus `CFBundleExecutable`, `CFBundleIdentifier`, `CFBundleName`, `CFBundleShortVersionString`, `LSMinimumSystemVersion`, and `NSHighResolutionCapable`. No Wails CLI or generated frontend directory is needed.

The local build's default `LC_BUILD_VERSION` minimum was macOS 13.3 because of the local SDK and clang defaults. Setting `MACOSX_DEPLOYMENT_TARGET=12.0` lowered the binary minimum to 12.0, but the linker warned that some objects were built for 13.3. Pick the minimum macOS version deliberately and test on that version before advertising it.

For local use, ad-hoc sign the bundle with `codesign --force --deep --sign - Dtc.app`. For distribution outside the Mac App Store, sign with a Developer ID Application certificate, notarize with `xcrun notarytool`, and staple the ticket. The Wails signing documentation records the same Apple Developer account, Developer ID certificate, and notarization prerequisites; webview_go has no signing tooling of its own, so these steps belong in a dtc script.

Window launch and navigation were verified by source inspection and compilation, not by running a GUI window in this research pass. Verify the rendered page and App Transport Security behavior with the real dtc UI in a prototype.

## Evidence

Primary sources and links:

- Wails v3.1.0 tree: https://github.com/wailsapp/wails/tree/v3.1.0
- Wails installation requirements: https://github.com/wailsapp/wails/blob/v3.1.0/docs/mpress/content/getting-started/installation.md
- Wails status: https://github.com/wailsapp/wails/blob/v3.1.0/docs/mpress/content/status.md
- Wails macOS packaging: https://github.com/wailsapp/wails/blob/v3.1.0/docs/mpress/content/guides/build/macos.md
- Wails signing: https://github.com/wailsapp/wails/blob/v3.1.0/docs/mpress/content/guides/build/signing.md
- Wails URL option: https://github.com/wailsapp/wails/blob/v3.1.0/v3/pkg/application/webview_window_options.go
- Wails close option: https://github.com/wailsapp/wails/blob/v3.1.0/v3/pkg/application/application_options.go
- Wails close mapping: https://github.com/wailsapp/wails/blob/v3.1.0/v3/pkg/events/defaults.go
- Wails releases feed: https://github.com/wailsapp/wails/releases.atom
- webview_go commit: https://github.com/webview/webview_go/commit/6173450d4dd61511002d897d55e4d0b6e75aeb96
- webview_go package: https://github.com/webview/webview_go/blob/6173450d4dd61511002d897d55e4d0b6e75aeb96/webview.go
- webview_go vendored Cocoa backend: https://github.com/webview/webview_go/blob/6173450d4dd61511002d897d55e4d0b6e75aeb96/libs/webview/include/webview.h
- webview README: https://github.com/webview/webview/blob/f244320ab0d82fdab98a094e02996fc26d0ffd0c/README.md
- webview changelog: https://github.com/webview/webview/blob/f244320ab0d82fdab98a094e02996fc26d0ffd0c/CHANGELOG.md
- Lorca README: https://github.com/zserge/lorca/blob/36a77caf0fc720b159df1def168acc7e408fdc76/README.md
- go-astilectron README: https://github.com/asticode/go-astilectron/blob/927a6da863781826ad63db7a27703b68214fcf74/README.md
- DarwinKit README: https://github.com/progrium/darwinkit/blob/61b9e31a12fa033c8f3441e596e5237d396ed960/README.md
- therecipe/qt README: https://github.com/therecipe/qt/blob/c0c124a5770d357908f16fa57e0aa0ec6ccd3f91/README.md

Local captures in this directory:

- `wails-v3.1.0-docs-installation.md`, `wails-v3.1.0-docs-status.md`, `wails-v3.1.0-docs-macos.md`, `wails-v3.1.0-docs-signing-macos.md`
- `wails-releases.atom`
- `wails-v3.1.0-source-*.txt`
- `webview-go-readme.md`, `webview-go-go.mod`, `webview-go-source-*.txt`
- `webview-readme.md`
- `lorca-readme.md`, `go-astilectron-readme.md`, `darwinkit-readme.md`, `therecipe-qt-readme.md`
- `repos-state-and-licenses.txt`
- `build-verification.txt`
