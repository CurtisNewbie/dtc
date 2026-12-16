# 03: Build, package, and document the desktop app

**What to build:** One build script produces the dtc backend binary, the desktop app binary, an
ad-hoc-signed `Dtc.app` bundle, and `appctl` under gitignored `bin/`, with a build-output check and
README instructions.

**Blocked by:** 01, 02

**Repo:** dtc

**Status:** done

- [x] Running the build script produces `bin/dtc`, `bin/dtc-app`, executable `bin/appctl`, and `bin/Dtc.app/Contents/MacOS/dtc-app`.
- [x] `Dtc.app` has an `Info.plist` with package type `APPL`, executable `dtc-app`, identifier `com.curtisnewbie.dtc`, name `dtc`, short version `0.0.0`, and high-resolution support, and passes `codesign --verify` after ad-hoc signing.
- [x] `bin/` is gitignored and build outputs are not committed.
- [x] A build-output shell check runs through the repo check script and verifies the artifacts, plist keys, executable bits, and ad-hoc signature.
- [x] README documents building the artifacts, starting dtc with `bin/appctl`, and launching `bin/Dtc.app`, and the manual GUI check passes.
- [x] All existing tests and check-script checks still pass.
