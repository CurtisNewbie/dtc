#!/usr/bin/env bash
# Seam: build output — bin/ artifacts produced by scripts/build-app.sh.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD="$ROOT/scripts/build-app.sh"
APP="$ROOT/bin/Dtc.app"
PLIST="$APP/Contents/Info.plist"

die() {
    echo "ASSERT: $*" >&2
    exit 1
}

assert_exec() {
    [ -f "$1" ] || die "$2: missing file $1"
    [ -x "$1" ] || die "$2: not executable $1"
}

assert_plist() {
    local key="$1" want="$2" got
    got="$(plutil -extract "$key" raw -o - "$PLIST" 2>/dev/null)" || die "Info.plist: missing key $key"
    [ "$got" = "$want" ] || die "Info.plist $key: got '$got', want '$want'"
}

[ -f "$BUILD" ] || die "build script missing: $BUILD"

(
    cd "$ROOT"
    bash "$BUILD"
) || die "build script failed"

assert_exec "$ROOT/bin/dtc" "backend binary"
assert_exec "$ROOT/bin/dtc-app" "desktop binary"
assert_exec "$ROOT/bin/appctl" "appctl"
assert_exec "$APP/Contents/MacOS/dtc-app" "bundle executable"
[ -f "$PLIST" ] || die "Info.plist: missing file $PLIST"

assert_plist CFBundlePackageType APPL
assert_plist CFBundleExecutable dtc-app
assert_plist CFBundleIdentifier com.curtisnewbie.dtc
assert_plist CFBundleName dtc
assert_plist CFBundleShortVersionString 0.0.0
assert_plist NSHighResolutionCapable true

codesign --verify --deep --strict "$APP" || die "codesign --verify failed for $APP"

echo "build-app test passed"
