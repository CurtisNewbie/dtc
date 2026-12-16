#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

mkdir -p bin

go build -o bin/dtc .
CGO_ENABLED=1 go build -o bin/dtc-app ./cmd/dtc-app

rm -f bin/appctl

APP=bin/Dtc.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS"
cp bin/dtc-app "$APP/Contents/MacOS/dtc-app"
cp bin/dtc "$APP/Contents/MacOS/dtc"

cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleExecutable</key>
	<string>dtc-app</string>
	<key>CFBundleIdentifier</key>
	<string>com.curtisnewbie.dtc</string>
	<key>CFBundleName</key>
	<string>dtc</string>
	<key>CFBundleShortVersionString</key>
	<string>0.0.0</string>
	<key>CFBundleVersion</key>
	<string>0.0.0</string>
	<key>NSHighResolutionCapable</key>
	<true/>
</dict>
</plist>
PLIST

codesign --force --deep --sign - "$APP"
