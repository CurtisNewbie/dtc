#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
go test ./internal/config -run '^TestRenameDtcToTicketboxSQL' -count=1 -v
echo "PASS: rename-dtc-to-ticketbox.sql scenario"
