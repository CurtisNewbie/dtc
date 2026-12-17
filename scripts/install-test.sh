#!/usr/bin/env bash
# Seam: scripts/install.sh CLI — installs Ticketbox.app into a destination directory.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
INSTALL="$ROOT/scripts/install.sh"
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

assert_bundle() {
    local app="$1" label="$2" icns icon_file iconset
    assert_exec "$app/Contents/MacOS/ticketbox-app" "$label desktop executable"
    assert_exec "$app/Contents/MacOS/ticketbox" "$label backend executable"
    [ -f "$app/Contents/Info.plist" ] || die "$label Info.plist: missing file $app/Contents/Info.plist"
    icns="$app/Contents/Resources/AppIcon.icns"
    [ -f "$icns" ] || die "$label: missing icon resource $icns"
    [ -s "$icns" ] || die "$label: empty icon resource $icns"
    icon_file="$(plutil -extract CFBundleIconFile raw -o - "$app/Contents/Info.plist" 2>/dev/null)" ||
        die "$label Info.plist: missing key CFBundleIconFile"
    [ "$icon_file" = "AppIcon" ] || die "$label Info.plist CFBundleIconFile: got '$icon_file', want 'AppIcon'"
    iconset="$TMP/icon-verify"
    rm -rf "$iconset"
    mkdir -p "$iconset"
    iconutil -c iconset "$icns" -o "$iconset/AppIcon.iconset" 2>/dev/null ||
        die "$label: invalid icns $icns"
    codesign --verify --deep --strict "$app" || die "$label codesign --verify failed for $app"
}

assert_dest_error() {
    local dest="$1" label="$2" err="$3" out
    if out="$(cd "$TMP" && bash "$INSTALL" "$dest" 2>"$err")"; then
        die "$label: expected non-zero exit"
    fi
    [ -z "$out" ] || die "$label: unexpected stdout '$out'"
    grep -qi destination "$err" || die "$label: error does not name destination: $(cat "$err")"
    grep -qF "$dest" "$err" || die "$label: error does not name path $dest: $(cat "$err")"
}

[ -f "$INSTALL" ] || die "install script missing: $INSTALL"

DEST="$TMP/apps"
mkdir -p "$DEST"
out="$(cd "$TMP" && bash "$INSTALL" "$DEST" 2>"$TMP/install.err")" ||
    die "install into temp destination failed: $(cat "$TMP/install.err")"
[ "$out" = "$DEST/Ticketbox.app" ] || die "printed installed path: got '$out', want '$DEST/Ticketbox.app'"

APP="$DEST/Ticketbox.app"
assert_bundle "$APP" "installed bundle"

mkdir -p "$APP/Contents/Resources"
: > "$APP/Contents/Resources/stale-file"
out="$(cd "$TMP" && bash "$INSTALL" "$DEST" 2>"$TMP/reinstall.err")" ||
    die "reinstall over existing bundle failed: $(cat "$TMP/reinstall.err")"
[ "$out" = "$DEST/Ticketbox.app" ] || die "reinstall printed installed path: got '$out', want '$DEST/Ticketbox.app'"
[ ! -e "$APP/Contents/Resources/stale-file" ] || die "reinstall: stale file remained at $APP/Contents/Resources/stale-file"
assert_bundle "$APP" "reinstalled bundle"

missing="$TMP/missing"
assert_dest_error "$missing" "missing destination" "$TMP/missing.err"
[ ! -e "$missing" ] || die "missing destination: created $missing"

notdir="$TMP/not-a-dir"
: > "$notdir"
assert_dest_error "$notdir" "non-directory destination" "$TMP/notdir.err"
[ -f "$notdir" ] || die "non-directory destination: changed $notdir"

if out="$(cd "$TMP" && bash "$INSTALL" "" 2>"$TMP/empty.err")"; then
    die "empty destination argument: expected non-zero exit"
fi
[ -z "$out" ] || die "empty destination argument: unexpected stdout '$out'"
grep -qi destination "$TMP/empty.err" || die "empty destination argument: error does not name destination: $(cat "$TMP/empty.err")"

if out="$(cd "$TMP" && bash "$INSTALL" "$DEST" "$TMP" 2>"$TMP/args.err")"; then
    die "extra arguments: expected non-zero exit"
fi
[ -z "$out" ] || die "extra arguments: unexpected stdout '$out'"
grep -qi usage "$TMP/args.err" || die "extra arguments: error is not a usage error: $(cat "$TMP/args.err")"

FAKE="$TMP/fake-repo"
FAIL_DEST="$TMP/fail-dest"
mkdir -p "$FAKE/scripts" "$FAIL_DEST/Ticketbox.app"
cp "$INSTALL" "$FAKE/scripts/install.sh"
cat > "$FAKE/scripts/build-app.sh" <<'STUB'
#!/usr/bin/env bash
echo "stub build failure" >&2
exit 1
STUB
: > "$FAIL_DEST/Ticketbox.app/old-marker"
if out="$(cd "$TMP" && bash "$FAKE/scripts/install.sh" "$FAIL_DEST" 2>"$TMP/build-fail.err")"; then
    die "failed build: expected non-zero exit"
fi
[ -z "$out" ] || die "failed build: unexpected stdout '$out'"
[ -f "$FAIL_DEST/Ticketbox.app/old-marker" ] || die "failed build: destination modified, missing $FAIL_DEST/Ticketbox.app/old-marker"

echo "install test passed"
