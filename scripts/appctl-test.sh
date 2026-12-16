#!/usr/bin/env bash
# Seam: scripts/appctl CLI — lifecycle subcommands against a fake dtc executable in a temp dir.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APPCTL_SRC="$ROOT/scripts/appctl"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/dtc-appctl-test.XXXXXX")"
FAILURES=0

cleanup() {
    local pidfile pid log line i
    if [ -f "$WORK/live-pids" ]; then
        while IFS= read -r pid; do
            case "$pid" in
            '' | *[!0-9]*) continue ;;
            esac
            kill -KILL "$pid" 2>/dev/null || true
            i=0
            while kill -0 "$pid" 2>/dev/null && [ "$i" -lt 20 ]; do
                sleep 0.1
                i=$((i + 1))
            done
        done <"$WORK/live-pids"
    fi
    for pidfile in "$WORK"/*/dtc.pid; do
        [ -f "$pidfile" ] || continue
        pid="$(cat "$pidfile" 2>/dev/null || true)"
        case "$pid" in
        '' | *[!0-9]*) ;;
        *)
            kill -KILL "$pid" 2>/dev/null || true
            i=0
            while kill -0 "$pid" 2>/dev/null && [ "$i" -lt 20 ]; do
                sleep 0.1
                i=$((i + 1))
            done
            ;;
        esac
    done
    for log in "$WORK"/*/dtc.out; do
        [ -f "$log" ] || continue
        while IFS= read -r line; do
            case "$line" in
            "fake dtc started pid="*)
                pid="${line#*pid=}"
                kill -KILL "$pid" 2>/dev/null || true
                ;;
            esac
        done <"$log"
    done
    rm -rf "$WORK"
}
trap cleanup EXIT

track_pid() {
    printf '%s\n' "$1" >>"$WORK/live-pids"
}

die() {
    echo "ASSERT: $*" >&2
    exit 1
}

assert_eq() {
    local got="$1" want="$2" what="$3"
    [ "$got" = "$want" ] || die "$what: got '$got', want '$want'"
}

assert_contains() {
    local got="$1" want="$2" what="$3"
    case "$got" in
    *"$want"*) ;;
    *) die "$what: '$got' does not contain '$want'" ;;
    esac
}

assert_file() {
    [ -f "$1" ] || die "$2: missing file $1"
}

assert_no_file() {
    [ ! -f "$1" ] || die "$2: file still exists $1"
}

wait_dead() {
    local pid="$1" i stat
    for i in $(seq 1 50); do
        if ! kill -0 "$pid" 2>/dev/null; then
            return 0
        fi
        stat="$(ps -p "$pid" -o stat= 2>/dev/null || true)"
        case "$stat" in
        '' | *Z*) return 0 ;;
        esac
        sleep 0.1
    done
    return 1
}

wait_log() {
    local file="$1" want="$2" what="$3" i content
    for i in $(seq 1 50); do
        if [ -f "$file" ]; then
            content="$(cat "$file")"
            case "$content" in
            *"$want"*) return 0 ;;
            esac
        fi
        sleep 0.1
    done
    die "$what: '$(cat "$file" 2>/dev/null || true)' does not contain '$want'"
}

build_fake_dtc() {
    local src="$WORK/fake-dtc-src"
    mkdir -p "$src"
    cat >"$src/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if os.Getenv("FAKE_DTC_FAIL_START") == "1" {
		fmt.Fprintln(os.Stderr, "boom: failed to start")
		os.Exit(1)
	}
	fmt.Printf("fake dtc started pid=%d\n", os.Getpid())
	if os.Getenv("FAKE_DTC_IGNORE_TERM") == "1" {
		signal.Ignore(syscall.SIGTERM)
		for {
			time.Sleep(time.Hour)
		}
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM)
	<-sig
	fmt.Printf("fake dtc stopped pid=%d\n", os.Getpid())
}
EOF
    (cd "$src" && go build -o "$WORK/fake-dtc" main.go) || die "build fake dtc"
}

run_test() {
    local name="$1"
    local dir="$WORK/$name"
    mkdir -p "$dir"
    if [ -f "$APPCTL_SRC" ]; then
        cp "$APPCTL_SRC" "$dir/appctl"
        chmod +x "$dir/appctl"
    fi
    cp "$WORK/fake-dtc" "$dir/dtc"
    chmod +x "$dir/dtc"
    if (set -euo pipefail; "$name" "$dir"); then
        echo "PASS: $name"
    else
        echo "FAIL: $name"
        FAILURES=$((FAILURES + 1))
    fi
}

