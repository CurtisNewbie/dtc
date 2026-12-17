#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [ "$#" -gt 1 ]; then
    echo "usage: $0 [destination]" >&2
    exit 1
fi

DEST="${1-/Applications}"
APP="$ROOT/bin/Dtc.app"

if [ ! -d "$DEST" ]; then
    echo "destination is not a directory: $DEST" >&2
    exit 1
fi

bash "$ROOT/scripts/build-app.sh"

rm -rf "$DEST/Dtc.app"
cp -R "$APP" "$DEST/Dtc.app"

echo "$DEST/Dtc.app"
