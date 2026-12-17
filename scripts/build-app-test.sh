#!/usr/bin/env bash
# Seam: build output — bin/ artifacts produced by scripts/build-app.sh.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD="$ROOT/scripts/build-app.sh"
APP="$ROOT/bin/Ticketbox.app"
PLIST="$APP/Contents/Info.plist"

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
assert_plist NSHighResolutionCapable true

codesign --verify --deep --strict "$APP" || die "codesign --verify failed for $APP"

echo "build-app test passed"
