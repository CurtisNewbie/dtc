#!/usr/bin/env bash
# Seam: build output — bin/ artifacts produced by scripts/build-app.sh.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD="$ROOT/scripts/build-app.sh"
APP="$ROOT/bin/Ticketbox.app"
PLIST="$APP/Contents/Info.plist"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

die() {
    echo "ASSERT: $*" >&2
    exit 1
}

assert_exec() {
    [ -f "$1" ] || die "$2: missing file $1"
    [ -x "$1" ] || die "$2: not executable $1"
}

assert_absent() {
    [ ! -e "$1" ] || die "$2: unexpected file $1"
}

assert_plist() {
    local key="$1" want="$2" got
    got="$(plutil -extract "$key" raw -o - "$PLIST" 2>/dev/null)" || die "Info.plist: missing key $key"
    [ "$got" = "$want" ] || die "Info.plist $key: got '$got', want '$want'"
}

assert_icon() {
    local app="$1" label="$2"
    local icns="$app/Contents/Resources/AppIcon.icns" iconset
    [ -f "$icns" ] || die "$label: missing icon resource $icns"
    iconset="$TMP/icon-verify"
    rm -rf "$iconset"
    mkdir -p "$iconset"
    iconutil -c iconset "$icns" -o "$iconset/AppIcon.iconset" 2>/dev/null ||
        die "$label: invalid icns $icns"
    local spec name want png got_w got_h
    for spec in \
        icon_16x16.png:16 \
        icon_16x16@2x.png:32 \
        icon_32x32.png:32 \
        icon_32x32@2x.png:64 \
        icon_128x128.png:128 \
        icon_128x128@2x.png:256 \
        icon_256x256.png:256 \
        icon_256x256@2x.png:512 \
        icon_512x512.png:512 \
        icon_512x512@2x.png:1024; do
        name="${spec%%:*}"
        want="${spec##*:}"
        png="$iconset/AppIcon.iconset/$name"
        [ -f "$png" ] || die "$label: icns missing representation $name"
        got_w="$(sips -g pixelWidth "$png" 2>/dev/null | awk '/pixelWidth:/ {print $2}')"
        got_h="$(sips -g pixelHeight "$png" 2>/dev/null | awk '/pixelHeight:/ {print $2}')"
        [ "$got_w" = "$want" ] && [ "$got_h" = "$want" ] ||
            die "$label: icns representation $name is ${got_w}x${got_h}, want ${want}x${want}"
    done
}

[ -f "$BUILD" ] || die "build script missing: $BUILD"

mkdir -p "$ROOT/bin"
: > "$ROOT/bin/appctl"

(
    cd "$ROOT"
    bash "$BUILD"
) || die "build script failed"

assert_exec "$ROOT/bin/ticketbox" "backend binary"
assert_exec "$ROOT/bin/ticketbox-app" "desktop binary"
assert_exec "$APP/Contents/MacOS/ticketbox-app" "bundle desktop executable"
assert_exec "$APP/Contents/MacOS/ticketbox" "bundle backend executable"
assert_absent "$ROOT/bin/appctl" "appctl output"
assert_absent "$ROOT/scripts/appctl" "appctl script"
assert_absent "$ROOT/scripts/appctl-test.sh" "appctl test script"
[ -f "$PLIST" ] || die "Info.plist: missing file $PLIST"

assert_plist CFBundlePackageType APPL
assert_plist CFBundleExecutable ticketbox-app
assert_plist CFBundleIdentifier com.curtisnewbie.ticketbox
assert_plist CFBundleName Ticketbox
assert_plist CFBundleShortVersionString 0.0.0
assert_plist CFBundleIconFile AppIcon
assert_plist NSHighResolutionCapable true

assert_icon "$APP" "bundle"

codesign --verify --deep --strict "$APP" || die "codesign --verify failed for $APP"

echo "build-app test passed"
