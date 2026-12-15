#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

go build ./...
go test ./...

if command -v misoapi >/dev/null 2>&1; then
	before=$(shasum internal/web/misoapi_generated.go doc/api.md)
	misoapi >/dev/null
	after=$(shasum internal/web/misoapi_generated.go doc/api.md)
	if [ "$before" != "$after" ]; then
		echo "misoapi output is stale; run misoapi and commit the result" >&2
		exit 1
	fi
else
	echo "misoapi not found; skipping generated API drift check" >&2
fi

if command -v node >/dev/null 2>&1; then
	node -e '
const fs = require("fs");
const vm = require("vm");
const html = fs.readFileSync("internal/static/static/index.htm", "utf8");
const m = html.match(/<script>([\s\S]*?)<\/script>/);
if (!m) {
	console.error("no inline <script> found in index.htm");
	process.exit(1);
}
new vm.Script(m[1], { filename: "index.htm" });
'
	node --test scripts/frontend-test.js
else
	echo "node not found; skipping frontend checks" >&2
fi
