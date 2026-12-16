# 02: Bundle dtc, remove appctl, update build and docs

**What to build:** `Dtc.app` contains both `dtc-app` and `dtc`; the build script still produces
`bin/dtc` and `bin/dtc-app` but no `appctl`; appctl source/tests and current docs are updated for
the single-app workflow.

**Blocked by:** 01

**Repo:** dtc

**Status:** done

- [x] Build script produces `bin/dtc`, `bin/dtc-app`, ad-hoc-signed `bin/Dtc.app` with `Contents/MacOS/dtc-app`, `Contents/MacOS/dtc`, and `Info.plist`, and no `bin/appctl`.
- [x] `scripts/appctl` and `scripts/appctl-test.sh` are deleted; check script no longer runs appctl test and build output check asserts bundled dtc plus absent appctl files/output.
- [x] README and AGENTS describe building and launching `bin/Dtc.app` as the single workflow with no appctl references.
- [x] Manual GUI check passes with real bundle: launch starts backend and loads UI, closing app stops backend, existing backend shows error page, startup failure shows error page and log exists/rotates.
- [x] All existing Go and frontend checks pass through the check script.