test_start_status_stop() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "start: appctl script missing"
    if ! out="$("$appctl" start 2>&1)"; then
        die "start: exited nonzero: $out"
    fi
    assert_file "$dir/dtc.pid" "start creates pidfile"
    pid="$(cat "$dir/dtc.pid")"
    case "$pid" in
    '' | *[!0-9]*) die "start pidfile is not numeric: '$pid'" ;;
    esac
    kill -0 "$pid" 2>/dev/null || die "start: pid $pid is not alive"
    assert_file "$dir/dtc.out" "start creates log"
    wait_log "$dir/dtc.out" "fake dtc started pid=$pid" "log records output"
    if ! out="$("$appctl" status 2>&1)"; then
        die "status: exited nonzero while running: $out"
    fi
    assert_contains "$out" "Running" "status reports running"
    assert_contains "$out" "$pid" "status reports pid"
    if ! out="$("$appctl" stop 2>&1)"; then
        die "stop: exited nonzero: $out"
    fi
    wait_dead "$pid" || die "stop: process $pid still alive"
    assert_no_file "$dir/dtc.pid" "stop removes pidfile"
    wait_log "$dir/dtc.out" "fake dtc stopped pid=$pid" "stop sends SIGTERM"
    if "$appctl" status >/dev/null 2>&1; then
        die "status: exited zero after stop"
    fi
}

test_duplicate_start_refused() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "duplicate start: appctl script missing"
    if ! out="$("$appctl" start 2>&1)"; then
        die "duplicate start: first start failed: $out"
    fi
    pid="$(cat "$dir/dtc.pid")"
    if out="$("$appctl" start 2>&1)"; then
        die "duplicate start should exit nonzero, output: $out"
    fi
    assert_contains "$out" "Already running" "duplicate start message"
    assert_eq "$(cat "$dir/dtc.pid")" "$pid" "duplicate start keeps pidfile"
    kill -0 "$pid" 2>/dev/null || die "duplicate start: original pid $pid died"
    "$appctl" stop >/dev/null
}

test_stop_no_pidfile() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out
    [ -f "$appctl" ] || die "stop no pidfile: appctl script missing"
    if ! out="$("$appctl" stop 2>&1)"; then
        die "stop no pidfile should exit 0, output: $out"
    fi
}

test_stale_pidfile_cleanup() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "stale pidfile: appctl script missing"
    printf '999999\n' >"$dir/dtc.pid"
    if "$appctl" status >/dev/null 2>&1; then
        die "status: stale pidfile should not report running"
    fi
    if ! out="$("$appctl" stop 2>&1)"; then
        die "stop: stale pidfile should exit 0, output: $out"
    fi
    assert_no_file "$dir/dtc.pid" "stop removes stale pidfile"
    printf '999999\n' >"$dir/dtc.pid"
    if ! out="$("$appctl" start 2>&1)"; then
        die "start: stale pidfile should not block start, output: $out"
    fi
    pid="$(cat "$dir/dtc.pid")"
    [ "$pid" != "999999" ] || die "start keeps stale pid in pidfile"
    kill -0 "$pid" 2>/dev/null || die "start: pid $pid is not alive"
    "$appctl" stop >/dev/null
}

test_unrelated_live_pid_not_ours() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out other
    [ -f "$appctl" ] || die "process identity: appctl script missing"
    /bin/sleep 30 &
    other=$!
    track_pid "$other"
    printf '%s\n' "$other" >"$dir/dtc.pid"
    if out="$("$appctl" status 2>&1)"; then
        die "status: unrelated live pid should not report running, output: $out"
    fi
    if ! out="$("$appctl" stop 2>&1)"; then
        die "stop: unrelated live pid stale pidfile should exit 0, output: $out"
    fi
    assert_no_file "$dir/dtc.pid" "stop removes stale pidfile"
    kill -0 "$other" 2>/dev/null || die "stop killed unrelated process $other"
}

