#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

mkdir -p bin

go build -o bin/ticketbox .
CGO_ENABLED=1 go build -o bin/ticketbox-app ./cmd/ticketbox-app

rm -f bin/appctl

APP=bin/Ticketbox.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS"
cp bin/ticketbox-app "$APP/Contents/MacOS/ticketbox-app"
cp bin/ticketbox "$APP/Contents/MacOS/ticketbox"

cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleExecutable</key>
	<string>ticketbox-app</string>
	<key>CFBundleIdentifier</key>
	<string>com.curtisnewbie.ticketbox</string>
	<key>CFBundleName</key>
	<string>Ticketbox</string>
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
