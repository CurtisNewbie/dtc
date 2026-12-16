# 01: Keep dtc backend alive without browser launch

**What to build:** The dtc backend stops opening Chrome by default, and an `appctl` script can
start, stop, restart, and report the status of dtc as a detached background process with pidfile
and log beside the binary.

**Blocked by:** None (can start immediately)

**Repo:** dtc

**Status:** done

- [x] Default `dtc.open-url` is `false`; setting it to `true` still opens the UI URL in the browser.
- [x] `appctl` supports start, stop, restart, and status, writes pidfile and log beside the dtc binary, rejects duplicate starts, and cleans up stale pidfiles.
- [x] `appctl` stop uses SIGTERM, waits `GRACE_SEC` seconds, then escalates to SIGKILL with nonzero status; invalid usage exits 2.
- [x] A Go config-default test and an `appctl` CLI shell test using a fake dtc binary exist and pass through the repo check script.
- [x] All existing tests and check-script checks still pass.