test_live_dtc_app_process_not_ours() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out other
    [ -f "$appctl" ] || die "process identity: appctl script missing"
    cp "$WORK/fake-dtc" "$dir/dtc-app"
    chmod +x "$dir/dtc-app"
    "$dir/dtc-app" >/dev/null 2>&1 &
    other=$!
    track_pid "$other"
    kill -0 "$other" 2>/dev/null || die "process identity: fake dtc-app pid $other not alive"
    printf '%s\n' "$other" >"$dir/dtc.pid"
    if out="$("$appctl" status 2>&1)"; then
        die "status: live dtc-app process should not report running, output: $out"
    fi
    if ! out="$("$appctl" stop 2>&1)"; then
        die "stop: live dtc-app stale pidfile should exit 0, output: $out"
    fi
    assert_no_file "$dir/dtc.pid" "stop removes stale dtc-app pidfile"
    kill -0 "$other" 2>/dev/null || die "stop killed live dtc-app process $other"
}

test_missing_binary_fails() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out
    [ -f "$appctl" ] || die "missing binary: appctl script missing"
    rm -f "$dir/dtc"
    if out="$("$appctl" start 2>&1)"; then
        die "start: missing binary should exit nonzero, output: $out"
    fi
    assert_contains "$out" "binary not found" "missing binary message"
    assert_no_file "$dir/dtc.pid" "missing binary leaves no pidfile"
}

test_non_executable_binary_fails() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out
    [ -f "$appctl" ] || die "non-executable binary: appctl script missing"
    chmod -x "$dir/dtc"
    if out="$("$appctl" start 2>&1)"; then
        die "start: non-executable binary should exit nonzero, output: $out"
    fi
    assert_contains "$out" "not executable" "non-executable binary message"
    assert_no_file "$dir/dtc.pid" "non-executable binary leaves no pidfile"
    [ ! -x "$dir/dtc" ] || die "start made binary executable"
}

test_failed_start_reports_log() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out
    [ -f "$appctl" ] || die "failed start: appctl script missing"
    if out="$(FAKE_DTC_FAIL_START=1 "$appctl" start 2>&1)"; then
        die "start: crashing binary should exit nonzero, output: $out"
    fi
    assert_contains "$out" "boom: failed to start" "failed start shows log tail"
    assert_no_file "$dir/dtc.pid" "failed start removes pidfile"
}

test_invalid_usage() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out rc
    [ -f "$appctl" ] || die "invalid usage: appctl script missing"
    set +e
    out="$("$appctl" 2>&1)"
    rc=$?
    set -e
    assert_eq "$rc" "2" "no command exit status"
    assert_contains "$out" "usage:" "no command prints usage"
    set +e
    out="$("$appctl" bogus 2>&1)"
    rc=$?
    set -e
    assert_eq "$rc" "2" "unknown command exit status"
    assert_contains "$out" "usage:" "unknown command prints usage"
}

test_invalid_grace_sec_fails() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "invalid GRACE_SEC: appctl script missing"
    if ! out="$("$appctl" start 2>&1)"; then
        die "invalid GRACE_SEC: start failed: $out"
    fi
    pid="$(cat "$dir/dtc.pid")"
    if out="$(GRACE_SEC=abc "$appctl" stop 2>&1)"; then
        die "stop: non-numeric GRACE_SEC should exit nonzero, output: $out"
    fi
    assert_contains "$out" "GRACE_SEC" "non-numeric GRACE_SEC message"
    kill -0 "$pid" 2>/dev/null || die "stop: invalid GRACE_SEC killed process $pid"
    assert_file "$dir/dtc.pid" "invalid GRACE_SEC keeps pidfile"
    if out="$(GRACE_SEC=0 "$appctl" stop 2>&1)"; then
        die "stop: zero GRACE_SEC should exit nonzero, output: $out"
    fi
    assert_contains "$out" "GRACE_SEC" "zero GRACE_SEC message"
    kill -0 "$pid" 2>/dev/null || die "stop: zero GRACE_SEC killed process $pid"
    assert_file "$dir/dtc.pid" "zero GRACE_SEC keeps pidfile"
    "$appctl" stop >/dev/null
}

test_invalid_grace_sec_usage_exit_2() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out rc
    [ -f "$appctl" ] || die "invalid GRACE_SEC usage: appctl script missing"
    set +e
    out="$(GRACE_SEC=abc "$appctl" 2>&1)"
    rc=$?
    set -e
    assert_eq "$rc" "2" "invalid GRACE_SEC no command exit status"
    assert_contains "$out" "usage:" "invalid GRACE_SEC no command prints usage"
    set +e
    out="$(GRACE_SEC=abc "$appctl" bogus 2>&1)"
    rc=$?
    set -e
    assert_eq "$rc" "2" "invalid GRACE_SEC unknown command exit status"
    assert_contains "$out" "usage:" "invalid GRACE_SEC unknown command prints usage"
}

