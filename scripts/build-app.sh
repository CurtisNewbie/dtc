#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

for tool in rsvg-convert iconutil; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "build-app: missing required tool: $tool" >&2
        exit 1
    fi
done

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
ICONSET="$WORK/AppIcon.iconset"
mkdir -p "$ICONSET"

render_icon() {
    rsvg-convert -w "$2" -h "$2" internal/static/static/icon.svg -o "$ICONSET/$1"
}

render_icon icon_16x16.png 16
render_icon icon_16x16@2x.png 32
render_icon icon_32x32.png 32
render_icon icon_32x32@2x.png 64
render_icon icon_128x128.png 128
render_icon icon_128x128@2x.png 256
render_icon icon_256x256.png 256
render_icon icon_256x256@2x.png 512
render_icon icon_512x512.png 512
render_icon icon_512x512@2x.png 1024

iconutil -c icns "$ICONSET" -o "$WORK/AppIcon.icns"

mkdir -p bin

go build -o bin/ticketbox .
CGO_ENABLED=1 go build -o bin/ticketbox-app ./cmd/ticketbox-app

rm -f bin/appctl

APP=bin/Ticketbox.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp bin/ticketbox-app "$APP/Contents/MacOS/ticketbox-app"
cp bin/ticketbox "$APP/Contents/MacOS/ticketbox"
cp "$WORK/AppIcon.icns" "$APP/Contents/Resources/AppIcon.icns"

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
	<key>CFBundleIconFile</key>
	<string>AppIcon</string>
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