test_invalid_grace_sec_start_status_work() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "invalid GRACE_SEC start/status: appctl script missing"
    if ! out="$(GRACE_SEC=abc "$appctl" start 2>&1)"; then
        die "start: invalid GRACE_SEC should not block start, output: $out"
    fi
    assert_file "$dir/dtc.pid" "start with invalid GRACE_SEC writes pidfile"
    pid="$(cat "$dir/dtc.pid")"
    kill -0 "$pid" 2>/dev/null || die "start with invalid GRACE_SEC: pid $pid not alive"
    if ! out="$(GRACE_SEC=abc "$appctl" status 2>&1)"; then
        die "status: invalid GRACE_SEC should not block status, output: $out"
    fi
    assert_contains "$out" "Running" "status with invalid GRACE_SEC reports running"
    assert_contains "$out" "$pid" "status with invalid GRACE_SEC reports pid"
    "$appctl" stop >/dev/null
}

test_invalid_grace_sec_restart_starts() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid
    [ -f "$appctl" ] || die "invalid GRACE_SEC restart: appctl script missing"
    if ! out="$(GRACE_SEC=abc "$appctl" restart 2>&1)"; then
        die "restart: invalid GRACE_SEC should still start, output: $out"
    fi
    assert_file "$dir/dtc.pid" "restart with invalid GRACE_SEC writes pidfile"
    pid="$(cat "$dir/dtc.pid")"
    kill -0 "$pid" 2>/dev/null || die "restart with invalid GRACE_SEC: pid $pid not alive"
    "$appctl" stop >/dev/null
}

test_restart() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid pid2
    [ -f "$appctl" ] || die "restart: appctl script missing"
    if ! out="$("$appctl" start 2>&1)"; then
        die "restart: initial start failed: $out"
    fi
    pid="$(cat "$dir/dtc.pid")"
    if ! out="$("$appctl" restart 2>&1)"; then
        die "restart should exit 0, output: $out"
    fi
    wait_dead "$pid" || die "restart did not stop old pid $pid"
    assert_file "$dir/dtc.pid" "restart writes pidfile"
    pid2="$(cat "$dir/dtc.pid")"
    [ "$pid2" != "$pid" ] || die "restart kept old pid $pid"
    kill -0 "$pid2" 2>/dev/null || die "restart: new pid $pid2 not alive"
    if ! out="$("$appctl" status 2>&1)"; then
        die "status after restart failed: $out"
    fi
    assert_contains "$out" "$pid2" "status reports restarted pid"
    "$appctl" stop >/dev/null
}

test_stop_escalates_to_sigkill() {
    local dir="$1"
    local appctl="$dir/appctl"
    local out pid rc started ended
    [ -f "$appctl" ] || die "sigkill escalation: appctl script missing"
    if ! out="$(FAKE_DTC_IGNORE_TERM=1 "$appctl" start 2>&1)"; then
        die "sigkill escalation: start failed: $out"
    fi
    pid="$(cat "$dir/dtc.pid")"
    kill -0 "$pid" 2>/dev/null || die "sigkill escalation: pid $pid not alive"
    started="$(date +%s)"
    set +e
    out="$(GRACE_SEC=1 "$appctl" stop 2>&1)"
    rc=$?
    set -e
    ended="$(date +%s)"
    [ "$rc" -ne 0 ] || die "stop: forced kill should exit nonzero, output: $out"
    wait_dead "$pid" || die "stop: ignoring SIGTERM process $pid still alive"
    assert_no_file "$dir/dtc.pid" "stop removes pidfile after SIGKILL"
    [ $((ended - started)) -ge 1 ] || die "stop: did not wait GRACE_SEC before SIGKILL"
}

build_fake_dtc
run_test test_start_status_stop
run_test test_duplicate_start_refused
run_test test_stop_no_pidfile
run_test test_stale_pidfile_cleanup
run_test test_unrelated_live_pid_not_ours
run_test test_live_dtc_app_process_not_ours
run_test test_missing_binary_fails
run_test test_non_executable_binary_fails
run_test test_failed_start_reports_log
run_test test_invalid_usage
run_test test_invalid_grace_sec_fails
run_test test_invalid_grace_sec_usage_exit_2
run_test test_invalid_grace_sec_start_status_work
run_test test_invalid_grace_sec_restart_starts
run_test test_restart
run_test test_stop_escalates_to_sigkill

if [ "$FAILURES" -ne 0 ]; then
    echo "$FAILURES test(s) failed" >&2
    exit 1
fi
